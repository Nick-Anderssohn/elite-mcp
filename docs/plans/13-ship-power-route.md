# Cycle 13: Ship, power and route — `ship_loadout`, `plotted_route`

**Promote:** yes — two more complete tools; the eight earlier tools keep their behaviour, their schemas and their answers.

## Goal

Claude can answer "what engineering is on my frame shift drive?", "which modules are not engineered yet?", "how much power do I draw against what my power plant gives?", "what is my jump range?" and "how many jumps are left on my route, and can I scoop on the way?".

The game writes no loadout after engineering, so the server keeps the loadout itself: it takes the last one the game wrote and applies every roll, purchase, sale, swap, store and retrieval since. Whether those rules are right is judged by the game: each loadout the game writes later must agree with the one the server holds. That test, the loadout replay, runs against the real journals.

This cycle also bundles the first tables of game facts, and so sets the pattern every later table follows: a data file, a manifest that says where each column came from, an integrity test, and a cross-check against sources the project may read but not copy. With the first table come the project's licence files.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 3.3 (who owns what), 4, 5.4 ("The ship and its loadout"), 6 (the tables), 10 and 11 (with the table of what each replay compares).
- `docs/decisions.md`: "The reference tables: seven decisions" (decisions 1 to 3 bind this cycle), "More features, from a play session" (decision 2, the power plant table) and "Milestone 2: the plan's decisions" (decision 4, the module names).
- `docs/research/live-game-test.md`, sections 3 and 4: when the game writes a loadout, and what `MaxJumpRange` is.
- `docs/research/reference-data-sources.md`: sections 2.3 (what may be copied), 5.E (power plants) and 6.3 (the modified values, and power capacity).
- `docs/research/journal-files.md`, section 2.5 (the side files) and row "Current ship" of section 3.
- `docs/research/ed-mcp-journal-handling.md`, sections 9 and 11 (the table of module events).
- The code this cycle builds on: `internal/commander` (the `Tracker`, its needs, its views and warnings), `internal/journal` (the decode table, the side-file routine), `internal/gamedata`, `internal/statetools` (the envelope and the one tool there), `internal/scenarios` (a state scenario), `internal/livecheck`.

## Builds on

Everything merged through cycle 12. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers eight tools and `docs/acceptance-questions.md` holds twenty-seven questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/gamedata` | The pattern of a table. Three tables: module names, stock power plants, star classes. The rules that read a module's class, rating, mount and size out of its code. Which slots are cosmetic. Loose lookup of a module by name. |
| `internal/commander` | The loadout: kept by ship, patched between the game's own loadouts; the ship's figures; power; the route. Two questions, one need, new warning kinds. |
| `internal/journal` | Decoder rows for the loadout's modules and the module lines. `ModulesInfo.json` and `NavRoute.json`. |
| `internal/journal/journaltest` | Builders for the new lines and the two side files. |
| `internal/statetools` | The tools `ship_loadout` and `plotted_route`. |
| `internal/scenarios` | Scenarios SL1 to SL4 and PR1, with two hand-built folders. |
| `internal/app` | The server instructions name the two tools. A test that the star class table and `search` agree. Tests and golden files. |
| `internal/livecheck` | The loadout replay, the check that every symbol in the real journals is in its table, and the cross-check of the tables. |
| `cmd/elite-mcp` | Tests only. |
| `internal/archtest` | `gamedata` gains `match`. |
| `LICENSE`, `NOTICE` | New. Apache-2.0, and the credits. |
| `docs/acceptance-questions.md` | Sections `ship_loadout` (SL1 to SL4) and `plotted_route` (PR1). |
| `docs/features.md` | The status row for the ship says what is built; sections for the two tools; the licence line under Part 3. |
| `README.md` | The tool list gains the two tools; the licence. |
| `CLAUDE.md` | The line for `gamedata` says what it holds and how a table is added; the commands section gains the replay and the cross-check. |

## Contracts

Cycles 14 to 19 are written against this section. Where the code shows a name or shape to be wrong or awkward, change it, and say what changed and why in the pull request description.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/gamedata`: the pattern of a table

Cycles 14, 15 and 16 add tables this way and no other.

- **One data file for each table,** under `internal/gamedata/data/`, in a plain text format with one row on a line, embedded in the binary. Choose one format in this cycle and use it for every table.
- **The tables load once, at first use, behind a once-guard.** Nothing is read when the server starts.
- **One manifest, `internal/gamedata/data/manifest.json`,** with an entry for each table. For each column it says where the values came from: a source with its licence, repository, path and commit; or "written by hand", with the sources that agree on the facts. It lists the rows that were written by hand when the rest was copied. It lists each row that is marked unsure, with the reason. It lists each difference from a cross-check source that is accepted, with the reason.
- **Copied material comes only from EDDI and EliteDangerousCore (Apache-2.0) and EDEngineer (MIT).** FDevIDs, coriolis-data, EDSY and the community wiki are read to check a value and to learn a fact that several of them agree on. No file, table or wording is copied from them. <!-- PROTECTED -->
- **No figure of a module is bundled but stock power capacity.** No mass, price, damage or other statistic. <!-- PROTECTED -->
- **Every key is stored in the normal form** (`gamedata.Normalize`).
- **A lookup returns a value and whether it was found.** A symbol that is in no table is never an error: the caller shows the symbol as it is, with a warning.
- **A typed name is looked up loosely** through `match`: the match, or the closest names. One helper does this for every table.
- **Integrity test.** `TestTableIntegrity` has one subtest for each table, named for it. It checks: every key is in normal form and used once; every required column is filled; every reference to another table resolves; the table's manifest entry exists and names every column. Cycles 14 to 16 add a subtest each.
- **Cross-check.** `TestCrossCheck` in `livecheck` has one subtest for each table that has an outside source to check against. It runs with `-network`, fetches the source, compares, and fails on any difference the manifest does not list. It writes nothing into the repository. It may print the game code of each row that is unknown or that differs, by the same exception; it reads no journal. Its log line has this form:

  ```
  cross-check modules: source=fdevids rows=1243 compared=1243 unknown=0 differences=8 accepted=8
  ```

### `internal/gamedata`: the three tables

**Module names.** One row for each kind of module: its code stem, its English name and its group.

- Seeded from EDDI at commit `6e73a37d5308cf8e65bd715f4b2edb5e5c0d34ea` or a newer one: `DataDefinitions/ModuleDefinitions.cs` gives each module's code and kind, and `DataDefinitions/Properties/Modules.resx` the English name of each kind. The manifest records the commit read. About 145 kinds; EDDI lists 1,264 single modules under them.
- **The group** is the family a module belongs to for engineering: modules of one group take the same blueprints (frame shift drive, shield generator, pulse laser). `gamedata` holds the groups as a closed list with an English name each. Cycle 16 ties blueprints to them.
- **The stem** is what is left of a code when the parts the rules read are taken off. Where that leaves two kinds under one stem, the stem keeps the part that tells them apart.
- **Class, rating, mount and size are read out of the code by rule,** not stored for each module:
  - `…_size5_class5`: size 5; the class number gives the rating letter, 1 to 5 for E to A.
  - `…_fixed_…`, `…_gimbal_…`, `…_turret_…`: the mount. `…_small`, `_medium`, `_large`, `_huge`, `_tiny`: the size of a hardpoint.
  - `<ship>_armour_<grade>`: hull armour of that ship; the stem is the armour grade.
- **The class-to-letter rule is wrong for some kinds.** Measured against EDDI on 2026-12-05, it gives the wrong letter for 48 of 750 internal modules: a planetary vehicle hangar's classes are H and G, and passenger cabins, fighter hangars and others letter theirs differently. So a row may carry its own letters for its class numbers, taken from EDDI, and the cross-check proves every rating. A code whose rating the rules cannot tell, as for most weapons, has no rating; the answer leaves it out.
- **Cross-check:** against FDevIDs `outfitting.csv` (`https://raw.githubusercontent.com/EDCD/FDevIDs/master/outfitting.csv`). For every symbol there: the table knows it, and its class, rating and mount agree wherever the rules give one. English names are EDDI's and are not compared: the two sources word 54 of them differently. Where the two differ in a class, a rating or a mount, the difference is settled by what most sources give and listed in the manifest. On 2026-12-05 a handful did, and every FDevIDs symbol was in EDDI.

**Stock power plants.** 42 rows written by hand, keyed by code: `int_powerplant_size2_class1` to `int_powerplant_size8_class5`, and `int_guardianpowerplant_size2` to `_size8`, each with its capacity in megawatts. `int_powerplant_size2_class1_free` is a second key for the row of `int_powerplant_size2_class1`. It is not a row of its own.

- Nothing is copied. A value is written when coriolis-data and EDSY give the same one.
- **Cross-check:** against coriolis-data `modules/standard/power_plant.json` (`https://raw.githubusercontent.com/EDCD/coriolis-data/master/modules/standard/power_plant.json`, the list under `pp`, fields `symbol` and `pgen`), and against EDSY's `eddb.js` (`https://raw.githubusercontent.com/taleden/EDSY/master/eddb.js`) where a capacity can be read from it with a plain pattern (`fdname:'…'` and `pwrcap:` in one entry). Every row must be compared with coriolis-data, so the log line has `rows=42` and `compared=42`; it also says how many were compared with EDSY. coriolis-data lists the 42 plants and one entry that is not a module (`Int_Missing_Powerplant`), which is passed over.

**Star classes.** One row for each class code the journal uses for a star (`O`, `B`, `A`, `F`, `G`, `K`, `M`, `L`, `T`, `Y`, `TTS`, `AeBe`, the Wolf-Rayet codes, the carbon codes, the white dwarf codes that start with `D`, `N`, `H`, `SupermassiveBlackHole`, and the giant and supergiant codes such as `K_OrangeGiant` and `M_RedSuperGiant`), with its star kind and whether a ship can scoop fuel from it. Written by hand.

- The kind is one of the names `search` uses for its star kinds (`k`, `brown_dwarf`, `neutron_star`). `gamedata` may not import `search`, so the names are written here a second time. **This is the one fact the project holds twice,** and a test in `app`, which sees both packages, holds them together: every kind in the table is one of `search`'s, and the table marks a class as scoopable exactly when `search` says its kind is. <!-- PROTECTED -->
- A code that is not a star (`RoguePlanet`, `Nebula`, `StellarRemnantNebula`) has a row that says so.

**Slots.** `gamedata` says what kind of slot a slot name is: a hardpoint, a utility mount, a core internal, an optional internal, or cosmetic (paint, decals, name plates, bobbleheads, ship kits, colours, the cockpit and voice). A rule over the slot's name, not a table. A slot it does not recognise is "other", and is shown.

### `internal/journal` and `internal/commander`: new lines and files

The decode table gains these rows. Key names are the game's; those of `ModuleSell`, `ModuleSwap`, `ModuleStore` and `MassModuleStore` come from the journal manual, because the build PC holds no such line.

| Journal line | Event | Fields kept |
|---|---|---|
| `Loadout` | the cycle 12 event, extended | also `MaxJumpRange`, `UnladenMass`, `CargoCapacity`, `FuelCapacity.Main`, `FuelCapacity.Reserve`, and for each of `Modules`: `Slot`, `Item`, `On`, `Priority`, and under `Engineering`: `Engineer`, `EngineerID`, `BlueprintID`, `BlueprintName`, `Level`, `Quality`, `ExperimentalEffect`, `ExperimentalEffect_Localised`, and each of `Modifiers`: `Label`, `Value`, `OriginalValue`, `LessIsGood`, `ValueStr` |
| `EngineerCraft` | `ModuleEngineered` | `Slot`, `Module`, `Engineer`, `EngineerID`, `BlueprintID`, `BlueprintName`, `Level`, `Quality`, `ExperimentalEffect`, `ExperimentalEffect_Localised`, `ApplyExperimentalEffect`, `Modifiers` as above. Cycle 14 adds a second event for the `Ingredients` |
| `ModuleBuy` | `ModuleBought` | `MarketID`, `Slot`, `BuyItem`, `SellItem`, `StoredItem`, `ShipID` |
| `ModuleSell` | `ModuleSold` | `MarketID`, `Slot`, `SellItem`, `ShipID` |
| `ModuleSwap` | `ModulesSwapped` | `FromSlot`, `ToSlot`, `FromItem`, `ToItem`, `ShipID` |
| `ModuleStore` | `ModuleStored` | `MarketID`, `Slot`, `StoredItem`, `EngineerModifications`, `Level`, `Quality`, `Hot`, `ReplacementItem`, `ShipID` |
| `MassModuleStore` | `ModulesStored` | `MarketID`, `ShipID`, and for each of `Items`: `Slot`, `Name`, `EngineerModifications`, `Level`, `Quality`, `Hot` |
| `ModuleRetrieve` | `ModuleRetrieved` | `MarketID`, `Slot`, `RetrievedItem`, `SwapOutItem`, `EngineerModifications`, `Level`, `Quality`, `Hot`, `ShipID` |

- `MarketID`, `Hot` and the engineering fields of the store and retrieve lines are kept for cycle 19, which builds the stored-module list from these same events. This cycle uses them only for the ship.
- A modified value can come as text (`ValueStr`) where a number is usual. Both are kept; neither may be required.
- `HullValue`, `ModulesValue`, `Health`, `Value` and the ammunition counts are not read. A loadout line without `HullValue` is an ordinary one.

`commander.Source` gains two methods, and `journal` implements them with the side-file routine of cycle 11:

```go
ModulePower(ctx context.Context) (SideFile[ModulePower], error) // ModulesInfo.json
Route(ctx context.Context) (SideFile[Route], error)             // NavRoute.json
```

- `ModulesInfo.json`: for each of `Modules`: `Slot`, `Item`, `Power`, `Priority`, with the file's `timestamp`.
- `NavRoute.json`: for each of `Route`: `StarSystem`, `SystemAddress`, `StarPos`, `StarClass`, with the file's `timestamp` and its `event`, which is `NavRouteClear` for a cleared route.

### `internal/commander`: the loadout

```go
func (t *Tracker) Loadout(ctx context.Context) (LoadoutView, error)
func (t *Tracker) Route(ctx context.Context) (RouteView, error)
```

One new need: **the loadout of the current ship**, found when a loadout line for the current ship's id is held.

**The needs of the two questions.** `Loadout` uses a login, the ship and the loadout of the current ship. `Route` uses a login and a place, because jumps left are counted from where the player is. After a login on foot the ship, its loadout and sometimes the place are in an older file, and only a need makes the walk reach them.

The rules. Each is a row of `docs/plan-milestone-2.md`, section 5.4.

- **A loadout is kept under its ship's id and served only while that is the current ship.** After a swap or a purchase of a ship, the loadout is "not written by the game yet" until its line arrives.
- **An engineering roll is applied to the module in its slot:** blueprint, grade, progress, experimental effect and modified values. It names no ship; it is the current ship's. A field the line leaves out is kept. A new blueprint clears the effect. <!-- PROTECTED -->
- **Purchases, sales, swaps, stores and retrievals patch the loadout** until the next loadout line replaces it. A swap moves each module with its engineering; an empty slot is named `Null`. A store of a core module names the module the game fits in its place (`ReplacementItem`, in the journal manual); that module goes into the slot with no engineering. A store that names none leaves the slot empty.
- **What a patch cannot know is "not known", and is never guessed.** These are the only such rules; a replay may set a slot aside for one of them and for nothing else: <!-- PROTECTED -->

  | After | Not known until the next loadout line |
  |---|---|
  | a purchase into a slot | the module's engineering, because a module can be sold already engineered |
  | a retrieval from storage | the module's modified values and its experimental effect; its blueprint, grade and progress come from the retrieval line, and a line that names no blueprint means it has none |
  | any module entering a slot | whether it is switched on, and its priority |

- **Jump range, masses and capacities are the figures of the last loadout line.** They are not recomputed. After any patch the view says they are older than the modules shown, and from when.
- **Power draw comes from `ModulesInfo.json`.** It is stale when a module was bought, sold, swapped, stored, retrieved or engineered, or the ship was switched, after the file's time. A loadout line alone does not make it stale. A file older than the first ship the journals held show is judged another way, because a change before that ship is in no journal held: the file's modules are compared with the loadout held, and the draw is stale when the file lists a module the loadout does not hold in that slot, or lists none, or no loadout is held. That comparison cannot see engineering, nor a module fitted in a slot the file does not list. So for such a file a draw that is not stale may still miss one of those. The description, the schema text of `draw_is_stale`, `docs/features.md` and the power row of `docs/plan-milestone-2.md` each say so. The file is discarded when another commander played after it was written.
- **Power capacity** is the `PowerCapacity` among the power plant's modified values when it has one, and the table's figure for the plant's code otherwise.
- **The route.** A file whose event is `NavRouteClear`, or whose list is empty, is "no route". Otherwise the route is shown with the time it was plotted. Jumps left are counted from the current system's place in the route. When the current system is the last stop, none is left. When the player is not on the route, the view says the route was plotted from elsewhere and gives no jumps left.
- The length of a jump between two stops is worked out here, from the coordinates in the file.

What crosses into later cycles, pinned:

- **A slot's module and its engineering, as patched**: cycle 16 reads the starting blueprint, grade and progress of a slot from it, and cycle 19 gives a stored module the engineering its slot had.
- **The ship's cargo capacity**, with the time of the loadout line it came from: cycle 14.
- **The limits of the route's page** are constants here (`DefaultRouteStops` of 25, `MaxRouteStops` of 100), and **the most modules one call may ask the modified values of** (`MaxDetailedModules` of 10).

New warning kinds: the ship's figures are older than its modules; power draw is stale; a module's code is in no table; a route was plotted from elsewhere.

### The tool `ship_loadout`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `modules` | list of strings, at most `commander.MaxDetailedModules`, optional | Modules to show in full, each by its slot, its name or its kind, matched loosely. Their rows then also hold `modified_values`. Left out, every module is listed without them. |
| `engineering` | `any`, `engineered` or `not_engineered`; default `any` | Which modules to list. |

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `ship` | `type`, `type_code`, `name`, `ident`, `id` |
| `loadout_as_of` | When the game last wrote this ship's loadout. |
| `modules_changed_at` | Present when a module changed after that. The ship's figures below are then older than the modules listed. |
| `max_jump_range_ly` | The game's MAX figure: no cargo, and fuel for one jump only. |
| `unladen_mass_t`, `cargo_capacity_t`, `fuel_capacity_t`, `fuel_reserve_t` | As the game wrote them. |
| `power` | `capacity_mw`; `capacity_source`, `engineering` or `table`; `draw_mw`, the sum of the figures in the game's file, which gives one for each module its panel lists and does not say which are switched on; `draw_retracted_mw`, the same without weapon hardpoints; `draw_as_of`; `draw_is_stale` |
| `modules` | One row for each module: `slot`, `slot_kind`, `name`, `class`, `rating`, `mount`, `code`, `on`, `priority`, `power_mw`, `engineer`, `blueprint`, `grade`, `grade_progress_percent`, `experimental_effect`, `experimental_effect_code`, and `modified_values` when asked for |
| `cosmetic_slots_left_out` | How many cosmetic slots are not listed. |

- **A module is shown by its English name, class and rating from the table, with the game's code beside it.** A code the table does not know is shown as it is, with a warning.
- **`blueprint` is the journal's own name for the blueprint** (`FSD_LongRange`) in this cycle. Cycle 16 bundles the blueprint table and adds the English name.
- `experimental_effect` is the name the journal gives beside the code.
- **One helper in `statetools` finds the fitted modules a typed word means,** and cycle 16 reuses it. It tries, in this order and stops at the first that finds any: the slot of that name; the modules whose name in the table matches; the modules of the module group that the word names. So `frame shift drive` finds the ship's drive whatever the table calls that model of drive, and `pulse laser` finds every pulse laser fitted. A slot is compared in the normal form and must be equal. Names and groups are looked up loosely by `gamedata`'s own lookups: the one for a module's name, and `FindModuleGroup(name string) (g ModuleGroup, ok bool, suggestions []string)` for a typed name of a group, which this cycle adds and cycles 15 and 16 use. `statetools` imports no matcher.
- When the words in `modules` find more than `commander.MaxDetailedModules` modules between them, the answer is an error result that lists the slots found, so the model can name fewer.
- A typed name in `modules` that matches nothing gets the closest names back, in an error result, as in the searches.
- **The description says exactly what `max_jump_range_ly` is** and that no laden range is worked out; exactly what the two draw figures count, and that the game's file does not say which modules are switched on; that power draw is the figure the game last wrote, which it does when the right-hand modules panel is opened and a figure has changed; that `draw_is_stale` means a module changed after that, so the figure may be out of date; that when the journals read do not reach back to that time the file's modules are compared with those fitted, what `draw_is_stale` means then, and that false then does not rule out engineering, or a module fitted in a slot the file does not list, from before the journals read; that opening the panel makes the game write a new one if a figure changed; that the tool returns the ship's name and ident; and one example call.
- **Every sum is worked out in `commander`,** with the rest of the view: the two draw figures here, and the lengths in `plotted_route`. `statetools` adds nothing up.
- The largest answer is every slot of the largest ship without modified values, and separately `MaxDetailedModules` modules with twelve modified values each. Both must fit the budget.

### The tool `plotted_route`

Input: `limit` (1 to `commander.MaxRouteStops`, default `commander.DefaultRouteStops`) and `page` (from 0).

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `has_route` | False for no route or a cleared one. |
| `plotted_at` | The file's own time. |
| `destination` | The last stop. |
| `on_route` | Whether the player's system is on the route. |
| `jumps_left`, `distance_left_ly` | Present when on the route. |
| `scoopable_stops_left` | How many of the stops still ahead have a star a ship can scoop fuel from. |
| `stops` | One page of the stops still ahead, or of the whole route when the player is not on it: `system`, `star_class`, `star_kind`, `scoopable`, `jump_ly` |
| `stops_total`, `page`, `next_page` | As in the searches. |

The description says: that this is the route plotted in the game's galaxy map, read from the game's file, and not a route the server plans; that the star class is that of the arrival star; that a route can be from an earlier session, and is shown with when it was plotted; and one example call.

### Scenarios

The cycle adds these two sections to `docs/acceptance-questions.md`, after the last tool's section, with these words:

`ship_loadout`:

| Id | Question | What it exercises |
|---|---|---|
| SL1 | What engineering does my frame shift drive have, and how far through its grade is it? | A module in full; a roll applied after the game's last loadout |
| SL2 | Which of my modules are not engineered yet? | The engineering filter |
| SL3 | How much power do my modules draw, against what my power plant gives? | Power draw and capacity |
| SL4 | What is my ship's jump range? | The game's own figure, and how old it is |

`plotted_route`:

| Id | Question | What it exercises |
|---|---|---|
| PR1 | How many jumps are left on my plotted route, and which stars on it can I scoop fuel from? | Jumps left from the current system; star classes |

Only the tables above go in that file. The table below is for `internal/scenarios`. SL1 to SL4 share one folder, `loadout`; PR1 has the folder `route`. Every name in them is made up or a well-known public one.

The folder `loadout`: a login aboard a ship; a loadout line with twelve modules: a frame shift drive with `FSD_LongRange` at grade 4, progress 0.5 and the effect the journal names "Mass Manager"; eight other engineered modules; and three with no engineering, one of which is a stock power plant; then one roll on the drive that takes it to grade 5 at progress 0.2; then `ModulesInfo.json`, written after the roll.

The folder `route`: a login in Sol; a `NavRoute.json` of five stops that starts at Sol, with star classes `G`, `K`, `M`, `N` and `DA` in that order; then one jump to the second stop.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| SL1 | `modules` `["frame shift drive"]` | one row; its `blueprint` is `FSD_LongRange`, `grade` 5, `grade_progress_percent` 20, `experimental_effect` `Mass Manager`; it has `modified_values` | the answer has `modules` or `not_known` names the loadout; every row has a `slot` and a `code`; each `grade` present is 1 to 5 and each `grade_progress_percent` is 0 to 100 |
| SL2 | `engineering` `not_engineered` | exactly the three rows the folder leaves plain, and no row has a `blueprint` | no row has a `blueprint` |
| SL3 | `{}` | `power.capacity_mw` is the table's figure for the folder's plant; `power.capacity_source` is `table`; `power.draw_mw` is the sum the folder's file gives; `power.draw_is_stale` is false | `power` is present or `not_known` names it; when present, `capacity_mw` is above 0 and `draw_mw` is not below `draw_retracted_mw` |
| SL4 | `{}` | `max_jump_range_ly` is the loadout line's figure; `modules_changed_at` is present | `max_jump_range_ly` is above 0 or `not_known` names the loadout |
| PR1 | `{}` | `has_route` is true; `on_route` is true; `jumps_left` is 3; `scoopable_stops_left` is 1; the three `stops` are the folder's last three, in order, with `scoopable` true, false, false | `has_route` is a true or false value; when true, `stops_total` is above 0 and every stop has a `system` and a `star_class` |

SL1 is the case this cycle exists for: the answer must show grade 5 at 20 percent, which no line of the game's states as a loadout.

### `LICENSE` and `NOTICE`

- `LICENSE` is the Apache License, version 2.0, its standard text, unchanged.
- `NOTICE` names the project and credits EDDI, with its licence and repository, for the module names. It says that Elite Dangerous game data belongs to Frontier Developments and is not covered by the project's licence, and that the project is not affiliated with or endorsed by Frontier.
- **The copyright line names "the elite-mcp authors", not a person.**
- Cycles 15 and 16 add the credit for what they copy.

### `internal/livecheck`: live

- `TestLiveSymbols` has one subtest for each table and checks that every symbol of that kind in the real journals is in its table. In this cycle: `modules` (every item in a slot that is not cosmetic, in every loadout and module line), `power_plants` (every power plant code seen that has no engineered capacity) and `star_classes` (every `StarClass` in the journal and in `NavRoute.json`). Each logs a line and passes when `unknown` is 0. When it is not, the subtest also prints each code its table lacks, one on a line, and nothing else of the line the code stood on. This is the one exception to counts only, which the owner approved for game codes on 2026-12-05 (`docs/decisions.md`): a module code, a star class and the like are the game's own symbols, and no player types them. The line:

  ```
  live symbols modules: seen=212 unknown=0
  ```

- **`TestReplayLoadout`, the loadout replay.** It replays every journal file in order, through the state `commander` exports for this (cycle 12), so the rules under test are the ones the `Tracker` runs. A case is a loadout line the game wrote for a ship whose loadout the server already held. For every slot that is not cosmetic, whether it is in the game's line or held by the server, it compares the module's code; its blueprint, grade, progress and experimental effect; and each modified value, as numbers equal to within one part in a million. A slot that is filled in one and empty in the other is a mismatch. It does not compare health, ammunition, on or off, priority or the ship's figures. A slot or a field held as "not known" under the table above is not compared. The first loadout line seen for a ship is set aside: nothing was held. It passes when every case matches and there is at least one. It logs:

  ```
  replay loadout: cases=98 matched=98 set_aside=3 slots_compared=2420
  ```

  That line is what this comparison gave on 2026-12-05, when the rules above were run by hand over the build PC's journals: every loadout line matched. Those journals hold purchases, retrievals and rolls, and no sale, swap or store, so those three rules rest on their unit tests. On the same day, 100 modified values of rolls were compared by hand with the next loadout of the same module: all were equal, to the last digit.
- **The replay's comparison is itself tested, without a flag,** by the rule of cycle 12: the comparison is a function over a journal folder, and `TestReplayLoadoutLogic` hands it folders built with `journaltest`. Its subtests: `matching`; one for each thing compared, planted wrong, each of which must be reported (`wrong_code`, `wrong_blueprint`, `wrong_grade`, `wrong_progress`, `wrong_effect`, `wrong_modified_value`, `slot_filled_in_one_only`); and what is not compared or is set aside (`not_known_is_not_compared`, `cosmetic_slot_is_not_compared`, `first_loadout_of_a_ship_is_set_aside`). A comparison that looks at nothing cannot pass it. <!-- PROTECTED -->
- `livecheck`'s row needs no change.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else,** but for one exception the owner approved on 2026-12-05: a symbol check or a cross-check may print a game code its table lacks. <!-- PROTECTED -->
- **A replay mismatch is a bug in our rules until shown otherwise.** Fix it by changing a rule, with a hand-built fixture that shows the case. Never change what the replay compares, and never add a "not known" rule or a set-aside rule this plan does not name. A mismatch that cannot be explained stops the cycle for the owner, reported in counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **A fixture line leaves `BlueprintID` out, or carries the game's real id for that blueprint and grade** (EDDI's `DataDefinitions/Blueprint.cs` lists them). Never a made-up number: cycle 16 looks a blueprint up by its id before its name.
- **Compare blueprint names and slot names in the normal form.** A roll and a loadout can write one name in different capitals.
- **Module codes come wrapped on some lines.** A purchase and a retrieval write the code as `$int_…_name;`; a loadout and a roll write it plain. On the build PC all 42 purchases and all 7 retrievals are wrapped. Store and compare the normal form only, or every patched slot looks like another module.
- **A roll's `Module` and `Slot` name the current ship's module.** If the slot holds another code than the roll names, the loadout held is out of date; apply the roll and trust its code.
- **The stored-module list is not built here** (cycle 19). `StoredItem` on a purchase, and the store and retrieve lines, change the ship's slot in this cycle and nothing else.
- **An answer has two limits.** Without modified values, every slot of the largest ship; with them, at most `MaxDetailedModules` modules. Measure both in the budget test before the tool is finished.
- **The route file can hold hundreds of stops.** The answer is one page of them, with totals worked out over the whole route.
- **EDDI is read over the network while the table is built,** and never at run time. The data file is the copy; the manifest says what was read. Keep EDDI's licence notice in `NOTICE`.
- **Do not copy from FDevIDs, coriolis-data or EDSY.** The cross-check fetches them into memory and writes nothing.
- **The cross-check needs the network.** If a source cannot be reached, its Validation step could not run; that is not a reason to remove the check.
- **`LICENSE` must be the standard text.** Fetch it from `https://www.apache.org/licenses/LICENSE-2.0.txt`; do not type it.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:** the golden list of tools names eight; `app`'s test of the instructions holds a map of tools to words. Look for others before the first full test run.
- **Ship figures in a fixture are made up,** and so is the ship's name. Module codes, blueprint names and star classes are the game's own.
- **No test waits real time,** no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- The blueprint, effect, material and engineer tables (cycles 14 to 16). A blueprint is shown by the journal's name until cycle 16.
- The stored-module list and stored ships (cycle 19).
- A laden jump range, or any figure of a build the game does not state itself.
- A table of ship types.
- A route the server plans. The tool reads the game's own.
- `Cargo.json` (cycle 14).

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | Each table is whole: keys in normal form and unique, required columns filled, a manifest entry that names every column | `gamedata`: `TestTableIntegrity` with subtests `modules`, `power_plants`, `star_classes`; `TestManifestNamesOnlyAllowedSourcesForCopies` |
| 2 | A module code gives its name and group from the table, and its class, rating, mount and size by rule, with the row's own letters where it has them; an unknown code is "not found", not an error | `gamedata`: `TestModuleByCode` with subtests `core_internal`, `optional_internal`, `own_class_letters`, `hardpoint_with_mount_and_size`, `utility`, `hull_armour`, `no_rating_in_the_code`, `unknown_code` |
| 3 | A typed module name, and a typed name of a module group, are matched loosely, and an unknown one gets the closest names | `gamedata`: `TestFindModule` with subtests `exact`, `loose`, `unknown_gets_suggestions`; `TestFindModuleGroup` with the same three subtests |
| 4 | Every stock power plant has its capacity, the alias included; a star class gives its kind and whether it is scoopable; a slot name gives its kind | `gamedata`: `TestStockPowerCapacity`, `TestStarClass` with subtests `main_sequence`, `giant`, `white_dwarf`, `neutron_star`, `not_a_star`, `unknown`; `TestSlotKind` with one subtest for each kind and `unknown_slot_is_other` |
| 5 | The tables load once and only when first used | `gamedata`: `TestTablesLoadOnce`, `TestNothingLoadsBeforeFirstUse` |
| 6 | The new lines and the two side files decode, with an absent optional field tolerated: a loadout with no hull value, and a modified value given as text | `journal`: `TestDecodeTable` with the new subtests `Loadout_modules`, `EngineerCraft`, `ModuleBuy`, `ModuleSell`, `ModuleSwap`, `ModuleStore`, `MassModuleStore`, `ModuleRetrieve`; `TestOptionalFieldsMayBeAbsent` with the new subtests `loadout_without_a_hull_value`, `modified_value_as_text`; `TestModulesInfoFile`; `TestRouteFile` with subtests `route`, `cleared` |
| 7 | A loadout belongs to one ship: after a swap it is not known until the game writes it, and the earlier ship's is served again on a swap back | `commander`: `TestLoadoutBelongsToOneShip` with subtests `not_known_after_a_swap`, `known_after_the_new_loadout`, `kept_for_the_ship_left` |
| 8 | A roll is applied to its slot: every field set; a field left out is kept; a new blueprint clears the effect; an effect alone keeps the blueprint | `commander`: `TestEngineeringRollIsApplied` with subtests `all_fields`, `left_out_field_is_kept`, `new_blueprint_clears_the_effect`, `effect_alone` |
| 9 | Each module line patches the loadout, and what it cannot know is "not known" | `commander`: `TestModuleLinesPatchTheLoadout` with subtests `buy`, `buy_that_sells_the_old_module`, `buy_that_stores_the_old_module`, `sell`, `swap`, `swap_with_an_empty_slot`, `store`, `mass_store`, `retrieve`, `retrieve_that_swaps_out`; `TestWhatAPatchCannotKnow` with one subtest for each row of the table |
| 10 | The ship's figures are those of the last loadout line; after a patch the view says they are older and from when | `commander`: `TestShipFiguresAreNotRecomputed` with subtests `no_patch`, `after_a_roll_on_the_drive` |
| 11 | Power draw is fresh, stale after a roll, stale after a ship switch, and not stale after a loadout line alone; a file older than the journals held is judged by its modules, and a change that comparison cannot see is not called stale; capacity comes from the engineering when present, else from the table | `commander`: `TestPowerDraw` with subtests `fresh`, `stale_after_a_roll`, `stale_after_a_ship_switch`, `not_stale_after_a_loadout_line`, `same_ship_and_fit_older_than_the_journals_held`, `other_ship_or_fit_older_than_the_journals_held`, `module_changed_in_a_listed_slot`, `change_the_older_file_cannot_show_is_not_seen`, `file_absent`; `TestPowerCapacity` with subtests `engineered_plant`, `stock_plant`, `unknown_plant` |
| 12 | The route: on it, off it, at its end, cleared, absent | `commander`: `TestRoute` with subtests `on_the_route`, `plotted_from_elsewhere`, `at_the_last_stop`, `cleared`, `no_file`, `jump_lengths` |
| 13 | The loadout need is found only by a loadout line of the current ship, and the walk back finds it in an older file | `commander`: `TestNeeds/loadout_of_the_current_ship`, `TestWalkBack/loadout_after_an_on_foot_login` |
| 14 | `ship_loadout` maps a view to the specified output: every row by name, class and rating with its code; cosmetic slots counted and left out; modified values only for the modules asked; the engineering filter; an unknown code shown with a warning | `statetools`: `TestShipLoadoutBuildsOutput` with subtests `all_modules`, `asked_modules_have_modified_values`, `only_engineered`, `only_not_engineered`, `cosmetic_slots_are_counted`, `unknown_code_is_shown_with_a_warning`, `loadout_not_known`, `figures_older_than_modules`, `stale_power` |
| 15 | A fitted module is found by its slot, by its name and by its kind, in that order; a word that finds several gives them all; a name that matches nothing gets the closest names in an error result; more modules found than the limit is an error that lists their slots; more names than the limit are refused by the schema | `statetools`: `TestFindFittedModules` with subtests `by_slot`, `by_name`, `by_kind`, `slot_wins_over_name`, `several_of_one_kind`, `nothing_found`; `TestShipLoadoutUnknownModuleName`; `TestShipLoadoutTooManyModulesFound`; `TestSchemaComesFromDomain/ship_loadout` |
| 16 | `plotted_route` maps a view to the specified output, with its page | `statetools`: `TestPlottedRouteBuildsOutput` with subtests `on_the_route`, `plotted_from_elsewhere`, `no_route`, `second_page`; `TestSchemaComesFromDomain/plotted_route` |
| 17 | Both descriptions meet the rules; `ship_loadout` says what the jump range and the draw figures are and which names it returns; both examples are calls the tools accept; both largest answers fit the budget | `statetools`: `TestDescriptionRules/ship_loadout` and `/plotted_route`; `TestDescriptionNamesWhatLeavesThePC/ship_loadout`; `TestShipLoadoutDescriptionSaysWhatItsFiguresAre` with subtests `max_jump_range`, `draw_figures`, `power_panel`, where `power_panel` also holds the sentence on what the comparison of an older file cannot see; the golden schema file holds the same sentence in the text of `draw_is_stale`; `TestLargestAnswerFitsBudget/ship_loadout`, `/ship_loadout_detailed` and `/plotted_route`; `TestOnlyListedFieldsReachTheModel/ship_loadout` and `/plotted_route` |
| 18 | The star class table and `search` agree: every kind is one of `search`'s, and scoopable means the same in both | `app`: `TestStarClassesAgreeWithSearch` |
| 19 | SL1 to SL4 and PR1 pass their `Check`, and each `Check` fails on an answer that breaks it; the stored folders are what their builders write | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/SL1/` to `/SL4/` and `/PR1/`; `TestStoredJournalsMatchTheirBuilders`; `TestLiveChecksNeverCarryAValue` |
| 20 | In-process, on a fixed clock: the five scenarios pass and match their golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `SL1` to `SL4` and `PR1`, each (both), beside the twenty-seven earlier ones |
| 21 | Both schemas match their golden files; the golden list of tools names ten; both tools are read-only and not open-world; the instructions name both tools' kinds of question | `app`: `TestToolSchemasMatchGolden/ship_loadout`, `/plotted_route` and `/tool_list` (both); `TestToolAnnotations/ship_loadout` and `/plotted_route`; `TestInstructionsNameEveryTool`; `TestInstructionsRules`; `TestServerOffersExactlyTheQuestionedTools` (both); `TestEveryQuestionHasAScenario` |
| 22 | As a child process, each tool answers one scenario from its folder moved in time | `cmd/elite-mcp`: `TestProcess` with the new subtests `ship_loadout_answers` and `plotted_route_answers`, under both `newest` and `older` |
| 23 | Malformed input never panics | `journal`: `FuzzDecodeLine`, `FuzzModulesInfoFile`, `FuzzRouteFile`; `gamedata`: `FuzzModuleByCode` |
| 24 | The import rules hold | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 25 | Live: every module, stock power plant and star class in the real journals is in its table | `livecheck`: `TestLiveSymbols` with subtests `modules`, `power_plants`, `star_classes` |
| 26 | Live: every loadout the game wrote agrees with the one the server held | `livecheck`: `TestReplayLoadout` |
| 27 | Live, through the built program: SL1 to SL4 and PR1 each return without error and pass their `LiveCheck` | `cmd/elite-mcp`: `TestLiveState` with subtests `SL1` to `SL4` and `PR1`, beside those of cycle 12 |
| 28 | With the network: the module table agrees with FDevIDs, and the power plant table with coriolis-data and EDSY, but for the differences the manifest lists | `livecheck`: `TestCrossCheck` with subtests `modules`, `power_plants` |
| 29 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |
| 30 | The loadout replay's comparison can fail: it passes a matching folder, reports each planted mismatch, and leaves out only what its rules name | `livecheck`: `TestReplayLoadoutLogic` with subtests `matching`, `wrong_code`, `wrong_blueprint`, `wrong_grade`, `wrong_progress`, `wrong_effect`, `wrong_modified_value`, `slot_filled_in_one_only`, `not_known_is_not_compared`, `cosmetic_slot_is_not_compared`, `first_loadout_of_a_ship_is_set_aside` |

Suggested split, as a hint: the table pattern with the three tables, the licence files and the cross-check; then the decoders and side files; then the loadout rules with the replay (the hardest part; needs the strongest model); then the two tools with their scenarios, the docs and the process and live tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 19 to 22 read the real journal folder of this PC, read-only. Step 23 uses the network: three read-only fetches from raw.githubusercontent.com. No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A live step prints counts only, except that a symbol check or a cross-check also prints a game code its table lacks. If a live step fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- Step 24 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/gamedata -v`. The output has a `--- PASS:` line for every `gamedata` test named in criteria 1 to 5, including each subtest listed. There is no `--- FAIL` line.
7. Run `go test ./internal/journal/... -v`. The output has a `--- PASS:` line for every `journal` test named in criterion 6, including each subtest listed. There is no `--- FAIL` line.
8. Run `go test -count=1 ./internal/commander -v`. The output has a `--- PASS:` line for every `commander` test named in criteria 7 to 13, including each subtest listed. There is no `--- FAIL` line, and the time on the package's `ok` line is under 20 seconds.
9. Run `go test ./internal/statetools -v`. The output has a `--- PASS:` line for every `statetools` test named in criteria 14 to 17, including each subtest listed and each test or subtest whose name ends `/ship_loadout`, `/ship_loadout_detailed` or `/plotted_route`. There is no `--- FAIL` line.
10. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 18 to 21; under both `/newest` and `/older` for `TestScenarios/SL1`, `/SL2`, `/SL3`, `/SL4` and `/PR1` and for each of the twenty-seven earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/SL1/`, `/SL2/`, `/SL3/`, `/SL4/` and `TestChecks/PR1/`. There is no `--- FAIL` line.
11. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly seven lines, each starting with `A`: `schemas/ship_loadout.json`, `schemas/plotted_route.json`, and `scenarios/SL1.json`, `SL2.json`, `SL3.json`, `SL4.json` and `PR1.json`. No earlier tool's schema and no earlier scenario's golden output changed.
12. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test ./internal/livecheck -run 'Logic$' -v`. It needs no flag and reads no real journal. The output has a `--- PASS:` line for `TestReplayLoadoutLogic` and for each subtest named in criterion 30, and no `--- FAIL` line.
13. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/statetools ./internal/match`. Each of the five lines reports coverage of 85.0% of statements or more.
14. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
15. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzModulesInfoFile$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
16. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzRouteFile$' -fuzztime 20s`, then `go test ./internal/gamedata -run '^$' -fuzz '^FuzzModuleByCode$' -fuzztime 20s`. Each output has at least one line starting `fuzz: elapsed:`, ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` in either is a failure of this step.
17. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
18. Run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `ship_loadout_answers`, `plotted_route_answers` and one `…_answers` subtest for each of the eight earlier tools; and for `TestLiveStatePrintsNoValue`. There is no `--- FAIL` line.
19. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the five tests and for `TestLiveSymbols/modules`, `/power_plants` and `/star_classes`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. Each of the three lines that start `live symbols` has `unknown=0`, and the one for `modules` has `seen=` followed by a number above 0. Record every `live` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
20. Run `go test ./internal/livecheck -run '^TestReplayLoadout$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestReplayLoadout`, no `--- SKIP` line, and one line that starts `replay loadout:` in which `cases=` is followed by a number above 0 and `matched=` by the same number. Record that line in the results. If the test says the journal folder was not found, this step could not run; it has not failed.
21. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/SL1`, `/SL2`, `/SL3`, `/SL4`, `/PR1`, `/CS1`, `/CS2` and `/CS3`, and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took. If the output has the words `journal folder not found`, this step could not run; it has not failed.
22. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
23. Run `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`. Uses the network: three read-only fetches from raw.githubusercontent.com. The output has a `--- PASS:` line for `TestCrossCheck/modules` and `/power_plants`, and no `--- SKIP` line. The line that starts `cross-check modules:` has `compared=` followed by a number above 1000, `unknown=0`, and the same number after `differences=` as after `accepted=`. The line that starts `cross-check power_plants:` has `rows=42`, `compared=42` and `differences=0`. Record both lines in the results. If raw.githubusercontent.com cannot be reached, this step could not run; it has not failed.
24. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
25. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. No line names a file that ends in `.cs` or `.resx`. No line for a path outside `internal/gamedata/data/` names a file called `outfitting.csv`, `power_plant.json` or `eddb.js`: nothing fetched by the cross-check or read as a seed was left in the tree.
26. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
27. Run `grep -c "Apache License" LICENSE`, then `grep -c "Version 2.0, January 2004" LICENSE`. Each prints `1` or more. Then run `grep -c "EDDI" NOTICE`, `grep -c "Frontier" NOTICE` and `grep -c "the elite-mcp authors" NOTICE`. Each prints `1` or more. Then run `grep -c "6e73a37\|\"commit\"" internal/gamedata/data/manifest.json`. It prints `1` or more: the manifest names the commit it copied from.
28. Run `grep -c "ship_loadout\|plotted_route" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 1. Then run `grep -c "^| SL[1-4] |\|^| PR1 |" docs/acceptance-questions.md`. It prints `5`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `32`. Then run `grep -c "^### \`ship_loadout\` (built)\|^### \`plotted_route\` (built)" docs/features.md`. It prints `2`. Then run `grep -c "args -network" CLAUDE.md`. It prints `1` or more.
