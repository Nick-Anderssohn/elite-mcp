# Cycle 24: Tuning from the blind test: a kind's own name, `FSD` and a final `s` in the searches, and what the descriptions leave unsaid

**Promote:** yes — one fix to how a word is read as a module, two looser readings of a typed name in the searches, and wording. No tool is added or removed, and no answer gains or loses a property.

## Goal

The blind test of the tool descriptions was run on 2026-12-06 (`docs/blind-test.md`). Readers who had only the server's instructions and tool list wrote the calls for eighty questions. No call was wrong, but the readers' doubts found one fault in what is built and six gaps in the descriptions. This cycle fixes them.

1. **A kind's own name finds the whole kind.** `frame shift drive` found the plain drive only when a plain drive and a drive with supercruise overcharge were both stored, and the overcharge drive when it was stored alone. A word that is a kind's own name now finds every module of the kind, whatever else is there.
2. **The search reads `FSD`, and names the overcharge drive.** `find_ships_and_modules` refused `FSD` and offered the Guardian FSD Booster, and its description never gave the name Spansh has for the drive with supercruise overcharge. `FSD` is now read as the words Frame Shift Drive wherever it stands in a typed name, and the description gives the name.
3. **A final `s` in the searches.** `Void Opals` was refused, with `Void Opal` offered. A typed name may now differ from a name of one of Spansh's lists by a final `s`, as the names of the state tools may since cycle 23.
4. **What the descriptions leave unsaid.** Four gaps, each closed by a sentence: that a `modules` filter of `ship_loadout` leaves none of the ship's figures out; that `fitted_module` of an `engineering_plan` entry must find one module; that `controlling_power` of `find_systems` finds a Power's systems in any Powerplay state; and three things no tool shows, said where a reader looked for them.

The decisions are in `docs/decisions.md`, "The blind test's findings" (owner, 2026-12-07).

## Read first

- `CLAUDE.md`.
- `docs/decisions.md`: "The blind test's findings"; "Tuning from live use" and "Milestone 2: the plan's decisions" for the privacy rules.
- `docs/blind-test.md`: the findings, 1 to 7.
- `docs/plans/23-live-use-2.md`: contracts 3 and 4, which made the rules this cycle builds on. It is a record and is not edited.
- The code this cycle changes or builds on:
  - `internal/gamedata`: `groups.go` (`moduleGroups`, `groupAbbreviations`, `abbreviationKey`, `FindModuleGroups`, `FindModuleGroup`), `table.go` (`findLoose`, `findDroppingS`, `wordsOf`, `droppingS`, `fitsWordsDroppingS`), `modules.go` (`FindModule`), `modules_test.go` (`TestFindModuleGroups`, `TestFindModuleGroup`), `table_test.go` (`TestDroppingAnSKeepsNamesApart`, `TestOnlyThreeLookupsDropAnS`).
  - `internal/statetools`: `fitted.go` (`findModules`, `findFitted`, `oneKind`), `fitted_internal_test.go`, `storedmodules.go` and `storedmodules_test.go` (`storeroom`), `loadout.go`, `engineeringplan.go` and `planentries.go` (the schema text of `fitted_module`, the error for a word that finds several fitted modules), `storedships.go`, `status.go`, `kinds_test.go` (`TestAWordForSeveralKinds`, `TestTextsSayAWordCanNameSeveralKinds`), `status_test.go` (`TestDescriptionRules`, `TestLargestAnswerFitsBudget`).
  - `internal/match`: `match.go` (`Match`, `MatchDroppingS`). It does not change.
  - `internal/search`: `service.go` (`NewService`, `resolveNames`, `resolveDistinct`, `resolveOpenNames`, `resolveStationName`, `resolveSystem`), `vocab.go` (the open vocabularies), `errors.go` (`UnknownNameError`), and the tests of unknown names in `market_test.go`, `ships_modules_test.go`, `bodies_test.go`, `systems_test.go`, `volcanism_test.go` and `station_name_test.go`.
  - `internal/searchtools`: `ships_modules.go`, `markets.go`, `bodies.go`, `systems.go`, `stations.go`, and their tests of what a description says.
  - `internal/app`: `app.go` (where `search.NewService` is called), `e2e_test.go` (`TestScenarios`, `TestUnknownCommodityEndToEnd`), `kinds_e2e_test.go` (the pattern for a test through the real reader), `golden_test.go`.
  - `internal/spansh`: `live_test.go` (`TestLiveShipAndModuleLists`). No other file of the adapter changes.
  - `cmd/elite-mcp`: `live_test.go` (`TestLiveScenarios`, the pattern for a live test of the built program).

## Builds on

Everything merged through cycle 23 (`52a2c1c`, in `main` as `b7ed7c4`). Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

It uses these things earlier cycles made:

- `match.MatchDroppingS`, which finds the one candidate that equals a typed name once a final `s` is dropped from each word of both, and finds none, returning them all, when several fit;
- `gamedata.FindModuleGroups`, which reads a word as kinds of module in four steps (a kind's own name, that name with a final `s` dropped, a kind's abbreviation, the kinds whose names the word fits by its words), and the table `groupAbbreviations`, with its one row for `FSD`;
- `findModules`, the one reading of a word as a module that `ship_loadout`, `stored_modules` and `engineering_plan` share, and `oneKind`, for an argument that needs one kind;
- `resolveNames`, the one place in `search` that resolves a typed name against a list of the source's;
- the recorded Spansh answers of the scenarios `P2` and `M3`, and the replay server, which fails a test on a request body that differs from its golden file.

The server offers twenty tools and `docs/acceptance-questions.md` holds fifty questions. This cycle changes neither count.

## What was measured

Probes of the merged code and its bundled and recorded data on 2026-12-06 and 2026-12-07. No journal folder was read for them.

**A kind's own name**

- `findModules` reads a word first as a module's name and only then as a kind. With `int_hyperdrive_size5_class5` and `int_hyperdrive_overcharge_size5_class5` both among the modules, `frame shift drive`, `Frame Shift Drive` and `frame shift drives` find the plain drive alone, by name. With the overcharge drive alone, all three find it, by kind. `FSD` finds both in either case.
- The module table has 88 kinds, 177 rows and 144 names. **In 23 kinds one module is named as the kind and others of the kind are named differently:** Power Plant, Thrusters, Frame Shift Drive, Power Distributor, Shield Generator, Cargo Rack, Planetary Vehicle Hangar, Vessel Hangar, Pulse Laser, Burst Laser, Beam Laser, Cannon, Fragment Cannon, Multi-Cannon, Plasma Accelerator, Rail Gun, Missile Rack, Mine Launcher, Anti-Xeno Missile Rack, Anti-Xeno Multi-Cannon, Mining Laser, Xeno Scanner and Shutdown Field Neutraliser. So `shield generator` leaves out a bi-weave and a prismatic one when a plain one is there, and `pulse laser` the Disruptor.
- Every module whose name is a kind's own name is of that kind, and no name stands in two kinds.
- One module name that is no kind's own name fits a kind's name by its words: "Shard Cannon", of the kind Guardian Shard Cannon.

**The searches' names**

- `resolveNames` matches a typed name through `match.Match` alone. It resolves ten vocabularies: commodity, ship, module, material, ring hotspot mineral, body subtype, volcanism, atmosphere, faction state and Power. A station's name and a system's name are resolved elsewhere (`resolveStationName`, `resolveSystem`).
- In the recorded lists of Spansh's (411 commodities, 153 modules, 49 ships) no two names that `match.Match` tells apart are equal once a final `s` is dropped from each word. The module list holds two cabins under two spellings each, "MkII …" and "Mk II … Passenger Cabin", which `match.Match` reads as one name. The commodity and the ring hotspot mineral are both "Void Opal". "Low Temperature Diamonds" has its `s` in both lists.
- The recorded module list holds three models of frame shift drive, "Frame Shift Drive", "Frame Shift Drive (SCO)" and "Mk II Supercharge Optimised Frame Shift Drive (SCO)", and "Frame Shift Drive Interdictor", "Guardian FSD Booster" and "Rocket Propelled FSD Disruptor". On 2026-12-07 the real Spansh listed all three drives and had rows for each from Sol.
- `search` imports `match` alone. `app.go` imports `search` and not `gamedata`, which only test files of `app` import today; `app`'s row of the `archtest` table already allows it.
- The adapter writes `controlling_power` and `power_state` as two filters, each only when asked for. A search by `controlling_power` alone sends no Powerplay state. On 2026-12-07 such a search of the real Spansh gave systems in three Powerplay states on one page.

**Sizes, after cycle 23** (`52a2c1c`)

- Descriptions, of under 4,000 characters allowed: `ship_loadout` 3,652; `find_bodies` 3,634; `engineering_plan` 3,192; `stored_modules` 2,985; `find_systems` 2,951; `find_ships_and_modules` 2,679; `find_commodity_markets` 2,168; `commander_status` 2,025; `stored_ships` 1,973; `find_stations` 1,753.
- The server instructions have 2,997 of 3,000 characters.
- Largest answers, of 45,000 characters allowed: `engineering_plan` 44,160; `find_bodies` 43,488; `stored_modules` 40,832; `find_ships_and_modules` 38,865. No answer changes its form in this cycle.

**What pins today's behaviour**

- No stored journal folder of the scenarios holds two modules of one kind under different names, so no scenario output is expected to change.
- `storeroom`, the fixture of the `stored_modules` tests, holds four plain drives and one with supercruise overcharge.

## What changes

| Path | What it is |
|---|---|
| `internal/gamedata` | A lookup of the kind whose own name a word is, which `FindModuleGroups` uses for its first two steps. A function that writes out the abbreviations in a typed name, which `FindModuleGroups` uses for its abbreviation step. No table and no data file changes. Tests and a fuzz test. |
| `internal/statetools` | `findModules` reads a kind's own name before a module's name. The texts of `stored_modules`, `ship_loadout` and `fitted_module` on how a word is read. One sentence each in `ship_loadout`, `stored_ships` and `commander_status`, and one in the schema text of `fitted_module`. Tests. |
| `internal/search` | `resolveNames` tries a name again with a final `s` dropped, and, for a module's name, with its abbreviations written out by a function the `Service` is given. `NewService` takes that function as an option. Tests. |
| `internal/searchtools` | The texts that say how a name is matched against a list of Spansh's. The description of `find_ships_and_modules` on `FSD` and the overcharge drive. One sentence each in `find_systems` and `find_stations`. Tests. |
| `internal/app` | One line of wiring: the search is given `gamedata`'s function, for which `app.go` gains the import of `gamedata`. Eleven golden schemas. Two end-to-end tests. |
| `internal/spansh` | `TestLiveShipAndModuleLists` also requires the two names of a drive that a description now gives. No other file changes. |
| `cmd/elite-mcp` | One live test of the built program, behind `-live`. |
| `docs/features.md` | "Rules every search follows": a final `s`, and `FSD`. The sections of the tools whose texts change. That a kind's own name finds the whole kind. |
| `CLAUDE.md` | The lines for `gamedata`, `statetools`, `search`, `searchtools` and `app`. |

No new package, and no import the `archtest` table does not already allow: `app.go` gains the import of `gamedata`, which `app`'s row allows, so the table does not change. No scenario is added and no scenario output changes. No recorded Spansh answer and no golden request body changes. The server instructions do not change. `internal/match`, `internal/commander`, `internal/journal`, `internal/engineering` and `internal/livecheck` do not change.

## Contracts

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

Four names are fixed here, because two parts of the cycle meet at them: `gamedata.ModuleGroupNamed`, `gamedata.WriteOutAbbreviations`, `search.Option` and `search.WithModuleAbbreviations`. Every other name is the implementer's choice.

### 1. A kind's own name finds the whole kind

**The decision (owner, 2026-12-07):** a word that is a kind's own name finds every module of that kind, whatever its model and whatever else is fitted or stored. <!-- PROTECTED -->

#### The lookup (`internal/gamedata`)

- `gamedata` gains `ModuleGroupNamed(name string) (ModuleGroup, bool)`: the one kind whose own English name the typed name is, matched loosely, or with a final `s` dropped from each word of both. These are the first two steps of `FindModuleGroups`, which now takes them from this lookup, so the rule is written once.
- It reads no abbreviation and fits no name by its words: `FSD` and `limpet controller` are no kind's own name.
- **`FindModuleGroups` and `FindModuleGroup` answer every word as they do today,** but for what contract 2 adds.
- **Every module whose name is a kind's own name is of that kind.** A test over the module table holds it, so that reading the word as the kind can never hide the module of that name.

#### The reading (`internal/statetools`)

- `findModules` reads a word in this order, and stops at the first row that fits:

  | The word | The modules found |
  |---|---|
  | Is a kind's own name (`ModuleGroupNamed`) | every module of that kind, whatever the table names its model |
  | Is a module's name (`FindModule`) | the modules of that name, as today |
  | Names kinds by an abbreviation or by its words (`FindModuleGroups`) | the modules of every such kind, as today |
  | None of these | none, with the closest names, as today |

- So `frame shift drive` finds a plain drive and one with supercruise overcharge alike; `shield generator` a plain, a bi-weave and a prismatic one; and `pulse laser` the Disruptor too.
- **A model's full name still finds that model alone,** when it is no kind's own name: `Frame Shift Drive with Supercruise Overcharge`, `Bi-Weave Shield Generator`, `Mining Multi Limpet Controller`.
- A word that is a kind's own name, of which no module is there, is answered as a kind that is not fitted or not stored is today.
- `findFitted` still tries the slot of that name first. `fittedBy` says a kind for the first row of the table.
- **The callers keep their limits.** `ship_loadout` lists at most `MaxDetailedModules` modules in full, and a word that finds more is refused as today, with the slots. The fitted module of an `engineering_plan` entry is one module, and a word that finds several is refused as today, with their slots. `oneKind` does not change.
- `findModules` is still the one reading of a word as a module.

#### The texts (`internal/statetools`)

- The description of `stored_modules`, the schema text of its `module`, the description of `ship_loadout`, the schema text of its `modules`, and the schema text of `fitted_module` (which `engineering_plan` and `material_trade` share) say:
  - that a kind's name finds every module of that kind, whatever its model, with a frame shift drive as the example: a plain one and one with supercruise overcharge alike;
  - that one model is found by its full name, with an example that is no kind's own name.
- **None of these five texts gives a kind's own name as an example of the name of one module.** Today three of them give "Frame Shift Drive" so. The rule is about these texts of the state tools alone: `find_ships_and_modules` gives Spansh's names, among which "Frame Shift Drive" is one module's name, and keeps it. <!-- PROTECTED -->
- The words on a word that several kinds share, such as limpet controller, stay.

### 2. `FSD` in the searches

**The decision (owner, 2026-12-07):** `find_ships_and_modules` reads `FSD` as the words Frame Shift Drive, and its description names the overcharge drive. One search still asks for Spansh's modules one name at a time.

#### The fact (`internal/gamedata`)

- **`groupAbbreviations` stays the one table of abbreviations.** It keeps its one row. <!-- PROTECTED -->
- `gamedata` gains `WriteOutAbbreviations(name string) (written string, changed bool)`. It returns the typed name with each word that is an abbreviation of the table replaced by the English name of its kind, and whether any word was. A word is read as `abbreviationKey` reads a name today: in any case, with a final `s` dropped. So `FSD`, `fsd` and `FSDs` give "Frame Shift Drive", and `FSD (SCO)` a name that `match.Match` finds equal to "Frame Shift Drive (SCO)". What stands between the words of the written name, spaces or the typed punctuation, is the implementer's choice, because every caller matches it loosely.
- A name with no abbreviation in it comes back as typed, with `changed` false.
- **`FindModuleGroups` takes its abbreviation step from this function:** the one kind whose own name the written-out name is (`ModuleGroupNamed`). The step keeps its place, after a kind's own name and before the fit by words. So `FSD` still names Frame Shift Drive and never Guardian FSD Booster, `fsd booster` still names the booster, by its words, and `FSD interdictor`, which finds nothing today, names Frame Shift Drive Interdictor.

#### The search (`internal/search`)

- `NewService` takes options after its two arguments: `NewService(src Source, now func() time.Time, opts ...Option)`. Every call of today compiles unchanged and behaves as today.
- `WithModuleAbbreviations(write func(name string) (written string, changed bool)) Option` gives the service a function that writes out the abbreviations in a typed module name.
- `resolveNames` resolves each typed name in this order, and stops at the first step that finds a name:

  | Step | For | How |
  |---|---|---|
  | 1. As typed | every vocabulary | `match.Match`, as today |
  | 2. With a final `s` dropped | every vocabulary | contract 3 |
  | 3. With its abbreviations written out | the module vocabulary, when the service was given a function and it changed the name | the written-out name, by steps 1 and 2 |

- **A name as typed always wins.** A name the list holds as typed is never read another way: "Guardian FSD Booster" and "Rocket Propelled FSD Disruptor" find themselves. <!-- PROTECTED -->
- A name that no step finds is an `*UnknownNameError` that holds the name as typed. When step 3 changed the name, its suggestions hold the closest names of the name as typed and of the written-out name, the typed name's first, each once, at most `search.MaxSuggestions`.
- A ship's name, a commodity's and every other vocabulary's is never written out: `FSD` as a ship is unknown, as today.
- Two module filters that resolve to one name with the same class and rating are asked for once, as today: `FSD` and `Frame Shift Drive`.
- The search is still never run with a name the source does not list, and `search` gains no import.

#### The wiring (`internal/app`)

- `app` gives the search `gamedata.WriteOutAbbreviations` where it builds the `Service`, and `app.go` gains the import of `gamedata` for it. Nothing else of the wiring changes.

#### The texts (`internal/searchtools`)

- The description of `find_ships_and_modules` says:
  - that Spansh lists each model of frame shift drive under a name of its own: "Frame Shift Drive (SCO)" is the one with supercruise overcharge, and "Mk II Supercharge Optimised Frame Shift Drive (SCO)" is a third model;
  - that a search for one model never finds another, so each model the user may mean is searched;
  - that `FSD` is read as Frame Shift Drive, so `FSD` is the plain drive and `FSD (SCO)` the one with supercruise overcharge.
- **It does not say that there are two drives.** Spansh lists three models, so "the two drives" and "the other drive" would be wrong.
- The schema text of a module's `name` says that `FSD` is read as Frame Shift Drive.
- The example call does not change.

#### The live checks

- `spansh`'s `TestLiveShipAndModuleLists` also requires "Frame Shift Drive (SCO)" and "Mk II Supercharge Optimised Frame Shift Drive (SCO)" of Spansh's module list, because a description now names them.
- `cmd/elite-mcp` gains `TestLiveLooserNames`, behind `-live` and `-exe`, started as `TestLiveScenarios` starts the built program. Each call names its reference system, so no journal file is read. It has three subtests:
  - `void_opals`: `find_commodity_markets` for the commodity `Void Opals` answers without an error;
  - `fsd`: `find_ships_and_modules` for a module named `FSD` of class 5 and rating A has at least one row, and every module offer of every row is named "Frame Shift Drive";
  - `fsd_sco`: the same call with the name `FSD (SCO)` has at least one row, and every offer is named "Frame Shift Drive (SCO)".
- It prints counts and nothing else of an answer, and pauses between calls as the live suite does.

### 3. A final `s` in the searches

**The decision (owner, 2026-12-07):** a typed name may differ by a final `s` from a name of any list of Spansh's that `resolveNames` reads.

- Step 2 of the table in contract 2: when the name as typed finds nothing, `resolveNames` tries `match.MatchDroppingS` against the same list. One name fits: that name. Several fit: none is taken, and the `*UnknownNameError` offers them all as its suggestions, at most `search.MaxSuggestions`. None fits: the closest names of step 1, as today.
- It holds for the ten vocabularies `resolveNames` resolves, with no list of exceptions. So `Void Opals` finds the commodity "Void Opal", `Low Temperature Diamond` finds "Low Temperature Diamonds", and `Water Geyser` finds the volcanism "Water Geysers".
- **Two spellings of one name are two names here.** Spansh lists two cabins under two spellings each, so a typed `Mk II Business Class Passenger Cabins` is refused with both spellings offered. That is the rule as decided, and it is not bent for them.
- **A station's name and a system's name are never read this way, and never have an abbreviation written out.** `resolveStationName` and `resolveSystem` do not change. A typed "Smith Port" must not find "Smiths Port". <!-- PROTECTED -->
- **This is the owner's change to a protected rule of cycle 23,** which said that no lookup but those of materials, modules and kinds of module drops an `s`. The rest of that rule stands: `match.Match` and `match.AllMatches` do not change, and an engineer's name, a blueprint's and an effect's are not read so. No agent may widen it further. <!-- PROTECTED -->
- **The texts.** Every text of a search tool that says how a name is matched against a list of Spansh's says so in these words: "ignoring case, spaces and punctuation, and a final s on a word". Today's words, "ignoring case, spaces and punctuation", stay inside them, so the tests that require those still pass. The four descriptions that say it (`find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_systems`) take the words from one value. A schema text is a struct tag and cannot, so a test holds every such text to the same words.
- The schema text of `station_name` keeps its words, "ignoring case", and gains none.

### 4. What the descriptions leave unsaid

No answer changes. Each sentence says what the server already does, and a test holds the server to it.

| Tool | What its text now says | The test of the behaviour |
|---|---|---|
| `ship_loadout` | A `modules` filter leaves none of the ship's figures out: the jump range, masses, capacities and power come with it as without it. It does not say they are in every answer: a figure that is not known is left out, with or without a filter. | The figures of one view are the same with a `modules` filter and without. |
| `engineering_plan`, `material_trade` | The schema text of `fitted_module`: the word must find one module; one that finds several is refused with their slots, and a slot names one. | Today's test of a word that finds two fitted modules. |
| `find_systems` | `controlling_power` alone finds the systems a Power controls in any Powerplay state; `power_state` narrows them. Both examples stay. | A call with `controlling_power` alone asks the search for no Powerplay state. |
| `stored_ships` | `flying` names the ship the player flies and gives no value for it; a ship's rebuy cost is not shown. | No property of `flying` is named for a value or a rebuy. |
| `commander_status` | The amount of a bounty or a fine on the player is not shown. | No property of the answer is named for a bounty or a fine. |
| `find_stations` | No row names the faction that owns a station. | No property of a row is named for a faction. |

- The three sentences on what is not shown follow `commander_ranks`, which says that reputation and Powerplay "are not shown". They say it of the tool they stand in.
- The sentence of `commander_status` stands apart from the words about the legal state that it shares with `ship_cargo`. Those words do not change, and `ship_cargo`'s description does not change.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system, station, power, faction or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of an answer or of the real journals,** but for the exceptions the owner approved before this cycle. This cycle adds none. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **No text says something the server does not do.** If the code does not do what a sentence of contract 4 says, the sentence is not written: report it, and leave the text as it is. A wrong description is a defect, not a nit.
- **The description budget.** A description stays under 4,000 characters. `ship_loadout` has 3,652 and gains words under contracts 1 and 4: keep its gain under 250 characters, and measure. `find_bodies` has 3,634 and gains a few words under contract 3.
- **The server instructions do not change.** They have 2,997 of 3,000 characters.
- **Tests from earlier cycles assert what this cycle changes on purpose:**
  - `statetools`' `TestFindModules/by_name` expects "Frame Shift Drive" to find the plain drive alone, by name, beside an overcharge drive, and `/by_name_loosely` reads `fuelscoop`, a kind's own name, as a module's name. `TestFindModules/a_name_before_the_kinds` expects `pulse laser` to find the pulse laser and not the Disruptor; its other half, on `Mining Multi Limpet Controllers`, stays true.
  - `statetools`' `TestFindFittedModules`: the cases `by_name`, `by_name_loosely` and `several_of_one_kind` type a kind's own name and expect it to be read as a module's name. They find the same modules, by kind.
  - `statetools`' tests over `storeroom` that type `frame shift drive` count the plain drives alone (`storedmodules_test.go`); the overcharge drive is now among them. The cases that type `power plant` and `pulse laser` are read by kind.
  - `search`'s `volcanism_test.go`: the case `unknown_volcanism` types `Water Geyser` and expects it to be unknown. It now finds "Water Geysers". The case takes a name that no step finds.
  - `gamedata`'s tests of `FindModuleGroups` or `FindModuleGroup` may hold a word with `FSD` inside it that finds nothing today.
  - The texts in eleven golden schemas (see below), and any test that requires the old words of one: `searchtools`' tests require "ignoring case, spaces and punctuation" of two descriptions, and the new words keep that phrase.
  Look for others before the first full test run, among them `app`'s `TestUnknownCommodityEndToEnd` and every test that expects a name to be unknown.
- **Tests that must still pass unchanged:** every test of `internal/match`; `gamedata`'s `TestFindLoose`, `TestTableIntegrity`, `TestOnlyThreeLookupsDropAnS` and `TestDroppingAnSKeepsNamesApart`, and every case `TestFindModuleGroups` has today; `statetools`' `TestAWordForSeveralKinds`, `TestTextsSayAWordCanNameSeveralKinds` and `TestShipLoadoutTooManyModulesFound`; `search`'s tests of station names (`station_name_test.go`) and of an unknown system; every replay test of `internal/spansh`; `app`'s `TestInstructionsRules` and `TestScenarios`, with every golden output unchanged.
- **The schemas change in eleven files and no other:** `commander_status.json`, `engineering_plan.json`, `material_trade.json`, `ship_loadout.json`, `stored_modules.json`, `stored_ships.json`, `find_bodies.json`, `find_commodity_markets.json`, `find_ships_and_modules.json`, `find_stations.json` and `find_systems.json`. Regenerate with `-update` and read the difference. `tool_list.json` does not change.
- **No scenario output changes, and no stored journal folder.** If `TestScenarios` fails on a golden output, a scenario's folder holds two modules of one kind under different names, which the measurement did not find: report it, and do not regenerate the output.
- **No recorded answer and no golden request body changes.** The new steps of `resolveNames` read the list the first step already fetched, so no search sends a request it did not send before. The replay server fails a test on any other request.
- **`NewService` is called in dozens of tests.** The options come after its two arguments so that none of them changes.
- **A schema text is a struct tag,** a literal that cannot hold a constant. The texts of contract 3 are held to one wording by a test, not by a shared value.
- **`TestLiveLooserNames` never reads the real journal folder.** Each of its calls names a system. It is given a journal folder as `TestLiveScenarios` is.
- **A live search can find no row** when no recent data was reported. `fsd` and `fsd_sco` ask from Sol with the tool's default age, where both drives are sold at many stations. If one finds no row, report it; do not widen the call to get a pass.
- **A journal file's name holds local time; its header and every line hold UTC.** No test of this cycle reads one, but the suite does.
- **No test waits real time** beyond the pauses the live suite already has, no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- A new property in any answer: the rebuy cost of a ship, the faction that owns a station, and a bounty or a fine on the player. The journal holds the first two.
- One search that finds more than one model of drive, a module filter of several names, and kinds of module in the searches. The owner chose one name for each module.
- A second row in `groupAbbreviations`. Other abbreviations players type, such as AFMU or SCB, are not added.
- A final `s` or an abbreviation in the name of a station, a system, an engineer, a blueprint or an effect.
- A module's name read by its words. Only a kind is.
- The smaller doubts of `docs/blind-test.md`: the fields of a short row of `engineers`, the values of `services`, whether a kind of trader needs its service named, a row of `find_systems` without Powerplay fields, and the hotspot example of `find_bodies`.
- The blind test's harness as a test of the repository, and a second run of the blind test. Both wait for the owner.
- A change to an example call, to the server instructions, to a scenario, to a stored journal folder or to a recorded answer.
- The nits recorded in `docs/status.md` from the reviews of cycles 21 and 22, and every request of `docs/feature-requests.md`.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | `ModuleGroupNamed` finds a kind by its own name, loosely and with a final `s`; it finds none for an abbreviation, for a word that only fits a name by its words, and for a word that fits nothing | `gamedata`: `TestModuleGroupNamed` with subtests `its_name`, `loosely`, `with_a_final_s`, `not_an_abbreviation`, `not_by_its_words`, `no_kind` |
| 2 | Every module whose name is a kind's own name is of that kind | `gamedata`: `TestAKindsNameIsAModuleOfThatKind` |
| 3 | `WriteOutAbbreviations` writes out `FSD` alone, in any case, with a final `s`, and inside a longer name, where the result matches Spansh's name of the overcharge drive loosely; a name with no abbreviation comes back as typed and unchanged; it never panics | `gamedata`: `TestWriteOutAbbreviations` with subtests `alone`, `any_case`, `with_a_final_s`, `inside_a_name`, `nothing_to_write_out`; `FuzzWriteOutAbbreviations` |
| 4 | `FindModuleGroups` answers every word of today's tests as today, and reads an abbreviation inside a name: `FSD interdictor` names Frame Shift Drive Interdictor, `fsd booster` still the booster | `gamedata`: `TestFindModuleGroups`, with every subtest it has today and a subtest `an_abbreviation_inside_a_name`; `TestFindModuleGroup` |
| 5 | `findModules` finds every module of a kind for the kind's own name, with or without a final `s`: both drives when both are there, the overcharge drive alone, the plain drive alone. What the word finds of a module does not depend on which other modules are there. A model's full name finds that model alone. A name that is no kind's own name is still read before the kinds a word fits | `statetools`: `TestFindModules` with subtests `a_kinds_own_name`, `whatever_else_is_there`, `a_models_full_name`, `a_name_before_the_other_kinds`, and `several_kinds`, `several_kinds_none_held`, `named_and_none_held`, `names_nothing` of today |
| 6 | The same for five of the 23 kinds, each with one module of every name in the kind | `statetools`: `TestAKindsNameFindsEveryModel` with subtests `frame_shift_drive`, `shield_generator`, `cargo_rack`, `pulse_laser`, `thrusters` |
| 7 | `findFitted` still tries the slot first, and reads a kind's own name as the kind | `statetools`: `TestFindFittedModules` with subtests `slot_wins_over_name`, `a_kinds_own_name`, and `by_slot`, `by_kind`, `several_kinds` of today |
| 8 | Through the tools: `stored_modules` keeps a plain drive and an overcharge drive for `frame shift drive`, and with a class and a rating those of both that have them; it keeps the overcharge drive alone for its full name. `ship_loadout` lists in full a cargo rack and a corrosion resistant one for `cargo rack`. `engineering_plan` plans a ship's one overcharge drive for `frame shift drive`, and refuses `cargo rack` on that ship with the two slots | `statetools`: `TestAKindsOwnName` with subtests `stored_modules`, `stored_modules_class_and_rating`, `stored_modules_a_models_full_name`, `ship_loadout`, `engineering_plan_one_module`, `engineering_plan_two_of_a_kind` |
| 9 | The five texts of contract 1 say that a kind's name finds every module of the kind whatever its model, and that a full name finds one model; no text gives a kind's own name as an example of one module's name | `statetools`: `TestTextsSayAKindsNameFindsEveryModel` with subtests `stored_modules`, `stored_modules_module`, `ship_loadout`, `ship_loadout_modules`, `fitted_module` |
| 10 | End to end through the real reader: a folder whose list of stored modules holds a plain drive and an overcharge drive gives both for `frame shift drive` | `app`: `TestAKindsOwnNameThroughTheReader` (both) |
| 11 | A name with an `s` too many or too few resolves in each of the ten vocabularies; a name the list holds as typed is found as typed, though another name fits once an `s` is dropped; when two names fit, none is taken and both are suggested; a misspelt name still gets today's closest names; a station's name and a system's name are not read so | `search`: `TestANameWithAFinalS` with subtests `commodity`, `ship`, `module`, `material`, `ring_hotspot`, `body_subtype`, `volcanism`, `atmosphere`, `faction_state`, `power`, `as_typed_wins`, `two_names_fit`, `still_unknown`, `not_a_station`, `not_a_system` |
| 12 | With the function given: `FSD` resolves to the plain drive and never to the booster; `FSDs` too; `FSD (SCO)` to the overcharge drive; `FSD Interdictor` to the interdictor; "Guardian FSD Booster" to itself; `FSD` and `Frame Shift Drive` of one class and rating are asked for once; a name still unknown holds the typed name and suggestions of both forms. `FSD` as a ship is unknown. With no function given, `FSD` is unknown, as today | `search`: `TestAbbreviationsInAModuleName` with subtests `alone`, `with_a_final_s`, `inside_a_name`, `interdictor`, `a_name_as_typed_wins`, `asked_for_once`, `still_unknown`, `only_modules`, `no_function_given` |
| 13 | Every text of a search tool that says how a name is matched against a list of Spansh's says a final `s` is ignored, in the same words; the four descriptions share one value; `station_name` keeps its words | `searchtools`: `TestSearchTextsSayAFinalSIsIgnored` with subtests `descriptions`, `schema_texts`, `station_name` |
| 14 | The description of `find_ships_and_modules` names "Frame Shift Drive (SCO)" and "Mk II Supercharge Optimised Frame Shift Drive (SCO)", says a search for one model never finds another, holds neither "two drives" nor "other drive", and says how `FSD` is read; the schema text of a module's `name` says how `FSD` is read; the example is unchanged | `searchtools`: `TestShipsAndModulesTextsNameTheOverchargeDrive` |
| 15 | The sentences of contract 4 are in their texts, and the server does what each says | `statetools`: `TestTextsOfTheBlindTest` with subtests `ship_loadout_figures`, `fitted_module_is_one_module`, `stored_ships_flying`, `commander_status_bounty`; `TestShipLoadoutFiguresComeWithAModulesFilter`; `TestFlyingHoldsNoValue`; `TestCommanderStatusShowsNoBounty`; `TestAWordForSeveralKinds/engineering_plan_fitted_module`. `searchtools`: `TestTextsOfTheBlindTest` with subtests `find_systems_control`, `find_stations_owner`; `TestControllingPowerAloneAsksForNoPowerState`; `TestStationRowsNameNoFaction` |
| 16 | Through the server and the recorded answers of Spansh: scenario `P2`'s call with the name `FSD` gives `P2`'s answer, and scenario `M3`'s call with `Agronomic Treatments` gives `M3`'s answer, each with the requests of its scenario and no other | `app`: `TestLooserNamesThroughTheServer` with subtests `fsd`, `a_final_s`, each (both) |
| 17 | Every largest answer fits the budget, and every description is under 4,000 characters | `statetools` and `searchtools`: `TestLargestAnswerFitsBudget`, `TestDescriptionRules` |
| 18 | The eleven changed schemas match their golden files, the tool list still names twenty, the server instructions keep their rules, and every scenario still passes with its golden output unchanged | `app`: `TestToolSchemasMatchGolden` (both); `TestToolListIsStatic`; `TestInstructionsRules`; `TestScenarios` (both); step 10 |
| 19 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations`; step 12 |
| 20 | As a child process, every tool still answers | `cmd/elite-mcp`: `TestProcess`, under both `newest` and `older` |
| 21 | Live, against the real Spansh: its module list holds the two names of a drive the description gives; the built program resolves `Void Opals`, `FSD` and `FSD (SCO)`; every live test of the adapter and every search scenario still passes | `spansh`: the tests whose names start `TestLive`, `TestLiveShipAndModuleLists` among them; `cmd/elite-mcp`: `TestLiveLooserNames` with subtests `void_opals`, `fsd`, `fsd_sco`; `TestLiveScenarios`; `TestLiveFromCurrentSystem` |
| 22 | Live, against the real journal folder: the state tools of the built program still answer, and the checks and replays of earlier cycles still pass | `cmd/elite-mcp`: `TestLiveState`; `livecheck`: the eleven `TestLive…` comparisons and the five replays |
| 23 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: the two functions of `gamedata` with `FindModuleGroups`; then `findModules`, its texts and the four sentences of the state tools; then `resolveNames` and the option in `search`; then the texts of the search tools, the wiring and the two `app` tests; then the live tests and the docs. Each part regenerates the golden schemas its own texts change, so that `TestToolSchemasMatchGolden` passes at the end of each.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 14 and 15 call the real Spansh API, read-only. Step 15 sends the name of no system but Sol, Deciat and the systems the scenarios name.
- Steps 16 to 18 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected. The counts of a `live` or `replay` line may then be higher than in earlier runs.
- A step that reads the real journals prints counts only, except that a symbol check also prints a game code, a legal state word or a material's symbol, as approved before this cycle. If one fails, report the count line and what it printed. Do not copy any other value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- This cycle changes no table of `gamedata`, so no step runs the cross-check.
- Step 19 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/gamedata ./internal/match -count=1 -v -run '^(TestModuleGroupNamed|TestAKindsNameIsAModuleOfThatKind|TestWriteOutAbbreviations|TestFindModuleGroups|TestFindModuleGroup|TestFindModule|TestFindLoose|TestTableIntegrity|TestOnlyThreeLookupsDropAnS|TestDroppingAnSKeepsNamesApart|TestMatch|TestAllMatches|TestMatchDroppingS)$'`. The output has a `--- PASS:` line for each of the thirteen tests, for every subtest named in criteria 1 and 3, and for `TestFindModuleGroups/an_abbreviation_inside_a_name`. There is no `--- FAIL` line. Then run `git diff --exit-code origin/feat/searches -- internal/match internal/gamedata/data`. It exits 0 and prints nothing: the matcher and the tables did not change.
7. Run `go test ./internal/statetools -count=1 -v -run '^(TestFindModules|TestAKindsNameFindsEveryModel|TestFindFittedModules|TestAKindsOwnName|TestTextsSayAKindsNameFindsEveryModel|TestTextsOfTheBlindTest|TestShipLoadoutFiguresComeWithAModulesFilter|TestFlyingHoldsNoValue|TestCommanderStatusShowsNoBounty|TestAWordForSeveralKinds|TestTextsSayAWordCanNameSeveralKinds|TestShipLoadoutTooManyModulesFound|TestDescriptionRules|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the fourteen tests; for every subtest named in criteria 5, 6, 7, 8 and 9; for the four subtests of `TestTextsOfTheBlindTest` that criterion 15 names for `statetools`; and for `TestAWordForSeveralKinds/engineering_plan_fitted_module`. There is no `--- FAIL` line. Record in the results the lines `largest answer:` of `TestLargestAnswerFitsBudget`.
8. Run `go test ./internal/search ./internal/searchtools -count=1 -v -run '^(TestANameWithAFinalS|TestAbbreviationsInAModuleName|TestSearchTextsSayAFinalSIsIgnored|TestShipsAndModulesTextsNameTheOverchargeDrive|TestTextsOfTheBlindTest|TestControllingPowerAloneAsksForNoPowerState|TestStationRowsNameNoFaction|TestDescriptionRules|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the nine tests; for every subtest named in criteria 11, 12 and 13; and for `TestTextsOfTheBlindTest/find_systems_control` and `/find_stations_owner`. There is no `--- FAIL` line.
9. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestAKindsOwnNameThroughTheReader|TestLooserNamesThroughTheServer|TestAWordForSeveralKindsThroughTheReader|TestInstructionsRules|TestToolListIsStatic|TestToolSchemasMatchGolden|TestScenarios|TestUnknownCommodityEndToEnd|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the nine tests; for `TestAKindsOwnNameThroughTheReader/newest` and `/older`; and for `TestLooserNamesThroughTheServer/fsd` and `/a_final_s`, each under both `newest` and `older`. There is no `--- FAIL` line.
10. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/`. It prints exactly eleven lines, each starting with `M`, and they name `commander_status.json`, `engineering_plan.json`, `find_bodies.json`, `find_commodity_markets.json`, `find_ships_and_modules.json`, `find_stations.json`, `find_systems.json`, `material_trade.json`, `ship_loadout.json`, `stored_modules.json` and `stored_ships.json`. Then run `git diff --exit-code origin/feat/searches -- internal/app/testdata/tool_list.json internal/app/testdata/scenarios internal/app/testdata/replay internal/scenarios/testdata internal/spansh/testdata`. It exits 0 and prints nothing: no scenario output, no stored journal folder, no recorded answer and no golden request body changed. Then run `git diff --name-only origin/feat/searches -- internal/spansh`. It prints exactly one line, `internal/spansh/live_test.go`. Then run `git diff --exit-code origin/feat/searches -- internal/commander internal/journal internal/engineering internal/livecheck internal/upstream internal/toolkit internal/config`. It exits 0 and prints nothing.
11. Run `grep -c "Frame Shift Drive (SCO)" internal/app/testdata/schemas/find_ships_and_modules.json`. It prints `1` or more. Then run `grep -c "Mk II Supercharge Optimised Frame Shift Drive (SCO)" internal/app/testdata/schemas/find_ships_and_modules.json`. It prints `1` or more. Then run `grep -c "a final s on a word" internal/app/testdata/schemas/find_commodity_markets.json`, and the same for `find_ships_and_modules.json`, `find_bodies.json` and `find_systems.json`. Each prints `1` or more. Then run `grep -c "a final s" internal/app/testdata/schemas/find_stations.json`. It prints `0`: a station's name is not read so (`grep -c` exits 1 when it prints `0`, which is expected).
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more.
13. Run `go test ./internal/gamedata -run '^$' -fuzz '^FuzzWriteOutAbbreviations$' -fuzztime 20s`, then `go test ./internal/match -run '^$' -fuzz '^FuzzMatchDroppingS$' -fuzztime 20s`. Each output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the twenty tools, and for the three other tests named. There is no `--- FAIL` line.
14. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`. It calls the real Spansh API. The output has a `--- PASS:` line for `TestLiveShipAndModuleLists`, no `--- FAIL` line and no `--- SKIP` line, and its package line starts with `ok`. If Spansh cannot be reached, this step could not run; it has not failed.
15. Run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveLooserNames|TestLiveScenarios|TestLiveFromCurrentSystem)$' -v -args -live -exe=bin/elite-mcp.exe`. It calls the real Spansh API through the built program. The output has a `--- PASS:` line for each of the three tests, for `TestLiveLooserNames/void_opals`, `/fsd` and `/fsd_sco`, and for a subtest of `TestLiveScenarios` for each scenario that names its systems, and no `--- SKIP` line and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed. A call that fails once with the words "could not be reached, or is limiting requests" may be run again once.
16. Run `go test ./internal/livecheck -count=1 -run '^(TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations)|TestReplay(StoredModules|Loadout|Materials|Recipes|Rolls))$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the sixteen tests and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. In each line that starts `replay`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record every `live` and `replay` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
18. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
19. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
20. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
21. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
22. Run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `50`. Then run `grep -c "(SCO)" docs/features.md`. It prints `1` or more. Then run `grep -c "ModuleGroupNamed" CLAUDE.md`, then `grep -c "WriteOutAbbreviations" CLAUDE.md`. Each prints `1` or more.
