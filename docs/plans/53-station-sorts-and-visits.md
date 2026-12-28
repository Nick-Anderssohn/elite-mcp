# The station searches: 42 sort orders, a commodity's quantity, filters on visits, and what a row was matched on

**Promote:** yes — three tools gain optional arguments and row properties, and two of them say more of what they matched on. A call without the new arguments sends what it sent, and no text here promises what a later plan builds.

## Goal

1. `find_stations`, `find_commodity_markets` and `find_ships_and_modules` sort by 42 orders beside `distance`, in either direction, through `sort_by` and `sort_direction`.
2. `find_commodity_markets` also sorts by `quantity`, and by `price` in either direction.
3. `sort_name` says which one, for the order `economy_share`: an economy. It is made so that a later order of another search can take a name in the same way.
4. The three tools filter on Spansh's seven visit figures with one list argument, `visits`, and each row shows the figures the call's limits name.
5. Each row shows the value it was sorted by in `sort_value`, for every order but `distance` and `price`.
6. `find_commodity_markets` and `find_ships_and_modules` show what a row was matched on: its government, allegiance, material trader, technology broker and time of record, each when the call filters on it. Their answer says once the greatest age of the data the server took, when the call names none.
7. The question S12, the stations visited most in the last six hours near Sol, is answered in process, through the built program and by the real Spansh.

## Background

- The owner asked for every sort order that Spansh supports: `docs/decisions.md`, "2026-12-27 — Sort orders in the searches". Its seven points are settled.
- An answer shows what the request was matched on: `CLAUDE.md`, "Project rules". The visit figures on a row follow from it, and so do contracts 10 and 11, which close two gaps the owner decided to close: `docs/decisions.md`, "2026-12-27 — What the answers left out", points 1 and 2.
- **Spansh gives no error for a sort it cannot do.** It skips a key it does not know and sorts by the next one, and it ignores a sort by most list fields. So an order is sent only when Spansh's own list holds its field, and every page is checked before a row is shown.
- **The word on a row can differ from the word Spansh sorted by.** A station's `government` shows `criminal` where Spansh has `Anarchy`. So the check and `sort_value` use Spansh's word, never the row's own field.
- One query and one path serve four tools. The fourth, `station_market`, finds one station by its name, nearest first, and stays as it is.

## Read first

- `CLAUDE.md`, whole, with step 5 of "When the game updates". The doc comments (`doc.go`) of `search`, `spansh`, `searchtools`, `scenarios` and `app`.
- `docs/decisions.md`, the two sections named above, the first with "What was measured".
- What the cycle before this one made for `find_systems` (see "Builds on"), in `search`, `spansh`, `searchtools`, `app` and `docs/features.md`: this plan extends it.
- `internal/search`: `types.go` (`StationQuery`, `Station`, `StationPage`), `normalize.go` (`StationQuery.Normalize`), `verify.go` (`VerifyStations`, `verifyStationOrder`), `service.go` (`Service.Stations`, `dropCarriers`, `resolveOpenNames`, `nameResolver`), `vocab.go` (`AllStationSorts`, `OpenVocabulary`), `errors.go`, and `Service.StationMarket`.
- `internal/spansh`: `spansh.go` (`stationSearch`, `listFields`, `list`), `vocab.go` (`sortRules`), `filters.go` (`sortKey`, `between`, `stationFilters`), `decode.go` (`stationRow`, `selection`), and the tests `row_filters_test.go`, `helpers_test.go`, `fuzz_test.go`, `carrier_access_test.go`, `live_test.go`, with `testdata/replay/replay.json` and its note.
- `internal/searchtools`: `station_filters.go`, `shared.go`, `markets.go`, `stations.go`, `ships_modules.go`, `errors.go`, `common.go` (`warningWords`), and the tests `shared_station_filters_test.go`, `row_filters_test.go`, `rare_goods_internal_test.go`, `player_system_test.go`, `unmapped_warnings_test.go`, `future_age_test.go` and the largest answers in `stations_test.go`, `markets_test.go` and `ships_modules_test.go`.
- `internal/scenarios`: S11, M6 and P4 in `scenarios.go`, `check.go`, and the set `testdata/S11`. `cmd/elite-mcp/process_test.go`, the subtest `find_stations_updated_after_answers`.

## Builds on

Written against `feat/searches` at `c97548c`, which holds cycles 1 to 51; its code is that of `899da8b`. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

The cycle before this one gives `find_systems` its sort orders and makes the shared parts. What this plan uses of them:

| Thing | What it is | The need |
|---|---|---|
| A sort order in a query | One small value in `search`: which order and which direction. This plan adds a name to it. Each kind of search has its own closed list of orders | One rule for defaults and refusals |
| `sort_by`, `sort_direction` | A closed list of the tool's order names, and `ascending` or `descending`. Left out, distance is nearest first; every other order without a direction is refused. A direction with no `sort_by` applies to the search's default order. The text of `sort_by` says to keep the sort the same from page to page; the shared text of `page` is not changed | A model learns one way to sort |
| The second key | Every order but distance and price sends `distance`, nearest first, as its second key | Rows of one value come nearest first |
| The value a row was sorted by | The adapter gives it with each row: a number in the server's units, a time, Spansh's own word, or none | The check and the shown value come from one reading of Spansh's row |
| `sort_value` | One property of a row, a number or a string (a time as RFC 3339 in UTC), for every order but distance and price; absent when Spansh has no value for the row. It has one schema text, which every search takes word for word. When no row of the first page has it, a hint says that nothing found has a value for that order; its words are shared but for the order and the noun, and for an order with a name they hold that name | The rows of a hidden field show why they stand where they stand |
| Spansh's list of sortable fields | `GET /api/systems/sortable_fields`, asked for on the first sort that needs it and kept as the value lists are; distance never asks for it. A field it lacks ends the call before the search is sent, in a `*search.SourceContractError` with a text of its own, which names the order and the field and speaks of sorting. That text needs no word of a search's own | A skipped key looks like rows with no value |
| The order check | In `search`, on the values above alone: ascending or descending, rows with no value last. Rows whose values are exactly equal are nearest first, which is not checked among rows with no value | One check for every search |
| Lists by direction | The value of a list field is its lowest entry ascending and its highest descending | Spansh sorts so |
| The coverage check | It stands in the tests of `spansh`, since only the adapter knows the fields, with the reader of the table of reasons: `docs/features.md`, `## Sort orders of Spansh no search offers`, with the columns `Tools`, `Spansh's field`, `Why`. A kind of search joins with a recorded copy of Spansh's list and its tools; each field is then offered by each tool of that kind or has a reason. An order may stand for several fields. A live test compares the recorded list with Spansh's: it fails when a field an order uses is gone and logs a new one | No field is left out unseen |
| The filter rule's exception | `TestRowFieldsHaveFilters` takes a third opening for a reason, `The sort's own: `, for `sort_value` alone | Neither older opening would be true |

## What was measured

**Spansh,** read-only, 2026-12-27, from Sol: 156 station searches. Counts of stations are of the 1,577 different ones in the first 150.

- **Every one of the 42 orders was in exact order in both directions**: numbers and times exactly, words by their bytes. So was `price` in the direction it does not have today: 100 rows of Tritium, dearest first. No answer took longer than 2.8 seconds.
- **A field with no value is a missing key.** None was null or an empty string; `system_power` was an empty list on 89 stations. Rows with no value stood last in both directions. 0 is a real value of the pads, the visits, the influence and the supply.
- **Rows of one value** stood nearest first, after a named key too: of 98 ties by Refinery none was out of order. Stations of one system are equally far, so nothing parts those.
- **Visits.** The six counts came together or not at all: 1,496 stations had them and 81 had none. `visits_all_time` was never 0. Only 71 stations had `trending_24h`, a number with at most two decimals: each had 20 or more visits in 24 hours, and no station without it had more than 19.
- **A limit on a visit figure** gave only rows inside it: `"visits_6h": {"comparison": "<=>", "value": [5, 20]}`, each of the seven with two ends, and an open most sent as 999999999, also beside a commodity, a module and a ship. `trending_24h` from 0 to 5 gave 13 stations, all with the figure: Spansh leaves out a station without it.
- **`economies`** is a list of `{"name", "share"}`. The shares are no percentages: Spansh's own list gives them up to 999. That list, `GET /api/stations/field_values/economies`, has the plain shape, `{"min_max": …, "values": […]}`, and 13 names, among them `Refinery` and `High Tech`.
- **Units.** `body_gravity` is in Earth gravities (Mercury 0.376). `controlling_minor_faction_influence` is a fraction from 0 to 1.
- **A named sort** has the shape the price sort has: `{"economies": [{"name": "Refinery", "direction": "asc"}]}`. `market_supply` and `market_demand` take the commodity's name so, and sort by that commodity's entry.
- **`updated_at` descending** starts with a station dated in the year 2198.
- **`real_name`** stood on 72 of the 1,848 different stations of all answers, always beside another `name`: 20 of 42 Space Construction Depots and 52 system colonisation ships, whose type is Planetary Outpost. None of the 14 Planetary Construction Depots had one. No row recorded in the repository has it.
- **No use as an order:** `modules`, `ships`, `services`, `prohibited_commodities`, `import_commodities` and `export_commodities` gave the same rows both ways; `marketplace` gave no row a value; `body_name` answered HTTP 500.

**The project at `899da8b`:** descriptions in bytes (a test fails at 4,000): `find_stations` 3,655, `find_commodity_markets` 3,969, `find_ships_and_modules` 3,628. Largest answers in characters, of a budget of 70,000: `find_stations` 28,833, `find_commodity_markets` 16,540 and with `rare_goods` 27,532, `find_ships_and_modules` 43,299. With contracts 2, 4, 10 and 11 they become 38,483, 30,443, 41,435 and 57,202 (the last three from a trial on that code), so nothing need be cut: on 25 rows a `sort_value` that is a 60-character name adds 1,900, seven entries of `visits` with nine-digit figures 7,750, and the five properties of contract 10 with the warnings and the age 4,253. Coverage: `search` 99.3%, `spansh` 97.8%, `searchtools` 98.0%.

## What changes

| Path | What |
|---|---|
| `internal/search` | The closed list of station orders and which need a commodity or a name; the name of an order, resolved with the call's other names, and its two refusals; the visit limits, their refusals, their check on a row and the figures a row keeps for them; the order check of a station page through the shared one; the age limit a search ran with, on its page; `doc.go` |
| `internal/spansh` | Spansh's field for each order and how its value is read from a row; the stations' list of sortable fields; the list of economies; the seven range filters; the stations' part of the coverage check; recorded answers, golden requests, live tests; `doc.go` |
| `internal/searchtools` | In the three tools the arguments `sort_by`, `sort_direction`, `sort_name` and `visits`, and the row properties `sort_value` and `visits`; in two of them the properties of contracts 10 and 11, and the words of their warnings; the refusals, hints and texts of contract 6; `doc.go` |
| `internal/app` | Cases of `TestBadArgumentsSendNoRequest`; the entries of `TestRowFieldsHaveFilters`; three golden schemas, one new golden answer and twelve changed ones |
| `internal/scenarios`, `cmd/elite-mcp` | S12 with its recorded set, its cases in `TestChecks`, a subtest of `TestProcess` that asks it; M6 and P4, whose checks read the trader and the broker off the row; `doc.go` of `scenarios` |
| `docs/tools.md`, `docs/features.md`, `docs/acceptance-questions.md`, `CLAUDE.md` | Contract 7 |

Nothing changes in the other packages, in the import rules, in the server's instructions, in `README.md`, in `station_market`, or in the answer of `find_stations` to a call that gives none of the new arguments.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different, build what works, keep the need each contract states, and report what the plan said, what you built and why. Preference is not a reason. Names this plan does not pin are yours to choose. The names of arguments, orders, figures and properties are read by a model and are pinned.

### Invariants

1. **Invariant:** A call that gives no sort argument and no visit limit sends Spansh the request it sends today, byte for byte, and no other request. <!-- PROTECTED --> Steps 6 and 9.
2. **Invariant:** `station_market`, and every search a tool makes inside itself, stays nearest first, takes none of the new arguments and shows none of the new values. Steps 6, 8 and 10.
3. **Invariant:** Each kind of search owns its list of orders, its names for them at Spansh and how its rows are read; only the shape of an order, the value sorted by and the order check are shared. <!-- PROTECTED --> An order added for stations touches nothing of systems or bodies. The doc comment of `search` says so, for the code reviewers, who do not see this plan; step 6 shows that no other search's schema changed.
4. **Invariant:** A value Spansh does not give is never read or shown as 0 or as an empty word, neither for a sort nor for a visit limit. <!-- PROTECTED --> Steps 8 and 9.
5. **Invariant:** Rows seen out of the order asked for never reach the model. <!-- PROTECTED --> Steps 8 and 9.
6. **Invariant:** No order but distance and price is sent unless Spansh's own list of sortable fields holds its field. <!-- PROTECTED --> Step 9.
7. **Invariant:** A name Spansh does not list is never sent. <!-- PROTECTED --> Steps 8 and 9.
8. **Invariant:** No sortable field of Spansh's is left out of a search without a reason. <!-- PROTECTED --> Step 9.
9. **Invariant:** A row is shown only if the server itself found that it meets every visit limit of the call. Spansh ignores a filter it does not know, so an unchecked one gives wrong rows without a sign. Steps 8 and 9.
10. **Invariant:** A row's `visits` holds the figures the call's visit limits name, and no others; a call without a limit gives no row the property. Steps 9 and 10.
11. **Invariant:** Every sentence a tool shows a model is true in that tool, for every combination of its arguments. A test holds the new texts word for word; whether they are true is the implementer's and the reviewers' to judge.

### Contracts

**1. The orders.** Needed by the model, which picks a name from the closed list, and by the adapter.

The 42 orders of the three tools, beside `distance`:

| Kind of value | Orders |
|---|---|
| Number | `arrival_ls`, `body_gravity_g`, `controlling_faction_influence_percent`, `economy_share`, `large_pads`, `medium_pads`, `small_pads`, `system_population`, `visits_6h`, `visits_12h`, `visits_24h`, `visits_7d`, `visits_30d`, `visits_all_time`, `trending_24h` |
| Time | `updated_at`, `market_updated_at`, `shipyard_updated_at`, `outfitting_updated_at` |
| List | `system_powers` |
| Spansh's word | `name`, `real_name`, `carrier_name`, `carrier_docking_access`, `type`, `station_state`, `allegiance`, `government`, `controlling_faction`, `controlling_faction_state`, `material_trader`, `technology_broker`, `primary_economy`, `secondary_economy`, `body_type`, `body_subtype`, `system`, `system_controlling_power`, `system_power_state`, `system_primary_economy`, `system_secondary_economy`, `system_region` |

Spansh's field has the order's name, but for these: `arrival_ls` is `distance_to_arrival`; `body_gravity_g` is `body_gravity`; `controlling_faction` is `controlling_minor_faction`; `controlling_faction_state` is `controlling_minor_faction_state`; `controlling_faction_influence_percent` is `controlling_minor_faction_influence` times 100; `economy_share` is `economies`, with a name; `station_state` is `state`; `system` is `system_name`; `system_powers` is `system_power`.

- `find_commodity_markets` alone adds `price`, as today, and `quantity`: `market_supply` when buying and `market_demand` when selling, for the commodity. Its value is the row's `quantity`.
- Both need a market part, by the one rule in `search` that `price` has today. The tools' closed lists, the refusal and the coverage check read that rule, so they cannot disagree: 43 orders in two tools, 45 in `find_commodity_markets`. In the coverage check each of the two stands for two fields.
- `price` keeps today's request and sends no second key, in either direction, so rows of one price stand in no order of distance. Left out, its direction is best first.
- A row's sort field is read only for a search that sorts by it, and its visit figures only for a search that limits or sorts by them. So a field Spansh writes otherwise one day fails that search alone, and never `station_market` or a plain search. The market, the ships and the modules are read so today.

**2. `sort_value` on a station row.** Needed by the model and by S12.

- The rows of the three tools carry it, those of a rare goods search too, with the schema text and the way to show a number's decimals that `find_systems` has. That text says it is given for every order that needs `sort_direction`, which is true beside `price` as well.
- The hint that nothing found has a value takes the word stations, and for `economy_share` the economy's name with the order.
- That hint is judged on the rows Spansh gave for the first page, before `carrier_docking_access` leaves any out. A page can lose exactly the rows that had a value: carriers sorted by `carrier_name`. An answer with `carrier_docking_access` then says both that and what its hint says today.

**3. `sort_name`.** Needed by `economy_share` now. The next cycle uses it for materials, gases, parts of a solid body, surface signals and ring minerals, whose orders belong to another query.

- An order itself says whether it takes a name, and from which open vocabulary. No rule, refusal or builder names `economy_share`.
- The name is resolved as every open name is, by `nameResolver`, together with the call's other names. So a call with an unknown economy and an unknown commodity is refused once, with both. The economies are a new open vocabulary, read from Spansh's list `economies`, a plain one.
- An order that takes a name is refused without one, a blank one included. A name beside an order that takes none is refused, also when no order is given. Each text names the order and the argument and says what to do, and holds no word that is true of stations alone.
- The builder of today's sort key for a commodity writes every named key.
- The schema text of `sort_name` belongs to each kind of search, since it names its orders.

**4. `visits`.** Needed by a player who asks for busy stations, or for quiet ones. It is one of the shared station filters, so it has one definition, one text, one hint and one set of refusals in the three tools, and works beside a commodity, `rare_goods`, ships and modules.

- It is a list of limits, each with `figure`, `min` and `max`. `figure` is required and is one of `visits_6h`, `visits_12h`, `visits_24h`, `visits_7d`, `visits_30d`, `visits_all_time` and `trending_24h`. These seven are one list in `search`, whose names are orders too.
- A station must meet every limit. Both ends are included, and 0 is a limit like any other: a `max` of 0 asks for stations with no visit in that time.
- **A station for which Spansh gives no such figure meets no limit on it,** a `max` alone included.
- Refused, each with a text that names the figure or the argument: a limit with neither end; a `min` above its `max`; a figure given twice; an end below 0 or above 999,999,999; an end with a fraction for one of the six counts. `trending_24h` takes fractions.
- The six counts are compared exactly, `trending_24h` with the tolerance the other decimals have.
- **Each row shows the figures the limits name, and no others** (`docs/decisions.md`, "Sort orders in the searches", point 7). The row property is `visits` too, a list in the order of the limits: `"visits": [{"figure": "visits_6h", "value": 68}, {"figure": "trending_24h", "value": 2.5}]`. A call without limits gives no row the property, one that sorts by a visit figure included. A 0 is shown as 0. The need: the model reads the number it asked about beside the station, and is not given six it did not ask about.
- One place picks the figures, by the query's limits, and the tools show what they are given. So the rows of a rare goods search, which are built apart, have them alike.
- `trending_24h` is shown as `sort_value` shows it, so a call that limits and sorts by it gives one number twice, and not two.
- `TestRowFieldsHaveFilters` gains `visits.figure` and `visits.value` for each of the three tools, with the argument `visits`.

**5. `rare_goods`.** Its searches are nearest first unless another order is given. `price` and `quantity` are both refused, through the one list `rareGoodsRefusals`; the words of the new entry are `sort_by quantity`. The 42 orders, `sort_name` and `visits` are allowed.

**6. Texts.**

*The descriptions.* Each stands under 4,000 bytes. These words change, and no others:

| Tool | Today | New | Bytes after |
|---|---|---|---|
| `find_stations` | `or that prohibit a commodity, nearest first, a station by its name` | `or that prohibit a commodity, nearest first or in another order, such as by the visits Spansh counts, a station by its name` | 3,712 |
| `find_commodity_markets` | `best price first unless sort_by is distance: cheapest` | `best price first by default: cheapest` | 3,972 with the three below |
| | `rare goods come from, nearest first: each row` | `rare goods come from, nearest first by default: each row` | |
| | `intent sell, min_price_cr and sort_by price are refused.` | `intent sell, min_price_cr, sort_by price and sort_by quantity are refused.` | |
| `find_ships_and_modules` | `sells given modules, nearest first. ` | `sells given modules, nearest first by default, or by sort_by. ` | 3,644 with the one below |
| the last two | `no row here shows those three, and find_stations with station_name does. ` | `find_stations with station_name shows all three for a station. ` | |

The last line changes because a row now shows the government or the trader the call filtered on, and `sort_value` the word it was sorted by.

*Other texts that become false:* the answer's `stations` in two tools ("nearest first" becomes "in the order asked for", as `find_commodity_markets` has it), and the text of `rare_goods` ("nearest first").

*`sort_by`* says, beside the sentences it shares with `find_systems`:

- in `find_commodity_markets`: what `price` and `quantity` are for each intent. It keeps the words `Left out, it is price for a named commodity; with rare_goods rows are nearest first`, adds `, unless sort_direction is descending`, and then says that `price` and `quantity` are refused there;
- the `body_` orders are of the body a station on a surface stands on, the `system_` orders of the station's system;
- `real_name` is a second name that Spansh has been seen to give only to some space construction sites and system colonisation ships; most stations have none;
- `economy_share` is Spansh's own figure for the economy `sort_name` names, and no percentage;
- `carrier_name` and `carrier_docking_access` are given for fleet carriers alone, so they need `include_fleet_carriers`. This is said and not refused: a search without carriers says that nothing found has a value;
- Spansh does not document what it counts as a visit, how `trending_24h` is worked out, or how far behind the figures are. The text of the argument `visits` says this in the same words;
- `updated_at` is when the record was updated, never that a player was there, and a record can be dated in the future by mistake and then comes first in descending order; `updated_after` leaves such records out.

*`sort_direction`* says in `find_commodity_markets` that `price` needs none, since it is then best first, and what each does to it: ascending is the cheapest first. A shared sentence that asks for a direction with every order but `distance` is false there.

*`sort_name`* says, in the words the other matched names have, how the name is matched and that an unknown one is refused with the names to choose from.

*`visits`,* the argument, says that a station must meet every limit, that both ends are included, that a station without the figure meets no limit on it, and that each row shows the figures named. The row's `visits` says that it holds the figures the call's limits name, in their order, and is there only when `visits` was given.

*The three tools share these texts word for word,* those of `sort_value` and of the row's `visits` too, but for `sort_by` and `sort_direction` in `find_commodity_markets`, which add sentences of their own.

*The hint of an empty answer* suggests, when `visits` was given, to lower a `min`, raise a `max` or leave `visits` out. No order narrows a search, so none is named.

**7. The documents.** Needed by players, and by the tests that read them.

- `docs/tools.md`: the sections of the three tools say what they sort by and name `visits` and its seven figures. Both paragraphs that end a row's fields with "shows none of the other nine" are corrected: a row also shows the government, the allegiance, the trader, the broker and the time of record its call filters on, the visit figures its call limits, and in `sort_value` what the search sorts by; `find_stations` gives the rest of a named station. The section of `find_stations` says what a row shows of visits. The other two say that the answer names the greatest age of the data it took when the call names none.
- `docs/features.md`: the sentence under the heading for sort orders that says which searches it covers names the three station searches too, and says that only `find_bodies` and `find_stars` do not take these orders yet. There, a reason for each of the eight fields no station search offers, and for the four market fields in the two tools that take no commodity. `sort_value` of the three tools joins the row that gives its reason. Under "Left out of the features that are built", a row on visits says what is not known of them, `trending_24h` by name, and that a row shows no figure the call neither limits nor sorts by.
- `docs/acceptance-questions.md`: the row of S12.
- `CLAUDE.md`, step 5 of "When the game updates": its sentence on the lists of sortable fields covers the stations too and names `/api/stations/sortable_fields`. Nothing else is added there.
- The doc comments of the four packages say what this plan adds, and lose what becomes false: the count of open vocabularies in `search`, of shared station filters in `searchtools`, each sentence that says a station search has two sorts or is always nearest first, and in `searchtools` those that say the rows of the two tools show none of what the shared filters ask, or that their warnings say nothing of a row.

**8. S12.** "Which stations within 50 ly of Sol were visited most in the last six hours?" Tool `find_stations`; `reference_system` Sol, `max_distance_ly` 50, `sort_by` `visits_6h`, `sort_direction` `descending`. The check: every row is within 50 ly and has a `sort_value` that is a number of 0 or more, in falling order. No figure and no number of rows is asserted.

**9. Recorded answers.** Needed by the tests of every order.

- The recorded searches cover, between them: `visits_6h` descending with two limits, a `min` alone on `visits_6h` and a `max` alone on `trending_24h`; `economy_share`; `quantity` when buying with a visit limit beside it, and when selling; `price` in the direction it does not have today; an order by another number, by a time and by the word `real_name`, whose first rows are the stations that have one; and `system_powers`. Each asserts its golden request, passes verification, and is a case of the live test too.
- **Every order has a row, as Spansh writes it, from which its value is read.** The rows recorded before this plan count too, but hold no visits, no economies and nothing of the system but its name. So the rows of the new pages keep every plain field, with `economies` and `system_power`; only the heavy lists are cut. The row for `carrier_name` is made up and stands in the test's own code, never in a file: two tests named `TestRecordedCarriersAreMadeUp` refuse a recorded carrier with that key, and they stay.
- At most three rows a page. A name a player chose is replaced by `Example …`; when the page is sorted by that name, the replacements keep it in byte order. No fleet carrier is recorded.
- Every sorted page holds two different values, or it would pass in either direction.
- **At most 25 requests to Spansh,** read-only, one at a time, four seconds or more apart, with the program's own User-Agent, and none that starts a plot.

**10. What a row was matched on.** Needed by the model, which otherwise asks `find_stations` once for each row to learn which of two governments it has.

- A row of `find_commodity_markets`, that of a rare goods search too, and of `find_ships_and_modules` gives `government`, `allegiance`, `material_trader`, `technology_broker` and `updated_at`, each only when the call gave the argument that filters on it: `updated_after` for `updated_at`, the argument of the same name for the others. One value alone counts, and so does a list of every value. An empty list or a blank `updated_after` is no filter and shows nothing.
- The values are those of a row of `find_stations`. Every station search reads them already, so nothing new is asked of Spansh.
- With `independent` a row shows no `allegiance`: that search finds the stations Spansh gives none, and the argument's text says so. No row can hold a value the server does not know, since the check lets no such station through in a search that filters on it.
- One definition beside the shared filters holds the five properties and picks them from the call, for all three places that build these rows. They stand neither in `stationBase`, which is `station_market`'s too, nor in the row of `find_stations`, whose own properties are always there and do not change.
- **Each text first says that the property is given only when the call gives its argument,** and then has the words of the same property of `find_stations`. Those words alone would be false here: "Absent when the station has none" would say of a row nobody filtered that its station has no trader. A test holds the two texts together.
- Not shown, since the request fixes them: the services, the controlling faction, the body and the prohibited commodity.
- The warnings of the three station searches then say one thing of the rows, `rowsShowNo`, and `rowsNeverHaveIt` goes.

**11. The greatest age the server took.** Needed so that "the cheapest" or a total can be given with its condition.

- The answer of the two tools gives `max_age_days` once when the call left it out: 3 for a commodity, 30 for rare goods, 30 for ships and modules. A call that gave it gets nothing back. An answer with no row gives it too. The text says that it is the greatest age, in days, of the data the search took, because the call named none.
- The number comes with the page, as the search ran it, as the commodity's exact name does. No tool works out a default a second time. The service builds a page in two places, one of them for a call for which it makes no search.
- **`find_ships_and_modules` loses the schema default of `max_age_days`.** The SDK fills a schema default in before the handler runs, so with it the tool cannot tell a call that left the argument out, and would never say the age; `find_commodity_markets` has none for that reason. The argument's text says `Left out, it is 30.` instead, and a test holds the number to `search`.
- The least quantity the server filled in is not given back: "at least 1" says nothing.

## Traps

- **No test, rule or step is weakened to get a pass, and a failure caused by something outside the repo is reported, not worked around.** An existing test changes only where it asserts what this plan replaces, and each one is recorded with the adjustments. Any other failing test is a defect in the work.
- **Tests that change on purpose:** the closed list of two sorts (`TestClosedSetsAreStable/StationSort`, `TestEveryDomainValueIsMapped/StationSort`); the count of the sorts `find_stations` accepts and of the arguments (`TestSchemaComesFromDomain`, `TestSharedArgumentsAreTheTables`); the names a text says are matched (`TestSearchTextsSayHowANameIsRead`); what contracts 10 and 11 turn round, in `TestSharedStationFilterTexts` (`rows_do_not_show_them`, `updated_after_is_the_records_time`), `TestFindStationsNewTexts/row_texts`, `TestWarningWordsAreTrue`, `TestUnmappedWarnings/the_offer_searches`, `TestAgeTextsSayAFutureTimeHasNoAge`, `TestSchemaComesFromDomain/find_ships_and_modules` and the goldens of step 6; the right answers of M6 and P4 in `TestChecks`; and the words of contract 6 in `TestRareGoodsTexts`, `TestRareGoodsSentenceListsWhatIsRefused`, `TestRowFilterTexts`, `TestFindStationsNewTexts`, `TestCarrierDockingAccessTexts` and `TestSharedStationFilterTexts`. The last also requires one text for every property the three tools share, which `sort_by` and `sort_direction` no longer have.
- A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it.
- No commander name, carrier name or callsign, account id, ship name or visited system in code, fixtures, docs, commit messages or the pull request.
- A wrong tool description is a defect, not a nit.
- `stationBase` is the row of `station_market` too, so neither `sort_value` nor `visits` goes there. `find_commodity_markets` builds its rows in two places, one of them for rare goods.
- `TestAgeTextsSayAFutureTimeHasNoAge` takes every property whose name ends in `age_days` for the age of a row. The answer's `max_age_days` is a limit: the test excepts it by its name and keeps its rule for the others.
- The rows are trimmed and carriers left out after the check. The value sorted by is read before either.
- `spanshtest` refuses two routes that answer one request. An edited answer, such as one that breaks the order or a visit limit, is served by its test, as `TestUnorderedResultIsCaught` does.
- A search with a commodity has a freshness window, so its recorded answer is replayed on a clock at the time it was sent, as the cases of `rowFilterCases` are.
- `TestLiveScenarios` asked whole plots a route at Spansh. Ask it for S12 alone.

## Out of scope

- The orders of `find_bodies` and `find_stars`, and the names their orders take: the next cycle's. So is the sentence in the server's instructions that every search sorts.
- A sort by a station's modules, ships, services or goods, or by its body: Spansh cannot.
- Filters on other fields no row shows: `docs/decisions.md`, point 3.
- What "What the answers left out" decides for other tools, points 3 to 9: other plans.
- Several orders in one call: the approved design has one, and the second key is the server's.
- Any judgement of a figure: no text calls a station busy or quiet.
- `docs/status.md`, `docs/decisions.md`, `docs/plans/` and `docs/research/`: the session writes the record of the run.

## Acceptance criteria

| # | Criterion | Proved by |
|---|---|---|
| 1 | The three tools offer 43, 45 and 43 orders, and `station_market` none of what is new (invariants 2, 3) | D1 of step 8, T1 of step 10, step 6 |
| 2 | Today's calls send today's requests (invariant 1) | Step 6, A5 of step 9 |
| 3 | Every order names a listed field and reads a real value (invariants 4, 6) | A1, A4, A6 to A8 of step 9 |
| 4 | An unordered page never reaches the model (invariant 5) | D5 of step 8, A9 of step 9 |
| 5 | Orders, directions and names are refused as contracts 1, 3 and 5 say (invariant 7) | D2 to D4 of step 8, T3 and T4 of step 10 |
| 6 | Visit limits are sent, checked and refused, and their figures shown, as contract 4 says (invariants 4, 9, 10) | D7 to D9 of step 8, A3, A10 and A11 of step 9, T6 and T8 of step 10, `TestRowFieldsHaveFilters` in step 11 |
| 7 | `sort_value` and the sentence on no value are right, with carriers left out too | D6 of step 8, T2 and T5 of step 10 |
| 8 | The texts are those of contract 6 and fit their limits (invariant 11) | T7 of step 10, step 12 |
| 9 | No field of Spansh's list is left out without a reason (invariant 8) | A12 and A13 of step 9 |
| 10 | S12 passes in process, through the built program and live | Steps 11, 13 and 16 |
| 11 | The orders and the filter work with the real Spansh | Step 15 |
| 12 | The two tools show what a row was matched on and the age the server took (contracts 10, 11) | D11 of step 8, T9 to T11 of step 10, steps 6 and 11 |
| 13 | The documents say what is built | Step 18 |

## Suggested split

A comes first, B and C build on it, D needs all three.

| Part | Files | Done when | Model |
|---|---|---|---|
| A. The domain | `internal/search` | Step 8 holds, on a fake source | Opus: it decides the refusals, what a missing figure means, and the shape a later cycle's names use |
| B. The adapter | `internal/spansh`, its recorded answers and live tests | Step 9 holds | Opus: it reads 42 kinds of value and records real data under the privacy rules |
| C. The tools | `internal/searchtools`, `internal/app` | Steps 10 and 12 hold | Opus: every text is read by a model |
| D. The question and the documents | `internal/scenarios`, `cmd/elite-mcp`, `docs/`, `CLAUDE.md` | Steps 11, 13 and 18 hold | Opus: it words what players read |

Estimated added lines: 850 to 1,200 of code, 230 of doc comments, 1,600 to 2,100 of tests, 60 of documents, 1,600 recorded and golden.

## Manual checks after the run

- In the Claude app with the new build, ask which stations near you are the busiest. The answer should give the figures and say that Spansh does not document what it counts.
- Ask for stations near you with at least 20 visits in the last six hours, nearest first. Each should come with its figure.
- Ask where near Sol the largest stock of Tritium is. The rows should come by quantity, not by price.
- Ask where near Sol to sell Gold at a station with a criminal or a dictatorship government. Each row should come with the government it has.
- Ask for a commodity's best price as before. The answer should look as it did, and say that it took market data of the last 3 days.

The pull request's description must carry all of this section.

## Before running the validation

- Run every command from the root of this cycle's worktree, in the Bash tool (Git Bash), never PowerShell or cmd, with paths written `C:/...`. Every `go` command runs in the foreground with a timeout of 600000 ms, never in the background and never with `-race`.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's own programs and may be running. No step stops, builds or looks for either. The build to test is `bin/elite-mcp-dev.exe`.
- Two commands that write the same file under `bin/` never run at the same time, nor do two that call the live Spansh.
- **Steps 8 to 10 list behaviours, each with a label, an input and its result.** For each one find the test that proves it in the package named, run it with `go test <package> -count=1 -v -run '^TestName$'` (add `/^subtest$` where it is a subtest), and require its own `--- PASS:` line. A test that loops over its cases without a subtest for each proves none of them. A behaviour with no test, or with a test that would pass if the result were wrong, fails the step. Record the test's name beside each label.
- Step 14 reads the real journal folder of this PC, read-only. If the test says that the folder was not found, the step could not run; it has not failed.
- Steps 15 and 16 use the network. If Spansh cannot be reached, they could not run; they have not failed.
- A line that a test logs carries a `file.go:NN:` prefix. `grep -c` exits 1 when it prints `0`.

## Validation

1. Run `go build ./...`. It exits 0.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/match internal/upstream internal/config internal/buildinfo internal/toolkit internal/engineering internal/jumprange internal/gamedata internal/commander internal/journal internal/statetools internal/livecheck internal/mcptest internal/spansh/spanshtest internal/archtest/rules_test.go NOTICE go.mod go.sum`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/spansh/testdata/replay/requests internal/spansh/testdata/replay/responses internal/scenarios/testdata`. It prints at least 20 lines, every line starts with `A`, and every line under `internal/scenarios/testdata/` names a path in `S12/`: no recorded request or answer that existed changed. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios`. It prints exactly 13 lines: `A` for `S12.json`, and `M` for `M1.json`, `M2.json`, `M4.json`, `M5.json`, `M6.json`, `M8.json`, `M9.json`, `P1.json`, `P2.json`, `P3.json`, `P4.json` and `P5.json`. (`M3` and `M7` name their own `max_age_days`.) The same command with `--numstat` in place of `--name-status` gives `0` in the second column of every line, since each answer only gains lines: `4` in the first column for `M6.json` and `P4.json`, `1` for the ten others. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas internal/app/testdata/tool_list.json`. It prints exactly three lines, each starting with `M`: `schemas/find_commodity_markets.json`, `schemas/find_ships_and_modules.json` and `schemas/find_stations.json`. So `station_market` and the other tools show and take what they did.
7. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then, foreground, timeout 600000 ms, run `go test -count=1 -cover ./internal/search ./internal/spansh ./internal/searchtools`. Each of the three lines reports coverage of 95.0% of statements or more.
8. Behaviours of `./internal/search`, on a source of the tests' own; no network. D1: the closed list of station orders holds exactly `distance`, `price`, `quantity` and the 42 names of contract 1; a query with no commodity takes 43 of them and one with a commodity 45. D2: each of these is refused and asks the source nothing, each its own subtest: `price` and `quantity` with no commodity; `quantity` with `HomeRareGoods`; `visits_6h` with no direction; a direction that is neither of the two; an order outside the list; `economy_share` with no name; `economy_share` with a name of only spaces; a name beside `visits_6h`; a name with no order. D3: a direction with no order: descending is the farthest first with no commodity, and the dearest first when buying one; with neither given, the order is what it is today, each its own subtest. D4: the name `refinery` is sent as `Refinery` and `high_tech` as `High Tech`; `Refinary` is refused with `Refinery` among the closest and no search is made; an unknown economy beside an unknown commodity is refused in one error that holds both; each its own subtest. D5: pages sorted by `visits_6h` descending, each its own subtest: 68, 54, 41 passes; 54, 68 is refused; 68, none, 41 is refused; 68, 0, none passes; 68, 68 with the farther station first is refused; two rows with none, the farther first, pass. A page sorted by `quantity` descending when selling is judged by the demand. When buying by `price` descending, the dearest first passes and the cheapest first is refused, each its own subtest. A refused page gives no row. D6: a first page none of whose rows has a value is marked so; the same rows on page 1 are not; a first page of a carrier with a value, left out by its docking access, and two stations with none is not marked; each its own subtest. D7: visit limits refused before the source is asked, each its own subtest: neither end; a least of 20 with a most of 5; `visits_6h` given twice; a least of -1; a most above 999,999,999; a least of 1.5 for `visits_6h`; a figure outside the seven. Accepted: a least equal to its most; a most of 0; a least of 1.5 for `trending_24h`. D8: with a least of 20 a station with 20 passes and one with 19 is refused; with a most of 5 one with 5 passes and one with 6 is refused; a station with no figure is refused under a least alone, under a most alone and under a most of 0; of two limits, a station that breaks the second is refused; each its own subtest. D9: a limit holds alike beside a commodity, `HomeRareGoods`, ships and modules, each its own subtest. D10: the query `Service.StationMarket` hands the source is nearest first and has no name of an order and no visit limit. D11: the page says the age limit the search ran with, each its own subtest: 3 for a commodity, 30 for `HomeRareGoods` and 30 for ships and modules when the query has none; 7 when the query has 7; 3 as well for a commodity with an `UpdatedAfter` later than now, for which no search is made; none for a plain station search.
9. Behaviours of `./internal/spansh`; no network. A1: a test that walks the closed list has one subtest for each of the 42 orders and for `quantity`; each asserts that the order's field is in the recorded list of the stations' sortable fields, which holds 55, and that a value is read from a row as Spansh writes it and equals what that row holds: the field itself, the influence times 100, the lowest and the highest of `system_power`, the share of the economy named, the supply or the demand of the commodity. The row is a recorded one, but for `carrier_name`, whose row is made up in the test's code. A2: the sort sent, each its own subtest: `visits_6h` descending is `[{"visits_6h":{"direction":"desc"}},{"distance":{"direction":"asc"}}]`; `economy_share` ascending for Refinery is `[{"economies":[{"name":"Refinery","direction":"asc"}]},{"distance":{"direction":"asc"}}]`; `quantity` descending for Tritium is by `market_supply` when buying and by `market_demand` when selling, each with the second key; `price` descending when buying Tritium is `[{"market_buy_price":[{"name":"Tritium","direction":"desc"}]}]` alone; `distance` descending is one key. A3: `visits_6h` from 5 to 20 is sent as `"visits_6h":{"comparison":"<=>","value":[5,20]}`, a least of 5 alone as `[5,999999999]`, a most of 20 alone as `[0,20]`, each its own subtest. A4: with `visits_6h` taken out of the recorded list, a search by it ends in a `*search.SourceContractError` that names the order and the field, and no search is sent; by `price`, by `distance` and with no order the search still runs. A5: two sorted searches ask for the list once; a search by `price`, by `distance` or with no order asks for no list of sortable fields. A6: for a number, a time, a word and a list each, a missing key, a null and, where it can be, an empty string or an empty list give no value, and 0 gives 0; a row whose `visits_6h` is a text is a contract error for a search that sorts or limits by it, and decodes for a plain search and for the search of `station_market`; each its own subtest. A7: a station whose `system_power` holds three Powers gives the lowest by bytes ascending and the highest descending. A8: an influence of 0.0693 gives 6.93 within a millionth. A9: each recorded search of contract 9 sends its golden body, passes `search.Service` and gives its rows, each its own subtest; and an unordered answer to one of them is refused with no row. A10: an answer that holds a station outside a visit limit, and one that holds a station without the figure, are refused with no row, each its own subtest. A11: through `search.Service`, on a recorded page whose rows hold all seven figures: limits on `trending_24h` and `visits_6h` give each station those two figures, as recorded and in that order, and no other; no limit gives it none, also when the search sorts by `visits_6h`; each its own subtest. A12: the coverage check covers each of the three station tools with the recorded list of 55 fields, each tool its own subtest. A13: the same check, given the entries of a station tool with one order left out, or with one reason left out, finds exactly the fields that are then uncovered. Then run `go test ./internal/spansh -count=1 -v -run '^(TestStationRequestsMatchGolden|TestMarketRequestsMatchGolden|TestShipAndModuleRequestsMatchGolden|TestRowFilterRequestsMatchGolden|TestRareGoodsRequestMatchesGolden|TestStationMarketRequestsMatchGolden|TestUpdatedAfterRequestMatchesGolden|TestRecordedCarriersAreMadeUp|TestUnorderedResultIsCaught|TestUnorderedPricesAreCaught|TestFuzzSeedsComeFromFixtures|TestEveryDomainValueIsMapped)$'`. The output has a `--- PASS:` line for each of the twelve tests and no `--- FAIL` line. Then run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeStations$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:` and a line `PASS`, ends with a line starting `ok`, and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step. Read the target: its inputs choose an order and a visit figure too.
10. Behaviours of `./internal/searchtools`; no network. T1: `sort_by` lists 43 values in `find_stations` and `find_ships_and_modules` and 45 in `find_commodity_markets`, all from `search`; each of the three takes `sort_direction`, `sort_name` and `visits`, and `station_market` takes none of the four and shows neither `sort_value` nor `visits`. T2: in each of the three tools and in a rare goods search, a row sorted by a number shows `sort_value` as that number, 0 included, by a time as RFC 3339 in UTC, by `government` as `Anarchy` while a row of `find_stations` shows `criminal`, and shows none when Spansh gives none, or for `price` and `distance`; each tool its own subtest. T3: the refusals, each its own subtest, each naming the argument: an order with no direction; `economy_share` with no name; a name beside another order; `rare_goods` with `sort_by` `quantity`, whose text lists `sort_by quantity`; and of `visits` a limit with neither end, a least above its most, a figure given twice and a fraction of a count. T4: each refusal of T3, in a call that names no system, asks for the player's system never and asks the searcher nothing. T5: the answer to a first page with no value says so and names the order, and for `economy_share` the economy too; with `carrier_docking_access` it says both that and how many stations the page looked at and left out; each its own subtest. T6: `visits` reaches the query as given, and an empty answer's hint names it only when it was given. T7: tests hold word for word the texts of `sort_by`, `sort_direction`, `sort_name` and `visits`, and of the row's `sort_value` and `visits`, in each tool and the words of contract 6 in each description, that the sentence on what Spansh does not document is one text in `sort_by` and in the argument `visits`, that no text of the three tools says `alphabetical` or calls `economy_share` a percentage, and that every text is ASCII. T8: in each of the three tools and in a rare goods search, a call with limits on `trending_24h` and then `visits_6h`, sorted by `visits_24h`, gives each row a `visits` of two entries in that order, a figure of 0 shown as 0, beside a `sort_value` that is the figure of 24 hours; a call without `visits` gives no row the property, also when it sorts by `visits_6h`; each tool its own subtest. T9: in each of the two tools and in a rare goods search, each its own subtest: a call that gives `government`, `allegiance`, `material_trader`, `technology_broker` and `updated_after` gives each row the five properties of contract 10, with the values `find_stations` gives for the same station; a call that gives one of them alone, with one value, gives that property and none of the four others; a call that gives none, an empty list or a blank `updated_after` gives none of the five; `independent` gives no `allegiance`. T10: each of the five row texts in the two tools names the argument it depends on and ends with the text of the same property of `find_stations`, and no row of the two has a property for the services, the controlling faction, the body or the prohibited commodity. T11: for a page that ran with 17 days, the answer of each of the two tools, of a rare goods search and of an empty page gives `max_age_days` 17 when the call left it out, and does not give it when the call gave 17, each its own subtest; `max_age_days` of `find_ships_and_modules` has no default in the schema, and its text ends `Left out, it is 30.` Then run `go test ./internal/searchtools -count=1 -v -run '^(TestSharedStationFilters|TestSharedStationFilterTexts|TestSharedArgumentsAreTheTables|TestOrderOfRefusals|TestRefusedArgumentsReadNoJournal|TestSearchTextsSayHowANameIsRead|TestRareGoodsTexts|TestRareGoodsSentenceListsWhatIsRefused|TestStationMarketTexts|TestCarrierDockingAccessTexts|TestLargestAnswerFitsBudget|TestLargestAnswersHoldCarrierDockingAccess|TestLargestAnswersHoldTheWarnings|TestDescriptionRules|TestSchemaComesFromDomain|TestEveryPagingToolSaysToKeepTheLimit|TestRowFilterTexts|TestWarningWordsAreTrue|TestUnmappedWarnings|TestFindStationsNewTexts|TestAgeTextsSayAFutureTimeHasNoAge)$'`. The output has a `--- PASS:` line for each of the twenty-one tests, and for `TestSharedStationFilters/visits/find_stations`, `/visits/find_commodity_markets` and `/visits/find_ships_and_modules`, and no `--- FAIL` line.
11. Foreground, timeout 600000 ms; no network. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestRowFieldsHaveFilters|TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestToolsDocumentCoversEveryTool|TestBadArgumentsSendNoRequest|TestInstructionsRules|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestChecks|TestAllIsComplete|TestEveryScenarioHasItsData|TestRecordedCarriersAreMadeUp)$'`. The output has a `--- PASS:` line for each of the thirteen tests; for `TestScenarios/S12/newest` and `/older`; for `TestChecks/S12` with a right answer and at least four wrong ones, among them a rising order, a row without `sort_value`, a `sort_value` that is a text, and a station beyond 50 ly; for a subtest of `TestChecks/M6` whose row has no `material_trader` and one of `TestChecks/P4` whose row has no `technology_broker`, both wrong answers; and for at least four subtests of `TestBadArgumentsSendNoRequest/newest` that name a sort or a visit limit of a station search. It has no `--- FAIL` line. Then read `rowFieldArguments` in `internal/app/row_fields_test.go`: it gives `visits.figure` and `visits.value` the argument `visits` for each of the three station searches, and the five properties of contract 10 their arguments for the two others than `find_stations`.
12. In the output of step 10 (run the tests again if it was not kept), read and record these. The descriptions, printed by `python -c "import json;[print(t,len(json.load(open('internal/app/testdata/schemas/'+t+'.json',encoding='utf-8'))['description'].encode())) for t in ('find_stations','find_commodity_markets','find_ships_and_modules')]"`: each below 4000, `find_stations` above 3655, `find_commodity_markets` above 3969 and `find_ships_and_modules` above 3628. The lines that hold `largest answer:` under `TestLargestAnswerFitsBudget`: each below 70000, `find_stations` above 37800, `find_commodity_markets` above 29700, `find_commodity_markets_rare_goods` above 40700 and `find_ships_and_modules` above 56500, since each now holds on all 25 rows a `sort_value` and seven entries of `visits`, and the last three the five properties of contract 10, all at their widest; `station_market` at 56992, as before.
13. Foreground, timeout 600000 ms for each command; no network. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these three, which do not depend on each other and may run at the same time in one tool call: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe`; the same with `'^TestProcess$/^older$'`; the same with `'^(TestNoTestProgramUsesTheDefaultFolder|TestSearchLiveTestLeavesStateScenariosOut)$'`. The first two have a `--- PASS:` line for every subtest they run, among them one that asks S12 of the built program and requires its check to pass: find it in `cmd/elite-mcp/process_test.go` and record its name. The third has one for each of its two tests. None has a `--- FAIL` line.
14. Foreground, timeout 600000 ms. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. It reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: the work stops for the owner.
15. Foreground, timeout 600000 ms. In `internal/spansh`, find the live test that asks the recorded searches of contract 9 again and the one that compares Spansh's lists of sortable fields with the recorded ones. Run both with one command, `go test ./internal/spansh -count=1 -run '^(<first>|<second>)$' -v -args -live`. It uses the network: at most 30 requests to the real Spansh, read-only, at least a second apart, and no plot. The output has a `--- PASS:` line for both tests and for a subtest of the first for each recorded search, no `--- FAIL` line and no `--- SKIP` line, and the package line starts with `ok`. A field of Spansh's list that the recorded list lacks is logged and is no failure. If the step fails because Spansh answered otherwise than "What was measured" says, report what was sent and what came back.
16. With the program of step 13 still in `bin/` and step 15 finished, foreground, timeout 600000 ms, run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveScenarios$/^S12$' -v -args -live -exe=bin/elite-mcp-dev.exe`. It uses the network: about four requests to the real Spansh through the built program. Never run it without `/^S12$`: another scenario plots a route. The output has a `--- PASS:` line for `TestLiveScenarios/S12`, which logs more than 0 rows, and no `--- FAIL` line and no `--- SKIP` line. A run without the line for `/S12` asked nothing and fails the step. A call that fails once with the words "could not be reached, or is limiting requests" may be run again once.
17. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. Then run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`, `/responses/` or `/requests/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
18. Run each command and compare what it prints.
    - `for f in search spansh searchtools; do sed -n 's#^//[ ]\{0,1\}##p' internal/$f/doc.go | tr '\n' ' ' | grep -c 'visits'; done`: three lines, each `1`. The same for `internal/scenarios/doc.go` with `grep -c 'S12'`: `1`.
    - `for t in find_stations find_commodity_markets find_ships_and_modules; do awk -v h="## .$t" '$0 ~ "^"h{f=1;next} /^## /{f=0} f' docs/tools.md | grep -c 'visits'; done`: three lines, each `1` or more. `grep -c 'shows none of the other nine' docs/tools.md`: `0`.
    - `awk '/^## Sort orders of Spansh no search offers$/{f=1;next} /^## /{f=0} f' docs/features.md | grep -c 'body_name'`: `1` or more, and the same with `grep -c 'marketplace'`. `awk '/^## Row fields no argument filters on$/{f=1;next} /^## /{f=0} f' docs/features.md | grep 'sort_value' | grep -c 'find_ships_and_modules'`: `1` or more. `awk '/^## Left out of the features/{f=1;next} /^## /{f=0} f' docs/features.md | grep -c 'trending_24h'`: `1` or more.
    - `grep -cE '^\| S12 \|' docs/acceptance-questions.md`: `1`.
    - `awk '/^## When the game updates/{f=1;next} /^## /{f=0} f' CLAUDE.md | grep -c 'stations/sortable_fields'`: `1`.
    - `grep -rlE 'shows those three|rowsNeverHaveIt' internal/searchtools`: nothing (`grep` exits 1 then, which is expected).
