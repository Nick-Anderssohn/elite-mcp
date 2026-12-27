# elite-mcp

A local MCP server (stdio) that lets Claude answer Elite Dangerous questions: filtered searches through public community APIs, and player state read from the local journal files. Written in Go on the official `github.com/modelcontextprotocol/go-sdk`. It is developed and run on Windows 11.

## Read first

- `docs/status.md`: current state and the ordered next steps.
- `docs/decisions.md`: what the owner has decided. Do not reopen these.
- `docs/research/`: research reports. `docs/research/verification/` holds the spot-check of each one. Read these before researching anything again.

## Commands

Run from the root of the checkout or worktree you are working in.

```sh
go build ./...
go vet ./...
go test ./...
gofmt -l .        # must print nothing
```

All four must pass before work is called done. Do not use `go test -race`: it needs cgo and a C compiler, which this PC does not have.

The live tests call the real Spansh API, read-only, and are skipped without their flag. The last asks the searches that name no system of the built program, on a hand-built journal folder whose player is in Sol, never the real one. The two of the built program, `TestLiveScenarios` and `TestLiveFromCurrentSystem`, each ask Spansh to plot one and the same route, RT1's, which keeps a free service busy for most of a minute: run them one after the other, and no more often than needed. No other test starts a plot:

```sh
go test ./internal/spansh -run '^TestLive' -v -args -live
go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp
go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp-dev.exe
go test ./cmd/elite-mcp -run '^TestLiveFromCurrentSystem$' -v -args -live -exe=bin/elite-mcp-dev.exe
```

The journal checks read the real journal folder of this PC, read-only, and are skipped without their flag. They print counts, ids, durations and the names of checks and fields, and nothing else of the journals but the few exceptions that the doc comment of `internal/livecheck` lists. The first command runs the journal checks, the second the six replays, the third the privacy guard, and the last asks the state tools of the built program, started with its default settings. What each journal check asserts is in that doc comment; what the last asks of the state tools is in that of `internal/scenarios`:

```sh
go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles|RebuyAndAmmunition|ShipLoadouts|Signals|Crimes|Trades|Exobiology|Statistics|FactionReputation|JumpFigures)$' -v -args -journal
go test ./internal/livecheck -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules|Synthesis)$' -v -args -journal
go test ./internal/livecheck -run '^TestGuard$' -v -args -journal
go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp
go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe
```

The cross-check fetches the public sources the tables of `gamedata` are checked against (FDevIDs, coriolis-data, EDSY), read-only, into memory, and is skipped without its flag. It writes nothing into the repository, and fails on any difference the manifest does not list:

```sh
go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network
```

A release is made by its tag. Pushing a tag `v<version>` on `main` runs `.github/workflows/release.yml`, which checks, builds and packs that commit and leaves a draft release with the files; a tag with a hyphen, such as `v0.1.0-rc.1`, makes a prerelease and need not be on `main`. The owner decides when a tag is pushed, and publishes the draft. The workflow cannot run the live tests and the journal checks: before a full release is tagged, the four live tests of the built program in `cmd/elite-mcp` pass on this PC, on a build of the commit to be tagged. To try a bundle locally, run the workflow's own build and pack commands into a folder under `dist/`, which git ignores:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags "-X github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo.Version=0.1.0-test" -o dist/build/elite-mcp.exe ./cmd/elite-mcp
go run ./cmd/pack --program=dist/build/elite-mcp.exe --version=0.1.0-test --out=dist/release
```

When the linked modules change, `TestThirdPartyLicenses` fails, and this writes `THIRD_PARTY_LICENSES.txt` again:

```sh
go test ./cmd/pack -run '^TestThirdPartyLicenses$' -args -update
```

A `guard:` line with `hits` above 0 stops the work for the owner. Do not edit, delete or rewrite anything to clear it.

## Package layout

Each package's rules, contracts and tests are written in its Go package doc comment, in `doc.go`; `go doc -all ./internal/<package>` prints it. Read the doc comment of every package you change, and when a change alters what a package does, update its doc comment in the same change. This file stays a short map: it gains a line for a new package, and never a package's rules.

- `cmd/elite-mcp`: the program. `main` calls `run`, which reads flags, asks `app` for a server and serves it on stdio.
- `cmd/pack`: builds the files of a release from the built program: the bundle for the Claude desktop app with its manifest, the zip, and their checksums.
- `internal/app`: builds the server, wires every dependency into it, and writes the server's instructions.
- `internal/buildinfo`: the program's name and version, the repository's address and the User-Agent.
- `internal/config`: command-line flags, their defaults and validation.
- `internal/toolkit`: the rules every tool shares: schema, annotations, call deadline, panic and error handling, and the per-call log line.
- `internal/search`: the search domain: query and result types, closed vocabularies, every limit and default, validation, the check that results satisfy the query, a route and the record of the plot that is running, typed errors, and the `Source` interface a data source implements.
- `internal/match`: the name matcher: finds a typed name in a list and suggests the closest names.
- `internal/searchtools`: the search tools, `system_distance` and `plan_route`, the edge between `search` and the model.
- `internal/spansh`: the Spansh adapter; implements `search.Source`. Its recorded answers and golden requests are in `internal/spansh/testdata/replay`.
- `internal/spansh/spanshtest`: the replay server that stands in for Spansh in every test. Test support.
- `internal/upstream`: the polite HTTP JSON caller: User-Agent, pacing, timeouts, one retry, a size cap, and a form, sent once.
- `internal/commander`: the player's state domain: the events, `State` and the rules that build the state from them, the `Tracker` that answers every question, and the `Source` interface the journal reader implements.
- `internal/statetools`: the player-state tools, the edge between `commander` and the model.
- `internal/engineering`: the engineering planner's arithmetic, pure functions over plain values.
- `internal/jumprange`: the formula of the game's jump range, both ways, pure functions over plain numbers.
- `internal/gamedata`: the game facts the journal does not state outright: rules in code, and the bundled tables under `internal/gamedata/data/`, whose `manifest.json` says where each column came from.
- `internal/journal`: the adapter for the game's files, the journal and the side files; implements `commander.Source`.
- `internal/journal/journaltest`: builds journal folders by hand, as the game writes them; the one way a test gets a journal folder. Test support.
- `internal/scenarios`: the owner's questions from `docs/acceptance-questions.md` as executable scenarios, with their recorded answers and hand-built journal folders. Test support.
- `internal/mcptest`: connects a test client to the server, in-process or as a child process. Test support.
- `internal/livecheck`: the checks that need the real journal folder of this PC or the network, each behind its flag, and the privacy guard. Test files only; nothing imports it.
- `internal/archtest`: the test that enforces the package boundaries and the no-goroutine rule.

What each package may import is decided by the table in `internal/archtest/rules_test.go`. That table is the source of truth. A new package gets a row; an existing row is not widened to make a failing import pass.

## When the game updates

Look in this order, and follow each before the next:

1. **Frontier's update notes.** They say what the update removed, added and renamed: modules, services, security levels, rules. `docs/research/` holds what earlier updates meant for the server.
2. **`gamedata`'s two lists of kinds of module.** A kind the update removed goes on the removed kinds, `RemovedIn` and `RemovedKinds` in `removed.go`, with the update. A kind it added whose engineering no source settles goes on the kinds of unknown engineering, `EngineeringNotKnown` and `KindsOfUnknownEngineering` in `unknown_engineering.go`, and leaves it when a source settles it. The refusals, the descriptions and the replays' rule follow these lists. Beside them, `SynthesisKindsNotInTable` in `synthesis.go` lists the kinds of synthesis that another source lists recipes for and the synthesis table lacks; a kind leaves it when a source the project may copy from gives its recipes. The table is EDEngineer's alone, and EDEngineer is archived, so a recipe an update adds has no source until the owner allows one.
3. **EDDI, for new rows of the tables.** Its `develop` branch has new module codes and names first; FDevIDs, which the cross-check compares, often comes later. A row read at a later commit than the one `data/manifest.json` pins says so in its column's note, and a name is written as Frontier's notes spell it. The Powerplay goods table is read from EDDI's `DataDefinitions/CommodityDefinition.cs` and holds the codes whose category is `Powerplay`; read the file again at the commit the manifest pins, and keep the game's own spellings of the codes, which can look misspelt. The organic species table is read from EDDI's `DataDefinitions/OrganicSpecies.cs` and keeps no row at EDDI's placeholder value of 50,000: a species an update adds gets its row once EDDI gives it a value. The figures of the tables `frame_shift_drives` and `guardian_fsd_boosters` are read from EDDI's `DataDefinitions/Module.cs`, their codes from `DataDefinitions/ModuleDefinitions.cs`, and a neutron star's factor from `EddiSpanshService/GalaxyPlotter.cs`. Before a new row of either is trusted, its figures are replayed against the game's own range, by the journal check of the jump figures (step 6) on a `Loadout` line with that module and an engineered drive, which it counts in `engineered`: EDDI's class 8 SCO rows were wrong. A line with a stock drive does not by itself test the row, since that drive's optimal mass is worked out from the line's own range.
4. **The sentences of the tools that state the game's rules.** In `statetools`: `legalStateSentences`, the two `legal_state` schema texts of `commander_status` and `ship_cargo`, and `commander.AllLegalStateWords`; `powerplayGoodsSentences` of `ship_cargo`, with the schema texts of `powerplay_good` and `powerplay_total`; `brokersShareSentence`; `unloggedGainSentences` and `materialsRefreshedAtLogin`; `removedKindSentence` and `removedKindsListed`; `unknownEngineeringSentence` and `kindsOfUnknownEngineeringSentence`; the two notes of `synthesis`, `synthesisTimesNote` and `synthesisListNote`, and the sentence of its description on what the list lacks, built from `gamedata.SynthesisKindsNotInTable`; `newerGameSentence`; and the three rules of `gamedata` in `powerplay.go` with the sentences that state them: `PowerplayCycleStart` and `PowerplayCycleLength`, which `powerplayCycleSentence` of `powerplay_status` states; `PowerplayRankMerits` and `PowerplayRankOf`, which `powerplayRankRuleSentence` of `powerplay_status` states, built from the rule; and `ReputationBand` and `ReputationBands`, which `reputationBandsSentence` of `commander_ranks` and the schema text of its `standing` state; with `powerplayLinesListed`, the Powerplay lines that `powerplay_status` says speak of a pledge, `politicsProgressSentences` of `current_system_politics`, the community's reading of the control figures, and the words of its description on the Powerplay states seen; and `commander.AllSignalTypes`, the closed list of signal types, with `signalsWrittenSentence` of `current_system_signals` and the schema text of its `signals_as_of`, which say when the game writes signals; and the four stretches of the description of `fines_and_bounties`, `crimeLinesSentences`, `unconfirmedBountySentence`, `deathNotFollowedSentence` and `notorietySentence`, each read again against Frontier's notes, a newer commit of `jixxed/ed-journal-schemas` than `128c100`, and, once there is one, a journal of the build with a crime line; and the three sentences of `trade_log` that state a rule, `notBoughtSentence`, on a sale of goods the player did not buy, `tradeMarksSentences`, on the three marks of a sale and where stolen goods are sold, and `governmentWordsSentence`, on the game's words for a station's government and a system's security, each read again against Frontier's notes and a journal of the new build with a trade line; and the two sentences of `current_market` that state what is known of an undocumented key of `Market.json`, `meanPriceSentence`, on the game's `MeanPrice`, which says what a check in the game found, that `MeanPrice` matched the galactic average the market screen shows in a check of 2026-12-13, a check made again in the game when an update changes the market screen, and `illegalElsewhereSentence`, on its `IllegalElsewhere`, each read again against Frontier's notes and journal manual and a newer commit of the community's journal schemas than `128c100`, either of which may come to name `IllegalElsewhere` or say what `MeanPrice` is; and the five sentences of `exobiology_log` that state its rules, `samplingSentences`, `mappingSentence`, `saleSentences`, `deathSentence` and `bonusSentence`, each read again against Frontier's notes and a journal of the new build with exobiology lines; and the texts that state the rank rule of `engineering`, `RankRiseRolls`, which are `rankRiseSentences` of `engineering_plan`, its `rank_rise_note` and the `kept_for_plan_note` of `material_trade`, read again with the line `replay rank rises:` of the roll replay (Commands) on a journal of the new build; and `raisesRankSentence` of `engineers`, with the column `how_rank_raised` of the engineers table, read again at a newer commit of EliteDangerousCore than the one `data/manifest.json` pins; and the three texts that name `MercCoins_Current`, a figure Frontier does not document, `mercCoinFigureSentence` of `career_statistics`, the Merc Coin sentence of `engineering_plan` and the schema text of its `merc_coin_total`, each read again against Frontier's journal manual, which may come to document it. In `searchtools`: `servicesAfterTheUpdate`, `blackMarketsAfterTheUpdate` beside it, both also held by the schema text of `services` in the three station searches, `find_stations`, `find_commodity_markets` and `find_ships_and_modules`, and `securityAfterTheUpdate`; `criminalGovernmentSentence` of `find_stations`, with the schema text of `government` in the three station searches, and those of `government` and `faction_government` in `find_systems`, which say that the government the game shows as Criminal is still Anarchy to Spansh and the game's symbol; the schema text of `find_systems`' `pledge_role`, which states what each role is, by the rule of `search.SystemInfo.RoleFor`, and what Frontier's in-game manual, as players quote it, says of the range of acquisition, with the community's figures for it as what Spansh's lists fitted on one day; and the texts of the four Powerplay figures of `find_systems`, the control progress, reinforcement and undermining of a controlled system and the `percent` of an entry of conflict progress, held to `politicsProgressSentences` by `app`'s `TestPowerplayFiguresAreReadAlikeInBothTools`; and the schema text of `allegiance` in the shared station filters, which names the kinds of station Spansh gives no allegiance; and `rareGoodsSentences` of `find_commodity_markets`, whose sentence on what a search to sell a rare good found is dated, and is read again against Spansh; and the texts of `plan_route` that state a rule of the game: `neutronJetSentences`, on what a neutron star's jet does to the next jump and to the ship; `fuelScoopWarning`, which quotes Frontier's update notes of 2 December 2025 on supercharging and a fuel scoop; `oneSourceFuelWarning`, on the ordinary class 8 drives, whose most fuel per jump rests on one source, a warning that goes when a second source confirms the figure; and the schema texts of `guardian_booster_ly`, `neutron_boost_factor` and `fsd_injection_grade`, whose figures `app`'s `TestRouteTextsAgreeWithTheTables` holds to the tables of `gamedata`. Each is checked against the notes and, once there is one, a journal of the new build.
5. **The live tests against Spansh** (Commands). A value Spansh has renamed fails there; in an answer it is a `*search.SourceValueMissingError`, whose text tells the user the server must be updated. `TestLiveSystemLists` holds Spansh's lists of a system's government and primary economy to every name the server maps. It also holds Spansh's list of a system's Powers, `power`, to at most `search.MaxPowers` names of at most `search.MaxPowerNameChars` characters, and to the names of its `controlling_power` list, so a Power the game adds is seen there before a row loses it. It also fails on a value of Spansh's security list the server does not map, which is never sent and decodes as no security, so a level Spansh renames is seen there, and logs, without failing, a raw key of a criminal level that the list no longer holds, which is then no longer sent and can leave the mapping. `TestLiveCoveredLists` logs, for each of the nine lists the warning covers, a system search's allegiance, security, Powerplay state, government and primary economy, a body search's Powerplay state of the body's system and a station search's government, material trader and technology broker, how many values it holds and those the server does not map, and fails only when a list cannot be fetched or read: a search by a covered filter warns in its answer of a value Spansh lists that the server does not map, so a value Spansh adds or renames there is seen in the answer and in that log, and the owner decides its mapping. The live list tests also log a value of the station allegiance, faction government and faction allegiance lists that the server does not map, which gives no warning in an answer. `TestLiveBodyLists` also holds Spansh's list of genera, `genuses`, to the names `find_bodies` maps, and fails on a name the list holds that the server does not map, so a genus Spansh adds, Radicoida among the ones it lacks today, is seen there before the `genera` text's sentence on Radicoida turns false; and `app`'s `TestGeneraAgreeWithSearch` holds `search.AllGenera` to `gamedata`'s genus table, Radicoida excepted by name, so a genus the table gains needs a word of `find_bodies` or an exception. `TestLiveCarrierDockingAccess` fails on a value of Spansh's list of docking accesses, `carrier_docking_access`, that the server does not map, which a fleet carrier's row would show as `unknown` until it is mapped, and also when no carrier of its page has a known access, so a value or a key Spansh adds or renames is seen there. `TestLiveSortableFields` compares each recorded list of the fields Spansh can sort a kind of search by, its sortable fields, those of systems (`/api/systems/sortable_fields`) and of stations (`/api/stations/sortable_fields`), with Spansh's of today: it fails when a field that an order of a search uses is gone, since that order is then refused, and logs a field with a reason in `docs/features.md` that is gone and a new field, which needs an order or a reason there, under "Sort orders of Spansh no search offers". The question RT1, which `TestLiveScenarios` and `TestLiveFromCurrentSystem` ask, shows a change of the form Spansh's route plotter takes or of the answer it gives: a route whose echo is not what was sent is refused as a breach of contract. `TestLiveUnknownPlot` holds its answer to a plot id it never gave, and starts no plot.
6. **The owner's first session in the new build, and the journal checks** (Commands). Only a journal of the new build shows what the game writes now: the symbol check names a game code a table lacks, and a replay turns red on a rule the update changed, or on a kind the update removed that is not yet on the list. The line `live crimes:` of the crime check shows whether the reader took every crime and payment line of the new build whole, `of_checked_build` above 0 saying the folder holds such lines, and its second line names each key of those lines that the check's list does not know. The line `live trades:` of the trade check shows whether the reader took every trade line of the new build whole, and the station's government of every docking, login and carrier jump line that gives one: each figure equals its `raw_` figure. The line `live exobiology:` of the exobiology check shows whether the reader took every `ScanOrganic`, `SellOrganicData` and `SAASignalsFound` line of the new build whole, each figure equal to its `raw_` figure, and `values_differing` above 0 says that a sale of the new build paid a value the species table does not hold. The line `live statistics:` of the statistics check shows whether the reader took every `Statistics` line of the new build whole, each figure equal to its `raw_` figure, and `not_figures` or `outside` above 0 says that the game now writes there a value the tool counts and does not show. The line `live faction reputation:` of the faction reputation check shows whether the reader took the reputation of every faction of the new build's place lines, each figure equal to its `raw_` figure and `current` to `current_agreeing`. The line `live jump figures:` of the jump figures check shows whether the drive and booster tables, the formula of the jump range and the rules for a changed drive still give the game's own range on every `Loadout` line it compares: `engineered_agreeing` equals `engineered`, `stock_agreeing` equals `stock`, and `held_agreeing` and `held_not_known` add up to `held`; `set_aside`, `small_tank`, `booster_off` and `one_source` count the others.
7. **Last, `gamedata.CheckedGameVersion`**, raised to the new version when the rest is done, and not before. Until then every state answer from a journal of a newer update carries `commander.WarnGameNewerThanChecked`.

One more source shows what a new build writes in the journal before the owner's own journals do: the community's journal schemas, `jixxed/ed-journal-schemas` on GitHub (https://github.com/jixxed/ed-journal-schemas), which hold one JSON schema for each kind of journal line and side file. For update 4.5.0.0 they held the new lines within days, written, by their maintainer's own account, from journals of the pre-release build, while Frontier had documented no journal change (`docs/research/law-and-disorder-announced.md`). `docs/research/journal-schema-comparison.md` records how far they can be relied on, measured against every line of the build PC's journals on 2026-12-11, at the commit it names: they were right in every key's name, its place and its JSON type, wrong in two lists of required keys, behind on two removals, and they list no closed set of words. So take a key's name, place and type from them and nothing else; require no key because they do; say in any text a model reads that the reading is the community's and not Frontier's; name the commit whenever something is taken from them, since they change from day to day after an update; and compare a newer commit with the journals again, as that report did, before more is rested on it.

## Shell rules (Windows)

- Run every shell command through the Bash tool (Git Bash). Never use PowerShell or cmd.
- Write paths with forward slashes and a drive letter: `C:/...`. Never use backslashes.
- The Glob and Grep tools return paths with backslashes. Rewrite them with forward slashes before using them in a shell command.
- To run a command in another folder, use `env -C <folder> <command>` or `git -C <folder> ...`. Do not rely on `cd` carrying over between commands.
- A running `.exe` can block removal of its worktree. After starting the server in a test or a check, make sure the process has exited. `rm` and `go build -o` both succeed while the program is still running, so neither proves it has exited. This does: `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"` prints `INFO: No tasks are running which match the specified criteria.`
- `elite-mcp.exe` is the release's program, which the owner has installed in the Claude desktop app, and `elite-mcp-stable.exe` is the owner's copy from before the releases. Either may be running at any time, also during a run. Leave them alone: never stop them, and never build to the path of either unless the owner asks for it. So a build to run or test is named `elite-mcp-dev.exe`, and the checks for a leftover server look for `elite-mcp-dev.exe` and `elite-mcp.test.exe` by exact name.
- Run `go build`, `go test` and fuzzing in the foreground with the Bash tool's timeout set to 600000 ms. They can take minutes here, and the default limit is two minutes. Never run them in the background.

## Engineering standards

The owner reviews plans and designs, not code, and holds them to these:

- Separation of concerns.
- Low coupling, high cohesion.
- Single source of truth.
- DRY, but never at the expense of low coupling or high cohesion.
- Thorough testing and validation.

Plans and designs must spell out module boundaries, which module owns which data, and the test strategy.

## Project rules

- **Inara is out of scope.** Do not call Inara's API and do not scrape the site.
- **`pilotso11/ed-mcp` is a reference only.** Read it to learn how something is done. If any code or fixture is copied from it, credit it and keep its MIT notice.
- **No personal data in the repo.** No commander name, account id, ship name, visited system or real journal line may appear in code, fixtures, docs or commit messages. Build test fixtures by hand or scrub them.
- **An answer shows what the request was matched on.** A tool's answer returns the data that has a strong tie to the request: above all the actual value where the request leaves it open, as behind a minimum, a maximum or a filter that takes any of several values. It does not repeat a value the request already fixes, and it is not filled with data the request has nothing to do with.
- **Never merge into `main`.** The owner merges the standing PR.
- **Never commit `plans/`.** It is git-ignored on purpose. `docs/plans/` holds the plans of the newest finished run, the models for the next; its README keeps a row for every cycle and the commit to read an older plan at.
