# Cycle 1: Server skeleton

**Promote:** yes — the repo builds and every gate command passes for the first time; the server runs but offers no tools, so nothing half-built is reachable.

## Goal

A server that starts, speaks MCP over stdio on both protocol paths, offers zero tools, survives a misbehaving tool handler, and exits when stdin closes. Plus the shared plumbing every later tool uses, and a test that enforces the package boundaries.

No search code and no network code is part of this cycle.

## Read first

- `docs/plan.md`, sections 3 (architecture), 5.4 (errors), 6 (runtime rules) and 7 (test strategy).
- `docs/research/go-sdk-notes.md`, all of it. It records how the SDK behaves at exactly v1.9.0, with file and line references. The SDK's API differs between versions; trust the notes and the source in the module cache over memory.
- `CLAUDE.md` for the shell rules on this Windows PC.

## What changes

| Path | What it is |
|---|---|
| `go.mod`, `go.sum` | Adds `github.com/modelcontextprotocol/go-sdk` pinned at exactly `v1.9.0`. Write the `require` line into `go.mod` and run `go mod tidy`, but only once a package in the repo imports the SDK. `go mod tidy` deletes a `require` line that nothing imports, and it picks the newest version for an import that has no `require` line; either way the pin is lost with no error. The first tidy downloads the SDK's own dependencies, which are not on this PC yet, so it needs the network once. Do not use `go get`: this project's permission rules do not pre-approve it. |
| `internal/buildinfo` | Program name and version. |
| `internal/config` | Command-line flags. |
| `internal/toolkit` | The rules every tool shares. |
| `internal/mcptest` | Test helpers: connect a client to a server in-process, or start the server as a child process, on either protocol path. Imported by test files only. |
| `internal/app` | Builds the server. |
| `cmd/elite-mcp` | The program. |
| `internal/archtest` | The import-rule test. |
| `CLAUDE.md` | New section "Package layout": one line per package, and a pointer to the table in `internal/archtest` as the source of truth for what may import what. |
| `README.md` | The status line says the server skeleton exists and has no tools yet. |

## Contracts

Later cycles are written against the names and shapes in this section, so keep them where you can. Where the SDK or the code shows one to be wrong or awkward, change it, and say what changed and why in the pull request description. Before each later cycle a reconciler compares that cycle's plan with the merged code and brings the plan into line, so a justified change here does not break the run.

The guarantees marked `PROTECTED` are different. They are decisions, and no change in this or a later cycle may weaken them.

### `internal/buildinfo`

```go
const Name = "elite-mcp"
var Version = "dev" // a var so a release build can set it with -ldflags -X
```

Nothing else. No other package repeats either value.

### `internal/config`

```go
type Config struct {
    SpanshURL   string     // --spansh-url, default "https://spansh.co.uk"
    LogLevel    slog.Level // --log-level: debug, info, warn or error; default info
    ShowVersion bool       // --version
}

func Parse(args []string) (Config, error)
```

- `Parse` never writes to stdout or stderr. A problem is the returned error.
- It rejects: an unknown flag; any positional argument; a `--spansh-url` that is not an absolute `http` or `https` URL; an unknown log level.
- Only `cmd/elite-mcp` and `internal/app` import this package.

### `internal/toolkit`

```go
// Def describes one tool. Props refine the schema inferred from the tool's
// input type; each key is a JSON property name of that type.
type Def struct {
    Name        string
    Description string
    OpenWorld   bool // true when the tool calls an outside service
    Props       map[string]Prop
}

type Prop struct {
    Enum         []string // allowed values. On an array property it applies to the items.
    Min          *float64 // the value must be this or more
    ExclusiveMin *float64 // the value must be more than this; for "a number above 0"
    Max          *float64
    Default      any
}

// A tool implements this. It sees no MCP types.
type Handler[In, Out any] func(ctx context.Context, in In) (Out, error)

// Add registers a tool. It returns an error for a Def that does not fit In,
// for example a Props key that is not a property of In.
func Add[In, Out any](s *mcp.Server, def Def, h Handler[In, Out]) error

type Options struct {
    Logger      *slog.Logger  // nil discards
    CallTimeout time.Duration // zero means DefaultCallTimeout
}

const DefaultCallTimeout = 45 * time.Second

// Protect installs the wrapper around every request. Call it once, after NewServer.
func Protect(s *mcp.Server, opts Options)

// UserError returns an error whose text is written for the model.
func UserError(msg string) error

const GenericFailure = "The server hit an unexpected problem and could not answer. The details are in its log."
```

What `Add` guarantees for every tool:

- The input schema is inferred from `In`, then refined from `Def.Props`. Enum values are written as plain strings.
- A Go slice is inferred as a list that may also be `null` (the SDK's own tests say so, at `mcp/server_test.go:803`). `Add` leaves that as it is. So an output schema does not catch a nil list; from cycle 3 the tools' own tests do.
- The tool is annotated read-only. `OpenWorld` sets the open-world hint.
- The handler's `Out` value is returned as is, with the result's `Content` left nil, so the SDK produces both the structured result and its JSON text copy.
- An error made with `UserError` reaches the model with its text unchanged. Any other error is logged in full and reaches the model as `GenericFailure`, so internal detail never leaks.

A failed tool call is always an error result the model can read, never a protocol error, and never ends the process. <!-- PROTECTED -->

`Protect` is how that is kept. For every `tools/call`:

- A panic in a handler becomes an error result with `GenericFailure`; the stack goes to the log; the server keeps serving.
- Any error that is not the SDK's protocol-error type becomes an error result. This covers an output that cannot be encoded and an output that fails its own schema.
- An unknown tool name stays a protocol error.
- The handler's context carries a deadline of `CallTimeout`.
- One log line per call: tool name, duration, outcome (`ok`, `error` or `panic`). Arguments are never logged.

For any other method, a panic becomes an error reply and the server keeps serving.

### `internal/mcptest`

Test support only. It gives tests two things, each on the newest protocol path and on an older one (protocol version `2025-11-25`, which makes the client send `initialize`):

- a client session connected in-process to a given server;
- a client session connected over real stdio to a child process, which is either the test binary re-run as the server or a given `.exe`;
- a raw connection to such a child process, on which a test sends a request it builds by hand. The SDK's client type refuses to send a method it does not know, so the unknown-method test needs this.

Tests that use it name their two variants `newest` and `older` as subtests.

### `internal/app`

```go
type Options struct {
    Config config.Config
    Logger *slog.Logger     // nil discards
    Now    func() time.Time // nil means time.Now
}

func New(opts Options) (*mcp.Server, error)
```

- The server's name and version come from `buildinfo`.
- It advertises a tools capability with a static list (no list-changed notifications), even with zero tools.
- It sends server instructions. In this cycle the text is one or two sentences saying what the server is for; cycle 3 writes the real text.
- It calls `toolkit.Protect`.
- It does no network call and reads no file.

### `cmd/elite-mcp`

```go
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int
```

- `--version` prints `elite-mcp <version>` and a newline to stdout and returns 0.
- A flag error prints one line to stderr and returns 2. Nothing goes to stdout.
- Otherwise it serves on stdio, logging to stderr at the configured level, and returns 0 when stdin closes. A failure to start returns 1.
- The package's `TestMain` re-runs the test binary as the server when an environment variable is set, the way the SDK's own tests do (see the notes). A test flag `-exe` names a built program to run instead; its value is a path relative to the module root, resolved by walking up to `go.mod`.

### `internal/archtest`

One table in a `_test.go` file: for each package, the project packages it may import, the third-party modules it may import, and whether it may import `net/http`. Test files have their own allowances. The table for this cycle:

| Package | Project imports | Third-party | `net/http` |
|---|---|---|---|
| `cmd/elite-mcp` | `app`, `config`, `buildinfo` | SDK | no |
| `internal/app` | `config`, `buildinfo`, `toolkit` | SDK | no |
| `internal/buildinfo` | none | none | no |
| `internal/config` | none | none | no |
| `internal/toolkit` | none | SDK, `github.com/google/jsonschema-go` | no |
| `internal/mcptest` | none | SDK | no |
| `internal/archtest` | none | none | no |

Test files may additionally import `internal/mcptest` and the SDK. `internal/mcptest` may be imported from test files only.

The test fails on: an import the table does not allow; a package missing from the table; a `go` statement in a non-test file.

## Rules and traps

- **No goroutines.** No `go` statement in any non-test file. The per-call deadline is a context deadline. Do not move a handler onto another goroutine to enforce it: the SDK recovers nothing, and a panic there ends the process. <!-- PROTECTED -->
- **Nothing but MCP on stdout** once serving. All logging goes to stderr. <!-- PROTECTED -->
- **Never give a tool output type custom JSON encoding**, in this or any later cycle. The notes explain why it breaks every call. <!-- PROTECTED -->
- **The package boundaries in the `archtest` table are a decision.** A new package gets a row; an existing row is not widened to make a failing import pass. <!-- PROTECTED -->
- **The archtest must parse every `.go` file itself.** `go/build.ImportDir` silently drops files excluded by a build tag. Skip `testdata` folders.
- **A start-up time limit is not asserted.** A new `.exe` can be held by antivirus scanning. Tests fail on a hang, with a generous timeout, and log the measured time.
- **Every test that starts a child process ends it**, including when the test fails.
- **The unknown-method test can pass for the wrong reason.** The SDK answers with other errors before it looks at the method: on the older path, any request sent before `initialize` gets code -32600; on the newest path, a request without the client-capabilities entry in `_meta` gets -32602. Send the unknown method after a completed handshake (older) or with the full `_meta` (newest), and assert the code -32601.
- **`gofmt -l .` walks `testdata` folders.** Every `archtest` fixture file must parse and be gofmt-clean, including the ones that hold a deliberate violation.
- **A running `.exe` can be deleted and rebuilt on this PC.** `rm` and `go build -o` both succeed while the program runs, so neither shows that a server has exited. `tasklist` does, as `CLAUDE.md` says.

## Out of scope

- Any tool, any search type, any HTTP client. Those are cycles 2 and 3.
- The real server instructions text (cycle 3).
- A licence, an install guide, packaging.

## Acceptance criteria

Each criterion names the tests that prove it. Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | Flags parse with the stated defaults, and every kind of bad input is rejected without output | `config`: `TestParseDefaults`, `TestParseFlags`, `TestParseRejects` |
| 2 | A handler panic becomes an error result and the next call on the same session succeeds | `toolkit`: `TestHandlerPanicBecomesErrorResult` (both) |
| 3 | A `UserError` reaches the model unchanged; any other error reaches it as `GenericFailure`, with the detail in the log only | `toolkit`: `TestUserErrorIsShownAsWritten` (both), `TestUnexpectedErrorShowsGenericMessage` (both) |
| 4 | An output that fails its own schema, and one that cannot be encoded, each become an error result. A typed output normally matches the schema inferred from it, so the first case needs a test-only output type whose encoded form does not: for example a number field with the `,string` tag option | `toolkit`: `TestOutputThatFailsItsSchemaBecomesErrorResult` (both), `TestUnencodableOutputBecomesErrorResult` (both) |
| 5 | An unknown tool name is a protocol error | `toolkit`: `TestUnknownToolIsAProtocolError` (both) |
| 6 | The handler's context carries the call deadline, and a handler that waits on it returns an error result | `toolkit`: `TestCallDeadlineReachesHandler` (both) |
| 7 | Schema enums, bounds (a least value, a value that must be exceeded, a greatest value) and defaults come from `Def.Props`; an enum on an array property applies to its items | `toolkit`: `TestSchemaEnumComesFromList`, `TestSchemaBoundsAndDefault` |
| 8 | Arguments outside the schema are rejected before the handler runs: a wrong enum value, an unknown property, a number out of range | `toolkit`: `TestArgumentsOutsideSchemaAreRejected` (both) |
| 9 | `Add` returns an error for a `Props` key that is not a property of the input type | `toolkit`: `TestAddRejectsUnknownProperty` |
| 10 | Every tool is annotated read-only, and a result carries the structured value and its JSON text copy | `toolkit`: `TestToolIsAnnotatedReadOnly`, `TestResultHasStructuredValueAndJSONText` (both) |
| 11 | One log line per call with name, duration and outcome, and no arguments | `toolkit`: `TestOneLogLinePerCall` |
| 12 | The server reports the name and version from `buildinfo`, sends instructions, lists zero tools and advertises a static tool list | `app`: `TestServerIdentity` (both), `TestInstructionsAreSent` (both), `TestListsNoToolsWithStaticList` (both) |
| 13 | `--version` and a bad flag behave as specified | `cmd/elite-mcp`: `TestVersionFlag`, `TestBadFlag` |
| 14 | As a child process over real stdio: the tool list is served; an unknown method, sent on a raw connection once the handshake is complete, gets an error reply with the JSON-RPC code for "method not found" (-32601), and the next request still works; logs appear on stderr and never on stdout; the process exits cleanly when stdin closes | `cmd/elite-mcp`: `TestProcess` with subtests `newest` and `older`, each with `serves_tool_list`, `unknown_method_gets_error_reply`, `logs_go_to_stderr_only`, `exits_when_stdin_closes` |
| 15 | The import rules hold, every package is listed, and there is no `go` statement | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` |
| 16 | The checker itself works: given fixture folders with a forbidden import, an unlisted package, a `go` statement, a forbidden import behind a build tag, and a test-only package imported from non-test code, it reports each one | `archtest`: `TestCheckerCatchesViolations` |
| 17 | The built `.exe` behaves the same as the re-run test binary | Validation steps 11 to 13 |

Suggested split, as a hint: `buildinfo`, `config` and the docs are small and fully specified (a lighter model is enough); `toolkit`, `mcptest` and the process tests depend on SDK behaviour that is easy to get wrong (use the strongest model); `archtest` is self-contained (middle).


## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network or changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/config -run '^(TestParseDefaults|TestParseFlags|TestParseRejects)$' -v`. The output has a `--- PASS:` line for each of the three test names. A run that prints `no tests to run` fails this step.
6. Run `go test ./internal/toolkit -v`. The output has a `--- PASS:` line for every `toolkit` test named in criteria 2 to 11, and for both the `/newest` and `/older` subtests of each one marked (both). There is no `--- FAIL` and no `--- SKIP` line.
7. Run `go test ./internal/app -v`. The output has a `--- PASS:` line for `TestServerIdentity`, `TestInstructionsAreSent` and `TestListsNoToolsWithStaticList`, each with `/newest` and `/older`.
8. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
9. Run `go test ./cmd/elite-mcp -v`. The output has a `--- PASS:` line for `TestVersionFlag`, `TestBadFlag`, and for each of the four subtests under both `TestProcess/newest` and `TestProcess/older`.
10. Run `go test -cover ./internal/toolkit ./internal/config`. Each of the two lines reports coverage of 85.0% of statements or more.
11. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`. It exits 0 and `bin/elite-mcp.exe` exists.
12. Run `./bin/elite-mcp.exe --version`. It prints exactly `elite-mcp dev` and exits 0.
13. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for each of the four subtests under both `TestProcess/newest` and `TestProcess/older`, and a log line showing that the program under test was the built one: a path that ends in `elite-mcp.exe` inside `bin`.
14. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. No copy of the server is installed on this PC during this run, so any match is a leak.
15. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
