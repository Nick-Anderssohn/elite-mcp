package commander

import "slices"

// The signals of the system the player is in, contracts 1 and 2 of the plan
// of cycle 32: the event of an FSSSignalDiscovered line, the closed list of
// the signal types the server knows, and the rule that says for which types
// a signal's name is read.
//
// A carrier's name is another player's choice, so it is never read: a name
// is read only for a type the server knows not to be a carrier's, a type on
// the closed list that is neither FleetCarrier nor SquadronCarrier. A line
// whose type the list lacks, or that has no type, gives no name either.
// journal asks SignalNameRead and holds no list of its own.

// SignalDiscovered is an FSSSignalDiscovered line: the game listed one signal
// of a system. It requires its time alone; every other part is given only
// when the line gives it, and a key whose value is not of its type is not
// given. A text that is empty or only spaces is not given.
type SignalDiscovered struct {
	Stamp
	Address Opt[SystemAddress] // SystemAddress: the system the signal is of
	Type    Opt[string]        // SignalType: the game's word, as written
	// Name is SignalName_Localised, the game's English text, or SignalName
	// when the line has no such text. It is never given for a type that
	// SignalNameRead refuses: a carrier's, one the list lacks, or none.
	Name        Opt[string]
	USSType     Opt[string]  // USSType_Localised, or USSType: the kind of signal source
	ThreatLevel Opt[int]     // ThreatLevel
	SecondsLeft Opt[float64] // TimeRemaining: the seconds the signal source has left
	// SpawningState is SpawningState_Localised, or SpawningState.
	SpawningState Opt[string]
	// SpawningFaction is SpawningFaction_Localised, or SpawningFaction.
	SpawningFaction Opt[string]
	SpawningPower   Opt[string] // SpawningPower, as written
	OpposingPower   Opt[string] // OpposingPower, as written
}

// The two signal types of a carrier, whose names are another player's.
const (
	signalFleetCarrier    = "FleetCarrier"
	signalSquadronCarrier = "SquadronCarrier"
)

// AllSignalTypes returns the closed list of the signal types the server
// knows, the 18 words the game was seen to write as a signal's SignalType, in
// the order an answer shows them: the stations, the other places, the
// beacons, the sites, the signal sources, and last the two carrier types,
// FleetCarrier and SquadronCarrier. Each call returns a new slice.
//
// When the game writes a word the list lacks, adding it here is the whole
// fix: its name is then read, and the symbol check passes.
func AllSignalTypes() []string {
	return []string{
		"StationCoriolis", "StationONeilCylinder", "StationONeilOrbis", "StationBernalSphere",
		"StationDodec", "StationAsteroid", "StationMegaShip", "Outpost", "Megaship", "Installation",
		"NavBeacon", "TouristBeacon", "ResourceExtraction", "Combat", "Generic", "USS",
		signalFleetCarrier, signalSquadronCarrier,
	}
}

// SignalTypeListed says whether a word is one of AllSignalTypes, compared as
// written, case and all.
func SignalTypeListed(word string) bool {
	return slices.Contains(AllSignalTypes(), word)
}

// IsCarrierSignalType says whether a word is one of the two carrier types of
// AllSignalTypes, compared as written.
func IsCarrierSignalType(word string) bool {
	return word == signalFleetCarrier || word == signalSquadronCarrier
}

// SignalNameRead says whether the name of a signal of this type may be read:
// only when the type is on AllSignalTypes and is not a carrier's. It is the
// one rule that keeps a carrier's name, another player's, out of the server.
func SignalNameRead(signalType string) bool {
	return SignalTypeListed(signalType) && !IsCarrierSignalType(signalType)
}
