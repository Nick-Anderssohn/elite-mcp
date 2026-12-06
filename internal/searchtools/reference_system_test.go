package searchtools_test

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
)

// The sentences the descriptions say about where a search or a distance
// starts, written out as a model reads them.
const (
	referenceSystemSentence = "A reference system must be named: a search does not start from the player's position by itself. " +
		"When the user has not named one, call commander_status for the system the player is in, or ask for it."
	bothSystemsSentence = "Both systems must be named: a distance does not start from the player's position by itself. " +
		"When the user has not named one, call commander_status for the system the player is in, or ask for it."
)

// searchTools are the six tools that search from a reference system.
var searchTools = []string{findStations, findCommodityMarkets, findShipsAndModules, findBodies, findSystems, findStars}

// TestReferenceSystemSentenceIsShared checks that each of the six search
// descriptions holds the one sentence about the reference system, once, and
// that system_distance holds its own sentence instead.
func TestReferenceSystemSentenceIsShared(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, name := range searchTools {
		t.Run(name, func(t *testing.T) {
			d := listedToolNamed(t, cs, name).Description
			if n := strings.Count(d, referenceSystemSentence); n != 1 {
				t.Errorf("the description holds the shared sentence %d times, want once: %q", n, d)
			}
			if strings.Contains(d, bothSystemsSentence) {
				t.Errorf("a search's description holds system_distance's sentence: %q", d)
			}
		})
	}
	t.Run(systemDistance, func(t *testing.T) {
		d := listedToolNamed(t, cs, systemDistance).Description
		if n := strings.Count(d, bothSystemsSentence); n != 1 {
			t.Errorf("the description holds its sentence %d times, want once: %q", n, d)
		}
		if strings.Contains(d, referenceSystemSentence) {
			t.Errorf("system_distance's description holds the searches' sentence: %q", d)
		}
	})
}

// TestNoDescriptionSaysThePlayerIsUnknown checks that no description says
// the server does not know where the player is, which stopped being true
// when the state tools arrived, and that each names the tool that gives the
// player's system.
func TestNoDescriptionSaysThePlayerIsUnknown(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, name := range append(append([]string{}, searchTools...), systemDistance) {
		t.Run(name, func(t *testing.T) {
			d := strings.ToLower(listedToolNamed(t, cs, name).Description)
			for _, unwanted := range []string{
				"does not know where the player is",
				"does not yet know where the player is",
				"does not know where you are",
			} {
				if strings.Contains(d, unwanted) {
					t.Errorf("the description says %q: %q", unwanted, d)
				}
			}
			if !strings.Contains(d, searchtools.PlayerSystemTool) {
				t.Errorf("the description does not name %s: %q", searchtools.PlayerSystemTool, d)
			}
		})
	}
}
