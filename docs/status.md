# Status and resume notes

Read this first when picking the project back up. The owner's decisions are in `docs/decisions.md`; research is in `docs/research/`, its spot-checks in `docs/research/verification/`. What is true of the code now is in the package doc comments, `docs/features.md` and the code. The plans of the finished cycles are in `docs/plans/`, whose `README.md` lists each cycle's run, pull request and merge commit.

Slimmed on 2026-12-13: the history of runs, rebuilds and reviews was dropped. Git keeps it: `git show 2ee39ee:docs/status.md`.

**Last updated:** 2026-12-13.

## Current state

**The server** offers 29 tools, listed with what each does in `README.md`:

- Searches, from Spansh (9): `find_stations`, `find_commodity_markets`, `station_market`, `find_ships_and_modules`, `find_bodies`, `find_systems`, `system_factions`, `find_stars`, `system_distance`.
- Player state, from the journal files on this PC (20): `commander_status`, `ship_loadout`, `plotted_route`, `materials`, `ship_cargo`, `current_market`, `engineers`, `engineering_plan`, `material_trade`, `synthesis`, `missions`, `commander_ranks`, `unclaimed_vouchers`, `fines_and_bounties`, `trade_log`, `stored_ships`, `stored_modules`, `powerplay_status`, `current_system_politics`, `current_system_signals`.

Its tables and rule texts were last checked against the game's version 4.5.0.0 (`gamedata.CheckedGameVersion`). Its instructions take 4,031 of the 4,089 characters they may have (`maxInstructionsChars` 4,090); the answer budget is 70,000 characters.

**Built so far:** cycles 1 to 41, all merged into `feat/searches` and from there into `main`. The latest run was `requests-38-41` (cycles 38 to 41: `station_market`, more in `find_stations`, `trade_log`, `current_market`), which the owner merged into `main` as PR #55 (`c3ffc0f`). After it, one fix made in the session, no age for a Spansh time more than five minutes in the future (`7d85209`), went to `main` as PR #59 (`17ebfac`).

**Branches:**

- `main` is at `17ebfac`, the merge of PR #59.
- `feat/searches` is at `2ee39ee`, one docs commit ahead of `main`. Every run merges its cycles into it; after the owner merges the standing PR, it is fast-forwarded to the merge commit.
- The standing PR goes from `feat/searches-main` to `main`; a run moves `feat/searches-main` to each merged cycle and opens the PR, and the owner merges it with a merge commit. PR #59 is merged, and `feat/searches-main` is still at `7d85209`. The cycle branches of every run are still on GitHub.

**How a run is launched:** through `/run-pr-cycles`, on the owner's word only, with the arguments of the last launch, `plans/set-38/launch-args.json` (git-ignored): `repoSlug` `Nick-Anderssohn/elite-mcp`, `baseBranch` `feat/searches`, the same `stateDir` (the folder `.pr-runs/elite-mcp` in the user's home, written `C:/...`), `autoMerge` true, `copilot` false, `skipCi` true, `maxReviewRounds` 5, the same `worktreeSetup`, and no `additionalReviewerPaths` (the repository has no `.claude/agents/`). Each run has a new `runId`. The run's report is written to the state folder as `pr-cycle-orchestrator-<runId>-tough-calls.md`; worktrees it leaves there are the owner's to clean up. After a run, its plans are copied to `docs/plans/` and listed in its `README.md`.

**The owner's own copy of the server** is `elite-mcp-stable.exe` at version `main-17ebfac`, built on 2026-12-13 with the `rebuild-stable` skill; the copy before it, `main-c3ffc0f`, is kept beside it as `elite-mcp-stable.previous.exe`. It is rebuilt only on the owner's word, and the owner restarts the Claude desktop app to start a new copy.

**In-game checks of cycles 38 to 41,** done by the owner on 2026-12-13 with `main-c3ffc0f`: 13 passed and 1 was skipped, the check of a fleet carrier jump, which the owner ruled out ("just don't worry about it"). The market check found `current_market`'s `mean_price_cr` equal to the galactic average the market screen shows, on six commodities of one station (`docs/research/trade-and-smuggling.md`, 3.6), which `meanPriceSentence` still calls only probable; plan 43 corrects the text.

## In progress: the plan set from cycle 42, exobiology

- **What:** requests 1 to 5 of the sixth round of `docs/feature-requests.md` ("Sixth round: exobiology" and its addendum): an exobiology log with an estimate of what unsold data is worth, a check of named bodies, and a genus filter in `find_bodies`. The owner decided ten points on 2026-12-13 (`docs/decisions.md`, "2026-12-13 — The plan set from cycle 42: exobiology").
- **The three plans are drafted, under review, and not launched:** `plans/42-exobiology-data.md` (the data in `gamedata`, `journal` and `commander`), `plans/43-exobiology-log.md` (the `exobiology_log` tool, the server instructions rewritten as an overview by area, and the text of `mean_price_cr`) and `plans/44-genera-in-find-bodies.md`. They are git-ignored. The set's overview, drafter brief, each plan's decisions and the planning notes are in `plans/set-42/`. One independent reviewer reads all three; its findings are to be checked against the code before a plan changes. The launch notes are not written yet.
- **Uncommitted on `feat/searches`, to commit and push before the launch** (the cycle worktrees are cut from the feature branch, and the plans send agents to these files): `docs/research/exobiology.md`, its spot-check `docs/research/verification/exobiology.md`, and `docs/decisions.md` with the set's section.
- **Also asked on 2026-12-13, before the launch:** slim `docs/status.md` and `docs/decisions.md` (this file is the result), and a recommendation to delete, slim or keep each other doc. The owner sees the deletion list before anything is removed.

## Next steps, in order

1. Finish the review of plans 42 to 44, apply what holds up, and write the launch notes.
2. Commit the slimmed docs, the exobiology research and its spot-check to `feat/searches`, and push.
3. On the owner's word, launch the three plans as one run (settings above).
4. After the run: copy its plans to `docs/plans/`, record it here, the owner merges the standing PR, the owner's copy is rebuilt on their word, and the owner makes the in-game checks of each plan's "Manual checks after the run".
5. Fix the bug that `commander_status` gives the balance of the last login after the game closes. `Status.json` then has no `Balance`, and the tool applies no credit-changing journal line after `LoadGame`, and it gives no warning. The report and the proposed fix are in the git-ignored `plans/bugs/commander-status-credits-after-shutdown.md`.
6. Not planned yet: request 6 of the fifth round, smuggling routes, which needs a decision on scope (`docs/decisions.md`, "Open items").

## Before the repo goes public

- `docs/research/journal-files.md` reveals play activity: session dates and start times (journal file names), the PC's time zone, event counts, and the account's creation date. Trim section 10 and the file-name examples.
- The Windows user name appears in file paths in several docs.
- All of the above is in the git history from the first commit on; trimming the files does not remove it. Before going public, either rewrite the history or publish from a fresh repo with a single squashed commit.
- Every commit carries the owner's git email address. Decide whether that should be public, or switch to GitHub's no-reply address first.
- Spansh publishes no usage policy: ask on the EDCD Discord first.
- Revisit the User-Agent, and do the install guide and the `.mcpb` package (`docs/decisions.md`, "Interview, round 4", decisions 7 and 9).
