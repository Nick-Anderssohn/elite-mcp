# Plans of the finished cycles

This folder holds the per-cycle plan files of the newest finished set of cycles, as their cycles read them: the models the drafters of the next set read for the shape of a plan and for Validation steps that passed a run. The working copies are in the git-ignored `plans/` folder, which is never committed.

**The rule.** When a run finishes, its plans are copied here unchanged and the plans of the set before are deleted. The table below keeps a row for every cycle that has merged, so a plan that is no longer here is read from git: `git show 2ee39ee:docs/plans/<file>` for plans 1 to 37, `git show c7ee77d:docs/plans/<file>` for plans 38 to 41, `git show 494e5b3:docs/plans/<file>` for plans 42 to 44, `git show 5bade35:docs/plans/<file>` for plans 45 to 49, and `git show 3f0c309:docs/plans/<file>` for plans 50 and 51; the change that deletes a later set's plans adds here the commit to read them at. The overall designs of cycles 1 to 10 and 11 to 20, `docs/plan.md` and `docs/plan-milestone-2.md` (which the code's comments call "the milestone 2 plan"), are read the same way at `2ee39ee`. A comment in the code that cites "the plan of cycle N" or "the <name> cycle's plan" means the plan of that row.

A plan is a record of what a cycle was asked to build. It is not updated when a later cycle changes what it built. For what is true now, read the package doc comments (`doc.go` in each package) and the code.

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
| 38 | `38-station-market.md` | `requests-38-41` | #54 | `05b00a8` |
| 39 | `39-more-in-find-stations.md` | `requests-38-41` | #56 | `fbbd992` |
| 40 | `40-trade-log.md` | `requests-38-41` | #57 | `8dbc672` |
| 41 | `41-current-market.md` | `requests-38-41` | #58 | `696636d` |
| 42 | `42-exobiology-data.md` | `requests-42-44` | #60 | `cafff4a` |
| 43 | `43-exobiology-log.md` | `requests-42-44` | #62 | `00da5a3` |
| 44 | `44-genera-in-find-bodies.md` | `requests-42-44` | #63 | `c7ee77d` |
| 45 | `45-shared-station-filters.md` | `requests-45-49` | #69 | `2dbf4c5` |
| 46 | `46-carrier-docking-access.md` | `requests-45-49` | #71 | `879a089` |
| 47 | `47-engineer-rank-rises.md` | `requests-45-49` | #72 | `a45a1f1` |
| 48 | `48-statistics-and-faction-reputation.md` | `requests-45-49` | #73 | `5f8ce3a` |
| 49 | `49-every-filter-spansh-has.md` | `requests-45-49` | #74 | `9bd962b` |
| 50 | `50-ship-jump-figures.md` | `requests-50-51` | #76 | `5f0f73b` |
| 51 | `51-plan-route.md` | `requests-50-51` | #78 | `e037158` |
| 52 | `52-sort-orders-and-find-systems.md` | `requests-52-55` | #80 | `062db79` |
| 53 | `53-station-sorts-and-visits.md` | `requests-52-55` | #82 | `9c4b78f` |
| 54 | `54-body-and-star-sorts.md` | `requests-52-55` | #83 | `b4a0b4e` |
| 55 | `55-what-the-state-answers-left-out.md` | `requests-52-55` | #84 | `aa79af8` |

GitHub shows #78 as closed and not merged: the merge landed, and GitHub's answer to it was an error.

**Built differently from the plan, in the set of cycles 52 to 55.** The run corrected no plan, and no contract changed. Plan 52: three existing tests it does not list name the order of a system query, since `Normalize` fills in the default order. Plan 53: a station page sorted by price has a check of its own, `verifyPriceOrder`, since such a search sends no second key and rows of one price stand in no order of distance; every other order goes through the shared check. Plan 54: the text of a body row's `signals` was reworded, which the plan does not name: a row sorted by its signals can show a `sort_value` above 0 beside no `signals`, when Spansh lists only kinds the server does not know. Plan 55 was built as written; the live check of `EP4` got stricter with it. After the run, commit `0546790` cleared the nine notes its reviews had left, with no change to a tool's text or answer.
