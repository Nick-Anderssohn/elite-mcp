# What the game writes: key names and counts from the journal folder

**Date:** 2026-12-11. **For:** the plans of set 30 (requests 1, 3, 4, 7, 8 and P6 of `docs/feature-requests.md`).

**What was read:** the journal folder of the build PC, read-only, by a small script kept outside the repository. Nothing was written to the folder and no network request was made.

- 37 journal files, none unreadable. 26,362 non-empty lines, every one a JSON object with an `event`.
- 5 of the 37 files have a header whose `gameversion` is `4.5.0.0`; the other 32 are of older builds (2 distinct version texts in all). "4.5.0.0 files" below means those 5.
- All lines are of one commander, so a `ShipID` is not ambiguous here.
- `Status.json` and `Cargo.json` were read once.

**Privacy:** this file holds counts, key names, event names, JSON types and the game's own closed words only (`SignalType`, `USSType`, `SpawningState`, `CrimeType`, slot-name prefixes, and signal names that are `$...;` symbols with the `:#` part taken off). The script can print nothing else: every printed string is a literal of the script or has passed a pattern for its kind. No name, id, amount, time or raw line was printed or is written here.

In the tables, "4.5.0.0" is the count inside the five 4.5.0.0 files.

## 1. `FSSSignalDiscovered`

9,634 lines; 208 in 4.5.0.0 files.

### Keys

| Key | JSON type | Lines | 4.5.0.0 |
|---|---|---|---|
| `timestamp`, `event` | string | 9,634 | 208 |
| `SystemAddress` | integer | 9,634 | 208 |
| `SignalName` | string | 9,634 | 208 |
| `SignalType` | string | 9,634 | 208 |
| `IsStation` | boolean | 6,237 | 61 |
| `SignalName_Localised` | string | 2,197 | 35 |
| `USSType`, `USSType_Localised` | string | 102 | 0 |
| `ThreatLevel` | integer | 102 | 0 |
| `TimeRemaining` | number with decimals | 102 | 0 |
| `SpawningFaction` | string | 94 | 0 |
| `SpawningState` | string | 94 | 0 |
| `SpawningState_Localised` | string | 66 | 0 |
| `SpawningFaction_Localised` | string | 31 | 0 |
| `SpawningPower` | string | 8 | 0 |
| `OpposingPower` | string | 1 | 0 |

No line lacks `SystemAddress`. No line lacks `SignalType`.

### `SignalType`, and what kind of name each has

18 values. "Symbol" is a `SignalName` that starts with `$` and ends with `;`; "other" is a station's, a carrier's or an installation's own name, counted and never printed.

| `SignalType` | Lines | 4.5.0.0 | Symbol names | Other names | With `SignalName_Localised` | `IsStation` true | `IsStation` absent |
|---|---|---|---|---|---|---|---|
| `FleetCarrier` | 5,761 | 19 | 0 | 5,761 | 0 | 5,761 | 0 |
| `Combat` | 1,032 | 0 | 1,032 | 0 | 1,032 | 0 | 1,032 |
| `ResourceExtraction` | 730 | 11 | 730 | 0 | 730 | 0 | 730 |
| `Installation` | 594 | 52 | 0 | 594 | 0 | 0 | 594 |
| `Outpost` | 391 | 47 | 0 | 391 | 0 | 0 | 391 |
| `NavBeacon` | 332 | 24 | 332 | 0 | 332 | 0 | 332 |
| `Megaship` | 211 | 13 | 0 | 211 | 0 | 0 | 211 |
| `SquadronCarrier` | 164 | 2 | 0 | 164 | 0 | 164 | 0 |
| `StationCoriolis` | 140 | 18 | 0 | 140 | 0 | 140 | 0 |
| `USS` | 102 | 0 | 102 | 0 | 102 | 0 | 102 |
| `StationONeilCylinder` | 65 | 9 | 0 | 65 | 0 | 65 | 0 |
| `StationBernalSphere` | 55 | 9 | 0 | 55 | 0 | 55 | 0 |
| `StationONeilOrbis` | 41 | 2 | 0 | 41 | 0 | 41 | 0 |
| `StationMegaShip` | 9 | 2 | 0 | 9 | 0 | 9 | 0 |
| `TouristBeacon` | 4 | 0 | 0 | 4 | 0 | 0 | 4 |
| `Generic` | 1 | 0 | 1 | 0 | 1 | 0 | 1 |
| `StationAsteroid` | 1 | 0 | 0 | 1 | 0 | 1 | 0 |
| `StationDodec` | 1 | 0 | 0 | 1 | 0 | 1 | 0 |

- **`IsStation` is never false.** It is `true` on the two carrier types and the seven `Station...` types and absent everywhere else, an `Outpost` among them. So it does not mark every station.
- **`SignalName_Localised` is on exactly the lines whose name is a symbol**, 2,197 of 2,197, and on no other line. No line seen names a signal by a symbol alone.
- A name that is not a symbol is 7,437 lines, 5,925 of them a carrier's (`FleetCarrier` and `SquadronCarrier`).

### The symbols

18 distinct, with the `:#` part taken off. All 1,032 names with a `:#` part are the `Combat` lines, and all have the form `:#index=N;`.

| `SignalType` | Symbol | Lines | 4.5.0.0 |
|---|---|---|---|
| `Combat` | `$Warzone_PointRace_Low;` | 465 | 0 |
| `Combat` | `$Warzone_PointRace_Med;` | 298 | 0 |
| `Combat` | `$Warzone_PointRace_High;` | 258 | 0 |
| `Combat` | `$Warzone_Powerplay_Med;` | 11 | 0 |
| `NavBeacon` | `$MULTIPLAYER_SCENARIO42_TITLE;` | 304 | 22 |
| `NavBeacon` | `$MULTIPLAYER_SCENARIO80_TITLE;` | 28 | 2 |
| `ResourceExtraction` | `$MULTIPLAYER_SCENARIO14_TITLE;` | 290 | 2 |
| `ResourceExtraction` | `$MULTIPLAYER_SCENARIO79_TITLE;` | 176 | 2 |
| `ResourceExtraction` | `$MULTIPLAYER_SCENARIO78_TITLE;` | 144 | 3 |
| `ResourceExtraction` | `$MULTIPLAYER_SCENARIO77_TITLE;` | 120 | 4 |
| `USS` | `$USS_DegradedEmissions;` | 44 | 0 |
| `USS` | `$USS_HighGradeEmissions;` | 23 | 0 |
| `USS` | `$USS_ConvoyDispersalPattern;` | 17 | 0 |
| `USS` | `$USS_WeaponsFire;` | 9 | 0 |
| `USS` | `$USS_PowerEmissions;` | 7 | 0 |
| `USS` | `$USS_DistressCall;` | 1 | 0 |
| `USS` | `$USS_PowerplayConvoyDistressSignal;` | 1 | 0 |
| `Generic` | `$FIXED_EVENT_HIGHTHREATSCENARIO_T7;` | 1 | 0 |

The English texts of `SignalName_Localised` were not printed, so this file does not hold them.

**The name and the type do not identify a signal.** 131 of the 380 runs (below) hold the same `SignalType` and the same whole `SignalName`, index and all, on two or more lines: 620 such repeated `Combat` lines and 433 `ResourceExtraction` lines. A system has several sites of one kind, and nothing in their lines tells them apart: no `Combat` or `ResourceExtraction` line has a key beyond the five common ones and `SignalName_Localised`.

### Keys of an unidentified signal source

All ten keys below are on `USS` lines only, and every `USS` line has the first four.

| Key | Lines |
|---|---|
| `USSType`, `USSType_Localised`, `ThreatLevel`, `TimeRemaining` | 102 |
| `SpawningFaction`, `SpawningState` | 94 |
| `SpawningState_Localised` | 66 |
| `SpawningFaction_Localised` | 31 |
| `SpawningPower` | 8 |
| `OpposingPower` | 1 |

A `USS` line has either `SpawningFaction` with `SpawningState` (94) or `SpawningPower` (8, one of them with `OpposingPower`), never both. `ThreatLevel` has 5 distinct values.

| `USSType` | Lines |
|---|---|
| `$USS_Type_Salvage;` | 44 |
| `$USS_Type_ValuableSalvage;` | 18 |
| `$USS_Type_Convoy;` | 17 |
| `$USS_Type_WeaponsFire;` | 9 |
| `$USS_Type_PowerEmissions;` | 7 |
| `$USS_Type_VeryValuableSalvage;` | 5 |
| `$USS_Type_DistressSignal;` | 1 |
| `$USS_Type_PowerplayConvoyDistressSignal;` | 1 |

| `SpawningState` | Lines |
|---|---|
| `$FactionState_None;` | 31 |
| empty text | 28 |
| `$FactionState_Expansion_desc;` | 17 |
| `$FactionState_boom_desc;` | 16 |
| `$FactionState_CivilUnrest_desc;` | 1 |
| `$FactionState_Outbreak_desc;` | 1 |

The state words are not of one form: with and without `_desc`, and `boom` in lower case. On the 31 lines whose state is `$FactionState_None;` the `SpawningFaction` is itself a `$` symbol, one distinct value, with a `SpawningFaction_Localised`; on the other 63 it is a plain name with no localised key.

### Timing

A **run** is a stretch of `FSSSignalDiscovered` lines with no other line between them. There are 380. No run holds two system addresses. 16 runs have more than 2 seconds between two of their lines.

**Every run but 33 is written just before one of four lines, in the same second, with that line's `SystemAddress`:**

| The run is just before | Runs | Lines | Lines per run p50 / p90 / max | Such lines in the folder | 4.5.0.0 runs |
|---|---|---|---|---|---|
| `FSSDiscoveryScan` | 176 | 2,109 | 3 / 23 / 157 | 211 | 6 |
| `FSDJump` | 79 | 3,107 | 15 / 140 / 159 | 286 | 7 |
| `SupercruiseExit` | 63 | 2,406 | 11 / 145 / 159 | 226 | 9 |
| `Location` | 29 | 1,814 | 28 / 140 / 146 | 47 | 3 |
| another line | 33 | 198 | 4 / 10 / 45 | | 1 |

- **No run comes just after a place line.** The line just before a run is never `FSDJump`, `Location` or `SupercruiseExit`, and `FSSDiscoveryScan` once. So the signals of a discovery scan and of leaving supercruise are written before the `FSSDiscoveryScan` and the `SupercruiseExit` line, not after.
- **Only 79 of the 286 `FSDJump` lines have a run before them.** In 134 visits the first run came just before an `FSSDiscoveryScan`, and in 19 just before a `SupercruiseExit`.
- The folder holds no `CarrierJump` line.
- **All 102 `USS` lines are in the 33 other runs**, none in a run before one of the four lines. Those 33 runs come before `Music` (10), `Scan` (7), `CodexEntry` (4), `SupercruiseEntry` (4), `ReservoirReplenished` (4), `FSSBodySignals` (2) and `ScanBaryCentre` (2); 10 are of one line. They also hold 96 lines of other types, 50 of them `FleetCarrier`.
- Each line's `SystemAddress` is that of the last place line before it (6,507 lines), or else that of the place line its run stands before (3,127 lines: the 3,107 before an `FSDJump`, and the 20 before the first `Location` of the folder, which no place line precedes). No line has another address. So the run before an `FSDJump` is the only one whose system is not yet the one the place lines read so far give.

**A later run of a visit writes the list again.** A visit here is a stretch of signal lines and place lines of one `SystemAddress`, the run before a jump counted with the system it names. Non-`USS` lines, compared by type and name:

| Run | Runs | Lines | Lines whose type and name the visit already held | Runs that hold everything held before |
|---|---|---|---|---|
| Later run, before `SupercruiseExit` | 44 | 1,774 | 1,748 | 31 |
| Later run, before `FSSDiscoveryScan` | 42 | 1,272 | 1,269 | 41 |
| Later run, before `Location` | 28 | 1,794 | 1,775 | 17 |
| Later run, before another line | 30 | 96 | 21 | 1 |

In a visit, 5,372 of the 9,532 non-`USS` lines repeat a type and name the visit already held. A visit has 1 run at the median, 3 at the 90th percentile and 13 at most.

### How many signals

| Measure | n | p50 | p90 | p99 | max |
|---|---|---|---|---|---|
| Lines sharing a `SystemAddress` between two place lines, as asked | 324 | 8 | 126 | 279 | 291 |
| The same without `FleetCarrier` | 324 | 7 | 27 | 118 | 129 |
| Lines of a visit (all its runs, so the same signal counted again) | 236 | 6 | 85 | 466 | 580 |
| The same without `FleetCarrier` | 236 | 5 | 40 | 97 | 258 |
| Lines of one run | 380 | 6 | 122 | 157 | 159 |
| The same without `FleetCarrier` | 380 | 6 | 24 | 118 | 129 |
| The largest run of a visit | 236 | 5 | 45 | 152 | 159 |
| The same without `FleetCarrier` | 236 | 4 | 24 | 41 | 129 |
| The same without `FleetCarrier` and `SquadronCarrier` | 236 | 4 | 22 | 41 | 129 |
| `FleetCarrier` lines of a visit | 236 | 0 | 30 | 424 | 483 |
| Distinct carrier names (`FleetCarrier`) of a visit | 236 | 0 | 15 | 122 | 125 |
| `USS` lines of a visit | 236 | 0 | 0 | 20 | 22 |

There are 287 visits; 51 have no signal line. The largest run of a visit is the nearest figure to one full listing, since a later run writes the list again. 49 runs have more than 50 lines and 45 more than 100; without `FleetCarrier` it is 4 and 4.

### Build 4.5.0.0

Nothing is seen to be written differently: the same seven keys (the five on every line, `IsStation` and `SignalName_Localised`), no new key, no new `SignalType`, and runs before the same four lines. 12 of the 18 types were seen there. **No `USS` and no `Combat` line is in a 4.5.0.0 file**, so the ten keys of an unidentified signal source and the conflict zone names are not confirmed for that build.

### Against `docs/feature-requests.md`, request 7

- Confirmed, with newer counts: 9,634 lines (it has 9,175), 18 `SignalType` values, `FleetCarrier` 5,761 (5,645), a threat level on `USS` lines only, 102 (80), `$Warzone_Powerplay_Med` 11 with no key naming a Power, `SpawningPower` 8 (5), `OpposingPower` 1, no signal named for wreckage.
- **To correct:** it says the batches come "after a discovery scan, and on leaving supercruise". They come just before the `FSSDiscoveryScan` and `SupercruiseExit` lines, in the same second, as they do before `FSDJump` and `Location`.
- **To add:** `SignalName_Localised` (2,197 lines, it has 2,071) is on every line whose name is a symbol, so no line seen needs a table from symbols to English. `USS` lines are never part of an arrival batch. The name and type do not identify a signal. Most jumps (207 of 286) have no batch before them.

## 2. Crime

### The six lines

| Event | Lines | 4.5.0.0 |
|---|---|---|
| `CommitCrime` | 4 | 0 |
| `PayBounties` | 3 | 0 |
| `PayFines` | 1 | 0 |
| `CrimeVictim` | 5 | 0 |
| `ClearImpound` | 0 | 0 |
| `PayLegacyFines` | 0 | 0 |

| Event | Key | JSON type | Lines |
|---|---|---|---|
| `CommitCrime` | `timestamp`, `event` | string | 4 |
| `CommitCrime` | `CrimeType` | string | 4 |
| `CommitCrime` | `Faction` | string, a plain name, not a `$` symbol | 4 |
| `CommitCrime` | `Victim` | string | 4 |
| `CommitCrime` | `Bounty` | integer | 4 |
| `CommitCrime` | `Victim_Localised` | string | 1 |
| `PayBounties` | `timestamp`, `event` | string | 3 |
| `PayBounties` | `Amount` | integer | 3 |
| `PayBounties` | `AllFines` | boolean, `true` on all 3 | 3 |
| `PayBounties` | `BrokerPercentage` | number with decimals | 3 |
| `PayBounties` | `ShipID` | integer | 3 |
| `PayFines` | `timestamp`, `event` | string | 1 |
| `PayFines` | `Amount` | integer | 1 |
| `PayFines` | `AllFines` | boolean, `false` | 1 |
| `PayFines` | `Faction` | string, a plain name | 1 |
| `PayFines` | `ShipID` | integer | 1 |
| `CrimeVictim` | `timestamp`, `event` | string | 5 |
| `CrimeVictim` | `CrimeType` | string | 5 |
| `CrimeVictim` | `Offender` | string | 5 |
| `CrimeVictim` | `Bounty` | integer | 4 |
| `CrimeVictim` | `Fine` | integer | 1 |

| Event | `CrimeType` | Lines | With `Fine` | With `Bounty` |
|---|---|---|---|---|
| `CommitCrime` | `assault` | 3 | 0 | 3 |
| `CommitCrime` | `murder` | 1 | 0 | 1 |
| `CrimeVictim` | `assault` | 4 | 0 | 4 |
| `CrimeVictim` | `interdiction` | 1 | 1 | 0 |

- **No `CommitCrime` line has `Fine`;** all four have `Bounty`. A `Fine` is seen only on one `CrimeVictim` line.
- **None of the six names a system:** no key of a system, an address, a body or a station. Each of the four `CommitCrime` lines has a place line earlier in its own file.
- None of the three `PayBounties` lines has `Faction`; all have `BrokerPercentage`.
- `Victim` and `Offender` can name a pilot.

### `Statistics`

44 lines, one for each of the 44 `LoadGame` lines; 6 in 4.5.0.0 files. Every one has a `Crime` object.

**`Notoriety` is under `Crime` on 38 of the 44: on all 38 of the older builds and on none of the 6 of build 4.5.0.0.** It is an integer, and at least one line holds it with the value 0, so the older builds wrote it whether or not it was 0. No other event of the folder, and neither side file read, has a key named `Notoriety` or one that holds "notor"; none has a key named `Wanted`.

| Key under `Crime` | Lines |
|---|---|
| `Bounties_Received`, `Citizens_Murdered`, `Data_Stolen`, `Fines`, `Goods_Stolen`, `Guards_Murdered`, `Highest_Bounty`, `Malware_Uploaded`, `Omnipol_Murdered`, `Production_Sabotage`, `Production_Theft`, `Profiles_Cloned`, `Sample_Stolen`, `Settlements_State_Shutdown`, `Total_Bounties`, `Total_Fines`, `Total_Murders`, `Total_Stolen`, `Turrets_Destroyed`, `Turrets_Overloaded`, `Turrets_Total`, `Value_Stolen_StateChange` | 44 each |
| `Notoriety` | 38, none in 4.5.0.0 |
| `PP2_Bounties_Received`, `PP2_Fines`, `PP2_Highest_Bounty`, `PP2_Total_Bounties`, `PP2_Total_Fines`, `Payoff_contact_Count`, `Payoff_contact_Total`, `Payoff_shipscan_Count`, `Payoff_shipscan_Total`, `Payoff_underworld_Count`, `Payoff_underworld_Total`, `Piracy_Demands_Total`, `Piracy_Demands_Trustworthy`, `Total_Cleared_Unclaimed_Bounties`, `Total_Cleared_Unclaimed_Crimes`, `pfb_highest`, `pfb_received`, `pfb_total` | 6 each, all in 4.5.0.0 |

### `Died` and `Resurrect`

| Event | Lines | 4.5.0.0 | Keys, each on every line |
|---|---|---|---|
| `Died` | 3 | 0 | `timestamp`, `event`, `KillerName`, `KillerShip`, `KillerRank` |
| `Resurrect` | 3 | 0 | `timestamp`, `event`, `Option`, `Cost`, `Bankrupt` |

No `Died` line has a `Killers` list. `Option` has one distinct value. `KillerName` can name a pilot.

### `Status.json`

At the time of reading it held `timestamp`, `event` and `Flags` only, which is what the game leaves when no session is running (`docs/research/journal-files.md` records the same, and lists the keys of a running session from the manual). Its keys in a session, in build 4.5.0.0, could not be read today.

### What a 4.5.0.0 file holds of all this

- **None of `CommitCrime`, `PayBounties`, `PayFines`, `CrimeVictim`, `ClearImpound`, `PayLegacyFines`, `Died` or `Resurrect`.**
- `Statistics`, 6 lines, without `Notoriety` and with the 18 new keys.
- No event name that the older files lack, apart from `Interdiction`, `PowerplayLeave` and `Synthesis`, which are old events first seen here. So no `CrimeConfirm` and no `CrimeBountyPayoff`, the two events the community's schemas name (`docs/research/law-and-disorder-announced.md`), and no `CommitCrime` with a `Jurisdictions` list.
- `Interdiction` (6 lines, all 4.5.0.0): `timestamp`, `event`, `Success`, `IsPlayer`, `Faction`. `Interdicted` (2 lines, 1 in 4.5.0.0): `Interdictor`, `IsPlayer`, `Submitted` on both, and `Faction`, `Interdictor_Localised` or `CombatRank` on one each.
- Other keys of crime seen, none about the player's own standing: `Docked` has `ActiveFine` on 1 of 105 lines, in an older file. `ShipTargeted` has six keys on 4.5.0.0 lines only (`LocalUnconfirmedFactionBounty` and `LocalUnconfirmedFactionFine` on 146 of 207, `GlobalBounty` and `GlobalFine` on 91, `LocalUnconfirmedPowerBounty` and `LocalUnconfirmedPowerFine` on 71), all about the ship targeted; its `Bounty`, on 160 of 1,121 older lines, is on none of the 207. `Hot` is on older lines only: `StoredModules` items (1,296), `StoredShips` entries (46), `ModuleRetrieve` (7) and one `Loadout`.

### Against `docs/feature-requests.md`, request 8

- Confirmed: the keys of `CommitCrime`, `PayBounties` and `PayFines`; that none names a system; the counts, now 4, 3 and 1.
- **To correct:** "the `Statistics` line has it under `Crime` (35 of 35 logins)". It is 38 of 44, and no login of build 4.5.0.0 has it. Row F4 of the fourth round says the same. A 4.5.0.0 journal gives the notoriety nowhere that this folder shows.
- **To add:** every crime line in the folder is of an older build. The folder cannot show what build 4.5.0.0 writes when the player commits a crime, pays one off or dies.

## 3. `Loadout`

125 lines; 11 in 4.5.0.0 files. 3 distinct `ShipID`s have a `Loadout` line in the whole folder. 30 of the 37 files hold at least one.

### Top-level keys

| Key | JSON type | Lines | 4.5.0.0 |
|---|---|---|---|
| `timestamp`, `event` | string | 125 | 11 |
| `Ship`, `ShipName`, `ShipIdent` | string | 125 | 11 |
| `ShipID` | integer | 125 | 11 |
| `HullHealth`, `UnladenMass`, `MaxJumpRange` | number with decimals | 125 | 11 |
| `CargoCapacity` | integer | 125 | 11 |
| `FuelCapacity` | object with `Main` and `Reserve` | 125 | 11 |
| `Rebuy` | integer | 125 | 11 |
| `Modules` | list | 125 | 11 |
| `ModulesValue` | integer | 119 | 11 |
| `HullValue` | integer | 67 | 8 |
| `Hot` | boolean | 1 | 0 |

**`Rebuy` is on every line, and is 0 on 5 of them.** Those 5 have neither `HullValue` nor `ModulesValue`; each has a later `Loadout` line of the same `ShipID` with a `Rebuy` above zero and none before it. So 0 is a value the game writes, not a sign of a key left out. The other 120 are above zero: 66 with both value keys, 53 with `ModulesValue` alone, 1 with `HullValue` alone.

### Module-level keys

3,483 modules in all; 339 in 4.5.0.0 files.

| Key | JSON type | Modules | 4.5.0.0 |
|---|---|---|---|
| `Slot`, `Item` | string | 3,483 | 339 |
| `On` | boolean | 3,483 | 339 |
| `Priority` | integer | 3,483 | 339 |
| `Health` | number with decimals | 3,483 | 339 |
| `Value` | integer | 1,664 | 194 |
| `Engineering` | object | 555 | 144 |
| `AmmoInClip` | integer | 454 | 52 |
| `AmmoInHopper` | integer | 454 | 52 |

Under `Engineering`: `Engineer`, `EngineerID`, `BlueprintID`, `BlueprintName`, `Level`, `Quality` and `Modifiers` on all 555; `ExperimentalEffect` and `ExperimentalEffect_Localised` on 306; each of the 2,882 modifiers has `Label`, `Value`, `OriginalValue` and `LessIsGood`.

### Ammunition, by slot-name prefix

**`AmmoInClip` and `AmmoInHopper` always come together:** 454 modules have both, none has one alone. **Only hardpoint slots have them.** 92 of the 125 lines have at least one such module.

| Slot-name prefix | Modules | With both ammo keys | Without |
|---|---|---|---|
| `TinyHardpoint` | 414 | 149 | 265 |
| `SmallHardpoint` | 196 | 132 | 64 |
| `MediumHardpoint` | 252 | 70 | 182 |
| `LargeHardpoint` | 104 | 103 | 1 |
| `Slot` (optional internal slots) | 938 | 0 | 938 |
| `Armour`, `CargoHatch`, `FrameShiftDrive`, `FuelTank`, `LifeSupport`, `MainEngines`, `PlanetaryApproachSuite`, `PowerDistributor`, `PowerPlant`, `Radar`, `ShipCockpit`, `VesselVoice` | 125 each | 0 | 125 each |
| `ShipKitBumper`, `ShipKitSpoiler`, `ShipKitWings` | 26 each | 0 | 26 each |
| `PaintJob` | 1 | 0 | 1 |

No `HugeHardpoint` and no `Military` slot is in the folder.

### When the game writes the line

The line just before a `Loadout` line: `Embark` 39, `Missions` 36 (a login), `ModuleBuy` 15, `ShipLocker` 15, `DockSRV` 5, `SAASignalsFound` 5, `StoredModules` 4, `ReceiveText` 3, `ShieldState` 2, `RestockVehicle` 1.

- All 14 `ShipyardSwap` lines are followed by a `Loadout` line within 10 seconds.
- **None of the 31 `BuyAmmo` lines is followed by one within 10 seconds.** Buying ammunition writes no new `Loadout` line, so the two ammo figures are as old as the line.

### Against `docs/feature-requests.md`, requests 3 and 4

- Confirmed: `Rebuy` on every line, 125 of 125 (it has 106 of 106); the two ammo keys, as of the line.
- **To add:** a `Rebuy` of 0 is written; the ammo keys are a pair and on hardpoints only; a rearm writes no `Loadout` line.

## 4. Other ships

| What | Count |
|---|---|
| Journal files in all | 37 |
| Files whose last line is within 180 days of the newest line | 37 |
| `StoredShips` lines | 35 |
| The newest `StoredShips` line: files back from the newest file | 0 |
| Ships it lists (`ShipsHere` 1, `ShipsRemote` 1) | 2 |
| Of them with a `Loadout` line of that `ShipID` in the folder | 2 |
| Of those, whose `Loadout` line names the same ship type as the list | 2 |
| Of those, whose newest `Loadout` line is within the newest 10 files | 1 |
| Files back of each one's newest `Loadout` line | 0 and 26 |
| Of those, whose newest `Loadout` line is within 180 days | 2 |
| Of those, whose newest `Loadout` line has `Rebuy` | 2 |
| `ShipID`s with a `Loadout` line that the list does not name (the ship flown) | 1 |
| `ShipyardSell` lines | 0 |
| `SellShipOnRebuy` lines | 0 |

Keys of the lists and of the shipyard lines, for the record:

| Event | Lines, or entries | 4.5.0.0 | Keys |
|---|---|---|---|
| `StoredShips` | 35 | 6 | `timestamp`, `event`, `MarketID`, `StationName`, `StarSystem`, `ShipsHere`, `ShipsRemote` |
| an entry of `ShipsHere` | 23 | 5 | `ShipID`, `ShipType`, `Value` on all; `ShipType_Localised` on 20; `Hot` on 18, none in 4.5.0.0. No `Name` on any |
| an entry of `ShipsRemote` | 35 | 7 | `ShipID`, `ShipType`, `Name`, `StarSystem`, `ShipMarketID`, `TransferPrice`, `TransferTime`, `Value` on all; `Hot` on 28, none in 4.5.0.0; `ShipType_Localised` on 4 |
| `ShipyardSwap` | 14 | 2 | `ShipID`, `ShipType`, `ShipType_Localised`, `StoreOldShip`, `StoreShipID`, `MarketID` |
| `ShipyardBuy` | 1 | 0 | `ShipType`, `ShipType_Localised`, `ShipPrice`, `StoreOldShip`, `StoreShipID`, `MarketID` |
| `ShipyardNew` | 1 | 0 | `ShipType`, `ShipType_Localised`, `NewShipID` |
| `ShipyardTransfer` | 3 | 1 | `ShipID`, `ShipType`, `ShipType_Localised`, `System`, `ShipMarketID`, `MarketID`, `Distance`, `TransferPrice`, `TransferTime` |
| `ShipyardRedeem` | 1 | 0 | `ShipType`, `ShipType_Localised`, `BundleID`, `MarketID` |
| `ShipRedeemed` | 1 | 0 | `ShipType`, `ShipType_Localised`, `NewShipID` |

### Against `docs/feature-requests.md`, request 1

Confirmed: a `Loadout` line with the ship's id is written on boarding (`Embark`), at a login and after every `ShipyardSwap`, and each stored ship here has one. **The sample is small:** three ships in all, and no ship was ever sold, so the folder shows nothing of a sold ship.

## 5. Powerplay goods

| Event | Lines | 4.5.0.0 | Keys, each on every line |
|---|---|---|---|
| `PowerplayCollect` | 2 | 1 | `timestamp`, `event`, `Power`, `Type`, `Type_Localised`, `Count` |
| `PowerplayDeliver` | 2 | 1 | `timestamp`, `event`, `Power`, `Type`, `Type_Localised`, `Count` |
| `PowerplayFastTrack` | 0 | 0 | |
| `PowerplaySalary` | 0 | 0 | |
| `PowerplayVote` | 0 | 0 | |
| `PowerplayVoucher` | 0 | 0 | |

- `Type` is a plain code on all four lines, not a `$` symbol.
- The line after each `PowerplayCollect` is a `Cargo` line, and it has no `Inventory`. After each `PowerplayDeliver` come two `PowerplayMerits` lines and then a `Cargo` line.
- No `Type` of the four equals, in lower case, the `Name` of an inventory item of any `Cargo` line of the folder, or the `Type` of any `CollectCargo` line. With 20 inventory items in the whole folder, that is no evidence for or against.

No other event whose name starts with `Powerplay` is in the folder beyond these and the ones the reader already decodes.

### An inventory item

| Where | Key | JSON type | Count |
|---|---|---|---|
| `Cargo` line | `timestamp`, `event`, `Vessel`, `Count` | | 232 lines; 101 in 4.5.0.0 |
| `Cargo` line | `Inventory` | list | 42 lines; 6 in 4.5.0.0 |
| item of a `Cargo` line | `Name` | string | 20 of 20 items |
| item of a `Cargo` line | `Count` | integer | 20 |
| item of a `Cargo` line | `Stolen` | integer | 20 |
| item of a `Cargo` line | `Name_Localised` | string | 18 |
| `Cargo.json` | `timestamp`, `event`, `Vessel`, `Count`, `Inventory` | | |
| item of `Cargo.json` | `Name`, `Name_Localised`, `Count`, `Stolen` (integer) | | |

**No item has any other key:** no `MissionID`, and nothing that marks a Powerplay good. 190 of the 232 `Cargo` lines have no `Inventory` at all.

Lines near cargo, for the record: `CollectCargo` (83; 64 in 4.5.0.0) has `Type`, `Stolen` and, on 70, `Type_Localised`. `EjectCargo` (6; 4) has `Type`, `Count`, `Abandoned` and, on 1, `Type_Localised`. `MarketSell` (9; 5) has `StolenGoods` on 4 lines, all 4.5.0.0. None has a key that names a Power.

### Against `docs/feature-requests.md`, P6

- Confirmed: the game marks no Powerplay good in the cargo.
- **To correct:** "The documentation has `PowerplayCollect` and `PowerplayDeliver` lines; none was seen." Two of each are in the folder now, one of each in a 4.5.0.0 file.
- The row gives an item "for a mission, its id". No item seen has one.

## 6. `Synthesis`

| What | Count |
|---|---|
| Lines | 1, in a 4.5.0.0 file |
| Keys | `timestamp`, `event`, `Name`, `Materials` |
| An entry of `Materials` (2 entries) | `Name`, `Count` |
| Distinct values of `Name` | 1 |

## What this does not show

- **Crime in build 4.5.0.0.** No `CommitCrime`, `PayBounties`, `PayFines`, `CrimeVictim`, `Died` or `Resurrect` line of that build is in the folder, and none of the new events the community's schemas name. The keys above are of older builds. What the game writes now for a crime, a payment, a death, or a ship's notoriety is not shown, and neither is what a death or a ship's sale clears.
- **`Status.json` in a session.** The game was not running, so the file held three keys. Whether build 4.5.0.0 added a key to it is not shown.
- **An unidentified signal source and a conflict zone in build 4.5.0.0.** No `USS` and no `Combat` line is in a 4.5.0.0 file.
- **`CarrierJump`.** The folder has none, so whether signal lines come before it is not shown.
- **Whether the batch before a jump is complete,** why 207 of 286 jumps have none, and how long a signal lasts. `TimeRemaining` was counted, not read.
- **The English names of the symbols.** `SignalName_Localised`, `USSType_Localised` and `SpawningState_Localised` were counted and not printed.
- **Which kinds of module carry the ammo keys.** Module names were not read out; only the slot prefix is given. Huge hardpoints and military slots are not in the folder.
- **A sold ship, and a fleet of any size.** Three ships, two stored, no sale.
- **Synthesis in any breadth.** One line, one recipe name.
- **Whether a Powerplay good's `Type` is the cargo item's `Name`.** No `Cargo` line with an inventory stands near a `PowerplayCollect` line. `Cargo.json` was not compared, since that would say what is held.
- **The four Powerplay lines not seen:** `PowerplayFastTrack`, `PowerplaySalary`, `PowerplayVote`, `PowerplayVoucher`.
- **Values.** No amount, count held, name or time was read out, so nothing here says how large a rebuy, a bounty or an ammo figure is.
