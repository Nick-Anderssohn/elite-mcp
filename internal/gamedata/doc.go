// Package gamedata holds the game facts the journal does not state outright,
// and owns the normal form of a game symbol.
//
// Its rules: the normal form of a symbol; which vessel codes of a login name
// something other than the player's ship; how a module code gives its class,
// rating, mount and size; what kind of slot a slot name is; a material's cap
// from its grade; and the order of game versions, with the version the server
// was last checked against.
//
// Its lists in code, beside the module groups: the kinds of module the game
// has removed, and the kinds whose engineering no source read settles, each
// with its update. Beside the synthesis table: the kinds of synthesis that
// another source lists and the table lacks, with the date of its list.
//
// Its tables: module names with their groups, stock power plant capacities,
// star classes, materials with their category, grade and trader group, the
// engineers and who works on what, the engineering blueprints with their
// recipes by grade, the experimental effects with theirs, the names of the
// pilot ranks, the codes of the commodities of the Powerplay category, the
// synthesis recipes by kind and grade, the organic species with their base
// value and genus, the genera of organic species with their English names,
// the frame shift drives with the figures a jump depends on, and the Guardian
// FSD boosters with their bonus. Each table is a file under data/,
// embedded in the binary and read once at its first use, with an entry in
// data/manifest.json that says where its values came from. table.go describes
// the pattern; a new table follows it: a data file, a tableDef added to
// tableDefs, a manifest entry, and a subtest of TestTableIntegrity.
//
// It imports match, to look a typed name up loosely, and nothing else of the
// project: no file access but its own embedded files, and no MCP.
//
// # The rules, lists and tables in full
//
// In full, it holds the game facts the journal does not state outright: the
// normal form of a game symbol (`Normalize`); which vessel codes are not the
// player's ship (`VesselKindOf`); what kind of slot a slot name is
// (`SlotKindOf`, a rule); how a module code gives its class, rating, mount and
// size (a rule); a material's cap, 350 − 50 × grade, worked out and stored
// nowhere, and none for a row whose grade is in doubt (`MaterialCap`, a rule),
// with the largest of them (`MaxMaterialCap`); the kinds of module the game
// has removed, each with the update that removed it, one list in code beside
// the groups, from Frontier's update notes, today the Kill Warrant Scanner,
// removed in 4.5.0.0 (`RemovedIn`, `RemovedKinds`), whose rows every table
// keeps and every lookup answers for as before; beside it, in
// `unknown_engineering.go`, one more list in code, the kinds of module whose
// engineering no source read settles, each with the update that added it,
// today the Scanner Scrambler, the Manifest Scan Neutraliser, the FSD
// Destabiliser Mine Launcher and the Emissions Sink Stabiliser, added in
// 4.5.0.0 (`EngineeringNotKnown`, `KindsOfUnknownEngineering`): each has rows
// in the module table and none in the table of who works on what or in the
// blueprints table, is not a removed kind, and leaves the list when a source
// settles its engineering; the order of game versions, in one place
// (`VersionAtLeast`, number by number from the left, a number left out
// counting as 0, and false for a text that is not such numbers);
// `CheckedGameVersion`, the newest version of the game the tables and the
// texts that state the game's rules were checked against, today `4.5.0.0`,
// raised only when everything an update changed has been followed; and
// `NewerUpdateThanChecked`, whether a version's first three numbers are above
// the checked version's, so a hotfix, which changes the fourth alone, is not
// newer; three rules of Powerplay and reputation, in `powerplay.go`, each in
// code with a comment that says whose rule it is, where it was read and on
// what date, none a table and nothing copied: the weekly cycle
// (`PowerplayCycleStart`, the latest Thursday 07:00:00 UTC at or before a
// time, in UTC whatever its zone, a cycle holding its start and not its end,
// and `PowerplayCycleLength`, seven days, from Frontier's notes on the weekly
// maintenance), the merits of a rank (`PowerplayRankMerits`, 0, 2,000, 5,000,
// 9,000 and 15,000 for ranks 1 to 5 and 8,000 more for each rank above, none
// below rank 1 or above 1,000,000, so that no sum overflows, and its inverse
// `PowerplayRankOf`, the community's rule, Frontier having published none),
// and the bands of a reputation with a superpower (`ReputationBand`, hostile
// below -90, unfriendly from -90, neutral from -35, cordial from 4, friendly
// from 35 and allied from 90, none below -100, above 100 or for a value that
// is not a number, and `ReputationBands`, the six words lowest first, from
// Frontier's journal manual, which gives each threshold to two bands, the rule
// giving it to the higher); and fifteen tables: module names with their groups
// (`ModuleByCode`, and `FindModule` and `FindModuleGroup` for a typed name,
// matched loosely through `match`; `ModuleGroupNamed` for the one kind whose
// own name a word is, matched loosely or with a final `s` dropped from each
// word of both, reading no abbreviation and fitting no name by its words;
// every module whose name is a kind's own name is of that kind, which a test
// holds; `WriteOutAbbreviations`, which writes each word of a typed name that
// is an abbreviation of `groupAbbreviations`, the one table of abbreviations
// (today `FSD` alone), in any case and with or without a final `s`, as its
// kind's English name, keeping what stands between the words as typed, so `FSD
// (SCO)` gives `Frame Shift Drive (SCO)`, and says whether it changed the
// name; `FindModuleGroups` for every kind a word names, in the groups' order:
// a kind's own name (`ModuleGroupNamed`) always names that kind alone; else
// the kind whose own name the word is once `WriteOutAbbreviations` has written
// it out, so `FSD` is Frame Shift Drive and never Guardian FSD Booster or FSD
// Destabiliser Mine Launcher, whose names hold the word, and `FSD interdictor`
// is Frame Shift Drive Interdictor; and otherwise the word names every kind
// whose name it fits by its words, a final `s` dropped from each word of both,
// so "limpet controller" names every limpet controller; `FindModuleGroup`
// finds none for a word that names several, and suggests them all), stock
// power plant capacities (`StockPowerCapacity`), star classes (`StarClassOf`),
// materials with their category, grade, trader group and, for the eleven rows
// in doubt, the reason, each named as the game displays it
// (`MaterialBySymbol`, `FindMaterial` for a typed name, `AllMaterials`,
// `AllMaterialCategories`), the game's 38 engineers, keyed by the id the
// journal gives (`EngineerID`, the one id type, which `commander.EngineerID`
// is), with where each works, whether on foot, how each is found, invited and
// unlocked in the project's own words, what raises the player's rank with a
// ship engineer (`Engineer.HowRankRaised`, from EliteDangerousCore alone, by
// kind of activity and with no amounts, empty for an engineer on foot), and,
// for the one row in doubt, the reason (`EngineerByID`, `FindEngineer` for a
// typed name, which also finds a name without its nickname, `AllEngineers`),
// and who works on what: for each
// ship engineer and module group they work on, the highest grade they offer
// and, for a pair in doubt, the reason (`OffersOf`, `OffersFor`, highest grade
// first, and `OfferKey`, the key a pair has in the manifest); the blueprints,
// EDDI's recipe families with their recipe by grade, top grade, Merc Coin for
// the blueprints of 2026 and reason in doubt, and their English name on each
// module group they fit, with the ids and names the journal writes
// (`BlueprintID`, the one id type, which `commander.BlueprintID` is;
// `BlueprintByJournal` by id, then by name; `FindBlueprint` for a typed name
// within a group, loosely or by words of a name that fit no other;
// `BlueprintsFor`, `AllBlueprints`; `Blueprint.Recipe` by grade, none where no
// recipe is agreed); and the experimental effects, with EDEngineer's names and
// recipes and the module groups that take each (`EffectBySymbol`,
// `FindEffect`, `EffectsFor`, `AllEffects`); the English names of the pilot
// ranks, EDDI's, by ladder, named as `commander` names it, and the number the
// journal writes, the ranks above Elite written Elite I to Elite V and the
// Empire's in their male form (`RankName`, and `TopRank`, the highest number
// of a ladder); the codes of the commodities of EDDI's Powerplay category,
// copied from `DataDefinitions/CommodityDefinition.cs` at the commit the
// manifest pins, in `powerplay_goods.tsv`, a category and not a record of what
// Powerplay uses today, which names no Power for a good and no purpose and may
// hold goods the game no longer hands out, and which no outside source can
// check, since FDevIDs holds none of the codes and EDSY and coriolis-data no
// commodities, so `TestCrossCheck` has no subtest for it (`IsPowerplayGood`,
// which compares the normal form of a code and finds none for an empty one; no
// English name is bundled, the code alone marks a good); and the synthesis
// recipes, EDEngineer's alone, copied from
// `EDEngineer/Resources/Data/blueprints.json` at the commit the manifest pins,
// in `synthesis.tsv`: one row for each of its 65 recipes, of 23 kinds, keyed
// by the kind and the grade, with the kind's key and EDEngineer's name of it,
// the grade, `basic`, `standard` or `premium` (`SynthesisGrades`, the one list
// of the words), EDEngineer's text for what the recipe gives, empty where it
// writes `None`, the ingredients as symbols of the materials table, each
// English name turned into a symbol through EDEngineer's `entryData.json`,
// and, for the eight recipes on which the sources disagree, a reason written
// by hand from EDEngineer, the community wiki and EliteDangerousCore's
// synthesis file, which the manifest lists as a source used to check only and
// from which nothing is copied (`SynthesisRecipe`, `AllSynthesisRecipes`, by
// the kind's name and then by grade; `FindSynthesisKinds` for every kind a
// typed name names, read as `FindModuleGroups` reads a kind of module but with
// no abbreviation, so `SRV` names the three SRV kinds and a kind's own name
// that kind alone); beside it, in code in `synthesis.go`,
// `SynthesisKindsNotInTable`, the seven kinds for which another source lists
// recipes and EDEngineer none, from
// `docs/research/table-sources-second-round.md`, which a kind leaves when a
// source the project may copy from gives its recipes, and `SynthesisListDate`,
// `March 2024`, the date of EDEngineer's list, which froze then; no outside
// source can check the table, so `TestCrossCheck` has no subtest for it; the
// organic species, in `organic_species.tsv`, copied from EDDI's
// `DataDefinitions/OrganicSpecies.cs` at the commit the manifest pins: one row
// for each of its species whose value is not EDDI's placeholder of 50,000,
// which is no value, so the space organisms and the Thargoid barnacle are left
// out, 118 rows, keyed by the normal form of the journal's `Species` symbol
// (`codex_ent_` and EDDI's edname in lower case), with the base value in
// credits Vista Genomics pays, which a variant does not change, the key of its
// genus, and, for the four rows the sources dispute, a reason written by hand:
// three keep EDDI's value as most sources and the current wiki give it, and
// Radicoida Unica keeps EDDI's 952,296 by the owner's decision, why other
// sources give 119,037 not being known (`SpeciesBySymbol`, by the normal form
// of a symbol in any form the journal writes it, none for a symbol the table
// lacks or an empty one, so a species the table lacks has no value, never a
// guess); and the genera of organic species, in `organic_genera.tsv`: one row
// for each genus of a species row, 22, in the order of their names, keyed by
// EDDI's genus edname in lower case from `DataDefinitions/OrganicGenus.cs`,
// with other keys written by hand, today `tube` for the tubers, which rests on
// two other projects' reading of the game's symbol, and the English name from
// EDDI's `DataDefinitions/Properties/OrganicGenus.resx`, but `brancae`'s,
// written by hand as `Brain Trees`, the text EDDI's own example line shows the
// game writing, where the resx has `Brain Tree`; `sphere`, `tubers` and
// `vents`, whose English name the game was not seen to write, have a reason in
// doubt. A genus symbol is reduced to a key by putting it in lower case and
// then removing, wherever each stands and in this order, `$`, `codex_ent_`,
// `_genus_name;`, `_genus`, `_name;` and `;`, EDDI's `NormalizeGenus` made
// blind to case, so `$Codex_Ent_Bacterial_Genus_Name;` gives `bacterial`,
// `$Codex_Ent_Brancae_Name;` `brancae` and `$Codex_Ent_Tube_Name;` `tube`
// (`GenusBySymbol`, the row whose key or other key a symbol reduces to, none
// for any other or an empty one; `Genera()`, the 22 rows in the table's order,
// each with its keys, its key first, its name and its reason in doubt, in a
// new slice each call that a caller cannot change the table through, the
// source of truth for the names of the genera). The manifest lists two more
// sources used to check only, from which nothing is copied: ed-journals,
// whose genus parser and species values were read, and ObservatoryPlugins,
// whose list of genera was read; each reads `tube` as the tubers' genus. No
// outside source the cross-check reads holds either table, so `TestCrossCheck`
// has no subtest for them.
//
// # The drive and booster tables
//
// The last two of the fifteen tables hold what a jump depends on and the
// journal does not say. No other figure of a module is bundled but stock power
// plant capacity.
//
// `frame_shift_drives.tsv` has one row for each of 71 drives, keyed by its
// code: classes 2 to 8, rated E to A, of the ordinary drives and of those with
// supercruise overcharge, and the Mk II drive. A row (`FrameShiftDrive`) gives
// the fuel power, the fuel multiplier, written as 0.013 and not 13, the stock
// drive's maximum fuel per jump in tonnes and the factor by which a neutron
// star multiplies the range, 6 for the Mk II drive and 4 for every other.
// `int_hyperdrive_size2_class1_free` is an alias of the 2E row. The figures
// are EDDI's but for the maximum fuel of the 8E drive with supercruise
// overcharge, 13.6, written by hand from coriolis-data and EDSY. For the five
// ordinary drives of class 8 no source but EDDI gives a maximum fuel, so the
// row says why it rests on one source (`FrameShiftDrive.MaxFuelOneSource`,
// empty for every other). No stock optimal mass is held: it is worked out from
// the game's own range, and EDDI's are wrong for the drives of class 8 with
// supercruise overcharge.
//
// `FrameShiftDriveByCode` finds a row by the drive's code in any form the
// journal writes it. `FindFrameShiftDrive` finds one by a typed name: a code,
// or the class and rating as one word with the words of the family, whatever
// their case, order and punctuation. The table's own names are `6A`, `6A SCO`
// and `8A Mk II` in form, built from the code; without a word of a family a
// name is the ordinary drive's; and a word that is none of a drive's, such as
// `V1`, makes it no drive's name, so a pre-engineered drive is never taken for
// the ordinary one. A name that fits none gets the closest names of the table.
// `FrameShiftDrives` gives every row and `FrameShiftDriveNames` every name, in
// the table's order.
//
// `guardian_fsd_boosters.tsv` has one row for each of the five Guardian FSD
// boosters, with the light years it adds to every jump, EDDI's
// (`GuardianFSDBoosterByCode`, `GuardianFSDBoosters`).
//
// # Typed names with a final s
//
// A typed name of a material, a module, a kind of module or a kind of
// synthesis that the loose lookup does not find is tried again with a final
// `s` dropped from each word of both (`findDroppingS`, through
// `match.MatchDroppingS`), so a name with an `s` too many or too few finds its
// row; no other lookup of the tables drops an `s`, and `findLoose`,
// `findInGroup` and `fitsWords`, which other lookups share, never do.
//
// # Where the tables come from
//
// The module table's four rows of update 4.5.0.0 were read from a later commit
// of EDDI's `develop` branch than the one the manifest pins, as the notes of
// its columns say, and two of their names, which EDDI spells with a "z", are
// written by hand as Frontier's update notes spell them and listed in
// `hand_written_rows`.
//
// A table is one tab-separated file under `internal/gamedata/data/`, embedded
// and read once at its first use, keyed by one column or, for a table of
// pairs, two; a new table adds that file, a `tableDef`, an entry in
// `data/manifest.json` that says where each column came from, and a subtest of
// `TestTableIntegrity`, and, when an outside source can check it, a subtest of
// `livecheck`'s `TestCrossCheck`. Material is copied only from EDDI,
// EliteDangerousCore and EDEngineer; `NOTICE` credits it. Imports `match`, and
// nothing else of the project.
package gamedata
