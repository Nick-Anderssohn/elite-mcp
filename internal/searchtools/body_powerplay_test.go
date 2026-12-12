package searchtools_test

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestFindBodiesSystemPowerplayOutput checks how a row of find_bodies shows
// the Powerplay of the body's system: both properties as the page gives
// them, whether or not the call asked about them, each absent when the page
// has none; what an empty answer suggests of the two filters; and the
// wording of the errors either can get.
func TestFindBodiesSystemPowerplayOutput(t *testing.T) {
	// onePage is a page of one body in a system of the state and Power given.
	onePage := func(state search.PowerState, power string) search.BodyPage {
		p := bodiesPage()
		p.Bodies = p.Bodies[:1]
		p.Bodies[0].SystemPowerState, p.Bodies[0].SystemControllingPower = state, power
		return p
	}

	t.Run("shown", func(t *testing.T) {
		for _, args := range []map[string]any{
			{"reference_system": "Sol"},
			{"reference_system": "Sol", "system_power_state": []string{"stronghold"}, "system_controlling_power": []string{"jerome archer"}},
		} {
			cs, _ := connect(t, &fakeSearcher{bodyPage: onePage(search.PowerStateStronghold, "Jerome Archer")}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findBodies, args))
			row := got["bodies"].([]any)[0].(map[string]any)
			if row["system_power_state"] != "stronghold" || row["system_controlling_power"] != "Jerome Archer" {
				t.Errorf("with %v the row's system_power_state, system_controlling_power = %v, %v; want stronghold, Jerome Archer",
					args, row["system_power_state"], row["system_controlling_power"])
			}
		}
	})

	t.Run("absent_when_none", func(t *testing.T) {
		// A system in the unoccupied state for which Spansh names no Power,
		// and a body of a system with neither.
		for _, c := range []struct {
			state   search.PowerState
			present map[string]any
		}{
			{search.PowerStateUnoccupied, map[string]any{"system_power_state": "unoccupied"}},
			{"", map[string]any{}},
		} {
			cs, _ := connect(t, &fakeSearcher{bodyPage: onePage(c.state, "")}, fixedNow)
			text, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol"}))
			row := got["bodies"].([]any)[0].(map[string]any)
			for _, key := range []string{"system_power_state", "system_controlling_power"} {
				want, ok := c.present[key]
				if v, has := row[key]; has != ok || v != want {
					t.Errorf("state %q: the row's %s is %v (present %t), want %v (present %t)", c.state, key, v, has, want, ok)
				}
			}
			if strings.Contains(text, `"system_power_state":""`) || strings.Contains(text, `"system_controlling_power":""`) {
				t.Errorf("the answer shows an empty value:\n%s", text)
			}
		}
	})

	t.Run("zero_results_hint", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{
			"reference_system":         "Sol",
			"system_power_state":       []string{"unoccupied"},
			"system_controlling_power": []string{"Jerome Archer"},
		}))
		hint, _ := got["hint"].(string)
		for _, want := range []string{"allow more system_power_state values", "allow more Powers in system_controlling_power or leave it out"} {
			if !strings.Contains(hint, want) {
				t.Errorf("hint %q does not say %q", hint, want)
			}
		}

		// Every state asked for narrows nothing; neither filter is suggested
		// when neither narrows.
		cs, _ = connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
		_, got = mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{
			"reference_system": "Sol", "landable": true, "system_power_state": strs(search.AllPowerStates()),
		}))
		if hint, _ := got["hint"].(string); strings.Contains(hint, "system_power_state") || strings.Contains(hint, "system_controlling_power") {
			t.Errorf("hint %q suggests a filter that narrowed nothing", hint)
		}
	})

	t.Run("error_wording", func(t *testing.T) {
		for _, c := range []struct {
			name string
			args map[string]any
			err  error
			want string
		}{
			{
				name: "blank_power",
				args: map[string]any{"reference_system": "Sol", "system_controlling_power": []string{" "}},
				want: `The argument system_controlling_power has the value " ", which is empty, and a value is required. Give it a value and call again.`,
			},
			{
				name: "unknown_power",
				args: map[string]any{"reference_system": "Sol", "system_controlling_power": []string{"Archer"}},
				err: refused(&search.UnknownNameError{Vocabulary: search.VocabPower, Name: "Archer", Suggestions: []string{"Jerome Archer"},
					Listed: []string{"Jerome Archer", "Yuri Grom"}, ListSize: 2}),
				want: `No Power is named "Archer". Its closest names are: "Jerome Archer". ` + closeMeansText +
					` Every Power Spansh lists, 2 names: "Jerome Archer", "Yuri Grom". ` + refusalEndOne,
			},
		} {
			t.Run(c.name, func(t *testing.T) {
				cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
				res := callTool(t, cs, findBodies, c.args)
				if !res.IsError {
					t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
				}
				if got := mcptest.OnlyText(t, res); got != c.want {
					t.Errorf("text = %q\nwant   %q", got, c.want)
				}
				if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
					t.Errorf("log lines = %v, want one at info level", recs)
				}
			})
		}
	})
}

// TestBodiesDescriptionNamesTheSystemPowerplayFilters checks what the texts
// of find_bodies say of the two filters on the Powerplay of a body's system:
// the description's one sentence, word for word, and the arguments' texts,
// which say the rest.
func TestBodiesDescriptionNamesTheSystemPowerplayFilters(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
	tool := listedToolNamed(t, cs, findBodies)

	const sentence = "system_power_state keeps the search to bodies in systems of a given Powerplay state, " +
		"and system_controlling_power to those in systems a given Power controls."
	if n := strings.Count(tool.Description, sentence); n != 1 {
		t.Errorf("the description holds the sentence %d times, want once: %q", n, tool.Description)
	}

	for _, c := range []struct {
		prop  string
		wants []string
	}{
		{"system_power_state", []string{"one of them", "Not a faction's state"}},
		{"system_controlling_power", []string{
			"one of them", // any of the values
			"Each is matched against Spansh's Power names, ignoring case, spaces and punctuation",
			"unoccupied", // the controlling Power Spansh names for some unoccupied systems
			"no list of the Powers present", "find_systems with powers",
		}},
	} {
		text, ok := propertyDescription(t, tool, c.prop)
		if !ok {
			t.Fatalf("find_bodies has no %s", c.prop)
		}
		for _, want := range c.wants {
			if !strings.Contains(text, want) {
				t.Errorf("the text of %s does not say %q: %q", c.prop, want, text)
			}
		}
	}
}
