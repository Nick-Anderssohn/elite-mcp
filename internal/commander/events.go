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
	// BodyID is the game's id of a body within its star system: 0 is the
	// system's main star. A body is its system's address and its body id.
	BodyID uint64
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
	StationText Opt[string] // StationName_Localised: the station's display text, beside its name
	StationType Opt[string]
	MarketID    Opt[MarketID]
	// StationGovernment is the station's government: its
	// StationGovernment_Localised text, or its StationGovernment symbol when
	// the line has no such text, read apart from the rest of the line.
	StationGovernment Opt[string]
	OnFoot            Opt[bool]
	InSRV             Opt[bool]
	Taxi              Opt[bool]
	Multicrew         Opt[bool]
	Politics          Politics // the system's politics, read apart from the place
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
	Politics  Politics // the system's politics, read apart from the place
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
	// StationGovernment is the station's government: its
	// StationGovernment_Localised text, or its StationGovernment symbol when
	// the line has no such text, read apart from the rest of the line.
	StationGovernment Opt[string]
	Politics          Politics // the system's politics, read apart from the place
}

// Docked is a Docked line: the player docked at a station.
type Docked struct {
	Stamp
	System      Opt[string]        // StarSystem
	Address     Opt[SystemAddress] // SystemAddress
	StationName string
	StationText Opt[string] // StationName_Localised: the station's display text, beside its name
	StationType Opt[string]
	MarketID    Opt[MarketID]
	// StationGovernment is the station's government: its
	// StationGovernment_Localised text, or its StationGovernment symbol when
	// the line has no such text, read apart from the rest of the line.
	StationGovernment Opt[string]
	Taxi              Opt[bool]
	Multicrew         Opt[bool]
}

// Undocked is an Undocked line: the player left a station.
type Undocked struct {
	Stamp
	StationName Opt[string]
	StationText Opt[string] // StationName_Localised: the station's display text, beside its name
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
	BodyID  Opt[BodyID] // BodyID: the body's id, which names it with Address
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

// The Powerplay lines. Each requires its time alone: a key the line lacks,
// or whose value is not of its type, is not given, and never drops the line.
// A Power is named as the line writes it.

// PledgeListed is a Powerplay line: the game writes it for a commander
// pledged to a Power, at many logins and at other times, with the Power, the
// Powerplay rank, the merits and how long the commander has been pledged.
type PledgeListed struct {
	Stamp
	Power          Opt[string] // Power
	Rank           Opt[int]    // Rank
	Merits         Opt[int64]  // Merits: the total merits
	SecondsPledged Opt[int64]  // TimePledged: seconds
}

// PledgeJoined is a PowerplayJoin line: the player pledged to a Power.
type PledgeJoined struct {
	Stamp
	Power Opt[string] // Power
}

// PledgeLeft is a PowerplayLeave line: the player left their Power.
type PledgeLeft struct {
	Stamp
	Power Opt[string] // Power
}

// PledgeDefected is a PowerplayDefect line: the player left one Power for
// another.
type PledgeDefected struct {
	Stamp
	FromPower Opt[string] // FromPower: the Power left
	ToPower   Opt[string] // ToPower: the Power joined
}

// MeritsGained is a PowerplayMerits line: a pledged player earned merits.
type MeritsGained struct {
	Stamp
	Power  Opt[string] // Power
	Gained Opt[int64]  // MeritsGained
	Total  Opt[int64]  // TotalMerits: the total after the gain
}

// PowerplayRankChanged is a PowerplayRank line: the player's Powerplay rank
// changed, so a rank reward may have been claimed since.
type PowerplayRankChanged struct {
	Stamp
	Power Opt[string] // Power
	Rank  Opt[int]    // Rank: the new rank
}

// ReputationListed is a Reputation line, written at every login: the
// player's reputation with each superpower, a number the game writes from
// -100 to 100. It requires its time alone, as the Powerplay lines do.
type ReputationListed struct {
	Stamp
	Empire      Opt[float64] // Empire
	Federation  Opt[float64] // Federation
	Alliance    Opt[float64] // Alliance
	Independent Opt[float64] // Independent
}

// The bounds of the lists of a system's politics. A place line whose list is
// longer than its bound has that part unreadable. No line the game has been
// seen to write comes near them.
const (
	// MaxFactions is the most factions of a system.
	MaxFactions = 12
	// MaxFactionStates is the most states in each of a faction's three
	// lists: active, pending and recovering.
	MaxFactionStates = 8
	// MaxPowers is the most Powers of a system, and the most entries of its
	// conflict progress.
	MaxPowers = 16
	// MaxConflicts is the most conflicts of a system.
	MaxConflicts = 8
)

// Part says what a place line gave of one part of a system's politics: the
// Powerplay part, the factions or the conflicts.
type Part int

const (
	// PartAbsent is a part the line lacks the key of: PowerplayState,
	// Factions or Conflicts. It is the zero value, so a place event built
	// with no politics is the event of a line with none of their keys.
	PartAbsent Part = iota
	// PartGiven is a part the line holds, and that was read.
	PartGiven
	// PartUnreadable is a part the line holds in a form that could not be
	// read: a key of the part of the wrong type, a faction or a side of a
	// conflict with no name, or a list longer than its bound. It holds
	// nothing.
	PartUnreadable
)

// String returns the part's state in words, for a test's message.
func (p Part) String() string {
	switch p {
	case PartAbsent:
		return "absent"
	case PartGiven:
		return "given"
	case PartUnreadable:
		return "unreadable"
	}
	return "unknown part state"
}

// Politics is what a place line (Location, FSDJump or CarrierJump) says of
// the politics of the system it names, read apart from the place: no
// problem of the politics changes the place or drops the line. Its zero
// value is the politics of a line with none of their keys.
//
// A text that is empty or only spaces is not given. A name, of a faction, of
// a side of a conflict or of a Power, is kept as the line writes it. Every
// number is the one the line holds, of any size and sign.
type Politics struct {
	Allegiance         Opt[string] // SystemAllegiance
	Government         Opt[string] // SystemGovernment_Localised, or SystemGovernment when the line has no such text
	Security           Opt[string] // SystemSecurity_Localised, or SystemSecurity when the line has no such text
	ControllingFaction Opt[string] // SystemFaction.Name

	// PowerplayPart says whether the line gave the Powerplay part; Powerplay
	// holds it only when it did.
	PowerplayPart Part
	Powerplay     SystemPowerplay

	// FactionsPart says whether the line gave the factions; Factions holds
	// them, in the line's order, only when it did.
	FactionsPart Part
	Factions     []Faction

	// ConflictsPart says whether the line gave the conflicts; Conflicts holds
	// them, in the line's order, only when it did.
	ConflictsPart Part
	Conflicts     []Conflict
}

// SystemPowerplay is the Powerplay part of a place line.
type SystemPowerplay struct {
	State            Opt[string]     // PowerplayState, the game's word
	ControllingPower Opt[string]     // ControllingPower
	Powers           []string        // Powers, in the line's order; none when the line gives none
	ControlProgress  Opt[float64]    // PowerplayStateControlProgress
	Reinforcement    Opt[int64]      // PowerplayStateReinforcement
	Undermining      Opt[int64]      // PowerplayStateUndermining
	ConflictProgress []PowerProgress // PowerplayConflictProgress, in the line's order
}

// PowerProgress is one entry of a system's conflict progress: a Power and
// its progress toward taking the system.
type PowerProgress struct {
	Power    string       // Power; an entry without one makes the part unreadable
	Progress Opt[float64] // ConflictProgress
}

// Faction is one entry of a place line's Factions. Its SquadronFaction,
// HomeSystem and HappiestSystem are never read.
type Faction struct {
	Name       string       // Name; a faction without one makes the part unreadable
	State      Opt[string]  // FactionState
	Government Opt[string]  // Government
	Influence  Opt[float64] // Influence: a fraction of 1
	Allegiance Opt[string]  // Allegiance
	Happiness  Opt[string]  // Happiness_Localised: the game's own text
	Reputation Opt[float64] // MyReputation: the player's reputation with the faction

	// The State of each entry of ActiveStates, PendingStates and
	// RecoveringStates, in the line's order. An entry with no state, or an
	// empty one, is left out.
	ActiveStates     []string
	PendingStates    []string
	RecoveringStates []string
}

// Conflict is one entry of a place line's Conflicts: a war, a civil war or an
// election between two factions.
type Conflict struct {
	WarType  Opt[string] // WarType
	Status   Opt[string] // Status
	Faction1 ConflictSide
	Faction2 ConflictSide
}

// ConflictSide is one side of a conflict.
type ConflictSide struct {
	Name      string      // Name; a side without one makes the part unreadable
	Stake     Opt[string] // Stake: the asset at stake
	StakeText Opt[string] // Stake_Localised: the stake's display text, beside it
	WonDays   Opt[int]    // WonDays
}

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
// HullValue, ModulesValue, HullHealth, and each module's Health and Value
// are not read.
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
	// Rebuy is the ship's rebuy cost in credits, as the game wrote it with
	// this loadout: a whole number not below 0, 0 among them; not given when
	// the line holds no such number.
	Rebuy Opt[int64]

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
