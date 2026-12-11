# Powerplay, the factions of a system, and reputation: what the documentation and the readers say

Research date: 2026-12-10. Every source below was fetched that day unless it is marked as a search snippet.

**What was asked.** What the outside world documents about three things a build cycle would read from the player's own journal files:

- **P1:** the `Powerplay` startup line and the Powerplay 2.0 lines (`PowerplayMerits`, `PowerplayRank`), and the game rules a `powerplay_status` tool would state: the weekly cycle, the merits each rank takes, what leaving a Power does.
- **P2:** the Powerplay keys and the minor factions on `Location`, `FSDJump` and `CarrierJump`.
- **P5:** the `Reputation` startup line and the bands that turn its numbers into words.

**What was read.**

- **Frontier:** the Journal Manual v38 (the newest; v39, v40 and v41 return 404); the update notes on elitedangerous.com from 4.0.18.01 (March 2024) to 4.5.0.0 (9 December 2026); the Powerplay 2.0 Q&A (26 September 2024); the Ascendancy page on Frontier's CMS; Frontier's Steam announcements, through Steam's public news API.
- **The community mirror** of the manual at readthedocs (version 37).
- **Readers, as source code:**
  - EDDI, `develop` at commit `de77658` (2026-12-09);
  - EDMarketConnector (EDMC), `develop` at commit `2d8d889` (2026-12-09);
  - EliteDangerousCore: only its last GitHub copy, `klightspeed/EliteDangerousCore` at commit `d06165a` (2020-06-11), which is older than Powerplay 2.0 (section 1);
  - EDDiscovery's GitHub repository, which now holds only translations, test data and the web site;
  - `pilotso11/ed-mcp` (reference only);
  - the EDDN `journal` schema and its README, branch `live`.
- **Read to check facts, never to copy:** `kayahr/ed-journal` (MIT, typed journal events), `lrbalt/ed-parse-log` (MIT), `Fumlop/EliteMeritTracker` (GPL-3.0), `aussig/BGS-Tally` (MIT), two Steam discussion threads, and the FLC guide sheet.

Facts are given with their source and its date. Wording is paraphrased; key names, symbols and numbers are as the source writes them. Nothing here was taken from a real journal line: the only example values are the manual's own made-up ones.

## 0. Summary

- **The manual is behind Powerplay 2.0.** Frontier's newest manual (v38, "up to update26 (May 2026)") still documents Powerplay 1. It has:
  - no `PowerplayMerits` and no `PowerplayRank`;
  - no `ControllingPower` and none of the progress keys;
  - only the old list of `PowerplayState` words.
  Frontier's update notes and the readers' code are the evidence for everything newer.
- **Since 4.1.0.1 (5 March 2025) the Powerplay keys are written for every player.** Frontier's notes for 4.1.0.1 and 4.1.0.2 say:
  - `Location` and `FSDJump` carry the Powerplay data whether or not the commander is pledged;
  - `PowerplayCollect`, `PowerplayDeliver`, `PowerplayMerits` and `PowerplayRank` are logged.
  The manual's condition "if the player is pledged" is out of date. `CarrierJump` is not named in those notes.
- **Powerplay 2.0 state words in the journal:** `Unoccupied`, `Exploited`, `Fortified`, `Stronghold`. EDDI also shows `Contested` and `Headquarters`, but it works those two out itself; they are not journal words.
- **Control progress is not bounded to 0..1.**
  - EDDI and a merit tracker read it as a fraction of the control points of the system's tier.
  - Below 0 means the system drops a tier at the end of the cycle; above 1 means it rises.
  - EDDI also corrects what it calls an overflow: a value above 4000 is, by EDDI's reading, a negative number written as an unsigned one.
- **Reputation:** four numbers from -100 to +100. The manual gives six bands, confirmed below. Readers treat every key as optional.
- **Weekly cycle:** Frontier says the Powerplay "tick" is on Thursdays, at the weekly maintenance. Frontier's own schedules put the start of that maintenance at 07:00 UTC, in winter and in British summer time. No Frontier source gives the minute the cycle turns over.
- **Ranks:** no Frontier source gives the merits per rank. Community sources and several trackers agree:
  - 0 merits for rank 1, 2,000 for rank 2, 5,000 for rank 3, 9,000 for rank 4, 15,000 for rank 5;
  - then 8,000 more for each further rank, so rank 100 at 775,000;
  - ranks go on past 100.
  Neither EDDI, nor EliteDangerousCore's readable copy, nor EDEngineer holds this table.
- **Leaving a Power** resets the player's progression: ranks and perks start again (Frontier). Merits no longer decay (Frontier). Whether `TimePledged` restarts is not documented.

## 1. Sources I could not read

- **forums.frontier.co.uk:** HTTP 403 to the fetch tool. A plain request got HTTP 202, a holding page. I stopped there. Facts from the forum below are **search snippets** only.
- **elite-dangerous.fandom.com:** HTTP 402. Its Powerplay page was not read.
- **EliteDangerousCore on Codeberg** (`codeberg.org/EDDiscovery/EliteDangerousCore`, which EDDiscovery's `.gitmodules` names): the raw file and API URLs return 404, and git asks for a sign-in. I stopped there. **So EliteDangerousCore's current code, including all of its Powerplay 2.0 handling, was not read.** The only GitHub copy, `klightspeed/EliteDangerousCore`, was last committed on 2020-06-11, before Powerplay 2.0.
- **inara.cz:** not fetched, because the project's rules keep Inara out of scope. Its Powerplay 2.0 guide (logbook entry 84502) appears below only as search snippets.

## 2. A1. The `Powerplay` startup line

| Key | Type | Unit or form | Optional? | Source |
|---|---|---|---|---|
| `Power` | string | the Power's English name, such as the manual's made-up "Edmund Mahon" | no | manual v38 §3.10; every reader |
| `Rank` | integer | the rank with the Power | no | manual; EDDI `PowerplayEvent.cs`; EDMC |
| `Merits` | integer | merits | no | same |
| `Votes` | integer | votes (Powerplay 1) | **yes: gone in Powerplay 2.0** | manual lists it. EDDI dropped it in 4.1.0 because Powerplay 2.0 has no votes (`ChangeLog.md`, 4.1.0; commit `56c9ae4`, 2024-11-01). `kayahr/ed-journal` and `lrbalt/ed-parse-log` type it optional. |
| `TimePledged` | integer | seconds | no | manual ("time in seconds") |

**When written.**

- **The manual (v38 and the v37 mirror):** at startup, if the player is pledged.
- **EDDI's event text:** written periodically while pledged.
- **An older EDDI code comment** (removed in commit `483d7dce9`, 2024-11-09): in Powerplay 1 the line was also written on changes of FSD state, so EDDI filtered out repeats. EDDI's commit message says Powerplay 2.0 no longer seems to need that filter.
- **This project's own probe** (`docs/feature-requests.md`) saw one such line after a jump.
- **Conclusion:** the line is written at a login, and not only then.

**Optional keys in readers.**

- **EDMC** reads every key with a default (`monitor.py`, around line 1869).
- **EDDI** reads each with a plain getter.
- **kayahr** requires `Power`, `Rank`, `Merits` and `TimePledged`.

**Powerplay 1 and 2 differ in meaning.** Ascendancy (update 4.0.19.0, 22 October 2024) unpledged every commander and reset all Powerplay ranks (Frontier's update notes and Q&A). A `Powerplay` line older than that date has the Powerplay 1 meaning:

- ranks 1 to 5;
- merits that decayed;
- `Votes`.

## 3. A2. `PowerplayJoin`, `PowerplayLeave`, `PowerplayDefect`

| Line | Keys | When written (manual v38 §9) | Since Powerplay 2.0 |
|---|---|---|---|
| `PowerplayJoin` | `Power` | when joining a Power | still decoded by EDDI and EDMC; this project has seen it |
| `PowerplayLeave` | `Power` | when leaving a Power | still decoded by EDDI |
| `PowerplayDefect` | `FromPower`, `ToPower` | when defecting from one Power to another | EDDI removed its event as obsolete in 4.1.0 (released 2025-03-10). Frontier removed "defection effects": leaving a Power only resets progression (Ascendancy notes). Whether the game still writes the line is **not found**. |

All keys are strings: the Power's English name. EDMC does nothing on `PowerplayLeave`: its Powerplay state stays as it was.

## 4. A3. `PowerplayMerits` and `PowerplayRank` (Powerplay 2.0)

Neither the manual nor the readthedocs mirror has these lines.

**When they began.**

- Frontier's notes for **4.1.0.1** (5 March 2025) list both lines among the journal additions.
- The notes for **4.1.0.2** (18 March 2025) repeat the list, saying the lines are now actually logged.
- EDDI's 4.1.0 notes (released 2025-03-10) still listed, as known issues, that no journal line gave the merit count or the rank during a session.
- EDDI added both events on 2025-03-23 (commits `f12679c`, `ce1bbc2`).
- EDMC added both in PR #2392 (opened 2025-03-29, merged 2025-04-01). Its PR #2372 (February 2025) had added the startup line's Powerplay values.

| Line | Key | Type | Meaning, per the readers | Sources |
|---|---|---|---|---|
| `PowerplayMerits` | `Power` | string | the pledged Power | EDDI `JournalMonitor.cs` line 1226; kayahr `PowerplayMerits.ts`; lrbalt `powerplay.rs` |
| | `MeritsGained` | integer | merits awarded by this event | same |
| | `TotalMerits` | integer | the running total of merits | same |
| `PowerplayRank` | `Power` | string | the pledged Power | EDDI line 1237; kayahr `PowerplayRank.ts` |
| | `Rank` | integer | the new rank | same |

`lrbalt/ed-parse-log` decodes both lines with a strict decoder that rejects unknown keys, and declares only these keys. I did not run its tests.

**Is `TotalMerits` the lifetime total with the current Power?**

- **No source says so in words.**
- EDDI describes it as the commander's total accumulated merits.
- EDMC stores `TotalMerits` in the same place as the startup line's `Merits` (`monitor.py`, around line 1876), so EDMC treats the two as the same quantity.
- A 2025 startup line in lrbalt's tests has a `Merits` that falls within the merit range its rank formula gives for that line's `Rank` (section 10). That fits a running total since pledging.
- Frontier says leaving a Power resets progression (section 12), and that merits no longer decay.
- So "total merits with the current Power, since pledging" is the likely meaning. It is an inference, not a documented fact.

**When each is written.**

- **`PowerplayMerits`:** when merits are awarded (EDDI's event text).
- **`PowerplayRank`:** when a new rank is awarded (EDDI).
- **Not found:**
  - whether every kind of merit award writes a line, in particular the weekly bonuses Frontier hands out during maintenance (section 9);
  - whether a `PowerplayRank` line is written on pledging.

## 5. A4. The other Powerplay lines

| Line | Still written under Powerplay 2.0? | Source |
|---|---|---|
| `PowerplayCollect` (`Power`, `Type`, `Count`) | **Yes, since 4.1.0.1/4.1.0.2** (March 2025). They were missing at the launch of Powerplay 2.0. Readers also see a `Type_Localised` key that the manual lacks. | Frontier notes 4.1.0.1 and 4.1.0.2; EDDI 4.1.0 known issues; lrbalt `powerplay.rs` test data; EDDI handles both |
| `PowerplayDeliver` (same keys) | Yes, as above | same |
| `PowerplaySalary` | Probably not: EDDI removed the event as obsolete in 4.1.0 | EDDI `ChangeLog.md` 4.1.0 |
| `PowerplayVote` | Probably not: Powerplay 2.0 removed the voting system. EDDI removed both vote events. | Ascendancy notes; EDDI 4.1.0 |
| `PowerplayVoucher` | Not found. EDDI's 4.1.0 notes say it was missing at launch, and that `RedeemVoucher` lacked faction data for bounties redeemed through the Power contact. EDDI still decodes it. | EDDI 4.1.0 known issues |
| `PowerplayFastTrack` | Probably not: EDDI removed the event as obsolete | EDDI 4.1.0 |

**New Powerplay 2.0 lines** that readers decode and the manual lacks: `RequestPowerMicroResources`, `DeliverPowerMicroResources` and `HoloscreenHacked` (EDDI `JournalMonitor.cs`; kayahr).

**Care packages leave no line.** EDDI's 4.1.0 notes list as a known issue that no journal line records what a Power care package held. That agrees with this project's own finding.

## 6. A5. The Powerplay keys on `Location`, `FSDJump` and `CarrierJump`

**What the manual says.** Manual v38 §4.8 and §4.12 give only `Powers` and `PowerplayState`, "if the player is pledged" and the system is involved in Powerplay. §11.1 says `CarrierJump` is like `FSDJump` and `Location`. Since 4.1.0.1 the keys are written whatever the pledge (section 4).

| Key | Type | Unit, meaning | When present | Sources |
|---|---|---|---|---|
| `Powers` | array of strings | Power names. **The manual** (Powerplay 1): the Powers contesting the system, or the controlling Power. **EDDI:** every Power within range to acquire the system; in a controlled system, the Powers other than the controlling one are trying to undermine it. | optional | manual; EDDI `EventParsing.cs` lines 400–474; EDDI `PowerplayState.cs` comments |
| `ControllingPower` | string | the Power that controls the system | only when a Power controls it. EDDI reads it as possibly absent. A merit tracker fills it in itself for an unoccupied system. | EDDI; kayahr (optional); Fumlop `system.py` |
| `PowerplayState` | string | the state word (table below) | optional | manual; kayahr `PowerState.ts`; EDDI |
| `PowerplayStateControlProgress` | number (float) | **EDDI:** progress towards or away from the system's level of control, as a fraction (EDDI multiplies by 100). Below 0 means the system drops a level at the end of the cycle; above 1 means it rises a level (if below Stronghold). | only in a controlled system | EDDI `ChangeLog.md` 4.1.2; EDDI `EventParsing.cs` |
| `PowerplayStateReinforcement` | integer | control points added by reinforcement **in the current cycle** (EDDI) | only in a controlled system | EDDI `ChangeLog.md` 4.1.2; `EventParsing.cs` line 473 |
| `PowerplayStateUndermining` | integer | control points taken by undermining **in the current cycle** (EDDI) | same | same, line 474 |
| `PowerplayConflictProgress` | array of objects `{Power: string, ConflictProgress: number}` | each Power's progress towards taking an unoccupied system, as a fraction of the threshold to take control. EDDI says a value above 1 (100%) is allowed and means the Power has passed that threshold. | only in an unoccupied system with Powers in reach | kayahr `ConflictProgress.ts`; EDDI `EventParsing.cs` comments; Fumlop |

**What control progress is a fraction of.**

- **EDDI's overflow correction** (`EventParsing.cs`; first added in commit `ee0c943`, 2025-03-29). EDDI calls it an overflow error. When the value is above 4000, EDDI subtracts 2^32 divided by a "scale" chosen by state:

  | State | Scale in EDDI's correction |
  |---|---|
  | `Exploited` | 350,000 |
  | `Fortified` | 650,000 |
  | `Stronghold` | 1,000,000 |
  | any other | 120,000 |

- **What that implies.** The game appears to write (control points ÷ the tier's control-point span) from an unsigned number, so a negative value arrives as a very large positive one.
- **The same spans elsewhere.** `Fumlop/EliteMeritTracker` uses the same three spans (350,000; 650,000; 1,000,000) as the maximum control points of each tier.
- **Status of these numbers:** this is the readers' inference, not Frontier's. Frontier documents none of these numbers.

**Can control progress be below 0 or above 1?** Yes, by EDDI's reading. A reader must not assume 0..1.

**EDDI reads `PowerplayConflictProgress` wrongly.** Its code tests for a map from Power to number. Its JSON decoder turns an array into a list (`Utilities/Deserializtion.cs`), so that test never succeeds, and EDDI ignores the key. This is my reading of the code; I did not run it. The other readers found all treat the key as an array of objects with `Power` and `ConflictProgress`: kayahr (`ConflictProgress.ts`), `Fumlop/EliteMeritTracker`, `MagicMau/EliteJournalReader`, `Xjph/ObservatoryCore` and `WarmedxMints/ODEliteTracker` (found by GitHub code search).

**What "Contested" means in EDDI.** EDDI calls an unoccupied system "Contested" when more than one Power has at least 30% progress. No Frontier source for the 30% was found.

### `PowerplayState` words

| Word | Era | Written by the journal? | Source |
|---|---|---|---|
| `InPrepareRadius`, `Prepared`, `Contested`, `Controlled`, `Turmoil`, `HomeSystem` | Powerplay 1 | yes, before Ascendancy | manual v38 §4.8 (its only list); kayahr `PowerState1` |
| `Exploited` | both | yes | manual; kayahr; EDDI |
| `Unoccupied`, `Fortified`, `Stronghold` | Powerplay 2.0 | yes | kayahr `PowerState2`; EDDI `PowerplayState.cs`; this project's journals saw all four 2.0 words. Not in the manual. |
| `Contested` (2.0 sense), `Headquarters` | — | **no**: EDDI derives them (`Contested` from the conflict progress, `Headquarters` from a Stronghold that is the Power's capital) | EDDI `EventParsing.cs` and `PowerplayState.cs` |

**Other notes on the words.**

- EDDI's 4.1.2 notes say EDDI renamed its own state "None" to "Unoccupied" to match the game's interface. Whether the journal ever wrote "None" for a state is **not found**.
- Frontier's Q&A says headquarters are immune at launch. No journal word for a headquarters was found.

## 7. A6. Factions and the system's own keys

Sources:

- the manual v38 §4.8 (parameters and its made-up example);
- EDDI `EventParsing.cs` lines 56–302 and its data definitions;
- kayahr `FSDJump.ts`, `Location.ts` and `CarrierJump.ts`, for optional keys;
- the EDDN journal README, for personal data.

| Key | Type | Optional? | Form of the value |
|---|---|---|---|
| `SystemFaction` | object `{Name, FactionState}` | optional (kayahr); `FactionState` inside may be absent (kayahr) | `Name` is plain text; `FactionState` is an English word |
| `SystemAllegiance` | string | present (kayahr), may be empty (the manual's carrier example) | English word: `Federation`, `Empire`, `Alliance`, `Independent`, `PilotsFederation`, `Thargoid`, `Guardian` (EDDI `Superpower.cs`), or empty |
| `SystemEconomy`, `SystemSecondEconomy` | string, with a `_Localised` twin | `SystemSecondEconomy` optional (kayahr) | symbol `$economy_<Name>;`, such as `$economy_Agri;` (EDDI `Economy.cs` lists 17) |
| `SystemGovernment` | string, with `_Localised` | present | symbol `$government_<Name>;` (EDDI `Government.cs`) |
| `SystemSecurity` | string, with `_Localised` | present | symbol. Values: `$SYSTEM_SECURITY_low;`, `$SYSTEM_SECURITY_medium;` and `$SYSTEM_SECURITY_high;`; the manual's example spells anarchy `$GAlAXY_MAP_INFO_state_anarchy;`, a lower-case "l" inside; EDDI has `$GALAXY_MAP_INFO_state_lawless;`; and since 4.5.0.0, `$GALAXY_MAP_SECURITY_{low,medium,high}_criminal;` (EDDI `SecurityLevel.cs`; see `law-and-disorder-data-formats.md`) |
| `Population` | integer | optional (kayahr). The manual lists it on `FSDJump` but not on `Location`; its examples show it on both. | number of people |
| `Factions` | array | optional (absent in an empty system) | one entry per minor faction, below |
| `Factions[].Name` | string | no | plain text |
| `Factions[].FactionState` | string | no | English word in CamelCase, such as `None`, `CivilWar` |
| `Factions[].Government` | string | no | **English word, not a symbol**, such as `Cooperative`. (EDDI, commit `8a19e42`, 2026-05-30: the list uses `Government`, the controlling faction `SystemGovernment`.) |
| `Factions[].Influence` | float | no | fraction from 0 to 1 (EDDI multiplies by 100) |
| `Factions[].Allegiance` | string | no | English word. It is in the manual's example but not in its parameter list. |
| `Factions[].Happiness` | string, with `Happiness_Localised` | optional (kayahr); EDDI also allows an empty string | symbol `$Faction_HappinessBand1;` to `$Faction_HappinessBand5;` |
| `Factions[].MyReputation` | float | optional (kayahr; EDDI reads it as optional) | the player's reputation with the faction. The manual lists the key with no description and no range. EDDI says it is "out of 100%", from -100 (hostile) to +100 (allied) (`Faction.cs`; a comment in `InaraResponder.cs`). |
| `Factions[].ActiveStates` | array of `{State}` | optional, absent when there are none | `State` is an English word. Per the manual, active states have no `Trend`. |
| `Factions[].PendingStates`, `Factions[].RecoveringStates` | arrays of `{State, Trend}` | optional | `Trend` is a number; the manual does not say what it means. **The manual and the mirror misspell the key as `RecovingStates`.** Readers read `RecoveringStates`. |
| `Factions[].SquadronFaction`, `HappiestSystem`, `HomeSystem` | bool | written only as `true`, only for the player's squadron faction (manual) | — |
| `Conflicts` | array | optional ("if any") | entries of `WarType`, `Status`, `Faction1` and `Faction2` |
| `Conflicts[].Faction1`/`Faction2` | object `{Name, Stake, WonDays}` | — | `Stake` is an asset's name or empty; EDDI also reads a `Stake_Localised` first (commit `04872bb`, 2025-10-12). `WonDays` is an integer. |

**Personal data.** EDDN's journal README counts these as personal and strips them before sending: `MyReputation`, `SquadronFaction`, `HappiestSystem` and `HomeSystem` in each faction, and `Wanted`.

**Happiness symbols and their English names** (manual v38 §4.8 gives the five words; EDDI `DataDefinitions/Properties/Happiness.resx` maps the symbols):

| Symbol | English |
|---|---|
| `$Faction_HappinessBand1;` | Elated |
| `$Faction_HappinessBand2;` | Happy |
| `$Faction_HappinessBand3;` | Discontented |
| `$Faction_HappinessBand4;` | Unhappy |
| `$Faction_HappinessBand5;` | Despondent |

**`FactionState` words.**

- **The manual** gives no list, only examples.
- **EDDI's list** (`DataDefinitions/FactionState.cs`) has 33 words:
  - `None`, `Boom`, `Bust`, `CivilLiberty`, `CivilUnrest`, `CivilWar`, `Election`, `Expansion`, `Famine`, `Investment`, `Lockdown`, `Outbreak`, `Retreat`, `War`;
  - from April 2019: `Drought`, `Incursion`, `PirateAttack`;
  - from January 2020: `Blight`, `ColdWar`, `Colonisation`, `HistoricEvent`, `InfrastructureFailure`, `NaturalDisaster`, `PublicHoliday`, `Revolution`, `TechnologicalLeap`, `Terrorism`, `TradeWar`;
  - from May 2023: `Thargoid_Probing`, `Thargoid_Harvest`, `Thargoid_Controlled`, `Thargoid_Stronghold`, `Thargoid_Recovery`.
- **How EDDI reads them.** It reads the words without regard to case, and keeps a word it does not know.

**`WarType` and `Status`.**

- **The manual** gives no list, only its example (`war`, `active`).
- **`WarType`:** readers use lower-case `war`, `civilwar` and `election`. Sources: EDDI parses it as a faction state, without regard to case; BGS-Tally `activity.py` maps the three words.
- **`Status`:** readers see `active` and `pending`; BGS-Tally keeps only `active`. **No documented list was found.**

## 8. A7. The `Reputation` startup line

**When written.** At startup, after `Rank` and `Progress` (manual v38 §3.13). EDMC's code notes that in Odyssey these lines come **before** `LoadGame` (`monitor.py`, around line 633).

**Keys.** `Empire`, `Federation`, `Independent`, `Alliance`. Each is a float on a scale from -100 to +100 (manual). The v38 section has no example line.

**Optional.** Every reader treats the keys as optional:

- EDDI defaults a missing key to 0 (`CommanderReputationEvent.cs`);
- the 2020 EliteDangerousCore reads each as nullable (`JournalReputation.cs`);
- kayahr types all four optional;
- EDMC copies whatever keys are there.

In public test journals on GitHub (a code search, 55 lines), most lines carry all four keys. Two older ones (2018 and 2020) lack one key each. **Whether the game leaves out a key whose value is zero is not documented.**

**Bands.** From the manual v38 §3.13. The v37 mirror and kayahr's type comment give the same numbers.

| Reputation | Word |
|---|---|
| -100 to -90 | hostile |
| -90 to -35 | unfriendly |
| -35 to +4 | neutral |
| +4 to +35 | cordial |
| +35 to +90 | friendly |
| +90 to +100 | allied |

The numbers in the brief are confirmed exactly.

- **Shared boundaries.** The manual gives each boundary to both bands, for example -90 ends hostile and starts unfriendly. It does not say which band a value exactly on a boundary belongs to.
- **Who uses the band words.** The manual gives the bands for the superpowers only. EDDI uses "hostile" and "allied" for minor factions too, in a comment. EDDiscovery's translation file has the six words Hostile, Unfriendly, Neutral, Cordial, Friendly and Allied, but its thresholds are in code on Codeberg, unread.

## 9. B1. The weekly Powerplay cycle

| Question | Finding | Source, kind, date | How sure |
|---|---|---|---|
| Day | **Thursday.** The Powerplay "tick" still occurs on Thursdays under Powerplay 2.0. | Frontier, Ascendancy update notes 4.0.19.0, 22 October 2024 (https://www.elitedangerous.com/news/updates/4-0-19-0; also https://cms.zaonce.net/en-GB/node/6066) | high |
| Tied to the weekly maintenance | **Yes.** Frontier issues weekly Powerplay merit bonuses "over the maintenance period" (4.3.0.0, 2 December 2025). Unclaimed care packages are opened on the maintenance after 30 days (4.2.2.0, 11 November 2025). A Frontier statement quoted in a search snippet said the cycles end during the weekly maintenance on Thursday mornings at 07.00 UTC; it is from the Powerplay 1 era and could not be read in full. | Frontier update notes; forum search snippet | high that it is the Thursday maintenance; medium on the minute |
| Time | The weekly maintenance **starts at 07:00 UTC**. Frontier's notes for 18.01 (7 March 2024, GMT) put "the usual Thursday maintenance" downtime at 7AM UTC. Releases in British summer time were also scheduled from 07:00 UTC: 18.02 (10 April 2024) from 08:00 BST, and Vanguards (19 August 2025) from 8AM BST/7AM UTC. A 2015 Steam post (not staff) gives Thursday 7am GMT. **No source gives the exact moment within the maintenance when the cycle turns over.** | Frontier update notes 4-0-18-01, 4-0-18-02, 4-2-0-0; Steam thread 535152276584377342 (2015) | medium |
| Fixed UTC or moving with daylight saving | **Fixed at 07:00 UTC, by the evidence:** in summer Frontier writes 08:00 BST, which is 07:00 UTC. No source says it in words. | as above | medium |
| Same as the BGS tick | **No, separate.** The background simulation ticks daily. Frontier's Odyssey Update 5 notes speak of the end of each day's faction simulation tick. Community posts describe that daily tick as drifting through the day. | Frontier Steam announcement, 2021-07-01 (https://steamstore-a.akamaihd.net/news/externalpost/steam_community_announcements/4032392655088312893); forum snippet | high |
| Changed by Powerplay 2.0 or later | **No change found.** Ascendancy kept Thursday. Every update note from 4.0.19.01 to 4.5.0.0 on elitedangerous.com was searched for Powerplay, merits, ranks, the tick, the cycle and the journal; none moves the cycle. | Frontier update notes | high for "no change announced" |

**A design point.** Merit bonuses paid during the maintenance (4.3.0.0, at first only around one region) and care packages opened at the maintenance (4.2.2.0) are gains that happen while the player is offline. Whether either writes a journal line is **not found** (sections 4 and 11).

## 10. B2. Powerplay 2.0 ranks and merits

**No Frontier source gives the merits per rank.** In its 19.01 notes (21 November 2024), Frontier said it would look into much reducing the time and effort to increase ranks. So the numbers at launch may differ from today's. No later note states new numbers.

**The community's table.** Every community source found agrees, and all of them date from January 2025 or later:

| Rank | Merits needed (total) |
|---|---|
| 1 | 0 |
| 2 | 2,000 |
| 3 | 5,000 |
| 4 | 9,000 |
| 5 | 15,000 |
| 6 and up | 15,000 + 8,000 × (rank − 5), such as 39,000 for rank 8 and 775,000 for rank 100 |
| 101 | 783,000 (FLC lists this row as "100+") |

**Who gives it:**

- **A Steam discussion** (thread 592887423803896219), post of 26 January 2025, not by staff.
- **The FLC guide sheet** (https://flcsheets.azurewebsites.net/Guide/Returning). It has a table of ranks 1 to 100 and a "100+" row, with each rank's reward. Its footer reads © 2024 FLC; no licence is given.
- **Tracker code:**
  - `lrbalt/ed-parse-log` (MIT), `src/powerplay.rs` lines 89–97, commit `89a05d7`;
  - `halfklrrex/anti-piracy-network` (MIT);
  - `CaptMikeDK/Elite-Dangerous` (no licence);
  - `Faber38/CMDRHelper` (GPL-3.0).
- **The Inara guide**, as a search snippet only.

**Rank 0.**

- lrbalt maps rank 0 to 0 merits.
- Frontier's 19.02 notes (28 November 2024) say the initial Powerplay 2.0 assignments must be done to enable ranking.
- The Steam thread says the rank catches up with the merits once those are done.
- So a pledged player can sit at rank 0 or 1 with merits above 2,000.

**Counted from lifetime merits?**

- The community says the rank follows the merits earned with the Power, once the initial assignments are done (Steam, January 2025).
- One reader's test data fits this (section 4).
- No Frontier source says so.

**A top rank?**

- Rewards end at rank 100 (FLC sheet; Inara snippet).
- Ranks go on past 100: FLC's "100+" row; a forum snippet about players far above rank 100; lrbalt's formula continues.
- The Inara snippet says a player gets 5 weekly assignments, and 10 after rank 100. Unverified.
- **No Frontier source states a cap.**

**Changed by any update up to 4.5.0.0?**

- No update note from 4.0.19.01 to 4.5.0.0 states new rank thresholds.
- 19.01's intent to cut rank effort is the only sign of a change, and no numbers came with it.
- 4.5.0.0 (Law & Disorder) changes crime and jurisdiction for Powers, not ranks or merits.

**Is the journal's `Rank` the number the game shows?** **Not found** in any source. EDDI's event text calls it the new rank awarded, and every tracker treats it as the in-game rank.

## 11. B3. What a rank unlocks: who holds a table

| Source | What it holds | Licence | Kind |
|---|---|---|---|
| FLC guide sheet, https://flcsheets.azurewebsites.net/Guide/Returning | ranks 1–100 and "100+", with merits, perk steps, care packages and module unlocks | none stated; © 2024 FLC | community guide |
| Inara guide, logbook 84502 | a rank table and reward notes (search snippets only) | not checked; out of scope by project rule | community guide |
| elite-dangerous.fandom.com, Powerplay page | probably a table; not read (HTTP 402) | not checked | community wiki |
| EDDI, EliteDangerousCore (readable copy), EDEngineer | **none** | — | — |

**Has the table changed between updates?**

- **Ascendancy** (4.0.19.0, 22 October 2024): every Power offers every Powerplay module, in a different order per Power.
- **19.01** (21 November 2024): Frontier said it would much reduce the effort to earn early modules.
- **4.2.2.0** (11 November 2025) changed care packages:
  - Odyssey materials only for Odyssey players;
  - materials over a cap, or that do not fit the on-foot locker, become credits, at a stated rate per grade;
  - packages expire after 30 days and are opened automatically at the next maintenance.
- **4.4.2.0** (20 October 2026) fixed Powerplay modules not unlocking at the required rank.
- **Conclusion:** at least the care packages changed after launch. **Whether the rank-by-rank table changed is not found.**

## 12. B4. Leaving or defecting

- **Frontier.** Leaving a Power now only resets the player's progression (Ascendancy notes, "Defection effects" removed). The Q&A (26 September 2024) says the player loses all perks and starts the loyalty ranks again, and that switching Powers costs nothing else.
- **Merit decay.** "Merit degradation" was removed in Powerplay 2.0 (Ascendancy notes). Merits do not decay while pledged.
- **Merits on leaving.** Not stated in words. "Resets your progression" and "start your loyalty ranks from the beginning" suggest the merit total with the Power also starts again. Not confirmed.
- **Modules.** At the change to Powerplay 2.0, players kept modules they had bought (Q&A). Whether modules unlocked by rank stay after leaving is **not found**.
- **Whether `TimePledged` restarts** on leaving and joining: **not found**.

## 13. C. What EDDI, EliteDangerousCore and EDEngineer hold

| Table a plan might bundle | EDDI (Apache-2.0) | EliteDangerousCore (Apache-2.0) | EDEngineer (MIT) |
|---|---|---|---|
| Merits per Powerplay rank | **no** (searched the tree and the code) | **unknown**: the current code is on Codeberg, unread. The GitHub copy (`klightspeed`, `d06165a`, 2020-06-11) predates Powerplay 2.0 and has none. | **no**: last commit 2024-03-22, before Powerplay 2.0. Its code has no Powerplay. |
| Reputation bands (numbers to words) | **no** numbers or band words in code | **unknown** (Codeberg). The 2020 copy's `JournalReputation.cs` has none. EDDiscovery's own translation file (not EliteDangerousCore) has the six words without numbers. | no |
| Happiness symbols to English | **yes**: https://github.com/EDCD/EDDI/blob/de776580b53626443171ba830505ca3ffc5048b4/DataDefinitions/Properties/Happiness.resx (from line 100) and `DataDefinitions/Happiness.cs` | unknown | no |
| Faction state words | **yes**: https://github.com/EDCD/EDDI/blob/de776580b53626443171ba830505ca3ffc5048b4/DataDefinitions/FactionState.cs | unknown | no |
| Powerplay state words | **yes**, including EDDI's derived ones: https://github.com/EDCD/EDDI/blob/de776580b53626443171ba830505ca3ffc5048b4/DataDefinitions/PowerplayState.cs and `DataDefinitions/Properties/PowerplayState.resx` | unknown | no |
| The twelve Powers, their superpower and capital | **yes**: https://github.com/EDCD/EDDI/blob/de776580b53626443171ba830505ca3ffc5048b4/DataDefinitions/Power.cs | unknown | no |
| Control-point spans by tier (inferred) | in code, as the overflow correction: https://github.com/EDCD/EDDI/blob/de776580b53626443171ba830505ca3ffc5048b4/Events/EventParsing.cs#L400-L474 | unknown | no |

**Licence check.** EDDI's licence file is `LICENSE.md`, Apache 2.0, at that commit. GitHub's licence field shows "NOASSERTION" for the repository.

**Where else the two key tables live.**

- **The reputation bands** are in Frontier's Journal Manual itself (§3.13). They are a short list of game facts. Whether to state them from the manual is the owner's decision, since the manual is not one of the three sources the project copies from.
- **The rank thresholds** are only in community sources: Steam, FLC, MIT and GPL trackers, and Inara.

## 14. Not found, and not sure

**Not found:**

1. **Frontier documentation of the Powerplay 2.0 journal lines and keys.** The manual v38 lacks `PowerplayMerits`, `PowerplayRank`, `ControllingPower` and the four progress keys, and the Powerplay 2.0 state words. Their types and meanings come from readers' code.
2. **The exact moment the weekly cycle turns over** within the Thursday maintenance.
3. **A Frontier statement that the 07:00 UTC start holds in British summer time.** It is inferred from summer schedules written as 08:00 BST.
4. **Merits per rank from Frontier**, and whether they changed after 21 November 2024. Every source of the table is community.
5. **A rank cap.** Rewards end at 100; ranks continue; no Frontier source.
6. **Whether the journal's `Rank` equals the rank the game shows.**
7. **Whether `TotalMerits` is the merits with the current Power since pledging.** Inferred, not stated.
8. **Whether every merit award writes a `PowerplayMerits` line**, in particular the weekly bonuses paid during maintenance (4.3.0.0).
9. **Whether care packages opened automatically at the maintenance (4.2.2.0) write any line.** EDDI says opening a care package writes none.
10. **Whether `TimePledged` restarts** on leaving and rejoining, and **whether merits reset** on leaving (only "progression" is said to reset).
11. **Whether the game still writes `PowerplayDefect`, `PowerplaySalary`, `PowerplayVote`, `PowerplayVoucher` and `PowerplayFastTrack`.** EDDI calls four of them obsolete.
12. **Whether `CarrierJump` also carries the Powerplay keys for an unpledged player.** Frontier's 4.1.0.1 note names only `Location` and `FSDJump`.
13. **What `Trend` in pending and recovering states means.**
14. **A documented list of `Conflicts[].Status` words.**
15. **Whether the game leaves a `Reputation` key out when it is zero.** Some public lines lack one key.
16. **Whether the journal ever writes `None` as a `PowerplayState`.**
17. **A Frontier source for EDDI's "Contested" rule** (more than one Power at 30% or more) and for the control-point spans (350,000, 650,000, 1,000,000).
18. **Whether, after 4.5.0.0's rename of Anarchy to Criminal,** a faction's `Government` word in the `Factions` list changes. EDDI says only the display name changes.

**Sources that disagree, or readers that differ from the documentation:**

1. **When the `Powerplay` line is written.** The manual says at startup. EDDI's text says periodically, and an older EDDI comment says it was also written on FSD state changes. This project saw one after a jump.
2. **Whether the Powerplay keys need a pledge.** The manual says "if the player is pledged". Frontier's 4.1.0.1/4.1.0.2 notes say regardless of pledge.
3. **What `Powers` lists.** The manual: the Powers contesting the system, or the controlling Power. EDDI: every Power in range to acquire the system, and in a controlled system the Powers trying to undermine it.
4. **The spelling of the recovering states key.** The manual and its mirror spell it `RecovingStates`. Every reader reads `RecoveringStates`.
5. **The order of the startup lines.** The manual puts `Reputation` after `Rank` and `Progress`. EDMC notes that in Odyssey `Rank`, `Progress` and `Reputation` all come before `LoadGame`. The two agree on the first point; the second matters for keying a line by commander.
6. **The shape of `PowerplayConflictProgress`.** EDDI's code expects a map. Every other reader, and the data EDDN carries, has an array. EDDI's reading is a bug by my reading of its code.
7. **The range of control progress.** EDDI corrects values above 4000 as overflowed negatives. The merit tracker treats values outside -10..10 as raw control points. Neither is documented by Frontier.
8. **The security symbol for anarchy.** The manual's example spells it `$GAlAXY_MAP_INFO_state_anarchy;`. EDDI lists `$GALAXY_MAP_INFO_state_lawless;` as the unpoliced symbol. Both may occur.
9. **Reputation band boundaries.** The manual gives each boundary value to two bands.
