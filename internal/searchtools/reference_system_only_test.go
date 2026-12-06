package searchtools_test

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// referenceSystemOnlySentence is the one sentence every search tool's
// description says about reference_system_only.
const referenceSystemOnlySentence = "reference_system_only, when true, keeps the search inside the reference system itself, so every row has distance_ly 0."

// TestReferenceSystemOnlyArgument checks reference_system_only on each of
// the six tools: its schema is a boolean whose default is the domain's; it
// reaches the tool's query; the description holds the one shared sentence;
// and an empty answer to a search kept inside the reference system suggests
// letting it out, not raising the distance limit, which would change
// nothing.
func TestReferenceSystemOnlyArgument(t *testing.T) {
	sol := search.System{Name: "Sol"}
	cases := []struct {
		tool string
		args map[string]any // the least a call needs
		fake func() *fakeSearcher
		// domainDefault is the switch as Normalize leaves a query that does
		// not set it.
		domainDefault func(t *testing.T) bool
		// only is the switch in the one query the fake was given.
		only func(t *testing.T, f *fakeSearcher) bool
	}{
		{
			tool: findStations,
			args: map[string]any{"reference_system": "Sol"},
			fake: func() *fakeSearcher {
				return &fakeSearcher{page: search.StationPage{Reference: sol, Limit: search.DefaultLimit}}
			},
			domainDefault: stationDefault,
			only:          func(t *testing.T, f *fakeSearcher) bool { return f.lastQuery(t).ReferenceSystemOnly },
		},
		{
			tool: findCommodityMarkets,
			args: marketArgs(nil),
			fake: func() *fakeSearcher {
				return &fakeSearcher{page: search.StationPage{Reference: sol, Limit: search.DefaultLimit,
					Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: 1}}}
			},
			domainDefault: stationDefault,
			only:          func(t *testing.T, f *fakeSearcher) bool { return f.lastQuery(t).ReferenceSystemOnly },
		},
		{
			tool: findShipsAndModules,
			args: shipArgs(nil),
			fake: func() *fakeSearcher {
				return &fakeSearcher{page: search.StationPage{Reference: sol, Limit: search.DefaultLimit}}
			},
			domainDefault: stationDefault,
			only:          func(t *testing.T, f *fakeSearcher) bool { return f.lastQuery(t).ReferenceSystemOnly },
		},
		{
			tool: findBodies,
			args: map[string]any{"reference_system": "Sol"},
			fake: func() *fakeSearcher { return &fakeSearcher{bodyPage: emptyBodyPage()} },
			domainDefault: func(t *testing.T) bool {
				n, err := search.BodyQuery{ReferenceSystem: "Sol"}.Normalize()
				if err != nil {
					t.Fatalf("Normalize: %v", err)
				}
				return n.ReferenceSystemOnly
			},
			only: func(t *testing.T, f *fakeSearcher) bool { return f.lastBodyQuery(t).ReferenceSystemOnly },
		},
		{
			tool: findSystems,
			args: map[string]any{"reference_system": "Sol"},
			fake: func() *fakeSearcher { return &fakeSearcher{systemPage: emptySystemPage()} },
			domainDefault: func(t *testing.T) bool {
				n, err := search.SystemQuery{ReferenceSystem: "Sol"}.Normalize()
				if err != nil {
					t.Fatalf("Normalize: %v", err)
				}
				return n.ReferenceSystemOnly
			},
			only: func(t *testing.T, f *fakeSearcher) bool { return f.lastSystemQuery(t).ReferenceSystemOnly },
		},
		{
			tool: findStars,
			args: map[string]any{"reference_system": "Sol"},
			fake: func() *fakeSearcher { return &fakeSearcher{starPage: emptyStarPage()} },
			domainDefault: func(t *testing.T) bool {
				n, err := search.StarQuery{ReferenceSystem: "Sol"}.Normalize()
				if err != nil {
					t.Fatalf("Normalize: %v", err)
				}
				return n.ReferenceSystemOnly
			},
			only: func(t *testing.T, f *fakeSearcher) bool { return f.lastStarQuery(t).ReferenceSystemOnly },
		},
	}
	for _, c := range cases {
		t.Run(c.tool, func(t *testing.T) {
			// with returns the call's arguments with extra over them.
			with := func(extra map[string]any) map[string]any {
				args := map[string]any{}
				for k, v := range c.args {
					args[k] = v
				}
				for k, v := range extra {
					args[k] = v
				}
				return args
			}

			cs, _ := connect(t, c.fake(), fixedNow)
			tool := listedToolNamed(t, cs, c.tool)
			p := viewOf(t, tool.InputSchema).Properties["reference_system_only"]
			if want := c.domainDefault(t); p.Type != "boolean" || p.Default != want {
				t.Errorf("reference_system_only = %+v, want a boolean with the default %t", p, want)
			}

			if n := strings.Count(tool.Description, referenceSystemOnlySentence); n != 1 {
				t.Errorf("the description holds the shared sentence %d times, want once: %q", n, tool.Description)
			}

			for _, set := range []bool{true, false} {
				fake := c.fake()
				cs, _ := connect(t, fake, fixedNow)
				mcptest.Answer(t, callTool(t, cs, c.tool, with(map[string]any{"reference_system_only": set})))
				if got := c.only(t, fake); got != set {
					t.Errorf("with reference_system_only %t the query has ReferenceSystemOnly %t", set, got)
				}
			}

			// A distance limit is given too, to show the hint leaves it alone.
			_, got := mcptest.Answer(t, callTool(t, cs, c.tool, with(map[string]any{
				"reference_system_only": true, "max_distance_ly": 10,
			})))
			hint, _ := got["hint"].(string)
			if !strings.Contains(hint, "set reference_system_only to false") {
				t.Errorf("hint %q does not suggest turning reference_system_only off", hint)
			}
			if strings.Contains(hint, "max_distance_ly") {
				t.Errorf("hint %q mentions max_distance_ly, which cannot widen a search kept inside one system", hint)
			}
		})
	}
}

// stationDefault is reference_system_only as Normalize leaves a station
// query that does not set it.
func stationDefault(t *testing.T) bool {
	t.Helper()
	n, err := search.StationQuery{ReferenceSystem: "Sol"}.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	return n.ReferenceSystemOnly
}
