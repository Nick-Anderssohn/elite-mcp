# Status and resume notes

Read this first when picking the project back up. Decisions are in `docs/decisions.md`; research is in `docs/research/`; the spot-check of that research is in `docs/research/verification/`.

**Last updated:** 2026-12-02, second session. The research has been spot-checked and corrected. The owner has decided on a fresh Go build and to keep the local folder name `inara-mcp`. The follow-up interview is done, the prerequisites are installed, and the repo is set up and pushed. Waiting on the owner: approve or change the draft permission allowlist in `docs/decisions.md`. After that, the next step is editing and installing the workflow pieces.

## Where things stand

| Item | State |
|---|---|
| Interview (scope, priorities, process) | Done — `docs/decisions.md` |
| Follow-up interview (workflow setup, MCP SDK) | Done — `docs/decisions.md`, "Interview, round 3" |
| Build versus adopt | Decided: fresh Go build. `pilotso11/ed-mcp` is a reference only. |
| Research: data APIs | Done and spot-checked — `docs/research/data-apis.md` |
| Research: journal files | Done and spot-checked — `docs/research/journal-files.md`. Live-write behaviour still untested (game was closed both times). |
| Research: stack and prior art | Done and spot-checked — `docs/research/stack-and-prior-art.md`. Go with the official `modelcontextprotocol/go-sdk` v1.9.0 holds. |
| Audit: `agentic-dev` workflows on Windows | Done and spot-checked — `docs/research/dev-workflow-windows.md`. Its 8 questions for the owner are answered in `docs/decisions.md`. |
| GitHub access from this PC | Done — `gh` installed, signed in, and on the app's PATH; `agentic-dev` cloned at `C:\Users\nicho\Projects\agentic-dev` (commit `5102a9a`) |
| Global subagent rules | Done — `C:\Users\nicho\.claude\CLAUDE.md` |
| Prerequisites | Done — Go 1.27.4, Node.js LTS 26.14.0, Python 3.14.10; `python3` works in Git Bash through a shim at `C:\Users\nicho\bin\python3`. All resolve by name in the Bash tool since the app restart. Details in `docs/decisions.md`, "Environment state". |
| Repo | Done — local repo on `main`, pushed to the private `Nick-Anderssohn/elite-mcp`. No branch protection, no required checks, no CI. Details in `docs/decisions.md`, "Repo set up". |
| Permission allowlist | Drafted, **not saved**. Awaiting the owner's approval — `docs/decisions.md`, "Permission allowlist". |

## Spot-check result (2026-12-02)

Four independent checks, one per report, against primary sources, live calls, the real journals and the workflow code. A sample of each check's findings was then re-run by hand and held. Each report now opens with a "Spot-check" box and has its non-confirmed claims corrected in place, marked "(corrected 2026-12-02)".

| Report | Claims | Confirmed | Wrong | Partly wrong | Could not check |
|---|---|---|---|---|---|
| data-apis | 51 | 39 | 3 | 7 | 2 |
| journal-files | 54 | 39 | 0 | 10 | 5 |
| stack-and-prior-art | 59 | 53 | 1 | 4 | 1 |
| dev-workflow-windows | 47 | 36 | 0 | 8 | 3 |

No finding overturns a decision. The findings do change design details; the ones a plan must carry are listed next.

## Findings to carry into the plan

**Searches (Spansh)**

- Spansh can back every search the owner wants. All three search endpoints work, and every needed filter family really narrows results. `docs/research/verification/data-apis.md` has 14 request bodies that ran successfully and 6 negative cases; these are the seed for test fixtures.
- Spansh validates almost nothing. A wrong-shape or unknown filter is ignored; an unknown value returns zero results; a numeric range without `"comparison":"<=>"` silently becomes an exact match; a bad sort field returns unordered results. Only an unknown reference system is rejected (HTTP 400). The echo of the request in the response cannot detect any of this. The client must build filters from typed definitions and test each failure mode.
- Ids exceed 2^53: decode as `uint64`, and return them to the model as strings.
- Resolve system names before searching (`GET /api/search/systems?q=`). `count` is capped at 10,000. Station records are 50–190 KB each, so keep pages small and trim.
- Stale data is the norm: always apply an "updated since" filter to market, shipyard and outfitting searches.
- Powerplay 2.0 progress and multiple active faction states are available from Spansh (the report had said not).
- Do not infer tech-broker type from station economy (about half of Guardian brokers break the rule). The material-trader rule held for Raw.
- No written usage policy was found. Ask on the EDCD Discord before open-sourcing.

**Journal state**

- The login block does not always carry the ship's `Loadout` and `Cargo` (on-foot and SRV loads do not). Carry the last `Loadout` forward, possibly from an older journal; do not reset it at login.
- The login block takes up to about a minute to arrive; do not blank state while it is arriving. `Resurrect` writes a partial block.
- Clamp material counts to the cap after every event. The delta list in the report is complete (replay matched the real snapshots).
- An on-foot load inside a station has `Docked:false` and no station fields.
- Still no background watcher needed: read new bytes on demand.

**Server and clients**

- Use absolute paths only: Claude Desktop now starts local servers in `C:\Windows\System32` on this PC.
- Add a recover layer: go-sdk does not recover handler panics, and Claude Desktop may not restart a dead server.
- Start in well under 3 seconds and never exit on an unknown method, or Claude Code falls back to the old protocol for 7 days.
- Keep upstream timeouts well inside Claude Desktop's 3-minute tool-call limit.
- go-sdk v1.9.0 needs Go 1.25; its `main` already needs 1.26. Install the current Go (1.27.x).
- Expect several server processes at once (inferred), so any on-disk cache must tolerate that.
- Do not assume a long-lived process. Start fast, read lazily, exit when stdin closes.

**Workflow on Windows**

- The audit's edit list was too narrow: validate every path argument, not only `planPath`, and cover three more `/tmp` sites. About 40 changed lines for the PR family.
- The "run shell commands with Bash, not PowerShell" instruction is required, not optional.
- Do not configure required status checks on the repo: with no CI they block every merge.
- Skip-CI option: `docs/research/verification/dev-workflow-windows.md` lists all 37 places the workflows wait on, read or describe CI, with the change each needs. `pr-wait.py` needs no change. One trap: the orchestrator treats a non-empty CI record as "merged in this leg", so the record must stay non-empty when CI is skipped.
- Validation steps must make sure the server process exits, or Windows file locks block the next build (inferred).

## Next steps, in order

1. ~~Spot-check the research.~~ **Done 2026-12-02.**
2. **Read `pilotso11/ed-mcp` as a reference** (owner decision: reference only). Its Spansh client and Spansh research notes have been read and summarised in `docs/research/verification/data-apis.md` ("What ed-mcp does differently or additionally"). Not yet read: how it handles the journal. Do that when the journal milestone is planned.
3. ~~Rename the project folder.~~ **Dropped (owner decision, 2026-12-02):** the local folder stays `inara-mcp`. Only the GitHub repo needs the name `elite-mcp`.
4. ~~Follow-up interview.~~ **Done 2026-12-02.** Answers are in `docs/decisions.md`, "Interview, round 3", and are folded into the steps below.
5. ~~Install prerequisites.~~ **Done 2026-12-02:** Go 1.27.4, Node.js LTS 26.14.0, Python 3.14.10, and a `python3` shim for Git Bash. The app has been restarted and all of them resolve by name in the Bash tool.
6. ~~Set up the repo.~~ **Done 2026-12-02**, except for one thing: the permission allowlist is drafted in `docs/decisions.md` and **waits for the owner's approval**. Once approved, save it to `.claude/settings.json`, commit it, and start a new session to confirm no rule is reported as invalid. The owner sets auto mode; a project settings file cannot.
7. **Edit and install the workflow pieces**, in this order:
   1. On a branch of `agentic-dev`, on this PC, edit `pr-cycle`, `pr-cycle-orchestrator`, `run-pr-cycles` and `pr-wait.py` per the corrected audit (E1 with `C:/...` paths, E2, E3, E4). Add the skip-CI option: default unchanged (poll CI); when set, the cycle neither waits for nor requires CI. Work from the 37-touchpoint list.
   2. Install as copies into `~/.claude` and `~/.agentic-dev`; re-copy after every edit or pull.
   3. Prove the edits with one real cycle on Windows, launching with `copilot: false`. No fleet.
   4. Copy the proven shared edits into the six sibling workflow files, as the repo's sync rule requires.
8. **Write the high-level plan** to `docs/`, shaped so it can be cut into ordered plan files in the format `run-pr-cycles` expects (see `docs/decisions.md`). First milestone: searches; journal state second. Per-cycle plan files live in a git-ignored `plans/` folder in the project; after each run the as-built plans are copied into `docs/plans/` on the feature branch. The server is built on the official `modelcontextprotocol/go-sdk` v1.9.0. The first cycle must add a Go package: until one exists, `go vet ./...` and `go test ./...` exit 1. It should also add the package layout to `CLAUDE.md`.
9. Owner reviews the plan before any code is written.

## Still unverified

- **Live journal writes** (partial lines, flush timing, the game's file-share mode). Needs a test with the game running.
- **Material caps for grades 1–4.** Only the grade-5 cap (100) was confirmed from real data.
- **Which protocol revision Claude Desktop negotiates**, and whether it restarts a crashed server (one GitHub issue says it does not).
- **Spansh usage policy and rate limits.** None published.
- **Fleet carrier and Powerplay journal events.** This account has no carrier and is not pledged, so there is no local data.
- **Returning id64 as strings, and several server processes at once:** both are inferences, not tested.

## Before the repo goes public

- No commander name, account id, ship name or visited system appears anywhere in `docs/` (checked by searching for the values from the real journals).
- `journal-files.md` does reveal play activity: session dates and start times (journal file names), the PC's time zone, event counts, and the account's creation date. Trim section 10 and the file-name examples.
- The Windows user name appears in file paths in several docs.
- `dev-workflow-windows.md` and its verification file describe the private `agentic-dev` repo. Remove or trim both.
- **All of the above is in the git history** from the first commit on. Trimming the files does not remove it. Before going public, either rewrite the history or publish from a fresh repo with a single squashed commit.
- Every commit carries the owner's git email address. Decide whether that should be public, or switch to GitHub's no-reply address first.
- Choose a licence and add the file.

## Things not done yet (deliberately)

- The permission allowlist is not saved; `.claude/settings.json` does not exist yet.
- Nothing from `agentic-dev` edited or installed into `~/.claude`.
- No project code written.
