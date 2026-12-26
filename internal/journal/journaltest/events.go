package journaltest

import (
	"slices"
	"strings"
	"time"
)

// The builders of the lines of sessions and location. Each follows the
// rules of the builders in lines.go: the game's key names in the game's
// order, a zero value means the made-up default, a bool is written as
// given, Omit leaves keys out, and the Unread keys come last. Each also
// writes a few keys of the game's own that the reader does not read.

// Made-up defaults of the lines of sessions and location. The system and
// station are well-known public ones; every id is made up.
const (
	DefaultShip          = "SideWinder"
	DefaultShipLocalised = "Sidewinder"
	DefaultShipID        = 1
	DefaultShipName      = "Made Up"
	DefaultShipIdent     = "TP-01"
	DefaultCredits       = 1000000
	DefaultSystem        = "Sol"
	DefaultSystemAddress = 10000000001
	DefaultBody          = "Earth"
	DefaultBodyType      = "Planet"
	DefaultBodyID        = 3 // the id of DefaultBody in its system
	DefaultStation       = "Abraham Lincoln"
	DefaultStationType   = "Orbis"
	DefaultMarketID      = 3000000001
	DefaultCarrier       = "X0X-00X"
	DefaultCarrierType   = "FleetCarrier"
	DefaultLegalState    = "Clean"
)

// LoadGame is the line the game writes when it has loaded the commander.
type LoadGame struct {
	At            time.Time
	FID           string // "" means DefaultFID
	Commander     string // "" means DefaultCommander
	Ship          string // "" means DefaultShip
	ShipLocalised string // "" means DefaultShipLocalised
	ShipID        uint64 // 0 means DefaultShipID
	ShipName      string // "" means DefaultShipName; Empty writes an empty name
	ShipIdent     string // "" means DefaultShipIdent; Empty writes an empty ident
	Credits       int64  // 0 means DefaultCredits
	Loan          int64
	StartLanded   bool // written only when true, as the game does
	Omit          []string
}

// Line returns the line.
func (l LoadGame) Line() string {
	fields := []KeyValue{
		{"FID", or(l.FID, DefaultFID)},
		{"Commander", or(l.Commander, DefaultCommander)},
		{"Horizons", true},
		{"Odyssey", true},
		{"Ship", or(l.Ship, DefaultShip)},
		{"Ship_Localised", or(l.ShipLocalised, DefaultShipLocalised)},
		{"ShipID", or(l.ShipID, DefaultShipID)},
		{"ShipName", orText(l.ShipName, DefaultShipName)},
		{"ShipIdent", orText(l.ShipIdent, DefaultShipIdent)},
		{"FuelLevel", 2.0},
		{"FuelCapacity", 2.0},
	}
	if l.StartLanded {
		fields = append(fields, KeyValue{"StartLanded", true})
	}
	fields = append(fields,
		KeyValue{"GameMode", "Solo"},
		KeyValue{"Credits", or(l.Credits, DefaultCredits)},
		KeyValue{"Loan", l.Loan},
		KeyValue{"language", "English/UK"},
		KeyValue{"gameversion", DefaultGameVersion},
		KeyValue{"build", "r000000/r0 "},
	)
	return build(l.At, "LoadGame", l.Omit, fields...)
}

// Location is the line the game writes at login and after a death: where
// the player is. The station's keys are written only when Docked is true,
// as the game does.
type Location struct {
	At            time.Time
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultBody
	BodyType      string // "" means DefaultBodyType
	Docked        bool
	StationName   string // "" means DefaultStation
	// StationNameLocalised is the station's display text, written after
	// StationName as given; nil writes no key, as the line of before.
	StationNameLocalised any
	StationType          string // "" means DefaultStationType
	MarketID             uint64 // 0 means DefaultMarketID
	// StationGovernment and StationGovernmentLocalised are the station's
	// government, its symbol and its display text, each written as given
	// after the station's faction; nil writes no key, as the line of before.
	StationGovernment          any
	StationGovernmentLocalised any
	OnFoot                     bool
	InSRV                      bool
	Taxi                       bool
	Multicrew                  bool
	Politics                   Politics // the zero value writes no key of the politics
	Omit                       []string
}

// Line returns the line.
func (l Location) Line() string {
	fields := []KeyValue{
		{"DistFromStarLS", 500.25},
		{"Docked", l.Docked},
	}
	if l.Docked {
		keys := stationKeys(l.StationName, l.StationType, l.MarketID, DefaultStation, DefaultStationType)
		keys = withGovernment(keys, l.StationGovernment, l.StationGovernmentLocalised)
		fields = append(fields, withStationText(keys, l.StationNameLocalised)...)
	}
	fields = append(fields,
		KeyValue{"Taxi", l.Taxi},
		KeyValue{"Multicrew", l.Multicrew},
		KeyValue{"StarSystem", or(l.StarSystem, DefaultSystem)},
		KeyValue{"SystemAddress", or(l.SystemAddress, DefaultSystemAddress)},
		KeyValue{"StarPos", []float64{0, 0, 0}},
	)
	fields = append(fields, l.Politics.systemKeys()...)
	fields = append(fields,
		KeyValue{"Body", or(l.Body, DefaultBody)},
		KeyValue{"BodyID", 3},
		KeyValue{"BodyType", or(l.BodyType, DefaultBodyType)},
	)
	fields = append(fields, l.Politics.powerplayKeys()...)
	fields = append(fields,
		KeyValue{"OnFoot", l.OnFoot},
		KeyValue{"InSRV", l.InSRV},
	)
	fields = append(fields, l.Politics.listKeys()...)
	return build(l.At, "Location", l.Omit, fields...)
}

// FSDJump is the line the game writes when the player's ship arrives in a
// system.
type FSDJump struct {
	At            time.Time
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultSystem, the main star
	BodyType      string // "" means Star
	Taxi          bool
	Multicrew     bool
	Politics      Politics // the zero value writes no key of the politics
	Omit          []string
}

// Line returns the line.
func (j FSDJump) Line() string {
	system := or(j.StarSystem, DefaultSystem)
	fields := []KeyValue{
		{"Taxi", j.Taxi},
		{"Multicrew", j.Multicrew},
		{"StarSystem", system},
		{"SystemAddress", or(j.SystemAddress, DefaultSystemAddress)},
		{"StarPos", []float64{0, 0, 0}},
	}
	fields = append(fields, j.Politics.systemKeys()...)
	fields = append(fields,
		KeyValue{"Body", or(j.Body, system)},
		KeyValue{"BodyID", 0},
		KeyValue{"BodyType", or(j.BodyType, "Star")},
	)
	fields = append(fields, j.Politics.powerplayKeys()...)
	fields = append(fields,
		KeyValue{"JumpDist", 8.25},
		KeyValue{"FuelUsed", 0.5},
		KeyValue{"FuelLevel", 1.5},
	)
	fields = append(fields, j.Politics.listKeys()...)
	return build(j.At, "FSDJump", j.Omit, fields...)
}

// CarrierJump is the line the game writes when the fleet carrier the player
// is on arrives in a system. The carrier's keys are written only when
// Docked is true, as the game does.
type CarrierJump struct {
	At            time.Time
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultBody
	BodyType      string // "" means DefaultBodyType
	Docked        bool
	StationName   string // "" means DefaultCarrier
	StationType   string // "" means DefaultCarrierType
	MarketID      uint64 // 0 means DefaultMarketID
	// StationGovernment and StationGovernmentLocalised are the carrier's
	// government, its symbol and its display text, each written as given
	// after the carrier's faction; nil writes no key, as the line of before.
	// Their keys are those of the journal's documentation and the
	// community's journal schemas: no real CarrierJump line had been seen
	// when they were added.
	StationGovernment          any
	StationGovernmentLocalised any
	Politics                   Politics // the zero value writes no key of the politics
	Omit                       []string
}

// Line returns the line.
func (j CarrierJump) Line() string {
	fields := []KeyValue{{"Docked", j.Docked}}
	if j.Docked {
		keys := stationKeys(j.StationName, j.StationType, j.MarketID, DefaultCarrier, DefaultCarrierType)
		fields = append(fields, withGovernment(keys, j.StationGovernment, j.StationGovernmentLocalised)...)
	}
	fields = append(fields,
		KeyValue{"Taxi", false},
		KeyValue{"Multicrew", false},
		KeyValue{"StarSystem", or(j.StarSystem, DefaultSystem)},
		KeyValue{"SystemAddress", or(j.SystemAddress, DefaultSystemAddress)},
		KeyValue{"StarPos", []float64{0, 0, 0}},
	)
	fields = append(fields, j.Politics.systemKeys()...)
	fields = append(fields,
		KeyValue{"Body", or(j.Body, DefaultBody)},
		KeyValue{"BodyID", 3},
		KeyValue{"BodyType", or(j.BodyType, DefaultBodyType)},
	)
	fields = append(fields, j.Politics.powerplayKeys()...)
	fields = append(fields, j.Politics.listKeys()...)
	return build(j.At, "CarrierJump", j.Omit, fields...)
}

// Docked is the line the game writes when the player docks at a station.
type Docked struct {
	At          time.Time
	StationName string // "" means DefaultStation
	// StationNameLocalised is the station's display text, written after
	// StationName as given; nil writes no key, as the line of before.
	StationNameLocalised any
	StationType          string // "" means DefaultStationType
	Taxi                 bool
	Multicrew            bool
	StarSystem           string // "" means DefaultSystem
	SystemAddress        uint64 // 0 means DefaultSystemAddress
	MarketID             uint64 // 0 means DefaultMarketID
	// StationGovernment and StationGovernmentLocalised are the station's
	// government, its symbol and its display text, each written as given
	// after MarketID; nil writes no key, as the line of before.
	StationGovernment          any
	StationGovernmentLocalised any
	Omit                       []string
}

// Line returns the line.
func (d Docked) Line() string {
	fields := withStationText([]KeyValue{{"StationName", or(d.StationName, DefaultStation)}}, d.StationNameLocalised)
	fields = append(fields,
		KeyValue{"StationType", or(d.StationType, DefaultStationType)},
		KeyValue{"Taxi", d.Taxi},
		KeyValue{"Multicrew", d.Multicrew},
		KeyValue{"StarSystem", or(d.StarSystem, DefaultSystem)},
		KeyValue{"SystemAddress", or(d.SystemAddress, DefaultSystemAddress)},
		KeyValue{"MarketID", or(d.MarketID, DefaultMarketID)},
	)
	fields = withGovernment(fields, d.StationGovernment, d.StationGovernmentLocalised)
	fields = append(fields,
		KeyValue{"StationServices", []string{"dock", "refuel"}},
		KeyValue{"DistFromStarLS", 500.25},
	)
	return build(d.At, "Docked", d.Omit, fields...)
}

// Undocked is the line the game writes when the player leaves a station.
type Undocked struct {
	At          time.Time
	StationName string // "" means DefaultStation
	// StationNameLocalised is the station's display text, written after
	// StationName as given; nil writes no key, as the line of before.
	StationNameLocalised any
	MarketID             uint64 // 0 means DefaultMarketID
	Omit                 []string
}

// Line returns the line.
func (u Undocked) Line() string {
	fields := withStationText([]KeyValue{{"StationName", or(u.StationName, DefaultStation)}}, u.StationNameLocalised)
	fields = append(fields,
		KeyValue{"StationType", DefaultStationType},
		KeyValue{"MarketID", or(u.MarketID, DefaultMarketID)},
		KeyValue{"Taxi", false},
		KeyValue{"Multicrew", false},
	)
	return build(u.At, "Undocked", u.Omit, fields...)
}

// SupercruiseEntry is the line the game writes when the player's ship
// enters supercruise.
type SupercruiseEntry struct {
	At            time.Time
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Omit          []string
}

// Line returns the line.
func (s SupercruiseEntry) Line() string {
	return build(s.At, "SupercruiseEntry", s.Omit,
		KeyValue{"Taxi", false},
		KeyValue{"Multicrew", false},
		KeyValue{"StarSystem", or(s.StarSystem, DefaultSystem)},
		KeyValue{"SystemAddress", or(s.SystemAddress, DefaultSystemAddress)},
	)
}

// SupercruiseExit is the line the game writes when the player's ship drops
// out of supercruise.
type SupercruiseExit struct {
	At            time.Time
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultBody
	BodyType      string // "" means DefaultBodyType
	Omit          []string
}

// Line returns the line.
func (s SupercruiseExit) Line() string {
	return build(s.At, "SupercruiseExit", s.Omit,
		KeyValue{"Taxi", false},
		KeyValue{"Multicrew", false},
		KeyValue{"StarSystem", or(s.StarSystem, DefaultSystem)},
		KeyValue{"SystemAddress", or(s.SystemAddress, DefaultSystemAddress)},
		KeyValue{"Body", or(s.Body, DefaultBody)},
		KeyValue{"BodyID", 3},
		KeyValue{"BodyType", or(s.BodyType, DefaultBodyType)},
	)
}

// ApproachBody is the line the game writes when the player comes near a
// planet.
type ApproachBody struct {
	At            time.Time
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultBody
	BodyID        any    // nil means DefaultBodyID; written as given, 0, the main star's id, among them
	Omit          []string
}

// Line returns the line.
func (a ApproachBody) Line() string {
	return build(a.At, "ApproachBody", a.Omit,
		bodyKeys(a.StarSystem, a.SystemAddress, a.Body, orAny(a.BodyID, DefaultBodyID))...)
}

// LeaveBody is the line the game writes when the player leaves a planet's
// vicinity.
type LeaveBody struct {
	At            time.Time
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultBody
	BodyID        any    // nil means DefaultBodyID; written as given, 0, the main star's id, among them
	Omit          []string
}

// Line returns the line.
func (l LeaveBody) Line() string {
	return build(l.At, "LeaveBody", l.Omit,
		bodyKeys(l.StarSystem, l.SystemAddress, l.Body, orAny(l.BodyID, DefaultBodyID))...)
}

// Touchdown is the line the game writes when a ship or SRV lands.
type Touchdown struct {
	At               time.Time
	PlayerControlled bool
	Body             string // "" means DefaultBody
	OnStation        bool
	OnPlanet         bool
	Omit             []string
}

// Line returns the line.
func (l Touchdown) Line() string {
	return build(l.At, "Touchdown", l.Omit, landingKeys(l.PlayerControlled, l.Body, l.OnStation, l.OnPlanet)...)
}

// Liftoff is the line the game writes when a ship or SRV takes off.
type Liftoff struct {
	At               time.Time
	PlayerControlled bool
	Body             string // "" means DefaultBody
	OnStation        bool
	OnPlanet         bool
	Omit             []string
}

// Line returns the line.
func (l Liftoff) Line() string {
	return build(l.At, "Liftoff", l.Omit, landingKeys(l.PlayerControlled, l.Body, l.OnStation, l.OnPlanet)...)
}

// Embark is the line the game writes when the player on foot boards a
// ship, an SRV or a taxi. The station's keys are written only when
// OnStation is true, as the game does.
type Embark struct {
	At            time.Time
	SRV           bool
	Taxi          bool
	Multicrew     bool
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultBody
	OnStation     bool
	OnPlanet      bool
	StationName   string // "" means DefaultStation
	StationType   string // "" means DefaultStationType
	MarketID      uint64 // 0 means DefaultMarketID
	Omit          []string
}

// Line returns the line.
func (e Embark) Line() string {
	return build(e.At, "Embark", e.Omit, boardingKeys(boarding(e))...)
}

// Disembark is the line the game writes when the player leaves a ship, an
// SRV or a taxi on foot. The station's keys are written only when
// OnStation is true, as the game does.
type Disembark struct {
	At            time.Time
	SRV           bool
	Taxi          bool
	Multicrew     bool
	StarSystem    string // "" means DefaultSystem
	SystemAddress uint64 // 0 means DefaultSystemAddress
	Body          string // "" means DefaultBody
	OnStation     bool
	OnPlanet      bool
	StationName   string // "" means DefaultStation
	StationType   string // "" means DefaultStationType
	MarketID      uint64 // 0 means DefaultMarketID
	Omit          []string
}

// Line returns the line.
func (d Disembark) Line() string {
	return build(d.At, "Disembark", d.Omit, boardingKeys(boarding(d))...)
}

// Died is the line the game writes when the player dies. It names who
// killed the player, which the reader never reads: the default killer is
// made up.
type Died struct {
	At   time.Time
	Omit []string
}

// Line returns the line.
func (d Died) Line() string {
	return build(d.At, "Died", d.Omit,
		KeyValue{"KillerName", "Made Up Killer"},
		KeyValue{"KillerShip", "viper"},
		KeyValue{"KillerRank", "Harmless"},
	)
}

// Resurrect is the line the game writes when the player is rebuilt after a
// death.
type Resurrect struct {
	At   time.Time
	Omit []string
}

// Line returns the line.
func (r Resurrect) Line() string {
	return build(r.At, "Resurrect", r.Omit,
		KeyValue{"Option", "rebuy"},
		KeyValue{"Cost", 0},
		KeyValue{"Bankrupt", false},
	)
}

// Shutdown is the line the game writes when it closes.
type Shutdown struct {
	At   time.Time
	Omit []string
}

// Line returns the line.
func (s Shutdown) Line() string {
	return build(s.At, "Shutdown", s.Omit)
}

// Missions is the line the game writes at login with the player's mission
// lists: the last line of a login block. A list given none is written empty.
type Missions struct {
	At       time.Time
	Active   []ListedMission
	Failed   []ListedMission
	Complete []ListedMission
	Omit     []string
}

// Line returns the line.
func (m Missions) Line() string {
	return build(m.At, "Missions", m.Omit,
		KeyValue{"Active", listedMissions(m.Active)},
		KeyValue{"Failed", listedMissions(m.Failed)},
		KeyValue{"Complete", listedMissions(m.Complete)},
	)
}

// Every returns, for each kind of line a builder writes, a function that
// writes the builder's default line without the keys omit names. A kind is
// keyed by its event name, or, for an event the game writes in more than one
// form, by the event name, a slash and the form, as in EveryEngineerList;
// EventOf gives the event name of a key. A test that must cover every
// builder ranges over it; a new builder gets an entry here.
func Every() map[string]func(omit ...string) string {
	return map[string]func(omit ...string) string{
		"Fileheader": func(omit ...string) string { return Fileheader{Omit: omit}.Line() },
		"Commander":  func(omit ...string) string { return Commander{Omit: omit}.Line() },
		"LoadGame":   func(omit ...string) string { return LoadGame{Omit: omit}.Line() },
		"Location": func(omit ...string) string {
			return Location{Docked: true, StationNameLocalised: EveryStationText, StationGovernment: EveryStationGovernment,
				StationGovernmentLocalised: EveryStationGovernmentText, Politics: everyPolitics(), Omit: omit}.Line()
		},
		"FSDJump": func(omit ...string) string { return FSDJump{Politics: everyPolitics(), Omit: omit}.Line() },
		"CarrierJump": func(omit ...string) string {
			return CarrierJump{Docked: true, StationGovernment: EveryCarrierGovernment,
				StationGovernmentLocalised: EveryCarrierGovernmentText, Politics: everyPolitics(), Omit: omit}.Line()
		},
		"Docked": func(omit ...string) string {
			return Docked{StationNameLocalised: EveryStationText, StationGovernment: EveryStationGovernment,
				StationGovernmentLocalised: EveryStationGovernmentText, Omit: omit}.Line()
		},
		"Undocked": func(omit ...string) string {
			return Undocked{StationNameLocalised: EveryStationText, Omit: omit}.Line()
		},
		"SupercruiseEntry": func(omit ...string) string { return SupercruiseEntry{Omit: omit}.Line() },
		"SupercruiseExit":  func(omit ...string) string { return SupercruiseExit{Omit: omit}.Line() },
		"ApproachBody":     func(omit ...string) string { return ApproachBody{Omit: omit}.Line() },
		"LeaveBody":        func(omit ...string) string { return LeaveBody{Omit: omit}.Line() },
		"Touchdown":        func(omit ...string) string { return Touchdown{Omit: omit}.Line() },
		"Liftoff":          func(omit ...string) string { return Liftoff{Omit: omit}.Line() },
		"Embark":           func(omit ...string) string { return Embark{OnStation: true, Omit: omit}.Line() },
		"Disembark":        func(omit ...string) string { return Disembark{OnStation: true, Omit: omit}.Line() },
		"Died":             func(omit ...string) string { return Died{Omit: omit}.Line() },
		"Resurrect":        func(omit ...string) string { return Resurrect{Omit: omit}.Line() },
		"Shutdown":         func(omit ...string) string { return Shutdown{Omit: omit}.Line() },
		"Missions":         func(omit ...string) string { return everyMissions(omit).Line() },
		"Loadout":          func(omit ...string) string { return Loadout{Omit: omit}.Line() },
		"ShipyardSwap":     func(omit ...string) string { return ShipyardSwap{Omit: omit}.Line() },
		"ShipyardNew":      func(omit ...string) string { return ShipyardNew{Omit: omit}.Line() },
		"SetUserShipName":  func(omit ...string) string { return SetUserShipName{Omit: omit}.Line() },
		"EngineerCraft":    func(omit ...string) string { return everyCraft(omit).Line() },
		"ModuleBuy":        func(omit ...string) string { return ModuleBuy{SellItem: DefaultModuleItem, Omit: omit}.Line() },
		"ModuleSell":       func(omit ...string) string { return ModuleSell{Omit: omit}.Line() },
		"ModuleSwap":       func(omit ...string) string { return ModuleSwap{Omit: omit}.Line() },
		"ModuleStore": func(omit ...string) string {
			return ModuleStore{Engineering: everyStored, ReplacementItem: DefaultModuleItem, Omit: omit}.Line()
		},
		"MassModuleStore": func(omit ...string) string { return MassModuleStore{Omit: omit}.Line() },
		"ModuleRetrieve": func(omit ...string) string {
			return ModuleRetrieve{Engineering: everyStored, SwapOutItem: DefaultModuleItem, Omit: omit}.Line()
		},

		"StoredShips":          func(omit ...string) string { return StoredShips{Omit: omit}.Line() },
		"StoredModules":        func(omit ...string) string { return StoredModules{Omit: omit}.Line() },
		EveryShipyardSwapSells: func(omit ...string) string { return ShipyardSwap{SellOld: true, Omit: omit}.Line() },
		"ShipyardBuy":          func(omit ...string) string { return ShipyardBuy{Omit: omit}.Line() },
		EveryShipyardBuySells:  func(omit ...string) string { return ShipyardBuy{SellOld: true, Omit: omit}.Line() },
		"ShipyardSell":         func(omit ...string) string { return ShipyardSell{Omit: omit}.Line() },
		"SellShipOnRebuy":      func(omit ...string) string { return SellShipOnRebuy{Omit: omit}.Line() },
		"ShipyardTransfer":     func(omit ...string) string { return ShipyardTransfer{Omit: omit}.Line() },
		"ShipRedeemed":         func(omit ...string) string { return ShipRedeemed{Omit: omit}.Line() },
		"ModuleSellRemote":     func(omit ...string) string { return ModuleSellRemote{StorageSlot: 4, Omit: omit}.Line() },
		"FetchRemoteModule":    func(omit ...string) string { return FetchRemoteModule{StorageSlot: 4, Omit: omit}.Line() },
		"ModuleBuyAndStore":    func(omit ...string) string { return ModuleBuyAndStore{Omit: omit}.Line() },

		"Materials":            func(omit ...string) string { return Materials{Omit: omit}.Line() },
		"MaterialCollected":    func(omit ...string) string { return MaterialCollected{Omit: omit}.Line() },
		"MaterialDiscarded":    func(omit ...string) string { return MaterialDiscarded{Omit: omit}.Line() },
		"MaterialTrade":        func(omit ...string) string { return MaterialTrade{Omit: omit}.Line() },
		"EngineerContribution": func(omit ...string) string { return EngineerContribution{Omit: omit}.Line() },
		"Synthesis":            func(omit ...string) string { return Synthesis{Omit: omit}.Line() },
		"TechnologyBroker":     func(omit ...string) string { return TechnologyBroker{Omit: omit}.Line() },
		"ScientificResearch":   func(omit ...string) string { return ScientificResearch{Omit: omit}.Line() },
		"MissionCompleted":     func(omit ...string) string { return MissionCompleted{Omit: omit}.Line() },
		"Cargo":                func(omit ...string) string { return Cargo{Omit: omit}.Line() },
		EveryEngineerList:      func(omit ...string) string { return EngineerProgress{Omit: omit}.Line() },
		EveryEngineerUpdate: func(omit ...string) string {
			return EngineerUpdate{Progress: "Unlocked", Rank: 4, RankProgress: 10, Omit: omit}.Line()
		},
		"Rank":      func(omit ...string) string { return Rank{Ranks: everyLadders, Omit: omit}.Line() },
		"Progress":  func(omit ...string) string { return Progress{Percent: everyLadders, Omit: omit}.Line() },
		"Promotion": func(omit ...string) string { return Promotion{Omit: omit}.Line() },

		"MissionAccepted":   func(omit ...string) string { return everyAcceptance(omit).Line() },
		"MissionFailed":     func(omit ...string) string { return MissionFailed{Omit: omit}.Line() },
		"MissionAbandoned":  func(omit ...string) string { return MissionAbandoned{Omit: omit}.Line() },
		"MissionRedirected": func(omit ...string) string { return MissionRedirected{Omit: omit}.Line() },
		"CargoDepot":        func(omit ...string) string { return CargoDepot{Omit: omit}.Line() },

		EveryBountyRewards: func(omit ...string) string { return Bounty{Rewards: everyBounty, Omit: omit}.Line() },
		EveryBountyFaction: func(omit ...string) string { return FactionBounty{Omit: omit}.Line() },
		"FactionKillBond":  func(omit ...string) string { return FactionKillBond{Omit: omit}.Line() },
		"CapShipBond":      func(omit ...string) string { return CapShipBond{Omit: omit}.Line() },
		EveryRedeemFactions: func(omit ...string) string {
			return RedeemVoucher{Factions: everyRedemption, BrokerPercentage: 25, Omit: omit}.Line()
		},
		EveryRedeemOneFaction: func(omit ...string) string { return RedeemVoucher{Omit: omit}.Line() },

		"Powerplay":       func(omit ...string) string { return Powerplay{Omit: omit}.Line() },
		"PowerplayJoin":   func(omit ...string) string { return PowerplayJoin{Omit: omit}.Line() },
		"PowerplayLeave":  func(omit ...string) string { return PowerplayLeave{Omit: omit}.Line() },
		"PowerplayDefect": func(omit ...string) string { return PowerplayDefect{Omit: omit}.Line() },
		"PowerplayMerits": func(omit ...string) string { return PowerplayMerits{Omit: omit}.Line() },
		"PowerplayRank":   func(omit ...string) string { return PowerplayRank{Omit: omit}.Line() },
		"Reputation":      func(omit ...string) string { return Reputation{Omit: omit}.Line() },

		"FSSSignalDiscovered": func(omit ...string) string { return everySignal(omit).Line() },

		// The crime and payment lines, each writing every key its line can
		// hold; the new form's CommitCrime writes none of the old form's
		// Faction, Fine and Bounty.
		EveryCommitCrimeFine: func(omit ...string) string {
			return CommitCrime{Fine: DefaultCrimeFine, VictimLocalised: DefaultCrimeVictim, Omit: omit}.Line()
		},
		EveryCommitCrimeBounty: func(omit ...string) string {
			return CommitCrime{CrimeType: "murder", Bounty: DefaultCrimeBounty, VictimLocalised: DefaultCrimeVictim, Omit: omit}.Line()
		},
		EveryCommitCrimeJurisdictions: func(omit ...string) string {
			return CommitCrime{VictimLocalised: DefaultCrimeVictim, Jurisdictions: everyEntries(
				Jurisdiction{Fine: 0, Bounty: DefaultCrimeBounty, Confirmed: false, Hostile: false},
				Jurisdiction{Fine: 0, Bounty: 500, Confirmed: false, Hostile: false},
			), Omit: omit}.Line()
		},
		"CrimeConfirm": func(omit ...string) string {
			return CrimeConfirm{Jurisdictions: everyEntries(
				Jurisdiction{ConfirmedBounty: DefaultCrimeBounty, ConfirmedFine: 0},
				Jurisdiction{ConfirmedBounty: 500, ConfirmedFine: 0},
			), Omit: omit}.Line()
		},
		"CrimeBountyPayoff": func(omit ...string) string {
			return CrimeBountyPayoff{Jurisdictions: everyEntries(
				Jurisdiction{CrimeTier: 1, Bounty: DefaultCrimeBounty, Fine: 0},
				Jurisdiction{CrimeTier: 1, Bounty: 500, Fine: 0},
			), Omit: omit}.Line()
		},
		"Surrender": func(omit ...string) string {
			return Surrender{Jurisdictions: everyEntries(Jurisdiction{}, Jurisdiction{}), Omit: omit}.Line()
		},
		"PayFines": func(omit ...string) string {
			return PayFines{Faction: DefaultCrimeFaction, FactionLocalised: DefaultCrimeFaction, BrokerPercentage: 25.0, Omit: omit}.Line()
		},
		"PayBounties": func(omit ...string) string {
			return PayBounties{AllFines: true, Faction: "$faction_" + DefaultCrimeFaction + ";", FactionLocalised: DefaultCrimeFaction,
				BrokerPercentage: 25.0, Omit: omit}.Line()
		},

		// The market trade lines, each with its display name, and the sale
		// with all three of its marks.
		"MarketBuy": func(omit ...string) string {
			return MarketBuy{TypeLocalised: DefaultCommodityLocalised, Omit: omit}.Line()
		},
		"MarketSell": func(omit ...string) string {
			return MarketSell{TypeLocalised: DefaultCommodityLocalised, BlackMarket: true, StolenGoods: true, IllegalGoods: true, Omit: omit}.Line()
		},

		// The exobiology lines, each with every key its default writes.
		"ScanOrganic":     func(omit ...string) string { return ScanOrganic{Omit: omit}.Line() },
		"SellOrganicData": func(omit ...string) string { return SellOrganicData{Omit: omit}.Line() },
		"SAASignalsFound": func(omit ...string) string { return SAASignalsFound{Omit: omit}.Line() },

		"Statistics": func(omit ...string) string { return Statistics{Omit: omit}.Line() },
	}
}

// everyPolitics is the politics the place lines of Every write: every key
// of the politics, each list with an entry, and each Power and faction made
// up.
func everyPolitics() Politics {
	return Politics{
		Allegiance:              "Independent",
		Government:              "$government_Democracy;",
		GovernmentLocalised:     "Democracy",
		Security:                "$SYSTEM_SECURITY_high;",
		SecurityLocalised:       "High Security",
		ControllingFaction:      "Made Up Faction",
		ControllingFactionState: "Boom",
		Powerplay: &SystemPowerplay{
			State:            "Fortified",
			ControllingPower: DefaultPower,
			Powers:           []string{DefaultPower, OtherPower},
			ControlProgress:  0.5,
			Reinforcement:    1200,
			Undermining:      300,
		},
		Factions: []Faction{
			{Name: "Made Up Faction", FactionState: "Boom", Influence: 0.6, MyReputation: 25.5,
				ActiveStates: []string{"Boom"}, PendingStates: []string{"Expansion"}, RecoveringStates: []string{"War"}},
			{Name: "Another Made Up Faction", Influence: 0.4, MyReputation: -10},
		},
		Conflicts: []Conflict{{
			Faction1: ConflictSide{Name: "Made Up Faction", Stake: "$MADE_UP_Stake;", StakeLocalised: "Made Up Port", WonDays: 1},
			Faction2: ConflictSide{Name: "Another Made Up Faction", WonDays: 2},
		}},
	}
}

// everyLadders are the values the rank lines of Every write: one for each
// ladder, each its own, so that a test that confuses two ladders fails.
var everyLadders = Ladders{Combat: 1, Trade: 2, Explore: 3, Soldier: 4, Exobiologist: 5, Empire: 6, Federation: 7, CQC: 8}

// formSeparator joins an event name and a form in a key of Every.
const formSeparator = "/"

// EventOf returns the event name of a key of Every: the key itself, or the
// part before the form.
func EventOf(key string) string {
	event, _, _ := strings.Cut(key, formSeparator)
	return event
}

// The module lines of Every write every key their builder can write, the
// optional ones among them.
var everyStored = StoredEngineering{Blueprint: DefaultBlueprint, Level: 4, Quality: 0.5}

// everyCraft is the roll Every writes: one that applied an experimental
// effect, with the blueprint's id.
func everyCraft(omit []string) EngineerCraft {
	return EngineerCraft{
		Engineering: Engineering{
			BlueprintID:                 FSDLongRangeGrade5,
			Quality:                     0.2,
			ExperimentalEffect:          "special_fsd_heavy",
			ExperimentalEffectLocalised: "Mass Manager",
			Modifiers: append(slices.Clone(DefaultModifiers),
				Modifier{Label: "WeaponMode", ValueStr: "$MADE_UP_Mode;", ValueStrLocalised: "Made Up Mode"}),
		},
		ApplyExperimentalEffect: "special_fsd_heavy",
		Omit:                    omit,
	}
}

// EveryStationText is the made-up display text of the station's name that
// the Location, Docked and Undocked lines of Every write.
const EveryStationText = "Made Up Station Text"

// The government the Location and Docked lines of Every write for their
// station, and the CarrierJump line for its carrier: the game's symbols, with
// made-up display texts beside them, which show no real station's government.
const (
	EveryStationGovernment     = "$government_Corporate;"
	EveryStationGovernmentText = "Made Up Corporate"
	EveryCarrierGovernment     = "$government_Carrier;"
	EveryCarrierGovernmentText = "Made Up Carrier"
)

// withGovernment returns the keys of a station with its StationGovernment and
// StationGovernment_Localised after them, each written when given: nil
// writes no key.
func withGovernment(keys []KeyValue, symbol, text any) []KeyValue {
	if symbol != nil {
		keys = append(keys, KeyValue{"StationGovernment", symbol})
	}
	if text != nil {
		keys = append(keys, KeyValue{"StationGovernment_Localised", text})
	}
	return keys
}

// withStationText returns the keys of a station, whose first is its
// StationName, with StationName_Localised after it when text is given: nil
// writes no key.
func withStationText(keys []KeyValue, text any) []KeyValue {
	if text == nil {
		return keys
	}
	return append([]KeyValue{keys[0], {"StationName_Localised", text}}, keys[1:]...)
}

// stationKeys are the keys of the station a Location or CarrierJump line
// names when the player is docked.
func stationKeys(name, kind string, market uint64, defName, defKind string) []KeyValue {
	return []KeyValue{
		{"StationName", or(name, defName)},
		{"StationType", or(kind, defKind)},
		{"MarketID", or(market, DefaultMarketID)},
		{"StationFaction", map[string]any{"Name": "Made Up Faction"}},
	}
}

// bodyKeys are the keys of an ApproachBody or LeaveBody line. The body id is
// written as it is given.
func bodyKeys(system string, address uint64, body string, bodyID any) []KeyValue {
	return []KeyValue{
		{"StarSystem", or(system, DefaultSystem)},
		{"SystemAddress", or(address, DefaultSystemAddress)},
		{"Body", or(body, DefaultBody)},
		{"BodyID", bodyID},
	}
}

// landingKeys are the keys of a Touchdown or Liftoff line.
func landingKeys(playerControlled bool, body string, onStation, onPlanet bool) []KeyValue {
	return []KeyValue{
		{"PlayerControlled", playerControlled},
		{"Taxi", false},
		{"Multicrew", false},
		{"StarSystem", DefaultSystem},
		{"SystemAddress", DefaultSystemAddress},
		{"Body", or(body, DefaultBody)},
		{"BodyID", 3},
		{"OnStation", onStation},
		{"OnPlanet", onPlanet},
		{"Latitude", 1.5},
		{"Longitude", -2.5},
	}
}

// boarding is the values of an Embark or Disembark line, which have the
// same keys.
type boarding struct {
	At            time.Time
	SRV           bool
	Taxi          bool
	Multicrew     bool
	StarSystem    string
	SystemAddress uint64
	Body          string
	OnStation     bool
	OnPlanet      bool
	StationName   string
	StationType   string
	MarketID      uint64
	Omit          []string
}

// boardingKeys are the keys of an Embark or Disembark line.
func boardingKeys(b boarding) []KeyValue {
	fields := []KeyValue{
		{"SRV", b.SRV},
		{"Taxi", b.Taxi},
		{"Multicrew", b.Multicrew},
		{"ID", 1},
		{"StarSystem", or(b.StarSystem, DefaultSystem)},
		{"SystemAddress", or(b.SystemAddress, DefaultSystemAddress)},
		{"Body", or(b.Body, DefaultBody)},
		{"BodyID", 3},
		{"OnStation", b.OnStation},
		{"OnPlanet", b.OnPlanet},
	}
	if b.OnStation {
		fields = append(fields,
			KeyValue{"StationName", or(b.StationName, DefaultStation)},
			KeyValue{"StationType", or(b.StationType, DefaultStationType)},
			KeyValue{"MarketID", or(b.MarketID, DefaultMarketID)},
		)
	}
	return fields
}
