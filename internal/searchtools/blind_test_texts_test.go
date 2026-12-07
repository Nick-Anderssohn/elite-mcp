package searchtools_test

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// finalSWords are the words every text of a search tool says how a typed
// name is matched against a list of Spansh's in: search.Service ignores case,
// spaces and punctuation, and then a final s on a word.
const finalSWords = "ignoring case, spaces and punctuation, and a final s on a word"

// finalSDescriptions are the four tools whose descriptions say how a name is
// matched against a list of Spansh's.
var finalSDescriptions = []string{findCommodityMarkets, findShipsAndModules, findBodies, findSystems}

// matchedNameProps are the properties, as propertyTexts names them, whose
// text says how a name is matched against a list of Spansh's, by tool.
// station_name is not among them: a station's name is matched otherwise.
var matchedNameProps = map[string][]string{
	findCommodityMarkets: {"commodity"},
	findShipsAndModules:  {"modules.name", "ships"},
	findBodies:           {"atmospheres", "materials.name", "ring_hotspots.mineral", "subtypes", "volcanism"},
	findSystems:          {"controlling_power", "faction_states"},
}

// TestSearchTextsSayAFinalSIsIgnored checks that every text of a search tool
// that says how a name is matched against a list of Spansh's says, in the
// same words, that a final s on a word is ignored: the four descriptions and
// every property text. station_name keeps its own words, since a station's
// name is never read so.
func TestSearchTextsSayAFinalSIsIgnored(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)

	t.Run("descriptions", func(t *testing.T) {
		for _, name := range allTools {
			d := listedToolNamed(t, cs, name).Description
			n := strings.Count(d, finalSWords)
			switch {
			case slices.Contains(finalSDescriptions, name) && n != 1:
				t.Errorf("the description of %s holds the words %d times, want once: %q", name, n, d)
			case !slices.Contains(finalSDescriptions, name) && strings.Contains(d, "a final s"):
				t.Errorf("the description of %s says a final s is ignored, and it matches no name against a list: %q", name, d)
			}
			// No description says a name is matched with today's words alone.
			if strings.Count(d, "ignoring case, spaces and punctuation") != n {
				t.Errorf("the description of %s says how a name is matched without a final s: %q", name, d)
			}
		}
	})

	t.Run("schema_texts", func(t *testing.T) {
		for _, name := range allTools {
			texts := propertyTexts(t, listedToolNamed(t, cs, name))
			var found []string
			for prop, text := range texts {
				if !strings.Contains(text, "matched against") || prop == "station_name" {
					continue
				}
				found = append(found, prop)
				if !strings.Contains(text, finalSWords) {
					t.Errorf("the text of %s's %s does not say %q: %q", name, prop, finalSWords, text)
				}
			}
			sort.Strings(found)
			if want := matchedNameProps[name]; !slices.Equal(found, want) {
				t.Errorf("%s's texts that say how a name is matched are %q, want %q", name, found, want)
			}
		}
	})

	t.Run("station_name", func(t *testing.T) {
		d, ok := propertyDescription(t, listedToolNamed(t, cs, findStations), "station_name")
		if !ok {
			t.Fatal("find_stations has no station_name")
		}
		if !strings.Contains(d, "ignoring case;") {
			t.Errorf("the text of station_name no longer says it is matched ignoring case: %q", d)
		}
		for _, unwanted := range []string{"final s", "spaces and punctuation"} {
			if strings.Contains(d, unwanted) {
				t.Errorf("the text of station_name says %q; a station's name is not read so: %q", unwanted, d)
			}
		}
	})
}

// TestShipsAndModulesTextsNameTheOverchargeDrive checks what the texts of
// find_ships_and_modules say of the models of frame shift drive: Spansh's
// names of the two with supercruise overcharge, that a search for one model
// never finds another, and how FSD is read; that they never speak of two
// drives, since Spansh lists three; and that the example call is unchanged.
func TestShipsAndModulesTextsNameTheOverchargeDrive(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: modulePage()}, fixedNow)
	tool := listedToolNamed(t, cs, findShipsAndModules)
	body, example, ok := strings.Cut(tool.Description, "\nExample: ")
	if !ok {
		t.Fatalf("the description has no example: %q", tool.Description)
	}
	for _, want := range []string{
		`"Frame Shift Drive (SCO)" is the one with supercruise overcharge`,
		`"Mk II Supercharge Optimised Frame Shift Drive (SCO)" is a third model`,
		"A search for one model never finds another, so search once for each model the user may mean.",
		"FSD is read as Frame Shift Drive, so FSD is the plain drive and FSD (SCO) the one with supercruise overcharge.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the description does not say %q: %q", want, body)
		}
	}
	for _, unwanted := range []string{"two drives", "other drive", "two models"} {
		if strings.Contains(strings.ToLower(body), unwanted) {
			t.Errorf("the description says %q, and Spansh lists three models: %q", unwanted, body)
		}
	}
	name := propertyTexts(t, tool)["modules.name"]
	if !strings.Contains(name, "FSD is read as Frame Shift Drive.") {
		t.Errorf("the text of a module's name does not say how FSD is read: %q", name)
	}
	if want := `{"reference_system": "Deciat", "modules": [{"name": "Frame Shift Drive", "class": 5, "rating": "A"}]}`; example != want {
		t.Errorf("the example is %q, want it unchanged, %q", example, want)
	}
}

// TestTextsOfTheBlindTest checks the sentences the blind test of the tool
// descriptions added to the search tools. TestControllingPowerAloneAsksForNoPowerState
// and TestStationRowsNameNoFaction hold the tools to them.
func TestTextsOfTheBlindTest(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, c := range []struct{ name, tool, want string }{
		{"find_systems_control", findSystems,
			"controlling_power alone finds the systems a Power controls in any Powerplay state; power_state narrows them."},
		{"find_stations_owner", findStations, "No row names the faction that owns a station."},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := listedToolNamed(t, cs, c.tool).Description
			body, _, _ := strings.Cut(d, "\nExample: ")
			if n := strings.Count(body, c.want); n != 1 {
				t.Errorf("the description says %q %d times, want once: %q", c.want, n, d)
			}
		})
	}
}

// TestControllingPowerAloneAsksForNoPowerState checks that a find_systems
// call with controlling_power and no power_state asks the search for the
// Power's systems and for no Powerplay state, before and after the query is
// normalised, so that the search finds them in any state.
func TestControllingPowerAloneAsksForNoPowerState(t *testing.T) {
	fake := &fakeSearcher{systemPage: emptySystemPage()}
	cs, _ := connect(t, fake, fixedNow)
	mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
		"reference_system": "Sol", "controlling_power": []string{"Jerome Archer"},
	}))
	q := fake.lastSystemQuery(t)
	if !slices.Equal(q.ControllingPowers, []string{"Jerome Archer"}) {
		t.Errorf("ControllingPowers = %q, want the Power asked for", q.ControllingPowers)
	}
	if len(q.PowerStates) != 0 {
		t.Errorf("PowerStates = %q, want none", q.PowerStates)
	}
	n, err := q.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if len(n.PowerStates) != 0 {
		t.Errorf("the normalised query has PowerStates %q, want none", n.PowerStates)
	}
}

// TestStationRowsNameNoFaction checks that no property of a find_stations
// row is named for a faction or an owner, as its description says.
func TestStationRowsNameNoFaction(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	var schema struct {
		Properties map[string]struct {
			Items struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"items"`
		} `json:"properties"`
	}
	asJSONInto(t, listedToolNamed(t, cs, findStations).OutputSchema, &schema)
	row := schema.Properties["stations"].Items.Properties
	if len(row) == 0 {
		t.Fatal("the output schema of find_stations has no row properties")
	}
	for prop := range row {
		for _, unwanted := range []string{"faction", "owner", "controlling"} {
			if strings.Contains(prop, unwanted) {
				t.Errorf("a row of find_stations has the property %q", prop)
			}
		}
	}
}

// propertyTexts returns the description of every input property of tool,
// those of a list's items and of an object's properties among them, keyed
// by its path: a list's item property is named after the list, a dot and
// the property, as modules.name. A property with no description is left
// out.
func propertyTexts(t *testing.T, tool *mcp.Tool) map[string]string {
	t.Helper()
	var schema map[string]any
	asJSONInto(t, tool.InputSchema, &schema)
	out := map[string]string{}
	var walk func(prefix string, s map[string]any)
	walk = func(prefix string, s map[string]any) {
		props, _ := s["properties"].(map[string]any)
		for name, p := range props {
			ps, _ := p.(map[string]any)
			path := prefix + name
			if d, _ := ps["description"].(string); d != "" {
				out[path] = d
			}
			walk(path+".", ps)
			if items, ok := ps["items"].(map[string]any); ok {
				walk(path+".", items)
			}
		}
	}
	walk("", schema)
	return out
}
