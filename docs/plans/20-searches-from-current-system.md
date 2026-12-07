# Cycle 20: Searches from the current system

**Promote:** yes — the seven search tools gain one behaviour: a search with no system named starts from the system the player is in. A search that names its system answers exactly as before.

## Goal

Claude can answer "where is the nearest raw material trader with a large landing pad?" and "how far is Colonia from where I am?" without asking the user where they are.

Until now a search needed its reference system named, and `system_distance` both of its ends. From this cycle `reference_system` may be left out of the six search tools, and `from_system` out of `system_distance`. The search then starts from the system the game's journal last placed the player in, and the answer says so, with how old that is.

The search side and the state side still do not know each other. `app` hands `searchtools` one plain function that returns the current system. `search` and `spansh` do not change, and no recorded answer changes.

This is the last cycle of milestone 2.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 3.1 (the dependency rule), 8 (this cycle), 10 (privacy) and 11 (the test strategy; the bullet on a search from the current system run live).
- `docs/plan.md`, sections 7 and 7.1: the test levels of milestone 1, which this cycle's search tests follow.
- `docs/decisions.md`: "Milestone 2: two decisions before the plan" and "Milestone 2: the plan's decisions".
- The code this cycle changes or builds on:
  - `internal/searchtools`: `searchtools.go` (`Register`), `common.go` (`originArgs`, the shared sentence about the reference system), `errors.go` (`toolError`, `unknownSystemText`), `distance.go`, and one search tool with its tests, for example `stations.go`.
  - `internal/app`: where `searchtools.Register` is called, the server instructions, and the end-to-end tests of an unknown system.
  - `internal/commander`: `Tracker.Place` and `PlaceView`.
  - `internal/scenarios`: how a scenario names its recorded set and its journal folder; S1 and D1.
  - `cmd/elite-mcp`: `TestLiveScenarios`, `TestLiveState`, and the tests that keep each from running the other's scenarios.

## Builds on

Everything merged through cycle 19. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers twenty tools and `docs/acceptance-questions.md` holds forty-eight questions. This cycle adds no tool and two questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/searchtools` | `Register` takes the function that gives the current system. `reference_system` and `from_system` become optional. Three new fields in an answer that started from the player's system. New error texts. The shared sentence and the seven descriptions, reworded. |
| `internal/app` | Builds that function from the `Tracker` and hands it over. The server instructions, reworded. Tests and golden files. |
| `internal/scenarios` | A scenario can name the recorded set of another scenario. Scenarios S6 and D3, with one hand-built folder. |
| `cmd/elite-mcp` | Tests only: the process tests of the two scenarios, and a live test of them against the real Spansh with a hand-built journal folder. |
| `docs/acceptance-questions.md` | S6 joins the `find_stations` section and D3 the `system_distance` section. The opening lines no longer say that every question names its systems. |
| `docs/features.md` | The row for searches from the current system says "Built"; milestone 2 is marked built. No sentence there still says that a search needs its system named, or that both systems of a distance do. |
| `README.md` | Says a search can start from where the player is, and what is then sent to Spansh. No sentence there still tells the reader to always name a system. |
| `CLAUDE.md` | The line for `searchtools` says where a missing reference system comes from; the commands section names the new live test. |

`internal/search`, `internal/spansh` and every recorded answer are unchanged, and no rule of state changes. No new package and no new import, so the `archtest` table does not change.

## Contracts

No later cycle is written against this one. The contracts here are what the tools promise the model, and what keeps the two sides apart.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/searchtools`: where the current system comes from

```go
// CurrentSystem is the system the player is in, as the server last read it.
type CurrentSystem struct {
    Name   string
    SeenAt time.Time // when the game's journal last placed the player there
}

// NoCurrentSystemError says the player's system cannot be given, and why.
type NoCurrentSystemError struct {
    Reason NoCurrentSystem // NoJournalFolder, NoLocation, CouldNotBeRead
    Cause  error           // for the log; never shown
}

// PlayerSystem returns the system the player is in, or a
// *NoCurrentSystemError.
type PlayerSystem func(ctx context.Context) (CurrentSystem, error)

func Register(s *mcp.Server, svc Searcher, now func() time.Time, player PlayerSystem, journalDirFlag string) error
```

- **`searchtools` imports nothing of the state side.** The function is a plain value; the types above are its own. <!-- PROTECTED -->
- A nil `player` means the server cannot give the player's system. A search with no system named then gets the error that asks for one.
- **The function is called only when the system was left out.** A search that names its system never calls it, so it reads no journal file and works with no journal folder at all. <!-- PROTECTED -->
- **The name of the flag that points the server at a journal folder is not typed in `searchtools`.** `journalDirFlag` is the name as `config` exports it (cycle 11); `app` passes it, as it does to `statetools.Register` (cycle 12). The text of the folder error shows it with the two dashes in front.

### `internal/app`: the function

`app` builds the `PlayerSystem` from `Tracker.Place`:

| `Tracker.Place` gives | The function returns |
|---|---|
| a place whose system is known | the system's name, and when the journal last placed the player there |
| a `commander.FolderError` | `NoJournalFolder`, with the error as its cause |
| a place that is not known, for any of the reasons of cycle 12 | `NoLocation` |
| any other error, the end of the call's time among them | `CouldNotBeRead`, with the error as its cause |

- It adds the view's read counts to the call's log line through `toolkit.Count`, as a state tool does. So the log line of a search from the player's system holds `lines_read`, `lines_dropped` and `files_walked`, and no journal value.
- The `Tracker`'s lock is released before the search goes to Spansh: `Place` returns a copy.

### `internal/searchtools`: the seven tools

- **`reference_system` is optional on the six search tools, and `from_system` on `system_distance`.** Left out, or empty once it is trimmed the way `search` trims a name, which removes all white space at its ends, it is the system the player is in. `to_system` is still required. <!-- PROTECTED -->
- The value handed to `search` is the name `PlayerSystem` gave. `search` validates it, looks it up and reports an unknown system as for any other name.
- `reference_system_only` works as before: with no system named, the search stays inside the player's system.
- **An answer that started from the player's system says so, in three properties that are present only then:**

  | Property | Meaning |
  |---|---|
  | `reference_is_player_location` (`from_is_player_location` on `system_distance`) | True: the system was not named in the call; it is where the game's journal last placed the player. |
  | `player_location_seen_at` | When the journal last placed the player there, in UTC. |
  | `player_location_age_seconds` | How old that is. Never below zero. |

  `reference_system`, or `from_system`, already names the system the search used, in every answer.
- **An answer to a search that names its system holds none of the three, and is byte for byte what it was.** Every earlier golden output is unchanged. <!-- PROTECTED -->
- The age is measured on the clock `Register` is given. `system_distance` gets that clock in this cycle.

**When the system cannot be given.** The search does not run, and the tool answers with an error result. Each text says that no system was named, why the server cannot supply one, and what to do: ask the user for the system and call again with it.

| Reason | The text also says |
|---|---|
| `NoJournalFolder` | that the server could not use a journal folder to read the player's position from, and names the flag; never a path. One text serves every folder problem of cycle 11, a folder that is missing, empty, unreadable or not a journal folder, so it does not say the folder was not found |
| `NoLocation` | that the game's journal files do not say where the player is |
| `CouldNotBeRead` | that the player's position could not be read just now |
| no function was given | that this server was started with no way to read the player's position |

**When Spansh does not know the player's system.** The error names the system, says that it is the player's current system as read from the game's journal, and that Spansh knows no system of that name, with the names Spansh offered instead when there are any. **It does not say that an argument is wrong or misspelt:** the model typed none. It asks for a system to be named. <!-- PROTECTED -->

**The player's system never reaches the log.** The log line of a search that started from the player's system holds the three read counts and, when the call failed, the kind of the failure. It holds no text that can carry a system's name: not the name Spansh did not know; not the detail of a contract breach, which can quote the reference system and a row near it (`search`'s verification puts both into its message); and not the text of an error the tools pass on unchanged, such as a request address that does not parse, which holds the system in its query. `search` does not change for this: the tool decides what it hands to the log when the system came from the journal. A named search logs what it logged before. <!-- PROTECTED -->

**The descriptions.**

- The sentence about the reference system is still written once, for the six search tools; `system_distance` has its own beside it.
- The new sentence says: `reference_system` may be left out; the search then starts from the system the player is in, read from the game's journal files on this PC; the answer says when it did, and how old the position is.
- **Every one of the seven descriptions says that the name of the player's current system is then sent to Spansh,** as a named system's is. <!-- PROTECTED -->
- No description says that a reference system must be named, and none says the server does not know where the player is.
- **The first sentence of `system_distance` changes.** Today it says the tool measures the distance between two named systems. That is no longer true of the first one: it says two systems, the first of which may be left out for the one the player is in.
- The description of the `reference_system` property, and of `from_system`, says what leaving it out does.
- At least one example in each description still names a system, and `find_stations` and `system_distance` each gain an example that names none.

### `internal/app`: the instructions

The server instructions say that a search starts from the system the user names, or, when none is named, from the system the player is in. They no longer tell the model to ask for a system first. They stay under 3,000 characters.

### `internal/scenarios`

- **A scenario can name the recorded set it is asked against.** S6 names S1's set and D3 names D1's. No recording is added, copied or changed. <!-- PROTECTED -->
- A scenario with both a recorded set and a journal folder is asked at the time its set was recorded. A test writes the folder moved in time, so that the folder's own time becomes the time the test's clock shows.
- **A scenario that has a recorded set has no `LiveCheck` and is never asked against the real journal folder.** The rule of cycle 12 becomes: a scenario with a journal folder and no recorded set has a `LiveCheck`. <!-- PROTECTED -->

The cycle adds these rows to `docs/acceptance-questions.md`, S6 to the table under `find_stations` and D3 to the table under `system_distance`, with these words:

| Id | Question | What it exercises |
|---|---|---|
| S6 | Where is the nearest raw material trader with a large landing pad? | No reference system: the search starts from the player's system |
| D3 | How far is Colonia from where I am? | No first system: the distance is measured from the player's system |

Only those two rows go in that file. The table below is for `internal/scenarios`. Both share one folder, `current_system`: the commander `Test Pilot` logs in docked at Abraham Lincoln in Sol, and the login has finished.

| ID | Call | Recorded set | `Check` |
|---|---|---|---|
| S6 | `find_stations` with `material_trader` `["raw"]` and `large_pad_only` true | S1's | everything S1's `Check` asserts; and `reference_system` is `Sol`, `reference_is_player_location` is true, and `player_location_age_seconds` is not below 0 |
| D3 | `system_distance` with `to_system` `Colonia` | D1's | `from_system` is `Sol`; `to_system` is `Colonia`; `distance_ly` is the figure D1's `Check` asserts; `from_is_player_location` is true; there is no `min_jumps` |

S6 sends Spansh the request S1 sends, body for body, which is why S1's recording serves it. D3 makes the two system lookups D1 makes.

### `cmd/elite-mcp`: live

- **`TestLiveFromCurrentSystem`** runs with `-live` and `-exe`. It writes the folder `current_system`, moved in time to now, into a temporary folder; starts the built program with `--journal-dir` set to it; asks S6 and D3, and the five calls described next, against the real Spansh; and checks each answer with its scenario's `Check`. The player's system in it is Sol, by our own folder.
- **Every search tool is run with no system named, in process and live,** as `docs/plan-milestone-2.md`, section 12, asks. Each of the seven tools has a scenario that starts from Sol: `S1`, `M1`, `P1`, `B1`, `Y1`, `T1` and `D1`. `scenarios` gives a test the same call with its starting system removed. Asked against the folder `current_system`, whose player is in Sol, written moved in time to that scenario's own recorded time as it is for S6, the server must send Spansh exactly what the scenario sends, which the replay server checks against the scenario's own golden request, and the answer must pass the scenario's own `Check` and hold the three new properties. In process this is `TestEverySearchToolStartsFromThePlayersSystem`, on the recorded sets. Live it is five more subtests of `TestLiveFromCurrentSystem`, named for the tools S6 and D3 do not cover: `find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_systems` and `find_stars`. No recording is added.
- **No test sends the real player's system to Spansh, and none prints it.** `TestLiveState` runs no scenario that has a recorded set, and `TestLiveScenarios` runs no scenario that has a journal folder. Each has a test without a flag that proves it. <!-- PROTECTED -->

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real journals,** but for one exception the owner approved on 2026-12-05: a symbol check may print a game code its table lacks. `TestLiveFromCurrentSystem` may log its answers: the folder is ours and the data is Spansh's. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **If the real Spansh answers differently from the recordings, a live step fails.** Do not change a scenario's `Check`, a verification rule or a golden file to make it pass: report what was asked and what came back.
- **A missing argument and an empty one mean the same.** Today an empty `reference_system` is an error that says a value is required. From this cycle it starts the search from the player's system. Look for tests that assert the old error.
- **The schemas change in three places each:** the list of required properties, the description of the property, and the tool's description; and the output schema gains three properties. Regenerate the seven golden schemas with `-update` and read the difference: nothing else may change.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:**
  - the six search description tests require the words "reference system must be named", and the `system_distance` test requires "both systems must be named";
  - `searchtools`' `TestReferenceSystemSentenceIsShared`, and `app`'s test that the search descriptions name a real state tool, read the old sentence;
  - `app`'s `TestInstructionsRules` reads the old instructions;
  - tests of each tool's schema require `reference_system`, or `from_system`, among the required properties;
  - tests of a call with the reference system missing, empty or made of spaces only expect a validation error, with the words "is empty, and a value is required" (in `stations_test.go`, `stars_test.go` and `distance_test.go` among others);
  - the `system_distance` description test requires the description to start with the words "between two named" systems, and allows exactly one example; the `find_stations` description test requires exactly two examples, each naming `reference_system`. Both change with the new examples;
  - five cases of `app`'s `TestBadArgumentsSendNoRequest` leave the system out or empty (`no_reference_system`, `bodies_no_reference_system`, `systems_no_reference_system`, `stars_no_reference_system`, `system_distance_empty_from`). They are no longer bad arguments. Each becomes a case of a search with no system named on a server whose journal folder is the test's own missing folder (the rule of cycle 12): it gets the error that names the flag, and still sends no request;
  - `scenarios`' tests require every search scenario to name its systems, every scenario with a journal folder to have a `LiveCheck`, and every recorded set to be read by its own scenario's id;
  - every caller of `searchtools.Register`, in code and in tests, passes three arguments.
  Look for others before the first full test run.
- **`search` must not change.** It refuses a reference system that is empty or blank, and that rule stays: the tool trims the argument the way `search` does, and when nothing is left it fills in the player's system before it builds the query.
- **Every test server has a journal folder of the test's own,** by the rule of cycle 12. Check it again here, before the argument becomes optional: a test server on the default folder would read the owner's position and send it to the replay server, which prints the request it has no answer for.
- **The age is on `Register`'s clock,** never `time.Now` inside a handler. In-process tests fix it.
- **A child process runs on the real clock.** Its test writes the folder moved in time and lets the replay server re-base the recorded times, as the process tests of cycle 12 and of milestone 1 do.
- **The whole Spansh live suite takes minutes** and makes about a hundred calls, paced. It is one Validation step; do not run it more often than a fix needs.
- **No test waits real time** beyond the pauses the live suite already has, no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- A route to what a search found, or a search along the plotted route.
- A default for any other argument from the player's state: no pad size from the ship flown, no jump range from the loadout.
- A search from a station or a body. A search starts from a system.
- Any change to what Spansh is asked, or to how its answers are verified.
- The blind test of the tool descriptions and the owner's check. They follow the run.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests. "Each of the seven tools" means a subtest named for each: `find_stations`, `find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_systems`, `find_stars` and `system_distance`.

| # | Criterion | Tests |
|---|---|---|
| 1 | `reference_system` is optional in the schema of each of the six search tools, and `from_system` in that of `system_distance`; `to_system` is still required | `searchtools`: `TestTheStartingSystemIsOptional` with a subtest for each of the seven tools; `TestToSystemIsStillRequired` |
| 2 | With no system named, and with an empty one, each tool searches from the system the function gives, and its answer holds the three new properties with the right age | `searchtools`: `TestSearchFromThePlayersSystem` with a subtest for each of the seven tools; `TestEmptySystemMeansThePlayersSystem`; `TestPlayerLocationAge` with subtests `from_the_clock`, `never_below_zero` |
| 3 | With a system named, no tool calls the function, and its answer holds none of the three properties | `searchtools`: `TestNamedSystemNeverAsksForThePlayersSystem` and `TestNamedSearchAnswerIsUnchanged`, each with a subtest for each of the seven tools |
| 4 | `reference_system_only` with no system named stays inside the player's system | `searchtools`: `TestReferenceSystemOnlyFromThePlayersSystem` |
| 5 | Each reason the system cannot be given has its text, which says no system was named, why, and to ask the user; the folder's text names the flag and no path; the search does not run | `searchtools`: `TestNoCurrentSystemWording` with subtests `no_journal_folder`, `no_location`, `could_not_be_read`, `no_function_given`; `TestNoSearchRunsWithoutASystem` |
| 6 | When Spansh does not know the player's system, the error names it, says where it came from, lists what Spansh offered, and blames no argument; an unknown system the model named is worded as before | `searchtools`: `TestUnknownPlayerSystemWording` with subtests `with_suggestions`, `without_suggestions`, `names_no_argument`; `TestUnknownNamedSystemWordingIsUnchanged` |
| 7 | The six search descriptions share one sentence about the starting system; all seven say the player's system is sent to Spansh; none says a system must be named or that the player's place is unknown; each still meets the description rules and its examples are calls the tool accepts | `searchtools`: `TestReferenceSystemSentenceIsShared`; `TestDescriptionsSayThePlayersSystemGoesToSpansh` and `TestNoDescriptionAsksForASystemToBeNamed`, each with a subtest for each of the seven tools; the seven existing description tests |
| 8 | `Register` refuses nothing new: a nil function is allowed and gives the error that asks for a system | `searchtools`: `TestRegisterWithNoPlayerSystem` |
| 9 | A scenario can name another's recorded set; each scenario has a recorded set, a journal folder or both; a scenario with a recorded set has no `LiveCheck`; one with only a folder has one | `scenarios`: `TestEveryScenarioHasItsData`, `TestAScenarioCanNameAnothersSet`, `TestOnlyStateScenariosHaveALiveCheck`, `TestAllIsComplete`, `TestStoredJournalsMatchTheirBuilders` |
| 10 | S6 and D3 pass their `Check`, and each `Check` fails on an answer that breaks it | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/S6/` and `/D3/` |
| 11 | In-process, on a fixed clock: S6 and D3 pass and match their golden output, and the server asked the replay for exactly what S1 and D1 ask; each of the seven tools, asked its Sol scenario with the starting system removed, sends what that scenario sends, passes its `Check` and holds the three new properties; every earlier scenario still passes with its golden output unchanged | `app`: `TestScenarios` with subtests `S6` and `D3`, each (both), beside the forty-eight earlier ones; `TestEverySearchToolStartsFromThePlayersSystem` with a subtest for each of the seven tools, each (both) |
| 12 | The seven search schemas match their golden files; the golden list of tools still names twenty; the annotations are unchanged | `app`: `TestToolSchemasMatchGolden` with a subtest for each of the seven tools and `/tool_list` (both); `TestToolAnnotations` |
| 13 | End to end, with no system named: no journal folder gives the error that names the flag; a folder with no location gives its error; a player's system Spansh does not know gives its error; and a call's log line holds the three read counts and never the player's system, when the call answers, when Spansh does not know the system, when Spansh breaks its contract and when the search fails with an error the tools pass on unchanged | `app`: `TestSearchFromCurrentSystemEndToEnd` with subtests `no_journal_folder`, `no_location`, `system_unknown_to_spansh`, each (both); `TestSearchFromCurrentSystemLogsCounts` with subtests `answer`, `system_unknown_to_spansh`, `source_contract_breach`, `unexpected_error`. The last two assert that no part of the error's own text is in the log, the name of the row that broke the contract among it: that the system's name is absent would also be true of a detail that never held it |
| 14 | End to end, with a system named: the search works with no journal folder, and reads no journal file when there is one | `app`: `TestNamedSearchWorksWithNoJournalFolder` (both), `TestNamedSearchReadsNoJournalFile` |
| 15 | The instructions say where a search starts, name every tool's kind of question, and stay under 3,000 characters | `app`: `TestInstructionsRules`, `TestInstructionsNameEveryTool`, `TestServerOffersExactlyTheQuestionedTools` (both), `TestEveryQuestionHasAScenario` |
| 16 | As a child process: S6 and D3 answer from the folder moved in time and the replay; a search with no system and no journal folder asks for one | `cmd/elite-mcp`: `TestProcess` with the new subtests `find_stations_from_the_current_system`, `system_distance_from_the_current_system` and `search_with_no_system_and_no_journal_folder`, under both `newest` and `older` |
| 17 | Neither live test can run the other's scenarios: the state live test runs none with a recorded set, and the search live test none with a journal folder | `cmd/elite-mcp`: `TestLiveStateNeverRunsASearch`, `TestSearchLiveTestLeavesStateScenariosOut`, `TestLiveStatePrintsNoValue` |
| 18 | The import rules hold, unchanged: the search side imports nothing of the state side | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 19 | Live, against the real Spansh with a hand-built journal folder: S6 and D3 each return without error and pass their `Check`, and so does the Sol scenario of each of the five other search tools with its starting system removed | `cmd/elite-mcp`: `TestLiveFromCurrentSystem` with subtests `S6`, `D3`, `find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_systems` and `find_stars` |
| 20 | Live, against the real Spansh: every search scenario and both distance scenarios that name their systems still pass; the adapter's own live tests pass | `cmd/elite-mcp`: `TestLiveScenarios`; `spansh`: the tests whose names start `TestLive` |
| 21 | Live, against the real journal folder: every state scenario still passes, and the checks and replays of earlier cycles still pass | `cmd/elite-mcp`: `TestLiveState`; `livecheck`: `TestLiveRead`, `TestLiveTracker`, `TestLivePlace`, `TestReplayStoredModules`, `TestReplayLoadout`, `TestReplayMaterials`, `TestReplayRecipes`, `TestReplayRolls` |
| 22 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: `searchtools` with its tests (the function, the optional argument, the new fields, the errors, the sentence); then `app`, the scenarios and the golden files; then the process and live tests and the docs.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 to 15 call the real Spansh API, read-only, about a hundred paced calls in all. Step 14 alone can take eight minutes. They send Spansh only public system names from our own scenarios; step 13 sends `Sol` as the player's system, from our own folder.
- Steps 16 to 18 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A step that reads the real journals prints counts only, except that a symbol check also prints a game code its table lacks. If one fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- This cycle adds no decoder and no table, so there is no fuzzing step and no cross-check step.
- Step 19 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/searchtools -v`. The output has a `--- PASS:` line for every `searchtools` test named in criteria 1 to 8; for each of `TestTheStartingSystemIsOptional`, `TestSearchFromThePlayersSystem`, `TestNamedSystemNeverAsksForThePlayersSystem`, `TestNamedSearchAnswerIsUnchanged`, `TestDescriptionsSayThePlayersSystemGoesToSpansh` and `TestNoDescriptionAsksForASystemToBeNamed`, a subtest for each of the seven tools has its own `--- PASS:` line. There is no `--- FAIL` line.
7. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 9 to 15; under both `/newest` and `/older` for `TestScenarios/S6` and `/D3` and for each of the forty-eight earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/S6/` and `TestChecks/D3/`. There is no `--- FAIL` line.
8. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly nine lines. Seven start with `M`, one for the schema of each of the seven tools named under "Acceptance criteria". Two start with `A`: `scenarios/S6.json` and `scenarios/D3.json`. No state tool's schema changed, and no earlier scenario's golden output changed.
9. Run `git diff --name-status origin/feat/searches -- internal/search internal/spansh internal/scenarios/testdata`. It prints at least one line, at least one of them names a path under `internal/scenarios/testdata/journals/current_system/`, and every line names a path under `internal/scenarios/testdata/journals/`. No recorded answer and no search rule changed.
10. Run `grep -rni --exclude='*_test.go' -e "does not know where the player is" -e "does not yet know where the player is" -e "does not know where you are" -e "reference system must be named" -e "both systems must be named" -e "both must be named" -e "does not start from the player's position by itself" -e "needs its reference system named" -e "so the system must be named" -e "names its systems" internal cmd README.md docs/acceptance-questions.md docs/features.md`. It prints nothing (`grep` exits 1 here, which is expected). Test files are left out, because a test that asserts the words are gone holds them. The search ignores case, so it finds the capitalised "Both systems must be named". The phrases are the ones the merged tree holds: the shared sentences and the `system_distance` sentence in `searchtools`, the server instructions in `app`, the seven golden schemas, `README.md`'s sentence that a search needs its reference system named, `docs/features.md`'s two sentences that a search's system, and both systems of a distance, must be named, and the opening lines of `docs/acceptance-questions.md`. On `de373f7`, before this cycle, the step prints a line from each of those places; it passes only once every one is reworded.
11. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed.
12. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `find_stations_from_the_current_system`, `system_distance_from_the_current_system`, `search_with_no_system_and_no_journal_folder` and one `…_answers` subtest for each of the twenty tools; and for the three other tests named. There is no `--- FAIL` line.
13. Run `go test ./cmd/elite-mcp -run '^TestLiveFromCurrentSystem$' -v -args -live -exe=bin/elite-mcp.exe`. Calls the real Spansh API, with a hand-built journal folder. The output has a `--- PASS:` line for `TestLiveFromCurrentSystem/S6`, `/D3`, `/find_commodity_markets`, `/find_ships_and_modules`, `/find_bodies`, `/find_systems` and `/find_stars`, and no `--- SKIP` line. Record in the results the time each call took. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Calls the real Spansh API. The output has a `--- PASS:` line for `TestLiveScenarios` and for a subtest for each of the twenty-four scenarios that name their systems (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`) and for `S1_older`; no line names a subtest for `S6`, `D3` or any state scenario; and there is no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
15. Run `go test ./internal/spansh -run '^TestLive' -v -args -live`. Calls the real Spansh API. The output has at least one `--- PASS:` line, no `--- FAIL` line and no `--- SKIP` line, and the package's line starts with `ok`. If Spansh cannot be reached, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -run '^(TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips)|TestReplay(StoredModules|Loadout|Materials|Recipes|Rolls))$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the fourteen tests, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. In each line that starts `replay`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record every `live` and `replay` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`), no line that names `TestLiveState/S6` or `TestLiveState/D3`, and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
18. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
19. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
20. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
21. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
22. Run `grep -c "^| S6 |\|^| D3 |" docs/acceptance-questions.md`. It prints `2`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `50`. Then run `grep -ci "names its systems" docs/acceptance-questions.md`. It prints `0` (on `de373f7` it prints `1`). Then run `grep -ci "to Spansh" README.md`. It prints `1` or more: the new sentence says what is sent to Spansh when a search starts from the player's system (on `de373f7` it prints `0`). Then run `grep -ci "needs its reference system named" README.md`. It prints `0` (on `de373f7` it prints `1`). Then run `grep -c "current system by default | 2 | Built" docs/features.md`. It prints `1`: the row for searches from the current system says "Built" (on `de373f7` it reads "Planned" and the count is `0`).
