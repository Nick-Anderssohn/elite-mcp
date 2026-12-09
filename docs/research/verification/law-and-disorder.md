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
