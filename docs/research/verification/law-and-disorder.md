# Spot-check of the Law & Disorder research

**Date:** 2026-12-09, about 07:55 to 08:05 UTC, while the game's servers were down for the release.
**What this is:** a light check by Claude of the claims in `docs/research/law-and-disorder-announced.md` and `docs/research/law-and-disorder-data-formats.md` that `docs/research/law-and-disorder-impact.md` rests on. It is not a second pass over either report. Each claim below was read at its source; the rest stand as the reports label them.

## Checked and confirmed

| Claim | How it was checked | Result |
|---|---|---|
| Frontier's October dev log says the Kill Warrant Scanner will be removed, notoriety is removed from the commander and assigned to ships, inhabited Anarchy systems are renamed criminal, a crime first gives an unconfirmed bounty, there are five tiers, anonymous access is removed, fines no longer become bounties, and there will be "no hidden systems like Interstellar Factors" for paying off fines and bounties | Opened the page on elitedangerous.com in a browser and searched its text for each phrase | Confirmed, each in Frontier's words. The page says nothing more about Interstellar Factors than that sentence. |
| Spansh's station services list holds "Interstellar Factors Contact" and the raw value `UnderworldContact` | One GET of Spansh's `stations/field_values/services` | Confirmed. |
| Spansh's system security list holds the raw value `$GALAXY_MAP_SECURITY_high_criminal;` beside Anarchy, High, Low and Medium | One GET of `systems/field_values/security` | Confirmed: five values. Its counts: the raw value 1 system, Anarchy 58,497,730, Low 115,540, Medium 23,254, High 13,325. |
| Spansh does not list the Copperhead yet | One GET of `stations/field_values/ships` | Confirmed: "Anaconda Mk II" is there, no Copperhead. |
| EDDI's `develop` branch has a station service `UnderworldContact` and no Interstellar Factors service | Read `DataDefinitions/StationService.cs` | Confirmed: `UnderworldContact` is defined; no line names Facilitator or Interstellar Factors. |
| EDSY's data holds the Copperhead's code and the new module codes, and is dated 2026-12-06 | Read `eddb.js` | Confirmed: `MediumSmuggler01`, `Hpt_ScanJammer`, `Hpt_ManifestScanNeutraliser`, `Hpt_FSDDestabiliserMineLauncher_Fixed_Small`, `_Medium` and `_Large`, `Int_SilentRunning_MkII_Size2_Class3`; `edsy_lastmodified_db : 20261206`. |
| The community journal schemas mark `Hot` as removed in six events | Read the patch of commit `63af85e` of `jixxed/ed-journal-schemas` | Confirmed: "Removed in the Law and Disorder update" on `Hot` in `Loadout`, `MassModuleStore`, `ModuleRetrieve`, `ModuleStore`, `StoredModules` and `StoredShips`, and `Hot` taken out of their required fields. The same commit adds `CrimeBountyPayoff`. |
| Frontier's Journal Manual v38 lists seven `LegalState` values, without Allied and Thargoid | Fetched the PDF and read its text | Confirmed: Clean, IllegalCargo, Speeding, Wanted, Hostile, PassengerWanted, Warrant. |
| The community mirror of the documentation lists nine | Read the status file page of elite-journal.readthedocs.io | Confirmed: the seven, then Allied and Thargoid. |

## Checked in this repository

| Claim of the impact report | How it was checked | Result |
|---|---|---|
| The cross-check of the tables still passes | `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`, at `d7cde75` | Passed: all eight tables, no difference outside the accepted ones. The module table was compared with FDevIDs, 1,243 rows. |
| An unknown station service of a row is left out, and an unknown security decodes as none | Read `internal/spansh/decode.go` and `vocab.go` | Confirmed. |
| `stored_modules` shows `hot` as a plain true or false, `stored_ships` only when the list gave it | Read `internal/statetools/storedmodules.go` and `storedships.go` | Confirmed. |
| The journal reader reads no system security, government, station services or notoriety | Searched the struct tags of `internal/journal`, test files aside, for `SystemSecurity`, `SystemGovernment`, `StationServices`, `Notoriety` and `Wanted` | Confirmed: none of them is read. `LegalState` is read from `Status.json` alone. |
| A new ship code needs no table row | Read `gamedata.VesselKindOf` | Confirmed: a rule, and its comment says so. |

## Not checked

- Frontier's September and November dev logs, the Copperhead post and the forum posts, which the first report read in a browser. Only the October dev log was read again.
- The downtime's end, about 14:30 UTC, from a staff forum post.
- EDDI's commits on the security levels and the government's name, and EDDiscovery's commit that adds the two crime events.
- The two later commits of the community schemas (`CommitCrime`, `CrimeConfirm`, `Statistics`).
- FDevIDs, EDDN, EDMarketConnector and coriolis having made no change. The passing cross-check agrees with that for FDevIDs and coriolis-data as far as the tables go.
- Every module detail EDSY gives (class, rating, power draw, ids).

## What this means

The reports' picture holds where it was checked: Frontier's announced rules are quoted correctly, and the data values the community tools prepared are where the reports say they are. That does not make them the shipped game. Every finding stays provisional until Frontier's update notes and a journal of the shipped build exist, as the impact report says.

One finding of the check is the project's own: the server's texts say the game's documentation lists nine legal state words, and Frontier's manual lists seven. The nine are the community mirror's.

## Second check, after the update notes shipped (2026-12-09, 16:55 to 17:05 UTC)

Everything below was read or run by Claude directly, not taken from a report.

| Claim of the impact report | How it was checked | Result |
|---|---|---|
| Frontier published the update notes of 4.5.0.0 | Read `https://www.elitedangerous.com/news/updates/4-5-0-0` in a browser, whole, at 16:55 UTC | Confirmed. Every line of the impact report marked SHIPPED was read there: the six crime tiers, unconfirmed bounties, notoriety on the ship and no hot modules, the Kill Warrant Scanner removed and paid for, Interstellar Factors removed, where bounties are handed in and crimes cleared, the Record Cleaner's systems, the government's new name, the seven security levels, the black market rules, the Copperhead, and the six new modules. |
| The notes say nothing of the journal | Read the same page | Confirmed: no journal key, word or event is named. |
| No journal manual v39 | Asked Frontier's host for `Journal_Manual_v39.pdf` and `Journal_Manual-v39.pdf` under `community/journal/v39/`, and for v38's as a control | 404 for both v39 names; v38's answered 200. Two guessed names, so a manual under another name would not have been found. |
| FDevIDs, coriolis-data, EDDN and EDMarketConnector have no commit for the update | Read the two newest commits of each through GitHub's API | Newest commits: FDevIDs 2026-10-30, coriolis-data 2026-04-24, EDMarketConnector 2026-10-24, EDDN 2026-12-05, a dependency bump. |
| EDSY gives the same codes as before, and none for the two Merc Gear modules | Fetched `eddb.js` and searched it | Confirmed: the six module codes and the Copperhead's five armour codes of the impact report; no name with "Rapid Plasma" or "Super Low". |
| Spansh's lists | Fetched the lists of station services, system security, system government, ships and modules | Services: 43 names, "Interstellar Factors Contact" and `UnderworldContact` among them. Security: Anarchy, High, Low, Medium and the three raw criminal values. Government: 13 names, "Anarchy" among them, no "Criminal". Ships: 49, no Copperhead. Modules: 153, none of the new ones, "Kill Warrant Scanner" still there. |
| The counts of systems by security | Spansh's system search with no rows asked for, one filter at a time, at 17:00 UTC | Low criminal 59, medium criminal 31, high criminal 25. With the government "Anarchy" and a population of at least 1: 115 with a criminal value, 8,230 with "Anarchy"; of those updated after 14:30 UTC, 114 with a criminal value and none with "Anarchy". |
| Interstellar Factors is leaving Spansh's stations | Spansh's station search with no rows asked for, filtered by update time and by eight kinds of port (asteroid base, the four starports, outpost, planetary outpost, planetary port), with the services filter in the adapter's own shape; a made-up service name gave 0 | Updated from 14:30 UTC on 2026-12-08 to 07:00 UTC on 2026-12-09: 5,375 ports, 2,284 with the service. Updated after 14:30 UTC on 2026-12-09: 1,181 ports, 14 with it, 45 with `UnderworldContact`. |
| `UnderworldContact` is on 57 stations, none with Interstellar Factors | The same search, all 57 rows read | Confirmed: 46 with the government "Anarchy", 11 with another; 6 last updated before 14:00 UTC that day. |
| The cross-check of the tables still passes | `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`, at `ce88f3a` | Passed: all eight tables, no difference outside the accepted ones. |
| Scenario S3 has no check that would fail on stale rows | Read `internal/scenarios/scenarios.go` | Confirmed: it wants rows, each with the service and none a fleet carrier, and sets no age limit. |

### Not checked in the second check

- Whether each of the 57 stations has a Record Cleaner in the game, and what the game's own name for `UnderworldContact` is. The name is EDDI's and EDDiscovery's.
- Whether the 14 ports still listed with Interstellar Factors were docked at after the update: a station's update time also moves with a message that carries no services.
- Anything about the journal of the new build. No journal of it was read: the owner had not said they had played it.
- The live scenarios after the servers came back. They last passed at about 09:25 UTC, before.
- EDDI, EDDiscovery and the community schemas since the first research, beyond the dates of their newest commits.

## Third check, the journal of the new build (2026-12-10)

The owner logged in to the game's build 4.5.0.0 on 2026-12-10, docked at a station, and opened Outfitting and then the Shipyard, one step at a time. After each step the journal folder was read by scripts that print only the game's own words (build strings, event names, key names, codes) and counts. The folder then held 32 files of build 4.4.2.1 and 2 of 4.5.0.0. Frontier had published no notes of a later version: its list of update notes ended at 4.5.0.0, and the page guessed for 4.5.0.1 answered 404.

| Question | How it was checked | Result |
|---|---|---|
| Does the new build write a new kind of line at login, in Outfitting or in the Shipyard? | The event names of the files of 4.5.0.0 against those of every older file | None. Every event name was written before. |
| Does it write new keys? | Every key path of each event, new build against older files | Only in `Statistics`, which the reader does not decode: eighteen new keys under `Crime` and ten under `Smuggling`. `Crime.Notoriety` and four old `Smuggling` keys are no longer written. |
| Is `Hot` still written? | The key paths of `Loadout`, `StoredModules` and `StoredShips` | No. `Loadout` has no `Hot`, the items of `StoredModules` have none, and neither list of `StoredShips` has one. The older files held it in all three. |
| Is Interstellar Factors gone from the journal? | The `StationServices` of the one station that both builds listed | Yes: the new list lacks `facilitator`, which the old one held. It also lacks `blackmarket`. No service code is new. |
| What became of a stored Kill Warrant Scanner? | The last list of stored modules of the old build against the first of the new one, by game code | The old list held 25 modules, one of them `hpt_crimescanner_size0_class1`; the new one holds 24 and not that one. Nothing else differs. No line of the new build names the scanner: the game took it without a line. |
| Is a new module on sale? | `Outfitting.json` of the station, each code through `gamedata.ModuleByCode` | Of 278 codes on sale, one is in no table: `hpt_scanjammer`. Which of the update's modules it is was not confirmed; the Scanner Scrambler is a guess from the code. |
| Do the journal checks pass? | The three commands of `CLAUDE.md` with `-journal`, at `a3de0a3` | The eleven live checks pass (34 files, 24,459 lines, none dropped; every symbol seen is in its table; the legal state word is on the list). Four replays pass. **`TestReplayStoredModules` fails**: 1 of 65 lists disagrees, `held_and_not_listed=1`, the scanner. The privacy guard reports `hits=0`. |
| Does the built program still answer the state questions? | `TestLiveState` through the built program | All 24 scenarios pass. |
| Has Spansh added the update's modules, ship or names? | Fetched its lists of modules, ships, station services, system security and government at 09:13 UTC on 2026-12-10 and compared them with the recorded ones | No. Modules: 153 names, none of the six new ones, "Kill Warrant Scanner" still there. Ships: 49, no Copperhead. Services: 43, with `UnderworldContact` and "Interstellar Factors Contact". Security: the four old names and the three raw criminal values. Government: 13, "Anarchy" and no "Criminal". |
| Does a source the project copies from have the new modules? | Read `DataDefinitions/ModuleDefinitions.cs` and `Properties/Modules.resx` of EDDI's `develop` branch, whose newest commit to the first is of 2026-12-06, "Add support for the new Copperhead ship and modules"; read FDevIDs' `outfitting.csv` | EDDI has six module rows of four kinds: `Hpt_ScanJammer`, named Scanner Scrambler; `Hpt_ManifestScanNeutraliser`; `Hpt_FsdDestabiliserMineLauncher_Fixed_Small`, `_Medium` and `_Large`; and `Int_SilentRunning_MkII_Size2_Class3`, the Emissions Sink Stabiliser; and the Copperhead's five armour rows, `MediumSmuggler01_Armour_*`, which the table's generic armour rows already find. It writes "Destabilizer" and "Stabilizer" where Frontier's notes write "Destabiliser" and "Stabiliser". Nothing in it for the Rapid Plasma Accelerator or the Super Low Emissions Powerplant. FDevIDs has no row with `scanjammer`; its newest commit is of 2026-10-30. So `hpt_scanjammer`, which the station's outfitting file held, is the Scanner Scrambler by EDDI. |

### What follows from it

- `stored_ships` describes its `hot` as "whether the ship is wanted, as the game's list gave it". The new build gives none, so the field is absent from every row once the owner has opened a shipyard. The answer is not wrong, and the description promises a value the game no longer writes.
- `stored_modules` showed the stored scanner until the owner opened Outfitting, and does not since: the new list replaced what was held.
- The stored-module replay stays red on this PC until it has a rule for a module the game removed. The loadout replay would fail the same way for a ship that had a scanner fitted, the first time the game writes that ship's loadout again; the older files name the scanner in 41 loadout lines, none of them of the ship flown at the login.

### Not checked in the third check

- A docking, a jump, a crime, a bounty and its redemption, a prison, a Record Cleaner, a black market: no such line was written in the session read.
- The security and government codes of a criminal system: the one system read kept its codes.
- Whether the scanner's price was paid back, which no line read says.
- The other new modules, and the new power plant, in the game: the station sold none that the tables lack but the one named.
- Whether an engineer works on any of the new kinds of module.
