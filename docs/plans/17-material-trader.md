# Cycle 17: Material trader — `material_trade`

**Promote:** yes — one more complete tool; the fourteen earlier tools keep their behaviour, their schemas and their answers.

## Goal

Claude can answer "I need 10 more Datamined Wake Exceptions. What is the cheapest trade from what I hold?".

A material trader swaps one material for another at fixed rates. The tool works out, from what the player holds, which single material can pay for the one wanted, how many units that costs and what is left. When the call also carries an engineering plan, it never proposes spending a material the plan needs.

The rates are rules, not a table, and live in `internal/engineering` beside the roll rule.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 3.3 (who owns the trader's rates), 6 (the line "Rules, not tables") and 7 (the bullet on `material_trade`).
- `docs/research/reference-data-sources.md`, section 5.F: the rates, the sources that agree on them, and what cannot be traded.
- `docs/decisions.md`: "The test with the game running" (the caps).
- The code this cycle builds on: `internal/engineering` (`Entry`, `Needs`, and how it is tested), `internal/gamedata` (the materials table with its trader groups; `MaterialCap`; `FindMaterial`), `internal/commander` (`Tracker.EngineeringInputs`), `internal/statetools` (`engineering_plan`, and the function that resolves typed plan entries).

## Builds on

Everything merged through cycle 16. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers fourteen tools and `docs/acceptance-questions.md` holds forty-two questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/engineering` | The trader's rates, and the function that works out the options for a trade. |
| `internal/statetools` | The tool `material_trade`. |
| `internal/scenarios` | Scenario TR1, with one hand-built folder. |
| `internal/app` | The server instructions name the tool. Tests and golden files. |
| `cmd/elite-mcp` | Tests only. |
| `docs/acceptance-questions.md` | A section `material_trade` with TR1. |
| `docs/features.md` | The status row for the material trader says "Built"; a section for the tool. |
| `README.md` | The tool list gains the tool. |
| `CLAUDE.md` | The line for `engineering` names the trader's rates. |

No new package, no new import, no new table, no new journal line and no new question of the `Tracker`. The `archtest` table does not change, and nothing in `commander` or `journal` changes. `gamedata` gains at most one value: the largest cap a material can have.

## Contracts

No later cycle is written against this one. The contracts here are what the tool promises the model.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/engineering`: the rates

A trade pays with one material, the source, to get another, the target. Both come from the materials table.

- **A trader deals in one category.** Raw for raw, manufactured for manufactured, encoded for encoded. Two materials of different categories cannot be traded. <!-- PROTECTED -->
- **A material with no trader group cannot be traded,** as source or as target. <!-- PROTECTED -->
- **A material whose grade is in doubt cannot be traded for.** The rate depends on the grade.
- **Within one group:** one grade up costs 6 for 1; one grade down gives 3 for 1. <!-- PROTECTED -->
- **Across two groups of one category:** 6 for 1 at the same grade. <!-- PROTECTED -->
- **The factors multiply.** With `up` the number of grades the target is above the source, and `down` the number it is below: the source pays 6 to the power `up`, times 6 when the groups differ, and receives 3 to the power `down`. <!-- PROTECTED -->
- **A trade is made in batches, and a batch is that pair in lowest terms.** One grade down in another group is 6 for 3, so the batch is 2 for 1; two grades down in another group is 2 for 3.

```go
const MaxTradeOptions = 10

// TradeRate returns the trader's batch for paying with one material to
// get another: pay units of from give receive units of to. ok is false
// when the two cannot be traded for each other.
func TradeRate(from, to gamedata.Material) (pay, receive int, ok bool)
```

The whole table, for one group and for two, as `TradeRate` must give it. Rows are the source's grade, columns the target's, and a cell is "pay for receive":

Same group:

| Source | Target 1 | Target 2 | Target 3 | Target 4 | Target 5 |
|---|---|---|---|---|---|
| 1 | no trade | 6 for 1 | 36 for 1 | 216 for 1 | 1296 for 1 |
| 2 | 1 for 3 | no trade | 6 for 1 | 36 for 1 | 216 for 1 |
| 3 | 1 for 9 | 1 for 3 | no trade | 6 for 1 | 36 for 1 |
| 4 | 1 for 27 | 1 for 9 | 1 for 3 | no trade | 6 for 1 |
| 5 | 1 for 81 | 1 for 27 | 1 for 9 | 1 for 3 | no trade |

Another group of the same category:

| Source | Target 1 | Target 2 | Target 3 | Target 4 | Target 5 |
|---|---|---|---|---|---|
| 1 | 6 for 1 | 36 for 1 | 216 for 1 | 1296 for 1 | 7776 for 1 |
| 2 | 2 for 1 | 6 for 1 | 36 for 1 | 216 for 1 | 1296 for 1 |
| 3 | 2 for 3 | 2 for 1 | 6 for 1 | 36 for 1 | 216 for 1 |
| 4 | 2 for 9 | 2 for 3 | 2 for 1 | 6 for 1 | 36 for 1 |
| 5 | 2 for 27 | 2 for 9 | 2 for 3 | 2 for 1 | 6 for 1 |

"No trade" in the first table is a material for itself: one group holds one material of each grade.

### `internal/engineering`: the options

```go
type TradeRequest struct {
    Target   gamedata.Material
    Count    int            // units wanted, 1 or more
    Holdings map[string]int // by material symbol
    Reserved map[string]int // what a plan needs of each material; never spent
}

func Trade(req TradeRequest) TradeResult
```

- **An option is one source material paying for the target.** No option mixes two sources.
- **How much may be received.** The target's room is its cap less what the player holds. The count planned is the count asked, or the room when that is smaller; the result then says the count was cut and why. With no room, there is no option, and the result says the target is at its cap. <!-- PROTECTED -->
- **Batches.** An option takes the fewest batches that give at least the count planned. If those would pass the room, it takes the most batches that fit, and the option gives fewer than asked.
- **How much may be paid.** What the player holds of the source, less what `Reserved` names for it. **No option spends a material below what the plan needs.** <!-- PROTECTED -->
- A source that cannot pay for the fewest batches is still an option, when it can pay for at least one: it then takes the most batches it can pay for, and says it does not give the whole count.
- Each option says: the source; units paid; units received; whether that is the whole count planned; the batch; what the player holds of the source, what is kept for the plan, and what is left after the trade.
- **The order.** Options that give the whole count come first. Among those, the lowest cost first, where the cost of an option is the units paid times 6 to the power of the source's grade less one: every unit is counted as the grade 1 units it would take to trade up to it within a group. Between two of one cost, the one that pays fewer units; then by name. Options that do not give the whole count follow, the one that gives most first. <!-- PROTECTED -->
- At most `MaxTradeOptions` options are returned, with how many were left out.
- When there is no option, the result says which of these is why: the target cannot be traded; the target's grade is in doubt; the target is at its cap; nothing the player holds can pay for one batch.
- `Trade` changes none of its arguments, and gives the same result for the same arguments.

`Reserved` is `engineering.Needs` of the plan passed with the call (cycle 16), or empty.

### The tool `material_trade`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `material` | string, required | The material wanted, by name, matched loosely. |
| `count` | 1 to 300, required | How many more units are wanted. |
| `plan` | list of at most `engineering.MaxPlanEntries` entries, optional | An engineering plan, in the form `engineering_plan` takes. The trade then leaves alone what the plan needs. |

- **The schema of a `plan` entry is the schema of an `engineering_plan` entry: one definition in `statetools`, used by both tools.** The entries are resolved by the function cycle 16 wrote.
- The upper bound of `count` is the largest cap, which `gamedata` gives.
- **With a plan, the tool reads the player's state through `Tracker.EngineeringInputs`,** as `engineering_plan` does. **With no plan it reads through `Tracker.Materials`,** so that a call about one material does not walk back for a loadout it has no use for. No new question is added to the `Tracker`, and no new need: the needs are those of the question used.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `target` | `name`, `symbol`, `category`, `grade`, `held`, `cap`, `room` |
| `trader_kind` | Which kind of material trader deals in it: `raw`, `manufactured` or `encoded`. |
| `count_asked`, `count_planned` | The second is smaller when the room under the cap is. |
| `options` | One row for each, in the order above: `pay` (`name`, `symbol`, `grade`), `pay_count`, `receive_count`, `gives_whole_count`, `batch_pay`, `batch_receive`, `held`, `kept_for_plan`, `left_after` |
| `options_left_out` | Present when there were more than `engineering.MaxTradeOptions`. |
| `no_trade_reason` | Present when `options` is empty: `cannot_be_traded`, `grade_in_doubt`, `at_cap` or `nothing_to_pay_with`. |
| `holdings_as_of`, `changes_since_list` | As in `materials`. |

- `kept_for_plan` is present only when the call carried a plan that needs the source.
- A name that matches no material gets the closest names back, in an error result.
- When the materials are not known, the answer has no `options`, and `not_known` names the holdings.
- **When the plan names a fitted module and the loadout is not known, the answer has no `options`, and `not_known` names the loadout:** what the plan needs cannot be worked out, so nothing can be promised to be left alone. A plan that names only kinds of module does not need the loadout, and a loadout that is not known then changes nothing and is not named.
- **Which reason is given when two fit.** A target with no trader group is `cannot_be_traded`, whatever its grade. `grade_in_doubt` is for a target that has a trader group and a grade in doubt. No material of the table is in that state today, since every row in doubt has no group, so the tests of that reason build a `gamedata.Material` by hand. Then `at_cap`, then `nothing_to_pay_with`.
- An answer that uses a material row marked unsure carries the reason as a warning.
- **The description says:** what the tool works out; the rates, in one sentence: 6 for 1 a grade up, 1 for 3 a grade down, 6 for 1 between groups, multiplied together; that a trader deals in one kind of material only, and that some materials cannot be traded at all; that each option pays with one material; how the options are ordered, in the words of the rule above; that a plan passed with the call is left what it needs; that the tool reads the game's journal files and changes nothing; and one example call.
- The largest answer is `MaxTradeOptions` options with every name at 60 characters. It must fit the budget.

### Scenario

The cycle adds this section to `docs/acceptance-questions.md`, after the last tool's section, with these words:

`material_trade`:

| Id | Question | What it exercises |
|---|---|---|
| TR1 | I need 10 more Datamined Wake Exceptions. What is the cheapest trade from what I hold? | A grade up within a group; a source that cannot give the whole count; another category left out |

Only the table above goes in that file. The table below is for `internal/scenarios`. TR1 has the folder `trade`.

The folder: a login whose materials list holds 60 of `hyperspacetrajectories` (Eccentric Hyperspace Trajectories, the grade 4 of the group that Datamined Wake Exceptions is the grade 5 of), 30 of `adaptiveencryptors` (a grade 5 encoded material of another group), 12 of `disruptedwakeechoes` (the grade 1 of the target's group), 100 of `iron`, and none of `dataminedwake`. The materials are the game's own; every count is made up.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| TR1 | `material` `Datamined Wake Exceptions`, `count` 10 | `target.held` is 0 and `trader_kind` is `encoded`; `count_planned` is 10; the first option pays `hyperspacetrajectories` with `pay_count` 60, `receive_count` 10, `gives_whole_count` true and `left_after` 0; one option pays `adaptiveencryptors` with `pay_count` 30, `receive_count` 5 and `gives_whole_count` false; no option pays `iron` or `disruptedwakeechoes` | `target` is present, or `not_known` names the holdings; `options` or `no_trade_reason` is present when `target` is; in every option `pay_count` and `receive_count` are above 0 and `left_after` is not below 0 |

Sixty grade 4 units pay for ten grade 5 units at 6 for 1. Thirty units of the other group's grade 5 pay for five. Twelve of the grade 1 cannot pay for one unit, which costs 1,296; and iron is a raw material.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else,** but for one exception the owner approved on 2026-12-05: a symbol check may print a game code its table lacks. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **`statetools` does no arithmetic.** A rate, a batch, a count paid or a room worked out in `statetools` is a defect. `engineering` returns every figure the answer shows.
- **Whole numbers only.** Rates are pairs of whole numbers; no rate is a fraction held as a floating-point number. Reduce a batch with the greatest common divisor.
- **The trader's group is the table's.** This cycle writes no list of groups: `gamedata` gave each material its trader group in cycle 14.
- **A cap can be absent.** A material whose grade is in doubt has none, and is not traded for. As a source it can still pay, when it has a trader group.
- **No table and no decoder are added,** so this cycle has no cross-check, no symbol check and no fuzzing of a decoder. Its Validation says so by leaving those steps out; the live read, the replays and the guard still run, to show nothing was broken.
- **The instructions and the README must not say the server finds a trader for the player.** `find_stations` does that, when asked.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:** the golden list of tools names fourteen; `app`'s test of the instructions holds a map of tools to words. Look for others before the first full test run.
- **Fixture materials are the game's own names; every count is made up.**
- **No test waits real time,** no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- A trade that pays with two or more materials, or a chain of trades.
- Where the nearest trader of a kind is. `find_stations` answers that.
- Working out from a plan what to trade for. The model reads the shortfall in `engineering_plan` and asks for one material at a time.
- What a technology broker or an on-foot bartender gives.
- Any change to a table, to `commander` or to `journal`.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | The rate for every pair of grades, within a group and between two groups, is the cell of the two tables above | `engineering`: `TestTradeRateSameGroup` and `TestTradeRateOtherGroup`, each with one subtest for each of the 25 cells |
| 2 | Two materials of different categories, a material with no trader group, and a target whose grade is in doubt cannot be traded | `engineering`: `TestWhatCannotBeTraded` with subtests `other_category`, `source_with_no_group`, `target_with_no_group`, `target_grade_in_doubt`, `a_material_for_itself` |
| 3 | An option takes the fewest batches that give the count; a batch that overshoots is taken whole; the count is cut to the room; at the cap there is no option | `engineering`: `TestTradeBatches` with subtests `exact`, `overshoots_by_part_of_a_batch`, `cut_to_the_room`, `fewest_batches_would_pass_the_room`, `at_the_cap` |
| 4 | No option spends a material below what the plan needs; a source wholly needed by the plan is no option | `engineering`: `TestTradeNeverSpendsBelowThePlan` with subtests `part_is_kept`, `all_is_kept`, `no_plan` |
| 5 | A source that cannot give the whole count is listed with the most it can give; one that cannot pay for a batch is not listed | `engineering`: `TestTradePartialSources` with subtests `gives_part`, `cannot_pay_for_one_batch` |
| 6 | The order: whole count first; lowest cost first; fewer units between equals; then by name; partial sources last, the largest first; at most ten, with the number left out | `engineering`: `TestTradeOrder` with subtests `whole_count_first`, `lowest_cost_first`, `fewer_units_between_equals`, `name_breaks_the_last_tie`, `partial_sources_last`, `at_most_ten` |
| 7 | With no option the result says why, in each of the four cases; `Trade` changes none of its arguments | `engineering`: `TestNoTradeReason` with subtests `cannot_be_traded`, `grade_in_doubt`, `at_cap`, `nothing_to_pay_with`; `TestTradeChangesNoArgument` |
| 8 | For any holdings, plan and count: no option pays more than is free to spend, receives more than the room, or has a count below one | `engineering`: `FuzzTrade` |
| 9 | `material_trade` maps a result to the specified output | `statetools`: `TestMaterialTradeBuildsOutput` with subtests `whole_count`, `part_of_the_count`, `count_cut_to_the_room`, `at_cap`, `cannot_be_traded`, `with_a_plan`, `plan_with_loadout_not_known`, `plan_of_module_kinds_with_loadout_not_known`, `holdings_not_known`, `more_options_than_the_limit`, `row_in_doubt` |
| 10 | A name that matches no material gets the closest names in an error result; the schema's limits are the domain's; a `plan` entry has the schema of an `engineering_plan` entry, from one definition | `statetools`: `TestMaterialTradeUnknownMaterial`, `TestSchemaComesFromDomain/material_trade`, `TestPlanEntrySchemaIsShared` |
| 11 | The description meets the rules, states the rates, the order and what a plan protects, and its example is a call the tool accepts; the largest answer fits the budget; only listed fields reach the model | `statetools`: `TestDescriptionRules/material_trade`; `TestMaterialTradeDescriptionSaysItsRules` with subtests `rates`, `one_kind_of_trader`, `one_source_for_each_option`, `order`, `plan_is_left_alone`; `TestLargestAnswerFitsBudget/material_trade`; `TestOnlyListedFieldsReachTheModel/material_trade` |
| 12 | TR1 passes its `Check`, and the `Check` fails on an answer that breaks it; the stored folder is what its builder writes | `scenarios`: `TestChecks` with at least one passing and one failing case under `TestChecks/TR1/`; `TestStoredJournalsMatchTheirBuilders`; `TestLiveChecksNeverCarryAValue` |
| 13 | In-process, on a fixed clock: TR1 passes and matches its golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios/TR1` (both), beside the forty-two earlier ones |
| 14 | The schema matches its golden file; the golden list of tools names fifteen; the tool is read-only and not open-world; the instructions name the tool's kind of question | `app`: `TestToolSchemasMatchGolden/material_trade` and `/tool_list` (both); `TestToolAnnotations/material_trade`; `TestInstructionsNameEveryTool`; `TestInstructionsRules`; `TestServerOffersExactlyTheQuestionedTools` (both); `TestEveryQuestionHasAScenario` |
| 15 | As a child process, the tool answers TR1 from its folder moved in time | `cmd/elite-mcp`: `TestProcess` with the new subtest `material_trade_answers`, under both `newest` and `older` |
| 16 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 17 | Live: the reader, the symbol checks and the replays of earlier cycles still pass | `livecheck`: `TestLiveRead`, `TestLiveSymbols`, `TestReplayRecipes`, `TestReplayRolls`, `TestReplayMaterials`, `TestReplayLoadout` |
| 18 | Live, through the built program: TR1 returns without error and passes its `LiveCheck` | `cmd/elite-mcp`: `TestLiveState/TR1`, beside those of earlier cycles |
| 19 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: the rates and the trade function with their tests; then the tool with its scenario, the docs and the process and live tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 to 16 read the real journal folder of this PC, read-only. No step uses the network, and no step changes any shared state.
- This cycle adds no table and no decoder, so there is no cross-check step and no fuzzing of a decoder.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A live step prints counts only, except that a symbol check also prints a game code its table lacks. If a live step fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- Step 17 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/engineering -v`. The output has a `--- PASS:` line for every `engineering` test named in criteria 1 to 7, including each subtest listed; `TestTradeRateSameGroup` and `TestTradeRateOtherGroup` each have 25 subtests with a `--- PASS:` line. There is no `--- FAIL` line.
7. Run `go test ./internal/statetools -v`. The output has a `--- PASS:` line for every `statetools` test named in criteria 9 to 11, including each subtest listed and each test or subtest whose name ends `/material_trade`. There is no `--- FAIL` line.
8. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 12 to 14; under both `/newest` and `/older` for `TestScenarios/TR1` and for each of the forty-two earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`); and at least two `--- PASS:` lines whose name starts with `TestChecks/TR1/`. There is no `--- FAIL` line.
9. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly two lines, each starting with `A`: `schemas/material_trade.json` and `scenarios/TR1.json`. No earlier tool's schema and no earlier scenario's golden output changed.
10. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go internal/gamedata/data internal/commander internal/journal`. It exits 0 and prints nothing: no import rule, table, rule of state or decoder changed.
11. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the six lines reports coverage of 85.0% of statements or more.
12. Run `go test ./internal/engineering -run '^$' -fuzz '^FuzzTrade$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `material_trade_answers` and one `…_answers` subtest for each of the fourteen earlier tools; and for `TestLiveStatePrintsNoValue`. There is no `--- FAIL` line.
13. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the six tests and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`, and each line that starts `live symbols` has `unknown=0`. Record every `live` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
14. Run `go test ./internal/livecheck -run '^TestReplay(Recipes|Rolls|Materials|Loadout)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the four tests, and no `--- SKIP` line. In each of the lines that start `replay recipes:`, `replay rolls:`, `replay materials:` and `replay loadout:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record the four lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
15. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/TR1`, and for each subtest of earlier cycles (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`), and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took. If the output has the words `journal folder not found`, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
19. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
20. Run `grep -c "material_trade" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 0. Then run `grep -c "^| TR1 |" docs/acceptance-questions.md`. It prints `1`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `43`. Then run `grep -c "^### \`material_trade\` (built)" docs/features.md`. It prints `1`.
