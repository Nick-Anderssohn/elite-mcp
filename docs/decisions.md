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

## 2026-12-02 — Workflow pieces edited and installed (step 7, parts 1 and 2)

### Owner decision made during the work

- **The edits must not break the workflows on macOS.** UTF-8 is what the owner wants on the Mac too. If an edit cannot be made safe for both systems, separate Windows copies of a file are acceptable. (Owner, 2026-12-02.) No separate copy was needed.

### What was done

- `agentic-dev`, local branch `windows-and-skip-ci`, one commit `2f73e07` on top of `5102a9a`. Not pushed, no PR, not merged. (Pushed later, on 2026-12-02: see "Push readiness check".)
- Five files changed: `workflows/pr-cycle.workflow.js`, `workflows/pr-cycle-orchestrator.workflow.js`, `skills/run-pr-cycles/SKILL.md`, `scripts/pr-wait.py`, and `workflows/README.md`. The six sibling workflow files are untouched.
- `node workflows/check-syntax.mjs` and `python3 -m py_compile scripts/pr-wait.py` pass.
- An independent review agent (Opus at `xhigh` effort, as the owner asked) read the diff against the requirements. It found no blocker. Its findings were checked against the code; six were fixed before the commit and the rest are listed under "Left for later".

Change list, by edit ID (line numbers are in the files at `2f73e07`):

| Edit | File and lines | What changed |
|---|---|---|
| E1 | orchestrator 37–49, 56–59, 110–111, 128–132, 152–156 | Every path argument is checked before any agent runs: `stateDir`, each `planPath`, `reportPath`, each `additionalReviewerPaths` entry. Absolute means `/...` or `C:/...`. A backslash is refused with a "use forward slashes" message. |
| E1 | orchestrator 80–93 | The "plan is inside the worktree folder" check treats `/c/...`, `c:/...` and `C:/...` as the same place. |
| E1 | pr-cycle 58–68, 76–82 | The same check for the new `scratchDir` argument. |
| E2 | pr-cycle 69–88, 345, 712, 781, 896, 901, 1024, 1036, 1738 | New optional `scratchDir` argument, default `/tmp`, used at every scratch-file site. |
| E2 | orchestrator 274–278, 732, 736, 1010 | The orchestrator passes `<stateDir>/tmp` to every cycle and writes its own PR body file there. |
| E3 | pr-cycle 182–192; orchestrator 247–256 | Every agent prompt now says: use the Bash tool, never the PowerShell tool or cmd as the shell, write paths with forward slashes, rewrite backslash paths from Glob and Grep. |
| E4 | pr-wait.py 54–59, 215–219 | `gh` output is decoded as UTF-8 and results are printed as UTF-8, whatever the system's default encoding. |
| E7 | SKILL.md 32–33 | The skill says to run its git commands with the Bash tool. |
| Skip-CI | pr-cycle 3–4, 13, 43–56, 1558–1576, 1804–1812 | New `skipCi` argument. When `true`: the CI gate does not run, and the merge step neither waits for CI nor reads it. |
| Skip-CI | orchestrator 3, 5, 11, 133–140, 190–191, 221–222, 421–425, 502, 701–746, 1010–1011, 1044 | `skipCi` is checked and passed to every cycle. The stable-point promoter skips its CI step. The standing PR and the run report say CI was skipped. |
| Skip-CI | SKILL.md 50–52, 93–94, 105–123, 155–156 | The argument, when to pass it, and that validation is then the only gate. |
| Docs | README.md 76, 80, 144–146, 149, 214, 237–238 | The two new arguments, the path rules and the shell rules. |

### Implementation choices (not owner decisions; say so if any should change)

- **Names:** `skipCi` (boolean, default `false`) on both workflows; `scratchDir` (path, default `/tmp`) on `pr-cycle` only. (That was the state at `2f73e07`. Since `f955e8b` all four cycles take `scratchDir`, and the PR `-fable` pair takes `skipCi` too.)
- **What skip means when a repo does have CI:** a red or pending check is not consulted. GitHub's own rules are not bypassed: if the base branch requires a status check, GitHub refuses the merge and the cycle reports `merge-failed`.
- **The CI record stays non-empty.** A skipped cycle reports `skipped by option (skipCi) — CI was neither awaited nor read`. This avoids the trap in the 37-touchpoint list (touchpoint 21).
- **The script, not the agent, records that CI was skipped** for each stable point (`ci_basis: 'skipped'`).
- **Keep `skipCi` the same on every re-invoke of a run.** A summary comment or stable point written by an earlier leg is not rewritten when the value changes.

### What changes on macOS when the new arguments are not passed

Checked with a stub harness that runs the old and the new script with the same mocked agents and compares every prompt, schema, result and log line.

1. Every agent prompt gains the shell-and-paths paragraph (E3). On macOS it restates what agents already do.
2. A run started through the orchestrator puts its scratch files under `<stateDir>/tmp` instead of `/tmp`. A direct `pr-cycle` call still uses `/tmp`.
3. The orchestrator now refuses a relative path or a backslash in `stateDir`, `reportPath` and `additionalReviewerPaths`. It used to pass them through unchecked. The skill has always asked for absolute paths.
4. `pr-wait.py`: none in practice. Python on macOS already uses UTF-8; old and new print byte-identical output in UTF-8 mode. The one difference is that malformed bytes from `gh` are replaced instead of raising an error.

Nothing else differs: the same agents run in the same order, with the same schemas, results and log lines.

One caution for the Mac: because every prompt changed, a run that was paused before this branch is installed and is resumed afterwards with `resumeFromRunId` would redo its agent calls instead of replaying them. Do not install the branch in the middle of a run there.

### Where the audit and the 37-touchpoint list were wrong or incomplete

- **Touchpoint 4** said to leave the waiting rules alone because no CI agent receives them under skip. But the merge agent got its waiting rules only through the CI wait text, and it can still have to wait for GitHub to compute `mergeable`. The skip text now carries its own waiting rules. Found by the review agent.
- **Touchpoint 19** asked only for a new `ci_basis` value. The promoter's `status` list also had to lose `ci-red` and `ci-unverified` in a skip run, or an agent could still return them.
- **Touchpoint 25** said the promotion record needs no change. It did: the script now sets `skipped` itself instead of trusting the agent, including on the path where a cycle reports a merge with no merge commit.
- **E3 as worded** ("never use PowerShell or cmd") could be read as forbidding a `pwsh` or `.cmd` command that a plan's own validation step gives. The paragraph now forbids them only as the agent's shell.
- **E1:** a `/`-rooted path such as `/tmp/run` passes the check on Windows, although the shell and the file tools resolve it to different places there. Rejecting it would break macOS, so the skill and README tell Windows callers to use the drive-letter form.

### Left for later (not done)

- ~~The six sibling workflow files (step 7, part 4).~~ Done later the same day: see "Sibling workflow files synced".
- E5 and E6, and the default-branch half of E7.
- Paths containing spaces are not rejected; the docs say to avoid them.
- `pr-cycle` checks only `scratchDir` itself. Its other path arguments are checked by the orchestrator, not when `pr-cycle` is called directly.
- A CI failure-log file name can contain a character Windows forbids (from the check's name). It cannot happen with CI skipped.
- The README's flow diagrams still describe the default (CI) flow only.

### Installed copies

| From the branch | To |
|---|---|
| `workflows/pr-cycle.workflow.js` | `~/.claude/workflows/pr-cycle.workflow.js` |
| `workflows/pr-cycle-orchestrator.workflow.js` | `~/.claude/workflows/pr-cycle-orchestrator.workflow.js` |
| `skills/run-pr-cycles/SKILL.md` | `~/.claude/skills/run-pr-cycles/SKILL.md` |
| `scripts/pr-wait.py` | `~/.agentic-dev/scripts/pr-wait.py` |

None of the four destinations, nor their folders, existed before. Each copy was compared with the committed file and is byte-identical. `install.sh` was not run: with no arguments it installs every skill, workflow, agent, hook and command in the repo, including the fleet parts this project does not use.

To re-copy after an edit or pull of `agentic-dev`, in the Bash tool:

```sh
cp C:/Users/nicho/Projects/agentic-dev/workflows/pr-cycle.workflow.js ~/.claude/workflows/
cp C:/Users/nicho/Projects/agentic-dev/workflows/pr-cycle-orchestrator.workflow.js ~/.claude/workflows/
cp C:/Users/nicho/Projects/agentic-dev/skills/run-pr-cycles/SKILL.md ~/.claude/skills/run-pr-cycles/
cp C:/Users/nicho/Projects/agentic-dev/scripts/pr-wait.py ~/.agentic-dev/scripts/
```

## 2026-12-02 — Proving cycle run (step 7, part 3)

- **The owner gave the go-ahead** for one proving run with the drafted plan and arguments ("Yes, start it", 2026-12-02), including `Promote: yes`.
- The run completed with no failures. The result, what it did not exercise and what it left behind are in `docs/status.md`, "Proving cycle result".
- The run's worktree was removed afterwards by the proving-cycle session (2026-12-02). Checked here: its folder is gone and the base clone lists no other worktree. Windows did not block the removal. The base clone, the scratch files, the run report, PR #2 and the three branches are still there.
- Whether the proving code is kept was decided on 2026-12-04: it is thrown away (see "The proving code is thrown away" below). The `worktreeSetup` finding was not fixed before the sibling sync; the owner later said it does not matter (see "The Windows edits stay on their own branch").

## 2026-12-02 — Sibling workflow files synced (step 7, part 4)

### Owner decision

- **Sync the six sibling workflow files now.** The owner answered "Yes, sync siblings" (2026-12-02) to the question "Copy the proven edits into the six sibling workflow files now?".

### What was done

- `agentic-dev`, local branch `windows-and-skip-ci`, commit `f955e8b` on top of `2f73e07`. Not pushed, no PR, not merged. (Pushed later, on 2026-12-02: see "Push readiness check".)
- Ten files changed: the six sibling workflow files (`pr-cycle-fable`, `pr-cycle-orchestrator-fable`, `dev-cycle`, `dev-cycle-fable`, `dev-cycle-orchestrator`, `dev-cycle-orchestrator-fable`), the three sibling launcher skills (`run-pr-cycles-fable`, `run-dev-cycles`, `run-dev-cycles-fable`), and `workflows/README.md`.
- The four pieces installed on this PC (`pr-cycle`, `pr-cycle-orchestrator`, `run-pr-cycles`, `pr-wait.py`) did not change. The installed copies were compared again and still match the branch, so nothing was re-copied.
- The siblings are not installed on this PC. This project uses `run-pr-cycles` only.

What each family received:

| Edit | PR `-fable` pair | Dev family (four files) |
|---|---|---|
| E1: path arguments checked before any agent runs | Yes, same as the reference | Yes. `destCheckout` is checked too |
| E2: `scratchDir` on the cycle, `<stateDir>/tmp` from the orchestrator | Yes, same sites as the reference | Yes: validation results, the throwaway base worktree, the merge commit body |
| E3: Bash-only and forward-slash paragraph in every prompt | Yes, identical text | Yes, identical text |
| Skip-CI | Yes, same as the reference | No: the dev family has no CI phase and no stable-point promotion |
| Docs | Skill gains the paths and `skipCi` paragraphs | Skills gain the paths paragraph |

### Implementation choices (not owner decisions; say so if any should change)

- **No `skipCi` in the dev family.** There is no CI wait to skip. A `skipCi` passed to a dev workflow is ignored, as any unknown argument is.
- **`destCheckout` is checked like the other path arguments** in the two dev orchestrators: absolute, and no backslash. Their skills have always asked for an absolute path there.
- **The reference pair was not touched**, so the proven and installed files stay byte-identical. One side effect: the comment in the reference pair names only its partner file as holding the shell paragraph, while the comment in each sibling says all eight files hold it.

### What changes on macOS when the new arguments are not passed

The same three things as for the reference pair, now in all eight files: the shell-and-paths paragraph in every prompt, scratch files under `<stateDir>/tmp` in a run started through an orchestrator, and an orchestrator refusing a relative path or a backslash in a path argument.

One case is new: a dev orchestrator now refuses a `destCheckout` written as `~/...`, `$HOME/...` or a relative path. It used to be passed through unchecked, and a `~` path worked because the shell expanded it. Pass the full path.

The resume caution above now covers all eight workflows: do not install the branch on the Mac in the middle of a paused run.

### How it was checked

- `node workflows/check-syntax.mjs` passes for all eight files.
- Stub harness, 253 checks: for each of the six siblings, the old and the new script run against the same mocked agents and differ only where intended. The same checks pass on the reference pair as a control. Deliberately broken copies fail it.
- An independent review agent (Opus at `xhigh` effort) read the diff against the repo's sync rules and found no defect. It wrote 576 more checks of its own, covering Copilot on, validation-fix rounds, a trunk-sync that merges, a reused worktree, a resume-shaped re-invoke, an orchestrator driving the real cycle script, and Windows-shaped paths. They were run again here after the last edit: all pass.
- One nit from the review was fixed before the commit: a prompt fragment in the dev cycles had the same name as a differently worded one in the PR cycles.
- **Not verified:** no sibling has had a real run, on Windows or macOS. Everything above used mocked agents.

### Found in `agentic-dev`, reported and not fixed

1. **Dev merge step, there before these edits:** the merge prompt in `dev-cycle` and `dev-cycle-fable` gives a `git commit` command with both `-m` and `-F`. Git refuses that combination (confirmed here). The prompt also offers a second `-m` for the body, which works, so an agent can recover. It affects both systems.
2. **`CLAUDE.md` in `agentic-dev`:** its sync section does not yet mention the shell paragraph, the path checks or `scratchDir` as shared parts, or that the dev family takes no `skipCi`. `workflows/README.md` does. The file was left alone because it is the owner's instruction file. **Done later the same day** on the owner's go-ahead: commit `951743e` ("Push readiness check").
3. **Where `worktreeSetup` runs** (finding 1 of the proving run) is still open. The prep prompt is shared, so it applies to all four orchestrators.

## 2026-12-02 — Push readiness check (after step 7, part 4)

The owner doubted the `agentic-dev` branch was ready to push ("i don't think it is ready for me to push yet") and asked for a check with the proving-cycle session.

### What the proving-cycle session answered

It answered from its run's record and changed nothing. Each point below was also checked here against its written report, the run's end report, GitHub and the installed files.

- The run finished cleanly: launched once, never paused, resumed or retried, no gate reached. PR #1 is merged and the standing PR #2 is open.
- Nothing was worked around by hand, by the session or by any agent in the run.
- Nobody edited `agentic-dev` or the installed copies during the run. The four installed files still match the branch byte for byte.
- The owner gave that session no instruction about pushing.
- Its run used `2f73e07` only. It says nothing about `f955e8b` or the six sibling files.
- Its findings are the ones already recorded here: where `worktreeSetup` runs, the plan-format lesson, and a slightly wrong PR description. It rates none of them as blocking the push.
- Its list of parts not exercised is longer than the one first recorded; `docs/status.md`, "Still unverified", now carries the full list.

The two sessions' records agree. Nothing was missing on either side.

### State of the branch

- Clean working tree, two commits on top of `5102a9a`. `agentic-dev`'s `main` on GitHub is still at `5102a9a` (fetched 2026-12-02), so no rebase is needed.
- The syntax check passes for all eight workflow files and `pr-wait.py` compiles.

### What stands between the branch and the push

1. **Caused by this branch, not done:** the sync section of `agentic-dev`'s `CLAUDE.md` lists the only intended differences between the workflow files. It does not say that `skipCi` is in the PR family only, that the dev orchestrators check `destCheckout`, or that the shell paragraph and path helpers are shared by all eight files. Until it does, the branch breaks that repo's own rule, and a later session reading the list could "repair" a difference that is intended. It is the owner's instruction file, so it needs the owner's go-ahead.
2. **There before this branch, not fixed:** where `worktreeSetup` runs, and the `git commit` command in the dev merge step. A fix for either changes prompts on the default path, so it changes macOS behaviour. That is outside this branch's rule (macOS unchanged unless the new arguments are passed).
3. **Nothing technical blocks the push itself.** Pushing a branch changes neither `main` nor anything installed on the Mac.

### Recommendation (the session's, not an owner decision)

- Do item 1 on the branch, then push. The Mac check then covers the finished branch once.
- Keep item 2 for a separate change after this branch is merged, so the Mac check of this branch stays a check that nothing changed.

### Owner decision and result

- **The owner said to update the sync section before the push** ("Yes, update it", 2026-12-02).
- Done as commit `951743e` on `windows-and-skip-ci`: one file, `CLAUDE.md`, 5 lines added and 2 changed. No workflow, skill or script changed, so the installed copies still match and nothing was re-copied.
- What the section now says:
  - `skipCi` is in the PR family only, and the dev family takes none because it has no CI phase;
  - the dev orchestrators check `destCheckout` as a path;
  - the path helpers and the shell paragraph are the same text in all eight files, the four orchestrators share the path checks and the `<stateDir>/tmp` scratch folder, and the four cycles share `scratchDir` with its `/tmp` default.
- Each statement was checked against the eight workflow files before the commit (the shared helpers and the shell paragraph hash the same in every file that carries them; `skipCi` appears in no dev file). No independent review agent read this commit.
- Item 1 above is closed. With it, the branch was ready to push.
- The neighbouring bullet in that file about `scopedAgent` and `TASK_SCOPE` was not touched. It is still true; it does not mention that `TASK_SCOPE` now also carries the shell paragraph.

### Pushed

- **The owner said to push** ("Yes, push it", 2026-12-02).
- `windows-and-skip-ci` was pushed to the private `agentic-dev` repo at `951743e`: three commits on top of `5102a9a`. GitHub's ref matches the local head, and `main` there had not moved. No PR was opened and nothing was merged.
- Next is the owner's check on the Mac.

### Noted for the owner

`agentic-dev`'s `CLAUDE.md` says the PR family is synced from an upstream repo. If that sync still runs, the Windows edits and `skipCi` have to go upstream too, or the next sync can overwrite them.

## 2026-12-04 — The Windows edits stay on their own branch

### Owner decision

- **Nothing on `windows-and-skip-ci` is merged into `agentic-dev`'s `main`.** The workflows are edited as Windows needs and kept on that branch ("we are not going to merge any of your changes into main. We'll just edit these workflows however we need just for Windows, and we'll just leave it in a separate branch", 2026-12-04).
- **Where `worktreeSetup` runs is not a problem to fix** ("I don't think that first thing you called out matters at all", 2026-12-04).

### What follows from it

- This PC installs the workflow pieces from the branch, as copies, as it already does ("Installed copies" above). Checked 2026-12-04: the `agentic-dev` checkout on this PC is on the branch, and the four installed files match its head `951743e`.
- The Mac stays on `main` and is not touched. The step "the owner checks the branch on the Mac, then merges it" is dropped. The branch must not be checked out on the Mac: the installs there are symlinks into the checkout.
- The earlier rule that every edit must leave macOS behaviour unchanged no longer binds new edits on this branch, since the branch only ever runs on Windows.
- The branch is on GitHub (pushed 2026-12-02), so a copy exists off this PC.

### Cost to keep in mind (the session's note, not an owner decision)

`main` keeps changing on the Mac. The branch gets those changes only when `main` is merged into it, and conflicts will land in the same eight workflow files. Until then this PC runs the workflows as they were at `5102a9a` plus the Windows edits.

### The dev merge command

- Not fixed, and not decided.
- It was found by reading the code during the sibling sync and confirmed by running the `git commit` command by hand. No run has hit it on this PC: the proving run used the PR family, and no dev-family workflow has run here.
- The same line is in `dev-cycle` on `main` (checked 2026-12-04), so it does not come from this branch and is not a Windows matter. An agent that meets it can recover with the second `-m` the same line offers, which is the likely reason it has not been noticed on the Mac.

## 2026-12-04 — The proving code is thrown away

### Owner decision

- **The proving cycle's code is not kept.** Asked "Shall I throw away the proving code, commit the docs to `main`, and then start on the high-level plan?", the owner answered "Yes, go ahead" (2026-12-04).
- Reason given with the recommendation: `internal/buildinfo` was written only to exercise the workflow, and the package layout should come from the plan the owner reviews. No code reaches `main` before that review.

### What was done (2026-12-04)

- PR #2 (the standing PR to `main`) closed unmerged. PR #1 stays as it is: merged into a branch that no longer exists.
- The three branches `feat/proving-buildinfo`, `feat/workflow-proving` and `feat/workflow-proving-main` deleted on GitHub, and the local `feat/workflow-proving` deleted.
- The run folder `C:/Users/nicho/.pr-runs/elite-mcp` deleted (the base clone, the scratch files and the run report). It held no unpushed work. The run's result is recorded in `docs/status.md`, "Proving cycle result".
- `plans/00-proving-cycle.md` deleted.
- The project checkout is back on `main`. `main` never moved: it is still at the commit that added the permission allowlist, plus the docs commit that records this.

### What follows from it

- The repo has no Go package again, so `go vet ./...` and `go test ./...` exit 1 until the first real cycle adds one.
- The plan may still want one place that owns the program name and version. If so, it is designed in the plan, not restored from the proving branch.

## 2026-12-04 — Interview, round 4: the high-level plan's decisions

The ten decisions that `docs/plan.md` asked for, put to the owner one at a time with a recommendation each. Eight follow the recommendation; two do not (2 and 6).

| # | Question | Answer |
|---|---|---|
| 1 | Is Spansh the only data source in milestone 1? | **Yes, Spansh only.** No Ardent or EDSM fallback yet. |
| 2 | Which search tools? | **Five: the four recommended, plus a systems search** (faction state, allegiance, Powerplay). The recommendation was four. |
| 3 | Are search results cached? | **No.** Lookups only (system names, Spansh's value lists), in memory. |
| 4 | Does the server test Spansh at start-up? | **No. Check at first use.** |
| 5 | Do build cycles call the real Spansh? | **Yes**, in the cycles that add Spansh requests. If Spansh is unreachable the cycle stops; agents may not change code to make a live test pass. |
| 6 | How many runs? | **One run, with the owner's check at the end.** The recommendation was two runs with a check between them. The owner's words: "One run, check at the end - but we must make sure the validation section of each pr cycle plan is VERY thorough. test should be very thorough as well. this should be quite doable for this type of work since there is no frontend that I need to judge". |
| 7 | What does the User-Agent header say? | **`elite-mcp/<version>` only.** Revisit when the repo is public. |
| 8 | How is the server configured? | **Command-line flags only.** |
| 9 | When are the licence, install guide and `.mcpb` package done? | **In an open-source milestone after milestone 2.** |
| 10 | Where does the list of real questions come from? | **Claude drafts about fifteen, three per tool; the owner corrects the list.** It is needed before the per-cycle plans are written, because each question becomes a scripted scenario in a tool's tests. The draft is `docs/acceptance-questions.md`. |

What follows from decision 6, as Claude reads it (the owner's standard is the quoted sentence; the list below is how the plan meets it):

- Every per-cycle plan's `## Validation` section follows the fixed list in `docs/plan.md`, section 7.1.
- The automated checks have to stand in for a mid-run hands-on check, so the owner's questions run as scenarios in every tool's cycle, including against the real `.exe` and the real Spansh.
- After the run and before the owner's check, Claude runs a blind test of the tool descriptions (`docs/plan.md`, section 8).

## 2026-12-04 — The plan is approved; guidance on the per-cycle plans

### Owner decisions

- **`docs/plan.md` and the question list are approved as they stand.** Asked "Are the plan and the question list good to go as they stand, so I can write the seven per-cycle plans?", the owner answered "Yes, write the plans" (2026-12-04).
- **A thorough Validation section matters more than short prose.** "Having a thorough validation section is totally fine. That is more important than keeping the prose short."
- **How much contract a plan fixes.** "The goal should be to define the contracts thoroughly enough that we can ensure the plans are compatible with one another, but not be so prescriptive that they cannot adjust for things they find that we did not account for originally. There is a reconciliation part of the orchestrator workflow that can make some adjustments."
- **The finished plan set is reviewed by Fable agents at xhigh before the run.**
- **After the runs, the plans themselves are reviewed.** The owner wants to evaluate how well the plans worked, find improvements to the planning process, and then build a skill for writing plans like these.

### What follows from them, as Claude applied them

- Each plan says its names and shapes may change when the build finds a reason, with the change recorded in the pull request description. Only real decisions carry the `PROTECTED` marker, because the reconciler will not adjust a later plan across that marker.
- Every plan's Validation section follows the list in `docs/plan.md`, section 7.1, and names each required test so that a missing test fails a step.

### Found while writing the plans

- **A live probe of Spansh on 2026-12-04** settled the points the plans depended on (`docs/research/verification/spansh-probes.md`). It overturned one assumption from the research: a "medium pad or larger" filter cannot be expressed reliably. The station tools therefore offer "large pad only" and report each station's largest pad. This is a design detail, decided by Claude; say so if it should be otherwise.
- **How the SDK behaves at v1.9.0** is recorded in `docs/research/go-sdk-notes.md`, from the second review of the plan.

### Found by the review of the plan set (2026-12-04)

Two Fable agents at xhigh reviewed the seven plans, as the owner asked. Their findings and the changes are listed in `docs/plan.md`, section 12. Three design details were decided by Claude while applying them; say so if any should be otherwise.

- **`find_commodity_markets` gets `include_settlements`, off by default**, as `find_stations` has. A live check showed that Odyssey settlements have markets, with very small stock.
- **Results use the same words as inputs.** A row shows `allegiance: empire`, a ring type `metal_rich`, a signal kind `biological`: the domain's values, which are also what a call passes in. The first draft of the plans showed Spansh's spelling in some of these.
- **A list in a tool's schema may also be `null`.** That is what the SDK's schema library infers for a Go list, and the plans leave it as it is. If the blind test of the tool descriptions shows it confuses the model, it can be tightened in one place (`toolkit`) in the tuning cycle.

### Found while building milestone 1

- **`find_commodity_markets` defaults `min_quantity` to 1 when buying and 2 when selling.** Spansh writes "no supply" as 0 but "no demand" as 1: a station that exports a commodity lists it with demand 1 (`docs/research/verification/spansh-probes.md`, the `market` row). A default of 1 on the sell side would list exporters as buyers. This is a design detail, decided by Claude; say so if it should be otherwise.
- **`find_bodies` returns stars, and says so.** The plan for cycle 6 left "stars as search targets" out of scope, but the adapter never filtered them out: a search with no body filter, by a star subtype, or by ring type returns stars (a brown dwarf can have rings). A review nit caught that the description promised only planets and moons. The description was corrected to match the behaviour, because searching for a kind of star is useful and already works. Checked live (`docs/research/verification/spansh-probes.md`, section 11): giving `landable`, true or false, or any material leaves stars out, and a moon's type is `Planet`. This is a design detail, decided by Claude; say so if stars should be filtered out instead.

## 2026-12-05 — Stars are search targets

### Owner decisions

- **Stars must be supported as search targets**: "we need to support stars as search targets." The work goes on the feature branch whose standing PR targets `main`.
- **The three star questions are approved as drafted** ("your proposed questions look good"):
  - T1: Where is the nearest neutron star to Sol that is the main star of its system?
  - T2: Which white dwarfs are within 100 ly of Achenar?
  - T3: Which systems within 15 ly of Barnard's Star have a main star I can scoop fuel from?
- **The plan was reviewed by an Opus agent at xhigh**, as the owner asked. Its six findings were checked against the code and applied to `plans/08-find-stars.md`.

### The plan is approved (2026-12-05)

The owner approved `plans/08-find-stars.md` with the five design details below as they stand ("approved"), and asked for the cycle to be launched. Claude proposed the five; the owner accepted them.

- **A separate tool, `find_stars`**, as a fourth kind of search, in place of more filters on `find_bodies`.
- **`find_bodies` keeps returning stars**, because ring and hotspot searches need them (brown dwarfs have rings). Its description points at `find_stars` for a search by kind or for a main star.
- **Stars are asked for by kind**: 15 kinds over Spansh's 43 star subtypes. There is no filter for one exact subtype or spectral class; a row shows both.
- **No `scoopable_only` switch.** The scoopable kinds are asked for as kinds, and each row says whether its star is scoopable.
- **The supermassive black hole is a `black_hole`; MS-type and S-type stars are `carbon`.** The community wiki's star page groups them that way ("Carbon Stars (C, CH, CHd, CJ, CN, CS, MS, S)"). The tool's description says so, and a row's `subtype` tells them apart.

### Checked outside Spansh (2026-12-05)

- **Fuel can be scooped from O, B, A, F, G, K and M stars, their giants and supergiants included, and from no other kind.** Source: the fuel scoop and star pages of the Elite Dangerous community wiki (elite-dangerous.fandom.com). Spansh has no such field, so `search` owns this fact.

## 2026-12-05 — More features, from a play session

The owner gave `docs/features.md` to the chat session they use while playing and asked what was missing. Claude checked its 17 requests against the journal files and Spansh and proposed where each fits (`docs/feature-requests.md`). The five decisions that proposal asked for were put to the owner one at a time, with a recommendation each. All five follow the recommendation.

### Owner decisions

| # | Question | Answer |
|---|---|---|
| 1 | In what order are the three groups built? | **The proposed order.** The search additions run as small unattended cycles while milestone 2 is researched and planned. Inside milestone 2, the engineering steps come before missions, ranks and the fleet. The engineering planner follows the milestone 2 steps it reads from. |
| 2 | Is a table of stock power plant capacities bundled? | **Yes.** About 40 rows, one per class and rating, so the server can show power used against power available. No other module figures are bundled; this does not become a build planner. |
| 3 | How far does "jumps between two systems" go? | **The distance and the least possible jumps**, at a given range. Milestone 2 also reads the route plotted in the galaxy map. Spansh's route plotters stay out, as the approved plan has it. |
| 4 | What is added for questions about one named place? | **A station-name filter on `find_stations`, and a switch that keeps a search inside the reference system.** The second needs a probe first. No system summary tool. |
| 5 | When does the research into table sources and licences start? | **Now, in the background.** One Opus agent at xhigh, read-only. Its report is `docs/research/reference-data-sources.md`. The choice of source stays the owner's. |

### What follows from them, as Claude reads it

- **Search additions**, each its own small cycle:
  - volcanism and atmosphere filters on `find_bodies`;
  - the station-name filter and the in-system switch;
  - the faction states in `find_systems`: confirm `None` end to end, and probe for secondary states;
  - the distance between two named systems, with the least possible jumps at a range.
- **Milestone 2 gains**, in the steps it already has:
  - each module's blueprint, grade, progress and experimental effect;
  - jump range, power used and power available, and credits;
  - engineer rank progress in percent;
  - caps and room left beside material counts;
  - stolen cargo and the legal state;
  - unclaimed bounties and combat bonds;
  - the plotted route.
- **The engineering planner** is a new group after those steps: experimental effects, the whole-plan shopping list, trader sums and the engineer reference. Its tables wait for the owner's choice of sources.
- **Two requests cannot be met from the data found so far:** pinned blueprints and whether a stored ship was bought pre-built. The research agent checks the journal manual for both.
- **Still out of scope:** route plotting, game mechanics, the current meta and damage calculations.

## 2026-12-05 — The star search is merged; the search additions are planned

### The star cycle

- The run finished: PR #11 merged `find_stars` into `feat/searches` (`c5ed3be`), and the standing PR #12 was opened into `main`. All 22 validation steps passed in round 1, live ones included.
- **The owner merged PR #12 on 2026-12-05** (merge commit `47e8e1c`). `main` holds six tools.
- The run left one wording fault in the `find_stars` description: it joins the scoopable kinds with "and" where it means "or". Asked whether to fix it before merging, the owner said: "leave for plan 09". Plan 09 carries the fix.

### The search additions: what the probes settled

On the owner's instruction ("run those probes and draft the two plans"). 95 read-only calls; the record is `docs/research/verification/spansh-probes.md`, section 14.

- **Atmosphere and volcanism filters work.** Every body has an atmosphere value, and every star's is `No atmosphere`. About half of all bodies have no volcanism recorded. A body that can be landed on has no atmosphere or a thin one.
- **A search is kept inside one system with a filter on the system's name.** It works for stations, bodies, stars and systems. A distance limit of 0 does not: Spansh ignores it.
- **The station-name filter is exact and case-sensitive.** `jameson memorial` finds nothing. Spansh has a name lookup that ignores case and returns the 20 best names.
- **A faction's secondary states cannot be searched.** The state filter matches the main state only, and no other filter was found. This request is closed. `None` does work as a state.
- **The distance worked out from two system lookups is the distance Spansh reports**, to six decimals, over four pairs up to 25,900 ly.

### The two plans

`plans/09-search-filters.md` and `plans/10-system-distance.md`. **Approved by the owner on 2026-12-05, after the two review rounds below** ("plans are approved. commit/push the docs."). The approval covers the design details in the table below and the six new acceptance questions. The owner runs a `/compact` before the launch; the run is not started until then.

Two cycles, not one for each addition: the owner was told the additions would be grouped this way before asking for the plans.

The design details each plan put to the owner, and which the owner approved, because they go beyond the words of decision 4 or settle what it left open:

| Plan | Detail |
|---|---|
| 09 | A station name is resolved through Spansh's name lookup before the search, so capitals do not matter. One more request for each named search. |
| 09 | `reference_system_only` is on all six tools. On `find_systems` it returns the system's own row. No system summary tool is added. |
| 09 | Each `find_bodies` row always shows volcanism and atmosphere. |
| 09 | The answer budget rises from 40,000 to 45,000 characters. The largest `find_bodies` answer was already at 39,713. The line it must stay under is 50,000, where Claude Code moves a result to a file. It does not promise to stay under Claude Code's warning at 10,000 tokens in the worst case the tests build, which was already so; a real full page is about half the budget. |
| 09 | Four new acceptance questions: S4, S5, B4, Y4. |
| 10 | The tool is `system_distance`, in `search` and `searchtools`, with no new package. |
| 10 | A jump range must be at least 1 ly. |
| 10 | `min_jumps` counts jumps no longer than the range, with no boost; the description says a real route can need more and a boosted one fewer. |
| 10 | Two new acceptance questions: D1, D2. |

### The review of the plans

The owner asked for it: "when you are done drafting the plans, have an opus agent on xhigh effort review the plans". One Opus agent at xhigh read both plans against the merged code and the probes.

- **First round:** 2 blockers, 16 findings to fix, and a list of nits. Each was checked against the code before it was acted on. All held but one nit.
  - Blocker: two new row properties would have taken the largest `find_bodies` answer past the answer budget, and the plan left the way out to an unattended agent. The plan now decides it.
  - Blocker: the plan told the distance tool's description to call `min_jumps` a lower bound. With a neutron star boost a route needs fewer jumps, so that is false. The plan now says what the figure counts.
  - Among the rest: a Validation step that a correct cycle would have failed; a jump range near 0 that overflowed the jump count; a check for player-chosen station names that was too weak; counts in six tests that the cycle changes on purpose.
- **Second round:** asked of the owner as a question ("should we give the plans another review round?"). Claude recommended a narrow one with the same reviewer, to confirm the fixes and read the new material, because the workflow's own reviewers check code against the plan and cannot catch a plan that is wrong. It ran the same day. Its verdict: both plans are ready for the owner; every first-round finding is resolved but the one that happens at launch (the docs the plans cite must be on the branch first). It added one finding and six nits, all checked and applied. The finding: the case for the larger answer budget left out Claude Code's second line, a warning above 10,000 tokens, which the worst case the tests build can pass, as it already could; the plan now says so.

### The research on reference tables

The background research reported: `docs/research/reference-data-sources.md`, with Claude's spot-check of six of its claims in `docs/research/verification/reference-data-sources.md`. It recommends the project's own tables, seeded only from the two sources whose compilers allow copying (EDDI, Apache-2.0; EDEngineer, MIT). It found no Frontier document that allows game data to be redistributed. Two findings change earlier notes: rolls per grade have been fixed, not random, since August 2024; and coriolis-data's JSON is not MIT-licensed. **Seven decisions are the owner's and are not yet made**; they are listed at the end of the report's summary.

## 2026-12-05 — The additions are built; the station-name fix goes to the tuning cycle

The run of plans 09 and 10 finished with both merged (`docs/status.md` has the checks). One gap was left in `find_stations`, and the owner decided how and when it is fixed.

- **The gap.** `station_name` is resolved through Spansh's name lookup to one exact spelling. If two stations had names that differ only in capitals, spaces or punctuation, a name typed in neither spelling would find one and silently miss the other. A probe of 20 common names found no such pair (`docs/research/verification/spansh-probes.md`, section 15).
- **The fix (owner: "that sounds like a good plan").** Search for every spelling the lookup returns that matches the name typed, not only the first. Only names the lookup returned are sent; nothing is generated. The `station_name` argument stays one name. The number of calls to Spansh does not change.
- **When (owner: "Yes note it").** In the tuning cycle that milestone 1 still owes, not as a fix of its own. The owner had asked whether it meant sending every capitalisation; it does not.
- **Also for the tuning cycle:** the two code nits left on PR #15 (a fallback in `unknownSystemText` that only test code reaches; no test for the NaN and negative guard in `MinJumps`).

## 2026-12-05 — The reference tables: seven decisions

The tables are the game facts the journal does not hold: materials, blueprints, experimental effects, engineers and stock power plant capacities. The questions come from `docs/research/reference-data-sources.md`, section 9. Each was put to the owner with a recommendation. Six answers follow it; the fourth does not.

| # | Question | The owner's choice | As recommended? |
|---|---|---|---|
| 1 | How the server gets its tables | **Own tables**, in the project's own format, compiled into the binary, seeded only from sources whose compilers allow copying: EDDI and EliteDangerousCore (Apache-2.0) and EDEngineer (MIT). Not bundling unlicensed community files, and not downloading at run time. | Yes |
| 2 | What fills the gaps those sources leave (the material trader grid, 108 cells; the 42 stock power plant capacities; about 180 module-to-effect pairs) | **Agreed facts.** The rows are written by hand, from plain facts that several independent sources agree on. No file is copied. FDevIDs, coriolis-data, EDSY and the community wiki are read and used to cross-check only. In-game checks only where sources disagree. | Yes |
| 3 | The project's licence | **Apache-2.0** for the whole project. The cycle that first bundles a table adds the LICENSE and NOTICE files. | Yes |
| 4 | The 2026 Operations blueprints (about 19, bought with Merc Coin or upgraded from pre-engineered modules) | **In the first version, marked unsure.** Claude recommended leaving them out until a real journal line confirms their names. | No |
| 5 | The 10 newer Thargoid-war materials | **In, marked unsure** where sources disagree on grade or cap. | Yes |
| 6 | How many rolls an engineering plan assumes | **Both totals in every answer:** the least path and the full path. *Replaced later the same day by one total with a note: see "The test with the game running".* | Yes |
| 7 | How much checking in the game | **A short checklist**, done with the game-running test. Nothing blocks the plans. | Yes |

What each choice binds the plans to:

- **1 and 2 together.** Copied material comes only from the three licensed sources. Everything else is a fact written by hand that at least two independent sources give alike. A value the sources dispute is settled by what most of them and the current wiki say, and the answer marks it as in doubt.
- **3, the NOTICE file.** It credits EDDI, EliteDangerousCore and EDEngineer and keeps their licence notices. It says that Elite Dangerous game data belongs to Frontier and is not covered by the project's licence, and that the project is not affiliated with or endorsed by Frontier. This closes the open item "choose a licence before the repo is made public". The earlier decision still holds that the install guide and the `.mcpb` package belong to an open-source milestone after milestone 2.
- **4, how "marked unsure" is carried out.** A row is written only for a value that coriolis-data and EDSY both give and agree on. A grade where they differ, or where one has a gap, gets no recipe, and the answer says so. The blueprints are filed under the names EDDI and Spansh use, which the research infers are the journal's. Every answer about them carries a warning that the recipe and the name are unconfirmed. The first real journal line that shows one of these blueprints confirms or corrects the names. The risk the owner accepted: a wrong recipe, or a name that never matches the journal, until that line is seen.
- **5.** All 10 come from EDDI. The journal itself gives each held material's type and count. For a material whose grade or cap is disputed, the server never clamps the count to a cap, so a wrong cap cannot change a count.
- **6.** The least path is one roll on each lower grade, where the player's rank with the engineer allows, and then the target grade finished. The full path is every grade finished. Every answer says the per-roll figures are community-measured. Whether a grade must be partly finished before the next is offered is disputed between sources; one roll in the game settles it, and it is on the checklist. *The roll was made the same day and the least path was dropped: see "The test with the game running".*
- **7.** The checklist holds the one-roll question and any disputed value the owner can see without extra travel. Whatever is checked later corrects the table.

None of this settles Frontier's own rights in the game facts, and none of it is legal advice. The research found no Frontier document that permits redistributing game data; every established tool bundles it with a credit. Asking Frontier's community team for its position stays open to the owner and was not decided.

## 2026-12-05 — The test with the game running

The owner played while a recorder watched the journal folder, and followed the checklist of decision 7 one step at a time. The full results are in `docs/research/live-game-test.md`.

### Owner decision

- **Every side file is read with a retry.** The recorder caught four different side files empty for a moment (`Status.json`, `ShipLocker.json`, `Shipyard.json` and, after the decision, `NavRoute.json`). The owner's words: "we should probably have the retry logic for all files that our code reads". So one shared read routine treats an empty or unparsable side file as "not ready yet" and tries again, and no tool has its own copy of that rule.

### What the checklist of decision 7 settled

- **Material caps** are 300, 250, 200, 150 and 100 for grades 1 to 5, read off the game's inventory screen in all three categories. They are no longer community figures.
- **Rolls are fixed.** Every past roll in the owner's journals fits the community formula: 5 − rank + grade rolls finish a grade. So an engineering plan can give an exact count. Decision 6 said every answer calls the per-roll figures "community-measured"; they can now be called measured on real rolls as well.
- **One roll does not unlock the next grade.** At 50% and at 66.5% the next grade stayed locked; in the older journals the owner moved up three times at 85%. The exact mark is not known.
- **The 2026 blueprints cost Merc Coin** besides materials. One recipe was read off the screen. No roll could be made, so the journal's name for these blueprints is still unconfirmed, and decision 4's warning on every answer about them stays.

### Owner decision: one total, with a note (replaces the two totals of decision 6)

Decision 6 defined the least path as one roll on each lower grade. The game does not allow that path. A least path could only mean "each lower grade raised just past the unlock mark"; it saves at most one roll per grade, and the mark is known only as a range. The owner was given two choices and took the one Claude recommended:

- **Every engineering plan answer shows one total: the full path**, every grade up to the target finished. It is an exact count, worked out from the player's rank with the engineer.
- **A note goes with it:** the game may let the player move up one roll early on a grade that takes four or five rolls.
- The other choice, two totals with the least path assuming a 70% mark, was not taken. The 70% comes from one old source; our data fits it and does not prove it.

If the exact mark is ever measured, the note can become a number. Until then the answer claims only what was measured.

## 2026-12-05 — Milestone 2: two decisions before the plan

Both were named as open in `docs/plan.md` §9.5 and `docs/research/ed-mcp-journal-handling.md` (items 13 and 16). Each was put to the owner with a recommendation. The first follows it; the second does not.

| # | Question | The owner's choice | As recommended? |
|---|---|---|---|
| 1 | How are older journals read, for state the current session's journal does not hold? | **A walk back when asked.** On the first state question after the server starts, the files are read from newest to oldest until each item is found, up to a cap. The result is held in memory only. No background index, no cache file. | Yes |
| 2 | Which player-chosen names may a state tool return to the model? | **The ship's name and ident, and the commander's name.** Claude recommended the ship's name and ident only. | No |

### What decision 1 rests on

Measured on the build PC on 2026-12-05, read-only, with a throwaway program kept outside the repo. It printed counts and times only.

- The whole journal history there is 25 files and 6.0 MB. Reading every file, naming each line's event and decoding the lines the state needs took 15 ms. Naming each line's event without decoding ran at about 2,300 MB a second, and with decoding at about 410 MB a second, both from the file cache.
- Every item that needs older files was close to the newest file: the last `StoredShips` and `StoredModules` 1 file back, the last redemption of bounties 8 files back and of combat bonds 4, the last death 12.
- `StoredShips` was written 17 times and `StoredModules` 63 times; no two writes of either were more than 3 files apart.
- Every mission ended in the file it was accepted in, or in the next one (12 missions).
- No `CarrierStats` line exists on this account.

### What decision 1 binds the plan to

- **No goroutine and no cache on disk.** The no-goroutine rule keeps its record of no exceptions. Several server processes share nothing; each does its own walk.
- **A cap, and an honest answer past it.** The walk stops at a cap that the plan sets. An item not found inside the cap is reported as not found in the files read, never as empty. Where the game rewrites the item when a screen is opened (the shipyard for stored ships, outfitting for stored modules), the answer says so, because opening that screen once heals the gap.
- **The files of the walk are read behind the journal adapter.** A background index can replace that reading later without a change to any tool. That was the reason given to the owner for not building the index now. How far the walk goes is a rule of the player's state, so the plan puts it in the domain, and has the walk go only as far as the questions asked so far need; the plan lists that among the details its approval covers.
- The other choice, a background index kept on disk, was not taken. It would be complete however old the data, at the price of the project's first goroutine on a PC with no race detector, a cache file format, safe sharing of that file between several server processes, and a second copy of journal-derived data on disk.

### What decision 2 binds the plan to

- **A state tool may return the commander's name, each ship's name and each ship's ident.** They are returned as fields from the explicit list a tool owns, like every other field; the rule that no raw journal line reaches the model is unchanged.
- **The account id (the `FID`) is never returned** and never written to the log. The server uses it only to keep two commanders apart. This was stated in the question and is not affected by the choice.
- **The repo rule is unchanged.** No commander name, ship name or ident from a real journal enters code, fixtures, docs or commit messages. Fixtures use made-up names.
- Each tool that returns one of these names says so in its description, so a user can see what leaves the PC.

## 2026-12-05 — Milestone 2: the plan's decisions

The draft plan for milestone 2 is `docs/plan-milestone-2.md`. It asked three decisions, and its review raised a fourth. Each was put to the owner on its own, with a recommendation. The first does not follow it.

| # | Question | The owner's choice | As recommended? |
|---|---|---|---|
| 1 | How is the build split? | **One run,** all cycles unattended, with the owner's check at the end, as for milestone 1. Claude recommended two runs with a check between them, and moving "searches start from the current system" into the first. | No |
| 2 | Is the fleet carrier built in milestone 2? | **No.** The fleet step builds stored ships and stored modules only. The carrier is added when there is a real journal line to build and test against: the account has none. | Yes |
| 3 | May the unattended build test against the real journal folder on the build PC? | **Yes, with the guard.** | Yes |
| 4 | Is a table of module names bundled? | **Yes, names only.** | Yes |

What each binds the plan to:

- **1.** Ten cycles in one run, in the approved order: journal reading, the commander core, ship and route, materials and cargo, engineers, the engineering plan, the material trader, missions with ranks and vouchers, the fleet, and last the searches from the current system. Every plan is written before any of the code exists. In return every cycle's Validation follows the plan's full list, as the owner asked of milestone 1. No copy of the server may run on the PC during the run. The blind test, the owner's check and the tuning cycle come after the run, once, and are also milestone 1's wrap-up, which is still owed.
- **2.** `docs/features.md` lists the carrier as not built. Nothing in the plan reads a carrier line.
- **3.** Build agents run read-only tests over the real journals in each cycle's Validation. The tests print counts only, never a value from a journal; the live test of a state tool is built so that it cannot print an answer, and a test proves that. A guard test reads the commander's name, the account id and every ship name and ident out of the real journals and fails the cycle if any appears in any file of the working tree or in a commit message of the branch; it reports the file and line, never the value, and a hit stops the cycle for the owner. After the run Claude makes the same search over the pull requests the run wrote. The risk the owner accepted: an agent that debugs a failing live test sees real lines in its own session. The repo rule is unchanged and is in the run's notes.
- **4.** The plan's review found that no approved table turns the journal's code for a module (such as `int_hyperdrive_size5_class5`) into a name, and that three tools and the planner need one. The table holds one row for each kind of module, about 150 to 200: its code, English name and group, seeded from EDDI under Apache-2.0 like the other tables. Class, rating, mount and size are read out of the code by rule. It holds no figures, so decision 2 of "More features, from a play session" stands: no module figures are bundled but stock power. The other choice, no table, would have left answers in the game's own codes.

### The plan is approved (2026-12-05)

After the review's findings were applied and the draft was committed and pushed, the owner was asked: "Is the high-level plan approved as it stands?" The answer: "Yes, approved". The approval covers the plan's four decisions, the design details its section 2.3 lists (among them the cap of 180 days on the walk back, the tool list, the three extra packages, the four side files, all 38 engineers, the default on `system_distance`, the current system going to Spansh, and the fold-in of milestone 1's wrap-up) and the questions of its section 13, as drafted. The per-cycle plans are written next; the owner runs a `/compact` first.

## 2026-12-05 — Milestone 2: a table of rank names

Drafting the plan for missions, ranks and vouchers showed a gap like the one behind decision 4 above: the journal gives a pilot rank as a number, and no approved table turns it into a name such as Harmless or Elite. The owner was asked: "Do you approve the rank-names table from EDDI in plan 18?" The answer: "Yes, keep it".

- **What is bundled.** One row for each rank of each of the eight ladders the journal reports (combat, trade, exploration, mercenary, exobiologist, CQC, Federation and Empire), about 110 rows: the ladder, the number and the English name. Seeded from EDDI under Apache-2.0, like the other tables. Names only.
- **How it is checked.** Against the rank files of FDevIDs, which cover six of the eight ladders; FDevIDs has none for the mercenary and exobiologist ladders. Every rank number in the journals of the build PC must have a name.
- **A number the table lacks** is shown as the number, with a warning.
- The other choice, no table, would have left `commander_ranks` answering in numbers.

## 2026-12-05 — Milestone 2: a live check may print an unknown game code

The review of the ten cycle plans found that the live symbol checks could not be diagnosed. They check that every game code in the real journals is in its bundled table, and by decision 3 of the plan they print counts only. So when one reports `unknown=1`, no agent can learn which code is missing, and the cycle stops for the owner. The owner was asked: "May the live symbol checks and cross-checks print an unknown game code (never a name, a line or any other journal value)?" The answer: "Yes, allow it."

- **What may be printed.** A game code that a table lacks, so that its row can be added. A game code is a symbol the game defines and no player types: a module code, a star class, a material symbol, a blueprint or effect symbol, an engineer's id, a rank's ladder and number.
- **What may not.** Anything else of the line the code stood on, and every other journal value. Every other live test still prints counts only, and the privacy guard is unchanged.
- **Who uses it.** The symbol checks and the table cross-checks, from cycle 13 on. A cross-check reads no journal: it prints the code of a row that is unknown or that differs from the outside source.
- On the day of the decision every module code and star class in the build PC's journals was already in its table, so this is a precaution against a stop, not a known gap.

## 2026-12-06 — The tuning cycle

Milestone 2 was built in one run (`docs/status.md`). What follows was decided the same day, for the tuning cycle, cycle 21. Its plan is `plans/21-tuning.md`; the owner had it reviewed by an Opus agent at xhigh before reading it.

**What a probe of the real journal folder found** (read-only; counts and game symbols only):

- The game writes its power file, `ModulesInfo.json`, only when a modules panel is opened and a figure has changed, never at a login. At the start of 23 of 26 sessions the file was from an earlier session.
- For such a file the merged code compared the file's modules with the loadout. Every real file lists four built-in slots that no loadout line lists, so the comparison called every real file stale. In about half of those sessions nothing had changed.
- The answer also depended on what was asked before: after a question that reads further back, the same file was judged by time and was not stale.
- The SRV has a modules panel too. 6 of 60 writes were made in the SRV, and after the player boarded the ship again the game rewrote the file in only 1 of 5 cases. The merged code takes such a file as the ship's.

**The owner's decisions:**

- **The power-draw check is an item of the tuning cycle, not a cycle of its own** ("Yes make it an item of the tuning cycle"). The server reads the journals back to the time the power file was written, so `draw_is_stale` is decided by what the journals show. The comparison of module lists goes.
- **A power file written in another vessel is told by the ship's power plant,** without an in-game check of what such a file holds ("include the other fixes you mentioned"). A file that is not stale is used only when it lists the power plant the loadout holds. Otherwise the draw is not known, and the answer says how to get it. What an SRV's file really lists is to be looked at in the owner's check.
- **Every state tool says how a value is refreshed, in one way** ("yes add it"). The owner asked whether tool descriptions and answers could tell the model, and so the player, what to do in the game to get fresh figures, as a pattern for all such cases. A warning that a part may be out of date ends with what the player can do, in the words `not_known` already uses for that part; one sentence says so in every state description and one in the server instructions.

**Chosen by Claude in the plan, and confirmed by the owner with its approval:**

- **The budget test changes for one tool.** `TestLargestAnswerFitsBudget` put every warning kind into every tool's largest answer, among them six that an `engineering_plan` answer can never carry, because that tool reads none of the game's side files. With the refresh pattern that answer came out 184 characters over the 45,000 allowed, and no shortening that keeps the facts brought it under; the plan's reviewer measured both. The largest `engineering_plan` answer now leaves those six out, as the test already leaves out the two kinds only the stored-ship and stored-module answers give, and a new test proves the view behind `engineering_plan` never carries them. The limit of 45,000 stays.
- The refresh pattern adds no property to any answer. A new one did not fit: the largest `engineering_plan` answer is 44,983 of the 45,000 characters allowed, and it would have changed the stored answer of every state scenario.
- A power file older than every journal the server can read is treated as stale, because a change cannot be ruled out.
- A station name typed exactly as one spelling is still searched in every spelling that matches it. The decision of 2026-12-05 said "every spelling the lookup returns that matches the name typed"; the code before it searched an exact spelling alone.

**The review.** One Opus agent at xhigh read the plan twice. The first round had seven findings, among them a hole in the new rule (a switch of ship at the first journal line that names the ship was not counted) and a live check that could fail while the owner plays. The second round, on the rewritten plan, had one blocker, the budget above, and five smaller points. Every finding was checked against the code and applied. The last edits were not read a third time.

**The plan is approved (owner, 2026-12-06: "approved, but don't launch yet").** The approval covers the four choices above. The run is launched on the owner's word.

The blind test of the tool descriptions and the owner's check have not been run. What they find is not in this cycle.

## 2026-12-06 — The owner's own copy of the server

The owner asked whether they could use the server while a development run works, and thought of separate ports. The server has none: it talks to the app that starts it over standard input and output, each app starts its own copy, and a copy keeps nothing on disk. What stood in the way was a rule of the plans: a Validation step fails on any process named `elite-mcp.exe`, whoever started it.

- **The owner's copy has its own name and folder** ("go ahead and build it and add it to the claude desktop app"). It is `elite-mcp-stable.exe` in `%LOCALAPPDATA%\Programs\elite-mcp`, outside the repository and every worktree. The checks for a leftover server match `elite-mcp.exe` and `elite-mcp.test.exe` by exact name, so they do not see it, and no plan changed.
- **It is built from `main`.** Development happens on the feature branches. After a run the owner merges the standing pull request and the copy is built again from `main`; the owner restarts the app that uses it. Its version string is `main-` and the commit, in place of `dev`.
- **A run leaves it alone.** `CLAUDE.md` says so, and so do the launch notes of a run.
- The first copy was built on 2026-12-06 from `d397427`, the merge of pull request #18, which the owner had just merged. It passed the child-process tests and the live state check before it was added to the Claude desktop app's list of local servers.
- Two copies each pace their own calls to Spansh. That was accepted.

## 2026-12-06 — Tuning from live use

The owner restarted the app, and their chat session used the built server for the first time, with the game running. It reported two findings about `commander_status` and then six requests. They are recorded in `docs/feature-requests.md`, "Second round, from live use". What follows was decided the same day, for cycle 22. Its plan is `plans/22-live-use.md`.

**What was found** (read-only; counts, key names and the game's own words only):

- **The legal state.** The server passes on the game's word, and the game wrote `Allied`. The game's documentation lists nine values (`Clean`, `IllegalCargo`, `Speeding`, `Wanted`, `Hostile`, `PassengerWanted`, `Warrant`, `Allied`, `Thargoid`) and explains none. The server's texts named two. A watcher on `Status.json` saw `Allied` in two systems that the player's own Powerplay power controls, and `Speeding` for about 25 seconds on leaving a station. In one of the two systems the player's standing with the controlling faction was below the game's allied level, so the word is not that standing. No reading was taken in a system that power does not control.
- **A ship with no name.** The game writes it three ways: an empty name, a name of one space, or, for a stored ship at the station the list was written at, no name key. An answer could hold a name of `""` or of one space. The login line writes an empty ident for a ship whose loadout line carries the ident the game gave it, so "the ident the player gave the ship" was wrong, and a login blanked the ident held until the loadout line came.
- **The stations of stored things.** The newest list of stored modules named 10 stations. The journal lines that name them lay up to 23 files back, all inside the look-back, but the server read only as far as the list. In live use 24 of 25 stored items had no station name, and the answer depended on what had been asked before.

**The owner's decisions:**

- **Cycle 21 launches as approved, and the findings go into a new plan** ("yes", to "Should I launch cycle 21 now as approved and put these two fixes into a new plan 22?"). Plan 21 had been reviewed twice and was not reopened.
- **The six requests are tracked** ("feature requests from the other session that we should track"). Only the fifth, the station names, is planned; the others are recorded and not decided.
- **Plan 22 is approved, with three choices** ("Yes, approved"):
  1. **The station names are an item of this cycle.** It is a fault in what is built, not a new feature: the two stored questions read the journals back until every station their lists name has a name, or the look-back ends. No outside source is asked.
  2. **`Allied` is explained in the tool description, as what was seen, and not in a new property of the answer.** The description is always in front of the model, the words are written once for both tools, and no answer grows. The server never maps one word to another.
  3. **The live symbol check may print a legal state word its list lacks.** This extends the decision of 2026-12-05, "a live check may print an unknown game code": a legal state is a word the game defines and no player types. Nothing else of `Status.json` may be printed.

**Chosen by Claude in the plan, and confirmed by the owner with its approval:**

- A word the documentation does not list is passed on as the game wrote it, with a warning that holds no word. An empty word is not a legal state: the legal state is then not known.
- An answer leaves a ship's name out when the ship has none, as `body` and `station` are left out when there is none; a name that is not known is listed in `not_known`. An answer never holds a name or an ident that is empty or only spaces.
- The ident is described as the player's own or the one the game gave the ship. It still counts as a personal value: on the build PC the idents the game gave start with the first two letters of the commander's name.
- A stored ship listed with no name key is still read as "the list does not say", because how the game lists a named ship at the station the list was written at has not been seen. So a stored ship's row has no name both when the ship has none and when the journals have not said.
- The new warning is in every largest answer but that of `engineering_plan`, which leaves it out with the kinds cycle 21 made it leave out, because that tool reads no status file.

**The review.** One Opus agent at xhigh read the plan and tried its three riskiest parts in a throwaway copy of the code. The three rules held. It had five findings, among them a test the plan had called untouchable that the deeper walk changes, and a validation command that a correct implementation would fail. Each was checked against the code. Four were applied to the plan; the fifth was that this section and the feature request list had to be committed before the launch. The last edits were not read again.

**After the first launch of cycle 22: two more decisions (2026-12-06).** The second leg of the run stopped at its reconcile gate before any code was written, and the watcher took its first reading outside the player's own power's territory. Both changed the plan, each on the owner's word.

- **The texts also say what was seen of `Hostile`** ("Yes, add Hostile"). The watcher saw `Hostile` in one system that another Powerplay power controls, in flight and docked. The player's standing with the faction that controls that system was neutral, and the line of the jump into it carried no wanted flag. A model that reads `Hostile` with no explanation would tell the player they are wanted. So the description says what was seen of `Hostile`, worded as the sentence about `Allied` is: as something seen, not as a rule, and without saying that the player is wanted or is not. The protected rule now reads: no text says what `Allied` or `Hostile` means beyond what was seen, and no text gives any other word a meaning.
- **The two stored questions also read back for the line that sent for a thing in transit** ("Yes, option 1"). *Replaced the same day by the decision below it: the two questions read everything.* The run's reconciler found that a list does not say where a thing in transit is going: the destination and the arrival come only from the transfer or the fetch that sent for it, and that line can be in an older journal file than the list. The plan read back for station names only, so for such a thing the answer still depended on what had been asked before, against the plan's own protected rule. The finding was checked against the code and is right. In the journals of the build PC the case has not occurred: none of 26 lists of stored ships and 2 of 64 lists of stored modules named something in transit, and each time the fetch was in the same file as the list. The other way to settle it was to narrow the rule to station names and record the rest as a known limit. The owner chose to read back.
  - Each of the two needs is now met when every stored thing the question shows is placed: a thing with a market id has a station name, and a thing in transit has a destination. The protected rule now names places: the same system and station for every stored thing, and the same destination and arrival for a thing in transit, whatever was asked before.
  - A thing in transit that no file inside the look-back sent for is shown as before, in transit with no destination, and gets no warning. The engineering of a stored module is outside the rule and does not change.
- **The two stored questions read every journal file inside the look-back** ("Yes, option 1", to the second question of that name). The run stopped at the gate again. The reconciler confirmed that the plan now covered a thing in transit, and found the next case: a retrieval stores the module it swaps out unless the ship was redeemed, which only an older line says, so the list of stored modules itself could differ with what had been asked before. It also noted that a stored ship's name and ident come from older lines. A stored answer is the game's last list patched by the lines since, and too many of its parts come from before the list to chase one at a time. The other way was to keep the targeted reading and narrow the promise to station names and destinations, with the rest recorded as known limits. The owner chose to read everything.
  - It replaces the decision just above and choice 1 of the approval: the two questions get one need that is never met, so their walk goes to the look-back cap or the oldest file, as the walk for the vouchers does when no death is held. The protected rule is now that the two answers do not depend on what was asked before: the same stored things, each with the same place, engineering, name and ident.
  - Tried first in a throwaway copy, on the journals of the build PC, counts only: 25 of 25 stored modules and 2 of 2 stored ships then have a station name, and both ships an ident, where the merged code gives 1 of 25, 1 of 2 and 1 of 2. The first question reads 29 files in about 0.1 seconds, where it read one file. Two walk tests change, by one more request for an older file each, and no scenario output changes.
  - The cost is accepted: with far more journals the first stored question of a session takes longer, as `unclaimed_vouchers` already does.
- **Not reviewed by a second agent.** The changes to the plan for these three decisions were written by Claude and read by no reviewer. The run's reconciler reads the whole plan against the code again before any code is written; it has done so twice.

**Still open.** What the game's legal state words mean. Three kinds of reading exist, from one PC: `Allied` in two systems the player's own power controls, `Hostile` in one system another power controls, and `Speeding` for a few seconds on leaving a station. No reading was taken in a system no power controls.

## 2026-12-06 — The materials replay and a gain the game does not log

A bug report from the owner's live use showed that the game writes no journal line for the materials of a Powerplay rank reward (`docs/feature-requests.md`, "Third round", B1). The server's counts are then below the game's until the next login writes a new full list. The materials replay, `TestReplayMaterials`, compares every such list with the counts the server held just before it, exactly, and `docs/plan-milestone-2.md`, section 11, says that what a replay compares may not change to get a pass. So from the owner's next login on the replay would fail on this PC in every run with `-journal`.

- **The replay allows a gain the game did not log, for a pledged commander** ("we'll go with rule 1"). When a Powerplay line of the commander lies between two full lists, a material the later list holds above the count the server held is counted as an unlogged gain and does not fail the replay. A count the server held above the list's still fails. A commander with no Powerplay line between the two lists is compared exactly, as before.
- **Why this rule.** The journal has no sign of a claim. Its only signs are that the commander is pledged and that the rank rose, and a reward can be claimed long after its rank was reached. The rule never fails wrongly. It was put to the owner beside one other rule: the same allowance only for a list with a rank line since the list before it, which keeps more lists exact and fails wrongly, for good, when a reward is claimed in a later session than the rank was reached in.
- **What it costs, accepted.** For a pledged commander the replay no longer catches a gain the server's own rules missed, on lists written from now on. The lists written before the commander pledged, 35 on the build PC, stay exact in every run.
- **The replay says how many.** Its count line gains the number of lists with an unlogged gain and the number of such materials, so a rise is seen.
- **It is the owner's change to section 11,** which an agent may not make by itself. The plan of cycle 23 carries it, with the row of that section's table.

- **An answer warns only when the Powerplay rank rose since the list** ("Option 1"). `materials`, `engineering_plan` and `material_trade` then warn that the materials of a rank reward claimed since are not in the counts, and say that going to the main menu and back refreshes them. The three descriptions also say, always, that the game writes no line for those materials, which covers a reward claimed in a later session than the rank was reached in. Put to the owner beside two others: a warning on every answer while the commander is pledged, which is never silent and is on every answer; and no warning, the sentence in the descriptions alone.

**Settled by the next login, the same day.** A login of a pledged commander writes a `Powerplay` line, after its list of materials. So a pledged commander has a Powerplay line after every list, and the replay's rule covers every later list of theirs, as chosen. That login's list had ten materials, each 5 above the count held, and none below (`docs/feature-requests.md`, "What the next login showed").

**The plan of cycle 23 is approved** ("approved", 2026-12-06): `plans/23-live-use-2.md`, after an Opus agent at xhigh had read it against the code and its twelve findings were applied. Three things were put to the owner with it:

- **The server instructions keep their clause "every answer says how old it is".** They have 2,997 of their 3,000 characters, so a clearer clause would mean rewording other parts. What `as_of` is goes into the sentence every state description ends with.
- **One more thing a journal check may print:** the symbol of a material the table holds whose display name in the journal differs from the table's name. A symbol is a game code. The display name is never printed. This joins the two exceptions approved before: a game code a table lacks, and a legal state word the list lacks.
- **The replay's rule covers every session of a pledged commander,** since each of their logins writes a Powerplay line. The replay still fails on a count held above the list's.

## 2026-12-07 — The blind test's findings

The blind test of the tool descriptions was run on 2026-12-06 (`docs/blind-test.md`). It found one fault in what is built and six gaps in the descriptions. The owner asked for the plan of a tuning cycle from them ("Yes, draft it"). Three choices were put to the owner first, one at a time, each with a recommendation. The plan is `plans/24-blind-test.md`.

**The owner's decisions:**

- **A kind's own name finds the whole kind** ("The whole kind"). A word that is a kind's own name, such as `frame shift drive`, finds every module of that kind, whatever its model and whatever else is fitted or stored. Until now the word was read first as one module's exact name, so with a plain drive and a drive with supercruise overcharge both in storage it found the plain one only, and with the overcharge drive alone it found that one. 23 of the 88 kinds have this shape.
  - **What it costs, accepted.** The plain model alone can no longer be asked for by name. Each row shows its model's own name, so the reader can tell them apart. A longer name, such as `Bi-Weave Shield Generator`, still finds that model alone.
  - Put to the owner beside two others: the exact name always wins, so that `frame shift drive` never finds an overcharge drive, even when it is the only one; and no change to the code, with a description that says honestly that the answer depends on what else is there.
- **The search reads `FSD`, and its description names the overcharge drive** ("Read FSD, name the SCO"). In `find_ships_and_modules`, `FSD` is read as the words Frame Shift Drive wherever it stands in a typed name, after the name as typed found nothing, and is then matched as any name is. So `FSD` is Spansh's plain drive, and `FSD (SCO)` the overcharge drive. The description gives Spansh's name for the overcharge drive and says that a search for one drive never finds the other.
  - **Corrected by the review of the plan.** Spansh lists three models of frame shift drive, not two: the third is "Mk II Supercharge Optimised Frame Shift Drive (SCO)". So the description names that one too, says that a search for one model never finds another, and does not speak of two drives.
  - **The abbreviation stays one fact.** `gamedata` owns it, and `app` hands the search a function when the program starts. `search` gains no import.
  - **This settles cycle 23's `FSD` rule,** which was added after that plan's approval and which the owner had not ruled on: it stays, and the search now reads the same table.
  - Put to the owner beside two others: `FSD` alone finds a station that sells either drive, in one call, which needs a module filter of several names through the search domain, the Spansh request and the row check; and a change to the description alone, with `FSD` still refused.
- **A final `s` is forgiven in every list of Spansh's** ("Every Spansh list"). The one place that resolves a typed name against a list of Spansh's tries the name again with a final `s` dropped from each word, when the name as typed found nothing: commodities, ships, modules, body materials, ring hotspot minerals, kinds of body, volcanism, atmospheres, faction states and Powers. When two names fit, none is taken and both are offered.
  - **A station's name and a system's name are never read this way.** That part of cycle 23's rule stands.
  - **It is the owner's change to a protected rule of cycle 23,** which said that no lookup but those of materials, modules and kinds of module drops an `s`. The lists of Spansh's now do too. An engineer's name, a blueprint's and an effect's still do not.
  - **Found by the review of the plan, and left as decided.** Spansh lists two passenger cabins under two spellings each ("MkII …" and "Mk II …"). A typed plural of one fits both spellings, so it is refused with both offered.
  - Put to the owner beside two others: the same rule for goods, ships, modules, materials and minerals only; and no change.

**Chosen by Claude in the plan, for the owner's approval with it:**

- An abbreviation is read one way on both sides: as the words it stands for, wherever it stands in a typed name. So the state tools also read `FSD interdictor`, which they refused.
- The other four findings are changes of wording, and no answer gains a property: `ship_loadout` says that a `modules` filter leaves none of the ship's figures out (the review of the plan corrected a first wording, "in every answer", which is false when a figure is not known); `fitted_module` says that it must find one module; `find_systems` says that `controlling_power` alone finds a Power's systems in any Powerplay state; and three descriptions say what is not shown, as `commander_ranks` does: the value of the ship the player flies and a ship's rebuy cost, the amount of a bounty or a fine on the player, and the faction that owns a station.
- The rebuy cost, the faction that owns a station and a bounty on the player are not built. The journal holds the first two, and they are recorded as possible requests.

**The review of the plan (2026-12-07).** An Opus agent at xhigh read the plan against the code and built its riskiest parts in a throwaway worktree. It found no blocker: the tests that failed in its trial were the ones the plan names, and no other. It reported six findings. Each was checked in the code, and two of them against the real Spansh, and applied to the plan:

- The sentence of `ship_loadout` and the three models of drive, as said above.
- `app.go` does not import `gamedata` today, as the plan said it did. It gains the import, which `app`'s row of the import rules already allows.
- The rule that no text gives a kind's own name as the name of one module is limited to the five texts of the state tools. `find_ships_and_modules` gives Spansh's names, among which "Frame Shift Drive" is one module's.
- Spansh's ring hotspot mineral is "Void Opal", not "Void Opals". Nothing was built on it.
- The two spellings of a cabin, as said above, and a note that each part of the work regenerates the schemas its own texts change.

None of the findings was a choice for the owner.

**Approved by the owner on 2026-12-07, on a condition that was met.** The three things chosen by Claude were listed to the owner with the draft. The owner then said to launch the run overnight "if the plan review comes back and it's in a good state and doesn't need any input from me". The run `blind-test` was launched on that word.

## 2026-12-08 — A name a list lacks is refused, with the names to choose from

Cycle 24 merged into `feat/searches` on 2026-12-07 (`f03bab6`), and not into `main`. Its own review found that the final `s` rule quietly searches for the wrong kind of star: a typed `M-type Star`, which Spansh spells "M (Red dwarf) Star", found "MS-type Star", and `CS Star`, which Spansh does not list, found "C Star". Claude offered three ways to patch the rule. The owner questioned the rule itself: dropping or adding an `s` is "kind of sneaky", a person at a search box knows which term is valid because autocomplete shows the options, and something akin to that might be done at the MCP level. Claude agreed and wrote a proposal (`docs/name-lookup-proposal.md`). The owner then asked whether a tool that lists names is needed beside a refusal that works like the dropdown; Claude agreed that it is not. The owner said "Yes, draft it". The plan is `plans/25-refused-names.md`.

**The owner's decisions:**

- **The searches read a name as typed.** A typed name finds a name of a list of Spansh's only when the two are equal once case, spaces and punctuation are set aside. The server never searches for a name the caller did not write.
  - **This takes back the third decision of 2026-12-07** ("Every Spansh list"): a final `s` no longer finds a name in any list of Spansh's. Cycle 23's protected rule stands again as written: no lookup but those of materials, modules and kinds of module drops an `s`.
  - Why: the rule saved one call, for a name such as `Void Opals`, and cost a quiet wrong search. It cannot be measured safe, because the names that break it are real names the list lacks, and there is no end to those.
- **A refusal shows the valid names.** A name the list lacks is refused, and the refusal gives the caller the names to choose from. For an agent, the refused call is where a person's dropdown would be.
- **No tool that lists names.** A refused guess costs the one call a look-up would cost, a right guess costs none, and agents guess before they look up. A blind test after the cycle shows whether a reader can fail to reach a name through a refusal; that finding would bring the tool back.

- **Names that share a word are offered, and the commodity list is held back** ("put word matching and the held-back commodity list into the plan"). The first draft gave the whole list in every refusal. The owner asked whether a refused call really returns the entire list.
  - **A wrong comparison of Claude's, corrected on the owner's question.** Claude had called the worst refusal "under half" of a normal answer, from a comment about a page of 25 rows in the worst case. A search answers 10 rows by default: the recorded answers take 2,700 to 6,500 characters with ten rows and 1,000 to 1,750 with three. The commodity list, 8,170 characters, is larger than any of them; the module list, 4,179, is about one page; each of the other eight is well under one.
  - **The rule.** A list of at most 200 names is given whole, after the closest names. Nine of the ten lists are so today. A longer list gives the names that fit by a final `s` or share a word with the typed name, when there are between 1 and 25 of them, and not the list; when none does, or more than 25 do, it gives the whole list. So `Void Opals` and `opals` get a few names, and `LTD`, a misspelt `tritum` and `limpets`, which Spansh does not list at all, get the whole list.
  - **No semantic search.** The owner asked whether the gap could be closed by a semantic search in place of one by spelling. A word is the unit that closes it: `opals` is not offered "Void Opal" by letters and is by words. Embeddings would need a remote service or a bundled model, and the caller is a language model already. Measured on 33 typed commodity names and 13 module names: wherever the letters gave a wrong or an incomplete set, the shared words gave the right names.
  - **What it leaves, accepted.** A typed name that shares a word with wrong names only, while the right name shares none, gets those names and no list. No realistic example was found. A blind test after the cycle shows whether it happens.

**Chosen by Claude in the plan, for the owner's approval with it:**

- **Five names close in spelling are not enough,** which is why the list comes too: `M-type Star` is not offered the red dwarf, and a player's short form such as `LTD`, `AFMU` or `T9` is offered nothing. All ten lists together take 17,836 characters, of the 45,000 a result may hold.
- **What the project knows ranks the closest names, and no longer chooses.** The name a final `s` step would have found comes first, then the names close by letters, then the names that share a word. Letters come before words because a misspelt name is closest by letters: `Pythn Mk II` shares two words with "Anaconda Mk II" and none with "Python MkII". The text calls them the closest names and says what makes a name close; it never says which one was meant, and never that they are spelled like the typed name.
- **The two limits, 200 names and 25 names.** The most commodity names one word brings today is 23.
- **One refusal for the whole call,** with every unknown name of every list it names. Today a call is refused at its first.
- **A refusal never passes the result budget.** A list that would take it past is left out whole, and the text says so. No recorded list comes near.
- **The four descriptions say that a name the list lacks is refused with the names to choose from,** so that a caller who is unsure types the likeliest name.
- `internal/match` gains one function, the names that share a word. What it has does not change, and the state tools do not use the new one.

**Drafted on Claude's recommendation, and decided by the owner with the approval below:**

- **`FSD` is refused in the searches,** with "Frame Shift Drive" offered first. This takes back the reading of `FSD` in the second decision of 2026-12-07; the rest of that decision stands, and the description still names Spansh's three models of frame shift drive. The one table of abbreviations stays in `gamedata`, and the search uses it to rank. The state tools read `FSD` as before: there the word names the kind and finds every model, so it picks none.
- **The state tools keep their final `s`,** from cycle 23. Their tables are the project's own and complete, so a real name matches as typed, and each answer names the rows it shows.

**The review of the plan (2026-12-08).** On the owner's word, an Opus agent at xhigh read the plan against the code and built its risky parts in a throwaway worktree. It found nothing that breaks the build or the design, and confirmed every count and example of the plan's measurements. It reported five findings. Each was checked in the code and applied to the plan:

- The text of a refusal was to call the closest names "the names spelled most like" the typed one. That is untrue of a name offered for a final `s`, an abbreviation or a shared word: "Frame Shift Drive" is not spelled like `FSD`. The text now calls them the closest names and says what makes a name close.
- With shared words ranked before letters, a misspelt name lost its place: `Pythn Mk II` was offered "Anaconda Mk II" before "Python MkII". The reviewer reported it for the owner's information. Claude changed the order, letters before words, which also keeps the names today's refusal offers in their place.
- A comment in `app.go` says the search reads `FSD` as Frame Shift Drive, which it no longer does, and the plan forbade touching the file. The comment may now be reworded; the line of wiring is held by a check.
- The live test was to check the result budget through `toolkit`, which `cmd/elite-mcp` may not import. It no longer checks it; two other tests do.
- Three tests the plan said stay true do not, and one test of an earlier cycle gains names after the one it expects. The plan now names them.

**Approved by the owner on 2026-12-08** ("approved"). The question put to the owner named the two points drafted on Claude's recommendation, `FSD` refused and the state tools unchanged, and said that on a yes the docs are committed and the run is launched. The run is `refused-names`. The standing pull request to `main`, which holds cycle 24, stays open: the run moves it forward when cycle 25 has merged, and it is best merged only then, so that `main` never has the final `s` rule in the searches.

## 2026-12-09 — The Law & Disorder update: what changes now

The game's update 4.5.0.0, "Law & Disorder", was released on 2026-12-09. `docs/research/law-and-disorder-impact.md` holds what it means for the server, and its section 3.0 says what can be planned on Frontier's update notes and Spansh's data, and what waits for a journal of the new build. On 2026-12-09 the owner's journal folder held no file of the new build, so cycle 26 covers the first part only. The owner asked for its plan the same day ("build a plan for the cycle") and decided three points, each put to them with a recommendation.

- **`find_stations` gets a `record_cleaner` service in this cycle** ("Add it now"). The update removed Interstellar Factors, and the most serious bounties are now cleared at a Record Cleaner. Spansh lists that service under the raw name `UnderworldContact`, which EDDI and EDDiscovery name Record Cleaner. At about 17:15 UTC it was on 57 stations in 43 systems: 54 stations in a system of medium or high criminal security, where the update notes put Record Cleaners, and 3 in a system whose row Spansh had not updated since before the release. The risk the owner accepted: if Spansh gives the raw value a proper name, a search for the service fails with a clear error until the mapping is changed, and a live test catches it.
- **`interstellar_factors` leaves the list of services.** This follows from the update notes and was not put as a question: the service no longer exists, and Spansh's stations lose it as players dock at them again.
- **Acceptance question S3 becomes the Record Cleaner question** ("Record Cleaner"): "Where is the nearest Record Cleaner to Deciat? I do not want a fleet carrier."
- **The Kill Warrant Scanner is marked as removed** ("Mark it as removed"). The tables keep every row of it, because journal lines inside the look-back still name the module and the server must be able to name it. `gamedata` gains one fact, that the game removed this kind of module in 4.5.0.0. `engineers` stops listing it among what an engineer works on, and a question or an engineering plan that names it is answered with the removal. A loadout or a list of stored modules the journal recorded still shows one by name.

Drafted into the plan on Claude's recommendation, for the owner to approve with it:

- **Three new security levels for `find_systems`: `low_criminal`, `medium_criminal`, `high_criminal`,** mapped to the three raw values Spansh's list holds. A row with one of them shows no security today.
- **`anarchy` keeps its name.** Spansh still names the level "Anarchy", and 8,230 inhabited systems still carried it at 17:00 UTC because nobody had visited them since the update. The tool's text says what the level means now: no police, which the game calls un-policed.
- **`stored_modules` no longer says whether a module is hot.** The update notes say hot modules no longer exist. The journal reader and `commander` go on reading the key, and the stored-module replay goes on comparing it, until a journal of the new build shows what the game writes now. `stored_ships` keeps its `hot`: a ship can still be notorious, and only one community source says the key left the list of stored ships.
- **One new acceptance question, Y5:** "Which systems within 100 ly of Sol have a criminal security level?" It puts the new levels through the built program against the real Spansh on every run. At 17:26 UTC Spansh had 22 such systems.
- **The journal checks of `livecheck` are not steps of this cycle's validation.** The cycle changes nothing they read, and a step proves it. The owner may play the new build while the run works, and those checks are expected to flag what the update changed in the journal, which is the next cycle's subject. Claude runs them after the owner's first session in the new build.
- **The wording "the game's documentation lists" nine legal state words stays for now.** Frontier's manual lists seven and the community's copy adds two (the research, section 4.1). The texts are corrected in the journal-side cycle, which reads them again against a journal of the new build.

Left for the journal-side cycle: the `Hot` keys in the reader, the legal state words, the voucher rules, the module table's new rows and the new power plant, and whether the game wrote a line when it took a Kill Warrant Scanner away.

The plan was checked against the code by an Opus reviewer in two rounds, with a trial build, before the owner read it. The first round found three steps of the validation that would have failed on correct work and ten smaller points; the second found one amended contract that contradicted itself and four smaller points. All were checked against the code and fixed. Spansh's lists were fetched again at 22:50 UTC and had not changed.

**Approved by the owner on 2026-12-09** ("plan approved"), with the points drafted on Claude's recommendation. The run is `law-and-disorder`.

The owner also asked for a job that watches whether Spansh gives its raw values proper names and prepares the fix, without depending on the PC ("it would have to run remotely"). It is a cloud scheduled task of the owner's Claude account, created on 2026-12-09: every Wednesday at 17:00 UTC it compares Spansh's lists with the names mapped on `main`, and if a name changed it opens a pull request against `main` for the owner to merge. It never merges. Until cycle 26 is on `main` it has nothing to watch.

## 2026-12-10 — The journal of the new build: what changes

The owner played the game's build 4.5.0.0 on 2026-12-10 and the journal was read (`docs/research/verification/law-and-disorder.md`, "Third check"). The game took a stored Kill Warrant Scanner without writing a line, so `TestReplayStoredModules` fails on this PC. The owner also asked to be told of any part of the server that is brittle against a change of the game ("if you identify any parts of our mcp server that are brittle that we should adjust to be more resilient to change, then let me know"). Six were named to them: the replays' missing rule for a removed module; descriptions that state the game's rules; no word to the reader of an answer when the game is newer than the build the server was checked against; the generic error a renamed value of Spansh's gives; tests that use the current vocabulary as their stock example; and new modules that wait for a row from an outside source. The decisions are put one at a time.

- **A replay sets aside a module the game removed, and only such a module (owner: "Yes, strict rule").** A module the server held, of a kind `gamedata` lists as removed, that a list or loadout no longer names is set aside when the build that wrote the list or loadout is the removing update or a later one. It is counted in a figure of its own. A module of any other kind that is held and not listed still fails the check. So a kind the game removes before the server's list has it turns the replay red: that failure is how the removal is noticed, and adding the kind to the one list then corrects the texts, the refusals and the replay together. The owner asked what an agent sees meanwhile: the replays are development checks and no answer depends on them; `stored_modules` and `ship_loadout` show a removed module until the game next writes the list or that ship's loadout; `engineers` and `engineering_plan` go on offering the kind until the list has it.

- **A state answer warns when the game is newer than the build the server was checked against, for an update and not for a hotfix (owner: "Updates only").** The server holds the game version its tables and rule texts were last checked against, today 4.5.0.0. When the newest journal file read comes from a version that is newer in its first three numbers, such as 4.5.1 or 4.6.0, every state answer carries one warning that the engineers, blueprints, modules and rule texts may be out of date. A hotfix, which changes the fourth number alone, gives none: hotfixes follow an update within days and seldom change what the server reads. By Frontier's list of 2026 an update came every six to ten weeks. The warning ends when the notes have been read, the one constant raised and the owner's copy built again. It does not reach the search tools, which read no journal file when a search names its system.

- **The new modules EDDI has are added to the module table in this cycle, before the second source can confirm them (owner: "Yes, go with your recommendation").** EDDI's `develop` branch has had, since 2026-12-06, six module rows of four new kinds (the Scanner Scrambler, the Manifest Scan Neutraliser, the FSD Destabiliser Mine Launcher in three sizes and the Emissions Sink Stabiliser) and the Copperhead's five armour rows. The armour needs no row of the table: its generic armour rows already find the Copperhead's armour codes, with the names EDDI gives them, as they find any ship's plain armour, so the cycle adds four rows. Claude had told the owner the armour would be added; the review of the plan showed it was there. The owner's station sold one of the new modules, `hpt_scanjammer`, on 2026-12-10. FDevIDs, which the cross-check compares the table with, has none yet. The cross-check takes FDevIDs' rows and looks each up in the table, so a row FDevIDs lacks is not compared and needs no accepted difference; the new rows are compared the first time FDevIDs has them. The names are written as Frontier's update notes write them, "FSD Destabiliser Mine Launcher" and "Emissions Sink Stabiliser", where EDDI writes "Destabilizer" and "Stabilizer". The Rapid Plasma Accelerator and the Super Low Emissions Powerplant are in neither source and wait. No source read says whether an engineer works on the new kinds, so no text of the server may say that none does: today `engineering_plan` answers "no engineer works on the …, so it cannot be engineered" for a kind with no row of who works on it, which would be a claim without a source for these four. Without the rows a fitted Scanner Scrambler is shown by its game code with a warning, and the symbol check fails on this PC. Claude had first told the owner that no approved source had the rows; that was wrong, and the owner was told so.

The plan, `plans/27-journal-of-4-5.md`, also holds these points, drafted on Claude's recommendation: the server reads and shows no `Hot`, on a ship or a module, which takes back cycle 26's rule that the reader keeps it; the texts on the legal state words say that Frontier's journal manual lists seven of the nine and the community's documentation the other two; the text of `unclaimed_vouchers` on a broker's cut says what a redemption line gives and that the update removed Interstellar Factors; a value the Spansh adapter maps and Spansh no longer lists gives the model a text that says so, where it read that Spansh's "search format may have changed"; and `CLAUDE.md` gains a section on where to look when the game updates. The warning's words avoid "out of date", which every state description uses for a part the player can refresh.

An Opus reviewer checked the plan against the code on 2026-12-10. It found one Validation step that would have failed on correct work, a list of tests expected to fail that was wrong in several places, and ten smaller points; each was checked against the code and applied. Its trial showed that the replay's rule makes `TestReplayStoredModules` pass on the owner's journals with `removed_kind=1`, and that `engineering_plan`'s largest answer still fits with the new warning. **The owner ruled the same day that a plan review does no trial build from now on** ("Quit it with the trials during plan reviews from now on. That should be a really rare thing to do."): Claude's brief had asked for five trial parts, which came to a rough build of most of the cycle, and most of what the review found needed none.

**Approved by the owner on 2026-12-10** ("approved. commit and push."), with the points drafted on Claude's recommendation. The run is `journal-4-5`.

## 2026-12-10 — The answer budget rises to 70,000 characters

After cycle 27 the largest answer any test builds was `engineering_plan`'s, at 44,434 of the 45,000 characters allowed, which left 566 characters for a text every state answer carries. The owner asked: "Should we bump up the limit?" Claude recommended leaving it at 45,000: nothing was failing, the worst case is built by a test and a real full answer is about half of it, the budget was the server's own margin under the 50,000 characters at which Claude Code moves a tool result into a file and gives the model only its path, and only one tool was close, so the fix belonged in that tool.

**The owner decided otherwise: "Bump it up to 70,000."** `toolkit.ResultBudgetChars` is 70,000 from 2026-12-10.

What follows from it:

- **The budget is now above that line of Claude Code's.** The test that held the budget under 50,000 is gone; `TestResultBudgetIsTheOwnersChoice` holds it at 70,000. An answer between 50,000 and 70,000 characters passes every tool's test, and Claude Code moves it to a file unless the tool sets `_meta["anthropic/maxResultSizeChars"]` (`docs/research/stack-and-prior-art.md`, the table of limits). No tool sets it, and none will: asked whether the tools should, the owner said the same day that the model still gets the whole answer, in a file, and "That's not a problem at all."
- **No answer is larger today.** Nothing but the constant, its test and comments changed: `MaxPlanEntries` stays 11, the stored pages stay at 50 rows, and every other page and limit is as it was. Each was set against the budget of 45,000, and its comment now says so.
- **One text can grow at run time.** The refusal of a search for names its lists lack gives each list whole while the text stays within the budget, so it can now reach 70,000 characters where it stopped at 45,000.
- **Not checked:** where the Claude desktop app, which runs the owner's copy of the server, draws its own line for a large result; and how many tokens 70,000 characters of an answer are, against Claude Code's default maximum of 25,000 tokens.

## 2026-12-10 — The weekly check of Spansh's names is turned off

The cloud scheduled task of 2026-12-09 ("The Law & Disorder update: what changes now") watched whether Spansh gives its raw values for the Record Cleaner and the three criminal security levels proper names, and was to open a pull request against `main` with the new mapping. The owner asked: "is the recurring job that checks spansh still necessary? or should we get rid of it?" Claude recommended getting rid of it, and **the owner decided: "Yes, turn it off."** It was disabled the same day, before its first run; it is not deleted, which only the owner can do, on its page in their Claude account.

Why it is no longer needed:

- **The server says so itself since cycle 27.** A search that asks for a value whose string Spansh's list no longer holds is refused with a text of its own (`*search.SourceValueMissingError`): Spansh has probably renamed it, no search was made, and the server must be updated. Other searches go on working.
- **Its pull request would have saved little.** It would have gone against `main` outside the cycles, and the merged work is checked before the owner merges it, which is about the work of making the fix: one mapped string and the recorded files that hold it.
- **It had never run,** so its steps were untested, and it carried three connectors it had no use for.
- **The live tests against Spansh fail on a rename** whenever they are run, in every cycle's validation and every check of a merged branch.

What is given up: early notice. Between a rename and the fix, a row no longer shows the renamed service or security level, and nothing says so: the adapter drops a service it does not know and leaves a security level it does not know empty. Only a search that asks for the value gets the text.

## 2026-12-10 — Powerplay, the current system's politics and reputation: what is built

The owner asked for a plan for the Powerplay requests P1, P2 and P5 of `docs/feature-requests.md`: "build out a plan for Powerplay group P1, P2 and P5". The research is `docs/research/powerplay-and-reputation.md`; its spot-check, with a read-only probe of the journal files of the build PC, is `docs/research/verification/powerplay-and-reputation.md`. The plan is `plans/28-powerplay-and-politics.md`.

**The server now reads the Power, the rank and the merits of the Powerplay lines.** The request decides it: P1 cannot be built otherwise. It takes back a rule of cycle 23, that no key of a Powerplay line is read and that no event can hold the Power. What stays: which Power the owner is pledged to, their rank and their merits are never written into the repository, a plan, a fixture or a commit, and a fixture names a Power that does not exist in the game.

Five decisions were put to the owner, one at a time, each with a recommendation. The owner took the recommendation each time.

1. **Two new tools, and reputation in `commander_ranks`.** `powerplay_status` gives the pledge: the Power, the rank, the merits. `current_system_politics` gives the system the player is in: its Powerplay state, the Powers there, each faction and the player's standing with it. The reputation with the superpowers is four rows in `commander_ranks`, beside the navy ranks. Put beside two others: one tool for everything, and the system's part inside `commander_status`.
2. **The server instructions may be up to 3,600 characters** ("Raise to 3,600"). They were at 2,997 of the project's own 3,000, a figure of cycle 12, and two new tools need about 250. Claude Code cuts instructions at 4,096 characters (`docs/research/stack-and-prior-art.md`). The limit of a tool's own description does not change. Put beside two others: keep 3,000 and shorten the other tools' words, and 4,000.
3. **`powerplay_status` shows the merits earned in the current weekly cycle, and when the cycle ends.** The journal has no field for either. The cycle is taken to turn over every Thursday at 07:00 UTC, the start of Frontier's weekly maintenance, and the merits are the sum of the journal's merit lines since then. It is an estimate, and the tool says so: Frontier pays some merits during the maintenance, and no source says that a line is written for them. Put beside two others: the end of the cycle alone, and neither.
4. **`powerplay_status` shows the merits the next rank takes.** Frontier has published no table. The rule is the one community sources and several trackers agree on: 2,000, 5,000, 9,000 and 15,000 merits for ranks 2 to 5, then 8,000 more for each rank. It is written in the server's own code, the tool says whose rule it is, and a check on the journals fails when the game gives a rank the rule says is not earned yet. What a rank unlocks is not shown: no source the project may copy from has that table.
5. **Reputation with a superpower is shown as the number and as a word; reputation with a faction as the number alone.** The six words and their thresholds are in Frontier's journal manual, for the superpowers. No source says that they hold for a faction. Put beside two others: words for both, and numbers only.

Points the plan holds on Claude's recommendation, which the owner approves with the plan:

- **A login says nothing of the pledge.** The first draft of the plan took a login with no `Powerplay` line to mean that the commander is not pledged, since 5 of 5 logins since the pledge on the build PC had the line. A second probe the same day, after more play, found a login of a pledged commander with no such line. So the server holds a pledge until a `PowerplayLeave` line ends it. `pledged` is false only then, or when no journal file within the look-back holds a line of the commander that says anything of a pledge, and the answer then says how far back the server read. For such a commander, the first call so reads every journal file inside the look-back, as the stored tools do.
- **The game's words are passed on unchanged:** a Power, a faction, a state, a government. The server holds no list of them and explains none. A faction's happiness is the game's own text, since the one table read disagrees with the game.
- **A system's control figures are passed on as the game wrote them,** with what community tools take them to mean, said to be their reading. Frontier documents none of them.
- **Not shown, and said so:** the weekly assignments, which the journal does not hold; what a rank unlocks; and what the game does to a pledged player in another Power's system.
- **A rule about the game written in the server's code is not copied material.** The cycle's turn-over, the merits of a rank and the reputation bands are facts that Frontier's notes and manual state, or that several community sources agree on. No file, table or wording is copied, which is what the rule of cycle 13 on copied material asks.

## 2026-12-11 — The power file: no figure, a file the server cannot use, and another ship's file

A chat session of the owner's that used the owner's copy of the server reported that every `ship_loadout` answer said the game's power file "was being rewritten", while the file was hours old and whole. The report and what was checked are in `docs/feature-requests.md`, "Fourth round". What follows was decided the same day, for cycle 29. Its plan is `plans/29-the-power-file.md`.

**What was found** (read-only; counts, key names and yes-or-no answers only):

- **The game leaves the `Power` key out for some modules of `ModulesInfo.json`.** Read three times as the game rewrote it, the file held 31 modules, and 3, 1 and 1 of them had no `Power`: each a hull reinforcement package or a module reinforcement package, none with a `Priority`. The reader required the key on every module, so one such module made it refuse the whole file.
- **The reader had one word for two things.** A file caught while the game writes it and a file that is whole and that the reader cannot use were both "not ready": read ten times, with nine waits of 50 ms, and then answered as "being rewritten by the game". That was false for a whole file, and each call took about 470 ms.
- **The live checks did not catch it.** `TestLivePower` passes with no usable power file. It printed `used=0` in the runs of cycles 27 and 28, and Claude read only that it passed.
- **A power file from before a change of ship was shown as this ship's.** By the tuning cycle's rule such a file is stale and still used. Over the 37 journal files of the build PC there are 16 stretches aboard one ship; at the start of 12 the file on disk had been written aboard another ship, and through 3 of them the game never wrote it again.
- **The journal says when the game writes the file:** a `ModuleInfo` line, with a time and nothing else, at each write. The reader does not decode it.
- **`judgeRoute` answers "no route plotted" for any state of its file it does not name,** so a new state must be named there.

**The owner's decisions** ("Yes, write the plan", to the four points, and the approval of the plan):

- **A module the file lists with no figure has no figure.** The file is used, the draw is the sum of the figures it gives, and the module has no `power_mw`. The report proposed reading it as 0 MW; the sum is the same, and no figure is invented. No text says that such a module draws no power, since the server does not know why the game leaves the figure out.
- **A side file that is whole and that the server cannot use has its own state and its own words, and is not read again,** for all four side files, through the one routine. Whole means well-formed JSON. A file that is empty, cannot be read or is not whole is read again as before.
- **A power file the journals show was written while the player's ship was another than the one flown now gives no draw,** and the answer says so and how to get this ship's. The ship stays the player's ship while they are in its SRV, so a file written there before the player left that ship for another is such a file too. This takes back one part of the tuning cycle's decision of 2026-12-06, by which a file from before a change of ship was stale and still used. What stands of it: a file of the ship flown now is stale after a module line, and after the player left the ship and came back; a file from a time at which the journals do not show the player's ship is stale and used; and a file that is not stale is used only when it lists the ship's power plant.
- **The live checks fail on a whole file the reader refuses.** A new check reads all four side files, and the power check fails on such a file too.

**Chosen by Claude in the plan, and confirmed by the owner with its approval:**

- `commander` keeps the history of the ship flown, and the two times it kept before, when the first ship was seen and since when the ship flown is flown, are read from it.
- The `ModuleInfo` journal line is not decoded: the history says which ship a file was written aboard, and none of the 88 writes was in the second of a change of ship.
- No property is added to `ship_loadout`. The schema texts say what an absent `power_mw` means.
- The sentence for a legal state that is not known also says that `Status.json` may not have been usable. It said only that the game had not written the legal state, which was not true of a file the server could not read. The stored answers of three scenarios change by that sentence.
- A power file from a time at which the journals do not show the player's ship is still used, flagged as possibly out of date, and its words now say that the journals cannot show which ship its figures are of. That is a file older than every journal the server can read, or one written after a login on foot or in the SRV and before the first line that names the ship. Not using it was weighed and set aside: when such a file is this ship's and no figure has changed, opening the panel writes no new file, and the answer could then never give a draw.
- A sentence of the `ship_loadout` description said that a file which does not list the ship's power plant is left out. That was wrong for a stale file, which is used whatever power plant it lists, and is corrected. So was its sentence that the draw is stale when the journals "do not reach back that far": after a login on foot or in the SRV the journals reach back and still show no ship, and the sentence now says that they do not show the ship. The description is 3,982 characters after the change, of the 3,999 its limit allows, so what a figure means beyond that is said in its schema text.
- The hint on how to get the draw does not change: the game did write the file when the modules panel was first opened aboard the new ship, as the report's addendum says.

**The review.** One Opus agent at xhigh read the plan against the code, with no trial build. It had two blockers, both sentences the plan fixed word for word that were false in one case: the description's sentence on the power plant, for a stale file, and the words for another ship's file, for a file written in the SRV of the ship left. It had ten smaller points. Each was checked against the code and applied, and the same reviewer read the fixes. That second look found one more sentence false in one case, which Claude's own rewording of the stale warning had made so, and four smaller points; all were applied. The last word fixes were not read a third time.

**The plan is approved (owner, 2026-12-11: "Yes, approve and run").** The approval covers the choices above. The run is `power-file`.

**Built (2026-12-11).** Cycle 29 merged into `feat/searches` as PR #41 (`a639da5`), with no drift from the plan: all 19 validation steps passed in the first round, and the one review round left two nits, both in test code, which were fixed on the owner's word (`4c833c5`). Every text fixed above is in the code word for word, and the `ship_loadout` description is 3,982 characters. On the build PC the power check now uses the power file, which it did not before, and the new check of the four side files finds each present. The plan is `docs/plans/29-the-power-file.md`.

## 2026-12-11 — The plan set from cycle 30: scope, privacy and sources

The owner asked for plans for every open request of `docs/feature-requests.md`, written the same day, and answered four questions about them. The research behind the plans is in `docs/research/verification/spansh-probes.md` (section 16), `docs/research/table-sources-second-round.md`, `docs/research/powerplay-and-crime-rules.md` and `docs/research/journal-keys-second-round.md`.

1. **Scope and order.** One set of plans, in this order, so that what the day does not reach is the least useful part: small additions to tools that are built (requests 3, 4, 6, 10 and the sentence of F5); another ship's last loadout (1, and 3 for a stored ship); the signals of the current system (7); fines and bounties (8, the journal side); minor factions in the searches (9 (a) to (d)); Powerplay in the searches (P3, P7, P8); Powerplay goods and rare goods (P6, P4); synthesis (the second half of 4).
2. **Every plan can reach `main` alone, and none needs a later one.** All are launched once they are ready and reviewed. A run still needs the owner's word.
3. **Privacy.** A search may read the pledged Power from the journal and send its name to Spansh, and the answer then says so, as a search already does with the system the player is in. A faction's name that goes to Spansh is always an argument the caller passed: the server sends no faction it read from the journal. Nothing else read from the journal goes to Spansh.
4. **Sources.** Spansh stays the only source of the searches; EDSM (request 9 (e)) stays out. A new table is copied only from EDDI, EliteDangerousCore or EDEngineer, as `NOTICE` says. A rule of the game that no source settles is not built: the tool says what is not known.
5. **Research, decisions and probe records are committed to `feat/searches` as the planning goes.** Nothing goes to `main`.
6. **The server instructions may be up to 4,000 characters** ("grow to 4,000 characters"). On 2026-12-10 the owner chose 3,600, with 4,000 put beside it. The text is 3,446 characters, and the four new tools and two new kinds of search of this set need up to 540, so 3,600 no longer holds them. Claude Code cuts instructions at 4,096. Put beside one other: keep 3,600 and shorten the words of other tools.

**Not planned, with why:** EDSM as a second source (the owner's decision of milestone 1, and the faults found in its faction data); a ring filter on `find_systems` (a system record holds no rings, and the systems search ignores a ring filter); the signals of other systems, a system's merit modifiers and a table of the activities a Powerplay role allows (no source holds them; Frontier states the activities only inside the game and has changed them in at least eight updates); a threshold of a system's Powerplay state (every number is the community's, and two are disputed); an estimate of the rolls that raise an engineer's rank (no source has a figure); a page token (it changes every paging tool's arguments); notoriety (the journal of the game's build 4.5.0.0 gives it nowhere); an allocation limit for a rare good (no source has one).

**Defaults the plans take, confirmed by the owner on 2026-12-11** ("Confirm all eight", to the eight points put to them the same day; and of the last, "yes, i do want to base it off the new crime lines from the community schemas"):

- The black-market sentence of F5 goes into `find_stations`.
- Another ship is named by its id, the number `stored_ships` shows. `material_trade` is not given another ship.
- The signals tool counts fleet carriers and never names them. Its symbol check may print a signal type word its list lacks: one more exception to what a journal check prints, as a legal state word is.
- Factions that must be absent are dropped by the server over a bounded scan, because Spansh cannot exclude.
- Synthesis is built on EDEngineer's 65 recipes alone, and where sources differ, EDEngineer's recipe is taken. EliteDangerousCore's fuller file is not copied: its upstream could not be read, and the file's own comment names Inara as its origin.
- Fines and bounties are built although no crime line of the build 4.5.0.0 has been seen on the build PC. The form of that build is read from the community's journal schemas (`jixxed/ed-journal-schemas`), which `docs/research/journal-schema-comparison.md` found right in every key's name, place and JSON type against every line of the build PC's journals. The owner's rule for such a source: "If it matches us perfectly, then we can consider it reliable and keep the changes based off of that data source." So a key's name, place and type are taken from them and nothing else; what such a line wrote is listed and never added up, since no source says what its figures mean; and the tool says what its reading rests on and what rests on older builds. A payment line clears the estimate by the rule of the older builds whichever build wrote it, and the tool says that its rules are those of the older builds. The crime check may print the name of a key of a crime or payment line that its list lacks, never a value: one more exception to what a journal check prints.

**The display texts the reader does not read go into the plan of small additions, not a plan of their own** (the owner, 2026-12-11, on being told they would need one: "why does that mean they need their own plan? they sounds like really small changes that could be folded into another plan"). `docs/research/journal-schemas-against-the-reader.md` found four values the game can write as a symbol, each with a key beside it that holds the text a player sees, which the reader does not read: a station's name, the name of a mission known only from the login's list, a conflict's stake, and a modified value given as text. They are one more item of the first plan of the set. The two other things that report names are not planned: the engineer list that is dropped for an entry with no id, and the vessel of `LaunchVessel`. Only the schemas speak of either, and no line of the build PC shows one.

**Built (2026-12-12).** The run `requests-30-37` merged all eight plans into `feat/searches`, as cycles 30 to 37: PRs #43 and #45 to #51, the last as `2e6acd7`. Every validation passed in its first round, and no cycle stopped. The reconciler found two drifts, both in plan 37 and neither one a decision of this section: an optional `note` on a source of the manifest, and a comment that no longer counts the tools (`docs/plans/README.md`, "Built differently from the plan"). The server offers twenty-six tools, four of them new: `current_system_signals`, `fines_and_bounties`, `system_factions` and `synthesis`. Checked on the merged branch the same day: the journals of the build PC now hold crime lines of the build 4.5.0.0, and the reader built from the community's schemas took each of them whole (`live crimes:` with `of_checked_build=4 not_read_of_checked_build=0 unknown_keys=0`); no line has yet held one of the four display texts. The plans are `docs/plans/30-small-additions.md` to `docs/plans/37-synthesis.md`, and `docs/status.md` holds the record of the run.

## 2026-12-12 — The plan set from cycle 38: trade and smuggling

The owner asked for the fix of the criminal security levels and for requests 1 to 5 of the fifth round of `docs/feature-requests.md` to be planned ("yes, start planning the fix and requests 1 to 5"), and decided six points the same day. The research behind the plans is `docs/research/trade-and-smuggling.md`.

1. **The fix in the session, the rest in one run** ("Yes, that split"). The fix of the criminal security levels was made in the session by one implementer and went to `main` before the run, in PR #53. Requests 1 to 5 are four plans in one run, each able to reach `main` alone: one station's market from Spansh (request 4); more in `find_stations` (request 5), with the warning of point 5; the trade log (requests 1 and 2); and the current market from `Market.json` (request 3). The order follows the play session's priorities: the goods Spansh lists a station as prohibiting first, then the trade log.
2. **The server instructions may be up to 4,089 characters** ("Yes, option A"): `maxInstructionsChars` goes from 4,000 to 4,090, just under Claude Code's cut at 4,096, and every check is `n >= maxInstructionsChars`. The text was 3,945 characters, and the new tools and filters did not fit under 4,000. Plan 38 shortens the existing text by at least 160 characters, each tool keeping its name and the kind of question it answers, and each plan holds its new words to a cap: 60, 40, 90 and 80 characters, 270 in all, so 4,055 at most. This replaces point 6 of "The plan set from cycle 30: scope, privacy and sources".
3. **The observed black market prices are a section of `trade_log`,** not a tool of their own ("Yes, in trade_log").
4. **The government Spansh calls Anarchy is `criminal`** in `find_stations`' filter and on its rows, the game's word since 4.5.0.0 ("Yes, criminal"). The texts say that Spansh and the game's symbol still call it Anarchy, and `anarchy` stays the security level of a system with no police. The filter offers every government of Spansh's list, in the game's own words.
5. **A search warns when Spansh's list for a filter it used holds a value the server does not map** ("yes please"), in place of a check at startup or a daily job. The case it answers: if Spansh renamed a security level again, then while both names are listed a search sends the one the server knows and quietly misses the systems listed under the other. Not at startup, since the desktop app starts the server long before any search and only an answer reaches the user; not a daily job, since renames are rare and step 5 of "When the game updates" in `CLAUDE.md` runs the live tests. The filters covered are `find_systems`' security, allegiance and Powerplay state, `find_bodies`' Powerplay state of a body's system, and `find_stations`' government, material trader and technology broker. A rename while the server runs is seen only after a restart.
6. **Exobiology, the sixth round, is planned after this run, as a set of its own** ("After this run").

**Not planned, with why:** request 6, smuggling routes (it waits until these are built, and needs a decision on scope against "Trade route planning" in `docs/features.md`); a black market price modelled on the galactic average (no source ties one to the other); the body an orbital station orbits (Spansh names none); an allegiance filter on `find_stations` (not asked for, and Spansh leaves the allegiance out when it is Independent, so a filter for it would find almost none); where a black market should be by the rule of the 4.5.0.0 notes ("eligible" ports are not defined, and two older rules may still hold).

**Defaults the plans take,** listed in the set's overview for the owner to overturn; the owner read the overview and had the plans drafted from it ("Yes, draft them"):

- `station_market` answers for one station: the nearest of the name to the system named, or else to the player's system, with how many others carry the name.
- The entries a station does not trade are left out of `station_market` and `current_market`, and counted; no argument brings them back. The traded entries come a page at a time.
- `find_stations` filters by one prohibited commodity, and its rows do not list the prohibited goods; `station_market` does.
- `station_types` offers Spansh's types but the fleet carrier's and the settlement's, which keep their own switches.
- `updated_after` takes a time; the window ends now, so a record dated in the future is left out, and a time in the future is refused.
- `trade_log` takes `since`, a commodity, and `only`: `smuggled` (any of the three marks), `black_market`, `stolen` or `illegal`. It lists the newest trades first, a page at a time, with the totals over every trade kept.
- `current_market` shows the file whatever station it is of, and says whether it is the station the player is at.
- The warning covers `find_bodies`' Powerplay state of a body's system as well as `find_systems`' Powerplay state, since both share one vocabulary; `find_bodies`' ring types and `find_ships_and_modules`' module rating are not covered, since they were not asked for.

**Built (2026-12-13).** The run `requests-38-41` merged all four plans into `feat/searches`, as cycles 38 to 41: PRs #54 and #56 to #58, the last as `696636d`. Every validation passed in its first round, and no cycle stopped. The reconciler found two drifts, neither one a decision of this section: plan 38's test and comments held the old scope of the rule of which station queries read a row's prohibited goods, which plan 39 widens, and plan 41 made false a clause plan 40 had written in `docs/features.md` (`docs/plans/README.md`, "Built differently from the plan"). The server offers twenty-nine tools, three of them new: `station_market`, `trade_log` and `current_market`. Its instructions take 4,031 of the 4,089 characters they may have, so the next new tool needs room found first. The plans are `docs/plans/38-station-market.md` to `docs/plans/41-current-market.md`, and `docs/status.md` holds the record of the run.

## Open items

- Decide whether the dev merge command in `agentic-dev` is fixed, and where: on `main`, on the Windows branch, or not at all ("The Windows edits stay on their own branch").

Current state and ordered next steps are in `docs/status.md`.
