package journaltest

import "time"

// The builders of the lines that name the player's ship. Each follows the
// rules of the builders in lines.go: the game's key names in the game's
// order, a zero value means the made-up default, Omit leaves keys out, and
// the Unread keys come last. Each also writes a few keys of the game's own
// that the reader does not read.

// Made-up defaults of the lines that name a ship.
const (
	// DefaultShipCode is the code of DefaultShip as a Loadout line and the
	// shipyard lines write it: in lower case, where LoadGame writes it as
	// the game spells it.
	DefaultShipCode = "sidewinder"
	// DefaultOtherShip, DefaultOtherShipLocalised and DefaultOtherShipID are
	// the ship a shipyard line switches to by default: another ship than the
	// one LoadGame names.
	DefaultOtherShip          = "eagle"
	DefaultOtherShipLocalised = "Eagle"
	DefaultOtherShipID        = 2
)

// Made-up figures a Loadout line writes by default.
const (
	DefaultMaxJumpRange  = 9.25
	DefaultUnladenMass   = 26.5
	DefaultCargoCapacity = 4
	DefaultFuelMain      = 2.0
	DefaultFuelReserve   = 0.25
)

// Loadout is the line the game writes with the ship the player is in: at
// login, on boarding and after a change in the outfitting. The game never
// writes the type's display name on it, and writes none after an
// engineering roll.
//
// With Modules nil it lists one module, a stock power plant in its slot,
// switched on. With Modules set it lists those, each as Module.Object
// writes it.
//
// Rebuy is written as given, so that a test can write a text, a fraction or
// a number below 0; nil writes the 0 the builder wrote before the field was
// added.
type Loadout struct {
	At            time.Time
	Ship          string  // "" means DefaultShipCode
	ShipID        uint64  // 0 means DefaultShipID
	ShipName      string  // "" means DefaultShipName; Empty writes an empty name
	ShipIdent     string  // "" means DefaultShipIdent; Empty writes an empty ident
	MaxJumpRange  float64 // 0 means DefaultMaxJumpRange
	UnladenMass   float64 // 0 means DefaultUnladenMass
	CargoCapacity int     // 0 means DefaultCargoCapacity
	FuelMain      float64 // 0 means DefaultFuelMain
	FuelReserve   float64 // 0 means DefaultFuelReserve
	Rebuy         any     // credits, written as given; nil means 0
	Modules       []Module
	Omit          []string
}

// Line returns the line.
func (l Loadout) Line() string {
	var modules any = []any{map[string]any{
		"Slot": "PowerPlant", "Item": "int_powerplant_size2_class1",
		"On": true, "Priority": 1, "Health": 1.0,
	}}
	if l.Modules != nil {
		items := make([]string, len(l.Modules))
		for i, m := range l.Modules {
			items[i] = m.Object()
		}
		modules = list(items)
	}
	return build(l.At, "Loadout", l.Omit,
		KeyValue{"Ship", or(l.Ship, DefaultShipCode)},
		KeyValue{"ShipID", or(l.ShipID, DefaultShipID)},
		KeyValue{"ShipName", orText(l.ShipName, DefaultShipName)},
		KeyValue{"ShipIdent", orText(l.ShipIdent, DefaultShipIdent)},
		KeyValue{"ModulesValue", 0},
		KeyValue{"HullValue", 0},
		KeyValue{"HullHealth", 1.0},
		KeyValue{"UnladenMass", or(l.UnladenMass, DefaultUnladenMass)},
		KeyValue{"CargoCapacity", or(l.CargoCapacity, DefaultCargoCapacity)},
		KeyValue{"MaxJumpRange", or(l.MaxJumpRange, DefaultMaxJumpRange)},
		KeyValue{"FuelCapacity", map[string]any{"Main": or(l.FuelMain, DefaultFuelMain), "Reserve": or(l.FuelReserve, DefaultFuelReserve)}},
		KeyValue{"Rebuy", orAny(l.Rebuy, 0)},
		KeyValue{"Modules", modules},
	)
}

// ShipyardSwap is the line the game writes when the player takes another
// ship out of a shipyard. The ship flown before is stored, or sold when
// SellOld is true. The game leaves ShipType_Localised out when the display
// name equals the code: Omit it for that case.
type ShipyardSwap struct {
	At                time.Time
	ShipType          string // "" means DefaultOtherShip
	ShipTypeLocalised string // "" means DefaultOtherShipLocalised
	ShipID            uint64 // 0 means DefaultOtherShipID
	OldShip           string // the type of the ship flown before; "" means DefaultShip
	OldShipID         uint64 // 0 means DefaultShipID
	SellOld           bool   // the ship flown before was sold, not stored
	MarketID          uint64 // 0 means DefaultMarketID
	Omit              []string
}

// Line returns the line.
func (s ShipyardSwap) Line() string {
	fields := []KeyValue{
		{"ShipType", or(s.ShipType, DefaultOtherShip)},
		{"ShipType_Localised", or(s.ShipTypeLocalised, DefaultOtherShipLocalised)},
		{"ShipID", or(s.ShipID, DefaultOtherShipID)},
	}
	fields = append(fields, oldShipKeys(s.OldShip, s.OldShipID, s.SellOld)...)
	fields = append(fields, KeyValue{"MarketID", or(s.MarketID, DefaultMarketID)})
	return build(s.At, "ShipyardSwap", s.Omit, fields...)
}

// oldShipKeys are the keys a ShipyardSwap or ShipyardBuy line names the ship
// flown before by: StoreOldShip and StoreShipID when it was stored, or
// SellOldShip, SellShipID and SellPrice when it was sold.
func oldShipKeys(ship string, id uint64, sold bool) []KeyValue {
	if sold {
		return []KeyValue{
			{"SellOldShip", or(ship, DefaultShip)},
			{"SellShipID", or(id, DefaultShipID)},
			{"SellPrice", 25000},
		}
	}
	return []KeyValue{
		{"StoreOldShip", or(ship, DefaultShip)},
		{"StoreShipID", or(id, DefaultShipID)},
	}
}

// ShipyardNew is the line the game writes when the player buys a ship, which
// becomes the ship flown. The game leaves ShipType_Localised out when the
// display name equals the code: Omit it for that case.
type ShipyardNew struct {
	At                time.Time
	ShipType          string // "" means DefaultOtherShip
	ShipTypeLocalised string // "" means DefaultOtherShipLocalised
	NewShipID         uint64 // 0 means DefaultOtherShipID
	Omit              []string
}

// Line returns the line.
func (n ShipyardNew) Line() string {
	return build(n.At, "ShipyardNew", n.Omit,
		KeyValue{"ShipType", or(n.ShipType, DefaultOtherShip)},
		KeyValue{"ShipType_Localised", or(n.ShipTypeLocalised, DefaultOtherShipLocalised)},
		KeyValue{"NewShipID", or(n.NewShipID, DefaultOtherShipID)},
	)
}

// SetUserShipName is the line the game writes when the player names a ship
// or gives it an ident.
type SetUserShipName struct {
	At           time.Time
	Ship         string // "" means DefaultShipCode
	ShipID       uint64 // 0 means DefaultShipID
	UserShipName string // "" means DefaultShipName; Empty writes an empty name
	UserShipID   string // "" means DefaultShipIdent; Empty writes an empty ident
	Omit         []string
}

// Line returns the line.
func (s SetUserShipName) Line() string {
	return build(s.At, "SetUserShipName", s.Omit,
		KeyValue{"Ship", or(s.Ship, DefaultShipCode)},
		KeyValue{"ShipID", or(s.ShipID, DefaultShipID)},
		KeyValue{"UserShipName", orText(s.UserShipName, DefaultShipName)},
		KeyValue{"UserShipId", orText(s.UserShipID, DefaultShipIdent)},
	)
}
