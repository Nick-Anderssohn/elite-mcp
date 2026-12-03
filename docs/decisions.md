# Decisions and interview record

Running record of what the project owner has decided. Newest section last. Research reports live in `docs/research/`.

## 2026-12-02 — Project framing

- **Name:** `elite-mcp` (the local folder is `inara-mcp` and stays that way; see the 2026-12-02 "Build fresh in Go" section).
- **Purpose:** a local MCP server so Claude can answer Elite Dangerous questions during play, replacing two manual habits: running filtered searches on Inara by hand, and pasting screenshots of inventory into chat.
- **Inara itself is out of scope.** Its API is write-oriented (pushing commander data in) and exposes no search, market, station or body data, and the site blocks automated access. We will not call Inara's write endpoints and will not scrape the site. The same kinds of data come from other community sources (see `docs/research/data-apis.md`).
- **Two capability areas:**
  1. Filtered searches backed by public community APIs.
  2. Player state read from the local journal files.

## 2026-12-02 — Interview, round 1

| Question | Answer |
|---|---|
| Where is Claude used while playing? | Claude desktop app on the same gaming PC (Windows 11). No phone or second-device access required. |
| Which searches? | All four: station services nearby (material traders, tech brokers, etc.), bodies and planets (elements, signals, rings), commodity markets, ships and modules for sale. |
| Which journal data? | All four: materials and cargo, location and current ship, engineering progress (with "what am I missing for this blueprint?"), missions / ranks / fleet. |
| Audience | Build for the owner first, open source later: configurable paths, licence, install instructions, clean enough to publish. |

## 2026-12-02 — Interview, round 2

| Question | Answer |
|---|---|
| First usable milestone | **Searches first.** Journal state follows. |
| Game content played | All of: ship gameplay, Odyssey on foot, fleet carrier, Powerplay / BGS. |
| Owner's role | Very familiar with Go, but will **not** read the code. Will review plans and designs instead. |

### Engineering standards the owner will hold plans to

- Separation of concerns.
- Low coupling, high cohesion.
- Single source of truth.
- DRY, but never at the expense of low coupling / high cohesion.
- Thorough testing and validation.

Because the owner reviews plans rather than code, plans and designs must be explicit about module boundaries, data ownership and the test strategy.

### Development process

- The owner normally develops on macOS, not Windows. This project is being built on the Windows gaming PC.
- Use the owner's private repo `https://github.com/Nick-Anderssohn/agentic-dev`:
  - workflows `pr-cycle` and `pr-cycle-orchestrator`
  - skill `run-pr-cycles`
- These have only ever been used on macOS. Open question: do they run on Windows unchanged, need edits, or need Windows-specific copies?
- The owner wants to discuss this setup in more detail before it is used.

### Development process — decisions (2026-12-02, later)

- **GitHub repo:** create a private repo `Nick-Anderssohn/elite-mcp`; the owner makes it public when ready to open source.
- **Copilot reviews:** off. Launch `pr-cycle-orchestrator` with `copilot: false`; reviews come from the workflow's own reviewer agents.
- **No fleet system.** The "fleet" parts of `agentic-dev` (fleet skills, hooks and scripts, and the `plan-workstreams` skill, which is part of fleet) will not be used on this project.
- **CI is optional via a new workflow option.** Add an option to the pr-cycle workflows to skip CI, so `elite-mcp` does not need CI set up. The default stays as it is today: poll CI. `elite-mcp` runs will pass the skip option. (Owner, 2026-12-02. This is an edit to `agentic-dev`, alongside the Windows edits from the audit.)
- **Workflow variants:** the standard `pr-cycle` / `pr-cycle-orchestrator` / `run-pr-cycles`, not the `-fable` variants.
- `agentic-dev` is cloned at `C:\Users\nicho\Projects\agentic-dev`. Windows-compatibility findings: `docs/research/dev-workflow-windows.md` (in progress). That report describes a private repo and should be removed or trimmed before this project is made public.

What `run-pr-cycles` implies for how plans are written (from its `SKILL.md`):

- Work is cut into an **ordered set of plan files**, one PR cycle per plan, grouped into meaningful units (each cycle costs a full implement / validate / review loop).
- Each plan states what must be true and where: goal, files and parts that change, contracts (names, signatures, wire shapes), out of scope, acceptance criteria.
- Each plan has a `## Validation` section (exact heading) with numbered command-and-expected-outcome steps, and a `**Promote:** yes/no — why` line.
- Every acceptance criterion maps to a Validation step or a named test.
- All cycles merge into one feature branch `feat/<run-slug>`; a standing `feat/<run-slug>-main` → `main` PR is merged by the owner with a **merge commit** (never squash). Agents never merge to main.
- The skill describes a stable point as needing green CI at the merge commit. The Windows audit (`docs/research/dev-workflow-windows.md`) says CI is recommended rather than required: without it code still merges and promotes, but each cycle idles about 11 minutes. Not yet verified against the workflow code. Superseded by the owner's decision above: a skip-CI option will be added and used for this project, so no CI setup is planned.
- Plan files and the run's state directory must live outside every worktree.

## 2026-12-02 — Build fresh in Go; folder name stays

- **Build, not adopt.** We will not use or contribute to `pilotso11/ed-mcp`. This project is a fresh Go implementation. (Owner, 2026-12-02.)
- **`pilotso11/ed-mcp` is a reference.** Read it to learn how to do specific things, such as making API calls to Spansh (filter shapes, pitfalls, its `docs/research/spansh.md`) and the journal edge cases it handles. It is MIT-licensed: learning from it needs nothing, but if any code or fixtures are copied, credit it and keep its licence notice.
- **Language: Go.** This settles the stack question's language part. The MCP SDK was confirmed later the same day: see "Interview, round 3" below.
- **The local folder stays `inara-mcp`.** Only the GitHub repo needs the name `elite-mcp`. This supersedes the "rename pending" notes above.

## 2026-12-02 — Interview, round 3: workflow setup and MCP SDK

The eight questions from the Windows audit (`docs/research/dev-workflow-windows.md`, section 8), plus the SDK choice.

| Question | Answer |
|---|---|
| How far do the `agentic-dev` edits go, and where are they made? | **Test first, then siblings.** Edit the pieces this project runs (`pr-cycle`, `pr-cycle-orchestrator`, `run-pr-cycles`, `pr-wait.py`) on this PC, on a branch. Prove them with one real cycle on Windows. Then copy the proven shared edits into the other six workflow files (`pr-cycle-fable`, `dev-cycle`, `dev-cycle-fable` and the three matching orchestrators), as the repo's sync rule requires. |
| Path convention | **Fix the check and use `C:/...` paths** (audit edit E1): accept drive-letter paths, reject backslashes with a clear message, and validate every path argument. |
| Which Python | **The python.org build, installed with winget.** If `python3` still reaches the Microsoft Store stub, the owner turns off the two Store app aliases in Windows Settings and a `~/bin/python3` shim is added. |
| Permissions for unattended runs | **Both a project allowlist and auto mode.** Allow rules go in the project's `.claude/settings.json` for the known command families (`git`, `gh`, `go`, `env -C`, `python3` running `pr-wait.py`). Claude drafts them and the owner approves them before they are saved. Sessions also run in auto mode, which the owner sets. |
| Branch protection on `main` | **None.** Rely on the workflow's rule that agents never merge to `main`; the owner merges the standing PR. |
| Which CI checks | Moot: this project runs with the skip-CI option and has no CI. |
| Where plan files live | **A git-ignored `plans/` folder in the project folder**, so the owner can open them in the app. Edits the workflow makes to a plan during a run stay uncommitted. After each run, the as-built plans are copied into `docs/plans/` on the feature branch as the committed record. |
| Copies or symlinks | **Copies.** Re-copy the four files into `~/.claude` and `~/.agentic-dev` after each pull or edit of `agentic-dev`. No Developer Mode. |
| MCP SDK | **The official `github.com/modelcontextprotocol/go-sdk`, v1.9.0.** The plan adds a recover layer, because the SDK does not recover handler panics. |

What follows from these answers:

- Node.js LTS joins the prerequisites: the workflow edits are made on this PC, and `workflows/check-syntax.mjs` needs Node.
- The repo's `.gitignore` must list `plans/`.
- The orchestrator only refuses a plan path inside its per-cycle worktree folder (orch :87–88), so a folder in the main checkout is allowed.

## 2026-12-02 — Repo set up

- The project folder is a git repo on `main`. `origin` is the private repo `https://github.com/Nick-Anderssohn/elite-mcp`. First commit: `5ebca17`.
- Settings read back from GitHub: private; merge commits, squash merges and rebase merges all allowed (GitHub's defaults, left as they are); branches are not deleted on merge; `main` is unprotected; there are no Actions workflows.
- GitHub answered the rulesets query with "Upgrade to GitHub Pro or make this repository public". So the account is on the free plan, and branch protection is not available on this private repo anyway. That fits the decision to have none.
- Files added: `go.mod` (module `github.com/Nick-Anderssohn/elite-mcp`, `go 1.27.0`), `.gitignore` (`plans/`, build output, local Claude settings), `.gitattributes` (LF everywhere), `README.md`, `CLAUDE.md`.
- `core.longpaths true` is set in this repo's own git config, which its worktrees share. It is not set globally.
- With no Go packages yet, `go vet ./...` and `go test ./...` exit 1 ("no packages to vet" / "no packages to test"). `go build ./...` and `gofmt -l .` exit 0. The first cycle must add a package before the four commands in `CLAUDE.md` can all pass.
- No licence file yet: the licence has not been chosen.
- All of `docs/` is in the first commit. So everything listed under "Before the repo goes public" in `docs/status.md` is in the git history as well, and trimming the files later will not remove it.

### Permission allowlist (approved by the owner and saved, 2026-12-02)

The owner approved the rules below as drafted. They are saved in `.claude/settings.json` and committed.

What the Claude Code docs say (`code.claude.com/docs/en/permissions` and `/permission-modes`, read 2026-12-02):

- **An allow rule skips auto mode's check.** In auto mode a command that matches an allow rule runs at once; the classifier never sees it. So each allow rule trades review for speed.
- **`env -C` cannot be allowed narrowly.** Claude Code strips a fixed list of wrappers before matching (`timeout`, `time`, `nice`, `nohup`, `stdbuf`, `command`, `builtin`). `env` is not on it. `Bash(env -C *)` would allow any command at all, and auto mode drops rules of that shape. A form such as `Bash(env -C * go test *)` puts a wildcard before the inner command, which Claude Code warns about at startup.
- **Compound commands** are split on `&&`, `||`, `;`, `|` and newlines, and every part must be allowed.
- **Deny rules match the text as written**, in every mode. They are a backstop, not a boundary: the same action spelled another way gets past them.
- **Auto mode allows a push to `main` by default.** It blocks force pushes by default, but only for commands the classifier sees.
- **`"defaultMode": "auto"` has no effect in a project's settings file.** The owner sets auto mode per session or in `~/.claude/settings.json`.
- Auto mode drops some broad allow rules when it starts (wildcarded interpreters, wrappers followed only by a wildcard, package-manager run commands). Which of the rules below survive is not verified; a dropped rule only means the classifier reviews that command.

The rules, as saved in `.claude/settings.json`:

```json
{
  "permissions": {
    "allow": [
      "Bash(git *)",
      "Bash(gh pr view *)",
      "Bash(gh pr list *)",
      "Bash(gh pr create *)",
      "Bash(gh pr edit *)",
      "Bash(gh pr comment *)",
      "Bash(gh pr review *)",
      "Bash(gh pr checks *)",
      "Bash(gh pr diff *)",
      "Bash(gh run view *)",
      "Bash(gh run list *)",
      "Bash(gh repo view *)",
      "Bash(go build *)",
      "Bash(go vet *)",
      "Bash(go test *)",
      "Bash(go mod *)",
      "Bash(go list *)",
      "Bash(go env *)",
      "Bash(go version)",
      "Bash(gofmt *)",
      "Bash(python3 ~/.agentic-dev/scripts/pr-wait.py *)"
    ],
    "deny": [
      "Bash(git push *--force*)",
      "Bash(git * push *--force*)",
      "Bash(git push -f*)",
      "Bash(git push * -f*)",
      "Bash(git * push -f*)",
      "Bash(git * push * -f*)",
      "Bash(gh repo delete *)",
      "Bash(gh repo edit *)",
      "Bash(gh repo archive *)",
      "Bash(gh repo rename *)",
      "Bash(gh pr merge *--admin*)"
    ]
  }
}
```

How the rules differ from the five families named in round 3, and why:

| Family | In the rules | Reason |
|---|---|---|
| `git` | All of it, plus deny rules for force pushes | The workflow runs `git reset --hard` and `git worktree remove --force` on purpose, and the classifier may block those. The deny rules put back the force-push block that the allow rule removes. They also cover `--force-with-lease`, which the workflow forbids too. |
| `gh` | The read and PR-authoring commands only | `gh pr merge` and `gh api` are left to auto mode's check. `gh pr merge` is the one command that can merge into `main`, and it runs about once per cycle. `gh api` can do anything the token can, including making the repo public. |
| `go` | `build`, `vet`, `test`, `mod`, `list`, `env`, `version`, and `gofmt`, run in the current folder | `go run`, `go install`, `go get` and `go generate` are left to auto mode's check. |
| `env -C` | Left out | No narrow rule exists (see above). So `env -C <worktree> go test ./...`, the form the workflow agents use, goes through auto mode's check. |
| `python3` running `pr-wait.py` | As decided | Matches only the path as the workflow writes it, `~/.agentic-dev/scripts/pr-wait.py`. |

What the rules do not do: nothing in them, and nothing in auto mode's defaults, stops an agent from pushing to `main` or merging the standing PR. That still rests on the workflow's own rule and on `CLAUDE.md`, which the classifier reads.

Checked after saving (2026-12-02): the rules took effect in the running session. Three probes were each refused by a deny rule: `gh repo edit --help`, `git -C . push --force --dry-run origin main` and `git push --dry-run origin main -f`. A normal `git push origin main` still went through. Not checked: whether a new session reports any rule at startup, and which allow rules auto mode keeps active.

## Environment state on the gaming PC (checked 2026-12-02)

- Git 2.56 installed; user name and email configured; credential helper is Git Credential Manager.
- GitHub CLI (`gh`) 2.106.0 installed via winget at `C:\Program Files\GitHub CLI\gh.exe` and signed in as `Nick-Anderssohn` over HTTPS; git can reach private repos.
- Installed with winget on 2026-12-02, after the owner's go-ahead:
  - Go 1.27.4 at `C:\Program Files\Go`.
  - Node.js LTS 26.14.0 at `C:\Program Files\nodejs`.
  - Python 3.14.10 (python.org build, per-user) at `%LOCALAPPDATA%\Programs\Python\Python314`, with the `py` launcher.
- `python3` in Git Bash is a shim at `C:\Users\nicho\bin\python3` that forwards to `py -3`. `~/bin` is first on the Bash tool's PATH, so the shim wins over the Microsoft Store stub and the Store app aliases did not need to be turned off. In PowerShell, `python3` still reaches the stub; use `python` or `py` there.
- The installers added Go, Node and Python to the saved Windows PATH. The owner restarted the Claude app, and `go`, `node`, `npm` and `python3` now resolve by name in the Bash tool (checked 2026-12-02).
- Python's default output encoding here is cp1252, which is why audit edit E4 (UTF-8 in `pr-wait.py`) is needed.
- `winget` is available.
- The project folder is a git repository with the GitHub remote `Nick-Anderssohn/elite-mcp` (see "Repo set up" above).

## Open items

- Choose a licence before the repo is made public.

Current state and ordered next steps are in `docs/status.md`.
