# Plans of the finished cycles

These are the per-cycle plan files of the PR workflow, one for each cycle that has merged. They are the committed record that `docs/decisions.md` asks for ("Where plan files live"). The working copies are in the git-ignored `plans/` folder, which is never committed.

Each file is the plan as it stood when it was copied here, plans 1 to 23 on 2026-12-06, plan 24 on 2026-12-08, plans 25 and 26 on 2026-12-09, plans 27 and 28 on 2026-12-10, plan 29 on 2026-12-11 and plans 30 to 37 on 2026-12-12: the plan its cycle read, with every edit made to it before and during its run. They were copied unchanged, with one exception: plans 04 to 07 named the `plans/` folder by its full path on the owner's PC, which is written here as `<project folder>/plans/`.

A plan is a record of what a cycle was asked to build. It is not updated when a later cycle changes what it built. For what is true now, read the package doc comments (`doc.go` in each package), `docs/features.md` and the code. Where a cycle's review changed a contract of its plan, the plan says so in a note marked "As built" (plans 23 and 28 have one). Plans 36 and 37 were built with changes that their pull requests list under what changed from the plan, #50 one and #51 seven; the paragraph below the table names those that touch a contract.

| Cycle | Plan | Run | Pull request | Merged into `feat/searches` as |
|---|---|---|---|---|
| 1 | `01-server-skeleton.md` | `searches` | #3 | `e0a3fb6` |
| 2 | `02-search-domain-and-spansh.md` | `searches` | #5 | `d5f64d7` |
| 3 | `03-find-stations-tool.md` | `searches` | #6 | `6fb0bd0` |
| 4 | `04-commodity-markets.md` | `searches` | #7 | `717332e` |
| 5 | `05-ships-and-modules.md` | `searches` | #8 | `ea077bb` |
| 6 | `06-bodies.md` | `searches` | #9 | `e64fd4d` |
| 7 | `07-systems.md` | `searches` | #10 | `622af6c` |
| 8 | `08-find-stars.md` | `stars` | #11 | `c5ed3be` |
| 9 | `09-search-filters.md` | `additions` | #13 | `64a3418` |
| 10 | `10-system-distance.md` | `additions` | #15 | `8aae341` |
| 11 | `11-journal-reading.md` | `player-state` | #16 | `79727f8` |
| 12 | `12-commander-core.md` | `player-state` | #17 | `be2dca7` |
| 13 | `13-ship-power-route.md` | `player-state` | #19 | `49aa1b7` |
| 14 | `14-materials-and-cargo.md` | `player-state` | #20 | `77585fc` |
| 15 | `15-engineers.md` | `player-state` | #21 | `184c959` |
| 16 | `16-engineering-plan.md` | `player-state` | #22 | `24798cf` |
| 17 | `17-material-trader.md` | `player-state` | #23 | `004c9bc` |
| 18 | `18-missions-ranks-vouchers.md` | `player-state` | #24 | `3c4aed1` |
| 19 | `19-fleet.md` | `player-state` | #25 | `de373f7` |
| 20 | `20-searches-from-current-system.md` | `player-state` | #26 | `02bae41` |
| 21 | `21-tuning.md` | `tuning` | #27 | `79d56b8` |
| 22 | `22-live-use.md` | `tuning` | #29 | `e57a12c` |
| 23 | `23-live-use-2.md` | `live-use-2` | #30 | `52a2c1c` |
| 24 | `24-blind-test.md` | `blind-test` | #32 | `f03bab6` |
| 25 | `25-refused-names.md` | `refused-names` | #34 | `a21b7b0` |
| 26 | `26-law-and-disorder.md` | `law-and-disorder` | #35 | `c5eac46` |
| 27 | `27-journal-of-4-5.md` | `journal-4-5` | #37 | `cd31fbd` |
| 28 | `28-powerplay-and-politics.md` | `powerplay-politics` | #39 | `f77c76d` |
| 29 | `29-the-power-file.md` | `power-file` | #41 | `a639da5` |
| 30 | `30-small-additions.md` | `requests-30-37` | #43 | `850cdff` |
| 31 | `31-another-ships-loadout.md` | `requests-30-37` | #45 | `1abb246` |
| 32 | `32-system-signals.md` | `requests-30-37` | #46 | `3161a6d` |
| 33 | `33-legal-standing.md` | `requests-30-37` | #47 | `2efc43e` |
| 34 | `34-factions-in-searches.md` | `requests-30-37` | #48 | `dd10a7e` |
| 35 | `35-powerplay-searches.md` | `requests-30-37` | #49 | `5c8117c` |
| 36 | `36-powerplay-and-rare-goods.md` | `requests-30-37` | #50 | `9855f49` |
| 37 | `37-synthesis.md` | `requests-30-37` | #51 | `2e6acd7` |

**Built differently from the plan, in the set of cycles 30 to 37.** Plan 37 asks for a `note` on a source of `internal/gamedata/data/manifest.json`. The manifest's loader refuses a key it does not know, and a source had no such key, so the cycle added an optional `note` to a source in `internal/gamedata/manifest.go`, a file the plan's table of changes does not name. The same plan lists the comment of `envelopeSentences` among the texts that count the tools; cycles 30 to 36 had reworded that comment to count nothing, so it was left as it was. A `Synthesis` line gives its `MaterialsChanged` first and its `Synthesised` second, and the test the plan calls `TestOnlyThreeLookupsDropAnS` is named `TestOtherLookupsDropNoS`. In cycle 36 the hand-built folder `powerplay_cargo` also writes a `Status.json`, so that the answer of its scenario lists no legal state as not known.

The overall designs the cycles were cut from are `docs/plan.md` (cycles 1 to 10) and `docs/plan-milestone-2.md` (cycles 11 to 20). Cycles 21 to 23 came from live use; `docs/feature-requests.md` records what was reported and asked. Cycle 24 came from the blind test of the tool descriptions (`docs/blind-test.md`). Cycle 25 takes back two things plan 24 built, the final `s` and the reading of `FSD` in the searches; `docs/decisions.md`, "A name a list lacks is refused, with the names to choose from", says why. Cycle 26 follows the game's update 4.5.0.0, "Law & Disorder", where Frontier's update notes settle it; `docs/research/law-and-disorder-impact.md` holds the research and `docs/decisions.md`, "The Law & Disorder update: what changes now", the decisions. Cycle 27 follows the journal of the game's build 4.5.0.0, read after the owner's first session in it, and makes the server take a later change of the game more gracefully; `docs/research/verification/law-and-disorder.md`, "Third check", holds what the journal showed and `docs/decisions.md`, "The journal of the new build: what changes", the decisions. Cycle 28 builds the Powerplay requests P1, P2 and P5 of `docs/feature-requests.md`; `docs/research/powerplay-and-reputation.md` holds the research, `docs/research/verification/powerplay-and-reputation.md` its spot-check and `docs/decisions.md`, "Powerplay, the current system's politics and reputation: what is built", the decisions. Cycle 29 corrects how the server reads the game's power file and its other side files, after a bug report from live use, the fourth round of `docs/feature-requests.md`; `docs/decisions.md`, "The power file: no figure, a file the server cannot use, and another ship's file", holds what was found and the decisions. Cycles 30 to 37 are one set of plans, written on 2026-12-11 for every request of `docs/feature-requests.md` that was still open: the rest of the second round, its Powerplay requests P3, P4, P6, P7 and P8, the sentence of F5 of the fourth round, and four display texts found by holding the reader against the community's journal schemas; `docs/decisions.md`, "The plan set from cycle 30: scope, privacy and sources", holds the scope, the order, the privacy rule, what is not planned and the research the plans rest on.
