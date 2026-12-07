package statetools_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestStoredDescriptionsSayStationsAreReadBackFor checks that each stored
// tool says, in one sentence they share, that the server reads every journal
// file inside its look-back for the answer, and how a station none of them
// names is shown; and that the words this replaced are gone.
func TestStoredDescriptionsSayStationsAreReadBackFor(t *testing.T) {
	days := int(commander.LookBack / (24 * time.Hour))
	wants := []string{
		"the server reads every journal file inside its look-back",
		fmt.Sprintf("the last %d days", days), // the look-back, from commander
		"a station is named whenever one of those files names it",
		"does not depend on what was asked before",
		"a station none of them names is shown by its system alone, with a warning",
	}
	gone := []string{
		"a station is named only when the journal has named it",
		"named only when a journal line has named its market",
	}
	descriptions := map[string]string{}
	for tool, fake := range map[string]*fakeTracker{
		storedModules: {modules: storeroom()},
		storedShips:   {ships: storedShipsView()},
	} {
		t.Run(tool, func(t *testing.T) {
			cs, _ := connect(t, fake)
			d := strings.ToLower(listedTool(t, cs, tool).Description)
			descriptions[tool] = d
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("description does not say %q", want)
				}
			}
			for _, old := range gone {
				if strings.Contains(d, old) {
					t.Errorf("description still says %q", old)
				}
			}
		})
	}
	// One sentence, word for word the same in both.
	sentence := func(d string) string {
		i := strings.Index(d, "for this answer the server reads")
		if i < 0 {
			return ""
		}
		j := strings.Index(d[i:], ". ")
		if j < 0 {
			return d[i:]
		}
		return d[i : i+j+1]
	}
	if a, b := sentence(descriptions[storedModules]), sentence(descriptions[storedShips]); a == "" || a != b {
		t.Errorf("the two descriptions do not share the sentence:\n%q\n%q", a, b)
	}
}
