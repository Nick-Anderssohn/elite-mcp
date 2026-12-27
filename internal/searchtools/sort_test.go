package searchtools_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the tests of the sorted searches at the edge: the texts of
// the two arguments and of a row's sort_value, what sort_value shows, the
// sentence of the hint for a search in which nothing found has a value, and
// the texts of the two refusals. The orders of the schema are held by
// TestSchemaComesFromDomain, and that a refused order reads no journal file by
// TestRefusedArgumentsReadNoJournal.

// The texts every sorted search shares, written out here so that the tests
// hold them word for word.
const (
	sortDirectionText = "The direction of sort_by. ascending: the lowest number, the earliest time or the first word first. " +
		"descending: the highest, the latest or the last first. Given without sort_by, it applies to the order the search has without one."
	sortValueText = "What the row was sorted by, given for every order that needs sort_direction: a number, in the unit the order's name gives, " +
		"if any, such as ly or percent, and not rounded as the row's own property can be; a time, in UTC (RFC 3339); " +
		"or Spansh's own word, such as Fortified, which can differ from the word of the arguments and of the row. " +
		"Absent for any other order, and when Spansh has no value for the row."
)

// The texts of find_systems alone.
const (
	systemsSortByText = "The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. " +
		"Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. " +
		"A name that is also a property of the row sorts by that property; the others, such as body_count, region or estimated_scan_value_cr, " +
		"sort by a figure or word of Spansh's that the row may show nowhere but in sort_value; x_ly, y_ly and z_ly are the system's coordinates. " +
		"Rows for which Spansh has no value stand last in both directions, as a system no Power controls does under power_control_percent, " +
		"power_reinforcement and power_undermining. Rows with the same value are nearest first. " +
		"Words are in the order of Spansh's own words, character by character, capitals before small letters: " +
		"so security and power_state go by the word and not by how safe or how strongly held a system is. " +
		"powers goes by the one of the system's Powers that comes first in that order when ascending, and by the one that comes last when descending. " +
		"updated_at is when Spansh's record was updated, not when a player was there. " +
		"Keep sort_by and sort_direction the same from page to page: a later page asked with another order skips or repeats rows."
	systemsText = "The systems found, in the order asked for, nearest first when the call asks for none. Empty when nothing matched."
)

// noDirectionRefusal is the refusal of the order by with no direction.
func noDirectionRefusal(by string) string {
	return `The argument sort_by has the value "` + by + `", which needs sort_direction, since it has no direction of its own. ` +
		"Give sort_direction too and call again: ascending puts the lowest number, the earliest time or the first word first, " +
		"and descending the highest number, the latest time or the last word first."
}

// TestSortTexts holds the texts of the two arguments, of sort_value and of the
// list of rows word for word, and that no argument takes a name to sort by.
func TestSortTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	tool := listedToolNamed(t, cs, findSystems)
	in, out := propertyTexts(t, tool), schemaTexts(t, tool.OutputSchema)
	for _, c := range []struct{ name, got, want string }{
		{"sort_by", in["sort_by"], systemsSortByText},
		{"sort_direction", in["sort_direction"], sortDirectionText},
		{"sort_value", out["systems.sort_value"], sortValueText},
		{"systems", out["systems"], systemsText},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("text = %q\nwant   %q", c.got, c.want)
			}
		})
	}
	t.Run("no_sort_name", func(t *testing.T) {
		if _, ok := viewOf(t, tool.InputSchema).Properties["sort_name"]; ok {
			t.Error("find_systems takes sort_name, and none of its orders has a name")
		}
	})
}

// sortedAnswer calls find_systems for the order by in the direction d, with
// more arguments if any, on a searcher that answers p, and returns the answer.
func sortedAnswer(t *testing.T, p search.SystemPage, by search.SystemOrder, d search.SortDirection, more map[string]any) (string, map[string]any) {
	t.Helper()
	cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
	args := map[string]any{"reference_system": "Sol", "sort_by": string(by), "sort_direction": string(d)}
	for k, v := range more {
		args[k] = v
	}
	return mcptest.Answer(t, callTool(t, cs, findSystems, args))
}

// TestSortValue checks what a row's sort_value shows for each kind of value,
// and that a row without one, and a row of a search by distance, have none.
func TestSortValue(t *testing.T) {
	cet := time.FixedZone("CET", 3600)
	fraction := 0.57 // a variable, so that the product is not worked out exactly
	for _, c := range []struct {
		name  string
		by    search.SystemOrder
		value search.SortValue
		want  string // the property as the answer writes it, "" when absent
	}{
		{"zero", search.SystemOrderPowerUndermining, search.SortNumber(0), `"sort_value":0`},
		{"a_fraction", search.SystemOrderPowerControlPercent, search.SortNumber(4.7426), `"sort_value":4.7426`},
		{"the_noise_of_a_percentage", search.SystemOrderPowerControlPercent, search.SortNumber(fraction * 100), `"sort_value":57`},
		{"a_whole_number", search.SystemOrderPopulation, search.SortNumber(18320926115), `"sort_value":18320926115`},
		{"a_very_small_number", search.SystemOrderNearestPopulatedDistance, search.SortNumber(0.000000001234), `"sort_value":1.234e-9`},
		{"below_zero", search.SystemOrderX, search.SortNumber(-35.21875), `"sort_value":-35.21875`},
		{"a_time", search.SystemOrderUpdatedAt, search.SortTime(time.Date(2026, 12, 27, 10, 26, 50, 0, cet)), `"sort_value":"2026-12-27T09:26:50Z"`},
		{"a_word", search.SystemOrderSecurity, search.SortWord("Medium"), `"sort_value":"Medium"`},
		{"no_value", search.SystemOrderPowerUndermining, search.SortValue{}, ""},
		{"by_distance", search.SystemOrderDistance, search.SortValue{}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := systemsPage()
			p.Systems = p.Systems[:1]
			p.Systems[0].SortValue = c.value
			text, got := sortedAnswer(t, p, c.by, search.SortDescending, nil)
			row := got["systems"].([]any)[0].(map[string]any)
			v, present := row["sort_value"]
			if c.want == "" {
				if present {
					t.Errorf("sort_value = %v, want it absent", v)
				}
				return
			}
			// The property ends at a comma or at the end of its row.
			if !strings.Contains(text, c.want+",") && !strings.Contains(text, c.want+"}") {
				t.Errorf("the answer does not hold %s: %s", c.want, text)
			}
			if row["security"] != "medium" {
				t.Errorf("security = %v, want the server's word medium, whatever the row was sorted by", row["security"])
			}
		})
	}
}

// noValueSentence is what a hint says of a search by power_undermining in
// which nothing found has a value.
const noValueSentence = "Spansh has no value for power_undermining for any system it found for this search, so the rows are in no order of it."

// TestNoSortValueHint checks that the hint says that nothing found has a value
// to sort by when search says so of the page, beside what it says of absent
// factions, and only then: rows without a value alone are not enough, and an
// empty page has the hint it always had.
func TestNoSortValueHint(t *testing.T) {
	const by, down = search.SystemOrderPowerUndermining, search.SortDescending
	hintOf := func(t *testing.T, p search.SystemPage, more map[string]any) (string, bool) {
		t.Helper()
		_, got := sortedAnswer(t, p, by, down, more)
		hint, ok := got["hint"].(string)
		return hint, ok
	}
	absent := map[string]any{"factions_absent": []string{"Mother Gaia"}}
	t.Run("nothing_found_has_a_value", func(t *testing.T) {
		p := systemsPage()
		p.Page, p.NoSortValueFound = 0, true
		if hint, _ := hintOf(t, p, nil); hint != noValueSentence {
			t.Errorf("hint = %q\nwant   %q", hint, noValueSentence)
		}
	})
	t.Run("with_factions_absent", func(t *testing.T) {
		p := absentPage(51, false, 0, 3, 3, 1)
		p.NoSortValueFound = true
		if hint, _ := hintOf(t, p, absent); hint != absentNextText(3, 1)+" "+noValueSentence {
			t.Errorf("hint = %q\nwant   %q", hint, absentNextText(3, 1)+" "+noValueSentence)
		}
	})
	t.Run("not_said_by_search", func(t *testing.T) {
		// No row of the page has a value, and search does not say that
		// nothing found has one, as on a later page.
		if hint, ok := hintOf(t, systemsPage(), nil); ok {
			t.Errorf("hint = %q, want none", hint)
		}
	})
	t.Run("not_said_by_search_with_factions_absent", func(t *testing.T) {
		// The rows with a value can be those left out.
		if hint, _ := hintOf(t, absentPage(51, false, 0, 3, 3, 1), absent); hint != absentNextText(3, 1) {
			t.Errorf("hint = %q\nwant   %q", hint, absentNextText(3, 1))
		}
	})
	t.Run("an_empty_page", func(t *testing.T) {
		const want = "No system matched this search from Sol. The search has no filter left to widen."
		if hint, _ := hintOf(t, emptySystemPage(), nil); hint != want {
			t.Errorf("hint = %q\nwant   %q", hint, want)
		}
	})
}

// orderMissing returns the error of an order whose field Spansh's list no
// longer holds, as the adapter gives it, wrapped as a search would wrap it.
func orderMissing(detail string) error {
	return fmt.Errorf("searching: %w", &search.SourceOrderMissingError{
		SourceContractError: search.SourceContractError{Source: "spansh", Detail: detail},
		List:                "systems sortable_fields", Order: "power_undermining", Field: "power_state_undermining",
	})
}

// TestOrderMissingText checks the text the model reads when Spansh's list of
// sortable fields no longer holds the field of the order asked for, which is
// not that of a value it no longer lists, since the field can still be
// filtered on; and what the log gets, from a named system and from the
// player's, whose log holds the list and the field and nothing of the detail.
func TestOrderMissingText(t *testing.T) {
	const want = `Spansh's list of the fields this search can be sorted by no longer holds "power_state_undermining", ` +
		`which sort_by power_undermining stands for: Spansh has probably renamed it. No search was made. ` +
		`This server must be updated before it can sort by power_undermining again; tell the user. ` +
		`A search by another order, or with no sort_by, can still be made.`
	sorted := map[string]any{"sort_by": "power_undermining", "sort_direction": "descending"}
	t.Run("from_a_named_system", func(t *testing.T) {
		const detail = `"power_state_undermining" is not in Spansh's systems sortable_fields list`
		cs, logs := connect(t, &fakeSearcher{err: orderMissing(detail)}, fixedNow)
		text := errorResultText(t, callTool(t, cs, findSystems, map[string]any{
			"reference_system": "Sol", "sort_by": sorted["sort_by"], "sort_direction": sorted["sort_direction"]}))
		if text != want {
			t.Errorf("\n got: %s\nwant: %s", text, want)
		}
		if strings.Contains(text, "search for") {
			t.Errorf("the text says the server cannot search for the field, which it still can: %s", text)
		}
		calls := logs.ToolCalls(t)
		if len(calls) != 1 || calls[0]["level"] != "WARN" || calls[0]["error"] != "spansh broke its contract: "+detail {
			t.Errorf("log lines = %v, want one at warn level with the detail %q", calls, detail)
		}
	})
	t.Run("from_the_players_system", func(t *testing.T) {
		f := answering(playerHome)
		f.err = orderMissing("near " + playerHome)
		cs, logs := connectWithPlayer(t, f, fixedNow, atHome().system)
		if text := errorResultText(t, callTool(t, cs, findSystems, sorted)); text != want {
			t.Errorf("\n got: %s\nwant: %s", text, want)
		}
		calls := logs.ToolCalls(t)
		if len(calls) != 1 {
			t.Fatalf("%d tool call log lines, want 1", len(calls))
		}
		detail, _ := calls[0]["error"].(string)
		if calls[0]["level"] != "WARN" || !strings.Contains(detail, `systems sortable_fields list no longer holds "power_state_undermining"`) {
			t.Errorf("the log line does not say which field is missing from which list: %v", calls[0])
		}
		if strings.Contains(logs.String(), playerHome) {
			t.Errorf("the log holds the player's system: %s", logs.String())
		}
	})
}
