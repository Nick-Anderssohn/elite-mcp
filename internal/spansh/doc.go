// Package spansh is the Spansh adapter. It implements search.Source: it turns
// the domain's queries into Spansh requests and Spansh's answers into the
// domain's results.
//
// Spansh accepts almost any request and silently ignores what it does not
// understand, so this package guards the two ways a request can go wrong
// without an error. Every filter is built by the one typed builder for its
// kind (filters.go), in the shape verified against the live service. And no
// value is written into a request unless Spansh's own list for that field
// contains it: the lists are fetched on first use and kept for the life of the
// process. The domain then checks every row of the answer.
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
// between calls, so a new faction is never hidden by a kept miss. A faction
// that must be present is an entry of its own in `minor_faction_presences`,
// `{"name": {"value": [...]}}` with every spelling `SearchedFactionNames`
// gives, beside the state entry and never in it (`factionNamed`), and a
// controlling faction of a system or a station is `controlling_minor_faction`
// (`controlledBy`); a query with no faction writes none of them. No request
// asks Spansh for a faction to be absent, in any shape, since the shapes tried
// were read as present or in control: no builder writes a `not`, an `exclude`,
// a comparison other than `<=>` or a value that starts with `!`, which
// `TestNoGoldenRequestAsksForAbsence` holds over every golden body and
// `TestAbsentFactionsNeverReachSpansh` over a search with and without absent
// factions. The decoder reads a faction entry whole, its pending and
// recovering states among them, and a station row's
// `controlling_minor_faction`.
//
// # Powers, Powerplay roles and station services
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
// A station's service is one entry of the `stations` filter, `{"type":
// {"value": [...]}, "services": {"value": ["<service>"]}}`, built by
// `stationOffering` and met by one station, its types those of the `stations`
// list less the types of fleet carriers and settlements, both of which must be
// in it (`allowedTypes`, whose error names the list a type is missing from),
// and one service, since what several mean in one entry is not settled.
//
// A system row decodes `power_conflict_progress` always, and the stations its
// record embeds, whose services are plain strings, only for a search with a
// station service (`decodeSystems`), so no other search fails on them; a body
// row decodes its system's `system_power_state` and
// `system_controlling_power`. `TestRecordedPowerListFitsTheBounds`, and
// `TestLiveSystemLists` on the real list, hold the `power` list to at most
// `search.MaxPowers` names of at most `search.MaxPowerNameChars` characters
// and to the names of `controlling_power`, and
// `TestRecordedSystemRowsNameNoPlayersStation` holds every station a recorded
// system answer embeds to a made-up name that starts with `Example`, the
// game's `Hutton Orbital` apart, since a station of a colony carries a name a
// player chose.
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
// `comesFromHere` writes with nothing to set, so neither mark is ever sent as
// `false`, beside the `market_updated_at` range of the window, the `type`
// list, the sort by distance and the station filters the query asks for; a
// query without its window is the caller's bug, as a market query's is. The
// filter of a named commodity stays `market`, in its own shape, so its request
// has no new key.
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
// `search.StationQuery.ReadsProhibitedCommodities`), as the market is read
// only for a search that asks about it, so no other search fails on either. A
// prohibited name empty or only spaces is left out; a row without the key, or
// with an empty list, has none, which never means the station prohibits
// nothing; a list of another shape is a `*search.SourceContractError` naming
// the part. The recorded searches `station_market_daedalus` and
// `station_market_abraham_lincoln`, with the station name lookups of the two
// names, replay through the service and the adapter, and a row of another
// name and an answer with no row are served from answers already in the set.
//
// # Tests, HTTP and recorded answers
//
// A test that proves an error is or is not a contract error finds one with
// `errors.As`, never a type assertion. Makes its HTTP calls through
// `upstream`. Its recorded answers and golden request bodies are in
// `internal/spansh/testdata/replay`, whose manifest says how each was recorded
// or edited.
package spansh
