# Elite Dangerous "Law & Disorder" (9 Dec 2026): changes to journal files, data feeds and community data projects

Research window: 2026-12-09, 07:30 to 07:55 UTC. The game servers were in maintenance for the release during the whole window. Every source below was fetched in that window unless it is marked as a search snippet.

## 0. Summary

- **Name:** "Law & Disorder". Frontier's Steam announcement of 2026-12-04 says the Copperhead comes "alongside Law & Disorder on 9 December".
- **Version:** Frontier has not published a version number in any source I could reach. One tool author called it "4.5" in a commit on 2026-12-07. That is unconfirmed.
- **Patch notes and journal documentation:** neither had been published when I checked. Frontier's newest Journal Manual is still v38 ("up to update26 (May 2026)"). A v39 was not at either URL pattern I tried. The community mirror at readthedocs is at v37.
- **Data symbols that will appear:** these are inferred from tool data that EDDI, EDSY, EDDiscovery and Spansh prepared before release. Frontier has documented none of them.
  - **Copperhead ship code:** `MediumSmuggler01`.
  - **New module codes:** `Hpt_ScanJammer`, `Hpt_ManifestScanNeutraliser`, `Hpt_FSDDestabiliserMineLauncher_Fixed_{Small,Medium,Large}`, `Int_SilentRunning_MkII_Size2_Class3`, and `MediumSmuggler01_Armour_*`.
  - **New system security symbols:** `$GALAXY_MAP_SECURITY_{low,medium,high}_criminal;`.
  - **Anarchy government renamed:** the in-game name of the "Anarchy" government becomes "Criminal". EDDI says only the display name changes.
  - **New station service:** `UnderworldContact`, which EDDI and EDDiscovery name "Record Cleaner".
  - **New journal events:** EDDiscovery added two journal event types, shown as "Crime Confirm" and "Crime Bounty Payoff". Their exact event names and fields were not visible.
- **Not mentioned anywhere I could read:**
  - changes to `Status.json` or `LegalState`;
  - changes to `Bounty`, `RedeemVoucher` and the other voucher events;
  - changes to materials, engineers, blueprints, ranks or missions;
  - changes to the other side files.

## 1. Sources I could not read

I did not try to get around any of these blocks.

- **Returned HTTP 403 to the fetch tool:**
  - forums.frontier.co.uk (news forum index, "Player Tools & API Discussions" RSS);
  - www.elitedangerous.com (news, dev logs, update-notes);
  - fron.dev short links;
  - massivelyop.com;
  - steamdb.info.
- **codeberg.org served a page aimed at AI scrapers instead of the commit**, at https://codeberg.org/EDDiscovery/EliteDangerousCore/commit/555a8dc. EliteDangerousCore is EDDiscovery's journal-parsing library, so EDDiscovery's actual event code was not readable.
- **A plain request to https://fron.dev/ee81** (the November Dev Log link) returned a 307 redirect to https://www.elitedangerous.com/news/elite-dangerous-november-dev-log-2026-copperhead-first-visuals-law-disorder. That target returned 403.
- **Consequence:** Frontier's own text about the update came only from its Steam posts, which are short. The gameplay details below come from secondary write-ups of the dev logs.

## 2. The update: name, date, version

| Fact | Evidence | Source (fetched) |
|---|---|---|
| Official name "Law & Disorder"; release 9 December | Steam community announcement "Copperhead \| Arriving 9th December", by PhilW_Frontier, 2026-12-04 15:00 UTC: "coming to Elite Dangerous alongside Law & Disorder on 9 December". The November Dev Log post (2026-11-26) calls it "the next major update". | https://api.steampowered.com/ISteamNews/GetNewsForApp/v2/?appid=359320&count=3&maxlength=0 |
| No patch notes on Steam yet | At about 07:50 UTC, the newest Frontier announcement on Steam was the 2026-12-04 Copperhead post. Nothing was dated 2026-12-08 or 2026-12-09. | https://api.steampowered.com/ISteamNews/GetNewsForApp/v2/?appid=359320&count=4&maxlength=400&feeds=steam_community_announcements |
| Servers in maintenance | EDSM's Elite server status: `{"lastUpdate":"2026-12-09 07:18:10","type":"warning","message":"Maintenance","status":0}` | https://www.edsm.net/api-status-v1/elite-server |
| Version "4.5" (unconfirmed) | EDDiscovery commit 17a0e43, 2026-12-07 15:24 UTC, by robbyxp1, titled "4.5 fixes for new events and ship targetted." This is the only "4.5" I found. It is a tool author's label, not a Frontier statement. | https://github.com/EDDiscovery/EDDiscovery/commits/master.atom ; https://github.com/EDDiscovery/EDDiscovery/commit/17a0e43808251c65ca7789ddfb06a268c5eaf8e2 |
| Earlier version numbers (context only, **search snippets, pages not fetchable**) | The sidebar of elitedangerous.com update-notes listed 4.4.0.0 "Operations" (30 Jun 2026) to 4.4.0.3 (9 Jul 2026). A community Rhino field guide on the forum refers to game version 4.4.1.1 in September 2026. | snippets for https://www.elitedangerous.com/update-notes/4-0-18-0 and https://forums.frontier.co.uk/attachments/rhino_field_guide_v0-7_forum_under_1mb-pdf.471142/ |
| Beta | No public beta of Law & Disorder was found in any search. | (searches only) |

## 3. Pre-release gameplay changes that may touch data

All of these are secondary write-ups of Frontier's dev logs, labelled as pre-release plans. None of them mentions the journal, `Status.json` or the API.

- **Crime detection** (StarZen, 2026-10-21, summarising the October Dev Log):
  - A crime first gives an "unconfirmed bounty" (UCB).
  - It becomes permanent if an authority vessel or Omnipol scans the offender.
  - It clears if the offender leaves first.
  - There are five escalating tiers.
  - https://www.starzen.space/t/elite-dangerous-details-december-law-disorder-crime-overhaul/40111
- **Other crime and policing changes** (same StarZen article):
  - Commander notoriety is replaced by ship notoriety.
  - The **Kill Warrant Scanner is removed**.
  - Anonymous access is removed, and stations that detect a criminal refuse landing.
  - Inhabited Anarchy systems become "Criminal Systems".
  - Some fines can be paid immediately.
  - Attacks between Powerplay powers count as warfare, not as ordinary criminal bounties.
  - A Pilots' Federation enforcement tier covers player-versus-player offences.
- **Record clearing and new modules** (The Exiles, 2026-11-30):
  - Record Cleaner contacts in Criminal systems.
  - Administrative Contacts and Syndicate Administrators.
  - New modules "Scanner Scrambler" and "Frame Shift Drive Destabiliser".
  - Copperhead with two exclusive cargo-protection modules.
  - https://www.theexiles.gg/blog-ed-law-and-disorder-9-december.html
- **New cockpit icons** (StarZen guide, 2026-12-08): icons for wanted status, notoriety, illicit cargo and wanted passengers. These are interface changes. The guide does not say anything about `LegalState`. https://www.starzen.space/t/how-law-disorder-works-crime-piracy-pvp-guide-elite-dangerous/41375

## 4. Part A: the player journal and its side files

### 4.1 Frontier's journal documentation

- **Journal Manual v38** (fetched and read with pdftotext): https://hosting.zaonce.net/community/journal/v38/Journal_Manual_v38.pdf
  - Its newest changelog entry is "Version 38 Changes for Odyssey up to update26 (May 2026)".
  - Its one change is that `Statistics` now writes passenger-type statistics in the "Passengers" section.
  - It contains nothing for Law & Disorder.
- **No v39 found.** Both of these returned 404:
  - https://hosting.zaonce.net/community/journal/v39/Journal_Manual_v39.pdf
  - https://hosting.zaonce.net/community/journal/v39/Journal_Manual-v39.pdf
  - The folder https://hosting.zaonce.net/community/journal/ also returned 404, so I could not list the folder.
- **No forum thread found.** No Frontier "Journal docs for v…" thread for this update turned up in forum-restricted searches. The forum itself refused automated access.
- **Community mirror:** https://elite-journal.readthedocs.io/en/latest/ is at "Version 37", Odyssey up to update14 (May 2023). It has no 2025 or 2026 entries.
- **The `LegalState` list differs between the two documents:**
  - Frontier's v38 manual lists seven values: "Clean", "IllegalCargo", "Speeding", "Wanted", "Hostile", "PassengerWanted", "Warrant". It has no "Allied" and no "Thargoid".
  - The readthedocs page lists those seven plus "Allied" and "Thargoid", which matches the tool's nine-word list: https://elite-journal.readthedocs.io/en/latest/Status%20File.html
  - Neither document shows a Law & Disorder change.

### 4.2 Evidence of journal changes from tool code (pre-release, not from Frontier)

| What | Evidence | Source |
|---|---|---|
| **Two new journal event types** | EDDiscovery commit 17a0e43 (2026-12-07, "4.5 fixes for new events…") adds "Crime Bounty Payoff" and "Crime Confirm" under `SECTION JournalTypeEnum` of its journal-event translation file. That section lists display names of journal event types: "Commit Crime" and "Bounty" sit in the same list. The raw event names are probably `CrimeConfirm` and `CrimeBountyPayoff`. **That is an inference: their names and fields are in EliteDangerousCore on codeberg, which I could not read.** | https://github.com/EDDiscovery/EDDiscovery/commit/17a0e43808251c65ca7789ddfb06a268c5eaf8e2 ; https://raw.githubusercontent.com/EDDiscovery/EDDiscovery/master/Translations/translation-example-je.tlp |
| New station service "Record Cleaner" | The same commit adds "Record Cleaner" to `SECTION StationServices`. "Interstellar Factors Contact" is still in that section. | https://raw.githubusercontent.com/EDDiscovery/EDDiscovery/master/Translations/translation-example-ed.tlp |
| Station service symbol `UnderworldContact` | EDDI commit 8091117 (develop, 2026-12-09) renames the "Facilitator" (Interstellar Factors) service and navigation query to `UnderworldContact` and `recordcleaner`. On EDDI develop, `StationService.cs` defines `UnderworldContact = new("UnderworldContact")` and has no Facilitator. The English resource maps `UnderworldContact` to "Record Cleaner". Whether the game's `Docked` `StationServices` value is written exactly like this, and whether the old Interstellar Factors service really goes away, is not documented. EDDiscovery keeps both. | https://github.com/EDCD/EDDI/commit/8091117 ; https://raw.githubusercontent.com/EDCD/EDDI/develop/DataDefinitions/StationService.cs ; https://raw.githubusercontent.com/EDCD/EDDI/develop/DataDefinitions/Properties/StationService.resx |
| New system security symbols | EDDI commit f7dcd9c (develop, 2026-12-09) adds "Low Criminal", "Medium Criminal" and "High Criminal" security levels. The English resource keys are `GALAXY_MAP_SECURITY_low_criminal`, `GALAXY_MAP_SECURITY_medium_criminal` and `GALAXY_MAP_SECURITY_high_criminal`. The same commit replaces EDDI's old "anarchy"/"None" security with "UnPoliced" (`$GALAXY_MAP_INFO_state_lawless;`). These are the values of `SystemSecurity` in `FSDJump`, `Location` and `CarrierJump`, which the commit touches. **Spansh independently already lists the raw value `$GALAXY_MAP_SECURITY_high_criminal;` (see 5.6).** | https://github.com/EDCD/EDDI/commit/f7dcd9c ; https://raw.githubusercontent.com/EDCD/EDDI/develop/DataDefinitions/Properties/SecurityLevels.resx ; https://raw.githubusercontent.com/EDCD/EDDI/develop/DataDefinitions/SecurityLevel.cs |
| Government "Anarchy" shown as "Criminal" | EDDI commit 225ced9 (develop, 2026-12-09): "Rename "Anarchy" government to "Criminal"", body "(localized name change only)". The resource key stays `Anarchy` and only the English value changes. In journal terms, this suggests the symbol stays the same and the `_Localised` text changes. That reading is EDDI's, not Frontier's. | https://github.com/EDCD/EDDI/commit/225ced9 |
| EDDI's legal status list | EDDI develop's `LegalStatus.cs` lists Allied, Clean, None, Unknown, Lawless, Wanted, Enemy, WantedEnemy, Warrant, Hunter, IllegalCargo, Speeding, Hostile, PassengerWanted and Thargoid. Nothing in the Law & Disorder commits touches it. | https://raw.githubusercontent.com/EDCD/EDDI/develop/DataDefinitions/LegalStatus.cs ; https://github.com/EDCD/EDDI/commits/develop/DataDefinitions |
| Changes EDDI made to itself | EDDI develop's ChangeLog lists support for Copperhead, Anaconda Mk II and Rhino, plus the Criminal government and security levels. It also revises EDDI's own `Mission` object (drops a `Claim` status, adds `claimable`). That is EDDI's model, not a journal change. | https://raw.githubusercontent.com/EDCD/EDDI/develop/ChangeLog.md |

I found no evidence about any of these, in any source I could read:

- **Events:** `LoadGame`, `Loadout`, `Materials`, `Cargo`, `Missions` and the mission events, `Rank`/`Progress`/`Promotion`, `Bounty`, `FactionKillBond`, `CapShipBond`, `RedeemVoucher`, `CommitCrime`, `PayFines`, `PayBounties`, `Died`, `Resurrect`, `EngineerProgress`, `EngineerCraft`, the module events, `StoredShips`, `StoredModules`, the shipyard events, and the Powerplay events.
- **Side files:** `Status.json` (flags or `LegalState`), `ModulesInfo.json`, `NavRoute.json`, `Cargo.json`, `Market.json`, `Outfitting.json` and `Shipyard.json`.

The gameplay changes in section 3 (unconfirmed bounties, ship notoriety, Pilots' Federation bounties, criminal factions issuing bounties, instant fines) make changes to the crime, bounty and voucher events plausible, but nothing published says so yet.

### 4.3 New game symbols a tool's tables would lack

These come from pre-release data: EDDI commit ddadd25 (2026-12-06), "Add support for the new Copperhead ship and modules", and EDSY's `eddb.js` (`version : 425009901`, `edsy_lastmodified_db : 20261206`). Spelling of the symbols differs between the two in places.

| Thing | Code (EDSY / EDDI) | English name | EDSY details | Sources |
|---|---|---|---|---|
| Copperhead (ship, Faulcon DeLacy, medium pad per EDDI) | `MediumSmuggler01` (both) | Copperhead | EDSY id 19, `fdid:null`. Slot arrays: hardpoint [3,3,2,2,2,2], utility [0,0,0,0], core [1,6,6,5,4,7,6,5], internal [6,6,5,5,5,5,4,4,2,1]. | https://edsy.org/eddb.js ; https://raw.githubusercontent.com/EDCD/EDDI/develop/DataDefinitions/ShipDefinitions.cs ; https://github.com/EDCD/EDDI/commits/develop/DataDefinitions/ShipDefinitions.cs |
| Copperhead armour | `MediumSmuggler01_Armour_Grade1`, `_Grade2`, `_Grade3`, `_Mirrored`, `_Reactive` (EDDI) | Lightweight, Reinforced, Military Grade, Mirrored, Reactive | not checked in EDSY | https://github.com/EDCD/EDDI/commit/ddadd25 |
| Scanner Scrambler (utility) | `Hpt_ScanJammer` (both) | Scanner Scrambler (EDDI and EDSY); "Scan Scrambler" in EDDiscovery's translations | class 0, rating F, 0.20 MW, fdid 129051856 | https://edsy.org/eddb.js (offset 300000) ; https://github.com/EDCD/EDDI/commit/ddadd25 ; https://github.com/EDDiscovery/EDDiscovery/commit/f44dd9868c2daa21620555d71742ea3c8dbe1ed7 |
| Manifest Scan Neutraliser (utility) | `Hpt_ManifestScanNeutraliser` (both) | Manifest Scan Neutraliser | class 0, rating E, 0.40 MW, fdid 129051855. Its `reserved:{19:1}` appears to tie it to ship 19, the Copperhead. | same |
| FSD Destabiliser Mine Launcher (hardpoint, fixed) | EDSY: `Hpt_FSDDestabiliserMineLauncher_Fixed_Small`, `_Medium`, `_Large`; EDDI: `Hpt_FsdDestabiliserMineLauncher_Fixed_…` | "FSD Destabiliser Mine Launcher" (EDSY, EDDiscovery), "FSD Destabilizer Mine Launcher" (EDDI) | classes 1, 2 and 3, rating I, 0.40 MW; fdids 129051858 (small), 129051857 (medium), 129051859 (large) | https://edsy.org/eddb.js (offset 200000) ; https://github.com/EDCD/EDDI/commit/ddadd25 |
| Emissions Sink Stabiliser (internal) | `Int_SilentRunning_MkII_Size2_Class3` (both) | Emissions Sink Stabiliser. EDDiscovery adds a module type "Emissions Control". | class 2, rating F, 0.90 MW, fdid 129055283 | https://edsy.org/eddb.js (offset 400000) ; https://github.com/EDCD/EDDI/commit/ddadd25 ; https://github.com/EDDiscovery/EDDiscovery/commit/17a0e43808251c65ca7789ddfb06a268c5eaf8e2 |
| Kill Warrant Scanner (said to be removed) | `Hpt_CrimeScanner_Size0_Class1` to `Class5` | Kill Warrant Scanner | Still present in EDSY with no hidden flag, in FDevIDs `outfitting.csv` (ids 128662530–128662534), and in Spansh's module list. Nothing says what the journal will do with one already fitted or stored. | https://edsy.org/eddb.js ; https://raw.githubusercontent.com/EDCD/FDevIDs/master/outfitting.csv ; https://spansh.co.uk/api/stations/field_values/modules |

Notes on the table:

- **Unverified ids:** the fdids are EDSY's. FDevIDs has no rows for them (its highest id is 129051593, the Mk II Cargo Rack), so they are unverified. EDDI's constructor also carries numeric values that the page did not label (they look like prices), so I do not report them.
- **Not found anywhere:**
  - new materials;
  - new commodities other than the corrosion-resistant cargo racks in FDevIDs PR #116 (5.2), which are not tied to this update in its text;
  - new engineers, blueprints or experimental effects;
  - new rank names;
  - new star classes;
  - new power plant codes.
- **No engineering on the new utilities:** EDSY's entries for Scanner Scrambler and Manifest Scan Neutraliser carry no blueprint or experimental-effect keys, only TODO comments.

## 5. Part B: community data projects

| Project | State at 07:30–07:55 UTC, 2026-12-09 | Sources |
|---|---|---|
| **EDCD/FDevIDs** | **Not moved for Law & Disorder.**<br>• Last commit 2026-10-30 (merges); last content commit 2026-10-20 (Anaconda Mk II).<br>• No row for `MediumSmuggler01` in `shipyard.csv`; its last row is `129046025,AnacondaMkII,…`.<br>• No row in `outfitting.csv` for any of the new modules.<br>• Three open PRs: #117 (Mk II passenger cabin class fix, 2026-11-28), #116 ("Add 5E and 6E Corrosion Resistant Cargo Rack", 2026-11-28, unmerged, does not mention the update), #115 (Nomad ARX). | https://github.com/EDCD/FDevIDs/commits/master.atom ; https://github.com/EDCD/FDevIDs/pulls ; https://github.com/EDCD/FDevIDs/pull/116 ; https://github.com/EDCD/FDevIDs/pull/117 ; https://raw.githubusercontent.com/EDCD/FDevIDs/master/shipyard.csv ; https://raw.githubusercontent.com/EDCD/FDevIDs/master/outfitting.csv |
| **EDCD/EDDN** | **Not moved.**<br>• Latest master commit 2026-12-05 (a dependency bump).<br>• The last schema work was July 2026 (Outfitting v3 for Operations).<br>• One open issue (#233, 2025); three open PRs, all dependency bumps (2026-12-05). | https://github.com/EDCD/EDDN/commits/master.atom ; https://github.com/EDCD/EDDN/issues ; https://github.com/EDCD/EDDN/pulls ; https://github.com/EDCD/EDDN/commits/live |
| **EDCD/EDMarketConnector** | **Not moved.**<br>• Latest release listed is 6.1.2 (with 6.1.3-beta3 from 30 May).<br>• develop's last commit is 2026-10-25.<br>• No issue or PR mentions the update or the Copperhead. The newest issue, #2742 (2026-12-07), is about 401 errors. | https://github.com/EDCD/EDMarketConnector/releases ; https://github.com/EDCD/EDMarketConnector/issues?q=is%3Aissue+sort%3Acreated-desc ; https://github.com/EDCD/EDMarketConnector/commits/develop.atom ; https://github.com/EDCD/EDMarketConnector/pulls |
| **EDCD/coriolis-data, coriolis** | **Not moved.**<br>• coriolis-data develop last commit 2026-10-25 (Anaconda Mk II fixes); master 2026-04-24; no open PRs.<br>• coriolis develop last commit 2026-10-25.<br>• No issue mentions the Copperhead or the new modules. | https://github.com/EDCD/coriolis-data/commits/develop.atom ; https://github.com/EDCD/coriolis-data/commits/master.atom ; https://github.com/EDCD/coriolis-data/pulls ; https://github.com/EDCD/coriolis/commits/develop.atom ; https://github.com/EDCD/coriolis/issues?q=sort%3Acreated-desc |
| **EDSY** | **Moved (pre-release).** `eddb.js` has `edsy_lastmodified_db : 20261206` and holds the Copperhead and the four new module families (section 4.3). The site shows no changelog. | https://edsy.org/ ; https://edsy.org/eddb.js |
| **EDDI (EDCD/EDDI)** | **Moved (develop branch, no release yet).**<br>• 2026-12-06: Copperhead and its modules.<br>• 2026-12-09: Criminal government name, criminal security levels, and Record Cleaner (`UnderworldContact`).<br>• Latest release on the page is 5.0.5 (03 Aug, no year shown).<br>• No open issue about the update. | https://github.com/EDCD/EDDI/commits/develop ; https://github.com/EDCD/EDDI/releases ; https://github.com/EDCD/EDDI/issues |
| **EDDiscovery / EliteDangerousCore** | **Moved (master, no release yet).**<br>• 2026-12-05: "Add copperhead…".<br>• 2026-12-07: "4.5 fixes for new events and ship targetted", which adds the event types "Crime Confirm" and "Crime Bounty Payoff", the station service "Record Cleaner", and the FSD Destabiliser Mine Launcher.<br>• Latest release is 20.0.7 (01 Dec).<br>• EliteDangerousCore now lives on codeberg (per `.gitmodules`), which I could not read. | https://github.com/EDDiscovery/EDDiscovery/commits/master.atom ; https://github.com/EDDiscovery/EDDiscovery/releases ; https://raw.githubusercontent.com/EDDiscovery/EDDiscovery/master/.gitmodules |
| **EDEngineer** | **Dormant.** Last commit 2024-03-22. | https://github.com/msarilar/EDEngineer/commits/master.atom |
| **Spansh** | **No announcement found.**<br>• Its public issue tracker's newest issue is from 2026-10-24.<br>• Its value lists already hold new raw values: see 5.6. | https://github.com/spansh/elite-dangerous-issues/issues?q=sort%3Acreated-desc |
| **EDSM** | No announcement found. Its server-status endpoint shows the maintenance (section 2). | https://www.edsm.net/api-status-v1/elite-server |
| **EDAstro** | Home page has no news or dates. | https://edastro.com/ |
| **Frontier forum, Player Tools & API Discussions** | Not readable (403). Forum-restricted searches found no tool-author thread about the update. | (searches only) |

### 5.6 Spansh value lists (5 public API requests, about 07:45 UTC)

- **Station services** (https://spansh.co.uk/api/stations/field_values/services): 43 values.
  - Includes "Interstellar Factors Contact".
  - Includes **`UnderworldContact`** as a raw, untranslated value. Spansh has not given it an English name yet.
  - Has no "Record Cleaner".
- **System security** (https://spansh.co.uk/api/systems/field_values/security): exactly five values:
  - **`$GALAXY_MAP_SECURITY_high_criminal;`** (a raw game symbol);
  - "Anarchy", "High", "Low", "Medium".
  - No low or medium criminal yet.
- **System government** (https://spansh.co.uk/api/systems/field_values/government): Anarchy, Communism, Confederacy, Cooperative, Corporate, Democracy, Dictatorship, Feudal, None, Patronage, Prison, Prison Colony, Theocracy. **There is no "Criminal" government.**
- **Shipyard ships** (https://spansh.co.uk/api/stations/field_values/ships): includes "Anaconda Mk II", **not the Copperhead**.
- **Outfitting modules** (https://spansh.co.uk/api/stations/field_values/modules): 153 names.
  - Still includes "Kill Warrant Scanner" and "Corrosion Resistant Cargo Rack".
  - None of the new modules.
  - No raw symbols.

Spansh announced no new API fields, downtime or API changes in anything I found. How Spansh came to hold `UnderworldContact` and the high-criminal security symbol before release is not explained in any source.

## 6. Dependency table

Each row is marked one of four ways:

- "changed": evidence that the dependency changes;
- "not mentioned": nothing found mentions it;
- "unknown": not yet published;
- "pending": data is still to come.

| Dependency of the tool | Status | Evidence / source |
|---|---|---|
| Journal: sessions (`LoadGame`) | not mentioned in anything found | — |
| Journal: location (`Location`, `FSDJump`, `Docked`) | **changed, in values** (pre-release tool evidence, not Frontier docs) | New `SystemSecurity` symbols `$GALAXY_MAP_SECURITY_{low,medium,high}_criminal;` (EDDI f7dcd9c; Spansh security list). The "Anarchy" government is shown as "Criminal", name only (EDDI 225ced9). New `StationServices` value `UnderworldContact` / Record Cleaner (EDDI 8091117, EDDiscovery 17a0e43, Spansh services list). No new fields reported. |
| Journal: ship identity and `Loadout` with engineering | **changed, in values** | New ship `MediumSmuggler01` and new module codes (section 4.3). No format change reported. |
| Journal: module lines (`ModuleBuy`, `ModuleSell`, `ModuleStore`, `ModuleRetrieve`, …) | **changed, in values**; format not mentioned | New module codes. Kill Warrant Scanner removal (secondary, pre-release) has no stated journal effect. |
| Journal: material lines (`Materials`, `MaterialCollected`, …) | not mentioned in anything found | FDevIDs has no material changes. |
| Journal: cargo (`Cargo`, `Cargo.json`) | not mentioned in anything found | Gameplay adds cargo demands and new smuggling rules (secondary), with no format information. |
| Journal: engineer progress (`EngineerProgress`, `EngineerCraft`) | not mentioned in anything found | — |
| Journal: missions (`Missions`, mission events) | not mentioned in anything found | EDDI's `Mission` object change is EDDI-internal. |
| Journal: pilot ranks (`Rank`, `Progress`, `Promotion`) | not mentioned in anything found | FDevIDs rank files unchanged. |
| Journal: bounty and combat bond vouchers (`Bounty`, `FactionKillBond`, `CapShipBond`, `RedeemVoucher`) | **unknown / not yet published**; changes plausible | EDDiscovery added new event types "Crime Confirm" and "Crime Bounty Payoff" (17a0e43). Their fields were not visible. Unconfirmed bounties, Pilots' Federation bounties and criminal-faction bounties are pre-release gameplay changes (StarZen, The Exiles). |
| Journal: `CommitCrime`, `PayFines`, `PayBounties` (not read by the tool, listed for completeness) | **unknown / not yet published** | Same as the row above. |
| Journal: deaths (`Died`, `Resurrect`) | not mentioned in anything found | — |
| Journal: stored ships and stored modules (`StoredShips`, `StoredModules`, shipyard events) | **changed, in values** (new ship and module codes); format not mentioned | Section 4.3. |
| Journal: four Powerplay lines (time only) | not mentioned in anything found | Gameplay: attacks between powers count as warfare (StarZen 2026-10-21). |
| `Status.json` `LegalState` (closed list of nine) | **not mentioned in anything found**; unknown | No data source changes it. New cockpit legal-status icons are an interface change (StarZen guide 2026-12-08). Note that Frontier's v38 manual lists only seven values (no Allied, no Thargoid). |
| `Status.json` flags, `ModulesInfo.json`, `NavRoute.json`, `Cargo.json` | not mentioned in anything found | — |
| Table: ship names by game code | **changed** | `MediumSmuggler01` = Copperhead (EDDI `ShipDefinitions.cs`; EDSY `eddb.js`). FDevIDs not yet updated. |
| Table: module names by game code | **changed** | `Hpt_ScanJammer`, `Hpt_ManifestScanNeutraliser`, `Hpt_FSDDestabiliserMineLauncher_Fixed_{Small,Medium,Large}`, `Int_SilentRunning_MkII_Size2_Class3`, `MediumSmuggler01_Armour_*` (EDSY, EDDI). Kill Warrant Scanner reportedly removed from the game. |
| Table: stock power plant capacities | not mentioned in anything found | No new power plant codes found. |
| Table: star classes | not mentioned in anything found | — |
| Table: materials (category, grade, cap rule) | not mentioned in anything found | — |
| Table: 38 engineers and what each works on | not mentioned in anything found | — |
| Table: blueprints and experimental effects with recipes | not mentioned in anything found | EDSY gives the new utility modules no blueprints. |
| Table: pilot rank names | not mentioned in anything found | — |
| Spansh: stations and their services | **changed** | Raw `UnderworldContact` already in Spansh's services list. "Interstellar Factors Contact" still listed. |
| Spansh: commodity markets | not mentioned in anything found | — |
| Spansh: shipyards and outfitting by ship and module name | **pending** | Copperhead and the new modules are not yet in Spansh's lists. "Kill Warrant Scanner" is still listed. |
| Spansh: bodies and stars | not mentioned in anything found | — |
| Spansh: systems by faction state, allegiance, security, Powerplay | **changed (security)** | Raw `$GALAXY_MAP_SECURITY_high_criminal;` in the security list. Government list has no "Criminal" (EDDI says the rename is display-only). Allegiance, faction state and Powerplay not mentioned. |

## 7. Confidence

- **High:** the name "Law & Disorder" and the 9 December date (Frontier's Steam post); the servers in maintenance; no patch notes or journal manual published by about 07:55 UTC.
- **Medium:**
  - the Copperhead's code `MediumSmuggler01` and the new module codes (two independent projects agree, though case differs);
  - the criminal security symbols (EDDI and Spansh agree);
  - `UnderworldContact` / Record Cleaner (EDDI, EDDiscovery and Spansh agree).
  - None of these is from Frontier, and display names may differ in the release build.
- **Low:**
  - the version number "4.5" (one commit title);
  - the exact names and fields of the new crime events (only translated display names were visible);
  - whether Interstellar Factors is replaced or kept;
  - anything about `LegalState`, vouchers and the other events listed as "not mentioned".

These should be checked again once Frontier posts the update notes and any journal documentation, and once FDevIDs, EDDN and Spansh react after release.
