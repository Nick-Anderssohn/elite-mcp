package searchtools_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
)

// ageUnknownEnding is how the schema text of every age of a Spansh row ends.
const ageUnknownEnding = "lies more than five minutes in the future: the age is then unknown."

// toolsWithAges are the search tools whose rows give an age from Spansh.
var toolsWithAges = []string{
	findStations, findCommodityMarkets, stationMarket, findShipsAndModules,
	findBodies, findSystems, findStars, systemFactions,
}

// TestFutureTimesGiveNoAge holds, through the tools, that a row whose time
// lies more than searchtools.FutureSkew after now has no age but keeps its
// time, while a row within the skew shows an age of 0. station_market's case
// is TestStationMarketBuildsOutput/market_time.
func TestFutureTimesGiveNoAge(t *testing.T) {
	bad := fixedNow.Add(searchtools.FutureSkew + time.Second)
	near := fixedNow.Add(searchtools.FutureSkew)

	// check finds the row of the given name in rows and holds its age
	// property ageProp: absent with timeProp kept for bad, 0 for near.
	check := func(t *testing.T, rows []any, name, ageProp, timeProp string, wantAge any, at time.Time) {
		t.Helper()
		for _, r := range rows {
			row, _ := r.(map[string]any)
			if row["name"] != name {
				continue
			}
			v, ok := row[ageProp]
			if wantAge == nil && ok {
				t.Errorf("%s: %s = %v, want it absent", name, ageProp, v)
			}
			if wantAge != nil && (!ok || v != wantAge) {
				t.Errorf("%s: %s = %v (present %t), want %v", name, ageProp, v, ok, wantAge)
			}
			if want := at.Format(time.RFC3339); row[timeProp] != want {
				t.Errorf("%s: %s = %v, want %s kept", name, timeProp, row[timeProp], want)
			}
			return
		}
		t.Errorf("no row named %s in %v", name, rows)
	}

	t.Run("find_stations", func(t *testing.T) {
		station := func(name string, at time.Time) search.Station {
			return search.Station{Name: name, Class: search.ClassStation, SystemName: "Sol", LargestPad: search.PadLarge, UpdatedAt: at}
		}
		p := search.StationPage{
			Reference: search.System{Name: "Sol"}, Total: 2, Limit: search.DefaultLimit,
			Stations: []search.Station{station("Bad", bad), station("Near", near)},
		}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findStations, map[string]any{"reference_system": "Sol"}))
		rows, _ := got["stations"].([]any)
		check(t, rows, "Bad", "age_hours", "updated_at", nil, bad)
		check(t, rows, "Near", "age_hours", "updated_at", 0.0, near)
	})

	t.Run("find_systems", func(t *testing.T) {
		p := search.SystemPage{
			Reference: search.System{Name: "Sol"}, Total: 2, Limit: search.DefaultLimit,
			Systems: []search.SystemInfo{
				{ID: 1, Name: "Bad", UpdatedAt: bad},
				{ID: 2, Name: "Near", DistanceLY: 1, UpdatedAt: near},
			},
		}
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol"}))
		rows, _ := got["systems"].([]any)
		check(t, rows, "Bad", "age_hours", "updated_at", nil, bad)
		check(t, rows, "Near", "age_hours", "updated_at", 0.0, near)
	})

	t.Run("find_ships_and_modules", func(t *testing.T) {
		station := func(name string, at time.Time) search.Station {
			return search.Station{
				Name: name, Class: search.ClassStation, SystemName: "Sol", LargestPad: search.PadLarge, UpdatedAt: fixedNow,
				Ships:             []search.ShipOffer{{Name: "Python MkII"}},
				ShipyardUpdatedAt: at,
			}
		}
		p := search.StationPage{
			Reference: search.System{Name: "Sol"}, Total: 2, Limit: search.DefaultLimit,
			Stations: []search.Station{station("Bad", bad), station("Near", near)},
		}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findShipsAndModules, map[string]any{"reference_system": "Sol", "ships": []string{"Python Mk II"}}))
		rows, _ := got["stations"].([]any)
		check(t, rows, "Bad", "shipyard_age_days", "shipyard_updated_at", nil, bad)
		check(t, rows, "Near", "shipyard_age_days", "shipyard_updated_at", 0.0, near)
	})
}

// TestAgeTextsSayAFutureTimeHasNoAge holds every age of a Spansh row in the
// listed output schemas: its text ends with ageUnknownEnding, it is not
// required, and its tool's description holds searchtools.AgeUnknownSentence.
// The tools with such an age must be exactly toolsWithAges, so a new one is
// not missed. The answer's own max_age_days is no age but the limit the search
// ran with, and is left out by its name.
func TestAgeTextsSayAFutureTimeHasNoAge(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	var found []string
	for _, tool := range res.Tools {
		if tool.OutputSchema == nil {
			continue
		}
		ages := 0
		for path, text := range schemaTexts(t, tool.OutputSchema) {
			if !strings.HasSuffix(path, "age_hours") && !strings.HasSuffix(path, "age_days") {
				continue
			}
			if path == "max_age_days" {
				continue
			}
			ages++
			if !strings.HasSuffix(text, ageUnknownEnding) {
				t.Errorf("%s: the text of %s does not end with %q: %q", tool.Name, path, ageUnknownEnding, text)
			}
		}
		if ages == 0 {
			continue
		}
		found = append(found, tool.Name)
		if !strings.Contains(tool.Description, searchtools.AgeUnknownSentence) {
			t.Errorf("%s: the description lacks %q", tool.Name, searchtools.AgeUnknownSentence)
		}
		requiredAges(t, tool.Name, viewOf(t, tool.OutputSchema), "")
	}
	slices.Sort(found)
	want := slices.Clone(toolsWithAges)
	slices.Sort(want)
	if !slices.Equal(found, want) {
		t.Errorf("the tools with an age are %v, want %v", found, want)
	}
}

// requiredAges fails on any age property that s, or a schema within it,
// requires: an age is absent for a time too far in the future.
func requiredAges(t *testing.T, tool string, s schemaView, prefix string) {
	t.Helper()
	for _, name := range s.Required {
		if strings.HasSuffix(name, "age_hours") || strings.HasSuffix(name, "age_days") {
			t.Errorf("%s: %s%s is required, and it is absent for a time too far in the future", tool, prefix, name)
		}
	}
	for name, p := range s.Properties {
		requiredAges(t, tool, p, prefix+name+".")
		if p.Items != nil {
			requiredAges(t, tool, *p.Items, prefix+name+".")
		}
	}
}
