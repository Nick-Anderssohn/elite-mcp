# Running the agentic-dev PR-cycle workflow on Windows

**Date:** 2026-12-02
**Scope:** `workflows/pr-cycle.workflow.js`, `workflows/pr-cycle-orchestrator.workflow.js`, `skills/run-pr-cycles/SKILL.md`, and the helper `scripts/pr-wait.py` they call. Repo examined: the local clone of `agentic-dev` at commit `5102a9a`. The Fleet system, including `plan-workstreams`, is out of scope by the owner's decision. This report only confirms that the PR-cycle path does not depend on it.

> This report describes a private repository. Trim or remove it before this project is made public (as `docs/decisions.md` already notes).

> **Spot-check, 2026-12-02.** 47 claims were re-checked against the code at the same commit (`5102a9a`): 36 confirmed, 8 partly wrong, none wrong, 3 could not be checked. Every cited line number was right. The full table is in `docs/research/verification/dev-workflow-windows.md`. The partly-wrong items are corrected in place below and marked "(corrected 2026-12-02)".
>
> What the check added, which this audit did not state:
>
> - **The edit list was too narrow.** Only `planPath` is path-checked today; `stateDir`, `reportPath` and `additionalReviewerPaths` accept anything, including backslash paths that bash then mangles. E1 and E2 are widened below.
> - **E3 is required, not tidy-up.** This environment declares PowerShell the primary shell, and PowerShell breaks `${sha}^{tree}` (orch :662) and `$(…)` (orch :559). Claude Code's Glob and Grep also return backslash paths, which an agent may paste into a shell command.
> - **Windows file locks (inferred, not tested).** A server `.exe` left running by a validation step cannot be rebuilt or deleted, and blocks removal of its worktree. Validation steps must make sure the process exits.
> - **No required status checks.** With no CI, a required check never reports and blocks every merge.
> - **Promotion without CI depends on a tree comparison** (orch :662): the sub-PR head's tree must equal the merge commit's tree, otherwise nothing is promoted and the run can end DEGRADED. The skip-CI option removes this dependency.
> - **Skip-CI option:** the verification file lists all 37 places the in-scope files wait on, read or describe CI, with the change each needs. One trap: orch :652 treats a non-empty `r.ci` as "merged in this leg", so the CI record must stay non-empty when CI is skipped. `pr-wait.py` needs no change.

## Verdict

**The workflow will run on Windows. It needs a few small edits, and these can be cross-platform. It does not need Windows-specific copies.** Everything runs inside Claude Code: the workflow scripts execute in Claude Code's own JavaScript runtime, and the agents they start run shell commands through the Bash tool (Git Bash). Nothing in the three pieces calls a macOS-only program (`open`, `pbcopy`, `osascript`, `caffeinate`, `launchctl`, `brew`, `sed -i`, or `mktemp`).

Four things will break it or make it fragile as shipped:

1. **The orchestrator rejects a `planPath` that does not start with `/`** (orch :84) (corrected 2026-12-02). A `C:/...` plan path is rejected before any work starts. No other path argument is checked: `stateDir`, `reportPath` and `additionalReviewerPaths` accept anything, including backslash paths, which bash then mangles. Workaround with no edit: write `planPath` in Git Bash form (`/c/Users/...`) and every other path as `C:/...` or `/c/...`, never with backslashes. Claude Code's file tools and Git Bash both accept those forms.
2. **Prompts hard-code `/tmp`.** Git Bash maps `/tmp` to `%TEMP%`, but Claude Code's Read tool does not, so a file one agent writes with a shell command cannot always be read back by another agent with the Read tool.
3. ~~`python3` does not work on this PC.~~ Resolved (2026-12-02): Python 3.14.10 is installed and a shim at `C:\Users\nicho\bin\python3` makes `python3` work in Git Bash. The CI and merge waits call `python3 ~/.agentic-dev/scripts/pr-wait.py`.
4. ~~`gh` is not on the PATH of the running Claude app.~~ Resolved (2026-12-02): the app has been restarted since the audit, and `gh` 2.106.0 now resolves in both the Bash and PowerShell tools. Nothing left to do.

The recommended edits come to roughly 30 changed lines across 3 files for the PR family alone. The repo's own rule is that a shared-behaviour change must also be copied to the dev-cycle and `-fable` siblings; following that rule makes it roughly 100–150 mechanical lines across 8 workflow files.

Labels used below: **VERIFIED** means I read the code or ran a harmless check on this PC. **INFERRED** means reasoned from the code or docs but not tested end to end. No workflow was actually run.

---

## 1. What the pieces do (plain language)

The workflow has three layers. A human writes an ordered set of **plans** (Markdown files). The workflow then implements each plan as one pull request. The workflows only implement plans; they never write them (VERIFIED: repo `CLAUDE.md`, `workflows/README.md`).

### `run-pr-cycles` (skill, typed as `/run-pr-cycles`)

This is a thin launcher. It is manual-only, so Claude must never start it on its own initiative. It:

1. Puts the current session on a feature branch. It runs `git fetch origin && git checkout -b feat/<run-slug> origin/main && git push -u origin feat/<run-slug>`, or checks the branch out and pulls if it already exists.
2. Looks in the target repo's `.claude/agents/` for agent files that are code reviewers and passes their absolute paths as `additionalReviewerPaths`. A new project has none, so this argument is omitted.
3. Writes a fresh `launchMessageNote`. This is one paragraph telling every agent that the user's latest chat message is addressed to the session, not to them.
4. Calls `Workflow({name: "pr-cycle-orchestrator", args: {...}})`.

It also carries the house rules for **writing a plan**:
- State the goal, the files touched, the contracts, what is out of scope, and the acceptance criteria.
- Include a `## Validation` section (exact heading) with numbered steps, each a command plus the outcome to observe. Alternatively, a one-line opt-out with a reason.
- Include a `**Promote:** yes/no — why` line.
- Use `<!-- PROTECTED -->` markers for decisions later plans must not quietly revise.

Its `allowed-tools` are only `Read, Workflow`, so its git commands ask for permission (VERIFIED: `skills/run-pr-cycles/SKILL.md`).

### `pr-cycle-orchestrator` (workflow)

This drives one `pr-cycle` per plan, in order. For each plan it runs these steps (VERIFIED: orchestrator lines 805–986):

1. **Merge-probe.** Asks GitHub whether this plan's PR already merged. If yes, it skips the plan. If an open PR exists, it stops. This is what makes re-running the same command safe.
2. **Trunk-sync.** Before branching, it keeps a separate clone at `<stateDir>/base-<runId>`. In that clone it merges `origin/<default branch>` into the feature branch, resolves conflicts it is confident about, and pushes. Otherwise it stops for a human (`trunk-sync-stop`). A cheap Haiku probe runs first and skips this step when nothing needs merging.
3. **Reconciler** (plan 2 onward). Compares what the next plan assumes against the code already merged, and sorts each difference into one of four outcomes:
   - **reconcile**: the code must conform; an instruction is added for the next implementer.
   - **backport**: the plan file is edited to match what was built.
   - **replan**: abort; a human rewrites the plan.
   - **stop**: an ambiguous case with wide impact; a human decides.
4. **Prep.** Creates a worktree at `<stateDir>/wt/<runId>-<branch>` by running the caller's `worktreeSetup` shell snippet with four environment variables set (`IMPL_WORKTREE`, `IMPL_BRANCH`, `IMPL_BASE`, `IMPL_FETCH`). It then copies the plan into the worktree as `.pr-cycle-orchestrator-plan.md`, which is never committed.
5. **Cycle.** Calls `workflow('pr-cycle', …)` (line 939).
6. **Promote** (after a merge). Checks CI at the merge commit. It then fast-forwards a second branch, `<feature>-main`, to that commit, and opens or updates **one standing PR** from `<feature>-main` to `main`. The human merges that PR with a merge commit. Agents never merge to `main`.

At the end it runs a final trunk-sync and writes an ADR-style "tough calls" report.

**Inputs:**
- `plans`: an ordered list of `{planPath, branch, title, promote?}`.
- `repoSlug`, `baseBranch` (the feature branch), `worktreeSetup`, `testNotes`, `runId`, `stateDir`.
- Optional: `copilot` (to be `false` here), `autoMerge`, `implementerNotes`, `maxReviewRounds`, `maxValidationRounds`, `reconcileDecision` (to resume past a stop).

**Outputs:**
- An outcome: `completed`, `cycle-stopped`, `reconcile-stop`, `trunk-sync-stop`, `replan-needed`, or `failed`, plus the standing PR URL, the promotion records, and a failures list.
- On disk under `stateDir`: worktrees (deliberately never deleted), the base clone, drift and sync dossiers under `reconcile/` and `trunk-sync/`, and `pr-cycle-orchestrator-<runId>-tough-calls.md`.
- On GitHub: sub-PRs merged into the feature branch, the `<feature>-main` branch, and the standing PR.

### `pr-cycle` (workflow)

This implements one plan as one PR. Its phases (VERIFIED: `pr-cycle.workflow.js` throughout):

1. **Decompose.** An Opus agent splits the plan into ordered slices and extracts the `## Validation` steps. If that section is missing, the cycle fails before any code is written.
2. **Implement.** One agent per slice, run in sequence, each committing on the cycle branch.
3. **Validate.** An agent runs the plan's validation steps for real and records one status per step in a results file under `/tmp/pr-cycle-validation/<branch>/`. A failure goes to a fix agent, then validation runs again (3 rounds by default).
4. **Open PR.** Pushes the branch and opens a PR titled `[AUTOMATED] <title>` against the feature branch.
5. **Review loop.** Round 1 runs three parallel reviewers (correctness, design/testing, docs). Later rounds use one merged reviewer. A triage agent drops findings it can disprove, and a fix agent fixes and pushes. Copilot is skipped when `copilot: false`.
6. **Pre-merge re-validation**, if review changed code.
7. **CI gate.** Waits through `pr-wait.py` and allows up to 2 scope-bounded fix rounds.
8. **Report.** Posts one `AUTOMATED: review summary` comment.
9. **Merge.** Squash, or a merge commit, or rebase, whichever the repo allows, and only after a green or no-CI head. It never merges into `main`/`master`.

**Outcomes:** `merged`, `pr-open`, `validation-failed`, `review-unresolved`, `blocked`, `failed`, or `merge-failed`.

### How they fit

```
you write plans (Markdown, each with ## Validation)
        │
/run-pr-cycles ──► pr-cycle-orchestrator ──► pr-cycle (plan 1) ──► sub-PR merged into feat/<slug>
                         │   trunk-sync, reconcile, prep          promote ──► standing PR feat/<slug>-main → main
                         └──────────────► pr-cycle (plan 2) ...
                                                                  you merge the standing PR (merge commit)
```

### Fleet dependency check, and the companion skills

- **No hard dependency on Fleet: not a blocker (VERIFIED).**
  - I searched `pr-cycle.workflow.js`, `pr-cycle-orchestrator.workflow.js`, `run-pr-cycles/SKILL.md` and `pr-wait.py` for `fleet|obsidian|tldr|vault|statusline|jira.md|nice-`. The only hit is the word "fleet" in a code comment (orchestrator line 136: "could silently downgrade the fleet").
  - None of the four calls a Fleet script, hook, skill or doc.
  - None reads `.claude/fleet.json`.
  - None needs `~/.agentic-dev/fleet/` or `docs/fleet*.md`.
  - The only file they need from `~/.agentic-dev/` is `scripts/pr-wait.py`, a standalone wait script, not part of Fleet.
  - The orchestrator's `workflow()` calls name only `pr-cycle`.
- `plan-workstreams`: part of Fleet, out of scope. It is not a prerequisite, and it does not produce the plan files `pr-cycle` consumes.
- `parallel-review`: not used anywhere on the PR-cycle path. Neither workflow nor the skill invokes it; `pr-cycle` has its own built-in reviewer agents (VERIFIED). No action needed.

Plans are written by you and Claude in a normal session, following the "Writing and reviewing a plan" section of `run-pr-cycles`.

---

## 2. Installation and discovery

### Where things must live

| Piece | Location | Why |
|---|---|---|
| `pr-cycle.workflow.js`, `pr-cycle-orchestrator.workflow.js` | `~/.claude/workflows/` (that is, `C:/Users/nicho/.claude/workflows/`) | `Workflow({name})` resolves by name. The orchestrator calls `workflow('pr-cycle')`, so both files must be discoverable. The installed Claude Code (2.1.334) contains a `Workflow` tool and looks for a `workflows` folder in its config dir and in a project's `.claude/workflows` (VERIFIED: strings in `claude.exe`). A project-level `.claude/workflows/` would also work but would put the files in the new repo. |
| `run-pr-cycles/SKILL.md` | `~/.claude/skills/run-pr-cycles/SKILL.md` | Standard skill location. |
| `pr-wait.py` | **`~/.agentic-dev/scripts/pr-wait.py`, exactly** | The path is hard-coded in 4 prompts (pr-cycle lines 974, 1215, 1740; orchestrator lines 660 and 662) (VERIFIED). |

Node.js is **not** needed to run workflows. Claude Code compiles them in an embedded `vm.Script` (VERIFIED: string `new Jo.Script(n,{filename:"workflow.js"…` in `claude.exe`). Node is only needed for `workflows/check-syntax.mjs` when editing the workflows.

### What `install.sh` does, and what it does on Windows (VERIFIED: read `install.sh`; tested `ln -s` in a scratch folder)

- It has no `chmod`, Homebrew or launchd steps of its own. It only runs `mkdir -p`, `rm -rf`, `ln -s` (or `cp -R` with `--copy`), and `compgen` for hooks.
- **`ln -s` under Git Bash makes a plain copy on this PC.** `MSYS` is unset and Developer Mode appears off. The script still prints `linked …`, so the "edits in the repo are live" model does not hold. You must re-copy after every pull or edit. Real symlinks would need Developer Mode plus `MSYS=winsymlinks:nativestrict`.
- It always copies all of `docs/` and `scripts/` into `~/.agentic-dev/` (lines 141–142). That is harmless, and it is how `pr-wait.py` gets to its hard-coded path.
- **Do not run it with no arguments.** That installs every skill, every hook and `bin/cl`. It also runs each skill's `build.sh`, including `tldr-apple/build.sh` (offers `xcode-select --install`, then runs `swiftc`) and `mac-memory-forensics/build.sh` (`launchctl`).
- Named mode is safe on Windows: `./install.sh run-pr-cycles pr-cycle-orchestrator pr-cycle` from Git Bash. None of those three has a `build.sh`.

### Minimal install for just these pieces

Run from Git Bash, from the agentic-dev checkout. These are copies, so repeat after updating the repo:

```sh
mkdir -p ~/.claude/workflows ~/.claude/skills/run-pr-cycles ~/.agentic-dev/scripts
cp workflows/pr-cycle.workflow.js workflows/pr-cycle-orchestrator.workflow.js ~/.claude/workflows/
cp skills/run-pr-cycles/SKILL.md ~/.claude/skills/run-pr-cycles/
cp scripts/pr-wait.py ~/.agentic-dev/scripts/
```

### What can be skipped

Hooks, the statusline, the Fleet system (all fleet skills, hooks, scripts and docs), Obsidian, the tldr skills, `bin/cl`, `docs/`, and every other skill.

None of these is referenced by the three pieces or by `pr-wait.py` (VERIFIED: grep; see §1, "Fleet dependency check"). Global `settings.json` on this PC holds only `modelSettings`, with no hooks (VERIFIED: listed keys only).

---

## 3. OS and tool dependency table

"Bash OK?" means: does it work as written when the agent runs it through Claude Code's Bash tool (Git Bash)?

| # | File : ~line | What | Bash OK? | Fix if not |
|---|---|---|---|---|
| 1 | orch :63–68, :84 | `pathUnderDir` and `plans[i].planPath must be an absolute path` both test `startsWith('/')` | **No** for `C:/…` or `C:\…` paths (rejected before any work). **Yes** for `/c/Users/…`. The Read and Write tools accept `/c/…` (VERIFIED: probe file), and so does Git Bash. | **E1**: also accept `^[A-Za-z]:/`. Or, with no edit, pass every path as `/c/...`. |
| 2 | pr-cycle :191 (CWD_RULES) and every prompt | Paths are spliced **unquoted** into `env -C <wt> …` and `git -C <wt> …` | Yes, with forward-slash paths that contain no spaces. `env` is GNU coreutils 8.32 and `-C` works with `/c/…` and `C:/…` (VERIFIED). Backslash paths would be mangled by bash (INFERRED). | Never pass `C:\…`. Keep `stateDir` and all paths free of spaces. |
| 3 | pr-cycle :188, :191, :727 | `direnv exec` mentioned | Not installed. It is only used if a project's `CLAUDE.md` asks for it. | None for a Go project. |
| 4 | pr-cycle :658 | `VAL_DIR = /tmp/pr-cycle-validation/<branch>`: validation results files are written by the validator and read by the fix, triage, PR and report agents | **Partly.** Git Bash `/tmp` = `C:\Users\nicho\AppData\Local\Temp` (VERIFIED with `cygpath -w /tmp`). The Read tool does **not** resolve `/tmp/...` there (VERIFIED: "File does not exist" for a file that exists in `%TEMP%`). A file written with Bash and then read with the Read tool, or the reverse, goes missing. | **E2** (scratch dir under `stateDir`). Quick workaround (INFERRED, test first): a junction `C:\tmp` → `%TEMP%`. |
| 5 | pr-cycle :842, :847 | PR body file "under /tmp", then `gh pr create/edit --body-file` | Partly, same split. Git Bash rewrites `/tmp/x` to `C:/Users/nicho/AppData/Local/Temp/x` for `gh.exe` (VERIFIED). If the body was written with the Write tool it is somewhere else (INFERRED). | E2 |
| 6 | pr-cycle :970, :982, :1553 | CI failure logs redirected `>> /tmp/ci-<job>-<sha>.log`; the fix agent is told to read that path | Partly, same split. A check name containing `:` would also be an invalid Windows file name (INFERRED, low). | E2 |
| 7 | pr-cycle :1677 | Summary comment body under `/tmp`, then `gh pr comment --body-file` | Partly | E2 |
| 8 | orch :657, :664 | Promoter writes `/tmp/<tag>-body.md` for the standing PR | Partly | E2 |
| 9 | pr-cycle :974, :1215, :1740; orch :660, :662 | `python3 ~/.agentic-dev/scripts/pr-wait.py …` | **No today.** `python3` resolves to the WindowsApps Store stub, which prints "Python was not found" (VERIFIED). `~` expands only in Bash; PowerShell 5.1 does not expand it for native programs (INFERRED). | Install Python and make `python3` resolve in Git Bash (§5). Copy `pr-wait.py` to the exact path. |
| 10 | pr-cycle :1096, :1099, :1250–1251, :1744, :1756 | `gh … --jq '… test("copilot"; "i") …'` | Yes. This is gh's built-in jq, so no `jq` binary is needed (VERIFIED: jq is not installed and not required). If an agent ran these in PowerShell 5.1, embedded double quotes passed to native programs get mangled (INFERRED). | **E3**: tell agents to use Bash only. |
| 11 | pr-cycle :949–954, :1661–1669 | `gh api graphql -f query='query($o:String!…)'` to resolve review threads | Yes, in Bash | E3 |
| 12 | orch :466–468 | Caller's `worktreeSetup` run "verbatim" with exported `IMPL_*` variables; the template is POSIX `if [ -n "$IMPL_FETCH" ] …` | Yes in Bash. It would fail in PowerShell. | E3 |
| 13 | orch :507, :528, :583, :658 | `gh repo clone <slug> <stateDir>/base-<run>` | Yes. Git's github.com credential helper is `gh.exe auth git-credential` by full path. Token scopes include `repo` and `workflow` (VERIFIED). | None |
| 14 | orch :529, :584, :658 | `gh repo view … --json defaultBranchRef` (trunk is resolved, not hard-coded) | Yes | None |
| 15 | orch :559, :662 | `PRE=$(git rev-parse HEAD)`, `S=$(gh pr view …)`, `<sha>^{tree}` | Yes (bash syntax). Shell variables do not persist between tool calls, but that is the same on macOS. | None |
| 16 | orch :663 | `git push origin <sha>:refs/heads/<feature>-main` | Yes. Git Bash leaves `sha:refs/heads/x` untouched (VERIFIED). | None |
| 17 | orch :939 | `workflow('pr-cycle', cycleArgs)`, nested one level | Yes. Requires `pr-cycle.workflow.js` to be installed too. | None |
| 18 | pr-cycle :564–565, :660, :875, :1034 | Uses `origin/<baseBranch>`, so it needs an `origin` remote and the feature branch pushed | Platform-neutral | Project setup (§7) |
| 19 | pr-cycle :150; orch :161 | Refuses auto-merge when `baseBranch` is literally `main` or `master` | Platform-neutral | None |
| 20 | pr-cycle :1756–1757 | `gh pr merge <n> --squash` / `--merge` / `--rebase --match-head-commit` | Platform-neutral. The repo must allow at least one of these methods. | Repo settings (§7) |
| 21 | pr-cycle :90–94, :107; orch :149–151 | Models named by alias (`opus`, `sonnet`, `haiku`); efforts up to `xhigh`. No named subagent types. | Platform-neutral. The account needs those models. | None |
| 22 | pr-cycle :193 | Every writing agent reads `<worktree>/CLAUDE.md` first | Platform-neutral | The project needs a `CLAUDE.md` (§7) |
| 23 | pr-cycle :178–182 | `COMMIT_RULES`: never commit `.planning/` or a top-level `plans/` folder | Platform-neutral. It affects where plans live. | §7 |
| 24 | orch :441, :690 | Report and backport commits go to "whatever git repo contains" the file. This is optional: if the folder is not a git repo, the commit is skipped. | Platform-neutral. If plans sit inside the project checkout, backports commit onto the session's local branch (INFERRED). | Keep plans outside the repo or git-ignored (§7) |
| 25 | orch :474–481 | Worktrees are never deleted; it prints a manual `git worktree remove --force` line | Platform-neutral. On Windows, open editors or antivirus can lock files and make removal fail (INFERRED, low). | Clean up by hand after a run |
| 26 | pr-wait.py :1 | `#!/usr/bin/env python3` shebang | Unused: always invoked as `python3 <path>` (VERIFIED) | None |
| 27 | pr-wait.py :29–37, whole file | Standard library only. `from __future__ import annotations` with `list[str]` and `str \| None` annotations means **Python ≥ 3.7** (VERIFIED). | Yes, once Python exists | None |
| 28 | pr-wait.py :54 | `subprocess.run(["gh", …], text=True)` | Needs `gh.exe` on the process PATH. It is on the machine PATH but not in the running app's PATH (VERIFIED), so restart the app. `text=True` decodes with the Windows ANSI code page, so non-ASCII gh output could raise an uncaught `UnicodeDecodeError` (INFERRED, low). | Restart the app. **E4** (`encoding="utf-8"`), or set `PYTHONUTF8=1`. |
| 29 | pr-wait.py :60–62 | State file in `tempfile.gettempdir()`; `/` and `:` in the name are replaced | Yes. That folder is `%TEMP%`, the same folder Git Bash calls `/tmp` (VERIFIED). | None |
| 30 | pr-wait.py :178–206 | Blocks at most 100 s per call (30 s sleeps), below the Bash tool's 2-minute default | Yes | None |
| 31 | run-pr-cycles :30 | `git fetch origin && git checkout -b … origin/main && git push …` | Yes in Bash. `&&` is a parse error in PowerShell 5.1. Hard-codes `main`. | Use the Bash tool; optional E7 |
| 32 | install.sh :56 | `ln -s` | Silently copies under Git Bash (VERIFIED) | Use the copy commands in §2; optional E5 |
| 33 | install.sh :69–71 | Runs `build.sh` for each installed skill (full install only) | macOS-only builds | Never run a full install on Windows |
| 34 | (environment) | Which shell an agent picks. The PC offers both a Bash tool and a PowerShell tool, and every prompt is written in bash syntax. | INFERRED risk: an agent that picks PowerShell breaks rows 2, 9, 10, 12 and 31. | E3 |
| 35 | README :56–59 | "A `claude -w` session is worktree-isolated and refuses edits and `git -C` outside its own worktree, which breaks pr-cycle runs" | INFERRED risk if a desktop session is started in a worktree | Launch from a session opened directly on the project folder |

---

## 4. Line endings and execution

- **No `.gitattributes`** in the repo (VERIFIED).
- The effective `core.autocrlf` is **`input`**, set system-wide in `C:/Program Files/Git/etc/gitconfig` (VERIFIED). So `git ls-files --eol` shows all 106 tracked files as `i/lf w/lf`: LF in the index and LF in the working tree (VERIFIED). The current clone has no CRLF problem.
- **Future risk.** A clone made with `core.autocrlf=true` (a common Git for Windows installer choice) would give `install.sh` and the hook scripts CRLF endings, and bash then fails with `$'\r': command not found`.
  - Python tolerates CRLF.
  - The workflow JavaScript would still compile, though prompt strings would carry stray `\r`.
  - Fix: **E6**, add `.gitattributes` with `* text=auto eol=lf`.
- **Shebangs and executable bits.** `core.filemode=false` (VERIFIED). `pr-wait.py` is always run as `python3 <path>`, so neither its shebang nor its executable bit matters. Git Bash treats any file starting with `#!` as executable, so `./install.sh` runs. `check-syntax.mjs` is run as `node <file>`.
- **Files agents write.** Claude Code's Write tool wrote LF on this PC (VERIFIED: byte dump of a probe file). This is good for Go, because `gofmt -l` flags CRLF files.

---

## 5. Prerequisites to install on Windows

| Item | Required? | Why | How |
|---|---|---|---|
| **Python 3.12+**, runnable as `python3` from Git Bash | **Yes** | `pr-wait.py` runs every CI wait (CI gate, merge, promoter) | `winget install Python.Python.3.13`. Then check `python3 --version` in a **new** Git Bash. If the Store stub still answers: in Settings → Apps → Advanced app settings → App execution aliases, turn off `python.exe` and `python3.exe`, and add a shim `~/bin/python3` containing `#!/bin/sh` and `exec py -3 "$@"`. `~/bin` is first on the Bash tool's PATH (VERIFIED). INFERRED: whether winget's python.org installer adds itself to PATH, and whether the Store build provides a real `python3`. Verify after installing. |
| **Go** | **Yes** (for the project) | Implementers, validators and fix agents build and test the code | `winget install GoLang.Go`. Note: `go test -race` needs cgo and a C compiler, which Windows lacks by default, so keep `-race` in Linux CI. |
| **`gh` on the app's PATH** | **Yes** | Every PR, CI, comment and merge step, plus `pr-wait.py` | Already installed and, since the app restart on 2026-12-02, on the running app's PATH (VERIFIED in the spot-check). Nothing left to do. |
| Node.js LTS | Optional | Only for `node workflows/check-syntax.mjs` after editing the workflows; not for running them | `winget install OpenJS.NodeJS.LTS`, or make the edits on the Mac |
| golangci-lint | Optional | Only if `testNotes` or CI use it | `winget` or `go install` |
| jq, direnv, Homebrew, Obsidian | **No** | Not used by these pieces | — |

**Configuration:**
- **Permissions for unattended runs.** A run issues hundreds of `git`, `gh`, `go`, `env -C` and `python3` commands. This PC's `settings.json` has no permission rules (VERIFIED). Unless allow rules or a suitable permission mode are set, the run will stop at prompts (INFERRED: how workflow agents surface prompts). This choice is the owner's.
- `git config --global core.longpaths true`. A precaution for deep worktree paths; currently unset (VERIFIED).
- `PYTHONUTF8=1` as a user environment variable, if E4 is not applied.
- Git identity and the default branch `main` are already configured (VERIFIED).

---

## 6. Recommendation: edit in place, cross-platform

**Why not run unchanged?** It can be tried with workarounds:
- `/c/...` paths everywhere;
- the `python3` shim;
- an app restart;
- a `C:\tmp` junction;
- a project `CLAUDE.md` telling agents to use Bash.

But several agents never read the project `CLAUDE.md`: prep, the probes, open-pr, ci-poll, merge and the promoter. So the shell-choice and `/tmp` problems remain unpredictable.

**Why not Windows copies?** The repo already maintains, by hand, four sibling variants per layer that must be kept in step (repo `CLAUDE.md` lines 21–23). A Windows fork would double that work. Every edit below behaves the same on macOS.

### Edits

| ID | File(s) | Change | Size |
|---|---|---|---|
| **E1** (widened 2026-12-02) | `pr-cycle-orchestrator.workflow.js` :38–44, :63–68, :84, :96–100, :108–111 | Validate **every** path argument (`planPath`, `stateDir`, `reportPath`, `additionalReviewerPaths`), not only `planPath`: treat `^[A-Za-z]:/` as absolute alongside `/`, and reject paths containing `\` with a clear "use forward slashes" message. Normalise before comparing in `pathUnderDir` (upper-case the drive letter, map `/x/` to `X:/`), because `/c/…` and `C:/…` otherwise compare as different. Then `C:/Users/...` works everywhere: Git Bash, `git.exe`, `gh.exe`, Python, Go, and the Read and Write tools (VERIFIED for Git Bash and Read). | ~10 lines |
| **E2** | `pr-cycle.workflow.js` :658, :842, :847, :970, :982, :1677; orchestrator :657, :664, :937 | Add an optional `scratchDir` argument to pr-cycle, defaulting to `/tmp` so macOS behaviour is unchanged for direct calls. Use it for every scratch file. The orchestrator passes `${STATE_DIR}/tmp` and uses the same directory for the promoter body. Add the argument to `meta.whenToUse` and to `workflows/README.md`. Sites the original list missed (added 2026-12-02): pr-cycle :727, where the validator chooses a place for its throwaway base worktree, so name `scratchDir` there; the wording at orch :657, which says `pr-wait.py` keeps its state under `/tmp` and must still read correctly after the change; the comment at pr-cycle :290–292; and `workflows/README.md` :76. | ~20 lines + docs |
| **E3** | Both workflows, `TASK_SCOPE` (pr-cycle :138, orch :202) | Append one sentence: run every shell command through the Bash tool (POSIX shell), never PowerShell or cmd, and write paths exactly as given, with forward slashes. `TASK_SCOPE` opens every agent prompt, so this covers the agents that never read `CLAUDE.md`. It changes nothing on macOS. Required, not optional (2026-12-02): PowerShell is the declared primary shell here and breaks the prompts' `^{tree}` and `$(…)` syntax. Also say that paths returned by the Glob and Grep tools come back with backslashes and must be rewritten with forward slashes before use in a shell command. | 1–2 lines each |
| **E4** | `scripts/pr-wait.py` :54, `main()` | `subprocess.run(..., text=True, encoding="utf-8", errors="replace")` and `sys.stdout.reconfigure(encoding="utf-8", errors="replace")` | ~3 lines |
| E5 (optional) | `install.sh` | After `ln -s`, test `[ -L "$dest" ]`; if the result is not a link, say "copied (symlinks unavailable)" instead of "linked". (Corrected 2026-12-02: the original proposal, detecting Git Bash with `uname -s`, would force copies even where real symlinks work, which is the option in question 8.) | ~8 lines |
| E6 (optional) | new `.gitattributes` | `* text=auto eol=lf` | 1 line |
| E7 (optional) | `skills/run-pr-cycles/SKILL.md` :30 | Say "run with the Bash tool", and resolve the default branch instead of hard-coding `origin/main` | ~2 lines |

**Size estimate.**
- PR family only: about 30 changed lines in 3 files, plus `.gitattributes` and README argument docs. With E1 and E2 widened as above (2026-12-02), expect about 40. The skip-CI option is separate work on top of this; see the verification file.
- Following the repo's sync rule (E1–E3 are shared behaviour): the same edits go into `pr-cycle-fable`, `dev-cycle`, `dev-cycle-fable` and the three sibling orchestrators. The same patterns appear 40 times across the 8 workflow files (the audit's grep count; the spot-check counted 48 lines matching `/tmp`, `python3 `, `startsWith('/')` or `const TASK_SCOPE`), so expect about 100–150 mechanical lines.
- Time: roughly 1–2 hours including `check-syntax.mjs` (needs Node) and one smoke run on a throwaway plan.

**Until the edits land:** pass `planPath` as `/c/Users/...` and every other path with forward slashes, and expect the occasional agent to need to re-find a `/tmp` file.

---

## 7. What the new project must have before the first cycle

1. **Rename the folder first** (`inara-mcp` → `elite-mcp`). Worktrees record absolute paths, so renaming after a run has created them breaks them (INFERRED from how git worktrees work).
2. **A GitHub repo with history.** Run `git init -b main` and make an initial commit containing `.gitignore`, `.gitattributes` (`* text=auto eol=lf`), `go.mod`, `README`, and `CLAUDE.md`. Create the private repo and push `main`. The workflow needs `origin`, a default branch that has commits, and the feature branch pushed before launch (the skill's step 1 does that).
3. **Repo settings.**
   - Allow squash merges, used for the sub-PRs.
   - **Allow merge commits**, because the standing PR must be merged with a merge commit.
   - Do **not** require approving reviews on `feat/*` branches. `gh` acts as the owner's account, and GitHub does not let you approve your own PR, so an approval rule would make every automatic merge fail (INFERRED from GitHub rules).
   - Do **not** configure required status checks (corrected 2026-12-02). This project has no CI, and a required check that never reports blocks every sub-PR merge and the standing PR merge.
4. **A `CLAUDE.md` at the repo root.** Writing agents read it before coding (pr-cycle :193). Include:
   - the exact build, vet, test and format commands;
   - the project conventions and the owner's engineering standards;
   - "use the Bash tool; write paths as `C:/...`" (helpful even after E3).
5. **CI, strongly recommended but not strictly required.** The code accepts a repo with no CI: `RESULT none` leads to merging, and promotion falls back to `ci_basis 'no-ci'` (orch :662, VERIFIED). That corrects the note in `docs/decisions.md` that a stable point *requires* green CI. Without CI, each cycle idles about 11 minutes waiting for checks that never appear: 5 min at the CI gate, about 2 at merge, and about 4 at promotion.
   - Recommended: a GitHub Actions workflow on `pull_request` **and** `push` to `feat/**` running `gofmt -l`, `go vet` and `go test`. The push trigger lets promotion verify the merge commit itself.
   - The token already has the `workflow` scope needed to push `.github/workflows/*` (VERIFIED).
6. **Plans.**
   - One Markdown file per cycle, ordered by dependency, each with `## Validation` (numbered command plus expected-outcome steps, including the CI-only checks) and a `**Promote:**` line.
   - `planPath` must be **absolute and outside every worktree**.
   - Do not put them in a committed top-level `plans/` folder (commit rules forbid committing it). Use a folder under `stateDir` or a git-ignored folder; backports then skip the commit, by design.
   - Validation steps must run on Windows under Git Bash (for example: build the server `.exe`, then drive it over stdio). Each step must make sure the server process has exited: on Windows a running `.exe` cannot be rebuilt or deleted, and it blocks removal of its worktree (INFERRED, added 2026-12-02).
7. **Launch arguments.**
   - `stateDir`: absolute, forward slashes, no spaces, outside the repo. Example: `C:/Users/nicho/.pr-runs/elite-mcp`, which works today because `stateDir` is not path-checked. Until E1 is applied, only `planPath` must be written as `/c/Users/...` (corrected 2026-12-02).
   - `runId` and the `feat/<run-slug>` name.
   - `repoSlug`.
   - `worktreeSetup`: the skill's template, optionally followed by `env -C "$IMPL_WORKTREE" go mod download`. A bare `go mod download` would run in the launching checkout, not the new worktree, because the orchestrator's prep prompt (orch :461–470) has no working-directory rule (corrected 2026-12-02).
   - `testNotes`: for example "`env -C <worktree> go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .` must print nothing".
   - `copilot: false`.
8. **Launch session.** Open the session directly on the project folder, not a worktree-isolated session, and run the skill's git commands through Bash.
9. Optional: `.claude/agents/*-reviewer*.md` for project-specific reviewers.

---

## 8. Open questions only the owner can answer

1. Apply the edits to the PR family only, or propagate them to the dev and `-fable` siblings as the repo's rule requires? And make them on the Mac or on this PC (this PC needs Node to syntax-check)?
2. Path convention: apply E1 and use `C:/...`, or keep the code and use `/c/...` paths?
3. Python: the Store build, or python.org plus disabling the `python*.exe` app aliases and adding a `python3` shim?
4. Which permission mode or allowlist are you comfortable with for long unattended runs on this PC?
5. Branch protection on `main`: will it require approvals? You cannot approve your own standing PR, so that would need an admin bypass.
6. CI contents: gofmt, vet and test only, or also golangci-lint and a Linux `-race` job? Trigger on `push` to `feat/**` too?
7. Where should plan files live, and should backported plan edits be committed anywhere?
8. Install as copies (re-copy after each pull) or set up real symlinks (Developer Mode plus `MSYS=winsymlinks:nativestrict`)?

---

## Appendix: checks run (all read-only, or writes confined to the session scratch folder)

- `git ls-files --eol` (106 files, all `i/lf w/lf`); `git config --show-origin` for `core.autocrlf`, `core.filemode`, `core.longpaths`, `init.defaultBranch` and the credential helpers; `git ls-files -s` for executable bits; no symlinks are tracked.
- Git Bash: `env --version` (coreutils 8.32), `env -C` with `/c/` and `C:/` paths, `cygpath -w /tmp`, `which` for jq, python3, node, go, gh and direnv, and `python3 --version` (Store stub message).
- How Git Bash rewrites arguments for native programs (`cmd //c echo …`): `/tmp/x` becomes the `%TEMP%` path, `owner/repo` and `sha:refs/heads/x` are unchanged, and `/c/Users` becomes `C:/Users`.
- `ln -s` in a scratch folder produced regular files, not symlinks.
- The Read tool: `/tmp/...` fails; `/c/...` and `C:/...` work. The Write tool: `/c/...` works and writes LF.
- PATH: the machine PATH includes GitHub CLI; the running app's PATH does not. No `py` launcher. `gh auth status`: logged in, HTTPS, scopes `repo` and `workflow`.
- Strings in the installed `claude.exe` (2.1.334): `Workflow` tool, `workflows` folder discovery, `resumeFromRunId`, workflow compiled with `vm.Script`.
- Read in full: `install.sh`, `README.md`, `CLAUDE.md`, the relevant parts of `SETUP.md` (Obsidian only, not relevant), `workflows/README.md`, both workflow files, `pr-wait.py`, `check-syntax.mjs`, `run-pr-cycles/SKILL.md`, and `parallel-review/SKILL.md`.
