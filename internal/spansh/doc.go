// Package spansh is the Spansh adapter. It implements search.Source: it turns
// the domain's queries into Spansh requests and Spansh's answers into the
// domain's results.
//
// Spansh accepts almost any request and silently ignores what it does not
// understand, so this package guards the three ways a request can go wrong
// without an error. Every filter is built by the one typed builder for its
// kind (filters.go), in the shape verified against the live service. And no
// value is written into a request unless Spansh's own list for that field
// contains it: the lists are fetched on first use and kept for the life of the
// process. And no search is sorted by a field but distance and a commodity's
// price unless Spansh's list of sortable fields contains it (see "Sort
// orders"). The domain then checks every row of the answer, and their order.
//
// It owns the mapping between the domain's closed sets and Spansh's strings
// (vocab.go), and nothing else names a Spansh string.
//
// In full, it is the Spansh adapter; implements `search.Source`. Owns the
// mapping between the domain's closed sets and Spansh's strings, in which a
// criminal security level is sent as its new name and, while Spansh's list
// still holds it, its raw game text key after it, and read from either, a new
// name gone from the list refusing the search as a renamed value does, builds
// every filter with the one typed builder for its kind, the station name
// filter with every spelling `SearchedStationNames` gives in one request,
// writes no value Spansh's own list for its field lacks, keeps the value lists
// and system lookups for the life of the process, and decodes answers into the
// domain's types.
//
// # Minor factions
//
// `FindFactionNames` asks Spansh's minor faction name lookup and keeps nothing
// between calls, so a new faction is never hidden by a kept miss. One faction
// must meet all of an entry of `minor_faction_presences`, and each entry may
// be met by another faction. So what a query asks of one faction
// (`search.SystemQuery.AsksOfOneFaction`) stands in one entry, the first
// (`factionMeeting`): `"state"`, `"government"` and `"allegiance"`, each
// `{"value": [...]}`, `"influence"` as a range of fractions, `{"comparison":
// "<=>", "value": [0.4, 1]}`, an open end 0 or 1, since one written as
// `{"min", "max"}` finds nothing, and, when the query names factions, `"name"`
// with every spelling of each that may meet them
// (`search.SystemQuery.SearchedConditionFactions`). After it a faction that
// must be present has an entry with its name alone, `{"name": {"value":
// [...]}}` with every spelling `SearchedFactionNames` gives (`factionNamed`),
// and a controlling faction of a system or a station is
// `controlling_minor_faction` (`controlledBy`); a query with no faction writes
// none of them. No request asks Spansh for a faction to be absent, in any
// shape, since the shapes tried were read as present or in control: no builder
// writes a `not`, an `exclude`, a comparison other than `<=>` or a value that
// starts with `!`, which `TestNoGoldenRequestAsksForAbsence` holds over every
// golden body and `TestAbsentFactionsNeverReachSpansh` over a search with and
// without absent factions. The decoder reads a faction entry whole, its
// pending and recovering states among them, its government in Spansh's own
// word and as the domain's value, and a station row's
// `controlling_minor_faction`.
//
// A faction's governments and allegiances are two more keys of the combined
// `minor_faction_presences` list, beside its states (`fieldFactionGovernment`,
// 11 words, and `fieldFactionAllegiance`, 5), and are mapped by the names a
// station's government and a system's allegiance have
// (`factionGovernmentNames`, `factionAllegianceNames`). Independent is a word
// like any other there. The list's `name` key is empty and is never read.
//
// # Body names
//
// `FindBodies` asks Spansh's body name lookup, `/api/bodies/field_values/name`,
// which sits among the body value lists and is not one: it answers a name with
// at most 20 records of bodies of names like it in `min_max`, each with its
// `id64`, which is read as a whole number since it can pass 2^53. No record and
// no name is no body and no error; names without records, and a record without
// a name or an id, are a contract error. Nothing is kept between calls, as for
// a station's name.
//
// A body and a star search ask with `"name": {"value": ["<name>", ...]}`
// (`bodyNamed`), every spelling `SearchedBodyNames` gives. It is always a list,
// also for one name: Spansh reads one string as words and finds every body
// whose name holds them. A station search asks with `"body_id64": {"value":
// [<id>, ...]}` (`anyID`), the ids of `NamedBodies` as whole numbers, since
// Spansh ignores a filter on a station's `body_name`; the row's `body_name` is
// still what verification reads. A `BodyName` with no id is the caller's bug.
//
// # Powers, Powerplay roles, control figures and a system's station
//
// The value lists it reads include the systems search's `power`, the names of
// a system's whole list of Powers, and `stations`, whose `type` and `services`
// keys are read as two lists, and the bodies search's `system_power_state` and
// `system_controlling_power`. A system's Powers are asked with `"power":
// {"value": [...]}` through the group builder, and a body's system with
// `system_power_state` and `system_controlling_power`, each checked against
// its own list; a Power that the Power vocabulary's list, the systems search's
// `controlling_power`, holds and the filter's own list lacks is a contract
// error (`powersListed`), and no search is sent. A role is asked by the rule
// `search` holds: reinforcement with `controlling_power` holding the Power;
// undermining with `controlling_power` holding every other name of Spansh's
// list, since Spansh has no "not"; each of the two with `power_state` holding
// every state but Unoccupied unless the query names states of its own; and
// acquisition with `power_state` holding Unoccupied and `power` the Power. A
// group is never written with no value, so undermining when the list holds no
// other Power sends no search and answers with an empty page
// (`errNoSystemCanMatch`).
//
// The three figures of a Power's hold on a system are asked with
// `power_state_control_progress` (`controlProgressBetween`), the percent of the
// query as Spansh's fraction, and `power_state_reinforcement` and
// `power_state_undermining` (`controlPointsBetween`), each a `<=>` range whose
// open ends are -999999999 and 999999999, since the progress can be below 0 and
// above 1. No system without a controlling Power is found by one.
//
// What a query asks of one station of a system
// (`search.SystemQuery.AsksAboutStation`) is one entry of the `stations`
// filter, `{"type": {"value": [...]}, "name": {"value": [...]}, "services":
// {"value": ["<service>"]}, "distance_to_arrival": {range from 0},
// "large_pads": {range from 1}}`, the type always and the rest only when
// given, built by `stationMeeting` and met by one station, its name in every
// spelling `search.SystemQuery.SearchedStationNames` gives, its types those of
// the `stations` list less the types of fleet carriers and settlements, both
// of which must be in it (`allowedTypes`, whose error names the list a type is
// missing from), and one service, since what several mean in one entry is not
// settled. Some records, such as some megaships', say `has_large_pad` and give
// no `large_pads`, so a system whose only such station is one of them can be
// missing from a search by the large pad, which the text of
// `station_large_pad_only` says; whether an entry honours `has_large_pad` was
// not measured.
//
// A system row decodes `power_conflict_progress` always, and the stations its
// record embeds, whose services are plain strings, only for a search that asks
// about a station (`decodeSystems`), so no other search fails on them; a body
// row decodes its system's `system_power_state` and
// `system_controlling_power`. `TestRecordedPowerListFitsTheBounds`, and
// `TestLiveSystemLists` on the real list, hold the `power` list to at most
// `search.MaxPowers` names of at most `search.MaxPowerNameChars` characters
// and to the names of `controlling_power`, and
// `TestRecordedSystemRowsNameNoPlayersStation` holds every station a recorded
// system answer embeds to a made-up name that starts with `Example`, the
// game's `Hutton Orbital` and `Abraham Lincoln` apart, since a station of a
// colony carries a name a player chose.
//
// # The government and the primary economy of a system
//
// The systems search has a `government` list of its own
// (`fieldSystemGovernment`), at another path than the stations search's
// (`fieldGovernment`) and without its Engineer, Megaconstruction and Private
// Ownership, and a `primary_economy` list (`fieldPrimaryEconomy`), both simple
// lists. The government mapping is `systemGovernmentNames`, the names of
// `governmentNames` for `search.AllSystemGovernments`, so
// `search.GovernmentCriminal` is `Anarchy` in both searches; the economy
// mapping is `economyNames`. A system search writes `"government": {"value":
// [...]}` and `"primary_economy": {"value": [...]}` through the group builder,
// only for a field the query gives, two values meaning either, each value
// first checked against its list by `mapped`. A system row keeps Spansh's own
// word for each, mapped or not, and holds beside it the domain's value, empty
// for a missing key and for a word the mapping lacks. The recorded search
// `criminal_extraction_or_refinery`, a case of `systemCases`, holds both
// filters.
//
// # Values Spansh no longer lists
//
// A mapped string missing from Spansh's list, a criminal level's raw key
// apart, is a `*search.SourceValueMissingError`, which `missingValue` builds
// for each of its four callers; only `mappedEach` and the check of a module's
// class give it the domain's value, since the checks of a station's type and
// of the star type are of strings the caller may have named no value for, and
// `roleValueMissing` makes the value the role when a role's own Powerplay
// state is the one missing; a missing service's, through `mappedEach`, names
// the service.
//
// # Rare goods
//
// A search for the stations rare goods come from is asked with the
// `marketplace` filter, the combined field Spansh lists beside `market`, in
// its one verified shape, one entry holding both marks, `[{"is_home_station":
// {"value": true}, "is_rare": {"value": true}}]`, which its builder
// `comesFromHere` writes with no way to set either, so neither mark is ever
// sent as `false`. What `search.StationQuery.RareGood` narrows the search to
// stands in that same entry, so that one good must meet it all: `"commodity":
// {"value": ["<name>"]}`, the name checked against the commodity list, and the
// ranges `supply` and `buy_price`, each only when given. The filter goes
// beside the `market_updated_at` range of the window, the `type` list, the
// sort and the station filters the query asks for; a query without
// its window is the caller's bug, as a market query's is. The filter of a
// named commodity stays `market`, in its own shape, so its request has no new
// key.
//
// A market entry decodes with its two marks, `is_rare` and `is_home_station`,
// true when the key is true and false when it is absent, Spansh writing
// neither as false, and a row's rare goods are decoded only when the search
// asks for them (`selection.homeRareGoods`). The recorded rare goods search,
// `rare_goods_near_sol`, and its negative case, its body with the filter under
// the unknown key `marketplaces` (`requests/raw/marketplace_misnamed.json`,
// answered with `responses/stations/rare_goods_filter_ignored.json`), are
// replayed on a clock of their own, the time the search was sent, which the
// manifest's note gives, and not on its `recorded_at`.
//
// # Price limits
//
// A price is a range inside the entry of the offer it is about, never an entry
// of its own, which another offer of the station could meet: `buy_price` beside
// `supply`, or `sell_price` beside `demand`, in the one `market` entry
// (`marketFields` pairs them by side); `price` beside `name` in each `ships`
// entry; and `price` beside `name`, `class` and `rating` in a `modules` entry.
// A most to pay is sent as `{"comparison": "<=>", "value": [1, <most>]}`, so
// that Spansh finds no offer listed at 0, and a least to be paid as `[<least>,
// 999999999]`. A query with no limit writes no price, so its request is what it
// was.
//
// # One station's market
//
// The whole-market search of `search.Service.StationMarket` is the station
// search by name that `find_stations` sends for `station_name`, every spelling
// in the `name` filter, nearest first, with a page of one row (`size` 1): no
// new filter, list or request shape, and no value written that is not checked
// as today. A row's whole `market`, each entry with its `category` and its two
// marks, in Spansh's order, is decoded only when the selection asks for the
// whole market (`selection.wholeMarket`, the query's
// `search.StationQuery.WholeMarket`), and the row's `prohibited_commodities`,
// a list of objects with a `name`, only when it asks for the prohibited goods
// (`selection.prohibited`, from `search`'s one rule,
// `search.StationQuery.ReadsProhibitedCommodities`, which holds for the
// whole-market query and for a query with a prohibited commodity), as the
// market is read only for a search that asks about it, so no other search
// fails on either; only the whole-market query reads the whole market. A
// prohibited name empty or only spaces is left out; a row without the key, or
// with an empty list, has none, which never means the station prohibits
// nothing; a list of another shape is a `*search.SourceContractError` naming
// the part. The recorded searches `station_market_daedalus` and
// `station_market_abraham_lincoln`, with the station name lookups of the two
// names, replay through the service and the adapter, and a row of another
// name and an answer with no row are served from answers already in the set.
//
// # Station filters, row facts and the notes of unmapped values
//
// It maps a station's government (`governmentNames`) and type
// (`stationTypeNames`) to Spansh's names: `search.GovernmentCriminal` to
// `Anarchy` alone, Spansh's and the game's symbol's name for the government
// the game has shown as Criminal since its update 4.5.0.0, with no second
// spelling until Spansh lists one, and every other government and type to its
// own words with capitals and spaces; the types of fleet carriers and
// settlements are not station types. It reads two more station value lists:
// `government`, a simple list, and `prohibited_commodities`, a combined list
// read under its key `name`, which backs `search.VocabProhibitedCommodity`. A
// station search writes these filters, each by its typed builder and only for
// a field the query gives: `"government": {"value": [...]}`, every mapped name
// of `Governments`, two values meaning either; `"allegiance"`, which the next
// paragraph describes; the one `type` group, which with `StationTypes` holds
// every type of Spansh's list that `search.StationQuery.IncludesStation`
// admits, each asked type first checked against the list as a mapped value is,
// and without them is what it was; `"prohibited_commodities": [{"name":
// {"value": ["<name>"]}}]`, written by `eachRequired` with the name
// `search.Service` resolved; and `"updated_at": {"comparison": "<=>", "value":
// [<from>, <to>]}` from the window of `UpdatedAfter`
// (`search.StationQuery.UpdatedWindow`) by `updatedWithin`, so the range never
// reaches outside the window rows are verified against; a query with an
// `UpdatedAfter` and no window is the caller's bug. The body, the star and the
// system search write `updated_at` in the same way, all four through
// `updatedSince`. A mapped government, allegiance or asked type the list lacks
// is a `*search.SourceValueMissingError` naming the value, and no search is
// sent.
//
// The stations search has an `allegiance` list of its own
// (`fieldStationAllegiance`). Its words are asked as `"allegiance": {"value":
// ["Federation", ...]}`, each checked against it (`stationAllegianceNames`),
// and `search.AllegianceIndependent`, which asks for a station with none, as
// `"allegiance": {"value": null}` (`noAllegiance`), a shape of its own type
// (`allegianceFilter`) since the group builder writes `[]` for no value, which
// Spansh does not read so. It has no word in the mapping: Spansh's
// `Independent` finds the two stations that hold it.
//
// Every station row decodes, whatever the query, its `government` through the
// mapping, its `allegiance` through the systems' allegiance mapping, its
// `body_name` as written and its type through the type mapping, each empty for
// a value the mapping lacks. An `allegiance` the mapping lacks, as it does
// `Frontline Solutions`, is kept in Spansh's word in
// `search.Station.UnknownAllegiance`, so that it is never taken for a missing
// one.
//
// A search notes, on its page's `Unmapped`, each value of the list of a
// covered filter it sends that the mapping lacks, read from the list the
// client already holds, so no request is added. The covered lists, and only
// they, are the nine of `coveredLists`: a system search's `allegiance`,
// `security`, `power_state`, `government` and `primary_economy`, a body
// search's `system_power_state`, and a station search's `government`,
// `material_trader` and `technology_broker`; station services, body signals,
// station types, star kinds, ring types, module ratings, genera and a
// station's `allegiance` are not covered, the last since `Frontline
// Solutions`, which two stations have, would warn on every search by
// allegiance; `TestLiveValueLists` logs a word of it the mapping lacks. Nor
// are a minor faction's government and allegiance, whose words the mappings
// lack `TestLiveSystemLists` logs. The note is made by `noteUnmapped` where
// each covered filter is built, after its values were checked, never in
// `mapped` or `mappedEach`, under the query field's Go name: `Allegiances`,
// `Securities`, `PowerStates` when the caller named states, `PledgeRole` when
// they are a role of reinforcement or undermining, none for acquisition,
// `Governments` and `PrimaryEconomies` of a system search,
// `SystemPowerStates`, and `Governments`, `MaterialTraders` and `TechBrokers`
// of a station search, in the order of the filters, a list with no such value
// giving none. A value any spelling of the mapping holds, a criminal level's
// raw key among them, is never noted. `TestLiveCoveredLists` logs each covered
// list of the real Spansh, by the same function, and fails only when a list
// cannot be fetched or decoded.
//
// The station filters are written the same whatever offer a query asks for
// beside them, a commodity, rare goods, ships or modules
// (`TestStationFiltersJoinEverySearch`).
//
// The recorded searches `prohibited_narcotics`, a case of `stationCases`, and
// `criminal_surface_since`, replayed on a clock of its own, the time it was
// sent, which the manifest's note gives, as the rare goods search is, hold the
// four filters, and their rows `government`, `allegiance` and `body_name`.
//
// # A body's type and a star's classes
//
// A body search with a `BodyType` writes `"type": {"value": ["<type>"]}`, the
// name of `bodyTypeNames` checked against Spansh's bodies type list, which a
// star search always writes with `Star`. A star search writes
// `"spectral_class"` and `"luminosity_class"` as groups of exact classes, two
// values meaning either, each checked against the list of the same name
// (`fieldSpectralClass`, 220 values on 2026-12-26, and `fieldLuminosityClass`,
// 25), which also back `search.VocabSpectralClass` and
// `search.VocabLuminosityClass`.
//
// # Filters on what a row shows
//
// The recorded searches of `rowFilterCases` hold the price limits, the
// allegiance both ways, a body's type, the two classes, the time of a record,
// what one faction must meet, of any faction and of one of two named, the
// three control figures and what one station of a system must meet. Each
// replays on a clock of its own, the time it was sent, and the live tests ask
// the same again. `TestIgnoredRowFilterIsCaught` answers a search by each such
// filter with a recorded answer that breaks it, and wants it refused.
//
// # Who may dock at a fleet carrier
//
// A station row's `carrier_docking_access` is read on every row of every
// station search, the whole-market one included, through `dockingAccessNames`,
// one name of Spansh's a word: `All`, `Friends`, `Squadron`,
// `Squadron Friends` and `None`, matched exactly. A missing key, a null, an
// empty string and a name the mapping lacks all hand on nothing, never
// `search.DockingUnknown`, which `search` alone decides, as it decides that
// only a fleet carrier has an access; a value that is not text is a
// `*search.SourceContractError`. The key is never sent: no builder writes a
// filter for it, since Spansh's would leave out every other station and every
// carrier with no value, so `search.Service` leaves carriers out itself and
// hands the adapter a query without them, and the adapter reads no list of the
// query's. No value list of it is fetched, kept or covered, so it gives no
// warning of unmapped values; `TestLiveCarrierDockingAccess` instead fetches
// Spansh's list and fails on a value the mapping lacks, and fails when no
// carrier of its search has a known access. The hand-written answer
// `responses/stations/carrier_docking_access.json`, which answers no route,
// holds a made-up carrier for each case, and `TestRecordedCarriersAreMadeUp`
// holds every fleet carrier of a recorded station answer to a made-up name and
// ids, since a carrier is a player's own.
//
// # Genera
//
// It maps each genus of organic life (`search.Genus`, the game's English name
// in lower case) to Spansh's own name for it (`genusNames`), one name a genus
// and no second spelling, written exactly as Spansh's list spells it, since
// Spansh matches a name only in its own case: `bacterium` to `Bacterial`,
// `frutexa` to `Shrubs`, `amphora` to `Amphora Plants`. It reads the bodies
// search's `genuses`, a simple list, which held those 21 names and no name for
// Radicoida on 2026-12-14. A body search with `Genera` writes `"genuses":
// {"value": [...]}` through the group builder, every mapped name in the
// query's order, two values meaning either, each checked against the list
// first by `mapped`, so a name the list lacks is a
// `*search.SourceValueMissingError` naming the genus and no search is sent; a
// query with no genera writes no such filter. A row's `genuses`, a list of
// objects each with a `name`, is decoded only for a query that reads genera,
// `search`'s one rule `search.BodyQuery.ReadsGenera`, which holds for a query
// with genera and for one with a biological signal filter (`decodeBodies`'s
// second argument), so no other search fails on it: each name through the
// mapping read the other way, each genus once, in Spansh's order, a name the
// mapping lacks left out; a missing, null or empty list gives none, and a list
// of another shape is a `*search.SourceContractError` naming the row.
// `genuses` is not a covered list, so no note is made for it; instead
// `TestLiveBodyLists` fails on a name of Spansh's list that `genusNames` lacks,
// as on a mapped name the list lacks. The recorded search
// `genera_bacterium_or_fungoida`, the bodies within 50 ly of Sol with
// Bacterium or Fungoida, replays through the service and the adapter, and its
// copy with every row's genera edited, `genera_filter_ignored`, shows that
// verification catches a genus filter Spansh ignored.
//
// # Sort orders
//
// Spansh skips a sort key it does not know, with status 200 and no error, and
// sorts by the next one. So a field is asked for only while Spansh's own list
// of sortable fields holds it, and `search` checks the order of every page.
//
// What every sorted search shares is in `sort.go`, what is a station search's
// own in `station_sort.go`, and what is a body and a star search's in
// `body_sort.go`. `systemSortFields` maps each order of a system search
// (`search.SystemOrder`) to Spansh's field and to the way the field's key is
// read from a row. `sortKeys` is the one place the two keys of a sort are
// written: `[{"<field>": {"direction": "desc"}}, {"distance": {"direction":
// "asc"}}]`, the direction asked for in the first and always nearest first in
// the second; by distance, one key, `asc` or `desc`. It asks the list for the
// field before it writes it, and a field the list lacks is a
// `*search.SourceOrderMissingError`, with no search sent.
//
// Each kind of search has a mapping of its own, though the fields of two can
// have one name: an order added to one touches no other. A station search's
// (`search.StationSort`) is `stationSortFields` for the orders by a field of a
// row's own, `stationEntryFields` for those that take a name, and
// `marketSortField` for the two by a figure of the query's commodity, `price`
// and `quantity`, whose field depends on the side of the trade:
// `market_buy_price` or `market_sell_price`, and `market_supply` or
// `market_demand`. `stationOrderOf` picks the one a query is by.
//
// A body search (`search.BodyOrder`) and a star search (`search.StarOrder`) are
// two searches over one kind of record, so they share one table,
// `bodySortFields`, the reading of a row and the list of sortable fields, which
// is asked for once between them. Which orders each offers is the domain's list
// of that search: `recordSort` turns a star's order into the body's of the same
// name, and `bodyOrderOf` gives its field. The sort keys `signal` and
// `ring_signal` are not the names of the filters and value lists, `signals` and
// `ring_signals`: a wrong key would be skipped without an error.
//
// A field Spansh sorts by one named entry of a list for, an economy's share or
// a commodity's figure, has the shape `[{"economies": [{"name": "Refinery",
// "direction": "asc"}]}, {"distance": {"direction": "asc"}}]`, which `byEntry`
// alone writes, whatever the name is of. The name is checked first against the
// list of its vocabulary, `economies` for `search.VocabEconomy`, a simple
// list, or `market` for a commodity, so none Spansh does not list is sent. By
// price, in either direction, the key stands alone with no second one and the
// list of sortable fields is not asked for, as it was before there were other
// orders.
//
// The five orders of a body record that take a name are of that shape too:
// `materials`, `atmosphere_composition`, `solid_composition`, `signal` and
// `ring_signal`. Their names come from the value lists `materials`,
// `atmosphere_composition`, `solid_composition` and `ring_signals`, and the kinds
// of surface signal from `signals` less the names of `ring_signals`
// (`vocabWithout`), since that list mixes both. `sortNameListed` checks the name
// of every order that takes one, whatever the search.
//
// The lists are `GET /api/systems/sortable_fields`, `GET
// /api/stations/sortable_fields` and `GET /api/bodies/sortable_fields`, each
// `{"fields": [{"field": "<name>", "type": "<type>"}, ...]}`: the names stand
// under `fields` and not under `values`, so none is a value list or one of
// `listFields`. Each is asked for by the first order of its kind of search but
// distance and price of the process, before its search, and kept by its path as
// the value lists are kept: one request for all callers, and an answer that
// fails, does not decode, lists nothing or holds an entry with no name is not
// kept. A search by distance or by price never asks for one. A `sortableList`
// is one kind of search's list, so that another kind can join with its own.
//
// What a row was sorted by, its `search.SortValue`, is read by
// `decodeSortValues` from the key Spansh sorted by and from no other field of
// the row, for a search by any order but distance and price alone, so no other
// search can fail on a key that only sorting needs, such as `body_count` or
// `region`. A missing key, null, an empty word and an empty list are no value;
// 0 is one. Spansh gives none of the three control figures of a system no
// Power controls, so such a row has no value there, whatever
// `search.SystemInfo` holds. A word is Spansh's own, never the domain's for
// it, so a station's `government` is `Anarchy` there and `criminal` on the
// row; the control progress and a faction's influence are Spansh's fraction
// times 100; a list of words, `power` or `system_power`, gives the entry
// Spansh sorts by, the lowest by its bytes when ascending and the highest when
// descending. By one entry of a list, `readEntry` finds the first of that name
// in the row's list, `economies` or `market`, and takes its figure; a list
// without the entry, and an entry without the figure, are no value. A key of
// another type is a `*search.SourceContractError` that names the row.
//
// Of a body record, the value is read from Spansh's own row
// (`decodeBodySortValues`) and never from the decoded one, whose fields turn a
// missing gravity into 0 and drop a kind of signal the domain lacks. It is read
// first, so that a sort key of another type names its row. Spansh gives a ring's
// and a belt's radii in metres and `axis_tilt` in radians, which are read as
// kilometres and degrees; every other figure is as Spansh gives it, a share above
// 100, which a few records hold, too. `rings_inner_radius` and its like are read from the
// row's `rings` and `belts`, `signal` from `signals` and `ring_signal` from the
// `signals` of each ring. Where there are several rings, belts or entries of one
// name, Spansh goes by the lowest when ascending and the highest when descending
// (`numberEnd`); a ring without the mineral, and an entry without the figure, do
// not count, and with none left there is no value. Spansh orders a share rounded
// to four decimals; the value is the one it shows, and `search` allows for it.
//
// A field counts as one Spansh can sort by only when a live search by it, in
// each direction, gave rows that stood in order: that Spansh lists it, or that
// the search gave no error, shows nothing. The orders were chosen so on
// 2026-12-27, and a field Spansh adds is tried so before it gets one. What was
// seen then of the values: an economy's share is no percentage, since Spansh's
// own list gives shares up to 999; a few records hold what cannot be, a share of
// ice, metal or rock above 100 and a station's record dated 2198, and a row
// gives what the record holds; and gravity, temperature and arrival distance are
// sorted as finely as they are shown.
//
// The recorded lists are `responses/sortable_fields/systems.json`,
// `stations.json` and `bodies.json`, and `sortedSystemCases`,
// `sortedStationCases`, `sortedBodyCases` and `painiteStars` are the recorded
// sorted searches. The rows of the third and the fourth, with one of the older
// star answers, hold between them a value for each of the 50 orders of a body
// search and the 34 of a star search (`measuredBodySorts`,
// `measuredStarSorts`). The rows of the first hold between them a value for
// each of the 25 orders of a system search. Of the 42 of a station search and
// `quantity`, each has a recorded row, among all the station answers, that it
// is read from (`TestStationSortValues`), but `carrier_name`, whose row is made
// up in the test, since no real carrier may be recorded.
// `TestEverySortableFieldIsCovered` holds every field of a recorded list to be
// an order of each tool of its kind, by the adapter's own mapping, or to stand
// with a reason in the table of `docs/features.md`, "Sort orders of Spansh no
// search offers", never both and never neither; `price` and `quantity` each
// stand for two fields. `compareSortable` compares a recorded list with
// Spansh's of today: a field an order uses that is gone is a failure, and a new
// field, or a field with a reason that is gone, a note;
// `TestLiveSortableFields` makes the comparison. `TestLiveSortedSystems` asks
// the real Spansh for one order of each kind of value, and
// `TestLiveSortedStations` for each recorded station search again;
// `TestLiveSortedBodies` asks for seven orders of the bodies and the stars. A
// kind of search joins the check and the comparison by its recorded list and
// its tools in `sortedKinds`.
//
// # Visit figures
//
// A limit on one of a station's visit figures (`search.VisitLimit`) is a range
// under the figure's own name, `"visits_6h": {"comparison": "<=>", "value":
// [5, 20]}`, an open least sent as 0 and an open most as `search.MaxVisits`,
// 999999999 (`visitsBetween`). Spansh finds no station without the figure by
// such a range. It is written beside any offer the query asks for, and only
// for a figure the query limits.
//
// The figures a query's limits name are read from each row by `decodeVisits`
// into `search.Station.Visits`, a figure Spansh does not give left out and
// never read as 0; `search` checks and trims them. No other search reads them,
// so a figure Spansh writes otherwise one day fails only a search that limits
// or sorts by it, and never a plain one or that of one station's market.
//
// Seen on 2026-12-27, and documented by Spansh nowhere: only stations with 20 or
// more visits in 24 hours had a `trending_24h`, 71 of 1,577; and the system
// search was refreshed about once an hour, over the one interval watched. The
// station search was not watched.
//
// # Route plots
//
// `StartRoute` starts a plot of Spansh's exact plotter and `RoutePlot` asks
// after one (route.go). When to do either, what a plot that runs holds back
// and whether a finished route is the one asked for are `search`'s.
//
// The start is a form, `POST /api/generic/route`, with the same 22 fields
// whatever is asked for (`routeForm`): the two systems by id, the figures of
// the ship, the settings, a yes or no as `1` or `0`. `base_mass` is the unladen
// mass and `internal_tank_size` together, the second always sent as 0.63, since
// the plotter takes that tank off the mass again. `algorithm` is always sent:
// without it the plotter takes another style than `search`'s default.
// `injection_multiplier` is 2 without injections. `max_time` has no effect, and
// `via`, which has none either, is not sent. The plotter keeps no value lists,
// so a style (`routeStyleNames`) and a grade (`injectionStrengths`) are checked
// against none; the echo shows what it made of them.
//
// A start is sent once. The answer, 202, holds the id of the job in `job`. What
// a failed start means is `upstream.MayHaveTaken`'s to say, and `startFailure`
// makes a `*search.RouteStartError` of it: it never left; it was refused, with
// the status of any 4xx, a 429 among them, which alone sets `RetryLater`; or,
// for everything else, its answer was lost and Spansh may be plotting. An answer
// with no `job`, or with one that is not a `search.ValidPlotID`, is a lost one.
// No failed start is a contract error, so none says that Spansh's format
// changed.
//
// The question is `GET /api/results/<id>`, the id one escaped part of the path,
// and only a `search.ValidPlotID` is ever asked after. It is retried as every
// other GET is. A 404 is `search.PlotNotKnown`, as Spansh's other plotter
// answers an unknown id; `TestLiveUnknownPlot` asks the real one. Any other
// failure is read as a search's is.
//
// An answer that shows the plot to have ended and cannot be read beyond that
// gives its error inside a `*search.UnreadablePlotError`: one that is
// `completed` and breaks the contract, and one over the size cap, since the
// answer on a plot that runs is short.
//
// `decodeRoutePlot` reads the answer (route_decode.go) by its `state`:
// `unstarted` and `started` run, `completed` has ended, and any other, or none,
// is a `*search.SourceContractError`. Of an ended plot, `incomplete` is read
// first: when it is true there is no route, only the `reason`, and `jumps`,
// which then holds a partial route, is never decoded. A route needs every key of
// each jump but the coordinates, a name and an id, and an echo that is whole,
// since a `has_neutron` or a setting read as false because it was missing would
// hide what the check in `search` looks for. The echo, `parameters`, writes a
// yes or no as true or false, or as 1 or 0, an id as a string, and an end of the
// route as an object or as its id alone; `updated_at`, when the plot ended, is
// UTC without saying so. The echo of a plot that runs or found no route is left
// out when it cannot be read.
//
// `has_neutron`, `must_refuel` and `must_inject` say what to do in a system
// before the next jump, `distance` and `fuel_used` are those of the jump that
// arrived, and `is_scoopable` says nothing of either end. The rows are handed on
// as Spansh gives them; `search` counts them.
//
// The recorded plot, of 2026-12-26 from Sol to Maia for a made-up ship, answers
// in `responses/route_starts` and `responses/route_plots`, where its variants
// were edited by hand, as the notes of its two routes in the manifest say. A
// plot keeps Spansh busy for most of a minute, so no test of this package starts
// one.
//
// # Tests, HTTP and recorded answers
//
// A test that proves an error is or is not a contract error finds one with
// `errors.As`, never a type assertion. Makes its HTTP calls through
// `upstream`. Its recorded answers and golden request bodies are in
// `internal/spansh/testdata/replay`, whose manifest says how each was recorded
// or edited.
package spansh
