# The Law & Disorder update: what it means for elite-mcp

**First research:** 2026-12-09, between 07:20 and 08:05 UTC, while the game's servers were down for the release and before Frontier had published anything about the shipped build.
**Updated:** 2026-12-09, between 16:55 and 17:05 UTC, after Frontier published the update notes of version 4.5.0.0 and the servers were back.
**Status: the game's rules are settled, the journal is not.** The update notes say what changed in the game. Frontier has published no journal documentation for the new build, so every statement about a journal key, a journal word or a game code still rests on community tools. Read "What to check again" at the end before acting on those.

**What this rests on:**

- Frontier's update notes of 4.5.0.0, "Elite Dangerous: Law & Disorder - Available Now", at `https://www.elitedangerous.com/news/updates/4-5-0-0`, read on 2026-12-09 at 16:55 UTC.
- `law-and-disorder-announced.md`: everything Frontier announced before release (three dev logs, the Copperhead post, forum posts), and a community project's journal schemas built from early-access journals.
- `law-and-disorder-data-formats.md`: the journal documentation, and what EDSY, EDDI, EDDiscovery, FDevIDs, EDDN, EDMarketConnector, coriolis and Spansh had changed by release morning.

The spot-check of all three is `verification/law-and-disorder.md`.

**Evidence labels used below**

| Label | Meaning |
|---|---|
| **SHIPPED** | Frontier's update notes of 4.5.0.0 say so. |
| **LIVE DATA** | Spansh's data, reported by players after the servers came back, shows it. |
| **ANNOUNCED** | Frontier said so before release, and the update notes do not repeat it. |
| **TOOLS** | Two or more community tools prepared for it before release, from early-access data. Not from Frontier. |
| **ONE SOURCE** | One community source says so. |
| **NOTHING** | No source says anything about it. That is not evidence of no change. |

## 1. The update in short

- Name and version: "Law & Disorder", 4.5.0.0, released 2026-12-09 (SHIPPED).
- Crime is reworked (SHIPPED). A crime first gives an unconfirmed bounty, which an authority's scan confirms and which is lost by leaving unscanned. There are six crime tiers, 0 (clean) to 5: tier 1 is fines alone, tiers 2 to 5 are bounties and fines. They are kept by faction, by Power and, for crimes against other players, by the Pilots' Federation.
- Notoriety belongs to a ship, no longer to the commander, and falls with time only under a squadron perk. "Hot modules do not exist", in the notes' own words; ships and their modules can be sold and transferred (SHIPPED).
- The Kill Warrant Scanner is removed from the game. One a player owned is taken away and paid for in credits (SHIPPED). Whether the journal writes a line for that is not said.
- Interstellar Factors is removed (SHIPPED). Bounties are handed in at an Administrative Contact, in station or fleet carrier services, whichever faction issued them, with no bonus for the system of issue. The player's own fines and bounties are cleared there for tiers 1 and 2, by going to prison for tier 3, and at a Record Cleaner for tiers 4 and 5.
- Record Cleaners are only in some systems of medium or high criminal security (SHIPPED).
- The government "Anarchy" is renamed "Criminal". There are seven security levels: high, medium, low, un-policed (the old "Anarchy" level, for uninhabited systems), and low, medium and high criminal (SHIPPED).
- Where a black market is depends on the system's security level and on criminal factions in it, by new rules (SHIPPED).
- One new ship, the Copperhead, a medium ship (SHIPPED). Six new modules (SHIPPED): Scanner Scrambler (utility), FSD Destabiliser Mine Launcher (small, medium and large hardpoint), Emissions Sink Stabiliser (optional internal, Copperhead only), Manifest Scan Neutraliser (utility, Copperhead only), and two the first research did not have, both Merc Gear: Rapid Plasma Accelerator (large hardpoint) and Super Low Emissions Powerplant (core internal).
- Between two commanders pledged to different Powers, in a system either Power controls, nothing is a crime (SHIPPED).
- NOTHING, in the notes or anywhere else, on: the journal's legal state words, `Status.json`, the bounty and combat bond voucher lines, whether a death still clears vouchers, materials, engineers, blueprints, pilot ranks, the Powerplay lines, the other side files. Of missions the notes say only that legal massacre and assassination missions were adjusted so that they cause no crime.

## 2. What does not break

Each of these was read in the code on 2026-12-09, at `d7cde75`. Nothing in the update notes changes any of it.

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

The cross-check of the tables against FDevIDs, coriolis-data and EDSY passed on 2026-12-09 at about 08:00 UTC and again at 17:00 UTC: neither FDevIDs nor coriolis-data had a new commit.

## 3. What needs a change

None of this is a plan. Each part says what it rests on and what is still missing.

### 3.0 What can be planned now, and what waits

- **Can be planned now**, on the update notes and Spansh's live data: the station services of `find_stations` with scenario S3 (3.4), the security levels of `find_systems` (3.3), and the texts whose rule the notes settle (3.5).
- **Waits for a journal of the new build**, which the owner's first session gives: `hot` (3.1), the legal state words, the voucher rules, and whether the game wrote a line when it took a Kill Warrant Scanner away (3.6).
- **Waits for a source to copy from and check against**: the module table's new rows (3.2, 3.7).

### 3.1 `hot` in `stored_modules` and `stored_ships` (the rule SHIPPED; the journal keys ONE SOURCE)

- The notes say hot modules no longer exist and notoriety is on the ship alone. The community schemas mark `Hot` as removed from `Loadout`, `StoredShips`, `StoredModules`, `ModuleStore`, `ModuleRetrieve` and `MassModuleStore`.
- Today: `journal/fleet.go` and the module lines read `Hot` as a field that may be absent. `stored_ships` shows `hot` only when the list gave it, so it would simply go absent. `stored_modules` shows `hot` as a plain true or false (`statetools/storedmodules.go`), with the words "taken from a ship while the player was wanted", so every module would read `hot: false` for a thing the game no longer has.
- For a module the change is settled: the field and its words go. For a ship it is not: a ship can now be notorious, the notes still speak of cleaning a "hot ship", and only one source says the journal dropped the key from the list of stored ships.
- Needed: a journal of the shipped build, for the keys of `StoredModules` and `StoredShips`.

### 3.2 The module table (the modules SHIPPED; the codes TOOLS)

- New codes, as EDSY and EDDI give them: `Hpt_ScanJammer`, `Hpt_ManifestScanNeutraliser`, `Hpt_FSDDestabiliserMineLauncher_Fixed_Small`, `_Medium` and `_Large`, `Int_SilentRunning_MkII_Size2_Class3`, and the Copperhead's armour, `MediumSmuggler01_Armour_Grade1`, `_Grade2`, `_Grade3`, `_Mirrored`, `_Reactive`. EDDI and EDSY differ in the case of one code; `gamedata.Normalize` sets case aside. EDSY still gave these on 2026-12-09 at 17:00 UTC.
- Each is a new kind of module, so each needs a group. One name holds `FSD`: the word `FSD` alone must go on meaning the frame shift drive, as it does beside Guardian FSD Booster.
- The names would be copied from EDDI, one of the three sources the project copies from; its `develop` branch has them. FDevIDs, which the cross-check compares the module table with, had no new commit since 2026-10-30, so new rows cannot be cross-checked until it catches up.
- The Kill Warrant Scanner's rows must stay: journal lines inside the look-back still name it, and the symbol check needs every module seen to be in the table. What changes is what the server says of it, now that the notes settle that it is gone: five rows of who works on what and six blueprint rows present it as a module one can engineer.
- Needed: FDevIDs' rows, or a journal that shows the codes.

### 3.3 The security levels of `find_systems` (SHIPPED, LIVE DATA)

- The server knows four levels: `anarchy`, `low`, `medium`, `high`. The game now has seven (section 1).
- Spansh's list of security values held, at 17:00 UTC, its four old names and three raw ones: `$GALAXY_MAP_SECURITY_low_criminal;` on 59 systems, `$GALAXY_MAP_SECURITY_medium_criminal;` on 31 and `$GALAXY_MAP_SECURITY_high_criminal;` on 25, where the morning's list had one such value on one system. It held no un-policed value: the old level is still named "Anarchy" there.
- Of the inhabited systems Spansh gives the government "Anarchy", 115 had a criminal security value and 8,230 still had the security "Anarchy". Every one of the 114 that were updated after 14:30 UTC had a criminal value, none "Anarchy". So an inhabited system leaves the `anarchy` level the first time a player visits it after the update, and its row then shows no security, because the adapter does not know the raw value.
- Spansh's list of governments still says "Anarchy" and has no "Criminal".
- To decide in a plan: three new levels mapped to the three raw values, and what `anarchy` is called and described as, now that it means no police. The risk to state: Spansh may yet give the raw values proper names, which a live test would have to catch.

### 3.4 The station services of `find_stations` (SHIPPED, LIVE DATA)

- The server knows 18 services, `interstellar_factors` among them, sent to Spansh as "Interstellar Factors Contact". The game no longer has it.
- Spansh's list of services still holds that name. Of the 5,375 ports updated in the 16.5 hours before the downtime, 2,284 listed it; of the 1,181 updated between 14:30 and 17:00 UTC, 14 did. A station's update time also moves with a message that carries no services, so the 14 need not be stations that still have the contact. Stations not visited since the update keep it in Spansh's data for as long as nobody docks there.
- So `find_stations` now offers a service that no longer exists, and a search for it returns stations where the contact is gone. That is wrong today, not in some days. The live scenario S3, the owner's question for the nearest Interstellar Factors to Deciat, does not fail: it goes on finding stale rows, each of which passes its check.
- Spansh's list also holds the raw value `UnderworldContact`, on 57 stations at 17:00 UTC, none of which lists Interstellar Factors. EDDI and EDDiscovery name it Record Cleaner. Of the 57, 46 have an Anarchy government and 11 another, and the notes put Record Cleaners only in some systems of medium or high criminal security; whether every station with the value has a Record Cleaner was not checked.
- The Administrative Contact, where bounties are now handed in, and the Syndicate Administrator have no name of their own in Spansh's list. Whether one of the existing names stands for them is not known.
- To decide in a plan: `interstellar_factors` leaves the closed list; what replaces scenario S3 and its question in `docs/acceptance-questions.md`, which is the owner's; and whether a record cleaner service is added now, on the tools' reading of `UnderworldContact`, or once Spansh names it.

### 3.5 The texts that state the game's rules

A wrong description is a defect, so every text below has to be read again against the shipped rules.

- `find_stations`: the `interstellar_factors` service (3.4). Settled: it is gone. `docs/features.md` names it too.
- `stored_modules`: "taken from a ship while the player was wanted" (3.1). Settled: no module is hot.
- `engineers`: what each engineer works on, where it names the Kill Warrant Scanner (3.2). Settled: the module is gone.
- `unclaimed_vouchers`: "A broker's cut is not taken off: a redemption through a broker pays less than the estimate." The broker was Interstellar Factors, which is gone, and a bounty can now be handed in at any Administrative Contact. Whether any cut is left, and whether the redemption line still carries one, is not said. So is whether a death still clears vouchers. Open until a journal shows a redemption.
- `commander_status` and `ship_cargo`: the words about the legal state. They say the game's documentation lists nine words. See 4.1: Frontier's own manual lists seven. The notes say nothing of the journal's words; the game now also has crime tiers, which the journal may or may not report. Open.
- `commander_status`: "The amount of a bounty or a fine on the player is not shown". Still true; the new events would make showing them possible.

### 3.6 The checks that may go red for a reason that is the update's

These are the alarms working as designed. They matter for any run whose validation reads the real journal folder or live Spansh after the owner has played the new build.

- `TestLiveSymbols`: a new module on a ship the owner flies or stores, or a new legal state word in `Status.json`.
- `TestReplayLoadout` and `TestReplayStoredModules`: the game took every Kill Warrant Scanner away (SHIPPED). If it wrote no line for one on a ship or in storage, the next loadout or list differs from what the server held. Until the next list of stored modules, which only an outfitting screen writes, `stored_modules` goes on showing a stored one.
- `TestCrossCheck`: once FDevIDs or coriolis-data add the update's rows. Not yet, at 17:00 UTC.
- `TestLiveScenarios`, scenario S3: not red, and that is the problem (3.4). All the live scenarios passed at about 09:25 UTC, before the servers were back, and were not run again after.

### 3.7 A new power plant (SHIPPED; no code yet)

- The Super Low Emissions Powerplant is a new core module. `ship_loadout` takes a ship's power capacity from the plant's engineering or, for a stock plant, from the stock power plant table, which has no row for it. A ship fitted with one would show its capacity as not known, unless the journal's loadout line gives it as engineering.
- No source read gave a game code for it or for the Rapid Plasma Accelerator: not EDSY, and not the reports of the first research.
- Needed: the codes and the stock capacity by class and rating, from a source the project copies from.

## 4. Two findings that do not depend on the update

### 4.1 "The game's documentation lists" nine legal state words: Frontier's manual lists seven

- Frontier's Journal Manual v38, the newest found on 2026-12-09 at 17:00 UTC, lists seven values for `LegalState`: Clean, IllegalCargo, Speeding, Wanted, Hostile, PassengerWanted, Warrant.
- The community mirror of the documentation (elite-journal.readthedocs.io, which calls itself version 37) lists those seven and adds Allied and Thargoid.
- The descriptions of `commander_status` and `ship_cargo`, `commander.AllLegalStateWords` and the decision of 2026-12-06 all say the game's documentation lists nine. That is true of the mirror, not of Frontier's manual. The game does write `Allied`: the owner's journal showed it.
- Both were read on 2026-12-09 (see the verification). The wording should be corrected when the legal state texts are next touched, which 3.5 will force anyway.

### 4.2 Spansh's "Anarchy" is mostly uninhabited systems

Spansh's security list gave counts on 2026-12-09, before the release: Anarchy 58,497,730 systems, Low 115,540, Medium 23,254, High 13,325. So the `anarchy` level already meant "no security", inhabited or not. The update makes that its only meaning in the game, under the name un-policed (3.3).

## 5. What the update opens up

Not needed for the server to keep working, and not decided by anyone:

- The journal now seems to say what the player is wanted for and by whom (`CommitCrime` with a list of jurisdictions, `CrimeConfirm`, `CrimeBountyPayoff`). A tool for the player's own fines and bounties was not possible from the journal before. The game itself now shows this, in the cockpit and in a wanted view of the galaxy map.
- A record cleaner service and the criminal security levels as search filters (3.3, 3.4). The galaxy map has filters for both, and for criminal commodity markets.

## 6. What to check again, and when

1. **Done on 2026-12-09 at 16:55 UTC:** Frontier's update notes. They settled the version, the Kill Warrant Scanner, Interstellar Factors, the security levels and hot modules, and said nothing of the journal.
2. **When the owner has played one session of the new build:** the journal checks, which print counts and game codes only. They show whether `Hot` is gone, whether a new module or legal state word appeared, and whether the replays still agree. A session that opens a station's outfitting and shipyard writes the two lists of stored things; one that hands in a bounty writes a redemption.
3. **Over the following days:** a journal manual v39 from Frontier (none at its usual address at 17:00 UTC); FDevIDs, coriolis-data, EDDN and EDMarketConnector (none had a new commit for the update); Spansh's lists of services, security levels, governments, ships and modules (no Copperhead and none of the new modules at 17:00 UTC, and the Kill Warrant Scanner still listed).
4. **Before any plan is written:** read the two reports again against 1 to 3. Several of their findings come from early-access data whose own maintainer calls it work in progress.
