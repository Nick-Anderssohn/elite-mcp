package commander

import (
	"reflect"
	"strings"
	"testing"
)

// The tests of the signals of the system the player is in. Every name is
// made up.

// TestSignalTypes checks the closed list of signal types: the 18 words the
// game was seen to write, in the order an answer shows them, the last two a
// carrier's, each compared as written; and that a name is read only for a
// listed type that is not a carrier's.
func TestSignalTypes(t *testing.T) {
	want := []string{
		"StationCoriolis", "StationONeilCylinder", "StationONeilOrbis", "StationBernalSphere",
		"StationDodec", "StationAsteroid", "StationMegaShip", "Outpost", "Megaship", "Installation",
		"NavBeacon", "TouristBeacon", "ResourceExtraction", "Combat", "Generic", "USS",
		"FleetCarrier", "SquadronCarrier",
	}
	got := AllSignalTypes()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AllSignalTypes() = %v, want %v", got, want)
	}
	got[0] = "changed"
	if AllSignalTypes()[0] != want[0] {
		t.Error("AllSignalTypes shares its slice with its callers")
	}

	carriers := 0
	for _, word := range want {
		if !SignalTypeListed(word) {
			t.Errorf("SignalTypeListed(%q) = false, want true", word)
		}
		carrier := IsCarrierSignalType(word)
		if carrier {
			carriers++
		}
		if SignalNameRead(word) == carrier {
			t.Errorf("SignalNameRead(%q) = %v for a word whose carrier is %v", word, SignalNameRead(word), carrier)
		}
	}
	if carriers != 2 || !IsCarrierSignalType(want[16]) || !IsCarrierSignalType(want[17]) {
		t.Errorf("the carrier types are %d, want the last two of the list", carriers)
	}

	// A word is on the list only as written, case and all: another case, a
	// space, an empty word and a word the list lacks are not, and no name is
	// read for any of them.
	for _, word := range []string{
		"", " ", "uss", "USS ", " USS", "fleetcarrier", "FLEETCARRIER", "Fleet Carrier", "squadroncarrier",
		"Titan", "MadeUpType", strings.ToLower(want[0]),
	} {
		if SignalTypeListed(word) || SignalNameRead(word) {
			t.Errorf("%q: listed %v, name read %v, want neither", word, SignalTypeListed(word), SignalNameRead(word))
		}
		if IsCarrierSignalType(word) {
			t.Errorf("IsCarrierSignalType(%q) = true, want false", word)
		}
	}
}
