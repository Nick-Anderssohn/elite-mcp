package searchtools_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds the tests of the warnings of find_stations, find_systems
// and find_bodies, which say that a list of Spansh's for a filter the search
// used holds values this server does not map. Made-up values of a list start
// with Made Up.

// warningsText is the schema text of warnings, one text in the three tools.
const warningsText = "Present only when Spansh's list for a filter this search used holds a value this server does not map. " +
	"Each warning names the list and the values, says that what has such a value is not found by that filter and shows no value for it, " +
	"and that the server needs an update to read such a value."

// warningEnd ends every warning.
const warningEnd = " This server needs an update to read such a value; tell the user."

// warningsOfAnswer returns the warnings of a decoded answer, nil when it has
// none, and fails the test when they are not a list of strings.
func warningsOfAnswer(t *testing.T, got map[string]any) []string {
	t.Helper()
	raw, ok := got["warnings"]
	if !ok {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		t.Fatalf("warnings = %v, want a list", raw)
	}
	out := make([]string, len(list))
	for i, w := range list {
		if out[i], ok = w.(string); !ok {
			t.Fatalf("warning %d = %v, want a string", i, w)
		}
	}
	return out
}

func TestUnmappedWarnings(t *testing.T) {
	t.Run("find_stations", func(t *testing.T) {
		p := solPage()
		p.Unmapped = []search.UnmappedNote{
			{Field: "Governments", List: "government", Values: []string{"Made Up Government"}},
			{Field: "MaterialTraders", List: "material_trader", Values: []string{"Made Up Trader"}},
			{Field: "TechBrokers", List: "technology_broker", Values: []string{"Made Up Broker"}},
		}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, call(t, cs, map[string]any{
			"reference_system": "Sol", "government": []string{"criminal"},
			"material_trader": []string{"raw"}, "technology_broker": []string{"human"},
		}))
		want := []string{
			`Spansh's government list holds "Made Up Government", which this server does not map: ` +
				"stations with such a value are not found by government, and show no government." + warningEnd,
			`Spansh's material_trader list holds "Made Up Trader", which this server does not map: ` +
				"stations with such a value are not found by material_trader, and show no material_trader." + warningEnd,
			`Spansh's technology_broker list holds "Made Up Broker", which this server does not map: ` +
				"stations with such a value are not found by technology_broker, and show no technology_broker." + warningEnd,
		}
		if w := warningsOfAnswer(t, got); !slices.Equal(w, want) {
			t.Errorf("warnings = %q\nwant       %q", w, want)
		}
	})

	t.Run("find_systems", func(t *testing.T) {
		p := emptySystemPage()
		p.Unmapped = []search.UnmappedNote{{Field: "Securities", List: "security", Values: []string{"$GALAXY_MAP_SECURITY_made_up;"}}}
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
			"reference_system": "Sol", "security": []string{"low_criminal"},
		}))
		// The example of the plan, word for word.
		want := []string{`Spansh's security list holds "$GALAXY_MAP_SECURITY_made_up;", which this server does not map: ` +
			"systems with such a value are not found by security, and show no security. " +
			"This server needs an update to read such a value; tell the user."}
		if w := warningsOfAnswer(t, got); !slices.Equal(w, want) {
			t.Errorf("warnings = %q\nwant       %q", w, want)
		}
	})

	t.Run("find_systems_role", func(t *testing.T) {
		p := emptySystemPage()
		p.RolePower = "Example Power"
		p.Unmapped = []search.UnmappedNote{
			{Field: "Allegiances", List: "allegiance", Values: []string{"Made Up Allegiance"}},
			{Field: "PledgeRole", List: "power_state", Values: []string{"Made Up State"}},
		}
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
			"reference_system": "Sol", "allegiance": []string{"empire"},
			"pledge_role": "undermining", "role_power": "Example Power",
		}))
		// A role's states are noted under the argument that sent them, and
		// fill the row's power_state.
		want := []string{
			`Spansh's allegiance list holds "Made Up Allegiance", which this server does not map: ` +
				"systems with such a value are not found by allegiance, and show no allegiance." + warningEnd,
			`Spansh's power_state list holds "Made Up State", which this server does not map: ` +
				"systems with such a value are not found by pledge_role, and show no power_state." + warningEnd,
		}
		if w := warningsOfAnswer(t, got); !slices.Equal(w, want) {
			t.Errorf("warnings = %q\nwant       %q", w, want)
		}
	})

	t.Run("find_bodies", func(t *testing.T) {
		p := emptyBodyPage()
		p.Unmapped = []search.UnmappedNote{{Field: "SystemPowerStates", List: "system_power_state", Values: []string{"Made Up State"}}}
		cs, _ := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{
			"reference_system": "Sol", "system_power_state": []string{"fortified"},
		}))
		want := []string{`Spansh's system_power_state list holds "Made Up State", which this server does not map: ` +
			"bodies whose system has such a value are not found by system_power_state, and show no system_power_state." + warningEnd}
		if w := warningsOfAnswer(t, got); !slices.Equal(w, want) {
			t.Errorf("warnings = %q\nwant       %q", w, want)
		}
	})

	t.Run("absent_when_nothing_noted", func(t *testing.T) {
		f := answering("Sol")
		cs, _ := connect(t, f, fixedNow)
		for _, name := range []string{findStations, findSystems, findBodies} {
			text, got := mcptest.Answer(t, callTool(t, cs, name, map[string]any{"reference_system": "Sol"}))
			if _, ok := got["warnings"]; ok || strings.Contains(text, `"warnings"`) {
				t.Errorf("%s's answer with no note has warnings: %s", name, text)
			}
		}
	})

	t.Run("empty_note_gives_no_warning", func(t *testing.T) {
		// A note that names no value, none shown and none left out, says
		// nothing, so it gives no warning.
		p := solPage()
		p.Unmapped = []search.UnmappedNote{{Field: "Governments", List: "government"}}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		text, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "government": []string{"criminal"}}))
		if _, ok := got["warnings"]; ok || strings.Contains(text, `"warnings"`) {
			t.Errorf("the answer with an empty note has warnings: %s", text)
		}
	})

	t.Run("more_than_the_bound", func(t *testing.T) {
		p := solPage()
		p.Unmapped = []search.UnmappedNote{{Field: "Governments", List: "government",
			Values: []string{"Made Up A", "Made Up B", "Made Up C", "Made Up D", "Made Up E"}, Omitted: 3}}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "government": []string{"criminal"}}))
		want := []string{`Spansh's government list holds "Made Up A", "Made Up B", "Made Up C", "Made Up D", "Made Up E" and 3 more, ` +
			"which this server does not map: stations with such a value are not found by government, and show no government." + warningEnd}
		if w := warningsOfAnswer(t, got); !slices.Equal(w, want) {
			t.Errorf("warnings = %q\nwant       %q", w, want)
		}
	})

	t.Run("every_value_too_long", func(t *testing.T) {
		for omitted, words := range map[int]string{1: "1 value", 7: "7 values"} {
			p := solPage()
			p.Unmapped = []search.UnmappedNote{{Field: "Governments", List: "government", Omitted: omitted}}
			cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
			_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "government": []string{"criminal"}}))
			want := []string{"Spansh's government list holds " + words + ", which this server does not map: " +
				"stations with such a value are not found by government, and show no government." + warningEnd}
			if w := warningsOfAnswer(t, got); !slices.Equal(w, want) {
				t.Errorf("warnings = %q\nwant       %q", w, want)
			}
		}
	})

	t.Run("empty_page_keeps_it", func(t *testing.T) {
		p := search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit,
			Unmapped: []search.UnmappedNote{{Field: "Governments", List: "government", Values: []string{"Made Up Government"}}}}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "government": []string{"criminal"}}))
		if w := warningsOfAnswer(t, got); len(w) != 1 {
			t.Errorf("an empty page has warnings %q, want one", w)
		}
		if hint, _ := got["hint"].(string); !strings.Contains(hint, "No station matched") {
			t.Errorf("hint = %q, want the hint of an empty page", hint)
		}
	})

	t.Run("from_the_players_system", func(t *testing.T) {
		f, player := answering(playerHome), atHome()
		f.page.Market = nil
		f.page.Unmapped = []search.UnmappedNote{{Field: "Governments", List: "government", Values: []string{"Made Up Government"}}}
		f.systemPage.Unmapped = []search.UnmappedNote{{Field: "Securities", List: "security", Values: []string{"Made Up Security"}}}
		f.bodyPage.Unmapped = []search.UnmappedNote{{Field: "SystemPowerStates", List: "system_power_state", Values: []string{"Made Up State"}}}
		cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
		for _, name := range []string{findStations, findSystems, findBodies} {
			_, got := mcptest.Answer(t, callTool(t, cs, name, map[string]any{}))
			if got["reference_is_player_location"] != true {
				t.Errorf("%s did not start from the player's system: %v", name, got)
			}
			if w := warningsOfAnswer(t, got); len(w) != 1 || !strings.Contains(w[0], `"Made Up `) {
				t.Errorf("%s's warnings from the player's system are %q, want one", name, w)
			}
		}
	})

	t.Run("unknown_field_is_an_error", func(t *testing.T) {
		// A note whose field the tool does not map cannot come from the
		// service for its query: no warning may name an argument wrongly.
		p := solPage()
		p.Unmapped = []search.UnmappedNote{{Field: "Securities", List: "security", Values: []string{"Made Up Security"}}}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		if got := errorResultText(t, call(t, cs, map[string]any{"reference_system": "Sol"})); got != toolkit.GenericFailure {
			t.Errorf("text = %q, want the generic failure", got)
		}
	})

	t.Run("schema_text", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{}, fixedNow)
		for _, name := range []string{findStations, findSystems, findBodies} {
			if got := schemaTexts(t, listedToolNamed(t, cs, name).OutputSchema)["warnings"]; got != warningsText {
				t.Errorf("%s's text of warnings is\n%q\nwant\n%q", name, got, warningsText)
			}
		}
		// No other tool's answer has warnings of this kind.
		for _, name := range []string{findCommodityMarkets, findShipsAndModules, findStars, stationMarket, systemDistance, systemFactions} {
			if _, ok := schemaTexts(t, listedToolNamed(t, cs, name).OutputSchema)["warnings"]; ok {
				t.Errorf("%s's answer has warnings", name)
			}
		}
	})
}

// TestLargestAnswersHoldTheWarnings checks that the answers the budget test
// measures hold a warning for each of their notes, each at its bound, and,
// for find_stations, the row facts on every row, so that the budget is
// measured with them.
func TestLargestAnswersHoldTheWarnings(t *testing.T) {
	check := func(t *testing.T, got map[string]any, want int) {
		t.Helper()
		w := warningsOfAnswer(t, got)
		if len(w) != want {
			t.Fatalf("the largest answer has %d warnings, want %d", len(w), want)
		}
		for _, warning := range w {
			if !strings.Contains(warning, strings.Repeat("W", search.MaxUnmappedValueChars-1)+`" and 999999 more`) ||
				strings.Count(warning, `"`) != 2*search.MaxUnmappedValues {
				t.Errorf("a warning is not at its bound: %q", warning)
			}
		}
	}
	t.Run("find_stations", func(t *testing.T) {
		_, got := largestStationsAnswer(t)
		check(t, got, 3)
		for i, r := range got["stations"].([]any) {
			row := r.(map[string]any)
			if row["government"] != string(widestGovernment()) || row["allegiance"] != string(widestAllegiance()) {
				t.Errorf("row %d's government and allegiance are %v and %v, want the widest", i, row["government"], row["allegiance"])
			}
			if b, _ := row["body"].(string); len(b) != len(longName) {
				t.Errorf("row %d's body is %q, want a name of %d characters", i, b, len(longName))
			}
		}
	})
	t.Run("find_systems", func(t *testing.T) {
		_, got := largestSystemsAnswer(t)
		check(t, got, 3)
	})
	t.Run("find_bodies", func(t *testing.T) {
		text, _ := largestBodiesAnswer(t)
		var got map[string]any
		if err := json.Unmarshal([]byte(text), &got); err != nil {
			t.Fatalf("the answer does not decode: %v", err)
		}
		check(t, got, 1)
	})
}
