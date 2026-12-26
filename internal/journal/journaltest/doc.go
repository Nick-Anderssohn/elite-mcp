// Package journaltest builds a journal folder by hand for a test, and writes
// into it as the game does. It is test support: only test files import it.
//
// It is the one way a test gets a journal folder, at every test level, so the
// levels cannot disagree about what the game writes. It imports nothing of the
// project.
//
// In full, it builds a journal folder by hand for a test, in the test's
// temporary directory, and writes into it as the game does: either name
// format, CR LF line ends, a file held open for writing, a byte-order mark, a
// line split across two writes, a line that is not JSON, and side files
// written whole, emptied, half written, removed or rewritten in place.
//
// # Line builders
//
// Has one builder for each kind of line the reader decodes, which writes the
// game's keys with made-up values and a few keys the reader does not read,
// listed together in `Every`, among them a ship's loadout with its modules
// (`Loadout`, `Module`, `Engineering`; `Loadout`'s `Rebuy` and `Module`'s
// `AmmoInClip` and `AmmoInHopper` are each an `any` written as given, a
// module's two keys after `Priority` and before `Health`, so that a test can
// write a text, a fraction or a number below 0, and left unset each writes the
// line of before, `"Rebuy":0` and no ammunition key), the module and
// engineering lines, and the material lines (`Materials`, `Material`,
// `TradeSide` and one builder for each line that changes materials, each
// writing the game's category, which the reader never reads; a `Material` of a
// list writes the display name its `DisplayName` gives, or else
// `DefaultMaterialDisplayName`, a made-up text), the Powerplay lines
// (`Powerplay`, `PowerplayJoin`, `PowerplayLeave`, `PowerplayDefect`,
// `PowerplayMerits` and `PowerplayRank`, each writing `DefaultPower` or, for
// the Power joined of a defection, `OtherPower`, two Powers that do not exist
// in the game, a Power field taking `Empty`, and each number field, a rank,
// merits or seconds pledged, an `any` written as given, so that a test can
// write a value of a type the game never writes), the `Reputation` line, whose
// four numbers are such fields too, the politics of the three place lines
// (`Location`, `FSDJump` and `CarrierJump` each take a `Politics`, with
// `SystemPowerplay`, `ConflictProgress`, `Faction`, `Conflict` and
// `ConflictSide`, every Power and faction made up; `Every` writes every key of
// them), the cargo line (`Cargo`, `CargoItem`), the engineer progress line in
// its two forms (`EngineerProgress` with its `EngineerEntry` list, and
// `EngineerUpdate`), which `Every` keys as the event name, a slash and the
// form, and `EventOf` turns back into the event name; and the fleet lines
// (`StoredShips` with `ListedShip`, `StoredModules` with `ListedModule`, and
// one builder for each line that changes them, `ShipyardSwap` and
// `ShipyardBuy` in a form that stores the ship flown before and one that sells
// it); and the signal line (`FSSSignalDiscovered`, whose `SystemAddress`,
// `ThreatLevel`, `TimeRemaining` and `IsStation` are each an `any` written as
// given, a number or the flag left nil writing no key but the address, which
// defaults to `DefaultSystemAddress`, whose type takes any word,
// `DefaultSignalType` by default, and whose name, `DefaultSignalName` by
// default, and other texts take `Empty`, a text left "" writing no key; it
// writes the two carrier types itself, `FleetCarrierSignal` and
// `SquadronCarrierSignal`, and exports four made-up carrier names,
// `MadeUpFleetCarrier`, `OtherMadeUpFleetCarrier`, `ThirdMadeUpFleetCarrier`
// and `MadeUpSquadronCarrier`, listed by `MadeUpCarrierNames`, so that no test
// names a real carrier; `Every` writes an unidentified signal source with
// every key the reader reads, and `IsStation`); and the crime and payment
// lines, in `crimes.go` (`CommitCrime`, `CrimeConfirm`, `CrimeBountyPayoff`,
// `Surrender`, and `PayFines` and `PayBounties`, each a `Payment`, which can
// be written with a faction, with `AllFines` true, or with neither; and
// `Jurisdiction`, an entry of a `Jurisdictions` list), each writing with the
// game's keys those the reader does not read: a crime's `Victim`, the made-up
// `DefaultCrimeVictim`, and its `CrimeType`; a payment's `Amount` and
// `ShipID`, and its `BrokerPercentage` when given; a payoff's
// `WasGlobalPayoff` and `MaxTierPaidOff`; and an entry's `FactionID` or
// `PowerID`, the one that fits its `Type`, and its `Hostile` and `CrimeTier`
// when given; and the market trade lines, in `trades.go` (`MarketBuy` and
// `MarketSell`), whose `MarketID` defaults to `DefaultMarketID` and whose
// commodity, `DefaultCommodity` by default, is a well-known public one, every
// figure made up; and the exobiology lines, in `exobiology.go`
// (`ScanOrganic`; `SellOrganicData` with its `OrganicItem`s; and
// `SAASignalsFound` with its `SAASignal`s and `SAAGenus`es); and the
// `Statistics` line, in `statistics.go`.
//
// `Statistics` writes the `StatisticsSection`s it is given, in the order given,
// each an object of figures whose names and values are written as given, so
// that a test can write a name twice, a text for a number or, through a
// `json.Number`, the very digits of one; nil writes `DefaultStatistics`, three
// sections of the game's own with made-up figures, and an empty list none. Its
// `Outside` are keys of the line's own written after the sections, such as one
// that holds no object. The two Unread keys that end every line are, on this
// line, read by its rule: `Unread_Text` is a value outside any section, and
// `Unread_Nested` a section with no figure and two values left out.
//
// The exobiology builders write the game's keys in the game's order, with
// those the reader does not read: a scan's `WasLogged`, a sale's `MarketID`
// and a mapping's `Signals`. Their defaults are the symbols, texts, value and
// bonus of the examples of Frontier's journal manual v38, the species Tubus
// Conifer (`DefaultGenus`, `DefaultSpecies` and `DefaultVariant`, each with
// its `…Localised` text, `DefaultOrganicValue` and `DefaultOrganicBonus`),
// with `DefaultSystemAddress`, `DefaultBodyID` and `DefaultBody` as the
// body's name; every id is made up. Each id, value, bonus and count is an
// `any` written as given, nil writing the default, so that a test can write a
// text or a fraction; each text field takes `Empty`; and `Omit` leaves keys
// out, of a line, an item, a signal or a genus. Nil items write one default
// item and an empty list `"BioData":[]`; nil signals or genera write one
// default entry and an empty list `[]`. `Every` lists the three, each writing
// every key.
//
// `ApproachBody` and `LeaveBody`, which share `bodyKeys`, take a `BodyID`, an
// `any` written as given, 0, the main star's id, among them; left nil, each
// writes `"BodyID":3`, `DefaultBodyID`, the line it wrote before, byte for
// byte. The body ids of the other builders, `FSDJump`'s `"BodyID":0` among
// them, are untouched.
//
// Each figure and the `Count` of a trade line is an `any` written as given,
// so that a test can write a text or a fraction, nil writing the default; its
// `Type_Localised` and each of a sale's three marks, `StolenGoods`,
// `IllegalGoods` and `BlackMarket`, is an `any` written as given too, nil
// writing no key, as the game writes a mark only when it is true. `Every`
// writes the purchase with its `Type_Localised`, and the sale with its
// `Type_Localised` and all three marks true.
//
// The old form names well-known public factions, `DefaultCrimeFaction` by
// default, as the voucher builders do; a jurisdiction's default name is made
// up, `DefaultJurisdiction`, and a Power's is `DefaultPower` or `OtherPower`;
// every amount is made up. A number or a yes-or-no of an entry, and a line's
// own `Fine`, `Bounty`, `AllFines`, `BrokerPercentage`, `WasGlobalPayoff` and
// `MaxTierPaidOff`, is an `any` written as given.
//
// A `CommitCrime` with `Jurisdictions`, even an empty list, is of the new form
// and writes none of the old form's `Faction`, `Fine` and `Bounty` unless
// given, so a line of both forms can be written. `Every` lists `CommitCrime`
// in three forms, `EveryCommitCrimeFine`, `EveryCommitCrimeBounty` and
// `EveryCommitCrimeJurisdictions`, and writes on the new-form lines every key
// the community's journal schemas give them at commit `128c100`; the comments
// of the new-form builders and of `Jurisdiction` say that their keys are those
// schemas', that no such line had been seen in a real journal when they were
// written, and that their values show no rule of the game.
//
// # Side files, empty texts and display texts
//
// It also has builders for the content of `Status.json`, `ModulesInfo.json`
// (`ModulesInfo`, `ModuleDraw`, `DefaultModuleDraws`), `NavRoute.json`
// (`NavRoute`, `RouteStop`, `NavRouteClear`), `Cargo.json`
// (`Cargo.Content`) and `Market.json` (`MarketFile`, `Market`, `MarketItem`,
// `DefaultMarketItems`).
//
// `Market.Content` writes `Market.json` as the game writes it: the top keys
// and `"Items":[ ` on the first line, one item on a line, CR LF ends, with
// the keys the reader does not read, the `event` and each item's `id`, and the
// Unread keys after the game's. Its defaults are the station of the package's
// defaults (`DefaultMarketID`, `DefaultStation`, `DefaultStationType`,
// `DefaultSystem`), so that a default docked `Location` or `Docked` line and a
// default `Market.json` are of one station, and three commodities by their
// real codes with made-up ids and figures: one in stock, one wanted, and one
// the station does not trade. The market id and each figure and flag of an
// item are an `any` written as given, a text or a fraction among them, so that
// a test can write a file the reader refuses, nil writing the default, 0 or
// `false`; the three display texts, `StationLocalised`, `NameLocalised` and
// `CategoryLocalised`, are an `any` written as given after their plain key,
// nil writing no key; and the station's name, type and system take `Empty`.
// It is a side file's builder and not in `Every`, which lists journal lines.
//
// A text field whose comment names it takes `Empty`, which writes the key with
// an empty text, as the game writes a ship with no name: the ship's name and
// ident of `LoadGame`, `Loadout` and `SetUserShipName`, the name of a
// `ListedShip` and the legal state of `Status`; a name of one space is written
// as given; no default writes an empty value.
//
// Four fields write the twins of the display texts, each an `any` written as
// given directly after the key it is the twin of: `StationNameLocalised` of
// `Docked`, `Location` and `Undocked`, `NameLocalised` of a `ListedMission`,
// `StakeLocalised` of a `ConflictSide` and `ValueStrLocalised` of a
// `Modifier`; left unset, each builder writes the line it wrote before, a
// `Modifier` given as text with its `"ValueStr_Localised":"Made Up"` among
// them, and `Every` writes each of the four, with made-up symbols and texts.
//
// `Docked`, `Location` and `CarrierJump` take the station's government,
// `StationGovernment` and `StationGovernmentLocalised`, each an `any` written
// as given after the station's keys (after `MarketID` on `Docked`, after the
// station's faction on the other two, which write them only when docked), nil
// writing no key, so that each builder left unset writes byte for byte the
// line it wrote before; `Every` writes both on its `Docked` line and on its
// docked `Location` and `CarrierJump` lines, the game's symbols with made-up
// display texts (`EveryStationGovernment`, `EveryStationGovernmentText`,
// `EveryCarrierGovernment` and `EveryCarrierGovernmentText`). The keys of a
// `CarrierJump`'s government are those of the journal's documentation and the
// community's journal schemas: no real such line had been seen when they were
// added.
//
// A place line whose `Politics` is the zero value writes no key of the
// politics, the very line its builder wrote before the politics were read,
// byte for byte, and the Powerplay builders write by default the lines they
// wrote before their Power, rank and merits were read.
//
// # Stored folders and Hot
//
// Writes a stored folder kept in the repository to disk with CR LF, as stored
// or moved in time (`WriteStored`, `WriteStoredMoved`). Goes on writing `Hot`
// on every line it wrote it on, with the fields that set it, as the builds
// before 4.5.0.0 did and as the stored folders of `internal/scenarios` hold
// it, though the reader decodes none. The one way a test gets a journal
// folder. Imports no project package.
//
// # What the game does, and what this package copies
//
//   - Journal files are named Journal.<time>.<part>.log, with the time in
//     local time in one of two formats: Name writes the current one, OldName
//     the one used before 2022.
//
//   - The game keeps the newest journal file open for writing while it plays,
//     and appends to it. Folder.Start does the same, until the test calls
//     File.Close or ends.
//
//   - Every line is one JSON object and ends in CR LF. The repository's
//     .gitattributes makes every stored text file LF, so no fixture stored in
//     the repository can hold CR LF: this package writes the CR LF.
//
//   - A side file such as Status.json is rewritten in place: truncated, then
//     written again. A reader can catch it empty, and in principle half
//     written.
//
// A folder kept in the repository, a stored folder, is written to disk with
// WriteStored or WriteStoredMoved, which add the CR LF and can move every time
// in the folder by the same amount (stored.go).
//
// # Made-up values
//
// Every name and value this package writes by default is made up: the
// commander Test Pilot, account id F0000001. System and station names in a
// fixture are well-known public ones (Sol, Abraham Lincoln) or made up. No
// real journal line, and no value from one, may enter a fixture.
package journaltest
