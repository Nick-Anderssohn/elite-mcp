# Cycle 28: The Powerplay pledge, the politics of the current system, and reputation

**Promote:** yes — it adds two whole tools and four rows to a third, and leaves nothing half-built that a user can reach.

## Goal

The owner plays Powerplay every week and asked for three things the journal already holds (`docs/feature-requests.md`, P1, P2 and P5).

1. A new tool, `powerplay_status`: the Power the player is pledged to, their rank and merits, since when, the merits the next rank takes, the merits earned in the current weekly cycle and when the cycle ends.
2. A new tool, `current_system_politics`: the Powerplay state of the system the player is in, the Powers there and whether the controlling one is the player's, and each faction with its influence, state and the player's reputation with it.
3. `commander_ranks` gains the player's reputation with the four superpowers, as a number and a word.
4. The server instructions may be up to 3,600 characters, so that they can name the two tools.

The decisions are in `docs/decisions.md`, "Powerplay, the current system's politics and reputation: what is built" (2026-12-10).

## Read first

- `CLAUDE.md`, whole.
- `docs/decisions.md`, the entry named above. `docs/research/powerplay-and-reputation.md` and `docs/research/verification/powerplay-and-reputation.md`: what each key means, who says so, and what the journals of the build PC hold.
- `internal/commander/events.go`: `Located`, `Jumped`, `CarrierJumped`, `PowerplaySeen`, `PowerplayRankChanged`, `LoginListsArrived`. `state.go`: `Apply`, `login`, `located`, `placeIn`, `carrierJumped`, `reason`, `oldestStart`. `materials.go`: `powerplay`. `ranks.go`, whole: the model for a login's list and its view. `vouchers.go`: where the ledger counts from, and `AllCountsFromReasons`. `needs.go`: `Need`; `needVouchersSinceDeath`, a need that is never met when nothing is found, so that the walk goes on to its end; and `needShipAtPowerFile`, a need built for one call. `tracker.go`: `ask`, `question`, `Ranks`, and `Missions`, which takes the clock. `views.go`: `Known`, `Meta`, `Place`, `RanksView`.
- `internal/journal/decode.go`: the table and its four Powerplay rows. `events.go`: `decodeLocation`, `decodeFSDJump`, `decodeCarrierJump`, and the file's first comment. `missions.go`: `missionLists`, the model of a part read apart from its line. `lines.go`: `field`. `ranks.go`.
- `internal/journal/journaltest/events.go`: `Location`, `FSDJump`, `CarrierJump`. `powerplay.go`. The list `Every`.
- `internal/gamedata/version.go` and `removed.go`, with their tests: the model of a rule written in code with no table.
- `internal/statetools/ranks.go`, `status.go` (`shipOutput`, for a property that is absent in two ways), `vouchers.go` (`counts_from`), `envelope.go` (`part`), `statetools.go`. In its tests: `helpers_test.go` (`fakeTracker`), `status_test.go` (`descriptionRules`, `TestLargestAnswerFitsBudget`, `TestOnlyListedFieldsReachTheModel`), `ranks_test.go` (`ranksView`, `commanderRanksFields`), `envelope_test.go` (`stateTools`, `timePropertyWords`, `eventTimes`).
- `internal/app/app.go`: `instructions`. `app_test.go`: `maxInstructionsChars`, `TestInstructionsNameEveryTool`. `e2e_test.go`, `golden_test.go`. `rank_reward_e2e_test.go`, and `connectToJournals` in `helpers_test.go`: the model of a test through the reader on a fixed clock.
- `internal/scenarios/scenarios.go`: the comment on `Scenario.Check`, which says what a state scenario's check may assert; `RK1`, `UV1`, `rowsKeys`, `rowlessTools`. `journals_test.go`: `buildRanksFolder` and the table of builders. `livecheck.go`.
- `internal/livecheck/ranks_test.go` and `ranks_logic_test.go`: the model of a check of a login's line against what the server held. `symbols_test.go`, for a check that reads raw lines. `replay_materials_logic_test.go`.
- `cmd/elite-mcp/livestate_test.go`: `TestLiveStatePrintsNoValue`, `markedAnswer`, `brokenAnswers`. `process_test.go`: `askEveryScenarioOf` and the subtests that call it. `state_test.go`: `movedJournals`.

## Builds on

Cycles 1 to 27, merged. Written against `feat/searches` at `e3f06d1`. Nothing of this cycle is built. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What was measured

On 2026-12-10, from the journal files of the build PC, read-only, in two probes, and from the code. The owner played between the two, so the second holds more lines, a `PowerplayLeave` among them; the figures below are the second's unless a row says otherwise. Each probe printed key names, types, counts and the game's own state words only. `docs/research/verification/powerplay-and-reputation.md` has the detail.

| Fact | Value |
|---|---|
| `Powerplay` lines | 6, each with `Power`, `Rank`, `Merits`, `TimePledged`. Five are in a login, between `Location` and `Missions`; one is outside a login, after a jump. |
| Logins of a pledged commander | 6. Five have a `Powerplay` line. **One has none:** a second login in one run of the game, after a new pledge and before its ranking started. None of the 35 logins before the first pledge has one. |
| `PowerplayMerits`, `PowerplayRank`, `PowerplayJoin`, `PowerplayLeave` lines | 90, 4, 2 and 1. `PowerplayLeave` holds `Power` alone. No `PowerplayDefect`. |
| Leaving a Power and pledging to another | `PowerplayLeave`, then a `PowerplayRank` line of the new Power, then its `PowerplayJoin` |
| `TotalMerits` equals the total before plus `MeritsGained` | 88 of 89. The one that differs is the first line of the new Power, whose total starts again. |
| A `Powerplay` line's `Power`, `Rank` and `Merits` against the newest a line gave before it | equal, 6 of 6 each |
| The rank against the rule of contract 1.2 | equal on 5 `Powerplay` lines and 25 merits lines; below it on one `Powerplay` line and 65 merits lines, before ranking started for each pledge; never above |
| A rank of 0 | on the `PowerplayRank` line that came before each `PowerplayJoin` line, 2 of 2, and on the `Powerplay` line written before ranking started |
| The pledged Power's name on a place line | equal, character for character, to `ControllingPower` on 14 lines (first probe) |
| `Reputation` lines | 41 of 41 logins, each with all four keys, numbers within -100 to 100 |
| Place lines | 281 `FSDJump`, 44 `Location`, no `CarrierJump` |
| Place lines with a `PowerplayState` | 286. Words: `Unoccupied`, `Exploited`, `Fortified`, `Stronghold`. On an `Unoccupied` line, `Powers` holds exactly the Powers with conflict progress, 99 of 99. |
| Place lines with `Factions`, and with `Conflicts` | 300, and 84 |
| Names | each of 1,627 factions and 186 sides of a conflict has a `Name` that is a text and not empty |
| Longest lists on a place line | 8 factions; 7 Powers; 5 entries of conflict progress; 2 conflicts; 3 active, 2 pending and 2 recovering states of a faction |
| The game's text for the third happiness band | "Content". The manual and EDDI say "Discontented". |
| Server instructions | 2,997 characters, of a limit of under 3,000 |
| Largest `commander_ranks` answer | 6,755 of 70,000 characters |
| Stored journal folders whose builders write a Powerplay line | none |

## What changes

| Package | Change |
|---|---|
| `internal/gamedata` | Three rules in code: the weekly cycle, the merits of a rank, the reputation bands (contract 1). No table. |
| `internal/journal` | Seven lines decoded for what they hold; the politics of the three place lines, read apart from the place (contract 2). |
| `internal/journal/journaltest` | Builders for the new lines and keys; what a builder writes by default does not change (contract 2.8). |
| `internal/commander` | The pledge, the system's politics and the reputation: events, rules, views, two questions (contracts 3 to 6). `PowerplaySeen` goes. |
| `internal/statetools` | Two tools, and reputation in `commander_ranks` (contracts 7 to 9). |
| `internal/livecheck` | Two checks, each with its `Logic` test (contract 10). |
| `internal/scenarios`, `internal/app`, `cmd/elite-mcp` | Six scenarios, two stored folders, golden files, the instructions and their limit (contract 11). |
| Docs | `CLAUDE.md`, `README.md`, `docs/features.md`, `docs/acceptance-questions.md` (contract 11.6). |

No search tool changes. `internal/search`, `internal/spansh`, `internal/searchtools`, `internal/engineering`, `internal/match`, `internal/upstream`, `internal/toolkit`, `internal/config` and the import rules do not change. No existing stored journal folder changes. `gamedata.CheckedGameVersion` stays `4.5.0.0`.

## Contracts

These names are fixed, because parts of the cycle meet at them: the tool names `powerplay_status` and `current_system_politics`; every property name of contracts 7.1, 8.1 and 9.1; the `gamedata` names of contract 1; the events of contract 2.1; `commander.Pledge`, `PledgeView`, `SystemPolitics`, `PoliticsView`, `Reputation`, `Part` with `PartGiven`, `PartAbsent` and `PartUnreadable`, the four bounds of contract 4.3, and `Tracker.Pledge` and `Tracker.Politics`; the count lines of contract 10; the scenario ids and folder names of contract 11; and the test names of the acceptance criteria. Everything else is the implementer's. An implementer may change a contract when the code demands it, and then says what changed and why in the pull request.

**The decision (owner, 2026-12-10):** the server reads the Power, the rank and the merits of the Powerplay lines. This takes back cycle 23's rule that no key of those lines is read and that no event can hold the Power. <!-- PROTECTED -->

### 1. Three rules about the game, in `gamedata`

Each is a function in code, with a comment that says whose rule it is, where it was read and on what date. None is a table, and nothing is copied.

1. **The weekly cycle.** `PowerplayCycleStart(t time.Time) time.Time` returns the latest Thursday 07:00:00 UTC at or before `t`, in UTC, whatever zone `t` is in. `PowerplayCycleLength` is seven days. A cycle holds its start and not its end. The source is Frontier's notes: the cycle turns over on Thursdays, in the weekly maintenance, which starts at 07:00 UTC.
2. **The merits of a rank.** `PowerplayRankMerits(rank int) (merits int64, ok bool)` returns the total merits a rank takes: 0, 2,000, 5,000, 9,000 and 15,000 for ranks 1 to 5, and 15,000 + 8,000 × (rank − 5) above. `ok` is false for a rank below 1, and for one above 1,000,000, so that no sum overflows. `PowerplayRankOf(merits int64) int` returns the highest rank whose merits are at most `merits`, and 1 for anything below 2,000. The source is community sources that agree; Frontier has published none.
3. **The reputation bands.** `ReputationBand(v float64) (band string, ok bool)` returns `hostile` below -90, `unfriendly` from -90, `neutral` from -35, `cordial` from 4, `friendly` from 35 and `allied` from 90. `ok` is false below -100, above 100 and for a value that is not a number. `ReputationBands()` returns the six words, lowest first. The source is Frontier's journal manual, which gives each threshold to two bands; this rule gives it to the higher one.

### 2. The lines read, in `journal`

1. The decoder table gains or changes these rows:

   | Line | Event | What it holds, each optional |
   |---|---|---|
   | `Powerplay` | `commander.PledgeListed` | the Power, the rank, the merits, the seconds pledged |
   | `PowerplayJoin` | `PledgeJoined` | the Power |
   | `PowerplayLeave` | `PledgeLeft` | the Power |
   | `PowerplayDefect` | `PledgeDefected` | the Power left (`FromPower`) and the Power joined (`ToPower`) |
   | `PowerplayMerits` | `MeritsGained` | the Power, the merits gained, the total |
   | `PowerplayRank` | `PowerplayRankChanged` | the Power, the rank |
   | `Reputation` | `ReputationListed` | `Empire`, `Federation`, `Alliance`, `Independent` |

   `commander.PowerplaySeen` no longer exists. No other Powerplay line gets a row.
2. Each of the seven requires its time and nothing else. A key the line lacks, or whose value is not of its type, is not given. It never drops the line: today each of the four Powerplay lines decodes whatever it holds, and the materials rule of cycle 23 rests on that.
3. A rank is an `int`, merits and seconds are `int64`, a reputation is a `float64`.
4. `Location`, `FSDJump` and `CarrierJump` decode their place exactly as today: the same keys required, the same lines kept and dropped. Each event also carries the system's politics, read apart from the place, as `missionLists` reads its lists apart:
   - **texts of the system:** the allegiance (`SystemAllegiance`), the government and the security (the `_Localised` text, or the symbol when the line has no such text), and the controlling faction's name (`SystemFaction.Name`);
   - **the Powerplay part:** `PowerplayState`, `ControllingPower`, `Powers`, `PowerplayStateControlProgress`, `PowerplayStateReinforcement`, `PowerplayStateUndermining`, and `PowerplayConflictProgress` with each entry's `Power` and `ConflictProgress`;
   - **the factions:** of each entry of `Factions`, `Name`, `FactionState`, `Government`, `Influence`, `Allegiance`, `Happiness_Localised`, `MyReputation`, and the `State` of each entry of `ActiveStates`, `PendingStates` and `RecoveringStates`;
   - **the conflicts:** of each entry of `Conflicts`, `WarType`, `Status`, and of `Faction1` and `Faction2` the `Name`, `Stake` and `WonDays`.
5. Each of the three parts is one of `commander.PartGiven`, `PartAbsent` and `PartUnreadable`. A part is absent when the line lacks its key: `PowerplayState`, `Factions`, `Conflicts`. It is unreadable when a key of the part holds a value of the wrong type, when a faction or a side of a conflict has no `Name` key, or when a list is longer than its bound of contract 4.3. An unreadable part holds nothing. `PartAbsent` is the zero value of `Part`, so that a place event built with no politics is the event of a line with none of these keys, and no test that builds one today changes.
6. A text that is empty or only spaces is not given: the allegiance of an empty system, the status of a conflict, a stake, a happiness. A text of the system that is of the wrong type is not given. A name, of a faction, of a side of a conflict or of a Power, is kept as the line writes it.
7. **No problem of the politics drops the line or changes the place it decodes.** A control or conflict progress is any number the line holds: none is rejected for its size or its sign.
8. `journaltest` gains builders for `PowerplayLeave`, `PowerplayDefect` and `Reputation`, fields on the four Powerplay builders, and the politics on `Location`, `FSDJump` and `CarrierJump`. **A builder whose new fields are left at their zero value writes the line it writes today, byte for byte.** A second made-up Power stands beside `DefaultPower`. Every new builder is in `Every`.
9. The first comment of `internal/journal/events.go` says today that the faction lists are never decoded. It is corrected. No key that can name a pilot is read, as before, and none of a faction's `SquadronFaction`, `HomeSystem` or `HappiestSystem`.

### 3. The pledge, in `commander`

1. A commander's pledge is one of three: pledged, as the last line about it says; not pledged, because the last line about it says they left; or not pledged, because no line held says anything of a pledge. The first two hold the time of that line. It is not known only when no commander is.
2. **Lines that say the commander is pledged:** `PledgeListed`, `PledgeJoined`, `MeritsGained` and `PowerplayRankChanged`, each to the Power it names, and `PledgeDefected` to the Power joined. A line that gives no Power speaks of the Power held.
3. **A line of the Power held sets what it gives and keeps the rest.** A line of another Power, or with no pledge held, starts the pledge anew: what it does not give is not known. What each gives:
   - `PledgeListed`: the rank and the merits, each with the line's time, and the start of the pledge, which is the line's time less its seconds pledged. Seconds below zero, or above those of a hundred years, give no start;
   - `PledgeJoined`: the start of the pledge, its own time;
   - `MeritsGained`: the merits, from its total;
   - `PowerplayRankChanged`: the rank;
   - `PledgeDefected`: the start of the pledge, its own time.
4. `PledgeLeft` makes the commander not pledged, at its time, and nothing of the pledge is kept, the gains of rule 6 among them.
5. **A login says nothing of the pledge.** The game does not write a `Powerplay` line in every login of a pledged commander: one of the six measured has none. So no login ends a pledge, with the line or without it; only `PledgeLeft` does. **A commander of whom no line held says anything of a pledge is taken as not pledged,** and the view then says from when the journals were read, which is the start of the oldest journal file applied, and why they go no further back: the oldest journal file on the PC, or the look-back. The voucher ledger says where it counts from in the same way.
6. Every `MeritsGained` that gives a gain is kept, with its time, for as long as its pledge is held: `PledgeLeft`, and a line that starts the pledge anew, drop the gains kept before it. The merits of a cycle are the sum of the gains kept whose time is at or after the cycle's start.
7. `State.Pledge(now time.Time) Pledge` returns the view, and a replay reads it one event at a time. It holds:
   - whether the pledge is known, and when not, why, as every part of the state says it;
   - whether the commander is pledged; the time of the line that last said so, when a line did; and when none did, from when the journals were read and why, of rule 5;
   - the Power, the rank and the merits, each given only when a line gave it, the last two with the time of that line; and the start of the pledge;
   - the merits the next rank takes, `gamedata.PowerplayRankMerits` of the rank plus one, and the merits still missing, never below zero. Neither is given at rank 0, without a rank, or where the rule gives none; the second also needs the merits;
   - the cycle that holds `now`: its start and its end, from `gamedata`, whether pledged or not;
   - when pledged, the merits of that cycle, where the sum counts from and why. It counts from the cycle's start when the oldest journal file applied started at or before it. Otherwise it counts from the start of that file, for the reason the walk ended: the oldest journal file on the PC, or the look-back. The three reasons, the cycle's start among them, are a closed list that `commander` owns, as it owns `AllCountsFromReasons`; rule 5 uses the other two.
8. **The materials rule of cycle 23 does not change: it is neither widened nor narrowed.** <!-- PROTECTED: the owner's rule of 2026-12-06 for the materials replay --> So `PledgeListed`, `PledgeJoined` and `MeritsGained` each do to the materials what `PowerplaySeen` did, and `PowerplayRankChanged` what it did. `PledgeLeft` and `PledgeDefected` do nothing to them.
9. A line that leaves a key out keeps what an older line of the same pledge gave. The needs of contract 6 hold every line the answer rests on, so nothing it says of the pledge depends on what was asked before. The envelope's counts, and its warnings of dropped lines and unreadable files, are of the files held, as for every tool today.
10. **As built (added after the cycle, 2026-12-10, on the owner's word; not part of the plan the cycle read).** The cycle's review left eight nits, and all eight were fixed in one commit after the merge. Two of them change a rule above. A Power that is an empty text, or only spaces, names no Power: the reader still keeps it as the line writes it (contract 2, rule 6), and `commander` reads such a line as one that gives no Power, so it speaks of the Power held (rule 2) and can no longer end a pledge or leave an answer with an empty Power. And a `PledgeDefected` always starts the pledge anew, whatever was held: by rule 3 as first built, one that followed a pledge whose Power no line had named kept that pledge's rank, merits and gains. The game is not known to write either line. The other six change no rule: the view says why a rank that is given has no merits of the next rank (`Pledge.NextRankGap`), so the tool no longer judges it from the rank; `State.Politics` takes no time, and reads the pledge held; whether the walk ended at the look-back cap is judged in one place for the pledge and the vouchers; and three are tidying in `statetools` and `livecheck`.

### 4. The system's politics, in `commander`

1. `SystemPolitics` is what the last `Located`, `Jumped` or `CarrierJumped` applied for the commander gave, whole. Each such line replaces it, and no other line changes it. So it is of the system the place names, as of that line's time, which is not the place's `SeenAt`.
2. It holds the system's name, the time of that line, the texts of the system, each given or not, and the three parts with their `Part`.
3. `commander` owns four bounds: `MaxFactions`, 12; `MaxFactionStates`, 8, for each of a faction's three lists; `MaxPowers`, 16, for the Powers and for the entries of conflict progress; `MaxConflicts`, 8. A longer list makes its part unreadable (contract 2.5). No line read comes near them.
4. The factions are ordered by influence, highest first, and then as the line lists them. Every other list keeps the line's order. A faction controls the system when its name is the controlling faction's, compared as written.
5. `State.Politics(now time.Time) SystemPolitics` returns the view, with what the pledge adds, worked out here: the Power the commander is pledged to; whether it is the controlling Power; and whether it is one of the line's `Powers`. The two answers are given only when the commander is pledged to a known Power and the Powerplay part is given. Powers are compared as written. In a system no Power controls, the first is false. When the commander is pledged and no line gave the Power, the view says that the pledged Power is not known.
6. When no place line is held, the politics are not known, for the reason the place is not.

### 5. Reputation, in `commander`

1. A `ReputationListed` replaces what was held, whole, with its time. No other line changes it.
2. `AllSuperpowers()` is the closed list, in the order an answer shows them: `federation`, `empire`, `alliance`, `independent`.
3. `State.Reputation() Reputation` holds whether a list was read, its time, and one entry for each superpower: the number when the list gave it, and the band `gamedata.ReputationBand` gives the number.
4. `RanksView` gains the `Reputation`. The needs of `Tracker.Ranks` do not change: the game writes the list at every login.

### 6. The questions

1. `Tracker.Pledge(ctx) (PledgeView, error)` needs a login and two needs of its own, and reads no side file.
   - **The pledge and its figures.** It is met when the last line held that says anything of the commander's pledge says they left, or when the pledge held gives its Power, its rank, its merits and its start. With no such line in reach it is never met, so the walk goes on to the look-back cap or the oldest file, as the vouchers' walk does when no death is in reach.
   - **The journal files since the cycle began.** It is built for the call from the Tracker's clock, as `needShipAtPowerFile` is built for a call, and is met when the oldest file applied has a known start at or before the start of the cycle. A start that is not known does not meet it.

   The view's cycle is worked out from `Meta.TakenAt`. The need's reading of the clock is the earlier of the two, so across a turn-over the walk reaches at least as far back as the view needs.
2. `Tracker.Politics(ctx) (PoliticsView, error)` needs a login, a place and **the pledged Power**: met when the last line held that says anything of the pledge says the commander left, or when the pledge held gives its Power, and never met with no such line in reach. It reads no side file.
3. For a commander of whom no line says anything of a pledge, the first call of either question so reads every journal file inside the look-back, as the stored questions do. That is the price of saying "not pledged" from the same reading whatever was asked before.
4. `statetools.Tracker` gains both methods.

### 7. `powerplay_status`

1. It takes no argument. Its answer holds these properties, each left out when it has no value:

   | Property | What it is |
   |---|---|
   | `pledged` | true or false; left out and listed in `not_known` when not known |
   | `pledge_as_of` | the time of the line that last said so; left out when no line did |
   | `no_powerplay_line_since`, `no_powerplay_line_since_reason` | only when `pledged` is false and no line said so: the start of the oldest journal file read, and `oldest_journal` or `look_back_limit`. The schema text names the six lines that count, as contract 7.3 does |
   | `pledged_power` | the Power, as the game names it |
   | `rank`, `rank_as_of` | the rank, and the time of the line that gave it |
   | `merits`, `merits_as_of` | the total merits, and the time of the line that gave them |
   | `pledged_since` | the start of the pledge |
   | `next_rank_merits`, `merits_to_next_rank` | contract 3.7 |
   | `cycle_started`, `cycle_ends` | the cycle that holds the time of the call; in every answer |
   | `merits_this_cycle` | the sum of contract 3.7 |
   | `cycle_merits_counted_from`, `cycle_merits_counted_from_reason` | the time, and `cycle_start`, `oldest_journal` or `look_back_limit` |

   The envelope follows, as in every state answer.
2. When the commander is pledged, each of `pledged_power`, `rank`, `merits` and `pledged_since` that no line gave is listed in `not_known`, with what makes the game write it. So is `next_rank_merits` at rank 0, with why. When the commander is not pledged, none of them is in the answer or in `not_known`.
3. The description says, and a test holds each:
   - what the tool gives, that it reads the journal files and calls no outside service, and that the answer holds the Power the player is pledged to, with their rank and merits;
   - that `pledged` is false when the last line about the pledge says the player left their Power, or when no journal file the server read holds a line of the player that says anything of a pledge (`Powerplay`, `PowerplayJoin`, `PowerplayLeave`, `PowerplayDefect`, `PowerplayMerits` or `PowerplayRank`), and that `no_powerplay_line_since` then says how far back it read; and that the game does not write the pledge at every login, so the server holds a pledge until a line says the player left;
   - that the rank and the merits are the game's own, as of the last line that gave each;
   - that a rank of 0 is what the game writes before ranking starts for a newly pledged player, and that the answer then has no `next_rank_merits`;
   - the rule of contract 1.2 in numbers, that it is the community's and bundled with the server, and that Frontier has published none; and that `merits_to_next_rank` is 0 when the merits are there and the game has not written the new rank;
   - that the server takes the cycle to turn over on Thursdays at 07:00 UTC, when Frontier's weekly maintenance starts, a rule bundled with the server, and that Frontier gives no minute; that `merits_this_cycle` is the sum of the gains of the merits lines of the current pledge since the cycle's start, or since `cycle_merits_counted_from` when the journals read do not reach back that far, and an estimate; and that merits the game gives without writing a merits line are not in it: Frontier pays some during the maintenance, and no source says whether a line is written for them;
   - that the weekly assignments are not shown, because the journal does not hold them, and that what a rank unlocks is not shown;
   - that the Powerplay state of the system the player is in is in `current_system_politics`.

### 8. `current_system_politics`

1. It takes no argument. Its answer holds:

   | Property | What it is |
   |---|---|
   | `system`, `politics_as_of` | the system, and the time of the line the politics come from |
   | `allegiance`, `government`, `security`, `controlling_faction` | the texts of the system |
   | `powerplay` | an object: `state`, `controlling_power`, `powers`, `control_progress`, `reinforcement`, `undermining`, `conflict_progress` (each entry `power` and `progress`), `pledged_power`, `controlled_by_pledged_power`, `pledged_power_present` |
   | `factions` | a list: `name`, `influence`, `state`, `government`, `allegiance`, `happiness`, `reputation`, `controls_system`, `active_states`, `pending_states`, `recovering_states` |
   | `conflicts` | a list: `type`, `status`, and `faction_1` and `faction_2`, each with `name`, `stake` and `days_won` |

   The envelope follows.
2. **Three cases are told apart for each part.** Given: it is in the answer. Absent from the game's line: `powerplay` is left out, or the list is empty, and nothing is in `not_known`. Not known, or unreadable: the same, and the part is listed in `not_known` with why. An unreadable part's why says that the game's line holds it in a form this version of the server cannot read. This is the rule `shipOutput` follows for a ship's name. `powerplay.pledged_power` follows it too: it is left out when the player is not pledged, and listed in `not_known` when they are pledged and no line gave the Power.
3. Every word is the game's own, passed on unchanged: a Power, a faction, a state, a government, an allegiance, a happiness. Every number is the one the game wrote. A faction's `reputation` is a number with no word.
4. The description says, and a test holds each:
   - what the tool gives, that it reads the journal files and calls no outside service, and that the answer holds the player's reputation with each faction;
   - that the politics are what the game wrote in its last line that placed the player in the system, which it writes at a jump, at a login and after a death, so that they do not change in the answer while the player stays;
   - the three cases of contract 8.2 for `powerplay`, and that a system can have no Powerplay state;
   - that every word is the game's own, and that the Powerplay states seen are Unoccupied, Exploited, Fortified and Stronghold;
   - that `control_progress`, `reinforcement`, `undermining` and `conflict_progress` are passed on as the game wrote them, and what community tools take them to mean, said as their reading: the progress a fraction of the control points of the system's state, below 0 when the system is set to fall a state at the cycle's end and above 1 when set to rise, and a value in the thousands a negative number the game wrote wrongly; reinforcement and undermining the control points of the current cycle; a conflict progress a fraction of what taking the system needs, above 1 once passed; and that Frontier documents none of these;
   - that `controlled_by_pledged_power` and `pledged_power_present` are given only when the player is pledged, and that what the game does to a pledged player in another Power's system is not shown;
   - that `influence` is a fraction of 1, and that `reputation` is a number community tools read on a scale from -100 to 100, within which every value seen lies;
   - that other systems, the stations' owners, the system's economy and its signals are not shown, and that `find_systems` searches other systems.

### 9. `commander_ranks`

1. Its answer gains `reputation_as_of` and `reputation`: four rows in the order of contract 5.2, each with `superpower`, `value` and `standing`. The list is empty when no list was read, and `reputation` is then in `not_known`. A superpower the list left out has a row with no `value`, and `reputation.value` is in `not_known`, as a ladder a list left out is today.
2. The sentence "Reputation with the superpowers and with factions, and Powerplay, are not shown." goes. The description says instead: what `reputation` is, on a scale from -100 to 100, as of the last login; the six words with their thresholds, that they are from Frontier's journal manual, and that a number on a threshold is given the higher word; that the reputation with a faction is in `current_system_politics`, for the factions of the system the player is in; and that the Powerplay pledge is in `powerplay_status`.

### 10. Live checks

1. `TestLivePowerplay` replays the folder through `commander.State` and logs one line: `live powerplay: lines=%d cases=%d power_agreed=%d rank_agreed=%d merits_agreed=%d rank_above_rule=%d rank_below_rule=%d pledged_logins=%d logins_without_line=%d`.
   - `lines`: the `PledgeListed` events applied.
   - A case is such a line for a commander who was held as pledged to a known Power just before it. It agrees on the Power when the line's is the one held; on the rank, and on the merits, when both are given and equal.
   - Of the lines that give a rank and merits, `rank_above_rule` and `rank_below_rule` count those whose rank is above and below `gamedata.PowerplayRankOf` of the merits.
   - `pledged_logins` counts the logins that ended for a commander held as pledged when they began, and `logins_without_line` those of them with no `PledgeListed`. Both are reported: they are the evidence for rule 3.5.
   - **It passes when `power_agreed` equals `cases` and `rank_above_rule` is 0.** The other figures are reported and not asserted: the game can change a rank or the merits with no line, at the weekly maintenance and when ranking starts. It passes with no such line.
2. `TestLivePolitics` reads the folder and logs one line: `live politics: lines=%d powerplay=%d factions=%d conflicts=%d raw_powerplay=%d raw_factions=%d raw_conflicts=%d unreadable=%d`.
   - `lines`: the place events decoded. The next three: the events whose part is given. `unreadable`: the parts that could not be read.
   - The three raw figures are counted by the check itself from the raw lines of the same three kinds, in the files the reader read: the lines that hold the key `PowerplayState`, `Factions` and `Conflicts`.
   - **It passes when `unreadable` is 0 and each given figure equals its raw figure.** A decoder that reads nothing cannot pass it.
3. Each has a test named for it with `Logic` at the end, with no flag, on folders built with `journaltest` or on made-up counts, that shows it can fail.
4. Neither prints anything but its line. No new exception is made to what a live test may print.

### 11. Scenarios, golden files, instructions and docs

1. Two new stored folders, each written by a builder, with made-up values, a Power that does not exist in the game, and factions that are made up or well-known public ones:
   - `powerplay`: two files. In the older one, on Wednesday 2026-12-09, a pledged commander logs in, with a `Powerplay` line, and gains merits. In the newer one, on Thursday 2026-12-10 after 07:00 UTC, they log in **with no `Powerplay` line**, like the one login the game wrote without it, and with a `Reputation` line, in a system their own Power controls, with three or more factions, a pending state and a war, and gain merits twice. So the rank and the start of the pledge are found only by the walk into the older file; the newer file's merits lines give the Power and the merits. It is asked the same day. The rank is one the rule has a next rank for, and one reputation is exactly on a threshold.
   - `unoccupied`: a pledged commander logs in, with a `Powerplay` line, and jumps into a system no Power controls, whose `Powers` are two Powers with conflict progress, theirs among them.
2. Six scenarios:

   | Id | Tool | Question | Folder | Its check asserts |
   |---|---|---|---|---|
   | `PP1` | `powerplay_status` | Which Power am I pledged to, what is my rank, and how many merits until the next? | `powerplay` | the Power and the rank, of the older file's login; the merits, of the newer file's last merits line; `next_rank_merits` and `merits_to_next_rank` by the rule; `cycle_started` a Thursday at 07:00:00 UTC, and `cycle_ends` seven days after it; `cycle_merits_counted_from_reason` one of its three words |
   | `PP2` | `powerplay_status` | Am I pledged to a Power? | `ranks` | `pledged` false; no `pledged_power` and no `pledge_as_of`; `no_powerplay_line_since_reason` is `oldest_journal`; nothing about the pledge in `not_known` |
   | `PO1` | `current_system_politics` | Who controls this system, and is it my Power? | `powerplay` | the state and the controlling Power; `controlled_by_pledged_power` true; the factions by influence; the one that controls; the war |
   | `PO2` | `current_system_politics` | Which Powers are trying to take this system? | `unoccupied` | the state `Unoccupied`; no `controlling_power`; the two rows of `conflict_progress`; `controlled_by_pledged_power` false; `pledged_power_present` true |
   | `PO3` | `current_system_politics` | What are the politics here?, asked in a system whose line gives none | `commander` | no `powerplay`, empty `factions` and `conflicts`, and none of the three in `not_known` |
   | `RK2` | `commander_ranks` | How do I stand with the Federation and the Empire? | `powerplay` | the four rows in order, each number with its word, the one on a threshold with the higher word |

   **No `Check` asserts anything that depends on the day it is asked,** as the comment on `Scenario.Check` says. `TestProcess` asks each scenario of the program on the real clock, on a folder that `movedJournals` moved in time, which does not keep the weekday. That is why `PP1`'s check asserts the shape of the cycle, and not its dates or its sum: those are held on a fixed clock, by `PP1.json` and by `TestCycleMeritsThroughTheReader` (criterion 7).

   Each has a `LiveCheck` that asserts what holds of any real answer and carries no value. `markedAnswer` in `cmd/elite-mcp/livestate_test.go` is one answer that every `LiveCheck` must pass, and each check must fail on its broken answers in two ways or more; it gains what the six checks read. So no new top-level property shares its name with a property of another state tool that is of another kind: that is why the Power is `pledged_power`, since `power` is `ship_loadout`'s object.

   `TestProcess` gains the subtests `powerplay_status_answers` and `current_system_politics_answers`, and `commander_ranks_answers` asks `RK2` too. `askEveryScenarioOf` asks the scenarios of one folder, and these three tools' scenarios are on several. Each of the seven (`PP1`, `PP2`, `PO1`, `PO2`, `PO3`, `RK1`, `RK2`) is asked on its own folder, in a subtest named for its id.

   `docs/acceptance-questions.md` gains the six, in two new sections and one more row, and then holds 57.
3. Golden files: the schemas `powerplay_status.json` and `current_system_politics.json` are new; `commander_ranks.json` and `tool_list.json` change; the answers `PP1.json`, `PP2.json`, `PO1.json`, `PO2.json`, `PO3.json` and `RK2.json` are new; `RK1.json` changes, since its folder has no `Reputation` line and its answer says so. No other golden file changes.
4. `maxInstructionsChars` becomes 3,600. The instructions name the two tools' kinds of question, and the reputation with the superpowers among the words of `commander_ranks`; `TestInstructionsNameEveryTool` holds the words of each.
5. Both tools are read-only and not open-world, and each has its largest answer in `TestLargestAnswerFitsBudget`, built at the bounds of contract 4.3.
6. Docs: `CLAUDE.md` gains what this cycle changes in the package paragraphs, the two checks in the command of the journal checks and in the paragraph before it, and in "When the game updates", step 4, the three rules of `gamedata` and the sentences of the two tools that state them. The command names its thirteen checks in this order, which Validation step 19 looks for: `TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics)`. `README.md` and `docs/features.md` say what is built. In `docs/features.md`, the limit of `commander_ranks` that says reputation and Powerplay are not shown goes, and so do the four rows of "In the game's files, but in no plan yet" that this cycle builds.

## Rules and traps

- No test, rule or Validation step is weakened to get a pass.
- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system, station, Power, faction or real journal line, in code, fixtures, docs, commit messages or pull request text. The Power the owner is pledged to, their rank, their merits and their reputations are recorded nowhere, and must not be. A fixture names a Power that does not exist in the game. <!-- PROTECTED -->
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real journals,** but for the exceptions `CLAUDE.md` lists. This cycle adds none. <!-- PROTECTED -->
- **The journal checks read a folder the owner is still playing in.** If one fails on something this plan does not cover, report what it printed. Do not widen a rule, set a line aside or turn an asserted figure into a reported one to pass it.
- **The line that places the player must survive.** A search from the player's system and `commander_status` rest on the three place lines. A test shows that a place line whose every politics key is malformed decodes to the same place as the line without them, and the fuzz target of the decoder runs.
- **The log line of a call holds counts only,** as today: no Power, faction or system.
- **Stored folders.** The thirteen existing folders do not change, and `TestStoredJournalsMatchTheirBuilders` passes for them unchanged. `-update` is used only for the two new folders.
- **Time properties.** `TestEveryTimePropertySaysWhatWritesIt` reads every property whose name ends in `_as_of` or `_at`: each new one gets its words in `timePropertyWords`. A new property that is a time and is neither is named without those endings, as `pledged_since`, `cycle_started` and `cycle_ends` are.
- **Descriptions.** Each stays under 4,000 characters, opens with what the tool does and ends with the envelope's text and one example. The two new descriptions have much to say: if one does not fit, the meaning of a figure moves into that figure's schema text, and no statement of contract 7.3 or 8.4 is dropped.
- **Tests that fail on purpose,** found by reading, until their expectations follow this plan. Look for others before the first full test run.
  - `journal`: `TestDecodePowerplayLines` and the rows of `TestDecodeTable` for the four Powerplay lines, which expect `PowerplaySeen`; `TestEveryBuilderWritesALineItsDecoderReads`, until the new rows have builders. The rows of `TestDecodeTable` for the three place lines do not fail: their builders write no politics key today, and `PartAbsent` is the zero value.
  - `commander`: `TestRankRewardRule` and `TestEveryEventCarriesItsTime`, which name `PowerplaySeen`.
  - `livecheck`: none. `replay_materials_logic_test.go` names `PowerplaySeen` in a comment only, which Validation step 7 wants gone.
  - `statetools`: the test package stops compiling until `fakeTracker` has the two methods; then `TestDescriptionRules/commander_ranks`, which wants the sentence that goes; `TestCommanderRanksBuildsOutput`, whose `ranksView` holds no reputation while its subtests assert the exact `not_known`; `TestOnlyListedFieldsReachTheModel/commander_ranks`, whose list of fields lacks the new ones; `TestEveryStateDescriptionSharesTheEnvelopeSentence` and `TestEveryTimePropertySaysWhatWritesIt`, until their lists hold the new tools and properties.
  - `app`: `TestToolSchemasMatchGolden` for `commander_ranks` and `tool_list`; `TestScenarios/RK1`; `TestInstructionsNameEveryTool`; `TestToolAnnotations`, until its `stateTools` holds the two tools; `TestEveryQuestionHasAScenario` and `TestServerOffersExactlyTheQuestionedTools`, until the question file, the scenarios and the tools agree.
  - `cmd/elite-mcp`: `TestLiveStatePrintsNoValue`, until `markedAnswer` passes the six new checks.
- **Tests that must pass unchanged:** what `TestRankRewardRule`, `TestReplayMaterialsLogic` and `TestRankRewardThroughTheReader` assert of the materials, with only the event's name changed where they build one; every test of `internal/search`, `internal/spansh`, `internal/searchtools` and `internal/engineering`; the `Check` of `RK1`.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- The weekly assignments, which the journal does not hold; what a rank unlocks; and a Power's own standing in the galaxy.
- `PowerplayCollect`, `PowerplayDeliver` and the other Powerplay lines; Powerplay goods in `ship_cargo` (P6).
- Systems by Powerplay state relative to the pledge, rare goods, the player's role in a system and merit hunting (P3, P4, P7, P8), and the signals of the current system (request 7).
- The politics of any other system than the one the player is in, and any call to an outside service.
- A word for the reputation with a faction.
- A closed list of the Powers, of the Powerplay states or of the faction states, and a check of them. The game's word is passed on.
- The `Trend` of a pending or recovering state, the system's economies and population, and a faction's squadron keys.
- What the game does to a pledged player in another Power's system, and any change to what the tools say of the legal state.
- Raising `gamedata.CheckedGameVersion`.
- `docs/status.md` and the status lines of `docs/feature-requests.md`, which Claude updates after the run.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | The cycle starts on the latest Thursday 07:00 UTC, in any zone, and at the very second of a turn-over. | `TestPowerplayCycleStart` (`gamedata`, new) with the subtests `midweek`, `at_the_turn_over`, `a_second_before`, `another_zone` |
| 2 | The merits of a rank follow the rule, with no value below rank 1 or above the bound, and the rank of a merit count is its inverse. | `TestPowerplayRankMerits` (`gamedata`, new) with the subtests `first_five`, `above_five`, `rank_100`, `below_one`, `above_the_bound`, `rank_of_merits` |
| 3 | A reputation gets its band, a threshold the higher one, and nothing outside -100 to 100. | `TestReputationBand` (`gamedata`, new) with the subtests `each_band`, `thresholds`, `out_of_range` |
| 4 | The seven lines decode to their events with what they hold, each with its time alone, and a key of the wrong type is not given. | `TestDecodePowerplayLines` and `TestDecodeReputation` (`journal`, the second new); `TestDecodeTable`; `TestEveryBuilderWritesALineItsDecoderReads` |
| 5 | A place line gives its politics, each part given, absent or unreadable, and no politics key changes the place or drops the line. | `TestDecodePolitics` (`journal`, new) with the subtests `location`, `fsd_jump`, `carrier_jump`, `no_politics_keys`, `empty_texts`, `unreadable_powerplay`, `unreadable_factions`, `unreadable_conflicts`, `a_list_over_its_bound`, `a_faction_without_a_name`, `an_empty_name_is_kept`; `TestPoliticsNeverChangesThePlace` (`journal`, new) |
| 6 | The pledge follows contract 3. | `TestPledgeRules` (`commander`, new) with the subtests `login_line`, `a_login_without_a_line_keeps_the_pledge`, `no_line_is_not_pledged`, `rank_line_then_join`, `merits_line_sets_the_total`, `another_power_starts_anew`, `left`, `left_then_pledged_to_another`, `defected`, `a_line_with_no_power`, `seconds_pledged_out_of_range`, `not_known_before_a_login` |
| 7 | The merits of a cycle are the gains of the pledge held since the cycle's start, the view says where the sum counts from, and the walk finds the pledge and reaches the cycle's start. | `TestCycleMerits` (`commander`, new) with the subtests `gains_before_the_start_are_left_out`, `gains_of_another_power_are_left_out`, `gains_before_leaving_are_dropped`, `counts_from_the_cycle_start`, `counts_from_the_oldest_journal`; `TestPledgeNeedsTheCycle` (`commander`, new), on the `Tracker`; `TestPledgeWalksBack` (`commander`, new), on the `Tracker`, with the subtests `the_pledge_is_in_an_older_file`, `the_rank_is_in_an_older_file`, `no_line_reads_to_the_oldest_file`, `no_line_stops_at_the_look_back`, `politics_finds_the_pledged_power`, and `the_same_whatever_was_asked_before`, which compares the pledge and the pledged Power and not the envelope; `TestCycleMeritsThroughTheReader` (`app`, new), in process on the stored `powerplay` folder and a fixed clock, with the subtests `the_week_it_is_asked`, which gives the cycle from 2026-12-10T07:00:00Z to 2026-12-17T07:00:00Z, the newer file's gains alone and the reason `cycle_start`, and `the_week_after`, on a clock seven days later, which gives the next cycle and a sum of 0 |
| 8 | The next rank's merits and the merits missing follow the rule, with none at rank 0 and never below zero. | `TestNextRank` (`commander`, new) with the subtests `midway`, `merits_already_there`, `rank_zero`, `no_merits` |
| 9 | The materials rule is unchanged. | `TestRankRewardRule` (`commander`); `TestReplayMaterialsLogic` (`livecheck`); `TestRankRewardThroughTheReader` (`app`); `TestLeavingAPowerIsNoPowerplayLineForMaterials` (`commander`, new) |
| 10 | The politics are those of the last place line, replaced whole, with the factions ordered and what the pledge adds. | `TestPoliticsRules` (`commander`, new) with the subtests `replaced_by_a_jump`, `kept_through_other_lines`, `factions_by_influence`, `controlling_faction`, `controlled_by_the_pledged_power`, `another_power_controls`, `not_pledged`, `unoccupied`, `not_known_without_a_place` |
| 11 | The reputation is the last list's, with a band for each number. | `TestReputationRules` (`commander`, new) with the subtests `listed`, `a_key_left_out`, `replaced_by_the_next_login`, `not_known` |
| 12 | `powerplay_status` maps the view, in each of pledged, left, no line and not known, only its listed fields reach the model, and its description says each statement of contract 7.3. | `TestPowerplayStatusOutput` (`statetools`, new) with the subtests `pledged`, `left`, `no_line`, `not_known`, `rank_zero`, `a_part_no_line_gave`; `TestOnlyListedFieldsReachTheModel/powerplay_status`; `TestDescriptionRules/powerplay_status`; `TestPowerplayStatusTexts` (`statetools`, new) |
| 13 | `current_system_politics` maps the view, tells the three cases of each part apart, and its description says each statement of contract 8.4. | `TestSystemPoliticsOutput` (`statetools`, new) with the subtests `controlled`, `unoccupied`, `no_politics_in_the_line`, `unreadable_part`, `not_known`, `not_pledged`, `pledged_power_not_known`; `TestOnlyListedFieldsReachTheModel/current_system_politics`; `TestDescriptionRules/current_system_politics`; `TestSystemPoliticsTexts` (`statetools`, new) |
| 14 | `commander_ranks` shows the reputation, and its description says what contract 9.2 gives it. | `TestRanksShowReputation` (`statetools`, new) with the subtests `four_rows`, `a_superpower_left_out`, `not_known`; `TestCommanderRanksBuildsOutput`; `TestOnlyListedFieldsReachTheModel/commander_ranks`; `TestDescriptionRules/commander_ranks` |
| 15 | Every largest answer fits, every time property has its words, and both new descriptions end with the envelope's text. | `TestLargestAnswerFitsBudget/powerplay_status`, `/current_system_politics` and `/commander_ranks`; `TestEveryTimePropertySaysWhatWritesIt`; `TestEveryStateDescriptionSharesTheEnvelopeSentence` |
| 16 | Each live check can fail. | `TestLivePowerplayLogic` (`livecheck`, new) with the subtests `matching`, `another_power_fails`, `rank_above_rule_fails`, `rank_below_rule_is_reported`, `merits_differ_is_reported`, `first_line_is_no_case`, `a_login_without_a_line_is_reported`, `no_lines_passes`, `count_line`; `TestLivePoliticsLogic` (`livecheck`, new) with the subtests `matching`, `unreadable_part_fails`, `a_missed_part_fails`, `count_line` |
| 17 | On the owner's journals both live checks pass. | Validation step 15 |
| 18 | The six scenarios pass in process and through the built program, and the golden files are the ones contract 11.3 names. | `TestScenarios/PP1`, `/PP2`, `/PO1`, `/PO2`, `/PO3`, `/RK2` (`app`); `TestLiveChecks`, `TestStoredJournalsMatchTheirBuilders` (`scenarios`); Validation steps 11 and 13 |
| 19 | The instructions name both tools, stay under 3,600 characters, and the server offers exactly the tools the question file names. | `TestInstructionsRules`, `TestInstructionsNameEveryTool`, `TestServerOffersExactlyTheQuestionedTools`, `TestEveryQuestionHasAScenario`, `TestToolAnnotations` (`app`) |
| 20 | The built program answers the state questions on the owner's journals, printing no value. | Validation step 14; `TestLiveStatePrintsNoValue` (`cmd/elite-mcp`), with an answer of each new tool |
| 21 | The docs say what is built. | Validation step 19 |

A suggested split into parts, as a hint only: (a) `gamedata`: the three rules; (b) `journal` and `journaltest`: the decoders and the builders; (c) `commander`: the pledge, the politics, the reputation and the two questions; (d) `statetools`: the two tools and the reputation rows; (e) `livecheck`: the two checks; (f) `scenarios`, `app`, `cmd/elite-mcp` and the docs. Part (c) needs the names of (a) and (b); (d), (e) and (f) need (c)'s. Part (b) is where care is needed: the three place lines carry every search from the player's system.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network. This cycle changes nothing a search runs through, so the live tests against Spansh are not among the steps.
- Steps 14, 15 and 16 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real journals prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- Step 17 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/search internal/spansh internal/searchtools internal/engineering internal/match internal/upstream internal/toolkit internal/config internal/archtest/rules_test.go internal/gamedata/data internal/gamedata/version.go`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata/journals`. Every line it prints starts with `A`, and each names a path under `journals/powerplay/` or `journals/unoccupied/`; there is at least one line for each of the two.
7. Run `grep -rn "PowerplaySeen" internal cmd --include=*.go`. It prints nothing (`grep` exits 1 when it prints nothing, which is expected). Then run `grep -c "maxInstructionsChars = 3600" internal/app/app_test.go`. It prints `1`.
8. Run `go test ./internal/gamedata -count=1 -v -run '^(TestPowerplayCycleStart|TestPowerplayRankMerits|TestReputationBand|TestVersionAtLeast|TestNewerUpdateThanChecked|TestTableIntegrity)$'`. The output has a `--- PASS:` line for each of the six tests and for every subtest named in criteria 1, 2 and 3. There is no `--- FAIL` line.
9. Run `go test ./internal/journal ./internal/commander ./internal/livecheck -count=1 -v -run '^(TestDecodePowerplayLines|TestDecodeReputation|TestDecodePolitics|TestPoliticsNeverChangesThePlace|TestDecodeTable|TestEveryBuilderWritesALineItsDecoderReads|TestOnlyKnownEventsAreDecoded|TestChatAndSocialLinesHaveNoDecoder|TestPledgeRules|TestCycleMerits|TestPledgeNeedsTheCycle|TestPledgeWalksBack|TestNextRank|TestRankRewardRule|TestLeavingAPowerIsNoPowerplayLineForMaterials|TestPoliticsRules|TestReputationRules|TestEveryEventCarriesItsTime|TestReplayMaterialsLogic|TestLivePowerplayLogic|TestLivePoliticsLogic|TestLiveRanksLogic|TestLivePlaceLogic)$'`. The output has a `--- PASS:` line for each of the twenty-three tests and for every subtest named in criteria 5, 6, 7, 8, 10, 11 and 16, apart from those of `TestCycleMeritsThroughTheReader` in criterion 7, which step 11 runs. There is no `--- FAIL` line. Then run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
10. Run `go test ./internal/statetools -count=1 -v -run '^(TestPowerplayStatusOutput|TestPowerplayStatusTexts|TestSystemPoliticsOutput|TestSystemPoliticsTexts|TestRanksShowReputation|TestCommanderRanksBuildsOutput|TestOnlyListedFieldsReachTheModel|TestDescriptionRules|TestLargestAnswerFitsBudget|TestEveryTimePropertySaysWhatWritesIt|TestEveryStateDescriptionSharesTheEnvelopeSentence|TestWarningWording|TestSchemaComesFromDomain)$'`. The output has a `--- PASS:` line for each of the thirteen tests, for every subtest named in criteria 12, 13 and 14, and for `TestDescriptionRules/powerplay_status`, `TestDescriptionRules/current_system_politics`, `TestDescriptionRules/commander_ranks`, `TestLargestAnswerFitsBudget/powerplay_status`, `TestLargestAnswerFitsBudget/current_system_politics` and `TestLargestAnswerFitsBudget/commander_ranks`. There is no `--- FAIL` line. Record in the results the three lines `largest answer:` of those tools.
11. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestToolAnnotations|TestInstructionsRules|TestInstructionsNameEveryTool|TestInstructionsSayToPassOnARefresh|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestRankRewardThroughTheReader|TestCycleMeritsThroughTheReader|TestLogHoldsCountsAndNoJournalValue|TestChecks|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the eighteen tests, for `TestScenarios/PP1`, `/PP2`, `/PO1`, `/PO2`, `/PO3`, `/RK2` and `/RK1`, and for `TestCycleMeritsThroughTheReader/the_week_it_is_asked` and `/the_week_after`, and no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/tool_list.json`. It prints exactly four lines: `A` for `current_system_politics.json` and for `powerplay_status.json`, and `M` for `commander_ranks.json` and for `tool_list.json`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly seven lines: `A` for `PO1.json`, `PO2.json`, `PO3.json`, `PP1.json`, `PP2.json` and `RK2.json`, and `M` for `RK1.json`.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/statetools ./internal/toolkit ./internal/engineering ./internal/match`. Each of the seven lines reports coverage of 85.0% of statements or more.
13. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut|TestLiveFromCurrentSystemAsksEveryTool|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, and for the five other tests named. Under each of the two there is a `--- PASS:` line for `powerplay_status_answers/PP1`, `powerplay_status_answers/PP2`, `current_system_politics_answers/PO1`, `current_system_politics_answers/PO2`, `current_system_politics_answers/PO3`, `commander_ranks_answers/RK1` and `commander_ranks_answers/RK2`: fourteen lines in all. There is no `--- FAIL` line.
14. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the thirty state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `RK2`, `UV1`, `SS1`, `SM1`, `PP1`, `PP2`, `PO1` to `PO3`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
15. Run `go test ./internal/livecheck -count=1 -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the thirteen tests, no `--- SKIP` line and no `--- FAIL` line. The line that starts `live powerplay:` has `lines=` followed by a number of 1 or more, `power_agreed=` followed by the number that follows `cases=`, and `rank_above_rule=0`. The line that starts `live politics:` has `lines=` followed by a number above 100, `unreadable=0`, and after `powerplay=`, `factions=` and `conflicts=` the numbers that follow `raw_powerplay=`, `raw_factions=` and `raw_conflicts=`, each above 0. Record both lines in the results. Then run `go test ./internal/livecheck -count=1 -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules)$' -v -args -journal`. The output has a `--- PASS:` line for each of the five tests, no `--- SKIP` line and no `--- FAIL` line. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run `grep -c "powerplay_status" CLAUDE.md README.md docs/features.md docs/acceptance-questions.md`, then `grep -c "current_system_politics" CLAUDE.md README.md docs/features.md docs/acceptance-questions.md`. Each of the eight lines printed ends in a number of 1 or more. Then run `grep -c "PowerplayCycleStart" CLAUDE.md`, `grep -c "TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics)" CLAUDE.md` and `grep -c "ReputationBand" CLAUDE.md`. Each prints `1` or more. Then run `grep -c "no key of them is read" CLAUDE.md` and `grep -c "PowerplaySeen" CLAUDE.md`. Each prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -cE "^\| (PP1|PP2|PO1|PO2|PO3|RK2) \|" docs/acceptance-questions.md`. It prints `6`. Then run `grep -c "Reputation with the superpowers and with factions, Powerplay" docs/features.md`, and `grep -cE "^\| (Reputation with the superpowers|Reputation with minor factions|Powerplay pledge, rank and merits|Powerplay and faction state of the current system) \|" docs/features.md`. Each prints `0`.
