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
