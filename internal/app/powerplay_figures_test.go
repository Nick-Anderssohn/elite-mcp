package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// powerplayReading is the reading of the Powerplay figures both
// current_system_politics, of the journal's figures, and find_systems, of
// Spansh's, give: that Frontier documents none of them, and what community
// tools read each as.
var powerplayReading = []string{
	"Frontier documents none of them",
	"a fraction of the control points of the system's state",
	"the control points of the current cycle",
	"a fraction of what taking the system needs",
}

// TestPowerplayFiguresAreReadAlikeInBothTools checks that the two tools that
// show a system's Powerplay figures read them alike: every phrase of the
// reading is in the texts of each, its description or its schemas. The two
// packages do not import each other, so the one reading is held here.
func TestPowerplayFiguresAreReadAlikeInBothTools(t *testing.T) {
	cs, _ := connectWith(t, time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), mcptest.Newest)
	found := map[string]bool{}
	for _, tool := range listTools(t, cs) {
		if tool.Name != "current_system_politics" && tool.Name != "find_systems" {
			continue
		}
		found[tool.Name] = true
		in, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(tool.OutputSchema)
		if err != nil {
			t.Fatal(err)
		}
		texts := tool.Description + "\n" + string(in) + "\n" + string(out)
		for _, phrase := range powerplayReading {
			if !strings.Contains(texts, phrase) {
				t.Errorf("the texts of %s do not say %q", tool.Name, phrase)
			}
		}
	}
	for _, name := range []string{"current_system_politics", "find_systems"} {
		if !found[name] {
			t.Errorf("%s is not listed", name)
		}
	}
}
