# Shared station filters, and two filters of `find_systems`

**Promote:** yes — two tools gain filters a third already has, a fourth gains two, and every sentence it ships is true on `main` with this plan alone. No stored format changes.

## Goal

1. **`find_commodity_markets` and `find_ships_and_modules` take the eight station filters only `find_stations` has today:** `services`, `material_trader`, `technology_broker`, `controlling_faction`, `government`, `station_types`, `prohibited_commodity` and `updated_after`. One definition gives them to the three tools, so names, closed lists, refusals, hints and meaning are the same in each.
2. **`find_systems` takes `government` and `primary_economy`,** each a list meaning any of them.
3. **A test holds one standing rule for the six `find_` tools:** every field of a row has an argument that filters on it, or a reason in `docs/features.md`. A field added later without either fails the test.
4. **Three new questions, M6, P4 and Y14,** put the new filters through the server in process, against recorded answers, and through the built program against the real Spansh.

## Background

- **A question fell between two tools.** "Where can I sell this at a station that also has a raw material trader?" took two searches and a comparison by hand, because the commodity search took no station filter. Spansh answers it in one search.
- **The domain is ready.** `search.StationQuery` has the eight fields, and its `Normalize`, `Service.Stations`, `VerifyStations` and the adapter's `stationSearch` treat them the same whether or not the query also has a market part, ships, modules or `HomeRareGoods`. Built once with all eight and each of those four, the request held all eight each time. What is missing is in `searchtools` alone.
- **Spansh ignores a filter it does not know, with HTTP 200 and no error.** So a filter is only ever sent in a shape seen to work, with every value checked against Spansh's own list first, and every row checked afterwards. That is also why "Spansh cannot filter on it" may rest only on a live search, never on the absence of an error, and why there is no free-form filter.
- **The principle for the texts:** a sentence shared by three tools must be true in all three. The rows of the market and the ship searches show no services, government or controlling faction, and `find_ships_and_modules` has no `include_settlements`.

## Read first

- `CLAUDE.md`, whole, with "When the game updates", steps 4 and 5. The doc comments (`doc.go`) of `search`, `spansh`, `searchtools`, `app` and `scenarios`, word for word.
- `docs/decisions.md`, "2026-12-25 — The plan set from cycle 45: station filters, carrier access, rank rises, statistics and faction reputation": points 1 to 3, "Room", and "What was measured".
- `docs/plans/44-genera-in-find-bodies.md`: how a filter, its recorded answers and its live tests were last added, and how an answer is recorded and trimmed. `git show c7ee77d:docs/plans/39-more-in-find-stations.md`: how `find_stations` got four of the eight filters, and the warning.
- `internal/searchtools`: `shared.go`, `stations.go`, `markets.go`, `ships_modules.go`, `systems.go`, `common.go` (`narrows`, `unmappedWarnings`, `warningWords`, `warningsOf`), `start.go` (`checkedStart`). Tests: `station_filters_test.go`, `unmapped_warnings_test.go`, `stations_test.go` (`TestDescriptionRules`, `TestLargestAnswerFitsBudget`, `notesAtTheBound`), `blind_test_texts_test.go` (`matchedNameProps`), `factions_test.go` (`factionArgs`), `player_system_test.go` (`TestRefusedArgumentsReadNoJournal`), `systems_test.go`.
- `internal/search`: `vocab.go` (`Government`, `AllGovernments`), `types.go` (`SystemQuery`, `SystemInfo`, `Station` with its `Type` beside `StationType`, `UnmappedNote`), `normalize.go` (`SystemQuery.Normalize`, `uniqueInSet`), `verify.go` (`verifySystem`, `VerifyStations`).
- `internal/spansh`: `spansh.go` (`listFields`, `systemSearch`, `stationSearch`, `mapped`, `noteUnmapped`), `vocab.go` (`governmentNames`, `reverse`, `coveredLists`), `filters.go` (`systemFilters`, `anyOf`), `decode.go` (the system row). Tests: `systems_test.go` (`systemCases`), `helpers_test.go`, `vocab_test.go`, `unmapped_test.go`, `live_test.go`.
- `internal/app`: `documents_test.go` (`readDocument`), `helpers_test.go` (`listTools`), `e2e_test.go` (`TestBadArgumentsSendNoRequest`), `golden_test.go`. `internal/scenarios`: `scenarios.go` (M1, P2, Y5), `check.go`, and the sets `testdata/M1`, `P3` and `Y5` with the notes of their `replay.json`.

## Builds on

Written against `feat/searches` at `99db681`, which holds cycles 1 to 44, the open-source release (`cmd/pack`, `docs/tools.md`, the release workflow) and docs. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What was measured

**Spansh,** read-only, public names only, 60 requests between 02:37 and 02:44 UTC on 2026-12-26 (the evening of 2026-12-25 in PST), User-Agent `mcp-research/0.1`. The reference system is Sol throughout. "Honoured" means the count changed and every row read met the filter; "ignored" means the count was the one without the filter, and a made-up value or a value no row holds changed nothing. Nothing below needs to be asked again.

*The two system filters.*

| Fact | Value |
|---|---|
| `GET /api/systems/field_values/government` | 13 values: `Anarchy`, `Communism`, `Confederacy`, `Cooperative`, `Corporate`, `Democracy`, `Dictatorship`, `Feudal`, `None`, `Patronage`, `Prison`, `Prison Colony`, `Theocracy`. The stations' list also has `Engineer`, `Megaconstruction` and `Private Ownership` |
| `GET /api/systems/field_values/primary_economy` | 11 values: `Agriculture`, `Colony`, `Extraction`, `High Tech`, `Industrial`, `Military`, `None`, `Refinery`, `Service`, `Terraforming`, `Tourism` |
| All 287 systems within 30 ly | 278 have a population. 6 have the government `None`, the same 6 the economy `None`, and none of them has a population. 1 more has neither key |
| `"government": {"value": ["Anarchy", "Cooperative"]}`, 30 ly | 34 systems, 1 Anarchy and 33 Cooperative: several values mean any |
| `"government": {"value": ["None"]}` and `"primary_economy": {"value": ["None"]}`, 30 ly | 6 each, so the system with neither key is found by no value |
| Government `Anarchy` with economy `Extraction` or `Refinery`, 60 ly | 6 systems, every one meeting both |

*Station filters joined with an offer.*

| Search | Result |
|---|---|
| Gold, a demand of 1 or more, market data at most 3 days old, service `Universal Cartographics`, material trader `Raw`, 60 ly | 29 stations; each of the 10 read has the service and the trader. Some list a demand of 1, which the tool's default for selling, 2, leaves out |
| Frame Shift Drive 5A, outfitting data at most 30 days old, technology broker `Human`, 60 ly | 25 stations; each of those read has a human broker |
| Stations rare goods come from, market data at most 30 days old, service `Black Market`, 100 ly | 4 stations, each with the service and a rare good of its own |

*Row fields that have no argument.*

| Search | Field | Result |
|---|---|---|
| Stations, 20 ly, 418 without a filter | `allegiance` `["Federation"]` | 240, every row Federation: honoured. `["Independent"]`: 0. A missing allegiance, `"allegiance": {"value": null}`: 166, honoured |
| | `body_name` as one string, `Mercury` | 3, every row on Mercury: honoured. As a list of one name: 0, so the list form is a wrong shape. The station's `body_id64`, a list of numbers, finds the same 3 |
| Market, 50 ly | `buy_price` up to 50,300 on Tritium | 598 of 933, every row within it: honoured. `sell_price` of 50,000 or more on Gold: 1,600 of 1,753: honoured |
| Rare goods with a black market, 100 ly | `buy_price` up to 1,000 on the station's own rare good | 3 of 4: honoured. So are the good's name and its supply in the same entry |
| Ships, 50 ly | `price` up to 50,000,000 on Python | 84 of 451, every row within it: honoured |
| Modules, 50 ly | `price` up to 2,100 on Pulse Laser 1F | 43 of 708, every row within it: honoured |
| | `weapon_mode` `Turret`, and a made-up mode, on Pulse Laser 1F | 708 each, fixed mounts among the rows: ignored |
| | `ship` `Python`, and a made-up ship, on Lightweight Alloy 1I | 1,947 each, as without it: ignored |
| Bodies, 20 ly, 1,315 without a filter | `name` as one string, `Mars` | 1: honoured, but a string finds every body that shares a word of it; a list of names is exact. `type` `["Star"]`: 168, all stars: honoured |
| | `updated_at` in the last day | 641: honoured |
| | `rings` with the name `Saturn A Ring` | 91, with any ring, none of the first six that one: ignored |
| Stars, 20 ly | `spectral_class` `["M5"]` and `luminosity_class` `["VII"]` | 13 and 6, all matching: both honoured |
| Systems, 30 ly, 287 without a filter | `updated_at` in the last day | 241: honoured |
| | A faction's `influence` of 0.7 or more | 3, all matching: honoured. A faction's `government` with its `allegiance` in one entry: 6, each with one faction that has both: honoured |
| | A faction's `active_states` `War` | 287, rows with no such faction among them: ignored |
| | The control progress, reinforcement and undermining, each as a range | 13, 56 and 120 of 275 controlled systems, all matching: honoured |
| | An embedded station's distance from the star with its large pads, in one entry | 153; 20 of 20 rows have one station that meets both: honoured. Its `name`: honoured. All three hold beside a service in the same entry too |
| Systems, unoccupied, 50 ly | `power_conflict_progress` with a range of progress | 176, the same rows as without it: ignored |

**The project, at `99db681`:**

| What | Today |
|---|---|
| Descriptions, in bytes (a test fails at 4,000) | `find_systems` 3,946; `find_commodity_markets` 3,600; `find_stations` 3,429; `find_ships_and_modules` 3,215 |
| Largest answers, in characters (budget 70,000) | `find_systems` 65,845; `find_ships_and_modules` 38,865; `find_stations` 26,092; `find_commodity_markets` 23,098 with `rare_goods` and 12,106 without |
| One warning at its bound, as JSON | 552 to 566 characters in the wording of contract 4 for the two station tools, 602 and 612 for the two new lists of `find_systems` |
| Row fields of the six tools, counted at the ends of the rows' schemas | 125: `find_stations` 17, `find_commodity_markets` 18, `find_ships_and_modules` 21, `find_bodies` 24, `find_stars` 12, `find_systems` 33 |
| Coverage | `search` 99.1%, `spansh` 97.1%, `searchtools` 97.9% |

## What changes

| Path | What |
|---|---|
| `internal/search` | The closed lists of a system's government (13 words) and of an economy (11); two fields of `SystemQuery`, read by `Normalize` and `verifySystem`; the domain's value of a system's government and economy beside the source's own words on `SystemInfo`; `doc.go`. No rule of `StationQuery` changes. Tests |
| `internal/spansh` | The mappings, the two value lists in `listFields`, the two filters, the two covered lists, decoding; `doc.go`. Nothing in how a station search is built. Tests, live tests, recorded answers and golden requests (contract 6) |
| `internal/searchtools` | The shared definition of the eight filters, taken by the three station tools; the two arguments of `find_systems`; the words of the warnings; descriptions and schema texts; `doc.go`. Tests |
| `internal/app` | The test of the standing rule and its table of arguments; `doc.go`; cases of `TestBadArgumentsSendNoRequest`; five golden schemas and three golden answers |
| `internal/scenarios` | M6, P4 and Y14, with a recorded set each; cases of `TestChecks` |
| `docs/features.md` | The new section of contract 5; what it moves out of the table "Left out of the features that are built" |
| `docs/tools.md` | The sections of `find_commodity_markets`, `find_ships_and_modules` and `find_systems` |
| `docs/acceptance-questions.md` | Three rows |
| `CLAUDE.md` | "When the game updates", steps 4 and 5 (contract 7) |

Nothing changes in `match`, `upstream`, `config`, `buildinfo`, `toolkit`, `engineering`, `gamedata`, `commander`, `journal`, `statetools`, `livecheck`, `mcptest`, `spanshtest` or `archtest`. No tool is added, so `tool_list.json` and every count of tools in `README.md` and `docs/tools.md` stand. The server instructions do not change. No row of any tool gains a field.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, Spansh or the SDK behaves otherwise than measured here), build what works, keep the need each contract states, and report in the pull request's description what the plan said, what was built and why. Preference is not a reason. Names this plan does not pin are the implementer's to choose. The names of the tests in "Acceptance criteria" are pinned, because the Validation asks for them.

### Invariants

1. **Invariant:** The three station searches take their station filters from one definition, so a filter added to it appears in all three with the same name, closed list, refusals, hint and schema text. <!-- PROTECTED --> A later plan adds a ninth filter there. Held by `TestSharedStationFilters` and `TestSharedStationFilterTexts/one_text_in_the_three_tools`.
2. **Invariant:** Every sentence a tool shows a model is true in that tool, in every case it covers. <!-- PROTECTED --> The shared texts are where this can fail. Held by `TestSharedStationFilterTexts` and `TestWarningWordsAreTrue`.
3. **Invariant:** No search rule for stations is added or changed: `StationQuery` with a market part, ships, modules or rare goods takes the eight filters as it does today. Held by `TestStationFiltersWithOffers` (`search`), which shows that a row failing any one of the eight is refused beside each kind of offer, and `TestStationFiltersJoinEverySearch` (`spansh`), which shows that the eight are written the same beside each.
4. **Invariant:** Nothing read from the journal goes to Spansh but the name of the player's system and that of the pledged Power, as now. <!-- PROTECTED --> Held by `TestRefusedArgumentsReadNoJournal`, `TestSearchFromThePlayersSystem` and the import check of Validation step 7: every value of the new filters comes from the call.
5. **Invariant:** No personal data enters the repository: no commander name, account id, ship name, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED --> Held by the privacy guard, Validation step 15.
6. **Invariant:** The descriptions of `find_stations`, `find_commodity_markets` and `find_ships_and_modules` are each at most 3,799 bytes when this plan is done, so at least 200 stay free under 4,000 for the next filter. Held by `TestStationDescriptionsKeepRoom`, one subtest for each tool, which logs `description: <N> bytes`. The bound is this plan's, so the test says that a later filter may spend the room.
7. **Invariant:** The largest answer of `find_systems` stays at or under 67,345 characters, 1,500 more than today, measured with a warning of all five lists the largest call can use, each at its bound. Held by `TestLargestAnswerFitsBudget/find_systems` and `TestLargestAnswersHoldTheWarnings`.

### Contracts

**1. The shared definition.** Needed so that there is one place to add a station filter. It lives in `searchtools`, beside what the three tools already share, and carries seven things for each filter, whatever its Go shape:

1. the argument, with its schema text;
2. its closed list, from `search`;
3. its name in a refusal (the map from a query field's Go name to the property);
4. its mapping to `search.StationQuery`;
5. its hint for an empty answer, in the words `find_stations` uses today, given only when the call gave the argument;
6. what a value means where a model must know it, in the argument's schema text: the removed Interstellar Factors, `record_cleaner` and the black markets for `services`, `criminal` for `government`;
7. `updated_after`'s own reading and its two refusals, in today's words.

`station_name` stays `find_stations`' own, and `include_settlements` stays with the two tools that have it. The eight are allowed with `rare_goods`; the arguments `rare_goods` refuses stay the four it refuses now.

The order of refusals: a tool's own question first (`find_commodity_markets`: neither a commodity nor `rare_goods`, or an argument `rare_goods` refuses; `find_ships_and_modules`: neither a ship nor a module), then `updated_after`, then the domain's rules through `checkedStart`. None of them reads a journal file or sends anything.

**2. The shared texts.** Needed by the model. The texts of `material_trader`, `technology_broker`, `controlling_faction`, `government` and `prohibited_commodity` are true in all three tools as they stand and do not change. The texts of `services`, `station_types` and `updated_after` change, and with the first the constant it takes in:

- `services`: `Services the station must offer; it must offer every one. `, then `servicesAfterTheUpdate`, then `blackMarketsAfterTheUpdate`, word for word, without a trailing space. A struct tag takes no constant, so a test holds the tag to the two constants.
- `blackMarketsAfterTheUpdate` ends today with "so a row last updated before that day can list black_market for a station that no longer has one", which is false where a row lists no services. Its end becomes: `so a station whose record Spansh last updated before that day can be listed with black_market though it no longer has one. ` `find_stations`' description keeps the constant in its place, so both texts have one source.
- `station_types`, whose end names a switch `find_ships_and_modules` lacks. Its last sentence becomes: `Fleet carriers and on-foot settlements are no types here: include_fleet_carriers adds carriers to the types given, and include_settlements, in the tools that have it, adds settlements.`
- `updated_after`, after its first sentence, gains: `It is the time of the station's whole record, which a row of find_stations gives as updated_at; the age of its market, shipyard or outfitting data is max_age_days', in the tools that have it.`

The descriptions of `find_commodity_markets` and `find_ships_and_modules` each gain one shared sentence, written once, directly before the one that says fleet carriers are left out (`TestRareGoodsTexts` holds what stands before that in the market search): `The station filters, such as services, government and material_trader, must hold together with the rest; no row here shows those three, and find_stations with station_name does. ` (178 bytes, which leaves `find_commodity_markets` at 3,778.) Nothing else in the two descriptions changes.

**3. The two filters of `find_systems`.** Needed by the model.

1. *Closed lists,* in `search`, each through a function that returns a new slice, as every closed set there. Governments of a system: `communism`, `confederacy`, `cooperative`, `corporate`, `criminal`, `democracy`, `dictatorship`, `feudal`, `none`, `patronage`, `prison`, `prison_colony`, `theocracy`. Economies: `agriculture`, `colony`, `extraction`, `high_tech`, `industrial`, `military`, `none`, `refinery`, `service`, `terraforming`, `tourism`. Every word of the first list is a word of `AllGovernments` and maps to the same Spansh string there and here, so `criminal` asks for `Anarchy`; a test holds the two together. `engineer`, `megaconstruction` and `private_ownership`, governments of stations alone, are refused.
2. *Query fields,* whose refusals name `government` and `primary_economy`. A repeated word is dropped; a word outside the list is `ProblemNotInSet`; several mean any; the two hold together with every other property.
3. *Requests:* `"government": {"value": [...]}` and `"primary_economy": {"value": [...]}`, written only when asked, each value first checked against Spansh's list, a missing one stopping the search as other mapped values do.
4. *Rows* keep Spansh's own words, mapped or not. `SystemInfo` also holds the domain's value of each, empty for a word the mapping lacks, and verification compares that value with the query, as `Station` holds `Type` beside `StationType`. A row with no value, or with one the mapping lacks, fails verification when the search filtered on it.
5. *Schema texts of the arguments:*
   - `government`: `Governments; the system must have one of them. Each is Spansh's name for the government in lower case with _ for a space, but criminal, which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. anarchy is no government here: it is a level of security, that of a system with no police. none is Spansh's None, seen on systems with no population; a system for which Spansh gives no government is found by no value here. A row shows Spansh's own word, such as Anarchy.`
   - `primary_economy`: `Primary economies; the system must have one of them. Each is Spansh's name for the economy in lower case with _ for a space, for example high_tech for High Tech. none is Spansh's None, seen on systems with no population; a system for which Spansh gives no primary economy is found by no value here. A row shows Spansh's own word.`
   - The row's `government` becomes: `Spansh's own name for the system's government, so Anarchy for the input's criminal. Absent when Spansh gives none.`
6. *Hints* of an empty answer, when the call names some values and not all: `allow more governments or leave government out` and `allow more primary_economy values or leave it out`.
7. *The description.* First the sentence `None is a state too: asking for it finds systems with a faction in no state. ` (77 bytes) leaves it and is added, word for word, to the end of the schema text of `faction_states`. Only then: in the opening list, `systems of a given allegiance and security level` becomes `systems of a given allegiance, security level, government or primary economy`; and in the sentence on the reference system's own row, `its security level, allegiance, population and Powerplay` becomes `its security level, allegiance, government, primary economy, population and Powerplay`. That gives 3,926 bytes; it must not end above the 3,946 of today. No other sentence leaves it.

**4. The warning of values the server does not map.** Needed by the model, and by the user it tells. The covered lists become nine: the systems' `government` and `primary_economy` join the seven, their notes after the Powerplay state's, under the two new query fields. The market and the ship search give warnings for `government`, `material_trader` and `technology_broker`, in both answers of `find_commodity_markets`. The words after "are not found by `<argument>`" depend on what the tool's rows show, and are the only part of the template that varies:

| Tool and argument | After "are not found by `<argument>`" |
|---|---|
| `find_stations`, `find_bodies`, and `find_systems`' `allegiance`, `security`, `power_state` and `pledge_role`: a row shows no such value | `, and show no <property>` as today, word for word |
| `find_systems`' `government` and `primary_economy`: a row shows Spansh's word, mapped or not | `, and a row shows such a value in Spansh's own word` |
| `find_commodity_markets` and `find_ships_and_modules`: a row never has the property | nothing |

The one schema text of `warnings`, in five tools now, loses its words "and shows no value for it": `Present only when Spansh's list for a filter this search used holds a value this server does not map. Each warning names the list and the values, says that what has such a value is not found by that filter, and that the server needs an update to read such a value.` A note for a field a tool does not map stays an error, so the shared definition's map of query fields must reach the warnings of all three tools.

**5. The standing rule and its test.** Needed by the owner's rule, and by every later plan that adds a row field: it must add an entry.

1. *What is checked.* `TestRowFieldsHaveFilters`, in `internal/app`, the one package that builds the whole server and already holds documents to it. It reads the listed schemas of the six tools (`find_stations`, `find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_stars`, `find_systems`), takes every property at the ends of the row's schema, whatever its depth, and names it by its path below the row, with dots: `modules.price_cr`, `rings.hotspots.count`. An object or a list of objects is not an end: its own properties are.
2. *Two places, one entry each.* A field an argument filters on is in a table in the test: tool, field, argument. Every other field is in `docs/features.md`, in the section below, which is the one place its reason stands; the test reads the section through `readDocument` and holds no reason of its own.
3. *It fails* on a field with no entry, on a field with two (in the table and the document, or twice in one), on an entry whose field no row has, on an entry whose argument the tool's input does not have, and on a reason that is empty or starts with none of the three openings. The check is a function over plain values, so that made-up schemas show each failure in a subtest.
4. *The section of `docs/features.md`,* after "Left out of the features that are built", under the heading `## Row fields no argument filters on`: a sentence or two on the rule and the three openings, then this table. A row stands for each of its tools with each of its fields.

   | Tools | Row fields | Why |
   |---|---|---|
   | `find_ships_and_modules` | `modules.ship`, `modules.mount` | Spansh cannot: a search that names a ship or a mount beside the module gives the same answer as one that does not. |
   | `find_bodies` | `rings.name` | Spansh cannot: a search by a ring's name gives bodies with any ring. |
   | `find_systems` | `factions.active_states` | Spansh cannot: a search by an active state gives the same answer as one without. `faction_states` matches a faction's main state. |
   | `find_systems` | `conflict_progress.percent` | Spansh cannot: a search by conflict progress gives the same answer as one without. |
   | `find_commodity_markets`, `find_ships_and_modules` | `name` | Not built yet: Spansh can filter on it. `find_stations` finds a station by its name, and `station_market` gives a named station's market. |
   | `find_commodity_markets` | `price_cr`, `home_rare_goods.price_cr` | Not built yet: Spansh can filter on a price. A search for one commodity gives the best price first unless `sort_by` is `distance`. |
   | `find_commodity_markets` | `home_rare_goods.commodity`, `home_rare_goods.supply` | Not built yet: Spansh can filter on both. A rare good named in `commodity` is found where it is sold, with its home station marked; what the supply of a rare good means is not known. |
   | `find_ships_and_modules` | `ships.price_cr`, `modules.price_cr` | Not built yet: Spansh can filter on both. Each row gives the price. |
   | `find_stations` | `allegiance` | Not built yet: Spansh can filter on it. It leaves the allegiance out for nearly every station of an independent faction, and can search for the stations that have none. |
   | `find_stations` | `body` | Not built yet: Spansh can filter on the body. A search inside one system with `location` set to `planetary` gives each station's body where Spansh names it. |
   | `find_bodies`, `find_stars` | `name` | Not built yet: Spansh can filter on a name. A search inside one system gives its bodies or stars by name. |
   | `find_bodies` | `type` | Not built yet: Spansh can filter on it. `subtypes` names the kind of body more closely, and `find_stars` searches stars. |
   | `find_stars` | `spectral_class`, `luminosity_class` | Not built yet: Spansh can filter on both. `kinds` chooses stars more broadly. |
   | `find_bodies`, `find_stars` | `updated_at`, `age_days` | Not built yet: Spansh can filter on the time of a record. Each row gives it. |
   | `find_systems` | `updated_at`, `age_hours` | Not built yet: Spansh can filter on the time of a record. Each row gives it. |
   | `find_systems` | `factions.influence_percent`, `factions.government`, `factions.allegiance` | Not built yet: Spansh can filter on each. `system_factions` gives them for every faction of one system. |
   | `find_systems` | `power_control_percent`, `power_reinforcement`, `power_undermining` | Not built yet: Spansh can filter on all three. Each row gives them. |
   | `find_systems` | `matching_station.name`, `matching_station.arrival_ls`, `matching_station.largest_pad` | Not built yet: Spansh can filter on each, for the one station that also offers `station_service`. `find_stations` inside one system gives all three. |
   | `find_commodity_markets` | `home_rare_goods_omitted` | The server's own: a count of what the row leaves out. |
   | `find_ships_and_modules` | `modules_omitted` | The server's own: a count of what the row leaves out. |
   | `find_bodies` | `rings_omitted` | The server's own: a count of what the row leaves out. |
   | `find_systems` | `factions_omitted`, `powers_omitted`, `conflict_progress_omitted` | The server's own: a count of what the row leaves out. |

5. *The arguments,* for the test's table:

   | Tool | Field: argument |
   |---|---|
   | The three station tools | `system`: `reference_system_only`; `type`: `station_types`; `kind`: `include_fleet_carriers`; `distance_ly`: `max_distance_ly`; `arrival_ls`: `max_arrival_ls`; `largest_pad`: `large_pad_only`; `planetary`: `location` |
   | `find_stations` | `name`: `station_name`; `updated_at` and `age_hours`: `updated_after`; `services`, `material_trader`, `technology_broker`, `government` and `controlling_faction`: the argument of the same name |
   | `find_commodity_markets` | `quantity`: `min_quantity`; `rare_good` and `home_station`: `rare_goods`; `market_updated_at` and `market_age_hours`: `max_age_days` |
   | `find_ships_and_modules` | `ships.name`: `ships`; `modules.name`, `modules.class` and `modules.rating`: `modules`; `shipyard_updated_at`, `shipyard_age_days`, `outfitting_updated_at` and `outfitting_age_days`: `max_age_days` |
   | `find_bodies` | `system`: `reference_system_only`; `subtype`: `subtypes`; `distance_ly`: `max_distance_ly`; `arrival_ls`: `max_arrival_ls`; `gravity_g`: `max_gravity_g`; `atmosphere`: `atmospheres`; `materials.name` and `materials.percent`: `materials`; `signals.kind` and `signals.count`: `signals`; `rings.type`: `ring_types`; `rings.hotspots.mineral` and `rings.hotspots.count`: `ring_hotspots`; `landable`, `volcanism`, `genera`, `system_power_state` and `system_controlling_power`: the argument of the same name |
   | `find_stars` | `system`: `reference_system_only`; `kind`, `subtype` and `scoopable`: `kinds`; `main_star`: `main_star_only`; `distance_ly`: `max_distance_ly`; `arrival_ls`: `max_arrival_ls` |
   | `find_systems` | `name`: `reference_system_only`; `distance_ly`: `max_distance_ly`; `population`: `min_population`; `factions.name`: `factions_present`; `factions.state`: `faction_states`; `factions.controls_system`: `controlling_faction`; `conflict_progress.power`: `powers`; `matching_stations`: `station_service`; `allegiance`, `security`, `government`, `primary_economy`, `controlling_faction`, `controlling_power`, `powers`, `power_state` and `pledge_role`: the argument of the same name |

6. *What moves.* A reason stands in one place, so the first table of `docs/features.md` loses the ones the new section holds: "a filter by allegiance, " in the row on stations by government, and "and a sort or a range filter on the control figures, which nothing asked for without a threshold" in the row on Powerplay becomes "and a sort on the control figures, which nothing asked for". Its other words stand.

**6. Recorded answers.** Needed by the replay tests, which pin the request shapes. Each is recorded by the implementer during the cycle ("Traps" says how) and named in its manifest's note with when it was recorded and what was cut or edited.

1. The adapter's set, `internal/spansh/testdata/replay`, gains exactly six files, with routes for the first four in `replay.json`, the only file of the set that changes:
   - `responses/system_field_values/government.json` and `responses/system_field_values/primary_economy.json`, whole;
   - `requests/systems/criminal_extraction_or_refinery.json` and `responses/system_search/criminal_extraction_or_refinery.json`: from Sol, within 60 ly, government `criminal`, economies `extraction` and `refinery`, a page of 3. It joins the end of `systemCases` as `CriminalExtractionOrRefinery`, so the golden, the decoding and the live test run it;
   - `responses/system_field_values/government_without_anarchy.json` and `responses/system_field_values/primary_economy_without_refinery.json`, the two lists with one value removed by hand, for the test of a missing value. `spanshtest` refuses two routes for one request, so their tests serve them, as `security_without_high.json` is served.
2. The scenarios' sets, `internal/scenarios/testdata/M6`, `P4` and `Y14`, each a `replay.json` with its golden request and answers: for M6 the lists of commodities, services, material traders and station types; for P4 those of modules, technology brokers and station types; for Y14 the systems' two new lists; and for each the lookup of Sol and the search. They are trimmed by the rules the notes of M1's, P3's and Y5's sets give.

**7. The scenarios, docs and `CLAUDE.md`.**

1. Needed by the in-process, golden and live tests, which all run the scenarios. Each starts from Sol and wants rows, and its `Check` asserts of every row what the row shows. The rows of M6 and P4 show none of the shared filters, so the golden request and verification hold those.

   | Id | Question | Call | Check |
   |---|---|---|---|
   | M6 | Where within 60 ly of Sol can I sell Gold at a station that also has Universal Cartographics and a raw material trader? | `find_commodity_markets`: `commodity` Gold, `intent` sell, `max_distance_ly` 60, `services` `["universal_cartographics"]`, `material_trader` `["raw"]` | the commodity is Gold; prices never rise; at most 60 ly; a demand of 2 or more; market data at most 72 hours old; a station |
   | P4 | Which stations within 60 ly of Sol sell a 5A frame shift drive and have a human technology broker? | `find_ships_and_modules`: Frame Shift Drive, class 5, rating A, `max_distance_ly` 60, `technology_broker` `["human"]` | in order of distance; at most 60 ly; the 5A drive among the modules; outfitting data at most 30 days old |
   | Y14 | Which systems within 60 ly of Sol have a criminal government and an extraction or refinery economy? | `find_systems`: `max_distance_ly` 60, `government` `["criminal"]`, `primary_economy` `["extraction", "refinery"]` | in order of distance; at most 60 ly; `government` is Anarchy; `primary_economy` is Extraction or Refinery |

   No check asserts that `warnings` is absent: a correct answer holds one on a day Spansh's list gains a value.
2. `docs/tools.md`: the entries of the market and the ship search say that they take the same station filters as `find_stations`, naming the eight, and that a row does not show them; the entry of `find_systems` names `government` and `primary_economy`.
3. `CLAUDE.md`, step 4: the sentence on `criminalGovernmentSentence` names the texts it now concerns, the schema text of `government` in the three station searches and that in `find_systems`; the words on `servicesAfterTheUpdate` and `blackMarketsAfterTheUpdate` say that the schema text of `services` in the three station searches holds them too. Step 5: "the seven lists the warning covers" becomes "the nine lists the warning covers", and its enumeration gains a system search's government and primary economy; `TestLiveSystemLists` also holds the mapped names of the two lists. No package's rules go into `CLAUDE.md`.
4. The doc comments: `search` (the two closed lists, that a system's government is a list of its own, the domain's value beside the source's word, the covered filters), where "a system's or a faction's government stays the source's own text" is no longer whole, nor is "shows no value for it" of a covered filter, there and in the comments of `UnmappedNote` and of `spansh`'s `coveredList`; `spansh` (the two mappings, lists and filters, `coveredLists`); `searchtools` (the shared definition and the seven things it carries, `updated_after` in three tools, the warning's words by tool, the five tools that warn), where the section on the four filters "in find_stations" and the one on warnings are rewritten and name `TestSharedStationFilters`; `app` (`TestRowFieldsHaveFilters`, and that the reasons stand in `docs/features.md`).

**8. Live tests.** Needed to show the shapes hold against the real Spansh. `TestLiveSystemLists` checks every mapped name of the two lists; `TestLiveSystemSearches` runs the new case; `TestLiveCoveredLists` logs nine lists; `TestLiveRareGoods` gains `RareGoodsWithABlackMarket`, the stations within 100 ly of Sol that rare goods come from and that have a black market, which must pass verification, each row listing a rare good, and which logs and does not fail when there is no row. M6 is the live search that joins a commodity with a service. The opening comment of `live_test.go` gives the new number of calls.

## Traps

- **No test, rule or step is weakened to get a pass.** A failure caused by something outside the repo, such as Spansh answering otherwise, is reported with what was sent and what came back, and not worked around.
- **A `guard:` line with `hits` above 0 stops the work for the owner.** No agent edits, deletes or rewrites anything to clear it.
- **No personal data** in code, fixtures, docs, commit messages or pull request text. Fixtures are built by hand or recorded for public names. Nothing from any journal folder is sent anywhere to make a recording, and every recorded search names Sol.
- **A wrong tool description is a defect, not a nit.** Every sentence a model reads must be true of what was built, in every case.
- **`elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's** and may be running. Never stop them and never build to the path of either. A build to run is `bin/elite-mcp-dev.exe`.
- **Recording needs the network;** without it, report blocked. The body is the one the program builds, sent as it is: `curl -sS -A "elite-mcp/dev" -H "Content-Type: application/json" --data-binary @<body file> https://spansh.co.uk/api/systems/search` (or `/api/stations/search`), and a list with `curl -sS -A "elite-mcp/dev" https://spansh.co.uk/api/systems/field_values/government`, at least two seconds apart, stopping for good on a 429. A raw answer is large and stays outside the repository until it is trimmed.
- **Players name stations and colonised systems.** In a recorded row, a station name that is not plainly the game's own is replaced with a made-up one that starts with `Example`, and the manifest's note says so. A system row's embedded stations are cut, or renamed the same way (`TestRecordedSystemRowsNameNoPlayersStation`).
- **Record the two lists first.** Every test that uses `seededClient` fails until each entry of `listFields` has its recorded list.
- **The adapter's `systemCases` and `stationCases` are read by position.** Add new cases at the end.
- **`fieldGovernment` already names the stations' list.** The systems' list is another one, at another path, with other values. The stations' 16-word enum on `find_systems` would offer three words that stop the search.
- **A test of a warning edits a list in memory or serves an edited file.** A made-up value starts with `Made Up`.
- **Tests that change on purpose:** `TestFindStationsNewTexts` and `TestBlackMarketTextAfterTheUpdate` (the end of the black market sentence, two argument texts); `TestUnmappedWarnings` (the schema text, and its part that says the other station tools have no `warnings`); `TestSchemaComesFromDomain` (the property counts and wanted properties of three tools); `TestFindSystemsAcceptsNone/description` (the sentence is now in the schema text of `faction_states`); `testSystemsDescriptionRules` and `findSystemsFactionSentences` (the opening list), and `TestFindSystemsDescriptionExplainsOneSystem` (the reference system's own row); `TestCoveredLists`; `matchedNameProps` and `factionArgs`, which gain `prohibited_commodity` and `controlling_faction` of the two tools; `largestSystemsAnswer` and the largest answers of the market and ship tools, which gain their warnings. In `TestBadArgumentsSendNoRequest`, `market_services` and `ships_services` assert today that `services` is unknown to the two tools: replace them with `station_name`, which stays unknown there.
- **Tests that must pass unchanged:** `TestUnmappedValueWarningEndToEnd`; `TestOnlyFindStationsNamesWhatControls`; `TestRareGoodsTexts`; every existing scenario and its golden answer; every existing golden request.
- **`find_systems`' `government` beside `security`.** `anarchy` is a security level and `criminal` a government that Spansh calls Anarchy, as in `find_stations`. This is deliberate; do not add `anarchy` as a second word for the government.
- **The new filters are not limited to the values a system near Sol has.** `prison` has 49 systems in Spansh's whole list. A value Spansh drops from its list later stops a search for it with an error that says the server needs an update, as every mapped value does.

## Out of scope

- **A filter on who may dock at a fleet carrier.** A later plan adds it to the shared definition.
- **A free-form filter** of field, operator and value: Spansh ignores what it does not know, so a wrong one would give wrong rows.
- **The shared filters on `station_market`,** which looks up one named station, and the standing rule for it and for `system_factions`, which look up one named place.
- **An argument for any field in the section of contract 5,** also where Spansh can filter on it. The owner wants those, and a later plan adds them; until then each keeps its reason, which starts "Not built yet".
- **Showing the shared fields on the rows of the market and ship searches.** It would add to every row what `find_stations` gives for one station.
- **A secondary economy,** which no row shows.
- **The server instructions,** whose overview by area still holds.
- **The record of the run:** `docs/status.md`, `docs/decisions.md`, `docs/feature-requests.md`, `docs/plans/` and `docs/research/` are written by the session after the run, not by the cycle.

## Acceptance criteria

| # | Criterion | Proved by |
|---|---|---|
| 1 | Each of the eight filters works alike in each of the three tools: the query it makes, its closed list, its name in a refusal, its hint. | `TestSharedStationFilters/<filter>/<tool>` (`searchtools`, new, 24 subtests from one table) |
| 2 | The shared texts are one text and true in the three tools. | `TestSharedStationFilterTexts` (new), subtests `one_text_in_the_three_tools`, `services_holds_what_the_update_changed`, `station_types_names_a_switch_only_where_it_is`, `updated_after_is_the_records_time`, `rows_do_not_show_them` |
| 3 | A refused `updated_after` reads no journal file and sends nothing in the two tools. | `TestRefusedArgumentsReadNoJournal`, new cases `a_market_updated_after_in_the_future`, `a_market_updated_after_that_is_no_time`, `a_ship_updated_after_in_the_future`, `a_ship_updated_after_that_is_no_time` |
| 4 | Each warning is true of its tool's rows. | `TestWarningWordsAreTrue/<tool>/<argument>` (new): for every covered filter of the five tools, 16 in all, the whole warning against contract 4, and its words against what the tool's rows show of a made-up value |
| 5 | Each station search keeps 200 bytes free. | `TestStationDescriptionsKeepRoom/<tool>` (new) |
| 6 | No station rule changed, and the eight join every kind of offer. | `TestStationFiltersWithOffers` (`search`, new) and `TestStationFiltersJoinEverySearch` (`spansh`, new), each with subtests `market`, `rare_goods`, `ships`, `modules` |
| 7 | The two system filters are closed lists of 13 and 11 words, read, refused and verified as contract 3 says. | `TestClosedSetsAreStable/SystemGovernment` and `/Economy`; `TestSystemGovernmentAndEconomy` (`search`, new), subtests `repeats_are_dropped`, `a_station_only_government_is_refused`, `an_unknown_economy_is_refused`, `any_of_them_passes`, `another_government_fails`, `another_economy_fails`, `a_row_with_none_given_fails` |
| 8 | They are mapped, sent, decoded and noted. | `TestEveryDomainValueIsMapped/SystemGovernment` and `/Economy`, `TestSystemFilterBuilders/Governments` and `/PrimaryEconomies`, `TestSystemRequestsMatchGolden/CriminalExtractionOrRefinery`, `TestDecodeSystemValueLists/government` and `/primary_economy`, `TestMissingSystemMappedValueStopsSearch/Government` and `/PrimaryEconomy`, `TestUnmappedValuesAreNoted/system_government_edited` and `/primary_economy_edited`; `TestSystemGovernmentAndEconomyRows` (new), subtests `the_words_are_the_stations_words`, `a_word_the_mapping_lacks_is_kept_as_written`, `an_ignored_filter_is_caught` (all `spansh`) |
| 9 | `find_systems` takes them, says what they mean, and stays within its room. | `TestFindSystemsGovernmentAndEconomy` (`searchtools`, new), subtests `query`, `closed_lists`, `texts`, `hints`, `rows_keep_spanshs_words`, `description`; `TestDescriptionRules/find_systems`; `TestLargestAnswerFitsBudget/find_systems` |
| 10 | Every row field of the six tools has one entry, and the check can fail. | `TestRowFieldsHaveFilters` (`app`, new), a subtest for each tool, and `a_field_with_no_entry_fails`, `a_field_with_two_entries_fails`, `an_entry_with_no_field_fails`, `an_argument_the_tool_lacks_fails`, `a_reason_with_no_opening_fails` |
| 11 | Bad arguments send no request. | `TestBadArgumentsSendNoRequest`, on both protocol paths, new cases `market_station_name`, `market_government_anarchy`, `market_updated_after_in_the_future`, `ships_station_name`, `ships_government_anarchy`, `ships_updated_after_that_is_no_time`, `systems_government_anarchy`, `systems_government_engineer`, `systems_unknown_primary_economy` |
| 12 | M6, P4 and Y14 pass in process on both paths, and their checks fail on a wrong answer. | `TestScenarios`, `TestChecks`, `TestEveryQuestionHasAScenario`, `TestEveryScenarioHasItsData` |
| 13 | Live, the lists hold the mapped names, the new searches pass verification, and the three questions pass through the built program. | Validation steps 16 and 17 |
| 14 | The docs say what is built. | Validation step 19 |

## Suggested split

B and C both change `internal/searchtools`; C needs A's names and B's words of the warnings. D needs all three.

| Part | Files | Done when | Model |
|---|---|---|---|
| A. The two system filters in the domain and the adapter | `internal/search`, `internal/spansh` with its recorded files, their `doc.go` | Criteria 6 to 8, and the live tests of contract 8 written | Opus: it decides what a row with an unknown word means to verification, and records and trims answers by hand; it needs the network |
| B. The shared definition and the warnings | `internal/searchtools`, but `systems.go`'s own arguments | Criteria 1 to 5, and the largest answers of the three station tools | Opus: every text is read by a model and must be true in three tools |
| C. `find_systems` | `internal/searchtools/systems.go`, its tests, `doc.go` | Criterion 9 | Opus: it cuts and adds words of a description with little room |
| D. The standing rule, the scenarios and the docs | `internal/app`, `internal/scenarios`, `docs/`, `CLAUDE.md` | Criteria 10 to 12 and 14 | Opus: the test decides what counts as a row field, and `CLAUDE.md` and the questions are read by models; it needs the network to record three sets |

## Manual checks after the run

- Read the section "Row fields no argument filters on" of `docs/features.md`. With this change alone, each field that Spansh can filter on says "Not built yet" there: the filters the owner has asked for that this change does not add. Say so if a field of a row you use is missing from it and has no filter either.
- With the new build in the Claude app, ask where to sell a commodity near Sol at a station that also has a raw material trader. The answer should come from one search, and say nothing of a station's government or services that the row did not show.

The pull request's description must carry all of this section.

## Before running the validation

- Run every command from the root of this cycle's worktree, in Git Bash, never PowerShell or cmd, with paths written `C:/...`.
- `go build`, `go test` and fuzzing run in the foreground with the Bash tool's timeout at 600000 ms, never in the background, and never with `-race`: this PC has no C compiler.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's own programs and may be running. No step stops, builds or looks for either. The build to test is `bin/elite-mcp-dev.exe`.
- Commands that write the same file under `bin/`, and commands that call the live Spansh, never run at the same time.
- Steps 13, 14 and 15 read the real journal folder of this PC, read-only. Steps 16 and 17 use the network.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/match internal/upstream internal/config internal/buildinfo internal/toolkit internal/engineering internal/gamedata internal/commander internal/journal internal/statetools internal/livecheck internal/mcptest internal/spansh/spanshtest internal/archtest/rules_test.go`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/spansh/testdata/replay/requests internal/spansh/testdata/replay/responses`. It prints exactly six lines, each starting with `A`: `requests/systems/criminal_extraction_or_refinery.json`, `responses/system_search/criminal_extraction_or_refinery.json`, and in `responses/system_field_values/` the files `government.json`, `government_without_anarchy.json`, `primary_economy.json` and `primary_economy_without_refinery.json`. Then run `git diff --name-status origin/feat/searches -- internal/scenarios/testdata internal/app/testdata/replay`. Every line starts with `A` and names a path under `internal/scenarios/testdata/M6/`, `/P4/` or `/Y14/`; among them are the `replay.json` of each of the three, `M6/requests/stations.json`, `P4/requests/stations.json` and `Y14/requests/systems.json`. No recorded file that existed changed.
7. Run `grep -rln "elite-mcp/internal/commander\|elite-mcp/internal/statetools\|elite-mcp/internal/journal\|elite-mcp/internal/gamedata" internal/search internal/spansh internal/searchtools`. It prints nothing (`grep` exits 1 then, which is expected): nothing of the player's state can reach a search but what `app` hands it.
8. Foreground, timeout 600000 ms. Run `go test ./internal/search -count=1 -v -run '^(TestClosedSetsAreStable|TestSystemGovernmentAndEconomy|TestStationFiltersWithOffers|TestAllGovernments|TestStationQueryNewFilters|TestVerifyNewStationFilters|TestNormalizeSystemDefaults|TestNormalizeSystemRejects|TestVerifySystemsAccepts|TestVerifySystemsRejects|TestServiceSystemsSteps|TestUnmappedNotes)$'`. The output has a `--- PASS:` line for each of the twelve tests; for `TestClosedSetsAreStable/SystemGovernment` and `/Economy`; for `TestStationFiltersWithOffers/market`, `/rare_goods`, `/ships` and `/modules`; and for `TestSystemGovernmentAndEconomy/repeats_are_dropped`, `/a_station_only_government_is_refused`, `/an_unknown_economy_is_refused`, `/any_of_them_passes`, `/another_government_fails`, `/another_economy_fails` and `/a_row_with_none_given_fails`. It has no `--- FAIL` line.
9. Foreground, timeout 600000 ms for each command; no network. Run `go test ./internal/spansh -count=1 -v -run '^(TestEveryDomainValueIsMapped|TestSystemFilterBuilders|TestSystemRequestsMatchGolden|TestDecodeSystemValueLists|TestDecodeSystems|TestMissingSystemMappedValueStopsSearch|TestIgnoredSystemFilterIsCaught|TestSystemGovernmentAndEconomyRows|TestStationFiltersJoinEverySearch|TestCoveredLists|TestUnmappedValuesAreNoted|TestFuzzSeedsComeFromFixtures|TestRecordedSystemRowsNameNoPlayersStation)$'`. The output has a `--- PASS:` line for each of the thirteen tests; for every subtest named in criterion 8; and for `TestStationFiltersJoinEverySearch/market`, `/rare_goods`, `/ships` and `/modules`. It has no `--- FAIL` line. Then run `grep -l '"primary_economy": {' internal/spansh/testdata/replay/requests/systems/*.json`. It prints exactly `internal/spansh/testdata/replay/requests/systems/criminal_extraction_or_refinery.json`. Then run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeSystems$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:` and a line `PASS`, ends with a line starting `ok`, and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
10. Foreground, timeout 600000 ms. Run `go test ./internal/searchtools -count=1 -v -run '^(TestSharedStationFilters|TestSharedStationFilterTexts|TestWarningWordsAreTrue|TestStationDescriptionsKeepRoom|TestFindSystemsGovernmentAndEconomy|TestRefusedArgumentsReadNoJournal|TestSearchFromThePlayersSystem|TestUnmappedWarnings|TestLargestAnswersHoldTheWarnings|TestLargestAnswerFitsBudget|TestDescriptionRules|TestSchemaComesFromDomain|TestFindStationsNewTexts|TestFindStationsUpdatedAfter|TestFindSystemsAcceptsNone|TestSearchTextsSayHowANameIsRead|TestFactionNameTexts|TestOnlyFindStationsNamesWhatControls|TestRareGoodsTexts|TestSystemTextsAfterTheUpdate)$'`. The output has a `--- PASS:` line for each of the twenty tests and no `--- FAIL` line. It has one for `TestSharedStationFilters/<filter>/<tool>` for each of `services`, `material_trader`, `technology_broker`, `controlling_faction`, `government`, `station_types`, `prohibited_commodity` and `updated_after` with each of `find_stations`, `find_commodity_markets` and `find_ships_and_modules`, 24 in all; for each of the five subtests of `TestSharedStationFilterTexts` and the six of `TestFindSystemsGovernmentAndEconomy` named in criteria 2 and 9; for the four new cases of criterion 3, each under `/naming_no_system` and `/naming_a_system`; and for `TestWarningWordsAreTrue` with `find_stations/`, `find_commodity_markets/` and `find_ships_and_modules/` each followed by `government`, `material_trader` and `technology_broker`, with `find_systems/` followed by `allegiance`, `security`, `power_state`, `pledge_role`, `government` and `primary_economy`, and with `find_bodies/system_power_state`, 16 in all.
11. In the output of step 10 (run it again if it was not kept), read these figures and record them in the results. After `=== RUN   TestStationDescriptionsKeepRoom/<tool>`, a line that holds `description: <N> bytes` for each of the three station tools, with N at most 3799; N is above 3600 for `find_commodity_markets` and above 3215 for `find_ships_and_modules`, which is what they were before this plan. After `=== RUN   TestDescriptionRules/find_systems`, `description: <N> bytes` with N at most 3946. After `=== RUN   TestLargestAnswerFitsBudget/<name>`, `largest answer: <N> characters of a budget of 70000`: for `find_systems` N from 66500 to 67345, for `find_commodity_markets` 13000 or more, for `find_commodity_markets_rare_goods` 24000 or more, and for `find_ships_and_modules` 40000 or more. Before this plan the four were 65845, 12106, 23098 and 38865, so each fails without its warnings.
12. Foreground, timeout 600000 ms for each command; the commands of this step do not depend on each other and may run at the same time in one tool call. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestRowFieldsHaveFilters|TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestToolsDocumentCoversEveryTool|TestBadArgumentsSendNoRequest|TestUnmappedValueWarningEndToEnd|TestInstructionsRules|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestChecks|TestAllIsComplete|TestEveryScenarioHasItsData)$'`. The output has a `--- PASS:` line for each of the thirteen tests; for `TestRowFieldsHaveFilters/find_stations`, `/find_commodity_markets`, `/find_ships_and_modules`, `/find_bodies`, `/find_stars`, `/find_systems`, `/a_field_with_no_entry_fails`, `/a_field_with_two_entries_fails`, `/an_entry_with_no_field_fails`, `/an_argument_the_tool_lacks_fails` and `/a_reason_with_no_opening_fails`; for each case of criterion 11 under both `TestBadArgumentsSendNoRequest/newest` and `/older`; for `TestScenarios/M6`, `/P4` and `/Y14`, each with `/newest` and `/older`; and for `TestChecks/M6/right`, `/P4/right` and `/Y14/right`, each with at least three more subtests under its id. It has no `--- FAIL` line. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios internal/app/testdata/schemas internal/app/testdata/tool_list.json`. It prints exactly eight lines: three starting with `A`, for `scenarios/M6.json`, `scenarios/P4.json` and `scenarios/Y14.json`, and five starting with `M`, for `schemas/find_bodies.json`, `schemas/find_commodity_markets.json`, `schemas/find_ships_and_modules.json`, `schemas/find_stations.json` and `schemas/find_systems.json`. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Run `go test -cover ./internal/search ./internal/spansh ./internal/searchtools`. Each of the three lines reports coverage of 95.0% of statements or more.
13. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these four, which do not depend on each other and may run at the same time in one tool call: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe`; the same with `'^TestProcess$/^older$'`; the same with `'^(TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder|TestSearchLiveTestLeavesStateScenariosOut)$'`; and `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe`. The first two have a `--- PASS:` line for `TestProcess/newest` and `TestProcess/older` and for every subtest under each, among them `find_bodies_answers`; the third for each of its four tests; the fourth, which reads the real journal folder through the built program, for `TestLiveState` and every state scenario under it. None has a `--- FAIL` line, and the fourth has no `--- SKIP` line. If its output has the words `journal folder not found`, the fourth could not run; it has not failed.
14. Foreground, timeout 600000 ms for each command. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, `TestGuard` apart, which is step 15; each reads the real journal folder. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line. If a test says the journal folder was not found, this step could not run; it has not failed.
15. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: it stops the work for the owner. If the test says the journal folder was not found, this step could not run; it has not failed.
16. Foreground, timeout 600000 ms. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`. It uses the network: it calls the real Spansh API, read-only, with every live call the suite holds, about 150, at least a second apart, which can take several minutes. The output has a `--- PASS:` line for `TestLiveSystemLists`, `TestLiveSystemSearches/CriminalExtractionOrRefinery`, `TestLiveRareGoods/RareGoodsWithABlackMarket`, `TestLiveStationSearches`, `TestLiveStationFilters` and `TestLiveCoveredLists`, no `--- FAIL` line and no `--- SKIP` line, and its package line starts with `ok`. It has exactly nine lines that hold `covered list `. Record those nine in the results. If Spansh cannot be reached, this step could not run; it has not failed. If it fails because Spansh answered otherwise than "What was measured" says, report what was sent and what came back.
17. With the program of step 13 still in `bin/` and step 16 finished, foreground, timeout 600000 ms, run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveScenarios|TestLiveFromCurrentSystem|TestLiveRefusedNames)$' -v -args -live -exe=bin/elite-mcp-dev.exe`. It uses the network: it calls the real Spansh API through the built program. The output has a `--- PASS:` line for each of the three tests, for `TestLiveScenarios/M6`, which joins a commodity with a service, for `TestLiveScenarios/P4` and `/Y14`, and for a subtest of `TestLiveScenarios` for each other scenario that has no journal folder, and no `--- SKIP` line and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed. A call that fails once with the words "could not be reached, or is limiting requests" may be run again once.
18. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. Then run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`, `/responses/` or `/requests/`: a recorded file that was never committed is not in the pull request. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run `grep -c "primary_economy" internal/search/doc.go internal/spansh/doc.go internal/searchtools/doc.go docs/tools.md`, `grep -c "TestSharedStationFilters" internal/searchtools/doc.go`, `grep -c "TestRowFieldsHaveFilters" internal/app/doc.go`, `grep -c "primary economy" CLAUDE.md` and `grep -c "nine lists the warning covers" CLAUDE.md`. Each count is `1` or more. Run `grep -c "seven lists the warning covers" CLAUDE.md`. It prints `0` (`grep -c` exits 1 then, which is expected). Run `grep -c "^## Row fields no argument filters on$" docs/features.md`. It prints `1`. Run `grep -c "a filter by allegiance" docs/features.md`. It prints `0`. Run `awk '/^## .find_commodity_markets/,/^## .station_market/' docs/tools.md | grep -c "updated_after"` and `awk '/^## .find_ships_and_modules/,/^## .find_bodies/' docs/tools.md | grep -c "updated_after"`. Each prints `1` or more. Run `grep -cE "^\| (M6 \| Where within 60 ly of Sol can I sell Gold|P4 \| Which stations within 60 ly of Sol sell a 5A frame shift drive|Y14 \| Which systems within 60 ly of Sol have a criminal government)" docs/acceptance-questions.md`. It prints `3`.
