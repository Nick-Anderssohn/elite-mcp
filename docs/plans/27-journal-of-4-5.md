# Cycle 27: Follow the journal of build 4.5.0.0, and take a change of the game more gracefully

**Promote:** yes — every change makes an answer, a text or a check true of the game as it is now, and none leaves a half-built thing a user can reach.

## Goal

The owner played the game's build 4.5.0.0 on 2026-12-10, and its journal was read. This cycle follows what the journal showed, adds the new modules a source now has, and makes four places less brittle against the next change of the game.

1. The two replays that compare the game's lists with what the server held set aside a module of a kind the game removed, and nothing else.
2. Every state answer warns when the journal comes from a newer update of the game than the one the server was checked against.
3. The server no longer reads or shows `Hot`, which the game no longer writes.
4. The module table gains the new modules EDDI has, and no text says that nobody engineers them.
5. Three texts that state the game's rules are corrected: the legal state words, the broker's cut, and the stored ship's `hot`.
6. A value of Spansh's that the adapter maps and Spansh no longer lists gives the model a text that says so.
7. `CLAUDE.md` says where to look when the game updates.

The decisions are in `docs/decisions.md`, "The journal of the new build: what changes" (2026-12-10).

## Read first

- `CLAUDE.md`, whole.
- `docs/decisions.md`, the entry named above, and "The Law & Disorder update: what changes now" before it.
- `docs/research/verification/law-and-disorder.md`, "Third check, the journal of the new build".
- `internal/gamedata/removed.go` and `removed_test.go`: the one list of removed kinds, which this cycle's lists sit beside. `internal/gamedata/groups.go`: `moduleGroups`. `internal/gamedata/modules.go`: `Module` and the rules that read a code. `internal/gamedata/data/modules.tsv` and the `modules` entry of `data/manifest.json`.
- `internal/commander/views.go`: `Meta`, `WarningKind`, `Warning`, `AllLegalStateWords`. `internal/commander/tracker.go`: `ask`, where `Meta` is built, and `held`. `internal/commander/source.go`: `Batch`, `Header`. `internal/commander/state.go`: `isLegacy`.
- `internal/commander/fleet_events.go`, `module_events.go`, `stored_modules.go`, `stored_ships.go`, and `internal/journal/fleet.go`, `modules.go`: every `Hot`.
- `internal/livecheck/replay_stored_modules_test.go` and `replay_test.go`, each with its `…_logic_test.go`; `folder_test.go`: `readFolder`.
- `internal/statetools/envelope.go`: `warningWhy`, `warningParts`; `envelope_test.go`: `warningKinds` and `TestWarningWording`. `internal/statetools/removed.go`, `engineers.go`, `planentries.go`, `engineeringplan.go` (`entryErrorText`, and the text for a kind no engineer works on), `status.go` (`legalStateSentences`), `cargo.go`, `vouchers.go`, `storedships.go`.
- `internal/spansh/spansh.go`: `mappedEach`, `missingValue` and its four callers. `internal/search/errors.go`: `SourceContractError`. `internal/searchtools/errors.go`: `domainError`, `contractText`; `start.go`, for a search from the player's system.

## Builds on

Cycles 1 to 26, merged. Nothing of this cycle is built. Cycle 26 gave `gamedata.RemovedIn` and `RemovedKinds`, the refusal of a removed kind in `statetools`, and `stored_modules` without `hot`.

## What was measured

On 2026-12-10, on the owner's PC and from public sources. The table in `docs/research/verification/law-and-disorder.md` has the detail.

| Fact | Value |
|---|---|
| Game version in the header of the new build's journal files | `4.5.0.0` |
| New kinds of journal line at login, in Outfitting and in the Shipyard | none |
| `Hot` in the new build's `Loadout`, `StoredModules` and `StoredShips` | not written in any |
| A stored Kill Warrant Scanner | gone from the first list of stored modules of the new build; no line names it |
| `TestReplayStoredModules` on the owner's PC today | fails: 1 of 65 lists, `held_and_not_listed=1` |
| The other journal checks, and `TestLiveState` | pass |
| New module codes in EDDI's `develop` branch | `Hpt_ScanJammer`, `Hpt_ManifestScanNeutraliser`, `Hpt_FsdDestabiliserMineLauncher_Fixed_Small`, `_Medium`, `_Large`, `Int_SilentRunning_MkII_Size2_Class3`, and `MediumSmuggler01_Armour_Grade1`, `_Grade2`, `_Grade3`, `_Mirrored`, `_Reactive` |
| The same codes in FDevIDs | none |
| The new modules in Spansh's module list | none |
| A source that says whether an engineer works on the four new kinds | none read |
| Module table today | 177 rows. `gamedata.ModuleByCode` finds none of the six new module codes. It finds the five `mediumsmuggler01_armour_…` codes already, through the generic armour rows, as it finds any ship's plain armour |
| Largest answers, of 45,000 characters | `engineering_plan` 44,160, which leaves 840; `stored_modules` 40,282; `ship_loadout` 39,244. In a reviewer's trial a warning text of 256 characters added 259 characters to each, which put `engineering_plan` at 44,419 |
| The stored-module replay with the rule of contract 1.3, in the same trial, on the owner's PC | passes: `cases=65 matched=65`, `removed_kind=1`; the loadout replay passes with `removed_kind=0` |
| Descriptions, of 4,000 characters | `engineering_plan` 3,400; `engineers` 2,383. With a sentence of about 310 characters each, in the trial: 3,712 and 2,688 |
| Stored journal folders of `internal/scenarios` | every file is of version 4.4.2.1 |

## What changes

| Package | Change |
|---|---|
| `internal/gamedata` | Version order, the checked version, the kinds whose engineering is not known, four groups, four rows of the module table (contracts 1 and 4). |
| `internal/commander` | One warning kind, raised for every view (contract 2). No `Hot` in an event or a held thing (contract 3). The comment on the legal state words (contract 5). |
| `internal/journal` | Reads no `Hot` (contract 3). |
| `internal/journal/journaltest` | Unchanged in what it writes (contract 3.4). |
| `internal/livecheck` | The rule for a removed kind in two replays; no comparison of `Hot` (contracts 1.3 and 3). |
| `internal/statetools` | The warning's words; the refusal and the texts for a kind whose engineering is not known; `stored_ships` without `hot`; the legal state and voucher texts (contracts 2, 3, 4, 5). |
| `internal/search`, `internal/spansh`, `internal/searchtools` | One typed error and its text (contract 6). |
| `internal/app`, `internal/scenarios` | Golden schemas and one golden answer (contract 7). |
| Docs | `CLAUDE.md`, `docs/features.md`, one row of `docs/plan-milestone-2.md` (contract 7). |

No tool is added, removed or renamed. No argument changes. `internal/engineering`, `internal/match`, `internal/upstream`, `internal/toolkit`, `internal/config` and the import rules do not change.

## Contracts

These names are fixed: `gamedata.CheckedGameVersion`, `gamedata.VersionAtLeast`, `gamedata.NewerUpdateThanChecked`, `gamedata.EngineeringNotKnown`, `gamedata.KindsOfUnknownEngineering`, `commander.WarnGameNewerThanChecked`, `search.SourceValueMissingError`, the four group keys of contract 4.1, the count line endings of contract 1.4, and the test names of the acceptance criteria. Everything else is the implementer's.

### 1. Versions, and the replays' rule for a removed kind

1. `gamedata` owns the order of game versions, in one place. `VersionAtLeast(version, least string) bool` compares the dot-separated numbers of two versions from the left, a number left out counting as 0, and is false when either is not such numbers once spaces around it are dropped. `commander.isLegacy` may be rewritten on it or left as it is.
2. `gamedata.CheckedGameVersion` is a constant, `"4.5.0.0"`: the newest version of the game the server's tables and rule texts were checked against. `NewerUpdateThanChecked(version string) bool` is true when the first three numbers of `version` are above the first three of `CheckedGameVersion`, compared from the left, and false for a version that is not numbers. So `4.5.0.1` is not newer, and `4.5.1.0`, `4.6.0.0` and `5.0.0.0` are. <!-- PROTECTED: the owner chose that a hotfix gives no warning -->
3. **The rule.** In the stored-module replay, a module the server held that has no pair in the game's list is set aside, and does not fail its case, when both hold: its kind is one `gamedata.RemovedIn` names, and the journal file that holds the list has a header whose version is at least that kind's update (`VersionAtLeast`). In the loadout replay the same holds for a slot that the loadout held fills with a module of such a kind and the game's loadout leaves empty. A file whose header is not known sets nothing aside. A held module of any other kind with no pair, a removed kind's module that a list of an older build lacks, and a slot the game fills with another module all fail as today. <!-- PROTECTED: the owner chose the strict rule; a kind the game removes before the list has it must turn the replay red -->
4. Each module set aside so is counted in a figure of its own, `removed_kind`, and in no other. The first count line of each replay ends with it: `replay stored modules: cases=%d matched=%d set_aside=%d modules_compared=%d removed_kind=%d` and `replay loadout: cases=%d matched=%d set_aside=%d slots_compared=%d removed_kind=%d`.
5. `commander.State` does not change for this rule: the game's list replaces what was held, as today. No tool drops or marks a removed kind's module on its own.

### 2. The warning that the game is newer

1. `commander.WarnGameNewerThanChecked` is a new `WarningKind`, after `WarnRankRewardNotCounted`. It carries its kind alone: a `Warning` never holds a journal value, and this one does not hold the version read.
2. Every view's `Meta` carries it, once, when the newest journal file the `Tracker` holds has a known header whose version `gamedata.NewerUpdateThanChecked` says is newer. A header not known, a file of the Legacy galaxy and a file of the checked version or an older one give none. `commander` judges it; `statetools` only words it.
3. Its words, in `statetools`, say that the game has been updated since this server was last checked against it, name `gamedata.CheckedGameVersion` from the constant, say that what the server knows of engineers, blueprints, modules and the game's rules may no longer match the game, and say that what the answer read from the journal is as the game wrote it. They do not use the words "out of date": every state description says that a warning that a part may be out of date tells the player how to refresh it, and nothing the player does refreshes this. They are at most 300 characters, and the kind is not in `warningParts`.
4. It reaches no search tool. A search reads a journal file only to find the player's system, and that path does not change.

### 3. `Hot`

1. `internal/journal` decodes no `Hot` key, on any line. `internal/commander` has no `Hot` in an event, in a stored module or ship it holds, or in `StoredModule` or `StoredShip`. This takes back cycle 26's rule that they keep reading it: the journal has since shown that the game writes it nowhere.
2. `stored_ships` shows no `hot`, and no text of it speaks of a ship being hot or wanted.
3. The stored-module replay compares no `Hot`. Its second count line is `code=%d place=%d blueprint=%d grade=%d progress=%d held_and_not_listed=%d listed_and_not_held=%d`.
4. `journaltest` goes on writing `Hot` on every line it writes it on today, with the fields that set it: the builds before 4.5.0.0 wrote the key, and the stored folders of `internal/scenarios` hold it. A test of `internal/journal` shows that a line decodes to the same events with `Hot` true, false and left out. No stored journal folder changes.

### 4. The new modules

1. `moduleGroups` gains four kinds, with these keys and English names: `scanner_scrambler` "Scanner Scrambler", `manifest_scan_neutraliser` "Manifest Scan Neutraliser", `fsd_destabiliser_mine_launcher` "FSD Destabiliser Mine Launcher", `emissions_sink_stabiliser` "Emissions Sink Stabiliser". The names are spelled as Frontier's update notes spell them. <!-- PROTECTED: Frontier's spelling, not EDDI's "Destabilizer" and "Stabilizer" -->
2. `modules.tsv` gains four rows, so that `gamedata.ModuleByCode` finds each of these six codes with the name and group given:

   | Code | Name | Group |
   |---|---|---|
   | `hpt_scanjammer` | Scanner Scrambler | `scanner_scrambler` |
   | `hpt_manifestscanneutraliser` | Manifest Scan Neutraliser | `manifest_scan_neutraliser` |
   | `hpt_fsddestabiliserminelauncher_fixed_small`, `_medium`, `_large` | FSD Destabiliser Mine Launcher | `fsd_destabiliser_mine_launcher` |
   | `int_silentrunning_mkii_size2_class3` | Emissions Sink Stabiliser | `emissions_sink_stabiliser` |

   The class, rating, mount and size of each are what the rules of `modules.go` give from its code, and no rule changes. The one rating the rules would give wrongly is the Emissions Sink Stabiliser's: EDDI gives F for its class 3, which the `letters` column states. The first two codes state no class, so their rows give none. The Copperhead's five armour codes, `mediumsmuggler01_armour_grade1`, `_grade2`, `_grade3`, `_mirrored` and `_reactive`, get no row: the generic armour rows find them today, with the names EDDI gives them, and the table has one row for each kind. The test of criterion 10 holds all eleven codes.
3. The codes and the names come from EDDI's `develop` branch at commit `ddadd25254e907908a722b876c3b17dcdca647b9` of 2026-12-06 (`DataDefinitions/ModuleDefinitions.cs` and `Properties/Modules.resx`). The manifest's `eddi` source keeps its pinned commit, which is older. The notes of the `stem`, `name` and `letters` columns each say that the four rows of update 4.5.0.0 were read at that later commit, and that the counts the note gives are the pinned commit's, without them. The two names of contract 4.1 that EDDI spells with a "z" are written by hand: `hand_written_rows`, a list of keys, names their two stems, and the `name` column's note gives the reason. `NOTICE` already credits EDDI.
4. `gamedata` owns one more list in code, beside the removed kinds: the kinds whose engineering no source read settles, each with the update that added it. Today it is the four kinds of contract 4.1, each with `4.5.0.0`. `EngineeringNotKnown(g ModuleGroup) (update string, ok bool)` reads it, and `KindsOfUnknownEngineering() []ModuleGroup` returns it in order. A kind on it has a row in the module table, no row in the table of who works on what and none in the blueprints table, and is not a removed kind; a test holds all four. A kind leaves the list when a source settles its engineering.
5. No text of the server says that no engineer works on such a kind, or that it cannot be engineered. One helper of `statetools` words the fact: the server's tables hold no engineer and no blueprint for the kind, which the game added in the update named, and the server does not know whether it can be engineered.
   - `engineers` refuses such a kind in `offers` with that sentence, and offers no closest names.
   - A plan entry of such a kind, named by `module_kind` or found by `fitted_module`, is refused by `resolvePlanEntry` with a typed error, before its blueprint is looked up, in `engineering_plan` and in a plan of `material_trade`. The text says to call again without the entry.
   - The descriptions of `engineers` and `engineering_plan` name these kinds from `gamedata`'s list, in one sentence each.
   - `ship_loadout`, `stored_modules` and the searches show a module of such a kind by its name, as any other.
6. The Rapid Plasma Accelerator and the Super Low Emissions Powerplant get no row: no source read has their codes.

### 5. Three texts

1. **The legal state words.** `AllLegalStateWords` keeps its nine words. No text or comment says that the game's documentation lists the nine. The texts that name them, `legalStateSentences` and the two schema texts of `commander_status` and `ship_cargo`, name all nine as today and say that Frontier's journal manual lists the first seven and that `Allied` and `Thargoid` are in the community's documentation of the journal. What they say of `Allied` and `Hostile` having been seen stays. The warning for a word not on the list says that the word is not on the server's list.
2. **The broker's cut.** The description of `unclaimed_vouchers` no longer says that a redemption through a broker pays less, as a thing the player can do now. It says: where a redemption line gives a broker's share, the estimate takes off the amount before the share, so that redemption paid out less than the estimate fell by; the game's update 4.5.0.0 removed Interstellar Factors, which was such a broker; and the server does not know whether a redemption of a later build gives a share. It does not say that Interstellar Factors was the only broker. `commander`'s rule for a share does not change.
3. **`hot` of a stored ship** goes with contract 3.2.

### 6. A value Spansh no longer lists

1. `search.SourceValueMissingError` is a typed error for a value the source's own list no longer holds. It holds the source's name, the source's word for the list, the missing string, and, when the adapter knows it, the domain's value that maps to it, as the caller writes it in an argument. Only two of the four callers have such a value: `mappedEach`, and the check of a module's class, whose value is the class number asked for. The checks of a station's type and of the star type give none: the caller may have named no value that maps to the string. `errors.As` still finds a `*search.SourceContractError` in it, so every test that asks for one passes unchanged.
2. `spansh.missingValue` returns it, from each of its four callers.
3. `searchtools` gives the model one text for it, before the text for any other contract error. It names the argument's value when the error has one and the string Spansh no longer lists, says that Spansh has probably renamed it, that no search was made, that the server must be updated before it can ask for this again, and that the other values are not affected. It does not say that Spansh returned something. A search from the player's system gives the same text, and its log line keeps its rule: no text that can carry the system's name.

### 7. Golden files and docs

1. Exactly six golden schemas of `internal/app/testdata/schemas/` change: `stored_ships.json`, `unclaimed_vouchers.json`, `commander_status.json`, `ship_cargo.json`, `engineers.json` and `engineering_plan.json`. The golden answer `scenarios/SS1.json` loses `hot`. `tool_list.json` and every other golden file are unchanged.
2. `CLAUDE.md`: the package paragraphs say what this cycle changes, and the line on the legal state says whose list the nine words are. It gains a section, "When the game updates", that lists in order where to look: Frontier's update notes; `gamedata`'s removed kinds and kinds of unknown engineering; EDDI for new rows of the tables; the sentences of the tools that state the game's rules, by the name of each constant or function that holds them; the live tests against Spansh; the owner's first session and the journal checks; and last `CheckedGameVersion`, raised when the rest is done.
3. `docs/features.md` says what is built: the warning, `stored_ships` and the replay without `hot`, the new kinds and what the tools say of them, the two corrected texts, the replay's rule, and the text for a value Spansh no longer lists. The row of `docs/plan-milestone-2.md` that says a stored module shows whether it is hot is corrected.

## Rules and traps

- No test, rule or Validation step is weakened to get a pass.
- **The replay must still be able to fail.** Each replay's `Logic` test gains cases that show the rule's edges (criteria 3 and 4). A rule that sets aside every module held and not listed is wrong, and those cases catch it.
- **The largest answer.** Every state answer can carry the new warning, and `TestLargestAnswerFitsBudget` adds every kind of `warningKinds` to its largest answers. `engineering_plan` has 840 characters of room, and a text of 300 characters takes about 303 of them. The warning's text is shortened to fit; no page size, row limit or other warning is cut for it.
- **Descriptions.** `TestDescriptionRules` holds each to 4,000 characters. `engineering_plan` has 600 of room for the sentence of contract 4.5.
- **A kind of unknown engineering is not a removed kind and not an unknown kind.** A word that names one is found by `oneKind` as any kind is. The refusal does not say the game removed it, does not say no kind has that name, and offers no closest names.
- **A word may now name more kinds.** "scanner", "launcher", "manifest", "neutraliser", "stabiliser", "sink" and "mine" each fit one more kind by their words. `FSD`, "fsd booster", "mine launcher" and every kind's own name name what they name today, and no existing test changes for it. A comment, or a line of `CLAUDE.md`, that says `FSD` is a word of the name of Guardian FSD Booster alone is corrected: it is now a word of FSD Destabiliser Mine Launcher too.
- **Tests that fail on purpose**, from a reviewer's trial build, until their expectations follow this plan:
  - `journal`: the test package stops compiling; `TestDecodeTable` and `TestOptionalFieldsMayBeAbsent` hold a `Hot`.
  - `commander`: the test package stops compiling; the helpers `listedAt`, `aspHere` and `type6InTransit`, and `TestStoredModuleList`, `TestStoredModuleLines` and `TestStoredShipList`, hold a `Hot`.
  - `livecheck`: `TestReplayStoredModulesLogic` stops compiling until its cases `wrong_hot` and `engineering_not_known_is_not_compared` no longer read a `WrongHot`, and its `count_line` fails once the line changes.
  - `statetools`: the test package stops compiling; the helpers `largestStoredModules`, `onlyListedStoredModules`, `listedShip`, `largestStoredShips` and `onlyListedStoredShips`, and `TestStoredModulesSayNothingOfHot`, hold a `Hot`. Then these fail: `TestStoredShipsBuildsOutput/here_and_remote`; `TestWarningWording`, for the new kind and for `legal_state_not_listed`; `TestLegalStateTextsNameEveryWord`, `TestLegalStateWarningHoldsNoWord` and `TestLegalStateIsPassedOn/not_listed`; `TestDescriptionRules/unclaimed_vouchers` and `TestUnclaimedVouchersDescriptionSaysItIsAnEstimate/broker_cut`.
  - `app`: `TestToolSchemasMatchGolden` for the six schemas of contract 7.1, and `TestScenarios/SS1`.
  - No test of `gamedata`, `scenarios`, `search`, `spansh`, `searchtools` or `engineering` failed in the trial: the new groups and rows broke none, and the typed error of contract 6 broke none.
- **Tests that must pass unchanged:** every existing test of `internal/gamedata`, `internal/engineering` and `internal/scenarios`, `TestStoredJournalsMatchTheirBuilders` among them; `TestMissingMappedValueStopsSearch` and its four siblings of `internal/spansh`, in what they already assert; `TestEngineersAndARemovedKind` and `TestPlanRefusesARemovedKind`.
- **A test that proves an error is not a contract error must still be able to fail.** The checks of `internal/spansh` that do so with a direct type assertion, `err.(*search.SourceContractError)`, would no longer see the new error, which wraps one. They use `errors.As`.
- **The cross-check.** It takes FDevIDs' rows and looks each up in the table, so a row FDevIDs lacks is not compared. If FDevIDs has since gained one of this cycle's rows and differs from it, settle the row toward the game's own name as Frontier's notes write it, record an accepted difference with the reason where the two still differ, and say so in the pull request. Any other difference is reported, not worked around.
- **The journal checks read a folder the owner is still playing in.** If one fails on something this plan does not cover, such as a module no table holds or a second kind the game removed, report what it printed. Do not widen a rule to pass it.
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- Rows for the Rapid Plasma Accelerator and the Super Low Emissions Powerplant, and the stock power of any new power plant.
- Who works on the new kinds, and their blueprints.
- A warning or a mark on a fitted or stored module of a removed kind. The game's next loadout line or list drops it.
- The warning of contract 2 in a search answer.
- The `Statistics` line, the crime tiers, and a tool for the player's fines and bounties.
- New legal state words. None was seen; one the list lacks is passed on with its warning, as today.
- The tests of `internal/spansh` and `internal/searchtools` that use one vocabulary value as their stock example, and the cases found by their position.
- The spelling of names already in the module table.
- Any new acceptance question. The list keeps its 51.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | Versions are ordered by their numbers, and a text that is not numbers is at least nothing. | `TestVersionAtLeast` (`gamedata`, new) |
| 2 | A hotfix of the checked version is not a newer update; a higher third, second or first number is. | `TestNewerUpdateThanChecked` (`gamedata`, new) with the subtests `hotfix`, `third_number`, `second_number`, `first_number`, `older`, `not_numbers` |
| 3 | The stored-module replay sets aside a removed kind's module that a list of the removing build lacks, counts it in `removed_kind`, fails for another kind, for an older build and for a header not known, and compares no `Hot`. | `TestReplayStoredModulesLogic` with the new cases `hot_is_not_compared`, `removed_kind_is_set_aside`, `removed_kind_in_an_older_build_fails`, `another_kind_not_listed_fails`, `header_not_known_fails`, and `count_line` |
| 4 | The loadout replay does the same for a slot. | `TestReplayLoadoutLogic` with the new cases `removed_kind_is_set_aside`, `removed_kind_in_an_older_build_fails`, `another_kind_emptied_fails`, and a new subtest `count_line` |
| 5 | On the owner's journals every journal check passes, the stored-module replay with a `removed_kind` of 1 or more. | Validation step 16 |
| 6 | A view carries the warning for a newer update, once, and not for a hotfix, the checked version, an older one, a Legacy file or a header not known. | `TestGameNewerThanChecked` (`commander`, new) with the subtests `newer_update`, `hotfix`, `checked_version`, `older`, `legacy`, `header_not_known`, `every_view` |
| 7 | The warning has words within its limit that name the checked version, and every largest answer still fits. | `TestWarningWording`, `TestLargestAnswerFitsBudget` (`statetools`); `TestNewerGameWarningText` (`statetools`, new) |
| 8 | No line's `Hot` changes what is decoded. | `TestHotIsNotRead` (`journal`, new) |
| 9 | `stored_ships` shows no `hot` and says nothing of one. | `TestStoredShipsSayNothingOfHot` (`statetools`, new); Validation step 7 |
| 10 | The eleven codes are found, with their names and groups, and the stabiliser with rating F. | `TestModulesOfUpdate450` (`gamedata`, new) |
| 11 | The four kinds are of unknown engineering, with their update; each has a module row, no row of who works on it and no blueprint, and is not removed; no update named by either list is above the checked version. | `TestKindsOfUnknownEngineering` (`gamedata`, new) with the subtests `the_four_kinds`, `a_kind_with_engineers`, `rows`, `not_removed`, `updates_are_checked` |
| 12 | `engineers` refuses such a kind in `offers` with the sentence, and no text says nobody works on it. | `TestEngineersAndAKindOfUnknownEngineering` (`statetools`, new) |
| 13 | A plan entry of such a kind is refused with the sentence, by kind and by fitted module, in `engineering_plan` and in `material_trade`. | `TestPlanRefusesAKindOfUnknownEngineering` (`statetools`, new) with the subtests `module_kind`, `fitted_module`, `material_trade` |
| 14 | The two descriptions name the kinds from `gamedata`'s list. | `TestTextsNameTheKindsOfUnknownEngineering` (`statetools`, new) |
| 15 | The legal state texts name the nine words, say whose list each part is, and no text says the game's documentation lists the nine. | `TestLegalStateTextsNameEveryWord`, `TestLegalStateTextsSayWhoseList` (`statetools`, the second new) |
| 16 | The voucher description says what contract 5.2 gives it. | `TestVoucherTextOnABrokersShare` (`statetools`, new) |
| 17 | A value Spansh no longer lists is the typed error, with its fields, from each caller, and still a contract error. | `TestMissingValueIsTyped` (`spansh`, new) with the subtests `mapped_value`, `station_type`, `star_type`, `module_class` |
| 18 | The model reads the text of contract 6.3, with and without a domain value, and from the player's system. | `TestValueMissingText` (`searchtools`, new) with the subtests `with_value`, `without_value`, `from_the_players_system` |
| 19 | The golden files are the ones contract 7.1 names. | Validation step 11 |
| 20 | The built program answers the state questions on the owner's journals and the searches from the real Spansh. | Validation steps 14 and 15 |
| 21 | The docs say what is built. | Validation step 21 |

A suggested split into parts, as a hint only: (a) `gamedata`: the version order, the checked version, the kinds of unknown engineering, the groups and the rows; (b) `journal`, `commander` and `livecheck`: `Hot`, the warning kind, the replays' rule; (c) `statetools`: the warning's words, the refusals and the texts; (d) `search`, `spansh` and `searchtools`: the typed error and its text; (e) the golden files of `app`, the sample answers of `scenarios`, and the docs. Part (b) needs (a)'s names, and (c) needs (a)'s and (b)'s. Part (d) shares no file with the others. Part (b) is where care is needed: `Hot` runs through four packages and their tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 and 14 call the real Spansh API, read-only. Step 18 fetches FDevIDs, coriolis-data and EDSY, read-only, into memory.
- Steps 15, 16 and 17 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- On the base branch, before this cycle's change, `TestReplayStoredModules` fails on this PC with `held_and_not_listed=1`. That is the failure this cycle's rule is for. Every other step of the journal passes there.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real journals prints counts and the names of checks and fields only, and a symbol check a game code its table lacks. If one fails, report what it printed. Do not copy any other value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- Step 19 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/engineering internal/match internal/upstream internal/toolkit internal/config internal/archtest/rules_test.go internal/scenarios/testdata/journals internal/app/testdata/tool_list.json docs/acceptance-questions.md`. It exits 0 and prints nothing.
7. Run `grep -rnE "\.Hot\b|\bHot +(\*?bool|Opt|field)" internal/commander internal/statetools --include=*.go`. It prints nothing (`grep` exits 1 when it prints nothing, which is expected). Then run `grep -c '"hot"' internal/app/testdata/schemas/stored_ships.json internal/app/testdata/scenarios/SS1.json`. Each line it prints ends in `:0` (`grep -c` exits 1 when every count is 0, which is expected). Then run `grep -n "Hot" internal/journal/fleet.go internal/journal/modules.go`. It prints nothing, or only comment lines.
8. Run `go test ./internal/gamedata -count=1 -v -run '^(TestVersionAtLeast|TestNewerUpdateThanChecked|TestModulesOfUpdate450|TestKindsOfUnknownEngineering|TestRemovedKinds|TestTableIntegrity|TestEngineerOffers|TestFindModuleGroups|TestModuleGroupNamed)$'`. The output has a `--- PASS:` line for each of the nine tests and for every subtest named in criteria 2 and 11. There is no `--- FAIL` line.
9. Run `go test ./internal/journal ./internal/commander ./internal/livecheck -count=1 -v -run '^(TestHotIsNotRead|TestGameNewerThanChecked|TestReplayStoredModulesLogic|TestReplayLoadoutLogic|TestLegalStateWords)$'`. The output has a `--- PASS:` line for each of the five tests and for every case and subtest named in criteria 3, 4 and 6. There is no `--- FAIL` line.
10. Run `go test ./internal/statetools -count=1 -v -run '^(TestWarningWording|TestNewerGameWarningText|TestLargestAnswerFitsBudget|TestDescriptionRules|TestStoredShipsSayNothingOfHot|TestStoredModulesSayNothingOfHot|TestEngineersAndAKindOfUnknownEngineering|TestPlanRefusesAKindOfUnknownEngineering|TestTextsNameTheKindsOfUnknownEngineering|TestEngineersAndARemovedKind|TestPlanRefusesARemovedKind|TestLegalStateTextsNameEveryWord|TestLegalStateTextsSayWhoseList|TestVoucherTextOnABrokersShare)$'`. The output has a `--- PASS:` line for each of the fourteen tests and for every subtest named in criterion 13. There is no `--- FAIL` line. Record in the results the lines `largest answer:` of `TestLargestAnswerFitsBudget`.
11. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestInstructionsRules|TestChecks|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the eight tests, and no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/`. It prints exactly six lines, each starting with `M`, and they name `commander_status.json`, `engineering_plan.json`, `engineers.json`, `ship_cargo.json`, `stored_ships.json` and `unclaimed_vouchers.json`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly one line, `M` and `SS1.json`.
12. Run `go test ./internal/search ./internal/spansh ./internal/searchtools -count=1 -v -run '^(TestMissingValueIsTyped|TestMissingMappedValueStopsSearch|TestMissingSystemMappedValueStopsSearch|TestMissingBodyMappedValueStopsSearch|TestMissingStarMappedValueStopsSearch|TestUnknownClassOrRatingStopsSearch|TestValueMissingText|TestErrorWording|TestDescriptionRules|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the ten tests and for every subtest named in criteria 17 and 18. There is no `--- FAIL` line. Then run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more.
13. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`. It calls the real Spansh API. The output has a `--- PASS:` line for `TestLiveValueLists`, `TestLiveSystemLists`, `TestLiveStationSearches` and `TestLiveSystemSearches`, no `--- FAIL` line and no `--- SKIP` line, and its package line starts with `ok`. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, and for the three other tests named. There is no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveScenarios|TestLiveFromCurrentSystem|TestLiveRefusedNames)$' -v -args -live -exe=bin/elite-mcp.exe`. It calls the real Spansh API through the built program. The output has a `--- PASS:` line for each of the three tests, no `--- SKIP` line and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed. A call that fails once with the words "could not be reached, or is limiting requests" may be run again once.
15. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the eleven tests, no `--- SKIP` line and no `--- FAIL` line. Then run `go test ./internal/livecheck -count=1 -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules)$' -v -args -journal`. The output has a `--- PASS:` line for each of the five tests, no `--- SKIP` line and no `--- FAIL` line; the line that starts `replay stored modules:` has `matched=` followed by the number that follows `cases=`, and ends with `removed_kind=` and a number of 1 or more; the line that starts `replay loadout:` ends with `removed_kind=` and a number. Record both lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
18. Run `go test ./internal/livecheck -count=1 -run '^TestCrossCheck$' -v -args -network`. It fetches FDevIDs, coriolis-data and EDSY. The output has a `--- PASS:` line for `TestCrossCheck` and for each of its subtests, and no `--- SKIP` line. If a source cannot be reached, this step could not run; it has not failed. If it fails on a row this cycle added, see "Rules and traps".
19. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
20. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
21. Run `grep -c "^## When the game updates" CLAUDE.md`. It prints `1`. Then run `grep -c "CheckedGameVersion" CLAUDE.md`, `grep -c "EngineeringNotKnown" CLAUDE.md` and `grep -c "SourceValueMissingError" CLAUDE.md`. Each prints `1` or more. Then run `grep -c "nine words the game's documentation lists" CLAUDE.md`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -c "documentation lists nine words" docs/features.md`. It prints `0`. Then run `grep -c "Scanner Scrambler" docs/features.md`, and `grep -c "removed_kind" docs/features.md`. Each prints `1` or more. Then run `grep -c "whether it is hot" docs/plan-milestone-2.md`. It prints `0`. Every `grep -c` of this step that prints `0` exits 1, which is expected.
