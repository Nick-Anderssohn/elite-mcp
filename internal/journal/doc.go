// Package journal is the adapter for the game's files: the journal folder, its
// journal files and its side files. It hands what they hold to commander, in
// commander's vocabulary, through commander.Source.
//
// It finds the folder, puts the journal files in order, reads what is new up
// to the last whole line, hands over older files one at a time, and decodes
// raw lines into commander's events through one table. It holds a read
// position and no player state, and knows nothing of MCP.
//
// In full, it is the adapter for the game's files. Finds the journal folder
// (`--journal-dir`, or on Windows the Saved Games folder asked from Windows,
// in a Windows-only file through `golang.org/x/sys`) and returns its problems
// as `commander.FolderError`; lists only `Journal.` files through one listing
// seam and orders them by the time and part in either name format, files under
// an hour apart by their first lines; reads what is new up to the last line
// end and hands older files over one at a time, as `commander.Batch`es;
// accepts CR LF, LF and a byte-order mark; counts and skips a bad line or an
// unreadable file, keeping nothing of it.
//
// # The decoder table
//
// A line is decoded only when its event name, read first, has a row in the one
// decoder table, which covers the lines of sessions, location, the ship's
// identity (`ShipyardSwap`, `ShipyardNew`, `SetUserShipName`), the ship's
// loadout with its modules and their engineering (`Loadout`), the module and
// engineering lines (`EngineerCraft`, `ModuleBuy`, `ModuleSell`, `ModuleSwap`,
// `ModuleStore`, `MassModuleStore`, `ModuleRetrieve`), the material lines
// (`Materials`, `MaterialCollected`, `MaterialDiscarded`, `MaterialTrade`,
// `EngineerContribution`, `Synthesis`, `TechnologyBroker`,
// `ScientificResearch`, `MissionCompleted`), the cargo line (`Cargo`), whose
// `Stolen` may be a count or true or false, the engineer progress line
// (`EngineerProgress`), whose two forms, a login's list and a line for one
// engineer, it tells apart by the `Engineers` key and which require only the
// engineer's id; the mission lines (`Missions`, the login's list, decoded with
// its time alone so that it always ends the login, its three lists read apart
// and left not given when one cannot be read; `MissionAccepted`;
// `MissionCompleted`, `MissionFailed` and `MissionAbandoned`;
// `MissionRedirected`; `CargoDepot`), each but `Missions` and
// `MissionCompleted` requiring the mission's id; the rank lines (`Rank`,
// `Progress` and `Promotion`, the pilot ranks, not the `EngineerProgress`
// line), each read through the one table from a ladder to the key the journal
// writes it under, requiring only the time, a ladder left out not given; and
// the voucher lines (`Bounty`, in its two shapes, a `Rewards` list or one
// `Faction`; `FactionKillBond` and `CapShipBond`, both combat bonds; and
// `RedeemVoucher`, in its two shapes, a `Factions` list or one `Faction` with
// the total, its `Type` mapped to the kind it keeps), each faction's name with
// the game's symbol form `$faction_X;` taken off in one place; and the fleet
// lines, in `fleet.go` (`StoredShips` and `StoredModules`, the two lists of
// what is in storage, and `ShipyardBuy`, `ShipyardSell`, `SellShipOnRebuy`,
// `ShipyardTransfer`, `ShipRedeemed`, `ModuleSellRemote`, `FetchRemoteModule`
// and `ModuleBuyAndStore`), no price read, with `ShipyardSwap` also reading
// the ship flown before, stored or sold, and the market; and the crime and
// payment lines, in `crimes.go` (`CommitCrime`, `PayFines`, `PayBounties`,
// `CrimeConfirm`, `CrimeBountyPayoff` and `Surrender`); and the market trade
// lines, in `trades.go` (`MarketBuy` and `MarketSell`); and the exobiology
// lines, in `exobiology.go` (`ScanOrganic`, `SellOrganicData` and
// `SAASignalsFound`); and the `Statistics` line, in `statistics.go`; chat,
// friends and wing lines have none, and no `Scan` line has a row.
//
// # The statistics line
//
// `Statistics`, the game's own lifetime statistics of the player, gives one
// `commander.StatisticsListed` whatever it holds, and requires its time alone.
// The package keeps no list of sections or figures: it gives every one the
// line holds, under the game's own name, so one a game update adds is given
// too. A key of the line but `timestamp` and `event` whose value is an object
// is a section, an empty object among them, and a key of a section whose value
// is a JSON number from `-commander.MaxStatisticsFigure` to
// `commander.MaxStatisticsFigure` is a figure, a `float64` that is never
// rounded, added to or given a unit. A number past that, which a `float64` may
// not hold as the game wrote it, is left out and counted, never passed on
// altered.
//
// What is left out is only counted, never opened or kept: in its section, any
// value that is no such number, a text, a flag, `null`, a list, an object or a
// number out of range, and one whose name is blank or has more than
// `commander.MaxStatisticsNameBytes`, 80, bytes; and for the line, a value of
// its own that is no object, and a section whose name is blank or too long.
// The sections, and the figures of each, are in order of name, byte by byte. A
// name written twice in one object is the later one's. A notoriety, which only
// the lines of builds before update 4.5.0.0 hold, is a figure like any other
// and feeds no rule.
//
// # Exobiology lines
//
// `ScanOrganic` gives one `commander.OrganicScanned`, `SellOrganicData` one
// `commander.OrganicDataSold` and `SAASignalsFound` one
// `commander.SurfaceSignalsFound`. Their keys, places and JSON types are those
// of Frontier's journal manual v38 (§12.22, §12.24 and §6.15) and its
// examples, and every symbol is given as the line writes it, `commander`
// keeping its normal form. A line that lacks a required key, or holds a value
// of the wrong type in a key read through a field, is dropped and counted.
//
// `ScanOrganic` requires its time, its `ScanType`, a text kept as written, its
// `Species`, a text of more than spaces, its `SystemAddress` and its `Body`,
// the body's id, a whole number, never its name. Its `Genus` and `Variant` are
// optional texts, not given when empty or only spaces, and its
// `Genus_Localised`, `Species_Localised` and `Variant_Localised` are read
// through `displayText`. `WasLogged`, whose meaning is not known, is not read.
//
// `SellOrganicData` requires its time and its `BioData`, a JSON array that may
// be empty, and gives its items in the line's order. Each item must be a JSON
// object with a `Species` text of more than spaces and a `Value` and a
// `Bonus`, whole numbers read into 64-bit integers of any size and sign; an
// item that is not, or lacks one, drops the whole line, since a sale read in
// part would leave an analysis unsold that was sold. An item's `Genus` and
// `Variant` are optional texts and its three display texts are read through
// `displayText`. The `MarketID` is not read: a sale names no body and no
// system.
//
// `SAASignalsFound` requires its time, its `SystemAddress` and its `BodyID`.
// Its `BodyName` is an optional text, not given when empty or only spaces. Its
// `Genuses` are read apart, so that no value of them drops the line: given when
// the key holds a JSON array, whatever its length, each entry that is a JSON
// object with a `Genus` text of more than spaces giving one genus, with its
// `Genus_Localised` through `displayText`, and any other entry giving none;
// not given when the key is absent or holds anything else. `Signals` is not
// read.
//
// `ApproachBody` also reads its `BodyID`, the body's id, which with the
// system's address names the body a `ScanOrganic` line names by id alone. It
// is optional and read as every decoder reads an id: absent or `null`, it is
// not given, and a value of the wrong type drops the line. No other line's
// `BodyID` is read.
//
// # Market trade lines
//
// `MarketBuy` gives one `commander.CommodityBought` and `MarketSell` one
// `commander.CommoditySold`. Each requires its time, the commodity's `Type`,
// its `Count` and the line's figures: `BuyPrice` and `TotalCost` of a
// purchase; `SellPrice`, `TotalSale` and `AvgPricePaid` of a sale. Each figure
// and the `Count` is a JSON integer, read into a 64-bit integer whatever its
// size or sign; the `Type` is a text, given as the line writes it, and one
// that is empty or only spaces drops the line, as a line that lacks a required
// key, or holds a value of the wrong type in one, is dropped and counted. The
// `MarketID` is optional and read as every decoder reads an id, a value of the
// wrong type dropping the line, as on `Docked`. Read apart, so that no value
// of them drops the line: the `Type_Localised`, through `displayText`, given
// beside the code and never in its place; and each of the three marks of a
// sale, `BlackMarket`, `StolenGoods` and `IllegalGoods`, through `loosely`,
// given for a JSON `true` or `false` and not given otherwise, the game writing
// a mark only when it is true. No other key is read. The keys, their places
// and their JSON types are those Frontier's journal manual and the community's
// journal schemas at commit `128c100` give.
//
// # Crime and payment lines
//
// The six crime and payment lines each require only the time and read every
// other key apart, through `loosely`, as the Powerplay lines do, so that a key
// the line lacks, or whose value is not of its type, is not given and never
// drops the line, and one line gives one event, whatever it holds:
// `CommitCrime` gives a `CrimeCommitted`, read in both forms the game has
// written a crime in, the old form of the builds before update 4.5.0.0, its
// own `Faction` with its `Fine` or `Bounty`, and the new form of update
// 4.5.0.0, its `Jurisdictions` list, a line that holds both giving one event
// with both and a line with no key but its time still giving one; `PayFines`
// and `PayBounties` a `CrimePaid` of fines or of bounties, with its `AllFines`
// and `Faction`; and `CrimeConfirm`, `CrimeBountyPayoff` and `Surrender` a
// `CrimeRecorded` that says which of the three it is, with its
// `Jurisdictions`.
//
// A `Jurisdictions` list is given when its value is a JSON array, whatever its
// length, each entry giving one entry of the event in the line's order: from
// an entry that is a JSON object its `Type`, kept as written, its name, and
// its `Fine`, `Bounty`, `Confirmed`, `ConfirmedFine` and `ConfirmedBounty` are
// each read apart, and any other entry gives an entry with nothing. A fine and
// a bounty are whole numbers, 64 bits wide, the number the line holds whatever
// its size or sign, and a text that is empty or only spaces is not given. An
// entry's name, its `Name_Localised` through `displayText` when it has one or
// else its `Name`, is read only when its `Type` is `Faction` or `Power`,
// compared without regard to case, since the server does not know every kind
// of jurisdiction the game can name; the `Faction` of a line and an entry's
// `Name` go through `voucherFaction`, the one place that takes the symbol form
// off.
//
// The keys of the new form, their places and their JSON types are those the
// community's journal schemas give at commit `128c100`, and nothing is taken
// from their lists of required keys. No other key of these lines is read: not
// `CrimeType`; not a payment's `Amount`, `BrokerPercentage`, `ShipID` or
// `Faction_Localised`; not a payoff's `WasGlobalPayoff` or `MaxTierPaidOff`;
// and not an entry's `FactionID`, `PowerID`, `Hostile` or `CrimeTier`.
// `CrimeVictim` has no row, and a notoriety, which only the `Statistics` lines
// of builds before 4.5.0.0 hold, is a figure like any other and feeds no rule.
//
// # The loadout, and what is never read
//
// A `Loadout` line also gives the ship's rebuy cost (`Rebuy`) and each
// module's ammunition in its clip and in its hopper (`AmmoInClip`,
// `AmmoInHopper`), each read apart from the rest of the line, through
// `wholeCount`, and given only when it is a whole number not below 0, a 0
// among them, so that no value of them drops the line or changes anything else
// it decodes; a passenger cabin's `AmmoInClip` is given as the line holds it,
// and `HullValue`, `ModulesValue`, `HullHealth` and a module's `Health` and
// `Value` are not read.
//
// No field that can name a pilot is decoded: not a bounty's `Target` or
// `PilotName`, nor a mission's `Target`, nor a crime's `Victim` or
// `Victim_Localised`, nor the name of a jurisdiction whose `Type` is neither
// `Faction` nor `Power`; and `CrimeVictim`, a crime against the player that
// names another, has no row. No `Hot` key is decoded, on any line: the game's
// update 4.5.0.0 writes it nowhere, and a line decodes to the same events with
// `Hot` true, false or left out. `MissionCompleted` gives the materials it
// awarded and, when it has the mission's id, the mission's end. `Died` is
// decoded with its time alone, and `commander` clears the vouchers on it and
// counts it for the fines and bounties, clearing nothing of them.
//
// # Powerplay and politics
//
// The six Powerplay lines with a row and the `Reputation` line, in
// `powerplay.go`, each require only the time and read every other key apart,
// so that a key the line lacks, or whose value is not of its type, is not
// given and never drops the line, which the materials rule rests on:
// `Powerplay` gives a `PledgeListed`, with its `Power`, `Rank`, `Merits` and
// `TimePledged`; `PowerplayJoin` a `PledgeJoined` and `PowerplayLeave` a
// `PledgeLeft`, each with its `Power`; `PowerplayDefect` a `PledgeDefected`,
// with its `FromPower` and `ToPower`; `PowerplayMerits` a `MeritsGained`, with
// its `Power`, `MeritsGained` and `TotalMerits`; `PowerplayRank` a
// `PowerplayRankChanged`, with its `Power` and `Rank`; and `Reputation` a
// `ReputationListed`, with its four superpowers; a Power is kept as the line
// names it, and the other Powerplay lines have no row.
//
// The three place lines, `Location`, `FSDJump` and `CarrierJump`, decode their
// place with the keys they always required, and also give the politics of the
// system, read apart from the place in `politics.go`, as `Missions` reads its
// lists apart: the allegiance, the government and the security (the
// `_Localised` text, or the symbol when the line has none) and the controlling
// faction's name; the Powerplay part (`PowerplayState`, `ControllingPower`,
// `Powers`, the control progress, reinforcement and undermining, and the
// conflict progress of each Power); the factions (each one's name, state,
// government, influence, allegiance, happiness, the player's reputation with
// it, and its active, pending and recovering states); and the conflicts (each
// one's type, status and two sides, with the name, stake and days won of
// each).
//
// A part is absent when the line lacks `PowerplayState`, `Factions` or
// `Conflicts`, and unreadable when a key of it holds a value of the wrong
// type, when a faction, a side of a conflict or an entry of conflict progress
// has no name, or when a list is longer than its bound in `commander`; a text
// that is empty or only spaces is not given, a name is kept as the line writes
// it, and every number is the one the line holds, whatever its size or sign.
// No problem of the politics drops the line or changes the place it decodes,
// and none of a faction's `SquadronFaction`, `HomeSystem` or `HappiestSystem`
// is read.
//
// `Docked`, `Location` and `CarrierJump` also give the station's government,
// `StationGovernment` of their events: the line's `StationGovernment_Localised`
// text, or its `StationGovernment` symbol when it has no such text, through
// `localised`, as a system's government is read; both keys are read as raw
// values apart from the rest of the line, on every such line that holds them,
// so that no value of them drops the line or changes what else it decodes. On
// a `CarrierJump` the keys are taken from the journal's documentation and the
// community's journal schemas alone: no real line of it has been seen, and a
// line without them changes nothing.
//
// # Display texts
//
// One function, `displayText`, says when a twin, a key of the same name as a
// value the game can write as a symbol with `_Localised` at its end, holds a
// display text: when it holds a JSON text that is not empty or only spaces,
// the text as the line writes it; `localised` calls it for a system's
// government and security and for a station's government
// (`StationGovernment_Localised` of `Docked`, `Location` and `CarrierJump`),
// and twelve twins are read through it, each as a raw value apart from the
// rest of its line or file and given beside the plain value, never in its
// place, the plain key being read as before: `StationName_Localised` of
// `Docked`, `Location` and `Undocked`; `Name_Localised` of each mission of the
// three lists of `Missions`, its title; `Stake_Localised` of both sides of
// each conflict of the three place lines; `ValueStr_Localised` of each
// modified value of a `Loadout` module and of `EngineerCraft`;
// `Type_Localised` of `MarketBuy` and `MarketSell`, beside the commodity's
// code; in `Market.json`, the `StationName_Localised` of the file and the
// `Name_Localised` and `Category_Localised` of each item; `Genus_Localised`,
// `Species_Localised` and `Variant_Localised` of `ScanOrganic` and of each
// item of `SellOrganicData`'s `BioData`, beside their symbols; and
// `Genus_Localised` of each entry of `SAASignalsFound`'s `Genuses`, beside its
// symbol. None drops a line or a genus of a mapping, makes a part of the
// politics unreadable, leaves the mission lists not given or makes
// `Market.json` unusable. The names and places of these keys are those the
// community's journal schemas (`jixxed/ed-journal-schemas`) give, read at the
// commit the function's comment names, and of the exobiology lines' those of
// Frontier's journal manual v38 and its examples.
//
// # The signal line
//
// The signal line, `FSSSignalDiscovered`, in `signals.go`, gives one
// `commander.SignalDiscovered`; it requires only the time and reads every
// other key apart, through `loosely`, as the Powerplay lines do: the system's
// `SystemAddress`, the `SignalType` as written, the name, the kind of signal
// source, its `ThreatLevel`, its `TimeRemaining` in seconds, the spawning
// state and faction, and the `SpawningPower` and `OpposingPower`; each of the
// four texts of two keys, the name (`SignalName_Localised` or `SignalName`),
// the kind (`USSType_Localised` or `USSType`), the state and the faction, is
// the game's English text, or the symbol when the line has none, through
// `localised`, and a text that is empty or only spaces, the type among them,
// is not given. The name is read only for a type `commander.SignalNameRead`
// allows, one on `commander.AllSignalTypes` that is not a carrier's, so a
// carrier's name, another player's, a name of a type the list lacks and a name
// of a line with no type are never read; `journal` holds no list of its own,
// and `IsStation` is not read.
//
// # Materials
//
// It is the one place that knows which line adds materials and which spends
// them, and it never reads a line's category. An engineering roll gives two
// events, the module's and the materials its ingredients spent; a line that
// names no material, such as a contribution of credits, gives none. A
// `Synthesis` line that lists materials gives two events too, the materials it
// spent and a `Synthesised` with them, through the one helper a roll's
// ingredients share; one with no list or an empty one gives none, and its
// `Name` is not decoded, since the synthesis table holds no journal names.
//
// # Batches and side files
//
// Each batch carries the time of the newest line read, decoded or not.
//
// Reads every side file (`Status.json`, `ModulesInfo.json`, `NavRoute.json`,
// `Cargo.json` and `Market.json`) through one generic routine, which decides for every side
// file what it is: absent is normal; content that is empty, unreadable or not
// whole, one well-formed JSON value as `json.Valid` reports it, is read again
// after 50 ms through `Options.Wait`, ten tries in all, then is "not ready";
// and whole content that the file's decoder refuses is
// `commander.SideUnusable` at once, with no wait and no further try, since a
// part of a JSON value is never a whole one; none is an error.
// `ModulesInfo.json` requires each module's `Slot` and `Item` alone: a `Power`
// or a `Priority` that is absent or `null` is not given, and a `Power` that is
// not a number makes the file unusable.
//
// `Market.json`, the commodity market the player last opened, which
// `Reader.Market` reads into a `commander.MarketFile`, requires its
// `timestamp`, its `Items`, a JSON array that may be empty, and in each item a
// `Name` that is a text of more than spaces, kept as written. Each other key
// it reads is not given when absent or `null`: the `MarketID`, a whole number
// of 64 bits; the `StationName`, `StationType` and `StarSystem`, texts not
// given when empty or only spaces; and in each item the `Category`, a text
// not given when empty or only spaces, the `BuyPrice`, `SellPrice`,
// `MeanPrice`, `Stock`, `Demand`, `StockBracket` and `DemandBracket`, whole
// numbers of 64 bits kept whatever their size or sign, and the `Consumer`,
// `Producer`, `Rare` and `IllegalElsewhere` flags. A value of another JSON
// type than its key's, a text for a number, a fraction for a whole number or a
// number for a text, makes the file unusable. Its three display texts are read
// through `displayText`. The `event`, an item's `id`, `CarrierDockingAccess`
// and every other key are not read; the items keep the file's order; nothing
// is put in its normal form. The names, places and JSON types are those the
// community's journal schemas give at commit `128c100`, and
// `IllegalElsewhere`'s, which they do not name, those of the files of update
// 4.5.0.0; nothing is required because the schemas require it.
//
// # What it implements and holds
//
// Implements `commander.Source`. Holds a read position and no player state;
// its tests also run the `Tracker` on top of it, on `journaltest` folders.
// Never writes to the folder, and holds no file open past the read that opened
// it. Nothing is read before the first call. Imports `commander` and no MCP.
//
// # Rules from watching the game
//
// The rules it keeps, each observed with the game running or in another
// project's history:
//
//   - It never creates, changes or deletes anything in the folder.
//
//   - No handle on a game file outlives the read that opened it. Files are
//     opened with os.Open, which on Windows shares read and write, as the
//     game needs.
//
//   - Nothing is read and no folder is looked for before the first call of a
//     method: New touches no file.
//
//   - The read position moves only to the last line end. What follows it is
//     read again next time, so a line split across two writes is handed over
//     exactly once.
//
//   - A folder listing finds files and never decides whether to read one.
//
//   - A line is decoded only when its event has a decoder: its name is read
//     first, and every other line is skipped without being parsed. The line's
//     time, which the game writes before the name, is kept from that first
//     read, so that a batch knows the time of its newest line. A line that
//     does not parse, and a file that does not open, are counted and skipped;
//     the line's content is never kept, logged or put in an error.
//
//   - Every side file is read by one routine: open, read whole, close at
//     once. Every wait goes through Options.Wait and ends when the context
//     ends.
package journal
