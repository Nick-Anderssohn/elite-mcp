package journaltest

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// TestSignalBuilderWritesWhatItIsGiven checks that the signal builder writes
// its defaults, each field it is given under the game's key, a number of any
// type as given, an empty text for Empty, and no key for a text left "" or a
// number left nil; and that the made-up carrier names are four and distinct.
func TestSignalBuilderWritesWhatItIsGiven(t *testing.T) {
	for name, c := range map[string]struct {
		line    string
		want    map[string]any
		without []string
	}{
		"defaults": {FSSSignalDiscovered{}.Line(),
			map[string]any{"SystemAddress": float64(DefaultSystemAddress), "SignalName": DefaultSignalName, "SignalType": DefaultSignalType},
			[]string{"SignalName_Localised", "IsStation", "USSType", "USSType_Localised", "SpawningState", "SpawningState_Localised",
				"SpawningFaction", "SpawningFaction_Localised", "SpawningPower", "OpposingPower", "ThreatLevel", "TimeRemaining"}},
		"a_carrier": {FSSSignalDiscovered{SignalType: FleetCarrierSignal, SignalName: MadeUpFleetCarrier, IsStation: true}.Line(),
			map[string]any{"SignalType": FleetCarrierSignal, "SignalName": MadeUpFleetCarrier, "IsStation": true}, nil},
		"a_signal_source": {everySignal(nil).Line(),
			map[string]any{"SignalType": "USS", "USSType_Localised": "High grade emissions", "SpawningPower": DefaultPower,
				"OpposingPower": OtherPower, "ThreatLevel": 2.0, "TimeRemaining": 1234.5, "IsStation": true}, nil},
		"wrong_types": {FSSSignalDiscovered{SystemAddress: "1", ThreatLevel: 0, TimeRemaining: []int{1}, IsStation: false}.Line(),
			map[string]any{"SystemAddress": "1", "ThreatLevel": 0.0, "TimeRemaining": []any{1.0}, "IsStation": false}, nil},
		"empty_texts": {FSSSignalDiscovered{SignalName: Empty, SignalType: Empty, SpawningState: Empty}.Line(),
			map[string]any{"SignalName": "", "SignalType": "", "SpawningState": ""}, nil},
	} {
		got := decodeLine(t, c.line)
		for k, want := range c.want {
			if g, _ := json.Marshal(got[k]); string(g) != mustJSON(t, want) {
				t.Errorf("%s: %s = %s, want %s", name, k, g, mustJSON(t, want))
			}
		}
		for _, k := range c.without {
			if _, ok := got[k]; ok {
				t.Errorf("%s: the line has %s, want none", name, k)
			}
		}
	}

	names := MadeUpCarrierNames()
	slices.Sort(names)
	if len(slices.Compact(names)) != 4 {
		t.Errorf("the made-up carrier names are not four distinct names: %v", MadeUpCarrierNames())
	}
	for _, n := range MadeUpCarrierNames() {
		if !strings.Contains(n, "MADE UP") {
			t.Errorf("the carrier name %q does not say it is made up", n)
		}
	}
}
