package commander

import (
	"context"
	"time"
)

// Source is what commander needs from the game's files. journal implements
// it.
//
// After the first cycle the interface gains one method for each further side
// file, in the cycle that first reads it, and nothing else: Newer and Older
// do not change. Batch changed once, in the second cycle, which added Newest:
// an answer says how old it is by the time of the newest line read, and
// most lines have no decoder, so no event carries their time.
type Source interface {
	// Newer returns what was written since the last call, as one batch for
	// each file touched, oldest first. The first call returns the newest
	// file from its start. When the game was restarted between two calls it
	// returns several batches: the rest of the old file, then the new one.
	Newer(ctx context.Context) ([]Batch, error)
	// Older returns the batch of the file before the oldest one handed over
	// so far. ok is false when there is none.
	Older(ctx context.Context) (b Batch, ok bool, err error)
	// Status returns Status.json.
	Status(ctx context.Context) (SideFile[Status], error)
	// ModulePower returns ModulesInfo.json: the power each module draws.
	ModulePower(ctx context.Context) (SideFile[ModulePower], error)
	// Route returns NavRoute.json: the route plotted in the galaxy map.
	Route(ctx context.Context) (SideFile[Route], error)
	// Cargo returns Cargo.json: what the hold of the vessel the player is
	// in holds.
	Cargo(ctx context.Context) (SideFile[CargoFile], error)
	// Market returns Market.json: the commodity market the player last
	// opened.
	Market(ctx context.Context) (SideFile[MarketFile], error)
}

// Batch is the events of one journal file, or of the part of it just read.
//
// A Batch never holds a raw line or any part of one: only the events decoded
// from the lines, and counts.
type Batch struct {
	File       FileRef // equal for two batches of one file
	Header     Header  // the file's first line; Known is false until it has been read
	Events     []Event // in file order
	Lines      int     // lines read, decoded or not
	Dropped    int     // lines that could not be decoded
	Unreadable bool    // the file could not be opened or read; Events is empty
	// Newest is the time of the newest line read, decoded or not, in UTC.
	// It is zero when no line read gave a time: a line's time is its
	// timestamp, when the line writes it before its event's name, as the
	// game does.
	Newest time.Time
}

// FileRef names one journal file by what its name holds.
type FileRef struct {
	// NameTime is the time in the file's name. It is local time with no
	// zone: compare it only with another NameTime, never with an event's
	// time.
	NameTime time.Time
	// Part is the part number in the file's name, 1 for the first part of a
	// session.
	Part int
}

// Header is what a journal file's first line says about the file.
type Header struct {
	Known       bool      // false until the first line has been read
	Started     time.Time // the first line's own timestamp, in UTC
	GameVersion string    // the game's version, as the line gives it
	Part        int       // the part number the line gives
}

// SideState says whether a side file could be read.
type SideState int

// The states of a side file. The zero value is SideAbsent, so a SideFile
// that was never filled in claims nothing.
const (
	// SideAbsent is a side file that does not exist. It is normal: the game
	// writes some of them only after the player does something.
	SideAbsent SideState = iota
	// SidePresent is a side file that was read whole and parsed.
	SidePresent
	// SideNotReady is a side file that stayed empty, unreadable or not one
	// whole JSON value through every try: the game was writing it. It is not
	// an error.
	SideNotReady
	// SideUnusable is a side file that was read whole, one well-formed JSON
	// value, and that its decoder refused: it lacks something the server
	// requires, or holds a value of a kind the server does not expect. It is
	// not read again in the same call, since a further try could only read
	// the same content. It is not an error.
	SideUnusable
)

// String returns the state's name, for logs and test failures.
func (s SideState) String() string {
	switch s {
	case SideAbsent:
		return "absent"
	case SidePresent:
		return "present"
	case SideNotReady:
		return "not ready"
	case SideUnusable:
		return "unusable"
	}
	return "unknown side file state"
}

// SideFile is one side file as read: its state, its own timestamp, its value.
// At and Value are set only when State is SidePresent.
type SideFile[T any] struct {
	State SideState
	At    time.Time // the file's own timestamp
	Value T
}

// Status is the part of Status.json the server uses. Each value is kept only
// when the file holds it: the file the game writes when it closes holds
// neither.
type Status struct {
	Balance       int64 // the credit balance
	HasBalance    bool
	LegalState    string // the game's word for it, as written: see AllLegalStateWords
	HasLegalState bool
}

// ModulePower is ModulesInfo.json: one entry for each module the cockpit's
// right-hand modules panel lists, with the power it draws when the file gives
// a figure for it: it has been seen to give none for hull and module
// reinforcement packages. The game rewrites the file when that panel is
// opened and a figure has changed. It does not say which modules are
// switched on.
type ModulePower struct {
	Modules []ModuleDraw // in the file's order
}

// ModuleDraw is one module of ModulesInfo.json.
type ModuleDraw struct {
	Slot     string       // the slot, as the file writes it
	Item     string       // the module's code, as the file writes it; compare its normal form
	Power    Opt[float64] // the power it draws, in megawatts; not given when the file gives no figure, never read as 0
	Priority Opt[int]     // its power priority as the file gives it, counted from 0
}

// RouteClearEvent is the event NavRoute.json names when the player cleared
// the route.
const RouteClearEvent = "NavRouteClear"

// Route is NavRoute.json: the route last plotted in the galaxy map, from
// the system it was plotted in to its destination.
type Route struct {
	// Event is the event the file names: NavRoute for a plotted route, and
	// RouteClearEvent for a cleared one, whose list is empty.
	Event string
	Stops []RouteStop // in the route's order, the first being where it was plotted from
}

// RouteStop is one system of NavRoute.json.
type RouteStop struct {
	System    string        // StarSystem
	Address   SystemAddress // SystemAddress
	Pos       [3]float64    // StarPos: the system's coordinates, in light years
	StarClass string        // the class of the star a jump arrives at, as the game writes it
}

// CargoFile is Cargo.json: the hold of the vessel the player is in, which
// the game rewrites whenever the cargo changes. Its own timestamp is the
// SideFile's At.
type CargoFile struct {
	// Vessel is the vessel whose hold the file lists, as the game writes it:
	// CargoVesselShip or CargoVesselSRV. Not given means the ship, as in the
	// files of older versions.
	Vessel Opt[string]
	// Count is the tons in the hold, as the file gives it. Not read by any
	// rule: the tons are worked out from Inventory.
	Count     Opt[int]
	Inventory []CargoItem // in the file's order
}

// CargoItem is one kind of goods in a hold, as a Cargo line or Cargo.json
// lists it.
type CargoItem struct {
	// Name is the goods' code, as the game writes it, such as "gold" or
	// "drones". Compare its normal form only.
	Name string
	// DisplayName is the name the game writes beside the code
	// (Name_Localised), in the game's language; the game leaves it out for
	// many goods.
	DisplayName Opt[string]
	Count       int // units, which are tons
	// Stolen is how many of Count are stolen. The game writes a number;
	// older versions wrote true or false, which the reader turns into Count
	// or 0.
	Stolen    int
	MissionID Opt[MissionID] // given for goods a mission gave or asks for
}

// The vessels a Cargo line or Cargo.json names, as the game writes them.
const (
	CargoVesselShip = "Ship"
	CargoVesselSRV  = "SRV"
)

// MarketFile is Market.json: the commodity market the player last opened,
// which the game writes each time the player opens one. It is the station of
// the last market opened, not the station the player is at. Its own timestamp
// is the SideFile's At.
//
// It holds nothing of the file but what the reader reads: each value the file
// may leave out is an Opt, not given when the file lacks the key or holds
// null, and every value is as the file writes it.
type MarketFile struct {
	MarketID    Opt[MarketID] // MarketID: the market's id, which identifies the station
	Station     Opt[string]   // StationName, as written; not given when empty or only spaces
	StationText Opt[string]   // StationName_Localised: the station's display text, beside its name
	StationType Opt[string]   // StationType, the game's word; not given when empty or only spaces
	System      Opt[string]   // StarSystem; not given when empty or only spaces
	Items       []MarketItem  // in the file's order
}

// MarketItem is one commodity of Market.json. The file lists many commodities
// a station does not trade, with a stock and a demand of 0 and prices above 0:
// which are traded is commander's rule, not the reader's. No documentation
// says what MeanPrice, the brackets, Producer, Consumer, Rare or
// IllegalElsewhere mean; each is kept as written.
type MarketItem struct {
	// Name is the commodity's code as the file writes it, a symbol such as
	// "$gold_name;". Compare its normal form only.
	Name        string
	DisplayName Opt[string] // Name_Localised: the commodity's display name, beside its code
	// Category is the category's code as the file writes it, a symbol such
	// as "$MARKET_category_metals;"; not given when empty or only spaces.
	Category     Opt[string]
	CategoryText Opt[string] // Category_Localised: the category's display text, beside its code
	// The figures, each the whole number the file holds, of any size or
	// sign, in credits for the three prices and in units for the stock and
	// the demand.
	BuyPrice      Opt[int64] // BuyPrice: what the player pays the station for one unit
	SellPrice     Opt[int64] // SellPrice: what the station pays the player for one unit
	MeanPrice     Opt[int64] // MeanPrice, as written
	Stock         Opt[int64] // Stock
	Demand        Opt[int64] // Demand
	StockBracket  Opt[int64] // StockBracket, the game's level, as written
	DemandBracket Opt[int64] // DemandBracket, the game's level, as written
	// The game's four flags, as written.
	Consumer         Opt[bool] // Consumer
	Producer         Opt[bool] // Producer
	Rare             Opt[bool] // Rare
	IllegalElsewhere Opt[bool] // IllegalElsewhere, a key no documentation names
}
