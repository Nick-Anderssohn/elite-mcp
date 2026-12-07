package commander

// The events of the player's fleet: the two lists the game writes of what
// is in storage (the ships, at a shipyard, and the modules, in outfitting),
// and the lines that change what is stored between two lists: a ship
// bought, sold, sent for or redeemed, and a module sold or sent for from
// storage, or bought straight into it. The module lines that also change a
// slot (a purchase, a store, a mass store and a retrieval) are the events
// of module_events.go, and ShipSwitched, of a swap at a shipyard, is with
// the other ship events.
//
// Sale and purchase prices are not read.

// StoredShipsListed is a StoredShips line, written when the player opens a
// shipyard: every ship the player has in storage, at this station (Here)
// and elsewhere (Remote). The ship flown is in neither.
type StoredShipsListed struct {
	Stamp
	StationName Opt[string]   // StationName: the station where the list was written
	System      Opt[string]   // StarSystem: its system
	MarketID    Opt[MarketID] // MarketID: its market
	Here        []ListedShip  // ShipsHere: the ships stored at this station
	// Remote is ShipsRemote: the ships stored elsewhere, each with its
	// place and the price and time of a transfer to this station, or in
	// transit.
	Remote []ListedShip
}

// ListedShip is one ship of a StoredShips line. A ship of ShipsHere has no
// place of its own: it is at the list's station. A ship of ShipsRemote has
// a system and a market, or is in transit and has neither.
type ListedShip struct {
	ShipID   ShipID      // ShipID
	TypeCode string      // ShipType: the game's code of the ship's type
	TypeName Opt[string] // ShipType_Localised: the type's display name, left out when it equals the code
	Name     Opt[string] // Name: the ship's name; empty when the player has not named it, or left out for such a ship here
	Value    Opt[int64]  // Value: the ship's value, in credits
	Hot      Opt[bool]   // Hot: the ship is wanted
	// The keys of a remote ship only.
	System        Opt[string]   // StarSystem: where it is stored
	MarketID      Opt[MarketID] // ShipMarketID: the market of the station it is stored at
	TransferPrice Opt[int64]    // TransferPrice: credits, to the list's station
	TransferTime  Opt[int64]    // TransferTime: seconds, to the list's station
	InTransit     Opt[bool]     // InTransit: the ship is on its way to a station
}

// StoredModulesListed is a StoredModules line, written when the player opens
// outfitting: every module the player has in storage, wherever it is.
type StoredModulesListed struct {
	Stamp
	StationName Opt[string]   // StationName: the station where the list was written
	System      Opt[string]   // StarSystem: its system
	MarketID    Opt[MarketID] // MarketID: its market
	Items       []ListedModule
}

// ListedModule is one module of a StoredModules line. A module in transit
// has no system and no market.
type ListedModule struct {
	Name         string        // Name: the module's code
	StorageSlot  Opt[int]      // StorageSlot: the game's number for its place in storage
	System       Opt[string]   // StarSystem: where it is stored
	MarketID     Opt[MarketID] // MarketID: the market of the station it is stored at
	TransferCost Opt[int64]    // TransferCost: credits, to the list's station
	TransferTime Opt[int64]    // TransferTime: seconds, to the list's station
	Hot          Opt[bool]     // Hot: the module is stolen
	InTransit    Opt[bool]     // InTransit: the module is on its way to a station
	// Engineering is the module's blueprint, grade and progress, as the
	// list gives them; no blueprint means it has none.
	Engineering StoredEngineering
}

// ShipBought is a ShipyardBuy line: the player bought a ship. The ship
// flown before is stored (StoreShipID) or sold (SellShipID); the game
// writes the new ship's ShipyardNew line after it.
type ShipBought struct {
	Stamp
	TypeCode     string        // ShipType: the code of the type of the ship bought
	StoreShipID  Opt[ShipID]   // StoreShipID: the ship flown before, put into storage
	StoreOldShip Opt[string]   // StoreOldShip: the code of its type
	SellShipID   Opt[ShipID]   // SellShipID: the ship flown before, sold
	MarketID     Opt[MarketID] // MarketID: the station where the ship was bought
}

// ShipSold is a ShipyardSell or a SellShipOnRebuy line: the player sold a
// stored ship.
type ShipSold struct {
	Stamp
	ShipID   ShipID        // SellShipID, or SellShipId of a sale on rebuy
	MarketID Opt[MarketID] // MarketID: the station where it was sold; a sale on rebuy names none
}

// ShipTransferStarted is a ShipyardTransfer line: the player sent for a
// stored ship, which is now on its way to the station the player is at.
type ShipTransferStarted struct {
	Stamp
	ShipID       ShipID        // ShipID: the ship sent for
	TypeCode     Opt[string]   // ShipType: the code of its type
	TransferTime Opt[int64]    // TransferTime: the seconds until it arrives
	MarketID     Opt[MarketID] // MarketID: the station it is sent to
}

// ShipRedeemed is a ShipRedeemed line: the player redeemed a ship bought
// pre-built, which the game puts into storage. It is not the ship flown.
type ShipRedeemed struct {
	Stamp
	TypeCode string      // ShipType: the code of the ship's type
	TypeName Opt[string] // ShipType_Localised: the type's display name, left out when it equals the code
	ShipID   ShipID      // NewShipID: the id of the ship redeemed
}

// StoredModuleSold is a ModuleSellRemote line: the player sold a module out
// of storage.
type StoredModuleSold struct {
	Stamp
	StorageSlot int    // StorageSlot: its place in storage
	SellItem    string // SellItem: the module's code
}

// StoredModuleFetched is a FetchRemoteModule line: the player sent for a
// stored module, which is now on its way to the station the player is at.
type StoredModuleFetched struct {
	Stamp
	StorageSlot  int        // StorageSlot: its place in storage
	StoredItem   string     // StoredItem: the module's code
	TransferTime Opt[int64] // TransferTime: the seconds until it arrives
}

// ModuleBoughtIntoStorage is a ModuleBuyAndStore line: the player bought a
// module straight into storage, at the station they are at. It has no
// engineering.
type ModuleBoughtIntoStorage struct {
	Stamp
	BuyItem  string        // BuyItem: the module's code
	MarketID Opt[MarketID] // MarketID: the station where it was bought
}
