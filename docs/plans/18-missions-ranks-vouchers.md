# Cycle 18: Missions, ranks and vouchers — `missions`, `commander_ranks`, `unclaimed_vouchers`

**Promote:** yes — three more complete tools; the fifteen earlier tools keep their behaviour, their schemas and their answers.

## Goal

Claude can answer "which missions do I have, where do they send me, and which expires first?", "what are my ranks, and how far am I to the next combat rank?" and "how much do I have in unclaimed bounties and combat bonds, and with which factions?".

The three are alike in one way: the game writes a list at login and single lines afterwards, and the answer is the list with the lines applied. They differ in how far back the journal must be read. A mission's details are written once, when it is accepted, which can be in an older file. Ranks come whole with every login. Unclaimed vouchers are in no list at all: the server adds up the awards and takes off the redemptions, and calls the result an estimate.

The cycle also bundles one small table: the names of the pilot ranks. The journal gives a rank as a number.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 4, 5.3 (the walk back), 5.4 ("Engineers, missions, ranks and vouchers", rows two to five), 10 and 11.
- `docs/decisions.md`: "Milestone 2: two decisions before the plan" (what a state tool may return) and "The reference tables: seven decisions" (decisions 1 and 2).
- `docs/research/journal-files.md`: the mission, rank and voucher rows of section 3, and section 4.2.
- `docs/research/ed-mcp-journal-handling.md`, section 11.
- `docs/research/live-game-test.md`, section 3: what a login's mission list holds.
- The code this cycle builds on: `internal/commander` (the needs and the walk back; the place the player is at; the state exported for a replay), `internal/journal` (the decode table; the event the `Missions` line already gives), `internal/gamedata` (the pattern of a table), `internal/statetools`, `internal/scenarios`, `internal/livecheck` (`TestLivePlace` and `TestLiveEngineers` are the models for the two checks this cycle adds).

## Builds on

Everything merged through cycle 17. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers fifteen tools and `docs/acceptance-questions.md` holds forty-three questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/gamedata` | One table: the names of the pilot ranks, by ladder and number. |
| `internal/commander` | Missions, ranks and the voucher ledger: three parts of the state, three questions, three needs, new warning kinds. |
| `internal/journal` | Decoder rows for the mission, rank and voucher lines. |
| `internal/journal/journaltest` | Builders for the new lines. |
| `internal/statetools` | The tools `missions`, `commander_ranks` and `unclaimed_vouchers`. |
| `internal/scenarios` | Scenarios MI1, RK1 and UV1, with three hand-built folders. |
| `internal/app` | The server instructions name the three tools. Tests and golden files. |
| `internal/livecheck` | Two checks against the real journals, of ranks and of missions; the rank subtests of the symbol check and of the cross-check. |
| `cmd/elite-mcp` | Tests only. |
| `NOTICE` | The EDDI credit also names the rank names. |
| `docs/acceptance-questions.md` | Sections `missions` (MI1), `commander_ranks` (RK1) and `unclaimed_vouchers` (UV1). |
| `docs/features.md` | The status rows for missions, ranks and unclaimed vouchers say "Built"; sections for the three tools. |
| `README.md` | The tool list gains the three tools. |
| `CLAUDE.md` | The line for `gamedata` names the new table; the commands section names the new live checks. |

No new package and no new import, so the `archtest` table does not change.

## Contracts

No later cycle is written against this one. The contracts here are the rules of state and what the tools promise the model.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/gamedata`: the rank names

It follows the pattern cycle 13 set. One row for each rank of each of the eight ladders, about 110 rows: the ladder, the number the journal writes, and the English name.

| Ladder | Journal key | Seeded from EDDI, `DataDefinitions/` |
|---|---|---|
| `combat` | `Combat` | `CombatRating.cs` |
| `trade` | `Trade` | `TradeRating.cs` |
| `exploration` | `Explore` | `ExplorationRating.cs` |
| `mercenary` | `Soldier` | `MercenaryRating.cs` |
| `exobiologist` | `Exobiologist` | `ExobiologistRating.cs` |
| `cqc` | `CQC` | `CQCRating.cs` |
| `federation` | `Federation` | `FederationRating.cs` |
| `empire` | `Empire` | `EmpireRating.cs` |

- Read EDDI at the commit the earlier tables used, or a newer one; the English names are in its `Properties` resource files. The manifest records the commit.
- **Names only.** No other fact about a rank is bundled.
- **Two points are settled by hand, and the manifest lists both.** The five ranks above Elite are `Elite I` to `Elite V`, as the game shows them and FDevIDs writes them; EDDI writes `Elite 1` to `Elite 5`. And EDDI holds the Empire's names in a male and a female form (`EmpireRatingsMale`, `EmpireRatingsFemale`): the table has the male form, as FDevIDs has, because the journal does not say which the game shows the player. Everywhere else the table keeps EDDI's name.
- A number the table does not hold is shown as the number, with a warning.

```go
// RankName returns the English name of a rank. ladder is one of the
// eight names above.
func RankName(ladder string, number int) (name string, ok bool)

// TopRank returns the highest number the table holds for a ladder.
func TopRank(ladder string) (number int, ok bool)
```

- **`commander` owns the list of ladders,** because its events name them and `journal` may not import `gamedata`. A test in `commander` checks that every ladder has names in the table.
- **Cross-check:** against the six rank files of FDevIDs (`combatrank.csv`, `TradeRank.csv`, `ExplorationRank.csv`, `FederationRank.csv`, `EmpireRank.csv` and `CQCRank.csv`, under `https://raw.githubusercontent.com/EDCD/FDevIDs/master/`; columns `number` and `name`). For every number there, the table has it, and the name agrees when both are compared without spaces, hyphens and capitals: FDevIDs writes `MostlyHarmless` and `Semi Professional`. On 2026-12-05 two names still differed after that: `Explorer` for EDDI's `Trailblazer`, and `Lt Commander` for `Lieutenant Commander`. The table keeps EDDI's, and the manifest lists both differences as accepted. FDevIDs has no file for the mercenary and exobiologist ladders; those two are not compared, and the log line says how many ladders were.

### `internal/journal` and `internal/commander`: new lines

| Journal line | Event | Fields kept |
|---|---|---|
| `Missions` | the cycle 11 event that ends a login, extended | for each of `Active`, `Failed` and `Complete`: `MissionID`, `Name`, `Expires` |
| `MissionAccepted` | `MissionAccepted` | `MissionID`, `Name`, `LocalisedName`, `Faction`, `DestinationSystem`, `DestinationStation`, `DestinationSettlement`, `Expiry`, `Reward`, `Commodity`, `Commodity_Localised`, `Count`, `KillCount`, `TargetType`, `TargetType_Localised`, `TargetFaction`, `Wing` |
| `MissionCompleted` | `MissionEnded`, as completed, beside the cycle 14 event for its materials | `MissionID` |
| `MissionFailed` | `MissionEnded`, as failed | `MissionID` |
| `MissionAbandoned` | `MissionEnded`, as abandoned | `MissionID` |
| `MissionRedirected` | `MissionRedirected` | `MissionID`, `NewDestinationSystem`, `NewDestinationStation` |
| `CargoDepot` | `MissionCargoMoved` | `MissionID`, `ItemsCollected`, `ItemsDelivered`, `TotalItemsToDeliver` |
| `Rank` | `RanksListed` | the eight keys of the table above |
| `Progress` | `RankProgressListed` | the same eight keys, each a percentage |
| `Promotion` | `Promoted` | whichever of the eight keys the line has |
| `Bounty` | `VoucherAwarded`, as a bounty | each of `Rewards`: `Faction` and `Reward`; or, in the line's other shape, `Faction` and `Reward` |
| `FactionKillBond` | `VoucherAwarded`, as a combat bond | `AwardingFaction`, `Reward` |
| `CapShipBond` | `VoucherAwarded`, as a combat bond | `AwardingFaction`, `Reward` |
| `RedeemVoucher` | `VouchersRedeemed` | `Type`, `Amount`, `BrokerPercentage`, and each of `Factions`: `Faction` and `Amount`; or, in the line's other shape, `Faction` |

- **No field that can hold a pilot's name is decoded:** not `Target` or `PilotName` on a bounty, not `Target` on a mission, not the killer's name on a death. A test puts a marker in each and finds it in no event. <!-- PROTECTED -->
- `Expires` in the login's list is seconds left when the list was written. `Expiry` on an acceptance is a time.
- The build PC holds no `MissionFailed`, no `CapShipBond`, and no bounty in its other shape. Their key names come from the journal manual.
- `RedeemVoucher` has a `Factions` list for bounties and a single `Faction` for combat bonds. A faction's name can be empty in either: on the build PC four redemptions of ten name no faction for part of what they paid.
- The `Died` event of cycle 11 gets no new field. It now also clears the vouchers.

### `internal/commander`: missions

```go
func (t *Tracker) Missions(ctx context.Context) (MissionsView, error)
```

Two new needs:

| Need | Found when |
|---|---|
| the mission list | a login's mission list is held for the current commander |
| the acceptance of each listed mission | every mission the newest list held names as active or complete has its acceptance held |

When the second is not met at the end of the walk, each mission still lacking its acceptance is a **stub**: its id, name and expiry from the list, and the reason its details are missing, which is one of the reasons of cycle 12.

The rules. Each is a row of `docs/plan-milestone-2.md`, section 5.4.

- **A mission's details come from its acceptance.** An acceptance adds the mission with every field kept, and with its **origin**: the system and the station the player was in when the line was written, from the place the state holds.
- A completion, a failure or an abandonment removes the mission.
- **A redirect sets the destination, and the status, each time.** Redirected to its origin, the mission is ready to hand in. Redirected anywhere else, it is active. <!-- PROTECTED -->
- **The login's list is the game's own word on what is still open.** A mission held that the list does not name is dropped. A mission it names as complete is ready to hand in; one it names as failed is failed. A mission it names that is not held is added as a stub. A mission that is held keeps its details. <!-- PROTECTED -->
- A stub's expiry is the time of the list plus its `Expires`. An `Expires` of 0 means no expiry is known.
- **A mission past its expiry is shown as expired,** whatever its status was, because the game fails a mission at its expiry before the journal says so. The clock is the one the `Tracker` was given. <!-- PROTECTED -->
- `MissionCargoMoved` sets how many units are collected and delivered, and of how many.
- The statuses, a closed list in `commander`: `active`, `ready_to_hand_in`, `failed`, `expired`.
- The view lists at most `MaxMissionRows`, 30, missions, the earliest expiry first and those with no expiry last, and says how many it left out.
- Missions are kept by commander, by the rule of cycle 12.

### `internal/commander`: ranks

```go
func (t *Tracker) Ranks(ctx context.Context) (RanksView, error)
```

No new need: both lists come with every login.

- **`RanksListed` sets all eight ranks; `RankProgressListed` sets all eight percentages,** each with the time of its line.
- **A promotion raises that ladder's rank to the number it names and sets its progress to zero,** with the promotion's time. The other ladders are untouched. <!-- PROTECTED -->
- Progress is otherwise the figure of the last login, and the view says from when.
- The ladders, a closed list in `commander`, in the order the tool shows them: `combat`, `trade`, `exploration`, `mercenary`, `exobiologist`, `cqc`, `federation`, `empire`.

### `internal/commander`: the voucher ledger

```go
func (t *Tracker) Vouchers(ctx context.Context) (VouchersView, error)
```

One new need: **the vouchers since the last death**, found when a `Died` is held for the current commander. With no death in reach, the walk goes on to the look-back cap or the oldest file.

- **The ledger is kept by kind and by faction.** Two kinds: bounties and combat bonds. An award adds its amount to its faction's entry. <!-- PROTECTED -->
- **A redemption takes from each faction it names the amount it names for it,** and an entry never goes below zero. A redemption of another kind of voucher changes nothing.
- **A redemption through a broker names what was paid out, after the broker's cut.** Every amount on such a line, the total and each faction's, is taken to be after the cut. The amount taken from a faction's entry is the amount before the cut: its amount on the line, divided by one less the broker's share. **The build PC does not prove this rule.** EDDI documents the total as after the cut, and on the PC's one broker line the faction amounts add up to the total, so the two are on one basis; but that line names no faction, so nothing was ever taken from an entry under this rule. It rests on its unit test, and the answer is an estimate in any case.
- **A part of a redemption that names no faction is taken from nothing.** The view counts such parts, so that the answer can say the estimate may still hold vouchers they paid.
- **A death clears every entry.**
- **The ledger counts from the last death, or from the start of the oldest file in reach, and from nowhere else.** So the answer is the same whichever questions were asked before it: no other question's deeper walk can add an award, because no walk passes the cap, and a death clears what came before it. The view gives the time the ledger counts from, and which of the three it is: the last death, the oldest journal file on the PC, or the look-back cap. <!-- PROTECTED -->
- **The total is an estimate, and every part of the answer calls it one.** Measured on the build PC on 2026-12-05: of ten redemptions, seven paid more than every award the journal held for that kind added up to. The game awards some vouchers with no line. <!-- PROTECTED -->
- The view lists at most `MaxVoucherRows`, 50, entries of each kind, the largest first, with how many it left out and their sum.

New warning kinds: a mission listed with no details; a rank number that is in no table; redemptions that named no faction.

### The tool `missions`

No arguments.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `list_as_of` | When the game last wrote the list of missions, at a login. |
| `missions` | One row for each, the earliest expiry first. |
| `total`, `left_out` | How many missions; how many rows were left out, when above `commander.MaxMissionRows`. |

A row: `name`, `status`, `faction`, `accepted_at`, `expires_at`, `origin_system`, `origin_station`, `destination_system`, `destination_station`, `destination_settlement`, `reward_cr`, `commodity`, `count`, `collected`, `delivered`, `kill_count`, `target_type`, `target_faction`, `wing`, `details_known`, and `details_missing_because` when they are not.

- `name` is the title the game gives the mission, in the game's language; the mission's code is shown when there is none.
- A stub has `name`, `status`, `expires_at` and `details_known` false, and nothing else.
- With no mission, `missions` is an empty list and `total` is 0. That is an answer, not "not known".
- **The description says:** what the tool lists; that a mission's details come from the line the game wrote when it was accepted, so a mission accepted longer ago than the journals reach is listed without them; what each status means, and that `expired` is the server reading the clock, which the game may not have said yet; that `ready_to_hand_in` means the mission sends the player back to where it was taken; that passengers are not described; that the tool reads the game's journal files and changes nothing; and one example call.

### The tool `commander_ranks`

No arguments.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `ranks_as_of` | When the game last wrote the ranks, at a login. |
| `ranks` | Eight rows, in the order of the ladders: `ladder`, `rank`, `name`, `progress_percent`, `progress_as_of`, `next_name`, `at_top` |

- `name` and `next_name` come from the table. At the top of a ladder `at_top` is true and there is no `next_name`.
- After a promotion the row has the new rank, `progress_percent` 0 and the promotion's time as `progress_as_of`.
- **The description says:** that the ranks and the progress toward the next are those of the last login, with promotions since applied; that progress made since the last login, short of a promotion, is not known until the next one; that `mercenary` and `exobiologist` are the on-foot ladders; that the Empire's ranks are named in their male form, where the game shows a female commander another name for some of them; that reputation with the superpowers and Powerplay are not shown; and one example call.

### The tool `unclaimed_vouchers`

No arguments.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `counts_from`, `counts_from_reason` | The time the estimate counts from, and why: `last_death`, `oldest_journal` or `look_back_limit`. |
| `bounties`, `combat_bonds` | One row for each faction with an amount above zero, the largest first: `faction`, `estimated_cr` |
| `estimated_bounties_cr`, `estimated_combat_bonds_cr`, `estimated_total_cr` | The sums. |
| `rows_left_out`, `left_out_cr` | Present when a kind has more than `commander.MaxVoucherRows` factions. |
| `redemptions_naming_no_faction` | How many parts of redemptions since `counts_from` named no faction. Present when above zero. |

- With nothing unclaimed, both lists are empty and the sums are 0.
- **The description says, in its first two sentences, that the figures are an estimate:** they are the awards the journal recorded since `counts_from`, less what the journal shows as redeemed, by faction. It says that the game awards some vouchers without a line and redeems some without naming a faction, so the true figure can be higher or lower; that a death clears them; that a broker's cut is not taken off; that vouchers of other kinds are not counted; and it has one example call.

### Scenarios

The cycle adds these three sections to `docs/acceptance-questions.md`, after the last tool's section, with these words:

`missions`:

| Id | Question | What it exercises |
|---|---|---|
| MI1 | Which missions do I have, where do they send me, and which expires first? | Details from an older file; a redirect; a mission with no details; expiry |

`commander_ranks`:

| Id | Question | What it exercises |
|---|---|---|
| RK1 | What are my ranks, and how far am I to the next combat rank? | The login's lists; a promotion since |

`unclaimed_vouchers`:

| Id | Question | What it exercises |
|---|---|---|
| UV1 | How much do I have in unclaimed bounties and combat bonds, and with which factions? | Awards by faction; a redemption for one faction |

Only the tables above go in that file. The table below is for `internal/scenarios`. Systems, stations and factions in the folders are well-known public ones; every mission, amount and rank is made up.

The folder `missions`. An older file: a login docked at Abraham Lincoln in Sol; the acceptance of mission A, a delivery of 20 units to Miller Depot in Barnard's Star, which expires two days after the scenario's time; the acceptance of mission E, which expires one hour before the scenario's time; the game is closed. The newest file: a login, one hour before the scenario's time, docked at Abraham Lincoln, whose mission list names A and E as active, and a third, Z, that no file holds an acceptance of, with 86,400 seconds left; then the acceptance of mission B, a kill mission in Alpha Centauri that expires six hours after the scenario's time; the acceptance of mission C, sent to Wolf 359, which expires three days after; and a redirect of C to Abraham Lincoln in Sol.

The folder `ranks`. A login whose rank list gives combat 3, trade 5, exploration 4 and the other five ladders 0, and whose progress list gives combat 41, trade 88 and exploration 10; then a promotion that names trade 6.

The folder `vouchers`. A login; a bounty whose rewards are 10,000 from Mother Gaia and 5,000 from Sol Workers' Party; a combat bond of 20,000 from Sol Constitution Party; then a redemption of bounties that names Mother Gaia with 10,000.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| MI1 | `{}` | five rows in the order E, B, Z, A, C; E has `status` `expired`; B has `status` `active` and `destination_system` `Alpha Centauri`; Z has `details_known` false and no `destination_system`; A has `destination_system` `Barnard's Star`, `destination_station` `Miller Depot` and `origin_station` `Abraham Lincoln`; C has `status` `ready_to_hand_in` and `destination_station` `Abraham Lincoln` | `missions` is a list, or `not_known` names the missions; every row has a `status` of the closed list; `total` is not below the number of rows |
| RK1 | `{}` | eight rows; `combat` has `rank` 3, `name` `Competent`, `next_name` `Expert` and `progress_percent` 41; `trade` has `rank` 6, `name` `Entrepreneur` and `progress_percent` 0 | `ranks` has eight rows, or `not_known` names the ranks; each `rank` present is not below 0; each `progress_percent` present is 0 to 100 |
| UV1 | `{}` | `bounties` is one row, Sol Workers' Party with 5,000; `combat_bonds` is one row, Sol Constitution Party with 20,000; `estimated_total_cr` is 25,000; `counts_from_reason` is `oldest_journal` | `estimated_total_cr` is `estimated_bounties_cr` plus `estimated_combat_bonds_cr`; no row has an `estimated_cr` at or below 0; `counts_from_reason` is one of the three values |

MI1's first row answers "which expires first" honestly: a mission the game has not yet called failed, but whose time ran out an hour ago.

### `internal/livecheck`: live

- `TestLiveSymbols/ranks`: every rank number in the real journals, in a rank list or a promotion, has a name in the table. It logs a line of the form cycle 13 set and passes when `unknown` is 0.
- **`TestLiveRanks`.** It replays every journal file in order, through the state `commander` exports for a replay. A case is a login's rank list for a commander whose ranks the server already held. It matches when each of the eight ranks equals the rank held just before it. The first list of a commander is set aside. It passes when every case matches and there is at least one. It logs:

  ```
  live ranks: cases=31 matched=31 set_aside=1
  ```

- **`TestLiveMissions`.** The same replay. A case is a login's mission list for a commander whose missions the server already held. It matches when every mission the list names as active or complete was held, as not ended, just before it. A listed mission whose acceptance is in no journal file on the PC is set aside by itself; the rest of its list is still compared. It also reports, without asserting it, how many missions were held and not listed: a mission can fail while the player is away. The first list of a commander is set aside. It passes when every case matches and there is at least one. It logs:

  ```
  live missions: cases=32 matched=32 set_aside=1 missions_set_aside=0 held_not_listed=0
  ```

- **Each check's comparison is itself tested, without a flag,** by the rule of cycle 12: the comparison is a function over a journal folder, and a test named for it with `Logic` at the end hands it folders built with `journaltest`. `TestLiveRanksLogic` has the subtests `matching`, `wrong_rank`, `promotion_is_applied` and `first_list_is_set_aside`. `TestLiveMissionsLogic` has `matching`, `listed_and_not_held`, `held_and_not_listed_is_reported_not_failed`, `acceptance_in_no_file_is_set_aside` and `first_list_is_set_aside`. Each planted mismatch must be reported, and each set-aside case counted as set aside and not as a match. A comparison that looks at nothing cannot pass. <!-- PROTECTED -->
- There is no check of the voucher ledger against the game: the game writes no list of unclaimed vouchers.
- `TestCrossCheck/ranks`, with the network, as specified above.

On 2026-12-05 the build PC held 33 mission lists and 32 rank lists; every one agreed with what a plain replay held just before it.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else,** but for one exception the owner approved on 2026-12-05: a symbol check or a cross-check may print a game code its table lacks. A faction with an amount, and a mission's name, are values from a journal. <!-- PROTECTED -->
- **If a live test fails, the fix is a rule in our code, shown by a hand-built fixture, or the cycle stops.** Do not change what a live test compares, and do not add a set-aside rule this plan does not name. A failure that cannot be explained stops the cycle for the owner, reported in counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **The `Missions` line already has a decoder,** from cycle 11, where it marks the end of a login. Extend that event; do not give the line a second one. The rule of cycle 12 that a login has finished arriving at this line must hold as before.
- **`MissionCompleted` already gives an event,** for its material rewards (cycle 14). It now gives two. The materials replay must pass as before.
- **A mission's status depends on the clock.** Every test of it fixes the clock. The scenario folder is written so that no expiry lies within an hour of the scenario's time, so a test on the real clock cannot fall on the wrong side of one.
- **The origin is read from the state at the moment of the acceptance,** not from the newest place. A test accepts a mission, moves the player, and checks the origin.
- **The voucher need is deep.** With no death in reach it reads every file inside the look-back cap, once. That is by design: the answer must not depend on what was asked before. `TestVoucherLedgerDoesNotDependOnTheWalk` proves it.
- **Division for a broker's cut:** work in whole credits and round to the nearest. A share of 100 percent or more is ignored, as a line that cannot be right.
- **A faction's name is game data and is shown.** A pilot's name is not, and no field that could hold one is decoded.
- **The cross-check needs the network.** If the source cannot be reached, its Validation step could not run; that is not a reason to remove the check.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:** the golden list of tools names fifteen; `app`'s test of the instructions holds a map of tools to words; the list of tools whose answer has no rows; the fixed lists of subtests of the symbol check, the cross-check and the integrity test; any test of the event the `Missions` line gives. Look for others before the first full test run.
- **The server instructions stay under 3,000 characters** with eighteen tools named. Name kinds of question, not every tool's fields.
- **No test waits real time,** no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- Passengers: who they are, how many, and their wishes.
- Community goals, Powerplay, reputation with factions and superpowers, squadron ranks, statistics.
- Fines and bounties on the player's own head. `commander_status` gives the legal state.
- Vouchers of other kinds: trade, exploration data, codex, settlement and scan data.
- What a mission pays in materials or commodities beyond its credits.
- Where to redeem a voucher. `find_stations` finds a station by what the user asks for.
- The fleet (cycle 19).

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | The rank table is whole: a ladder and a number appear once, every name is filled, the manifest entry names every column; every ladder `commander` lists has names | `gamedata`: `TestTableIntegrity/ranks`; `TestRankName` with subtests `known`, `top_of_a_ladder`, `unknown_number`, `unknown_ladder`; `commander`: `TestEveryLadderHasNames` |
| 2 | Each new line decodes, in each of its shapes | `journal`: `TestDecodeTable` with the new subtests `Missions_lists`, `MissionAccepted`, `MissionCompleted_ends_the_mission`, `MissionFailed`, `MissionAbandoned`, `MissionRedirected`, `CargoDepot`, `Rank`, `Progress`, `Promotion`, `Bounty_rewards_list`, `Bounty_single_faction`, `FactionKillBond`, `CapShipBond`, `RedeemVoucher_factions_list`, `RedeemVoucher_single_faction`, `RedeemVoucher_through_a_broker` |
| 3 | No field that can hold a pilot's name reaches an event | `journal`: `TestNamesOfPilotsAreNeverDecoded` with subtests `bounty_target`, `bounty_pilot_name`, `mission_target`, `killer_name` |
| 4 | Each of the three needs is a pure test over the events held; the walk finds an acceptance in an older file, leaves a stub when it is beyond the cap or in no file, stops at a death for the vouchers and otherwise goes to the cap | `commander`: `TestNeeds` with the new subtests `mission_list`, `acceptance_of_each_listed_mission`, `vouchers_since_the_last_death`; `TestWalkBack` with the new subtests `acceptance_in_an_older_file`, `acceptance_beyond_the_look_back_leaves_a_stub`, `acceptance_in_no_file_leaves_a_stub`, `vouchers_stop_at_a_death`, `vouchers_go_to_the_look_back` |
| 5 | A mission is added by its acceptance with its origin, and removed by its end, in each of the three ways | `commander`: `TestMissionLifecycle` with subtests `accepted`, `origin_is_where_it_was_accepted`, `completed`, `failed`, `abandoned` |
| 6 | A redirect sets destination and status each time | `commander`: `TestMissionRedirect` with subtests `back_to_the_origin_is_ready_to_hand_in`, `elsewhere_is_active`, `redirected_twice` |
| 7 | The login's list prunes, marks complete and failed, adds a stub, and keeps the details held; a stub's expiry is the list's time plus its seconds | `commander`: `TestLoginListAndMissions` with subtests `drops_what_it_does_not_name`, `marks_complete`, `marks_failed`, `adds_a_stub`, `keeps_the_details_held`, `stub_expiry_is_seconds_left`, `expires_of_zero_is_no_expiry` |
| 8 | A mission past its expiry is expired, on the `Tracker`'s clock; delivery progress is kept; the rows are ordered by expiry and cut at the limit | `commander`: `TestMissionExpiry` with subtests `past_its_expiry`, `not_yet`, `no_expiry`, `ready_to_hand_in_past_its_expiry`; `TestMissionCargoProgress`; `TestMissionRows` with subtests `earliest_expiry_first`, `no_expiry_last`, `more_than_the_limit` |
| 9 | Ranks: the lists set all eight; a promotion raises one rank and zeroes its progress, leaving the others; progress is otherwise as of the login | `commander`: `TestRanks` with subtests `from_the_login_lists`, `promotion_raises_and_zeroes_progress`, `promotion_leaves_the_other_ladders`, `progress_is_as_of_the_login`, `number_in_no_table` |
| 10 | The ledger: each kind of award adds by faction; a redemption takes what it names and never goes below zero; a broker's redemption takes the amount before the cut; a part naming no faction is counted and takes nothing; other kinds of voucher change nothing; a death clears | `commander`: `TestVoucherLedger` with subtests `bounty_adds_by_faction`, `bounty_in_its_other_shape`, `combat_bond_adds`, `capital_ship_bond_adds`, `redemption_takes_what_it_names`, `redemption_never_goes_below_zero`, `redemption_through_a_broker`, `part_naming_no_faction`, `other_kinds_of_voucher`, `death_clears` |
| 11 | The ledger counts from the last death, the oldest journal or the look-back cap, and says which; the answer is the same whether or not a deeper question was asked first | `commander`: `TestVouchersCountFrom` with subtests `last_death`, `oldest_journal`, `look_back_limit`; `TestVoucherLedgerDoesNotDependOnTheWalk` |
| 12 | Missions, ranks and vouchers are kept by commander | `commander`: `TestMissionsRanksAndVouchersAreKeptByCommander` |
| 13 | `missions` maps a view to the specified output | `statetools`: `TestMissionsBuildsOutput` with subtests `active`, `ready_to_hand_in`, `expired`, `failed`, `stub_without_details`, `delivery_progress`, `no_missions`, `list_not_read_yet`, `more_than_the_row_limit` |
| 14 | `commander_ranks` maps a view to the specified output | `statetools`: `TestCommanderRanksBuildsOutput` with subtests `all_ladders`, `after_a_promotion`, `at_the_top`, `number_in_no_table`, `not_known` |
| 15 | `unclaimed_vouchers` maps a view to the specified output | `statetools`: `TestUnclaimedVouchersBuildsOutput` with subtests `both_kinds`, `nothing_unclaimed`, `counts_from_a_death`, `counts_from_the_look_back`, `redemptions_naming_no_faction`, `more_than_the_row_limit` |
| 16 | The three descriptions meet the rules and their examples are calls the tools accept; `unclaimed_vouchers` says in its first two sentences that it is an estimate, and why; `missions` says what `expired` means; the three largest answers fit the budget; only listed fields reach the model | `statetools`: `TestDescriptionRules/missions`, `/commander_ranks` and `/unclaimed_vouchers`; `TestUnclaimedVouchersDescriptionSaysItIsAnEstimate` with subtests `in_the_first_two_sentences`, `awards_without_a_line`, `broker_cut`, `other_kinds`; `TestMissionsDescriptionSaysWhatItsStatusesMean`; `TestLargestAnswerFitsBudget/missions`, `/commander_ranks` and `/unclaimed_vouchers`; `TestOnlyListedFieldsReachTheModel/missions`, `/commander_ranks` and `/unclaimed_vouchers` |
| 17 | The three scenarios pass their `Check`, and each `Check` fails on an answer that breaks it; the stored folders are what their builders write | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/MI1/`, `/RK1/` and `/UV1/`; `TestStoredJournalsMatchTheirBuilders`; `TestLiveChecksNeverCarryAValue` |
| 18 | In-process, on a fixed clock: the three scenarios pass and match their golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `MI1`, `RK1` and `UV1`, each (both), beside the forty-three earlier ones |
| 19 | The three schemas match their golden files; the golden list of tools names eighteen; the three tools are read-only and not open-world; the instructions name the three tools' kinds of question and stay under 3,000 characters | `app`: `TestToolSchemasMatchGolden/missions`, `/commander_ranks`, `/unclaimed_vouchers` and `/tool_list` (both); `TestToolAnnotations/missions`, `/commander_ranks` and `/unclaimed_vouchers`; `TestInstructionsNameEveryTool`; `TestInstructionsRules`; `TestServerOffersExactlyTheQuestionedTools` (both); `TestEveryQuestionHasAScenario` |
| 20 | As a child process, each tool answers its scenario from its folder moved in time | `cmd/elite-mcp`: `TestProcess` with the new subtests `missions_answers`, `commander_ranks_answers` and `unclaimed_vouchers_answers`, under both `newest` and `older` |
| 21 | Malformed input never panics | `journal`: `FuzzDecodeLine`, whose seeds now include the new lines |
| 22 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 23 | Live: every rank number in the real journals has a name | `livecheck`: `TestLiveSymbols/ranks` |
| 24 | Live: every rank the game listed at a login equals the rank the server held just before it; every mission the game listed as open at a login was held as open just before it; the checks and replays of earlier cycles still pass | `livecheck`: `TestLiveRanks`, `TestLiveMissions`, `TestLiveEngineers`, `TestLivePlace`, `TestReplayMaterials`, `TestReplayLoadout`, `TestReplayRecipes`, `TestReplayRolls` |
| 25 | Live, through the built program: the three scenarios each return without error and pass their `LiveCheck` | `cmd/elite-mcp`: `TestLiveState` with subtests `MI1`, `RK1` and `UV1`, beside those of earlier cycles |
| 26 | With the network: the rank names agree with FDevIDs for the six ladders it has | `livecheck`: `TestCrossCheck/ranks` |
| 27 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |
| 28 | The two live comparisons of this cycle can fail: each passes a matching folder, reports each planted mismatch, and sets aside only what its rules name | `livecheck`: `TestLiveRanksLogic` with subtests `matching`, `wrong_rank`, `promotion_is_applied`, `first_list_is_set_aside`; `TestLiveMissionsLogic` with subtests `matching`, `listed_and_not_held`, `held_and_not_listed_is_reported_not_failed`, `acceptance_in_no_file_is_set_aside`, `first_list_is_set_aside` |

Suggested split, as a hint: the rank table with ranks and `commander_ranks` (small); then missions with their needs and `missions` (the largest part); then the ledger with `unclaimed_vouchers`; then the docs and the process and live tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 15 to 18 read the real journal folder of this PC, read-only. Step 19 uses the network: read-only fetches from raw.githubusercontent.com. No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A live step prints counts only, except that a symbol check or a cross-check also prints a game code its table lacks. If a live step fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- Step 20 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/gamedata -v`. The output has a `--- PASS:` line for `TestTableIntegrity/ranks`, for `TestRankName` and its four subtests, and for the eight earlier subtests of `TestTableIntegrity` (`modules`, `power_plants`, `star_classes`, `materials`, `engineers`, `engineer_offers`, `blueprints`, `experimental_effects`). There is no `--- FAIL` line.
7. Run `go test ./internal/journal/... -v`. The output has a `--- PASS:` line for each of the seventeen new subtests of `TestDecodeTable` named in criterion 2, and for `TestNamesOfPilotsAreNeverDecoded` and its four subtests. There is no `--- FAIL` line.
8. Run `go test -count=1 ./internal/commander -v`. The output has a `--- PASS:` line for every `commander` test named in criteria 1 and 4 to 12, including each subtest listed. There is no `--- FAIL` line, and the time on the package's `ok` line is under 20 seconds.
9. Run `go test ./internal/statetools -v`. The output has a `--- PASS:` line for every `statetools` test named in criteria 13 to 16, including each subtest listed and each test or subtest whose name ends `/missions`, `/commander_ranks` or `/unclaimed_vouchers`. There is no `--- FAIL` line.
10. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 17 to 19; under both `/newest` and `/older` for `TestScenarios/MI1`, `/RK1` and `/UV1` and for each of the forty-three earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/MI1/`, `TestChecks/RK1/` and `TestChecks/UV1/`. There is no `--- FAIL` line.
11. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly six lines, each starting with `A`: `schemas/missions.json`, `schemas/commander_ranks.json`, `schemas/unclaimed_vouchers.json`, and `scenarios/MI1.json`, `RK1.json` and `UV1.json`. No earlier tool's schema and no earlier scenario's golden output changed.
12. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test ./internal/livecheck -run 'Logic$' -v`. It needs no flag and reads no real journal. The output has a `--- PASS:` line for `TestLiveRanksLogic` and `TestLiveMissionsLogic` and for each subtest named in criterion 28, and no `--- FAIL` line. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed.
13. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the six lines reports coverage of 85.0% of statements or more.
14. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `missions_answers`, `commander_ranks_answers`, `unclaimed_vouchers_answers` and one `…_answers` subtest for each of the fifteen earlier tools; and for `TestLiveStatePrintsNoValue`. There is no `--- FAIL` line.
15. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the eight tests and for `TestLiveSymbols/ranks`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. Each line that starts `live symbols` has `unknown=0`, and the one for `ranks` has `seen=` followed by a number above 0. In the line that starts `live ranks:` and in the line that starts `live missions:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record every `live` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -run '^TestReplay(Recipes|Rolls|Materials|Loadout)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the four tests, and no `--- SKIP` line. In each of the lines that start `replay recipes:`, `replay rolls:`, `replay materials:` and `replay loadout:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record the four lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/MI1`, `/RK1` and `/UV1`, and for each subtest of earlier cycles (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`), and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took; the call for `UV1` reads every journal file inside the look-back cap and is expected to be the slowest. If the output has the words `journal folder not found`, this step could not run; it has not failed.
18. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
19. Run `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`. Uses the network: read-only fetches from raw.githubusercontent.com. The output has a `--- PASS:` line for `TestCrossCheck/ranks`, and for each of the seven earlier subtests (`blueprints`, `experimental_effects`, `engineers`, `engineer_offers`, `materials`, `modules`, `power_plants`), and no `--- SKIP` line. The line that starts `cross-check ranks:` has `ladders=6`, `compared=` followed by a number above 50, `unknown=0`, and the same number after `differences=` as after `accepted=`. Record every `cross-check` line in the results. If raw.githubusercontent.com cannot be reached, this step could not run; it has not failed.
20. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
21. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. No line names a file that ends in `.cs` or `.resx`. No line for a path outside `internal/gamedata/data/` names a file that ends in `Rank.csv` or `rank.csv`: nothing fetched by the cross-check or read as a seed was left in the tree.
22. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
23. Run `grep -c "commander_ranks\|unclaimed_vouchers\|\`missions\`" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 2. Then run `grep -c "^| MI1 |\|^| RK1 |\|^| UV1 |" docs/acceptance-questions.md`. It prints `3`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `46`. Then run `grep -c "^### \`missions\` (built)\|^### \`commander_ranks\` (built)\|^### \`unclaimed_vouchers\` (built)" docs/features.md`. It prints `3`. Then run `grep -ci "rank" NOTICE`. It prints `1` or more.
