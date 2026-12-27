// Package scenarios holds the owner's questions from
// `docs/acceptance-questions.md` as executable scenarios: each one's tool
// call, the `Check` any correct answer passes, and its recorded Spansh answers
// in `internal/scenarios/testdata/<id>/`, or those of the scenario its `SetOf`
// names, read through `Set` by its `SetID`, or the hand-built journal folder
// it is asked against, in `internal/scenarios/testdata/journals/<name>/` with
// the time it is asked at, read through `Journals`, or both. Each stored
// journal folder is written by a builder in the package's tests, and `-update`
// rewrites it.
//
// # Checks and live checks
//
// A state scenario, one with a journal folder and no recorded set, also has a
// `LiveCheck`, whose findings hold the name of a check and a field and never a
// value; a scenario with a recorded set has none, so that no live test sends
// the real player's system to Spansh. A state scenario's `Check` may also
// assert what the bundled tables of `gamedata` say of what its answer names,
// such as an engineer's system or the highest grade they offer on a kind of
// module, written out here, because the package imports no project package, or
// what a rule of `gamedata` gives, such as the merits the next Powerplay rank
// takes or the word of a reputation with a superpower; its `LiveCheck` asserts
// no such fact.
//
// No `Check` asserts anything that depends on the day it is asked, since
// `cmd/elite-mcp` asks each scenario on the real clock, on a folder moved in
// time that does not keep the weekday: `PP1`'s check asserts the shape of the
// weekly Powerplay cycle, and its dates and its sum are held on a fixed clock
// by its golden answer and by `app`'s `TestCycleMeritsThroughTheReader`.
//
// The folder `signals`, of `SG1` and `SG2`, names its carriers by
// `journaltest`'s made-up names, which `TestSignalsFolderNamesMadeUpCarriers`
// holds, and keeps every expiry of a signal source twenty minutes or more from
// the time it is asked at, so that a test on the real clock sees the same
// signal sources expired; no `Check` of `SG1` passes an answer that holds a
// carrier's name anywhere, and the `LiveCheck` of `SG1` to `SG3`, which writes
// the two carrier types out itself, finds a carrier's row that has a name.
//
// The folder `market_trades`, of `TL1` to `TL3`, the scenarios of
// `trade_log`, names well-known public systems and stations and the game's
// own commodities; every count and price in it is made up and shows no rule of
// the game, and each station's government is one of the game's words assigned
// by hand, which shows no real station's government. Its two files are of a
// build before update 4.5.0.0 and of that update, and its one government
// symbol of a criminal station is written as Anarchy in the first and as
// Criminal in the second. The checks of the three assert every figure, each
// row and its order exactly, the folder's own values written out here: the
// profit of a sale is its total less its average price paid times its count,
// a sale of goods not bought has none and is counted apart, and the stolen
// sale with no black market mark is among the smuggling prices. No call names
// `since`, which would keep other trades on a folder moved in time. Their
// `LiveCheck` asserts no figure and no number of rows: where the trades count
// from, the three lists, each trade's kind, names and figures, that no
// purchase is marked `not_bought` and no sale so marked has a profit, that
// `total` covers the trades shown, that the totals' trades are their buys
// plus their sales, and that each smuggling price has a sale or more and a
// mark; and, for `TL2`, that every trade is a sale with a mark.
//
// The folder `market_file`, of `CM1` and `CM2`, the scenarios of
// `current_market` with `CM3` on the folder `commander`, which holds no
// `Market.json`, is one login docked at a well-known public station and the
// game's `Market.json` of that station, of the same market id, written a
// minute later: eight of the game's own commodities, with made-up ids and
// figures that show no rule of the game, five of them with a stock or a
// demand above 0 and three with neither, a rare good and one marked illegal
// elsewhere among the three. The checks of `CM1` and `CM2` assert every field
// of each row shown and its order exactly, the folder's own values written
// out here, and the count left out. Their `LiveCheck` asserts no figure, no
// number of rows and no bracket's range: `market_as_of` given unless the
// market is listed in `not_known`; the commodities a list; each row's name,
// code and figures, each a whole number not below 0; a stock or a demand
// above 0 in every row; `total` covering the rows shown; `not_traded` not
// below 0 when given; and `player_at_this_station` true or false unless it or
// the market is listed; and, for `CM2`, at most 2 rows.
//
// The folder `exobiology`, of `EX1` to `EX5`, the scenarios of
// `exobiology_log`, names well-known public systems and bodies, Sol's moons
// and Mars and two bodies of Alpha Centauri, and the game's own genera and
// species, but one made-up species of one made-up genus, which the bundled
// tables lack; every id, time, sale value and bonus is made up and shows no
// rule of the game. Its two files are found by the walk, the older one only by
// walking back into it. In the older file a species is analysed on Europa and
// a death follows, which clears that analysis and keeps the body; a body is
// mapped with no genera; and on Mars one species is dropped by the Log of
// another. In the newer file one sale line of two items is matched, the first
// to the older of two analyses of its species, on Mars, and the second, of the
// species the death cleared, to none. The checks of the five assert each
// record, its genera, its genera not analysed and its species exactly, the
// folder's own values written out here, with the base values of the species
// table of `gamedata` and whether a value is in doubt, its words not asserted;
// genera and species in any order within a record, and the records in order.
// Those of `EX1` and `EX2` also assert `removed_by_deaths` exactly, the one
// species the death took out, its base value and the death's distance from
// `as_of`; and those of `EX3` to `EX5` that there is none, since that species
// was on Europa, which they do not ask for. Their `LiveCheck` asserts the
// shape alone and no figure, name or number of records: where the log counts
// from; each record with a body or else a body id, its genera lists of texts,
// each species with a progress of the five words, its values whole numbers not
// below 0 and `sold` only on an analysed species; `total` covering the
// records; the unsold figures whole numbers, those not known and in doubt not
// above the species; `removed_by_deaths`, when given, a species count above 0,
// its values not below 0 and a time; and `no_record` a list of texts; and, for
// `EX2`, every species analysed and not sold; for `EX4` and `EX5`, `no_record`
// given, with at most 3 names.
//
// The folder `career`, of `ST1` to `ST3`, the scenarios of
// `career_statistics`, and `FR1` to `FR4`, those of `faction_reputation`, has
// two well-known public systems, Mother Gaia, a faction of the game's own
// story, and otherwise made-up factions, figures and reputations. In the
// older file a login writes statistics no answer shows and a jump to Sol gives
// the reputation with five factions; in the newer the player logs in in Alpha
// Centauri, with other statistics, one section of a made-up name among them,
// and other factions. One faction is in both files with different figures,
// two have equal ones, one is below 0 and two are at 0. The checks assert
// every section, figure, faction, reputation and system shown and their order
// exactly, the folder's own values written out here, and the names not found.
// A time they assert as its distance from `as_of`, since `cmd/elite-mcp` asks
// the folder moved in time; the golden files of `app` hold the times
// themselves. Their `LiveCheck` asserts the shape alone and no name, figure or
// number of rows: `statistics_as_of` given unless the statistics are listed in
// `not_known`, and `figures` an object of numbers in every section; where the
// reputations count from, each faction with its system, its time and a
// number, and `total` covering the rows; each count not below 0 and each list
// of names a list of texts; and, for a question that names sections or
// factions, the names not found given, with at most the names asked; for `FR2`
// and `FR4`, the highest figure first and none of them 0.
//
// The folder `engineers` is that of `EN1` to `EN5`, the scenarios of
// `engineers`, and of `EP3` and `EP5`, plans on a kind of module with one
// engineer, whom the player has unlocked at rank 3. `EN4` names an engineer
// who works on ships and one who works on foot: its check asserts what the
// engineers table says raises the rank with the first, and that it is not
// known for the second. `EN5` asks for the engineers who work on a
// "generator": its check asserts the kind of module the word was read as,
// Shield Generator, and the four engineers with the grade each offers. In
// `EP3` the rank rises along the one entry, and in `EP5` over two that share
// it: their checks assert the rolls of each grade, that no grade is marked
// `rank_must_rise_first`, and that the count is an estimate. The players of
// `EP1`, `EP2` and `EP4` are at rank 5 with each engineer, and their checks
// assert that the count is exact.
//
// The `LiveCheck` of every plan, `EP1` to `EP5`, asks how the parts of the
// answer agree, and carries no value: `estimate` is given of the plan and of
// each entry, unless the plan is not known, and is true of the plan exactly
// when it is of an entry; `rank_rise_note` is given exactly when the plan's is
// true; an entry with a marked grade is an estimate and gives exactly one of
// `extra_rolls`, each row a grade of 1 to 4 and 1 to 3 rolls, and `do_first`;
// and an entry with none marked gives neither. That of `EN4` asks for a text in
// `how_to_raise_rank` of every row, and for no number of rows.
//
// # What an answer says of its own request
//
// The folder `plan` is that of `EP1` and `EP2`, and of `TR2`, a trade that
// must leave alone what the plan of `EP1` needs: the player holds 2 Arsenic,
// the one material that could pay, and the plan needs more than both, so its
// check asserts no option, the reason and `options_ruled_out_by_plan` 1. The
// ships of the folders `plan`, `cargo` and `powerplay_cargo` have a made-up
// name and ident, and the checks of `EP1`, `EP2`, `TR2` and `CG1` to `CG3`
// assert the `ship` of the answer as exactly a type and an id, so that no
// answer of theirs that gives a name or an ident passes. No `LiveCheck`
// asserts that: one answer of `cmd/elite-mcp`'s tests passes every live check,
// and its ship has a name, as that of `EP4` has. The `LiveCheck` of each
// question whose answer gives a ship asks for a ship with a type, or for
// `ship` in `not_known`.
//
// The folder `fleet`, of `SS1`, `SM1` and `SM2`, has five modules in storage,
// one of them a small fixed beam laser, whose rating the server does not know:
// `SM2`, which asks for the A-rated ones, asserts three rows and
// `left_out_not_known` 1, and `SM1`, whose other filters rule the laser out,
// that there is no such count. The folder `materials`, of `MA1` to `MA3`, has 6
// Ship Flight Data, whose cap is not known: `MA2`, which asks for the materials
// at their cap, asserts `left_out_not_known` 1. `PR1` asserts `player_system`,
// the system its jumps are counted from. Their `LiveCheck` asks for each count,
// when given, to be a whole number above 0, and for `player_system` as a text,
// or in `not_known`, when a route is plotted.
//
// # A ship named by its id
//
// A scenario whose call names a ship of its hand-built folder by its id, in
// `ship_id`, sets `ShipFromFolder`, since that id is no ship of the real
// player's: asked of a real journal folder, the live test first calls
// `ShipListTool`, `stored_ships`, with no argument, of the same program, and
// makes the scenario's call with the arguments `Scenario.LiveArgs` gives from
// that answer, `ship_id` the `id` of the first row of `ships`, or with no row
// that of `flying`, or with neither left out, a `flying` that holds no `id`
// naming no ship, every other argument the scenario's own; the id is passed on
// as the whole number the answer gave, without loss, 0 as 0, and never the
// hand-built folder's id, and an id that is not a whole number of 0 or more is
// `ErrNoLiveShipID`, whose text holds no value. `SL7` and `EP4`, on the folder
// `hangar`, take their ship so; `cmd/elite-mcp`'s `TestLiveState` makes both
// calls, judges a failed first call as a failed call, and prints nothing of
// the first answer or of the id it passes on.
//
// # The route
//
// RT1 and RT2 are the scenarios of `plan_route`, and one route: from Sol to
// Maia for one made-up ship. RT1 types every figure in its call. RT2 types
// none, and is asked against RT1's set and the folder `route_ship`, whose
// player is in Sol aboard a ship of the same figures, with 64 t in the hold and
// no fuel scoop. So the server must send RT1's requests, now from the journals:
// the replay server accepts no form but RT1's golden one, which holds nothing
// of the ship but its figures. The set holds the two system lookups, the start,
// one answer that the plot runs and the finished plot; its plot, and the copy
// in `spansh`'s replay set, are one real plot of public systems.
//
// Their checks assert what no other route Spansh may find changes: the ends,
// the settings, each figure with its origin and the ranges and `min_jumps` they
// give, and of the way itself only that it is whole (`routeIsWhole`). An answer
// collected by `plot_id` has no origins, so the live test of `cmd/elite-mcp`
// puts it together with the answer to the call that asked, and checks both as
// one.
//
// RT1 has no journal folder and so is asked live, twice: by itself, and from
// the player's system. Both send one request, which gives one plot, or two when
// Spansh plots it again. RT2 has a recorded set, and is never asked live. No
// other scenario may ask Spansh for a plot without the owner's word: each keeps
// a free service busy for most of a minute.
//
// # The search by the pledged Power
//
// `Y12` is a search asked against a Powerplay folder and an edited set: it
// names neither its system nor its Power, so it is asked against the stored
// folder `powerplay`, whose player is in Sol and pledged to a Power that does
// not exist in the game, and against a set of its own made by hand, not
// recorded, a copy of `Y3`'s with that Power written where Jerome Archer stood
// and added to the list of Powers, as its manifest says; its golden request
// holds the player's system and the pledged Power and nothing else of the
// folder, and, since it has a recorded set, it has no `LiveCheck` and no live
// test asks it. Its check requires the answer to have started from the
// player's system and to name the pledged Power in `role_power`, with
// `role_power_is_pledged_power` and `pledge_as_of`; `cmd/elite-mcp`'s
// `TestProcess` asks it of a child process.
//
// A check of a search by role states the rule of `search.SystemInfo.RoleFor`
// again itself (`roleByTheRule`, through `roleFollowsTheRule`), since the
// package imports no project package, and `TestScenarios` keeps the two
// together. The checks of `station_market`, `MK1` and `MK2`, state the least
// demand at which a station wants a commodity, `search.DefaultMinDemand`,
// again themselves (`leastDemandWanted`), for the same reason, and
// `TestScenarios` holds them to the real server's marks.
// `TestRecordedSystemRowsNameNoPlayersStation` holds every station a
// recorded system answer of a set embeds to a made-up name that starts with
// `Example`.
//
// # The sets of the filters on what a row shows
//
// The sets of `S11`, `M8`, `M9`, `P5`, `B8`, `Y15` and `Y16` are recorded from
// Spansh and trimmed, each with its manifest's note of what was cut and what
// was renamed: a station or a faction whose name may be a player's is given a
// made-up one, and no fleet carrier is kept. Their checks assert that every
// row shows a value inside the limit asked for, in the one offer, faction or
// station the question is about, and not in several of them together.
//
// # The sorted searches
//
// The check of `Y17`, the systems being undermined the most, asserts what any
// correct answer holds, also just after a weekly reset, when every figure can be
// 0: each row within the distance asked for, with a controlling Power, a
// `power_undermining` and a `sort_value` equal to it, and the rows in falling
// order of `sort_value`. A row for which Spansh has no figure to sort by has no
// `sort_value`, and fails the check: such rows stand last, after the many
// systems near Sol that a Power controls. Its set is recorded and trimmed as the sets above are, and holds
// Spansh's list of the fields a system search can be sorted by, a copy of the
// one in `spansh`'s replay set, which the server asks for before the search.
//
// The check of `S12`, the stations visited most in the last six hours, asserts
// no figure and no number of rows either: each row within the distance asked
// for, with a `sort_value` that is a number of 0 or more, and the rows in
// falling order of it. The figure stands in `sort_value` alone, since a row's
// `visits` holds only what a call limits, so no other property is compared
// with it. A station for which Spansh gives no visits has no `sort_value`, and
// fails the check: such stations stand last, after the many near Sol that have
// the figure, and 0 is a figure like any other. Its set is recorded, trimmed
// and completed with a copied list as `Y17`'s is.
//
// The checks of `B9`, the bodies with the highest share of Polonium, and `T4`,
// the most massive stars, assert the filters, a `sort_value` that is a number
// and never rises from row to row, and that a row without one stands after every
// row with one (`fallingThenWithout`); the first row of an answer has one. In
// `B9` a row may be above one before it by up to 0.0001, since Spansh orders a
// share by a rounded value; `T4`'s masses have no such allowance. They assert no
// count, name or figure. Neither question asks for what a row shows elsewhere:
// `B9` has no `materials` filter, and no row of a star has a mass, so
// `sort_value` alone holds what the rows were sorted by. The two sets are
// recorded and trimmed as the sets above are, each with a copy of `spansh`'s
// list of the fields bodies, and so stars, can be sorted by.
//
// # What a row was matched on
//
// `M6` and `P4` join a station filter with an offer, and a row then shows what
// the filter matched: their checks read the raw material trader and the human
// technology broker off each row. The services `M6` also asks for stand on no
// row, so its golden request and the server's own check of each row hold them.
//
// # The sets with fleet carriers
//
// The sets of `S10` and `M7`, the searches narrowed by who may dock at a fleet
// carrier, are made by hand and not recorded, as their manifests say: a real
// carrier is a player's own, and an answer that holds one is never recorded.
// Every station in them is made up. The name of every fleet carrier starts
// with `Example Carrier`, its `market_id` and `id` are below 1,000, and it has
// no `carrier_name`; `TestRecordedCarriersAreMadeUp` holds the three rules for
// every carrier in a station answer of any set. The two golden requests hold
// nothing of `carrier_docking_access`, which the server applies itself. Their
// checks assert that a carrier's row has an access the call asked for and the
// time of its record, that a row of any other kind has neither, and that the
// stations looked at are those shown and those left out together.
//
// # Who runs the scenarios
//
// The in-process tests in `app`, the child-process tests and the live tests in
// `cmd/elite-mcp` all run these. Imports no project package. It is test
// support: only test files import it.
//
// The in-process tests in app and the child-process tests in cmd/elite-mcp run
// the same scenarios against the same recorded sets and journal folders, so
// the two levels cannot drift apart, and the live tests run the same calls
// against the real Spansh or the real journal folder. It imports no project
// package; the test that uses a set hands it to spanshtest, and the test that
// uses a journal folder hands it to journaltest.
package scenarios
