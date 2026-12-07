# Cycle 8: Stars, `find_stars`

**Promote:** yes — a sixth complete tool; the five existing tools keep their behaviour, and one sentence of one description is corrected.

## Goal

The server answers questions about stars near a named system: the nearest star of a given kind (a neutron star, a white dwarf, a black hole), the stars a ship can scoop fuel from, and whether a star is the one a ship arrives at.

Today a star can be found only by accident. `find_bodies` returns stars because nothing filters them out, and a search by one exact subtype name works. Nothing else does: there is no way to ask for stars only, for a family of stars, or for a system's main star; a star row carries no star data; and no test covers a star search. This cycle makes stars a search of their own, the fourth kind, built from the same parts as the other three.

## Read first

- `CLAUDE.md`: the package layout and the import rule.
- `docs/plan.md`, sections 3 to 5 and 7: the architecture, how a search runs, and the test strategy.
- `docs/research/verification/spansh-probes.md`, sections 11 and 12: what was checked live about stars. Every Spansh fact this plan states comes from there.
- The system search as built. It is the newest kind of search and the pattern to follow, file for file:
  - `internal/search`: `SystemQuery`, `SystemInfo`, `SystemPage`, `SystemQuery.Normalize`, `VerifySystems`, `Service.Systems`, and the closed sets in `vocab.go`.
  - `internal/spansh`: `Client.Systems`, `systemSearch`, the mappings in `vocab.go`, `mapped`, `decodeSystems`, and the tests in `systems_test.go` and `live_test.go`.
  - `internal/searchtools/systems.go` and `systems_test.go`; `common.go` for the shared arguments and the page envelope.
  - `internal/scenarios/scenarios.go` (scenario `Y3`) and `internal/scenarios/testdata/Y3/`.
- The body search as built, for the parts a star search shares with it: `Client.Bodies`, `bodySearch`, `bodyFilters` and `bodyRow` in `internal/spansh`. Stars come from the same Spansh endpoint as bodies.

## Builds on

Everything milestone 1 merged: `search.Service` and its steps, the limits, the typed errors; in `spansh` the typed filter builders, the value-list cache, the system lookup, `mapped` and the decoding rules; `searchtools.Register`, the `Searcher` interface, `originArgs`, `pageArgs` and the page envelope (`pageFacts`, `pageNav`, `searchKind`); `scenarios`; `toolkit.Add`; `mcptest`; `spanshtest`.

Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | The star query, star results, one closed set (`StarKind`), `Service.Stars`, `VerifyStars`. `Source` gains `Stars`. |
| `internal/spansh` | The star search: request building, the kind mapping, the body `type` value list, decoding. |
| `internal/searchtools` | The tool `find_stars`. `Searcher` gains `Stars`. One sentence of the `find_bodies` description is corrected and one added. |
| `internal/scenarios` | Scenarios T1 to T3. |
| `internal/app` | The server instructions name the sixth kind of search. Tests and fixtures. |
| `cmd/elite-mcp` | Tests only. |
| `docs/acceptance-questions.md` | A `find_stars` section with questions T1 to T3, word for word as in "Scenarios" below. |
| `README.md` | The list of tools gains `find_stars`, one line, as for the other five. |

No new package, so the `archtest` table does not change.

## Contracts

Where the code or Spansh's real responses show a name or shape below to be wrong or awkward, change it, and say what changed and why in the pull request description. No later plan depends on this one yet, so nothing here is marked protected. The rules in bold are the decisions; keep them.

### `internal/search`

One closed set, with its `All…()` function, in this order:

| `StarKind` value | The stars it holds |
|---|---|
| `o`, `b`, `a`, `f`, `g`, `k`, `m` | Stars of that spectral class, with their giants and supergiants |
| `brown_dwarf` | L, T and Y dwarfs |
| `t_tauri` | T Tauri stars |
| `herbig_ae_be` | Herbig Ae/Be stars |
| `carbon` | C, CJ and CN stars, and the MS-type and S-type stars the game's players group with them |
| `wolf_rayet` | Every Wolf-Rayet class |
| `white_dwarf` | Every white dwarf class |
| `neutron_star` | Neutron stars |
| `black_hole` | Black holes, the supermassive one included |

```go
// Scoopable reports whether a ship can scoop fuel from a star of kind k.
func (k StarKind) Scoopable() bool

// ScoopableStarKinds returns the kinds Scoopable holds for, in the order of
// AllStarKinds.
func ScoopableStarKinds() []StarKind

type StarQuery struct {
    ReferenceSystem string
    MaxDistanceLY   float64    // 0 means no limit
    Kinds           []StarKind // a star of any of these kinds; empty means any star
    MainStarOnly    bool       // only the star a ship arrives at
    MaxArrivalLS    float64    // 0 means no limit
    Limit, Page     int        // Limit 0 means DefaultLimit; Page is 0-based
}

type Star struct {
    ID              uint64
    Name            string
    SystemName      string
    Kind            StarKind // empty when the source names a subtype the domain does not know
    Subtype         string   // the source's own name, such as "White Dwarf (DA) Star"
    SpectralClass   string   // the source's own, such as "G2"; empty when it gives none
    LuminosityClass string   // the source's own, such as "V"; empty when it gives none
    MainStar        bool     // true for the star a ship arrives at
    DistanceLY      float64
    ArrivalLS       float64
    UpdatedAt       time.Time
}

type StarPage struct {
    Reference     System
    Stars         []Star
    Total         int
    TotalIsCapped bool
    Page, Limit   int
}
```

`Source` gains `Stars(ctx, q StarQuery) (StarPage, error)`. `Service` gains `Stars`, which runs the same steps as `Service.Systems`: normalise, resolve the reference system, search, verify. A star query has no open names, so there is no name-resolving step, and a star row has no list to trim.

Behaviour:

- **The scoopable kinds are `o`, `b`, `a`, `f`, `g`, `k` and `m`, and `search` is the one place that says so.** This is a fact of the game, not of Spansh, which has no such field; the giants and supergiants of those classes are scoopable too, and no other kind is (checked on 2026-12-05 against the community wiki's fuel scoop and star pages). The tool's description and the `scoopable` property of a row are both built from `Scoopable`; neither repeats the list.
- `StarQuery.Normalize`: trims the reference system and rejects an empty one; rejects a negative, NaN or infinite distance or arrival limit; rejects a kind outside the closed set and drops repeats (`uniqueInSet`); applies the paging rules (`normalizePaging`).
- `VerifyStars` checks every row against the query: the distance; the kind is one of those asked for; the star is a main star when `MainStarOnly` is set; the arrival distance; no more rows than the limit; and that rows are in order of distance. A breach is a `*SourceContractError`, as for the other kinds.
- **A row holds a domain value wherever a query can filter on a closed set**: the adapter turns Spansh's subtype into a `StarKind` when it decodes, and `search` holds no copy of the mapping. `Subtype` keeps Spansh's own name beside it, because it says more (which class of white dwarf).
- **Rows reach a caller only after verification passes**, as for the other three kinds.
- **A star search returns stars only.** The domain's `Star` has no type to check, so the source owns this: see the adapter's decoding rule.

### `internal/spansh`

| Purpose | Request |
|---|---|
| Star search | `POST {base}/api/bodies/search`, the body search's endpoint |
| Value lists | `GET {base}/api/bodies/field_values/type` (new) and `/subtype` (already read) |

| Query field | Spansh filter |
|---|---|
| every star search | `"type": {"value": ["Star"]}` |
| `Kinds` | `"subtype": {"value": [...]}`, holding every subtype of every kind asked for |
| `MainStarOnly` true | `"is_main_star": {"value": true}` |
| `MainStarOnly` false | no filter |
| `MaxArrivalLS` above 0 | `"distance_to_arrival"`, built by the one range builder, as the body search builds it |
| distance, sort, paging, reference | as for bodies |

The kind mapping, owned here. It is one kind to many subtypes, and each subtype belongs to exactly one kind:

| `StarKind` | Spansh subtypes |
|---|---|
| `o` | `O (Blue-White) Star` |
| `b` | `B (Blue-White) Star`, `B (Blue-White super giant) Star` |
| `a` | `A (Blue-White) Star`, `A (Blue-White super giant) Star` |
| `f` | `F (White) Star`, `F (White super giant) Star` |
| `g` | `G (White-Yellow) Star`, `G (White-Yellow super giant) Star` |
| `k` | `K (Yellow-Orange) Star`, `K (Yellow-Orange giant) Star` |
| `m` | `M (Red dwarf) Star`, `M (Red giant) Star`, `M (Red super giant) Star` |
| `brown_dwarf` | `L (Brown dwarf) Star`, `T (Brown dwarf) Star`, `Y (Brown dwarf) Star` |
| `t_tauri` | `T Tauri Star` |
| `herbig_ae_be` | `Herbig Ae/Be Star` |
| `carbon` | `C Star`, `CJ Star`, `CN Star`, `MS-type Star`, `S-type Star` |
| `wolf_rayet` | `Wolf-Rayet Star`, `Wolf-Rayet C Star`, `Wolf-Rayet N Star`, `Wolf-Rayet NC Star`, `Wolf-Rayet O Star` |
| `white_dwarf` | `White Dwarf (D) Star`, `(DA)`, `(DAB)`, `(DAV)`, `(DAZ)`, `(DB)`, `(DBV)`, `(DBZ)`, `(DC)`, `(DCV)`, `(DQ)`, each written as `White Dwarf (DA) Star` |
| `neutron_star` | `Neutron Star` |
| `black_hole` | `Black Hole`, `Supermassive Black Hole` |

That is 43 subtypes, the whole of what Spansh's subtype list held for stars on 2026-12-05.

Rules:

- Before the request is built, `Star` is checked against the `type` list and every subtype the request would carry against the `subtype` list. A mapped value missing from its list is a `*search.SourceContractError` and no search is sent, as for every other mapped value.
- **`is_main_star` is sent only as `true`.** Spansh writes a star that is not the main star as `false` in some records and as `null` in others, so a `false` filter would silently miss most of them.
- Decoding: `subtype` becomes a `StarKind` through the mapping read the other way, and a subtype the mapping does not hold decodes as an empty kind. `spectral_class`, `luminosity_class` and `is_main_star` are read as they are; a `null` or missing `is_main_star` is false. A missing key is a zero value, not an error.
- **A row whose `type` is not `Star` is a contract breach.** The adapter returns a `*search.SourceContractError` for the whole answer: it proves Spansh ignored the `type` filter.
- The response type declares only the fields listed in `search.Star`. Belts, mass, radius, temperature and age are not decoded.

### The tool `find_stars`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `reference_system` | string, required | As in the other tools. |
| `max_distance_ly` | number above 0, optional | |
| `kinds` | list of `StarKind` values | A star of any of them. Any star when absent. |
| `main_star_only` | boolean, default false | Only the star a ship arrives at when it jumps into the system. |
| `max_arrival_ls` | number above 0, optional | |
| `limit`, `page` | as in the other tools | |

Output: the same envelope as the other tools, with the rows under `stars`, nearest first.

Each row: `name`, `system`, `kind` (a `StarKind` value; absent when unknown), `subtype` (Spansh's name), `spectral_class` and `luminosity_class` (each absent when Spansh gives none), `main_star`, `scoopable` (absent when `kind` is), `distance_ly`, `arrival_ls`, `updated_at` and `age_days`.

The description says, with the rest of what every description says: what a kind is, with two or three examples; that a ship can scoop fuel from a star whose kind is one of the scoopable kinds, listed from `search.ScoopableStarKinds()`, and that asking for those kinds finds scoopable stars; that `carbon` holds MS-type and S-type stars as well as C, CJ and CN stars, and that a row's `subtype` tells them apart; what `main_star_only` means and why it matters (a star that is not the main star can be tens of thousands of light seconds from where the ship arrives); that rings and ring hotspots are not searched here, and that `find_bodies` searches them and includes stars; that only stars that players have scanned are in the data; and two example calls, one for a kind and one for scoopable main stars.

The empty-answer hint follows the other tools: it suggests raising or dropping each limit that was given, allowing more kinds when `kinds` narrows (use `narrows`), and setting `main_star_only` to false when it is true.

### The `find_bodies` description

`find_bodies` keeps returning stars. Ring and hotspot searches need them: brown dwarfs have rings, and those rings have hotspots (1,981 stars within 1,000 ly of Sol have a Painite hotspot). Its behaviour, its input schema's properties and its output do not change. Its description changes in two places:

- The sentence that says what leaves stars out now names every filter that does: `landable`, true or false; a gravity limit; a material; and a surface signal. Today it names only the first and the third. Each of the four was checked live on 2026-12-05, and criterion 19 keeps checking them.
- One sentence is added. It must not send a ring or hotspot search away, because `find_stars` cannot answer one. It says: to find stars by kind, or a system's main star, use `find_stars`; ring and hotspot searches here include stars, such as brown dwarfs with rings.

### Scenarios

The cycle adds this section to `docs/acceptance-questions.md`, after `find_systems`, with these words:

| Id | Question | What it exercises |
|---|---|---|
| T1 | Where is the nearest neutron star to Sol that is the main star of its system? | A kind; the main star only |
| T2 | Which white dwarfs are within 100 ly of Achenar? | A kind that is many subtypes; a distance limit |
| T3 | Which systems within 15 ly of Barnard's Star have a main star I can scoop fuel from? | The scoopable kinds; the main star only |

Only the table above goes in that file. The table below is for `internal/scenarios`; a copy of it in the questions file would be counted as three more questions.

| ID | Call | `Check`: every row … | `WantRows` |
|---|---|---|---|
| T1 | `reference_system` `Sol`, `kinds` `["neutron_star"]`, `main_star_only` true | has `kind` `neutron_star` and `main_star` true; rows are in order of `distance_ly` | true |
| T2 | `reference_system` `Achenar`, `max_distance_ly` 100, `kinds` `["white_dwarf"]` | has `kind` `white_dwarf` and `distance_ly` at most 100 | true |
| T3 | `reference_system` `Barnard's Star`, `max_distance_ly` 15, `kinds` the seven scoopable kinds written out as strings (`scenarios` imports no project package), `main_star_only` true | has `scoopable` true, `main_star` true and `distance_ly` at most 15 | true |

On 2026-12-05 these calls matched 10,000 or more, 14 and 36 stars.

## Rules and traps

- **The rules every tool follows are in the code and its tests.** Follow `find_systems`: the tool's schema values, limits and defaults come from `search`; defaults are applied by `Normalize`, never relied on from the SDK; a list in an answer is never `null` (the tests assert `"stars":[]` in the JSON text); the handler leaves `Content` nil; a zero-result page is a normal answer with a hint, not an error.
- **Per-tool tests are subtests named for the tool**: `TestSchemaComesFromDomain/find_stars`, `TestDescriptionRules/find_stars`, `TestLargestAnswerFitsBudget/find_stars`, `TestToolSchemasMatchGolden/find_stars`. Per-set tests are subtests named for the set: `TestClosedSetsAreStable/StarKind`, `TestEveryDomainValueIsMapped/StarKind`. A test name that existed before this cycle proves nothing about it.
- **Some tests assert the number of tools or of questions.** `app`'s `TestServerOffersTheFiveTools` requires `docs/acceptance-questions.md` to name exactly five tools, so adding the `find_stars` section to that file fails it until the test is changed. Rename it `TestServerOffersTheSixTools` and change the count. `TestInstructionsNameEverySearch` holds a map of tools to words and fails for a tool it does not know. `TestToolSchemasMatchGolden/tool_list` compares the tools with `internal/app/testdata/tool_list.json`, which lists five. Look for others of this kind before the first full test run.
- **A scenario's rows are found through a table of tools.** `scenarios.rowsKeys` names, for each tool, the property that holds its rows. Without an entry for `find_stars`, `Rows` returns nothing, and every T scenario fails its `WantRows` check in `app` and in `cmd/elite-mcp`. `TestRowsReadsTheToolsList` covers the table.
- **Three test fakes implement the interfaces that gain `Stars`**: `fakeSource` in `search`, `querySource` in `spansh` and `fakeSearcher` in `searchtools`. None compiles until it has the method.
- **The fixtures folder of a recorded answer is decided by its request path.** `answerKind` in `internal/spansh/fuzz_test.go` sends every answer of `/api/bodies/search` to `responses/bodies/`, and `TestFuzzSeedsComeFromFixtures/ManifestAnswersAreSeeds` fails for one that is anywhere else. A star answer has the same path as a body answer. The simplest course is to keep star answers in `responses/bodies/` and seed `FuzzDecodeStars` from that folder; the other is to make `answerKind` tell the two apart by the golden request. Do not add a `responses/stars/` folder without the second.
- **Every value list the adapter reads needs a recorded file.** `seededClient` loads one for each entry of `listFields`, so the new `type` list needs `responses/body_field_values/type.json`, recorded from the real endpoint.
- **Null is real here.** `bodyRow`'s comment says a field Spansh has no value for is a missing key, never null. That is not true of `is_main_star`, which is `null` in about a third of star records. Go decodes a JSON `null` into a `bool` as false without an error; a test must show it.
- **One kind is many subtypes.** `mapped` handles one string per value. The star mapping needs a one-to-many form with the same two guarantees: an unmapped kind is the caller's bug, and a mapped subtype missing from Spansh's list is a contract error. Write it once; do not copy `mapped`.
- **The mapping must be a partition.** If a subtype were listed under two kinds, decoding would be ambiguous. A test checks that no subtype appears twice.
- **A new Spansh subtype must be noticed.** A star subtype Spansh adds later decodes as an empty kind and is never searched for by kind. A live test fails when Spansh's subtype list holds a star subtype the mapping lacks; it recognises a star subtype by its name ending in `Star` or holding `Black Hole`.
- **The reference system of T3 has an apostrophe.** `Barnard's Star` goes through the system lookup like any other name.
- **Recorded data.** Record each scenario's set as the earlier sets were recorded (see the manifest of `internal/scenarios/testdata/Y3/`), with a manifest that says how. Star records are small; keep whole records where that is simplest. System and star names in the data are the game's own public names.
- **Coverage of `find_bodies` must not drop.** Its tests and scenario goldens stay as they are, apart from the description text and its golden schema.
- **Live calls for this cycle total about 25**, one per second.

## Out of scope

- A filter for one exact subtype, spectral class or luminosity class. The row shows all three.
- Star mass, radius, temperature and age, and a star's belts.
- Sorting by anything other than distance.
- A `scoopable_only` switch. The scoopable kinds are asked for as kinds.
- Removing stars from `find_bodies`, or any other change to its behaviour.
- Any change to the other four tools, their schemas or their golden files.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | `StarKind` lists its values in a fixed order, every value has at least one Spansh subtype, and no subtype belongs to two kinds. A subtype belongs to one of the scoopable kinds exactly when its name starts with that kind's letter in upper case followed by a space and `(`, as `M (Red dwarf) Star` does and `MS-type Star` does not: a subtype filed under the wrong kind would make a row claim a star is scoopable when it is not | `search`: `TestClosedSetsAreStable/StarKind`; `spansh`: `TestEveryDomainValueIsMapped/StarKind`, `TestEveryStarSubtypeHasOneKind`, `TestScoopableKindsHoldOnlyTheirLetter` |
| 2 | `Scoopable` holds for exactly `o`, `b`, `a`, `f`, `g`, `k` and `m`, and `ScoopableStarKinds` returns those in the order of `AllStarKinds` | `search`: `TestScoopableKinds` |
| 3 | `StarQuery.Normalize` applies the defaults, drops a repeated kind, does not change its input, and rejects each kind of invalid input | `search`: `TestNormalizeStarDefaults`, `TestNormalizeStarRejects` with one subtest per case |
| 4 | `VerifyStars` accepts a correct page, including a row of unknown kind when no kind was asked for, and rejects, one case each: a row beyond the distance; a kind not asked for; a row of unknown kind when kinds were asked for; a star that is not the main star when only main stars were asked for; a row beyond the arrival limit; more rows than the limit; rows out of order | `search`: `TestVerifyStarsAccepts`, `TestVerifyStarsRejects` with one subtest per case |
| 5 | `Service.Stars` runs the steps in order and returns no rows when verification fails | `search`: `TestServiceStarsSteps`, `TestServiceStarsReturnsNothingOnContractError` |
| 6 | Each star filter is built in exactly the verified shape: `type` is always sent; several kinds are one `subtype` filter holding every subtype of each; `is_main_star` is sent as true or not at all | `spansh`: `TestStarFilterBuilders` with one subtest per row of the filter table |
| 7 | Whole requests match their golden files for: a neutron star that is the main star; white dwarfs within a distance; the scoopable kinds with the main star only; an arrival limit; no kind at all | `spansh`: `TestStarRequestsMatchGolden` with one subtest per case |
| 8 | Recorded responses decode into the domain's types, including: a main star; a star whose `is_main_star` is `null`; one whose `is_main_star` is `false`; a white dwarf, whose kind is `white_dwarf` and whose subtype keeps its class; a star of a subtype the mapping lacks, which decodes with an empty kind; an id above 2^53; an empty result | `spansh`: `TestDecodeStars` with one subtest per case |
| 9 | The `type` value list decodes from a recorded response; `Star` missing from it, or a mapped subtype missing from the subtype list, stops the search with a `SourceContractError` and sends no search | `spansh`: `TestDecodeBodyTypeList`, `TestMissingStarMappedValueStopsSearch` with one subtest per case |
| 10 | Through the real decoder and `search.Service`, a recorded response in which Spansh ignored the subtype filter produces a `SourceContractError`; so does one that holds a planet | `spansh`: `TestIgnoredStarFilterIsCaught`, `TestPlanetInStarAnswerIsCaught` |
| 11 | Each input property maps to the right query field, and a page maps to the specified output: `kind` and `scoopable` absent for an unknown kind; `scoopable` true for a kind `Scoopable` holds for and false for one it does not; the two class properties absent when empty | `searchtools`: `TestFindStarsBuildsQuery`, `TestFindStarsBuildsOutput` |
| 12 | A search that finds nothing is a normal answer with an empty `stars` list and a hint that names each thing to widen, including more kinds when one kind is repeated and `main_star_only`; a domain error becomes the specified error text | `searchtools`: `TestFindStarsZeroResults` with one subtest per case, `TestStarsErrorWording` |
| 13 | The tool's schema values come from `search`, and the description's list of scoopable kinds is the one `search` returns; the description says that `carbon` holds MS-type and S-type stars and that `find_bodies` searches rings and hotspots; it meets the rules and its two examples are calls the tool accepts | `searchtools`: `TestSchemaComesFromDomain/find_stars`, `TestDescriptionRules/find_stars` |
| 14 | The largest possible answer (a full page, every name and class at its widest) fits the budget | `searchtools`: `TestLargestAnswerFitsBudget/find_stars` |
| 15 | The tool is read-only and open-world; its schema matches its golden file and the golden list of tools names six; the golden files of `find_stations`, `find_commodity_markets`, `find_ships_and_modules` and `find_systems` are unchanged; the one of `find_bodies` differs only in its description | `app`: `TestToolAnnotations/find_stars`, `TestToolSchemasMatchGolden/find_stars` and `/tool_list` (both); Validation steps 9 and 10 |
| 16 | Each of T1, T2 and T3 runs in-process against recorded data, passes its `Check`, and matches its golden output; every earlier scenario still does | `app`: `TestScenarios` with subtests `T1`, `T2`, `T3`, each (both), beside the fifteen earlier ones; `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/T1/`, `/T2/` and `/T3/`, `TestRowsReadsTheToolsList`, `TestAllIsComplete`, `TestEveryScenarioHasASet` |
| 17 | All eighteen questions in `docs/acceptance-questions.md` have a scenario, the server offers exactly the six tools that file names, and the server instructions name the star search | `app`: `TestEveryQuestionHasAScenario`, `TestServerOffersTheSixTools` (both), `TestInstructionsNameEverySearch`, `TestInstructionsRules` |
| 18 | The `find_bodies` description says that `landable`, a gravity limit, a material and a surface signal each leave stars out; it points at `find_stars` for a search by kind or for a main star, and says ring and hotspot searches include stars; `find_bodies` still answers B1 to B3 as before | `searchtools`: the new test `TestBodiesDescriptionSaysWhatLeavesStarsOut`, which fails on the description as it is before this cycle, and `TestDescriptionRules/find_bodies`; `app`: `TestScenarios/B1`, `/B2`, `/B3` (both), their golden outputs unchanged (Validation step 10) |
| 19 | Live: a body search for the subtype `M (Red dwarf) Star` within 30 ly of Sol returns at least one row when it has no other filter, and no row with each of: `landable` true; `landable` false; a gravity limit; a material; a surface signal. These are the filters the `find_bodies` description names | `spansh`: `TestLiveBodyFiltersThatLeaveStarsOut` with subtests `alone`, `landable_true`, `landable_false`, `gravity`, `material`, `signal` |
| 20 | Live: Spansh's `type` list holds `Star`; its subtype list holds every mapped subtype; and it holds no star subtype the mapping lacks | `spansh`: `TestLiveStarLists`, `TestLiveEveryStarSubtypeIsMapped` |
| 21 | Live: each search of criterion 7 passes verification and returns at least one row, and a search for each of the fifteen kinds alone returns at least one row of that kind | `spansh`: `TestLiveStarSearches` with one subtest per case, `TestLiveEveryKindFindsStars` with one subtest per kind |
| 22 | As a child process with the replay server behind it, the tool answers T1 | `cmd/elite-mcp`: `TestProcess` with the new subtest `find_stars_answers` under both `newest` and `older` |
| 23 | Live, through the built program: T1, T2 and T3 each return without error, pass their `Check`, and return at least one row | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `T1`, `T2`, `T3`, beside those of earlier cycles |
| 24 | Malformed input never panics | `spansh`: `FuzzDecodeStars`, its seeds taken from the fixtures folder that holds the star answers, as `TestFuzzSeedsComeFromFixtures` requires (see the trap about that folder) |

Suggested split, as a hint: the `search` changes with their tests; then the `spansh` changes with fixtures and live contract tests; then the tool, the scenarios, the end-to-end tests, the `find_bodies` description and the docs.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 14, 15 and 18 use the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- Step 19 fails if any `elite-mcp.exe` is running on this PC, whoever started it. The owner keeps Claude Desktop and Claude Code from running the server while this cycle runs.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 5, including each subtest listed. There is no `--- FAIL` line.
6. Run `go test ./internal/spansh/... -v`. The output has a `--- PASS:` line for every `spansh` test named in criteria 1 and 6 to 10, `TestScoopableKindsHoldOnlyTheirLetter` among them, including each subtest, and for `TestFuzzSeedsComeFromFixtures` and each of its subtests. Every `TestLive…` test shows `--- SKIP`. There is no `--- FAIL` line.
7. Run `go test ./internal/searchtools -v`. The output has a `--- PASS:` line for `TestFindStarsBuildsQuery`, `TestFindStarsBuildsOutput`, `TestFindStarsZeroResults` and each of its subtests, `TestStarsErrorWording`, `TestSchemaComesFromDomain/find_stars`, `TestDescriptionRules/find_stars`, `TestDescriptionRules/find_bodies`, `TestBodiesDescriptionSaysWhatLeavesStarsOut` and `TestLargestAnswerFitsBudget/find_stars`, and no `--- FAIL` line.
8. Run `go test ./internal/app ./internal/scenarios -v`. The output has a `--- PASS:` line, under both `/newest` and `/older`, for `TestScenarios/T1`, `/T2`, `/T3`, for every scenario of milestone 1 (`S1` to `S3`, `M1` to `M3`, `P1` to `P3`, `B1` to `B3`, `Y1` to `Y3`), for `TestToolSchemasMatchGolden/find_stars`, for `TestToolSchemasMatchGolden/tool_list` and for `TestServerOffersTheSixTools`; and for `TestToolAnnotations/find_stars`, `TestEveryQuestionHasAScenario`, `TestInstructionsNameEverySearch`, `TestInstructionsRules`, `TestChecks`, `TestRowsReadsTheToolsList`, `TestAllIsComplete` and `TestEveryScenarioHasASet`. Under `TestChecks` there are at least two `--- PASS:` lines whose name starts `TestChecks/T1/`, two that start `TestChecks/T2/` and two that start `TestChecks/T3/`: the parent test passes today without them. There is no `--- FAIL` line, and no line names `TestServerOffersTheFiveTools`.
9. For each of `find_stations`, `find_commodity_markets`, `find_ships_and_modules` and `find_systems`, run `git cat-file -e origin/feat/searches:internal/app/testdata/schemas/<tool>.json`, then `git diff --exit-code origin/feat/searches -- internal/app/testdata/schemas/<tool>.json`. Every command exits 0 and prints nothing: each file exists on the base branch, and those four tools' contracts are unchanged. The first command matters because `git diff` also exits 0 for a path that does not exist.
10. Run `git cat-file -e origin/feat/searches:internal/app/testdata/schemas/find_bodies.json`, then `git diff origin/feat/searches -- internal/app/testdata/schemas/find_bodies.json`. The first exits 0. In the second, exactly one line starts with a single `-` and exactly one with a single `+` (the `---` and `+++` header lines do not count), and both are the top-level `"description"` line of the file: the description changed and nothing else in the schema did. The `+` line contains `find_stars`; the `-` line does not. A diff that prints nothing fails this step, because it means the description was not changed. Then run `git diff --exit-code origin/feat/searches -- internal/app/testdata/scenarios/B1.json internal/app/testdata/scenarios/B2.json internal/app/testdata/scenarios/B3.json`, after `git cat-file -e` for each of the three paths. Every command exits 0 and the diff prints nothing: the body scenarios answer as before.
11. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
12. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
13. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeStars$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
14. Run `go test ./internal/spansh -run '^TestLive(StarLists|EveryStarSubtypeIsMapped|StarSearches|EveryKindFindsStars|BodyFiltersThatLeaveStarsOut)$' -v -args -live`. Uses the network: about 30 read-only calls to spansh.co.uk. The output has a `--- PASS:` line for each of the five tests and for each of their subtests, fifteen of them under `TestLiveEveryKindFindsStars`, and no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
15. Run `go test ./internal/spansh -run '^TestLive' -v -args -live`. Uses the network: about 115 read-only calls to spansh.co.uk, which takes three to seven minutes. This is the whole live contract suite, run once more with the star tests in it. Every `TestLive…` test and subtest shows `--- PASS:`, with no `--- SKIP` and no `--- FAIL`. If Spansh cannot be reached, this step could not run; it has not failed.
16. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
17. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the six tools, `find_stars_answers` among them.
18. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 70 read-only calls to spansh.co.uk, which takes two to five minutes. The output has a `--- PASS:` line for all eighteen scenarios (`S1` to `S3`, `M1` to `M3`, `P1` to `P3`, `B1` to `B3`, `Y1` to `Y3`, `T1` to `T3`) and for `S1_older`, and no `--- SKIP` line. Record in the results the logged time of each call. If Spansh cannot be reached, this step could not run; it has not failed.
19. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
20. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Go writes a failing fuzz input there, and none may be left behind.
21. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
22. Run `grep -c "find_stars" docs/acceptance-questions.md README.md`. Each of the two lines ends in a number above 0: the questions and the list of tools both name the new tool. Then run `grep -c "^| T[123] |" docs/acceptance-questions.md`. It prints `3`.
