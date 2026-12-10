# Milestone 2 plan: player state

**Status:** approved by the owner on 2026-12-05 ("Yes, approved", to the question whether the plan is approved as it stands), together with the four decisions of section 2.2, the design details of section 2.3 and the questions of section 13. One independent review was folded in before the approval; section 18 lists what it changed. The ten per-cycle plan files are cut from it.

This plan says what milestone 2 builds, how it is split into packages, which package owns which data, how it is tested, and in what order the build cycles run. It is the source for the per-cycle plan files that `run-pr-cycles` takes. It follows the form of `docs/plan.md`, which stays the plan for the searches; its section 9 was the outline this plan replaces. Decisions already made are in `docs/decisions.md` and are not reopened here. The facts behind the design are in `docs/research/`; this plan cites them and does not repeat them.

## 1. Summary

- **What it adds.** The server reads the game's journal files on the PC, so Claude can answer questions about the player: where they are, their ship and its engineering, materials, cargo, engineers, missions, ranks and stored ships and modules. An engineering planner joins that state with tables of game facts built into the server. Last, the search tools can start from the player's current system.
- **Thirteen new tools, ten cycles, one unattended run** (section 12), followed by the owner's check and a tuning cycle. The owner chose one run, as for milestone 1.
- **Because the owner's check comes at the end, the automated checks carry the weight,** as in milestone 1. Every cycle's Validation follows a fixed list (section 11.1), and the owner's questions run as scripted scenarios in every tool's cycle.
- **The journal is its own oracle.** The game writes a full snapshot of materials, of the loadout and of stored modules from time to time. Our rules must turn one snapshot plus the events after it into the next snapshot. That is tested on hand-built files in every run of the tests, and on the real journals of the build PC in each cycle's Validation (section 11).
- **The design is driven by three findings of the test with the game running** (`docs/research/live-game-test.md`): the game writes no loadout after engineering, so the server must apply the changes itself; a login takes up to a minute to arrive in the file; and the side files are empty for a moment each time the game rewrites them.
- **No background work and nothing on disk.** State is brought up to date inside each tool call. Older files are read only when a question needs them (decision of 2026-12-05).
- The owner does not read the code, so the rules of this plan are **checked by tests**, as in milestone 1, including the package boundaries.

## 2. Decisions

### 2.1 Already made

| Decision | Record in `docs/decisions.md` |
|---|---|
| A fresh Go build; `pilotso11/ed-mcp` is a reference only | "Build fresh in Go; folder name stays" |
| The additions from the play session; engineering before missions, ranks and the fleet; a table of stock power plants; the plotted route | "More features, from a play session" |
| The reference tables: own tables compiled in, seeded from Apache-2.0 and MIT sources, gaps written by hand from agreed facts; Apache-2.0 for the project; the 2026 blueprints and the ten Thargoid-war materials in, marked unsure | "The reference tables: seven decisions" |
| Every side file is read with a retry, through one shared routine | "The test with the game running" |
| An engineering plan shows one total, the full path, with a note | same section |
| Older journals are read by a walk back when asked, in memory, up to a cap | "Milestone 2: two decisions before the plan", decision 1 |
| A state tool may return the commander's name and each ship's name and ident; never the account id | same section, decision 2 |

### 2.2 Asked by this plan, and decided on 2026-12-05

Each was put to the owner on its own, with a recommendation. The record is in `docs/decisions.md`, "Milestone 2: the plan's decisions".

| # | Question | The owner's choice | As recommended? |
|---|---|---|---|
| 1 | One run or two? | **One run,** with the owner's check at the end. Claude recommended two runs with a check between them. | No |
| 2 | Is the fleet carrier built in milestone 2? | **No.** The account has no carrier, so there is no real line to build or test against (section 14). | Yes |
| 3 | May the unattended build test against the real journal folder on the build PC? | **Yes, with the guard** of section 10: tests print counts only, and a check fails the cycle if a personal value appears anywhere in the repo. | Yes |
| 4 | Is a table of module names bundled? The review found the plan needed one. | **Yes, names only:** each kind of module's code, English name and group, seeded from EDDI. No figures. | Yes |

### 2.3 What the approval also covers

These go beyond the words of the decisions above, or settle what they left open. The owner approved them with the plan.

- **The look-back cap is 180 days** before the newest journal file (section 5.3). On the build PC, 180 days of play at the present rate is about 45 MB, a tenth of a second.
- **The walk back goes only as far as the questions asked so far need,** not all at once on the first question. `commander` decides how far; `journal` only reads the files it is asked for (section 5.3).
- **The tool list** of section 4. Names are provisional, as in milestone 1, and are tuned after the owner's check.
- **Three packages beyond the outline's four:** `internal/engineering` for the planner's arithmetic; `internal/match`, the name matcher moved out of `search`; and `internal/livecheck`, test files only, for the checks that need the build PC or the network (section 3.2).
- **The side files read are four:** `Status.json`, `Cargo.json`, `NavRoute.json` and `ModulesInfo.json`. The outline also named `ShipLocker.json` and `Backpack.json`; no tool uses them, so they are not read (section 14).
- **All 38 engineers are listed,** the 13 on-foot ones included, because the journal reports progress with them. Only ship engineering is planned.
- **`system_distance` gets the same default** as the searches: its first system may be left out.
- **The player's current system is sent to Spansh** when a search starts from it. That is what the feature is; the tool descriptions say so (section 10).
- **The server instructions may grow** from at most 2,000 characters to at most 3,000, because they must name thirteen more kinds of question.
- **The milestone 1 wrap-up is folded in:** after the run, one blind test, one owner's check and one tuning cycle cover the searches and the state tools together (section 12).
- **The draft questions** of section 13.

## 3. Architecture

### 3.1 The dependency rule, extended

The three kinds of package are those of `docs/plan.md`, section 3.1: edge packages speak MCP, domain packages hold our own vocabulary and rules, adapter packages speak to one outside system. The journal folder is one more outside system.

```
cmd/elite-mcp ──► app ──┬──► searchtools ──┬──► toolkit
                        │                  └──► search ──────► match
                        ├──► statetools ───┬──► toolkit
                        │                  ├──► commander ───► gamedata ──► match
                        │                  ├──► engineering ─► gamedata
                        │                  └──► gamedata
                        ├──► journal ──────► commander        (the adapter implements the domain's interface)
                        ├──► spansh ───────► search, upstream
                        ├──► config
                        └──► buildinfo
```

- `commander` imports no file access, no MCP and no adapter. It never sees a raw journal line.
- `journal` knows the game's files and nothing about MCP.
- `statetools` and `journal` never import each other; only `app` knows both.
- **The search side and the state side do not import each other.** For the current-system default, `app` hands `searchtools` a plain function. `search` and `commander` still do not know each other.

### 3.2 Packages

New in milestone 2:

| Package | Kind | Responsibility | Must not know about |
|---|---|---|---|
| `internal/commander` | domain | The player's state and every rule for building it. Owns the event types it consumes, in our vocabulary; the interface an event source implements; the rules of section 5.4; the cap on the walk back; typed errors; and a `Tracker` that holds the live state, asks the source for what is new when a tool is called, applies it and hands out snapshots. It is given the time as a function, as `search` is. | MCP, files, the journal's field names |
| `internal/journal` | adapter | The game's files. Finding the folder; ordering the files; reading new bytes up to the last whole line; handing over older files one at a time; the one routine that reads a side file with a retry; and decoding raw lines into `commander`'s event types. Holds a read position and no player state. Implements `commander`'s source interface. Never writes to the folder. It is given its wait as a function; `app` hands it the wait of the same clock it gives `upstream`, so no test waits. | MCP, the rules of state |
| `internal/gamedata` | data | The game facts the journal does not hold: module names, materials, blueprints, experimental effects, engineers, which engineer offers what, stock power plants, star classes. Compiled into the binary. Owns the normal form of a game symbol and the lookup of a name the model typed. Created in cycle 12 with its rules; its first tables come in cycle 13. | MCP, files on the PC, the player |
| `internal/engineering` | domain | The planner's arithmetic: what a plan needs in total, how many rolls each grade takes at a rank, and what a material trader gives for what. Pure functions over `gamedata` and plain values. | MCP, the journal, `commander` |
| `internal/statetools` | edge | The player-state tools and the planner tools, built on `toolkit` like the search tools. Owns their names, descriptions, shapes and wording. Calls the `Tracker` and `engineering`; does no arithmetic of its own. | the journal, files |
| `internal/match` | leaf | The name matcher: find a name among candidates ignoring case, spaces and punctuation, or return the closest. It is `search`'s matcher, moved with its limit on suggestions and with no change of behaviour, because module, material, blueprint, effect and engineer names are matched by the same rule. | everything |
| `internal/journal/journaltest` | test | Builds a journal folder by hand: writes lines as the game does, writes side files, and can append, split a line across two writes, start a new file, and empty then refill a side file while a reader is running. Test files only. | MCP |
| `internal/livecheck` | test | The checks that need the build PC or the network, in one place: the live read, the live replays, the privacy guard and the cross-check of each table (section 11). Test files only, as `archtest` is; nothing imports it. Every test in it is behind a flag. | MCP |

Changed:

| Package | Change | Cycle |
|---|---|---|
| `internal/config` | A flag `--journal-dir`, an absolute path. Absent, the folder is found as section 5.2 says. | 11 |
| `internal/search` | Uses `match` in place of its own copy. No other change: a query still needs a reference system. | 11 |
| `internal/app` | Builds the journal adapter, the `Tracker` and the state tools. The server instructions name the state tools. In cycle 20 it hands `searchtools` the current-system function. | 12 on |
| `internal/toolkit` | A handler can add counts to its own call's log line. Numbers only, so no journal value can reach the log through it. | 12 |
| `internal/searchtools` | The sentence every search description shares about the reference system is written once and reworded, because the server now does know where the player is (section 8). In cycle 20 `reference_system` becomes optional. | 12, 20 |
| `internal/scenarios` | A scenario may carry a hand-built journal folder, a set of Spansh recordings, or both. Question ids may have two letters. Still imports no project package. | 12 |
| `internal/app` tests | The test that ties `docs/acceptance-questions.md` to the tools no longer fixes their number at seven: the file's sections must be exactly the tools offered. | 12 |
| `internal/archtest` | Rows as section 3.5 says. | each |

**Why `engineering` is not part of `commander`.** `commander` is about what the player has. The planner is about what a blueprint costs. They change for different reasons: one when the game changes its files, the other when it changes its recipes. The planner takes holdings and ranks as plain values, so it can be tested with no journal at all.

**Why one edge package for all thirteen tools.** Every one of them reads the player's state, and they share one answer envelope (section 4). `searchtools` holds seven tools the same way.

### 3.3 Who owns what

One owner for each fact. Nothing in this table is typed twice.

| Fact | Owner | How the others get it |
|---|---|---|
| Which journal events are read, and the shape of each raw line | `journal`: one table from event name to decoder | The reader skips every line whose event is not in the table. That is also how chat, friends and wing lines are kept out: they have no decoder. |
| What an event does to the player's state | `commander` | `journal` hands over events in `commander`'s vocabulary. One raw line can become several events: an engineering roll is "materials spent" and "module changed". |
| A module's name, group, class, rating, mount and size | `gamedata`: the name and group from the table, the rest from the code by rule | Lookups by the module's code. |
| Which vessel codes are not the player's ship (a suit, the SRV, a taxi, a fighter) | `gamedata` | `commander` asks before it lets a login change the ship. |
| Caps, grades, categories, trader groups, recipes, engineers, stock power | `gamedata` | Lookups by symbol. A cap is worked out from the grade (350 − 50 × grade), not stored per row. |
| The normal form of a game symbol (lower case, no `$…_name;` wrapper) | `gamedata` | `commander` applies it when it stores a symbol. A test checks that every table key is already in that form. |
| Rolls per grade, the note about moving up early, trader rates | `engineering` | |
| How a typed name is matched, and how many suggestions it gets | `match` | `search` and `gamedata` call it. |
| Every limit and default in a tool's schema | the domain package that enforces it | `toolkit` builds the schema from the constant, as for the search tools. |
| Tool names, descriptions, shapes, wording of errors and warnings | `statetools` | |
| Where the journal folder is | `config` for the flag, `journal` for the default | |
| Which stars a ship can scoop fuel from | `search`, over its own star kinds | `gamedata`'s star class table gives each of the journal's class codes its star kind, under the names `search` uses. It also marks which can be scooped, because it may not import `search`. This is the one fact held twice. A test in `app`, which sees both, checks that every kind name is one of `search`'s and that the two agree. |

### 3.4 The source interface

`commander` defines what it needs from the files. Names are indicative; the cycle plans fix them.

```go
// Implemented by journal. Defined in commander, the package that uses it.
type Source interface {
    // Newer returns what was written since the last call, as one batch for
    // each file touched, oldest first. The first call returns the newest
    // file from its start.
    Newer(ctx context.Context) ([]Batch, error)
    // Older returns the batch of the file before the oldest one handed over
    // so far. ok is false when there is none.
    Older(ctx context.Context) (b Batch, ok bool, err error)
    // One method for each side file read. Each returns the decoded file with
    // the file's own timestamp, or says it is absent or not ready.
    Status(ctx context.Context) (SideFile[Status], error)
    // ... Cargo, Route and ModulePower, each added by the cycle that reads it.
}
```

- **A `Batch` is the events of one file.** It also carries the facts of the file's header (when it was started, the game version, the part number), the number of lines that could not be decoded, and whether the file could be read at all.
- **`Newer` returns several batches** when the game was restarted between two calls: the rest of the old file, then the new one.
- **What changes after cycle 11:** the interface gains one method for each side file, in the cycle that first reads it, and the decode table gains rows. Nothing else.

The `Tracker` wraps a `Source` and a clock, and is what the tools call. It runs the same steps for every question (section 5.1), so no tool can skip one.

### 3.5 The boundaries stay tested

- **Each cycle adds the row of the package it creates.** `archtest` fails on a row for a package that does not exist, and on a row that names one, so no row can be added early. When a package may import one that a later cycle creates, that later cycle adds the import to the row. These imports are decided here, so adding them is not widening a row to make an import pass:
  - `commander` may import `gamedata`.
  - `journal` may import `commander`, and `golang.org/x/sys`.
  - `engineering` may import `gamedata`.
  - `gamedata` and `search` may import `match`.
  - `statetools` may import `commander`, `engineering`, `gamedata`, `toolkit` and the SDK.
  - `app` gains `journal`, `commander`, `gamedata`, `engineering` and `statetools`.
  - `livecheck` may import `journal`, `commander`, `gamedata` and `engineering`, and may use `net/http`, which it needs to fetch the sources a table is checked against.
- **`journaltest` joins the test-only packages,** and the list every test file may import, beside the replay helper and the scenarios.
- **The no-goroutine rule keeps its record of no exceptions.** Nothing in this plan starts one.
- **One new direct dependency:** `golang.org/x/sys`, for the Windows call that finds the Saved Games folder. It is already in the module graph as an indirect dependency. Only `journal` may import it, and only in a file built for Windows; on any other system the folder must be given with the flag.
- **The project builds on macOS too,** which a Validation step checks, and every test of file reading uses a temporary folder.

## 4. The tools

| Tool (provisional name) | Example question | Reads |
|---|---|---|
| `commander_status` | "Where am I?" "How many credits do I have?" "What am I flying?" | journal, `Status.json` |
| `ship_loadout` | "What engineering is on my frame shift drive?" "What is my jump range?" "How much power am I using?" | journal, `ModulesInfo.json`, the module and power plant tables |
| `plotted_route` | "How many jumps are left on my route, and can I scoop on the way?" | `NavRoute.json`, journal |
| `materials` | "How much Arsenic do I have, and how much room is left?" | journal, the materials table |
| `ship_cargo` | "What is in my hold? Is any of it stolen?" | `Cargo.json`, journal, `Status.json` |
| `engineers` | "Which engineers have I unlocked, at what rank?" "Where is this engineer, and how do I unlock them?" | journal, the engineer tables |
| `engineering_plan` | "What am I missing for grade 5 long range on my drive, with Mass Manager?" "A shopping list for these six modules." | journal, the blueprint and effect tables |
| `material_trade` | "What is the cheapest way to get 10 more of this from what I hold?" | journal, the materials table |
| `missions` | "Which missions do I have, and which expires first?" | journal, older files |
| `commander_ranks` | "What are my ranks, and how far to the next?" | journal |
| `unclaimed_vouchers` | "How much do I have in bounties and combat bonds I have not cashed in?" | journal, older files |
| `stored_ships` | "Where are my ships?" | journal, older files |
| `stored_modules` | "Do I have a 5A frame shift drive in storage, and where?" | journal, older files |

Common to all of them:

- **Every answer carries the same envelope:** `as_of`, the time of the newest journal line read; its age, never below zero; the game's state (closed, starting, or open); whether a login is still arriving; a list of warnings; and where the data comes from. `statetools` builds it in one place.
- **A value the game does not rewrite often says how old it is** on its own. Credits are "as of login" unless `Status.json` is fresher. Stored ships are as of the last shipyard visit. Power draw is as of the last time the right-hand panel was opened.
- **Only fields from an explicit list reach the model,** never a raw line. The list of each tool is its output type.
- **A module is shown by its English name, class and rating,** from the module table, with the game's code beside it. A code the table does not know is shown as it is, with a warning.
- **A ship's type is shown by the name the journal gives beside its code.** No table of ship types is bundled.
- **Names:** the commander's name is in `commander_status`. A ship's name and ident are wherever a ship is named. The account id is nowhere. A tool that returns one of these names says so in its description.
- **Every tool is read-only** and says so. None calls an outside service, so none is marked open-world.
- **Game names the model types are matched loosely** (a module, a material, a blueprint, an effect, an engineer), and an unknown name gets the closest known names back, as in the searches.
- **An answer that can outgrow the answer budget is paged,** with the limits owned by the domain. `stored_modules` is the likely one. Each tool has a test that its largest answer fits under the budget of 45,000 characters.
- **"Not known" is a normal answer, not an error.** A loadout the game has not written yet, stored ships with no shipyard visit inside the cap, a legal state while the game is closed: each is a field that says so, with the way to make the game write it.
- **The tool list stays static.** The state tools are always listed. With no journal folder they answer with an error that says what is wrong and names the flag.

## 5. How state is built

### 5.1 The steps of a state tool call

The `Tracker` runs these for every question, under one lock:

1. **Read what is new.** Ask the source for what was written since the last call. The first call of a process reads the newest file from its start.
2. **Reach back, if this question needs it.** Each question names what it needs, and each need has a test of whether it has been found (section 5.3). While something is missing, and the cap is not reached, ask the source for the next older file.
3. **Apply the events in order.** New events are applied to the state. When step 2 brought older files, the state is rebuilt by replaying everything held, oldest first, because an older event cannot be applied after a newer one.
4. **Read the side files the question needs,** through the retry routine, and judge each one's freshness against the events applied.
5. **Take a snapshot.** Copy the part of the state the question asked for, with the envelope's facts. The tool then maps the snapshot to its output.

Steps 1, 2 and 4 are the only ones that touch a file. Nothing is read when the server starts.

### 5.2 Reading the files

Each rule here was observed in the test with the game running, or in the reference project's history (`docs/research/ed-mcp-journal-handling.md`). `journal` owns all of them. Cycle 11 proves each against the adapter alone; where a row has a consequence for the player's state, cycle 12 proves that as well, and the row says so.

| What the files do | Rule | Proved by |
|---|---|---|
| The game holds the journal open and appends to it | Open with the standard library, read, close. Never keep a handle; never write. | A test reads while `journaltest` holds the file open for writing. |
| A read could end inside a line (not seen in 163 reads, not excluded) | The read position moves only to the last line end. The rest is read again next time. | A line split across two writes is handed over exactly once. |
| A folder listing can show a stale size | A listing is used to find files, never to decide whether to read. | With a stand-in listing that reports size 0 for a file that holds a line, the line is still read. |
| A new journal file is empty for many seconds | An empty newest file gives an empty batch. | Fixture test. In cycle 12: the state stays that of the file before it, and the game's state is "starting". |
| Two name formats; names are in local time and can repeat or reorder by an hour once a year | Order by the time in the name and the part number. Files less than an hour apart are ordered by the timestamp of their first line, which is in UTC; a file with no first line yet keeps its place by name. | Both formats; two files that the names alone order wrongly; an empty newest file. |
| A file of a session continued after 500,000 lines starts with no login and no location | A continued part is an ordinary batch, marked with its part number. | Fixture test. In cycle 12: a second part keeps the first part's commander and location. |
| Lines end in CR LF; a byte-order mark is possible | Accept both line ends; strip a mark. | Fixtures written with CR LF, as the game writes them. |
| A line may not parse, or a file may not open | Count it in the batch and go on. Never keep the line's content. | A bad line among good ones; an unreadable file among readable ones. In cycle 12: the count becomes a warning in the answer and a number in the log. |
| A field can be absent, or come in another form (a modified value as text where a number is usual) | A decoder requires only the fields a rule cannot work without. An absent optional field is "not given", never a reason to drop the line. | A loadout with no hull value; a modified value given as text. |
| Ids are larger than 2^53 | Decoded into typed 64-bit fields, never through a float. | A fixture with a real-sized id. |
| Most lines are noise (signals, music, chat) | A line is decoded only when its event has a decoder. | The reader's speed is measured and reported, not asserted. |
| A side file is emptied, then refilled a few milliseconds later | One routine: an empty or unparsable file is "not ready"; wait 50 ms and try again, ten times at most. Then report "not ready", which is not an error. Every wait honours the call's deadline. | Empty then whole; never whole; half-written. No test waits real time. |
| A side file is rewritten in place | Open, read whole, close at once. | The same test as the first row, for a side file. |
| A side file may be absent | Absent is normal and has its own answer. | Fixture test. |
| Beta and alpha clients write files with another prefix | Only `Journal.` files are listed. | Fixture test. |
| The folder may be missing, a file, unreadable, empty, or the settings folder of the same name | Five different typed errors. The last is recognised by its `Options` subfolder. | One test each. |

**Finding the folder.** `--journal-dir` if given. Otherwise the Windows Saved Games folder, asked from Windows itself so that a relocated folder is found, plus `Frontier Developments\Elite Dangerous`. The folder is looked for inside the first state tool call, never at start.

### 5.3 The walk back

Decided on 2026-12-05: older files are read when a question needs them, newest to oldest, held in memory, up to a cap.

- **`commander` decides how far; `journal` reads.** After each file, `commander` checks whether what the question needs has been found, with a pure function over the events held. `journal` only hands over the next file. So the rule of what is needed is testable with no file, and the adapter holds no knowledge of the player's state.
- **A need is "an event of this kind, for the current commander, has been found".** Every question needs the current commander: a login line. Beyond that:

  | Question | Needs |
  |---|---|
  | Any | A login line of the current commander. A continued part is never the stopping point: the walk goes on to part one. |
  | Location | A location line. During a login, and in an empty or header-only newest file, that is in the file before. |
  | The current ship | A line that names it, and for its modules a loadout of that ship. After a login on foot, both are in an older file. |
  | Stored ships, stored modules | The last list of each, and, since cycle 22, every journal file inside the look-back (section 5.4). |
  | Missions | The acceptance of each mission the last login listed. |
  | Unclaimed vouchers | The last redemption of each kind, or the last death. |

  Later cycles add a need with its test; they do not change the walk.
- **A question reaches only as far as it needs.** A deeper question later in the same process extends the walk and replays.
- **The cap is 180 days** before the newest file, one constant in `commander`. Past it, the item is reported as not found in the last 180 days of journals, never as empty. Where opening a screen in the game writes the item afresh (the shipyard for stored ships, outfitting for stored modules), the answer says so.
- **Cost.** Measured on the build PC: the whole history, 25 files and 6 MB, in 15 ms. Reading with decoding runs at about 410 MB a second. A player with ten times as much play in those 180 days would wait about a second, once per process, and only for a question that reaches the cap.
- **What is kept.** The decoded events of the files read, so that a deeper walk can replay them. They are a small share of the files: 585 events of 19,158 lines on the build PC.
- **Several processes share nothing.** Each does its own walk.

### 5.4 Game behaviour by behaviour

Each row is something the game does that would give a wrong answer if ignored. "Live" means observed in `docs/research/live-game-test.md`; "history" means found in the reference project's history or the journal research.

**Sessions, commanders and place**

| The game's behaviour | Rule | Proved by |
|---|---|---|
| A login arrives over up to a minute: materials and ranks at once; location, missions and loadout about 57 s later; cargo 2 s after those (live) | Each snapshot event replaces only its own part of the state. Nothing is reset at login. The envelope says a login is still arriving, from the login line until the missions line of the same block, a shutdown line, or the start of a new game's file (not a continued part): a login block never spans two files, so one cut off by a crash ends there. A Legacy file is a new game's file too. | A login cut off after each of its lines in turn; a login cut off, then the game restarted, in the live galaxy and in Legacy |
| After dying, the game writes a partial block with no login line (history) | The same rule covers it: each part is replaced when its line arrives. | Fixture test |
| Several commanders share one folder | State is kept by account id. An event belongs to the commander of the latest login line before it, carried across files. Only the current commander's state is served. | Two commanders' sessions interleaved; a continued part; two logins in one file |
| The Legacy galaxy writes into the same folder | A file whose header gives a game version below 4.0.0 is skipped whole. | Fixture test |
| The game's state: `Status.json` holds `Flags: 0` when the game is closed, at the menu and during a login alike (live) | `Status.json` is never used for it. "Closed" when the newest file ends in a shutdown line. "Starting" when the newest file is empty or has no login yet. Otherwise "open"; the description says a crash looks like open. | One fixture for each state |
| A line's timestamp can be up to a second ahead of the PC clock (live) | An age is never below zero. | Unit test |
| An on-foot login inside a station says "not docked" and names no station; the station is given as the body, with the body's type "Station" (history) | The station is taken from the body in that case. | Fixture test |
| A carrier jumps with the player docked on it (history) | The player stays docked and the system changes. | Fixture test |
| Docked, landed and on foot are in `Status.json` only while the game runs | They come from journal events alone, so there is one source for them. `Status.json` supplies only the balance and the legal state, and only when it holds them. | Fixture test with the three-key file |
| A side file belongs to whoever played last | A side file stamped before the latest session of another commander is discarded. | Two commanders in one folder |

**The ship and its loadout**

| The game's behaviour | Rule | Proved by |
|---|---|---|
| A login on foot, in the SRV, in a taxi or in a fighter names that vessel as the "ship", and writes no loadout (history) | Such a login does not change the ship. The ship's identity and its last loadout are carried forward, from an older file if need be. | One fixture for each vessel |
| A loadout belongs to one ship | The loadout is kept under the ship's id and served only while that is the current ship. After a swap or a purchase of a ship, the loadout is "not known yet" until the game writes it. | Swap, then ask before and after the new loadout |
| **No loadout is written after engineering** (live: 134 rolls in history, none followed by one) | An engineering roll is applied to the module in its slot: blueprint, grade, progress, effect, modified values. A field the line leaves out is kept. A new blueprint clears the effect. | Unit tests; the **loadout replay** (section 11) |
| After a purchase in outfitting, the next loadout comes only when the player leaves the screen (live: 20 to 30 s later) | Purchases, sales, swaps, stores and retrievals patch the loadout until the next one replaces it. An empty slot is named `Null` in a swap. | The same replay |
| Jump range, masses and capacities are figures of the last loadout the game wrote | They are not recomputed. After any patch they are served with a warning that they are older than the modules shown, and from when. | A roll on the drive, then ask |
| `MaxJumpRange` is the game's MAX figure: no cargo, fuel for one jump (live) | The tool says exactly that. No laden range is worked out. | Description test |
| The power panel's file is rewritten only when the panel is opened and a value has changed, never at a login, so at the start of most sessions it is from an earlier one (live, 2026-12-06: 23 of 26 sessions). The SRV and a fighter have a modules panel too, and the file does not say which vessel wrote it | Power draw is stale when a module was bought, sold, swapped, stored, retrieved or engineered, or the ship was switched, after the file's time. A loadout line alone does not make it stale. The answer then says so, and that opening the modules panel aboard the ship rewrites it. The server reads the journals back to the file's time (cycle 21): `ship_loadout` walks back until the journals held show the commander's ship at or before that time, so every later change is seen. When the journals cannot reach back that far (no older file, or the look-back cap), the draw is stale, since a change cannot be ruled out. No comparison of modules decides it. A file that is not stale is used only when it lists the ship's own power plant in its slot; otherwise it was last written in another vessel, such as the SRV, and the draw is not known, for that reason. The answer does not depend on what was asked before. | Fresh; stale after a roll or a switch of ship; not stale after a loadout line; written in an older journal file and nothing changed since, or a roll or a switch after it; older than every journal file, older than the look-back, or before the first line that names the ship with no older file, each stale; the walk reaches back to the ship and no further, and gives the same answer whatever was asked before; a file of another vessel, or with no loadout or power plant to check it against, is not used, and a stale one is shown whatever its plant; end to end through the real reader (`TestPowerDrawFromAnEarlierSession`); live, the loadout asked alone and after a deeper walk agree, and each draw used equals the module's engineered power draw (`TestLivePower`) |
| A stock power plant states no capacity; an engineered one does, among its modified values | Capacity from the loadout when present, else from the table. | One test for each |
| The route file lists the route from where it was plotted; it can hold a cleared route, or one from an earlier session | Jumps left are counted from the current system's place in the route. If the player is not on it, the answer says the route was plotted from elsewhere. A cleared route is "no route". A route is shown with the time it was plotted. | On the route; off it; cleared |

**Materials and cargo**

| The game's behaviour | Rule | Proved by |
|---|---|---|
| Nine kinds of line add or spend materials; a collection is logged in full even at the cap (history) | One list of what each line adds or spends. The count is clamped to the cap after every event, and never falls below zero. | Unit test for each kind; the **materials replay** |
| A category can be missing, or written as `Elements` or as a `$…;` symbol (history) | The category of a material is looked up in the table by its symbol; the line's own category is not trusted. A material is never dropped for lack of one. | A reward and a trade for a material held at zero |
| A material in no table (a game update) | Its count is kept and shown, with no cap and a warning. | Fixture test |
| A material whose grade the sources dispute | Never clamped, so a wrong cap cannot change a count (decision 5 of the tables). | Unit test |
| The game writes no journal line for the materials of a Powerplay rank reward, a care package (live, 2026-12-06: after two rank rewards, the next login's list held ten materials each 5 above the counts held, and no line between named a material). A login of a pledged commander writes a `Powerplay` line after its list | Nothing is applied for the unlogged gain, which the next login's list brings in. `Powerplay`, `PowerplayJoin`, `PowerplayMerits` and `PowerplayRank` are read by their time alone, no Power, rank or merits; for each commander the materials keep whether a Powerplay line came since the last list and whether the rank changed, a list clearing both. The descriptions of `materials`, `engineering_plan` and `material_trade` always say the game does not log such a gain; their answers warn when the rank changed since the list, and never say a reward was claimed or how much is missing (decided 2026-12-06). | The rule's unit tests (`TestRankRewardRule`), the same whatever was asked before; end to end through the real reader (`TestRankRewardThroughTheReader`); the **materials replay**, which counts an unlogged gain after a Powerplay line (section 11) |
| `Cargo.json` holds the hold's contents; the journal line usually does not; the file may describe the SRV (history) | The file is used when it names the ship and is not older than the newest cargo line applied. Otherwise the last full ship inventory, with its time. SRV cargo is never shown as the ship's. | File newer, file older, file for the SRV |

**Engineers, missions, ranks and vouchers**

| The game's behaviour | Rule | Proved by |
|---|---|---|
| Engineer progress comes as a full list at login, and between logins as a line for one engineer in one of three shapes, none with the percentage (live, history) | A single line is merged into the known entry and keeps what it leaves out. The percentage is "as of the last login", and says so. | The list; one test for each shape |
| Pilot ranks and their progress are written at login; a promotion line names the new rank only | A promotion raises the rank and sets its progress to zero. Progress is otherwise "as of the last login". | Fixture test |
| Mission details are written only at acceptance; the login list holds ids, names and seconds left (live) | Details from the acceptance, found by the walk back. The login list prunes, marks completed ones and adds a stub for a mission whose acceptance is past the cap, flagged as lacking details. `Expires` is seconds left. | Across files; a stub; pruning |
| A mission redirected back to its origin is complete; the game fails a mission at expiry before the journal says so (history) | A redirect sets the status each time. A mission past its expiry is shown as expired. | Fixture tests with a fixed clock |
| A bounty can be redeemed for some factions and not others | Unclaimed awards are kept as a ledger by kind and faction: awards add, a redemption subtracts what it names, a death clears. The total is called an estimate, with the date it counts from. | Unit tests; no replay is possible, because the game writes no snapshot of it |

**Stored ships and stored modules**

| The game's behaviour | Rule | Proved by |
|---|---|---|
| Neither list is ever written at login (live: 31 logins) | Found by reading every journal file inside the look-back, as the last row of this table decides, then patched by the lines after them. | Fixture tests; the **stored-module replay** |
| The stored-module list changes by nine kinds of line (history: the reference project's rules, replayed there against 1,002 real cases) | The table in `docs/research/ed-mcp-journal-handling.md`, section 11, is the starting specification, written in our own words. A store adds a module with no slot until the next list. A buy-and-store adds. A retrieval removes the module retrieved and stores the one it replaces, unless that one came with a redeemed ship. A remote sale removes by slot, or by code for a module stored since the last list. A stored module takes the engineering of the slot it came from, as patched. | One test for each kind of line; the same replay |
| A swap in outfitting is one purchase line that names the stored module; no store line follows (live) | The stored list is patched from that line. | Fixture test; the same replay |
| A retrieval names no storage slot; two alike modules differ only in progress (history) | The stored module is matched on its engineering progress. | Two alike modules |
| A fetched module is in transit until its transfer time has passed (history) | Shown as in transit, with the arrival time, until the clock passes it. | Fixed-clock test |
| A redeemed ship goes into storage (history) | It is not the ship flown. | Fixture test |
| A transfer price and time are quoted to the station where the list was written | The answer names that station. It does not call the price "to here". | Fixture test |
| A list names a stored thing's station by its market id alone, and much of a stored answer comes from lines older than the list: the station's name, the destination and arrival of a thing in transit, whether a ship was redeemed, and a stored ship's name and ident (live, 2026-12-06: the lines that named the 10 stations of the newest list of stored modules lay 0 to 23 files back, and reading back only to the list left 24 of 25 modules with no station name) | Decided on 2026-12-06 (cycle 22): both questions read every journal file inside the look-back, through a need that is never met, so the walk goes on to the cap or the oldest file, as for the vouchers with no death held. Too many parts of a stored answer come from before the list to chase one at a time, and this way the answer does not depend on what was asked before. A station none of those files names is shown by its system alone, with a warning; no outside source is asked. The rules that build the stored things from the lines do not change, and no other question walks further. | The need's own test; the walk to the oldest file and to the cap, also when the newest file holds the list; each part named above given by an older file, and what no file gives; the same answer asked first, after other questions and twice (`TestStoredStationWalk`); end to end through the real reader (`TestStoredThingsNameTheirStations`); live, both answers equal a full replay of the look-back (`TestLiveStations`) |

### 5.5 Errors and warnings

- **Typed errors carry data, not prose,** as in milestone 1: the folder problem, the unknown name and its suggestions. `statetools` turns each into the text the model sees.
- **A folder error names the problem and the flag, not the path.** The default path holds the Windows account name, so it goes to the log alone.
- **A warning is not an error.** A dropped line, a side file that was not ready, a figure older than the modules it sits beside, a row marked unsure, a login still arriving: each is an entry in the answer's warnings, and the answer is still given.
- **A failed tool call is still an error result the model can read,** never a protocol error, through the same `toolkit` wrapper.
- **The log never holds a journal value.** The per-call line gains counts only: lines read, lines dropped, files walked.

## 6. The reference tables

The seven decisions of 2026-12-05 fix where the tables come from, and decision 4 of this plan adds the module names. This section says what is built and how it is checked.

| Table | Rows | Copied from (licence) | Written by hand, from facts that independent sources agree on | Marked unsure | Cycle |
|---|---|---|---|---|---|
| Module names | 150 to 200, one for each kind of module | EDDI (Apache-2.0): code, English name, group | the rules that read class, rating, mount and size out of a code | none | 13 |
| Stock power plants | 42, and one alias | nothing | all of it: class, rating, capacity | none | 13 |
| Star classes | the journal's class codes | nothing | each code's star kind, and whether it can be scooped | none | 13 |
| Materials | about 147 | EDDI: symbol, category, grade, English name | the trader group of the 108 tradeable ones | 11: the ten Thargoid-war materials, and one more whose grade EDDI gives differently from two other sources | 14 |
| Engineers | 38 | EDDI: id, name, system, base | how each is found, invited and unlocked, in our own words, from EliteDangerousCore's facts corrected by Frontier's notes of August 2024 | one disputed referral | 15 |
| Who offers what, to which grade | about 150 | EDEngineer (MIT) | the pairs the sources dispute, by what most sources and the wiki say | about 20 pairs | 15 |
| Blueprints | about 100, about 480 grade rows | EDDI: recipes by blueprint and grade | which module group each fits; the 2026 blueprints, only where two sources agree, with their cost in Merc Coin | about 19 blueprints, name and recipe | 16 |
| Experimental effects | about 91, about 180 module pairings | EDEngineer: recipes | the journal symbol of each effect and which module group takes it | 2 disputed recipes, 4 with none | 16 |

Rules, not tables: a material's cap from its grade; rolls from rank and grade; the trader's rates; which vessel codes are not a ship.

- **No figures in the module table:** no mass, power, price or other statistic. The earlier decision stands that no module figures but stock power are bundled.
- **A disputed value is settled as the tables decision says:** by what most sources and the current wiki give, and the row is marked.
- **Form.** One data file for each table, in the project's own format, embedded in the binary and read once at first use. A manifest beside them says, for each table and column, where it came from and at which commit, and which rows were written by hand. Cycle 13 sets the pattern; the later cycles follow it.
- **A row marked unsure carries its reason.** Any answer that uses the row repeats it as a warning. A grade with no agreed recipe has no row, and the answer says so.
- **A cost that is not a material** (Merc Coin) is a column of the blueprint table. The plan shows it; it is never compared with the player's materials.
- **Checked four ways:**
  1. *Integrity,* in every test run: every key is in normal form; every ingredient is a material in the table; every blueprint and effect names a module group in the table; every engineer id exists; no cap is stored.
  2. *Cross-check,* in the Validation of the cycle that adds a table: a test in `livecheck` fetches the sources the project may read and not copy (FDevIDs, coriolis-data, EDSY), compares, and fails on any difference the manifest does not list with its reason. Nothing fetched is written into the repo.
  3. *The real journals,* in Validation: every module, material, blueprint, effect and engineer that appears in the journals of the build PC is in its table; and **every engineering roll in those journals spent exactly what the table's recipe says**.
  4. *The owner's check,* against the game's screens.
- **Licence files.** Cycle 13 bundles the first tables, so it adds `LICENSE` (Apache-2.0) and `NOTICE`, as decided. `NOTICE` says the game data is Frontier's and is not covered by the licence. Each later cycle adds the credit for what it copies.

## 7. The engineering planner

- **One tool, `engineering_plan`,** answers both "what am I missing for this blueprint?" and "a shopping list for all of these". The first is a plan of one entry.
- **An entry** is a blueprint, a target grade, and optionally an experimental effect, an engineer and a label. It names either a slot of the current ship, or a kind of module. For a slot, the starting blueprint, grade and progress come from the loadout the `Tracker` holds, so a half-finished grade costs only the rolls it still lacks.
- **The plan is passed in with each call** and never stored.
- **The answer** gives, for each entry, the rolls and materials of each grade; and for the whole plan, each material's need, what the player holds, the shortfall, the cap where the need is above it, and the entries that share a material.
- **Rolls are an exact count:** 5 − rank + grade rolls finish a grade, from the player's rank with the engineer. All 127 past rolls on the build PC fit it. The answer shows one total, the full path, and the note that the game may let the player move up one roll early on a grade of four or five rolls (decision of 2026-12-05).
- **A grade above the player's rank** is one the engineer does not offer yet. The plan counts that grade's rolls at the lowest rank that allows it, and says the rank must rise first. It does not say how many rolls that takes: the rate at which rank rises is not known.
- **Which engineer.** The one the entry names. Otherwise the highest-ranked unlocked engineer who offers the blueprint to the target grade; the answer says which was assumed, and what is still to unlock when there is none.
- **`material_trade`** answers "what is the cheapest way to get N of this from what I hold?": six for one a grade up, one for three a grade down, six for one across groups of one category, and no trade for a material with no group. It never proposes spending a material below what a plan passed with the call needs.
- **`engineers`** joins progress from the journal with the engineer tables: where each one is, how to unlock them, what they offer and to which grade. It says that pinned blueprints cannot be known: the journal has no line for pinning.
- **All arithmetic is in `engineering`,** as pure functions of the tables, a plan, holdings and ranks. `statetools` fetches the snapshot, calls it, and words the result.

## 8. Searches from the current system

- **From cycle 12 the search descriptions must stop saying the server does not know where the player is.** All seven say so today, and so do the server instructions. Cycle 12 writes that sentence once, for all seven, and rewords it: a system must still be named, and `commander_status` gives the one the player is in. A wrong tool description is a defect, so this is not left to cycle 20.
- **In cycle 20 `reference_system` becomes optional** on the six search tools, and the first system on `system_distance`. Left out, it is the system the player is in. The shared sentence and the instructions change once more.
- **How.** `searchtools.Register` takes one more value: a function that returns the current system, when the player was last seen there, and whether it is known. `app` builds it from the `Tracker`. `search` is unchanged.
- **When the system cannot be given,** the search answers with the error that asks for a system, and says why: no journal folder, no location in the journals, or a system Spansh does not know. The last names the system and says it came from the player's location, so the model is not told that an argument it never typed is wrong.
- **The answer says which system was used** and that it came from the player's location, with the location's age.
- **Recorded answers are unchanged.** In a test the current system is one that an existing recording already covers.

## 9. Runtime rules

Those of `docs/plan.md`, section 6, hold. Added or made more exact:

| Rule | Reason | Where |
|---|---|---|
| No file is read and no folder is looked for before the first state tool call | Start fast | `app`, `journal` |
| The server never creates, changes or deletes anything in the journal folder | It is the game's | `journal`, checked by a test that compares the folder before and after |
| No handle on a game file outlives the read that opened it | The process can be killed at any time; the game rewrites side files in place | `journal` |
| The `Tracker`'s state sits behind one lock; a snapshot is a copy. The same lock guards the adapter's read position, because the `Tracker` is its only caller. | Tool calls can arrive together | `commander` |
| A call that waits for that lock gives up at its deadline | The process must be able to exit. The lock is one a waiter can leave, which needs no goroutine. | `commander` |
| The tables load once, at first use, behind a once-guard | No work at start; safe for calls that arrive together | `gamedata` |
| The walk back and every wait honour the call's deadline of 45 seconds | The process must be able to exit | `commander`, `journal` |
| A wait on a side file is at most half a second in all | A tool call must stay quick | `journal` |
| `--journal-dir` must be an absolute path | Claude Desktop starts servers in `C:\Windows\System32` | `config` |
| The tool list is still static: twenty tools when milestone 2 is done | Prompt caching | `app` |
| The server instructions stay under 3,000 characters and name every tool's kind of question | A test holds both, as it does today at 2,000 | `app` |

## 10. Privacy

- **What leaves the PC.** A state tool's answer goes to the model, so to the model's provider, and stays in the conversation. That includes the commander's name and ship names and idents (decision 2 of "two decisions before the plan"). Each tool's description says which of them it returns.
- **What never leaves.** The account id; chat, friends and wing lines, which are never decoded; any raw line; and the path of the journal folder.
- **What goes to Spansh.** Only the name of the player's current system, and only when a search is asked to start from it.
- **The log** holds counts and durations, never a journal value and never the account id.
- **The repo.** No commander name, account id, ship name, ident, visited system or real journal line enters code, fixtures, docs, commit messages or pull requests. Fixtures are written by hand with made-up names, and fuzz seeds come from those fixtures only.
- **The guard** (decision 3). A test in `livecheck`, built in cycle 11 and run in every cycle's Validation:
  - It reads the personal values straight from the raw lines of the real journals, by their keys: the commander's name, the account id, and every ship name and ident, those of stored ships included.
  - It searches every file of the working tree that git does not ignore, untracked ones included, and the messages of the branch's commits.
  - A match is a whole word, in any case. A value under three characters is too short to search for; the guard reports how many there were.
  - It first blanks the repository's own address and module path wherever they appear. A value that happens to occur inside them is already public there.
  - It reports the file and line, never the value. An agent cannot see what matched, so a hit stops the cycle for the owner.
  - It cannot cover system and station names, because well-known systems are legitimate fixture names. For those the written rule stands.
- **Live tests print counts only,** and this is built, not promised (section 11): a live run of a state tool never prints an answer or any part of one. One exception, decided on 2026-12-05 (`docs/decisions.md`): a check that finds a game code its table lacks may print that code, and nothing else of its line.
- **After the run,** Claude runs the same search over the title, text and comments of every pull request the run wrote, before reporting the run as clean.

## 11. Test strategy

As in milestone 1, the tests and each cycle's Validation section are the gate. Seven levels; the first four run in the default test run and touch neither the network nor the real journals.

| Level | What runs | What it proves |
|---|---|---|
| 1. Unit | The rules of section 5.4 as events applied to a state, with no file. The planner's arithmetic. The tables' integrity. File ordering, the line splitter, each decoder; decoders are also fuzzed. | Each rule alone. Malformed input gives an error or a counted drop, never a panic. |
| 2. Adapter with hand-built folders | `journal`, and from cycle 12 the `Tracker` on top of it, against folders that `journaltest` writes, including while the reader runs. | Every row of section 5.2. The reader behaves as the test with the game running requires. |
| 3. In-process end to end | The real server from `app`, a real MCP client, a hand-built folder. **Each of the owner's questions is a named scenario,** with exact expected values, because the folder is ours. Each tool's schema against a golden file. Each tool's largest answer against the budget. Both protocol revisions. | The wiring, the contracts, the wording of answers, errors and warnings |
| 4. Process smoke | The program as a child process over real stdio, with `--journal-dir`. | A state tool works in the real program. The server starts, lists its tools and answers when the folder does not exist, which shows nothing is read at start. The folder is byte for byte the same afterwards. |
| 5. Live read | In `livecheck`: the reader over the real journal folder of the build PC. | Today's journals still fit our decoders: no line of a kind we read is dropped; every symbol is in its table. |
| 6. Live replay and live end to end | In `livecheck`: the replays of the table below. In `cmd/elite-mcp`: the built `.exe` against the real folder, running the owner's state questions and checking what is true of any correct answer. | The rules are right for real play, not only for the cases we thought of |
| 7. Acceptance | The blind test of the tool descriptions, then the owner's check against the game's screens. | The model picks the right tool; the answers match the game |

**What each replay compares.** The comparison is fixed here, so that an agent can neither be stopped by a field no rule could know, nor pass by leaving one out.

| Replay | Compared | Not compared, and why |
|---|---|---|
| Materials: each login's list from the one before it | The count of every material, exactly | For a commander with a Powerplay line since the list before, a count the list holds above the count held, because the game writes no journal line for the materials of a Powerplay rank reward. It is counted and reported, as `unlogged_gain_lists` and `unlogged_gains`, and the list still matches; a count below the one held, or a material held above zero that the list does not name, still fails. The state says whether such a line came, and the replay never works it out from the lines itself. The owner's change to this table, 2026-12-06 (cycle 23, `docs/decisions.md`, "The materials replay and a gain the game does not log"); no other replay changes, and no agent may widen it. |
| Loadout: each loadout the game writes against the one we hold for that ship | For each slot: the module's code; its blueprint, grade, progress and experimental effect; each modified value | Health, ammunition, on or off and priority, which no line reports between loadouts. The ship's own figures (masses, jump range, capacities, rebuy), which the server does not recompute. |
| Stored modules: each list from the one before it | The list as a whole, whatever its order: each module's code, where it is or that it is in transit, and its blueprint, grade and progress | The storage slot, which a module stored since the last list does not have. The transfer cost and time, which depend on where the list was written. Whether a module is hot: the game's update 4.5.0.0 did away with hot modules and writes the key nowhere, so the server no longer reads it (cycle 27, `docs/decisions.md`, "The journal of the new build: what changes"). |
| Recipes: each roll's ingredients | Against the table's recipe for its blueprint and grade | Rolls of a grade the table has no agreed recipe for |
| Rolls: each roll's rise in progress | Against 1 / (5 − rank + grade), with the rank at the time of the roll | Rolls that left the progress unchanged: an effect, or a finished grade |

- **A value we hold as "not known" is not a case.** The rules that make a value "not known" are named in the cycle's plan. An agent may not add one to make a replay pass.
- **Each replay reports three numbers:** cases, matches, and cases set aside by a named rule; the materials replay also reports its unlogged gains. It passes only when every case matches. It fails when it finds no case at all, because then it has proved nothing; the build PC holds cases of all five.

Rules throughout:

- **Fixtures are written by hand.** No real line enters the repo. A fixture uses CR LF, as the game does.
- **`journaltest` is the one way a test gets a journal folder,** at levels 2, 3 and 4, so the levels cannot disagree about what the game writes. The scenarios' folders are written with it once and stored as files.
- **No test waits real time.** The side-file retry and every age are driven by values the test hands in, in Go code and never by a flag.
- **Levels 5 and 6 are behind a flag** and are skipped on a PC with no journals.
- **A live run of a state tool never prints an answer.** The search tools' live test logs an answer with no rows whole, and its checks put values into their messages; that is right for public Spansh data and wrong here. So state scenarios do not run through it. Their live test logs the scenario's id, how long the call took, and pass or fail. On a failure it names the check and the field. This is proved: a test runs every live check against a hand-built answer in which every value is a marker, makes each check fail, and asserts that no marker appears in what would be printed.
- **A search that starts from the current system is run live with a hand-built journal folder,** never the real one, so the owner's location is neither printed nor sent to Spansh by a test.
- **The live tests pass while the game is running.** The owner may play during a run, so the folder can grow while a test reads it. A live test takes one reading of the folder and checks that reading against itself; it never compares two readings taken at different times. A snapshot with no later snapshot yet is simply not a case.
- **A replay mismatch is a bug in our rules until shown otherwise.** An agent may fix it only by changing a rule, with a hand-built fixture that shows the case. It may never change what a replay compares. A mismatch it cannot explain stops the cycle for the owner, with counts only.
- **A live test that fails because the folder is missing stops the cycle.** It is an environment failure, not a reason to change code.
- **Start-up time and reading speed are measured and reported, not asserted.**
- **A level 4 or level 6 test always ends its child process.**

### 11.1 What every cycle's Validation section contains

The list of `docs/plan.md`, section 7.1, with the state side's steps. A numbered list and nothing else, each step a command and the outcome to observe.

1. The four gate commands.
2. The build for macOS: `go build` and `go vet` with the target set to macOS.
3. The cycle's tests, each by name, each with its own `PASS` line.
4. Coverage: a floor of 85% for `commander`, `journal`, `gamedata`, `engineering`, `statetools` and `match`.
5. The owner's questions for the cycle's tools, each as a named scenario at level 3.
6. Every row of sections 5.2 and 5.4 that the cycle implements, each by the name of its test.
7. Fuzzing, for a fixed short time, of each decoder the cycle adds, with the `fuzz: elapsed:` lines required.
8. The real `.exe`: built into a scratch folder, run with `--version`, then driven by the level 4 suite.
9. Live read, live replay and live end to end against the real folder, each with its count line required.
10. The cross-check of each table the cycle adds. This step uses the network.
11. The privacy guard, over the working tree and the branch's commit messages.
12. Clean-up: no server process left running, shown by `tasklist`. The SDK still at v1.9.0.

Not covered, stated plainly:

- **The model's own choices,** until the blind test and the owner's check.
- **Data races.** No race detector on this PC. No goroutines, and each piece of shared state behind one guard.
- **A second commander, the Legacy galaxy, a continued file and a relocated Saved Games folder.** None exists on the build PC. They are tested with hand-built folders only.
- **Anything the owner's journals do not hold,** such as a material contributed to an engineer or a roll of a 2026 blueprint. The live levels cannot reach them.

## 12. Cycles and the run

One unattended run of ten cycles, with the owner's check at the end (decision 1). Cycle numbers continue from milestone 1, whose last was 10. One cycle is one plan file and one pull request into the feature branch; the standing pull request into `main` is merged by the owner with a merge commit.

| # | Cycle | Adds | Done when | Promote |
|---|---|---|---|---|
| 11 | Journal reading | `journal`, `journaltest`, `commander`'s contract (the source interface in its final form, the event types for sessions and location, typed errors), `--journal-dir`, `match` moved out of `search`, `livecheck` with the live read and the privacy guard | Levels 1 and 2 pass for every row of section 5.2, against the adapter. Level 5 reads the real folder with no dropped line. The guard passes. | No: nothing is reachable from a client yet |
| 12 | Commander core and `commander_status` | The `Tracker`: needs, the walk back, the replay, the lock. The rules of "Sessions, commanders and place", and the ship's identity. `gamedata`, with the normal form and the vessels that are not ships. Credits and legal state from `Status.json`. `statetools` with the envelope. Counts in the log line. The form of a state scenario and its live test that prints no answer. The search descriptions' shared sentence, reworded. | Levels 1 to 6 pass for the tool, with the state-side proofs of section 5.2 | Yes: the first state tool |
| 13 | Ship, power and route | The module, power plant and star class tables, which set the pattern of a table; `LICENSE` and `NOTICE`; the loadout's modules and their patching; `ModulesInfo.json` and `NavRoute.json`; `ship_loadout`, `plotted_route` | Levels 1 to 6 pass, with the loadout replay and the table cross-checks | Yes |
| 14 | Materials and cargo | The materials table; the material events and the clamp; `Cargo.json`; `materials`, `ship_cargo` | Levels 1 to 6 pass, with the materials replay and the table cross-check | Yes |
| 15 | Engineers | The engineer tables; engineer progress as the login list and the three shapes of a single line; `engineers` | Levels 1 to 6 pass, with the table cross-check | Yes |
| 16 | The engineering plan | The blueprint and effect tables; `engineering`; `engineering_plan` | Levels 1 to 6 pass, with the recipe and roll replays and the table cross-check | Yes |
| 17 | Material trader | The trader's rates in `engineering`; `material_trade` | Levels 1 to 6 pass | Yes |
| 18 | Missions, ranks and vouchers | The mission rules; ranks and promotions; the voucher ledger; `missions`, `commander_ranks`, `unclaimed_vouchers` | Levels 1 to 6 pass | Yes |
| 19 | Fleet | Stored ships and stored modules; `stored_ships`, `stored_modules` | Levels 1 to 6 pass, with the stored-module replay | Yes |
| 20 | Searches from the current system | Section 8 | Levels 1 to 6 of milestone 1 pass for each search tool, and for `system_distance`, with and without a system named | Yes |

### What crosses a cycle boundary

Every plan is written before any of this code exists, so each plan pins what a later cycle relies on, and leaves the rest to its own cycle.

| From | To | What the later cycle relies on |
|---|---|---|
| 11 | 12 on | The source interface. `journaltest`. The decode table, which later cycles add rows to. The typed folder errors. `livecheck` and the guard. |
| 12 | 13 to 19 | The `Tracker`: how a question names what it needs, as a list of needs that later cycles add to, each with its own pure test of "found"; how a part is added to the state and to a snapshot; the envelope; the form of a state scenario and of its live test. `gamedata` and the normal form. |
| 12 | 20 | The current system: its name, when the player was last seen there, and whether it is known. |
| 13 | 14 to 16 | The pattern of a table: its data file, its manifest entry, its integrity test and its cross-check. |
| 13 | 15, 16, 19 | The module table. A slot's module and its engineering, as patched. The module lines already decoded. |
| 14 | 16, 17 | The player's holdings by material, with caps. The materials table with its trader groups. |
| 15 | 16 | The player's rank with each engineer, now and at the time of a past roll. Who offers what, to which grade. |
| 16 | 17 | The form of a plan entry, so that a trade can leave a plan's needs alone. |

So cycles 14, 15, 18 and 19 rest only on cycles 11 to 13; 16 rests on 14 and 15; 17 on 16; 20 on 12.

### After the run

1. The as-built plans of cycles 1 to 20 are copied to `docs/plans/`. Those of cycles 1 to 10 are still owed.
2. Claude runs the guard's search over every pull request the run wrote (section 10).
3. **Blind test, by Claude.** A fresh agent is given only the server's tool list and the owner's questions, for all twenty tools, and writes the call it would make for each. The calls are run against the built server and checked with the scenarios' own assertions.
4. **The owner's check,** while playing: the search questions, and each state tool against the game's own screens.
5. **Tuning.** What the two checks find becomes one more cycle, planned afterwards. It also takes the three items milestone 1 already owes (`docs/decisions.md`, "The additions are built").

This is also milestone 1's wrap-up, which was never run: its blind test, its owner's check and its tuning cycle happen here, once, for both milestones.

Notes on the order:

- **What one run costs, and what pays for it.** All ten plans are written before any of this code exists, and the owner sees no tool until the end. So the contracts above are pinned; the run's reconciler settles drift between a plan and the code before it, as it did 14 times in milestone 1; and every cycle's Validation follows the full list of section 11.1.
- **No copy of the server may run on the PC during the run,** because a Validation step fails on any running `elite-mcp.exe`. The owner can play the game: the live tests only read.
- **Engineering comes before missions, ranks and the fleet,** as approved. Searches from the current system come last, as in the approved outline.
- **Cycle 11 and cycle 12 are the largest.** Cycle 11 carries all of the file handling; cycle 12 carries the `Tracker`. They are kept apart so that the file handling is proven on its own before any rule of state depends on it.
- **Every cycle updates the docs it makes untrue:** `docs/features.md`, `docs/acceptance-questions.md`, the package layout in `CLAUDE.md`, the README and the server instructions.

## 13. The owner's questions

Drafted by Claude and approved with the plan, as drafted. Each becomes a scenario with a hand-built journal folder. They are moved into `docs/acceptance-questions.md` by the cycle that builds the tool, as the star questions were. A state question's id has two letters, which cycle 12 teaches the test that reads that file. Engineer, material and blueprint names are the game's own.

| Id | Tool | Question | Cycle |
|---|---|---|---|
| CS1 | `commander_status` | Where am I right now, and am I docked? | 12 |
| CS2 | `commander_status` | How many credits do I have? | 12 |
| CS3 | `commander_status` | What ship am I flying? | 12 |
| SL1 | `ship_loadout` | What engineering does my frame shift drive have, and how far through its grade is it? | 13 |
| SL2 | `ship_loadout` | Which of my modules are not engineered yet? | 13 |
| SL3 | `ship_loadout` | How much power do my modules draw, against what my power plant gives? | 13 |
| SL4 | `ship_loadout` | What is my ship's jump range? | 13 |
| PR1 | `plotted_route` | How many jumps are left on my plotted route, and which stars on it can I scoop fuel from? | 13 |
| MA1 | `materials` | How much Arsenic do I have, and how much more can I hold? | 14 |
| MA2 | `materials` | Which of my materials are at their cap? | 14 |
| MA3 | `materials` | Which grade 5 encoded materials do I have? | 14 |
| CG1 | `ship_cargo` | What is in my cargo hold, and how much room is left? | 14 |
| CG2 | `ship_cargo` | Is any of my cargo stolen, and am I wanted? | 14 |
| EN1 | `engineers` | Which engineers have I unlocked, and at what rank? | 15 |
| EN2 | `engineers` | How far am I from rank 5 with Felicity Farseer? | 15 |
| EN3 | `engineers` | Where is The Dweller, and how do I unlock them? | 15 |
| EP1 | `engineering_plan` | What am I missing to take my frame shift drive to grade 5 Increased Range with Mass Manager? | 16 |
| EP2 | `engineering_plan` | I want grade 5 Dirty Drive Tuning with Drag Drives on my thrusters and grade 5 Overcharged on my power plant. What do I need in all, and how many rolls? | 16 |
| TR1 | `material_trade` | I need 10 more Datamined Wake Exceptions. What is the cheapest trade from what I hold? | 17 |
| MI1 | `missions` | Which missions do I have, where do they send me, and which expires first? | 18 |
| RK1 | `commander_ranks` | What are my ranks, and how far am I to the next combat rank? | 18 |
| UV1 | `unclaimed_vouchers` | How much do I have in unclaimed bounties and combat bonds, and with which factions? | 18 |
| SS1 | `stored_ships` | Where are my ships stored? | 19 |
| SM1 | `stored_modules` | Do I have a 5A frame shift drive in storage, and where? | 19 |
| S6 | `find_stations` | Where is the nearest raw material trader with a large landing pad? | 20 |
| D3 | `system_distance` | How far is Colonia from where I am? | 20 |

S6 and D3 name no system of the player's: that is what they exercise.

## 14. Not in milestone 2

- **The fleet carrier** (decision 2). The account has none, so no carrier line has ever been seen, and the game writes no snapshot of a carrier's cargo at all. It is built when there is a real line to build against.
- **On-foot inventory, suits and hand weapons.** `ShipLocker.json` and `Backpack.json` are not read. The 13 on-foot engineers are listed with their progress; their upgrades are not planned.
- **Powerplay, reputation, squadron, statistics, passengers.** In the files, in no plan (`docs/features.md`).
- **The market, outfitting and shipyard files of the station docked at; scanned bodies; unsold exploration data.**
- **Synthesis and technology broker recipes.**
- **A laden jump range,** or any figure of a ship build the game does not state itself. No module figures are bundled but stock power.
- **A table of ship types.** A ship's type is shown as the journal names it.
- **Marking a stored ship as bought pre-built.** The line that redeems one is read only so that the ship is put in storage correctly.
- **A background index, a cache on disk, a file watcher.** Decided against on 2026-12-05.
- **A default journal folder on any system but Windows.**

## 15. Risks

| Risk | What limits it |
|---|---|
| A rule of state is wrong in a way no hand-built fixture shows | The replays run against the real journals in every cycle's Validation. The game's own next snapshot is the judge. |
| A table has a wrong row | Four checks (section 6). Unsure rows are marked and say so in every answer. |
| An agent copies a real journal value into the repo while fixing a live test | Live tests print no value. The guard fails the cycle and covers commit messages. Claude searches the pull requests after the run. The rule is in `CLAUDE.md` and in the run's notes. |
| The game writes something the build PC's journals do not hold (a second commander, a 2026 blueprint roll) | Tested with hand-built folders from the manual's shapes; each is listed in section 16. An unknown event or field is ignored, never a failure. |
| A game update changes a line's shape | Level 5 shows it in the next Validation. A line that no longer decodes is counted and reported, and the rest of the answer stands. |
| The 2026 blueprints are filed under names that never match the journal | Accepted by the owner (decision 4 of the tables). Every answer about them carries the warning. The first real line corrects the names. |
| A tool's shape or wording is wrong and is only found after all thirteen are built (one run, check at the end) | The owner's questions run as scenarios in every tool's cycle, also against the real journals. The blind test runs before the owner's check. Tool shapes live in one package, so a tuning cycle touches `statetools` only. |
| A plan written before the code it builds on does not fit that code | The contracts of section 12 are pinned. The run's reconciler settles the rest, or stops for the owner when a drift is too large. |
| The walk back is slow on a much larger history | A question reaches only as far as it needs, the cap is 180 days, and the walk honours the call's deadline. Speed is reported by level 5. |
| A reader disturbs the game | Every file is opened sharing read and write, read once and closed. The test with the game running read every 50 ms for over an hour with no effect the owner noticed. |
| No race detector on this PC | No goroutines; each piece of shared state behind one guard, used the same way as the two that exist. |

## 16. Still not known

None of these blocks the plan. Each row says how the design avoids relying on the answer.

| Not known | How the plan avoids relying on it |
|---|---|
| Whether a line can be read in two parts | The read position only moves to a line end. |
| The exact mark at which the next grade unlocks | The plan shows the full path, with a note. |
| How fast a player's rank with an engineer rises | The plan says the rank must rise, and gives no count for it. |
| The journal's name for a 2026 blueprint, and whether its rolls follow the formula | Marked unsure; the warning says so. |
| What `EngineerContribution` says for materials | The rule looks for the material field, not the type's spelling. |
| Why every module sale on the build PC records a price of 0 | No tool reports a sale price. |
| What `Cargo.json` shows for the ship while the player drives the SRV | A file that names the SRV is never shown as the ship's hold. |
| Whether a reader that refuses write sharing disturbs the game | No reader of ours refuses it. |
| A second commander, the Legacy galaxy, a carrier, Powerplay | Hand-built tests for the first two; the last two are out of scope. |
| The recipes of Dazzle Shell and Drag Munitions; about 20 engineer and grade pairs; the caps of the ten Thargoid-war materials | Marked unsure. |

## 17. After approval

1. Done: the owner's decisions and the approval are recorded in `docs/decisions.md`, and this plan follows them.
2. The per-cycle plans are written in `plans/`, ten files, each with the Validation list of section 11.1 and the contracts of section 12.
3. An independent review of the plan set, as before each earlier run.
4. The docs the plans cite are committed and pushed to the feature branch, and the run is launched on the owner's word.

## 18. What the review changed

One Opus agent at xhigh effort read the first draft against the decisions, the research and the code, on 2026-12-05. Its findings were each checked before being acted on; those about the code were confirmed in the code. Its verdict: the architecture holds and follows the decisions; four findings had to be fixed before the owner's review, and one of them needed the owner.

- **A table was missing, and only the owner could add it.** The journal names a module by a code alone, so three tools and the planner needed module names. The owner approved a names-only table (decision 4).
- **The replays had no fixed comparison.** A game-written loadout holds fields no line reports, so "equal" could never hold, and the rule against narrowing a comparison would have stopped the cycle. Section 11 now says what each replay compares.
- **"Counts only" was a promise, not a mechanism.** The search tools' live test prints an answer with no rows whole, and state answers have no rows. State scenarios now have their own live test, proved to print no value. The guard now also covers commit messages and untracked files, is built in cycle 11 before the first live read, and reads names from raw lines so stored ships are covered from the start. Claude searches the pull requests after the run.
- **The guard was not defined closely enough to build.** It now says what a match is, what it searches, and what happens on a hit. It blanks the repository's own address before it searches, because a value that coincided with any part of that address would otherwise match in every import line.
- **The import rules could not be added as written,** and four kinds of test had no package allowed to hold them. Section 3.5 now says each cycle adds its own row, and `livecheck` is the home of the checks that need the build PC or the network.
- **Cycle order.** A question about jump range sat one cycle before the loadout is read; `gamedata` was needed one cycle before it was created; the claim that the later cycles were independent was wrong. Section 12 now pins what crosses each boundary.
- **Search descriptions would have been false for eight cycles.** They say the server does not know where the player is. Cycle 12 now rewords them.
- **Rules corrected:** how far "where am I?" walks during a login; which commander an event belongs to in a continued file; the game's state while it starts; when power draw is stale; jumps left on a route; what a transfer price is quoted to; a grade above the player's rank.
- **Rows added to section 5.4:** an on-foot login in a station, a carrier jump, a taxi or fighter login, promotions, and the full set of stored-module rules.
- **Smaller points:** the source interface returns a batch for each file; a field can be absent without the line being dropped; a folder error does not show the path; a wait for the lock honours the deadline; the macOS build is checked; eleven materials are unsure, not ten.
