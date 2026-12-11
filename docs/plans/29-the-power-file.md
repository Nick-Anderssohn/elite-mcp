# Cycle 29: The power file: a module with no figure, a file the server cannot use, and a file of another ship

**Promote:** yes — it corrects answers a user reaches today, adds nothing half-built, and every tool keeps its properties.

## Goal

A chat session that used the owner's copy of the server reported that every `ship_loadout` answer said the game's power file "was being rewritten" while the file was hours old and whole (`docs/feature-requests.md`, "Fourth round", F1 and F2). Four things follow.

1. **A module the power file lists with no figure is read as that:** no figure. The file is used, the draw is the sum of the figures it gives, and the module has no `power_mw`.
2. **A side file that is whole and that the server cannot use is told apart from one caught while the game writes it,** for all four side files: its own state, its own warning, and no further try.
3. **A power file the journals show was written while the player's ship was another gives no draw,** and the answer says so and how to get this ship's.
4. **The live checks fail when a side file is whole and the reader refuses it,** so that the fault of item 1 cannot come back unseen.

The decisions are in `docs/decisions.md`, "The power file: no figure, a file the server cannot use, and another ship's file" (2026-12-11).

## Read first

- `CLAUDE.md`, whole.
- `docs/decisions.md`: the entry named above, and "The tuning cycle" (2026-12-06), which decided how the power file is judged today. `docs/feature-requests.md`, "Fourth round": F1 and F2.
- `internal/journal/side.go`, whole: `readSide`, `sideDecoder`, the four decoders. `lines.go`: `field`, `required`. `side_test.go`, whole: `waits`, `TestSideFileRetry`, and the four subtests whose name ends in `is_not_ready`.
- `internal/journal/journaltest/side.go`: `ModuleDraw` and its `Omit`, which already leaves a key out; `HalfSide`, `EmptySide`.
- `internal/commander/source.go`: `SideState`, `SideFile`, `ModuleDraw`. `views.go`: `Known`, `PowerPlantNotListed`, `WarningKind`, `WarnSideFileNotReady`. `power.go`, whole. `state.go`: `commanderState` (`outfitChangedAt`, `firstShipAt`, `shipSince`), `fly`, `judgeStatus`. `cargo.go`: `judgeCargo`, which reads `shipSince`. `route.go`: `judgeRoute`. `needs.go`: `needShipAtPowerFile`, `powerFileNeeds`. `tracker.go`: where the side files are read and judged.
- `internal/commander/power_test.go`, whole: `powerFile`, `withPowerFiles`, `TestPowerDraw`, `TestPowerOfAnotherVessel`, `TestPowerWalk`. `engineering_inputs_test.go`: `TestEngineeringInputsCarryNoSideFileWarning`.
- `internal/statetools/loadout.go`: `shipLoadoutDescription`, `powerOutput`, `moduleOutput`, `drawPart`, `powerOut`. `envelope.go`: `warningWhy`, `warningParts`, `part.missing`. `status.go`: `legalStatePart`. In its tests: `envelope_test.go` (`warningKinds`, `TestWarningWording`), `tools_shared_test.go` (`sideFileKinds`), `loadout_test.go` (`TestShipLoadoutDescriptionSaysWhatItsFiguresAre`, `TestShipLoadoutSaysNoComparisonOfModules`, `TestPowerFileOfAnotherVesselIsNotKnown`), `status_test.go` (`descriptionRules`, `TestLargestAnswerFitsBudget`).
- `internal/livecheck/power_test.go` and `power_logic_test.go`, whole. `stations_test.go`: the model of a check that takes its reading again while the game writes.
- `internal/app/power_e2e_test.go`, whole: the model of a test through the real reader on both protocol paths.

## Builds on

Cycles 1 to 28, merged. Written against `feat/searches` at `1353da1`. Nothing of this cycle is built. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What was measured

On the build PC, read-only, on 2026-12-11. Every probe printed counts, key names and yes-or-no answers only.

| Fact | Value |
|---|---|
| The power file, read three times as the game rewrote it | 31 modules each time, every one with `Slot` and `Item`. Modules with no `Power` key: 3, then 1, then 1. Every one of them is a hull reinforcement package or a module reinforcement package, and none has a `Priority`. |
| The power file today | 30 of 31 modules have `Power`, each a number, 10 of them 0. 21 have `Priority`. Three key sets: `Item Power Priority Slot` 21, `Item Power Slot` 9, `Item Slot` 1. |
| What the merged reader does with it | Refuses the whole file for the one module without `Power`, reads it ten times with nine waits of 50 ms (473 ms and 468 ms measured through the built program), and answers that the game was rewriting it. No draw and no module's figure is given. |
| The other three side files today | `Status.json`, `NavRoute.json` and `Cargo.json` are each whole JSON and hold everything their decoder requires. |
| The journals | 37 files, one commander. 178 lines name a ship (`Loadout` 125, `LoadGame` 38, `ShipyardSwap` 14, `ShipyardNew` 1). None lacks a ship id, and no change is to a ship of the same type with another id. |
| Stretches aboard one ship | 16. At the start of 12 the power file on disk had been written aboard another ship; at the start of 3 aboard the same ship in an earlier stretch; at the start of 1 there was none. In 13 stretches the game wrote the file again; in 3 it never did, and through all 3 the file was another ship's. |
| When the game writes the power file | The journal holds a `ModuleInfo` line, with a time and nothing else, at each write: 88 lines. The newest has the file's own time. None is in the same second as a change of ship. |
| The `ship_loadout` description | 3,898 characters, under a limit of 4,000 that `descriptionRules` holds. With the four sentences of contract 5.3 it is 3,982; the most the limit allows is 3,999. |
| The power file against the loadout | The file is of the ship flown, with no module line and no change of ship after it. 6 modules have an engineered power draw, and the file's figure is within 0.005 MW of each. |
| The tests today | Coverage of statements: `commander` 98.2%, `journal` 98.2%, `statetools` 97.2%. The largest answer of a state tool is 44,434 of the 70,000 characters allowed. |
| Live checks before this cycle | `TestLivePower` passed with `used=0` in the runs of cycles 27 and 28, while the reader refused the file. Nothing failed. |

Not measured: what the SRV's or a fighter's power file lists, and whether the game left `Power` out before update 4.5.0.0. There is one file, rewritten in place.

## What changes

| Path | What happens |
|---|---|
| `internal/commander/source.go` | `SideState` gains `SideUnusable`. `ModuleDraw.Power` becomes an `Opt[float64]`. |
| `internal/commander/views.go` | `Known` gains `PowerFileOfAnotherShip`. `WarningKind` gains `WarnSideFileUnusable`. |
| `internal/commander/state.go`, `power.go`, `cargo.go`, `route.go`, `needs.go` | The history of the ship flown (contract 4). The four judges give the new warning (contract 3). The power rules of contracts 1 and 4. |
| `internal/journal/side.go` | The routine tells a whole file its decoder refuses from one that is not whole (contract 2). `decodeModulesInfo` no longer requires `Power` (contract 1). |
| `internal/statetools/loadout.go`, `envelope.go`, `status.go` | The words of contract 5. No property is added or removed. |
| `internal/livecheck/` | A new check, `TestLiveSideFiles`, with `TestLiveSideFilesLogic`. `TestLivePower` fails on a file the reader cannot use and counts more (contract 6). `doc.go`. |
| `internal/app/` | Tests through the real reader (contract 7). `testdata/schemas/ship_loadout.json` and `testdata/scenarios/CS1.json`, `CS2.json`, `CS3.json` are written again with `-update`, for the texts of contract 5 and nothing else. |
| Tests of `journal`, `commander`, `statetools`, `livecheck` | As the acceptance criteria name them. |
| `CLAUDE.md`, `docs/features.md` | Contract 8. |

Nothing changes in `internal/search`, `spansh`, `searchtools`, `engineering`, `match`, `upstream`, `toolkit`, `config`, `gamedata`, in `internal/archtest/rules_test.go`, or in the stored journal folders of `internal/scenarios`. No tool gains or loses a property, no decoder table row is added, and `internal/journal/journaltest` needs no new builder: `ModuleDraw.Omit` already leaves `Power` out.

## Contracts

Six names are fixed, because parts of the cycle meet at them: `commander.SideUnusable`, `commander.WarnSideFileUnusable`, `commander.PowerFileOfAnotherShip`, `commander.ModuleDraw.Power` as an `Opt[float64]`, the test `TestLiveSideFiles`, and the two count lines of contract 6. Every other name is the implementer's choice. An implementer may change a contract when the code demands it, and says what changed and why in the pull request.

### 1. A module with no figure

1. `decodeModulesInfo` requires the file's timestamp and its list of modules, and each module's `Slot` and `Item`. A module's `Power` and its `Priority` may each be absent, and a `null` counts as absent, as for every key the reader decodes. A `Power` of any other kind than a number still makes the file one the reader cannot use (contract 2).
2. **The decision (owner, 2026-12-11): a module the file lists with no figure has no figure. None is invented, and it is not read as 0.** <!-- PROTECTED --> `ModuleDraw.Power` is not given for it.
3. `Power.DrawMW` and `Power.DrawRetractedMW` are the sums of the figures the file gives. A module with no figure adds nothing to either.
4. A module of the loadout takes its `PowerMW` when the file lists the same module in the same slot with a figure. Otherwise it has none, and `not_known` lists nothing for it, as today for a module the file does not list.
5. A file whose every module lacks a figure is still used: the sums are 0.

### 2. The side-file routine

`readSide` stays the one routine for all four side files. What it returns for a file that is there:

1. **Whole** means that the content is one well-formed JSON value, as `encoding/json`'s `Valid` reports it. A line end after the value does not change that.
2. Content that is empty or only white space, that cannot be read, or that is not whole, is read again after `sideWait`, `sideTries` times in all, and is then `SideNotReady`. This is today's rule, unchanged.
3. **Content that is whole and that the file's decoder refuses is `commander.SideUnusable`, at once: no wait and no further try.** Its `At` and `Value` are zero. The next call reads the file anew.
4. The routine decides this, for every side file. No decoder and no caller does.
5. `SideUnusable` is added after `SideNotReady`, so the three states of today keep their values. Its `String` is `unusable`.

A whole file the decoder refuses is not a file caught in a write: the game truncates a side file and writes it again, and a part of a JSON value is never a whole one. So a further try could only read the same content, or a new file the next call reads anyway.

### 3. The four judges

1. `judgeStatus`, `judgePower`, `judgeRoute` and `judgeCargo` each give `Warning{Kind: WarnSideFileUnusable, File: <their file>}` for a `SideUnusable` file, and judge everything else as they do for a `SideNotReady` one: the same parts, each with the same `Known`.
2. Which warning a state of a side file gives is decided in one place that the four share.
3. `powerFileNeeds` adds no need for a `SideUnusable` file, as for one absent or not ready: no walk can judge it.
4. `EngineeringInputsView` never carries the new kind, as it carries no other kind of a side file.

### 4. A power file of another ship

1. The state keeps, for each commander, the history of the ship flown: one entry for the first ship the journals held show, and one for each change of ship after it, each with its time and the ship's id and type. Two ships are the same when `fly` takes them as the same today: the same id and the same type.
2. The history is the one record of which ship was flown when. The two times kept today, `firstShipAt` and `shipSince`, are its first and last entries' times: they are read from it and not held beside it. The cargo rule and `shipHeldAt` read them as before and do not change.
3. The ship at a time is that of the last entry at or before the time. There is none when the first entry is after the time.
4. **The decision (owner, 2026-12-11): a power file the journals show was written while the player's ship was another than the one flown now gives no draw.** <!-- PROTECTED --> The ship stays the player's ship while they are in its SRV or fighter, so a file written there, before the player left that ship for another, is such a file too, and its figures are no ship's. `judgePower`, for a file that is present and the current commander's: when the ship at the file's time is known and is not the ship flown now, `Power.Draw` is `PowerFileOfAnotherShip`; `DrawMW`, `DrawRetractedMW` and `DrawAsOf` are zero, `DrawIsStale` is false, no module takes a figure, and no warning is given. This is decided before the stale rule and before the check of the power plant.
5. Everything else is judged as today:
   - A file written aboard the ship flown now is stale when a module line or a change of ship came after it. A change of ship after such a file means the player left the ship and came back. The file is used and flagged, as today.
   - A file from a time at which the journals held do not show the player's ship is stale and used, as today: which ship was the player's then cannot be known. That is so when the file is older than every journal held, and when the journals of that time show no ship until after it, as after a login on foot or in the SRV. The words of contract 5 say so.
   - A file that is not stale is used only when it lists the ship's power plant, as today.
6. A file whose time is the time of a change of ship is taken as written aboard the ship changed to, by rule 3, and is not stale by that change, as today.
7. `needShipAtPowerFile` does not change. Once it is met, the ship at the file's time is the same however much further back the journals were read: every line since the entry in force is held, and an older file can only add entries before it, or show that the first entry held was itself a change of ship, at a time that is not after the file's. So the answer does not depend on what was asked before.

**What this takes back.** The tuning cycle's decision (2026-12-06) made a file from before a change of ship stale and still used. For a file the journals show was written while the player's ship was another, that is taken back: it is not used. The rest of that decision stands, as rule 5 lists it.

### 5. What the model reads

No property is added, removed or renamed. The texts below are fixed word for word. Everything else of the description and of the schema stays as it is, character for character.

1. `warningWhy` for `WarnSideFileUnusable`, where `<file>` is what `sideFileName` gives:

   > `<file>` is complete, and this version of the server cannot read it: it lacks something the server requires, or holds a value of a kind the server does not expect. What the file supplies is from the journal, or not known. Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it.

   The kind is in no row of `warningParts`: nothing the player does in the game is known to change it. The words of `WarnSideFileNotReady` do not change, and are now given only for a file that was not whole.

2. `warningWhy` for `WarnPowerDrawStale`:

   > The power draw may be out of date: a module changed, or the player left the ship for another and came back, after the game last wrote its power figures, or the journals read do not show the player's ship at that time, and then cannot show what changed since or which ship the figures are of.

   It keeps the words `power draw`, which tests look for, and still ends with the `how` of `drawPart`.

3. Four sentences of `shipLoadoutDescription` change. Each row gives the words that go and the words that take their place. The third says that the journals do not show the ship, not that they do not reach back: after a login on foot or in the SRV they reach back and still show no ship. The fourth says "not stale" because a stale file is used whatever power plant it lists. The sentences they replace were wrong on those two points.

   | Goes | Comes |
   |---|---|
   | `which gives one for each module the right-hand modules panel lists and does not say which modules are switched on` | `which lists the modules of the right-hand modules panel, not all with a figure, and does not say which modules are switched on` |
   | `draw_is_stale means a module changed, or the ship was switched, after that, so the figure may be out of date: the server reads the journals back to the time the file was written to tell whether a module or the ship changed since. ` | `draw_is_stale means a module changed, or the player left the ship for another and came back, after that, so the figure may be out of date: the server reads the journals back to the time the file was written to tell. ` |
   | `draw_is_stale is also true when the journals it can read do not reach back that far, because a change cannot then be ruled out. ` | `draw_is_stale is also true when the journals do not show the ship at that time, because a change cannot then be ruled out. ` |
   | `When the file does not list this ship's power plant, it was last written in another vessel, such as the SRV, so the draw is left out and named in not_known. ` | `When the journals show the file was written while the player's ship was another, or it is not stale and does not list this ship's power plant and so was last written in another vessel, such as the SRV, the draw is left out and named in not_known. ` |

4. Three schema texts:
   - `power.draw_mw`: `The sum of the figures in the game's ModulesInfo.json, in megawatts. The file lists the modules of the right-hand modules panel and gives no figure for some of them, as it has been seen to give none for hull and module reinforcement packages: such a module adds nothing to the sum. The file does not say which modules are switched on.`
   - `power.draw_is_stale`: `True when a module changed, or the player left the ship for another and came back, after draw_as_of, so the draw may be out of date: the server reads the journals back to draw_as_of to tell. Also true when the journals it can read do not show the player's ship at draw_as_of, because a change cannot then be ruled out, nor that the file was written while the player's ship was another. Opening the right-hand modules panel aboard the ship makes the game write it again if a figure changed.`
   - `modules[].power_mw`: `What the module draws, in megawatts, from the game's ModulesInfo.json. Absent when the answer gives no power.draw_mw, when the file does not list this module in this slot, and when it lists it with no figure.`

5. `part.missing` for `PowerFileOfAnotherShip`, on `drawPart`, whose `how` does not change:

   > The journals show that the game's power file, ModulesInfo.json, was last written while the player's ship was another than the one flown now, so its figures are not this ship's and are left out.

6. `legalStatePart.notWritten`, which today says the game has not written the legal state even when `Status.json` could not be read:

   > The game writes it only while it runs, and it has not written it, or its Status.json could not be used; the warnings say why when there is a reason.

   The `notWritten` texts of `drawPart`, `routePart` and `cargoPart` already say that the file could not be used, and do not change.

7. No text says that a module with no figure draws no power: the server does not know why the game leaves the figure out.

### 6. The live checks

1. **`TestLiveSideFiles`** (new) reads the four side files of the real folder through `journal`, and logs one line: `live side files: status=%s modules_info=%s nav_route=%s cargo=%s tries=%d`. Each `%s` is one of the check's own four words: `absent`, `present`, `not_ready`, `unusable`. It fails when a file is `unusable`. A file that is `not_ready` is read again, at most three readings of the four files in all, and fails the check when it is still `not_ready` on the last. The line gives each file's state on the last reading taken, and `tries` is how many readings were taken. An absent file passes. Nothing of a file's content is printed.
2. **`TestLivePower`** keeps everything it compares today, and adds:
   - It fails when any reading it takes of the power file is `SideUnusable`, whether or not a pair of one reading was judged.
   - Its line becomes `live power: stable=%d tries=%d used=%d stale=%d another_ship=%d agreed=%d compared=%d equal=%d walked_alone=%d walked_deep=%d unusable=%d without_figure=%d`. `another_ship` is 1 when the first view's draw is `PowerFileOfAnotherShip`; `unusable` is 1 when a reading was `SideUnusable`; `without_figure` is how many modules the power file of the judged pair lists with no figure.
   - The two views must still agree on whether the draw is known and why not, which now includes `PowerFileOfAnotherShip`.
3. Each check has its `Logic` test, on folders built by hand, that shows it can fail. No test of the default gate waits on the clock: each check is given the `journal.Options` its readers are made with, and its `Logic` test passes Options whose `Wait` returns at once, as the tests of `journal` do. `TestLivePower` goes on making a reader of its own for each `Tracker`: a reader holds a read position.

### 7. Tests through the real reader

In `internal/app`, on both protocol paths, on folders `journaltest` builds:

1. `ship_loadout` on a power file that lists one module with no `Power`: the draw is the sum of the others, that module's row has no `power_mw`, the other rows have theirs, and no warning speaks of the file.
2. `ship_loadout` after a change of ship, with the power file written before it: `power` has none of `draw_mw`, `draw_retracted_mw`, `draw_as_of`, `draw_is_stale`; `not_known` names `power.draw_mw` with the words of contract 5.5; no row has a `power_mw`; no warning speaks of the power draw.
3. `ship_loadout` after the player left the ship for another and came back, with the power file written before: the draw is the file's, `draw_is_stale` is true, and the warning of contract 5.2 is there.
4. Each of `commander_status`, `ship_loadout`, `plotted_route` and `ship_cargo` on a folder whose side file is whole and refused: the answer carries the warning of contract 5.1 naming that file, carries no warning that says `was being rewritten`, and `plotted_route` lists `route` in `not_known` and does not answer that no route is plotted.

### 8. Docs

`CLAUDE.md`: in the paragraph of `journal`, the three outcomes of contract 2 in place of "then not ready"; in that of `commander`, the power rules of contracts 1 and 4, the history of the ship flown, `SideUnusable` and the new warning kind; in that of `statetools`, nothing but what a changed sentence makes wrong; in that of `livecheck`, `TestLiveSideFiles` and what `TestLivePower` now fails on; and in "Commands", the fourteen checks of the journal command, in this order: `TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles)`, with a sentence on the new one in the paragraph before it. `internal/livecheck/doc.go` holds the same command and the same list of checks, and follows; its paragraph on the power check no longer says that the check passes with no usable power file, and it gains a paragraph on `TestLiveSideFiles`. `docs/features.md`: the power line of `ship_loadout` is written again, since two of its statements go wrong: it says that a file the journals show was `written while the player's ship was another` is not used, in those words; that a file which is not stale and does not list the ship's own power plant is not used; that a module changed, or the player left the ship and came back, makes the draw possibly out of date, and so does a time at which the journals do not show the ship; and that a module the file lists with no figure adds nothing to the draw.

## Rules and traps

- No test, rule or Validation step is weakened to get a pass.
- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, ship flown, module fitted, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. A fixture is built by hand. <!-- PROTECTED -->
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real files,** but for the exceptions `CLAUDE.md` lists. This cycle adds none: the four words of `TestLiveSideFiles` are the check's own. <!-- PROTECTED -->
- **The journal checks read a folder the owner is still playing in.** If one fails on something this plan does not cover, report what it printed. Do not widen a rule to pass it.
- **`judgeRoute` ends its switch on the file's state with a `default` that answers "no route plotted".** A new state falls into it. `judgePower` has a `default` that gives no warning, and `judgeStatus` and `judgeCargo` have no case for it. Contract 3.1 holds for all four; the route is where a miss gives a false answer.
- **The description of `ship_loadout` has 17 characters to spare** with the sentences of contract 5.3. No other sentence of it is changed, and none is added. If a sentence must say more, it says it in a schema text.
- **The largest answers.** `warningKinds` gains the new kind, so every largest answer but that of `engineering_plan` carries its sentence. `sideFileKinds` gains it too, so the largest `engineering_plan` answer does not. `toolkit.ResultBudgetChars` does not change.
- **Golden files.** `-update` writes four files again and no other: `internal/app/testdata/schemas/ship_loadout.json`, and `scenarios/CS1.json`, `CS2.json` and `CS3.json`, whose answers hold the sentence of contract 5.6. The stored journal folders do not change, and `TestStoredJournalsMatchTheirBuilders` passes unchanged.
- **Tests that fail on purpose,** found by reading, until their expectations follow this plan. Look for others before the first full test run.
  - `journal`: the test package stops compiling until the `commander.ModuleDraw` literals of `side_test.go` give `Power` as an `Opt`. Then `TestStatusFile/no_timestamp_is_not_ready`, and the subtest `lacking_what_is_required_is_not_ready` of `TestModulesInfoFile`, `TestRouteFile` and `TestCargoFile`: each content is whole, so each is now unusable, but for the case `a module no power`, which is now read. The four subtests are renamed, to `no_timestamp_is_unusable` and `lacking_what_is_required_is_unusable`: Validation step 7 looks for the old names. `TestSideFileRetry/ten_tries_of_fifty_milliseconds` counts the tries through a decoder that never accepts, on the content `{`, which is not whole: it fails if the routine no longer calls the decoder for such content, and then counts the tries another way. It still shows ten tries and nine waits.
  - `commander`: the test package stops compiling until the `ModuleDraw` literals of `power_test.go` give `Power` as an `Opt`. Then `TestPowerDraw/stale_after_a_ship_switch`, the second half of `TestPowerCapacity/no_plant_or_no_loadout` and the last case of `TestPowerWalk/first_ship_line_after_the_file_walks_on`: each wants the file's draw after a change to another ship. `TestPowerDraw/stale_after_a_ship_switch` is removed, and its two cases become `TestPowerOfAnotherShip/switched_after_the_file` and `/logged_in_aboard_another_ship`: Validation step 7 looks for the old name. `TestValuesHaveNames` and `TestSideState` do not fail; each gains the new value's name. `TestEngineeringInputsCarryNoSideFileWarning` does not fail either: it gains the new kind in its list of kinds and a case in which the four side files are unusable, or it shows nothing of the new kind.
  - `statetools`: `TestWarningWording`, until `warningKinds` and its cases hold the new kind, and its case `power_draw_stale`; `TestShipLoadoutDescriptionSaysWhatItsFiguresAre/draw_figures` and `/power_panel`, and `TestShipLoadoutSaysNoComparisonOfModules`, each for a phrase that goes; `TestCommanderStatusBuildsOutput/legal_state_not_known`, for the sentence of contract 5.6.
  - `app`: `TestToolSchemasMatchGolden` for `ship_loadout`; `TestScenarios/CS1`, `/CS2` and `/CS3`.
  - `livecheck`: `TestLivePowerLogic/line_holds_counts_only`, and the cases that compare a whole `powerCount`.
- **Tests that must pass unchanged:** `TestCargo` and `TestCargoCapacityComesFromTheLoadout` (`commander`), which rest on `shipSince`; `TestPowerOfAnotherVessel`, every subtest; `TestPowerDraw/switch_of_ship_in_an_older_file_after_it`, `/older_than_every_journal_file`, `/older_than_the_look_back` and `/first_ship_line_after_it_and_no_older_file`; `TestPowerWalk/same_answer_whatever_was_asked_before` and `/other_questions_walk_no_further`; the six subtests of `TestSideFileRetry` but for the counting named above; the four fuzz targets of `side_test.go`; `TestPowerDrawFromAnEarlierSession/nothing_changed_since`, `/a_roll_since` and `/written_in_another_vessel` (`app`); every test of `internal/search`, `internal/spansh`, `internal/searchtools` and `internal/engineering`.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- A new property of `ship_loadout`, such as a count of the modules with no figure. The schema texts say what an absent `power_mw` means.
- Reading the `ModuleInfo` journal line. The history of the ship flown says which ship a file was written aboard, and no write was in the second of a change of ship.
- A stale flag kept for each ship. A file of the ship flown now is still stale after the player left the ship and came back, though the ship's modules cannot have changed while it was stored. That is the tuning cycle's rule and stands.
- A power file older than the journals can show stays stale and used, and a stale file is still used whatever its power plant: the tuning cycle's rules. Not using the first was weighed and set aside: when such a file is this ship's and no figure has changed, opening the panel writes no new file, and the answer could then never give a draw.
- What the SRV's or a fighter's power file lists.
- F3 to F8 of the bug report: nothing reads those lines. A sentence in `find_stations` on black markets since update 4.5.0.0 is the owner's call and not in this cycle.
- `Status.json`'s `Flags`, and any new key of any side file.

## Acceptance criteria

| # | Criterion | Shown by |
|---|---|---|
| 1 | A power file with a module that has no `Power` is read, and that module has no figure. | `TestModulesInfoFile/modules`, `/a_module_with_no_power` (`journal`); the fuzz target `FuzzModulesInfoFile` |
| 2 | The draw is the sum of the figures given; a module with no figure has no `PowerMW`. | `TestPowerDraw/a_module_with_no_figure`, `/fresh` (`commander`) |
| 3 | A whole file its decoder refuses is unusable at once, with no wait, for each of the four files; a file that is not whole is still read ten times. | `TestSideFileUnusable/Status`, `/ModulePower`, `/Route`, `/Cargo`, `/not_whole_is_read_again`, `/read_anew_by_the_next_call`; `TestStatusFile/no_timestamp_is_unusable`; `TestModulesInfoFile/lacking_what_is_required_is_unusable`; `TestRouteFile/lacking_what_is_required_is_unusable`; `TestCargoFile/lacking_what_is_required_is_unusable`; `TestSideFileRetry`, its six subtests (`journal`) |
| 4 | Each judge warns of an unusable file and judges the rest as for one not ready; the route is not "no route". | `TestSideFileUnusableIsWarned/status`, `/power`, `/route`, `/cargo`; `TestPowerWalk/no_walk_without_a_usable_file`; `TestEngineeringInputsCarryNoSideFileWarning`, with the new kind and unusable files (`commander`) |
| 5 | A power file the journals show was written while the player's ship was another gives no draw, by the rules of contract 4. | `TestPowerOfAnotherShip/switched_after_the_file`, `/logged_in_aboard_another_ship`, `/away_and_back_is_stale`, `/switch_in_a_later_journal_file`, `/written_in_the_srv_of_the_ship_left`, `/in_the_second_of_the_switch`, `/ship_at_the_files_time_not_known`, `/same_answer_whatever_was_asked_before` (`commander`, new) |
| 6 | The history is the one record: the cargo rule and the walk are unchanged. | `TestCargo`, `TestPowerWalk`, `TestPowerOfAnotherVessel`, unchanged but for the case named under "Tests that fail on purpose" (`commander`); Validation step 7 |
| 7 | The words of contract 5, each held by a test. | `TestWarningWording/side_file_unusable`, with a case for each of the four files, `/power_draw_stale`, `/side_file_not_ready`; `TestShipLoadoutDescriptionSaysWhatItsFiguresAre/draw_figures`, `/power_panel`; `TestShipLoadoutSaysNoComparisonOfModules`; `TestPowerSchemaTexts/draw_mw`, `/draw_is_stale`, `/power_mw` (new); `TestPowerFileOfAnotherShipIsNotKnown` (new); `TestCommanderStatusBuildsOutput/legal_state_not_known`; `TestDescriptionRules/ship_loadout` (`statetools`); Validation step 7 |
| 8 | Every largest answer still fits. | `TestLargestAnswerFitsBudget`, every subtest (`statetools`) |
| 9 | Through the real reader, the four cases of contract 7. | `TestPowerDrawFromAnEarlierSession/a_module_with_no_figure`, `/written_aboard_another_ship`, `/away_and_back`; `TestSideFilesTheServerCannotUse/commander_status`, `/ship_loadout`, `/plotted_route`, `/ship_cargo` (`app`, new) |
| 10 | The schema and the three answers that hold a changed sentence are the only golden files that change. | `TestToolSchemasMatchGolden`, `TestScenarios` (`app`); Validation step 11 |
| 11 | Each live check can fail. | `TestLiveSideFilesLogic/all_whole_passes`, `/an_unusable_file_fails`, `/a_file_never_ready_fails`, `/absent_files_pass`, `/count_line`; `TestLivePowerLogic/an_unusable_file_fails`, `/another_ship_is_reported`, `/modules_without_a_figure_are_counted`, `/line_holds_counts_only`, and its subtests of today (`livecheck`) |
| 12 | On the owner's real files the reader refuses none, and the built program answers. | Validation steps 14 and 15 |
| 13 | The docs say what is built. | Validation step 19 |

A suggested split into parts, as a hint only: (a) `commander`'s new values and `journal`'s routine and decoder, with their tests; (b) `commander`'s history, power rules and judges; (c) `statetools`; (d) `livecheck`; (e) `app`, the golden files and the docs. Parts (b) to (e) need the names of (a). Part (b) is where care is needed: two rules that hold today read the times the history replaces.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network. This cycle changes nothing a search runs through, so the live tests against Spansh are not among the steps.
- Steps 14, 15 and 16 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real files prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any value from a journal or a side file into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- Step 17 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/search internal/spansh internal/searchtools internal/engineering internal/match internal/upstream internal/toolkit internal/config internal/gamedata internal/archtest/rules_test.go internal/scenarios/testdata`. It exits 0 and prints nothing.
7. Run `grep -rn "is_not_ready\|stale_after_a_ship_switch" internal --include=*_test.go`. It prints nothing (`grep` exits 1 when it prints nothing, which is expected). Then run `grep -c "one for each module the right-hand modules panel lists" internal/statetools/loadout.go`, `grep -c "or the ship was switched, after" internal/statetools/loadout.go`, `grep -c "or the ship was switched, after" internal/statetools/envelope.go` and `grep -c "it has not written it\." internal/statetools/status.go`. Each prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -rn "firstShipAt  *time.Time\|shipSince  *time.Time" internal/commander --include=*.go`. It prints nothing.
8. Run `go test ./internal/journal -count=1 -v -run '^(TestSideFileRetry|TestSideFileUnusable|TestAbsentSideFileIsNormal|TestStatusFile|TestModulesInfoFile|TestRouteFile|TestCargoFile|TestEverySideFileReadsThroughTheRoutine|TestStatusFolderErrors)$'`. The output has a `--- PASS:` line for each of the nine tests and for every subtest named in criteria 1 and 3, and no `--- FAIL` line. Then run `go test ./internal/journal -run '^$' -fuzz '^FuzzModulesInfoFile$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
9. Run `go test ./internal/commander -count=1 -v -run '^(TestPowerDraw|TestPowerCapacity|TestPowerOfAnotherVessel|TestPowerOfAnotherShip|TestPowerWalk|TestSideFileUnusableIsWarned|TestEngineeringInputsCarryNoSideFileWarning|TestCargo|TestCargoCapacityComesFromTheLoadout|TestRoute|TestLegalState|TestSideFileOfAnotherCommanderIsDiscarded|TestValuesHaveNames|TestSideState|TestStateAndTrackerAgree)$'`. The output has a `--- PASS:` line for each of the fifteen tests and for every subtest named in criteria 2, 4 and 5, and no `--- FAIL` line.
10. Run `go test ./internal/statetools -count=1 -v -run '^(TestWarningWording|TestShipLoadoutDescriptionSaysWhatItsFiguresAre|TestShipLoadoutSaysNoComparisonOfModules|TestPowerSchemaTexts|TestPowerFileOfAnotherShipIsNotKnown|TestPowerFileOfAnotherVesselIsNotKnown|TestCommanderStatusBuildsOutput|TestShipLoadoutBuildsOutput|TestShipLoadoutPowerParts|TestDescriptionRules|TestLargestAnswerFitsBudget|TestOnlyListedFieldsReachTheModel)$'`. The output has a `--- PASS:` line for each of the twelve tests, for every subtest named in criterion 7, and for `TestLargestAnswerFitsBudget/ship_loadout`, `/commander_status`, `/plotted_route`, `/ship_cargo` and `/engineering_plan`. There is no `--- FAIL` line.
11. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestPowerDrawFromAnEarlierSession|TestSideFilesTheServerCannotUse|TestLogHoldsCountsAndNoJournalValue|TestChecks|TestLiveChecks|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the ten tests, for every subtest named in criterion 9, for `TestPowerDrawFromAnEarlierSession/nothing_changed_since`, `/a_roll_since` and `/written_in_another_vessel`, and for `TestScenarios/CS1`, `/CS2`, `/CS3`, `/SL1`, `/SL2`, `/SL3` and `/SL4`. There is no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata`. It prints exactly four lines, each starting with `M`: for `scenarios/CS1.json`, `scenarios/CS2.json`, `scenarios/CS3.json` and `schemas/ship_loadout.json`.
12. Run `go test ./internal/livecheck -count=1 -v -run '^(TestLiveSideFilesLogic|TestLivePowerLogic|TestLiveStationsLogic)$'`. The output has a `--- PASS:` line for each of the three tests and for every subtest named in criterion 11, and no `--- FAIL` line. The real journal folder is not read.
13. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -cover ./internal/commander ./internal/journal ./internal/statetools`. Each of the three lines reports coverage of 95.0% of statements or more.
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, and for the three other tests named, and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the thirty state scenarios and no `--- SKIP` line. If the output has the words `journal folder not found`, this step could not run; it has not failed.
15. Run `go test ./internal/livecheck -count=1 -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles)$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for each of the fourteen tests, no `--- SKIP` line and no `--- FAIL` line. The line that starts `live side files:` has `status=present` and `modules_info=present`, and holds neither `unusable` nor `not_ready`. The line that starts `live power:` has `unusable=0`, and `without_figure=` followed by a number. Record both lines in the results. Then run `go test ./internal/livecheck -count=1 -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules)$' -v -args -journal`. The output has a `--- PASS:` line for each of the five tests, no `--- SKIP` line and no `--- FAIL` line. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run `grep -c "SideUnusable" CLAUDE.md`, `grep -c "TestLiveSideFiles" CLAUDE.md`, `grep -c "PowerFileOfAnotherShip" CLAUDE.md` and `grep -c "TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles)" CLAUDE.md`. Each prints `1` or more. Then run `grep -c "it passes with no usable power file" CLAUDE.md`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -c "written while the player's ship was another" docs/features.md` and `grep -c "Politics|SideFiles)" internal/livecheck/doc.go`. Each prints `1` or more. Then run `grep -c "whether a module or the ship changed since" docs/features.md` and `grep -c "no usable power file" internal/livecheck/doc.go`. Each prints `0` (`grep -c` exits 1 when it prints `0`, which is expected).
