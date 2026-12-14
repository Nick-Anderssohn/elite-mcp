package journaltest

import (
	"encoding/json"
	"strings"
	"testing"
)

// hasKeys checks that a JSON object holds each key with the value wanted, and
// none of the keys absent names.
func hasKeys(t *testing.T, got map[string]any, want map[string]any, absent ...string) {
	t.Helper()
	for k, v := range want {
		if g, _ := json.Marshal(got[k]); string(g) != mustJSON(t, v) {
			t.Errorf("%s = %s, want %s", k, g, mustJSON(t, v))
		}
	}
	for _, k := range absent {
		if _, ok := got[k]; ok {
			t.Errorf("the object holds %s, want no such key", k)
		}
	}
}

// keysInOrder checks that the keys stand in the text in the order given.
func keysInOrder(t *testing.T, text string, keys ...string) {
	t.Helper()
	last := -1
	for _, k := range keys {
		i := strings.Index(text, `"`+k+`":`)
		if i <= last {
			t.Errorf("%s is not where the game writes it: %s", k, text)
			return
		}
		last = i
	}
}

// entries returns the objects of a list key of a line.
func entries(t *testing.T, line, key string) []map[string]any {
	t.Helper()
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		t.Fatalf("the line is not JSON: %v: %s", err, line)
	}
	var list []map[string]any
	if err := json.Unmarshal(raw[key], &list); err != nil {
		t.Fatalf("%s is not a list of objects: %v: %s", key, err, line)
	}
	return list
}

// TestExobiologyBuildersWriteWhatTheyAreGiven checks that the ScanOrganic,
// SellOrganicData and SAASignalsFound builders write their defaults, the
// manual's example, when given nothing; each key as given, a value of a type
// the game never writes among them; Empty as an empty text; the keys in the
// game's order; and an empty list as an empty list, where nil writes one
// default entry.
func TestExobiologyBuildersWriteWhatTheyAreGiven(t *testing.T) {
	organic := map[string]any{
		"Genus": DefaultGenus, "Genus_Localised": DefaultGenusLocalised,
		"Species": DefaultSpecies, "Species_Localised": DefaultSpeciesLocalised,
		"Variant": DefaultVariant, "Variant_Localised": DefaultVariantLocalised,
	}
	organicOrder := []string{"Genus", "Genus_Localised", "Species", "Species_Localised", "Variant", "Variant_Localised"}

	t.Run("scan_organic", func(t *testing.T) {
		line := ScanOrganic{}.Line()
		want := map[string]any{"event": "ScanOrganic", "ScanType": DefaultScanType, "SystemAddress": DefaultSystemAddress,
			"Body": DefaultBodyID, "WasLogged": false}
		for k, v := range organic {
			want[k] = v
		}
		hasKeys(t, decodeLine(t, line), want)
		keysInOrder(t, line, append(append([]string{"timestamp", "event", "ScanType"}, organicOrder...),
			"SystemAddress", "Body", "WasLogged", "Unread_Text")...)

		line = ScanOrganic{ScanType: "Analyse", Genus: "g", GenusLocalised: "G", Species: "s", SpeciesLocalised: "S",
			Variant: "v", VariantLocalised: "V", SystemAddress: 7, Body: 0, WasLogged: true}.Line()
		hasKeys(t, decodeLine(t, line), map[string]any{"ScanType": "Analyse", "Genus": "g", "Genus_Localised": "G", "Species": "s",
			"Species_Localised": "S", "Variant": "v", "Variant_Localised": "V", "SystemAddress": 7, "Body": 0, "WasLogged": true})
		hasKeys(t, decodeLine(t, ScanOrganic{ScanType: Empty, Species: Empty, GenusLocalised: Empty, SystemAddress: "x",
			Body: 2.5, WasLogged: "yes"}.Line()), map[string]any{"ScanType": "", "Species": "", "Genus_Localised": "",
			"SystemAddress": "x", "Body": 2.5, "WasLogged": "yes"})
		hasKeys(t, decodeLine(t, ScanOrganic{Omit: []string{"Genus", "Body"}}.Line()), nil, "Genus", "Body")
		hasKeys(t, decodeLine(t, Every()["ScanOrganic"]()), want)
	})

	t.Run("sell_organic_data", func(t *testing.T) {
		line := SellOrganicData{}.Line()
		hasKeys(t, decodeLine(t, line), map[string]any{"event": "SellOrganicData", "MarketID": DefaultMarketID})
		keysInOrder(t, line, "timestamp", "event", "MarketID", "BioData", "Unread_Text")
		items := entries(t, line, "BioData")
		if len(items) != 1 {
			t.Fatalf("nil items wrote %d items, want one default item: %s", len(items), line)
		}
		want := map[string]any{"Value": DefaultOrganicValue, "Bonus": DefaultOrganicBonus}
		for k, v := range organic {
			want[k] = v
		}
		hasKeys(t, items[0], want)
		keysInOrder(t, line, append(organicOrder, "Value", "Bonus")...)

		line = SellOrganicData{MarketID: "m", Items: []OrganicItem{
			{Species: "a", Value: 1, Bonus: 0},
			{Species: Empty, SpeciesLocalised: Empty, Value: 1.5, Bonus: "four", Omit: []string{"Genus", "Variant_Localised"}},
		}}.Line()
		hasKeys(t, decodeLine(t, line), map[string]any{"MarketID": "m"})
		items = entries(t, line, "BioData")
		if len(items) != 2 {
			t.Fatalf("two items wrote %d: %s", len(items), line)
		}
		hasKeys(t, items[0], map[string]any{"Species": "a", "Genus": DefaultGenus, "Value": 1, "Bonus": 0})
		hasKeys(t, items[1], map[string]any{"Species": "", "Species_Localised": "", "Value": 1.5, "Bonus": "four"}, "Genus", "Variant_Localised")
		hasKeys(t, decodeLine(t, Every()["SellOrganicData"]()), map[string]any{"MarketID": DefaultMarketID})
		if got := entries(t, Every()["SellOrganicData"](), "BioData"); len(got) != 1 {
			t.Errorf("Every's sale writes %d items, want 1", len(got))
		}
	})

	t.Run("saa_signals_found", func(t *testing.T) {
		line := SAASignalsFound{}.Line()
		hasKeys(t, decodeLine(t, line), map[string]any{"event": "SAASignalsFound", "SystemAddress": DefaultSystemAddress,
			"BodyID": DefaultBodyID, "BodyName": DefaultBody})
		keysInOrder(t, line, "timestamp", "event", "SystemAddress", "BodyID", "BodyName", "Signals", "Genuses", "Unread_Text")
		signals, genuses := entries(t, line, "Signals"), entries(t, line, "Genuses")
		if len(signals) != 1 || len(genuses) != 1 {
			t.Fatalf("nil lists wrote %d signals and %d genera, want one of each: %s", len(signals), len(genuses), line)
		}
		hasKeys(t, signals[0], map[string]any{"Type": DefaultSurfaceSignalType, "Type_Localised": DefaultSurfaceSignalTypeLocalised,
			"Count": DefaultSurfaceSignalCount})
		hasKeys(t, genuses[0], map[string]any{"Genus": DefaultGenus, "Genus_Localised": DefaultGenusLocalised})
		keysInOrder(t, line, "Type", "Type_Localised", "Count", "Genus", "Genus_Localised")

		line = SAASignalsFound{SystemAddress: 1, BodyID: 0, BodyName: Empty,
			Signals: []SAASignal{{Type: "t", TypeLocalised: Empty, Count: "two"}, {Omit: []string{"Count"}}},
			Genuses: []SAAGenus{{Genus: "g", GenusLocalised: "G"}, {Genus: Empty, Omit: []string{"Genus_Localised"}}},
		}.Line()
		hasKeys(t, decodeLine(t, line), map[string]any{"SystemAddress": 1, "BodyID": 0, "BodyName": ""})
		signals, genuses = entries(t, line, "Signals"), entries(t, line, "Genuses")
		if len(signals) != 2 || len(genuses) != 2 {
			t.Fatalf("two of each wrote %d signals and %d genera: %s", len(signals), len(genuses), line)
		}
		hasKeys(t, signals[0], map[string]any{"Type": "t", "Type_Localised": "", "Count": "two"})
		hasKeys(t, signals[1], map[string]any{"Type": DefaultSurfaceSignalType}, "Count")
		hasKeys(t, genuses[0], map[string]any{"Genus": "g", "Genus_Localised": "G"})
		hasKeys(t, genuses[1], map[string]any{"Genus": ""}, "Genus_Localised")
		hasKeys(t, decodeLine(t, SAASignalsFound{BodyID: "x", SystemAddress: 1.5}.Line()), map[string]any{"BodyID": "x", "SystemAddress": 1.5})
		if got := entries(t, Every()["SAASignalsFound"](), "Genuses"); len(got) != 1 {
			t.Errorf("Every's mapping writes %d genera, want 1", len(got))
		}
	})

	t.Run("empty_lists", func(t *testing.T) {
		sale := SellOrganicData{Items: []OrganicItem{}}.Line()
		if !strings.Contains(sale, `"BioData":[]`) {
			t.Errorf("an empty list of items wrote no empty BioData: %s", sale)
		}
		mapping := SAASignalsFound{Signals: []SAASignal{}, Genuses: []SAAGenus{}}.Line()
		if !strings.Contains(mapping, `"Signals":[]`) || !strings.Contains(mapping, `"Genuses":[]`) {
			t.Errorf("empty lists wrote no empty Signals and Genuses: %s", mapping)
		}
		hasKeys(t, decodeLine(t, sale), map[string]any{"BioData": []any{}})
		hasKeys(t, decodeLine(t, mapping), map[string]any{"Signals": []any{}, "Genuses": []any{}})
	})
}

// TestBodyLinesWriteBodyID checks the invariant of the plan of cycle 42 on
// the ApproachBody and LeaveBody builders: given no body id, each writes
// "BodyID":3, as it always did; given one, it writes it as given, 0, the main
// star's id, among them.
func TestBodyLinesWriteBodyID(t *testing.T) {
	const unread = `"Unread_Text":"made up", "Unread_Nested":{"Flag":true,"List":[1,2.5,"three"]} }`
	const head = `{ "timestamp":"2026-12-01T12:00:00Z", "event":`
	keys := func(event, id string) string {
		return head + `"` + event + `", "StarSystem":"Sol", "SystemAddress":10000000001, "Body":"Earth", "BodyID":` + id + `, ` + unread
	}

	t.Run("approach_body_unset_writes_3", func(t *testing.T) {
		if got, want := (ApproachBody{}).Line(), keys("ApproachBody", "3"); got != want {
			t.Errorf("ApproachBody{} wrote\n%s\nwant\n%s", got, want)
		}
		if DefaultBodyID != 3 {
			t.Errorf("DefaultBodyID = %d, want 3", DefaultBodyID)
		}
	})

	t.Run("leave_body_unset_writes_3", func(t *testing.T) {
		if got, want := (LeaveBody{}).Line(), keys("LeaveBody", "3"); got != want {
			t.Errorf("LeaveBody{} wrote\n%s\nwant\n%s", got, want)
		}
	})

	t.Run("zero_written_as_zero", func(t *testing.T) {
		if got, want := (ApproachBody{BodyID: 0}).Line(), keys("ApproachBody", "0"); got != want {
			t.Errorf("ApproachBody{BodyID: 0} wrote\n%s\nwant\n%s", got, want)
		}
		if got, want := (LeaveBody{BodyID: 0}).Line(), keys("LeaveBody", "0"); got != want {
			t.Errorf("LeaveBody{BodyID: 0} wrote\n%s\nwant\n%s", got, want)
		}
	})

	t.Run("given_written_as_given", func(t *testing.T) {
		for id, written := range map[any]string{17: "17", uint64(1 << 60): "1152921504606846976", "3": `"3"`, 2.5: "2.5", -1: "-1"} {
			if got, want := (ApproachBody{BodyID: id}).Line(), keys("ApproachBody", written); got != want {
				t.Errorf("ApproachBody{BodyID: %v} wrote\n%s\nwant\n%s", id, got, want)
			}
			if got, want := (LeaveBody{BodyID: id}).Line(), keys("LeaveBody", written); got != want {
				t.Errorf("LeaveBody{BodyID: %v} wrote\n%s\nwant\n%s", id, got, want)
			}
		}
		// The other builders' body ids are untouched.
		if !strings.Contains(FSDJump{}.Line(), `"BodyID":0,`) || !strings.Contains(Location{}.Line(), `"BodyID":3,`) {
			t.Errorf("a place line's body id changed")
		}
	})
}
