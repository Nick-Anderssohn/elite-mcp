# The Law & Disorder update: what it means for elite-mcp

**Research date:** 2026-12-09, between 07:20 and 08:05 UTC, while the game's servers were down for the release.
**Status: provisional.** Frontier had published neither the update notes nor any journal documentation when this was written. Nothing here is from the shipped build. Read "What to check again" at the end before acting on any of it.

**The two reports this rests on:**

- `law-and-disorder-announced.md`: everything Frontier announced before release (three dev logs, the Copperhead post, forum posts), and a community project's journal schemas built from early-access journals.
- `law-and-disorder-data-formats.md`: the journal documentation, and what EDSY, EDDI, EDDiscovery, FDevIDs, EDDN, EDMarketConnector, coriolis and Spansh had changed by release morning.

The spot-check of both is `verification/law-and-disorder.md`.

**Evidence labels used below**

| Label | Meaning |
|---|---|
| **ANNOUNCED** | Frontier said so before release, in its own words. Not confirmed as shipped. |
| **TOOLS** | Two or more community tools prepared for it before release, from early-access data. Not from Frontier. |
| **ONE SOURCE** | One community source says so. |
| **NOTHING** | No source says anything about it. That is not evidence of no change. |

## 1. The update in short

- Name: "Law & Disorder". Released 2026-12-09; servers down from 07:00 UTC, expected back about 14:30 UTC. No version number published; one tool author calls it 4.5.
- Crime is reworked (ANNOUNCED): a crime first gives an unconfirmed bounty that an authority must confirm; five crime tiers; fines no longer turn into bounties; commander notoriety is removed and notoriety moves to ships; crime is tied to the commander, never to a ship or its modules.
- The Kill Warrant Scanner is removed from the game (ANNOUNCED). What happens to one a player owns is not said.
- Inhabited Anarchy systems are renamed "Criminal" and get a security rating; "Anarchy" stays for uninhabited systems (ANNOUNCED).
- Interstellar Factors no longer clears fines and bounties; new contacts do, among them the Record Cleaner (ANNOUNCED). Whether the Interstellar Factors contact stays for vouchers is not said.
- One new ship, the Copperhead, and four new kinds of module: Scanner Scrambler, FSD Destabiliser Mine Launcher, Emissions Sink Stabiliser, Manifest Scan Neutraliser (ANNOUNCED; game codes from TOOLS).
- NOTHING on: the legal state words, `Status.json`, the bounty and combat bond voucher lines, materials, engineers, blueprints, pilot ranks, missions, the Powerplay lines, the other side files.

## 2. What does not break

Each of these was read in the code on 2026-12-09, at `d7cde75`.

| What the update brings | Why the server copes | Where |
|---|---|---|
| New journal events (`CrimeConfirm`, `CrimeBountyPayoff`), new fields of `CommitCrime`, `ShipTargeted`, `Statistics` | A line is decoded only when its event has a row in the decoder table. None of these has one. | `internal/journal` |
| A legal state word not on the list | The word is passed on as written, with a warning. | `commander.AllLegalStateWords`, `WarnLegalStateNotListed` |
| A new ship code (`MediumSmuggler01`) | Whether a vessel is a ship is a rule, not a table, and the ship's name is the journal's own display text. | `gamedata.VesselKindOf`, `Ship_Localised` |
| A module code the table lacks | The module is shown by its code, with a warning that counts the modules not in the table. | `commander/loadout.go`, `WarnModuleNotInTable` |
| A security value of Spansh's the server does not know, such as `$GALAXY_MAP_SECURITY_high_criminal;` | The row decodes with no security. Spansh's list already held such a value when the adapter was written. | `internal/spansh/vocab.go`, `securityNames` |
| A station service of Spansh's the server does not know, such as `UnderworldContact` | The server sends only the services of its own closed list, and a row's unknown service is left out. | `internal/spansh/vocab.go`, `serviceNames` |
| New names in Spansh's lists of ships, modules and commodities | The lists are fetched live, so a new name can be searched for as soon as Spansh lists it. | `internal/spansh`, `internal/search` |
| A system's security or government, a station's services, notoriety, fines, bounties on the player | The journal reader reads none of them. | `internal/journal` |

The cross-check of the tables against FDevIDs, coriolis-data and EDSY passed on 2026-12-09 at about 08:00 UTC, because FDevIDs and coriolis-data had not moved yet and the module table is compared with FDevIDs alone.

## 3. What will probably need a change

Ordered by how firm the evidence is. None of it is a plan; each line names what has to be known first.

### 3.1 `hot` in `stored_modules` and `stored_ships` (ONE SOURCE, and it fits what was ANNOUNCED)

- The community schemas mark `Hot` as removed from `Loadout`, `StoredShips`, `StoredModules`, `ModuleStore`, `ModuleRetrieve` and `MassModuleStore`. Frontier's October dev log says crime is tied to the commander only, not to the ship or its modules.
- Today: `journal/fleet.go` and the module lines read `Hot` as a field that may be absent. `stored_ships` shows `hot` only when the list gave it, so it would simply go absent. `stored_modules` shows `hot` as a plain true or false (`statetools/storedmodules.go`), so every module would read `hot: false` with nothing behind it.
- Needed: confirm in a journal of the shipped build that the key is gone. Then drop the field from both answers and their descriptions, and keep reading it from older lines only if something still needs it.

### 3.2 The module table (TOOLS for the codes; ANNOUNCED for the modules)

- New codes, as EDSY and EDDI give them: `Hpt_ScanJammer`, `Hpt_ManifestScanNeutraliser`, `Hpt_FSDDestabiliserMineLauncher_Fixed_Small`, `_Medium` and `_Large`, `Int_SilentRunning_MkII_Size2_Class3`, and the Copperhead's armour, `MediumSmuggler01_Armour_Grade1`, `_Grade2`, `_Grade3`, `_Mirrored`, `_Reactive`. EDDI and EDSY differ in the case of one code; `gamedata.Normalize` sets case aside.
- Each is a new kind of module, so each needs a group. One name holds `FSD`: the word `FSD` alone must go on meaning the frame shift drive, as it does beside Guardian FSD Booster.
- The names would be copied from EDDI, one of the three sources the project copies from; its `develop` branch has them. FDevIDs, which the cross-check compares the module table with, had no rows yet, so new rows cannot be cross-checked until it catches up.
- The Kill Warrant Scanner's rows must stay: journal lines inside the look-back still name it, and the symbol check needs every module seen to be in the table. What changes is what the server says of it: five rows of who works on what and six blueprint rows present it as a module one can engineer.
- Needed: the shipped names and codes (a journal that shows them, or FDevIDs), and the update notes on the Kill Warrant Scanner.

### 3.3 The security levels of `find_systems` (TOOLS)

- The server knows four levels: `anarchy`, `low`, `medium`, `high`. EDDI adds low, medium and high criminal, and an unpoliced level. Spansh's list held one raw value, `$GALAXY_MAP_SECURITY_high_criminal;`, on one system.
- As players visit systems after the update, inhabited systems will leave Spansh's "Anarchy" for the new values. A search for `anarchy` will then find fewer inhabited systems, and no search can ask for the new levels until they are mapped. A row with a new level shows no security.
- Needed: how Spansh ends up naming the new values. Nothing to do before that.

### 3.4 The station services of `find_stations` (TOOLS; one point open)

- The server knows 18 services, `interstellar_factors` among them. Spansh's list already holds the raw value `UnderworldContact`, which EDDI and EDDiscovery name Record Cleaner.
- Open: EDDI replaced its Interstellar Factors service with the Record Cleaner; EDDiscovery and Spansh keep both. If the game drops the Interstellar Factors service from stations, the `interstellar_factors` filter finds fewer stations as they are visited again, and the live scenario S3 (the nearest Interstellar Factors to a named system, which expects rows) fails once none is left near it.
- Needed: the update notes, and Spansh's final names. A record cleaner service is then a small addition to the closed list and its mapping.

### 3.5 The texts that state the game's rules

A wrong description is a defect, so every text below has to be read again against the shipped rules.

- `commander_status` and `ship_cargo`: the words about the legal state. They say the game's documentation lists nine words. See 4.1: Frontier's own manual lists seven. Whether the update changes the words is not known.
- `commander_status`: "The amount of a bounty or a fine on the player is not shown". Still true; the new events would make showing them possible.
- `stored_modules`: "taken from a ship while the player was wanted" (3.1).
- `unclaimed_vouchers`: a death clears the vouchers; a broker's cut is not taken off. Nothing published says whether either rule changed, or whether the game now pays an unconfirmed bounty in a new way.
- `engineers`: what each engineer works on, where it names the Kill Warrant Scanner (3.2).

### 3.6 The checks that may go red for a reason that is the update's

These are the alarms working as designed. They matter for any run whose validation reads the real journal folder or live Spansh after the owner has played the new build.

- `TestLiveSymbols`: a new module on a ship the owner flies or stores, or a new legal state word in `Status.json`.
- `TestReplayLoadout` and `TestReplayStoredModules`: if the game takes a Kill Warrant Scanner off a ship or out of storage and writes no line for it, the next loadout or list differs from what the server held.
- `TestCrossCheck`: once FDevIDs or coriolis-data add the update's rows.
- `TestLiveScenarios`, scenario S3: see 3.4.

## 4. Two findings that do not depend on the update

### 4.1 "The game's documentation lists" nine legal state words: Frontier's manual lists seven

- Frontier's Journal Manual v38, the newest, lists seven values for `LegalState`: Clean, IllegalCargo, Speeding, Wanted, Hostile, PassengerWanted, Warrant.
- The community mirror of the documentation (elite-journal.readthedocs.io, which calls itself version 37) lists those seven and adds Allied and Thargoid.
- The descriptions of `commander_status` and `ship_cargo`, `commander.AllLegalStateWords` and the decision of 2026-12-06 all say the game's documentation lists nine. That is true of the mirror, not of Frontier's manual. The game does write `Allied`: the owner's journal showed it.
- Both were read on 2026-12-09 (see the verification). The wording should be corrected when the legal state texts are next touched, which 3.5 will force anyway.

### 4.2 Spansh's "Anarchy" is mostly uninhabited systems

Spansh's security list gave counts on 2026-12-09: Anarchy 58,497,730 systems, Low 115,540, Medium 23,254, High 13,325. So the `anarchy` level already means "no security", inhabited or not, and stays meaningful after the rename.

## 5. What the update opens up

Not needed for the server to keep working, and not decided by anyone:

- The journal now seems to say what the player is wanted for and by whom (`CommitCrime` with a list of jurisdictions, `CrimeConfirm`, `CrimeBountyPayoff`). A tool for the player's own fines and bounties was not possible from the journal before.
- A record cleaner service and the criminal security levels as search filters.

## 6. What to check again, and when

1. **When the servers are back (about 14:30 UTC on 2026-12-09):** Frontier's update notes, at `https://www.elitedangerous.com/news/updates` and the forum's news section. They settle the version, the Kill Warrant Scanner, Interstellar Factors, and anything on vouchers, missions, engineers and materials.
2. **When the owner has played one session of the new build:** the journal checks, which print counts and game codes only. They show whether `Hot` is gone, whether a new module or legal state word appeared, and whether the replays still agree.
3. **Over the following days:** a journal manual v39 from Frontier; FDevIDs, coriolis-data and EDDN; Spansh's lists of services, security levels, ships and modules.
4. **Before any plan is written:** read the two reports again against 1 to 3. Several of their findings come from early-access data whose own maintainer calls it work in progress.
