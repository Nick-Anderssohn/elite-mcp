// Package search is the search domain: what a search is, independent of any
// data source and of MCP. It owns the query and result types, the closed
// vocabularies, every limit and default, validation, name matching, the check
// that a source's results satisfy the query, the typed errors, and the Source
// interface a data source implements.
//
// In full, it is the search domain: query and result types, the distance
// between two systems, closed vocabularies, every limit and default,
// validation, the check that results satisfy the query, typed errors, and the
// `Source` interface a data source implements. Matches names through `match`.
// It also owns what a route request is, the check of a plotted route and the
// record of the plots that run (see "Route plots"), and the rules of the ship a
// route is plotted for (see "The ship of a route"), whose ranges and optimal
// masses it asks `jumprange` for.
//
// # Reading typed names
//
// A typed name of each of the seventeen open vocabularies with a list is read
// as typed alone: `resolveName` finds a name of the source's list only as
// `match.Match` does, equal once case, spaces and punctuation are set aside,
// and a final `s` dropped or an abbreviation written out finds none. A name
// the list lacks is an `*UnknownNameError`, built by `refusal`, that holds the
// name as typed, the count of its list in `ListSize`, and its closest names in
// `Suggestions`, each once, ranked in five steps: the names that fit once a
// final `s` is dropped from each word of both (`match.MatchDroppingS`); for a
// module's name alone, the name found by its abbreviations written out through
// the function the `Service` was given through `WithModuleAbbreviations`, a
// `search.Option` that `NewService` takes after its two arguments; the closest
// names by letters (`match.Match`); the names that share a word with it
// (`match.SharingWords`); and, for a module's written-out name, its closest
// names by letters and then the names that share a word with it. Letters come
// before words, and ranking is not reading: no name so ranked is searched for.
// A list of at most `MaxNamesListed`, 200, names is given whole in `Listed`,
// with at most `MaxSuggestions` closest names; a longer list is held back,
// `Listed` nil, when between one and `MaxWordMatches`, 25, of its names fit by
// an `s` or share a word, and `Suggestions` is then exactly those, all of
// them; otherwise it too is given whole.
//
// `nameResolver` resolves a call's names list by list, in the order the
// service resolves them, each list fetched once, and gathers every unknown
// name, a name typed twice once, so that a call is refused once, with one
// `*UnknownNamesError` that holds them all in order and whose `Unwrap` lets
// `errors.As` find the first; no search is made for it.
//
// A station's name and a system's are never read so: `resolveStationName` and
// `resolveSystem` drop no `s` and write out no abbreviation, and an unknown
// station is an `*UnknownNameError` for `VocabStation` with the lookup's own
// names, no `Listed` and a `ListSize` of 0. A station name is resolved to
// every spelling the source's lookup returned that matches it, the first in
// `StationName` and all of them in `StationSpellings`, which only `Service`
// fills in; `StationQuery.SearchedStationNames` is the one rule the adapter
// and the verification read, and gives the one name of a query only
// `Normalize` prepared.
//
// # Body names
//
// `StationQuery.BodyName`, `BodyQuery.BodyName` and `StarQuery.StarName` ask
// for a body by its name. A source matches such a name exactly, case, spaces
// and strokes included, and lists no whole vocabulary of bodies, so a name is
// looked up first, by `resolveBody`, through `Source.FindBodies`, which gives
// each body it finds with its id: a body answers when its name equals the
// typed one but for case and surrounding spaces, as a system's does, and never
// by `match`, since a space inside a name can be all that tells two bodies
// apart. Every body so found is kept in the query's `NamedBodies`, which only
// `Service` fills in, the first one's name in its `BodyName` or `StarName`.
// When none answers, the call ends with an `*UnknownNameError` for `VocabBody`,
// alone, with the lookup's own names, no `Listed` and a `ListSize` of 0, and no
// search is made. The lookup does not tell a star from a planet, so a planet's
// name in `StarName` resolves and finds nothing.
//
// The names a search is for are read through `SearchedBodyNames` by the adapter
// and the verification: a body or a star must be named exactly one of them,
// and a station's `Body` must be one of them, so a station in space, which has
// no body, never answers. A station search is asked by the ids.
//
// # Minor factions
//
// A minor faction's name is read by one rule, `resolveFactionName`, for every
// argument that names one: the names that `Source.FindFactionNames`, the
// source's faction name lookup, returned and that `match.AllMatches` finds,
// the one written exactly as typed first, with no `s` dropped and no
// abbreviation written out; when none matches, the name as typed, if a systems
// search from the call's reference system for a system where a faction of
// exactly that name is present, with a page of one row, returns a row that
// passes verification; and otherwise an `*UnknownNameError` for
// `VocabFaction`, returned alone, with the lookup's closest names by letters
// and then by words, no `Listed` and a `ListSize` of 0. The lookup is fuzzy
// and does not put the best name first, so its first name is never taken on
// trust, and only a name so found is ever written into a search. Every
// spelling found is searched, held in a query's `FactionSpellings` and read
// through `SearchedFactionNames`, the one rule the adapter, the verification
// and the drop of absent factions read. Faction names are resolved after the
// names of Spansh's lists, present, then controlling, then absent, and the
// first unknown one ends the call; no search is made for it.
//
// `SystemQuery` takes `FactionsPresent`, every one present, and
// `ControllingFaction`, which together name at most `MaxFactions`, 2,
// different factions, names that differ only in case counted once, more being
// `ProblemAboveJointMax`, and `FactionsAbsent`, at most `MaxFactionsAbsent`,
// 3, none of them also present or in control once resolved
// (`ProblemContradicts`); `StationQuery` takes `ControllingFaction`. `Service`
// hands the source a query with no absent faction (`withoutAbsent`), verifies
// the page, and then leaves out every row that lists a spelling of an absent
// faction itself (`dropAbsent`), a system with no faction kept;
// `SystemPage.Absent`, an `*AbsentScan` that the service sets only then and is
// nil otherwise, counts the rows the page looked at and left out, and `Total`
// stays the source's count.
//
// Whether a query asks about factions, so that its rows keep and show them, is
// `SystemQuery.AsksAboutFactions`, the same before and after `Normalize`, and
// whether every row of its page lists a faction is `EveryRowListsAFaction`;
// `searchtools` reads both, and `Absent`, and derives none of them from its
// arguments. A row keeps at most `MaxFactions` factions: when the query names
// some, each faction of `FactionsPresent` and the controlling one when asked,
// and no other, none being counted as left out; when it names none, those that
// meet its conditions on one faction (see "One faction, one station"), one in
// an asked main state first and then by influence, `FactionsOmitted` counting
// the others that meet them; whether a faction controls its system is
// `SystemInfo.ControlledBy`. `Service.SystemFactions` lists every minor
// faction of one system, resolved as a reference system is, from the systems
// search kept inside it with a page of one row, by influence, none left out
// and none of a faction's three lists of states cut, with the record's one
// time, `updated_at`.
//
// # Powers and Powerplay roles
//
// `SystemQuery` also takes `Powers`, Powers one of which a system's whole list
// of Powers must hold, whoever controls it, a Power's own systems being asked
// with `ControllingPowers`, never with the list, since the source's list has
// been seen to leave out the controlling Power; `PledgeRole` with `RolePower`;
// and what it asks of one station (see "One faction, one station").
// `BodyQuery` takes `SystemPowerStates` and `SystemControllingPowers`, the
// Powerplay state and the controlling Power of a body's system, any of each.
// Every Power name of a call, of `ControllingPowers`, `Powers`, `RolePower` or
// `SystemControllingPowers`, is resolved through `VocabPower` with the call's
// other names, the body's after the query's other names, the list fetched once
// for all of them, so that one refusal names every unknown name.
//
// A system's role for a pledge is the closed set `PledgeRole`
// (`AllPledgeRoles`: `reinforcement`, `undermining`, `acquisition`), worked
// out by one rule, `SystemInfo.RoleFor` in `role.go`, which verification, the
// mark on a row and the requests a source builds all follow: a system in the
// unoccupied state is acquisition when its list of Powers, as the source
// returned it, holds the Power, and has no role otherwise, whatever
// controlling Power the source names for it, as Spansh does for some; any
// other system is reinforcement when the Power controls it and undermining
// when another Power does; and a system no Power controls that is not
// unoccupied has none; Powers are compared exactly, in the source's spelling.
// A source asks for a role through `SearchedControllingPowers`,
// `SearchedPowers` and `SearchedPowerStates`, `RolePowerStates` saying whether
// the states are the role's own.
//
// `Normalize` refuses a role with no `RolePower`, and, with
// `ProblemNotWithRole` and the field's first such value, `ControllingPowers`
// with any role, `PowerStates` or `Powers` with acquisition, and the
// unoccupied state with reinforcement or undermining, whose searches
// `PowerStates` and `Powers` narrow; a `RolePower` with no role filters
// nothing. Verification rejects a row whose list of Powers holds none of
// `Powers`, a row of a role search whose role by `RoleFor` is not the one
// asked for, and a body whose system is in none of `SystemPowerStates` or
// controlled by none of `SystemControllingPowers`.
//
// After verification `Service` marks every row with its role for the query's
// `RolePower`, none without one, gives the page that Power in the source's
// spelling (`SystemPage.RolePower`), and trims each row: it keeps at most
// `MaxPowers`, 12, the number of Powers the game has, of its Powers, none with
// a name of more than `MaxPowerNameChars`, 24 characters, the controlling
// Power first, then the Powers the query asks about (`askedPowers`, those of
// `Powers` and then the role's), then the rest, the kept ones in the source's
// order, `PowersOmitted` counting the others; at most `MaxConflictPowers`, 5,
// of its entries of conflict progress, which Spansh has been seen to give for
// a system in the unoccupied state alone, under the same bound on a name, the
// asked Powers' first and then those of the highest progress, ordered highest
// first, ties in the source's order, `ConflictProgressOmitted` counting the
// others; and, in place of the stations that only a search that asks about one
// has a source return, the matching station nearest the arrival star,
// `MatchingStation`, and how many match, `MatchingStations`.
//
// # One faction, one station
//
// `FactionStates`, `FactionGovernments`, `FactionAllegiances`,
// `MinFactionInfluencePercent` and `MaxFactionInfluencePercent` of a
// `SystemQuery` describe one minor faction (`SystemQuery.AsksOfOneFaction`):
// all that is given must be met by one and the same faction, so two factions
// that meet a part each never answer. Which faction may meet them follows from
// the names the query gives (`SearchedConditionFactions`): with
// `FactionsPresent`, one of those, whichever it is, while every one of them
// must be present and a `ControllingFaction` beside them must control the
// system; with `ControllingFaction` alone, that one; with neither, any faction
// of the system. `SystemQuery.MatchesFaction` is the one rule, which the
// verification and what a row keeps both read, and a source takes the names
// from `SearchedConditionFactions` too. So a row of a query with a condition
// always shows a faction that meets it. A state is met by a faction's main
// state or an active one (`FactionPresence.InAnyState`). The influence is given
// from 0 to `MaxInfluencePercent` and compared in percent, so that the
// tolerance is a thousandth of a percent: 69.96 does not meet a least of 70.
//
// A faction's government is one of the closed list `AllFactionGovernments`,
// the governments of a system less `none` and `prison`, `criminal` again
// Spansh's Anarchy, and its allegiance one of `AllFactionAllegiances`:
// `alliance`, `empire`, `federation`, `independent`, `pilots_federation`.
// `independent` is an ordinary word here, which the source gives a faction,
// and not the lack of one, as it is for a station. A faction holds its
// government as the source's own word, `FactionPresence.Government`, and as
// the domain's value, `GovernmentValue`, which verification reads.
//
// `StationService`, `StationName`, `MaxStationArrivalLS` and
// `StationLargePadOnly` describe one station of the system in the same way
// (`SystemQuery.AsksAboutStation`), by the one rule
// `SystemQuery.MatchesStation`: the station has a type, is neither a fleet
// carrier nor a settlement, and meets all that is given. `StationName` is
// resolved as a station query's is, after the names of the source's lists and
// before the factions, and read through `SystemQuery.SearchedStationNames`.
// Verification rejects a row with no such station, and the matching station a
// row shows is the nearest of them.
//
// # The Powerplay control figures
//
// `MinPowerControlPercent` and `MaxPowerControlPercent`,
// `MinPowerReinforcement` and `MaxPowerReinforcement`, and
// `MinPowerUndermining` and `MaxPowerUndermining` limit the three figures the
// source gives of a Power's hold on a system. Each limit is a pointer, nil for
// none, so a given 0 is one: a most of 0 undermining asks for systems nobody
// undermines. The control progress is given and compared in percent, from
// -`MaxControlFigure` to `MaxControlFigure`, since it can be below 0 and above
// 100; the two counts of points from 0 to `MaxControlFigure`, and compared
// exactly. A system no Power controls has none of the figures
// (`SystemInfo.HasControlFigures`), so verification rejects it under any limit.
//
// Of each pair, a faction's influence among them, a least above its most is
// refused (`ProblemLeastAboveMost`, for the least, its `Other` the most).
//
// # Sort orders
//
// Each kind of search owns the closed list of what it can be sorted by, the
// names it gives them, a source's names for them, and how a source reads its
// rows' values: there is no one list of every order with marks for where each
// applies, so an order added to one search touches no other, though two lists
// hold the same name. That is meant, and is no repetition to remove. A system
// search's is `SystemOrder` (`AllSystemOrders`: `distance` and 25 more), a
// station search's `StationSort` (`AllStationSorts`: `distance`, `price`,
// `quantity` and 42 more), a body search's `BodyOrder` (`AllBodyOrders`:
// `distance` and 50 more), and a star search's `StarOrder` (`AllStarOrders`:
// `distance` and 34 more). A star is a body, and the last two give one name to
// one thing, so a source can share its names and its reading between them; but
// each list is written out, so an order added for bodies is not offered for
// stars, which have no gravity, surface, materials or surface signals.
//
// What sorted searches share is in `sort.go`, and it is no more than this: the
// shape of an order, `SortOrder`, which order, which `SortDirection` and, for an
// order that takes one, which name; the rule for its default and its refusals;
// the value a row was sorted by, `SortValue`; the order check, `verifySorted`,
// which `verifyOrder` runs for a search whose own order is by distance; and the
// rule that says whether anything found has a value, `noSortValueFound`.
//
// The rule for defaults: a query that names no order has its search's own,
// distance, but price for a station search with a market part. An order either
// has a direction of its own when the query gives none, as distance has,
// ascending, which is nearest first, and price, the best first, or needs one,
// and is refused without it (`ProblemNeedsDirection`, for `Sort.By`, with
// `Sort.Direction` in `Other`), since a guessed one would answer "the
// highest" with the lowest. An order outside the search's list and a direction
// outside `AllSortDirections` are `ProblemNotInSet`. A direction given with no
// order applies to the search's own. `Normalize` applies the rule, so a refusal
// comes before the source is asked anything.
//
// An order says itself whether it takes a name, and of which open vocabulary:
// the `NameVocabulary` of `StationSort`, `BodyOrder` and `StarOrder`, which
// gives none for an order that takes none. `economy_share`, a station's share of
// one economy, takes one of `VocabEconomy`; no system order takes any. Five
// orders of a body search take one: `material_percent` of `VocabMaterial`,
// `ring_hotspots` of `VocabRingHotspot`, the two lists the filters read too,
// `atmosphere_percent` of `VocabAtmosphereGas`, `solid_percent` of
// `VocabSolidPart` and `signals_of_kind` of `VocabSurfaceSignal`, which holds
// every kind of surface signal the source has, also those `BodySignal` lacks,
// and no mineral of a hotspot. Of those a star search has `ring_hotspots` alone.
// Without a name, a blank one included, such an order is refused
// (`ProblemNeedsName`), and so is a name beside any other order, or with no order
// given (`ProblemTakesNoName`); both are for `Sort.By`, with the order as the
// value and `Sort.Name` in `Other`.
// `resolveSortName` resolves the name through the call's `nameResolver`, after
// the other names, so one refusal holds every unknown name of the call.
//
// Two orders of a station search are figures of the commodity a query's market
// part names, `price` and `quantity`, the supply when buying and the demand when
// selling. `StationSort.NeedsMarket` is the one rule of which, and
// `StationSortsFor` the list a query with or without a market part takes: 45
// orders or 43. `Normalize` refuses the two without one, for a query with
// `HomeRareGoods` too (`ProblemNotInSet`), and a tool lists its orders from the
// same function. Price alone but distance has a direction of its own, best
// first: the cheapest when buying and the best-paying when selling.
//
// A `SortValue` is a number in the unit the order's name gives, a time, one
// word of the source's exactly as it writes it, or none. A source gives it with
// each row of a search by any order but distance, read from the very field it
// sorted by: a row's own field would not do, since it holds the domain's word
// for the source's, and a 0 for a figure the source does not give, as the three
// control figures of a system no Power controls. A 0 is a value; an empty word
// is none.
//
// `VerifySystems` checks the order. By distance, rows stand nearest or farthest
// first, within the tolerance of every distance. By any other order, rows with
// a value stand in the direction asked for, numbers by size, times by time and
// words by their bytes, capitals before small letters; rows with none stand
// after every row with one, in both directions, in any order among themselves;
// rows of one value, equal exactly and with no tolerance, stand nearest first;
// and values of two kinds on a page are a breach. The page is checked as the
// source returned it, before absent factions leave rows out, so a row out of
// order refuses the page also when it would have been left out.
//
// `VerifyStations` checks a station page in the same way, before a docking
// access leaves carriers out, with two differences. By price it reads the price
// of the row's own offer (`verifyPriceOrder`): a source gives no `SortValue` for
// it, and rows of one price stand in any order of distance, since such a search
// asks for no second key. By quantity the value a source gives must be the
// quantity of the row's offer on the query's side.
//
// `VerifyBodies` and `VerifyStars` check a page as `VerifySystems` does. Three
// orders of a body search, and no other order of any search, have an allowance:
// `material_percent`, `atmosphere_percent` and `solid_percent`. The source orders
// a share rounded to four decimals and then by distance, while a row shows up to
// six, so a row may stand before one whose share is better by up to
// `shareAllowance`, 0.0001 of a percentage point, and rows of equal share in any
// order of distance. Each row is held against the furthest of those before it,
// not the last alone, so that rows cannot drift the wrong way within the
// allowance. Rows with no value stand last here too. The tolerance of a filter's
// limit is wider and is not used: it would let real disorder through.
//
// Where a body has several rings, belts or entries of one name, its value is the
// lowest of theirs when ascending and the highest when descending, whichever
// rings the query asked about. The value is the source's own record's and never
// the row's: `Service` cuts a row's materials and rings to what the query asked
// about, so the material or the ring a row was sorted by is not on it unless a
// filter names it.
//
// The `NoSortValueFound` of `SystemPage`, `StationPage`, `BodyPage` and
// `StarPage` says that the source has no value to sort by for anything of the
// whole search. `Service` judges it from the first page as the source returned
// it, before any row is left out, since a page can lose exactly the rows that had a value, as fleet
// carriers sorted by their own name: rows without a value stand last, so a first
// row without one means that no row has any. A later page, a page with no row
// and an order by distance or price say nothing of it.
//
// A source that may skip a sort key it does not know, without an error, asks
// for no field its own list of sortable fields lacks, and returns a
// `*SourceOrderMissingError`: the list, the order as a caller writes it, the
// field, and the `SourceContractError` it is, which `Unwrap` returns. It is one
// type for every kind of search, and no `*SourceValueMissingError`, since the
// field can still be filtered on.
//
// `Service` makes two system searches of its own, `Service.SystemFactions`' and
// the one that looks for a faction the lookup does not offer
// (`Service.factionListed`). Each builds a query of its own that names no order,
// so both stay nearest first whatever order the caller asked for. So does the
// station search of `Service.StationMarket`, which takes no order and no visit
// limit.
//
// # The hotspots of a ring
//
// A body's row keeps the rings that answer the query, at most `MaxRings`
// (`BodyQuery.keptRings`), and what a kept ring lists depends on what the query
// asked. With hotspot filters, with or without ring types, a ring lists the
// minerals asked for alone, in the source's order, and `Ring.HotspotsOmitted` is
// 0, though the ring can have others. With ring types and no hotspot filter the
// request leaves open what the rings hold, so each lists its hotspots: at most
// `MaxRingHotspots`, 4, kinds, the most numerous first and those of one count in
// the source's order, with `HotspotsOmitted` how many more kinds the source
// lists. Which rings answer is then decided by the type alone. With neither, a
// row keeps no ring, whatever the search sorts by. The source's own rows are
// never changed.
//
// # Visits
//
// A source gives up to seven figures of the visits to a station, the closed set
// `VisitFigure` (`AllVisitFigures`: `visits_6h`, `visits_12h`, `visits_24h`,
// `visits_7d`, `visits_30d`, `visits_all_time`, `trending_24h`), and says of none
// what it counts. The first six are counts, whole numbers
// (`VisitFigure.IsCount`). Each figure's name is also an order of a station
// search, which `StationSort` takes from this list.
//
// `StationQuery.Visits` is a list of `VisitLimit`s, every one of which a station
// must meet, whatever else the query asks for. Each has a figure and a least, a
// most or both, ends included and each a pointer, so a given 0 is a limit: a
// most of 0 asks for a station with no visit in that time. `Normalize` keeps
// their order and refuses a figure outside the set (`ProblemNotInSet`), one given
// twice (`ProblemRepeated`), a limit with neither end (`ProblemNoLimit`), an end
// below 0 or above `MaxVisits`, 999,999,999, one with a fraction for a count
// (`ProblemNotWhole`), and a least above its most (`ProblemLeastAboveMost`).
//
// A station the source gives no such figure meets no limit on it, a most of 0
// included: no figure is not 0. Verification rejects a row that breaks a limit
// or lacks its figure, comparing a count exactly and `trending_24h` with the
// tolerance. A source leaves a figure it has not out of `Station.Visits`, and
// reads figures only for a query that limits them, so one it writes otherwise one
// day fails no other search. A row then keeps the figures the query's limits
// name, in the order of the limits, and none without a limit, also when the
// query sorts by one: `trimVisits` is the one place that picks them.
//
// # The age limit of a search
//
// `StationPage.MaxAgeDays` is the age limit the search ran with on the data the
// query asks about, the query's own or the default of its kind, so that no tool
// works the default out again; 0 for a query with no market part,
// `HomeRareGoods`, ships or modules, which has none. `StationQuery.headed` fills
// it in with the rest that a page says of its search, for a page with rows and
// for one no search was made for.
//
// # Values a source no longer lists
//
// A string a source maps a value to that the source's own list no longer holds
// is a `*SourceValueMissingError`: it holds the source's word for the list,
// the missing string and, when the adapter knows it, the domain's value that
// maps to it as a caller writes it in an argument, and embeds the
// `SourceContractError` it is, which its `Unwrap` returns, so `errors.As`
// finds a contract error in it.
//
// # Values a source lists that it does not map
//
// The other way round, a value a source's list holds that its mapping lacks
// is noted on the page: `StationPage`, `SystemPage` and `BodyPage` each hold
// `Unmapped`, a list of `UnmappedNote`s, nil when there is none. A note holds
// the query field its filter came from, by its Go name as
// `InvalidQueryError` names a field, the source's word for the list, the
// values, and how many were left out. A source notes only the covered
// filters it sends, from the lists it already holds, so no request is added:
// a system search's allegiance (`Allegiances`), security (`Securities`),
// Powerplay state (`PowerStates` when the query names states, `PledgeRole`
// when the states are a role's of reinforcement or undermining, none for
// acquisition), government (`Governments`) and primary economy
// (`PrimaryEconomies`); a body search's Powerplay state of the body's system
// (`SystemPowerStates`); and a station search's government (`Governments`),
// material trader (`MaterialTraders`) and technology broker
// (`TechBrokers`), in that order on each page. A list with no unmapped value
// gives no note. A row with such a value is not found by that filter, and
// holds no value of the domain's for it; a system row alone still holds the
// source's own word, for its government and its primary economy. `Service`
// carries the notes through verification, which does not read them, unchanged,
// and then bounds each: at most `MaxUnmappedValues`, 5, values, none with more
// than `MaxUnmappedValueChars`, 64, characters, kept in the source's order,
// the others counted in `Omitted` with those the source left out; a note none
// of whose values is kept stays, counting them all. A page returned with an
// error has none, and `Service.SystemFactions` and `Service.StationMarket`
// read none.
//
// # Price limits
//
// `MarketFilter.MaxPrice` is the most to pay for a unit when buying and
// `MinPrice` the least to be paid when selling. The one of the other side is
// refused (`ProblemWrongSide`, its `Other` the one to give): a most to be paid
// or a least to pay is a wish nobody has, so either the side or the limit is
// wrong, and a guess would answer another question. `StationQuery.MaxShipPrice`
// holds for each of `Ships`, and is refused without them (`ProblemNeedsOther`);
// `ModuleFilter.MaxPrice` is one filter's own. Every limit is a pointer, nil
// for none, from `MinPriceCR`, 1, to `MaxPriceCR`, 999,999,999, so a given 0 is
// refused and not read as none; no limit has a default.
//
// A limit is met by the very offer that meets the rest: a market's one entry
// for the commodity, with its quantity; one offer for each ship; one module
// offer, with the filter's class and rating (`ModuleFilter.Matches`). A most to
// pay takes prices from `MinPriceCR`, so an offer listed at 0, as a good out of
// stock is, meets none, and nor does a ship or module offer the source gives no
// price for. Verification rejects a row that fails a limit, and the ship offer
// a row keeps is the first within it. The page's `Market` holds the limit the
// search ran with.
//
// # Rare goods
//
// `StationQuery.HomeRareGoods` asks for the stations that some rare good comes
// from: `Normalize` refuses it with a market part, ships or modules
// (`ProblemNotInSet`, for the field `HomeRareGoods`), since each kind of data
// has its own age limit, and with no market part its sort is by distance unless
// the query names another, and one by price or by quantity is refused by the
// rule that exists; a `MaxAgeDays` of 0 is `DefaultRareGoodsMaxAgeDays`, 30,
// since where a rare good comes from still answers the question when the market is weeks old. Such a query runs only
// inside a freshness window on the market data, set by `Service` alone, which
// `MarketWindow` gives as for a market query.
//
// A market offer carries the source's two marks, `MarketOffer.Rare` and
// `HomeStation`, and `MarketOffer.IsHomeRareGood`, both, is the one rule a
// source keeps a row's rare goods by and verification reads: a row of such a
// search holds in `Station.RareGoods` every offer so marked, in the source's
// order, and a row of any other search none. Verification rejects a row of
// such a search that lists no such offer, which proves the source ignored the
// filter, or one not so marked, or whose market data lies outside the window,
// and a row of any other search that lists one; every rule of any station query
// holds as before, that of its order too.
//
// `StationQuery.RareGood`, a `RareGoodFilter`, narrows such a search to a good
// of one name, resolved through `VocabCommodity`, a least supply and a most to
// pay, each left out for any: one and the same good that comes from the station
// must meet all of them. One that gives nothing is none, its `MinQuantity` has
// no default, and it is refused without `HomeRareGoods` (`ProblemNeedsOther`).
// The one rule is `StationQuery.MatchesRareGood`: verification rejects a row
// none of whose goods meets it. The source does not say which names are a rare
// good's, so another commodity's finds nothing. `StationPage.RareGood` is the
// filter as the search ran it.
//
// After verification `Service` keeps, of a row's rare goods, those that meet
// the search, at most `MaxRareGoods`, 4, twice the most seen at one station,
// the first in the source's order, and counts the rest of those in
// `RareGoodsOmitted`. For a query with a market part, the row's `Market` offer
// carries the two marks as the source gives them, and verification asks
// nothing of them. No list of rare goods is held: the marks are the one
// source.
//
// # One station's market
//
// `StationMarketQuery` asks for the market of one station named by its name:
// `ReferenceSystem`, `StationName`, `IncludeFleetCarriers`,
// `IncludeSettlements`, `Limit` and `Page`. Its `Normalize` returns a copy
// with both names trimmed, and refuses, in this order, a blank reference
// system and then a blank station name (`ProblemMissing`), a negative limit
// or one above `MaxMarketEntries`, and a negative page; a `Limit` of 0 is
// `DefaultMarketEntries`. Both are 175, more than the 162 entries for sale or
// wanted at the largest market measured, so that one call gives the whole of
// every market measured.
//
// `Service.StationMarket` takes each step once, in this order: it normalises
// the query, an invalid one making no lookup; resolves the reference system as
// a search does; resolves the station name to every spelling the source's
// lookup returned that matches it, by `resolveStationName`, an unknown name
// being the `*UnknownNameError` for `VocabStation` with no search made; and
// runs one station search through the source, for every spelling, of the
// kinds the two switches include, nearest first, a page of one row, asking for
// the whole market, and verifies it with `VerifyStations`. It never calls
// `Service.Stations`, which would look the name up again: one lookup of the
// name and one search. With no row it returns a `*NoStationOfTheNameError`,
// holding the name as the lookup offered it and the two switches: the lookup
// offered the name, but no station of the kinds searched carries it, and no
// market was read. Otherwise its `StationMarket` holds the reference system;
// the station, the row, whose `MarketEntries` it leaves nil; in `Commodities`
// the entries for sale or wanted, ordered by category and then by commodity,
// each compared ignoring case and then as written (`compareEntries`), cut to
// the page, `Page` × `Limit` up to `Limit` entries and none past the end;
// `Total`, how many entries are for sale or wanted, and `NotTraded`, how many
// are neither, which are left out; `OthersNamed`, the source's count for the
// search less the one shown, never below 0; and `Page` and `Limit`. The market
// has no freshness window: it is shown whatever its age, with its age.
//
// What is for sale and what is wanted is one rule, read through
// `MarketOffer.ForSale` and `MarketOffer.Wanted` beside `DefaultMinSupply` and
// `DefaultMinDemand`: an offer is for sale when its supply is at least
// `DefaultMinSupply`, above 0, and wanted when its demand is at least
// `DefaultMinDemand`, 2, since the source lists a commodity a station sells
// with a demand of 1. The tools take both marks from the methods and compare
// no figure themselves.
//
// A `StationQuery` asks for the whole market (`StationQuery.WholeMarket`) only
// when `Service.StationMarket` built it: the switch is unexported and set by
// that service alone, as the freshness window is, and `Service.Stations`
// clears it, so no caller can ask a page of rows for whole markets. A row of
// such a query holds in `Station.MarketEntries` every entry of its market, a
// `MarketEntry`, which is a `MarketOffer` and the source's category, empty
// when it gives none, in the source's order; a row of any other query holds
// none. `MarketOffer` has no category of its own.
//
// `Station.ProhibitedCommodities` are the goods the source lists the station
// as prohibiting, as the source names them, in its order, none empty, for a
// query that reads them, and nil for any other. Which queries read them is one
// rule, `StationQuery.ReadsProhibitedCommodities`, which the adapter and the
// verification both read: two queries read them, the whole-market query,
// which shows them, and a query with a `ProhibitedCommodity`, whose rows
// verification reads them on; only the whole-market query reads the whole
// market. None means the source lists no prohibited goods for the station,
// which never means that the station prohibits nothing: the source has such a
// list for only some stations. `Service.StationMarket` keeps at most
// `MaxProhibitedCommodities`, 25, more than the 19 names of Spansh's list, the
// first in the source's order, and counts the rest in
// `Station.ProhibitedCommoditiesOmitted`.
//
// `VerifyStations` also rejects a row of a query that does not ask for the
// whole market that carries market entries, a row of a query that does not
// read prohibited goods that carries any, and an entry of a whole market with
// no commodity's name. Every rule of any station query holds as before.
//
// # The station filters
//
// A station's government is the closed set `Government` (`AllGovernments`:
// `communism`, `confederacy`, `cooperative`, `corporate`, `criminal`,
// `democracy`, `dictatorship`, `engineer`, `feudal`, `megaconstruction`,
// `none`, `patronage`, `prison`, `prison_colony`, `private_ownership`,
// `theocracy`), each the source's name in lower case with _ for a space but
// `criminal`, the government the game has shown as Criminal since its update
// 4.5.0.0, which Spansh and the game's symbol still call Anarchy; no value is
// `anarchy`, which stays a system's security level of no police. A system's
// government is a closed set of its own, of the same type and with the same
// meanings (see "The government and the primary economy of a system"), and so
// is a faction's (see "One faction, one station"). A type of station is the
// closed set `StationType` (`AllStationTypes`: `asteroid_base`,
// `coriolis_starport`, `dockable_planet_station`, `dodec_starport`,
// `mega_ship`, `ocellus_starport`, `orbis_starport`, `outpost`,
// `planetary_construction_depot`, `planetary_outpost`, `planetary_port`,
// `space_construction_depot`, `surface_settlement`), each the source's type
// name in lower case with _ for a space; the fleet carrier's and the
// settlement's are not in it. Each set's function returns a new slice each
// call, and the tool's enums read it.
//
// The allegiances a station search takes are the closed list
// `AllStationAllegiances`: those of `AllAllegiances` but `guardian`, which the
// source has for no station. `independent` means there a station the source
// gives no allegiance at all, neither one the domain knows nor another word
// (`Station.HasNoAllegiance`): that is how the source has nearly every station
// of an independent faction, and also fleet carriers, construction sites and
// other stations with none. The source's own word Independent, which two
// stations hold, is therefore not what it finds. A source asks for no
// allegiance in a way of its own, which cannot stand beside a word, so
// `independent` is asked for alone: beside another it is refused
// (`ProblemOnlyAlone`), and `StationQuery.AsksForNoAllegiance` tells a source
// which of the two a query asks.
//
// `StationQuery` takes `Governments`, any of them; `Allegiances`, any of them;
// `BodyName` (see "Body names"); `StationTypes`, any of them;
// `ProhibitedCommodity`, one name; and `UpdatedAfter`, a time, the zero time
// for none. `Normalize` drops a repeated government, allegiance or type,
// keeping the first, refuses one outside its set (`ProblemNotInSet`, for
// `Governments`, `Allegiances` or `StationTypes`), trims
// `ProhibitedCommodity`, a blank one meaning none, and keeps `UpdatedAfter`.
// One rule, `StationQuery.IncludesStation`, decides whether a station of a
// class and a type is in a query's results: a fleet carrier only with
// `IncludeFleetCarriers`, a settlement only with `IncludeSettlements`, and any
// other station when `StationTypes` is empty or holds its type, a type the
// domain does not know only when it is empty. So `StationTypes` narrows the
// stations of the default class, and the two switches add carriers and
// settlements to the types given; the adapter builds its type list from the
// rule and verification reads it. `IncludesClass` keeps its meaning, which
// `SystemQuery.MatchesStation` reads.
//
// `UpdatedAfter` is one rule in `StationQuery`, `BodyQuery`, `StarQuery` and
// `SystemQuery`. Its window is the service's alone, as the freshness window
// is: `updatedSince` cuts it from the service's clock, from `UpdatedAfter` to
// now, both in UTC, read through the query's `UpdatedWindow`, and one a query
// brought is never used. When the window holds no whole second, `UpdatedAfter`
// later than now among them, the service asks for no search, after resolving
// the call's names, and answers an empty page: its reference, page and limit
// set, no row and a total of 0, with what the page otherwise says of the query:
// a station page's market part, rare good, age limit and, for a query with docking
// accesses, the two counts of `CarrierScan`, both 0; and a system page's
// `RolePower` and, for a query with absent factions, the two counts of
// `Absent`, both 0. So no request ever carries a range whose start is after
// its end. A query whose `UpdatedAfter` is set and that did not come from
// `Service` has no window, and verification refuses it as the caller's bug, not
// a breach by the source.
//
// `ProhibitedCommodity` is an open name of `VocabProhibitedCommodity`,
// "prohibited commodity", whose list is the source's list of prohibited goods.
// `Service` resolves it by `resolveName` with the call's other open names, in
// the one `nameResolver`, after the commodity, the ships and the modules, so a
// name the list lacks is refused in the call's one `*UnknownNamesError`, with
// the list given whole, and no search is made. No final `s` is dropped.
//
// A station row holds `Government`, the domain's value, empty when the source
// gives none or one the domain does not know; `Allegiance`, likewise, with the
// source's own word for one the domain does not know in `UnknownAllegiance`,
// so that none given and none known are told apart; `Body`, the source's name
// for the body a surface station is on, empty when it gives none; and
// `StationType`, the domain's value, empty for a type it does not know, the
// carrier's and the settlement's among them, beside `Type`, the source's own
// name.
//
// `VerifyStations` reads every one of these filters on every row: its
// government is one of `Governments`; its allegiance is one of `Allegiances`,
// or none at all for `independent`; its body is one of `SearchedBodyNames`;
// `IncludesStation` admits its class and type; it lists
// `ProhibitedCommodity` among its prohibited goods, exactly as resolved; and
// its `UpdatedAt` lies inside the window of `UpdatedAfter`, ends included. A
// row that breaks one is a `*SourceContractError` naming the row.
//
// The filters of a station are the same whatever else the query asks for: a
// query with a market part, `HomeRareGoods`, ships or modules takes every one
// of them, and a row that fails one is a breach though its offer answers the
// query, as `TestStationFiltersWithOffers` holds.
//
// # A body's type and a star's classes
//
// `BodyQuery.BodyType` is one value of the closed set `BodyType`
// (`AllBodyTypes`: `planet`, `star`), a moon being a planet; a row holds it in
// `Body.TypeValue` beside the source's own word, `Type`.
// `StarQuery.SpectralClasses` and `LuminosityClasses` ask for a star of any of
// the classes given, at most `MaxStarClasses`, 10, of each. They are open
// names, of `VocabSpectralClass` and `VocabLuminosityClass`, resolved before
// the star's name, the unknown ones of both lists refused together. A class is
// compared whole, as a row gives it: `M` takes in no `M5`, and `V` no `Va`.
//
// # Who may dock at a fleet carrier
//
// The docking access of a fleet carrier is the closed set
// `CarrierDockingAccess` (`AllCarrierDockingAccesses`: `all`, `friends`,
// `squadron`, `squadron_friends`, `none`, `unknown`). The first five are the
// source's own words, `none` among them; `unknown` stands for no word from the
// source, or for one the domain does not know, and is never read as open. One
// rule, `Station.DockingAccess`, gives a station's access, and the filter and
// the tools all read it: a station of any class but `ClassFleetCarrier` has
// none, the empty value, whatever a source gave for it; a fleet carrier has
// the source's word, `Station.CarrierDockingAccess`, when it is one of the
// set, and `unknown` otherwise. A source hands on the mapped word or nothing,
// and never decides `unknown` itself.
//
// `StationQuery` takes `CarrierDockingAccesses`, any of which a fleet carrier
// must have, `unknown` a value like the others. It narrows the fleet carriers
// alone, and every other station stays. `Normalize` drops a repeated value,
// keeping the first, refuses one outside the set (`ProblemNotInSet`), and
// refuses any value without `IncludeFleetCarriers`
// (`ProblemNeedsFleetCarriers`, with the first one given), since such a search
// has no carrier to narrow.
//
// The leaving out is the service's, as it is for absent factions, since a
// source's own filter would leave out every other station and every carrier it
// has no word for. `Service.Stations` hands the source the very query a call
// without the list makes (`withoutDockingAccesses`), verifies the whole page,
// and only then leaves out the carriers of another access (`dropCarriers`), so
// a row that breaks the search refuses the page whether or not the filter
// would have left it out. It holds alike for a query with a market part,
// `HomeRareGoods`, ships or modules, or a station's name. No second search
// fills a short page. `StationPage.CarrierScan`, an `*AbsentScan` that the
// service sets only for a query with the list and is nil otherwise, whatever
// the source set, counts the rows the page looked at and left out, and `Total`
// stays the source's count. `Service.StationMarket` takes no list.
//
// # The government and the primary economy of a system
//
// `SystemQuery` takes `Governments`, any of them, and `PrimaryEconomies`, any
// of them; the source's lists for them are `government` and `primary_economy`.
// The governments a system can have are the closed set `AllSystemGovernments`,
// a list of its own: the values of `AllGovernments` less `engineer`,
// `megaconstruction` and `private_ownership`, which are governments of
// stations alone. A value means the same in both searches, so `criminal` is
// the government Spansh calls Anarchy here too. A primary economy is the
// closed set `Economy` (`AllEconomies`: `agriculture`, `colony`, `extraction`,
// `high_tech`, `industrial`, `military`, `none`, `refinery`, `service`,
// `terraforming`, `tourism`), each the source's name in lower case with _ for
// a space. `none` is a value of the source's own in both. `Normalize` drops a
// repeated value, keeping the first, and refuses one outside its set
// (`ProblemNotInSet`, for `Governments` or `PrimaryEconomies`).
//
// A system row holds each twice: `SystemInfo.Government` and `PrimaryEconomy`
// are the source's own words, whether the domain knows them or not, and
// `GovernmentValue` and `PrimaryEconomyValue` the domain's values, empty when
// the source gives none or a word the domain does not know. `VerifySystems`
// compares the values alone with the query, so a row with an empty one breaks
// a search that filters on it.
//
// # Genera
//
// A genus of organic life is the closed set `Genus` (`AllGenera`, 21 values:
// `aleoida`, `amphora`, `anemone`, `bacterium`, `bark_mounds`, `brain_trees`,
// `cactoida`, `clypeus`, `concha`, `crystalline_shards`, `electricae`,
// `fonticulua`, `frutexa`, `fumerola`, `fungoida`, `osseus`, `recepta`,
// `stratum`, `tuber`, `tubus`, `tussock`). Each is a name of the genus table
// of `gamedata`, the game's English name for the genus, in lower case with _
// for a space, so that a name the exobiology log gives works in a body search
// as it is; `search` imports no `gamedata`, and the app's
// `TestGeneraAgreeWithSearch` holds the two lists together. Radicoida, which
// the source's list of genera has no name for, is not among them.
// `MaxGenera`, 3, is the most genera one `BodyQuery` may give.
//
// `BodyQuery.Genera` asks for a body with any of its genera. `Normalize`
// refuses more than `MaxGenera` values as given (`ProblemAboveMax`, for the
// field `Genera`, before any value is read), refuses a value outside
// `AllGenera` (`ProblemNotInSet`), and drops a repeated value, keeping the
// first. `Service` neither resolves nor trims them: they are a closed set.
//
// `BodyQuery.ReadsGenera` is the one rule of which queries read genera: a
// query with `Genera`, or with a signal filter of the kind `biological`. The
// adapter decodes a row's genera only for such a query, and verification reads
// the same rule. `Body.Genera` holds the genera the source lists for the
// body, as values of `AllGenera`, each once, in the source's order, a name the
// source's mapping lacks left out; it is nil for a query that does not read
// genera, and nil when the source lists none. `VerifyBodies` rejects, as a
// `*SourceContractError` naming the row, a row of a query with `Genera` that
// holds none of them, so a star, which never holds a genus, breaks it, and a
// row of a query that does not read genera that holds any.
//
// # The ship of a route
//
// `CompleteRouteShip` makes the complete ship of a route, a `RouteShip`, out of
// three things: the figures the caller typed (`TypedFigures`, each a pointer,
// so that a given 0 is one), a drive named (`Drive`) and a ship of the
// player's (`PlayerShip`), the last two nil for none. It holds every figure a
// route needs with its origin, one of `AllFigureOrigins`, the name of the drive
// used when it has one, whether the maximum fuel used is a stock figure that
// rests on one source, and the two ranges that result, the game's MAX and the
// one with the cargo and a full tank. Every range and every optimal mass is
// worked out by `jumprange`, never here.
//
// A `PlayerShip` holds each figure as its value or a reason of
// `AllFigureReasons`, and the drive and the hold likewise. It has no field for
// the name or the ident of the ship, since what is sent to a source is built
// from this package's values and those two are never sent;
// `TestPlayerShipHasNoNameField` holds it so. `search` knows no table of
// drives: the caller fills a `Drive`, and two are the same when their names are
// equal.
//
// The ship's own drive is in force unless no ship is given; or a drive is named
// and the ship's is another or not known; or a typed fuel power or fuel
// multiplier differs from the ship's drive's; or all three figures of a drive
// are typed and one differs from the ship's. A figure not known differs from
// nothing, and a typed maximum fuel alone keeps the ship's drive, since
// engineering can change that figure. Each figure comes from the first of
// these that gives it:
//
//   - the unladen mass and the main tank: typed, the ship's;
//   - the fuel power and the fuel multiplier: typed, the named drive's, the
//     ship's own drive's when in force;
//   - the maximum fuel per jump: typed, the ship's when its own drive is in
//     force, the named drive's;
//   - the neutron star's factor: as the fuel power, and then
//     `DefaultNeutronFactor`, 4, when the ship's own drive is not in force;
//   - the booster's bonus: typed, the ship's, and 0 with no ship;
//   - the cargo: typed, the ship's, and 0, which keeps the ship's reason when a
//     ship's hold is not known;
//   - the optimal mass: typed, or worked out from the typed jump range, which
//     changes nothing else and comes back as the MAX range; the ship's when its
//     own drive is in force.
//
// A figure none of them gives is missing, and no stock figure is put in its
// place: a route plotted on a guessed drive can strand the player. So a drive
// that is not the ship's own needs a typed range or optimal mass. A stock
// figure of a drive, the ship's own drive's included, has the drive table as
// its origin.
//
// A refusal is a `*RouteShipError`, whose faults (`ShipFault`, of a kind of
// `AllShipFaultKinds`, naming figures of `AllShipFigures`) are every one of the
// first stage that has any: the typed figures by themselves, each outside its
// limits and a jump range typed together with an optimal mass; a ship that is
// not the player's or cannot be told, whatever is typed; every figure missing,
// each with its reason, a missing optimal mass as
// `FigureJumpRangeOrOptimalMass`; and a typed range that the booster alone
// reaches. The limits are constants beside the package's others.
//
// `NeedsPlayerShip` says whether a ship of the player's has to be read: when
// the call names one by its id, and otherwise exactly when completing the ship
// without one would name a figure missing, which is the same code. It refuses
// the first stage itself, so that such a call is refused before anything is
// read. `TestNeedAgreesWithTheRefusal` walks every set of typed figures.
//
// # Route plots
//
// A source plots a route as a job: `Source.StartRoute` starts it and gives an
// id, and `Source.RoutePlot` says, asked by that id, whether it has ended.
// `Service.PlanRoute` answers a `RouteQuery`, a new route, and
// `Service.CollectRoute` a `RoutePlotQuery`, the route of an earlier call by its
// id, or a page of it. Both give a `Route`, whose status is `RouteComplete` or
// `RouteStillPlotting`: a plot often takes longer than a call may, so the second
// is an ordinary answer.
//
// A new route must say whether it may use neutron stars; nothing here picks for
// the player. `RouteQuery.Normalize` refuses everything the query alone shows to
// be wrong, the typed figures of the ship included, so an edge can refuse such a
// call before it reads anything. `PlanRoute` then completes the ship (see "The
// ship of a route"), refuses a least fuel that is not below its tank, resolves
// both systems as a distance does, refuses the same system twice, and only then
// may start a plot. What is sent is a `RouteRequest`, two systems, the settings
// and the figures without their origins: it has no field that names the player
// or their ship.
//
// One plot at a time: a source is a free service, and `routePlots`, in memory
// only, holds which plots count as running. A plot does from when the service
// started it, or asked after it by id and was told that it runs, until an answer
// says that it ended, with a route or without, or that there is no such plot; an
// answer that says it ended and cannot be read beyond that, an
// `*UnreadablePlotError`, is one of these, and any other error is not; and at
// the longest for ten minutes from when it was first known, or last started. A
// start without an answer yet counts, and one whose answer was lost counts for
// five minutes. While one counts, a call for
//
//   - the same route (same systems, settings and figures, by the comparison an
//     echo is checked with) starts nothing: it waits for that plot, or shares the
//     outcome of that start. After a lost answer it may start again, since a
//     source gives the same request the same plot;
//   - another route asks the source once whether the plot has ended, and starts
//     its own only when it has. Otherwise it is refused with a
//     `*RouteBusyError`, which holds the id of the plot in the way. Nothing can
//     be asked about a start without an id, so that refuses at once.
//
// `CollectRoute` is never held up by a start. No start is ever sent twice by the
// service itself: a `*RouteStartError` says whether the request never left
// (`StartNeverLeft`), was refused (`StartRefused`), neither of which holds
// anything back, or lost its answer (`StartLost`), which is what every error and
// every id that says nothing else is taken for.
//
// A call waits for its plot by asking after it, at most 25 times, 2 s apart,
// through the function given to `WithWait`, and stops asking after three
// questions in a row without an answer. The number bounds it on a clock that
// does not wait. Every request and wait ends 2 s before the call's deadline, so
// that a call always answers. Once the source has given an id nothing loses it:
// the answer holds it, and any error is a `*PlotError` around the cause, which
// holds it too. A source that stays silent after a start gives
// `RouteStillPlotting`; one that never answered a `CollectRoute` is an error.
//
// A plot that has ended is checked before anything of it is given. Whether it
// found a route is read first: a plot without one is a `*NoRouteError`, and
// nothing of a partial route is counted or kept. A route must have the echo of
// its request, figures within one part in 100,000, start and end at its two
// systems, and, asked for without neutron stars, have no boosted jump; anything
// else is a `*SourceContractError`. For `CollectRoute` the request is the echo.
// A boosted jump is one that leaves a stop marked `Supercharge`, and the first
// one of a route that began supercharged, which a source does not mark.
//
// `Route.MinJumps` is `MinJumps` of the straight line and the longest jump the
// ship can make with its cargo and no boost, which is with fuel for one jump
// alone in the tank. It is never worked out from the range on a full tank, which
// the ship exceeds as the tank empties, so it is a lower bound of every route of
// that ship without boosts and injections.
//
// The `Error` texts of these errors leave out the plot's id, the systems and the
// figures, since none of them may reach a log; the fields hold them for the edge
// to word.
//
// # Imports
//
// Imports no HTTP, no MCP and no adapter; of the project, `match` and
// `jumprange` alone.
package search
