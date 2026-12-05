# Reference data for the engineering planner: sources, licences and a recommendation per table

**Research date:** 2026-12-05
**Scope:** where the game-fact tables behind the engineering planner (`docs/feature-requests.md`, group B) and "power available" can come from, how each candidate joins to the journal, how current it is, and under what terms. Seven tables: materials (A), blueprints (B), experimental effects (C), engineers (D), stock power plants (E), material trader rules (F), rolls per grade (G). Plus three questions about the journal manual.
**Method:** read-only. Single public files were fetched from GitHub (raw files and the unauthenticated API), from Frontier's own sites (the journal manual PDF, two sets of update notes, the legal pages), from two wikis through their MediaWiki API, and one GET to Spansh's engineer endpoint. The tables were then compared with small scripts, field by field. The journal files on the build PC were read for the format of symbol names and field names only; no name, count or blueprint from them is recorded here. Inara was not used.

**Evidence labels**

| Label | Meaning |
|---|---|
| **VERIFIED** | I read it in the source itself (the file, the code, the page), or computed it from the source's own data. |
| **DOCUMENTED** | A source says so, but I could not read the primary text (for example a search engine's summary of a forum post). |
| **INFERRED** | My reasoning from the evidence. Not confirmed. Never legal advice. |
| **COULD NOT CHECK** | I tried and could not reach or settle it. |

---

## Summary

### Recommendation per table

| Table | Recommended source | Why | Crediting needed | Rows if written by hand |
|---|---|---|---|---|
| **A. Materials** | Own table. Symbols, types and grades seeded from **EDDI** `Material.cs` (Apache-2.0). Trader groups from the in-game material trader screens (the same grid appears in FDevIDs, EDSY and the community wiki, which agree cell for cell). Caps by rule from the grade. **Simplest alternative:** EDCD **FDevIDs** `material.csv` plus 10 rows from EDDI, if the owner accepts that FDevIDs has no licence. | FDevIDs is the best single fit and agrees with EDSY on all 137 shared materials, but grants no licence and lacks 10 newer Thargoid materials. EDDI has all of them under Apache-2.0 but no trader groups. | Apache-2.0 notice for EDDI; a statement that game data belongs to Frontier. | ~147 materials; the trader grid is 108 cells in 23 rows. |
| **B. Blueprints** | Recipes from **EDDI** `BlueprintTemplate.cs` and `Blueprint.cs` (Apache-2.0). Engineer access as a small table (engineer, module type, highest grade), seeded from **EDEngineer** (MIT) or **coriolis-data** `modules.json`, with the ~20 disputed pairs checked in game. The 2026 "Operations" blueprints need checking in game, or deferring. | EDDI is keyed by the journal's `BlueprintID` and blueprint name, and matched EDSY on 291 of 291 grade recipes. coriolis-data has 3 wrong grade recipes. No source has engineers per blueprint without errors. | Apache-2.0 notice (EDDI); MIT notice if EDEngineer is used; Frontier statement. | ~100 blueprints, ~480 grade rows, ~1,260 ingredient entries; engineer access ~150 rows. |
| **C. Experimental effects** | Own table seeded from **EDEngineer** (MIT), keyed to journal symbols with Spansh's or coriolis-data's module-to-effect lists, checked against **EDSY**. | coriolis-data's `specials.json` has at least 9 recipes that both EDSY and EDEngineer contradict, and 4 with no recipe. EDSY agreed with EDEngineer every time they could be compared, but its licence is non-commercial. | MIT notice (EDEngineer); Frontier statement. | ~91 effects, ~285–330 ingredient entries, ~180 module–effect pairs. |
| **D. Engineers** | IDs and locations from **EDDI** `Engineer.cs` (Apache-2.0). Discovery, invitation and unlock text from EDDiscovery's **EliteDangerousCore** `Engineers.cs` (Apache-2.0), as converted to JSON in `pilotso11/ed-mcp`, corrected for the August 2024 changes. | EDDI and FDevIDs agree on all 38 engineers (ID, name, system address, market id). The EliteDangerousCore text is the only licensed source of unlock requirements, but 4 on-foot entries are out of date. | Apache-2.0 notices for EDDI and EliteDangerousCore; Frontier statement. | 38 engineers (25 ship, 13 on foot), ~30 referral links. |
| **E. Stock power plants** | Write the 42 rows by hand, keyed by the journal's module symbol. Check them once against coriolis-data and EDSY. | coriolis-data and EDSY agree on all 42 values. Public `Loadout` examples confirm two of them. An engineered power plant gives its own capacity in the journal. | Frontier statement only, if written by hand. | 42 (35 standard 2E–8A, 7 Guardian hybrid 2–8). |
| **F. Trader rules** | Implement as rules in code: ×6 per grade up, ×1/3 per grade down, ×6 to change group, all multiplied; same material type only. | Four statements agree: two wikis, EDEngineer's code and ed-mcp's code. Frontier's own statement could not be read. | None needed for rules (INFERRED); cite the sources in the docs. | 3 rules. |
| **G. Rolls per grade** | A rule in code: since update 18.08 (7 August 2024), rolls per grade are **fixed** by grade and engineer rank (Frontier, VERIFIED). The community table: rolls = 5 − (rank − grade). | This replaces the old random-roll estimates. Sources still disagree on whether a grade must be partly finished before moving up, so give a minimum and a full count. | Cite Frontier's update notes and the wiki. | 1 formula. |

### The licence situation in three sentences

Frontier publishes the journal for third-party tools, but I found no Frontier document that licenses anyone to redistribute game data. Its end user licence agreement forbids copying the game or harvesting data from it, and every established tool (EDMC, EDDI, Coriolis, EDSY, EDEngineer) bundles the data anyway, with a credit line saying the data is Frontier's (VERIFIED). The third-party compilations differ: EDDI and EliteDangerousCore are Apache-2.0 and EDEngineer is MIT, all without carving out the data. coriolis-data's JSON and FDevIDs grant no licence at all. EDSY is non-commercial, and the community wiki is CC BY-SA.

### The side questions

1. **Pinned blueprints:** the newest journal manual (version 38, covering Odyssey up to update 26, May 2026) has **no event or field** for pinning (VERIFIED). Nor do the 258 event typings of `kayahr/ed-journal` or EDMC's journal reader. The server cannot know what is pinned.
2. **Ships bought pre-built for ARX:** no documented field (VERIFIED). But the game writes two undocumented events: `ShipyardRedeem` (with `ShipType`, `BundleID`, `MarketID`) and `ShipRedeemed` (with `ShipType`, `NewShipID`). `kayahr/ed-journal` types both, and the same field names appear in the local files. A history scan can mark a stored ship as redeemed from a store bundle by its `ShipID`. `StoredShips` itself still has no such field.
3. **`Modifiers`:** each entry has `Label`, `Value` (not always present), `OriginalValue` and `LessIsGood`. Some entries carry a string in `ValueStr` instead. `PowerCapacity` is one of the manual's labels. Public `Loadout` examples show an engineered power plant listing `PowerCapacity`, with `OriginalValue` equal to the stock capacity (VERIFIED). A stock power plant has no `Engineering` block, so it needs table E.

### What contradicts the existing research

Section 7 lists eleven corrections. The four that matter most:

- coriolis-data's MIT grant covers only its JS, CSS, HTML and SVG files, so the JSON data is not MIT. Its recipes also contain errors.
- `pilotso11/ed-mcp` bundles only an engineer table. It downloads blueprint and material data when it runs.
- Rolls per grade are no longer random.
- FDevIDs `material.csv` has not changed since January 2021 and lacks 10 materials.

---

## 1. What was checked

| Item | How |
|---|---|
| Journal manual | Downloaded v38 from Frontier's host and extracted its text with `pdftotext`. `v39` and `v40` returned 404 on 2026-12-05. The PDF's Last-Modified is 28 April 2026; its changelog heads version 38 as changes for Odyssey up to update 26, May 2026. |
| Data repositories | Read the licence, README and data files of FDevIDs, coriolis-data, coriolis, EDSY, EDEngineer, EDDI, pilotso11/ed-mcp, EDMarketConnector, EDDiscovery, Odyssey Materials Helper and kayahr/ed-journal. Dates and licences come from the GitHub API. |
| Cross-checks | Scripts compared recipes, materials, engineers and power plants between sources. Section 4 has the counts. The scripts stayed outside the repository. |
| Frontier's position | Read the Elite Dangerous EULA, Frontier's website terms, its mod policy and legal notices, the journal manual's introduction, and the update notes for 18.08 (Type-8) and 4.4.0.0 (Operations). |
| Wikis | The Elite Dangerous community wiki (elite-dangerous.fandom.com) pages Material Trader, Materials and Engineers, read as wikitext through its MediaWiki API. The Elite wiki at wiki.alioth.net, pages Material Trader and Engineers. |
| Spansh | One GET to `https://spansh.co.uk/api/engineer/blueprints` (172 KB). |
| Local journals | Field names of the redeem events and of `Statistics`; whether every material symbol in the local files exists in FDevIDs and EDDI; whether any local count exceeds the community caps. Only yes/no answers and totals are recorded. |
| Not reachable | Frontier forum pages: HTTP 403, or 202 with an empty body. EliteDangerousCore on GitHub and on Codeberg: 404. Fandom's licensing page: 402. An archived copy of the media usage rules thread was not used, because the tool policy refused it. |

---

## 2. The publisher's position

### 2.1 Frontier's own documents

| Document | What it says that matters here | Label |
|---|---|---|
| Journal manual v38, introduction | Frontier wrote the journal so that tools developers can build richer tools, noting the demand from players for third-party tools. | VERIFIED |
| Elite Dangerous EULA (`frontier.co.uk/legal/elite-dangerous/eula`) | Clause 3(b): no copying, adapting, distributing or creating derivative works of any part of the Game, except as the EULA or the law allows. 3(d): no unauthorised software that harvests information about the Game. 3(e): no automated copying of content from the Game. 4.5: no collecting or harvesting of data from the Game or Frontier's systems. 5.1: Frontier owns all rights in the Game's content. The EULA grants no permission for third-party tools or data reuse. | VERIFIED |
| Website terms (`frontier.co.uk/legal/terms-and-conditions`, updated 25 September 2023) | Cover Frontier's websites only: personal, non-commercial use; no reuse, redistribution or derivative works of site content; no data mining or extraction tools. | VERIFIED |
| Mod policy (`frontier.co.uk/legal/mod-policy`) | Covers mods to Frontier's games: strictly non-commercial, and Frontier owns any element derived from the game. If Frontier provides no modding tools for a game, mods are not allowed. An external tool that reads the journal is not a mod as the policy defines one. | VERIFIED (text); INFERRED (that it does not apply) |
| Legal notices | "Elite", "Elite: Dangerous", "Elite Dangerous: Odyssey" and their logos are Frontier trade marks. | VERIFIED |
| "Elite Dangerous Media Usage Rules" (Frontier forum thread 510879) | As summarised by search results: covers non-commercial fan content such as fan sites; asks for a credit to Frontier Developments plc in an easily found place; offers a short credit line; says other uses should be raised with community@frontier.co.uk. EDSY cites this thread as Frontier's authorisation for its use of game data. | DOCUMENTED (search summary and EDSY's header); the thread itself COULD NOT CHECK |
| Frontier store terms (`frontierstore.net/terms-and-conditions`), which coriolis-data points to | Now redirects to `store.frontier.co.uk/moved`. | VERIFIED (the redirect) |
| Companion API developer terms | Not read; the CAPI is not used. | COULD NOT CHECK |

**What I did not find:** any Frontier statement that licenses third parties to copy or redistribute recipe tables, material lists or module statistics. That covers the EULA, the legal pages, the manual and searches of Frontier's support site (VERIFIED as far as searched). The journal manual's own engineer ID table is the only game-data table Frontier publishes for tools, and it is out of date (section 5.D).

### 2.2 How established tools bundle and credit this data

| Tool | Code licence | What game data it ships, and how | Credit and disclaimer | Label |
|---|---|---|---|---|
| **Coriolis / coriolis-data** | MIT, for JS, CSS, HTML and SVG files only | Ships JSON tables of ships, modules, blueprints and effects. Its LICENSE.md says all data and JSON are Frontier's intellectual property under Frontier's terms, and excludes them from the MIT grant. | README: made with assets from Elite: Dangerous with Frontier's permission, for non-commercial purposes; not endorsed by Frontier. | VERIFIED |
| **EDSY** | Creative Commons Attribution-NonCommercial 4.0, for design, markup and code | `eddb.js` (572 KB) holds ships, modules, materials, blueprints and effects. Its header says the game data remains Frontier's and is used as authorised by Frontier Customer Services, citing the media usage rules thread. | The same credit line as Coriolis. | VERIFIED |
| **EDMarketConnector** | GPL-2.0 or later | Bundles `modules.json` and `ships.json`, built by `coriolis-update-files.py` from coriolis-data (a git submodule) and FDevIDs `outfitting.csv`. | Acknowledgements: a copyright line naming Frontier Developments plc as the owner of Elite: Dangerous. | VERIFIED |
| **EDDI** | Apache-2.0 (LICENSE.md, LicenseFile.txt) | Materials, blueprint recipes, blueprint ids, engineers and modules are compiled into C# source. No carve-out for data. | LicenseFile.txt: Frontier is not liable and cannot support the app. README: logos and trade marks are not EDDI's. | VERIFIED |
| **EDEngineer** | MIT | `blueprints.json`, `entryData.json` and others bundled in the app. No carve-out for data. Archived. | No Frontier credit in the README (searched). | VERIFIED |
| **EDDiscovery** | Apache-2.0, for the public parts of the software only | Engineering data lives in its EliteDangerousCore library, which is no longer publicly reachable. | Not affiliated with or endorsed by Frontier. | VERIFIED (README); data COULD NOT CHECK |
| **Odyssey Materials Helper** | MIT for the public source | Its game data comes from separate packages (`nl.jixxed.ed.data:ed-data-api` and `ed-data-impl`, and `edomh-core`) fetched from the author's own package repositories. The "impl" parts are proprietary; the official binaries carry an EULA. | TRADEMARKS.MD: "Elite Dangerous" and "Odyssey" are Frontier's; the project is unofficial. | VERIFIED |
| **pilotso11/ed-mcp** (reference) | MIT, plus Apache-2.0 for one file | Bundles only `engineers.json`, converted from EliteDangerousCore `Engineers.cs` with an Apache NOTICE. Downloads coriolis-data (`develop` branch) and FDevIDs to the user's cache when it runs. Its SOURCES.md says these repositories grant no open licence for their data, and that downloading mirrors how Coriolis and EDSY use them. | NOTICE: game data is Frontier's intellectual property; not affiliated with Frontier, EDCD, Spansh and others. | VERIFIED |

### 2.3 What this means (INFERRED, not legal advice)

- Two layers of rights are in play. The **game facts** belong to Frontier, and no grant to redistribute them was found. The **compilation** (a particular file's selection and layout) may belong to whoever made it. Apache-2.0 and MIT licences from EDDI, EliteDangerousCore and EDEngineer cover only the second layer.
- The common practice is to bundle the data with a credit line and a disclaimer. EDSY and Coriolis also limit themselves to non-commercial use. A free, open-source MCP server would be in the same position as these tools.
- **CC BY-SA** (the community wiki): copying its tables would make the copied table an adaptation. That means attribution, and offering the adapted table under CC BY-SA or a compatible licence, alongside the project's own code licence. Reading the wiki to check a fact copies nothing.
- **CC BY-NC** (EDSY): its non-commercial condition is not an open-source licence term. Copying from EDSY would bring that condition along. Using EDSY only to cross-check a value copies nothing.
- **No licence** (FDevIDs, coriolis-data's JSON): no permission from the compiler at all, though EDMC and ed-mcp use both.
- Plain facts and rules (a ratio of 6 to 1, a cap of 300) are generally not protected as expression. The UK and EU also have a database right. Only the owner, or a lawyer, can weigh that. Asking Frontier at the address the media rules give is open to the owner.

---

## 3. Candidate sources

Each row: what it covers, its format, its keys (does it join to the journal?), how current it is, and its licence.

| Source | Covers | Format | Join keys | Currency | Licence | Label |
|---|---|---|---|---|---|---|
| **EDCD/FDevIDs** `material.csv` | 137 materials: id, symbol, grade, type, trader group, English name | CSV | `symbol` = journal symbol, case-insensitive (`ChemicalDistillery` against `chemicaldistillery`) | Last changed 2021-01-13. Lacks 10 Thargoid-war materials (section 5.A). | None. No licence file; the GitHub API returns none. | VERIFIED |
| FDevIDs `engineers.csv` | 38 engineers: id, system address, market id, name | CSV | `id` = `EngineerID` | Last changed 2021-10-28; complete as of December 2026 | None | VERIFIED |
| FDevIDs `outfitting.csv` | Module symbols, class, rating; 43 power plant symbols | CSV | `symbol` = journal `Item`, case-insensitive | Changed 2026-10-20 (Anaconda Mk II). Lists the 2026 "mercgear" modules. | None | VERIFIED |
| FDevIDs `bundles.csv` | 5 store bundles: id, name, sku | CSV | `id` = `BundleID` (INFERRED) | Last changed 2024-05-12. Lacks later bundles, for example the Type-8 and Nomad bundles. | None | VERIFIED |
| **EDCD/coriolis-data** (`develop`) | 100 blueprints with recipes and ranges; 91 effects with recipes; per-module blueprint and effect lists with engineers per grade; power plants | JSON | Blueprint key and `fdname` = `BlueprintName`, with exceptions. Effect key = journal symbol (`special_fsd_heavy`). Materials by **display name**. Engineers by **display name**. | `master` 2026-04-24; `develop` 2026-10-25, which holds 19 Operations-era blueprints that `master` lacks. `specials.json` changed 2025-07-23. | JSON is Frontier's IP; MIT covers code only | VERIFIED |
| **EDSY** `eddb.js` | Materials (140, with trader group), blueprints with recipes and maximum grade, 86 effects with recipes, all modules with statistics | JavaScript object | Material `fdname` = journal symbol; blueprint `fdname` = `BlueprintName` (exceptions as coriolis); effect `fdname` = journal symbol; module `fdname` = journal `Item` | Last commit 2026-11-21; database dated 2026-11-21. Includes Operations-era blueprints, with gaps marked TODO. No engineers. | Code CC BY-NC 4.0; data Frontier's | VERIFIED |
| **EDDI** (`develop`) `Material.cs`, `MaterialAmount.cs` | 147 materials: symbol, category, grade; caps computed as 350 − 50 × grade | C# | Journal symbol | 2026-09-06 | Apache-2.0 | VERIFIED |
| EDDI `Blueprint.cs`, `BlueprintTemplate.cs` | Journal `BlueprintID` mapped to blueprint and grade; 75 recipe templates by grade (62 filled; 13 for Guardian and 2026 Operations blueprints are empty) | C# | `BlueprintID` and `BlueprintName` with `_` removed | 2026-08-30 (Operations names added, recipes not) | Apache-2.0 | VERIFIED |
| EDDI `Engineer.cs` | 38 engineers: id, name, system, system address, station, market id, body, specialties | C# | `EngineerID` | 2026-07-13 | Apache-2.0 | VERIFIED |
| **EDEngineer** `blueprints.json`, `entryData.json` | 1,172 entries: blueprints by module type, name and grade with engineers and ingredients; effects; 26 engineer unlock costs; synthesis; technology broker. 371 items with rarity, kind and group; 10 cap overrides. Code gives caps by grade and trader rates. | JSON and C# | Display names only. `FormattedName` is **not** the journal symbol (`adaptiveencryptorscapture` against the journal's `adaptiveencryptors`). | Last commit 2024-03-22; archived 2025-07-04. Predates the 2026 blueprints and the 4 Colonia on-foot engineers. | MIT | VERIFIED |
| **EliteDangerousCore** `Engineers.cs` (via ed-mcp's `src/catalog/data/engineers.json`) | 38 engineers: system, base, planet, coordinates, how they are discovered, invitation, unlock, reputation, permit, on-foot flag | JSON (converted from C#) | Name only. Join to `EngineerID` through EDDI or FDevIDs; names match. | ed-mcp copy is out of date for 4 on-foot engineers (section 5.D). The original repository: COULD NOT CHECK. | Apache-2.0 (per ed-mcp's NOTICE) | VERIFIED (copy); DOCUMENTED (origin) |
| **Spansh** `/api/engineer/blueprints` | 25 ship engineers with system and coordinates; 62 module groups, each with its journal `Item` symbols, blueprint names, engineers per grade, effect symbols and engineers | JSON over HTTP; not in Spansh's OpenAPI document | Lower-case journal-style names (`fsd_longrange`, `special_fsd_heavy`, `int_hyperdrive_overcharge_size2_class1`) | Live. Has the Operations-era blueprint names. | No published terms (`docs/research/data-apis.md`) | VERIFIED |
| **Community wiki** (elite-dangerous.fandom.com) | Trader rules and grids, caps, per-engineer modules with highest grade, unlock requirements, referral chain, the per-roll progress table, pinning | Wiki text | Display names only | Engineers page edited 2026-10-09; Material Trader 2026-10-19; Materials 2026-07-27. Has the August 2024 changes. | CC BY-SA (the API reports "CC-BY-SA"; version not stated) | VERIFIED |
| **Elite wiki** (wiki.alioth.net) | Trader rules, engineer list with unlocks | Wiki text | Display names | Last edited April 2021 | None shown | VERIFIED |
| **Journal manual v38** §15.10 | Engineer ids for 20 engineers | PDF table | `EngineerID` | Lacks the 5 engineers added from 2018 and all 13 on-foot engineers; misspells two names (section 5.D) | Frontier's | VERIFIED |
| **Odyssey Materials Helper** | Ship and on-foot engineering in the app | Proprietary packages | Unknown | Active | Data not public | VERIFIED (not usable) |

---

## 4. Cross-checks between sources

| Check | Result | Label |
|---|---|---|
| FDevIDs and EDSY materials: type, trader group, grade, English name | 137 of 137 identical. EDSY adds 3 newer materials. | VERIFIED |
| Community wiki trader grids and FDevIDs (group and grade) | 108 of 108 identical | VERIFIED |
| FDevIDs and EDDI material symbols | EDDI has every FDevIDs symbol, plus 10 more: `tg_abrasion01`, `tg_abrasion02`, `tg_abrasion03`, `tg_causticcrystal`, `tg_causticgeneratorparts`, `tg_causticshard`, `tg_interdictiondata`, `tg_shutdowndata`, `tg_structuraldata02`, `unknowncorechip`. One grade differs: `tg_shipflightdata` is 3 in FDevIDs and EDSY, 4 in EDDI. | VERIFIED |
| Local journals and material tables | Every material symbol in the local files (62 distinct) is in FDevIDs and in EDDI. In 29 `Materials` snapshots, no count exceeds the community cap for its grade, and none sits exactly at it. | VERIFIED |
| Grade recipes, coriolis-data `develop` against EDSY | 355 identical, 6 differ (3 of them 2026 blueprints). Name mismatches leave 24 blueprints only in coriolis-data and 4 only in EDSY. EDSY folds limpet and life-support blueprints into `Misc_*`. | VERIFIED |
| Grade recipes, EDDI against EDSY | 291 of 291 identical | VERIFIED |
| Grade recipes, EDDI against coriolis-data `master` | 328 identical, 3 differ: `Armour_Explosive` G3, `Misc_ChaffCapacity` G1, `ShieldCellBank_Rapid` G4. In all three EDDI, EDSY and EDEngineer agree with each other. | VERIFIED |
| Effect recipes, coriolis-data against EDSY | 73 identical, 13 differ. coriolis has 5 effects EDSY lacks. | VERIFIED |
| The 13 differences, against EDEngineer | Wherever EDEngineer has the effect, it agrees with EDSY. That covers 9: Thermal Vent, Fast Charge, Thermo Block, Force Block, Double Braced (shield generator), Stripped Down, Layered Plating, Reflective Plating, Screening Shell. coriolis has no recipe for 4: Choke Canister, Feedback Cascade, Plasma Slug (legacy), Super Penetrator (legacy). Drag Munitions differs (5 or 2 molybdenum) with no third source. Dazzle Shell has 3 or 4 ingredients depending on the source. | VERIFIED |
| Highest grade per engineer and module type, coriolis-data against EDEngineer | 133 of 143 pairs agree; 10 differ, 7 of them on manifest, wake and kill warrant scanners | VERIFIED |
| The same, coriolis-data against Spansh | 127 of 146 agree; 19 differ | VERIFIED |
| Disputed pairs against the wiki's per-engineer lists | Each source loses some. Wiki agrees with EDEngineer and Spansh on Ram Tah, hatch breaker G3, and on Lori Jameson, manifest scanner G3. It agrees with coriolis on Lori Jameson, life support G4. It agrees with coriolis against Spansh on Petra Olmanova's G5 chaff, ECM, missiles and torpedoes, and on Etienne Dorn's G5 scanners and plasma accelerator. | VERIFIED |
| Is the highest grade uniform per engineer and module? | Yes in coriolis-data, except single-grade ammo-capacity blueprints and Plasma Conversion | VERIFIED |
| Engineers, FDevIDs against EDDI | 38 of 38 identical in id, name, system address and market id | VERIFIED |
| Engineers, EDDI against EliteDangerousCore (ed-mcp copy) | 38 of 38 identical in system and base | VERIFIED |
| Referral chain, EliteDangerousCore against the wiki | Agree except Bill Turner: common knowledge in EliteDangerousCore, a referral from Selene Jean in the wiki | VERIFIED |
| Stock power plants, coriolis-data against EDSY | 42 of 42 identical | VERIFIED |
| Stock power plants against public journal data | Two `Loadout` events in ed-mcp's test fixtures show `PowerCapacity` with `OriginalValue` 30.0 on a 7A and 25.2 on a 6A, matching both tables | VERIFIED |

---

## 5. Table by table

### A. Materials

**What the table needs:** symbol, display name, type (raw, manufactured, encoded), trader group, grade, cap.

- **FDevIDs `material.csv`** fits best. Every column the table needs is there, the journal symbol joins case-insensitively, and it agrees with EDSY and the wiki everywhere they overlap (section 4) (VERIFIED). Raw groups are numbered 1 to 7, as the trader shows them. Thargoid, Guardian and obelisk items have group `None`, meaning not tradeable. One English name carries a trailing space (`Untypical Shield Scans `). It has **no licence**, and it lacks 10 newer Thargoid-war materials (VERIFIED).
- **EDDI `Material.cs`** (Apache-2.0) has 147 materials, the 10 included, with symbol, category and grade. It has no trader group, and its English names sit in resource files (VERIFIED).
- **EDSY** agrees with FDevIDs and adds 3 newer materials, but is non-commercial (VERIFIED).
- **EDEngineer** keys by display name, and its `FormattedName` is not the journal symbol, so it does not join without a mapping (VERIFIED).
- **The 10 newer materials:** sources disagree on grade, type and cap. `tg_interdictiondata` is encoded grade 3 in EDDI, but encoded "very rare" with a cap of 200 in EDEngineer. `tg_shutdowndata` is manufactured grade 3 in EDDI, but encoded "rare" with a cap of 300 in EDEngineer (VERIFIED). None of them is tradeable. Some appear in Guardian and anti-Thargoid recipes: EDSY's Anti-Guardian Zone Resistance uses three of them.

**Caps by grade: 300, 250, 200, 150, 100 (grades 1 to 5).** Independent statements:

| Source | Statement | Label |
|---|---|---|
| Community wiki, Materials page | A table of storage capacity per grade with these five figures | VERIFIED |
| EDEngineer, `Extensions.cs` | `MaximumCapacity()` returns 300, 250, 200, 150, 100 by rarity | VERIFIED |
| EDDI, `MaterialAmount.cs` | Maximum = 350 − 50 × grade | VERIFIED |
| Frontier developer post on the 3.0 features (forum) | The five figures by tier | DOCUMENTED (search summary only) |
| Local journals | Grade 5 = 100 (earlier spot-check replay). Grades 1–4 never reached. | VERIFIED (grade 5 only) |

The wiki's trader page edit history adds a weak confirmation: an editor noted that grade 3 cannot exceed 200. EDEngineer overrides the cap for two Thargoid items (200 and 300), and nothing else supports those values (COULD NOT CHECK).

**Recommendation.** Write the project's own table of about 147 rows: symbol, type and grade from EDDI (Apache-2.0); the trader group for the 108 tradeable materials from the trader grid; caps from the rule. Test once, during the build of the table, that it agrees with FDevIDs and EDSY. **Crediting:** EDDI's Apache-2.0 notice; a line that the data is Frontier's. **Owner decides:** whether FDevIDs' missing licence is acceptable (it is less work, and EDMC and ed-mcp use FDevIDs); and whether the 10 Thargoid-war materials go in with their grade marked uncertain, or stay out.

### B. Engineering blueprints

**What the table needs:** for each module type and blueprint, the ingredients at each grade; which engineers offer it and up to which grade.

**Recipes**

- **EDDI** (Apache-2.0): `Blueprint.cs` maps each journal `BlueprintID` to a blueprint and grade, including pre-engineered modules. `BlueprintTemplate.cs` holds the recipes: 62 filled templates and 13 empty ones (Guardian, and the 2026 Operations blueprints). Agreement with EDSY: 291 of 291. Material references resolve to journal symbols through `Material.cs` (VERIFIED). Several module families share one recipe family: limpets, life support, chaff and heat sink launchers use "Misc", and wake and warrant scanners use "Sensor". EDDI's code does this mapping explicitly.
- **coriolis-data** (`develop`): 100 blueprints keyed by `BlueprintName`, materials by display name. Three grade recipes are wrong; three sources outvote it (section 4). Two component names will not join to FDevIDs by name: the typo `Adaptive Encyptors Capture`, and `Untypical Shield Scans` against FDevIDs' trailing space. One key differs from its own `fdname`: `MC_Overcharged` against `Weapon_Overcharged` (VERIFIED). The JSON is not licensed by Coriolis.
- **EDSY**: agrees with EDDI wherever both have a recipe (VERIFIED); non-commercial.
- **EDEngineer** (MIT): by module type, display name and grade; frozen at March 2024 (VERIFIED).
- **Spansh**: names and engineers only, no recipes (VERIFIED).

**Engineers per blueprint and grade**

- coriolis-data `modules.json` (per module, blueprint and grade); Spansh (per module, blueprint and grade); EDEngineer (per entry). None is clean: section 4 shows 10 to 19 disputed pairs out of about 145, and the wiki sides with each source in different cases (VERIFIED). EDDI has only each engineer's specialties.
- Name spellings differ: coriolis has `Felicty Farseer` and a different quoting of Tod McQuinn; EDEngineer has `Tod McQuinn`; the journal manual's table misspells two names (section 5.D). **Join engineers by `EngineerID`**, with a name map per source (VERIFIED).
- The highest grade is the same for every blueprint of a module type, apart from the exceptions in section 4. A table of (engineer, module type, highest grade), about 150 rows, plus each blueprint's own top grade, carries the same information (VERIFIED in coriolis-data).

**The 2026 Operations blueprints (update 4.4.0.0, 30 June 2026)**

- Frontier's notes list 2 blueprints bought with Merc Coin (Thermal Plasma Conversion for lasers; Scoop Rate Enhanced for fuel scoops). They also list pre-engineered hardpoints, core and internal modules that engineers can upgrade (VERIFIED). coriolis-data `develop` carries recipes for 19 such blueprints, and EDSY for most of them, with gaps marked TODO. Those recipes include **Merc Coin** as an ingredient (VERIFIED).
- **The journal's blueprint names for these are uncertain.** EDDI, built from blueprint ids seen in real journals, uses names such as `FuelScoopEfficiency`, `RailGunLongShot`, `CargoRackS5C1Extended` and `PowerDistributorS6C5SupportFocused`. Spansh independently uses the same names in lower case with underscores (`fuelscoop_efficiency`, `railgun_longshot`, `cargoracks5c1_extended`). coriolis-data and EDSY use `FuelScoop_ScoopRateEnhanced`, `Weapon_EnduringFeedback`, `CargoRack_Extended` (VERIFIED). INFERRED: the EDDI/Spansh form is the journal's, so the coriolis and EDSY recipes for these would not join by name. EDDI's recipes for them are empty.
- The local `Statistics` event has `MercCoins_Current`, `MercCoins_Spent_On_Engineering` and three more `MercCoins_*` fields (VERIFIED, field names only). They are undocumented. Merc Coin is not among the materials.

**Recommendation.** Recipes from EDDI (Apache-2.0), keyed by `BlueprintID` and blueprint name. Engineer access as a table of about 150 rows, seeded from EDEngineer (MIT) or coriolis-data, with the ~20 disputed pairs checked at the game's engineer screens or against the wiki. The Operations blueprints (about 19 blueprints × 5 grades, with Merc Coin costs) need checking in game, or deferring. **Crediting:** EDDI's Apache-2.0 notice; EDEngineer's MIT notice if used; Frontier statement. **Owner decides:** include the Operations blueprints now or later; how much in-game checking to fund.

### C. Experimental effects

- Effects are named by module-group-specific symbols (for example `special_shield_kinetic` on shield generators, `special_shieldbooster_kinetic` on boosters), so one recipe per symbol suffices (VERIFIED in coriolis-data, EDSY and Spansh).
- **coriolis-data `specials.json`**: 91 effects keyed by journal symbol. At least 9 recipes are contradicted by both EDSY and EDEngineer, and 4 have no recipe. Last changed 2025-07-23 (VERIFIED).
- **EDSY**: 86 effects keyed by journal symbol; agreed with EDEngineer in every comparable case. It lacks 5 that coriolis has (Ion Disruptor, Mass Lock Munition, Penetrator Payload, Plasma Slug for plasma accelerators, Feedback Cascade). Non-commercial (VERIFIED).
- **EDEngineer** (MIT): effects per module type by display name. It does not join without a symbol map, and it disagrees with itself on Dazzle Shell. Frozen at 2024 (VERIFIED).
- **Spansh**: per module group, the effect symbols, names and engineers, but no recipes. It is the cleanest symbol map (VERIFIED).
- **EDDI**: none.

**Recommendation.** Write about 91 rows (about 285–330 ingredient entries). Seed recipes from EDEngineer (MIT), take symbols and the module-to-effect lists from Spansh or coriolis-data, and check every row against EDSY. Settle Dazzle Shell, Drag Munitions and any effect added since 2024 in game. **Crediting:** EDEngineer's MIT notice; Frontier statement. **Owner decides:** whether EDSY may serve as a cross-check while building the table (INFERRED: checking against it copies nothing).

### D. Engineers

**What the table needs:** name, `EngineerID`, system, base, how the player learns of them, invitation and unlock requirements, referrals. Ship engineers first; on-foot noted separately.

| Source | IDs | System and base | Discovery and referral | Invitation and unlock | On-foot engineers | Label |
|---|---|---|---|---|---|---|
| FDevIDs `engineers.csv` | yes | system address and market id only | no | no | all 13 | VERIFIED |
| EDDI `Engineer.cs` | yes | yes, plus body | no | no | all 13 | VERIFIED |
| EliteDangerousCore (ed-mcp copy) | no; join by name | yes, plus coordinates and planet | yes | yes, out of date for 4 | all 13 | VERIFIED |
| Community wiki | no | yes | yes, as a referral table | yes, current | all 13 | VERIFIED |
| EDEngineer | no | no | no | material or commodity cost for 26 | 9 of 13 (not the 4 Colonia ones) | VERIFIED |
| Spansh | no | system and coordinates | no | no | none (25 ship engineers) | VERIFIED |
| coriolis-data | no | no | no | no | none | VERIFIED |
| Journal manual §15.10 | 20 only | no | no | no | none | VERIFIED |

- **Out of date in the EliteDangerousCore copy:** Frontier's 18.08 notes lowered four on-foot requirements: Hero Ferrari 5 Settlement Defence Plans (was 15); Yarden Bond 5 Smear Campaign Plans (was 8); Wellington Beck 15 entertainment items in total; Kit Fowler 5 Opinion Polls (was 10). The ed-mcp copy still has the old figures; the wiki has the new ones (VERIFIED).
- **The manual's id table** lists only the 20 original engineers. It writes "Zachariah Nemo" and "Marco Quent", where the journal and the manual's own example write "Zacariah Nemo" and "Marco Qwent". It abbreviates "Col." and "Prof." It lists progress values Invited, Acquainted, Unlocked and Barred, while the game writes Known (earlier spot-check) (VERIFIED). Use the id, never the name.

**Recommendation.** 38 rows: ids, systems, bases and stations from EDDI (Apache-2.0); discovery, invitation and unlock text from EliteDangerousCore (Apache-2.0), rewritten in the project's own words and corrected from Frontier's 18.08 notes; the referral chain checked against the wiki (one disagreement: Bill Turner). **Crediting:** Apache-2.0 notices for EDDI and EliteDangerousCore; Frontier statement. **Owner decides:** whether on-foot engineers go in now; the journal reports their progress anyway.

### E. Stock power plant capacity

- **coriolis-data** `modules/standard/power_plant.json` and **EDSY** agree on all 42 capacities. The standard plants run from 2E 6.4 MW to 8A 36 MW. The Guardian hybrid plants (class 2–8, rated A) run from 12.7 MW to 47.5 MW (VERIFIED).
- **FDevIDs `outfitting.csv`**, updated for October 2026, lists 43 power plant symbols: the same 42 plus `Int_PowerPlant_Size2_Class1_free`. INFERRED: that is a starter-ship variant of 2E. No new power plant appeared with the 2024–2026 ships. coriolis-data's file last changed in 2024 (VERIFIED). Spansh also lists fighter and size-0 variants that no player ship fits.
- An engineered plant reports its capacity itself in `Modifiers` (section 6), so the table only serves stock plants.

**Recommendation.** Write the 42 rows by hand (class, rating, MW), keyed by the journal's `Item` symbol (`int_powerplant_size{2..8}_class{1..5}` and `int_guardianpowerplant_size{2..8}`), and alias the `_free` variant. Cross-check once against both sources. **Crediting:** a Frontier statement. **Owner decides:** nothing new; decision 2 of 2026-12-05 already approved this table.

### F. Material trader rules

| Source | Up one grade | Down one grade | Other group | Combined | Notes | Label |
|---|---|---|---|---|---|---|
| Community wiki, Material Trader | 6 → 1 | 1 → 3 | 6 → 1 | Multiply the factors. Two full tables for 1–5 grades. | Marks impossible trades (input above the cap) | VERIFIED |
| Elite wiki (alioth), 2021 | 6 → 1 | 1 → 3 | 6 → 1, however many groups apart | Multiply | One typo (1291 for 1296); mentions a pre-3.0 total cap | VERIFIED |
| EDEngineer, `MaterialTrader.cs` | 6^n | 3^n | 6 at the same grade; 2 → 1 one grade down | Implemented | Does not compute trading up across groups; same type only; Thargoid, Guardian and commodities excluded | VERIFIED |
| pilotso11/ed-mcp, `trade.ts` | 6^n | 3^n | ×6 | Multiply | Follows the alioth page | VERIFIED |
| Frontier (3.0 notes, forum) | — | — | — | — | Not readable | COULD NOT CHECK |

All statements agree. Further rules: a trader deals in one type only (raw, manufactured or encoded); materials with no group (Thargoid, Guardian, obelisk data) cannot be traded (VERIFIED in EDEngineer's code and FDevIDs' `None` groups). Traders appeared in 3.0 (27 February 2018, per the wiki).

**Recommendation.** Rules in code; cite the sources in a comment or doc. No table, and INFERRED no licence question.

### G. Rolls per grade

- **Frontier, update 18.08 (7 August 2024):** engineer rolls now give "a fixed roll depending on the grade of the recipe and the commander rank" with the engineer (VERIFIED). Before that, progress per roll was random.
- **Community wiki, Engineers page, "Engineering rebalance":** progress per roll is 20%, 25%, 34%, 50% or 100% when the engineer rank is 0, 1, 2, 3 or 4 above the grade. So **rolls = 5 − (rank − grade)**: grade 5 at rank 5 takes 5 rolls, grade 1 at rank 5 takes 1 (VERIFIED as the wiki's statement; the figures themselves are community-measured).
- **ed-mcp** defaults to 1, 2, 3, 4, 5 rolls for grades 1–5, the wiki's rank-5 row (VERIFIED).
- **Older estimates** (forum and Steam, before August 2024): about 7–9 rolls to finish grade 5, with reports from 6 to 13. They describe the old random system and are obsolete (DOCUMENTED).
- **Still disputed: must a grade be partly finished before moving up?** The community wiki says no: once the engineer rank allows the next grade, you can move up after one roll. The alioth wiki (2021) says the previous grade must reach 70%. The journal manual (text from 2018) says the next grade becomes available once quality reaches some threshold (VERIFIED, all three statements). The minimum number of rolls to reach grade 5 therefore differs between sources.
- The journal gives what the rule needs: `EngineerProgress` has `Rank` and `RankProgress` per engineer (VERIFIED, manual).

**Recommendation.** A rule in code, keyed on grade and the player's rank from `EngineerProgress`. Answers give both a **minimum** (one roll per lower grade, where the rank allows) and a **full** count (each grade finished), and say the per-roll figures are community-measured. **Owner decides:** whether the default plan assumes minimum or full.

---

## 6. The journal questions

### 6.1 Pinned blueprints

- **Manual v38:** a full-text search of the extracted text finds no event or field for pinning; "pin" occurs only inside other words (VERIFIED).
- `kayahr/ed-journal` has 258 event typing files, and none concerns pinning (VERIFIED, file list). EDMC's `monitor.py` has none (VERIFIED, searched).
- The community wiki documents the mechanic: one pinned blueprint per engineer, which can be crafted at remote workshops, and remote crafting adds no reputation (VERIFIED as the wiki's statement).
- **Answer:** the server cannot know what is pinned. The engineer tool's description should say so, as `docs/feature-requests.md` proposes.

### 6.2 Ships bought pre-built for ARX

- **Manual v38:** no field or event mentions ARX, a bundle, a redemption of a ship, or a store purchase (VERIFIED, searched).
- **Undocumented events:** `ShipyardRedeem` (`ShipType`, `ShipType_Localised`, `BundleID`, `MarketID`) and `ShipRedeemed` (`ShipType`, `ShipType_Localised`, `NewShipID`). Typed by `kayahr/ed-journal` since 2025; the same field names appear in the local files (VERIFIED, names only). Neither is in manual v38.
- `StoredShips`, `Loadout`, `ShipyardBuy` and `ShipyardNew` carry no such flag (VERIFIED, manual and local field names).
- **Answer:** a history scan can mark a ship as redeemed from a store bundle by matching `ShipRedeemed.NewShipID` to the `ShipID` in `StoredShips`. That works only if the journal that holds the redemption is still on disk. FDevIDs `bundles.csv` names only 5 bundle ids (VERIFIED). INFERRED: ARX pre-built ships are redeemed this way. COULD NOT CHECK: whether other kinds of bundle are too.

### 6.3 What `Modifiers` contains, and power capacity

- **Manual v38, `Loadout` (§3.4):** the `Engineering` block lists `EngineerID`, `Engineer`, `BlueprintID`, `BlueprintName`, `Level`, `Quality`, `ExperimentalEffect`, and an array the manual calls **`Modifications`**. Each entry has `Label` (one of the attribute names in §15.11), `Value` (may not always be present), `OriginalValue` and `LessIsGood` (VERIFIED).
- **Manual v38, `EngineerCraft` (§8.13):** the same array is called **`Modifiers`**, with `Value` and `OriginalValue` as floats. Some modifications have string values instead: `Label` plus `ValueStr`. The named string labels are `WeaponMode`, `DamageType` and `CabinClass` (VERIFIED).
- **The game writes `Modifiers` in `Loadout` too.** The manual's `Modifications` is wrong (VERIFIED: kayahr's `Loadout` typing, public `Loadout` examples, and the earlier local spot-check). kayahr also types `ValueStr_Localised` and `Value_Localised`.
- **Power capacity:** §15.11 lists `PowerCapacity` among the attributes (VERIFIED). Two public `Loadout` events (ed-mcp test fixtures, with ship names removed) show a `PowerPlant_Boosted` power plant whose `Modifiers` include `PowerCapacity`, with `Value` the engineered capacity and `OriginalValue` the stock capacity (VERIFIED). EDSY maps the label `PowerCapacity` to power capacity in its journal import (VERIFIED). The manual itself does not say which labels each module lists.
- **Consequence:** for an engineered power plant, capacity comes from the journal. For a stock plant (no `Engineering` block), table E supplies it.

---

## 7. Corrections to earlier research

| # | Where | It said | What I found | Label |
|---|---|---|---|---|
| 1 | `docs/plan.md` §9.5 | The best-known blueprint data sits in an MIT-licensed project | coriolis-data's LICENSE.md limits MIT to JS, CSS, HTML and SVG files, and declares all data and JSON Frontier's intellectual property under Frontier's terms. The JSON is not MIT. | VERIFIED |
| 2 | `stack-and-prior-art.md` §5.1 | ed-mcp bundles an Apache-2.0 engineering table from EliteDangerousCore | It bundles only an **engineer** table (locations and unlocks) from EliteDangerousCore `Engineers.cs`. Blueprint, effect, module and material data are downloaded from coriolis-data `develop` and FDevIDs when it runs, not bundled. | VERIFIED |
| 3 | `data-apis.md` §4.7 | EDEngineer archived 2024-03-22 | Archived 4 July 2025 (GitHub banner); 2024-03-22 is its last commit. `journal-files.md` had the right date. | VERIFIED |
| 4 | `data-apis.md` §4.7, §5; `journal-files.md` §8 | Caps exist only in community posts; no machine-readable source | EDEngineer's and EDDI's code both compute 300/250/200/150/100 by grade; the wiki has a table | VERIFIED |
| 5 | `data-apis.md` §5 | Unlock requirements and referral chains are in no dataset | EliteDangerousCore `Engineers.cs` (Apache-2.0) has them, though partly out of date; the wiki too | VERIFIED |
| 6 | `journal-files.md` §8 | FDevIDs: 137 engineering materials | The count is right, but 10 Thargoid-war materials are missing and the file has not changed since 2021-01-13 | VERIFIED |
| 7 | `journal-files.md` §8 | coriolis-data `blueprints.json` is keyed by the journal's `BlueprintName`; use it for recipes | Mostly keyed that way, with one mismatched key and 2026 names that likely do not match the journal. It has 3 wrong grade recipes and at least 9 wrong effect recipes (section 4). | VERIFIED |
| 8 | `journal-files.md` §8; `feature-requests.md` B | Rolls per grade: source unknown; an estimate only, give a range | Fixed by grade and rank since 7 August 2024 (Frontier); exact table on the wiki. Only the "minimum against full" question remains. | VERIFIED |
| 9 | `journal-files.md` §8 | Odyssey Materials Helper: data embedded in the Java application (INFERRED) | Its data comes from separate, partly proprietary packages outside the public repository | VERIFIED |
| 10 | `journal-files.md` §8 | EDSY: no licence visible | `eddb.js` header: code CC BY-NC 4.0; game data Frontier's, used under Frontier's media usage rules | VERIFIED |
| 11 | `data-apis.md` §4.1 and table f2 | Spansh `/api/engineer/blueprints` not exercised | One GET: 25 ship engineers; per module group, journal item symbols, blueprint names, effect symbols and engineers per grade; no recipes | VERIFIED |

Also new, though not an error in earlier work: manual v38 names the `Loadout` modifier array `Modifications`, while the game writes `Modifiers` (section 6.3). The pinned-blueprint finding in `feature-requests.md` holds. The ARX finding there holds for `StoredShips`, but the redeem events make the question partly answerable (section 6.2).

---

## 8. In passing: synthesis and technology broker recipes

Out of scope; noted only.

| Source | Synthesis | Technology broker | Label |
|---|---|---|---|
| EDEngineer | 65 entries | 51 entries | VERIFIED (counts) |
| Community wiki | yes (pages exist) | yes | VERIFIED (links on the Materials page) |
| coriolis-data, EDSY | none found | none found | VERIFIED (searched) |
| EDDI | event handling only; recipes not checked | not checked | COULD NOT CHECK |
| EliteDangerousCore | unknown | unknown | COULD NOT CHECK |

---

## 9. Decisions for the owner

1. **The licensing posture for compiled tables.** Three options:
   - (a) **Bundle, with credit**, as EDMC, EDDI, EDEngineer and Coriolis do.
   - (b) **Download when the server runs** and never redistribute, as ed-mcp does. This conflicts with plan.md's "tables compiled into the binary", adds a network dependency to journal answers, and inherits coriolis-data's errors.
   - (c) **Bundle tables written in the project's own format**, seeded only from Apache-2.0 and MIT compilations (EDDI, EliteDangerousCore, EDEngineer), with the rest checked in game. This report recommends (c).
   - Optionally, ask Frontier's community team, the contact the media usage rules give, for its position.
2. **Which compilations may be copied from**, as opposed to used only to cross-check: Apache-2.0 and MIT (recommended); FDevIDs and coriolis-data JSON (no licence from the compiler); the wiki (CC BY-SA, share-alike); EDSY (non-commercial).
3. **The project's own licence, and a NOTICE file:** Apache-2.0 notices for EDDI and EliteDangerousCore, MIT for EDEngineer if used, and a statement that Elite Dangerous game data is Frontier's, is not covered by the project's licence, and that the project is not affiliated with or endorsed by Frontier.
4. **The 2026 Operations blueprints and Merc Coin costs:** in the first version, or deferred until their journal names are confirmed from a real `EngineerCraft` or `Loadout` line.
5. **The 10 Thargoid-war materials:** in, with grade and cap marked uncertain, or out.
6. **Rolls:** default to the minimum path, the full path, or always show both.
7. **How much in-game checking to fund:** about 20 disputed engineer/module grades, about 14 effect recipes, and the Operations blueprints (about 95 grade rows).

---

## 10. What I could not verify

- **Frontier's media usage rules thread** (forum 510879): blocked to automated fetching. Its content is known only from search summaries and from EDSY's header.
- **Frontier's own statements** of the caps (3.0 developer post) and of the trader rates (3.0 notes): forum only; search summaries only.
- **EliteDangerousCore itself:** 404 on GitHub and Codeberg. Only ed-mcp's converted copy and its NOTICE were read, so the origin's licence is DOCUMENTED, and whether the upstream has newer unlock text is unknown.
- **The journal's `BlueprintName` for the 2026 Operations blueprints:** sources disagree, and no public journal line was found.
- **Grade, type and cap of the 10 newer Thargoid materials:** sources disagree.
- **Whether a grade must be partly finished before the next:** sources disagree. The exact per-roll percentages are community-measured; Frontier confirms only that rolls are fixed.
- **Which source is right on each disputed engineer/module grade:** the wiki was checked for six; the rest are open.
- **Dazzle Shell** (3 or 4 ingredients) and **Drag Munitions** (2 or 5 molybdenum).
- **Whether `ShipyardRedeem` is written only for ARX pre-built ships**, and whether `BundleID` always matches an id in a public list.
- **Whether Merc Coin appears in `EngineerCraft` ingredients**, and how pre-engineered modules appear when upgraded.
- **The Companion API developer terms**, and Spansh's terms for its engineer endpoint, which is undocumented and could change.
- **The version of the community wiki's CC BY-SA licence** (Fandom's licensing page returned 402).
- **The cap override values** EDEngineer gives two Thargoid items (200 and 300).

---

## 11. Sources

**Frontier**
- Player Journal manual v38: https://hosting.zaonce.net/community/journal/v38/Journal_Manual_v38.pdf
- Update 4.4.0.0, "Operations": https://www.elitedangerous.com/news/updates/4-4-0-0
- Update 18.08, "Type-8" (engineering changes): https://www.elitedangerous.com/news/updates/4-0-18-08
- Elite Dangerous EULA: https://www.frontier.co.uk/legal/elite-dangerous/eula
- Website terms and conditions: https://www.frontier.co.uk/legal/terms-and-conditions
- Mod policy: https://www.frontier.co.uk/legal/mod-policy
- Legal notices (trade marks): https://www.frontier.co.uk/legal/legal-notices
- Media usage rules (not readable): https://forums.frontier.co.uk/threads/elite-dangerous-media-usage-rules.510879/
- Frontier store terms (now redirects): https://www.frontierstore.net/terms-and-conditions/

**Data and tools**
- EDCD/FDevIDs: https://github.com/EDCD/FDevIDs (`material.csv`, `engineers.csv`, `outfitting.csv`, `shipyard.csv`, `bundles.csv`, `How to determine MatTrader and Broker type`, README)
- EDCD/coriolis-data: https://github.com/EDCD/coriolis-data (LICENSE.md; `develop`: `modifications/blueprints.json`, `specials.json`, `modules.json`, `modifications.json`; `modules/standard/power_plant.json`)
- EDCD/coriolis: https://github.com/EDCD/coriolis (README.md, LICENSE.md, `src/app/utils/JournalUtils.js`, `__tests__/fixtures/`)
- taleden/EDSY: https://github.com/taleden/EDSY/blob/master/eddb.js
- msarilar/EDEngineer: https://github.com/msarilar/EDEngineer (LICENSE; `EDEngineer/Resources/Data/blueprints.json`, `entryData.json`; `EDEngineer.Models/Utils/Extensions.cs`, `EntryData.cs`, `MaterialTrading/MaterialTrader.cs`)
- EDCD/EDDI: https://github.com/EDCD/EDDI (`develop`: `DataDefinitions/Material.cs`, `MaterialAmount.cs`, `Rarity.cs`, `Engineer.cs`, `Blueprint.cs`, `BlueprintTemplate.cs`; LICENSE.md; LicenseFile.txt; README.md)
- pilotso11/ed-mcp: https://github.com/pilotso11/ed-mcp (NOTICE; `src/catalog/data/SOURCES.md`; `src/catalog/data/engineers.json`; `src/materials/trade.ts`; `src/materials/needs.ts`; `test/fixtures/builds/loadout-corsair.json`, `loadout-mamba.json`, README.md)
- EDDiscovery: https://github.com/EDDiscovery/EDDiscovery (README.md, `.gitmodules`); EliteDangerousCore (unreachable): https://github.com/EDDiscovery/EliteDangerousCore , https://codeberg.org/EDDiscovery/EliteDangerousCore
- EDCD/EDMarketConnector: https://github.com/EDCD/EDMarketConnector (`docs/Acknowledgements and License.md`, `coriolis-update-files.py`, `.gitmodules`, `monitor.py`)
- jixxed/ed-odyssey-materials-helper: https://github.com/jixxed/ed-odyssey-materials-helper (LICENSE, NOTICE, EULA.MD, TRADEMARKS.MD, `application/gradle/configs/dependencies.gradle`, `.../templates/horizons/engineers/PinnedBlueprint.java`)
- kayahr/ed-journal: https://github.com/kayahr/ed-journal (`src/main/events/station/ShipyardRedeem.ts`, `ShipRedeemed.ts`; `src/main/events/startup/Loadout.ts`)
- Spansh: https://spansh.co.uk/api/engineer/blueprints ; API documentation: https://docs.spansh.co.uk/api.openapi.json

**Wikis**
- Community wiki: https://elite-dangerous.fandom.com/wiki/Material_Trader , https://elite-dangerous.fandom.com/wiki/Materials , https://elite-dangerous.fandom.com/wiki/Engineers (read through `api.php?action=parse`; licence from `api.php?action=query&meta=siteinfo&siprop=rightsinfo`)
- Elite wiki: https://wiki.alioth.net/index.php/Elite:_Dangerous/Material_Trader , https://wiki.alioth.net/index.php/Elite:_Dangerous/Engineers

**Search results only (pages not read)**
- Frontier developer post on 3.0 storage tiers, in the "Elite Dangerous: Beyond – the features of 3.0" thread: https://forums.frontier.co.uk/goto/post?id=6449030 (also cited earlier as https://forums.frontier.co.uk/goto/post?id=6451437)
- Rolls before August 2024: https://forums.frontier.co.uk/threads/how-many-rolls-at-each-grade.423988 , https://forums.frontier.co.uk/goto/post?id=6496617
- 18.08 release date: https://forums.frontier.co.uk/threads/elite-dangerous-type-8-update-18-08-wednesday-7th-august.627151
- Operations update report: https://simulationdaily.com/news/elite-dangerous-operations-update/
