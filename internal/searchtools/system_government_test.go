package searchtools_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The texts of find_systems' government and primary_economy, arguments and
// row properties, word for word.
const (
	systemGovernmentText = "Governments; the system must have one of them. " +
		"Each is Spansh's name for the government in lower case with _ for a space, but criminal, " +
		"which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. " +
		"anarchy is no government here: it is a level of security, that of a system with no police. " +
		"none is Spansh's None, seen on systems with no population; " +
		"a system for which Spansh gives no government is found by no value here. " +
		"A row shows Spansh's own word, such as Anarchy."
	primaryEconomyText = "Primary economies; the system must have one of them. " +
		"Each is Spansh's name for the economy in lower case with _ for a space, for example high_tech for High Tech. " +
		"none is Spansh's None, seen on systems with no population; " +
		"a system for which Spansh gives no primary economy is found by no value here. " +
		"A row shows Spansh's own word."
	rowSystemGovernmentText = "Spansh's own name for the system's government, so Anarchy for the input's criminal. " +
		"Absent when Spansh gives none."
	rowPrimaryEconomyText = "Spansh's name for the system's primary economy. Absent when Spansh gives none."
)

// The hints of an empty answer for the two filters.
const (
	systemGovernmentHint = "allow more governments or leave government out"
	primaryEconomyHint   = "allow more primary_economy values or leave it out"
)

// TestFindSystemsGovernmentAndEconomy checks find_systems' filters on a
// system's government and primary economy: the query a call makes, the closed
// lists, the texts, the hints of an empty answer, that a row keeps Spansh's
// own words, and what the description says of them within its room.
func TestFindSystemsGovernmentAndEconomy(t *testing.T) {
	t.Run("query", func(t *testing.T) {
		fake := &fakeSearcher{systemPage: emptySystemPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
			"reference_system": "Sol", "max_distance_ly": 60, "security": []string{"anarchy"},
			"government": []string{"criminal"}, "primary_economy": []string{"extraction", "refinery"},
		}))
		got, err := fake.lastSystemQuery(t).Normalize()
		if err != nil {
			t.Fatalf("Normalize: %v", err)
		}
		// The security level anarchy stands beside the government criminal:
		// two filters, though Spansh calls both Anarchy.
		want, err := search.SystemQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 60,
			Securities:       []search.Security{search.SecurityAnarchy},
			Governments:      []search.Government{search.GovernmentCriminal},
			PrimaryEconomies: []search.Economy{search.EconomyExtraction, search.EconomyRefinery},
		}.Normalize()
		if err != nil {
			t.Fatalf("Normalize: %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("query = %+v\nwant    %+v", got, want)
		}
	})

	t.Run("closed_lists", func(t *testing.T) {
		fake := &fakeSearcher{systemPage: emptySystemPage()}
		cs, _ := connect(t, fake, fixedNow)
		props := viewOf(t, listedToolNamed(t, cs, findSystems).InputSchema).Properties
		for prop, want := range map[string][]any{
			"government":      anyStrings(search.AllSystemGovernments()),
			"primary_economy": anyStrings(search.AllEconomies()),
		} {
			if p := props[prop]; p.Items == nil || !reflect.DeepEqual(p.Items.Enum, want) {
				t.Errorf("%s items = %+v, want enum %v", prop, p.Items, want)
			}
		}
		// A security level, the governments of stations alone, and Spansh's
		// own spellings.
		for prop, values := range map[string][]string{
			"government":      {"anarchy", "engineer", "megaconstruction", "private_ownership", "Anarchy", "Prison Colony"},
			"primary_economy": {"High Tech", "damaged"},
		} {
			for _, v := range values {
				if !refusedCall(t, cs, findSystems, map[string]any{"reference_system": "Sol", prop: []string{v}}) {
					t.Errorf("%s accepts %q", prop, v)
				}
			}
		}
		if asked := fake.startsOf(); len(asked) != 0 {
			t.Errorf("a refused call asked the searcher %v", asked)
		}
		// A refusal of the domain's names the argument.
		for field, prop := range map[string]string{"Governments": "government", "PrimaryEconomies": "primary_economy"} {
			cs, _ := connect(t, &fakeSearcher{err: &search.InvalidQueryError{Field: field, Problem: search.ProblemNotInSet, Value: "Example"}}, fixedNow)
			want := "The argument " + prop + ` has the value "Example", which is not one of the allowed values. `
			if got := errorResultText(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol"})); !strings.HasPrefix(got, want) {
				t.Errorf("refusal = %q, want it to start %q", got, want)
			}
		}
	})

	t.Run("texts", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
		tool := listedToolNamed(t, cs, findSystems)
		for prop, want := range map[string]string{
			"government":      systemGovernmentText,
			"primary_economy": primaryEconomyText,
		} {
			if got, _ := propertyDescription(t, tool, prop); got != want {
				t.Errorf("the text of %s is\n%q\nwant\n%q", prop, got, want)
			}
		}
		rows := schemaTexts(t, tool.OutputSchema)
		for prop, want := range map[string]string{
			"systems.government":      rowSystemGovernmentText,
			"systems.primary_economy": rowPrimaryEconomyText,
		} {
			if rows[prop] != want {
				t.Errorf("the text of %s is\n%q\nwant\n%q", prop, rows[prop], want)
			}
		}
	})

	t.Run("hints", func(t *testing.T) {
		one, economy := search.AllSystemGovernments()[0], search.AllEconomies()[0]
		for _, c := range []struct {
			name                string
			args                map[string]any
			government, primary bool // whether the hint names each
		}{
			{"neither", nil, false, false},
			{"empty_lists", map[string]any{"government": []string{}, "primary_economy": []string{}}, false, false},
			{"a_government", map[string]any{"government": []string{"criminal"}}, true, false},
			{"an_economy", map[string]any{"primary_economy": []string{"refinery"}}, false, true},
			{"both", map[string]any{"government": []string{"criminal"}, "primary_economy": []string{"refinery"}}, true, true},
			{"every_value", map[string]any{"government": strs(search.AllSystemGovernments()), "primary_economy": strs(search.AllEconomies())}, false, false},
			{"one_value_repeated", map[string]any{
				"government":      repeated(one, len(search.AllSystemGovernments())),
				"primary_economy": repeated(economy, len(search.AllEconomies())),
			}, true, true},
		} {
			args := map[string]any{"reference_system": "Sol"}
			for k, v := range c.args {
				args[k] = v
			}
			cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findSystems, args))
			hint, _ := got["hint"].(string)
			if says := strings.Contains(hint, systemGovernmentHint); says != c.government {
				t.Errorf("%s: hint %q says %q: %t, want %t", c.name, hint, systemGovernmentHint, says, c.government)
			}
			if says := strings.Contains(hint, primaryEconomyHint); says != c.primary {
				t.Errorf("%s: hint %q says %q: %t, want %t", c.name, hint, primaryEconomyHint, says, c.primary)
			}
		}
	})

	t.Run("rows_keep_spanshs_words", func(t *testing.T) {
		p := emptySystemPage()
		p.Total = 3
		p.Systems = []search.SystemInfo{
			{ // Both words mapped, and shown as Spansh writes them.
				Name: "Example One", DistanceLY: 1, UpdatedAt: fixedNow,
				Government: "Anarchy", GovernmentValue: search.GovernmentCriminal,
				PrimaryEconomy: "High Tech", PrimaryEconomyValue: search.EconomyHighTech,
			},
			{ // Neither word mapped: shown all the same.
				Name: "Example Two", DistanceLY: 2, UpdatedAt: fixedNow,
				Government: "Made Up Government", PrimaryEconomy: "Made Up Economy",
			},
			{Name: "Example Three", DistanceLY: 3, UpdatedAt: fixedNow}, // Spansh gives neither
		}
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol"}))
		rows, _ := got["systems"].([]any)
		if len(rows) != len(p.Systems) {
			t.Fatalf("the answer has %d rows, want %d", len(rows), len(p.Systems))
		}
		for i, want := range []struct{ government, economy any }{
			{"Anarchy", "High Tech"}, {"Made Up Government", "Made Up Economy"}, {nil, nil},
		} {
			row, _ := rows[i].(map[string]any)
			if row["government"] != want.government || row["primary_economy"] != want.economy {
				t.Errorf("row %d has the government %v and the primary economy %v, want %v and %v",
					i, row["government"], row["primary_economy"], want.government, want.economy)
			}
		}
	})

	t.Run("description", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
		d := listedToolNamed(t, cs, findSystems).Description
		for _, want := range []string{
			"systems of a given allegiance, security level, government or primary economy, ",
			"its security level, allegiance, government, primary economy, population and Powerplay. ",
		} {
			if n := strings.Count(d, want); n != 1 {
				t.Errorf("the description holds %q %d times, want once: %q", want, n, d)
			}
		}
		// The two filters took no room: the sentence on None made it, and
		// stands in the text of faction_states.
		if before := 3946; len(d) > before {
			t.Errorf("the description is %d bytes, want at most the %d it had without the two filters", len(d), before)
		}
	})
}
