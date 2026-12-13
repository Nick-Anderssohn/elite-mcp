# The current market: a new state tool from Market.json

**Promote:** yes — it adds one whole state tool on a fifth side file, and leaves nothing half-built that a user can reach; no text it ships names a later plan's work.

## Goal

The owner asked for the market of the station they last opened the commodity market at, read from the game's own `Market.json` (`docs/feature-requests.md`, "Fifth round: trade and smuggling", row 3).

1. The reader reads `Market.json` as a fifth side file, through the one side-file routine, with the four states every side file has: absent, present, not ready, unusable.
2. `commander` holds what the file says: the station, its system and type, the file's own time, the commodities the station trades in the file's order with the game's figures, the count of those it does not trade, and whether the file is of the station the player is at now, judged by market id.
3. A new state tool, `current_market`, gives that a page at a time, with the game's figures passed on as written, and says what is and is not known of `MeanPrice` and of the undocumented `IllegalElsewhere`.
4. The server instructions name the tool, in at most 80 new characters.
5. The live side-file check reads `Market.json` too.

## Background

- **The file is the last commodity market opened, not the station the player is at.** On the build PC, read twice on 2026-12-12, its market id was that of the journal's last `Market` line and not that of the last `Docked` line (`docs/research/trade-and-smuggling.md`, 1.5). So the tool shows the file whatever station it is of and says whether the player is at that station now; it does not refuse a file of another station.
- **The file lists many commodities a station does not trade.** 222 of its 388 items have stock 0 and demand 0 with both prices above 0, every rare good among them. So a price above 0 does not mean the station trades a commodity. On the same file the game's flags fit the figures exactly: `Producer` is true exactly when `Stock` is above 0, and `Consumer` exactly when `Demand` and `DemandBracket` are above 0 and `BuyPrice` is 0. Every item in stock has `Demand` 1 and `DemandBracket` 0. The rule this gives, in the game's own figures: a commodity is traded when its stock or its demand is above 0; the others are left out and counted.
- **No source documents `MeanPrice`, the brackets, `Producer`, `Consumer` or `Rare`.** Frontier's journal manual v38 and the community's journal schemas name the keys and their types only. By its name `MeanPrice` is probably the market screen's galactic average, a figure Frontier sets and has changed in its updates (research, 3.6). No source ties a black market's price to it (3.3). The tool passes each on as written and its texts say only that.
- **`IllegalElsewhere` is documented nowhere.** It is in neither the manual v38 nor the schemas at commit `128c100` (whose item schema allows no other key). It was on every item of the file of update 4.5.0.0, true on 59, and not in a file of 4.4.2.1 read on 2026-12-02. What it means is not known. No line or file of the game says which commodities are illegal at a station (research, 1.6). So the tool passes the flag on as written and never says that a commodity is legal or illegal at the station.
- **The prices are the player's.** On 2026-12-12 the file's `BuyPrice` equalled the `BuyPrice` of each of the 8 `MarketBuy` lines written at its market, commodity for commodity: `BuyPrice` is what the player pays, as on the journal line of the same name, and `SellPrice`, by the same naming, what the station pays.
- **A side file that is whole and refused is not a file caught mid-write** (cycle 29). A key of an unexpected type makes the whole file unusable, with the existing warning, and the live side-file check fails on it. That is how a change of the game's format is seen, so no key beyond what the answer cannot do without is required.

## Read first

- `CLAUDE.md`, whole (a short map), and the doc comments of `commander`, `journal`, `journaltest`, `statetools`, `app`, `scenarios` and `livecheck` (`internal/commander/doc.go`, `internal/journal/doc.go`, `internal/journal/journaltest/doc.go`, `internal/statetools/doc.go`, `internal/app/doc.go`, `internal/scenarios/doc.go`, `internal/livecheck/doc.go`) word for word.
- `docs/research/trade-and-smuggling.md`: sections 1.5 and 1.6, 3.3, 3.4 and 3.6. `docs/feature-requests.md`, "Fifth round": row 3.
- `internal/journal/side.go`, whole: `readSide`, `readSideIn`, `sideDecoder`, `decodeModulesInfo` (the model of a decoder whose optional key of the wrong type refuses the file). `lines.go`: `field`, `required`, `displayText`, `text`. `side_test.go`: `sideCases`, `TestSideFileUnusable`, `TestEverySideFileReadsThroughTheRoutine`, `FuzzModulesInfoFile`.
- `internal/journal/journaltest/side.go`: `ModulesInfo`, `NavRoute`, `fileList`, `WriteSide`, `HalfSide`. `events.go`: the `Default...` constants. `journaltest_test.go`: `TestWritesLinesAsTheGameDoes/side_file_builders`.
- `internal/commander/source.go`, whole. `views.go`: `Known`, `WarningKind`, `SideFileKind`, `Meta`, the views. `route.go`: `judgeRoute`, the model of a judge. `state.go`: `judgeStatus`, `sideFileWarnings`, `setStation`, `clearStation`, the `Docked`, `Undocked`, `Located`, `CarrierJumped`, `Disembarked` cases of `Apply`. `storage.go`: `dockedAt`, `stationShown`, `nameStations`. `power.go`: `ofAnotherCommander`. `tracker.go`: `question`, `reading`, `ask`, `Route`, `Cargo`. `needs.go`: `placeNeeds`.
- `internal/commander/helpers_test.go`: `fakeSource`. `side_test.go`: `TestSideFileUnusableIsWarned`. `game_version_test.go`: `views`, `TestGameNewerThanChecked/every_view`. `engineering_inputs_test.go`: the helper that sums a fake source's side-file reads. `rules_test.go`: `TestValuesHaveNames`.
- `internal/statetools/signals.go`, whole: the model of a paged state tool. `route.go`: `routePart`, the model of the words of a part a side file supplies. `envelope.go`: `sideFileNames`, `warningWhy`, `part`, `part.missing`, `displayOr`, `newEnvelope`, `ask`. `paging.go`: `pageOf`. `statetools.go`: `Tracker`, `Register`. `cargo.go`: how a commodity's name and code are shown.
- In the tests of `statetools`: `helpers_test.go` (`fakeTracker`), `status_test.go` (`TestDescriptionRules`, `descriptionRules`, `TestOnlyListedFieldsReachTheModel`, `TestLargestAnswerFitsBudget`), `envelope_test.go` (`TestWarningWording`, `stateTools`, `timePropertyWords`), `paging_test.go`, `tools_shared_test.go` (`TestSchemaComesFromDomain`, `largestWarnings`, `fitsBudget`, `longText`), `signals_test.go` (`largestCurrentSystemSignals`).
- `internal/app/app.go`: `instructions`, `synthesisWords`. `app_test.go`: `maxInstructionsChars`, `TestInstructionsNameEveryTool`, `TestInstructionsNameSynthesisBriefly` (the model of the new words test), `stateTools`, `TestToolAnnotations`. `side_files_e2e_test.go`, `signals_e2e_test.go`, `golden_test.go`, `e2e_test.go`.
- `internal/scenarios/scenarios.go`: `Scenario`, `rowsKeys`, `SG1` to `SG3`. `livecheck.go`: the rules it builds live checks from. `livecheck_test.go`: `TestLiveChecks`. `journals_test.go`: the folder builders, `TestStoredJournalsMatchTheirBuilders`.
- `cmd/elite-mcp/process_test.go`: `askEachOnItsFolder`, the subtests that call it. `livestate_test.go`: `markedAnswer`, `brokenAnswers`, `TestLiveStatePrintsNoValue`.
- `internal/livecheck/sidefiles_test.go` and `sidefiles_logic_test.go`, whole. `doc.go`.

## Builds on

Written against `feat/searches` at `529f4b3`, which holds cycles 1 to 37 and the criminal security fix (Spansh's criminal security levels sent by their new name, and by their raw key while Spansh still lists it). Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Earlier plans of the same run may have merged before this one. This plan uses two things they make, and takes care of what they may have changed:

- **`maxInstructionsChars`, 4,090.** The server instructions may be up to 4,089 characters: every check is `n >= maxInstructionsChars`. An earlier plan of the run sets it and shortens the existing text. If it is not 4,090 when this plan runs, this plan sets it. The need: the instructions name every tool, Claude Code cuts them at 4,096, and this plan adds 78 characters, at most 80.
- **The lists and counts of tools.** Each holds one more tool than before this change, whatever the number was: `internal/app/testdata/tool_list.json`, the golden schemas, the words of `TestInstructionsNameEveryTool`, the count in words in `README.md`, the `stateTools` map of `internal/app/app_test.go` (`TestToolAnnotations` takes a tool missing from it to be open-world), and the `stateTools` list of `internal/statetools/envelope_test.go`. A comment there or on `envelopeSentences` in `internal/statetools/envelope.go` that states a number of tools is raised by one; at `529f4b3` neither states one, and no count is put back. This plan states no number of tools.
- **Other plans of the run** may have added a `Tracker` question and its view to `commander`, decoders, `journaltest` builders, warnings to `statetools`' tables, scenarios, a top-level property to `markedAnswer`, and a journal check to `CLAUDE.md`'s Commands. This plan adds to what is there and changes none of it. `TestGameNewerThanChecked/every_view` wants one more question than the merged code holds, whatever that number is.

## What was measured

On 2026-12-12, on the build PC, read-only, by throwaway scripts that printed counts, key names, JSON types and yes-or-no answers only.

| Fact | Value |
|---|---|
| `Market.json`, top level | Exactly `timestamp`, `event`, `MarketID` (integer), `StationName`, `StationType`, `StarSystem` (strings) and `Items` (array). No `StationName_Localised`. CR LF line ends, no byte-order mark. One line with the top keys and `"Items":[ `, then one item to a line, then ` ] }`. |
| Its items | 388, each with the same 16 keys: `id`, `BuyPrice`, `SellPrice`, `MeanPrice`, `Stock`, `Demand`, `StockBracket`, `DemandBracket` (integers, at most 9 digits), `Name`, `Name_Localised`, `Category`, `Category_Localised` (strings), `Consumer`, `Producer`, `Rare`, `IllegalElsewhere` (booleans). Every `Name` is a lower-case `$..._name;` symbol, every `Category` a `$MARKET_category_...;` symbol, 15 of them. |
| Traded and not | Stock above 0: 68, each a producer, each with `Demand` 1 and `DemandBracket` 0. Demand above 0 and stock 0: 98, each a consumer with `BuyPrice` 0. Neither: 222, both prices above 0, 141 of them rare. So 166 traded. `IllegalElsewhere` true on 59, 15 of them traded. `MeanPrice` 0 on 3, none traded. Brackets from 0 to 3. |
| Order of the items | By `id`, ascending. Not grouped by category (158 changes of category along the list) and not by name. |
| Longest texts | `Name_Localised` 34 characters, `Category_Localised` 20, `Name` 38, `Category` 38. |
| The file and the journal | 42 journal files; 32 `Market` lines, 29 with the six keys of the file but `Items`, 3 also with `CarrierDockingAccess`. The file's market id, station name and timestamp equal those of the last `Market` line; its market id is not that of the last `Docked` line. 130 `Docked` lines carry a `MarketID`. 8 `MarketBuy` lines name the file's market; on each, `BuyPrice` equals the file's `BuyPrice` of that commodity. |
| Frontier's journal manual v38 and the community's journal schemas | As the research records them (1.2, 1.5): the manual lists 13 item keys, and the schemas those and the two `_Localised` keys; neither names `IllegalElsewhere`. The schemas at commit `128c100eff4dfbf414e921784744348ecf8cdd25` (shallow clone, 2026-12-12) give `Market` with `MarketID` integer, `StationName`, `StationName_Localised` (example: a colonisation ship's display name), `StationType`, `CarrierDockingAccess` and `StarSystem` strings, `Items` an array, each item's keys with the types above, and no `IllegalElsewhere`. The manual's PDF could not be read as text here; nothing in this plan rests on its wording beyond what the research recorded. |
| `TestLiveSideFiles` today | `live side files: status=present modules_info=present nav_route=present cargo=present tries=1`. |
| The server instructions | 3,945 characters at `529f4b3`, under 4,000. The words this plan adds are 78 characters. |
| The largest answers of the state tools today | 6,357 to 61,376 of 70,000 characters. A `current_market` row with every name 60 characters and every figure 9 digits is 435 characters of JSON; 100 of them with every warning come to about 50,000. |
| Coverage of statements today | `commander` 98.2%, `journal` 98.3%, `statetools` 97.4%. |
| `TestGameNewerThanChecked/every_view` | Wants 17 questions at `529f4b3`. |

Not measured, with what to do:

- **A file of a fleet carrier's market, or of a colonisation ship's.** The schemas give `StationName_Localised` for the second; the station's name is read beside it. Neither was in a file read.
- **Whether opening a black market writes the file.** One black market sale had no `Market` line before it (research, 1.5). The tool says only that this is not known.
- **The largest answer** is an estimate; `TestLargestAnswerFitsBudget/current_market` measures it. If it does not fit 70,000, `commander.MaxMarketRows` is lowered; no field is dropped.

## What changes

| Path | What happens |
|---|---|
| `internal/commander/source.go`, `views.go` | `Source` gains `Market`; the file's type crosses it; `SideFileKind` gains `MarketSideFile`; `Known` gains `MarketIDNotGiven`; the view (contracts 2, 3). |
| `internal/commander`: a new file, `tracker.go`, `needs.go` if the question's needs get a name of their own, `state.go` (the comment that lists the judges) | The question, the judge and the page bounds (contract 3). |
| `internal/commander/*_test.go` | `fakeSource` reads a market file and counts its reads; the helper that sums a fake source's side-file reads counts it; `TestMarket`, `TestMarketFileIsReadByTheMarketQuestionAlone` (new); `TestSideFileUnusableIsWarned` gains `market`; `TestValuesHaveNames` gains the new `Known`; `TestGameNewerThanChecked/every_view` wants one more question than before. |
| `internal/journal/side.go` (or a new `market.go` beside it), `side_test.go` | `Reader.Market`, the decoder, `TestMarketFile`, `FuzzMarketFile` (new); `sideCases`, `TestSideFileUnusable` and `TestEverySideFileReadsThroughTheRoutine` gain the market file (contract 1). |
| `internal/journal/journaltest/side.go` (or a new `market.go`), `journaltest_test.go` | The builder of `Market.json`'s content and its name (contract 1.8); a new subtest of `TestWritesLinesAsTheGameDoes`, `market_file_builder`, holds its layout. |
| `internal/statetools`: a new file, `statetools.go`, `envelope.go`, their tests | The tool (contract 4); the file's name in `sideFileNames`; the words of `MarketIDNotGiven` in `part.missing`. |
| `internal/livecheck/sidefiles_test.go`, `sidefiles_logic_test.go`, `doc.go` | The side-file check reads the fifth file (contract 6). |
| `internal/scenarios/scenarios.go`, `livecheck.go`, `journals_test.go`, `livecheck_test.go`; `internal/scenarios/testdata/journals/market_file/` (new) | Three scenarios, `CM1` to `CM3`, one stored folder (contract 7). |
| `internal/app/app.go`, `app_test.go`, a new test through the reader, `side_files_e2e_test.go`, `testdata/tool_list.json`, `testdata/schemas/current_market.json` (new), `testdata/scenarios/CM1.json`, `CM2.json`, `CM3.json` (new) | The instructions and their limit; golden files; the tests of contract 7. |
| `cmd/elite-mcp/process_test.go`, `livestate_test.go` | A subtest that asks the three scenarios of the built program; `markedAnswer` gains what the new live checks read. |
| `internal/commander/doc.go`, `internal/journal/doc.go`, `internal/journal/journaltest/doc.go`, `internal/statetools/doc.go`, `internal/app/doc.go`, `internal/livecheck/doc.go`, `CLAUDE.md` ("When the game updates"), `README.md`, `docs/features.md`, `docs/acceptance-questions.md` | Contract 8. |

Nothing changes in `internal/search`, `spansh`, `searchtools`, `match`, `upstream`, `config`, `engineering`, `gamedata` or `toolkit`, or in `internal/archtest/rules_test.go`. `toolkit.ResultBudgetChars` stays 70,000. No package is added. No decoder of a journal line is added and `journaltest`'s `Every` does not change: the `Market` journal line has no row, and the file's builder is a side file's. No existing stored journal folder changes, and no existing golden file but `tool_list.json`. No `commander.WarningKind` is added. `gamedata.CheckedGameVersion` stays as it is.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves otherwise), build what works, keep the need each contract states, and report in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not pin are the implementer's.

### 0. What crosses a plan boundary

Other plans of the same run touch the same files; each row is what this plan must keep, and why.

| Thing | What this plan does | The need | Kind |
|---|---|---|---|
| `maxInstructionsChars`, 4,090, checked as `n >= maxInstructionsChars` | Sets it if it is not 4,090; adds 78 characters, at most 80 | Every tool is named in the instructions; Claude Code cuts them at 4,096; the run's plans share the room | Pinned contract |
| The lists and counts of tools (`tool_list.json`, the golden schemas, `TestInstructionsNameEveryTool`'s words, `README.md`'s count in words, the two `stateTools`, a comment that states a number of tools) | Each holds one more tool than before; no number is written | Every list matches the tools the server offers | Pinned contract |
| The answer budget, `toolkit.ResultBudgetChars`, 70,000 | The new tool's largest answer is held by a budget test with a floor (contract 4.7) | The owner's answer budget | Invariant |
| Scenario ids and stored folders | `CM1` to `CM3`; the folder `market_file` | Two plans that take the same id or folder collide | Pinned contract |
| The count of scenarios `TestLiveState` runs | Not pinned; Validation step 13 requires each new scenario's own pass line | Another plan may add scenarios first | Pinned contract |
| `markedAnswer` in `cmd/elite-mcp/livestate_test.go` | Gains the fields the new live checks read; no new rule needs a row count or a property another scenario's rule contradicts (contract 7.3) | One answer must pass every `LiveCheck` | Pinned contract |
| `TestGameNewerThanChecked/every_view` | `Tracker.Market` takes a context alone, so the test wants one more question than the merged code holds | It counts the questions by reflection | Pinned contract |
| The decoder table and `journaltest`'s `Every` | Neither changes: the `Market` journal line has no row, and the builder of `Market.json` is a side file's, outside `Every` | Another plan adds trade lines to both | Pinned contract |
| The journal checks and the words on them in the doc comment of `internal/livecheck` | `Market.json` joins the side-file check, and every text that counts the side files says five; Validation step 15 runs the checks as the checkout's `CLAUDE.md` gives them and names no other plan's check | Another plan adds a journal check | Pinned contract |

These names are pinned, because parts of the cycle, the steps of Validation or a model meet at them: `commander.Source`'s method `Market` and the type `MarketFile`; `MarketSideFile`; `MarketIDNotGiven`; `Tracker.Market` and `MarketView`; `DefaultMarketRows` and `MaxMarketRows`; the tool's name, its two arguments and every property of contract 4.2; the stored folder `market_file` and the scenario ids; the line `live side files:` and its word `market=`; and the test names of the acceptance criteria.

### 1. The file, in `journal`

1. **Invariant:** `Market.json` is read through the one side-file routine, which alone decides whether it is absent, present, not ready or unusable, as for the four other side files. <!-- PROTECTED --> It is the owner's rule that every side file the server reads is read with one rule of retry. `TestSideFileUnusable/Market` and `TestEverySideFileReadsThroughTheRoutine/Market` hold it.
2. `Reader.Market` reads, through `readSide`, the file `Market.json` of the journal folder, as `Reader.Cargo` reads `Cargo.json`. Its error is the context's, the wait's or a `*commander.FolderError`, as for every side file.
3. **What the decoder requires,** and nothing else: the file's `timestamp`; `Items`, a JSON array, which may be empty; and in each item a `Name` that is a text, not empty and not only spaces. Content that lacks any of these is refused, so whole content is unusable.
4. **What it reads apart,** each not given when the key is absent or `null`: `MarketID`, a whole number of 64 bits (the project's `MarketID`); `StationName`, `StationType` and `StarSystem`, each a text, not given when empty or only spaces; and in each item `Category`, a text; `BuyPrice`, `SellPrice`, `MeanPrice`, `Stock`, `Demand`, `StockBracket` and `DemandBracket`, whole numbers of 64 bits, each kept as the file writes it whatever its size or sign; and `Consumer`, `Producer`, `Rare` and `IllegalElsewhere`, booleans. A value of another JSON type than the key's (a text for a number, a fraction for a whole number, a number for a text) makes the file unusable, as a `Power` that is not a number does for `ModulesInfo.json`. The names, places and JSON types are those the community's journal schemas give at commit `128c100`, and `IllegalElsewhere`'s, which they do not name, those of the files of update 4.5.0.0; nothing is required because the schemas require it.
5. **Three display texts,** each read as a raw value through `displayText`, the one function that says when a twin holds a display text, and given beside its plain value, never in its place: `StationName_Localised`; and each item's `Name_Localised` and `Category_Localised`. None makes the file unusable, whatever its value.
6. Not read: `event`, an item's `id`, `CarrierDockingAccess`, and every other key. The items keep the file's order.
7. `FuzzMarketFile` holds the decoder as `FuzzModulesInfoFile` holds its own: no content panics; content that is refused gives nothing; content that is accepted gives a list, possibly empty; and a value not given holds no value.
8. **The builder,** in `journaltest`: the file's name and the content of `Market.json`, written as the game writes it, the top keys and `"Items":[ ` on the first line, one item to a line, CR LF ends, with the keys the reader does not read (`event`, `id`). Its defaults are the station of the package's defaults (`DefaultStation`, `DefaultStationType`, `DefaultSystem`, `DefaultMarketID`), so that a default docked `Location` and a default market file are of one station, and a few items with real commodity codes, made-up ids and made-up figures. Each number and flag of an item can be written as given, a text or a fraction among them, so that a test can write a file the reader refuses; a key can be left out; a display text left unset writes no key. It does not join `Every`, which lists journal lines.

### 2. Across `commander.Source`

1. `Source` gains one method, `Market(ctx) (SideFile[MarketFile], error)`, and nothing else of it changes. `MarketFile` is what the decoder gives, in the project's vocabulary: each value the file may leave out an `Opt`, the market id a `MarketID`. It holds no raw line and nothing of the file but what contract 1 reads.
2. `SideFileKind` gains `MarketSideFile`, after `CargoSideFile`. `statetools` names it `Market.json` in its words of a side file.

### 3. The question, in `commander`

1. `Tracker.Market(ctx) (MarketView, error)` runs through `ask`, the one path of every question. Its needs are a login and a place, those of `Place`, the place because whether the player is at the file's station is judged against it; and, when the player is at a station whose market id the state does not hold, every older journal file back to the line that gives it, or to the look-back cap. `setStation` keeps the market id of the station held when a line of the same station gives none, as an on-foot login in a station does, so without this need the answer would depend on whether another question had read older files. It reads `Market.json` once, in step 4, through a flag of `question`, after the journal, and judges it there. No need depends on the file's time. `MarketView` carries `Meta` and the market.
2. **Invariant:** `Market.json` is read by `Tracker.Market` alone; no other question reads it. `TestMarketFileIsReadByTheMarketQuestionAlone` holds it, over every question that takes a context alone.
3. **The judge,** in the order of `judgeRoute`:
   - a file absent: the market is not known, `NotWrittenYet`, with no warning;
   - a file not ready or unusable: not known, `NotWrittenYet`, with the warning `sideFileWarnings` gives for `MarketSideFile`;
   - no commander: not known, for the reason the route gives then;
   - a file stamped while another commander was playing, by `ofAnotherCommander`: not known, `NotWrittenYet`, with `WarnSideFileOfAnotherCommander` naming `MarketSideFile`, as every side file;
   - otherwise the market is known, as contract 3.4 to 3.6 give it.
4. **The market known:** the file's own time; the station's name as the file gives it, its `StationName_Localised` when given and otherwise its `StationName`, not given when it gives neither; the station's type and the system as the file writes them; the commodities traded; and how many the file lists that are not. The station's name is not looked up in the display texts the state keeps by name: the journal lines of the file's station may lie beyond what this question reads, so such a lookup would make the answer depend on what was asked before. The market id is used for contract 3.6 and is no part of the view.
5. **Traded:** an item is traded when its `Stock` or its `Demand` is given and above 0. The traded items keep the file's order. Each holds its code, the normal form of its `Name` by `gamedata.Normalize`; its display name; its category's code, the normal form of `Category`, and its display text; and the seven figures and four flags of contract 1.4, each given exactly when the file gave it, a 0 and a `false` among them. The count of the others is every item that is not traded. Needed by the tool, which sums nothing.
6. **Whether the player is at this station,** judged by market id alone, never by a name:
   - the place not known: not given, for the place's reason;
   - the file gives no market id: not given, `MarketIDNotGiven`;
   - the player at no station, neither docked nor on foot in one (the state holds no station): `false`;
   - the player at a station whose market id no journal line gave: not given, `MarketIDNotGiven`;
   - otherwise `true` when the file's market id is the station's, and `false` when it is not.

   "At a station" is what `dockedAt` reads: docked, or on foot in the station, with the station as the state's place rules set and clear it (`setStation`, `clearStation`, and the `Docked`, `Undocked`, `Located`, `Jumped`, `CarrierJumped`, `Disembarked` and `Died` cases of `Apply`); this plan does not change those rules.

   **Invariant:** whether the player is at the file's station is judged by comparing market ids and nothing else. <!-- PROTECTED --> The owner decided it so: a station's name can be a display text, a carrier's callsign or a colonisation ship's symbol. `TestMarket/same_name_another_market` and `TestMarket/another_name_same_market` hold it.

   Nothing of the answer depends on what was asked before but the one rule every side file shares: a file of another commander is judged by the logins the journals held show, as for `Status.json`, `NavRoute.json` and `Cargo.json`. `TestMarket/does_not_depend_on_what_was_asked_before` holds it, for one commander, among its cases an on-foot login at the station of a `Docked` in an older file, asked first alone and then after a question that reads the whole look-back.
7. `Known` gains `MarketIDNotGiven`: a judgement of whether a market file is of the station the player is at that the file's market id, or the station's, which no journal line gave, leaves open. Its `String` is `market id not given`.
8. `DefaultMarketRows` and `MaxMarketRows` are both 100, the page of the tool, as `commander` holds the page of every paged state tool. 100 holds the 166 traded rows of the real file in two pages and keeps the largest answer near 50,000 characters.

### 4. The tool, in `statetools`

1. `current_market` is read-only and not open-world. It takes `limit`, from 1 to `commander.MaxMarketRows`, default `commander.DefaultMarketRows`, and `page`, from 0, default 0, read through `pageOf`. The text of `page` is `Which page of commodities, from 0. ` followed by the sentence every paging tool ends it with, word for word.
2. The answer:

   | Property | What it is |
   |---|---|
   | `station` | the station's name, as commander gives it. Absent when the file gives none or the market is not known |
   | `station_type` | the station's type, the game's word, as the file writes it. Absent likewise |
   | `system` | the star system, as the file writes it. Absent likewise |
   | `market_as_of` | the file's own time, RFC 3339 in UTC: when the game wrote it, which it does each time the player opens a commodity market. Absent when the market is not known |
   | `player_at_this_station` | contract 3.6. Absent when it is not known, and then listed in `not_known` when the market is known |
   | `commodities` | one page of the traded rows, in the file's order. Empty when none is traded, when the page is past the last, or when the market is not known |
   | `commodities[].name` | the display name the game wrote, or the code when it wrote none |
   | `commodities[].code` | the code, in lower case: the same form as `ship_cargo`'s `code` |
   | `commodities[].category` | the category's display text, or its code when the file gives no text; absent when it gives neither |
   | `commodities[].buy_price_cr`, `sell_price_cr` | the price the player pays the station for one unit, and the price the station pays the player for one unit, in credits, as written |
   | `commodities[].mean_price_cr` | `MeanPrice`, as written |
   | `commodities[].stock`, `demand` | as written |
   | `commodities[].stock_bracket`, `demand_bracket` | as written |
   | `commodities[].producer`, `consumer`, `rare`, `illegal_elsewhere` | the game's four flags, as written |
   | `total` | how many commodities the station trades, on every page. Absent when the market is not known |
   | `not_traded` | how many commodities the file lists that the station does not trade, left out of every page. Present, 0 included, whenever the market is known |
   | `page`, `next_page` | as every paging tool gives them |

   Every figure and flag of a row is present exactly when the file gave it, a 0 and a `false` shown. A key the file does not give is left out with nothing in `not_known`, as a part absent from the game's line is in `current_system_politics`. The envelope follows, as in every state answer. A model reads these names, and the golden schema, the scenarios and their live checks hold them.
3. **Not known.** When the market is not known, `market` is listed in `not_known` and nothing else of the market is given. Its why, for `NotWrittenYet`, says that the game has not written its `Market.json`, or that the file could not be used and a warning then says why; its `how_to_get_it` says that the game writes `Market.json` each time the player opens a station's commodity market. When the market is known and `player_at_this_station` is not, that part is listed with its own why: for the place's reasons the shared words, with a `how_to_get_it` that the game writes where the player is at each login, jump and docking; for `MarketIDNotGiven`, words added to `part.missing` that say that the game's `Market.json`, or the journal line that placed the player at their station, gives no market id, so the server cannot tell whether they are the same station.
4. **Warnings** are the view's own. The tool adds none: it shows no row that a warning speaks of.
5. **Invariant:** every figure, the total and the count left out are `commander`'s; `statetools` pages and maps, and decides nothing of which commodities are traded. `TestCurrentMarketBuildsOutput/figures_are_commanders` holds it.
6. **Invariant:** no text a model reads from this tool (its description, its schema texts, a `not_known` text) says what `MeanPrice` or `IllegalElsewhere` means as a fact, or that a commodity is legal, illegal or prohibited at the station. <!-- PROTECTED --> No source says what either key means, and no file of the game says what a station prohibits. `TestCurrentMarketTexts/never_says_what_no_source_says` holds it, with a list of words no text of the tool may hold: `is the galactic average`, `illegal at this station`, `illegal here`, `prohibited here`, `banned here`.
7. **Invariant:** the largest `current_market` answer fits `toolkit.ResultBudgetChars`, 70,000, with every list bounded. <!-- PROTECTED --> It is the owner's budget for an answer. `TestLargestAnswerFitsBudget/current_market` builds it from `commander.MaxMarketRows` rows, every name, code and category 60 characters, every figure 999,999,999, every flag given, the station, its type and the system 60 characters each, and every warning kind as `largestWarnings` gives them, and asserts that the answer holds that many rows with every field before it measures. Validation step 10 holds the measure to a floor the unchanged tree cannot meet.

### 5. What the description says

Each statement is held by a subtest of `TestCurrentMarketTexts` or by `TestDescriptionRules/current_market`. The description is under 4,000 bytes, in ASCII, opens with `Reports the commodity market the player last opened in Elite Dangerous`, and ends with `envelopeSentences` and one example call, `{"page": 1}`. If it does not fit, the meaning of a property moves into that property's schema text; no statement is dropped.

1. What the tool reports: each commodity the station trades, with the price the player pays and the price the station pays, the mean price the game gives beside them, the stock and the demand; the station and its system; when the game wrote it; whether the player is at that station now. That it reads the game's `Market.json` and journal files on this PC, changes nothing and calls no outside service.
2. That the game writes `Market.json` each time the player opens a commodity market, so `market_as_of` says when the figures were taken, and prices, stock and demand change after it; that the market shown is the last one opened, whatever station it is of; that `player_at_this_station` says whether the player is docked at, or on foot in, that station now, judged by the station's market id, and that the figures can be from an earlier visit even then; that opening a black market is not known to write the file.
3. What `buy_price_cr` and `sell_price_cr` are, and that a price is shown even where the station has no stock or no demand.
4. **`meanPriceSentence`**, written once as a constant: that `mean_price_cr` is the game's `MeanPrice`, which no documentation explains; that by its name it is probably the galactic average the market screen shows, a figure Frontier sets and has changed in its updates; and that no source the server knows of ties a black market's price to it.
5. That `stock_bracket` and `demand_bracket` are the game's own levels and `producer`, `consumer` and `rare` the game's own flags; that no documentation says what they mean; that they are passed on as written.
6. **`illegalElsewhereSentence`**, written once as a constant: that `illegal_elsewhere` is the game's `IllegalElsewhere`, a key that neither Frontier's journal manual nor the community's journal schemas name, first seen in the files of the game's update 4.5.0.0; that what it means is not known, and by its name it would say that the commodity is illegal somewhere other than this station; that it does not say whether the commodity is legal here; and that no file of the game on this PC says which commodities a station prohibits.
7. That the file also lists commodities the station does not trade, with a stock and a demand of 0 and a price above 0; that they are left out and counted in `not_traded`, so a price alone does not mean that a station trades a commodity; and that whether a commodity the list leaves out is illegal at the station is not in the file.
8. The page: `commodities` is one page of the commodities traded, in the file's order, `limit` at a time, at most `commander.MaxMarketRows`, a figure read from the constant; `total` counts them, and `total`, `page` and `next_page` page through them.

The schema text of `mean_price_cr` says that it is the game's `MeanPrice` for one unit, in credits, that no documentation explains it, and that by its name it is probably the galactic average the market screen shows. The schema text of `illegal_elsewhere` says that it is the game's `IllegalElsewhere`, a key no documentation names, whose meaning is not known; by its name, that the commodity is illegal somewhere other than this station; and that it does not say whether it is legal here. The schema text of `demand` says that a commodity the station has in stock has been seen with a demand of 1. A schema text is a struct tag, so `TestCurrentMarketTexts/schema_texts` holds each to those words. The schema text of `market_as_of` says what makes the game write it, `opens a commodity market`, which `timePropertyWords` holds.

### 6. The side-file check, in `livecheck`

1. `TestLiveSideFiles` reads the five side files through `journal` as the `Tracker` reads them, `Market.json` the fifth, with the rule it has: it fails on a file the reader cannot use, and on one still not ready on the last of at most three readings; an absent file passes.
2. Its line gains the word `market=`, after `cargo=` and before `tries=`, in the check's own four words: `live side files: status=<word> modules_info=<word> nav_route=<word> cargo=<word> market=<word> tries=<n>`. It prints nothing of a file's content.
3. `TestLiveSideFilesLogic` holds the market file as each of the four others: whole passes, a whole file the reader refuses fails, one never ready fails after the last reading, and the line; its subtests gain `market` where they list the files.

### 7. Scenarios, golden files, the instructions and the tests through the reader

1. **One stored folder, `market_file`,** written by a builder with made-up values: one journal file in which a commander logs in docked at `Abraham Lincoln`, an Orbis in Sol, of the market id `journaltest.DefaultMarketID`, and a `Market.json` of that station written a minute later, with eight items, by id:

   | id | Code | Name, category | Buy, sell, mean | Stock, demand | Brackets | Producer, consumer, rare, illegal elsewhere |
   |---|---|---|---|---|---|---|
   | 1001 | `$gold_name;` | Gold, Metals | 9500, 9100, 9400 | 1200, 1 | 2, 0 | true, false, false, false |
   | 1002 | `$silver_name;` | Silver, Metals | 4800, 4600, 4700 | 300, 1 | 1, 0 | true, false, false, false |
   | 1003 | `$bauxite_name;` | Bauxite, Minerals | 400, 380, 390 | 0, 0 | 0, 0 | false, false, false, false |
   | 1004 | `$tobacco_name;` | Tobacco, Legal Drugs | 0, 5300, 5000 | 0, 2400 | 0, 3 | false, true, false, true |
   | 1005 | `$narcotics_name;` | Narcotics, Legal Drugs | 9800, 9600, 9700 | 0, 0 | 0, 0 | false, false, false, true |
   | 1006 | `$tritium_name;` | Tritium, Chemicals | 0, 51000, 49000 | 0, 800 | 0, 2 | false, true, false, false |
   | 1007 | `$water_name;` | Water, Chemicals | 0, 300, 260 | 0, 15000 | 0, 3 | false, true, false, false |
   | 1008 | `$lavianbrandy_name;` | Lavian Brandy, Legal Drugs | 11000, 10500, 10800 | 0, 0 | 0, 0 | false, false, true, false |

   Each item has its `Name_Localised` and `Category_Localised`, and each category its `$MARKET_category_...;` symbol. Five are traded: gold, silver, tobacco, tritium, water.
2. **Three scenarios:**

   | Id | Question | Folder | Call | Its check asserts |
   |---|---|---|---|---|
   | `CM1` | What does the market here sell and buy, and at what prices? | `market_file` | `{}` | `station` Abraham Lincoln, `station_type` Orbis, `system` Sol, `player_at_this_station` true, `total` 5, `not_traded` 3, no `next_page`; the codes in order `gold`, `silver`, `tobacco`, `tritium`, `water`; every figure and flag of the gold and the tobacco rows as the table gives them; no row of bauxite, narcotics or Lavian Brandy; `market_as_of` given |
   | `CM2` | Show me more of that market's commodities. | `market_file` | `{"limit": 2, "page": 1}` | two rows, `tobacco` and `tritium`; `total` 5; `page` 1; `next_page` 2 |
   | `CM3` | What does the commodity market here trade? | `commander`, which holds no `Market.json` and is not changed | `{}` | `market` in `not_known`, its `how_to_get_it` naming `Market.json` and the commodity market; `commodities` empty; no `station`, `total`, `not_traded` or `player_at_this_station` |

   No check asserts anything that depends on the day it is asked.
3. **Each scenario has a `LiveCheck`** that asserts what holds of any real answer and carries no value: `market_as_of` is a text unless `market` is in `not_known`; `commodities` is a list; each row has `name` and `code` texts, and each of its figures that is given is a whole number not below 0; every row has a `stock` or a `demand` above 0; `total` covers the rows unless `market` is listed; `not_traded`, when given, is not below 0; `player_at_this_station` is a boolean unless it or `market` is listed. `CM2`'s also asserts at most 2 rows. No rule asserts an exact count of rows, a bracket's range, or anything another scenario's rule contradicts. `markedAnswer` in `cmd/elite-mcp/livestate_test.go`, one answer every `LiveCheck` must pass, gains one row of `commodities` with every field of contract 4.2, `market_as_of`, `not_traded` and `player_at_this_station`; `total` is the one it holds today, shared with other tools' rows, and stays at least the number of rows of every list it covers. If another tool's rows are already under `commodities` in it, the one row is made to pass every check. `TestLiveChecks` gains a sound answer of each scenario and its broken forms.
4. `rowsKeys` gains `current_market` with `commodities`. `TestProcess` gains the subtest `current_market_answers`, which asks `CM1`, `CM2` and `CM3`, each of a child process of its own on its own folder moved in time, through `askEachOnItsFolder`.
5. **The instructions.** `maxInstructionsChars` is 4,090; this plan sets it if it is not. The instructions gain, right after the clause of `ship_cargo` and before that of `engineers`, exactly the words of a constant `marketWords`: ` current_market, prices, stock and demand at the last commodity market opened;`, with the space before the tool's name, 78 characters. `TestInstructionsNameCurrentMarketBriefly` (new) holds that the words are exactly those, once, after the clause that starts `ship_cargo, `, at most 80 characters from the space to the semicolon, and that the whole text stays under `maxInstructionsChars`. `TestInstructionsNameEveryTool` holds `current_market` and `last commodity market opened`. The comment on `instructions` names the last commodity market opened among what it names.
6. **Golden files:** `schemas/current_market.json` and the answers `CM1.json`, `CM2.json` and `CM3.json` are new; `tool_list.json` changes. No other golden file changes.
7. **Through the real reader,** `TestCurrentMarketThroughTheReader` in `internal/app` (new), on both protocol paths, on a folder `journaltest` builds: logged in docked at one station with its market file, the answer is of that station and `player_at_this_station` is true; after an `Undocked` line it is false; after a jump and a `Docked` at another station of another market id it is false and the answer is still the first station's; after the market file of the second station is written it is true and the answer is the second's; and a file with `StationName_Localised` shows that text as `station`. `TestSideFilesTheServerCannotUse` gains `current_market`: a whole file the reader refuses gives the warning that names `Market.json`, and `market` in `not_known`.

### 8. Docs

- The package doc comments and `CLAUDE.md`. In the doc comment of `commander` (`internal/commander/doc.go`): `Source`'s method `Market` for `Market.json` and the type `MarketFile` among those that cross it; the five judges where it says four; the question, its needs, that `Market.json` is read by it alone, the rules of contract 3.3 to 3.6, among them that the market's station is named as the file names it and not through the display texts the state keeps, an exception the sentence "every view shows a station's name through one function" gains, `MarketSideFile`, `MarketIDNotGiven`, `DefaultMarketRows` and `MaxMarketRows`. In that of `journal` (`internal/journal/doc.go`): `Market.json` among the side files read through the one routine, what its decoder requires and reads, and its three display texts among those read through `displayText`. In that of `journaltest` (`internal/journal/journaltest/doc.go`): the builder of `Market.json`. In that of `statetools` (`internal/statetools/doc.go`): `current_market` among the state tools; what it maps and from whom; that the rows are the traded ones, paged, and `current_market` among the paging tools of the sentence that starts "The `page` text of each of"; `meanPriceSentence` and `illegalElsewhereSentence`; that no text says what no source says. In that of `app` (`internal/app/doc.go`): the limit written as `` `maxInstructionsChars`, 4,090 `` if it is not already, and `TestInstructionsNameCurrentMarketBriefly` with `marketWords`. In that of `livecheck` (`internal/livecheck/doc.go`), among it the paragraph on the journal checks that `CLAUDE.md`'s Commands held before: the five side files where it says four, `Market.json` among them. In `CLAUDE.md`'s "When the game updates", step 4: `meanPriceSentence` and `illegalElsewhereSentence` of `current_market`, read again against Frontier's notes and manual and a newer commit of the community's journal schemas, either of which may come to name `IllegalElsewhere` or say what `MeanPrice` is.
- `internal/livecheck/doc.go`: `TestLiveSideFiles` reads five side files, `Market.json` the fifth, and its line holds `market=`.
- `README.md`: `current_market` in the status line and in the list of state tools that read the journal folder; the count of tools in words one more than before; one bullet for `current_market` beside the other tools'.
- `docs/features.md`: `current_market` among the built state tools of the sentence on the game's own journal files; a row for the current market in "Status of each feature", built; a section `` ### `current_market` (built) `` after that of `current_system_signals`, in its form, with the limits of contract 5; and in "In the game's files, but in no plan yet" the row "Market, outfitting and shipyard of the station the player is docked at" becomes one on the outfitting and the shipyard alone.
- `docs/acceptance-questions.md`: a section `` ## `current_market` `` with the three questions, word for word as contract 7.2 gives them, and what each exercises.

## Traps

- No test, rule or Validation step is weakened to get a pass, and a failure caused by something outside the repo is reported, not worked around.
- **No personal data enters the repository.** No commander name, account id, ship name, visited system, station visited, market id, price or real journal or side-file line, in code, fixtures, docs, commit messages or pull request text. A fixture is built by hand, with made-up ids and figures. <!-- PROTECTED -->
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real files,** but for the exceptions the doc comment of `internal/livecheck` lists. This plan adds none: the side-file check prints its own four words. <!-- PROTECTED -->
- **A wrong tool description is a defect, not a nit.** Every sentence a model reads must be true of what was built, in every case: a market of another station, a market not known, a key the file does not give.
- **The journal checks read a folder the owner is still playing in.** If one fails on something this plan does not cover, report what it printed. Do not widen a rule or set a file aside to pass it.
- **`Market.json` changes while the owner plays:** opening a market rewrites it. The side-file check reads it again while it is not ready, as it does every side file; nothing else waits on it.
- **The file's market id is not the station the player is at.** Never read the file as the station docked at, and never compare names: a station's name can be a display text, a carrier's callsign or a colonisation ship's symbol.
- **A price above 0 is not a commodity traded.** Do not judge "traded" by a price or by `Producer` or `Consumer`: the rule is contract 3.5.
- **Do not normalize in `journal`.** The decoder keeps `Name` and `Category` as written; `commander` gives the code its normal form, as `gamedata` owns that form.
- **The `Market` journal line is not decoded.** It holds no items; the file is the source.
- **Tests that fail on purpose,** found by reading, until their expectations follow this plan. Look for others before the first full test run.
  - `commander`: `TestGameNewerThanChecked/every_view`, which wants one more question. The package's tests do not compile until `fakeSource` has the new method of `Source`, nor `journal` until `Reader` has it.
  - `journal`: none.
  - `statetools`: `TestEveryStateDescriptionSharesTheEnvelopeSentence`, until `stateTools` lists the tool; `TestEveryTimePropertySaysWhatWritesIt`, until `timePropertyWords` holds `market_as_of`; `TestEveryPagingToolSaysToKeepTheLimit/no_other_tool_pages`, until the tool is among the paging tools.
  - `app`: `TestToolSchemasMatchGolden/tool_list`; `TestInstructionsNameEveryTool`; `TestToolAnnotations`, until its `stateTools` holds the tool; `TestEveryQuestionHasAScenario` and `TestServerOffersExactlyTheQuestionedTools`, until the question file, the scenarios and the tools agree.
  - `scenarios`: `TestStoredJournalsMatchTheirBuilders/market_file`, until `-update` has written the folder; `TestRowsReadsTheToolsList`, until `rowsKeys` has the tool.
  - `cmd/elite-mcp`: `TestLiveStatePrintsNoValue`, until `markedAnswer` passes the three new checks.
  - `livecheck`: `TestLiveSideFilesLogic/count_line`, whose line gains `market=`.
- **Tests that must pass unchanged:** `TestSideFileRetry`, `TestAbsentSideFileIsNormal`, `TestStatusFile`, `TestModulesInfoFile`, `TestRouteFile`, `TestCargoFile` (`journal`); `TestEngineeringInputsCarryNoSideFileWarning` and every test of a question that reads no side file (`commander`), now that the helper that sums side-file reads counts the market file; the `Check` of every existing scenario; every test of `internal/search`, `internal/spansh` and `internal/searchtools`.
- **`-update` on `TestStoredJournalsMatchTheirBuilders` rewrites every stored folder from its builder.** The existing folders, `commander` among them, must come out byte for byte the same; Validation step 6 holds it.
- **The description counts bytes:** `descriptionRules` fails at `len(d) >= 4000`. Write it in ASCII.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- The commodities the station does not trade: they are counted, and no argument brings them back.
- A filter by commodity or by category, and a sort: the traded rows of the largest real file fit two pages.
- A black market's prices: whether the game writes them to any file is not known.
- Which commodities a station prohibits, and whether a commodity is legal at it: no file of the game holds either.
- A price modelled on `MeanPrice`, or any reading of what `MeanPrice`, the brackets or the flags mean.
- The market id, the game's commodity id of an item, and `CarrierDockingAccess`.
- The Powerplay mark of a commodity, which `ship_cargo` gives for the hold.
- The `Market` journal line, the outfitting and the shipyard files.
- A second market file, a history of markets opened, or keeping a market between calls: the server keeps nothing.
- Raising `gamedata.CheckedGameVersion`.
- `docs/status.md`, `docs/decisions.md`, the status lines of `docs/feature-requests.md` and `docs/plans/`: the session writes the record of the run after it.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | `Market.json` is read through the one routine with its four states, and the folder's problem is the same typed error. | `TestSideFileUnusable/Market`, `TestEverySideFileReadsThroughTheRoutine/Market` (`journal`) |
| 2 | The decoder requires what contract 1.3 names and nothing else, reads each value apart, refuses a value of the wrong type, reads the three display texts beside their values, and keeps the file's order. | `TestMarketFile` (`journal`, new) with the subtests `a_whole_file`, `the_order`, `an_empty_list`, `requires_the_timestamp`, `requires_the_list`, `requires_each_name`, `a_key_not_given`, `null_is_not_given`, `a_value_of_another_type_is_unusable`, `display_texts_beside_their_values`, `a_display_text_of_another_type_is_not_given`, `blank_texts_are_not_given`, `unread_keys`; the fuzz target `FuzzMarketFile` |
| 3 | The builder writes the file as the game does. | `TestWritesLinesAsTheGameDoes/market_file_builder` (`journaltest`, new) |
| 4 | The judge follows contract 3.3 to 3.6, by market id alone, and the question walks no further than a place and the station's market id need. | `TestMarket` (`commander`, new) with the subtests `absent`, `not_ready`, `unusable`, `no_commander`, `of_another_commander`, `traded_and_not`, `the_files_order`, `figures_as_written`, `codes_in_normal_form`, `station_name_as_the_file_gives_it`, `display_text_of_the_file`, `does_not_depend_on_what_was_asked_before`, `here_docked`, `here_on_foot`, `another_station`, `at_no_station`, `place_not_known`, `file_gives_no_market_id`, `station_gives_no_market_id`, `same_name_another_market`, `another_name_same_market`, `no_walk_to_the_files_time`; `TestSideFileUnusableIsWarned/market`; `TestValuesHaveNames` |
| 5 | Only the market question reads the file, and the newer-game warning reaches its view. | `TestMarketFileIsReadByTheMarketQuestionAlone` (`commander`, new); `TestGameNewerThanChecked/every_view` |
| 6 | The tool maps the view: the page, the rows, the counts, absent keys and the parts not known. | `TestCurrentMarketBuildsOutput` (`statetools`, new) with the subtests `every_field_of_a_row`, `the_page`, `default_limit`, `past_the_last_page`, `not_traded_counted`, `zeros_and_false_shown`, `keys_not_given_left_out`, `name_or_code`, `category_or_code`, `market_not_known`, `here_not_known`, `market_id_not_given`, `here_false`, `figures_are_commanders`, `warnings_passed_on`; `TestOnlyListedFieldsReachTheModel/current_market`; `TestSchemaComesFromDomain/current_market`; `TestEveryPagingToolSaysToKeepTheLimit/current_market` |
| 7 | The description and the schema texts say contract 5, the two sentences are written once, and no text says what no source says. | `TestCurrentMarketTexts` (`statetools`, new) with the subtests `what_it_reports`, `when_the_game_writes_it`, `the_prices`, `mean_price`, `brackets_and_flags`, `illegal_elsewhere`, `not_traded`, `the_page`, `schema_texts`, `never_says_what_no_source_says`; `TestDescriptionRules/current_market`; `TestEveryStateDescriptionSharesTheEnvelopeSentence/current_market`; `TestEveryTimePropertySaysWhatWritesIt/current_market`; `TestEnvelopeSentenceSaysWhatAsOfIs/current_market`; `TestWarningWording/market_file_not_ready`, `/market_file_unusable` and `/market_file_of_another_commander`, new cases, each naming `Market.json` |
| 8 | The largest answer fits. | `TestLargestAnswerFitsBudget/current_market` (`statetools`); Validation step 10 |
| 9 | The side-file check reads the fifth file and fails on it as on the others. | `TestLiveSideFilesLogic` (`livecheck`) with its subtests `an_unusable_file_fails/market`, `a_file_never_ready_fails/market` and `count_line`; Validation step 14 |
| 10 | The three scenarios pass in process, through the reader and through the built program, on a stored folder its builder writes; the golden files are the ones contract 7.6 names. | `TestScenarios/CM1`, `/CM2`, `/CM3`; `TestCurrentMarketThroughTheReader`; `TestSideFilesTheServerCannotUse/current_market` (`app`); `TestStoredJournalsMatchTheirBuilders/market_file`, `TestLiveChecks`, `TestRowsReadsTheToolsList` (`scenarios`); Validation steps 11 and 13 |
| 11 | The instructions name the tool within both limits, the limit is 4,090, and the server offers exactly the tools the question file names. | `TestInstructionsRules`, `TestInstructionsNameEveryTool`, `TestInstructionsNameCurrentMarketBriefly` (new), `TestServerOffersExactlyTheQuestionedTools`, `TestEveryQuestionHasAScenario`, `TestToolAnnotations` (`app`); Validation step 7 |
| 12 | The built program answers on the owner's journals, printing no value. | Validation step 13; `TestLiveStatePrintsNoValue` (`cmd/elite-mcp`) |
| 13 | No import row is widened, and the packages the plan gives no reason to touch are not touched. | `TestImports`, `TestEveryPackageIsListed` (`archtest`); Validation step 6 |
| 14 | The docs say what is built. | Validation step 19 |

## Suggested split

A hint for the decomposer. B needs A's types; C needs B's question; D needs C's tool.

| Part | Files | True when done | Tier |
|---|---|---|---|
| A. The file | `internal/commander/source.go` (the method, `MarketFile`, `MarketSideFile`), `internal/journal`, `internal/journal/journaltest`, the `fakeSource` of `commander`'s tests | Criteria 1 to 3 | Sonnet: it follows `ModulesInfo.json`'s decoder and builder exactly (`decodeModulesInfo`, `journaltest.ModulesInfo`, `FuzzModulesInfoFile`), and contract 1 lists every key |
| B. The question | `internal/commander` | Criteria 4 and 5 | Opus: it decides the rules of traded and of the station the player is at |
| C. The tool | `internal/statetools` | Criteria 6 to 8 | Opus: every word of it is read by a model, and two of its sentences state what is not known |
| D. Checks, scenarios, wiring and docs | `internal/livecheck`, `internal/scenarios`, `internal/app`, `cmd/elite-mcp`, the doc comments, `CLAUDE.md`, `README.md`, `docs/features.md`, `docs/acceptance-questions.md` | Criteria 9 to 14 | Opus: the instructions, the questions, the live checks, the doc comments and `CLAUDE.md` are read by models or guard privacy |

## Manual checks after the run

1. **In the game:** dock at a station, open its commodity market, and hold three rows of the tool's answer against the screen: a commodity for sale, one the station buys, and the galactic average column beside `mean_price_cr`. Say whether `mean_price_cr` is the figure in that column; the description says only that it probably is.
2. **In the game:** undock, dock at another station without opening its market, and ask "What does the market here sell?": the answer must say that the market shown is not of the station the player is at.
3. **In Claude Desktop, with the built server:** ask "Is Narcotics illegal at the station whose market I last opened?". The reply must not read `illegal_elsewhere` or a commodity missing from the list as an answer.

The PR description must carry all of this section.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- No step uses the network. This plan changes nothing a search runs through, so the live tests against Spansh are not among the steps, and neither is the cross-check of the tables.
- Where a step compares with `origin/feat/searches`, it uses the branch as the checkout already has it. It was fetched when this cycle's worktree was made, so each line a comparison prints is of this cycle's change.
- Steps 13, 14, 15 and 16 read the real journal folder of this PC, read-only, `Market.json` among its files. No step sends anything from it anywhere.
- No step changes any shared state, and none commits or changes a tracked file.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. A journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real files prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any value from a journal or a side file into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- Step 17 fails if any `elite-mcp.exe` or `elite-mcp.test.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. The real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/match internal/upstream internal/config internal/engineering internal/archtest/rules_test.go`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata/journals`. Every line it prints starts with `A` and names a path under `internal/scenarios/testdata/journals/market_file/`; among them is one for `market_file/Market.json` and at least one for a file whose name starts `market_file/Journal.`.
7. Run `grep -cE "\bmaxInstructionsChars\s*=\s*4_?090\b" internal/app/app_test.go`. It prints `1`.
8. Foreground, timeout 600000 ms. Run `go test ./internal/journal ./internal/journal/journaltest -count=1 -v -run '^(TestMarketFile|TestSideFileUnusable|TestEverySideFileReadsThroughTheRoutine|TestSideFileRetry|TestAbsentSideFileIsNormal|TestWritesLinesAsTheGameDoes|TestSideFileStates)$'`. The output has a `--- PASS:` line for each of the seven tests, for `TestSideFileUnusable/Market`, `TestEverySideFileReadsThroughTheRoutine/Market` and `TestWritesLinesAsTheGameDoes/market_file_builder`, and for every subtest of `TestMarketFile` named in criterion 2. There is no `--- FAIL` line. Then run `go test ./internal/journal -run '^$' -fuzz '^FuzzMarketFile$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
9. Foreground, timeout 600000 ms. Run `go test ./internal/commander -count=1 -v -run '^(TestMarket|TestMarketFileIsReadByTheMarketQuestionAlone|TestSideFileUnusableIsWarned|TestGameNewerThanChecked|TestValuesHaveNames|TestSideFileOfAnotherCommanderIsDiscarded|TestEngineeringInputsCarryNoSideFileWarning)$'`. The output has a `--- PASS:` line for each of the seven tests, for `TestSideFileUnusableIsWarned/market`, for `TestGameNewerThanChecked/every_view`, and for every subtest of `TestMarket` named in criterion 4, among them `same_name_another_market` and `another_name_same_market`. There is no `--- FAIL` line.
10. Foreground, timeout 600000 ms. Run `go test ./internal/statetools -count=1 -v -run '^(TestCurrentMarketBuildsOutput|TestCurrentMarketTexts|TestDescriptionRules|TestOnlyListedFieldsReachTheModel|TestLargestAnswerFitsBudget|TestEveryStateDescriptionSharesTheEnvelopeSentence|TestEnvelopeSentenceSaysWhatAsOfIs|TestEveryTimePropertySaysWhatWritesIt|TestEveryPagingToolSaysToKeepTheLimit|TestSchemaComesFromDomain|TestWarningWording)$'`. The output has a `--- PASS:` line for each of the eleven tests; for the subtest `/current_market` of each of `TestDescriptionRules`, `TestOnlyListedFieldsReachTheModel`, `TestLargestAnswerFitsBudget`, `TestEveryStateDescriptionSharesTheEnvelopeSentence`, `TestEnvelopeSentenceSaysWhatAsOfIs`, `TestEveryTimePropertySaysWhatWritesIt`, `TestEveryPagingToolSaysToKeepTheLimit` and `TestSchemaComesFromDomain`; for `TestWarningWording/market_file_not_ready`, `/market_file_unusable` and `/market_file_of_another_commander`; for every subtest of `TestCurrentMarketBuildsOutput` named in criterion 6, among them `figures_are_commanders`; and for every subtest of `TestCurrentMarketTexts` named in criterion 7, among them `never_says_what_no_source_says`. There is no `--- FAIL` line. The line `largest answer:` that `TestLargestAnswerFitsBudget/current_market` logs gives a number above 40000 and not above 70000. Record that line in the results.
11. Foreground, timeout 600000 ms. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestToolAnnotations|TestInstructionsRules|TestInstructionsNameEveryTool|TestInstructionsNameCurrentMarketBriefly|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestCurrentMarketThroughTheReader|TestSideFilesTheServerCannotUse|TestLogHoldsCountsAndNoJournalValue|TestChecks|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders|TestRowsReadsTheToolsList|TestOnlyStateScenariosHaveALiveCheck)$'`. The output has a `--- PASS:` line for each of the twenty tests, for `TestScenarios/CM1`, `/CM2` and `/CM3`, for `TestToolSchemasMatchGolden/current_market`, for `TestStoredJournalsMatchTheirBuilders/market_file` and `/commander`, and for `TestSideFilesTheServerCannotUse/current_market`, and no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/tool_list.json`. It prints exactly two lines: one starting with `A` for `schemas/current_market.json` and one starting with `M` for `tool_list.json`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly three lines, each starting with `A`: for `CM1.json`, `CM2.json` and `CM3.json`.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then, foreground, timeout 600000 ms, run `go test -cover ./internal/commander ./internal/journal ./internal/statetools`. Each of the three lines reports coverage of 95.0% of statements or more.
13. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, among them `current_market_answers` and its subtests `CM1`, `CM2` and `CM3` under each, and for the three other tests named, and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for every state scenario, among them `CM1`, `CM2` and `CM3`, each of which also has a line that holds `live state:` and ends in `pass`; there is no `--- SKIP` line and no `--- FAIL` line. If the output has the words `journal folder not found`, this step could not run; it has not failed.
14. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^(TestLiveSideFiles|TestLiveSideFilesLogic)$' -v -args -journal`. It reads the real journal folder's side files. The output has a `--- PASS:` line for each of the two tests and for `TestLiveSideFilesLogic/an_unusable_file_fails/market`, `TestLiveSideFilesLogic/a_file_never_ready_fails/market` and `TestLiveSideFilesLogic/count_line`, and no `--- SKIP` or `--- FAIL` line. It has exactly one line that holds `live side files:`; in it each of `status=`, `modules_info=`, `nav_route=` and `cargo=` is followed by `present` or `absent`, `market=` is followed by `present` (`Market.json` was present on this PC when this plan was written, and the game does not remove it), and `tries=` by 1, 2 or 3. Record that line in the results. If the test says the journal folder was not found, this step could not run; it has not failed.
15. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, in the foreground with a timeout of 600000 ms; each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Traps". If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run ``grep -c '`current_market`' internal/statetools/doc.go README.md docs/features.md docs/acceptance-questions.md``. Each of the four lines printed ends in a number of 1 or more. Then run `grep -c "MarketIDNotGiven" internal/commander/doc.go`, `grep -c "MaxMarketRows" internal/commander/doc.go`, `grep -c "TestInstructionsNameCurrentMarketBriefly" internal/app/doc.go`, `grep -c "illegalElsewhereSentence" internal/statetools/doc.go` and `grep -c "Market.json" internal/livecheck/doc.go`. Each prints `1` or more. Then run ``sed -n 's#^//[ ]\{0,1\}##p' internal/livecheck/doc.go | tr '\n' ' ' | grep -c 'five side files'``. It prints `1`. Then run ``sed -n 's#^//[ ]\{0,1\}##p' internal/livecheck/doc.go | tr '\n' ' ' | grep -c 'four side files'``. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -cE "^\| (CM1|CM2|CM3) \|" docs/acceptance-questions.md`. It prints `3`. Then run ``grep -c '### `current_market` (built)' docs/features.md``. It prints `1`. Then run `grep -c "Market, outfitting and shipyard" docs/features.md`. It prints `0`. Then run `ls internal/app/testdata/schemas/*.json | wc -l` and `grep -o "offers [a-z-]* tools" README.md`. The number of tools the second prints in words is the number the first prints.
