# Cycle 3: First tool, `find_stations`

**Promote:** yes — the first search a client can use, complete on its own.

## Goal

The server offers one tool, `find_stations`, which answers questions such as "where is the nearest raw material trader with a large pad?". It is wired through every layer built so far, tested in-process and as a real process against recorded data, and run end to end against the real Spansh with the owner's own questions.

This cycle also sets the pattern the next four tools follow: how a tool is shaped, how its errors read, and how the owner's questions become test scenarios.

## Read first

- `docs/plan.md`, sections 4 (the tools), 5.4 (errors), 6 (runtime rules) and 7 (test strategy, including 7.1).
- `docs/acceptance-questions.md`: questions S1 to S3 belong to this tool.
- `docs/research/go-sdk-notes.md`, section "Tools". Two points decide whether this tool works at all: the SDK checks the encoded output against the output schema, and it checks arguments before any project code runs.
- `docs/research/stack-and-prior-art.md`, section 4 (tool design guidance): descriptions, parameter names, result size.

## Builds on

From cycle 1: `toolkit.Add`, `toolkit.Def`, `toolkit.UserError`, `toolkit.Protect`, `app.New`, `mcptest`, and the process tests in `cmd/elite-mcp`.
From cycle 2: `search.Service` and its `Stations` method, the `search` vocabularies, limits and typed errors, `spansh.New`, `upstream.New`, and the replay helper `spanshtest`.

If the merged code names any of these differently, use the merged names.

## What changes

| Path | What it is |
|---|---|
| `internal/searchtools` | New. The search tools; this cycle adds `find_stations`. |
| `internal/scenarios` | New. The owner's questions as executable scenarios. Imported by test files only. |
| `internal/app` | Wires the HTTP caller, the Spansh adapter, the search service and the tools. Holds the real server instructions. |
| `internal/toolkit` | Gains the result size budget (one constant). |
| `cmd/elite-mcp` | Its tests grow: a tool call as a child process, and the live end-to-end test. No change to `run`. |
| `internal/archtest` | New rows (below). |
| `README.md` | A short "Trying it" section. |
| `CLAUDE.md` | The package layout gains the two new packages. |

## Contracts

Later cycles are written against the names and shapes in this section, so keep them where you can. Where the code shows one to be wrong or awkward, change it, and say what changed and why in the pull request description; the reconciler brings later plans into line. The rules marked `PROTECTED` are decisions, and no change in this or a later cycle may weaken them.

### `internal/searchtools`

```go
// What the tools need from the domain. *search.Service satisfies it.
type Searcher interface {
    Stations(ctx context.Context, q search.StationQuery) (search.StationPage, error)
}

func Register(s *mcp.Server, svc Searcher, now func() time.Time) error
```

Tools reach a data source only through the search domain, which verifies every result. No tool calls an adapter directly. <!-- PROTECTED -->

### The tool `find_stations`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `reference_system` | string, required | The system to measure distance from. |
| `max_distance_ly` | number above 0, optional | No limit when absent. |
| `services` | list of `StationService` values | The station must offer every one. |
| `material_trader` | list of `MaterialTrader` values | The station must have one of these kinds. |
| `technology_broker` | list of `TechBroker` values | The station must have one of these kinds. |
| `large_pad_only` | boolean | Only stations with a large landing pad. |
| `max_arrival_ls` | number above 0, optional | Greatest distance from the arrival star. |
| `location` | a `StationLocation` value (`any`, `orbital` or `planetary`); default `any` | |
| `include_fleet_carriers` | boolean, default false | |
| `include_settlements` | boolean, default false | Odyssey on-foot settlements. |
| `limit` | integer from 1 to `search.MaxLimit`; default `search.DefaultLimit` | |
| `page` | integer from 0; default 0 | |

Output properties:

| Property | Type | Meaning |
|---|---|---|
| `reference_system` | string | The canonical name the search used. |
| `stations` | list of rows | Never absent and never null; empty when nothing matched. |
| `total` | integer | How many stations matched. |
| `total_is_capped` | boolean | True when Spansh stopped counting; `total` is then a lower bound. |
| `page` | integer | |
| `next_page` | integer | Present only when there are more results. |
| `hint` | string | Present only when there is something useful to say, for example how to widen a search that found nothing. |
| `data_source` | string | Names Spansh and says the data is reported by players. |

Each row: `name`, `system`, `type` (Spansh's own type name), `kind` (`station`, `fleet_carrier` or `settlement`), `distance_ly` (two decimals), `arrival_ls` (whole number), `largest_pad` (`small`, `medium`, `large` or `unknown`), `planetary`, `services` (list), `material_trader` and `technology_broker` (each present only when the station has one), `updated_at` (UTC, RFC 3339) and `age_hours` (whole hours between `updated_at` and now).

Rows carry names and no ids.

Rules for every tool, starting here:

- **Every enum list, limit and default in a tool's schema comes from `search`. None is typed into `searchtools`.** <!-- PROTECTED -->
- They reach the schema through `toolkit.Def.Props`, or through whatever cycle 1 built for that purpose.
- **Zero results is a normal answer**: an empty list, a `hint`, and no error. <!-- PROTECTED -->
- **Units are in the property names.** Numbers are rounded as stated above.
- **The description** says, in at least four sentences and with the key words first: what the tool finds; that fleet carriers and settlements are left out unless asked for; that the data is reported by players and each row says how old it is; that a reference system must be named. It ends with one example call. It stays under 4,000 characters.

### Error wording

`searchtools` turns each domain error into text for the model with `toolkit.UserError`. The text says what was wrong, the value that caused it, and what to try.

| Domain error | What the model is told |
|---|---|
| `*search.InvalidQueryError` | The field and the problem. |
| `*search.UnknownSystemError` | No system has that exact name; the names Spansh offered instead, or to check the spelling when it offered none. |
| `*search.SourceUnavailableError` | Spansh could not be reached, or is limiting requests; try again shortly. |
| `*search.SourceContractError` | Spansh returned something that does not match the search, so nothing is shown; its search format may have changed; details are in the server's log. |
| anything else | Left to `toolkit`, which logs it and shows its generic message. |

### `internal/toolkit`

One new constant, `ResultBudgetChars = 40000`: the largest a tool result's JSON text may be. It is not enforced at run time. Each tool has a test that its largest possible answer fits.

### `internal/app`

`New` now also builds, in this order: the HTTP caller, with the User-Agent `buildinfo.Name + "/" + buildinfo.Version`; the Spansh adapter on `Config.SpanshURL`; the search service with `Options.Now`; and the tools.

Starting the server makes no network call. The first request to Spansh happens inside the first tool call. <!-- PROTECTED -->

`Options` gains one field for tests: a clock that is handed to the HTTP caller unchanged (`upstream.Clock` in cycle 2's contract), so an in-process test does not wait on pacing or on the retry delay. It is a Go value set by a test. It is never a flag, an environment variable or anything else a user could set: the program always runs at the real pace. The child-process tests therefore run at the real pace too, which is deliberate: they show pacing working in the real program.

The in-process tests run on a fixed time, through `Options.Now`, set to the time their fixtures were recorded, with the replay server in its as-recorded mode. That keeps their golden outputs stable. The child-process tests run on the real clock, so they use the replay server in its re-based mode and never compare an age or a timestamp with a fixed value.

The server instructions become the real text: what the server is for; that the data comes from Spansh, is reported by players, and can be hours or days old; that every search needs a reference system named by the user, because the server does not know where the player is. Key words first, under 2,000 characters.

### `internal/scenarios`

```go
type Scenario struct {
    ID       string         // as in docs/acceptance-questions.md
    Question string         // the question, word for word
    Tool     string
    Args     map[string]any // the call a model would make for this question
    WantRows bool           // true when a correct answer today has at least one row
    Check    func(result map[string]any) error // what must be true of any correct answer
}

func All() []Scenario
```

The scenarios for this cycle:

| ID | Call | `Check`: every row … | `WantRows` |
|---|---|---|---|
| S1 | `reference_system` `Sol`, `material_trader` `["raw"]`, `large_pad_only` true | has `material_trader` `raw` and `largest_pad` `large`; `kind` is `station`; rows are in order of `distance_ly` | true |
| S2 | `reference_system` `Shinrarta Dezhra`, `technology_broker` `["guardian"]`, `max_distance_ly` 100, `location` `orbital`, `max_arrival_ls` 2000 | has `technology_broker` `guardian`, `distance_ly` at most 100, `planetary` false, `arrival_ls` at most 2000 | false |
| S3 | `reference_system` `Deciat`, `services` `["interstellar_factors"]` | lists `interstellar_factors` among its `services`; `kind` is not `fleet_carrier`; rows are in order of `distance_ly` | true |

`Check` never asserts a count, a station name or a price: those change daily.

Each scenario's recorded responses and golden request bodies live in one place, `internal/scenarios/testdata/<id>/`, and `scenarios` exposes them as an `fs.FS`. The in-process tests in `app` and the child-process tests in `cmd/elite-mcp` hand that same set to the replay server, so the two levels cannot drift apart. `scenarios` imports no project package; the test that uses it joins it to `spanshtest`.

### `internal/archtest` table, new and changed rows

| Package | Project imports | Third-party | `net/http` |
|---|---|---|---|
| `internal/searchtools` | `search`, `toolkit` | SDK | no |
| `internal/scenarios` | none | none | no |
| `internal/app` | `config`, `buildinfo`, `toolkit`, `searchtools`, `search`, `spansh`, `upstream` | SDK | no |

`internal/scenarios` may be imported from test files only. Test files may import it and `internal/spansh/spanshtest`.

## Rules and traps

- **A nil slice encodes as `null`, and the output schema does not catch it**: the library that infers schemas allows `null` for a Go slice. A list the contract calls never absent, such as `stations`, is built as an empty list and never left nil. `TestZeroResultsIsANormalAnswer` and `TestZeroResultsEndToEnd` assert the text `"stations":[]` in the result's JSON; a passing schema check is not enough.
- **No custom JSON encoding on any output type**, and no `,string` tag option. See the notes.
- **Leave the result's `Content` nil.** Hints go in the `hint` property.
- **A default in the schema tells the model what will happen; it is never what makes it happen.** `search` applies every default when it normalises a query, so a call behaves the same whether or not the SDK fills a missing argument in. Do not rely on the SDK to apply a default, least of all inside the items of a list.
- **Arguments that break the schema never reach this package.** The SDK rejects them with its own wording. Do not write tests that expect `searchtools` wording for a wrong enum value or an unknown property.
- **The replay server compares request bodies with golden files.** A scenario's recorded response must be the response to the request that scenario really produces.
- **Cycle 1's test `TestListsNoToolsWithStaticList` stops being true** once the server has a tool. Replace it with `TestToolListIsStatic` (both), which keeps the half that still holds: the server advertises a tool list that does not change. Say so in the pull request description, so the removal is not read as a weakened test.
- **An in-process test that reaches the HTTP caller passes the no-wait clock.** Otherwise the package's tests take minutes.
- **Fixtures** follow the rules of cycle 2: trimmed by hand, public game data only, made-up names for fleet carriers.
- **Live calls** use the built program with its default settings, so they go out as `elite-mcp/dev`, one per second. The live test for this cycle makes about 15 calls.
- **If Spansh behaves differently from the verification files, stop** and report the cycle as blocked. Do not change a scenario's `Check`, a verification rule or a golden file to make a live test pass. <!-- PROTECTED -->
- **No goroutines** (enforced by `archtest`).

## Out of scope

- The other four tools (cycles 4 to 7).
- A default reference system. The server does not know where the player is until milestone 2.
- Changing `search`, `spansh` or `upstream`, beyond a fix that this cycle's tests show is needed. Say so in the pull request description if one is made.
- An install guide, a licence, packaging. The "Trying it" section is three short steps, not a guide.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests, as the last level of the name.

A test with one case per tool has one subtest per tool, named after the tool: `TestSchemaComesFromDomain/find_stations`, `TestLargestAnswerFitsBudget/find_stations`, `TestDescriptionRules/find_stations`, `TestToolAnnotations/find_stations` and `TestToolSchemasMatchGolden/find_stations/newest`. Each later cycle adds its own tool's subtest, and its Validation names that subtest, because the bare test name already passes before the cycle starts.

| # | Criterion | Tests |
|---|---|---|
| 1 | Each input property maps to the right field of `search.StationQuery`, including `location` to the planetary filter and absent values to "no limit" | `searchtools`: `TestFindStationsBuildsQuery` with one subtest per property |
| 2 | A page maps to the output as specified: rounding, `age_hours` from the given clock, `kind`, `next_page` present only when there are more results, optional row properties absent when empty | `searchtools`: `TestFindStationsBuildsOutput` |
| 3 | A search that finds nothing returns an empty list, a hint and no error, and the result passes the output schema | `searchtools`: `TestZeroResultsIsANormalAnswer`; `app`: `TestZeroResultsEndToEnd` (both) |
| 4 | Each domain error becomes the specified text, and an unexpected error becomes the generic message | `searchtools`: `TestErrorWording` with one subtest per row of the table |
| 5 | The tool's schema enums, limits and defaults equal the values in `search` | `searchtools`: `TestSchemaComesFromDomain` |
| 6 | The tool list matches a golden file, and each tool's description, input schema and output schema match that tool's own golden file, `internal/app/testdata/schemas/<tool name>.json` (here `internal/app/testdata/schemas/find_stations.json`; later cycles' Validation compares these files by that path), so a change to the contract is always deliberate and adding a tool never touches another tool's file | `app`: `TestToolSchemasMatchGolden` (both) |
| 7 | The tool is read-only and open-world, and its description meets the stated rules | `app`: `TestToolAnnotations`; `searchtools`: `TestDescriptionRules` |
| 8 | Each of S1, S2 and S3 runs in-process against recorded data, passes its `Check`, and matches its golden output | `app`: `TestScenarios` with subtests `S1`, `S2`, `S3`, each (both) |
| 9 | Every question in `docs/acceptance-questions.md` for a tool this server offers has a scenario, and every scenario id is in that file | `app`: `TestEveryQuestionHasAScenario` |
| 10 | End to end, an unknown system is an error result naming the candidates; a recorded response in which Spansh ignored a filter is an error result with no rows; a Spansh outage is an error result; arguments outside the schema are rejected before any request is sent | `app`: `TestUnknownSystemEndToEnd`, `TestIgnoredFilterEndToEnd`, `TestOutageEndToEnd`, `TestBadArgumentsSendNoRequest` (each both) |
| 11 | No request reaches Spansh before the first tool call, and the server still advertises a static tool list | `app`: `TestNoRequestBeforeFirstToolCall` (both), `TestToolListIsStatic` (both) |
| 12 | The largest possible answer (the maximum number of rows, each with every service) fits `toolkit.ResultBudgetChars` | `searchtools`: `TestLargestAnswerFitsBudget` |
| 13 | The server instructions meet the stated rules | `app`: `TestInstructionsRules` |
| 14 | As a child process over real stdio, with the replay server behind it: the tool answers S1; no request reaches the replay server before that call; the process exits when stdin closes | `cmd/elite-mcp`: `TestProcess` with the new subtests `find_stations_answers` and `no_request_before_first_call` under both `newest` and `older`, beside the four from cycle 1 |
| 15 | Live, through the built program and the real Spansh: S1, S2 and S3 each return without error, pass their `Check`, and return at least one row where `WantRows` is true; S1 also passes on the older protocol path | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `S1`, `S2`, `S3` and `S1_older` |
| 16 | The import rules hold with the new packages | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` |

`TestLiveScenarios` runs only when both `-live` and `-exe` are given. It logs, for each call, how long it took, and for each process, how long it took to answer its first request.

Suggested split, as a hint: `scenarios` and `searchtools` with their unit tests (strongest model: the shapes set the pattern for four more tools); then the wiring in `app` with the in-process tests and fixtures; then the process and live tests and the docs.


## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Only step 12 uses the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/searchtools -v`. The output has a `--- PASS:` line for `TestFindStationsBuildsQuery` and each of its subtests, `TestFindStationsBuildsOutput`, `TestZeroResultsIsANormalAnswer`, `TestErrorWording` and each of its subtests, `TestSchemaComesFromDomain/find_stations`, `TestDescriptionRules/find_stations` and `TestLargestAnswerFitsBudget/find_stations`. There is no `--- FAIL` and no `--- SKIP` line.
6. Run `go test ./internal/app -v`. The output has a `--- PASS:` line, under both `/newest` and `/older` where marked (both), for: `TestScenarios/S1`, `TestScenarios/S2`, `TestScenarios/S3`, `TestZeroResultsEndToEnd`, `TestToolSchemasMatchGolden/find_stations`, `TestUnknownSystemEndToEnd`, `TestIgnoredFilterEndToEnd`, `TestOutageEndToEnd`, `TestBadArgumentsSendNoRequest`, `TestNoRequestBeforeFirstToolCall`, `TestToolListIsStatic`; and for `TestToolAnnotations/find_stations`, `TestEveryQuestionHasAScenario` and `TestInstructionsRules`. The time on the package's `ok` line is under 60 seconds, which shows the in-process tests do not wait on pacing.
7. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
8. Run `go test ./cmd/elite-mcp -v`. The output has a `--- PASS:` line for each of the six subtests (`serves_tool_list`, `unknown_method_gets_error_reply`, `logs_go_to_stderr_only`, `exits_when_stdin_closes`, `find_stations_answers`, `no_request_before_first_call`) under both `TestProcess/newest` and `TestProcess/older`. `TestLiveScenarios` shows `--- SKIP`.
9. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
10. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
11. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for each of the six subtests under both `TestProcess/newest` and `TestProcess/older`, and a log line showing that the program under test was the built one: a path that ends in `elite-mcp.exe` inside `bin`.
12. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 15 read-only calls to spansh.co.uk, which can take a minute. The output has a `--- PASS:` line for `TestLiveScenarios/S1`, `/S2`, `/S3` and `/S1_older`, and no `--- SKIP` line. Record in the results the logged time of each call and each process's time to its first answer. If Spansh cannot be reached, this step could not run; it has not failed.
13. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. No copy of the server is installed on this PC during this run, so any match is a leak.
14. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
