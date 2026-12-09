# Cycle 10: Distance between two systems, `system_distance`

**Promote:** yes — a seventh complete tool; the six search tools keep their behaviour, their schemas and their answers.

## Goal

The server answers "how far is it from here to there, and how many jumps is that?" for two named systems: the straight-line distance in light years and, when the ship's jump range is given, the least number of jumps of that range the distance can be covered in.

Today no tool can say how far apart two systems are unless one of them happens to turn up in a search measured from the other. The figure the player needs before a long trip, how many jumps at least, is not available at all.

This is not a route plotter. It does not choose stars to jump between, and it does not know about fuel or boosts. The owner decided that on 2026-12-05 (`docs/decisions.md`, "More features, from a play session").

## Design details the owner approves with this plan

1. **The tool is named `system_distance`**, with the arguments `from_system`, `to_system` and `jump_range_ly`.
2. **No new package.** The distance lives in `search` and the tool in `searchtools`; the reason is under "What changes".
3. **A jump range must be at least 1 ly.** Without a floor, a range close to 0 gives a jump count too large to hold.
4. **`min_jumps` counts jumps of at most the range given, with no boost.** The description says that a real route can need more and that a boosted one can need fewer.
5. **Two acceptance questions are added**: D1 and D2, worded as in "Scenarios".

## Read first

- `CLAUDE.md`: the package layout and the import rule.
- `docs/plan.md`, sections 3 to 5 and 7: the architecture, how a search runs, and the test strategy.
- `docs/research/verification/spansh-probes.md`, section 4 (the system name lookup) and section 14, "Distance between two systems". Every Spansh fact this plan states comes from there.
- The code this cycle builds on:
  - `internal/search`: `System`, which already holds a system's coordinates; `Source.FindSystems`; `Service.resolveSystem`, the one rule for turning a name into a system; `UnknownSystemError`; the `Problem` values in `errors.go`; `checkRange` and `invalid` in `normalize.go`.
  - `internal/searchtools`: `Searcher`, `Register`, `toolError`, `problemText` and `unknownSystemText` in `errors.go`; any one tool file for the shape of a tool, `stars.go` being the newest.
  - `internal/scenarios/scenarios.go`, `check.go`, `rows_test.go` and `scenarios_test.go`: how a scenario is checked, and two tests that assume every tool is a search (see "Rules and traps").
  - `internal/app/app.go` (the server instructions) and the tests in `internal/app` that count tools and questions.

## Builds on

Everything merged through cycle 9. This plan needs cycle 9 for its counts only: before this cycle the server offers six tools, `docs/acceptance-questions.md` holds twenty-two questions, and `internal/app/testdata/scenarios/` holds twenty-two golden outputs. If the merged code has other counts, the code is right and this plan's numbers move with it.

Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | The distance between two systems: `System.DistanceTo`, `MinJumps`, the least jump range, the query, the result and `Service.Distance`. `UnknownSystemError` says which argument it is about. One new `Problem`: a number below its least value. |
| `internal/searchtools` | The tool `system_distance`. `Searcher` gains `Distance`. The text for an unknown system names the argument, and the new problem gets its text. |
| `internal/scenarios` | Scenarios D1 and D2; two check rules; two tests and one comment that no longer assume every tool is a search. |
| `internal/app` | The server instructions name the new tool. Tests and fixtures. |
| `cmd/elite-mcp` | Tests only. |
| `docs/acceptance-questions.md` | A `system_distance` section with questions D1 and D2, word for word as in "Scenarios" below. Its opening line, which calls every question a search question, is widened to fit. |
| `README.md` | The list of tools gains `system_distance`, and any count of tools in it is corrected. |
| `CLAUDE.md` | The two lines that describe `internal/search` and `internal/searchtools` each gain the words "the distance between two systems". |
| `docs/features.md` | The ledger of what is built and what is planned, which cycle 9 brought up to date as built. Its status row "Distance between two systems, and the least jumps at a range" changes from "Planned; plan approved" to "Built". A section `` `system_distance` (built) ``, shaped like the other built tools' sections, replaces "Planned additions to the searches", which then has nothing left in it. Under "Not planned", the route-planning line no longer calls the distance answer "planned", and the line about a full summary of one system drops its stale "(all planned)": cycle 9 built those three. |

`internal/spansh` does not change outside its test files: the lookup the tool needs is already there. No new package and no new import, so the `archtest` table does not change.

**Why no new package.** `search` already owns `System`, its coordinates, and the rule that a looked-up name is never taken on trust. The distance needs exactly those three things and nothing else. A package of its own would have to borrow all three or copy them, and a copy of the name rule is the thing this design exists to prevent. The tool goes in `searchtools` for the same reason: it reaches Spansh only through `search`, and it shares the error wording.

## Contracts

Where the code shows a name or shape below to be wrong or awkward, change it, and say what changed and why in the pull request description. No later plan depends on this one yet, so nothing here is marked protected. The rules in bold are the decisions; keep them.

### `internal/search`

```go
// MinJumpRangeLY is the least jump range a distance query may give.
const MinJumpRangeLY = 1

// DistanceTo returns the straight-line distance from a to b, in light years.
func (a System) DistanceTo(b System) float64

// MinJumps returns the least number of jumps of at most rangeLY light years
// that can cover distanceLY: the distance divided by the range, rounded up.
// A quotient that exceeds a whole number n by less than n/1e9 counts as n, so
// that floating-point error never adds a jump. It returns 0 when distanceLY
// is 0, and 0 when rangeLY is 0, which means no range was given.
func MinJumps(distanceLY, rangeLY float64) int

type DistanceQuery struct {
    From, To    string  // the two systems' names
    JumpRangeLY float64 // the range of one jump; 0 means not given
}

type SystemDistance struct {
    From, To    System  // as resolved, with the source's own spelling
    LY          float64 // the straight-line distance, not rounded
    JumpRangeLY float64 // as asked; 0 when not given
    MinJumps    int     // MinJumps(LY, JumpRangeLY)
}

func (q DistanceQuery) Normalize() (DistanceQuery, error)
func (s *Service) Distance(ctx context.Context, q DistanceQuery) (SystemDistance, error)
```

Behaviour:

- **`search` is the one place the distance and the jump count are worked out.** The tool works out neither. Where it has to decide how to show a figure, it calls `MinJumps`; it does not divide.
- `DistanceQuery.Normalize` trims both names and rejects an empty one; rejects a negative, NaN or infinite jump range (`checkRange`); and **rejects a range above 0 and below `MinJumpRangeLY`**, with a new `Problem` for a number below its least value. A range of exactly 0 means none was given. Its errors name the fields `From`, `To` and `JumpRangeLY`.
- `Service.Distance` normalises, resolves `From`, resolves `To`, and works out the result. **Both names go through the rule every search uses for its reference system**: an exact match, ignoring case and surrounding spaces, among what the source's lookup returns, and never its first result on trust. An invalid query makes no lookup.
- The same system named twice is not an error: the distance is 0 and so is the jump count.
- **`UnknownSystemError` says which argument the name came from**, so that the tool's text can name it. The four searches give it their reference system; `Distance` gives it `From` or `To`. How is the implementer's choice; the simplest is a `Field` holding the query field's Go name, as `InvalidQueryError` has.
- **`MinJumps` never adds a jump for a rounding error.** The allowance is relative: a quotient that exceeds a whole number n by less than n divided by a billion counts as n. So 290.29 ly at 10.01 ly is 29 jumps, although the division gives 29.000000000000004 in floating point. Any larger excess rounds up: 120.0001 ly at 60 ly is 3 jumps.

### The tool `system_distance`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `from_system` | string, required | A star system, by its exact name, for example Sol. |
| `to_system` | string, required | The other star system, by its exact name. |
| `jump_range_ly` | number, at least `search.MinJumpRangeLY`, optional | The range of one jump of the ship, in light years. When given, the answer includes `min_jumps`. |

Output:

| Property | Meaning |
|---|---|
| `from_system`, `to_system` | The canonical names of the two systems. |
| `distance_ly` | The straight-line distance, to two decimals. |
| `min_jumps` | The least number of jumps, none longer than `jump_range_ly`. Present only when `jump_range_ly` was given, and then present even when it is 0. |
| `data_source` | Where the coordinates come from. It does not say the data can be hours or days old, as the searches' text does: coordinates do not change. |

Rules:

- **`min_jumps` and `distance_ly` never disagree in an answer.** The count comes from the distance as it is, not as it is shown. Where `search.MinJumps` of the two-decimal figure would give another count, `distance_ly` is shown unrounded. The body and gravity figures of `find_bodies` follow the same rule about limits (`percentOut`, `gravityOut`).
- The tool is read-only and open-world, like the others: it calls Spansh for the lookups.
- **The error text for an unknown system names the argument it came from**: `from_system` or `to_system` here, `reference_system` in the six search tools. What a model reads from the six search tools does not change by a character.
- The other error texts are the ones the search tools already have (`toolError`), and the new problem has a text of its own.

The description says, with a first sentence that starts with what the tool does:

- that it gives the straight-line distance between two named systems and, with `jump_range_ly`, the least number of jumps;
- **what `min_jumps` counts and does not: jumps in a straight line, none longer than `jump_range_ly`.** A real route goes from star to star, so it can need more jumps; the game's galaxy map plots the real route. A boost from a neutron star or a white dwarf makes a jump longer than the range, so a boosted route can need fewer. **The description does not call `min_jumps` a lower bound without that second half**: with boosts it is not one;
- that both systems must be named, because the server does not know where the player is, and that the user should be asked for one that is missing;
- that it measures between systems, so for a station its system is named;
- and one example call with a jump range.

### Server instructions

The instructions gain a few words that name the new tool, such as "and the straight-line distance between two systems". The sentence that says every search needs a reference system stays true and stays.

### Scenarios

The cycle adds this section to `docs/acceptance-questions.md`, after the last tool's section, with these words:

| Id | Question | What it exercises |
|---|---|---|
| D1 | How far is Colonia from Sol, and how many jumps is that at 60 ly a jump? | Distance and the least number of jumps |
| D2 | How far is Achenar from Sol? | Distance alone |

Only the table above goes in that file. The table below is for `internal/scenarios`.

| ID | Call | `Check` | `WantRows` |
|---|---|---|---|
| D1 | `from_system` `Sol`, `to_system` `Colonia`, `jump_range_ly` 60 | `from_system` is `Sol`, `to_system` is `Colonia`, `distance_ly` is within 0.01 of 22000.47, `min_jumps` is 367 | false |
| D2 | `from_system` `Sol`, `to_system` `Achenar` | `from_system` is `Sol`, `to_system` is `Achenar`, `distance_ly` is within 0.01 of 139.45, and there is no `min_jumps` | false |

These checks state exact figures, which the search scenarios never do. That is right here: a system's coordinates do not change from day to day. Spansh gives Sol as 0, 0, 0, Achenar as 67.5, −119.46875, 24.84375 and Colonia as −9530.5, −910.28125, 19808.125 (probes, section 14).

## Rules and traps

- **The rules every tool follows are in the code and its tests.** The schema's bounds come from `search`; the handler leaves `Content` nil; an error the model can act on is a `toolkit.UserError`.
- **Per-tool tests are subtests named for the tool**: `TestSchemaComesFromDomain/system_distance`, `TestDescriptionRules/system_distance`, `TestLargestAnswerFitsBudget/system_distance`, `TestToolSchemasMatchGolden/system_distance`, `TestToolAnnotations/system_distance`. A test name that existed before this cycle proves nothing about it.
- **Two scenario tests assume every tool is a search.** `TestRowsReadsTheToolsList` fails for a scenario whose tool has no entry in `scenarios.rowsKeys`, and this tool's answer has no rows. `TestAllIsComplete` fails for a scenario whose call names no `reference_system`. Change both to say what is now true: a scenario's tool either has a rows property or has none on purpose, and a call names its systems, the reference system or the two ends. Do not give `system_distance` a made-up rows key to get past the first.
- **The scenario checks need two new rules.** `internal/scenarios/check.go` can require a result's own field to equal a value (`resultIs`). D1 and D2 also need "a number within a tolerance of a value" and "the field is absent".
- **One comment in `scenarios` becomes untrue.** `Scenario.Check`'s comment says a check never asserts a count, a name or a price, because those change daily. D1 and D2 assert exact figures, rightly. Say in the comment that a distance does not change.
- **Some tests assert the number of tools or of questions.** `app`'s `TestServerOffersTheSixTools` requires `docs/acceptance-questions.md` to name exactly six tools: rename it `TestServerOffersTheSevenTools` and change the count. `TestInstructionsNameEverySearch` holds a map of tools to words and fails for a tool it does not know. `TestToolSchemasMatchGolden/tool_list` compares the tools with `internal/app/testdata/tool_list.json`, which lists six. Look for others of this kind before the first full test run.
- **The fake behind the tools must grow.** `fakeSearcher` in `searchtools` does not compile until it has `Distance`. `Source` does not change, so the fakes in `search` and `spansh` do not.
- **`unknownSystemText` has `reference_system` written into it twice.** That is the text to make take the argument's name. `TestErrorWording` and its siblings build an `UnknownSystemError` by hand, without saying which argument it is about, and assert the text. Their asserted texts must stay as they are. Either an error that names no argument is worded as `reference_system`, or those tests' errors are given the reference system's field; say which in the pull request description. Either way, `Service` always says which argument it is: a search names its reference system and a distance names `From` or `To` (criterion 5). The fallback, if there is one, exists only for an error a test builds by hand.
- **Every `Problem` needs its text.** `problemText` in `internal/searchtools/errors.go` maps each problem to what the model reads. Add the new one, and look for a test that walks the problems.
- **The instructions have a size limit.** `TestInstructionsRules` requires them to stay under 2,000 characters.
- **The distance needs no tolerance; the jump count needs the one stated.** Spansh gives each coordinate as a multiple of 1/32 ly, which a `float64` holds exactly, so the sum of squares is exact and the root is correctly rounded. The division by the range is not exact, which is what the relative allowance of one part in a billion is for.
- **Choose test coordinates whose distance is a whole number**, such as 0, 0, 0 and 120, 0, 0, so that "exactly two jumps at 60" tests the boundary and not a rounding accident.
- **The lookup is fuzzy.** `Shinrata Dezra` returns `Shinrarta Dezhra` as its only result. A test must show that `Distance` refuses it for either end, as the searches do for the reference system.
- **A scenario's recorded set is two lookups and nothing else.** The lookup answers for Sol and Achenar are already recorded (see `internal/scenarios/testdata/S1/` and `Y2/`). Colonia's must be recorded: put it straight into `internal/scenarios/testdata/D1/`, and add no file under `internal/spansh/testdata/`, which Validation step 10 checks. A lookup answer is small; keep it whole, and say how it was recorded in the manifest. System names are the game's own.
- **The live test compares with Spansh's own figure.** A system search measured from a reference system gives each row's distance. A row's name must go back through the lookup to reach `Service.Distance`, and the lookup is fuzzy: near Sol there is a junk system named `Test` that it may not return by that name. Skip a row whose name does not resolve, and fail only when fewer than two rows could be compared.
- **No decoder is added**, so no fuzz target is.
- **Live calls for this cycle total about 15**, one per second.

## Out of scope

- A route: which stars to jump between, fuel, refuelling stops, boosts.
- The player's own position or ship. The jump range is an argument until milestone 2 can read it from the game's files.
- Distance to or from a station or a body.
- Any change to the six search tools, their schemas or their golden files.
- Any change to `internal/spansh` outside its test files.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | `System.DistanceTo` is 0 from a system to itself, is the same in both directions, and gives 139.4498 for Sol to Achenar and 22000.4740 for Sol to Colonia from the coordinates above, each to within 0.0001 | `search`: `TestSystemDistanceTo` with subtests `same_system`, `symmetric`, `sol_to_achenar`, `sol_to_colonia` |
| 2 | `MinJumps` gives 0 for no distance and 0 for no range; 2 for 120 ly at 60; 3 for 120 ly at 59.99; 3 for 120.0001 ly at 60; 1 for 120 ly at 120 and at 500; 367 for 22000.474 ly at 60; and 29, not 30, for 290.29 ly at 10.01 | `search`: `TestMinJumps` with one subtest per case, `rounding_error_adds_no_jump` among them |
| 3 | `DistanceQuery.Normalize` trims both names, keeps a range of 0 as not given, accepts a range of exactly `MinJumpRangeLY`, does not change its input, and rejects, one case each: an empty `From`; an empty `To`; a negative range; a range above 0 and below `MinJumpRangeLY`; a range that is not a number; an infinite range | `search`: `TestNormalizeDistanceDefaults`, `TestNormalizeDistanceRejects` with one subtest per case, `range_below_minimum` among them |
| 4 | `Service.Distance` resolves both names and returns the two systems, the distance and the jump count; names the same system twice without error; refuses a near match for either end; makes no lookup for an invalid query; and returns the source's error when a lookup fails | `search`: `TestServiceDistance` with subtests `two_systems`, `with_jump_range`, `same_system`, `near_match_from`, `near_match_to`, `invalid_makes_no_lookup`, `lookup_fails` |
| 5 | An unknown system's error says which argument it is about: the reference system for each of the four searches, and `From` or `To` for a distance | `search`: `TestUnknownSystemErrorNamesItsArgument` with subtests `stations`, `bodies`, `systems`, `stars`, `from`, `to` |
| 6 | Each input property maps to the right query field, and a result maps to the specified output: `min_jumps` absent without a range; present with one, 0 included; `distance_ly` to two decimals, and unrounded where rounding would contradict `min_jumps` | `searchtools`: `TestSystemDistanceBuildsQuery`, `TestSystemDistanceBuildsOutput` with subtests `without_range`, `with_range`, `same_system_with_range`, `rounding_keeps_the_count` |
| 7 | The text for an unknown system names `from_system` or `to_system` for this tool and `reference_system` for a search tool, with the lookup's names; an invalid argument, a range below the least, an outage and a contract breach each get their text | `searchtools`: `TestUnknownSystemTextNamesTheArgument` with subtests `reference_system`, `from_system`, `to_system`; `TestSystemDistanceErrorWording` with one subtest per kind of error, `range_below_minimum` among them |
| 8 | The tool's schema requires both systems and its `jump_range_ly` minimum is `search.MinJumpRangeLY`; its description meets the rules; it says `min_jumps` counts jumps no longer than the range, that a real route can need more and that a boosted one can need fewer; and its example is a call the tool accepts | `searchtools`: `TestSchemaComesFromDomain/system_distance`, `TestDescriptionRules/system_distance`, `TestSystemDistanceDescriptionQualifiesMinJumps` with subtests `no_jump_longer_than_the_range`, `can_need_more`, `boost_can_need_fewer` |
| 9 | The largest possible answer, with both names at their widest, fits the budget | `searchtools`: `TestLargestAnswerFitsBudget/system_distance` |
| 10 | The tool is read-only and open-world; its schema matches its golden file and the golden list of tools names seven; the golden files of the six search tools are unchanged | `app`: `TestToolAnnotations/system_distance`, `TestToolSchemasMatchGolden/system_distance` and `/tool_list` (both); Validation step 8 |
| 11 | D1 and D2 each run in-process against recorded data, pass their `Check`, and match their golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `D1`, `D2`, each (both), beside the twenty-two earlier ones; `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/D1/` and `/D2/`; Validation step 9 |
| 12 | A scenario's tool either has a rows property or is listed as having none, and every scenario's call names its systems | `scenarios`: `TestRowsReadsTheToolsList`, `TestAllIsComplete`, `TestEveryScenarioHasASet`, and the new `TestSystemDistanceScenariosHaveNoRows` |
| 13 | All twenty-four questions in `docs/acceptance-questions.md` have a scenario, the server offers exactly the seven tools that file names, and the server instructions name the new tool | `app`: `TestEveryQuestionHasAScenario`, `TestServerOffersTheSevenTools` (both), `TestInstructionsNameEverySearch`, `TestInstructionsRules` |
| 14 | End to end against recorded data: a misspelt `to_system` is answered with text that names `to_system` and the near match; and an empty `from_system`, and a `jump_range_ly` of 0.5, each send no request at all | `app`: `TestDistanceUnknownSystemEndToEnd` (both); `TestBadArgumentsSendNoRequest` with the new subtests `system_distance_empty_from` and `system_distance_range_below_minimum` (both) |
| 15 | Live: for at least two systems within 10 ly of Sol, and at least two within 10 ly of Colonia, the distance `Service.Distance` gives from the reference system equals, within 0.01 ly, the distance Spansh's own system search reports for that system. Colonia is there because its coordinates are large, which is where arithmetic would lose precision | `spansh`: `TestLiveDistanceMatchesSpansh` with subtests `near_sol`, `near_colonia` |
| 16 | As a child process with the replay server behind it, the tool answers D1 | `cmd/elite-mcp`: `TestProcess` with the new subtest `system_distance_answers` under both `newest` and `older` |
| 17 | Live, through the built program: D1 and D2 each return without error and pass their `Check` | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `D1`, `D2`, beside those of earlier cycles |

Suggested split, as a hint: the `search` changes with their tests; then the tool with its tests; then the scenarios, the end-to-end tests, the instructions and the docs.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 12 and 15 use the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- This cycle does not change the Spansh adapter, so the whole live contract suite is not run again. Step 12 runs the one new live test, and step 15 runs every scenario against the real Spansh.
- Step 16 fails if any `elite-mcp.exe` is running on this PC, whoever started it. The owner keeps Claude Desktop and Claude Code from running the server while this cycle runs.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 5, including each subtest listed. There is no `--- FAIL` line.
6. Run `go test ./internal/searchtools -v`. The output has a `--- PASS:` line for every `searchtools` test named in criteria 6 to 9, including each subtest listed, and for `TestErrorWording`: the six search tools' error texts are unchanged. There is no `--- FAIL` line.
7. Run `go test ./internal/app ./internal/scenarios -v`. The output has a `--- PASS:` line, under both `/newest` and `/older`, for `TestScenarios/D1` and `/D2`, for each of the twenty-two earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`), for `TestToolSchemasMatchGolden/system_distance` and `/tool_list`, for `TestServerOffersTheSevenTools`, for `TestDistanceUnknownSystemEndToEnd`, and for the two subtests of `TestBadArgumentsSendNoRequest` named `system_distance_empty_from` and `system_distance_range_below_minimum`; and for `TestToolAnnotations/system_distance`, `TestEveryQuestionHasAScenario`, `TestInstructionsNameEverySearch`, `TestInstructionsRules`, `TestChecks`, `TestRowsReadsTheToolsList`, `TestAllIsComplete`, `TestEveryScenarioHasASet` and `TestSystemDistanceScenariosHaveNoRows`. Under `TestChecks` there are at least two `--- PASS:` lines whose name starts `TestChecks/D1/` and two that start `TestChecks/D2/`. There is no `--- FAIL` line, and no line names `TestServerOffersTheSixTools`.
8. For each of `find_stations`, `find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_systems` and `find_stars`, run `git cat-file -e origin/feat/searches:internal/app/testdata/schemas/<tool>.json`, then `git diff --exit-code origin/feat/searches -- internal/app/testdata/schemas/<tool>.json`. Every command exits 0 and prints nothing: each file exists on the base branch, and the six search tools' contracts are unchanged. The first command matters because `git diff` also exits 0 for a path that does not exist. Then run `ls internal/app/testdata/schemas/system_distance.json`. It prints the path: the new tool has a golden schema.
9. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly two lines, for `D1.json` and `D2.json`, and each starts with `A`: the two are new, and no earlier scenario's golden output changed. Then run `ls internal/app/testdata/scenarios/ | wc -l`. It prints `24`.
10. Run `git diff --name-only origin/feat/searches -- internal/spansh/`. It prints at least one name, and every name it prints ends in `_test.go`: the adapter is unchanged outside its tests, and no fixture was added to it.
11. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
12. Run `go test ./internal/spansh -run '^TestLive(DistanceMatchesSpansh|SystemLookup)$' -v -args -live`. Uses the network: about 12 read-only calls to spansh.co.uk. The output has a `--- PASS:` line for `TestLiveDistanceMatchesSpansh`, for its subtests `near_sol` and `near_colonia`, and for `TestLiveSystemLookup`, and no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
13. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
14. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the seven tools, `system_distance_answers` among them.
15. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 95 read-only calls to spansh.co.uk, which takes three to eight minutes. The output has a `--- PASS:` line for all twenty-four scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`) and for `S1_older`, and no `--- SKIP` line. Record in the results the logged time of each call. If Spansh cannot be reached, this step could not run; it has not failed.
16. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
17. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
18. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
19. Run `grep -c "system_distance" docs/acceptance-questions.md README.md`. Each of the two lines ends in a number above 0. Then run `grep -c "distance between two systems" CLAUDE.md`. It prints `2` or more: both package lines say it. Then run `grep -c "^| D[12] |" docs/acceptance-questions.md`. It prints `2`. Then run `grep -c "^| [A-Z][0-9] |" docs/acceptance-questions.md`. It prints `24`. Then run `grep -c "Planned; plan approved\|Planned additions to the searches\|(all planned)" docs/features.md`. It prints `0` (`grep` exits 1 here, which is expected; judge by the text). Then run `grep -c "^### \`system_distance\` (built)" docs/features.md`. It prints `1`: the ledger says the tool is built.
