# Engineer rank rises in the engineering plan, and what raises a rank

**Promote:** yes. `engineering_plan`, `material_trade`, `engineers` and the roll replay are each complete when this plan is merged, and no text it ships promises later work.

## Goal

1. `engineering_plan` counts the player's rank with an engineer rising along the plan: the third roll of the grade equal to the rank raises it by one, and the rolls with one engineer count together over all entries, in the order the call gives them. Rolls and materials follow that one count.
2. A count that depends on a rise, or on a rank the server does not know, is marked an estimate. Every other count is exact, and says so.
3. Where the plan's own rolls cannot raise the rank to a grade, the answer names the entry to do first, or the extra rolls to make on another module, and keeps those extra rolls out of every total.
4. `material_trade` keeps materials for a plan by the same count, and says when that count is an estimate.
5. `engineers` says, in the row of an engineer asked for by name, what raises the player's rank with them.
6. The roll replay also checks the rank rule on the real journals, and fails when a rank rose later than the rule says.

## Background

- Today `gradeSteps` (`internal/engineering/plan.go`) counts each entry alone, at the rank the player has now, and a grade above that rank at the grade's own number. So a second module with the same engineer is counted as if the first had raised nothing: two modules from rank 1 to grade 5 come out at 50 rolls, where the rule gives 40. The answer then says that the rolls that raise the rank are not counted.
- The rule was measured on the journals of this PC (`docs/decisions.md`, "2026-12-25 — The plan set from cycle 45: station filters, carrier access, rank rises, statistics and faction reputation", points 7 to 11 and "What was measured"). No rank took more than three rolls of the grade equal to it. Some rose sooner. So a count by this rule can be too high and has not been seen too low, which is why it is called an estimate and never the game's rule.
- `RollsLeft` counts at one fixed rank. A rank can rise in the middle of a grade, and the rest of that grade is then rolled at the higher rank. The new count goes roll by roll.

## Read first

- `CLAUDE.md`, whole; and, word for word, the doc comments in `doc.go` of `engineering`, `gamedata`, `statetools`, `livecheck` and `scenarios`.
- `docs/decisions.md`, the section named above. The line "It is an exact count" in "The test with the game running" (2026-12-05) is changed by it.
- `internal/engineering/rolls.go` and `plan.go`, whole; `plan_test.go` (`at`, `everyoneAt5`, `fsdEntry`, and the tests named under "Traps"); `trade.go` where it takes what to keep.
- `internal/statetools/engineeringplan.go`, `planentries.go` (`planStandings`), `materialtrade.go`, `engineers.go`, whole. In their tests: `TestEngineeringPlanBuildsOutput`, `TestEngineeringPlanDescriptionSaysHowItCounts`, `rankRiseNoteOf`, `keptForPlanNoteOf`, `TestRankRiseTexts`, `largestEngineeringPlan`, `engineeringPlanFields`, `TestMaterialTradeBuildsOutput`, `largestMaterialTrade`, `TestEngineersBuildsOutput`, `largestEngineersNamed`, `engineersFields`; and `descriptionRules` in `status_test.go`.
- `internal/gamedata/engineers.go`, `data/engineers.tsv`, the `engineers` entry of `data/manifest.json`; `engineers_test.go` (`checkEngineerRows`), `table_test.go` (`TestLoadersRejectBadFiles`, its `engHead` and `eng`; `TestManifestNamesOnlyAllowedSourcesForCopies`); and the paragraph of `NOTICE` on EliteDangerousCore.
- `internal/livecheck/replay_rolls_test.go` and `replay_rolls_logic_test.go`, whole; `commander`'s `State.Place`, `State.Engineers` and `State.Commander`.
- `internal/scenarios/scenarios.go` (`EN1` to `EN3`, `EP1` to `EP4`, `TR1`), `livecheck.go` (`rankRiseNoteExactlyWhenMarked`, `aGradeIsMarked`, `noteExactlyWhen`), `livecheck_test.go`, `scenarios_test.go`, `journals_test.go` (`buildEngineersFolder`).
- `internal/app/rank_rise_e2e_test.go`; `cmd/elite-mcp/livestate_test.go` (`markedAnswer`) and `process_test.go` (`askEveryScenarioOf`, `askEachOfOneFolder`, `TestProcess`).

## Builds on

Written against `feat/searches` at `99db681`, which holds cycles 1 to 44, the open-source release (`cmd/pack`, `docs/tools.md`, the release workflow) and docs. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

It needs nothing from the plans merged just before it.

## What was measured

On 2026-12-25, in a clean checkout at `99db681`, unless said otherwise.

| Fact | Value |
|---|---|
| Rises in the real journals, by the rule's own count | 41: 37 on the third roll of the grade equal to the rank, 2 on the second, 2 with no such roll. No fourth such roll was made with the rank unchanged, and no login's list showed a rank unchanged after the third. |
| Rolls of a blueprint | 489: 420 at the engineer's own base when the names of system and base are compared without regard to capitals (340 when capitals count), 69 elsewhere. The player plays on, so these counts grow. No roll elsewhere was of a grade equal to a rank below 5. |
| How a grade goes on after a rise in the middle of it | After 35 of the 37 rises on the third roll, the next roll with that engineer was on the same module and went on with the same grade, part-way; after the other 2 it was on another module. The roll replay matched all 489 rolls with the step of the rank held just before each roll. So the progress reached is kept, and each later roll adds the step of the new rank. |
| Rolls of the grade equal to the rank, from nothing | 0.2, 0.4, 0.6, the rank rises, 0.85, 1: five, whatever count of such rolls the rank already had. |
| The rule's figures | Contract 2, worked out by hand and by a script. The script also tried 200,000 random plans in which a rank rises sooner than the rule says: none took more rolls. |
| Description of `engineering_plan` | 3,952 bytes today; 3,947 with the text of contract 6. The limit is under 4,000. |
| Description of `engineers` | 2,719 bytes today; about 2,900 with contract 8. |
| Largest answers, of 70,000 characters | `engineering_plan` 46,109, `engineers` 29,170, `material_trade` 9,709. |
| What raises a rank, by EliteDangerousCore at the manifest's pinned commit | A text for each of the 25 ship engineers, none for the 13 on foot. Contract 7 holds the facts checked; nothing needs to be fetched. |
| Coverage of statements | `engineering` 98.9%, `gamedata` 99.5%, `statetools` 97.3%, `scenarios` 95.8%, `app` 89.1%. |

Not known, and so said in the texts or left out:

- Whether a roll at a remote workshop, from a pinned blueprint, counts toward the rank. The journals hold none that could show it. The players' reading is that it does not.
- How many rolls the player has already made at the present rank. `RankProgress` does not move in thirds. The count assumes none.
- Whether a grade that is already full can be rolled again.

## What changes

| Path | What happens |
|---|---|
| `internal/engineering/rolls.go`, `plan.go`, `doc.go` | The rank rule and the one count (contracts 1 to 4). `GradesAboveRank` and `gradesAboveRank` go, with the comments that say a grade above the rank is counted at its own rank or that the rolls that raise a rank are not known. |
| `internal/engineering/rolls_test.go`, `plan_test.go` | `TestRankRisesAlongThePlan`, `TestEstimate`, `TestExtraRolls`, `TestDoFirst`, `TestSoonerRiseNeverTakesMore` new; the tests under "Traps" follow the new count. |
| `internal/gamedata/engineers.go`, `data/engineers.tsv`, `data/manifest.json`, `doc.go`, `engineers_test.go`, `table_test.go` | The column `how_rank_raised` and its field (contract 7). |
| `internal/statetools/engineeringplan.go` and its tests | The description, the schema texts, the two notes, the entry notes and the new fields (contracts 5 and 6). |
| `internal/statetools/planentries.go` | Its comments, if they say how a rank not known is counted. |
| `internal/statetools/materialtrade.go` and its tests | `kept_for_plan_note`: when it is given, its schema text and its words (contract 6). |
| `internal/statetools/engineers.go` and its tests | `how_to_raise_rank` and the description (contract 8). |
| `internal/statetools/status_test.go` | The words `TestDescriptionRules/engineering_plan` asks for: "lowest rank that allows it" becomes "third roll of the grade equal to it". |
| `internal/statetools/doc.go` | "Materials and engineers", "Engineering plans" and "Material trade". |
| `internal/livecheck/replay_rolls_test.go`, `replay_rolls_logic_test.go`, `doc.go` | The rank rule in the roll replay (contract 9). |
| `internal/scenarios/scenarios.go`, `livecheck.go`, `livecheck_test.go`, `scenarios_test.go`, `doc.go` | `EP5` and `EN4` new; `EP1` to `EP4` changed; the live rules (contract 10). |
| `internal/app/rank_rise_e2e_test.go` | `TestRankRiseNoteThroughTheReader` becomes `TestRankRisesThroughTheReader` (contract 10). |
| `internal/app/testdata/` | New: `scenarios/EP5.json`, `scenarios/EN4.json`. Written again: `scenarios/EN2.json`, `EN3.json`, `EP1.json`, `EP2.json`, `EP3.json`, `EP4.json`; `schemas/engineering_plan.json`, `engineers.json`, `material_trade.json`. |
| `cmd/elite-mcp/livestate_test.go`, `process_test.go` | `markedAnswer` gains the new fields; `TestProcess` gains the subtests `engineering_plan_answers/EP5` and `engineers_answers/EN4`. |
| `NOTICE`, `CLAUDE.md` ("When the game updates", step 4), `docs/tools.md`, `docs/features.md`, `docs/acceptance-questions.md` | Contract 11. |

Nothing changes in `internal/search`, `searchtools`, `spansh`, `journal`, `commander`, `match`, `upstream`, `config`, `toolkit`, `buildinfo` or `mcptest`, in `internal/app/app.go` (the server instructions), in `internal/archtest/rules_test.go`, in the stored journal folders, in `tool_list.json` (it holds names alone), in `README.md` or in the module files. The Commands block of `CLAUDE.md` stays as it is, since the rank check is part of `TestReplayRolls`. No tool, package or import row is added. The recipes, who is assumed as engineer, the start of an entry, the effect's one roll and `early_move_note`'s rule stay.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves otherwise), build what works, keep the need each contract states, and report in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not pin are yours to choose.

Pinned names, because the golden files, the checks, `CLAUDE.md` and the steps below meet at them: the fields `estimate` (of the plan and of an entry), `extra_rolls` with `grade` and `rolls`, `do_first`, `how_to_raise_rank`; the column `how_rank_raised`; the constants `rankRiseSentences` and `raisesRankSentence` of `statetools`; the line `replay rank rises:` and its seven figures; the scenario ids `EP5` and `EN4`; and the test names of the acceptance criteria.

### Invariants

- **Invariant:** the third roll of the grade equal to the player's rank with an engineer raises that rank by one, up to 5. The rolls with one engineer count together over the entries of a plan, in the order given. A roll of a lower grade and an experimental effect count for nothing. It is the owner's rule, measured on real journals. <!-- PROTECTED -->
- **Invariant:** with no rank to start from, the count starts at rank 1: an engineer not unlocked, an engineer whose progress is not known or for whom the journals give no rank, and an entry with no engineer to name, which is counted alone. Every engineer unlocked in the journals started there. <!-- PROTECTED -->
- **Invariant:** `engineering` counts a plan once, and `engineering_plan`'s rolls and materials and what `material_trade` keeps both come from that count. Two tools never count one plan differently. <!-- PROTECTED -->
- **Invariant:** a count is marked an estimate when a rise, or a rank that is not known, affects it, and a count not marked is exact. With the player's progress not known, every plan with a grade still to do is an estimate. A model passes an unmarked total on as a fact.
- **Invariant:** rolls that the plan's own entries do not give are in no total, no entry's `rolls` and no material. They are made on a module the plan does not hold.
- **Invariant:** no text says that the rank rule, or what raises a rank, is the game's or Frontier's, and none gives an amount for what raises a rank. The first is the server's own rule, the second the community's reading.
- **Invariant:** nothing the journal check prints is anything but a count, and its words are its own.

### 1. The count, in `engineering`

For each engineer the count holds the rank reached and how many rolls of the grade equal to it were made there, 0 to 2, and carries both from entry to entry.

- It starts at the player's rank with no roll made at it, or at rank 1. An engineer named in one entry and assumed in another is one engineer. A named engineer who is not unlocked is counted from rank 1 and shared between the entries that name them.
- A roll raises the grade's progress by `RollStep` at the rank held just before it. When it is the third of the grade equal to the rank, the rank then rises by one and the count of such rolls starts again. The progress reached is kept, and the next roll takes the step of the new rank. A grade is full by `ProgressTolerance`, as today.
- Which engineer is assumed is decided once, by the ranks the player has now, as today. It never depends on the order of the entries.
- **A grade the rank does not reach** (`rank_must_rise_first`): when an entry comes to a grade with rolls left and the rank counted so far is below it, the grade is marked, and the count goes on as if the rank had just risen to that grade, with no roll made at it. Later entries with that engineer are counted on from there. A finished grade has no row and no mark. Needed by the model, which reads the mark as "do something else first".
- The number of rolls that raise a rank, 3, is one exported constant. Needed by the replay, which tests the planner's own rule, and by the test that holds the texts' word "third" to it.
- `GradeRolls`, which decides `early_move_note`, is what the whole grade takes at the rank its first roll is counted at.
- `Needs` gives, from the same planning as `Plan`, the needs, whether the plan is an estimate, and how many grades are marked. Needed by `kept_for_plan_note`. On an error it gives none of them.

### 2. Figures the tests pin

"Third" is a grade a third done, 0.333333. Every plan is of one kind of module with one engineer.

| # | Entries, in order | Rank | Rolls by grade | Total | Estimate | Marked | Beside it |
|---|---|---|---|---|---|---|---|
| a | nothing to 5, twice | 1 | 5,5,5,5,5; 1,2,3,4,5 | 40 | both | none | |
| b | nothing to 3, nothing to 5 | 1 | 5,5,5; 2,3,4,5,5 | 34 | both | none | |
| c | nothing to 5, nothing to 3 | 1 | 5,5,5,5,5; 1,2,3 | 31 | both | none | |
| d | nothing to 5, twice | 3 | 3,4,5,5,5; 1,2,3,4,5 | 37 | both | none | |
| e | nothing to 5, twice | 5 | 1,2,3,4,5; the same | 30 | neither | none | |
| f | grade 3 at a third, to 5 | 3 | 4,5,5 | 14 | yes | none | the rank rises on the third roll of grade 3 |
| g | grade 3 at a third, to 5 | 4 | 3,5,5 | 13 | yes | none | |
| h | grade 3 at a third, to 5 | not known | 4,5,5 | 14 | yes | 3 | extra: 3 of grade 1, 3 of grade 2 |
| i | grade 3 full, to 5 | 3 | 5,5 | 10 | yes | 4 | extra: 3 of grade 3 |
| j | grade 4 full, to 5 | 1 or not known | 5 | 5 | yes | 5 | extra: 3 each of grades 1, 2, 3 and 4 |
| k | grade 4 at 0.6, to 5 | 4 | 2,5 | 7 | yes | 5 | extra: 1 of grade 4 |
| l | grade 3 at 0.8, to 4 | 1 | 1,5 | 6 | yes | 3 and 4 | extra: 3 of grade 1, 3 of grade 2, 2 of grade 3 |
| m | grade 3 full to 5, nothing to 3 | 3 | 5,5; 1,2,3 | 16 | both | 4 of the first | the first says to do the second first |
| n | the two of m, the other way round | 3 | 3,4,5; 5,5 | 22 | the second alone | none | |
| o | nothing to 3 | 3 | 3,4,5 | 12 | no | none | the rise in grade 3 changes no count |
| p | nothing to 1 | 1 | 5 | 5 | no | none | |
| q | nothing to 1 | not known | 5 | 5 | yes | none | |
| r | grade 3 at 0.8 to 3, nothing to 2 | 3 | 1; 3,4 | 8 | the second alone | none | the rank may already be two rolls on |

An entry from nothing never has a marked grade: each grade equal to the rank takes five rolls, and the third raises it. Marks come only from an entry that starts part-way, and at most its first two grades are marked.

### 3. When a count is an estimate

An entry is an estimate when it has a grade to do and any of these holds:

- the count of its engineer started from rank 1 for want of a rank;
- one of its grades is above the rank the player has now;
- one of its grades would take another number of rolls if the rank stayed as it is now, or if the rank had already had two such rolls when the plan began. The journals do not say how many it has had, and a rise can only lower a count, so comparing those two covers every case between them.

A plan is an estimate when one of its entries is. A plan of finished grades and effects alone is exact, whatever is known of the ranks.

### 4. What to do first

For each entry with a marked grade, exactly one of two:

- **`do_first`:** the first later entry, in the order given, with the same engineer that would have no marked grade if it were done just before this one, and after which this one would have none either. An entry with no engineer to name has none. An entry on the same fitted module is never named, since doing it first would change what this one starts from.
- **`extra_rolls`**, when there is no such entry: for each rank from the one reached to the one below the last marked grade, lowest first, that rank as the grade to roll, and how many such rolls the rank still wants, at most 3. The rolls the entry itself gives between two marked grades count, as row l shows.

Doing one entry first never adds a mark to another entry. It can raise, lower or keep the total, as rows m and n show, so the answer gives the totals of the order given and says to call again for the other.

### 5. The answer of `engineering_plan`

- `estimate`, a boolean beside `rolls_total`, absent with `entries`; and `estimate`, a boolean in every entry.
- `rank_rise_note`, given exactly when the plan's `estimate` is true.
- `extra_rolls`, a list of `{grade, rolls}`, or `do_first`, the label of the entry as its row gives it, in an entry with a marked grade; neither in any other.
- `engineer_rank` is left out when the journals give no rank with an unlocked engineer. Today it would say 0.

Needed by a model that must tell a fact from an estimate without reading prose, and by the live checks.

### 6. The texts

These are the planned words. Reword one only where it is not true of what was built or does not fit; keep what it says.

**`rankRiseSentences`**, in the description in place of the sentence that starts "A grade above the player's rank with the engineer is counted":

> The count lets the rank rise by one on the third roll of the grade equal to it, the rolls with one engineer taken together over the entries in the order given, and starts at rank 1 where the server knows no rank. estimate marks a count that rests on this, and rank_rise_note explains it. rank_must_rise_first marks a grade the rolls before it do not raise the rank to: do_first names the entry to do before it, or extra_rolls the rolls to make on another module, which no total counts.

**Words cut from the description first,** each still said in a schema text:

| Today | Becomes |
|---|---|
| "the materials the player holds and the player's ranks with the engineers from" | "the player's materials and ranks with the engineers from" |
| "starts from the engineering the module has: from its grade and progress when it has the same blueprint, and from nothing when another blueprint is replaced." | "starts from the module's grade and progress when it has the same blueprint, and from nothing otherwise." |
| "is started; the game may let the player move up one roll early on a grade of four or five rolls, which early_move_note says when it applies." | "is started; early_move_note says when the game may let the player move up one roll early." |
| "between two of one rank, and engineer_assumed says so; when none of them is unlocked, the entry is still planned and engineers_who_offer_it lists who to unlock." | "between two of one rank; when none is unlocked, engineers_who_offer_it lists who to unlock." |
| "is said, not refused: the player must gather and spend it in parts." | "is said, not refused." |

The description stays at or below its 3,952 bytes of today. The sentence that starts "Merc Coin, the cost of the blueprints of 2026", and the schema text of `merc_coin_total`, stay word for word.

**`rank_rise_note`:**

> The totals of this plan are an estimate, and so are the counts of each entry whose estimate is true. The player's rank with an engineer is counted as rising by one on the third roll of the grade equal to it, the rolls with one engineer counted together over the entries in the order given, and from rank 1 where the server knows no rank. A roll of a lower grade and an experimental effect are counted as raising nothing. That rule is the server's own: in the journals it was measured on, no rank took more than three such rolls to rise. The player's rank can be higher than counted, or rise sooner, by rolls already made or by other work for the engineer, and the plan can then take fewer rolls and materials. By the players' reading, a roll at a remote workshop, from a pinned blueprint, raises no rank.

and, when a grade is marked, after it:

> A grade marked rank_must_rise_first waits for a rank that the rolls before it do not reach: its entry names in do_first the entry to do before it, or lists in extra_rolls the rolls to make on another module, which the totals leave out. engineers, asked for an engineer by name, says what else raises the rank.

**Schema texts:**

| Field | Text |
|---|---|
| `rolls_total` | Every roll of every entry, the experimental effects included, counted as the full path: an estimate when estimate is true, and an exact count at the ranks the player has now otherwise. The rolls of an entry's extra_rolls are not among them. Absent with entries. |
| `estimate` of the plan | True when the estimate of an entry is true: the totals are then an estimate, and rank_rise_note says how they are counted. Absent with entries. |
| `estimate` of an entry | True when the entry's rolls depend on the player's rank with the engineer rising, or are counted from rank 1 because the server knows no rank of the player's. False when they are an exact count. |
| `rank_rise_note` | Present exactly when estimate is true: how the rank with an engineer is counted, and what can make the plan take fewer rolls and materials, or other rolls first. |
| `rank_must_rise_first` | True when the player's rank with the engineer, raised by the plan's rolls before this grade, is still below the grade: the grade is counted as if the rank had just risen to it, and do_first or extra_rolls of the entry says what raises it. Where the server knows no rank the count starts at rank 1, so the mark may not hold for the player. |
| `do_first` | The label of the entry to do before this one: its rolls raise the rank to the grades marked rank_must_rise_first. The counts are for the order given; call again with that entry before this one for the counts of that order. Present only when a grade is marked and a later entry with the same engineer raises the rank enough. |
| `extra_rolls` | The rolls that raise the rank to the grades marked rank_must_rise_first, at most: rolls to make first, with this engineer, on another module that stands at the grade given. They are not in rolls, rolls_total or materials. Present only when a grade is marked and do_first is absent. |
| `extra_rolls[].grade` | The grade to roll, equal to the rank it raises. |
| `extra_rolls[].rolls` | How many rolls of that grade raise the rank by one, at most: 1 to 3. |
| `engineer_rank` | The player's rank with engineer now, 1 to 5; the count can let it rise along the plan. Absent when engineer is not unlocked or the journals give no rank. |
| `kept_for_plan_note` | Present when the plan passed is an estimate, as engineering_plan says in estimate: what is kept for the plan is then an estimate too. |

**The entry notes on the rank.** The four of today say a grade is counted at its own rank, which becomes false. X is the engineer. The second sentence of the first two, and the whole of the next three, are given only when the entry has a grade to do:

| Case | Note |
|---|---|
| no engineer, progress not known | The player's progress with the engineers is not known, so none is assumed: engineers_who_offer_it lists who offers this to grade N. Its rolls are counted from rank 1 and apart from the other entries, and can be far fewer at the player's real rank. |
| no engineer, progress known | No engineer who offers this to grade N is unlocked: unlock one of engineers_who_offer_it. Its rolls are counted from rank 1 and apart from the other entries; name an engineer to count the rolls with them together. |
| X named, progress not known | The player's progress with the engineers is not known, so the count with X starts at rank 1, and the rolls can be far fewer at the player's real rank. |
| X named, not unlocked | X is not unlocked, so the count with X starts at rank 1. |
| X unlocked, no rank given | The journals give no rank with X, so the count starts at rank 1, and the rolls can be far fewer at the player's real rank. |
| a grade marked, `do_first` given | Do "LABEL" before this entry: its rolls raise the rank with X to the grades marked rank_must_rise_first. The counts here are for the order given; call again with the entries in that order for its counts. |
| a grade marked, `extra_rolls` given | The rolls before a grade marked rank_must_rise_first do not raise the rank with X to it: extra_rolls lists the rolls that would, to make first on another module, and no total counts them. ("with the engineer" where none is named) |

**`kept_for_plan_note`,** given exactly when the plan passed is an estimate and its needs were worked out:

> What is kept for the plan is an estimate, counted as engineering_plan counts it: the player's rank with an engineer rises along the plan, and starts at 1 where the server knows no rank. The plan can need less than is kept.

and, with N grades marked, after it: `It can also need more: engineering_plan marks N grades of it rank_must_rise_first, and says there what to do first.` ("1 grade")

### 7. What raises a rank, in `gamedata`

`engineers.tsv` gains the column `how_rank_raised` after `how_unlocked`, and `Engineer` its field. It holds these texts, the project's own words, for the 25 ship engineers, and is empty for the 13 on foot:

| Engineers | Text |
|---|---|
| Bill Turner, Didi Vatermann, Hera Tani, Lei Cheung, Liz Ryder, Marco Qwent, The Dweller, Tiana Fortune, Zacariah Nemo | Engineering modules at the workshop, and selling commodities at the base. |
| Chloe Sedesi, Elvira Martuuk, Felicity Farseer, Lori Jameson, Professor Palin, Ram Tah | Engineering modules at the workshop, and selling exploration data at the base. |
| Selene Jean | Engineering modules at the workshop, and selling commodities or exploration data at the base. |
| Broo Tarquin, Colonel Bris Dekker | Engineering modules at the workshop, and handing in bounty vouchers at the base. |
| Juri Ishmaak | Engineering modules at the workshop, and handing in bounty vouchers or combat bonds at the base. |
| The Sarge | Engineering modules at the workshop, and selling exploration data or handing in bounty vouchers at the base. |
| Tod 'The Blaster' McQuinn | Engineering modules at the workshop, and handing in Alliance bounty vouchers at the base. |
| Etienne Dorn, Marsha Hicks, Mel Brandon, Petra Olmanova | Engineering modules at the workshop; the source names nothing else. |

- The column may be empty, so the loader does not require it. `checkEngineerRows` requires a text for every ship engineer and none for an engineer on foot, and no digit in any.
- In the manifest it has `"source": "elitedangerouscore"` and the path `src/catalog/data/engineers.json`, and is not marked as written by hand: that takes two sources that agree, and there is one. Its note says: the field `reputation` of that conversion, `ReputationGain` in `Engineers.cs`; the facts alone, in the project's own words, no sentence copied; that the source calls crafting a major increase for every ship engineer, which is left out because the column gives no amounts; that it is one source's reading; and that the source has no text for the 13 on foot.
- `NOTICE`'s paragraph on EliteDangerousCore says that what raises the player's rank with each ship engineer was read from the same conversion. The table's header comment and `engineersDef`'s comment say it too.

Needed by `engineers`, which may state only what one source says, and by whoever reads the table at a later commit.

### 8. `engineers`

- `how_to_raise_rank`, in full rows alone, after `how_to_unlock`: the table's text; for an engineer on foot, `Not known: the source the server's table is read from says nothing of it for an engineer on foot.`; absent for an engineer the table does not hold. Which engineers have none is the table's; the sentence is `statetools`'.
- Its schema text: `Full rows only: what raises the player's rank with the engineer, by kind of activity and with no amounts. It is the community's reading, not the game's or Frontier's. For an engineer on foot it says that it is not known.`
- In the description, "what unlocks them," is followed by "what raises the player's rank with them,", and `raisesRankSentence` stands after the sentence on on-foot engineers: `What raises the rank is the community's reading, in kinds of activity and with no amounts; for an on-foot engineer it is not known. `

### 9. The rank rule in the roll replay

`TestReplayRolls` keeps its two lines and what they count, and prints a third:

`replay rank rises: rises=<n> on_third=<n> sooner=<n> no_roll=<n> late=<n> rolls_at_base=<n> elsewhere=<n>`

- **A roll at the base** is a roll of a blueprint, not of an effect, made while `State.Place()` puts the player in the `System` and at the `Base` that `gamedata` gives for the roll's engineer, compared without regard to capitals. Every other such roll is `elsewhere`, one whose place or engineer is not known among them. The two add up to every roll of a blueprint.
- **Counted:** the rolls at the base of the grade equal to the rank held just before the roll, below rank 5, since that rank last changed, for each commander and engineer apart. A login's list that gives the same rank again does not start the count again.
- **A rise** is a rank higher than the one held before, from either line the game writes engineer progress in. It is `on_third`, `sooner` (one or two such rolls) or `no_roll` by that count. The first rank held for an engineer is no rise.
- **`late`** counts each rank that had not risen after its third such roll, once, seen at the next such roll at the base or in the next login's list. A rise that follows is in `rises` and in none of the three.
- The test fails when `late` is above 0, and when there is no `on_third` at all. A roll elsewhere is never judged: whether it counts is not known.
- The three-roll figure is `engineering`'s constant.

**The hand-built folders** (`TestReplayRollsLogic`) show each figure, and that it can fail: `a_rise_on_the_third_roll`; `a_fourth_roll_with_no_rise_is_late`; `a_login_list_with_no_rise_after_the_third_is_late`; `a_login_between_the_rolls_keeps_the_count`; `a_sooner_rise_is_not_late`; `a_rise_with_no_roll`; `a_roll_elsewhere_is_set_aside`, with three rolls of the grade equal to the rank elsewhere and no rise, not late; `a_base_in_other_capitals_is_the_base`; `lower_grades_and_effects_do_not_count`; `rank_rises_line`. Engineers and bases are the game's own; ranks, times and progress are made up.

Needed because no other check holds the rule against the game, and because an update can change it.

### 10. Scenarios and the tests through the program

- **`EP5`**, `engineering_plan`, folder `engineers`: "I want two frame shift drives at grade 5 Increased Range from Felicity Farseer. How many rolls will both take?" Two entries, `module_kind` frame shift drive, that engineer, labels `first drive` and `second drive`. It asserts rolls by grade 3,4,5,5,5 and 1,2,3,4,5, no grade marked, `estimate` true in both entries and in the plan, `rolls_total` 37, `rank_rise_note` given, and neither `extra_rolls` nor `do_first`. (Row d.)
- **`EN4`**, `engineers`, folder `engineers`: "What raises my rank with Felicity Farseer, and with Domino Green?" with both in `names`. It asserts exactly those two rows, Farseer's `how_to_raise_rank` naming exploration data, and Green's, who works on foot, starting "Not known".
- **`EP1`, `EP2`, `EP4`:** the same figures as today, with `estimate` false in every entry and in the plan and no `rank_rise_note`: every engineer of their folders is at rank 5. **`EP3`:** still 3,4,5,5,5 and 22, but no grade marked, `estimate` true, and the note given. `EN2` and `EN3` keep their checks. `TR1` passes no plan and keeps its golden file.
- `TestChecks` gains for `EP5` the wrong answers `counted_apart` (44 rolls) and `not_marked_an_estimate`, and for `EN4` `on_foot_left_blank`.
- **The live rules** of `EP1` to `EP5`, which carry no value: `estimate` is a boolean of the plan and of each entry unless the plan is not known; the plan's is true exactly when an entry's is; `rank_rise_note` is a text exactly when the plan's is true; an entry with a marked grade is an estimate and has exactly one of `extra_rolls`, a list of rows each with a `grade` of 1 to 4 and `rolls` of 1 to 3, and `do_first`, a text; an entry with none marked has neither. They replace `rankRiseNoteExactlyWhenMarked`. `EN4`'s asks for a `how_to_raise_rank` text in every row, and never for a number of rows.
- **`markedAnswer`** is one answer that must pass every scenario's live check, and it holds one row of `engineers`: so `EN4` may not ask for two. It gains `how_to_raise_rank` in that row, `estimate` in the plan and in both entries, and `extra_rolls` in the entry whose grade is marked.
- **`TestProcess`** asks `EP5` and `EN4` in subtests of those names under `engineering_plan_answers` and `engineers_answers`, on both paths. `askEveryScenarioOf` already asks every scenario of the folder, but in no subtest of its own.
- **`TestRankRisesThroughTheReader`** (`app`), on folders `journaltest` builds, on both paths: `engineering_plan` and `material_trade` at rank 3, each with its note; `rank_5_is_exact` for both tools; `two_entries_share_the_rank`; `extra_rolls` and `do_first` on a loadout whose drive is at grade 3, full (rows i and m); `progress_not_known`, a login with no engineer list.
- **`TestLargestAnswerFitsBudget/engineering_plan`:** an entry from nothing has no mark, so the largest plan the test builds no longer reaches the new fields. It adds room for them: every entry with a label of the most characters in `do_first`, `extra_rolls` of four rows and the longest notes, and the plan with `rank_rise_note` whole. If that does not fit 70,000, stop and report; no field is dropped and the budget is not raised.

### 11. Docs

- **`internal/engineering/doc.go`:** the paragraph on the plan states the rank rule, in the words "third roll of the grade equal to the rank", where a count starts, how it goes on after a rise in a grade, what an estimate is, the mark, what to do first, and what `Needs` gives; `GradesAboveRank` goes.
- **`internal/gamedata/doc.go`:** beside how each engineer is found, invited and unlocked, "what raises the player's rank with a ship engineer", from EliteDangerousCore alone.
- **`internal/statetools/doc.go`:** `estimate`, `extra_rolls`, `do_first`, when each note is given, `rankRiseSentences` and `raisesRankSentence`; the clause "no estimate of them is given" goes.
- **`internal/livecheck/doc.go`:** both paragraphs on the roll replay say what the line `replay rank rises:` counts, what is set aside and when it fails.
- **`internal/scenarios/doc.go`:** `EP5` and `EN4` on the folder `engineers`, and what the live rules of a plan ask.
- **`CLAUDE.md`, step 4 of "When the game updates",** after the clause on `exobiology_log`'s five sentences and before "In `searchtools`:": the texts that state the rank rule of `engineering`, `rankRiseSentences`, `rank_rise_note` and `kept_for_plan_note`, read again with the line `replay rank rises:` of the roll replay on a journal of the new build; and `raisesRankSentence` with the column `how_rank_raised` of the engineers table, read again at a newer commit of EliteDangerousCore. No package rule goes into `CLAUDE.md`.
- **`docs/tools.md`:** in `engineering_plan`, the clause "and a note when a grade is above the player's rank with the engineer, since the totals then leave out the rolls that raise the rank" gives way to the rule, in the words "third roll of the grade equal to the rank", the estimate, what to do first and the extra rolls; in `material_trade`, that the plan is counted the same way and that what is kept can be an estimate; in `engineers`, what raises the player's rank, the community's reading, not known on foot.
- **`docs/features.md`,** the row of the engineering planner: that the rank rule, a rise on the "third roll of the grade equal to the rank", is the server's own and the game may raise a rank sooner; that the rolls already made at a rank are not known; and that whether a full grade can be rolled again is not known, so no such roll is counted.
- **`docs/acceptance-questions.md`:** `EP5` and `EN4`, the questions word for word; the right-hand text of `EP3`, which speaks of grades above the rank and of totals that leave rolls out, says that the rank rises along the plan and the total is an estimate.

## Traps

- No test, rule or Validation step is weakened to get a pass, and a failure caused by something outside the repository is reported, not worked around.
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **No personal data enters the repository:** no commander name, account id, ship name, visited system, engineer the player dealt with, rank, or real journal line, in code, fixtures, docs, commit messages or pull request text. An engineer's name is a game fact and may stand in a fixture; every rank and progress there is made up. <!-- PROTECTED -->
- **A wrong tool description is a defect, not a nit.** Every sentence a model reads must be true of what was built in every case. Walk each through: rank 5; a rise with and without a mark; progress not known; an engineer not unlocked; no engineer to name; an entry with nothing to do; `do_first` and `extra_rolls`.
- **`rank_must_rise_first` no longer means "above the player's rank".** `EP3` has grades above the rank and no mark. A reviewer who asks for the marks back is asking for the old meaning.
- **`RollsLeft` cannot express a rise in the middle of a grade.** Do not call it once with the old rank and once with the new. Its own contract and tests stay.
- **The comparison with two rolls already made (contract 3) is deliberate.** Without it, row r's second entry would be called exact and could be too high.
- **Do not judge a roll away from the base.** A rank that did not rise after such rolls is no failure.
- **Two entries on one fitted module** are planned each from the module as it is, as today. This plan does not refuse or join them.
- **Copy no sentence from EliteDangerousCore,** and fetch nothing: the table of contract 7 is checked against the source.
- **Tests that fail on purpose** until they follow this plan. Look for others before the first full run.
  - `engineering`: `TestGradeAboveTheRank`, `TestGradesAboveTheRankAreCounted`, `TestWhichEngineer/none_unlocked` (its marks; its rolls stay), `TestNeedsAgreesWithPlan`, `TestPlanChangesNoArgument` and `TestExperimentalEffectIsOneRoll/no_agreed_recipe` where they take what `Needs` returns.
  - `gamedata`: `TestLoadersRejectBadFiles` (the engineers header), `TestTableIntegrity/engineers` until the manifest names the column.
  - `statetools`: in `TestEngineeringPlanBuildsOutput` `none_unlocked`, `rank_must_rise_first`, `rank_rise_note`, `rank_rise_note_of_one_grade`, `rank_rise_note_when_progress_is_not_known` and `engineers_not_known`; `TestEngineeringPlanDescriptionSaysHowItCounts` `full_path_and_note`, `engineer_assumed` and `grade_above_rank`; `TestRankRiseTexts`, whose loop of words no text says was written for the old meaning; `TestMaterialTradeBuildsOutput/kept_for_plan_note`; `TestDescriptionRules/engineering_plan`; the three lists of fields; `TestEngineersBuildsOutput/named_engineers_are_full`; and `largestEngineeringPlan`, which expects every grade marked.
  - `app`: `TestToolSchemasMatchGolden` for the three tools, `TestScenarios` for `EN2`, `EN3` and `EP1` to `EP4`, `TestRankRiseNoteThroughTheReader`, `TestEveryQuestionHasAScenario` until the file and the scenarios agree.
  - `scenarios`: the cases of `EP1` to `EP4` in `TestChecks` and `TestLiveChecks`. `cmd/elite-mcp`: `TestLiveStatePrintsNoValue` until `markedAnswer` follows.
- **Tests that must pass unchanged:** `TestRollsForGrade`, `TestRollsLeft`, `TestWhereAnEntryStarts`, `TestScenarioPlans`, `TestPlanTotals`, `TestEarlyMoveNote`, `TestExperimentalEffectIsOneRoll` (`engineering`), the last except for the one call of `Needs` in its subtest `no_agreed_recipe`, which takes what `Needs` returns by contract 1 while every assertion of the test stays word for word; `TestEngineeringPlanBuildsOutput/merc_coin` and `TestEngineeringPlanDescriptionSaysHowItCounts/merc_coin`; every case of `TestReplayRollsLogic` that exists; the figures of `EP1`, `EP2`, `EP4` and `TR1`.
- **The shell.** Every `go build` and `go test` is in the foreground with a timeout of 600000 ms. No `go test -race`. A build to run is `bin/elite-mcp-dev.exe`.
- **The owner's programs.** `elite-mcp.exe` and `elite-mcp-stable.exe` may be running. Never stop them and never build to either path.

## Out of scope

- The Merc Coin words of `engineering_plan`: the description's sentence and the schema text of `merc_coin_total` stay as they are.
- Rolling a grade that is already full: whether the game allows it is not known.
- What a roll of a lower grade adds to a rank: no source or measurement settles it.
- Finding the best order of the entries, or counting in another order than the one given: the answer names one entry to do first and the caller asks again.
- Taking the percentage of `engineers` into the count: it does not give the rolls left.
- Rises by selling goods or data in the count: no amounts are known.
- What raises the rank with an engineer on foot, and suits and hand weapons.
- `docs/status.md`, `docs/decisions.md`, `docs/feature-requests.md`, `docs/plans/` and `docs/research/`: the session writes the record of the run after it.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | The count follows the rank rule over the entries, in rolls and materials. | `TestRankRisesAlongThePlan` (`engineering`, new) with the subtests `two_modules_from_rank_1`, `grade_3_then_grade_5`, `grade_5_then_grade_3`, `two_modules_from_rank_3`, `a_rise_inside_a_grade`, `rank_5_never_rises`, `lower_grades_and_effects_count_for_nothing`, `two_engineers_count_apart`, `named_and_assumed_count_together`, `not_unlocked_counts_from_rank_1`, `no_rank_given_counts_from_rank_1`, `no_engineer_counts_alone`, `materials_follow_the_rolls` |
| 2 | An estimate is marked where a rise or an unknown rank affects the count, and nowhere else. | `TestEstimate` (`engineering`, new) with `rank_5_is_exact`, `a_rise_that_changes_no_count_is_exact`, `a_rise_affects_a_later_entry`, `a_grade_above_the_rank`, `a_rank_that_may_rise_sooner`, `no_rank_marks_even_grade_1`, `effects_alone_are_exact` |
| 3 | A sooner rise never takes more rolls. | `TestSoonerRiseNeverTakesMore` (`engineering`, new), over every rank, count of rolls made, start and target of one entry, and over generated plans |
| 4 | Extra rolls and the entry to do first are named by contract 4. | `TestExtraRolls` (`engineering`, new) with `a_full_grade_at_the_rank`, `part_of_the_rolls_are_the_entrys_own`, `several_ranks`, `two_grades_marked`, `in_no_total`; `TestDoFirst` (new) with `a_later_entry_raises_the_rank`, `done_first_nothing_is_marked`, `an_entry_that_would_be_marked_itself`, `another_engineer`, `the_same_fitted_module`, `no_engineer_to_name`, `never_adds_a_mark`, over generated plans |
| 5 | `Needs` and `Plan` agree, with rises, marks and unknown ranks. | `TestNeedsAgreesWithPlan` with the new subtests `ranks_that_rise`, `grades_marked`, `ranks_not_known`; `TestMaterialTradeBuildsOutput/kept_for_plan_is_the_plans_need` (`statetools`, new) |
| 6 | The answer has the fields and notes of contracts 5 and 6, in every case. | `TestEngineeringPlanBuildsOutput` with the new subtests `two_entries_share_the_rank`, `extra_rolls`, `do_first`, `exact_when_no_rise_affects_it`, `engineer_not_unlocked`, `no_rank_given`, and the changed `rank_rise_note_when_progress_is_not_known`; `TestMaterialTradeBuildsOutput/kept_for_plan_note` and `/no_note_when_the_count_is_exact` (new) |
| 7 | The texts say contract 6 word for word, and nothing that was not measured. | `TestRankRiseTexts` with the new subtests `estimate`, `rank_must_rise_first`, `extra_rolls_and_do_first`, `entry_notes`, `third_is_the_rule`, `never_the_games_rule`; `TestEngineeringPlanDescriptionSaysHowItCounts/rank_rises` (new) and `/merc_coin`; `TestDescriptionRules/engineering_plan` |
| 8 | The table holds contract 7. | `TestWhatRaisesTheRank` (`gamedata`, new) with `every_ship_engineer`, `none_on_foot`, `no_amounts`, `the_activities_of_each`; `TestTableIntegrity/engineers`; `TestManifestNamesOnlyAllowedSourcesForCopies`; Validation step 9 |
| 9 | `engineers` says what raises the rank, whose reading it is, and that it is not known on foot. | `TestEngineersBuildsOutput/what_raises_the_rank` and `TestEngineersDescriptionSaysWhatItCannotKnow/what_raises_the_rank` (`statetools`, new) |
| 10 | The largest answers fit, and only listed fields reach the model. | `TestLargestAnswerFitsBudget` and `TestOnlyListedFieldsReachTheModel` for the three tools |
| 11 | The replay judges the rule, can fail, and passes on the real journals. | `TestReplayRollsLogic` with the ten subtests of contract 9; Validation step 15 |
| 12 | The scenarios pass in process, as a child process and on the owner's journals, and only the golden files named change. | `TestScenarios/EP5` and `/EN4`, `TestRankRisesThroughTheReader`, `TestChecks`, `TestLiveChecks`; Validation steps 12 and 14 |
| 13 | No other package, import row or instruction changes, and the old words are gone. | Validation steps 6, 7 and 13 |
| 14 | The docs say what is built. | Validation step 20 |

## Suggested split

A hint for the decomposer. B needs A and C; D needs only the constant of A; E needs all.

| Part | Files | True when done | Tier |
|---|---|---|---|
| A. The count | `internal/engineering` | Criteria 1 to 4, and `Needs` in 5 | Opus: it decides how the rule plays out at every edge |
| B. The words | `internal/statetools` | Criteria 5 to 7, 9 and 10 | Opus: every sentence is read by a model and must be true in each case |
| C. The table | `internal/gamedata`, `NOTICE` | Criterion 8 | Sonnet, high: one column on the pattern of `how_unlocked`, its texts and note given in contract 7 |
| D. The replay | `internal/livecheck` | Criterion 11 | Opus: it decides what counts as a failure of the rule on private journals |
| E. Scenarios, the reader, the program and docs | `internal/scenarios`, `internal/app`, `cmd/elite-mcp`, `CLAUDE.md`, `docs/` | Criteria 12 to 14 | Opus: live rules that carry no value, and docs a model reads |

## Manual checks after the run

1. **In Claude Desktop,** ask "How many rolls to take two frame shift drives to grade 5 Increased Range with an engineer I am at rank 1 or 2 with?" The reply gives one total, calls it an estimate, and does not call the rule the game's.
2. **In Claude Desktop,** ask "What raises my rank with Domino Green?" The reply says that it is not known.
3. **In the game,** at the next engineer below rank 5: note the rank, make rolls of the grade equal to it at the engineer's own base, and see that the rank rises on the third at the latest.

The PR description must carry all of this section.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network. Nothing a search runs through changes, so the live tests against Spansh and the cross-check of the tables are not among the steps.
- Where a step compares with `origin/feat/searches`, it uses the branch as the checkout already has it. It was fetched when this cycle's worktree was made, so each line a comparison prints is of this cycle's change.
- Steps 14 to 17 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state, and none commits or changes a tracked file.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real files prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any value from a journal into a result, a comment or a commit.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's own programs and may be running. No step looks for them, stops them or builds to their paths.
- Step 18 fails if any `elite-mcp-dev.exe` or `elite-mcp.test.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/search internal/searchtools internal/spansh internal/journal internal/commander internal/match internal/upstream internal/config internal/toolkit internal/buildinfo internal/mcptest internal/archtest/rules_test.go internal/app/app.go internal/scenarios/testdata cmd/pack README.md go.mod go.sum`. It exits 0 and prints nothing.
7. Run `grep -rnE 'GradesAboveRank|gradesAboveRank|no estimate of them|lowest rank that allows it' internal cmd --include=*.go --include=*.json`. It prints nothing (`grep` then exits 1, which is expected). Then run `grep -rnE 'How many rolls raise a rank is not known|the totals then leave out the rolls that raise the rank|the note that the totals leave out the rolls' docs/tools.md docs/features.md docs/acceptance-questions.md`. It prints nothing, in the same way.
8. Foreground, timeout 600000 ms. Run `go test ./internal/engineering -count=1 -v -run '^(TestRankRisesAlongThePlan|TestEstimate|TestSoonerRiseNeverTakesMore|TestExtraRolls|TestDoFirst|TestNeedsAgreesWithPlan|TestScenarioPlans|TestRollsForGrade|TestRollsLeft|TestEarlyMoveNote|TestPlanTotals)$'`. The output has a `--- PASS:` line for each of the eleven tests; for these subtests of `TestRankRisesAlongThePlan`: `two_modules_from_rank_1`, `grade_3_then_grade_5`, `grade_5_then_grade_3`, `two_modules_from_rank_3`, `a_rise_inside_a_grade`, `rank_5_never_rises`, `lower_grades_and_effects_count_for_nothing`, `two_engineers_count_apart`, `named_and_assumed_count_together`, `not_unlocked_counts_from_rank_1`, `no_rank_given_counts_from_rank_1`, `no_engineer_counts_alone` and `materials_follow_the_rolls`; of `TestEstimate`: `rank_5_is_exact`, `a_rise_that_changes_no_count_is_exact`, `a_rise_affects_a_later_entry`, `a_grade_above_the_rank`, `a_rank_that_may_rise_sooner`, `no_rank_marks_even_grade_1` and `effects_alone_are_exact`; of `TestExtraRolls`: `a_full_grade_at_the_rank`, `part_of_the_rolls_are_the_entrys_own`, `several_ranks`, `two_grades_marked` and `in_no_total`; of `TestDoFirst`: `a_later_entry_raises_the_rank`, `done_first_nothing_is_marked`, `an_entry_that_would_be_marked_itself`, `another_engineer`, `the_same_fitted_module`, `no_engineer_to_name` and `never_adds_a_mark`; and of `TestNeedsAgreesWithPlan`: `ranks_that_rise`, `grades_marked` and `ranks_not_known`. There is no `--- FAIL` line.
9. Foreground, timeout 600000 ms. Run `go test ./internal/gamedata -count=1 -v -run '^(TestWhatRaisesTheRank|TestEveryEngineerSaysHowToUnlock|TestTableIntegrity|TestLoadersRejectBadFiles|TestManifestNamesOnlyAllowedSourcesForCopies)$'`. The output has a `--- PASS:` line for each of the five tests, for `TestTableIntegrity/engineers`, and for `TestWhatRaisesTheRank/every_ship_engineer`, `/none_on_foot`, `/no_amounts` and `/the_activities_of_each`, and no `--- FAIL` line. Then run `grep -v '^#' internal/gamedata/data/engineers.tsv | tr -d '\r' | awk -F'\t' 'NR==1{for(i=1;i<=NF;i++) if($i=="how_rank_raised") c=i; next} c && $6=="no" && $c!=""{s++} c && $6=="yes" && $c!=""{f++} END{print s+0, f+0}'`. It prints `25 0`. Then run `grep -A4 '"how_rank_raised"' internal/gamedata/data/manifest.json`. The lines printed hold `"source": "elitedangerouscore"`. Then run `tr -s '\n ' ' ' < NOTICE | grep -c "what raises the player's rank"`. It prints `1`.
10. Foreground, timeout 600000 ms. Run `go test ./internal/statetools -count=1 -v -run '^(TestEngineeringPlanBuildsOutput|TestRankRiseTexts|TestEngineeringPlanDescriptionSaysHowItCounts|TestMaterialTradeBuildsOutput|TestEngineersBuildsOutput|TestEngineersDescriptionSaysWhatItCannotKnow|TestDescriptionRules|TestOnlyListedFieldsReachTheModel|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the nine tests; for `TestEngineeringPlanBuildsOutput/two_entries_share_the_rank`, `/extra_rolls`, `/do_first`, `/exact_when_no_rise_affects_it`, `/engineer_not_unlocked`, `/no_rank_given`, `/rank_rise_note_when_progress_is_not_known` and `/merc_coin`; for `TestRankRiseTexts/rank_rise_note`, `/rolls_total`, `/kept_for_plan_note`, `/estimate`, `/rank_must_rise_first`, `/extra_rolls_and_do_first`, `/entry_notes`, `/third_is_the_rule` and `/never_the_games_rule`; for `TestEngineeringPlanDescriptionSaysHowItCounts/rank_rises` and `/merc_coin`; for `TestMaterialTradeBuildsOutput/kept_for_plan_note`, `/kept_for_plan_is_the_plans_need` and `/no_note_when_the_count_is_exact`; for `TestEngineersBuildsOutput/what_raises_the_rank` and `TestEngineersDescriptionSaysWhatItCannotKnow/what_raises_the_rank`; and for the subtests `/engineering_plan`, `/engineers` and `/material_trade` of each of `TestDescriptionRules`, `TestOnlyListedFieldsReachTheModel` and `TestLargestAnswerFitsBudget`. There is no `--- FAIL` line. Of the lines that hold `largest answer:`, the largest that `engineeringplan_test.go` logs gives a number above 47000 and not above 70000. Record it in the results.
11. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -v -run '^TestReplayRollsLogic$'`. The output has a `--- PASS:` line for the test and for its subtests `a_rise_on_the_third_roll`, `a_fourth_roll_with_no_rise_is_late`, `a_login_list_with_no_rise_after_the_third_is_late`, `a_login_between_the_rolls_keeps_the_count`, `a_sooner_rise_is_not_late`, `a_rise_with_no_roll`, `a_roll_elsewhere_is_set_aside`, `a_base_in_other_capitals_is_the_base`, `lower_grades_and_effects_do_not_count`, `rank_rises_line`, `matching`, `wrong_rise` and `lines`, and no `--- FAIL` line. The real journal folder is not read.
12. Foreground, timeout 600000 ms. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestInstructionsAreSent|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestRankRisesThroughTheReader|TestLogHoldsCountsAndNoJournalValue|TestChecks|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders|TestOnlyStateScenariosHaveALiveCheck)$'`. The output has a `--- PASS:` line for each of the fifteen tests; for `TestScenarios/EP1`, `/EP2`, `/EP3`, `/EP4`, `/EP5`, `/EN2`, `/EN3`, `/EN4` and `/TR1`; and for `TestRankRisesThroughTheReader/engineering_plan`, `/material_trade`, `/rank_5_is_exact`, `/two_entries_share_the_rank`, `/extra_rolls`, `/do_first` and `/progress_not_known`. There is no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/tool_list.json`. It prints exactly three lines, each starting with `M`: for `engineering_plan.json`, `engineers.json` and `material_trade.json`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly eight lines: two starting with `A`, for `EN4.json` and `EP5.json`, and six starting with `M`, for `EN2.json`, `EN3.json`, `EP1.json`, `EP2.json`, `EP3.json` and `EP4.json`. (A file not yet committed is not listed; if the cycle's work is not committed, run `git add -N internal/app/testdata` first.) Then run `grep '"description": "Works out what an engineering plan' internal/app/testdata/schemas/engineering_plan.json | wc -c`. It prints a number not above `3990`. Then run `grep -c 'Merc Coin, the cost of the blueprints of 2026, is shown and not compared with anything the player holds, because the server cannot read it\. ' internal/app/testdata/schemas/engineering_plan.json` and `grep -c 'It is not compared with what the player holds, which the server cannot read\.' internal/app/testdata/schemas/engineering_plan.json`. Each prints `1`.
13. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then, foreground, timeout 600000 ms, run `go test -cover ./internal/engineering ./internal/gamedata ./internal/statetools ./internal/scenarios`. The lines report coverage of 97.0% of statements or more for `engineering` and `gamedata`, 95.0% or more for `statetools`, and 90.0% or more for `scenarios`.
14. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these three, which do not depend on each other and may run at the same time in one tool call: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe`, `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^older$' -v -args -exe=bin/elite-mcp-dev.exe`, and `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp-dev.exe`. The outputs have a `--- PASS:` line for every subtest under `TestProcess/newest` and under `TestProcess/older`, among them, under each, `engineering_plan_answers/EP3`, `engineering_plan_answers/EP5` and `engineers_answers/EN4`, and for the three other tests named, and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for every state scenario, among them `EP5` and `EN4`, each of which also has a line that holds `live state:` and ends in `pass`; there is no `--- SKIP` line and no `--- FAIL` line. If the output has the words `journal folder not found`, this step could not run; it has not failed.
15. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^TestReplayRolls$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestReplayRolls`, no `--- SKIP` line and no `--- FAIL` line; a line that holds `replay rolls: cases=` on which `cases=` and `matched=` give the same number, 489 or more; and a line that holds `replay rank rises:` on which `late=0`, `rises=` gives 41 or more, `on_third=` 37 or more, `rolls_at_base=` 420 or more and `elsewhere=` 69 or more, and `rises=` equals `on_third=`, `sooner=` and `no_roll=` added up. When this plan was written the folder gave 41, 37, 2, 2, 0, 420 and 69. Record the line in the results. If the test says the journal folder was not found, this step could not run; it has not failed.
16. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, in the foreground with a timeout of 600000 ms; each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line, and the second command's output has a `--- PASS:` line for each of the six replays it names. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Traps". If the test says the journal folder was not found, this step could not run; it has not failed.
18. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
20. Each command here joins the wrapped lines of a doc comment and prints `1`: ``sed -n 's#^//[ ]\{0,1\}##p' internal/engineering/doc.go | tr '\n' ' ' | grep -c 'third roll of the grade equal to the rank'``; ``sed -n 's#^//[ ]\{0,1\}##p' internal/gamedata/doc.go | tr '\n' ' ' | grep -c "what raises the player's rank"``; ``sed -n 's#^//[ ]\{0,1\}##p' internal/livecheck/doc.go | tr '\n' ' ' | grep -c 'replay rank rises:'``. Then run `grep -c "rankRiseSentences" internal/statetools/doc.go CLAUDE.md` and `grep -c "raisesRankSentence" internal/statetools/doc.go CLAUDE.md`. Each of the four lines printed ends in a number of 1 or more. Then run `grep -c "replay rank rises:" CLAUDE.md`, `grep -c "EP5" internal/scenarios/doc.go` and `grep -c "EN4" internal/scenarios/doc.go`. Each prints `1` or more. Then run `grep -c "third roll of the grade equal to the rank" docs/tools.md docs/features.md`. Each of the two lines ends in a number of 1 or more. Then run `grep -c "raises the player's rank" docs/tools.md`. It prints `1` or more. Then run `grep -cE "^\| (EP5|EN4) \|" docs/acceptance-questions.md`. It prints `2`.
