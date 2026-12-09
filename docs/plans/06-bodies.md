# Cycle 6: Bodies, `find_bodies`

**Promote:** yes — a fourth complete tool; the first three are unchanged.

## Goal

The server answers questions about planets and moons near a named system: which landable bodies hold a raw material, which have biological or geological signals, where a mineral's ring hotspots are, which bodies have rings of a given type, and where a kind of world is.

This is the second kind of search. Stations and bodies are separate Spansh searches with separate filters, so this cycle adds a second query type, a second verification function and a second request builder, beside the station ones and built from the same parts.

## Read first

- `docs/plan.md`, sections 4, 5 and 7.
- `docs/acceptance-questions.md`: questions B1 to B3.
- `docs/research/verification/data-apis.md`: working examples 8 to 11, claims 10, 11, 21 and 23.
- `docs/research/verification/spansh-probes.md`: the bodies value lists (section 1), section 7 on how bodies filters combine, and the bodies row in section 8. One fact there is easy to miss: on a row, ring hotspots sit inside each ring, although the filter that searches them is called `ring_signals`.
- The plan files `03-find-stations-tool.md`, for the tool pattern and its "Rules and traps", and `04-commodity-markets.md`, for open names. Both are in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.

## Builds on

From cycles 2 to 5: `search.Service` and its steps (normalise, resolve the system, resolve open names, search, verify), `search.Match`, `search.OpenVocabulary`, `Source.Names`, the limits, the typed errors; in `spansh` the typed filter builders, the range builder, the value-list cache, the system lookup and the decoding rules; `searchtools.Register`, the `Searcher` interface and the shared output envelope; `scenarios`; `toolkit.Add` with item refinement.

If the merged code names any of these differently, use the merged names.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | The body query, body results, two closed sets, three open vocabularies, `Service.Bodies`, `VerifyBodies`. |
| `internal/spansh` | The bodies search: request building, value lists, decoding. |
| `internal/searchtools` | The tool `find_bodies`. `Searcher` gains `Bodies`. |
| `internal/scenarios` | Scenarios B1 to B3. |
| `internal/app`, `cmd/elite-mcp` | Tests and fixtures only. |

No new package, so the `archtest` table does not change.

## Contracts

Later cycles are written against the names and shapes in this section, so keep them where you can. Where the code or Spansh's real responses show one to be wrong or awkward, change it, and say what changed and why in the pull request description; the reconciler brings later plans into line. The rules marked `PROTECTED` are decisions, and no change in this or a later cycle may weaken them.

### `internal/search`

Closed sets, each with its `All…()` function:

| Type | Values |
|---|---|
| `BodySignal` | `biological`, `geological`, `human`, `guardian`, `thargoid`, `other` |
| `RingType` | `icy`, `metal_rich`, `metallic`, `rocky` |

`OpenVocabulary` gains `VocabMaterial`, `VocabRingHotspot` and `VocabBodySubtype`.

```go
type MaterialFilter struct {
    Name       string  // as the caller wrote it
    MinPercent float64 // least share of the surface, in percent
}

type SignalFilter struct {
    Kind     BodySignal
    MinCount int
}

type HotspotFilter struct {
    Mineral  string // as the caller wrote it
    MinCount int
}

type BodyQuery struct {
    ReferenceSystem string
    MaxDistanceLY   float64          // 0 means no limit
    Landable        *bool            // nil means either
    Subtypes        []string         // a body of any of these kinds
    Materials       []MaterialFilter // every one must be met
    Signals         []SignalFilter   // every one must be met
    Hotspots        []HotspotFilter  // every one must be met, in any of the body's rings
    RingTypes       []RingType       // the body has a ring of any of these types
    MaxGravityG     float64          // 0 means no limit
    MaxArrivalLS    float64          // 0 means no limit
    Limit, Page     int
}

type Body struct {
    ID         uint64
    Name       string
    SystemName string
    Type       string // "Planet" or "Star", as the source names it
    Subtype    string
    DistanceLY float64
    ArrivalLS  float64
    Landable   bool
    GravityG   float64 // 0 when the source gives none
    Materials  []MaterialShare // every material the source lists for the body
    Signals    []SignalCount   // surface signals of the kinds the domain knows; others are dropped
    Rings      []Ring
    UpdatedAt  time.Time
}

type MaterialShare struct { Name string; Percent float64 }
type SignalCount   struct { Kind BodySignal; Count int }
type HotspotCount  struct { Mineral string; Count int }
type Ring struct {
    Name     string
    Type     RingType // empty when the source names a type the domain does not know
    Hotspots []HotspotCount
}

type BodyPage struct {
    Reference     System
    Bodies        []Body
    Total         int
    TotalIsCapped bool
    Page, Limit   int
}
```

`Source` gains `Bodies(ctx, q BodyQuery) (BodyPage, error)`. `Service` gains `Bodies`, which runs the same steps as `Stations`. Bodies are always sorted by distance.

Behaviour:

- `BodyQuery.Normalize`: applies the default limit; a minimum count that is not given becomes 1; rejects a negative distance, gravity or arrival limit, a percent outside 0 to 100, a minimum count below 1, an empty name, and a value outside a closed set.
- The open-name step resolves each material against `VocabMaterial`, each hotspot mineral against `VocabRingHotspot`, and each subtype against `VocabBodySubtype`.
- `VerifyBodies` checks every row against the query: the distance; `Landable` when asked; the subtype is one of those asked for; each material is listed with at least its share; each signal kind has at least its count; each hotspot mineral has at least its count **in some ring of the body**; some ring has one of the ring types asked for; gravity and arrival limits; and that rows are in order of distance. Compare shares and gravity with a small tolerance.
- **A row holds domain values wherever a query can filter on a closed set.** The adapter turns Spansh's `Biological` into `biological` and `Metal Rich` into `metal_rich` when it decodes, as cycle 2 did for station services, so verification compares a query's value with a row's value of the same type. `search` never sees a Spansh string for a closed set and holds no copy of the mapping. Names from open vocabularies (materials, hotspot minerals, subtypes) are Spansh's exact spelling on both sides after the open-name step, so they compare as they are.
- **Rows reach a caller only after verification passes**, as for stations. <!-- PROTECTED -->

### `internal/spansh`

| Purpose | Request |
|---|---|
| Body search | `POST {base}/api/bodies/search` |
| Value lists | `GET {base}/api/bodies/field_values/<field>` for `materials`, `signals`, `ring_signals`, `rings`, `subtype` |

| Query field | Spansh filter |
|---|---|
| `Landable` set | `"is_landable": {"value": <bool>}` |
| `Subtypes` | `"subtype": {"value": [...]}` |
| each of `Materials` | its own entry: `"materials": [{"name": "<exact name>", "comparison": "<=>", "share": [<min>, 100]}, …]` |
| each of `Signals` | its own entry: `"signals": [{"name": "<string>", "comparison": "<=>", "count": [<min>, 1000000]}, …]` |
| each of `Hotspots` | its own entry in `"ring_signals"`, the same shape as a signal |
| `RingTypes` | one entry holding every type: `"rings": [{"type": [...]}]` |
| `MaxGravityG` above 0 | `"gravity": {"comparison": "<=>", "value": [0, <max>]}` |
| `MaxArrivalLS` above 0 | `"distance_to_arrival": {"comparison": "<=>", "value": [0, <max>]}` |
| distance, sort, paging, reference | as for stations |

Value mappings, owned here:

| Domain | Spansh string |
|---|---|
| `BodySignal` | `Biological`, `Geological`, `Human`, `Guardian`, `Thargoid`, `Other` |
| `RingType` | `Icy`, `Metal Rich`, `Metallic`, `Rocky` |

The names for the three open vocabularies are the `values` lists of `materials`, `ring_signals` and `subtype`.

Every value is checked against Spansh's list before the request is built, as in every earlier cycle. The entries for materials, signals and hotspots are a fourth kind of filter (a name with a number range); they get their own typed builder beside the existing ones, built on the same range rule: the comparison is always written.

Decoding: the keys and types are in the probes file, section 8. A star has no `is_landable`, `gravity` or `materials`; a body that cannot be landed on has no `materials`. A missing key is a zero value, not an error.

### The tool `find_bodies`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `reference_system` | string, required | |
| `max_distance_ly` | number above 0, optional | |
| `landable` | boolean, optional | Absent means either. |
| `subtypes` | list of strings | Free text, matched against Spansh's body kinds, for example "Earth-like world". Any of them. |
| `materials` | list of `{name, min_percent}` | `name` is free text, matched against Spansh's raw materials. `min_percent` is a number from 0 to 100. Every one must be met. |
| `signals` | list of `{kind, min_count}` | `kind` is a `BodySignal` value. `min_count` is an integer from 1, default 1. Every one must be met. |
| `ring_hotspots` | list of `{mineral, min_count}` | `mineral` is free text. `min_count` as above; one ring must hold that many. Every one must be met. |
| `ring_types` | list of `RingType` values | A ring of any of these types. |
| `max_gravity_g` | number above 0, optional | |
| `max_arrival_ls` | number above 0, optional | |
| `limit`, `page` | as in `find_stations` | |

Output: the same envelope as the station tools, with the rows under `bodies`.

Each row: `name`, `system`, `type`, `subtype`, `distance_ly`, `arrival_ls`, `landable`, `gravity_g` (two decimals; absent when the source gives none), `materials` (a list of `{name, percent}` holding only the materials asked for; absent when none were asked for), `signals` (a list of `{kind, count}` where `kind` is a `BodySignal` value, the same word the input uses; absent when the body has none), `rings` (a list of `{name, type, hotspots}` where `type` is a `RingType` value and `hotspots` is a list of `{mineral, count}`; present only when the call asked about rings or hotspots), `updated_at` and `age_days`.

The description also says: only bodies that players have scanned are known, so an empty result can mean "not scanned yet"; only bodies that can be landed on have material shares; hotspots belong to a body's rings; and it gives two example calls, one for a material and one for a hotspot.

When nothing matches, the hint says that unscanned bodies are not in the data.

### `internal/scenarios`

| ID | Call | `Check`: every row … | `WantRows` |
|---|---|---|---|
| B1 | `reference_system` `Sol`, `max_distance_ly` 50, `landable` true, `materials` `[{"name": "Polonium", "min_percent": 1}]` | has `landable` true, `distance_ly` at most 50, and a material named `Polonium` with `percent` at least 1; rows are in order of `distance_ly` | true |
| B2 | `reference_system` `Sol`, `max_distance_ly` 100, `signals` `[{"kind": "biological", "min_count": 3}]` | has `distance_ly` at most 100 and a signal with `kind` `biological` and `count` at least 3 | true |
| B3 | `reference_system` `Sol`, `ring_hotspots` `[{"mineral": "Painite"}]` | has a ring with a hotspot whose `mineral` is `Painite` and `count` is at least 1; rows are in order of `distance_ly` | true |

## Rules and traps

- Everything under "Rules and traps" in the plan file `03-find-stations-tool.md` applies. It is in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.
- **Body ids exceed 2^53.** Mercury's is 36028807496337771. Decode into `uint64`. A fixture with such an id proves it. Ids are not shown to the model.
- **The filter is `ring_signals`; the row has no such key.** Hotspots are under each ring's `signals`.
- **A hotspot count must be met by one ring.** Two rings with one Painite hotspot each do not satisfy a minimum of 2 (probes file, section 10). Verification checks the best ring, not the sum, and the tool's description says "in one ring".
- **Rounding must not turn a passing row into a failing one.** A share of 1.004 shown as `1.00` still satisfies "at least 1"; verification runs on the unrounded value, and a scenario's `Check` on a rounded one. Round shares so that a share at or above the asked minimum never shows below it.
- **A share above the real range returns nothing, and that is correct.** Polonium at 1.5% or more near Sol has no results. Zero rows is a normal answer.
- **Material shares are listed alphabetically**, not by size.
- **Live calls for this cycle total about 35**, one per second.

## Out of scope

- Stars as search targets, belts, atmosphere and volcanism filters, estimated scan values, and genus or landmark searches. The body search has many more filters; these are the ones the owner's questions need.
- Sorting by anything other than distance.
- Any change to the three existing tools, their schemas or their golden files.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | The two closed sets list their values in a fixed order and every value has a Spansh mapping | `search`: `TestClosedSetsAreStable/BodySignal` and `/RingType`; `spansh`: `TestEveryDomainValueIsMapped/BodySignal` and `/RingType` |
| 2 | `BodyQuery.Normalize` applies the defaults and rejects each kind of invalid input | `search`: `TestNormalizeBodyDefaults`, `TestNormalizeBodyRejects` with one subtest per case |
| 3 | Material, hotspot and subtype names resolve to Spansh's exact spelling, and an unknown one stops the search | `search`: `TestResolveBodyNames`, `TestUnknownBodyNameStopsSearch` |
| 4 | `VerifyBodies` accepts a correct page and rejects, one case each: a row beyond the distance; not landable when landable was asked; the wrong subtype; a missing material; a material below its share; a signal below its count; a hotspot mineral missing from every ring; a hotspot count met only by adding two rings together; no ring of an asked type; gravity above the limit; arrival above the limit; rows out of order | `search`: `TestVerifyBodiesAccepts`, `TestVerifyBodiesRejects` with one subtest per case |
| 5 | `Service.Bodies` runs the steps in order and returns no rows when verification fails | `search`: `TestServiceBodiesSteps`, `TestServiceBodiesReturnsNothingOnContractError` |
| 6 | Each bodies filter is built in exactly the verified shape; several materials, signals or hotspots are separate entries; several ring types are one entry | `spansh`: `TestBodyFilterBuilders` with one subtest per row of the filter table |
| 7 | Whole requests match their golden files for: Polonium on landable bodies; three or more biological signals; Painite hotspots; Metal Rich rings; an Earth-like world; two materials at once; a gravity limit; an arrival limit | `spansh`: `TestBodyRequestsMatchGolden` with one subtest per case |
| 8 | Recorded responses decode into the domain's types, including: an id above 2^53; a star with no gravity or materials; a body with rings and hotspots; a body with no rings; an empty result. Signal kinds and ring types arrive as domain values | `spansh`: `TestDecodeBodies` with one subtest per case |
| 9 | The five value lists decode from recorded responses | `spansh`: `TestDecodeBodyValueLists` |
| 10 | Through the real decoder and `search.Service`, a recorded response in which Spansh ignored the material filter produces a `SourceContractError` | `spansh`: `TestIgnoredBodyFilterIsCaught` |
| 11 | Each input property maps to the right query field, and a page maps to the specified output, including the rounding rule for shares and the conditions under which `materials`, `signals` and `rings` appear | `searchtools`: `TestFindBodiesBuildsQuery`, `TestFindBodiesBuildsOutput`, `TestShareRoundingNeverDropsBelowMinimum` |
| 12 | A search that finds nothing returns an empty list and the hint about unscanned bodies | `searchtools`: `TestFindBodiesZeroResults` |
| 13 | The tool's schema values come from `search`; the tool list and this tool's schema match their golden files | `searchtools`: `TestSchemaComesFromDomain`; `app`: `TestToolSchemasMatchGolden` (both) |
| 14 | Each of B1, B2 and B3 runs in-process against recorded data, passes its `Check`, and matches its golden output | `app`: `TestScenarios` with subtests `B1`, `B2`, `B3`, each (both) |
| 15 | Every question for a tool this server offers has a scenario | `app`: `TestEveryQuestionHasAScenario` |
| 16 | The largest possible answer fits the budget | `searchtools`: `TestLargestAnswerFitsBudget` |
| 17 | As a child process with the replay server behind it, the tool answers B1 | `cmd/elite-mcp`: `TestProcess` with the new subtest `find_bodies_answers` under both `newest` and `older` |
| 18 | Live: Spansh's lists hold `Polonium`, `Painite`, `Low Temperature Diamonds`, `Earth-like world`, the four ring types and the six mapped signal names | `spansh`: `TestLiveBodyLists` |
| 19 | Live, from Sol: each search of criterion 7 passes verification and returns at least one row | `spansh`: `TestLiveBodySearches` with one subtest per case |
| 20 | Live, through the built program: B1, B2 and B3 each return without error, pass their `Check`, and return at least one row | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `B1`, `B2`, `B3`, beside those of earlier cycles |
| 21 | Malformed input never panics | `spansh`: `FuzzDecodeBodies` |

Suggested split, as a hint: the `search` changes with their tests; then the `spansh` changes with fixtures and live contract tests; then the tool, the scenarios and the end-to-end tests.


## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 and 16 use the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 5, including each subtest listed. There is no `--- FAIL` line.
6. Run `go test ./internal/spansh/... -v`. The output has a `--- PASS:` line for every `spansh` test named in criteria 1 and 6 to 10, including each subtest. Every `TestLive…` test shows `--- SKIP`. There is no `--- FAIL` line.
7. Run `go test ./internal/searchtools -v`. The output has a `--- PASS:` line for `TestFindBodiesBuildsQuery`, `TestFindBodiesBuildsOutput`, `TestShareRoundingNeverDropsBelowMinimum`, `TestFindBodiesZeroResults`, `TestSchemaComesFromDomain/find_bodies` and `TestLargestAnswerFitsBudget/find_bodies`, and no `--- FAIL` line.
8. Run `go test ./internal/app -v`. The output has a `--- PASS:` line, under both `/newest` and `/older`, for `TestScenarios/B1`, `/B2`, `/B3`, for every scenario of earlier cycles (`S1` to `S3`, `M1` to `M3`, `P1` to `P3`), and for `TestToolSchemasMatchGolden/find_bodies`; and for `TestEveryQuestionHasAScenario`. There is no `--- FAIL` line.
9. For each of `find_stations`, `find_commodity_markets` and `find_ships_and_modules`, run `git cat-file -e origin/feat/searches:internal/app/testdata/schemas/<tool>.json`, then `git diff --exit-code origin/feat/searches -- internal/app/testdata/schemas/<tool>.json`. Every command exits 0 and prints nothing: each file exists on the base branch, and the earlier tools' contracts are unchanged. The first command matters because `git diff` also exits 0 for a path that does not exist. If the merged code keeps those golden files under other names, use those names in both commands.
10. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
11. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
12. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeBodies$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
13. Run `go test ./internal/spansh -run '^TestLive(BodyLists|BodySearches)$' -v -args -live`. Uses the network: about 20 read-only calls to spansh.co.uk, which can take two minutes. The output has a `--- PASS:` line for `TestLiveBodyLists` and each subtest of `TestLiveBodySearches`, and no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
15. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `find_bodies_answers`.
16. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 50 read-only calls to spansh.co.uk, which can take four minutes. The output has a `--- PASS:` line for `TestLiveScenarios/B1`, `/B2`, `/B3` and for every scenario of earlier cycles, and no `--- SKIP` line. Record in the results the logged time of each call. If Spansh cannot be reached, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. No copy of the server is installed on this PC during this run, so any match is a leak.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Go writes a failing fuzz input there, and none may be left behind.
19. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
