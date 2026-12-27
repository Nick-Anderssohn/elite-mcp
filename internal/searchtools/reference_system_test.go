package searchtools_test

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The sentences the descriptions say about where a search or a distance
// starts, written out as a model reads them.
const (
	playerSystemSentSentence = "The name of the player's current system is then sent to Spansh, as a named system's is."
	referenceSystemSentence  = "reference_system may be left out: the search then starts from the system the player is in, " +
		"read from the game's journal files on this PC, and the answer says so in reference_is_player_location, " +
		"with player_location_seen_at and player_location_age_seconds saying how old that position is. " +
		playerSystemSentSentence +
		" To ask for another page of such a search, name in reference_system the system the answer gives, " +
		"so that every page starts from the same system even when the player has moved."
	fromSystemSentence = "from_system may be left out: the distance is then measured from the system the player is in, " +
		"read from the game's journal files on this PC, and the answer says so in from_is_player_location, " +
		"with player_location_seen_at and player_location_age_seconds saying how old that position is. " +
		playerSystemSentSentence
)

// searchTools are the seven tools that search from a reference system.
var searchTools = []string{findStations, findCommodityMarkets, stationMarket, findShipsAndModules, findBodies, findSystems, findStars}

// allTools are the ten tools that start from a system: the seven searches,
// system_distance, system_factions and plan_route.
var allTools = append(append([]string{}, searchTools...), systemDistance, systemFactions, planRoute)

// TestReferenceSystemSentenceIsShared checks that each of the seven search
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
			if strings.Contains(d, fromSystemSentence) {
				t.Errorf("a search's description holds system_distance's sentence: %q", d)
			}
		})
	}
	t.Run(systemDistance, func(t *testing.T) {
		d := listedToolNamed(t, cs, systemDistance).Description
		if n := strings.Count(d, fromSystemSentence); n != 1 {
			t.Errorf("the description holds its sentence %d times, want once: %q", n, d)
		}
		if strings.Contains(d, referenceSystemSentence) {
			t.Errorf("system_distance's description holds the searches' sentence: %q", d)
		}
	})
	t.Run(systemFactions, func(t *testing.T) {
		// It starts from system, and says so in a sentence of its own.
		d := listedToolNamed(t, cs, systemFactions).Description
		if strings.Contains(d, referenceSystemSentence) || strings.Contains(d, fromSystemSentence) {
			t.Errorf("system_factions' description holds the sentence of another tool: %q", d)
		}
		if !strings.Contains(d, "system may be left out") {
			t.Errorf("system_factions' description does not say that system may be left out: %q", d)
		}
	})
}

// TestDescriptionsSayThePlayersSystemGoesToSpansh checks that each of the
// ten descriptions says, once, that the name of the player's current
// system is sent to Spansh when the starting system is left out, and that
// the starting property's own description says what leaving it out does.
func TestDescriptionsSayThePlayersSystemGoesToSpansh(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, name := range allTools {
		t.Run(name, func(t *testing.T) {
			tool := listedToolNamed(t, cs, name)
			if n := strings.Count(tool.Description, playerSystemSentSentence); n != 1 {
				t.Errorf("the description says %d times that the player's system is sent to Spansh, want once: %q", n, tool.Description)
			}
			d, ok := propertyDescription(t, tool, startProp(name))
			if !ok {
				t.Fatalf("%s has no description", startProp(name))
			}
			for _, want := range []string{"Left out", "the system the player is in", "sent to Spansh"} {
				if !strings.Contains(d, want) {
					t.Errorf("the description of %s lacks %q: %q", startProp(name), want, d)
				}
			}
		})
	}
}

// TestNoDescriptionAsksForASystemToBeNamed checks that no description, of
// a tool or of a property that names a system, says that a system must be
// named, sends the model elsewhere for the player's system, or says the
// server does not know where the player is.
func TestNoDescriptionAsksForASystemToBeNamed(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, name := range allTools {
		t.Run(name, func(t *testing.T) {
			tool := listedToolNamed(t, cs, name)
			texts := []string{tool.Description}
			for _, prop := range []string{"reference_system", "from_system", "to_system", "system"} {
				if d, ok := propertyDescription(t, tool, prop); ok {
					texts = append(texts, d)
				}
			}
			for _, text := range texts {
				lower := strings.ToLower(text)
				for _, unwanted := range []string{
					"must be named",
					"does not start from the player's position by itself",
					"needs its reference system named",
					"names its systems",
					"call commander_status",
					"or ask for it",
					"does not know where the player is",
					"does not yet know where the player is",
					"does not know where you are",
				} {
					if strings.Contains(lower, unwanted) {
						t.Errorf("a description says %q: %q", unwanted, text)
					}
				}
			}
		})
	}
}

// startProp is the property the named tool starts from.
func startProp(tool string) string {
	switch tool {
	case systemDistance, planRoute:
		return "from_system"
	case systemFactions:
		return "system"
	}
	return "reference_system"
}

// startField is the query field, by its Go name, that a domain error names
// the named tool's starting system by.
func startField(tool string) string {
	switch tool {
	case systemDistance, planRoute:
		return "From"
	case systemFactions:
		return "System"
	}
	return "ReferenceSystem"
}

// propertyDescription returns the description of tool's input property
// prop, and false when it has no such property.
func propertyDescription(t *testing.T, tool *mcp.Tool, prop string) (string, bool) {
	t.Helper()
	var schema struct {
		Properties map[string]struct {
			Description string `json:"description"`
		} `json:"properties"`
	}
	asJSONInto(t, tool.InputSchema, &schema)
	p, ok := schema.Properties[prop]
	return p.Description, ok
}
