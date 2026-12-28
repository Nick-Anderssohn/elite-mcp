package searchtools_test

import (
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestRingHotspots checks which hotspots a ring of find_bodies shows in a
// search by ring type alone, and what the texts say of them there and in a
// search by mineral.
func TestRingHotspots(t *testing.T) {
	// ringOf returns the one ring of the answer to a search by args for a body
	// whose ring is r.
	ringOf := func(t *testing.T, r search.Ring, args map[string]any) map[string]any {
		t.Helper()
		p := bodiesPage()
		p.Bodies = p.Bodies[:1]
		p.Bodies[0].Rings = []search.Ring{r}
		cs, _ := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
		all := map[string]any{"reference_system": "Sol"}
		maps.Copy(all, args)
		_, got := mcptest.Answer(t, callTool(t, cs, findBodies, all))
		rings, _ := got["bodies"].([]any)[0].(map[string]any)["rings"].([]any)
		if len(rings) != 1 {
			t.Fatalf("the row has %d rings, want 1", len(rings))
		}
		return rings[0].(map[string]any)
	}
	byType := map[string]any{"ring_types": []string{"icy"}}
	hotspot := func(mineral string, count float64) map[string]any {
		return map[string]any{"mineral": mineral, "count": count}
	}

	t.Run("by_type_alone", func(t *testing.T) {
		got := ringOf(t, search.Ring{Name: "A Ring", Type: search.RingIcy, HotspotsOmitted: 2, Hotspots: []search.HotspotCount{
			{Mineral: "Void Opal", Count: 6}, {Mineral: "Grandidierite", Count: 4}, {Mineral: "Bromellite", Count: 4}, {Mineral: "Low Temperature Diamonds", Count: 2},
		}}, byType)
		want := map[string]any{"name": "A Ring", "type": "icy", "hotspots_omitted": 2.0, "hotspots": []any{
			hotspot("Void Opal", 6), hotspot("Grandidierite", 4), hotspot("Bromellite", 4), hotspot("Low Temperature Diamonds", 2),
		}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ring = %v\nwant   %v", got, want)
		}
	})
	t.Run("none_left_out", func(t *testing.T) {
		got := ringOf(t, search.Ring{Name: "A Ring", Type: search.RingIcy, Hotspots: []search.HotspotCount{{Mineral: "Tritium", Count: 1}}}, byType)
		want := map[string]any{"name": "A Ring", "type": "icy", "hotspots": []any{hotspot("Tritium", 1)}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ring = %v\nwant   %v", got, want)
		}
	})
	t.Run("none_listed", func(t *testing.T) {
		got := ringOf(t, search.Ring{Name: "A Ring", Type: search.RingIcy}, byType)
		if want := (map[string]any{"name": "A Ring", "type": "icy"}); !reflect.DeepEqual(got, want) {
			t.Errorf("ring = %v\nwant   %v", got, want)
		}
	})

	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	tool := listedToolNamed(t, cs, findBodies)
	in, out := propertyTexts(t, tool), schemaTexts(t, tool.OutputSchema)
	for _, text := range []struct{ name, got, want string }{
		{"the_text_of_hotspots", out["bodies.rings.hotspots"],
			"With ring_hotspots: the ring's hotspots of the minerals asked for and of no other; " +
				"absent when Spansh lists none of those for the ring, which can have others. " +
				fmt.Sprintf("Without ring_hotspots: the ring's hotspots, at most %d kinds, the most numerous first; ", search.MaxRingHotspots) +
				"absent when Spansh lists none at all for the ring, which does not mean that the ring has none."},
		{"the_text_of_hotspots_omitted", out["bodies.rings.hotspots_omitted"],
			"How many more kinds of hotspot Spansh lists for the ring, left out to keep the answer short. Absent when none was left out. " +
				"Not given with ring_hotspots, when the ring can have kinds that hotspots does not list."},
		{"the_text_of_rings", out["bodies.rings"],
			"The body's rings that answer the search. Absent when neither ring types nor hotspots were asked for, whatever the search sorts by."},
		{"the_text_of_ring_types", in["ring_types"],
			"Types of ring; the body must have a ring of one of them. " +
				"Without ring_hotspots, each ring a row lists shows its hotspots, the most numerous kinds first."},
		// A row leaves out the kinds the server does not know.
		{"the_text_of_signals", out["bodies.signals"],
			"The body's surface signals of each kind the input's signals can name. " +
				"Absent when Spansh lists none of those kinds; it can still list others."},
	} {
		t.Run(text.name, func(t *testing.T) {
			if text.got != text.want {
				t.Errorf("text = %q\nwant   %q", text.got, text.want)
			}
		})
	}
	t.Run("no_text_takes_not_listed_for_none", func(t *testing.T) {
		for _, prop := range []string{"bodies.rings", "bodies.rings.hotspots", "bodies.rings.hotspots_omitted"} {
			for _, old := range []string{"Absent when it has none", "only the hotspots of the minerals asked for"} {
				if strings.Contains(out[prop], old) {
					t.Errorf("the text of %s still says %q: %q", prop, old, out[prop])
				}
			}
		}
	})
}
