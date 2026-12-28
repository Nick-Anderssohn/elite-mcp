// Package searchtools is the edge between the search domain and the model: the
// search tools, the tool that lists every minor faction of one system, the
// tool that gives the distance between two systems, and the tool that plots a
// route between them. Each tool turns its arguments into a domain query, runs
// it through a Searcher, and turns the page, the factions, the distance, the
// route or the domain error into what the model reads.
//
// In full, it is the search tools and the tools for the distance and the route
// between two systems, the edge between the search domain and the model. Each tool turns
// its arguments into a domain query, runs it through a `Searcher` (which
// `*search.Service` satisfies), and turns the page or the domain error into
// what the model reads. Every enum list, limit and default in a tool's schema
// comes from `search`.
//
// The `page` text of `pageArgs`, which the seven searches share, ends with the
// sentence that `limit` must stay the same from page to page, since a page
// starts at `page` times `limit` and the server keeps nothing between calls; a
// test holds every tool with both `limit` and `page` to it, `plan_route` among
// them, whose pages are of stops and whose text is its own.
//
// # The age of a row
//
// Every age a row gives from Spansh's time, `age_hours`, `age_days`,
// `market_age_hours`, `shipyard_age_days` and `outfitting_age_days` in the
// eight tools that give one, is the whole hours or days from that time to the
// tool's clock, by `ageHours` and `ageDays`. A time up to `futureSkew`, five
// minutes, after the clock is taken as now and is 0 old, since a clock that
// runs behind Spansh's gives such a time; a later time, which a bad record
// gives (Spansh has dated a station in the year 2198), or a clock more than
// five minutes slow, has no age, so
// the age is absent while the time itself is still shown. Each age is a
// pointer with `omitempty` and is never required, its schema text ends by
// saying it is absent when its time lies more than five minutes in the
// future and the age is then unknown, and each of the eight descriptions
// holds `ageUnknownSentence` directly after the sentence that names the age,
// which says an answer should then say the age is unknown.
// `TestAges` and `TestFutureSkewIsFiveMinutes` hold the helpers and the five
// minutes the texts say in words; `TestFutureTimesGiveNoAge` and
// `TestStationMarketBuildsOutput/market_time` hold the answers of
// `find_stations`, `find_systems`, `find_ships_and_modules` (its shipyard age)
// and `station_market`, and the others rest on the shared helpers;
// `TestAgeTextsSayAFutureTimeHasNoAge` holds every age's text in the listed
// schemas, that none is required, and the sentence in each description. An
// answer's `max_age_days` is no age of a row but the limit a search ran with
// (What a row was matched on).
//
// # The shared station filters
//
// `find_stations`, `find_commodity_markets` and `find_ships_and_modules` take
// thirteen station filters from one definition, in `station_filters.go`. Twelve
// reach Spansh: `station_name`, `services`, `material_trader`,
// `technology_broker`, `controlling_faction`, `government`, `allegiance`,
// `body_name`, `station_types`, `prohibited_commodity`, `updated_after` and
// `visits`. One
// does not, since the service applies it itself: `carrier_docking_access`.
// Each works the same beside a commodity, `rare_goods`, ships or modules, as
// the domain has it, and a filter added there appears in the three tools. For
// each filter the definition carries six things:
//
//   - the argument, with its schema text (`stationFilterArgs`);
//   - its closed list, from `search` (`stationFilterProps`);
//   - its name in a refusal and in a warning (`stationFilterFields`);
//   - its mapping to `search.StationQuery` (`apply`);
//   - its hint for an empty answer (`widen`), given only when the call gave a
//     value that narrows the search: a blank name or time, and a list that
//     names every trader, broker, government or type, narrow nothing. There is
//     none for `carrier_docking_access`, which is no cause of an answer for
//     which Spansh gave no station;
//   - in its schema text, what a value means where a model must know it.
//
// How `updated_after` is read is one rule with the other searches' (The time a
// record was updated). `include_settlements` belongs to the two tools whose
// data settlements have. `TestSharedStationFilters` holds
// each filter in each tool, from one table, and
// `TestSharedArgumentsAreTheTables` that the table names every one.
//
// Every shared text is one text, and true in the three tools
// (`TestSharedStationFilterTexts`): the rows of `find_commodity_markets` and
// `find_ships_and_modules` show no services, controlling faction or body, and a
// government, an allegiance, a trader, a broker or a time of record only when
// the call filters on it, and `find_ships_and_modules` has no
// `include_settlements`. Their rows do show `carrier_docking_access`, as every
// station tool's do. So those two descriptions say, in
// `stationFiltersSentence`, directly before the sentence on fleet carriers,
// that the filters must hold together with the rest, and that `find_stations`
// with `station_name` shows the services, the government and the material
// trader of a station.
//
// The text of `services` ends with `servicesAfterTheUpdate` and
// `blackMarketsAfterTheUpdate`, which the description of `find_stations` holds
// too: that since the game's update 4.5.0.0 no service of the name
// Interstellar Factors can be asked for, what `record_cleaner` is, and that
// where a black market is depends on the system's security level and on the
// criminal factions in it, so a station whose record is older than that can be
// listed with a black market it no longer has. A struct tag takes no constant,
// so a test holds the text to the two.
//
// In `government`, an enum of `search.AllGovernments`, `criminal` is the
// government the game has shown as Criminal since its update 4.5.0.0 and
// Spansh and the game's symbol still call Anarchy, and no value is `anarchy`,
// which stays `find_systems`' security level of no police; its text says so,
// and that `find_systems` and `system_factions` show Spansh's own word for a
// government. `station_types`, an enum of `search.AllStationTypes`, narrows the
// stations of the default class, while `include_fleet_carriers` and, where the
// tool has it, `include_settlements` add carriers and settlements to the types
// given. `prohibited_commodity` is a free string passed on as typed and
// resolved by the service against Spansh's list of prohibited goods, whose text
// says how the name is matched and so is among the texts
// `TestSearchTextsSayHowANameIsRead` holds.
//
// `station_name` and `body_name` are free strings passed on as typed, which
// the service resolves by the source's name lookups, so their texts say how in
// words of their own. The text of `station_name` ends by saying that a fleet
// carrier or a settlement is found by its name only in a search that includes
// them; that of `body_name` says that Spansh names no body for a station in
// space.
//
// `allegiance`, an enum of `search.AllStationAllegiances`, asks for what
// controls the station. `independent` finds the stations Spansh gives no
// allegiance, which are not those of independent factions alone, so its text
// names the kinds of station that have none either. It is given alone: beside
// another allegiance the domain refuses it (`search.ProblemOnlyAlone`), and the
// refusal says to search twice. The hint of an empty answer suggests more
// values only when one can be added (`widenStationAllegiance`).
//
// # Visits
//
// `visits` is a list of limits, each with `figure`, one of
// `search.AllVisitFigures` and required, and `min`, `max` or both, pointers with
// the bounds 0 and `search.MaxVisits`, so a given 0 is a limit. The domain
// refuses a limit with neither end, a figure given twice, a `min` above its
// `max` and a fraction for a count, in words that name `visits.figure`,
// `visits.min` or `visits.max`. The hint of an empty answer suggests only an end
// that can move (`widenVisits`), or to leave `visits` out.
//
// A row of each of the three tools, one of a rare goods search too, shows in
// `visits` the figures the limits name, in their order, each with `figure` and
// `value`, a 0 as 0. The domain picks them (`search.Station.Visits`), and
// `visitsOf` shows what it is given, a value as `sort_value` shows one, so a
// call without limits has no such property. `TestVisitsOnRows` holds it.
//
// Spansh does not document what it counts as a visit, how `trending_24h` is
// worked out, or how far behind the figures are. The texts of `visits` and of
// `sort_by` say so in one sentence, and no text calls a station busy or quiet.
//
// # What a row was matched on
//
// A row of `find_commodity_markets`, in both its answers, and of
// `find_ships_and_modules` gives `government`, `allegiance`, `material_trader`,
// `technology_broker` and `updated_at`, each only when the call gives the
// argument that filters on it: the one of the same name, and `updated_after` for
// the last. The request leaves each open, so the answer gives it. A list with
// one value counts, and so does one of every value; an empty list and a blank
// `updated_after` are no filter. With `independent` a row shows no `allegiance`,
// since Spansh gives none. `matchedOut` is the one definition and
// `stationFilterArgs.matchedOn` the one place that picks them, for all three
// places that build such a row. They are not in `stationBase`, which is
// `station_market`'s too, nor in the row of `find_stations`, whose own
// properties of these names are always there. Each text says first which
// argument the property depends on, and then has the words of the same property
// of `find_stations`, which alone would be false of a row nobody filtered
// (`TestMatchedOnRows`, `TestMatchedOnTexts`). What the request fixes is not
// shown: the services, the controlling faction, the body and the prohibited
// commodity.
//
// The answer of the two tools gives `max_age_days` when the call left it out:
// the greatest age of the data the search took, from the page
// (`search.StationPage.MaxAgeDays`), with rows or none, and no tool works a
// default out (`ageLimitOf`). So neither tool has a schema default for the
// argument, which the SDK would fill in before the handler could tell that the
// call left it out; each text states the default instead, held to `search` by a
// test. `TestAnswerSaysTheAgeTaken` holds it.
//
// # The time a record was updated
//
// `updated_after` is one rule in six searches, in `updated_after.go`:
// `find_stations`, `find_commodity_markets`,
// `find_ships_and_modules`, `find_bodies`, `find_stars` and `find_systems`. Each
// tool's text names its own record; that of the three station searches is the
// time of the station's whole record, not of its market, shipyard or outfitting
// data, whose age is `max_age_days`'. It is a free string, read by
// `readUpdatedAfter`. A value blank once trimmed is none; any other, once trimmed, is an RFC 3339
// time with its zone, or a date `YYYY-MM-DD`, read as 00:00:00 UTC of that day,
// refused otherwise (`updatedAfterNotATime`); and one later than the tool's
// clock is refused (`updatedAfterLater`), so no window the service cuts from it
// is inverted. A call is refused by the tool's own question first (for
// `find_commodity_markets`, neither a commodity nor `rare_goods`, or an
// argument `rare_goods` refuses; for `find_ships_and_modules`, neither a ship
// nor a module; the four others have none), then by these rules, and then by the domain's through
// `checkedStart`, and none of them reads a journal file or sends anything.
// `TestUpdatedAfterInEveryTool`, `TestOrderOfRefusals` and the cases of
// `TestRefusedArgumentsReadNoJournal` hold them.
//
// # Who may dock at a fleet carrier
//
// `stationBase`, the part of a row the four station tools share, gives two
// properties for a fleet carrier and for no other station:
// `carrier_docking_access`, the word of `search.Station.DockingAccess`, and
// `carrier_record_updated_at`, the time of Spansh's record of the carrier,
// absent when Spansh gives none. So `find_stations`, `find_commodity_markets`,
// a rare goods search among them, and `find_ships_and_modules` give them on a
// row, and `station_market` in `station`. The date is not that of a market,
// shipyard or outfitting, nor of the access, for which Spansh gives none, and
// no age stands beside it. `unknown` is never said to be open, and no text says
// what `none` lets in, that `all` means nobody is refused, that the access was
// true or checked at the record's date, or that Spansh cannot filter on it.
// `TestCarrierDockingAccessRows` holds the properties.
//
// The argument `carrier_docking_access`, one of the shared station filters and
// so none of `station_market`'s, is a list of `search.AllCarrierDockingAccesses`.
// It narrows the fleet carriers alone, and the domain refuses it without
// `include_fleet_carriers` (`search.ProblemNeedsFleetCarriers`), before any
// journal file is read and before any request. The service leaves the other
// carriers out after Spansh has answered, so the answer pages through Spansh's
// rows and not the rows shown, as `find_systems` does with `factions_absent`;
// the rule and the hint of both are `pageFacts.scanNav`'s.
// `pageInfoOf` reads that from the page's `CarrierScan`, never from the
// arguments: with it, `stations_scanned` and `stations_dropped` are shown, 0
// included; `next_page` is given whenever Spansh's answer goes on, on a page
// with no row too; and `hint` says what the page looked at and left out, that
// `total` counts the stations before that, and whether Spansh's answer goes on
// (`scanHint`). A page that looked at no station has the hint of any
// empty answer, and a call without the argument has neither count and the hints
// it had. `TestCarrierDockingAccessArgument` holds all of it in each search.
//
// The descriptions of the three searches share one sentence,
// `carrierAccessSentence`, directly after the one that says fleet carriers are
// left out unless `include_fleet_carriers` is true, and `station_market` has one
// of its own in the same place. `TestCarrierDockingAccessTexts` holds every text
// word for word, and `TestLargestAnswersHoldCarrierDockingAccess` that the
// largest answers the budget tests measure hold both properties on every row.
//
// # What a row of find_stations shows of them
//
// The description of `find_stations` says, in `criminalGovernmentSentence`,
// directly after `blackMarketsAfterTheUpdate`, what `criminal` is, then that
// Spansh lists prohibited goods for only some stations, what `updated_after`
// keeps, and what a row gives. `TestFindStationsNewTexts` holds these texts
// word for word.
//
// A row gives, after `technology_broker`, `government`, in the words of the
// input's `government`; `allegiance`, in the words of `find_systems`'
// `allegiance`, absent when Spansh gives none, as it does for nearly every
// station of an independent faction, so an absent allegiance does not mean
// there is none; and `body`, shown only when the row's `planetary` is true and
// Spansh names a body (`surfaceBody`). The three are `find_stations`' own row,
// not `stationBase`: the rows of the two other searches show the first two only
// for a call that filters on them (What a row was matched on) and never a body,
// and `station_market` shows none.
//
// # Warnings of values Spansh lists that the server does not map
//
// The five tools with a covered filter, `find_stations`,
// `find_commodity_markets`, in both its answers, `find_ships_and_modules`,
// `find_systems` and `find_bodies`, each embed `unmappedWarnings`, so their
// answers share one property, `warnings`, with one schema text. `warningsOf`
// words each of the page's notes (`search.UnmappedNote`), in the page's order,
// as one warning by one template: Spansh's list, its values each in double
// quotes with how many more were left out, or, when none is shown, how many
// there are, that this server does not map them, what is not found by the
// argument, what the tool's rows show of such a value, and that the server
// needs an update to read such a value and the model is to tell the user; a
// note that names no value, none shown and none left out, gives none.
//
// What a warning says of the rows is the one part that varies, and it must be
// true of the tool's rows. A tool gives it for each covered query field, in
// `warningWords.rows`: `rowsShowNo` where the row has the property, at least
// for a call that filters on it, and leaves it out for such a value, as in the
// three station searches, `find_bodies` and, for `allegiance`, `security`,
// `power_state` and `pledge_role`, `find_systems`; and `rowsShowSpanshsWord`
// for a property that keeps Spansh's own word, mapped or not, as `government` and
// `primary_economy` of `find_systems` do. The words of the
// three station searches come from the shared definition
// (`stationFilterWarnings`). `TestWarningWordsAreTrue` holds the words of every
// covered filter of each tool to what a row shows of a made-up value.
//
// Each tool gives its own subject, stations, systems or bodies whose system
// has such a value, and its own map of query fields names the argument; a note
// under `PledgeRole` names `pledge_role` and the row property `power_state`. A
// note whose field the tool does not map, or gives no words for, is an error,
// so no warning names a wrong argument. `warnings` is absent when the page has
// no note, an empty page keeps its warnings, a search from the player's system
// is warned as a named one, and a refused call has no page and so no warning.
// No description of the five tools speaks of the warning.
// `TestUnmappedWarnings` holds the words, and
// `TestLargestAnswersHoldTheWarnings` that the largest answers the budget
// tests measure hold every warning at its bound.
//
// # Where a search starts
//
// A search that leaves its starting system out, `reference_system`, or
// `from_system` of `system_distance` and `plan_route`, starts from the system a
// `PlayerSystem` function gives, which `app` builds from `Tracker.Place` and
// passes to `Register` in a `Journal`, with the journal folder flag's name; the
// answer then says so and how old the position is, on `Register`'s clock. The
// function is called only then, so a search that names its system reads no journal file; when it
// cannot give the system, the search does not run, and the text says why.
//
// Every search with a query, the seven searches and `system_distance`, starts
// through `checkedStart` in `start.go`, which checks the call's arguments by
// the domain's own rules before it reads a journal file: it runs the
// `Normalize` of the call's query built with a stand-in, `standIn`, for each
// name the journal files would give, the player's system and, for a role of
// `find_systems` with no `role_power`, the pledged Power, words a refusal as
// `toolError` does, and only then resolves the starting system, so a call the
// domain refuses on its own arguments reads no journal file; no text and no
// log line can hold a stand-in, since the domain names the value of such a
// name only to say that it is missing.
//
// The schema of `find_stars` holds every rule the domain has but that a name of
// a class is not blank; that of `find_stations` holds every one
// but that `carrier_docking_access` needs `include_fleet_carriers`, that
// `independent` is given alone in `allegiance`, those of an order's direction
// and name, and those of a limit of `visits` beyond its bounds, which the domain
// refuses here as in the two other station searches; `system_factions`
// has no query and resolves its system itself. `TestCheckedStart` holds the
// rule, and `TestRefusedArgumentsReadNoJournal`,
// `TestRefusedRoleReadsNoJournal` and the refusals of `find_commodity_markets`
// hold it through the tools. The log of such a search holds no text that can
// carry the system's name.
//
// # Names a list lacks
//
// One constant, `namesMatchedIgnoring`, gives the four descriptions that say
// how a name is matched against a list of Spansh's their words, "ignoring
// case, spaces and punctuation", with nothing of a final `s`, and a second,
// `nameRefused`, their words on a name its list lacks: it is refused, the
// refusal gives the names to choose from, and a caller unsure of a name gives
// the likeliest one, words that promise no whole list; a schema text is a
// struct tag, so a test holds every schema text that says so to the same
// words, and `station_name`, `body_name` and `star_name` say only "ignoring
// case".
//
// `toolError` turns a `*search.UnknownNamesError` into one text for the whole
// call: each unknown name as typed, with its list's word and its closest
// names, said once to be close by a final `s`, an abbreviation written out,
// spelling or a shared word, and never said to be spelled like the typed name
// or to be the one meant; each list once, whole and in order, said to be every
// such name Spansh lists; for a held-back list, the names that share a word or
// differ by a final `s`, the count of the list, and that none of the others
// shares a word; that no search was made; and what to do. Lists are added in
// order while the text stays within `toolkit.ResultBudgetChars`; a list that
// would pass it is left out whole, with its count, and the closest names stay.
// An unknown station name, an unknown body name, an unknown system and an
// unknown minor faction have their own texts: that of a body (`unknownBodyText`)
// is worded as a station's, and says too that Spansh holds only bodies that
// players have scanned.
//
// # Minor factions
//
// `system_factions`, in `system_factions.go`, lists every minor faction of one
// system, named or the player's, with each faction's influence, three lists of
// states, government, allegiance and whether it controls the system, none left
// out and no list cut. `find_systems` takes `factions_present`,
// `controlling_faction` and `factions_absent`, and the filters of the next
// section, shows `systems_scanned` and
// `systems_dropped` only with `factions_absent`, and pages through Spansh's
// rows, not the rows shown; the three station searches take
// `controlling_faction`, and every row of `find_stations` gives
// `controlling_faction`.
//
// # One faction in find_systems
//
// `faction_states`, `faction_government`, an enum of
// `search.AllFactionGovernments`, `faction_allegiance`, an enum of
// `search.AllFactionAllegiances`, and `min_faction_influence_percent` and
// `max_faction_influence_percent` describe one and the same minor faction, by
// `search.SystemQuery`'s `MatchesFaction`: one of those `factions_present`
// names, else the one `controlling_faction` names, else any of the system. The
// five texts hold one sentence of it, word for word, and those of
// `factions_present` and `controlling_faction` say what it asks of the factions
// they name (`TestRowFilterTexts`, `TestFactionNameTexts`). A row's `factions`
// and `factions_omitted` are what `search` keeps by the same rule: the named
// factions alone when the call names one, else those that meet the filters.
//
// # Limits in find_systems
//
// The two limits on influence and the three pairs on the control figures,
// `min_` and `max_` of `power_control_percent`, `power_reinforcement` and
// `power_undermining`, are pointers, so a given 0 is a limit, and their bounds
// are `search`'s. A least above the most of its pair is refused by the domain
// (`search.ProblemLeastAboveMost`) in words that name both arguments. The texts
// of the control figures say that a system no Power controls has none, and
// nothing of what a figure means.
//
// A row never shows a figure on the other side of a limit the call gave:
// `percentBeside` gives an influence and a control progress more decimals than
// one where one would, of a faction that meets the limit and of a named one
// that does not, and `arrivalWithin` rounds the matching station's distance
// down (`TestSystemFiguresKeepTheirSideOfALimit`).
//
// # One station in find_systems
//
// `station_service`, `station_name`, resolved as the station searches' is,
// `max_station_arrival_ls` and `station_large_pad_only` describe one and the
// same station of the system, by `search.SystemQuery`'s `MatchesStation`, and
// their texts share the words that say so and which stations do not count. A
// row shows `matching_station` (`name`, `arrival_ls`, `largest_pad`), the
// nearest to the arrival star of those that meet all that is given, and
// `matching_stations`, how many there are, only for a search with one of the
// four.
//
// # Government and primary economy in find_systems
//
// `find_systems` takes `government`, an enum of `search.AllSystemGovernments`,
// and `primary_economy`, an enum of `search.AllEconomies`; several values mean
// any of them. `government` has the words of `find_stations`' argument of the
// same name less the three that only stations have, so `criminal` asks for what
// Spansh calls Anarchy, while `anarchy` stays a value of `security`. A row shows
// both in Spansh's own words, mapped or not, and not in the words of the
// arguments, unlike its `allegiance` and `security`. The texts of the arguments
// and of the row's `government` say so, and that `none` is Spansh's own None:
// a system for which Spansh gives no government or no primary economy is found
// by no value of that argument. `TestFindSystemsGovernmentAndEconomy` holds the
// two.
//
// The description has nearly no room left under its 4,000 bytes, so what the faction
// state None finds is said in the text of `faction_states` alone
// (`TestFindSystemsAcceptsNone`).
//
// # Powerplay in find_systems
//
// `find_systems` also takes `powers`, `pledge_role`, an enum of
// `search.AllPledgeRoles`, and `role_power`, and its empty-answer hint
// names each the search used. A row shows every Power `search` keeps, with
// `powers_omitted`; `conflict_progress`, each entry `power` and `percent`,
// Spansh's figure times 100 to one decimal, with `conflict_progress_omitted`,
// absent when Spansh gives none; and `pledge_role`, said to be worked out by the
// server, absent when the row has none or the answer no `role_power`.
//
// The answer shows `role_power` when the call gave a role or a Power, and
// `role_power_is_pledged_power` and `pledge_as_of`, the time of the journal's
// last line about the pledge, only when the Power came from the journal
// (`pledgeOut`). The numbers a text gives, 12 Powers of at most 24 characters
// and 5 entries of conflict progress, are held to `search`'s constants by a
// test. The texts of the three figures of a controlled system and of `percent`
// say that they are Spansh's figures, that Frontier documents none of them,
// and what community tools read them as, in the reading of `statetools`'
// `politicsProgressSentences`
// (`TestPowerplayFigureTextsGiveTheCommunitysReading`).
//
// The text of `pledge_role` gives the three roles by the rule of
// `search.SystemInfo.RoleFor`, says that the server works the role out from
// Spansh's row and that no data it reads gives it, that Frontier's in-game
// manual, as players quote it, lets a Power acquire an unoccupied system only
// inside the control range of one of its Fortified or Stronghold systems and
// gives no distance, and that on 2026-12-11 Spansh's lists fitted the
// community's figures for that range, 20 ly from a Fortified system and 30 ly
// from a Stronghold, as what was seen that day and not a rule the server
// holds, and what the role cannot be given with, whose refusal,
// `search.ProblemNotWithRole`, has a text of its own.
//
// No text of `find_systems` gives a threshold of a system's Powerplay state,
// says that a system is contested or near a threshold, says what a role
// allows, or says whether a system must be in a Power's range to be
// undermined: `TestPledgeRoleTextsSayWhatIsWorkedOut` holds a list of words
// none may hold, `threshold` and `contested` among them.
//
// # The pledged Power
//
// A `find_systems` call that asks for a `pledge_role` and names no
// `role_power`, a name blank once trimmed being none, searches for the Power a
// `PlayerPledge` function gives, in `pledge.go`, which `app` passes to
// `Register` beside the `PlayerSystem`; it is called for no other call, so
// every other call reads no journal file for a Power and works with no journal
// folder; nor is it called for a call whose role the domain refuses on the
// call's own arguments, such as acquisition with `power_state`, which
// `TestRefusedRoleReadsNoJournal` holds.
//
// When there is no function, or it returns a `*NoPledgedPowerError`
// (`NoPledgeJournalFolder`, `NotPledged`, `PledgedPowerNotKnown` or
// `PledgeCouldNotBeRead`), no search is made, and the one text,
// `noPledgeText`, says that no `role_power` was named, why the server cannot
// supply the pledged Power, naming the journal folder flag and never a path,
// and that the model is to ask the user which Power to search for. A Power
// from the journal that Spansh's list lacks gets its own text,
// `journalPowerUnknownText`, which blames no argument, says where the name
// came from, gives Spansh's Powers as a refusal lists them, says that no
// search was made and asks for a Power, a name the call typed that its list
// lacks keeping its ordinary words beside it. The description and the text of
// `role_power` each say that the pledged Power's name is then sent to Spansh
// (`TestSystemsTextsSayWhereTheRolePowerComesFrom`).
//
// One rule, `start.journalToolError`, decides what the log of a search that
// read the journal gets, by whether it read the player's system, the pledged
// Power or both, so that the log of a search by the pledged Power holds no
// text that can carry the Power's name, whether or not the system was named,
// as that of a search from the player's system holds none of the system's.
//
// # Bodies
//
// `find_bodies` takes `body_name` and `find_stars` `star_name`, each passed on as
// typed and resolved by the service through one lookup, so their texts share the
// words of the stations' `body_name` on how it is matched. The lookup does not
// tell a star from a planet: `star_name` with a planet's name finds nothing, and
// the hint of the empty answer sends the caller to `find_bodies`. `body_type` is
// one word of `search.AllBodyTypes`; `star` beside a filter that leaves stars
// out is not refused and finds nothing, and the hint says to leave it out.
//
// `find_bodies` takes `system_power_state`, an enum of
// `search.AllPowerStates`, and `system_controlling_power`, and a body row
// shows both, each absent when Spansh gives none; its text says that a body's
// row carries no list of a system's Powers, so `find_systems` with `powers` is
// the search by a Power that is present without control.
//
// `find_bodies` takes `genera`, an enum of `search.AllGenera` with at most
// `search.MaxGenera` items, passed to `search.BodyQuery.Genera` as given;
// several mean any. Its text is the one text of a search tool that names
// `exobiology_log`, whose genus names the words are, and
// `TestBodiesGeneraTexts` holds that no description and no other schema text
// of a search tool names it. A body row shows `genera`, the body's genera
// that Spansh lists, present only for a query that reads genera
// (`search.BodyQuery.ReadsGenera`: genera or biological signals asked for)
// and when Spansh lists a genus the server knows; a row of a search by genus
// with none cannot come from `search.Service`, and `bodiesOutput` refuses it
// as an error. An empty answer of a search by genus suggests allowing more
// genera or leaving them out.
//
// A body row shows `rings` only when the call gives `ring_types` or
// `ring_hotspots`, and what a ring lists is the service's to say
// (`search.Ring.HotspotsOmitted`): with `ring_hotspots` the hotspots of the
// minerals asked for alone, and with `ring_types` alone its most numerous kinds,
// at most `search.MaxRingHotspots`, in the service's order, with
// `hotspots_omitted`, how many more kinds Spansh lists, absent for none. Spansh
// does not tell a ring with no hotspots from one nobody reported any for, so the
// texts never let "not listed" be read as "none there": that of `hotspots` says
// what its absence means in each of the two cases, and that of `signals` that
// Spansh can list kinds the row does not. `TestRingHotspots` holds the ring and
// the texts.
//
// # A star's class
//
// `find_stars` takes `spectral_class` and `luminosity_class`, lists of at most
// `search.MaxStarClasses` names that the service resolves against Spansh's
// lists, any of which will do. Their texts say what surprises in Spansh's
// classes: that `M` finds only the stars with no digit, and that `V` does not
// take in `Va`, `Vab`, `Vb` and `Vz`.
//
// # Faction times and names
//
// Every time shown beside faction data is the record's `updated_at`, said to
// be one time for the whole record. A faction's name is not matched against a
// whole list, so its six schema texts say "ignoring case" and that the name
// is sent to Spansh, in one run of words a test, `TestFactionNameTexts`, holds
// them to, and they are exempt from `namesMatchedIgnoring` as `station_name`
// is.
//
// # Values Spansh no longer lists
//
// A `*search.SourceValueMissingError` gets one text, `valueMissingText`,
// matched before the text of any other contract error: it names the argument's
// value when the error has one and the string Spansh no longer lists, says
// that Spansh has probably renamed it, that no search was made, that the
// server must be updated before it can ask for this again, and, when it names
// a value, that the other values are not affected, or, when it names none,
// that the string is checked on every search of that kind, so none can be made
// and another value is no way round it, and never says that Spansh returned
// something. A search from the player's system gives the same text, and its
// log line names the list and the missing string, which are the adapter's own,
// and never the detail.
//
// # Sort orders
//
// The six searches whose names start with `find_` take `sort_by` and
// `sort_direction`, one of `search.AllSortDirections`. The orders are an enum
// of the search's own list: `search.AllSystemOrders`; `search.StationSortsFor`,
// 43 in `find_stations` and `find_ships_and_modules` and 45 in
// `find_commodity_markets`, which alone has `price` and `quantity`;
// `search.AllBodyOrders`, 51 in `find_bodies`; and `search.AllStarOrders`, 35
// in `find_stars`. Left out, both, a call is nearest first, but best price
// first for a named commodity. The rule for what is left out and for what is
// refused is the domain's, in the `Normalize` of the query, so an order that
// needs a direction and has none (`search.ProblemNeedsDirection`) is refused
// before a journal file is read; this package words the refusal. No argument
// has a default in its schema, since the SDK would fill it in before the domain
// could tell a direction that was given from one that was not: the texts state
// the defaults.
//
// All but `find_systems` take `sort_name` too, a free string passed on as
// typed: the name an order takes, which the service resolves with the call's
// other names. In the station searches `economy_share` takes an economy; in
// `find_bodies` `material_percent` takes a raw material, `atmosphere_percent` a
// gas, `solid_percent` a part of the solid body, `signals_of_kind` a kind of
// surface signal and `ring_hotspots` a mineral; in `find_stars` `ring_hotspots`
// alone takes one. An order that takes a name is refused without one
// (`search.ProblemNeedsName`), and a name beside any other order, the default
// among them, is refused (`search.ProblemTakesNoName`). The two refusals hold
// no word that is true of one kind of search alone; the text of `sort_name`
// names the orders that take a name, so it is each kind of search's own.
//
// A row shows `sort_value`, what it was sorted by, from the `SortValue` the
// source gave and from no other field of the row, whenever there is one: a
// number to twelve significant digits (`significant`), so that rows that differ
// show it, 0.57 times 100 is 57 and a very small number is not 0; a time as
// `updated_at` is written; and Spansh's own word, which can differ from the
// row's `security`, `power_state`, `system_power_state` or `government`. It
// stands also beside the row's own property of the same name. It is absent by
// distance and by price, and where Spansh has no value, never 0.
//
// When the page says that the source has a value for nothing found (the
// `NoSortValueFound` of the page), the hint says that the rows are in no order
// of it (`noSortValueHint`), with the name of an order that takes one, after
// what it says of absent factions or of carriers left out, if anything. The
// tool never judges it from the rows shown, since the rows with a value can be
// those that were left out.
//
// A `*search.SourceOrderMissingError`, an order whose field Spansh's list of
// sortable fields no longer holds, gets a text of its own, `orderMissingText`,
// and not `valueMissingText`, which would say that the server cannot search for
// a field it can still filter on. The log line of such a search from the
// player's system names the list and the field, and never the detail.
//
// What every sorted search shares is in `sort.go`: the argument
// `sort_direction` and the property `sort_value`, the wording and the sentence
// of the hint. The orders and the text of `sort_by` are each kind of search's
// own. Those of the station searches are in `station_sort.go`: one `sort_by`
// for the two tools without a commodity, and a `sort_by` and a `sort_direction`
// of `find_commodity_markets`' own, since what is said there of every order but
// distance is false of a price, which has a direction of its own and whose rows
// of one value stand in no order of distance. Those of `find_bodies` and
// `find_stars` are in `body_sort.go`, a `sort_by` and a `sort_name` for each,
// since `find_stars` lacks 16 of the orders and its texts name none of them. A
// sort by a material, a ring or a kind of signal adds nothing to a row but
// `sort_value`, and the text of `sort_by` says so, and that a body with several
// rings or belts goes by its lowest value ascending and its highest descending.
// `station_market` and every search a tool makes inside itself take no order
// and stay nearest first. `TestStationSortArguments`, `TestStationSortValue`,
// `TestStationSortRefusals`, `TestStationNoSortValueHint` and
// `TestStationSortTexts` hold the station searches' part, and
// `TestBodySortArguments`, `TestBodySortRefusals`, `TestBodySortValue`,
// `TestBodyNoSortValueHint` and `TestBodySortTexts` that of the bodies and the
// stars.
//
// # Ships and modules
//
// The description of `find_ships_and_modules` names each of Spansh's three
// models of frame shift drive, and says that a module is named by Spansh's
// name in full and that an abbreviation such as `FSD` is refused with the
// names to choose from; no text of a search tool reads `FSD` as a name.
//
// `max_ship_price_cr` is one limit for every ship in `ships`, and is refused
// without ships (`search.ProblemNeedsOther`); a module's `max_price_cr` stands
// in its item, and one offer must meet it with the name, the class and the
// rating. An offer for which Spansh gives no price meets neither, and the texts
// say so.
//
// # The price in a market
//
// `find_commodity_markets` takes two price limits, on the figure a row shows as
// `price_cr`: `max_price_cr`, the most to pay for a unit when buying, and
// `min_price_cr`, the least to be paid for one when selling. The one of the
// other intent is refused by the domain, in words that name the right one
// (`search.ProblemWrongSide`), rather than guessed at. Every price limit of the
// two tools is a pointer with the bounds of `search.MinPriceCR` and
// `search.MaxPriceCR` in its schema (`priceProp`), so a given 0 is refused and
// never read as no limit, and none has a default. `TestRowFilters` holds what
// each such argument asks, refuses and suggests, and `TestRowFilterTexts` the
// texts.
//
// # Rare goods
//
// `find_commodity_markets` takes `rare_goods`: with it, the search
// is for the stations Spansh marks rare goods as coming from
// (`search.StationQuery.HomeRareGoods`), nearest first unless the call names
// another order, and a row gives
// `home_rare_goods`, each good's `commodity`, `price_cr`, the price the player
// pays, and `supply`, every figure shown when it is 0, with
// `home_rare_goods_omitted`, and no `price_cr` or `quantity` of its own; the
// answer then has `rare_goods` true and `intent` `buy`, and a
// page of its own is mapped by `rareGoodsOutput`, which refuses a row with no
// rare good.
//
// `commodity`, `min_quantity`, here the least supply, with no default, and
// `max_price_cr` narrow that search to a good that meets all that is given
// (`search.RareGoodFilter`), and `home_rare_goods` and its count then speak of
// such goods alone. Only a search that names the good has `commodity` in its
// answer, the source's name from the page, and `rare_good` and `home_station`
// true on every row (`TestFindCommodityMarketsRareGoods/a_named_good_is_marked`).
// Spansh does not say which commodities are rare, so a search for one that
// finds nothing suggests that the commodity may be no rare good.
//
// Spansh's marks stand on the entries of a station's market, so a home station
// whose market does not list its good now is not found. The schema text of
// `rare_goods` says so, and so does the hint of a rare goods search that found
// nothing at all (`homeStationNotListedHint`), but not that of a page past the
// end or of one whose fleet carriers were left out by their docking access.
//
// A row of a named commodity gains `rare_good` and `home_station`
// from Spansh's two marks of its offer, each absent otherwise, and keeps a
// price or a quantity of 0.
//
// Neither `commodity` nor `intent` is required by its schema, and `sort_by`
// and `max_age_days` have no schema default, since each default depends on
// what is searched for and the SDK would fill a schema default in before the
// handler runs: the description and the schema texts state each, and
// `Normalize` applies them. The tool's own rules of the call, checked before
// any journal file is read or anything sent, refuse a call with neither a
// commodity nor `rare_goods` (`noMarketQuestion`), and a rare goods call that
// gives `intent` `sell`, `min_price_cr`, `sort_by` `price` or `sort_by`
// `quantity`, whose rows have no figure of either, naming each it gave in one text, in that order; a commodity with no intent
// is the domain's to refuse, and the handler runs the domain's check of the
// arguments, through `checkedStart`, before it reads a journal file, so that
// call too reads none. The arguments a rare goods search refuses are one list,
// `rareGoodsRefusals`, which the refusal reads and to which
// `TestRareGoodsSentenceListsWhatIsRefused` holds the sentence of the
// description that lists them.
//
// Its description holds `rareGoodsSentences`, between the sentence on how the
// commodity is matched and the one on the age of market data: the two marks,
// the rare goods search, what narrows it and what it refuses, the two default ages, built from
// `search.DefaultMarketMaxAgeDays` and `search.DefaultRareGoodsMaxAgeDays`,
// that Spansh holds no allocation limit and what the supply of a rare good
// means is not known, that Frontier has said each commander has a personal
// allocation of a rare good, which nothing the server reads gives, and what a
// search to sell a rare good found on 2026-12-11, said to be what Spansh held
// that day and not a rule of the game; `TestRareGoodsTexts` holds them and
// every schema text of the rare goods word for word, the most rare goods a row
// lists to `search.MaxRareGoods`. The server holds no list of rare goods, and
// no text gives a figure for an allocation.
//
// # One station's market
//
// `station_market`, in `station_market.go`, is the seventh search: it gives
// the market of one station found by its name, through `Searcher`'s
// `StationMarket` (`search.Service.StationMarket`), which makes one name
// lookup and one search. Like every search it starts through `checkedStart`,
// with the stand-in for a left-out `reference_system`, so a `station_name` of
// only spaces, which the schema lets through and the domain refuses, reads no
// journal file (`TestRefusedArgumentsReadNoJournal`); it joins the lists of
// searches the tests keep, pages, and holds `referenceSystemSentence`, but
// not `referenceSystemOnlySentence`, since it has no `reference_system_only`.
//
// Its arguments are `station_name`, required by the schema and passed on as
// typed, whose text is `find_stations`' word for word but for its last
// sentence, on the kinds of station a search leaves out, which the description
// of `station_market` says of both kinds; `reference_system`,
// with a text of its own that says the station nearest it is shown;
// `include_fleet_carriers`, with the text of `stationArgs`, and
// `settlementArg`; and `pageArgs`, whose `limit` has the maximum and default
// of `search.MaxMarketEntries` and `search.DefaultMarketEntries`. It takes
// none of `stationArgs`' filters. `TestStationMarketTexts` holds every text
// shared with another tool to that tool's words, since a struct tag cannot
// take a constant.
//
// The answer gives `reference_system` and the player's location as every
// search does; `station`, the ten properties of `stationBase`, two of them a
// fleet carrier's alone;
// `other_stations_named`, always shown; `market_updated_at` and
// `market_age_hours`, both absent when Spansh gives no time, and
// `market_age_hours` also when that time lies more than `futureSkew` after
// now; `commodities`, the domain's page of the entries for sale or wanted,
// in its order, each with `commodity`, `category`, the two marks `for_sale`
// and `wanted` taken from `search.MarketOffer.ForSale` and `Wanted` (the tool
// compares no figure itself), the four figures, each shown when it is 0, and
// `rare_good` and `home_station` with the texts of `find_commodity_markets`'
// row; `total` and `not_traded`; `prohibited_commodities` with
// `prohibited_commodities_omitted`; `page`, `next_page` by the rule of
// `pageFacts.hasMore`; `hint`; and `data_source`.
//
// Its fixed texts are its own. `prohibited_note`, present exactly when
// `prohibited_commodities` is absent, says that Spansh lists no prohibited
// goods for the station and that this does not mean it prohibits none. Its
// three hints, present exactly when `commodities` is empty, are written by
// `noCommodityHint`, not by `pageFacts.nav`, whose empty hint says no station
// matched: a page past the end names the last page; a market whose entries
// are all neither for sale nor wanted gives their count; and no market says
// so. A `*search.NoStationOfTheNameError` gets `noStationOfTheNameText`
// through `domainError`: the lookup offered the name, the search found no
// station of it among the kinds searched, the switch for each kind left out,
// or, when every kind was searched, to check the name, and that no market was
// read. The numbers its texts give, the demand of 2 and the 25 prohibited
// goods, are held to `search.DefaultMinDemand` and
// `search.MaxProhibitedCommodities`, and "above 0" to `search.DefaultMinSupply`
// being 1. No text it gives says that a station prohibits nothing because
// Spansh lists no prohibited goods for it
// (`TestStationMarketTexts/never_says_nothing_is_prohibited`), and its largest
// answer is held to the budget by `TestLargestAnswerFitsBudget/station_market`.
//
// # Route plots
//
// `plan_route` is two calls in one tool. A call with `plot_id` collects a route
// asked for before, through `Searcher.CollectRoute`, and any argument but
// `limit` and `page` beside it is refused by name, also with its default as its
// value, since a plot cannot be changed. Any other call asks for a new route,
// through `Searcher.PlanRoute`. So the schema requires no argument, and
// `checkNewRoute` asks for the two a new route needs, `to_system` and
// `use_neutron_stars`; the tool never picks the latter, because flying into a
// neutron star's jet is the player's choice. Only `limit` and `page` have a
// schema default, and every yes or no and every number whose 0 means something
// is a pointer, so that one not given is told from one given.
//
// A new route is checked in this order: the tool's own two questions; the
// drive's name, by the `DriveByName` function; the domain's rules of the query,
// with a stand-in for a start not named; all before anything is read. Then the
// player's ship is read, by the `PlayerShip` function, only when
// `search.NeedsPlayerShip` says the call needs it, and the player's system when
// the call names no start. The domain completes the ship, by the rules of its
// section "The ship of a route", and refuses what is missing before it sends
// anything. Both functions come from `app`, since this package may not import
// the state side or the game's tables.
//
// A missing figure is refused with every argument that would fill one, the
// drive once for all the figures it gives, and with why the ship did not give
// it: `figureReasonWhy` has words for each reason of `search.AllFigureReasons`.
// A ship that cannot be read is a `NoPlayerShipError`, whose text names the
// journal folder's flag for a folder problem, never a path, and what the call
// must give to do without. No text offers a guessed figure.
//
// An answer to a call for a new route always says what was asked, each figure
// with where it came from, the ship that was read and the two ranges, also with
// `status` `still_plotting`. One to a call with `plot_id` says it once the route
// is complete, from Spansh's echo, which holds values alone: no origin, no
// drive's name and no ship, and the schema texts say so. An answer without a
// route has a `hint` and neither `stops` nor `jumps`, so that it never reads as
// an empty route. The ship is given by its type and id; its name is not known
// here.
//
// The warnings are constants beside `shipWarnings`, each given only with its
// cause: a complete route starts with a full tank, the ship has no fuel scoop,
// a module changed after the loadout, the hold of the ship flown is not known,
// and the maximum fuel used rests on one source. Nothing is said of wear, of
// how much a jet damages, or that a scoop is required for a boost, for which
// there is no source.
//
// The text of every failure is in `route_errors.go`. Each about a plot Spansh
// gave an id for holds the id, so that an accepted plot can always be
// collected. No figure, system or plot id of a call may reach the log, and the
// text of an error can quote any of them, so `routeToolError` logs the kind of
// an error and never its detail, also for a route from a named system.
// `TestRouteErrorsStayOutOfTheLog` holds it.
//
// The tables' figures in the texts of `guardian_booster_ly`,
// `neutron_boost_factor`, `fsd_injection_grade` and `drive` are held to
// `gamedata` by a test in `app`. The texts that state a rule of the game are
// `neutronJetSentences`, `fuelScoopWarning` and `oneSourceFuelWarning`, and
// those schema texts.
//
// # Imports
//
// Imports nothing of the state side. Reaches data only through `search`, never
// an adapter.
//
// Tools reach a data source only through the search domain, which verifies
// every result.
package searchtools
