package statetools_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// keepLimitSentence is what the text of page says after its first words, in
// each of the state tools that page.
const keepLimitSentence = "Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."

// TestEveryPagingToolSaysToKeepTheLimit checks that the text of page of
// plotted_route, stored_ships, stored_modules, current_system_signals,
// trade_log, current_market, exobiology_log and faction_reputation says to
// keep limit the same from page to page, once, after its own first words, and
// that no other tool has both limit and page.
func TestEveryPagingToolSaysToKeepTheLimit(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	paging := map[string]string{
		plottedRoute:         "Which page of stops, from 0. ",
		"stored_ships":       "Which page of ships, from 0. ",
		"stored_modules":     "Which page of modules, from 0. ",
		currentSystemSignals: "Which page of signals, from 0. ",
		tradeLog:             "Which page of trades, from 0. ",
		currentMarket:        "Which page of commodities, from 0. ",
		exobiologyLog:        "Which page of bodies, from 0. ",
		factionReputation:    "Which page of factions, from 0. ",
	}
	for name, first := range paging {
		t.Run(name, func(t *testing.T) {
			d, ok := pageText(t, listedTool(t, cs, name))
			if !ok {
				t.Fatal("the tool has no page argument")
			}
			if !strings.HasPrefix(d, first) {
				t.Errorf("the text of page lost its first words: %q", d)
			}
			if n := strings.Count(d, keepLimitSentence); n != 1 {
				t.Errorf("the text of page holds the sentence %d times, want once: %q", n, d)
			}
			if !strings.HasSuffix(d, keepLimitSentence) {
				t.Errorf("the text of page does not end with the sentence: %q", d)
			}
		})
	}
	t.Run("no_other_tool_pages", func(t *testing.T) {
		res, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatalf("ListTools: %v", err)
		}
		var names []string
		for name := range paging {
			names = append(names, name)
		}
		for _, tool := range res.Tools {
			props := viewOf(t, tool.InputSchema).Properties
			_, hasLimit := props["limit"]
			_, hasPage := props["page"]
			if (hasLimit && hasPage) != slices.Contains(names, tool.Name) {
				t.Errorf("%s has limit %t and page %t; the paging tools alone have both", tool.Name, hasLimit, hasPage)
			}
		}
	})
}

// pageText returns the text of the page argument of tool, and false when it
// has none.
func pageText(t *testing.T, tool *mcp.Tool) (string, bool) {
	t.Helper()
	b, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	var schema struct {
		Properties map[string]struct {
			Description string `json:"description"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	p, ok := schema.Properties["page"]
	return p.Description, ok
}
