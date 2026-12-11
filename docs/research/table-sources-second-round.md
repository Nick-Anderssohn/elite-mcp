# Table sources for the plan set from cycle 30: what EDDI, EliteDangerousCore and EDEngineer hold

**Research date:** 2026-12-11
**Scope:** read-only. Six items: synthesis recipes, Powerplay goods, rare goods, signal names, how an engineer's rank rises, crime. For each, whether one of the three sources the project may copy from holds the table. No design, no plan.
**Method:** shallow clones of the public GitHub repositories and single raw files, read and compared with small scripts that stayed in the scratchpad; the clones were deleted afterwards. Nothing was compiled or run from a clone. The game's folders on this PC were not opened. Inara was not read. Nothing was copied into the repository.

**Evidence labels**, as in `docs/research/reference-data-sources.md`: **VERIFIED** (read in the source itself or computed from its data), **DOCUMENTED** (a source says so, the primary text was not read), **INFERRED**, **COULD NOT CHECK**.

## Sources read, and at which commit

| Source | Licence | Where it was read | Commit | Commit date |
|---|---|---|---|---|
| EDDI (`EDCD/EDDI`), branch `develop` | Apache-2.0 | shallow clone from GitHub | `54b3f1e07b2e7ce8ccf621183e715e6d639a7cca` | 2026-12-11 |
| EDDI at the commit `data/manifest.json` pins | Apache-2.0 | nine raw files, compared with `develop` | `6e73a37d5308cf8e65bd715f4b2edb5e5c0d34ea` | 2026-11-30 |
| EDEngineer (`msarilar/EDEngineer`), `master`, archived | MIT | shallow clone from GitHub | `2cadd66d19509221ea2e5c2c132b8f04dc8167c8`, the commit the manifest pins | 2024-03-22 |
| EliteDangerousCore (`EDDiscovery/EliteDangerousCore`), upstream | Apache-2.0 | **COULD NOT READ.** GitHub answers 404 for the repository. EDDiscovery's `.gitmodules` now points to `codeberg.org/EDDiscovery/EliteDangerousCore.git`; there the organisation and the repository answer 404 and the git endpoint 401 (a sign-in). Not worked around. | | |
| EliteDangerousCore, eight files copied into `uruskan/EliteNexus`, folder `data/engineering/eddiscovery-src/` (`RecipesSynthesis.cs`, `Recipes.cs`, `RecipesHelpers.cs`, `RecipesEngineering.cs`, `MCMRType.cs`, `Engineers.cs`, `Suits.cs`, `HandItems.cs`, with the Apache `LICENSE` and a `SOURCE.txt`) | each file carries the Apache-2.0 header, "Copyright 2016-2024 EDDiscovery development team"; the host repository is GPL-3.0 | raw files from GitHub at EliteNexus `5f5b47370a595c56f02bf75b6bc4058fee366f84` | its `SOURCE.txt` says: upstream `master`, commit `13bb0c0921851f149cce6ab970fa17460f88013e`, last upstream push 2026-10-10, retrieved 2026-10-12, "copied UNMODIFIED" (DOCUMENTED: the upstream commit cannot be checked) | |
| EliteDangerousCore, an old public copy, `klightspeed/EliteDangerousCore` | Apache-2.0 | shallow clone from GitHub | `d06165addd33e50bd2cf11e95e10f09d1a90381a` | 2020-06-11 |

Check-only sources (the project may not copy from them): FDevIDs `master` `c7c29f7a13df543d4bc8b947eab29f88e06100fa` (2026-10-30); EDSY `master` `9b93daf98cd4aadd5b595ecf55e283e7d9fdbf4b` (2026-12-11), `eddb.js`; coriolis-data `master` `0db9234b5b9ce8c939ea84133d7ce336eea88e27` (2026-04-24), file list and code search. One page of the community wiki (CC BY-SA), `Synthesis`, last edited 2026-01-21, read through its API as a third opinion on six disputed recipes.

**On the EliteDangerousCore copy.** The only readable copy of its current tables is the one inside `uruskan/EliteNexus`. Two things support that it is what it says (VERIFIED): its `Engineers.cs` agrees with the conversion the manifest already pins (`pilotso11/ed-mcp`, `src/catalog/data/engineers.json` at `0081e8b`) on all 38 engineers in all seven text fields; and its item list holds every commodity of EDDI's `develop` but four Powerplay goods, among them the Curated Commodity Package EDDI added in July 2026 and the commodities EDDI added on 2026-08-30 (helium, iridium, bastnasite and others), and a `Mining Rig Basic` synthesis. It is a second indirect reading of EliteDangerousCore, like the manifest's `elitedangerouscore` entry; whether that is acceptable is the owner's call. The 2020 copy is the real repository at an old commit: its `EliteDangerous/MaterialsCommodities/MaterialCommodityData.cs` has the same 38 Powerplay commodities (`ItemType.PowerPlay`) and 139 rare ones (`AddCommodityRare`), and its `MaterialRecipesData.cs` 65 synthesis recipes with no journal names; it has no signal table and no crime table.

**How current EDDI is.** Its change log for 5.0.6 lists the `Criminal` government, the three criminal security levels, `Record Cleaner` replacing `Interstellar Factors`, and "Modules and ships can no longer be `Hot`": it follows update 4.5.0.0 (VERIFIED, `ChangeLog.md`). Between the pinned commit and `develop`, of the nine files compared only `SignalSource.cs` and `Properties/SignalSource.resx` differ (section 4); `CommodityDefinition.cs`, `Properties/Commodities.resx`, `Crime.cs`, `Properties/Crimes.resx`, `SignalType.cs`, `Properties/SignalType.resx` and `MicroResource.cs` are identical at both (VERIFIED).

---

## 1. Synthesis recipes

### What each source holds

| Source | File | Rows | Keyed by | Journal `Name`? | Grade | Ingredients |
|---|---|---|---|---|---|---|
| **EliteDangerousCore** (EliteNexus copy, Apache-2.0) | `EliteDangerous/FrontierData/Items/RecipesSynthesis.cs`; short codes resolved through `MCMRType.cs` | **74 recipes, 30 kinds** | a kind name (`"FSD"`, `"Heat Sinks"`, `"Small Calibre Munitions"`) and `SynthesisLevel` (Basic 29, Standard 24, Premium 21) | **yes**, a field the file calls `FDName` (`"FSD Basic"`, `"Heat Sink Premium"`): 71 of 74 have one | an enum, Basic, Standard, Premium | a string of count and short code (`"1C,1V,1Ge"`); `MCMRType.cs` maps each short code to an item whose id, lower-cased, is the journal symbol |
| **EDEngineer** (MIT) | `EDEngineer/Resources/Data/blueprints.json`, the entries with `"Engineers": ["@Synthesis"]`; names resolved through `entryData.json` | **65 recipes, 23 kinds** | `Type`, a display name of the kind (`"FSD Injection"`, `"Heat Sink Launcher"`), and `Grade` 1 to 3 | **no**. Its reader of the `Synthesis` line (`EDEngineer/Utils/JournalEntryConverter.cs`, `ExtractSynthesis`) reads only `Materials` and never `Name` | `Grade` 1, 2, 3 | `Ingredients`, each a display `Name` and a `Size` |
| **EDDI** (Apache-2.0) | none | 0 | | | | `Events/SynthesisedEvent.cs` only reads the line's `Name` and `Materials`. A search of the whole repository for "synthes" finds no recipe table (VERIFIED) |

A fourth field of EDEngineer, `Name`, holds the recipe's bonus as text: `"None"`, `"+15% Damage Boost"`, `"+25% Jump Range"`, `"100% Refill"`, `"4 Limpets, Cargo Hold Required"`. EliteDangerousCore has no such text; "what it makes" is its kind name alone. Neither says which modules a recipe refills.

Example rows of EliteDangerousCore (kind, journal name, level, ingredients as written):

```
"FSD", "FSD Basic", Basic, "1C,1V,1Ge"
"Heat Sinks", "Heat Sink Premium", Premium, "2BaC,2HCW,2HE,1PHR"
"Small Calibre Munitions", "Ammo Standard", Standard, "2P,2Fe,2Zr,2Zn,2Se"
"Limpets", "Limpet Basic", Basic, "10Fe,10Ni"
```

The same FSD recipe in EDEngineer: `"Type": "FSD Injection", "Name": "+25% Jump Range", "Grade": 1`, ingredients Carbon 1, Vanadium 1, Germanium 1.

### How the ingredients join `internal/gamedata/data/materials.tsv` (147 rows)

- **EliteDangerousCore: 310 of 310 ingredient entries, 64 of 64 distinct symbols, are symbols the table holds** (VERIFIED, computed). 205 entries are raw, 104 manufactured, 1 encoded. No short code is unresolved. The join is by symbol; six of its English names differ from the table's (`tg_weaponparts` is "Weapon Parts" there and "Thargoid Weapon Parts" in the table, and so on), which does not matter to a join by symbol.
- Five of those symbols are rows the table marks in doubt: `tg_abrasion01`, `tg_abrasion02` (the Nanite recipe), `tg_causticshard`, `tg_causticgeneratorparts` (the Caustic Sink recipe), `tg_shipflightdata` (AX Dumbfire Ammo Premium). A material in doubt has no cap in `gamedata`.
- **EDEngineer: 272 of 272 ingredient entries, 57 of 57 distinct names, resolve to symbols the table holds** through the `FormattedName` of its own `entryData.json` (VERIFIED). By display name alone 51 of the 57 match the table's names once case, spaces and punctuation are set aside; the six others are Thargoid and Guardian materials whose display names differ ("Bio-Mechanical Conduits", "Guardian Wreckage Components", "Propulsion Elements", "Thargoid Technological Components", "Weapon Parts", "Wreckage Components").

### How the keys join the journal

- The journal's `Synthesis` line writes `Name` and `Materials` (EDDI's sample line and reader, VERIFIED). EliteDangerousCore's `FDName` is that `Name`. Public journal lines found on GitHub confirm nine of its recipes, under eight names, with exactly its ingredients (VERIFIED). Seven are in journal files other projects keep as test data (`Somfic/EliteAPI`, `rster2002/ed-journals`, `Mirooz/EliteDangerousWarboard`, files of 2023 to 2025): `Heat Sink Basic`, `Ammo Basic` (the SRV's), `Repair Basic`, `Fuel Basic`, `Limpet Basic`, `AX Remote Flak Ammo Basic`, `Sub-surface Displacement Ammo`. Two are journal lines of 2018 quoted in a tool's source (`ShadowDoctorK/Project-A.L.I.C.E`): `Ammo Basic` (the ship's) and `FSD Premium`. The other 62 named recipes rest on the file alone, and none of the lines found is of a standard grade.
- **A name is not always one recipe.** 71 recipes have 68 distinct names: `Ammo Basic`, `Ammo Standard` and `Ammo Premium` are each two recipes, the ship's "Small Calibre Munitions" and the "SRV Ammo", told apart only by their ingredients (the public lines show both under `Ammo Basic`).
- **Three recipes have no journal name**: the three of "Enzyme Missile Launcher Munitions", which the file marks "unknown FDEV name here".
- **The name does not always carry the grade.** `Seismic Charge Ammo`, `Sub-surface Displacement Ammo` and `Guardian Nanite Torpedo Pylon` have no grade word; the file marks each Basic. `Caustic Sink Ammo Standard` is the only recipe of its kind and is marked Standard; the wiki shows the same ingredients in its Basic column.

### Completeness and currency

- EliteDangerousCore holds nine recipes, of seven kinds, that EDEngineer lacks: Caustic Sinks (1), Configurable Explosive Munitions (2), Configurable Small Calibre Munitions (2), Mining Rig (1), Nanite Munitions (1), Seismic Charge Munitions (1), Sub-Surface Displacement Munitions (1). EDEngineer froze in March 2024. The wiki's page has six of the nine with the same ingredients and lacks Mining Rig and Nanite Munitions.
- The copy is from October 2026, so it cannot know update 4.5.0.0. Whether that update added a synthesis recipe (for the FSD Destabiliser Mine Launcher or the Emissions Sink Stabiliser, say) is in no source read: COULD NOT CHECK.
- The file's own comment above the list reads `// inara https://inara.cz/elite/synthesis`: its authors took the recipes from Inara. Copying the Apache-2.0 file calls no Inara service, but the owner's rule on Inara makes this worth knowing before the file is chosen. EDEngineer's file names no origin.

### Where the two disagree

Of the 65 recipes both hold, **59 are identical and 6 differ** (VERIFIED, compared by symbol). The wiki, read as a third opinion, sides with EliteDangerousCore on four and with EDEngineer on two:

| Recipe (journal name) | EliteDangerousCore | EDEngineer | Wiki agrees with |
|---|---|---|---|
| Guardian Plasma Ammo Premium | 6 Phase Alloys, 4 Guardian Power Cell | 2 and 2 | EliteDangerousCore |
| Guardian Gauss Cannon Ammo Basic | 2 Guardian Power Conduit | 3 | EliteDangerousCore |
| AX Remote Flak Ammo Premium | 1 `tg_weaponparts` | 1 `tg_wreckagecomponents` | EliteDangerousCore |
| Chaff Premium | 1 Thermic Alloys | 2 | EliteDangerousCore |
| Flechette Launcher Ammo Premium | 5 Electrochemical Arrays, 9 Mechanical Components | 9 and 5 | EDEngineer |
| Enzyme Missile Launcher, premium (no journal name) | 5 Propulsion Elements, 4 Weapon Parts | 6 and 5 | EDEngineer |

The wiki also differs from both copy sources, which agree with each other, on two recipes: AX Multi-cannon Ammo Basic (1 sulphur against 2) and the basic Enzyme recipe (2 Weapon Parts against 3). So at least eight recipes are in doubt somewhere, all of them AX, Guardian, enzyme, flechette or chaff; none of the public journal lines found covers one of them.

### Check-only sources

FDevIDs: no synthesis file. EDSY `eddb.js`: the text "synth" does not occur. coriolis-data: no synthesis file, and a code search finds none (all VERIFIED). So `TestCrossCheck` has no outside source for this table; the wiki's page is the only other list.

---

## 2. Powerplay goods

### What each source holds

| Source | File | What marks a Powerplay good | Rows |
|---|---|---|---|
| **EDDI** (Apache-2.0) | `DataDefinitions/CommodityDefinition.cs`, region `Powerplay`; English names in `DataDefinitions/Properties/Commodities.resx` | the commodity's category is `CommodityCategory.Powerplay` | **42** of its 455 commodities |
| **EliteDangerousCore** (EliteNexus copy) | `EliteDangerous/FrontierData/Items/MCMRType.cs` | `ItemType.PowerPlay` on a `CatType.Commodity` row | **38** of its 450 commodities |
| **EDEngineer** | `entryData.json` | nothing: its 31 commodities are engineering ingredients, none a Powerplay good | 0 |

Example rows of EDDI (Frontier id, symbol, category, then the English name from the resource file):

```
128671289  AislingMediaMaterials      Powerplay   Aisling Media Materials
128671307  RepublicanFieldSupplies    Powerplay   Archer's Field Supplies
null       KaineAidSupplies           Powerplay   Kaine Aid Supplies
null       LavignyStrategicReports    Powerplay   Lavigny Strategic Reports
```

- **The join:** EDDI's symbol, lower-cased, is the commodity code (`aislingmediamaterials`). EDDI looks a commodity up from a journal name without regard to case, with `$`, `;` and `_name` taken off (`CommodityDefinition.cs`, `tidiedEDName`). Its symbols are of the same form as FDevIDs' `symbol` column: all 412 FDevIDs symbols, ordinary and rare, are symbols of EDDI once lower-cased (VERIFIED, computed). None of the 42 Powerplay codes is in FDevIDs, so their spelling rests on EDDI alone. No public `Cargo` line holding one was found: COULD NOT CHECK against a journal line.
- **EDDI knows Powerplay 2.0.** The four rows without a Frontier id, the three Kaine goods and Lavigny Strategic Reports, came with commit `d593654b33`, "Add more Powerplay 2.0 commodities", 2024-11-02, and the three `Republican…`/`RestrictedIntel` rows are named for Archer. The other 38 are the goods of the first Powerplay, with the ids Frontier gave them.
- **EliteDangerousCore is behind:** the same 38, no Kaine goods, no Lavigny Strategic Reports, and the three Archer goods still named for Hudson. The 2020 copy of the real repository holds the same 38 symbols, so those do not rest on the EliteNexus copy. Six English names differ from EDDI's (those three, and "Torval Political Prisoners", "Torval Trade Agreements", "Torval Deeds" against EDDI's "Imperial Prisoner", "Torval Commercial Contracts", "Torval Deed").
- **What neither holds:** which Power a good belongs to, and what it is for (acquisition, reinforcement, undermining). The name names the Power for most, but not for all: "Core Restricted Package", "Liberal Propaganda", "Marked Military Arms", "Marked Slaves", "Kumo Contraband Package", "Unmarked Military supplies", "Onionhead Samples", "Onionhead Derivatives", "Revolutionary supplies", "Out Of Date Goods", "Imperial Prisoner", and the Alliance, Sirius and Utopian goods name a faction or a thing, not a Power.
- **Whether all 42 are goods the game hands out today** is not said by either file: the list is a category of commodity, not a record of what Powerplay 2.0 uses. INFERRED: twelve Powers with three goods each is 36, so some of the 42 are leftovers of the first Powerplay.
- EDDI's change log for 4.1.0 notes that the game writes no `PowerplayCollect` or `PowerplayDeliver` line in Powerplay 2.0: the goods "simply appear in cargo" and "simply disappear from cargo". That is EDDI's observation of late 2024, not checked here.
- Beside the commodities, EDDI's `DataDefinitions/MicroResource.cs` flags 22 on-foot items and data as Powerplay (`powerplayItem`: 7 data such as `PowerEmployeeData`, 15 items such as `PowerAgriculture`). They live in the backpack and the ship locker, not in the cargo hold.

### Check-only sources

FDevIDs `commodity.csv` (270 rows) and `rare_commodity.csv` (142 rows) hold **none** of the 42: no Powerplay category at all (VERIFIED). EDSY and coriolis-data hold no commodities. So the cross-check has no outside source for this list either.

---

## 3. Rare goods

| Source | File | The flag | Rare rows | Allocation limit |
|---|---|---|---|---|
| **EDDI** | `DataDefinitions/CommodityDefinition.cs` | the fifth constructor argument, `Rare`, a boolean | **144** | none |
| **EliteDangerousCore** (EliteNexus copy) | `MCMRType.cs` | the last argument of `Add`, `rare`, a boolean (`Rarity`, `IsRareCommodity`) | **141** | none |
| **EDEngineer** | | nothing | 0 | none |
| FDevIDs (check only) | `rare_commodity.csv`: `id, symbol, market_id, category, name` | being in the file | **142** | none; it does give the market id of the one station that sells each |

Example rows of EDDI: `new(128667073, "DeltaPhoenicisPalms", Chemicals, 8188, true)`, `new(128667036, "AlacarakmoSkinArt", ConsumerItems, 8899, true)`. The same good in FDevIDs: `128666747,LavianBrandy,128106744,Legal Drugs,Lavian Brandy`.

- **The join** is the same as in section 2: the symbol, lower-cased, is the code a `Cargo` line writes.
- **Agreement (VERIFIED, computed):** every one of FDevIDs' 142 rare goods is rare in EDDI, with the same Frontier id. EDDI flags two more, `earthrelics` and `onionheadc`, which FDevIDs lists as ordinary commodities (Salvage and Legal Drugs). EliteDangerousCore flags those same two, but does **not** flag `duradrives`, `nanomedicines` and `platinumaloy`, which FDevIDs and EDDI both hold as rare.
- EDDI's rare goods by its own category: Foods 41, Narcotics 31, Consumer Items 28, Medicines 12, Textiles 7, Chemicals 5, Weapons 5, Machinery 4, Technology 3, Metals 2, Minerals 2, Salvage 2, Industrial Materials 1, Slaves 1. Three of its commodities have no English name in the resource file (`Duradrives`, `WulpaHyperboreSystems`, `ApaVietii`), and all three are rare goods; FDevIDs' `rare_commodity.csv` has a name for each.
- **Allocation limit: no source has one.** A search of EDDI, both EliteDangerousCore copies and EDEngineer for "allocation" finds only a fleet carrier's bank balance. Nothing gives the most a station sells, or where a rare good is sold, apart from FDevIDs' market id.
- The file was last changed for content on 2026-08-30 (the surface-mining commodities) and 2026-10-31 ("Correct commodity metadata"); the list of rare goods is long settled.

---

## 4. Signal names

### What each source holds

| Source | File | Rows |
|---|---|---|
| **EDDI** | `DataDefinitions/SignalSource.cs` (the symbols, and the rule that takes a `SignalName` apart); English text in `DataDefinitions/Properties/SignalSource.resx`. `DataDefinitions/SignalType.cs` and `Properties/SignalType.resx` for `SignalType` | **88 signal symbols**, each with English text; one more text, a pattern for a ring hotspot. **18 signal types** |
| **EliteDangerousCore** | the eight copied files hold none. The 2020 copy has no table: it shows the journal's own `SignalName_Localised` and `USSType_Localised` (`JournalDiscoveryScans.cs`). The current upstream: COULD NOT CHECK | 0 |
| **EDEngineer** | nothing | 0 |

EDDI's 88 symbols, by family (VERIFIED, counted):

| Family | Count | Examples (symbol, EDDI's English text) |
|---|---|---|
| `USS` and a generic fallback | 2 | `USS` "Unidentified Signal Source" |
| `MULTIPLAYER_SCENARIOnn_TITLE` | 7 | `…42…` "Nav Beacon", `…80…` "Compromised Nav Beacon", `…14…`, `…77…`, `…78…`, `…79…` the four resource extraction sites, `…81…` "Salvageable Wreckage" |
| `Warzone_PointRace_…` | 3 | `Warzone_PointRace_Low` "Low Intensity Conflict Zone", `_Med`, `_High` |
| `Warzone_TG…` | 5 | `Warzone_TG_Med` "Medium Intensity AX Conflict Zone" |
| **`Warzone_Powerplay_…`** | **1** | **`Warzone_Powerplay_Med` "Medium Intensity Powerplay Conflict Zone"**; no `_Low`, no `_High` |
| `Operations_…` | 2 | `Operations_ExtremeCZ_BodySite` "Extreme Conflict Zone", `Operations_Runner` (on `develop` only) |
| `USS_Type_…`, the values of `USSType` | 16 | `USS_Type_Salvage` "Degraded Emissions", `USS_Type_VeryValuableSalvage` "High Grade Emissions", and four of Powerplay 2.0: `USS_Type_PowerConvoy` "Power Convoy", `USS_Type_PowerEmissions` "Power Wreckage Signature", `USS_Type_PowerplayConvoyDistressSignal`, `USS_Type_PowerWeaponsFire` |
| `FIXED_EVENT_…` | 11 | `FIXED_EVENT_CAPSHIP` "Capital Ship", `FIXED_EVENT_HIGHTHREATSCENARIO_T7` "Pirate Activity" |
| `NumberStation`, `ListeningPost`, two aftermath names | 4 | "Unregistered Comms Beacon", "Listening Post" |
| surface signal types (`SAA_SignalType_…`, `PlanetaryMiningLocation`) | 8 | not signals of `FSSSignalDiscovered` |
| Guardian and Thargoid sites, surface points of interest, `Gro_controlScenarioTitle`, three colonisation names | 29 | `EXT_PANEL_ColonisationShip` "System Colonisation Ship" |

Thirteen of the sixteen `USS_Type_` symbols also carry a second symbol, the one the game writes in `SignalName` for the same thing (`USS_Type_PowerEmissions` with `USS_PowerEmissions`).

The 18 signal types: `USS`, `Generic`, `Combat`, `FleetCarrier`, `Installation`, `Megaship`, `NavBeacon`, `Outpost`, `ResourceExtraction`, `SquadronCarrier`, `StationAsteroid`, `StationBernalSphere`, `StationCoriolis`, `StationMegaShip`, `StationONeilCylinder`, `StationONeilOrbis`, `Titan`, `TouristBeacon`. EDDI's English text for all six station kinds is "Station".

### How the keys join the journal

- The journal writes `$Warzone_PointRace_Low:#index=2;`; EDDI's key is the bare symbol. `SignalSource.FromEDName` shows the steps it takes (VERIFIED): a name with no `$` is a plain name and is kept; otherwise it strips `$`, `;` and `_name`, takes off `:#index=n`, reads `:#type=…` and `USS_ThreatLevel:#threatLevel=n`, and separates a plain name mixed with a symbol (its comment gives `"INV Audacious Dream $Warzone_TG_Med;"`). A symbol it does not know becomes the generic "Signal Source".
- **The Powerplay conflict zone:** EDDI knows `Warzone_Powerplay_Med` alone, added by commit `1600ff600b`, 2026-06-27. Public code and journal lines on GitHub show the game writing `"SignalName":"$Warzone_Powerplay_Med:#index=4;"` with `"SignalName_Localised":"Power Conflict Zone [Medium Intensity]"` and `"SignalType":"Combat"` (VERIFIED, for example the sample line in `mrpapercut/SECA`). Only `_Med` appears in any journal line found; other projects write of `_Low` and `_High`, but no line was found: COULD NOT CHECK whether the game writes them.
- **EDDI's English text is EDDI's wording, not the game's.** The game's own text for `$Warzone_Powerplay_Med` is "Power Conflict Zone [Medium Intensity]"; EDDI's is "Medium Intensity Powerplay Conflict Zone". The same holds for the others: EDSM's alias file, read as a check, gives the game's text as "Conflict Zone [Low Intensity]", "Resource Extraction Site [Low]" and "Compromised Navigation Beacon", where EDDI has "Low Intensity Conflict Zone", "Low Intensity Resource Extraction Site" and "Compromised Nav Beacon" (VERIFIED). A table copied from EDDI would name a signal differently from the game's screen.
- **The journal carries the game's English itself.** EDDI's three sample lines hold `SignalName_Localised` and `USSType_Localised` ("Degraded emissions", "Power Wreckage Signature", "Power Convoy") beside the symbols, and the Powerplay lines also hold `SpawningPower` and `OpposingPower` as plain names (VERIFIED, `Events/SignalDetectedEvent.cs`). Whether every symbol line carries a `_Localised` text is a question for the journal probe, not for a table.

### Currency

`SignalSource.cs` is one of the two files that changed since the pinned commit: commit `1a5260d392`, 2026-12-06, adds the two `Operations_` symbols and the ring hotspot pattern. EDDI follows new signals within months, but only those its users report.

### Check-only sources

FDevIDs, EDSY and coriolis-data hold nothing on signals (VERIFIED: no such file, and no "signal", "USS_" or "Warzone" in `eddb.js`).

---

## 5. How an engineer's rank rises

**No source holds a rule or a figure.**

- **EDDI:** `DataDefinitions/Engineer.cs` keeps `rank` and `rankprogress` as the journal gives them. No file holds how much a roll, a sale or a contribution adds (VERIFIED: searched for "rankprogress", "reputation", "rank progress").
- **EDEngineer:** no code or data on rank progress; its only use of the word "rank" is the grade of a material in the trader's arithmetic (VERIFIED).
- **EliteDangerousCore:** `Engineers.cs` has, for each engineer, a text field `ReputationGain`. It is filled for the 25 ship engineers and empty for the 13 on foot. It says which activities raise the rank and gives no amount, for example: "Craft modules for a major increase. Sell commodities to Turner Metallics Inc." or "Craft modules for a major increase. Hand in bounty vouchers to Broo's Legacy." (VERIFIED). The same text is the `reputation` field of the conversion the manifest already pins (`pilotso11/ed-mcp`, `engineers.json`), identical for all 38; the project's `engineers.tsv` does not use it today.
- FDevIDs, EDSY and coriolis-data hold nothing on it.

So the rolls needed to raise a rank cannot be estimated from any of the three. What a source does give is, per ship engineer, the kinds of activity that count.

---

## 6. Crime

| Source | File | Rows |
|---|---|---|
| **EDDI** | `DataDefinitions/Crime.cs` (the symbols); English text in `DataDefinitions/Properties/Crimes.resx` | **39 crime symbols with English text**: 22 in a ship, 17 on foot. Four more entries are EDDI's own bookkeeping (`none`, `claim`, `fine`, `bounty`) and have no text |
| **EliteDangerousCore** | the eight copied files hold none. The 2020 copy has no table: it splits the symbol at its capitals (`JournalBountyCrimesBondsFines.cs`). Current upstream: COULD NOT CHECK | 0 |
| **EDEngineer** | nothing | 0 |
| FDevIDs (check only) | `crimes.csv`, one column, `id` | 40 symbols, no names |

Example rows of EDDI (symbol, English text):

```
fireInNoFireZone                 Firing in a no-fire zone
dockingMinorTresspass            Trespass
collidedAtSpeedInNoFireZone      Collision
onFoot_carryingStolenGoods       Carrying stolen goods
```

- **The join:** the symbol is the value of `CrimeType` on a `CommitCrime` line, compared without regard to case (EDDI's samples: `"CrimeType":"assault"`, `"CrimeType":"fireInNoFireZone"`). The symbols keep the game's own misspelling `Tresspass`.
- **Against FDevIDs (VERIFIED, computed):** 36 symbols are in both. FDevIDs has four EDDI lacks: `onFoot_carryingIllegalGoods`, `onFoot_eBreachUse`, `onfoot_overchargedPort`, `shuttleDestruction`. EDDI has three FDevIDs lacks: `missionFine`, `onFoot_assault`, `stationTamperingMinor`. Neither list is complete, so a table needs its own answer for a symbol it lacks.
- **Currency:** the last crime EDDI added was `stationTamperingMinor`, 2024-11-10; the file is the same at the pinned commit and on `develop`. EDDI's change log for 5.0.6, the version that follows 4.5.0.0, names no new crime, and nothing in the repository mentions an unconfirmed bounty or a crime tier (VERIFIED, searched). Whether update 4.5.0.0 added or renamed a `CrimeType` is in no source read: COULD NOT CHECK. EDDI's English text is, again, its own wording.
- **Notoriety: no source has a rule.** EDDI reads `Notoriety` as one number of the `Statistics` line (`DataDefinitions/Statistics.cs`, `CrimeStats`) and does nothing with it; the 2020 EliteDangerousCore copy does the same. No source says how notoriety rises or falls, before or after 4.5.0.0.
- In passing, EDDI holds two small Powerplay tables on bounties, in code: `DataDefinitions/PowerplayBountyReduction.cs` (by rank, how much of a bounty Archon Delaine's pledge takes off) and `DataDefinitions/PowerplayBountyVoucherBonus.cs` (by rank, the bonus on bounty vouchers for four Powers). Both are the same at the pinned commit and on `develop`; neither was checked against the game or against update 4.5.0.0.

---

## Verdicts

| # | Item | Best source | Verdict | The fact that decides it |
|---|---|---|---|---|
| 1 | Synthesis recipes | EliteDangerousCore `RecipesSynthesis.cs` with `MCMRType.cs` (Apache-2.0), read only through the copy in `uruskan/EliteNexus`; EDEngineer `blueprints.json` (MIT) as the second copy source | **usable with gaps** | It is the only one of the three with the journal's `Name`: 74 recipes, 71 named, every ingredient a symbol of `materials.tsv`. Gaps: the upstream cannot be read; three names are each two recipes; three recipes have no name; six recipes differ from EDEngineer and two more from the wiki; nothing says what a recipe refills; no outside source to cross-check; the file's comment names Inara as its origin |
| 2 | Powerplay goods | EDDI `CommodityDefinition.cs`, category `Powerplay` (Apache-2.0) | **usable with gaps** | 42 codes under one category, the Powerplay 2.0 additions among them. Gaps: no Power and no purpose per good; no journal line or outside list confirms the codes; some of the 42 may be goods the game no longer hands out |
| 3 | Rare goods | EDDI `CommodityDefinition.cs`, the `Rare` flag (Apache-2.0) | **usable as is** for the flag; **no source** for an allocation limit | 144 flagged codes, which hold all 142 of FDevIDs' `rare_commodity.csv` with the same ids. No source of any kind holds a limit |
| 4 | Signal names | EDDI `SignalSource.cs` with `SignalSource.resx`, and `SignalType.cs` (Apache-2.0) | **usable with gaps** | 88 symbols and the rule for taking a `SignalName` apart, 16 `USSType` symbols, and `Warzone_Powerplay_Med`. Gaps: the English text is EDDI's wording, not the game's; only the medium Powerplay zone; the journal's own `_Localised` text may make a table of names unnecessary |
| 5 | How an engineer's rank rises | none | **no source** | No figure anywhere. EliteDangerousCore's `Engineers.cs` has text per ship engineer on which activities raise the rank, already in the conversion the manifest pins |
| 6 | Crime | EDDI `Crime.cs` with `Crimes.resx` (Apache-2.0) | **usable with gaps** for the names; **no source** for notoriety | 39 `CrimeType` symbols with English text. Gaps: FDevIDs has four symbols EDDI lacks; nothing was added for 4.5.0.0; the text is EDDI's wording |

## What could not be checked

- EliteDangerousCore's upstream, on GitHub or Codeberg: every finding about its current tables rests on the copy in `uruskan/EliteNexus` and that copy's own statement of its commit.
- Whether update 4.5.0.0 added a synthesis recipe, a `CrimeType`, a signal symbol or a Powerplay good: no source read was changed for any of them after the update.
- The code a `Cargo` line writes for a Powerplay good, against a real line.
- Whether the game writes `$Warzone_Powerplay_Low` or `_High`.
- Which of the disputed synthesis recipes is right: no journal line was found for any of the eight.
