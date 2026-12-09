# Cycle 15: Engineers — `engineers`

**Promote:** yes — one more complete tool; the twelve earlier tools keep their behaviour, their schemas and their answers.

## Goal

Claude can answer "which engineers have I unlocked, and at what rank?", "how far am I from rank 5 with Felicity Farseer?" and "where is The Dweller, and how do I unlock them?".

The answer joins two things. The player's progress with each engineer comes from the journal: a full list at every login, and between logins a line for one engineer that says only what changed. Where each engineer is, how they are unlocked and which modules they work on, to which grade, come from two bundled tables.

Cycle 16 stands on this one: an engineering plan needs the player's rank with an engineer, now and at the time of a past roll, and which engineer offers a blueprint to the grade asked for.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 4, 5.4 (the first row of "Engineers, missions, ranks and vouchers"), 6 (the two engineer rows of the table, and the four checks), 7 (the bullet on `engineers`), 10 and 11.
- `docs/decisions.md`: "The reference tables: seven decisions" (decisions 1 to 3) and "Milestone 2: the plan's decisions".
- `docs/research/reference-data-sources.md`: sections 2.3 (what may be copied), 5.D (engineers: the sources, the corrections from Frontier's notes, the disputed referral) and 6.1 (pinned blueprints).
- `docs/research/journal-files.md`, the engineer rows of sections 3 and 4.2.
- `docs/research/ed-mcp-journal-handling.md`, section 11.
- The code this cycle builds on: `internal/gamedata` (the pattern of a table, set in cycle 13 and followed in cycle 14; the module groups; the loose lookup helper), `internal/commander` (the `Tracker`; the state it exports for a replay), `internal/journal` (the decode table), `internal/statetools` (`materials` is the closest tool in shape), `internal/scenarios`, `internal/livecheck` (`TestLivePlace` is the model for the check this cycle adds).

## Builds on

Everything merged through cycle 14. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers twelve tools and `docs/acceptance-questions.md` holds thirty-seven questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/gamedata` | Two tables: the engineers, and which engineer works on which module group, to which grade. Loose lookup of an engineer and of a module group by name. |
| `internal/commander` | The player's progress with each engineer: the list, the single line, the rank percentage. One question, new warning kinds. |
| `internal/journal` | Decoder rows for the two forms of the engineer progress line. |
| `internal/journal/journaltest` | Builders for the new lines. |
| `internal/statetools` | The tool `engineers`. |
| `internal/scenarios` | Scenarios EN1 to EN3, with one hand-built folder. |
| `internal/app` | The server instructions name the tool. Tests and golden files. |
| `internal/livecheck` | The engineer subtest of the symbol check; two subtests of the cross-check; a check of the merge rule against the real journals. |
| `cmd/elite-mcp` | Tests only. |
| `NOTICE` | Credits EliteDangerousCore and EDEngineer, and names the engineers in the EDDI credit. |
| `docs/acceptance-questions.md` | A section `engineers` with EN1 to EN3. |
| `docs/features.md` | The status row for engineers says "Built"; a section for the tool. |
| `README.md` | The tool list gains the tool. |
| `CLAUDE.md` | The line for `gamedata` names the new tables; the commands section names the new live check. |

No new package and no new import, so the `archtest` table does not change.

## Contracts

Cycle 16 is written against this section. Where the code shows a name or shape to be wrong or awkward, change it, and say what changed and why in the pull request description.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/gamedata`: the engineers table

It follows the pattern cycle 13 set, in every part. One row for each of the game's 38 engineers: 25 who work on ships and 13 who work on suits and hand weapons.

| Column | From |
|---|---|
| id, as the journal writes it in `EngineerID` | EDDI, `DataDefinitions/Engineer.cs` |
| name | EDDI |
| system, body, base | EDDI |
| on foot: whether the engineer works on suits and hand weapons | written by hand |
| how the player learns of the engineer; what earns the invitation; what unlocks them | written by hand, in our own words, from the facts EliteDangerousCore holds, corrected by Frontier's notes of August 2024 |
| unsure, with its reason | written by hand |

- Read EDDI at the commit the earlier tables used, `6e73a37d5308cf8e65bd715f4b2edb5e5c0d34ea`, or a newer one; the manifest records it. That file lists 38 engineers, each with its id, name, system, base and body.
- **The key is the id,** a number. The journal names an engineer by id in every line this project reads.
- **The id is an unsigned 64-bit integer, the same representation as the merged `commander.EngineerID`** (a named `uint64`, which the journal decoder already fills from `EngineerID` on a loadout's engineering and on `EngineerCraft`, never through a float). Every id of the project is a named unsigned 64-bit integer; no id is signed. `gamedata` cannot import `commander`, so it holds the id either as a plain `uint64` or as a named `gamedata` type that `commander.EngineerID` then refers to; the implementer chooses, and either keeps one representation of the id. The `uint64` in the signatures below stands for that choice. The new `EngineerProgress` decoder decodes `EngineerID` into the same type.
- **The three texts are facts put in our own words. No sentence is copied.** EliteDangerousCore's facts can be read in the reference project's copy of them (`pilotso11/ed-mcp`, `src/catalog/data/engineers.json`); `docs/research/reference-data-sources.md`, section 5.D, lists the four rows Frontier's notes of August 2024 changed: Hero Ferrari now asks for 5 Settlement Defence Plans, Yarden Bond for 5 Smear Campaign Plans, Wellington Beck for 15 entertainment items, and Kit Fowler for 5 Opinion Polls. The table holds the corrected facts.
- **One row is marked unsure:** Bill Turner, whose referral the sources dispute. A disputed fact is settled by what most sources and the current wiki give.
- Every row has all three texts. A text is one or two plain sentences.

```go
type Engineer struct {
    ID                 uint64
    Name               string
    System, Body, Base string
    OnFoot             bool
    HowFound           string // how the player learns of the engineer
    HowInvited         string // what earns the invitation
    HowUnlocked        string // what unlocks them once invited
    Unsure             string // empty, or why the row is in doubt
}

func EngineerByID(id uint64) (Engineer, bool)
func FindEngineer(name string) (e Engineer, ok bool, suggestions []string)
func AllEngineers() []Engineer // in name order
```

- **Cross-check:** against FDevIDs `engineers.csv` (`https://raw.githubusercontent.com/EDCD/FDevIDs/master/engineers.csv`; columns `id`, `system_address`, `market_id`, `name`; 38 rows on 2026-12-05). For every id there: the table has it, and the name agrees. Every row of the table must be compared.

### `internal/gamedata`: who works on what

One row for each pair of a ship engineer and a module group they work on, with the highest grade they offer on it. About 140 rows.

| Column | From |
|---|---|
| engineer id | the engineers table, by the engineer's name |
| module group | written by hand: EDEngineer names a kind of module in English, and each is mapped to one of the module groups of cycle 13 |
| highest grade, 1 to 5 | EDEngineer (MIT), `EDEngineer/Resources/Data/blueprints.json` |
| unsure, with its reason | written by hand |

- **How the seed is read.** The file is a list of blueprint grades, each with `Type` (a kind of module), `Engineers` (names) and `Grade`. A row of our table is one engineer and one `Type`, with the highest `Grade` among the entries that name both. Entries with no `Grade` are experimental effects, unlocks and other recipes: they are not read here. Entries whose `Type` is not a ship module (synthesis, limpets, suits, hand weapons) are left out, and so is any "engineer" whose name starts with `@`. Measured on 2026-12-05 at the head of `master`: 137 such pairs, for 25 engineers.
- **Where EDEngineer and coriolis-data disagree on a pair or its grade,** the row holds what most sources and the current wiki give, and is marked unsure with the reason. The research expects about 20 such pairs.
- **An on-foot engineer has no row.** What they offer is outside this milestone.
- The grade is one figure for the engineer and the module group. The game offers every blueprint of a module to the same grade at one engineer.

```go
type EngineerOffer struct {
    EngineerID uint64
    Group      ModuleGroup // the type cycle 13 gave the module groups
    MaxGrade   int
    Unsure     string
}

func OffersOf(engineerID uint64) []EngineerOffer  // empty for an on-foot engineer
func OffersFor(group ModuleGroup) []EngineerOffer // highest grade first
func FindModuleGroup(name string) (g ModuleGroup, ok bool, suggestions []string)
```

`FindModuleGroup` is cycle 13's, which names it. It is shown here because a typed kind of module reaches `OffersFor` through it; add it only if the merged code lacks it.

- **Integrity,** as a subtest of `TestTableIntegrity` for each table: every offer names an engineer id and a module group that exist; no on-foot engineer has an offer; every grade is 1 to 5; a pair appears once.
- **Cross-check:** against coriolis-data `modifications/modules.json` (`https://raw.githubusercontent.com/EDCD/coriolis-data/master/modifications/modules.json`). Its shape: a key for each kind of module, then `blueprints`, a blueprint name, `grades`, a grade, and `engineers`, a list of names. For every pair of an engineer and a kind of module there, the highest grade equals the table's, or the manifest lists the difference with its reason. The test holds, by hand, which of our module groups each of coriolis-data's keys is, and reads two names it spells in its own way (one engineer is misspelt once, and one is written with a nickname). On 2026-12-05 the file held 87 keys and 158 pairs. A key for a module nobody engineers has no pair and is not a difference.

**What cycle 16 relies on:** `EngineerByID` and `FindEngineer`; `OffersFor`, to find who offers a blueprint's module group to a target grade; and the `Unsure` text of a pair, which every answer that uses the pair repeats.

### `internal/journal` and `internal/commander`: the progress lines

The game writes one event name, `EngineerProgress`, in two forms. The decoder tells them apart by the `Engineers` key.

| Journal line | Event | Fields kept |
|---|---|---|
| `EngineerProgress` with an `Engineers` list | `EngineersListed` | for each: `Engineer`, `EngineerID`, `Progress`, and `Rank` and `RankProgress` when given |
| `EngineerProgress` for one engineer | `EngineerUpdated` | `Engineer`, `EngineerID`, and each of `Progress`, `Rank` and `RankProgress` that the line gives |

- **Every field but the id is optional on a single line.** The build PC holds three shapes of it: `Progress` alone, `Progress` with `Rank`, and `Rank` alone. None carries `RankProgress`; the decoder takes one if it ever comes.
- **The list names only the engineers the player has dealt with,** about a dozen of the 38 on the build PC. An entry has a `Rank` and a `RankProgress` only once the engineer is unlocked.
- `Progress` is the game's word for the stage: `Known`, `Invited`, `Acquainted`, `Unlocked` or `Barred`. The build PC holds the first, second and fourth.

### `internal/commander`: engineers

```go
func (t *Tracker) Engineers(ctx context.Context) (EngineersView, error)

// EngineerStage is the game's word for how far the player is with an
// engineer, in lower case. StageNotMet is the stage of an engineer the
// journal has never named.
type EngineerStage string

func AllEngineerStages() []EngineerStage // not_met, known, invited, acquainted, unlocked, barred
```

No new need. `Engineers` uses a login, because the engineer list comes with every login.

The rules. The first two are the row of `docs/plan-milestone-2.md`, section 5.4.

- **A list replaces everything held about engineers.** An engineer it does not name is one the player has not met.
- **A single line is merged into the entry held: it sets each field it gives and keeps each field it leaves out.** A line for an engineer not held adds an entry. <!-- PROTECTED -->
- **The percentage toward the next rank is the figure of the line that gave it, with that line's time.** That line is a login's list on the build PC; a single line that carries a percentage, which the build PC has never shown, sets it the same way. A single line that changes the rank and carries no percentage makes the figure held untrue, so it is then not known until a line gives one; a single line that leaves the rank as it was keeps the figure. <!-- PROTECTED -->
- The stage and the rank each carry the time of the newest line that set them.
- A stage the closed list does not hold is kept as the game wrote it, in lower case, with a warning. It is never dropped.
- An engineer whose id is in no table is kept and shown, by the name the journal gives, with a warning.
- Progress is kept by commander, by the rule of cycle 12.

**An invitation can arrive with no line.** Measured on the build PC on 2026-12-05, over 31 logins: every rank in a login's list equalled the rank held just before it, and no engineer held was missing from a later list; but once an engineer held as `Known` was listed as `Invited` with no line for them in between. So a stage is "as of the newest line that named the engineer", and the tool says a stage can be one step behind the game until the next login.

The view holds: whether an engineer list has been read; the time of the last list; and for each engineer the journal has named, the id, the journal's name, the stage, the rank when there is one, the percentage when it is known, and the three times.

**What cycle 16 relies on:** the player's stage and rank with each engineer, by id, through `Tracker.Engineers`; and the same two facts in the state `commander` exports for a replay (cycle 12), so that a replay can read the rank the player had just before a past roll. Cycle 16 does no merging of its own and reads no progress line.

New warning kinds: an engineer that is in no table; a stage the list does not hold; an engineer row marked unsure, with its reason; an offer marked unsure, with its reason.

### The tool `engineers`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `names` | list of strings, at most `commander.MaxNamedEngineers`, 5, optional | Engineers by name, matched loosely. Their rows are given in full. |
| `status` | one of `commander.AllEngineerStages()`, optional | Only engineers at this stage. `not_met` gives those the journal has never named. |
| `offers` | string, optional | A kind of module, matched loosely against the module groups. Only engineers who work on it, each with the highest grade they offer on it. |

With no argument, all 38 engineers are listed, in short rows. The arguments narrow the list together.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `progress_as_of` | When the game last wrote the full list of the player's progress. |
| `engineers` | One row for each engineer, in name order. |
| `total` | How many rows. |

A short row: `name`, `status`, `status_as_of`, `rank`, `rank_progress_percent`, `rank_progress_as_of`, `system`, `on_foot`, and `unsure` with its reason when the row is in doubt. With `offers`, also `offers_max_grade` for the kind asked for, and `offers_unsure` with its reason when that pair is in doubt.

A full row, for each engineer named in `names`, also holds: `body`, `base`, `how_to_find`, `how_to_get_invited`, `how_to_unlock`, and `offers`, a list of `module_group`, `max_grade` and `unsure`.

- `status` is `not_met` for an engineer the journal has never named. `status_as_of` is then absent.
- `rank` is present once the journal has given one. `rank_progress_percent` and `rank_progress_as_of` are present only while the figure is known.
- An on-foot engineer's full row has no `offers`, and the row says nothing about what they offer.
- The enum of `status` comes from `commander`. A name that matches no engineer, and an `offers` that matches no module group, each get the closest names back, in an error result.
- An answer that uses a row or a pair marked unsure carries the reason as a warning.
- When no engineer list has been read, every engineer is still listed from the table, with `status` absent, and `not_known` names the player's progress.
- **The description says:** that the tool lists the game's engineers with the player's progress with each; that progress is read from the game's journal files and the rest from a table bundled with the server; that `rank_progress_percent` is the figure the game last wrote, normally at the last login, with its time in `rank_progress_as_of`, and is absent after the rank has risen until the game writes it again; that the journal may not show an invitation until the next login, so a `status` of `known` can be one step behind the game; **that the tool cannot know which blueprints are pinned, because the game writes no line for pinning;** that on-foot engineers are listed with the player's progress and not with what they offer; and one example call.
- **Two largest answers must fit the budget:** all 38 short rows, each with an `offers_max_grade`; and five full rows, each with the longest texts in the table and fifteen offers.

### Scenarios

The cycle adds this section to `docs/acceptance-questions.md`, after the last tool's section, with these words:

`engineers`:

| Id | Question | What it exercises |
|---|---|---|
| EN1 | Which engineers have I unlocked, and at what rank? | The login list; a single line merged into it |
| EN2 | How far am I from rank 5 with Felicity Farseer? | A named engineer in full; rank and the percentage toward the next |
| EN3 | Where is The Dweller, and how do I unlock them? | The engineers table; an engineer not yet unlocked |

Only the table above goes in that file. The table below is for `internal/scenarios`. All three share one folder, `engineers`.

The folder: a login whose engineer list holds Felicity Farseer, `Unlocked`, rank 3, 62 percent; Elvira Martuuk, `Unlocked`, rank 5, 0 percent; The Dweller, `Known`; and Marco Qwent, `Invited`. After the login, a single line for Marco Qwent with `Unlocked` and rank 1. Engineer names and ids are the game's own; the progress is made up.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| EN1 | `status` `unlocked` | exactly three rows: Elvira Martuuk with `rank` 5, Felicity Farseer with `rank` 3, Marco Qwent with `rank` 1; each has `status` `unlocked` | every row has `status` `unlocked`; each `rank` present is 0 to 5 |
| EN2 | `names` `["Felicity Farseer"]` | one row; `status` `unlocked`, `rank` 3, `rank_progress_percent` 62; `offers` has a row for the frame shift drive group with `max_grade` 5 | one row; it has a `status`, or `not_known` names the progress; each `rank_progress_percent` present is 0 to 100 |
| EN3 | `names` `["The Dweller"]` | one row; `status` `known`; `system` is `Wyrd`; `base`, `how_to_get_invited` and `how_to_unlock` are present and not empty; no `rank` | one row; `system` and `how_to_unlock` are present and not empty |

EN1 is the merge: Marco Qwent is unlocked by a line the game wrote after the login list, and the list alone would not show it.

### `LICENSE` and `NOTICE`

- `NOTICE` gains a credit for **EliteDangerousCore** (Apache-2.0), for the facts about how each engineer is found, invited and unlocked, and a credit for **EDEngineer** (MIT), for which engineer works on which module to which grade. The EDDI credit also names the engineers.
- **EDEngineer's MIT copyright line and permission notice are kept in full, in `NOTICE` itself.** Fetch the text from EDEngineer's own `LICENSE` file; do not type it.
- `LICENSE` does not change.

### `internal/livecheck`: live

- `TestLiveSymbols/engineers`: every engineer id in the real journals, in a progress line, a roll or a loadout, is in the table. It logs `live symbols engineers: seen=14 unknown=0` and passes when `unknown` is 0.
- **`TestLiveEngineers`, the check of the merge rule.** It replays every journal file in order, through the state `commander` exports for a replay. A case is a login's engineer list for a commander whose progress the server already held. It matches when every rank in the list equals the rank held just before it for an engineer the server held with a rank, and every engineer held is in the list. An engineer or a rank that the list gives and the server did not hold is not compared: a first meeting and a first rank can come with no line of their own. The first list of a commander is set aside: nothing was held. It passes when every case matches and there is at least one. It also reports, without asserting it, in how many cases every stage agreed: an invitation can arrive with no line. It logs:

  ```
  live engineers: cases=31 matched=31 set_aside=1 stages_agreed=30
  ```

- **The check's comparison is itself tested, without a flag,** by the rule of cycle 12: the comparison is a function over a journal folder, and `TestLiveEngineersLogic` hands it folders built with `journaltest`. Its subtests: `matching`; `wrong_rank` and `engineer_held_and_not_listed`, each of which must be reported as a mismatch; `engineer_new_in_the_list_is_not_compared`; and `first_list_is_set_aside`. A comparison that looks at nothing cannot pass it. <!-- PROTECTED -->
- `TestCrossCheck/engineers` and `TestCrossCheck/engineer_offers`, with the network, as specified above. Each logs a line of the form cycle 13 set.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else,** but for one exception the owner approved on 2026-12-05: a symbol check or a cross-check may print a game code its table lacks. An engineer's name with the player's stage or rank is a value from a journal. <!-- PROTECTED -->
- **If a live test fails, the fix is a rule in our code, shown by a hand-built fixture, or the cycle stops.** Do not change what `TestLiveEngineers` compares, and do not add a set-aside rule this plan does not name. A mismatch that cannot be explained stops the cycle for the owner, reported in counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **Copied material comes only from EDDI, EliteDangerousCore and EDEngineer.** FDevIDs, coriolis-data and the community wiki are read to check a value and to settle a dispute. No file, table or wording is copied from them, and the cross-check writes nothing into the repository.
- **The three texts are written, not pasted.** A sentence taken over from a source, or from the reference project's file, is a copy. State the fact in plain words of our own.
- **Engineers are matched by id, never by name.** One engineer's name is written with a nickname in the journal, and sources spell it three ways. The name is for display and for the loose lookup of a typed name.
- **The percentage is not a count of anything the plan knows.** No rule works out how much it rises by. It is shown as the game wrote it, with its time, or not at all.
- **The cross-check needs the network.** If a source cannot be reached, its Validation step could not run; that is not a reason to remove the check.
- **The instructions and the README must not promise what cycle 16 builds.** Nothing in this cycle plans engineering.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:** the golden list of tools names twelve; `app`'s test of the instructions holds a map of tools to words; the symbol check, the cross-check and the integrity test each have a fixed list of subtests; `NOTICE` has a test or a Validation step that names its credits. Look for others before the first full test run.
- **Fixture engineers are the game's own names and ids; every stage, rank and percentage is made up.**
- **No test waits real time,** no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- Blueprints, experimental effects and what a plan needs (cycle 16). This cycle says which engineer works on which kind of module, and nothing about a blueprint.
- What the on-foot engineers offer. They are listed with the player's progress only.
- Pinned blueprints. The journal has no line for pinning.
- How fast a rank rises, and what raises it.
- A route to an engineer, or the distance to one. `system_distance` gives a distance when asked.
- The engineer's system address and market id. The table holds the names only.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | Both tables are whole: every key used once, every required column filled, every offer's engineer and module group exist, no on-foot engineer has an offer, and each manifest entry names every column | `gamedata`: `TestTableIntegrity/engineers` and `/engineer_offers` |
| 2 | Every engineer has the three texts; the row in doubt is marked with its reason; the four rows Frontier's notes changed hold the corrected facts | `gamedata`: `TestEveryEngineerSaysHowToUnlock`; `TestUnsureEngineerRowsAreMarked`; `TestEngineerFactsOfAugust2024` with subtests `hero_ferrari`, `yarden_bond`, `wellington_beck`, `kit_fowler` |
| 3 | An engineer is found by id, and by a typed name, loosely; an unknown name gets the closest | `gamedata`: `TestEngineerByID` with subtests `ship_engineer`, `on_foot_engineer`, `unknown`; `TestFindEngineer` with subtests `exact`, `loose`, `nickname_left_out`, `unknown_gets_suggestions` |
| 4 | Offers are found by engineer and by module group, the highest grade first; an on-foot engineer has none; a pair in doubt carries its reason; a typed module group is matched loosely | `gamedata`: `TestEngineerOffers` with subtests `by_engineer`, `by_module_group_highest_grade_first`, `on_foot_engineer_has_none`, `pair_in_doubt_is_marked`; `TestFindModuleGroup` with subtests `exact`, `loose`, `unknown_gets_suggestions` |
| 5 | The list and each of the three shapes of a single line decode; a single line with a percentage decodes too | `journal`: `TestDecodeTable` with the new subtests `EngineerProgress_list`, `EngineerProgress_stage`, `EngineerProgress_stage_and_rank`, `EngineerProgress_rank`, `EngineerProgress_rank_with_percentage` |
| 6 | A list replaces everything held; an engineer it does not name is not met | `commander`: `TestEngineerListReplacesEverything` |
| 7 | A single line sets what it gives and keeps what it leaves out, in each of its three shapes; a line for an engineer not held adds an entry | `commander`: `TestEngineerSingleLineIsMerged` with subtests `stage_alone`, `stage_and_rank`, `rank_alone`, `engineer_not_held_is_added` |
| 8 | The percentage is that of the line that gave it, with its time; it is kept while the rank is unchanged, not known once a single line changes the rank without giving one, and set by a single line that gives one | `commander`: `TestRankProgressIsAsOfTheList` with subtests `from_the_list`, `kept_while_the_rank_is_unchanged`, `not_known_once_the_rank_changes`, `given_by_a_single_line` |
| 9 | An unknown stage is kept with a warning; an engineer in no table is kept with a warning; two commanders' progress is kept apart | `commander`: `TestUnknownEngineerStageIsKept`, `TestEngineerInNoTable`, `TestEngineersAreKeptByCommander` |
| 10 | The exported state, driven event by event, gives the rank the player had with an engineer just before a later line | `commander`: `TestStateGivesTheRankBeforeALine` |
| 11 | `engineers` maps a view and the tables to the specified output: short rows for all; full rows for the named; each filter alone and together; not met; a percentage that is not known; an on-foot engineer; a row and a pair in doubt, each with its warning; an engineer in no table; no list read yet | `statetools`: `TestEngineersBuildsOutput` with subtests `all_short_rows`, `named_engineers_are_full`, `status_filter`, `status_not_met`, `offers_filter`, `filters_together`, `percentage_not_known`, `on_foot_engineer_lists_no_offers`, `row_in_doubt`, `pair_in_doubt`, `engineer_in_no_table`, `no_list_read_yet` |
| 12 | A name that matches no engineer, and an `offers` that matches no module group, each get the closest names in an error result; more names than the limit are refused by the schema; the enum of `status` is the domain's | `statetools`: `TestEngineersUnknownName`, `TestEngineersUnknownModuleGroup`, `TestSchemaComesFromDomain/engineers` |
| 13 | The description meets the rules, says what the tool cannot know, and its example is a call the tool accepts; both largest answers fit the budget; only listed fields reach the model | `statetools`: `TestDescriptionRules/engineers`; `TestEngineersDescriptionSaysWhatItCannotKnow` with subtests `pinned_blueprints`, `percentage_is_as_of_login`, `invitation_can_lag`, `on_foot_offers`; `TestLargestAnswerFitsBudget/engineers` and `/engineers_named`; `TestOnlyListedFieldsReachTheModel/engineers` |
| 14 | EN1 to EN3 pass their `Check`, and each `Check` fails on an answer that breaks it; the stored folder is what its builder writes | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/EN1/`, `/EN2/` and `/EN3/`; `TestStoredJournalsMatchTheirBuilders`; `TestLiveChecksNeverCarryAValue` |
| 15 | In-process, on a fixed clock: the three scenarios pass and match their golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `EN1`, `EN2` and `EN3`, each (both), beside the thirty-seven earlier ones |
| 16 | The schema matches its golden file; the golden list of tools names thirteen; the tool is read-only and not open-world; the instructions name the tool's kind of question | `app`: `TestToolSchemasMatchGolden/engineers` and `/tool_list` (both); `TestToolAnnotations/engineers`; `TestInstructionsNameEveryTool`; `TestInstructionsRules`; `TestServerOffersExactlyTheQuestionedTools` (both); `TestEveryQuestionHasAScenario` |
| 17 | As a child process, the tool answers one scenario from its folder moved in time | `cmd/elite-mcp`: `TestProcess` with the new subtest `engineers_answers`, under both `newest` and `older` |
| 18 | Malformed input never panics | `journal`: `FuzzDecodeLine`, whose seeds now include the new lines |
| 19 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 20 | Live: every engineer in the real journals is in the table | `livecheck`: `TestLiveSymbols/engineers` |
| 21 | Live: every rank the game listed at a login equals the rank the server held just before it, and no engineer held is missing from a later list; the two replays of earlier cycles still pass | `livecheck`: `TestLiveEngineers`, `TestReplayMaterials`, `TestReplayLoadout` |
| 22 | Live, through the built program: the three scenarios each return without error and pass their `LiveCheck` | `cmd/elite-mcp`: `TestLiveState` with subtests `EN1`, `EN2` and `EN3`, beside those of earlier cycles |
| 23 | With the network: the engineers table agrees with FDevIDs, and the offers with coriolis-data, but for the differences the manifest lists | `livecheck`: `TestCrossCheck/engineers` and `/engineer_offers` |
| 24 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |
| 25 | The engineer check's comparison can fail: it passes a matching folder, reports each planted mismatch, and leaves out only what its rules name | `livecheck`: `TestLiveEngineersLogic` with subtests `matching`, `wrong_rank`, `engineer_held_and_not_listed`, `engineer_new_in_the_list_is_not_compared`, `first_list_is_set_aside` |

Suggested split, as a hint: the two tables with their cross-checks and the `NOTICE` credits; then the decoders and the progress rules with the live check; then the tool with its scenarios, the docs and the process and live tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 16 to 19 read the real journal folder of this PC, read-only. Step 20 uses the network: read-only fetches from raw.githubusercontent.com. No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A live step prints counts only, except that a symbol check or a cross-check also prints a game code its table lacks. If a live step fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- Step 21 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/gamedata -v`. The output has a `--- PASS:` line for every `gamedata` test named in criteria 1 to 4, including each subtest listed, and for `TestTableIntegrity/modules`, `/power_plants`, `/star_classes` and `/materials`. There is no `--- FAIL` line.
7. Run `go test ./internal/journal/... -v`. The output has a `--- PASS:` line for each of the five new subtests of `TestDecodeTable` named in criterion 5. There is no `--- FAIL` line.
8. Run `go test -count=1 ./internal/commander -v`. The output has a `--- PASS:` line for every `commander` test named in criteria 6 to 10, including each subtest listed. There is no `--- FAIL` line, and the time on the package's `ok` line is under 20 seconds.
9. Run `go test ./internal/statetools -v`. The output has a `--- PASS:` line for every `statetools` test named in criteria 11 to 13, including each subtest listed and each test or subtest whose name ends `/engineers` or `/engineers_named`. There is no `--- FAIL` line.
10. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 14 to 16; under both `/newest` and `/older` for `TestScenarios/EN1`, `/EN2` and `/EN3` and for each of the thirty-seven earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/EN1/`, `TestChecks/EN2/` and `TestChecks/EN3/`. There is no `--- FAIL` line.
11. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly four lines, each starting with `A`: `schemas/engineers.json`, and `scenarios/EN1.json`, `EN2.json` and `EN3.json`. No earlier tool's schema and no earlier scenario's golden output changed.
12. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test ./internal/livecheck -run 'Logic$' -v`. It needs no flag and reads no real journal. The output has a `--- PASS:` line for `TestLiveEngineersLogic` and for each subtest named in criterion 25, and no `--- FAIL` line. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed.
13. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/statetools ./internal/match`. Each of the five lines reports coverage of 85.0% of statements or more.
14. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
15. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `engineers_answers` and one `…_answers` subtest for each of the twelve earlier tools; and for `TestLiveStatePrintsNoValue`. There is no `--- FAIL` line.
16. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the six tests and for `TestLiveSymbols/engineers`, `/materials`, `/modules`, `/power_plants` and `/star_classes`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. Each line that starts `live symbols` has `unknown=0`, and the one for `engineers` has `seen=` followed by a number above 0. The line that starts `live engineers:` has `cases=` followed by a number above 0 and `matched=` followed by the same number. Record every `live` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -run '^TestReplay(Materials|Loadout)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestReplayMaterials` and for `TestReplayLoadout`, and no `--- SKIP` line. In the line that starts `replay materials:` and in the line that starts `replay loadout:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record both lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
18. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/EN1`, `/EN2` and `/EN3`, and for each subtest of earlier cycles (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`), and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took. If the output has the words `journal folder not found`, this step could not run; it has not failed.
19. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
20. Run `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`. Uses the network: read-only fetches from raw.githubusercontent.com. The output has a `--- PASS:` line for `TestCrossCheck/engineers` and `/engineer_offers`, and for `/materials`, `/modules` and `/power_plants`, and no `--- SKIP` line. The line that starts `cross-check engineers:` has `compared=38`, `unknown=0` and `differences=0`. The line that starts `cross-check engineer_offers:` has `compared=` followed by a number above 100, `unknown=0`, and the same number after `differences=` as after `accepted=`. Record every `cross-check` line in the results. If raw.githubusercontent.com cannot be reached, this step could not run; it has not failed.
21. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
22. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. No line names a file that ends in `.cs`. No line for a path outside `internal/gamedata/data/` names a file called `engineers.csv`, `modules.json` or `blueprints.json`: nothing fetched by a cross-check or read as a seed was left in the tree.
23. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
24. Run `grep -c "engineers" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 0. Then run `grep -c "^| EN[1-3] |" docs/acceptance-questions.md`. It prints `3`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `40`. Then run `grep -c "^### \`engineers\` (built)" docs/features.md`. It prints `1`. Then run `grep -c "EliteDangerousCore" NOTICE`, `grep -c "EDEngineer" NOTICE` and `grep -ci "permission is hereby granted" NOTICE`. Each prints `1` or more: both credits are there, and EDEngineer's MIT permission notice is kept.
