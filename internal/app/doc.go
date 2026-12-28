// Package app builds the server. It is the one place that creates every
// dependency and connects them, so the program and the end-to-end tests run
// the same wiring.
//
// In full, it builds the server and wires every dependency into it.
//
// # The server's instructions
//
// Its instructions are an overview, by area, of the kinds of question the
// server answers: the searches (stations, commodity markets and one named
// station's market, shipyards and outfitting, bodies, stars, star systems
// and their minor factions, the distance, and a real route between two
// systems), then the player's state (where
// they are, the ship, the route, what they hold, engineering, missions,
// ranks with the reputation with the superpowers and with any minor faction
// met, the game's lifetime career statistics, vouchers and fines, trades,
// storage, Powerplay, the system they are in, and exobiology). They name no
// tool, since a model sees every tool's
// name and description before it loads any, and a tool a later change adds
// is covered by an area, not by a clause of its own. They keep the rules a
// model needs before it calls a tool: that a search near a system lists the
// nearest first, or a commodity's best price, and can be sorted by many other
// fields instead, `sortedSearchesSentence`; where search data comes from and how
// old it can be; that the player's state is read from the journal files on
// this PC, and that every answer says how old it is and what it could not
// find; to tell the user what an answer says refreshes a value the question
// needs; where a search starts, from the system the user names or else from
// the system the player is in; that a search by Powerplay role that names
// no Power takes the pledged Power from those files, `rolePowerSentence`;
// and that the server only reads.
//
// They have at most `maxOverviewChars`, 3,200, characters, which leaves room
// under `maxInstructionsChars`, 4,090, since Claude Code cuts instructions at
// 4,096. `TestInstructionsAreAnOverviewByArea` holds that every tool the
// server offers has an area of its table, that each area's words are in the
// instructions, that no tool's name with an underscore is, and the length;
// `TestInstructionsRules` holds the key words first and the rules on search
// data, the state and where a search starts; `TestInstructionsSayToPassOnARefresh`
// the words to pass on a refresh, in the sentence on the player's state;
// `TestInstructionsSayTheSearchesCanBeSorted` `sortedSearchesSentence`, to its
// words, once, between the overview of the searches and the sentence on where
// search data comes from; and
// `TestInstructionsSayWhereTheRolePowerComesFrom` `rolePowerSentence`, to its
// words, once, right after the sentence on where a search starts, and to at
// most 100 characters.
//
// # The pledged Power and other wiring
//
// It builds the search tools' `PlayerPledge` function, `pledgedPower`, from
// `Tracker.Pledge`, the question `powerplay_status` asks, so the two tools
// cannot disagree, and passes it to `searchtools.Register` beside the player's
// system: a pledge that is known, pledged and with a Power a line named gives
// the Power as the game names it, with the time of the last line about the
// pledge; a `commander.FolderError` is `NoPledgeJournalFolder`; a commander
// who is not pledged, whether a line says they left or no line says anything,
// is `NotPledged`; a pledge that is not known, or whose Power no line named,
// is `PledgedPowerNotKnown`; any other error, the end of the call's time among
// them, is `PledgeCouldNotBeRead`; and the view's read counts go to the call's
// log line, and no journal value does.
//
// `TestPowerplayFiguresAreReadAlikeInBothTools` holds the texts of
// `find_systems`' four Powerplay figures and `current_system_politics`' to the
// same four phrases of the community's reading, with no import across the
// boundary. `TestGeneraAgreeWithSearch` holds `search.AllGenera` to the
// names of `gamedata`'s genus table, each in lower case with each space as
// `_`, Radicoida excepted by name, because Spansh's list of genera has no name
// for it, so that a genus `exobiology_log` names works in `find_bodies`. It
// gives the search `gamedata.WriteOutAbbreviations` through
// `search.WithModuleAbbreviations`, because `search` imports no `gamedata`.
//
// # The ship and the drives of a route
//
// It hands `plan_route` two functions, in `route_ship.go`. `playerShip`, beside
// the player's system and pledge in the `searchtools.Journal` of `journalOf`,
// gives a ship of the player's from `Tracker.JumpShip`, the ship flown or the
// one an id names, as `search.PlayerShip`: figure by figure, each value or its
// reason, with no rule of its own, and without the ship's name and ident, for
// which `search` has no place. A `commander.FolderError` is
// `NoShipJournalFolder`, any other error `ShipCouldNotBeRead`; the view's read
// counts go to the call's log line, and no journal value does. `driveByName`
// finds a drive of `gamedata`'s table by a typed name, and offers the closest
// names, or all of them, for one that fits none.
// `TestEveryFigureReasonReachesTheTool` walks `commander`'s reasons, and
// `TestRouteTextsAgreeWithTheTables` holds the figures and the drives' names in
// the schema texts of `plan_route` to `gamedata`'s tables.
//
// A call for a route waits for its plot through `Options.Clock`'s Sleep, by
// `search.WithWait`, so no in-process test waits. The end-to-end tests in
// `route_e2e_test.go` ask on the recorded set of the scenario RT1, and none on a
// plot of its own: they hold that what a route for the player's ship sends
// names nothing of the ship, that one start is sent however a route is
// collected or a second one asked for, that no log line holds anything of a
// call, and what the journals leave unknown of a ship.
//
// The HTTP caller sends `buildinfo.UserAgent`, which `TestSearchSendsUserAgent`
// holds for every request of a search.
//
// # The documents for players
//
// The tests here hold three documents to the server, since only this package
// builds it whole. `TestToolsDocumentCoversEveryTool` holds docs/tools.md to
// one heading, "## `tool_name`", for each tool offered: a tool added, renamed
// or removed needs its section changed. `TestReadmeExamples` holds each JSON
// example of README.md to one that parses and starts elite-mcp.exe with
// arguments the program has.
//
// `TestRowFieldsHaveFilters` holds the owner's standing rule for the six
// searches `find_stations`, `find_commodity_markets`,
// `find_ships_and_modules`, `find_bodies`, `find_stars` and `find_systems`:
// each field of a row has an argument that filters on it, if Spansh can filter
// on it. Each field at an end of a row's schema, whatever its depth, has
// exactly one entry, either the argument, in the test's own table, or a reason
// why there is none, in docs/features.md under "Row fields no argument filters
// on". The reasons stand in that document and nowhere else, and each starts
// with one of three openings: Spansh cannot, for a filter a live search showed
// Spansh ignores; the server's own, for a count of what the row leaves out; or
// the sort's own, which the test takes for the field `sort_value` alone, what
// the row was sorted by, shown only because the search sorted by it.
// That a filter is not built, or that nothing asked for it, is no reason, and
// the test refuses it. So a change that adds a field to a row adds its
// argument with it, unless one of the three reasons holds.
package app
