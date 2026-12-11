# Spot-check of the Powerplay and reputation research

**Date:** 2026-12-10.
**What this is:** a light check by Claude of the claims in `docs/research/powerplay-and-reputation.md` that the plan for the Powerplay cycle rests on, and a read-only probe of the journal files on the build PC for the same lines. It is not a second pass over the report. Each claim below was read at its source; the rest stand as the report labels them.

## Checked and confirmed

| Claim | How it was checked | Result |
|---|---|---|
| Frontier's notes for 4.1.0.1 say the Powerplay data of `Location` and `FSDJump` is written whether or not the commander is pledged, and that `PowerplayMerits` and `PowerplayRank` are logged | Fetched `elitedangerous.com/news/updates/4-1-0-1` and `4-1-0-2` and read their journal sections | Confirmed in both. `CarrierJump` is not named. |
| Frontier's Ascendancy notes (4.0.19.0) say the Powerplay tick stays on Thursdays | Fetched `4-0-19-0` | Confirmed. |
| Frontier's weekly maintenance starts at 07:00 UTC | Fetched `4-0-18-01` | Confirmed: it speaks of the usual Thursday maintenance, with downtime from 7AM UTC. It does not say when within the maintenance the cycle turns over. |
| Since 4.3.0.0 weekly merit bonuses are issued over the maintenance | Fetched `4-3-0-0` | Confirmed. |
| The manual gives six reputation bands: hostile to -90, unfriendly to -35, neutral to +4, cordial to +35, friendly to +90, allied to +100 | Read the startup page of the manual's mirror, `elite-journal.readthedocs.io/en/latest/Startup.html` | Confirmed, with each boundary in two bands. The manual v38 itself was not opened. |
| A public tracker's rank formula is 0, 2,000, 5,000, 9,000 and 15,000 merits for ranks 1 to 5, then 8,000 more for each rank, with rank 0 at no merits | Read `src/powerplay.rs` of `lrbalt/ed-parse-log` (MIT) | Confirmed. |

## Checked against the journal files of the build PC

Read-only, on 2026-12-10: 36 journal files, two of them of build 4.5.0.0. The probe printed key names, JSON types, counts and the game's own state words, and nothing else. No Power, faction, system, rank, merit count or control score was printed or is recorded here.

**The Powerplay lines**

| Fact | Count |
|---|---|
| `Powerplay` lines | 6. Keys on every one: `Power`, `Rank`, `Merits`, `TimePledged`, the last three whole numbers. No `Votes`. |
| `PowerplayJoin` | 1, with `Power` alone |
| `PowerplayMerits` | 50, each with `Power`, `MeritsGained` and `TotalMerits`, whole numbers; no gain below zero |
| `PowerplayRank` | 2, each with `Power` and `Rank` |
| `PowerplayCollect`, `PowerplayDeliver` | 1 each, with `Power`, `Type`, `Type_Localised`, `Count` |
| `PowerplayLeave`, `PowerplayDefect` and the other Powerplay lines | none |
| Login blocks, from `Commander` to `Missions` | 40. A `Powerplay` line is in 5: every login since the pledge, and none of the 35 before it. It lies between `Location` and `Missions` each time. |
| `Powerplay` lines outside a login block | 1, after a jump, in the session of the pledge |
| `TotalMerits` equals the total before plus `MeritsGained` | 49 of 49 |
| A `Powerplay` line's `Merits` equals the newest total a line gave before it | 6 of 6 |
| A `Powerplay` line's `Rank` equals the newest rank a line gave before it | 6 of 6 |
| One Power on every line, and one start of the pledge (the line's time less `TimePledged`) | yes |

**The rank against the community's rule.** At the five login lines the rank is the rule's rank for the line's merits. In the session of the pledge it was not: a `PowerplayRank` line came before the `PowerplayJoin` line; the rank then stayed below the rule's rank through 28 merits lines and one `Powerplay` line, and one `PowerplayRank` line then raised it to the rule's rank. The 22 merits lines since agree with the rule. That fits what the report found: ranking starts only when the Power's first assignments are done. No line's rank was above the rule's.

**The `Reputation` line.** 40 of 40 logins have one, after `Progress`. Each has all four keys, `Empire`, `Federation`, `Alliance` and `Independent`, as numbers with a fraction, none outside -100 to 100. `Commander` is the first line of every login block.

**The place lines.** 272 `FSDJump` and 43 `Location` lines; no `CarrierJump`.

| Fact | Count |
|---|---|
| Lines with `Powers` and `PowerplayState` | 276 of 315 |
| `PowerplayState` words | `Unoccupied` 96, `Exploited` 100, `Fortified` 26, `Stronghold` 54. No other word. |
| `ControllingPower`, `PowerplayStateControlProgress`, `PowerplayStateReinforcement`, `PowerplayStateUndermining` | on all 180 lines of the three controlled states, and on no other |
| `PowerplayConflictProgress` | on all 96 `Unoccupied` lines, and on no other: a list of 1 to 5 entries, each with `Power` and `ConflictProgress` |
| Powers named in `Powers` | 1 to 7. The controlling Power is always one of them, and so is every Power of the conflict list. |
| Control progress and conflict progress | numbers with a fraction; none below 0 or above 1 in these lines. The report says both can be. |
| Reinforcement and undermining | whole numbers |
| Lines with no Powerplay key | 39, of which 14 have `Factions`: a populated system can have no Powerplay state |
| `Factions` | on 290 lines, 3 to 8 entries |
| Keys of a faction | `Name`, `FactionState`, `Government`, `Influence`, `Allegiance`, `Happiness`, `MyReputation` on all 1,570 entries; `Happiness_Localised` on 1,563, the other 7 having an empty `Happiness`; `ActiveStates` on 400; `PendingStates` and `RecoveringStates` on 164 each. No `SquadronFaction`, `HomeSystem` or `HappiestSystem`. |
| A faction's state lists | active states hold `State` alone; pending and recovering hold `State` and a whole-number `Trend`. At most 3, 2 and 2 entries. |
| `Government` and `Allegiance` of a faction | English words. `Influence` is within 0 to 1 and `MyReputation` within -100 to 100 on every entry. |
| `SystemFaction` | `Name` on 290 lines, always one of the factions listed; `FactionState` on 153 |
| `Conflicts` | on 84 lines, 1 or 2 entries, each with `WarType`, `Status`, `Faction1` and `Faction2`; a side has `Name`, `Stake` and `WonDays` |
| `WarType` and `Status` words | `war`, `civilwar`, `election`; `active`, `pending`, and an empty text on 10 entries |
| `SystemAllegiance`, `SystemGovernment`, `SystemSecurity`, each economy, `Population` | on all 315 lines. The allegiance is empty on 25. Government, security and economy are symbols, each with a `_Localised` text. |
| Longest place line | 4,191 characters. Longest faction name: 45. |
| Build 4.5.0.0 | two `Location`, two `Powerplay` and two `Reputation` lines. No key on a place line that older builds lack. |

**One difference from the report.** The game's own text for `$Faction_HappinessBand3;` is "Content", on 11 entries. The manual and EDDI give "Discontented" for the third band. Bands 1 and 2 are "Elated" and "Happy", as the report says. Bands 4 and 5 were not seen.

## A second probe, later the same day

The owner played on after the first probe, so the folder held more lines: still 36 files, four of them of build 4.5.0.0. It was read-only, as before, and printed event names, key names, counts and positions only.

| Fact | Count |
|---|---|
| `PowerplayLeave` | 1, with `Power` alone |
| `PowerplayJoin`, `PowerplayRank`, `PowerplayMerits` | 2, 4 and 90, with the keys of the first probe |
| Leaving a Power and pledging to another | `PowerplayLeave`, then a `PowerplayRank` line that names the new Power, then its `PowerplayJoin` |
| `PowerplayRank` before `PowerplayJoin` | at both pledges |
| A rank of 0 | on the `PowerplayRank` line before each `PowerplayJoin`, 2 of 2, and on the one `Powerplay` line written before ranking started. No other line has it. |
| `TotalMerits` equals the total before plus `MeritsGained` | 88 of 89. The one that differs is the first merits line of the new Power: its total starts again. |
| The rank against the community's rule | equal on 5 of the 6 `Powerplay` lines and on 25 merits lines; below it on one `Powerplay` line and 65 merits lines, all before ranking started for the pledge they belong to; never above |
| Logins of a pledged commander | 6. Five have a `Powerplay` line, each the first login of a run of the game. **One has none:** a second login in the same journal file, after the new pledge and before its ranking started. |
| `TimePledged` | a whole number on all 6 `Powerplay` lines, none below zero |
| `Reputation` | 41 of 41 logins |
| Place lines | 281 `FSDJump`, 44 `Location`; `PowerplayState` on 286; `Factions` on 300; `Conflicts` on 84 |
| `Name` of a faction and of a side of a conflict | a text that is not empty on all 1,627 and all 186. A side's `Stake` is empty on 36. |
| An `Unoccupied` line's `Powers` | exactly the Powers of its conflict progress, 99 of 99 |

**What it changes.** The first probe's reading, that a login with no `Powerplay` line means the commander is not pledged, does not hold. These journals cannot say why the line was missing: that login was the only one that was not the first of a run of the game, and also the only one before ranking had started. So no rule is built on either reason. A login is taken to say nothing of the pledge, and only a `PowerplayLeave` line ends one.

## A third observation, after the cycle

The journal checks were run again late on 2026-12-10, after cycle 28 had merged and the owner had logged in once more: 37 files. `TestLivePowerplay` passed and printed `lines=7 cases=7 power_agreed=7 rank_agreed=7 merits_agreed=6`: on the newest `Powerplay` line the merits were not those the server held. Three more read-only probes followed, printing signs, counts and coarse gaps only.

| Fact | Finding |
|---|---|
| A login's `Powerplay` line against the last `TotalMerits` of the same Power before it | equal on 6 of 7; on the newest, the line's merits are **below** the last total |
| That line's merits | equal to the total of the merits line two lines before the newest one, so it is behind by exactly the last two gains |
| Those two merits lines | written within a minute of each other with no other line between them, 10 to 60 minutes before the game shut down; the login came 1 to 12 hours later |
| The line's rank | the rank of the pledge's newest rank line |
| Powerplay lines after that login | none yet |

**What it means.** These journals cannot say which figure is right: the login's line may be behind by two gains, or the two gains may not have been kept by the game. The next merits line of the pledge will tell, by the total it continues from. The server shows what the last line gave, here the login's lower total, with `merits_as_of`, as its description says; `merits_this_cycle` still holds the two gains. No rule is changed for it, and the live check does not assert the merits. It is one more reason that the merits of a cycle are an estimate.

## Not checked

- EDDI's, EDMC's and the other readers' code, which the report reads for the meaning of control progress, reinforcement, undermining and conflict progress.
- Frontier's Q&A, the forum snippets, the Steam threads and the FLC sheet.
- The manual v38 itself. The bands were read on the mirror of v37.
- Whether a merit bonus paid at the maintenance, or a care package opened there, writes a journal line. The journals read hold neither case knowingly.

## What this means

- **A faction's happiness is shown by the game's own text,** not by a table: the one table read disagrees with the game.
- **The rank rule is the community's, and these journals agree with it,** apart from the time before ranking starts. A tool can give the merits the next rank takes as a rule bundled with the server, and must say whose rule it is.
- **The cycle's turn-over is known to the hour, not the minute:** Thursday, in the maintenance that starts at 07:00 UTC. The game is down then, so no journal line can fall between the start of the maintenance and the turn-over.
- **A sum of the journal's merits lines is an estimate.** Frontier pays some merits at the maintenance, and no source says that a line is written for them. In these journals every total followed from the lines, but for the first line of a new Power in the second probe, whose total starts again.
- **A login of a commander who is not pledged writes no `Powerplay` line:** 35 of 35 here. The manual says the same. The report notes that readers disagree on when else the line is written. The second probe found that a login of a pledged commander can write none either, so a login without the line says nothing of the pledge.
