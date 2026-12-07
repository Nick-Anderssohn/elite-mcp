# Cycle 12: Commander core and `commander_status`

**Promote:** yes — the first player-state tool; the seven search tools keep their behaviour and their answers, and their descriptions change in one sentence.

## Goal

Claude can ask the server where the player is, what they are flying and how many credits they have, and gets an answer built from the game's journal files, with how old it is.

This cycle builds the part every later state tool stands on: the `Tracker`, which brings the player's state up to date inside each tool call, reaches back into older journal files when a question needs them, and hands out snapshots. It builds the first state tool on top, `commander_status`, and with it the form every state tool shares: the answer's envelope, the wording of folder errors and warnings, the scripted scenario with a hand-built journal folder, and the live test that prints no answer.

It also stops the server from saying something that is no longer true. All seven search descriptions, and the server instructions, say the server does not know where the player is. From this cycle on it does.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 3 (architecture and who owns what), 4 (what every state tool shares), 5.1, 5.3, 5.4 ("Sessions, commanders and place", and the first two rows of "The ship and its loadout") and 5.5, 8 (first bullet), 9, 10 and 11. Sections 5.1 and 5.3 are the heart of this cycle.
- `docs/decisions.md`: "Milestone 2: two decisions before the plan" (what a state tool may return) and "Milestone 2: the plan's decisions" (decision 3, the live tests).
- `docs/research/live-game-test.md`, sections 2 and 3: `Status.json` around a restart, and the login block.
- `docs/research/ed-mcp-journal-handling.md`, sections 5, 6, 8 and 9.
- The code this cycle builds on:
  - `internal/commander` and `internal/journal` as cycle 11 left them: the `Source` interface, `Batch`, the events, the decode table, `FolderError`.
  - `internal/journal/journaltest`.
  - `internal/toolkit/protect.go`: the per-call log line.
  - `internal/searchtools`: any tool file for the shape of a tool; `common.go` for a sentence shared by several descriptions.
  - `internal/scenarios` and the tests in `internal/app` and `cmd/elite-mcp` that run it. Read `cmd/elite-mcp/live_test.go` closely: it logs a whole answer, which a state tool's live test must never do.

## Builds on

Everything merged through cycle 11. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers seven tools and `docs/acceptance-questions.md` holds twenty-four questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/gamedata` | New. In this cycle: the normal form of a game symbol, and which vessel codes are not the player's ship. Its tables come from cycle 13 on. |
| `internal/commander` | The `Tracker`; the needs and the walk back; the rules for sessions, commanders, place and the ship's identity; credits and legal state; snapshots, warnings and read counts. |
| `internal/journal` | Decoder rows for the lines that name the ship. Tests that run the `Tracker` on top of the reader. |
| `internal/journal/journaltest` | Builders for the new lines. Writing a stored folder to disk, as stored or moved in time. |
| `internal/statetools` | New. The envelope, the wording of folder errors and warnings, and the tool `commander_status`. |
| `internal/toolkit` | A handler can add named counts to its own call's log line. |
| `internal/searchtools` | The sentence about the reference system is written once and reworded. |
| `internal/scenarios` | A scenario can be asked against a hand-built journal folder. Question ids may have two letters. Scenarios CS1 to CS3. |
| `internal/app` | Builds the reader, the `Tracker` and the state tools. The server instructions name the state tool and stop saying the server does not know where the player is. Tests. |
| `internal/livecheck` | Two live checks of the `Tracker` against the real folder. |
| `internal/archtest` | New rows (below). |
| `cmd/elite-mcp` | Tests only. |
| `docs/acceptance-questions.md` | A `commander_status` section with CS1 to CS3. Its opening lines no longer say the server does not know where the player is. |
| `docs/features.md` | The status row for where the player is, their ship and credits says which part is built. A section `` `commander_status` (built) ``. The two sentences that say the server does not know where the player is are reworded: a search still needs its system named, and `commander_status` gives the one the player is in. |
| `README.md` | The tool list gains `commander_status`; the status line and any count of tools are corrected; how to point the server at the journal folder. The sentence that says the server does not know where you are is reworded the same way as in `docs/features.md`. |
| `CLAUDE.md` | The package layout gains `gamedata` and `statetools`, and the lines for `commander`, `journal`, `toolkit` and `scenarios` say what they now hold. The commands section gains the live state command. |

## Contracts

Cycles 13 to 20 are written against this section, so keep its names and shapes where you can. Where the code shows one to be wrong or awkward, change it, and say what changed and why in the pull request description. The reconciler brings the next plan into line.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/gamedata`

```go
// Normalize returns a game symbol in its normal form: lower case, with a
// leading "$" and a trailing "_name;" or ";" removed.
func Normalize(symbol string) string

type VesselKind int // VesselShip, VesselSuit, VesselSRV, VesselTaxi, VesselFighter

// VesselKindOf says what kind of vessel a login's vessel code names.
func VesselKindOf(code string) VesselKind
```

- **`gamedata` owns the normal form.** `commander` applies it when it stores a symbol; no other package lower-cases or strips a symbol itself.
- The vessel rule, on the normal form of the code: a suit when the code contains `suit` (`flightsuit`, `tacticalsuit_class1`); an SRV for `testbuggy` and `combat_multicrew_srv_01`; a taxi when it ends in `_taxi`; a fighter when it contains `_fighter`; otherwise a ship. This is a rule in code, not a table. The live check `TestLiveVessels` (below) tests it against every login on the build PC.
- `gamedata` imports nothing of the project in this cycle. Cycle 13 gives it `match`.

### `internal/commander`: the `Tracker`

```go
func NewTracker(src Source, now func() time.Time) *Tracker

// One method for each question. Each runs the same steps and returns a copy.
func (t *Tracker) Status(ctx context.Context) (StatusView, error)
func (t *Tracker) Place(ctx context.Context) (PlaceView, error)
```

**Every question runs the five steps of `docs/plan-milestone-2.md`, section 5.1, through one function, so no question can skip one.** Under the lock: read what is new; reach back while a need of this question is not met; apply the events in order, replaying everything held when older files were added; read the side files the question needs and judge each one's freshness; copy out the part asked for. Later cycles add a question by adding its needs, its part of the state and its view. They do not write a second path through the steps. <!-- PROTECTED -->

**A question names what it needs as a list of needs.** A need is a name and a pure function that says, from the events held for the current commander, whether what it wants has been found. The needs of this cycle:

| Need | Found when | Used by |
|---|---|---|
| a login | a `Login` event is held. A file that is a continued part and holds none is never the stopping point: the walk goes on to the part before | every question |
| a place | an event that places the player in a system is held, for the current commander | `Place`, `Status` |
| the ship | an event that names a ship, not a suit, SRV, taxi or fighter, is held, for the current commander | `Status` |

Cycles 13, 18 and 19 add needs to this list, each with its own test. They do not change the walk. **Every later plan says, for each question it adds, which needs that question uses.** A question that shows the ship, its loadout or the place uses those needs beside its own, because after a login on foot or in the SRV they are found only by the walk back.

**The walk back.**

- While a need is not met, the `Tracker` asks the source for the next older file, holds its events, and tests again.
- **The look-back cap is one constant, `LookBack`, of 180 days.** A file whose name time is more than `LookBack` before the newest file's name time ends the walk and is not used. <!-- PROTECTED -->
- The walk also ends when the source has no older file, and when the call's context ends, which is an error.
- **A question reaches only as far as it needs.** A later question with a deeper need extends the walk and the state is rebuilt by replaying every event held, oldest first.
- **What was not found is never reported as empty.** Each part of a view says whether it is known. When it is not, it says why, as one of: not in any journal file on this PC; not in the last 180 days of journals; not written by the game yet. <!-- PROTECTED -->
- The decoded events of the files read are kept for the life of the process, so that a deeper walk can replay them. Nothing is written to disk.

**One implementation of the rules, which a replay can drive.** `commander` exports the state that events are applied to, apart from the `Tracker`: a value a caller can make, apply batches or single events to in order, and read the parts of. The `Tracker` applies events through that same code. The live checks of this cycle, and the replays of cycles 13, 14, 16 and 19, use it to apply the events of the real journals one at a time and look at the state just before a line the game wrote. There is no second implementation of any rule for a test. <!-- PROTECTED -->

**The lock.** The state and the source's read position sit behind one lock, and the `Tracker` is the source's only caller. **A call that waits for the lock gives up when its context ends.** Use a lock a waiter can leave, such as a channel that holds one token taken inside a `select` with the context; a `sync.Mutex` cannot do this. No goroutine is started. A view is a copy: changing it changes nothing in the `Tracker`.

**What every view carries.**

```go
type Meta struct {
    AsOf          time.Time  // the newest journal line read; zero when none
    TakenAt       time.Time  // the clock when the view was taken
    Game          GameState  // GameIsClosed, GameIsStarting, GameIsOpen
    LoginArriving bool
    Warnings      []Warning  // data, not words
    Counts        ReadCounts // lines read, lines dropped, files walked, by this call
}

// Age is TakenAt minus AsOf, and never below zero.
func (m Meta) Age() time.Duration
```

- **The three game states are constants of `GameState` whose names reuse no name already in `commander`.** `GameClosed` is taken: it is cycle 11's merged event type for the `Shutdown` line, which the decoder builds and the rule "Closed when the newest file ends in a `GameClosed`" below refers to. So the state constants take other names, such as `GameIsClosed`, `GameIsStarting` and `GameIsOpen`; the exact names are the implementer's, as long as none of them is the name of an event. The wire values of `game_state` stay `closed`, `starting` and `open`.

- **A warning is a kind with its figures; `statetools` owns the words.** The kinds of this cycle: lines that could not be decoded (a count), files that could not be read (a count), a side file that was not ready (which one), a login still arriving, a side file discarded because another commander played after it was written.
- Later cycles add a part to the state, a view for it and warning kinds. They do not change `Meta`.

**The views of this cycle.** Indicative; the decisions are in the rules below.

```go
type PlaceView struct {
    Meta
    Known       Known     // KnownYes, NotInJournals, BeyondLookBack, NotWrittenYet
    System      string
    SeenAt      time.Time // when the journal last placed the player in this system
    Body        string
    Station     string
    StationType string
    Docked, Landed, OnFoot bool
}

type StatusView struct {
    Meta
    Commander  string // empty when no login was found
    Place      Place  // the fields of PlaceView without its Meta
    Ship       ShipIdentity // Known, TypeCode, TypeName, ID, Name, Ident
    Credits    Credits      // Known, Amount, At, FromStatusFile
    LegalState LegalState   // Known, Value, At
}
```

Cycle 20 relies on `Place`: the system's name, when the player was last seen there, and whether it is known.

### `internal/commander`: the rules of this cycle

Each is a row of `docs/plan-milestone-2.md`, section 5.4, and each has a test named in the acceptance criteria.

**Sessions and commanders**

- **Each snapshot event replaces only its own part of the state. Nothing is reset at a login.** A login still arriving serves the earlier values for the parts that have not come yet. `LoginArriving` is true from a `Login` until the `LoginListsArrived` of the same block.
- The partial block the game writes after a death, with no `Login`, follows the same rule.
- **State is kept by account id. An event belongs to the commander of the latest `Login` before it, across files. Only the current commander's state is served.** The current commander is that of the latest `Login` held. <!-- PROTECTED -->
- **The account id never leaves `commander`.** No view, warning or count holds it. <!-- PROTECTED -->
- A file whose header gives a game version below 4.0.0 is the Legacy galaxy and is skipped whole.
- **The game's state comes from the journal alone.** Closed when the newest file ends in a `GameClosed`. Starting when the newest file is empty or holds no `Login` yet. Otherwise open. `Status.json` is never used for it.
- `Meta.Age` is never below zero: a line's timestamp can be up to a second ahead of the PC clock.

**Place**

- **Docked, landed and on foot come from journal events alone.** The starting specification:

  | Fact | Becomes true on | Becomes false on |
  |---|---|---|
  | docked | `Docked`; a `Located` or `CarrierJumped` that says docked | `Undocked`; a `Located` that says not docked; `Jumped`; `Died` |
  | landed | `TouchedDown` with the player at the controls; a `GameLoaded` that started landed | `LiftedOff` with the player at the controls; `SupercruiseEntered`; `Jumped`; `Docked`; `Died` |
  | on foot | `Disembarked` not into the SRV; a `Located` that says on foot | `Boarded`; a `Located` that does not say on foot; `Died` |

  Where a hand-built case or the live check shows this table wrong, correct the table and add the case.
- The system comes from `Located`, `Jumped` and `CarrierJumped`. `SeenAt` is the time of the newest event that named that system.
- The body comes from the newest of `Located`, `SupercruiseLeft`, `BodyApproached`, `TouchedDown` and `Disembarked`, and is cleared by `BodyLeft`, `SupercruiseEntered` and `Jumped`.
- The station is named while docked, and while on foot in a station.
- An on-foot login inside a station says "not docked" and names no station; the body is the station and its type is `Station`. The station is taken from the body in that case.
- A carrier jump with the player docked on it leaves the player docked and changes the system.

**The ship's identity**

- A `GameLoaded` whose vessel is a suit, the SRV, a taxi or a fighter (`gamedata.VesselKindOf`) does not change the ship. The ship's identity is carried forward, from an older file if need be.
- The ship is named by `GameLoaded` when its vessel is a ship, and by the lines this cycle adds decoders for:

  | Journal line | Event | Fields kept |
  |---|---|---|
  | `Loadout` | `ShipSeen` | `Ship`, `ShipID`, `ShipName`, `ShipIdent`. Cycle 13 adds the modules and the ship's figures |
  | `ShipyardSwap` | `ShipSwitched` | `ShipType`, its display name when given (`ShipType_Localised`), `ShipID` |
  | `ShipyardNew` | `ShipSwitched` | `ShipType`, its display name when given, `NewShipID` |
  | `SetUserShipName` | `ShipRenamed` | `ShipID`, `UserShipName`, `UserShipId` |

- After a switch the name and ident are those the journal has given for that ship id, or not known.
- **A ship's type is shown by the display name the journal gives beside its code.** The journal leaves the display name out when it equals the code, and a `Loadout` line never has one. So the `Tracker` remembers the latest display name seen for each type code, and a code with none is shown as the journal wrote it. No table of ship types is bundled.
- The line that redeems a ship from the store, `ShipRedeemed`, gets no decoder in this cycle, so it changes nothing. Such a ship goes into storage; it is not the ship flown. Cycle 19 decodes the line and tests that.

**Credits and legal state**

- Credits are the `Credits` of the latest `GameLoaded`, "as of login". They are the `Balance` of `Status.json` instead when that file holds one and its timestamp is not older than that `GameLoaded`.
- The legal state comes from `Status.json` alone, when it holds one. Otherwise it is not known, and the reason is that the game writes it only while it runs.
- **`Status.json` supplies the balance and the legal state and nothing else.**
- **A side file stamped before the latest `Login` of another commander is discarded,** with a warning.

### `internal/statetools`

```go
// Tracker is what the tools need from the player's state.
// *commander.Tracker satisfies it.
type Tracker interface {
    Status(ctx context.Context) (commander.StatusView, error)
}

func Register(s *mcp.Server, t Tracker, journalDirFlag string) error
```

`journalDirFlag` is the name of the flag that points the server at a journal folder, as `config` exports it (cycle 11). `app` passes it. `statetools` does not type the name; its texts show it with the two dashes in front.

Later cycles add one method to this interface for each question they add.

**The envelope.** Every state tool's answer holds these, built in one place:

| Property | Meaning |
|---|---|
| `as_of` | The time of the newest journal line read, in UTC. Absent when no line was read. |
| `age_seconds` | How old that is. Never below zero. |
| `game_state` | `closed`, `starting` or `open`. |
| `login_in_progress` | True while a login is still arriving; parts of the answer are then from before it. |
| `not_known` | A list, always present: each part of the answer that is not known, as what it is and why, with the way to make the game write it where there is one. |
| `warnings` | A list of sentences, always present. |
| `data_source` | That the data is read from the game's own journal files on this PC. |

**The tool `commander_status`.** No arguments.

| Property | Meaning |
|---|---|
| `commander` | The commander's name. |
| `system`, `system_seen_at` | The system the player is in, and when the journal last said so. |
| `body`, `station`, `station_type` | Present when there is one. |
| `docked`, `landed`, `on_foot` | From journal events. |
| `ship` | `type`, `type_code`, `name`, `ident`, `id`. |
| `credits`, `credits_as_of`, `credits_source` | The source is `login` or `status_file`. |
| `legal_state` | As the game names it. |

Rules for every state tool, which later cycles follow:

- **Only fields from the tool's output type reach the model. No raw line, no account id, no folder path.** <!-- PROTECTED -->
- **A tool that returns the commander's name, or a ship's name or ident, says so in its description.** `commander_status` returns all three. <!-- PROTECTED -->
- The tool is read-only and not open-world: it calls no outside service.
- A part that is not known is left out of the answer and listed in `not_known`. It is never an error.
- **With no usable journal folder the tool answers with an error result that names the problem and the flag `--journal-dir`, and never the path.** One text for each `commander.FolderProblem`. The path goes to the log through the error's cause. <!-- PROTECTED -->
- A call that ran out of time gets its own text.
- The handler adds the view's counts to the call's log line through `toolkit` (below).
- The description says, with a first sentence that starts with what the tool does: what it answers; that it reads the game's journal files on this PC and changes nothing; which names it returns; that `open` can also be a game that crashed; that credits are as of the last login unless the game is running; that an answer says how old it is; and one example call.

### `internal/toolkit`

```go
// Count adds n to the named count of the tool call ctx belongs to. The
// call's log line then carries the count as a number. Outside a tool call
// it does nothing.
func Count(ctx context.Context, name string, n int64)
```

A count is a number under a name the code chose. Nothing else can reach the log this way. `statetools` writes `lines_read`, `lines_dropped` and `files_walked`.

### `internal/searchtools`: the shared sentence

- The sentence about the reference system is written once, as `referenceSystemOnlySentence` already is, and used by all six search descriptions. `system_distance` has its own sentence beside it.
- **No description and no instruction says the server does not know where the player is.** The new sentence says: a reference system must be named; a search does not start from the player's position by itself; when the user has not named one, `commander_status` gives the system the player is in, or the user is asked. For `system_distance`: both systems must be named, and `commander_status` gives the one the player is in.
- The words "reference system must be named" stay, because six tests look for them.
- `searchtools` does not import `statetools`. A test in `app`, which sees both, checks that the tool the sentence names is one the server offers.

### `internal/scenarios`: a state scenario

- A `Scenario` gains the name of a hand-built journal folder it is asked against. Several scenarios may share one folder. A scenario now has a recorded Spansh set, a journal folder, or both.
- The stored folders are `internal/scenarios/testdata/journals/<name>/`: the game's files, and beside them, inside the same folder, the time the question is asked at. No file is shared between two folders, so a later cycle that adds a folder changes no file of another. `scenarios` hands a test the files and that time.
- **Each stored folder is written by a builder in the test files of `scenarios`, with `journaltest`.** A test rebuilds every folder and compares it with the stored files, and rewrites them with `-update`. Nobody edits a stored folder by hand.
- A test writes a stored folder to disk with `journaltest`, which adds the CR LF line ends (git stores LF), in one of two ways: **as stored**, for a test on a clock fixed at the scenario's time; or **moved in time**, so that the scenario's time becomes the present, for a test that runs on the real clock.
- **`Check`** of a state scenario asserts exact values, because the folder is ours. It asserts nothing that depends on the clock; the golden output, taken on a fixed clock, holds those.
- **`LiveCheck`** is new: what must be true of an answer given from any real journal folder. It returns findings, and a finding is the name of a check and the name of a field, never a value. A scenario with a journal folder has one.
- `commander_status` is listed among the tools whose answer has no rows.
- The test that ties `docs/acceptance-questions.md` to the scenarios reads ids of one or two letters. Today that reading is `questionRow` in `internal/app/e2e_test.go`.

Scenarios. The cycle adds this section to `docs/acceptance-questions.md`, after the last tool's section, with these words:

| Id | Question | What it exercises |
|---|---|---|
| CS1 | Where am I right now, and am I docked? | Place, from journal events |
| CS2 | How many credits do I have? | Credits, and how fresh they are |
| CS3 | What ship am I flying? | The ship's identity, carried across an on-foot login |

Only the table above goes in that file. The table below is for `internal/scenarios`. All three share one folder, `commander`.

The folder: an older file in which the commander `Test Pilot` logs in aboard a ship of a made-up name and ident, jumps to Sol, docks at Abraham Lincoln and closes the game; and a newest file in which the same commander logs in on foot in that station, with 1,234,567 credits, and the login has finished. No `Status.json` balance: the folder's `Status.json` is the three-key file of a closed game written before the last login, so it is older than the login.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| CS1 | `{}` | `system` is `Sol`; `station` is `Abraham Lincoln`; `docked` is false; `on_foot` is true; `game_state` is `open` | `game_state` is one of the three values; `age_seconds` is not below zero; `system` is present or `not_known` names the place |
| CS2 | `{}` | `credits` is 1234567; `credits_source` is `login` | `credits` is a number not below zero or `not_known` names it; `credits_source` is `login` or `status_file` |
| CS3 | `{}` | `ship.name` and `ship.ident` are the made-up ones of the older file; `ship.type` is the display name that file gave | `ship` has a `type` or `not_known` names the ship |

CS3 is the case of section 5.3: after a login on foot, the ship is in an older file, and the walk back finds it.

### `internal/app`

- `New` builds, after the search side: the journal reader on `Config.JournalDir`, with the wait of the clock in `Options.Clock` when one is given; the `Tracker` on that reader and `Options.Now`; and the state tools. It still reads no file and looks for no folder.
- The server instructions name the kind of question `commander_status` answers, say that state is read from the game's journal files on this PC, and no longer say the server does not know where the player is. They may be up to 3,000 characters.
- The test that requires the server to offer exactly the tools `docs/acceptance-questions.md` has a section for no longer fixes their number.
- The test of annotations requires every tool to be read-only, the search tools and `system_distance` to be open-world, and every state tool not to be.

### `internal/livecheck` and `cmd/elite-mcp`: live

- `TestLiveTracker` builds a `Tracker` over the real folder and asks `Status`. It passes when a commander, a place and a ship are each known, the age is not below zero and no line was dropped. It logs:

  ```
  live tracker: files_walked=3 lines=2204 dropped=0 commander=1 place=1 ship=1
  ```

- `TestLiveVessels` reads every login block in the real folder. A block whose vessel the rule calls a ship should hold a loadout line; a block whose vessel is not a ship should hold none. **What a block holds is decided by the first of these lines after the block's lists have arrived** (its `Missions` line): a `Loadout` line, and the block holds one; or a line by which the player boards or leaves a vessel or changes ship (`Embark`, `Disembark`, `LaunchSRV`, `DockSRV`, `LaunchFighter`, `DockFighter`, `ShipyardSwap`, `ShipyardNew`), another login, or the end of the file, and the block holds none. The game writes a ship login's loadout after the lists, and other lines can come between the two. It writes a loadout again when the player boards the ship, which is why the block ends there. The test reads the event names of the raw lines for this, as the guard reads its keys, so it needs no decoder this cycle lacks. A block whose lists never arrive is set aside. It passes when both kinds of mismatch are 0 and at least one case was found. On 2026-12-05 this rule gave the line below on the build PC: each of the 26 ship logins was decided by a loadout line, and each of the 6 others by the end of the file or by boarding or leaving. It logs:

  ```
  live vessels: logins=32 ships=26 not_ships=6 ship_logins_without_loadout=0 other_logins_with_loadout=0 set_aside=0
  ```

- `TestLivePlace` replays the real folder session by session. A case is a login's `Located` for a commander whose state was already held; it matches when the system held just before equals the system the line gives. A case where the earlier session ended docked at a fleet carrier is set aside, because the carrier can jump while the player is away. It passes when every case matches and there is at least one. It also reports, without asserting them, how often docked and on foot agreed. It logs:

  ```
  live place: cases=30 matched=30 set_aside=0 docked_agreed=29 on_foot_agreed=30
  ```

- **Every live comparison is itself tested, without a flag.** A comparison is a function over a journal folder. The flagged test hands it the real folder. A second test, named for it with `Logic` at the end, hands it folders built with `journaltest`: one that matches, one for each thing the comparison looks at with that thing planted wrong, and one for each set-aside rule. It passes when the matching folder gives no mismatch, each planted folder gives the mismatch that was planted, and each set-aside case is counted as set aside and not as a match. A comparison that looks at nothing cannot pass it. Every later cycle that adds a replay or a live comparison adds its test of this kind. <!-- PROTECTED -->
- `TestLiveVesselsLogic` has the subtests `ship_login_with_a_loadout`, `ship_login_without_a_loadout`, `on_foot_login_without_a_loadout`, `on_foot_login_with_a_loadout`, `loadout_after_boarding_does_not_count` and `lists_never_arrive`. `TestLivePlaceLogic` has `same_system`, `another_system`, `docked_at_a_carrier` and `first_login`.
- `TestLiveState`, in `cmd/elite-mcp`, runs every scenario that has a `LiveCheck` through the built program with its default settings, against the real folder. It runs with the flag `-journal` and `-exe`. **It never prints an answer, any part of one, an error text or the program's stderr.** For each scenario it logs the id, the tool, how long the call took, and pass or fail; on a failure, the name of each failed check and field. <!-- PROTECTED -->
- **`TestLiveState` tells a folder that cannot be used from a wrong answer.** `cmd/elite-mcp` may not import `journal`, so the test does not look at the folder itself. When a scenario's call comes back as an error result whose text names the flag, which the test knows from `config`, the test stops and fails with the words `journal folder not found` and nothing else of that text. Every folder problem's text names the flag, and no other error of a state tool does. A validator can then tell the two apart.
- **`mcptest` prints a child's stderr when the child does not start, connect or exit cleanly** (`process.go`). The server's log can hold the journal folder's path, which holds the name of the Windows account. `TestLiveState` starts its child so that its stderr is never printed, on a failure as on a pass, and `TestLiveStatePrintsNoValue` covers a child that fails.
- A test without a flag proves it: it runs every `LiveCheck` and the function that writes those log lines against a hand-built answer in which every value is a marker string, makes each check fail in turn, and asserts that no marker is in anything that would be printed.
- **`TestLiveScenarios`, the search tools' live test, no longer runs a scenario that has a journal folder.** It logs whole answers, which is right for public Spansh data and wrong for the player's. It leaves such a scenario out of its loop: it does not start a subtest and skip it, so its output has no `--- SKIP` line.
- `livecheck`'s row gains `gamedata`.

### `internal/archtest` table

New rows:

| Package | Project imports | Third-party | `net/http` |
|---|---|---|---|
| `internal/gamedata` | none | none | no |
| `internal/statetools` | `internal/commander`, `internal/gamedata`, `internal/toolkit` | the SDK | no |

Changed, each as `docs/plan-milestone-2.md`, section 3.5, decided:

- `internal/commander` gains `internal/gamedata`.
- `internal/app` gains `internal/journal`, `internal/commander`, `internal/gamedata` and `internal/statetools`.
- `internal/livecheck` gains `internal/gamedata`.

`statetools` and `journal` do not import each other. `searchtools` and `statetools` do not import each other.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. Fixtures are written by hand with made-up names. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else.** <!-- PROTECTED -->
- **If a live test fails, the fix is a rule in our code, shown by a hand-built fixture, or the cycle stops.** Do not change what a live test compares, do not add a set-aside rule this plan does not name, and do not copy a real line into a test. A failure that cannot be explained stops the cycle for the owner, reported in counts only.
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **Where the tests of the `Tracker` live.** The rules are tested in `commander` with a source written in the test file that hands over events; no file is involved. The tests that put the `Tracker` on top of the real reader and a `journaltest` folder live in the test files of `journal`, whose row allows `commander`. `commander`'s own tests may not import `journal`. `statetools`' tests fake its `Tracker` interface with views; they need no source.
- **A test from cycle 11 or earlier that asserts what this cycle changes on purpose:**
  - `app`'s `TestServerOffersTheSevenTools` requires exactly seven tools. Rename it and drop the count.
  - `app`'s `TestToolAnnotations` requires every tool to be open-world.
  - `app`'s `TestInstructionsRules` requires the words "does not know where the player is" and "reference system named by the user", and a length under 2,000.
  - `app`'s `TestInstructionsNameEverySearch` holds a map of tools to words and fails for a tool it does not know. Rename it to say it covers every tool.
  - `searchtools`' test of the `system_distance` description requires "does not know where the player is".
  - `scenarios`' `TestAllIsComplete` requires every call to name its systems, and `TestEveryScenarioHasASet` requires every scenario to have a recorded set. A state scenario has neither.
  - `internal/app/testdata/tool_list.json` lists seven tools, and the seven golden schemas hold the old description.
  - `cmd/elite-mcp`'s `TestLiveScenarios` runs every scenario.
  Look for others of this kind before the first full test run.
- **The seven golden schemas change in their description line and nowhere else.** Validation checks it.
- **No test without the `-journal` flag reads the real journal folder.** A server built with an empty `Config.JournalDir` reads the default folder, which on this PC is the owner's. Today's helpers build servers that way: `newServer` and `connectTo` in `internal/app`, and `serverProgram` in `cmd/elite-mcp`. From this cycle each of them gives the server a journal folder of the test's own: the scenario's folder, or a path inside a temporary folder that does not exist. `serverProgram` puts its own `--journal-dir` before the caller's arguments, so that a test's own value, which comes later, wins. Two tests of `app` build a server without a helper today, `TestNewWithoutLogger` and `TestEveryRequestIsProtected`; they get a folder of the test's own too, or go through a helper. This holds for the search tests too: cycle 20 makes a search with no system named read the player's position, and a test must never send the owner's system to the replay server, which prints the request it could not answer. Only `TestLiveState`, behind `-journal`, starts the program with no `--journal-dir`. A test in each of the two packages proves it. <!-- PROTECTED -->
- **A child process runs on the real clock.** A test that starts the program writes its scenario's folder moved in time, and compares no age and no timestamp with a fixed value.
- **`as_of` and every age come from the clock handed to `app`,** never from `time.Now` inside `commander` or `statetools`. In-process tests fix it.
- **No test waits real time,** and no goroutine is started.
- **The largest `commander_status` answer** has every name at 60 characters and every part present. It must fit `toolkit.ResultBudgetChars`.
- **Server instructions:** under 3,000 characters, and they must still start with "Elite Dangerous".
- **The instructions and the README must not promise what later cycles build.** Only `commander_status` exists.
- **Nothing is kept under a `testdata/fuzz` folder.**

## Out of scope

- The ship's modules, jump range, power and route (cycle 13). `ship` in this cycle is the identity only.
- Materials, cargo, engineers, missions, ranks, vouchers and the fleet (cycles 14 to 19).
- A search that starts from the player's system (cycle 20). In this cycle a search still needs its reference system named.
- Any table in `gamedata`.
- Fleet carriers, the Legacy galaxy's data, a second commander's data: the first has no decoder, and the other two are kept out, not served.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | A symbol is put in its normal form; a vessel code is sorted into ship, suit, SRV, taxi or fighter | `gamedata`: `TestNormalize` with subtests `lower_case`, `dollar_and_name_suffix`, `dollar_and_semicolon`, `already_normal`; `TestVesselKindOf` with one subtest for each kind; `FuzzNormalize` |
| 2 | Each need is a pure test over the events held | `commander`: `TestNeeds` with subtests `login`, `login_not_in_a_continued_part`, `place`, `ship`, `ship_not_a_suit` |
| 3 | The walk back stops when every need is met; goes on to part one; finds the place in the file before during a login; finds the ship in an older file after an on-foot login; stops at 180 days; stops when the files run out; is extended by a deeper question, with a replay; and ends with an error when the context ends | `commander`: `TestWalkBack` with subtests `stops_when_all_is_found`, `goes_on_to_part_one`, `place_during_a_login`, `ship_after_an_on_foot_login`, `stops_at_the_look_back`, `stops_when_files_run_out`, `deeper_question_extends_and_replays`, `ends_with_the_context`; `TestLookBackIs180Days` |
| 4 | What was not found says which of the three reasons applies, and is never empty | `commander`: `TestNotFoundSaysWhy` with subtests `not_in_journals`, `beyond_look_back`, `not_written_yet` |
| 5 | A login cut off after each of its lines in turn serves the earlier value of every part not yet arrived, and says a login is arriving until the lists arrive; the partial block after a death does the same | `commander`: `TestLoginArrivesInParts` with one subtest for each cut; `TestPartialBlockAfterADeath` |
| 6 | Commanders are kept apart | `commander`: `TestCommandersAreKeptApart` with subtests `interleaved_sessions`, `continued_part`, `two_logins_in_one_file`; `TestNoViewHoldsTheAccountID` |
| 7 | A Legacy file is skipped whole | `commander`: `TestLegacyFileIsSkipped` |
| 8 | The game's state | `commander`: `TestGameState` with subtests `closed`, `starting_empty_file`, `starting_no_login_yet`, `open` |
| 9 | An age is never below zero | `commander`: `TestAgeIsNeverBelowZero` |
| 10 | Place: docked, landed and on foot follow the table; the station of an on-foot login comes from the body; a carrier jump keeps the player docked | `commander`: `TestDockedLandedOnFoot` with one subtest for each line of the table that sets or clears a fact; `TestOnFootLoginInAStation`; `TestCarrierJumpWhileDocked`; `TestBodyAndStation` |
| 11 | A login in a suit, the SRV, a taxi or a fighter keeps the ship; the ship follows a swap, a new ship and a rename; a type code is shown by the latest display name the journal gave | `commander`: `TestLoginInAVesselThatIsNotAShip` with subtests `suit`, `srv`, `taxi`, `fighter`; `TestShipIdentity` with subtests `from_login`, `from_loadout_line`, `after_a_swap`, `after_a_new_ship`, `renamed`, `display_name_is_remembered`, `code_shown_when_no_display_name` |
| 12 | Credits are as of login unless the status file is not older; the legal state comes from the status file alone; a three-key status file gives neither; a side file from before another commander's login is discarded with a warning | `commander`: `TestCredits` with subtests `as_of_login`, `status_file_not_older`, `status_file_older`; `TestLegalState`; `TestStatusFileOfAClosedGame`; `TestSideFileOfAnotherCommanderIsDiscarded` |
| 13 | A waiter leaves the lock when its context ends; a view is a copy; a view's counts are those of its own call; the exported state, driven event by event, ends in the same state as the `Tracker` over the same events | `commander`: `TestLockCanBeLeftAtTheDeadline`, `TestViewIsACopy`, `TestReadCounts`, `TestStateAndTrackerAgree` |
| 14 | On real files: an empty newest file leaves the state of the file before and the game "starting"; a second part keeps the first part's commander and place; a restart between two calls is read in order; a bad line becomes a warning with its count | `journal`: `TestTrackerOnAFolder` with subtests `empty_newest_file`, `second_part_keeps_commander_and_place`, `restart_between_two_calls`, `bad_line_becomes_a_warning` |
| 15 | The four new lines decode | `journal`: `TestDecodeTable` with the new subtests `Loadout`, `ShipyardSwap`, `ShipyardNew`, `SetUserShipName` |
| 16 | A stored folder is written to disk with CR LF; moved in time, every time in it moves by the same amount: file names, line timestamps and side files | `journaltest`: `TestWriteStoredFolder` with subtests `as_stored_has_cr_lf`, `moved_in_time_moves_names_lines_and_side_files`, `moved_in_time_keeps_every_gap` |
| 17 | A handler's counts reach its call's log line as numbers; outside a call nothing happens; one line per call still | `toolkit`: `TestCountsReachTheLogLine`, `TestCountOutsideACallDoesNothing`, `TestOneLogLinePerCall` |
| 18 | The envelope is built in one place and holds every property; `not_known` and `warnings` are lists even when empty | `statetools`: `TestEnvelope` with subtests `all_known`, `nothing_known`, `login_arriving`, `age_floor` |
| 19 | `commander_status` maps a view to the specified output, and leaves out what is not known | `statetools`: `TestCommanderStatusBuildsOutput` with subtests `everything_known`, `on_foot_in_a_station`, `ship_not_known`, `credits_from_the_status_file`, `legal_state_not_known` |
| 20 | No account id, raw line or folder path can reach an answer: a view filled with marker values gives an output in which only the listed fields appear | `statetools`: `TestOnlyListedFieldsReachTheModel/commander_status` |
| 21 | Each folder problem has its text, which names `--journal-dir` and never the path; a call out of time has its text; each warning kind has its sentence | `statetools`: `TestFolderErrorWording` with one subtest for each problem; `TestTimeoutWording`; `TestWarningWording` with one subtest for each kind |
| 22 | The description meets the rules, says which names the tool returns, and its example is a call the tool accepts; the largest answer fits the budget | `statetools`: `TestDescriptionRules/commander_status`, `TestDescriptionNamesWhatLeavesThePC/commander_status`, `TestLargestAnswerFitsBudget/commander_status` |
| 23 | The six search descriptions share one sentence; none says the server does not know where the player is; each still says a reference system must be named | `searchtools`: `TestReferenceSystemSentenceIsShared`, `TestNoDescriptionSaysThePlayerIsUnknown`, and the six existing description tests |
| 24 | Each stored journal folder is what its builder writes; each scenario has a recorded set, a journal folder or both; a scenario with a journal folder has a `LiveCheck`; no `LiveCheck` can carry a value | `scenarios`: `TestStoredJournalsMatchTheirBuilders`, `TestEveryScenarioHasItsData`, `TestAllIsComplete`, `TestRowsReadsTheToolsList`, `TestLiveChecksNeverCarryAValue` |
| 25 | CS1 to CS3 pass their `Check`, and each `Check` fails on an answer that breaks it | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/CS1/`, `/CS2/` and `/CS3/` |
| 26 | In-process, on a fixed clock: CS1 to CS3 pass and match their golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `CS1`, `CS2`, `CS3`, each (both), beside the twenty-four earlier ones |
| 27 | The tool's schema matches its golden file; the golden list of tools names eight; the tool is read-only and not open-world; the search tools are open-world | `app`: `TestToolSchemasMatchGolden/commander_status` and `/tool_list` (both); `TestToolAnnotations/commander_status` and `/find_stations` |
| 28 | The server offers exactly the tools the question file names, with no fixed number; every question has a scenario; the instructions name every tool's kind of question, are under 3,000 characters and do not say the player's place is unknown; the tool the search descriptions name is offered | `app`: `TestServerOffersExactlyTheQuestionedTools` (both), `TestEveryQuestionHasAScenario`, `TestInstructionsNameEveryTool`, `TestInstructionsRules`, `TestSearchDescriptionsNameARealStateTool` |
| 29 | End to end: with no journal folder the tool gives an error result that names the flag; nothing is read before the first state call; the folder is the same, byte for byte, after a call; a bad line gives a warning in the answer and a count in the log; the log line of a call on a folder full of marker values holds the three counts and no marker; no test helper builds a server on the default journal folder | `app`: `TestStateToolWithNoJournalFolder` (both), `TestNothingIsReadBeforeTheFirstStateCall`, `TestJournalFolderIsUnchangedByACall`, `TestBadLineEndToEnd`, `TestLogHoldsCountsAndNoJournalValue`, `TestNoTestServerUsesTheDefaultFolder` |
| 30 | As a child process: `commander_status` answers CS1 from its folder moved in time; with a missing folder the program starts, lists its tools and answers the tool with the error; the folder is unchanged afterwards | `cmd/elite-mcp`: `TestProcess` with the new subtests `commander_status_answers`, `state_tool_with_a_missing_journal_folder`, `journal_folder_is_unchanged`, under both `newest` and `older` |
| 31 | The state live test cannot print a value, nor a failing child's stderr; the search tools' live test runs no scenario that has a journal folder; no test helper starts the program without a journal folder of the test's own | `cmd/elite-mcp`: `TestLiveStatePrintsNoValue` with the subtests `failed_checks` and `child_that_fails`; `TestSearchLiveTestLeavesStateScenariosOut`; `TestNoTestProgramUsesTheDefaultFolder` |
| 32 | The import rules hold | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 33 | Live: the `Tracker` finds a commander, a place and a ship in the real folder; the vessel rule holds for every login; the system held at the end of each session is the system the next login gives | `livecheck`: `TestLiveTracker`, `TestLiveVessels`, `TestLivePlace` |
| 34 | Live, through the built program: CS1 to CS3 each return without error and pass their `LiveCheck` | `cmd/elite-mcp`: `TestLiveState` with subtests `CS1`, `CS2`, `CS3` |
| 35 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |
| 36 | The two live comparisons of this cycle can fail: each passes a matching folder, reports each planted mismatch, and sets aside what its rule names | `livecheck`: `TestLiveVesselsLogic` with subtests `ship_login_with_a_loadout`, `ship_login_without_a_loadout`, `on_foot_login_without_a_loadout`, `on_foot_login_with_a_loadout`, `loadout_after_boarding_does_not_count`, `lists_never_arrive`; `TestLivePlaceLogic` with subtests `same_system`, `another_system`, `docked_at_a_carrier`, `first_login` |

Suggested split, as a hint: `gamedata` and the `toolkit` counts (small); then the `Tracker` with its rules and tests (the largest part; needs the strongest model); then `statetools` with the tool; then the scenario form, `app`, the search sentence and the docs; then the process and live tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 20 to 22 read the real journal folder of this PC, read-only. No step uses the network, and no step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A live step prints counts only. If a live step fails, report the count line and the names it printed. Do not open the journal files to look for the cause in a way that copies a value into a result, a comment or a commit.
- Step 23 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/gamedata ./internal/toolkit -v`. The output has a `--- PASS:` line for every `gamedata` and `toolkit` test named in criteria 1 and 17, including each subtest listed. There is no `--- FAIL` line.
7. Run `go test -count=1 ./internal/commander -v`. The output has a `--- PASS:` line for every `commander` test named in criteria 2 to 13, including each subtest listed. There is no `--- FAIL` line, and the time on the package's `ok` line is under 20 seconds. `-count=1` makes the tests run again, so the line shows a time and not `(cached)`.
8. Run `go test ./internal/journal/... -v`. The output has a `--- PASS:` line for `TestTrackerOnAFolder` and its four subtests, for the four new subtests of `TestDecodeTable`, and for `TestWriteStoredFolder` and its three subtests. There is no `--- FAIL` line.
9. Run `go test ./internal/statetools ./internal/searchtools -v`. The output has a `--- PASS:` line for every `statetools` and `searchtools` test named in criteria 18 to 23, including each subtest listed and each test or subtest whose name ends `/commander_status`. There is no `--- FAIL` line.
10. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 24 to 29; under both `/newest` and `/older` for `TestScenarios/CS1`, `/CS2` and `/CS3` and for each of the twenty-four earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/CS1/`, `TestChecks/CS2/` and `TestChecks/CS3/`. There is no `--- FAIL` line, and no line names `TestServerOffersTheSevenTools` or `TestInstructionsNameEverySearch`.
11. Run `git diff --numstat origin/feat/searches -- internal/app/testdata/schemas/`. It prints exactly eight lines. Seven are `1	1	` followed by the path of one of the seven earlier tools' schemas: one line changed in each, the description. The eighth is for `commander_status.json` and its second number is `0`: the file is new.
12. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly three lines, for `CS1.json`, `CS2.json` and `CS3.json`, and each starts with `A`. Then run `git diff --name-only origin/feat/searches -- internal/spansh/ internal/search/`. It prints nothing: no request to Spansh changed.
13. Run `grep -rn --exclude='*_test.go' "does not know where the player is\|does not yet know where the player is\|does not know where you are" internal cmd README.md docs/acceptance-questions.md docs/features.md`. It prints nothing (`grep` exits 1 here, which is expected). Test files are left out, because a test that asserts the words are gone holds them.
14. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test ./internal/livecheck -run 'Logic$' -v`. It needs no flag and reads no real journal. The output has a `--- PASS:` line for `TestLiveVesselsLogic` and `TestLivePlaceLogic` and for each subtest named in criterion 36, and no `--- FAIL` line.
15. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/statetools ./internal/match ./internal/toolkit`. Each of the six lines reports coverage of 85.0% of statements or more.
16. Run `go test ./internal/gamedata -run '^$' -fuzz '^FuzzNormalize$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
17. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step. The target's seeds now include the four new lines.
18. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
19. Run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue|TestSearchLiveTestLeavesStateScenariosOut|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `commander_status_answers`, `state_tool_with_a_missing_journal_folder`, `journal_folder_is_unchanged` and one `…_answers` subtest for each of the seven earlier tools; and for `TestLiveStatePrintsNoValue` with its two subtests, `TestSearchLiveTestLeavesStateScenariosOut` and `TestNoTestProgramUsesTheDefaultFolder`. There is no `--- FAIL` line.
20. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the four tests and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. The line that starts `live tracker:` has `dropped=0`, `commander=1`, `place=1` and `ship=1`. The line that starts `live vessels:` has `ship_logins_without_loadout=0` and `other_logins_with_loadout=0`, and `logins=` followed by a number above 0. The line that starts `live place:` has `cases=` followed by a number above 0 and `matched=` followed by the same number. Record the four lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
21. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/CS1`, `/CS2` and `/CS3`, and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took. If the output has the words `journal folder not found`, this step could not run; it has not failed.
22. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
23. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
24. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
25. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
26. Run `grep -c "commander_status" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 0. Then run `grep -c "^| CS[1-3] |" docs/acceptance-questions.md`. It prints `3`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `27`. Then run `grep -c "^### \`commander_status\` (built)" docs/features.md`. It prints `1`. Then run `grep -c "internal/gamedata\|internal/statetools" CLAUDE.md`. It prints `2` or more. Then run `grep -c "journal-dir" README.md`. It prints `1` or more.
