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

// matchedWords are the words every text of a search tool says how a typed
// name is matched against a list of Spansh's in: search.Service finds a name
// only as typed, ignoring case, spaces and punctuation.
const matchedWords = "ignoring case, spaces and punctuation"

// refusalWords are the words the four descriptions that say how a name is
// matched say a name the list lacks gets, taken in each from one value.
const refusalWords = "a name its list lacks is refused, and the refusal gives the names to choose from, " +
	"so when unsure of a name, give the likeliest one"

// matchedDescriptions are the four tools whose descriptions say how a name is
// matched against a list of Spansh's.
var matchedDescriptions = []string{findCommodityMarkets, findShipsAndModules, findBodies, findSystems}

// matchedNameProps are the properties, as propertyTexts names them, whose
// text says how a name is matched against a list of Spansh's, by tool.
// station_name and the arguments that name a minor faction are not among
// them: a station's or a faction's name is matched otherwise (see
// ownMatchProps).
var matchedNameProps = map[string][]string{
	findCommodityMarkets: {"commodity", "prohibited_commodity", "sort_name"},
	findStations:         {"prohibited_commodity", "sort_name"},
	findShipsAndModules:  {"modules.name", "prohibited_commodity", "ships", "sort_name"},
	findBodies:           {"atmospheres", "materials.name", "ring_hotspots.mineral", "sort_name", "subtypes", "system_controlling_power", "volcanism"},
	findStars:            {"luminosity_class", "sort_name", "spectral_class"},
	findSystems:          {"controlling_power", "faction_states", "powers", "role_power"},
}

// ownMatchProps are the input properties whose text says how a name is
// matched without the words of a list: a station's name, a body's, a star's
// among them, and a minor faction's, which are matched against the names a lookup offers, ignoring
// case. TestStationNameTextSaysEverySpelling, TestSharedStationFilterTexts,
// TestRowFilterTexts and TestFactionNameTexts hold their words.
var ownMatchProps = []string{"station_name", "body_name", "star_name", "factions_present", "controlling_faction", "factions_absent"}

// TestSearchTextsSayHowANameIsRead checks that every text of a search tool
// that says how a name is matched against a list of Spansh's says, in the
// same words, that it is matched ignoring case, spaces and punctuation, and
// nothing of a final s; that the four descriptions say, in the same words,
// that a name the list lacks is refused with the names to choose from, and
// promise no whole list; and that station_name keeps its own words, since a
// station's name is matched otherwise, as a minor faction's is.
func TestSearchTextsSayHowANameIsRead(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)

	t.Run("descriptions", func(t *testing.T) {
		for _, name := range allTools {
			d := listedToolNamed(t, cs, name).Description
			n := strings.Count(d, matchedWords)
			switch {
			case slices.Contains(matchedDescriptions, name) && n != 1:
				t.Errorf("the description of %s holds the words %q %d times, want once: %q", name, matchedWords, n, d)
			case !slices.Contains(matchedDescriptions, name) && n != 0:
				t.Errorf("the description of %s says how a name is matched, and it matches no name against a list: %q", name, d)
			}
			if strings.Contains(d, "final s") {
				t.Errorf("the description of %s speaks of a final s, which finds no name: %q", name, d)
			}
		}
	})

	t.Run("a_refusal", func(t *testing.T) {
		// The value says the three things of a refusal, and no more.
		for _, want := range []string{"is refused", "the names to choose from", "unsure of a name, give the likeliest one"} {
			if !strings.Contains(refusalWords, want) {
				t.Errorf("the words on a refusal do not say %q: %q", want, refusalWords)
			}
		}
		for _, name := range allTools {
			d := listedToolNamed(t, cs, name).Description
			n := strings.Count(d, refusalWords)
			switch {
			case slices.Contains(matchedDescriptions, name) && n != 1:
				t.Errorf("the description of %s holds the words on a refusal %d times, want once: %q", name, n, d)
			case !slices.Contains(matchedDescriptions, name) && n != 0:
				t.Errorf("the description of %s holds the words on a refusal, and it matches no name against a list: %q", name, d)
			}
			// A long list is not always given whole, so no description
			// promises it, and none keeps the words it had before.
			lower := strings.ToLower(d)
			for _, unwanted := range []string{"every name", "whole list", "all the names", "all names", "gets the closest names back"} {
				if strings.Contains(lower, unwanted) {
					t.Errorf("the description of %s says %q: %q", name, unwanted, d)
				}
			}
		}
	})

	t.Run("schema_texts", func(t *testing.T) {
		for _, name := range allTools {
			texts := propertyTexts(t, listedToolNamed(t, cs, name))
			var found []string
			for prop, text := range texts {
				if strings.Contains(text, "final s") {
					t.Errorf("the text of %s's %s speaks of a final s, which finds no name: %q", name, prop, text)
				}
				if !strings.Contains(text, "matched against") || slices.Contains(ownMatchProps, prop) {
					continue
				}
				found = append(found, prop)
				if !strings.Contains(text, matchedWords) {
					t.Errorf("the text of %s's %s does not say %q: %q", name, prop, matchedWords, text)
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
		if d != stationNameText {
			t.Errorf("the text of station_name is %q, want its words kept, %q", d, stationNameText)
		}
	})
}

// TestShipsAndModulesTextsNameTheOverchargeDrive checks what the texts of
// find_ships_and_modules say of the models of frame shift drive: Spansh's
// names of the two with supercruise overcharge, that a search for one model
// never finds another, and that a module is named by Spansh's name in full,
// an abbreviation such as FSD being refused; that neither the description
// nor the text of a module's name says in any words that FSD is read as a
// name; that they never speak of two drives, since Spansh lists three; and
// that the example call is unchanged.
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
		"Name a module by Spansh's name in full: an abbreviation such as FSD is refused with the names to choose from.",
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
	if !strings.Contains(name, "an abbreviation such as FSD is refused.") {
		t.Errorf("the text of a module's name does not say an abbreviation is refused: %q", name)
	}
	// FSD is refused, so no text reads it as a name, in any words.
	for what, text := range map[string]string{"the description": body, "the text of a module's name": name} {
		lower := strings.ToLower(text)
		for _, unwanted := range []string{"fsd is read", "read as frame shift drive", "fsd is the plain", "fsd (sco)", "fsd means", "fsd finds", "stands for"} {
			if strings.Contains(lower, unwanted) {
				t.Errorf("%s says %q, and FSD is refused: %q", what, unwanted, text)
			}
		}
		if n := strings.Count(text, "FSD"); n != 1 {
			t.Errorf("%s names FSD %d times, want once, as the abbreviation refused: %q", what, n, text)
		}
	}
	if want := `{"reference_system": "Deciat", "modules": [{"name": "Frame Shift Drive", "class": 5, "rating": "A"}]}`; example != want {
		t.Errorf("the example is %q, want it unchanged, %q", example, want)
	}
}

// TestTextsOfTheBlindTest checks the sentences the blind test of the tool
// descriptions added to the search tools. TestControllingPowerAloneAsksForNoPowerState
// holds the tool to it. The sentence that no row of find_stations names the
// faction that owns a station is gone: a row now names what controls it,
// which TestStationRowsNameWhatControls holds.
func TestTextsOfTheBlindTest(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, c := range []struct{ name, tool, want string }{
		{"find_systems_control", findSystems,
			"controlling_power alone finds the systems a Power controls in any Powerplay state; power_state narrows them."},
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

// TestStationRowsNameWhatControls checks that a find_stations row has one
// property named for what controls the station, controlling_faction, and no
// other named for a faction or an owner; that its text says what the
// description says of it; and that the description no longer says that no
// row names the faction that owns a station.
func TestStationRowsNameWhatControls(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	tool := listedToolNamed(t, cs, findStations)
	row := rowProperties(t, tool, "stations")
	var named []string
	for prop := range row {
		for _, word := range []string{"faction", "owner", "controlling"} {
			if strings.Contains(prop, word) && !slices.Contains(named, prop) {
				named = append(named, prop)
			}
		}
	}
	if !slices.Equal(named, []string{"controlling_faction"}) {
		t.Errorf("the row properties named for a faction, an owner or a controller are %q, want only controlling_faction", named)
	}
	text := schemaTexts(t, tool.OutputSchema)["stations.controlling_faction"]
	for _, want := range []string{"What Spansh names as controlling the station", "most often a minor faction",
		"no faction of the station's system", "FleetCarrier", "Absent when Spansh gives none"} {
		if !strings.Contains(text, want) {
			t.Errorf("the text of a row's controlling_faction does not say %q: %q", want, text)
		}
	}
	if strings.Contains(tool.Description, "No row names the faction that owns a station") {
		t.Errorf("the description still says no row names the faction that owns a station: %q", tool.Description)
	}
}

// TestOnlyFindStationsNamesWhatControls checks that the rows of
// find_commodity_markets and find_ships_and_modules have no property named
// for a faction, an owner or a controller: only find_stations' row names what
// controls a station.
func TestOnlyFindStationsNamesWhatControls(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, name := range []string{findCommodityMarkets, findShipsAndModules} {
		row := rowProperties(t, listedToolNamed(t, cs, name), "stations")
		for prop := range row {
			for _, word := range []string{"faction", "owner", "controlling"} {
				if strings.Contains(prop, word) {
					t.Errorf("a row of %s has the property %q", name, prop)
				}
			}
		}
	}
}

// rowProperties returns the properties of a row of tool's answer, the items
// of its list rows, failing the test when there are none.
func rowProperties(t *testing.T, tool *mcp.Tool, rows string) map[string]json.RawMessage {
	t.Helper()
	var schema struct {
		Properties map[string]struct {
			Items struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"items"`
		} `json:"properties"`
	}
	asJSONInto(t, tool.OutputSchema, &schema)
	row := schema.Properties[rows].Items.Properties
	if len(row) == 0 {
		t.Fatalf("the output schema of %s has no row properties under %s", tool.Name, rows)
	}
	return row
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
