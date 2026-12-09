# Cycle 16: The engineering plan — `engineering_plan`

**Promote:** yes — one more complete tool. Twelve of the thirteen earlier tools keep their schemas and their answers; `ship_loadout` gains one field, on purpose.

## Goal

Claude can answer "what am I missing to take my frame shift drive to grade 5 Increased Range with Mass Manager?" and "I want grade 5 Dirty Drive Tuning with Drag Drives on my thrusters and grade 5 Overcharged on my power plant. What do I need in all, and how many rolls?".

One tool answers both. A plan is a list of entries, passed with the call and never stored. For each entry the answer gives the rolls and materials of each grade; for the whole plan, each material's need, what the player holds, and the shortfall.

The cycle bundles the last two tables, blueprints and experimental effects, and adds the package that does the arithmetic, `internal/engineering`. Two replays judge them against the real journals: every roll the player ever made must have spent exactly what the table's recipe says, and must have raised the module's progress by the step the roll rule gives.

With the blueprint table in place, `ship_loadout` also shows each blueprint's English name.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 3.1 to 3.3 (where `engineering` sits and what it may know), 6 (the blueprint and effect rows, and the four checks), 7 (the planner), 10, 11 (with the table of what each replay compares) and 16.
- `docs/decisions.md`: "The reference tables: seven decisions" (decisions 1, 2, 4 and 6) and "The test with the game running" (one total with a note).
- `docs/research/reference-data-sources.md`: sections 4 (where the sources disagree), 5.B (blueprints), 5.C (experimental effects) and 5.G (rolls for a grade).
- `docs/research/live-game-test.md`, section 4: the roll rule checked against the game's screen, and the past rolls of the build PC.
- The code this cycle builds on: `internal/gamedata` (the pattern of a table; the module groups; the materials table and `MaterialCap`; the engineers and who works on what), `internal/commander` (the loadout as patched; the materials; the engineers; the state exported for a replay), `internal/statetools` (`ship_loadout`, and the helper that finds a fitted module from what the model typed), `internal/livecheck` (the two replays there).

## Builds on

Everything merged through cycle 15. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers thirteen tools and `docs/acceptance-questions.md` holds forty questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/gamedata` | Two tables: blueprints with their recipes by grade, and experimental effects with theirs. Lookup of a blueprint by what the journal writes and by a typed name; lookup of an effect. |
| `internal/engineering` | New. The rolls a grade takes at a rank; what an entry costs; what a plan needs in total; which engineer is assumed. Pure functions. |
| `internal/commander` | One question that returns the loadout, the materials and the engineers from one snapshot. `BlueprintID` may become an alias of `gamedata`'s blueprint id (see "`internal/gamedata`: the blueprint table"). |
| `internal/journal` | No new line. The roll's decoder changes only if the recipe replay needs it (see "Rules and traps"). |
| `internal/statetools` | The tool `engineering_plan`. The function that turns typed plan entries into resolved ones. `ship_loadout` gains `blueprint_name`. |
| `internal/scenarios` | Scenarios EP1 and EP2, with one hand-built folder. The `Check` of SL1 also asserts the new field. |
| `internal/app` | The server instructions name the tool. Tests and golden files. |
| `internal/livecheck` | The recipe replay and the roll replay; two subtests of the symbol check; two subtests of the cross-check. |
| `internal/archtest` | A row for `engineering`; `statetools` and `livecheck` gain it. |
| `cmd/elite-mcp` | Tests only. |
| `NOTICE` | The EDDI credit also names the blueprints; the EDEngineer credit also names the experimental effects. |
| `docs/acceptance-questions.md` | A section `engineering_plan` with EP1 and EP2. |
| `docs/features.md` | The status row for the engineering planner says what is built; a section for the tool. |
| `README.md` | The tool list gains the tool. |
| `CLAUDE.md` | The package layout gains `engineering`; the line for `gamedata` names the new tables; the commands section names the two replays. |

## Contracts

Cycles 17 and 19 are written against this section: cycle 17 reuses the form of a plan entry and what a plan needs; cycle 19 shows a stored module's blueprint by its English name. Where the code shows a name or shape to be wrong or awkward, change it, and say what changed and why in the pull request description.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/gamedata`: the blueprint table

It follows the pattern cycle 13 set, in every part.

**What EDDI holds,** read at the commit the earlier tables used, `6e73a37d5308cf8e65bd715f4b2edb5e5c0d34ea`, or a newer one. Measured on 2026-12-05:

- `DataDefinitions/BlueprintTemplate.cs`: 74 recipe families. 60 have a recipe for each of their grades, 282 grade rows in all. 14 have none: the 2026 blueprints, and a few decorative and pre-engineered ones.
- `DataDefinitions/Blueprint.cs`: 855 rows, one for each blueprint id the journal writes in `BlueprintID`. A row gives the id, a name that says the kind of module and the blueprint (`ChaffLauncherLightWeight1`), the recipe family (`MiscLightWeight`) and the grade.
- `DataDefinitions/Properties/Modifications.resx`: English names, 194 entries. It names a blueprint for each kind of module it goes on (`ChaffLauncherLightWeight` is "Light Weight Chaff Launcher", `FSDLongRange` is "Increased FSD Range"); nearly every such name in `Blueprint.cs` has an entry. It also names most families (`MiscLightWeight` is "Miscellaneous Light Weight"), and nine families that have ids have no entry under their own key. Two values end in white space; trim every name.

**What the table holds.** The shape of the data file is this cycle's choice. The facts:

| Fact | From |
|---|---|
| each recipe family, and its English name on each module group it fits | EDDI: the name it gives for that kind of module where it has one, else the family's name. Written by hand, and listed in the manifest, where EDDI has neither: see below |
| for each family and grade: the ingredients, each a material's symbol and a count | EDDI. A recipe names a material by EDDI's identifier, which is the English name run together (`SpecialisedLegacyFirmware`); it is turned into the journal's symbol (`legacyfirmware`) through EDDI's `Material.cs` |
| for each blueprint id: its family, its grade and its module group | EDDI for the first two; the module group written by hand, from the kind of module the row's name says |
| which module groups a family fits | follows from the rows above |
| the cost in Merc Coin of a grade | written by hand, for the 2026 blueprints only |
| unsure, with its reason | written by hand |

- **A journal blueprint is found by its id first, and by its name when the id is not in the table.** The journal writes a name with an underscore (`FSD_LongRange`) and EDDI without (`FSDLongRange`), so a name is compared in the normal form with its underscores taken out, in the one lookup function. A name is tried against the families and against the per-module names, because the sources disagree on which the journal writes where several kinds of module share a family (limpet controllers, life support, chaff and heat sink launchers share `Misc…`; the wake and warrant scanners share `Sensor…`). On the build PC all 20 blueprint ids seen were in EDDI's list with the right family and grade, and all 7 names seen were family names.
- **A blueprint's English name is the one for the module it is on.** `Blueprint.Name` is filled for the module group the lookup was made for: `BlueprintsFor` and `FindBlueprint` are given the group, and `BlueprintByJournal` knows it from the id. A blueprint found by the journal's name alone has its family's name.
- **The names EDDI lacks are written by hand and listed in the manifest.** On 2026-12-05 these had no entry under their own key. Three power distributor families are in EDDI's file under a key without the last `s` (`PowerDistributorPriorityEngine` is "Engine Focused Power Distributor", and the two like it); their names are taken from there. The families `MiscReinforced` and `MiscShielded` are named `Reinforced` and `Shielded`. `MiscChaffCapacity`, `MiscHeatSinkCapacity` and `MiscPointDefenseCapacity` are each named `Ammo Capacity`. `SensorFastScan` is named `Fast Scan`. Two per-module names have no entry either: `PointDefenceCapacity` is named `Point Defence Ammo Capacity` and `SensorSurfaceScannerFastScan` is named `Fast Surface Scanner`, after their neighbours "Chaff Ammo Capacity" and "Fast Cargo Scanner". The integrity test finds any other blueprint without a name on a group it fits; such a one is named after its neighbours and listed the same way.
- **A blueprint's own top grade** is its highest grade with a recipe. Most have five; a few have fewer.
- **The 2026 blueprints, about 19.** EDDI holds their ids and names and no recipe. A recipe and its Merc Coin cost are written by hand only where the `develop` branch of coriolis-data and EDSY give the same. Every such blueprint is marked unsure, in name and in recipe, and is filed under EDDI's name. <!-- PROTECTED -->
- **A grade with no agreed recipe has no row.** The lookup says so, and every answer that meets it says so. A recipe is never guessed. <!-- PROTECTED -->
- **Merc Coin is a cost of a grade, never a material.** It has no row in the materials table and is never compared with what the player holds. <!-- PROTECTED -->

```go
type Ingredient struct {
    Material string // the material's symbol, in the normal form
    Count    int
}

type BlueprintGrade struct {
    Grade       int
    Ingredients []Ingredient
    MercCoin    int // 0 for all but the 2026 blueprints
}

type Blueprint struct {
    Key    string           // the recipe family, as the table stores it
    Name   string           // English
    Groups []ModuleGroup    // the module groups it fits
    Grades []BlueprintGrade // those with an agreed recipe, lowest first
    Unsure string           // empty, or why the row is in doubt
}

// BlueprintByJournal finds the blueprint a roll or a loadout line names:
// by BlueprintID, and by BlueprintName when the id is not in the table.
// The id is the unsigned 64-bit blueprint id the journal decoder fills:
// a gamedata.BlueprintID, or a plain uint64 (see below).
func BlueprintByJournal(id BlueprintID, name string) (Blueprint, bool)

// FindBlueprint finds a blueprint of one module group from a typed name:
// its English name, matched loosely; the journal's name; or words of its
// English name that fit no other blueprint of the group.
func FindBlueprint(group ModuleGroup, name string) (b Blueprint, ok bool, suggestions []string)

func BlueprintsFor(group ModuleGroup) []Blueprint
```

- **The blueprint id has one type from the decoder to the table.** The merged code already holds it as `commander.BlueprintID`, a named unsigned 64-bit integer like every id of the project, decoded from the journal's `BlueprintID` never through a float, on a `Loadout` module's engineering and on an `EngineerCraft` line. `BlueprintByJournal` takes that same unsigned id, and the table's id column is read as one; no caller converts it to a signed integer. `gamedata` cannot import `commander`, so, as cycle 15 did for the engineer id, the natural form is a `gamedata.BlueprintID` (unsigned 64-bit) that `commander.BlueprintID` becomes an alias of; a plain unsigned 64-bit parameter also keeps one representation. The implementer chooses, and says which in the pull request.
- **A typed blueprint name is tried in two steps, within the module group.** First loosely against each blueprint's English name on that group and against the journal's names, as every table's lookup does. Then by its words. A name's words are its runs of letters and digits, without regard to capitals. The typed name fits a blueprint's name when the typed name, reduced to its letters and digits, is what some of the name's words give when they are kept in their order and run together. So `Increased Range` fits `Increased FSD Range`, `Overcharged` fits `Overcharged Power Plant`, `Lightweight` fits `Light Weight Chaff Launcher`, and `Enhanced Low Power` fits `Enhanced, Low Power Shields`. EDDI's names say the module, and write some words apart that the game writes as one; the game's own screens, and so the player and the model, give the short name. The second step is what makes the short name work. A blueprint is found only when the typed name fits exactly one name of the group. When it fits two, or none, nothing is found and the suggestions are every blueprint of the group: a group has few. `FindEffect` works the same way. On 2026-12-05 the two steps were run by hand over every module group of coriolis-data, typing the short name it shows for each blueprint, which is the game's: 177 of 180 were found and none found a wrong blueprint. The three not found are worded differently by EDDI (`Expanded Capacity` on a cargo rack, `Long Range` on an interdictor, `Reinforced` on thrusters) and get the group's list. <!-- PROTECTED -->
- **Integrity,** as the subtest `TestTableIntegrity/blueprints`: every ingredient is a material in the materials table; every family names module groups that exist; every blueprint id appears once; every blueprint has an English name on every group it fits; every grade is 1 to 5; only a row marked unsure has a Merc Coin cost.
- **Cross-check:** against coriolis-data `modifications/blueprints.json` on `master` (`https://raw.githubusercontent.com/EDCD/coriolis-data/master/modifications/blueprints.json`): for each entry, `fdname` and, under `grades`, a grade with `components`, a list of materials by English name with a count. On 2026-12-05 it held 80 names and 387 grade rows. For every name and grade there: the table finds the blueprint, and the recipe agrees or the manifest lists the difference with its reason. What the test must know, each found while this plan was written:
  - 60 of the 80 names are family names; 18 are per-module names of a shared family; two, `Scanner_LongRange` and `Scanner_WideAngle`, are in EDDI under neither, and the test maps them by hand to the `Sensor…` families.
  - Three recipes are wrong in coriolis-data, outvoted by three other sources: `Armour_Explosive` grade 3, `Misc_ChaffCapacity` grade 1 and `ShieldCellBank_Rapid` grade 4. The manifest lists them.
  - One material name there does not match the materials table: `Abnormal Compact Emissions Data`, which EDDI calls `Abnormal Compact Emission Data`. The test maps it. Compare names with the spaces at their ends removed.
  - One key differs from its own `fdname`. Read the `fdname`.
- The 2026 blueprints are compared with the `develop` branch of the same file, through a map of names the test holds by hand: the two sources name them differently.

### `internal/gamedata`: the experimental effects table

One row for each effect, about 91.

| Column | From |
|---|---|
| symbol, as the journal writes it (`special_fsd_heavy`), in the normal form | written by hand: coriolis-data and Spansh give the same symbols |
| English name | EDEngineer (MIT) |
| the module groups that take it | written by hand, from the same two sources; about 180 pairs |
| recipe: materials and counts | EDEngineer, `EDEngineer/Resources/Data/blueprints.json`: the entries with no `Grade` whose `Type` is a kind of ship module; `Name` is the effect, and `Ingredients` its recipe as `Name` and `Size`. A material is named in English there and is turned into its symbol through the materials table |
| unsure, with its reason | written by hand |

- An effect's symbol is its own for each kind of module: the kinetic effect of a shield generator and that of a shield booster are two rows.
- **Marked unsure:** Dazzle Shell and Drag Munitions, whose recipes the sources dispute; and the four effects no two sources give the same recipe for, which have a row and no recipe.
- An effect with no recipe is planned as one roll whose materials are not known, and the answer says so.

```go
type Effect struct {
    Symbol      string
    Name        string
    Groups      []ModuleGroup
    Ingredients []Ingredient // empty when no recipe is agreed
    Unsure      string
}

func EffectBySymbol(symbol string) (Effect, bool)
func FindEffect(group ModuleGroup, name string) (e Effect, ok bool, suggestions []string)
func EffectsFor(group ModuleGroup) []Effect
```

- **Integrity,** as the subtest `TestTableIntegrity/experimental_effects`: every ingredient is a material in the table; every effect names at least one module group that exists; a symbol appears once.
- **Cross-check:** against coriolis-data `modifications/specials.json` (`https://raw.githubusercontent.com/EDCD/coriolis-data/master/modifications/specials.json`; 91 entries on 2026-12-05, each with `edname` and `components`) for the recipes, and against the `specials` lists of `modifications/modules.json` for which kind of module takes which effect (22 kinds and 177 pairs on that day). The research found nine recipes there that both EDSY and EDEngineer contradict; the manifest lists each difference that is left. One material name in `specials.json` is misspelt, `Adaptive Encyptors Capture`; the test maps it.

### `internal/engineering`

New. It imports `gamedata` and nothing else of the project. It knows nothing of the journal, the `Tracker` or MCP: it is handed plain values and returns plain values. <!-- PROTECTED -->

**The roll rule.**

```go
const (
    MaxGrade          = 5
    MaxPlanEntries    = 15    // lower it if the largest answer does not fit the budget
    ProgressTolerance = 0.005 // see RollsLeft
)

// RollsForGrade returns how many rolls take a grade from nothing to
// finished at a rank with the engineer: 5 − rank + grade. ok is false when
// the grade is above the rank: the engineer does not offer it yet.
func RollsForGrade(rank, grade int) (rolls int, ok bool)

// RollStep returns the rise in progress of one roll: 1 / RollsForGrade.
func RollStep(rank, grade int) (step float64, ok bool)

// RollsLeft returns how many more rolls finish a grade that stands at
// progress (0 to 1): the least n with progress + n × step at or above
// 1 − ProgressTolerance.
func RollsLeft(rank, grade int, progress float64) (rolls int, ok bool)
```

- **Rolls are 5 − rank + grade.** Rank 5 finishes grade 1 in one roll and grade 5 in five. <!-- PROTECTED -->
- **Why a tolerance.** Measured on the build PC on 2026-12-05, over 132 rolls: 102 raised the progress by the step to within a millionth. The others were on grades of three rolls, where the game wrote 0.3325 to 0.3333 after the first roll, 0.665 to 0.6667 after the second and 1 after the third. No roll was more than 0.002 from the rule. The journal writes progress with six decimals. So a count of rolls left must not use a plain ceiling: 0.665 with a step of a third is one roll from done, not two.
- **A known limit of the tolerance.** Every progress the rule can produce is at least a sixtieth from a boundary, so the count is exact for a module rolled since August 2024. Before then a roll gave a random rise, and a module left part-way through a grade from that time can hold any progress. When that progress is within the tolerance below a boundary, the count is one roll short. This is accepted.
- **A grade above the player's rank is counted at the lowest rank that allows it,** which is the grade's own number, so five rolls; and the entry says the rank must rise first. Nothing says how many rolls that takes: how fast a rank rises is not known. <!-- PROTECTED -->
- **One total, the full path:** every grade finished before the next is started. When any grade in a plan takes four or five rolls, the result says the note applies: the game may let the player move up one roll early on such a grade. <!-- PROTECTED -->

**An entry, resolved.** `statetools` turns what the model typed into this, through `gamedata`; `engineering` does no name matching.

```go
type Entry struct {
    Label       string
    Group       gamedata.ModuleGroup
    Blueprint   gamedata.Blueprint
    TargetGrade int
    Effect      *gamedata.Effect   // nil: none asked for
    Engineer    *gamedata.Engineer // nil: assume one
    Fitted      *Fitted            // nil: a kind of module, not one fitted
}

// Fitted is the module's engineering as the server holds it.
type Fitted struct {
    Slot         string
    BlueprintKey string  // empty: not engineered
    Grade        int
    Progress     float64 // 0 to 1
    EffectSymbol string
    EffectKnown  bool // false after a retrieval from storage: the blueprint is known and the effect is not (cycle 13)
    Known        bool // false when the slot's engineering is "not known"
}

// Standing is the player's standing with one engineer.
type Standing struct {
    Unlocked bool
    Rank     int
}

func Plan(entries []Entry, standings map[gamedata.EngineerID]Standing, holdings map[string]int) Result
func Needs(entries []Entry, standings map[gamedata.EngineerID]Standing) map[string]int // by material symbol
```

The standings are keyed by `gamedata.EngineerID`, the project's one type for an engineer's id (`commander.EngineerID` is an alias of it, as merged in cycle 15), so `Entry.Engineer.ID`, each offer's engineer id and the ids `statetools` copies from the engineers view look up the map with no conversion. It is a `gamedata` type and a plain value, so `engineering` still takes no type of `commander`.

`Needs` is the part of `Plan` that says how many of each material the entries take. Cycle 17 calls it to leave a plan's needs alone.

**Where an entry starts.**

| The fitted module | The entry starts at |
|---|---|
| has the entry's blueprint | its grade and its progress |
| has another blueprint, or none | grade 1 with no progress. With another blueprint, the result says that the engineering in place is replaced |
| has engineering that is "not known" (cycle 13) | grade 1 with no progress, and the result says the count is from nothing because the game has not written the module's engineering yet |
| is not given: the entry names a kind of module | grade 1 with no progress |

- A module already at the target grade with full progress, or above it, takes no rolls, and the entry says so.
- **When the fitted module's effect is not known,** which is the state after a retrieval from storage until the next loadout line, an effect the entry asks for is counted as one roll, the answer does not say whether it is already applied, and a note says the game has not yet written which effect the module has.
- The start grade takes `RollsLeft`; each later grade up to the target takes `RollsForGrade`.
- **Each roll of a grade spends that grade's recipe once.**
- **A target grade above the blueprint's own top grade is an error,** which names the top grade.

**The experimental effect.**

- **An effect is one roll, with its own recipe.** <!-- PROTECTED -->
- When the fitted module already has the effect and keeps its blueprint, the effect takes no roll, and the entry says it is already applied.
- When the entry replaces the blueprint, the effect is counted: a new blueprint clears it.

**Which engineer.**

- **The engineer the entry names.** If that engineer does not work on the module group, or not to the target grade, that is an error which names the engineers who do.
- **Otherwise the highest-ranked unlocked engineer who offers the module group to the target grade;** between two of one rank, the first by name. The entry says the engineer was assumed. <!-- PROTECTED -->
- **When none of them is unlocked,** the entry is still planned: every grade is counted at the lowest rank that allows it, and the entry lists the engineers who offer it, as what is still to unlock.
- "Offers to the target grade" is `gamedata.OffersFor` of cycle 15.

**The totals.**

- For each material any entry needs: the need, summed over the entries; what the player holds; the shortfall, which is the need less the holding and never below zero; the cap; whether the need is above the cap; and which entries use it.
- **A need above the cap is said, not refused:** the player cannot hold that many at once and must gather and spend in parts.
- A material with no cap, because its grade is in doubt, has none in the result.
- A grade or an effect with no agreed recipe adds nothing to a need. The result lists each one, so the answer can say the totals leave it out.
- The Merc Coin of the grades planned is summed on its own.
- Every blueprint, effect and engineer pair marked unsure that the plan used is in the result, with its reason.
- `Plan` and `Needs` change none of their arguments, and give the same result for the same arguments.

Errors are typed and carry data: which entry, which field, and the names to choose from. `statetools` owns the words.

### `internal/commander`: one snapshot for a plan

```go
func (t *Tracker) EngineeringInputs(ctx context.Context) (EngineeringInputsView, error)
```

- **The loadout, the materials and the engineers come from one snapshot,** through the one function every question runs, so the three cannot be from different moments. <!-- PROTECTED -->
- Its needs are those of the three questions it joins. No new need.
- Each part says whether it is known, as in its own view.
- No rule of state changes in this cycle. Making `BlueprintID` an alias of `gamedata`'s blueprint id, as `EngineerID` became in cycle 15, changes a type declaration, not a rule of state, and is allowed.

### `internal/statetools`: resolving an entry

One function turns the entries the model typed into `engineering.Entry` values. `engineering_plan` uses it now and `material_trade` uses it in cycle 17.

- **A fitted module is found by the helper `ship_loadout` uses** (cycle 13): by its slot, by the module's name, then by its module group. "Frame shift drive" finds the one drive, whatever its name in the table.
- When more than one fitted module matches, that is an error which lists their slots.
- The module group of the entry is the fitted module's, or the one `module_kind` names.
- The blueprint and the effect are looked up within that group, and the engineer by name; an unknown engineer gets the closest names; an unknown blueprint or effect, and one that exists only for another group, gets every blueprint or effect this group takes.
- An on-foot engineer is refused: they do not work on ships.

### The tool `engineering_plan`

Input: `entries`, a list of 1 to `engineering.MaxPlanEntries`. Each entry:

| Property | Type | Meaning |
|---|---|---|
| `blueprint` | string, required | The blueprint, by its English name, matched loosely; by words of that name that fit no other blueprint of the module (`Increased Range` for `Increased FSD Range`); or by the journal's name. |
| `target_grade` | 1 to `engineering.MaxGrade`, required | The grade to reach, finished. |
| `fitted_module` | string | A module fitted to the current ship, by its slot, its name or its kind. The plan then starts from the engineering it has. |
| `module_kind` | string | A kind of module, for one that is not fitted. The plan then starts from nothing. |
| `experimental_effect` | string, optional | The effect to apply, by name. |
| `engineer` | string, optional | The engineer to use. Left out, one is assumed. |
| `label` | string, at most 40 characters, optional | A name for the entry in the answer. |

Exactly one of `fitted_module` and `module_kind` is given.

`toolkit.Prop` can say the most items of a list today. It cannot say the least items, nor the most characters of a string. So that a call has at least one entry, and that a label has at most 40 characters, is either added to `toolkit` or checked in the handler, which answers with an error result. The property's description states the limit either way.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `entries` | One for each entry, in order: `label`, `module`, `slot` when fitted, `blueprint`, `target_grade`, `engineer`, `engineer_assumed`, `engineer_unlocked`, `engineer_rank`, `engineers_who_offer_it` when none is unlocked, `starts_at` (`grade`, `progress_percent`, and `from`, which is `loadout` or `nothing`), `grades`, `experimental_effect`, `rolls`, and `notes` |
| an entry's `grades` | One for each grade still to do: `grade`, `rolls`, `rank_must_rise_first`, `materials` (each `name` and `count`, for all the rolls of the grade), `merc_coin` when there is a cost, `recipe_not_known` when there is no agreed recipe |
| an entry's `experimental_effect` | `name`, `rolls` (1 or 0), `already_applied`, `materials`, `recipe_not_known` |
| `materials` | One row for each material the plan needs, the largest shortfall first: `name`, `symbol`, `category`, `grade`, `need`, `held`, `shortfall`, `cap`, `need_above_cap`, `used_by` (the labels) |
| `rolls_total` | Every roll of every entry, effects included. |
| `merc_coin_total` | Present when above zero. |
| `kinds_short` | How many materials have a shortfall. |
| `holdings_as_of`, `changes_since_list` | As in `materials`. |
| `early_move_note` | Present when a grade in the plan takes four or five rolls. |

- An entry with no `label` is labelled by its place and its module.
- **When an entry names a fitted module and the loadout is not known, the answer has no `entries` and no totals, and `not_known` names the loadout** with the way to make the game write it. It is not an error.
- When the materials are not known, the plan is given with needs only, and `not_known` names the holdings.
- When the engineers are not known, every entry is planned as if none were unlocked, and `not_known` names the player's progress with them.
- Every row marked unsure that the plan used becomes a warning with its reason.
- **The description says:** what the tool works out; that the plan is passed with each call and nothing is stored; that it reads the ship's loadout, the materials and the ranks with engineers from the game's journal files, and recipes from a table bundled with the server; that rolls for a grade are 5 − rank + grade, counted as the full path, and that the game may allow moving up a roll early; that an engineer is assumed when none is named, and which; that a grade above the player's rank is counted at the lowest rank that allows it; that Merc Coin is shown and not compared with anything the player holds, because the server cannot read it; that it plans ship modules only; and one example call.
- **The largest answer** is `MaxPlanEntries` entries, each from nothing to grade 5 with an effect, on fifteen different blueprints, with every name at its longest. It must fit the budget. If it does not, lower `MaxPlanEntries`; do not drop a field.

### `ship_loadout` gains the English name of a blueprint

- Each module row that has a `blueprint` also has `blueprint_name`, the table's English name, found with `BlueprintByJournal`. `blueprint` stays the journal's own name.
- A blueprint that is in no table has no `blueprint_name`, and the answer carries a warning.
- The description says which is which.
- **This changes that tool's golden schema and the golden output of SL1, SL3 and SL4,** whose answers hold an engineered module. SL2 lists only modules that are not engineered and does not change.

### Scenarios

The cycle adds this section to `docs/acceptance-questions.md`, after the last tool's section, with these words:

`engineering_plan`:

| Id | Question | What it exercises |
|---|---|---|
| EP1 | What am I missing to take my frame shift drive to grade 5 Increased Range with Mass Manager? | One entry; a start from a half-finished grade; an effect; the shortfall |
| EP2 | I want grade 5 Dirty Drive Tuning with Drag Drives on my thrusters and grade 5 Overcharged on my power plant. What do I need in all, and how many rolls? | Two entries; totals over a plan; an engineer assumed for each |

Only the table above goes in that file. The table below is for `internal/scenarios`. Both share one folder, `plan`.

The folder: a login aboard a ship. An engineer list with Felicity Farseer, Professor Palin and Hera Tani, each `Unlocked` at rank 5. A materials list that holds three kinds of material only. A loadout line with a frame shift drive that has `FSD_LongRange` at grade 3 with progress 0.333333 and no effect, thrusters and a power plant with no engineering, and five other modules. Module codes, blueprint names and engineers are the game's own; every count is made up.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| EP1 | one entry: `blueprint` `Increased Range`, `target_grade` 5, `fitted_module` `frame shift drive`, `experimental_effect` `Mass Manager` | one entry; `engineer` is `Felicity Farseer` and `engineer_assumed` is true; `starts_at.grade` is 3 and `starts_at.from` is `loadout`; `grades` has three rows, with `rolls` 2, 4 and 5; the effect has `rolls` 1; `rolls_total` is 12; at least one row of `materials` has a `shortfall` above 0; in every row `shortfall` is `need` less `held`, or 0 when that is below 0 | `entries` is present, or `not_known` names the loadout; `rolls_total` is not below 0; in every row of `materials`, `shortfall` is not below 0 and not above `need` |
| EP2 | two entries: `Dirty Drive Tuning` to 5 on `thrusters` with `Drag Drives`; `Overcharged` to 5 on `power plant` | two entries; the first has `engineer` `Professor Palin`, the second `Hera Tani`; each has five `grades` rows with `rolls` 1, 2, 3, 4 and 5; `rolls_total` is 31; `kinds_short` is above 0; `early_move_note` is present | `entries` has two rows, or `not_known` names the loadout; `rolls_total` is not below 0; in every row of `materials`, `shortfall` is not below 0 and not above `need` |

EP1 is the half-finished grade: one of grade 3's three rolls is done, so two are left, then four and five, then one for the effect.

The `Check` of SL1 gains one assertion: `blueprint_name` is `Increased FSD Range`, which is EDDI's name for `FSD_LongRange`, compared without regard to capitals.

The calls type the short names a player uses, `Increased Range` and `Overcharged`, on purpose: EDDI's names are `Increased FSD Range` and `Overcharged Power Plant`, and the scenarios prove that the lookup by words finds them. `Dirty Drive Tuning` is EDDI's name as it stands.

### `internal/livecheck`: live

- `TestLiveSymbols/blueprints`: every blueprint in the real journals, in a roll or a loadout, is found by `BlueprintByJournal`. `TestLiveSymbols/experimental_effects`: every effect symbol there is in the table. Each logs a line of the form cycle 13 set and passes when `unknown` is 0.
- **`TestReplayRecipes`, the recipe replay.** It replays every journal file in order. A case is an engineering roll. For a roll of a blueprint: the materials and counts it spent equal the table's recipe for its blueprint and grade. For a roll that applies an effect: they equal the effect's recipe. The whole list is compared; nothing is left out. A roll of a grade, or of an effect, that the table has no agreed recipe for is set aside. It passes when every case matches and there is at least one. It logs:

  ```
  replay recipes: cases=147 matched=147 set_aside=0 blueprint_rolls=132 effect_rolls=15
  ```

- **`TestReplayRolls`, the roll replay.** It replays every journal file in order, through the state `commander` exports for a replay. A case is a roll of a blueprint on a module whose engineering the server held just before it. The progress expected is the progress held just before, or nothing when the roll starts a new grade or a new blueprint, plus `engineering.RollStep` for the rank the player had with that engineer just before the roll, and never above 1. The case matches when the roll's progress is within `engineering.ProgressTolerance` of it. Set aside, and nothing else: a roll that applies an effect; a roll on a grade that was already full; a roll on a slot whose engineering was "not known"; a roll with an engineer whose rank was not held. It passes when every case matches and there is at least one. It logs:

  ```
  replay rolls: cases=132 matched=132 set_aside=15
  ```

  The step it uses is `engineering`'s own function, so the rule under test is the planner's.
- **Each replay's comparison is itself tested, without a flag,** by the rule of cycle 12: the comparison is a function over a journal folder, and a test named for it with `Logic` at the end hands it folders built with `journaltest`. `TestReplayRecipesLogic` has the subtests `matching_blueprint_roll`, `matching_effect_roll`, `wrong_material`, `wrong_count` and `no_agreed_recipe_is_set_aside`. `TestReplayRollsLogic` has `matching`, `wrong_rise`, `effect_roll_is_set_aside`, `full_grade_is_set_aside`, `not_known_slot_is_set_aside` and `rank_not_held_is_set_aside`. Each planted mismatch must be reported, and each set-aside case counted as set aside and not as a match. A comparison that looks at nothing cannot pass. <!-- PROTECTED -->
- `TestCrossCheck/blueprints` and `TestCrossCheck/experimental_effects`, with the network, as specified above.
- `livecheck`'s row gains `engineering`.

### `internal/archtest` table

New row:

| Package | Project imports | Third-party | `net/http` |
|---|---|---|---|
| `internal/engineering` | `internal/gamedata` | none | no |

Changed, each as `docs/plan-milestone-2.md`, section 3.5, decided: `internal/statetools` gains `internal/engineering`; `internal/livecheck` gains `internal/engineering`. `internal/app` gains it only if a file there uses it.

`engineering` and `commander` do not import each other.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else,** but for one exception the owner approved on 2026-12-05: a symbol check or a cross-check may print a game code its table lacks. <!-- PROTECTED -->
- **A replay mismatch is a bug in our rules or our table until shown otherwise.** Fix it by changing a rule or a row, with a hand-built fixture or a source that shows the case. Never change what a replay compares, never widen `ProgressTolerance`, and never add a set-aside rule this plan does not name. A mismatch that cannot be explained stops the cycle for the owner, reported in counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **`statetools` does no arithmetic.** It resolves names, calls `engineering` and words the result. A sum, a count of rolls or a shortfall worked out in `statetools` is a defect.
- **`engineering` takes no type of `commander`.** `statetools` copies the three parts of the view into plain values.
- **EDDI's material identifiers are not journal symbols.** Compared as text, the recipes disagree with 95 of the 132 real rolls; resolved through `Material.cs`, they agree with all 132.
- **The recipe replay needs a roll and what it spent together.** One journal line gives two events: the module's (cycle 13) and the materials' (cycle 14). If the replay cannot pair them with certainty, make the decoder say which roll a spend belongs to. Do not pair them by time.
- **A roll that applies an effect leaves grade and progress as they were.** It is told by the line's `ApplyExperimentalEffect` field, which cycle 13 keeps.
- **Copied material comes only from EDDI and EDEngineer.** coriolis-data, EDSY, Spansh and the wiki are read to check a value and to learn a fact that two of them agree on. No file, table or wording is copied, and a cross-check writes nothing into the repository.
- **The cross-check needs the network.** If a source cannot be reached, its Validation step could not run; that is not a reason to remove the check.
- **The 2026 blueprints may be filed under names the journal never writes.** The owner accepted this. They are marked unsure, and the first real line corrects them.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:** the golden schema of `ship_loadout` and the golden outputs of SL1, SL3 and SL4; the test that only listed fields reach the model, for `ship_loadout`; the golden list of tools, which names thirteen; `app`'s test of the instructions; the fixed lists of subtests of the symbol check, the cross-check and the integrity test; the `archtest` table. Look for others before the first full test run.
- **Fixture blueprints, effects, materials and engineers are the game's own names; every count, grade and rank is made up.**
- **A fixture line gives a blueprint its real `BlueprintID`, from the table, or leaves the key out.** `BlueprintByJournal` looks at the id first, so a made-up id that is another blueprint's would win over the name. This holds for the folders of earlier cycles too: correct any that carry a made-up id.
- **No test waits real time,** no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- The material trader (cycle 17). This cycle reports a shortfall and proposes no trade.
- Suits and hand weapons, and the on-foot engineers' upgrades.
- Modified values after a roll, or any figure of the module that results. No module figures are bundled.
- The least path: moving up as early as the game allows. One total, with the note.
- How many rolls raise a rank.
- How many Merc Coin the player has.
- Synthesis and technology broker recipes.
- Storing a plan, or a wish list kept between calls.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | Both tables are whole: every ingredient is a material in the table, every module group exists, every blueprint id and effect symbol appears once, a Merc Coin cost sits only on a row marked unsure, and each manifest entry names every column | `gamedata`: `TestTableIntegrity/blueprints` and `/experimental_effects` |
| 2 | A journal blueprint is found by its id, and by its name when the id is unknown, whatever its capitals and underscores, as a family name or as a per-module name; the id wins over the name | `gamedata`: `TestBlueprintByJournal` with subtests `by_id`, `by_name_with_underscore`, `by_name_in_other_capitals`, `per_module_name_finds_the_shared_family`, `id_wins_over_name`, `unknown` |
| 3 | A typed blueprint is found within a module group, by its English name loosely, by words that fit one name of the group only, or by the journal's name; words that fit two names, a blueprint that exists only for another group, and an unknown one, get this group's blueprints | `gamedata`: `TestFindBlueprint` with subtests `exact`, `loose`, `journal_name`, `words_of_one_name`, `two_words_typed_as_one`, `punctuation_in_the_name`, `words_that_fit_two_names`, `name_is_the_one_for_the_group`, `hand_written_name`, `only_for_another_group`, `unknown_gets_suggestions` |
| 4 | A recipe is given for each grade that has one; a grade with no agreed recipe has none and says so; a Merc Coin cost is a number beside the ingredients | `gamedata`: `TestBlueprintRecipe` with subtests `every_grade`, `grade_with_no_agreed_recipe`, `merc_coin_cost`, `top_grade_below_five` |
| 5 | An effect is found by its symbol and by a typed name within a module group; an effect of another group and an unknown one get this group's effects; an effect with no agreed recipe has none; the rows in doubt are marked | `gamedata`: `TestExperimentalEffect` with subtests `by_symbol`, `find_in_group`, `find_by_words_in_group`, `only_for_another_group`, `unknown_gets_suggestions`, `no_agreed_recipe`; `TestUnsureBlueprintsAndEffectsAreMarked` |
| 6 | Rolls for a grade are 5 − rank + grade, for every rank and grade; a grade above the rank is not offered | `engineering`: `TestRollsForGrade` with one subtest for each rank from 1 to 5 and `grade_above_the_rank` |
| 7 | Rolls left are counted from the progress, within the tolerance: from nothing; one of three done; two of three done at 0.665; progress made at a lower rank; full; one step short of full | `engineering`: `TestRollsLeft` with subtests `from_nothing`, `one_of_three_done`, `two_of_three_done_at_0_665`, `progress_made_at_a_lower_rank`, `full`, `one_step_short` |
| 8 | An entry starts where the table says, in each of its rows, and one at or above its target takes no rolls | `engineering`: `TestWhereAnEntryStarts` with subtests `same_blueprint`, `another_blueprint_is_replaced`, `not_engineered`, `engineering_not_known`, `a_kind_of_module`, `already_at_the_target`, `above_the_target` |
| 9 | A grade above the rank is counted at the lowest rank that allows it, and says the rank must rise; a target above the blueprint's top grade is an error that names it | `engineering`: `TestGradeAboveTheRank` with subtests `counted_at_the_lowest_rank`, `says_the_rank_must_rise`; `TestTargetAboveTheTopGrade` |
| 10 | The effect is one roll with its own recipe; none when already applied; counted again when the blueprint is replaced; one roll with no materials when its recipe is not agreed | `engineering`: `TestExperimentalEffectIsOneRoll` with subtests `added`, `already_applied`, `counted_again_after_a_new_blueprint`, `no_agreed_recipe`, `effect_not_known` |
| 11 | Which engineer: the one named; else the highest-ranked unlocked one who offers the grade, the first by name between equals; with none unlocked the entry is planned and lists who offers it; a named engineer who does not offer it is an error that names those who do | `engineering`: `TestWhichEngineer` with subtests `named`, `highest_ranked_unlocked`, `tie_goes_by_name`, `none_unlocked`, `named_engineer_does_not_offer_the_grade`, `named_engineer_does_not_work_on_the_module` |
| 12 | The totals: need, held and shortfall; a material two entries share; a need above the cap; a material with no cap; a material held at zero; Merc Coin summed apart; a grade with no recipe left out and listed | `engineering`: `TestPlanTotals` with subtests `need_held_shortfall`, `shared_by_two_entries`, `need_above_the_cap`, `material_with_no_cap`, `held_at_zero`, `merc_coin_is_summed_apart`, `grade_with_no_recipe_is_listed` |
| 13 | The note applies when a grade takes four or five rolls and not otherwise; every row in doubt that was used is in the result; `Needs` gives the same needs as `Plan`; neither changes its arguments | `engineering`: `TestEarlyMoveNote` with subtests `applies`, `does_not_apply`; `TestRowsInDoubtAreReported`; `TestNeedsAgreesWithPlan`; `TestPlanChangesNoArgument` |
| 14 | The loadout, the materials and the engineers come from one snapshot, each saying whether it is known | `commander`: `TestEngineeringInputsComeFromOneSnapshot` with subtests `all_three_parts`, `loadout_not_known`, `no_engineer_list` |
| 15 | Typed entries are resolved: a fitted module by slot, by name and by kind; two fitted modules that match are an error with their slots; a kind of module; neither or both given is an error; each unknown or misplaced name gets the right names back; an on-foot engineer is refused | `statetools`: `TestResolvePlanEntries` with subtests `fitted_by_slot`, `fitted_by_name`, `fitted_by_kind`, `two_fitted_modules_match`, `a_kind_of_module`, `neither_given`, `both_given`, `unknown_blueprint`, `blueprint_of_another_group`, `unknown_effect`, `effect_of_another_group`, `unknown_engineer`, `on_foot_engineer` |
| 16 | `engineering_plan` maps a result to the specified output | `statetools`: `TestEngineeringPlanBuildsOutput` with subtests `one_entry`, `several_entries`, `effect`, `effect_already_applied`, `effect_not_known`, `engineer_assumed`, `none_unlocked`, `rank_must_rise_first`, `need_above_cap`, `merc_coin`, `row_in_doubt`, `grade_with_no_recipe`, `early_move_note`, `loadout_not_known`, `materials_not_known`, `engineers_not_known`, `labels` |
| 17 | Each typed error has its text, which names the entry; the schema's limits are the domain's | `statetools`: `TestEngineeringPlanErrorWording` with one subtest for each kind of error; `TestSchemaComesFromDomain/engineering_plan` |
| 18 | The description meets the rules, says how the tool counts, and its example is a call the tool accepts; the largest answer fits the budget; only listed fields reach the model | `statetools`: `TestDescriptionRules/engineering_plan`; `TestEngineeringPlanDescriptionSaysHowItCounts` with subtests `rolls_rule`, `full_path_and_note`, `engineer_assumed`, `grade_above_rank`, `nothing_is_stored`, `merc_coin`, `ship_modules_only`; `TestLargestAnswerFitsBudget/engineering_plan`; `TestOnlyListedFieldsReachTheModel/engineering_plan` |
| 19 | `ship_loadout` shows a blueprint's English name beside the journal's; a blueprint in no table has none, with a warning; its description says which is which | `statetools`: `TestShipLoadoutBuildsOutput` with the new subtests `blueprint_has_its_english_name`, `blueprint_in_no_table`; `TestDescriptionRules/ship_loadout`; `TestOnlyListedFieldsReachTheModel/ship_loadout` |
| 20 | EP1 and EP2 pass their `Check`, and each `Check` fails on an answer that breaks it; SL1's `Check` asserts the English name; the stored folders are what their builders write | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/EP1/`, `/EP2/` and `/SL1/`; `TestStoredJournalsMatchTheirBuilders`; `TestLiveChecksNeverCarryAValue` |
| 21 | In-process, on a fixed clock: the two scenarios pass and match their golden output; every earlier scenario still passes, and all but SL1, SL3 and SL4 keep their golden output unchanged | `app`: `TestScenarios` with subtests `EP1` and `EP2`, each (both), beside the forty earlier ones |
| 22 | The schema matches its golden file, and so does the changed one of `ship_loadout`; the golden list of tools names fourteen; the tool is read-only and not open-world; the instructions name the tool's kind of question | `app`: `TestToolSchemasMatchGolden/engineering_plan`, `/ship_loadout` and `/tool_list` (both); `TestToolAnnotations/engineering_plan`; `TestInstructionsNameEveryTool`; `TestInstructionsRules`; `TestServerOffersExactlyTheQuestionedTools` (both); `TestEveryQuestionHasAScenario` |
| 23 | As a child process, the tool answers one scenario from its folder moved in time | `cmd/elite-mcp`: `TestProcess` with the new subtest `engineering_plan_answers`, under both `newest` and `older` |
| 24 | Malformed input never panics, and a count of rolls is never below zero | `engineering`: `FuzzRollsLeft`; `journal`: `FuzzDecodeLine` |
| 25 | The import rules hold: `engineering` imports `gamedata` alone | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 26 | Live: every blueprint and every effect in the real journals is in its table | `livecheck`: `TestLiveSymbols/blueprints` and `/experimental_effects` |
| 27 | Live: every roll in the real journals spent exactly what the table's recipe says, and raised the progress by the step the roll rule gives; the replays of earlier cycles still pass | `livecheck`: `TestReplayRecipes`, `TestReplayRolls`, `TestReplayMaterials`, `TestReplayLoadout` |
| 28 | Live, through the built program: the two scenarios each return without error and pass their `LiveCheck` | `cmd/elite-mcp`: `TestLiveState` with subtests `EP1` and `EP2`, beside those of earlier cycles |
| 29 | With the network: the blueprint table and the effect table agree with coriolis-data but for the differences the manifest lists | `livecheck`: `TestCrossCheck/blueprints` and `/experimental_effects` |
| 30 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |
| 31 | The two replays' comparisons can fail: each passes a matching folder, reports each planted mismatch, and sets aside only what its rules name | `livecheck`: `TestReplayRecipesLogic` with subtests `matching_blueprint_roll`, `matching_effect_roll`, `wrong_material`, `wrong_count`, `no_agreed_recipe_is_set_aside`; `TestReplayRollsLogic` with subtests `matching`, `wrong_rise`, `effect_roll_is_set_aside`, `full_grade_is_set_aside`, `not_known_slot_is_set_aside`, `rank_not_held_is_set_aside` |

Suggested split, as a hint: the two tables with their integrity tests and cross-checks (the largest part by volume); then `engineering` with its tests (the part that needs the strongest model); then the two replays; then the tool, the change to `ship_loadout`, the scenarios, the docs and the process and live tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 17 to 20 read the real journal folder of this PC, read-only. Step 21 uses the network: read-only fetches from raw.githubusercontent.com. No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A live step prints counts only, except that a symbol check or a cross-check also prints a game code its table lacks. If a live step fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- Step 22 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/gamedata -v`. The output has a `--- PASS:` line for every `gamedata` test named in criteria 1 to 5, including each subtest listed, and for `TestTableIntegrity/modules`, `/power_plants`, `/star_classes`, `/materials`, `/engineers` and `/engineer_offers`. There is no `--- FAIL` line.
7. Run `go test ./internal/engineering -v`. The output has a `--- PASS:` line for every `engineering` test named in criteria 6 to 13, including each subtest listed. There is no `--- FAIL` line.
8. Run `go test ./internal/commander ./internal/journal/... -v`. The output has a `--- PASS:` line for `TestEngineeringInputsComeFromOneSnapshot` and its three subtests. There is no `--- FAIL` line.
9. Run `go test ./internal/statetools -v`. The output has a `--- PASS:` line for every `statetools` test named in criteria 15 to 19, including each subtest listed and each test or subtest whose name ends `/engineering_plan`. There is no `--- FAIL` line.
10. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 20 to 22; under both `/newest` and `/older` for `TestScenarios/EP1` and `/EP2` and for each of the forty earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/EP1/`, `TestChecks/EP2/` and `TestChecks/SL1/`. There is no `--- FAIL` line.
11. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly seven lines. Three start with `A`: `schemas/engineering_plan.json`, `scenarios/EP1.json` and `scenarios/EP2.json`. Four start with `M`: `schemas/ship_loadout.json`, `scenarios/SL1.json`, `scenarios/SL3.json` and `scenarios/SL4.json`. No other tool's schema and no other scenario's golden output changed. Then run `git diff origin/feat/searches -- internal/app/testdata/scenarios/SL1.json internal/app/testdata/scenarios/SL3.json internal/app/testdata/scenarios/SL4.json | grep -c "^+.*blueprint_name"`. It prints `3` or more: each of the three answers gained the field.
12. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test ./internal/livecheck -run 'Logic$' -v`. It needs no flag and reads no real journal. The output has a `--- PASS:` line for `TestReplayRecipesLogic` and `TestReplayRollsLogic` and for each subtest named in criterion 31, and no `--- FAIL` line. Then run `go list -deps ./internal/engineering | grep "elite-mcp/internal/"`. It prints the path of `internal/engineering`, `internal/gamedata` and `internal/match`, and no other.
13. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the six lines reports coverage of 85.0% of statements or more.
14. Run `go test ./internal/engineering -run '^$' -fuzz '^FuzzRollsLeft$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
15. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
16. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `engineering_plan_answers` and one `…_answers` subtest for each of the thirteen earlier tools; and for `TestLiveStatePrintsNoValue`. There is no `--- FAIL` line.
17. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the six tests and for `TestLiveSymbols/blueprints`, `/experimental_effects`, `/engineers`, `/materials`, `/modules`, `/power_plants` and `/star_classes`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. Each line that starts `live symbols` has `unknown=0`, and the ones for `blueprints` and `experimental_effects` have `seen=` followed by a number above 0. Record every `live` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
18. Run `go test ./internal/livecheck -run '^TestReplay(Recipes|Rolls|Materials|Loadout)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the four tests, and no `--- SKIP` line. In each of the lines that start `replay recipes:`, `replay rolls:`, `replay materials:` and `replay loadout:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record the four lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
19. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/EP1` and `/EP2`, and for each subtest of earlier cycles (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`), and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took. If the output has the words `journal folder not found`, this step could not run; it has not failed.
20. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
21. Run `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`. Uses the network: read-only fetches from raw.githubusercontent.com. The output has a `--- PASS:` line for `TestCrossCheck/blueprints` and `/experimental_effects`, and for `/engineers`, `/engineer_offers`, `/materials`, `/modules` and `/power_plants`, and no `--- SKIP` line. The line that starts `cross-check blueprints:` has `compared=` followed by a number above 300, `unknown=0`, and the same number after `differences=` as after `accepted=`. The line that starts `cross-check experimental_effects:` has `compared=` followed by a number above 80, `unknown=0`, and the same number after `differences=` as after `accepted=`. Record every `cross-check` line in the results. If raw.githubusercontent.com cannot be reached, this step could not run; it has not failed.
22. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
23. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. No line names a file that ends in `.cs` or `.resx`. No line for a path outside `internal/gamedata/data/` names a file called `blueprints.json`, `specials.json` or `modules.json`: nothing fetched by a cross-check or read as a seed was left in the tree.
24. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
25. Run `grep -c "engineering_plan" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 0. Then run `grep -c "^| EP[12] |" docs/acceptance-questions.md`. It prints `2`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `42`. Then run `grep -c "^### \`engineering_plan\` (built)" docs/features.md`. It prints `1`. Then run `grep -c "internal/engineering" CLAUDE.md`. It prints `1` or more. Then run `grep -ci "blueprint" NOTICE` and `grep -ci "experimental effect" NOTICE`. Each prints `1` or more.
