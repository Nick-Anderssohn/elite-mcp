package journal

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// signalAt is the time of every signal line these tests write, and
// signalStamp its stamp.
var (
	signalAt    = clock(2026, 12, 1, 18, 0)
	signalStamp = commander.Stamp{At: signalAt}
)

// signalLine returns a raw FSSSignalDiscovered line at signalAt with the
// keys given, written as JSON after the event's name.
func signalLine(keys string) string {
	line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"FSSSignalDiscovered"`
	if keys != "" {
		line += ", " + keys
	}
	return line + " }"
}

// decodeSignalLine decodes a line that must give one SignalDiscovered.
func decodeSignalLine(t *testing.T, line string) commander.SignalDiscovered {
	t.Helper()
	got, ok := decodeOne(t, line).(commander.SignalDiscovered)
	if !ok {
		t.Fatalf("%s did not give a SignalDiscovered", line)
	}
	return got
}

// TestDecodeSignals checks that an FSSSignalDiscovered line decodes to its
// event with each key it holds, each read apart: a line with its time alone
// decodes, a key of the wrong type is not given, an empty text is not given,
// and a line with no time is dropped.
func TestDecodeSignals(t *testing.T) {
	str := commander.Some[string]
	sol := commander.Some(commander.SystemAddress(journaltest.DefaultSystemAddress))

	for _, tc := range []struct {
		name string
		line string
		want commander.SignalDiscovered
	}{
		{"a_station", journaltest.FSSSignalDiscovered{At: signalAt, SignalType: "StationCoriolis",
			SignalName: "Made Up Station", IsStation: true}.Line(),
			commander.SignalDiscovered{Stamp: signalStamp, Address: sol, Type: str("StationCoriolis"), Name: str("Made Up Station")}},
		{"a_symbol_name_with_its_text", journaltest.FSSSignalDiscovered{At: signalAt, SignalType: "Combat",
			SignalName: "$Warzone_PointRace_Low:#index=1;", SignalNameLocalised: "Conflict Zone [Low Intensity]"}.Line(),
			commander.SignalDiscovered{Stamp: signalStamp, Address: sol, Type: str("Combat"), Name: str("Conflict Zone [Low Intensity]")}},
		{"a_symbol_name_with_no_text", journaltest.FSSSignalDiscovered{At: signalAt, SignalType: "Generic",
			SignalName: "$FIXED_EVENT_HIGHTHREATSCENARIO_T7;"}.Line(),
			commander.SignalDiscovered{Stamp: signalStamp, Address: sol, Type: str("Generic"), Name: str("$FIXED_EVENT_HIGHTHREATSCENARIO_T7;")}},
		{"a_signal_source_of_a_faction", journaltest.FSSSignalDiscovered{At: signalAt, SignalType: "USS",
			SignalName: "$USS_HighGradeEmissions;", SignalNameLocalised: "Unidentified signal source",
			USSType: "$USS_Type_ValuableSalvage;", USSTypeLocalised: "High grade emissions",
			SpawningState: "$FactionState_Boom_desc;", SpawningStateLocalised: "A made up sentence about the state.",
			SpawningFaction: "Made Up Faction", ThreatLevel: 2, TimeRemaining: 1234.5}.Line(),
			commander.SignalDiscovered{Stamp: signalStamp, Address: sol, Type: str("USS"), Name: str("Unidentified signal source"),
				USSType: str("High grade emissions"), ThreatLevel: commander.Some(2), SecondsLeft: commander.Some(1234.5),
				SpawningState: str("A made up sentence about the state."), SpawningFaction: str("Made Up Faction")}},
		{"a_signal_source_of_a_power", journaltest.FSSSignalDiscovered{At: signalAt, SignalType: "USS",
			SignalName: "$USS_PowerEmissions;", SignalNameLocalised: "Unidentified signal source",
			USSType: "$USS_Type_PowerEmissions;", SpawningPower: journaltest.DefaultPower, OpposingPower: journaltest.OtherPower,
			ThreatLevel: 0, TimeRemaining: 54}.Line(),
			commander.SignalDiscovered{Stamp: signalStamp, Address: sol, Type: str("USS"), Name: str("Unidentified signal source"),
				USSType: str("$USS_Type_PowerEmissions;"), ThreatLevel: commander.Some(0), SecondsLeft: commander.Some(54.0),
				SpawningPower: str(journaltest.DefaultPower), OpposingPower: str(journaltest.OtherPower)}},
		{"only_its_time", signalLine(""), commander.SignalDiscovered{Stamp: signalStamp}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := decodeSignalLine(t, tc.line); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("decoded\n%+v\nwant\n%+v", got, tc.want)
			}
		})
	}

	t.Run("each_key_of_the_wrong_type", func(t *testing.T) {
		uss := str("USS")
		for _, tc := range []struct {
			keys string
			want commander.SignalDiscovered
		}{
			{`"SystemAddress":"10000000001", "SignalType":"USS"`, commander.SignalDiscovered{Type: uss}},
			{`"SystemAddress":-1, "SignalType":"USS"`, commander.SignalDiscovered{Type: uss}},
			{`"SystemAddress":1.5, "SignalType":"USS"`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":7, "SignalName":"Made Up Station"`, commander.SignalDiscovered{}},
			{`"SignalType":"USS", "SignalName":[ "x" ]`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "SignalName":"$USS_WeaponsFire;", "SignalName_Localised":{}`,
				commander.SignalDiscovered{Type: uss, Name: str("$USS_WeaponsFire;")}},
			{`"SignalType":"USS", "USSType":3`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "USSType":"$USS_Type_Convoy;", "USSType_Localised":true`,
				commander.SignalDiscovered{Type: uss, USSType: str("$USS_Type_Convoy;")}},
			{`"SignalType":"USS", "ThreatLevel":"2"`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "ThreatLevel":2.5`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "TimeRemaining":"54"`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "SpawningState":1`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "SpawningState":"$FactionState_None;", "SpawningState_Localised":[]`,
				commander.SignalDiscovered{Type: uss, SpawningState: str("$FactionState_None;")}},
			{`"SignalType":"USS", "SpawningFaction":{}`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "SpawningFaction":"Made Up Faction", "SpawningFaction_Localised":5`,
				commander.SignalDiscovered{Type: uss, SpawningFaction: str("Made Up Faction")}},
			{`"SignalType":"USS", "SpawningPower":3`, commander.SignalDiscovered{Type: uss}},
			{`"SignalType":"USS", "OpposingPower":false`, commander.SignalDiscovered{Type: uss}},
		} {
			tc.want.Stamp = signalStamp
			if got := decodeSignalLine(t, signalLine(tc.keys)); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("%s decoded\n%+v\nwant\n%+v", tc.keys, got, tc.want)
			}
		}
	})

	t.Run("empty_texts", func(t *testing.T) {
		for _, blank := range []string{journaltest.Empty, " ", "  \t"} {
			got := decodeSignalLine(t, journaltest.FSSSignalDiscovered{At: signalAt, SignalName: blank, SignalNameLocalised: blank,
				SignalType: "USS", USSType: blank, USSTypeLocalised: blank, SpawningState: blank, SpawningStateLocalised: blank,
				SpawningFaction: blank, SpawningFactionLocalised: blank, SpawningPower: blank, OpposingPower: blank}.Line())
			want := commander.SignalDiscovered{Stamp: signalStamp, Address: sol, Type: str("USS")}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("texts %q decoded\n%+v\nwant\n%+v", blank, got, want)
			}
			// An empty localised text gives way to the symbol.
			got = decodeSignalLine(t, journaltest.FSSSignalDiscovered{At: signalAt, SignalName: "$USS_DistressCall;",
				SignalNameLocalised: blank, SignalType: "USS", SpawningState: "$FactionState_None;", SpawningStateLocalised: blank}.Line())
			if got.Name != str("$USS_DistressCall;") || got.SpawningState != str("$FactionState_None;") {
				t.Errorf("an empty localised text %q: name %+v, state %+v, want the symbols", blank, got.Name, got.SpawningState)
			}
			// An empty type is no type, so no name is read.
			got = decodeSignalLine(t, journaltest.FSSSignalDiscovered{At: signalAt, SignalType: blank, SignalName: "Made Up Station"}.Line())
			if got.Type.Given || got.Name.Given {
				t.Errorf("a type %q gave type %+v and name %+v, want neither", blank, got.Type, got.Name)
			}
		}
	})

	t.Run("no_timestamp_is_dropped", func(t *testing.T) {
		for _, line := range []string{
			journaltest.FSSSignalDiscovered{Omit: []string{"timestamp"}}.Line(),
			`{ "timestamp":"yesterday", "event":"FSSSignalDiscovered", "SignalType":"USS" }`,
			`{ "timestamp":null, "event":"FSSSignalDiscovered", "SignalType":"USS" }`,
		} {
			if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
				t.Errorf("decodeLine(%s): known=%v ok=%v events=%d, want known, dropped, none", line, known, ok, len(events))
			}
		}
	})
}

// TestSignalLinesKeepNoCarrierName checks that no event holds a carrier's
// name, nor the name of a signal whose type the closed list lacks or that has
// no type, whatever IsStation says: the name is in no field and in nothing an
// event prints.
func TestSignalLinesKeepNoCarrierName(t *testing.T) {
	// noName checks that a line gives one event, of the type wanted, with no
	// name, and that the name the line wrote is nowhere in it.
	noName := func(t *testing.T, line, name string, wantType commander.Opt[string]) commander.SignalDiscovered {
		t.Helper()
		events, known, ok := decodeLine([]byte(line))
		if !known || !ok || len(events) != 1 {
			t.Fatalf("decodeLine: known=%v ok=%v events=%d, want true true 1, for %s", known, ok, len(events), line)
		}
		got := events[0].(commander.SignalDiscovered)
		if got.Name.Given || got.Type != wantType {
			t.Errorf("%s gave name %+v and type %+v, want no name and type %+v", line, got.Name, got.Type, wantType)
		}
		for _, verb := range []string{"%v", "%+v", "%#v"} {
			if strings.Contains(fmt.Sprintf(verb, events), name) {
				t.Errorf("the name %q is in the event: %#v", name, events)
			}
		}
		return got
	}
	isStation := []any{true, false, nil}

	t.Run("a_fleet_carrier", func(t *testing.T) {
		for _, flag := range isStation {
			noName(t, journaltest.FSSSignalDiscovered{SignalType: journaltest.FleetCarrierSignal, SignalName: journaltest.MadeUpFleetCarrier,
				IsStation: flag}.Line(), journaltest.MadeUpFleetCarrier, commander.Some(journaltest.FleetCarrierSignal))
			// A text beside the name, which the game never writes for a
			// carrier, is not read either.
			noName(t, journaltest.FSSSignalDiscovered{SignalType: journaltest.FleetCarrierSignal, SignalName: journaltest.OtherMadeUpFleetCarrier,
				SignalNameLocalised: journaltest.ThirdMadeUpFleetCarrier, IsStation: flag}.Line(),
				"MADE UP CARRIER", commander.Some(journaltest.FleetCarrierSignal))
		}
	})

	t.Run("a_squadron_carrier", func(t *testing.T) {
		for _, flag := range isStation {
			noName(t, journaltest.FSSSignalDiscovered{SignalType: journaltest.SquadronCarrierSignal, SignalName: journaltest.MadeUpSquadronCarrier,
				IsStation: flag}.Line(), journaltest.MadeUpSquadronCarrier, commander.Some(journaltest.SquadronCarrierSignal))
		}
	})

	t.Run("a_type_not_on_the_list", func(t *testing.T) {
		// A word the list lacks, and a carrier's word in another case or
		// with a space, are compared as written and so not on the list.
		for _, word := range []string{"MadeUpType", "Titan", "fleetcarrier", "FLEETCARRIER", " FleetCarrier", "SquadronCarrier ", "uss"} {
			noName(t, journaltest.FSSSignalDiscovered{SignalType: word, SignalName: journaltest.MadeUpFleetCarrier, IsStation: true}.Line(),
				journaltest.MadeUpFleetCarrier, commander.Some(word))
		}
	})

	t.Run("a_line_with_no_type", func(t *testing.T) {
		for _, line := range []string{
			journaltest.FSSSignalDiscovered{SignalName: journaltest.MadeUpFleetCarrier, IsStation: true, Omit: []string{"SignalType"}}.Line(),
			journaltest.FSSSignalDiscovered{SignalName: journaltest.MadeUpFleetCarrier, SignalType: journaltest.Empty}.Line(),
			signalLine(`"SignalName":"` + journaltest.MadeUpFleetCarrier + `", "SignalType":null`),
			signalLine(`"SignalName":"` + journaltest.MadeUpFleetCarrier + `", "SignalType":[ "FleetCarrier" ]`),
		} {
			noName(t, line, journaltest.MadeUpFleetCarrier, commander.Opt[string]{})
		}
	})

	t.Run("is_station_changes_nothing", func(t *testing.T) {
		for _, signalType := range []string{journaltest.FleetCarrierSignal, journaltest.SquadronCarrierSignal, "StationCoriolis", "Outpost", "MadeUpType"} {
			var first commander.SignalDiscovered
			for i, flag := range append(isStation, "yes", 1) {
				got := decodeSignalLine(t, journaltest.FSSSignalDiscovered{SignalType: signalType, SignalName: "Made Up Name", IsStation: flag}.Line())
				if i == 0 {
					first = got
					continue
				}
				if !reflect.DeepEqual(got, first) {
					t.Errorf("%s with IsStation %v gave %+v, want %+v as with true", signalType, flag, got, first)
				}
			}
			if want := commander.SignalNameRead(signalType); first.Name.Given != want {
				t.Errorf("%s gave name %+v, want a name: %v", signalType, first.Name, want)
			}
		}
	})
}
