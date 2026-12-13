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
//
// # Reading typed names
//
// A typed name of each of the ten open vocabularies is read as typed alone:
// `resolveName` finds a name of the source's list only as `match.Match` does,
// equal once case, spaces and punctuation are set aside, and a final `s`
// dropped or an abbreviation written out finds none. A name the list lacks is
// an `*UnknownNameError`, built by `refusal`, that holds the name as typed,
// the count of its list in `ListSize`, and its closest names in `Suggestions`,
// each once, ranked in five steps: the names that fit once a final `s` is
// dropped from each word of both (`match.MatchDroppingS`); for a module's name
// alone, the name found by its abbreviations written out through the function
// the `Service` was given through `WithModuleAbbreviations`, a `search.Option`
// that `NewService` takes after its two arguments; the closest names by
// letters (`match.Match`); the names that share a word with it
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
// arguments. A row keeps at most `MaxFactions` factions: the named ones first,
// each faction of `FactionsPresent` and the controlling one when asked, then
// those in an asked state, `FactionsOmitted` counting only those in an asked
// state left out; whether a faction controls its system is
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
// and `StationService`, one service. `BodyQuery` takes `SystemPowerStates` and
// `SystemControllingPowers`, the Powerplay state and the controlling Power of
// a body's system, any of each. Every Power name of a call, of
// `ControllingPowers`, `Powers`, `RolePower` or `SystemControllingPowers`, is
// resolved through `VocabPower` with the call's other names, the body's after
// the query's other names, the list fetched once for all of them, so that one
// refusal names every unknown name.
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
// asked for, a row of a `StationService` search with no station that answers
// it by `SystemQuery.MatchesStation`, the one rule (the station has a type, is
// neither a fleet carrier nor a settlement, and offers the service), and a
// body whose system is in none of `SystemPowerStates` or controlled by none of
// `SystemControllingPowers`.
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
// others; and, in place of the stations a `StationService` search alone has a
// source return, the matching station nearest the arrival star,
// `MatchingStation`, and how many match, `MatchingStations`.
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
// # Rare goods
//
// `StationQuery.HomeRareGoods` asks for the stations that some rare good comes
// from: `Normalize` refuses it with a market part, ships or modules
// (`ProblemNotInSet`, for the field `HomeRareGoods`), since each kind of data
// has its own age limit, and with no market part its sort is by distance and a
// sort by price is refused by the rule that exists; a `MaxAgeDays` of 0 is
// `DefaultRareGoodsMaxAgeDays`, 30, since where a rare good comes from still
// answers the question when the market is weeks old. Such a query runs only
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
// and a row of any other search that lists one; the rows are in order of
// distance, and every rule of any station query holds as before.
//
// After verification `Service` keeps at most `MaxRareGoods`, 4, twice the most
// seen at one station, of a row's rare goods, the first in the source's order,
// and counts the rest in `RareGoodsOmitted`. For a query with a market part,
// the row's `Market` offer carries the two marks as the source gives them, and
// verification asks nothing of them. No list of rare goods is held: the marks
// are the one source.
//
// # Imports
//
// Imports no HTTP, no MCP and no adapter.
package search
