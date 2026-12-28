package searchtools_test

import (
	"encoding/json"
	"fmt"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// findBodies is the tool's name, as a client calls it.
const findBodies = "find_bodies"

// emptyBodyPage is a page from Sol with no rows, which answers any call.
func emptyBodyPage() search.BodyPage {
	return search.BodyPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}
}

func boolPtr(v bool) *bool { return &v }

func TestFindBodiesBuildsQuery(t *testing.T) {
	cases := []struct {
		name  string
		args  map[string]any // over {"reference_system": "Sol"}
		check func(t *testing.T, q search.BodyQuery)
	}{
		{"reference_system", nil, func(t *testing.T, q search.BodyQuery) {
			if q.ReferenceSystem != "Sol" {
				t.Errorf("ReferenceSystem = %q, want Sol", q.ReferenceSystem)
			}
		}},
		{"max_distance_ly", map[string]any{"max_distance_ly": 42.5}, func(t *testing.T, q search.BodyQuery) {
			if q.MaxDistanceLY != 42.5 {
				t.Errorf("MaxDistanceLY = %v, want 42.5", q.MaxDistanceLY)
			}
		}},
		{"landable_true", map[string]any{"landable": true}, func(t *testing.T, q search.BodyQuery) {
			if !reflect.DeepEqual(q.Landable, boolPtr(true)) {
				t.Errorf("Landable = %v, want true", q.Landable)
			}
		}},
		{"landable_false", map[string]any{"landable": false}, func(t *testing.T, q search.BodyQuery) {
			// false asks for bodies that cannot be landed on; it is not "either".
			if !reflect.DeepEqual(q.Landable, boolPtr(false)) {
				t.Errorf("Landable = %v, want false", q.Landable)
			}
		}},
		{"subtypes", map[string]any{"subtypes": []string{"earth-like world", "Water world"}}, func(t *testing.T, q search.BodyQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if want := []string{"earth-like world", "Water world"}; !reflect.DeepEqual(q.Subtypes, want) {
				t.Errorf("Subtypes = %q, want %q", q.Subtypes, want)
			}
		}},
		{"materials", map[string]any{"materials": []any{
			map[string]any{"name": " polonium ", "min_percent": 1.5},
			map[string]any{"name": "Tin"},
		}}, func(t *testing.T, q search.BodyQuery) {
			want := []search.MaterialFilter{{Name: " polonium ", MinPercent: 1.5}, {Name: "Tin"}}
			if !reflect.DeepEqual(q.Materials, want) {
				t.Errorf("Materials = %+v, want %+v", q.Materials, want)
			}
		}},
		{"signals", map[string]any{"signals": []any{
			map[string]any{"kind": "biological", "min_count": 3},
			map[string]any{"kind": "geological"},
		}}, func(t *testing.T, q search.BodyQuery) {
			// An absent count is left for Normalize to make the default.
			want := []search.SignalFilter{{Kind: search.SignalBiological, MinCount: 3}, {Kind: search.SignalGeological}}
			if !reflect.DeepEqual(q.Signals, want) {
				t.Errorf("Signals = %+v, want %+v", q.Signals, want)
			}
		}},
		{"ring_hotspots", map[string]any{"ring_hotspots": []any{
			map[string]any{"mineral": "painite", "min_count": 2},
			map[string]any{"mineral": "Low Temperature Diamonds"},
		}}, func(t *testing.T, q search.BodyQuery) {
			want := []search.HotspotFilter{{Mineral: "painite", MinCount: 2}, {Mineral: "Low Temperature Diamonds"}}
			if !reflect.DeepEqual(q.Hotspots, want) {
				t.Errorf("Hotspots = %+v, want %+v", q.Hotspots, want)
			}
		}},
		{"ring_types", map[string]any{"ring_types": []string{"metal_rich", "icy"}}, func(t *testing.T, q search.BodyQuery) {
			if want := []search.RingType{search.RingMetalRich, search.RingIcy}; !reflect.DeepEqual(q.RingTypes, want) {
				t.Errorf("RingTypes = %v, want %v", q.RingTypes, want)
			}
		}},
		{"max_gravity_g", map[string]any{"max_gravity_g": 0.5}, func(t *testing.T, q search.BodyQuery) {
			if q.MaxGravityG != 0.5 {
				t.Errorf("MaxGravityG = %v, want 0.5", q.MaxGravityG)
			}
		}},
		{"max_arrival_ls", map[string]any{"max_arrival_ls": 2000}, func(t *testing.T, q search.BodyQuery) {
			if q.MaxArrivalLS != 2000 {
				t.Errorf("MaxArrivalLS = %v, want 2000", q.MaxArrivalLS)
			}
		}},
		{"system_power_state", map[string]any{"system_power_state": []string{"unoccupied", "fortified"}}, func(t *testing.T, q search.BodyQuery) {
			if want := []search.PowerState{search.PowerStateUnoccupied, search.PowerStateFortified}; !reflect.DeepEqual(q.SystemPowerStates, want) {
				t.Errorf("SystemPowerStates = %v, want %v", q.SystemPowerStates, want)
			}
		}},
		{"system_controlling_power", map[string]any{"system_controlling_power": []string{"jerome archer", "Yuri Grom"}}, func(t *testing.T, q search.BodyQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if want := []string{"jerome archer", "Yuri Grom"}; !reflect.DeepEqual(q.SystemControllingPowers, want) {
				t.Errorf("SystemControllingPowers = %q, want %q", q.SystemControllingPowers, want)
			}
		}},
		{"sort", map[string]any{"sort_by": "material_percent", "sort_direction": "descending", "sort_name": " polonium"}, func(t *testing.T, q search.BodyQuery) {
			// The tool passes the caller's name on; the service resolves it.
			if want := (search.SortOrder[search.BodyOrder]{By: search.BodyOrderMaterialPercent, Direction: search.SortDescending, Name: " polonium"}); q.Sort != want {
				t.Errorf("Sort = %+v, want %+v", q.Sort, want)
			}
			// An order by a material asks for no material.
			if q.Materials != nil {
				t.Errorf("Materials = %+v, want none", q.Materials)
			}
		}},
		{"sort_direction_alone", map[string]any{"sort_direction": "descending"}, func(t *testing.T, q search.BodyQuery) {
			if want := (search.SortOrder[search.BodyOrder]{Direction: search.SortDescending}); q.Sort != want {
				t.Errorf("Sort = %+v, want %+v", q.Sort, want)
			}
		}},
		{"limit", map[string]any{"limit": search.MaxLimit}, func(t *testing.T, q search.BodyQuery) {
			if q.Limit != search.MaxLimit {
				t.Errorf("Limit = %d, want %d", q.Limit, search.MaxLimit)
			}
		}},
		{"page", map[string]any{"page": 3}, func(t *testing.T, q search.BodyQuery) {
			if q.Page != 3 {
				t.Errorf("Page = %d, want 3", q.Page)
			}
		}},
		{"absent_values", nil, func(t *testing.T, q search.BodyQuery) {
			// Absent values mean "no limit", "either" and "the default".
			// Whether the SDK filled a schema default in or not, the query
			// must normalise to the same as one that gives only the system.
			got, err := q.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			want, err := search.BodyQuery{ReferenceSystem: "Sol"}.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("normalised query = %+v, want %+v", got, want)
			}
			if q.Landable != nil || q.Subtypes != nil || q.Materials != nil || q.Signals != nil || q.Hotspots != nil || q.RingTypes != nil ||
				q.SystemPowerStates != nil || q.SystemControllingPowers != nil {
				t.Errorf("query has a filter that was not asked for: %+v", q)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{bodyPage: emptyBodyPage()}
			cs, _ := connect(t, fake, fixedNow)
			args := map[string]any{"reference_system": "Sol"}
			for k, v := range c.args {
				args[k] = v
			}
			mcptest.Answer(t, callTool(t, cs, findBodies, args))
			c.check(t, fake.lastBodyQuery(t))
		})
	}
}

// bodiesPage returns a two-row page of bodies from Sol, holding everything
// a row can show, whatever the call asked for. The first body is a real one;
// the second is made up.
func bodiesPage() search.BodyPage {
	// A time zone other than UTC, to show updated_at is written in UTC.
	cet := time.FixedZone("CET", 3600)
	return search.BodyPage{
		Reference: search.System{ID: 10477373803, Name: "Sol"},
		Bodies: []search.Body{
			{
				ID: 180145163803298155, Name: "Alpha Centauri B 1", SystemName: "Alpha Centauri",
				Type: "Planet", Subtype: "Metal-rich body",
				DistanceLY: 4.37712002205788, ArrivalLS: 4575.52333, Landable: true, GravityG: 1.47252513510758,
				Materials: []search.MaterialShare{{Name: "Polonium", Percent: 1.018313}},
				Signals:   []search.SignalCount{{Kind: search.SignalGeological, Count: 2}, {Kind: search.SignalHuman, Count: 15}},
				Rings:     []search.Ring{{Name: "Alpha Centauri B 1 A Ring", Type: search.RingMetallic, Hotspots: []search.HotspotCount{{Mineral: "Painite", Count: 1}}}},
				UpdatedAt: fixedNow.Add(-(49*time.Hour + 59*time.Minute)).In(cet),
			},
			{
				ID: 36028807496337771, Name: "Test Planet 2", SystemName: "Test System",
				Type: "Planet", Subtype: "Icy body",
				DistanceLY: 7.0, ArrivalLS: 120.4, Landable: false, // no gravity, no signals
				Materials: []search.MaterialShare{{Name: "Polonium", Percent: 1.5}, {Name: "Tin", Percent: 0.004}},
				Rings: []search.Ring{
					{Name: "Test Planet 2 A Ring", Type: search.RingMetalRich, Hotspots: []search.HotspotCount{{Mineral: "Painite", Count: 3}, {Mineral: "Platinum", Count: 2}}},
					{Name: "Test Planet 2 B Ring"}, // a type the domain does not know, and no hotspot
				},
				RingsOmitted: 1,
				// A source clock ahead of ours, within the skew: the row is 0 days old.
				UpdatedAt: fixedNow.Add(4 * time.Minute),
			},
		},
		Total: 31, Page: 1, Limit: 2,
	}
}

func TestFindBodiesBuildsOutput(t *testing.T) {
	base := []map[string]any{
		{
			"name": "Alpha Centauri B 1", "system": "Alpha Centauri", "type": "Planet", "subtype": "Metal-rich body",
			"distance_ly": 4.38, "arrival_ls": 4576.0, "landable": true, "gravity_g": 1.47,
			"signals":    []any{map[string]any{"kind": "geological", "count": 2.0}, map[string]any{"kind": "human", "count": 15.0}},
			"updated_at": "3311-03-12T10:01:00Z", "age_days": 2.0,
		},
		{
			// No gravity_g and no signals: the source gives none.
			"name": "Test Planet 2", "system": "Test System", "type": "Planet", "subtype": "Icy body",
			"distance_ly": 7.0, "arrival_ls": 120.0, "landable": false,
			"updated_at": "3311-03-14T12:04:00Z", "age_days": 0.0,
		},
	}
	materialPart := []map[string]any{
		{"materials": []any{map[string]any{"name": "Polonium", "percent": 1.02}}},
		{"materials": []any{map[string]any{"name": "Polonium", "percent": 1.5}, map[string]any{"name": "Tin", "percent": 0.0}}},
	}
	ringPart := []map[string]any{
		{"rings": []any{map[string]any{"name": "Alpha Centauri B 1 A Ring", "type": "metallic",
			"hotspots": []any{map[string]any{"mineral": "Painite", "count": 1.0}}}}},
		{
			"rings": []any{
				map[string]any{"name": "Test Planet 2 A Ring", "type": "metal_rich", "hotspots": []any{
					map[string]any{"mineral": "Painite", "count": 3.0}, map[string]any{"mineral": "Platinum", "count": 2.0},
				}},
				map[string]any{"name": "Test Planet 2 B Ring"},
			},
			"rings_omitted": 1.0,
		},
	}
	merge := func(i int, parts ...[]map[string]any) map[string]any {
		out := map[string]any{}
		for _, p := range append([][]map[string]any{base}, parts...) {
			for k, v := range p[i] {
				out[k] = v
			}
		}
		return out
	}
	// The caller writes the names differently from Spansh. The tool shows
	// what the page holds, which search.Service cut to what was asked.
	materials := []any{map[string]any{"name": " polonium ", "min_percent": 1}}
	hotspots := []any{map[string]any{"mineral": "PAINITE"}}

	cases := []struct {
		name string
		args map[string]any
		want []any
	}{
		// Materials are present only when asked for, and rings only when
		// rings or hotspots were, whatever the page's rows hold.
		{"neither", nil, []any{merge(0), merge(1)}},
		{"materials", map[string]any{"materials": materials}, []any{merge(0, materialPart), merge(1, materialPart)}},
		{"ring_hotspots", map[string]any{"ring_hotspots": hotspots}, []any{merge(0, ringPart), merge(1, ringPart)}},
		{"ring_types", map[string]any{"ring_types": []string{"metal_rich", "metallic"}}, []any{merge(0, ringPart), merge(1, ringPart)}},
		{"materials_and_rings", map[string]any{"materials": materials, "ring_hotspots": hotspots}, []any{
			merge(0, materialPart, ringPart), merge(1, materialPart, ringPart),
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, _ := connect(t, &fakeSearcher{bodyPage: bodiesPage()}, fixedNow)
			args := map[string]any{"reference_system": "sol", "page": 1, "limit": 2}
			for k, v := range c.args {
				args[k] = v
			}
			_, got := mcptest.Answer(t, callTool(t, cs, findBodies, args))
			want := map[string]any{
				"reference_system": "Sol",
				"bodies":           c.want,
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
			s := fmt.Sprint(got)
			for _, id := range []string{"10477373803", "180145163803298155", "36028807496337771"} {
				if strings.Contains(s, id) {
					t.Errorf("output carries the id %s: %v", id, got)
				}
			}
		})
	}

	t.Run("gravity_never_rounds_above_the_limit", func(t *testing.T) {
		for _, c := range []struct {
			gravity, limit float64 // limit 0 for none
			want           float64
		}{
			{0.0996, 0.0996, 0.0996}, // two decimals would show 0.10, above the limit
			{0.0996, 0, 0.1},
			{0.104, 0.1, 0.1}, // within the tolerance; rounding does not cross the limit
			{0.25, 0.3, 0.25},
		} {
			p := bodiesPage()
			p.Bodies = p.Bodies[:1]
			p.Bodies[0].GravityG = c.gravity
			cs, _ := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
			args := map[string]any{"reference_system": "Sol"}
			if c.limit > 0 {
				args["max_gravity_g"] = c.limit
			}
			_, got := mcptest.Answer(t, callTool(t, cs, findBodies, args))
			row := got["bodies"].([]any)[0].(map[string]any)
			if row["gravity_g"] != c.want {
				t.Errorf("gravity %v with limit %v shows as %v, want %v", c.gravity, c.limit, row["gravity_g"], c.want)
			}
		}
	})

	// Neither page can come from search.Service, which verifies that every
	// row has what was asked for. The tool does not guess.
	for _, c := range []struct {
		name string
		args map[string]any
		cut  func(b *search.Body)
	}{
		{"material_row_without_material", map[string]any{"materials": materials}, func(b *search.Body) { b.Materials = nil }},
		{"hotspot_row_without_ring", map[string]any{"ring_hotspots": hotspots}, func(b *search.Body) { b.Rings = nil }},
		{"ring_type_row_without_ring", map[string]any{"ring_types": []string{"icy"}}, func(b *search.Body) { b.Rings = nil }},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := bodiesPage()
			c.cut(&p.Bodies[1])
			cs, logs := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
			args := map[string]any{"reference_system": "Sol"}
			for k, v := range c.args {
				args[k] = v
			}
			res := callTool(t, cs, findBodies, args)
			if !res.IsError || mcptest.OnlyText(t, res) != toolkit.GenericFailure {
				t.Errorf("result = %s (error %t), want the generic failure", mcptest.OnlyText(t, res), res.IsError)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "ERROR" {
				t.Errorf("log lines = %v, want one at error level", recs)
			}
		})
	}

	t.Run("next_page", func(t *testing.T) {
		for _, c := range []struct {
			name         string
			total, page  int
			rows, limit  int
			capped       bool
			wantNextPage any // nil when absent
		}{
			{"more_after_first", 30, 0, 2, 2, false, 1.0},
			{"last_page_full", 4, 1, 2, 2, false, nil},
			{"capped_full_page", 4, 1, 2, 2, true, 2.0},
			{"capped_short_page", 5, 2, 1, 2, true, nil},
		} {
			t.Run(c.name, func(t *testing.T) {
				p := bodiesPage()
				p.Bodies = p.Bodies[:c.rows]
				p.Total, p.TotalIsCapped, p.Page, p.Limit = c.total, c.capped, c.page, c.limit
				cs, _ := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol", "page": c.page, "limit": c.limit}))
				next, present := got["next_page"]
				if c.wantNextPage == nil && present {
					t.Errorf("next_page = %v, want it absent", next)
				}
				if c.wantNextPage != nil && next != c.wantNextPage {
					t.Errorf("next_page = %v, want %v", next, c.wantNextPage)
				}
				if got["total_is_capped"] != c.capped {
					t.Errorf("total_is_capped = %v, want %v", got["total_is_capped"], c.capped)
				}
				if _, ok := got["hint"]; ok {
					t.Errorf("a page with rows has a hint: %v", got["hint"])
				}
			})
		}
	})
}

// TestShareRoundingNeverDropsBelowMinimum checks that a material's share is
// shown to two decimals, but never below a minimum asked for that it meets,
// so that a scenario's check on the shown value cannot fail a row that
// verification passed.
func TestShareRoundingNeverDropsBelowMinimum(t *testing.T) {
	// show returns the shares the tool shows for a row with shares, asked
	// for with minimums.
	show := func(t *testing.T, shares []search.MaterialShare, minimums []float64) []any {
		t.Helper()
		p := bodiesPage()
		p.Bodies = p.Bodies[:1]
		p.Bodies[0].Materials = shares
		var asked []any
		for i, m := range minimums {
			asked = append(asked, map[string]any{"name": fmt.Sprintf("material %d", i), "min_percent": m})
		}
		cs, _ := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol", "materials": asked}))
		row := got["bodies"].([]any)[0].(map[string]any)
		var out []any
		for _, m := range row["materials"].([]any) {
			out = append(out, m.(map[string]any)["percent"])
		}
		return out
	}

	for _, c := range []struct {
		name     string
		share    float64
		minimums []float64
		want     float64
	}{
		{"two_decimals", 1.018313, []float64{1}, 1.02},
		{"rounds_to_the_minimum", 1.004, []float64{1}, 1.0},
		{"three_decimal_minimum", 1.004, []float64{1.004}, 1.004},
		{"three_decimal_minimum_met_with_room", 1.0049, []float64{1.004}, 1.0049},
		{"many_decimal_minimum", 25.123456, []float64{25.12345}, 25.123456},
		{"just_below_the_minimum", 2.9996, []float64{3}, 3.0}, // verification's tolerance: two decimals already show 3
		{"rounding_up", 1.005001, []float64{1.005}, 1.01},
		{"no_minimum", 0.004, []float64{0}, 0.0},
		// The tool cannot tell which minimum is this material's; one that a
		// share meets keeps it unrounded, which is still its true value.
		{"another_materials_minimum", 2.3543, []float64{0, 2.3541}, 2.3543},
		{"a_minimum_above_the_share", 2.354314, []float64{2.5}, 2.35},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := show(t, []search.MaterialShare{{Name: "Polonium", Percent: c.share}}, c.minimums)
			if len(got) != 1 || got[0] != c.want {
				t.Errorf("share %v asked at least %v shows as %v, want %v", c.share, c.minimums, got, c.want)
			}
		})
	}

	t.Run("sweep", func(t *testing.T) {
		// Every share at or above the minimum shows at or above it, and
		// within 0.005 of its true value.
		for _, least := range []float64{0.5, 1, 1.004, 1.0049, 2.125, 7.77777} {
			var shares []search.MaterialShare
			for i := range 200 {
				shares = append(shares, search.MaterialShare{Name: fmt.Sprint(i), Percent: least + float64(i)*0.0007})
			}
			for i, v := range show(t, shares, []float64{least}) {
				shown, share := v.(float64), shares[i].Percent
				if shown < least {
					t.Errorf("share %v asked at least %v shows as %v, below it", share, least, shown)
				}
				if math.Abs(shown-share) > 0.005+1e-9 {
					t.Errorf("share %v shows as %v, more than rounding away", share, shown)
				}
			}
		}
	})
}

func TestFindBodiesZeroResults(t *testing.T) {
	cases := []struct {
		name     string
		args     map[string]any
		page     search.BodyPage
		wantHint []string // each must appear in the hint
		notHint  []string // none may appear in the hint
	}{
		{
			name: "narrow_search",
			args: map[string]any{
				"reference_system": "Sol", "max_distance_ly": 10, "max_arrival_ls": 500, "max_gravity_g": 0.2,
				"materials":     []any{map[string]any{"name": "Polonium", "min_percent": 1.5}},
				"signals":       []any{map[string]any{"kind": "biological", "min_count": 3}},
				"ring_hotspots": []any{map[string]any{"mineral": "Painite", "min_count": 2}},
				"subtypes":      []string{"Icy body"},
				"ring_types":    []string{"icy"},
				"landable":      true,
			},
			page: emptyBodyPage(),
			wantHint: []string{"No body matched", "Sol", "scanned", "max_distance_ly", "max_arrival_ls", "max_gravity_g",
				"min_percent", "a signal's min_count", "a ring hotspot's min_count", "fewer materials, signals or ring hotspots",
				"subtypes", "ring_types"},
			// With a material asked for, the body is landable anyway.
			notHint: []string{"landable", "station"},
		},
		{
			name:     "landable_without_materials",
			args:     map[string]any{"reference_system": "Sol", "landable": false},
			page:     emptyBodyPage(),
			wantHint: []string{"No body matched", "scanned", "leave landable out"},
			notHint:  []string{"max_distance_ly", "min_percent", "min_count", "fewer", "ring_types", "subtypes"},
		},
		{
			name: "nothing_left_to_widen",
			args: map[string]any{
				"reference_system": "Sol",
				"materials":        []any{map[string]any{"name": "Polonium"}},
				"ring_types":       []string{"icy", "metal_rich", "metallic", "rocky"},
			},
			page:     emptyBodyPage(),
			wantHint: []string{"No body matched", "scanned", "no filter left to widen"},
		},
		{
			// One ring type named as often as there are types is still one
			// type.
			name: "repeated_ring_type_still_narrows",
			args: map[string]any{
				"reference_system": "Sol",
				"ring_types":       repeated(search.RingIcy, len(search.AllRingTypes())),
			},
			page:     emptyBodyPage(),
			wantHint: []string{"No body matched", "allow more ring_types"},
			notHint:  []string{"no filter left to widen"},
		},
		{
			name:     "page_past_the_end",
			args:     map[string]any{"reference_system": "Sol", "page": 5},
			page:     search.BodyPage{Reference: search.System{Name: "Sol"}, Total: 12, Page: 5, Limit: search.DefaultLimit},
			wantHint: []string{"Page 5 is past the end", "12 bodies", "pages 0 to 1"},
			notHint:  []string{"scanned"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{bodyPage: c.page}, fixedNow)
			text, got := mcptest.Answer(t, callTool(t, cs, findBodies, c.args)) // not an error, and it passed the output schema

			// A nil slice would encode as null and still pass the schema.
			if !strings.Contains(text, `"bodies":[]`) {
				t.Errorf("result text has no empty bodies list:\n%s", text)
			}
			if _, ok := got["next_page"]; ok {
				t.Errorf("next_page = %v, want it absent", got["next_page"])
			}
			hint, _ := got["hint"].(string)
			if hint == "" {
				t.Fatalf("no hint in %s", text)
			}
			for _, w := range c.wantHint {
				if !strings.Contains(hint, w) {
					t.Errorf("hint %q does not mention %q", hint, w)
				}
			}
			for _, w := range c.notHint {
				if strings.Contains(hint, w) {
					t.Errorf("hint %q mentions %q, which the search did not use", hint, w)
				}
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "ok" {
				t.Errorf("log lines = %v, want one with outcome ok", recs)
			}
		})
	}
}

// TestBodiesErrorWording checks the wording of the domain's errors that
// find_bodies' calls can reach: the schema lets a blank name through, and
// only the source knows which names exist.
func TestBodiesErrorWording(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		err  error
		want string
	}{
		{
			name: "blank_material",
			args: map[string]any{"reference_system": "Sol", "materials": []any{map[string]any{"name": "  "}}},
			want: `The argument materials.name has the value "  ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "blank_mineral",
			args: map[string]any{"reference_system": "Sol", "ring_hotspots": []any{map[string]any{"mineral": ""}}},
			want: `The argument ring_hotspots.mineral has the value "", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "blank_subtype",
			args: map[string]any{"reference_system": "Sol", "subtypes": []string{" "}},
			want: `The argument subtypes has the value " ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "unknown_material",
			args: map[string]any{"reference_system": "Sol", "materials": []any{map[string]any{"name": "Polonum"}}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabMaterial, Name: "Polonum", Suggestions: []string{"Polonium"},
				Listed: []string{"Polonium", "Tellurium"}, ListSize: 2}),
			want: `No material is named "Polonum". Its closest names are: "Polonium". ` + closeMeansText +
				` Every material Spansh lists, 2 names: "Polonium", "Tellurium". ` + refusalEndOne,
		},
		{
			name: "unknown_mineral",
			args: map[string]any{"reference_system": "Sol", "ring_hotspots": []any{map[string]any{"mineral": "Panite"}}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabRingHotspot, Name: "Panite", Suggestions: []string{"Painite"},
				Listed: []string{"Painite", "Platinum"}, ListSize: 2}),
			want: `No ring hotspot mineral is named "Panite". Its closest names are: "Painite". ` + closeMeansText +
				` Every ring hotspot mineral Spansh lists, 2 names: "Painite", "Platinum". ` + refusalEndOne,
		},
		{
			name: "unknown_subtype",
			args: map[string]any{"reference_system": "Sol", "subtypes": []string{"Earthlike"}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "Earthlike", Suggestions: []string{"Earth-like world"},
				Listed: []string{"Earth-like world", "Water world"}, ListSize: 2}),
			want: `No body subtype is named "Earthlike". Its closest names are: "Earth-like world". ` + closeMeansText +
				` Every body subtype Spansh lists, 2 names: "Earth-like world", "Water world". ` + refusalEndOne,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			res := callTool(t, cs, findBodies, c.args)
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

	// Every field name the domain gives a body query error has a property to
	// name, so no wording falls back to a Go name.
	many := func(n int) []search.MaterialFilter {
		out := make([]search.MaterialFilter, n)
		for i := range out {
			out[i] = search.MaterialFilter{Name: fmt.Sprint(i)}
		}
		return out
	}
	for _, q := range []search.BodyQuery{
		{ReferenceSystem: ""},
		{ReferenceSystem: "Sol", MaxDistanceLY: -1},
		{ReferenceSystem: "Sol", MaxGravityG: math.NaN()},
		{ReferenceSystem: "Sol", MaxArrivalLS: -1},
		{ReferenceSystem: "Sol", BodyType: "x"},
		{ReferenceSystem: "Sol", Subtypes: []string{""}},
		{ReferenceSystem: "Sol", Materials: many(search.MaxMaterials + 1)},
		{ReferenceSystem: "Sol", Materials: []search.MaterialFilter{{Name: ""}}},
		{ReferenceSystem: "Sol", Materials: []search.MaterialFilter{{Name: "a", MinPercent: search.MaxMaterialPercent + 1}}},
		{ReferenceSystem: "Sol", Materials: []search.MaterialFilter{{Name: "a", MinPercent: -1}}},
		{ReferenceSystem: "Sol", Signals: []search.SignalFilter{{}}},
		{ReferenceSystem: "Sol", Signals: []search.SignalFilter{{Kind: "x"}}},
		{ReferenceSystem: "Sol", Signals: []search.SignalFilter{{Kind: search.SignalHuman, MinCount: -1}}},
		{ReferenceSystem: "Sol", Genera: search.AllGenera()[:search.MaxGenera+1]},
		{ReferenceSystem: "Sol", Genera: []search.Genus{"x"}},
		{ReferenceSystem: "Sol", Hotspots: []search.HotspotFilter{{Mineral: "a"}, {Mineral: "b"}, {Mineral: "c"}}},
		{ReferenceSystem: "Sol", Hotspots: []search.HotspotFilter{{Mineral: ""}}},
		{ReferenceSystem: "Sol", Hotspots: []search.HotspotFilter{{Mineral: "a", MinCount: -1}}},
		{ReferenceSystem: "Sol", RingTypes: []search.RingType{"x"}},
		{ReferenceSystem: "Sol", SystemPowerStates: []search.PowerState{"x"}},
		{ReferenceSystem: "Sol", SystemControllingPowers: []string{" "}},
		{ReferenceSystem: "Sol", Sort: search.SortOrder[search.BodyOrder]{By: "x"}},
		{ReferenceSystem: "Sol", Sort: search.SortOrder[search.BodyOrder]{By: search.BodyOrderGravity, Direction: "x"}},
		{ReferenceSystem: "Sol", Limit: search.MaxLimit + 1},
		{ReferenceSystem: "Sol", Page: -1},
	} {
		_, err := q.Normalize()
		if err == nil {
			t.Errorf("Normalize accepted %+v", q)
			continue
		}
		cs, _ := connect(t, &fakeSearcher{err: err}, fixedNow)
		text := mcptest.OnlyText(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol"}))
		field := err.(*search.InvalidQueryError).Field
		if !strings.HasPrefix(text, "The argument ") || strings.Contains(text, "argument "+field+" ") {
			t.Errorf("the wording of %v names the Go field: %s", err, text)
		}
	}
}

// testBodiesSchemaComesFromDomain is TestSchemaComesFromDomain for
// find_bodies.
func testBodiesSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
	schema := viewOf(t, listedToolNamed(t, cs, findBodies).InputSchema)
	props := schema.Properties

	// reference_system is optional: left out, the search starts from the
	// player's system.
	if len(schema.Required) != 0 {
		t.Errorf("required = %v, want none", schema.Required)
	}

	// The defaults the schema shows are the ones Normalize applies.
	n, err := search.BodyQuery{
		ReferenceSystem: "Sol",
		Materials:       []search.MaterialFilter{{Name: "Polonium"}},
		Signals:         []search.SignalFilter{{Kind: search.SignalBiological}},
		Hotspots:        []search.HotspotFilter{{Mineral: "Painite"}},
	}.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}

	mats := props["materials"]
	if mats.MaxItems == nil || *mats.MaxItems != search.MaxMaterials {
		t.Errorf("materials maxItems = %v, want %d", mats.MaxItems, search.MaxMaterials)
	}
	if mats.Items == nil {
		t.Fatalf("materials has no item schema: %+v", mats)
	}
	if !reflect.DeepEqual(mats.Items.Required, []string{"name"}) {
		t.Errorf("materials items required = %v, want [name]", mats.Items.Required)
	}
	if name := mats.Items.Properties["name"]; name.Type != "string" || name.Enum != nil {
		t.Errorf("materials.name = %+v, want a free string", name)
	}
	pct := mats.Items.Properties["min_percent"]
	if pct.Minimum == nil || *pct.Minimum != 0 || pct.Maximum == nil || *pct.Maximum != search.MaxMaterialPercent {
		t.Errorf("materials.min_percent bounds = %v..%v, want 0..%d", pct.Minimum, pct.Maximum, search.MaxMaterialPercent)
	}
	if pct.Default != n.Materials[0].MinPercent {
		t.Errorf("materials.min_percent default = %v, want %v, the share Normalize leaves", pct.Default, n.Materials[0].MinPercent)
	}

	sigs := props["signals"]
	if sigs.Items == nil {
		t.Fatalf("signals has no item schema: %+v", sigs)
	}
	if !reflect.DeepEqual(sigs.Items.Required, []string{"kind"}) {
		t.Errorf("signals items required = %v, want [kind]", sigs.Items.Required)
	}
	if kind := sigs.Items.Properties["kind"]; !reflect.DeepEqual(kind.Enum, anyStrings(search.AllBodySignals())) {
		t.Errorf("signals.kind enum = %v, want %v", kind.Enum, search.AllBodySignals())
	}
	hot := props["ring_hotspots"]
	if hot.MaxItems == nil || *hot.MaxItems != search.MaxHotspots {
		t.Errorf("ring_hotspots maxItems = %v, want %d", hot.MaxItems, search.MaxHotspots)
	}
	if hot.Items == nil {
		t.Fatalf("ring_hotspots has no item schema: %+v", hot)
	}
	if !reflect.DeepEqual(hot.Items.Required, []string{"mineral"}) {
		t.Errorf("ring_hotspots items required = %v, want [mineral]", hot.Items.Required)
	}
	if m := hot.Items.Properties["mineral"]; m.Type != "string" || m.Enum != nil {
		t.Errorf("ring_hotspots.mineral = %+v, want a free string", m)
	}
	for name, count := range map[string]schemaView{
		"signals.min_count":       sigs.Items.Properties["min_count"],
		"ring_hotspots.min_count": hot.Items.Properties["min_count"],
	} {
		if count.Minimum == nil || *count.Minimum != 1 {
			t.Errorf("%s minimum = %v, want 1", name, count.Minimum)
		}
		if count.Default != float64(search.DefaultMinCount) || count.Default != float64(n.Signals[0].MinCount) || count.Default != float64(n.Hotspots[0].MinCount) {
			t.Errorf("%s default = %v, want %d, the count Normalize applies", name, count.Default, search.DefaultMinCount)
		}
	}
	if rt := props["ring_types"]; rt.Items == nil || !reflect.DeepEqual(rt.Items.Enum, anyStrings(search.AllRingTypes())) {
		t.Errorf("ring_types items = %+v, want enum %v", rt.Items, search.AllRingTypes())
	}
	gen := props["genera"]
	if gen.Items == nil || !reflect.DeepEqual(gen.Items.Enum, anyStrings(search.AllGenera())) {
		t.Errorf("genera items = %+v, want enum %v", gen.Items, search.AllGenera())
	}
	if gen.MaxItems == nil || *gen.MaxItems != search.MaxGenera {
		t.Errorf("genera maxItems = %v, want %d", gen.MaxItems, search.MaxGenera)
	}
	for _, name := range []string{"subtypes", "volcanism", "atmospheres"} {
		if st := props[name]; st.Items == nil || st.Items.Type != "string" || st.Items.Enum != nil {
			t.Errorf("%s items = %+v, want free strings", name, st.Items)
		}
	}
	if l := props["landable"]; !reflect.DeepEqual(l.Type, []any{"null", "boolean"}) || l.Default != nil {
		t.Errorf("landable = %+v, want a boolean that may be absent, with no default", l)
	}
	for _, name := range []string{"max_distance_ly", "max_gravity_g", "max_arrival_ls"} {
		if m := props[name].ExclusiveMinimum; m == nil || *m != 0 {
			t.Errorf("%s exclusiveMinimum = %v, want 0", name, m)
		}
	}

	// The shared properties are built by the same code as find_stations'
	// own, so their schemas are the same.
	stations := viewOf(t, listedToolNamed(t, cs, findStations).InputSchema).Properties
	shared := []string{"reference_system", "max_distance_ly", "reference_system_only", "limit", "page", "sort_direction"}
	for _, name := range shared {
		if !reflect.DeepEqual(props[name], stations[name]) {
			t.Errorf("%s = %+v; find_stations has %+v", name, props[name], stations[name])
		}
	}
	if ps := props["system_power_state"]; ps.Items == nil || !reflect.DeepEqual(ps.Items.Enum, anyStrings(search.AllPowerStates())) {
		t.Errorf("system_power_state items = %+v, want enum %v", ps.Items, search.AllPowerStates())
	}
	if by := props["sort_by"]; by.Type != "string" || !reflect.DeepEqual(by.Enum, anyStrings(search.AllBodyOrders())) || by.Default != nil {
		t.Errorf("sort_by = %+v, want a string of the enum %v with no default", by, search.AllBodyOrders())
	}
	if n := props["sort_name"]; n.Type != "string" || n.Enum != nil || n.Default != nil {
		t.Errorf("sort_name = %+v, want a free string with no default", n)
	}
	if b := props["body_type"]; b.Type != "string" || !reflect.DeepEqual(b.Enum, anyStrings(search.AllBodyTypes())) || b.Default != nil {
		t.Errorf("body_type = %+v, want a string of the enum %v with no default", b, search.AllBodyTypes())
	}
	if b := props["body_name"]; b.Type != "string" || b.Enum != nil || b.Default != nil {
		t.Errorf("body_name = %+v, want a free string with no default", b)
	}
	if cp := props["system_controlling_power"]; cp.Items == nil || cp.Items.Type != "string" || cp.Items.Enum != nil {
		t.Errorf("system_controlling_power items = %+v, want free strings", cp.Items)
	}
	wantProps := append(shared, "landable", "subtypes", "materials", "signals", "genera", "ring_hotspots", "ring_types",
		"max_gravity_g", "max_arrival_ls", "volcanism", "atmospheres", "system_power_state", "system_controlling_power", "updated_after", "body_name", "body_type", "sort_by", "sort_name")
	if len(props) != len(wantProps) {
		t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
	}
	for _, name := range wantProps {
		if _, ok := props[name]; !ok {
			t.Errorf("input has no property %q", name)
		}
	}
}

// testBodiesDescriptionRules is TestDescriptionRules for find_bodies.
func testBodiesDescriptionRules(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
	d := listedToolNamed(t, cs, findBodies).Description

	t.Logf("description: %d bytes", len(d))
	if len(d) >= 4000 {
		t.Errorf("description is %d bytes, want under 4000", len(d))
	}
	if !strings.HasPrefix(d, "Finds Elite Dangerous planets, moons and stars") {
		t.Errorf("description does not start with what the tool finds: %q", d)
	}
	body, examples, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with example calls: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range []string{
		"only bodies that players have scanned", "no one has scanned", // an empty answer can mean "not scanned yet"
		"only bodies that can be landed on have material shares", // where shares exist
		"stars are bodies too", "leaves stars out", "a moon is a planet", "body_name finds one body by its name", // that stars come back, and what leaves them out
		"hotspots belong to a body's rings", "must be met in one ring", "not added together", // the hotspot rule
		fmt.Sprintf("at most %d materials", search.MaxMaterials), fmt.Sprintf("at most %d ring hotspot", search.MaxHotspots), // the input caps
		fmt.Sprintf("at most %d rings", search.MaxRings), "rings_omitted", // the trim
		"only the materials asked for",
		"nearest first or by sort_by, such as the highest share of a material or the strongest gravity: ", // the order
		"ignoring case, spaces and punctuation",
		"reported by players", "updated_at", "age_days",
		"reference_system may be left out", "sent to spansh", // where a search starts
	} {
		if !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
			t.Errorf("description does not say %q", want)
		}
	}

	// Two examples, one call per line, each accepted by the tool: one for a
	// material and one for a hotspot.
	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 2 {
		t.Fatalf("description has %d examples, want 2: %q", len(lines), examples)
	}
	for i, want := range []string{"materials", "ring_hotspots"} {
		var args map[string]any
		if err := json.Unmarshal([]byte(lines[i]), &args); err != nil {
			t.Fatalf("example %d is not a JSON object: %v: %q", i, err, lines[i])
		}
		if _, ok := args["reference_system"]; !ok {
			t.Errorf("example %d names no reference_system: %q", i, lines[i])
		}
		if _, ok := args[want]; !ok {
			t.Errorf("example %d does not ask for %s: %q", i, want, lines[i])
		}
		mcptest.Answer(t, callTool(t, cs, findBodies, args))
	}
}

// TestBodiesDescriptionSaysWhatLeavesStarsOut checks the find_bodies
// description's sentences about stars: the one that names every filter that
// leaves stars out (each checked live by spansh's
// TestLiveBodyFiltersThatLeaveStarsOut), and the one that sends a search by
// star kind or for a main star to find_stars without sending ring and
// hotspot searches away, as find_stars cannot answer them.
func TestBodiesDescriptionSaysWhatLeavesStarsOut(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
	d := listedToolNamed(t, cs, findBodies).Description

	sentence := func(start string) string {
		t.Helper()
		i := strings.Index(d, start)
		if i < 0 {
			t.Fatalf("the description has no sentence starting %q: %q", start, d)
		}
		end := strings.Index(d[i:], ". ")
		if end < 0 {
			t.Fatalf("the sentence starting %q does not end: %q", start, d[i:])
		}
		return d[i : i+end+1]
	}

	leaves := sentence("Stars are bodies too")
	for _, filter := range []string{"landable, true or false", "a gravity limit", "any material", "any surface signal"} {
		if !strings.Contains(leaves, filter) {
			t.Errorf("the sentence on what leaves stars out does not name %q: %q", filter, leaves)
		}
	}
	if !strings.HasSuffix(leaves, "leaves stars out.") {
		t.Errorf("the sentence does not say the filters leave stars out: %q", leaves)
	}

	pointer := sentence("To find stars by kind")
	for _, want := range []string{"or a system's main star", "use find_stars", "ring and hotspot searches here include stars", "brown dwarfs with rings"} {
		if !strings.Contains(pointer, want) {
			t.Errorf("the sentence pointing at find_stars does not say %q: %q", want, pointer)
		}
	}
	// find_stars is named only in that sentence, so no ring or hotspot
	// search is sent to it.
	if n := strings.Count(d, "find_stars"); n != 1 {
		t.Errorf("the description names find_stars %d times, want once: %q", n, d)
	}
}

// TestFindBodiesVolcanismAndAtmosphere checks find_bodies' two filters of
// cycle 9 and the two row properties beside them: how the arguments reach
// the query, how a row shows them, what an empty answer suggests, and the
// wording of the errors either can get.
func TestFindBodiesVolcanismAndAtmosphere(t *testing.T) {
	// onePage is a page of one body with the volcanism and atmosphere given.
	onePage := func(volcanism, atmosphere string) search.BodyPage {
		p := bodiesPage()
		p.Bodies = p.Bodies[:1]
		p.Bodies[0].Volcanism, p.Bodies[0].Atmosphere = volcanism, atmosphere
		return p
	}

	t.Run("query", func(t *testing.T) {
		fake := &fakeSearcher{bodyPage: emptyBodyPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{
			"reference_system": "Sol",
			"volcanism":        []string{" water geysers ", "Minor Water Geysers"},
			"atmospheres":      []string{"no atmosphere"},
		}))
		// The tool passes the caller's text on; the service resolves it.
		q := fake.lastBodyQuery(t)
		if want := []string{" water geysers ", "Minor Water Geysers"}; !reflect.DeepEqual(q.Volcanism, want) {
			t.Errorf("Volcanism = %q, want %q", q.Volcanism, want)
		}
		if want := []string{"no atmosphere"}; !reflect.DeepEqual(q.Atmospheres, want) {
			t.Errorf("Atmospheres = %q, want %q", q.Atmospheres, want)
		}

		// Left out, neither is asked for.
		fake = &fakeSearcher{bodyPage: emptyBodyPage()}
		cs, _ = connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol"}))
		if q := fake.lastBodyQuery(t); q.Volcanism != nil || q.Atmospheres != nil {
			t.Errorf("Volcanism, Atmospheres = %q, %q; want neither", q.Volcanism, q.Atmospheres)
		}
	})

	t.Run("output", func(t *testing.T) {
		// A row shows both whether or not they were asked for.
		for _, args := range []map[string]any{
			{"reference_system": "Sol"},
			{"reference_system": "Sol", "volcanism": []string{"major water geysers"}, "atmospheres": []string{"no atmosphere"}},
		} {
			cs, _ := connect(t, &fakeSearcher{bodyPage: onePage("Major Water Geysers", "No atmosphere")}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findBodies, args))
			row := got["bodies"].([]any)[0].(map[string]any)
			if row["volcanism"] != "Major Water Geysers" || row["atmosphere"] != "No atmosphere" {
				t.Errorf("with %v the row's volcanism, atmosphere = %v, %v; want Major Water Geysers, No atmosphere",
					args, row["volcanism"], row["atmosphere"])
			}
		}
	})

	t.Run("output_without_values", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{bodyPage: onePage("", "")}, fixedNow)
		text, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol"}))
		row := got["bodies"].([]any)[0].(map[string]any)
		for _, key := range []string{"volcanism", "atmosphere"} {
			if v, ok := row[key]; ok {
				t.Errorf("the row has %s %v, want it absent when Spansh gives none", key, v)
			}
		}
		if strings.Contains(text, `"volcanism":""`) || strings.Contains(text, `"atmosphere":""`) {
			t.Errorf("the answer shows an empty value:\n%s", text)
		}
	})

	t.Run("zero_results_hint", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{
			"reference_system": "Sol",
			"volcanism":        []string{"Water Geysers"},
			"atmospheres":      []string{"No atmosphere"},
		}))
		hint, _ := got["hint"].(string)
		for _, want := range []string{"allow more kinds of volcanism or leave volcanism out", "none recorded", "allow more atmospheres"} {
			if !strings.Contains(hint, want) {
				t.Errorf("hint %q does not say %q", hint, want)
			}
		}

		// Neither is suggested when neither was asked for.
		cs, _ = connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
		_, got = mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol", "landable": true}))
		if hint, _ := got["hint"].(string); strings.Contains(hint, "volcanism") || strings.Contains(hint, "atmosphere") {
			t.Errorf("hint %q mentions a filter the search did not use", hint)
		}
	})

	errorCases := []struct {
		name string
		args map[string]any
		err  error
		want string
	}{
		{
			name: "unknown_volcanism",
			args: map[string]any{"reference_system": "Sol", "volcanism": []string{"Water Geyser"}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabVolcanism, Name: "Water Geyser",
				Suggestions: []string{"Water Geysers", "Minor Water Geysers"},
				Listed:      []string{"Minor Water Geysers", "Water Geysers"}, ListSize: 2}),
			want: `No kind of volcanism is named "Water Geyser". Its closest names are: "Water Geysers", "Minor Water Geysers". ` + closeMeansText +
				` Every kind of volcanism Spansh lists, 2 names: "Minor Water Geysers", "Water Geysers". ` + refusalEndOne,
		},
		{
			name: "unknown_atmosphere",
			args: map[string]any{"reference_system": "Sol", "atmospheres": []string{"Amonia"}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabAtmosphere, Name: "Amonia", Suggestions: []string{"Ammonia"},
				Listed: []string{"Ammonia", "Water"}, ListSize: 2}),
			want: `No kind of atmosphere is named "Amonia". Its closest names are: "Ammonia". ` + closeMeansText +
				` Every kind of atmosphere Spansh lists, 2 names: "Ammonia", "Water". ` + refusalEndOne,
		},
		{
			name: "blank_volcanism",
			args: map[string]any{"reference_system": "Sol", "volcanism": []string{" "}},
			want: `The argument volcanism has the value " ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "blank_atmosphere",
			args: map[string]any{"reference_system": "Sol", "atmospheres": []string{""}},
			want: `The argument atmospheres has the value "", which is empty, and a value is required. Give it a value and call again.`,
		},
	}
	check := func(t *testing.T, args map[string]any, err error, want string) {
		t.Helper()
		cs, logs := connect(t, &fakeSearcher{err: err}, fixedNow)
		res := callTool(t, cs, findBodies, args)
		if !res.IsError {
			t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
		}
		if got := mcptest.OnlyText(t, res); got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
		if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
			t.Errorf("log lines = %v, want one at info level", recs)
		}
	}
	t.Run("unknown_name_wording", func(t *testing.T) {
		for _, c := range errorCases[:2] {
			t.Run(c.name, func(t *testing.T) { check(t, c.args, c.err, c.want) })
		}
	})
	t.Run("blank_name_wording", func(t *testing.T) {
		// The fake normalises, as search.Service does, so the error is the
		// domain's own, named by its Go field; the wording names the property.
		for _, c := range errorCases[2:] {
			t.Run(c.name, func(t *testing.T) { check(t, c.args, c.err, c.want) })
		}
	})
}

// TestBodiesDescriptionExplainsVolcanismAndAtmosphere checks what the
// find_bodies description says of the two filters of cycle 9, each claim
// checked live by spansh's TestLiveBodyFiltersThatLeaveStarsOut and
// TestLiveSearchAdditions.
func TestBodiesDescriptionExplainsVolcanismAndAtmosphere(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
	d := listedToolNamed(t, cs, findBodies).Description

	t.Run("stars", func(t *testing.T) {
		// What the new filters do to stars is a sentence of its own, after
		// the one cycle 8 wrote about the four other filters, which stays as
		// it was.
		const cycle8 = "Stars are bodies too, and are in the results unless a filter leaves them out: " +
			"giving landable, true or false, a gravity limit, any material or any surface signal leaves stars out."
		if got := sentenceStarting(t, d, "Stars are bodies too"); got != cycle8 {
			t.Errorf("the sentence on the four other filters is\n%q\nwant it unchanged:\n%q", got, cycle8)
		}
		s := sentenceStarting(t, d, "Asking for any volcanism")
		for _, want := range []string{"No volcanism included", "leaves stars out", "atmospheres", "unless No atmosphere is among them", "every star's atmosphere"} {
			if !strings.Contains(s, want) {
				t.Errorf("the sentence on volcanism, atmospheres and stars does not say %q: %q", want, s)
			}
		}
		if strings.Index(d, cycle8) > strings.Index(d, s) {
			t.Errorf("the sentence on volcanism and atmospheres comes before the one on the four other filters: %q", d)
		}
	})

	t.Run("strengths", func(t *testing.T) {
		s := sentenceStarting(t, d, "A kind of volcanism")
		for _, want := range []string{"up to three strengths", "a name of its own",
			"Minor Water Geysers, Water Geysers and Major Water Geysers", "name each strength wanted", "No volcanism is a value too"} {
			if !strings.Contains(s, want) {
				t.Errorf("the sentence on volcanism's strengths does not say %q: %q", want, s)
			}
		}
	})

	t.Run("none_recorded", func(t *testing.T) {
		s := sentenceStarting(t, d, "About half of all bodies")
		if !strings.Contains(s, "no volcanism recorded") || !strings.Contains(s, "a volcanism search never finds them") {
			t.Errorf("the sentence does not say that bodies with none recorded are never found: %q", s)
		}
	})

	t.Run("landable_atmospheres", func(t *testing.T) {
		s := sentenceStarting(t, d, "An atmosphere's name")
		for _, want := range []string{"can carry a prefix", "Thin Ammonia and Thick Ammonia do beside Ammonia",
			"a body that can be landed on has No atmosphere or a thin one", "starts with Thin or Hot thin"} {
			if !strings.Contains(s, want) {
				t.Errorf("the sentence on atmospheres does not say %q: %q", want, s)
			}
		}
	})
}

// TestBodiesLargestAnswerHoldsSystemPowerplay checks that the answer the
// budget test measures has both properties of a body's system's Powerplay
// on every row, the state at the longest of its names and the Power at the
// length of every other name, so that the budget is measured with them.
func TestBodiesLargestAnswerHoldsSystemPowerplay(t *testing.T) {
	longest := 0
	for _, s := range search.AllPowerStates() {
		longest = max(longest, len(s))
	}
	_, rows := largestBodiesAnswer(t)
	for i, r := range rows {
		row, _ := r.(map[string]any)
		if v, _ := row["system_power_state"].(string); len(v) != longest {
			t.Errorf("row %d's system_power_state is %q, want a state of %d characters", i, v, longest)
		}
		if v, _ := row["system_controlling_power"].(string); len(v) != len(longName) {
			t.Errorf("row %d's system_controlling_power is %q, want a name of %d characters", i, v, len(longName))
		}
	}
}

// testBodiesLargestAnswerFitsBudget is TestLargestAnswerFitsBudget for
// find_bodies, on the answer largestBodiesAnswer builds.
func testBodiesLargestAnswerFitsBudget(t *testing.T) {
	text, _ := largestBodiesAnswer(t)
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// TestBodiesLargestAnswerHoldsVolcanismAndAtmosphere checks that the answer
// the budget test measures has both properties cycle 9 added to a row, on
// every row and at the length of every other name, so that the budget is
// measured with them.
func TestBodiesLargestAnswerHoldsVolcanismAndAtmosphere(t *testing.T) {
	_, rows := largestBodiesAnswer(t)
	for i, r := range rows {
		row, _ := r.(map[string]any)
		for _, key := range []string{"volcanism", "atmosphere"} {
			if v, _ := row[key].(string); len(v) != len(longName) {
				t.Errorf("row %d's %s is %q, want a name of %d characters", i, key, v, len(longName))
			}
		}
	}
}

// longName is longer than any name in the game. The largest-answer tests
// write every name at this length.
var longName = strings.Repeat("W", 60)

// largestBodiesAnswer returns the text and the rows of the largest answer
// find_bodies can give: the true maximum the domain's bounds allow. It has
// the most rows; the most materials and genera asked for, with the ring types,
// volcanism, atmospheres and the system's Powerplay state and controlling Power,
// so that every list and property is present, but no ring hotspot, since a ring
// lists more kinds in a search by ring type alone than one can ask for; an order
// by a word, so that every row shows what it was sorted by;
// and a note of the system's Powerplay state at its bound;
// every signal kind; every genus, as a row holds each genus at most once;
// the most rings a row keeps, each with the most kinds of hotspot it lists and
// a count of those left out; every share and gravity shown unrounded, at a float's
// widest; every other number at its widest; the longest Powerplay state; and
// names, a volcanism, an atmosphere, a controlling Power and a word sorted by
// longer than any in the game. It fails the test when the answer lacks any of these.
func largestBodiesAnswer(t *testing.T) (string, []any) {
	t.Helper()
	long := longName
	p := search.BodyPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
		Unmapped: []search.UnmappedNote{notesAtTheBound("SystemPowerStates", "system_power_state")},
	}
	// Two decimals would show 12.34, below the minimum asked for, so the
	// share is shown unrounded; likewise the gravity, at its limit.
	const share, least = 12.344678901234567, 12.3446
	const gravity = 1234.5678901234567

	var materials []any
	var shares []search.MaterialShare
	for i := range search.MaxMaterials {
		name := fmt.Sprintf("%s%d", long, i)
		materials = append(materials, map[string]any{"name": name, "min_percent": least})
		shares = append(shares, search.MaterialShare{Name: name, Percent: share})
	}
	var counts []search.HotspotCount
	for i := range search.MaxRingHotspots {
		counts = append(counts, search.HotspotCount{Mineral: fmt.Sprintf("%s%d", long, i), Count: 999999})
	}
	var signals []search.SignalCount
	for _, k := range search.AllBodySignals() {
		signals = append(signals, search.SignalCount{Kind: k, Count: 999999})
	}
	var rings []search.Ring
	for range search.MaxRings {
		rings = append(rings, search.Ring{Name: long, Type: search.RingMetalRich, Hotspots: counts, HotspotsOmitted: 999999})
	}
	var state search.PowerState
	for _, s := range search.AllPowerStates() {
		if len(s) > len(state) {
			state = s
		}
	}
	for i := range search.MaxLimit {
		p.Bodies = append(p.Bodies, search.Body{
			ID: math.MaxUint64, Name: long, SystemName: long, Type: long, Subtype: long,
			DistanceLY: 12345.67 + float64(i), ArrivalLS: 9999999, Landable: true, GravityG: gravity,
			Volcanism: long, Atmosphere: long,
			SystemPowerState: state, SystemControllingPower: long,
			Materials: shares, Signals: signals, Genera: search.AllGenera(), Rings: rings, RingsOmitted: 999999,
			UpdatedAt: fixedNow.Add(-99999 * time.Hour), SortValue: search.SortWord(long),
		})
	}
	cs, _ := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
	text, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{
		"reference_system": long, "materials": materials,
		"sort_by": "system_controlling_power", "sort_direction": "descending",
		"ring_types": strs(search.AllRingTypes()), "max_gravity_g": gravity, "limit": search.MaxLimit,
		"volcanism": []string{long}, "atmospheres": []string{long},
		"system_power_state": []string{string(state)}, "system_controlling_power": []string{long},
		"genera": strs(search.AllGenera()[:search.MaxGenera]),
	}))
	rows, _ := got["bodies"].([]any)
	if len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	row, _ := rows[0].(map[string]any)
	m, _ := row["materials"].([]any)
	if len(m) != search.MaxMaterials || m[0].(map[string]any)["percent"] != share {
		t.Fatalf("a row's materials are %v, want %d at %v", row["materials"], search.MaxMaterials, share)
	}
	if row["gravity_g"] != gravity {
		t.Fatalf("a row's gravity_g is %v, want %v", row["gravity_g"], gravity)
	}
	if s, _ := row["signals"].([]any); len(s) != len(search.AllBodySignals()) {
		t.Fatalf("a row has %d signals, want %d", len(s), len(search.AllBodySignals()))
	}
	if g, _ := row["genera"].([]any); len(g) != len(search.AllGenera()) {
		t.Fatalf("a row has %d genera, want %d", len(g), len(search.AllGenera()))
	}
	r, _ := row["rings"].([]any)
	if len(r) != search.MaxRings {
		t.Fatalf("a row has %d rings, want %d", len(r), search.MaxRings)
	}
	ring, _ := r[0].(map[string]any)
	if h, _ := ring["hotspots"].([]any); len(h) != search.MaxRingHotspots || ring["hotspots_omitted"] != 999999.0 {
		t.Fatalf("a ring has %d hotspots and hotspots_omitted %v, want %d and 999999", len(h), ring["hotspots_omitted"], search.MaxRingHotspots)
	}
	if row["sort_value"] != long {
		t.Fatalf("a row's sort_value is %v, want a long name", row["sort_value"])
	}
	if row["system_power_state"] != string(state) || row["system_controlling_power"] != long {
		t.Fatalf("a row's system_power_state, system_controlling_power are %v, %v; want %s and a long name",
			row["system_power_state"], row["system_controlling_power"], state)
	}
	return text, rows
}

// strs returns the values of a closed set as plain strings.
// repeated returns v, n times, as plain strings: one value of a closed set
// named again and again.
func repeated[T ~string](v T, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = string(v)
	}
	return out
}

func strs[T ~string](vs []T) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = string(v)
	}
	return out
}
