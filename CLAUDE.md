# elite-mcp

A local MCP server (stdio) that lets Claude answer Elite Dangerous questions: filtered searches through public community APIs, and player state read from the local journal files. Written in Go on the official `github.com/modelcontextprotocol/go-sdk`. It is developed and run on Windows 11.

## Read first

- `docs/status.md`: current state and the ordered next steps.
- `docs/decisions.md`: what the owner has decided. Do not reopen these.
- `docs/research/`: research reports. `docs/research/verification/` holds the spot-check of each one. Read these before researching anything again.

## Commands

Run from the root of the checkout or worktree you are working in.

```sh
go build ./...
go vet ./...
go test ./...
gofmt -l .        # must print nothing
```

All four must pass before work is called done. Do not use `go test -race`: it needs cgo and a C compiler, which this PC does not have.

The live tests call the real Spansh API, read-only, and are skipped without their flag:

```sh
go test ./internal/spansh -run '^TestLive' -v -args -live
go build -o bin/elite-mcp.exe ./cmd/elite-mcp
go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe
```

The journal checks read the real journal folder of this PC, read-only, and are skipped without their flag. They print counts, ids, durations and the names of checks and fields only; a symbol check may also print a game code its table lacks. The first reads the whole folder, asks the `Tracker`, checks the vessel and place rules against it, and checks that every module, power plant and star class seen is in its table; the second is the loadout replay, which checks every loadout the game wrote against the one the server held; the third is the privacy guard; the fourth asks the state tools of the built program, started with its default settings:

```sh
go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols)$' -v -args -journal
go test ./internal/livecheck -run '^TestReplayLoadout$' -v -args -journal
go test ./internal/livecheck -run '^TestGuard$' -v -args -journal
go build -o bin/elite-mcp.exe ./cmd/elite-mcp
go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe
```

The cross-check fetches the public sources the tables of `gamedata` are checked against (FDevIDs, coriolis-data, EDSY), read-only, into memory, and is skipped without its flag. It writes nothing into the repository, and fails on any difference the manifest does not list:

```sh
go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network
```

A `guard:` line with `hits` above 0 stops the work for the owner. Do not edit, delete or rewrite anything to clear it.

## Package layout

- `cmd/elite-mcp`: the program. `main` calls `run`, which reads flags, asks `app` for a server and serves it on stdio.
- `internal/app`: builds the server and wires every dependency into it.
- `internal/buildinfo`: the program name and version.
- `internal/config`: command-line flags, their defaults and validation.
- `internal/toolkit`: the rules every tool shares: schema, annotations, call deadline, panic and error handling, the per-call log line, and `Count`, by which a handler adds named counts, numbers only, to its own call's log line.
- `internal/search`: the search domain: query and result types, the distance between two systems, closed vocabularies, every limit and default, validation, the check that results satisfy the query, typed errors, and the `Source` interface a data source implements. Matches names through `match`. Imports no HTTP, no MCP and no adapter.
- `internal/match`: the name matcher: finds a typed name in a list, ignoring case, spaces and punctuation, and suggests the closest names, at most `MaxSuggestions`, when none matches. Imports nothing of the project.
- `internal/statetools`: the player-state tools, the edge between `commander` and the model: `commander_status`, `ship_loadout` and `plotted_route`. Each tool asks a `Tracker` interface (which `*commander.Tracker` satisfies) for a view and turns it into what the model reads. Owns, in one place, the envelope every state answer carries (`as_of`, `age_seconds`, `game_state`, `login_in_progress`, `not_known`, `warnings`, `data_source`), the words of each warning kind, one text for each journal folder problem, which names `--journal-dir` and never the path, and the text for a call out of time. Only fields of a tool's output type reach the model: no raw line, no account id, no folder path. Adds the call's read counts to its log line through `toolkit.Count`. Holds the one helper that finds the fitted modules a typed word means: the slot of that name, else the modules of that name in the module table, else the modules of that kind. Sums nothing: every figure is `commander`'s. Imports `commander`, `gamedata` and `toolkit`; never `journal` or `searchtools`.
- `internal/searchtools`: the search tools and the tool for the distance between two systems, the edge between the search domain and the model. Each tool turns its arguments into a domain query, runs it through a `Searcher` (which `*search.Service` satisfies), and turns the page or the domain error into what the model reads. Every enum list, limit and default in a tool's schema comes from `search`. Reaches data only through `search`, never an adapter.
- `internal/commander`: the player's state domain. Its contract: the events for sessions, location, the ship's identity, the ship's loadout with its modules and their engineering, and the module lines (an engineering roll, a purchase, sale, swap, store, mass store or retrieval) in the project's own vocabulary (a field the game may leave out is an `Opt`, and ids are typed 64-bit integers), the `Source` interface the journal reader implements, with one method for each side file (`Status` for `Status.json`, `ModulePower` for `ModulesInfo.json`, `Route` for `NavRoute.json`), the `Batch`, `FileRef`, `Header`, `SideFile`, `Status`, `ModulePower` and `Route` types that cross it, and the typed `FolderError`, whose text names the problem and never the path. A `Batch` never holds a raw journal line. `State` is the one implementation of the rules that build the player's state from events (sessions and commanders, place, the ship's identity, credits and legal state, and a loadout kept for each ship), which a replay can drive one event at a time. The loadout is the game's last `Loadout` line for the ship, patched by every module line since until the next one replaces it; what a module line does not say (the engineering of a module bought, the effect and modified values of one retrieved, whether a module that entered a slot is on) is held as not known, never guessed. From the loadout and the side files it works out the ship's power (the capacity, from the plant's engineering or the stock table; the draw from `ModulesInfo.json`, stale when a module or the ship changed after the file; when the file is older than the first ship the journals held show, stale when it lists a module the loadout held does not hold in that slot, or no loadout is held to compare, a comparison that sees neither engineering nor a module in a slot the file does not list) and the plotted route from `NavRoute.json`. The `Tracker` runs every question through the same five steps under one lock a waiting call can leave: reads what is new, walks back into older files while a need of the question is unmet (at most `LookBack`, 180 days), applies the events through `State`, judges the side files, and hands out a copy as a view. Every view carries `Meta`: the time of the newest line read, the game's state, warnings as data, and what the call read. A part not found says why, never empty. The account id never leaves the package. Is given the time as a function. Imports `gamedata`, and no file access, no MCP and no adapter.
- `internal/gamedata`: the game facts the journal does not state outright: the normal form of a game symbol (`Normalize`); which vessel codes are not the player's ship (`VesselKindOf`); what kind of slot a slot name is (`SlotKindOf`, a rule); how a module code gives its class, rating, mount and size (a rule); a material's cap, 350 − 50 × grade, worked out and stored nowhere, and none for a row whose grade is in doubt (`MaterialCap`, a rule); and four tables: module names with their groups (`ModuleByCode`, and `FindModule` and `FindModuleGroup` for a typed name, matched loosely through `match`), stock power plant capacities (`StockPowerCapacity`), star classes (`StarClassOf`), and materials with their category, grade, trader group and, for the eleven rows in doubt, the reason (`MaterialBySymbol`, `FindMaterial` for a typed name, `AllMaterials`, `AllMaterialCategories`). A table is one tab-separated file under `internal/gamedata/data/`, embedded and read once at its first use; a new table adds that file, a `tableDef`, an entry in `data/manifest.json` that says where each column came from, and a subtest of `TestTableIntegrity`, and, when an outside source can check it, a subtest of `livecheck`'s `TestCrossCheck`. Material is copied only from EDDI, EliteDangerousCore and EDEngineer; `NOTICE` credits it. Imports `match`, and nothing else of the project.
- `internal/journal`: the adapter for the game's files. Finds the journal folder (`--journal-dir`, or on Windows the Saved Games folder asked from Windows, in a Windows-only file through `golang.org/x/sys`) and returns its problems as `commander.FolderError`; lists only `Journal.` files through one listing seam and orders them by the time and part in either name format, files under an hour apart by their first lines; reads what is new up to the last line end and hands older files over one at a time, as `commander.Batch`es; accepts CR LF, LF and a byte-order mark; counts and skips a bad line or an unreadable file, keeping nothing of it. A line is decoded only when its event name, read first, has a row in the one decoder table, which covers the lines of sessions, location, the ship's identity (`ShipyardSwap`, `ShipyardNew`, `SetUserShipName`), the ship's loadout with its modules and their engineering (`Loadout`), and the module and engineering lines (`EngineerCraft`, `ModuleBuy`, `ModuleSell`, `ModuleSwap`, `ModuleStore`, `MassModuleStore`, `ModuleRetrieve`); chat, friends and wing lines have none. Each batch carries the time of the newest line read, decoded or not. Reads every side file (`Status.json`, `ModulesInfo.json` and `NavRoute.json`) through one generic routine: absent is normal, empty or unparsable is read again after 50 ms through `Options.Wait`, ten tries in all, then "not ready", which is not an error. Implements `commander.Source`. Holds a read position and no player state; its tests also run the `Tracker` on top of it, on `journaltest` folders. Never writes to the folder, and holds no file open past the read that opened it. Nothing is read before the first call. Imports `commander` and no MCP.
- `internal/journal/journaltest`: builds a journal folder by hand for a test, in the test's temporary directory, and writes into it as the game does: either name format, CR LF line ends, a file held open for writing, a byte-order mark, a line split across two writes, a line that is not JSON, and side files written whole, emptied, half written, removed or rewritten in place. Has one builder for each kind of line the reader decodes, which writes the game's keys with made-up values and a few keys the reader does not read, listed together in `Every`, among them a ship's loadout with its modules (`Loadout`, `Module`, `Engineering`) and the module and engineering lines; and builders for the content of `Status.json`, `ModulesInfo.json` (`ModulesInfo`, `ModuleDraw`, `DefaultModuleDraws`) and `NavRoute.json` (`NavRoute`, `RouteStop`, `NavRouteClear`). Writes a stored folder kept in the repository to disk with CR LF, as stored or moved in time (`WriteStored`, `WriteStoredMoved`). The one way a test gets a journal folder. Imports no project package. Test files only.
- `internal/upstream`: the polite HTTP JSON caller: User-Agent, pacing between request starts, per-attempt timeout, one retry, response size cap, typed errors. Every wait goes through its `Clock`, so tests never wait real seconds. Knows nothing about any one data source.
- `internal/spansh`: the Spansh adapter; implements `search.Source`. Owns the mapping between the domain's closed sets and Spansh's strings, builds every filter with the one typed builder for its kind, writes no value Spansh's own list for its field lacks, keeps the value lists and system lookups for the life of the process, and decodes answers into the domain's types. Makes its HTTP calls through `upstream`. Its recorded answers and golden request bodies are in `internal/spansh/testdata/replay`, whose manifest says how each was recorded or edited.
- `internal/spansh/spanshtest`: the replay server that stands in for Spansh in every test. Serves a set of recorded files by request path and body, fails the test on a request body that differs from its golden file, ignores timestamp values when comparing, can re-base response timestamps for tests on the real clock, and serves non-200 statuses and series of answers. It is the only source of HTTP answers for test files whose package may not import `net/http`. Test files only.
- `internal/scenarios`: the owner's questions from `docs/acceptance-questions.md` as executable scenarios: each one's tool call, the `Check` any correct answer passes, and its recorded Spansh answers in `internal/scenarios/testdata/<id>/`, read through `Set`, or the hand-built journal folder it is asked against, in `internal/scenarios/testdata/journals/<name>/` with the time it is asked at, read through `Journals`, or both. Each stored journal folder is written by a builder in the package's tests, and `-update` rewrites it. A state scenario also has a `LiveCheck`, whose findings hold the name of a check and a field and never a value. The in-process tests in `app`, the child-process tests and the live tests in `cmd/elite-mcp` all run these. Imports no project package. Test files only.
- `internal/mcptest`: test helpers that connect a client to the server, in-process or as a child process, on either protocol path. A child `Program` marked `Private` never has its stderr printed, and is named by its file name alone. `Recorder` is a `testing.TB` that keeps what a helper prints, so a test can check it. Test files only.
- `internal/livecheck`: the checks that need the real journal folder of this PC or the network, each behind its test flag (`-journal`, `-network`) and skipped without it. `TestLiveRead` reads the whole folder through `journal` and passes when no file is unreadable, no line is dropped, a `Login` is found and every file that holds a line has a header. `TestLiveTracker` asks a `Tracker` over the folder and passes when a commander, a place and a ship are known. `TestLiveVessels` and `TestLivePlace` are live comparisons, each a function over a journal folder: the vessel rule against every login block, and the system held at the end of a session against the next login's. `TestLiveSymbols` reads every line of the folder and passes when every module, power plant and star class seen is in its table; it may print a game code its table lacks, and nothing else of the folder. `TestReplayLoadout`, the loadout replay, checks every loadout the game wrote against the one the server held just before it. `TestCrossCheck`, behind `-network`, fetches FDevIDs, coriolis-data and EDSY into memory, read-only, and compares the module table, the stock power plant table and the materials table with them, apart from the accepted differences `gamedata` lists. Each of these checks has a test named for it with `Logic` at the end, run without a flag on hand-built folders or made-up data, that shows it can fail. `TestGuard`, the privacy guard, reads the personal values from the raw journal lines by their keys, and searches every file of the checkout that git does not ignore, and the message of every commit on the branch that is not on `origin/main`, for each of them; it blanks the repository's own address first, and reports where a value is, never the value. Its tests print counts only, and a failure about the folder names its problem, never its path. The guard's logic is tested with no flag, on made-up values in a temporary git repository. Test files only; nothing imports it.
- `internal/archtest`: the test that enforces the package boundaries and the no-goroutine rule.

What each package may import is decided by the table in `internal/archtest/rules_test.go`. That table is the source of truth. A new package gets a row; an existing row is not widened to make a failing import pass.

## Shell rules (Windows)

- Run every shell command through the Bash tool (Git Bash). Never use PowerShell or cmd.
- Write paths with forward slashes and a drive letter: `C:/...`. Never use backslashes.
- The Glob and Grep tools return paths with backslashes. Rewrite them with forward slashes before using them in a shell command.
- To run a command in another folder, use `env -C <folder> <command>` or `git -C <folder> ...`. Do not rely on `cd` carrying over between commands.
- A running `.exe` can block removal of its worktree. After starting the server in a test or a check, make sure the process has exited. `rm` and `go build -o` both succeed while the program is still running, so neither proves it has exited. This does: `tasklist //FI "IMAGENAME eq elite-mcp.exe"` prints `INFO: No tasks are running which match the specified criteria.`
- Run `go build`, `go test` and fuzzing in the foreground with the Bash tool's timeout set to 600000 ms. They can take minutes here, and the default limit is two minutes. Never run them in the background.

## Engineering standards

The owner reviews plans and designs, not code, and holds them to these:

- Separation of concerns.
- Low coupling, high cohesion.
- Single source of truth.
- DRY, but never at the expense of low coupling or high cohesion.
- Thorough testing and validation.

Plans and designs must spell out module boundaries, which module owns which data, and the test strategy.

## Project rules

- **Inara is out of scope.** Do not call Inara's API and do not scrape the site.
- **`pilotso11/ed-mcp` is a reference only.** Read it to learn how something is done. If any code or fixture is copied from it, credit it and keep its MIT notice.
- **No personal data in the repo.** No commander name, account id, ship name, visited system or real journal line may appear in code, fixtures, docs or commit messages. Build test fixtures by hand or scrub them.
- **Never merge into `main`.** The owner merges the standing PR.
- **Never commit `plans/`.** It is git-ignored on purpose. The committed record of a finished run's plans is `docs/plans/`.
