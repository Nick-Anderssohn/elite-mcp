# Status and resume notes

Read this first when picking the project back up. The owner's decisions are in `docs/decisions.md`; research is in `docs/research/`, its spot-checks in `docs/research/verification/`. What is true of the code now is in the package doc comments, `docs/features.md` and the code. The plans of the finished cycles are in `docs/plans/`, whose `README.md` lists each cycle's run, pull request and merge commit.

Slimmed on 2026-12-13: the history of runs, rebuilds and reviews was dropped. Git keeps it: `git show 2ee39ee:docs/status.md`.

**Last updated:** 2026-12-17.

## Current state

**The server** offers 30 tools, listed with what each does in `README.md`:

- Searches, from Spansh (9): `find_stations`, `find_commodity_markets`, `station_market`, `find_ships_and_modules`, `find_bodies`, `find_systems`, `system_factions`, `find_stars`, `system_distance`.
- Player state, from the journal files on this PC (21): `commander_status`, `ship_loadout`, `plotted_route`, `materials`, `ship_cargo`, `current_market`, `engineers`, `engineering_plan`, `material_trade`, `synthesis`, `missions`, `commander_ranks`, `unclaimed_vouchers`, `fines_and_bounties`, `trade_log`, `exobiology_log`, `stored_ships`, `stored_modules`, `powerplay_status`, `current_system_politics`, `current_system_signals`.

Its tables and rule texts were last checked against the game's version 4.5.0.0 (`gamedata.CheckedGameVersion`). Its instructions are an overview by area, not a list of tools: 2,445 characters, of the 4,089 they may have (`maxInstructionsChars` 4,090). The answer budget is 70,000 characters.

**Built so far:** cycles 1 to 44, all in `main`. The latest run was `requests-42-44` (cycles 42 to 44, exobiology: the data and ledger, the `exobiology_log` tool with the instructions rewritten and the text of `mean_price_cr` corrected, and a genus filter in `find_bodies`), finished on 2026-12-14. It stopped once, before plan 43, on a protected rule that plan 42's code read differently; the owner kept the code and amended the words (`docs/plans/README.md`). Its report is `pr-cycle-orchestrator-requests-42-44-tough-calls.md` in the state folder.

After the run, on 2026-12-14, `commander_status` gained a warning, made in the session without a cycle: once the game has closed, `Status.json` holds no balance, and the credits are the last login's, with no journal line since applied to them. The answer now says they may be out of date (`commander.WarnCreditsFromLogin`). Adding the lines up is not built (`docs/features.md`).

On 2026-12-17 `record_cleaner` was mapped to Spansh's new name for the service, `Record Cleaner`. Spansh had listed it as `UnderworldContact`, the game's symbol, and after the rename every search for it was refused. It was the only mapped value Spansh's lists no longer held.

**Branches:**

- `main` is at `6ee00cc`, the merge of PR #64 (docs only, after the merge of PR #61 at `038e0a7`).
- `feat/searches` was fast-forwarded to `6ee00cc` and holds, besides, the Record Cleaner fix. Every run merges its cycles into it; after the owner merges the standing PR, it is fast-forwarded to the merge commit.
- No standing PR is open; the next run's first stable point opens one from `feat/searches-main`, which the owner merges with a merge commit. The cycle branches of every run are still on GitHub.

**How a run is launched:** through `/run-pr-cycles`, on the owner's word only, with the arguments of the last launch, `plans/set-42/launch-args.json` (git-ignored): `repoSlug` `Nick-Anderssohn/elite-mcp`, `baseBranch` `feat/searches`, the same `stateDir` (the folder `.pr-runs/elite-mcp` in the user's home, written `C:/...`), `autoMerge` true, `copilot` false, `skipCi` true, `maxReviewRounds` 5, the same `worktreeSetup`, and no `additionalReviewerPaths` (the repository has no `.claude/agents/`). Each run has a new `runId` and a fresh `launchMessageNote`. The run's report is written to the state folder as `pr-cycle-orchestrator-<runId>-tough-calls.md`; worktrees it leaves there are the owner's to clean up. After a run, its plans are copied to `docs/plans/` and listed in its `README.md`.

**The owner's own copy of the server** is `elite-mcp-stable.exe` at version `main-038e0a7`, built on 2026-12-14 with the `rebuild-stable` skill. Before the swap it passed the tests of the built program (222 passed, only the four live tests skipped), the live tests against Spansh (62 passed) and `TestLiveState` on the real journals (57 passed). The copy before it, `main-17ebfac`, is kept beside it as `elite-mcp-stable.previous.exe`. It is rebuilt only on the owner's word, and the owner restarts the Claude desktop app to start a new copy. It does not have the Record Cleaner fix yet.

## Next steps, in order

1. Minor points the run's reviews left open: the largest `exobiology_log` answer is 68,901 characters of the 70,000 budget, and the 100-character cap on a body name does not bound it once JSON-encoded; the server instructions do not mention `find_bodies`' genus filter.
2. No feature request is open: smuggling routes were dropped on 2026-12-14 (`docs/decisions.md`). What could come next is in `docs/features.md`: the data of the game's files that no tool reads yet, and the open-source release.

## Before the repo goes public

- `docs/research/journal-files.md` reveals play activity: session dates and start times (journal file names), the PC's time zone, event counts, and the account's creation date. Trim section 10 and the file-name examples.
- The Windows user name appears in file paths in several docs.
- All of the above is in the git history from the first commit on; trimming the files does not remove it. Before going public, either rewrite the history or publish from a fresh repo with a single squashed commit.
- Every commit carries the owner's git email address. Decide whether that should be public, or switch to GitHub's no-reply address first.
- Spansh publishes no usage policy: ask on the EDCD Discord first.
- Revisit the User-Agent, and do the install guide and the `.mcpb` package (`docs/decisions.md`, "Interview, round 4", decisions 7 and 9).
