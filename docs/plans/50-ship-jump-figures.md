# The ship's jump figures: drive table, range arithmetic and the four rules

**Promote:** yes — nothing calls the new code yet, no text a model reads changes, and the new tables and checks are whole by themselves.

## Goal

1. A new package, `internal/jumprange`, holds the formula of the game's jump range, both ways: a range from a ship's figures, and an optimal mass from a range.
2. `gamedata` holds the figures of all 71 frame shift drives and of the five Guardian FSD boosters, found by a fitted module's code or, for a drive, by a typed name such as `6A SCO`.
3. `Tracker.JumpShip` in `commander` gives, for any ship of the player's, every figure a jump depends on, each known or not known with a reason.
4. `search` holds the types for a route's ship and the owner's four rules: typed figures, the player's ship and a named drive go in, and a complete ship with the origin of every figure comes out, or a refusal that names the figures concerned.
5. The formula, the tables and the rules for a changed drive are held to the game's own figures by a journal check, and the tables to the public tables by the network cross-check.

## Background

- A later plan adds the tool `plan_route` over Spansh's exact plotter (`docs/decisions.md`, "2026-12-26 — The route plotter, `plan_route`"; points 7 to 10 are about the ship). The plotter takes no jump range. It takes masses, the tank and the drive's figures.
- The journal gives all of these but four: the drive's fuel power and fuel multiplier, the maximum fuel per jump of a drive whose engineering does not change it, and the booster's bonus. Those are what the two tables hold. The factor by which a neutron star multiplies the range goes with the drive too.
- **A stock drive's optimal mass is not in the journal, and none is bundled.** It is worked out from the loadout line, whose `MaxJumpRange` contains it. EDDI's own column of it is wrong for the class 8 SCO drives.
- **It cannot always be worked out from `MaxJumpRange`.** The game writes no loadout line after an engineering roll: of 57 rolls on a drive none was followed by one at once, and in 7 cases jumps were flown first. So an engineered drive's optimal mass is its own modified value, which the state keeps through every roll.

## Read first

- `CLAUDE.md`, and the doc comments (`doc.go`) of `gamedata`, `commander`, `search`, `livecheck` and `archtest`.
- `docs/decisions.md`: the section named above; "The reference tables: seven decisions", choices 1 and 2; "Milestone 2: a live check may print an unknown game code".
- `internal/commander/loadout.go`, whole: `loadoutOf`, `engineered`, `rolled`, `bought`, `swapped`, `stored`, `retrieved`, `moved`, `patch`, `LoadoutOf`, `loadoutWarnings`. `power.go` (`capacityOf`, the model of a figure taken from a module's own values, else from a table, else not known). `whose_ship.go`, `cargo.go` (`judgeCargo`), `needs.go` (`loadoutOfShipNeeds`), `tracker.go` (`Loadout`, `LoadoutOfShip`, `Cargo`, `ask`), `views.go` (`Known`).
- `internal/gamedata/table.go`, `powerplants.go`, `organics.go` (a column that marks a row in doubt), `modules.go` (`ModuleByCode`), `data/manifest.json`, `table_test.go`.
- `internal/search/errors.go`, `types.go` (the limits), `vocab.go` (how a closed list is written).
- `internal/livecheck/replay_test.go` (the loadout replay), `crosscheck_test.go` (`crossCheckPowerPlants`), `symbols_test.go` (the list `power_plants`), `folder_test.go`, each with its `Logic` test.
- `internal/archtest/rules_test.go`.

## Builds on

Written against `feat/searches` at `9c4bf05`, which holds cycles 1 to 49. It is the first plan of its set and needs nothing of another plan. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What was measured

All on 2026-12-26. Counts only from the journals.

- **The formula.** On the real journal folder, 241 `Loadout` lines of six kinds of drive. For the 153 with an engineered drive the game's `MaxJumpRange` worked out again from the line was within 4 parts in 10 million. For the 88 with a stock one, the optimal mass worked out from the line was the same for each kind of drive on every line, within the same, two kinds of them in two ships each. The reserve tank is not in the game's figure: adding it misses by 0.1 to 0.6%.
- **The rule for a changed drive,** replayed through `commander.State` at `9c4bf05`: 236 of the lines followed an earlier line of their ship. Just before 233 of them the rules of contract 3 knew the optimal mass and the maximum fuel, and both equalled the new line's; in 9 of these a roll had moved the optimal mass. Before the other 3 they were not known, because the drive had been changed. The replay takes under a second.
- **The figures.** EDDI's `DataDefinitions/Module.cs`, read at the commit `data/manifest.json` pins, against coriolis-data and EDSY as published that day: 66 drives compared with each, and one figure differs, the maximum fuel of the 8E SCO (EDDI 13.8, both others 13.6). Two public `Loadout` lines of an 8E SCO give 13.6. The five boosters agree in all three. FDevIDs lists 72 drive codes, all of them covered by the 71 rows and one alias.
- **The ordinary class 8 drives** (`int_hyperdrive_size8_class1` to `_class5`) are on sale. coriolis-data does not list them, and EDSY has them commented out, with EDDI's power and multiplier and a blank for the maximum fuel, which is therefore EDDI's alone.
- **The neutron star's factor** is 6 for the Mk II drive and 4 for every other in EDDI (`EddiSpanshService/GalaxyPlotter.cs`, the same commit) and in Spansh's own table.
- **One jump's fuel** is the smaller of the drive's maximum and what the tank holds: EDDI and EDSY compute it so.
- **Coverage today:** `gamedata` 99.5%, `commander` 98.6%, `search` 99.3%.
- **Not measured against the game:** a tank that holds less than one jump's fuel, a booster that is switched off, boosters of size 1 to 4, an ordinary class 8 drive, and a pre-engineered "V1" drive, which has the ordinary drive's code. The journal check reports the first two and the class 8 drives and does not assert them (contract 5).

## What changes

| Part | What |
|---|---|
| `internal/jumprange/` (new) | The formula, with its `doc.go` and tests (contract 1). |
| `internal/archtest/rules_test.go` | A row for `internal/jumprange`, which may import nothing of the project; the rows of `internal/commander`, `internal/search` and `internal/livecheck` gain it, with their comments. |
| `internal/gamedata/`: `data/frame_shift_drives.tsv`, `data/guardian_fsd_boosters.tsv` (new), their loaders and lookups, `data/manifest.json` | Contract 2. The comment in `powerplants.go` that calls stock power the one module figure bundled becomes false and is corrected. |
| `NOTICE` | The paragraph on EDDI names what the two tables hold and the files it was read from. |
| `internal/commander/` | `Tracker.JumpShip` with its view and needs, and the same figures from `State` (contract 3). |
| `internal/search/` | The types, the limits, the question whether a ship is needed, and the rules (contract 4). |
| `internal/livecheck/` | `TestLiveJumpFigures` with its `Logic` test; two lists of the symbol check; two subtests of the cross-check with their `Logic` tests (contracts 5 and 6). |
| `doc.go` of `gamedata`, `commander`, `search` and `livecheck`; `CLAUDE.md` | Contract 7. |

Nothing changes in `internal/app`, `internal/scenarios`, `internal/searchtools`, `internal/statetools`, `internal/spansh`, `internal/upstream`, `internal/journal`, `cmd/`, `README.md` or `docs/`. No tool, argument, answer or description changes.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different, build what works, keep the need each contract states, and report what the plan said, what you built and why. Names this plan does not pin are yours to choose.

- **Invariant:** The formula of the jump range stands in `internal/jumprange` and nowhere else. <!-- PROTECTED --> A typed range, the game's own and a shown one must never come from two formulas.
- **Invariant:** A figure of the player's ship that is not known stays not known, with its reason, and no stock and no default figure takes its place by itself: only a typed figure or a named drive fills it, and a hold that is not known counts as empty. <!-- PROTECTED --> A route plotted on a guessed drive can strand the player. The hold is the owner's rule.
- **Invariant:** A jump range and an optimal mass typed together are refused. <!-- PROTECTED --> They set the same thing.
- **Invariant:** A drive that is not the ship's own takes no optimal mass from the ship, so with it a jump range or an optimal mass has to be typed. <!-- PROTECTED -->
- **Invariant:** Every figure of a complete ship is given with its origin, together with the two ranges that result. <!-- PROTECTED --> The player checks the route against them.
- **Invariant:** When every needed figure is typed or comes from a named drive, no ship is needed, unless one is named by its id. A refusal for missing figures names every one of them. <!-- PROTECTED -->
- **Invariant:** `internal/jumprange` imports nothing of the project; `internal/commander`, `internal/search` and `internal/livecheck` may import it, and no other import row changes. <!-- PROTECTED -->
- **Invariant:** No text a model reads changes, and no tool calls any of this. The next plan wires it.

### Contract 1: `internal/jumprange`

Pure functions over plain numbers. Needed by `commander`, which works a stock drive's optimal mass out of a loadout line; by `search`, for a typed range, the two ranges shown and, in the next plan, the longest jump with the cargo aboard, so a range can be asked for with any cargo and any fuel in the tank; and by `livecheck`.

- **Range:** `optimal mass / total mass × (fuel burnt / fuel multiplier)^(1 / fuel power) + booster's bonus`. The total mass is the unladen mass, the cargo and the fuel in the main tank. The fuel burnt is the smaller of the drive's maximum per jump and the fuel in the tank. The reserve tank counts nowhere, and no neutron star's factor is applied. The multiplier is written as Spansh's form takes it, 0.013 and not 13.
- **The game's MAX figure** is that range with no cargo and just one jump's fuel in the tank. **The full-tank range** is the one with the cargo and the main tank full.
- **The optimal mass from a MAX range** turns the first round. There is none for a range at or below the booster's bonus.
- An input that is not a finite number, or not above 0 where the formula divides by it or takes its root, gives no result, never a NaN, an infinity or a zero passed off as one.

With power 2, multiplier 0.01, maximum fuel 1 t, optimal mass 100 t and unladen mass 99 t:

| # | Tank, cargo, booster | Result |
|---|---|---|
| A1 | 4 t, 0, 0 | MAX 10; full tank 9.708738 |
| A2 | 4 t, 0, 4 ly | MAX 14; full tank 13.708738 |
| A3 | 4 t, 17 t, 0 | MAX 10; full tank 8.333333 |
| A4 | 0.25 t, 0, 0 | MAX and full tank both 5.037783 |
| A5 | optimal mass from MAX 10 with no booster, and from MAX 14 with 4 ly | 100 t both times |
| A6 | optimal mass from MAX 4 with 4 ly | none |

### Contract 2: the two tables of `gamedata`

- **`frame_shift_drives`:** one row for each of 71 drives, keyed by its code: classes 2 to 8, rated E to A, of the ordinary and the SCO family, and the Mk II drive. It gives the fuel power, the fuel multiplier, the stock maximum fuel per jump and the neutron star's factor. `int_hyperdrive_size2_class1_free` is an alias, as in `power_plants`. No stock optimal mass is held.
- **`guardian_fsd_boosters`:** one row for each of the five boosters, with its bonus in light years: 4, 6, 7.75, 9.25 and 10.5 for size 1 to 5.
- **Sources.** Copied from EDDI at the pinned commit: `DataDefinitions/Module.cs` for the figures (take the numbers of its dictionaries, not what its code picks for a class 8 SCO code, which is another family's), `DataDefinitions/ModuleDefinitions.cs` for the codes, `EddiSpanshService/GalaxyPlotter.cs` for the factor. One value is written by hand, the 8E SCO's maximum fuel, 13.6, which coriolis-data and EDSY give alike: its row is in `hand_written_rows` and the column's note says which value and why. The manifest is true of every column.
- **The five ordinary class 8 rows are kept and marked:** a drive's value says that its maximum fuel rests on one source, with the reason. The next plan's answer warns of it. The table holds the mark as the organic tables hold theirs, in a column written by hand; its manifest entry names coriolis-data and EDSY, which agree in giving no figure.
- **By code,** in any form the journal writes one, each table gives its row, or says that it has none.
- **By a typed name,** a drive is found by its words, whatever their case, order and punctuation: its class and rating as one word, and the words of its family. The table's own names are `6A`, `6A SCO` and `8A Mk II` in form. The need: a model that names a drive types no constants from memory, and a name that fits none is refused with names to choose from.

| # | Typed | Finds |
|---|---|---|
| N1 | `6A SCO`, `6a sco`, `SCO 6A`, `6A FSD SCO`, `6A FSD (SCO)`, `6A Frame Shift Drive with Supercruise Overcharge`, `int_hyperdrive_overcharge_size6_class5` | `6A SCO` |
| N2 | `6A`, `6A FSD`, `6A Frame Shift Drive` | `6A`, the ordinary drive |
| N3 | `8A Mk II`, `8A MkII`, `8A SCO Mk II`, `8A Supercharge Optimized Frame Shift Drive with Supercruise Overcharge` | `8A Mk II` |
| N4 | `6F`, `9A SCO`, `6A Mk II`, `SCO`, `FSD`, `5A SCO V1`, `6A power plant`, an empty text | none; the closest names of the table, at most `match.MaxSuggestions`, when there are any |

- Every name of the table can also be asked for, in the table's order, and each finds its own row.

### Contract 3: the player's ship, `Tracker.JumpShip`

It takes a context and a ship's id or none, and answers for the ship flown or for the ship of the id. The need: the next plan's `app` turns the view into the `search` value of contract 4, since `searchtools` may not import `commander`, and words every reason, with how the player refreshes the value.

**The view** carries `Meta`, like every other; whose ship it is (`WhoseShip`) and its identity; the time of the loadout line, and of the latest module change after it, when there was one; the drive fitted, as its row of the table; and these figures, each known or not known with a reason: unladen mass, main tank, optimal mass, maximum fuel per jump and whether that is the table's or the drive's own, the booster's bonus, and the tonnes in the hold with their time. It also says whether a fuel scoop is fitted: yes, no or not known.

**How each figure is found**

- **Unladen mass and main tank** are those of the loadout line. After a module change they are still given, with the time of the change beside them, as `ship_loadout` does.
- **Optimal mass:** the `FSDOptimalMass` among the drive's own modified values, from the loadout line or a later roll, when those values are known and hold one. Else, when the drive is still the one of the loadout line and no roll has touched it since, the mass worked out from that line: from its `MaxJumpRange`, unladen mass, main tank, drive and booster, all as the line gave them, whatever changed since. Else it is not known.
- **Maximum fuel per jump:** the `MaxFuelPerJump` among the drive's own values; else the table's figure, when those values are known and hold none; else not known.
- **Booster:** the table's bonus for the booster now held; 0 when none is fitted, and 0 when the loadout line gave it as switched off. A module of a code no table holds is not taken for a booster. EDSY lists a limit of one booster in a ship.
- **Hold:** what `Tracker.Cargo` gives for the ship flown. For a ship in storage it is not known, because the journal follows the hold of the ship flown alone.
- **Fuel scoop:** yes when one is held. No only when every module held that is not cosmetic is in the module table and none is a scoop, and at least one module is held.

**The reasons** are a closed list, exported as the project's other closed lists are. It tells these apart: no loadout in any journal file; none in the last 180 days; not written yet; changed since the game's last loadout line; not given by that line; a code the server's table lacks; the hold of a ship that is not flown. A ship whose loadout is not held gives its identity, and the reason on every figure but the hold, so it is told apart from an id that is not one of the player's ships and from one that cannot be told, which give no ship.

**`State` gives the figures of the loadout for a ship's id,** from the same implementation, so that a replay can read them after each event (contract 5).

**Needs:** those of `Loadout` for the ship flown, without the power file's; those of `LoadoutOfShip` for an id. It reads `Cargo.json` and no other side file, and a view of a ship in storage carries no warning of it. The answer does not depend on what was asked before.

The cases. `L` is a loadout line of a stock 5A SCO drive (`int_hyperdrive_overcharge_size5_class5`), 400 t unladen, a main tank of 32 t, `MaxJumpRange` 33.452897, no booster.

| # | Journal | Optimal mass, maximum fuel, and the rest |
|---|---|---|
| J1 | `L` | 1,175 t worked out; 5.2 t, the table's; booster 0; no module change |
| J2 | `L` with a size 5 booster and `MaxJumpRange` 43.952897 | 1,175; 5.2; booster 10.5 |
| J3 | `L` with a main tank of 4 t and `MaxJumpRange` 30.144932 | 1,175; 5.2 |
| J4 | `L` with the drive engineered, its values giving `FSDOptimalMass` 1,800 and `MaxFuelPerJump` 5.72 | 1,800 and 5.72, both the drive's own, whatever the line's range |
| J5 | `L`, a roll on the drive giving `FSDOptimalMass` 1,500 | 1,500; 5.2; masses and tank the line's; the change's time is the roll's |
| J6 | `L`, a roll on the drive giving no `FSDOptimalMass` | not known, changed since; 5.2 |
| J7 | `L`, another drive bought into the slot | both not known, changed since; the drive is the new one |
| J8 | J7, then a roll giving `FSDOptimalMass` 1,500 | 1,500; the new drive's figure of the table |
| J9 | `L`, a drive retrieved from storage whose line names a blueprint | as J7 |
| J10 | `L`, a drive retrieved whose line names none | not known, changed since; the table's figure |
| J11 | `L`, the drive stored and a replacement fitted by the game | as J10, for the replacement |
| J12 | `L`, the drive's slot emptied by a sale, a store with no replacement or a mass store | both not known, changed since, and so is the drive |
| J13 | `L`, a size 5 booster bought into another slot | 1,175; 5.2; booster 10.5; a module change |
| J14 | J2's line, the booster sold | 1,175; 5.2; booster 0 |
| J15 | `L`, a swap of two other slots | as J1, with a module change |
| J16 | J7, then the game's next loadout line | all from the new line; no module change |
| J17 | `L`, a switch to a ship whose loadout is held, and back | each ship's own figures each time |
| J18 | `L`, a switch to a ship with no loadout line | the ship's identity; every figure not written yet |
| J19 | A ship in storage, by its id, also one in transit | its own figures; the hold not known, not the ship flown |
| J20 | J2's line with the booster switched off and `MaxJumpRange` 33.452897 | 1,175; booster 0 |
| J21 | `L` with the made-up drive code `int_hyperdrive_overcharge_size9_class5` | not in the table, both; engineered as in J4, both the drive's own |
| J22 | J2's line with the made-up booster code `int_guardianfsdbooster_size6` | not in the table, the booster and the optimal mass; engineered as in J4, 1,800 |
| J23 | `L` without `UnladenMass`, without `MaxJumpRange`, or J2 with `MaxJumpRange` 10.5 | the optimal mass not given by the line; engineered as in J4, 1,800 |
| J24 | An id that is no ship of the player's, and one that cannot be told | no ship, no figure, and the two apart |
| J25 | No loadout line in any file, and none inside the look-back | the ship's identity; every figure but the hold with that reason, the two apart |
| J26 | The ship flown, by its id | the same as with no id |

### Contract 4: the ship of a route, in `search`

- **A drive** is a plain value: its name, fuel power, fuel multiplier, maximum fuel per jump, neutron star's factor, and whether its maximum fuel rests on one source. Two drives are the same when their names are equal. The next plan's `app` fills it from `gamedata`, which neither `search` nor `searchtools` may import.
- **The player's ship** is a plain value with everything of contract 3's view: whose it is, its type's display name and id, the times of the loadout line, of the module change after it and of the hold, the drive, each figure with its reason when not known, whether the maximum fuel is the table's, and the scoop. It has no field for the name or the ident the player or the game gave the ship: what goes to Spansh is built from `search`'s values, and those two may never be sent. The next plan's `app` fills it, and `searchtools` words the reasons, held by a test that walks the closed list.
- **The typed figures,** each optional, with their limits as constants of `search`, so that the next plan's schema reads them:

| Figure | From | To |
|---|---|---|
| unladen mass | 1 t | 100,000 t |
| main tank | 0.1 t | 10,000 t |
| jump range, the game's MAX figure | `MinJumpRangeLY`, 1 ly | 1,000 ly |
| optimal mass | 1 t | 1,000,000 t |
| maximum fuel per jump | 0.1 t | 1,000 t |
| fuel power | 1 | 5 |
| fuel multiplier | 0.001 | 0.1 |
| Guardian booster's bonus | 0 | 100 ly |
| neutron star's factor | 1 | 10 |
| cargo, whole tonnes | 0 | 100,000 t |

- **Whether a ship is needed** is one question of `search`: yes when a ship is named by its id, and otherwise yes exactly when a needed figure is neither typed nor given by a named drive. Needed are the unladen mass, the main tank, the fuel power, the fuel multiplier, the maximum fuel per jump, and a jump range or an optimal mass. The question itself refuses what the typed figures alone show to be wrong, the first kind of refusal below. The need: the next plan asks the journals only when the answer is yes, and refuses such figures before it reads anything.
- **The complete ship** is one function: the typed figures, the player's ship or none, a named drive or none go in. Out come the nine figures of the table below with their origins, the drive by name when it has one, the two ranges of contract 1, and whether the maximum fuel used rests on one source; or a typed refusal.
- **The drive in force is the ship's own** unless one of these holds: no ship is given; a drive is named and the ship's is another or not known; a typed fuel power or fuel multiplier differs from the ship's drive's; or all three drive figures are typed and one differs from the ship's. A figure that is not known differs from nothing. A typed maximum fuel alone is a what-if on the ship's own drive, since engineering can change it.
- **Where each figure comes from,** the first that applies:

| Figure | 1 | 2 | 3 | Else |
|---|---|---|---|---|
| unladen mass, main tank | typed | the ship's | | missing |
| fuel power, multiplier | typed | the named drive's | the ship's own drive's, when in force | missing |
| maximum fuel per jump | typed | the ship's own, when its own drive is in force and the figure is known | the named drive's | missing |
| neutron star's factor | typed | the named drive's | the ship's own drive's, when in force | 4, a default, with no ship or with another drive in force; missing otherwise |
| booster's bonus | typed | the ship's | | 0, a default, with no ship; missing otherwise |
| cargo | typed | the ship's | | 0, a default |
| optimal mass | typed, or worked out from the typed range | the ship's, when its own drive is in force | | missing, as "a jump range or an optimal mass" |

- **The origins** are a closed list: typed; the ship; the drive table; worked out from the typed range; a default. A power, multiplier or factor of a drive in the table, and a maximum fuel that is not the drive's own value, are the drive table's, the ship's own drive included. A defaulted hold keeps the ship's reason, so that an answer can say why it counts as empty.
- **A typed range** changes the optimal mass alone, worked out with the masses, tank, drive and booster in force. The MAX range that results is the typed one.
- **The refusal** is one typed error of `search`'s own, whose kinds and figures are closed lists. In this order, each naming everything of its kind at once: figures outside their limits, and a range and an optimal mass typed together; a ship that is not the player's or cannot be told, whatever is typed; missing figures, each with its reason: one of the ship's, or that no ship was read, or that it belongs to another drive than the ship's; and a range that the booster alone reaches, naming both.

The cases. Ship `S`: 400 t unladen, a main tank of 32 t, a 5A SCO of its own with 5.2 t of the table and an optimal mass of 1,800 t, a booster of 10.5 ly, 16 t in the hold. `F`: 300 t unladen, a main tank of 16 t and a jump range of 30 ly, typed. Ranges are MAX and full tank, in light years.

| # | Typed, named, ship | Result |
|---|---|---|
| S1 | nothing; `S` | all of `S`; 61.747 and 56.851 |
| S2 | range 40; `S` | optimal mass 1,036.158, worked out; 40 and 37.182 |
| S3 | range 40, optimal mass 1,000; `S` | refused: both |
| S4 | `5A SCO` named; `S` | as S1 |
| S5 | `6A SCO` named; `S` | refused: a range or an optimal mass, another drive |
| S6 | `6A SCO` named, range 45; `S` | 2.6, 0.013, 8.3 and 4 of the drive table; optimal mass 1,174.628; booster and hold of `S`; 45 and 41.943 |
| S7 | `8A Mk II` named, optimal mass 4,670; `S` | factor 6 of the drive table; 160.216 and 146.447 |
| S8 | maximum fuel 5.72; `S` | optimal mass still the ship's; 63.712 and 58.690 |
| S9 | fuel power 2.6; `S` | refused: multiplier, maximum fuel, and a range or an optimal mass, another drive |
| S10 | 2.6, 0.013 and 8.3 typed; `S` | refused: a range or an optimal mass, another drive |
| S11 | S10 with range 45; `S` | as S6, the three typed and the factor 4 a default |
| S12 | 2.45, 0.013 and 5.2 typed; `S` | as S1, the three typed; the factor of the drive table |
| S13 | 2.45, 0.013 and 5 typed; `S` | refused as S10 |
| S14 | nothing; `S` after its drive was bought (optimal mass and maximum fuel not known) | refused: maximum fuel, and a range or an optimal mass, changed since the loadout line |
| S15 | range 40; the ship of S14 | refused: maximum fuel |
| S16 | `5A SCO` named, range 40; the ship of S14 | maximum fuel 5.2 of the drive table; 40 and 37.182 |
| S17 | `5A SCO` named, range 40; `S` with no drive held | as S16 |
| S18 | range 10.5; `S` | refused: the range and the booster |
| S19 | booster 0; `S` | 51.247 and 46.351 |
| S20 | cargo 0; `S` | 61.747 and 58.568 |
| S21 | nothing; `S` in storage, and `S` flown with its hold not written yet | hold 0, a default with its reason; 61.747 and 58.568 |
| S22 | `F`, `5A SCO` named; no ship | no ship needed; optimal mass 793.671; booster 0, cargo 0, defaults; 30 and 28.975 |
| S23 | `F`, 2.45, 0.013 and 5.2 typed; no ship | as S22, the factor 4 a default |
| S24 | `F` without the tank, `5A SCO` named | a ship is needed; completed with none, refused: the main tank alone |
| S25 | `F`, `5A SCO` named, the id of `S` | a ship is needed; booster and hold of `S`; optimal mass 515.886; 30 and 28.426 |
| S26 | `F`, `5A SCO` named, the id of a ship in storage whose loadout is not held | refused: the booster alone, with the ship's reason; with a booster typed, accepted with a hold of 0 |
| S27 | `F`, `5A SCO` named, an id that is not the player's, and one that cannot be told | refused as such, the two apart |
| S28 | `8A` named, range 40; `S` | the maximum fuel rests on one source; with a maximum fuel typed it does not |
| S29 | nothing; `S` with a booster the table lacks | refused: the booster, not in the table; with it typed, accepted |
| S30 | nothing; `S` with a drive the table lacks, engineered | refused: power, multiplier, maximum fuel and factor, not in the table; with the four typed, the ship's optimal mass |
| S31 | each figure below its limit, above it, and, where its type allows, not a number and infinite | refused, naming it; two such at once, both named |
| S32 | `5A SCO` named; `S` whose drive has a maximum fuel of its own, 5.72 | 5.72, the ship's; 63.712 and 58.690 |

### Contract 5: the journal check, `TestLiveJumpFigures`

Behind `-journal`, in the form of the loadout replay: a function over a folder, one `commander.State` driven one event at a time, one line that holds `live jump figures:` and counts only. Needed because no tool shows the figures yet, so this is the proof that they are the game's.

After each loadout line applied, the figures `State` gives for the line's ship are judged. A line is counted in one of six, the first that applies:

- `set_aside`: a figure needed for the range is not known, the drive is switched off, or the drive is engineered and its values give no optimal mass.
- `small_tank`: the main tank holds less than one jump's fuel.
- `booster_off`: a booster is fitted and switched off.
- `one_source`: the maximum fuel used is the table's and rests on one source.
- `engineered`: the MAX range of `jumprange` from the figures is compared with the line's own `MaxJumpRange`; `engineered_agreeing` counts those within 1 part in 100,000.
- `stock`: the optimal mass worked out is compared with that of the first such line of the same drive, whatever the ship; `stock_agreeing`, within the same. `stock_drives` counts the kinds of drive.

For an engineered or stock line whose ship already had a loadout held, `held` counts it, and the optimal mass and maximum fuel that `State` gave just before the line are compared with those just after: `held_not_known` when either was not known, else `held_agreeing` when both agree within the same. `rolled` counts the held lines with a roll on the drive since the line before.

- **It passes when** `engineered_agreeing` equals `engineered`, `stock_agreeing` equals `stock`, and `held_agreeing` and `held_not_known` add up to `held`; and `engineered`, `stock` and `rolled` are each above 0, or nothing was tested.
- **Any of `set_aside`, `small_tank`, `booster_off`, `one_source` and `held_not_known` may be other than zero** and is no failure: each is something the owner can bring about in one evening's play, and nothing has measured the game's figure for a small tank, a switched-off booster or an ordinary class 8 drive. A failure names a figure of the check and counts, never a ship, a drive or a value.

### Contract 6: the symbol check and the cross-check

Needed so that a drive or booster a game update adds, and a figure that is wrong, is noticed before a route is plotted on it.

- `TestLiveSymbols` gains the lists `frame_shift_drives` and `guardian_fsd_boosters`: every such module fitted on a loadout line is in its table, by the module's kind in the module table. As in the other lists, the code of one the table lacks may be printed.
- `TestCrossCheck` gains a subtest of each name. `frame_shift_drives` compares power, multiplier and maximum fuel with coriolis-data (`modules/standard/frame_shift_drive.json`) and EDSY, and fails on a drive code of FDevIDs' `outfitting.csv` that the table lacks. The rows a source has no figures for must be exactly the five marked ones; when a source gains one, it is compared like any other. `guardian_fsd_boosters` compares the bonus with both sources (`modules/internal/guardian_fsd_booster.json`). Each logs its line as `power_plants` does, `compared=` and `edsy_compared=` among its figures. No difference is accepted today.

### Contract 7: the documents

- `CLAUDE.md`: a line for `internal/jumprange` in "Package layout"; `|JumpFigures` in the first journal command of "Commands"; and in "When the game updates", in step 3 where the figures of the tables `frame_shift_drives` and `guardian_fsd_boosters` are read, and that a new row's figures are replayed against the game's own range before they are trusted, since EDDI's class 8 SCO rows were wrong, and in step 6 what the line `live jump figures:` shows. The file stays a map: no rule of a package goes there.
- `internal/livecheck/doc.go`: the same command, the new check, the two lists and the two subtests. `internal/gamedata/doc.go`, `internal/commander/doc.go` and `internal/search/doc.go`: contracts 2, 3 and 4, and every count or list there that they make incomplete, "thirteen tables" and the list of questions that read the whole look-back among them.

## Traps

- No test, rule or Validation step is weakened to get a pass, and a failure caused by something outside the repository is reported, not worked around. An existing test changes only where it asserts what this plan says it replaces, and each such change is recorded with the adjustments. Any other failing test is a defect in the work.
- A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it.
- **No personal data enters the repository:** no commander name, account id, ship name or ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. Fixtures are built by hand, with made-up ships and figures. The figures of this plan's cases are made up.
- A wrong tool description is a defect, not a nit. This plan changes none; the sentence of `ship_loadout` that no laden range is worked out stays true and stays.
- **Work the stock optimal mass out when the loadout line is applied.** Later module lines overwrite the slots, and the line's range belongs to the modules it was written with.
- **EDDI's optimal masses are not copied,** not even as a check: the class 8 SCO ones are wrong.
- **coriolis-data lists pre-engineered V1 drives under the ordinary drive's code,** one of them, the 5A SCO, with the multiplier 0.012, and a placeholder, `int_missing_hyperdrive`. The cross-check passes over both, as it does over `int_missing_powerplant`. The 0.013 of the table is what the game's own range confirms. EDSY's lines of the ordinary class 8 drives are commented out with empty figures and must not be read as 0.
- **No value is added to `commander.Known` or to `search.Problem`.** The words for each live in `statetools` and `searchtools`, which this plan does not change. A reason or a refusal they lack gets a type of its own.
- **`internal/gamedata`'s tests count the tables on purpose:** `TestTableIntegrity`, the two maps of loads in `table_test.go` and `TestLoadersRejectBadFiles` gain the two tables. `TestEveryPackageIsListed` fails until the new package has its row.
- **`TestGameNewerThanChecked/every_view` stays at 20 questions,** and `TestMarketFileIsReadByTheMarketQuestionAlone` does not see the new one either: both ask only questions that take a context alone. `JumpShip` needs its own test of the newer-game warning, and joins `TestNoViewHoldsTheAccountID` by hand.
- No doc comment says that no tool uses the new code yet. The next plan makes that false and has no reason to open these packages.
- Units: the table's multiplier is EDDI's constant divided by 1,000.

## Out of scope

- The tool, its texts, its scenarios, the wiring in `app`, and everything sent to Spansh: the next plan's.
- A laden range in `ship_loadout`, and reading a pasted EDSY or Coriolis build: `docs/decisions.md` lists both as not planned.
- The strength of FSD injections and a ship already supercharged: settings of a plot, not figures of the ship.
- A stock optimal mass for a drive that was changed since the loadout line. It is not known until the game writes the next line.
- Whether a switched-off booster counts in the game's figure. It gives no bonus here, as EDSY has it, which at worst plots jumps shorter than the ship can make.
- `docs/status.md`, `docs/decisions.md`, `docs/plans/` and `docs/research/`: the session writes the record of the run.

## Acceptance criteria

| # | Criterion | Proven by |
|---|---|---|
| 1 | The formula gives A1 to A6, and stands in one package. | Steps 7 and 21 |
| 2 | The tables hold 71 drives and 5 boosters with the figures of contract 2, the manifest is true of each column, and N1 to N4 hold. | Steps 8 and 17 |
| 3 | `JumpShip` gives J1 to J26, the scoop and the hold, and the same answer whatever was asked before. | Step 9 |
| 4 | The rules give S1 to S32, and the question whether a ship is needed always agrees with the refusal. | Step 10 |
| 5 | On the real journals the figures give the game's own range, each stock drive one optimal mass, and a changed drive the next line's figures; and the check fails when it should. | Steps 11 and 14 |
| 6 | The tables agree with the public ones. | Step 17 |
| 7 | The import rows are as stated, and coverage holds. | Step 12 |
| 8 | No text a model reads changed, and every existing check passes. | Steps 4, 6, 13, 15 and 16 |
| 9 | The documents say what is built. | Step 20 |

## Suggested split

A first. B and C need A and not each other. D needs A and B.

| Part | Files | Done when | Model |
|---|---|---|---|
| A. The formula and the tables | `internal/jumprange`, `internal/gamedata`, `internal/archtest/rules_test.go`, `NOTICE` | Criteria 1 and 2, but for the network | Opus: it decides how a typed name is read, and the manifest has to be true of each column |
| B. The player's ship | `internal/commander` | Criterion 3 | Opus: it decides what is known after each module line |
| C. The rules | `internal/search` | Criterion 4 | Opus: every later answer about a ship rests on them |
| D. The checks and `CLAUDE.md` | `internal/livecheck`, `CLAUDE.md` | Criteria 5, 6 and 9 | Opus: what is asserted and what is only reported must be worked out apart from the code it checks |

Estimated added lines: about 4,000, of which 1,000 code, 250 tables and manifest, 350 doc comments and 2,400 tests.

## Before running the validation

- Run every command from the root of this cycle's worktree, in Git Bash, never PowerShell or cmd, with paths written `C:/...`.
- `go build`, `go test` and fuzzing run in the foreground with the Bash tool's timeout at 600000 ms, never in the background, and never with `-race`: this PC has no C compiler.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's own programs and may be running. No step stops, builds or looks for either. The build to test is `bin/elite-mcp-dev.exe`.
- Steps 13 to 16 read the real journal folder of this PC, read-only. If a test says that the folder was not found, that step could not run; it has not failed. Step 17 uses the network, read-only. If a source cannot be reached, the step could not run; it has not failed. No step calls Spansh.
- **Steps 7 to 11 list behaviours, each an input and its result.** For each one, find the test that proves it in the package named, by reading the test: it must set up that input and compare that result, so that it would fail with the result changed. Run it by name with `-count=1 -v` and require its own `--- PASS:` line, a subtest's line where the case is a subtest. Several cases may be run in one command. A behaviour with no such test, or whose case has no pass line of its own, fails the step.
- A line that a test logs carries a `file.go:NN:` prefix, so a step says that a line "holds" a text. `grep -c` exits 1 when it prints `0`; where `0` is the expected count, that is a pass.

## Validation

1. Run `go build ./...`. It exits 0.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/app internal/scenarios internal/searchtools internal/statetools internal/spansh internal/upstream internal/match internal/toolkit internal/config internal/engineering internal/journal internal/mcptest internal/buildinfo cmd README.md docs go.mod go.sum THIRD_PARTY_LICENSES.txt`. It exits 0 and prints nothing: no tool, text, schema or recorded answer changed.
7. In `internal/jumprange`, with fuel power 2, fuel multiplier 0.01, maximum fuel 1 t, optimal mass 100 t and unladen mass 99 t, each as "Before running the validation" says:
    - a main tank of 4 t, no cargo, no booster: MAX 10 ly, full tank 9.708738;
    - the same with a booster of 4 ly: 14 and 13.708738;
    - the same with 17 t of cargo and no booster: 10 and 8.333333;
    - a main tank of 0.25 t: both 5.037783, the fuel of a jump being the tank's;
    - the optimal mass from a MAX of 10 with no booster, and from 14 with 4 ly: 100 t both times;
    - the optimal mass from a MAX of 4 with a booster of 4 ly: none;
    - a zero, a negative number, a NaN and an infinity where the formula divides by the value or takes its root: no result.
8. Run `go test ./internal/gamedata -count=1 -v -run '^(TestTableIntegrity|TestManifestNamesOnlyAllowedSourcesForCopies|TestNothingLoadsBeforeFirstUse|TestTablesLoadOnce|TestLoadersRejectBadFiles)$'`. The output has a `--- PASS:` line for each of the five tests, for `TestTableIntegrity/frame_shift_drives` and for `TestTableIntegrity/guardian_fsd_boosters`, and no `--- FAIL` line. Then, in `internal/gamedata`, each as "Before running the validation" says:
    - the drive table has 71 rows, and the five boosters give 4, 6, 7.75, 9.25 and 10.5 ly for size 1 to 5;
    - by code: 5A SCO gives power 2.45, multiplier 0.013, maximum fuel 5.2, factor 4; 8E SCO (`int_hyperdrive_overcharge_size8_class1`) gives maximum fuel 13.6; `int_hyperdrive_overcharge_size8_class5_overchargebooster_mkii` gives 2.5025, 0.011, 6.8 and factor 6; `int_hyperdrive_size2_class1_free` gives the 2E row; a wrapped code with capitals is found; a code the table lacks is not;
    - exactly the five ordinary class 8 drives are marked as resting on one source;
    - `6A SCO`, `6a sco`, `SCO 6A`, `6A FSD SCO`, `6A FSD (SCO)`, `6A Frame Shift Drive with Supercruise Overcharge` and `int_hyperdrive_overcharge_size6_class5` each find `6A SCO`;
    - `6A`, `6A FSD` and `6A Frame Shift Drive` each find the ordinary 6A;
    - `8A Mk II`, `8A MkII`, `8A SCO Mk II` and `8A Supercharge Optimized Frame Shift Drive with Supercruise Overcharge` each find the Mk II drive;
    - `6F`, `9A SCO`, `6A Mk II`, `SCO`, `FSD`, `5A SCO V1`, `6A power plant` and an empty text find none, and `9A SCO` is given at most five names of the table to choose from;
    - each of the 71 names finds its own row.
   Then read the entry `frame_shift_drives` of `internal/gamedata/data/manifest.json`: `hand_written_rows` holds `int_hyperdrive_overcharge_size8_class1`, and the note of the column of the maximum fuel says which value was written by hand and from which sources.
9. Run `go test ./internal/commander -count=1 -v -run '^(TestGameNewerThanChecked|TestNoViewHoldsTheAccountID|TestMarketFileIsReadByTheMarketQuestionAlone|TestShipFiguresAreNotRecomputed|TestWhatAPatchCannotKnow|TestLoadoutOfShip)$'`. The output has a `--- PASS:` line for each of the six tests and for `TestGameNewerThanChecked/every_view`, and no `--- FAIL` line; `grep -c "len(got) != 20" internal/commander/game_version_test.go` prints `1`. Then, in `internal/commander`, each as "Before running the validation" says. `L` is a loadout line of a stock 5A SCO drive, 400 t unladen, a main tank of 32 t, `MaxJumpRange` 33.452897, no booster:
    - `L`: optimal mass 1,175 t, maximum fuel 5.2 t from the table, booster 0, no module change;
    - `L` with a size 5 booster and `MaxJumpRange` 43.952897: 1,175, booster 10.5; with a main tank of 4 t and `MaxJumpRange` 30.144932: 1,175;
    - `L` with the drive engineered, `FSDOptimalMass` 1,800 and `MaxFuelPerJump` 5.72: 1,800 and 5.72, the drive's own;
    - a roll on the drive after `L` giving `FSDOptimalMass` 1,500: 1,500 and 5.2, the masses and the tank the line's, the time of the change the roll's; a roll giving none: the optimal mass not known, changed since;
    - another drive bought into the slot: optimal mass and maximum fuel not known, changed since; then a roll giving 1,500: 1,500 and the table's maximum fuel;
    - a drive retrieved from storage whose line names a blueprint: both not known; one whose line names none, and a replacement the game fits at a store: the optimal mass not known, the maximum fuel the table's;
    - the drive's slot emptied by a sale, by a store with no replacement and by a mass store: the drive and both figures not known, changed since;
    - a size 5 booster bought after `L`: 1,175 still, booster 10.5; the booster sold after its line: 1,175 still, booster 0; a swap of two other slots: nothing but the time of the change;
    - the next loadout line after a purchase of a drive: every figure from the new line, no module change;
    - a switch to a ship whose loadout is held, and back: each ship's own figures; a switch to one with no loadout line: its identity, and every figure not written yet;
    - a ship in storage and one in transit, by id: its own figures, the hold not known because the ship is not flown, no warning of a side file;
    - a booster switched off on the line, with `MaxJumpRange` 33.452897: booster 0 and 1,175;
    - the drive code `int_hyperdrive_overcharge_size9_class5`: the drive, its maximum fuel and a stock optimal mass not in the table; the booster code `int_guardianfsdbooster_size6`: the booster and a stock optimal mass not in the table; in both, an engineered drive keeps its own 1,800;
    - `L` without `UnladenMass`, without `MaxJumpRange`, and with a size 5 booster and `MaxJumpRange` 10.5: the optimal mass not given by the line; an engineered drive keeps its own;
    - an id that is no ship of the player's, and one that cannot be told: no ship, no figure, the two apart; an id of 0 is an id; the ship flown by its id: the same as with none;
    - no loadout line in any file, and none inside the look-back: the ship's identity, and that reason on every figure but the hold, the two apart;
    - the fuel scoop: yes with one fitted; no with every module in the table and none a scoop; not known with none and a module, not cosmetic, whose code the table lacks, and not known with no module listed;
    - the hold: `Cargo.json` with 16 t gives 16 with the file's time; with no file and no line that lists it, not written yet;
    - the same answer after a question that walks further back;
    - a newest file of a newer game version gives one newer-game warning, for the ship flown and for an id;
    - the closed list of reasons holds each reason named above, once.
10. In `internal/search`, each as "Before running the validation" says. Ship `S`: 400 t unladen, a main tank of 32 t, a 5A SCO of its own with 5.2 t of the table and an optimal mass of 1,800 t, a booster of 10.5 ly, 16 t in the hold. `F`: 300 t unladen, a main tank of 16 t and a range of 30 ly, typed. Two ranges are MAX and full tank. Each accepted case also compares the origin of every figure:
    - S1: nothing typed, `S`: 61.747 and 56.851;
    - S2: range 40, `S`: optimal mass 1,036.158, worked out; 40 and 37.182;
    - S3: range 40 and optimal mass 1,000, `S`: refused, naming both;
    - S4: `5A SCO` named, `S`: as S1;
    - S5: `6A SCO` named, `S`: refused, a range or an optimal mass missing, another drive;
    - S6: `6A SCO` named, range 45, `S`: optimal mass 1,174.628, factor 4, booster 10.5, hold 16; 45 and 41.943;
    - S7: `8A Mk II` named, optimal mass 4,670, `S`: factor 6; 160.216 and 146.447;
    - S8: maximum fuel 5.72, `S`: optimal mass still the ship's 1,800; 63.712 and 58.690;
    - S9: fuel power 2.6 alone, `S`: refused, naming the multiplier, the maximum fuel, and a range or an optimal mass;
    - S10: 2.6, 0.013 and 8.3 typed, `S`: refused, a range or an optimal mass; S11: with range 45: 45 and 41.943, factor 4 a default;
    - S12: 2.45, 0.013 and 5.2 typed, `S`: 61.747 and 56.851, factor 4 of the drive table; S13: 2.45, 0.013 and 5: refused, a range or an optimal mass;
    - S14: `S` after its drive was bought, nothing typed: refused, naming the maximum fuel, and a range or an optimal mass, with the reason changed since; S15: range 40: refused, the maximum fuel alone; S16: `5A SCO` named and range 40: maximum fuel 5.2 of the drive table; 40 and 37.182;
    - S17: `S` with no drive held, `5A SCO` named, range 40: 40 and 37.182;
    - S18: range 10.5, `S`: refused, naming the range and the booster;
    - S19: booster 0, `S`: 51.247 and 46.351; S20: cargo 0, `S`: 61.747 and 58.568;
    - S21: `S` in storage, and `S` flown with its hold not written yet: hold 0, a default with its reason; 61.747 and 58.568;
    - S22: `F` with `5A SCO` named: no ship needed; without one, optimal mass 793.671, booster 0 and cargo 0 as defaults; 30 and 28.975; S23: the same with 2.45, 0.013 and 5.2 typed in place of the name: factor 4 a default;
    - S24: `F` without its tank, `5A SCO` named: a ship is needed; completed with none, refused, naming the main tank alone;
    - S25: `F`, `5A SCO` named and the id of `S`: a ship is needed; booster 10.5 and hold 16 of `S`; optimal mass 515.886; 30 and 28.426;
    - S26: `F`, `5A SCO` named and the id of a ship in storage whose loadout is not held: refused, naming the booster alone; with a booster typed, accepted with a hold of 0;
    - S27: `F`, `5A SCO` named and an id that is not the player's, and one that cannot be told: refused, the two apart;
    - S28: `8A` named, a drive marked as resting on one source, range 40, `S`: the complete ship says so; with a maximum fuel typed it does not;
    - S29: `S` with a booster not in the table: refused, naming it; with a booster typed, accepted;
    - S30: `S` with a drive not in the table and its own optimal mass and no known maximum fuel: refused, naming the power, the multiplier, the maximum fuel and the factor; with the four typed: 61.747 and 56.851 for 2.45, 0.013, 5.2 and 4;
    - S31: each figure below its limit, above it, and, where its type allows, not a number and infinite: refused, naming it; two at once: both named;
    - S32: `5A SCO` named, `S` with a maximum fuel of its drive's own, 5.72: 5.72 with the ship as its origin; 63.712 and 58.690;
    - over every set of the ten typed figures without a range and an optimal mass together, with a drive named and with none: no ship is needed exactly when completing the ship with none names nothing missing;
    - a typed range comes back as the MAX range, over a grid of masses, tanks, boosters and drives that holds a tank smaller than one jump's fuel;
    - the question whether a ship is needed, asked with no ship, refuses S3 and each figure of S31 as completing the ship does;
    - the closed lists of figures, origins, reasons and refusals each hold every value once.
   Then read the type that holds the player's ship: it has no field for the name or the ident of the ship.
11. In `internal/livecheck`, run `go test ./internal/livecheck -count=1 -v -run '^(TestLiveJumpFiguresLogic|TestLiveSymbolsLogic|TestCrossCheckLogic)$'`. The output has a `--- PASS:` line for each of the three tests and no `--- FAIL` line; neither the real journal folder nor the network is used. Then find, as "Before running the validation" says, a subtest with its own pass line for each of these: a matching folder built by hand passes; the check fails when an engineered line's `MaxJumpRange` is not what its figures give, when two lines of one stock drive give two optimal masses, when the figures held after a roll are not the next line's, and when no line is engineered or no drive was rolled; a small tank, a switched-off booster and an ordinary class 8 drive, each with a range that does not agree, are counted and do not fail it; `Tracker.JumpShip`, asked through the real reader over a folder built by hand with a loadout line, a roll and a `Cargo.json`, gives the roll's optimal mass and the hold; a drive and a booster the tables lack are named by the symbol check; and each of the two cross-checks fails on a figure that differs, on a drive code only FDevIDs lists, and on a row no source has that is not marked, and passes over the V1 entry and `int_missing_hyperdrive`.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Run `git diff origin/feat/searches -- internal/archtest/rules_test.go` and read it: it adds the row of `internal/jumprange`, which allows no import, adds `internal/jumprange` to the rows of `internal/commander`, `internal/search` and `internal/livecheck`, and changes no other row. Then, foreground, timeout 600000 ms, run `go test -count=1 -cover ./internal/jumprange ./internal/gamedata ./internal/commander ./internal/search`. Each line reports coverage of 95.0% of statements or more.
13. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these two, which are independent: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe` and `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^older$' -v -args -exe=bin/elite-mcp-dev.exe`. Each exits 0, with a `--- PASS: TestProcess` line and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp-dev.exe`. The output has a `--- PASS:` line for each of the three tests and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe`. It reads the real journal folder through the built program. The output has a `--- PASS: TestLiveState` line, no `--- SKIP` line and no `--- FAIL` line.
14. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^TestLiveJumpFigures$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for the test, no `--- SKIP` line and no `--- FAIL` line, and one line that holds `live jump figures:`. On it `engineered=` is 153 or more and equals `engineered_agreeing=`; `stock=` is 88 or more and equals `stock_agreeing=`; `stock_drives=` is 6 or more; `rolled=` is 9 or more; and `held_agreeing=` and `held_not_known=` add up to `held=`, which is 236 or more. When this plan was written `held_not_known=` was 3 and `set_aside=`, `small_tank=`, `booster_off=` and `one_source=` were 0; any of these five may be higher and that is no failure. The line holds no ship, drive code or value. Record it.
15. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, in the foreground with a timeout of 600000 ms; each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line. The first command's output has a `--- PASS:` line for `TestLiveJumpFigures`, and lines that hold `live symbols frame_shift_drives: seen=` with a number above 0 and `unknown=0`, and `live symbols guardian_fsd_boosters: seen=` with `unknown=0`.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: the work stops for the owner.
17. Run `go test ./internal/livecheck -count=1 -run '^TestCrossCheck$' -v -args -network`. It downloads public tables into memory, read-only. The output has a `--- PASS:` line for `TestCrossCheck/frame_shift_drives` and `TestCrossCheck/guardian_fsd_boosters` and no `--- FAIL` line. On the line that holds `cross-check frame_shift_drives:`, `compared=` and `edsy_compared=` are each 66 or more and `differences=0`; on the one that holds `cross-check guardian_fsd_boosters:`, both are 5 and `differences=0`. A failing subtest of another table, on a row this plan did not change, is a change of the outside source: report it, change nothing for it, and count the step as passed when the two new subtests pass.
18. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
20. Run each command and compare what it prints.
    - `grep -c 'jumprange' CLAUDE.md internal/commander/doc.go internal/search/doc.go internal/livecheck/doc.go`: four lines, each ending in 1 or more.
    - `grep -c '|JumpFigures' CLAUDE.md internal/livecheck/doc.go` and `grep -c 'live jump figures:' CLAUDE.md internal/livecheck/doc.go`: two lines each, each ending in 1 or more.
    - `grep -c 'JumpShip' internal/commander/doc.go`: 1 or more.
    - `grep -c 'frame_shift_drives' internal/gamedata/doc.go internal/gamedata/data/manifest.json internal/livecheck/doc.go NOTICE CLAUDE.md` and the same with `guardian_fsd_boosters`: five lines each, each ending in 1 or more.
    - ``sed -n 's#^//[ ]\{0,1\}##p' internal/gamedata/doc.go | tr '\n' ' ' | grep -c 'thirteen tables'``: `0`. `grep -c 'one figure of a' internal/gamedata/powerplants.go`: `0`.
21. Run `grep -rl 'math\.Pow(' internal cmd --include='*.go' | grep -v '_test\.go$'`. It prints at least one line, and every line starts with `internal/jumprange/`. Then read the new code of `internal/commander` and `internal/search`: each range and each optimal mass worked out there is a call into `internal/jumprange`.
