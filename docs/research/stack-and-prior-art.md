# Stack, MCP SDKs, client behaviour and prior art for `elite-mcp`

**Research date:** 2026-12-02
**Scope:** questions 1–5 of the stack-and-prior-art brief: stack comparison, MCP SDK status, how Claude clients launch local servers, tool-design guidance, and prior art.

> **Spot-check, 2026-12-02.** 59 claims were re-checked against primary sources: 53 confirmed, 1 wrong, 4 partly wrong, 1 could not be checked. The full table is in `docs/research/verification/stack-and-prior-art.md`. The non-confirmed items are corrected in place below and marked "(corrected 2026-12-02)". The language comparison in section 1 and the non-Go SDK claims were not re-checked, because the owner has since decided on a fresh Go build (`docs/decisions.md`); for the same reason, ignore the advice to trial ed-mcp before committing.
>
> Design points the check added, which the report did not state:
>
> - **Absolute paths only.** Since v18.19841.1 (2026-12-01) Claude Desktop starts local servers in a fixed folder, which on this PC (an MSIX install) is `C:\Windows\System32` [V].
> - **Recover from panics.** go-sdk v1.9.0 has no `recover()` around handlers [V], and Claude Desktop may not restart a dead server [D]. A recover middleware is required.
> - **Start in well under 3 seconds and never exit on an unknown method.** Otherwise Claude Code can fall back to the legacy handshake and skip the 2026-07-28 probe for 7 days [V].
> - **Keep upstream API timeouts well inside 3 minutes.** That is Claude Desktop's default limit for a local tool call in Chat and Cowork since v7.37095.0 [V].
> - **Go version.** go-sdk v1.9.0 needs Go 1.25; its `main` branch already needs Go 1.26. Build with the current Go (1.27.x) [V].
> - **Use the SDK, not a hand-rolled protocol layer.** Every 2026-07-28 result needs `resultType`, and `tools/list` and `server/discover` results need `ttlMs` and `cacheScope`; the SDK fills these [V].
> - **Return id64 values as strings** [I, not tested]: both Claude clients are JavaScript applications and may lose precision on numbers above 2^53.
> - **Expect several server processes at once** [I, not tested]: one per Claude Code session plus Claude Desktop. Any on-disk cache must tolerate that.

## Evidence labels

- **[V] VERIFIED:** read today in a primary source, such as official docs, a repository's own files, a package registry API, or a live check on this PC.
- **[D] DOCUMENTED:** taken from a secondary source, such as a blog post, a third-party benchmark, an issue report, a search-result summary, or a directory listing.
- **[I] INFERRED:** my own reasoning, or general knowledge I did not re-check today.

---

## Summary

1. **Recommended stack: Go with the official `github.com/modelcontextprotocol/go-sdk` v1.9.0.** Confidence is moderate-to-high, about 75%.
   - Every candidate language easily meets the "negligible footprint" requirement. Idle memory ranges from roughly 5 to 60 MB and idle CPU is about zero in every case, so footprint does not decide the choice.
   - What decides it:
     - The owner knows Go.
     - Go produces one static `.exe` that cross-compiles from macOS with no C toolchain.
     - The SDK is official (Tier 1), maintained with Google, and promises a stable v1 API.
     - The SDK infers input and output schemas from Go structs.
     - The SDK supports both the new stateless protocol revision (2026-07-28) and the older handshake-based ones.
   - The community `mark3labs/mcp-go` v1.7.0 is a capable alternative, but it carries no official tier or stability policy.
2. **The current MCP spec is 2026-07-28, and it is a large change.**
   - What changed: no `initialize` handshake, no sessions, protocol metadata sent with every request, and a new required `server/discover` method. Roots, Sampling and Logging are deprecated.
   - What stays the same for a tool-only stdio server: tools, input and output schemas, `structuredContent`, annotations and `isError`.
   - Claude Code has negotiated 2026-07-28 with stdio servers by default since v2.1.292 [V].
   - Claude Desktop's status is unconfirmed. Choose an SDK that speaks both eras; go-sdk v1.7.0 and later does [V].
3. **Do not count on a long-lived process.**
   - Claude Desktop starts configured servers when the app launches [V]. It reportedly does **not** restart one that dies [D].
   - Claude Code starts servers per session and stops them at session end [V].
   - The journal is durable on disk, so a background watcher is possible but unnecessary. Read lazily and incrementally on each tool call, start fast, never crash, and exit when stdin closes.
4. **Packaging.**
   - An MCP Bundle (`.mcpb`) supports `server.type: "binary"` [V].
   - `user_config` supports a `"directory"` field type with a default value, which gives a ready-made settings UI for the journal path [V].
   - Anthropic still "strongly recommends" Node for bundles because Claude Desktop ships its own Node runtime [V]. That is the strongest argument against Go, and it matters only for one-click distribution.
5. **Closest prior art: `pilotso11/ed-mcp`.**
   - TypeScript, MIT licence, actively maintained (v0.12.0, 2026-11-23), 53 tools, ships a `.mcpb`.
   - It already covers filtered Spansh searches and journal inventory. It lacks Ardent, Spansh body search and, apparently, Status.json.
   - No Go server is adoptable. The only Go one, `Gerifield/ed-assist`, has no licence.
   - A fresh Go build is justified if the owner wants Go, a deliberately small read-only tool set, and the engineering standards in `docs/decisions.md`. It should borrow data mappings and API quirks from ed-mcp, COVAS:NEXT, Spansh's OpenAPI models, kayahr's journal schemas and EDCD/FDevIDs.
   - Before committing, the owner should spend an hour using ed-mcp as a baseline.

---

## 1. Stack comparison

### 1.1 Comparison table

| Criterion | Go | Rust | TypeScript on Node (Bun, Deno) | Python | C# / .NET Native AOT |
|---|---|---|---|---|---|
| **Idle memory (RSS) of a small stdio MCP server** | ~8–15 MB [D] | ~3–12 MB [D] | Node ~45–60 MB [D]; Bun ~22 MB [D]; Deno not measured, probably Node-like (V8) [I] | Bare interpreter ~15 MB [D]; ~40–80 MB with the SDK's dependency stack [I] | Microsoft: "smaller memory footprints" [V]; ~10–25 MB expected [I] |
| **Idle CPU while blocked on stdin** | ~0 [I] | ~0 [I] | ~0 [I] | ~0 [I] | ~0 [I] |
| **Startup time** | ~10–30 ms [I] | <10 ms [I] | ~100–300 ms with SDK and zod; Bun faster [I] | ~0.5–1.5 s with SDK and pydantic [I] | "Faster startup" [V]; ~10–50 ms [I] |
| **Single file on Windows, no runtime install** | Native static `.exe`, `CGO_ENABLED=0`, ~10–15 MB [I]; cross-compiles from macOS with `GOOS=windows` [I, well established] | Native `.exe`; MSVC target needs VS Build Tools; from macOS needs `cargo-xwin` or mingw [I] | `.mcpb` `node` type runs on Claude Desktop's **bundled Node** [V]; Claude Code users need Node installed [I]; Node SEA via `node --build-sea` is "Stability 1.1 – Active development" (Node 26.14) [V]; `bun build --compile --target=bun-windows-x64` cross-compiles [D] but bundles the runtime (tens of MB) [I] | `.mcpb` `uv` type lets the host manage Python [V]; MCPB README: you "cannot portably bundle compiled dependencies (e.g., pydantic, which the MCP Python SDK requires)" [V]; PyInstaller one-file is slow to start and often flagged by antivirus [I] | Native `.exe` [V]; needs Visual Studio "Desktop development with C++" [V]; **"Native AOT does not support cross-OS compilation"**, so no building Windows binaries on macOS [V] |
| **Official MCP SDK** | `go-sdk` v1.9.0, Tier 1 [V] | `rmcp` 3.12.0, Tier 1 [V] | v2 `@modelcontextprotocol/server` 2.4.0, Tier 1; v1 `@modelcontextprotocol/sdk` 1.32.2 in maintenance [V] | `mcp` 2.3.0, Tier 1 [V] | `ModelContextProtocol` 2.4.0, Tier 1 [V] |
| **HTTP + JSON client ergonomics** | Standard library `net/http` and `encoding/json`, typed structs, `context` timeouts [I] | `reqwest` + `serde`: best typed decoding, more verbose, async runtime needed [I] | Built-in `fetch` + zod: very ergonomic [I] | `httpx` + pydantic: very ergonomic [I] | `HttpClient` + System.Text.Json; Native AOT needs source-generated serializers (no reflection) [I] |
| **Journal ids above 2^53** (Spansh/journal id64 exceed 2^53 [V, per ed-mcp's Spansh notes]) | `uint64` / `json.Number`: safe [I] | `u64`: safe [I] | **`JSON.parse` silently loses precision**; needs a BigInt-aware parser, which kayahr/ed-journal uses [D] | Arbitrary-size `int`: safe [I] | `ulong`: safe [I] |
| **Tolerant NDJSON parsing** | `bufio.Reader` line loop + per-line `json.Unmarshal`; skip bad lines. Gotcha: `bufio.Scanner` caps lines at 64 KB unless its buffer is raised [I] | serde per line; strict typing makes unknown or renamed events more work [I] | Trivial [I] | Trivial [I] | Easy [I] |
| **Reading a file the game is writing (Windows)** | `os.Open` uses `FILE_SHARE_READ\|FILE_SHARE_WRITE`, so concurrent reads work; no `FILE_SHARE_DELETE`, so keep handles short [V source; I consequence] | Default share mode allows read/write/delete [I] | libuv shares read/write/delete [I] | CRT `open` shares read/write [I] | Gotcha: `File.OpenRead` uses `FileShare.Read`, so you must pass `FileShare.ReadWrite` or hit a sharing violation [I] |
| **Embedded SQLite (later)** | `modernc.org/sqlite` v1.64.0 (2026-12-01): "Pure-Go SQLite, no cgo", windows/amd64 supported [V]; `ncruces/go-sqlite3` v0.38.2 (Wasm, pre-1.0) [V]; `mattn/go-sqlite3` v1.14.53 needs cgo, so gcc on Windows [V] | `rusqlite` with `bundled` compiles C via MSVC [I] | `node:sqlite` built in; `bun:sqlite`; `better-sqlite3` is a native add-on [I] | Standard-library `sqlite3` [I] | `Microsoft.Data.Sqlite` (native library) [I] |
| **Build and test tooling on Windows** | `winget install GoLang.Go`, then `go test` works out of the box. `-race` needs cgo, so a C compiler [I] | rustup + VS Build Tools (several GB), slow compiles [I] | Node + npm/pnpm + vitest [I] | uv + pytest [I] | dotnet SDK + VS C++ workload for AOT [V] |
| **AI coding-assistant fit** | Good: small language, fast compile/test loop, gofmt [I] | Good, but borrow-checker loops cost iterations [I] | Very good; largest corpus with Python [I] | Very good; benchmark bias toward Python [D] | Good [I] |
| **Owner familiarity** | Very familiar (decisions.md) [V] | Unknown [I] | Unknown [I] | Unknown [I] | Unknown [I] |

### 1.2 Notes on the memory and startup numbers

- **No rigorous idle-memory comparison exists.** I found no controlled benchmark of idle stdio MCP servers across these languages. The memory figures come from blog posts and third-party benchmarks, each with different hardware, SDK versions and methods:
  - About 45 MB for an idle TypeScript server versus about 12 MB for Rust/rmcp [D, HackerNoon].
  - About 8 MB for Go versus about 45 MB for Node 20, and about 22 MB for Bun [D, kubaik blog].
  - Under load: 57 MB Node, 8.6 MB Go, 2.7 MB Rust [D, Medium].
  - 18 MB for Go over HTTP under load [D, thiagomendes benchmark].
- **The startup figures are my own estimates [I]**, from general runtime characteristics. I could not measure them because neither Go, Node nor Python is installed on this PC.

### 1.3 Where the differences are too small to matter

- **Memory.** Even Node's ~50 MB is about 0.15% of a 32 GB gaming PC. It is also small next to the Claude Desktop Electron app that hosts it [I]. The game will not notice the difference between 8 MB and 60 MB.
- **CPU.** A stdio server spends nearly all its time blocked in a read on stdin, which costs about zero CPU in every runtime [I].
  - What could cost CPU is what the server *does*: polling, file watchers, or re-parsing every journal on every call.
  - Design (section 3.4) matters more than language.
- **Startup.** Claude Desktop starts servers at app launch [V], and Claude Code starts them at session start [V]. A 1-second Python start would be noticeable; 10 ms versus 200 ms would not [I].

### 1.4 What actually separates the candidates for this project

1. **Distribution.**
   - Go, Rust and .NET AOT each produce one native `.exe`.
   - TypeScript is the only option that needs no binary at all inside a `.mcpb`, because Claude Desktop bundles Node [V]. This is why Anthropic recommends Node for bundles [V].
   - For Claude Code, and for a GitHub release download, a single `.exe` is simpler than "install Node" [I].
2. **Building on macOS for Windows.** The owner normally develops on macOS (decisions.md) [V].
   - Go cross-compiles a Windows `.exe` with no extra toolchain [I].
   - Rust can, with extra tooling [I].
   - .NET Native AOT cannot [V].
   - Keeping Go free of cgo preserves this. That rules out `mattn/go-sqlite3` and favours `modernc.org/sqlite` [V/I].
3. **Correctness traps in the data.**
   - Spansh and journal 64-bit ids exceed 2^53 [V, per ed-mcp's research notes]. Go, Rust, C# and Python handle them natively. TypeScript needs care [I].
   - On Windows, .NET's default `FileShare` is the classic trap for reading a file another process is writing [I].
   - Go's `os.Open` does not request `FILE_SHARE_DELETE` [V]. Open, read and close quickly so a rename or replace of Status.json or Cargo.json by the game is never blocked [I].
4. **Antivirus.** The Go FAQ calls false positives for Go binaries "a common occurrence, especially on Windows" [V]. Unsigned native binaries from any language can also trigger SmartScreen when downloaded [I].
   - Mitigation: publish checksums, build reproducibly, and consider code signing if the project is published widely [I].
5. **Prior art lives in TypeScript and Python** (section 5) [V]. Forking ed-mcp would favour TypeScript. A fresh build does not.

---

## 2. MCP specification and SDKs

### 2.1 The current spec revision: 2026-07-28 [V]

The previous revision was 2025-11-25.

#### Major changes

- **Stateless protocol.**
  - The `initialize` / `notifications/initialized` handshake is removed.
  - Every request carries `_meta` with `io.modelcontextprotocol/protocolVersion` and the client's capabilities.
  - A version mismatch returns `UnsupportedProtocolVersionError`.
- **`server/discover`** is a new method that servers MUST implement. On stdio it doubles as the client's probe for backward compatibility.
- **No protocol-level sessions** and no `Mcp-Session-Id` header. `tools/list` MUST NOT vary per connection.
- **`subscriptions/listen`** replaces the HTTP GET stream and `resources/subscribe`.
- **Removed:** `ping` and `logging/setLevel`. The log level is now set per request.
- **Tasks** moved out of the core into an extension.
- **Multi Round-Trip Requests (MRTR)** replace server-initiated requests such as elicitation, sampling and roots.
- Results carry a required **`resultType`** field.
- SSE resumability is removed.

#### Minor changes

- Servers SHOULD return tools in a **deterministic order**, which helps prompt-cache hit rates.
- List results carry **`ttlMs` and `cacheScope`**.
- `inputSchema` and `outputSchema` accept any JSON Schema 2020-12 keywords, and **`structuredContent` can be any JSON value**.
- The "resource not found" error code changes from `-32002` to `-32602`.

#### Deprecated

- Roots, Sampling and Logging. The spec's advice: pass directories through tool parameters or configuration, and "log to stderr" on stdio.
- The HTTP+SSE transport.
- Dynamic Client Registration.
- A 12-month minimum deprecation window now applies.

#### What matters for a tool-only local stdio server

| Spec feature | Relevance |
|---|---|
| `tools/list`, `tools/call`, `isError` tool execution errors | **Core** [V] |
| `inputSchema`, with enums and defaults; `"additionalProperties": false` recommended for tools without parameters | **Core** [V] |
| `outputSchema` + `structuredContent`; the spec says a tool returning structured content "SHOULD also return the serialized JSON in a TextContent block" | **Useful** [V] |
| Tool annotations: `readOnlyHint` (default false), `destructiveHint` (default true), `idempotentHint` (default false), `openWorldHint` (default true) | **Set these.** All our tools are read-only [V] |
| `title`; server `instructions`, now in `DiscoverResult` | **Useful.** Claude Code uses instructions to decide when to search for your tools [V] |
| Deterministic tool order | **Free to do** [V] |
| stdio framing (newline-delimited JSON, nothing but MCP on stdout, logs on stderr) and exiting when stdin closes | **Core** [V] |
| Resources and prompts | Optional. Prompts could offer canned workflows; skip for v1 [I] |
| Elicitation/MRTR, tasks, subscriptions, sampling, roots, OAuth, Streamable HTTP | **Not needed** [I] |

### 2.2 SDK status

#### Go: official `modelcontextprotocol/go-sdk`

- **Latest version: v1.9.0.** Tagged 2026-11-17, with a GitHub release on 2026-11-30 [V].
  - The release notes say it is a hardening release that "adds no new protocol revision: `2026-07-28` remains the newest version the SDK negotiates" [V].
  - Earlier: v1.8.0 on 2026-09-14, v1.7.0 on 2026-07-27, and v1.0.0 on 2025-09-30 [V].
- **Repository:** 5,423 stars, 78 open issues, pushed 2026-12-01 [V]. "Maintained in collaboration with Google" [V]. New contributions are Apache-2.0 and existing code is MIT [V]. Requires Go 1.25 or later in go.mod; new releases target only supported Go versions [V].
- **Stability:**
  - Tier 1 [V].
  - `docs/rough_edges.md` lists API mistakes that "can't be addressed without breaking backward compatibility, but we'll revisit them for v2". In other words, it makes a v1 compatibility promise [V].
  - `MCPGODEBUG` flags let you revert individual behaviour changes for a deprecation period [V].
- **Protocol support:** v1.7.0 and later support 2026-07-28, 2025-11-25 (client-side OAuth experimental), 2025-06-18, 2025-03-26 and 2024-11-05 [V]. Both the handshake and stateless lifecycles are handled transparently [V].
- **Features [V]:**
  - Tools, resources (including subscriptions) and prompts.
  - A generic `mcp.AddTool` that infers input **and output** schemas from Go types, validates arguments, and fills both `StructuredContent` and `Content`. A Go error becomes `IsError`.
  - List-changed notifications, MRTR (automatically adapted for legacy clients), cacheable list results, completion, logging and pagination.
  - Transports: stdio, Streamable HTTP (including a stateless mode), legacy SSE, command and custom.
  - A Skills extension.
  - Release notes mention stricter, exact JSON number decoding with no `float64` rounding, which helps with 64-bit ids [V].
- **Gap:** I found no `recover()` around handlers in the server code I read. Add a receiving middleware that turns a panic into an `isError` result [I].

#### Go: community `mark3labs/mcp-go`

- **Latest version: v1.7.0.** Tagged 2026-11-27, released 2026-11-30 [V]. Earlier: v1.6.0 on 2026-11-19, v1.5.0 on 2026-10-30, and v1.0.0 on 2026-09-02 [V].
- **Repository:** 9,275 stars, MIT, 63 open issues, pushed 2026-12-01 [V]. Requires Go 1.25.5 [V].
- **Protocol support.**
  - In code, `mcp/version.go` sets `LATEST_PROTOCOL_VERSION = ProtocolVersion20260728` at v1.5.0 and v1.7.0, with 2025-11-25 back to 2024-11-05 as legacy versions. The source also has `discover.go` and `mrtr.go` [V].
  - The README still says it implements 2025-11-25, so the docs are stale [V].
  - The README banner says it is "under active development … some advanced capabilities are still in progress" [V].
- **Features [V]:**
  - `WithOutputSchema[T]()`, `NewStructuredToolHandler`, and annotation helpers such as `WithReadOnlyHintAnnotation`.
  - `server.WithRecovery()` for panics.
  - stdio, SSE and Streamable HTTP transports; tasks; per-session tools.
- **Assessment.** More stars and faster feature velocity. It is not an official SDK, has no tier, and documents no breaking-change policy [I]. The one Go Elite server, ed-assist, uses it [V].

#### Rust: `rmcp` (official)

- 3.12.0, released 2026-11-26 [V]. The project releases roughly weekly: 3.11.0 on 11-17 and 3.10.0 on 11-12 [V]. 57.9 M downloads [V]. 4,179 stars [V]. Tier 1 [V].
- README: it "implements the stable MCP `2026-07-28` specification while remaining fully compatible with the `2025-11-25` release and earlier" [V].
- `#[tool]`, `#[tool_router]` and `#[tool_handler]` macros; stdio and stateless Streamable HTTP [V].
- The major version is high and changes often [V]. Expect API churn [I].

#### TypeScript (official)

- **v2** is the "stable release line, implementing the 2026-07-28 MCP spec". It is published as the split packages `@modelcontextprotocol/server`, `/client` and `/core` at 2.4.0 (2026-10-23). v2 was released on 2026-07-27 [V].
- **v1.x** (`@modelcontextprotocol/sdk` 1.32.2, 2026-10-23) gets bug and security fixes "for at least six months after the v2 release", so until roughly late January 2027 [V]. Its `LATEST_PROTOCOL_VERSION` is 2025-11-25 [V].
- Runs on Node, Bun and Deno. Uses Standard Schema (zod v4, Valibot, ArkType). Apache-2.0. 13,857 stars. Tier 1 [V].

#### Python (official)

- `mcp` 2.3.0, released 2026-10-02 (2.0.0 on 2026-07-28; 1.x still patched, with 1.30.0 on 2026-09-07). Requires Python 3.10 or later. 25,036 stars. MIT. Tier 1 [V].
- v2 "speaks the 2026-07-28 revision … without stranding the clients you already have" [V]. `FastMCP` is renamed `MCPServer` [V].
- An unhandled exception becomes a sanitized `-32603` error. For errors the model should see, return `CallToolResult(is_error=True)` [V].

#### C# (official)

- NuGet `ModelContextProtocol` 2.4.0, released 2026-11-07. Apache-2.0. 4,670 stars. Tier 1 [V].
- Packages: Core, the main package, AspNetCore, and Extensions.Apps, .Skills and .Tasks [V].
- I did not locate a protocol-version statement.

#### Tier 1 requirements [V]

- 100% pass rate on the conformance tests.
- New protocol features delivered before a new spec release.
- Issue triage within 2 business days and P0 fixes within 7 days.
- A stable release with a documented breaking-change policy.

---

## 3. How Claude clients run a local stdio server

### 3.1 Claude Desktop (Windows)

#### Configuration

- **Where the docs say it is.** Settings → Developer → Edit Config opens `claude_desktop_config.json`. The documented Windows path is `%APPDATA%\Claude\claude_desktop_config.json` [V, MCP docs].
- **Where it actually is on this PC [V, local check].**
  - Claude is installed as an MSIX package (`Claude_pzs8sxrjxfjjc`).
  - `%APPDATA%\Claude` contains only a marker file, `.user-data-left.claude_pzs8sxrjxfjjc`.
  - The live config is at `%LOCALAPPDATA%\Claude-Data\claude_pzs8sxrjxfjjc\claude_desktop_config.json`. It currently has no `mcpServers` key.
  - **Use the Edit Config button rather than a hard-coded path** in install instructions.
- **Format [V]:**
  ```json
  { "mcpServers": { "elite": { "command": "C:\\path\\elite-mcp.exe",
                               "args": ["--journal-dir", "C:\\Users\\me\\Saved Games\\Frontier Developments\\Elite Dangerous"],
                               "env": {} } } }
  ```
  Use absolute paths [V]. You must fully quit and restart Claude Desktop after changing the config [V].

#### Lifecycle

- **Start.** The docs say the config makes Claude Desktop "automatically start the … Server whenever you launch the application" [V].
- **Process model.** No official document says whether there is one process per app or one per conversation. The likeliest reading is one process per configured server per app instance, shared across conversations, since start-up is tied to app launch [I].
- **Crashes.** A GitHub issue (anthropics/claude-code#84363, 2026-08-06, macOS, closed "not planned") reports that when a stdio server's process dies, Claude Desktop shows it as "disconnected" and **does not re-spawn it** until the app is fully quit and relaunched [D]. The spec says clients SHOULD restart crashed servers [V], but you cannot rely on that here.
- **Shutdown** (corrected 2026-12-02). How Claude Desktop stops a local server is undocumented [I]. The spec says a client SHOULD close stdin and then terminate the process [V], but nothing confirms Desktop does so, and Claude Code on Windows killed the process tree without closing stdin until v2.1.296 [V]. Assume the process may be terminated without warning and keep no state that needs a clean shutdown.
- **Unverified:** whether closing the window leaves Claude running in the tray with servers alive.

#### Environment and working directory

- The docs' troubleshooting tip for ENOENT errors and `${APPDATA}` on Windows says to add `APPDATA` to `env` [V]. That implies the child environment is not a full copy of the user's [I].
- The working directory (corrected 2026-12-02): since v18.19841.1 (2026-12-01) Claude Desktop starts local servers in a fixed folder, which on Windows is `System32` for MSIX installs or else Claude's program folder [V, Desktop changelog]. This PC runs the MSIX package at that version, so the folder is `C:\Windows\System32` [V local].
- **Pass everything as arguments or `env`, and never rely on the working directory** [V for Desktop, per its changelog: "Use full paths for files that a server's configuration names"]. Claude Code's docs point the same way (section 3.2).

#### Logs and debugging

- `%APPDATA%\Claude\logs\mcp.log` holds connection logging, and `mcp-server-<NAME>.log` holds **the server's stderr** [V docs].
- On this MSIX install there is a `logs` folder under `Claude-Data\claude_pzs8sxrjxfjjc\`, but it was last written 2026-08-22, so the current location is unclear [V local].
- Extension logs appear in the Extensions settings panel [V, support article].
- Debug a server standalone with the MCP Inspector (`npx @modelcontextprotocol/inspector`) [D].

#### Protocol revision

- Anthropic's 2026-07-28 post says support "is being rolled out across Claude products", with no per-product detail [V].
- A third-party compatibility matrix (Zuplo, checked 2026-07-31) lists Claude Desktop's stdio support as "Partial", still using `initialize` [D].
- **Current Desktop behaviour is unverified.** That is one more reason to use an SDK that speaks both eras.

### 3.2 Claude Code [V, code.claude.com/docs/en/mcp unless noted]

#### Configuration

- `claude mcp add [--scope local|project|user] [--env K=V] <name> -- <command> [args...]`.
- **Scopes:**
  - `local` (the default): stored in `~/.claude.json` under `projects.<path>.mcpServers`.
  - `project`: `.mcp.json` in the repository root, shareable.
  - `user`: `~/.claude.json`.
- `command`, `args`, `env`, `url` and `headers` expand `${VAR}` and `${VAR:-default}`.
- `CLAUDE_PROJECT_DIR` is set in the server's environment so that, in the docs' words, a server can resolve project-relative paths "without depending on the working directory" (quotation corrected 2026-12-02).
- A native `.exe` needs no `cmd /c` wrapper. That wrapper only matters for `npx` [I].

#### Lifecycle

- Stdio servers are connected for the session and disconnected at session end.
- **On Windows, Claude Code closes the server's stdin, then kills the process tree if it is still running 300 ms later.** Since v2.1.296; before that it killed the tree immediately.
- A crashed server shows as failed; use `/mcp` → Reconnect. In `claude -p` runs it restarts on the next call.
- **Timeouts:**
  - `MCP_TIMEOUT` for startup.
  - `MCP_TOOL_TIMEOUT` defaults to about 28 hours.
  - Stdio idle timeout `CLAUDE_CODE_MCP_TOOL_IDLE_TIMEOUT` is 30 minutes.
  - Calls running longer than 2 minutes move to the background automatically.

#### Protocol, from the Claude Code changelog [V]

- v2.1.292 changed local stdio connections "to negotiate protocol version 2026-07-28 by default on every install". `MCP_PROTOCOL_NEGOTIATION=legacy` opts out.
- v2.1.238 fixed "stdio MCP servers receiving a `server/discover` request before `initialize`, forcing lazy servers to start their backend on every session open". This shows Anthropic expects servers to be lazy.

#### Output and description limits (they shape tool design)

| Limit | Value |
|---|---|
| Warning shown | Tool output over **10,000 tokens** |
| `MAX_MCP_OUTPUT_TOKENS` default | **25,000 tokens** |
| Text result saved to a file and replaced by a path | Over **50,000 characters**, unless the tool sets `_meta["anthropic/maxResultSizeChars"]` (ceiling 500,000) |
| `isError` text over about 11,000 characters | Keeps only the first and last 5,000 characters |
| Tool search | On by default: MCP tools are deferred and found on demand |
| Server instructions and descriptions of upfront tools | Cut at **4,096 characters** |
| Descriptions of tools loaded through tool search | Cut at **16,384 characters** |
| Load a tool upfront instead of deferring it | `_meta["anthropic/alwaysLoad"]` |

#### Debugging

`/mcp`, `claude mcp list`, `claude mcp get <name>` (shows an `Issue:` line on failure), and `claude --debug-file <path>`. `claude mcp add-from-claude-desktop` works only on macOS and WSL.

### 3.3 One-click packaging: MCP Bundles (`.mcpb`, formerly `.dxt`) [V]

#### Status

- `.mcpb` is a zip of a local stdio server plus `manifest.json`. The format was renamed from DXT, and the CLI is now `@anthropic-ai/mcpb` (2.1.2).
- Spec repository: `modelcontextprotocol/mcpb`, 2,192 stars, last pushed 2026-05-26. Manifest schemas exist for v0.1 through v0.4, and the docs' examples use `"manifest_version": "0.3"`, or `"0.4"` for `uv`.
- **Install:** double-click, drag the file into the app, or Settings → Extensions → Advanced settings → Install Extension. The newer layout is Settings → Desktop app → Extensions → Manage → Advanced settings → Extension Developer. Installation is per user.
- **The Claude directory "no longer accepts MCPB submissions"**, and its desktop-extension listings are deprecated. Distribution through the directory now goes through plugins. Private distribution of `.mcpb` files is unaffected.
- Plan availability (corrected 2026-12-02): any claude.ai account can install a `.mcpb` in Claude Desktop unless an organisation admin has turned extensions off. Team and Enterprise only add organisation uploads and allowlists [V, claude.com/docs/connectors/custom/add-unlisted].

#### Native binaries are supported

- `server.type` can be `node`, `python`, `binary` or `uv` (v0.4 and later).
- `binary` is described as a "Pre-compiled executable … Completely self-contained (no runtime requirements)".
- "For binaries, apps will automatically append `.exe` on Windows". `mcp_config.platform_overrides.win32` is also available.
- The README advises static linking, which Go gives by default [V/I].

#### Required manifest fields

`manifest_version`, `name`, `version` (semver), `description`, `author` (with `name`) and `server` (with `type`, `entry_point` and `mcp_config` holding `command`, `args` and `env`).

**Useful optional fields:**
- `display_name`, `icon` (512×512 PNG recommended), `repository`, `license` and `keywords`.
- `tools[]`, a static list of tools.
- `compatibility`, with `platforms` set to `["win32"]` and `claude_desktop` set to a minimum version.
- **`privacy_policies`**, "Required when the extension connects to external services … that process user data". The tools send system names and coordinates to Spansh, EDSM and Ardent, so list their policies [I].

#### User configuration

`user_config.<key>` takes:
- `type`: `string`, `number`, `boolean`, `directory` or `file`.
- `title`, `description`, `required`, `default` (variables allowed), `multiple`, `sensitive` and `min`/`max`.

Sensitive values are stored in Windows Credential Manager. Values are substituted into `args` or `env` as `${user_config.KEY}`. Path variables are `${__dirname}`, `${HOME}`, `${DESKTOP}`, `${DOCUMENTS}`, `${DOWNLOADS}` and `${/}`. **There is no Saved Games variable.**

#### Sketch for this project [I]

```json
{
  "manifest_version": "0.3",
  "name": "elite-mcp", "display_name": "Elite Dangerous", "version": "0.1.0",
  "description": "Elite Dangerous searches (Spansh/EDSM/Ardent) and journal state",
  "author": { "name": "…" },
  "server": {
    "type": "binary",
    "entry_point": "server/elite-mcp",
    "mcp_config": {
      "command": "${__dirname}/server/elite-mcp",
      "args": ["--journal-dir", "${user_config.journal_dir}"]
    }
  },
  "user_config": {
    "journal_dir": {
      "type": "directory", "title": "Journal folder", "required": false,
      "description": "Folder containing Journal.*.log and Status.json. Leave empty to auto-detect.",
      "default": "${HOME}/Saved Games/Frontier Developments/Elite Dangerous"
    }
  },
  "compatibility": { "platforms": ["win32"] }
}
```

When the setting is left empty, resolve the folder with `golang.org/x/sys/windows.KnownFolderPath(FOLDERID_SavedGames, 0)`. That function exists [V], and it handles users who have moved their Saved Games folder [I].

### 3.4 Design consequence: assume an on-demand process and keep work lazy

- **Claude Desktop probably keeps the server alive for the app's lifetime.** That can be hours, start before the game, and outlast several game sessions [I, from "started at app launch" V]. It may not restart the server if it crashes [D].
- **Claude Code starts a fresh process per session** and kills it at session end [V]. It also expects lazy servers [V, changelog].
- **So a long-lived process is likely but not guaranteed. Design for either case [I]:**
  1. **No background watcher is needed.** Everything the tools need is on disk: journal files are append-only NDJSON, and the companion files (Status.json, Cargo.json, ShipLocker.json, NavRoute.json and so on) are small.
     - Each call re-reads the companion files (open, read, close, and retry once if a file is empty or truncated mid-write).
     - Each call reads the current journal from a cached byte offset, keyed by path, size and modification time. Fall back to a full re-scan when the file identity changes.
     - This gives the speed of a watcher with none of its wake-ups, Windows `ReadDirectoryChangesW` edge cases or lifecycle bugs.
     - A watcher remains possible later inside Claude Desktop, but nothing in the planned features needs push updates.
  2. **Start fast.** Do no network calls or journal scans at startup. Answer discovery or `initialize` immediately.
  3. **Never crash.** Recover panics in handlers, turn every failure into an `isError` result, and never call `os.Exit` on a tool error.
  4. **Exit promptly on stdin end-of-file** [V spec]. Log only to stderr [V].
  5. **Keep caches optional.** Use an in-memory TTL cache for API responses; a SQLite cache is a later option. The server must stay correct with a cold cache.

---

## 4. Tool-design guidance

Sources:
- Anthropic, "Writing effective tools for AI agents—with agents", 2025-09-11 [V].
- Claude API docs, "Define tools" [V].

Note (2026-12-02): the items below take their substance from these sources, and the spot-check confirmed the substance. Five phrases shown in quotation marks from the Anthropic article are paraphrases, not its exact words: "thin wrappers", "can measurably change results", "Too many or overlapping tools distract agents", the pagination sentence, and "correctly formatted input examples". Do not cite them as quotations.
- MCP spec 2026-07-28, tools page and schema [V].
- Claude Code MCP docs [V].

The applications to `elite-mcp` are my own suggestions [I].

1. **Few, workflow-shaped tools. Prefer search over list.**
   - Anthropic: avoid "thin wrappers" that mirror API endpoints. Consolidate chained calls (their examples are `schedule_event` and `get_customer_context`). "Too many or overlapping tools distract agents."
   - The Claude API docs: "Consolidate related operations into fewer tools", for example by using an `action` parameter.
   - *Application:* one search tool per question type the owner asks: stations by service, bodies, commodity markets, ships and modules. Plus a small number of journal tools: location and ship, inventory, engineering progress or blueprint gap, missions/ranks/fleet. About 6–10 tools in total, not 50.
   - The Glama review of ramgarden/ed-mcp graded it C for "too many tools" and overlapping names [D].
2. **Naming.**
   - Prefix tools by service or resource (`asana_projects_search`). Anthropic says prefix versus suffix "can measurably change results" and suggests evaluating both.
   - The Claude API accepts tool names matching `^[a-zA-Z0-9_-]{1,128}$`. **No dots**, even though MCP allows them. Use snake_case.
   - Use unambiguous parameter names (`user_id`, not `user`). *Application:* `reference_system`, `max_distance_ly`, `min_landing_pad`.
3. **Descriptions are the biggest lever.**
   - The Claude docs call this "by far the most important factor". Cover what the tool does, when to use it and when not to, what each parameter means, and the caveats. "Aim for at least 3–4 sentences".
   - Write "for a new hire": make implicit domain knowledge explicit [V Anthropic].
   - Keep critical words near the start: Claude Code's tool search matches only the first part of a description, and descriptions are cut at 4,096 or 16,384 characters [V].
   - Write **server instructions**, sent in `DiscoverResult` or `initialize`. Say what tasks the server handles and when Claude should look for its tools. Tool search makes this matter more [V].
4. **Input schemas.**
   - Use strict schemas and enums for closed sets. The docs' own example uses `enum` [V].
   - *Application:* station services, pad size, economy, ring type, body type and sort order become enums; use sensible defaults and `additionalProperties: false`.
   - MCP has no `input_examples` field (that is a Claude API feature). Put one or two example calls inside the description [I].
   - The server MUST validate all inputs [V spec].
5. **Pagination and result size.**
   - "Use pagination, range selection, filtering, and truncation with sensible default values". Claude Code caps output at 25,000 tokens by default [V].
   - Stay well under 10,000 tokens to avoid the warning, and under 50,000 characters to avoid results being moved to a file [V].
   - When results are truncated, tell the model how to narrow the query [V].
   - *Application:* default `limit` about 10, maximum about 50; return `total` and `next_offset`; sort by distance by default.
6. **Compact, high-signal responses.**
   - Return human-readable names over opaque ids. Anthropic found resolving UUIDs to names or 0-based indexes improved precision [V].
   - Offer a `response_format` enum (`concise` or `detailed`). In Anthropic's Slack example, concise used about a third of the tokens: 72 versus 206 [V].
   - *Application:* include units in field names (`distance_ly`, `arrival_ls`), round numbers, drop unused API fields, and keep id64 only where a follow-up call needs it.
7. **Structured output.**
   - Declare an `outputSchema` and return `structuredContent` that conforms to it. Also include a TextContent block with the serialized result for backward compatibility [V spec].
   - go-sdk's typed `AddTool` produces both from one Go struct [V].
   - Return tools in a deterministic order [V].
8. **Errors that help the model recover.**
   - Bad input, upstream API failures and business-logic problems are **tool execution errors** (`isError: true`) with actionable text. The spec's example names the constraint and the current value [V].
   - Unknown-tool and malformed-request problems are protocol errors [V].
   - Give "correctly formatted input examples" rather than error codes or tracebacks [V Anthropic].
   - *Application:*
     - "No results" is a normal, successful result, ideally with a hint to widen the radius.
     - "System 'Shinrarta Dezra' not found; did you mean 'Shinrarta Dezhra'?" is an error with suggestions.
     - "Spansh returned HTTP 503; retry later or use `source: edsm`" is an error.
     - Keep error text under about 11,000 characters, or Claude Code trims the middle [V].
9. **Annotations.** Set `readOnlyHint: true` on every tool (`idempotentHint` is then ignored: the schema says it is meaningful only when `readOnlyHint` is false). Set `openWorldHint: true` on API tools and `false` on journal tools [V for the meanings and defaults; I for the choice]. Clients treat annotations as untrusted hints, not guarantees [V].
10. **Evaluation-driven iteration.**
    - Build realistic evaluation prompts from the owner's actual questions, such as "nearest material trader for raw materials with a large pad within 50 ly".
    - Track tool calls, tokens and errors, read the transcripts, and refine the descriptions [V Anthropic].
    - This fits the owner's "thorough testing" standard [I].

---

## 5. Prior art

Investigated by a sub-researcher on 2026-12-02. It used about 13 GitHub core API calls, 16 search calls, and checked the registries listed under Sources. Stars, licences and dates come from the GitHub API [V] unless marked otherwise.

### 5.1 Existing Elite Dangerous MCP servers

#### `pilotso11/ed-mcp` — the most mature and the closest match

https://github.com/pilotso11/ed-mcp

- **Basics:**
  - TypeScript on Node 22 or later.
  - 1 star. MIT licence [V].
  - Bundles an Apache-2.0 engineering table from EliteDangerousCore [D].
- **Activity:**
  - Release v0.12.0 on 2026-11-23; last commit 2026-11-28 [V].
  - npm `ed-mcp` 0.12.0, with 3,575 downloads in November [V].
  - Releases include a `.mcpb` [V].
- **Earlier name:** the project was previously called **`inara-mcp`**. Its research notes use a User-Agent pointing to `github.com/pilotso11/inara-mcp` [V]. That is the same name as this project's working folder, which supports the planned rename to `elite-mcp`.
- **SDK:** `@modelcontextprotocol/sdk` ^1.32.1, the v1 line, with zod 4 [V]. It will need to migrate to v2 by about 2027 [I].
- **Coverage: 53 tools [V].**
  - Spansh: station finder by module, ship or service ranked by travel; system; route; commodity prices; trade routes and loops; systems by state.
  - EDSM: commander location and materials.
  - Inara: official API, needs a key.
  - Frontier CAPI: OAuth.
  - Journal: commander and cargo, materials, ship locker and backpack, missions, engineers, exobiology, exploration, events.
  - `station_info`, from Market, Outfitting and Shipyard .json.
  - Plus build planning.
- **Gaps:**
  - No Ardent [V].
  - No Spansh body search [V].
  - Status.json and NavRoute.json apparently not used [I].
- **Quality, from code read [V]:**
  - The HTTP client has a 15-second timeout, one retry on network errors or 5xx, and errors safe to show the user.
  - Tool failures return `isError` results.
  - Tool descriptions are long, with `readOnly`, `idempotent` and `openWorld` annotations.
  - The journal reader handles:
    - a partial last line
    - caching by size and modification time
    - old and new filename formats
    - local filename times versus UTC event times, with daylight-saving ties broken by modification time
  - vitest with large fixture sets; the v0.12.0 release reports 97% coverage.
- **Impression:** high quality but broad [I].

#### `ramgarden/ed-mcp`

https://github.com/ramgarden/ed-mcp

- **Basics:** Python with FastMCP. MIT. 1 star. v0.1.3 on 2026-11-10 [V].
- **SDK:** pins `mcp>=1,<2`, while the current PyPI release is 2.3.0 [V].
- **Coverage:**
  - Spansh systems, stations and bodies search; EDSM; the Inara API; EDDN relay samples.
  - The journal and most companion files [V].
  - About 58 tools [D].
- **Quality:**
  - Blocking `httpx` calls inside FastMCP [V].
  - Errors returned as `{"ok": false}`, not `isError` [V].
  - Re-reads every journal file on each call [V].
  - Glama grades its tools C, citing too many tools and overlapping names [D].
- **Verdict:** a useful map of Spansh body-search parameters; do not fork [I].

#### `Gerifield/ed-assist` — the only Go MCP server

https://github.com/Gerifield/ed-assist

- **Basics:** Go 1.25.5. 2 stars. v1.4.2 on 2026-09-26 [V].
- **No licence:** the GitHub licence field is null and there is no LICENSE file [V].
- **SDK:** mcp-go v1.1.0 [V].
- **Coverage:** 18 tools and 3 resources [V].
  - Status.json flags and Flags2, fuel and pips.
  - A SQLite history of systems.
  - EDSM system, stations, market, factions and bodies.
  - Spansh neutron router.
  - A `send_game_command` tool that injects keypresses, so it is **not read-only**.
  - Context-aware HTTP calls, `_test.go` files, no retries [V].
- **Verdict:** read it as a reference for decoding Status.json flags and for mcp-go wiring. **Do not copy code** while it has no licence [I].

#### Minor and tangential projects [V metadata; D descriptions]

- **`GWLlosa/elite-dangerous-local-ai-tie-in-mcp`:** Python. 3 stars. Stale (2025-11-10). Licence unclear. Journal summaries with a watchdog file watcher.
- **`mzyil/elite-dangerous-mcp-server`:** TypeScript. 0 stars. One Spansh tool. Appears to scrape Inara.
- **`VyacheslavKuchumov/rusty-elite-copilot`:** Rust, rmcp 0.8. No licence.
- **`PanosFilGit/EDGPT`:** Python, MIT. 11 journal and companion-file tools over HTTP for ChatGPT.
- **`tingao/ed-galaxy-mcp`:** Python. Spansh, Inara and CAPI.
- **`IqSantiagow/EliteDangerousMCP`:** Python. EDSM and Spansh markets.
- **`MaverickArcane/EliteLab`:** Python, MIT. About 37 tools covering Spansh, EDSM and the journal; standard library only; CI on Windows.
- **`Left47/EDMC-MCP`:** an EDMarketConnector plugin that writes a state file read by an MCP server.
- **`uruskan/EliteNexus`:** Rust, GPL-3.0, 49 stars. A companion app with an opt-in read-only MCP.
- **`jossessrm/Ocellus`:** scrapes inara.cz. **Avoid.**
- **`ShipBit/wingman-ai`:** 226 stars, GPL-3.0. An MCP client; its paid plans include a closed-source hosted Elite MCP server [V README].

#### Registries

- No Elite Dangerous server is listed in the official MCP registry, mcp.so, PulseMCP, the awesome-mcp-servers lists, or Anthropic's connector directory [V].
- Glama lists ramgarden, mzyil, GWLlosa, EDGPT and ed-corai [V].
- Smithery and mcpservers.org could not be checked [D].

#### Name check [V]

- npm `elite-mcp` is unclaimed.
- GitHub `natyavidhan/elite-mcp` is an unrelated fitness-tracker MCP server with 0 stars.

### 5.2 Related assistants

- **COVAS:NEXT** (https://github.com/RatherRude/Elite-Dangerous-AI-Integration)
  - Python with an Electron front end. MIT. 128 stars. v4.4.2 on 2026-11-01. Pushed 2026-12-01 [V].
  - **No MCP** [V].
  - Its LLM function tools `station_finder`, `system_finder` and `body_finder` POST to Spansh's `/api/{stations,systems,bodies}/search` [V].
  - The schemas are well designed for an LLM [V]:
    - fuzzy matching against known commodity, ship and module names
    - relative freshness filters such as `now-Nd`
    - trimmed responses
  - It has about 40 journal "projections" [V], in `src/lib/actions/actions_web.py`.
  - **The best source of LLM-oriented search schemas** (MIT).
- **EDCoPilot:** freeware with an EULA; no public source found; no LLM or MCP features seen [D].
- **EDDI:** C#, 536 stars. An established journal monitor, not an LLM tool [V].
- **`pilotso11/ed-chat`:** a Claude chat overlay for Elite, MIT [V]. Not read.

### 5.3 Client libraries and data sources

- **Go:** no maintained, typed journal, Spansh, EDSM or Ardent client exists [V].
  - `pbxx/edjm-go`: untyped, last commit 2025-07.
  - `BenJuan26/elite`: last commit 2023.
  - `CmdrVasquess/eddnc`: archived 2026-01.
  - `jdbaldry/spansh`: last commit 2022.
- **TypeScript:**
  - `kayahr/ed-journal`: MIT. npm 3.9.1, published 2026-03-29; repository pushed 2026-11-07. Typed events, BigInt ids, watches the companion files, and **publishes JSON Schemas** [V/D].
  - ed-mcp exports a `./journal` entry point [V].
- **Rust:** `ed-journals` 0.14.0, describes itself as a work in progress [V/D].
- **Python:** `pyardent`, the only Ardent client found [V].
- **C#:** `EliteJournalReader` 4.2.5 [V].
- **Data and schemas to borrow:**
  - **Spansh OpenAPI** (`docs.spansh.co.uk/api.openapi.json` v3.3.0; MIT models in `spansh/elite_dangerous_schemas`).
    - Covers only the GET endpoints. The search POST endpoints are not specified [V].
    - `model.openapi.json` can generate Go structs [I].
  - **ed-mcp's `docs/research/spansh.md`** reverse-engineers the search filters [V]:
    - 0-based paging
    - `reference_system`
    - `searchable_fields`
    - ship-name quirks
    - ids above 2^53
    - no rate-limit headers, so space requests by at least 1 s and retry once on 429 or 5xx
    - It also has fixtures.
  - **Ardent API** (`api.ardent-insight.com/v2/`, version 6.4.1 live today) [V]. The README says it enforces no rate limits [D]. The server code is AGPL, which matters only if code is copied.
  - **EDCD/FDevIDs:** CSV files mapping symbols to names. **No licence shown** [V/D].
  - **EDCD/EDDN schemas:** BSD-3-Clause [V/D].
  - **The Frontier Journal Manual:** v38 PDF, last modified 2026-04-28. Its contents were not extracted [V].

### 5.4 Conclusion: adopt, borrow, or build?

- **Adopt as-is:** `pilotso11/ed-mcp` is the only credible candidate.
  - It covers most of the first milestone ("searches first"): Spansh station and commodity searches. It also covers much of the journal state.
  - It is MIT, tested, active and installable as a `.mcpb`.
  - Its gaps (Ardent, body search, Status.json and NavRoute.json) could be contributed upstream.
- **Fork:** nothing is worth forking.
  - ramgarden: quality problems.
  - Gerifield: no licence.
  - The rest are stale, tiny, or scrape Inara.
- **Fresh build: justified, given the owner's stated preferences** [I]:
  - Go.
  - A deliberately small, read-only tool set designed for the owner's questions.
  - Ardent and body search.
  - Engineering standards and module boundaries the owner can review in plans.
- **Borrow for a fresh build:**
  - Spansh filter shapes, pitfalls and fixtures from ed-mcp (MIT, credit it).
  - LLM search-tool schemas and fuzzy name matching from COVAS:NEXT (MIT).
  - Go structs generated from Spansh's `model.openapi.json`.
  - Companion-file and event shapes from the kayahr schemas.
  - Display names from FDevIDs. Confirm licensing, or refer to the files rather than vendoring them.
  - Status flag semantics: read ed-assist and the journal manual, but do not copy ed-assist code.
  - The journal edge cases ed-mcp handles (5.1).

---

## 6. Recommendation

**Build in Go, using `github.com/modelcontextprotocol/go-sdk` v1.9.0** (Go 1.27.x is current [V]; the SDK needs 1.25 or later [V]).

### Build and packaging

- Ship a single `CGO_ENABLED=0` Windows `.exe`, cross-compilable from the owner's Mac.
- Package it two ways:
  1. A `.mcpb` with `server.type: "binary"` and a `directory` user setting for the journal folder.
  2. A plain `.exe` plus a one-line `claude mcp add` command for Claude Code.
- If a cache is ever needed, use `modernc.org/sqlite`, which avoids cgo.

### Why this choice

1. **Footprint is a non-issue for every candidate** (section 1.3). Go's ~10 MB idle memory and ~0 CPU are more than enough.
2. **The owner knows Go.** The owner reviews plans rather than code, so idiomatic, boring Go keeps the gap between plan and code small [I].
3. **Single static binary and trivial cross-compiling from macOS** [I]. .NET AOT cannot cross-compile at all [V], and Rust and Python add friction.
4. **The official SDK fits.** It is Tier 1, has a v1 compatibility promise, speaks both protocol eras, and its typed `AddTool` keeps one source of truth for input and output schemas [V].
5. **The data types fit.** 64-bit ids and Windows file sharing are handled correctly by default, apart from keeping file handles short [V/I].

### Choosing between the two Go SDKs

Prefer the official go-sdk for its governance and stability guarantees. mcp-go is a fine fallback if a needed feature lands there first. Both support 2026-07-28 in code today [V].

### Runner-up: TypeScript with the v2 SDK

Choose it if:
- the owner decides to contribute to or fork ed-mcp; or
- one-click `.mcpb` distribution to non-technical players becomes the main goal, since the bundled Node runtime is officially recommended [V].

Watch two things: id64 precision, and the v1-to-v2 SDK split [V/I].

### Confidence: about 75%

### Main reasons this could be wrong

1. **The real decision may be build versus adopt, not which language.**
   - ed-mcp already does much of what is planned, with good tests and a `.mcpb`.
   - If the owner mostly wants the capability rather than the project, adopting it and contributing Ardent and body search in TypeScript would deliver sooner.
2. **Claude Desktop's behaviour is partly unverified:**
   - its process model
   - whether it respawns crashed servers
   - which protocol revision it negotiates

   None of these change the language choice. They do change how defensive the server must be (section 3.4).
3. **Windows antivirus or SmartScreen friction** with unsigned Go binaries [V FAQ] could push toward the `.mcpb` Node route if the project is published widely.

---

## 7. What I could not verify

- **Claude Desktop's process model:** one process per app or per conversation, and whether servers stay alive while the app sits in the tray. No official source found.
- **Claude Desktop's current MCP protocol revision** and whether its stdio client probes with `server/discover`. Only a vendor post saying "rolling out" and a third-party matrix were found.
- **Claude Desktop's log location on MSIX installs.** The documented `%APPDATA%\Claude\logs` does not exist on this PC. The `Claude-Data` logs folder exists but was last written in August.
- ~~Plan availability for installing `.mcpb` files.~~ Settled 2026-12-02: no plan limit (section 3.3).
- **Measured idle memory and startup for each stack on this machine.** No Go, Node or Python is installed, and I did not install runtimes. The figures are secondary or inferred.
- **The C# SDK's supported protocol revisions.**
- **Elite Dangerous journal details:** contents of the v38 Journal Manual, and how the game writes Status.json (in place, or by replace and rename), which affects the file-sharing advice.
- **Smithery and mcpservers.org listings,** EDCoPilot source availability, and FDevIDs licensing.

---

## 8. Sources

### MCP specification and SDKs

- MCP spec, latest: https://modelcontextprotocol.io/specification/latest
- 2026-07-28 changelog: https://modelcontextprotocol.io/specification/2026-07-28/changelog
- Tools: https://modelcontextprotocol.io/specification/2026-07-28/server/tools
- stdio transport: https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio
- Schema: https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/schema/2026-07-28/schema.ts
- SDK list and tiers: https://modelcontextprotocol.io/docs/sdk and https://modelcontextprotocol.io/community/sdk-tiers
- Go SDK:
  - https://github.com/modelcontextprotocol/go-sdk (README, `docs/server.md`, `docs/protocol.md`, `docs/rough_edges.md`)
  - Releases: https://github.com/modelcontextprotocol/go-sdk/releases
  - https://proxy.golang.org/github.com/modelcontextprotocol/go-sdk/@latest
- mcp-go:
  - https://github.com/mark3labs/mcp-go (README, `mcp/version.go`, `mcp/tools.go`, `server/server.go`)
  - https://proxy.golang.org/github.com/mark3labs/mcp-go/@latest
- Rust SDK: https://github.com/modelcontextprotocol/rust-sdk and https://crates.io/api/v1/crates/rmcp
- TypeScript SDK:
  - https://github.com/modelcontextprotocol/typescript-sdk
  - https://registry.npmjs.org/@modelcontextprotocol/sdk
  - https://registry.npmjs.org/@modelcontextprotocol/server
- Python SDK: https://github.com/modelcontextprotocol/python-sdk, https://py.sdk.modelcontextprotocol.io/whats-new/ and https://pypi.org/pypi/mcp/json
- C# SDK: https://github.com/modelcontextprotocol/csharp-sdk and https://api.nuget.org/v3/registration5-semver1/modelcontextprotocol/index.json

### Claude clients and packaging

- Connect local servers (Claude Desktop): https://modelcontextprotocol.io/docs/develop/connect-local-servers
- Claude Code MCP docs: https://code.claude.com/docs/en/mcp
- Claude Code changelog: https://raw.githubusercontent.com/anthropics/claude-code/main/CHANGELOG.md
- Bringing MCP 2026-07-28 to Claude: https://claude.com/blog/bringing-mcp-2026-07-28-to-claude
- Zuplo compatibility matrix [D]: https://zuplo.com/learn/mcp/compatibility/clients/claude-connectors
- Claude Desktop does not respawn a crashed server [D]: https://github.com/anthropics/claude-code/issues/84363
- MCPB:
  - https://claude.com/docs/connectors/building/mcpb
  - https://github.com/modelcontextprotocol/mcpb (README, MANIFEST.md, schemas)
  - https://registry.npmjs.org/@anthropic-ai/mcpb
- Local MCP servers support article: https://support.claude.com/en/articles/10949351-getting-started-with-local-mcp-servers-on-claude-desktop
- Desktop extensions engineering post: https://www.anthropic.com/engineering/desktop-extensions

### Tool design

- https://www.anthropic.com/engineering/writing-tools-for-agents
- https://platform.claude.com/docs/en/agents-and-tools/tool-use/define-tools (redirected from `implement-tool-use`)

### Stacks

- Go `syscall.Open` on Windows: https://raw.githubusercontent.com/golang/go/master/src/syscall/syscall_windows.go
- Go FAQ, antivirus false positives: https://go.dev/doc/faq
- Go downloads: https://go.dev/dl/?mode=json
- x/sys known folders:
  - https://raw.githubusercontent.com/golang/sys/master/windows/syscall_windows.go
  - https://raw.githubusercontent.com/golang/sys/master/windows/zknownfolderids_windows.go
- Go SQLite drivers:
  - https://pkg.go.dev/modernc.org/sqlite
  - https://proxy.golang.org/modernc.org/sqlite/@latest
  - https://proxy.golang.org/github.com/ncruces/go-sqlite3/@latest
  - https://proxy.golang.org/github.com/mattn/go-sqlite3/@latest
- .NET Native AOT:
  - https://learn.microsoft.com/en-us/dotnet/core/deploying/native-aot/
  - https://learn.microsoft.com/en-us/dotnet/core/deploying/native-aot/cross-compile
- Node SEA: https://nodejs.org/api/single-executable-applications.html
- Node releases: https://nodejs.org/dist/index.json
- Bun executables [D, from search results; the direct fetch returned 404]: https://bun.com/docs/compiler/executables
- Memory figures [D, secondary, indicative only]:
  - https://hackernoon.com/the-mcp-server-nobody-warned-you-about-stdout-errors-and-why-rust-wins
  - https://kubaik.github.io/mcp-servers-why-your-next-tool-should-run-one/
  - https://armantik.medium.com/where-does-rust-land-in-an-mcp-benchmark-i-tried-to-find-out-4695909717b8
  - https://techfuelhq.com/data/mcp-server-bench/
  - https://github.com/thiagomendes/benchmark-mcp-servers
  - https://hypercall-public.github.io/mcpzip/blog/benchmarks
- Language benchmarks for coding agents [D]: https://arxiv.org/abs/2504.02605 (Multi-SWE-bench) and https://swebench.com/multilingual

### Prior art

- Elite Dangerous MCP servers:
  - https://github.com/pilotso11/ed-mcp (with `docs/tools.md`, `docs/research/spansh.md`) and https://registry.npmjs.org/ed-mcp
  - https://github.com/ramgarden/ed-mcp
  - https://github.com/Gerifield/ed-assist
  - https://github.com/GWLlosa/elite-dangerous-local-ai-tie-in-mcp
  - https://github.com/mzyil/elite-dangerous-mcp-server
  - https://github.com/VyacheslavKuchumov/rusty-elite-copilot
  - https://github.com/PanosFilGit/EDGPT
  - https://github.com/tingao/ed-galaxy-mcp
  - https://github.com/IqSantiagow/EliteDangerousMCP
  - https://github.com/MaverickArcane/EliteLab
  - https://github.com/Left47/EDMC-MCP
  - https://github.com/uruskan/EliteNexus
  - https://github.com/ShipBit/wingman-ai
  - https://github.com/jossessrm/Ocellus
  - https://github.com/natyavidhan/elite-mcp (unrelated name clash)
- Assistants:
  - https://github.com/RatherRude/Elite-Dangerous-AI-Integration
  - https://www.razzafrag.com/
- Libraries:
  - https://github.com/kayahr/ed-journal
  - https://github.com/rster2002/ed-journals
  - https://github.com/pbxx/edjm-go
  - https://github.com/BenJuan26/elite
  - https://github.com/CmdrVasquess/eddnc
  - https://github.com/MagicMau/EliteJournalReader
- Data and schemas:
  - https://github.com/EDCD/FDevIDs
  - https://github.com/EDCD/EDDN
  - https://github.com/spansh/elite_dangerous_schemas
  - https://docs.spansh.co.uk/api.openapi.json
  - https://github.com/iaincollins/ardent-api
  - https://api.ardent-insight.com/v2/version
  - https://hosting.zaonce.net/community/journal/v38/Journal_Manual_v38.pdf
  - https://kayahr.github.io/ed-journal/schemas/journal-event.schema.json
- Registries:
  - https://registry.modelcontextprotocol.io/v0/servers?search=elite
  - https://glama.ai/mcp/servers?query=elite+dangerous
  - https://mcp.so/search?q=elite+dangerous
  - https://www.pulsemcp.com/servers?q=elite+dangerous
