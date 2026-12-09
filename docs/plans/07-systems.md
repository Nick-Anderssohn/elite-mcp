# Cycle 7: Systems, `find_systems`

**Promote:** yes — the fifth and last tool of milestone 1; the first four are unchanged.

## Goal

The server answers questions about star systems near a named system: where a faction is in a given state, which systems have a given allegiance and security level, and which systems a Power controls and in what state.

This is the third kind of search, with its own query type, verification and request builder, built from the same parts as the station and body ones. After this cycle every question in `docs/acceptance-questions.md` has a tool and a tested scenario.

## Read first

- `docs/plan.md`, sections 4, 5 and 7.
- `docs/acceptance-questions.md`: questions Y1 to Y3.
- `docs/research/verification/data-apis.md`: working example 12, claims 30 to 32.
- `docs/research/verification/spansh-probes.md`: the systems value lists (section 1), section 5, the systems rows of section 7, and the systems row in section 8. Two facts there shape this cycle: a systems record is 20 to 85 KB because it embeds the system's bodies and stations, and the faction-state filter is only known to match a faction's main state.
- The plan files `03-find-stations-tool.md`, for the tool pattern and its "Rules and traps", and `06-bodies.md`, for how a second kind of search was added. Both are in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.

## Builds on

From cycles 2 to 6: `search.Service` and its steps, `search.Match`, `search.OpenVocabulary`, `Source.Names`, the limits, the typed errors; in `spansh` the typed filter builders, the range builder, the value-list cache, the system lookup and the decoding rules; `searchtools.Register`, the `Searcher` interface and the shared output envelope; `scenarios`; `toolkit.Add`.

If the merged code names any of these differently, use the merged names.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | The system query, system results, three closed sets, two open vocabularies, `Service.Systems`, `VerifySystems`. |
| `internal/spansh` | The systems search: request building, value lists, decoding. |
| `internal/searchtools` | The tool `find_systems`. `Searcher` gains `Systems`. |
| `internal/scenarios` | Scenarios Y1 to Y3. |
| `internal/app` | The server instructions name all five kinds of search. Tests and fixtures. |
| `cmd/elite-mcp` | Tests only. |
| `README.md` | The status line and a list of the five tools, one line each. |

No new package, so the `archtest` table does not change.

## Contracts

Where the code or Spansh's real responses show a name or shape below to be wrong or awkward, change it, and say what changed and why in the pull request description. The rules marked `PROTECTED` are decisions, and no change may weaken them.

### `internal/search`

Closed sets, each with its `All…()` function:

| Type | Values |
|---|---|
| `Allegiance` | `alliance`, `empire`, `federation`, `independent`, `pilots_federation`, `thargoid`, `guardian` |
| `Security` | `anarchy`, `low`, `medium`, `high` |
| `PowerState` | `exploited`, `fortified`, `stronghold`, `unoccupied` |

`OpenVocabulary` gains `VocabPower` and `VocabFactionState`.

```go
type SystemQuery struct {
    ReferenceSystem   string
    MaxDistanceLY     float64      // 0 means no limit
    Allegiances       []Allegiance // any of these
    Securities        []Security   // any of these
    FactionStates     []string     // some faction is in any of these states
    ControllingPowers []string     // controlled by any of these Powers
    PowerStates       []PowerState // any of these
    MinPopulation     int64        // 0 means no limit
    Limit, Page       int
}

type SystemInfo struct {
    ID                 uint64
    Name               string
    DistanceLY         float64
    Allegiance         Allegiance // empty when the source gives none, or one the domain does not know
    Government         string     // the source's own name, for display
    Security           Security   // empty as for Allegiance
    PrimaryEconomy     string     // the source's own name, for display
    Population         int64
    ControllingFaction string
    Factions           []FactionPresence
    ControllingPower   string     // the source's own name; empty without Powerplay
    Powers             []string
    PowerState         PowerState // empty without Powerplay
    PowerControlProgress float64 // a fraction of 1
    PowerReinforcement   int64
    PowerUndermining     int64
    UpdatedAt          time.Time
}

type FactionPresence struct {
    Name         string
    State        string   // the faction's main state
    ActiveStates []string // empty when the source gives none
    Influence    float64  // a fraction of 1
}

type SystemPage struct {
    Reference     System
    Systems       []SystemInfo
    Total         int
    TotalIsCapped bool
    Page, Limit   int
}
```

`Source` gains `Systems(ctx, q SystemQuery) (SystemPage, error)`. `Service` gains `Systems`, which runs the same steps as the other two. Systems are always sorted by distance.

Behaviour:

- `SystemQuery.Normalize`: applies the default limit; rejects a negative distance or population, an empty name, and a value outside a closed set.
- The open-name step resolves each Power against `VocabPower` and each faction state against `VocabFactionState`.
- `VerifySystems` checks every row against the query: the distance; the allegiance and the security level are among those asked for; some faction is in an asked state; the controlling Power and the Power state are among those asked for; the population; and that rows are in order of distance.
- **A row holds domain values wherever a query can filter on a closed set**, as in cycles 2 and 6: the adapter turns Spansh's `Empire` into `empire`, `High` into `high` and `Fortified` into `fortified` when it decodes, and `search` holds no copy of the mapping. A value the domain does not know, such as the two junk security values, decodes as empty. Power names and faction states are open vocabularies, in Spansh's exact spelling on both sides.
- **The faction-state check accepts a faction whose main state matches, and also one whose active states include a match.** Spansh's filter is only known to match the main state, and one check could not settle whether it also matches active states. Accepting both keeps verification from rejecting correct data whichever is true.
- **Rows reach a caller only after verification passes**, as for stations and bodies. <!-- PROTECTED -->

### `internal/spansh`

| Purpose | Request |
|---|---|
| System search | `POST {base}/api/systems/search` |
| Value lists | `GET {base}/api/systems/field_values/<field>` for `allegiance`, `security`, `power_state`, `controlling_power`, `minor_faction_presences` |

| Query field | Spansh filter |
|---|---|
| `Allegiances` | `"allegiance": {"value": [...]}` |
| `Securities` | `"security": {"value": [...]}` |
| `FactionStates` | one entry holding every state: `"minor_faction_presences": [{"state": {"value": [...]}}]`. Several values in one entry mean any of them. Two entries would mean one faction in each, which is not what is asked. |
| `ControllingPowers` | `"controlling_power": {"value": [...]}` |
| `PowerStates` | `"power_state": {"value": [...]}` |
| `MinPopulation` above 0 | `"population": {"comparison": "<=>", "value": [<min>, 1000000000000]}` |
| distance, sort, paging, reference | as for stations |

Value mappings, owned here:

| Domain | Spansh string |
|---|---|
| `Allegiance` | `Alliance`, `Empire`, `Federation`, `Independent`, `Pilots Federation`, `Thargoid`, `Guardian` |
| `Security` | `Anarchy`, `Low`, `Medium`, `High` |
| `PowerState` | `Exploited`, `Fortified`, `Stronghold`, `Unoccupied` |

The Power names are the `values` list of `controlling_power`. The faction states are `values.state` of `minor_faction_presences`.

Every value is checked against Spansh's list before the request is built. Spansh's `security` list also holds two junk values that are raw game text keys; they are not mapped and never sent.

Decoding: the keys and types are in the probes file, section 8. A system without Powerplay has none of the six Powerplay keys. An empty or junk system lacks `allegiance`, `government`, `security` and the faction list. A missing key is a zero value, not an error. The response type declares only the fields listed above: a systems record embeds the system's bodies and stations, and those are not decoded.

### The tool `find_systems`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `reference_system` | string, required | |
| `max_distance_ly` | number above 0, optional | |
| `allegiance` | list of `Allegiance` values | Any of them. |
| `security` | list of `Security` values | Any of them. |
| `faction_states` | list of strings | Free text, matched against Spansh's faction states, for example "Boom" or "Civil War". Some faction in the system is in any of them. |
| `controlling_power` | list of strings | Free text, matched against Spansh's Power names. Any of them. |
| `power_state` | list of `PowerState` values | Any of them. |
| `min_population` | integer from 1, optional | |
| `limit`, `page` | as in `find_stations` | |

Output: the same envelope as the other tools, with the rows under `systems`.

Each row: `name`, `distance_ly`, `allegiance` and `security` (the same domain values the input uses, such as `empire` and `high`; each absent when unknown), `government`, `primary_economy`, `population`, `controlling_faction`, `updated_at` and `age_hours`; and, only for a system with Powerplay, `controlling_power`, `powers`, `power_state` (a `PowerState` value), `power_control_percent` (one decimal), `power_reinforcement` and `power_undermining`.

`factions` is present only when the call gave `faction_states`. It lists only the factions that are in an asked state, each as `{name, state, active_states, influence_percent}`, with `active_states` absent when empty. This keeps a full page inside the result budget.

The description also says: a faction state is matched against each faction's main state; several values in a list mean any of them; Powerplay properties appear only for systems that have Powerplay; and it gives two example calls, one for a faction state and one for a Power.

### `internal/scenarios`

| ID | Call | `Check`: every row … | `WantRows` |
|---|---|---|---|
| Y1 | `reference_system` `Sol`, `max_distance_ly` 30, `faction_states` `["Boom"]` | has `distance_ly` at most 30 and a faction in `factions` whose `state` is `Boom` or whose `active_states` include `Boom`; rows are in order of `distance_ly` | true |
| Y2 | `reference_system` `Achenar`, `max_distance_ly` 50, `allegiance` `["empire"]`, `security` `["high"]` | has `allegiance` `empire`, `security` `high` and `distance_ly` at most 50 | true |
| Y3 | `reference_system` `Sol`, `max_distance_ly` 40, `controlling_power` `["Jerome Archer"]` | has `controlling_power` `Jerome Archer` and `distance_ly` at most 40 | true |

## Rules and traps

- Everything under "Rules and traps" in the plan file `03-find-stations-tool.md` applies. It is in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.
- **A systems record is large.** One inhabited system is 20 to 85 KB, so a page of 25 can reach 2 MB. That is inside the response size limit, but never decode the embedded `bodies` and `stations`.
- **Power names contain punctuation** (`A. Lavigny-Duval`, `Li Yong-Rui`). `Match` ignores case, spaces and punctuation, so "Lavigny Duval" must not resolve by accident to anything but the one Power; the tests prove what it resolves to.
- **Two kinds of "state".** `power_state` is a system's Powerplay state. A faction's state is a different thing. Keep the two apart in names and in the description.
- **Live calls for this cycle total about 30**, one per second.

## Out of scope

- Filters on government, economy, system state, Thargoid war state, colonisation and permits.
- Powerplay progress as a filter. The three progress values are shown, not searched.
- Sorting by anything other than distance.
- Faction names as a filter. Spansh offers no list to check a faction name against.
- Any change to the four existing tools, their schemas or their golden files.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | The three closed sets list their values in a fixed order and every value has a Spansh mapping | `search`: `TestClosedSetsAreStable/Allegiance`, `/Security` and `/PowerState`; `spansh`: `TestEveryDomainValueIsMapped/Allegiance`, `/Security` and `/PowerState` |
| 2 | `SystemQuery.Normalize` applies the defaults and rejects each kind of invalid input | `search`: `TestNormalizeSystemDefaults`, `TestNormalizeSystemRejects` with one subtest per case |
| 3 | Power names and faction states resolve to Spansh's exact spelling, and an unknown one stops the search | `search`: `TestResolvePowerNames`, `TestResolveFactionStates`, `TestUnknownPowerStopsSearch` |
| 4 | `VerifySystems` accepts a correct page, including a row matched only through an active state, and rejects, one case each: a row beyond the distance; the wrong allegiance; the wrong security level; no faction in an asked state; the wrong controlling Power; the wrong Power state; too small a population; rows out of order | `search`: `TestVerifySystemsAccepts`, `TestVerifySystemsRejects` with one subtest per case |
| 5 | `Service.Systems` runs the steps in order and returns no rows when verification fails | `search`: `TestServiceSystemsSteps`, `TestServiceSystemsReturnsNothingOnContractError` |
| 6 | Each systems filter is built in exactly the verified shape; several faction states are one entry | `spansh`: `TestSystemFilterBuilders` with one subtest per row of the filter table |
| 7 | Whole requests match their golden files for: a faction in Boom; Empire and high security together; a controlling Power; a Power with a Power state; a minimum population | `spansh`: `TestSystemRequestsMatchGolden` with one subtest per case |
| 8 | Recorded responses decode into the domain's types, including: a system with Powerplay; a system without it; a faction with active states; an empty system that lacks allegiance and factions; a system with a junk security value, which decodes as empty; an empty result. Allegiance, security and Power state arrive as domain values | `spansh`: `TestDecodeSystems` with one subtest per case |
| 9 | The five value lists decode from recorded responses, and the two junk security values are never mapped or sent | `spansh`: `TestDecodeSystemValueLists`, `TestJunkSecurityValuesAreNeverSent` |
| 10 | Through the real decoder and `search.Service`, a recorded response in which Spansh ignored the allegiance filter produces a `SourceContractError` | `spansh`: `TestIgnoredSystemFilterIsCaught` |
| 11 | Each input property maps to the right query field, and a page maps to the specified output: Powerplay properties only with Powerplay; `factions` only when states were asked for, holding only the factions that match | `searchtools`: `TestFindSystemsBuildsQuery`, `TestFindSystemsBuildsOutput` |
| 12 | The tool's schema values come from `search`; the tool list and this tool's schema match their golden files | `searchtools`: `TestSchemaComesFromDomain`; `app`: `TestToolSchemasMatchGolden` (both) |
| 13 | Each of Y1, Y2 and Y3 runs in-process against recorded data, passes its `Check`, and matches its golden output | `app`: `TestScenarios` with subtests `Y1`, `Y2`, `Y3`, each (both) |
| 14 | All fifteen questions in `docs/acceptance-questions.md` have a scenario, and the server offers exactly the five tools that file names | `app`: `TestEveryQuestionHasAScenario`, `TestServerOffersTheFiveTools` (both) |
| 15 | The largest possible answer (a full page in which every system has Powerplay and several matching factions) fits the budget | `searchtools`: `TestLargestAnswerFitsBudget` |
| 16 | The server instructions name all five kinds of search and still meet their rules | `app`: `TestInstructionsNameEverySearch`, `TestInstructionsRules` |
| 17 | As a child process with the replay server behind it, the tool answers Y3 | `cmd/elite-mcp`: `TestProcess` with the new subtest `find_systems_answers` under both `newest` and `older` |
| 18 | Live: Spansh's lists hold `Jerome Archer`, `Boom`, `Civil War`, the four mapped security values, the four Power states and the seven allegiances | `spansh`: `TestLiveSystemLists` |
| 19 | Live: each search of criterion 7 passes verification and returns at least one row. The Empire and high security case is measured from Achenar, within 50 ly; the others from Sol, within 50 ly | `spansh`: `TestLiveSystemSearches` with one subtest per case |
| 20 | Live, through the built program: Y1, Y2 and Y3 each return without error, pass their `Check`, and return at least one row | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `Y1`, `Y2`, `Y3`, beside those of earlier cycles |
| 21 | Malformed input never panics | `spansh`: `FuzzDecodeSystems` |

Suggested split, as a hint: the `search` changes with their tests; then the `spansh` changes with fixtures and live contract tests; then the tool, the scenarios, the end-to-end tests and the docs.


## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13, 14 and 17 use the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 5, including each subtest listed. There is no `--- FAIL` line.
6. Run `go test ./internal/spansh/... -v`. The output has a `--- PASS:` line for every `spansh` test named in criteria 1 and 6 to 10, including each subtest. Every `TestLive…` test shows `--- SKIP`. There is no `--- FAIL` line.
7. Run `go test ./internal/searchtools -v`. The output has a `--- PASS:` line for `TestFindSystemsBuildsQuery`, `TestFindSystemsBuildsOutput`, `TestSchemaComesFromDomain/find_systems` and `TestLargestAnswerFitsBudget/find_systems`, and no `--- FAIL` line.
8. Run `go test ./internal/app -v`. The output has a `--- PASS:` line, under both `/newest` and `/older`, for `TestScenarios/Y1`, `/Y2`, `/Y3`, for every scenario of earlier cycles (`S1` to `S3`, `M1` to `M3`, `P1` to `P3`, `B1` to `B3`), for `TestToolSchemasMatchGolden/find_systems` and `TestServerOffersTheFiveTools`; and for `TestEveryQuestionHasAScenario`, `TestInstructionsNameEverySearch` and `TestInstructionsRules`. There is no `--- FAIL` line.
9. For each of `find_stations`, `find_commodity_markets`, `find_ships_and_modules` and `find_bodies`, run `git cat-file -e origin/feat/searches:internal/app/testdata/schemas/<tool>.json`, then `git diff --exit-code origin/feat/searches -- internal/app/testdata/schemas/<tool>.json`. Every command exits 0 and prints nothing: each file exists on the base branch, and the earlier tools' contracts are unchanged. The first command matters because `git diff` also exits 0 for a path that does not exist. If the merged code keeps those golden files under other names, use those names in both commands.
10. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
11. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
12. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeSystems$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
13. Run `go test ./internal/spansh -run '^TestLive(SystemLists|SystemSearches)$' -v -args -live`. Uses the network: about 15 read-only calls to spansh.co.uk. The output has a `--- PASS:` line for `TestLiveSystemLists` and each subtest of `TestLiveSystemSearches`, and no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go test ./internal/spansh -run '^TestLive' -v -args -live`. Uses the network: about 85 read-only calls to spansh.co.uk, which takes three to six minutes. This is the whole live contract suite of cycles 2 to 7, run once more at the end of the milestone. Every `TestLive…` test and subtest shows `--- PASS:`, with no `--- SKIP` and no `--- FAIL`. If Spansh cannot be reached, this step could not run; it has not failed.
15. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
16. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the five tools.
17. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 60 read-only calls to spansh.co.uk, which takes three to five minutes. The output has a `--- PASS:` line for all fifteen scenarios (`S1` to `S3`, `M1` to `M3`, `P1` to `P3`, `B1` to `B3`, `Y1` to `Y3`) and for `S1_older`, and no `--- SKIP` line. Record in the results the logged time of each call and each process's time to its first answer. If Spansh cannot be reached, this step could not run; it has not failed.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. No copy of the server is installed on this PC during this run, so any match is a leak.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Go writes a failing fuzz input there, and none may be left behind.
20. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
