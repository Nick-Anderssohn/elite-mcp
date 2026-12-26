# Two state tools: `career_statistics` and `faction_reputation`

**Promote:** yes — both tools are whole when this merges, every sentence they make untrue is changed in the same cycle, and nothing they ship names or needs a later plan's work.

## Goal

The owner asked for the game's own career statistics and for their reputation with a faction whose system they are not in (`docs/decisions.md`, "2026-12-25 — The plan set from cycle 45: station filters, carrier access, rank rises, statistics and faction reputation", points 12 to 14).

1. `career_statistics` gives the lifetime statistics the game wrote at the last login, every section or those named, under the game's own names and as the numbers the game wrote. The server keeps no list of sections or figures, so one a game update adds is shown at once.
2. `faction_reputation` gives the last figure the journals of the last 180 days hold for each faction named, with the system and the time. With no name it lists every faction whose figure is not 0, highest first, a page at a time, with the count of those at 0. A faction the journals hold no figure for is reported as not seen, never as 0.
3. `engineering_plan` no longer says that the server cannot read the player's Merc Coin: it names the game's figure and says that Frontier does not document it. `commander_ranks` says where the reputation with a minor faction is.
4. The owner's questions are seven scenarios, `ST1` to `ST3` and `FR1` to `FR4`, asked in process, of a child process, and through the built program on the real journal folder. Two journal checks hold both records to a raw count of the same lines.

## Background

- **The statistics are one line.** The game writes `Statistics` at each login: an object for each section, such as `Exploration`, holding numbers. It is 6.6 kB, of 15 sections and about 210 figures, and four different sets of keys were seen on one PC over 43 days. A list kept in the server would be wrong after the next update, so the reader keeps what the line has.
- **They are easy to misread.** `Crime` holds lifetime totals of fines, not what is owed; `Bank_Account` holds the wealth of the login, not the balance now. So the texts say what the figures are not, and name the tools that answer those questions.
- **The meaning of `MercCoins_Current` rests on its name.** Frontier does not document it, and nothing on this PC confirms that it is the balance. It is the one figure a text names, and nothing is compared with it (decisions, point 14).
- **A reputation belongs to the faction, not to the faction in one system.** Of 222 next sightings of a faction in another system, 182 gave the same figure, and 39 of the other 40 had a line between them that can change it. So the newest figure counts, whichever system it was written in.
- **The reader decodes that figure already.** `Location`, `FSDJump` and `CarrierJump` carry a `Politics` part whose factions hold it, and `State` hands each to `politics.place`. Only the last system's is kept today.

## Read first

- `CLAUDE.md`, whole, and the doc comments, word for word, of `journal`, `journaltest`, `commander`, `statetools`, `scenarios`, `app` and `livecheck` (each package's `doc.go`).
- `docs/decisions.md`, the section named under "Goal".
- `internal/journal/decode.go` (`decoders`, the comment above the crime lines), `lines.go` (`field`, `required`, `loosely`), `powerplay.go` (`decodeReputation`, a decoder that requires its time alone), `politics.go` (`factionsPart`), `crimes_test.go` (`statistics_has_no_decoder`), `decode_test.go` (`requiredKeys`, `TestEveryBuilderWritesALineItsDecoderReads`, `FuzzDecodeLine`); `internal/journal/journaltest/politics.go`, `powerplay.go`, `events.go` (`build`, `Every`).
- `internal/commander/state.go` (`State`'s comment, `commanderState`, `Apply`, `reason`, `walkStoppedAtLookBack`), `politics.go`, `reputation.go`, `needs.go`, `tracker.go` (`Ranks`, `Missions`, `Exobiology`), `trades.go` (a filter applied to a view by a function of `commander`), `exobiology.go` (`foldName`, `ExobiologyQuery`, `NamesNotMatched`, `CountsFrom`); in the tests `game_version_test.go`, `tracker_test.go` (`TestNeeds`, `TestViewIsACopy`, `TestNoViewHoldsTheAccountID`), `source_test.go`.
- `internal/statetools/exobiologylog.go` with its test, whole (the model of `faction_reputation`: names, refusals, a page, `no_record`), `ranks.go`, `engineeringplan.go` (the description and `MercCoinTotal`), `envelope.go`, `paging.go`, `statetools.go`; `helpers_test.go`, `envelope_test.go`, `paging_test.go`, `status_test.go`, `tools_shared_test.go`.
- `internal/app/app.go` (`instructions`), `app_test.go`, `exobiology_e2e_test.go`, `golden_test.go`, `documents_test.go`; `internal/scenarios/scenarios.go`, `livecheck.go`, `journals_test.go`, `livecheck_test.go`, `scenarios_test.go`; `cmd/elite-mcp/process_test.go`, `livestate_test.go`.
- `internal/livecheck/politics_test.go`, `exobiology_test.go`, `folder_test.go` and their `Logic` tests.
- `docs/plans/43-exobiology-log.md`, the plan of the newest state tool.

## Builds on

Written against `feat/searches` at `99db681`, which holds cycles 1 to 44, the open-source release (`cmd/pack`, `docs/tools.md`, the release workflow) and docs. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Of the earlier plans of this run, this plan needs two things:

- **The description of `engineering_plan` is under 4,000 bytes, and its sentence on Merc Coin is as it was at `99db681`:** "Merc Coin, the cost of the blueprints of 2026, is shown and not compared with anything the player holds, because the server cannot read it. ", 140 bytes with its last space. An earlier plan rewrites most of that description to make room and leaves this sentence alone. The need: the room is spent, so this plan's sentence takes no more bytes than the one it replaces. If the merged sentence reads otherwise, replace what stands there under the same rule.
- **`cmd/elite-mcp/livestate_test.go`** is changed by an earlier plan too. Add to `markedAnswer` as merged, and keep what is there.

Everything else is code at `99db681`: `commander.Faction.Reputation`, an optional number; `needLogin` and `needWholeLookBack`; `LookBack`, 180 days; `foldName`; `CrimesCountFromOldestJournal` and `CrimesCountFromLookBackLimit`, the two reasons of `counts_from`; and `pageOf`.

## What was measured

On 2026-12-25, on a clean checkout of `99db681` and, read-only, on the real journal folder of this PC (67 files, 43 days). Counts only.

- **`Statistics`:** 82 lines for 82 logins, none of them cut off before the line. 1,230 sections and 16,453 figures in all; at most 15 sections, 40 figures in one section and 213 in one line. Every section is an object and every value a number: no text, no null, nothing nested, no empty section, nothing outside a section. The longest name has 66 characters and the longest number 15. No number has an exponent; 140 are decimals, with at most 12 places. Each reads back from a `float64` as the number written. `Crime.Notoriety` is only in lines of builds before 4.5.0.0. The line can come about 50 seconds after `LoadGame` (`docs/research/journal-files.md`).
- **Numbers through the SDK,** in a throwaway tool on both protocol paths: a `map[string]float64` gives the schema `{"type":"object","additionalProperties":{"type":"number"}}`, and 123456789, 3.25 and 0.123456789012 reach the text and the structured content as written, keys in order of name. `json.Number` is given the schema type `string`, and `json.RawMessage` that of a list of small whole numbers, so either makes an answer fail its own schema. A `float64` holds every whole number up to 9,007,199,254,740,991; 9007199254740993 came out as 9007199254740992.
- **Faction figures:** 605 place lines with factions, at most 8 in one line, 3,324 entries, every one with a figure. 1,416 factions now, 61 not at 0 and 7 of those below 0; 6 of the 61 share a figure with another. The longest name has 45 characters. No two names were equal but for case. No `CarrierJump` line is in the folder.
- **Sizes.** In the shapes of contracts 4 and 5, with every list full and every name at its longest, an answer of `career_statistics` has 51,249 characters and one of `faction_reputation` 17,301, both before the warnings. The budget is 70,000. The planned descriptions have 2,008 and 2,177 bytes, with the shared sentences and the example. The instructions have 2,445 characters, and 2,537 with contract 7.
- **Coverage today:** `journal` 98.4%, `commander` 98.5%, `statetools` 97.3%, `scenarios` 95.8%.
- **Not measured:** a `Statistics` line of a build newer than 4.5.0.0, and a place line that names a faction without a figure. Both are handled by rule below.

## What changes

| Path | What |
|---|---|
| `internal/journal/statistics.go` (new), `decode.go` | The decoder of `Statistics` and its row (contract 1). The comment above the crime lines, "CrimeVictim ... and Statistics have no row", keeps `CrimeVictim` alone. |
| `internal/journal/statistics_test.go` (new), `decode_test.go`, `crimes_test.go` | `TestDecodeStatistics`; the required key of `Statistics`, its time; the subtest `statistics_has_no_decoder` goes. |
| `internal/journal/journaltest/` | A builder `Statistics`, in `Every`; its test. |
| `internal/commander/statistics.go`, `factionreputation.go` (new), an events file, `state.go`, `needs.go`, `tracker.go`, `views.go` | The event, the two records, the two questions with their views and needs, the bounds (contracts 2 and 3). |
| `internal/commander/` tests | New: `statistics_test.go`, `factionreputation_test.go`. Changed: `game_version_test.go` (`every_view`, 19 to 20, in the condition and the text), `tracker_test.go` (`TestNeeds`, `TestNoViewHoldsTheAccountID`, `TestStateAndTrackerAgree` if it lists parts), `source_test.go` (`TestEveryEventCarriesItsTime`). |
| `internal/statetools/careerstatistics.go`, `factionreputation.go` (new), `statetools.go`, `paging.go` | The two tools (contracts 4 and 5); `Tracker` gains two questions; `Register` adds both; the comment of `paging.go` names `faction_reputation` among the paging tools. |
| `internal/statetools/ranks.go`, `engineeringplan.go` | The sentences of contract 6, with the comments above both descriptions. |
| `internal/statetools/` tests | New: a test file for each tool. Changed: `fakeTracker`; `stateTools` and `timePropertyWords` (`envelope_test.go`); the paging map and its comment; the subtests of the shared tests named in the criteria; `ranks_test.go` (the words "reputation with a faction is in current_system_politics"); `engineeringplan_test.go` (the case `merc_coin`). |
| `internal/app/app.go`, `app_test.go` | `instructions` (contract 7); `instructionAreas`, `toolAreas`, `stateTools`. |
| `internal/app/`, two new e2e tests | `TestCareerStatisticsThroughTheReader`, `TestFactionReputationThroughTheReader` (contract 8). |
| `internal/app/testdata/` | New: `schemas/career_statistics.json`, `schemas/faction_reputation.json`, `scenarios/ST1.json` to `ST3.json` and `FR1.json` to `FR4.json`. Written again: `tool_list.json`, `schemas/commander_ranks.json`, `schemas/engineering_plan.json`. |
| `internal/scenarios/` | The seven scenarios with their checks and live checks, `rowsKeys`, the builder of the folder `career`, their cases in `TestChecks` and `TestLiveChecks`; `testdata/journals/career/` (new), written by `-update`. |
| `cmd/elite-mcp/process_test.go`, `livestate_test.go` | The subtests `career_statistics_answers` and `faction_reputation_answers`, through `askEachOnItsFolder`, with the comment that counts "these seven tools"; `markedAnswer` gains the new properties. |
| `internal/livecheck/` | `TestLiveStatistics` and `TestLiveFactionReputation` with their `Logic` tests (contract 9). |
| `doc.go` of `journal`, `journaltest`, `commander`, `statetools`, `scenarios`, `app` and `livecheck`; `CLAUDE.md`, `README.md`, `docs/tools.md`, `docs/features.md`, `docs/acceptance-questions.md` | Contract 10. |

Nothing changes in `internal/search`, `spansh`, `searchtools`, `match`, `upstream`, `config`, `toolkit`, `engineering`, `gamedata`, `cmd/pack`, `internal/archtest/rules_test.go`, `NOTICE`, `go.mod` or `go.sum`. No package is added and no import row widens. No `WarningKind` and no `Known` is added. `gamedata.CheckedGameVersion` stays. No existing stored journal folder and no existing scenario answer changes.

Two texts stand, because they stay true. `notorietySentence` of `fines_and_bounties` says the server knows no line of update 4.5.0.0 that gives a notoriety: `Statistics` held one only before that update, and the tool still shows none. The sentence of `system_factions` says the reputation with the factions of the system the player is in is `current_system_politics`'.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves otherwise), build what works, keep the need each contract states, and report in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not pin are the implementer's.

Pinned, because golden files, scenarios, docs and the steps below meet at them: the two tool names, their arguments and their properties; the constant `mercCoinFigureSentence`; the scenario ids and the folder `career`; the count lines of contract 9; and the test names of the acceptance criteria.

### 0. What crosses a boundary

| Thing | What this plan does | The need | Kind |
|---|---|---|---|
| The politics of the three place lines | Feeds the new record from the same `Politics` value, at the same three places, as the current system's | One reading of a place line | Invariant below |
| Room in the description of `engineering_plan` | Replaces one sentence with one no longer | A test fails at 4,000 bytes | Pinned contract |
| `TestGameNewerThanChecked/every_view` | 20 questions that take a context alone, 19 before: `Statistics` is one, `FactionReputation` takes a query | Every view warns of a newer game | Pinned contract |
| `markedAnswer`, one answer for every `LiveCheck` | Gains the new properties | The rows are `faction_records`, never `factions`, which `current_system_politics` has | Pinned contract |
| The lists and counts of tools | Each holds two more | Every list matches the tools offered | Pinned contract |
| The server instructions | Grow by at most 200 characters, stay at most 3,200, and name no tool | An overview by area | Invariant |
| The answer budget, 70,000 characters | A budget test for each tool | The owner's budget | Invariant |

### 1. Reading the `Statistics` line

**Invariant: no list of sections or figures is kept in the server's code.** <!-- PROTECTED --> The reader keeps every section and figure the line holds, under the game's own name. `TestDecodeStatistics/a_section_and_a_figure_never_seen` holds it.

**Invariant: a figure is the number the game wrote.** <!-- PROTECTED --> It is never rounded, added to, given a unit or turned into another. It is a `float64` from the line to the answer. A number a `float64` may not hold whole, below -9,007,199,254,740,991 or above 9,007,199,254,740,991, is not passed on altered: it is left out and counted. A decimal of up to 15 significant digits reads back as written, and only its form can change: 1.50 is shown as 1.5.

| What the line holds | What the reader gives |
|---|---|
| A line with its time | One event, whatever else the line holds. Its time is the only key required. |
| A top-level key other than `timestamp` and `event` whose value is an object | A section, by that key, also when the object is empty |
| A key of a section whose value is a JSON number in the range above | A figure |
| Any other value in a section: a text, true or false, null, a list, an object, a number outside the range | Counted once in that section and never opened |
| A top-level value that is no object | Counted once for the line |
| A name that is blank or has more than 80 bytes | A figure's is counted in its section; a section's is counted once for the line |
| No section at all | The event, with no section |
| One key written twice in an object | The later one, as `encoding/json` reads it |

The event gives the sections in order of name, and in each the figures in order of name, both byte by byte, each figure as a name with its number. No value that is left out is kept, only the count. The limits are constants of `commander`, as `MaxFactions` is.

### 2. The statistics record and its question

- `State` keeps, for each commander, the last `Statistics` line applied, whole, with its time. Each line replaces the one before; nothing is merged, and no other event changes it.
- `Tracker.Statistics(ctx)` takes a context alone and reads no side file. It needs a login, and a statistics line of the current commander. The second need sends the walk on to older files when the newest login has not written its line, so the answer does not depend on what was asked before. The view then gives the earlier login's figures with that login's time. With no line in reach the statistics are not known, for `State`'s usual reason.
- **Choosing sections is `commander`'s,** a pure function over the view, as the trade filter is. A typed name is compared with a section's name after both are lower-cased, each underscore is read as a space, and runs of white space become one space with none at either end. Nothing else is set aside. Every section that matches is kept, in order of name. A name typed twice counts once. A name that matches none is returned as typed, its outer spaces trimmed, in the order typed.
- **The bounds are `commander`'s constants, applied after the choice:** at most 40 sections, at most 400 figures over the whole answer, filled in order, and at most 20 names in a call. What a bound leaves out is counted: figures in their section's count, sections in a count of their own. So naming a section shows what a full answer left out.

### 3. The faction reputation record and its question

**Invariant: for a faction whose reputation the current system's place line gives, `faction_reputation` and `current_system_politics` give the same figure.** <!-- PROTECTED --> `TestFactionReputationThroughTheReader/agrees_with_current_system_politics` and the live check hold it.

**Invariant: a faction the journals hold no figure for is never given as 0.** <!-- PROTECTED --> It is in `not_seen`. `TestFactionReputationQuery/not_seen_is_not_zero` holds it.

- `State` keeps, for each commander and each faction by its name as written, the figure of the last place line applied that gave one, with that line's system and time. An entry whose name is empty or only spaces is not kept; of two entries of one name in a line, the later counts.
- **A faction listed with no figure changes nothing,** and neither does a line whose factions are absent or unreadable. The record then keeps an older figure while `current_system_politics` shows none; the invariant above speaks only of a figure the line gives. No other event changes the record, a login and a death among them.
- `Tracker.FactionReputation(ctx, query)` takes a list of names. It needs a login and every journal file inside the look-back (`needWholeLookBack`), and reads no side file. The answer does not depend on what was asked before.
- With no name, the view gives every faction whose figure is not 0, and the count of those at 0. With names, it gives every faction a name matches, one at 0 included, and the names that match none. Names are compared by `foldName`: case and white space only. A name typed twice counts once; a name not matched is returned as typed, its outer spaces trimmed.
- The order is the figure, highest first, then the name byte by byte. Below 0 comes last.
- The view says where it counts from, as the exobiology view does. With a login held and no place line, it is known, with no faction.
- Constants of `commander`: 50 rows on a page, by default and at most; 25 names in a call.

Every view is a copy: nothing a caller changes in it reaches `State`.

### 4. `career_statistics`

Arguments: `sections`, a list of texts, at most 20, optional. A blank name and one of more than 100 characters are refused before the tracker is asked, in words that hold nothing typed.

| Property | What |
|---|---|
| `statistics_as_of` | The time of the game's line. Its text says that the game writes it at each login. Absent when the statistics are not known. |
| `statistics` | One row for each section kept, in order of name. Empty when the line has none of those asked for, or the statistics are not known. |
| `statistics[].section` | The section, as the game names it |
| `statistics[].figures` | An object: each figure's own name with its number. `{}` when the section has none, never null. |
| `statistics[].not_shown` | How many values of the section are not in `figures`: values that are no number the server can pass on, and figures past the 400. Present only above 0. |
| `sections_left_out` | How many sections kept are past the 40. Present only above 0. |
| `values_outside_sections` | How many top-level values of the line are not shown as a section: values that are no object, and sections whose name is blank or too long. Present only above 0. |
| `sections_not_found` | Given exactly when `sections` is given and the statistics are known: each name the line has no section of. Empty when every name was found. |
| `section_names` | The line's own section names, to choose from, at most 40. Given only when `sections_not_found` is not empty. |

When the statistics are not known, `not_known` lists the part `statistics`. How it is written: "The game writes the career statistics at each login: going to the main menu and back into the game is a login." While a login arrives: "The game writes them up to about a minute into a login; ask again then."

The planned description, in this order, then the shared envelope sentences and the example. Every fact in it stays, and every sentence must be true of what is built:

> Reports the player's career statistics in Elite Dangerous: the lifetime figures the game itself keeps, section by section, of combat, trading, mining, exploration and more, such as how far from the start they have been. It reads the game's own journal files on this PC, and changes nothing; it calls no outside service. The game writes them at each login, so every figure is as of statistics_as_of, the time of its last such line, and nothing the player did since is in any of them; going to the main menu and back into the game is a login, which writes them again. They are totals and records as of that login: those of crime are not what the player owes now, nor those of the bank what they hold now. fines_and_bounties reports the fines and bounties the journal recorded, and commander_status gives the credits. Each section and each figure has the game's own name, and each value is the number the game wrote, with no unit: the server keeps no list of them, so one a game update adds is shown too. MercCoins_Current is by its name the player's Merc Coin at that login; the game writes it, and Frontier does not document it. sections keeps the sections named, up to 20, matched ignoring case, extra spaces and whether a space or an underscore joins the words; sections_not_found lists each name the line has no section of, and section_names then gives the sections to choose from. An answer holds at most 40 sections and 400 figures and counts what it leaves out; name sections to see the rest.
>
> Example: {"sections": ["Exploration"]}

The sentence that names `MercCoins_Current` is the constant `mercCoinFigureSentence`. No other text of the tool names a figure. The numbers in the text are read from `commander`'s constants.

### 5. `faction_reputation`

Arguments: `factions`, a list of texts, at most 25, optional, with the same two refusals; `limit`, 1 to 50, default 50; `page`, from 0. The text of `page` starts "Which page of factions, from 0. " and ends with the sentence every paging tool shares.

| Property | What |
|---|---|
| `counts_from`, `counts_from_reason` | As in `exobiology_log`: the start of the oldest journal file read, and `oldest_journal` or `look_back_limit` |
| `faction_records` | One page of the factions. Rows: `faction`, as the game names it; `reputation`, the number the game wrote; `system`, the star system of the line that gave it; `seen_at`, that line's time, whose text says the game writes such a line at a jump, at a login and after a death. |
| `total`, `page`, `next_page` | How many factions there are on every page; this page; the next one, absent when none is left |
| `at_zero` | How many factions have a last figure of 0 and are left out of the list. Given only without `factions`, 0 included. |
| `not_seen` | Given exactly when `factions` is given: each name, as typed, that no journal file read gives a figure for; its text says that a misspelt name is among them. Empty when every name was found. |

When the record is not known, only `faction_records`, empty, is given, and `not_known` lists it. The text of `reputation` says that it is a number community tools read on a scale from -100 to 100, with no word, as `current_system_politics` says. Neither a property nor a text gives a word for a figure (decisions, point 13).

The planned description, on the same terms:

> Reports the player's reputation with minor factions in Elite Dangerous, also with those of systems the player is not in: the last figure the game wrote for each faction, with the star system and the time it was written. With factions it answers for the factions named, one at 0 included; without, it lists every faction whose last figure is not 0, highest first, a page at a time. It reads the game's journal files on this PC, every one inside its look-back of 180 days, and changes nothing; it calls no outside service. The game writes the figure for each faction of a system in the line that places the player there, at a jump, at a login and after a death: a figure is as old as seen_at says, and what changed it since is not in it. Jumping to a system the faction is in, or logging in there, writes it again. The newest figure counts, whichever system it was written in. not_seen lists each faction named that no journal file read gives a figure for, a misspelt name among them: the reputation with it is not known, which is not a reputation of 0. counts_from says from when the files read count. reputation is the number the game wrote, which community tools read on a scale from -100 to 100; the server gives no word for it. factions takes up to 25 names, matched ignoring case and extra spaces. faction_records is one page of the factions, limit at a time, at most 50; total, page and next_page page through them, and at_zero counts the factions left out because their last figure is 0. The reputation with the superpowers is in commander_ranks, and the factions of the system the player is in, with their influence and states, are in current_system_politics.
>
> Example: {"factions": ["Mother Gaia"]}

Both tools read files on this PC only, so neither is open-world. Every match, order, count and bound is `commander`'s; `statetools` pages, maps and words.

### 6. The sentences that become untrue

- **`commander_ranks`:** "The reputation with a faction is in current_system_politics, for the factions of the system the player is in, " becomes "The reputation with a minor faction is in faction_reputation, ". The rest of that sentence, on the pledge, stays.
- **`engineering_plan`:** the Merc Coin sentence becomes "Merc Coin, the cost of 2026's blueprints, is not compared with MercCoins_Current of career_statistics, which Frontier does not document. ", 137 bytes. Its need: it names the figure and where it is, says that nothing is compared with it and that it is not documented, and is no longer than the 140 bytes it replaces.
- **The schema text of `merc_coin_total`:** "... It is not compared with what the player holds: career_statistics gives the game's figure MercCoins_Current, as of the last login, which Frontier does not document." The first two sentences stay.

### 7. The server instructions

"pilot ranks and reputation;" becomes "pilot ranks and reputation, with the superpowers and with any minor faction met; the game's lifetime career statistics;". `faction_reputation` joins the area `ranks`, which also requires "any minor faction met"; `career_statistics` gets the area `career statistics`, with the words "lifetime career statistics".

### 8. Scenarios and the tests through the reader

One stored folder, `career`, built by hand: an older file with a login, its `Statistics` line, and a jump into Sol whose factions have figures; a newer file with a login in Alpha Centauri, a `Statistics` line with other figures, and other factions. It holds, among its made-up figures, a whole number of 9 digits, a decimal, a section of a made-up name, five or more factions not at 0, two of them equal and one below 0, two at 0, and one faction written in both files with different figures.

| Id | Question | Arguments | What its check asserts |
|---|---|---|---|
| ST1 | How far from the start have I been? | `sections: ["exploration"]` | The one row, its decimal figure exactly, the newer login's time, `sections_not_found` empty |
| ST2 | What are my career statistics in the game? | none | Every section in order of name with every figure, the 9 digits and the section of a made-up name among them; `not_shown` and `values_outside_sections` |
| ST3 | What do my statistics say about my bank account and about piracy? | `sections: ["bank account", "Piracy"]` | `Bank_Account` with `MercCoins_Current`; `Piracy` not found; the section names to choose from |
| FR1 | What is my reputation with Mother Gaia? | `factions: ["mother gaia"]` | The figure of the older file, with Sol and its time, while the player is in Alpha Centauri; `not_seen` empty; no `at_zero` |
| FR2 | Which minor factions do I have a reputation with? | none | Every faction not at 0, highest first, the tie by name, the one below 0 last; the newer of two figures; `at_zero` |
| FR3 | How do I stand with these three factions? (one held, one at 0, one never seen) | the three names | The two rows, the one at 0 among them; the third as typed in `not_seen` |
| FR4 | Show me more of those factions. | `limit: 2, page: 1` | The second page of two, `total`, `next_page` |

A `LiveCheck` asserts shapes and never a value: rows with their texts and numbers, `figures` an object of numbers, `total` not below the rows shown, the figures of FR2 and FR4 in order and none of them 0, the counts not below 0, and a part listed in `not_known` when it is left out. It prints the names of checks and fields only.

`TestCareerStatisticsThroughTheReader` and `TestFactionReputationThroughTheReader` ask the whole server on hand-built folders, on both protocol paths and a fixed clock. `numbers_unchanged` looks for the digits in the raw text of the answer, not in a decoded value. `the_same_whatever_was_asked_before` asks once on a fresh server and once after another question that reads less and one that reads more. `no_journal_value_in_the_log` puts a marker in every faction, system, section and figure name and in every name typed.

### 9. The journal checks

Both follow `politics_test.go`: raw lines counted from the bytes with no decoder, before and after the read, at most three takings; one line of counts; a `Logic` test on hand-built folders. They print the check's own figure names and counts, and nothing else.

- `TestLiveStatistics`: `live statistics: lines= raw_lines= sections= raw_sections= figures= raw_figures= not_figures= raw_not_figures= outside= raw_outside= values_changed=`. It passes when each figure equals its raw figure and `values_changed` is 0: the number of figures whose shortest decimal form is not the same number as the raw digits, compared as exact decimals.
- `TestLiveFactionReputation`: `live faction reputation: entries= raw_entries= factions= raw_factions= not_zero= raw_not_zero= current= current_agreeing=`. `entries` are the faction entries with a figure on every place line; `factions` and `not_zero` are those of the current commander's record; the raw ones come from a walk of the raw lines of the files the reader reads, in its order, keeping each faction's last figure for the commander of the last `Commander` line. `current` counts the factions of the current system's politics that have a figure, and `current_agreeing` those of them the record gives the same figure for. It passes when each pair is equal.

### 10. Docs

- `internal/journal/doc.go`: the `Statistics` line joins the decoder table's list and gets its rules, those of contract 1. "`CrimeVictim` and `Statistics` have no row, so no notoriety is read" becomes: `CrimeVictim` has no row, and a notoriety, which only the `Statistics` lines of builds before 4.5.0.0 hold, is a figure like any other and feeds no rule. `journaltest/doc.go`: the builder.
- `internal/commander/doc.go`: the event, the two records with their rules, and both questions under "What some questions need". The comment of `State` gains a bullet for each record.
- `internal/statetools/doc.go`: both tools in the first list; a section for each; the paging paragraph, whose "each of the seven" becomes eight; what `commander_ranks` and `engineering_plan` now say.
- `internal/scenarios/doc.go`: a paragraph that starts "The folder `career`". `internal/app/doc.go`: the areas. `internal/livecheck/doc.go`: the two checks, the `-run` pattern, and the list under "Logic tests".
- `CLAUDE.md`: `Statistics|FactionReputation` at the end of the first journal command's `-run` pattern. In step 4 of "When the game updates", a sentence that `mercCoinFigureSentence` of `career_statistics`, with the Merc Coin sentence of `engineering_plan` and the schema text of its `merc_coin_total`, names `MercCoins_Current`, read again against Frontier's journal manual, which may come to document it. In step 6, what the two count lines show of a new build. No package rule goes into `CLAUDE.md`.
- `README.md`: "each of the thirty-two tools". `docs/tools.md`: "thirty-two tools" and "twenty-three read your own state"; a section for each tool, after `commander_ranks`; a new last sentence of `commander_ranks` that says a minor faction's reputation is in `faction_reputation`; the Merc Coin clause of `engineering_plan` names `MercCoins_Current`.
- `docs/features.md`: the row "Game statistics" leaves "In the game's files, but in no plan yet". Two rows join "Left out of the features that are built": `career_statistics` shows no history and no change since a login, and does not compare Merc Coin with a plan's cost; `faction_reputation` gives no word for a figure and no history of it.
- `docs/acceptance-questions.md`: a section for each tool with its scenarios.

## Traps

- No test, rule or Validation step is weakened to get a pass, and a failure caused by something outside the repository is reported, not worked around.
- A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **No personal data enters the repository:** no commander name, account id, ship name, visited system, faction met, reputation, statistic or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED --> The guard does not look for a faction or a statistic, so it would not catch one. Fixtures are built by hand: Mother Gaia, a faction of the game's own story, and otherwise made-up faction names; well-known public systems; made-up figures. A fixture never names a real Power.
- **A wrong tool description is a defect, not a nit.** Every sentence a model reads must be true in every case: a login still arriving, an older login's line, no line, a section with no figure, a name not found, a faction at 0, one never seen, a page past the last, nothing known.
- **The per-call log line holds counts under constant names only** (`toolkit.Count`). No typed name, faction, section or figure goes there, and no refusal holds a typed name. Nothing goes to any outside service.
- **Every builder of `journaltest` ends its line with `Unread_Text` and `Unread_Nested`,** the second an object of a list and a true. On a `Statistics` line these are read by rule: one value outside any section, and a section `Unread_Nested` with no figure and 2 values not shown. The checks expect them. Do not teach the reader to skip them.
- **`figures` must never be a nil map.** It would be written as null, and the answer would fail its own output schema. `json.Number` and `json.RawMessage` fail it too ("What was measured").
- **`round2` is not for these figures.** No sum, percentage or unit is added.
- **`factions` is an argument; the rows are `faction_records`.** `reputation` as a property of the answer itself is `commander_ranks`' list, so here it is a row's field only.
- **The record is fed beside `politics.place`, not from `State.Politics()`,** which holds the last system alone.
- **`-update` on `TestStoredJournalsMatchTheirBuilders` rewrites every stored folder.** The existing ones must come out byte for byte the same (step 6).
- **Tests that fail on purpose** until their expectations follow this plan:
  - `journal`: `TestDecodeCrimeLines/statistics_has_no_decoder`, which goes; `TestEveryBuilderWritesALineItsDecoderReads`, until the builder is there.
  - `commander`: `TestGameNewerThanChecked/every_view`.
  - `statetools`: the package does not compile until `fakeTracker` answers both questions; `TestDescriptionRules/commander_ranks`; `TestEngineeringPlanDescriptionSaysHowItCounts/merc_coin`; `TestEveryStateDescriptionSharesTheEnvelopeSentence`; `TestEveryPagingToolSaysToKeepTheLimit/no_other_tool_pages`.
  - `app`: `TestToolSchemasMatchGolden` for `tool_list`, `commander_ranks` and `engineering_plan`; `TestToolAnnotations`; `TestInstructionsAreAnOverviewByArea/every_tool_has_an_area`; `TestEveryQuestionHasAScenario`; `TestServerOffersExactlyTheQuestionedTools`; `TestToolsDocumentCoversEveryTool`.
  - `scenarios`: `TestRowsReadsTheToolsList`. `cmd/elite-mcp`: `TestLiveStatePrintsNoValue`, until `markedAnswer` passes the new live checks.
- **Tests that must pass unchanged:** `TestFinesAndBountiesShowsNoNotoriety`, `TestPoliticsRules`, `TestDecodePolitics`, `TestChatAndSocialLinesHaveNoDecoder` (`CrimeVictim` keeps having no decoder), `TestLogHoldsCountsAndNoJournalValue`, `TestInstructionsRules`, and the check of every existing scenario.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's programs.** `elite-mcp.exe` and `elite-mcp-stable.exe` may be running. Never stop them and never build to the path of either. A build to run or test is `elite-mcp-dev.exe`.

## Out of scope

- A word for a faction's reputation: no source gives thresholds for a faction (decisions, point 13).
- Comparing a plan's cost in Merc Coin with `MercCoins_Current` (decisions, point 14).
- A meaning, a unit or a grouping for any figure of the statistics, and a filter by figure: the server keeps no list of them.
- A history of the statistics or of a reputation, or the change since a login: nobody asked for it.
- Notoriety in `fines_and_bounties`.
- A faction's other sightings, its influence or its state outside the current system: `system_factions` asks Spansh for those.
- Suggestions for a faction name that was not seen: the names the journals hold can be over a thousand, and most were only passed by.
- Raising `gamedata.CheckedGameVersion`.
- `docs/status.md`, `docs/decisions.md`, `docs/feature-requests.md`, `docs/plans/` and `docs/research/`: the session writes the record of the run after it.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | The reader follows contract 1, row by row. | `TestDecodeStatistics` (`journal`, new): `sections_and_figures`, `a_section_and_a_figure_never_seen`, `whole_numbers_and_decimals_unchanged`, `a_number_out_of_range`, `values_that_are_no_number`, `an_empty_section`, `no_section_at_all`, `a_value_outside_a_section`, `names_blank_or_too_long`, `order_of_names`, `no_time_drops_the_line`; `TestStatisticsBuilderWritesWhatItIsGiven` (`journaltest`, new); `FuzzDecodeLine` |
| 2 | The statistics record, its need and the choice of sections follow contract 2. | `TestStatisticsRecord` (`commander`, new): `the_last_line_whole`, `kept_by_commander`, `no_other_line_changes_it`, `a_view_is_a_copy`; `TestStatisticsNeedALine` (new): `a_login_cut_off_before_its_line`, `no_line_in_reach`, `the_same_whatever_was_asked_before`; `TestStatisticsChosen` (new): `every_section_without_names`, `case_spaces_and_underscores`, `a_name_not_found`, `a_name_typed_twice`, `the_bound_on_figures`, `the_bound_on_sections`, `a_named_section_shows_what_was_left_out` |
| 3 | The faction record and its question follow contract 3. | `TestFactionReputationRecord` (`commander`, new): `each_place_line_feeds_it`, `the_newest_figure_whichever_system`, `no_figure_changes_nothing`, `unreadable_factions_change_nothing`, `kept_by_commander`, `a_login_and_a_death_change_nothing`; `TestFactionReputationQuery` (new): `highest_first_then_by_name`, `at_zero_counted_and_left_out`, `a_named_faction_at_zero`, `not_seen_is_not_zero`, `case_and_spaces_only`, `a_name_typed_twice`, `no_place_line`; `TestFactionReputationNeedsTheWholeLookBack` (new): `a_figure_in_the_oldest_file`, `beyond_the_look_back`, `the_same_whatever_was_asked_before` |
| 4 | Both views warn of a newer game, and neither holds the account id. | `TestGameNewerThanChecked/every_view`, 20 questions; `TestFactionReputationWarnsOfANewerGame` (`commander`, new); `TestNoViewHoldsTheAccountID` |
| 5 | Both tools map their views and add nothing. | `TestCareerStatisticsBuildsOutput` (`statetools`, new): `every_property`, `a_section_with_no_figure`, `left_out_counts_only_above_zero`, `names_not_found`, `no_names_given`, `statistics_not_known`, `a_login_arriving`; `TestFactionReputationBuildsOutput` (new): `every_property`, `names_given`, `no_names_given`, `the_page`, `past_the_last_page`, `record_not_known`, `query_passed_on`; `TestOnlyListedFieldsReachTheModel` and `TestLargestAnswerFitsBudget`, a subtest for each tool |
| 6 | The arguments are bounded by `commander`'s constants, and refused before the tracker is asked in words that hold nothing typed. | `TestCareerStatisticsArguments`, `TestFactionReputationArguments` (`statetools`, new), each with `too_many_names`, `a_blank_name`, `a_name_too_long`, `refusals_name_no_value`; `TestSchemaComesFromDomain` and, for `faction_reputation`, `TestEveryPagingToolSaysToKeepTheLimit` |
| 7 | The texts say what contracts 4 and 5 say, and the sentences of contract 6 are changed. | `TestCareerStatisticsTexts` (`statetools`, new): `as_of_the_last_login`, `not_owed_or_held_now`, `no_list_kept`, `merc_coin_figure`, `names_no_other_figure`, `schema_texts`, `read_only_and_local`; `TestFactionReputationTexts` (new): `not_seen_is_not_zero`, `no_word_for_a_figure`, `where_the_rest_is`, `schema_texts`, `read_only_and_local`; `TestDescriptionRules/commander_ranks`; `TestEngineeringPlanDescriptionSaysHowItCounts/merc_coin` |
| 8 | Both tools work through the real reader. | `TestCareerStatisticsThroughTheReader` (`app`, new): `numbers_unchanged`, `a_section_an_update_adds`, `a_login_cut_off_before_its_line`, `no_journal_value_in_the_log`; `TestFactionReputationThroughTheReader` (new): `a_figure_in_an_older_file`, `agrees_with_current_system_politics`, `a_faction_listed_with_no_figure`, `names_matched_ignoring_case_and_spaces`, `the_same_whatever_was_asked_before`, `no_journal_value_in_the_log` |
| 9 | The seven scenarios pass in process, of a child process, and through the built program on the real folder, which prints no value. | Steps 10 and 13; `TestLiveStatePrintsNoValue` |
| 10 | The instructions name both kinds of question, no tool, in at most 3,200 characters. | `TestInstructionsAreAnOverviewByArea` |
| 11 | On the real journals both records equal a raw count, and each check fails when it should. | Step 14; `TestLiveStatisticsLogic`, `TestLiveFactionReputationLogic` (`livecheck`, new), each with `matching` and at least four subtests that each show one way the check fails |
| 12 | Nothing else changed, and the docs say what is built. | Steps 6, 10 and 19 |

## Suggested split

| Part | Files | Done when | Model |
|---|---|---|---|
| A. The line and the two records | `journal`, `journaltest`, `commander`, with their `doc.go` | Criteria 1 to 4 pass, and `go build ./...` | Opus: it decides what is kept, counted and dropped, and the needs of two questions |
| B. The two tools and the changed sentences (after A) | `statetools`, its `doc.go` | Criteria 5 to 7 pass | Opus: every sentence is read by a model |
| C. The journal checks (after A) | `livecheck`, its `doc.go`; the Commands and "When the game updates" of `CLAUDE.md` | Criterion 11 | Opus: the raw side must be worked out apart from the reader's rules |
| D. The server, the scenarios and the docs (after B) | `app`, `scenarios`, `cmd/elite-mcp`, the golden files, `README.md`, `docs/` | Criteria 8 to 10 and 12 | Opus: the live checks share one marked answer, and the docs state rules |

## Manual checks after the run

1. In the Claude desktop app, with the new build, ask "How far from the start have I been?" and compare the figure with the statistics page of the right-hand panel in the game.
2. Ask "What is my reputation with ..." for a faction of a system visited some days ago, and see that the answer gives the system and the date and calls the number no word.

The pull request's description must carry all of this section.

## Before running the validation

- Run every command from the root of the checkout, in the Bash tool, in the foreground, with a timeout of 600000 ms for every `go` command. Never `go test -race`.
- Steps 13 to 16 read the real journal folder of this PC, read-only. If a test says the folder was not found, that step could not run; it has not failed. No step needs the network.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's and may be running. No step stops, builds or looks for them.
- A line that a test logs carries a `file.go:NN:` prefix, so a step says that a line "holds" a text. `grep -c` exits 1 when it prints `0`; where `0` is the expected count, that is a pass.
- Commands that a step calls independent may run at the same time in one tool call.

## Validation

1. Run `go build ./...`. It exits 0.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/search internal/spansh internal/searchtools internal/match internal/upstream internal/config internal/toolkit internal/engineering internal/gamedata internal/archtest/rules_test.go cmd/pack NOTICE go.mod go.sum`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata/journals`. It prints exactly three lines, each starting with `A` and naming a file under `internal/scenarios/testdata/journals/career/`: two whose names start with `Journal.`, and `asked-at.txt`.
7. Foreground, timeout 600000 ms. Run `go test ./internal/journal ./internal/journal/journaltest -count=1 -v -run '^(TestDecodeStatistics|TestStatisticsBuilderWritesWhatItIsGiven|TestDecodeTable|TestDecodeCrimeLines|TestDecodePolitics|TestEveryBuilderWritesALineItsDecoderReads|TestOnlyKnownEventsAreDecoded|TestChatAndSocialLinesHaveNoDecoder)$'`. The output has a `--- PASS:` line for each of the eight tests and for these subtests of `TestDecodeStatistics`: `sections_and_figures`, `a_section_and_a_figure_never_seen`, `whole_numbers_and_decimals_unchanged`, `a_number_out_of_range`, `values_that_are_no_number`, `an_empty_section`, `no_section_at_all`, `a_value_outside_a_section`, `names_blank_or_too_long`, `order_of_names` and `no_time_drops_the_line`. It has no `--- FAIL` line, and no line that holds `statistics_has_no_decoder`. Then run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:` and a line `PASS`, ends with a line starting `ok`, and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
8. Foreground, timeout 600000 ms. Run `go test ./internal/commander -count=1 -v -run '^(TestStatisticsRecord|TestStatisticsNeedALine|TestStatisticsChosen|TestFactionReputationRecord|TestFactionReputationQuery|TestFactionReputationNeedsTheWholeLookBack|TestFactionReputationWarnsOfANewerGame|TestGameNewerThanChecked|TestNoViewHoldsTheAccountID|TestEveryEventCarriesItsTime|TestStateAndTrackerAgree|TestPoliticsRules)$'`. The output has a `--- PASS:` line for each of the twelve tests, for `TestGameNewerThanChecked/every_view`, and for these subtests, each of which holds a rule: `TestStatisticsRecord/the_last_line_whole` and `/kept_by_commander`; `TestStatisticsNeedALine/a_login_cut_off_before_its_line` and `/the_same_whatever_was_asked_before`; `TestStatisticsChosen/case_spaces_and_underscores`, `/a_name_not_found`, `/the_bound_on_figures`, `/the_bound_on_sections` and `/a_named_section_shows_what_was_left_out`; `TestFactionReputationRecord/each_place_line_feeds_it`, `/the_newest_figure_whichever_system`, `/no_figure_changes_nothing` and `/kept_by_commander`; `TestFactionReputationQuery/highest_first_then_by_name`, `/at_zero_counted_and_left_out`, `/a_named_faction_at_zero`, `/not_seen_is_not_zero` and `/case_and_spaces_only`; `TestFactionReputationNeedsTheWholeLookBack/beyond_the_look_back` and `/the_same_whatever_was_asked_before`. There is no `--- FAIL` line. Then run `grep -c "len(got) != 20" internal/commander/game_version_test.go`. It prints `1`.
9. Foreground, timeout 600000 ms. Run `go test ./internal/statetools -count=1 -v -run '^(TestCareerStatisticsBuildsOutput|TestCareerStatisticsArguments|TestCareerStatisticsTexts|TestFactionReputationBuildsOutput|TestFactionReputationArguments|TestFactionReputationTexts|TestDescriptionRules|TestOnlyListedFieldsReachTheModel|TestLargestAnswerFitsBudget|TestEveryStateDescriptionSharesTheEnvelopeSentence|TestEnvelopeSentenceSaysWhatAsOfIs|TestEveryTimePropertySaysWhatWritesIt|TestEveryPagingToolSaysToKeepTheLimit|TestSchemaComesFromDomain|TestEngineeringPlanDescriptionSaysHowItCounts|TestFinesAndBountiesShowsNoNotoriety)$'`. The output has a `--- PASS:` line for each of the sixteen tests; for the subtests `/career_statistics` and `/faction_reputation` of each of `TestDescriptionRules`, `TestOnlyListedFieldsReachTheModel`, `TestLargestAnswerFitsBudget`, `TestEveryStateDescriptionSharesTheEnvelopeSentence`, `TestEnvelopeSentenceSaysWhatAsOfIs`, `TestEveryTimePropertySaysWhatWritesIt` and `TestSchemaComesFromDomain`; for `TestEveryPagingToolSaysToKeepTheLimit/faction_reputation` and `/no_other_tool_pages`; for `TestDescriptionRules/commander_ranks` and `/engineering_plan`; for `TestEngineeringPlanDescriptionSaysHowItCounts/merc_coin`; for `TestCareerStatisticsBuildsOutput/a_section_with_no_figure`, `/names_not_found` and `/statistics_not_known`; for `TestCareerStatisticsArguments/refusals_name_no_value` and `TestFactionReputationArguments/refusals_name_no_value`; for `TestCareerStatisticsTexts/as_of_the_last_login`, `/not_owed_or_held_now`, `/merc_coin_figure` and `/names_no_other_figure`; and for `TestFactionReputationTexts/not_seen_is_not_zero` and `/no_word_for_a_figure`. There is no `--- FAIL` line. Of the lines that hold `largest answer:`, the one of `TestLargestAnswerFitsBudget/career_statistics` gives a number above 40000 and not above 70000, and the one of `/faction_reputation` a number above 12000 and not above 70000. Record both lines.
10. Foreground, timeout 600000 ms. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestToolAnnotations|TestInstructionsAreSent|TestInstructionsRules|TestInstructionsAreAnOverviewByArea|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestToolsDocumentCoversEveryTool|TestReadmeExamples|TestCareerStatisticsThroughTheReader|TestFactionReputationThroughTheReader|TestLogHoldsCountsAndNoJournalValue|TestChecks|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders|TestRowsReadsTheToolsList|TestOnlyStateScenariosHaveALiveCheck)$'`. The output has a `--- PASS:` line for each of the twenty-two tests; for `TestScenarios/ST1`, `/ST2`, `/ST3`, `/FR1`, `/FR2`, `/FR3` and `/FR4`; for `TestInstructionsAreAnOverviewByArea/every_tool_has_an_area`, `/each_area_is_named`, `/names_no_tool` and `/at_most_3200_characters`; for `TestCareerStatisticsThroughTheReader/numbers_unchanged`, `/a_section_an_update_adds`, `/a_login_cut_off_before_its_line` and `/no_journal_value_in_the_log`; for `TestFactionReputationThroughTheReader/a_figure_in_an_older_file`, `/agrees_with_current_system_politics`, `/a_faction_listed_with_no_figure`, `/names_matched_ignoring_case_and_spaces`, `/the_same_whatever_was_asked_before` and `/no_journal_value_in_the_log`; for `TestToolSchemasMatchGolden/career_statistics` and `/faction_reputation`; for `TestToolAnnotations/career_statistics` and `/faction_reputation`; and for `TestStoredJournalsMatchTheirBuilders/career`. There is no `--- FAIL` line. The line that holds `the instructions have` gives a number above 2445 and not above 2645. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/tool_list.json`. It prints exactly five lines: `A` for `schemas/career_statistics.json` and `schemas/faction_reputation.json`, and `M` for `schemas/commander_ranks.json`, `schemas/engineering_plan.json` and `tool_list.json`. Then run `git diff origin/feat/searches -- internal/app/testdata/schemas/engineering_plan.json | grep -c '^[-+] '`. It prints `4`: the description and the text of `merc_coin_total`, each once before and once after. The same command on `internal/app/testdata/schemas/commander_ranks.json` prints `2`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly seven lines, each starting with `A`: for `ST1.json` to `ST3.json` and `FR1.json` to `FR4.json`.
11. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -v -run '^(TestLiveStatisticsLogic|TestLiveFactionReputationLogic|TestRawLineRule|TestLivePoliticsLogic)$'`. The output has a `--- PASS:` line for each of the four tests; under each of the first two, a `--- PASS:` line for a subtest named `matching` and for at least four others, each of which shows one way the check fails; and no `--- FAIL` line. The real journal folder is not read.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then, foreground, timeout 600000 ms, run `go test -cover ./internal/journal ./internal/commander ./internal/statetools ./internal/scenarios`. The lines report coverage of 95.0% of statements or more for `journal`, `commander` and `statetools`, and 90.0% or more for `scenarios`.
13. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these two, which are independent: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe` and `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^older$' -v -args -exe=bin/elite-mcp-dev.exe`. Each output has a `--- PASS:` line for every subtest it runs, among them `career_statistics_answers` with `ST1`, `ST2` and `ST3`, and `faction_reputation_answers` with `FR1`, `FR2`, `FR3` and `FR4`, and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp-dev.exe`. The output has a `--- PASS:` line for each of the three tests and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for every state scenario, among them `ST1`, `ST2`, `ST3`, `FR1`, `FR2`, `FR3` and `FR4`, each of which also has a line that holds `live state:` and ends in `pass`; there is no `--- SKIP` line and no `--- FAIL` line. If the output has the words `journal folder not found`, this last command could not run; it has not failed.
14. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^(TestLiveStatistics|TestLiveFactionReputation)$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for both tests, no `--- SKIP` line and no `--- FAIL` line. One line holds `live statistics:`; on it each of `lines=`, `sections=`, `figures=`, `not_figures=` and `outside=` is followed by the same number as its `raw_` pair, `lines=`, `sections=` and `figures=` are each above 0, and `values_changed=0`. When this plan was written the folder held 82 lines, 1,230 sections and 16,453 figures, with 0 for the other two. One line holds `live faction reputation:`; on it each of `entries=`, `factions=` and `not_zero=` is followed by the same number as its `raw_` pair and is above 0, `not_zero=` is below `factions=`, and `current=` equals `current_agreeing=`. The folder then held 3,324 entries and 1,416 factions, 61 of them not at 0. The numbers grow as the owner plays. Neither line holds a name. Record both. If a test says the journal folder was not found, this step could not run; it has not failed.
15. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, in the foreground with a timeout of 600000 ms; each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line, and the first command's output has a `--- PASS:` line for `TestLiveStatistics`, `TestLiveFactionReputation` and `TestLivePolitics`. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: the work stops for the owner. If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run each command and compare what it prints.
    - ``grep -c 'career_statistics' internal/statetools/doc.go internal/scenarios/doc.go docs/features.md docs/tools.md docs/acceptance-questions.md``: five lines, each ending in 1 or more. The same command with `faction_reputation`: five lines, each ending in 1 or more.
    - ``sed -n 's#^//[ ]\{0,1\}##p' internal/journal/doc.go | tr '\n' ' ' | grep -c 'so no notoriety is read'``: `0`. ``sed -n 's#^//[ ]\{0,1\}##p' internal/scenarios/doc.go | tr '\n' ' ' | grep -c 'The folder `career`'``: `1`.
    - `grep -c "Statistics" internal/journal/journaltest/doc.go`, `grep -c "Tracker.Statistics" internal/commander/doc.go` and `grep -c "Tracker.FactionReputation" internal/commander/doc.go`: each `1` or more.
    - `grep -c "|Statistics|FactionReputation)" CLAUDE.md internal/livecheck/doc.go`: two lines, each ending in 1 or more. `grep -c "mercCoinFigureSentence" CLAUDE.md internal/statetools/doc.go`: two lines, each ending in 1 or more. `grep -c "live statistics:" CLAUDE.md` and `grep -c "live faction reputation:" CLAUDE.md`: each `1` or more.
    - `grep -cE "^\| (ST[123]|FR[1234]) \|" docs/acceptance-questions.md`: `7`. `grep -c "^| Game statistics |" docs/features.md`: `0`.
    - `ls internal/app/testdata/schemas/*.json | wc -l`: `32`. `grep -o "each of the [a-z-]* tools" README.md`: `each of the thirty-two tools`. `grep -oE "server's [a-z-]+ tools|Nine search Spansh|[a-z-]+ read your own state" docs/tools.md`: the three lines `server's thirty-two tools`, `Nine search Spansh` and `twenty-three read your own state`. ``awk '/^## .commander_ranks/{f=1;next} /^## /{f=0} f' docs/tools.md | grep -c 'faction_reputation'``: `1` or more.
