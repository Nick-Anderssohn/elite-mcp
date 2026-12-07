package app

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestLooserNamesThroughTheServer checks, through the real server and the
// recorded answers of Spansh, the two looser readings of a typed name that
// app wires: FSD read as the words Frame Shift Drive, which app gives the
// search from gamedata, and a final s dropped. Scenario P2's call with the
// module named FSD, and scenario M3's call with the commodity named with an
// s too many, each give that scenario's golden answer, with the requests of
// that scenario and no other: the replay server fails the test on a body
// that differs from the set's golden one, and sameRequests counts them.
func TestLooserNamesThroughTheServer(t *testing.T) {
	for _, c := range []struct {
		name, scenario string
		args           func(map[string]any)
	}{
		{"fsd", "P2", func(a map[string]any) {
			a["modules"] = []any{map[string]any{"name": "FSD", "class": 5, "rating": "A"}}
		}},
		{"a_final_s", "M3", func(a map[string]any) { a["commodity"] = "Agronomic Treatments" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			sc := scenarioByID(t, c.scenario)
			args := maps.Clone(sc.Args)
			c.args(args)
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				cs, _, srv := askScenario(t, sc, p)
				_, got := mcptest.Answer(t, callTool(t, cs, sc.Tool, args))
				if err := sc.Check(got); err != nil {
					t.Errorf("the answer fails %s's check: %v", sc.ID, err)
				}
				sameAsGolden(t, scenarioGolden(sc.ID), got)
				sameRequests(t, srv, sc, p)
			})
		})
	}
}

// sameAsGolden checks that got, an answer, equals the golden file at path as
// JSON values. Unlike matchGolden it never writes the file: the golden
// answer is the scenario's own, which only TestScenarios rewrites.
func sameAsGolden(t *testing.T, path string, got any) {
	t.Helper()
	golden, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the golden file: %v", err)
	}
	var want, have any
	if err := json.Unmarshal(golden, &want); err != nil {
		t.Fatalf("golden file %s is not JSON: %v", path, err)
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("encoding the answer: %v", err)
	}
	if err := json.Unmarshal(b, &have); err != nil {
		t.Fatalf("the answer is not JSON: %v", err)
	}
	if !reflect.DeepEqual(have, want) {
		t.Errorf("the answer differs from %s.\n got:\n%s\nwant:\n%s", path, b, golden)
	}
}
