package app

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestSynthesisThroughTheReader checks, end to end through the real reader
// and on both protocol paths, what a Synthesis line does to the counts the
// synthesis tool reads: after a login with its list of materials and one
// Synthesis line, each ingredient of the basic FSD Injection recipe is held
// at the list's count less what the line spent, changes_since_list is 1, and
// materials gives the same counts for the same materials. Every count is
// made up.
func TestSynthesisThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	askedAt := sec(600)

	m := func(symbol string, count int) journaltest.Material {
		return journaltest.Material{Name: symbol, Count: count}
	}
	listed := map[string]int{"Carbon": 21, "Vanadium": 13, "Germanium": 9}
	spent := map[string]int{"Carbon": 1, "Vanadium": 1, "Germanium": 1}
	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1),
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: sec(1)}.Line(),
		journaltest.Materials{
			At:           sec(1),
			Raw:          []journaltest.Material{m("carbon", listed["Carbon"]), m("vanadium", listed["Vanadium"]), m("germanium", listed["Germanium"])},
			Manufactured: []journaltest.Material{},
			Encoded:      []journaltest.Material{},
		}.Line(),
		journaltest.LoadGame{At: sec(1)}.Line(),
		journaltest.Location{At: sec(5), Docked: true}.Line(),
		journaltest.Missions{At: sec(10)}.Line(),
		journaltest.Synthesis{At: sec(60), Materials: []journaltest.Material{
			m("carbon", spent["Carbon"]), m("vanadium", spent["Vanadium"]), m("germanium", spent["Germanium"]),
		}}.Line(),
	)

	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs, _ := connectToJournals(t, f.Dir(), askedAt, p)

		text, got := mcptest.Answer(t, callTool(t, cs, "synthesis", map[string]any{"kinds": []string{"FSD Injection"}}))
		if n, _ := got["changes_since_list"].(float64); n != 1 {
			t.Errorf("changes_since_list is %v, want 1: %s", got["changes_since_list"], text)
		}
		recipes, _ := got["recipes"].([]any)
		if len(recipes) == 0 {
			t.Fatalf("the answer lists no recipe: %s", text)
		}
		basic, _ := recipes[0].(map[string]any)
		if basic["grade"] != "basic" {
			t.Fatalf("the first recipe is %v, want the basic one: %s", basic["grade"], text)
		}
		held := map[string]float64{}
		ingredients, _ := basic["ingredients"].([]any)
		for _, v := range ingredients {
			in, _ := v.(map[string]any)
			name, _ := in["name"].(string)
			h, ok := in["held"].(float64)
			if !ok {
				t.Errorf("the ingredient %s has no held count: %s", name, text)
				continue
			}
			held[name] = h
		}
		for name, n := range listed {
			if want := float64(n - spent[name]); held[name] != want {
				t.Errorf("synthesis holds %v %s, want the list's %d less the %d spent", held[name], name, n, spent[name])
			}
		}

		mText, mGot := mcptest.Answer(t, callTool(t, cs, "materials", map[string]any{"names": []string{"Carbon", "Vanadium", "Germanium"}}))
		rows, _ := mGot["materials"].([]any)
		if len(rows) != len(listed) {
			t.Fatalf("materials lists %d rows, want %d: %s", len(rows), len(listed), mText)
		}
		for _, v := range rows {
			row, _ := v.(map[string]any)
			name, _ := row["name"].(string)
			if count, _ := row["count"].(float64); count != held[name] {
				t.Errorf("materials gives %v %s, synthesis %v: %s", count, name, held[name], mText)
			}
		}
	})
}
