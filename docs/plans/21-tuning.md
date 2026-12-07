# Cycle 21: Tuning: the power draw, how a value is refreshed, and three owed fixes

**Promote:** yes — five fixes to tools that are already built. No tool is added or removed.

## Goal

`ship_loadout` says whether the power figures it shows are out of date, in `draw_is_stale`. Today that flag is on at the start of most sessions, wrongly in about half of them, and the figures of the SRV can be shown as the ship's. This cycle makes the flag exact and stops the server from showing another vessel's figures. It also gives every state tool one way to tell the player how to refresh a value, and closes three small items milestone 1 left for the tuning cycle.

1. **The power draw.** The server reads the journals back to the time the game wrote its power file, so `draw_is_stale` is decided by what the journals show. A power file that does not list the ship's own power plant is not used.
2. **How a value is refreshed.** A warning that a part of an answer may be out of date ends with what the player can do in the game to refresh it, in the same words `not_known` already uses for that part.
3. **Station names in several spellings.** `find_stations` searches every spelling of a station name that Spansh's name lookup returns, not one.
4. **Two branches only test code reaches,** in the texts for an unknown system.
5. **A guard with no test,** in the count of jumps.

Items 3 to 5 were decided on 2026-12-05 (`docs/decisions.md`, "The additions are built; the station-name fix goes to the tuning cycle"). Items 1 and 2 were decided on 2026-12-06 (`docs/decisions.md`, "The tuning cycle").

This plan holds the items known on 2026-12-06. The blind test of the tool descriptions and the owner's check have not been run. What they find is not part of this cycle.

## Read first

- `CLAUDE.md`.
- `docs/decisions.md`: "The additions are built; the station-name fix goes to the tuning cycle", "The tuning cycle", and "Milestone 2: the plan's decisions" for the privacy rules.
- `docs/plan-milestone-2.md`: section 5.4, the row that starts "The power panel's file is rewritten only when"; section 10 (privacy); section 11 (the test strategy).
- `docs/research/verification/spansh-probes.md`, section 15: what is known about station names in several spellings, and that Spansh's name filter takes a list.
- The code this cycle changes or builds on:
  - `internal/commander`: `tracker.go` (the five steps and `ask`), `needs.go`, `power.go`, `state.go` (`fly`, `outfitChanged`, `firstShipAt`), `views.go` (`Known`, the warning kinds), `power_test.go`, `tracker_test.go`, `helpers_test.go` (the fake source).
  - `internal/statetools`: `envelope.go` (the envelope, `part`, `warningText`), `loadout.go` (the description, the parts and the text of `draw_is_stale`), one other tool such as `cargo.go`, `envelope_test.go` (`warningKinds`), `status_test.go` (`TestLargestAnswerFitsBudget`).
  - `internal/app`: the server instructions and `TestInstructionsRules`; the golden schemas and scenario outputs.
  - `internal/livecheck`: `doc.go`, and one live comparison with its `Logic` test, for example `stored_ships_test.go` and `stored_ships_logic_test.go`.
  - `internal/match`: `match.go`.
  - `internal/search`: `service.go` (`resolveStationName`), `types.go` (`StationQuery`), `verify.go` (`verifyStation`), `station_name_test.go`, `distance.go`, `distance_test.go`.
  - `internal/spansh`: `spansh.go` (the name filter), `filters.go` (`anyOf`), `testdata/replay` with its manifest `replay.json`, `live_test.go`.
  - `internal/searchtools`: `stations.go`, `errors.go` (`unknownSystemText`), `start.go`.

## Builds on

Everything merged through cycle 20, and the commit after it that fixed seven review nits (`71b52e4`). Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

The server offers twenty tools and `docs/acceptance-questions.md` holds fifty questions. This cycle changes neither count. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What was measured

Read-only probes of the real journal folder of the build PC on 2026-12-06, 29 journal files, and measurements of the merged code. Counts and game symbols only.

- **The game writes `ModulesInfo.json` only when a modules panel is opened and a figure has changed, never at a login.** In 26 sessions the first write came between 160 and 6,391 seconds after the login's loadout line, and 6 sessions had none. So at the start of 23 of 26 sessions the file was from an earlier session. In about half of those nothing had changed since it was written.
- **Each write has a journal line.** The game writes a `ModuleInfo` line with the file's own timestamp. The newest of 60 such lines carried exactly the file's time.
- **The file and a loadout line do not list the same slots.** The file listed four slots that no loadout line lists (`CodexScanner`, `ColonisationSuite`, `DataLinkScanner`, `DiscoveryScanner`). The loadout line listed slots the file does not (`Armour`, `FuelTank`, three ship kit slots, `VesselVoice`). The 27 slots both list, the power plant's among them, held the same module.
- **So the merged comparison calls every real file stale.** For a file older than the first ship the journals held show, the merged rule is "stale when the file lists a module the loadout does not hold in that slot". Every real file lists the four slots above. A throwaway test confirmed it.
- **The answer also depends on what was asked before.** `ship_loadout` alone reads the newest file, so a file from an earlier session is judged by that comparison. After `unclaimed_vouchers`, which walks further back, the same file is judged by time and is not stale.
- **Where the loadout gives an engineered power draw, it equals the file's figure:** 9 of 9 modules, with no difference.
- **The walk is short.** Reaching the file's time took 2 files at the start of 18 sessions, 3 at 4 and 4 at 1. The whole folder is 6.9 MB.
- **The SRV has a modules panel too.** 6 of the 60 writes were made while the journals show the player in the SRV, in 4 of 6 SRV excursions. After the player boarded the ship again, the game wrote the file again before the next SRV launch in only 1 of 5 cases. No write happened on foot. The file has no field that names the vessel, and what it lists when written in the SRV is not known: no such file has been read. The merged code takes such a file as the ship's.
- **The largest `engineering_plan` answer is 44,983 of the 45,000 characters allowed,** as `TestLargestAnswerFitsBudget` measures it, with every warning kind in it. That leaves 17.
- **The server instructions are 2,926 of 3,000 characters.** That leaves 74.
- **Every state tool's description is under 3,200 of 4,000 characters.**

## What changes

| Path | What it is |
|---|---|
| `internal/commander` | The rule of `draw_is_stale`. `Tracker.Loadout` reaches back to the time of the power file. One new need. A power file that does not list the ship's power plant is not used, with one new reason a part is not known. The comparison of the file's modules with the loadout is removed. Tests, one of them of which warnings `EngineeringInputs` can carry. |
| `internal/statetools` | The description of `ship_loadout` and the schema text of `draw_is_stale`, reworded. The words of the new reason. Five warnings end with their part's action. One sentence about the envelope, written once and used by all thirteen state tools. The schema text of each time property says what writes it. Tests. |
| `internal/livecheck` | `TestLivePower` and `TestLivePowerLogic`. The package doc. |
| `internal/match` | One function that returns every candidate a name matches. Tests. |
| `internal/search` | A station query carries every spelling of its station name; the verification accepts a row named any of them. Tests of the jump count's guard and of the field of an unknown system. |
| `internal/spansh` | The name filter holds every spelling. One golden request with an answer made by hand. One live test. |
| `internal/searchtools` | The text of `station_name`. The two branches for an unknown-system error with no field are removed. Tests. |
| `internal/scenarios` | The stored journal folder `loadout`: its `ModulesInfo.json` lists the ship's power plant, as the game's file does, through the folder's builder. No `Check` changes. |
| `internal/app` | One sentence in the server instructions. Fourteen golden schemas: the thirteen state tools and `find_stations`. Four scenario outputs, `SL1` to `SL4`: a reworded warning, and in `SL2` to `SL4` the power plant's row now has its figure from the file, which is 0. One end-to-end test of the power draw from an earlier session. |
| `docs/features.md` | The power line of `ship_loadout` says that the server reads the journals back to the file's time, and that a file written in another vessel is not used. The sentence about station names says every spelling is searched. The text on what every state answer carries says a warning names how to refresh. |
| `docs/plan-milestone-2.md` | The power row of section 5.4, its rule and its tests: the server reads the journals back to the file's time. |
| `CLAUDE.md` | The line for `commander` says that the server reads the journals back to the file's time and that a file written in another vessel is not used. The lines for `statetools`, `livecheck`, `match`, `search` and `spansh`. The first journal command names `Power`. |

No new package and no new import, so the `archtest` table does not change. No scenario is added and no scenario's `Check` changes. No recorded Spansh answer changes; one golden request is added, with a recorded answer made by hand for it.

## Contracts

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### 1. The power draw

#### The rule of `draw_is_stale` (`internal/commander`)

A power file that is used (present, ready, and the current commander's) is judged in this order:

| Case | `DrawIsStale` |
|---|---|
| A module line or a switch of ship is after the file's time | true, with `WarnPowerDrawStale` |
| No such line, and the journals held reach back to the file's time | false |
| No such line, and the journals held do not reach back to the file's time | true, with `WarnPowerDrawStale` |

- **The journals held reach back to the file's time when they show the commander's ship at or before that time:** `firstShipAt` is at or before it. Every line since that line is held, so every later module line and every later switch of ship is seen. This is the test the merged code already makes; it is kept.
- **Why the ship and not the file's start.** `fly` counts a switch only when a ship was already known. If the first line that names the ship comes after the file's time, a switch at that line is not counted, whatever the oldest file's start is. A login in the SRV followed by boarding another ship is such a case.
- **`draw_is_stale` false means: no module was bought, sold, swapped, stored, retrieved or engineered, and the ship was not switched, since the file was written, by journals that show the ship at or before that time.** <!-- PROTECTED -->
- **No comparison of modules decides `draw_is_stale`.** The comparison of the file's modules with the loadout held is removed from it, with `listsOnlyHeld`. <!-- PROTECTED -->
- The third case arises only when the walk has ended: the source has no older file, or the next one is past the look-back cap. A change before the first ship line held cannot then be ruled out, so the draw is treated as possibly out of date.
- Which lines make a draw stale does not change: `outfitChanged` is still called by every module line and by a switch of ship, and a loadout line alone still does not make it stale.
- `withPower` still gives a module the file's figure only when the file names the same module in that slot.
- The rules for a file that is absent, not ready or another commander's do not change.

#### The walk (`internal/commander`, `Tracker`)

- **`Tracker.Loadout` reaches back until the journals held reach back to the time of the power file it read.** This is one more need of that question, for that call: "the ship at the power file's time". It is met when `firstShipAt` of the current commander is at or before the file's time. Like every need it is a name and a pure function of the state and the batches held, and it has its own test.
- The need is also met as soon as the journals held show that the file is another commander's: the file is then not used, and a deeper walk cannot change that.
- A file that is absent or not ready adds no need.
- **The file is read once in a call, and the file that is judged is the one that was read.** The journal is still read before it: `Newer` first, then the side file. <!-- PROTECTED -->
- **The five steps stay one path.** How the side file's time reaches the walk is the implementer's choice: for example, a question may read the side files its needs depend on between steps 1 and 2 and judge them in step 4. No question gets a second path through the steps, and the doc comment of `Tracker` says what the order now is.
- The look-back cap bounds this walk as it bounds every other. `ReadCounts.FilesWalked` counts the files it took.
- **The answer does not depend on what was asked before.** `Loadout` gives the same `Power` whether it is the first question, follows a question that walked further, or is asked twice. <!-- PROTECTED -->
- No other question walks further than it did. `Status`, `Cargo`, `EngineeringInputs` and the rest have the needs they had. `Cargo.json` keeps its own rule.

#### A power file written in another vessel (`internal/commander`)

The SRV and a fighter have a modules panel, and the game writes the same file from it. The file does not say which vessel it is of. The server tells by the one module every ship's file lists and no other vessel shares: the ship's power plant.

- **In the second case of the rule, the draw is used only when the file is shown to be this ship's:** a loadout is held for the ship flown, it holds a power plant, and the file lists that same module in the power plant's slot. Slot and code are compared in normal form. <!-- PROTECTED -->
- Otherwise the draw is not known, for one new reason, a new value of `Known`: the power file does not list this ship's power plant. That covers a file with no power plant slot, a file with another power plant, and no loadout or no power plant held to check against. No module then takes a figure from the file.
- **This check runs only in the second case.** In the first and third the draw is shown as now, with `draw_is_stale` true: a power plant bought since the file was written must not be read as another vessel.
- It adds no warning kind. The new reason is worded once, in `statetools`, as a case of `part.missing`, and the entry of `not_known` for `power.draw_mw` carries it with the part's action. The new value has its name where the others have theirs.
- The file is judged before any module takes a figure from it.
- What an SRV's or a fighter's file really lists is not known. The rule does not depend on it: if such a file lists the ship's power plant it is the ship's figures, and if it does not it is not used.

#### The words (`internal/statetools`)

- The description of `ship_loadout` no longer describes a comparison of modules. In place of the three clauses that start "When the journals read do not reach back to that time" it says:
  - that the server reads the journals back to the time the file was written to tell whether a module or the ship changed since;
  - that `draw_is_stale` is also true when the journals it can read do not reach back that far, because a change cannot then be ruled out;
  - that the draw is left out, and named in `not_known`, when the file does not list this ship's power plant, because it was then last written in another vessel, such as the SRV;
  - and, as now, that opening the panel makes the game write a new one if a figure changed.
- The schema text of `draw_is_stale` says the first two, in its own words. It names no number of days: a struct tag is a fixed string, and the description names none either.
- The reason's words, for `not_known`: the game's power file does not list this ship's power plant, so it was last written in another vessel, such as the SRV, or there is no loadout to check it against.
- `drawPart`'s action says the panel is opened aboard the ship.
- No sentence anywhere says that a draw that is not stale may still miss engineering, or a module in a slot the file does not list. That limit is gone.

#### The live check (`internal/livecheck`)

`TestLivePower` runs with `-journal`. It is a live comparison like the others of the package: a function over a journal folder, and a test named `TestLivePowerLogic` that runs without a flag.

- It asks one `Tracker` over the folder for the loadout. It asks a second `Tracker` over the same folder for the unclaimed vouchers first, which walks to the last death or the look-back cap, and then for the loadout.
- **It compares one reading with itself.** The game may write between the two questions. A pair of views is judged only when both read the same newest journal line (`Meta.AsOf`) and the power file did not change around them: the test reads the file's own time through `journal` before the first question and after the last, and the two are equal. Whether the pair is one reading is decided by what was read, never by what a view says of the draw. When it is not one reading, the pair is taken again, at most three times; after that the test passes and its count line says no stable pair was read.
- The judge is a pure function of the two views. It passes when:
  - both views agree on `Draw`, which says whether the draw is known and why not, and on `DrawIsStale`; and
  - when the draw is known and not stale, every module that has a figure from the file and an engineered power draw among its modified values has the two within 0.005 MW of each other. The label of that value is the game's `PowerDraw`, compared in normal form.
- With no usable power file it passes, and its count line says so.
- It logs one line that starts `live power:` and holds counts only: whether a file was used, whether it was stale, whether the two answers agreed, how many draws were compared and how many were equal, how many times the pair was taken, and how many files each `Tracker` walked.
- `TestLivePowerLogic` hands the judge views built by hand: one pair that passes, one whose stale flags differ, one where only one draw is known, one with a draw that differs, and one with nothing to compare. It also hands the test of one reading a pair that did not read the same line or the same file, which is not judged. A judge that looks at nothing cannot pass it.

### 2. How a value is refreshed (`internal/statetools`, `internal/app`)

A dated part is a part of a state answer that has its own time property, such as `power.draw_as_of` or `list_as_of`. Its action is what makes the game write it again. `statetools` already words that action once for each part, as the `how` of its `part` value, and gives it as `how_to_get_it` when the part is not known.

- **One wording of each action.** The `how` of a `part` is the only place its action is worded. A warning that names something the player can do in the game ends with the `how` of the part it is about, word for word. No warning words an action of its own. <!-- PROTECTED -->
- **The warnings this applies to,** each built from one table in `statetools` that maps the kind to its part:

  | Warning kind | Part |
  |---|---|
  | `WarnPowerDrawStale` | `power.draw_mw` |
  | `WarnFiguresOlderThanModules` | `loadout` |
  | `WarnRoutePlottedElsewhere` | `route` |
  | `WarnCargoFileOfTheSRV` | `cargo` |
  | `WarnStoredEngineeringNotKnown` | `modules` of `stored_modules` |

  Each says why the part may not match the game, then the action. The first sentence of each may be reworded, as long as it keeps every fact it states today. A `how` may be reworded so that it reads right at the end of its warning and in `not_known` alike: `loadoutHow` says "it" today, of figures that are several.
- `WarnLoginArriving` and `WarnSideFileNotReady` tell the model to ask again. That is not something the player does, and they do not change.
- **The sentence about the envelope is written once.** Today the thirteen state descriptions each type "Every answer says how old it is, in as_of and age_seconds, and lists in not_known each part it could not find, with why, instead of guessing." It becomes one value that all thirteen use, and it gains one sentence: a warning that a part may be out of date says what the player can do in the game to refresh it.
- **The server instructions gain one sentence:** when a state answer says what the player can do in the game to refresh a value, and that value matters to the question, tell the user. The instructions stay under 3,000 characters.
- **The schema text of every time property says what makes the game write it.** These do not today: `cargo_as_of` and `capacity_as_of` (`ship_cargo`), `loadout_as_of` (`ship_loadout`), `plotted_at` (`plotted_route`), `credits_as_of` and `system_seen_at` (`commander_status`), `status_as_of` (`engineers`), and `holdings_as_of` (`engineering_plan` and `material_trade`). The others already do. The time of one event is not a dated part and is left as it is: `accepted_at`, `expires_at`, `arrives_at`, `modules_changed_at` and `counts_from`. Nor is the envelope's `as_of`. A struct tag is a fixed string, so these words are typed in the tag; one test holds each tag to a few words of the action it must name.
- No property is added to or removed from any answer. The schema text of the envelope's `warnings` stops saying "one sentence each", which several warnings already are not.
- **The largest `engineering_plan` answer leaves out the six warning kinds that answer can never carry.** `Tracker.EngineeringInputs` reads no side file and adds no warning of the loadout, so its answer never holds `WarnSideFileNotReady`, `WarnSideFileOfAnotherCommander`, `WarnFiguresOlderThanModules`, `WarnPowerDrawStale`, `WarnRoutePlottedElsewhere` or `WarnCargoFileOfTheSRV`. `TestLargestAnswerFitsBudget` puts every kind into that answer all the same, which leaves it 17 characters under the budget, and four of the five warnings above are among them: with their actions added it is 184 over, and no shortening that keeps the facts brings it under. The test already leaves out, through `storedAnswerKinds`, the kinds an answer cannot carry; the largest `engineering_plan` answer leaves out these six on the same principle. A test in `commander`, `TestEngineeringInputsCarryNoSideFileWarning`, holds the reason: whatever the side files hold, and with a module changed after the loadout line, the view's `Meta` carries none of the six. The budget itself does not change, and no other largest answer changes what it holds. <!-- PROTECTED -->

### 3. Station names in several spellings

**The decision (owner, 2026-12-05):** search for every spelling the lookup returns that matches the name typed, not only the first. Only names the lookup returned are sent; nothing is generated. `station_name` stays one name. The number of calls to Spansh does not change. <!-- PROTECTED -->

- **`internal/match` owns the matching rule and gains one function:** it returns every candidate that matches a given name, ignoring case, spaces and punctuation, each spelling once. The spelling written exactly as given comes first when there is one; the rest keep the list's order. `Match` and its rule for one name do not change, and the other vocabularies still use it.
- **`internal/search`: `Service` resolves a station name to every spelling the lookup returned that matches it.** After `Service`:
  - `StationName` holds the first spelling, as it holds the one spelling today;
  - a list in the `StationQuery`, `StationSpellings`, holds every spelling, the first among them. `Service` replaces whatever list a query brought. The field is exported and `Normalize` keeps it, so that a test of the adapter can build a query with several spellings.
- **One function of `StationQuery` gives the spellings a search is for,** and the adapter and the verification both read it. For a query with a `StationName` and an empty list, as `Normalize` alone leaves it, it gives that one name. So a query no `Service` prepared searches for one spelling, as before.
- **This holds for a name typed exactly, too.** A name typed exactly as one spelling is still searched in every spelling that matches it. The station rows show each station's own name and system, so nothing is hidden. <!-- PROTECTED -->
- A name the lookup does not offer is still never searched as written, and still gets `*UnknownNameError` with the lookup's own names as suggestions.
- `verifyStation` accepts a row whose name is one of the spellings, and reports a row named none of them as a breach, as it does today for one.
- **`internal/spansh`: the name filter holds every spelling, in the query's order.** One search request is sent, as before.
- **`internal/searchtools`:** the description of the `station_name` property adds that when stations carry the name in more than one spelling, all of them are searched. `docs/features.md` says the same where it says how a station name is matched. Nothing else about `find_stations` changes: a search with one spelling sends what it sent before, and S5's golden output and golden request do not change.

### 4. The unknown-system texts (`internal/searchtools`)

- Two branches serve an `*search.UnknownSystemError` whose `Field` is empty: the fallback in `unknownSystemText` (`errors.go`), and the `|| unknown.Field == ""` in `start.go`. `search.Service` always sets `Field`, so only an error built by hand in a test reaches either.
- Both branches are removed. A test that built the error with no field gives it the field its case is about.
- The text for every error `Service` produces is unchanged, byte for byte.
- A new test in `search`, `TestUnknownSystemErrorNamesItsField`, holds the fact the removal rests on: every `*UnknownSystemError` that `Service` returns has its `Field` set. It has a subtest for each way one arises: `stations`, `bodies`, `systems`, `stars`, `distance_from` and `distance_to`.

### 5. The jump count's guard (`internal/search`)

- `MinJumps` returns 0 for a distance or a range that is not above zero, written so that a NaN also gives 0. Its doc comment mentions neither a negative number nor a NaN.
- `TestMinJumps` gains a case for each: a NaN distance, a NaN range, a negative distance and a negative range. Each gives 0.
- The doc comment says what the guard covers. The function's behaviour does not change.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real journals,** but for one exception the owner approved on 2026-12-05: a symbol check may print a game code its table lacks. `TestLivePower` prints counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** If `TestLivePower` fails on the real folder, report its count line. Do not widen its tolerance, drop a module from its comparison or change the rule to make it pass. The one change to what an earlier test holds is the one item 2 states for the largest `engineering_plan` answer. <!-- PROTECTED -->
- **The answer budget.** After item 2's change to the largest `engineering_plan` answer, every largest answer has room: the next largest is under 40,300 characters of 45,000. Measure before and after with `go test ./internal/statetools -run '^TestLargestAnswerFitsBudget$' -v`. The budget does not change. Item 1 adds no warning kind.
- **The server instructions have 74 characters left of 3,000.** The new sentence fits only if it is short, or if other words are tightened without losing a rule `TestInstructionsRules` holds.
- **Tests from earlier cycles assert what this cycle changes on purpose:**
  - `commander`'s `TestPowerDraw` has three subtests of the comparison: `same_ship_and_fit_older_than_the_journals_held`, `other_ship_or_fit_older_than_the_journals_held` and `change_the_older_file_cannot_show_is_not_seen`. They go, and the subtests of criteria 1 and 2 take their place. `module_changed_in_a_listed_slot` stays as it is: it holds `withPower`'s rule, which does not change.
  - `TestPowerCapacity/no_plant_or_no_loadout` and the other tests of the power plant's capacity assert the capacity alone, or a draw that is stale. They pass unchanged under the new rule; do not edit them.
  - `statetools`' `TestShipLoadoutDescriptionSaysWhatItsFiguresAre/power_panel` requires the old clauses, and `TestWarningWording` the old words of the five warnings.
  - `search`'s `TestResolveStationName/exact_after_other_capitals` expects one spelling where three match. `TestVerifyStationsChecksName` builds its query with `Normalize` alone, and `TestServiceStationSearchWithAName/in_order` reads `StationName` after `Service`; both must still pass, and the contract above is written so that they do.
  - `searchtools` tests that build an `UnknownSystemError` with no field.
  - The golden outputs of `SL1` to `SL4` hold the words of `WarnFiguresOlderThanModules`, and those of `SL2` to `SL4` gain the power plant's figure.
  Look for others before the first full test run.
- **The fake source of `commander`'s tests gives a power file whatever the files hold.** A test of the walk needs journal files on either side of the file's time; `file(days, …)` and `part` build them. `file` gives a header that starts at the day's first minute, so a power file stamped later that day is inside that file.
- **A first line of the ship after the file's time is the case the rule turns on.** A login in the SRV, a power file, then a switch to another ship and its loadout line: the walk must go on to an older file, and with none the draw is stale.
- **Fixtures must list the power plant.** The game's file lists the ship's power plant, with a draw of 0. The stored folder `loadout` does not; `SL1` to `SL4` are asked against it, and so is `TestProcess`'s `ship_loadout_answers`. Under the new rule a power file without the loadout's power plant gives no draw, so that folder's file gains the row, with a figure of 0 so that no sum changes, through its builder with `-update`. The `Check` of `SL1` to `SL4` does not change: it still asserts the draw it asserted. The new `app` test builds its power file with the power plant's row. `journaltest.DefaultModuleDraws` has no such row and no test pairs it with a loadout; it need not change.
- **The check of the power plant must not run when the draw is stale.** A power plant bought after the file was written is a module line after the file, and is the first case.
- **A journal file's name holds local time; its header and every line hold UTC.**
- **The schemas change in three ways:** every state tool's description (the shared sentence), the time properties named in item 2, and `ship_loadout` and `find_stations` for items 1 and 3. Regenerate with `-update` and read the difference: nothing else may change.
- **`Match` keeps its rule.** A name written exactly still makes `Match` return that spelling. Only the station name stops using `Match` alone.
- **One search request, as before.** The station-name change adds no call to Spansh: the lookup already ran once.
- **No recorded answer is re-recorded.** The new golden request, with two spellings, gets an answer made by hand, and `replay.json` says so.
- **`TestLivePower` reads a folder the game may be writing.** It judges only a pair of views that read the same line and the same file.
- **No test waits real time** beyond the pauses the live suite already has, no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- Anything the blind test of the tool descriptions or the owner's check finds. They have not been run.
- What `ModulesInfo.json` holds when it is written in the SRV or a fighter. It is to be looked at in the owner's check; the rule here does not depend on it.
- Decoding the launch, dock and destroyed lines of the SRV and the fighter, or the `ModuleInfo` line.
- A new property in any answer. The envelope stays as it is.
- A side file written by a Legacy session. The four side files are shared by both galaxies, and no rule tells them apart.
- The rule of `Cargo.json`, which compares the file's time with the time the ship flown became the one flown. The game writes that file in every login block.
- Telling the player that a transfer quote is for another station than the one they are at. `transfers_quoted_to` already names the station.
- A stock power draw table, or any figure the game's files do not give.
- A search for a station by part of its name, or by a name the lookup does not return.
- An infinite distance or range in `MinJumps`. Neither can reach it: a distance comes from coordinates Spansh gave, and a range is validated before it.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | A power file written in an earlier journal file is not stale when nothing changed since, and stale when a module was engineered or the ship switched after it, in a file older than the newest. Slots that only the file lists change nothing | `commander`: `TestPowerDraw` with subtests `written_in_an_older_file_and_nothing_changed_since`, `roll_in_an_older_file_after_it`, `switch_of_ship_in_an_older_file_after_it`, `slots_only_the_file_lists_change_nothing` |
| 2 | A power file older than every journal file, one older than the look-back cap, and one written before the first line that names the ship with no older file to read, are each stale and carry the warning | `commander`: `TestPowerDraw` with subtests `older_than_every_journal_file`, `older_than_the_look_back`, `first_ship_line_after_it_and_no_older_file` |
| 3 | The earlier cases still hold: fresh, stale after a roll, stale after a switch of ship, not stale after a loadout line, a module changed in a listed slot, absent, not ready, another commander's, no commander | `commander`: `TestPowerDraw` with subtests `fresh`, `stale_after_a_roll`, `stale_after_a_ship_switch`, `not_stale_after_a_loadout_line`, `module_changed_in_a_listed_slot`, `file_absent`, `file_not_ready`, `file_of_another_commander`, `no_commander` |
| 4 | `Loadout` walks back to the file that shows the ship at the power file's time and no further; a first line of the ship after the file's time makes the walk go on; a power file of the newest journal file adds no walk; an absent or not-ready file adds none; a file another commander played after adds none past what shows it; the file is read once | `commander`: `TestPowerWalk` with subtests `reaches_back_to_the_ship_and_no_further`, `first_ship_line_after_the_file_walks_on`, `no_walk_for_a_file_of_the_newest_journal`, `no_walk_without_a_usable_file`, `stops_once_the_file_is_another_commanders`, `the_file_is_read_once` |
| 5 | The answer is the same whatever was asked before, and no other question walks further than it did | `commander`: `TestPowerWalk` with subtests `same_answer_whatever_was_asked_before`, `other_questions_walk_no_further` |
| 6 | The new need has its own test | `commander`: `TestNeeds` with a subtest `the_ship_at_the_power_files_time` |
| 7 | A power file that is not stale is used only when it lists the ship's power plant: the ship's own file is used; a file with no power plant slot, with another power plant, or with no loadout or no power plant held, gives a draw that is not known for the new reason, and no module takes a figure from it. A file that is stale is shown, stale, whatever its power plant | `commander`: `TestPowerOfAnotherVessel` with subtests `the_ships_own_file_is_used`, `no_power_plant_slot`, `another_power_plant`, `no_loadout_held`, `no_power_plant_held`, `a_stale_file_is_shown_whatever_its_plant` |
| 8 | The description of `ship_loadout` and the text of `draw_is_stale` say the two causes of a stale draw; the description says when the draw is left out; neither describes a comparison of modules or a limit of one; `not_known` words the new reason and gives the part's action | `statetools`: `TestShipLoadoutDescriptionSaysWhatItsFiguresAre/power_panel`; `TestShipLoadoutSaysNoComparisonOfModules`; `TestPowerFileOfAnotherVesselIsNotKnown` |
| 9 | End to end through the real reader: a power file written in an earlier session gives `draw_is_stale` false and no stale warning; with a roll in a file after it, true and the warning; a file that lists no power plant gives no draw and names `power.draw_mw` in `not_known` | `app`: `TestPowerDrawFromAnEarlierSession` with subtests `nothing_changed_since`, `a_roll_since` and `written_in_another_vessel`, each (both) |
| 10 | The live comparison's judge passes on agreeing views, fails on each thing it looks at planted wrong, and does not judge a pair that is not one reading | `livecheck`: `TestLivePowerLogic` with subtests `agrees`, `stale_flags_differ`, `one_draw_is_not_known`, `a_draw_differs`, `nothing_to_compare`, `not_the_same_reading` |
| 11 | Each of the five warnings ends with the `how` of its part, word for word, and the table that maps a kind to its part holds exactly those five | `statetools`: `TestWarningsEndWithTheirPartsAction` with subtests `power_draw_stale`, `figures_older_than_modules`, `route_plotted_elsewhere`, `cargo_file_of_the_srv`, `stored_engineering_not_known`; `TestWarningWording` |
| 12 | All thirteen state descriptions hold the one sentence about the envelope, with the new sentence; the schema text of every time property names what writes it; every largest answer fits the budget, and the kinds the largest `engineering_plan` answer leaves out are kinds its view never carries | `statetools`: `TestEveryStateDescriptionSharesTheEnvelopeSentence` with a subtest for each of the thirteen state tools; `TestEveryTimePropertySaysWhatWritesIt`; `TestLargestAnswerFitsBudget` with its fifteen subtests; `commander`: `TestEngineeringInputsCarryNoSideFileWarning` |
| 13 | The server instructions say to pass on what refreshes a value, and stay under 3,000 characters | `app`: `TestInstructionsSayToPassOnARefresh`; `TestInstructionsRules` |
| 14 | `match` returns every candidate a name matches, each spelling once, the exact spelling first; nothing for a name with no letters or digits; `Match` is unchanged | `match`: `TestAllMatches` with subtests `several_spellings`, `exact_spelling_first`, `repeated_spelling_once`, `none`, `no_letters_or_digits`; the existing tests of `Match` |
| 15 | `Service` resolves a station name to every matching spelling, also for a name typed exactly, and leaves the first in `StationName`; a caller's list is discarded; a query that only `Normalize` prepared is for its one name; an unknown name is worded as before | `search`: `TestResolveStationName` with subtests `exact`, `other_capitals`, `repeated_name`, `several_spellings_typed_in_none`, `several_spellings_typed_as_one`; `TestStationSpellingsAreTheServicesAlone`; `TestStationSpellingsOfANormalizedQuery`; `TestServiceStationSearchWithAName`; the existing tests of an unknown station name |
| 16 | A row named one of the spellings passes verification, and one named none of them is a breach | `search`: `TestVerifyStationName` with subtests `one_of_the_spellings`, `none_of_them`; `TestVerifyStationsChecksName` |
| 17 | The name filter sent to Spansh holds every spelling, in order, in one request; a query with one spelling sends what it sent before | `spansh`: `TestStationNameFilterHoldsEverySpelling`; the existing golden request tests |
| 18 | The text of `station_name` says every spelling is searched; `find_stations` by name answers as before | `searchtools`: `TestStationNameTextSaysEverySpelling`; `TestFindStationsByName` |
| 19 | Neither text for an unknown system has a branch for an empty field; every text `Service`'s errors produce is unchanged; `Service` always sets the field | `searchtools`: the existing tests of the unknown-system wording, with every hand-built error given its field; `search`: `TestUnknownSystemErrorNamesItsField` with subtests `stations`, `bodies`, `systems`, `stars`, `distance_from`, `distance_to` |
| 20 | `MinJumps` gives 0 for a NaN or a negative distance or range | `search`: `TestMinJumps` with subtests `nan_distance`, `nan_range`, `negative_distance`, `negative_range` |
| 21 | The changed schemas match their golden files, the tool list still names twenty, and every scenario still passes | `app`: `TestToolSchemasMatchGolden` (both); `TestScenarios` (both) |
| 22 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 23 | As a child process, every tool still answers | `cmd/elite-mcp`: `TestProcess`, under both `newest` and `older` |
| 24 | Live, against the real Spansh: a name filter with two real station names returns stations of both; every search scenario that names its systems still passes; the adapter's live tests pass | `spansh`: `TestLiveStationNameList` and the tests whose names start `TestLive`; `cmd/elite-mcp`: `TestLiveScenarios` |
| 25 | Live, against the real journal folder: the power comparison passes; every state scenario still passes; the checks and replays of earlier cycles still pass | `livecheck`: `TestLivePower`, the nine `TestLive…` comparisons of earlier cycles and the five replays; `cmd/elite-mcp`: `TestLiveState` |
| 26 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: the power draw in `commander` with its tests (the rule, the need, the walk, the other vessel), which is the part that needs the most care; then its words in `statetools`, the `app` test and the live check; then item 2 across `statetools` and `app`, measured against the budget; then the station name across `match`, `search`, `spansh` and `searchtools`; then items 4 and 5 and the docs, which are small and fully specified.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Step 14 calls the real Spansh API, read-only, about a hundred paced calls in all, and can take eight minutes. It sends Spansh only public system and station names from our own scenarios and tests.
- Steps 15 to 17 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected. The power file may then be minutes old or weeks old, stale or not, the ship's or the SRV's: `TestLivePower` passes in each of those states, and its count line says which it met.
- A step that reads the real journals prints counts only, except that a symbol check also prints a game code its table lacks. If one fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- This cycle adds no decoder and no table, so there is no fuzzing step and no cross-check step.
- Step 18 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/commander -count=1 -v -run '^(TestPowerDraw|TestPowerWalk|TestPowerOfAnotherVessel|TestNeeds|TestEngineeringInputsCarryNoSideFileWarning)$'`. The output has a `--- PASS:` line for every subtest named in criteria 1 to 7, each under its own test, and for `TestEngineeringInputsCarryNoSideFileWarning`, and no `--- FAIL` line. No line names `TestPowerDraw/same_ship_and_fit_older_than_the_journals_held`, `/other_ship_or_fit_older_than_the_journals_held` or `/change_the_older_file_cannot_show_is_not_seen`.
7. Run `go test ./internal/statetools -count=1 -v -run '^(TestShipLoadoutDescriptionSaysWhatItsFiguresAre|TestShipLoadoutSaysNoComparisonOfModules|TestPowerFileOfAnotherVesselIsNotKnown|TestWarningsEndWithTheirPartsAction|TestWarningWording|TestEveryStateDescriptionSharesTheEnvelopeSentence|TestEveryTimePropertySaysWhatWritesIt|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the eight tests; for `TestShipLoadoutDescriptionSaysWhatItsFiguresAre/power_panel`; for the five subtests of `TestWarningsEndWithTheirPartsAction` named in criterion 11; for thirteen subtests of `TestEveryStateDescriptionSharesTheEnvelopeSentence`; and for fifteen subtests of `TestLargestAnswerFitsBudget`. There is no `--- FAIL` line. Record in the results the line `largest answer:` of `TestLargestAnswerFitsBudget/engineering_plan`.
8. Run `go test ./internal/app ./internal/livecheck -count=1 -v -run '^(TestPowerDrawFromAnEarlierSession|TestInstructionsSayToPassOnARefresh|TestInstructionsRules|TestLivePowerLogic|TestToolSchemasMatchGolden|TestScenarios)$'`. The output has a `--- PASS:` line for each of the six tests; for `TestPowerDrawFromAnEarlierSession/nothing_changed_since`, `/a_roll_since` and `/written_in_another_vessel` under both `/newest` and `/older`; and for the six subtests of `TestLivePowerLogic` named in criterion 10. There is no `--- FAIL` line.
9. Run `go test ./internal/match ./internal/search ./internal/spansh ./internal/searchtools -count=1 -v -run '^(TestAllMatches|TestResolveStationName|TestStationSpellingsAreTheServicesAlone|TestStationSpellingsOfANormalizedQuery|TestServiceStationSearchWithAName|TestVerifyStationName|TestVerifyStationsChecksName|TestUnknownSystemErrorNamesItsField|TestMinJumps|TestStationNameFilterHoldsEverySpelling|TestStationNameTextSaysEverySpelling|TestFindStationsByName)$'`. The output has a `--- PASS:` line for each of the twelve tests and for every subtest named in criteria 14, 15, 16, 19 and 20. There is no `--- FAIL` line, and no line names `TestResolveStationName/exact_after_other_capitals`.
10. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly eighteen lines, each starting with `M`. Fourteen name a schema: `find_stations.json` and one for each of the thirteen state tools (`commander_ranks`, `commander_status`, `engineering_plan`, `engineers`, `material_trade`, `materials`, `missions`, `plotted_route`, `ship_cargo`, `ship_loadout`, `stored_modules`, `stored_ships`, `unclaimed_vouchers`). Four name a scenario output: `SL1.json`, `SL2.json`, `SL3.json` and `SL4.json`. Then run `git diff origin/feat/searches -- internal/app/testdata/scenarios/ | grep -c '^[-+] .*draw_'`. It prints `0`: no draw figure, draw time or stale flag of a scenario output changed. Then run `git diff --exit-code origin/feat/searches -- internal/scenarios/scenarios.go`. It exits 0 and prints nothing: no scenario and no `Check` changed.
11. Run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata internal/spansh/testdata`. Exactly two lines start with `M`: `internal/scenarios/testdata/journals/loadout/ModulesInfo.json` and `internal/spansh/testdata/replay/replay.json`. Every other line starts with `A` and names a path under `internal/spansh/testdata/replay/`, and there are at least two of them: the new golden request and its answer. No recorded answer, no earlier golden request and no other stored journal file changed.
12. Run `grep -rn --exclude='*_test.go' -e "does not hold in that slot" -e "does not rule out engineering" -e "are compared with those fitted" -e "listsOnlyHeld" -e "only an error built" internal cmd CLAUDE.md README.md docs/features.md docs/plan-milestone-2.md`. It prints nothing (`grep` exits 1 here, which is expected). Test files are left out, because a test that asserts the words are gone holds them. On `71b52e4`, before this cycle, the same command prints 14 lines: from `internal/commander/power.go`, `internal/statetools/loadout.go`, `internal/searchtools/errors.go`, the golden schema of `ship_loadout`, `CLAUDE.md`, `docs/features.md` and `docs/plan-milestone-2.md`. Then run `grep -n 'Field [!=]= ""' internal/searchtools/errors.go internal/searchtools/start.go`. It prints nothing: neither file tests an unknown-system error for an empty field (on `71b52e4` it prints 2 lines, one from each file).
13. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the twenty tools, and for the three other tests named. There is no `--- FAIL` line.
14. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`, then `go test ./cmd/elite-mcp -count=1 -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Both call the real Spansh API. The first has a `--- PASS:` line for `TestLiveStationNameList`, no `--- FAIL` line and no `--- SKIP` line, and its package line starts with `ok`. The second has a `--- PASS:` line for `TestLiveScenarios` and for a subtest for each of the twenty-four scenarios that name their systems (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`) and for `S1_older`, and no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
15. Run `go test ./internal/livecheck -count=1 -run '^(TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power)|TestReplay(StoredModules|Loadout|Materials|Recipes|Rolls))$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the fifteen tests, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. In each line that starts `replay`, `cases=` is followed by a number above 0 and `matched=` by the same number. There is one line that starts `live power:`. Record every `live` and `replay` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
20. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
21. Run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `50`. Then run `grep -ci "every spelling" docs/features.md`. It prints `1` or more (on `71b52e4` it prints `0`). Then run `grep -ci "reads the journals back" docs/features.md docs/plan-milestone-2.md CLAUDE.md`. Each of the three lines ends in a number above 0 (on `71b52e4` each ends in `0`). Then run `grep -ci "another vessel" docs/features.md CLAUDE.md`. Each of the two lines ends in a number above 0 (on `71b52e4` each ends in `0`). Then run `grep -c "TestLivePower" CLAUDE.md internal/livecheck/doc.go`. Each of the two lines ends in a number above 0 (on `71b52e4` each ends in `0`).
