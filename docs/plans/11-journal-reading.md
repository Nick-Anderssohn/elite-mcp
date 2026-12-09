# Cycle 11: Journal reading

**Promote:** no — this cycle adds no tool, so nothing new is reachable from a client; cycle 12 carries it.

## Goal

The server can read the game's journal folder correctly while the game is running: find the folder, put the files in order, read what is new up to the last whole line, hand over older files one at a time, read a side file with a retry, and turn raw lines into events in our own vocabulary. All of it is proven against hand-built folders and against the real journals of the build PC.

No rule of the player's state is built here. This cycle is the file handling alone, so that it is proven before anything depends on it. It also builds the two things every later cycle of this run leans on: the helper that writes a journal folder for a test, and the privacy guard.

## Read first

- `CLAUDE.md`: the package layout, the shell rules and the project rules.
- `docs/plan-milestone-2.md`: sections 3 (architecture), 5.1 and 5.2 (how state is built; reading the files), 9 (runtime rules), 10 (privacy) and 11 (test strategy). Section 5.2 is the heart of this cycle.
- `docs/research/live-game-test.md`, sections 1 and 2: what the game was seen to do to its files.
- `docs/research/journal-files.md`, sections 2 and 7: file names, line format, the side files, the pitfalls.
- `docs/research/ed-mcp-journal-handling.md`, sections 1 to 3: how the reference project finds and reads the files, and what went wrong there. `pilotso11/ed-mcp` is a reference only. Copy no code and no fixture from it.
- The code this cycle touches: `internal/search/match.go` and `types.go` (the matcher and its limit), `internal/config/config.go`, `internal/archtest/rules_test.go`, `internal/spansh/spanshtest` (the model for a test-support package), `cmd/elite-mcp/process_test.go`.

## Builds on

Everything merged through cycle 10: seven tools, twenty-four questions in `docs/acceptance-questions.md`. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What changes

| Path | What it is |
|---|---|
| `internal/match` | New. The name matcher, moved out of `search` with its limit on suggestions. No change of behaviour. |
| `internal/search` | Uses `match`. Its own copy of the matcher is deleted. Nothing else changes. |
| `internal/commander` | New. In this cycle only its contract: the events for sessions and location, the `Source` interface, the batch and side-file types, the typed folder error. No state and no rules yet. |
| `internal/journal` | New. The adapter for the game's files. Implements `commander.Source`. |
| `internal/journal/journaltest` | New. Builds a journal folder by hand for a test. Test files only. |
| `internal/livecheck` | New. Test files only. The live read of the real journal folder, and the privacy guard. |
| `internal/config` | A flag `--journal-dir`. |
| `internal/archtest` | New rows (below). |
| `cmd/elite-mcp` | Tests only: the new flag. |
| `go.mod` | `golang.org/x/sys` becomes a direct dependency, at the version already in the module graph. |
| `CLAUDE.md` | The package layout gains the five new packages. The commands section gains the two `livecheck` commands. The line for `internal/search` no longer says it owns name matching. |

`internal/app`, `internal/toolkit`, `internal/searchtools` and `internal/scenarios` do not change. Nothing is wired to the server yet: `app` ignores the new flag until cycle 12.

## Contracts

Later cycles are written against this section, so keep its names and shapes where you can. Where the code or the real files show one to be wrong or awkward, change it, and say what changed and why in the pull request description. Before each later cycle a reconciler compares that cycle's plan with the merged code, so a justified change here does not break the run.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/match`

```go
// MaxSuggestions is the most names Match offers when nothing matches.
const MaxSuggestions = 5

// Match finds given among candidates, ignoring case, spaces and punctuation.
func Match(given string, candidates []string) (match string, ok bool, suggestions []string)
```

- The code, its doc comment, `TestMatch` and `FuzzMatch` move from `search` unchanged.
- `search.MaxSuggestions` stays as a name, defined as `match.MaxSuggestions`, because `searchtools` and the tests of `app` read it and their import rows do not change. `search.Match` is deleted; `search` calls `match.Match`. Two other tests of `search` call it today, in `market_test.go` (`TestExactNameBeatsLongerName`) and `ships_modules_test.go`; they switch to `match.Match` and assert what they did.
- `match` imports nothing of the project.

### `internal/commander`: what the files hand over

```go
// Event is one thing the game reported, in this package's vocabulary.
type Event interface{ When() time.Time }

// Source is what commander needs from the game's files. journal implements it.
type Source interface {
    // Newer returns what was written since the last call, as one batch for
    // each file touched, oldest first. The first call returns the newest
    // file from its start.
    Newer(ctx context.Context) ([]Batch, error)
    // Older returns the batch of the file before the oldest one handed over
    // so far. ok is false when there is none.
    Older(ctx context.Context) (b Batch, ok bool, err error)
    // Status returns Status.json.
    Status(ctx context.Context) (SideFile[Status], error)
}

// Batch is the events of one journal file, or of the part of it just read.
type Batch struct {
    File       FileRef // equal for two batches of one file
    Header     Header  // the file's first line; Known is false until it has been read
    Events     []Event // in file order
    Lines      int     // lines read, decoded or not
    Dropped    int     // lines that could not be decoded
    Unreadable bool    // the file could not be opened or read; Events is empty
}

type FileRef struct {
    NameTime time.Time // the time in the file's name; compare it only with another NameTime
    Part     int       // the part number in the file's name
}

type Header struct {
    Known       bool
    Started     time.Time // the first line's own timestamp, in UTC
    GameVersion string
    Part        int
}

type SideState int // SidePresent, SideAbsent, SideNotReady

// SideFile is one side file as read: its state, its own timestamp, its value.
type SideFile[T any] struct {
    State SideState
    At    time.Time
    Value T
}

// Status is the part of Status.json the server uses.
type Status struct {
    Balance       int64
    HasBalance    bool
    LegalState    string
    HasLegalState bool
}
```

- **After this cycle the interface gains one method for each further side file, in the cycle that first reads it, and nothing else.** A later cycle does not change `Newer`, `Older` or `Batch`.
- `Newer` returns several batches when the game was restarted between two calls: the rest of the old file, then the new one.
- A `Batch` never holds a raw line or any part of one. <!-- PROTECTED -->

The typed folder error, which `statetools` words in cycle 12:

```go
type FolderProblem int // FolderNotGiven, FolderMissing, FolderNotAFolder, FolderUnreadable, FolderEmpty, FolderIsSettings

// FolderError says what is wrong with the journal folder. Path is for the
// log only: it holds the Windows account name.
type FolderError struct {
    Problem FolderProblem
    Path    string
    Cause   error
}
```

- `FolderEmpty` is a folder with no journal file in it. `FolderIsSettings` is the game's settings folder of the same name, recognised by its `Options` subfolder. `FolderNotGiven` is a system other than Windows with no `--journal-dir`.
- `FolderError.Error()` names the problem and never the path.

### `internal/commander`: the events of this cycle

One raw line can become several events. Names are indicative. The fields listed are the only ones kept.

| Journal line | Event | Fields kept |
|---|---|---|
| `Commander` | `Login` | account id (`FID`), commander name (`Name`) |
| `LoadGame` | `GameLoaded` | account id, commander name (`Commander`), vessel code (`Ship`), its display name when given (`Ship_Localised`), `ShipID`, `ShipName`, `ShipIdent`, `Credits`, `Loan`, `StartLanded` |
| `Location` | `Located` | `StarSystem`, `SystemAddress`, `Body`, `BodyType`, `Docked`, `StationName`, `StationType`, `MarketID`, `OnFoot`, `InSRV`, `Taxi`, `Multicrew` |
| `FSDJump` | `Jumped` | `StarSystem`, `SystemAddress`, `Body`, `BodyType`, `Taxi`, `Multicrew` |
| `CarrierJump` | `CarrierJumped` | `StarSystem`, `SystemAddress`, `Body`, `BodyType`, `Docked`, `StationName`, `StationType`, `MarketID` |
| `Docked` | `Docked` | `StarSystem`, `SystemAddress`, `StationName`, `StationType`, `MarketID`, `Taxi`, `Multicrew` |
| `Undocked` | `Undocked` | `StationName`, `MarketID` |
| `SupercruiseEntry` | `SupercruiseEntered` | `StarSystem`, `SystemAddress` |
| `SupercruiseExit` | `SupercruiseLeft` | `StarSystem`, `SystemAddress`, `Body`, `BodyType` |
| `ApproachBody`, `LeaveBody` | `BodyApproached`, `BodyLeft` | `StarSystem`, `SystemAddress`, `Body` |
| `Touchdown`, `Liftoff` | `TouchedDown`, `LiftedOff` | `Body`, `PlayerControlled`, `OnStation`, `OnPlanet` |
| `Embark`, `Disembark` | `Boarded`, `Disembarked` | `SRV`, `Taxi`, `Multicrew`, `OnStation`, `OnPlanet`, `StarSystem`, `SystemAddress`, `Body`, `StationName`, `StationType`, `MarketID` |
| `Died` | `Died` | the time only |
| `Resurrect` | `Resurrected` | the time only |
| `Shutdown` | `GameClosed` | the time only |
| `Missions` | `LoginListsArrived` | the time only; cycle 18 reads the lists |

- Every event carries the line's timestamp.
- Ids (`SystemAddress`, `MarketID`, `ShipID`) are typed 64-bit integers.
- A field marked optional in the game's files is a field that can be "not given". `StationName` on a `Location`, `ShipName` on a `LoadGame`, `Body` on a `Liftoff`: none may be required.
- The other fields of these lines are not read. In particular the faction lists, `KillerName` of `Died`, and anything that names another player are never decoded.

### `internal/journal`

```go
type Options struct {
    Dir  string // the journal folder; empty means the default folder
    Wait func(ctx context.Context, d time.Duration) error // nil means wait on the real clock
}

func New(opts Options) *Reader // *Reader implements commander.Source

// DefaultDir returns the folder used when Options.Dir is empty.
func DefaultDir() (string, error)
```

The rules. Each is a row of `docs/plan-milestone-2.md`, section 5.2, and each has a test named in the acceptance criteria.

- **The server never creates, changes or deletes anything in the journal folder.** <!-- PROTECTED -->
- **No handle on a game file outlives the read that opened it.** Open with the standard library, read, close.
- **Nothing is read and no folder is looked for before the first call of a `Source` method.** `New` touches no file.
- **The read position moves only to the last line end.** What follows it is read again next time. A line split across two writes is handed over exactly once.
- **A folder listing is used to find files, never to decide whether to read one.** The size and time in a listing can be stale while the game holds the file open.
- **An empty newest file gives an empty batch,** with `Header.Known` false. It is a normal state: the game is starting.
- **Only `Journal.` files are journal files.** `JournalBeta.` and `JournalAlpha.` files, and every other file, are not listed.
- **Order.** Both name formats are read: `Journal.2026-12-01T233654.01.log` and the older `Journal.261201233654.01.log`. Files are ordered by the time in the name, then the part number. Two files whose name times are less than an hour apart are ordered by the timestamp of their first line, which is in UTC; a file with no first line yet keeps its place by name.
- **A continued part** (part number above 1) is an ordinary batch.
- **Line ends and marks.** CR LF and LF are both line ends. A byte-order mark at the start of a file is stripped.
- **A line that does not parse, or a file that does not open, is counted and skipped.** The line's content is never kept, logged or put in an error.
- **A line is decoded only when its event has a decoder.** The event's name is read first, cheaply; every other line is skipped without being parsed. This is also how chat, friends and wing lines stay out: they have no decoder, and none may be added. <!-- PROTECTED -->
- **One table maps an event name to its decoder.** Later cycles add rows to it and change nothing else in the reader.
- **A decoder requires only the fields a rule cannot work without.** An absent optional field is "not given", never a reason to drop the line.
- **Ids are decoded into typed 64-bit fields,** never through a float and never into `any` or a map.
- **One routine reads a side file,** for every side file: open, read whole, close at once. An absent file is `SideAbsent`. An empty or unparsable file is "not ready": wait 50 ms and try again, at most ten times in all, then return `SideNotReady`, which is not an error. Every wait goes through `Options.Wait` and ends when the context ends.
- **The folder.** `Options.Dir` when given. Otherwise the Windows Saved Games folder, asked from Windows itself (`golang.org/x/sys/windows`, the known folder `FOLDERID_SavedGames`), plus `Frontier Developments\Elite Dangerous`. That call is in a file built for Windows only; on any other system an empty `Dir` is `FolderNotGiven`.
- **Folder problems** are the `commander.FolderError` values above, returned by the first call that needs the folder.
- The folder listing goes through one small seam inside the package, so a test can hand in a listing that reports a wrong size.

`Status.json` decoding: `Balance` and `LegalState` are each kept only when the file holds them, with the file's own `timestamp`. A file that holds only `timestamp`, `event` and `Flags` (what the game writes when it closes) is `SidePresent` with neither. `Flags` and `Flags2` are not kept: `docs/plan-milestone-2.md`, section 5.4, says why.

### `internal/journal/journaltest`

It is the one way a test gets a journal folder, at every level, in this cycle and in every later one. It imports nothing of the project.

- It makes a folder in the test's temporary directory and writes into it as the game does: journal files under either name format, lines ending in CR LF, and side files.
- **It keeps a journal file open for writing while the test reads it,** as the game does, until the test closes it.
- It can: append a line; write a line in two parts, with a read between them; start a new file that is empty at first; write a file's first bytes as a byte-order mark; write a line that is not JSON.
- For a side file it can: write it whole; empty it; write half of it; remove it; and rewrite it in place while a reader holds nothing open.
- **It has one builder for each kind of line the code decodes,** which writes the line with the game's own key names and takes only the values a test cares about. Later cycles add builders for the lines they decode. The key names of this cycle's lines are in the table above; a builder also writes two or three keys the decoder does not read, so that unknown keys are exercised.
- **Every name and value it writes by default is made up.** Commander `Test Pilot`, account id `F0000001`, ship name `Made Up`, ident `TP-01`. System and station names in a fixture are well-known public ones (Sol, Abraham Lincoln) or made up.

### `internal/config`

`Config.JournalDir`, from `--journal-dir`. **The flag's name is written once, here, and exported** (for example `config.JournalDirFlag`). `app` hands it to every tool package that names the flag in a text; cycles 12 and 20 do that. No other code outside tests types it. A test file that may not import `config` writes the name for itself. Empty by default. A value that is not an absolute path is an error that names the flag: Claude Desktop starts a server in `C:\Windows\System32`, so a relative path would point there. The folder is not looked at when the flag is read.

### `internal/livecheck`

Test files only, like `archtest`: a `doc.go` and `_test.go` files. Nothing imports it.

- **Every test that reads the real journal folder runs only with the test flag `-journal`,** and every test that uses the network only with `-network`. Without its flag such a test reports as skipped. With `-journal` and no journal folder, it fails with a message that says the folder was not found.
- **A test in this package prints counts and nothing else, with one exception.** No name, no line, no value from a journal, in a log line or in a failure message. The exception, which the owner approved on 2026-12-05 (`docs/decisions.md`): a check that finds a game code its table lacks may print that code, so that the row can be added. A game code is a symbol the game defines and no player types: a module code, a star class, a material symbol, a blueprint or effect symbol, an engineer's id, a rank's ladder and number. Nothing else of the line it stood on is printed. No test of this cycle uses the exception; the symbol checks and cross-checks of cycle 13 on do. <!-- PROTECTED -->
- **No test prints the path of the real journal folder,** which is the default one. That path holds the name of the Windows account. A failure about that folder names the problem (`FolderProblem`), never the path. This covers `TestDefaultDirOnWindows`, which asserts on the path without printing it. A temporary folder a test made is not covered; its path can appear in a failure.
- **A test takes one reading of the folder and checks that reading against itself.** The owner may be playing, so the folder can grow while a test runs.

`TestLiveRead` reads the whole real folder through `journal` (`Newer`, then `Older` until there is none) and passes when no file was unreadable, no line was dropped, at least one `Login` event was found, and every file that holds a line has a known header. A file with no line is counted as empty and is not a failure: the game leaves one when it stops while starting. It logs one line, in this form:

```
live read: files=26 empty=0 lines=19158 decoded=585 dropped=0 unreadable=0 mb_per_s=410
```

The speed is reported and never asserted.

**The privacy guard**, `TestGuard`:

1. It reads the personal values from the raw lines of the real journals, by key: `Name` of `Commander` and of `NewCommander`; `Commander` of `LoadGame`; `FID` of each; `ShipName` and `ShipIdent` of `LoadGame` and `Loadout`; `UserShipName` and `UserShipId` of `SetUserShipName`; and `Name` of every entry of `ShipsHere` and `ShipsRemote` in `StoredShips`. It reads them itself, not through the decoders, so that it covers lines no decoder reads yet.
2. A value shorter than three characters is too short to search for. The guard counts those.
3. It searches every file of the working tree that git does not ignore, untracked files included (`git ls-files --cached --others --exclude-standard`), and the message of every commit that is on the branch and not on `origin/main`. **It runs git at the root of the checkout** (`git rev-parse --show-toplevel`), whatever folder the test starts in: `go test` starts a test in its package's folder, and from there the same command lists that folder alone.
4. A match is the whole value, in any case, with no letter or digit directly before or after it.
5. Before searching it blanks four things, wherever they appear: the module path from `go.mod`; any address under the same GitHub owner (`github.com/<owner>/…` and `<owner>/<repository>`); the owner's name on GitHub standing alone, as one whole token in any case, which is the second part of the module path and is never typed in the guard's code; and, in commit messages, the trailer lines that name an author (`Co-authored-by:`, `Signed-off-by:`). All four are already public in the repository's address and in every commit's author field, and a value that coincided with part of one would otherwise match in every import line and wherever a document names the account. Only the whole token is blanked: one word of it standing apart from the rest is still searched for.
6. It reports each hit as a file and a line number, or as a commit's short hash. It never prints the value, nor the line it was found on.
7. It logs one line, in this form, and passes only when `hits` is 0:

```
guard: values=14 too_short=0 files=412 commits=31 hits=0
```

The guard's own logic has tests that need no flag: they run it on made-up values in a temporary git repository.

### `internal/archtest` table

New rows:

| Package | Project imports | Third-party | `net/http` |
|---|---|---|---|
| `internal/match` | none | none | no |
| `internal/commander` | none | none | no |
| `internal/journal` | `internal/commander` | `golang.org/x/sys` | no |
| `internal/journal/journaltest` | none | none | no |
| `internal/livecheck` | `internal/journal`, `internal/commander` | none | yes |

Changed:

- `internal/search` gains `internal/match`. `docs/plan-milestone-2.md`, section 3.5, decided this import; it is not a row widened to make an import pass.
- `internal/journal/journaltest` joins the test-only list and the list every test file may import.

`commander` may later import `gamedata`, and `livecheck` may later import `gamedata` and `engineering`. Those packages do not exist yet, and a row that names a package without a row fails, so the cycles that create them add the imports.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. Every fixture is written by hand with made-up names, and fuzz seeds come from those fixtures only. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. The agent cannot see what matched, so it reports the file and line and ends its work with the cycle blocked. <!-- PROTECTED -->
- **If a live test fails, the fix is in our code, shown by a hand-built fixture, or the cycle stops.** Do not change what a live test checks to make it pass, and do not copy a real line into a test to reproduce a failure: build the line by hand with made-up values. A failure that cannot be explained stops the cycle for the owner, reported in counts only.
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **No test waits real time.** A test of the side-file retry hands in a `Wait` that records what it was asked and returns at once. The whole `journal` test package must finish in seconds.
- **No goroutines** (`archtest` enforces it). A test that needs a write to happen between two reads does the write between two calls.
- **Go's `os.Open` is enough,** and is required: on Windows it shares read and write, which the game needs. Do not open a game file for writing, and do not pass share flags of your own.
- **The file name's time is local time with no zone.** Never turn it into UTC and never compare it with a line's timestamp. It orders files, and it is compared with another file's name time, nothing else.
- **A test of the daylight-saving hour needs no time zone.** Give two files names 40 minutes apart in the wrong order and first lines in the right order.
- **`git` normalises line ends here.** `.gitattributes` makes every text file LF in the working tree. So no fixture file stored in the repository can hold CR LF: `journaltest` writes the CR LF when it writes a folder, and a test proves that it does. Do not add an exception to `.gitattributes`.
- **Making a folder unreadable is not practical on Windows.** Use the listing seam to return the error.
- **`filepath.IsAbs` depends on the system.** `C:\x` is absolute on Windows and not on macOS. A test of `--journal-dir` uses the test's temporary directory for its absolute path.
- **The side-file routine is generic over the file's type,** because three more side files use it in cycles 13 and 14. Do not write it for `Status.json` alone.
- **`go mod tidy` must leave `golang.org/x/sys` at `v0.41.0`,** the version already in `go.sum`. Validation prints it.
- **Nothing is kept under a `testdata/fuzz` folder.** Go writes a failing fuzz input there; Validation checks that none is left.
- **The search tools do not change.** Their schemas, descriptions and golden files are the same after this cycle; Validation checks the golden files.

## Out of scope

- The player's state, the `Tracker`, the walk back, and every rule of section 5.4 (cycle 12).
- Any MCP tool, and any change to `app`, `toolkit`, `searchtools` or `scenarios` (cycle 12).
- `Cargo.json`, `NavRoute.json` and `ModulesInfo.json` (cycles 13 and 14). The routine that reads them is built here.
- Decoders for ships, modules, materials, engineers, missions and ranks (cycles 12 to 19).
- A file watcher, a background index, a cache on disk.
- A default journal folder on any system but Windows.

## Acceptance criteria

| # | Criterion | Tests |
|---|---|---|
| 1 | The matcher behaves as before from its new package, and `search` has one limit on suggestions, the matcher's | `match`: `TestMatch`, `FuzzMatch`; `search`: `TestMaxSuggestionsIsTheMatchersLimit`; every earlier `search` test still passes |
| 2 | `--journal-dir` is read; it is empty by default; a relative path is refused with the flag's name; the program exits 2 on it | `config`: `TestParseDefaults`, `TestParseFlags/journal_dir`, `TestParseRejects/relative_journal_dir`; `cmd/elite-mcp`: `TestBadFlag/relative_journal_dir` |
| 3 | A folder error says its problem and never its path | `commander`: `TestFolderErrorNeverShowsThePath` with one subtest for each `FolderProblem` |
| 4 | A file is read while the writer holds it open, for a journal and for a side file | `journal`: `TestReadsWhileTheFileIsHeldOpen` with subtests `journal`, `side_file` |
| 5 | A line split across two writes is handed over exactly once | `journal`: `TestSplitLineIsHandedOverOnce` |
| 6 | With a listing that reports size 0 for a file that holds a line, the line is still read | `journal`: `TestListingSizeNeverDecidesARead` |
| 7 | An empty newest file gives an empty batch with no header | `journal`: `TestEmptyNewestFileGivesAnEmptyBatch` |
| 8 | Files are ordered correctly | `journal`: `TestFileOrder` with subtests `new_name_format`, `old_name_format`, `both_formats_together`, `parts_of_one_session`, `names_under_an_hour_apart_follow_their_first_lines`, `a_file_with_no_first_line_keeps_its_place` |
| 9 | A continued part is an ordinary batch that carries its part number | `journal`: `TestContinuedPartIsAnOrdinaryBatch` |
| 10 | CR LF, LF and a byte-order mark are all read | `journal`: `TestLineEndsAndByteOrderMark` with subtests `cr_lf`, `lf`, `byte_order_mark` |
| 11 | A bad line among good ones, and an unreadable file among readable ones, are counted and skipped, and no content of the bad line is kept | `journal`: `TestBadLinesAndUnreadableFilesAreCounted` with subtests `bad_line`, `unreadable_file`, `content_is_not_kept` |
| 12 | An absent optional field does not drop a line | `journal`: `TestOptionalFieldsMayBeAbsent` with at least the subtests `location_without_a_station`, `load_game_without_a_ship_name`, `liftoff_without_a_body` |
| 13 | An id above 2^53 decodes without loss | `journal`: `TestLargeIdsDecodeExactly` |
| 14 | A line is decoded only when its event has a decoder; chat, friends and wing lines have none | `journal`: `TestOnlyKnownEventsAreDecoded`, `TestChatAndSocialLinesHaveNoDecoder` |
| 15 | Each line of the table above decodes into its event with the fields listed | `journal`: `TestDecodeTable` with one subtest for each journal line, named for it (`Commander`, `LoadGame`, `Location`, `FSDJump`, `CarrierJump`, `Docked`, `Undocked`, `SupercruiseEntry`, `SupercruiseExit`, `ApproachBody`, `LeaveBody`, `Touchdown`, `Liftoff`, `Embark`, `Disembark`, `Died`, `Resurrect`, `Shutdown`, `Missions`) |
| 16 | The side-file routine: empty then whole is read; never whole gives "not ready" after ten tries of 50 ms; half-written then whole is read; a wait ends when the context ends; no test waits | `journal`: `TestSideFileRetry` with subtests `empty_then_whole`, `never_whole`, `half_written_then_whole`, `stops_at_the_deadline`, `ten_tries_of_fifty_milliseconds` |
| 17 | An absent side file is normal; `Status.json` gives the balance and the legal state only when it holds them | `journal`: `TestAbsentSideFileIsNormal`, `TestStatusFile` with subtests `in_flight`, `after_the_game_closed` |
| 18 | Only `Journal.` files are listed | `journal`: `TestOnlyJournalFilesAreListed` |
| 19 | Each folder problem is its own typed error | `journal`: `TestFolderErrors` with subtests `missing`, `not_a_folder`, `unreadable`, `empty`, `settings_folder`, `not_given` |
| 20 | Nothing is touched before the first call; the folder is the same, byte for byte, after a full read; a journal file can be deleted once a read has returned | `journal`: `TestNothingIsReadBeforeTheFirstCall`, `TestNeverWritesToTheFolder`, `TestNoHandleOutlivesARead` |
| 21 | After a restart of the game between two calls, `Newer` returns the rest of the old file and then the new one; `Older` walks back one file at a time and then says there is none | `journal`: `TestNewerAfterARestartReturnsBothFiles`, `TestOlderWalksBackOneFileAtATime` |
| 22 | On Windows the default folder is an absolute path that ends in `Frontier Developments\Elite Dangerous` | `journal`: `TestDefaultDirOnWindows`, in a file built for Windows only |
| 23 | Malformed input never panics | `journal`: `FuzzDecodeLine`, `FuzzStatusFile`, `FuzzFileName`, each seeded from `journaltest`'s builders |
| 24 | `journaltest` writes CR LF, both name formats, a held-open file, and each side-file state | `journaltest`: `TestWritesLinesAsTheGameDoes`, `TestSideFileStates`; `journal`: `TestEveryBuilderWritesALineItsDecoderReads`, which sits with `journal`'s tests because a test file of `journaltest` may not import `journal` |
| 25 | The guard finds a planted value and nothing else | `livecheck`: `TestGuardLogic` with subtests `finds_a_planted_value`, `whole_value_only`, `any_case`, `short_values_are_counted_not_searched`, `module_path_is_blanked`, `owner_addresses_are_blanked`, `owner_name_alone_is_blanked`, `one_word_of_the_owner_name_is_still_found`, `author_trailers_are_blanked`, `runs_from_a_subfolder`, `untracked_files_are_searched`, `ignored_files_are_not`, `commit_messages_are_searched`, `reports_place_never_value` |
| 26 | The import rules hold with the new packages | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 27 | The server starts and lists its tools when `--journal-dir` names a folder that does not exist | `cmd/elite-mcp`: `TestProcess` with the new subtest `starts_with_a_missing_journal_folder` under both `newest` and `older` |
| 28 | Live: the real journal folder is read whole with no line dropped and no file unreadable | `livecheck`: `TestLiveRead` |
| 29 | Live: no personal value from the real journals is in the working tree or in the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: `match`, `config` and the `commander` contract first (small); then `journaltest` with `journal`'s reading and ordering (the largest part; needs the strongest model); then the decoders and the side-file routine; then `livecheck`.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 20 and 21 read the real journal folder of this PC, read-only. No step uses the network, and no step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected; the live steps only read.
- Step 22 fails if any `elite-mcp.exe` is running on this PC, whoever started it. The owner keeps Claude Desktop and Claude Code from running the server during this run.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read: those tests are skipped without their flag.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0: the project still builds for macOS, so the Windows call is in a Windows-only file.
6. Run `go test ./internal/match ./internal/search -v`. The output has a `--- PASS:` line for `TestMatch` in the package `internal/match` and for `TestMaxSuggestionsIsTheMatchersLimit`, and no `--- FAIL` line. Then run `grep -rn "^func Match" internal/search`. It prints nothing (`grep` exits 1 here, which is expected): the matcher has one home.
7. Run `go test ./internal/config ./internal/commander -v`. The output has a `--- PASS:` line for every `config` and `commander` test named in criteria 2 and 3, including each subtest listed. There is no `--- FAIL` line.
8. Run `go test -count=1 ./internal/journal/... -v`. The output has a `--- PASS:` line for every `journal` and `journaltest` test named in criteria 4 to 22 and 24, including each subtest listed. There is no `--- FAIL` line. The time on the `ok` line of `internal/journal` is under 20 seconds, which shows that no test waits on a real clock. `-count=1` makes the tests run again, so the line shows a time and not `(cached)`.
9. Run `go test ./internal/livecheck -v`. The output has a `--- PASS:` line for `TestGuardLogic` and for each of its fourteen subtests named in criterion 25, and a `--- SKIP` line for `TestLiveRead` and for `TestGuard`. There is no `--- FAIL` line.
10. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
11. Run `go test -cover ./internal/journal ./internal/match ./internal/config ./internal/commander`. The lines for `journal`, `match` and `config` each report coverage of 85.0% of statements or more. The line for `commander` reports 85.0% or more, or `[no statements]`: in this cycle the package is almost all type declarations.
12. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
13. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzStatusFile$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
14. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzFileName$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
15. Run `go test ./internal/match -run '^$' -fuzz '^FuzzMatch$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step: the fuzz target moved with the matcher.
16. Run `git cat-file -e origin/feat/searches:internal/app/testdata/tool_list.json`, then `git diff --exit-code origin/feat/searches -- internal/app/testdata/ internal/searchtools/ internal/scenarios/`. Both exit 0 and the second prints nothing: no tool, schema, description, golden output or scenario changed. The first command matters because `git diff` also exits 0 for a path that does not exist.
17. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
18. Run `./bin/elite-mcp.exe --journal-dir=relative/path`. It exits 2 and prints one line to stderr that contains `--journal-dir`.
19. Run `go test ./cmd/elite-mcp -run '^(TestProcess|TestBadFlag)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, `starts_with_a_missing_journal_folder` among them, and for `TestBadFlag/relative_journal_dir`. There is no `--- FAIL` line.
20. Run `go test ./internal/livecheck -run '^TestLiveRead$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestLiveRead`, no `--- SKIP` line, and one line that starts `live read:` in which `dropped=0` and `unreadable=0` and `files=` is followed by a number above 0. A number above 0 after `empty=` is not a failure. Record that line in the results. If the test says the journal folder was not found, this step could not run; it has not failed.
21. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300: the tree holds over 500 files, and a number under 100 means the guard searched one folder and not the checkout. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
22. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
23. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
24. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`. Then run `grep "golang.org/x/sys" go.mod`. It prints one line, and that line does not contain `// indirect`.
25. Run `grep -c "internal/match" CLAUDE.md`, `grep -c "internal/commander" CLAUDE.md`, `grep -c "internal/journal/journaltest" CLAUDE.md`, `grep -c "internal/livecheck" CLAUDE.md` and `grep -c "internal/journal[^/]" CLAUDE.md`. Each prints `1` or more: the package layout names each new package. Then run `grep -c "args -journal" CLAUDE.md`. It prints `1` or more: the commands section says how to run the live checks.
