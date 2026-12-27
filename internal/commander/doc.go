// Package commander is the player's state and the rules that build it, in the
// project's own vocabulary.
//
// It owns the events it consumes, the Source interface a reader of the game's
// files implements, the batch and side-file types that cross that interface,
// and the typed error for a journal folder that cannot be used. It owns the
// rules that build the player's state from the events (State), the needs that
// decide how far back into older files a question reaches, with the one cap on
// that walk (LookBack), and the Tracker the tools ask, which runs every
// question through the same steps and hands out copies. It is given the time
// as a function, never reads the clock itself, and starts no goroutine.
//
// It imports no file access, no MCP and no adapter, and never sees a raw
// journal line: the journal package decodes the lines into the events declared
// here. It asks gamedata for the normal form of a symbol, which vessel codes
// are not a ship, the kind of a slot, what the tables say of a module code and
// a star class, a stock power plant's capacity, a frame shift drive's figures,
// a Guardian FSD booster's bonus, an organic species' base value and a genus's
// name. It asks jumprange for the optimal mass that a loadout line's jump
// range contains, and holds no formula of the range itself.
//
// # The contract and its events
//
// In full, it is the player's state domain. Its contract: the events for
// sessions, location, the ship's identity, the ship's loadout with its rebuy
// cost and its modules, their engineering and ammunition (`ShipSeen`,
// `FittedModule`), the module lines (an engineering roll, a purchase, sale,
// swap, store, mass store or retrieval), the materials (`MaterialsListed`, the
// game's full list, and `MaterialsChanged`, amounts with their sign, with
// `Synthesised` beside the spend of a synthesis, the materials its line lists,
// as `ModuleEngineered.Ingredients` says which spend is a roll, so that a
// replay can compare it with a recipe; no rule of `State` reads it, and a
// synthesis stays one change since the list), the Powerplay lines, each
// requiring its time alone and giving whatever else it holds, a Power named as
// the game writes it (`PledgeListed`, with the Power, the rank, the merits and
// the seconds pledged; `PledgeJoined`; `PledgeLeft`; `PledgeDefected`, with
// the Power left and the Power joined; `MeritsGained`, with the gain and the
// total; `PowerplayRankChanged`, with the Power and the new rank), the
// reputation line (`ReputationListed`, the number of each of the four
// superpowers), the politics of the system that `Located`, `Jumped` and
// `CarrierJumped` carry, read apart from the place (`Politics`: four texts of
// the system and three parts, the Powerplay part, the factions and the
// conflicts, each with its `Part`, `PartAbsent`, the zero value, so that a
// place event built with no politics is that of a line with none of their
// keys, `PartGiven` or `PartUnreadable`, which holds nothing; and the four
// bounds `MaxFactions`, 12, `MaxFactionStates`, 8, `MaxPowers`, 16, and
// `MaxConflicts`, 8, past which a list makes its part unreadable), the cargo
// lines (`CargoListed`), the engineer progress lines (`EngineersListed`, a
// login's list, and `EngineerUpdated`, a line for one engineer, each entry an
// `EngineerReport`), the mission lines (the login's mission list, the
// `MissionLists` of `LoginListsArrived`, the event that ends a login;
// `MissionAccepted`; `MissionEnded`, completed, failed or abandoned;
// `MissionRedirected`; `MissionCargoMoved`), the rank lines (`RanksListed`,
// `RankProgressListed`, `Promoted`, each by `Ladder`), and the voucher lines
// (`VoucherAwarded`, a bounty or a combat bond, and `VouchersRedeemed`, each
// part a `FactionAmount`), the crime and payment lines, in `crime_events.go`,
// each requiring its time alone and giving whatever else it holds
// (`CrimeCommitted`, a `CommitCrime` line in either form or in both, the old
// form's `Faction`, `Fine` and `Bounty` and the new form's `Jurisdictions`;
// `CrimePaid`, a `PayFines` or `PayBounties` line, by its `CrimeKind`,
// `CrimeFine` or `CrimeBounty`, which its `Line` turns back into the journal's
// name of the line, with its `AllFines` and `Faction`; `CrimeRecorded`, a
// `CrimeConfirm`, `CrimeBountyPayoff` or `Surrender` line, which says which by
// its `CrimeLine`, with its `Jurisdictions`; each entry a `Jurisdiction`, with
// its type, its name, given only for a `Faction` or a `Power`, and its fine,
// bounty, confirmed, confirmed fine and confirmed bounty; no event holds a
// victim), and the fleet lines (`StoredShipsListed` and `StoredModulesListed`,
// the game's two lists of what is in storage, each entry a `ListedShip` or
// `ListedModule`; `ShipBought`; `ShipSold`, a sale or a sale on rebuy;
// `ShipTransferStarted`; `ShipRedeemed`; `StoredModuleSold`;
// `StoredModuleFetched`; `ModuleBoughtIntoStorage`; whether a module or a ship
// is hot is in no event, no stored module or ship held, and neither
// `StoredModule` nor `StoredShip`, since the game's update 4.5.0.0 writes it
// nowhere), the market trade lines, in `trade_events.go` (`CommodityBought`, a
// `MarketBuy` line, and `CommoditySold`, a `MarketSell` line, each requiring
// its time, the commodity's code as the line writes it, the count and the
// line's figures, whole numbers 64 bits wide of any sign, and giving the
// display name and the market only when the line gives them; a sale also
// gives its `AvgPricePaid` and its three marks, `BlackMarket`, `Stolen` and
// `Illegal`, each an `Opt[bool]` as the line wrote it), the station's
// government that `Docked`, `Located` and `CarrierJumped` carry
// (`StationGovernment`, the line's display text of it, or else its symbol,
// read apart from the rest of the line), the exobiology lines, in
// `exobiology_events.go`, each symbol kept as the line writes it and each
// display text beside its symbol (`OrganicScanned`, a `ScanOrganic` line, with
// its scan type as written, its system's address, its body's id, a `BodyID`,
// its species, and its genus, variant and three display texts, each an `Opt`;
// `OrganicDataSold`, a `SellOrganicData` line, with its items in the line's
// order, each an `OrganicItem` with its species, its `Value` and `Bonus`,
// whole numbers 64 bits wide, and its genus, variant and three display texts;
// and `SurfaceSignalsFound`, an `SAASignalsFound` line, with its system's
// address, its body's id, its body name and its genus list, an `Opt` of a
// list given whatever its length, each entry a `SurfaceGenus` with its symbol
// and display text), the statistics line, in `statistics_events.go`
// (`StatisticsListed`, a `Statistics` line, requiring its time alone, with its
// sections, each a `StatisticsSection` with the game's own name, its figures,
// each a `StatisticsFigure` of a name and a number, and how many of its values
// are not shown, and with how many of the line's own values are no section; no
// section and no figure is named here, and the two bounds
// `MaxStatisticsNameBytes`, 80, and `MaxStatisticsFigure`, the largest whole
// number a `float64` holds with every one below it, are what `journal` leaves
// a value out by), the body id of `BodyApproached` (`BodyID`, an `Opt`: 0
// is a valid id, the main star), and the signal line, in `signals.go`
// (`SignalDiscovered`, one
// signal of a system, requiring its time alone, with the system's address, the
// type as the game wrote it, the name, the kind of signal source, its threat
// level, its seconds left, and its spawning state, faction and Powers;
// `AllSignalTypes`, the closed list of the 18 signal types the server knows,
// in the order an answer shows them, the two carrier types, `FleetCarrier` and
// `SquadronCarrier`, last, a word on it only as written, case and all; and
// `SignalNameRead`, the one rule for which types a name is read, a listed type
// that is not a carrier's, so that a carrier's name, another player's, is
// never read, nor the name of a type the list lacks or of a line with no type,
// `journal` asking it and holding no list of its own), with `ShipSwitched`
// also saying what became of the ship flown before, stored or sold, in the
// project's own vocabulary (a field the game may leave out is an `Opt`, and
// ids are typed 64-bit integers), the `Source` interface the journal reader
// implements, with one method for each side file (`Status` for `Status.json`,
// `ModulePower` for `ModulesInfo.json`, `Route` for `NavRoute.json`, `Cargo`
// for `Cargo.json`, `Market` for `Market.json`), the `Batch`, `FileRef`,
// `Header`, `SideFile`, `Status`, `ModulePower`, `Route`, `CargoFile` and
// `MarketFile` types that cross it, and the typed `FolderError`, whose text
// names the problem and never the path. `MarketFile` is the commodity market
// the player last opened, of whatever station it is: each value the file may
// leave out is an `Opt`, the market id a `MarketID`, the station's display
// text beside its name, and its items, in the file's order, each with its code
// and its category's code as written, their display texts beside them, seven
// figures and four flags, each as written; it holds no raw line and nothing of
// the file but what the reader reads. `SideFileKind` names each side file for
// a warning, `MarketSideFile` naming `Market.json`.
//
// A `Batch` never holds a raw journal line. A `SideFile` is `SideAbsent`,
// `SidePresent`, `SideNotReady`, content that was not whole through every try,
// or `SideUnusable`, whole content the reader refused, and a `ModuleDraw`'s
// `Power` is an `Opt`, not given for a module the file lists with no figure
// and never read as 0.
//
// # State and its rules
//
// `State` is the one implementation of the rules that build the player's state
// from events (sessions and commanders, place, the ship's identity, credits
// and legal state, and a loadout kept for each ship), which a replay can drive
// one event at a time. It keeps, for each commander, the history of the ship
// flown, the one record of which ship was flown when: an entry for the first
// ship the journals held show and one for each change to another ship, two
// ships being the same when their id and type are, each with its time and the
// ship's id and type; the time of the first ship and the time since which the
// ship flown now has been flown, which the cargo rule and the walk read, are
// its first and last entries' times, and the ship at a time is that of the
// last entry at or before it, none when the first is after it. A ship's name
// and ident are read from a line by one rule, on a login, a loadout line, a
// rename and a listed ship: a name that is empty or only spaces means the ship
// has no name, and a name not given keeps the one held; an ident that is
// empty, only spaces or not given keeps the one held, so a login's empty ident
// never blanks a loadout line's; the ident is the player's own or the one the
// game gave the ship.
//
// The legal state is the game's word, passed on unchanged:
// `AllLegalStateWords` is the closed list of the nine words the server knows,
// the seven Frontier's journal manual lists and `Allied` and `Thargoid`, which
// are in the community's documentation of the journal; a word not on it,
// compared without regard to case, is kept with `WarnLegalStateNotListed` in
// the status and the cargo view, and an empty word or one of only spaces is
// not known.
//
// The credits are the balance of `Status.json` when the file holds one that
// is not older than the latest login's `GameLoaded`, and else that login's.
// No journal line after the login is applied to a login's balance, so
// `StatusView` then carries `WarnCreditsFromLogin` in its `Meta`, a warning
// that holds no value. The game writes `Status.json` without a balance once
// it has closed.
//
// # The loadout and the ship's power
//
// The loadout is the game's last `Loadout` line for the ship, patched by every
// module line since until the next one replaces it; what a module line does
// not say (the engineering of a module bought, the effect and modified values
// of one retrieved, whether a module that entered a slot is on) is held as not
// known, never guessed. Among the loadout's figures is the rebuy cost the line
// gave (`ShipFigures.Rebuy`), held with the line's time for every ship whose
// loadout is kept, the ship flown or not, which no module line or roll changes
// and the next loadout line replaces, also with not given. Each module's
// ammunition in its clip and in its hopper (`Fitted.AmmoInClip`,
// `Fitted.AmmoInHopper`) is the line's and follows the rule of its on and
// priority: kept through a roll on the module in place, and not known for a
// module that entered its slot since. None is held for a passenger cabin,
// whose `AmmoInClip` the journal's documentation gives as its number of
// places; `TakesNoAmmunition`, from `gamedata`'s `passenger_cabin` kind, is
// the one place of that rule. Nothing works out a rebuy cost or an ammunition
// count.
//
// From the loadout and the side files it works out the ship's power (the
// capacity, from the plant's engineering or the stock table; the draw from
// `ModulesInfo.json`, which the game writes only when the modules panel is
// opened, so often in an earlier session; the draw is the sum of the figures
// the file gives, and a module it lists with no figure adds nothing and takes
// no `PowerMW`: the server reads the journals back to the file's time,
// `Loadout` needing the commander's ship at or before it; a file the journals
// show was written while the player's ship was another than the one flown now,
// by the history of the ship flown, gives no draw, `PowerFileOfAnotherShip`,
// with no figure, no warning and no stale flag, decided before the rest, the
// player's ship staying theirs while they are in its SRV or fighter; otherwise
// the draw is stale when a module line or a change of ship comes after the
// file, a change after a file of the ship flown now meaning the player left it
// and came back, or when the journals held do not show the player's ship at
// the file's time, no comparison of modules deciding it; a file that is not
// stale is used only when it lists the ship's own power plant in its slot, and
// otherwise was written in another vessel, such as the SRV, and the draw is
// not known, `PowerPlantNotListed`; a ship in storage, asked by its id, gets
// no draw, `NotTheShipFlown`, whatever state the file is in) and the plotted
// route from `NavRoute.json`.
//
// # What a jump depends on
//
// What a jump of a ship depends on, in `jump_ship.go`, is a set of figures
// (`JumpFigures`), each known, or not known with one of the closed list
// `AllJumpReasons`: `no_loadout`, no loadout line of the ship in any journal
// file; `no_loadout_in_look_back`, none in the last 180 days;
// `not_written_yet`; `changed_since_loadout`; `not_given_by_loadout`;
// `not_in_table`, a code the server's table lacks; and `ship_not_flown`, for
// the hold of a ship in storage. A figure a change left unknown stays unknown:
// no stock figure takes its place, since a route plotted on a guessed drive can
// strand the player.
//
// The unladen mass and the main tank are the last loadout line's, also after a
// module change, whose time stands beside them. The drive is the module in the
// drive's slot, as its row of `gamedata`'s table. The optimal mass is the
// `FSDOptimalMass` among the drive's own modified values, of the loadout line or
// a later roll, when those are known and hold one. Otherwise it is the one the
// line's `MaxJumpRange` contains, worked out through `jumprange` when the line
// is applied, from that line's range, masses, drive and booster alone, and it
// holds only while no module line has touched the drive's slot; after that it
// is not known until the next loadout line, which the game does not write after
// a roll. The maximum fuel per jump is the drive's own `MaxFuelPerJump`, or,
// when its values are known and hold none, the table's, which
// `MaxFuelFromTable` says; a value of its own that is no number above 0 is not
// replaced by the table's. The booster's bonus is the table's for the Guardian
// FSD booster held, 0 with none, and 0 for one the loadout line gave as switched
// off, also once a swap has moved it. A fuel scoop is fitted when one is held,
// and is not when at least one module is held, none is a scoop and the module
// table holds every one that is not cosmetic; otherwise it is not known.
//
// `State.JumpFiguresOf` gives these for a ship's id, flown or not, and is what
// a replay reads after each event. `Tracker.JumpShip` gives the same, from the
// same code, with whose ship it is, its identity and the tonnes in its hold
// (`JumpHold`): what the rules of the cargo give for the ship flown.
//
// # Materials
//
// The materials are the game's last list, replaced whole by the next, with
// every change since applied in file order and each count it touched clamped
// after every event, at zero and at the cap `gamedata` works out; a material
// whose grade is in doubt or in no table has no cap and is kept. The game
// writes no line for the materials of a Powerplay rank reward, so nothing is
// applied for one; for the time since the last list the materials keep whether
// a Powerplay line was applied, a `PledgeListed`, `PledgeJoined`,
// `MeritsGained` or `PowerplayRankChanged`, and whether it was a
// `PowerplayRankChanged`; a `PledgeLeft` and a `PledgeDefected` do nothing to
// them: a list clears both, a line while no list is held changes nothing, and
// neither changes a count or `ChangesSinceList`.
// `Materials.RankChangedSinceList` says the second, and `MaterialsView` and
// `EngineeringInputsView` then carry `WarnRankRewardNotCounted` in their
// `Meta` while the materials are known, a warning that holds no value.
// `State.MaterialCounts` is what the materials replay reads, a
// `MaterialCountsHeld` with the counts, the list's time and
// `PowerplaySinceList`, and `MaterialWarnings` the warnings of the materials
// an answer shows.
//
// # Cargo
//
// The ship's cargo is `Cargo.json` when it names the ship, was written while
// the ship flown was, and is not older than the newest cargo line of the ship,
// and otherwise the last cargo line that listed the ship's hold; a file or
// line of the SRV never changes it, and a switch of ship drops it. The hold's
// capacity is the last loadout line's; every sum (tons, stolen units, room,
// what the `MaxCargoRows` limit leaves out) is worked out here. A cargo row's
// `PowerplayGood` is `gamedata.IsPowerplayGood` of its normal code, never of
// its display name, joined where the cargo is built, and
// `Cargo.PowerplayTotal` is the units of such goods of every kind, those past
// `MaxCargoRows` included, counted as `UsedT` counts a row; no warning comes
// of it. The cargo view carries the ship flown (`CargoView.Ship`), the one the
// status gives, from the snapshot the hold is of, or why it is not known: the
// `ship` of `ship_cargo`.
//
// # The plotted route
//
// The route of `NavRoute.json`, in `route.go`, is judged against the player's
// place: the jumps, the distance and the stops ahead are counted from the
// player's system when it is a stop of the route. A route plotted carries that
// system (`PlottedRoute.PlayerSystem`), on the route or not, the
// `player_system` of `plotted_route`. When the place is not known it says why
// instead; the stops are then the whole route, with no warning, and `OnRoute`
// is false because nobody knows, not because the route was plotted from
// elsewhere. With no route plotted, or a route not known, it is not set.
//
// # Engineer progress
//
// The progress with the engineers, kept by id, is the game's last list, which
// replaces everything held, with every single line since merged into it: a
// line sets what it gives and keeps what it leaves out, and adds an engineer
// not held; the percentage toward the next rank is the figure of the line that
// gave it, with its time, and is not known once a single line changes the rank
// without one; the stage and the rank each carry the time of the line that set
// them; a stage the closed list lacks and an engineer in no table are kept;
// `State.Engineers` is what a replay reads one event at a time,
// `EngineerWarnings` the warnings of what an answer shows, `AllEngineerStages`
// the closed list of stages, `StageNotMet` among them, and `MaxNamedEngineers`
// the most engineers one question names.
//
// # Missions
//
// The missions are the login's last list, the game's word on what is open: a
// mission it does not name is dropped, one it names as complete is ready to
// hand in, one it names as failed is failed, and one not held is added as a
// stub with its id, name and expiry, the list's time plus its seconds left; a
// mission's details come only from its acceptance, with the place the state
// held then as its origin; an end removes it, a redirect sets its destination
// and, back at its origin, makes it ready to hand in, and a cargo depot line
// sets its delivery progress; a mission past its expiry is shown as expired by
// the clock the view is taken at. The walk looks for the acceptance of every
// mission the list names as active or complete, and a stub still without one
// says why; a stub the list named as failed is not looked for, `NotLookedFor`
// while older files are left. `State.Missions` is what the mission check reads
// one event at a time, `AllMissionStatuses` the closed list of statuses
// (`active`, `ready_to_hand_in`, `failed`, `expired`), and `MaxMissionRows`,
// 30, the most one view lists.
//
// # Ranks
//
// The ranks are the login's last lists of ranks and progress, each ladder with
// the time of its line; a promotion raises its ladder to the number it names
// and sets its progress to 0 with the promotion's time, and progress is
// otherwise the figure of the last login, since the game writes no line for
// it; the names are `gamedata`'s, and a number the table lacks is kept with a
// warning; `State.Ranks` is what the rank check reads, and `AllLadders` the
// closed list of ladders in the order an answer shows them.
//
// # The voucher ledger
//
// The voucher ledger is an estimate kept by kind, bounties and combat bonds,
// and by faction: an award adds to its faction's entry; a redemption takes
// from each faction it names its amount before a broker's cut, never below
// zero, never adds or makes an entry, and counts each part that names no
// faction; a death clears it. It counts from the last death, or else from the
// oldest journal file read, the oldest on the PC or the oldest within the
// look-back, the reason given from the closed list `AllCountsFromReasons`; its
// need walks back to a death or to the end of the walk, so the answer does not
// depend on what was asked before; `MaxVoucherRows`, 50, is the most factions
// one kind lists.
//
// # Fines and bounties
//
// The fines and bounties, in `crimes.go`, are an estimate from the crime lines
// of the old form and the records of the new, kept for each commander. A
// `CrimeCommitted` with a faction, one that is given and not empty or only
// spaces, and a fine above zero adds the fine to the row of fines of that
// faction and system, and with a bounty above zero the bounty to the row of
// bounties, one line adding to both; the system is the one held when the line
// is applied, none when no line has placed the player. A row holds the sum of
// its lines, held at the largest `int64` and never wrapping, how many they
// are, the time of the latest and the game version of the journal file that
// holds it, which `State` takes from the header of the batch being applied,
// not given when that header is not known.
//
// Each entry of a crime line's `Jurisdictions` gives one record, with the
// line, its time, the system and the game version as a row takes them, and
// what the entry gave, each part given or not; a line of both forms adds to
// its row and gives its records. A record is never worked on: it adds to no
// row and to no sum, and nothing changes or removes one, not a payment line, a
// later crime line, a death or time. A crime line that adds to no row and
// gives no record is counted as not read.
//
// A `CrimePaid` clears, of its own kind alone, every row when it says it paid
// all, and otherwise every row of the faction it names, in every system,
// factions compared as written, whichever build wrote it; it never adds to a
// row or makes one, and a payment that cleared no row is counted as matching
// nothing and gives one record, with the faction it names and its word on
// having paid all. A death clears nothing: the view counts the deaths applied,
// in file order, after the earliest crime line that a row still held was added
// from or that a record came from, a payment's record not being a crime
// line's; `Died` goes on clearing the vouchers as before. Nothing else changes
// the rows or the records: no rule is built for a login, a jump, a ship, an
// expiry or time.
//
// The view holds the sums of its rows and says whether they are given: they
// are while no crime line gave a record and none was counted as not read, a
// payment's record alone withholding nothing. It counts from the start of the
// oldest journal file applied, the reason from the closed list
// `AllCrimeCountsFromReasons` (`oldest_journal`, `look_back_limit`); it lists
// at most `MaxCrimeRows`, 50, rows of each kind, the largest first, then by
// faction, then by system, with the sum of every row and the number and sum of
// the rows left out, those of both kinds added up too (`RowsLeftOut`,
// `LeftOutTotal`), each sum held at the largest `int64`, and at most
// `MaxCrimeRecords`, 40, records, the newest line first and a line's entries
// in its order, with the number left out; and it gives the three counts. A
// record's line is one of the closed list `AllCrimeLines`, the journal's own
// six names of the crime and payment lines. `State.FinesAndBounties` is what
// the crime check reads one event at a time.
//
// # The Powerplay pledge
//
// The Powerplay pledge, in `pledge.go`, is what the last line about it says:
// pledged, as a `PledgeListed`, `PledgeJoined`, `MeritsGained` or
// `PowerplayRankChanged` says to the Power it names, or a `PledgeDefected` to
// the Power joined, a line that gives no Power, or whose Power is an empty
// text or only spaces, speaking of the Power held (`namedPower`); not pledged
// once a `PledgeLeft` says the player left, which keeps nothing of the pledge;
// or not pledged because no line held says anything of a pledge, the view then
// saying from when the journals were read, the start of the oldest journal
// file applied, and why they go no further back. A login says nothing of the
// pledge, since the game does not write a `Powerplay` line at every login of a
// pledged commander: only a `PledgeLeft` ends one. A line of the Power held
// sets what it gives and keeps the rest, and a line of another Power, or with
// no pledge held, starts the pledge anew; a pledge whose Power no line gave
// takes the Power of the next line that gives one. A `PledgeDefected` always
// starts the pledge anew, whatever was held and whether or not a line named
// its Power. The start of the pledge is a `PledgeListed`'s time less its
// seconds pledged, none for seconds below zero or above a hundred years, or
// the time of a `PledgeJoined` or a `PledgeDefected`.
//
// Every gain of a `MeritsGained` is kept with its time while its pledge is
// held, and the merits of a cycle are the sum of those within the cycle that
// holds the view's time, by `gamedata.PowerplayCycleStart`, counted from the
// cycle's start when the oldest journal file applied started at or before it
// and otherwise from that file's start, the reason from the closed list
// `AllPledgeCountsFromReasons` (`cycle_start`, `oldest_journal`,
// `look_back_limit`), whose last two also say why the journals of a commander
// with no line go no further back. The merits the next rank takes are
// `gamedata.PowerplayRankMerits` of the rank above, and the merits missing are
// never below zero; neither is given at rank 0 or where the rule gives none,
// and for a rank that is given `Pledge.NextRankGap` says which of the two it
// is, `RankingNotStarted` or `RankBeyondRule`, so that no caller judges it
// from the rank again. Whether the walk ended at the look-back cap is judged
// in one place, `State.walkStoppedAtLookBack`, for the pledge, the vouchers,
// the fines and bounties, the trades, the exobiology ledger and the reputation
// with factions alike. `State.Pledge` is what the Powerplay check reads one
// event at a time.
//
// # The trade log
//
// The trade log, in `trades.go`, is the ledger of the market purchases and
// sales of each commander, with every figure and sum of it worked out here.
// The state keeps two game facts, kept for no commander: by market id, the
// government the last `Docked`, `Located` or `CarrierJumped` applied that gave
// both a market id and a government gave, a line of that market with none, or
// with a text that is empty or only spaces, changing nothing; and by code in
// normal form, the display name the last trade line applied for a commander
// that gave one gave, which a trade shows when the view is taken, or else its
// code.
//
// A trade, when its line is applied, is kept for the current commander, its
// code in the normal form of `gamedata.Normalize`, with what holds then,
// copied and never looked up when the view is taken: its station, the station
// held, shown through the one function every view uses, when the commander is
// docked at a station or on foot in one, the station held has a market held,
// and that market is the line's `MarketID`, and otherwise not known, the place
// rules of `state.go` saying which lines set and clear the station held; the
// government kept for that market then, when its station is known, and none
// otherwise; the system the commander is placed in and the `Security` of the
// politics of the last place line, each not known when not held, whether or
// not the station is; of a sale, its three marks, each true only when the line
// gave it and gave it true, the owner's rule that a mark a line leaves out is
// false applied there alone; and its market id, kept for the smuggling prices
// alone, which no answer shows. A trade before any `Login` changes nothing,
// and the ledger has no bound beyond the lines the walk read.
//
// `State.Trades` gives `MarketTrades`: not known with no commander, for the
// reason every part gives then; otherwise every trade of the current
// commander, newest first, of two of the same time the later line first, with
// the start of the oldest journal file applied it counts from, zero when no
// header gave it, and why, by the words of the fines and bounties
// (`CrimeCountsFromReason`, `oldest_journal` or `look_back_limit`). A trade's
// `Profit` is given only for a sale of goods the player bought, one whose
// average price paid is above 0: its total less its average price paid times
// its count, at the game's own average price paid; `NotBought` marks a sale
// whose average price paid is not above 0, which has none.
//
// `TradeFilter` holds a time, a commodity and a mark, each empty for none, and
// `AllTradeMarks` is the closed list of marks in order, `smuggled` (any of the
// three), `black_market`, `stolen`, `illegal`: a trade is kept when it is at
// or after the time, when the commodity, put in lower case with every
// character that is not a letter or a digit taken out, equals the trade's code
// or the name shown for it so put, and when it is a sale that carries the mark
// asked for; a purchase carries no mark, and a mark not on the list is carried
// by no trade. The comparison is this package's own, which may not import
// `match`. `SummariseTrades` is a pure function that changes nothing it is
// given and gives nothing for a ledger not known; over the trades the filter
// keeps, its `TradeSummary` holds every trade kept, newest first; the totals
// (`TradeTotals`: the trades, purchases and sales, the tons bought and their
// cost, the tons and the revenue of the sales of goods bought, their profit,
// and the tons and the revenue of the sales of goods not bought, counted apart
// and never as profit; the cost takes nothing from the profit, which is never
// the revenue less the cost); the same figures for each commodity, by code,
// with its name and the time of its newest trade kept, ordered by that time,
// newest first, then by code, at most `MaxTradeCommodities`, 25, with how many
// are left out; and the latest smuggling prices, for each pair of commodity
// and market id among the kept sales that carry any of the three marks, a sale
// of stolen goods at an ordinary market among them, the newest such sale with
// its price, marks, station, system, government and security and how many such
// sales the pair has, the newest first, then by code, at most
// `MaxSmugglingPrices`, 25, with how many are left out, a pair whose newest
// sale's station is not known still a row. Every sum and product is held
// within 64 bits, stopping at the largest or the smallest value, never
// wrapping. `DefaultTradeRows` and `MaxTradeRows`, 25, are the page of the
// tool.
//
// # The exobiology ledger
//
// The exobiology ledger, in `exobiology.go`, is each commander's runs of
// species on bodies, the genera of the last genus list given for each body,
// and the sales matched to the runs, with every figure and sum of it worked
// out here. It is kept for the current commander, as the trades are, and an
// exobiology line before any `Login` changes nothing of a ledger. Every symbol
// is kept in the normal form of `gamedata.Normalize`. A body is its system's
// address and its body id.
//
// The names of bodies and systems are game facts, kept for no commander and
// before any `Login`, as the names of stations are: the name of a body, by its
// system's address and its body id, from the last `BodyApproached` that gave a
// body id and an address and the last `SurfaceSignalsFound` that gave a body
// name, whichever was applied last; and the name of a system, by its address,
// from the last `Located`, `Jumped`, `CarrierJumped` or `BodyApproached` that
// gave both. A name that is empty or only spaces changes nothing. A view looks
// names up when it is taken; a body never named is shown by its id and its
// system's name, its name not known, and a system never named is not known.
// `ScanOrganic` names a body by id alone, so without them the log could not
// name what was sampled.
//
// The ledger's rules, in their words: a death (`Died`) clears every unsold
// analysed species, any unfinished one and every dropped one, and a
// `Resurrect` with no `Died` before it clears nothing; a sale line's item is
// matched to the oldest unsold analysis of the same species (by symbol), and a
// sale line names no body; a `Log` begins a run of its species on its body,
// and drops the one unfinished run (progress `dropped`) when that run is of
// another species or another body, or begins it again when it is of the same
// species on the same body; the progress follows the lines `Log`, `Sample`,
// `Sample`, `Analyse`, and `Analyse` finishes the run of the body and species
// it names when that run has had its third `Sample`, even if a `Log` dropped
// it since; the bodies the list shows are those with a `ScanOrganic` line or a
// non-empty genus list. The death rule and the sale matching are the owner's.
// The drop of a run by a `Log` of another species, and its new start by a
// `Log` of the same species on the same body, are what the journals show; the
// drop by a `Log` on another body, and an `Analyse` that finishes a dropped
// run, are the server's own.
//
// How those words read: "its third `Sample`" is the run's third sample, the
// `Log` line recording the first and each `Sample` line one more, so it is the
// run's second `Sample` line, progress `sampled_twice`; a dropped run keeps
// how many samples it had. A run cleared leaves the ledger, shown nowhere and
// counted in none of the totals of what is not sold; a sold run stays, and a
// dropped run is cleared too, so no `Analyse` after the death can finish it; a
// `Resurrect` clears nothing whether or not a `Died` came before it. The
// oldest analysis is the one whose `Analyse` line was applied first; a sale
// line's items are matched in the line's order, each to an analysis no earlier
// item took, by the species' symbol in normal form, the variant playing no
// part. A body with a `ScanOrganic` line stays in the list after a death has
// cleared every run it had; a line that changes nothing of the ledger, such as
// an `Analyse` with no run to finish, does not put a body in it.
//
// What a death took out is kept apart, for `removed_by_deaths` of
// `exobiology_log`: each analysed species not sold that a death cleared, with
// the time of that death. An unfinished run and a dropped one, a dropped one
// with three samples too, are cleared and not kept. That a death loses such
// data is this project's assumption, not a thing the journal says, so the
// ledger says what it took out. A sale after the death changes nothing of it:
// its item is matched to no analysis and counted as such.
//
// A run is one species on one body from its first line: its species, its
// genus and variant as the latest line of it gave them, with their display
// texts, its progress, how many samples it had, the time of its latest line
// and, once analysed, that of its `Analyse` line. At most one run is
// unfinished, `logged`, `sampled_once` or `sampled_twice`. The scan type is
// compared without regard to case. A `Sample` adds a sample to the unfinished
// run when it is of its species on its body, `sampled_once` at two and
// `sampled_twice` at three and past them; otherwise its `Log` was not read,
// and it begins a run at `sampled_once` and drops the unfinished one, as a
// `Log` would. An `Analyse` finishes the latest run of its body and species
// that has had its third sample and is not analysed, the unfinished one or a
// dropped one; with none held it changes nothing, the run perhaps not
// sampled three times, analysed already, cleared by a death or begun before
// the look-back. Any other scan type changes nothing.
//
// A `SurfaceSignalsFound` whose genus list is given sets the body's genera to
// that list, each symbol once, in the line's order, with the line's time, and
// marks the body mapped; a later list of the same symbols, in any order,
// changes nothing, not the time, and another list replaces it. A line whose
// list is not given changes nothing; the game writes the line again at login,
// so it is not "mapped now". A body is mapped with no genera when the list it
// holds is empty, and never mapped when no line gave it a list. A sale item
// matched to an analysis marks that run sold, with the item's `Value` and
// `Bonus` and the line's time; one matched to none, analysed before the
// look-back or before a death that did not in fact lose it, is counted, with
// its `Value` and `Bonus` summed, and changes no run. `Bonus` is the line's
// figure, and nothing works one out.
//
// `State.Exobiology` takes an `ExobiologyQuery`, never changed: `System`,
// `Bodies` and `UnsoldOnly`, a text that is empty or only spaces being none. A
// typed name is matched by this package's own fold, which sets aside case and
// runs of white space only: two names match when, put in lower case with each
// run of white space made one space and none at either end, they are equal,
// so names that differ in any other character stay apart (`foldCommodity`
// would fold them alike, and `match` may not be imported). `System` keeps the
// bodies whose system's name is known and matches it. `Bodies` keeps the
// bodies of the ledger whose name is known and matches one of the names, the
// bodies mapped with no genera among them, each given whatever its runs, and
// gives back each name, trimmed, that matches no body the other filters keep,
// once each in the order typed; without it, the bodies are those the list
// shows. `UnsoldOnly` keeps of each body only its analysed runs not sold, and
// without `Bodies` only the bodies that hold one.
//
// Its `ExobiologyLedger` is not known with no commander, for the reason every
// part gives then; otherwise it holds the bodies kept, every one, newest first
// by the time of the body's latest `ScanOrganic` line or the time its genus
// list was set, whichever is later, then by system address and body id, each
// with its system's name, its body id, its name, whether it was mapped, its
// genera and the genera of its mapping that no analysed run of the body has,
// sold or not, each list at most `MaxExobiologyGenera`, 12, with how many are
// left out, and its runs kept, newest first by the time of their latest line,
// at most `MaxExobiologySpecies`, 10, with how many are left out. A genus is
// shown with its symbol and, from `gamedata.GenusBySymbol`, its key, name and
// reason in doubt, or, when the symbol reduces to no row, by the line's
// display text, or else its symbol; a run's genus is its lines', or, when they
// gave none, the one the species table gives its species, and two genera are
// the same when their keys are, or, without a key, their symbols. A run is
// shown with its species and variant, each by its display text or else its
// symbol, its progress, the times of its latest line and its analysis, its
// base value from `gamedata.SpeciesBySymbol`, not given when the table lacks
// the species and never guessed, the table's reason in doubt, and for a sold
// one the sale's `Value`, `Bonus` and time. The totals are those of the runs
// kept, counted before any is left out of a page: the analysed runs not sold,
// the sum of their base values, how many have no value known and how many of
// the values summed are in doubt. `RemovedByDeaths` are the same figures of
// what deaths took out on the bodies that `System` and `Bodies` keep, with the
// time of the last death that took one of them out; `UnsoldOnly` changes
// nothing of them, since it leaves out the very body whose only analysis a
// death took, and they are zero when no death took one. The sale items matched
// to no analysis are those of the whole ledger, whatever the query: how many,
// and their `Value` and `Bonus` summed. It counts from the start of the oldest
// journal file applied, and says why, by the words of the fines and bounties.
// Every sum is held within 64 bits and never wraps. `AllExobiologyProgress` is
// the closed list of the five words of progress, in order: `logged`,
// `sampled_once`, `sampled_twice`, `analysed`, `dropped`. The list of bodies
// has no bound; `DefaultExobiologyRows` and `MaxExobiologyRows`, 8, are the
// page of the tool, and `MaxNamedBodies`, 25, the most names a query is meant
// to hold, for the tool's schema, though the question takes any number.
//
// # The current market
//
// The commodity market the player last opened, in `market.go`, is
// `Market.json`, judged by `State.judgeMarket`, the fifth judge, in the order
// of `judgeRoute`: a file absent is a market not known, `NotWrittenYet`, with
// no warning; a file not ready or unusable is not known, `NotWrittenYet`, with
// the warning `sideFileWarnings` gives for `MarketSideFile`; with no commander
// it is not known for the reason the route gives then; a file of another
// commander, by `ofAnotherCommander`, is not known, `NotWrittenYet`, with
// `WarnSideFileOfAnotherCommander` naming `MarketSideFile`; and otherwise the
// market is known. The file is of the last market opened, whatever station
// that is, never read as the station the player is at. A market known gives
// the file's own time; the station as the file names it, its
// `StationName_Localised` when given and otherwise its `StationName`, not given
// when it gives neither, never looked up in the display texts the state keeps
// by name, since the journal lines of the file's station may lie beyond what
// the question reads; the station's type and the system as the file writes
// them; the commodities traded, those whose stock or demand is given and above
// 0, in the file's order, each with its code and its category's code in their
// normal form (`gamedata.Normalize`), their display texts, and the seven
// figures and four flags each given exactly when the file gave it, a 0 and a
// `false` among them; and `NotTraded`, how many items the file lists that are
// not traded, which the tool needs, since it sums nothing. A price above 0 is
// not a commodity traded, and neither `Producer` nor `Consumer` decides it.
// The market id is no part of the view.
//
// Whether the player is at the file's station is judged by market id alone,
// never by a name, since a station's name can be a display text, a carrier's
// callsign or a colonisation ship's symbol: not given for the place's reason
// when the place is not known; `MarketIDNotGiven` when the file gives no
// market id; `false` when the player is at no station; `MarketIDNotGiven` when
// they are at a station whose market id no journal line gave; and otherwise
// whether the two ids are one. "At a station" is what `dockedAt` reads,
// through `atStation`: docked, or on foot in the station, the station as the
// place rules set and clear it. `MarketIDNotGiven`, a `Known`, is a judgement
// the file's market id, or the station's, leaves open; its `String` is
// `market id not given`. `DefaultMarketRows` and `MaxMarketRows`, 100, are the
// page of the tool.
//
// # Politics of the system
//
// The politics of the system, in `politics.go`, are those of the last
// `Located`, `Jumped` or `CarrierJumped` applied, whole, as of that line's
// time, and no other line changes them; the factions are ordered by influence,
// highest first, a faction with none after those that have one, then as the
// line lists them, and a faction controls the system when its name is the
// controlling faction's; `State.Politics` adds the pledged Power, read from
// the pledge held and so with no clock, and, only when it is known and the
// Powerplay part is given, whether it is the controlling Power and whether it
// is one of the line's Powers, Powers compared as written; with no place line
// held the politics are not known, for the reason the place is not.
//
// # Reputation with the superpowers
//
// The reputation with the superpowers, in `reputation.go`, is the last
// `ReputationListed`, replaced whole, with each number the word
// `gamedata.ReputationBand` gives it, in the order of the closed list
// `AllSuperpowers`; `RanksView` carries it, and the needs of `Ranks` do not
// change, since the game writes the list at every login.
//
// # Reputation with minor factions
//
// The reputation with minor factions, in `factionreputation.go`, is, for each
// commander and each faction by its name as written, the figure of the last
// `Located`, `Jumped` or `CarrierJumped` applied that gave one, with that
// line's system and time: the newest figure counts, whichever system it was
// written in. It is fed from the same `Politics`, at the same three places, as
// the politics of the system, so for a faction whose figure the last place
// line gives the two give the same one. A faction listed with no figure
// changes nothing, and neither does a line whose factions are absent or
// unreadable, so the record can hold an older figure while the politics of the
// system show none. An entry whose name is empty or only spaces is not kept,
// and of two entries of one name in a line the later counts. No other event
// changes it, a login and a death among them.
//
// `State.FactionReputation` takes a `FactionReputationQuery`, never changed.
// Its `FactionReputations` is not known with no commander, and otherwise
// known, also with no faction held. With no name, it holds every faction whose
// figure is not 0, and counts those at 0 (`AtZero`). With names, it holds every
// faction a name matches, one at 0 included, and gives back in `NotSeen` each
// name, trimmed, that matches none, once each in the order typed: a faction no
// line gave a figure for is never given as 0. Names are matched by `foldName`,
// case and white space only, and a name that is empty or
// only spaces is none. The factions are ordered by figure, highest first, then
// by name, byte by byte. It counts from the start of the oldest journal file
// applied, and says why, by the words of the fines and bounties.
// `DefaultFactionReputationRows` and `MaxFactionReputationRows`, 50, are the
// page of the tool, and `MaxNamedFactions`, 25, the most names a query is meant
// to hold, though the question takes any number.
//
// # Career statistics
//
// The career statistics, in `statistics.go`, are the game's own lifetime
// statistics of the player: the last `StatisticsListed` applied for the
// commander, whole, with its time. Each line replaces the one before, nothing
// is merged, and no other event changes it. `State.Statistics` gives it as it
// was written, and no section or figure is named in this package.
//
// `ChooseStatistics` is a pure function over the statistics known and the
// section names typed: it keeps every section that matches one, or every
// section when none is given. Two names match when, in lower case, with each
// underscore read as a space, each run of white space made one space and none
// at either end, they are equal. A name typed twice counts once, one that is
// empty or only spaces is none, and one that matches no section is given back,
// trimmed, in the order typed (`NamesNotMatched`), with the line's own section
// names to choose from (`SectionNames`). Its bounds are applied after the
// choice: `MaxStatisticsSections`, 40, sections, those past it counted in
// `SectionsLeftOut`, and `MaxStatisticsFigures`, 400, figures over them all,
// filled in order, those past it counted in their section's `NotShown`; so
// naming a section shows what a full answer left out. `MaxNamedSections`, 20,
// is the most names the tool takes, though the function takes any number.
//
// # Names a query gives
//
// The bodies of the exobiology query, the factions of the faction reputation
// query and the sections of `ChooseStatistics` follow one rule, `typedNames` in
// `names.go`: a name that is empty or only spaces is none; names are compared
// by a fold, `foldName`, or `foldSection` for the sections; and each name that
// matched nothing is given back once by the fold, as typed with its outer
// spaces trimmed, in the order typed. That list is nil when no name is given
// and empty, not nil, when every name matched, which `statetools` reads apart.
//
// # Signals of the system
//
// The signals of the system, in `signals.go`, are two sets of rows kept for
// each commander, each of one system, by its address: the list, of the system
// the player is in, and the batch ahead, the signal lines the game wrote for a
// system it has not placed the player in yet, since it writes a system's list
// just before the line of the arrival, so that a signal line's own address,
// never the place held, says whose it is. A `Login` empties both, the one part
// of the state a login empties, which the first comment of `state.go` says,
// and the list then counts from the login's time; a signal line of the address
// of the last place line since the login (`Located`, `Jumped` or
// `CarrierJumped`) goes into the list, any other into the batch ahead, which a
// line of another address starts anew; the first place line since a login, or
// one of another address, makes its system the list's, the list becoming the
// batch ahead when it is of that address and empty otherwise, and counting
// from that place line's time, but from the login's after the first place line
// since it; a place line of the same address keeps the list and takes its
// name; every place line empties the batch ahead; and a signal line with no
// address or no type, and every other event, changes nothing.
//
// A `USS` line is a row of its own, with its expiry, the line's time plus its
// seconds left, none for seconds not given, below zero or above those of a
// hundred years; every other line is counted into the row of its type and
// name, whose count is the largest number of its lines in one and the same
// second, never a sum, so a list written again counts once. The list and the
// batch ahead hold at most `MaxSignalsHeld`, 200, rows each, a line that would
// add one to a full set being counted and not held, and nothing dropped;
// `DefaultSignalRows` and `MaxSignalRows`, 50, are the page of the tool.
// `State.Signals(now)` is not known with no commander, not written yet with no
// place line since the last login, and otherwise gives the system, the time
// the list counts from, the time of its newest line, the rows, ordered (those
// not of a signal source by type in the list's order and by name, a type the
// list lacks after them by its word; then the signal sources not expired, the
// soonest expiry first; then the expired ones, the latest first), each expired
// once `now` is past its expiry, and the lines not held; `SignalWarnings`
// gives a `WarnSignalTypeNotListed` with the number of rows shown whose type
// the list lacks, which no `Meta` carries.
//
// # What some questions need
//
// `Tracker.FinesAndBounties` needs a login and every journal file inside the
// look-back, through `needWholeLookBack`, so its walk goes on to the look-back
// cap or the oldest file, and reads no side file: every crime and payment
// line, death, place line and header its answer rests on is inside what the
// walk reads, and the answer does not depend on what was asked before. Its
// view alone carries `WarnCrimeLinesNotRead`, `WarnPaymentsMatchingNothing`
// and `WarnDeathsNotFollowed` in its `Meta`, each with its count, when the
// view is known and the count is above zero. `Tracker.Trades` needs a login
// and every journal file inside the look-back, through the same need, and
// reads no side file: every trade line, place line, docking and header its
// answer rests on is inside what the walk reads, and the answer does not
// depend on what was asked before; its view, `TradesView`, carries no warning
// of its own. `Tracker.Exobiology` needs a login and every journal file
// inside the look-back, through the same need, and reads no side file: every
// exobiology line, death, place line, approach and header its answer rests on
// is inside what the walk reads, and the answer does not depend on what was
// asked before; it takes an `ExobiologyQuery`, so the reflection over the
// questions that take a context alone passes it by, and its view,
// `ExobiologyView`, carries `Meta`, whose warnings are those every view
// carries and none of its own. `Tracker.FactionReputation` needs a login and
// every journal file inside the look-back, through the same need, and reads no
// side file: a faction's last figure is in the last place line of a system it
// is in, which can be of any age, and the answer does not depend on what was
// asked before; it too takes a query, a `FactionReputationQuery`, so the
// reflection passes it by, and its view, `FactionReputationView`, carries no
// warning of its own. `Tracker.Statistics` needs a login and a statistics line
// of the current commander (`needStatistics`), and reads no side file: the game
// writes the line up to about a minute into a login, so when the newest login
// has not written its own, the walk goes on to an earlier one's, whose figures
// the view then gives with that line's time, and the answer does not depend on
// what was asked before; its view, `StatisticsView`, carries no warning of its
// own. `Tracker.Market` needs a login and a place, against which the
// player's station is judged, and, when the player is at a station whose
// market id the state does not hold, every older journal file back to the
// line that gives it, or to the look-back cap (`needStationMarket`): a line of
// the same station that gives none, as an on-foot login in a station, keeps
// the one held, so without it the answer would depend on whether another
// question had read older files. No need of it depends on the file's time. It
// reads `Market.json` once, after the journal, and no other question reads
// that file; its view, `MarketView`, carries `Meta` and the market, and
// nothing of its answer depends on what was asked before but the rule every
// side file shares, that a file of another commander is judged by the logins
// the journals held show. `Tracker.Signals` needs a login
// alone and reads no side file, so its answer, all of it from lines after the
// last login, does not depend on what was asked before.
//
// `Tracker.Pledge` needs a login, the pledge with its Power, rank, merits and
// start, and the journal files since the cycle began, a need built for the
// call from a reading of the clock taken before the view's `TakenAt`, so that
// across a turn-over the walk reaches at least as far back as the view needs;
// `Tracker.Politics` needs a login, a place and the pledged Power. The need of
// the pledge and that of the pledged Power are met when the last line about
// the pledge says the player left, and never with no line of the pledge in
// reach, so for a commander of whom no line says anything of a pledge either
// question reads every journal file inside the look-back, and neither answer
// depends on what was asked before. `Tracker.EngineeringInputs` answers what
// an engineering plan starts from, the loadout, the materials and the engineer
// progress, from one snapshot, through the one path every question takes, its
// needs those of the three questions joined.
//
// # Stored ships and modules
//
// It keeps each commander's stored ships and stored modules: the game's last
// list of each, which only a shipyard or outfitting writes, found by reading
// every journal file inside the look-back, patched by every fleet and module
// line since, a stored module taking the engineering of the slot it left as
// held, and a transfer or fetch judged in transit on the `Tracker`'s clock;
// and the name of every station a line names with its market id, by which
// alone a stored thing's station is named.
//
// # Display texts of names
//
// `Docked`, `Located` and `Undocked` carry a station's display text beside its
// name, and the state keeps the text the journal last gave a station's name,
// by that name with capitals set aside, a fact of the game as a ship type's
// display name is: every view shows a station's name through one function, the
// text kept for it or else the name, but the market's station, which is named
// as `Market.json` names it (see "The current market"), the station the player is at, a mission's
// origin and destination, and the station of a stored ship or module and of
// the head of each list, whose rows are ordered by the name shown; what is
// held, compared and kept by market id is the name the plain key gives, so a
// redirect back to a mission's origin and the keeping of a station's type and
// market are judged as before. A listed mission carries its title
// (`ListedMission.Title`), and a mission whose acceptance gave no title, or an
// empty one, takes the title of its entry in the login's list, a later list
// setting a title it gives and keeping one it leaves out; a conflict's side
// carries its stake's display text (`StakeText`), and a modified value the
// display text of its `ValueStr` (`ValueStrText`).
//
// # What the stored questions read
//
// Both stored questions also need every journal file inside the look-back, a
// need never met, so their walk goes on to the look-back cap or the oldest
// file: a station's name, the line that sent a thing in transit, a ship's
// redemption and a stored ship's name and ident can each be older than the
// list, and the answer does not depend on what was asked before; no other
// question walks further for it but `LoadoutOfShip`, `EngineeringInputsOfShip`
// and `JumpShip` given an id, which name a ship by its id, `FinesAndBounties`
// and `Trades`, which count every crime, payment and trade line inside the
// look-back, `Exobiology`, which counts every exobiology line inside it, and
// `FactionReputation`, which takes the last figure of every place line inside
// it; they take the same need. The pages of the stored questions are
// `DefaultStoredRows` and `MaxStoredRows`, 50, set as the most whose largest
// answer fit the result budget of 45,000 characters the tools then had; the
// budget has been raised to 70,000 since, and the page was not raised with it.
// A stored ship carries the rebuy cost of the loadout held under its id, with
// that loadout line's time (`StoredShip.Rebuy`, `StoredShip.RebuyAsOf`),
// neither given when no loadout is held under the id or its line gave none, a
// 0 given as 0; a module line since changes neither.
//
// # Whose ship an id is
//
// Whose ship an id is, in `whose_ship.go`, is decided in one place,
// `State.whoseShip`, from the state after the walk, for the current commander,
// by the id alone, never by a ship's name, ident or type, an id of 0 being an
// id like any other. `WhoseShip` is a closed set of four values:
// `TheShipFlown` when the ship flown is known with its id and the id is its
// id; `ShipInStorage` when the id is that of a ship `State.StoredShips` gives
// for the view's clock, at a station or in transit; `NotThePlayersShip` when
// it is neither while both a list of stored ships and the ship flown with its
// id are held, a ship that was sold among them, since a sale takes it out of
// the stored ships though its loadout is still held; and `ShipCannotBeTold`
// when it is neither while no list of stored ships is held, or the ship flown
// or its id is not known. Nothing is kept of a sale for it, and no loadout
// held is dropped.
//
// # Asking for a ship by its id
//
// `Tracker.LoadoutOfShip` and `Tracker.EngineeringInputsOfShip` answer for a
// ship named by its id, through `ask`, the ship and the loadout of the four
// cases picked in one place, `State.shipNamed`, their needs those of `Loadout`
// and `EngineeringInputs` joined with those of `StoredShips`
// (`loadoutOfShipNeeds`, `engineeringInputsOfShipNeeds`), so each reads every
// journal file inside the look-back, its answer does not depend on what was
// asked before, and asking it changes no other answer; the needs of `Loadout`,
// `EngineeringInputs` and `StoredShips` do not change. `LoadoutView` and
// `EngineeringInputsView` say in `Whose` which case they are of, a view of
// `Loadout` or `EngineeringInputs` being of `TheShipFlown`. For the ship flown
// the view by its id is what the question that names no ship gives.
//
// For a ship in storage the ship is the stored ship as `StoredShips` gives it,
// and the loadout the one held under its id (`State.LoadoutOf`), with every
// module line applied while it was flown and none after, or, with none held,
// not known for the reason the walk ended, never `NotWrittenYet`; its power is
// the capacity of that loadout and a draw of `NotTheShipFlown`, with no
// figure, no time, no stale flag and no module's `PowerMW`
// (`storedShipPower`), since the game keeps one `ModulesInfo.json`, written
// for the ship the player is aboard; and its `Meta` carries no warning of a
// side file (`reading.metaOfNoSideFile`), though `LoadoutOfShip` reads
// `ModulesInfo.json`, as `Loadout` does, since the id may be the ship flown's.
// A view of `NotThePlayersShip` or `ShipCannotBeTold` holds no ship, no
// loadout and no power, only its `Meta`. `EngineeringInputsOfShip` reads no
// side file, and gives the materials and the engineers, with their warnings,
// as `EngineeringInputs` does, whatever the ship.
//
// `Tracker.JumpShip` takes an id or none, and answers for the ship flown or for
// the ship of the id, by the same four cases; the ship flown by its id gives
// what no id gives. With an id its needs are those of `LoadoutOfShip`, so it
// reads every journal file inside the look-back. With none they are a login,
// the ship, its loadout and its hold (`needHold`): a cargo line that listed the
// hold since the ship was first shown, or a switch to the ship, which dropped
// the hold of the ship left. The last is needed because a hold listed in an
// older file counts while no newer line lists it, so without it the answer
// would depend on whether another question had read that file. It reads
// `Cargo.json` and no other side file. A ship whose loadout is not held gives
// its identity, with the reason on every figure; a view of a ship in storage
// gives its hold as `ship_not_flown` and carries no warning of `Cargo.json`;
// and a view of `NotThePlayersShip` or `ShipCannotBeTold` holds no ship, no
// figure and no reason. Its `Meta` carries no warning about the loadout, whose
// times are in the view. It takes an argument, so the reflection over the
// questions that take a context alone passes it by.
//
// # The Tracker
//
// The `Tracker` runs every question through the same five steps under one lock
// a waiting call can leave: reads what is new, adds the needs a question
// builds for the call from one reading of the clock, and then reads
// `ModulesInfo.json` once for a question that judges it, walks back into older
// files while a need of the question is unmet (at most `LookBack`, 180 days),
// applies the events through `State`, judges the side files, each of the five
// judges giving `WarnSideFileUnusable` for a `SideUnusable` file, from the one
// place that decides which warning a side file's state gives, and judging the
// rest as for one not ready, so that an unusable `NavRoute.json` is never "no
// route plotted", and hands out a copy as a view.
//
// Every view carries `Meta`: the time of the newest line read, the game's
// state, warnings as data, and what the call read. Its warnings hold
// `WarnGameNewerThanChecked` once when the newest journal file held has a
// known header, not of the Legacy galaxy, whose version
// `gamedata.NewerUpdateThanChecked` says is of a newer update than the one the
// server was checked against; a hotfix of that version gives none, and the
// warning holds no value, not the version read. A part not found says why,
// never empty. The account id never leaves the package. Is given the time as a
// function. Imports `gamedata` and `jumprange`, and no file access, no MCP and
// no adapter.
package commander
