# Cycle 32: The signals of the current system, a new tool

**Promote:** yes — it adds one whole tool and rewords one sentence of another; nothing is half-built, and no stored format changes.

## Goal

The owner asked for the signals of the system the player is in (`docs/feature-requests.md`, "Second round", request 7, and what P8 (d) says of signals): is there a Power conflict zone here, which extraction sites, which signal sources.

1. A new state tool, `current_system_signals`, lists the signals the game has listed for the system the player is in: each by the game's type and name, with how many of it the game listed at one time and when; and for an unidentified signal source its kind, its threat level, when it expires and what spawned it.
2. A carrier's name is another player's. Carriers are counted, by carrier type, and their names are never read, held, logged or shown.
3. The tool says plainly that the list is what the game wrote, not what is there now, and that the Powers of a Power conflict zone are not in a signal's line.
4. The server instructions name the tool, and may be up to 4,000 characters.
5. A live check proves the decoder on the owner's journals, and the symbol check holds the signal types the journals write to a closed list.

## Background

- **The game writes lists, and writes them before the line they belong to.** A list of a system's signals comes just before an `FSDJump`, a `Location`, an `FSSDiscoveryScan` or a `SupercruiseExit` line, in the same second and with that line's `SystemAddress`. The request's text says "after a discovery scan" and "on leaving supercruise"; the lines come before. So the list of the system a jump arrives in is written while the journal still places the player in the system left.
- **Not at every such line.** 79 of 286 jumps had a list before them. An empty answer does not mean the system has no signals.
- **A later list writes the same signals again,** and a type and a name do not identify a signal: one list holds several conflict zones of one name. So the signals cannot be added up over time, and cannot be told apart by name.
- **Every name the game made has the game's own English text on its line.** No table of names is needed, and EDDI's table words the names differently from the game's screen.
- **5,925 of 9,634 lines are a carrier's,** named by its owner.
- **An unidentified signal source is written once,** outside those lists, with the seconds it has left. Nothing is written when it goes.

## Read first

- `CLAUDE.md`, whole.
- `docs/feature-requests.md`, "Second round": request 7, and (d) of P8.
- `docs/research/journal-keys-second-round.md`, section 1: what the game writes on a signal line, counted on the build PC. `docs/research/table-sources-second-round.md`, section 4: why no table of names is copied. `docs/decisions.md`, "2026-12-11 — The plan set from cycle 30: scope, privacy and sources".
- `internal/journal/decode.go`: the table. `powerplay.go`: `loosely`, and decoders that require their time alone. `politics.go`: `localised`, `text`, `present`. `lines.go`: `field`, `stamped`.
- `internal/journal/journaltest/lines.go` (`build`, `Unread`, `Empty`), `powerplay.go` (`orAny`, the made-up Powers), `events.go` (`Every`, `Location`, `FSDJump`), `stored.go` (`WriteStoredMoved`).
- `internal/commander/events.go`: `Login`, `Located`, `Jumped`, `CarrierJumped`, `Opt`. `state.go`: the first comment, `Apply`, `login`, `reason`. `politics.go`: a part kept from the place lines. `missions.go`: `Missions`, which takes the clock, and `view`, where a mission expires. `pledge.go`: `maxSecondsPledged`. `needs.go`: `needLogin`, and the needs of each question. `tracker.go`: `ask`, `question`, `Missions`. `views.go`: `Known`, `WarningKind`, `AllLegalStateWords`. `storage.go`: `DefaultStoredRows`.
- `internal/commander/helpers_test.go` (`session`, `jumped`, `locatedIn`, which give no address), `tracker_test.go` (`TestNeeds`, `TestStateAndTrackerAgree`), `source_test.go` (`TestEveryEventCarriesItsTime`), `rules_test.go` (`TestValuesHaveNames`, `TestLoginArrivesInParts`).
- `internal/statetools/statetools.go`, `envelope.go` (`part`, `warningWhy`, `ask`), `paging.go`, `stored.go` (`storedPageProps`), `storedmodules.go` (a tool that filters and pages), `politics.go`. In its tests: `helpers_test.go` (`fakeTracker`), `status_test.go` (`descriptionRules`, `TestOnlyListedFieldsReachTheModel`, `TestLargestAnswerFitsBudget`), `envelope_test.go` (`stateTools`, `warningKinds`, `timePropertyWords`, `eventTimes`), `tools_shared_test.go` (`TestSchemaComesFromDomain`, `largestWarningsOfEveryKind`), `politics_test.go` (`TestSystemPoliticsTexts`).
- `internal/app/app.go`: `instructions`. `app_test.go`: `maxInstructionsChars`, `TestInstructionsNameEveryTool`, `stateTools`. `golden_test.go`. `e2e_test.go`: `TestEveryQuestionHasAScenario`. `state_e2e_test.go`: `TestLogHoldsCountsAndNoJournalValue`. `powerplay_e2e_test.go` and `side_files_e2e_test.go`: tests through the real reader, on a fixed clock and on both protocol paths.
- `internal/scenarios/scenarios.go`: the comment on `Scenario.Check`, `rowsKeys`, `MI1`, `PO1` to `PO3`. `journals_test.go`: the table of builders, `buildMissionsFolder`, `TestPowerplayFoldersNameMadeUpPowers`. `livecheck.go` and `livecheck_test.go`.
- `cmd/elite-mcp/livestate_test.go`: `markedAnswer`, `brokenAnswers`. `process_test.go`: `askEachOnItsFolder`. `state_test.go`: `movedJournals`.
- `internal/livecheck/politics_test.go` and `politics_logic_test.go`: a check of decoded lines against raw lines counted from the bytes. `symbols_test.go` and `symbols_logic_test.go`: the legal states. `doc.go`.

## Builds on

Written against `feat/searches` at `eb595ea`, which holds cycles 1 to 29. Nothing of this cycle is built. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Three things an earlier cycle of the same run may have changed before this one runs:

- **The limit of the server instructions.** `maxInstructionsChars` in `internal/app/app_test.go` is 3,600 at `eb595ea`. This cycle sets it to 4,000 if it is not already. The need: each new tool is named in the instructions, and Claude Code cuts instructions at 4,096 characters.
- **Words on paging that the paging state tools share.** At `eb595ea` there are none. An earlier cycle may have added, on the state side, a test named `TestEveryPagingToolSaysToKeepTheLimit`, which fails on any tool with `limit` and `page` arguments that is not on its list, or whose `page` argument's text lacks the shared sentence that the limit must stay the same from page to page. Where the merged code has that test, `current_system_signals` joins its list, and its `page` argument carries the same sentence as the other tools', however the merged code holds them alike. Where the merged code has no such test, this cycle adds neither the test nor the sentence. The need: a model that asks a later page with another `limit` skips or repeats rows.
- **Tests that list or count the tools.** `internal/app/testdata/tool_list.json`, the golden schemas, the `stateTools` lists of `internal/app/app_test.go` and `internal/statetools/envelope_test.go`, and `TestInstructionsNameEveryTool` hold one more tool after this cycle than before it. No new number of tools is written by this cycle, in a test or in a comment. Three places already hold one, and each follows the count: `README.md`, which says in words how many tools the server offers, and two comments that say how many state tools there are, the one above `stateTools` in `internal/statetools/envelope_test.go` and the one on `envelopeSentences` in `internal/statetools/envelope.go`.

## What was measured

On 2026-12-11, from the journal files of the build PC, read-only: 37 files, one commander, 9,634 `FSSSignalDiscovered` lines. Every probe printed counts, key names, event names and the game's own closed words only. `docs/research/journal-keys-second-round.md`, section 1, has the detail of the keys, the types, the names, the timing and the lines written again; the rows on a login, on a stretch and a second, on `USS` written twice and on the rule tried were counted for this plan the same day, by throwaway scripts.

| Fact | Value |
|---|---|
| Keys on all 9,634 lines | `timestamp`, `event`, `SystemAddress` (an integer), `SignalName`, `SignalType` (texts). No line lacks any of them. |
| Other keys | `IsStation` 6,237, never false; `SignalName_Localised` 2,197; on `USS` lines only: `USSType`, `USSType_Localised`, `ThreatLevel` (an integer, 0 to 5) and `TimeRemaining` (a number with decimals, 54 to 2,492) on all 102, `SpawningFaction` and `SpawningState` on 94, `SpawningState_Localised` on 66, `SpawningFaction_Localised` on 31, `SpawningPower` on 8, `OpposingPower` on 1. A `USS` line has a faction and a state, or a Power, never both. |
| `SignalType` | 18 words: `FleetCarrier` 5,761, `Combat` 1,032, `ResourceExtraction` 730, `Installation` 594, `Outpost` 391, `NavBeacon` 332, `Megaship` 211, `SquadronCarrier` 164, `StationCoriolis` 140, `USS` 102, `StationONeilCylinder` 65, `StationBernalSphere` 55, `StationONeilOrbis` 41, `StationMegaShip` 9, `TouristBeacon` 4, `Generic` 1, `StationAsteroid` 1, `StationDodec` 1. Two are a carrier's. |
| Names | A name that starts with `$` is on 2,197 lines (`Combat`, `ResourceExtraction`, `NavBeacon`, `USS`, `Generic`), and every one has `SignalName_Localised`: no line names a signal by a symbol alone. Every other name is a plain text with no localised key, 5,925 of them a carrier's. All 1,032 `Combat` names end in `:#index=N;`. |
| The game's English texts | For a conflict zone, `Conflict Zone [Low Intensity]` and the like; for the Powerplay one, `Power Conflict Zone [Medium Intensity]` (11 lines, symbol `$Warzone_Powerplay_Med`); for an extraction site, `Resource Extraction Site [Low]` and the like; `Nav Beacon`. Every `USS` line's name text is `Unidentified signal source`, and its `USSType_Localised` says the kind: `Degraded emissions`, `High grade emissions` and six more. |
| `SpawningState` | A symbol on 66 lines, whose English text is the word `None` (31) or a whole sentence about the state (35); an empty text on 28. On the 31 lines the faction is a symbol too, with the text `None`. |
| `IsStation` | True on the two carrier types and the seven `Station…` types, absent on every other line, an `Outpost` among them (391 of 391). It marks neither every station nor what may be named. |
| When a list is written | 380 stretches of signal lines with no other line between them. 347 stand just before one of four lines, in the same second and with that line's address: `FSSDiscoveryScan` (176 of the 211 such lines have one), `FSDJump` (79 of 286), `SupercruiseExit` (63 of 226), `Location` (29 of 47). The other 33 stand before other lines, and hold all 102 `USS` lines. |
| A stretch and a second | 364 stretches lie within one second. The other 16 are lines written one at a time over several seconds; 15 of them hold `USS` lines. No stretch starts in the second the one before it ended. |
| The address | 6,507 lines have the address of the last place line before them; 3,127 that of the place line they stand before (3,107 an `FSDJump`, 20 the first `Location` of the folder). No line has another. |
| A login | Every signal line follows a `Commander` line in its file, and inside a login every one comes before `Location` (1,814 lines). 15 of 44 logins have none. |
| Written again | Of 9,532 lines that are not `USS`, 5,372 repeat a type and name the same stay in a system already held. Inside one stretch, 620 `Combat` and 433 `ResourceExtraction` lines share their type and whole name with another line of it. No type with a plain name repeats a name inside a stretch. |
| `USS` written twice | Never seen: no two `USS` lines of one stay with the same kind, threat level, state and faction have expiries within 3 seconds of each other. |
| The rule of contract 3, tried on the folder by a throwaway script | Each of the 9,634 lines ends in a list. 79 jumps and 29 logins took a batch ahead; 222 place lines took none. No list has more than 35 rows, more than 32 rows that are not `USS`, or more than 22 `USS` rows. A carrier row's count equals the distinct carrier names of its list in 166 of 171 rows, is 1 or 2 below in 4, and more in 1, where carriers came and went. For every type with a plain name, the rows' counts add up to the distinct names. |
| Not in the folder | A `CarrierJump` line; a continued part of a journal file; a `USS` or a `Combat` line in a file of the game's build 4.5.0.0 (the 208 signal lines of that build show no new key and no new type). |
| EDDI (`docs/research/table-sources-second-round.md`, section 4) | Lists 18 signal types: it has `Titan`, not seen here, and lacks `StationDodec`. Its English names for signals are its own wording, not the game's. |
| The code at `eb595ea` | Server instructions: 3,446 characters. Coverage of statements: `commander` 98.0%, `journal` 98.2%, `statetools` 97.2%. Largest answer of a state tool: 44,434 of 70,000 characters; an answer with no rows and every warning is about 5,700. |

Not measured: whether signal lines come before or after a `CarrierJump` line (contract 3 takes either); what a `USS` or a conflict zone line looks like in build 4.5.0.0; the length of the new description and the size of the largest answer, which is estimated at 48,000 characters for a page of 50 rows (a row with every text is about 850). If the largest answer does not fit, the page's largest size is lowered until it does; the budget is not raised.

## What changes

| Path | What happens |
|---|---|
| `internal/commander/events.go`, a new file for the signals | The event `SignalDiscovered`; the closed list of signal types; the list, the batch ahead and their rules; the view; the bounds (contracts 1 to 3). |
| `internal/commander/state.go` | `Apply` hands the signals a login, the three place lines and the signal lines. The first comment gains the rule and says that the signals are the one part a login empties. |
| `internal/commander/needs.go`, `tracker.go`, `views.go` | The needs of the question, `Tracker.Signals`, `SignalsView`, `WarnSignalTypeNotListed` (contracts 3 and 4). |
| `internal/journal/decode.go`, a new file for the decoder | One row and its decoder (contract 1). |
| `internal/journal/journaltest/` | A builder for the line, listed in `Every`, and made-up names (contract 1.7). |
| `internal/statetools/` | A new file for the tool; `statetools.go` (the `Tracker` interface and `Register`); `envelope.go` (the words of the new warning); `politics.go` (one sentence, contract 6.2). |
| `internal/app/app.go`, `app_test.go` | The instructions and their limit (contract 6.1). |
| `internal/app/testdata/` | New: `schemas/current_system_signals.json`, `scenarios/SG1.json`, `SG2.json`, `SG3.json`. Written again: `tool_list.json`, `schemas/current_system_politics.json`. |
| `internal/scenarios/` | `SG1` to `SG3`, their checks and live checks, the builder of the folder `signals` and the stored folder `testdata/journals/signals/` (contract 8). |
| `cmd/elite-mcp/process_test.go`, `livestate_test.go` | A subtest that asks the three scenarios of the program; `markedAnswer` gains what the new live checks read. |
| `internal/livecheck/` | A new check, `TestLiveSignals`, with `TestLiveSignalsLogic`; the list `signal_types` of `TestLiveSymbols`; `doc.go` (contract 7). |
| Tests of every package above | As the acceptance criteria name them. |
| `CLAUDE.md`, `README.md`, `docs/features.md`, `docs/acceptance-questions.md` | Contract 8.6. |

Nothing changes in `internal/search`, `spansh`, `searchtools`, `engineering`, `match`, `upstream`, `toolkit`, `config` or `gamedata`, in `internal/archtest/rules_test.go` or in `NOTICE`: no table is added and nothing is copied. No stored journal folder that exists before this cycle is changed by it. No tool that exists gains or loses a property. `toolkit.ResultBudgetChars` and `gamedata.CheckedGameVersion` stay as they are. The keys the privacy guard reads do not change.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves otherwise), build what works, keep the need each contract states, and report in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not pin are the implementer's to choose.

Pinned names, because parts of the cycle, the tests and the steps below meet at them: the tool name `current_system_signals`; every argument and property name of contract 5; `commander.SignalDiscovered`, `commander.AllSignalTypes`, `commander.MaxSignalsHeld`, `commander.DefaultSignalRows`, `commander.MaxSignalRows`, `commander.SignalsView`, `commander.WarnSignalTypeNotListed`, `Tracker.Signals` and `State.Signals`; the test `TestLiveSignals` and its count line; the scenario ids `SG1`, `SG2`, `SG3` and the folder name `signals`; and the test names of the acceptance criteria.

**Invariant (the owner's decision): no carrier's name is read into an event, held, logged or shown.** <!-- PROTECTED --> A line whose `SignalType` is a carrier's gives an event with no name. So does a line whose type the closed list lacks, and a line that has no type: a name is read only for a type the server knows not to be a carrier's. A carrier's name is another player's choice. `TestSignalLinesKeepNoCarrierName`, `TestSignalsThroughTheReader/no_carrier_name_in_the_answer_or_the_log` and the figure `carrier_names=0` of `TestLiveSignals` fail when it breaks.

**Invariant: a signal is shown only under the system whose address its line gave.** The game writes the signals of the system ahead before the line of the arrival, so a signal line's own address, never the place held, says whose it is. `TestSignalRules/a_batch_before_its_jump_line` and `/a_line_of_another_system_changes_nothing_shown` fail when it breaks.

**Invariant: the answer does not depend on what was asked before.** Everything the tool's own properties show comes from lines written after the commander's last login, which every reading holds. `TestSignalsNeedALoginAlone/the_same_whatever_was_asked_before` fails when it breaks. The envelope's counts, and its warnings of dropped lines and unreadable files, are of the files held, as for every tool today.

**Invariant: no table of signal names is added, and nothing is copied from another project.** Every name the game made carries the game's own English text on its line. Validation step 6 fails when a table or `NOTICE` changes.

### 1. The line and its event

1. `journal`'s decoder table gains one row: `FSSSignalDiscovered` gives one `commander.SignalDiscovered`.
2. **It requires its time and nothing else.** Every other key is read apart, as the keys of the Powerplay lines are: a key the line lacks, or whose value is not of its type, is not given, and never drops the line. The need: `TestLiveRead` fails on any dropped line and every state answer warns of one, and the owner's folder holds thousands of these lines.
3. What the event holds, each given only when the line gives it:

   | Part | Key | As |
   |---|---|---|
   | the system's address | `SystemAddress` | the typed 64-bit id |
   | the type | `SignalType` | the game's word, as written |
   | the name | `SignalName_Localised`, or `SignalName` when the line has no such text | a text; never for a carrier's type, a type the list lacks or a line with no type |
   | the kind of signal source | `USSType_Localised`, or `USSType` | a text |
   | the threat level | `ThreatLevel` | a whole number |
   | the seconds left | `TimeRemaining` | a number with decimals |
   | the spawning state | `SpawningState_Localised`, or `SpawningState` | a text |
   | the spawning faction | `SpawningFaction_Localised`, or `SpawningFaction` | a text |
   | the spawning Power, the opposing Power | `SpawningPower`, `OpposingPower` | texts, as written |

   Each of the four texts of two keys follows one rule, the one `localised` holds for a system's government: the game's English text, or the symbol when the line has no such text. A text that is empty or only spaces is not given.
4. `IsStation` is not read: the type says what a signal is, and the flag is absent on an outpost.
5. **`commander` owns the rule that says for which types a name is read; `journal` asks it and holds no list of its own.** The need: one source for the privacy rule.
6. `commander.AllSignalTypes()` returns the closed list, the 18 words seen, in the order an answer shows them: `StationCoriolis`, `StationONeilCylinder`, `StationONeilOrbis`, `StationBernalSphere`, `StationDodec`, `StationAsteroid`, `StationMegaShip`, `Outpost`, `Megaship`, `Installation`, `NavBeacon`, `TouristBeacon`, `ResourceExtraction`, `Combat`, `Generic`, `USS`, `FleetCarrier`, `SquadronCarrier`. The last two are the carrier types. A word is on the list only when it equals one of these as written, case and all. The need: the name rule of 1.5, the `types` argument of the tool, the order of the rows and the symbol check all read it.
7. `journaltest` gains a builder for the line, listed in `Every`. Its entry in `Every` writes every key the decoder reads, and `IsStation`. A number field takes any value, as the Powerplay builders' do, so that a test can write a type the game never writes; the type takes any word. It exports made-up carrier names, which the stored folder of contract 8 uses, and every default it writes is made up or a well-known public name. It imports no project package, so it writes the type words itself.

### 2. What a type the list lacks does

The game will add types. A line of a type the list lacks is decoded and held as every other line is, with the type as the game wrote it and no name. Its row is shown with a warning (contract 3.10), and the symbol check of contract 7.2 fails and prints the word. Adding the word to the list is the whole fix: the name is then read, the `types` argument takes the word, and the check passes.

### 3. The rule, in `commander`

`commander` keeps two things for each commander, each of one system, by its address: **the list**, the signals of the system the player is in; and **the batch ahead**, the signal lines the game wrote for a system it has not placed the player in yet.

1. A place line is a `Located`, a `Jumped` or a `CarrierJumped`. The system since the login is the address and the name of the last place line applied since the commander's last `Login`; there is none until one is applied.
2. **A `Login` empties the list and the batch ahead.** The list then counts from the login's time. This is the one part of the state a login empties: the place held from before a login is not the signals' system. The need: the invariant on what was asked before, and a list that is not a day old.
3. **A signal line whose address is that of the system since the login goes into the list.** Any other signal line goes into the batch ahead, which is of one address: a line of another address starts it anew.
4. **A place line of another address than the system since the login, or the first place line since a login, makes its system the list's.** The list becomes the batch ahead when the batch is of that address, and is empty otherwise. After the first place line since a login the list still counts from the login's time; after any other, from that place line's time.
5. A place line of the address of the system since the login keeps the list, and takes the name the line gives.
6. Every place line leaves the batch ahead empty.
7. A signal line with no address or no type changes nothing. No other event changes the signals: not a death, a docking, nor the end of a login.
8. **Rows.** In the list and in the batch ahead alike:
   - A line of type `USS` is a row of its own, with the line's time, its name, kind, threat level, spawning state, faction and Powers, and its expiry: the line's time plus its seconds left. It has no expiry when the line gives no seconds left, or seconds below zero or above those of a hundred years, the bound a pledge's seconds have.
   - Every other line is counted into the row of its type and name, or of its type alone when it has no name. **The row's count is the largest number of its lines whose time is one and the same second.** The row keeps the time of its first line and of its newest. The kind, threat level, seconds left and spawning parts of a line that is not `USS` are not kept: no such line was seen to hold one.
   - Of the edges: one line gives a count of 1; a list written again gives the count it gave before; a list split over two seconds gives the larger part, never the sum.
   - The need: the game writes a list again, and one list holds several signals of one name, so neither a sum nor a set of names gives how many there are.
9. **Bounds.** The list holds at most `MaxSignalsHeld`, 200, rows, and so does the batch ahead. A line that would add a row to a full one is not held and is counted; a full one still counts lines into the rows it holds. Nothing is dropped to make room. The count of lines not held goes with the batch when it becomes the list. The need: nothing the game writes may grow the state without a bound, and the largest list seen has 35 rows.
10. `State.Signals(now)` returns the view, and a replay reads it one event at a time:
    - with no commander, not known, for the reason every part gives then;
    - with no place line since the last login, not known, as not written yet;
    - otherwise the system's name, the time the list counts from, the time of the newest signal line in the list when there is one, the rows, and the lines not held.

    A row with an expiry is expired when `now` is after it; at the very second it is not. The rows are ordered: those that are not `USS` first, by type in the list's order and then by name, a type the list lacks after the others, by its word; then the `USS` rows that are not expired, the soonest expiry first and one with no expiry after them; then the expired ones, the latest expiry first.

    A warning for rows of a type the closed list lacks, one `WarnSignalTypeNotListed` with the number of such rows, is made for the rows an answer shows, by a function of `commander` that `statetools` calls with those rows, as it calls `commander.StoredShipWarnings`. The view's `Meta` does not carry it, so an answer that a filter or a page leaves without such a row never warns of one. It holds no word.

### 4. The question

`Tracker.Signals(ctx) (SignalsView, error)` needs a login alone and reads no side file. Expiry is judged at the view's `TakenAt`, as a mission's is. `statetools.Tracker` gains the method.

### 5. `current_system_signals`

1. Arguments:

   | Argument | What it is |
   |---|---|
   | `types` | A list of the game's type words. Only rows of these types are kept; every row when absent. The schema's list of allowed words is `commander.AllSignalTypes()`. |
   | `limit`, `page` | A page of the rows kept, as the other paging state tools take them: `limit` from 1 to `commander.MaxSignalRows`, 50, with the default `commander.DefaultSignalRows`, 50; `page` from 0. The rows are paged through `pageOf`. The text of `page` is the one "Builds on" names, where the merged code has it. |

2. The answer, each property left out when it has no value, with the envelope every state answer carries:

   | Property | What it is |
   |---|---|
   | `system` | the system the list is of |
   | `listed_since` | the time the list counts from: the last login, or the line that placed the player in this system when that came later |
   | `signals_as_of` | the time of the newest signal line in the list; left out when the game has written none since `listed_since` |
   | `signals` | one page of the rows the filter keeps, in `commander`'s order |
   | `signals_total` | how many rows the list holds, whatever the filter |
   | `total`, `page`, `next_page` | how many rows the filter keeps, this page, and the page to ask for next |
   | `lines_not_held` | only when above 0: the lines of contract 3.9 |

   A row:

   | Property | What it is |
   |---|---|
   | `type` | the game's word |
   | `name` | the name; left out for a carrier's row and for a row of a type the list lacks |
   | `count` | the count of contract 3.8; 1 for a signal source |
   | `first_listed`, `last_listed` | the times of the row's first and newest line |
   | `uss_type`, `threat_level` | of a signal source, where its line gave them |
   | `expires_at`, `expired` | of a row with an expiry: the expiry, and whether it has passed by the server's reading of the clock |
   | `spawning_state`, `spawning_faction`, `spawning_power`, `opposing_power` | of a signal source, where its line gave them |

3. When the signals are not known, `system` and `signals` are listed in `not_known`, `signals` is an empty list, and no other property of the tool's own is given. An empty `signals` with nothing in `not_known` means that the game has written no signal of this system since `listed_since`.
4. **An expired signal source stays in the list, marked `expired`.** The game writes no line when a source goes, so a row that vanished between two calls would be a change the journal does not show; and a source that has just gone still says what spawns here.
5. The description says each of these, and a test holds each. A description is at most 3,999 bytes: `descriptionRules` fails at 4,000, and counts bytes, so a character outside ASCII costs more than one. Where the statements do not fit, the meaning of one property moves into that property's schema text, and no statement is dropped.
   - What the tool gives; that it reads the game's journal files on this PC, changes nothing and calls no outside service.
   - **That the list is what the game wrote, not what is there now:** signals expire and new ones appear, and a signal that has gone stays in the list.
   - When the game writes signals: as a list just before the line of an arrival, of a login, of a discovery scan and of leaving supercruise, though not at each of them, and line by line in between; and that of the four a discovery scan was seen to bring a list most often.
   - That an empty `signals` does not mean the system has none.
   - That the list starts anew at each login and each time the player arrives in another system, and that `listed_since` says from when it counts.
   - That `type` is the game's own word, with examples, and that `types` keeps the rows of the words it names.
   - That `name` is the game's own English text where its line gives one, and otherwise the name as the game wrote it.
   - That the game's line does not tell two signals of one type and name apart, so they share a row, and that `count` is the largest number of them the game listed at one time, not a sum.
   - **That a fleet carrier's or a squadron carrier's name is another player's, so the server does not read it:** the carriers of each type are one row with a count and no name.
   - That a signal of a type that is not on the server's list is shown by its type alone, with a warning.
   - That an unidentified signal source has a row for each line the game wrote of one; that `expires_at` is the time of its line plus the time left the line gave, `expired` the server's reading of the clock, and that an expired one stays, marked.
   - **That which Powers fight in a Power conflict zone is not in the signal's line, and that `current_system_politics` gives the system's Powers.**
   - That where in the system a signal is, the signals of other systems and the surface signals of bodies are not shown, and that `find_bodies` searches bodies by surface signal.
   - How the rows are paged, and that the list holds at most `MaxSignalsHeld` rows, read from the constant.
   - The envelope's text and one example, as every state description ends.
6. Schema texts, each held by a test: `signals_as_of` says what makes the game write signal lines (`TestEveryTimePropertySaysWhatWritesIt` reads every property whose name ends in `_as_of` or `_at`; `expires_at` is already among the times of one event, and `listed_since`, `first_listed` and `last_listed` are named without those endings on purpose). `spawning_state` says that the game's text for a state is a sentence about it, or `None`. `count` says that it is not a sum over time. `name` says when it is left out. `types` says that a row of a type the list lacks is shown only without the filter.
7. The words of `WarnSignalTypeNotListed` say how many rows of the answer are of a type that is not on the server's list, and that each is shown by the game's word for its type, with no name. They hold no word of the journal and name no action: the kind is in no row of `warningParts`.
8. The tool is read-only and not open-world. Its largest answer, a page of `MaxSignalRows` rows with every property and every warning kind, fits `toolkit.ResultBudgetChars`.
9. The call's log line holds counts only, as every state call's does.

### 6. Other texts a model reads

1. **The instructions.** `maxInstructionsChars` is 4,000. The instructions gain one clause for the tool, after that of `current_system_politics`: it starts with the tool's name, says `the signals the game has listed in the system the player is in`, and is at most 120 characters, counted from the first letter of the tool's name up to, and not counting, the `; ` or `. ` that ends the clause. `TestInstructionsNameEveryTool` holds those words and the name, and `TestSignalsClauseOfTheInstructions` the length.
2. **`current_system_politics`.** One sentence of its description goes: `Other systems, the stations' owners, the system's economy and its signals are not shown; find_systems searches other systems. ` In its place: `Other systems, the stations' owners and the system's economy are not shown; find_systems searches other systems, and current_system_signals lists the signals of this one. ` Nothing else of that tool changes.

### 7. Live checks

1. **`TestLiveSignals`** reads the folder through `journal` and, with no decoder, from the raw bytes, as `TestLivePolitics` does, taking the folder again at most three times while a signal line was written in between. It logs one line: `live signals: lines=%d raw_lines=%d named=%d raw_named=%d carriers=%d raw_carriers=%d carrier_names=%d sources=%d raw_sources=%d incomplete=%d unlisted_types=%d source_keys_on_other_types=%d`.
   - `lines`: the `SignalDiscovered` events decoded. `raw_lines`: the raw `FSSSignalDiscovered` lines of the files the reader reads.
   - `named`: the events that give a name. `raw_named`: the raw lines whose `SignalType` is on the list and not a carrier's, and whose `SignalName` or `SignalName_Localised` is a text that is not empty or only spaces.
   - `carriers`: the events of a carrier's type. `raw_carriers`: the raw lines of one. `carrier_names`: the events of a carrier's type that give a name.
   - `sources`: the events that give seconds left. `raw_sources`: the raw lines whose `TimeRemaining` is a number.
   - `incomplete`: the events with no address or no type. `unlisted_types`: the events whose type the list lacks.
   - `source_keys_on_other_types`: the raw lines whose `SignalType` is not `USS` and that hold any of `USSType`, `ThreatLevel`, `TimeRemaining`, `SpawningFaction`, `SpawningState`, `SpawningPower` or `OpposingPower`. It was 0 on the folder as measured. Above 0 it says that the game writes a key of a signal source on another kind of line, which the state does not keep (contract 3.8) and of which the description says, for the Powers of a Power conflict zone, that it is not there: a person must then look.
   - **It passes when `lines`, `named`, `carriers` and `sources` each equal their raw figure, and `carrier_names` and `incomplete` are 0.** `unlisted_types` is reported: the symbol check asserts it. `source_keys_on_other_types` is reported and never asserted: what the owner's folder holds on the day must not fail a check. It passes with no signal line. A decoder that reads nothing cannot pass it on a folder that has signal lines.
2. **`TestLiveSymbols`** gains the list `signal_types`: every type of a decoded signal line, judged against `commander.AllSignalTypes()` as the server compares it, its code the word as the game wrote it. It passes with nothing seen. The check may print a signal type word the list lacks, one on a line and nothing else of its line, as it prints a legal state word: a type is a word the game defines and no player types.
3. Each has its `Logic` test, with no flag, on folders built with `journaltest` or on made-up counts, that shows it can fail. Neither prints anything of the folder but what this contract names.

### 8. Scenarios, golden files and docs

1. One new stored folder, `signals`, written by a builder, asked at a time T. Its systems and its station are well-known public ones; its carriers are `journaltest`'s made-up ones, its faction and its Powers made up.
   - An older file: a login in Alpha Centauri with a list of that system's signals before its `Location`.
   - The newest file: a login more than an hour before T, with a list of Sol's signals before its `Location` in Sol, among them a station and a carrier; a signal source in Sol; then, in one second, the list of Lave's signals and the `FSDJump` into Lave, an hour before T. That list holds the station Lave Station, an installation, a nav beacon, two extraction sites of one name, two conflict zones of one name with two indices, one Power conflict zone, two fleet carriers and one squadron carrier. Forty minutes before T the game writes the list again, with a third fleet carrier and a third conflict zone of the same name; thirty minutes before T, one line of a fleet carrier alone.
   - Three signal sources in Lave: one of a faction whose time ran out forty minutes before T; one of a faction with a state, whose text is a sentence, that expires thirty minutes after T; one of a Power with an opposing Power that expires twenty-five minutes after T. No expiry lies within twenty minutes of T, so a test on the real clock sees the same rows expired.
2. Three scenarios:

   | Id | Question | Call | Folder | Its check asserts |
   |---|---|---|---|---|
   | `SG1` | Which signals has the game listed in this system, and is there a Power conflict zone? | `{}` | `signals` | the system is Lave; the rows' types in order; the station by name; two extraction sites and three conflict zones as counts on one row each; the Power conflict zone; a `FleetCarrier` row of count 3 and a `SquadronCarrier` row of count 1, each with no name; the three signal sources, two not expired, the soonest first, and one expired; no row of Sol or Alpha Centauri; `signals_total` and `total` the number of rows; and no text anywhere in the answer holds a carrier's name |
   | `SG2` | Are there unidentified signal sources here, and how long do they last? | `{"types": ["USS"]}` | `signals` | every row is of type `USS`; `total` is 3 and `signals_total` the number of rows of `SG1`; the row of the Power gives both Powers; each row not expired has an `expires_at` |
   | `SG3` | Has the game listed any signals where I am? | `{}` | `commander` | the system is Sol; `signals` is empty, `signals_total` is 0, `listed_since` is given and `signals_as_of` is not; neither `system` nor `signals` is in `not_known` |

   `rowsKeys` gains `current_system_signals` with `signals`. No `Check` asserts anything that depends on the day it is asked.
3. Each has a `LiveCheck` that carries no value: the game's state and the age as every state scenario checks them; `system` and `listed_since` given, or `system` and `signals` listed in `not_known`; `signals` a list whose every row has a `type` and a `count` above 0; **no row of type `FleetCarrier` or `SquadronCarrier` has a `name`**; `total` not above `signals_total`; and for `SG2`, every row of type `USS`. The package imports no project package, so the two carrier words are written out there. `markedAnswer` gains what these checks read. No new top-level property shares its name with a property of another state tool that is of another kind: `system`, `total`, `page` and `next_page` are what they are elsewhere.
4. `TestProcess` gains the subtest `current_system_signals_answers`, which asks each of the three of a program of its own on its own folder, in a subtest named for its id, through `askEachOnItsFolder`.
5. Golden files: the four new ones and the two written again that "What changes" names. `-update` is used for those six and for the folder `signals`, and for nothing else.
6. Docs. `docs/acceptance-questions.md`: a section for the tool with the three rows; `TestEveryQuestionHasAScenario` and `TestServerOffersExactlyTheQuestionedTools` read it. `CLAUDE.md`: what this cycle changes in the paragraphs of `journal`, `journaltest`, `commander`, `statetools`, `app` (the limit, 4,000, in place of 3,600), `scenarios` and `livecheck`; in "Commands", `Signals` added at the end of the list of the journal checks' command, a sentence on the new check in the paragraph before it, and `a signal type word its list lacks` among what a symbol check may print; in "When the game updates", step 4, `commander.AllSignalTypes` and the sentences of `current_system_signals` on when the game writes signals. `internal/livecheck/doc.go` holds the same command and gains a paragraph on `TestLiveSignals` and the new list of `TestLiveSymbols`. `README.md` and `docs/features.md` say what is built; in `docs/features.md` the limit of `current_system_politics` that says the system's signals are not shown points at the new tool. No doc and no fixture holds the name of a real carrier, or of a station or a faction read from the owner's journals: examples are made up or well-known public names.

## Traps

- No test, rule or Validation step is weakened to get a pass, and a failure caused by something outside the repository is reported, not worked around.
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **No personal data enters the repository:** no commander name, account id, ship name, visited system, station, faction, Power, carrier name or real journal line, in code, fixtures, docs, commit messages or pull request text. Fixtures are built by hand. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real journals,** but for what `CLAUDE.md` lists and contract 7.2 adds. <!-- PROTECTED -->
- A wrong tool description is a defect, not a nit: every sentence a model reads must be true of what was built.
- **The journal checks read a folder the owner is still playing in.** If one fails on something this plan does not cover, report what it printed. Do not widen a rule to pass it.
- **A login empties the signals, and nothing else of the state.** The first comment of `state.go` says that nothing is reset at a login, and `TestLoginArrivesInParts` holds that for every other part. A reviewer may flag the exception; it is contract 3.2.
- **The batch ahead is not a second list.** It holds only what the game wrote for a system before placing the player there, and the next place line takes it or empties it.
- **`count` is not a sum and not a count of distinct names.** A reviewer may propose either. A sum counts a list written again twice; a count of distinct names needs a carrier's name, or a mark made from it, which the invariant forbids, and cannot tell two conflict zones of one name apart.
- **A batch is the lines of one second, judged by their time alone.** `commander` cannot tell two stretches apart by the lines between them: most of those lines, `FSSDiscoveryScan`, `Music` and `Scan` among them, are not decoded.
- **The test helpers `jumped` and `locatedIn` of `commander` give every system the address 0.** A test of the signals builds its place lines with an address for each system.
- **Looks reusable and is not:** `Place().System` and the politics' system are kept across a login, and the signals' system is not; `storedPageProps` gives the stored tools' bounds; `needPlace` is not a need of this question.
- **Dead ends:** a table of names from EDDI (its wording is not the game's, and every symbol's line has the game's text); `IsStation` as the mark of what may be named (true on carriers, absent on outposts); a stretch of signal lines as the batch (not visible to `commander`).
- **Every decoded event is held for the life of the process.** The event holds nothing but what contract 1.3 lists.
- **Descriptions.** The new one is at most 3,999 bytes, opens with what the tool does, and ends with the envelope's text and one example that is a call the tool accepts. That of `current_system_politics` is 2,796 bytes before its sentence changes.
- **The largest answers.** `warningKinds` gains the new kind, so every largest answer carries its sentence; the largest today is 44,434 of 70,000 characters.
- **Scenario times.** The child-process tests ask `SG1` and `SG2` on the real clock, on the folder moved in time, which keeps every gap; contract 8.1 keeps every expiry twenty minutes or more from T.
- **Tests that fail on purpose,** found by reading, until their expectations follow this plan. Look for others before the first full test run.
  - `journal`: `TestDecodeTable` and `TestEveryBuilderWritesALineItsDecoderReads`, until the new row has its case and its builder.
  - `commander`: `TestGameNewerThanChecked/every_view`, which finds the `Tracker`'s questions by reflection and wants a fixed number of them, 15 at `eb595ea`: `Tracker.Signals` makes it one more than the merged code holds. `TestEveryEventCarriesItsTime` and `TestValuesHaveNames` each gain the new value.
  - `statetools`: the test package stops compiling until `fakeTracker` has the new method; then `TestEveryStateDescriptionSharesTheEnvelopeSentence` and `TestEveryTimePropertySaysWhatWritesIt`, until their lists hold the tool; `TestWarningWording`, until the new kind has its case; `TestSystemPoliticsTexts/not_shown`, for the sentence that goes; and, where the merged code has it, `TestEveryPagingToolSaysToKeepTheLimit`, until its list holds the tool and the `page` argument has the shared text ("Builds on").
  - `app`: `TestToolSchemasMatchGolden` for `tool_list` and `current_system_politics`; `TestInstructionsNameEveryTool`; `TestToolAnnotations`, until its `stateTools` holds the tool; `TestEveryQuestionHasAScenario` and `TestServerOffersExactlyTheQuestionedTools`, until the question file, the scenarios and the tools agree.
  - `cmd/elite-mcp`: `TestLiveStatePrintsNoValue`, until `markedAnswer` passes the new live checks.
- **Tests that must pass unchanged:** `TestLoginArrivesInParts`, `TestCommandersAreKeptApart`, `TestLegacyFileIsSkipped`, `TestPoliticsRules`, `TestStateAndTrackerAgree`, `TestNeeds` and `TestWalkBack` (`commander`); `TestOnlyKnownEventsAreDecoded` and `TestChatAndSocialLinesHaveNoDecoder` (`journal`); `TestScenarios/PO1`, `/PO2`, `/PO3`, `/CS1` (`app`); `TestStoredJournalsMatchTheirBuilders` for every folder that exists before this cycle.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- The signals of any other system, and a filter on `find_systems` for extraction sites or conflict zones: no source the server reads lists them.
- Which Powers fight in a Power conflict zone, and where in the system a signal is: the line gives neither.
- The surface signals of bodies (`FSSBodySignals`, `SAASignalsFound`) and every other scan line: no decoder.
- A table of signal names, and any word of the server's own for a kind of signal: the game's words are passed on.
- A carrier's name in any form, a count of distinct carriers, and reading `IsStation`.
- `Titan`, which EDDI lists and no journal read shows: it is added when the symbol check names it.
- Dropping rows from a full list, and treating two lines of one signal source as one: neither was seen to be needed.
- What a threat level or a kind of signal source means.
- Widening the keys the privacy guard reads to carriers' names: thousands of short texts would make its hits meaningless.
- Raising `gamedata.CheckedGameVersion`.
- `docs/status.md`, `docs/decisions.md`, `docs/feature-requests.md` and `docs/plans/`: the record of the run, which the session writes after it.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | The line decodes to its event with each key it holds, read apart; a line with only its time decodes; a key of the wrong type is not given; a line with no time is dropped. | `TestDecodeSignals` (`journal`, new) with the subtests `a_station`, `a_symbol_name_with_its_text`, `a_symbol_name_with_no_text`, `a_signal_source_of_a_faction`, `a_signal_source_of_a_power`, `only_its_time`, `each_key_of_the_wrong_type`, `empty_texts`, `no_timestamp_is_dropped`; `TestDecodeTable`; `TestEveryBuilderWritesALineItsDecoderReads`; the fuzz target `FuzzDecodeLine` |
| 2 | No carrier's name, and no name of a type the list lacks, is in an event, whatever `IsStation` says. | `TestSignalLinesKeepNoCarrierName` (`journal`, new) with the subtests `a_fleet_carrier`, `a_squadron_carrier`, `a_type_not_on_the_list`, `a_line_with_no_type`, `is_station_changes_nothing` |
| 3 | The closed list is the 18 words in order, two of them a carrier's, compared as written. | `TestSignalTypes` (`commander`, new) |
| 4 | The list and the batch ahead follow contract 3. | `TestSignalRules` (`commander`, new) with the subtests `a_batch_before_its_jump_line`, `a_login_batch_before_its_place_line`, `a_line_of_the_system_held`, `a_jump_away_drops_the_list`, `a_jump_with_no_batch_gives_an_empty_list`, `a_place_line_of_the_same_system_keeps_it`, `a_login_starts_anew`, `a_line_of_another_system_changes_nothing_shown`, `the_batch_ahead_holds_one_system`, `a_line_with_no_address_or_type_changes_nothing`, `not_known_before_a_place_line`, `not_known_before_a_login`, `another_commander` |
| 5 | The rows follow contract 3.8 to 3.10. | `TestSignalRows` (`commander`, new) with the subtests `listed_twice_is_counted_once`, `several_of_one_name_in_one_list`, `the_largest_list_counts`, `a_list_split_over_two_seconds`, `carriers_are_one_row_a_type`, `a_type_not_on_the_list_is_warned`, `a_signal_source_is_a_row_of_its_own`, `a_full_list_takes_no_new_row`, `rows_in_order` |
| 6 | A signal source expires on the clock, and only with a time left the rule takes. | `TestSignalExpiry` (`commander`, new) with the subtests `not_expired_before`, `expired_after`, `at_the_very_second`, `no_time_left_never_expires`, `a_time_left_out_of_range` |
| 7 | The question needs a login alone, and its answer does not depend on what was asked before. | `TestSignalsNeedALoginAlone` (`commander`, new, on the `Tracker`) with the subtests `reads_the_newest_file_alone`, `a_newest_file_with_no_login_reads_one_back`, `the_same_whatever_was_asked_before` |
| 8 | The tool maps the view, filters and pages it, and tells an empty list from one not known. | `TestSystemSignalsOutput` (`statetools`, new) with the subtests `listed`, `carriers_have_no_name`, `a_signal_source`, `expired`, `filtered_by_type`, `paged`, `nothing_listed`, `not_known`, `a_type_not_on_the_list`, `a_filter_that_leaves_out_the_unlisted_type_gives_no_warning`, `a_full_list`; `TestOnlyListedFieldsReachTheModel/current_system_signals`; `TestSchemaComesFromDomain/current_system_signals` |
| 9 | The description says each statement of contract 5.5, and each schema text of 5.6 says what it must. | `TestSystemSignalsTexts` (`statetools`, new) with the subtests `what_it_gives`, `what_was_written_not_what_is_there`, `when_the_game_writes_signals`, `an_empty_list`, `starts_anew`, `types`, `names`, `count`, `carriers`, `a_type_not_on_the_list`, `signal_sources`, `power_conflict_zones`, `not_shown`, `paging_and_bound`, and for the schema texts `schema_signals_as_of`, `schema_spawning_state`, `schema_count`, `schema_name`, `schema_types`; `TestDescriptionRules/current_system_signals`; `TestEveryStateDescriptionSharesTheEnvelopeSentence/current_system_signals`; `TestEveryTimePropertySaysWhatWritesIt/current_system_signals` |
| 10 | The new warning has its words, the largest answer fits, and `current_system_politics` points at the new tool. | `TestWarningWording/signal_type_not_listed`; `TestLargestAnswerFitsBudget/current_system_signals`; `TestSystemPoliticsTexts/not_shown`; Validation step 7 |
| 11 | Through the real reader, on both protocol paths. | `TestSignalsThroughTheReader` (`app`, new) with the subtests `a_batch_before_its_jump_line`, `a_login_starts_the_list_anew`, `no_carrier_name_in_the_answer_or_the_log`, `expired_on_the_clock`, `the_same_whatever_was_asked_before` |
| 12 | The instructions name the tool in a clause of at most 120 characters and stay under 4,000; the server offers exactly the tools the question file names. | `TestSignalsClauseOfTheInstructions` (`app`, new); `TestInstructionsRules`, `TestInstructionsNameEveryTool`, `TestInstructionsSayToPassOnARefresh`, `TestToolAnnotations`, `TestEveryQuestionHasAScenario`, `TestServerOffersExactlyTheQuestionedTools`; Validation step 7 |
| 13 | The three scenarios pass in process and through the built program; the golden files are the ones named; the stored folder is its builder's and names made-up carriers. | `TestScenarios/SG1`, `/SG2`, `/SG3`, `TestToolSchemasMatchGolden` (`app`); `TestStoredJournalsMatchTheirBuilders/signals`, `TestSignalsFolderNamesMadeUpCarriers` (new), `TestChecks`, `TestLiveChecks`, `TestLiveChecksNeverCarryAValue`, `TestRowsReadsTheToolsList` (`scenarios`); Validation steps 11 and 14 |
| 14 | Each live check can fail. | `TestLiveSignalsLogic` (`livecheck`, new) with the subtests `matching`, `a_missed_line_fails`, `a_missed_name_fails`, `a_carrier_name_fails`, `a_missed_time_left_fails`, `an_incomplete_line_fails`, `an_unlisted_type_is_reported`, `a_source_key_on_another_type_is_counted`, `no_signal_lines_passes`, `count_line`; `TestLiveSymbolsLogic/signal_type_not_listed`, `/signal_types_listed` |
| 15 | On the owner's journals the decoder reads every signal line, keeps no carrier's name, and every type is on the list; the journal checks the checkout's `CLAUDE.md` names all pass; the built program answers, printing no value. | Validation steps 14, 15 and 16; `TestLiveStatePrintsNoValue` (`cmd/elite-mcp`) |
| 16 | No table is added and nothing is copied. | Validation step 6 |
| 17 | The docs say what is built. | Validation step 20 |

## Suggested split

A hint only. Each part needs the names of the parts before it.

| Part | Files | True when done | Model |
|---|---|---|---|
| (a) The line | `commander`: the event and the closed list. `journal`: the row and the decoder. `journaltest`: the builder | Criteria 1 to 3 | Opus: it carries the privacy rule |
| (b) The rule | `commander`: the list, the batch ahead, the view, the need, the question | Criteria 4 to 7 | Opus: it decides a rule, and the care is in what a login and a place line do |
| (c) The tool | `statetools` | Criteria 8 to 10 | Opus: words a model reads |
| (d) The live checks | `livecheck` | Criterion 14 | Opus: it reads the owner's journals, and what it may print is a privacy rule; it follows `politics_test.go` and the legal states of `symbols_test.go` |
| (e) The scenarios, the wiring and the docs | `scenarios`, `app`, `cmd/elite-mcp`, the docs | Criteria 11 to 13 and 17 | Opus: the instructions and the live checks' rules are judgment |

## Manual checks after the run

- With the game running, jump into a populated system, sound the discovery scanner, and ask for the signals of the system: the rows match the navigation panel's list by type, name and number, and each carrier type's count is the number of carriers of that type the panel lists. No carrier's name is in the answer.
- Ask again after a signal source's timer has run out: its row is marked `expired`.
- In a system with a conflict zone or a signal source in the game's build 4.5.0.0, run the journal checks of `CLAUDE.md`'s Commands afterwards: no such line of that build has been read yet. In the line `live signals:`, `source_keys_on_other_types` above 0 says that a line which is no signal source holds a key of one, such as the Powers of a Power conflict zone. The tool's sentence that those Powers are not in a signal's line is then read again against the key names of such a line, and no value of it.

The PR description must carry all of this section.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network. This cycle changes nothing a search runs through, so the live tests against Spansh are not among the steps.
- Steps 14, 15, 16 and 17 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Where a step compares with `origin/feat/searches`, it uses the branch as the checkout already has it. It was fetched when this cycle's worktree was made, so each line a comparison prints is of this cycle's change.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line. A subtest's line may carry a protocol path after its name, such as `/newest`.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real journals prints counts and the names of checks and fields only, and a symbol check may print a game word a list lacks. If one fails, report what it printed. Do not copy any other value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- Step 18 fails if any `elite-mcp.exe` is running on this PC, whoever started it.
- An adjustment to a contract is reported in the pull request's description. A step that names an adjusted thing is run against what was built; a step that checks an invariant is run as written.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Run `go test ./... -count=1`, in the foreground with a timeout of 600000 ms. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/search internal/spansh internal/match internal/upstream internal/config internal/archtest/rules_test.go internal/gamedata/data NOTICE`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata/journals/signals`. It prints three lines or more, and every line starts with `A`.
7. Run `grep -cE "\bmaxInstructionsChars\s+=\s+4000\b" internal/app/app_test.go` and `grep -c '"FSSSignalDiscovered":' internal/journal/decode.go`. Each prints `1`. Then run `grep -c "current_system_signals lists the signals of this one" internal/app/testdata/schemas/current_system_politics.json`. It prints `1`. Then run `grep -c "its signals are not shown" internal/app/testdata/schemas/current_system_politics.json`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected).
8. Run `go test ./internal/journal -count=1 -v -run '^(TestDecodeSignals|TestSignalLinesKeepNoCarrierName|TestDecodeTable|TestEveryBuilderWritesALineItsDecoderReads|TestOptionalFieldsMayBeAbsent|TestOnlyKnownEventsAreDecoded|TestChatAndSocialLinesHaveNoDecoder)$'`. The output has a `--- PASS:` line for each of the seven tests and for every subtest named in criteria 1 and 2, and no `--- FAIL` line. Then run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`, in the foreground with a timeout of 600000 ms. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
9. Run `go test ./internal/commander -count=1 -v -run '^(TestSignalTypes|TestSignalRules|TestSignalRows|TestSignalExpiry|TestSignalsNeedALoginAlone|TestEveryEventCarriesItsTime|TestValuesHaveNames|TestLoginArrivesInParts|TestCommandersAreKeptApart|TestLegacyFileIsSkipped|TestPoliticsRules|TestStateAndTrackerAgree|TestNeeds|TestWalkBack)$'`. The output has a `--- PASS:` line for each of the fourteen tests and for every subtest named in criteria 4, 5, 6 and 7, and no `--- FAIL` line.
10. Run `go test ./internal/statetools -count=1 -v -run '^(TestSystemSignalsOutput|TestSystemSignalsTexts|TestSystemPoliticsTexts|TestOnlyListedFieldsReachTheModel|TestDescriptionRules|TestLargestAnswerFitsBudget|TestSchemaComesFromDomain|TestEveryStateDescriptionSharesTheEnvelopeSentence|TestEnvelopeSentenceSaysWhatAsOfIs|TestEveryTimePropertySaysWhatWritesIt|TestWarningWording)$'`. The output has a `--- PASS:` line for each of the eleven tests, for every subtest named in criteria 8, 9 and 10, and for the subtest `current_system_signals` of each of `TestOnlyListedFieldsReachTheModel`, `TestDescriptionRules`, `TestLargestAnswerFitsBudget`, `TestSchemaComesFromDomain`, `TestEveryStateDescriptionSharesTheEnvelopeSentence`, `TestEnvelopeSentenceSaysWhatAsOfIs` and `TestEveryTimePropertySaysWhatWritesIt`. There is no `--- FAIL` line. Record in the results the line `largest answer:` that follows `TestLargestAnswerFitsBudget/current_system_signals`.
11. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestToolAnnotations|TestInstructionsRules|TestInstructionsNameEveryTool|TestInstructionsSayToPassOnARefresh|TestSignalsClauseOfTheInstructions|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestSignalsThroughTheReader|TestLogHoldsCountsAndNoJournalValue|TestChecks|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestAllIsComplete|TestEveryScenarioHasItsData|TestRowsReadsTheToolsList|TestOnlyStateScenariosHaveALiveCheck|TestStoredJournalsMatchTheirBuilders|TestSignalsFolderNamesMadeUpCarriers)$'`. The output has a `--- PASS:` line for each of the twenty-one tests, for `TestScenarios/SG1`, `/SG2`, `/SG3`, `/PO1`, `/PO2`, `/PO3` and `/CS1`, for `TestStoredJournalsMatchTheirBuilders/signals` and `/commander`, and for every subtest named in criterion 11. There is no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/ internal/app/testdata/tool_list.json`. It prints exactly six lines: one starting with `A` for each of `schemas/current_system_signals.json`, `scenarios/SG1.json`, `scenarios/SG2.json` and `scenarios/SG3.json`, and one starting with `M` for each of `schemas/current_system_politics.json` and `tool_list.json`.
12. Run `go test ./internal/livecheck -count=1 -v -run '^(TestLiveSignalsLogic|TestLiveSymbolsLogic|TestLivePoliticsLogic)$'`. The output has a `--- PASS:` line for each of the three tests and for every subtest named in criterion 14, and no `--- FAIL` line. The real journal folder is not read.
13. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -cover ./internal/commander ./internal/journal ./internal/statetools`. Each of the three lines reports coverage of 95.0% of statements or more.
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp.exe`, in the foreground with a timeout of 600000 ms. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, and for the three other tests named, and no `--- FAIL` line. Under each of the two there is a `--- PASS:` line for `current_system_signals_answers/SG1`, `current_system_signals_answers/SG2` and `current_system_signals_answers/SG3`: six lines in all. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState` and for each of its subtests, one for every state scenario, among them `TestLiveState/SG1`, `TestLiveState/SG2` and `TestLiveState/SG3`; it has no `--- SKIP` line and no `--- FAIL` line. Each of the three has a line that starts `live state: SG` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
15. Run `go test ./internal/livecheck -count=1 -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles|Signals)$' -v -args -journal`, in the foreground with a timeout of 600000 ms. It reads the real journal folder. The output has a `--- PASS:` line for each of the fifteen tests, no `--- SKIP` line and no `--- FAIL` line. The line that starts `live signals:` has `lines=` followed by a number above 1000 and `raw_lines=` followed by the same number; `named=` and `raw_named=` followed by one and the same number, above 0; `carriers=` and `raw_carriers=` followed by one and the same number, above 0; `sources=` and `raw_sources=` followed by one and the same number; `carrier_names=0`; and `incomplete=0`. It also has a field `source_keys_on_other_types`, whose number is recorded and fails nothing. There is a `--- PASS:` line for `TestLiveSymbols/signal_types`, and the line that starts `live symbols signal_types:` has `seen=` followed by a number of 1 or more, and `unknown=0`. Record both lines in the results. Then run `go test ./internal/livecheck -count=1 -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules)$' -v -args -journal`. The output has a `--- PASS:` line for each of the five tests, no `--- SKIP` line and no `--- FAIL` line. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, in the foreground with a timeout of 600000 ms. Each reads the real journal folder. Each exits 0 with no `--- FAIL` and no `--- SKIP` line. This runs whatever journal check an earlier cycle of the run added. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Traps". If the test says the journal folder was not found, this step could not run; it has not failed.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
20. Run `grep -c "current_system_signals" CLAUDE.md README.md docs/features.md docs/acceptance-questions.md`. Each of the four lines printed ends in a number of 1 or more. Then run `grep -c "TestLiveSignals" CLAUDE.md internal/livecheck/doc.go` and `grep -c "|Signals)" CLAUDE.md internal/livecheck/doc.go`. Each of the four lines printed ends in a number of 1 or more. Then run `grep -c "AllSignalTypes" CLAUDE.md`, `grep -c "FSSSignalDiscovered" CLAUDE.md`, `grep -c "a signal type word its list lacks" CLAUDE.md` and `grep -c "4,000" CLAUDE.md`. Each prints `1` or more. Then run `grep -cE "^\| (SG1|SG2|SG3) \|" docs/acceptance-questions.md`. It prints `3`. Then run `ls internal/app/testdata/schemas/*.json | wc -l` and `grep -o "offers [a-z-]* tools" README.md`. The number of tools the second prints in words is the number the first prints. Then run `grep -c "3,600" CLAUDE.md` and `grep -c "its signals are not shown" docs/features.md`. Each prints `0` (`grep -c` exits 1 when it prints `0`, which is expected).
