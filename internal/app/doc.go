// Package app builds the server. It is the one place that creates every
// dependency and connects them, so the program and the end-to-end tests run
// the same wiring.
//
// In full, it builds the server and wires every dependency into it.
//
// # The server's instructions
//
// Its instructions name the kind of question every tool answers, the
// reputation with the superpowers among those of `commander_ranks`, in fewer
// characters than `maxInstructionsChars`, 4,090, since Claude Code cuts
// instructions at 4,096; a test holds the words of each tool,
// `TestInstructionsNameTheFactionSearches` holds the two runs of words that
// name the searches by a minor faction and `system_factions` to at most 110
// characters together, and `TestSignalsClauseOfTheInstructions` holds the
// clause of `current_system_signals`, after that of `current_system_politics`,
// to at most 120 characters, and `TestInstructionsWordsForFinesAndBounties`
// the clause of `fines_and_bounties`, after that of `unclaimed_vouchers`, to
// its words and at most 120 characters, and
// `TestInstructionsNameTheTradeLogBriefly` the words of `trade_log`,
// `tradeLogWords`, the player's market purchases and sales, their profit, and
// smuggling prices, to its words, once, right after the semicolon that ends
// the clause of `fines_and_bounties`, and to at most 90 characters from the
// space before the tool's name to the semicolon, and
// `TestInstructionsNameSynthesisBriefly` the words of `synthesis`,
// `synthesisWords`, right after those of `material_trade`, to its words and at
// most 90 characters from the space before the tool's name to the semicolon,
// and `TestInstructionsNameCurrentMarketBriefly` the words of
// `current_market`, `marketWords`, the prices, stock and demand at the last
// commodity market opened, to its words, once, right after the semicolon that
// ends the clause of `ship_cargo`, and to at most 80 characters from the space
// before the tool's name to the semicolon,
// and `TestInstructionsSayWhereTheRolePowerComesFrom` holds the one sentence
// on a search by Powerplay role, `rolePowerSentence`, which says that such a
// search takes the pledged Power from the journal files when no Power is
// named, to its words, right after the sentence on where a search starts, and
// to at most 100 characters. `TestInstructionsNameTheStationMarket` holds the
// words that name `station_market`, `stationMarketWords`, one named station's
// market and the goods it prohibits, to its words, once, right after those of
// the commodity market search, and to at most 60 characters from the space
// before them to the semicolon. `TestInstructionsNameTheStationFilters`
// holds the clause that names the filters of `find_stations`, which ends
// with a government or prohibited commodity, to its words, once, and to at
// most 40 characters more than the clause it replaced.
// `TestInstructionsShortenedWords` holds the
// fifteen runs that were shortened to make room for new tools, each tool
// keeping its name and the kind of question it answers: each run that came is
// in the instructions once, none that went is in them, and the runs that went
// hold at least 160 characters more than those that came.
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
// boundary. It gives the search `gamedata.WriteOutAbbreviations` through
// `search.WithModuleAbbreviations`, because `search` imports no `gamedata`.
package app
