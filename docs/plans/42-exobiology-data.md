# Exobiology data: the species and genus tables, three journal lines and the ledger

**Promote:** yes — it adds no tool and no text a model reads: two tables in `gamedata`, three decoders and one key of `ApproachBody` in `journal`, a ledger and a `Tracker` question in `commander` that no tool asks yet, and a journal check. Nothing half-built reaches a user, and no stored format changes.

## Goal

The owner asked for an exobiology log (`docs/feature-requests.md`, "Sixth round: exobiology", requests 1 and 2, and its addendum, requests 3 and 4), with an estimate of what unsold data is worth (`docs/decisions.md`, "2026-12-13 — The plan set from cycle 42: exobiology", points 1 to 3, 6, 8 and 10). This plan builds the data; a later plan words it as a tool.

1. `gamedata` holds two new tables copied from EDDI: the base value of each organic species Vista Genomics buys (118 rows) with its genus and whether it is in doubt, and the English name of each genus (22 rows), each credited in `data/manifest.json` and `NOTICE`.
2. `journal` decodes `ScanOrganic`, `SellOrganicData` and `SAASignalsFound`, and reads the `BodyID` of `ApproachBody`.
3. `commander` keeps an exobiology ledger for each commander across the look-back, keeps body and system names as game facts, and answers `Tracker.Exobiology` with a view a tool can word without adding anything up.
4. A journal check, `TestLiveExobiology`, counts the three lines raw and through the reader on the owner's journals and compares the values of the owner's sales with the table.

## Background

- **The lines are few and documented** (`docs/research/exobiology.md`, sections 1.2 and 1.3). Frontier's journal manual v38 gives `ScanOrganic` (§12.22), `SellOrganicData` (§12.24) and `SAASignalsFound` (§6.15) with examples; `ScanOrganic`'s `Body` is the body's id, an integer. A sale line names no body and no system (3.3).
- **Three samples make a species.** The first writes `Log`, the second and third `Sample`, and `Analyse` follows the third, usually within 5 seconds but in some cases minutes later, after an `Embark`, a `Liftoff` or a jump (3.1). Logging another species drops the unfinished one, and no line marks the drop; logging the same species again restarts it.
- **A death loses unsold data**: Frontier's guide says so for a lost ship, players for a death on foot or in an SRV (3.2). A respawn with no death before it is not known to lose anything. The owner decided that a death clears all unsold exobiology data, and that a sale is matched to the oldest unsold analysis of its species (decisions 2 and 3).
- **`SAASignalsFound` repeats** at login and at other moments, so it is not "mapped now"; on the build PC 18 of its lines had an empty genus list (rings, or no life). The genera of a body are those of the last such line for it (1.3).
- **A body is its system's address and its body id.** `ApproachBody` and `SAASignalsFound` named every body sampled on the build PC (section 2, and "What was measured").
- **The value table is EDDI's.** EDDI's `DataDefinitions/OrganicSpecies.cs` at the commit `data/manifest.json` pins holds 151 rows, 33 of them at a placeholder of 50,000 that is no value (space organisms, the Thargoid barnacle). Real sale lines confirm 81 of the other 118 (4.1). Four rows are disputed between sources; each keeps EDDI's value and is marked in doubt, Radicoida Unica by the owner's decision 10. A variant does not change the value (4.1).
- **Genus names.** The game writes a genus's English name in `Genus_Localised`; EDDI's `OrganicGenus.resx` matches it for 19 genera but writes `Brain Tree` where the game writes `Brain Trees`. For the three Horizons genera (`sphere`, `tubers`, `vents`) the game's text was not seen (4.2).

## Read first

- `CLAUDE.md`, whole (a short map), "Commands" and "When the game updates" closely.
- The doc comments, word for word: `internal/gamedata/doc.go`, `internal/journal/doc.go`, `internal/journal/journaltest/doc.go`, `internal/commander/doc.go`, `internal/livecheck/doc.go`.
- `docs/research/exobiology.md`, whole, and its spot-check `docs/research/verification/exobiology.md`. `docs/decisions.md`, "2026-12-13 — The plan set from cycle 42: exobiology", and "The reference tables: seven decisions" (2026-12-05, decision 1 and the rule for disputed values).
- `internal/gamedata/table.go` (the pattern of a table, `tableDefs`, `readTable`, `lazy`), `manifest.go`, `powerplay_goods.go` (a table copied from EDDI), `materials.go` (an `unsure` column that holds the reason), `gamedata.go` (`Normalize`). Tests: `table_test.go` (`TestMain`, `TestTablesLoadOnce`, `TestTableIntegrity` and its checks map, `TestManifestNamesOnlyAllowedSourcesForCopies`, `TestLoadersRejectBadFiles`), `powerplay_goods_test.go`, `materials_test.go` (`TestUnsureMaterialsAreMarked`).
- `internal/journal/decode.go` (the table and its comment), `trades.go` (the model of a decoder file), `events.go` (`decodeApproachBody`, `system`), `lines.go` (`field`, `required`, `loosely`, `text`, `displayText` and its comment). Tests: `decode_test.go` (`TestDecodeTable`, `requiredKeys`, `TestOptionalFieldsMayBeAbsent`, `TestOnlyKnownEventsAreDecoded`, `TestEveryBuilderWritesALineItsDecoderReads`, `FuzzDecodeLine`), `trades_test.go`.
- `internal/journal/journaltest/events.go` (the defaults, `ApproachBody`, `LeaveBody`, `bodyKeys`, `Every`), `trades.go` (the model of a builder file), `lines.go` (`build`, `KeyValue`, `orAny`, `Empty`), `politics_test.go` (`TestNewFieldsAtZeroWriteTheLineOfBefore`), `trades_test.go`.
- `internal/commander/events.go` (`Opt`, the id types, `BodyApproached`), `trade_events.go`, `state.go` (the first comment, `State`, `NewState`, `commanderState`, `Apply`, `login`, `walkStoppedAtLookBack`), `storage.go` (`nameStations`, a game fact kept for no commander), `trades.go` (a ledger per commander, `State.Trades`, `foldCommodity`, `addHeld`), `crimes.go` (`CrimeCountsFromReason`), `needs.go` (`needWholeLookBack`, `tradesNeeds`), `tracker.go` (`ask`, `question`, `Trades`, `LoadoutOfShip`, a question with an argument), `views.go` (`Meta`, `Known`, `TradesView`).
- In `commander`'s tests: `helpers_test.go` (`fakeSource`, `session`, `jumped`, `locatedIn`, which give every system the address 0), `trades_test.go` (`TestTradesNeedTheWholeLookBack`), `game_version_test.go` (`views`, `TestGameNewerThanChecked`), `tracker_test.go` (`TestNoViewHoldsTheAccountID`), `source_test.go` (`TestEveryEventCarriesItsTime`), `market_test.go` (`TestMarketFileIsReadByTheMarketQuestionAlone`).
- `internal/livecheck/trades_test.go` and `trades_logic_test.go` (the model of the new check), `folder_test.go` (`readFolder`, `rawJournals`, `rawEvents`), `politics_test.go` (`readerReads`), `signals_test.go` (`holdsRawText`), `crimes_test.go` (`given`), `flags_test.go`, `doc.go`.
- `NOTICE`.

## Builds on

Written against `feat/searches` at `2ee39ee`, which holds cycles 1 to 41 (the last four: `station_market`, more filters in `find_stations`, `trade_log`, `current_market`), the fix that gives no age for a Spansh time more than five minutes in the future (`7d85209`), and docs. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

This is the first plan of its run. It uses nothing another plan of the run makes. Two later plans of the run use what it makes; "What must hold", section 0, lists each thing and the need it serves.

## What was measured

On 2026-12-13, read-only, by throwaway scripts that printed counts, key names, booleans and the game's closed words only.

| Fact | Value |
|---|---|
| The journal folder of the build PC | 45 journal files, one commander. |
| `ScanOrganic` | 78 lines: `ScanType` `Log` 21, `Sample` 38, `Analyse` 19, no other word. Every line holds `ScanType`, `Genus`, `Genus_Localised`, `Species`, `Species_Localised`, `Variant`, `Variant_Localised`, `SystemAddress`, `Body` and `WasLogged`; `Body` is an integer on all 78. Every species is in the table; every genus symbol reduces to a key of the genus table. |
| `SellOrganicData` | 7 lines, keys `MarketID` and `BioData`; 19 items, each with `Genus`, `Genus_Localised`, `Species`, `Species_Localised`, `Variant`, `Variant_Localised`, `Value` and `Bonus`. The `Value` of all 19 equals the table's value for its species; no item had a `Bonus` above 0. |
| `SAASignalsFound` | 45 lines, each with `SystemAddress`, `BodyID`, `BodyName`, `Signals` and `Genuses`, a list on all 45; 18 lists empty; 83 genus entries, every symbol reducing to a key of the genus table. |
| `ApproachBody` | 62 lines, each with an integer `BodyID`, a `StarSystem` and a `SystemAddress`. |
| Names | The 17 bodies of the `ScanOrganic` lines: each named by an `ApproachBody` line and by an `SAASignalsFound` line. The 13 systems of the `ScanOrganic` lines: each named by a `Location`, `FSDJump` or `CarrierJump` line. |
| `Died`, `Resurrect` | 3 and 3. |
| A replay of this plan's rules | 21 runs: 19 analysed, 2 dropped; every analysed one sold; the 19 sale items each matched to an analysis, none matched to none; no `Analyse` without its run. |
| EDDI's files at `6e73a37d5308cf8e65bd715f4b2edb5e5c0d34ea` | `DataDefinitions/OrganicSpecies.cs`, `OrganicGenus.cs`, `Properties/OrganicGenus.resx`, `Events/OrganicDataSoldEvent.cs` and `Events/ScanOrganicEvent.cs`, fetched from `raw.githubusercontent.com` at that commit: byte for byte those of EDDI's `develop` branch at `2673f0f` (2026-12-12). 151 species rows; 118 with a value other than 50,000, of 22 genera. |
| The checksums | The 118 rows as `species<TAB>value<TAB>genus`, sorted by `LC_ALL=C sort`, LF line ends: SHA-256 `ef62bbbca812a4a27d1ddbe2352c86fc23446d9e0b320c3f6dc6cfb0c3ed84ab`. The 22 genus rows as `genus<TAB>other_keys<TAB>name` likewise: `75af0503c3d0bb2011d4380efd1c383ed4b9c4dbfe8f391b3b81240bde48ab3f`. Validation step 7's pipelines gave both on a file of the table's format, comment and header lines included, with LF and with CR LF. |
| Other projects' reading of the Horizons genera | `ed-journals` (`ed-journals/src/modules/exobiology/models/genus.rs`, MIT, commit `900028d91f560c5afc537533188d3b9a823103e1`) reads the genus symbol `tube` as the sinuous tubers; ObservatoryPlugins (`PluginCommon/Resources/genuses.csv`, MIT, commit `d1715b00767606a65b1638708656a2877c125348`) lists `$Codex_Ent_Tube_Name;` for them and `Brain Trees` for `$Codex_Ent_Brancae_Name;`. |
| The code at `2ee39ee` | Coverage of statements: `commander` 98.4%, `journal` 98.3%, `journaltest` 97.8%, `gamedata` 99.6%. `TestGameNewerThanChecked/every_view` wants 19 questions. No decoder reads a `BodyID`; no stored journal folder holds an `ApproachBody`, `LeaveBody`, `ScanOrganic`, `SellOrganicData` or `SAASignalsFound` line. The journal checks of `CLAUDE.md`'s first journal command pass on the real folder. |

Not measured, with what to do:

- **The bounds of the view** (contract 3.8) are set from estimates, not from a built answer; the plan that words the view measures its largest answer. If it does not fit, the bounds are lowered together; no field is dropped.
- **A `ScanOrganic` line of another `ScanType` word, a sale item without a `Bonus`, an `SAASignalsFound` without `Genuses`:** none is in the folder. The rules below say what each does.

## What changes

| Path | What happens |
|---|---|
| `internal/gamedata/data/organic_species.tsv`, `organic_genera.tsv` (new) | The two tables (contract 1). |
| `internal/gamedata/`, a new file for the two tables; `table.go` | Their `tableDef`s, loaders and lookups; `tableDefs` gains both. |
| `internal/gamedata/data/manifest.json` | Two table entries and two sources used to check (contract 1.6). |
| `internal/gamedata/*_test.go` | `TestOrganicSpecies`, `TestGenera`, `TestGenusBySymbol` (new); the checks map of `TestTableIntegrity` and its two checks; `TestMain`'s and `TestTablesLoadOnce`'s maps; new cases of `TestLoadersRejectBadFiles`. |
| `NOTICE` | The EDDI paragraph gains the two tables. |
| `internal/journal/`, a new file for the three decoders; `decode.go`, `events.go`, `lines.go` | Three rows and their decoders; `ApproachBody` reads `BodyID`; the comment of `displayText` names the new twins (contract 2). |
| `internal/journal/*_test.go` | `TestDecodeExobiology`, `TestDecodeApproachBodyID` (new); the cases of `TestDecodeTable` for the three rows and the `ApproachBody` case's body id; `requiredKeys`. |
| `internal/journal/journaltest/`, a new file for the three builders; `events.go` | The builders and `Every`; `bodyKeys`, `ApproachBody` and `LeaveBody` take a body id; `DefaultBodyID`. |
| `internal/journal/journaltest/*_test.go` | `TestExobiologyBuildersWriteWhatTheyAreGiven`, `TestBodyLinesWriteBodyID` (new). |
| `internal/commander/events.go`, a new file for the three events | `BodyID`, `BodyApproached.BodyID`, the events (contract 2.4). |
| `internal/commander/`, a new file for the ledger; `state.go`, `needs.go`, `tracker.go`, `views.go` | The game facts of names, the ledger, the view, the question and its needs; the first comment of `state.go` gains the rules (contract 3). |
| `internal/commander/*_test.go` | `TestExobiologyRuns`, `TestExobiologySales`, `TestExobiologyMapping`, `TestExobiologyNames`, `TestExobiologyQuery`, `TestExobiologyProgressWords`, `TestExobiologyNeedsTheWholeLookBack` (new); `TestEveryEventCarriesItsTime` gains the three events; `TestNoViewHoldsTheAccountID` gains the view. |
| `internal/livecheck/`, two new files; `doc.go` | `TestLiveExobiology` and `TestLiveExobiologyLogic` (contract 4). |
| `internal/gamedata/doc.go`, `internal/journal/doc.go`, `internal/journal/journaltest/doc.go`, `internal/commander/doc.go`, `internal/livecheck/doc.go`, `CLAUDE.md` (Commands; "When the game updates", steps 3 and 6) | Contract 5. |

Nothing changes in `internal/search`, `spansh`, `searchtools`, `statetools`, `app`, `scenarios`, `mcptest`, `match`, `upstream`, `config`, `engineering` or `toolkit`, in `cmd/`, in `internal/archtest/rules_test.go`, in `README.md`, `docs/features.md` or `docs/acceptance-questions.md`. No tool, scenario, golden file or stored journal folder is added or changed. `statetools.Tracker` does not gain the new question: the plan that adds the tool adds it. No `commander.WarningKind` or `Known` is added. The cross-check (`TestCrossCheck`) and its sources do not change. `gamedata.CheckedGameVersion` stays `4.5.0.0`, and `toolkit.ResultBudgetChars` 70,000.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves otherwise), build what works, keep the need each contract states, and report in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not pin are the implementer's to choose.

Pinned names, because parts of the cycle, the tests, the steps below and a later plan meet at them: the files `organic_species.tsv` and `organic_genera.tsv`, the manifest tables `organic_species` and `organic_genera` and sources `ed-journals` and `observatory-plugins`; `gamedata.SpeciesBySymbol`, `GenusBySymbol`, `Genera`; `commander.BodyID`, `OrganicScanned`, `OrganicDataSold`, `SurfaceSignalsFound`, `BodyApproached.BodyID`, `ExobiologyQuery` and its fields `System`, `Bodies`, `UnsoldOnly`, `ExobiologyView`, `ExobiologyProgress`, `AllExobiologyProgress`, `DefaultExobiologyRows`, `MaxExobiologyRows`, `MaxExobiologySpecies`, `MaxExobiologyGenera`, `MaxNamedBodies`, `Tracker.Exobiology`, `State.Exobiology`; `journaltest.ScanOrganic`, `SellOrganicData`, `SAASignalsFound`, `DefaultBodyID`; the check `TestLiveExobiology` and its line `live exobiology:` with its figure names; and the test names of the acceptance criteria.

### 0. What crosses a plan boundary

| Thing | What this plan does | Used by | The need | Kind |
|---|---|---|---|---|
| The species value table (contract 1.1 to 1.3) | Makes it | this plan's ledger; the plan that words the log (its texts and its warning of a value in doubt) | Values a sale line confirms; the estimate of unsold data | Pinned contract: a symbol's base value, whether it is known, and why it is in doubt |
| The genus table and `gamedata.Genera()` (contract 1.4, 1.5) | Makes it | this plan's ledger; the log's plan; the plan of the genus filter of `find_bodies`, which builds its closed list of genus names from `Genera()`'s names, snake-cased, Radicoida left out | The log shows a genus by the game's name, and `find_bodies` takes the same names | Pinned contract: `Genera()`, 22 rows in a fixed order, each with its keys and its name, names unique, is the source of truth for those names |
| `Tracker.Exobiology(ctx, ExobiologyQuery) (ExobiologyView, error)` and its view (contract 3.6 to 3.9) | Makes it | the log's plan, which words it, pages it with `MaxExobiologyRows` and sums nothing | Every figure and rule is `commander`'s | Pinned contract: the fields may be renamed and the rename recorded; the kinds of fact and the five progress words cross as written |
| The ledger's rules (contract 3.3 to 3.5) | Makes them | the log's plan, whose texts state them | The owner's decisions and what the journals show | Invariant, protected below |
| Body and system names as game facts (contract 3.2) | Makes them | the log's plan | `ScanOrganic` names a body by id alone | Invariant below |
| Matching a typed body or system name (contract 3.7) | Makes it | the log's plan | `Bodies` and `System` are typed by a model | Invariant below |
| `journaltest`'s body builders write `"BodyID": 3` when given none | Keeps it | this plan | `TestNewFieldsAtZeroWriteTheLineOfBefore` and `TestStoredJournalsMatchTheirBuilders` pass unchanged | Invariant below |
| `journaltest`'s new builders (contract 2.5) | Makes them | the log's plan, which builds its stored folder and end-to-end tests from them | Folders built by hand | Pinned contract: the fields each builder takes |
| `TestGameNewerThanChecked/every_view`, 19 questions | Leaves it at 19: the new question takes a query, so the reflection skips it | — | It counts the questions that take a context alone | Pinned contract; this plan adds its own test of the newer-game warning |
| The journal checks of `CLAUDE.md`'s Commands | Adds `Exobiology` to the first journal command | later plans, which run the commands as their checkout gives them | — | No contract: the order of the run settles it |

### The ledger's rules

**Invariant: the ledger's rules.** <!-- PROTECTED --> A death (`Died`) clears every unsold analysed species, any unfinished one and every dropped one, and a `Resurrect` with no `Died` before it clears nothing; a sale line's item is matched to the oldest unsold analysis of the same species (by symbol), and a sale line names no body; a `Log` begins a run of its species on its body, and drops the one unfinished run (progress `dropped`) when that run is of another species or another body, or begins it again when it is of the same species on the same body; the progress follows the lines `Log`, `Sample`, `Sample`, `Analyse`, and `Analyse` finishes the run of the body and species it names when that run has had its third `Sample`, even if a `Log` dropped it since; the bodies the list shows are those with a `ScanOrganic` line that changed the ledger or a non-empty genus list.

The death rule and the sale matching are the owner's. The drop of a run by a `Log` of another species, and its new start by a `Log` of the same species on the same body, are what the journals show (`docs/research/exobiology.md`, 3.1); the drop by a `Log` on another body, and an `Analyse` that finishes a dropped run, are the server's own, and `commander`'s doc comment says so. The subtests of `TestExobiologyRuns`, `TestExobiologySales` and `TestExobiologyMapping` named in criteria 7 to 9 fail when a rule breaks. How the words of the rule read, which the tests hold:

- "Its third `Sample`" is the run's third sample: the `Log` line records the first and each `Sample` line one more, so it is the run's second `Sample` line, progress `sampled_twice`. A dropped run keeps how many samples it had.
- "Clears": the run leaves the ledger. It is shown nowhere and counts in no total. A sold run stays; a dropped run is cleared too, since it is not finished, so no `Analyse` after the death can finish it. A `Resurrect` clears nothing whether or not a `Died` came before it.
- "The oldest" analysis is the one whose `Analyse` line was applied first. A sale line's items are matched in the line's order, each to an analysis no earlier item took. "By symbol": the species' symbol in normal form (`gamedata.Normalize`); the variant plays no part.
- "The list" is the view's list of bodies when the query names no bodies. A body with a `ScanOrganic` line that changed the ledger stays in it after a death has cleared every run it had. With a `Bodies` query, a body named that was mapped with an empty genus list is given too (contract 3.7).

### Invariants

**Invariant: body and system names are game facts, kept for no commander.** The state keeps the name of a body by system address and body id, from the last `BodyApproached` that gave a body id and an address and the last `SurfaceSignalsFound` that gave a body name, whichever was applied last; and the name of a system by its address, from the last `Located`, `Jumped`, `CarrierJumped` or `BodyApproached` that gave both. Each is kept whatever commander is current and before any `Login`, as station names are (`nameStations`); a name that is empty or only spaces changes nothing. A body never named is shown by its id and its system's name, and the view says its name is not known; a system never named is not known. `ScanOrganic` names a body by id alone, so without these the log cannot name what was sampled. The subtests of `TestExobiologyNames` named in criterion 10 fail when it breaks.

**Invariant: a typed body or system name is matched by `commander`'s own fold, which sets aside case and runs of white space only.** Two names match when, put in lower case with each run of white space made one space and none at either end, they are equal. `commander` may not import `match`, and `foldCommodity` strips every character that is not a letter or a digit, which folds `Synuefe XY-Z d1-12 2` and `Synuefe XY-Z d1-1 22` alike. `TestExobiologyQuery/distinct_names_stay_apart` and `/bodies_by_fold` fail when it breaks.

**Invariant: `journaltest`'s `ApproachBody` and `LeaveBody`, which share `bodyKeys`, write `"BodyID": 3` when given no body id, and write a body id given as given, 0 among them;** `FSDJump`'s `"BodyID": 0` and every other builder's body id are untouched. 0 is a valid id, the main star, so nil means "not given". `TestBodyLinesWriteBodyID` fails when it breaks, and `TestNewFieldsAtZeroWriteTheLineOfBefore` and `TestStoredJournalsMatchTheirBuilders` pass unchanged.

**Invariant: the answer does not depend on what was asked before.** The question reads every journal file inside the look-back. `TestExobiologyNeedsTheWholeLookBack/the_same_whatever_was_asked_before` fails when it breaks.

**Invariant: no placeholder becomes a value.** No row of the species table has the value 50,000, and a species the table lacks has no value, never a guess. `TestOrganicSpecies/no_placeholder_value`, `/not_known` and `TestTableIntegrity/organic_species` fail when it breaks.

**Invariant: nothing is copied from a source the project may not copy.** Every copied column is EDDI's; EDMC-BioScan (GPL-2.0) is named only in a note of the manifest, and no test, table or code rests on it. `TestManifestNamesOnlyAllowedSourcesForCopies` and Validation step 7 fail when it breaks.

### 1. The tables, in `gamedata`

1. **`organic_species.tsv`**, columns `species`, `value`, `genus`, `unsure`, tab-separated with no space around a field, a comment at its head saying where it came from, as `powerplay_goods.tsv` has. One row per species of EDDI's `DataDefinitions/OrganicSpecies.cs` at the commit the manifest pins for EDDI whose value is not the placeholder 50,000: 118 rows. `species`, the key: `codex_ent_` followed by EDDI's edname, lower-cased, which is `gamedata.Normalize` of the journal's `Species` symbol. `value`: EDDI's value, in credits. `genus`: the row's `OrganicGenus`, its edname lower-cased, a key of the genus table. The rows, as `species value genus` (the file has a tab where this list has a space; the rows' order in the file is free):

   ```
   codex_ent_aleoids_01 7252500 aleoids
   codex_ent_aleoids_02 6284600 aleoids
   codex_ent_aleoids_03 3385200 aleoids
   codex_ent_aleoids_04 3385200 aleoids
   codex_ent_aleoids_05 12934900 aleoids
   codex_ent_bacterial_01 1000000 bacterial
   codex_ent_bacterial_02 5289900 bacterial
   codex_ent_bacterial_03 4934500 bacterial
   codex_ent_bacterial_04 1000000 bacterial
   codex_ent_bacterial_05 1000000 bacterial
   codex_ent_bacterial_06 1658500 bacterial
   codex_ent_bacterial_07 1949000 bacterial
   codex_ent_bacterial_08 8418000 bacterial
   codex_ent_bacterial_09 7774700 bacterial
   codex_ent_bacterial_10 1152500 bacterial
   codex_ent_bacterial_11 4638900 bacterial
   codex_ent_bacterial_12 1689800 bacterial
   codex_ent_bacterial_13 3897000 bacterial
   codex_ent_cactoid_01 3667600 cactoid
   codex_ent_cactoid_02 2483600 cactoid
   codex_ent_cactoid_03 16202800 cactoid
   codex_ent_cactoid_04 3667600 cactoid
   codex_ent_cactoid_05 2483600 cactoid
   codex_ent_clypeus_01 8418000 clypeus
   codex_ent_clypeus_02 11873200 clypeus
   codex_ent_clypeus_03 16202800 clypeus
   codex_ent_conchas_01 4572400 conchas
   codex_ent_conchas_02 7774700 conchas
   codex_ent_conchas_03 2352400 conchas
   codex_ent_conchas_04 19010800 conchas
   codex_ent_cone 1471900 cone
   codex_ent_electricae_01 6284600 electricae
   codex_ent_electricae_02 6284600 electricae
   codex_ent_fonticulus_01 19010800 fonticulus
   codex_ent_fonticulus_02 1000000 fonticulus
   codex_ent_fonticulus_03 5727600 fonticulus
   codex_ent_fonticulus_04 3111000 fonticulus
   codex_ent_fonticulus_05 20000000 fonticulus
   codex_ent_fonticulus_06 1804100 fonticulus
   codex_ent_fumerolas_01 6284600 fumerolas
   codex_ent_fumerolas_02 16202800 fumerolas
   codex_ent_fumerolas_03 7500900 fumerolas
   codex_ent_fumerolas_04 6284600 fumerolas
   codex_ent_fungoids_01 1670100 fungoids
   codex_ent_fungoids_02 2680300 fungoids
   codex_ent_fungoids_03 3703200 fungoids
   codex_ent_fungoids_04 3330300 fungoids
   codex_ent_ground_struct_ice 1628800 ground_struct_ice
   codex_ent_ingensradices_unicus 952296 ingensradices
   codex_ent_osseus_01 4027800 osseus
   codex_ent_osseus_02 12934900 osseus
   codex_ent_osseus_03 2404700 osseus
   codex_ent_osseus_04 3156300 osseus
   codex_ent_osseus_05 1483000 osseus
   codex_ent_osseus_06 9739000 osseus
   codex_ent_recepta_01 12934900 recepta
   codex_ent_recepta_02 16202800 recepta
   codex_ent_recepta_03 14313700 recepta
   codex_ent_seed 1593700 brancae
   codex_ent_seedabcd_01 1593700 brancae
   codex_ent_seedabcd_02 1593700 brancae
   codex_ent_seedabcd_03 1593700 brancae
   codex_ent_seedefgh 1593700 brancae
   codex_ent_seedefgh_01 1593700 brancae
   codex_ent_seedefgh_02 1593700 brancae
   codex_ent_seedefgh_03 1593700 brancae
   codex_ent_shrubs_01 1808900 shrubs
   codex_ent_shrubs_02 7774700 shrubs
   codex_ent_shrubs_03 1632500 shrubs
   codex_ent_shrubs_04 10326000 shrubs
   codex_ent_shrubs_05 1632500 shrubs
   codex_ent_shrubs_06 5988000 shrubs
   codex_ent_shrubs_07 1639800 shrubs
   codex_ent_sphere 1499900 sphere
   codex_ent_sphereabcd_01 1499900 sphere
   codex_ent_sphereabcd_02 1499900 sphere
   codex_ent_sphereabcd_03 1499900 sphere
   codex_ent_sphereefgh 1499900 sphere
   codex_ent_sphereefgh_01 1499900 sphere
   codex_ent_sphereefgh_02 1499900 sphere
   codex_ent_sphereefgh_03 1499900 sphere
   codex_ent_stratum_01 2448900 stratum
   codex_ent_stratum_02 1362000 stratum
   codex_ent_stratum_03 2788300 stratum
   codex_ent_stratum_04 2448900 stratum
   codex_ent_stratum_05 1362000 stratum
   codex_ent_stratum_06 16202800 stratum
   codex_ent_stratum_07 19010800 stratum
   codex_ent_stratum_08 2637500 stratum
   codex_ent_tube 1514500 tubers
   codex_ent_tubeabcd_01 1514500 tubers
   codex_ent_tubeabcd_02 1514500 tubers
   codex_ent_tubeabcd_03 1514500 tubers
   codex_ent_tubeefgh 1514500 tubers
   codex_ent_tubeefgh_01 1514500 tubers
   codex_ent_tubeefgh_02 1514500 tubers
   codex_ent_tubeefgh_03 1514500 tubers
   codex_ent_tubus_01 2415500 tubus
   codex_ent_tubus_02 5727600 tubus
   codex_ent_tubus_03 11873200 tubus
   codex_ent_tubus_04 2637500 tubus
   codex_ent_tubus_05 7774700 tubus
   codex_ent_tussocks_01 5853800 tussocks
   codex_ent_tussocks_02 3227700 tussocks
   codex_ent_tussocks_03 1849000 tussocks
   codex_ent_tussocks_04 1766600 tussocks
   codex_ent_tussocks_05 1766600 tussocks
   codex_ent_tussocks_06 1000000 tussocks
   codex_ent_tussocks_07 4447100 tussocks
   codex_ent_tussocks_08 3252500 tussocks
   codex_ent_tussocks_09 1000000 tussocks
   codex_ent_tussocks_10 1766600 tussocks
   codex_ent_tussocks_11 3472400 tussocks
   codex_ent_tussocks_12 7774700 tussocks
   codex_ent_tussocks_13 19010800 tussocks
   codex_ent_tussocks_14 14313700 tussocks
   codex_ent_tussocks_15 7025800 tussocks
   codex_ent_vents 1628800 vents
   ```

   The implementer may read EDDI's file at the pinned commit to check them; the checksum of "What was measured" holds the rows whatever the source.
2. **The four rows in doubt.** `unsure` is empty, or why the row is in doubt, the reason held in this column alone, as the materials table does; a later plan shows it to a model, so the four reasons are exactly these, each a text a model may read (`docs/research/exobiology.md`, 4.1):
   - `codex_ent_bacterial_11`: `Most sources give 4,638,900 credits, and one gives 4,689,800.`
   - `codex_ent_conchas_04`: `Most sources give 19,010,800 credits, and two give 16,777,215.`
   - `codex_ent_fonticulus_05`: `Most sources give 20,000,000 credits, and one gives 16,777,215.`
   - `codex_ent_ingensradices_unicus`: `EDDI gives 952,296 credits, as a sale line of January 2026 among its examples records; two other sources give 119,037, and why they differ is not known.`

   No reason, note or comment says why the two figures of Radicoida Unica differ beyond "not known".
3. **`gamedata.SpeciesBySymbol(symbol)`** gives the row of a species symbol in any form the journal writes it, by its normal form, with the species' key, its value, its genus's key and its reason in doubt; a symbol the table lacks, and an empty one, gives none. Needed by `commander`, which values each analysis, and by the journal check.
4. **`organic_genera.tsv`**, columns `genus`, `other_keys`, `name`, `unsure`, tab-separated with no space around a field, the rows in the order of their names, which `Genera()` keeps. One row per genus of a species row: 22. `genus`, the key: EDDI's genus edname, lower-cased. `other_keys`: other keys that reduce to the row, separated by a space, each in normal form, written by hand. `name`: the English name from EDDI's `DataDefinitions/Properties/OrganicGenus.resx` at the pinned commit, keyed by the edname (`GroundStructIce` for `ground_struct_ice`), but `brancae`'s, written by hand as `Brain Trees`, the text EDDI's own example line in `Events/ScanOrganicEvent.cs` shows the game writing, where the resx has `Brain Tree`. The rows, as `genus | other_keys | name | unsure`:

   | genus | other_keys | name | unsure |
   |---|---|---|---|
   | `aleoids` | | Aleoida | |
   | `vents` | | Amphora | `The game's own English name for this genus has not been seen in a journal line. The name shown is EDDI's.` |
   | `sphere` | | Anemone | `The game's own English name for this genus has not been seen in a journal line, and one of EDDI's example sale lines gives a species name as its genus text. The name shown is EDDI's.` |
   | `bacterial` | | Bacterium | |
   | `cone` | | Bark Mounds | |
   | `brancae` | | Brain Trees | |
   | `cactoid` | | Cactoida | |
   | `clypeus` | | Clypeus | |
   | `conchas` | | Concha | |
   | `ground_struct_ice` | | Crystalline Shards | |
   | `electricae` | | Electricae | |
   | `fonticulus` | | Fonticulua | |
   | `shrubs` | | Frutexa | |
   | `fumerolas` | | Fumerola | |
   | `fungoids` | | Fungoida | |
   | `osseus` | | Osseus | |
   | `ingensradices` | | Radicoida | |
   | `recepta` | | Recepta | |
   | `stratum` | | Stratum | |
   | `tubers` | `tube` | Tuber | `The game's own English name for this genus has not been seen in a journal line, and its second symbol, tube, rests on two other projects' reading of the game's symbol. The name shown is EDDI's.` |
   | `tubus` | | Tubus | |
   | `tussocks` | | Tussock | |

5. **Reducing a genus symbol to a key, and the lookups.** A symbol is reduced by putting it in lower case and then removing, wherever each stands and in this order, `$`, `codex_ent_`, `_genus_name;`, `_genus`, `_name;` and `;`: EDDI's `NormalizeGenus`, made blind to case. `$Codex_Ent_Bacterial_Genus_Name;` gives `bacterial`, `$Codex_Ent_Brancae_Name;` `brancae`, `$Codex_Ent_Ground_Struct_Ice_Name;` `ground_struct_ice`, `$Codex_Ent_Tube_Name;` `tube`, and `Bacterial` `bacterial`. **`gamedata.GenusBySymbol(symbol)`** gives the row whose key or other key the symbol reduces to, and none for any other symbol or an empty one. **`gamedata.Genera()`** gives the 22 rows in the file's order, each with its keys (its key first, then its other keys) and its name and reason in doubt, in a new slice each call that a caller cannot change the table through. Needed by `commander`, which names a genus by it, and by a later plan, whose closed list of genus names is the names of `Genera()`.
6. **The manifest and `NOTICE`.** Each table follows the pattern of `table.go`: a `tableDef` in `tableDefs`, embedded, read once at its first use, a manifest entry naming every column, and a subtest of `TestTableIntegrity`. The entries, each with no unsure row and no accepted difference (the reasons are in the `unsure` columns):
   - `organic_species`: `species`, `value` and `genus` copied from the source `eddi`, path `DataDefinitions/OrganicSpecies.cs`, the notes saying what each is, that the 33 rows at EDDI's placeholder 50,000 (space organisms, the Thargoid barnacle) are left out, and that real sale lines confirm 81 of the 118 values (`docs/research/exobiology.md`, 4.1). `unsure` written by hand, agreeing sources `eddi`, `ed-journals` and `wiki`; its note names the four rows; says which sources give each figure, among them EDMC-BioScan (GPL-2.0), read to check only and copied from nowhere, and Canonn's price list; that three rows follow the rule of `docs/decisions.md` (2026-12-05) for a value the sources dispute; and that Radicoida Unica keeps EDDI's value by the owner's decision of 2026-12-13 (`docs/decisions.md`), EDDI having set it on purpose in its commit `a9a05be` and a sale line of 2026-01-17 among its examples in `Events/OrganicDataSoldEvent.cs` recording it, why the two figures differ not being known.
   - `organic_genera`: `genus` copied from `eddi`, path `DataDefinitions/OrganicGenus.cs`; `name` copied from `eddi`, path `DataDefinitions/Properties/OrganicGenus.resx`, its note saying that `brancae`'s name is written by hand and why, listed in `hand_written_rows`, that the game's English text was seen for 19 genera and equals the name, and that for `sphere`, `tubers` and `vents` it was not; `other_keys` written by hand, agreeing sources `ed-journals` and `observatory-plugins`, its note naming the file of each that reads `tube` as the tubers' genus; `unsure` written by hand, agreeing sources `eddi` and `ed-journals`.
   - Two sources used to check only (`"use": "check"`): `ed-journals` (MIT, `https://github.com/rster2002/ed-journals`, commit `900028d91f560c5afc537533188d3b9a823103e1`; its note says that the genus parser and the values of `species.rs` were read, and that the public journals of its `test-files` are real players' journals of which only counts and the game's own words were read) and `observatory-plugins` (MIT, `https://github.com/fredjk-gh/ObservatoryPlugins`, commit `d1715b00767606a65b1638708656a2877c125348`, `PluginCommon/Resources/genuses.csv`). No source is marked for copying but those already so marked.
   - `NOTICE`: the EDDI paragraph gains, in its words, that the base value of each organic species and the genus each belongs to were read from EDDI's `DataDefinitions/OrganicSpecies.cs` at the same commit and are held in `internal/gamedata/data/organic_species.tsv`, and that the English names of the genera were read from `DataDefinitions/OrganicGenus.cs` and `DataDefinitions/Properties/OrganicGenus.resx` at the same commit and are held in `internal/gamedata/data/organic_genera.tsv`.
7. **The loaders refuse** a key not in normal form or given twice, a value that is not a whole number above 0, an other key not in normal form or given twice across the table, and a missing file, each with an error that names the problem. `TestTableIntegrity`'s checks hold what spans the table: 118 species rows, none of value 50,000, each genus a key of the genus table, exactly the four rows of 1.2 with a reason; 22 genus rows in the order of their names, names unique without regard to case, every row the genus of at least one species row, exactly `sphere`, `tubers` and `vents` with a reason.

### 2. The lines, in `journal` and `journaltest`

1. `journal`'s decoder table gains three rows, decoded in one new file: `ScanOrganic` gives one `commander.OrganicScanned`, `SellOrganicData` one `commander.OrganicDataSold`, and `SAASignalsFound` one `commander.SurfaceSignalsFound`. The keys, places and JSON types are those of Frontier's journal manual v38 (§12.22, §12.24, §6.15) and its examples. No `Scan` line gets a row: `TestOnlyKnownEventsAreDecoded` uses one as its unknown line.
2. **What each requires.** A line that lacks a required key, or holds a value of the wrong type in a key read through a field, is dropped and counted, as every decoder's is.
   - `ScanOrganic` requires its time, `ScanType` (a text, kept as written), `Species` (a text; one that is empty or only spaces drops the line), `SystemAddress` and `Body` (the body's id, a whole number, read into `commander.BodyID`). Optional: `Genus` and `Variant`, texts, not given when empty or only spaces. Read through `displayText`, beside their symbols: `Genus_Localised`, `Species_Localised`, `Variant_Localised`. Not read: `WasLogged`, and every other key.
   - `SellOrganicData` requires its time and `BioData`, a JSON array, which may be empty; each item must be a JSON object with a `Species` text of more than spaces and a `Value` and a `Bonus`, whole numbers read into 64-bit integers of any size and sign; an item that is not, or lacks one, drops the whole line, since a sale read in part would leave an analysis unsold that was sold. Each item's `Genus` and `Variant` are optional texts and its three display texts are read through `displayText`. One line gives one event with its items in the line's order. `MarketID` and every other key are not read.
   - `SAASignalsFound` requires its time, `SystemAddress` and `BodyID`. `BodyName` is optional, a text, not given when empty or only spaces. `Genuses` is read apart, so that no value of it drops the line: given when it is a JSON array, whatever its length, each entry that is a JSON object with a `Genus` text of more than spaces giving one genus, with its `Genus_Localised` through `displayText`, and any other entry giving none; not given when the key is absent or not an array. `Signals` and every other key are not read.
3. **`ApproachBody`** also reads `BodyID`, optional, as every decoder reads an id: absent or null, not given; a value of the wrong type drops the line, as a `SystemAddress` of the wrong type does today. Nothing else of the decoder changes, and no other line's `BodyID` is read.
4. **The events,** in `commander`, each a field the line may leave out an `Opt`, symbols as the line writes them (`commander` puts them in their normal form): `BodyID`, a 64-bit id type beside `SystemAddress`; `BodyApproached` gains `BodyID Opt[BodyID]`; `OrganicScanned` holds the scan type, the system address, the body id, the species, and the genus, variant and three display texts; `OrganicDataSold` holds its items, each with the species, value and bonus and the genus, variant and three display texts; `SurfaceSignalsFound` holds the system address, the body id, the body name and the genus list, an `Opt` of a list whose entries each hold a symbol and its display text.
5. **The builders,** in a new file of `journaltest`, each writing the game's keys in the game's order with the keys the reader does not read, its defaults the symbols and texts of the manual's examples (Tubus Conifer, `$Codex_Ent_Tubus_Genus_Name;`, `$Codex_Ent_Tubus_01_Name;`, `$Codex_Ent_Tubus_01_A_Name;` "Tubus Conifer - Indigo", value 2,415,500, bonus 9,662,000), `DefaultSystemAddress` and `DefaultBodyID`, 3, with `DefaultBody` as the body's name, every id and figure made up or the manual's:
   - `ScanOrganic`: the scan type, the genus, species and variant, each with its display text, the system address, the body id and `WasLogged`.
   - `SellOrganicData`: the market id and its items, each with the genus, species and variant with their display texts, the value and the bonus; nil items write one default item, an empty list writes `"BioData":[]`.
   - `SAASignalsFound`: the system address, the body id, the body name, the signals (each a type, its display text and a count) and the genera (each a symbol and its display text); nil genera write one default entry, an empty list writes `"Genuses":[]`.
   - In each, every id, value, bonus and count is an `any` written as given, nil writing the default, so that a test can write a text or a fraction; a text field takes `Empty`; `Omit` leaves keys out. `Every` lists the three, each writing every key.
   - `ApproachBody` and `LeaveBody` take a body id, an `any`: nil writes 3, by the invariant above; `bodyKeys` writes what it is given.

   The need: the plan that words the log builds its folders by hand from these fields. `journaltest` imports no project package.
6. The comment of `displayText` and the doc comment of `journal` name the new twins: `Genus_Localised`, `Species_Localised` and `Variant_Localised` of `ScanOrganic` and of each item of `SellOrganicData`, and `Genus_Localised` of each entry of `SAASignalsFound`'s `Genuses`, given beside their symbols; the count of twins the text gives counts its list.

### 3. The ledger, in `commander`

1. **Where it lives.** A new file holds the ledger, its view and its rules; `State` hands the four events and `Died` to it from `Apply`. The ledger is kept for the current commander, as the trades are; an exobiology line before any `Login` changes nothing of a ledger. Every symbol is kept in the normal form of `gamedata.Normalize`.
2. **The game facts of names** (the invariant above): kept by the state, beside `stations`, before the commander is looked at in `Apply`. A view looks names up when it is taken, so a body named after its scan is shown by that name.
3. **The runs.** A run is one species on one body (system address and body id) from its first line: its species, its genus and variant as the latest line of it gave them, with their display texts, its progress, how many samples it had, the time of its latest line, and, once analysed, the time of its `Analyse` line. At most one run of a commander is unfinished: one whose progress is `logged`, `sampled_once` or `sampled_twice`. An `OrganicScanned`, by its scan type, compared without regard to case:
   - `Log`: by the protected rule.
   - `Sample`: when the unfinished run is of its species on its body, it takes one more sample, `sampled_once` then `sampled_twice`, and stays `sampled_twice` past three. Otherwise, its `Log` was not read: it begins a run at `sampled_once` (two samples) and drops the unfinished run, if any, as a `Log` would.
   - `Analyse`: by the protected rule, it finishes the latest run of its body and species that has had its third sample and is not analysed, the unfinished one or a dropped one; that run's progress becomes `analysed`, and the unfinished run is then none if it was that run. When no such run is held, it changes nothing: the run of its body and species may not have had its third sample, may be analysed already, may have been cleared by a death, or may have begun before the look-back, and a sale of that last one counts among the items matched to no analysis.
   - Any other word changes nothing of the ledger.
4. **The genera of mapping.** A `SurfaceSignalsFound` whose genus list is given sets the body's genera to that list, each symbol once, in the line's order, with the time of the line, and marks the body mapped; a later line whose list holds the same symbols, in any order, changes nothing, not the time; a later line with another list replaces it. A line whose list is not given changes nothing of the ledger. A body is mapped with no genera when the list it holds is empty, and never mapped when no line gave it a list.
5. **Deaths and sales** follow the protected rule. A sale item matched to an analysis marks that run sold, with the item's `Value` and `Bonus` and the sale line's time. An item matched to no unsold analysis of its species, one analysed before the look-back or before a death that did not in fact lose it, is counted, with its `Value` and `Bonus` summed, and changes no run.
6. **The question.** `Tracker.Exobiology(ctx, ExobiologyQuery) (ExobiologyView, error)` runs through `ask`. Its needs are a login and every journal file inside the look-back (`needLogin`, `needWholeLookBack`); it reads no side file. `ExobiologyView` carries `Meta`, whose warnings are those every view carries and none of its own, and the ledger as contract 3.8 gives it. `State.Exobiology(ExobiologyQuery)` gives the same ledger, for a replay that applies events one at a time. Taking a query, the question is skipped by `TestGameNewerThanChecked/every_view`, which stays at 19; `TestExobiologyNeedsTheWholeLookBack/newer_game_warning` holds the warning on this view.
7. **The query.** `ExobiologyQuery` holds `System string`, `Bodies []string` and `UnsoldOnly bool`; the query is never changed. A `System` or a name of `Bodies` that is empty or only spaces is none.
   - `System` keeps the bodies whose system's name is known and matches it by the fold.
   - `Bodies` keeps the bodies of the ledger whose name is known and matches one of the names by the fold, the bodies mapped with no genera among them, and gives each name, as typed with its spaces trimmed, that matches no body the other filters keep, once each in the order typed. A body that matches is given whatever its runs, so that "no record" is a name given back and never an empty body.
   - Without `Bodies`, the bodies are those the protected rule shows.
   - `UnsoldOnly` keeps of each body only its analysed runs not sold; without `Bodies` it also keeps only the bodies that hold one.
   - The filters together keep what each keeps.
8. **The view.** When there is no commander, the ledger is not known, for the reason every part gives then. Otherwise it holds:
   - the bodies the query keeps, every one, newest first by the time of the body's latest `ScanOrganic` line or the time its genus list was set, whichever is later, then by system address and body id; each with its system's name (or not known), its body id, its name (or not known), whether it was mapped, its genera, at most `MaxExobiologyGenera` with how many are left out, the genera of its mapping that no analysed run of the body has (sold or not), at most `MaxExobiologyGenera`, its runs the query keeps, newest first by the time of their latest line, at most `MaxExobiologySpecies` with how many are left out;
   - each genus with its symbol, its key and name from `GenusBySymbol` and the table's reason in doubt, or, when the symbol reduces to no row, the line's display text, or else the symbol; a run's genus is that of its lines' `Genus`, or, when they gave none, the genus the species table gives the species; a genus of mapping and a run's genus are the same when their keys are, or, without a key, their symbols;
   - each run with its genus, its species and variant each with its display text (or the symbol), its progress, the time of its latest line, its base value from `SpeciesBySymbol` and whether it is known, the table's reason in doubt, whether it was sold, and for a sold one the sale's `Value`, `Bonus` and time;
   - the totals of the runs the query keeps, counted before any is left out of a page: how many analysed runs are not sold, the sum of their base values, how many of them have no value known, and how many of the values summed are in doubt;
   - the sale items matched to no analysis, of the whole ledger whatever the query: how many, and their `Value` and `Bonus` summed;
   - for a `Bodies` query, the names matched to no body;
   - the time the ledger counts from, the start of the oldest journal file applied (zero when no header gave it), and why, `oldest_journal` or `look_back_limit`, by `walkStoppedAtLookBack` and the words of `CrimeCountsFromReason`, as the trades give them.

   Every sum is held within 64 bits and never wraps, through `addHeld`. `AllExobiologyProgress()` is the closed list of the five words, in this order: `logged`, `sampled_once`, `sampled_twice`, `analysed`, `dropped`. The list of bodies has no bound, as the trades have none; `DefaultExobiologyRows` and `MaxExobiologyRows`, 8, are the page a tool pages it with; `MaxExobiologySpecies` is 10 and `MaxExobiologyGenera` 12. `MaxNamedBodies`, 25, is the most names a `Bodies` query is meant to hold, `commander`'s as `MaxNamedMaterials` is, though only the log's tool reads it, for its schema; the question itself takes any number. The need: the plan that words the view adds up, filters and decides nothing, and its largest answer fits `toolkit.ResultBudgetChars`.
9. **The first comment of `state.go`** gains a rule: the exobiology ledger is the commander's runs of species on bodies, the genera of the last genus list given for each body, and the sales matched to the runs, a death clearing unsold and unfinished runs; the names of bodies and systems are kept as game facts; the rules are those of the new file.

### 4. The journal check, in `livecheck`

1. **`TestLiveExobiology`** reads the folder through `journal` and, with no decoder, from the raw bytes of the files the reader reads, through `rawEvents`, before the read and again after it, taking the read again at most three times while such a line was written in between; and replays it through one `commander.State`, one event at a time. It logs one line:

   `live exobiology: scans=%d raw_scans=%d sales=%d raw_sales=%d sale_items=%d raw_sale_items=%d mappings=%d raw_mappings=%d genera=%d raw_genera=%d approach_ids=%d raw_approach_ids=%d scan_types_not_known=%d values_confirmed=%d values_differing=%d values_not_known=%d bodies=%d bodies_not_named=%d unsold=%d items_unmatched=%d`

   - `scans`, `sales`, `mappings`: the `OrganicScanned`, `OrganicDataSold` and `SurfaceSignalsFound` events; each `raw_` figure: the raw `ScanOrganic`, `SellOrganicData` and `SAASignalsFound` lines.
   - `sale_items`: the items of the sale events; `raw_sale_items`: the entries of the raw `BioData` arrays.
   - `genera`: the genus entries of the mapping events; `raw_genera`: the entries of the raw `Genuses` arrays that are JSON objects whose `Genus` is a JSON text of more than spaces.
   - `approach_ids`: the `BodyApproached` events that give a body id; `raw_approach_ids`: the raw `ApproachBody` lines whose `BodyID` is a whole JSON number not below 0.
   - `scan_types_not_known`: the raw `ScanOrganic` lines whose `ScanType` is a JSON text that is none of `Log`, `Sample` and `Analyse`, compared without regard to case.
   - Of the sale items the reader gave, by `gamedata.SpeciesBySymbol`: `values_confirmed`, those whose `Value` is the table's; `values_differing`, those of a species the table holds at another value; `values_not_known`, those of a species it lacks.
   - From the replay, at its end, of the current commander's ledger with an empty query: `bodies`, the bodies listed; `bodies_not_named`, those whose name is not known; `unsold`, the analysed runs not sold; `items_unmatched`, the sale items matched to no analysis.
   - **It passes when each of the six pairs is equal, `scan_types_not_known` is 0 and `values_differing` is 0,** and with no exobiology line at all. The other figures are reported and never asserted: a body never named and a sale of an analysis before the look-back are the rules, not faults. A decoder that reads nothing cannot pass it on a folder that holds such lines, and a table value the game contradicts fails it.
2. **`TestLiveExobiologyLogic`**, with no flag, on folders built with `journaltest` and made-up counts, shows that it can fail. The line prints counts only, under the check's own figure names; no failure names a species, a genus, a body, a system, a value or any other value of the folder.

### 5. Docs

- `internal/gamedata/doc.go`: the two tables among "Its tables", what each holds and copies, the rows in doubt and the hand-written `brancae` name and `tube` key, the reduction of a genus symbol, `SpeciesBySymbol`, `GenusBySymbol` and `Genera`; the count of tables in the paragraph "The rules, lists and tables in full", eleven today, becomes thirteen; the two sources used to check.
- `internal/journal/doc.go`: the three lines in the list of the decoder table, a section on them with what each requires and reads, `ApproachBody`'s `BodyID`, and the new twins among the display texts.
- `internal/journal/journaltest/doc.go`: the three builders and the body id of `ApproachBody` and `LeaveBody`.
- `internal/commander/doc.go`: the events in the contract; that it asks `gamedata` for a species' base value and a genus's name; a section on the exobiology ledger with the rules of contract 3, the protected ones in their words; `Tracker.Exobiology` and its needs in "What some questions need"; the sentence that starts "Both stored questions also need every journal file inside the look-back", whose list of the other questions that take that need gains `Exobiology`; and the sentence that names what `walkStoppedAtLookBack` judges for, which gains the exobiology ledger.
- `internal/livecheck/doc.go`: the first journal command as `CLAUDE.md` gives it; the check in the long sentence of the first section that lists what the first command checks; a section `# The exobiology check` on `TestLiveExobiology`; the check among those that count raw lines and among the live comparisons the section on Logic tests lists.
- `CLAUDE.md`: in "Commands", `Exobiology` added at the end of the list of the first journal command, `|Trades|Exobiology)$`; in "When the game updates", step 3, one sentence: that the organic species table is read from EDDI's `DataDefinitions/OrganicSpecies.cs` and keeps no row at EDDI's placeholder value of 50,000, a species an update adds getting its row once EDDI gives it a value; and step 6, one sentence: that the line `live exobiology:` of the exobiology check shows whether the reader took every `ScanOrganic`, `SellOrganicData` and `SAASignalsFound` line of the new build whole, each figure equal to its `raw_` figure, and that `values_differing` above 0 says that a sale of the new build paid a value the species table does not hold. No package rule enters `CLAUDE.md`.

## Traps

- No test, rule or Validation step is weakened to get a pass, and a failure caused by something outside the repository is reported, not worked around.
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **No personal data enters the repository:** no commander name, account id, ship name, visited system or body, species or genus the owner scanned, market id, value or real journal line, in code, fixtures, docs, commit messages or pull request text. Fixtures are built by hand; their symbols are the game's own or the manual's examples, their names well-known public ones or made up. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real journals,** but for the exceptions the doc comment of `internal/livecheck` lists. This plan adds no exception. <!-- PROTECTED -->
- A wrong tool description is a defect, not a nit: every sentence a model reads must be true of what was built. This plan writes no tool text, but the reasons in doubt of contract 1.2 and 1.4 reach a model through a later plan; they are written as given, and no text states what `docs/research/exobiology.md`, section 6, says must not be stated.
- **The journal checks read a folder the owner is still playing in.** If one fails on something this plan does not cover, report what it printed. Do not widen a rule, set a line aside or turn an asserted figure into a reported one to pass it.
- **The "third `Sample`" of the protected rule** is the third sample, the second `Sample` line; read literally as a third `Sample` line, `Analyse` would finish nothing.
- **A sale names no body.** Never match a sale by body, system, market or variant: by species symbol alone.
- **`SAASignalsFound` is not "mapped now".** A repeat at login must change nothing, not the body's time either.
- **Looks reusable and is not:** `foldCommodity` (it folds distinct body names alike); `Place().Body` and the place rules (the body the player is at, a name, never an id); `heldSignals`' address (the signals' own system, cleared at login); `match` (`commander` may not import it); `nameStations` (keyed by market id; the body names need their own map keyed by address and id).
- **Do not normalize in `journal`.** The decoders keep symbols as written; `commander` puts them in their normal form, as `gamedata` owns that form.
- **The test helpers `jumped` and `locatedIn` of `commander` give every system the address 0;** a test that tells two systems apart builds its place lines with an address each.
- **`Bonus` is the sale line's figure;** nothing works out a bonus, and the estimate uses base values only.
- **Tests that fail on purpose,** found by reading, until their expectations follow this plan. Look for others before the first full test run.
  - `gamedata`: `TestTableIntegrity`, whose checks map must have one check per table, until it holds the two new ones.
  - `journal`: `TestDecodeTable`, until the three rows have cases and its `ApproachBody` case expects the body id 3 the builder writes; `TestOptionalFieldsMayBeAbsent`'s `every_required_key` and `every_optional_key`, once `Every` lists the three builders and until `requiredKeys` holds their required keys (`ScanType`, `Species`, `SystemAddress`, `Body`; `BioData`; `SystemAddress`, `BodyID`); `TestEveryBuilderWritesALineItsDecoderReads`, until each row has its builder.
  - `commander`: `TestEveryEventCarriesItsTime` and `TestNoViewHoldsTheAccountID`, which gain the events and the view.
- **Tests that must pass unchanged:** `TestNewFieldsAtZeroWriteTheLineOfBefore` (`journaltest`); `TestOnlyKnownEventsAreDecoded`, `TestChatAndSocialLinesHaveNoDecoder`, `TestDisplayTexts` (`journal`); `TestGameNewerThanChecked` with its `every_view` at 19, `TestMarketFileIsReadByTheMarketQuestionAlone`, `TestBodyAndStation`, `TestLoginArrivesInParts`, `TestCommandersAreKeptApart`, `TestStateAndTrackerAgree`, `TestNeeds`, `TestWalkBack`, `TestTradeLedger`, `TestTradesNeedTheWholeLookBack`, `TestTrackerFinesAndBounties`, `TestTrackerVouchers` (`commander`); `TestStoredJournalsMatchTheirBuilders` for every folder (`scenarios`); every test of `statetools`, `app`, `scenarios` and `cmd/elite-mcp`.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- The `exobiology_log` tool, its texts, its scenarios, `statetools.Tracker`'s method and the server instructions: a later plan adds them on this plan's view.
- The genus filter of `find_bodies`: a later plan, on this plan's genus table.
- A first-discovery bonus in the estimate: what earns it is not settled; the estimate uses base values only.
- The least distance between samples of a genus (EDDI's `minimumDistanceMeters`): no one asked for it.
- Thargoid and space organisms: no source confirms a value; their value is not known.
- Bodies named from `Scan`, `FSSBodySignals`, `Touchdown`, `Disembark` or other lines: `ApproachBody` and `SAASignalsFound` named every body sampled on the build PC, and a `Scan` decoder would break `TestOnlyKnownEventsAreDecoded`.
- Other genus symbols than `tube` that other projects read (such as `seed` for the brain trees): only `tube` is held, by its row's reason in doubt.
- The biological signal count of `SAASignalsFound`'s `Signals`, `WasLogged`, the sale's `MarketID`: nothing needs them, and no meaning of `WasLogged` is known.
- The 75% a fleet carrier is said to pay: the journal writes the full value there, and no source settles it.
- A body's or a sale's place in the answer budget: the plan that words the view measures it.
- Raising `gamedata.CheckedGameVersion`.
- `docs/status.md`, `docs/decisions.md`, `docs/feature-requests.md`, `docs/plans/` and `docs/research/`: the session writes the record of the run after it. `README.md`, `docs/features.md` and `docs/acceptance-questions.md`: no tool is added.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | The species table holds the 118 rows of contract 1.1, the four reasons of 1.2, and the values of the sale lines of Frontier's manual and EDDI's examples; a symbol in any form finds its row; one the table lacks finds none. | `TestOrganicSpecies` (`gamedata`, new) with the subtests `one_hundred_and_eighteen_rows`, `no_placeholder_value`, `the_four_unsure_rows`, `sale_line_of_the_manual`, `sale_lines_of_eddis_examples`, `in_any_form_the_journal_writes`, `not_known`, `every_genus_has_a_row`; `TestTableIntegrity/organic_species`; Validation step 7 |
| 2 | The genus table holds the 22 rows of contract 1.4, in order, with their keys, names and reasons; a symbol reduces to its row by contract 1.5. | `TestGenera` (`gamedata`, new) with the subtests `twenty_two_rows_in_order`, `names_unique`, `the_names`, `brain_trees_corrected`, `three_unsure`, `second_key_of_the_tubers`, `a_new_slice_each_call`; `TestGenusBySymbol` (new) with the subtests `genus_name_form`, `name_form`, `legacy_forms`, `any_case`, `second_key`, `not_known`, `empty`; `TestTableIntegrity/organic_genera`; Validation step 7 |
| 3 | Both tables follow the pattern, their loaders refuse bad files, and the manifest and `NOTICE` credit them; nothing is copied from a source that may not be copied. | `TestLoadersRejectBadFiles` with the subtests `organic_species_not_normal`, `organic_species_twice`, `organic_species_value_not_a_number`, `organic_species_value_not_above_zero`, `missing_organic_species_file`, `organic_genus_not_normal`, `organic_genus_twice`, `organic_genus_other_key_twice`, `missing_organic_genera_file`; `TestTablesLoadOnce`; `TestNothingLoadsBeforeFirstUse`; `TestManifestNamesOnlyAllowedSourcesForCopies`; Validation step 7 |
| 4 | The three lines decode by contract 2.1, 2.2 and 2.4. | `TestDecodeExobiology` (`journal`, new) with the subtests `a_scan`, `scan_type_as_written`, `a_scan_without_genus_or_variant`, `display_texts_beside_their_symbols`, `a_blank_display_text`, `each_required_key_of_a_scan`, `a_blank_species_drops_the_scan`, `a_body_of_the_wrong_type_drops_the_scan`, `was_logged_is_not_read`, `a_sale_of_three_items`, `a_sale_of_no_items`, `an_item_without_a_required_key_drops_the_sale`, `an_item_of_the_wrong_type_drops_the_sale`, `biodata_not_a_list_drops_the_sale`, `market_id_is_not_read`, `a_mapping_with_genera`, `a_mapping_with_an_empty_list`, `a_mapping_without_genuses`, `genuses_not_a_list_is_not_given`, `an_entry_without_a_genus_gives_none`, `each_required_key_of_a_mapping`, `a_blank_body_name`; `TestDecodeTable`; `TestOptionalFieldsMayBeAbsent`; `TestEveryBuilderWritesALineItsDecoderReads`; the fuzz target `FuzzDecodeLine` |
| 5 | `ApproachBody` reads its body id by contract 2.3. | `TestDecodeApproachBodyID` (`journal`, new) with the subtests `given`, `zero_is_an_id`, `absent`, `of_the_wrong_type_drops_the_line` |
| 6 | The builders write what they are given, and the body lines write 3 when given no body id. | `TestExobiologyBuildersWriteWhatTheyAreGiven` (`journaltest`, new) with the subtests `scan_organic`, `sell_organic_data`, `saa_signals_found`, `empty_lists`; `TestBodyLinesWriteBodyID` (new) with the subtests `approach_body_unset_writes_3`, `leave_body_unset_writes_3`, `zero_written_as_zero`, `given_written_as_given`; `TestNewFieldsAtZeroWriteTheLineOfBefore`; `TestStoredJournalsMatchTheirBuilders`; Validation step 6 |
| 7 | Runs and deaths follow the protected rule and contract 3.3. | `TestExobiologyRuns` (`commander`, new) with the subtests `log_sample_sample_analyse`, `a_log_of_another_species_drops_the_unfinished_run`, `a_log_on_another_body_drops_the_unfinished_run`, `a_log_of_the_same_species_on_the_same_body_begins_it_again`, `a_late_analyse_finishes_a_dropped_run`, `an_analyse_before_the_third_sample_finishes_nothing`, `an_analyse_with_no_run_changes_nothing`, `an_analyse_after_a_death_changes_nothing`, `a_sample_with_no_run_read`, `a_scan_type_not_known_changes_nothing`, `a_death_clears_unsold_and_unfinished`, `a_death_keeps_sold_and_clears_dropped`, `a_resurrect_clears_nothing`, `before_any_login`, `another_commander` |
| 8 | Sales follow the protected rule and contract 3.5. | `TestExobiologySales` (`commander`, new) with the subtests `a_sale_matches_the_oldest_unsold_analysis`, `a_sale_of_one_of_two_analyses_of_one_species`, `items_in_the_lines_order`, `by_species_not_variant`, `an_item_matched_to_no_analysis`, `a_sale_before_its_analysis_matches_nothing`, `a_sold_run_keeps_its_value_bonus_and_time`, `sums_never_wrap` |
| 9 | Mapping follows contract 3.4, and the list shows the bodies the protected rule names. | `TestExobiologyMapping` (`commander`, new) with the subtests `genera_of_the_last_line_for_the_body`, `a_repeated_mapping_changes_nothing`, `a_mapping_with_no_genera`, `a_mapping_without_a_genus_list_changes_nothing`, `bodies_shown`, `a_body_cleared_by_a_death_is_still_shown`, `genera_not_analysed`, `genus_names_from_the_table_or_the_line` |
| 10 | Body and system names are game facts by the invariant. | `TestExobiologyNames` (`commander`, new) with the subtests `body_named_by_an_approach`, `body_named_by_a_mapping`, `the_last_name_given`, `a_blank_name_changes_nothing`, `named_for_no_commander`, `named_before_any_login`, `system_named_by_place_lines`, `system_named_by_an_approach`, `a_body_never_named`, `a_system_never_named` |
| 11 | The query and the view follow contract 3.7 and 3.8. | `TestExobiologyQuery` (`commander`, new) with the subtests `everything`, `by_system`, `by_system_ignores_case_and_spaces`, `by_bodies`, `bodies_by_fold`, `distinct_names_stay_apart`, `a_name_matched_to_no_body`, `a_body_mapped_with_no_genera`, `a_body_never_mapped`, `unsold_only`, `unsold_only_with_bodies`, `system_and_bodies_together`, `blank_filters_are_none`, `newest_first`, `values_and_unsure`, `value_not_known`, `totals_of_the_bodies_kept`, `unmatched_items_whatever_the_filter`, `species_and_genera_bounded`, `not_known_without_a_commander`, `counts_from`, `the_query_is_not_changed`; `TestExobiologyProgressWords` (new) |
| 12 | The question reads the whole look-back and no side file, its answer does not depend on what was asked before, and its view carries the newer-game warning; the reflection still finds 19 questions; no view holds the account id; every event carries its time. | `TestExobiologyNeedsTheWholeLookBack` (`commander`, new) with the subtests `reads_every_file_inside_the_look_back`, `reads_no_side_file`, `the_same_whatever_was_asked_before`, `newer_game_warning`; `TestGameNewerThanChecked/every_view`; `TestNoViewHoldsTheAccountID`; `TestEveryEventCarriesItsTime`; Validation step 6 |
| 13 | The journal check can fail, and prints counts only. | `TestLiveExobiologyLogic` (`livecheck`, new) with the subtests `matching`, `a_dropped_line_fails`, `each_pair_that_differs_fails`, `a_scan_type_not_known_fails`, `a_value_that_differs_fails`, `a_value_not_known_is_reported`, `unmatched_items_are_reported`, `no_exobiology_lines_passes`, `count_line` |
| 14 | On the owner's journals the reader takes every exobiology line whole and the table holds the values the owner's sales paid; every journal check of the checkout's `CLAUDE.md` passes; the built program answers, printing no value. | Validation steps 13, 14, 15 and 16 |
| 15 | No import row is widened, and nothing outside this plan's packages changes. | `TestImports`, `TestEveryPackageIsListed` (`archtest`); Validation step 6 |
| 16 | The docs say what is built. | Validation step 19 |

## Suggested split

A hint only. B needs A's lookups for nothing but its tests; C needs A and B; D needs C; E needs all.

| Part | Files | True when done | Model |
|---|---|---|---|
| A. The tables | `internal/gamedata` (the two `.tsv` files, a new file, `table.go`, the manifest, the tests), `NOTICE` | Criteria 1 to 3 | Sonnet, high: it follows `powerplay_goods.go` and the `unsure` column of `materials.go` exactly, every row, reason and key is given in contract 1, and the manifest's notes are said in contract 1.6 |
| B. The lines | `commander/events.go` and the new events file; `journal` (decoders, `ApproachBody`, the `displayText` comment); `journaltest` (builders, `bodyKeys`, `Every`) | Criteria 4 to 6 | Sonnet, high: it follows `trades.go` of `journal` and of `journaltest`, `field`, `required` and `displayText` as they are used there, and every key is pinned in contract 2 |
| C. The ledger | `commander`: names, runs, mapping, sales, view, query, question, needs, `state.go` | Criteria 7 to 12 | Opus: it builds the protected rules and their edges |
| D. The journal check | `livecheck` | Criterion 13 | Opus: it reads the owner's journals, and what it may print is a privacy rule |
| E. Docs | the five doc comments, `CLAUDE.md` | Criterion 16 | Opus: the doc comments and `CLAUDE.md` are judgment |

## Manual checks after the run

1. **After the owner's next exobiology session with a sale at Vista Genomics,** run the journal checks of `CLAUDE.md`'s Commands. In the line `live exobiology:`, each figure equals its `raw_` figure, `scan_types_not_known=0` and `values_differing=0`; `values_differing` above 0 means a sale paid a value the species table does not hold, which the owner decides on.
2. **If the owner scans an Anemone, a Sinuous Tuber or an Amphora Plant,** tell the session: the three genus names held in doubt and the second key `tube` can then be checked against the game's own line, which no source read has shown.

The PR description must carry all of this section.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network. This plan changes nothing a search runs through, so the live tests against Spansh are not among the steps, and neither is the cross-check of the tables.
- Steps 13, 14, 15 and 16 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state, and none commits or changes a tracked file.
- Where a step compares with `origin/feat/searches`, it uses the branch as the checkout already has it. It was fetched when this cycle's worktree was made, so each line a comparison prints is of this cycle's change.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The acceptance criteria table of the plan names every subtest the steps refer to by criterion.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real journals prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- Step 17 fails if any `elite-mcp.exe` or `elite-mcp.test.exe` is running on this PC, whoever started it.
- An adjustment to a contract is reported in the pull request's description. A step that names an adjusted thing is run against what was built; a step that checks an invariant is run as written.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/search internal/spansh internal/searchtools internal/statetools internal/app internal/scenarios internal/mcptest internal/match internal/upstream internal/config internal/engineering internal/toolkit internal/archtest/rules_test.go cmd README.md docs/features.md docs/acceptance-questions.md internal/commander/game_version_test.go internal/commander/market_test.go internal/journal/display_text_test.go internal/journal/journaltest/politics_test.go`. It exits 0 and prints nothing: no tool, scenario, golden file or stored folder changed, and the tests that must pass unchanged, `TestGameNewerThanChecked` with its 19 among them, are the merged ones. Then run `grep -c "len(got) != 19" internal/commander/game_version_test.go`. It prints `1`.
7. Run `grep '^codex_ent_' internal/gamedata/data/organic_species.tsv | tr -d '\r' | cut -f1-3 | LC_ALL=C sort | sha256sum`. The output starts with `ef62bbbca812a4a27d1ddbe2352c86fc23446d9e0b320c3f6dc6cfb0c3ed84ab`. Then run `grep -c '^codex_ent_' internal/gamedata/data/organic_species.tsv`. It prints `118`. Then run `grep '^codex_ent_' internal/gamedata/data/organic_species.tsv | tr -d '\r' | cut -f2 | grep -cx 50000`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -v '^#' internal/gamedata/data/organic_genera.tsv | tr -d '\r' | cut -f1-3 | grep -v '^genus' | grep . | LC_ALL=C sort | sha256sum`. The output starts with `75af0503c3d0bb2011d4380efd1c383ed4b9c4dbfe8f391b3b81240bde48ab3f`. Then run `grep -v '^#' internal/gamedata/data/organic_genera.tsv | tr -d '\r' | cut -f1-3 | grep -v '^genus' | grep -c .`. It prints `22`. Then run `grep -c '"organic_species"' internal/gamedata/data/manifest.json`, `grep -c '"organic_genera"' internal/gamedata/data/manifest.json`, `grep -c '"observatory-plugins"' internal/gamedata/data/manifest.json`, `grep -c '"ed-journals"' internal/gamedata/data/manifest.json`, `grep -c "organic_species.tsv" NOTICE` and `grep -c "organic_genera.tsv" NOTICE`. Each prints `1` or more. Then run `grep -rli "bioscan" internal cmd NOTICE`. It prints `internal/gamedata/data/manifest.json` and nothing else. Then run `grep -cE '^\s*"(ScanOrganic|SellOrganicData|SAASignalsFound)":' internal/journal/decode.go`. It prints `3`. Then run `grep -c '"Scan":' internal/journal/decode.go`. It prints `0`.
8. Foreground, timeout 600000 ms. Run `go test ./internal/gamedata -count=1 -v -run '^(TestOrganicSpecies|TestGenera|TestGenusBySymbol|TestTableIntegrity|TestLoadersRejectBadFiles|TestTablesLoadOnce|TestNothingLoadsBeforeFirstUse|TestManifestNamesOnlyAllowedSourcesForCopies)$'`. The output has a `--- PASS:` line for each of the eight tests, for `TestTableIntegrity/organic_species` and `TestTableIntegrity/organic_genera`, and for every subtest named in criteria 1, 2 and 3, `TestOrganicSpecies/no_placeholder_value`, `TestOrganicSpecies/the_four_unsure_rows` and `TestGenera/twenty_two_rows_in_order` among them, and no `--- FAIL` line.
9. Foreground, timeout 600000 ms. Run `go test ./internal/journal ./internal/journal/journaltest -count=1 -v -run '^(TestDecodeExobiology|TestDecodeApproachBodyID|TestExobiologyBuildersWriteWhatTheyAreGiven|TestBodyLinesWriteBodyID|TestDecodeTable|TestEveryBuilderWritesALineItsDecoderReads|TestOptionalFieldsMayBeAbsent|TestOnlyKnownEventsAreDecoded|TestChatAndSocialLinesHaveNoDecoder|TestDisplayTexts|TestNewFieldsAtZeroWriteTheLineOfBefore)$'`. The output has a `--- PASS:` line for each of the eleven tests and for every subtest named in criteria 4, 5 and 6, `TestBodyLinesWriteBodyID/approach_body_unset_writes_3` and `TestBodyLinesWriteBodyID/leave_body_unset_writes_3` among them, and no `--- FAIL` line. Then run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it has a line `PASS`, ends with a line starting `ok`, and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
10. Foreground, timeout 600000 ms. Run `go test ./internal/commander -count=1 -v -run '^(TestExobiologyRuns|TestExobiologySales|TestExobiologyMapping|TestExobiologyNames|TestExobiologyQuery|TestExobiologyProgressWords|TestExobiologyNeedsTheWholeLookBack|TestGameNewerThanChecked|TestNoViewHoldsTheAccountID|TestEveryEventCarriesItsTime|TestValuesHaveNames|TestMarketFileIsReadByTheMarketQuestionAlone|TestLoginArrivesInParts|TestCommandersAreKeptApart|TestBodyAndStation|TestStateAndTrackerAgree|TestNeeds|TestWalkBack|TestTradeLedger|TestTradesNeedTheWholeLookBack|TestTrackerFinesAndBounties|TestTrackerVouchers)$'`. The output has a `--- PASS:` line for each of the twenty-two tests, for `TestGameNewerThanChecked/every_view`, and for every subtest named in criteria 7 to 12, among them these, each of which alone holds a protected rule: `TestExobiologyRuns/log_sample_sample_analyse`, `/a_log_of_another_species_drops_the_unfinished_run`, `/a_log_on_another_body_drops_the_unfinished_run`, `/a_log_of_the_same_species_on_the_same_body_begins_it_again`, `/a_late_analyse_finishes_a_dropped_run`, `/a_death_clears_unsold_and_unfinished`, `/a_resurrect_clears_nothing`; `TestExobiologySales/a_sale_matches_the_oldest_unsold_analysis`, `/a_sale_of_one_of_two_analyses_of_one_species`; `TestExobiologyMapping/bodies_shown`, `/a_body_cleared_by_a_death_is_still_shown`; and `TestExobiologyQuery/distinct_names_stay_apart` and `TestExobiologyNeedsTheWholeLookBack/the_same_whatever_was_asked_before`. There is no `--- FAIL` line.
11. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -v -run '^(TestLiveExobiologyLogic|TestRawLineRule|TestLiveTradesLogic)$'`. The output has a `--- PASS:` line for each of the three tests and for every subtest named in criterion 13, and no `--- FAIL` line. The real journal folder is not read.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then, foreground, timeout 600000 ms, run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata`. The lines of `commander` and `journal` each report coverage of 95.0% of statements or more, and the line of `gamedata` 97.0% or more.
13. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, and for the three other tests named, and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState` and for every state scenario under it, each of which also has a line that holds `live state:` and ends in `pass`; this plan adds no scenario. There is no `--- SKIP` line and no `--- FAIL` line. If the output has the words `journal folder not found`, this step could not run; it has not failed.
14. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^TestLiveExobiology$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestLiveExobiology`, no `--- SKIP` line and no `--- FAIL` line, and one line that holds `live exobiology:`, on which each of these pairs is followed by one and the same number: `scans=` and `raw_scans=`, `sales=` and `raw_sales=`, `sale_items=` and `raw_sale_items=`, `mappings=` and `raw_mappings=`, `genera=` and `raw_genera=`, `approach_ids=` and `raw_approach_ids=`; on which `scan_types_not_known=0` and `values_differing=0`; and on which `scans=`, `sales=`, `sale_items=`, `mappings=`, `genera=`, `approach_ids=` and `values_confirmed=` are each followed by a number of 1 or more: the folder held 78 scans, 7 sales of 19 items, all 19 at the table's value, 45 mapping lines with 83 genus entries and 62 approaches with a body id when this plan was written. `values_not_known=`, `bodies=`, `bodies_not_named=`, `unsold=` and `items_unmatched=` are recorded and fail nothing. Record the line in the results. If the test says the journal folder was not found, this step could not run; it has not failed.
15. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, in the foreground with a timeout of 600000 ms; each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line, and the first command's output has a `--- PASS:` line for `TestLiveExobiology` and for `TestLiveTrades`. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Traps". If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run `grep -c "ScanOrganic" internal/journal/doc.go internal/journal/journaltest/doc.go internal/commander/doc.go internal/livecheck/doc.go`. Each of the four lines printed ends in a number of 1 or more. Then run `grep -c "BodyID" internal/journal/doc.go internal/journal/journaltest/doc.go`. Each of the two lines ends in a number of 1 or more. Then run `grep -c "|Trades|Exobiology)" CLAUDE.md internal/livecheck/doc.go`. Each of the two lines ends in a number of 1 or more. Then run `grep -c "live exobiology:" CLAUDE.md`. It prints `1` or more. Then run ``sed -n 's#^//[ ]\{0,1\}##p' internal/livecheck/doc.go | tr '\n' ' ' | grep -c 'live exobiology:'``. It prints `1`. Then run `grep -c "Species_Localised" internal/journal/doc.go`, `grep -c "Tracker.Exobiology" internal/commander/doc.go`, `grep -c "organic_species" internal/gamedata/doc.go`, `grep -c "Genera()" internal/gamedata/doc.go`, `grep -c "TestLiveExobiology" internal/livecheck/doc.go`, `grep -c "OrganicSpecies.cs" CLAUDE.md` and `grep -ci "exobiology" internal/commander/state.go`. Each prints `1` or more. Then run ``sed -n 's#^//[ ]\{0,1\}##p' internal/gamedata/doc.go | tr '\n' ' ' | grep -c 'thirteen tables'``. It prints `1`. Then run ``sed -n 's#^//[ ]\{0,1\}##p' internal/gamedata/doc.go | tr '\n' ' ' | grep -c 'eleven tables'``. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected).
