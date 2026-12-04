# go-sdk v1.9.0: implementation notes

How `github.com/modelcontextprotocol/go-sdk` at **v1.9.0** behaves, where it matters to this project. Read from the SDK's source in the Go module cache on 2026-12-04, by a review agent checking `docs/plan.md` for buildability. Paths are relative to the module root. Items marked **[re-checked]** were read a second time by the session that wrote the plan; the rest rest on the review agent's reading alone.

The SDK's API has changed between versions. If the version is ever raised, re-check these notes against the new source.

## Building a server

- `mcp.NewServer(impl *Implementation, options *ServerOptions) *Server` (`mcp/server.go:231`). **[re-checked]**
- `ServerOptions.Instructions` carries the server-level instructions (`mcp/server.go:95`).
- `(*Server).Run(ctx, transport)` (`mcp/server.go:1483`) **[re-checked]** with `&mcp.StdioTransport{}` serves stdio. It returns nil when stdin reaches end of file (`mcp/transport.go:613-637`, `internal/jsonrpc2/conn.go:571-590`, `mcp/server.go:1502-1508`), but only after in-flight handlers return. Their contexts are cancelled at end of file, so every wait in project code must honour its context or the process will not exit.
- The SDK's logger discards by default (`mcp/logging.go:126-130`). Only `StdioTransport` writes to stdout (`mcp/transport.go:137`).

## Tools

- Register with the generic `mcp.AddTool[In, Out any](s *Server, t *Tool, h ToolHandlerFor[In, Out])` (`mcp/server.go:628`). **[re-checked]**
- Handler type: `func(ctx context.Context, request *CallToolRequest, input In) (result *CallToolResult, output Out, _ error)` (`mcp/tool.go:58`). **[re-checked]**
- The read-only hint is `Tool.Annotations.ReadOnlyHint` (`mcp/protocol.go:2065-2092`).

### What the typed wrapper does on each call (`mcp/server.go:418-513`) **[re-checked]**

1. Validates the arguments against the input schema and fills schema defaults. A failure is returned as an **error result** whose text starts `validating "arguments":`, in the JSON-schema library's wording. Project code never runs. This covers a wrong enum value, an unknown property, a missing required field and a number outside its bounds.
2. Unmarshals the arguments into `In`.
3. Calls the handler.
4. If the handler returns an error:
   - an error that is exactly `*jsonrpc.Error` is returned as a **protocol error**;
   - any other error becomes an error result (`IsError: true`) with the error's text.
5. Marshals `Out`, then **validates the marshalled JSON against the output schema**. A marshal failure (for example a NaN float) or a validation failure is returned as a plain Go error, which the client sees as a **protocol error** (code -32603, `mcp/shared.go:221-224`).
6. Puts the JSON in `StructuredContent`. If the handler left `Content` nil, it also adds a text block holding the same JSON. **If the handler set `Content`, no JSON text block is added** for an object output.

What follows for this project:

- **Do not give an output type custom JSON marshalling**, and do not use the `,string` struct-tag option. The output schema is inferred from the Go type but checked against the marshalled JSON, so a type that marshals differently from its Go shape fails every call. An id shown to the model is a plain `string` field filled by the mapping code.
- **Leave `Content` nil in handlers.** Put hints and notes in fields of `Out`.
- **Never return `*jsonrpc.Error` from a handler.**
- A wrapper around every tool call must turn the remaining protocol-error paths (step 5) into an error result. See "Middleware" below.

### Schemas

- With no `Tool.InputSchema` given, the schema is inferred from `In`. Inferred struct schemas have `additionalProperties: false` (`mcp/tool_example_test.go:113-127`). A field without `omitempty` is required (`mcp/server_test.go:1222`). Struct tags carry only descriptions (`docs/server.md:565`).
- A caller can supply `Tool.InputSchema` and still use the typed handler (`mcp/server.go:388-416, 534-606`). The supported way to customise is: build the schema with `jsonschema.For[In](&jsonschema.ForOptions{TypeSchemas: …})` from `github.com/google/jsonschema-go/jsonschema`, edit it (for example set a property's `Enum` from a runtime slice), and pass the result (`mcp/tool_example_test.go:196-228`).
- **A Go slice is inferred as a list that may also be `null`.** The SDK's own test says "jsonschema-go infers ["null","array"] for slices since nil slices are valid" (`mcp/server_test.go:803`). **[re-checked]** So a nil slice in an output is sent as `null` and passes the output schema; the schema is no defence against it.
- **A typed output cannot fail the schema inferred from it** (`mcp/server_test.go:1200`). **[re-checked]** A test of that failure path needs a test-only output type whose JSON does not match its Go shape, for example a number field with the `,string` tag option.
- **Not verified:** the JSON-schema library itself (v0.4.3) was not in the module cache when this was written. Unknown: its exact error wording, and whether an enum check accepts a named string type. To be safe, fill `Enum` with plain `string` values. Cycle 1 proves enum building before any tool depends on it.

## Middleware and panics

- `(*Server).AddReceivingMiddleware(middleware ...Middleware)` (`mcp/server.go:2113`) **[re-checked]**, with `type Middleware func(MethodHandler) MethodHandler` and `type MethodHandler func(ctx context.Context, method string, req Request) (result Result, err error)` (`mcp/shared.go:112, 127`). **[re-checked]**
- Middleware added after `NewServer` is the outermost layer (`mcp/shared.go:130-134`, `mcp/server.go:293`).
- **A receiving middleware runs on the same goroutine as the tool handler**, so a `recover()` in the middleware catches a handler panic. The call path is one goroutine from `internal/jsonrpc2/conn.go:713` through `ServerSession.handle` (`mcp/server.go:2203`), `handleReceive` (`mcp/shared.go:207, 221`), the middleware chain, `callTool` (`mcp/server.go:1066, 1074`) and the typed wrapper to the handler (`mcp/server.go:443`). `jsonrpc2.Async` (`mcp/server.go:2295`) only lets the next request start; it does not move the handler.
- **The SDK contains no `recover()`.** A panic on any goroutine the middleware does not cover ends the process. That includes a goroutine started by a handler, and a handler moved onto another goroutine to enforce a deadline.
- **Result shape for a recovered `tools/call`:** return `r := &mcp.CallToolResult{}; r.SetError(err); return r, nil`. `SetError` fills `Content`; a result with nil `Content` would go out as `null` (`mcp/protocol.go:347, 409`). For other methods return an error; for notifications return nil, nil.
- **The same middleware should convert errors.** For `tools/call`, any error returned by the inner handler that is not a `*jsonrpc.Error` should become an error result in the same way. That covers the two step-5 paths above. An unknown tool name stays a protocol error, which is what the protocol specifies.
- A per-call deadline is set by wrapping the context in the middleware. The context reaches the handler unchanged.
- Tool calls are served concurrently (`mcp/server.go:2291-2296`), so anything shared between calls must be safe for concurrent use.

## Tool list and capabilities

- `tools/list` returns tools **sorted by name**, whatever order they were registered in (`mcp/server.go:1046`, `mcp/features.go:76-104`; the sort is at `features.go:103`). **[re-checked]**
- By default the SDK advertises `tools.listChanged: true` once any tool exists (`mcp/server.go:701`) **[re-checked]**, and advertises no tools capability at all while there are zero tools (`mcp/server.go:699-701`).
- To advertise a static tool list, present even with zero tools, set `ServerOptions.Capabilities = &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}}`.

## Protocol revisions

- The server negotiates 2026-07-28 and four older revisions. It takes different branches for a client that sends `server/discover` (the newest revision) and one that sends `initialize` (older ones) (`mcp/server.go:2203-2289`).
- `Client.Connect` with no options uses 2026-07-28: it sends `server/discover` and never sends `initialize` (`mcp/client.go:315-380`, `mcp/shared.go:51`).
- To test the older path, pass `&mcp.ClientSessionOptions{ProtocolVersion: "2025-11-25"}` (`mcp/client.go:254`). **[re-checked]** that the field exists.
- Which revision Claude Desktop sends is not verified. Test both paths.

## Testing

### In process

- `mcp.NewInMemoryTransports()` returns a connected pair (`mcp/transport.go:183`). **[re-checked]**
- The SDK's own helper (`mcp/tool_example_test.go:324-331`): `t1, t2 := mcp.NewInMemoryTransports()`, then `server.Connect(ctx, t1, nil)`, then `mcp.NewClient(impl, nil).Connect(ctx, t2, nil)`. **Connect the server first.**
- Then `cs.ListTools(ctx, nil)` and `cs.CallTool(ctx, &mcp.CallToolParams{Name: …, Arguments: map[string]any{…}})`.

### As a child process

- The client-side transport is `mcp.CommandTransport` (`mcp/cmd.go:33-112`).
- `ClientSession.Close` closes the child's stdin and waits up to 5 seconds for it to exit. Windows has no SIGTERM, so after that it goes straight to Kill. `Close` returns the error from `cmd.Wait()`, so a test can assert it is nil.
- The SDK's own tests re-run the test binary as the server: `TestMain` checks an environment variable and, when it is set, runs the server instead of the tests (`mcp/cmd_test.go:41-54, 311-322`). That needs the program's `main` to be a thin call to a function such as `run(args, stdin, stdout, stderr) int`.
- A freshly built `.exe` can be held up by antivirus scanning on Windows. Do not put a hard time limit on start-up in a test.
- **Sending an unknown method needs a raw connection.** `ClientSession` has a fixed set of methods and no general call, and the client's sending path refuses a method it does not know (`defaultSendingMethodHandler`, `mcp/shared.go:136`). `CommandTransport.Connect` returns an `mcp.Connection` (`mcp/cmd.go:33`, `mcp/transport.go:73`) **[re-checked]**, on which a test can write a hand-built JSON-RPC request.
- **Two other errors come before "method not found" (-32601).** On an older revision, a request sent before `initialize` gets -32600 (`mcp/server.go:2288`). **[re-checked]** On the newest revision, a request without the client-capabilities entry in `_meta` gets -32602 (`mcp/shared.go:683-688`). **[re-checked]** A test that only expects "an error" can pass without reaching the unknown-method handling.

## Standard-library points

- **Ids above 2^53** decode exactly into typed `uint64` struct fields. Decoding into `any` or `map[string]any` loses precision.
- **A response size cap** made with `io.LimitReader` truncates silently and produces a misleading decode error. Read up to the cap plus one byte and return a typed "too large" error when the extra byte is there.
- **A pacing gate** made of a mutex held during the wait cannot honour a caller's deadline. Reserve the slot under the mutex, release it, then wait with a `select` on the timer and `ctx.Done()`.
- **An import-rule test** needs only the standard library: parse every `.go` file with `go/parser` in `ImportsOnly` mode, skip `testdata`, treat an import path with no dot in its first element as standard library, and match `net/http` and the SDK by path prefix. `go/build.ImportDir` silently drops files excluded by operating system or build tags, so do not rely on it alone. Test files, including the external `_test` package, need their own allowances.

## Not checked

- Which protocol revision Claude Desktop and Claude Code send.
- That every dependency of the SDK builds without cgo. This PC has no C compiler, so `go build` in cycle 1 settles it.
- How long antivirus scanning delays a new `.exe` on this PC.
