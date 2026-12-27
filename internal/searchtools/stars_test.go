package searchtools_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// findStars is the tool's name, as a client calls it.
const findStars = "find_stars"

// emptyStarPage is a page from Sol with no rows, which answers any call.
func emptyStarPage() search.StarPage {
	return search.StarPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}
}

func TestFindStarsBuildsQuery(t *testing.T) {
	cases := []struct {
		name  string
		args  map[string]any // over {"reference_system": "Sol"}
		check func(t *testing.T, q search.StarQuery)
	}{
		{"reference_system", nil, func(t *testing.T, q search.StarQuery) {
			if q.ReferenceSystem != "Sol" {
				t.Errorf("ReferenceSystem = %q, want Sol", q.ReferenceSystem)
			}
		}},
		{"max_distance_ly", map[string]any{"max_distance_ly": 42.5}, func(t *testing.T, q search.StarQuery) {
			if q.MaxDistanceLY != 42.5 {
				t.Errorf("MaxDistanceLY = %v, want 42.5", q.MaxDistanceLY)
			}
		}},
		{"kinds", map[string]any{"kinds": []string{"white_dwarf", "m", "black_hole"}}, func(t *testing.T, q search.StarQuery) {
			if want := []search.StarKind{search.StarWhiteDwarf, search.StarM, search.StarBlackHole}; !reflect.DeepEqual(q.Kinds, want) {
				t.Errorf("Kinds = %v, want %v", q.Kinds, want)
			}
		}},
		{"main_star_only", map[string]any{"main_star_only": true}, func(t *testing.T, q search.StarQuery) {
			if !q.MainStarOnly {
				t.Error("MainStarOnly = false, want true")
			}
		}},
		{"main_star_only_false", map[string]any{"main_star_only": false}, func(t *testing.T, q search.StarQuery) {
			if q.MainStarOnly {
				t.Error("MainStarOnly = true, want false")
			}
		}},
		{"max_arrival_ls", map[string]any{"max_arrival_ls": 1000.5}, func(t *testing.T, q search.StarQuery) {
			if q.MaxArrivalLS != 1000.5 {
				t.Errorf("MaxArrivalLS = %v, want 1000.5", q.MaxArrivalLS)
			}
		}},
		{"sort", map[string]any{"sort_by": "ring_hotspots", "sort_direction": "descending", "sort_name": " painite"}, func(t *testing.T, q search.StarQuery) {
			// The tool passes the caller's name on; the service resolves it.
			if want := (search.SortOrder[search.StarOrder]{By: search.StarOrderRingHotspots, Direction: search.SortDescending, Name: " painite"}); q.Sort != want {
				t.Errorf("Sort = %+v, want %+v", q.Sort, want)
			}
		}},
		{"sort_direction_alone", map[string]any{"sort_direction": "descending"}, func(t *testing.T, q search.StarQuery) {
			if want := (search.SortOrder[search.StarOrder]{Direction: search.SortDescending}); q.Sort != want {
				t.Errorf("Sort = %+v, want %+v", q.Sort, want)
			}
		}},
		{"limit", map[string]any{"limit": search.MaxLimit}, func(t *testing.T, q search.StarQuery) {
			if q.Limit != search.MaxLimit {
				t.Errorf("Limit = %d, want %d", q.Limit, search.MaxLimit)
			}
		}},
		{"page", map[string]any{"page": 3}, func(t *testing.T, q search.StarQuery) {
			if q.Page != 3 {
				t.Errorf("Page = %d, want 3", q.Page)
			}
		}},
		{"absent_values", nil, func(t *testing.T, q search.StarQuery) {
			// Absent values mean "no limit", "any" and "the default".
			// Whether the SDK filled a schema default in or not, the query
			// must normalise to the same as one that gives only the system.
			got, err := q.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			want, err := search.StarQuery{ReferenceSystem: "Sol"}.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("normalised query = %+v, want %+v", got, want)
			}
			if q.Kinds != nil || q.MainStarOnly || q.MaxArrivalLS != 0 || q.MaxDistanceLY != 0 {
				t.Errorf("query has a filter that was not asked for: %+v", q)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{starPage: emptyStarPage()}
			cs, _ := connect(t, fake, fixedNow)
			args := map[string]any{"reference_system": "Sol"}
			for k, v := range c.args {
				args[k] = v
			}
			mcptest.Answer(t, callTool(t, cs, findStars, args))
			c.check(t, fake.lastStarQuery(t))
		})
	}
}

// starsPage returns a four-row page of stars from Sol, as search.Service
// returns it: a scoopable main star, a white dwarf that is not a main star,
// a star of a subtype the source does not map, and a black hole. The names
// are the game's own, apart from the made-up third star.
func starsPage() search.StarPage {
	// A time zone other than UTC, to show updated_at is written in UTC.
	cet := time.FixedZone("CET", 3600)
	return search.StarPage{
		Reference: search.System{ID: 10477373803, Name: "Sol"},
		Stars: []search.Star{
			{
				ID: 10477373803, Name: "Sol", SystemName: "Sol",
				Kind: search.StarG, Subtype: "G (White-Yellow) Star", SpectralClass: "G2", LuminosityClass: "V",
				MainStar: true, DistanceLY: 0, ArrivalLS: 0,
				UpdatedAt: fixedNow.Add(-(49*time.Hour + 59*time.Minute)).In(cet),
			},
			{
				// Not the main star, far from the arrival point; a source
				// clock ahead of ours, within the skew, makes it 0 days old.
				ID: 1, Name: "LAWD 13 B", SystemName: "LAWD 13",
				Kind: search.StarWhiteDwarf, Subtype: "White Dwarf (DC) Star", SpectralClass: "DC0", LuminosityClass: "VII",
				DistanceLY: 69.51567, ArrivalLS: 5762.091641,
				UpdatedAt: fixedNow.Add(4 * time.Minute),
			},
			{
				// A subtype the source does not map, and no classes.
				ID: 2, Name: "Test Star", SystemName: "Test System",
				Subtype: "Exotic Star", DistanceLY: 70.004, ArrivalLS: 0.5,
				UpdatedAt: fixedNow.Add(-72 * time.Hour),
			},
			{
				ID: 3, Name: "Sagittarius A*", SystemName: "Sagittarius A*",
				Kind: search.StarBlackHole, Subtype: "Supermassive Black Hole", SpectralClass: "SMBH", LuminosityClass: "VII",
				MainStar: true, DistanceLY: 25899.98, ArrivalLS: 0,
				UpdatedAt: fixedNow.Add(-24 * time.Hour),
			},
		},
		Total: 31, Page: 1, Limit: 4,
	}
}

func TestFindStarsBuildsOutput(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{starPage: starsPage()}, fixedNow)
	_, got := mcptest.Answer(t, callTool(t, cs, findStars, map[string]any{"reference_system": "sol", "page": 1, "limit": 4}))
	want := map[string]any{
		"reference_system": "Sol",
		"stars": []any{
			map[string]any{
				"name": "Sol", "system": "Sol", "kind": "g", "subtype": "G (White-Yellow) Star",
				"spectral_class": "G2", "luminosity_class": "V", "main_star": true, "scoopable": true,
				"distance_ly": 0.0, "arrival_ls": 0.0, "updated_at": "3311-03-12T10:01:00Z", "age_days": 2.0,
			},
			map[string]any{
				// A kind Scoopable does not hold for: scoopable is false, and
				// present.
				"name": "LAWD 13 B", "system": "LAWD 13", "kind": "white_dwarf", "subtype": "White Dwarf (DC) Star",
				"spectral_class": "DC0", "luminosity_class": "VII", "main_star": false, "scoopable": false,
				"distance_ly": 69.52, "arrival_ls": 5762.0, "updated_at": "3311-03-14T12:04:00Z", "age_days": 0.0,
			},
			map[string]any{
				// An unknown kind: kind and scoopable are absent, and so are
				// the classes the source did not give.
				"name": "Test Star", "system": "Test System", "subtype": "Exotic Star", "main_star": false,
				"distance_ly": 70.0, "arrival_ls": 1.0, "updated_at": "3311-03-11T12:00:00Z", "age_days": 3.0,
			},
			map[string]any{
				"name": "Sagittarius A*", "system": "Sagittarius A*", "kind": "black_hole", "subtype": "Supermassive Black Hole",
				"spectral_class": "SMBH", "luminosity_class": "VII", "main_star": true, "scoopable": false,
				"distance_ly": 25899.98, "arrival_ls": 0.0, "updated_at": "3311-03-13T12:00:00Z", "age_days": 1.0,
			},
		},
		"total":           31.0,
		"total_is_capped": false,
		"page":            1.0,
		"next_page":       2.0,
		"data_source":     got["data_source"], // checked below
	}
	if !reflect.DeepEqual(got, want) {
		gb, _ := json.MarshalIndent(got, "", "  ")
		wb, _ := json.MarshalIndent(want, "", "  ")
		t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
	}
	if ds, _ := got["data_source"].(string); !strings.Contains(ds, "Spansh") || !strings.Contains(ds, "players") {
		t.Errorf("data_source = %q, want it to name Spansh and say the data is reported by players", ds)
	}
	if s := fmt.Sprint(got); strings.Contains(s, "10477373803") {
		t.Errorf("output carries an id: %v", got)
	}

	// scoopable is read from the kind through search, for every kind.
	t.Run("scoopable_follows_the_kind", func(t *testing.T) {
		for _, k := range search.AllStarKinds() {
			p := starsPage()
			p.Stars = p.Stars[:1]
			p.Stars[0].Kind = k
			cs, _ := connect(t, &fakeSearcher{starPage: p}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findStars, map[string]any{"reference_system": "Sol"}))
			row := got["stars"].([]any)[0].(map[string]any)
			if row["kind"] != string(k) || row["scoopable"] != k.Scoopable() {
				t.Errorf("kind %s gives kind %v and scoopable %v, want %s and %t", k, row["kind"], row["scoopable"], k, k.Scoopable())
			}
		}
	})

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
				p := starsPage()
				p.Stars = p.Stars[:c.rows]
				p.Total, p.TotalIsCapped, p.Page, p.Limit = c.total, c.capped, c.page, c.limit
				cs, _ := connect(t, &fakeSearcher{starPage: p}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findStars, map[string]any{"reference_system": "Sol", "page": c.page, "limit": c.limit}))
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

func TestFindStarsZeroResults(t *testing.T) {
	cases := []struct {
		name     string
		args     map[string]any
		page     search.StarPage
		wantHint []string // each must appear in the hint
		notHint  []string // none may appear in the hint
	}{
		{
			name: "narrow_search",
			args: map[string]any{
				"reference_system": "Sol", "max_distance_ly": 10, "max_arrival_ls": 100,
				"kinds": []string{"black_hole"}, "main_star_only": true,
			},
			page: emptyStarPage(),
			wantHint: []string{"No star matched", "Sol", "players have scanned",
				"max_distance_ly", "max_arrival_ls", "allow more kinds", "main_star_only"},
			notHint: []string{"station", "body", "system matched"},
		},
		{
			name:     "every_kind_allowed",
			args:     map[string]any{"reference_system": "Sol", "kinds": strs(search.AllStarKinds())},
			page:     emptyStarPage(),
			wantHint: []string{"No star matched", "no filter left to widen"},
			notHint:  []string{"kinds", "main_star_only"},
		},
		{
			// One kind named as often as the set has kinds is still one kind.
			name:     "repeated_kind_still_narrows",
			args:     map[string]any{"reference_system": "Sol", "kinds": repeated(search.StarNeutron, len(search.AllStarKinds()))},
			page:     emptyStarPage(),
			wantHint: []string{"allow more kinds"},
			notHint:  []string{"no filter left to widen", "main_star_only"},
		},
		{
			name:     "main_star_only",
			args:     map[string]any{"reference_system": "Sol", "main_star_only": true},
			page:     emptyStarPage(),
			wantHint: []string{"set main_star_only to false"},
			notHint:  []string{"kinds", "max_distance_ly", "max_arrival_ls"},
		},
		{
			name:     "main_star_only_false",
			args:     map[string]any{"reference_system": "Sol", "main_star_only": false},
			page:     emptyStarPage(),
			wantHint: []string{"no filter left to widen"},
			notHint:  []string{"main_star_only"},
		},
		{
			name:     "page_past_the_end",
			args:     map[string]any{"reference_system": "Sol", "page": 5},
			page:     search.StarPage{Reference: search.System{Name: "Sol"}, Total: 12, Page: 5, Limit: search.DefaultLimit},
			wantHint: []string{"Page 5 is past the end", "12 stars", "pages 0 to 1"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{starPage: c.page}, fixedNow)
			text, got := mcptest.Answer(t, callTool(t, cs, findStars, c.args)) // not an error, and it passed the output schema

			// A nil slice would encode as null and still pass the schema.
			if !strings.Contains(text, `"stars":[]`) {
				t.Errorf("result text has no empty stars list:\n%s", text)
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

// TestStarsErrorWording checks the wording of the errors that find_stars'
// calls can reach: a blank system name means the player's system, which a
// server may not be able to supply, only the source knows which systems
// exist, and a source can break its contract.
func TestStarsErrorWording(t *testing.T) {
	cases := []struct {
		name      string
		args      map[string]any
		err       error
		want      string
		wantLevel string
	}{
		{
			// A blank reference_system means the player's system, which
			// this server, given no way to read it, cannot supply.
			name: "blank_reference_system",
			args: map[string]any{"reference_system": "  ", "kinds": []string{"neutron_star"}},
			want: `No reference_system was named, and the server cannot supply the system the player is in: ` +
				`this server was started with no way to read the player's position. ` +
				`Ask the user which system to start from, and call again with it as reference_system.`,
			wantLevel: "INFO",
		},
		{
			name:      "unknown_system",
			args:      map[string]any{"reference_system": "Barnards Star"},
			err:       &search.UnknownSystemError{Field: "ReferenceSystem", Name: "Barnards Star", Candidates: []string{"Barnard's Star"}},
			want:      `No system is named exactly "Barnards Star". Spansh offered these names instead: "Barnard's Star". If one of them is the system the user meant, call again with it as reference_system; otherwise check the spelling with the user.`,
			wantLevel: "INFO",
		},
		{
			name: "source_contract",
			args: map[string]any{"reference_system": "Sol", "kinds": []string{"white_dwarf"}},
			err:  fmt.Errorf("searching: %w", &search.SourceContractError{Detail: `row 0 (star 1, "Achenar"): is of the kind "b", which the query did not ask for`}),
			want: "Spansh returned something that does not match the search, so nothing is shown. " +
				"Its search format may have changed. The details are in the server's log; tell the user, so they can check it.",
			wantLevel: "WARN",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			res := callTool(t, cs, findStars, c.args)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			if got := mcptest.OnlyText(t, res); got != c.want {
				t.Errorf("text = %q\nwant   %q", got, c.want)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != c.wantLevel {
				t.Errorf("log lines = %v, want one at level %s", recs, c.wantLevel)
			}
		})
	}

	// Every field name the domain gives a star query error has a property to
	// name, so no wording falls back to a Go name.
	for _, q := range []search.StarQuery{
		{ReferenceSystem: ""},
		{ReferenceSystem: "Sol", MaxDistanceLY: -1},
		{ReferenceSystem: "Sol", MaxDistanceLY: math.NaN()},
		{ReferenceSystem: "Sol", MaxArrivalLS: -1},
		{ReferenceSystem: "Sol", MaxArrivalLS: math.Inf(1)},
		{ReferenceSystem: "Sol", Kinds: []search.StarKind{"x"}},
		{ReferenceSystem: "Sol", SpectralClasses: []string{" "}},
		{ReferenceSystem: "Sol", LuminosityClasses: make([]string, search.MaxStarClasses+1)},
		{ReferenceSystem: "Sol", Sort: search.SortOrder[search.StarOrder]{By: "gravity_g"}},
		{ReferenceSystem: "Sol", Sort: search.SortOrder[search.StarOrder]{By: search.StarOrderAge, Direction: "x"}},
		{ReferenceSystem: "Sol", Limit: search.MaxLimit + 1},
		{ReferenceSystem: "Sol", Page: -1},
	} {
		_, err := q.Normalize()
		if err == nil {
			t.Errorf("Normalize accepted %+v", q)
			continue
		}
		cs, _ := connect(t, &fakeSearcher{err: err}, fixedNow)
		text := mcptest.OnlyText(t, callTool(t, cs, findStars, map[string]any{"reference_system": "Sol"}))
		field := err.(*search.InvalidQueryError).Field
		if !strings.HasPrefix(text, "The argument ") || strings.Contains(text, "argument "+field+" ") {
			t.Errorf("the wording of %v names the Go field: %s", err, text)
		}
	}
}

// testStarsSchemaComesFromDomain is TestSchemaComesFromDomain for find_stars.
func testStarsSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{starPage: emptyStarPage()}, fixedNow)
	schema := viewOf(t, listedToolNamed(t, cs, findStars).InputSchema)
	props := schema.Properties

	// reference_system is optional: left out, the search starts from the
	// player's system.
	if len(schema.Required) != 0 {
		t.Errorf("required = %v, want none", schema.Required)
	}
	if k := props["kinds"]; k.Items == nil || !reflect.DeepEqual(k.Items.Enum, anyStrings(search.AllStarKinds())) {
		t.Errorf("kinds items = %+v, want enum %v", k.Items, search.AllStarKinds())
	}
	// The default the schema shows is the one a zero query has, which
	// Normalize keeps.
	n, err := search.StarQuery{ReferenceSystem: "Sol"}.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if m := props["main_star_only"]; m.Type != "boolean" || m.Default != n.MainStarOnly {
		t.Errorf("main_star_only = %+v, want a boolean with the default %t", m, n.MainStarOnly)
	}
	if by := props["sort_by"]; by.Type != "string" || !reflect.DeepEqual(by.Enum, anyStrings(search.AllStarOrders())) || by.Default != nil {
		t.Errorf("sort_by = %+v, want a string of the enum %v with no default", by, search.AllStarOrders())
	}
	if n := props["sort_name"]; n.Type != "string" || n.Enum != nil || n.Default != nil {
		t.Errorf("sort_name = %+v, want a free string with no default", n)
	}
	if n := props["star_name"]; n.Type != "string" || n.Enum != nil || n.Default != nil {
		t.Errorf("star_name = %+v, want a free string with no default", n)
	}
	for _, name := range []string{"spectral_class", "luminosity_class"} {
		c := props[name]
		if c.Items == nil || c.Items.Type != "string" || c.Items.Enum != nil {
			t.Errorf("%s items = %+v, want free strings", name, c.Items)
		}
		if c.MaxItems == nil || *c.MaxItems != search.MaxStarClasses {
			t.Errorf("%s maxItems = %v, want %d", name, c.MaxItems, search.MaxStarClasses)
		}
	}
	for _, name := range []string{"max_distance_ly", "max_arrival_ls"} {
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
	wantProps := append(shared, "kinds", "main_star_only", "max_arrival_ls", "updated_after", "star_name", "spectral_class", "luminosity_class", "sort_by", "sort_name")
	if len(props) != len(wantProps) {
		t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
	}
	for _, name := range wantProps {
		if _, ok := props[name]; !ok {
			t.Errorf("input has no property %q", name)
		}
	}
}

// testStarsDescriptionRules is TestDescriptionRules for find_stars.
func testStarsDescriptionRules(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{starPage: emptyStarPage()}, fixedNow)
	d := listedToolNamed(t, cs, findStars).Description

	if len(d) >= 4000 {
		t.Errorf("description is %d characters, want under 4000", len(d))
	}
	if !strings.HasPrefix(d, "Finds Elite Dangerous stars") {
		t.Errorf("description does not start with what the tool finds: %q", d)
	}
	body, examples, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with example calls: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}

	// The scoopable kinds, as search lists them and in its order.
	scoopable := strs(search.ScoopableStarKinds())
	scoopList := strings.Join(scoopable[:len(scoopable)-1], ", ") + " or " + scoopable[len(scoopable)-1]
	for _, want := range []string{
		"a kind is a family of stars", "brown_dwarf", "white_dwarf", "neutron_star", // what a kind is, with examples
		// The scoopable kinds, from search, and the list ends where search's
		// does: no other kind is called scoopable.
		"scoop fuel from a star whose kind is " + scoopList + ", so asking for those kinds finds scoopable stars",
		"carbon holds MS-type and S-type stars as well as C, CJ and CN stars", "a row's subtype tells them apart",
		"main_star_only keeps only the star a ship arrives at", "tens of thousands of light seconds", // what main_star_only means and why
		"star_name finds one star by its name", "a star's exact class, as a row gives it", // the filters by name and class
		"find_stars has no filter on rings or ring hotspots, and no row shows them", "find_bodies filters on them", "include stars", // where rings are searched
		"sort_by can still order stars by their rings",                                                                    // what is left of them here
		"nearest first or by sort_by, such as the hottest by surface_temperature_k or the most massive by solar_masses: ", // the order
		"only stars that players have scanned", "no one has scanned",
		"several kinds mean a star of any of them",
		"reported by players", "updated_at", "age_days",
		"reference_system may be left out", "sent to spansh", // where a search starts
	} {
		if !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
			t.Errorf("description does not say %q", want)
		}
	}
	if old := "Rings and ring hotspots are not searched here"; strings.Contains(d, old) {
		t.Errorf("description still says %q, and sort_by orders by them: %q", old, d)
	}
	// Two examples, one call per line, each accepted by the tool: one for a
	// kind and one for scoopable main stars.
	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 2 {
		t.Fatalf("description has %d examples, want 2: %q", len(lines), examples)
	}
	var calls []map[string]any
	for i, line := range lines {
		var args map[string]any
		if err := json.Unmarshal([]byte(line), &args); err != nil {
			t.Fatalf("example %d is not a JSON object: %v: %q", i, err, line)
		}
		if _, ok := args["reference_system"]; !ok {
			t.Errorf("example %d names no reference_system: %q", i, line)
		}
		mcptest.Answer(t, callTool(t, cs, findStars, args))
		calls = append(calls, args)
	}
	if kinds, _ := calls[0]["kinds"].([]any); len(kinds) != 1 {
		t.Errorf("the first example asks for %v, want one kind", calls[0]["kinds"])
	}
	if !reflect.DeepEqual(calls[1]["kinds"], anyStrings(search.ScoopableStarKinds())) || calls[1]["main_star_only"] != true {
		t.Errorf("the second example asks for %v and main_star_only %v, want the scoopable kinds %v and true",
			calls[1]["kinds"], calls[1]["main_star_only"], search.ScoopableStarKinds())
	}
}

// TestFindStarsDescriptionJoinsScoopableKindsWithOr checks that the
// find_stars description offers the scoopable kinds as a choice, "o, b, a,
// f, g, k or m", and that the list is still the one package search gives.
func TestFindStarsDescriptionJoinsScoopableKindsWithOr(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{starPage: emptyStarPage()}, fixedNow)
	d := listedToolNamed(t, cs, findStars).Description

	kinds := strs(search.ScoopableStarKinds())
	if len(kinds) < 2 {
		t.Fatalf("search lists %d scoopable kinds; the test needs at least two to see the joining word", len(kinds))
	}
	head, last := strings.Join(kinds[:len(kinds)-1], ", "), kinds[len(kinds)-1]
	s := sentenceStarting(t, d, "A ship can scoop fuel")
	if want := "whose kind is " + head + " or " + last + ","; !strings.Contains(s, want) {
		t.Errorf("the sentence on scooping does not say %q: %q", want, s)
	}
	if old := "whose kind is " + head + " and " + last; strings.Contains(s, old) {
		t.Errorf("the sentence on scooping still joins the kinds with \"and\": %q", s)
	}
}

// testStarsLargestAnswerFitsBudget is TestLargestAnswerFitsBudget for
// find_stars. It builds the true maximum the domain's bounds allow: the most
// rows; in every row a known kind, so that scoopable is present, both
// classes and every name longer than any in the game, what the row was sorted by
// among them; and every number at its widest.
func testStarsLargestAnswerFitsBudget(t *testing.T) {
	long := strings.Repeat("W", 60)
	p := search.StarPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
	}
	for i := range search.MaxLimit {
		p.Stars = append(p.Stars, search.Star{
			ID: math.MaxUint64, Name: long, SystemName: long,
			Kind: search.StarHerbigAeBe, Subtype: long, SpectralClass: long, LuminosityClass: long,
			MainStar: true, DistanceLY: 12345.67 + float64(i), ArrivalLS: 99999999,
			UpdatedAt: fixedNow.Add(-99999 * time.Hour), SortValue: search.SortWord(long),
		})
	}
	cs, _ := connect(t, &fakeSearcher{starPage: p}, fixedNow)
	text, got := mcptest.Answer(t, callTool(t, cs, findStars, map[string]any{
		"reference_system": long, "kinds": strs(search.AllStarKinds()), "main_star_only": true,
		"max_arrival_ls": 99999999, "limit": search.MaxLimit,
		"sort_by": "system_controlling_power", "sort_direction": "descending",
	}))
	rows, _ := got["stars"].([]any)
	if len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	row, _ := rows[0].(map[string]any)
	for _, key := range []string{"kind", "scoopable", "spectral_class", "luminosity_class"} {
		if _, ok := row[key]; !ok {
			t.Fatalf("a row has no %s: %v", key, row)
		}
	}
	if row["sort_value"] != long {
		t.Fatalf("a row's sort_value is %v, want a long name", row["sort_value"])
	}
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}
