# High-level plan

**Status:** approved by the owner on 2026-12-04, together with the ten decisions in section 2 and the question list in `docs/acceptance-questions.md`. The seven per-cycle plan files are cut from it. **Extended on 2026-12-05** by three more cycles the owner approved after the first run: a star search (cycle 8), new filters on the search tools (cycle 9) and the distance between two systems (cycle 10). All three are built and merged into `feat/searches`. They are marked where they appear below; the record of each approval is in `docs/decisions.md`.

This plan says what gets built, how it is split into packages, which package owns which data, how it is tested, and in what order the build cycles run. It is the source for the per-cycle plan files that `run-pr-cycles` takes. Decisions already made are in `docs/decisions.md` and are not reopened here. The facts behind the design are in `docs/research/`; this plan cites them, it does not repeat them.

Two independent reviews of the first draft are folded in: one against the owner's decisions and the research, one against the SDK's source code. Section 12 lists what they changed.

## 1. Summary

- **Milestone 1, searches** is planned in full: five search tools backed by Spansh, built in seven cycles in one unattended run, followed by the owner's hands-on check.
- **Added on 2026-12-05:** a sixth search tool, `find_stars` (cycle 8); new filters on the existing tools (cycle 9); and a seventh tool that is not a search, `system_distance` (cycle 10). All three are built and merged. Sections 4 and 8 list them.
- **Because the owner's check comes at the end, the automated checks carry more weight.** Every cycle's Validation section follows a fixed, thorough list (section 7.1), and the owner's own questions run as scripted scenarios in every tool's cycle.
- **Milestone 2, player state** is outlined: package boundaries, data ownership and a provisional cycle list. It gets its own plan for review before its cycles start, because two inputs are still missing (section 9).
- The design is driven by one finding from the research: **Spansh accepts almost any request and silently ignores what it does not understand.** A wrong filter does not fail; it returns unfiltered results that look right. Section 5 shows where each such case is stopped.
- The owner does not read the code, so the rules in this plan are **checked by tests**, including the package boundaries themselves (section 3.3).

## 2. Decisions made by the owner (2026-12-04)

The record, with the owner's own words where they matter, is in `docs/decisions.md`, "Interview, round 4".

| # | Question | Decision |
|---|---|---|
| 1 | Is Spansh the only data source in milestone 1? | Yes. No Ardent or EDSM fallback yet. The search domain is written against an interface, so a second source can be added later without touching the tools. |
| 2 | Which tools? | Five: the four in the first draft plus a systems search (section 4). Names are provisional and are tuned after the owner's check. |
| 3 | Are search results cached? | No. Only lookups (system names, Spansh's own value lists) are cached, in memory, for the life of the process. Nothing is written to disk. |
| 4 | Does the server test Spansh at start-up? | No. It checks at first use: every search checks the values it sends against Spansh's own lists and checks the rows it gets back (section 5). |
| 5 | Do build cycles call the real Spansh? | Yes, in the cycles that add Spansh requests, at least 1 second apart. If Spansh is unreachable, the cycle stops; agents may not change code to make a live test pass. |
| 6 | How many runs? | One, with the owner's check at the end. In return, every cycle plan's Validation section and the tests must be very thorough (sections 7 and 7.1). |
| 7 | What does the User-Agent header say? | `elite-mcp/<version>` and nothing else. Revisit when the repo is public. |
| 8 | How is the server configured? | Command-line flags only. |
| 9 | When are the licence, install guide and `.mcpb` package done? | In an open-source milestone after milestone 2. The owner registers the plain `.exe` by hand until then. |
| 10 | Where do the owner's real questions come from? | Claude drafts about fifteen, three per tool, in `docs/acceptance-questions.md`; the owner corrects the list before the per-cycle plans are written. |

## 3. Architecture

### 3.1 The dependency rule

Three kinds of package, and dependencies point one way:

- **Edge packages** speak MCP. They know tool names, descriptions and the shapes the model sees. They know nothing about Spansh.
- **Domain packages** hold the project's own vocabulary and rules. They import no SDK, no HTTP and no adapter.
- **Adapter packages** speak to one outside system. They translate between that system's format and the domain's. They know nothing about MCP.

```
cmd/elite-mcp ──► app ──┬──► searchtools ──┬──► toolkit ──► go-sdk
                        │                  └──► search          (domain)
                        ├──► spansh ───────┬──► search
                        │                  └──► upstream ──► net/http
                        ├──► config
                        └──► buildinfo
```

`search` sits in the middle and imports none of the others. `searchtools` and `spansh` never import each other; only `app` knows both. The diagram shows the main lines; the table in `archtest` (section 3.3) is the complete rule.

### 3.2 Packages in milestone 1

| Package | Kind | Responsibility | Must not know about |
|---|---|---|---|
| `cmd/elite-mcp` | entry | `main` is a one-line call to a `run` function that takes the arguments and the three standard streams. `run` reads flags, asks `app` for a server, serves it on stdio and returns when stdin closes. No logic. | everything else |
| `internal/app` | wiring | The one place that builds every dependency and connects them. Returns a ready server. Also used by the end-to-end tests, so tests exercise the same wiring as the real program. Owns the server-level instructions text. | Spansh's format, tool internals |
| `internal/buildinfo` | data | Program name and version. | — |
| `internal/config` | data | Flag names, defaults and validation. Milestone 1 flags: `--spansh-url` (so tests can point the server at a local replay server), `--log-level`, `--version`. Produces a plain `Config` value that only `cmd` and `app` read. Other packages receive plain values, not `Config`. | — |
| `internal/toolkit` | edge | The rules every tool shares: building a tool's schema from its Go types plus the domain's lists and limits; the read-only annotation; a deadline for each call; turning a handler panic or any other failure of a tool call into an error result the model can read; a log line per call. | any domain, any adapter |
| `internal/searchtools` | edge | The five search tools: name, description, input and output shapes, the mapping to and from the domain, and the wording of errors the model sees. | Spansh, HTTP |
| `internal/search` | domain | What a search is: query and result types, vocabularies, limits and defaults, validation, name matching, the check that results satisfy the query, typed errors, and the interface a data source must implement. | MCP, HTTP, Spansh |
| `internal/spansh` | adapter | Everything about Spansh's format: URLs, field names, filter shapes, value strings, response types, and the mapping both ways. Implements the `search` source interface. Holds the in-memory lookup cache. | MCP |
| `internal/upstream` | adapter | A polite HTTP JSON caller: timeout, pacing, one retry, User-Agent header, response size cap, typed transport errors. Knows nothing about Spansh. | MCP, any domain |
| `internal/mcptest` | test | Connects a test client to the server, in-process or as a child process, on either protocol revision. Imported by test files only (section 7). | any domain, any adapter |
| `internal/scenarios` | test | The owner's questions as executable scenarios: the tool call for each and what must be true of any correct answer. Imported by test files only (section 7). | any adapter |
| `internal/spansh/spanshtest` | test | A local replay server that serves recorded Spansh responses and checks request bodies. Imported by test files only (section 7). | MCP |
| `internal/archtest` | test | Enforces the import rules of this table and the no-goroutine rule (section 3.3). | — |

Only `toolkit`, `searchtools`, `app` and `cmd` import the MCP SDK. Only `toolkit` imports the JSON-schema library the SDK uses.

**Why three sets of types (Spansh's, the domain's, the tool's).** They differ for real reasons. A Spansh station record is 50 to 190 KB and uses Spansh's names. The domain keeps only what a search needs, in our vocabulary. The tool output is what the model reads: trimmed further, units in field names, tuned by evaluation. Keeping them apart means a Spansh format change touches `spansh` only, and tuning a description touches `searchtools` only. Where two shapes turn out nearly identical, the small mapping function stays: the boundary matters more than the duplication.

**Why `upstream` is separate from `spansh`.** Timeouts, pacing and retries are tested with a fake clock and a local server and need no Spansh fixture. A second data source would reuse it unchanged.

### 3.3 The boundaries are tested

`internal/archtest` holds one table. For each package it lists the project packages it may import, the third-party modules it may import, and whether it may import `net/http`. Test files have their own, wider allowances, because the end-to-end tests legitimately import the replay helper and the SDK's client.

The test parses every Go file in the repo, so a build tag cannot hide an import. It fails on:

- any import the table does not allow;
- any package missing from the table;
- any `go` statement outside test files. Milestone 1 needs none, and the SDK's panic protection only covers the goroutine a tool call arrives on (section 6).

It is added in cycle 1. Once it exists, that table is the source of truth for the dependency rules, and `CLAUDE.md` points to it.

### 3.4 The source interface

`search` defines what it needs from a data source. Names are indicative; the cycle plans fix them.

```go
// Implemented by spansh. Defined in search, the package that uses it.
type Source interface {
    // FindSystems returns systems whose names match, best first.
    FindSystems(ctx context.Context, name string) ([]System, error)
    // Names returns every value the source accepts for an open vocabulary.
    Names(ctx context.Context, v OpenVocabulary) ([]string, error)
    Stations(ctx context.Context, q StationQuery) (StationPage, error)
    Bodies(ctx context.Context, q BodyQuery) (BodyPage, error)
    Systems(ctx context.Context, q SystemQuery) (SystemPage, error)
}
```

`search.Service` wraps a `Source` and a clock, and is what the tools call. It runs the same five steps for every search, so no tool can skip one and no adapter has to remember them (section 5.1). The clock is passed in so that tests can fix the time: freshness cut-offs are computed from it.

One `StationQuery` type serves three tools. A station search has optional parts (services, a commodity, ships, modules), and each tool fills in its own part. The three tools share one path through the domain and the adapter. Bodies and systems each have their own query type, because each is a different Spansh search with different filters.

## 4. The tools

| Tool (provisional name) | Example question | Backed by |
|---|---|---|
| `find_stations` | "Nearest raw material trader with a large pad?" "Guardian tech broker within 100 ly?" | Spansh stations search |
| `find_commodity_markets` | "Cheapest Tritium near here with at least 1,000 in stock?" "Best place to sell Gold?" | Spansh stations search |
| `find_ships_and_modules` | "Who sells an Anaconda?" "Nearest 5A frame shift drive?" | Spansh stations search |
| `find_bodies` | "Landable bodies with at least 1% Polonium?" "Bodies with 3 or more biological signals?" "Painite hotspots?" | Spansh bodies search |
| `find_systems` | "Systems nearby where a faction is in Boom?" "High-security Empire systems near here?" "Which nearby systems does this Power control?" | Spansh systems search |
| `find_stars` (cycle 8) | "Nearest neutron star that is a main star?" "White dwarfs within 100 ly?" "Main stars I can scoop fuel from?" | Spansh bodies search |
| `system_distance` (cycle 10) | "How far is Colonia from Sol, and how many jumps at 60 ly?" | Spansh system lookup |

The owner's full list of questions is in `docs/acceptance-questions.md`.

`system_distance` is not a search: it takes two system names and an optional jump range, and returns one answer with no rows and no paging. What follows is common to the six search tools:

- **Inputs:** `reference_system` (required in milestone 1), `max_distance_ly`, `limit` (default 10, small hard cap), `page`. Closed sets are schema enums. Open names (commodities, ships, modules, materials, Powers) are free text that the server matches for the model.
- **Outputs:** rows with names, `distance_ly` and how old the data is, plus `arrival_ls` for stations and bodies; `total`, `total_is_capped` (Spansh stops counting at 10,000) and `next_page`. Units are in the field names. Rows carry names, not ids. If an id is ever exposed it is a plain string field, because ids exceed what JavaScript clients hold exactly.
- **Hints travel inside the output.** A tool returns one typed value and lets the SDK produce both the structured result and its text copy. A hint such as "nothing found; try a wider radius" is a field of that value.
- **Landing pads:** the station tools offer "large pad only" and report each station's largest pad. Spansh has no reliable way to ask for "medium or larger" (`docs/research/verification/spansh-probes.md`, section 3).
- **Every tool is read-only** and says so in its annotations.
- **Zero results is a normal answer**, returned with a hint on how to widen the search. It is not an error.

**Schemas have one source.** Every enum list, limit and default that appears in a tool's schema is generated from `search`'s constants by `toolkit`. None is typed into `searchtools`. The SDK checks a call's arguments against the schema before any project code runs, so a wrong enum value, an unknown field or a number out of range reaches the model as an error result in the SDK's wording. `search` still validates in step 1, because tests and later callers reach it directly. The two cannot disagree, because they read the same constants.

One known limit of the systems search, from the research: Spansh's faction-state filter matches a faction's main state only, not its other active states. The tool's description says so.

Not in milestone 1: route and trade planners, and any second data source.

## 5. How a search runs, and where each silent failure is stopped

### 5.1 The five steps

`search.Service` runs these for every search:

1. **Normalise the query.** Apply defaults and reject invalid input. Defaults live here and nowhere else: the result limit, the freshness window, and the station classes left out unless asked for (fleet carriers and on-foot settlements).
2. **Resolve the reference system.** Look the name up through the source. An exact match, ignoring case, continues. Anything else is an error that lists the names the lookup returned.
3. **Resolve open names.** For each commodity, ship, module, material or Power in the query, fetch the list the source accepts (cached) and match against it. An unknown name is an error with suggestions.
4. **Run the search** through the source. The adapter refuses to send any value Spansh's own list does not contain (section 5.3).
5. **Verify the results.** Check every returned row against the normalised query, and check the order against the requested sort. A row that does not satisfy the query proves the source ignored a filter. The call then fails with a clear error and returns no rows, because unfiltered results that look right are worse than no results.

Step 5 catches a filter that was ignored. It cannot catch a value Spansh no longer knows, because that returns no rows at all; the rule in step 4 catches that. Together they cover both directions.

Step 5 is a pure function in `search`, written once in domain terms, so it applies to any source. A verification rule is added only together with a recorded real response that it passes, so that a rule cannot reject correct data.

### 5.2 Failure by failure

Each behaviour below was demonstrated with a live call in the spot-check (`docs/research/verification/data-apis.md`), except the missing `results` key, which the reference project reported; its fixture is written by hand.

| Spansh behaviour | Defence | Owner | Proved by |
|---|---|---|---|
| A filter with the wrong shape, or an unknown field, is ignored | Filters can only be built by typed builder functions, from one table of fields and their kinds. Step 5 at run time. | `spansh`, `search` | Request bodies compared with the verified working examples. A recorded unfiltered response, fed through the real decoder and `search.Service`, must produce the "source ignored a filter" error. Live contract tests. |
| An unknown value returns zero results, not an error | No value is written into a request unless Spansh's own list for that field contains it | `spansh`, `search` | Fixture test with a list that lacks a mapped value; mapping-is-complete test; live contract test |
| A number range without `"comparison":"<=>"` becomes an exact match | One range builder, which always writes it. There is no other way to build a range | `spansh` | Unit test; golden request bodies |
| An unknown sort field is ignored and results come back unordered | Sort keys are a domain enum with one mapping table; step 5 checks the order | `search`, `spansh` | Unit tests; a recorded unordered response must produce an error |
| An unknown reference system is the one thing rejected (HTTP 400) | Step 2 resolves the name first; a 400 that still arrives is reported as a source error, not a crash | `search`, `spansh` | Fixture test |
| An empty result is sometimes `"results":[]` and sometimes no `results` key | The decoder treats both as empty | `spansh` | Fixture test for each |
| `count` stops at 10,000 | `total_is_capped` in the result | `spansh` | Fixture test |
| Ids exceed 2^53 | Decoded into typed `uint64` fields; never passed through a float or an untyped value; not shown to the model as numbers | `spansh`, `searchtools` | Fixture with a real large id |
| Old data outnumbers fresh data | Market, shipyard and outfitting searches always carry an "updated since" filter (step 1); every row shows its age | `search` | Unit test that the filter cannot be omitted; step 5 checks each row's age |
| Fleet carriers crowd out stations (about two thirds of the stations near Sol) | Station classes are a domain enum; carriers and settlements are left out by default. Spansh has no "not" filter, so the adapter sends an allow-list | `search`, `spansh` | Fixture test; step 5 checks each row's class |
| Records are huge | Small pages, response types that declare only the fields we use, a response size cap that fails clearly, trimmed tool output | `spansh`, `upstream`, `searchtools` | Test that each tool's largest possible answer stays under the size budget |

### 5.3 Vocabularies

One rule covers every value: **`spansh` writes no value into a request unless Spansh's own list for that field contains it.** The lists are fetched on first use and cached in memory, so nothing is fetched at start-up.

A value the model can choose from belongs to one of two kinds, and each field is assigned to one in its cycle plan.

- **Closed sets** are small: station services, material trader kinds, technology broker kinds, station classes, signal kinds, ring types, allegiances, security levels, Powerplay states, sort keys. `search` owns the list, `toolkit` builds the schema enums from it, and `spansh` owns the mapping to Spansh's strings. Nothing is typed twice. If Spansh's list no longer contains a mapped string, our mapping is out of date: the call fails with a clear error instead of answering "none found".
- **Open names** are long or change with game updates: commodities, ships, modules, raw materials, ring hotspot minerals, Powers, faction states. Nothing is compiled in. Spansh's list is the source of truth, and step 3 matches the model's text against it.

**Station types are an allow-list built from Spansh's current list, minus the excluded types.** A station type added by a game update is therefore included, not silently dropped.

Every value list milestone 1 uses was fetched and checked on 2026-12-04 (`docs/research/verification/spansh-probes.md`). Each cycle still proves the lists it needs with a live test, so a later change is noticed.

### 5.4 Errors

Domain packages return typed errors that carry data (the name given, the suggestions, which source failed), not prose. `searchtools` turns each into the text the model sees: what was wrong, the value that caused it, and what to try. An unexpected error becomes a short generic message, and the full detail goes to the log.

**A failed tool call is always an error result the model can read. It is never a protocol error and never ends the process.** The SDK does this for an ordinary error a handler returns, but not for three other cases: a handler that returns the SDK's own protocol-error type, an output that cannot be encoded, and an output that fails the tool's own schema. So:

- `toolkit` wraps every tool call and turns any of those into an error result.
- Handlers never return the protocol-error type.
- Output types use plain fields with no custom JSON encoding. The SDK checks the encoded output against a schema inferred from the Go type, so a custom encoding would fail every call.

## 6. Runtime rules

| Rule | Reason | Where |
|---|---|---|
| Nothing but MCP messages on stdout; logs go to stderr | stdio transport; Claude Desktop captures stderr into its own log file | `cmd`, `app` |
| No network call and no file scan before the first tool call | Start fast, or Claude Code falls back to the old protocol for 7 days | `app` |
| An unknown method gets an error reply; the process carries on | Same reason | SDK, checked by test |
| Every handler panic becomes an error result | The SDK does not recover panics, and Claude Desktop may not restart a dead server | `toolkit` |
| Project code starts no goroutines | A panic on any other goroutine would end the process. The per-call deadline is a context deadline, not a second goroutine. | all, enforced by `archtest` |
| Every wait honours the call's context | The process can only exit at stdin close once running calls return | `upstream`, `spansh` |
| The process ends when stdin closes and keeps no state that needs a clean shutdown | Clients may kill the process without warning; a lingering `.exe` blocks the next build on Windows | `cmd` |
| A whole tool call has a 45 second deadline. Each upstream attempt gets 15 seconds or the time left, whichever is smaller. | Claude Desktop allows 3 minutes, but older builds allowed 60 seconds | `toolkit`, `upstream` |
| At most one request per second to Spansh. One retry after a network error or a 5xx, and only if time allows. A 429 is not retried; the model is told to try again later. | No usage policy is published; this matches what the reference project does | `upstream` |
| Flags that name a file or folder must be absolute paths | Claude Desktop starts servers in `C:\Windows\System32` | `config` |
| The tool list never changes while the server runs, and is advertised as static from cycle 1 | The SDK returns tools sorted by name; a fixed list helps prompt caching | `app` |

Tool calls can arrive at the same time, because the SDK serves them concurrently. The two pieces of shared state, the lookup cache and the pacing gate, are each safe for that by design. The pacing gate reserves its slot and then waits outside its lock, so a waiting call can still be cancelled.

A first search makes several requests one second apart (the system lookup, the value lists it needs, then the search), so it takes several seconds. Later searches reuse the cached lists.

Confirmed in the SDK's v1.9.0 source on 2026-12-04, because the research did not name them: `mcp.NewServer`, the generic `mcp.AddTool[In, Out]`, `(*Server).AddReceivingMiddleware`, `mcp.NewInMemoryTransports`, `mcp.CommandTransport`, `ServerOptions.Instructions` and `ClientSessionOptions.ProtocolVersion`. The second review traced two behaviours this plan relies on: a middleware runs on the same goroutine as the tool handler, and `Run` returns when stdin reaches end of file.

## 7. Test strategy

The owner's check comes only after the whole run, and there is no screen to judge, so the tests and each cycle's Validation section are the gate. Seven levels; each proves something the level below cannot.

| Level | What runs | What it proves | Runs in |
|---|---|---|---|
| 1. Unit | Pure functions and small types: normalisation, validation, name matching, result verification, filter builders, mappings, flag parsing; the lookup cache and the pacing gate with a fake clock, also called from many goroutines at once. Decoders and name matching are also fuzzed. | Each rule in isolation, including every row of the table in section 5.2. Malformed input produces an error, never a panic. | `go test ./...`; fuzzing for a fixed short time in Validation |
| 2. Adapter with recorded fixtures | `spansh` and `search.Service`, with a fixed clock, against a local replay server that serves recorded Spansh responses and compares each request body with a golden file. Includes one recorded "filter ignored" response per negative case. | Our requests have exactly the shape that worked against the real service; our decoding handles real responses; the run-time defences fire on real data | `go test ./...` |
| 3. In-process end to end | The real server from `app`, a real MCP client, joined by the SDK's in-memory transport, with the replay server behind it. Run twice: once on the newest protocol revision and once on an older one. **Each of the owner's questions for the tool is a named scenario here.** | The wiring; each tool's schema (compared with a golden file, so a contract change is always deliberate); success and error results, each tool also with its largest fixture; that a panicking handler yields an error result and the server keeps serving | `go test ./...` |
| 4. Process smoke | The `run` function in a child process, driven over real stdio, with the replay server behind it. The test re-runs its own test binary as the server, as the SDK's own tests do; a test flag points the same suite at a built `.exe` instead. Run on both protocol revisions. | Only MCP on stdout; no request reaches the replay server before the first tool call; an unknown method gets an error reply and the server carries on; a tool call works; the process exits when stdin closes | `go test ./...`; against the built `.exe` in Validation |
| 5. Live contract | The verified queries and the negative cases from the spot-check, against the real Spansh, at least 1 second apart; plus each value list the cycle relies on | The request format still works today | Opt-in by a test flag; in the Validation steps of cycles 2 and 4 to 7 |
| 6. Live end to end | The built `.exe` against the real Spansh, driven over stdio, running the owner's questions for the tool as scripted tool calls. Assertions are on what must be true of any correct answer (every row satisfies the question; a known-answer query is not empty), never on exact counts. | The whole product works today, apart from the model's own choices | Opt-in by a test flag; in the Validation steps of cycles 3 to 7 |
| 7. Acceptance | A blind test of the tool descriptions by Claude, then the owner's real questions in Claude Desktop (section 8) | The model picks the right tool and fills it in correctly; the answers are what the owner wants; the real start-up time on this PC | After the run |

Why two protocol revisions: the SDK's client defaults to the newest revision, which takes a different path through the server from the older one. Which one Claude Desktop uses is not verified, so both are tested.

Rules that apply throughout:

- **The default test run never touches the network.** Levels 5 and 6 are behind a flag.
- **A live test that fails because Spansh is unreachable stops the cycle.** It is an environment failure. Agents may not change a mapping, a verification rule or a golden file to make a live test pass. A real change in Spansh's format is reported to the owner, because it means the research is out of date.
- **Fixtures are recorded once from the real API, then trimmed by hand** to a few records each. They contain public game data only. A fleet carrier's name is chosen by a player, so any carrier record in a fixture gets a made-up name and callsign.
- **Every filter field a tool exposes has at least one golden request body and one recorded response,** and every value of every closed set is covered by a mapping test.
- **The replay server is one shared test helper** (`internal/spansh/spanshtest`), used by levels 2, 3 and 4, so the three levels cannot disagree about what Spansh returns. Levels 2 and 3 run on a fixed clock set to the time their fixtures were recorded. Level 4 cannot be given a clock, so it runs on the real one, and the helper does two things for it: it ignores the values of timestamps when it compares a request with its golden file, and it moves the timestamps in recorded responses forward by the time passed since the recording. Without the second, a level 4 test of a search with a freshness limit would pass on the day of recording and fail a few days later. The cut-off arithmetic itself is tested at levels 1 and 2 with a fixed clock.
- **In-process tests do not wait on pacing.** A test hands the HTTP caller a clock that does not wait. This is a value passed in Go code, never a flag or an environment variable: the program itself always runs at the real pace, and level 4 shows that.
- **Start-up time is measured and reported, not asserted.** A freshly built `.exe` can be held up by antivirus scanning, and a flaky gate invites bad fixes. Level 4 asserts the cause directly (no work before the first request) and fails only on a hang.
- **A level 4 or level 6 test always ends its child process,** including when the test fails.

### 7.1 What every cycle's Validation section contains

Every cycle plan's `## Validation` is a numbered list, with nothing before it and nothing after it, in which each step is a command and the outcome to observe. The workflow copies everything in that section as steps, so notes for whoever runs them sit in a section of their own, just above. Every acceptance criterion in the plan maps to one of these steps or to a test named in one. The list, in order:

1. **The four gate commands:** `go build ./...`, `go vet ./...`, `go test ./...`, and `gofmt -l .` printing nothing.
2. **The cycle's tests, by name.** Each acceptance criterion's test is run by name in verbose mode, and the step passes only when that test's own `PASS` line appears. A name that matches no test also exits successfully, so a bare "ok" proves nothing.
3. **Coverage.** Statement coverage of each package the cycle touches, with a floor of 85% for `search`, `spansh`, `upstream`, `toolkit` and `searchtools`. The floor catches untested code; it is not the measure of quality, which is the named tests.
4. **The owner's questions** for the cycle's tool, each as a named scenario at level 3.
5. **Every negative case** in section 5.2 that applies to the cycle, each by name.
6. **Fuzzing**, for a fixed short time, of each decoder and matcher the cycle adds.
7. **The real `.exe`:** built into a scratch folder, run with `--version`, then driven by the level 4 suite.
8. **Live checks** (cycles that add Spansh requests): the level 5 contract tests, then the level 6 scenarios through the built `.exe`.
9. **Clean-up:** no server process is left running, shown by `tasklist`. Deleting the `.exe` does not show it: on this PC a running program can be deleted.
10. **The dependency pin:** `go list -m` shows the SDK at v1.9.0.

A step must not be able to pass without doing its work. Three ways that was possible were found in review and closed: a fuzz step whose target does not exist still ends with `PASS`; `git diff` on a path that does not exist reports no difference; and a test name that already existed before the cycle says nothing about what the cycle added. So a fuzz step also requires the `fuzz: elapsed:` lines, a golden-file comparison first checks that the file exists on the base branch, and tests with one case per tool have one named subtest per tool.

Each step says whether it uses the network. No step changes any shared state: every Spansh call is a read.

Not covered, stated plainly:

- **The model's own choices** (which tool it picks, how it fills it in) are not tested inside the run. The blind test and the owner's check after the run cover them.
- **Data races.** The race detector needs cgo, which this PC does not have. Project code starts no goroutines, and the two pieces of shared state each sit behind one lock, but nothing proves the absence of a race.
- **Spansh under load or returning 429.** Never observed; those paths are tested against the replay server only.
- **Claude Desktop's own behaviour** (protocol revision, restart after a crash, how many processes it starts). First exercised in the owner's check.

## 8. Milestone 1 cycles

One cycle is one plan file and one pull request into the feature branch `feat/searches`. The standing pull request from `feat/searches-main` to `main` is merged by the owner with a merge commit. Plan files live in the git-ignored `plans/` folder, and the as-built plans are copied to `docs/plans/` after the run.

| # | Cycle | Adds | Done when | Promote |
|---|---|---|---|---|
| 1 | Server skeleton | `buildinfo`, `config`, `toolkit`, `app`, `cmd/elite-mcp`, `archtest`; the SDK dependency; the package layout in `CLAUDE.md` | The server lists zero tools over real stdio, advertises a static tool list, and exits when stdin closes (level 4). A test-only panicking tool yields an error result (level 3). Schema building with enums from a list is proven. The import rules pass. | Yes: the repo builds and all gate commands pass for the first time |
| 2 | Search domain and Spansh adapter, for station services | `search` (station queries for services, vocabularies, limits, defaults, verification, errors, the source interface, name matching), `upstream`, `spansh` (system lookup, value lists, station search, mappings, lookup cache), the replay helper and first fixtures, the live contract tests | Levels 1, 2 and 5 pass for station-service searches, including every negative case in section 5.2 that applies | No: nothing is reachable from a client yet; cycle 3 carries it |
| 3 | First tool: `find_stations` | `searchtools`, its wiring in `app`, the server instructions, the live end-to-end harness | Levels 3, 4 and 6 pass for the tool, with the owner's three questions as scenarios | Yes: first usable search |
| 4 | Commodity markets | The market part of `StationQuery`, freshness defaults, price sorts, commodity name resolution, `find_commodity_markets` | Levels 1 to 6 pass for buying and selling searches | Yes |
| 5 | Ships and modules | The shipyard and outfitting parts of `StationQuery`, ship and module name resolution, class and rating, `find_ships_and_modules` | Levels 1 to 6 pass | Yes |
| 6 | Bodies | `BodyQuery`, the Spansh bodies search (materials, signals, ring hotspots, ring types, physical filters), `find_bodies` | Levels 1 to 6 pass | Yes |
| 7 | Systems | `SystemQuery`, the Spansh systems search (faction state, allegiance, security, Powerplay), `find_systems` | Levels 1 to 6 pass | Yes |
| 8 | Stars (added 2026-12-05, merged) | `StarQuery`, star kinds as a closed set, the main-star filter, `find_stars` | Levels 1 to 6 pass | Yes |
| 9 | New filters (added 2026-12-05, merged) | Volcanism and atmosphere on `find_bodies`; a station name on `find_stations`, resolved through Spansh's name lookup; `reference_system_only` on every search tool; the answer budget raised to 45,000 characters | Levels 1 to 6 pass for each addition | Yes |
| 10 | Distance (added 2026-12-05, merged) | `Service.Distance`, `MinJumps`, `system_distance` | Levels 1 to 6 pass | Yes |

### After the run

1. **Blind test, by Claude.** A fresh agent is given only the server's tool list (names, descriptions, schemas) and the owner's questions, and writes the tool call it would make for each. Those calls are run against the built server and checked with the same assertions as the scenarios. A question that leads to the wrong tool or a wrong argument is a finding about a description, found before the owner spends time.
2. **The owner's check.** The owner merges the standing pull request, builds the `.exe` from `main` into a folder outside the repo and every worktree, registers it in Claude Desktop, and asks the real questions. Claude Desktop keeps the `.exe` open while it runs, so the registered copy must never be one inside a worktree.
3. **Tuning.** Whatever the two checks find (descriptions, defaults, output shapes) becomes a further cycle, planned afterwards. (It was to be cycle 8; cycles 8 to 10 were taken by the additions of 2026-12-05.)

Notes on the order:

- **Cycle 2 is the largest.** It can be cut in two (the domain and `upstream`, then the adapter). I recommend one cycle, because the domain's shapes are only proven right when the adapter maps real Spansh records into them.
- **The three station tools come before bodies and systems** because they share one Spansh endpoint and one query type; bodies and systems are each a further endpoint.

## 9. Milestone 2 outline: player state

**Replaced on 2026-12-05 by `docs/plan-milestone-2.md`,** the plan for milestone 2, which is a draft until the owner approves it. This section is kept as the outline that plan was written from; where the two differ, the new plan holds.

This section fixes boundaries and ownership so that milestone 1 does not block milestone 2. It is not yet cut into cycles. Its two inputs are both in, as of 2026-12-05: how the reference project handles the journal (`docs/research/ed-mcp-journal-handling.md`), and a test with the game running (`docs/research/live-game-test.md`), which observed how the game writes its files while it is open. The per-cycle plans are written from this section and those two reports.

### 9.1 Packages

The layout mirrors the search side: a domain package that defines what it needs, and an adapter that supplies it.

| Package | Kind | Responsibility and what it owns |
|---|---|---|
| `internal/commander` | domain | The player's current state and every rule for building it. Owns: the event types it consumes, in our vocabulary; the interface an event source must implement; the rules (which values a login resets and which carry forward, clamping materials to their caps, treating a login block as incomplete until it has all arrived, keeping the Legacy galaxy and other commanders out); and a `Tracker` that holds the live state, asks the source for what is new when a tool is called, applies it and hands out snapshots. Imports `gamedata` for the caps. |
| `internal/journal` | adapter | The game's files. Finding the journal folder, ordering files (two name formats), reading new bytes from its own saved position up to the last complete line, decoding raw lines into `commander`'s event types, and reading the companion files (`Status.json`, `Cargo.json`, `ShipLocker.json`, `Backpack.json` and the rest) with a retry on a half-written file. Owns the file rules and the raw line shapes. Holds a read position but no player state. Implements `commander`'s source interface. |
| `internal/gamedata` | data | Reference tables compiled into the binary: materials (symbol, category, grade, cap, display name) and engineering blueprints. Owns every game fact the journal does not contain. |
| `internal/statetools` | edge | The player-state tools, built on `toolkit` like the search tools. Owns their names, shapes and wording. Calls the `Tracker`. |

The same dependency rule holds: `statetools` knows `commander` and `gamedata` but not `journal`; `journal` knows `commander` but not MCP; `app` connects them.

### 9.2 Design points already fixed by the research

- **No background watcher.** State is brought up to date when a tool is called, by reading the bytes added since the last call. The `Tracker` owns that refresh.
- **No raw journal line ever reaches the model.** Tools return fields from an explicit list. Chat, friends and wing events are dropped at decoding.
- **The login block is not a full reset.** Ship loadout and cargo carry forward, possibly from an older file. The block takes up to about a minute to arrive, and the previous values are served meanwhile.
- **"What am I missing for this blueprint?"** is a pure comparison of a `gamedata` recipe with the `commander` material counts.
- **Search tools gain a default.** In milestone 2 `searchtools` is given an optional "current system" provider, wired by `app` to the `Tracker`, so `reference_system` can be left out. `search` and `commander` still do not know each other.

### 9.3 Test approach

- **Fixtures are written by hand.** No real journal line enters the repo.
- **The state rules are tested by replay:** applying the changes between two material snapshots must reproduce the second snapshot. The spot-check already did this by hand against real data.
- **File reading is tested against temporary folders** that the test writes to while the reader is running: a half-written last line, a new file appearing, a companion file caught empty.

### 9.4 Provisional cycles

1. Journal reading.
2. Commander core, with a location-and-ship tool.
3. Materials and cargo, with the materials table.
4. Engineering progress and the blueprint gap, with the blueprint table.
5. Missions and ranks.
6. Fleet: stored ships, stored modules and the carrier. This needs a scan of older journals and is the hardest part.
7. Search tools default to the current system.

### 9.5 Open questions for the milestone 2 plan

- ~~**Where the reference tables come from, and under what terms.**~~ **Decided on 2026-12-05:** the project's own tables, compiled in, seeded only from Apache-2.0 and MIT sources, with the gaps written by hand from facts independent sources agree on; the project takes Apache-2.0 and a NOTICE file. `docs/decisions.md`, "The reference tables: seven decisions".
- ~~**Material caps for grades 1 to 4** are community figures; only grade 5 was confirmed from real data.~~ **Settled on 2026-12-05:** the game's inventory screen shows 300, 250, 200, 150 and 100 for grades 1 to 5 (`docs/research/live-game-test.md`, section 4).
- ~~**The least path of an engineering plan.**~~ **Decided on 2026-12-05:** one roll does not unlock the next grade, and the unlock mark is known only as a range (same report). So an answer shows one total, the full path, with a note that the game may allow moving up one roll early. `docs/decisions.md`, "The test with the game running".
- **State not written at login** (stored ships, stored modules, mission details) needs an index over older journals. Whether that index is built in the background and kept on disk decides two things: whether several server processes must share a cache, and whether the no-goroutine rule gets its first exception.
- **Fleet carrier and Powerplay events** have never been observed on this account.

## 10. Risks

| Risk | What limits it |
|---|---|
| Spansh's search format is undocumented and can change without notice | A change touches `spansh` only. The checks in steps 4 and 5 turn a silent change into a visible error. The live contract tests show what changed. |
| A tool's shape or wording is wrong and is only found after all five are built (one run, check at the end) | The owner's questions run as scenarios in every tool's cycle, also against the real Spansh. The blind test runs before the owner's check. Tool shapes live in one package, so a tuning cycle touches `searchtools` only. |
| Spansh publishes no usage policy | One request per second, small pages, an honest User-Agent. Ask on the EDCD Discord before the project is made public. |
| A few points of Spansh's format are still unverified after the probes of 2026-12-04: the largest page size, whether an exact name is always among the ten results of the system lookup, whether the faction-state filter also matches active states, sorts on list fields, and whether a price range inside a market filter works | The plans avoid relying on them: pages stay at 25 or fewer, verification accepts either reading of the faction-state filter, no tool sorts on a list field, and no tool filters on a price. A lookup that misses an exact name shows up as "unknown system", which the live scenarios would catch for the systems they use. |
| A live service is part of the build gate | A network failure stops the cycle; it never licenses a code change (section 7). |
| Results can shift between pages | Pages are small and each call is independent; the tool output says so where it matters. |
| Claude Desktop's behaviour is partly unverified | No start-up work, no state, panics recovered, both protocol revisions tested. Checked hands-on after the run. |
| No race detector on this PC | No goroutines in project code; two small pieces of shared state, each behind one lock. |
| The SDK's JSON-schema library was not on this PC when the plan was reviewed | Cycle 1 pulls it in and proves schema building with enums from a list before any tool depends on it. |

## 11. After approval

1. Done: the owner approved the question list in `docs/acceptance-questions.md` as drafted.
2. Done: milestone 1 is cut into seven plan files in `plans/`, each with the Validation list of section 7.1. Fable review agents check the set before the run.
3. The owner launches `/run-pr-cycles` with `copilot: false` and `skipCi: true`.
4. After the run: the as-built plans are copied to `docs/plans/`, `docs/status.md` is updated, I run the blind test, and the owner does the hands-on check (section 8).

## 12. What the reviews changed

Two reviewers read the first draft independently. The findings that changed the design:

| Finding | Change |
|---|---|
| The owner's check after cycle 3 cannot happen inside an unattended run | The owner chose one run with the check at the end; the automated checks were strengthened to stand in for a mid-run check (sections 7, 7.1 and 8) |
| After release, a station type or service renamed by a game update would return "none found" with nothing to detect it | Every value is checked against Spansh's own list at first use; the station-type allow-list is built from Spansh's current list (section 5.3) |
| The main run-time defence was only tested on hand-made rows | A recorded unfiltered response per negative case, run through the real decoder (section 7, level 2) |
| Some tool failures would still reach the client as protocol errors | `toolkit` converts them; output types use plain fields (section 5.4) |
| The SDK validates arguments before project code runs | Schema limits and enums are generated from the domain's constants (section 4) |
| The tests would only exercise the newest protocol path | Levels 3 and 4 run on two protocol revisions (section 7) |
| A panic on a second goroutine would end the process | No goroutines in project code, enforced by test (sections 3.3 and 6) |
| The worst-case call could exceed 60 seconds | A 45 second call deadline, with attempts and the retry fitted inside it (section 6) |
| Requests that carry today's date cannot match a recorded request | A clock passed into `search.Service`; the replay helper ignores timestamp values at level 4 (sections 3.4 and 7) |
| A flaky live service in the only gate could push agents into bad fixes | A network failure stops the cycle (section 7) |
| In the milestone 2 outline, a domain package depended on an adapter, and nothing owned the refresh | `commander` defines its events and its source interface, and owns the `Tracker` (section 9.1) |

### The review of the seven cycle plans (2026-12-04)

Two more reviewers read the finished plan set: one for whether the plans fit together and match this document, one for whether every step can be run as written on this PC. The findings that changed the plans:

| Finding | Change |
|---|---|
| The child-process tests of the market and outfitting tools run on the real clock against recorded data. They would pass on the day of recording and fail a few days later, when the recorded rows fall outside the freshness limit | The replay helper moves recorded dates forward to today for real-clock tests. Those tests serve their data as if it were a year old, so a missing re-base fails on the first run (section 7) |
| For bodies and systems, result verification compared the domain's values with Spansh's spellings, which would have forced a second copy of the mapping | A result row holds the domain's values wherever a query can filter on a closed set. The adapter translates when it decodes, as it already did for stations |
| The `location` choice of the station tools had no home in `search`, against the rule that every schema value comes from there | It is a closed set in `search` |
| Several protected markers sat on sentences that also named a function or a field, so a harmless rename in an early cycle could have stopped the run | Each marker now sits on a sentence that states only the decision |
| "At least one ship or one module" was given to a query type that `find_stations` also uses, where an empty list is valid | The tool that needs the rule checks it |
| In-process tests would have waited on the one-request-per-second pacing, several seconds per tool call | A test hands the HTTP caller a clock that does not wait. The program itself has no such setting (section 7) |
| The longest live steps outrun the Bash tool's default time limit, and a command moved to the background never reports back to a workflow agent | Long commands run in the foreground with a 10-minute limit: said in `CLAUDE.md`, in every plan, and in the run's test notes |
| Deleting the built `.exe` was meant to prove that no server was left running. On this PC a running program can be deleted | `tasklist` proves it |
| Four kinds of step could pass without doing their work: a fuzz step with no fuzz target, a golden-file comparison on a missing file, a re-used test name, and a dependency pin that `go mod tidy` can silently drop | Each now has a check that fails when the work is missing (section 7.1) |
| The unknown-method test could not be written with the planned test helper, and could pass on a different error | The helper also gives a raw connection, and the test asserts the "method not found" code after the handshake |
| The plans assumed a nil list fails the output schema. At this SDK version a list may also be `null`, so it passes | The tools' own tests assert an empty list in the result text |
| Later plans named tests and files of earlier plans as planned, not as built | Removed, or replaced by a subtest the cycle itself adds |

Six points the first review called unverified were settled by 25 more live calls (`docs/research/verification/spansh-probes.md`, section 10). Four assumptions held: two ships in one search mean both; the outfitting date filter works; a ring hotspot count must be met by one ring; and every question that expects rows has rows today. Two led to changes: Odyssey settlements have markets, so the commodity tool gets the same switch for them as the station tool; and one live test now measures from Achenar, where its answer is known to exist.
