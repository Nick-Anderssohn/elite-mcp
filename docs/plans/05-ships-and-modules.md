# Cycle 5: Ships and modules, `find_ships_and_modules`

**Promote:** yes — a third complete tool; the first two are unchanged.

## Goal

The server answers "who sells this ship?" and "where is the nearest station selling this module, in this class and rating?", including several ships or modules at one stop, near a named system, using only shipyard and outfitting data that is recent.

## Read first

- `docs/plan.md`, sections 4, 5 and 7.
- `docs/acceptance-questions.md`: questions P1 to P3.
- `docs/research/verification/data-apis.md`: working examples 4 and 5, and claim 8.
- `docs/research/verification/spansh-probes.md`: the `ships` and `modules` value lists, "Spellings that differ from the game", "Several entries in one filter", and section 10. Three facts there shape this cycle: two entries in the `modules` list, or in the `ships` list, mean a station sells both; class and rating inside one entry must match on the same module; and the `outfitting_updated_at` filter works like the market one. One more fact matters for fixtures and timing: a station record with outfitting is about 90 KB, so a page of five is close to half a megabyte.
- The plan files `03-find-stations-tool.md`, for the tool pattern and its "Rules and traps", and `04-commodity-markets.md`, for open names and freshness, which this cycle reuses. Both are in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.

## Builds on

From cycles 2 to 4: `search.StationQuery`, `search.Station`, `search.Service` with its open-name step and freshness window, `search.Match`, `search.OpenVocabulary`, `Source.Names`, `VerifyStations`, the typed errors including `UnknownNameError`; in `spansh` the filter builders, the value-list cache and the range builder; `searchtools.Register` and the shared station properties; `scenarios`; `toolkit.Add` and `Def.Props`.

If the merged code names any of these differently, use the merged names.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | The ship and module parts of a station query, two more open vocabularies, their verification. |
| `internal/spansh` | The ship and module filters, two freshness filters, the name lists, the ship and module parts of a row. |
| `internal/toolkit` | Schema refinement for a property inside the items of a list of objects. |
| `internal/searchtools` | The tool `find_ships_and_modules`. |
| `internal/scenarios` | Scenarios P1 to P3. |
| `internal/app`, `cmd/elite-mcp` | Tests and fixtures only. |

No new package, so the `archtest` table does not change.

## Contracts

Later cycles are written against the names and shapes in this section, so keep them where you can. Where the code or Spansh's real responses show one to be wrong or awkward, change it, and say what changed and why in the pull request description; the reconciler brings later plans into line. The rules marked `PROTECTED` are decisions, and no change in this or a later cycle may weaken them.

### `internal/search`

```go
// OpenVocabulary gains VocabShip and VocabModule.

type ModuleFilter struct {
    Name   string // as the caller wrote it
    Class  *int   // nil means any class. 0 is a real class.
    Rating string // empty means any rating
}

type ShipOffer struct {
    Name  string
    Price int
}

type ModuleOffer struct {
    Name   string
    Class  int
    Rating string
    Price  int
}
```

`StationQuery` gains `Ships []string` and `Modules []ModuleFilter`. A station must sell every ship and every module asked for. `Station` gains `Ships []ShipOffer` and `Modules []ModuleOffer`, holding only the offers that answer the query, and `ShipyardUpdatedAt` and `OutfittingUpdatedAt`.

Limits and defaults, each stated once in `search`: the default age limit for shipyard and outfitting data is 30 days; module classes run from 0 to 8; ratings are the letters `A` to `I`, a closed set with its own `All…()` function, which the tool schema takes its list from.

Behaviour:

- **A query that asks for ships or modules always has a freshness window**, on the shipyard data, the outfitting data, or both, whichever it asks about. <!-- PROTECTED -->
- `Normalize`: applies the default age limit; rejects an empty ship or module name, a class outside 0 to 8, a rating outside `A` to `I`; rejects a query that combines the market part with ships or modules, because each kind of data has its own age limit and no tool needs the combination.
- The open-name step resolves each ship against `VocabShip` and each module name against `VocabModule`. An unknown name is an `UnknownNameError` and no search runs.
- `VerifyStations` gains: every row sells every ship asked for; for every module filter, the row has an offer whose name, and class and rating where given, all match **on the same offer**; the shipyard time lies inside the window when ships were asked for, and the outfitting time when modules were.

### `internal/spansh`

| Query | Spansh |
|---|---|
| each ship | its own entry: `"ships": [{"name": {"value": ["<exact name>"]}}, …]` |
| each module | its own entry: `"modules": [{"name": {"value": ["<exact name>"]}, "class": {"value": [<number>]}, "rating": {"value": ["<letter>"]}}, …]`. `class` and `rating` are written only when the filter gives them. |
| Freshness, ships | `"shipyard_updated_at": {"comparison": "<=>", "value": ["<from>", "<to>"]}` |
| Freshness, modules | `"outfitting_updated_at"`, the same shape |
| Ship names | `GET {base}/api/stations/field_values/ships`; the names are `values.name` |
| Module names, classes, ratings | `GET {base}/api/stations/field_values/modules`; `values.name`, `values.class`, `values.rating` |

A row's `ships` entries carry `name` and `price`; its `modules` entries carry `name`, `class`, `rating` and `price`. The adapter keeps only the entries that answer the query.

The rule from cycle 2 holds for every value written here: a ship name, a module name, a class and a rating are each checked against Spansh's list before the request is built.

### `internal/toolkit`

`Def.Props` gains a way to refine a property of the items of a list of objects: the key `modules.rating` refines the `rating` property of each item of `modules`. A key that matches nothing is still an error from `Add`.

### The tool `find_ships_and_modules`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `reference_system` | string, required | |
| `ships` | list of strings | Free text, matched against Spansh's ship names. The station must sell every one. |
| `modules` | list of objects | The station must sell every one. Each has `name` (string, required, free text), `class` (integer from 0 to 8, optional) and `rating` (one of `A` to `I`, optional). |
| `max_age_days` | integer from 1 to the limit in `search`; default from `search` | How old the shipyard or outfitting data may be. |
| `max_distance_ly`, `large_pad_only`, `max_arrival_ls`, `location`, `include_fleet_carriers`, `limit`, `page` | as in `find_stations` | They mean the same and are built by the same code. |

A call must give at least one ship or one module. A schema cannot say that, so the tool checks it itself, before it builds a query, and tells the model which two properties it can use. The rule belongs to this tool and not to `search`: a station query with no ships and no modules is valid, and `find_stations` makes one on every call.

Output: the same envelope as `find_stations`, and the rows under `stations`. Each row has the station properties of `find_stations` (without `services`, `material_trader` and `technology_broker`), and:

- `ships`: a list of `{name, price_cr}`, present when ships were asked for, with `shipyard_updated_at` and `shipyard_age_days`;
- `modules`: a list of `{name, class, rating, price_cr}`, present when modules were asked for, with `outfitting_updated_at` and `outfitting_age_days`.

The description also says: names are matched loosely, so "Python Mk II" finds Spansh's `Python MkII`; a frame shift drive with supercruise overcharge is a separate module name from the plain one; class and rating are both optional; several ships and modules mean one station sells them all.

### `internal/scenarios`

| ID | Call | `Check`: every row … | `WantRows` |
|---|---|---|---|
| P1 | `reference_system` `Sol`, `ships` `["Python Mk II"]` | lists a ship named `Python MkII`; `shipyard_age_days` is at most 30; rows are in order of `distance_ly` | true |
| P2 | `reference_system` `Deciat`, `modules` `[{"name": "Frame Shift Drive", "class": 5, "rating": "A"}]` | has a module with `name` `Frame Shift Drive`, `class` 5 and `rating` `A` in one entry; `outfitting_age_days` is at most 30; rows are in order of `distance_ly` | true |
| P3 | `reference_system` `Sol`, `modules` `[{"name": "Fuel Scoop", "class": 6, "rating": "A"}, {"name": "Life Support", "class": 5, "rating": "D"}]`, `large_pad_only` true | has both modules, each matching in one entry; `largest_pad` is `large` | true |

## Rules and traps

- Everything under "Rules and traps" in the plan file `03-find-stations-tool.md` applies. It is in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.
- **Ship names are not spelled as in the game, and not consistently.** `Python MkII` and `Krait MkII` have no space; `Anaconda Mk II` has one. Never correct a spelling in code: match the caller's text against the list with case, spaces and punctuation removed.
- **`Python` and `Python MkII` are different ships.** A request for one must never match the other. The exact-name rule of cycle 4 covers it; the tests prove it.
- **Class 0 is a real class**, so "no class given" cannot be the number 0.
- **A station that sells a 6B scoop and a 5A scoop does not sell a 6A scoop.** Verification checks class and rating on one offer. A fixture with exactly that station proves it.
- **About 6% of module entries have no `price`.** A module offer without a price is still an offer; its price is shown as absent, not as 0.
- **Outfitting lists are long.** A recorded station can hold hundreds of modules. Trim each fixture to the modules the test needs plus a few others.
- **Live calls for this cycle total about 30**, one per second.

## Out of scope

- Sorting by price. Spansh's sort on a list field such as `ships` was never verified.
- Combining a commodity with ships or modules in one search.
- Ship and module statistics (jump range, mass, power). The tool finds where to buy, nothing more.
- Any change to the two existing tools, their schemas or their golden files.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | `Normalize` applies the shipyard and outfitting defaults and rejects each kind of invalid input, including a query that mixes the market part with ships or modules; a query with neither ships nor modules stays valid | `search`: `TestNormalizeShipsAndModulesDefaults`, `TestNormalizeShipsAndModulesRejects` with one subtest per case |
| 2 | A query that asks for ships or modules always has a freshness window on the right data | `search`: `TestShipAndModuleQueriesAlwaysHaveFreshnessWindow` |
| 3 | Ship and module names resolve to Spansh's exact spelling; `Python Mk II` resolves to `Python MkII` and never to `Python`; `Python` resolves to `Python`; an unknown name stops the search | `search`: `TestResolveShipNames`, `TestResolveModuleNames`, `TestUnknownShipStopsSearch` |
| 4 | `VerifyStations` rejects, one case each: a row missing an asked ship; a row missing an asked module; a row whose only matching name has another class; a row whose class and rating match only on different offers; shipyard data outside the window; outfitting data outside the window | `search`: `TestVerifyShipsAndModulesRejects` with one subtest per case; `TestVerifyShipsAndModulesAccepts` |
| 5 | The ship and module filters and the two freshness filters are built in exactly the verified shapes; `class` and `rating` are omitted when not given; class is written as a number | `spansh`: `TestShipAndModuleFilterBuilders` with one subtest per case |
| 6 | Whole requests match their golden files for: one ship; two ships; one module with class and rating; two modules; a ship and a module together | `spansh`: `TestShipAndModuleRequestsMatchGolden` with one subtest per case |
| 7 | The ship list and the module lists decode from recorded responses, and a row's ship and module offers decode from recorded rows | `spansh`: `TestDecodeShipAndModuleLists`, `TestDecodeShipAndModuleRows` |
| 8 | A class or rating that Spansh's list does not hold stops the search before any search request is sent | `spansh`: `TestUnknownClassOrRatingStopsSearch` |
| 9 | Through the real decoder and `search.Service`, a recorded response in which a row lacks the asked module produces a `SourceContractError` | `spansh`: `TestMissingModuleIsCaught` |
| 10 | A property inside the items of a list of objects can be refined, and a key that matches nothing is an error | `toolkit`: `TestSchemaRefinesItemsOfObjectList`, `TestAddRejectsUnknownItemProperty` |
| 11 | Each input property maps to the right query field, and a page maps to the specified output | `searchtools`: `TestFindShipsAndModulesBuildsQuery`, `TestFindShipsAndModulesBuildsOutput` |
| 12 | A call with neither ships nor modules reaches the model as a clear error naming the two properties, and no request is sent | `searchtools`: `TestFindShipsAndModulesNeedsOne`; `app`: `TestNeitherShipsNorModulesEndToEnd` (both) |
| 13 | The tool's schema values come from `search`; the tool list and this tool's schema match their golden files | `searchtools`: `TestSchemaComesFromDomain`; `app`: `TestToolSchemasMatchGolden` (both) |
| 14 | Each of P1, P2 and P3 runs in-process against recorded data, passes its `Check`, and matches its golden output | `app`: `TestScenarios` with subtests `P1`, `P2`, `P3`, each (both) |
| 15 | Every question for a tool this server offers has a scenario | `app`: `TestEveryQuestionHasAScenario` |
| 16 | The largest possible answer fits the budget | `searchtools`: `TestLargestAnswerFitsBudget` |
| 17 | As a child process on the real clock, the tool answers P2 and the answer passes P2's `Check`. As in cycle 4, the replay server is in its re-based mode and serves the files as if recorded one year earlier | `cmd/elite-mcp`: `TestProcess` with the new subtest `find_ships_and_modules_answers` under both `newest` and `older` |
| 18 | Live: Spansh's lists hold `Python MkII`, `Python`, `Anaconda`, `Frame Shift Drive`, `Fuel Scoop` and `Life Support`, the classes 0 to 8, and the ratings `A` and `D` | `spansh`: `TestLiveShipAndModuleLists` |
| 19 | Live, within 100 ly of Shinrarta Dezhra: an Anaconda search, a search for an Anaconda and a Python at one station, a 5A Frame Shift Drive search, and a search for a 6A Fuel Scoop with a 5D Life Support each pass verification and return at least one row | `spansh`: `TestLiveShipAndModuleSearches` with one subtest per case |
| 20 | Live, through the built program: P1, P2 and P3 each return without error, pass their `Check`, and return at least one row | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `P1`, `P2`, `P3`, beside those of earlier cycles |
| 21 | Malformed input never panics, with this cycle's recorded ship and module responses among the seeds. The fuzz target picks them up from the fixtures folder, as cycle 2 arranged | `spansh`: `FuzzDecodeStations`, `TestFuzzSeedsComeFromFixtures` |

Suggested split, as a hint: the `search` changes with their tests; then the `spansh` changes with fixtures and live contract tests; then the `toolkit` change, the tool, the scenarios and the end-to-end tests.


## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 and 16 use the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 4, including each subtest listed. There is no `--- FAIL` line.
6. Run `go test ./internal/spansh/... -v`. The output has a `--- PASS:` line for every `spansh` test named in criteria 5 to 9, including each subtest. Every `TestLive…` test shows `--- SKIP`. There is no `--- FAIL` line.
7. Run `go test ./internal/toolkit ./internal/searchtools -v`. The output has a `--- PASS:` line for `TestSchemaRefinesItemsOfObjectList`, `TestAddRejectsUnknownItemProperty`, `TestFindShipsAndModulesBuildsQuery`, `TestFindShipsAndModulesBuildsOutput`, `TestFindShipsAndModulesNeedsOne`, `TestSchemaComesFromDomain/find_ships_and_modules` and `TestLargestAnswerFitsBudget/find_ships_and_modules`, and no `--- FAIL` line.
8. Run `go test ./internal/app -v`. The output has a `--- PASS:` line, under both `/newest` and `/older`, for `TestScenarios/P1`, `/P2`, `/P3`, for every scenario of earlier cycles (`S1` to `S3`, `M1` to `M3`), for `TestToolSchemasMatchGolden/find_ships_and_modules` and `TestNeitherShipsNorModulesEndToEnd`; and for `TestEveryQuestionHasAScenario`. There is no `--- FAIL` line.
9. For each of `find_stations` and `find_commodity_markets`, run `git cat-file -e origin/feat/searches:internal/app/testdata/schemas/<tool>.json`, then `git diff --exit-code origin/feat/searches -- internal/app/testdata/schemas/<tool>.json`. Every command exits 0 and prints nothing: each file exists on the base branch, and the earlier tools' contracts are unchanged. The first command matters because `git diff` also exits 0 for a path that does not exist. If the merged code keeps those golden files under other names, use those names in both commands.
10. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
11. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
12. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeStations$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
13. Run `go test ./internal/spansh -run '^TestLive(ShipAndModuleLists|ShipAndModuleSearches)$' -v -args -live`. Uses the network: about 10 read-only calls to spansh.co.uk. The output has a `--- PASS:` line for `TestLiveShipAndModuleLists` and each subtest of `TestLiveShipAndModuleSearches`, and no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
15. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `find_ships_and_modules_answers`.
16. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 40 read-only calls to spansh.co.uk, which can take three minutes. The output has a `--- PASS:` line for `TestLiveScenarios/P1`, `/P2`, `/P3` and for every scenario of earlier cycles, and no `--- SKIP` line. Record in the results the logged time of each call. If Spansh cannot be reached, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. No copy of the server is installed on this PC during this run, so any match is a leak.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Go writes a failing fuzz input there, and none may be left behind.
19. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
