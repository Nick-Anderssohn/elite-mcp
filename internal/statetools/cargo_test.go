package statetools_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The name of the tool, as a client calls it.
const shipCargo = "ship_cargo"

// The made-up times of a cargo view.
var (
	cargoAt    = fixedNow.Add(-5 * time.Minute)
	capacityAt = fixedNow.Add(-4 * time.Hour)
)

// cargoView is a view of a known hold, from Cargo.json, with made-up values:
// 8 tons of gold, 2 of painite, both stolen, and 3 of a mission's goods, in
// a hold of 64 tons; the player is Clean.
func cargoView() commander.CargoView {
	return commander.CargoView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 20, FilesWalked: 1}},
		Cargo: commander.Cargo{
			Known: commander.KnownYes, Source: commander.CargoFromFile, AsOf: cargoAt,
			Items: []commander.CargoRow{
				{Code: "gold", Count: 8},
				{Code: "missiongoods", DisplayName: commander.Some("Made Up Goods"), Count: 3, MissionID: commander.Some(commander.MissionID(900000001))},
				{Code: "painite", DisplayName: commander.Some("Painite"), Count: 2, Stolen: 2},
			},
			Kinds: 3, UsedT: 13, StolenTotal: 2,
		},
		Capacity:   commander.HoldCapacity{Known: commander.KnownYes, Tons: 64, AsOf: capacityAt},
		RoomT:      commander.Some(51),
		LegalState: commander.LegalState{Known: commander.KnownYes, Value: "Clean", At: legalAt},
	}
}

// TestShipCargoBuildsOutput checks that ship_cargo maps a view to the answer
// it specifies.
func TestShipCargoBuildsOutput(t *testing.T) {
	t.Run("from_the_file", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{cargo: cargoView()}, shipCargo, map[string]any{})
		for field, want := range map[string]any{
			"cargo_as_of": timestamp(cargoAt), "cargo_source": "cargo_file",
			"used_t": 13.0, "capacity_t": 64.0, "capacity_as_of": timestamp(capacityAt), "room_t": 51.0,
			"stolen_total": 2.0, "legal_state": "Clean",
		} {
			if got[field] != want {
				t.Errorf("%s = %v, want %v", field, got[field], want)
			}
		}
		want := []any{
			map[string]any{"name": "gold", "code": "gold", "count": 8.0, "stolen_count": 0.0, "for_a_mission": false},
			map[string]any{"name": "Made Up Goods", "code": "missiongoods", "count": 3.0, "stolen_count": 0.0, "for_a_mission": true},
			map[string]any{"name": "Painite", "code": "painite", "count": 2.0, "stolen_count": 2.0, "for_a_mission": false},
		}
		if !reflect.DeepEqual(got["items"], want) {
			t.Errorf("items =\n%v\nwant\n%v", got["items"], want)
		}
		for _, field := range []string{"kinds_left_out", "tons_left_out"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and no kind was left out", field)
			}
		}
		if nk := notKnownEntries(t, got); len(nk) != 0 {
			t.Errorf("not_known = %v, want none", nk)
		}
	})

	t.Run("from_a_journal_line", func(t *testing.T) {
		v := cargoView()
		v.Cargo.Source = commander.CargoFromJournal
		v.Warnings = []commander.Warning{{Kind: commander.WarnCargoFileOfTheSRV}}
		_, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		if got["cargo_source"] != "journal" {
			t.Errorf("cargo_source = %v, want journal", got["cargo_source"])
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "SRV") {
			t.Errorf("warnings = %q, want the one that the file is the SRV's", w)
		}
	})

	t.Run("not_known", func(t *testing.T) {
		v := cargoView()
		v.Cargo = commander.Cargo{Known: commander.NotWrittenYet}
		v.RoomT = commander.Opt[int]{}
		_, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		for _, field := range []string{"cargo_as_of", "cargo_source", "used_t", "room_t", "items", "stolen_total"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and the cargo is not known", field)
			}
		}
		if got["capacity_t"] != 64.0 {
			t.Errorf("capacity_t = %v, want 64: it is known without the cargo", got["capacity_t"])
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"cargo"}) {
			t.Errorf("not_known parts = %v, want cargo alone", parts)
		}
		if e := notKnownEntry(t, got, "cargo"); !strings.Contains(e["how_to_get_it"].(string), "inventory panel") {
			t.Errorf("the cargo's entry = %v, want what makes the game write it", e)
		}
	})

	t.Run("stolen_goods", func(t *testing.T) {
		v := cargoView()
		v.LegalState = commander.LegalState{Known: commander.KnownYes, Value: "Wanted", At: legalAt}
		_, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		if got["stolen_total"] != 2.0 || got["legal_state"] != "Wanted" {
			t.Errorf("stolen_total, legal_state = %v, %v; want 2, Wanted", got["stolen_total"], got["legal_state"])
		}
		if row := rowWith(t, rowsOf(t, got, "items"), "code", "painite"); row["stolen_count"] != 2.0 {
			t.Errorf("the painite row = %v, want 2 stolen", row)
		}

		// The legal state is known only while the game runs.
		v.LegalState = commander.LegalState{Known: commander.NotWrittenYet}
		_, closed := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		if _, ok := closed["legal_state"]; ok {
			t.Errorf("legal_state = %v, and it is not known", closed["legal_state"])
		}
		if e := notKnownEntry(t, closed, "legal_state"); !strings.Contains(e["why"].(string), "only while it runs") {
			t.Errorf("the legal state's entry = %v", e)
		}
	})

	t.Run("capacity_not_known", func(t *testing.T) {
		v := cargoView()
		v.Capacity = commander.HoldCapacity{Known: commander.NotWrittenYet}
		v.RoomT = commander.Opt[int]{}
		_, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		for _, field := range []string{"capacity_t", "capacity_as_of", "room_t"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and the capacity is not known", field)
			}
		}
		if got["used_t"] != 13.0 {
			t.Errorf("used_t = %v, want 13: it is known without the capacity", got["used_t"])
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"capacity_t"}) {
			t.Errorf("not_known parts = %v, want capacity_t alone", parts)
		}

		// Both known, and more in the hold than the capacity: room_t is left
		// out and said why.
		over := cargoView()
		over.Capacity.Tons = 10
		over.RoomT = commander.Opt[int]{}
		_, got = answerTo(t, &fakeTracker{cargo: over}, shipCargo, map[string]any{})
		if _, ok := got["room_t"]; ok {
			t.Errorf("room_t = %v, and the hold holds more than its capacity", got["room_t"])
		}
		if e := notKnownEntry(t, got, "room_t"); !strings.Contains(e["why"].(string), "older than the cargo") {
			t.Errorf("room_t's entry = %v", e)
		}
	})

	t.Run("more_kinds_than_the_row_limit", func(t *testing.T) {
		v := cargoView()
		v.Cargo.Kinds = commander.MaxCargoRows + 4
		v.Cargo.KindsLeftOut, v.Cargo.TonsLeftOut = 4, 7
		_, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		if got["kinds_left_out"] != 4.0 || got["tons_left_out"] != 7.0 {
			t.Errorf("kinds_left_out, tons_left_out = %v, %v; want 4, 7", got["kinds_left_out"], got["tons_left_out"])
		}
	})

	t.Run("empty_hold", func(t *testing.T) {
		v := cargoView()
		v.Cargo.Items, v.Cargo.Kinds, v.Cargo.UsedT, v.Cargo.StolenTotal = nil, 0, 0, 0
		v.RoomT = commander.Some(64)
		text, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		if !strings.Contains(text, `"items":[]`) || got["used_t"] != 0.0 || got["room_t"] != 64.0 {
			t.Errorf("an empty hold = %s, want an empty items list, 0 used and 64 free", text)
		}
	})
}

// schemaOfShipCargo checks that ship_cargo takes no argument.
func schemaOfShipCargo(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{cargo: cargoView()})
	if props := viewOf(t, listedTool(t, cs, shipCargo).InputSchema).Properties; len(props) != 0 {
		t.Errorf("the schema has properties %v, want none", props)
	}
}

// largestShipCargo is a hold of the most kinds a view lists, every name and
// code long, every figure large, and every warning.
func largestShipCargo(t *testing.T) {
	v := cargoView()
	v.Cargo.Items = nil
	for i := range commander.MaxCargoRows {
		v.Cargo.Items = append(v.Cargo.Items, commander.CargoRow{
			Code: fmt.Sprintf("%s%03d", longText(57), i), DisplayName: commander.Some(longText(60)),
			Count: 999999, Stolen: 999999, MissionID: commander.Some(commander.MissionID(1<<63 + 1)),
		})
	}
	v.Cargo.Kinds, v.Cargo.KindsLeftOut, v.Cargo.TonsLeftOut = 999999, 999999, 999999999
	v.Cargo.UsedT, v.Cargo.StolenTotal = 999999999, 999999999
	v.Capacity.Tons, v.RoomT = 999999999, commander.Some(999999999)
	v.LegalState.Value = longText(60)
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
	if n := len(rowsOf(t, got, "items")); n != commander.MaxCargoRows {
		t.Fatalf("the answer lists %d kinds of goods, want %d", n, commander.MaxCargoRows)
	}
	fitsBudget(t, text)
}

// shipCargoFields are the property paths ship_cargo may answer with.
var shipCargoFields = append([]string{
	"cargo_as_of", "cargo_source", "used_t", "capacity_t", "capacity_as_of", "room_t",
	"items", "items[]", "items[].name", "items[].code", "items[].count", "items[].stolen_count", "items[].for_a_mission",
	"kinds_left_out", "tons_left_out", "stolen_total", "legal_state",
}, envelopeFields...)

// onlyListedShipCargo is onlyListedShipLoadout for ship_cargo.
func onlyListedShipCargo(t *testing.T) {
	v := cargoView()
	v.Cargo.Items = []commander.CargoRow{
		{Code: "M-code", DisplayName: commander.Some("M-displayname"), Count: 9901, Stolen: 9902, MissionID: commander.Some(commander.MissionID(9903))},
		// A display name not given is not shown, whatever it holds.
		{Code: "M-othercode", DisplayName: commander.Opt[string]{Value: "M-notgiven"}, Count: 9904},
	}
	v.Cargo.KindsLeftOut, v.Cargo.TonsLeftOut = 9905, 9906
	v.LegalState.Value = "M-legal"
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "CargoView")

	text, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
	// A row with no display name shows its code as its name.
	for _, r := range rowsOf(t, got, "items") {
		if r["code"] == "M-othercode" {
			if r["name"] != "M-othercode" {
				t.Errorf("a row with no display name = %v, want its code as its name", r)
			}
			r["name"] = "the code"
		}
	}
	onlyListed(t, text, got, shipCargoFields, map[string]string{
		"M-displayname": "items[].name", "M-code": "items[].code", "M-othercode": "items[].code", "M-legal": "legal_state",
	})
	if strings.Contains(text, "M-notgiven") {
		t.Errorf("the answer holds a display name not given: %s", text)
	}
	if strings.Contains(text, "9903") {
		t.Errorf("the answer holds the mission's id, which no field shows: %s", text)
	}
}
