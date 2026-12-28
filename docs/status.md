# Status and resume notes

Read this first when picking the project back up. The owner's decisions are in `docs/decisions.md`; research is in `docs/research/`, its spot-checks in `docs/research/verification/`. What is true of the code now is in the package doc comments, `docs/features.md` and the code. The plans of the finished cycles are in `docs/plans/`, whose `README.md` lists each cycle's run, pull request and merge commit.

Slimmed on 2026-12-13: the history of runs, rebuilds and reviews was dropped. Git keeps it: `git show 2ee39ee:docs/status.md`.

**Last updated:** 2026-12-27.

## Current state

**The server** offers 33 tools, listed with what each does in `docs/tools.md`:

- Searches, from Spansh (10): `find_stations`, `find_commodity_markets`, `station_market`, `find_ships_and_modules`, `find_bodies`, `find_systems`, `system_factions`, `find_stars`, `system_distance`, `plan_route`.
- Player state, from the journal files on this PC (23): `commander_status`, `ship_loadout`, `plotted_route`, `materials`, `ship_cargo`, `current_market`, `engineers`, `engineering_plan`, `material_trade`, `synthesis`, `missions`, `commander_ranks`, `career_statistics`, `faction_reputation`, `unclaimed_vouchers`, `fines_and_bounties`, `trade_log`, `exobiology_log`, `stored_ships`, `stored_modules`, `powerplay_status`, `current_system_politics`, `current_system_signals`.

Its tables and rule texts were last checked against the game's version 4.5.0.0 (`gamedata.CheckedGameVersion`). Its instructions are an overview by area, not a list of tools: 2,949 characters, of the 4,089 they may have (`maxInstructionsChars` 4,090). The answer budget is 70,000 characters.

**Built so far:** cycles 1 to 55, all in `main`. The latest run was `requests-52-55`, finished on 2026-12-27 without a stop: every sort order Spansh supports in the six `find_` searches, each row with the value it was sorted by; filters on the visits to a station; and the nine places where an answer did not show what the request was matched on, found by a review of all 33 tools. What was built differently from its plans is in `docs/plans/README.md`.

On 2026-12-14 `commander_status` gained a warning, made in the session without a cycle: once the game has closed, `Status.json` holds no balance, and the credits are the last login's, with no journal line since applied to them. The answer now says they may be out of date (`commander.WarnCreditsFromLogin`). Adding the lines up is not built (`docs/features.md`).

On 2026-12-17 `record_cleaner` was mapped to Spansh's new name for the service, `Record Cleaner`. Spansh had listed it as `UnderworldContact`, the game's symbol, and after the rename every search for it was refused. It was the only mapped value Spansh's lists no longer held.

**The v0.1 release** is out: `v0.1.0`, on `main` at `f351c74`, was published on 2026-12-23 (https://github.com/Nick-Anderssohn/elite-mcp/releases/tag/v0.1.0). `cmd/pack` makes the release files, `.github/workflows/release.yml` builds them from a pushed tag into a draft release, and `README.md` says how to install them (`docs/decisions.md`, "The open-source release"). The repository is public. Release immutability is on, so the files and the tag of a published release cannot change, and a fix is a new version. Checked after publishing: the README's three download links work without signing in, and the files match their checksums. The bundle, installed in the Claude desktop app over the rehearsal's `v0.1.0-rc.1`, was offered as an update, left one copy at 0.1.0, and answers in the app's Code tab. No app but Claude's has been tested.

**The v0.2 release** is out: `v0.2.0`, on `main` at `494e5b3`, was tagged and published on 2026-12-26 (https://github.com/Nick-Anderssohn/elite-mcp/releases/tag/v0.2.0) and holds cycles 45 to 49. The four live tests of the built program passed on that commit before it was tagged.

**The v0.3 release** is out: `v0.3.0`, on `main` at `5bade35`, was tagged and published on 2026-12-26 (https://github.com/Nick-Anderssohn/elite-mcp/releases/tag/v0.3.0) and holds cycles 50 and 51. The four live tests of the built program passed on that commit before it was tagged. The owner tried the draft in the Claude desktop app before publishing it:

- A model that was given only a player's request for a route asked about neutron stars first, and plotted nothing.
- A second route was refused while the first was being plotted, both before Spansh had given the first an id and after.
- The MAX range and the cargo were those of outfitting. Outfitting's current range came out 0.02 ly lower than `full_tank_jump_range_ly`, because it counts the reserve tank as mass. A jump does not: of 321 jumps in the owner's journals, 317 leave a whole number of tonnes for the cargo when the reserve is left out, and 4 when it is counted.
- Two jumps of a route, the second after a refuel stop, used the fuel the answer said, to the hundredth of a tonne.
- Not tried in the game: a route asked for right after an engineering roll, before the game writes a new loadout. The journal check `TestLiveJumpFigures` covers the figures on past rolls.

**The v0.4 release** is out: `v0.4.0`, on `main` at `3f0c309`, was tagged and published on 2026-12-27 (https://github.com/Nick-Anderssohn/elite-mcp/releases/tag/v0.4.0) and holds cycles 52 to 55. Of the four live tests of the built program, three passed on that commit before it was tagged. `TestLiveScenarios` failed on two of its questions, M4 and M9, both on the rare goods around Lave: the stations there listed none of their own rare goods that day, on fresh market data, and why is not known. Neither the server nor the search was at fault: without a distance limit it found 88 stations with rare goods of their own, and the owner had the tag pushed on that. Two hours later M4 found one station near Lave with a rare good of its own, on market data from about the time of the failed test.

**The v0.4.1 release** is out, and is the latest: `v0.4.1`, on `main` at `0664d9a`, was tagged and published on 2026-12-27 (https://github.com/Nick-Anderssohn/elite-mcp/releases/tag/v0.4.1). It changes texts alone: a rare goods search that finds nothing says that a home station is not found while its market does not list the good, and the text of `rare_goods` says so too. M4 and M9 now take an empty answer as right. The four live tests of the built program passed on that commit before it was tagged. The owner installed the draft before publishing it, and the installed server gave the new text, a sorted search in order and the player's state.

**Branches:**

- `main` is the only branch that lasts. `v0.4.1` is built from `0664d9a` on it.
- `feat/searches`, which every run up to cycle 55 merged its cycles into, was deleted on 2026-12-28, with `feat/searches-main` and the branches of all 55 cycles. All of their work is in `main`, and each cycle's own commits can still be read in its pull request (`docs/plans/README.md`).
- The next run makes a branch of its own from `main`, named for what it builds, `feat/<run-slug>`. Its first stable point opens a standing pull request from `feat/<run-slug>-main`, which the owner merges with a merge commit.

## Next steps, in order

1. Minor points the run's reviews left open: the largest `exobiology_log` answer is 69,349 characters of the 70,000 budget, and the 100-character cap on a body name does not bound it once JSON-encoded; the server instructions do not mention `find_bodies`' genus filter; `do_first` of `engineering_plan` cannot tell two entries apart that were given the same label; and the list "When the game updates" in `CLAUDE.md` does not name the schema text that states the engineer rank rule's figure.
2. Choose what to build next. `docs/features.md` holds candidates, such as the data of the game's files that no tool reads yet.
