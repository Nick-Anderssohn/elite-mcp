# What eight state answers left out

**Promote:** yes. Every property is whole when this merges, every sentence it makes untrue is changed in the same cycle, and nothing here names or needs later work.

## Goal

An answer shows what the request was matched on (`CLAUDE.md`, "Project rules"). Eight tools that read the player's own state leave a part of that out today. After this cycle:

1. `engineering_plan`, `material_trade` and `ship_cargo` say which ship the answer is of, by its type and id. The ship's name and ident are given only by `engineering_plan`, and only when the call gives `ship_id`, as today.
2. `exobiology_log` says when a death made the server take analysed data out of the log, and how much.
3. `stored_modules` and `materials` count what their filters left out because the value a filter asks about is not known.
4. `plotted_route` names the system the jumps left are counted from.
5. `material_trade` with a plan counts the materials that could pay but for the plan.
6. `engineers` names the kind of module `offers` was read as.

These are points 4 to 9 of `docs/decisions.md`, "2026-12-27 — What the answers left out".

## Background

- **A right answer about the wrong thing looks right.** A plan for a fitted drive does not say of which ship, so a player who changed ships gets a plan for the wrong one. `{"offers": "weapon"}` is read as Experimental Weapon Stabiliser, a kind no engineer works on, and the answer is an empty list with no reason.
- **An empty answer can hide a loss.** `{"unsold_only": true}` answers "nothing to sell" when the server itself took twelve analysed species out of the log for a death. That a death loses them is the server's own assumption, so the answer must say that the server did it, and never that the game did.
- **Each property appears only when it says something.** The rule is data with a strong tie to the request, and no more. So a count is given only above 0, a ship only when a ship was used, and what the request fixes is not repeated.
- **Why these two tools give a count, and not an entry of `not_known`.** `ship_loadout` names in `not_known` each module its `engineering` filter could not judge. There the game has not written the value yet and its next loadout line will, so the entry says what makes it write. No source tells the server a weapon's rating, a docking computer's class or a disputed material's cap, and nothing the player does will. So the server speaks one way: `not_known` for what the game has still to write, a count for what the server's tables do not hold.

## Read first

- `CLAUDE.md`, whole. The doc comments (`doc.go`) of `statetools`, `commander` (the sections on the cargo, the exobiology ledger and "What some questions need"), `engineering` (the material trader) and `scenarios`.
- `docs/decisions.md`: the section named above; under "Privacy", which names a state tool may return; and "2026-12-13 — The plan set from cycle 42: exobiology", point 2, the death rule.
- `internal/statetools`: `status.go` (`shipOutput`, `shipOutOf`, `shipPart`, `placePart`), `anothership.go`, `engineeringplan.go` (`planOutput`, `planShipOut`), `materialtrade.go`, `cargo.go`, `exobiologylog.go`, `storedmodules.go` (`keptStoredModules`), `materials.go` (`keeps`, `materialsOut`), `route.go`, `engineers.go` (`engineersQueryOf`), `loadout.go` (`filteredOut`), `signals.go` (`signalsSystemPart`, a part of its own name with the place's words). In its tests: `anothership_test.go`, `ship_names_test.go`, `tools_shared_test.go`, `status_test.go`, `envelope_test.go` (`eventTimes`), and the test file of each of the eight tools.
- `internal/commander`: `exobiology.go` (`die`, `State.Exobiology`, `addUnsold`), `route.go` (`judgeRoute`), `views.go` (`CargoView`, `EngineeringInputsView`, which carries the ship already), `tracker.go` (`Cargo`, `Route`). `internal/engineering/trade.go` (`Trade`, `tradeOption`).
- `internal/scenarios`: `scenarios.go`, `livecheck.go`, `journals_test.go` (`buildFleetFolder`, `buildMaterialsFolder`, `buildPlanFolder`, `buildEngineersFolder`, `buildExobiologyFolder`), `scenarios_test.go`, `livecheck_test.go`. `cmd/elite-mcp`: `process_test.go`, `livestate_test.go` (`markedAnswer`).

## Builds on

Written against `feat/searches` at `c97548c`, which holds cycles 1 to 51; its code is that of `899da8b`. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

This plan needs nothing that the three cycles before it in this run make. They change the six searches, `docs/tools.md`, `docs/features.md`, `docs/acceptance-questions.md`, `internal/app` and `internal/scenarios` with their golden files, and `cmd/elite-mcp`. Add to those files as merged and keep what is there.

## What was measured

On 2026-12-27, on a clean checkout of `526f2fd`; the sizes on a throwaway build of these changes, since deleted. No request was sent anywhere.

- **The largest answers,** in characters of 70,000. `exobiology_log` goes from 69,146 to 69,352, and nothing else fits there: a list of what was taken out would not. `ship_cargo` 28,599 to 28,703. `plotted_route` 27,658 to 27,737. `material_trade` 9,788 to about 9,924, `stored_modules` 41,979 to about 42,010 and `engineers` 29,170 to about 29,223, worked out from the widest values. `engineering_plan` stays at 60,308 and `materials` at 40,472: the largest answer of the first is one with `ship_id`, and that of the second one without a filter.
- **Descriptions,** in bytes of 4,000: `exobiology_log` 3,662, and 3,706 with the sentence of contract 3; `plotted_route` 1,565, and 1,592. The other six do not change; `engineering_plan` stands at 3,944.
- **What the tables do not hold.** 11 of the 147 materials have no cap, each with a grade or a cap the sources dispute; all have a category and a grade in the table. By the server's rules weapons, hull armour and utilities such as chaff and heat sink launchers have a class and no rating; docking computers, Supercruise Assist and the Detailed Surface Scanner have neither; shield boosters and manifest scanners have both.
- **What a word is read as.** `generator` is Shield Generator, `cell` Shield Cell Bank, `weapon` Experimental Weapon Stabiliser, which no engineer offers. The longest kind's name has 33 characters.
- **Not checked:** whether this PC's journals hold a death that took analysed data. No step depends on it.
- **Coverage today:** `commander` 98.8%, `engineering` 99.1%, `statetools` 97.2%, `scenarios` 96.0%.

## What changes

- **`internal/engineering`:** a trade's result counts the materials that a plan alone keeps from being an option (contract 2).
- **`internal/commander`:** the cargo view carries the ship flown; the exobiology ledger keeps what a death took out, and its view the figures of it; the route view carries the system the route was judged against, or why it is not known. No new question, need, event or warning kind.
- **`internal/statetools`:** the properties, texts and rules of contracts 1 to 6, in the eight tools.
- **`internal/scenarios`:** three new questions, `TR2`, `EN5` and `SM2`; more in the checks of existing ones; one more item in each of two stored journal folders (contract 7).
- **`internal/app/testdata`:** eight schema files and ten answers written again, three answers new.
- **`cmd/elite-mcp`:** `process_test.go` asks the new questions; `markedAnswer` gains the new properties.
- **Docs:** the package doc comments of `engineering`, `commander`, `statetools` and `scenarios`; `docs/tools.md`; `docs/acceptance-questions.md` (contract 8).

Nothing changes in any search package, `spansh`, `journal`, `gamedata`, `toolkit`, `livecheck`, `archtest`, the instructions of the server, `README.md`, `CLAUDE.md`, `NOTICE`, `go.mod` or `go.sum`. `commander_status`, `ship_loadout`, `stored_ships` and the other state tools answer as today.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves otherwise), build what works, keep the need each contract states, and report what the plan said, what you built and why. Preference is not a reason. Names this plan does not pin are yours to choose. The property names and the texts in quotation marks are read by a model and are pinned as written.

1. **Invariant: a ship's name and ident are in an answer of `engineering_plan` only when the call gave `ship_id`, and never in one of `material_trade` or `ship_cargo`.** <!-- PROTECTED --> They are personal values. Held by S1, S2 and S3 of step 9 and by the checks of `EP1` and `CG1`, whose folders give the ship a name.
2. **Invariant: no text says that the game removed exobiology data or that the player lost it as a fact.** <!-- PROTECTED --> That a death loses unsold data is the server's assumption. Held by S9.
3. **Invariant: what the tools give today stays as it is.** No row, total, order, reason or existing property changes its value, and a call that has nothing new to say answers as today, byte for byte. The one exception is `on_route` in contract 5. Held by step 6 and by the unchanged tests under "Traps".

### 1. Which ship

| Tool | `ship` is given | What it holds |
|---|---|---|
| `engineering_plan` with `ship_id` | as today | `type`, `type_code`, `name`, `ident`, `id`, as today |
| `engineering_plan` without `ship_id` | when an entry names a `fitted_module` | `type` and `id` |
| `material_trade` | when an entry of `plan` names a `fitted_module` | `type` and `id` |
| `ship_cargo` | always | `type` and `id` |

- The need: the model can say which ship the figures are of, and pass the id on. The id is the one `ship_loadout` and `engineering_plan` take in `ship_id`.
- A plan of `module_kind` entries alone uses no ship: without `ship_id` it gives none and lists none.
- A ship that is not known is listed in `not_known` as `ship`, in the words `ship_loadout` uses, wherever the table says it is given; a ship without an id is given by its type, with `ship.id` listed. In the short form nothing is said of a name or an ident, in the answer or in `not_known`.
- The ship is given also when the loadout is not known and there is no plan or no trade.
- `loadout_as_of` and `ship_in_storage` stay as they are: only with `ship_id`.
- What a ship's type and id are is worked out once for every tool, from the same snapshot as the figures.

| Where | Text |
|---|---|
| `engineering_plan`, `ship` | "The ship the plan is for: the ship of ship_id, or else the ship the player flies. Given when ship_id was given or an entry names a fitted_module; a plan of module_kind entries alone uses no ship. Without ship_id it holds type and id alone. Absent and listed in not_known when the ship is not known." |
| the same, `ship.type_code` | "The game's code of the ship's type. Given only with ship_id." |
| the same, `ship.name` | "The ship's name, as the player named it. Given only with ship_id. With ship_id, absent when the player has not named the ship, and then not listed in not_known; absent and listed in not_known when the journal has not given it." |
| the same, `ship.ident` | "The ship's ident: the player's own, or the one the game gave the ship. Given only with ship_id. With ship_id, absent and listed in not_known when the journal has not given it." |
| all three, `ship.type` | "The ship's type, by the name the journal gives it, or by its code when the journal gives none." |
| all three, `ship.id` | "The game's id of the ship among the player's ships, which ship_loadout and engineering_plan take in ship_id. Absent and listed in not_known when the journal has not given it." |
| `engineering_plan`, the argument `ship_id` | "The answer then gives ship and, when that loadout is known, loadout_as_of, and ship_in_storage for a ship in storage." becomes "The ship of the answer then has its name and ident too, and the answer gives loadout_as_of, when that loadout is known, and ship_in_storage for a ship in storage." The rest stays. |
| `material_trade`, `ship` | "The ship whose fitted modules the plan names, by type and id: the ship the player flies. Given only when an entry of plan names a fitted_module; absent and listed in not_known when the ship is not known." |
| `ship_cargo`, `ship` | "The ship whose hold this is, by type and id: the ship the player flies, which stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter. Absent and listed in not_known when it is not known." |

The three descriptions stay as they are. The sentence of `engineering_plan` on `ship_id` stays true, since the name and ident still leave the PC only then.

### 2. What a plan rules out: `material_trade`

- `options_ruled_out_by_plan`: how many materials are no option with what the plan keeps, and would be one, for at least one batch, if the plan kept nothing, with the same count and the same room under the cap. Counted by `engineering`, beside `OptionsLeftOut`, over every material.
- A material the plan only makes worse is an option, with `kept_for_plan`, and is not counted. One that could not pay without the plan either is not counted.
- Given only above 0, so never without a plan, nor when the trade was not worked out. `no_trade_reason` and its text stay as they are.
- Text: "How many more materials could pay but for plan: the player holds enough of each for one batch or more, and what the plan needs of it leaves too little. Such a material is in no option and not in options_left_out. Present only above 0."

### 3. What a death took out: `exobiology_log`

- A death (`Died`) goes on clearing what it clears today. The ledger now keeps each analysed run not sold that a death cleared, with the time of that death. An unfinished run and a dropped one, a dropped one with three samples too, are cleared as today and not kept.
- `removed_by_deaths` gives the figures of the runs so kept whose body passes `system` and `bodies`, by the same matching as the list of bodies. **`unsold_only` changes nothing of them:** it leaves out the very body whose only analysis a death took. They are the same on every page.
- The values are worked out as those of `unsold` are, in `commander`.
- A sale after the death changes nothing here: its item is in `unmatched_sales`, as today.
- Absent when there is no such run, and when the log is not known.

| Property | Text |
|---|---|
| `removed_by_deaths` | "What the server took out of the log for a death, by its own assumption that a death loses unsold data: the analysed species not yet sold, on the bodies that system and bodies keep, on every page and whatever unsold_only. One that was sold later after all is counted in unmatched_sales too. Samples of a species not yet analysed are taken out as well and not counted. Absent when no death took out an analysed species on those bodies, and when the log is not known." |
| `.species` | "How many analysed species were taken out." |
| `.base_value_cr` | "Their base values added up, of those with one, in credits, with no bonus." |
| `.values_not_known` | "How many of them have no base value, the table lacking their species. Present only above 0." |
| `.values_unsure` | "How many of the values added are ones the sources dispute. Present only above 0." |
| `.last_death_at` | "The time of the last death that took one of them out, in UTC, RFC 3339." |
| the constant `deathSentence` | "and such species leave the log. " becomes "and such species leave the log; removed_by_deaths counts the analysed ones. " The rest stays. |

### 4. What a filter could not judge: `stored_modules` and `materials`

Each gains one property, `left_out_not_known`. **An item is counted when no filter given rules it out on a value the server knows, and at least one filter given asks about a value the server does not know.** So one with two unknown values counts once, and one that a known value rules out is not counted.

| Tool | Filters | Not known to them |
|---|---|---|
| `stored_modules` | `module`, `class`, `rating` | A module's class or rating where its code tells none; all three for a module no table holds |
| `materials` | `category`, `grade`, `at_cap_only` | The cap of a material whose grade is in doubt, its grade being the table's, as today; all three for a material no table holds. One the player holds none of is at no cap, so `at_cap_only` rules it out. `names` only picks what is judged |

- **Each filter judges an item once: kept, ruled out or not known.** What is listed and what is counted both come from that, in one place in each tool, instead of the `continue`s of `keptStoredModules` and the returns of `keeps`. The need: the two cannot disagree.
- Counted over every page and given only above 0. What is listed, `total`, `total_kinds` and `stored_total` stay as today.

| Where | Text |
|---|---|
| `stored_modules`, `left_out_not_known` | "How many stored modules, on every page, were left out because the server does not know what a filter asks about, and nothing it knows of them rules them out: they may be what was asked for. It does not know the rating of most weapons, the class and the rating of a few modules such as a docking computer, Supercruise Assist or the Detailed Surface Scanner, or what a module its tables lack is. Present only above 0; a call without the filters lists them." |
| the argument `class` | "Only the modules of this class: the number of their size, 0 for a utility. One whose class the server does not know, such as a docking computer or Supercruise Assist, is left out; left_out_not_known counts it unless another filter rules it out. Any class when absent." |
| the argument `rating` | "Only the modules of this rating letter, A being the best. One whose rating the server does not know, such as most weapons or a docking computer, is left out; left_out_not_known counts it unless another filter rules it out. Any rating when absent." |
| `materials`, `left_out_not_known` | "How many materials were left out because the server does not know what category, grade or at_cap_only asks about, and nothing it knows of them rules them out: they may be what was asked for. It does not know the cap of a material whose grade is in doubt, or the category, grade and cap of one its table lacks. Present only above 0; a call without those three lists them." |
| the argument `category` | "Only materials of this category. One the server's table lacks is left out; left_out_not_known counts it unless another filter rules it out." |
| the argument `grade` | "Only materials of this grade, as the server's table gives it, a grade in doubt too. One the table lacks is left out; left_out_not_known counts it unless another filter rules it out." |
| the argument `at_cap_only` | "Only materials the player can hold no more of. One the player holds whose cap the server does not know is left out; left_out_not_known counts it unless another filter rules it out." |

### 5. Where the jumps are counted from: `plotted_route`

- `player_system`: the system the route was judged against, from the same snapshot, given whenever a route is plotted, on the route or not.
- When a route is plotted and that system is not known, `player_system` is left out and listed in `not_known` under that name, in the place's words, and **`on_route` is left out too**. Today it is `false` there, which says that the route was plotted from elsewhere, and nobody knows that. The stops are the whole route, as today, with no warning.
- With no route, or a route not known, neither is given and `player_system` is not listed.

| Where | Text |
|---|---|
| `player_system` | "The system the player is in, as the journal last gave it, which jumps_left, distance_left_ly and scoopable_stops_left are counted from when it is on the route. Given when a route is plotted; absent and listed in not_known when the system is not known." |
| `on_route` | "Whether the system the player is in is a stop of the route. False when the route was plotted from elsewhere. Absent when that system is not known." |
| `scoopable_stops_left` | "or of the whole route when the player is not on it." becomes "or of the whole route when the player is not on it or their system is not known." The rest stays. |
| `stops` | "or the whole route when the player is not on it." becomes "or the whole route when the player is not on it or their system is not known." The rest stays. |
| the description | "Jumps left are counted from the system the player is in. " becomes "Jumps left are counted from the system the player is in, which player_system names. " |

### 6. What `offers` was read as: `engineers`

`offers_read_as` is the English name of the one kind of module the word was read as, given whenever the call gives `offers`, also when no engineer is listed or the player's progress is not known.

| Where | Text |
|---|---|
| `offers_read_as` | "With offers: the kind of module offers was read as, by its English name. If that is not what the user meant, call again with the kind's full name." |
| the argument `offers` | It gains at its end: " offers_read_as says which kind it was read as." |

### 7. The questions

| Id | Question | Call and folder | What its check asserts beside the rows |
|---|---|---|---|
| `TR2` | "I need 3 more Rhenium. What can I trade for it and still have what my frame shift drive needs for grade 5 Increased Range with Mass Manager?" | `material_trade`: `material` Rhenium, `count` 3, `plan` the entry of `EP1`; the folder `plan` | No option, `nothing_to_pay_with`, `options_ruled_out_by_plan` 1 (the 2 Arsenic the plan needs), and `ship` exactly Asp Explorer and its id |
| `EN5` | "Which engineers can work on my generator, and to what grade?" | `engineers`: `offers` "generator"; the folder `engineers` | `offers_read_as` Shield Generator; Didi Vatermann and Elvira Martuuk to grade 3, Lei Cheung and Mel Brandon to 5 |
| `SM2` | "Which A-rated modules do I have in storage?" | `stored_modules`: `rating` A; the folder `fleet` | Three rows, `total` 3, `stored_total` 5, `left_out_not_known` 1, the beam laser |

- The folder `fleet` gains one stored module, a small fixed beam laser (`hpt_beamlaser_fixed_small`) at the station the list was written at, so `SM1` counts 5 stored. The folder `materials` gains 6 Ship Flight Data (`tg_shipflightdata`), encoded and of grade 3, whose cap is not known, so `MA2` counts 1 left out. `SM1` and `MA3` filter too and count none: what they leave out, a known kind or grade rules out. No other stored folder changes.
- `EP1`, `EP2`, `CG1` to `CG3` assert the ship as exactly a type and an id; `PR1` its `player_system`; `EX1` and `EX2` that one species of 5,853,800 credits was removed, with the death's distance from `as_of` as the folder `career`'s times are asserted; `EX3` to `EX5` that `removed_by_deaths` is absent, since the species was on Europa, which they do not ask for.
- The `LiveCheck` of every question of the eight tools holds the new properties to what any right answer has: `ship`, where the table of contract 1 gives it for that call, an object with a type, or listed; `player_system` a text, or listed, when a route is plotted; each count, when given, a whole number above 0; `removed_by_deaths`, when given, a species count above 0, values not below 0 and a time; `offers_read_as` a text. It asserts no figure and no name.

### 8. The documents

- **`internal/statetools/doc.go`:** a section `# What a filter leaves out because it is not known` with the rule under "Background" on `not_known` and a count, naming `ship_loadout` and the two tools; which tools show a ship by type and id alone, where it says today that `engineering_plan` gives `ship` "with `ship_id` alone"; and the other new properties in the sections of their tools.
- **`internal/commander/doc.go`** and **`internal/engineering/doc.go`:** what is new in each, naming the property it is for, `removed_by_deaths` and `options_ruled_out_by_plan`. **`internal/scenarios/doc.go`:** the three questions and what the two folders gained.
- **`docs/tools.md`:** the section of each of the eight tools says what its answer now gives. That of `exobiology_log`, `stored_modules`, `materials`, `material_trade`, `plotted_route` and `engineers` names the new property; that of `engineering_plan`, `material_trade` and `ship_cargo` says that the ship is given "by type and id". The last clause of `engineering_plan`'s, "the answer then names the ship", is replaced.
- **`docs/acceptance-questions.md`:** a row for each new question; `MA2`, `PR1`, `EP1`, `CG1` and `EX1` say what they now exercise too.

## Traps

- **No test, rule or step is weakened to get a pass.** A failure caused by something outside the repository is reported, not worked around. An existing test changes only where it asserts what this plan replaces, and each is recorded with the adjustments.
- **A `guard:` line with `hits` above 0 stops the work for the owner.** No agent edits, deletes or rewrites anything to clear it.
- **No personal data** in code, fixtures, docs, commit messages or pull request text: no commander name, account id, ship name, visited system or real journal line. The fixtures here use the folders' made-up names and well-known public systems.
- **A wrong tool description is a defect, not a nit.** Walk each text through every case: no ship known, a login still arriving, no plan, no route, a page past the last.
- **`shipOutOf` lists `ship.name` and `ship.ident` in `not_known`** when the journal has not given them. Used as it is for the short form, it names parts the answer never has.
- **`shipOutput`'s texts serve three tools.** The texts of contract 1 are true of `engineering_plan` alone, so that tool needs a shape of its own; `commander_status` and `ship_loadout` keep theirs, word for word.
- **The loop of `State.Exobiology` skips a body with nothing unsold under `UnsoldOnly`,** and each body whose only analysis a death took is one. What a death took is counted before that.
- **`markedAnswer` is one answer that passes every `LiveCheck`,** and its `ship` has a name, for `EP4`. So no `LiveCheck` may require that a ship has no name or that `ship` is absent; the stored folders' checks do that. `TR1` requires that there is no `kept_for_plan_note`, so what it forbids stays out of `markedAnswer`.
- **`askEveryScenarioOf` asks only the questions of its id's folder.** `TR2` is on the folder `plan`, not `TR1`'s, so it needs a call of its own; ask `TR2`, `EN5` and `SM2` each in a subtest named for its id.
- **`-update` on `TestStoredJournalsMatchTheirBuilders` rewrites every stored folder.** Only the two files of contract 7 may differ.
- **Tests that change on purpose.** `engineering`: none. `commander`: none. `statetools`: `TestEngineeringPlanOfAShip/left_out_asks_as_before` and `/the_ship_flown_by_its_id`; `TestTextsOfAnotherShip/engineering_plan_ship_id` and `/engineering_plan_properties`; `TestShipCargoBuildsOutput` and `TestPlottedRouteBuildsOutput`, whose views need a ship and a system; `TestExobiologyLogTexts/death` by its copy of the constant; `eventTimes`, which gains `last_death_at`; the field lists of `TestOnlyListedFieldsReachTheModel` for the eight tools; the cases of `TestLargestAnswerFitsBudget` for `exobiology_log`, `ship_cargo`, `plotted_route`, `material_trade`, `stored_modules` and `engineers`, each with its new properties at their widest. `app`: `TestAnotherShipThroughTheReader/engineering_plan_for_a_stored_ship`, which compares with a plan for the ship flown; the goldens of step 6. `scenarios`: `SM1`'s cases, and the right answer in `TestChecks` and `TestLiveChecks` of each question whose check gains an assertion by contract 7. `cmd/elite-mcp`: `TestLiveStatePrintsNoValue`, by `markedAnswer`.
- **Tests that must pass unchanged:** `TestTextsOfAnotherShip/engineering_plan_description`, `/material_trade` and `/ship_loadout_ship`; `TestShipTextsSayWhatANameAndAnIdentAre`, but for its comment that `engineering_plan` shows a ship only with `ship_id`; `TestShipWithNoName`; `TestMaterialTradePlanIsTheShipFlowns`; `TestExobiologyRuns`; `TestExobiologySales`; `TestTradeNeverSpendsBelowThePlan`; `TestNoTradeReason`; `TestNeeds`; `TestGameNewerThanChecked`; and the golden answers of `EP3`, `EP4`, `EP5`, `TR1`, `EX3`, `EX4`, `EX5`, `MA1`, `MA3`, `SS1` and `EN1` to `EN4`.
- **`elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's** and may be running. Never stop them and never build to the path of either.

## Out of scope

- **`loadout_as_of` without `ship_id`.** The decision is the ship's type and id. The loadout of the ship flown is patched with every line since, so its age says little.
- **The time the player's system was last seen,** in `plotted_route`: `as_of` is the newest line, and the game writes each jump. `commander_status` gives it.
- **Which species a death took, and on which bodies:** there is no room in the answer.
- **What a plan assumed,** its engineers and starting grades, in `material_trade`: `engineering_plan` takes the same entries and shows it.
- **The death rule, the sale matching, the reading of a typed word and the refusals:** none changes.
- **What the searches left out,** and any request to Spansh.
- **The record of the run:** `docs/status.md`, `docs/decisions.md`, `docs/plans/` and `docs/research/` are written by the session after the run, not by the cycle.

## Acceptance criteria

The labels are those of the Validation steps.

| # | Criterion | Proved by |
|---|---|---|
| 1 | Each answer names its ship as contract 1 says, and a name or ident only with `ship_id` (invariant 1) | S1 to S3 of step 9, C5 of step 8, `EP1`, `EP2`, `EP4`, `CG1` to `CG3`, `TR2` of step 11 |
| 2 | A plan's own effect on a trade is counted (contract 2) | G1 to G5 of step 8, S2 of step 9, `TR2` |
| 3 | What a death took out is counted, by body and not by `unsold_only`, and said to be the server's assumption (contract 3, invariant 2) | C1 to C4 of step 8, S4 and S9 of step 9, `EX1` to `EX5` |
| 4 | The two counts follow contract 4 | S5 and S6 of step 9, `SM2`, `MA2` |
| 5 | `plotted_route` names its system or says that it is not known (contract 5) | C6 of step 8, S7 of step 9, `PR1` |
| 6 | `engineers` names the kind it read (contract 6) | S8 of step 9, `EN5` |
| 7 | Every text stands as pinned | S9 of step 9, step 12 |
| 8 | Nothing else changed (invariant 3), and the import table stands | steps 6, 7 and 10 |
| 9 | The sizes hold | step 12 |
| 10 | The questions pass in process, through the built program and on the real journals | steps 11, 13 and 14 |
| 11 | The documents say what is built | step 17 |

## Suggested split

| Part | Files | Done when | Model |
|---|---|---|---|
| A. The figures | `internal/engineering`, `internal/commander`, their tests and `doc.go` | step 8 holds | Opus: it decides what a death took out under each filter, and what a plan alone rules out |
| B. The answers (after A) | `internal/statetools`, its tests and `doc.go` | steps 9, 10 and 12 hold, the goldens apart | Opus: every text is read by a model, and one of them guards a personal value |
| C. The questions, the goldens and the documents (after B) | `internal/scenarios`, `internal/app`, `cmd/elite-mcp`, `docs/` | steps 6, 11, 13, 14 and 17 hold | Opus: the live checks share one marked answer, and the checks are what later work is held to |

Estimated added lines: 250 of code, 120 of doc comments, 750 to 900 of tests, 250 golden.

## Manual checks after the run

- In the Claude app with the new build, ask what your frame shift drive still needs for grade 5 Increased Range. The answer should say which ship it is of, by its type and not by its name.
- Ask which A-rated modules you have in storage. If you have weapons or a docking computer in storage, the answer should say how many modules it could not judge.
- Ask which engineers work on "weapons" or on "generators". The answer should say which kind of module it looked up.
- If you ever died with unsold exobiology data in the last 180 days, ask what you have not sold. The answer should say that the server took data out for a death, and call that the server's own assumption.

The pull request's description must carry all of this section.

## Before running the validation

- Run every command from the root of this cycle's worktree, in the Bash tool (Git Bash), never PowerShell or cmd, with paths written `C:/...`. Every `go` command runs in the foreground with a timeout of 600000 ms, never in the background and never with `-race`.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's own programs and may be running. No step stops, builds or looks for either. The build to test is `bin/elite-mcp-dev.exe`.
- **Steps 8 and 9 list behaviours, each with a label, an input and its result.** For each one find the test that proves it in the package named, run it with `go test <package> -count=1 -v -run '^TestName$'` (add `/^subtest$` where it is a subtest), and require its own `--- PASS:` line. A test that loops over its cases without a subtest for each proves none of them. A behaviour with no test, or with a test that would pass if the result were wrong, fails the step. Record the test's name beside each label.
- Steps 14 and 15 read the real journal folder of this PC, read-only. If a test says that the folder was not found, that step could not run; it has not failed. No step needs the network.
- A line that a test logs carries a `file.go:NN:` prefix, so a step says that a line "holds" a text. `grep -c` exits 1 when it prints `0`.

## Validation

1. Run `go build ./...`. It exits 0.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/search internal/spansh internal/searchtools internal/match internal/upstream internal/config internal/buildinfo internal/toolkit internal/jumprange internal/gamedata internal/journal internal/livecheck internal/mcptest internal/archtest cmd/pack NOTICE go.mod go.sum`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata`. It prints exactly two lines, each `M`: `journals/fleet/Journal.2026-12-04T180000.01.log` and `journals/materials/Journal.2026-12-05T180000.01.log`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas internal/app/testdata/tool_list.json`. It prints exactly eight lines, each `M`, for the schemas of `engineering_plan`, `engineers`, `exobiology_log`, `material_trade`, `materials`, `plotted_route`, `ship_cargo` and `stored_modules`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios`. It prints exactly thirteen lines: `A` for `EN5.json`, `SM2.json` and `TR2.json`, and `M` for `CG1.json`, `CG2.json`, `CG3.json`, `EP1.json`, `EP2.json`, `EX1.json`, `EX2.json`, `MA2.json`, `PR1.json` and `SM1.json`. Then run `git diff origin/feat/searches -- internal/app/testdata/scenarios | grep -E '^-[^-]'`. It prints exactly one line, `-  "stored_total": 4,`: every other change to an answer adds to it.
7. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -count=1 -cover ./internal/engineering ./internal/commander ./internal/statetools ./internal/scenarios`. The first three lines report coverage of 95.0% of statements or more, the last 90.0% or more.
8. Behaviours of `./internal/engineering` (G) and `./internal/commander` (C); no network. G1: for 3 Rhenium with 2 Arsenic held and 5 kept for a plan, there is no option, the reason is `nothing_to_pay_with` and 1 material is ruled out by the plan; with nothing kept, Arsenic is an option and 0 are ruled out. G2: with 3 Arsenic held and 2 kept, it is an option that leaves 2, and 0 are ruled out. G3: with 60 Eccentric Hyperspace Trajectories held and 30 kept, for 10 Datamined Wake Exceptions, it is an option for 5 and 0 are ruled out. G4: with 12 Atypical Disrupted Wake Echoes held and 5 kept, for 10 Datamined Wake Exceptions, 0 are ruled out: they could not pay without the plan either. G5: for 3 Rhenium with 18 Iron held and none kept, and 2 Arsenic held and 2 kept, Iron is the one option and 1 is ruled out; a target at its cap gives 0. C1: a species analysed on a body, then a death at a time T: the ledger's list of the body holds no run, the unsold totals are 0, and what deaths took out is 1 species, its base value of the species table, and T. C2: with a second species analysed and a death at T2, and a third death at T3 with nothing analysed since, it is 2 species, both values and T2, not T3; a species the table lacks counts as one with no value known, and one whose value is disputed as one in doubt. C3: a species sold before the death, an unfinished one and a dropped one with three samples are not in it, and a death with nothing else gives none; a sale of a species after the death that took it is counted among the items matched to no analysis and leaves the figures as they were; the deaths of one commander are not in another's ledger. C4: with one species taken by a death on a body of one system and two on a body of another, the query for the first system gives 1, the query for the second body by name 2, a query for a name that is neither gives none, and the query for all gives 3; with "unsold only" each of the first and the last gives the same as without it, though neither body is then in the list. Each part of C2 to C4 is its own subtest. C5: the cargo view gives the ship `Status` gives, after a switch of ship the new one; with no ship known it says why, as `Status` does. C6: the route view gives the player's system for a route it is on and for one it is not on; with a login held and no place, it says that the place is not known, and why, and the stops are the whole route.
9. Behaviours of `./internal/statetools`, on a stand-in for the tracker; no network. S1, `engineering_plan`, each its own subtest: an entry with a `fitted_module` and no `ship_id` gives `ship` with exactly `type` and `id`, and neither `loadout_as_of` nor `ship_in_storage`; one plan with a `fitted_module` entry and a `module_kind` entry gives it too; a plan of `module_kind` entries alone gives no `ship` and lists none; with `ship_id`, also with `module_kind` entries alone, `ship` has the five properties it has today; a view whose ship has a marked name and ident, asked without `ship_id`, gives an answer that holds neither anywhere, and `not_known` holds neither `ship.name` nor `ship.ident`, also when the view gives no name and no ident; a ship not known lists `ship`, and the loadout once; a ship known with a loadout not known gives `ship` and lists `loadout` alone; a ship with no id gives its type and lists `ship.id`. S2, `material_trade`, each its own subtest: no plan, and a plan of `module_kind` entries alone, give no `ship` and list none; a plan with a `fitted_module` gives `ship` with exactly `type` and `id`, also when the loadout is not known and there is no trade; a marked name and ident are nowhere in the answer; G1's trade gives `options_ruled_out_by_plan` 1, and without its plan, and with the materials held not known, there is no such property. S3, `ship_cargo`: `ship` with exactly `type` and `id`; a marked name and ident nowhere in the answer; a ship not known listed as `ship` while the cargo is given as before. S4, `exobiology_log`: a view with 2 species taken out gives `removed_by_deaths` with its figures and the time, the same on page 0 and on a page past the last; `values_not_known` and `values_unsure` are given only above 0; with none taken out, and with the log not known, the property is absent. S5, `stored_modules`, with a 5A frame shift drive, a 4E power distributor, a small and a medium beam laser, a docking computer and a module no table holds in storage, each its own subtest: `rating` A gives the drive and `left_out_not_known` 4, with `limit` 1 too; `class` 5, the drive and 2; `class` 5 with `rating` A, the drive and 2, since a known class rules out both lasers; `class` 1 with `rating` A, no row and 3, the docking computer and the module of no table once each; `module` "beam laser" with `rating` A, no row and 3; `module` "frame shift drive" alone, the drive and 1; no filter, six rows and no count. S6, `materials`, with 300 Iron, its cap, 6 Ship Flight Data, encoded, of grade 3 and in doubt, a second encoded material in doubt at 0, 4 of a material no table holds and another such at 0, each its own subtest: `at_cap_only` gives Iron and `left_out_not_known` 2; `category` raw, Iron and 1; `grade` 3, Ship Flight Data and 1; `category` raw with `at_cap_only`, Iron and 1; `category` encoded with `at_cap_only`, no row and 2; `category` encoded with `grade` 5, no row and 1; `names` of the two in doubt with `at_cap_only`, no row and 1; `names` of the material of no table at 0 with `category` raw, no row and 1, and with `at_cap_only` too, no count; no filter, no count. S7, `plotted_route`, each its own subtest: on the route and off it, `player_system` is the view's system; with the system not known, `player_system` and `on_route` are absent, `not_known` lists `player_system` with what makes the game write it, and `stops` is the whole route; with no route, and with a route not known, `player_system` is absent and not listed. S8, `engineers`, each its own subtest: `offers` "generator" gives `offers_read_as` Shield Generator; "weapon" gives Experimental Weapon Stabiliser and no engineer; "frame shift drive" gives Frame Shift Drive; no `offers` gives none; with the progress not known it is given. S9: each text of the plan's contracts 1 to 6 is held word for word, with the constant `deathSentence` whole; and no text of `exobiology_log` says that the game removed data.
10. Run `go test ./internal/engineering ./internal/commander -count=1 -v -run '^(TestExobiologyRuns|TestExobiologySales|TestExobiologyQuery|TestCargo|TestRoute|TestNeeds|TestViewIsACopy|TestNoViewHoldsTheAccountID|TestGameNewerThanChecked|TestTradeNeverSpendsBelowThePlan|TestNoTradeReason|TestTradeOrder|TestTradeChangesNoArgument)$'`. The output has a `--- PASS:` line for each of the thirteen tests and no `--- FAIL` line. Then run `go test ./internal/statetools -count=1 -v -run '^(TestEngineeringPlanOfAShip|TestMaterialTradePlanIsTheShipFlowns|TestTextsOfAnotherShip|TestShipTextsSayWhatANameAndAnIdentAre|TestShipWithNoName|TestMaterialTradeBuildsOutput|TestShipCargoBuildsOutput|TestPlottedRouteBuildsOutput|TestStoredModulesBuildsOutput|TestMaterialsBuildsOutput|TestEngineersBuildsOutput|TestExobiologyLogBuildsOutput|TestExobiologyLogTexts|TestOnlyListedFieldsReachTheModel|TestLargestAnswerFitsBudget|TestDescriptionRules|TestEveryTimePropertySaysWhatWritesIt|TestSchemaComesFromDomain)$'`. The output has a `--- PASS:` line for each of the eighteen tests, for `TestTextsOfAnotherShip/engineering_plan_description` and `/material_trade`, for `TestShipTextsSayWhatANameAndAnIdentAre/engineering_plan`, and for the subtest of each of the eight tools under `TestOnlyListedFieldsReachTheModel`; and no `--- FAIL` line. Keep the output for step 12.
11. No network. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolSchemasMatchGolden|TestToolListIsStatic|TestAnotherShipThroughTheReader|TestRankRisesThroughTheReader|TestExobiologyLogThroughTheReader|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestToolsDocumentCoversEveryTool|TestLogHoldsCountsAndNoJournalValue|TestInstructionsRules|TestChecks|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders|TestRowsReadsTheToolsList|TestOnlyStateScenariosHaveALiveCheck)$'`. The output has a `--- PASS:` line for each of the nineteen tests and no `--- FAIL` line; for `TestScenarios/TR2`, `/EN5`, `/SM2`, `/EP1`, `/EP3`, `/EP4`, `/CG1`, `/PR1`, `/EX1`, `/EX3`, `/MA2` and `/TR1`, each with `/newest` and `/older`; for `TestStoredJournalsMatchTheirBuilders/fleet` and `/materials`; for a right answer and at least four wrong ones under each of `TestChecks/TR2`, `/EN5` and `/SM2`; for a wrong answer that differs from the right one only in the new property under each of `TestChecks/EP1`, `/CG1`, `/PR1`, `/EX1`, `/EX3` and `/MA2`, that of `EP1` and of `CG1` being a ship with a name; and for a right answer and at least one wrong one for each new property under `TestLiveChecks`.
12. In the output of step 10, under `=== RUN   TestLargestAnswerFitsBudget/<tool>`, the line that holds `largest answer` gives: `exobiology_log` from 69300 to 70000; `ship_cargo` from 28650 to 29500; `plotted_route` from 27700 to 28500; `material_trade` from 9880 to 10500, the number before `characters of a budget`; `stored_modules` from 42000 to 43000; `engineers` from 29200 to 30000; `engineering_plan` at most 61000 on each of its two lines. Record the seven. Then run `python -c "import json;s=lambda t:json.load(open('internal/app/testdata/schemas/'+t+'.json',encoding='utf-8'));o=lambda t:s(t)['outputSchema']['properties'];print([sorted(o(t).get('ship',{}).get('properties',{})) for t in ('engineering_plan','material_trade','ship_cargo')]);print([p in o(t) for t,p in (('exobiology_log','removed_by_deaths'),('stored_modules','left_out_not_known'),('materials','left_out_not_known'),('material_trade','options_ruled_out_by_plan'),('plotted_route','player_system'),('engineers','offers_read_as'))]);print(max(len(s(t)['description'].encode()) for t in ('engineering_plan','material_trade','ship_cargo','exobiology_log','stored_modules','materials','plotted_route','engineers')))"`. It prints `[['id', 'ident', 'name', 'type', 'type_code'], ['id', 'type'], ['id', 'type']]`, then `[True, True, True, True, True, True]`, then a number below 4000.
13. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these two, which do not depend on each other and may run at the same time in one tool call: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe`; and the same with `'^TestProcess$/^older$'`. Each output has a `--- PASS:` line for every subtest it runs, among them one that ends in `/TR2`, one in `/EN5` and one in `/SM2`, and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp-dev.exe`. The output has a `--- PASS:` line for each of the three tests and no `--- FAIL` line.
14. With the program of step 13 still in `bin/`, run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe`. It asks the state tools of the built program on the real journal folder and prints no value of it. The output has a `--- PASS:` line for every state scenario, among them `EP1`, `EP2`, `EP4`, `TR1`, `TR2`, `CG1`, `PR1`, `MA2`, `SM1`, `SM2`, `EN5` and `EX1` to `EX5`, each with a line that holds `live state:` and ends in `pass`; no `--- SKIP` line and no `--- FAIL` line.
15. The journal checks of the packages this plan changes, as the Commands block of this checkout's `CLAUDE.md` gives them. Run the one that names `TestLive(Read|Tracker|...)`, then the one that names `TestReplay(Recipes|...)`. Each reads the real journal folder and exits 0 with no `--- FAIL` line and no `--- SKIP` line; the first has a `--- PASS:` line for `TestLiveExobiology`, `TestLivePlace`, `TestLiveSideFiles` and `TestLiveEngineers`. Then run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: the work stops for the owner.
16. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. Then run `git status --porcelain -uall`. No line names a path that contains `testdata/`: a golden file or a journal that was never committed is not in the pull request. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
17. Run each command and compare what it prints.
    - `grep -c '^// # What a filter leaves out because it is not known$' internal/statetools/doc.go`: `1`. `for w in removed_by_deaths left_out_not_known options_ruled_out_by_plan player_system offers_read_as; do grep -c "$w" internal/statetools/doc.go; done`: five lines, each `1` or more.
    - `sed -n 's#^//[ ]\{0,1\}##p' internal/statetools/doc.go | tr '\n' ' ' | grep -cF 'with `ship_id` alone it gives `ship`'`: `0`.
    - `grep -c 'removed_by_deaths' internal/commander/doc.go`, `grep -c 'options_ruled_out_by_plan' internal/engineering/doc.go`, `grep -c 'TR2' internal/scenarios/doc.go`, `grep -c 'EN5' internal/scenarios/doc.go` and `grep -c 'SM2' internal/scenarios/doc.go`: each `1` or more.
    - `s() { awk -v h="## \`$1\`" '$0==h{f=1;next} /^## /{f=0} f' docs/tools.md | grep -c "$2"; }; s exobiology_log removed_by_deaths; s stored_modules left_out_not_known; s materials left_out_not_known; s material_trade options_ruled_out_by_plan; s plotted_route player_system; s engineers offers_read_as; s engineering_plan 'by type and id'; s material_trade 'by type and id'; s ship_cargo 'by type and id'`: nine lines, each `1` or more. `grep -c 'the answer then names the ship' docs/tools.md`: `0`.
    - `grep -cE '^\| (TR2|EN5|SM2) \|' docs/acceptance-questions.md`: `3`.
