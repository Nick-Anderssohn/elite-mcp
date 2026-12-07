# Cycle 14: Materials and cargo — `materials`, `ship_cargo`

**Promote:** yes — two more complete tools; the ten earlier tools keep their behaviour, their schemas and their answers.

## Goal

Claude can answer "how much Arsenic do I have, and how much more can I hold?", "which of my materials are at their cap?", "what is in my hold, and how much room is left?" and "is any of my cargo stolen, and am I wanted?".

The game writes the full list of materials only at a login. Between logins nine kinds of line add or spend materials, and the server applies each one. Whether it does so correctly is judged by the game: each list the game writes at a later login must equal, material for material, what the server held just before it. That test, the materials replay, runs against the real journals.

The cycle also bundles the materials table: every material's name, category, grade and trader group. The cap of a material is worked out from its grade.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 4, 5.4 ("Materials and cargo"), 6 (the tables; the materials row), 10 and 11.
- `docs/decisions.md`: "The reference tables: seven decisions" (decisions 1, 2 and 5) and "The test with the game running" (the caps).
- `docs/research/journal-files.md`, section 4.3 (the material lines, one by one) and the cargo rows of sections 2.5 and 3.
- `docs/research/reference-data-sources.md`, section 5.A (materials: sources, the ten newer ones, the caps).
- `docs/research/ed-mcp-journal-handling.md`, sections 7 and 10.
- The code this cycle builds on: `internal/gamedata` (the pattern of a table, set in cycle 13: data file, manifest, integrity subtest, cross-check subtest), `internal/commander` (the `Tracker`; the loadout's cargo capacity), `internal/journal` (the decode table; the side-file routine), `internal/statetools`, `internal/scenarios`, `internal/livecheck` (the loadout replay, as the model for a replay).

## Builds on

Everything merged through cycle 13. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers ten tools and `docs/acceptance-questions.md` holds thirty-two questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/gamedata` | The materials table, the rule for a cap, and loose lookup of a material by name. |
| `internal/commander` | The player's materials: the list, the nine kinds of change, the clamp. The ship's cargo. Two questions, new warning kinds. |
| `internal/journal` | Decoder rows for the material lines and the cargo line. `Cargo.json`. |
| `internal/journal/journaltest` | Builders for the new lines and the cargo file. |
| `internal/statetools` | The tools `materials` and `ship_cargo`. |
| `internal/scenarios` | Scenarios MA1 to MA3, CG1 and CG2, with two hand-built folders. |
| `internal/app` | The server instructions name the two tools. Tests and golden files. |
| `internal/livecheck` | The materials replay; the materials subtests of the symbol check and of the cross-check. |
| `cmd/elite-mcp` | Tests only. |
| `NOTICE` | The EDDI credit also names the materials, with the words `material names`. |
| `docs/acceptance-questions.md` | Sections `materials` (MA1 to MA3) and `ship_cargo` (CG1, CG2). |
| `docs/features.md` | The status row for materials and cargo says "Built"; sections for the two tools. |
| `README.md` | The tool list gains the two tools. |
| `CLAUDE.md` | The line for `gamedata` names the new table; the commands section names the new replay. |

No new package and no new import, so the `archtest` table does not change.

## Contracts

Cycles 16 and 17 are written against this section: they read the player's holdings and the materials table. Where the code shows a name or shape to be wrong or awkward, change it, and say what changed and why in the pull request description.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/gamedata`: the materials table

It follows the pattern cycle 13 set, in every part.

One row for each material, about 147:

| Column | From |
|---|---|
| symbol, in the normal form | EDDI, `DataDefinitions/Material.cs` |
| English name | EDDI, `DataDefinitions/Properties/Materials.resx` |
| category: `raw`, `manufactured` or `encoded` | EDDI |
| grade, 1 to 5 | EDDI |
| trader group, for the 108 materials a trader deals in | written by hand: the grid a material trader shows, on which FDevIDs, EDSY and the community wiki agree cell for cell |
| unsure, with its reason | written by hand |

- Read EDDI at the commit the module table used, or a newer one; the manifest records it.
- **Eleven rows are marked unsure:** the ten Thargoid-war materials FDevIDs lacks (`tg_abrasion01`, `tg_abrasion02`, `tg_abrasion03`, `tg_causticcrystal`, `tg_causticgeneratorparts`, `tg_causticshard`, `tg_interdictiondata`, `tg_shutdowndata`, `tg_structuraldata02`, `unknowncorechip`), whose grade or cap the sources dispute; and `tg_shipflightdata`, which EDDI gives grade 4 and two other sources grade 3. A disputed grade is settled by what most sources give.
- A material with no trader group cannot be traded. That is a fact of the row, not an error.

```go
type MaterialCategory string // CategoryRaw, CategoryManufactured, CategoryEncoded

func AllMaterialCategories() []MaterialCategory

type Material struct {
    Symbol, Name string
    Category     MaterialCategory
    Grade        int
    TraderGroup  string // empty: not tradeable
    Unsure       string // empty, or why the row is in doubt
}

func MaterialBySymbol(symbol string) (Material, bool)
func FindMaterial(name string) (m Material, ok bool, suggestions []string)
func AllMaterials() []Material

// MaterialCap returns the most of m a player can hold: 350 − 50 × grade.
// ok is false for a material whose grade is in doubt.
func MaterialCap(m Material) (limit int, ok bool)
```

- **A cap is worked out from the grade and stored nowhere.** 300, 250, 200, 150 and 100 for grades 1 to 5, as read off the game's screen. <!-- PROTECTED -->
- **A material whose grade is in doubt has no cap,** so a wrong cap can never change a count. <!-- PROTECTED -->
- **Cross-check:** against FDevIDs `material.csv` (`https://raw.githubusercontent.com/EDCD/FDevIDs/master/material.csv`; columns `symbol`, `rarity`, `type`, `category`, where `category` is the trader group). For every symbol there: the table has it, and its grade, category and trader group agree. The grade of `tg_shipflightdata` is the one known difference in EDDI's data; the manifest lists whatever is left once the row is settled. The ten materials FDevIDs lacks are not differences.

### `internal/journal` and `internal/commander`: new lines and file

Every line that changes materials becomes the same kind of event: a list of materials, each with what is added or spent.

| Journal line | Event | What it says |
|---|---|---|
| `Materials` | `MaterialsListed` | the full list: each of `Raw`, `Manufactured`, `Encoded`, with `Name` and `Count` |
| `MaterialCollected` | `MaterialsChanged` | adds `Count` of `Name` |
| `MaterialDiscarded` | `MaterialsChanged` | spends `Count` of `Name` |
| `MaterialTrade` | `MaterialsChanged` | spends `Paid.Quantity` of `Paid.Material`; adds `Received.Quantity` of `Received.Material` |
| `EngineerCraft` | `MaterialsChanged`, beside the cycle 13 event | spends `Count` of each `Ingredients[].Name` |
| `EngineerContribution` | `MaterialsChanged` | spends `Quantity` of `Material`, only when the line has a `Material` key |
| `Synthesis` | `MaterialsChanged` | spends `Count` of each `Materials[].Name` |
| `TechnologyBroker` | `MaterialsChanged` | spends `Count` of each `Materials[].Name` |
| `ScientificResearch` | `MaterialsChanged` | spends `Count` of `Name` |
| `MissionCompleted` | `MaterialsChanged` | adds `Count` of each `MaterialsReward[].Name`. Cycle 18 adds the event that ends the mission |
| `Cargo` | `CargoListed` | `Vessel`, `Count`, and each of `Inventory` when the line has one: `Name`, its display name when given, `Count`, `Stolen`, `MissionID` |

- **`journal` is the one place that knows which line adds and which spends.** `commander` sees amounts with a sign.
- **The category on a line is never read.** A line can leave it out, or write it as `Elements` or as a `$…;` symbol.
- `EngineerContribution` is recognised by its `Material` key, not by the spelling of its `Type`.
- A `Stolen` value can be a number or true or false. Both decode to a count of stolen units.
- The key names of `MaterialDiscarded`, `Synthesis`, `TechnologyBroker` and `ScientificResearch` come from `docs/research/journal-files.md`, section 4.3: the build PC holds no such line.

`commander.Source` gains one method, on the side-file routine of cycle 11:

```go
Cargo(ctx context.Context) (SideFile[CargoFile], error) // Cargo.json
```

`Cargo.json`: `Vessel`, `Count`, and each of `Inventory` as on the line, with the file's `timestamp`.

### `internal/commander`: materials and cargo

```go
func (t *Tracker) Materials(ctx context.Context) (MaterialsView, error)
func (t *Tracker) Cargo(ctx context.Context) (CargoView, error)
```

No new need. **The needs of the two questions:** `Materials` uses a login, because the materials list comes with every login. `Cargo` uses a login, the ship and the loadout of the current ship (cycle 13), because the hold's size is on the loadout line: after a login on foot that line is in an older file, and without the need the size would be reported as not known when the journals hold it.

**Materials.** Each rule is a row of `docs/plan-milestone-2.md`, section 5.4.

- **A list replaces every count.** A material the list does not name is at zero.
- **Each change is applied in file order, and after every event each count it touched is clamped: never below zero, and never above the material's cap.** The game logs a collection in full even when the player is already at the cap, so clamping only at the end gives a wrong count. <!-- PROTECTED -->
- **The category of a material comes from the table, by its symbol.** A material is never dropped for want of a category on the line.
- **A material in no table is kept and shown,** with no cap and a warning.
- A material whose grade is in doubt is never clamped at the top.
- The view holds, for each material held or asked for: its symbol, its count, and the time of the newest event that set it. It also holds the time of the last full list, and how many changes were applied since.

**What cycles 16 and 17 rely on:** the player's count of each material, by symbol, through `Tracker.Materials`; and `gamedata.MaterialCap`. They do no clamping and read no journal line of their own.

**Cargo.**

- **`Cargo.json` is used when it names the ship and its timestamp is not older than the newest cargo line applied.** Otherwise the cargo is the last cargo line that held an inventory for the ship, with its time.
- **Cargo of the SRV is never shown as the ship's.** A file or a line whose vessel is the SRV changes nothing in the ship's cargo.
- The file is discarded when another commander played after it was written.
- When neither the file nor any line gives the ship's inventory, the cargo is not known, and the way to make the game write it is to open the ship's inventory panel or change the cargo.
- **The hold's capacity is the `CargoCapacity` of the current ship's last loadout line,** with that line's time. With no loadout held it is not known.
- The view lists at most `MaxCargoRows`, 100 kinds of goods, the largest first, and says how many kinds and how many tons it left out.
- **Every sum and difference is worked out in `commander`,** with the rest of the view: a material's room under its cap, the tons in the hold, the room left in it and the stolen units. `statetools` adds nothing up.
- The most names one `materials` call may give is a constant here, `MaxNamedMaterials`, 20.
- The legal state comes from `Status.json`, by the rule of cycle 12.

New warning kinds: a material that is in no table; a material row marked unsure, with its reason; the cargo file was not ready; the cargo file describes the SRV.

### The tool `materials`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `names` | list of strings, at most `commander.MaxNamedMaterials` (20), optional | Materials by name, matched loosely. A named material is listed even when the player holds none. |
| `category` | one of `gamedata.AllMaterialCategories()`, optional | Only this category. |
| `grade` | 1 to 5, optional | Only this grade. |
| `at_cap_only` | true or false; default false | Only materials the player can hold no more of. |

With no argument, every material the player holds at least one of is listed.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `list_as_of` | When the game last wrote the full list. |
| `changes_since_list` | How many later lines the counts include. |
| `materials` | One row for each: `name`, `symbol`, `category`, `grade`, `count`, `cap`, `room`, `at_cap`, `tradeable`, and `unsure` with its reason when the row is in doubt. `cap`, `room` and `at_cap` are absent for a material with no cap. |
| `total_kinds` | How many rows. |

- The enum of `category`, and the bounds of `grade`, come from `gamedata`.
- A name that matches nothing gets the closest names back, in an error result.
- An answer that uses a row marked unsure carries the reason as a warning.
- The description says: what the tool lists; that counts are the game's last full list with every later change applied; that `cap` is the most the player can hold of that material and `room` what is left; that a cap is absent where the grade is in doubt; and one example call.
- The largest answer is every material in the table, each with a name of 60 characters. It must fit the budget.

### The tool `ship_cargo`

No arguments.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `cargo_as_of`, `cargo_source` | When the list was written, and whether it is the game's cargo file (`cargo_file`) or a journal line (`journal`). |
| `used_t`, `capacity_t`, `capacity_as_of`, `room_t` | Tons in the hold; the hold's size, from the ship's last loadout; what is free. |
| `items` | One row for each kind of goods: `name`, `code`, `count`, `stolen_count`, `for_a_mission`. |
| `kinds_left_out`, `tons_left_out` | Present when the hold has more than `commander.MaxCargoRows` kinds. |
| `stolen_total` | Stolen units in the hold. |
| `legal_state` | As the game names it. |

- `name` is the display name the game writes beside the code, in the game's language; the code is shown when there is none. No table of commodities is bundled.
- The description says: that this is the ship's hold, never the SRV's; that `capacity_t` is as old as the last loadout the game wrote; that `legal_state` is known only while the game runs; and one example call.

### Scenarios

The cycle adds these two sections to `docs/acceptance-questions.md`, after the last tool's section, with these words:

`materials`:

| Id | Question | What it exercises |
|---|---|---|
| MA1 | How much Arsenic do I have, and how much more can I hold? | A named material; count, cap and room |
| MA2 | Which of my materials are at their cap? | The clamp; the cap filter |
| MA3 | Which grade 5 encoded materials do I have? | Category and grade together |

`ship_cargo`:

| Id | Question | What it exercises |
|---|---|---|
| CG1 | What is in my cargo hold, and how much room is left? | The cargo file; capacity from the loadout |
| CG2 | Is any of my cargo stolen, and am I wanted? | Stolen goods; the legal state |

Only the tables above go in that file. The table below is for `internal/scenarios`. MA1 to MA3 share the folder `materials`; CG1 and CG2 share the folder `cargo`.

The folder `materials`: a login whose list holds, among a dozen others, 100 Arsenic, 299 Iron, 7 of the grade 5 encoded material `adaptiveencryptors`, 2 of the grade 5 encoded material `dataminedwake` and 4 of the grade 5 manufactured material `militarygradealloys`; then a collection of 3 Arsenic and a collection of 3 Iron.

The folder `cargo`: a login aboard a ship; a loadout line with a cargo capacity of 64; a `Cargo.json` for the ship with 8 Gold and 2 Painite, the Painite stolen; and a `Status.json`, written after the login, whose legal state is `Clean`.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| MA1 | `names` `["Arsenic"]` | one row; `count` 103, `cap` 250, `room` 147, `at_cap` false | one row; `count` is not below zero; where `cap` is present, `count` is not above it and `room` is `cap` minus `count` |
| MA2 | `at_cap_only` true | exactly one row, Iron, with `count` 300 and `room` 0 | every row has `at_cap` true and `room` 0 |
| MA3 | `category` `encoded`, `grade` 5 | exactly the two encoded rows, with counts 7 and 2 | every row has `category` `encoded` and `grade` 5 |
| CG1 | `{}` | `used_t` 10, `capacity_t` 64, `room_t` 54; two `items`, Gold 8 and Painite 2; `cargo_source` is `cargo_file` | `items` is present or `not_known` names the cargo; `used_t` is not below zero; where `capacity_t` and `room_t` are present, `room_t` is `capacity_t` minus `used_t` |
| CG2 | `{}` | `stolen_total` 2; the Painite row has `stolen_count` 2; `legal_state` is `Clean` | `stolen_total` is not below zero and not above `used_t` |

MA2 is the clamp: 299 Iron and 3 collected is 300, the cap of a grade 1 material, not 302.

### `internal/livecheck`: live

- `TestLiveSymbols/materials`: every material symbol in the real journals is in the table. It logs `live symbols materials: seen=62 unknown=0` and passes when `unknown` is 0.
- **`TestReplayMaterials`, the materials replay.** It replays every journal file in order, through the state `commander` exports for a replay. A case is a full list the game wrote for a commander whose materials the server already held. It compares the count of every material, in the list or held, exactly. Nothing is left out of the comparison. The first list of a commander is set aside: nothing was held. It passes when every case matches and there is at least one. It logs:

  ```
  replay materials: cases=31 matched=31 set_aside=1 counts_compared=4512
  ```

- **The replay's comparison is itself tested, without a flag,** by the rule of cycle 12: the comparison is a function over a journal folder, and `TestReplayMaterialsLogic` hands it folders built with `journaltest`. Its subtests: `matching`; `wrong_count`, `held_and_not_listed` and `listed_and_not_held`, each of which must be reported as a mismatch; and `first_list_is_set_aside`. A comparison that looks at nothing cannot pass it. <!-- PROTECTED -->
- `TestCrossCheck/materials`, with the network, as specified above. It logs a line of the form cycle 13 set.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else,** but for one exception the owner approved on 2026-12-05: a symbol check or a cross-check may print a game code its table lacks. A material's name with its count is a value from a journal. <!-- PROTECTED -->
- **A replay mismatch is a bug in our rules until shown otherwise.** Fix it by changing a rule, with a hand-built fixture that shows the case. Never change what the replay compares, and never add a set-aside rule this plan does not name. A mismatch that cannot be explained stops the cycle for the owner, reported in counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **Symbols differ in spelling from line to line.** `iron`, `Iron`, `DisruptedWakeEchoes` and `$…_name;` all occur. Store and compare the normal form only.
- **The table's English name is the name shown,** not the display name on a journal line, which is in the game's language and is missing for raw materials.
- **Two tests the earlier research asked for:** a trade received for a material held at zero, on a line with no category; and a mission reward for a material held at zero, on a line whose category is `Elements`. Neither may be lost.
- **`EngineerCraft` now gives two events,** one for the module (cycle 13) and one for the materials. The loadout replay must pass as before.
- **The trader group is written by hand; no file is copied.** FDevIDs, EDSY and the wiki are read to learn the grid they agree on, and FDevIDs is fetched by the cross-check, which writes nothing.
- **The cross-check needs the network.** If the source cannot be reached, its Validation step could not run; that is not a reason to remove the check.
- **Row limits.** `materials` lists at most the whole table; `ship_cargo` lists at most `MaxCargoRows` kinds. Measure both in the budget test before the tools are finished.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:** the golden list of tools names ten; `app`'s test of the instructions holds a map of tools to words; the symbol check, the cross-check and the integrity test each have a fixed list of subtests. Look for others before the first full test run.
- **Fixture goods and materials are the game's own names; every count is made up.**
- **No test waits real time,** no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- What a material trader gives for what (cycle 17). This cycle stores each material's trader group and uses it for nothing but `tradeable`.
- Blueprints and what a plan needs (cycle 16).
- Odyssey on-foot goods: `ShipLocker.json` and `Backpack.json` are not read.
- The SRV's cargo, a fleet carrier's cargo, the market of the station docked at.
- A table of commodities.
- Synthesis and technology broker recipes. Their lines are read only for what they spend.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | The materials table is whole, and each of the eleven doubtful rows is marked with its reason | `gamedata`: `TestTableIntegrity/materials`, `TestUnsureMaterialsAreMarked` |
| 2 | A cap is 350 − 50 × grade, for each grade, and absent for a material whose grade is in doubt; no cap is stored | `gamedata`: `TestMaterialCap` with subtests `grade_1` to `grade_5` and `grade_in_doubt`; `TestNoCapIsStored` |
| 3 | A material is found by its symbol in any spelling the journal uses, and by a typed name, loosely; an unknown name gets the closest | `gamedata`: `TestMaterialBySymbol` with subtests `lower_case`, `mixed_case`, `dollar_wrapper`, `unknown`; `TestFindMaterial` with subtests `exact`, `loose`, `unknown_gets_suggestions` |
| 4 | Each of the ten material lines decodes into its amounts with the right sign, whatever its category says; the cargo line and the cargo file decode, with a `Stolen` that is a number or a true-or-false value | `journal`: `TestDecodeTable` with the new subtests `Materials`, `MaterialCollected`, `MaterialDiscarded`, `MaterialTrade`, `EngineerCraft_ingredients`, `EngineerContribution`, `Synthesis`, `TechnologyBroker`, `ScientificResearch`, `MissionCompleted_materials`, `Cargo`; `TestCategoryOnALineIsNeverRead`; `TestEngineerContributionIsKnownByItsMaterialKey`; `TestCargoFile` with subtests `ship`, `srv`, `stolen_as_a_number`, `stolen_as_true` |
| 5 | A list replaces every count; each kind of change is applied; a count never falls below zero | `commander`: `TestMaterialsListReplacesEverything`; `TestMaterialChanges` with one subtest for each kind of line; `TestMaterialCountNeverBelowZero` |
| 6 | The clamp is applied after every event: collecting at the cap and then spending gives the count the game gives | `commander`: `TestClampAfterEveryEvent` with subtests `collect_at_the_cap_then_spend`, `collect_past_the_cap`, `grade_in_doubt_is_not_clamped` |
| 7 | A trade and a mission reward for a material held at zero are kept, whatever the line's category; a material in no table is kept and shown with a warning and no cap | `commander`: `TestMaterialHeldAtZeroIsNotLost` with subtests `trade_without_a_category`, `reward_tagged_elements`; `TestMaterialInNoTable` |
| 8 | Cargo: the file is used when it is not older than the newest cargo line; an older file gives way to the line; the SRV's cargo is never the ship's; a file from before another commander's login is discarded; with nothing to go on the cargo is not known | `commander`: `TestCargo` with subtests `file_newer`, `file_older`, `file_for_the_srv`, `line_for_the_srv`, `file_of_another_commander`, `not_known`, `more_kinds_than_the_row_limit` |
| 9 | The hold's capacity is the last loadout's, with its time, and is not known without one; after a login on foot it is found in the older file that holds the ship's loadout | `commander`: `TestCargoCapacityComesFromTheLoadout` with subtests `known`, `no_loadout`, `capacity_after_an_on_foot_login` |
| 10 | `materials` maps a view to the specified output: each filter alone and together; a named material at zero is listed; a row in doubt carries its reason and a warning; an unknown name gets the closest names | `statetools`: `TestMaterialsBuildsOutput` with subtests `no_arguments`, `names`, `named_material_at_zero`, `category`, `grade`, `at_cap_only`, `category_and_grade`, `row_in_doubt`, `material_in_no_table`; `TestMaterialsUnknownName`; `TestSchemaComesFromDomain/materials` |
| 11 | `ship_cargo` maps a view to the specified output | `statetools`: `TestShipCargoBuildsOutput` with subtests `from_the_file`, `from_a_journal_line`, `not_known`, `stolen_goods`, `capacity_not_known`, `more_kinds_than_the_row_limit` |
| 12 | Both descriptions meet the rules and their examples are calls the tools accept; both largest answers fit the budget; only listed fields reach the model | `statetools`: `TestDescriptionRules/materials` and `/ship_cargo`; `TestLargestAnswerFitsBudget/materials` and `/ship_cargo`; `TestOnlyListedFieldsReachTheModel/materials` and `/ship_cargo` |
| 13 | The five scenarios pass their `Check`, and each `Check` fails on an answer that breaks it; the stored folders are what their builders write | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/MA1/` to `/MA3/`, `/CG1/` and `/CG2/`; `TestStoredJournalsMatchTheirBuilders`; `TestLiveChecksNeverCarryAValue` |
| 14 | In-process, on a fixed clock: the five scenarios pass and match their golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `MA1` to `MA3`, `CG1` and `CG2`, each (both), beside the thirty-two earlier ones |
| 15 | Both schemas match their golden files; the golden list of tools names twelve; both tools are read-only and not open-world; the instructions name both tools' kinds of question | `app`: `TestToolSchemasMatchGolden/materials`, `/ship_cargo` and `/tool_list` (both); `TestToolAnnotations/materials` and `/ship_cargo`; `TestInstructionsNameEveryTool`; `TestInstructionsRules`; `TestServerOffersExactlyTheQuestionedTools` (both); `TestEveryQuestionHasAScenario` |
| 16 | As a child process, each tool answers one scenario from its folder moved in time | `cmd/elite-mcp`: `TestProcess` with the new subtests `materials_answers` and `ship_cargo_answers`, under both `newest` and `older` |
| 17 | Malformed input never panics | `journal`: `FuzzDecodeLine`, `FuzzCargoFile` |
| 18 | The import rules hold | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 19 | Live: every material in the real journals is in the table | `livecheck`: `TestLiveSymbols/materials` |
| 20 | Live: every list of materials the game wrote equals what the server held just before it; the loadout replay still passes with the roll giving two events | `livecheck`: `TestReplayMaterials`, `TestReplayLoadout` |
| 21 | Live, through the built program: the five scenarios each return without error and pass their `LiveCheck` | `cmd/elite-mcp`: `TestLiveState` with subtests `MA1` to `MA3`, `CG1` and `CG2`, beside those of earlier cycles |
| 22 | With the network: the materials table agrees with FDevIDs but for the differences the manifest lists | `livecheck`: `TestCrossCheck/materials` |
| 23 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |
| 24 | The materials replay's comparison can fail: it passes a matching folder, reports each planted mismatch, and sets aside only a commander's first list | `livecheck`: `TestReplayMaterialsLogic` with subtests `matching`, `wrong_count`, `held_and_not_listed`, `listed_and_not_held`, `first_list_is_set_aside` |

Suggested split, as a hint: the materials table with its cross-check; then the decoders and the material rules with the replay; then cargo; then the two tools with their scenarios, the docs and the process and live tests.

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
6. Run `go test ./internal/gamedata -v`. The output has a `--- PASS:` line for every `gamedata` test named in criteria 1 to 3, including each subtest listed, and for `TestTableIntegrity/modules`, `/power_plants` and `/star_classes`. There is no `--- FAIL` line.
7. Run `go test ./internal/journal/... -v`. The output has a `--- PASS:` line for every `journal` test named in criterion 4, including each subtest listed. There is no `--- FAIL` line.
8. Run `go test -count=1 ./internal/commander -v`. The output has a `--- PASS:` line for every `commander` test named in criteria 5 to 9, including each subtest listed. There is no `--- FAIL` line, and the time on the package's `ok` line is under 20 seconds.
9. Run `go test ./internal/statetools -v`. The output has a `--- PASS:` line for every `statetools` test named in criteria 10 to 12, including each subtest listed and each test or subtest whose name ends `/materials` or `/ship_cargo`. There is no `--- FAIL` line.
10. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 13 to 15; under both `/newest` and `/older` for `TestScenarios/MA1`, `/MA2`, `/MA3`, `/CG1` and `/CG2` and for each of the thirty-two earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`, `SL1` to `SL4`, `PR1`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/MA1/`, `/MA2/`, `/MA3/`, `TestChecks/CG1/` and `/CG2/`. There is no `--- FAIL` line.
11. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly seven lines, each starting with `A`: `schemas/materials.json`, `schemas/ship_cargo.json`, and `scenarios/MA1.json`, `MA2.json`, `MA3.json`, `CG1.json` and `CG2.json`. No earlier tool's schema and no earlier scenario's golden output changed.
12. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test ./internal/livecheck -run 'Logic$' -v`. It needs no flag and reads no real journal. The output has a `--- PASS:` line for `TestReplayMaterialsLogic` and for each subtest named in criterion 24, and no `--- FAIL` line. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed.
13. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/statetools ./internal/match`. Each of the five lines reports coverage of 85.0% of statements or more.
14. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
15. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzCargoFile$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
16. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `materials_answers`, `ship_cargo_answers` and one `…_answers` subtest for each of the ten earlier tools; and for `TestLiveStatePrintsNoValue`. There is no `--- FAIL` line.
17. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the five tests and for `TestLiveSymbols/materials`, `/modules`, `/power_plants` and `/star_classes`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. Each line that starts `live symbols` has `unknown=0`, and the one for `materials` has `seen=` followed by a number above 0. Record every `live` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
18. Run `go test ./internal/livecheck -run '^TestReplay(Materials|Loadout)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestReplayMaterials` and for `TestReplayLoadout`, and no `--- SKIP` line. In the line that starts `replay materials:` and in the line that starts `replay loadout:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record both lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
19. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/MA1`, `/MA2`, `/MA3`, `/CG1` and `/CG2`, and for each subtest of earlier cycles (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`), and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took. If the output has the words `journal folder not found`, this step could not run; it has not failed.
20. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
21. Run `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`. Uses the network: read-only fetches from raw.githubusercontent.com. The output has a `--- PASS:` line for `TestCrossCheck/materials`, `/modules` and `/power_plants`, and no `--- SKIP` line. The line that starts `cross-check materials:` has `compared=` followed by a number above 130, `unknown=0`, and the same number after `differences=` as after `accepted=`. Record every `cross-check` line in the results. If raw.githubusercontent.com cannot be reached, this step could not run; it has not failed.
22. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
23. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. No line names a file that ends in `.cs` or `.resx`. No line for a path outside `internal/gamedata/data/` names a file called `material.csv`: nothing fetched by the cross-check or read as a seed was left in the tree.
24. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
25. Run `grep -c "ship_cargo" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 0. Then run `grep -c "^| MA[1-3] |\|^| CG[12] |" docs/acceptance-questions.md`. It prints `5`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `37`. Then run `grep -c "^### \`materials\` (built)\|^### \`ship_cargo\` (built)" docs/features.md`. It prints `2`. Then run `grep -ci "material names" NOTICE`. It prints `1` or more.
