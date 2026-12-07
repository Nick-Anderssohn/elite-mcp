package commander

import "time"

// Event is one thing the game reported, in this package's vocabulary.
type Event interface{ When() time.Time }

// Stamp is the time of the journal line an event came from. Every event
// embeds it, and so implements Event.
type Stamp struct {
	At time.Time // the line's timestamp, in UTC
}

// When returns the time of the line the event came from.
func (s Stamp) When() time.Time { return s.At }

// Opt is a value a journal line may leave out. Given is false when the line
// did not hold it; Value is then the zero value. An absent optional value is
// "not given", never a reason to drop the line.
//
// The rule for every event below: a field of type Opt is one the line may
// leave out. Every other field, the time aside, is one the decoder requires,
// and a line without it is counted as dropped. Only the fields a rule cannot
// work without are required.
type Opt[T any] struct {
	Value T
	Given bool
}

// Some returns v as a given value.
func Some[T any](v T) Opt[T] { return Opt[T]{Value: v, Given: true} }

// Ids are typed 64-bit integers. The game writes ids above 2^53, so they are
// never decoded through a float.
type (
	// SystemAddress is the game's id of a star system.
	SystemAddress uint64
	// MarketID is the game's id of a station's market, which identifies the
	// station.
	MarketID uint64
	// ShipID is the game's id of one of the player's ships.
	ShipID uint64
	// MissionID is the game's id of a mission.
	MissionID uint64
)

// Login is a Commander line: the player chose a commander.
type Login struct {
	Stamp
	AccountID Opt[string] // FID
	Name      string      // the commander's name
}

// GameLoaded is a LoadGame line: the game finished loading the commander.
type GameLoaded struct {
	Stamp
	AccountID     Opt[string] // FID
	Name          string      // Commander: the commander's name
	Vessel        Opt[string] // Ship: the game's code of the vessel, a ship, an SRV or a suit
	VesselName    Opt[string] // Ship_Localised: the vessel's display name, when given
	ShipID        Opt[ShipID]
	ShipName      Opt[string] // the ship's name; empty or one space when the player has not named it
	ShipIdent     Opt[string] // the player's own ident for the ship; empty when they set none
	Credits       int64
	Loan          int64
	StartedLanded Opt[bool] // StartLanded
}

// Located is a Location line: where the player is, written at login and
// after a death.
type Located struct {
	Stamp
	System      string        // StarSystem
	Address     SystemAddress // SystemAddress
	Body        Opt[string]
	BodyType    Opt[string]
	Docked      Opt[bool]
	StationName Opt[string]
	StationType Opt[string]
	MarketID    Opt[MarketID]
	OnFoot      Opt[bool]
	InSRV       Opt[bool]
	Taxi        Opt[bool]
	Multicrew   Opt[bool]
}

// Jumped is an FSDJump line: the player's ship arrived in a system.
type Jumped struct {
	Stamp
	System    string        // StarSystem
	Address   SystemAddress // SystemAddress
	Body      Opt[string]
	BodyType  Opt[string]
	Taxi      Opt[bool]
	Multicrew Opt[bool]
}

// CarrierJumped is a CarrierJump line: the fleet carrier the player is on
// arrived in a system.
type CarrierJumped struct {
	Stamp
	System      string        // StarSystem
	Address     SystemAddress // SystemAddress
	Body        Opt[string]
	BodyType    Opt[string]
	Docked      Opt[bool]
	StationName Opt[string]
	StationType Opt[string]
	MarketID    Opt[MarketID]
}

// Docked is a Docked line: the player docked at a station.
type Docked struct {
	Stamp
	System      Opt[string]        // StarSystem
	Address     Opt[SystemAddress] // SystemAddress
	StationName string
	StationType Opt[string]
	MarketID    Opt[MarketID]
	Taxi        Opt[bool]
	Multicrew   Opt[bool]
}

// Undocked is an Undocked line: the player left a station.
type Undocked struct {
	Stamp
	StationName Opt[string]
	MarketID    Opt[MarketID]
}

// SupercruiseEntered is a SupercruiseEntry line.
type SupercruiseEntered struct {
	Stamp
	System  Opt[string]        // StarSystem
	Address Opt[SystemAddress] // SystemAddress
}

// SupercruiseLeft is a SupercruiseExit line.
type SupercruiseLeft struct {
	Stamp
	System   Opt[string]        // StarSystem
	Address  Opt[SystemAddress] // SystemAddress
	Body     Opt[string]
	BodyType Opt[string]
}

// BodyApproached is an ApproachBody line: the player came near a planet.
type BodyApproached struct {
	Stamp
	System  Opt[string]        // StarSystem
	Address Opt[SystemAddress] // SystemAddress
	Body    string
}

// BodyLeft is a LeaveBody line: the player left a planet's vicinity.
type BodyLeft struct {
	Stamp
	System  Opt[string]        // StarSystem
	Address Opt[SystemAddress] // SystemAddress
	Body    Opt[string]
}

// TouchedDown is a Touchdown line: a ship or SRV landed.
type TouchedDown struct {
	Stamp
	Body             Opt[string]
	PlayerControlled Opt[bool]
	OnStation        Opt[bool]
	OnPlanet         Opt[bool]
}

// LiftedOff is a Liftoff line: a ship or SRV took off.
type LiftedOff struct {
	Stamp
	Body             Opt[string]
	PlayerControlled Opt[bool]
	OnStation        Opt[bool]
	OnPlanet         Opt[bool]
}

// Boarded is an Embark line: the player on foot boarded a ship, an SRV or a
// taxi.
type Boarded struct {
	Stamp
	SRV         Opt[bool]
	Taxi        Opt[bool]
	Multicrew   Opt[bool]
	OnStation   Opt[bool]
	OnPlanet    Opt[bool]
	System      Opt[string]        // StarSystem
	Address     Opt[SystemAddress] // SystemAddress
	Body        Opt[string]
	StationName Opt[string]
	StationType Opt[string]
	MarketID    Opt[MarketID]
}

// Disembarked is a Disembark line: the player left a ship, an SRV or a taxi
// on foot.
type Disembarked struct {
	Stamp
	SRV         Opt[bool]
	Taxi        Opt[bool]
	Multicrew   Opt[bool]
	OnStation   Opt[bool]
	OnPlanet    Opt[bool]
	System      Opt[string]        // StarSystem
	Address     Opt[SystemAddress] // SystemAddress
	Body        Opt[string]
	StationName Opt[string]
	StationType Opt[string]
	MarketID    Opt[MarketID]
}

// Died is a Died line. Only its time is kept: who killed the player is never
// read.
type Died struct{ Stamp }

// Resurrected is a Resurrect line. Only its time is kept.
type Resurrected struct{ Stamp }

// GameClosed is a Shutdown line: the game closed. Only its time is kept.
type GameClosed struct{ Stamp }

// PowerplaySeen is a Powerplay, PowerplayJoin or PowerplayMerits line: a line
// the game writes only for a commander pledged to a Power. Only its time is
// kept: the Power, the rank and the merits are never read.
type PowerplaySeen struct{ Stamp }

// PowerplayRankChanged is a PowerplayRank line: the player's Powerplay rank
// changed, so a rank reward may have been claimed since. Only its time is
// kept: the Power and the rank are never read.
type PowerplayRankChanged struct{ Stamp }

// LoginListsArrived is a Missions line, written at login: the last line of a
// login block, and the game's list of the player's missions. The line ends
// the login whatever its lists hold.
type LoginListsArrived struct {
	Stamp
	// Missions is the line's three lists. It is not given when the line
	// lacks one of them, or one of its missions has no id: the line then
	// still ends the login, and changes no mission.
	Missions Opt[MissionLists]
}

// ShipSeen is a Loadout line: the ship the player is in, as the game
// describes it at login, on boarding and after a change in the outfitting,
// with its figures and every module fitted. The line never gives the type's
// display name. The game writes none after an engineering roll.
//
// HullValue, ModulesValue, each module's Health and Value, and the
// ammunition counts are not read.
type ShipSeen struct {
	Stamp
	TypeCode  string      // Ship: the game's code of the ship's type, in lower case
	ShipID    ShipID      // ShipID
	ShipName  Opt[string] // ShipName: the ship's name; empty or one space when the player has not named it
	ShipIdent Opt[string] // ShipIdent: the ship's ident, the player's own or the one the game gave the ship

	// The ship's figures, as the game worked them out for this loadout.
	MaxJumpRange  Opt[float64] // MaxJumpRange: light years, with no cargo and fuel for one jump only
	UnladenMass   Opt[float64] // UnladenMass: tonnes
	CargoCapacity Opt[int]     // CargoCapacity: tonnes
	FuelMain      Opt[float64] // FuelCapacity.Main: tonnes
	FuelReserve   Opt[float64] // FuelCapacity.Reserve: tonnes

	// Modules is every slot the line lists, cosmetic ones among them, in
	// the line's order.
	Modules Opt[[]FittedModule]
}

// ShipSwitched is a ShipyardSwap or a ShipyardNew line: the player took
// another ship out of a shipyard, or bought a new one, and now flies it.
//
// A swap also says what became of the ship flown before: stored
// (StoreShipID) or sold (SellShipID), at the swap's market. A ShipyardNew
// line gives none of the four: its ShipyardBuy line, a ShipBought, says it.
type ShipSwitched struct {
	Stamp
	TypeCode string      // ShipType: the game's code of the ship's type
	TypeName Opt[string] // ShipType_Localised: the type's display name, left out when it equals the code
	ShipID   ShipID      // ShipID of a swap, NewShipID of a new ship

	StoreShipID  Opt[ShipID]   // StoreShipID: the ship flown before, put into storage
	StoreOldShip Opt[string]   // StoreOldShip: the code of its type
	SellShipID   Opt[ShipID]   // SellShipID: the ship flown before, sold
	MarketID     Opt[MarketID] // MarketID: the station of the shipyard
}

// ShipRenamed is a SetUserShipName line: the player named a ship, or set its
// ident.
type ShipRenamed struct {
	Stamp
	ShipID    ShipID      // ShipID
	ShipName  Opt[string] // UserShipName: the ship's name; empty when the player cleared it
	ShipIdent Opt[string] // UserShipId: the player's own ident for the ship
}

// CargoListed is a Cargo line: the game writes one whenever the cargo of the
// vessel the player is in changes, and lists the hold only at a load in a
// ship or an SRV and after a resurrection.
type CargoListed struct {
	Stamp
	// Vessel is the vessel whose hold the line describes, as the game writes
	// it: CargoVesselShip or CargoVesselSRV. Not given means the ship, as in
	// the lines of older versions.
	Vessel Opt[string]
	// Count is the tons in the hold, as the line gives it. Not read by any
	// rule.
	Count Opt[int]
	// Inventory is the hold's goods, in the line's order; given only when
	// the line lists them.
	Inventory Opt[[]CargoItem]
}
