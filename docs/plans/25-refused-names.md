# Cycle 25: A name a list lacks is refused, with the names to choose from

**Promote:** yes — the searches stop reading a typed name in a way the caller did not write, and a refused name comes back with the names of its list. No tool is added or removed, and no answer gains or loses a property. The text of one kind of error and the texts of four tools change.

## Goal

Cycle 24 made the searches forgive a final `s` on a word of a typed name. Its own review then found that the rule quietly searches for the wrong kind of star: a typed `M-type Star`, which Spansh spells "M (Red dwarf) Star", found "MS-type Star". The owner judged the rule itself wrong (`docs/name-lookup-proposal.md`): a person at a search box sees the valid names before they choose, and the server chose for the caller without saying so. For an agent, the refusal of a call is where the valid names can be shown. This cycle makes it so.

1. **A name is read as typed.** A typed name finds a name of one of Spansh's lists only when the two are equal once case, spaces and punctuation are set aside, as before cycle 24. A final `s` no longer finds a name. `Void Opals` is refused again, and so is `M-type Star`.
2. **The refusal gives the names.** Today a refusal offers at most five names that are close in spelling. It now gives the closest names first and then every name of the list. One list, the commodities, is long: there the refusal gives the names that share a word with the typed one when there are a few, and the whole list when there are none or too many.
3. **Names that share a word are offered too.** Today the closest names are close by letters alone, so `opals` is not offered "Void Opal" and `SCO drive` is offered nothing. A refusal now also offers the names that share a word with the typed name.
4. **One refusal for the whole call.** Today a call is refused at its first unknown name. It is now refused once, with every unknown name of every list it names.
5. **`FSD` is refused, with the frame shift drives first.** The search no longer reads `FSD` as the plain Frame Shift Drive. What the project knows about the abbreviation puts "Frame Shift Drive" first among the closest names.
6. **The descriptions say so.** Each of the four tools that take such names says that a name the list lacks is refused with the names to choose from, so a caller who is unsure types the likeliest name.

The decisions are in `docs/decisions.md`, "A name a list lacks is refused, with the names to choose from" (owner, 2026-12-08).

## Read first

- `CLAUDE.md`.
- `docs/decisions.md`: "A name a list lacks is refused, with the names to choose from"; "The blind test's findings", whose third decision this cycle takes back; "Tuning from live use" and "Milestone 2: the plan's decisions" for the privacy rules.
- `docs/name-lookup-proposal.md`: why, and what was checked.
- `docs/plans/24-blind-test.md`: contracts 2 and 3, which built what this cycle changes. It is a record and is not edited.
- The code this cycle changes or builds on:
  - `internal/search`: `service.go` (`resolveNames`, `resolveName`, `lookUpName`, `resolveDistinct`, `resolveOpenNames`, `resolveBodyNames`, `resolveSystemNames`, `resolveStationName`, `resolveSystem`, `NewService`, `WithModuleAbbreviations`), `errors.go` (`UnknownNameError`), `types.go` (`MaxSuggestions`), `vocab.go` (the open vocabularies), and the tests `looser_names_test.go` (`TestANameWithAFinalS`, `TestAbbreviationsInAModuleName`), `market_test.go`, `ships_modules_test.go`, `bodies_test.go`, `systems_test.go`, `volcanism_test.go`, `station_name_test.go` and `limits_test.go`.
  - `internal/match`: `match.go` (`Match`, `MatchDroppingS`, `keyDroppingS`, `closest`) and `match_test.go` (`TestMatchDroppingS`, `FuzzMatchDroppingS`). It gains one function; what it has does not change.
  - `internal/gamedata`: `groups.go` (`WriteOutAbbreviations`). It does not change.
  - `internal/searchtools`: `errors.go` (`toolError`, `unknownNameText`), `searchtools.go` (`namesMatchedIgnoring`), `markets.go`, `ships_modules.go`, `bodies.go`, `systems.go`, `stations.go`, and the tests `blind_test_texts_test.go` (`TestSearchTextsSayAFinalSIsIgnored`, `TestShipsAndModulesTextsNameTheOverchargeDrive`) and the tests of an unknown name in `stations_test.go`, `ships_modules_test.go`, `bodies_test.go` and `systems_test.go`.
  - `internal/toolkit`: `toolkit.go` (`ResultBudgetChars`), `errors.go` (`UserError`), `protect.go` (the text of a `UserError` is not logged). It does not change.
  - `internal/app`: `app.go` (where the search is given `gamedata.WriteOutAbbreviations`; the line does not change, the comment above it does), `e2e_test.go` (`TestUnknownCommodityEndToEnd`, `TestUnknownStationNameEndToEnd`), `looser_names_e2e_test.go` (`TestLooserNamesThroughTheServer`), `golden_test.go`.
  - `cmd/elite-mcp`: `live_test.go` (`TestLiveLooserNames`, `TestLiveLooserNamesChecks`, and `TestLiveScenarios` for how a live test starts the built program).

## Builds on

Everything merged through cycle 24 (`f03bab6` on `feat/searches`; `main` is at `b7ed7c4` and holds everything through cycle 23). Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

It uses these things earlier cycles made:

- `match.Match`, which finds a typed name ignoring case, spaces and punctuation and returns the closest names when none matches, and `match.MatchDroppingS`, which finds the names that fit once a final `s` is dropped from each word of both;
- `resolveName` and `lookUpName`, the one place in `search` that reads a typed name against a list of the source's, in three steps since cycle 24;
- `gamedata.WriteOutAbbreviations` and `search.WithModuleAbbreviations`, by which `app` gives the search the one table of abbreviations without `search` importing `gamedata`;
- `toolkit.UserError`, whose text reaches the model and is not logged, and `toolkit.ResultBudgetChars`;
- the recorded Spansh answers of the scenarios `P2` and `M3`, and the replay server, which fails a test on a request body that differs from its golden file and counts the requests to a path.

The server offers twenty tools and `docs/acceptance-questions.md` holds fifty questions. This cycle changes neither count.

## What was measured

Probes of the merged code and its recorded data on 2026-12-08. The matcher was re-implemented in a script for them; the script is not part of the repository. No journal folder was read, and the real Spansh was not called.

**The lists.** The ten lists `resolveNames` reads, as recorded under `internal/spansh/testdata/replay/responses/`. "Characters" is the length of the list written out, each name in quotes, with a comma and a space between names.

| List | Names | Characters |
|---|---|---|
| commodity | 411 | 8,170 |
| module | 153 | 4,179 |
| kind of atmosphere | 78 | 1,586 |
| body subtype | 61 | 1,375 |
| ship | 49 | 806 |
| ring hotspot mineral | 30 | 443 |
| material | 25 | 286 |
| kind of volcanism | 22 | 510 |
| faction state | 21 | 281 |
| Power | 12 | 200 |

- All ten together take 17,836 characters. A tool result may hold 45,000 (`toolkit.ResultBudgetChars`).
- The largest list one call can be refused with is the commodity list. The five lists of `find_bodies` take 4,200 characters together, and the ship and module lists of `find_ships_and_modules` 4,985.
- The module list holds two cabins under two spellings each, which `match.Match` reads as one name each. No other list holds two names `match.Match` reads as one.

**What five names close in spelling miss.** With cycle 24's final `s` step taken out of the reading:

- `M-type Star` is offered "MS-type Star", "S-type Star", "F (White) Star" and "T Tauri Star". "M (Red dwarf) Star" is not among them.
- `gas giants` is offered "Water giant" and three of the gas giants Spansh lists, and not the others.
- `opals`, as a commodity, is offered "Ngadandari Fire Opals", "Cobalt" and "Coral Sap", and not "Void Opal".
- Nothing at all is offered for a player's short form: `LTD` and `limpets` as commodities; `AFMU`, `SCB`, `DSS` and `SCO drive` as modules; `T9` and `DBX` as ships; `ELW` and `HMC` as kinds of body; `CO2` as an atmosphere; `ALD` as a Power.

So the closest names alone leave a caller without the name in each of these cases, and the whole list does not.

**Names that share a word.** A word is a run of letters and digits, compared in lower case with a final `s` dropped, as `match.MatchDroppingS` reads one. Tried on 33 typed commodity names and 13 typed module names:

| Typed | Close by letters | Sharing a word |
|---|---|---|
| `opals` (commodity) | "Ngadandari Fire Opals", "Cobalt", "Coral Sap" | "Void Opal", "Ngadandari Fire Opals" |
| `gold ore` (commodity) | "Gold" | "Gold", "Sothis Crystalline Gold" |
| `relics` (commodity) | four of the six relics, and "Helium" | the six relics |
| `SCO drive` (module) | none | the two drives with "(SCO)" in their names, then the other two with "Drive" |

- In every sample where the letters gave a wrong or an incomplete set, the shared words gave the right names. They gave nothing for `LTD`, `limpets`, `booze`, `AFMU` and the misspelt `tritum`, and nothing for `ore`, which is close by letters to five wrong names.
- The most commodity names one word brings is 23 ("tissue"), then 20 ("sample") and 15 ("thargoid"). Spansh's commodity list has no limpets under any name.
- Shared words rank a misspelt name badly when they come first: `Pythn Mk II` shares two words with "Anaconda Mk II" and none with "Python MkII", which is closest by letters, and `Civil Wr` shares one word with three faction states. So the closest names keep the letters first (contract 2).

**A trial build (the review of this plan, 2026-12-08).** A second agent built the risky parts roughly in a throwaway worktree: `match.SharingWords`, the reading as typed with the ranking and both limits, and one error gathered across the lists. Every count and example of this section held on the real code. The tests that failed are the ones "Rules and traps" names; no test of `match`, `gamedata`, `statetools` or `spansh` failed, nor `TestScenarios`, `TestUnknownStationNameEndToEnd` or `TestProcess`. A refused call fetched the system and its one list and sent no search, and the replay server does not fail a test on a recorded request that is never sent.

**Against a normal answer.** A search answers 10 rows by default and at most 25. The recorded answers of the scenarios take 1,000 to 1,750 characters with three rows and 2,700 to 6,500 with ten. So the commodity list, at 8,170 characters, is larger than any recorded answer, the module list is about one default page, and each of the other eight lists is well under one.

**What the final `s` step finds.** For `Void Opals`, `Agronomic Treatments`, `Earth-like worlds`, `fuel scoops`, `Water Geyser` and `elections` it finds the one name a reader would expect. For `M-type Star` it finds "MS-type Star", and for `CS Star` it finds "C Star". As a way to rank the closest names it is useful; as a reading it is wrong for those two.

**`FSD`.** With `FSD` written out, the typed name `FSD` matches "Frame Shift Drive", and `FSD (SCO)` matches "Frame Shift Drive (SCO)". The names that hold the letters are "Guardian FSD Booster" and "Rocket Propelled FSD Disruptor".

**The texts.**

- Four descriptions say how a name is matched against a list of Spansh's, each through the constant `namesMatchedIgnoring`, and each then says "an unknown name gets the closest names back": `find_commodity_markets`, `find_ships_and_modules`, `find_bodies` and `find_systems`.
- The words "a final s" stand in four golden schemas of the search tools and no other: `find_bodies.json` (6 times), `find_commodity_markets.json` (2), `find_ships_and_modules.json` (3) and `find_systems.json` (3). Of the search tools' schemas, `FSD` stands in `find_ships_and_modules.json` alone; the state tools' schemas that hold it do not change.
- `app.go` holds a comment above the line that gives the search its function: "The search reads FSD in a module's name as the words Frame Shift Drive". Under contract 3 that is no longer what the search does with it.
- Descriptions, of under 4,000 characters allowed: `find_bodies` 3,659; `find_systems` 3,085; `find_ships_and_modules` 3,056; `find_commodity_markets` 2,193.
- The text of a refused name is a `toolkit.UserError`. `toolkit` does not log such a text.

**What pins today's behaviour.**

- No scenario of `internal/scenarios` types a name that needs the final `s` step or `FSD`: cycle 24 changed no scenario, and every scenario passed before it.
- The refusal's text is asserted word for word in `searchtools` (`stations_test.go`, `ships_modules_test.go`, `bodies_test.go`, `systems_test.go`) and by its first words in `app` (`TestUnknownCommodityEndToEnd`).

## What changes

| Path | What it is |
|---|---|
| `internal/match` | One new function: the names of a list that share a word with a typed name. Tests and a fuzz test. `Match`, `AllMatches` and `MatchDroppingS` do not change. |
| `internal/search` | A typed name resolves as typed alone. The final `s` step and the abbreviation step rank the closest names and no longer resolve, and names that share a word are offered after the names close by letters. One error for every unknown name of a call, each with its closest names and its whole list, or, for a long list, with the names that share a word. Two limits. Tests. |
| `internal/searchtools` | The text of a refused name: the closest names, then every name of the list, or the names that share a word for a long list, for every unknown name, within the result budget. The words of four descriptions and of their schema texts on how a name is read and what a refusal gives. The words on `FSD`. Tests. |
| `internal/app` | Four golden schemas. The end-to-end tests of a refused name. In `app.go` the comment above the wiring says what the search now does with the function; the line of wiring does not change. |
| `cmd/elite-mcp` | The live test of cycle 24's looser names becomes a live test of refused names, behind `-live`. |
| `docs/features.md` | "Rules every search follows": how a name is read, and what a refusal gives. The section of `find_ships_and_modules` on `FSD`. |
| `CLAUDE.md` | The lines for `match`, `search` and `searchtools`. |

No new package and no new import. No tool, no scenario, no scenario output, no stored journal folder, no recorded Spansh answer and no golden request body changes. The server instructions do not change. `internal/gamedata`, `internal/statetools`, `internal/commander`, `internal/journal`, `internal/engineering`, `internal/toolkit`, `internal/spansh` and `internal/livecheck` do not change.

## Contracts

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

Six names are fixed here, because two parts of the cycle meet at them: `match.SharingWords`; `search.UnknownNamesError`; the fields `Listed` and `ListSize` of `search.UnknownNameError`; and the limits `search.MaxNamesListed` and `search.MaxWordMatches`. Every other name is the implementer's choice.

### 1. A name is read as typed

**The decision (owner, 2026-12-08):** the server never searches for a name the caller did not write. A typed name finds a name of a list of Spansh's only as `match.Match` finds it: the two are equal once case, spaces and punctuation are set aside. <!-- PROTECTED -->

- It holds for the ten lists `resolveNames` reads: commodity, ship, module, material, ring hotspot mineral, body subtype, kind of volcanism, kind of atmosphere, faction state and Power.
- A final `s` no longer finds a name in any of them. `Void Opals`, `Agronomic Treatments`, `Earth-like worlds`, `Water Geyser`, `M-type Star` and `CS Star` are each unknown, and no search is made for them.
- A name that differs in case, spaces or punctuation is still found: `python mk ii` finds "Python MkII", and `multicannon` finds "Multi-Cannon".
- **This takes back contract 3 of cycle 24,** and with it that cycle's change to a protected rule of cycle 23. Cycle 23's rule stands again as it was written: no lookup but those of materials, modules and kinds of module, which are `gamedata`'s and serve the state tools, drops an `s`. <!-- PROTECTED -->
- **A station's name and a system's name are read as today.** `resolveStationName` and `resolveSystem` do not change. <!-- PROTECTED -->
- `match.Match`, `match.AllMatches` and `match.MatchDroppingS` do not change. `MatchDroppingS` stays: `gamedata` uses it, and `search` now uses it to rank (contract 2).
- **Ranking is not reading.** Contract 2 drops a final `s` to order the names a refusal offers. It finds no name and no search is made by it, so cycle 23's rule on which lookups drop an `s` is not touched by it. <!-- PROTECTED -->

### 2. The refusal gives the names

**The decision (owner, 2026-12-08):** a name a list lacks is refused, and the refusal shows the caller the valid names. No tool that lists names is added. <!-- PROTECTED -->

**The decision (owner, 2026-12-08):** a refusal offers the names that share a word with the typed name beside the names close by letters, and the commodity list is held back when a few names share a word. No semantic search is built: the caller is a language model, and the server's part is to put the names in front of it. <!-- PROTECTED -->

#### Names that share a word (`internal/match`)

- `match` gains `SharingWords(given string, candidates []string) []string`. It returns every candidate that shares at least one word with `given`, each spelling once.
- A word is a run of letters and digits, compared in lower case with a final `s` dropped, as `MatchDroppingS` reads a word. So `opals` shares a word with "Void Opal", and `gold ore` with "Gold".
- The order: the candidate that shares more words comes first; then the one with fewer words of its own that are not shared, so `opals` gives "Void Opal" before "Ngadandari Fire Opals"; then the list's order.
- A typed name with no word, or one that shares none, gives nothing.
- It finds no name and resolves nothing. It is for ordering what a refusal offers.

#### What a refusal holds (`internal/search`)

- **One refusal for the whole call.** A call that types unknown names is refused once, with every unknown name of every list it names: the lists in the order the service resolves them today, the names of a list in the order typed, a name typed twice once. The error is a `*search.UnknownNamesError`, which holds one `*search.UnknownNameError` for each unknown name.
- **Each unknown name has its closest names,** in `Suggestions`, each once, in this order:
  1. the names that fit the typed name once a final `s` is dropped from each word of both (`match.MatchDroppingS`), whether one fits or several, in the list's order;
  2. for a module's name, when the service was given a function to write out abbreviations and it changed the name: the name the written-out form finds, as typed or with a final `s` dropped;
  3. the closest names by letters of the typed name, as `match.Match` gives them;
  4. the names that share a word with the typed name, in the order of `match.SharingWords`;
  5. for a module's name whose written-out form differs: its closest names by letters, then the names that share a word with it.
- So the name cycle 24 would have read a typed name as is now the first name offered, and the names today's refusal offers keep their order, with the names that share a word after them.
- **Letters come before words here, on purpose.** A misspelt name is closest by letters: `Pythn Mk II` shares two words with "Anaconda Mk II" and none with "Python MkII", and `Civil Wr` shares one word with three faction states. The words fill what the letters miss: `SCO drive` is close to nothing by letters.
- **Each unknown name has the count of its list,** in the new field `ListSize` of `UnknownNameError`: how many names the list holds.
- **A list of at most `search.MaxNamesListed` names, 200, is given whole.** The new field `Listed` holds every name of the list, each once, in the list's order, and `Suggestions` holds at most `search.MaxSuggestions`. Nine of the ten lists are so today.
- **A longer list is held back when a few names share a word.** The names of steps 1 and 4 are the ones that fit by an `s` or share a word. When there are between one and `search.MaxWordMatches` of them, 25, `Suggestions` holds exactly those, all of them, those of step 1 first, and nothing of steps 2, 3 and 5; and `Listed` is nil. Only the commodity list is so long today.
- **A longer list is given whole when none shares a word, or more than 25 do.** Then `Listed` holds the whole list and `Suggestions` at most `search.MaxSuggestions`, as for a short list. So `LTD`, `limpets` and the misspelt `tritum` get the whole commodity list, and `opals`, `Void Opals` and `relics` get the few names that share a word.
- Both limits are `search`'s, with its other limits. `searchtools` types neither number.
- **A station has no list.** An unknown station name is an `*UnknownNameError` for `VocabStation` as today, with the lookup's own names as its suggestions, `Listed` nil and `ListSize` 0. It is not gathered with the names of the lists.
- **An unknown system is refused as today,** by its own error. Which problem of a call is reported when it has several kinds is as today.
- **No search is made** for a call with an unknown name, and each list is fetched at most once for it, as today. <!-- PROTECTED -->
- A hint, not a rule: an `UnknownNamesError` whose `Unwrap` gives its `*UnknownNameError`s keeps every test of today that looks for one with `errors.As` finding the first.

#### The text (`internal/searchtools`)

- For each unknown name the text says that no such thing is named so, with the name as typed and the list's word for the thing (`commodity`, `body subtype`), as today.
- **When the list is given:** it gives that name's closest names, when it has any, as the closest names, and says what makes a name close here: it differs by a final `s`, writes out an abbreviation, is close in spelling or shares a word. It gives each list once, however many of its names were unknown: every name of the list, in quotes, in the list's order, said to be every such name Spansh lists.
- **When the list is held back:** it gives that name's names as every name of Spansh's that shares a word with it or differs from it only by a final `s`, in quotes, in order. It says how many names the list holds, and that none of the others shares a word with the typed name. It shows nothing else of the list.
- It says that no search was made, and what to do: call again with the name the user meant; and if none of the names shown is what the user meant, try another name for the thing, or tell the user that Spansh does not list it.
- **The text never says which name the user meant,** and never says of the closest names that they are spelled like the typed name: "Frame Shift Drive" is offered first for `FSD` and is not spelled like it, and "MS-type Star" is offered first for `M-type Star` and is not what it means. <!-- PROTECTED -->
- **The text never says a list is shown whole when it is not,** and never says that names share a word when they are only close by letters. <!-- PROTECTED -->
- The text of an unknown station name and of an unknown system does not change.
- **A refusal never passes the result budget.** The text gives the lists whole, in order, while it stays within `toolkit.ResultBudgetChars`. A list that would take it past the budget is left out whole, and the text then says that the list is too long to show and how many names it holds; the closest names are still given. With the lists as recorded no list is left out: the largest refusal of one list is the commodity list's, about 8,300 characters, for a name that shares no word with any.
- The text is a `toolkit.UserError`, as today, and so is not logged.

### 3. `FSD` in the searches

**The decision (owner, 2026-12-08):** the search no longer reads `FSD` as a name. It is refused as any name a list lacks, and what the project knows of the abbreviation ranks the closest names.

- `FSD`, `fsd` and `FSDs`, as a module's name, are unknown. The first of the closest names is "Frame Shift Drive", by step 2 of contract 2. `FSD (SCO)` is unknown, and its first closest name is "Frame Shift Drive (SCO)". `FSD Interdictor` is unknown, and its first is "Frame Shift Drive Interdictor".
- A name the list holds as typed is found as typed: "Guardian FSD Booster" and "Rocket Propelled FSD Disruptor" find themselves.
- A ship's name, a commodity's and every other list's is never written out: `FSD` as a ship is unknown, and gets nothing from the abbreviation.
- **The one table of abbreviations, `gamedata.WriteOutAbbreviations`, `search.WithModuleAbbreviations` and `app`'s one line of wiring all stay.** The search is given the function as today and uses it to rank. With no function given, `FSD` is unknown and gets nothing from the abbreviation: its closest names are the two that hold the letters. <!-- PROTECTED -->
- **The state tools read `FSD` as today.** There the word names the kind, and finds every model of it; it never picks one model. Nothing of `gamedata` or `statetools` changes.
- **This takes back the reading of `FSD` in the second decision of 2026-12-07.** The rest of that decision stands: the description names each of Spansh's three models of frame shift drive and says that a search for one model never finds another.

### 4. The texts

- **How a name is read.** Every text of a search tool that says how a name is matched against a list of Spansh's says "ignoring case, spaces and punctuation", and none says anything of a final `s`. The four descriptions take the words from one value, as today; a schema text is a struct tag and cannot, so a test holds every such text to the same words.
- **What a refusal gives.** The four descriptions say today that "an unknown name gets the closest names back". Each now says, in the same words taken from one value:
  - that a name the list lacks is refused;
  - that the refusal gives the names to choose from;
  - that a caller who is unsure of a name gives the likeliest one.
- These words do not promise the whole list, because a long list is not always given whole.
- The description of `find_ships_and_modules`:
  - keeps what it says of the three models of frame shift drive, with their names;
  - no longer says that `FSD` is read as Frame Shift Drive, in any words;
  - says that a module is named by Spansh's name in full, and that an abbreviation such as `FSD` is refused with the names to choose from.
- The schema text of a module's `name` no longer says that `FSD` is read as Frame Shift Drive.
- The schema text of `station_name` keeps its words.
- No example call changes.

### 5. The live check

- `cmd/elite-mcp`'s `TestLiveLooserNames` and `TestLiveLooserNamesChecks` are replaced by `TestLiveRefusedNames` and `TestLiveRefusedNamesChecks`. The live test is behind `-live` and `-exe` and starts the built program as `TestLiveScenarios` does. Each call names its reference system, so no journal file is read. Its subtests:
  - `void_opals`: `find_commodity_markets` for the commodity `Void Opals` is an error result whose first name offered is "Void Opal" and which offers at most 25 names: the list is held back;
  - `ltd`: `find_commodity_markets` for the commodity `LTD` is an error result that offers at least 300 names, "Low Temperature Diamonds" among them: the list is given whole;
  - `m_type_star`: `find_bodies` with the subtype `M-type Star` is an error result whose text holds "M (Red dwarf) Star";
  - `fsd`: `find_ships_and_modules` for a module named `FSD` is an error result whose text holds "Frame Shift Drive", "Frame Shift Drive (SCO)" and "Mk II Supercharge Optimised Frame Shift Drive (SCO)", each in quotes;
  - `two_names`: one `find_bodies` call with an unknown subtype and an unknown kind of atmosphere is one error result that holds both typed names;
  - `as_typed`: `find_commodity_markets` for the commodity `void opal` answers without an error.
- The live test does not check the result budget: `cmd/elite-mcp` may not import `toolkit`, and `searchtools`' test and criterion 12 hold the budget. It prints the length of each text, which the validation records.
- It makes its own calls: `callScenario` stops a test on an error result.
- It prints, for each call, how long it took, the length of the text and the number of names in quotes, and nothing else of an answer. It pauses between calls as the live suite does.
- `TestLiveRefusedNamesChecks` runs without a flag on made-up texts and shows that each check can fail.
- `spansh`'s live tests do not change. `TestLiveShipAndModuleLists` still requires the two names of a drive the description gives.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system, station, power, faction or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of an answer or of the real journals,** but for the exceptions the owner approved before this cycle. This cycle adds none. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **No text says something the server does not do.** A wrong description is a defect, not a nit.
- **The description budget.** A description stays under 4,000 characters. `find_bodies` has 3,659: the words on a refusal are longer than today's and the words on a final `s` go, so measure it.
- **The server instructions do not change.** They have 2,997 of 3,000 characters.
- **Tests of cycle 24 assert what this cycle takes back on purpose:**
  - `search`'s `TestANameWithAFinalS`: its ten subtests of a list, `two_names_fit` and `star_class_letter` expect a name with an `s` too many or too few to resolve. Each such name is now unknown. `as_typed_wins`, `still_unknown`, `not_a_station` and `not_a_system` stay true.
  - `search`'s `TestAbbreviationsInAModuleName`: `alone`, `with_a_final_s`, `inside_a_name`, `interdictor` and `asked_for_once` expect `FSD` to resolve. `a_name_as_typed_wins` holds one name that resolved by a final `s`, "Guardian FSD Boosters", and expects the function never to be called; it is now called to rank an unknown name. `still_unknown` and `no_function_given` expect exactly the closest names `match.Match` gives; names that share a word now follow them. `only_modules` stays true.
  - `search`'s `volcanism_test.go`: its unknown name was changed to `Water Geyzers` because `Water Geyser` resolved. `Water Geyser` is unknown again; either name serves.
  - `searchtools`' `TestSearchTextsSayAFinalSIsIgnored` requires the words "a final s on a word", and `TestShipsAndModulesTextsNameTheOverchargeDrive` that the texts say how `FSD` is read.
  - `app`'s `TestLooserNamesThroughTheServer` expects `P2`'s answer for `FSD` and `M3`'s for `Agronomic Treatments`.
  - `cmd/elite-mcp`'s `TestLiveLooserNames` and `TestLiveLooserNamesChecks`.
- **Tests of earlier cycles assert the old text of a refusal:** word for word in `searchtools`' `stations_test.go`, `ships_modules_test.go`, `bodies_test.go` and `systems_test.go`, and by its first words in `app`'s `TestUnknownCommodityEndToEnd`. They change with the text. The cases of an unknown station name in `stations_test.go` and `app`'s `TestUnknownStationNameEndToEnd` do not: that text stays.
- **Tests of earlier cycles hold the closest names to an exact list.** `search`'s `TestUnknownShipStopsSearch/misspelt_ship` expects exactly "Python MkII" for `Pythn Mk II`; the ships that share "Mk" and "II" now follow it. Such a test gains names after the ones it has; the names it has keep their order and their place at the front. That is this cycle's ranking, not a weakened test. A test that only holds the first name, such as `TestResolveFactionStates/an_unknown_state_stops_the_search` with "Civil War" for `Civil Wr`, stays true, because letters come before words.
- `search`'s `TestMaxSuggestionsIsTheMatchersLimit` passes unchanged. Its comment speaks of one limit on suggestions; `MaxWordMatches` is a second, for a held-back list alone, and the comment may say so.
- Look for others before the first full test run: every test that expects a name to be unknown, and every test that reads `Suggestions`.
- **Tests that must still pass unchanged:** every test `internal/match` has today, and every test of `internal/gamedata` and `internal/statetools`; `search`'s tests of station names (`station_name_test.go`), of an unknown system, and `TestMaxSuggestionsIsTheMatchersLimit`; every replay test of `internal/spansh`; `app`'s `TestInstructionsRules`, `TestUnknownStationNameEndToEnd` and `TestScenarios`, with every golden output unchanged.
- **The schemas change in four files and no other:** `find_bodies.json`, `find_commodity_markets.json`, `find_ships_and_modules.json` and `find_systems.json`. Regenerate with `-update` and read the difference. `tool_list.json` does not change.
- **No recorded answer and no golden request body changes.** A refused call fetches the lists it needs and sends no search. The replay server fails a test on any request its set does not hold.
- **`search.MaxSuggestions` stays 5 and stays `match`'s limit.** The whole list is in `Listed`, never in `Suggestions`. Only a held-back list has more than five names in `Suggestions`, and then at most `search.MaxWordMatches`.
- **A long list in a test.** No list of the fake sources of `search`'s tests is likely to hold more than 200 names. A test of a held-back list builds one, or uses the recorded commodity list.
- **`match.SharingWords` is new code in a package the state tools share.** Nothing of the state side calls it, and no existing function of `match` changes: no line of `match_test.go` is removed.
- **The recorded lists of the end-to-end tests are long and short as the real ones:** the commodity lists of `app`'s set and of scenario `M3` hold 411 names, and the module list of scenario `P2` holds 153. So `Agronomic Treatments` is refused with the list held back, `Tritum` with the whole commodity list, and `FSD` with the whole module list.
- **`Listed` is the service's own copy.** `Source.Names` already returns a copy; no caller can change the adapter's list through an error.
- **A query is not half resolved.** A call with an unknown name returns the error and no page. Whatever the service wrote into its own copy of the query before it found the name is never used.
- **A schema text is a struct tag,** a literal that cannot hold a constant. The texts of contract 4 are held to one wording by a test.
- **The live test never reads the real journal folder.** Each of its calls names a system. It is given a journal folder as `TestLiveScenarios` is.
- **A live search can find no row** when no recent data was reported. `as_typed` requires an answer without an error, not a row.
- **Spansh's lists can change.** The live test names "M (Red dwarf) Star" and the three drives, which the recorded lists hold. If Spansh no longer lists one, report it; do not change the check to get a pass.
- **A journal file's name holds local time; its header and every line hold UTC.** No test of this cycle reads one, but the suite does.
- **No test waits real time** beyond the pauses the live suite already has, no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- **The state tools' final `s`.** The names of materials, modules and kinds of module keep cycle 23's reading. Their tables are the project's own and complete, so a real name matches as typed, and each answer names the rows it shows. The owner decided so on 2026-12-08.
- A tool that lists the names of a list. The owner decided against it on 2026-12-08, unless a blind test after this cycle shows that a reader cannot reach a name through a refusal.
- Semantic search, by embeddings or any model. The caller is a language model, and the server puts the names in front of it.
- The whole list in every refusal. The owner chose to hold the commodity list back when a few names share a word. What that leaves is a typed name that shares a word with wrong names only, while the right name shares none; a blind test after this cycle shows whether it happens.
- A change to `match.Match`'s closest names, and names that share a word in the state tools' suggestions.
- A second row in the table of abbreviations.
- The two spellings of a cabin in Spansh's module list. `match.Match` reads each pair as one name, as before cycle 24.
- A search that finds more than one model of drive, and a module filter of several names.
- A second run of the blind test. It waits for the owner.
- A change to an example call, to the server instructions, to a scenario, to a stored journal folder or to a recorded answer.
- The nits recorded in `docs/status.md` from earlier reviews, and every request of `docs/feature-requests.md`.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | In each of the ten lists a name with an `s` too many or too few is unknown and no search is made; a name that differs in case, spaces or punctuation is found; `M-type Star` and `CS Star` are unknown; a station's name and a system's name are read as today | `search`: `TestANameIsReadAsTyped` with subtests `commodity`, `ship`, `module`, `material`, `ring_hotspot`, `body_subtype`, `volcanism`, `atmosphere`, `faction_state`, `power`, `loosely`, `star_class_letter`, `not_a_station`, `not_a_system` |
| 2 | `SharingWords` returns every candidate that shares a word with the typed name, in any case and punctuation and with a final `s` dropped from a word of either; the one that shares more words first, then the one with fewer other words, then the list's order; each spelling once; nothing for a name with no word or one that shares none; it never panics | `match`: `TestSharingWords` with subtests `a_shared_word`, `a_final_s`, `case_and_punctuation`, `more_shared_first`, `fewer_other_words_first`, `each_once`, `no_word`, `none_shared`; `FuzzSharingWords` |
| 3 | An unknown name has its closest names in the order of contract 2: the name that fits once an `s` is dropped comes first; when two fit, both come first; a misspelt name gets the closest by letters first, `Pythn Mk II` its "Python MkII" before any ship that shares "Mk" and "II"; the names that share a word follow the names close by letters, and are offered when no name is close by letters; a name close to nothing and sharing no word gets none; never more than `MaxSuggestions` when the list is given | `search`: `TestTheClosestNamesOfARefusal` with subtests `a_final_s_first`, `two_names_fit`, `by_letters_first`, `shared_words_follow`, `shared_words_alone`, `none_close`, `at_most_five` |
| 4 | An unknown name of a list of at most `MaxNamesListed` names has every name of its list, each once, in the list's order, and the count of the list; a list of exactly 200 names is given whole; a station's name has no list and a count of 0 | `search`: `TestARefusalHoldsTheWholeList` with subtests `every_name_once`, `exactly_200_names`, `the_count_of_the_list`, `a_station_has_none` |
| 5 | An unknown name of a longer list: when between one and `MaxWordMatches` names fit by an `s` or share a word, it has exactly those, all of them, in order, and no list; a name only close by letters is not among them. When none fits or shares, or 26 do, it has the whole list and at most `MaxSuggestions` closest names. Either way it has the count of the list | `search`: `TestALongListIsHeldBack` with subtests `a_shared_word`, `a_final_s`, `exactly_25`, `none_shares`, `only_close_by_letters`, `26_share`, `the_count_of_the_list` |
| 6 | One call with several unknown names is refused once with all of them: two of one list, names of two lists, a name typed twice once; the lists and names in order; no search is made and each list is fetched once | `search`: `TestEveryUnknownNameOfACall` with subtests `one_list`, `two_lists`, `typed_twice`, `in_order`, `no_search`, `each_list_fetched_once` |
| 7 | With the function given: `FSD`, `FSDs`, `FSD (SCO)` and `FSD Interdictor` are unknown, each with the name its written-out form finds first; "Guardian FSD Booster" finds itself; `FSD` as a ship gets nothing from the abbreviation. With no function given, `FSD` is unknown and gets nothing from the abbreviation | `search`: `TestAbbreviationsInAModuleName` with subtests `alone`, `with_a_final_s`, `inside_a_name`, `interdictor`, `a_name_as_typed_wins`, `only_modules`, `no_function_given` |
| 8 | The text of a refusal: each unknown name as typed with its list's word; that no search was made; what to do. With the list given: the closest names, with what makes a name close, and each list once and whole. With the list held back: the names as every name that shares a word or differs by a final `s`, the count of the list, and that none of the others shares a word. It never says which name was meant, never says the closest names are spelled like the typed one, and never calls a list whole that is not. The texts of an unknown station name and system are as today | `searchtools`: `TestRefusalText` with subtests `one_name`, `none_close`, `two_names_one_list`, `two_lists`, `held_back`, `no_search_was_made`, `never_says_which_was_meant`, `a_station_as_today`, `a_system_as_today` |
| 9 | A refusal never passes the result budget: a list that would take it past is left out whole and the text says so with its count of names; the closest names are still given | `searchtools`: `TestARefusalFitsTheBudget` with subtests `fits_whole`, `one_list_left_out`, `closest_names_stay` |
| 10 | Every text of a search tool that says how a name is matched says "ignoring case, spaces and punctuation" and nothing of a final `s`; the four descriptions share one value for it and one for what a refusal gives, which says the three things of contract 4 and does not promise the whole list; `station_name` keeps its words | `searchtools`: `TestSearchTextsSayHowANameIsRead` with subtests `descriptions`, `a_refusal`, `schema_texts`, `station_name` |
| 11 | The description of `find_ships_and_modules` names "Frame Shift Drive (SCO)" and "Mk II Supercharge Optimised Frame Shift Drive (SCO)", says a search for one model never finds another, says an abbreviation such as `FSD` is refused, and says in no words that `FSD` is read as a name; neither does the schema text of a module's `name`; the example is unchanged | `searchtools`: `TestShipsAndModulesTextsNameTheOverchargeDrive` |
| 12 | Through the server and the recorded answers of Spansh. Scenario `M3`'s call with `Agronomic Treatments` is an error result that offers "Agronomic Treatment" first and at most 25 names, says how many names the recorded commodity list holds, and does not show the list. The call with `Tritum` is an error result that offers "Tritium" first and holds every name of the recorded commodity list. Scenario `P2`'s call with `FSD` is an error result that offers "Frame Shift Drive" first and holds every name of the recorded module list. Each is within the budget, with each list it needs fetched once and no search sent | `app`: `TestRefusedNamesThroughTheServer` with subtests `held_back`, `fsd`, each (both); `TestUnknownCommodityEndToEnd` (both) |
| 13 | Every largest answer fits the budget, and every description is under 4,000 characters | `statetools` and `searchtools`: `TestLargestAnswerFitsBudget`, `TestDescriptionRules` |
| 14 | The four changed schemas match their golden files, the tool list still names twenty, the server instructions keep their rules, and every scenario still passes with its golden output unchanged | `app`: `TestToolSchemasMatchGolden` (both); `TestToolListIsStatic`; `TestInstructionsRules`; `TestScenarios` (both); step 9 |
| 15 | What the matcher had, the tables and the state tools did not change | step 6 |
| 16 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations`; step 11 |
| 17 | As a child process, every tool still answers | `cmd/elite-mcp`: `TestProcess`, under both `newest` and `older` |
| 18 | Live, against the real Spansh: the built program refuses `Void Opals` with the list held back, `LTD` with the whole list, and `M-type Star` and `FSD` with the names of contract 5; refuses two unknown names at once; and finds `void opal`. Every live test of the adapter and every search scenario still passes | `cmd/elite-mcp`: `TestLiveRefusedNames` with subtests `void_opals`, `ltd`, `m_type_star`, `fsd`, `two_names`, `as_typed`; `TestLiveRefusedNamesChecks`; `TestLiveScenarios`; `TestLiveFromCurrentSystem`. `spansh`: the tests whose names start `TestLive` |
| 19 | Live, against the real journal folder: the state tools of the built program still answer, and the checks and replays of earlier cycles still pass | `cmd/elite-mcp`: `TestLiveState`; `livecheck`: the eleven `TestLive…` comparisons and the five replays |
| 20 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: `match.SharingWords` with its tests; then the reading, the ranking, the two limits and the error in `search`, with its tests; then the refusal's text and the budget rule in `searchtools`; then the descriptions and schema texts, the four golden schemas and the two `app` tests; then the live test and the docs. Each part regenerates the golden schemas its own texts change, so that `TestToolSchemasMatchGolden` passes at the end of each.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 and 14 call the real Spansh API, read-only. Step 14 sends the name of no system but Sol, Deciat and the systems the scenarios name.
- Steps 15 to 17 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected. The counts of a `live` or `replay` line may then be higher than in earlier runs.
- A step that reads the real journals prints counts only, except that a symbol check also prints a game code, a legal state word or a material's symbol, as approved before this cycle. If one fails, report the count line and what it printed. Do not copy any other value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- This cycle changes no table of `gamedata`, so no step runs the cross-check.
- Step 18 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/gamedata internal/statetools internal/commander internal/journal internal/engineering internal/livecheck internal/upstream internal/toolkit internal/config internal/spansh internal/scenarios`. It exits 0 and prints nothing: the tables, the state tools, the adapter and the scenarios did not change. Then run `grep -c "search.WithModuleAbbreviations(gamedata.WriteOutAbbreviations)" internal/app/app.go`. It prints `1`: the wiring did not change. Then run `grep -c "reads FSD in a module's name as" internal/app/app.go`. It prints `0`: the comment no longer says what the search no longer does (`grep -c` exits 1 when it prints `0`, which is expected). Then run `git diff --numstat origin/feat/searches -- internal/match/match_test.go`. It prints nothing, or one line whose second number is `0`: no line of the tests the matcher had was removed. Then run `go test ./internal/match ./internal/gamedata -count=1 -v -run '^(TestMatch|TestAllMatches|TestMatchDroppingS|TestSharingWords|TestWriteOutAbbreviations|TestFindModuleGroups|TestOnlyThreeLookupsDropAnS|TestDroppingAnSKeepsNamesApart)$'`. The output has a `--- PASS:` line for each of the eight tests and for every subtest named in criterion 2, and no `--- FAIL` line. Then run `go test ./internal/match -run '^$' -fuzz '^FuzzSharingWords$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
7. Run `go test ./internal/search -count=1 -v -run '^(TestANameIsReadAsTyped|TestTheClosestNamesOfARefusal|TestARefusalHoldsTheWholeList|TestALongListIsHeldBack|TestEveryUnknownNameOfACall|TestAbbreviationsInAModuleName|TestMaxSuggestionsIsTheMatchersLimit)$'`. The output has a `--- PASS:` line for each of the seven tests and for every subtest named in criteria 1 and 3 to 7. There is no `--- FAIL` line. Then run `go test ./internal/search -count=1 -run 'TestANameWithAFinalS' -v`. The output has no `--- PASS:` line and the words `no tests to run`: the test of the rule that was taken back is gone.
8. Run `go test ./internal/searchtools -count=1 -v -run '^(TestRefusalText|TestARefusalFitsTheBudget|TestSearchTextsSayHowANameIsRead|TestShipsAndModulesTextsNameTheOverchargeDrive|TestTextsOfTheBlindTest|TestDescriptionRules|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the seven tests and for every subtest named in criteria 8, 9 and 10. There is no `--- FAIL` line. Record in the results the lines `largest answer:` of `TestLargestAnswerFitsBudget`.
9. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestRefusedNamesThroughTheServer|TestUnknownCommodityEndToEnd|TestUnknownStationNameEndToEnd|TestInstructionsRules|TestToolListIsStatic|TestToolSchemasMatchGolden|TestScenarios|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the eight tests, and for `TestRefusedNamesThroughTheServer/held_back` and `/fsd`, each under both `newest` and `older`. There is no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/`. It prints exactly four lines, each starting with `M`, and they name `find_bodies.json`, `find_commodity_markets.json`, `find_ships_and_modules.json` and `find_systems.json`. Then run `git diff --exit-code origin/feat/searches -- internal/app/testdata/tool_list.json internal/app/testdata/scenarios internal/app/testdata/replay`. It exits 0 and prints nothing: no scenario output and no recorded answer changed.
10. Run `grep -c "a final s" internal/app/testdata/schemas/find_bodies.json`, and the same for `find_commodity_markets.json`, `find_ships_and_modules.json`, `find_systems.json` and `find_stations.json`. Each prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -c "ignoring case, spaces and punctuation" internal/app/testdata/schemas/find_bodies.json`, and the same for `find_commodity_markets.json`, `find_ships_and_modules.json` and `find_systems.json`. Each prints `1` or more. Then run `grep -c "is read as Frame Shift Drive" internal/app/testdata/schemas/find_ships_and_modules.json`. It prints `0`. Then run `grep -c "Mk II Supercharge Optimised Frame Shift Drive (SCO)" internal/app/testdata/schemas/find_ships_and_modules.json`. It prints `1` or more.
11. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more.
12. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveRefusedNamesChecks|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the twenty tools, and for the four other tests named. There is no `--- FAIL` line.
13. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`. It calls the real Spansh API. The output has a `--- PASS:` line for `TestLiveShipAndModuleLists`, no `--- FAIL` line and no `--- SKIP` line, and its package line starts with `ok`. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveRefusedNames|TestLiveScenarios|TestLiveFromCurrentSystem)$' -v -args -live -exe=bin/elite-mcp.exe`. It calls the real Spansh API through the built program. The output has a `--- PASS:` line for each of the three tests, for `TestLiveRefusedNames/void_opals`, `/ltd`, `/m_type_star`, `/fsd`, `/two_names` and `/as_typed`, and for a subtest of `TestLiveScenarios` for each scenario that names its systems, and no `--- SKIP` line and no `--- FAIL` line. Record in the results the length of each refusal's text and the number of names it offers, as `TestLiveRefusedNames` prints them. If Spansh cannot be reached, this step could not run; it has not failed. A call that fails once with the words "could not be reached, or is limiting requests" may be run again once.
15. Run `go test ./internal/livecheck -count=1 -run '^(TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations)|TestReplay(StoredModules|Loadout|Materials|Recipes|Rolls))$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the sixteen tests and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. In each line that starts `replay`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record every `live` and `replay` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
20. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
21. Run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `50`. Then run `grep -c "final .s. on a word" docs/features.md`. It prints `0`. Then run `grep -c "UnknownNamesError" CLAUDE.md`, then `grep -c "SharingWords" CLAUDE.md`. Each prints `1` or more. Then run `grep -c "TestLiveLooserNames" CLAUDE.md cmd/elite-mcp/live_test.go`. Every line it prints ends in `:0`.
