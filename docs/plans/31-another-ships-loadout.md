# Another ship's last loadout

**Promote:** yes — each tool answers as before when the new argument is left out, the new argument and the new properties are whole in this plan, and nothing is stored.

## Goal

The requests are rows 1 and 3 of `docs/feature-requests.md`, "Second round": the last known loadout of a ship that is not the one flown, in `ship_loadout` and `engineering_plan`, with how old it is; and the rebuy cost of a stored ship, where known.

1. **`ship_loadout` takes `ship_id`,** the id of one of the player's ships, the number `stored_ships` shows as `id`. With it, the answer is that ship's last loadout the journals hold, through the mapping that shows the ship flown's. It says which ship it is of, that the ship is in storage, and when the game wrote the loadout.
2. **`engineering_plan` takes `ship_id` too.** Each `fitted_module` of the plan is then a module of that ship. The materials and the standings with the engineers stay the player's.
3. **`stored_ships` shows each stored ship's rebuy cost,** from that ship's last loadout line held, with its time; a ship no loadout line inside the look-back names has none, and the answer says why once.
4. **The rules are decided once, in `commander`:** an id is the ship flown's, a stored ship's, or not one of the player's ships; a ship that was sold is not; the power draw is the ship flown's alone. An answer about a ship named by its id does not depend on what was asked before.
5. **Without `ship_id`, both tools ask and answer as they do today.** `material_trade` takes no ship: its plan stays the ship flown's, and its texts say so.
6. **A journal check compares, for every stored ship, the answer by its id with a full read of the look-back,** and the built program is asked by an id it gave itself, on the real folder, for a player with no stored ship and for one with several.

## Background

- **The data is held; no question serves it.** The game writes a `Loadout` line when the player boards a ship, logs in aboard it or leaves outfitting, and after every `ShipyardSwap` (`docs/research/journal-keys-second-round.md`, sections 3 and 4). `commander.State` keeps a loadout under each ship's id (`commanderState.loadouts`), patched by the module lines written while that ship was flown, and never drops one. `State.LoadoutOf` already reads it for any ship: the loadout replay compares it with the game's next loadout line of that ship, flown or not. What is missing is a question of the `Tracker` that serves it, a rule for whose ship an id is, and the words.
- **A stored ship's last loadout line can lie far back.** On the build PC one stored ship's newest loadout line is in the newest journal file and the other's is 26 files back. `ship_loadout` today reads back only until it holds the ship flown's loadout. An answer by id that read no further would depend on what was asked before, which is the fault request 5 of the same round found in the stored tools (`docs/decisions.md`, "Tuning from live use").
- **So the two new questions read every journal file inside the look-back,** as `stored_ships` does, through the need that question already has (`needWholeLookBack`), and not through a new need "that ship's loadout line". The reasons: the id comes from `stored_ships`, whose answer is of the whole look-back, and the two must agree on which ships are the player's and on each ship's name and ident; whether an id is the player's is decided by the stored ships held, which that walk reads; a narrower need would be met at the ship's loadout line and leave its name, its ident and whether it is still the player's to whatever was read before; and a ship with no loadout line, or an id that is no ship's, walks to the end in any case. The cost is one read of the look-back for the life of the process, about 0.1 s on the build PC, which `stored_ships` has usually paid already.
- **One rule says whose ship an id is: what `stored_ships` shows.** The ship flown, in `flying`, and the stored ships, in `ships`. A sale takes a ship out of the stored ships (`heldStoredShips.remove`), so a sold ship's id is no ship of the player's and is refused, though the state still holds its loadout. No new state is kept for a sale.
- **The power file is one file.** The game writes `ModulesInfo.json` for the ship the player is aboard. Cycle 29 decided that a file the journals show was written while the player's ship was another gives no draw (`commander.PowerFileOfAnotherShip`). A stored ship gets no draw at all, with a reason of its own.
- **Whether a model reads the schema of a tool's answer depends on the client.** It is always given a tool's description and the schema of its arguments. So what a model must know to use `ship_id` is in that argument's text, and what it must know to read an answer rightly is in the answer itself: a property whose name says it, a note, or an entry of `not_known`. The schema text of a property says the same for a client that shows it.
- **A refusal is an error result, and the live test fails on one.** `TestLiveState` asks each state scenario with its fixed arguments and fails on an error result. An id of a hand-built folder is no ship of the real player's. So a scenario that names a ship says how the live call gets its id: from `stored_ships`, asked of the same program first.
- **The decisions.** `docs/decisions.md`, "2026-12-11 — The plan set from cycle 30: scope, privacy and sources": another ship is named by its id, the number `stored_ships` shows, and `material_trade` is not given another ship.

## Read first

- `CLAUDE.md`, whole; the paragraphs of `commander`, `statetools`, `scenarios` and `livecheck` word for word.
- `docs/feature-requests.md`, "Second round", requests 1, 3 and 5. `docs/research/journal-keys-second-round.md`, sections 3 and 4.
- `docs/decisions.md`: the entry of 2026-12-11 named above; "The power file: no figure, a file the server cannot use, and another ship's file" (2026-12-11); "Tuning from live use" (2026-12-06), where the two stored questions came to read the whole look-back; "The blind test's findings" (2026-12-07), which decided that the rebuy cost is not built; and "Milestone 2: two decisions before the plan" (2026-12-05), on a state tool returning a ship's name and ident.
- `docs/plans/29-the-power-file.md`, contract 4: the history of the ship flown, and how a power file of another ship is worded.
- `internal/commander/loadout.go`, whole: `heldLoadout`, `patch`, `LoadoutOf`, `CurrentLoadout`, `loadoutWarnings`. `state.go`: `commanderState` (`loadouts`, `names`, `ship`), `fly`, `shipNames.with`, `reason`. `stored_ships.go`, whole. `power.go`: `judgePower`, `capacityOf`, `withPower`. `needs.go`, whole. `tracker.go`: `ask`, `question`, `reading`, `Loadout`, `EngineeringInputs`, `StoredShips`. `views.go`: `Known`, `LoadoutView`, `EngineeringInputsView`.
- `internal/commander/stored_walk_test.go`: `TestStoredStationWalk`, the model of a test of a walk and of "the same answer whatever was asked before". `engineering_inputs_test.go`. `loadout_test.go`: `TestLoadoutBelongsToOneShip`. `tracker_test.go`: `TestNoViewHoldsTheAccountID`. `power_test.go`: `TestPowerWalk/other_questions_walk_no_further`.
- `internal/statetools/loadout.go`, whole. `engineeringplan.go`: the description, `planOutput`, `planErrorText`, `entryErrorText`. `planentries.go`: `planEntryInput`, `resolvePlanEntries`, `fittedFor`. `materialtrade.go`: the description and `materialTradeInput`. `storedships.go`, whole. `status.go`: `shipOutput`, `shipOutAs`. `envelope.go`: `part.missing`, `warningParts`. `statetools.go`: the `Tracker` interface.
- `internal/statetools` tests: `status_test.go` (`descriptionRules`, `TestDescriptionRules`, `TestDescriptionNamesWhatLeavesThePC`, `TestLargestAnswerFitsBudget`), `tools_shared_test.go` (`TestSchemaComesFromDomain`), `envelope_test.go` (`timePropertyWords`, `TestEveryTimePropertySaysWhatWritesIt`), `blindtest_test.go` (`TestTextsOfTheBlindTest`, `TestFlyingHoldsNoValue`), `loadout_test.go` (`drawLeftOut`, `TestPowerFileOfAnotherShipIsNotKnown`), `helpers_test.go` (`fakeTracker`, its `asked`), `ship_names_test.go`.
- `internal/scenarios/scenarios.go`: `Scenario`, `SL1` to `SL4`, `EP1`, `SS1`. `livecheck.go`: `liveChecks`, `knownOrListed`, `powerIsSound`. `journals_test.go`: `buildFleetFolder`, `buildPlanFolder`, `TestStoredJournalsMatchTheirBuilders`.
- `cmd/elite-mcp/livestate_test.go`, whole. `process_test.go`: `askEveryScenarioOf`, `askEachOnItsFolder`.
- `internal/app/stored_stations_e2e_test.go`: the model of a test through the real reader. `golden_test.go`; `e2e_test.go` (`TestEveryQuestionHasAScenario`); `helpers_test.go`: the `-update` flag.
- `internal/livecheck/stations_test.go` and `stations_logic_test.go`, whole: the model of the new check. `replay_test.go`: where the loadout replay reads `LoadoutOf`.

## Builds on

Written against `feat/searches` at `eb595ea`, which holds cycles 1 to 29. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

One thing an earlier change of this run makes, which this plan uses:

- **The rebuy cost a `Loadout` line gave is held in `commander` with the loadout of the ship the line is of, together with that line's time, for every ship the state keeps a loadout of, not only the ship flown; and the mapping from a held loadout to the answer of `ship_loadout` does not assume the ship flown for the rebuy cost or for a module's ammunition.** The need: this plan shows a stored ship's rebuy cost in `stored_ships`, and another ship's loadout in `ship_loadout`, through that same held value and that same mapping.

This plan is written against code in which `decodeLoadout` does not read `Rebuy` yet. The rebuy cost of a row of `stored_ships`, and the rebuy cost and ammunition in another ship's `ship_loadout` answer, rest on that earlier change. This plan supposes of the merged code:

- that it holds the rebuy cost among the figures of the loadout held (`commander.ShipFigures`), with the loadout's own time, and that `State.LoadoutOf` gives it for any ship;
- that `ship_loadout` shows it as `rebuy_cost_cr`, with a note in the answer when it is 0, and each module's ammunition with a note of its own, all mapped from the loadout alone, so that another ship's answer carries them with nothing added here;
- that the description of `stored_ships` says `A ship's rebuy cost is not shown; ship_loadout gives that of the ship the player flies.`, and that `TestFlyingHoldsNoValue` still forbids `stored_ships` a property named for a rebuy. This plan changes both (contract 7).

Where the merged code holds or names any of it otherwise, use the merged one: read the rebuy cost from the loadout held for the ship, never decode it a second time. If `feat/searches` does not hold a `Loadout` line's rebuy cost with each ship's loadout when this plan is built, report blocked: this plan adds no decoding.

The same change gives `journaltest.Loadout` a field that writes the line's rebuy cost; left unset, the builder writes a rebuy cost of 0, as it does today. Use that field. If the merged builder has none, add one that writes `Rebuy` as given and, left unset, what the builder writes today.

## What was measured

On the build PC, read-only, on 2026-12-11, in a checkout of `229f60b`, whose code is that of `eb595ea`. Every probe of the journal folder printed counts, key names and yes-or-no answers only. The journal figures are also in `docs/research/journal-keys-second-round.md`, sections 3 and 4.

| Fact | Value |
|---|---|
| The description limit | `descriptionRules` (`internal/statetools/status_test.go`) fails a state tool's description of 4,000 bytes or more. It counts bytes. |
| `ship_loadout`'s description | 3,982 bytes, and its line in the golden schema 4,007. With the three edits of contract 6.1 it is 3,980. |
| `engineering_plan`'s description | 3,779 bytes at `eb595ea`, and its line in the golden schema 3,816. An earlier change of this run may add up to 100 bytes to it; the clause it plans has 75, which gives 3,854. The sentence of contract 6.4 has 98: 3,952 from there, and 3,977 from the worst start of 3,879. |
| `stored_ships`' and `material_trade`'s descriptions | 2,063 and 2,506 bytes; with the words of contracts 7 and 8, 2,401 and 2,578. The sentence contract 7 replaces has 34 bytes today; a longer one in its place leaves the same 2,401. |
| The largest answers | `ship_loadout` 37,801 characters (39,996 with modules named), `engineering_plan` 44,434, `stored_ships` 36,986, of the 70,000 of `toolkit.ResultBudgetChars`. This plan adds to a stored ship's row about 75 characters, 50 rows to a page, one entry of `not_known` and one note: about 4,500. To `engineering_plan` it adds one `ship` and two short properties, under 600. A stored ship's `ship_loadout` answer has no draw, so the largest stays the ship flown's. |
| An argument whose zero is a value | `find_bodies`' `landable` and a module's `class` in `find_ships_and_modules` are pointer arguments, so that "left out" differs from false and from 0; a test holds `landable`'s schema to `null` or `boolean`. A pointer to a whole number is inferred by the SDK as `integer` or `null`, and a `Min` still applies (tried with `toolkit`'s schema inference). |
| Coverage of statements | `commander` 98.0%, `statetools` 97.2%. |
| The journal folder | 37 journal files, one commander, every file inside the look-back of 180 days. |
| `Loadout` lines | 125. Every one has `Ship`, `ShipID`, `ShipName`, `ShipIdent` and `Rebuy`. `ShipIdent` is never blank. `Rebuy` is 0 on 5 lines, each the first loadout line of its ship: 0 is a value the game writes. Three ship ids have a loadout line, and no id has loadout lines of two ship types. |
| Stored ships | The newest `StoredShips` line lists 2 ships. Both have a loadout line; the newest of each is 0 and 26 journal files back. An entry of `ShipsHere` never has a `Name`; an entry of `ShipsRemote` always has. |
| When the game writes a loadout | All 14 `ShipyardSwap` lines are followed by a `Loadout` line within 10 seconds. |
| Module lines and the ship | None of the 226 `EngineerCraft` lines names a ship. Each of the 47 `ModuleBuy` and 7 `ModuleRetrieve` lines has a `ShipID`. |
| A sold ship | No `ShipyardSell` and no `SellShipOnRebuy` line is in the folder, and no swap or purchase sold the ship flown before. The rule for a sold ship is tested on hand-built folders alone, and every live check passes with no sale. |
| Reading the whole look-back | `TestLiveStations`, which reads the folder three times, takes 0.37 s; its line has `ships=2` and `walked_ships=37`. |
| A refusal and the live test | `judgeLive` (`cmd/elite-mcp/livestate_test.go`) fails a scenario on any error result, and prints nothing of it. |
| A ship id in `journaltest` | Every builder that writes a ship's id reads 0 as "the default id", so no built line has a ship of id 0. |

Not measured: whether the game ever gives a new ship the id of a ship that was sold. The plan matches a stored ship and a loadout by id alone, as `State.LoadoutOf` and the loadout replay do. A ship id of 0 is a ship's id in the game, so `ship_id` left out and `ship_id` 0 are different calls.

## What changes

| Path | What happens |
|---|---|
| `internal/commander/views.go` | `Known` gains `NotTheShipFlown`. `LoadoutView` and `EngineeringInputsView` say whose ship they are of (contract 1). |
| `internal/commander/loadout.go`, `power.go`, `stored_ships.go`, `needs.go`, `tracker.go` | The rule of contract 1, the two questions of contract 2, a stored ship's loadout and power (contract 3), the needs of contract 4, and a stored ship's rebuy cost (contract 7). Where the code sits is the implementer's choice. |
| `internal/statetools/statetools.go` | The `Tracker` interface gains the two questions. |
| `internal/statetools/loadout.go`, `engineeringplan.go`, `planentries.go`, `materialtrade.go`, `storedships.go`, `envelope.go`, `status.go` or a new file | The arguments, the properties, the refusals and the words of contracts 5 to 8. |
| `internal/statetools` tests | New tests as the acceptance criteria name them; `fakeTracker` answers the two questions and records the id asked; the tests named under "Traps" follow. |
| `internal/commander` tests | New tests as the acceptance criteria name them; `TestNoViewHoldsTheAccountID` and `TestValuesHaveNames` gain the new views and the new value. |
| `internal/journal/journaltest` | Only what "Builds on" says of the rebuy field, if the merged builder lacks it. No new builder. |
| `internal/scenarios/scenarios.go`, `livecheck.go`, `check.go` | Scenarios `SL7`, `EP4` and `SS2`; how a scenario's live call gets its ship (contract 9); the live rules of contract 9; `SS1`'s live check gains the rebuy rules. |
| `internal/scenarios/journals_test.go`, `internal/scenarios/testdata/journals/hangar/` | The builder of the folder `hangar` and the folder it writes (contract 9). |
| `internal/scenarios` tests | `TestChecks`, `TestLiveChecks` and `TestLiveChecksNeverCarryAValue` cover the new scenarios and rules; `TestLiveArgs` is new. |
| `internal/app/testdata/` | Written with `-update`: `schemas/ship_loadout.json`, `engineering_plan.json`, `stored_ships.json` and `material_trade.json` change; `scenarios/SL7.json`, `EP4.json` and `SS2.json` are new; `scenarios/SS1.json` changes. |
| `internal/app` tests | `TestAnotherShipThroughTheReader`, new. |
| `cmd/elite-mcp/livestate_test.go`, `process_test.go` | `TestLiveState` makes the first call of contract 9; `TestLiveStatePrintsNoValue` and `TestLiveStateNeverRunsASearch` cover it; `markedAnswer` passes the new live checks, of which two bind what it may hold: it has no `ship_in_storage`, since it holds a power draw, and its own `rebuy_cost_cr` and that of its `ships` row are both above 0, since `rebuy_cost_note` is one top-level name judged by the rule of `ship_loadout` and by that of `stored_ships`; `TestProcess` asks `SL7`, `EP4` and `SS2` of a child process. |
| `internal/livecheck/` | `TestLiveShipLoadouts` and `TestLiveShipLoadoutsLogic`, new (contract 10). `doc.go`. |
| `docs/acceptance-questions.md` | Three questions: `SL7` under `ship_loadout`, `EP4` under `engineering_plan`, `SS2` under `stored_ships`, each with the words of its scenario. |
| `CLAUDE.md`, `README.md`, `docs/features.md` | Contract 11. |

What does not change: no decoder, no decoder table row and no event of `commander`; the questions `Tracker.Loadout`, `Tracker.EngineeringInputs` and `Tracker.StoredShips`, their needs and their walks; what `State` holds of a sale; `internal/search`, `spansh`, `searchtools`, `engineering`, `gamedata`, `match`, `upstream`, `toolkit`, `config`, `buildinfo` and `internal/archtest/rules_test.go`; the tool list and `internal/app/testdata/tool_list.json`; the server instructions in `internal/app/app.go`; the stored journal folders that exist; and the golden answers of every scenario that names no ship, but for `SS1`.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides with an existing one, the project already writes that kind of value another way, the import rules forbid it, or a dependency behaves differently than this plan assumed), build what works, keep the need each contract states, and say in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not fix are yours to choose.

**Fixed names,** because parts of the work and Validation steps meet at them: the methods `Tracker.LoadoutOfShip` and `Tracker.EngineeringInputsOfShip`; `commander.NotTheShipFlown`; the argument `ship_id`; the properties `ship_in_storage`, `rebuy_cost_cr`, `rebuy_as_of` and `rebuy_cost_note`; the scenario ids `SL7`, `EP4` and `SS2` and the folder name `hangar`; the test `TestLiveShipLoadouts` and its count line; and every test name in the acceptance criteria. One exception: if the merged `ship_loadout` names the ship flown's rebuy cost otherwise than `rebuy_cost_cr`, the row of `stored_ships` takes that name, and the pull request says so.

### 1. Whose ship an id is

**Invariant:** A ship is named by its id alone, never by its name, its ident or its type. Two ships can share a type or a name, and an id needs no rule for a tie. <!-- PROTECTED -->

**Invariant:** An id is one of the player's ships when it is the id of the ship the player flies or of a stored ship, as `stored_ships` shows them. No other id is, and a ship that was sold is not, whether or not the state still holds a loadout under its id. <!-- PROTECTED -->

`commander` decides it, in one place, from the state after the walk of contract 4. A question that names a ship finds one of four cases:

| Case | When | What the view gives |
|---|---|---|
| The ship flown | The ship flown is known, with its id, and the id is its id. | What the question that names no ship gives: the same ship, loadout and power, the same warnings. |
| A ship in storage | The id is that of a ship `State.StoredShips` gives for the view's clock: a list of stored ships is held, and the ship is in it after every line since, at a station or in transit. | Contract 3. |
| Not one of the player's ships | Neither of the above, and both a list of stored ships and the ship flown, with its id, are held. | No ship, no loadout, no power. |
| Cannot be told | Neither of the first two, and no list of stored ships is held, or the ship flown or its id is not known. | No ship, no loadout, no power. |

1. Both views say which case they are of, through one field of a closed set of four values. A view of a question that names no ship is of the ship flown.
2. An id of 0 is an id like any other.
3. Only the current commander's ships are looked at, as for every part of the state.
4. Nothing is added to what the state keeps of a sale, and no loadout held is dropped: `State.LoadoutOf` and the loadout replay read as before.

Needed by `statetools`, which words each case and decides nothing; by the journal check of contract 10; and by the tests of `app`.

### 2. The two questions

`Tracker.LoadoutOfShip(ctx, id)` returns a `LoadoutView`, and `Tracker.EngineeringInputsOfShip(ctx, id)` an `EngineeringInputsView`.

1. Each runs through `ask`, the one path every question takes, and answers from one snapshot: for `EngineeringInputsOfShip`, the ship, its loadout, the materials and the progress with the engineers are of one moment, as for `EngineeringInputs`.
2. `LoadoutOfShip` reads `ModulesInfo.json`, as `Loadout` does: it cannot know before the walk whether the id is the ship flown's. `EngineeringInputsOfShip` reads no side file.
3. `EngineeringInputsOfShip` gives the materials and the engineers exactly as `EngineeringInputs` gives them, whatever the ship, with the same warnings in its `Meta`.
4. A view of the two last cases of contract 1 still carries its `Meta`, so the call's read counts are logged.

Needed by `statetools`' two tools, which each ask one question a call; and by `livecheck`.

### 3. A ship in storage

1. **The ship** is the stored ship as `State.StoredShips` gives it: the same type code and type name, id, name and ident. Nothing of a ship's identity is worked out a second way.
2. **The loadout** is the one held under the id, as `State.LoadoutOf` gives it: the game's last loadout line for the ship, with every module line applied since, its time and the time its modules last changed. Whatever the earlier change of "Builds on" holds with a loadout comes with it.
3. **With no loadout held under the id,** the loadout is not known for the reason the walk ended, `NotInJournals` or `BeyondLookBack`. It is never `NotWrittenYet`: a login still arriving writes no loadout of a stored ship.
4. **The power.** The capacity is `capacityOf` the loadout, as for the ship flown.

   **Invariant:** The power draw is the ship flown's alone. A view of a ship in storage has `Power.Draw` `NotTheShipFlown`, no draw figure, no draw time, no stale flag, and no module with a `PowerMW`. <!-- PROTECTED --> The game keeps one `ModulesInfo.json`, written for the ship the player is aboard.
5. **The warnings.** `loadoutWarnings` of the loadout, as for the ship flown. No warning about `ModulesInfo.json` and no `WarnPowerDrawStale`, whatever state the file is in: it is not used.
6. `NotTheShipFlown` is added to `Known` after `PowerFileOfAnotherShip`, so the values of today keep theirs.

### 4. The walk

**Invariant:** The answer to a question that names a ship does not depend on what was asked before it, and asking it changes the answer of no other question. <!-- PROTECTED -->

1. Each of the two questions has the needs of the question it extends (`loadoutNeeds`, `engineeringInputsNeeds`) joined with those of the stored ships question (`storedShipsNeeds`), which hold `needWholeLookBack`. No new need is written.
2. So the walk goes on to the look-back cap or the oldest file, and the view is of every journal file inside the look-back. Every input of the answer lies inside it: the list of stored ships and every line since, the ship's loadout line, the module lines written while it was flown, which are in the same file or a later one, and the lines that gave the ship's name and ident.
3. `loadoutNeeds`, `engineeringInputsNeeds` and `storedShipsNeeds` do not change, and neither does the walk of any question that exists.

### 5. One mapping

**Invariant:** One function maps a `LoadoutView` to the answer of `ship_loadout`, whatever ship the view is of. A stored ship's answer has the same properties as the ship flown's, each built by the same code with the same schema text; no property is written a second time for a ship in storage. <!-- PROTECTED -->

**Invariant:** Without `ship_id`, `ship_loadout` asks `Tracker.Loadout` and `engineering_plan` asks `Tracker.EngineeringInputs`, once, and each answer is what it is today, property for property.

1. The differences a stored ship makes to a `ship_loadout` answer are these and no others:
   - `ship_in_storage` is present and true;
   - `power` holds no draw, and `not_known` lists `power.draw_mw` with the words of contract 6.3;
   - no row has a `power_mw`;
   - a `ship.name` or `ship.ident` the journals read do not give is listed in `not_known` with the why of contract 6.2, in place of "The game has not written it yet.", which is not true of a ship in storage; its how is the same.
2. Every other part that is not known is worded as for the ship flown, by the same `part`.
3. `engineering_plan` resolves its entries against the loadout of the view it asked for, through `resolvePlanEntries`, the one resolver. Nothing of the resolver knows which ship the loadout is of.
4. `statetools` sums nothing and decides nothing of contract 1.

### 6. What the model reads of `ship_loadout` and `engineering_plan`

The words below are fixed. Each must be true of what is built: where the build differs from this plan, the words follow the build, and the pull request says so. Every other sentence of the two descriptions and every other schema text stays as the merged code has it.

**Invariant:** The server instructions do not change. The words of `internal/app/app.go` on `ship_loadout`, `engineering_plan`, `material_trade` and `stored_ships` are the ones the merged code has: they stay true, and their spare room is for the tools later work adds.

**6.1 The description of `ship_loadout`.**

**Invariant:** The description of `ship_loadout` stays under 4,000 bytes, and this plan changes in it only what would otherwise be untrue, and what it must shorten to make room for that.

Three edits, 2 bytes fewer in all on the text of `eb595ea`, which has 17 bytes of room:

| Where | Edit |
|---|---|
| The opening, `Reports what is fitted to the ship the player flies in Elite Dangerous` | Add `, or to the stored ship of ship_id` before the colon. |
| After the sentence that ends `the draw is left out and named in not_known. ` | Add the sentence `A stored ship gets no draw. ` |
| The sentence `Every module is listed by default, without its modified values. ` | Remove it. It is what is shortened: the text of the argument `modules` says it, and the sentence that follows implies it. |

If the merged description no longer holds the sentence to remove, shorten another sentence that no test holds word for word, by at least 62 bytes, and say which in the pull request. A test holds the two additions, that the sentence removed is gone, and the limit.

**6.2 `ship_loadout`'s arguments and properties.**

- `ship_id`, an argument that may be left out, a whole number of 0 or more. Left out, or `null`, it is not given; 0 is given. Its text, which is where a model learns what the argument does:

  > The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to report that ship in place of the ship the player flies. For a ship in storage the answer is its loadout as the game last wrote it, with every change the journal logged while it was flown since, read from the journal files inside the server's look-back, or listed in not_known when they hold none: loadout_as_of says when the game wrote it, ship_in_storage is true, and no power draw is given, because the game keeps one power file, ModulesInfo.json, written for the ship the player is aboard. The id of the ship flown gives the same answer as leaving ship_id out. An id that is not one of the player's ships, such as that of a ship that was sold, is refused, and so is an id the server cannot place for want of the game's list of stored ships. Leave it out for the ship flown: 0 is a ship's id.

- `ship`, whose text today says `The ship the player flies.`:

  > The ship the answer is of: the ship the player flies, which stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter; or, with ship_id, the ship of that id.

- `ship_in_storage`, new, present only when true:

  > Present, and true, only when the answer is of a ship in storage, named by ship_id. Its loadout, when known, is as old as loadout_as_of and modules_changed_at say, and power gives no draw.

- The why of a `ship.name` or `ship.ident` that no journal file read gives, for a ship in storage: `No journal file the server read gives it for this ship, which is in storage.` The how stays `shipLoadoutHow`.

**6.3 The draw of a ship in storage.** `part.missing` for `NotTheShipFlown`, on `drawPart`, whose `how` does not change:

> This ship is in storage, and the game keeps one power file, ModulesInfo.json, which it writes for the ship the player is aboard, so the server gives no draw for a ship in storage.

**6.4 `engineering_plan`.**

- `ship_id`, as in 6.2. Its text:

  > The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to plan for that ship in place of the ship the player flies: every fitted_module of the plan is then a module of that ship, as the game last wrote its loadout, with every change the journal logged while it was flown since. The answer then gives ship and, when that loadout is known, loadout_as_of, and ship_in_storage for a ship in storage. The materials and the ranks with the engineers are the player's, whatever the ship. An id that is not one of the player's ships, such as that of a ship that was sold, is refused, and so is an id the server cannot place for want of the game's list of stored ships. Leave it out for the ship flown: 0 is a ship's id.

- Three properties of the answer, present only when `ship_id` was given:
  - `ship`, mapped by `shipOutAs`, the one helper that shows a ship, with the rule of 6.2 for a name or an ident not given: `The ship the plan is for. Present only when ship_id was given.`
  - `loadout_as_of`: `When the game last wrote that ship's loadout, in UTC, RFC 3339. It writes the next one when the player leaves outfitting, boards the ship or logs in aboard it. A fitted_module entry starts from the engineering of that loadout, with every change the journal logged since. Present only when ship_id was given; absent and listed in not_known as loadout when the loadout is not known.`
  - `ship_in_storage`, present only when true: `Present, and true, only when the plan is for a ship in storage, named by ship_id.`
- With `ship_id`, a loadout that is not known is listed in `not_known` as `loadout`, whether or not an entry names a fitted module. A plan whose entries all name a kind of module is still worked out, as today.
- The description gains one sentence of 98 bytes, after the sentence that starts `It reads the ship's loadout`:

  > With ship_id it plans for that ship; the ship's name and ident then leave the PC with the answer.

  **Invariant:** This plan lengthens the description of `engineering_plan` by at most 100 bytes, and it stays under 4,000. A test holds it: the sentence has no more than 100 bytes and is the only sentence of the description that names `ship_id`.

**6.5 The two refusals,** each a `toolkit.UserError`, worded once for both tools. `%d` is the id the caller gave, and the days are `lookBackDays`.

- Not one of the player's ships:

  > No ship of the player has the id %d: it is not the ship the player flies, and none of the stored ships the server holds has that id. A ship that was sold is no longer the player's, and is not reported even where the journals still hold its loadout. Call stored_ships for the ids: flying.id is the ship flown's, and each row of ships has its own. Then call again with one of them in ship_id, or without ship_id for the ship the player flies.

- Cannot be told:

  > The server cannot tell whether a ship of the id %d is the player's: the journal files it reads, those of the last %d days, do not hold both the ship the player flies and the game's list of stored ships. The game writes that list when the player opens the shipyard at any station, and the ship flown at each login aboard a ship. Call again without ship_id for the ship the player flies.

`engineering_plan` checks its plan for an entry and its labels before it asks, as today, and refuses the id before it resolves an entry.

**6.6 The texts of a plan's entry,** which `engineering_plan` and `material_trade` share, name the ship the plan is for, not the ship flown:

| Today | Comes |
|---|---|
| `A module fitted to the ship the player flies, by its slot` (the text of the argument `fitted_module`) | `A module fitted to the ship the plan is for, by its slot` |
| `Give fitted_module for a module fitted to the ship the player flies,` (twice, in `entryErrorText`) | `Give fitted_module for a module fitted to the ship the plan is for,` |
| `no module fitted to the ship the player flies is %q. Call ship_loadout to see every module fitted,` | `no module fitted to the ship the plan is for is %q. Call ship_loadout, with the plan's ship_id if it has one, to see every module fitted,` |
| `Call ship_loadout to see every module fitted, and name one as its row does.` and `otherwise call ship_loadout to see every module fitted.` (the two texts of a word that names nothing) | `Call ship_loadout, with the plan's ship_id if it has one, to see every module fitted, and name one as its row does.` and `otherwise call ship_loadout, with the plan's ship_id if it has one, to see every module fitted.` |

Needed by the model, which acts on these texts: a sentence that says "the ship the player flies" of an answer that can be another ship's is a wrong description.

### 7. The rebuy cost of a stored ship

**What this takes back.** The decision of 2026-12-07 was that the rebuy cost is not built and that a description says a ship's rebuy cost is not shown (`docs/decisions.md`, "The blind test's findings"); the description is that of `stored_ships`. The earlier change of "Builds on" took it back for the ship flown, in `ship_loadout`, and left `stored_ships` with no property named for a rebuy. For a stored ship this plan takes it back too. What stands: `flying` gives no value and no rebuy cost, and nothing works a rebuy cost out.

1. `commander.StoredShip` gains the rebuy cost and its time: those the loadout held under the ship's id carries. Both are not given when no loadout is held under the id, or when its line gave no rebuy cost. A rebuy cost of 0 is given as 0.
2. A row of `ships` gains two properties:
   - `rebuy_cost_cr`: `The ship's rebuy cost in credits, as the game wrote it with the last loadout of the ship that the journal files read hold. Absent when they hold no loadout of the ship, or one that gives no rebuy cost; not_known then says so once for the page. A 0 is the game's own figure, passed on as written; rebuy_cost_note then says what is known of it.`
   - `rebuy_as_of`: `When the game wrote that loadout, in UTC, RFC 3339. It writes a ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it. Absent with rebuy_cost_cr.`
3. When a row of the page shown has no rebuy cost, `not_known` holds one entry, whatever the number of such rows: the part `ships[].rebuy_cost_cr`; why, `A ship listed without it has no loadout in the journal files read, those of the last %d days, or one that gives no rebuy cost: the game writes a ship's rebuy cost only with the ship's loadout.`; how to get it, `The game writes a ship's loadout, with its rebuy cost, when the player boards the ship.` When every row shown has one, or no row is shown, there is no such entry.
4. `rebuy_cost_note`, a property of the answer, present exactly when a row of the page shown has a `rebuy_cost_cr` of 0:

   > The game wrote a rebuy cost of 0 with the last loadout of a ship listed. It has been seen to write 0 with the first loadout of a ship and a cost above 0 with the next, so a 0 is not known to be what a rebuy would cost. The game writes a ship's loadout, with its rebuy cost, when the player boards the ship.

   Its schema text: `Present only when a ship listed has a rebuy_cost_cr of 0: what is known of a 0 the game writes, and what makes it write the ship's next loadout.` Where the merged `ship_loadout` already says of a 0 what the second sentence says, that sentence has one source for both tools.
5. `flying` does not change: it says which ship is flown and gives no value and no rebuy cost.
6. The text of a row's `id` becomes `The game's id of the ship among the player's ships. ship_loadout and engineering_plan take it in ship_id.`
7. In the description, the sentence that starts `A ship's rebuy cost is not shown`, whatever the merged code has after those words, becomes:

   > rebuy_cost_cr is a stored ship's rebuy cost as the game wrote it with that ship's last loadout, and rebuy_as_of says when; a ship with no loadout in the journal files read has neither, and not_known says so once. The rebuy cost of the ship the player flies is in ship_loadout. A ship's id is what ship_loadout and engineering_plan take in ship_id to answer for that ship.

Needed by the model, to answer what a stored ship costs to lose without a second call, and to learn where an id goes; and by the journal check of contract 10.

### 8. `material_trade`

**Invariant:** `material_trade` takes no ship. With a plan it asks `Tracker.EngineeringInputs`, and a `fitted_module` of its plan is a module of the ship the player flies. <!-- PROTECTED -->

- The text of the argument `plan`: `An engineering plan for the ship the player flies, its entries as engineering_plan takes them: a fitted_module of it is a module of that ship, and this tool takes no ship_id. No option then spends a material below what the plan needs. Left out, every material held may be spent.`
- The description gains, after the sentence that starts `An engineering plan passed in plan`: `That plan is for the ship the player flies: this tool takes no ship_id. `

### 9. The scenarios, and the live call

**The folder `hangar`,** built by hand by a builder in `internal/scenarios/journals_test.go`, as every stored folder is. Every name is made up or a well-known public one, and no ship has the id 0. It holds:

- An older file. The commander logs in aboard a ship, docked at a station. The ship's loadout line gives it a name and an ident, a frame shift drive engineered with `FSD_LongRange` at grade 3, a stock power plant whose code the stock power plant table holds, and a rebuy cost above 0. A roll then takes the drive to grade 4, with one of the four rolls that grade takes at rank 5 done. The game writes the list of stored ships: a second ship at this station, and a third at another station, in another system, with a transfer price. The commander swaps into the second ship, which stores the first, and the game writes the second ship's loadout. The game is closed.
- The newest file. The commander logs in aboard the second ship, with the list of materials and the progress with the engineers, one engineer who offers the frame shift drive to grade 5 unlocked at rank 5. The second ship's loadout line gives it a frame shift drive with no engineering and its own name, ident and rebuy cost above 0.
- `ModulesInfo.json`, written aboard the second ship after its newest loadout line, listing its power plant.

So the first ship is in storage with a loadout only the older file holds, patched by a roll no loadout line states; the third is in storage with no loadout line; and the power file is the ship flown's.

**The scenarios,** each with its question in `docs/acceptance-questions.md` under its tool:

| Id | Tool and arguments | What its `Check` asserts |
|---|---|---|
| `SL7` | `ship_loadout`, `ship_id` of the first ship | `ship` is the first ship, by type, name and id; `ship_in_storage` is true; the drive's row is at grade 4 with the roll's progress; `modules_changed_at` and `loadout_as_of` are given; `power` has the table's capacity and no draw; `not_known` names `power.draw_mw`; `rebuy_cost_cr` is the first ship's. |
| `EP4` | `engineering_plan`, `ship_id` of the first ship, one entry: `Increased Range` to grade 5 on `fitted_module` `frame shift drive` | The entry starts at grade 4 from the loadout; its grades take three rolls and five; `rolls_total` is 8; `ship` is the first ship; `ship_in_storage` is true; `loadout_as_of` is given. On the ship flown the same entry would start from nothing. |
| `SS2` | `stored_ships`, no argument | Two rows; the first ship's has its `rebuy_cost_cr` and a `rebuy_as_of`; the third ship's has neither; `not_known` names `ships[].rebuy_cost_cr`; there is no `rebuy_cost_note`; `flying` is the second ship and has no rebuy cost. |

No `Check` asserts a time: the child-process test asks on a folder moved in time.

**The live call.** A scenario may say that, on a real journal folder, its call takes its ship from that folder. The live test then first calls `stored_ships` with no argument, of the same program, and makes the scenario's call with `ship_id` set to the `id` of the first row of `ships`; or, with no row, to `flying.id`; or, with neither, with no `ship_id` at all. `SL7` and `EP4` say so. The rule lives in `scenarios`, as a function from the first call's answer to the arguments of the live call, so that it is tested without the game's files; `TestLiveState` makes the two calls.

**Invariant:** The live test never asks the real folder about the hand-built folder's id, and prints nothing of the first call's answer or of the id it passes on: a scenario's line holds its id, its tool, a duration and pass or fail, and a failure the names of checks and fields, as today. <!-- PROTECTED -->

- An id is passed on as the whole number the answer gave, without loss, and an id of 0 is passed on as 0.
- An error result of the first call is judged as one of the scenario's call is: a folder problem stops the test with the words of `folderNotFound`; any other fails the scenario with a word of the test's own.
- `TestLiveStateNeverRunsASearch` also holds the first call to a tool that is no search's.

**The live rules,** in `scenarios`' own vocabulary, each finding a check and a field:

- `SL7`: the game state, the age, `ship` known or listed, a ship's name and ident not blank, `modules` known or `loadout` listed, `power` sound as `SL3` judges it, and the rule of a ship in storage: `ship_in_storage`, when present, is `true`; then `power`, when present, has none of `draw_mw`, `draw_retracted_mw`, `draw_as_of` and `draw_is_stale`, no row of `modules` has a `power_mw`, and `not_known` lists `power.draw_mw`.
- `EP4`: what `EP1` judges, and: `ship`, when present, is an object with a type; `ship_in_storage`, when present, is `true`.
- `SS2`, and `SS1`: what `SS1` judges today, and the rebuy rules: a row's `rebuy_cost_cr`, when present, is a whole number not below 0 and comes with a `rebuy_as_of`; `not_known` lists `ships[].rebuy_cost_cr` when a row lacks it, and only then; `rebuy_cost_note` is a text that is not blank when a row's `rebuy_cost_cr` is 0, and only then.

Each passes on an answer of a player with no stored ship, where the call is of the ship flown by its id, and of a player with several.

### 10. The journal check

`TestLiveShipLoadouts`, behind `-journal`, modelled on `TestLiveStations`:

1. One `Tracker` over the folder is asked for the stored ships. For each stored ship it answers, a `Tracker` of its own, with a reader of its own, is asked `LoadoutOfShip` with that ship's id as its first question. When the ship flown is known with its id, one more `Tracker` is asked `LoadoutOfShip` with it, and another `Loadout`.
2. Every journal file the walk's cap admits is replayed through one `commander.State`, as `takeStations` does.
3. It passes when, for every stored ship: the view is of a ship in storage; its ship equals the stored ship of the full read, by id, type code, name and ident; its loadout equals `State.LoadoutOf` of the full read, whole, or is not known where the full read holds none; its draw is `NotTheShipFlown`; and the rebuy cost and time of the stored row equal those of the full read's row. And when the view of the ship flown by its id has the same ship, the same loadout but for each module's `PowerMW`, and the same capacity as the view of `Loadout`. The draw is not compared: `TestLivePower` owns it.
4. A taking is judged only when it is one reading: every view and the `State` read the same newest journal line. Otherwise it is taken again, at most three times; after that the check passes and its line says no stable taking was read.
5. It passes with no list of stored ships held, with no stored ship, and with no sale in the folder.
6. Its line, of numbers only:

   `live ship loadouts: stable=%d tries=%d ship_list=%d stored=%d asked=%d equal=%d held=%d not_held=%d with_rebuy=%d flown_asked=%d flown_equal=%d walked=%d`

   `stored` is the stored ships answered; `asked`, the questions by a stored ship's id; `equal`, how many of those passed rule 3; `held` and `not_held`, the stored ships with and without a loadout; `with_rebuy`, those whose row gives a rebuy cost; `flown_asked` and `flown_equal`, 0 or 1; `walked`, the journal files the first `Tracker` asked by an id read.
7. A failure names a position in the list and a field in the check's own words, never an id, a type or a name.
8. `TestLiveShipLoadoutsLogic` shows that it can fail, on views built by hand and on a folder `journaltest` builds, and waits on no clock: the check is given the `journal.Options` its readers are made with, and the test passes Options whose `Wait` returns at once.

**Invariant:** The check prints counts and the names of lists, positions and fields only. <!-- PROTECTED -->

### 11. Docs

- `CLAUDE.md`. The paragraph of `commander`: the rule of contract 1, the two questions and their needs, a stored ship's loadout and power with `NotTheShipFlown`, and the rebuy cost of `StoredShip`. The paragraph of `statetools`: `ship_id` on the two tools, the one mapping, the two refusals, the three properties of `engineering_plan`, that the helper for a ship's name and ident also serves `engineering_plan`, that the texts of a plan's entry name the ship the plan is for, that `material_trade` takes no ship, and `stored_ships`' rebuy cost, its entry of `not_known` and its note, in place of what the paragraph says today of a rebuy cost not shown; the list of tests that hold an answer to its sentence follows. The paragraph of `scenarios`: the live call of contract 9. The paragraph of `livecheck`: `TestLiveShipLoadouts`. "Commands": `ShipLoadouts` added at the end of the list of the journal command's checks, as that list stands, with a sentence on the new check in the paragraph before it.
- `internal/livecheck/doc.go`: the same command, and a paragraph on the new check.
- `docs/features.md`: the sections of `ship_loadout`, `engineering_plan`, `material_trade` and `stored_ships`, and the rows of its table of features that name them. What the section of `stored_ships` says of a stored ship's loadout and rebuy cost not being shown goes; it names `rebuy_as_of`.
- `README.md`: the lines of `ship_loadout`, `engineering_plan` and `stored_ships`, each with `ship_id` or the rebuy cost.
- `docs/acceptance-questions.md`: the three questions.

## Traps

- No test, rule or Validation step is weakened to get a pass, and a failure caused by something outside the repository is reported, not worked around.
- **A `guard:` line with `hits` above 0 stops the work for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **No personal data enters the repository:** no commander name, account id, ship name, ship ident, ship id, ship type flown or stored, module fitted, visited system, amount or real journal line, in code, fixtures, docs, commit messages or pull request text. Fixtures are built by hand. <!-- PROTECTED -->
- **A wrong tool description is a defect, not a nit.** Every sentence a model reads must be true of what was built, for the ship flown and for a ship in storage alike.
- **The journal checks read a folder the owner is still playing in.** If one fails on something this plan does not cover, report what it printed. Do not widen a rule to pass it.
- **`ask` puts every side-file warning into the view's `Meta`.** A view of a ship in storage must carry none of `ModulesInfo.json` and no stale draw (contract 3.5), though the question read the file. The existing test `TestEngineeringInputsCarryNoSideFileWarning` is the model of the check.
- **`withPower` gives a module its figure when the file lists its slot with its code.** A stored ship can have the same module in the same slot as the ship flown. No module of a ship in storage takes a figure.
- **`CurrentLoadout` gives `NotWrittenYet` after a swap and during a login.** Neither is true of a stored ship (contract 3.3).
- **`shipOutAs` words every name or ident not given as "The game has not written it yet."** That is true of the ship flown just after a swap, and not of a ship in storage (contract 5.1).
- **An engineering roll names no ship,** and `patch` applies it to the ship flown then. After the swap, a roll must not reach the stored ship's loadout: `TestLoadoutOfShip/a_roll_after_the_swap` holds it.
- **`journaltest`'s builders read a ship id of 0 as "the default id".** A test of the id 0 applies events to a `State` or asks the fake `Tracker`; no stored folder has a ship of id 0, and no builder changes for it.
- **The plan's entry has one schema for two tools.** `planEntryInput` is one type, so the text of `fitted_module` is the same in `engineering_plan` and in `material_trade`, and must be true in both: hence "the ship the plan is for", and each tool says which ship that is.
- **A struct tag is a fixed string** and cannot follow `lookBackDays`: no schema text names the 180 days. The description, the refusal and the `not_known` entry do.
- **`descriptionRules` counts bytes.** Count with `len`, not by eye, and write no character outside ASCII into a description.
- **The default `Loadout` line of `journaltest` holds a rebuy cost of 0.** So a stored ship whose loadout comes from that builder has a `rebuy_cost_cr` of 0, and the answer its note: `SS1`'s stored ship with a loadout line is such a ship. The ships of `hangar` are given a rebuy cost above 0.
- **`TestProcess` asks the scenarios of a tool that share the first one's folder.** `SL7`, `EP4` and `SS2` are on another folder: they get a subtest of their own, `another_ship_answers`, with a subtest for each id, on one child process started on `hangar`. Where the merged `TestProcess` asks a tool's scenarios through `askEachOnItsFolder`, which fails when its ids are not every scenario of the tool, the new id of that tool joins its list.
- **Golden files.** `go test ./internal/app -args -update` writes eight files for this plan and no other: the four schemas and four scenarios "What changes" names. `SS1.json` changes because its stored ship with no loadout line now has an entry in `not_known`, and its other stored ship a rebuy cost. If another golden answer changes, the second invariant of contract 5 is broken: find out why before updating. `go test ./internal/scenarios -run '^TestStoredJournalsMatchTheirBuilders$' -args -update` writes the folder `hangar` and changes no other.
- **Tests that fail on purpose,** found by reading, until their expectations follow this plan. Look for others before the first full test run.
  - `statetools`: the test package stops compiling until `fakeTracker` has the two methods. `TestSchemaComesFromDomain/ship_loadout` and `/engineering_plan` count the arguments, 2 and 1: each gains `ship_id`. `TestEveryTimePropertySaysWhatWritesIt` fails until `timePropertyWords` holds `loadout_as_of` of `engineering_plan` and `ships[].rebuy_as_of` of `stored_ships`. `TestTextsOfTheBlindTest/stored_ships_flying` looks for `a ship's rebuy cost is not shown`: it now looks for `the rebuy cost of the ship the player flies is in ship_loadout` and keeps `flying says which ship it is and gives no value for it`. `TestFlyingHoldsNoValue` requires that no property of the answer is named for a rebuy: it now requires that of `flying` alone, and that a row has `rebuy_cost_cr` and `rebuy_as_of`. The test in `engineeringplan_internal_test.go` that looks for `no module fitted to the ship the player flies is` follows contract 6.6. `TestOnlyListedFieldsReachTheModel` and the largest answers of `ship_loadout`, `engineering_plan` and `stored_ships` gain the new properties.
  - `app`: `TestToolSchemasMatchGolden` for the four tools; `TestScenarios/SS1`; `TestEveryQuestionHasAScenario`, until the three questions are in `docs/acceptance-questions.md`.
  - `scenarios`: `TestOnlyStateScenariosHaveALiveCheck` and `TestEveryScenarioHasItsData`, until each new scenario has its folder and its live check.
  - `cmd/elite-mcp`: `TestLiveStatePrintsNoValue/failed_checks`, until `markedAnswer` passes the new live checks and its broken answers fail them.
- **Tests that must pass unchanged:** `TestStoredStationWalk`, every subtest, `other_questions_walk_no_further` with its list of questions as it is; `TestPowerWalk/other_questions_walk_no_further`; `TestEngineeringInputsComeFromOneSnapshot`; `TestLoadoutBelongsToOneShip`; `TestPowerDraw`, `TestPowerOfAnotherShip` and `TestPowerOfAnotherVessel`; `TestStateAndTrackerAgree`; `TestSchemaComesFromDomain/material_trade`, which holds that tool's arguments to `count`, `material` and `plan`; a test of the merged code that holds the text of the paging arguments of `stored_ships`, whose `limit` and `page` this plan leaves as they are; `TestShipLoadoutFiguresComeWithAModulesFilter`; `TestShipLoadoutDescriptionSaysWhatItsFiguresAre`; `TestInstructionsNameEveryTool` and `TestInstructionsRules`; `TestScenarios` for every scenario of `ship_loadout` and `engineering_plan` that names no ship, and `/TR1`; `TestLiveStationsLogic`; the five replays.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- A ship named by its name, ident or type. An id needs no rule for a tie.
- A ship in `material_trade`. Its plan stays the ship flown's.
- A power draw for a stored ship, also when the power file was last written aboard it. The file is used for the ship flown alone.
- A rebuy cost in `flying`, or for a ship with no loadout line inside the look-back. Nothing works a rebuy cost out; the ship flown's is `ship_loadout`'s.
- A loadout of a ship that was sold, and a list of ships sold. A sold ship is not the player's.
- A new need of the walk. The two questions read the look-back that `stored_ships` reads.
- A check that a loadout line's ship type is the stored ship's. Ships are matched by id, as the loadout replay matches them.
- Any word of the server instructions.
- `stored_modules`, `ship_cargo`, `commander_status` and every search tool.
- The record of the run: `docs/status.md`, `docs/decisions.md`, `docs/feature-requests.md` and `docs/plans/` are written by the session after the run, not by this work.

## Acceptance criteria

| # | Criterion | Shown by |
|---|---|---|
| 1 | An id is the ship flown's, a stored ship's, not the player's, or cannot be told, by the rule of contract 1; a sold ship is not the player's though its loadout is held; 0 is an id. | `TestWhoseShip/the_ship_flown`, `/a_stored_ship`, `/a_stored_ship_in_transit`, `/an_id_of_zero`, `/not_the_players`, `/a_sold_ship`, `/sold_in_a_swap`, `/no_list_of_stored_ships`, `/ship_flown_not_known`, `/another_commanders_ship` (`commander`, new) |
| 2 | `LoadoutOfShip` gives a stored ship's last loadout, patched by the lines written while it was flown and by none after; the ship flown's by its id is what `Loadout` gives. A view by id carries the warning of a newer game once, as every view does; `TestGameNewerThanChecked/every_view` cannot hold that, since it finds only the questions that take a context alone. | `TestLoadoutOfShip/a_stored_ship`, `/a_roll_after_the_swap`, `/loadout_line_in_an_older_file`, `/the_ship_flown_by_its_id`, `/not_the_players_gives_no_loadout`, `/view_is_a_copy`, `/a_newer_game_is_warned_of_once` (`commander`, new); `TestNoViewHoldsTheAccountID` |
| 3 | A stored ship with no loadout line held is not known for the reason the walk ended, never "not written yet". | `TestLoadoutOfShip/no_loadout_line_held`, `/beyond_the_look_back`, `/during_a_login` |
| 4 | A stored ship has its capacity and no draw, no module's figure and no warning of the power file, whatever state the file is in. | `TestLoadoutOfShip/power_of_a_stored_ship`, with a case for a file present, stale, not ready, unusable and another commander's; `TestValuesHaveNames` |
| 5 | The answer by id is the same whatever was asked before, and asking it changes no other answer. | `TestLoadoutOfShip/same_answer_whatever_was_asked_before`, `/the_ship_flown_is_unchanged_after_it`; `TestEngineeringInputsOfShip/same_answer_whatever_was_asked_before`; `TestStoredStationWalk/other_questions_walk_no_further` and `TestPowerWalk/other_questions_walk_no_further`, unchanged; Validation step 7 |
| 6 | `EngineeringInputsOfShip` gives that ship's loadout with the player's materials and engineers, from one snapshot, with no side-file warning. | `TestEngineeringInputsOfShip/a_stored_ship`, `/the_ship_flown_by_its_id`, `/one_snapshot`, `/not_the_players`, `/no_side_file_warning`, `/a_newer_game_is_warned_of_once` (`commander`, new) |
| 7 | A stored ship's row has the rebuy cost of its last loadout line held, with its time, and none without one. | `TestStoredShipRebuy/from_the_last_loadout_line`, `/a_later_loadout_line_replaces_it`, `/a_module_line_does_not_change_it`, `/none_without_a_loadout_line`, `/loadout_line_in_an_older_file`, `/a_rebuy_of_zero` (`commander`, new) |
| 8 | `ship_loadout` asks by id only when `ship_id` is given; 0 is given; left out and `null` are not. | `TestShipLoadoutOfAShip/asks_by_id`, `/zero_is_an_id`, `/left_out_asks_as_before`, `/null_is_left_out` (`statetools`, new); `TestSchemaComesFromDomain/ship_loadout` |
| 9 | One mapping: a stored ship's answer differs from the ship flown's of the same loadout only as contract 5.1 says. | `TestOneMappingForEveryShip`; `TestShipLoadoutOfAShip/a_stored_ship`, `/the_ship_flown_by_its_id`, `/loadout_not_known`, `/with_modules_named`, `/a_name_no_journal_gives`; `TestPowerOfAShipInStorageIsNotKnown` (`statetools`, new) |
| 10 | The two refusals, word for word, in both tools. | `TestShipLoadoutOfAShip/not_the_players_is_refused`, `/cannot_be_told_is_refused`; `TestEngineeringPlanOfAShip/not_the_players_is_refused`, `/cannot_be_told_is_refused` |
| 11 | `engineering_plan` with `ship_id` plans against that ship's loadout through the one resolver, and gives `ship`, `loadout_as_of` and `ship_in_storage`; without it, it asks and answers as today. | `TestEngineeringPlanOfAShip/asks_by_id`, `/zero_is_an_id`, `/left_out_asks_as_before`, `/fitted_module_is_of_that_ship`, `/gives_ship_and_loadout_as_of`, `/the_ship_flown_by_its_id`, `/loadout_not_known_with_a_fitted_module`, `/loadout_not_known_with_kinds_only` (`statetools`, new); `TestSchemaComesFromDomain/engineering_plan` |
| 12 | `material_trade` takes no ship and plans for the ship flown. | `TestMaterialTradePlanIsTheShipFlowns` (`statetools`, new); `TestSchemaComesFromDomain/material_trade`, unchanged |
| 13 | The words of contracts 6, 7 and 8, each held by a test; the limits hold. | `TestTextsOfAnotherShip/ship_loadout_description`, `/ship_loadout_ship_id`, `/ship_loadout_ship`, `/ship_in_storage`, `/engineering_plan_description`, `/engineering_plan_ship_id`, `/engineering_plan_properties`, `/fitted_module_names_the_plans_ship`, `/plan_errors_name_the_plans_ship`, `/material_trade` (`statetools`, new); `TestDescriptionRules/ship_loadout`, `/engineering_plan`, `/stored_ships`, `/material_trade`; `TestDescriptionNamesWhatLeavesThePC/engineering_plan` (new subtest); `TestShipTextsSayWhatANameAndAnIdentAre`; `TestEveryTimePropertySaysWhatWritesIt`; Validation step 7 |
| 14 | `stored_ships` shows a row's rebuy cost and time, says once why a row has none, gives its note at 0 and only then, and gives `flying` none. | `TestStoredShipsShowRebuy/a_row_with_a_loadout`, `/a_row_without`, `/not_known_once`, `/none_missing_lists_nothing`, `/a_rebuy_of_zero`, `/no_zero_no_note`, `/texts` (`statetools`, new); `TestFlyingHoldsNoValue`; `TestTextsOfTheBlindTest/stored_ships_flying` |
| 15 | Every largest answer still fits, with the new properties in it. | `TestLargestAnswerFitsBudget/ship_loadout`, `/ship_loadout_detailed`, `/engineering_plan`, `/stored_ships`, `/material_trade` |
| 16 | Through the real reader, on folders `journaltest` builds, on both protocol paths. | `TestAnotherShipThroughTheReader/a_stored_ship_from_an_older_file`, `/the_ship_flown_by_its_id`, `/asked_first_and_after_other_questions`, `/a_sold_ship_is_refused`, `/an_unknown_id_is_refused`, `/a_stored_ship_no_loadout_line_names`, `/engineering_plan_for_a_stored_ship`, `/material_trade_plans_for_the_ship_flown`, `/stored_ships_rebuy` (`app`, new) |
| 17 | The three scenarios pass in process and as a child process, and the golden files that change are the eight named. | `TestScenarios/SL7`, `/EP4`, `/SS2`, `/SS1`; `TestToolSchemasMatchGolden`; `TestChecks`; `TestStoredJournalsMatchTheirBuilders`; `TestProcess/newest/another_ship_answers/SL7`, `/EP4`, `/SS2` and the same under `TestProcess/older`; Validation steps 10 and 13 |
| 18 | The live call takes its ship from the folder, never the hand-built id, and prints nothing of it. | `TestLiveArgs/first_stored_row`, `/an_id_of_zero`, `/no_stored_ship_takes_the_ship_flown`, `/no_ship_known_leaves_it_out`, `/never_the_hand_built_id` (`scenarios`, new); `TestLiveChecks`; `TestLiveChecksNeverCarryAValue`; `TestLiveStatePrintsNoValue/failed_checks`, `/error_results`, `/first_call` (new subtest); `TestLiveStateNeverRunsASearch` (`cmd/elite-mcp`) |
| 19 | The journal check can fail, and prints numbers only. | `TestLiveShipLoadoutsLogic/agrees`, `/a_loadout_differs`, `/a_loadout_held_on_one_side_only`, `/a_ship_differs`, `/a_rebuy_differs`, `/a_draw_is_given`, `/the_ship_flown_differs`, `/nothing_stored_passes`, `/no_list_passes`, `/not_the_same_reading`, `/line_holds_counts_only`, `/folder_built_by_hand` (`livecheck`, new) |
| 20 | On the owner's real files, every stored ship's answer by its id equals the full read, and the built program answers by an id it gave. | Validation steps 14 and 15 |
| 21 | The server instructions are as the merged code has them. | `TestInstructionsNameEveryTool`, `TestInstructionsRules`, unchanged (`app`); Validation step 7 |
| 22 | The docs say what is built. | Validation step 20 |

## Suggested split

A hint for whoever cuts the work; the parts after the first need its names.

| Part | Files | True when done | Model |
|---|---|---|---|
| A | `internal/commander` and its tests | Criteria 1 to 7 | Opus: it decides the rule of whose ship an id is and what a stored ship's view holds, in a package where two existing rules (`CurrentLoadout`, `withPower`) would give a stored ship a wrong answer. |
| B | `internal/statetools` and its tests | Criteria 8 to 15 | Opus: it words what a model reads, under two description limits. |
| C | `internal/scenarios`, `internal/app` tests and golden files, `cmd/elite-mcp` tests, `docs/acceptance-questions.md` | Criteria 16 to 18 | Opus: the live call changes the harness that keeps the journal's values out of a test's output. |
| D | `internal/livecheck` | Criterion 19 | Sonnet: it follows `stations_test.go` and `stations_logic_test.go` step for step, taking, judge, count line and Logic test; the plan fixes what is compared and the line. |
| E | `CLAUDE.md`, `README.md`, `docs/features.md`, `internal/livecheck/doc.go` | Criterion 22 | Opus: `CLAUDE.md`'s package text is read as exact by every later agent. |

## Manual checks after the run

- Read the three new questions in `docs/acceptance-questions.md` (`SL7`, `EP4`, `SS2`). They were drafted with this plan and no one has approved their words.
- With the game's files of this PC and a copy of the server built from the merged branch, in the Claude desktop app: ask where the ships are stored, then what is fitted to one of the stored ships, then what an engineering plan for a module of it takes. Compare the stored ship's modules and its rebuy cost with the game's own screens the next time the ship is boarded.
- The rule for a ship that was sold has run on hand-built folders alone: this PC's journals hold no sale. After the next sale of a ship in the game, ask `ship_loadout` with the sold ship's id and read the refusal.

The pull request's description must carry all of this section.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network. This work changes nothing a search runs through, so the live tests against Spansh are not among the steps.
- Steps 14, 15, 16 and 17 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state, and no step commits or changes a tracked file.
- Run every step from the root of the work's checkout, in the foreground, with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real files prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any value from a journal or a side file into a result, a comment or a commit: no ship's id, type or name.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this work's, and no step looks for it. Leave it alone.
- Step 18 fails if any `elite-mcp.exe` or `elite-mcp.test.exe` is running on this PC, whoever started it.
- Where a step compares with `origin/feat/searches`, it uses the branch as the checkout already has it. It was fetched when this cycle's worktree was made, so it holds every earlier change of the same run, and each line a comparison prints is of this cycle's change.

## Validation

1. Run `go build ./...`. It exits 0. No network. Foreground, timeout 600000 ms.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read, and no network is used. Foreground, timeout 600000 ms.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0. Foreground, timeout 600000 ms.
6. No network: `origin/feat/searches` is the branch as the checkout already has it. Run `git diff --exit-code origin/feat/searches -- internal/search internal/spansh internal/match internal/upstream internal/toolkit internal/config internal/gamedata internal/buildinfo internal/archtest/rules_test.go internal/app/testdata/tool_list.json`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata/journals`. At least one line starts with `A` and names a path under `journals/hangar/`, and no line that names a path under `journals/hangar/` starts with another letter.
7. Run `grep -c "A ship's rebuy cost is not shown" internal/statetools/storedships.go`, `grep -c "Every module is listed by default" internal/statetools/loadout.go` and `grep -c "The ship the player flies. It stays the ship" internal/statetools/loadout.go`. Each prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -rn "module fitted to the ship the player flies" internal/statetools --include=*.go`. It prints nothing (`grep` exits 1 when it prints nothing, which is expected). Then run `grep -c "or to the stored ship of ship_id" internal/statetools/loadout.go`, `grep -c "A stored ship gets no draw" internal/statetools/loadout.go`, `grep -c "this tool takes no ship_id" internal/statetools/materialtrade.go` and `grep -c "The rebuy cost of the ship the player flies is in ship_loadout" internal/statetools/storedships.go`. Each prints `1` or more. Then run `grep -cE "^\s*loadoutNeeds += +\[\]Need\{needLogin, needShip, needLoadout\}$" internal/commander/needs.go`, `grep -cE "^\s*storedShipsNeeds += +\[\]Need\{needLogin, needStoredShipList, needShip, needWholeLookBack\}$" internal/commander/needs.go` and `grep -cE "^\s*engineeringInputsNeeds += +joinNeeds\(loadoutNeeds, materialsNeeds, engineersNeeds\)$" internal/commander/needs.go`. Each prints `1`: the needs of the three questions that exist are as they were. Then run `grep -c "ship_loadout, what is fitted to that ship: " internal/app/app.go`, `grep -c "engineering_plan, what an engineering plan for the ship takes: " internal/app/app.go`, `grep -c "stored_ships, the player's ships in storage and where each is; " internal/app/app.go` and `grep -c "material_trade, the cheapest material trader trade for more of one material" internal/app/app.go`. Each prints `1`. Then run `grep -c "ship_id" internal/app/app.go`. It prints `0`. Then run `grep '^  "description": "' internal/app/testdata/schemas/ship_loadout.json | tr -d '\r\n' | wc -c`. It prints a number of at most `4024`: the line has 25 bytes more than the description, which stays at or under 3,999. Record the number; at `eb595ea` it is 4007, and the planned edits make it 4005. Then run `grep '^  "description": "' internal/app/testdata/schemas/engineering_plan.json | tr -d '\r\n' | wc -c`. It prints a number above `3816` and at most `4016`: the line had 3,816 bytes at `eb595ea`, an earlier change may have added up to 100, and this plan adds at most 100.
8. Run `go test ./internal/commander -count=1 -v -run '^(TestWhoseShip|TestLoadoutOfShip|TestEngineeringInputsOfShip|TestStoredShipRebuy|TestStoredStationWalk|TestEngineeringInputsComeFromOneSnapshot|TestEngineeringInputsCarryNoSideFileWarning|TestLoadoutBelongsToOneShip|TestPowerDraw|TestPowerOfAnotherShip|TestPowerOfAnotherVessel|TestPowerWalk|TestStoredShipList|TestStoredShipLines|TestValuesHaveNames|TestStateAndTrackerAgree|TestNoViewHoldsTheAccountID)$'`. The output has a `--- PASS:` line for each of the seventeen tests, for every subtest named in criteria 1 to 7, and for `TestStoredStationWalk/other_questions_walk_no_further`, `TestStoredStationWalk/same_answer_whatever_was_asked_before/ships` and `TestPowerWalk/other_questions_walk_no_further`. There is no `--- FAIL` line. Foreground, timeout 600000 ms.
9. Run `go test ./internal/statetools -count=1 -v -run '^(TestShipLoadoutOfAShip|TestOneMappingForEveryShip|TestPowerOfAShipInStorageIsNotKnown|TestPowerFileOfAnotherShipIsNotKnown|TestEngineeringPlanOfAShip|TestMaterialTradePlanIsTheShipFlowns|TestTextsOfAnotherShip|TestStoredShipsShowRebuy|TestFlyingHoldsNoValue|TestTextsOfTheBlindTest|TestShipLoadoutFiguresComeWithAModulesFilter|TestShipLoadoutDescriptionSaysWhatItsFiguresAre|TestShipTextsSayWhatANameAndAnIdentAre|TestDescriptionRules|TestDescriptionNamesWhatLeavesThePC|TestLargestAnswerFitsBudget|TestOnlyListedFieldsReachTheModel|TestSchemaComesFromDomain|TestEveryTimePropertySaysWhatWritesIt)$'`. The output has a `--- PASS:` line for each of the nineteen tests, for every subtest named in criteria 8 to 14, for `TestDescriptionRules/ship_loadout`, `/engineering_plan`, `/stored_ships` and `/material_trade`, for `TestDescriptionNamesWhatLeavesThePC/engineering_plan`, for `TestSchemaComesFromDomain/ship_loadout`, `/engineering_plan` and `/material_trade`, and for `TestLargestAnswerFitsBudget/ship_loadout`, `/ship_loadout_detailed`, `/engineering_plan`, `/stored_ships` and `/material_trade`. There is no `--- FAIL` line. Record in the results the lines that start `largest answer:` of those five. Foreground, timeout 600000 ms.
10. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestInstructionsRules|TestInstructionsNameEveryTool|TestAnotherShipThroughTheReader|TestStoredThingsNameTheirStations|TestLogHoldsCountsAndNoJournalValue|TestChecks|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestLiveArgs|TestAllIsComplete|TestOnlyStateScenariosHaveALiveCheck|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the eighteen tests, for every subtest named in criterion 16 and for those of `TestLiveArgs` in criterion 18, and for `TestScenarios/SL7`, `/EP4`, `/SS2`, `/SS1`, `/SL1`, `/SL2`, `/SL3`, `/SL4`, `/EP1`, `/EP2` and `/TR1`. There is no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly eight lines: one starting with `A` for each of `scenarios/SL7.json`, `scenarios/EP4.json` and `scenarios/SS2.json`, and one starting with `M` for each of `scenarios/SS1.json`, `schemas/ship_loadout.json`, `schemas/engineering_plan.json`, `schemas/stored_ships.json` and `schemas/material_trade.json`. No line starts with `D`. Foreground, timeout 600000 ms.
11. Run `go test ./internal/livecheck -count=1 -v -run '^(TestLiveShipLoadoutsLogic|TestLiveStationsLogic|TestLiveStoredShipsLogic|TestReplayLoadoutLogic)$'`. The output has a `--- PASS:` line for each of the four tests and for every subtest named in criterion 19, and no `--- FAIL` line. The real journal folder is not read. Foreground, timeout 600000 ms.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -cover ./internal/commander ./internal/statetools`. Each of the two lines reports coverage of 95.0% of statements or more. Foreground, timeout 600000 ms.
13. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, among them `another_ship_answers/SL7`, `another_ship_answers/EP4` and `another_ship_answers/SS2` under each, six lines in all; for `TestLiveStatePrintsNoValue/failed_checks`, `/error_results`, `/first_call` and `/child_that_fails`; and for the two other tests named. There is no `--- FAIL` line. Foreground, timeout 600000 ms.
14. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for every state scenario it asks, among them `TestLiveState/SL7`, `/EP4`, `/SS2` and `/SS1`, each with a line that starts `live state:` and ends in `pass`; no `--- SKIP` line and no `--- FAIL` line. If the output has the words `journal folder not found`, this step could not run; it has not failed. Foreground, timeout 600000 ms.
15. Run `go test ./internal/livecheck -count=1 -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles|ShipLoadouts)$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for each of the fifteen tests, no `--- SKIP` line and no `--- FAIL` line. In the line that starts `live ship loadouts:`, `stable=1`; the number after `equal=` is the number after `asked=`, which is the number after `stored=`; the numbers after `held=` and `not_held=` add up to the number after `stored=`; and the number after `flown_equal=` is the number after `flown_asked=`. If that line has `stable=0`, the game was writing while the check read: run the command once more, and if it has `stable=0` again, this step could not run; it has not failed. Record that line in the results. Then run `go test ./internal/livecheck -count=1 -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules)$' -v -args -journal`. The output has a `--- PASS:` line for each of the five tests, no `--- SKIP` line and no `--- FAIL` line. If a test says the journal folder was not found, this step could not run; it has not failed. Foreground, timeout 600000 ms.
16. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, in the foreground with a timeout of 600000 ms. Each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line. The step names no check, so it also runs every journal check an earlier change of the same run added. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Traps". If the test says the journal folder was not found, this step could not run; it has not failed. Foreground, timeout 600000 ms.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
20. Run `grep -c "LoadoutOfShip" CLAUDE.md`, `grep -c "EngineeringInputsOfShip" CLAUDE.md`, `grep -c "NotTheShipFlown" CLAUDE.md`, `grep -c "TestLiveShipLoadouts" CLAUDE.md`, `grep -c "|ShipLoadouts)" CLAUDE.md` and `grep -c "ship_id" CLAUDE.md`. Each prints `1` or more. Then run `grep -c "and that no rebuy cost is shown" CLAUDE.md`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -c "TestLiveShipLoadouts" internal/livecheck/doc.go` and `grep -c "|ShipLoadouts)" internal/livecheck/doc.go`. Each prints `1` or more. Then run `grep -c "ship_id" README.md docs/features.md` and `grep -c "rebuy_as_of" docs/features.md`. Each of the three counts printed is 1 or more. Then run `grep -c "A stored ship's loadout is not shown" docs/features.md`. It prints `0`. Then run `grep -cE "^\| (SL7|EP4|SS2) \|" docs/acceptance-questions.md`. It prints `3`.
