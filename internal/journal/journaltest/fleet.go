package journaltest

import "time"

// The builders of the lines of the player's fleet: the two lists of what is
// in storage, and the ship and module lines that change it. Each follows the
// rules of the builders in lines.go: the game's key names in the game's
// order, a zero value means the made-up default, Omit leaves keys out, and
// the Unread keys come last. Each also writes keys of the game's own that the
// reader does not read, the prices among them. The systems and stations are
// well-known public ones; every name, id and figure is made up. Ship types
// and module codes are the game's own.

// Made-up defaults of the fleet lines.
const (
	// DefaultRemoteSystem and DefaultRemoteMarketID are where a ship or a
	// module stored away from the list's station is, given no place.
	DefaultRemoteSystem   = "Alpha Centauri"
	DefaultRemoteMarketID = 3000000002
	// DefaultTransferPrice and DefaultTransferTime are the price, in credits,
	// and the time, in seconds, of a transfer given none.
	DefaultTransferPrice = 12345
	DefaultTransferTime  = 600
)

// Every form of a fleet line the game writes in more than one form, as a key
// of Every.
const (
	// EveryShipyardSwapSells is the ShipyardSwap line that sells the ship
	// flown before; the line keyed "ShipyardSwap" stores it.
	EveryShipyardSwapSells = "ShipyardSwap" + formSeparator + "sells"
	// EveryShipyardBuySells is the ShipyardBuy line that sells the ship
	// flown before; the line keyed "ShipyardBuy" stores it.
	EveryShipyardBuySells = "ShipyardBuy" + formSeparator + "sells"
)

// ListedShip is one ship of a StoredShips line. In ShipsHere it is written
// with its id, type, name, value and whether it is hot. In ShipsRemote it is
// written with its place and the price and time of a transfer too, or, when
// InTransit is true, with InTransit and no place.
type ListedShip struct {
	ShipID            uint64 // 0 means DefaultOtherShipID
	ShipType          string // "" means DefaultOtherShip
	ShipTypeLocalised string // "" leaves it out, as the game does when it equals the code
	Name              string // "" leaves it out; Empty writes an empty name, as the game does for a remote ship with none
	Value             int64  // written as given
	Hot               bool
	// The keys of a remote ship.
	StarSystem    string // "" means DefaultRemoteSystem
	ShipMarketID  uint64 // 0 means DefaultRemoteMarketID
	TransferPrice int64  // 0 means DefaultTransferPrice
	TransferTime  int64  // 0 means DefaultTransferTime
	InTransit     bool
	Omit          []string // keys of the ship left out
}

// object returns the ship as a StoredShips line writes it in ShipsHere, or,
// when remote is true, in ShipsRemote.
func (s ListedShip) object(remote bool) string {
	fields := []KeyValue{
		{"ShipID", or(s.ShipID, DefaultOtherShipID)},
		{"ShipType", or(s.ShipType, DefaultOtherShip)},
	}
	if s.ShipTypeLocalised != "" {
		fields = append(fields, KeyValue{"ShipType_Localised", s.ShipTypeLocalised})
	}
	if s.Name != "" {
		fields = append(fields, KeyValue{"Name", orText(s.Name, "")})
	}
	switch {
	case remote && s.InTransit:
		fields = append(fields, KeyValue{"InTransit", true})
	case remote:
		fields = append(fields,
			KeyValue{"StarSystem", or(s.StarSystem, DefaultRemoteSystem)},
			KeyValue{"ShipMarketID", or(s.ShipMarketID, DefaultRemoteMarketID)},
			KeyValue{"TransferPrice", or(s.TransferPrice, DefaultTransferPrice)},
			KeyValue{"TransferTime", or(s.TransferTime, DefaultTransferTime)},
		)
	}
	fields = append(fields, KeyValue{"Value", s.Value}, KeyValue{"Hot", s.Hot})
	return object(s.Omit, fields...)
}

// DefaultShipsHere and DefaultShipsRemote are the ships a StoredShips line
// lists when it is given none: one here, one stored at another station and
// one in transit.
var (
	DefaultShipsHere   = []ListedShip{{Value: 40000}}
	DefaultShipsRemote = []ListedShip{
		{ShipID: 3, ShipType: "asp", ShipTypeLocalised: "Asp Explorer", Name: "Made Up Two", Value: 6000000},
		{ShipID: 4, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", Value: 1000000, InTransit: true},
	}
)

// StoredShips is the line the game writes when the player opens a shipyard:
// every ship in storage, here and elsewhere. A list given an empty slice is
// written empty.
type StoredShips struct {
	At          time.Time
	StationName string       // "" means DefaultStation
	MarketID    uint64       // 0 means DefaultMarketID
	StarSystem  string       // "" means DefaultSystem
	ShipsHere   []ListedShip // nil means DefaultShipsHere
	ShipsRemote []ListedShip // nil means DefaultShipsRemote
	Omit        []string
}

// Line returns the line.
func (s StoredShips) Line() string {
	here, remote := s.ShipsHere, s.ShipsRemote
	if here == nil {
		here = DefaultShipsHere
	}
	if remote == nil {
		remote = DefaultShipsRemote
	}
	ships := func(entries []ListedShip, remote bool) verbatim {
		items := make([]string, len(entries))
		for i, ship := range entries {
			items[i] = ship.object(remote)
		}
		return list(items)
	}
	return build(s.At, "StoredShips", s.Omit,
		KeyValue{"StationName", or(s.StationName, DefaultStation)},
		KeyValue{"MarketID", or(s.MarketID, DefaultMarketID)},
		KeyValue{"StarSystem", or(s.StarSystem, DefaultSystem)},
		KeyValue{"ShipsHere", ships(here, false)},
		KeyValue{"ShipsRemote", ships(remote, true)},
	)
}

// ListedModule is one module of a StoredModules line. It is written with its
// place and the cost and time of a transfer, or, when InTransit is true,
// with InTransit and neither. Its engineering is written as a store line
// writes it.
type ListedModule struct {
	Name         string // the module's code; "" means DefaultModuleItem; written wrapped
	StorageSlot  int    // written as given
	StarSystem   string // "" means DefaultSystem
	MarketID     uint64 // 0 means DefaultMarketID
	TransferCost int64  // written as given
	TransferTime int64  // written as given
	Hot          bool
	InTransit    bool
	Engineering  StoredEngineering
	Omit         []string // keys of the module left out
}

// object returns the module as a StoredModules line writes it.
func (m ListedModule) object() string {
	fields := []KeyValue{
		{"Name", Wrapped(or(m.Name, DefaultModuleItem))},
		{"Name_Localised", "Made Up Module"},
		{"StorageSlot", m.StorageSlot},
	}
	if m.InTransit {
		fields = append(fields, KeyValue{"InTransit", true})
	} else {
		fields = append(fields,
			KeyValue{"StarSystem", or(m.StarSystem, DefaultSystem)},
			KeyValue{"MarketID", or(m.MarketID, DefaultMarketID)},
			KeyValue{"TransferCost", m.TransferCost},
			KeyValue{"TransferTime", m.TransferTime},
		)
	}
	fields = append(fields, KeyValue{"BuyPrice", 1000})
	fields = append(fields, m.Engineering.keys(m.Hot)...)
	return object(m.Omit, fields...)
}

// DefaultListedModules are the modules a StoredModules line lists when it is
// given none: an engineered one here, one at another station and one in
// transit.
var DefaultListedModules = []ListedModule{
	{Name: DefaultCraftItem, StorageSlot: 1, Engineering: StoredEngineering{Blueprint: DefaultBlueprint, Level: DefaultLevel, Quality: 1}},
	{StorageSlot: 2, StarSystem: DefaultRemoteSystem, MarketID: DefaultRemoteMarketID, TransferCost: 1500, TransferTime: DefaultTransferTime},
	{Name: DefaultWeapon, StorageSlot: 3, InTransit: true},
}

// StoredModules is the line the game writes when the player opens
// outfitting: every module in storage, wherever it is. Items given an empty
// slice is written empty.
type StoredModules struct {
	At          time.Time
	MarketID    uint64         // 0 means DefaultMarketID
	StationName string         // "" means DefaultStation
	StarSystem  string         // "" means DefaultSystem
	Items       []ListedModule // nil means DefaultListedModules
	Omit        []string
}

// Line returns the line.
func (s StoredModules) Line() string {
	modules := s.Items
	if modules == nil {
		modules = DefaultListedModules
	}
	items := make([]string, len(modules))
	for i, m := range modules {
		items[i] = m.object()
	}
	return build(s.At, "StoredModules", s.Omit,
		KeyValue{"MarketID", or(s.MarketID, DefaultMarketID)},
		KeyValue{"StationName", or(s.StationName, DefaultStation)},
		KeyValue{"StarSystem", or(s.StarSystem, DefaultSystem)},
		KeyValue{"Items", list(items)},
	)
}

// ShipyardBuy is the line the game writes when the player buys a ship. The
// ship flown before is stored, or sold when SellOld is true. The game writes
// the new ship's ShipyardNew line after it.
type ShipyardBuy struct {
	At                time.Time
	ShipType          string // "" means DefaultOtherShip
	ShipTypeLocalised string // "" means DefaultOtherShipLocalised
	OldShip           string // the type of the ship flown before; "" means DefaultShip
	OldShipID         uint64 // 0 means DefaultShipID
	SellOld           bool   // the ship flown before was sold, not stored
	MarketID          uint64 // 0 means DefaultMarketID
	Omit              []string
}

// Line returns the line.
func (b ShipyardBuy) Line() string {
	fields := []KeyValue{
		{"ShipType", or(b.ShipType, DefaultOtherShip)},
		{"ShipType_Localised", or(b.ShipTypeLocalised, DefaultOtherShipLocalised)},
		{"ShipPrice", 50000},
	}
	fields = append(fields, oldShipKeys(b.OldShip, b.OldShipID, b.SellOld)...)
	fields = append(fields, KeyValue{"MarketID", or(b.MarketID, DefaultMarketID)})
	return build(b.At, "ShipyardBuy", b.Omit, fields...)
}

// ShipyardSell is the line the game writes when the player sells a stored
// ship at a shipyard.
type ShipyardSell struct {
	At         time.Time
	ShipType   string // "" means DefaultOtherShip
	SellShipID uint64 // 0 means DefaultOtherShipID
	MarketID   uint64 // 0 means DefaultMarketID
	Omit       []string
}

// Line returns the line.
func (s ShipyardSell) Line() string {
	return build(s.At, "ShipyardSell", s.Omit,
		KeyValue{"MarketID", or(s.MarketID, DefaultMarketID)},
		KeyValue{"ShipType", or(s.ShipType, DefaultOtherShip)},
		KeyValue{"SellShipID", or(s.SellShipID, DefaultOtherShipID)},
		KeyValue{"ShipPrice", 25000},
		KeyValue{"System", DefaultSystem},
	)
}

// SellShipOnRebuy is the line the game writes when the player sells a stored
// ship to pay for a rebuy. The game spells its id's key SellShipId.
type SellShipOnRebuy struct {
	At         time.Time
	ShipType   string // "" means DefaultOtherShip
	SellShipID uint64 // 0 means DefaultOtherShipID
	Omit       []string
}

// Line returns the line.
func (s SellShipOnRebuy) Line() string {
	return build(s.At, "SellShipOnRebuy", s.Omit,
		KeyValue{"ShipType", or(s.ShipType, DefaultOtherShip)},
		KeyValue{"System", DefaultSystem},
		KeyValue{"SellShipId", or(s.SellShipID, DefaultOtherShipID)},
		KeyValue{"ShipPrice", 25000},
	)
}

// ShipyardTransfer is the line the game writes when the player sends for a
// ship stored elsewhere, to the station they are at.
type ShipyardTransfer struct {
	At                time.Time
	ShipType          string // "" means DefaultOtherShip
	ShipTypeLocalised string // "" means DefaultOtherShipLocalised
	ShipID            uint64 // 0 means DefaultOtherShipID
	TransferTime      int64  // 0 means DefaultTransferTime
	MarketID          uint64 // 0 means DefaultMarketID
	Omit              []string
}

// Line returns the line.
func (s ShipyardTransfer) Line() string {
	return build(s.At, "ShipyardTransfer", s.Omit,
		KeyValue{"MarketID", or(s.MarketID, DefaultMarketID)},
		KeyValue{"ShipType", or(s.ShipType, DefaultOtherShip)},
		KeyValue{"ShipType_Localised", or(s.ShipTypeLocalised, DefaultOtherShipLocalised)},
		KeyValue{"ShipID", or(s.ShipID, DefaultOtherShipID)},
		KeyValue{"System", DefaultRemoteSystem},
		KeyValue{"ShipMarketID", DefaultRemoteMarketID},
		KeyValue{"Distance", 4.375},
		KeyValue{"TransferPrice", DefaultTransferPrice},
		KeyValue{"TransferTime", or(s.TransferTime, DefaultTransferTime)},
	)
}

// ShipRedeemed is the line the game writes when the player redeems a ship
// bought pre-built. The game puts the ship into storage.
type ShipRedeemed struct {
	At                time.Time
	ShipType          string // "" means DefaultOtherShip
	ShipTypeLocalised string // "" means DefaultOtherShipLocalised
	NewShipID         uint64 // 0 means DefaultOtherShipID
	Omit              []string
}

// Line returns the line.
func (r ShipRedeemed) Line() string {
	return build(r.At, "ShipRedeemed", r.Omit,
		KeyValue{"ShipType", or(r.ShipType, DefaultOtherShip)},
		KeyValue{"ShipType_Localised", or(r.ShipTypeLocalised, DefaultOtherShipLocalised)},
		KeyValue{"NewShipID", or(r.NewShipID, DefaultOtherShipID)},
	)
}

// ModuleSellRemote is the line the game writes when the player sells a
// module out of storage.
type ModuleSellRemote struct {
	At          time.Time
	StorageSlot int    // written as given
	SellItem    string // "" means DefaultModuleItem; written wrapped
	Omit        []string
}

// Line returns the line.
func (s ModuleSellRemote) Line() string {
	fields := []KeyValue{
		{"StorageSlot", s.StorageSlot},
		{"SellItem", Wrapped(or(s.SellItem, DefaultModuleItem))},
		{"SellItem_Localised", "Made Up Module"},
		{"ServerId", 128000001},
		{"SellPrice", 500},
	}
	return build(s.At, "ModuleSellRemote", s.Omit, append(fields, shipKeys(0)...)...)
}

// FetchRemoteModule is the line the game writes when the player sends for a
// module stored elsewhere, to the station they are at.
type FetchRemoteModule struct {
	At           time.Time
	StorageSlot  int    // written as given
	StoredItem   string // "" means DefaultModuleItem; written wrapped
	TransferTime int64  // 0 means DefaultTransferTime
	Omit         []string
}

// Line returns the line.
func (f FetchRemoteModule) Line() string {
	fields := []KeyValue{
		{"StorageSlot", f.StorageSlot},
		{"StoredItem", Wrapped(or(f.StoredItem, DefaultModuleItem))},
		{"StoredItem_Localised", "Made Up Module"},
		{"ServerId", 128000001},
		{"TransferCost", 1500},
		{"TransferTime", or(f.TransferTime, DefaultTransferTime)},
	}
	return build(f.At, "FetchRemoteModule", f.Omit, append(fields, shipKeys(0)...)...)
}

// ModuleBuyAndStore is the line the game writes when the player buys a
// module straight into storage.
type ModuleBuyAndStore struct {
	At       time.Time
	BuyItem  string // "" means DefaultModuleItem; written wrapped
	MarketID uint64 // 0 means DefaultMarketID
	Omit     []string
}

// Line returns the line.
func (b ModuleBuyAndStore) Line() string {
	fields := []KeyValue{
		{"BuyItem", Wrapped(or(b.BuyItem, DefaultModuleItem))},
		{"BuyItem_Localised", "Made Up Module"},
		{"MarketID", or(b.MarketID, DefaultMarketID)},
		{"BuyPrice", 1000},
	}
	return build(b.At, "ModuleBuyAndStore", b.Omit, append(fields, shipKeys(0)...)...)
}
