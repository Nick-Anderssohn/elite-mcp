# Status and resume notes

Read this first when picking the project back up. Decisions are in `docs/decisions.md`; research is in `docs/research/`; the spot-check of that research is in `docs/research/verification/`.

**Last updated:** 2026-12-05 (the entries under "Right now", point 3, are the newest, and the last two of them say where milestone 2 stands; the paragraph that follows is the history up to the first run). The research has been spot-checked and corrected. The owner has decided on a fresh Go build and to keep the local folder name `inara-mcp`. The follow-up interview is done, the prerequisites are installed, and the repo is set up and pushed. The owner approved the permission allowlist and it is saved. The workflow pieces are edited on a local branch of `agentic-dev` and installed as copies (step 7, parts 1 and 2). The proving cycle (step 7, part 3) ran on the owner's go-ahead and completed with no failures. The proven edits are now copied into the six sibling workflow files (step 7, part 4), on the owner's go-ahead. The owner asked whether the `agentic-dev` branch was ready to push; it was one piece short, and that piece (the sync section of `agentic-dev`'s `CLAUDE.md`) is now committed on the owner's go-ahead. The branch was then pushed to the private `agentic-dev` repo on the owner's go-ahead ("Yes, push it"), with no PR and no merge. Step 7 is finished on this PC. On 2026-12-04 the owner decided that the branch is never merged into `agentic-dev`'s `main`: the Windows edits stay on that branch, and this PC installs from it. Also on 2026-12-04 the owner decided the proving code is thrown away: PR #2 is closed unmerged, the three proving branches and the run folder are deleted, and the project checkout is back on `main`. The high-level plan (`docs/plan.md`) is approved, with its ten decisions and the question list (`docs/decisions.md`, "Interview, round 4" and "The plan is approved"). The seven per-cycle plan files for milestone 1 are written in `plans/`. Two Fable review agents checked them, and their findings are applied (`docs/plan.md`, section 12). The docs are committed and pushed to `main`. The run was launched on 2026-12-04 on the owner's go-ahead and completed: all seven plans are merged into `feat/searches`, and the standing PR #4 to `main` is open for the owner to merge. See "Right now" below.

## Right now (2026-12-04)

What is done, and the exact steps left before and after the first real run.

**Done**

- `docs/plan.md`: approved. Five search tools, seven cycles, one unattended run, the owner's check at the end.
- `plans/01-server-skeleton.md` to `plans/07-systems.md`: written. `plans/` is git-ignored on purpose.
- `docs/research/go-sdk-notes.md`: how the SDK behaves at v1.9.0. The plans point build agents at it.
- `docs/research/verification/spansh-probes.md`: 88 live calls on 2026-12-04 that settled what the plans depend on. Section 10 holds the 25 made after the plan review.
- The review of the plan set: two Fable agents at xhigh, as the owner asked. One checked that the seven plans fit together and match the approved plan; the other checked that every step can be run on this PC. The first reported six findings and eight smaller points; the second nine findings and four smaller points. Every one was acted on: most by changing the plans, a few by a live check that showed the plan was already right. What changed is listed in `docs/plan.md`, section 12.
- `CLAUDE.md`: two shell rules corrected or added from that review (how to prove a server has exited; long commands run in the foreground with a 10-minute limit).
- `docs/acceptance-questions.md`: the owner's fifteen questions. Each is a test scenario in one of the plans.

**Left, in order**

1. ~~Apply the review of the plan set.~~ **Done 2026-12-04.**
2. ~~Commit and push the docs to `main`.~~ **Done 2026-12-04**, on the owner's go-ahead ("Yes, commit and push the docs to main"): `docs/plan.md`, `docs/acceptance-questions.md`, `docs/research/go-sdk-notes.md`, `docs/research/verification/spansh-probes.md`, and the edits to this file, `docs/decisions.md` and `CLAUDE.md`. The run needs them there: the cycle worktrees are cut from the feature branch, and the plans send agents to these docs.
3. **Launched 2026-12-04**, on the owner's go-ahead ("okay, go ahead and launch via /run-pr-cycles"), **and completed**: 7 of 7 plans merged, no failures, no human gate, 154 agents, about 6.6 hours.
   - Result, checked against GitHub and on disk after the run:
     - Sub-PRs #3 and #5 to #10 are merged into `feat/searches` (tip `622af6c`). `feat/searches-main` is at the same commit. `main` is unchanged at `c6e181f`.
     - **Standing PR https://github.com/Nick-Anderssohn/elite-mcp/pull/4** (`feat/searches-main` into `main`) is open. The owner merges it with a merge commit.
     - On the merged code in the project checkout: `go build ./...`, `go vet ./...`, `go test ./...` pass and `gofmt -l .` prints nothing. No server process was left running.
     - Every cycle passed its live validation in round 1, with no step waived. Review took 1 to 3 rounds per cycle.
     - The run added 366 files. Outside the code it changed `CLAUDE.md` (package layout), `README.md`, `docs/decisions.md` (a section "Found while building milestone 1") and one line of `docs/research/verification/spansh-probes.md`. None of the added doc lines holds a user path.
   - The reconciler found 14 drifts between a plan and the merged code and settled all of them without stopping: 13 by making the next cycle's code conform, 1 by amending plan 02 (the replay helper also serves error statuses and ordered series of answers; the edit is in `plans/02-search-domain-and-spansh.md`, uncommitted because the folder is ignored). The report lists each one.
   - Eight review nits were surfaced by the run and not fixed by it. **All eight were checked and fixed afterwards (2026-12-04)**, on the owner's instruction, in one commit straight to `feat/searches`. Each was checked against the code first, and the two about tool descriptions against live Spansh as well; all eight were real.
     - `find_bodies` said it finds only planets and moons. Stars come back too (confirmed live). The description, the `landable` property, the server instructions and the README now say so, and say what leaves stars out. The tool's behaviour is unchanged; see `docs/decisions.md`, "Found while building milestone 1".
     - `find_systems` said the controlling Power is always in `powers`. The code keeps it only when Spansh lists it there. It was listed in every one of 325 live rows, but the description now states what the code guarantees and points at `controlling_power`.
     - The empty-answer hint counted repeated values, so one kind named several times hid the "allow more" suggestion. Fixed in all six places (stations, bodies, systems), with tests that fail on the old counting.
     - The `find_stations` hint branches without a test now have one each.
     - The source name is now written once in the tools layer (`sourceName`), for descriptions, hints and errors. It is still typed out in 31 property descriptions: those are struct tags, which Go requires to be literals.
     - The log-capture and result-decoding test helpers are now in `internal/mcptest`, once, in place of three copies.
     - Two stale comments corrected (`internal/spansh/decode.go`, `cmd/elite-mcp/process_test.go`).
     - In the standing PR since 2026-12-05: on the owner's instruction, `feat/searches-main` was fast-forwarded to `161434d` and PR #4's description updated to name it.
   - **Stars as search targets are required (owner, 2026-12-05) and only partly work.** Checked through the built server against live Spansh on 2026-12-05:
     - Works: a search by the exact name of one star subtype (`Neutron Star`, `Black Hole`, `Wolf-Rayet Star`, `K (Yellow-Orange) Star`), with distance and `max_arrival_ls`; brown dwarfs by ring type. Rows give name, system, type, subtype, distance, arrival distance and age.
     - Missing: a way to ask for stars only or planets only (Spansh's `type` filter works and is not used); a way to ask for a family of stars ("white dwarf" is 11 subtypes and the error lists 5; "K star" suggests carbon stars; a scoopable star is over a dozen exact names the model is never shown); a main-star filter (Spansh's `is_main_star` works and is not used; the nearest neutron star found is 90,134 ls from its arrival point); any star data in a row (Spansh gives spectral class, luminosity class, solar masses, temperature and the main-star flag; belts are not read).
     - `max_gravity_g` also leaves stars out (a star subtype with a gravity limit returns nothing). The description names only `landable` and materials as doing so; correct that sentence with this work.
     - Nothing tests a star search: no scenario, no golden request, no live test. Only the decoding of one star record is tested. `docs/acceptance-questions.md` has no star question.
     - **Approved 2026-12-05: `plans/08-find-stars.md`.** It adds a sixth tool, `find_stars`, as a fourth kind of search: star kinds as a closed set owned by `search` (15 kinds over Spansh's 43 star subtypes), a main-star filter, star fields in the row, and three questions, T1 to T3, which the owner approved as drafted on 2026-12-05 ("your proposed questions look good"). An Opus agent at xhigh reviewed the plan on 2026-12-05, as the owner asked; its six findings were checked against the code and applied. The owner then approved the whole plan, with the five design details listed in `docs/decisions.md` ("Stars are search targets"), and asked for the cycle to be launched. `find_bodies` keeps returning stars, because ring and hotspot searches need brown dwarfs; only its description changes. What the plan rests on is in `docs/research/verification/spansh-probes.md`, section 12.
     - **Launched 2026-12-05 on the owner's instruction** ("approved, commit the docs and launch via /run-pr-cycles"): `runId: stars`, `stateDir: C:/Users/nicho/.pr-runs/elite-mcp`, `baseBranch: feat/searches`, one plan on the branch `feat/searches-08-find-stars`, `copilot: false`, `skipCi: true`, `autoMerge: true`, the same `testNotes` as the first run. The run's first step merges `main` into `feat/searches`. When the cycle merges, the run fast-forwards `feat/searches-main` and opens a new standing PR into `main` for the owner to merge with a merge commit. No copy of the server may be running on this PC during the run: a Validation step fails on any running `elite-mcp.exe`. The cycle itself adds the questions to `docs/acceptance-questions.md`, because a test requires that file to name exactly the tools the server offers. The run report will be `C:/Users/nicho/.pr-runs/elite-mcp/pr-cycle-orchestrator-stars-tough-calls.md`.
     - **The run stopped on 2026-12-05 at about 01:19 local time, when the launching session restarted.** It had merged `main` into `feat/searches` (`6c70a52`, pushed) and was building: the worktree `C:/Users/nicho/.pr-runs/elite-mcp/wt/stars-feat-searches-08-find-stars` holds one commit, the star search domain (`5580d7b`, not pushed), and the unfinished, uncommitted work of the Spansh adapter slice. No pull request is open and no branch for the cycle is on GitHub. No build, test or server process was left running. **Relaunched the same night on the owner's go-ahead** ("Yes" to "Resume the star cycle?"). The first run's journal could not be resumed, because the restart gave the session a new id, so the run was launched again with the same arguments and a new `launchMessageNote` (workflow run `wf_d5bc17ae-4a7`). The worktree is reused with its one commit. The cut-off agent's unfinished Spansh adapter work was set aside first in a stash named "stars leg 1: unfinished spansh adapter draft", so the worktree started clean; the note tells the adapter's implementer it may use it.
     - **More features were asked for on 2026-12-05 and approved the same day**, from a play session's read of `docs/features.md`. The assessment, the approved order and the owner's five decisions are in `docs/feature-requests.md` and `docs/decisions.md` ("More features, from a play session"); the Spansh checks behind it are section 13 of the probes file; `docs/features.md` lists every feature, built and planned. `docs/plan.md` is not yet updated.
     - **The star cycle finished on 2026-12-05 and is in `main`.** Run `stars`, second leg: 1 of 1 plans merged, no failures, 22 agents. PR #11 merged `find_stars` into `feat/searches` (`c5ed3be`); every one of the 22 validation steps passed in round 1 and again before the merge; review took two rounds. The owner merged the standing PR #12 into `main` the same day (merge commit `47e8e1c`). `feat/searches` is one merge commit behind `main`; the next run's first step brings it level. The report is `C:/Users/nicho/.pr-runs/elite-mcp/pr-cycle-orchestrator-stars-tough-calls.md`. Two nits were left: the `find_stars` description says "and" where it means "or" (the owner: "leave for plan 09"; plan 09 has it), and `docs/plan.md` does not mention `find_stars` in its tools table (fix it when that file is updated for the new plans). Left on disk for the owner to clean up: the worktree `wt/stars-feat-searches-08-find-stars`, with a stash that is no longer needed, and the base clone `base-stars`.
     - **The search additions are probed and planned as two cycles, and the owner approved both plans on 2026-12-05** ("plans are approved. commit/push the docs."). The owner runs a `/compact` before the launch. `plans/09-search-filters.md`: volcanism and atmosphere filters on `find_bodies`, a station name on `find_stations`, and a switch on every tool that keeps a search inside the reference system. `plans/10-system-distance.md`: a seventh tool, the straight-line distance between two systems and the least number of jumps at a range. The probes are section 14 of the probes file (95 calls). An Opus agent at xhigh reviewed both plans, as the owner asked; its findings were checked and applied, and a second, narrower round was run on the corrected plans. What the plans decide, and the review, are in `docs/decisions.md`, "The star search is merged; the search additions are planned". The approval covers the plans' design details and the six new questions (S4, S5, B4, Y4, D1, D2). The docs the plans cite were committed and pushed to `feat/searches` the same day, because the cycles read them from the branch. **To launch, on the owner's word after the `/compact`, through `/run-pr-cycles`:** `runId: additions`; `stateDir: C:/Users/nicho/.pr-runs/elite-mcp`; `baseBranch: feat/searches`; two plans in this order, both `promote: true`: `plans/09-search-filters.md` on the branch `feat/searches-09-search-filters` with the title "Add filters to the search tools", then `plans/10-system-distance.md` on the branch `feat/searches-10-system-distance` with the title "Add the system_distance tool"; `copilot: false`, `skipCi: true`, `autoMerge: true`; the same `worktreeSetup` and `testNotes` as the run `stars`; and a `launchMessageNote` written fresh for the launch. No `elite-mcp.exe` may run on this PC during the run, and the PC must stay awake. The run's first step merges `main` into `feat/searches`. The report will be `C:/Users/nicho/.pr-runs/elite-mcp/pr-cycle-orchestrator-additions-tough-calls.md`.
     - **The run `additions` was launched on 2026-12-05 on the owner's instruction** ("launch via /run-pr-cycles"), with the settings listed above (workflow run `wf_6569efc7-d20`). At launch: `origin/feat/searches` at `f8e6d3e`, `origin/main` at `47e8e1c`, `origin/feat/searches-main` at `c5ed3be`, no pull request open, no branch for either cycle, no `elite-mcp.exe` running, and no `.claude/agents` folder, so no extra reviewers. The `/compact` did not give the session a new id, so a stop can be resumed from this session with `resumeFromRunId`; from any other session, launch again with the same arguments and a new `launchMessageNote`.
     - **The run `additions` finished on 2026-12-05: 2 of 2 plans merged, no failures, no human gate, 44 agents, about 1 hour 50 minutes.** Checked against GitHub and the disk afterwards:
       - PR #13 merged plan 09 into `feat/searches` (`64a3418`): all 25 validation steps passed in round 1 and again before the merge; two review rounds. PR #15 merged plan 10 (`8aae341`): all 19 steps passed in round 1; one review round. `feat/searches` and `feat/searches-main` are both at `8aae341`.
       - **The owner merged the standing PR #14 into `main` on 2026-12-05, with a merge commit (`61d0a49`).** It held four commits: the sync merge, the two cycle merges and the docs commit `f8e6d3e`. `main` now holds all seven tools; its files are the same as the validated commit `8aae341`. `feat/searches` is one merge commit behind `main` and ahead of it by docs commits only; the next run's first step brings it level.
       - The project checkout was fast-forwarded to `8aae341`, and the four gates pass there (`go build`, `go vet`, `go test`, `gofmt`). No `elite-mcp.exe` is running. No plan file is in the branch. The server offers seven tools, the question list has 24 questions, and the answer budget is 45,000 characters.
       - The new descriptions were read against the plans' requirements and hold: `min_jumps` is described as jumps in a straight line none longer than the range, with a real route able to need more and a boosted one fewer; the `find_stars` scoopable kinds are joined with "or"; `None` is described as a state; the one-system switch has one shared sentence.
       - One drift, settled by the run: plan 10 did not list `docs/features.md`, which cycle 9 had turned into a ledger of built and planned features. The reconciler amended plan 10 (the copy in `plans/` is the amended one) so the cycle marked the distance tool as built.
       - **One known gap, from a finding the fix agent applied in part.** When Spansh lists the same station name in different capitals, a name typed in capitals that match none of them exactly (all lower case, say) searches only the first variant. A name typed exactly as one of them always finds that one. Searching every variant would have changed the approved contract (one name, not a list), so it was left. Probed the same day (`docs/research/verification/spansh-probes.md`, section 15): of 20 common names tried, none exists in a second spelling, so the gap is in the code and was not found in the data. **Decided by the owner on 2026-12-05: fixed in the tuning cycle**, by searching for every spelling the lookup returns that matches, since Spansh's name filter takes a list (`docs/decisions.md`, "The additions are built").
       - Three nits left on PR #15: `unknownSystemText` keeps a fallback for an empty field that only hand-built test errors reach; `TestMinJumps` does not cover the guard against a NaN or negative input that `MinJumps` documents; and this file still called the distance tool planned (now corrected by this entry).
       - The report is `C:/Users/nicho/.pr-runs/elite-mcp/pr-cycle-orchestrator-additions-tough-calls.md`. Left on disk for the owner to clean up: the worktrees `wt/additions-feat-searches-09-search-filters` and `wt/additions-feat-searches-10-system-distance`, the base clone `base-additions`, the drift dossier `reconcile/drift-feat-searches-10-system-distance.md` and the validation records under `tmp/`. The two cycle branches are still on GitHub.
     - **Milestone 2 preparation started on 2026-12-05, while the run works.** The owner asked whether the next plans could be built; the answer recorded: milestone 2 has no plan files yet, a second run cannot work beside the first, and planning can. The first of milestone 2's two inputs is done: how `pilotso11/ed-mcp` handles the journal is in `docs/research/ed-mcp-journal-handling.md` (an Opus agent at xhigh, commit `0081e8b` of that project), spot-checked in `docs/research/verification/ed-mcp-journal-handling.md` (16 claims, all confirmed). It ends with 18 design items for the plan and 12 things to observe with the game running. The second input, the test with the game running, waits for the owner: they do not leave the game open while away. The owner said to pick this up the next day.
     - **The research into sources and licences for the reference tables has reported**: `docs/research/reference-data-sources.md`, spot-checked in `docs/research/verification/reference-data-sources.md`. Its seven decisions were made by the owner on 2026-12-05: own tables seeded from Apache-2.0 and MIT sources; gaps written by hand from agreed facts; Apache-2.0 for the project, with a NOTICE file; the Operations blueprints in, marked unsure (against Claude's recommendation to defer them); the 10 Thargoid-war materials in, marked unsure; both roll totals in every plan answer; a short in-game checklist.
     - `docs/plan.md` was extended on 2026-12-05 for cycles 8 to 10 (its status line, summary, tools table and cycle table).
     - **The test with the game running was done on 2026-12-05**, the second of milestone 2's two inputs. The owner played and followed a checklist one step at a time while a recorder, kept outside the repo, watched the journal folder. The results are in `docs/research/live-game-test.md`. In short: the game holds the journal open and Go's `os.Open` reads it; no read ended inside a line, in 163 reads that include two bursts of about 140 lines; side files are emptied and refilled in place and four were caught empty; a side file is written just before its journal line; a `Loadout` is written on leaving outfitting and never after engineering; `StoredModules` and `StoredShips` are never written at login; the login block takes about a minute after a fresh start; `Missions.Expires` is seconds left; `MaxJumpRange` is the game's MAX figure; material caps are confirmed on the game's screen; every past engineering roll fits the fixed-step formula; one roll does not unlock the next grade. The owner made two decisions from it: every side file is read with a retry, and an engineering plan shows one total, the full path, with a note, in place of decision 6's two totals (`docs/decisions.md`, "The test with the game running").
     - **The milestone 2 plan is approved (owner, 2026-12-05: "Yes, approved"): `docs/plan-milestone-2.md`.** Five owner decisions were made on the way. Before the draft: older journals are read by a walk back when asked, in memory, up to a cap, with no background index and no cache on disk; and a state tool may return the commander's name and each ship's name and ident, never the account id (`docs/decisions.md`, "Milestone 2: two decisions before the plan"). From the draft: one run with the owner's check at the end, where Claude recommended two; no fleet carrier; and the unattended build may test against the real journal folder, with a guard that fails a cycle if a personal value appears in the repo ("Milestone 2: the plan's decisions"); and, raised by the plan's review, a names-only table of modules is bundled. The draft has thirteen new tools and ten cycles, numbered 11 to 20: journal reading; the commander core with a status tool; ship, power and route; materials and cargo; engineers; the engineering plan; the material trader; missions, ranks and vouchers; the fleet; and searches from the current system. It adds the packages `commander`, `journal`, `gamedata`, `engineering`, `statetools` and `match`, and two for tests, `journaltest` and `livecheck`. The walk back was measured first: the whole history on the build PC, 25 files and 6 MB, reads and decodes in 15 ms. One Opus agent at xhigh reviewed the draft: four findings had to be fixed before the owner's review and about twenty more were applied, each checked first; what the review changed is the plan's section 18.
     - Next, in order: (1) done on 2026-12-05: the owner approved `docs/plan-milestone-2.md` as it stands, after having the draft committed and pushed (`7858528`), and said the per-cycle plans are drafted after a `/compact`. The edits that record the approval were made after that push and are not committed; (2) done on 2026-12-05 but for the commit: the ten per-cycle plans are written in `plans/`, one for each of cycles 11 to 20, and were reviewed in two rounds by Opus agents (one across all ten plans, two in depth on five each; the second round checked the fixes and found no blocker). Two decisions came out of it and are in `docs/decisions.md`: the table of rank names, and that a live symbol check may print a game code its table lacks. Still owed here: the docs the plans cite are committed and pushed, on the owner's word; (3) the run is launched on the owner's word through `/run-pr-cycles`; (4) after the run: the as-built plans of cycles 1 to 20 are copied to `docs/plans/`, then one blind test, one owner's check and one tuning cycle cover both milestones. That is also the milestone 1 wrap-up, which is still owed; the tuning cycle already has three items (the station-name fix and the two code nits from PR #15; `docs/decisions.md`, "The additions are built").
   - **The owner merged PR #4 into `main` on 2026-12-05** (merge commit `5627888`). `main` holds all of milestone 1 and the nit fixes. `feat/searches` is one merge commit behind `main`; the next run's first step merges `main` into it.
   - Left on disk for the owner to clean up: seven worktrees under `C:/Users/nicho/.pr-runs/elite-mcp/wt/`, the base clone, the six drift dossiers under `reconcile/` and the scratch files under `tmp/`. The seven cycle branches are still on GitHub.
   - Launch details, kept for the record:
   - Run: `runId: searches`, `stateDir: C:/Users/nicho/.pr-runs/elite-mcp`, `baseBranch: feat/searches` (created from `main` at `c6e181f` and pushed), `copilot: false`, `skipCi: true`, `autoMerge: true`. No extra reviewers: the repo has no `.claude/agents` folder.
   - Cycle branches, in order: `feat/searches-01-server-skeleton`, `feat/searches-02-search-domain` (`promote: false`), `feat/searches-03-find-stations`, `feat/searches-04-commodity-markets`, `feat/searches-05-ships-and-modules`, `feat/searches-06-bodies`, `feat/searches-07-systems`.
   - The run opens one standing PR, `feat/searches-main` into `main`. The owner merges it, with a merge commit, never a squash.
   - The run report is written to `C:/Users/nicho/.pr-runs/elite-mcp/pr-cycle-orchestrator-searches-tough-calls.md`. Cycle worktrees are under `C:/Users/nicho/.pr-runs/elite-mcp/wt/` and belong to the base clone `C:/Users/nicho/.pr-runs/elite-mcp/base-searches`.
   - To continue after a stop at a human gate: launch again with the same arguments and a new `launchMessageNote`. Plans already merged are skipped.
   - Found at launch and fixed in the plan files: each cycle reads a copy of its plan placed in the worktree, so "in the same folder as this plan" pointed at the wrong folder. Plans 04 to 07 now give the folder `C:/Users/nicho/Projects/inara-mcp/plans/` by its full path. Scrub that path when the plans are copied to `docs/plans/`.
   - The project checkout is on `feat/searches`, fast-forwarded to `c5ed3be` on 2026-12-05. The docs edits of 2026-12-05 are not committed: this file, `docs/decisions.md`, the probes file, and the new `docs/features.md`, `docs/feature-requests.md`, `docs/research/reference-data-sources.md` and its spot-check.

   What the launch needed, as written before it:
   - the seven plan files in order, each with a title, and `promote: false` for cycle 2 only;
   - `baseBranch: feat/searches` (the plans' Validation steps name `origin/feat/searches`);
   - `copilot: false`, `skipCi: true`, `autoMerge: true`;
   - a state folder outside the repo and every worktree, as in the proving run, written with forward slashes;
   - `testNotes` that give the four gate commands, say that every command runs in the Bash tool, say that the live steps need the network, and say this: "Run every `go build`, `go test` and fuzz command in the foreground with the Bash tool's timeout set to 600000 ms. Never run a command in the background: a workflow agent is not woken when a background command ends." The review found that the longest live steps outrun the tool's default limit of two minutes.
4. **After the run:** copy the as-built plans to `docs/plans/` on the feature branch, update this file, run the blind test of the tool descriptions, then the owner's hands-on check (`docs/plan.md`, section 8). What the two checks find becomes cycle 8.
5. **After milestone 1 is in:** review how the plans performed and build a skill for writing plans like these (owner's request, 2026-12-04).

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
| Permission allowlist | Done — approved by the owner and saved in `.claude/settings.json`. Three deny rules were probed in the session that saved them and all three blocked the command. Reasoning in `docs/decisions.md`, "Permission allowlist". |
| Workflow pieces: Windows edits and the skip-CI option | Done — `agentic-dev` local branch `windows-and-skip-ci`, commit `2f73e07`. Details in `docs/decisions.md`, "Workflow pieces edited and installed". |
| Workflow pieces: installed on this PC | Done — four copies in `~/.claude` and `~/.agentic-dev`, each byte-identical to commit `2f73e07`. The sibling sync did not change these four files, so nothing was re-copied. |
| Workflow pieces: six sibling files synced | Done 2026-12-02 — commit `f955e8b` on the same local branch, on top of `2f73e07`. The siblings are not installed on this PC (this project uses `run-pr-cycles` only), and none has had a real run. Details in `docs/decisions.md`, "Sibling workflow files synced". |
| Workflow pieces: sync rule updated in `agentic-dev`'s `CLAUDE.md` | Done 2026-12-02 — commit `951743e` on the same local branch, on the owner's go-ahead ("Yes, update it"). One file, no workflow change. Details in `docs/decisions.md`, "Push readiness check". |
| Workflow pieces: branch pushed | Done 2026-12-02 — `windows-and-skip-ci` pushed to the private `agentic-dev` repo at `951743e` (three commits on top of `5102a9a`), on the owner's go-ahead ("Yes, push it"). No PR, not merged. |
| Proving cycle (one real cycle on Windows) | Done 2026-12-02 — completed with no failures. Sub-PR #1 merged into `feat/workflow-proving`. The code was thrown away on 2026-12-04 (owner decision): standing PR #2 closed unmerged, branches and run folder deleted. See "Proving cycle result" below. |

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
- The path checks, the scratch-folder change, the Bash-only instruction and the skip-CI option are now built into the workflow pieces (step 7, part 1). Three corrections to the 37-touchpoint list are recorded in `docs/decisions.md`, "Workflow pieces edited and installed".
- With CI skipped, a plan's `## Validation` steps and the run's `testNotes` are the only gate. Every plan must list `go build`, `go vet`, `go test` and `gofmt -l .` there.
- GitHub may report a new PR's `mergeable` state as unknown for a short while. With CI skipped there is no wait before the merge step. The proving run did not hit this case, so it is still untested.
- Under `## Validation`, write only the numbered steps, and put any context after the list. In the proving run a sentence before the list was turned into a step of its own.
- Sub-PRs are squash-merged into the feature branch (the workflow takes the first merge method the repo allows). The standing PR to `main` is the one the owner merges with a merge commit.
- All eight cycle and orchestrator workflows in `agentic-dev` now carry the path checks, the scratch-folder argument and the Bash-only instruction. `skipCi` exists in the PR family only (plain and `-fable`): the dev family has no CI phase to skip.

## Next steps, in order

1. ~~Spot-check the research.~~ **Done 2026-12-02.**
2. **Read `pilotso11/ed-mcp` as a reference** (owner decision: reference only). Its Spansh client and Spansh research notes have been read and summarised in `docs/research/verification/data-apis.md` ("What ed-mcp does differently or additionally"). Not yet read: how it handles the journal. Do that when the journal milestone is planned.
3. ~~Rename the project folder.~~ **Dropped (owner decision, 2026-12-02):** the local folder stays `inara-mcp`. Only the GitHub repo needs the name `elite-mcp`.
4. ~~Follow-up interview.~~ **Done 2026-12-02.** Answers are in `docs/decisions.md`, "Interview, round 3", and are folded into the steps below.
5. ~~Install prerequisites.~~ **Done 2026-12-02:** Go 1.27.4, Node.js LTS 26.14.0, Python 3.14.10, and a `python3` shim for Git Bash. The app has been restarted and all of them resolve by name in the Bash tool.
6. ~~Set up the repo.~~ **Done 2026-12-02**, including the permission allowlist in `.claude/settings.json`. Not yet checked: whether auto mode keeps every allow rule active (a rule it drops only means that command is reviewed), and whether a new session reports any rule at startup. The owner sets auto mode; a project settings file cannot.
7. **Edit and install the workflow pieces**, in this order:
   1. ~~On a branch of `agentic-dev`, on this PC, edit `pr-cycle`, `pr-cycle-orchestrator`, `run-pr-cycles` and `pr-wait.py` per the corrected audit (E1 with `C:/...` paths, E2, E3, E4). Add the skip-CI option: default unchanged (poll CI); when set, the cycle neither waits for nor requires CI. Work from the 37-touchpoint list.~~ **Done 2026-12-02:** local branch `windows-and-skip-ci`, commit `2f73e07` on top of `5102a9a`. An independent review agent read the diff; its findings were fixed before the commit. The change list is in `docs/decisions.md`, "Workflow pieces edited and installed".
   2. ~~Install as copies into `~/.claude` and `~/.agentic-dev`; re-copy after every edit or pull.~~ **Done 2026-12-02:** four files, each byte-identical to the commit. The re-copy commands are in `docs/decisions.md`.
   3. ~~Prove the edits with one real cycle on Windows, launching with `copilot: false`. No fleet.~~ **Done 2026-12-02**, with `copilot: false` and `skipCi: true`, on the owner's go-ahead ("Yes, start it"). Completed with no failures; see "Proving cycle result" below.
   4. ~~Copy the proven shared edits into the six sibling workflow files, as the repo's sync rule requires.~~ **Done 2026-12-02**, on the owner's go-ahead ("Yes, sync siblings"): commit `f955e8b` on `windows-and-skip-ci`. An independent review agent read the diff and found no defect. See `docs/decisions.md`, "Sibling workflow files synced".
   5. ~~Owner: check the branch `windows-and-skip-ci` on the Mac before it is merged there.~~ **Dropped 2026-12-04:** the owner decided the branch is never merged into `main`. It stays a Windows-only branch (pushed 2026-12-02 at `951743e`, no PR), and this PC installs the workflow pieces from it as copies. The Mac stays on `main`; do not check the branch out there, because the installs on the Mac are symlinks into the checkout. See `docs/decisions.md`, "The Windows edits stay on their own branch".
8. **Drafted 2026-12-04, not yet approved: `docs/plan.md`.** Milestone 1 (searches) is planned in full: five tools, seven cycles in one unattended run, with the owner's hands-on check at the end and a fixed, thorough Validation list for every cycle (the plan's section 7.1). Milestone 2 (player state) is an outline and gets its own plan later. Two independent review agents read the first draft, one against the decisions and the research, one against the SDK's v1.9.0 source; their findings are folded in and listed in the plan's section 12. The revised draft was not reviewed a second time. The owner made the plan's ten decisions on 2026-12-04; two differ from the recommendation (a fifth tool for systems, and one run where two were recommended). Each of the owner's questions in `docs/acceptance-questions.md` becomes a scripted test scenario. The owner approved the plan and the question list on 2026-12-04, and the seven plan files are written (see "Right now" above). After approval, the per-cycle plan files are written (owner, 2026-12-04: "i'll take a look, then we can move on to the per-cycle plans"). The original wording of this step: write the high-level plan to `docs/`, shaped so it can be cut into ordered plan files in the format `run-pr-cycles` expects (see `docs/decisions.md`). First milestone: searches; journal state second. Per-cycle plan files live in a git-ignored `plans/` folder in the project; after each run the as-built plans are copied into `docs/plans/` on the feature branch. The server is built on the official `modelcontextprotocol/go-sdk` v1.9.0. The first cycle must add a Go package: until one exists, `go vet ./...` and `go test ./...` exit 1. It should also add the package layout to `CLAUDE.md`.
9. Owner reviews the plan before any code is written.

## Proving cycle result (step 7, part 3, 2026-12-02)

One run of `pr-cycle-orchestrator` with one throwaway plan, on the owner's go-ahead. Checked afterwards against GitHub and the files on disk.

**Outcome:** completed, 1 of 1 plans merged, no failures, 18 agents, about 4.4 minutes.

- Sub-PR https://github.com/Nick-Anderssohn/elite-mcp/pull/1 (`feat/proving-buildinfo` into `feat/workflow-proving`): merged by squash as `83fd963`. It adds `internal/buildinfo` (two files, 68 lines).
- Standing PR https://github.com/Nick-Anderssohn/elite-mcp/pull/2 (`feat/workflow-proving-main` into `main`): never merged. No agent merged it. Closed unmerged on 2026-12-04.
- The run did not move `main` on GitHub.

**Launched with:** plan `plans/00-proving-cycle.md` (git-ignored), `baseBranch: feat/workflow-proving`, `runId: workflow-proving`, `stateDir: C:/Users/nicho/.pr-runs/elite-mcp`, `autoMerge: true`, `copilot: false`, `skipCi: true`, `Promote: yes`.

| What was watched | Result |
|---|---|
| No agent used PowerShell or cmd as its shell | Held: 47 Bash calls, none in PowerShell |
| No backslash paths in commands | Held |
| Scratch files under `<stateDir>/tmp`, none under `/tmp` | Held: all four files are there |
| No agent waited for or read CI; no `pr-wait.py` call | Held |
| The sub-PR comment and the standing PR say CI was skipped, never green | Held |
| The path checks accept `C:/...` arguments | Held |
| The merge step copes with an unknown `mergeable` state | Not exercised: GitHub answered `MERGEABLE` at once |
| Windows file locks | None seen. The run itself removes no worktree; its worktree was removed afterwards without a lock error |

**Not exercised by this run:** `pr-wait.py` and its UTF-8 edit (never called with `copilot: false` and `skipCi: true`), the default CI path, the validation and review fix loops, the reconciler (one plan only), a backslash being rejected, the resume paths, and worktree removal. These have only the stub harness behind them. (The run's worktree was removed afterwards, on 2026-12-02, and Windows did not block it.)

**Findings:**

1. The workflow does not tell its prep agent where to run `worktreeSetup`. The agent ran it from the run's base clone, so the cycle worktree belongs to that clone, not to the project checkout. This was there before the Windows edits and did no harm here. It matters for cleanup: the worktree must be removed with `git -C C:/Users/nicho/.pr-runs/elite-mcp/base-workflow-proving worktree remove ...`.
2. A sentence placed before the numbered list under `## Validation` became a step of its own. Plans should hold only numbered steps there.
3. The description of PR #1 misstates one function's return value. The code and tests are right.

**Thrown away on 2026-12-04 (owner decision, `docs/decisions.md`, "The proving code is thrown away"):**

- On GitHub: PR #2 closed unmerged, and the branches `feat/workflow-proving`, `feat/workflow-proving-main` and `feat/proving-buildinfo` deleted.
- On disk: `C:/Users/nicho/.pr-runs/elite-mcp/` (the base clone, the scratch files, the run report) and `plans/00-proving-cycle.md` deleted. The run's worktree had already been removed on 2026-12-02.
- The project checkout is back on `main`. The repo has no Go package again.

## Still unverified

- **Parts of the workflow edits the proving run did not reach:** the UTF-8 edit in `pr-wait.py`, the default CI path, the Copilot path, the fix loops, a trunk sync that merges, the reconciler and the human gates, an unknown `mergeable` state, a rejected backslash path, resume, a reused worktree, and `pr-cycle` launched on its own (where the scratch folder defaults to `/tmp` unless `scratchDir` is passed). They pass a stub harness with mocked agents only. Nothing has run on macOS yet.
- **The six sibling workflow files.** None has had a real run on either system. They pass the same kind of stub harness: each file's old and new script, run against the same mocked agents, differ only where intended.
- ~~**Live journal writes** (partial lines, flush timing, the game's file-share mode).~~ Tested on 2026-12-05: `docs/research/live-game-test.md`. Still open from it: whether a line can ever be read in two parts (not seen, small sample), and whether a reader that refuses write sharing disturbs the game (not tested on purpose).
- ~~**Material caps for grades 1–4.**~~ Confirmed on the game's screen on 2026-12-05: 300, 250, 200, 150, 100.
- **The unlock mark between engineering grades.** Above 66.5% and at or below 85%; the exact value is not known.
- **The journal's name for the 2026 blueprints.** No roll of one has been made on this account.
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

- The `agentic-dev` branch `windows-and-skip-ci` is pushed (three commits: `2f73e07`, `f955e8b`, `951743e`) and will not be merged into `main`: the owner decided on 2026-12-04 that the Windows edits stay on that branch. `main` keeps changing on the Mac, so the branch only gets those changes when `main` is merged into it.
- The six sibling workflows and their three launcher skills are not installed on this PC. This project uses `run-pr-cycles` only.
- One older problem found in `agentic-dev` is reported, not fixed: a `git commit` command in the dev merge step that git refuses. It is on `main` too, and no run on this PC has hit it (no dev-family workflow has run here). Where `worktreeSetup` runs is closed: the owner says it does not matter (2026-12-04). The sync section of that repo's `CLAUDE.md` is done (`951743e`).
- No project code written. The proving cycle's code was thrown away (2026-12-04).
