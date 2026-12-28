package searchtools_test

import (
	"encoding/json"
	"fmt"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// findShipsAndModules is the tool's name, as a client calls it.
const findShipsAndModules = "find_ships_and_modules"

// shipArgs are the arguments a find_ships_and_modules call in these tests
// starts from: the reference system and one ship.
func shipArgs(extra map[string]any) map[string]any {
	args := map[string]any{"reference_system": "Sol", "ships": []string{"Python Mk II"}}
	for k, v := range extra {
		args[k] = v
	}
	return args
}

// shipPage is a one-row page of a search for the Python MkII from Sol,
// enough for a ship call to succeed.
func shipPage() search.StationPage {
	return search.StationPage{
		Reference: search.System{Name: "Sol"},
		Stations: []search.Station{{
			Name: "Abraham Lincoln", Type: "Orbis Starport", Class: search.ClassStation, SystemName: "Sol",
			LargestPad: search.PadLarge, UpdatedAt: fixedNow.Add(-time.Hour),
			Ships:             []search.ShipOffer{{Name: "Python MkII", Price: intPtr(66000000)}},
			ShipyardUpdatedAt: fixedNow.Add(-time.Hour),
		}},
		Total: 1, Limit: search.DefaultLimit,
	}
}

// modulePage is a one-row page of a search for a 5A Frame Shift Drive from
// Sol, enough for a module call to succeed.
func modulePage() search.StationPage {
	p := shipPage()
	p.Stations[0].Ships, p.Stations[0].ShipyardUpdatedAt = nil, time.Time{}
	p.Stations[0].Modules = []search.ModuleOffer{{Name: "Frame Shift Drive", Class: 5, Rating: search.RatingA, Price: intPtr(5103953)}}
	p.Stations[0].OutfittingUpdatedAt = fixedNow.Add(-time.Hour)
	return p
}

func intPtr(v int) *int { return &v }

func TestFindShipsAndModulesBuildsQuery(t *testing.T) {
	cases := []struct {
		name  string
		args  map[string]any // over shipArgs; a nil value removes the key
		page  func() search.StationPage
		check func(t *testing.T, q search.StationQuery)
	}{
		{"reference_system", nil, shipPage, func(t *testing.T, q search.StationQuery) {
			if q.ReferenceSystem != "Sol" {
				t.Errorf("ReferenceSystem = %q, want Sol", q.ReferenceSystem)
			}
		}},
		{"ships", map[string]any{"ships": []string{"python mk ii", "Anaconda"}}, shipPage, func(t *testing.T, q search.StationQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if want := []string{"python mk ii", "Anaconda"}; !reflect.DeepEqual(q.Ships, want) {
				t.Errorf("Ships = %q, want %q", q.Ships, want)
			}
			if q.Modules != nil {
				t.Errorf("Modules = %+v, want none", q.Modules)
			}
		}},
		{"modules", map[string]any{"ships": nil, "modules": []any{
			map[string]any{"name": "frame shift drive", "class": 5, "rating": "A"},
			map[string]any{"name": "Fuel Scoop", "class": 0},
			map[string]any{"name": "Life Support", "rating": "D"},
		}}, modulePage, func(t *testing.T, q search.StationQuery) {
			want := []search.ModuleFilter{
				{Name: "frame shift drive", Class: intPtr(5), Rating: search.RatingA},
				{Name: "Fuel Scoop", Class: intPtr(0)}, // class 0 is a class, not "any"
				{Name: "Life Support", Rating: search.RatingD},
			}
			if !reflect.DeepEqual(q.Modules, want) {
				t.Errorf("Modules = %s, want %s", modules(q.Modules), modules(want))
			}
			if q.Ships != nil {
				t.Errorf("Ships = %q, want none", q.Ships)
			}
		}},
		{"module_name_only", map[string]any{"ships": nil, "modules": []any{
			map[string]any{"name": "Frame Shift Drive", "class": nil},
		}}, modulePage, func(t *testing.T, q search.StationQuery) {
			want := []search.ModuleFilter{{Name: "Frame Shift Drive"}}
			if !reflect.DeepEqual(q.Modules, want) {
				t.Errorf("Modules = %s, want %s", modules(q.Modules), modules(want))
			}
		}},
		{"ships_and_modules", map[string]any{"modules": []any{map[string]any{"name": "Frame Shift Drive"}}}, func() search.StationPage {
			p := shipPage()
			p.Stations[0].Modules, p.Stations[0].OutfittingUpdatedAt = modulePage().Stations[0].Modules, fixedNow
			return p
		}, func(t *testing.T, q search.StationQuery) {
			if len(q.Ships) != 1 || len(q.Modules) != 1 {
				t.Errorf("Ships, Modules = %q, %s; want one of each", q.Ships, modules(q.Modules))
			}
		}},
		{"max_age_days", map[string]any{"max_age_days": search.MaxAgeDaysLimit}, shipPage, func(t *testing.T, q search.StationQuery) {
			if q.MaxAgeDays != search.MaxAgeDaysLimit {
				t.Errorf("MaxAgeDays = %d, want %d", q.MaxAgeDays, search.MaxAgeDaysLimit)
			}
		}},
		{"max_distance_ly", map[string]any{"max_distance_ly": 42.5}, shipPage, func(t *testing.T, q search.StationQuery) {
			if q.MaxDistanceLY != 42.5 {
				t.Errorf("MaxDistanceLY = %v, want 42.5", q.MaxDistanceLY)
			}
		}},
		{"large_pad_only", map[string]any{"large_pad_only": true}, shipPage, func(t *testing.T, q search.StationQuery) {
			if !q.LargePadOnly {
				t.Error("LargePadOnly = false, want true")
			}
		}},
		{"max_arrival_ls", map[string]any{"max_arrival_ls": 2000}, shipPage, func(t *testing.T, q search.StationQuery) {
			if q.MaxArrivalLS != 2000 {
				t.Errorf("MaxArrivalLS = %v, want 2000", q.MaxArrivalLS)
			}
		}},
		{"location", map[string]any{"location": "orbital"}, shipPage, func(t *testing.T, q search.StationQuery) {
			if q.Location != search.LocationOrbital {
				t.Errorf("Location = %q, want %q", q.Location, search.LocationOrbital)
			}
		}},
		{"include_fleet_carriers", map[string]any{"include_fleet_carriers": true}, shipPage, func(t *testing.T, q search.StationQuery) {
			if !q.IncludeFleetCarriers || q.IncludeSettlements {
				t.Errorf("IncludeFleetCarriers, IncludeSettlements = %t, %t; want true, false", q.IncludeFleetCarriers, q.IncludeSettlements)
			}
		}},
		{"limit", map[string]any{"limit": search.MaxLimit}, shipPage, func(t *testing.T, q search.StationQuery) {
			if q.Limit != search.MaxLimit {
				t.Errorf("Limit = %d, want %d", q.Limit, search.MaxLimit)
			}
		}},
		{"page", map[string]any{"page": 3}, shipPage, func(t *testing.T, q search.StationQuery) {
			if q.Page != 3 {
				t.Errorf("Page = %d, want 3", q.Page)
			}
		}},
		{"absent_values", nil, shipPage, func(t *testing.T, q search.StationQuery) {
			// Absent values mean "no limit" and "the default". Whether the
			// SDK filled a schema default in or not, the query must
			// normalise to the same as one that gives only the system and
			// the ship.
			got, err := q.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			want, err := search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Python Mk II"}}.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("normalised query = %+v, want %+v", got, want)
			}
			if q.MaxDistanceLY != 0 || q.MaxArrivalLS != 0 || q.LargePadOnly || q.IncludeFleetCarriers || q.IncludeSettlements {
				t.Errorf("query has a filter that was not asked for: %+v", q)
			}
			if q.Services != nil || q.MaterialTraders != nil || q.TechBrokers != nil || q.Market != nil || q.Sort.By != "" {
				t.Errorf("query asks about services, a market or a sort: %+v", q)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{page: c.page()}
			cs, _ := connect(t, fake, fixedNow)
			args := shipArgs(nil)
			for k, v := range c.args {
				if v == nil {
					delete(args, k)
					continue
				}
				args[k] = v
			}
			mcptest.Answer(t, callTool(t, cs, findShipsAndModules, args))
			c.check(t, fake.lastQuery(t))
		})
	}
}

// modules writes module filters for a test message.
func modules(fs []search.ModuleFilter) string {
	parts := make([]string, len(fs))
	for i, f := range fs {
		class := "any"
		if f.Class != nil {
			class = fmt.Sprint(*f.Class)
		}
		parts[i] = fmt.Sprintf("{%s class %s rating %q}", f.Name, class, f.Rating)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func TestFindShipsAndModulesBuildsOutput(t *testing.T) {
	// A time zone other than UTC, to show the times are written in UTC.
	cet := time.FixedZone("CET", 3600)
	station := search.Station{
		MarketID: 128016640, Name: "Abraham Lincoln", Type: "Orbis Starport", Class: search.ClassStation,
		SystemName: "Sol", DistanceLY: 0, ArrivalLS: 496.5, LargestPad: search.PadLarge,
		Services:  []search.StationService{search.ServiceShipyard, search.ServiceOutfitting},
		UpdatedAt: fixedNow.Add(-10 * time.Minute),
		Ships: []search.ShipOffer{
			{Name: "Python MkII", Price: intPtr(66000000)},
			{Name: "Anaconda"}, // no price
		},
		ShipyardUpdatedAt: fixedNow.Add(-(49*time.Hour + 59*time.Minute)).In(cet),
		Modules: []search.ModuleOffer{
			{Name: "Fuel Scoop", Class: 6, Rating: search.RatingA, Price: intPtr(28763610)},
			{Name: "Life Support", Class: 5, Rating: search.RatingD}, // no price
		},
		ModulesOmitted:      7,
		OutfittingUpdatedAt: fixedNow.Add(-(23*time.Hour + 59*time.Minute)),
	}
	carrier := search.Station{
		MarketID: 3700000000, Name: "Test Carrier XKX-00Q", Type: "Drake-Class Carrier", Class: search.ClassFleetCarrier,
		SystemName: "Alpha Centauri", DistanceLY: 4.37761, ArrivalLS: 12.49, LargestPad: search.PadLarge,
		CarrierDockingAccess: search.DockingFriends,
		// Another time than the shipyard's and the outfitting's.
		UpdatedAt:         fixedNow.Add(-30 * time.Minute),
		Ships:             []search.ShipOffer{{Name: "Python MkII", Price: intPtr(0)}, {Name: "Anaconda", Price: intPtr(146969450)}},
		ShipyardUpdatedAt: fixedNow.Add(4 * time.Minute), // a source clock ahead of ours, within the skew: 0 days old
		Modules: []search.ModuleOffer{
			{Name: "Fuel Scoop", Class: 6, Rating: search.RatingA, Price: intPtr(28763610)},
			{Name: "Life Support", Class: 5, Rating: search.RatingD, Price: intPtr(57000)},
		},
		OutfittingUpdatedAt: fixedNow.Add(4 * time.Minute),
	}
	base := map[string]any{
		"name": "Abraham Lincoln", "system": "Sol", "type": "Orbis Starport", "kind": "station",
		"distance_ly": 0.0, "arrival_ls": 497.0, "largest_pad": "large", "planetary": false,
	}
	carrierBase := map[string]any{
		"name": "Test Carrier XKX-00Q", "system": "Alpha Centauri", "type": "Drake-Class Carrier", "kind": "fleet_carrier",
		"distance_ly": 4.38, "arrival_ls": 12.0, "largest_pad": "large", "planetary": false,
		"carrier_docking_access": "friends", "carrier_record_updated_at": "3311-03-14T11:30:00Z",
	}
	shipPart := map[string]any{
		"ships":               []any{map[string]any{"name": "Python MkII", "price_cr": 66000000.0}, map[string]any{"name": "Anaconda"}},
		"shipyard_updated_at": "3311-03-12T10:01:00Z", "shipyard_age_days": 2.0,
	}
	carrierShipPart := map[string]any{
		"ships":               []any{map[string]any{"name": "Python MkII", "price_cr": 0.0}, map[string]any{"name": "Anaconda", "price_cr": 146969450.0}},
		"shipyard_updated_at": "3311-03-14T12:04:00Z", "shipyard_age_days": 0.0,
	}
	modulePart := map[string]any{
		"modules": []any{
			map[string]any{"name": "Fuel Scoop", "class": 6.0, "rating": "A", "price_cr": 28763610.0},
			map[string]any{"name": "Life Support", "class": 5.0, "rating": "D"},
		},
		"modules_omitted":       7.0,
		"outfitting_updated_at": "3311-03-13T12:01:00Z", "outfitting_age_days": 0.0,
	}
	carrierModulePart := map[string]any{
		"modules": []any{
			map[string]any{"name": "Fuel Scoop", "class": 6.0, "rating": "A", "price_cr": 28763610.0},
			map[string]any{"name": "Life Support", "class": 5.0, "rating": "D", "price_cr": 57000.0},
		},
		// No modules_omitted: none was left out.
		"outfitting_updated_at": "3311-03-14T12:04:00Z", "outfitting_age_days": 0.0,
	}
	merge := func(parts ...map[string]any) map[string]any {
		out := map[string]any{}
		for _, p := range parts {
			for k, v := range p {
				out[k] = v
			}
		}
		return out
	}
	shipsAsked := []string{"Python Mk II", "Anaconda"}
	modulesAsked := []any{
		map[string]any{"name": "Fuel Scoop", "class": 6, "rating": "A"},
		map[string]any{"name": "Life Support", "class": 5, "rating": "D"},
	}

	cases := []struct {
		name string
		args map[string]any
		want []any
	}{
		// Each part is present only when it was asked for, whatever else the
		// page's rows hold.
		{"ships", map[string]any{"ships": shipsAsked}, []any{
			merge(base, shipPart), merge(carrierBase, carrierShipPart),
		}},
		{"modules", map[string]any{"modules": modulesAsked}, []any{
			merge(base, modulePart), merge(carrierBase, carrierModulePart),
		}},
		{"ships_and_modules", map[string]any{"ships": shipsAsked, "modules": modulesAsked}, []any{
			merge(base, shipPart, modulePart), merge(carrierBase, carrierShipPart, carrierModulePart),
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page := search.StationPage{
				Reference: search.System{ID: 10477373803, Name: "Sol"},
				Stations:  []search.Station{station, carrier}, Total: 31, Page: 1, Limit: 2,
			}
			cs, _ := connect(t, &fakeSearcher{page: page}, fixedNow)
			args := map[string]any{"reference_system": "sol", "page": 1, "limit": 2, "include_fleet_carriers": true}
			for k, v := range c.args {
				args[k] = v
			}
			_, got := mcptest.Answer(t, callTool(t, cs, findShipsAndModules, args))
			want := map[string]any{
				"reference_system": "Sol",
				"stations":         c.want,
				"total":            31.0,
				"total_is_capped":  false,
				"page":             1.0,
				"next_page":        2.0,
				"data_source":      got["data_source"], // checked below
			}
			if !reflect.DeepEqual(got, want) {
				gb, _ := json.MarshalIndent(got, "", "  ")
				wb, _ := json.MarshalIndent(want, "", "  ")
				t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
			}
			if ds, _ := got["data_source"].(string); !strings.Contains(ds, "Spansh") || !strings.Contains(ds, "players") {
				t.Errorf("data_source = %q, want it to name Spansh and say the data is reported by players", ds)
			}
			if s := fmt.Sprint(got); strings.Contains(s, "128016640") || strings.Contains(s, "10477373803") {
				t.Errorf("output carries an id: %v", got)
			}
		})
	}

	t.Run("armour_ship_and_weapon_mount", func(t *testing.T) {
		// Armour offers name their ship and weapon offers their mount, so
		// offers with one name, class and rating can be told apart.
		page := modulePage()
		page.Stations[0].Modules = []search.ModuleOffer{
			{Name: "Military Grade Composite", Class: 1, Rating: search.RatingI, Price: intPtr(71127), Ship: "Adder"},
			{Name: "Pulse Laser", Class: 1, Rating: search.RatingG, Price: intPtr(2), Mount: "Gimbal"},
		}
		cs, _ := connect(t, &fakeSearcher{page: page}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findShipsAndModules, map[string]any{
			"reference_system": "sol",
			"modules":          []any{map[string]any{"name": "Military Grade Composite"}, map[string]any{"name": "Pulse Laser"}},
		}))
		want := []any{
			map[string]any{"name": "Military Grade Composite", "class": 1.0, "rating": "I", "price_cr": 71127.0, "ship": "Adder"},
			map[string]any{"name": "Pulse Laser", "class": 1.0, "rating": "G", "price_cr": 2.0, "mount": "Gimbal"},
		}
		stations, _ := got["stations"].([]any)
		if len(stations) != 1 {
			t.Fatalf("stations = %v, want one", got["stations"])
		}
		row, _ := stations[0].(map[string]any)
		if !reflect.DeepEqual(row["modules"], want) {
			t.Errorf("modules = %v, want %v", row["modules"], want)
		}
	})

	t.Run("output_shares_nothing_with_the_page", func(t *testing.T) {
		page := shipPage()
		fake := &fakeSearcher{page: page}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findShipsAndModules, shipArgs(nil)))
		if *page.Stations[0].Ships[0].Price != 66000000 {
			t.Errorf("the page's price changed to %d", *page.Stations[0].Ships[0].Price)
		}
	})

	t.Run("empty_page", func(t *testing.T) {
		p := search.StationPage{Reference: search.System{Name: "Deciat"}, Limit: search.DefaultLimit}
		cs, logs := connect(t, &fakeSearcher{page: p}, fixedNow)
		text, got := mcptest.Answer(t, callTool(t, cs, findShipsAndModules, map[string]any{
			"reference_system": "Deciat", "max_distance_ly": 20, "large_pad_only": true,
			"ships":   []string{"Anaconda"},
			"modules": []any{map[string]any{"name": "Frame Shift Drive", "class": 5, "rating": "A"}},
		}))
		if !strings.Contains(text, `"stations":[]`) {
			t.Errorf("result text has no empty stations list:\n%s", text)
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("next_page = %v, want it absent", got["next_page"])
		}
		hint, _ := got["hint"].(string)
		for _, w := range []string{"No station matched", "Deciat", "max_distance_ly", "max_age_days", "fewer ships or modules",
			"class or rating", "large_pad_only", "include_fleet_carriers"} {
			if !strings.Contains(hint, w) {
				t.Errorf("hint %q does not mention %q", hint, w)
			}
		}
		// The tool has no settlements switch, so the hint never offers one.
		for _, w := range []string{"include_settlements", "services", "location", "max_arrival_ls", "min_quantity"} {
			if strings.Contains(hint, w) {
				t.Errorf("hint %q mentions %q, which the search did not use", hint, w)
			}
		}
		if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "ok" {
			t.Errorf("log lines = %v, want one with outcome ok", recs)
		}
	})

	t.Run("hint_when_nothing_left_to_widen", func(t *testing.T) {
		p := search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findShipsAndModules, shipArgs(map[string]any{
			"max_age_days": search.MaxAgeDaysLimit, "include_fleet_carriers": true,
		})))
		if hint, _ := got["hint"].(string); !strings.Contains(hint, "no filter left to widen") {
			t.Errorf("hint = %q, want it to say there is no filter left to widen", hint)
		}
	})

	t.Run("next_page", func(t *testing.T) {
		p := shipPage()
		p.Total, p.Limit = 30, 1
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findShipsAndModules, shipArgs(map[string]any{"limit": 1})))
		if got["next_page"] != 1.0 {
			t.Errorf("next_page = %v, want 1", got["next_page"])
		}
		if _, ok := got["hint"]; ok {
			t.Errorf("a page with rows has a hint: %v", got["hint"])
		}
	})

	// Neither page can come from search.Service, which verifies that every
	// row sells what was asked for. The tool does not guess.
	for _, c := range []struct {
		name string
		args map[string]any
		page func() search.StationPage
	}{
		{"ship_row_without_ship_offer", shipArgs(nil), func() search.StationPage {
			p := shipPage()
			p.Stations[0].Ships = nil
			return p
		}},
		{"module_row_without_module_offer", map[string]any{
			"reference_system": "Sol", "modules": []any{map[string]any{"name": "Frame Shift Drive"}},
		}, func() search.StationPage {
			p := modulePage()
			p.Stations[0].Modules = nil
			return p
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{page: c.page()}, fixedNow)
			res := callTool(t, cs, findShipsAndModules, c.args)
			if !res.IsError || mcptest.OnlyText(t, res) != toolkit.GenericFailure {
				t.Errorf("result = %s (error %t), want the generic failure", mcptest.OnlyText(t, res), res.IsError)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "ERROR" {
				t.Errorf("log lines = %v, want one at error level", recs)
			}
		})
	}
}

// TestFindShipsAndModulesNeedsOne checks that a call naming no ship and no
// module is an error the model can act on, naming both properties, and that
// no search runs.
func TestFindShipsAndModulesNeedsOne(t *testing.T) {
	for _, c := range []struct {
		name string
		args map[string]any
	}{
		{"neither_given", map[string]any{"reference_system": "Sol"}},
		{"both_empty", map[string]any{"reference_system": "Sol", "ships": []string{}, "modules": []any{}}},
		{"both_null", map[string]any{"reference_system": "Sol", "ships": nil, "modules": nil}},
		{"other_filters_only", map[string]any{"reference_system": "Sol", "large_pad_only": true, "max_distance_ly": 50}},
	} {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{page: shipPage()}
			cs, logs := connect(t, fake, fixedNow)
			res := callTool(t, cs, findShipsAndModules, c.args)
			text := mcptest.OnlyText(t, res)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", text)
			}
			for _, want := range []string{"no ship and no module", "ships", "modules", "call again"} {
				if !strings.Contains(text, want) {
					t.Errorf("error %q does not say %q", text, want)
				}
			}
			if res.StructuredContent != nil {
				t.Errorf("an error result has structured content: %v", res.StructuredContent)
			}
			fake.mu.Lock()
			n := len(fake.queries)
			fake.mu.Unlock()
			if n != 0 {
				t.Errorf("the searcher got %d queries, want none", n)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "error" || recs[0]["level"] != "INFO" {
				t.Errorf("log lines = %v, want one error at info level", recs)
			}
		})
	}
}

// TestShipsAndModulesErrorWording checks the wording of the domain's errors
// that this tool's calls can reach: the schema lets a blank name through,
// and only the source knows which names exist.
func TestShipsAndModulesErrorWording(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		err  error
		want string
	}{
		{
			name: "blank_ship",
			args: shipArgs(map[string]any{"ships": []string{"Anaconda", "  "}}),
			want: `The argument ships has the value "  ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "blank_module_name",
			args: map[string]any{"reference_system": "Sol", "modules": []any{map[string]any{"name": " ", "class": 5}}},
			want: `The argument modules.name has the value " ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "unknown_ship",
			args: shipArgs(map[string]any{"ships": []string{"Pythn"}}),
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabShip, Name: "Pythn", Suggestions: []string{"Python", "Python MkII"},
				Listed: []string{"Anaconda", "Python", "Python MkII"}, ListSize: 3}),
			want: `No ship is named "Pythn". Its closest names are: "Python", "Python MkII". ` + closeMeansText +
				` Every ship Spansh lists, 3 names: "Anaconda", "Python", "Python MkII". ` + refusalEndOne,
		},
		{
			name: "unknown_module",
			args: map[string]any{"reference_system": "Sol", "modules": []any{map[string]any{"name": "Fuel Scop"}}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabModule, Name: "Fuel Scop", Suggestions: []string{"Fuel Scoop"},
				Listed: []string{"Fuel Scoop", "Fuel Tank"}, ListSize: 2}),
			want: `No module is named "Fuel Scop". Its closest names are: "Fuel Scoop". ` + closeMeansText +
				` Every module Spansh lists, 2 names: "Fuel Scoop", "Fuel Tank". ` + refusalEndOne,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			res := callTool(t, cs, findShipsAndModules, c.args)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			if got := mcptest.OnlyText(t, res); got != c.want {
				t.Errorf("text = %q\nwant   %q", got, c.want)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
				t.Errorf("log lines = %v, want one at info level", recs)
			}
		})
	}

	// Every field name the domain gives a ship or module error has a
	// property to name, so no wording falls back to a Go name.
	for _, q := range []search.StationQuery{
		{ReferenceSystem: "Sol", Ships: []string{""}},
		{ReferenceSystem: "Sol", Ships: []string{"a", "b", "c", "d"}},
		{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}}},
		{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: ""}}},
		{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "a", Class: intPtr(search.MaxModuleClass + 1)}}},
		{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "a", Rating: "Z"}}},
		{ReferenceSystem: "Sol", Ships: []string{"a"}, MaxAgeDays: search.MaxAgeDaysLimit + 1},
	} {
		_, err := q.Normalize()
		if err == nil {
			t.Errorf("Normalize accepted %+v", q)
			continue
		}
		cs, _ := connect(t, &fakeSearcher{err: err}, fixedNow)
		text := mcptest.OnlyText(t, callTool(t, cs, findShipsAndModules, shipArgs(nil)))
		field := err.(*search.InvalidQueryError).Field
		if strings.Contains(text, "argument "+field+" ") {
			t.Errorf("the wording of %v names the Go field: %s", err, text)
		}
	}
}

// testShipsSchemaComesFromDomain is TestSchemaComesFromDomain for
// find_ships_and_modules.
func testShipsSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: shipPage()}, fixedNow)
	schema := viewOf(t, listedToolNamed(t, cs, findShipsAndModules).InputSchema)
	props := schema.Properties

	// Neither list is required: the tool needs one of the two, which a
	// schema cannot say.
	// reference_system is optional: left out, the search starts from the
	// player's system.
	if len(schema.Required) != 0 {
		t.Errorf("required = %v, want none", schema.Required)
	}
	ships := props["ships"]
	if ships.MaxItems == nil || *ships.MaxItems != search.MaxShips {
		t.Errorf("ships maxItems = %v, want %d", ships.MaxItems, search.MaxShips)
	}
	if ships.Items == nil || ships.Items.Type != "string" || ships.Items.Enum != nil {
		t.Errorf("ships items = %+v, want free strings", ships.Items)
	}
	mods := props["modules"]
	if mods.MaxItems == nil || *mods.MaxItems != search.MaxModules {
		t.Errorf("modules maxItems = %v, want %d", mods.MaxItems, search.MaxModules)
	}
	if mods.Items == nil {
		t.Fatalf("modules has no item schema: %+v", mods)
	}
	if !reflect.DeepEqual(mods.Items.Required, []string{"name"}) {
		t.Errorf("modules items required = %v, want [name]", mods.Items.Required)
	}
	item := mods.Items.Properties
	if len(item) != 4 {
		t.Errorf("a module has %d properties, want name, class, rating and max_price_cr: %v", len(item), item)
	}
	checkPriceLimit(t, "modules.max_price_cr", item["max_price_cr"])
	checkPriceLimit(t, "max_ship_price_cr", props["max_ship_price_cr"])
	if !reflect.DeepEqual(item["rating"].Enum, anyStrings(search.AllModuleRatings())) {
		t.Errorf("modules.rating enum = %v, want %v", item["rating"].Enum, search.AllModuleRatings())
	}
	class := item["class"]
	if class.Minimum == nil || *class.Minimum != search.MinModuleClass || class.Maximum == nil || *class.Maximum != search.MaxModuleClass {
		t.Errorf("modules.class bounds = %v..%v, want %d..%d", class.Minimum, class.Maximum, search.MinModuleClass, search.MaxModuleClass)
	}
	if name := item["name"]; name.Type != "string" || name.Enum != nil {
		t.Errorf("modules.name = %+v, want a free string", name)
	}

	// The default age is what Normalize applies to a query with ships or
	// modules. The schema gives none: the SDK would fill it in, and no call that
	// leaves it out could be told the age the search took.
	age := props["max_age_days"]
	ageText, _ := propertyDescription(t, listedToolNamed(t, cs, findShipsAndModules), "max_age_days")
	for _, q := range []search.StationQuery{
		{ReferenceSystem: "Sol", Ships: []string{"Anaconda"}},
		{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}},
	} {
		n, err := q.Normalize()
		if err != nil {
			t.Fatalf("Normalize: %v", err)
		}
		if want := fmt.Sprintf(" Left out, it is %d.", n.MaxAgeDays); !strings.HasSuffix(ageText, want) || n.MaxAgeDays != search.DefaultShipsAndModulesMaxAgeDays {
			t.Errorf("the text of max_age_days, %q, does not end with %q, the age Normalize applies", ageText, want)
		}
	}
	if age.Minimum == nil || *age.Minimum != 1 || age.Maximum == nil || *age.Maximum != search.MaxAgeDaysLimit {
		t.Errorf("max_age_days bounds = %v..%v, want 1..%d", age.Minimum, age.Maximum, search.MaxAgeDaysLimit)
	}
	if age.Default != nil {
		t.Errorf("max_age_days default = %v, want none", age.Default)
	}

	// The shared properties are built by the same code as find_stations'
	// own, so their schemas are the same. The settlements switch is not
	// among them.
	stations := viewOf(t, listedToolNamed(t, cs, findStations).InputSchema).Properties
	shared := append([]string{"reference_system", "max_distance_ly", "reference_system_only", "large_pad_only", "max_arrival_ls",
		"location", "include_fleet_carriers", "limit", "page", "sort_by", "sort_direction", "sort_name"}, stationFilterNames()...)
	for _, name := range shared {
		if !reflect.DeepEqual(props[name], stations[name]) {
			t.Errorf("%s = %+v; find_stations has %+v", name, props[name], stations[name])
		}
	}
	wantProps := append(shared, "ships", "max_ship_price_cr", "modules", "max_age_days")
	if len(props) != len(wantProps) {
		t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
	}
	for _, name := range wantProps {
		if _, ok := props[name]; !ok {
			t.Errorf("input has no property %q", name)
		}
	}
	if _, ok := props["include_settlements"]; ok {
		t.Error("input has include_settlements; settlements are not searched")
	}
}

// testShipsDescriptionRules is TestDescriptionRules for
// find_ships_and_modules.
func testShipsDescriptionRules(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: modulePage()}, fixedNow)
	d := listedToolNamed(t, cs, findShipsAndModules).Description

	if len(d) >= 4000 {
		t.Errorf("description is %d characters, want under 4000", len(d))
	}
	if !strings.HasPrefix(d, "Finds Elite Dangerous stations") {
		t.Errorf("description does not start with what the tool finds: %q", d)
	}
	body, example, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with an example call: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range []string{
		"at least one ship", "every one of them", // the rule the schema cannot state, and what several mean
		`"python mk ii" finds spansh's "python mkii"`, "python and python mkii are different ships", // loose names
		"supercruise overcharge",                                                                      // a separate module name
		"class", "rating", "optional", "match the name, the class, the rating and the price together", // class, rating and price
		fmt.Sprintf("at most %d ships and %d modules", search.MaxShips, search.MaxModules), // the input caps
		fmt.Sprintf("at most %d module offers", search.MaxModuleOffers), "modules_omitted", // the trim
		"older than max_age_days is never shown",                             // the freshness rule
		"fleet carriers are left out unless", "settlements are not searched", // what is left out
		"reported by players", "shipyard_updated_at", "shipyard_age_days", "outfitting_updated_at", "outfitting_age_days",
		"reference_system may be left out", "sent to spansh", // where a search starts
	} {
		if !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
			t.Errorf("description does not say %q", want)
		}
	}
	ratings := search.AllModuleRatings()
	if want := fmt.Sprintf("rating, from %s to %s", ratings[0], ratings[len(ratings)-1]); !strings.Contains(body, want) {
		t.Errorf("description does not say %q", want)
	}
	if !strings.Contains(body, fmt.Sprintf("class, from %d to %d", search.MinModuleClass, search.MaxModuleClass)) {
		t.Errorf("description does not give the classes from %d to %d", search.MinModuleClass, search.MaxModuleClass)
	}

	if strings.Contains(example, "\n") {
		t.Errorf("example is more than one line: %q", example)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(example), &args); err != nil {
		t.Fatalf("example is not a JSON object: %v: %q", err, example)
	}
	if _, ok := args["reference_system"]; !ok {
		t.Errorf("example names no reference_system: %q", example)
	}
	mcptest.Answer(t, callTool(t, cs, findShipsAndModules, args))
}

// testShipsLargestAnswerFitsBudget is TestLargestAnswerFitsBudget for
// find_ships_and_modules.
func testShipsLargestAnswerFitsBudget(t *testing.T) {
	text, _ := largestShipsAnswer(t)
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// largestShipsAnswer returns the text and the decoded answer of the largest
// answer find_ships_and_modules can give, the true maximum the domain's bounds
// allow: the most rows, ships and modules both asked for, the most ships
// with an offer each, the most module offers a row keeps, every price,
// time and count at its widest, names longer than any in the game, a fleet
// carrier of the widest docking access on every row, the three covered filters
// in the call with a note of each at its bound, and carrier_docking_access in
// the call with the page's counts.
func largestShipsAnswer(t *testing.T) (string, map[string]any) {
	t.Helper()
	long := strings.Repeat("W", 60)
	p := search.StationPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
		Unmapped: stationNotesAtTheBound(), CarrierScan: fullScan(), MaxAgeDays: search.DefaultShipsAndModulesMaxAgeDays,
	}
	var ships []string
	var shipOffers []search.ShipOffer
	for i := range search.MaxShips {
		name := fmt.Sprintf("%s%d", long, i)
		ships = append(ships, name)
		shipOffers = append(shipOffers, search.ShipOffer{Name: name, Price: intPtr(999999999)})
	}
	var modulesAsked []any
	for i := range search.MaxModules {
		modulesAsked = append(modulesAsked, map[string]any{"name": fmt.Sprintf("%s%d", long, i)})
	}
	// A real offer carries a ship (armour) or a mount (weapon), never both;
	// the ship is the longer of the two, so every offer here carries one.
	var moduleOffers []search.ModuleOffer
	for i := range search.MaxModuleOffers {
		moduleOffers = append(moduleOffers, search.ModuleOffer{
			Name: fmt.Sprintf("%s%d", long, i%search.MaxModules), Class: search.MaxModuleClass, Rating: search.RatingI, Price: intPtr(999999999),
			Ship: long,
		})
	}
	for i := range search.MaxLimit {
		p.Stations = append(p.Stations, atItsWidest(search.Station{
			Name: long, Type: long, Class: search.ClassFleetCarrier, SystemName: long,
			DistanceLY: 12345.67 + float64(i), ArrivalLS: 9999999, Planetary: true, LargestPad: search.PadUnknown,
			CarrierDockingAccess: widestDockingAccess(),
			Services:             search.AllStationServices(), UpdatedAt: fixedNow.Add(-99999 * time.Hour),
			Ships: shipOffers, ShipyardUpdatedAt: fixedNow.Add(-99999 * time.Hour),
			Modules: moduleOffers, ModulesOmitted: 999999, OutfittingUpdatedAt: fixedNow.Add(-99999 * time.Hour),
		}))
	}
	cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
	text, got := mcptest.Answer(t, callTool(t, cs, findShipsAndModules, withEveryRowProperty(map[string]any{
		"reference_system": long, "ships": ships, "modules": modulesAsked,
		"limit": search.MaxLimit, "include_fleet_carriers": true,
		"carrier_docking_access": []string{string(widestDockingAccess())},
	})))
	rows, _ := got["stations"].([]any)
	if len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	rowsAreAtTheirWidest(t, rows)
	if got["max_age_days"] != float64(search.DefaultShipsAndModulesMaxAgeDays) {
		t.Fatalf("max_age_days = %v, want the age the search took", got["max_age_days"])
	}
	row, _ := rows[0].(map[string]any)
	if s, _ := row["ships"].([]any); len(s) != search.MaxShips {
		t.Fatalf("a row has %d ship offers, want %d", len(s), search.MaxShips)
	}
	m, _ := row["modules"].([]any)
	if len(m) != search.MaxModuleOffers {
		t.Fatalf("a row has %d module offers, want %d", len(m), search.MaxModuleOffers)
	}
	if offer, _ := m[0].(map[string]any); offer["ship"] != long {
		t.Fatalf("a module offer carries ship %v, want the %d-character name", offer["ship"], len(long))
	}
	return text, got
}
