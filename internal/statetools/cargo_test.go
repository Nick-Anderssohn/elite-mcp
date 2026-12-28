package statetools_test

import (
	"encoding/json"
	"fmt"
	"math"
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
// a hold of 64 tons; the player is Clean. The ship has a name and an ident,
// which no answer of ship_cargo shows.
func cargoView() commander.CargoView {
	return commander.CargoView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 20, FilesWalked: 1}},
		Ship: commander.ShipIdentity{
			Known: commander.KnownYes, TypeCode: "asp", TypeName: "Asp Explorer",
			ID: commander.Some(commander.ShipID(3)), Name: commander.Some("Example Wanderer"), Ident: commander.Some("EX-02"),
		},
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
			"stolen_total": 2.0, "powerplay_total": 0.0, "legal_state": "Clean",
		} {
			if got[field] != want {
				t.Errorf("%s = %v, want %v", field, got[field], want)
			}
		}
		if want := map[string]any{"type": "Asp Explorer", "id": 3.0}; !reflect.DeepEqual(got["ship"], want) {
			t.Errorf("ship = %v, want %v", got["ship"], want)
		}
		want := []any{
			map[string]any{"name": "gold", "code": "gold", "count": 8.0, "stolen_count": 0.0, "for_a_mission": false, "powerplay_good": false},
			map[string]any{"name": "Made Up Goods", "code": "missiongoods", "count": 3.0, "stolen_count": 0.0, "for_a_mission": true, "powerplay_good": false},
			map[string]any{"name": "Painite", "code": "painite", "count": 2.0, "stolen_count": 2.0, "for_a_mission": false, "powerplay_good": false},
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

	t.Run("powerplay_goods", func(t *testing.T) {
		// A row commander marked, and the total it worked out, which counts
		// a kind left out: the tool shows both and sums nothing.
		v := cargoView()
		v.Cargo.Items = append(v.Cargo.Items, commander.CargoRow{Code: "restrictedpackage", Count: 1, PowerplayGood: true})
		v.Cargo.Kinds, v.Cargo.KindsLeftOut, v.Cargo.TonsLeftOut = 5, 1, 4
		v.Cargo.UsedT, v.Cargo.PowerplayTotal = 18, 5
		v.RoomT = commander.Some(46)
		_, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		if got["powerplay_total"] != 5.0 {
			t.Errorf("powerplay_total = %v, want commander's 5", got["powerplay_total"])
		}
		rows := rowsOf(t, got, "items")
		if row := rowWith(t, rows, "code", "restrictedpackage"); row["powerplay_good"] != true {
			t.Errorf("the marked row = %v, want powerplay_good true", row)
		}
		for _, code := range []string{"gold", "missiongoods", "painite"} {
			if row := rowWith(t, rows, "code", code); row["powerplay_good"] != false {
				t.Errorf("the %s row = %v, want powerplay_good false", code, row)
			}
		}

		// An empty hold has a total of 0, given with its empty list.
		v = cargoView()
		v.Cargo.Items, v.Cargo.Kinds, v.Cargo.UsedT, v.Cargo.StolenTotal = nil, 0, 0, 0
		_, got = answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
		if got["powerplay_total"] != 0.0 {
			t.Errorf("an empty hold: powerplay_total = %v, want 0", got["powerplay_total"])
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
		for _, field := range []string{"cargo_as_of", "cargo_source", "used_t", "room_t", "items", "stolen_total", "powerplay_total"} {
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
			Count: 999999, Stolen: 999999, MissionID: commander.Some(commander.MissionID(1<<63 + 1)), PowerplayGood: true,
		})
	}
	v.Cargo.Kinds, v.Cargo.KindsLeftOut, v.Cargo.TonsLeftOut = 999999, 999999, 999999999
	v.Cargo.UsedT, v.Cargo.StolenTotal, v.Cargo.PowerplayTotal = 999999999, 999999999, 999999999
	v.Capacity.Tons, v.RoomT = 999999999, commander.Some(999999999)
	v.LegalState.Value = longText(60)
	v.Ship.TypeName, v.Ship.ID = longText(60), commander.Some(commander.ShipID(math.MaxUint64))
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
	if n := len(rowsOf(t, got, "items")); n != commander.MaxCargoRows {
		t.Fatalf("the answer lists %d kinds of goods, want %d", n, commander.MaxCargoRows)
	}
	if objectOf(t, got, "ship")["id"] == nil {
		t.Fatalf("ship = %v, want its type and id", got["ship"])
	}
	fitsBudget(t, text)
}

// shipCargoFields are the property paths ship_cargo may answer with.
var shipCargoFields = append([]string{
	"ship", "ship.type", "ship.id", "cargo_as_of", "cargo_source", "used_t", "capacity_t", "capacity_as_of", "room_t",
	"items", "items[]", "items[].name", "items[].code", "items[].count", "items[].stolen_count", "items[].for_a_mission",
	"items[].powerplay_good", "kinds_left_out", "tons_left_out", "stolen_total", "powerplay_total", "legal_state",
}, envelopeFields...)

// onlyListedShipCargo is onlyListedShipLoadout for ship_cargo.
func onlyListedShipCargo(t *testing.T) {
	v := cargoView()
	v.Cargo.Items = []commander.CargoRow{
		{Code: "M-code", DisplayName: commander.Some("M-displayname"), Count: 9901, Stolen: 9902, MissionID: commander.Some(commander.MissionID(9903)), PowerplayGood: true},
		// A display name not given is not shown, whatever it holds.
		{Code: "M-othercode", DisplayName: commander.Opt[string]{Value: "M-notgiven"}, Count: 9904},
	}
	v.Cargo.KindsLeftOut, v.Cargo.TonsLeftOut, v.Cargo.PowerplayTotal = 9905, 9906, 9907
	v.LegalState.Value = "M-legal"
	v.Ship = commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: "M-shiptypecode", TypeName: "M-shiptypename",
		ID: commander.Some(commander.ShipID(9301)), Name: commander.Some("M-shipname"), Ident: commander.Some("M-shipident"),
	}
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
		"M-shiptypename": "ship.type",
	})
	for _, hidden := range []string{"M-shiptypecode", "M-shipname", "M-shipident"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}
	if strings.Contains(text, "M-notgiven") {
		t.Errorf("the answer holds a display name not given: %s", text)
	}
	if strings.Contains(text, "9903") {
		t.Errorf("the answer holds the mission's id, which no field shows: %s", text)
	}
	if got["powerplay_total"] != 9907.0 {
		t.Errorf("powerplay_total = %v, want the view's 9907", got["powerplay_total"])
	}
}

// The words ship_cargo says of the Powerplay goods, held here apart from the
// code so that a change to either is seen.
const (
	powerplayGoodsWords = "powerplay_good is true for goods whose code is on EDDI's list of the commodities of the game's Powerplay category, which the server bundles, " +
		"and powerplay_total is the units of such goods in the hold, kinds left out included. " +
		"EDDI is a community tool: its list says neither which Power a good belongs to nor what it is for, and it may hold goods the game no longer hands out. " +
		"The server does not judge whether carrying such goods is a risk where the player is; who controls the system the player is in is in current_system_politics. "
	powerplayGoodText  = "True when the goods' code is on EDDI's list of the commodities of the game's Powerplay category, which the server bundles. False means only that the code is not on that list."
	powerplayTotalText = "The units in the hold of goods whose code is on EDDI's list of the commodities of the game's Powerplay category, of every kind of goods, those left out included. Absent when the cargo is not known."
)

// TestShipCargoSaysWhatAPowerplayGoodIs checks that ship_cargo says of a
// Powerplay good only what the list that marks it is, whose it is and what it
// does not say, in its description and in the two schema texts, and in no
// other text: no text names a Power for a good, says what a good is for, or
// says that carrying it is or is not a risk.
func TestShipCargoSaysWhatAPowerplayGoodIs(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{cargo: cargoView()})
	tool := listedTool(t, cs, shipCargo)
	d := tool.Description

	// The sentences, word for word, between the row limit and the legal
	// state.
	at := strings.Index(d, powerplayGoodsWords)
	limit := strings.Index(d, "At most ")
	legal := strings.Index(d, "legal_state is the game's own word")
	switch {
	case at < 0:
		t.Fatalf("the description does not hold the sentences on Powerplay goods word for word: %q", d)
	case limit < 0 || legal < 0 || !(limit < at && at < legal):
		t.Errorf("the sentences on Powerplay goods are at %d, want between the row limit (%d) and the legal state (%d)", at, limit, legal)
	}
	// No other sentence speaks of Powerplay goods. The sentences on the legal
	// state speak of Powerplay powers, and of no goods.
	rest := strings.ToLower(strings.Replace(d, powerplayGoodsWords, "", 1))
	for _, never := range []string{"powerplay_", "powerplay good", "powerplay categor", "eddi"} {
		if strings.Contains(rest, never) {
			t.Errorf("another sentence of the description says %q: %q", never, rest)
		}
	}

	// The two schema texts, word for word.
	if got := schemaTextAt(t, tool.OutputSchema, "items", "[]", "powerplay_good"); got != powerplayGoodText {
		t.Errorf("items[].powerplay_good's text =\n%q\nwant\n%q", got, powerplayGoodText)
	}
	if got := schemaTextAt(t, tool.OutputSchema, "powerplay_total"); got != powerplayTotalText {
		t.Errorf("powerplay_total's text =\n%q\nwant\n%q", got, powerplayTotalText)
	}

	// No other text of the schemas speaks of Powerplay or of a Power.
	for _, schema := range []any{tool.InputSchema, tool.OutputSchema} {
		for _, text := range schemaDescriptionsOf(t, schema) {
			if text == powerplayGoodText || text == powerplayTotalText {
				continue
			}
			if l := strings.ToLower(text); strings.Contains(l, "powerplay") || strings.Contains(l, "power ") {
				t.Errorf("a schema text speaks of Powerplay: %q", text)
			}
		}
	}

	// What the words say and do not say: the list is a category of EDDI's,
	// a community tool, and the risk is not judged.
	lower := strings.ToLower(powerplayGoodsWords)
	for _, want := range []string{"eddi's list", "powerplay category", "community tool", "neither which power", "nor what it is for", "does not judge", "current_system_politics"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the sentences on Powerplay goods do not say %q", want)
		}
	}
	for _, never := range []string{"is risky", "is safe", "illegal", "wanted", "will be", "belongs to the"} {
		for _, text := range []string{lower, strings.ToLower(powerplayGoodText), strings.ToLower(powerplayTotalText)} {
			if strings.Contains(text, never) {
				t.Errorf("a text on Powerplay goods says %q: %q", never, text)
			}
		}
	}
}

// schemaDescriptionsOf returns every description text of a schema, at any
// depth.
func schemaDescriptionsOf(t *testing.T, schema any) []string {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	var root any
	if err := json.Unmarshal(b, &root); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	var out []string
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, e := range v {
				if s, ok := e.(string); ok && k == "description" {
					out = append(out, s)
					continue
				}
				walk(e)
			}
		case []any:
			for _, e := range v {
				walk(e)
			}
		}
	}
	walk(root)
	return out
}
