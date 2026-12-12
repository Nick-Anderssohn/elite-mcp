package journaltest

import "time"

// The builder of the FSSSignalDiscovered line, which the game writes for one
// signal of a system: a station, a carrier, a site, a beacon or an
// unidentified signal source. It follows the rules of the builders in
// lines.go and of the Powerplay builders: a number field of type any is
// written as given, so that a test can write a value of a type the game never
// writes, and the type takes any word. Every default is made up.
//
// The game writes the name of a carrier as its owner named it. A test that
// writes a carrier's line names it with one of the made-up carrier names
// below, never a real one.

// The defaults of the signal line, and the made-up names of carriers.
const (
	// DefaultSignalType is the type a signal line has when none is given.
	DefaultSignalType = "Outpost"
	// DefaultSignalName is the name a signal line has when none is given.
	DefaultSignalName = "Made Up Outpost"

	// MadeUpFleetCarrier, OtherMadeUpFleetCarrier and ThirdMadeUpFleetCarrier
	// are made-up names of fleet carriers, and MadeUpSquadronCarrier of a
	// squadron carrier, written as the game writes a carrier's name: its
	// owner's name and its call sign. None is a real carrier's.
	MadeUpFleetCarrier      = "MADE UP CARRIER ONE XXX-001"
	OtherMadeUpFleetCarrier = "MADE UP CARRIER TWO XXX-002"
	ThirdMadeUpFleetCarrier = "MADE UP CARRIER THREE XXX-003"
	MadeUpSquadronCarrier   = "MADE UP SQUADRON CARRIER XXX-004"

	// FleetCarrierSignal and SquadronCarrierSignal are the game's two types
	// of a carrier's signal. This package imports no project package, so it
	// writes the words itself.
	FleetCarrierSignal    = "FleetCarrier"
	SquadronCarrierSignal = "SquadronCarrier"
)

// MadeUpCarrierNames returns every made-up carrier name of this package, for
// a test that checks a folder names no other. Each call returns a new slice.
func MadeUpCarrierNames() []string {
	return []string{MadeUpFleetCarrier, OtherMadeUpFleetCarrier, ThirdMadeUpFleetCarrier, MadeUpSquadronCarrier}
}

// FSSSignalDiscovered is the line the game writes for one signal of a
// system. A text field left "" is not written, but the name and the type,
// which have defaults; each takes Empty, which writes an empty text.
type FSSSignalDiscovered struct {
	At                       time.Time
	SystemAddress            any    // nil means DefaultSystemAddress
	SignalName               string // "" means DefaultSignalName; Empty writes an empty text
	SignalNameLocalised      string // the game's English text of a symbol name; Empty writes an empty text
	SignalType               string // "" means DefaultSignalType; Empty writes an empty text
	IsStation                any    // nil leaves the key out; the game writes only true
	USSType                  string // the kind of signal source, a symbol; Empty writes an empty text
	USSTypeLocalised         string // Empty writes an empty text
	SpawningState            string // Empty writes an empty text
	SpawningStateLocalised   string // Empty writes an empty text
	SpawningFaction          string // Empty writes an empty text
	SpawningFactionLocalised string // Empty writes an empty text
	SpawningPower            string // Empty writes an empty text
	OpposingPower            string // Empty writes an empty text
	ThreatLevel              any    // nil leaves the key out
	TimeRemaining            any    // seconds; nil leaves the key out
	Omit                     []string
}

// Line returns the line.
func (s FSSSignalDiscovered) Line() string {
	fields := []KeyValue{
		{"SystemAddress", orAny(s.SystemAddress, DefaultSystemAddress)},
		{"SignalName", orText(s.SignalName, DefaultSignalName)},
	}
	fields = appendText(fields, "SignalName_Localised", s.SignalNameLocalised)
	fields = append(fields, KeyValue{"SignalType", orText(s.SignalType, DefaultSignalType)})
	if s.IsStation != nil {
		fields = append(fields, KeyValue{"IsStation", s.IsStation})
	}
	for _, kv := range []struct{ key, value string }{
		{"USSType", s.USSType},
		{"USSType_Localised", s.USSTypeLocalised},
		{"SpawningState", s.SpawningState},
		{"SpawningState_Localised", s.SpawningStateLocalised},
		{"SpawningFaction", s.SpawningFaction},
		{"SpawningFaction_Localised", s.SpawningFactionLocalised},
		{"SpawningPower", s.SpawningPower},
		{"OpposingPower", s.OpposingPower},
	} {
		fields = appendText(fields, kv.key, kv.value)
	}
	if s.ThreatLevel != nil {
		fields = append(fields, KeyValue{"ThreatLevel", s.ThreatLevel})
	}
	if s.TimeRemaining != nil {
		fields = append(fields, KeyValue{"TimeRemaining", s.TimeRemaining})
	}
	return build(s.At, "FSSSignalDiscovered", s.Omit, fields...)
}

// everySignal is the signal line Every writes: an unidentified signal source
// with every key the reader reads, both a faction and Powers, which the game
// never writes together, and IsStation, which it does not read. Every name
// is made up.
func everySignal(omit []string) FSSSignalDiscovered {
	return FSSSignalDiscovered{
		SignalName:               "$USS_HighGradeEmissions;",
		SignalNameLocalised:      "Unidentified signal source",
		SignalType:               "USS",
		IsStation:                true,
		USSType:                  "$USS_Type_ValuableSalvage;",
		USSTypeLocalised:         "High grade emissions",
		SpawningState:            "$FactionState_Boom_desc;",
		SpawningStateLocalised:   "A made up sentence about the state.",
		SpawningFaction:          "Made Up Faction",
		SpawningFactionLocalised: "Made Up Faction",
		SpawningPower:            DefaultPower,
		OpposingPower:            OtherPower,
		ThreatLevel:              2,
		TimeRemaining:            1234.5,
		Omit:                     omit,
	}
}
