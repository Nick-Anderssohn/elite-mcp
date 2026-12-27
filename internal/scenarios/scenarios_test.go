package scenarios_test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

func byID(t *testing.T, id string) scenarios.Scenario {
	t.Helper()
	for _, s := range scenarios.All() {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no scenario %s", id)
	return scenarios.Scenario{}
}

func TestAllIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range scenarios.All() {
		if s.ID == "" || s.Question == "" || s.Tool == "" || s.Check == nil {
			t.Errorf("scenario %+v lacks an id, a question, a tool or a check", s)
		}
		if seen[s.ID] {
			t.Errorf("scenario id %s is used twice", s.ID)
		}
		seen[s.ID] = true
		// A call to Spansh names its systems, or starts from the player's
		// system, which only a journal folder can give; a question about the
		// player's own state is asked of the journal folder, and need name
		// none.
		if s.HasSet() && !namesItsSystems(s.Args) && s.Journals == "" {
			t.Errorf("%s: the call names neither a reference_system, nor a system, nor both a from_system and a to_system, and the scenario has no journal folder to give the player's system", s.ID)
		}
		// The far end of a distance or a route is never the player's system.
		if (s.Tool == "system_distance" || s.Tool == "plan_route") && !named(s.Args, "to_system") {
			t.Errorf("%s: the call names no to_system", s.ID)
		}
		if s.Args == nil {
			t.Errorf("%s: the call has no arguments object; a call with none sends {}", s.ID)
		}
		// The arguments go to a client as JSON.
		if _, err := json.Marshal(s.Args); err != nil {
			t.Errorf("%s: the arguments do not encode: %v", s.ID, err)
		}
	}
}

// namesItsSystems reports whether a call names the systems it needs: a
// search its reference system, the factions of one system its system, a
// distance and a route both of their ends. Each is a non-empty string.
func namesItsSystems(args map[string]any) bool {
	return named(args, "reference_system") || named(args, "system") || (named(args, "from_system") && named(args, "to_system"))
}

// named reports whether the call's argument key is a non-empty string.
func named(args map[string]any, key string) bool {
	v, ok := args[key].(string)
	return ok && v != ""
}

// TestEveryScenarioHasItsData checks that each scenario has a recorded set,
// a journal folder, or both, and that each is usable: a set the replay server
// can serve, and a folder journaltest can write, with the time its question
// is asked at.
func TestEveryScenarioHasItsData(t *testing.T) {
	for _, s := range scenarios.All() {
		t.Run(s.ID, func(t *testing.T) {
			if !s.HasSet() && s.Journals == "" {
				t.Fatal("the scenario has neither a recorded set nor a journal folder")
			}
			if s.SetOf != "" && !s.HasSet() {
				t.Errorf("the scenario names the recorded set of %s, which has none", s.SetOf)
			}
			if s.HasSet() {
				set, err := scenarios.Set(s.SetID())
				if err != nil {
					t.Fatalf("Set: %v", err)
				}
				srv := spanshtest.New(t, set, spanshtest.Options{})
				if srv.RecordedAt().IsZero() {
					t.Error("the set has no recording time")
				}
			}
			if s.Journals != "" {
				jf, err := scenarios.Journals(s.Journals)
				if err != nil {
					t.Fatalf("Journals: %v", err)
				}
				if jf.AskedAt.IsZero() {
					t.Error("the journal folder has no time its questions are asked at")
				}
				f := journaltest.WriteStored(t, jf.Files)
				entries, err := os.ReadDir(f.Dir())
				if err != nil {
					t.Fatal(err)
				}
				if len(entries) == 0 {
					t.Error("the journal folder holds no file")
				}
			}
		})
	}
}

func TestSetOfAnUnknownID(t *testing.T) {
	for _, id := range []string{"X9", "", "../S1"} {
		if _, err := scenarios.Set(id); err == nil {
			t.Errorf("Set(%q) gave no error", id)
		}
	}
}

// TestAScenarioCanNameAnothersSet checks that a scenario can be asked
// against another scenario's recorded set: S6 against S1's, D3 against D1's
// and RT2 against RT1's. A set is named only of a scenario that keeps its own, and no
// recording is copied for the scenario that names it: it keeps none of its
// own.
func TestAScenarioCanNameAnothersSet(t *testing.T) {
	for id, setOf := range map[string]string{"S6": "S1", "D3": "D1", "RT2": "RT1"} {
		t.Run(id, func(t *testing.T) {
			s := byID(t, id)
			if s.SetOf != setOf || s.SetID() != setOf {
				t.Errorf("SetOf is %q and SetID %q, want %q", s.SetOf, s.SetID(), setOf)
			}
			if !s.HasSet() {
				t.Error("HasSet is false")
			}
			if _, err := scenarios.Set(id); err == nil {
				t.Errorf("a recorded set is kept under %s itself", id)
			}
		})
	}

	ids := map[string]bool{}
	for _, s := range scenarios.All() {
		ids[s.ID] = true
	}
	for _, s := range scenarios.All() {
		if s.SetOf == "" {
			if s.SetID() != s.ID {
				t.Errorf("%s: SetID is %q, want its own id", s.ID, s.SetID())
			}
			continue
		}
		if !ids[s.SetOf] {
			t.Errorf("%s names the set of %s, which is no scenario", s.ID, s.SetOf)
			continue
		}
		if other := byID(t, s.SetOf); other.SetOf != "" {
			t.Errorf("%s names the set of %s, which names the set of %s in turn", s.ID, s.SetOf, other.SetOf)
		}
		if _, err := scenarios.Set(s.ID); err == nil {
			t.Errorf("%s names the set of %s and keeps a set of its own", s.ID, s.SetOf)
		}
	}

	// A scenario that names a set no scenario keeps has none.
	if (scenarios.Scenario{ID: "S1", SetOf: "X9"}).HasSet() {
		t.Error("a scenario that names the set of X9 has a set")
	}
}

// TestOnlyStateScenariosHaveALiveCheck checks that a scenario with a
// journal folder and no recorded set has a LiveCheck, and that a scenario
// with a recorded set has none, so that no live test asks it of the real
// journal folder and sends the real player's system to Spansh.
func TestOnlyStateScenariosHaveALiveCheck(t *testing.T) {
	both := 0
	for _, s := range scenarios.All() {
		switch {
		case s.HasSet() && s.LiveCheck != nil:
			t.Errorf("%s has a recorded set and a LiveCheck", s.ID)
		case !s.HasSet() && s.Journals != "" && s.LiveCheck == nil:
			t.Errorf("%s has a journal folder, no recorded set and no LiveCheck", s.ID)
		}
		if s.HasSet() && s.Journals != "" {
			both++
		}
	}
	if both == 0 {
		t.Error("no scenario has both a recorded set and a journal folder")
	}
}

// TestFromThePlayersSystem checks the scenarios a test asks from the
// player's system: one for each of the ten tools that start from a
// system, each the first of its tool that starts from Sol, with its starting
// system left out and every other argument kept, asked against the folder
// current_system and its own scenario's recorded set.
func TestFromThePlayersSystem(t *testing.T) {
	want := map[string]string{
		"find_stations":          "S1",
		"find_commodity_markets": "M1",
		"station_market":         "MK1",
		"find_ships_and_modules": "P1",
		"find_bodies":            "B1",
		"find_systems":           "Y1",
		"find_stars":             "T1",
		"system_distance":        "D1",
		"plan_route":             "RT1",
		"system_factions":        "SF1",
	}
	starts := map[string]string{"system_distance": "from_system", "plan_route": "from_system", "system_factions": "system"}
	asked := scenarios.FromThePlayersSystem()
	if len(asked) != len(want) {
		t.Errorf("%d scenarios, want one for each of the %d tools", len(asked), len(want))
	}
	for _, a := range asked {
		t.Run(a.Tool, func(t *testing.T) {
			baseID, ok := want[a.Tool]
			if !ok {
				t.Fatalf("a scenario of %s, which starts from no system", a.Tool)
			}
			base := byID(t, baseID)
			if a.ID != baseID+"_from_the_players_system" {
				t.Errorf("ID is %q", a.ID)
			}
			start := "reference_system"
			if s, ok := starts[a.Tool]; ok {
				start = s
			}
			if _, ok := a.Args[start]; ok {
				t.Errorf("the call names %s", start)
			}
			if base.Args[start] != "Sol" {
				t.Errorf("%s starts from %v, not Sol", baseID, base.Args[start])
			}
			rest := maps.Clone(base.Args)
			delete(rest, start)
			if !reflect.DeepEqual(a.Args, rest) {
				t.Errorf("the call is %v, want %s's without %s: %v", a.Args, baseID, start, rest)
			}
			if _, err := base.AskedFromThePlayersSystem(); err != nil || base.Args[start] != "Sol" {
				t.Errorf("asking %s from the player's system changed its own call, or failed: %v", baseID, err)
			}
			if a.SetID() != baseID || !a.HasSet() {
				t.Errorf("it is asked against the set of %q, want %s's", a.SetID(), baseID)
			}
			if a.Journals != "current_system" {
				t.Errorf("it is asked against the folder %q, want current_system", a.Journals)
			}
			if a.LiveCheck != nil {
				t.Error("it has a LiveCheck")
			}
			if a.Tool != base.Tool || a.Question != base.Question || a.WantRows != base.WantRows {
				t.Errorf("its tool, question or rows differ from %s's", baseID)
			}
		})
	}

	// A scenario that starts from another system than Sol, one that starts
	// from the player's system already, and a question of the player's
	// state cannot be asked from the folder's player's system.
	for _, id := range []string{"S2", "S6", "D3", "RT2", "CS1"} {
		if _, err := byID(t, id).AskedFromThePlayersSystem(); err == nil {
			t.Errorf("%s: AskedFromThePlayersSystem gave no error", id)
		}
	}
}

// TestFromThePlayersSystemChecks checks that the Check of a scenario asked
// from the player's system is its own scenario's and also requires that
// the answer started from the player's system.
func TestFromThePlayersSystemChecks(t *testing.T) {
	asked := map[string]scenarios.Scenario{}
	for _, a := range scenarios.FromThePlayersSystem() {
		asked[a.Tool] = a
	}
	station := map[string]any{"name": "A", "material_trader": "raw", "largest_pad": "large", "kind": "station", "distance_ly": 1.5}
	stations := row(result(station), map[string]any{
		"reference_system": "Sol", "reference_is_player_location": true,
		"player_location_seen_at": "2026-12-05T00:10:56Z", "player_location_age_seconds": 50.0,
	})
	distance := map[string]any{
		"from_system": "Sol", "to_system": "Colonia", "distance_ly": 22000.47, "min_jumps": 367.0,
		"from_is_player_location": true, "player_location_seen_at": "2026-12-05T12:16:12Z", "player_location_age_seconds": 50.0,
	}
	route := row(solToMaia("given"), map[string]any{
		"from_is_player_location": true, "player_location_seen_at": "2026-12-27T02:02:43Z", "player_location_age_seconds": 50.0,
	})
	cases := []struct {
		tool, name string
		result     map[string]any
		ok         bool
	}{
		{"find_stations", "right", stations, true},
		{"find_stations", "named", row(stations, map[string]any{"reference_is_player_location": nil, "player_location_seen_at": nil, "player_location_age_seconds": nil}), false},
		{"find_stations", "not_the_players", row(stations, map[string]any{"reference_is_player_location": false}), false},
		{"find_stations", "from_another_system", row(stations, map[string]any{"reference_system": "Achenar"}), false},
		{"find_stations", "no_time_seen", row(stations, map[string]any{"player_location_seen_at": nil}), false},
		{"find_stations", "age_below_zero", row(stations, map[string]any{"player_location_age_seconds": -1.0}), false},
		{"find_stations", "breaks_s1", row(stations, map[string]any{"stations": []any{row(station, map[string]any{"material_trader": "encoded"})}}), false},
		{"system_distance", "right", distance, true},
		{"system_distance", "flag_of_a_search", row(distance, map[string]any{"from_is_player_location": nil, "reference_is_player_location": true}), false},
		{"system_distance", "breaks_d1", row(distance, map[string]any{"min_jumps": 368.0}), false},
		{"plan_route", "right", route, true},
		{"plan_route", "named", solToMaia("given"), false},
		{"plan_route", "breaks_rt1", row(route, map[string]any{"min_jumps": 8.0}), false},
	}
	for _, c := range cases {
		t.Run(c.tool+"/"+c.name, func(t *testing.T) {
			err := asked[c.tool].Check(c.result)
			if c.ok && err != nil {
				t.Errorf("Check rejected a right answer: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("Check accepted a wrong answer")
			}
		})
	}
}

// solToMaia returns a right answer to RT1, with the ship's own figures from
// from. Its route, of two jumps, is not the recorded one: a check must take any
// whole route.
func solToMaia(from string) map[string]any {
	figure := func(name string, value float64, from string) any {
		return map[string]any{"figure": name, "value": value, "from": from}
	}
	return map[string]any{
		"status": "complete", "plot_id": "EXAMPLE-1", "data_source": "Spansh",
		"from_system": "Sol", "to_system": "Maia", "distance_ly": 383.31, "use_neutron_stars": true,
		"settings": map[string]any{
			"refuel_every_scoopable_star": true, "min_fuel_left_t": 0.0, "fsd_injections": "none",
			"already_supercharged": false, "ignore_secondary_stars": false, "route_style": "beam",
		},
		"figures": []any{
			figure("unladen_mass_t", 400, from), figure("fuel_capacity_t", 32, from), figure("optimal_mass_t", 1821.25, from),
			figure("max_fuel_per_jump_t", 5.2, "drive_table"), figure("fuel_power", 2.45, "drive_table"),
			figure("fuel_multiplier", 0.013, "drive_table"), figure("guardian_booster_ly", 10.5, from),
			figure("neutron_boost_factor", 4, "drive_table"), figure("cargo_t", 64, from),
		},
		"drive": "5A SCO", "max_jump_range_ly": 62.35, "full_tank_jump_range_ly": 52.86, "min_jumps": 7.0,
		"jumps": 2.0, "boosted_jumps": 1.0, "injected_jumps": 0.0, "refuel_stops": 1.0, "fuel_used_t": 7.5,
		"plotted_at": "2026-12-26T21:51:52Z",
		"stops": []any{
			map[string]any{"jump": 0.0, "system": "Sol", "to_destination_ly": 383.31, "fuel_left_t": 32.0},
			map[string]any{"jump": 1.0, "system": "Neutron Example", "jump_ly": 50.0, "to_destination_ly": 340.0, "fuel_used_t": 4.5,
				"fuel_left_t": 32.0, "scoopable": true, "refuel_here": true, "supercharge_here": true},
			map[string]any{"jump": 2.0, "system": "Maia", "jump_ly": 340.0, "to_destination_ly": 0.0, "fuel_used_t": 3.0, "fuel_left_t": 29.0},
		},
		"stops_total": 3.0, "page": 0.0,
		"warnings": []any{"The route starts with a full main tank: fill it before leaving."},
	}
}

// withEntry returns a copy of base whose list under key has the changes
// applied to its entry i.
func withEntry(base map[string]any, key string, i int, changes map[string]any) map[string]any {
	list := slices.Clone(base[key].([]any))
	list[i] = row(list[i].(map[string]any), changes)
	return row(base, map[string]any{key: list})
}

// row returns a copy of base with the changes applied; a nil value removes
// the key.
func row(base map[string]any, changes map[string]any) map[string]any {
	r := maps.Clone(base)
	for k, v := range changes {
		if v == nil {
			delete(r, k)
		} else {
			r[k] = v
		}
	}
	return r
}

func result(rows ...map[string]any) map[string]any {
	list := make([]any, len(rows))
	for i, r := range rows {
		list[i] = r
	}
	return map[string]any{"stations": list}
}

func bodies(rows ...map[string]any) map[string]any {
	return map[string]any{"bodies": result(rows...)["stations"]}
}

func systems(rows ...map[string]any) map[string]any {
	return map[string]any{"systems": result(rows...)["stations"]}
}

func stars(rows ...map[string]any) map[string]any {
	return map[string]any{"stars": result(rows...)["stations"]}
}

// TestChecks checks each scenario's Check against answers that are right
// and answers that each break one rule. Rows are built as the JSON of a
// result decodes: numbers are float64 and lists are []any.
func TestChecks(t *testing.T) {
	s1 := map[string]any{"name": "A", "material_trader": "raw", "largest_pad": "large", "kind": "station", "distance_ly": 1.5}
	s2 := map[string]any{"name": "A", "technology_broker": "guardian", "distance_ly": 99.99, "planetary": false, "arrival_ls": 2000.0}
	s3 := map[string]any{"name": "A", "services": []any{"dock", "record_cleaner"}, "kind": "station", "distance_ly": 3.0}
	m1 := map[string]any{"name": "A", "quantity": 1000.0, "distance_ly": 50.0, "market_age_hours": 72.0, "kind": "station", "price_cr": 47000.0}
	m2 := map[string]any{"name": "A", "quantity": 500.0, "distance_ly": 100.0, "largest_pad": "large", "price_cr": 300000.0}
	m3 := map[string]any{"name": "A", "quantity": 200.0, "market_age_hours": 24.0, "distance_ly": 3.9}
	// A row of a rare goods search, and the result that holds such rows.
	rareGood := map[string]any{"commodity": "Example Brandy", "price_cr": 0.0, "supply": 0.0}
	m4 := map[string]any{"name": "A", "kind": "station", "distance_ly": 30.0, "market_age_hours": 720.0, "home_rare_goods": []any{rareGood}}
	rareGoods := func(rows ...map[string]any) map[string]any {
		r := result(rows...)
		r["rare_goods"] = true
		return r
	}
	m5 := map[string]any{"name": "A", "kind": "station", "distance_ly": 0.0, "rare_good": true, "home_station": true, "price_cr": 3500.0, "quantity": 24.0}
	// A station that buys Gold: its row shows the trader it was matched on.
	m6 := map[string]any{"name": "A", "kind": "station", "material_trader": "raw", "distance_ly": 60.0, "market_age_hours": 72.0, "price_cr": 56000.0, "quantity": 2.0}
	// The market of one station in Sol: a commodity wanted and one for
	// sale, in order of category and then name, and the answer that holds
	// them, with Spansh's list of the goods the station prohibits or the
	// note that it has none.
	wantedGood := map[string]any{"commodity": "Example Tea", "category": "Example Foods", "for_sale": false, "wanted": true,
		"buy_price_cr": 0.0, "supply": 0.0, "sell_price_cr": 1500.0, "demand": 2.0}
	goodForSale := map[string]any{"commodity": "Example Ore", "category": "Example Metals", "for_sale": true, "wanted": false,
		"buy_price_cr": 1200.0, "supply": 500.0, "sell_price_cr": 1100.0, "demand": 1.0}
	marketStation := map[string]any{"name": "Daedalus", "system": "Sol", "type": "Orbis Starport", "kind": "station",
		"distance_ly": 0.0, "arrival_ls": 206.8, "largest_pad": "large", "planetary": false}
	stationMarket := func(name string, rows ...map[string]any) map[string]any {
		list := make([]any, len(rows))
		for i, r := range rows {
			list[i] = r
		}
		return map[string]any{
			"reference_system": "Sol", "station": row(marketStation, map[string]any{"name": name}),
			"other_stations_named": 1.0, "market_updated_at": "2026-12-13T11:16:36Z", "market_age_hours": 0.0,
			"commodities": list, "total": float64(len(rows)), "not_traded": 260.0,
			"prohibited_note": "Spansh lists no prohibited goods for this station.", "page": 0.0, "data_source": "Spansh",
		}
	}
	mk1 := stationMarket("Daedalus", wantedGood, goodForSale)
	mk2 := stationMarket("Abraham Lincoln", wantedGood, goodForSale)
	mk2Listed := row(mk2, map[string]any{"prohibited_note": nil, "prohibited_commodities": []any{"Example Narcotics", "Example Slaves"}})

	python := map[string]any{"name": "Python MkII", "price_cr": 67527360.0}
	p1 := map[string]any{"name": "A", "ships": []any{python}, "shipyard_age_days": 30.0, "distance_ly": 0.0}
	fsd := func(class float64, rating string) map[string]any {
		return map[string]any{"name": "Frame Shift Drive", "class": class, "rating": rating, "price_cr": 5103953.0}
	}
	p2 := map[string]any{"name": "A", "modules": []any{fsd(5, "A")}, "outfitting_age_days": 30.0, "distance_ly": 5.97}
	scoop := map[string]any{"name": "Fuel Scoop", "class": 6.0, "rating": "A"}
	life := map[string]any{"name": "Life Support", "class": 5.0, "rating": "D"}
	p3 := map[string]any{"name": "A", "modules": []any{scoop, life}, "largest_pad": "large", "distance_ly": 4.38}
	p4 := map[string]any{"name": "A", "modules": []any{fsd(5, "A")}, "technology_broker": "human", "outfitting_age_days": 30.0, "distance_ly": 16.04}
	// market returns a result whose own commodity is the one given; nil leaves it out.
	market := func(commodity any, rows ...map[string]any) map[string]any {
		r := result(rows...)
		if commodity != nil {
			r["commodity"] = commodity
		}
		return r
	}

	// A station and a fleet carrier that repair ships, a station and a fleet
	// carrier that sell Tritium, and an answer that says how many stations
	// its page looked at and left out.
	carrier := map[string]any{"name": "Example Carrier", "kind": "fleet_carrier",
		"carrier_docking_access": "all", "carrier_record_updated_at": "2026-12-20T09:00:00Z"}
	s10 := map[string]any{"name": "A", "kind": "station", "distance_ly": 0.0, "services": []any{"dock", "repair"}}
	s10Carrier := row(carrier, map[string]any{"distance_ly": 1.5, "services": []any{"repair"}})
	m7 := map[string]any{"name": "A", "kind": "station", "distance_ly": 100.0, "market_age_hours": 720.0, "price_cr": 40000.0, "quantity": 1000.0}
	m7Carrier := row(carrier, map[string]any{"distance_ly": 3.0, "market_age_hours": 1.0, "price_cr": 45000.0, "quantity": 5000.0})
	scanned := func(result map[string]any, scanned, dropped float64) map[string]any {
		return row(result, map[string]any{"stations_scanned": scanned, "stations_dropped": dropped})
	}

	share := func(name string, percent any) map[string]any { return map[string]any{"name": name, "percent": percent} }
	b1 := map[string]any{"name": "A", "landable": true, "distance_ly": 4.38, "materials": []any{share("Polonium", 1.0)}}
	signal := func(kind string, count any) map[string]any { return map[string]any{"kind": kind, "count": count} }
	b2 := map[string]any{"name": "A", "distance_ly": 100.0, "signals": []any{signal("geological", 5.0), signal("biological", 3.0)}}
	ring := func(hotspots ...any) map[string]any {
		return map[string]any{"name": "A Ring", "type": "metallic", "hotspots": hotspots}
	}
	hotspot := func(mineral string, count any) map[string]any {
		return map[string]any{"mineral": mineral, "count": count}
	}
	b3 := map[string]any{"name": "A", "distance_ly": 5.0, "rings": []any{ring(hotspot("Platinum", 2.0), hotspot("Painite", 1.0))}}

	faction := func(state string, active ...any) map[string]any {
		f := map[string]any{"name": "F", "state": state, "influence_percent": 20.0}
		if active != nil {
			f["active_states"] = active
		}
		return f
	}
	y1 := map[string]any{"name": "A", "distance_ly": 4.38, "factions": []any{faction("None"), faction("Boom", "Boom")}}
	y2 := map[string]any{"name": "A", "distance_ly": 49.99, "allegiance": "empire", "security": "high"}
	y3 := map[string]any{"name": "A", "distance_ly": 40.0, "controlling_power": "Jerome Archer", "power_state": "stronghold"}

	t1 := map[string]any{"name": "A", "kind": "neutron_star", "subtype": "Neutron Star", "main_star": true, "scoopable": false, "distance_ly": 174.01}
	t2 := map[string]any{"name": "A", "kind": "white_dwarf", "subtype": "White Dwarf (DA) Star", "main_star": true, "scoopable": false, "distance_ly": 100.0}
	t3 := map[string]any{"name": "A", "kind": "m", "subtype": "M (Red dwarf) Star", "main_star": true, "scoopable": true, "distance_ly": 15.0}

	s4 := map[string]any{"name": "A", "system": "Sol", "distance_ly": 0.0, "services": []any{"dock", "shipyard"}}
	s5 := map[string]any{"name": "Jameson Memorial", "system": "Shinrarta Dezhra", "distance_ly": 0.0, "services": []any{"dock"}}
	b4 := map[string]any{"name": "A", "landable": true, "distance_ly": 5.95, "atmosphere": "No atmosphere", "volcanism": "Major Water Geysers"}
	icyRing := map[string]any{"name": "A Ring", "type": "icy"}
	b5 := map[string]any{"name": "A", "distance_ly": 32.11, "system_power_state": "unoccupied", "system_controlling_power": "Zemina Torval",
		"rings": []any{map[string]any{"name": "B Ring", "type": "metal_rich"}, icyRing}}
	b6 := map[string]any{"name": "A", "distance_ly": 0.0, "system_power_state": "stronghold", "system_controlling_power": "Jerome Archer",
		"rings": []any{icyRing}}
	b7 := map[string]any{"name": "A", "distance_ly": 6.57, "genera": []any{"bacterium", "fungoida", "osseus"}}
	// A body and a star of a sorted search: no property of either shows what
	// it was sorted by but sort_value.
	b9 := map[string]any{"name": "A", "landable": true, "distance_ly": 19.34, "sort_value": 1.067168}
	t4 := map[string]any{"name": "A", "kind": "b", "distance_ly": 39.79, "sort_value": 12.285156}
	y4 := map[string]any{"name": "Achenar", "distance_ly": 0.0, "security": "high", "controlling_power": "A. Lavigny-Duval"}
	y5 := map[string]any{"name": "A", "distance_ly": 99.99, "security": "medium_criminal", "government": "Anarchy"}

	// The rows of a search by a named faction: Mother Gaia present, and in
	// control; and a station of Sol it controls.
	present := map[string]any{"name": "Mother Gaia", "state": "None", "influence_percent": 29.7, "government": "Democracy", "allegiance": "federation"}
	controls := row(present, map[string]any{"controls_system": true})
	otherFaction := map[string]any{"name": "Example Union", "state": "Boom", "influence_percent": 40.0}
	y6 := map[string]any{"name": "Sol", "distance_ly": 0.0, "controlling_faction": "Mother Gaia", "factions": []any{controls}}
	y7 := map[string]any{"name": "Sol", "distance_ly": 0.0, "controlling_faction": "Mother Gaia", "factions": []any{controls}}
	s7 := map[string]any{"name": "Abraham Lincoln", "system": "Sol", "distance_ly": 0.0, "controlling_faction": "Mother Gaia"}
	// A station that prohibits Narcotics, on a planet's surface with its
	// body, and the answer that holds such rows; and a surface station of a
	// criminal government whose record was updated after the window opened.
	s8 := map[string]any{"name": "Example Port", "kind": "station", "type": "Planetary Port", "distance_ly": 10.0,
		"planetary": true, "body": "Example 1 a", "government": "corporate"}
	s9 := map[string]any{"name": "Example Port", "kind": "station", "type": "Planetary Outpost", "distance_ly": 20.0,
		"planetary": true, "body": "Example 1 a", "government": "criminal", "updated_at": "2026-12-10T08:00:00Z"}
	// A search with Mother Gaia absent: a row, and an answer that says how
	// many systems its page looked at and left out.
	y8 := map[string]any{"name": "Alpha Centauri", "distance_ly": 4.38, "controlling_faction": "Example Union"}
	// An unoccupied system that lists Jerome Archer among its Powers.
	y9 := map[string]any{"name": "A", "distance_ly": 26.1, "power_state": "unoccupied",
		"powers":            []any{"Aisling Duval", "Jerome Archer"},
		"conflict_progress": []any{map[string]any{"power": "Jerome Archer", "percent": 65.9}}}
	// A system Jerome Archer does not control, for a pilot pledged to him:
	// undermining, in an answer whose Power the call named.
	y10 := map[string]any{"name": "Alpha Centauri", "distance_ly": 4.38, "controlling_power": "Aisling Duval",
		"power_state": "stronghold", "pledge_role": "undermining"}
	byJerome := func(rows ...map[string]any) map[string]any {
		return row(systems(rows...), map[string]any{"role_power": "Jerome Archer"})
	}
	// An unoccupied system that lists Jerome Archer, with a station that
	// offers a market: acquisition, with the station named.
	y11 := map[string]any{"name": "LHS 3558", "distance_ly": 26.1, "power_state": "unoccupied",
		"powers": []any{"Aisling Duval", "Jerome Archer"}, "pledge_role": "acquisition",
		"matching_station":  map[string]any{"name": "Example Terminal", "arrival_ls": 6.0, "largest_pad": "medium"},
		"matching_stations": 1.0}
	// Sol, controlled by the Power the folder's player is pledged to, in an
	// answer that read the system and the Power from the journal.
	y12 := map[string]any{"name": "Sol", "distance_ly": 0.0, "controlling_power": "Made Up Power",
		"power_state": "stronghold", "pledge_role": "reinforcement"}
	pledgedAnswer := func(rows ...map[string]any) map[string]any {
		return row(systems(rows...), map[string]any{
			"reference_system": "Sol", "reference_is_player_location": true,
			"player_location_seen_at": "2026-12-05T04:11:20Z", "player_location_age_seconds": 600.0,
			"role_power": "Made Up Power", "role_power_is_pledged_power": true, "pledge_as_of": "2026-12-05T04:11:20Z",
		})
	}
	// Sol's own row, marked with its role for Jerome Archer.
	y13 := map[string]any{"name": "Sol", "distance_ly": 0.0, "controlling_power": "Jerome Archer", "power_state": "stronghold",
		"powers": []any{"Aisling Duval", "Jerome Archer"}, "pledge_role": "reinforcement"}
	// A system of a criminal government, in Spansh's own words.
	y14 := map[string]any{"name": "A", "distance_ly": 56.46, "government": "Anarchy", "primary_economy": "Extraction"}

	// The rows of the searches that filter on what a row shows: a surface
	// station of Mercury, a station sorted by its visits, a market with a limit on the price, the station a
	// named rare good comes from, a shipyard with one, a body by its name, a
	// system with a faction of much influence beside one of little, and a
	// system whose matching station is large and near the star.
	s11 := map[string]any{"name": "A", "system": "Sol", "kind": "station", "distance_ly": 0.0, "planetary": true, "body": "Mercury"}
	s12 := map[string]any{"name": "A", "distance_ly": 44.2, "sort_value": 17.0}
	m8 := map[string]any{"name": "A", "kind": "station", "distance_ly": 9.88, "market_age_hours": 72.0, "price_cr": 51000.0, "quantity": 10000.0}
	brandy := map[string]any{"commodity": "Lavian Brandy", "price_cr": 0.0, "supply": 0.0}
	m9 := map[string]any{"name": "A", "kind": "station", "distance_ly": 114.54, "rare_good": true, "home_station": true, "home_rare_goods": []any{brandy}}
	brandyFrom := func(rows ...map[string]any) map[string]any {
		return row(rareGoods(rows...), map[string]any{"commodity": "Lavian Brandy"})
	}
	pythonAt := func(price any) []any {
		return []any{row(map[string]any{"name": "Python"}, map[string]any{"price_cr": price})}
	}
	p5 := map[string]any{"name": "A", "ships": pythonAt(50000000.0), "shipyard_age_days": 30.0, "distance_ly": 8.59}
	b8 := map[string]any{"name": "Shinrarta Dezhra A 1", "system": "Shinrarta Dezhra", "distance_ly": 0.0}
	influence := func(percent any) map[string]any {
		return row(faction("None"), map[string]any{"influence_percent": percent})
	}
	y15 := map[string]any{"name": "A", "distance_ly": 28.03, "factions": []any{influence(30.0), influence(70.0)}}
	largeAt := func(arrival float64, pad string) map[string]any {
		return map[string]any{"name": "Example Terminal", "arrival_ls": arrival, "largest_pad": pad}
	}
	y16 := map[string]any{"name": "A", "distance_ly": 5.95, "matching_station": largeAt(100, "large"), "matching_stations": 1.0}
	y17 := map[string]any{"name": "A", "distance_ly": 5.95, "controlling_power": "Jerome Archer", "power_undermining": 170369.0, "sort_value": 170369.0}
	undermined := func(by float64) map[string]any {
		return map[string]any{"power_undermining": by, "sort_value": by}
	}
	counted := func(scanned, dropped any, rows ...map[string]any) map[string]any {
		r := systems(rows...)
		if scanned != nil {
			r["systems_scanned"] = scanned
		}
		if dropped != nil {
			r["systems_dropped"] = dropped
		}
		return r
	}

	// The factions of one system: Sol's, two of them, the first controlling
	// it.
	solGaia := map[string]any{"name": "Mother Gaia", "influence_percent": 29.7, "state": "None", "controls_system": true}
	solWorkers := map[string]any{"name": "Sol Workers' Party", "influence_percent": 21.0, "state": "Expansion"}
	sf1 := map[string]any{
		"system": "Sol", "controlling_faction": "Mother Gaia", "factions": []any{solGaia, solWorkers},
		"updated_at": "2026-12-12T08:14:50Z", "age_hours": 0.0, "data_source": "Spansh",
	}

	// A distance is one answer, not a list of rows.
	d1 := map[string]any{"from_system": "Sol", "to_system": "Colonia", "distance_ly": 22000.47, "min_jumps": 367.0, "data_source": "Spansh"}
	d2 := map[string]any{"from_system": "Sol", "to_system": "Achenar", "distance_ly": 139.45, "data_source": "Spansh"}

	// The answers of S6 and D3, which started from the player's system in
	// the folder current_system: Sol.
	fromThePlayer := map[string]any{"player_location_seen_at": "2026-12-05T00:10:56Z", "player_location_age_seconds": 50.0}
	s6 := row(result(s1, row(s1, map[string]any{"distance_ly": 2.0})), fromThePlayer)
	s6 = row(s6, map[string]any{"reference_system": "Sol", "reference_is_player_location": true})
	d3 := row(fromThePlayer, map[string]any{
		"from_system": "Sol", "to_system": "Colonia", "distance_ly": 22000.47, "data_source": "Spansh",
		"from_is_player_location": true,
	})

	// The answers of RT1, whose call types every figure, and of RT2, whose
	// start and figures are the player's, in the folder route_ship.
	rt1 := solToMaia("given")
	rt1Settings := rt1["settings"].(map[string]any)
	rt2Ship := map[string]any{"id": 7305.0, "type": "Asp Explorer", "loadout_as_of": "2026-12-26T19:00:16Z",
		"cargo_as_of": "2026-12-26T19:00:12Z", "fuel_scoop_fitted": false}
	rt2 := row(solToMaia("ship"), row(fromThePlayer, map[string]any{
		"from_is_player_location": true, "ship": rt2Ship,
		"warnings": []any{"The route starts with a full main tank: fill it before leaving.", "The ship has no fuel scoop."},
	}))

	// The answer from the stored journal folder commander, as CS1 to CS3
	// share it.
	ship := map[string]any{"type": "Cobra Mk III", "type_code": "cobramkiii", "name": "Example Voyager", "ident": "EX-01", "id": 7.0}
	cs := map[string]any{
		"commander": "Test Pilot", "system": "Sol", "body": "Abraham Lincoln", "station": "Abraham Lincoln", "station_type": "Station",
		"docked": false, "landed": false, "on_foot": true, "ship": ship,
		"credits": 1234567.0, "credits_source": "login", "game_state": "open", "login_in_progress": false,
		"not_known": []any{}, "warnings": []any{},
	}

	// The answers from the stored journal folder loadout, as SL1 to SL4
	// ask it, and from the folder route, as PR1 does.
	drive := map[string]any{
		"slot": "FrameShiftDrive", "code": "int_hyperdrive_size5_class5", "blueprint": "FSD_LongRange", "blueprint_name": "Increased FSD Range", "grade": 5.0,
		"grade_progress_percent": 20.0, "experimental_effect": "Mass Manager", "experimental_effect_code": "special_fsd_heavy",
		"modified_values": []any{map[string]any{"label": "Mass", "value": 26.0}},
	}
	sl1 := map[string]any{"modules": []any{drive}}
	plain := func(slot string) map[string]any { return map[string]any{"slot": slot, "code": "int_made_up"} }
	sl2 := map[string]any{"modules": []any{plain("PowerPlant"), plain("LifeSupport"), plain("FuelTank")}}
	power := map[string]any{"capacity_mw": 15.3, "capacity_source": "table", "draw_mw": 9.75, "draw_retracted_mw": 9.0, "draw_is_stale": false}
	sl3 := map[string]any{"power": power}
	sl4 := map[string]any{"max_jump_range_ly": 38.75, "modules_changed_at": "2026-12-03T19:10:00Z", "loadout_as_of": "2026-12-03T19:00:16Z"}
	sl5 := map[string]any{"rebuy_cost_cr": 1234500.0, "modules_changed_at": "2026-12-03T19:10:00Z", "loadout_as_of": "2026-12-03T19:00:16Z"}
	laser := map[string]any{"slot": "MediumHardpoint1", "code": "hpt_pulselaser_gimbal_medium"}
	cannon := map[string]any{"slot": "MediumHardpoint2", "code": "hpt_multicannon_gimbal_medium", "ammo_in_clip": 90.0, "ammo_in_hopper": 2100.0}
	sl6 := map[string]any{"modules": []any{laser, cannon}, "ammunition_note": "A note."}
	stop := func(system string, scoopable bool) map[string]any {
		return map[string]any{"system": system, "star_class": "M", "scoopable": scoopable}
	}
	pr1 := map[string]any{
		"player_system": "Orange Example", "has_route": true, "on_route": true, "jumps_left": 3.0, "scoopable_stops_left": 1.0,
		"stops": []any{stop("Red Example", true), stop("Neutron Example", false), stop("Dwarf Example", false)},
	}

	// The answers from the stored journal folder materials, as MA1 to MA3 ask
	// it, and from the folder cargo, as CG1 and CG2 do. MA2's counts the one
	// material whose cap is not known.
	material := func(symbol string, category string, grade, count, limit float64) map[string]any {
		return map[string]any{
			"symbol": symbol, "category": category, "grade": grade, "count": count,
			"cap": limit, "room": limit - count, "at_cap": count == limit, "tradeable": true,
		}
	}
	materials := func(rows ...map[string]any) map[string]any {
		return map[string]any{"materials": result(rows...)["stations"], "total_kinds": float64(len(rows))}
	}
	atCap := func(rows ...map[string]any) map[string]any {
		return row(materials(rows...), map[string]any{"left_out_not_known": 1.0})
	}
	arsenic := material("arsenic", "raw", 2, 103, 250)
	iron := material("iron", "raw", 1, 300, 300)
	encryptors := material("adaptiveencryptors", "encoded", 5, 7, 100)
	wake := material("dataminedwake", "encoded", 5, 2, 100)
	item := func(code string, count, stolen float64) map[string]any {
		return map[string]any{"name": code, "code": code, "count": count, "stolen_count": stolen, "for_a_mission": false}
	}
	gold, painite := item("gold", 8, 0), item("painite", 2, 2)
	hauler := map[string]any{"type": "Type-6 Transporter", "id": 12.0}
	cargo := map[string]any{
		"ship":         hauler,
		"cargo_source": "cargo_file", "used_t": 10.0, "capacity_t": 64.0, "room_t": 54.0,
		"items": []any{gold, painite}, "stolen_total": 2.0, "legal_state": "Clean",
	}

	// The answer from the stored journal folder powerplay_cargo, as CG3 asks
	// it.
	marked := func(code string, count float64, powerplay bool) map[string]any {
		return row(item(code, count, 0), map[string]any{"powerplay_good": powerplay})
	}
	restricted, fourGold := marked("restrictedpackage", 6, true), marked("gold", 4, false)
	courier := map[string]any{"type": "Type-6 Transporter", "id": 36.0}
	powerplayCargo := map[string]any{
		"ship":         courier,
		"cargo_source": "cargo_file", "used_t": 10.0, "capacity_t": 32.0, "room_t": 22.0,
		"items": []any{restricted, fourGold}, "stolen_total": 0.0, "powerplay_total": 6.0, "legal_state": "Clean",
	}

	// The answers from the stored journal folder engineers, as EN1 to EN4 ask
	// it.
	engineer := func(name string, rank float64) map[string]any {
		return map[string]any{"name": name, "status": "unlocked", "status_as_of": "2026-12-06T10:00:06Z", "rank": rank, "system": "A", "on_foot": false}
	}
	engineerRows := func(rows ...map[string]any) map[string]any {
		return map[string]any{"engineers": result(rows...)["stations"], "total": float64(len(rows))}
	}
	elvira, felicity, marco := engineer("Elvira Martuuk", 5), engineer("Felicity Farseer", 3), engineer("Marco Qwent", 1)
	offer := func(group string, grade float64) map[string]any {
		return map[string]any{"module_group": group, "max_grade": grade}
	}
	// The answer of EN5: the four engineers who work on shield generators,
	// each with the highest grade they offer on them.
	shieldEngineer := func(name string, grade float64) map[string]any {
		return map[string]any{"name": name, "status": "not_met", "system": "A", "on_foot": false, "offers_max_grade": grade}
	}
	didi, elviraShields := shieldEngineer("Didi Vatermann", 3), row(elvira, map[string]any{"offers_max_grade": 3.0})
	lei, mel := shieldEngineer("Lei Cheung", 5), shieldEngineer("Mel Brandon", 5)
	readAsShields := map[string]any{"offers_read_as": "Shield Generator"}
	en5 := row(engineerRows(didi, elviraShields, lei, mel), readAsShields)
	felicityFull := row(felicity, map[string]any{
		"rank_progress_percent": 62.0, "system": "Deciat", "base": "Farseer Inc",
		"offers":            []any{offer("Thrusters", 3.0), offer("Frame Shift Drive", 5.0)},
		"how_to_raise_rank": "Engineering modules, and selling exploration data.",
	})
	domino := map[string]any{
		"name": "Domino Green", "status": "not_met", "system": "Orishis", "on_foot": true,
		"how_to_raise_rank": "Not known: the source says nothing of it.",
	}
	dweller := map[string]any{
		"name": "The Dweller", "status": "known", "system": "Wyrd", "body": "Wyrd A 2", "base": "Black Hide",
		"how_to_find": "Known from the start.", "how_to_get_invited": "Sell at black markets.", "how_to_unlock": "Pay at the workshop.",
	}

	// A plan's answer: entries, and materials whose shortfall is the need
	// less what is held.
	grades := func(rolls ...float64) []any {
		out := make([]any, len(rolls))
		for i, r := range rolls {
			out[i] = map[string]any{"grade": float64(i + 1), "rolls": r}
		}
		return out
	}
	need := func(symbol string, need, held, short float64) map[string]any {
		return map[string]any{"symbol": symbol, "need": need, "held": held, "shortfall": short}
	}
	plan := func(entries []any, materials ...map[string]any) map[string]any {
		return map[string]any{"entries": entries, "materials": result(materials...)["stations"]}
	}
	fsdEntry := map[string]any{
		"engineer": "Felicity Farseer", "engineer_assumed": true, "estimate": false,
		"starts_at":           map[string]any{"grade": 3.0, "progress_percent": 33.33, "from": "loadout"},
		"grades":              grades(2, 4, 5),
		"experimental_effect": map[string]any{"name": "Mass Manager", "rolls": 1.0},
	}
	// The ship of the folder plan, as a call without ship_id gives it: its
	// type and its id, and neither its name nor its ident.
	tinkerer := map[string]any{"type": "Asp Explorer", "id": 13.0}
	ep1 := row(plan([]any{fsdEntry}, need("arsenic", 5, 2, 3), need("chemicalprocessors", 2, 30, 0)), map[string]any{
		"rolls_total": 12.0, "estimate": false, "ship": tinkerer,
	})
	thrusters := map[string]any{"engineer": "Professor Palin", "engineer_assumed": true, "estimate": false, "grades": grades(1, 2, 3, 4, 5)}
	plant := map[string]any{"engineer": "Hera Tani", "engineer_assumed": true, "estimate": false, "grades": grades(1, 2, 3, 4, 5)}
	ep2 := row(plan([]any{thrusters, plant}, need("arsenic", 9, 2, 7)), map[string]any{
		"rolls_total": 31.0, "estimate": false, "kinds_short": 1.0, "early_move_note": "A note.", "ship": tinkerer,
	})
	// The answers from the stored journal folder engineers, as EP3 and EP5
	// ask it: five grades from rank 3, which rises along the plan, so that
	// none is marked, and for EP5 five more at the rank the first drive leaves.
	markedGrades := func(rolls []float64, marks ...bool) []any {
		out := grades(rolls...)
		for i := range out {
			out[i].(map[string]any)["rank_must_rise_first"] = marks[i]
		}
		return out
	}
	driveEntry := map[string]any{
		"engineer": "Felicity Farseer", "engineer_rank": 3.0, "engineer_assumed": false, "estimate": true,
		"grades": markedGrades([]float64{3, 4, 5, 5, 5}, false, false, false, false, false),
	}
	riseNote := "The totals of this plan are an estimate."
	ep3 := row(plan([]any{driveEntry}), map[string]any{"rolls_total": 22.0, "estimate": true, "rank_rise_note": riseNote})
	firstDrive := row(driveEntry, map[string]any{"label": "first drive"})
	secondDrive := row(driveEntry, map[string]any{
		"label": "second drive", "grades": markedGrades([]float64{1, 2, 3, 4, 5}, false, false, false, false, false),
	})
	ep5 := row(plan([]any{firstDrive, secondDrive}), map[string]any{"rolls_total": 37.0, "estimate": true, "rank_rise_note": riseNote})

	// A trade's answer: its target, and options that each pay with one
	// material.
	option := func(symbol string, grade, pay, receive float64, whole bool) map[string]any {
		return map[string]any{
			"pay":       map[string]any{"name": "A", "symbol": symbol, "grade": grade},
			"pay_count": pay, "receive_count": receive, "gives_whole_count": whole,
			"batch_pay": 6.0, "batch_receive": 1.0, "held": pay, "left_after": 0.0,
		}
	}
	gradeUp, otherGroup := option("hyperspacetrajectories", 4, 60, 10, true), option("adaptiveencryptors", 5, 30, 5, false)
	tradeTarget := map[string]any{"name": "Datamined Wake Exceptions", "symbol": "dataminedwake", "category": "encoded", "grade": 5.0, "held": 0.0, "cap": 100.0, "room": 100.0}
	trade := func(options ...map[string]any) map[string]any {
		return map[string]any{
			"target": tradeTarget, "trader_kind": "encoded", "count_asked": 10.0, "count_planned": 10.0,
			"options": result(options...)["stations"],
		}
	}
	tr1 := trade(gradeUp, otherGroup)
	// The answer of TR2, on the folder plan: no option, since what the plan
	// needs leaves too little of the one material that could pay.
	rhenium := map[string]any{"name": "Rhenium", "symbol": "rhenium", "category": "raw", "grade": 1.0, "held": 0.0, "cap": 300.0, "room": 300.0}
	tr2 := map[string]any{
		"ship": tinkerer, "target": rhenium, "trader_kind": "raw", "count_asked": 3.0, "count_planned": 3.0,
		"no_trade_reason": "nothing_to_pay_with", "options_ruled_out_by_plan": 1.0,
	}
	arsenicPays := map[string]any{
		"pay":       map[string]any{"name": "Arsenic", "symbol": "arsenic", "grade": 2.0},
		"pay_count": 1.0, "receive_count": 3.0, "gives_whole_count": true, "batch_pay": 1.0, "batch_receive": 3.0, "held": 2.0, "left_after": 1.0,
	}

	// The answers of synthesis from the stored journal folder synthesis, as
	// SY1 to SY3 ask them: recipes with their ingredients and times.
	ingredient := func(name string, needed, held float64) map[string]any {
		in := map[string]any{"name": name, "needed": needed, "held": held}
		if held < needed {
			in["missing"] = needed - held
		}
		return in
	}
	recipe := func(kind, grade, effect string, times float64, ingredients ...map[string]any) map[string]any {
		r := map[string]any{"kind": kind, "grade": grade, "times_possible": times, "ingredients": result(ingredients...)["stations"]}
		if effect != "" {
			r["effect"] = effect
		}
		return r
	}
	const unsure = "The sources disagree on the recipe."
	recipes := func(rows ...map[string]any) map[string]any {
		return map[string]any{
			"holdings_as_of": "2026-12-07T18:00:05Z", "changes_since_list": 1.0, "recipes": result(rows...)["stations"],
			"times_possible_note": "A note.", "recipes_note": "A note.", "not_known": []any{}, "warnings": []any{},
		}
	}
	carbon, vanadium, germanium := ingredient("Carbon", 1, 20), ingredient("Vanadium", 1, 12), ingredient("Germanium", 1, 12)
	fsdBasic := recipe("FSD Injection", "basic", "+25% Jump Range", 12, carbon, vanadium, germanium)
	fsdStandard := recipe("FSD Injection", "standard", "+50% Jump Range", 4, carbon, vanadium, germanium,
		ingredient("Cadmium", 1, 4), ingredient("Niobium", 1, 4))
	polonium := ingredient("Polonium", 1, 0)
	fsdPremium := recipe("FSD Injection", "premium", "+100% Jump Range", 0, carbon, germanium,
		ingredient("Arsenic", 1, 9), ingredient("Niobium", 1, 4), ingredient("Yttrium", 1, 2), polonium)
	gaussBasic := row(recipe("Guardian Gauss Cannon Munitions", "basic", "", 2,
		ingredient("Manganese", 3, 7), ingredient("Focus Crystals", 2, 5),
		ingredient("Guardian Power Conduit", 3, 6), ingredient("Guardian Sentinel Wreckage Components", 4, 9)),
		map[string]any{"unsure": unsure})
	gaussStandard := recipe("Guardian Gauss Cannon Munitions", "standard", "+15% Damage Boost", 0,
		ingredient("Manganese", 5, 7), ingredient("Heat Resistant Ceramics", 3, 0))
	gaussPremium := recipe("Guardian Gauss Cannon Munitions", "premium", "+30% Damage Boost", 0,
		ingredient("Manganese", 8, 7), ingredient("Guardian Technology Component", 6, 0))
	iron2, nickel1 := ingredient("Iron", 2, 47), ingredient("Nickel", 1, 30)
	velocity := recipe("High Velocity Munitions", "basic", "", 12, iron2, ingredient("Vanadium", 1, 12))
	lifeSupport := recipe("Life Support", "basic", "100% Refill", 23, iron2, nickel1)
	limpets := recipe("Limpets", "basic", "4 Limpets, Cargo Hold Required", 3, ingredient("Iron", 10, 47), ingredient("Nickel", 10, 30))
	srvRepair := recipe("SRV Repair", "basic", "", 23, iron2, nickel1)
	sy1 := recipes(fsdBasic, fsdStandard, gaussBasic, velocity, lifeSupport, limpets, srvRepair)
	sy2 := row(recipes(fsdBasic, fsdStandard, fsdPremium), map[string]any{"times_possible_note": "A note."})
	gaussWarning := "The server's synthesis table marks the basic recipe of Guardian Gauss Cannon Munitions as in doubt."
	sy3 := row(recipes(gaussBasic, gaussStandard, gaussPremium), map[string]any{"warnings": []any{gaussWarning}})

	// The answer from the stored journal folder ranks, as RK1 asks it: eight
	// rows, combat 3 at 41 percent and trade 6, promoted, at 0.
	rank := func(ladder string, rank float64, name, next string, percent float64) map[string]any {
		return map[string]any{"ladder": ladder, "rank": rank, "name": name, "next_name": next, "at_top": false,
			"progress_percent": percent, "progress_as_of": "2026-12-06T20:00:06Z"}
	}
	combat := rank("combat", 3, "Competent", "Expert", 41)
	tradeRank := row(rank("trade", 6, "Entrepreneur", "Tycoon", 0), map[string]any{"progress_as_of": "2026-12-06T20:20:00Z"})
	otherRanks := []map[string]any{
		rank("exploration", 4, "Trailblazer", "Pathfinder", 10), rank("mercenary", 0, "Defenceless", "Mostly Defenceless", 0),
		rank("exobiologist", 0, "Directionless", "Mostly Directionless", 0), rank("cqc", 0, "Helpless", "Mostly Helpless", 0),
		rank("federation", 0, "None", "Recruit", 0), rank("empire", 0, "None", "Outsider", 0),
	}
	ranks := func(first, second map[string]any, rest ...map[string]any) map[string]any {
		return map[string]any{"ranks": result(append([]map[string]any{first, second}, rest...)...)["stations"], "ranks_as_of": "2026-12-06T20:00:06Z"}
	}
	rk1 := ranks(combat, tradeRank, otherRanks...)

	// The answer from the stored journal folder missions, as MI1 asks it: E,
	// past its expiry; B, a kill mission; Z, with no details; A, taken in the
	// older file; and C, redirected to where it was taken.
	sol := map[string]any{"origin_system": "Sol", "origin_station": "Abraham Lincoln", "wing": false, "details_known": true}
	missionE := row(sol, map[string]any{
		"name": "Courier data to Barnard's Star", "status": "expired", "faction": "Mother Gaia",
		"accepted_at": "2026-12-06T18:12:00Z", "expires_at": "2026-12-07T20:00:00Z",
		"destination_system": "Barnard's Star", "destination_station": "Miller Depot", "reward_cr": 12000.0,
	})
	missionB := row(sol, map[string]any{
		"name": "Kill 12 pirates in Alpha Centauri", "status": "active", "faction": "Sol Workers' Party",
		"accepted_at": "2026-12-07T20:10:00Z", "expires_at": "2026-12-08T03:00:00Z",
		"destination_system": "Alpha Centauri", "reward_cr": 250000.0, "kill_count": 12.0, "target_type": "Pirates",
	})
	missionZ := map[string]any{
		"name": "Mission_Collect", "status": "active", "expires_at": "2026-12-08T20:00:15Z",
		"details_known": false, "details_missing_because": "It is in no journal file on this PC.",
	}
	missionA := row(sol, map[string]any{
		"name": "Deliver 20 units of Gold", "status": "active", "faction": "Mother Gaia",
		"accepted_at": "2026-12-06T18:10:00Z", "expires_at": "2026-12-09T21:00:00Z",
		"destination_system": "Barnard's Star", "destination_station": "Miller Depot", "reward_cr": 50000.0,
		"commodity": "Gold", "count": 20.0,
	})
	missionC := row(sol, map[string]any{
		"name": "Courier data to Wolf 359", "status": "ready_to_hand_in", "faction": "Mother Gaia",
		"accepted_at": "2026-12-07T20:12:00Z", "expires_at": "2026-12-10T21:00:00Z",
		"destination_system": "Sol", "destination_station": "Abraham Lincoln", "reward_cr": 30000.0,
	})
	missionList := func(rows ...map[string]any) map[string]any {
		return map[string]any{"missions": result(rows...)["stations"], "total": float64(len(rows)), "list_as_of": "2026-12-07T20:00:15Z"}
	}
	mi1 := missionList(missionE, missionB, missionZ, missionA, missionC)

	// The answer from the stored journal folder vouchers, as UV1 asks it:
	// Sol Workers' Party's bounty, Mother Gaia's being redeemed, and Sol
	// Constitution Party's combat bond.
	gaiaBounty := map[string]any{"faction": "Mother Gaia", "estimated_cr": 10000.0}
	workersBounty := map[string]any{"faction": "Sol Workers' Party", "estimated_cr": 5000.0}
	constitutionBond := map[string]any{"faction": "Sol Constitution Party", "estimated_cr": 20000.0}
	vouchers := func(bounties, bonds []map[string]any, bountiesCr, bondsCr float64) map[string]any {
		return map[string]any{
			"bounties": result(bounties...)["stations"], "combat_bonds": result(bonds...)["stations"],
			"estimated_bounties_cr": bountiesCr, "estimated_combat_bonds_cr": bondsCr, "estimated_total_cr": bountiesCr + bondsCr,
			"counts_from": "2026-12-06T21:00:00Z", "counts_from_reason": "oldest_journal",
		}
	}
	uv1 := vouchers([]map[string]any{workersBounty}, []map[string]any{constitutionBond}, 5000, 20000)

	// The answer from the stored journal folder fleet, as SS1 asks it: the
	// Type-6 at Hutton Orbital, with the list's quote, then the Cobra the
	// swap stored at Abraham Lincoln, with none; the Asp Explorer flown.
	type6 := map[string]any{
		"type": "Type-6 Transporter", "type_code": "type6", "id": 4.0, "system": "Alpha Centauri", "station": "Hutton Orbital",
		"in_transit": false, "transfer_cost_cr": 12345.0, "transfer_time_s": 600.0, "value_cr": 1000000.0, "hot": false,
	}
	cobra := map[string]any{
		"type": "Cobra Mk III", "type_code": "cobramkiii", "name": "Made Up", "ident": "TP-01", "id": 1.0,
		"system": "Sol", "station": "Abraham Lincoln", "in_transit": false,
	}
	flown := map[string]any{"type": "Asp Explorer", "type_code": "asp", "name": "Made Up Two", "ident": "TP-02", "id": 3.0}
	fleet := func(rows ...map[string]any) map[string]any {
		return map[string]any{
			"ships": result(rows...)["stations"], "flying": flown, "total": float64(len(rows)), "page": 0.0,
			"transfers_quoted_to": map[string]any{"system": "Sol", "station": "Abraham Lincoln"},
			"list_as_of":          "2026-12-04T18:32:00Z", "changes_since_list": 1.0,
		}
	}
	ss1 := fleet(type6, cobra)

	// The answers from the same folder, as SM1 and SM2 ask it: the two 5A
	// drives, the plain one at Hutton Orbital first, of the five modules
	// stored; and with them the 3A fuel scoop, whose station no line names,
	// and the count of the beam laser, whose rating is not known.
	storedDrive := map[string]any{"name": "Frame Shift Drive", "class": 5.0, "rating": "A", "code": "int_hyperdrive_size5_class5", "in_transit": false, "hot": false, "engineering_not_known": false}
	plainDrive := row(storedDrive, map[string]any{"system": "Alpha Centauri", "station": "Hutton Orbital", "transfer_cost_cr": 1500.0, "transfer_time_s": 600.0})
	engineeredDrive := row(storedDrive, map[string]any{
		"system": "Sol", "station": "Abraham Lincoln", "transfer_cost_cr": 0.0, "transfer_time_s": 0.0,
		"blueprint": "FSD_LongRange", "blueprint_name": "Increased FSD Range", "grade": 5.0, "grade_progress_percent": 100.0,
	})
	drives := func(total, stored float64, rows ...map[string]any) map[string]any {
		return map[string]any{"modules": result(rows...)["stations"], "total": total, "stored_total": stored, "page": 0.0}
	}
	sm1 := drives(2, 5, plainDrive, engineeredDrive)
	storedScoop := map[string]any{
		"name": "Fuel Scoop", "class": 3.0, "rating": "A", "code": "int_fuelscoop_size3_class5", "system": "Barnard's Star",
		"transfer_cost_cr": 2500.0, "transfer_time_s": 900.0, "in_transit": false, "hot": false, "engineering_not_known": false,
	}
	// aRated returns an answer of SM2 with the rows given and one module left
	// out as not known.
	aRated := func(total float64, rows ...map[string]any) map[string]any {
		return row(drives(total, 5, rows...), map[string]any{"left_out_not_known": 1.0})
	}
	sm2 := aRated(3, plainDrive, storedScoop, engineeredDrive)

	// The answers from the stored journal folder powerplay, as PP1 and RK2
	// ask it, and from the folder ranks, as PP2 does. The cycle is any week
	// from a Thursday at 07:00 UTC.
	pp1 := map[string]any{
		"pledged": true, "pledge_as_of": "2026-12-10T18:20:00Z", "pledged_power": "Made Up Power",
		"rank": 4.0, "rank_as_of": "2026-12-09T19:00:12Z", "merits": 10650.0, "merits_as_of": "2026-12-10T18:20:00Z",
		"pledged_since": "2026-11-09T19:00:12Z", "next_rank_merits": 15000.0, "merits_to_next_rank": 4350.0,
		"cycle_started": "2026-12-10T07:00:00Z", "cycle_ends": "2026-12-17T07:00:00Z", "merits_this_cycle": 450.0,
		"cycle_merits_counted_from": "2026-12-10T07:00:00Z", "cycle_merits_counted_from_reason": "cycle_start",
		"not_known": []any{}, "warnings": []any{},
	}
	pp2 := map[string]any{
		"pledged": false, "no_powerplay_line_since": "2026-12-06T20:00:00Z", "no_powerplay_line_since_reason": "oldest_journal",
		"cycle_started": "2026-12-03T07:00:00Z", "cycle_ends": "2026-12-10T07:00:00Z", "not_known": []any{}, "warnings": []any{},
	}
	listed := func(parts ...string) []any {
		out := make([]any, len(parts))
		for i, part := range parts {
			out[i] = map[string]any{"part": part, "why": "A reason."}
		}
		return out
	}
	standing := func(superpower string, value float64, word string) map[string]any {
		return map[string]any{"superpower": superpower, "value": value, "standing": word}
	}
	federation, empire := standing("federation", 35, "friendly"), standing("empire", 12.5, "cordial")
	alliance, independent := standing("alliance", -50, "unfriendly"), standing("independent", 0.5, "neutral")
	reputation := func(rows ...map[string]any) map[string]any {
		return row(rk1, map[string]any{"reputation": result(rows...)["stations"], "reputation_as_of": "2026-12-10T18:00:06Z"})
	}
	rk2 := reputation(federation, empire, alliance, independent)

	// The answers from the stored journal folder powerplay, as PO1 asks it;
	// from the folder unoccupied, as PO2 does; and from the folder
	// commander, as PO3 does.
	systemFaction := func(name string, influence float64, controls bool, pending ...any) map[string]any {
		if pending == nil {
			pending = []any{}
		}
		return map[string]any{
			"name": name, "influence": influence, "controls_system": controls,
			"active_states": []any{}, "pending_states": pending, "recovering_states": []any{},
		}
	}
	gaia := systemFaction("Mother Gaia", 0.55, true)
	constitution := systemFaction("Sol Constitution Party", 0.3, false, "Boom")
	workers := systemFaction("Sol Workers' Party", 0.15, false)
	side := func(name string) map[string]any { return map[string]any{"name": name} }
	war := map[string]any{"type": "war", "status": "active", "faction_1": side("Mother Gaia"), "faction_2": side("Sol Constitution Party")}
	controlled := map[string]any{
		"state": "Fortified", "controlling_power": "Made Up Power", "powers": []any{"Made Up Power", "Another Made Up Power"},
		"conflict_progress": []any{}, "pledged_power": "Made Up Power", "controlled_by_pledged_power": true, "pledged_power_present": true,
	}
	politics := func(powerplay map[string]any, factions []any, conflicts ...any) map[string]any {
		out := map[string]any{
			"system": "Sol", "controlling_faction": "Mother Gaia", "factions": factions, "conflicts": append([]any{}, conflicts...),
			"not_known": []any{}, "warnings": []any{},
		}
		if powerplay != nil {
			out["powerplay"] = powerplay
		}
		return out
	}
	po1 := politics(controlled, []any{gaia, constitution, workers}, war)
	progress := func(power string, p float64) map[string]any { return map[string]any{"power": power, "progress": p} }
	unoccupied := map[string]any{
		"state": "Unoccupied", "powers": []any{"Another Made Up Power", "Made Up Power"},
		"conflict_progress":           []any{progress("Another Made Up Power", 0.5), progress("Made Up Power", 0.25)},
		"pledged_power":               "Made Up Power",
		"controlled_by_pledged_power": false, "pledged_power_present": true,
	}
	po2 := row(politics(unoccupied, []any{systemFaction("Alpha Centauri Inc", 0.6, true)}), map[string]any{"system": "Alpha Centauri"})
	po3 := map[string]any{"system": "Sol", "factions": []any{}, "conflicts": []any{}, "not_known": []any{}, "warnings": []any{}}

	// The answers from the stored journal folder signals, as SG1 asks it and
	// as SG2 does, with its filter; and from the folder commander, as SG3
	// does.
	signalRow := func(kind string, name any, count float64) map[string]any {
		r := map[string]any{"type": kind, "count": count, "first_listed": "2026-12-08T19:30:00Z", "last_listed": "2026-12-08T19:50:00Z"}
		if name != nil {
			r["name"] = name
		}
		return r
	}
	signalSource := func(expires string, expired bool, more map[string]any) map[string]any {
		return row(signalRow("USS", "Unidentified signal source", 1), row(map[string]any{"expires_at": expires, "expired": expired}, more))
	}
	byPower := signalSource("2026-12-08T21:25:00Z", false, map[string]any{"spawning_power": "Made Up Power", "opposing_power": "Another Made Up Power"})
	byState := signalSource("2026-12-08T21:30:00Z", false, map[string]any{
		"spawning_faction": "Made Up Signal Faction", "spawning_state": "This made up faction is in a made up boom.",
	})
	ranOut := signalSource("2026-12-08T19:50:00Z", true, map[string]any{"spawning_faction": "Made Up Signal Faction", "spawning_state": "None"})
	laveStation := signalRow("StationCoriolis", "Lave Station", 1)
	extraction := signalRow("ResourceExtraction", "Resource Extraction Site [Low]", 2)
	conflict := signalRow("Combat", "Conflict Zone [Low Intensity]", 3)
	fleetCarriers := signalRow("FleetCarrier", nil, 3)
	signalsOf := func(rows ...map[string]any) map[string]any {
		return map[string]any{
			"system": "Lave", "listed_since": "2026-12-08T19:30:00Z", "signals_as_of": "2026-12-08T20:00:00Z",
			"signals": result(rows...)["stations"], "signals_total": float64(len(rows)), "total": float64(len(rows)), "page": 0.0,
			"not_known": []any{}, "warnings": []any{},
		}
	}
	laveRows := func(sources ...map[string]any) []map[string]any {
		return append([]map[string]any{
			laveStation, signalRow("Installation", "Made Up Installation", 1), signalRow("NavBeacon", "Nav Beacon", 1),
			extraction, conflict, signalRow("Combat", "Power Conflict Zone [Medium Intensity]", 1),
			fleetCarriers, signalRow("SquadronCarrier", nil, 1),
		}, sources...)
	}
	sg1 := signalsOf(laveRows(byPower, byState, ranOut)...)
	// lave returns SG1's answer with the rows of Lave changed.
	lave := func(change func(rows []map[string]any) []map[string]any) map[string]any {
		return row(sg1, map[string]any{"signals": result(change(laveRows(byPower, byState, ranOut))...)["stations"]})
	}
	sg2 := row(signalsOf(byPower, byState, ranOut), map[string]any{"signals_total": 11.0})
	sg3 := map[string]any{
		"system": "Sol", "listed_since": "2026-12-02T09:00:05Z", "signals": []any{}, "signals_total": 0.0, "total": 0.0, "page": 0.0,
		"not_known": []any{}, "warnings": []any{},
	}

	// The answers from the stored journal folders crimes, as LS1 asks it,
	// and crimes_new_form, as LS2 does.
	crimeRow := func(faction, system string, cr, crimes float64, latest string) map[string]any {
		return map[string]any{
			"faction": faction, "system": system, "estimated_cr": cr, "crimes": crimes,
			"latest_crime_at": latest, "game_version": "4.4.2.1",
		}
	}
	gaiaFine := crimeRow("Mother Gaia", "Sol", 500, 1, "2026-12-09T18:05:00Z")
	workersThere := crimeRow("Sol Workers' Party", "Alpha Centauri", 4000, 1, "2026-12-09T18:20:00Z")
	workersHere := crimeRow("Sol Workers' Party", "Sol", 3000, 2, "2026-12-09T18:10:00Z")
	constitutionBounties := crimeRow("Sol Constitution Party", "Alpha Centauri", 4000, 2, "2026-12-09T18:24:00Z")
	payment := map[string]any{
		"line": "PayFines", "written_at": "2026-12-09T18:35:00Z", "system": "Alpha Centauri", "game_version": "4.4.2.1",
		"jurisdiction": "Alpha Centauri Inc", "all_fines": false,
	}
	crimes := func(fines, bounties, records []map[string]any) map[string]any {
		return map[string]any{
			"counts_from": "2026-12-09T18:00:00Z", "counts_from_reason": "oldest_journal",
			"fines": result(fines...)["stations"], "bounties_on_player": result(bounties...)["stations"],
			"crime_records": result(records...)["stations"], "not_known": []any{}, "warnings": []any{},
		}
	}
	withSums := func(answer map[string]any, fines, bounties float64) map[string]any {
		return row(answer, map[string]any{
			"estimated_fines_cr": fines, "estimated_bounties_on_player_cr": bounties, "estimated_owed_cr": fines + bounties,
		})
	}
	ls1 := row(withSums(crimes([]map[string]any{gaiaFine}, []map[string]any{workersThere, workersHere}, []map[string]any{payment}), 500, 7000),
		map[string]any{"payments_matching_nothing": 1.0})
	record := func(line, written, system, kind, name string, figures map[string]any) map[string]any {
		return row(map[string]any{
			"line": line, "written_at": written, "system": system, "game_version": "4.5.0.0",
			"jurisdiction_type": kind, "jurisdiction": name,
		}, figures)
	}
	payoff := record("CrimeBountyPayoff", "2026-12-10T20:30:00Z", "Alpha Centauri", "Faction", "Made Up Syndicate", map[string]any{"bounty": 1000.0, "fine": 0.0})
	cartel := record("CommitCrime", "2026-12-10T20:20:00Z", "Alpha Centauri", "Faction", "Made Up Cartel",
		map[string]any{"fine": 300.0, "bounty": 0.0, "confirmed": true})
	confirm := record("CrimeConfirm", "2026-12-10T20:08:00Z", "Sol", "Faction", "Made Up Syndicate",
		map[string]any{"confirmed_bounty": 1000.0, "confirmed_fine": 0.0})
	syndicate := record("CommitCrime", "2026-12-10T20:05:00Z", "Sol", "Faction", "Made Up Syndicate",
		map[string]any{"fine": 0.0, "bounty": 1000.0, "confirmed": false})
	powerRecord := record("CommitCrime", "2026-12-10T20:05:00Z", "Sol", "Power", "Made Up Power",
		map[string]any{"fine": 0.0, "bounty": 500.0, "confirmed": false})
	newForm := func(records ...map[string]any) map[string]any {
		return row(crimes(nil, nil, records), map[string]any{"counts_from": "2026-12-10T20:00:00Z", "not_known": listed("estimated_owed_cr")})
	}
	ls2 := newForm(payoff, cartel, confirm, syndicate, powerRecord)

	// The answers from the stored journal folder market_trades, as TL1 asks
	// it with no filter, TL2 with only smuggled and TL3 with the commodity
	// narcotics.
	placed := func(station, system, government, security string) map[string]any {
		return map[string]any{"station": station, "system": system, "station_government": government, "system_security": security}
	}
	hutton := placed("Hutton Orbital", "Alpha Centauri", "Corporate", "Medium Security")
	jameson := placed("Jameson Memorial", "Shinrarta Dezhra", "Criminal", "Medium Criminal")
	laveStationAt := placed("Lave Station", "Lave", "Anarchy", "Low Security")
	lincoln := placed("Abraham Lincoln", "Sol", "Democracy", "High Security")
	marketTrade := func(at, kind, name, code string, count, price float64, place, more map[string]any) map[string]any {
		r := map[string]any{
			"traded_at": at, "kind": kind, "commodity": name, "commodity_code": code,
			"count": count, "price_cr": price, "total_cr": count * price,
		}
		return row(row(r, place), more)
	}
	smuggled := map[string]any{"black_market": true, "illegal": true}
	sold := func(paid, profit float64, marks map[string]any) map[string]any {
		return row(map[string]any{"avg_price_paid_cr": paid, "profit_cr": profit}, marks)
	}
	goldElsewhere := marketTrade("2026-12-10T18:26:00Z", "sell", "Gold", "gold", 2, 9500,
		map[string]any{"system": "Alpha Centauri", "system_security": "Medium Security"}, sold(9000, 1000, nil))
	narcoticsNamed := marketTrade("2026-12-10T18:24:00Z", "sell", "Narcotics", "basicnarcotics", 4, 4500, hutton, sold(2000, 10000, smuggled))
	narcoticsUnnamed := marketTrade("2026-12-10T18:22:00Z", "sell", "Narcotics", "basicnarcotics", 4, 5000, hutton, sold(2000, 12000, smuggled))
	narcoticsBought := marketTrade("2026-12-10T18:06:00Z", "buy", "Narcotics", "basicnarcotics", 8, 2000, jameson, nil)
	weaponsStolen := marketTrade("2026-12-10T18:05:00Z", "sell", "Personal Weapons", "personalweapons", 3, 4000, jameson,
		map[string]any{"avg_price_paid_cr": 0.0, "not_bought": true, "stolen": true})
	battleSold := marketTrade("2026-12-08T18:23:00Z", "sell", "Battle Weapons", "battleweapons", 4, 9000, laveStationAt, sold(7000, 8000, smuggled))
	goldSold := marketTrade("2026-12-08T18:22:00Z", "sell", "Gold", "gold", 10, 10000, laveStationAt, sold(9000, 10000, nil))
	battleBought := marketTrade("2026-12-08T18:06:00Z", "buy", "Battle Weapons", "battleweapons", 4, 7000, lincoln, nil)
	goldBought := marketTrade("2026-12-08T18:05:00Z", "buy", "Gold", "gold", 10, 9000, lincoln, nil)
	figures := func(f ...float64) map[string]any {
		return map[string]any{
			"buys": f[0], "sales": f[1], "bought_t": f[2], "cost_cr": f[3], "sold_t": f[4], "revenue_cr": f[5],
			"profit_cr": f[6], "sold_not_bought_t": f[7], "revenue_not_bought_cr": f[8],
		}
	}
	totals := func(trades float64, f ...float64) map[string]any {
		return row(figures(f...), map[string]any{"trades": trades})
	}
	commodity := func(name, code, last string, f ...float64) map[string]any {
		return row(figures(f...), map[string]any{"commodity": name, "commodity_code": code, "last_traded_at": last})
	}
	narcoticsPrice := row(hutton, map[string]any{
		"commodity": "Narcotics", "commodity_code": "basicnarcotics", "price_cr": 4500.0, "sold_at": "2026-12-10T18:24:00Z",
		"black_market": true, "illegal": true, "sales": 2.0,
	})
	weaponsPrice := row(jameson, map[string]any{
		"commodity": "Personal Weapons", "commodity_code": "personalweapons", "price_cr": 4000.0, "sold_at": "2026-12-10T18:05:00Z",
		"stolen": true, "sales": 1.0,
	})
	battlePrice := row(laveStationAt, map[string]any{
		"commodity": "Battle Weapons", "commodity_code": "battleweapons", "price_cr": 9000.0, "sold_at": "2026-12-08T18:23:00Z",
		"black_market": true, "illegal": true, "sales": 1.0,
	})
	list := func(rows ...map[string]any) []any { return result(rows...)["stations"].([]any) }
	tradeLog := func(trades []map[string]any, sums map[string]any, commodities, prices []map[string]any) map[string]any {
		return map[string]any{
			"counts_from": "2026-12-08T18:00:00Z", "counts_from_reason": "oldest_journal",
			"trades": list(trades...), "total": float64(len(trades)), "page": 0.0, "totals": sums,
			"commodity_totals": list(commodities...), "latest_smuggling_prices": list(prices...),
			"not_known": []any{}, "warnings": []any{},
		}
	}
	tl1Trades := []map[string]any{
		goldElsewhere, narcoticsNamed, narcoticsUnnamed, narcoticsBought, weaponsStolen, battleSold, goldSold, battleBought, goldBought,
	}
	tl1Sums := totals(9, 3, 6, 22, 134000, 24, 193000, 41000, 3, 12000)
	tl1Commodities := []map[string]any{
		commodity("Gold", "gold", "2026-12-10T18:26:00Z", 1, 2, 10, 90000, 12, 119000, 11000, 0, 0),
		commodity("Narcotics", "basicnarcotics", "2026-12-10T18:24:00Z", 1, 2, 8, 16000, 8, 38000, 22000, 0, 0),
		commodity("Personal Weapons", "personalweapons", "2026-12-10T18:05:00Z", 0, 1, 0, 0, 0, 0, 0, 3, 12000),
		commodity("Battle Weapons", "battleweapons", "2026-12-08T18:23:00Z", 1, 1, 4, 28000, 4, 36000, 8000, 0, 0),
	}
	tl1Prices := []map[string]any{narcoticsPrice, weaponsPrice, battlePrice}
	tl1 := tradeLog(tl1Trades, tl1Sums, tl1Commodities, tl1Prices)
	// tl1With returns TL1's answer with the trades given in place of its
	// own, and the other changes of the answer.
	tl1With := func(trades []map[string]any, changes map[string]any) map[string]any {
		return row(tradeLog(trades, tl1Sums, tl1Commodities, tl1Prices), changes)
	}
	tl2Commodities := []map[string]any{
		commodity("Narcotics", "basicnarcotics", "2026-12-10T18:24:00Z", 0, 2, 0, 0, 8, 38000, 22000, 0, 0),
		commodity("Personal Weapons", "personalweapons", "2026-12-10T18:05:00Z", 0, 1, 0, 0, 0, 0, 0, 3, 12000),
		commodity("Battle Weapons", "battleweapons", "2026-12-08T18:23:00Z", 0, 1, 0, 0, 4, 36000, 8000, 0, 0),
	}
	tl2Sums := totals(4, 0, 4, 0, 0, 12, 74000, 30000, 3, 12000)
	tl2 := tradeLog([]map[string]any{narcoticsNamed, narcoticsUnnamed, weaponsStolen, battleSold}, tl2Sums, tl2Commodities, tl1Prices)
	tl3Sums := totals(3, 1, 2, 8, 16000, 8, 38000, 22000, 0, 0)
	tl3Commodities := []map[string]any{tl1Commodities[1]}
	tl3 := tradeLog([]map[string]any{narcoticsNamed, narcoticsUnnamed, narcoticsBought}, tl3Sums, tl3Commodities, tl1Prices[:1])

	// The answers from the stored journal folder exobiology, as EX1 asks it
	// with no filter, EX2 with unsold_only, EX3 of Alpha Centauri, EX4 of
	// mars, Titan and Pluto, and EX5 of Mars, Ganymede and Callisto.
	organism := func(genus, species, progress string, value float64, more map[string]any) map[string]any {
		s := map[string]any{"genus": genus, "species": species, "variant": species + " - Grey", "progress": progress}
		if value > 0 {
			s["base_value_cr"] = value
		}
		return row(s, more)
	}
	notSold := map[string]any{"sold": false}
	tectonicas := organism("Stratum", "Stratum Tectonicas", "sampled_twice", 19010800, nil)
	biconcavis := organism("Concha", "Concha Biconcavis", "analysed", 19010800,
		map[string]any{"sold": false, "value_unsure": "Most sources give 19,010,800 credits, and two give 16,777,215."})
	prima := organism("Exampla", "Exampla Prima", "analysed", 0, notSold)
	titanAurasus := organism("Bacterium", "Bacterium Aurasus", "analysed", 1000000, notSold)
	marsAurasus := organism("Bacterium", "Bacterium Aurasus", "analysed", 1000000, map[string]any{
		"sold": true, "sold_at": "2026-12-10T18:12:00Z", "sale_value_cr": 1000000.0, "sale_bonus_cr": 4000000.0,
	})
	setisis := organism("Fungoida", "Fungoida Setisis", "dropped", 1670100, nil)
	fractus := organism("Osseus", "Osseus Fractus", "analysed", 4027800, notSold)
	names := func(n ...string) []any {
		out := make([]any, len(n))
		for i, s := range n {
			out[i] = s
		}
		return out
	}
	// The answers of career_statistics and faction_reputation on the folder
	// career, its values written out again.
	section := func(name string, figures map[string]any) map[string]any {
		return map[string]any{"section": name, "figures": figures}
	}
	bank := section("Bank_Account", map[string]any{"Current_Wealth": 987654321.0, "MercCoins_Current": 60.0})
	combatSection := section("Combat", map[string]any{"Bounties_Claimed": 12.0, "Bounty_Hunting_Profit": 250000.5})
	madeUp := section("Example_Section", map[string]any{"Example_Figure": 7.0})
	exploration := section("Exploration", map[string]any{"Systems_Visited": 345.0, "Greatest_Distance_From_Start": 2345.678912})
	noFigures := row(section("Unread_Nested", map[string]any{}), map[string]any{"not_shown": 2.0})
	career := func(sections ...map[string]any) map[string]any {
		return map[string]any{
			"as_of": "2026-12-11T18:00:15Z", "statistics_as_of": "2026-12-11T18:00:07Z", "statistics": list(sections...),
			"values_outside_sections": 1.0, "not_known": []any{},
		}
	}
	sectionNames := names("Bank_Account", "Combat", "Example_Section", "Exploration", "Unread_Nested")
	st1 := row(career(exploration), map[string]any{"sections_not_found": names()})
	st2 := career(bank, combatSection, madeUp, exploration, noFigures)
	st3 := row(career(bank), map[string]any{"sections_not_found": names("Piracy"), "section_names": sectionNames})

	const solSeen, centauriSeen = "2026-12-09T19:20:00Z", "2026-12-11T18:00:10Z"
	inSol := func(name string, reputation float64) map[string]any {
		return map[string]any{"faction": name, "reputation": reputation, "system": "Sol", "seen_at": solSeen}
	}
	inCentauri := func(name string, reputation float64) map[string]any {
		return map[string]any{"faction": name, "reputation": reputation, "system": "Alpha Centauri", "seen_at": centauriSeen}
	}
	gaia, league, miners := inSol("Mother Gaia", 62.5), inCentauri("Example Centauri League", 35), inSol("Example Miners Union", 35)
	traders, corsairs := inCentauri("Example Traders Guild", 20.25), inSol("Example Corsairs", -12.5)
	dockWorkers := inCentauri("Example Dock Workers", 0)
	reputations := func(factions ...map[string]any) map[string]any {
		return map[string]any{
			"as_of": "2026-12-11T18:00:15Z", "counts_from": "2026-12-09T19:00:00Z", "counts_from_reason": "oldest_journal",
			"faction_records": list(factions...), "total": float64(len(factions)), "page": 0.0, "not_known": []any{},
		}
	}
	fr1 := row(reputations(gaia), map[string]any{"not_seen": names()})
	fr2 := row(reputations(gaia, league, miners, traders, corsairs), map[string]any{"at_zero": 2.0})
	fr3 := row(reputations(gaia, dockWorkers), map[string]any{"not_seen": names("Example Nomads")})
	fr4 := row(reputations(miners, traders), map[string]any{"total": 5.0, "page": 1.0, "next_page": 2.0, "at_zero": 2.0})

	// body returns a record of body_records; notAnalysed nil leaves
	// genera_not_analysed out.
	body := func(system, name string, mapped bool, genera, notAnalysed []any, species ...map[string]any) map[string]any {
		r := map[string]any{"system": system, "body": name, "mapped": mapped, "genera": genera, "species": list(species...)}
		if notAnalysed != nil {
			r["genera_not_analysed"] = notAnalysed
		}
		return r
	}
	bodyB2 := body("Alpha Centauri", "Alpha Centauri B 2", false, names(), nil, tectonicas)
	bodyA1 := body("Alpha Centauri", "Alpha Centauri A 1", true, names("Concha", "Stratum", "Exampla"), names("Stratum"), prima, biconcavis)
	titan := body("Sol", "Titan", true, names("Bacterium"), names(), titanAurasus)
	mars := body("Sol", "Mars", true, names("Bacterium", "Fungoida", "Osseus", "Stratum"), names("Fungoida", "Stratum"), fractus, setisis, marsAurasus)
	callisto := body("Sol", "Callisto", true, names("Bacterium", "Fonticulua"), names("Bacterium", "Fonticulua"))
	europa := body("Sol", "Europa", true, names("Tussock"), names("Tussock"))
	ganymede := body("Sol", "Ganymede", true, names(), names())
	unsold := func(species, value, notKnown, unsure float64) map[string]any {
		return map[string]any{"species": species, "base_value_cr": value, "values_not_known": notKnown, "values_unsure": unsure}
	}
	unmatched := map[string]any{"items": 1.0, "value_cr": 5853800.0, "bonus_cr": 0.0}
	exobiology := func(sums map[string]any, records ...map[string]any) map[string]any {
		return map[string]any{
			"counts_from": "2026-12-08T18:00:00Z", "counts_from_reason": "oldest_journal",
			"body_records": list(records...), "total": float64(len(records)), "page": 0.0,
			"unsold": sums, "unmatched_sales": unmatched, "not_known": []any{}, "warnings": []any{},
			"as_of": "2026-12-10T18:43:00Z",
		}
	}
	ex1Unsold := unsold(4, 24038600, 1, 1)
	// removed is what the death took out on Europa, which EX1 and EX2 give
	// and no question that leaves Europa out does; removedWith is the same
	// with a change.
	removed := map[string]any{"species": 1.0, "base_value_cr": 5853800.0, "last_death_at": "2026-12-08T18:10:00Z"}
	removedWith := func(change map[string]any) map[string]any {
		return map[string]any{"removed_by_deaths": row(removed, change)}
	}
	// ex1With returns EX1's answer with the records given in place of its
	// own.
	ex1With := func(records ...map[string]any) map[string]any {
		return row(exobiology(ex1Unsold, records...), removedWith(nil))
	}
	ex1 := ex1With(bodyB2, bodyA1, titan, mars, callisto, europa)
	ex2 := ex1With(
		row(bodyA1, map[string]any{"species": list(prima, biconcavis)}),
		row(titan, map[string]any{"species": list(titanAurasus)}),
		row(mars, map[string]any{"species": list(fractus)}))
	ex3 := exobiology(unsold(2, 19010800, 1, 1), bodyB2, bodyA1)
	ex4 := row(exobiology(unsold(2, 5027800, 0, 0), titan, mars), map[string]any{"no_record": names("Pluto")})
	ex5 := row(exobiology(unsold(1, 4027800, 0, 0), mars, callisto, ganymede), map[string]any{"no_record": names()})

	// The answers from the stored journal folder hangar: the Asp Explorer in
	// storage, as SL7 asks ship_loadout of it and EP4 engineering_plan; and
	// stored_ships, as SS2 asks it.
	storedAsp := map[string]any{"type": "Asp Explorer", "type_code": "asp", "name": "Example Stowaway", "ident": "EX-21", "id": 21.0}
	flownPython := map[string]any{"type": "Python", "type_code": "python", "name": "Example Flagship", "ident": "EX-22", "id": 22.0}
	hangarDrive := map[string]any{
		"slot": "FrameShiftDrive", "code": "int_hyperdrive_size5_class5", "blueprint": "FSD_LongRange", "blueprint_name": "Increased FSD Range",
		"grade": 4.0, "grade_progress_percent": 25.0,
	}
	sl7 := map[string]any{
		"ship": storedAsp, "ship_in_storage": true, "modules": []any{plain("PowerPlant"), hangarDrive},
		"loadout_as_of": "2026-12-08T18:00:16Z", "modules_changed_at": "2026-12-08T18:10:00Z",
		"power": map[string]any{"capacity_mw": 15.3, "capacity_source": "table"}, "rebuy_cost_cr": 1765000.0,
		"not_known": listed("power.draw_mw"),
	}
	storedEntry := map[string]any{
		"engineer": "Felicity Farseer", "engineer_assumed": true, "estimate": false,
		"starts_at": map[string]any{"grade": 4.0, "progress_percent": 25.0, "from": "loadout"},
		"grades": []any{
			map[string]any{"grade": 4.0, "rolls": 3.0},
			map[string]any{"grade": 5.0, "rolls": 5.0},
		},
	}
	ep4 := row(plan([]any{storedEntry}, need("arsenic", 5, 4, 1)), map[string]any{
		"rolls_total": 8.0, "estimate": false, "ship": storedAsp, "ship_in_storage": true, "loadout_as_of": "2026-12-08T18:00:16Z",
	})
	hangarAsp := row(storedAsp, map[string]any{
		"system": "Sol", "station": "Abraham Lincoln", "in_transit": false,
		"rebuy_cost_cr": 1765000.0, "rebuy_as_of": "2026-12-08T18:00:16Z",
	})
	hangarType6 := map[string]any{
		"type": "Type-6 Transporter", "type_code": "type6", "id": 23.0, "system": "Alpha Centauri", "station": "Hutton Orbital",
		"in_transit": false, "transfer_cost_cr": 23456.0, "transfer_time_s": 900.0, "value_cr": 1000000.0,
	}
	hangar := func(rows ...map[string]any) map[string]any {
		return map[string]any{
			"ships": result(rows...)["stations"], "flying": flownPython, "total": float64(len(rows)), "page": 0.0,
			"not_known": listed("ships[].rebuy_cost_cr"),
		}
	}
	ss2 := hangar(hangarType6, hangarAsp)

	cases := []struct {
		id     string
		name   string
		result map[string]any
		ok     bool
	}{
		{"SL7", "right", sl7, true},
		{"SL7", "the_ship_flown", row(sl7, map[string]any{"ship": flownPython}), false},
		{"SL7", "not_said_to_be_in_storage", row(sl7, map[string]any{"ship_in_storage": nil}), false},
		{"SL7", "storage_said_false", row(sl7, map[string]any{"ship_in_storage": false}), false},
		{"SL7", "roll_not_applied", row(sl7, map[string]any{"modules": []any{row(hangarDrive, map[string]any{"grade": 3.0, "grade_progress_percent": 100.0})}}), false},
		{"SL7", "other_blueprint", row(sl7, map[string]any{"modules": []any{row(hangarDrive, map[string]any{"blueprint": "FSD_FastBoot"})}}), false},
		{"SL7", "a_module_figure", row(sl7, map[string]any{"modules": []any{row(hangarDrive, map[string]any{"power_mw": 0.5})}}), false},
		{"SL7", "no_change_said", row(sl7, map[string]any{"modules_changed_at": nil}), false},
		{"SL7", "no_loadout_time", row(sl7, map[string]any{"loadout_as_of": nil}), false},
		{"SL7", "a_draw", row(sl7, map[string]any{"power": map[string]any{"capacity_mw": 15.3, "capacity_source": "table", "draw_mw": 9.75}}), false},
		{"SL7", "a_stale_flag", row(sl7, map[string]any{"power": map[string]any{"capacity_mw": 15.3, "capacity_source": "table", "draw_is_stale": false}}), false},
		{"SL7", "the_flown_ships_capacity", row(sl7, map[string]any{"power": map[string]any{"capacity_mw": 22.5, "capacity_source": "table"}}), false},
		{"SL7", "draw_not_listed", row(sl7, map[string]any{"not_known": []any{}}), false},
		{"SL7", "the_flown_ships_rebuy", row(sl7, map[string]any{"rebuy_cost_cr": 2860000.0}), false},

		{"EP4", "right", ep4, true},
		{"EP4", "from_nothing", row(ep4, map[string]any{"entries": []any{row(storedEntry, map[string]any{
			"starts_at": map[string]any{"grade": 1.0, "from": "nothing"}, "grades": grades(1, 2, 3, 4, 5)})}}), false},
		{"EP4", "grade_4_in_full", row(ep4, map[string]any{"entries": []any{row(storedEntry, map[string]any{
			"grades": []any{map[string]any{"grade": 4.0, "rolls": 4.0}, map[string]any{"grade": 5.0, "rolls": 5.0}}})}}), false},
		{"EP4", "entry_an_estimate", row(ep4, map[string]any{"entries": []any{row(storedEntry, map[string]any{"estimate": true})}}), false},
		{"EP4", "plan_an_estimate", row(ep4, map[string]any{"estimate": true}), false},
		{"EP4", "with_a_rank_rise_note", row(ep4, map[string]any{"rank_rise_note": "A note."}), false},
		{"EP4", "other_total", row(ep4, map[string]any{"rolls_total": 9.0}), false},
		{"EP4", "the_ship_flown", row(ep4, map[string]any{"ship": flownPython}), false},
		{"EP4", "no_ship", row(ep4, map[string]any{"ship": nil}), false},
		{"EP4", "not_said_to_be_in_storage", row(ep4, map[string]any{"ship_in_storage": nil}), false},
		{"EP4", "no_loadout_time", row(ep4, map[string]any{"loadout_as_of": nil}), false},
		{"EP4", "other_engineer", row(ep4, map[string]any{"entries": []any{row(storedEntry, map[string]any{"engineer": "Elvira Martuuk"})}}), false},

		{"SS2", "right", ss2, true},
		{"SS2", "in_another_order", hangar(hangarAsp, hangarType6), true},
		{"SS2", "flying_with_a_rebuy", row(ss2, map[string]any{"flying": row(flownPython, map[string]any{"rebuy_cost_cr": 2860000.0})}), false},
		{"SS2", "the_flown_ship_listed", hangar(hangarType6, hangarAsp, row(flownPython, map[string]any{"system": "Sol"})), false},
		{"SS2", "one_row", hangar(hangarAsp), false},
		{"SS2", "stored_ship_without_rebuy", hangar(hangarType6, row(hangarAsp, map[string]any{"rebuy_cost_cr": nil, "rebuy_as_of": nil})), false},
		{"SS2", "stored_ship_without_its_time", hangar(hangarType6, row(hangarAsp, map[string]any{"rebuy_as_of": nil})), false},
		{"SS2", "other_rebuy", hangar(hangarType6, row(hangarAsp, map[string]any{"rebuy_cost_cr": 2860000.0})), false},
		{"SS2", "remote_ship_with_a_rebuy", hangar(row(hangarType6, map[string]any{"rebuy_cost_cr": 0.0, "rebuy_as_of": "2026-12-08T18:00:16Z"}), hangarAsp), false},
		{"SS2", "not_listed", row(ss2, map[string]any{"not_known": []any{}}), false},
		{"SS2", "with_a_note", row(ss2, map[string]any{"rebuy_cost_note": "A note."}), false},
		{"PP1", "right", pp1, true},
		{"PP1", "another_week", row(pp1, map[string]any{"cycle_started": "2026-12-17T07:00:00Z", "cycle_ends": "2026-12-24T07:00:00Z"}), true},
		{"PP1", "counted_from_the_oldest_journal", row(pp1, map[string]any{"cycle_merits_counted_from_reason": "oldest_journal"}), true},
		{"PP1", "not_pledged", row(pp1, map[string]any{"pledged": false}), false},
		{"PP1", "other_power", row(pp1, map[string]any{"pledged_power": "Another Made Up Power"}), false},
		{"PP1", "no_power", row(pp1, map[string]any{"pledged_power": nil}), false},
		{"PP1", "rank_not_found", row(pp1, map[string]any{"rank": nil, "rank_as_of": nil, "next_rank_merits": nil, "merits_to_next_rank": nil}), false},
		{"PP1", "other_rank", row(pp1, map[string]any{"rank": 5.0, "next_rank_merits": 23000.0, "merits_to_next_rank": 12350.0}), false},
		{"PP1", "merits_of_the_older_file", row(pp1, map[string]any{"merits": 10200.0, "merits_to_next_rank": 4800.0}), false},
		{"PP1", "other_next_rank", row(pp1, map[string]any{"next_rank_merits": 9000.0, "merits_to_next_rank": 0.0}), false},
		{"PP1", "missing_not_the_difference", row(pp1, map[string]any{"merits_to_next_rank": 5000.0}), false},
		{"PP1", "no_start", row(pp1, map[string]any{"pledged_since": nil}), false},
		{"PP1", "cycle_from_a_wednesday", row(pp1, map[string]any{"cycle_started": "2026-12-09T07:00:00Z", "cycle_ends": "2026-12-16T07:00:00Z"}), false},
		{"PP1", "cycle_from_midnight", row(pp1, map[string]any{"cycle_started": "2026-12-10T00:00:00Z", "cycle_ends": "2026-12-17T00:00:00Z"}), false},
		{"PP1", "cycle_of_six_days", row(pp1, map[string]any{"cycle_ends": "2026-12-16T07:00:00Z"}), false},
		{"PP1", "cycle_in_another_zone", row(pp1, map[string]any{"cycle_started": "2026-12-10T08:00:00+01:00"}), false},
		{"PP1", "no_cycle", row(pp1, map[string]any{"cycle_started": nil}), false},
		{"PP1", "other_reason", row(pp1, map[string]any{"cycle_merits_counted_from_reason": "last_death"}), false},
		{"PP1", "no_reason", row(pp1, map[string]any{"cycle_merits_counted_from_reason": nil}), false},

		{"PP2", "right", pp2, true},
		{"PP2", "pledged", row(pp2, map[string]any{"pledged": true}), false},
		{"PP2", "with_a_power", row(pp2, map[string]any{"pledged_power": "Made Up Power"}), false},
		{"PP2", "said_by_a_line", row(pp2, map[string]any{"pledge_as_of": "2026-12-06T20:00:00Z"}), false},
		{"PP2", "read_to_the_look_back", row(pp2, map[string]any{"no_powerplay_line_since_reason": "look_back_limit"}), false},
		{"PP2", "not_said_how_far", row(pp2, map[string]any{"no_powerplay_line_since": nil}), false},
		{"PP2", "power_listed", row(pp2, map[string]any{"not_known": listed("pledged_power")}), false},
		{"PP2", "rank_listed", row(pp2, map[string]any{"not_known": listed("rank")}), false},
		{"PP2", "not_known_left_out", row(pp2, map[string]any{"not_known": nil}), false},
		{"PP2", "no_cycle", row(pp2, map[string]any{"cycle_ends": nil}), false},

		{"RK2", "right", rk2, true},
		{"RK2", "other_order", reputation(empire, federation, alliance, independent), false},
		{"RK2", "threshold_given_the_lower_word", reputation(row(federation, map[string]any{"standing": "cordial"}), empire, alliance, independent), false},
		{"RK2", "other_value", reputation(row(federation, map[string]any{"value": 34.0}), empire, alliance, independent), false},
		{"RK2", "value_left_out", reputation(row(federation, map[string]any{"value": nil}), empire, alliance, independent), false},
		{"RK2", "three_rows", reputation(federation, empire, alliance), false},
		{"RK2", "no_rows", reputation(), false},
		{"RK2", "no_time", row(rk2, map[string]any{"reputation_as_of": nil}), false},

		{"PO1", "right", po1, true},
		{"PO1", "not_controlled_by_the_pledged_power", row(po1, map[string]any{"powerplay": row(controlled, map[string]any{"controlled_by_pledged_power": false})}), false},
		{"PO1", "other_controlling_power", row(po1, map[string]any{"powerplay": row(controlled, map[string]any{"controlling_power": "Another Made Up Power"})}), false},
		{"PO1", "other_state", row(po1, map[string]any{"powerplay": row(controlled, map[string]any{"state": "Exploited"})}), false},
		{"PO1", "no_powerplay", row(po1, map[string]any{"powerplay": nil}), false},
		{"PO1", "factions_in_the_line_order", politics(controlled, []any{workers, gaia, constitution}, war), false},
		{"PO1", "other_faction_controls", politics(controlled, []any{row(gaia, map[string]any{"controls_system": false}), row(constitution, map[string]any{"controls_system": true}), workers}, war), false},
		{"PO1", "pending_state_lost", politics(controlled, []any{gaia, row(constitution, map[string]any{"pending_states": []any{}}), workers}, war), false},
		{"PO1", "no_war", politics(controlled, []any{gaia, constitution, workers}), false},
		{"PO1", "sides_swapped", politics(controlled, []any{gaia, constitution, workers},
			row(war, map[string]any{"faction_1": side("Sol Constitution Party"), "faction_2": side("Mother Gaia")})), false},
		{"PO1", "other_controlling_faction", row(po1, map[string]any{"controlling_faction": "Sol Workers' Party"}), false},
		{"PO1", "other_system", row(po1, map[string]any{"system": "Alpha Centauri"}), false},

		{"PO2", "right", po2, true},
		{"PO2", "controlled", row(po2, map[string]any{"powerplay": row(unoccupied, map[string]any{"controlling_power": "Made Up Power", "controlled_by_pledged_power": true})}), false},
		{"PO2", "said_controlled_by_the_pledged_power", row(po2, map[string]any{"powerplay": row(unoccupied, map[string]any{"controlled_by_pledged_power": true})}), false},
		{"PO2", "pledged_power_absent", row(po2, map[string]any{"powerplay": row(unoccupied, map[string]any{"pledged_power_present": false})}), false},
		{"PO2", "one_progress", row(po2, map[string]any{"powerplay": row(unoccupied, map[string]any{"conflict_progress": []any{progress("Made Up Power", 0.25)}})}), false},
		{"PO2", "progress_swapped", row(po2, map[string]any{"powerplay": row(unoccupied, map[string]any{"conflict_progress": []any{progress("Another Made Up Power", 0.25), progress("Made Up Power", 0.5)}})}), false},
		{"PO2", "other_state", row(po2, map[string]any{"powerplay": row(unoccupied, map[string]any{"state": "Exploited"})}), false},
		{"PO2", "the_login_system", row(po2, map[string]any{"system": "Sol"}), false},

		{"PO3", "right", po3, true},
		{"PO3", "with_powerplay", row(po3, map[string]any{"powerplay": controlled}), false},
		{"PO3", "with_factions", row(po3, map[string]any{"factions": []any{gaia}}), false},
		{"PO3", "with_conflicts", row(po3, map[string]any{"conflicts": []any{war}}), false},
		{"PO3", "powerplay_listed", row(po3, map[string]any{"not_known": listed("powerplay")}), false},
		{"PO3", "factions_listed", row(po3, map[string]any{"not_known": listed("factions")}), false},
		{"PO3", "conflicts_left_out", row(po3, map[string]any{"conflicts": nil}), false},
		{"PO3", "other_system", row(po3, map[string]any{"system": "Alpha Centauri"}), false},

		{"SG1", "right", sg1, true},
		{"SG1", "other_system", row(sg1, map[string]any{"system": "Sol"}), false},
		{"SG1", "listed_twice_summed", lave(func(r []map[string]any) []map[string]any {
			r[3] = row(extraction, map[string]any{"count": 4.0})
			return r
		}), false},
		{"SG1", "conflict_zones_split", lave(func(r []map[string]any) []map[string]any {
			return slices.Insert(r, 5, row(conflict, map[string]any{"count": 1.0}))
		}), false},
		{"SG1", "carriers_counted_by_name", lave(func(r []map[string]any) []map[string]any {
			r[6] = row(fleetCarriers, map[string]any{"count": 2.0})
			return r
		}), false},
		{"SG1", "a_carrier_named", lave(func(r []map[string]any) []map[string]any {
			r[6] = row(fleetCarriers, map[string]any{"name": "MADE UP CARRIER ONE XXX-001"})
			return r
		}), false},
		{"SG1", "a_carrier_name_elsewhere", row(sg1, map[string]any{"warnings": []any{"MADE UP CARRIER TWO XXX-002 is here."}}), false},
		{"SG1", "no_power_conflict_zone", lave(func(r []map[string]any) []map[string]any { return slices.Delete(r, 5, 6) }), false},
		{"SG1", "a_row_of_sol", lave(func(r []map[string]any) []map[string]any {
			return slices.Insert(r, 0, signalRow("StationONeilOrbis", "Abraham Lincoln", 1))
		}), false},
		{"SG1", "expired_first", signalsOf(laveRows(ranOut, byPower, byState)...), false},
		{"SG1", "latest_expiry_first", signalsOf(laveRows(byState, byPower, ranOut)...), false},
		{"SG1", "expired_dropped", signalsOf(laveRows(byPower, byState)...), false},
		{"SG1", "expired_not_marked", signalsOf(laveRows(byPower, byState, row(ranOut, map[string]any{"expired": false}))...), false},
		{"SG1", "station_unnamed", lave(func(r []map[string]any) []map[string]any {
			r[0] = row(laveStation, map[string]any{"name": nil})
			return r
		}), false},
		{"SG1", "total_of_another_filter", row(sg1, map[string]any{"total": 3.0}), false},
		{"SG1", "signals_total_left_out", row(sg1, map[string]any{"signals_total": nil}), false},

		{"SG2", "right", sg2, true},
		{"SG2", "a_row_of_another_type", row(sg2, map[string]any{"signals": result(byPower, byState, ranOut, laveStation)["stations"], "total": 4.0}), false},
		{"SG2", "two_rows", row(sg2, map[string]any{"signals": result(byPower, byState)["stations"], "total": 2.0}), false},
		{"SG2", "signals_total_of_the_filter", row(sg2, map[string]any{"signals_total": 3.0}), false},
		{"SG2", "no_opposing_power", row(sg2, map[string]any{
			"signals": result(row(byPower, map[string]any{"opposing_power": nil}), byState, ranOut)["stations"],
		}), false},
		{"SG2", "no_expiry", row(sg2, map[string]any{
			"signals": result(byPower, row(byState, map[string]any{"expires_at": nil, "expired": nil}), ranOut)["stations"],
		}), false},

		{"SG3", "right", sg3, true},
		{"SG3", "other_system", row(sg3, map[string]any{"system": "Alpha Centauri"}), false},
		{"SG3", "a_row", row(sg3, map[string]any{"signals": result(laveStation)["stations"], "signals_total": 1.0, "total": 1.0}), false},
		{"SG3", "no_listed_since", row(sg3, map[string]any{"listed_since": nil}), false},
		{"SG3", "with_signals_as_of", row(sg3, map[string]any{"signals_as_of": "2026-12-02T09:00:10Z"}), false},
		{"SG3", "signals_listed", row(sg3, map[string]any{"not_known": listed("signals")}), false},
		{"SG3", "system_listed", row(sg3, map[string]any{"not_known": listed("system")}), false},

		{"LS1", "right", ls1, true},
		{"LS1", "bounties_of_one_faction_in_one_row", row(ls1, map[string]any{
			"bounties_on_player": result(row(workersThere, map[string]any{"estimated_cr": 7000.0, "crimes": 3.0}))["stations"],
		}), false},
		{"LS1", "smallest_first", row(ls1, map[string]any{"bounties_on_player": result(workersHere, workersThere)["stations"]}), false},
		{"LS1", "every_row_in_sol", row(ls1, map[string]any{
			"bounties_on_player": result(row(workersThere, map[string]any{"system": "Sol"}), workersHere)["stations"],
		}), false},
		{"LS1", "payment_by_name_not_applied", withSums(row(ls1, map[string]any{
			"bounties_on_player": result(workersThere, workersHere, constitutionBounties)["stations"],
		}), 500, 11000), false},
		{"LS1", "payment_cleared_every_bounty", withSums(row(ls1, map[string]any{"bounties_on_player": []any{}}), 500, 0), false},
		{"LS1", "payment_of_fines_cleared_another_faction", withSums(row(ls1, map[string]any{"fines": []any{}}), 0, 7000), false},
		{"LS1", "a_row_for_the_payment", row(ls1, map[string]any{
			"fines": result(gaiaFine, crimeRow("Alpha Centauri Inc", "Alpha Centauri", 250, 1, "2026-12-09T18:35:00Z"))["stations"],
		}), false},
		{"LS1", "no_system", row(ls1, map[string]any{"fines": result(row(gaiaFine, map[string]any{"system": nil}))["stations"]}), false},
		{"LS1", "no_game_version", row(ls1, map[string]any{"fines": result(row(gaiaFine, map[string]any{"game_version": nil}))["stations"]}), false},
		{"LS1", "no_time_of_the_latest_crime", row(ls1, map[string]any{"fines": result(row(gaiaFine, map[string]any{"latest_crime_at": nil}))["stations"]}), false},
		{"LS1", "other_total", row(ls1, map[string]any{"estimated_owed_cr": 7000.0}), false},
		{"LS1", "no_sums", row(ls1, map[string]any{"estimated_fines_cr": nil, "estimated_bounties_on_player_cr": nil, "estimated_owed_cr": nil}), false},
		{"LS1", "no_record", row(ls1, map[string]any{"crime_records": []any{}}), false},
		{"LS1", "record_with_a_figure", row(ls1, map[string]any{"crime_records": result(row(payment, map[string]any{"fine": 250.0}))["stations"]}), false},
		{"LS1", "record_said_to_pay_all", row(ls1, map[string]any{"crime_records": result(row(payment, map[string]any{"all_fines": true}))["stations"]}), false},
		{"LS1", "record_in_sol", row(ls1, map[string]any{"crime_records": result(row(payment, map[string]any{"system": "Sol"}))["stations"]}), false},
		{"LS1", "record_of_a_faction_type", row(ls1, map[string]any{
			"crime_records": result(row(payment, map[string]any{"jurisdiction_type": "Faction"}))["stations"],
		}), false},
		{"LS1", "no_payment_counted", row(ls1, map[string]any{"payments_matching_nothing": nil}), false},
		{"LS1", "a_line_not_read", row(ls1, map[string]any{"crime_lines_not_read": 1.0}), false},
		{"LS1", "a_death", row(ls1, map[string]any{"deaths_not_followed": 1.0}), false},
		{"LS1", "from_the_look_back", row(ls1, map[string]any{"counts_from_reason": "look_back_limit"}), false},
		{"LS1", "no_time_it_counts_from", row(ls1, map[string]any{"counts_from": nil}), false},
		{"LS1", "sums_said_not_known", row(ls1, map[string]any{"not_known": listed("estimated_owed_cr")}), false},

		{"LS2", "right", ls2, true},
		{"LS2", "a_row_from_a_record", row(ls2, map[string]any{
			"bounties_on_player": result(crimeRow("Made Up Syndicate", "Sol", 1000, 1, "2026-12-10T20:05:00Z"))["stations"],
		}), false},
		{"LS2", "with_sums", withSums(ls2, 300, 1500), false},
		{"LS2", "sums_of_zero", withSums(ls2, 0, 0), false},
		{"LS2", "sums_not_said_to_be_not_known", row(ls2, map[string]any{"not_known": []any{}}), false},
		{"LS2", "another_part_not_known", row(ls2, map[string]any{"not_known": listed("estimated_owed_cr", "fines_and_bounties")}), false},
		{"LS2", "oldest_first", newForm(powerRecord, syndicate, confirm, cartel, payoff), false},
		{"LS2", "entries_of_a_line_out_of_order", newForm(payoff, cartel, confirm, powerRecord, syndicate), false},
		{"LS2", "payoff_cleared_the_syndicate", newForm(payoff, cartel, powerRecord), false},
		{"LS2", "a_figure_summed", newForm(payoff, cartel, row(confirm, map[string]any{"confirmed_bounty": 2000.0}), syndicate, powerRecord), false},
		{"LS2", "the_power_unnamed", newForm(payoff, cartel, confirm, syndicate, row(powerRecord, map[string]any{"jurisdiction": nil})), false},
		{"LS2", "a_fine_of_zero_left_out", newForm(row(payoff, map[string]any{"fine": nil}), cartel, confirm, syndicate, powerRecord), false},
		{"LS2", "confirmed_left_out", newForm(payoff, row(cartel, map[string]any{"confirmed": nil}), confirm, syndicate, powerRecord), false},
		{"LS2", "record_in_sol", newForm(row(payoff, map[string]any{"system": "Sol"}), cartel, confirm, syndicate, powerRecord), false},
		{"LS2", "game_version_of_the_older_build", newForm(row(payoff, map[string]any{"game_version": "4.4.2.1"}), cartel, confirm, syndicate, powerRecord), false},
		{"LS2", "a_line_not_read", row(ls2, map[string]any{"crime_lines_not_read": 1.0}), false},
		{"LS2", "a_payment_counted", row(ls2, map[string]any{"payments_matching_nothing": 1.0}), false},
		{"LS2", "records_left_out", row(ls2, map[string]any{"records_left_out": 1.0}), false},

		{"TL1", "right", tl1, true},
		// A profit worked out at an average price paid of 0 counts the
		// whole sale of goods not bought.
		{"TL1", "profit_counts_goods_not_bought", row(tl1With(
			[]map[string]any{goldElsewhere, narcoticsNamed, narcoticsUnnamed, narcoticsBought,
				row(weaponsStolen, map[string]any{"profit_cr": 12000.0, "not_bought": nil}), battleSold, goldSold, battleBought, goldBought},
			nil), map[string]any{"totals": totals(9, 3, 6, 22, 134000, 27, 205000, 53000, 0, 0)}), false},
		// The sale at M5 given the station held, whose market is M4.
		{"TL1", "a_station_for_another_market", tl1With(
			append([]map[string]any{row(goldElsewhere, hutton)}, tl1Trades[1:]...), nil), false},
		// Jameson Memorial's government in the word of the build before
		// update 4.5.0.0, which the newer file did not write.
		{"TL1", "the_government_renamed", row(tl1With(
			[]map[string]any{goldElsewhere, narcoticsNamed, narcoticsUnnamed,
				row(narcoticsBought, map[string]any{"station_government": "Anarchy"}),
				row(weaponsStolen, map[string]any{"station_government": "Anarchy"}), battleSold, goldSold, battleBought, goldBought},
			nil), map[string]any{"latest_smuggling_prices": list(narcoticsPrice, row(weaponsPrice, map[string]any{"station_government": "Anarchy"}), battlePrice)}), false},
		// A mark the line gave, left out of the sale and its smuggling
		// price.
		{"TL1", "a_mark_left_out", row(tl1With(
			[]map[string]any{goldElsewhere, narcoticsNamed, narcoticsUnnamed, narcoticsBought, weaponsStolen,
				row(battleSold, map[string]any{"black_market": nil}), goldSold, battleBought, goldBought},
			nil), map[string]any{"latest_smuggling_prices": list(narcoticsPrice, weaponsPrice, row(battlePrice, map[string]any{"black_market": nil}))}), false},
		// A mark the line left out, taken as true.
		{"TL1", "a_mark_taken_as_true", tl1With(
			[]map[string]any{goldElsewhere, narcoticsNamed, narcoticsUnnamed, narcoticsBought,
				row(weaponsStolen, map[string]any{"black_market": true}), battleSold, goldSold, battleBought, goldBought},
			nil), false},
		// The older of the two smuggled sales of narcotics at Hutton Orbital.
		{"TL1", "an_older_smuggling_price", row(tl1, map[string]any{
			"latest_smuggling_prices": list(row(narcoticsPrice, map[string]any{"price_cr": 5000.0, "sold_at": "2026-12-10T18:22:00Z"}), weaponsPrice, battlePrice),
		}), false},
		{"TL1", "the_stolen_sale_not_smuggling", row(tl1, map[string]any{"latest_smuggling_prices": list(narcoticsPrice, battlePrice)}), false},
		{"TL1", "the_unnamed_sale_by_its_code", tl1With(
			[]map[string]any{goldElsewhere, narcoticsNamed, row(narcoticsUnnamed, map[string]any{"commodity": "basicnarcotics"}),
				narcoticsBought, weaponsStolen, battleSold, goldSold, battleBought, goldBought}, nil), false},
		{"TL1", "the_older_file_not_read", tl1With(tl1Trades[:5], nil), false},
		{"TL1", "oldest_first", tl1With([]map[string]any{
			goldBought, battleBought, goldSold, battleSold, weaponsStolen, narcoticsBought, narcoticsUnnamed, narcoticsNamed, goldElsewhere,
		}, nil), false},
		{"TL1", "profit_as_revenue_less_cost", row(tl1, map[string]any{"totals": totals(9, 3, 6, 22, 134000, 24, 193000, 59000, 3, 12000)}), false},
		{"TL1", "commodities_by_code", row(tl1, map[string]any{
			"commodity_totals": list(tl1Commodities[3], tl1Commodities[1], tl1Commodities[0], tl1Commodities[2]),
		}), false},
		{"TL1", "from_the_look_back", row(tl1, map[string]any{"counts_from_reason": "look_back_limit"}), false},
		{"TL1", "trades_said_not_known", row(tl1, map[string]any{"not_known": listed("trades")}), false},
		{"TL1", "another_total", row(tl1, map[string]any{"total": 25.0}), false},

		{"TL2", "right", tl2, true},
		{"TL2", "a_purchase_kept", tradeLog([]map[string]any{narcoticsNamed, narcoticsUnnamed, narcoticsBought, weaponsStolen, battleSold},
			totals(5, 1, 4, 8, 16000, 12, 74000, 30000, 3, 12000), tl2Commodities, tl1Prices), false},
		{"TL2", "the_stolen_sale_left_out", tradeLog([]map[string]any{narcoticsNamed, narcoticsUnnamed, battleSold},
			totals(3, 0, 3, 0, 0, 12, 74000, 30000, 0, 0), []map[string]any{tl2Commodities[0], tl2Commodities[2]}, []map[string]any{narcoticsPrice, battlePrice}), false},
		{"TL2", "totals_of_every_trade", row(tl2, map[string]any{"totals": tl1Sums}), false},

		{"TL3", "right", tl3, true},
		{"TL3", "the_unnamed_sale_left_out", tradeLog([]map[string]any{narcoticsNamed, narcoticsBought},
			totals(2, 1, 1, 8, 16000, 4, 18000, 10000, 0, 0), []map[string]any{commodity("Narcotics", "basicnarcotics", "2026-12-10T18:24:00Z", 1, 1, 8, 16000, 4, 18000, 10000, 0, 0)},
			tl1Prices[:1]), false},
		{"TL3", "another_commodity_kept", tradeLog([]map[string]any{goldElsewhere, narcoticsNamed, narcoticsUnnamed, narcoticsBought},
			tl3Sums, tl3Commodities, tl1Prices[:1]), false},
		{"TL3", "every_smuggling_price", row(tl3, map[string]any{"latest_smuggling_prices": list(tl1Prices...)}), false},

		{"EX1", "right", ex1, true},
		{"EX1", "species_and_genera_in_another_order", ex1With(bodyB2, bodyA1, titan,
			row(mars, map[string]any{"species": list(marsAurasus, fractus, setisis), "genera_not_analysed": names("Stratum", "Fungoida")}),
			callisto, europa), true},
		{"EX1", "a_cleared_species_shown", ex1With(bodyB2, bodyA1, titan, mars, callisto,
			row(europa, map[string]any{"species": list(organism("Tussock", "Tussock Pennata", "analysed", 5853800, notSold))})), false},
		{"EX1", "the_older_analysis_unsold", ex1With(bodyB2, bodyA1,
			row(titan, map[string]any{"species": list(row(marsAurasus, nil))}),
			row(mars, map[string]any{"species": list(fractus, setisis, titanAurasus)}), callisto, europa), false},
		{"EX1", "a_dropped_species_analysed", ex1With(bodyB2, bodyA1, titan,
			row(mars, map[string]any{"species": list(fractus, row(setisis, map[string]any{"progress": "analysed", "sold": false}), marsAurasus)}),
			callisto, europa), false},
		{"EX1", "a_genus_marked_wrongly", ex1With(bodyB2, bodyA1, titan,
			row(mars, map[string]any{"genera_not_analysed": names("Bacterium", "Fungoida", "Stratum")}), callisto, europa), false},
		{"EX1", "genera_not_analysed_of_a_body_not_mapped", ex1With(row(bodyB2, map[string]any{"genera_not_analysed": names()}),
			bodyA1, titan, mars, callisto, europa), false},
		{"EX1", "ganymede_listed", ex1With(bodyB2, bodyA1, titan, mars, callisto, europa, ganymede), false},
		{"EX1", "europa_left_out", ex1With(bodyB2, bodyA1, titan, mars, callisto), false},
		{"EX1", "oldest_first", ex1With(europa, callisto, mars, titan, bodyA1, bodyB2), false},
		{"EX1", "a_body_by_its_id", ex1With(bodyB2, bodyA1, row(titan, map[string]any{"body": nil, "body_id": 9.0}), mars, callisto, europa), false},
		{"EX1", "a_body_of_another_system", ex1With(bodyB2, bodyA1, row(titan, map[string]any{"system": "Alpha Centauri"}), mars, callisto, europa), false},
		{"EX1", "the_genus_by_its_symbol", ex1With(bodyB2,
			row(bodyA1, map[string]any{"species": list(row(prima, map[string]any{"genus": "$Codex_Ent_Exampla_Genus_Name;"}), biconcavis)}),
			titan, mars, callisto, europa), false},
		{"EX1", "the_doubt_not_given", ex1With(bodyB2,
			row(bodyA1, map[string]any{"species": list(prima, row(biconcavis, map[string]any{"value_unsure": nil}))}),
			titan, mars, callisto, europa), false},
		{"EX1", "a_doubt_on_another", ex1With(bodyB2, bodyA1,
			row(titan, map[string]any{"species": list(row(titanAurasus, map[string]any{"value_unsure": "In doubt."}))}),
			mars, callisto, europa), false},
		{"EX1", "a_value_for_the_made_up_species", ex1With(bodyB2,
			row(bodyA1, map[string]any{"species": list(row(prima, map[string]any{"base_value_cr": 1000000.0}), biconcavis)}),
			titan, mars, callisto, europa), false},
		{"EX1", "the_sale_without_its_time", ex1With(bodyB2, bodyA1, titan,
			row(mars, map[string]any{"species": list(fractus, setisis, row(marsAurasus, map[string]any{"sold_at": nil}))}),
			callisto, europa), false},
		{"EX1", "the_sale_without_its_bonus", ex1With(bodyB2, bodyA1, titan,
			row(mars, map[string]any{"species": list(fractus, setisis, row(marsAurasus, map[string]any{"sale_bonus_cr": nil}))}),
			callisto, europa), false},
		{"EX1", "sold_said_of_a_species_not_analysed", ex1With(row(bodyB2, map[string]any{"species": list(row(tectonicas, notSold))}),
			bodyA1, titan, mars, callisto, europa), false},
		{"EX1", "the_bonus_counted", row(ex1, map[string]any{"unsold": unsold(4, 28038600, 1, 1)}), false},
		{"EX1", "the_sold_species_counted", row(ex1, map[string]any{"unsold": unsold(5, 25038600, 1, 1)}), false},
		{"EX1", "no_value_not_counted", row(ex1, map[string]any{"unsold": unsold(4, 24038600, 0, 1)}), false},
		{"EX1", "unmatched_sale_left_out", row(ex1, map[string]any{"unmatched_sales": nil}), false},
		{"EX1", "a_count_left_out", ex1With(bodyB2, bodyA1, titan, row(mars, map[string]any{"genera_left_out": 1.0}), callisto, europa), false},
		{"EX1", "from_the_look_back", row(ex1, map[string]any{"counts_from_reason": "look_back_limit"}), false},
		{"EX1", "no_time_it_counts_from", row(ex1, map[string]any{"counts_from": nil}), false},
		{"EX1", "log_said_not_known", row(ex1, map[string]any{"not_known": listed("body_records")}), false},
		{"EX1", "another_total", row(ex1, map[string]any{"total": 7.0}), false},
		{"EX1", "a_next_page", row(ex1, map[string]any{"next_page": 1.0}), false},
		{"EX1", "no_record_given", row(ex1, map[string]any{"no_record": names()}), false},
		{"EX1", "moved_in_time", row(ex1, row(removedWith(map[string]any{"last_death_at": "2026-12-20T18:10:00Z"}),
			map[string]any{"as_of": "2026-12-22T18:43:00Z"})), true},
		{"EX1", "the_death_not_told", row(ex1, map[string]any{"removed_by_deaths": nil}), false},
		{"EX1", "two_species_taken_out", row(ex1, removedWith(map[string]any{"species": 2.0})), false},
		{"EX1", "another_value_taken_out", row(ex1, removedWith(map[string]any{"base_value_cr": 0.0})), false},
		{"EX1", "a_value_taken_out_not_known", row(ex1, removedWith(map[string]any{"values_not_known": 1.0})), false},
		{"EX1", "a_value_taken_out_in_doubt", row(ex1, removedWith(map[string]any{"values_unsure": 1.0})), false},
		{"EX1", "another_death", row(ex1, removedWith(map[string]any{"last_death_at": "2026-12-08T18:11:00Z"})), false},
		{"EX1", "no_time_of_the_death", row(ex1, removedWith(map[string]any{"last_death_at": nil})), false},

		{"EX2", "right", ex2, true},
		{"EX2", "a_sold_species_kept", row(ex2, map[string]any{"body_records": list(
			row(bodyA1, map[string]any{"species": list(prima, biconcavis)}),
			row(titan, map[string]any{"species": list(titanAurasus)}),
			row(mars, map[string]any{"species": list(fractus, marsAurasus)}))}), false},
		{"EX2", "a_dropped_species_kept", row(ex2, map[string]any{"body_records": list(
			row(bodyA1, map[string]any{"species": list(prima, biconcavis)}),
			row(titan, map[string]any{"species": list(titanAurasus)}),
			row(mars, map[string]any{"species": list(fractus, setisis)}))}), false},
		{"EX2", "a_body_with_nothing_unsold", row(ex2, map[string]any{"body_records": list(
			row(bodyB2, map[string]any{"species": list()}),
			row(bodyA1, map[string]any{"species": list(prima, biconcavis)}),
			row(titan, map[string]any{"species": list(titanAurasus)}),
			row(mars, map[string]any{"species": list(fractus)})), "total": 4.0}), false},
		{"EX2", "the_death_not_told", row(ex2, map[string]any{"removed_by_deaths": nil}), false},
		{"EX2", "every_species_of_each_body", row(ex1With(bodyA1, titan, mars), map[string]any{"total": 3.0}), false},

		{"EX3", "right", ex3, true},
		{"EX3", "a_body_of_sol", row(ex3, map[string]any{"body_records": list(bodyB2, bodyA1, titan), "total": 3.0}), false},
		{"EX3", "figures_of_every_body", row(ex3, map[string]any{"unsold": ex1Unsold}), false},
		{"EX3", "unmatched_sale_left_out", row(ex3, map[string]any{"unmatched_sales": nil}), false},
		{"EX3", "a_death_on_another_body_told", row(ex3, removedWith(nil)), false},

		{"EX4", "right", ex4, true},
		{"EX4", "the_name_not_folded", row(exobiology(unsold(1, 1000000, 0, 0), titan), map[string]any{"no_record": names("mars", "Pluto")}), false},
		{"EX4", "pluto_not_listed", row(ex4, map[string]any{"no_record": names()}), false},
		{"EX4", "pluto_as_folded", row(ex4, map[string]any{"no_record": names("pluto")}), false},
		{"EX4", "no_record_left_out", row(ex4, map[string]any{"no_record": nil}), false},
		{"EX4", "figures_of_every_body", row(ex4, map[string]any{"unsold": ex1Unsold}), false},
		{"EX4", "a_death_on_another_body_told", row(ex4, removedWith(nil)), false},
		{"EX4", "oldest_first", row(ex4, map[string]any{"body_records": list(mars, titan)}), false},

		{"EX5", "right", ex5, true},
		{"EX5", "ganymede_left_out", row(exobiology(unsold(1, 4027800, 0, 0), mars, callisto), map[string]any{"no_record": names("Ganymede")}), false},
		{"EX5", "ganymede_not_mapped", row(ex5, map[string]any{"body_records": list(mars, callisto,
			row(ganymede, map[string]any{"mapped": false, "genera_not_analysed": nil}))}), false},
		{"EX5", "ganymede_without_genera_not_analysed", row(ex5, map[string]any{"body_records": list(mars, callisto,
			row(ganymede, map[string]any{"genera_not_analysed": nil}))}), false},
		{"EX5", "callisto_left_out", row(exobiology(unsold(1, 4027800, 0, 0), mars, ganymede), map[string]any{"no_record": names("Callisto")}), false},
		{"EX5", "no_record_left_out", row(ex5, map[string]any{"no_record": nil}), false},
		{"EX5", "a_death_on_another_body_told", row(ex5, removedWith(nil)), false},

		{"ST1", "right", st1, true},
		{"ST1", "moved_in_time", row(st1, map[string]any{"as_of": "2026-12-26T09:30:15Z", "statistics_as_of": "2026-12-26T09:30:07Z"}), true},
		{"ST1", "the_older_logins_line", row(st1, map[string]any{"statistics_as_of": "2026-12-09T19:00:07Z"}), false},
		{"ST1", "no_time", row(st1, map[string]any{"statistics_as_of": nil}), false},
		{"ST1", "no_as_of", row(st1, map[string]any{"as_of": nil}), false},
		{"ST1", "a_figure_rounded", row(st1, map[string]any{"statistics": list(
			section("Exploration", map[string]any{"Systems_Visited": 345.0, "Greatest_Distance_From_Start": 2345.68}))}), false},
		{"ST1", "a_figure_left_out", row(st1, map[string]any{"statistics": list(section("Exploration", map[string]any{"Systems_Visited": 345.0}))}), false},
		{"ST1", "every_section", row(st2, map[string]any{"sections_not_found": names()}), false},
		{"ST1", "the_section_not_found", row(career(), map[string]any{"sections_not_found": names("exploration"), "section_names": sectionNames}), false},
		{"ST1", "names_not_found_left_out", row(st1, map[string]any{"sections_not_found": nil}), false},
		{"ST1", "names_to_choose_from_given", row(st1, map[string]any{"section_names": sectionNames}), false},
		{"ST1", "said_not_known", row(st1, map[string]any{"not_known": listed("statistics")}), false},

		{"ST2", "right", st2, true},
		{"ST2", "in_the_order_of_the_line", row(st2, map[string]any{"statistics": list(exploration, madeUp, bank, combatSection, noFigures)}), false},
		{"ST2", "the_made_up_section_left_out", row(st2, map[string]any{"statistics": list(bank, combatSection, exploration, noFigures)}), false},
		{"ST2", "the_section_with_no_number_left_out", row(st2, map[string]any{"statistics": list(bank, combatSection, madeUp, exploration)}), false},
		{"ST2", "values_not_shown_not_counted", row(st2, map[string]any{"statistics": list(bank, combatSection, madeUp, exploration,
			row(noFigures, map[string]any{"not_shown": nil}))}), false},
		{"ST2", "a_value_not_shown_that_is", row(st2, map[string]any{"statistics": list(row(bank, map[string]any{"not_shown": 1.0}),
			combatSection, madeUp, exploration, noFigures)}), false},
		{"ST2", "value_outside_not_counted", row(st2, map[string]any{"values_outside_sections": nil}), false},
		{"ST2", "sections_left_out", row(st2, map[string]any{"sections_left_out": 1.0}), false},
		{"ST2", "names_not_found_given", row(st2, map[string]any{"sections_not_found": names()}), false},

		{"ST3", "right", st3, true},
		{"ST3", "the_section_of_two_words_not_found", row(career(), map[string]any{
			"sections_not_found": names("bank account", "Piracy"), "section_names": sectionNames}), false},
		{"ST3", "no_merc_coin", row(st3, map[string]any{"statistics": list(section("Bank_Account", map[string]any{"Current_Wealth": 987654321.0}))}), false},
		{"ST3", "piracy_as_folded", row(st3, map[string]any{"sections_not_found": names("piracy")}), false},
		{"ST3", "piracy_not_listed", row(st3, map[string]any{"sections_not_found": names()}), false},
		{"ST3", "no_names_to_choose_from", row(st3, map[string]any{"section_names": nil}), false},
		{"ST3", "a_name_to_choose_from_left_out", row(st3, map[string]any{"section_names": names("Bank_Account", "Combat", "Exploration", "Unread_Nested")}), false},

		{"FR1", "right", fr1, true},
		{"FR1", "moved_in_time", row(fr1, map[string]any{"as_of": "2026-12-12T18:00:15Z",
			"faction_records": list(row(gaia, map[string]any{"seen_at": "2026-12-10T19:20:00Z"}))}), true},
		{"FR1", "the_players_system", row(fr1, map[string]any{"faction_records": list(row(gaia, map[string]any{"system": "Alpha Centauri"}))}), false},
		{"FR1", "the_time_of_the_login", row(fr1, map[string]any{"faction_records": list(row(gaia, map[string]any{"seen_at": centauriSeen}))}), false},
		{"FR1", "another_figure", row(fr1, map[string]any{"faction_records": list(row(gaia, map[string]any{"reputation": 62.0}))}), false},
		{"FR1", "not_found", row(reputations(), map[string]any{"not_seen": names("mother gaia")}), false},
		{"FR1", "names_not_seen_left_out", row(fr1, map[string]any{"not_seen": nil}), false},
		{"FR1", "those_at_zero_counted", row(fr1, map[string]any{"at_zero": 0.0}), false},
		{"FR1", "from_the_look_back", row(fr1, map[string]any{"counts_from_reason": "look_back_limit"}), false},
		{"FR1", "no_time_it_counts_from", row(fr1, map[string]any{"counts_from": nil}), false},
		{"FR1", "said_not_known", row(fr1, map[string]any{"not_known": listed("faction_records")}), false},

		{"FR2", "right", fr2, true},
		{"FR2", "lowest_first", row(fr2, map[string]any{"faction_records": list(corsairs, traders, miners, league, gaia)}), false},
		{"FR2", "the_tie_not_by_name", row(fr2, map[string]any{"faction_records": list(gaia, miners, league, traders, corsairs)}), false},
		{"FR2", "the_older_of_two_figures", row(fr2, map[string]any{"faction_records": list(gaia, inSol("Example Traders Guild", 45), league, miners, corsairs)}), false},
		{"FR2", "the_one_below_zero_left_out", row(fr2, map[string]any{"faction_records": list(gaia, league, miners, traders), "total": 4.0}), false},
		{"FR2", "one_at_zero_among_them", row(fr2, map[string]any{"faction_records": list(gaia, league, miners, traders, dockWorkers, corsairs), "total": 6.0}), false},
		{"FR2", "those_at_zero_not_counted", row(fr2, map[string]any{"at_zero": nil}), false},
		{"FR2", "names_not_seen_given", row(fr2, map[string]any{"not_seen": names()}), false},
		{"FR2", "a_next_page", row(fr2, map[string]any{"next_page": 1.0}), false},

		{"FR3", "right", fr3, true},
		{"FR3", "the_one_at_zero_left_out", row(fr3, map[string]any{"faction_records": list(gaia), "total": 1.0}), false},
		{"FR3", "the_one_at_zero_not_seen", row(fr3, map[string]any{"faction_records": list(gaia), "total": 1.0,
			"not_seen": names("Example Dock Workers", "Example Nomads")}), false},
		{"FR3", "the_one_not_seen_at_zero", row(reputations(gaia, dockWorkers, inSol("Example Nomads", 0)), map[string]any{"not_seen": names()}), false},
		{"FR3", "the_one_not_seen_not_listed", row(fr3, map[string]any{"not_seen": names()}), false},

		{"FR4", "right", fr4, true},
		{"FR4", "the_first_page", row(fr4, map[string]any{"faction_records": list(gaia, league), "page": 0.0, "next_page": 1.0}), false},
		{"FR4", "every_row", row(fr4, map[string]any{"faction_records": list(gaia, league, miners, traders, corsairs)}), false},
		{"FR4", "total_of_the_page", row(fr4, map[string]any{"total": 2.0}), false},
		{"FR4", "no_next_page", row(fr4, map[string]any{"next_page": nil}), false},

		{"SS1", "right", ss1, true},
		{"SS1", "remote_and_home_in_the_order_of_the_list", fleet(cobra, type6), false},
		{"SS1", "swap_not_applied", row(fleet(type6, row(cobra, map[string]any{"type": "Asp Explorer", "type_code": "asp", "id": 3.0})),
			map[string]any{"flying": row(flown, map[string]any{"type": "Cobra Mk III", "name": "Made Up"})}), false},
		{"SS1", "cobra_left_out", fleet(type6), false},
		{"SS1", "flown_ship_also_stored", fleet(type6, cobra, map[string]any{"type": "Asp Explorer", "system": "Sol", "station": "Abraham Lincoln"}), false},
		{"SS1", "remote_station_not_named", fleet(row(type6, map[string]any{"station": nil}), cobra), false},
		{"SS1", "remote_without_its_quote", fleet(row(type6, map[string]any{"transfer_cost_cr": nil}), cobra), false},
		{"SS1", "quote_given_for_one_stored_since", fleet(type6, row(cobra, map[string]any{"transfer_cost_cr": 2000.0})), false},
		{"SS1", "quoted_to_where_the_player_was", row(ss1, map[string]any{"transfers_quoted_to": map[string]any{"system": "Alpha Centauri", "station": "Hutton Orbital"}}), false},
		{"SS1", "nothing_since_the_list", row(ss1, map[string]any{"changes_since_list": 0.0}), false},
		{"SS1", "no_flying_ship", row(ss1, map[string]any{"flying": nil}), false},
		{"SM1", "right", sm1, true},
		{"SM1", "in_the_other_order", drives(2, 5, engineeredDrive, plainDrive), true},
		{"SM1", "engineering_lost", drives(2, 5, plainDrive, row(engineeredDrive, map[string]any{"blueprint": nil, "grade": nil})), false},
		{"SM1", "engineering_on_the_other", drives(2, 5, row(plainDrive, map[string]any{"blueprint": "FSD_LongRange"}), engineeredDrive), false},
		{"SM1", "other_grade", drives(2, 5, plainDrive, row(engineeredDrive, map[string]any{"grade": 4.0})), false},
		{"SM1", "remote_station_not_named", drives(2, 5, row(plainDrive, map[string]any{"station": nil}), engineeredDrive), false},
		{"SM1", "one_drive", drives(1, 5, engineeredDrive), false},
		{"SM1", "filter_not_applied", drives(3, 5, plainDrive, engineeredDrive, row(storedDrive, map[string]any{"class": 4.0, "system": "Sol"})), false},
		{"SM1", "purchase_not_applied", drives(2, 4, plainDrive, engineeredDrive), false},
		{"SM1", "no_modules", drives(0, 5), false},
		{"SM1", "a_module_counted_as_not_known", row(sm1, map[string]any{"left_out_not_known": 1.0}), false},
		{"SM2", "right", sm2, true},
		{"SM2", "in_another_order", aRated(3, engineeredDrive, plainDrive, storedScoop), true},
		{"SM2", "the_laser_not_counted", row(sm2, map[string]any{"left_out_not_known": nil}), false},
		{"SM2", "two_not_known", row(sm2, map[string]any{"left_out_not_known": 2.0}), false},
		{"SM2", "the_laser_listed", aRated(4, plainDrive, storedScoop, engineeredDrive, map[string]any{"name": "Beam Laser", "class": 1.0, "system": "Sol"}), false},
		{"SM2", "the_scoop_left_out", aRated(2, plainDrive, engineeredDrive), false},
		{"SM2", "one_drive_twice", aRated(3, plainDrive, plainDrive, storedScoop), false},
		{"SM2", "the_scoop_of_another_rating", aRated(3, plainDrive, engineeredDrive, row(storedScoop, map[string]any{"rating": "E"})), false},
		{"SM2", "other_total", row(sm2, map[string]any{"total": 4.0}), false},
		{"SM2", "the_laser_not_stored", row(sm2, map[string]any{"stored_total": 4.0}), false},
		{"MI1", "right", mi1, true},
		{"MI1", "expired_last", missionList(missionB, missionZ, missionA, missionC, missionE), false},
		{"MI1", "e_not_expired", missionList(row(missionE, map[string]any{"status": "active"}), missionB, missionZ, missionA, missionC), false},
		{"MI1", "e_dropped", missionList(missionB, missionZ, missionA, missionC), false},
		{"MI1", "b_other_destination", missionList(missionE, row(missionB, map[string]any{"destination_system": "Sol"}), missionZ, missionA, missionC), false},
		{"MI1", "b_not_active", missionList(missionE, row(missionB, map[string]any{"status": "failed"}), missionZ, missionA, missionC), false},
		{"MI1", "z_dropped", missionList(missionE, missionB, missionA, missionC), false},
		{"MI1", "z_with_details", missionList(missionE, missionB, row(missionZ, map[string]any{"details_known": true}), missionA, missionC), false},
		{"MI1", "z_with_a_destination", missionList(missionE, missionB, row(missionZ, map[string]any{"destination_system": "Sol"}), missionA, missionC), false},
		{"MI1", "a_without_its_details", missionList(missionE, missionB, missionZ, row(missionZ, map[string]any{"name": "Deliver 20 units of Gold"}), missionC), false},
		{"MI1", "a_origin_is_the_newest_place", missionList(missionE, missionB, missionZ, row(missionA, map[string]any{"origin_station": nil}), missionC), false},
		{"MI1", "a_other_station", missionList(missionE, missionB, missionZ, row(missionA, map[string]any{"destination_station": "Abraham Lincoln"}), missionC), false},
		{"MI1", "c_not_redirected", missionList(missionE, missionB, missionZ, missionA,
			row(missionC, map[string]any{"status": "active", "destination_system": "Wolf 359", "destination_station": nil})), false},
		{"MI1", "c_redirected_but_active", missionList(missionE, missionB, missionZ, missionA, row(missionC, map[string]any{"status": "active"})), false},
		{"MI1", "no_missions", missionList(), false},
		{"MI1", "missions_left_out", map[string]any{"total": 5.0}, false},
		{"UV1", "right", uv1, true},
		{"UV1", "redemption_not_applied", vouchers([]map[string]any{gaiaBounty, workersBounty}, []map[string]any{constitutionBond}, 15000, 20000), false},
		{"UV1", "redemption_took_every_faction", vouchers(nil, []map[string]any{constitutionBond}, 0, 20000), false},
		{"UV1", "other_amount", vouchers([]map[string]any{row(workersBounty, map[string]any{"estimated_cr": 15000.0})}, []map[string]any{constitutionBond}, 15000, 20000), false},
		{"UV1", "bond_as_a_bounty", vouchers([]map[string]any{constitutionBond, workersBounty}, nil, 25000, 0), false},
		{"UV1", "bond_from_another_faction", vouchers([]map[string]any{workersBounty}, []map[string]any{row(constitutionBond, map[string]any{"faction": "Mother Gaia"})}, 5000, 20000), false},
		{"UV1", "total_not_the_sum", row(uv1, map[string]any{"estimated_total_cr": 20000.0}), false},
		{"UV1", "from_a_death", row(uv1, map[string]any{"counts_from_reason": "last_death"}), false},
		{"UV1", "no_time_it_counts_from", row(uv1, map[string]any{"counts_from": nil}), false},
		{"UV1", "lists_left_out", map[string]any{"estimated_total_cr": 25000.0, "counts_from_reason": "oldest_journal"}, false},
		{"RK1", "right", rk1, true},
		{"RK1", "combat_other_rank", ranks(row(combat, map[string]any{"rank": 4.0, "name": "Expert", "next_name": "Master"}), tradeRank, otherRanks...), false},
		{"RK1", "combat_progress_lost", ranks(row(combat, map[string]any{"progress_percent": nil}), tradeRank, otherRanks...), false},
		{"RK1", "combat_progress_as_a_fraction", ranks(row(combat, map[string]any{"progress_percent": 0.41}), tradeRank, otherRanks...), false},
		{"RK1", "combat_no_next_name", ranks(row(combat, map[string]any{"next_name": nil}), tradeRank, otherRanks...), false},
		{"RK1", "combat_name_is_the_number", ranks(row(combat, map[string]any{"name": "3"}), tradeRank, otherRanks...), false},
		{"RK1", "promotion_not_applied", ranks(combat, rank("trade", 5, "Broker", "Entrepreneur", 88), otherRanks...), false},
		{"RK1", "progress_kept_after_the_promotion", ranks(combat, row(tradeRank, map[string]any{"progress_percent": 88.0}), otherRanks...), false},
		{"RK1", "seven_rows", ranks(combat, tradeRank, otherRanks[1:]...), false},
		{"RK1", "other_order", ranks(tradeRank, combat, otherRanks...), false},
		{"RK1", "no_ranks", map[string]any{"ranks": []any{}}, false},
		{"RK1", "ranks_left_out", map[string]any{}, false},
		{"TR1", "right", tr1, true},
		{"TR1", "some_held", row(tr1, map[string]any{"target": row(tradeTarget, map[string]any{"held": 5.0, "room": 95.0})}), false},
		{"TR1", "other_target", row(tr1, map[string]any{"target": row(tradeTarget, map[string]any{"symbol": "hyperspacetrajectories"})}), false},
		{"TR1", "no_target", row(tr1, map[string]any{"target": nil}), false},
		{"TR1", "raw_trader", row(tr1, map[string]any{"trader_kind": "raw"}), false},
		{"TR1", "count_cut", row(tr1, map[string]any{"count_planned": 5.0}), false},
		{"TR1", "other_group_first", trade(otherGroup, gradeUp), false},
		{"TR1", "first_pays_more", trade(row(gradeUp, map[string]any{"pay_count": 66.0, "receive_count": 11.0}), otherGroup), false},
		{"TR1", "first_not_whole", trade(row(gradeUp, map[string]any{"gives_whole_count": false}), otherGroup), false},
		{"TR1", "first_leaves_some", trade(row(gradeUp, map[string]any{"left_after": 6.0}), otherGroup), false},
		{"TR1", "other_group_whole", trade(gradeUp, row(otherGroup, map[string]any{"gives_whole_count": true})), false},
		{"TR1", "other_group_pays_less", trade(gradeUp, row(otherGroup, map[string]any{"pay_count": 24.0, "receive_count": 4.0})), false},
		{"TR1", "other_group_left_out", trade(gradeUp), false},
		{"TR1", "grade_1_pays", trade(gradeUp, otherGroup, option("disruptedwakeechoes", 1, 12, 1, false)), false},
		{"TR1", "iron_pays", trade(gradeUp, otherGroup, option("iron", 1, 100, 1, false)), false},
		{"TR1", "no_options", row(tr1, map[string]any{"options": nil, "no_trade_reason": "nothing_to_pay_with"}), false},
		{"TR1", "empty_options", trade(), false},
		{"TR1", "with_a_kept_for_plan_note", row(tr1, map[string]any{"kept_for_plan_note": "A note."}), false},

		{"TR2", "right", tr2, true},
		{"TR2", "the_plan_not_named_as_the_reason", row(tr2, map[string]any{"options_ruled_out_by_plan": nil}), false},
		{"TR2", "two_ruled_out", row(tr2, map[string]any{"options_ruled_out_by_plan": 2.0}), false},
		{"TR2", "what_the_plan_needs_spent", row(tr2, map[string]any{"options": []any{arsenicPays}, "no_trade_reason": nil}), false},
		{"TR2", "empty_options", row(tr2, map[string]any{"options": []any{}}), false},
		{"TR2", "another_reason", row(tr2, map[string]any{"no_trade_reason": "at_cap"}), false},
		{"TR2", "no_reason", row(tr2, map[string]any{"no_trade_reason": nil}), false},
		{"TR2", "other_target", row(tr2, map[string]any{"target": tradeTarget}), false},
		{"TR2", "no_ship", row(tr2, map[string]any{"ship": nil}), false},
		{"TR2", "a_ship_with_a_name", row(tr2, map[string]any{"ship": row(tinkerer, map[string]any{"name": "Example Tinkerer"})}), false},
		{"TR2", "a_ship_with_an_ident", row(tr2, map[string]any{"ship": row(tinkerer, map[string]any{"ident": "EX-05"})}), false},
		{"TR2", "a_ship_without_its_id", row(tr2, map[string]any{"ship": row(tinkerer, map[string]any{"id": nil})}), false},

		{"SY1", "right", sy1, true},
		{"SY1", "a_recipe_that_cannot_be_made", recipes(fsdBasic, fsdStandard, fsdPremium, gaussBasic, velocity, lifeSupport, limpets, srvRepair), false},
		{"SY1", "synthesis_not_applied", recipes(row(fsdBasic, map[string]any{"times_possible": 13.0}), fsdStandard, gaussBasic, velocity, lifeSupport, limpets, srvRepair), false},
		{"SY1", "times_added_up", recipes(fsdBasic, row(fsdStandard, map[string]any{"times_possible": 3.0}), gaussBasic, velocity, lifeSupport, limpets, srvRepair), false},
		{"SY1", "limpets_left_out", recipes(fsdBasic, fsdStandard, gaussBasic, velocity, lifeSupport, srvRepair), false},
		{"SY1", "other_order", recipes(fsdStandard, fsdBasic, gaussBasic, velocity, lifeSupport, limpets, srvRepair), false},
		{"SY1", "doubt_not_given", recipes(fsdBasic, fsdStandard, row(gaussBasic, map[string]any{"unsure": nil}), velocity, lifeSupport, limpets, srvRepair), false},
		{"SY1", "doubt_on_another", recipes(row(fsdBasic, map[string]any{"unsure": unsure}), fsdStandard, gaussBasic, velocity, lifeSupport, limpets, srvRepair), false},
		{"SY1", "nothing_since_the_list", row(sy1, map[string]any{"changes_since_list": 0.0}), false},
		{"SY1", "no_times_note", row(sy1, map[string]any{"times_possible_note": nil}), false},
		{"SY1", "no_recipes_note", row(sy1, map[string]any{"recipes_note": nil}), false},
		{"SY1", "recipes_left_out", row(sy1, map[string]any{"recipes_left_out": 1.0}), false},
		{"SY1", "no_recipes", recipes(), false},

		{"SY2", "right", sy2, true},
		{"SY2", "premium_made_once", recipes(fsdBasic, fsdStandard, row(fsdPremium, map[string]any{"times_possible": 1.0})), false},
		{"SY2", "other_effect", recipes(fsdBasic, row(fsdStandard, map[string]any{"effect": "+25% Jump Range"}), fsdPremium), false},
		{"SY2", "no_effect", recipes(row(fsdBasic, map[string]any{"effect": nil}), fsdStandard, fsdPremium), false},
		{"SY2", "premium_left_out", recipes(fsdBasic, fsdStandard), false},
		{"SY2", "polonium_not_missing", recipes(fsdBasic, fsdStandard,
			recipe("FSD Injection", "premium", "+100% Jump Range", 0, carbon, germanium, row(polonium, map[string]any{"missing": nil}))), false},
		{"SY2", "polonium_held", recipes(fsdBasic, fsdStandard,
			recipe("FSD Injection", "premium", "+100% Jump Range", 0, carbon, germanium, ingredient("Polonium", 1, 1))), false},
		{"SY2", "carbon_missing", recipes(fsdBasic, fsdStandard,
			recipe("FSD Injection", "premium", "+100% Jump Range", 0, row(carbon, map[string]any{"missing": 1.0}), polonium)), false},
		{"SY2", "another_kind", recipes(fsdBasic, fsdStandard, fsdPremium, velocity), false},
		{"SY2", "no_recipes_note", row(sy2, map[string]any{"recipes_note": nil}), false},

		{"SY3", "right", sy3, true},
		{"SY3", "basic_with_an_effect", row(sy3, map[string]any{"recipes": result(row(gaussBasic, map[string]any{"effect": "Damage Boost"}), gaussStandard, gaussPremium)["stations"]}), false},
		{"SY3", "basic_not_in_doubt", row(sy3, map[string]any{"recipes": result(row(gaussBasic, map[string]any{"unsure": nil}), gaussStandard, gaussPremium)["stations"]}), false},
		{"SY3", "standard_in_doubt", row(sy3, map[string]any{"recipes": result(gaussBasic, row(gaussStandard, map[string]any{"unsure": unsure}), gaussPremium)["stations"]}), false},
		{"SY3", "basic_made_once", row(sy3, map[string]any{"recipes": result(row(gaussBasic, map[string]any{"times_possible": 1.0}), gaussStandard, gaussPremium)["stations"]}), false},
		{"SY3", "the_plasma_charger_too", row(sy3, map[string]any{"recipes": result(gaussBasic, gaussStandard, gaussPremium,
			recipe("Guardian Plasma Charger Munitions", "basic", "", 0, ingredient("Chromium", 3, 0)))["stations"]}), false},
		{"SY3", "no_warning", row(sy3, map[string]any{"warnings": []any{}}), false},
		{"SY3", "a_warning_on_another_kind", row(sy3, map[string]any{"warnings": []any{"The FSD Injection recipe is in doubt."}}), false},
		{"SY3", "no_recipes", row(sy3, map[string]any{"recipes": []any{}}), false},

		{"EP1", "right", ep1, true},
		{"EP1", "other_engineer", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"engineer": "Elvira Martuuk"})}}), false},
		{"EP1", "engineer_named", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"engineer_assumed": false})}}), false},
		{"EP1", "from_nothing", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"starts_at": map[string]any{"grade": 1.0, "from": "nothing"}})}}), false},
		{"EP1", "plain_ceiling", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"grades": grades(3, 4, 5)})}}), false},
		{"EP1", "grade_3_left_out", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"grades": grades(4, 5)})}}), false},
		{"EP1", "no_effect", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"experimental_effect": nil})}}), false},
		{"EP1", "effect_applied", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"experimental_effect": map[string]any{"rolls": 0.0}})}}), false},
		{"EP1", "other_total", row(ep1, map[string]any{"rolls_total": 11.0}), false},
		{"EP1", "two_entries", row(ep1, map[string]any{"entries": []any{fsdEntry, fsdEntry}}), false},
		{"EP1", "nothing_short", plan([]any{fsdEntry}, need("arsenic", 5, 5, 0)), false},
		{"EP1", "shortfall_below_zero", row(ep1, map[string]any{"materials": []any{need("arsenic", 5, 2, 3), need("chemicalprocessors", 2, 30, -28)}}), false},
		{"EP1", "shortfall_not_need_less_held", row(ep1, map[string]any{"materials": []any{need("arsenic", 5, 2, 5)}}), false},
		{"EP1", "no_held", row(ep1, map[string]any{"materials": []any{row(need("arsenic", 5, 2, 3), map[string]any{"held": nil})}}), false},
		{"EP1", "no_plan", map[string]any{}, false},
		{"EP1", "entry_an_estimate", row(ep1, map[string]any{"entries": []any{row(fsdEntry, map[string]any{"estimate": true})}}), false},
		{"EP1", "plan_an_estimate", row(ep1, map[string]any{"estimate": true}), false},
		{"EP1", "with_a_rank_rise_note", row(ep1, map[string]any{"rank_rise_note": "A note."}), false},
		{"EP1", "a_ship_with_a_name", row(ep1, map[string]any{"ship": row(tinkerer, map[string]any{"name": "Example Tinkerer"})}), false},
		{"EP1", "a_ship_with_an_ident", row(ep1, map[string]any{"ship": row(tinkerer, map[string]any{"ident": "EX-05"})}), false},
		{"EP1", "a_ship_with_its_code", row(ep1, map[string]any{"ship": row(tinkerer, map[string]any{"type_code": "asp"})}), false},
		{"EP1", "another_ship", row(ep1, map[string]any{"ship": row(tinkerer, map[string]any{"id": 14.0})}), false},
		{"EP1", "no_ship", row(ep1, map[string]any{"ship": nil}), false},

		{"EP2", "right", ep2, true},
		{"EP2", "engineers_swapped", row(ep2, map[string]any{"entries": []any{row(thrusters, map[string]any{"engineer": "Hera Tani"}), row(plant, map[string]any{"engineer": "Professor Palin"})}}), false},
		{"EP2", "one_entry", row(ep2, map[string]any{"entries": []any{thrusters}}), false},
		{"EP2", "rolls_at_rank_3", row(ep2, map[string]any{"entries": []any{thrusters, row(plant, map[string]any{"grades": grades(3, 4, 5, 5, 5)})}}), false},
		{"EP2", "effect_not_counted", row(ep2, map[string]any{"rolls_total": 30.0}), false},
		{"EP2", "nothing_short", row(ep2, map[string]any{"kinds_short": 0.0}), false},
		{"EP2", "no_note", row(ep2, map[string]any{"early_move_note": nil}), false},
		{"EP2", "shortfall_wrong", row(ep2, map[string]any{"materials": []any{need("arsenic", 9, 2, 9)}}), false},
		{"EP2", "an_entry_an_estimate", row(ep2, map[string]any{"entries": []any{thrusters, row(plant, map[string]any{"estimate": true})}}), false},
		{"EP2", "plan_an_estimate", row(ep2, map[string]any{"estimate": true}), false},
		{"EP2", "with_a_rank_rise_note", row(ep2, map[string]any{"rank_rise_note": "A note."}), false},
		{"EP2", "a_ship_with_a_name", row(ep2, map[string]any{"ship": row(tinkerer, map[string]any{"name": "Example Tinkerer"})}), false},
		{"EP2", "no_ship", row(ep2, map[string]any{"ship": nil}), false},

		{"EP3", "right", ep3, true},
		{"EP3", "no_note", row(ep3, map[string]any{"rank_rise_note": nil}), false},
		{"EP3", "plan_not_an_estimate", row(ep3, map[string]any{"estimate": false}), false},
		{"EP3", "entry_not_an_estimate", row(ep3, map[string]any{"entries": []any{row(driveEntry, map[string]any{"estimate": false})}}), false},
		{"EP3", "note_not_a_text", row(ep3, map[string]any{"rank_rise_note": 2.0}), false},
		{"EP3", "grades_above_the_rank_marked", row(ep3, map[string]any{"entries": []any{row(driveEntry, map[string]any{
			"grades": markedGrades([]float64{3, 4, 5, 5, 5}, false, false, false, true, true)})}}), false},
		{"EP3", "other_rolls", row(ep3, map[string]any{"entries": []any{row(driveEntry, map[string]any{
			"grades": markedGrades([]float64{1, 2, 3, 4, 5}, false, false, false, false, false)})}}), false},
		{"EP3", "other_rank", row(ep3, map[string]any{"entries": []any{row(driveEntry, map[string]any{"engineer_rank": 5.0})}}), false},
		{"EP3", "no_rank", row(ep3, map[string]any{"entries": []any{row(driveEntry, map[string]any{"engineer_rank": nil})}}), false},
		{"EP3", "other_engineer", row(ep3, map[string]any{"entries": []any{row(driveEntry, map[string]any{"engineer": "Elvira Martuuk"})}}), false},
		{"EP3", "other_total", row(ep3, map[string]any{"rolls_total": 15.0}), false},
		{"EP3", "no_entries", map[string]any{"rolls_total": 22.0, "estimate": true, "rank_rise_note": riseNote}, false},

		{"EP5", "right", ep5, true},
		{"EP5", "counted_apart", row(ep5, map[string]any{"rolls_total": 44.0, "entries": []any{firstDrive, row(firstDrive, map[string]any{"label": "second drive"})}}), false},
		{"EP5", "not_marked_an_estimate", row(ep5, map[string]any{"estimate": false}), false},
		{"EP5", "second_entry_said_exact", row(ep5, map[string]any{"entries": []any{firstDrive, row(secondDrive, map[string]any{"estimate": false})}}), false},
		{"EP5", "no_note", row(ep5, map[string]any{"rank_rise_note": nil}), false},
		{"EP5", "a_grade_marked", row(ep5, map[string]any{"entries": []any{row(firstDrive, map[string]any{
			"grades": markedGrades([]float64{3, 4, 5, 5, 5}, false, false, false, true, false)}), secondDrive}}), false},
		{"EP5", "extra_rolls_listed", row(ep5, map[string]any{"entries": []any{row(firstDrive, map[string]any{
			"extra_rolls": []any{map[string]any{"grade": 3.0, "rolls": 3.0}}}), secondDrive}}), false},
		{"EP5", "told_what_to_do_first", row(ep5, map[string]any{"entries": []any{row(firstDrive, map[string]any{"do_first": "second drive"}), secondDrive}}), false},
		{"EP5", "other_total", row(ep5, map[string]any{"rolls_total": 44.0}), false},
		{"EP5", "one_entry", row(ep5, map[string]any{"entries": []any{firstDrive}}), false},

		{"EN1", "right", engineerRows(elvira, felicity, marco), true},
		{"EN1", "list_alone", engineerRows(elvira, felicity), false},
		{"EN1", "marco_at_rank_0", engineerRows(elvira, felicity, row(marco, map[string]any{"rank": 0.0})), false},
		{"EN1", "marco_without_rank", engineerRows(elvira, felicity, row(marco, map[string]any{"rank": nil})), false},
		{"EN1", "marco_invited", engineerRows(elvira, felicity, row(marco, map[string]any{"status": "invited"})), false},
		{"EN1", "dweller_too", engineerRows(elvira, felicity, marco, row(dweller, map[string]any{"status": "unlocked", "rank": 1.0})), false},
		{"EN1", "out_of_order", engineerRows(felicity, elvira, marco), false},
		{"EN1", "no_rows", engineerRows(), false},

		{"EN2", "right", engineerRows(felicityFull), true},
		{"EN2", "other_rank", engineerRows(row(felicityFull, map[string]any{"rank": 4.0})), false},
		{"EN2", "percentage_not_known", engineerRows(row(felicityFull, map[string]any{"rank_progress_percent": nil})), false},
		{"EN2", "percentage_as_a_fraction", engineerRows(row(felicityFull, map[string]any{"rank_progress_percent": 0.62})), false},
		{"EN2", "drive_at_grade_3", engineerRows(row(felicityFull, map[string]any{"offers": []any{offer("Frame Shift Drive", 3.0)}})), false},
		{"EN2", "no_offers", engineerRows(row(felicityFull, map[string]any{"offers": nil})), false},
		{"EN2", "two_rows", engineerRows(felicityFull, elvira), false},

		{"EN3", "right", engineerRows(dweller), true},
		{"EN3", "unlocked", engineerRows(row(dweller, map[string]any{"status": "unlocked"})), false},
		{"EN3", "with_a_rank", engineerRows(row(dweller, map[string]any{"rank": 0.0})), false},
		{"EN3", "other_system", engineerRows(row(dweller, map[string]any{"system": "Deciat"})), false},
		{"EN3", "no_base", engineerRows(row(dweller, map[string]any{"base": nil})), false},
		{"EN3", "empty_invitation", engineerRows(row(dweller, map[string]any{"how_to_get_invited": ""})), false},
		{"EN3", "no_unlock", engineerRows(row(dweller, map[string]any{"how_to_unlock": nil})), false},
		{"EN3", "short_row", engineerRows(row(dweller, map[string]any{"base": nil, "how_to_get_invited": nil, "how_to_unlock": nil, "how_to_find": nil, "body": nil})), false},

		{"EN4", "right", engineerRows(domino, felicityFull), true},
		{"EN4", "on_foot_left_blank", engineerRows(row(domino, map[string]any{"how_to_raise_rank": nil}), felicityFull), false},
		{"EN4", "on_foot_said_to_be_known", engineerRows(row(domino, map[string]any{"how_to_raise_rank": "Selling exploration data."}), felicityFull), false},
		{"EN4", "other_activity", engineerRows(domino, row(felicityFull, map[string]any{"how_to_raise_rank": "Selling commodities."})), false},
		{"EN4", "ship_engineer_left_blank", engineerRows(domino, row(felicityFull, map[string]any{"how_to_raise_rank": nil})), false},
		{"EN4", "one_row", engineerRows(felicityFull), false},

		{"EN5", "right", en5, true},
		{"EN5", "the_kind_not_named", row(en5, map[string]any{"offers_read_as": nil}), false},
		{"EN5", "another_kind", row(en5, map[string]any{"offers_read_as": "Shield Cell Bank"}), false},
		{"EN5", "the_word_as_typed", row(en5, map[string]any{"offers_read_as": "generator"}), false},
		{"EN5", "one_engineer_missing", row(engineerRows(didi, lei, mel), readAsShields), false},
		{"EN5", "another_engineer_too", row(engineerRows(didi, elviraShields, felicity, lei, mel), readAsShields), false},
		{"EN5", "other_grade", row(engineerRows(row(didi, map[string]any{"offers_max_grade": 5.0}), elviraShields, lei, mel), readAsShields), false},
		{"EN5", "no_grade", row(engineerRows(didi, elvira, lei, mel), readAsShields), false},
		{"EN5", "no_rows", row(engineerRows(), readAsShields), false},

		{"MA1", "right", materials(arsenic), true},
		{"MA1", "collection_lost", materials(row(arsenic, map[string]any{"count": 100.0, "room": 150.0})), false},
		{"MA1", "cap_of_grade_1", materials(row(arsenic, map[string]any{"cap": 300.0, "room": 197.0})), false},
		{"MA1", "no_cap", materials(row(arsenic, map[string]any{"cap": nil, "room": nil, "at_cap": nil})), false},
		{"MA1", "at_cap", materials(row(arsenic, map[string]any{"at_cap": true})), false},
		{"MA1", "other_material", materials(row(arsenic, map[string]any{"symbol": "iron"})), false},
		{"MA1", "two_rows", materials(arsenic, iron), false},
		{"MA1", "no_rows", materials(), false},

		{"MA2", "right", atCap(iron), true},
		{"MA2", "not_clamped", atCap(row(iron, map[string]any{"count": 302.0, "room": -2.0})), false},
		{"MA2", "room_left", atCap(row(iron, map[string]any{"room": 1.0})), false},
		{"MA2", "another_row", atCap(iron, arsenic), false},
		{"MA2", "no_rows", atCap(), false},
		{"MA2", "the_one_in_doubt_not_counted", materials(iron), false},
		{"MA2", "two_in_doubt", row(atCap(iron), map[string]any{"left_out_not_known": 2.0}), false},

		{"MA3", "right", materials(encryptors, wake), true},
		{"MA3", "other_order", materials(wake, encryptors), false},
		{"MA3", "manufactured_too", materials(material("militarygradealloys", "manufactured", 5, 4, 100), encryptors, wake), false},
		{"MA3", "other_count", materials(encryptors, row(wake, map[string]any{"count": 3.0})), false},
		{"MA3", "one_missing", materials(encryptors), false},

		{"CG1", "right", cargo, true},
		{"CG1", "from_the_line", row(cargo, map[string]any{"cargo_source": "journal"}), false},
		{"CG1", "other_capacity", row(cargo, map[string]any{"capacity_t": 8.0, "room_t": nil}), false},
		{"CG1", "other_room", row(cargo, map[string]any{"room_t": 56.0}), false},
		{"CG1", "gold_only", row(cargo, map[string]any{"items": []any{gold}, "used_t": 8.0}), false},
		{"CG1", "smallest_first", row(cargo, map[string]any{"items": []any{painite, gold}}), false},
		{"CG1", "no_items", row(cargo, map[string]any{"items": nil}), false},
		{"CG1", "a_ship_with_a_name", row(cargo, map[string]any{"ship": row(hauler, map[string]any{"name": "Example Hauler"})}), false},
		{"CG1", "a_ship_with_an_ident", row(cargo, map[string]any{"ship": row(hauler, map[string]any{"ident": "EX-04"})}), false},
		{"CG1", "another_ship", row(cargo, map[string]any{"ship": row(hauler, map[string]any{"type": "Python"})}), false},
		{"CG1", "a_ship_without_its_id", row(cargo, map[string]any{"ship": row(hauler, map[string]any{"id": nil})}), false},
		{"CG1", "no_ship", row(cargo, map[string]any{"ship": nil}), false},

		{"CG2", "right", cargo, true},
		{"CG2", "nothing_stolen", row(cargo, map[string]any{"stolen_total": 0.0}), false},
		{"CG2", "gold_stolen", row(cargo, map[string]any{"items": []any{item("gold", 8, 8), painite}}), false},
		{"CG2", "wanted", row(cargo, map[string]any{"legal_state": "Wanted"}), false},
		{"CG2", "no_legal_state", row(cargo, map[string]any{"legal_state": nil}), false},
		{"CG2", "a_ship_with_a_name", row(cargo, map[string]any{"ship": row(hauler, map[string]any{"name": "Example Hauler"})}), false},

		{"CG3", "right", powerplayCargo, true},
		{"CG3", "not_marked", row(powerplayCargo, map[string]any{"items": []any{marked("restrictedpackage", 6, false), fourGold}}), false},
		{"CG3", "gold_marked", row(powerplayCargo, map[string]any{"items": []any{restricted, marked("gold", 4, true)}}), false},
		{"CG3", "mark_left_out", row(powerplayCargo, map[string]any{"items": []any{item("restrictedpackage", 6, 0), fourGold}}), false},
		{"CG3", "other_total", row(powerplayCargo, map[string]any{"powerplay_total": 10.0}), false},
		{"CG3", "no_total", row(powerplayCargo, map[string]any{"powerplay_total": nil}), false},
		{"CG3", "other_order", row(powerplayCargo, map[string]any{"items": []any{fourGold, restricted}}), false},
		{"CG3", "a_ship_with_a_name", row(powerplayCargo, map[string]any{"ship": row(courier, map[string]any{"name": "Example Courier"})}), false},

		{"SL1", "right", sl1, true},
		{"SL1", "grade_4", map[string]any{"modules": []any{row(drive, map[string]any{"grade": 4.0})}}, false},
		{"SL1", "progress_as_a_fraction", map[string]any{"modules": []any{row(drive, map[string]any{"grade_progress_percent": 0.2})}}, false},
		{"SL1", "other_blueprint", map[string]any{"modules": []any{row(drive, map[string]any{"blueprint": "FSD_FastBoot"})}}, false},
		{"SL1", "blueprint_name_in_other_capitals", map[string]any{"modules": []any{row(drive, map[string]any{"blueprint_name": "INCREASED fsd range"})}}, true},
		{"SL1", "no_blueprint_name", map[string]any{"modules": []any{row(drive, map[string]any{"blueprint_name": nil})}}, false},
		{"SL1", "other_blueprint_name", map[string]any{"modules": []any{row(drive, map[string]any{"blueprint_name": "Faster FSD Boot Sequence"})}}, false},
		{"SL1", "blueprint_name_is_the_journal_name", map[string]any{"modules": []any{row(drive, map[string]any{"blueprint_name": "FSD_LongRange"})}}, false},
		{"SL1", "blueprint_name_not_a_text", map[string]any{"modules": []any{row(drive, map[string]any{"blueprint_name": 5.0})}}, false},
		{"SL1", "effect_lost", map[string]any{"modules": []any{row(drive, map[string]any{"experimental_effect": nil})}}, false},
		{"SL1", "no_modified_values", map[string]any{"modules": []any{row(drive, map[string]any{"modified_values": nil})}}, false},
		{"SL1", "empty_modified_values", map[string]any{"modules": []any{row(drive, map[string]any{"modified_values": []any{}})}}, false},
		{"SL1", "two_rows", map[string]any{"modules": []any{drive, drive}}, false},
		{"SL1", "other_slot", map[string]any{"modules": []any{row(drive, map[string]any{"slot": "Slot01_Size6"})}}, false},
		{"SL1", "no_modules", map[string]any{}, false},

		{"SL2", "right", sl2, true},
		{"SL2", "one_missing", map[string]any{"modules": []any{plain("PowerPlant"), plain("FuelTank")}}, false},
		{"SL2", "one_more", map[string]any{"modules": []any{plain("PowerPlant"), plain("LifeSupport"), plain("FuelTank"), plain("Radar")}}, false},
		{"SL2", "with_a_blueprint", map[string]any{"modules": []any{plain("PowerPlant"), row(plain("LifeSupport"), map[string]any{"blueprint": "Misc_LightWeight"}), plain("FuelTank")}}, false},
		{"SL2", "other_order", map[string]any{"modules": []any{plain("LifeSupport"), plain("PowerPlant"), plain("FuelTank")}}, false},

		{"SL3", "right", sl3, true},
		{"SL3", "engineered_capacity", map[string]any{"power": row(power, map[string]any{"capacity_source": "engineering"})}, false},
		{"SL3", "other_capacity", map[string]any{"power": row(power, map[string]any{"capacity_mw": 20.4})}, false},
		{"SL3", "draw_without_hardpoints", map[string]any{"power": row(power, map[string]any{"draw_mw": 9.0})}, false},
		{"SL3", "stale", map[string]any{"power": row(power, map[string]any{"draw_is_stale": true})}, false},
		{"SL3", "no_draw", map[string]any{"power": row(power, map[string]any{"draw_mw": nil})}, false},
		{"SL3", "no_power", map[string]any{}, false},

		{"SL4", "right", sl4, true},
		{"SL4", "other_range", row(sl4, map[string]any{"max_jump_range_ly": 40.0}), false},
		{"SL4", "no_range", row(sl4, map[string]any{"max_jump_range_ly": nil}), false},
		{"SL4", "no_change_said", row(sl4, map[string]any{"modules_changed_at": nil}), false},

		{"SL5", "right", sl5, true},
		{"SL5", "other_cost", row(sl5, map[string]any{"rebuy_cost_cr": 1234000.0}), false},
		{"SL5", "no_cost", row(sl5, map[string]any{"rebuy_cost_cr": nil}), false},
		{"SL5", "cost_as_text", row(sl5, map[string]any{"rebuy_cost_cr": "1234500"}), false},
		{"SL5", "with_a_note", row(sl5, map[string]any{"rebuy_cost_note": "A note."}), false},
		{"SL5", "no_change_said", row(sl5, map[string]any{"modules_changed_at": nil}), false},

		{"SL6", "right", sl6, true},
		{"SL6", "in_the_other_order", row(sl6, map[string]any{"modules": []any{cannon, laser}}), true},
		{"SL6", "no_ammunition", row(sl6, map[string]any{"modules": []any{laser, row(cannon, map[string]any{"ammo_in_clip": nil, "ammo_in_hopper": nil})}}), false},
		{"SL6", "other_clip", row(sl6, map[string]any{"modules": []any{laser, row(cannon, map[string]any{"ammo_in_clip": 89.0})}}), false},
		{"SL6", "no_hopper", row(sl6, map[string]any{"modules": []any{laser, row(cannon, map[string]any{"ammo_in_hopper": nil})}}), false},
		{"SL6", "clip_and_hopper_swapped", row(sl6, map[string]any{"modules": []any{laser, row(cannon, map[string]any{"ammo_in_clip": 2100.0, "ammo_in_hopper": 90.0})}}), false},
		{"SL6", "ammunition_on_the_laser", row(sl6, map[string]any{"modules": []any{row(laser, map[string]any{"ammo_in_clip": 90.0, "ammo_in_hopper": 2100.0}), cannon}}), false},
		{"SL6", "laser_left_out", row(sl6, map[string]any{"modules": []any{cannon}}), false},
		{"SL6", "no_note", row(sl6, map[string]any{"ammunition_note": nil}), false},
		{"SL6", "empty_note", row(sl6, map[string]any{"ammunition_note": ""}), false},

		{"PR1", "right", pr1, true},
		{"PR1", "the_system_not_named", row(pr1, map[string]any{"player_system": nil}), false},
		{"PR1", "the_system_the_route_starts_from", row(pr1, map[string]any{"player_system": "Sol"}), false},
		{"PR1", "no_route", row(pr1, map[string]any{"has_route": false}), false},
		{"PR1", "off_the_route", row(pr1, map[string]any{"on_route": false}), false},
		{"PR1", "jumps_counted_from_the_start", row(pr1, map[string]any{"jumps_left": 4.0}), false},
		{"PR1", "neutron_star_scoopable", row(pr1, map[string]any{"scoopable_stops_left": 2.0}), false},
		{"PR1", "whole_route", row(pr1, map[string]any{"stops": []any{stop("Orange Example", true), stop("Red Example", true), stop("Neutron Example", false), stop("Dwarf Example", false)}}), false},
		{"PR1", "stops_out_of_order", row(pr1, map[string]any{"stops": []any{stop("Neutron Example", false), stop("Red Example", true), stop("Dwarf Example", false)}}), false},
		{"PR1", "white_dwarf_scoopable", row(pr1, map[string]any{"stops": []any{stop("Red Example", true), stop("Neutron Example", false), stop("Dwarf Example", true)}}), false},

		{"S1", "right", result(s1, row(s1, map[string]any{"distance_ly": 2.0})), true},
		{"S1", "empty", result(), true},
		{"S1", "no_stations_list", map[string]any{}, false},
		{"S1", "stations_not_a_list", map[string]any{"stations": "none"}, false},
		{"S1", "row_not_an_object", map[string]any{"stations": []any{"x"}}, false},
		{"S1", "other_trader", result(row(s1, map[string]any{"material_trader": "encoded"})), false},
		{"S1", "no_trader", result(row(s1, map[string]any{"material_trader": nil})), false},
		{"S1", "medium_pad", result(row(s1, map[string]any{"largest_pad": "medium"})), false},
		{"S1", "settlement", result(row(s1, map[string]any{"kind": "settlement"})), false},
		{"S1", "out_of_order", result(s1, row(s1, map[string]any{"distance_ly": 1.0})), false},
		{"S1", "distance_not_a_number", result(s1, row(s1, map[string]any{"distance_ly": "2"})), false},
		{"S1", "no_distance", result(s1, row(s1, map[string]any{"distance_ly": nil})), false},

		{"S2", "right", result(s2, row(s2, map[string]any{"distance_ly": 5.0})), true},
		{"S2", "other_broker", result(row(s2, map[string]any{"technology_broker": "human"})), false},
		{"S2", "too_far", result(row(s2, map[string]any{"distance_ly": 100.01})), false},
		{"S2", "planetary", result(row(s2, map[string]any{"planetary": true})), false},
		{"S2", "arrival_too_far", result(row(s2, map[string]any{"arrival_ls": 2001.0})), false},
		{"S2", "no_arrival", result(row(s2, map[string]any{"arrival_ls": nil})), false},

		{"S3", "right", result(s3, row(s3, map[string]any{"distance_ly": 4.0})), true},
		{"S3", "no_record_cleaner", result(row(s3, map[string]any{"services": []any{"dock", "black_market"}})), false},
		{"S3", "no_services_list", result(row(s3, map[string]any{"services": nil})), false},
		{"S3", "services_not_a_list", result(row(s3, map[string]any{"services": "dock"})), false},
		{"S3", "fleet_carrier", result(row(s3, map[string]any{"kind": "fleet_carrier"})), false},
		{"S3", "out_of_order", result(s3, row(s3, map[string]any{"distance_ly": 2.0})), false},

		// Every row is in Sol, so any order is right.
		{"S4", "right", result(s4, row(s4, map[string]any{"name": "B", "services": []any{"shipyard", "outfitting"}})), true},
		{"S4", "empty", result(), true},
		{"S4", "other_system", result(row(s4, map[string]any{"system": "Alpha Centauri"})), false},
		{"S4", "no_system", result(row(s4, map[string]any{"system": nil})), false},
		{"S4", "not_in_the_system", result(row(s4, map[string]any{"distance_ly": 0.01})), false},
		{"S4", "no_distance", result(row(s4, map[string]any{"distance_ly": nil})), false},
		{"S4", "no_shipyard", result(row(s4, map[string]any{"services": []any{"dock", "outfitting"}})), false},
		{"S4", "no_services_list", result(row(s4, map[string]any{"services": nil})), false},

		{"S5", "right", result(s5), true},
		{"S5", "empty", result(), true},
		{"S5", "other_name", result(row(s5, map[string]any{"name": "Example Base"})), false},
		{"S5", "other_capitals", result(row(s5, map[string]any{"name": "jameson memorial"})), false},
		{"S5", "no_name", result(row(s5, map[string]any{"name": nil})), false},
		{"S5", "other_system", result(row(s5, map[string]any{"system": "Sol"})), false},
		{"S5", "no_system", result(row(s5, map[string]any{"system": nil})), false},

		// Every row is in Sol, so any order is right.
		{"S7", "right", result(s7, row(s7, map[string]any{"name": "Ehrlich City", "distance_ly": 0.0})), true},
		{"S7", "empty", result(), true},
		{"S7", "other_system", result(row(s7, map[string]any{"system": "Alpha Centauri"})), false},
		{"S7", "no_system", result(row(s7, map[string]any{"system": nil})), false},
		{"S7", "other_controller", result(s7, row(s7, map[string]any{"controlling_faction": "Sol Workers' Party"})), false},
		{"S7", "other_capitals", result(row(s7, map[string]any{"controlling_faction": "mother gaia"})), false},
		{"S7", "a_fleet_carrier", result(row(s7, map[string]any{"controlling_faction": "FleetCarrier"})), false},
		{"S7", "no_controller", result(row(s7, map[string]any{"controlling_faction": nil})), false},

		{"S8", "right", result(s8, row(s8, map[string]any{"distance_ly": 29.9, "type": "Coriolis Starport", "planetary": false, "body": nil})), true},
		{"S8", "empty", result(), true},
		{"S8", "too_far", result(row(s8, map[string]any{"distance_ly": 30.01})), false},
		{"S8", "a_fleet_carrier", result(row(s8, map[string]any{"kind": "fleet_carrier"})), false},
		{"S8", "a_settlement", result(row(s8, map[string]any{"kind": "settlement"})), false},
		{"S8", "body_in_space", result(row(s8, map[string]any{"planetary": false})), false},
		{"S8", "a_warning", row(result(s8), map[string]any{"warnings": []any{"Spansh's government list holds \"Made Up\", which this server does not map."}}), false},
		{"S8", "out_of_order", result(s8, row(s8, map[string]any{"distance_ly": 9.0})), false},

		{"S9", "right", result(s9, row(s9, map[string]any{"distance_ly": 59.9, "type": "Planetary Port", "updated_at": "2026-12-09T00:00:00Z"})), true},
		{"S9", "empty", result(), true},
		{"S9", "with_a_warning", row(result(s9), map[string]any{"warnings": []any{"Spansh's government list holds \"Made Up\", which this server does not map."}}), true},
		{"S9", "too_far", result(row(s9, map[string]any{"distance_ly": 60.01})), false},
		{"S9", "other_government", result(row(s9, map[string]any{"government": "corporate"})), false},
		{"S9", "spansh_word_for_the_government", result(row(s9, map[string]any{"government": "Anarchy"})), false},
		{"S9", "no_government", result(row(s9, map[string]any{"government": nil})), false},
		{"S9", "other_type", result(row(s9, map[string]any{"type": "Surface Settlement"})), false},
		{"S9", "updated_before", result(row(s9, map[string]any{"updated_at": "2026-12-08T23:59:59Z"})), false},
		{"S9", "no_updated_at", result(row(s9, map[string]any{"updated_at": nil})), false},
		{"S9", "body_in_space", result(row(s9, map[string]any{"planetary": false})), false},
		{"S9", "out_of_order", result(s9, row(s9, map[string]any{"distance_ly": 19.0})), false},

		{"S10", "right", scanned(result(s10, s10Carrier, row(s10, map[string]any{"distance_ly": 20.0})), 10.0, 7.0), true},
		{"S10", "whole_page_left_out", scanned(result(), 10.0, 10.0), true},
		{"S10", "too_far", scanned(result(row(s10, map[string]any{"distance_ly": 20.01})), 1.0, 0.0), false},
		{"S10", "no_repair", scanned(result(row(s10, map[string]any{"services": []any{"dock"}})), 1.0, 0.0), false},
		{"S10", "a_settlement", scanned(result(row(s10, map[string]any{"kind": "settlement"})), 1.0, 0.0), false},
		{"S10", "a_friends_carrier", scanned(result(row(s10Carrier, map[string]any{"carrier_docking_access": "friends"})), 1.0, 0.0), false},
		{"S10", "an_unknown_carrier", scanned(result(row(s10Carrier, map[string]any{"carrier_docking_access": "unknown"})), 1.0, 0.0), false},
		{"S10", "a_carrier_with_no_access", scanned(result(row(s10Carrier, map[string]any{"carrier_docking_access": nil})), 1.0, 0.0), false},
		{"S10", "a_carrier_with_no_date", scanned(result(row(s10Carrier, map[string]any{"carrier_record_updated_at": nil})), 1.0, 0.0), false},
		{"S10", "a_date_that_is_no_time", scanned(result(row(s10Carrier, map[string]any{"carrier_record_updated_at": "yesterday"})), 1.0, 0.0), false},
		{"S10", "a_station_with_an_access", scanned(result(row(s10, map[string]any{"carrier_docking_access": "all"})), 1.0, 0.0), false},
		{"S10", "a_station_with_a_date", scanned(result(row(s10, map[string]any{"carrier_record_updated_at": "2026-12-20T09:00:00Z"})), 1.0, 0.0), false},
		{"S10", "out_of_order", scanned(result(s10Carrier, s10), 2.0, 0.0), false},
		{"S10", "counts_do_not_add_up", scanned(result(s10), 3.0, 1.0), false},
		{"S10", "more_than_a_page", scanned(result(s10), 11.0, 10.0), false},
		{"S10", "no_counts", result(s10), false},
		{"S10", "nothing_looked_at", scanned(result(), 0.0, 0.0), false},

		{"S11", "right", result(s11, row(s11, map[string]any{"name": "B"})), true},
		{"S11", "empty", result(), true},
		{"S11", "another_body", result(s11, row(s11, map[string]any{"body": "Mars"})), false},
		{"S11", "no_body", result(row(s11, map[string]any{"body": nil})), false},
		{"S11", "in_space", result(row(s11, map[string]any{"planetary": false})), false},
		{"S11", "too_far", result(row(s11, map[string]any{"distance_ly": 20.01})), false},
		{"S12", "right", result(row(s12, map[string]any{"sort_value": 24.0, "distance_ly": 50.0}), s12, row(s12, map[string]any{"sort_value": 0.0})), true},
		{"S12", "equal_figures", result(s12, s12), true},
		{"S12", "empty", result(), true},
		{"S12", "rising_order", result(s12, row(s12, map[string]any{"sort_value": 24.0})), false},
		{"S12", "no_sort_value", result(row(s12, map[string]any{"sort_value": nil})), false},
		{"S12", "sort_value_as_text", result(row(s12, map[string]any{"sort_value": "17"})), false},
		{"S12", "sort_value_below_0", result(row(s12, map[string]any{"sort_value": -1.0})), false},
		{"S12", "too_far", result(row(s12, map[string]any{"distance_ly": 50.01})), false},

		{"M1", "right", market("Tritium", m1, row(m1, map[string]any{"price_cr": 47000.0}), row(m1, map[string]any{"price_cr": 48000.0})), true},
		{"M1", "empty", market("Tritium"), true},
		{"M1", "other_commodity", market("Tritium Fuel", m1), false},
		{"M1", "no_commodity", market(nil, m1), false},
		{"M1", "too_little_stock", market("Tritium", row(m1, map[string]any{"quantity": 999.0})), false},
		{"M1", "too_far", market("Tritium", row(m1, map[string]any{"distance_ly": 50.01})), false},
		{"M1", "too_old", market("Tritium", row(m1, map[string]any{"market_age_hours": 73.0})), false},
		{"M1", "settlement", market("Tritium", row(m1, map[string]any{"kind": "settlement"})), false},
		{"M1", "dearer_first", market("Tritium", m1, row(m1, map[string]any{"price_cr": 46999.0})), false},
		{"M1", "no_price", market("Tritium", m1, row(m1, map[string]any{"price_cr": nil})), false},

		{"M2", "right", market("Platinum", m2, row(m2, map[string]any{"price_cr": 300000.0}), row(m2, map[string]any{"price_cr": 290000.0})), true},
		{"M2", "other_commodity", market("Platinum Alloy", m2), false},
		{"M2", "too_little_demand", market("Platinum", row(m2, map[string]any{"quantity": 499.0})), false},
		{"M2", "too_far", market("Platinum", row(m2, map[string]any{"distance_ly": 100.5})), false},
		{"M2", "medium_pad", market("Platinum", row(m2, map[string]any{"largest_pad": "medium"})), false},
		{"M2", "worse_paying_first", market("Platinum", m2, row(m2, map[string]any{"price_cr": 300001.0})), false},

		{"M3", "right", market("Agronomic Treatment", m3, row(m3, map[string]any{"distance_ly": 7.0})), true},
		{"M3", "empty", market("Agronomic Treatment"), true},
		{"M3", "too_little_stock", market("Agronomic Treatment", row(m3, map[string]any{"quantity": 199.0})), false},
		{"M3", "too_old", market("Agronomic Treatment", row(m3, map[string]any{"market_age_hours": 25.0})), false},
		{"M3", "no_age", market("Agronomic Treatment", row(m3, map[string]any{"market_age_hours": nil})), false},
		{"M3", "out_of_order", market("Agronomic Treatment", m3, row(m3, map[string]any{"distance_ly": 1.0})), false},

		{"M4", "right", rareGoods(row(m4, map[string]any{"distance_ly": 0.0}), m4), true},
		{"M4", "empty", rareGoods(), true},
		{"M4", "not_rare_goods", result(m4), false},
		{"M4", "a_row_with_no_rare_goods", rareGoods(row(m4, map[string]any{"home_rare_goods": []any{}})), false},
		{"M4", "no_rare_goods_list", rareGoods(row(m4, map[string]any{"home_rare_goods": nil})), false},
		{"M4", "a_good_with_no_name", rareGoods(row(m4, map[string]any{"home_rare_goods": []any{row(rareGood, map[string]any{"commodity": ""})}})), false},
		{"M4", "a_good_below_zero", rareGoods(row(m4, map[string]any{"home_rare_goods": []any{rareGood, row(rareGood, map[string]any{"supply": -1.0})}})), false},
		{"M4", "a_good_with_no_price", rareGoods(row(m4, map[string]any{"home_rare_goods": []any{row(rareGood, map[string]any{"price_cr": nil})}})), false},
		{"M4", "too_far", rareGoods(row(m4, map[string]any{"distance_ly": 30.01})), false},
		{"M4", "too_old", rareGoods(row(m4, map[string]any{"market_age_hours": 721.0})), false},
		{"M4", "fleet_carrier", rareGoods(row(m4, map[string]any{"kind": "fleet_carrier"})), false},
		{"M4", "out_of_order", rareGoods(m4, row(m4, map[string]any{"distance_ly": 1.0})), false},

		{"M5", "right", market("Lavian Brandy", m5, row(m5, map[string]any{"distance_ly": 30.0, "home_station": nil})), true},
		{"M5", "empty", market("Lavian Brandy"), true},
		{"M5", "other_commodity", market("Lavian Brandy Two", m5), false},
		{"M5", "not_marked_rare", market("Lavian Brandy", row(m5, map[string]any{"rare_good": nil, "home_station": nil})), false},
		{"M5", "too_far", market("Lavian Brandy", row(m5, map[string]any{"distance_ly": 30.5})), false},
		{"M5", "fleet_carrier", market("Lavian Brandy", row(m5, map[string]any{"kind": "fleet_carrier"})), false},
		{"M5", "out_of_order", market("Lavian Brandy", row(m5, map[string]any{"distance_ly": 2.0}), m5), false},

		{"M6", "right", market("Gold", m6, row(m6, map[string]any{"price_cr": 56000.0, "distance_ly": 3.0}), row(m6, map[string]any{"price_cr": 51000.0})), true},
		{"M6", "right_with_a_warning", row(market("Gold", m6), map[string]any{"warnings": []any{"A warning."}}), true},
		{"M6", "empty", market("Gold"), true},
		{"M6", "other_commodity", market("Silver", m6), false},
		{"M6", "no_commodity", market(nil, m6), false},
		{"M6", "cheaper_first", market("Gold", m6, row(m6, map[string]any{"price_cr": 56001.0})), false},
		{"M6", "too_far", market("Gold", row(m6, map[string]any{"distance_ly": 60.01})), false},
		{"M6", "no_real_demand", market("Gold", row(m6, map[string]any{"quantity": 1.0})), false},
		{"M6", "too_old", market("Gold", row(m6, map[string]any{"market_age_hours": 73.0})), false},
		{"M6", "no_trader", market("Gold", row(m6, map[string]any{"material_trader": nil})), false},
		{"M6", "another_trader", market("Gold", row(m6, map[string]any{"material_trader": "encoded"})), false},
		{"M6", "fleet_carrier", market("Gold", row(m6, map[string]any{"kind": "fleet_carrier"})), false},

		{"M7", "right", scanned(market("Tritium", m7, m7Carrier), 5.0, 3.0), true},
		{"M7", "whole_page_left_out", scanned(market("Tritium"), 25.0, 25.0), true},
		{"M7", "an_unknown_carrier", scanned(market("Tritium", m7, row(m7Carrier, map[string]any{"carrier_docking_access": "unknown"})), 2.0, 0.0), true},
		{"M7", "a_squadron_carrier", scanned(market("Tritium", row(m7Carrier, map[string]any{"carrier_docking_access": "squadron"})), 1.0, 0.0), false},
		{"M7", "a_carrier_with_no_access", scanned(market("Tritium", row(m7Carrier, map[string]any{"carrier_docking_access": nil})), 1.0, 0.0), false},
		{"M7", "other_commodity", scanned(market("Gold", m7), 1.0, 0.0), false},
		{"M7", "a_settlement", scanned(market("Tritium", row(m7, map[string]any{"kind": "settlement"})), 1.0, 0.0), false},
		{"M7", "out_of_order", scanned(market("Tritium", m7Carrier, m7), 2.0, 0.0), false},
		{"M7", "too_little", scanned(market("Tritium", row(m7, map[string]any{"quantity": 999.0})), 1.0, 0.0), false},
		{"M7", "too_far", scanned(market("Tritium", row(m7, map[string]any{"distance_ly": 100.01})), 1.0, 0.0), false},
		{"M7", "too_old", scanned(market("Tritium", row(m7, map[string]any{"market_age_hours": 721.0})), 1.0, 0.0), false},
		{"M7", "more_than_a_page", scanned(market("Tritium", m7), 26.0, 25.0), false},
		{"M7", "no_counts", market("Tritium", m7), false},

		{"M8", "right", market("Tritium", row(m8, map[string]any{"distance_ly": 0.0, "price_cr": 50208.0}), m8, row(m8, map[string]any{"distance_ly": 50.0, "price_cr": 1.0})), true},
		{"M8", "empty", market("Tritium"), true},
		{"M8", "other_commodity", market("Gold", m8), false},
		{"M8", "too_dear", market("Tritium", row(m8, map[string]any{"price_cr": 51001.0})), false},
		{"M8", "not_for_sale", market("Tritium", row(m8, map[string]any{"price_cr": 0.0})), false},
		{"M8", "no_price", market("Tritium", row(m8, map[string]any{"price_cr": nil})), false},
		{"M8", "too_little_stock", market("Tritium", row(m8, map[string]any{"quantity": 9999.0})), false},
		{"M8", "too_far", market("Tritium", row(m8, map[string]any{"distance_ly": 50.01})), false},
		{"M8", "too_old", market("Tritium", row(m8, map[string]any{"market_age_hours": 73.0})), false},
		{"M8", "cheapest_first", market("Tritium", row(m8, map[string]any{"distance_ly": 30.0, "price_cr": 40000.0}), m8), false},

		{"M9", "right", brandyFrom(m9), true},
		{"M9", "in_stock", brandyFrom(row(m9, map[string]any{"home_rare_goods": []any{row(brandy, map[string]any{"price_cr": 3500.0, "supply": 24.0})}})), true},
		{"M9", "empty", brandyFrom(), false},
		{"M9", "two_stations", brandyFrom(m9, m9), false},
		{"M9", "another_good_beside_it", brandyFrom(row(m9, map[string]any{"home_rare_goods": []any{brandy, rareGood}})), false},
		{"M9", "another_good", brandyFrom(row(m9, map[string]any{"home_rare_goods": []any{rareGood}})), false},
		{"M9", "no_good", brandyFrom(row(m9, map[string]any{"home_rare_goods": []any{}})), false},
		{"M9", "not_marked_rare", brandyFrom(row(m9, map[string]any{"rare_good": nil})), false},
		{"M9", "not_its_home_station", brandyFrom(row(m9, map[string]any{"home_station": false})), false},
		{"M9", "other_commodity", row(brandyFrom(m9), map[string]any{"commodity": "Example Brandy"}), false},
		{"M9", "not_a_rare_goods_search", row(brandyFrom(m9), map[string]any{"rare_goods": nil}), false},

		{"MK1", "right", mk1, true},
		{"MK1", "right_on_a_later_page", row(mk1, map[string]any{"total": 177.0, "page": 1.0}), true},
		{"MK1", "right_with_no_row", row(stationMarket("Daedalus"), map[string]any{"market_updated_at": nil, "market_age_hours": nil, "hint": "A hint."}), true},
		{"MK1", "right_with_a_list", row(mk1, map[string]any{"prohibited_note": nil, "prohibited_commodities": []any{"Example Narcotics"}}), true},
		{"MK1", "neither_for_sale_nor_wanted", stationMarket("Daedalus", wantedGood, row(goodForSale, map[string]any{"for_sale": false, "supply": 0.0})), false},
		{"MK1", "for_sale_with_no_supply", stationMarket("Daedalus", wantedGood, row(goodForSale, map[string]any{"supply": 0.0})), false},
		{"MK1", "not_for_sale_with_a_supply", stationMarket("Daedalus", row(wantedGood, map[string]any{"supply": 5.0}), goodForSale), false},
		{"MK1", "wanted_with_a_demand_of_1", stationMarket("Daedalus", row(wantedGood, map[string]any{"demand": 1.0}), goodForSale), false},
		{"MK1", "not_wanted_with_a_demand", stationMarket("Daedalus", wantedGood, row(goodForSale, map[string]any{"demand": 2.0})), false},
		{"MK1", "marks_missing", stationMarket("Daedalus", wantedGood, row(goodForSale, map[string]any{"wanted": nil})), false},
		{"MK1", "price_below_zero", stationMarket("Daedalus", row(wantedGood, map[string]any{"sell_price_cr": -1.0}), goodForSale), false},
		{"MK1", "no_commodity", stationMarket("Daedalus", wantedGood, row(goodForSale, map[string]any{"commodity": ""})), false},
		{"MK1", "out_of_order", stationMarket("Daedalus", goodForSale, wantedGood), false},
		{"MK1", "out_of_order_within_a_category", stationMarket("Daedalus", wantedGood, row(wantedGood, map[string]any{"commodity": "Example Coffee"})), false},
		{"MK1", "in_order_ignoring_case", stationMarket("Daedalus", wantedGood, row(wantedGood, map[string]any{"commodity": "example wine"})), true},
		{"MK1", "another_station", stationMarket("Example Station", wantedGood, goodForSale), false},
		{"MK1", "another_system", row(mk1, map[string]any{"station": row(marketStation, map[string]any{"system": "Achenar"})}), false},
		{"MK1", "not_at_0_ly", row(mk1, map[string]any{"station": row(marketStation, map[string]any{"distance_ly": 4.38})}), false},
		{"MK1", "from_another_system", row(mk1, map[string]any{"reference_system": "Achenar"}), false},
		{"MK1", "total_below_the_rows", row(mk1, map[string]any{"total": 1.0}), false},
		{"MK1", "no_total", row(mk1, map[string]any{"total": nil}), false},
		{"MK1", "not_traded_below_zero", row(mk1, map[string]any{"not_traded": -1.0}), false},
		{"MK1", "no_other_stations_named", row(mk1, map[string]any{"other_stations_named": nil}), false},
		{"MK1", "commodities_null", row(mk1, map[string]any{"commodities": nil}), false},
		{"MK1", "rows_with_no_market_time", row(mk1, map[string]any{"market_updated_at": nil, "market_age_hours": nil}), false},
		{"MK1", "a_blank_prohibited_name", row(mk1, map[string]any{"prohibited_note": nil, "prohibited_commodities": []any{"Example Narcotics", ""}}), false},

		{"MK2", "right_with_a_list", mk2Listed, true},
		{"MK2", "right_with_the_note", mk2, true},
		{"MK2", "right_with_no_row", row(stationMarket("Abraham Lincoln"), map[string]any{"market_updated_at": nil, "market_age_hours": nil, "hint": "A hint."}), true},
		{"MK2", "both", row(mk2Listed, map[string]any{"prohibited_note": "A note."}), false},
		{"MK2", "neither", row(mk2, map[string]any{"prohibited_note": nil}), false},
		{"MK2", "an_empty_note", row(mk2, map[string]any{"prohibited_note": ""}), false},
		{"MK2", "an_empty_list", row(mk2, map[string]any{"prohibited_note": nil, "prohibited_commodities": []any{}}), false},
		{"MK2", "a_blank_prohibited_name", row(mk2Listed, map[string]any{"prohibited_commodities": []any{"Example Narcotics", ""}}), false},
		{"MK2", "a_list_of_another_shape", row(mk2Listed, map[string]any{"prohibited_commodities": "Example Narcotics"}), false},
		{"MK2", "another_station", row(mk2Listed, map[string]any{"station": marketStation}), false},
		{"MK2", "breaks_the_market_rules", row(mk2Listed, map[string]any{"total": 1.0}), false},

		{"P1", "right", result(p1, row(p1, map[string]any{"ships": []any{map[string]any{"name": "Python MkII"}}, "distance_ly": 4.0})), true},
		{"P1", "empty", result(), true},
		{"P1", "plain_python", result(row(p1, map[string]any{"ships": []any{map[string]any{"name": "Python", "price_cr": 56978180.0}}})), false},
		{"P1", "no_ships_list", result(row(p1, map[string]any{"ships": nil})), false},
		{"P1", "ships_not_a_list", result(row(p1, map[string]any{"ships": "Python MkII"})), false},
		{"P1", "ship_not_an_object", result(row(p1, map[string]any{"ships": []any{"Python MkII"}})), false},
		{"P1", "too_old", result(row(p1, map[string]any{"shipyard_age_days": 31.0})), false},
		{"P1", "no_age", result(row(p1, map[string]any{"shipyard_age_days": nil})), false},
		{"P1", "out_of_order", result(row(p1, map[string]any{"distance_ly": 1.0}), p1), false},

		{"P2", "right", result(p2, row(p2, map[string]any{"modules": []any{fsd(4, "A"), fsd(5, "A")}, "distance_ly": 6.98})), true},
		{"P2", "other_class", result(row(p2, map[string]any{"modules": []any{fsd(6, "A")}})), false},
		{"P2", "other_rating", result(row(p2, map[string]any{"modules": []any{fsd(5, "B")}})), false},
		{"P2", "class_and_rating_on_different_offers", result(row(p2, map[string]any{"modules": []any{fsd(5, "B"), fsd(4, "A")}})), false},
		{"P2", "other_module", result(row(p2, map[string]any{"modules": []any{map[string]any{"name": "Fuel Scoop", "class": 5.0, "rating": "A"}}})), false},
		{"P2", "class_as_text", result(row(p2, map[string]any{"modules": []any{map[string]any{"name": "Frame Shift Drive", "class": "5", "rating": "A"}}})), false},
		{"P2", "too_old", result(row(p2, map[string]any{"outfitting_age_days": 31.0})), false},
		{"P2", "out_of_order", result(row(p2, map[string]any{"distance_ly": 7.0}), p2), false},

		{"P3", "right", result(p3, row(p3, map[string]any{"modules": []any{life, map[string]any{"name": "Fuel Scoop", "class": 6.0, "rating": "A", "price_cr": 1.0}}})), true},
		{"P3", "no_life_support", result(row(p3, map[string]any{"modules": []any{scoop}})), false},
		{"P3", "no_fuel_scoop", result(row(p3, map[string]any{"modules": []any{life}})), false},
		{"P3", "scoop_of_other_rating", result(row(p3, map[string]any{"modules": []any{life, map[string]any{"name": "Fuel Scoop", "class": 6.0, "rating": "B"}}})), false},
		{"P3", "medium_pad", result(row(p3, map[string]any{"largest_pad": "medium"})), false},

		{"P4", "right", result(p4, row(p4, map[string]any{"modules": []any{fsd(5, "B"), fsd(5, "A")}, "distance_ly": 60.0})), true},
		{"P4", "empty", result(), true},
		{"P4", "other_rating", result(row(p4, map[string]any{"modules": []any{fsd(5, "B")}})), false},
		{"P4", "sco_drive", result(row(p4, map[string]any{"modules": []any{row(fsd(5, "A"), map[string]any{"name": "Frame Shift Drive (SCO)"})}})), false},
		{"P4", "too_far", result(row(p4, map[string]any{"distance_ly": 60.01})), false},
		{"P4", "too_old", result(row(p4, map[string]any{"outfitting_age_days": 31.0})), false},
		{"P4", "no_broker", result(row(p4, map[string]any{"technology_broker": nil})), false},
		{"P4", "another_broker", result(row(p4, map[string]any{"technology_broker": "guardian"})), false},
		{"P4", "out_of_order", result(row(p4, map[string]any{"distance_ly": 17.0}), p4), false},

		{"P5", "right", result(p5, row(p5, map[string]any{"ships": append([]any{python}, pythonAt(48431453.0)...), "distance_ly": 50.0})), true},
		{"P5", "empty", result(), true},
		{"P5", "too_dear", result(row(p5, map[string]any{"ships": pythonAt(50000001.0)})), false},
		{"P5", "no_price", result(row(p5, map[string]any{"ships": pythonAt(nil)})), false},
		{"P5", "the_price_of_another_ship", result(row(p5, map[string]any{"ships": append(pythonAt(56978180.0), map[string]any{"name": "Adder", "price_cr": 74638.0})})), false},
		{"P5", "python_mk_ii", result(row(p5, map[string]any{"ships": []any{row(python, map[string]any{"price_cr": 40000000.0})}})), false},
		{"P5", "too_far", result(row(p5, map[string]any{"distance_ly": 50.01})), false},
		{"P5", "too_old", result(row(p5, map[string]any{"shipyard_age_days": 31.0})), false},
		{"P5", "out_of_order", result(row(p5, map[string]any{"distance_ly": 9.0}), p5), false},

		{"B1", "right", bodies(b1, row(b1, map[string]any{"distance_ly": 49.99, "materials": []any{share("Iron", 30.0), share("Polonium", 1.5)}})), true},
		{"B1", "empty", bodies(), true},
		{"B1", "no_bodies_list", map[string]any{}, false},
		{"B1", "rows_under_stations", result(b1), false},
		{"B1", "not_landable", bodies(row(b1, map[string]any{"landable": false})), false},
		{"B1", "no_landable", bodies(row(b1, map[string]any{"landable": nil})), false},
		{"B1", "too_far", bodies(row(b1, map[string]any{"distance_ly": 50.01})), false},
		{"B1", "no_materials", bodies(row(b1, map[string]any{"materials": nil})), false},
		{"B1", "empty_materials", bodies(row(b1, map[string]any{"materials": []any{}})), false},
		{"B1", "other_material", bodies(row(b1, map[string]any{"materials": []any{share("Tin", 2.0)}})), false},
		{"B1", "too_little_polonium", bodies(row(b1, map[string]any{"materials": []any{share("Polonium", 0.99)}})), false},
		{"B1", "share_on_another_entry", bodies(row(b1, map[string]any{"materials": []any{share("Polonium", 0.5), share("Tin", 2.0)}})), false},
		{"B1", "share_as_text", bodies(row(b1, map[string]any{"materials": []any{share("Polonium", "1.5")}})), false},
		{"B1", "out_of_order", bodies(row(b1, map[string]any{"distance_ly": 5.0}), b1), false},

		{"B2", "right", bodies(b2, row(b2, map[string]any{"distance_ly": 6.0, "signals": []any{signal("biological", 12.0)}})), true},
		{"B2", "empty", bodies(), true},
		{"B2", "too_far", bodies(row(b2, map[string]any{"distance_ly": 100.01})), false},
		{"B2", "too_few", bodies(row(b2, map[string]any{"signals": []any{signal("biological", 2.0)}})), false},
		{"B2", "count_on_another_kind", bodies(row(b2, map[string]any{"signals": []any{signal("biological", 1.0), signal("geological", 5.0)}})), false},
		{"B2", "no_signals", bodies(row(b2, map[string]any{"signals": nil})), false},
		{"B2", "signal_not_an_object", bodies(row(b2, map[string]any{"signals": []any{"biological"}})), false},

		{"B3", "right", bodies(b3, row(b3, map[string]any{"distance_ly": 6.0})), true},
		{"B3", "in_the_second_ring", bodies(row(b3, map[string]any{"rings": []any{ring(hotspot("Platinum", 2.0)), ring(hotspot("Painite", 4.0))}})), true},
		{"B3", "empty", bodies(), true},
		{"B3", "no_rings", bodies(row(b3, map[string]any{"rings": nil})), false},
		{"B3", "no_painite", bodies(row(b3, map[string]any{"rings": []any{ring(hotspot("Platinum", 2.0))}})), false},
		{"B3", "no_hotspots", bodies(row(b3, map[string]any{"rings": []any{map[string]any{"name": "A Ring", "type": "icy"}}})), false},
		{"B3", "hotspots_not_a_list", bodies(row(b3, map[string]any{"rings": []any{map[string]any{"name": "A Ring", "hotspots": "Painite"}}})), false},
		{"B3", "no_painite_count", bodies(row(b3, map[string]any{"rings": []any{ring(hotspot("Painite", 0.0))}})), false},
		{"B3", "out_of_order", bodies(row(b3, map[string]any{"distance_ly": 7.0}), b3), false},

		// Each of the three strengths is right.
		{"B4", "right", bodies(
			row(b4, map[string]any{"distance_ly": 0.0}),
			row(b4, map[string]any{"volcanism": "Water Geysers"}),
			row(b4, map[string]any{"volcanism": "Minor Water Geysers", "distance_ly": 99.99}),
		), true},
		{"B4", "empty", bodies(), true},
		{"B4", "not_landable", bodies(row(b4, map[string]any{"landable": false})), false},
		{"B4", "too_far", bodies(row(b4, map[string]any{"distance_ly": 100.01})), false},
		{"B4", "thin_atmosphere", bodies(row(b4, map[string]any{"atmosphere": "Thin Ammonia"})), false},
		{"B4", "no_atmosphere_shown", bodies(row(b4, map[string]any{"atmosphere": nil})), false},
		{"B4", "other_volcanism", bodies(row(b4, map[string]any{"volcanism": "Major Silicate Vapour Geysers"})), false},
		{"B4", "no_volcanism_recorded", bodies(row(b4, map[string]any{"volcanism": nil})), false},
		{"B4", "no_volcanism", bodies(row(b4, map[string]any{"volcanism": "No volcanism"})), false},
		{"B4", "volcanism_not_a_string", bodies(row(b4, map[string]any{"volcanism": []any{"Water Geysers"}})), false},
		{"B4", "out_of_order", bodies(row(b4, map[string]any{"distance_ly": 7.0}), b4), false},

		// A system in the unoccupied state, whether Spansh names a Power for
		// it or not.
		{"B5", "right", bodies(b5, row(b5, map[string]any{"distance_ly": 100.0, "system_controlling_power": nil})), true},
		{"B5", "empty", bodies(), true},
		{"B5", "controlled", bodies(row(b5, map[string]any{"system_power_state": "fortified"})), false},
		{"B5", "no_state", bodies(row(b5, map[string]any{"system_power_state": nil})), false},
		{"B5", "no_icy_ring", bodies(row(b5, map[string]any{"rings": []any{map[string]any{"name": "A Ring", "type": "rocky"}}})), false},
		{"B5", "no_rings", bodies(row(b5, map[string]any{"rings": nil})), false},
		{"B5", "too_far", bodies(row(b5, map[string]any{"distance_ly": 100.01})), false},
		{"B5", "out_of_order", bodies(row(b5, map[string]any{"distance_ly": 50.0}), b5), false},

		// Any Powerplay state, so long as the Power controls the system.
		{"B6", "right", bodies(b6, row(b6, map[string]any{"distance_ly": 20.0, "system_power_state": "fortified"})), true},
		{"B6", "empty", bodies(), true},
		{"B6", "another_power", bodies(row(b6, map[string]any{"system_controlling_power": "Yuri Grom"})), false},
		{"B6", "no_power", bodies(row(b6, map[string]any{"system_controlling_power": nil})), false},
		{"B6", "no_icy_ring", bodies(row(b6, map[string]any{"rings": []any{map[string]any{"name": "A Ring", "type": "metallic"}}})), false},
		{"B6", "too_far", bodies(row(b6, map[string]any{"distance_ly": 20.01})), false},
		{"B6", "out_of_order", bodies(row(b6, map[string]any{"distance_ly": 9.88}), b6), false},

		// Either genus is right, beside any other.
		{"B7", "right", bodies(b7, row(b7, map[string]any{"distance_ly": 50.0, "genera": []any{"stratum", "fungoida"}})), true},
		{"B7", "empty", bodies(), true},
		{"B7", "too_far", bodies(row(b7, map[string]any{"distance_ly": 50.01})), false},
		{"B7", "no_genera", bodies(row(b7, map[string]any{"genera": nil})), false},
		{"B7", "another_genus_only", bodies(row(b7, map[string]any{"genera": []any{"stratum"}})), false},
		{"B7", "spansh_name", bodies(row(b7, map[string]any{"genera": []any{"Bacterial"}})), false},
		{"B7", "genera_not_a_list", bodies(row(b7, map[string]any{"genera": "bacterium"})), false},
		{"B7", "out_of_order", bodies(row(b7, map[string]any{"distance_ly": 9.88}), b7), false},

		{"B8", "right", bodies(b8), true},
		{"B8", "empty", bodies(), false},
		{"B8", "another_body", bodies(row(b8, map[string]any{"name": "Shinrarta Dezhra A 1 a"})), false},
		{"B8", "another_beside_it", bodies(b8, row(b8, map[string]any{"name": "Shinrarta Dezhra A 2"})), false},
		{"B8", "twice", bodies(b8, b8), false},
		{"B8", "another_system", bodies(row(b8, map[string]any{"system": "Sol"})), false},

		// A share may rise by up to 0.0001 over the lowest before it, and a
		// row without one stands after all that have one.
		{"B9", "right", bodies(row(b9, map[string]any{"sort_value": 1.089019, "distance_ly": 50.0}), b9, row(b9, map[string]any{"sort_value": 0.688}), row(b9, map[string]any{"sort_value": nil})), true},
		{"B9", "equal_shares", bodies(b9, b9), true},
		{"B9", "rises_within_the_rounding", bodies(b9, row(b9, map[string]any{"sort_value": 1.067238})), true},
		{"B9", "empty", bodies(), true},
		{"B9", "rising_order", bodies(b9, row(b9, map[string]any{"sort_value": 1.067468})), false},
		{"B9", "climbs_step_by_step", bodies(b9, row(b9, map[string]any{"sort_value": 1.067238}), row(b9, map[string]any{"sort_value": 1.067308})), false},
		{"B9", "no_sort_value_before_one", bodies(b9, row(b9, map[string]any{"sort_value": nil}), row(b9, map[string]any{"sort_value": 0.688})), false},
		{"B9", "no_sort_value_on_any_row", bodies(row(b9, map[string]any{"sort_value": nil})), false},
		{"B9", "sort_value_as_text", bodies(row(b9, map[string]any{"sort_value": "1.067168"})), false},
		{"B9", "not_landable", bodies(row(b9, map[string]any{"landable": false})), false},
		{"B9", "too_far", bodies(row(b9, map[string]any{"distance_ly": 50.01})), false},

		{"Y1", "right", systems(y1, row(y1, map[string]any{"distance_ly": 30.0})), true},
		{"Y1", "empty", systems(), true},
		{"Y1", "main_state_only", systems(row(y1, map[string]any{"factions": []any{faction("Boom")}})), true},
		{"Y1", "active_state_only", systems(row(y1, map[string]any{"factions": []any{faction("War", "War", "Boom")}})), true},
		{"Y1", "no_systems_list", map[string]any{}, false},
		{"Y1", "rows_under_bodies", bodies(y1), false},
		{"Y1", "too_far", systems(row(y1, map[string]any{"distance_ly": 30.01})), false},
		{"Y1", "no_faction_in_boom", systems(row(y1, map[string]any{"factions": []any{faction("None"), faction("War", "War")}})), false},
		{"Y1", "other_states_only", systems(row(y1, map[string]any{"factions": []any{faction("Bust", "Bust", "Election")}})), false},
		{"Y1", "no_factions", systems(row(y1, map[string]any{"factions": nil})), false},
		{"Y1", "empty_factions", systems(row(y1, map[string]any{"factions": []any{}})), false},
		{"Y1", "active_states_not_a_list", systems(row(y1, map[string]any{"factions": []any{
			map[string]any{"name": "F", "state": "War", "active_states": "Boom"},
		}})), false},
		{"Y1", "faction_not_an_object", systems(row(y1, map[string]any{"factions": []any{"Boom"}})), false},
		{"Y1", "out_of_order", systems(row(y1, map[string]any{"distance_ly": 5.0}), y1), false},

		{"Y2", "right", systems(y2, row(y2, map[string]any{"distance_ly": 3.0})), true},
		{"Y2", "empty", systems(), true},
		{"Y2", "federation", systems(row(y2, map[string]any{"allegiance": "federation"})), false},
		{"Y2", "no_allegiance", systems(row(y2, map[string]any{"allegiance": nil})), false},
		{"Y2", "medium_security", systems(row(y2, map[string]any{"security": "medium"})), false},
		{"Y2", "no_security", systems(row(y2, map[string]any{"security": nil})), false},
		{"Y2", "too_far", systems(row(y2, map[string]any{"distance_ly": 50.01})), false},
		{"Y2", "spansh_spelling", systems(row(y2, map[string]any{"allegiance": "Empire"})), false},

		{"Y3", "right", systems(y3, row(y3, map[string]any{"distance_ly": 5.0})), true},
		{"Y3", "empty", systems(), true},
		{"Y3", "other_power", systems(row(y3, map[string]any{"controlling_power": "Li Yong-Rui"})), false},
		{"Y3", "no_controlling_power", systems(row(y3, map[string]any{"controlling_power": nil})), false},
		{"Y3", "too_far", systems(row(y3, map[string]any{"distance_ly": 40.01})), false},
		{"Y3", "no_distance", systems(row(y3, map[string]any{"distance_ly": nil})), false},

		{"Y4", "right", systems(y4), true},
		{"Y4", "empty", systems(), true},
		{"Y4", "other_system", systems(y4, row(y4, map[string]any{"name": "Mintaka", "distance_ly": 0.0})), false},
		{"Y4", "no_name", systems(row(y4, map[string]any{"name": nil})), false},
		{"Y4", "not_the_system", systems(row(y4, map[string]any{"distance_ly": 0.01})), false},
		{"Y4", "no_distance", systems(row(y4, map[string]any{"distance_ly": nil})), false},
		{"Y4", "rows_under_stations", result(y4), false},

		{"Y5", "right", systems(y5, row(y5, map[string]any{"distance_ly": 3.0, "security": "low_criminal"}),
			row(y5, map[string]any{"security": "high_criminal"})), true},
		{"Y5", "empty", systems(), true},
		{"Y5", "anarchy", systems(row(y5, map[string]any{"security": "anarchy"})), false},
		{"Y5", "high_security", systems(row(y5, map[string]any{"security": "high"})), false},
		{"Y5", "no_security", systems(row(y5, map[string]any{"security": nil})), false},
		{"Y5", "spansh_raw_value", systems(row(y5, map[string]any{"security": "$GALAXY_MAP_SECURITY_low_criminal;"})), false},
		{"Y5", "too_far", systems(row(y5, map[string]any{"distance_ly": 100.01})), false},
		{"Y5", "no_distance", systems(row(y5, map[string]any{"distance_ly": nil})), false},

		// Another faction may be shown beside the one named, and may control
		// the system.
		{"Y6", "right", systems(y6, row(y6, map[string]any{"name": "Example One", "distance_ly": 4.38, "controlling_faction": "Example Union",
			"factions": []any{otherFaction, present}})), true},
		{"Y6", "empty", systems(), true},
		{"Y6", "no_such_faction", systems(row(y6, map[string]any{"factions": []any{otherFaction}})), false},
		{"Y6", "no_factions", systems(row(y6, map[string]any{"factions": nil})), false},
		{"Y6", "other_capitals", systems(row(y6, map[string]any{"factions": []any{row(present, map[string]any{"name": "mother gaia"})}})), false},
		{"Y6", "out_of_order", systems(row(y6, map[string]any{"distance_ly": 5.0}), y6), false},
		{"Y6", "no_distance", systems(y6, row(y6, map[string]any{"distance_ly": nil})), false},

		{"Y7", "right", systems(y7, row(y7, map[string]any{"name": "Example One", "distance_ly": 4.38,
			"factions": []any{controls, otherFaction}})), true},
		{"Y7", "empty", systems(), true},
		{"Y7", "other_controller", systems(row(y7, map[string]any{"controlling_faction": "Example Union"})), false},
		{"Y7", "no_controller", systems(row(y7, map[string]any{"controlling_faction": nil})), false},
		{"Y7", "not_marked", systems(row(y7, map[string]any{"factions": []any{present}})), false},
		{"Y7", "another_marked", systems(row(y7, map[string]any{"factions": []any{present, row(otherFaction, map[string]any{"controls_system": true})}})), false},
		{"Y7", "no_factions", systems(row(y7, map[string]any{"factions": nil})), false},
		{"Y7", "out_of_order", systems(row(y7, map[string]any{"distance_ly": 5.0}), y7), false},
		{"Y7", "no_distance", systems(y7, row(y7, map[string]any{"distance_ly": nil})), false},

		{"Y8", "right", counted(10.0, 1.0, row(y8, map[string]any{"name": "Test", "distance_ly": 1.0, "controlling_faction": nil}), y8,
			row(y8, map[string]any{"name": "Barnard's Star", "distance_ly": 5.95}), row(y8, map[string]any{"distance_ly": 6.0}),
			row(y8, map[string]any{"distance_ly": 7.0}), row(y8, map[string]any{"distance_ly": 8.0}), row(y8, map[string]any{"distance_ly": 9.0}),
			row(y8, map[string]any{"distance_ly": 10.0}), row(y8, map[string]any{"distance_ly": 15.0})), true},
		{"Y8", "empty", counted(0.0, 0.0), true},
		{"Y8", "whole_page_left_out", counted(3.0, 3.0), true},
		{"Y8", "sol_shown", counted(2.0, 0.0, row(y8, map[string]any{"name": "Sol", "distance_ly": 0.0}), y8), false},
		{"Y8", "too_far", counted(1.0, 0.0, row(y8, map[string]any{"distance_ly": 15.01})), false},
		{"Y8", "out_of_order", counted(2.0, 0.0, row(y8, map[string]any{"distance_ly": 5.0}), y8), false},
		{"Y8", "no_distance", counted(1.0, 0.0, row(y8, map[string]any{"distance_ly": nil})), false},
		{"Y8", "counts_disagree", counted(3.0, 1.0, y8), false},
		{"Y8", "more_than_a_page", counted(11.0, 10.0, y8), false},
		{"Y8", "no_systems_scanned", counted(nil, 0.0, y8), false},
		{"Y8", "no_systems_dropped", counted(1.0, nil, y8), false},
		{"Y8", "count_as_text", counted("1", 0.0, y8), false},

		{"Y9", "right", systems(y9, row(y9, map[string]any{"distance_ly": 50.0, "powers": []any{"Jerome Archer"}})), true},
		{"Y9", "empty", systems(), true},
		{"Y9", "power_not_listed", systems(row(y9, map[string]any{"powers": []any{"Aisling Duval"}})), false},
		{"Y9", "no_powers", systems(row(y9, map[string]any{"powers": nil})), false},
		{"Y9", "other_state", systems(row(y9, map[string]any{"power_state": "fortified"})), false},
		{"Y9", "too_far", systems(row(y9, map[string]any{"distance_ly": 50.01})), false},
		{"Y9", "out_of_order", systems(row(y9, map[string]any{"distance_ly": 30.0}), y9), false},

		{"Y10", "right", byJerome(y10, row(y10, map[string]any{"distance_ly": 15.0, "controlling_power": "Yuri Grom", "power_state": "exploited"})), true},
		{"Y10", "empty", byJerome(), true},
		{"Y10", "his_own_system", byJerome(row(y10, map[string]any{"controlling_power": "Jerome Archer", "pledge_role": "reinforcement"})), false},
		{"Y10", "role_against_the_rule", byJerome(row(y10, map[string]any{"controlling_power": "Jerome Archer"})), false},
		{"Y10", "unoccupied", byJerome(row(y10, map[string]any{"power_state": "unoccupied"})), false},
		{"Y10", "no_role", byJerome(row(y10, map[string]any{"pledge_role": nil})), false},
		{"Y10", "too_far", byJerome(row(y10, map[string]any{"distance_ly": 15.01})), false},
		{"Y10", "out_of_order", byJerome(row(y10, map[string]any{"distance_ly": 9.0}), y10), false},
		{"Y10", "no_role_power", systems(y10), false},
		{"Y10", "other_role_power", row(byJerome(y10), map[string]any{"role_power": "Aisling Duval"}), false},
		{"Y10", "said_to_be_pledged", row(byJerome(y10), map[string]any{"role_power_is_pledged_power": true, "pledge_as_of": "2026-12-12T11:00:00Z"}), false},

		{"Y11", "right", byJerome(y11, row(y11, map[string]any{"name": "LHS 183", "distance_ly": 50.0, "controlling_power": "Jerome Archer", "matching_stations": 3.0})), true},
		{"Y11", "empty", byJerome(), true},
		{"Y11", "no_matching_station", byJerome(row(y11, map[string]any{"matching_station": nil})), false},
		{"Y11", "no_count", byJerome(row(y11, map[string]any{"matching_stations": nil})), false},
		{"Y11", "count_of_none", byJerome(row(y11, map[string]any{"matching_stations": 0.0})), false},
		{"Y11", "station_without_a_name", byJerome(row(y11, map[string]any{"matching_station": map[string]any{"name": "", "arrival_ls": 6.0, "largest_pad": "medium"}})), false},
		{"Y11", "station_without_a_pad", byJerome(row(y11, map[string]any{"matching_station": map[string]any{"name": "Example Terminal", "arrival_ls": 6.0}})), false},
		{"Y11", "station_not_an_object", byJerome(row(y11, map[string]any{"matching_station": "Example Terminal"})), false},
		{"Y11", "not_listed", byJerome(row(y11, map[string]any{"powers": []any{"Aisling Duval"}})), false},
		{"Y11", "controlled", byJerome(row(y11, map[string]any{"power_state": "fortified", "controlling_power": "Aisling Duval"})), false},
		{"Y11", "no_role", byJerome(row(y11, map[string]any{"pledge_role": nil})), false},
		{"Y11", "too_far", byJerome(row(y11, map[string]any{"distance_ly": 50.01})), false},
		{"Y11", "out_of_order", byJerome(row(y11, map[string]any{"distance_ly": 30.0}), y11), false},
		{"Y11", "no_role_power", systems(y11), false},
		{"Y11", "said_to_be_pledged", row(byJerome(y11), map[string]any{"role_power_is_pledged_power": true, "pledge_as_of": "2026-12-12T11:00:00Z"}), false},

		{"Y12", "right", pledgedAnswer(y12, row(y12, map[string]any{"name": "Ross 248", "distance_ly": 40.0, "power_state": "exploited"})), true},
		{"Y12", "empty", pledgedAnswer(), true},
		{"Y12", "another_power", pledgedAnswer(row(y12, map[string]any{"controlling_power": "Jerome Archer"})), false},
		{"Y12", "undermining", pledgedAnswer(row(y12, map[string]any{"controlling_power": "Jerome Archer", "pledge_role": "undermining"})), false},
		{"Y12", "unoccupied", pledgedAnswer(row(y12, map[string]any{"power_state": "unoccupied"})), false},
		{"Y12", "too_far", pledgedAnswer(row(y12, map[string]any{"distance_ly": 40.01})), false},
		{"Y12", "out_of_order", pledgedAnswer(row(y12, map[string]any{"distance_ly": 9.0}), y12), false},
		{"Y12", "named_system", row(pledgedAnswer(y12), map[string]any{"reference_is_player_location": nil}), false},
		{"Y12", "named_power", row(pledgedAnswer(y12), map[string]any{"role_power_is_pledged_power": nil}), false},
		{"Y12", "no_pledge_time", row(pledgedAnswer(y12), map[string]any{"pledge_as_of": nil}), false},
		{"Y12", "other_role_power", row(pledgedAnswer(y12), map[string]any{"role_power": "Jerome Archer"}), false},
		{"Y12", "from_another_system", row(pledgedAnswer(y12), map[string]any{"reference_system": "Achenar"}), false},

		{"Y13", "right", byJerome(y13), true},
		{"Y13", "another_controller", byJerome(row(y13, map[string]any{"controlling_power": "Aisling Duval", "pledge_role": "undermining"})), true},
		{"Y13", "unoccupied_and_listed", byJerome(row(y13, map[string]any{"power_state": "unoccupied", "pledge_role": "acquisition"})), true},
		// Spansh names a controlling Power for some unoccupied systems: the
		// state decides.
		{"Y13", "unoccupied_and_not_listed", byJerome(row(y13, map[string]any{"power_state": "unoccupied", "powers": []any{"Aisling Duval"}, "pledge_role": nil})), true},
		{"Y13", "no_powerplay", byJerome(row(y13, map[string]any{"controlling_power": nil, "power_state": nil, "powers": nil, "pledge_role": nil})), true},
		{"Y13", "role_against_the_rule", byJerome(row(y13, map[string]any{"pledge_role": "undermining"})), false},
		{"Y13", "unoccupied_marked_reinforcement", byJerome(row(y13, map[string]any{"power_state": "unoccupied"})), false},
		{"Y13", "role_missing", byJerome(row(y13, map[string]any{"pledge_role": nil})), false},
		{"Y13", "role_without_powerplay", byJerome(row(y13, map[string]any{"controlling_power": nil, "power_state": nil, "powers": nil})), false},
		{"Y13", "other_system", byJerome(row(y13, map[string]any{"name": "Achenar"})), false},
		{"Y13", "no_role_power", systems(y13), false},
		{"Y13", "said_to_be_pledged", row(byJerome(y13), map[string]any{"role_power_is_pledged_power": true}), false},

		{"Y14", "right", systems(y14, row(y14, map[string]any{"distance_ly": 60.0, "primary_economy": "Refinery"})), true},
		{"Y14", "empty", systems(), true},
		{"Y14", "other_government", systems(row(y14, map[string]any{"government": "Corporate"})), false},
		{"Y14", "the_inputs_word", systems(row(y14, map[string]any{"government": "criminal"})), false},
		{"Y14", "no_government", systems(row(y14, map[string]any{"government": nil})), false},
		{"Y14", "other_economy", systems(row(y14, map[string]any{"primary_economy": "High Tech"})), false},
		{"Y14", "no_economy", systems(row(y14, map[string]any{"primary_economy": nil})), false},
		{"Y14", "too_far", systems(row(y14, map[string]any{"distance_ly": 60.01})), false},
		{"Y14", "out_of_order", systems(row(y14, map[string]any{"distance_ly": 57.0}), y14), false},

		{"Y15", "right", systems(y15, row(y15, map[string]any{"distance_ly": 60.0, "factions": []any{influence(82.8)}})), true},
		{"Y15", "empty", systems(), true},
		{"Y15", "just_below", systems(row(y15, map[string]any{"factions": []any{influence(69.9), influence(30.1)}})), false},
		{"Y15", "two_factions_that_add_up", systems(row(y15, map[string]any{"factions": []any{influence(40.0), influence(40.0)}})), false},
		{"Y15", "no_influence", systems(row(y15, map[string]any{"factions": []any{influence(nil)}})), false},
		{"Y15", "no_factions", systems(row(y15, map[string]any{"factions": nil})), false},
		{"Y15", "too_far", systems(row(y15, map[string]any{"distance_ly": 60.01})), false},
		{"Y15", "out_of_order", systems(row(y15, map[string]any{"distance_ly": 29.0}), y15), false},

		{"Y16", "right", systems(y16, row(y16, map[string]any{"distance_ly": 50.0, "matching_station": largeAt(0, "large"), "matching_stations": 3.0})), true},
		{"Y16", "empty", systems(), true},
		{"Y16", "too_far_from_the_star", systems(row(y16, map[string]any{"matching_station": largeAt(100.1, "large")})), false},
		{"Y16", "medium_pad", systems(row(y16, map[string]any{"matching_station": largeAt(5, "medium")})), false},
		{"Y16", "no_matching_station", systems(row(y16, map[string]any{"matching_station": nil})), false},
		{"Y16", "station_not_an_object", systems(row(y16, map[string]any{"matching_station": "Example Terminal"})), false},
		{"Y16", "count_of_none", systems(row(y16, map[string]any{"matching_stations": 0.0})), false},
		{"Y16", "too_far", systems(row(y16, map[string]any{"distance_ly": 50.01})), false},
		{"Y16", "out_of_order", systems(row(y16, map[string]any{"distance_ly": 6.0}), y16), false},

		// The rows go by the figure, so the farthest can be first; and every
		// figure can be 0 just after a weekly reset.
		{"Y17", "right", systems(row(row(y17, undermined(180000)), map[string]any{"distance_ly": 50.0}), y17, row(y17, undermined(136324))), true},
		{"Y17", "every_figure_0", systems(row(y17, undermined(0)), row(y17, undermined(0))), true},
		{"Y17", "empty", systems(), true},
		{"Y17", "out_of_order", systems(row(y17, undermined(136324)), y17), false},
		{"Y17", "no_sort_value", systems(row(y17, map[string]any{"sort_value": nil})), false},
		{"Y17", "sort_value_of_another_figure", systems(row(y17, map[string]any{"sort_value": 18585.0})), false},
		{"Y17", "sort_value_as_text", systems(row(y17, map[string]any{"sort_value": "170369"})), false},
		{"Y17", "no_undermining", systems(row(y17, map[string]any{"power_undermining": nil})), false},
		{"Y17", "no_controlling_power", systems(row(y17, map[string]any{"controlling_power": nil})), false},
		{"Y17", "too_far", systems(row(y17, map[string]any{"distance_ly": 50.01})), false},

		{"T1", "right", stars(t1, row(t1, map[string]any{"distance_ly": 195.65})), true},
		{"T1", "empty", stars(), true},
		{"T1", "no_stars_list", map[string]any{}, false},
		{"T1", "rows_under_bodies", bodies(t1), false},
		{"T1", "white_dwarf", stars(row(t1, map[string]any{"kind": "white_dwarf"})), false},
		{"T1", "no_kind", stars(row(t1, map[string]any{"kind": nil})), false},
		{"T1", "not_the_main_star", stars(row(t1, map[string]any{"main_star": false})), false},
		{"T1", "no_main_star", stars(row(t1, map[string]any{"main_star": nil})), false},
		{"T1", "out_of_order", stars(row(t1, map[string]any{"distance_ly": 200.0}), t1), false},

		// A white dwarf need not be a main star, and the rows may come in any
		// order.
		{"T2", "right", stars(t2, row(t2, map[string]any{"subtype": "White Dwarf (DAB) Star", "main_star": false, "distance_ly": 62.91})), true},
		{"T2", "empty", stars(), true},
		{"T2", "neutron_star", stars(row(t2, map[string]any{"kind": "neutron_star"})), false},
		{"T2", "no_kind", stars(row(t2, map[string]any{"kind": nil})), false},
		{"T2", "too_far", stars(row(t2, map[string]any{"distance_ly": 100.01})), false},
		{"T2", "no_distance", stars(row(t2, map[string]any{"distance_ly": nil})), false},

		{"T3", "right", stars(t3, row(t3, map[string]any{"kind": "g", "subtype": "G (White-Yellow) Star", "distance_ly": 5.96})), true},
		{"T3", "empty", stars(), true},
		{"T3", "not_scoopable", stars(row(t3, map[string]any{"kind": "white_dwarf", "scoopable": false})), false},
		{"T3", "no_scoopable", stars(row(t3, map[string]any{"kind": nil, "scoopable": nil})), false},
		{"T3", "not_the_main_star", stars(row(t3, map[string]any{"main_star": false})), false},
		{"T3", "too_far", stars(row(t3, map[string]any{"distance_ly": 15.01})), false},

		// A mass has no allowance.
		{"T4", "right", stars(row(t4, map[string]any{"sort_value": 12.410156, "distance_ly": 100.0}), t4, row(t4, map[string]any{"sort_value": 4.15625}), row(t4, map[string]any{"sort_value": nil})), true},
		{"T4", "equal_masses", stars(t4, t4), true},
		{"T4", "empty", stars(), true},
		{"T4", "rising_order", stars(t4, row(t4, map[string]any{"sort_value": 12.410156})), false},
		{"T4", "rises_by_a_hair", stars(t4, row(t4, map[string]any{"sort_value": 12.285157})), false},
		{"T4", "no_sort_value_before_one", stars(t4, row(t4, map[string]any{"sort_value": nil}), row(t4, map[string]any{"sort_value": 4.15625})), false},
		{"T4", "no_sort_value_on_any_row", stars(row(t4, map[string]any{"sort_value": nil})), false},
		{"T4", "sort_value_as_text", stars(row(t4, map[string]any{"sort_value": "12.285156"})), false},
		{"T4", "rows_under_bodies", bodies(t4), false},
		{"T4", "too_far", stars(row(t4, map[string]any{"distance_ly": 100.01})), false},

		{"SF1", "right", sf1, true},
		{"SF1", "one_faction", row(sf1, map[string]any{"factions": []any{solGaia}}), true},
		{"SF1", "unrounded_influence", row(sf1, map[string]any{"factions": []any{row(solGaia, map[string]any{"influence_percent": 29.6813}), solWorkers}}), true},
		{"SF1", "other_system", row(sf1, map[string]any{"system": "Achenar"}), false},
		{"SF1", "no_system", row(sf1, map[string]any{"system": nil}), false},
		{"SF1", "no_faction", row(sf1, map[string]any{"factions": []any{}, "hint": "A hint."}), false},
		{"SF1", "factions_null", row(sf1, map[string]any{"factions": nil}), false},
		{"SF1", "faction_without_a_name", row(sf1, map[string]any{"factions": []any{solGaia, row(solWorkers, map[string]any{"name": nil})}}), false},
		{"SF1", "faction_with_an_empty_name", row(sf1, map[string]any{"factions": []any{solGaia, row(solWorkers, map[string]any{"name": ""})}}), false},
		{"SF1", "influence_above_100", row(sf1, map[string]any{"factions": []any{row(solGaia, map[string]any{"influence_percent": 100.1}), solWorkers}}), false},
		{"SF1", "influence_below_0", row(sf1, map[string]any{"factions": []any{solGaia, row(solWorkers, map[string]any{"influence_percent": -0.1})}}), false},
		{"SF1", "influence_as_text", row(sf1, map[string]any{"factions": []any{solGaia, row(solWorkers, map[string]any{"influence_percent": "21.0"})}}), false},
		{"SF1", "no_influence", row(sf1, map[string]any{"factions": []any{solGaia, row(solWorkers, map[string]any{"influence_percent": nil})}}), false},
		{"SF1", "none_controls", row(sf1, map[string]any{"factions": []any{row(solGaia, map[string]any{"controls_system": nil}), solWorkers}}), false},
		{"SF1", "two_control", row(sf1, map[string]any{"factions": []any{solGaia, row(solWorkers, map[string]any{"controls_system": true})}}), false},
		{"SF1", "another_controls", row(sf1, map[string]any{"factions": []any{row(solGaia, map[string]any{"controls_system": nil}), row(solWorkers, map[string]any{"controls_system": true})}}), false},
		{"SF1", "no_controlling_faction", row(sf1, map[string]any{"controlling_faction": nil}), false},
		{"SF1", "no_updated_at", row(sf1, map[string]any{"updated_at": nil}), false},
		{"SF1", "empty_updated_at", row(sf1, map[string]any{"updated_at": ""}), false},

		{"D1", "right", d1, true},
		// Shown unrounded, as the tool does where rounding would change the count.
		{"D1", "unrounded", row(d1, map[string]any{"distance_ly": 22000.474}), true},
		{"D1", "within_the_tolerance", row(d1, map[string]any{"distance_ly": 22000.465}), true},
		{"D1", "beyond_the_tolerance", row(d1, map[string]any{"distance_ly": 22000.49}), false},
		{"D1", "short_by_more_than_the_tolerance", row(d1, map[string]any{"distance_ly": 22000.45}), false},
		{"D1", "no_distance", row(d1, map[string]any{"distance_ly": nil}), false},
		{"D1", "distance_as_text", row(d1, map[string]any{"distance_ly": "22000.47"}), false},
		{"D1", "one_jump_more", row(d1, map[string]any{"min_jumps": 368.0}), false},
		{"D1", "one_jump_less", row(d1, map[string]any{"min_jumps": 366.0}), false},
		{"D1", "no_min_jumps", row(d1, map[string]any{"min_jumps": nil}), false},
		{"D1", "ends_swapped", row(d1, map[string]any{"from_system": "Colonia", "to_system": "Sol"}), false},
		{"D1", "other_capitals", row(d1, map[string]any{"to_system": "colonia"}), false},
		{"D1", "no_from_system", row(d1, map[string]any{"from_system": nil}), false},
		{"D1", "no_to_system", row(d1, map[string]any{"to_system": nil}), false},

		{"D2", "right", d2, true},
		{"D2", "unrounded", row(d2, map[string]any{"distance_ly": 139.4498}), true},
		{"D2", "too_far", row(d2, map[string]any{"distance_ly": 139.47}), false},
		{"D2", "too_near", row(d2, map[string]any{"distance_ly": 139.43}), false},
		{"D2", "no_distance", row(d2, map[string]any{"distance_ly": nil}), false},
		{"D2", "has_min_jumps", row(d2, map[string]any{"min_jumps": 3.0}), false},
		{"D2", "has_zero_min_jumps", row(d2, map[string]any{"min_jumps": 0.0}), false},
		{"D2", "other_system", row(d2, map[string]any{"to_system": "Achuar"}), false},
		{"D2", "no_from_system", row(d2, map[string]any{"from_system": nil}), false},

		{"S6", "right", s6, true},
		{"S6", "empty", row(s6, map[string]any{"stations": []any{}}), true},
		{"S6", "just_placed", row(s6, map[string]any{"player_location_age_seconds": 0.0}), true},
		{"S6", "medium_pad", row(s6, map[string]any{"stations": []any{row(s1, map[string]any{"largest_pad": "medium"})}}), false},
		{"S6", "out_of_order", row(s6, map[string]any{"stations": []any{row(s1, map[string]any{"distance_ly": 2.0}), s1}}), false},
		{"S6", "from_another_system", row(s6, map[string]any{"reference_system": "Achenar"}), false},
		{"S6", "no_reference_system", row(s6, map[string]any{"reference_system": nil}), false},
		{"S6", "not_said_to_be_the_players", row(s6, map[string]any{"reference_is_player_location": nil}), false},
		{"S6", "said_not_to_be_the_players", row(s6, map[string]any{"reference_is_player_location": false}), false},
		{"S6", "no_time_seen", row(s6, map[string]any{"player_location_seen_at": nil}), false},
		{"S6", "no_age", row(s6, map[string]any{"player_location_age_seconds": nil}), false},
		{"S6", "age_below_zero", row(s6, map[string]any{"player_location_age_seconds": -1.0}), false},
		{"S6", "age_as_text", row(s6, map[string]any{"player_location_age_seconds": "50"}), false},

		{"D3", "right", d3, true},
		{"D3", "unrounded", row(d3, map[string]any{"distance_ly": 22000.474}), true},
		{"D3", "has_min_jumps", row(d3, map[string]any{"min_jumps": 367.0}), false},
		{"D3", "beyond_the_tolerance", row(d3, map[string]any{"distance_ly": 22000.49}), false},
		{"D3", "no_distance", row(d3, map[string]any{"distance_ly": nil}), false},
		{"D3", "from_another_system", row(d3, map[string]any{"from_system": "Achenar"}), false},
		{"D3", "no_from_system", row(d3, map[string]any{"from_system": nil}), false},
		{"D3", "ends_swapped", row(d3, map[string]any{"from_system": "Colonia", "to_system": "Sol"}), false},
		{"D3", "not_said_to_be_the_players", row(d3, map[string]any{"from_is_player_location": nil}), false},
		{"D3", "flag_of_a_search", row(d3, map[string]any{"from_is_player_location": nil, "reference_is_player_location": true}), false},
		{"D3", "no_age", row(d3, map[string]any{"player_location_age_seconds": nil}), false},
		{"D3", "age_below_zero", row(d3, map[string]any{"player_location_age_seconds": -0.5}), false},

		{"RT1", "right", rt1, true},
		{"RT1", "still_plotting", row(rt1, map[string]any{"status": "still_plotting", "hint": "Call again.", "stops": nil, "jumps": nil, "stops_total": nil}), false},
		{"RT1", "no_plot_id", row(rt1, map[string]any{"plot_id": nil}), false},
		{"RT1", "another_destination", row(rt1, map[string]any{"to_system": "Matia"}), false},
		{"RT1", "another_distance", row(rt1, map[string]any{"distance_ly": 383.4}), false},
		{"RT1", "no_neutron_stars", row(rt1, map[string]any{"use_neutron_stars": false}), false},
		{"RT1", "not_refuelling_at_every_star", row(rt1, map[string]any{"settings": row(rt1Settings, map[string]any{"refuel_every_scoopable_star": false})}), false},
		{"RT1", "a_grade_without_injections", row(rt1, map[string]any{"settings": row(rt1Settings, map[string]any{"fsd_injection_grade": "basic"})}), false},
		{"RT1", "min_jumps_of_the_full_tank_range", row(rt1, map[string]any{"min_jumps": 8.0}), false},
		{"RT1", "another_max_range", row(rt1, map[string]any{"max_jump_range_ly": 52.86}), false},
		{"RT1", "no_full_tank_range", row(rt1, map[string]any{"full_tank_jump_range_ly": nil}), false},
		{"RT1", "a_figure_of_another_value", withEntry(rt1, "figures", 0, map[string]any{"value": 400.63}), false},
		{"RT1", "a_figure_of_another_origin", withEntry(rt1, "figures", 3, map[string]any{"from": "given"}), false},
		{"RT1", "a_figure_without_its_origin", withEntry(rt1, "figures", 0, map[string]any{"from": nil}), false},
		{"RT1", "a_figure_left_out", row(rt1, map[string]any{"figures": rt1["figures"].([]any)[1:]}), false},
		{"RT1", "a_ship_read", row(rt1, map[string]any{"ship": rt2Ship}), false},
		{"RT1", "no_stops", row(rt1, map[string]any{"stops": nil}), false},
		{"RT1", "a_stop_left_out", row(rt1, map[string]any{"stops": rt1["stops"].([]any)[:2]}), false},
		{"RT1", "another_first_stop", withEntry(rt1, "stops", 0, map[string]any{"system": "Neutron Example"}), false},
		{"RT1", "another_last_stop", withEntry(rt1, "stops", 2, map[string]any{"system": "Neutron Example"}), false},
		{"RT1", "a_stop_numbered_wrong", withEntry(rt1, "stops", 1, map[string]any{"jump": 2.0}), false},
		{"RT1", "a_stop_short_of_the_end", withEntry(rt1, "stops", 2, map[string]any{"to_destination_ly": 12.0}), false},
		{"RT1", "total_of_the_jumps", row(rt1, map[string]any{"stops_total": 2.0}), false},
		{"RT1", "a_boost_not_counted", row(rt1, map[string]any{"boosted_jumps": 0.0}), false},
		{"RT1", "a_refuel_stop_too_many", row(rt1, map[string]any{"refuel_stops": 2.0}), false},
		{"RT1", "no_warning_of_the_tank", row(rt1, map[string]any{"warnings": nil}), false},

		{"RT2", "right", rt2, true},
		{"RT2", "figures_given", row(rt2, map[string]any{"figures": rt1["figures"]}), false},
		{"RT2", "an_empty_hold", withEntry(rt2, "figures", 8, map[string]any{"value": 0.0, "from": "default"}), false},
		{"RT2", "not_said_to_be_the_players", row(rt2, map[string]any{"from_is_player_location": nil}), false},
		{"RT2", "no_ship", row(rt2, map[string]any{"ship": nil}), false},
		{"RT2", "another_ship", row(rt2, map[string]any{"ship": row(rt2Ship, map[string]any{"id": 1.0})}), false},
		{"RT2", "scoop_not_known", row(rt2, map[string]any{"ship": row(rt2Ship, map[string]any{"fuel_scoop_fitted": nil})}), false},
		{"RT2", "no_time_of_the_cargo", row(rt2, map[string]any{"ship": row(rt2Ship, map[string]any{"cargo_as_of": nil})}), false},
		{"RT2", "a_module_changed", row(rt2, map[string]any{"ship": row(rt2Ship, map[string]any{"modules_changed_at": "2026-12-26T19:10:00Z"})}), false},
		{"RT2", "no_warning_of_the_scoop", row(rt2, map[string]any{"warnings": rt1["warnings"]}), false},
		{"RT2", "the_ships_name", row(rt2, map[string]any{"ship": row(rt2Ship, map[string]any{"name": "Example Pathfinder"})}), false},
		{"RT2", "breaks_rt1", row(rt2, map[string]any{"min_jumps": 8.0}), false},

		// A state answer is one object, checked for the exact values of its
		// stored journal folder.
		{"CS1", "right", cs, true},
		{"CS1", "other_system", row(cs, map[string]any{"system": "Alpha Centauri"}), false},
		{"CS1", "no_system", row(cs, map[string]any{"system": nil}), false},
		{"CS1", "no_station", row(cs, map[string]any{"station": nil}), false},
		{"CS1", "other_station", row(cs, map[string]any{"station": "Example Port"}), false},
		{"CS1", "docked", row(cs, map[string]any{"docked": true}), false},
		{"CS1", "not_on_foot", row(cs, map[string]any{"on_foot": false}), false},
		{"CS1", "game_closed", row(cs, map[string]any{"game_state": "closed"}), false},

		{"CS2", "right", cs, true},
		{"CS2", "other_amount", row(cs, map[string]any{"credits": 1000000.0}), false},
		{"CS2", "no_credits", row(cs, map[string]any{"credits": nil}), false},
		{"CS2", "credits_as_text", row(cs, map[string]any{"credits": "1234567"}), false},
		{"CS2", "from_the_status_file", row(cs, map[string]any{"credits_source": "status_file"}), false},

		{"CS3", "right", cs, true},
		{"CS3", "the_suit", row(cs, map[string]any{"ship": row(ship, map[string]any{"type": "Flight Suit", "name": "", "ident": ""})}), false},
		{"CS3", "other_name", row(cs, map[string]any{"ship": row(ship, map[string]any{"name": "Made Up"})}), false},
		{"CS3", "no_ident", row(cs, map[string]any{"ship": row(ship, map[string]any{"ident": nil})}), false},
		{"CS3", "type_as_code", row(cs, map[string]any{"ship": row(ship, map[string]any{"type": "cobramkiii"})}), false},
		{"CS3", "no_ship", row(cs, map[string]any{"ship": nil}), false},
		{"CS3", "ship_not_an_object", row(cs, map[string]any{"ship": "Cobra Mk III"}), false},
	}
	for _, c := range cases {
		t.Run(c.id+"/"+c.name, func(t *testing.T) {
			err := byID(t, c.id).Check(c.result)
			if c.ok && err != nil {
				t.Errorf("Check rejected a right answer: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("Check accepted a wrong answer")
			}
		})
	}
}

// TestRecordedSystemRowsNameNoPlayersStation walks every recorded answer of
// the systems search in every scenario's set and holds the name of each
// station a row embeds to a made-up one that starts with "Example ": a
// system near Sol that no Power controls is often a player's colony, whose
// stations carry names a player chose. It fails when no set holds an
// embedded station, so that it cannot pass by reading nothing.
func TestRecordedSystemRowsNameNoPlayersStation(t *testing.T) {
	seen := 0
	for file, data := range recordedAnswers(t, "/api/systems/search") {
		for _, name := range embeddedStationNames(t, data) {
			seen++
			if !strings.HasPrefix(name, "Example ") {
				t.Errorf("%s: the embedded station %q does not have a made-up name that starts with Example", file, name)
			}
		}
	}
	if seen == 0 {
		t.Error("no recorded system row embeds a station; the test proves nothing")
	}
}

// TestRecordedCarriersAreMadeUp walks every station answer of every
// scenario's set and holds every row of a fleet carrier to three rules: its
// name starts with "Example Carrier", its market_id and id are below 1,000,
// and it has no carrier_name. A fleet carrier is a player's own, so no name,
// callsign or id of a real one may be in the repository. A failure names the
// file and the row, never the name. It fails when no set holds a carrier, so
// that it cannot pass by reading nothing.
func TestRecordedCarriersAreMadeUp(t *testing.T) {
	seen := 0
	for file, data := range recordedAnswers(t, "/api/stations/search") {
		var answer struct {
			Results []map[string]any `json:"results"`
		}
		if err := json.Unmarshal(data, &answer); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for i, r := range answer.Results {
			if r["type"] != "Drake-Class Carrier" {
				continue
			}
			seen++
			if problem := carrierProblem(r); problem != "" {
				t.Errorf("%s: row %d: %s", file, i, problem)
			}
		}
	}
	if seen == 0 {
		t.Error("no recorded station answer holds a fleet carrier; the test proves nothing")
	}

	t.Run("the_check_can_fail", func(t *testing.T) {
		made := map[string]any{"name": "Example Carrier A", "market_id": 999.0, "id": "999"}
		if problem := carrierProblem(made); problem != "" {
			t.Errorf("a made-up carrier fails: %s", problem)
		}
		for _, change := range []map[string]any{
			{"name": "Another A"}, {"name": nil},
			{"market_id": 1000.0}, {"market_id": nil},
			{"id": "1000"}, {"id": nil},
			{"carrier_name": "Example"},
		} {
			if carrierProblem(row(made, change)) == "" {
				t.Errorf("a carrier changed by %v passes", change)
			}
		}
	})
}

// carrierProblem says why r, a fleet carrier's row of a recorded station
// answer, may be a real one, or "" when it is made up. It quotes nothing of
// the row. Spansh writes the market_id as a number and the id as a text.
func carrierProblem(r map[string]any) string {
	if name, _ := r["name"].(string); !strings.HasPrefix(name, "Example Carrier") {
		return "the name does not start with Example Carrier"
	}
	if id, ok := r["market_id"].(float64); !ok || id >= 1000 {
		return "the market_id is missing or not below 1,000"
	}
	text, _ := r["id"].(string)
	if id, err := strconv.ParseUint(text, 10, 64); err != nil || id >= 1000 {
		return "the id is missing or not below 1,000"
	}
	if _, ok := r["carrier_name"]; ok {
		return "it has a carrier_name"
	}
	return ""
}

// recordedAnswers returns every answer the scenarios' sets serve to a request
// for path, each set read once, under <set>/<file>.
func recordedAnswers(t *testing.T, path string) map[string][]byte {
	t.Helper()
	answers := map[string][]byte{}
	sets := map[string]bool{}
	for _, s := range scenarios.All() {
		if !s.HasSet() || sets[s.SetID()] {
			continue
		}
		sets[s.SetID()] = true
		set, err := scenarios.Set(s.SetID())
		if err != nil {
			t.Fatalf("%s: %v", s.SetID(), err)
		}
		for _, file := range answerFiles(t, set, path) {
			data, err := fs.ReadFile(set, file)
			if err != nil {
				t.Fatalf("%s: %v", s.SetID(), err)
			}
			answers[s.SetID()+"/"+file] = data
		}
	}
	return answers
}

// answerFiles returns every answer file set's manifest serves to a request
// for path.
func answerFiles(t *testing.T, set fs.FS, path string) []string {
	t.Helper()
	data, err := fs.ReadFile(set, "replay.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Routes []struct {
			Path    string `json:"path"`
			Answers []struct {
				File string `json:"file"`
			} `json:"answers"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, r := range manifest.Routes {
		if r.Path != path {
			continue
		}
		for _, a := range r.Answers {
			if a.File != "" {
				files = append(files, a.File)
			}
		}
	}
	return files
}

// embeddedStationNames returns the name of every station the rows of data, a
// recorded systems search answer, embed.
func embeddedStationNames(t *testing.T, data []byte) []string {
	t.Helper()
	var answer struct {
		Results []struct {
			Stations []struct {
				Name string `json:"name"`
			} `json:"stations"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range answer.Results {
		for _, st := range r.Stations {
			out = append(out, st.Name)
		}
	}
	return out
}
