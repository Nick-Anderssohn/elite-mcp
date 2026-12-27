# Status and resume notes

Read this first when picking the project back up. The owner's decisions are in `docs/decisions.md`; research is in `docs/research/`, its spot-checks in `docs/research/verification/`. What is true of the code now is in the package doc comments, `docs/features.md` and the code. The plans of the finished cycles are in `docs/plans/`, whose `README.md` lists each cycle's run, pull request and merge commit.

Slimmed on 2026-12-13: the history of runs, rebuilds and reviews was dropped. Git keeps it: `git show 2ee39ee:docs/status.md`.

**Last updated:** 2026-12-26.

## Current state

**The server** offers 32 tools, listed with what each does in `docs/tools.md`:

- Searches, from Spansh (9): `find_stations`, `find_commodity_markets`, `station_market`, `find_ships_and_modules`, `find_bodies`, `find_systems`, `system_factions`, `find_stars`, `system_distance`.
- Player state, from the journal files on this PC (23): `commander_status`, `ship_loadout`, `plotted_route`, `materials`, `ship_cargo`, `current_market`, `engineers`, `engineering_plan`, `material_trade`, `synthesis`, `missions`, `commander_ranks`, `career_statistics`, `faction_reputation`, `unclaimed_vouchers`, `fines_and_bounties`, `trade_log`, `exobiology_log`, `stored_ships`, `stored_modules`, `powerplay_status`, `current_system_politics`, `current_system_signals`.

Its tables and rule texts were last checked against the game's version 4.5.0.0 (`gamedata.CheckedGameVersion`). Its instructions are an overview by area, not a list of tools: 2,537 characters, of the 4,089 they may have (`maxInstructionsChars` 4,090). The answer budget is 70,000 characters.

**Built so far:** cycles 1 to 49, all in `main`. The latest run was `requests-45-49`, finished on 2026-12-26 without a stop: the same station filters in the three station searches, who may dock at a fleet carrier, engineer rank rises in `engineering_plan`, the tools `career_statistics` and `faction_reputation`, and an argument for every row field Spansh can filter on. What was built differently from its plans is in `docs/plans/README.md`.

On 2026-12-14 `commander_status` gained a warning, made in the session without a cycle: once the game has closed, `Status.json` holds no balance, and the credits are the last login's, with no journal line since applied to them. The answer now says they may be out of date (`commander.WarnCreditsFromLogin`). Adding the lines up is not built (`docs/features.md`).

On 2026-12-17 `record_cleaner` was mapped to Spansh's new name for the service, `Record Cleaner`. Spansh had listed it as `UnderworldContact`, the game's symbol, and after the rename every search for it was refused. It was the only mapped value Spansh's lists no longer held.

**The v0.1 release** is out: `v0.1.0`, on `main` at `f351c74`, was published on 2026-12-23 (https://github.com/Nick-Anderssohn/elite-mcp/releases/tag/v0.1.0). `cmd/pack` makes the release files, `.github/workflows/release.yml` builds them from a pushed tag into a draft release, and `README.md` says how to install them (`docs/decisions.md`, "The open-source release"). The repository is public. Release immutability is on, so the files and the tag of a published release cannot change, and a fix is a new version. Checked after publishing: the README's three download links work without signing in, and the files match their checksums. The bundle, installed in the Claude desktop app over the rehearsal's `v0.1.0-rc.1`, was offered as an update, left one copy at 0.1.0, and answers in the app's Code tab. No app but Claude's has been tested.

**The v0.2 release** is out: `v0.2.0`, on `main` at `494e5b3`, was tagged and published on 2026-12-26 (https://github.com/Nick-Anderssohn/elite-mcp/releases/tag/v0.2.0) and holds cycles 45 to 49. The four live tests of the built program passed on that commit before it was tagged.

**Branches:**

- `main` is at `9c4bf05`, the merge of PR #75. `v0.2.0` is built from `494e5b3`, the merge of PR #70.
- `feat/searches` was fast-forwarded to `9c4bf05`. Every run merges its cycles into it; after the owner merges the standing PR, it is fast-forwarded to the merge commit.
- No standing PR of a run is open; the next run's first stable point opens one from `feat/searches-main`, which the owner merges with a merge commit. The cycle branches of every run are still on GitHub.

## Next steps, in order

1. Minor points the run's reviews left open: the largest `exobiology_log` answer is 68,901 characters of the 70,000 budget, and the 100-character cap on a body name does not bound it once JSON-encoded; the server instructions do not mention `find_bodies`' genus filter; `do_first` of `engineering_plan` cannot tell two entries apart that were given the same label; and the list "When the game updates" in `CLAUDE.md` does not name the schema text that states the engineer rank rule's figure.
2. `plan_route`, a route plotter through Spansh, with or without neutron star boosts, is planned as cycles 50 and 51 (`docs/decisions.md`, "The route plotter, `plan_route`"). They run on the owner's word.
3. Choose what to build after it. `docs/features.md` holds candidates, such as the data of the game's files that no tool reads yet.
