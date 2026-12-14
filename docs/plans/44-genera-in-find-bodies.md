# Genera in `find_bodies`

**Promote:** yes — `find_bodies` gains a whole filter and a row fact, and every sentence it ships is true on `main` once the two earlier plans of this run have merged: the genus table it is held to and the `exobiology_log` tool its text names are both merged before this cycle runs. No stored format changes.

## Goal

Request 5 of `docs/feature-requests.md`, "Sixth round: exobiology", its addendum of 2026-12-13, and the owner's decisions 4 and 7 of `docs/decisions.md`, "2026-12-13 — The plan set from cycle 42: exobiology".

1. **`find_bodies` takes `genera`,** up to 3 genera of organic life, meaning any of them, each by the name `exobiology_log` gives the genus, written in lower case with `_` for a space (`bacterium`, `brain_trees`, `crystalline_shards`). The server sends each to Spansh's `genuses` filter under Spansh's own name (`Bacterial`, `Brain Trees`, `Crystalline Shards`), after checking that Spansh's list holds that name. Radicoida is not among them: Spansh lists no name for it.
2. **A row gives its genera,** in the same words, when the search asks for genera or for biological signals.
3. **The texts say what the filter cannot find:** a search by genus finds only bodies whose genera players have reported to Spansh, and never a body with no genera reported. The `genera` argument's text says that `exobiology_log` gives genera by these names. The description makes room for its new words by dropping phrases that repeat a schema text.
4. **A new question, B7,** puts the filter through the server in process, against recorded answers, and through the built program against the real Spansh.

## Background

- **The log and Spansh name genera differently.** Spansh's names are mostly the middle part of the game's symbol (`Bacterial`, `Fungoids`, `Shrubs`), and the game's English names, which `exobiology_log` shows, are others (`Bacterium`, `Fungoida`, `Frutexa`): only Osseus and Stratum were the same among the eight genera of the build PC's journals (`docs/research/exobiology.md`, section 4.2). Spansh's filter is case-sensitive: `"stratum"` found no body, `"Stratum"` 3,858 within 200 ly of Sol (section 5). So the tool takes the log's names and the adapter translates them; the owner decided so (decision 4).
- **Several values mean any.** `["Stratum", "Bacterial"]` returned rows with Bacterial alone (section 5), as the volcanism and atmosphere filters already work. The owner decided on up to three (decision 7).
- **Spansh's list has 21 genera and no Radicoida,** the genus Frontier added in November 2025. The server's genus table has 22. Radicoida is left out of the filter's words, and a test holds the other 21 to the table.
- **Where Spansh's genera come from is not documented.** EDDN carries a mapped body's genera in `SAASignalsFound`, and its codex entries carry a body id too, which could be another way in (section 5). So no text may say that only mapping gives Spansh a body's genera, or that a body with no genera on Spansh has no life (section 6, must not 14); a text says only that a search by genus finds the bodies whose genera players have reported, and never one with none reported.
- **The principle:** pass on what Spansh holds, in the words the player sees in the game and in the log, check every word against Spansh's own list before it is sent, and say what the filter cannot find.

## Read first

- `CLAUDE.md`, whole (a short map), with "When the game updates", step 5. The doc comments of `search`, `spansh`, `searchtools`, `app` and `scenarios` (`internal/<package>/doc.go`), word for word.
- `docs/research/exobiology.md`, sections 4.2 (the genus table with Spansh's names), 5 (Spansh's genus data) and 6 (what a text a model reads may state and must not), and its spot-check `docs/research/verification/exobiology.md`. `docs/decisions.md`, "2026-12-13 — The plan set from cycle 42: exobiology", points 4 and 7.
- `docs/plans/39-more-in-find-stations.md`: how a filter, its recorded answers and its live tests were added before, and how an answer is recorded and trimmed.
- `internal/search`: `vocab.go` (`RingType`, `AllRingTypes`, `BodySignal`), `types.go` (`BodyQuery`, `Body`, the limits, `MaxMaterials`), `normalize.go` (`BodyQuery.Normalize`, `uniqueInSet`, `normalizeMaterials`), `verify.go` (`VerifyBodies`, `verifyBody`), `service.go` (`Service.Bodies`, `trimBodies`), and `StationQuery.ReadsProhibitedCommodities` with its readers, the model of one rule that the adapter and verification both read. Tests: `vocab_test.go` (`TestClosedSetsAreStable`, `TestLimits`), `bodies_test.go`.
- `internal/spansh`: `spansh.go` (the body `listField`s, `listFields`, `Bodies`, `bodySearch`, `mapped`, `mappedEach`, `missingValue`, `noteUnmapped`), `vocab.go` (`signalNames`, `ringTypeNames`, `reverse`, `coveredLists`), `filters.go` (`bodyFilters`, `anyOf`), `decode.go` (`bodyRow`, `decodeBodies`, `body`, and `decodeSystems`, whose second argument is the model of decoding a part only for a query that asks about it). Tests: `bodies_test.go` (`bodyCases`, `buildBody`, `TestBodyFilterBuilders`, `TestBodyRequestsMatchGolden`, `TestDecodeBodies`, `TestDecodeBodyValueLists`, `TestIgnoredBodyFilterIsCaught`, `TestMissingBodyMappedValueStopsSearch`, `TestBodySearchRejectsUnnormalisedQuery`), `helpers_test.go` (`newReplay`, `answerBodySearch`, `seededClient`, `listFile`), `vocab_test.go` (`namesMapped`, `TestEveryDomainValueIsMapped`), `unmapped_test.go` (`TestCoveredLists`), `fuzz_test.go` (`FuzzDecodeBodies`, `FuzzDecodeSystems`), `live_test.go` (its opening comment, `TestLiveBodyLists`, `TestLiveBodySearches`, `TestLiveSystemLists`). `testdata/replay/replay.json`: its note.
- `internal/searchtools`: `bodies.go`, whole; `blind_test_texts_test.go` (`matchedNameProps`); `bodies_test.go` (`testBodiesSchemaComesFromDomain`, `testBodiesDescriptionRules`, `largestBodiesAnswer`, `TestFindBodiesZeroResults`); `future_age_test.go`; `helpers_test.go` (`fakeSearcher`).
- `internal/app`: `starclasses_test.go` and `moduleclasses_test.go` (the model of a test that holds a fact of `search` and of `gamedata` together), `e2e_test.go` (`TestScenarios`, `TestBadArgumentsSendNoRequest`), `golden_test.go`.
- `internal/scenarios`: `scenarios.go` (B1 to B6), `check.go`, `scenarios_test.go` (`TestChecks`, `TestEveryScenarioHasItsData`); the sets `testdata/B2/` and `testdata/B5/` with the notes of their `replay.json`.
- `cmd/elite-mcp/live_test.go` (`TestLiveScenarios`, `liveSearchScenarios`).

## Builds on

Written against `feat/searches` at `2ee39ee`, which holds cycles 1 to 41 (the last four: `station_market`, more filters in `find_stations`, `trade_log`, `current_market`), the fix that gives no age for a Spansh time more than five minutes in the future (`7d85209`), and docs. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

What the two earlier plans of this run make, and this plan uses:

| Thing | The need it serves here |
|---|---|
| **The genus table in `gamedata`, read through `gamedata.Genera()`:** one row per genus of a value-table species, 22 rows in a fixed order, each with its keys and its name, the game's English text for the genus as `Genus_Localised` writes it (`Bacterium`, `Brain Trees`, `Crystalline Shards`, `Frutexa`), EDDI's names `Anemone`, `Tuber` and `Amphora` for the three Horizons genera, which are marked unsure; names unique; Radicoida among them. | `TestGeneraAgreeWithSearch` reads each row's name: `search.AllGenera` is those names, lower-cased with each space as `_`, Radicoida excepted by name. The names are the source of truth: where the merged table's names differ from the 21 words of contract 1.1, the table is right, and `AllGenera`, the mapping of contract 3.1 (each word to Spansh's name for the same genus, by the table of contract 3.1) and the texts' examples follow it, and the pull request says so. If the base this cycle runs on has no such accessor, report blocked: this plan cannot be built without it. |
| **The tool `exobiology_log`,** which shows each genus by the genus table's name. | The `genera` text says that `exobiology_log` gives genera by these names, which is true only once the tool is merged. If the base has no tool of that name, report blocked. |
| **The server instructions, rewritten as an overview by area that already names the body search,** within `maxInstructionsChars`, 4,090, every check `n >= maxInstructionsChars`. | This plan adds no words to the instructions. |

Those cycles also add a journal check to `CLAUDE.md`'s Commands, new state scenarios with a stored journal folder, one more tool and its golden files; nothing else of them is a contract with this plan, and no step of the Validation names any of it.

## What was measured

**Spansh**, read-only, public names only. The research's probes of 2026-12-13 (`docs/research/exobiology.md`, section 5, 10 calls), and one probe by this plan at 04:57 UTC on 2026-12-14 (20:57 PST on 2026-12-13), User-Agent `mcp-research/0.1`:

| Fact | Value |
|---|---|
| `GET /api/bodies/field_values/genuses` | A simple list, `{"min_max": {<name>: <count>, ...}, "values": [...]}`, of 21 names: Aleoids, Amphora Plants, Anemones, Bacterial, Bark Mounds, Brain Trees, Cactoids, Clypeus, Conchas, Crystalline Shards, Electricae, Fonticulus, Fumerolas, Fungoids, Osseus, Recepta, Shrubs, Stratum, Tubers, Tubus, Tussocks. No Radicoida. Counts from 788 bodies (Amphora Plants) to 2,908,983 (Bacterial). |
| `GET /api/bodies/searchable_fields` | `genuses` is of type `group`, `multiple`, subfield `name`. |
| Search `"genuses": {"value": ["Stratum"]}`, Sol, 200 ly | 3,858 bodies, each row's `genuses` holding `{"name": "Stratum"}`. |
| `["Stratum", "Bacterial"]` | Rows with Bacterial alone: several values mean any. |
| `["stratum"]` | 0 bodies: case matters. |
| A row's `genuses` | A list of objects, each with the one key `name`. Of 100 rows with biological signals, 99 had the key and 1 had none; none was `null` or empty, and no list repeated a name. A row also has `signals_updated_at`, beside `updated_at`. |
| This plan's probe: `"genuses": {"value": ["Bacterial", "Fungoids"]}`, `"distance": {"min": 0, "max": 50}`, Sol, nearest first, a page of 10 | Count 723. Every row a Planet, at 6.57 to 11.82 ly, each `genuses` holding Bacterial or Fungoids; the first row holds both, with Osseus and Fonticulus. |

**The code, at `2ee39ee`.**

| Fact | Value |
|---|---|
| `find_bodies`' description | 3,997 bytes; `testBodiesDescriptionRules` fails at 4,000 and logs `description: <n> bytes`. Argument schema texts do not count. |
| Largest answer, `TestLargestAnswerFitsBudget/find_bodies` | 47,211 characters of 70,000. 21 genera on each of 25 rows add about 6,100 as compact JSON, so about 53,300 after this plan. |
| Recorded body rows | No recorded file of the repository holds `genuses`: every body row was trimmed to the keys the adapter read. So no existing golden answer gains a row fact, B2's (a search by biological signals) among them. |
| Covered lists | Seven (`TestCoveredLists`); this plan adds none. |
| Coverage of statements | `search` 99.1%, `spansh` 97.0%, `searchtools` 97.9%. |

**Not measured:** whether Spansh will add Radicoida, under that name or another (`TestLiveBodyLists` then fails, contract 7.1); whether a row's `genuses` can name a genus twice (the decoder keeps each once); the age of a body's genera on Spansh, `signals_updated_at`, which no row shows.

## What changes

| Path | What happens |
|---|---|
| `internal/search/vocab.go`, `types.go`, `normalize.go`, `verify.go`, tests | Contracts 1 and 2: the closed set, `MaxGenera`, the query's genera and their rules, the one rule of which queries read genera, a row's genera, verification. |
| `internal/spansh/vocab.go`, `spansh.go`, `filters.go`, `decode.go`, tests (`bodies_test.go`, `vocab_test.go`, `fuzz_test.go`, `live_test.go` and its opening comment's count of calls, a new test file) | Contracts 3 and 7: the mapping, the `genuses` list, the filter, the decoding of a row's genera. |
| `internal/spansh/testdata/replay/` | Contract 3.6: the list, two edited files, one search with its golden body, the routes of the list and the search in `replay.json`, and the manifest's note. |
| `internal/searchtools/bodies.go`, tests (`bodies_test.go`, a new test file) | Contract 4: the argument, the row property, the hint, the texts, the description. |
| `internal/app/genera_test.go` (new), `internal/app/e2e_test.go` | Contract 5; the new cases of `TestBadArgumentsSendNoRequest`. |
| `internal/app/testdata/schemas/find_bodies.json`; new `internal/app/testdata/scenarios/B7.json` | Written with `-update`. No other golden file changes. |
| `internal/scenarios/scenarios.go`, `check.go` if a helper is needed, `scenarios_test.go`, new `testdata/B7/` | Contract 6. |
| `internal/search/doc.go`, `internal/spansh/doc.go`, `internal/searchtools/doc.go`, `internal/app/doc.go`, `CLAUDE.md` ("When the game updates", step 5), `README.md`, `docs/features.md`, `docs/acceptance-questions.md` | Contract 8. |

Nothing changes in `internal/journal`, `internal/commander`, `internal/statetools`, `internal/gamedata`, `internal/engineering`, `internal/livecheck`, `internal/match`, `internal/upstream`, `internal/config`, `internal/toolkit`, `internal/buildinfo`, `internal/mcptest`, `internal/spansh/spanshtest`, `internal/archtest/rules_test.go` or `cmd/elite-mcp`. `internal/app/app.go` does not change: no word is added to the server instructions. `internal/scenarios/doc.go` does not change: B7 is an ordinary search scenario with a recorded set. No tool is added, so `tool_list.json` and every count of tools stay. No existing golden answer, golden request body or recorded file changes, but the adapter set's `replay.json`. The warning's covered lists stay seven. `find_stars` does not change.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, the merged genus table or Spansh behaves otherwise than measured here), build what works, keep the need each contract states, and report in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not pin are the implementer's to choose.

These names are fixed, because parts of the cycle, the docs and the Validation meet at them: the argument and row property `genera`; `search.Genus`, `search.AllGenera`, `search.MaxGenera`, `search.BodyQuery.Genera`, `search.BodyQuery.ReadsGenera` and `search.Body.Genera`; the adapter's `genusNames` and its list `genuses`; the recorded files of contract 3.6; the case `GeneraBacteriumOrFungoida`; the scenario id B7; and the test names of the acceptance criteria.

### Invariants

1. **Invariant:** Nothing read from the journal goes to Spansh but the player's system, when a search names none, and the pledged Power, for a search by role that names none, as before; the genera a search sends come from the call's arguments alone. <!-- PROTECTED --> The owner's privacy rule. Held by `TestFindBodiesGenera/query` and `/from_the_players_system`, `TestImports` and Validation step 7.
2. **Invariant:** The sentence that ties the exobiology log's genus names to `find_bodies` is in the text of `find_bodies`' `genera` argument alone: no description and no other schema text of a search tool names the tool that gives the log. <!-- PROTECTED --> The set's design: the earlier plan's texts say nothing of `find_bodies`, and this one sentence says the rest. Held by `TestBodiesGeneraTexts/pointer_only_here`, which finds `exobiology_log` in that text once and in no other text of a search tool.
3. **Invariant:** A word is sent to Spansh only as Spansh's own name for its genus, one name a word and no second spelling, checked against Spansh's `genuses` list before any search is sent; a name the list lacks stops the search with a `*search.SourceValueMissingError` naming the word, as for every mapped closed list. The project's rule for every mapped value: Spansh ignores a value it does not list, and a renamed one would silently find nothing. Held by `TestMissingBodyMappedValueStopsSearch/Genus` and `TestEveryDomainValueIsMapped/Genus`.
4. **Invariant:** Every answer stays within `toolkit.ResultBudgetChars`, 70,000: a row's genera hold each genus at most once, so no more than the closed set. Held by `TestLargestAnswerFitsBudget/find_bodies` with the floor of Validation step 10, `TestBodiesLargestAnswerHoldsGenera` and `FuzzDecodeBodies`.
5. **Invariant:** No existing golden answer changes. The golden schema of `find_bodies` changes, and B7's golden answer is added. Held by Validation step 11.
6. **Invariant:** No personal data enters the repository: no commander name, account id, ship name, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. A recording uses public names only. <!-- PROTECTED --> Held by Validation step 15.

### Contracts

**1. The closed set in `search`.** Needed by the tool's enum, which the model reads, by verification, by the adapter's mapping, and by `TestGeneraAgreeWithSearch`, which holds it to the genus table, the owner's decision being that the log's names work in `find_bodies`.

1. `Genus`, a string type, and `AllGenera`, a function that returns a new slice each call, as every closed set of `search` does, of these 21 values in this order: `aleoida`, `amphora`, `anemone`, `bacterium`, `bark_mounds`, `brain_trees`, `cactoida`, `clypeus`, `concha`, `crystalline_shards`, `electricae`, `fonticulua`, `frutexa`, `fumerola`, `fungoida`, `osseus`, `recepta`, `stratum`, `tuber`, `tubus`, `tussock`. Each is a name of the genus table, `gamedata.Genera()`, in lower case with each space as `_`; Radicoida, which Spansh lists no name for, is not among them. The type's comment says so, and that the table is their source.
2. `MaxGenera`, 3, beside the other limits: the most genera one body query may give.

**2. The query, the rule of which queries read genera, the row and verification.** Needed by the adapter, which builds the request and decodes the rows by it, and by the tool.

1. `BodyQuery.Genera`, any of them. `Normalize` refuses more than `MaxGenera` values as given (`ProblemAboveMax`, for the field `Genera`, as `normalizeMaterials` refuses more than `MaxMaterials`), refuses a value outside `AllGenera` (`ProblemNotInSet`), and drops a repeated value, keeping the first (`uniqueInSet`). Its doc comment lists the new rules.
2. **One rule decides whether a query reads genera:** `BodyQuery.ReadsGenera`, true when the query gives `Genera` or has a signal filter of the kind `biological`, false otherwise. The adapter decodes a row's genera only for such a query, and verification reads the same rule.
3. `Body.Genera`: the body's genera the source lists, as values of `AllGenera`, each once, in the source's order, a name the source's mapping lacks left out; for a query that reads genera, and nil for any other. Nil also when the source lists none.
4. **Verification** (`verifyBody`), on every row: a row of a query with `Genera` holds one of them; a row of a query that does not read genera holds none. A row that breaks either is a `*SourceContractError` naming the row, as every breach is. A star never holds a genus, so a search by genus returns no star.
5. `Service` does nothing more with genera: it neither resolves them, since they are a closed set, nor trims them.

**3. The adapter.** Needed by Spansh, which ignores a filter in any shape but its own and a name in any case but its own.

1. **The mapping,** `genusNames`, each value of contract 1.1 to Spansh's name for the same genus, by the genus table's key and `docs/research/exobiology.md`, table 4.2:

   | Word | Genus key | Spansh's name |
   |---|---|---|
   | `aleoida` | `aleoids` | Aleoids |
   | `amphora` | `vents` | Amphora Plants |
   | `anemone` | `sphere` | Anemones |
   | `bacterium` | `bacterial` | Bacterial |
   | `bark_mounds` | `cone` | Bark Mounds |
   | `brain_trees` | `brancae` | Brain Trees |
   | `cactoida` | `cactoid` | Cactoids |
   | `clypeus` | `clypeus` | Clypeus |
   | `concha` | `conchas` | Conchas |
   | `crystalline_shards` | `ground_struct_ice` | Crystalline Shards |
   | `electricae` | `electricae` | Electricae |
   | `fonticulua` | `fonticulus` | Fonticulus |
   | `frutexa` | `shrubs` | Shrubs |
   | `fumerola` | `fumerolas` | Fumerolas |
   | `fungoida` | `fungoids` | Fungoids |
   | `osseus` | `osseus` | Osseus |
   | `recepta` | `recepta` | Recepta |
   | `stratum` | `stratum` | Stratum |
   | `tuber` | `tubers` | Tubers |
   | `tubus` | `tubus` | Tubus |
   | `tussock` | `tussocks` | Tussocks |

   One name each, and the reverse mapping decodes a row. `TestEveryDomainValueIsMapped/Genus` holds the table by `namesMapped` against the recorded list, and `TestDecodeBodyValueLists/genuses` holds the recorded list to exactly these 21 names, so the mapping and the list are one to one.
2. **The list,** `genuses`, a simple list among the bodies search's value lists (`listFields`), recorded under `responses/body_field_values/`.
3. **The filter,** `"genuses": {"value": [...]}`, through the group builder (`anyOf`), every mapped name of `Genera` in the query's order, each checked against the list by `mapped`, a name it lacks being the `*search.SourceValueMissingError` of invariant 3, with no search sent. No filter is written when `Genera` is empty.
4. **A row's genera** are decoded from its `genuses` only for a query that reads genera (contract 2.2), as `decodeSystems` reads a row's stations only for a search that asks about them, so no other search fails on them: each `name` through the reverse mapping, each genus once, in Spansh's order, a name the mapping lacks left out; a key missing, `null` or empty gives none; a `genuses` of another shape is a `*search.SourceContractError`. `FuzzDecodeBodies` decodes each input both ways and also holds that a decoded row's genera are each of `AllGenera`, none repeated, and none when the query does not read them.
5. **Not covered by the warning.** `genuses` is not a covered list: `coveredLists` stays seven, `TestCoveredLists` passes unchanged, and no note is made for it. A name Spansh adds is caught by the live test of contract 7.1 instead.
6. **Recorded files,** each recorded or edited by the implementer during the cycle ("Traps" says how) and named in the manifest's note with when it was recorded and what was cut or edited:
   - `responses/body_field_values/genuses.json`, the list, whole and as sent.
   - `responses/body_field_values/genuses_without_bacterial.json`, the recorded list with `Bacterial` removed by hand from `values` and from `min_max`, for `TestMissingBodyMappedValueStopsSearch/Genus`.
   - `requests/bodies/genera_bacterium_or_fungoida.json` and `responses/bodies/genera_bacterium_or_fungoida.json`: from Sol, within 50 ly, `Genera` `bacterium` and `fungoida`, a page of 3, as the case `GeneraBacteriumOrFungoida`, added at the end of `bodyCases` (other tests take a case by its place), so `TestBodyRequestsMatchGolden` and `TestLiveBodySearches` run it. Every row holds Bacterial or Fungoids.
   - `responses/bodies/genera_filter_ignored.json`, a copy of the recorded answer with every row's `genuses` edited by hand to hold neither Bacterial nor Fungoids, served for that golden body to show that verification catches a filter Spansh ignored.
   - Routes in `replay.json` for `genuses.json` and the recorded search alone: `spanshtest` refuses two routes that answer the same request (`routes.go`, "answers the same requests as route"), so the two edited files are served by their tests, as the existing edited answers are (`answerBodySearch`, `answerGet` in `bodies_test.go`). No file of the set that exists changes but `replay.json`.

**4. What `find_bodies` takes, shows and says.** Needed by the model, which reads every word.

1. **The argument** `genera`, a list of `search.Genus`, its enum `search.AllGenera` and its `maxItems` `search.MaxGenera` set in the tool's `Props`, passed to `BodyQuery.Genera` as given; `bodyQueryFields` maps `Genera` to `genera`, so a refusal names the property. Its schema text, word for word:

   > Genera of organic life; several mean any: the body must have one of them. Each is a genus's English name as exobiology_log gives it, in lower case with _ for a space, for example bacterium for Bacterium and brain_trees for Brain Trees; the server sends Spansh its own name for each. Radicoida is not among them: Spansh's list of genera has no name for it. A search by genus finds only bodies whose genera players have reported to Spansh, and never a body with no genera reported.

   The text holds no `matched against`, since the words are an enum and are matched against no list, so `matchedNameProps` does not change.
2. **The row property** `genera`, after `signals`, a list of `search.Genus`, absent when the row's genera are empty. Its schema text, word for word:

   > The body's genera of organic life that Spansh lists, each by its name in the input's genera. Present only when the search asked for genera or for biological signals, and Spansh lists a genus this server knows for the body.

   A row of a search with genera that holds no genus cannot come from `search.Service`, which verifies every row; `bodiesOutput` refuses it as an error, as it refuses a row of a material search with no material.
3. **The hint of an empty answer** gains `allow more genera or leave genera out` when the call gave `genera`, and not otherwise.
4. **The description.** These replacements, each of a phrase that occurs once, and no other change:

   | Now | After this plan |
   |---|---|
   | `landable bodies with a raw material at a given share of the surface, bodies with biological, geological or other surface signals, bodies whose rings have hotspots of a mineral such as Painite, bodies with rings of a given type, bodies of a given kind such as an Earth-like world, and bodies with a given volcanism or atmosphere. ` | `landable bodies with a raw material at a given share of the surface, and bodies by surface signals such as biological or geological ones, genera of organic life, ring hotspots of a mineral such as Painite, ring type, kind of body such as an Earth-like world, volcanism or atmosphere. ` |
   | `Only bodies that can be landed on have material shares, so a search by material finds only landable bodies. ` | `Only bodies that can be landed on have material shares. ` |
   | `A row's type is Planet or Star, and a moon is a Planet. ` | `A moon is a Planet. ` |
   | `Give at most 3 materials, each with the least share in percent, and at most 2 ring hotspot minerals; ` (the numbers from `search`) | `Give at most 3 materials and at most 2 ring hotspot minerals; ` |
   | `A row lists only the materials asked for, and its surface signals, volcanism and atmosphere. ` | `A row lists only the materials asked for, and its genera only when genera or biological signals were asked for. ` |
   | `it lists at most 2 rings that answer the search, each with only the hotspots of the minerals asked for; rings_omitted counts the others. ` | `it lists at most 2 rings that answer the search; rings_omitted counts the others. ` |

   The phrases dropped repeat a schema text: the `materials`, `min_percent`, row `type`, `volcanism`, `atmosphere`, `signals` and `rings` texts each say what was cut. The description is then about 3,790 bytes, and it must be at most 3,897 (3,997 less 250 freed plus at most 150 added). Write it in ASCII. Every sentence the existing tests pin stays as it is: the opening words, the sentence that starts `Stars are bodies too`, the sentences on volcanism and atmospheres, the one that points at `find_stars`, `systemPowerplaySentence`, the sentence on how a name is matched (`namesMatchedIgnoring`, `nameRefused`), the age sentence with `ageUnknownSentence` after it, `referenceSystemOnlySentence`, `referenceSystemSentence`, the paging sentence and the two examples.
5. No other tool's text changes.

**5. The test that holds the two lists of genera together.** Needed by the owner's decision that the log's names work in `find_bodies`: `gamedata` and `search` may not import each other, and `app` sees both. `TestGeneraAgreeWithSearch`, in a new file `internal/app/genera_test.go`, after the model of `TestStarClassesAgreeWithSearch`: every name of `gamedata.Genera()` but Radicoida's, lower-cased with each space as `_`, is a value of `search.AllGenera`; every value of `AllGenera` is such a name; Radicoida is among the table's names, so the exception is not empty, and `radicoida` is not a value of `AllGenera`. It compares the two as sets, so neither list's order binds the other.

**6. The scenario B7.** Needed by the in-process and live tests, which run every scenario.

1. Question, word for word: "Which bodies within 50 ly of Sol have Bacterium or Fungoida?" Tool `find_bodies`, arguments `{"reference_system": "Sol", "max_distance_ly": 50, "genera": ["bacterium", "fungoida"]}`. It wants rows. Its `Check`: the rows are in order of distance; every row is at most 50 ly away and its `genera` holds `bacterium` or `fungoida`. It asserts no count and no body's name.
2. Its set, `internal/scenarios/testdata/B7/`, recorded from the real Spansh by the request the program builds for it and trimmed by the rules the note of B5's set gives, but for the number of rows: the body search keeps the first three rows of its page, each with the keys the adapter reads, `genuses` and `signals` among them, plus `id`, `body_id`, `system_id64`, `signal_count` and `signals_updated_at`; `responses/genuses.json` a copy of the adapter set's list; `responses/system_lookup.json` a copy of B5's. Its manifest's note says when and how, and that no body name in the rows was chosen by a player.
3. Its entry in `scenarios.All` after B6, its row in `docs/acceptance-questions.md` after B6 with the same words, its golden answer `internal/app/testdata/scenarios/B7.json`, and its cases in `TestChecks`: `right`, `empty`, `too_far`, `no_genera`, `another_genus_only`, `spansh_name` (a row whose genera hold `Bacterial`), `genera_not_a_list` and `out_of_order`.
4. `TestLiveScenarios` asks B7, as it asks every scenario with no journal folder. No child-process test is added.

**7. Live tests against Spansh.** Needed to show the shape and the mapping hold against the real service.

1. `TestLiveBodyLists` also checks the `genuses` list with its check helper, which logs `genuses: <n> values`: every name `genusNames` gives is in it, and every name in it is one `genusNames` gives, a name it holds that the mapping lacks failing the test, as `TestLiveSystemLists` fails on a security value the mapping lacks. So a genus Spansh adds, Radicoida under any name among them, is seen there before the `genera` text's sentence on Radicoida turns false.
2. `TestLiveBodySearches` runs `GeneraBacteriumOrFungoida` (contract 3.6).
3. The opening comment of `live_test.go` gives the count of calls the suite makes, raised by the two this plan adds.

**8. Docs.**

- `internal/search/doc.go`: a section on genera: `Genus` and `AllGenera`, the 21 words and their source, `MaxGenera`, the rules of `BodyQuery.Genera`, `BodyQuery.ReadsGenera`, `Body.Genera`, and what verification reads.
- `internal/spansh/doc.go`: `genusNames` and the list `genuses`, the filter, that a row's genera are decoded only for a query that reads them, each once, a name the mapping lacks left out, that `genuses` is not a covered list, the recorded search `genera_bacterium_or_fungoida`, and that `TestLiveBodyLists` fails on a name of the list the mapping lacks.
- `internal/searchtools/doc.go`, its section "Bodies": `genera`, an enum of `search.AllGenera` with `search.MaxGenera` items at most; that its text alone names `exobiology_log` (invariant 2); the row's `genera`; the hint.
- `internal/app/doc.go`: a sentence after the one on `TestPowerplayFiguresAreReadAlikeInBothTools`: `TestGeneraAgreeWithSearch` holds `search.AllGenera` to the names of `gamedata`'s genus table, Radicoida excepted by name.
- `CLAUDE.md`, "When the game updates", step 5, one sentence after the one on `TestLiveCoveredLists`: `TestLiveBodyLists` also holds Spansh's list of genera, `genuses`, to the names `find_bodies` maps, and fails on a name the list holds that the server does not map, so a genus Spansh adds, Radicoida among the ones it lacks today, is seen there before the `genera` text's sentence on Radicoida turns false; and `app`'s `TestGeneraAgreeWithSearch` holds `search.AllGenera` to `gamedata`'s genus table, Radicoida excepted by name, so a genus the table gains needs a word of `find_bodies` or an exception. No other step or block of `CLAUDE.md` changes.
- `README.md`: the line of `find_bodies` gains, after the surface signals, the words genera of organic life followed by the argument's name in backticks in brackets, as the line writes `volcanism` and `atmospheres`.
- `docs/features.md`, the row of `find_bodies` in "Left out of the features that are built": `It does not say which species the biological signals are.` becomes `It gives a body's genera, not its species, and a search by genus finds only bodies whose genera players have reported to Spansh, and never a body with no genera reported.`
- `docs/acceptance-questions.md`: B7's row after B6, its third column `Genera by the names exobiology_log gives, sent under Spansh's own names; two genera meaning either; each row's genera`.

## Traps

- No test, rule or Validation step is weakened to get a pass. A failure caused by something outside the repository, Spansh or GitHub being unreachable among them, is reported, not worked around.
- **No personal data,** in code, fixtures, docs, commit messages or pull request text: invariant 6. Nothing from any journal folder is sent anywhere to make a recording. <!-- PROTECTED -->
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A wrong tool description is a defect, not a nit.** Every sentence a model reads must be true of what was built, in every case: a body with no genera reported, a biological search, a star, the three Horizons genera, Radicoida. No text may say that Spansh's genus names are the game's, that its list is complete, where its genera come from, that only mapping gives Spansh a body's genera, that a body with no genera on Spansh has no life, or that the number of a body's genera equals its biological signals (`docs/research/exobiology.md`, section 6, must not 9, 10 and 14).
- **The work needs the network,** to record one list, one search and B7's set from `spansh.co.uk`. Without it, report blocked.
- **How an answer is recorded.** The body is the one the adapter builds (`buildBody` builds it for a query; the replay server prints the body it was sent when no golden matches). It is sent as it is, with the User-Agent `elite-mcp/dev`: `curl -sS -A "elite-mcp/dev" -H "Content-Type: application/json" --data-binary @<body file> https://spansh.co.uk/api/bodies/search`, and the list with `curl -sS -A "elite-mcp/dev" https://spansh.co.uk/api/bodies/field_values/genuses`, at least two seconds apart, stopping for good on a 429. A raw answer is hundreds of kilobytes and stays outside the repository.
- **How an answer is trimmed.** As contract 6.2 says, for both sets: each row keeps the keys the adapter reads, `genuses` among them; the stations and landmarks a row embeds, its orbital and physical figures and every other key are removed. A value list is kept whole.
- **Every test that builds a request from the recorded lists fails until `genuses.json` exists:** `seededClient` loads a recorded file for every entry of `listFields`. Record the list first.
- **Spansh's names are case-sensitive.** The mapping writes each exactly as the list spells it; no test or text lower-cases them.
- **One name a word.** Do not map a second spelling of any genus, and do not add Radicoida, a guess at its name, or Spansh's own names as words of the enum: `bacterial` and `fungoids` are refused by the schema.
- **`genuses` is not a covered list.** Do not add it to `coveredLists`, and do not word a warning for it: `find_bodies`' warning speaks of a body's system, which is wrong for genera.
- **Decode a row's genera only for a query that reads them,** by `ReadsGenera`, so a change in the shape of `genuses` fails only the searches that ask about genera.
- **The description counts bytes:** `len(d) >= 4000` fails, and this plan's room is at most 3,897. Write it in ASCII.
- **`TestSearchTextsSayHowANameIsRead`.** The `genera` text must not say `matched against`, nor `final s`; `matchedNameProps` keeps its lists.
- **The budget test keeps what it builds today.** `largestBodiesAnswer` gains `genera` in its call, at `search.MaxGenera` values, and every genus of `search.AllGenera` on every row; nothing is taken out.
- **Tests that fail on purpose,** found by reading, until their expectations follow this plan. Look for others before the first full test run.
  - `searchtools`: `TestSchemaComesFromDomain/find_bodies`, which lists the tool's properties.
  - `spansh`: every test that uses `seededClient`, until `genuses.json` is recorded.
  - `app`: `TestToolSchemasMatchGolden/find_bodies`; `TestEveryQuestionHasAScenario`, until the question file and the scenarios agree.
  - `scenarios`: `TestEveryScenarioHasItsData`, until B7's set exists.
- **Tests that must pass unchanged:** `TestCoveredLists`, `TestUnmappedValuesAreNoted`, `TestIgnoredBodyFilterIsCaught`, and `TestDecodeBodies` but for the query its calls gain (`spansh`); `TestBodiesDescriptionSaysWhatLeavesStarsOut`, `TestBodiesDescriptionExplainsVolcanismAndAtmosphere`, `TestBodiesDescriptionNamesTheSystemPowerplayFilters`, `TestAgeTextsSayAFutureTimeHasNoAge`, `TestSearchTextsSayHowANameIsRead`, `TestFindBodiesBuildsOutput` (`searchtools`); `TestScenarios` of B1 to B6 and every other scenario, with their golden answers; `TestInstructionsRules` (`app`); every test of `internal/journal`, `internal/commander`, `internal/statetools`, `internal/gamedata` and `internal/livecheck`.
- **If the real Spansh answers differently from what was measured, a live step fails.** Do not change a filter shape, a check, a verification rule or a golden file to make it pass: report what was sent and what came back. Counts drift from day to day; no check asserts one.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`. Nothing is kept under a `testdata/fuzz` folder.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- **Radicoida in `genera`.** Spansh lists no name for it; the live test says when it does, and the owner decides.
- **A filter by species,** and a body's species on a row: Spansh's body record holds genera, and the request asked for genera.
- **The age of a body's genera,** Spansh's `signals_updated_at`: a row gives `updated_at`, the record's time, as now.
- **A warning for an unmapped genus** (the covered lists stay seven): the live test catches a new name instead.
- **Genera in any other tool,** such as `find_systems`.
- **Leaving out bodies the player has already sampled,** or anything else read from the journal: the model asks `exobiology_log` and `find_bodies` in two calls, and invariant 1 holds.
- **Any word in the server instructions.**
- **Raising `gamedata.CheckedGameVersion`.**
- **The record of the run:** `docs/status.md`, `docs/decisions.md`, `docs/feature-requests.md`, `docs/plans/` and `docs/research/` are written by the session after the run, not by the cycle.

## Acceptance criteria

| # | Criterion | Shown by |
|---|---|---|
| 1 | The closed set holds its 21 words in order, and `MaxGenera` is 3. | `TestClosedSetsAreStable/Genus`; `TestBodyQueryGenera/max_genera_is_three` (`search`, new) |
| 2 | `Normalize` reads `Genera` by contract 2.1, and one rule says which queries read genera. | `TestBodyQueryGenera/in_set`, `/repeats_dropped`, `/outside_set`, `/more_than_max`, `/copied`, `/reads_with_genera`, `/reads_with_biological_signals`, `/reads_not_with_other_signals`, `/reads_not_otherwise` (`search`, new) |
| 3 | Verification reads genera on every row, and `Service` passes them on. | `TestVerifyBodyGenera/holds_one_asked`, `/holds_none_asked`, `/holds_no_genus`, `/a_star`, `/not_read_holds_none`, `/not_read_holds_some`, `/biological_keeps_them`, `/service_keeps_them` (`search`, new) |
| 4 | The adapter maps the 21 words one to one onto the recorded list, and a mapped name the list lacks stops the search. | `TestEveryDomainValueIsMapped/Genus`, `TestDecodeBodyValueLists/genuses`, `TestMissingBodyMappedValueStopsSearch/Genus`, `TestBodySearchRejectsUnnormalisedQuery/UnmappedGenus` (`spansh`, new subtests) |
| 5 | The filter is written in its verified shape, only when asked, and the recorded search replays. | `TestBodyFilterBuilders/Genera`; `TestBodyRequestsMatchGolden/GeneraBacteriumOrFungoida` (`spansh`, new subtests) |
| 6 | A row's genera are decoded only for a query that reads them, each once, unknown names left out; a filter Spansh ignored is caught. | `TestBodyGenera/decoded_for_genera`, `/decoded_for_biological_signals`, `/not_decoded_otherwise`, `/each_once_in_spanshs_order`, `/unknown_name_left_out`, `/missing_or_null_is_none`, `/not_a_list_is_a_contract_error`, `/ignored_filter_is_caught` (`spansh`, new); `FuzzDecodeBodies` |
| 7 | `find_bodies` passes the call's genera on, shows a row's genera, refuses a genus row with none, and hints. | `TestFindBodiesGenera/query`, `/from_the_players_system`, `/schema_enum_and_max`, `/row_shows_genera`, `/row_without_genera`, `/genus_row_without_genus_is_an_error`, `/zero_results_hint`, `/hint_without_genera` (`searchtools`, new) |
| 8 | The texts of contract 4 are word for word, the pointer is in the `genera` text alone, and the description lost the phrases it frees. | `TestBodiesGeneraTexts/argument_text`, `/row_text`, `/pointer_only_here`, `/description_clauses`, `/freed_phrases_gone` (`searchtools`, new); `TestDescriptionRules/find_bodies`; `TestSchemaComesFromDomain/find_bodies`; `TestSearchTextsSayHowANameIsRead`; Validation step 10 |
| 9 | The largest answer holds every genus on every row and fits. | `TestBodiesLargestAnswerHoldsGenera` (new); `TestLargestAnswerFitsBudget/find_bodies`; Validation step 10 |
| 10 | `search.AllGenera` is the genus table's names, Radicoida excepted. | `TestGeneraAgreeWithSearch` (`app`, new) |
| 11 | Bad genera send no request. | `TestBadArgumentsSendNoRequest/newest/bodies_genera_too_many`, `/bodies_unknown_genus`, `/bodies_spansh_genus_name`, `/bodies_genera_not_a_list`, and the same four under `/older` (`app`, new cases) |
| 12 | B7 passes in process on both paths, its check can fail, and the golden files that change are the two named. | `TestScenarios/B7/newest`, `/B7/older`; `TestToolSchemasMatchGolden/find_bodies`; `TestEveryQuestionHasAScenario` (`app`); `TestChecks/B7/right`, `/B7/empty`, `/B7/too_far`, `/B7/no_genera`, `/B7/another_genus_only`, `/B7/spansh_name`, `/B7/genera_not_a_list`, `/B7/out_of_order`; `TestEveryScenarioHasItsData/B7`; `TestAllIsComplete` (`scenarios`); Validation step 11 |
| 13 | Live, against the real Spansh: the list holds exactly the mapped names, the recorded search returns rows that pass verification, and B7 passes through the built program. | `TestLiveBodyLists`, `TestLiveBodySearches/GeneraBacteriumOrFungoida` (`spansh`); `TestLiveScenarios/B7` (`cmd/elite-mcp`); Validation steps 16 and 17 |
| 14 | No import row is widened, nothing of the state side reaches the search packages, and the packages this plan gives no reason to touch are not touched. | `TestImports`, `TestEveryPackageIsListed` (`archtest`); Validation steps 6, 7 and 12 |
| 15 | The docs say what is built. | Validation step 19 |

## Suggested split

A hint for the decomposer. B and C need A's names; D needs B's recorded list and C's argument.

| Part | Files | True when done | Tier |
|---|---|---|---|
| A. The domain | `internal/search` | Criteria 1 to 3 | Sonnet: it follows existing patterns exactly, `RingType` and `AllRingTypes` for a closed set, `uniqueInSet` and `normalizeMaterials` for the rules of `Normalize`, and `StationQuery.ReadsProhibitedCommodities` with its verification for the one rule a source and verification read; every rule is written in contract 2 |
| B. The adapter | `internal/spansh` with its recorded files | Criteria 4 to 6 and 13 (its first two tests) | Opus: it maps names Spansh spells otherwise, decides what a row's genera hold, and records and trims answers by hand; it needs the network |
| C. The tool | `internal/searchtools` | Criteria 7 to 9 | Opus: every word of it is read by a model, and the description must stay inside its room |
| D. The cross-check, the scenario and the docs | `internal/app`, `internal/scenarios`, the doc comments of `search`, `spansh`, `searchtools` and `app`, `CLAUDE.md`, `README.md`, `docs/features.md`, `docs/acceptance-questions.md` | Criteria 10 to 12, 14, 15 and 13 (B7 live) | Opus: the question, the doc comments and `CLAUDE.md` are read by models, and B7's set is recorded; it needs the network |

## Manual checks after the run

1. Read the `genera` text, the row's `genera` text and the description's new words once, as a model would.
2. In Claude Desktop, with the owner's copy of the server rebuilt from the merged code: ask "Which bodies near Sol have Bacterium or Fungoida?". The reply must name bodies with each one's genera by the names `exobiology_log` gives, and must not say that a body with no genera listed has no life. Then ask `exobiology_log` for a body the player has mapped, and ask for more bodies with one of its genera: the genus name the log gave must work in the search as it is.
3. If `TestLiveBodyLists` ever fails on a name of Spansh's genus list that the server does not map, the owner decides its word and mapping.

The pull request's description must carry all of this section.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back. Every command runs from the root of the checkout.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The acceptance criteria table of the plan names every new subtest; a step that says "every subtest named in criterion N" means the subtests that row names.
- Steps 16 and 17 call the real Spansh API, read-only, with public names only. If Spansh cannot be reached, such a step could not run; it has not failed.
- Steps 13 (its last command), 14 and 15 read the real journal folder of this PC, read-only. No step sends anything from it anywhere. The owner may be playing while they run: a journal step that fails on something this plan does not cover is reported as it printed, and is not worked around.
- A step that reads the real files prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any value from a journal or a side file into a result, a comment or a commit.
- No step changes any shared state, and none commits or changes a tracked file.
- Where a step compares with `origin/feat/searches`, it uses the branch as the checkout already has it. It was fetched when this cycle's worktree was made, so each line a comparison prints is of this cycle's change.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- Step 18 fails if any `elite-mcp.exe` or `elite-mcp.test.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/match internal/upstream internal/config internal/buildinfo internal/toolkit internal/engineering internal/mcptest internal/spansh/spanshtest internal/archtest/rules_test.go`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/spansh/testdata/replay/requests internal/spansh/testdata/replay/responses internal/scenarios/testdata internal/app/testdata/replay`. Every line it prints starts with `A`; among them is one for each of `internal/spansh/testdata/replay/responses/body_field_values/genuses.json`, `internal/spansh/testdata/replay/requests/bodies/genera_bacterium_or_fungoida.json`, `internal/spansh/testdata/replay/responses/bodies/genera_bacterium_or_fungoida.json`, `internal/scenarios/testdata/B7/requests/bodies.json` and `internal/scenarios/testdata/B7/responses/bodies.json`; and no line names a path under `internal/scenarios/testdata/journals/`. No recorded file that existed changed.
7. Run `grep -rln "elite-mcp/internal/commander\|elite-mcp/internal/statetools\|elite-mcp/internal/journal\|elite-mcp/internal/gamedata" internal/search internal/spansh internal/searchtools`. It prints nothing (`grep` exits 1 when it prints nothing, which is expected): nothing of the state side, and no genus table, is imported where a search is built, so the genera sent can come from the call alone. Then run `grep -cE "\bmaxInstructionsChars\s*=\s*4_?090\b" internal/app/app_test.go`. It prints `1`.
8. Foreground, timeout 600000 ms. Run `go test ./internal/search -count=1 -v -run '^(TestClosedSetsAreStable|TestBodyQueryGenera|TestVerifyBodyGenera|TestLimits|TestNormalizeBodyDefaults|TestNormalizeBodyRejects|TestVerifyBodiesAccepts|TestVerifyBodiesRejects|TestServiceBodiesSteps|TestServiceTrimsBodies|TestBodySystemPowerplay)$'`. The output has a `--- PASS:` line for each of the eleven tests, for `TestClosedSetsAreStable/Genus` and for every subtest named in criteria 1 to 3, and no `--- FAIL` line.
9. Every command of this step runs in the foreground with a timeout of 600000 ms; none uses the network. Run `go test ./internal/spansh -count=1 -v -run '^(TestEveryDomainValueIsMapped|TestDecodeBodyValueLists|TestMissingBodyMappedValueStopsSearch|TestBodySearchRejectsUnnormalisedQuery|TestBodyFilterBuilders|TestBodyRequestsMatchGolden|TestBodyGenera|TestDecodeBodies|TestIgnoredBodyFilterIsCaught|TestCoveredLists|TestUnmappedValuesAreNoted|TestFuzzSeedsComeFromFixtures)$'`. The output has a `--- PASS:` line for each of the twelve tests, for every subtest named in criteria 4 to 6, and for `TestBodyRequestsMatchGolden/BiologicalSignals`, `/IcyRingsInUnoccupiedSystems` and `/IcyRingsInAPowersSystems`, and no `--- FAIL` line. Then run `grep -l '"genuses"' internal/spansh/testdata/replay/requests/bodies/*.json`. It prints exactly `internal/spansh/testdata/replay/requests/bodies/genera_bacterium_or_fungoida.json`. Then run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeBodies$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it has a line `PASS`, ends with a line starting `ok`, and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
10. Foreground, timeout 600000 ms. Run `go test ./internal/searchtools -count=1 -v -run '^(TestFindBodiesGenera|TestBodiesGeneraTexts|TestBodiesLargestAnswerHoldsGenera|TestLargestAnswerFitsBudget|TestSchemaComesFromDomain|TestDescriptionRules|TestSearchTextsSayHowANameIsRead|TestBodiesDescriptionSaysWhatLeavesStarsOut|TestBodiesDescriptionExplainsVolcanismAndAtmosphere|TestBodiesDescriptionNamesTheSystemPowerplayFilters|TestFindBodiesBuildsQuery|TestFindBodiesBuildsOutput|TestFindBodiesZeroResults|TestAgeTextsSayAFutureTimeHasNoAge|TestUnmappedWarnings|TestLargestAnswersHoldTheWarnings|TestBodiesLargestAnswerHoldsSystemPowerplay|TestBodiesLargestAnswerHoldsVolcanismAndAtmosphere|TestRefusedArgumentsReadNoJournal|TestSearchFromThePlayersSystem)$'`. The output has a `--- PASS:` line for each of the twenty tests, for every subtest named in criteria 7 and 8, among them `TestBodiesGeneraTexts/pointer_only_here`, `TestFindBodiesGenera/query` and `TestFindBodiesGenera/from_the_players_system`, which hold invariants 1 and 2, and for `TestLargestAnswerFitsBudget/find_bodies`, `TestSchemaComesFromDomain/find_bodies` and `TestDescriptionRules/find_bodies`, and no `--- FAIL` line. In the same output, the line after `=== RUN   TestLargestAnswerFitsBudget/find_bodies` holds `largest answer: <N> characters of a budget of 70000` with N of 52000 or more and at most 70000; and the line after `=== RUN   TestDescriptionRules/find_bodies` holds `description: <N> bytes` with N at most 3897. Before this plan they were 47211 and 3997, so each fails without this plan's work. Record the two lines in the results.
11. Foreground, timeout 600000 ms. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestGeneraAgreeWithSearch|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestBadArgumentsSendNoRequest|TestInstructionsRules|TestChecks|TestAllIsComplete|TestEveryScenarioHasItsData)$'`. The output has a `--- PASS:` line for each of the eleven tests, for every subtest named in criteria 11 and 12, and for `TestScenarios/B1/newest` to `/B6/newest`, and no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/ internal/app/testdata/schemas/ internal/app/testdata/tool_list.json`. It prints exactly two lines: one starting with `M` for `internal/app/testdata/schemas/find_bodies.json` and one starting with `A` for `internal/app/testdata/scenarios/B7.json`. Then run `grep -c '"crystalline_shards"' internal/app/testdata/schemas/find_bodies.json` and `grep -c "exobiology_log" internal/app/testdata/schemas/find_bodies.json`. Each prints `1` or more. Then run `grep -c '"radicoida"' internal/app/testdata/schemas/find_bodies.json`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -c '"genera"' internal/app/testdata/scenarios/B7.json`. It prints `1` or more.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then, foreground, timeout 600000 ms, run `go test -cover ./internal/search ./internal/spansh ./internal/searchtools`. Each of the three lines reports coverage of 95.0% of statements or more.
13. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, `find_bodies_answers` among them under each, and for the four other tests named, and no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. It reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState` and for every state scenario under it, each of which also has a line that holds `live state:` and ends in `pass`; there is no `--- SKIP` line and no `--- FAIL` line. This plan adds no state scenario. If the output has the words `journal folder not found`, this step could not run; it has not failed.
14. Foreground, timeout 600000 ms for each command. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it; each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line. If a test says the journal folder was not found, this step could not run; it has not failed.
15. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Traps". If the test says the journal folder was not found, this step could not run; it has not failed.
16. Foreground, timeout 600000 ms. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`. It uses the network: it calls the real Spansh API, read-only, with every live call the merged suite holds, more than a hundred, at least a second apart, which can take several minutes. The output has a `--- PASS:` line for `TestLiveBodyLists`, `TestLiveBodySearches`, `TestLiveBodySearches/GeneraBacteriumOrFungoida`, `TestLiveBodySearches/BiologicalSignals`, `TestLiveValueLists`, `TestLiveSystemLists` and `TestLiveCoveredLists`, no `--- FAIL` line and no `--- SKIP` line, and its package line starts with `ok`. It has a line that holds `genuses: 21 values`, and exactly seven lines that hold `covered list `. Record the `genuses:` line in the results. If Spansh cannot be reached, this step could not run; it has not failed. If it fails because Spansh answered otherwise than "What was measured" says, a genus list that gained or lost a name among them, report what was sent and what came back.
17. With the program of step 13 still in `bin/`, foreground, timeout 600000 ms, run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveScenarios|TestLiveFromCurrentSystem|TestLiveRefusedNames)$' -v -args -live -exe=bin/elite-mcp.exe`. It uses the network: it calls the real Spansh API through the built program. The output has a `--- PASS:` line for each of the three tests, for `TestLiveScenarios/B7`, and for a subtest of `TestLiveScenarios` for each other scenario that has no journal folder, and no `--- SKIP` line and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed. A call that fails once with the words "could not be reached, or is limiting requests" may be run again once.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. Then run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`, and no line names a path that contains `/responses/` or `/requests/`: a recorded file that was never committed is not in the pull request. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run `grep -c "AllGenera" internal/search/doc.go`, `grep -c "MaxGenera" internal/search/doc.go`, `grep -c "ReadsGenera" internal/search/doc.go`, `grep -c "genusNames" internal/spansh/doc.go`, `grep -c "genuses" internal/spansh/doc.go`, `grep -c "exobiology_log" internal/searchtools/doc.go`, `grep -c "TestGeneraAgreeWithSearch" internal/app/doc.go`, `grep -c "genuses" CLAUDE.md` and `grep -c "TestGeneraAgreeWithSearch" CLAUDE.md`. Each prints `1` or more. Then run ``grep -c '(`genera`)' README.md``. It prints `1` or more. Then run `grep -c "no genera reported" docs/features.md`. It prints `1` or more. Then run `grep -c "It does not say which species the biological signals are." docs/features.md`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -c "^| B7 | Which bodies within 50 ly of Sol have Bacterium or Fungoida? |" docs/acceptance-questions.md`. It prints `1`.
