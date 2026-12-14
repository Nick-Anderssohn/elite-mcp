# Plans of the finished cycles

This folder holds the per-cycle plan files of the newest finished set of cycles, as their cycles read them: the models the drafters of the next set read for the shape of a plan and for Validation steps that passed a run. The working copies are in the git-ignored `plans/` folder, which is never committed.

**The rule.** When a run finishes, its plans are copied here unchanged and the plans of the set before are deleted. The table below keeps a row for every cycle that has merged, so a plan that is no longer here is read from git: `git show 2ee39ee:docs/plans/<file>` for plans 1 to 37; the change that deletes a later set's plans adds here the commit to read them at. The overall designs of cycles 1 to 10 and 11 to 20, `docs/plan.md` and `docs/plan-milestone-2.md` (which the code's comments call "the milestone 2 plan"), are read the same way at `2ee39ee`. A comment in the code that cites "the plan of cycle N" or "the <name> cycle's plan" means the plan of that row.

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

**Built differently from the plan, in the set of cycles 38 to 41.** Plan 38 measured a list of 11 prohibited goods on Spansh's row of Daedalus. On the day the cycle recorded its answers, neither Daedalus nor Abraham Lincoln had such a list, so the scenarios `MK1` and `MK2` hold none, and the decoding of the list is tested on rows written in the tests and on fuzz seeds; the first recorded answer that holds one came with plan 39. The same cycle took out of `README.md` that every search takes `reference_system_only`, since `station_market` does not. Plan 39 widens on purpose the rule of which station queries read a row's prohibited goods, `search.StationQuery.ReadsProhibitedCommodities`, to a query with a prohibited commodity. Plan 38's test `TestDecodeWholeMarket/read_only_when_asked` and four of its comments still held the old scope, and plan 39, written before them, could not name them, so the cycle made them follow the new rule; the test checks no less than before. Plan 39 also has the service ask the source nothing when the window of `updated_after` holds no whole second; the service still resolves the call's names first, so an unknown name is still refused, and then sends no search. Plan 40 was built as written: its pull request lists only choices the plan left open. Its row of `docs/features.md` said that the current market file, `Market.json`, is not built, which was true when it merged. Plan 41's changes to that file, written before that row existed, did not touch the clause, so the cycle replaced it with a pointer to `current_market`. In cycle 41 a blank `Category` in `Market.json` is taken as not given, so that no empty code reaches `commander`; the schema text of `not_traded` says the commodities have neither a stock nor a demand above 0, so that it stays true when the file leaves a figure out; and `page` is in every answer, as in `current_system_signals`.
