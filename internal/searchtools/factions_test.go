package searchtools_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The tests of the arguments of find_systems and the station searches that name
// a minor faction, of the factions a row of find_systems shows and of what a
// row of find_stations says controls the station. The factions are the
// game's own, as Spansh spells them, or made up.

// factionNameRead is the run of words every schema text of an argument that
// names a minor faction ends with, after "Each name is " or "The name is ".
// A struct tag takes no constant, so TestFactionNameTexts holds each text to
// this copy.
const factionNameRead = "matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, " +
	"taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."

// factionArgs are the arguments that name a minor faction, by tool, and the
// words each text starts with before the shared run.
var factionArgs = []struct{ tool, prop, start string }{
	{findSystems, "factions_present", fmt.Sprintf("Minor factions that must all be present in the system, each by its name, for example Mother Gaia. "+
		"With controlling_faction they may name at most %d different factions together. "+
		"At least one of them must meet faction_states, faction_government, faction_allegiance and the influence limits that are given. Each name is ", search.MaxFactions)},
	{findSystems, "controlling_faction", "The minor faction that must control the system, by its name. " +
		"Without factions_present, it must meet them itself: faction_states, faction_government, faction_allegiance and the influence limits that are given. The name is "},
	{findSystems, "factions_absent", "Minor factions none of which may be present in the system, each by its name. " +
		"Spansh has no filter for this, so the server leaves such systems out itself, from each page of Spansh's answer: " +
		"a page can then hold fewer rows than limit, or none, while next_page says the search goes on, " +
		"and total counts the systems before any was left out. " +
		"A faction named here may not be named in factions_present or controlling_faction too. Each name is "},
	{findStations, "controlling_faction", stationFactionStart},
	{findCommodityMarkets, "controlling_faction", stationFactionStart},
	{findShipsAndModules, "controlling_faction", stationFactionStart},
}

// stationFactionStart is what the text of controlling_faction starts with in
// the three station searches.
const stationFactionStart = "The minor faction that must control the station, by its name, for example Mother Gaia. The name is "

// factionPage is a page of one system, Sol, whose two factions are both
// shown: the controlling one and another, each with the whole entry the
// source gives.
func factionPage() search.SystemPage {
	return search.SystemPage{
		Reference: search.System{Name: "Sol"},
		Systems: []search.SystemInfo{{
			Name: "Sol", ControllingFaction: "Mother Gaia", UpdatedAt: fixedNow.Add(-2 * time.Hour),
			Factions: []search.FactionPresence{
				{
					Name: "Mother Gaia", State: "None", Influence: 0.297, Government: "Democracy", Allegiance: search.AllegianceFederation,
					PendingStates: []string{"Expansion"}, RecoveringStates: []string{"Boom"},
				},
				{
					// An allegiance the domain does not know and no government:
					// neither is shown.
					Name: "Example Union", State: "Expansion", ActiveStates: []string{"Expansion"}, Influence: 0.21,
					PendingStates: []string{"War"},
				},
			},
		}},
		Total: 1, Limit: search.DefaultLimit,
	}
}

// TestFindSystemsByFaction checks factions_present and controlling_faction
// of find_systems: they reach the query as the caller wrote them; a row shows
// each faction the page holds with its government, its allegiance and
// whether it controls the system, and no pending or recovering states; and
// a search that found nothing suggests leaving each out.
func TestFindSystemsByFaction(t *testing.T) {
	t.Run("query", func(t *testing.T) {
		fake := &fakeSearcher{systemPage: emptySystemPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
			"reference_system": "Sol", "factions_present": []string{"mother gaia"}, "controlling_faction": " Sol Workers' Party ",
			"factions_absent": []string{"example union", "Federal Congress"},
		}))
		q := fake.lastSystemQuery(t)
		if !reflect.DeepEqual(q.FactionsAbsent, []string{"example union", "Federal Congress"}) {
			t.Errorf("FactionsAbsent = %q, want the names as typed", q.FactionsAbsent)
		}
		if !reflect.DeepEqual(q.FactionsPresent, []string{"mother gaia"}) {
			t.Errorf("FactionsPresent = %q, want the name as typed", q.FactionsPresent)
		}
		if q.ControllingFaction != " Sol Workers' Party " {
			t.Errorf("ControllingFaction = %q, want the name as typed", q.ControllingFaction)
		}
		if q.FactionSpellings != nil {
			t.Errorf("FactionSpellings = %v, want none: only the service fills them in", q.FactionSpellings)
		}
		// No faction argument: the query names none.
		fake = &fakeSearcher{systemPage: emptySystemPage()}
		cs, _ = connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol"}))
		if q := fake.lastSystemQuery(t); q.FactionsPresent != nil || q.ControllingFaction != "" || q.FactionsAbsent != nil {
			t.Errorf("a call that names no faction gives FactionsPresent %q, ControllingFaction %q and FactionsAbsent %q, want none",
				q.FactionsPresent, q.ControllingFaction, q.FactionsAbsent)
		}
	})

	t.Run("row_shows_each_named_faction", func(t *testing.T) {
		// Each argument alone makes a row show the factions the page holds:
		// the service keeps the named ones.
		for name, args := range map[string]map[string]any{
			"present":     {"factions_present": []string{"Example Union"}},
			"controlling": {"controlling_faction": "Mother Gaia"},
		} {
			t.Run(name, func(t *testing.T) {
				args["reference_system"] = "Sol"
				cs, _ := connect(t, &fakeSearcher{systemPage: factionPage()}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findSystems, args))
				var names []any
				for _, f := range firstRowFactions(t, got) {
					names = append(names, f["name"])
				}
				if want := []any{"Mother Gaia", "Example Union"}; !reflect.DeepEqual(names, want) {
					t.Errorf("the row shows the factions %v, want %v", names, want)
				}
			})
		}
		// A blank controlling_faction names none, so the row shows none.
		cs, _ := connect(t, &fakeSearcher{systemPage: factionPage()}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "controlling_faction": "  "}))
		if f, ok := got["systems"].([]any)[0].(map[string]any)["factions"]; ok {
			t.Errorf("a search with a blank controlling_faction shows factions: %v", f)
		}
	})

	t.Run("entry_fields", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{systemPage: factionPage()}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "factions_present": []string{"Mother Gaia"}}))
		want := []map[string]any{
			{
				"name": "Mother Gaia", "state": "None", "influence_percent": 29.7,
				"government": "Democracy", "allegiance": "federation", "controls_system": true,
			},
			{
				// No government, an allegiance the server does not know, and
				// not the controlling faction: none of the three is shown.
				"name": "Example Union", "state": "Expansion", "active_states": []any{"Expansion"}, "influence_percent": 21.0,
			},
		}
		if f := firstRowFactions(t, got); !reflect.DeepEqual(f, want) {
			t.Errorf("the row's factions are\n%v\nwant\n%v", f, want)
		}
		// A faction in an asked state carries the three properties too.
		p := factionPage()
		p.Systems[0].Factions = p.Systems[0].Factions[:1]
		p.Systems[0].Factions[0].State = "Boom"
		cs, _ = connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got = mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "faction_states": []string{"Boom"}}))
		f := firstRowFactions(t, got)[0]
		for _, key := range []string{"government", "allegiance", "controls_system"} {
			if _, ok := f[key]; !ok {
				t.Errorf("a faction in an asked state has no %s: %v", key, f)
			}
		}
	})

	t.Run("no_pending_or_recovering_in_a_row", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{systemPage: factionPage()}, fixedNow)
		tool := listedToolNamed(t, cs, findSystems)
		for prop := range schemaTexts(t, tool.OutputSchema) {
			if strings.Contains(prop, "pending") || strings.Contains(prop, "recovering") {
				t.Errorf("the output schema of find_systems has %s, which only system_factions shows", prop)
			}
		}
		text, _ := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "factions_present": []string{"Mother Gaia"}}))
		for _, unwanted := range []string{"pending", "recovering", `"War"`} {
			if strings.Contains(text, unwanted) {
				t.Errorf("the answer holds %s: %s", unwanted, text)
			}
		}
	})

	// The answer of a search with factions_absent: the counts, total as
	// Spansh gave it, next_page following the rows Spansh returned, and the
	// hint that says what the page looked at and whether Spansh's answer goes
	// on.
	t.Run("absent_counts_and_hint", func(t *testing.T) {
		got := absentAnswer(t, absentPage(51, false, 0, 3, 3, 1))
		want := map[string]any{"systems_scanned": 3.0, "systems_dropped": 1.0, "total": 51.0, "next_page": 1.0, "hint": absentNextText(3, 1)}
		absentFieldsAre(t, got, want, 2)
		// Spansh returned no row: the hint is an empty page's, and the
		// counts are still shown, as 0.
		got = absentAnswer(t, absentPage(0, false, 0, 3, 0, 0))
		absentFieldsAre(t, got, map[string]any{"systems_scanned": 0.0, "systems_dropped": 0.0, "total": 0.0, "next_page": nil}, 0)
		hint, _ := got["hint"].(string)
		if !strings.HasPrefix(hint, "No system matched this search from Sol.") || strings.Contains(hint, "factions_absent") {
			t.Errorf("hint %q, want an empty page's, which suggests nothing for factions_absent", hint)
		}
	})
	t.Run("absent_whole_page_left_out", func(t *testing.T) {
		// Every row of the page was left out: no row, and still the page
		// to ask for next, and no word of a search that found nothing.
		got := absentAnswer(t, absentPage(51, false, 0, 3, 3, 3))
		absentFieldsAre(t, got, map[string]any{"systems_scanned": 3.0, "systems_dropped": 3.0, "total": 51.0, "next_page": 1.0, "hint": absentNextText(3, 3)}, 0)
		if rows, ok := got["systems"].([]any); !ok || len(rows) != 0 {
			t.Errorf("systems = %v, want an empty list", got["systems"])
		}
	})
	t.Run("absent_last_page", func(t *testing.T) {
		got := absentAnswer(t, absentPage(5, false, 1, 3, 2, 1))
		want := map[string]any{"systems_scanned": 2.0, "systems_dropped": 1.0, "total": 5.0, "next_page": nil,
			"hint": "This page looked at 2 systems of Spansh's answer and left out 1 that hold a faction named in factions_absent. " +
				"total counts the systems before any was left out. The scan reached the end of Spansh's answer for this search."}
		absentFieldsAre(t, got, want, 1)
	})
	t.Run("absent_next_page_follows_the_scan", func(t *testing.T) {
		// Spansh stopped counting at 3, and its page was full: the page
		// shows one row, and next_page follows the three Spansh returned.
		got := absentAnswer(t, absentPage(3, true, 0, 3, 3, 2))
		absentFieldsAre(t, got, map[string]any{"systems_scanned": 3.0, "systems_dropped": 2.0, "next_page": 1.0, "hint": absentNextText(3, 2)}, 1)
		// Spansh's page was not full: its answer ends here, whatever the
		// rows shown.
		got = absentAnswer(t, absentPage(3, true, 0, 3, 2, 0))
		absentFieldsAre(t, got, map[string]any{"next_page": nil}, 2)
	})
	t.Run("no_counts_without_factions_absent", func(t *testing.T) {
		// The service gives a page counts only for a search with absent
		// factions (TestFactionsAbsent holds it), and the tool reads that
		// from the page: a page of a call without factions_absent has none,
		// shows neither count, and its page follows the rows shown.
		p := absentPage(3, true, 0, 3, 3, 2)
		p.Absent = nil
		for name, args := range map[string]map[string]any{
			"no_faction":  {"reference_system": "Sol"},
			"controlling": {"reference_system": "Sol", "controlling_faction": "Mother Gaia"},
		} {
			t.Run(name, func(t *testing.T) {
				cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findSystems, args))
				for _, key := range []string{"systems_scanned", "systems_dropped", "next_page"} {
					if v, ok := got[key]; ok {
						t.Errorf("the answer gives %s %v, want it absent", key, v)
					}
				}
				if hint, _ := got["hint"].(string); strings.Contains(hint, "factions_absent") {
					t.Errorf("hint %q speaks of factions_absent", hint)
				}
			})
		}
	})

	t.Run("zero_results_hint", func(t *testing.T) {
		for _, c := range []struct {
			name             string
			args             map[string]any
			wantHint, noHint []string
		}{
			{"present", map[string]any{"factions_present": []string{"Mother Gaia"}},
				[]string{"leave factions_present out"}, []string{"controlling_faction"}},
			{"controlling", map[string]any{"controlling_faction": "Mother Gaia"},
				[]string{"leave controlling_faction out"}, []string{"factions_present"}},
			{"both", map[string]any{"factions_present": []string{"Sol Workers' Party"}, "controlling_faction": "Mother Gaia"},
				[]string{"leave factions_present out", "leave controlling_faction out"}, nil},
			{"blank_controlling", map[string]any{"controlling_faction": " "},
				nil, []string{"controlling_faction"}},
			// When Spansh returned no row, the absent factions are not the
			// cause: the hint suggests nothing for them.
			{"absent", map[string]any{"factions_absent": []string{"Mother Gaia"}, "factions_present": []string{"Sol Workers' Party"}},
				[]string{"leave factions_present out"}, []string{"factions_absent"}},
		} {
			t.Run(c.name, func(t *testing.T) {
				c.args["reference_system"] = "Sol"
				cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findSystems, c.args))
				hint, _ := got["hint"].(string)
				for _, w := range c.wantHint {
					if !strings.Contains(hint, w) {
						t.Errorf("hint %q does not say %q", hint, w)
					}
				}
				for _, w := range c.noHint {
					if strings.Contains(hint, w) {
						t.Errorf("hint %q names %s, which the search did not use", hint, w)
					}
				}
			})
		}
	})
}

// absentPage is a page of a search with absent factions from Sol: page of
// limit rows, of which Spansh returned scanned and the service left out
// dropped, and Spansh's total.
func absentPage(total int, capped bool, page, limit, scanned, dropped int) search.SystemPage {
	p := search.SystemPage{
		Reference: search.System{Name: "Sol"},
		Total:     total, TotalIsCapped: capped, Page: page, Limit: limit,
		Absent: &search.AbsentScan{Scanned: scanned, Dropped: dropped},
	}
	for i := range scanned - dropped {
		p.Systems = append(p.Systems, search.SystemInfo{Name: fmt.Sprintf("Example %d", i+1), DistanceLY: float64(i + 1), UpdatedAt: fixedNow})
	}
	return p
}

// absentAnswer asks find_systems from Sol, with Mother Gaia absent, for
// the page p's page and limit, and returns the answer.
func absentAnswer(t *testing.T, p search.SystemPage) map[string]any {
	t.Helper()
	cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
	_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
		"reference_system": "Sol", "factions_absent": []string{"Mother Gaia"}, "page": p.Page, "limit": p.Limit,
	}))
	return got
}

// absentFieldsAre checks the answer's own fields named in want, nil for a
// field that must be absent, and that it shows rows rows.
func absentFieldsAre(t *testing.T, got, want map[string]any, rows int) {
	t.Helper()
	for key, w := range want {
		v, ok := got[key]
		switch {
		case w == nil && ok:
			t.Errorf("the answer gives %s %v, want it absent", key, v)
		case w != nil && !reflect.DeepEqual(v, w):
			t.Errorf("the answer gives %s %#v, want %#v", key, v, w)
		}
	}
	if list, _ := got["systems"].([]any); len(list) != rows {
		t.Errorf("the answer shows %d rows, want %d", len(list), rows)
	}
}

// absentNextText is the hint of a page of a search with factions_absent
// after which Spansh's answer goes on.
func absentNextText(scanned, dropped int) string {
	return fmt.Sprintf("This page looked at %d systems of Spansh's answer and left out %d that hold a faction named in factions_absent. "+
		"total counts the systems before any was left out. "+
		"The scan stopped at the end of this page and says nothing of the systems after it: ask for next_page to go on.", scanned, dropped)
}

// firstRowFactions returns the factions of the first row of an answer of
// find_systems.
func firstRowFactions(t *testing.T, got map[string]any) []map[string]any {
	t.Helper()
	rows, _ := got["systems"].([]any)
	if len(rows) == 0 {
		t.Fatalf("the answer has no row: %v", got)
	}
	list, _ := rows[0].(map[string]any)["factions"].([]any)
	if len(list) == 0 {
		t.Fatalf("the first row shows no faction: %v", rows[0])
	}
	var out []map[string]any
	for _, f := range list {
		m, _ := f.(map[string]any)
		out = append(out, m)
	}
	return out
}

// TestFindStationsByControllingFaction checks controlling_faction of
// find_stations: it reaches the query as the caller wrote it; every row
// gives what Spansh names as controlling the station, or nothing when Spansh
// names nothing; and a search that found nothing suggests leaving it out.
func TestFindStationsByControllingFaction(t *testing.T) {
	t.Run("query", func(t *testing.T) {
		fake := &fakeSearcher{page: solPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "controlling_faction": "mother gaia"}))
		q := fake.lastQuery(t)
		if q.ControllingFaction != "mother gaia" {
			t.Errorf("ControllingFaction = %q, want the name as typed", q.ControllingFaction)
		}
		if q.FactionSpellings != nil {
			t.Errorf("FactionSpellings = %v, want none: only the service fills them in", q.FactionSpellings)
		}
	})

	t.Run("row_names_what_controls", func(t *testing.T) {
		p := solPage()
		base := p.Stations[0]
		p.Stations = nil
		for _, controller := range []string{"Mother Gaia", "FleetCarrier", ""} {
			st := base
			st.ControllingFaction = controller
			p.Stations = append(p.Stations, st)
		}
		// Whatever the call asks for, a row names what Spansh says.
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol"}))
		rows, _ := got["stations"].([]any)
		if len(rows) != 3 {
			t.Fatalf("the answer has %d rows, want 3", len(rows))
		}
		for i, want := range []any{"Mother Gaia", "FleetCarrier", nil} {
			v, ok := rows[i].(map[string]any)["controlling_faction"]
			if want == nil && ok {
				t.Errorf("row %d gives controlling_faction %v, want it absent: Spansh names none", i, v)
			}
			if want != nil && v != want {
				t.Errorf("row %d gives controlling_faction %v, want %v", i, v, want)
			}
		}
	})

	t.Run("zero_results_hint", func(t *testing.T) {
		for _, c := range []struct {
			name    string
			faction string
			want    bool
		}{
			{"named", "Mother Gaia", true},
			{"blank", "  ", false},
		} {
			t.Run(c.name, func(t *testing.T) {
				cs, _ := connect(t, &fakeSearcher{page: search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}}, fixedNow)
				_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "controlling_faction": c.faction}))
				hint, _ := got["hint"].(string)
				if says := strings.Contains(hint, "leave controlling_faction out"); says != c.want {
					t.Errorf("hint %q says to leave controlling_faction out: %t, want %t", hint, says, c.want)
				}
			})
		}
	})
}

// TestFactionNameTexts checks that the schema text of every argument that
// names a minor faction ends with the same run of words on how the name is
// read, which promises "ignoring case" and no more, and that the 2 of
// factions_present is search.MaxFactions.
func TestFactionNameTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, a := range factionArgs {
		t.Run(a.tool+"/"+a.prop, func(t *testing.T) {
			d, ok := propertyDescription(t, listedToolNamed(t, cs, a.tool), a.prop)
			if !ok {
				t.Fatalf("%s has no %s", a.tool, a.prop)
			}
			if want := a.start + factionNameRead; d != want {
				t.Errorf("the text of %s is\n%q\nwant\n%q", a.prop, d, want)
			}
			if strings.Contains(d, matchedWords) {
				t.Errorf("the text of %s promises %q, and a faction's name is matched against a lookup's names: %q", a.prop, matchedWords, d)
			}
		})
	}
}

// TestUnknownFactionWording checks the text of a minor faction's name that
// Spansh does not know, with the lookup's closest names and with none: it
// names the faction as typed, says that the lookup offers no such name and
// that no system lists a faction named exactly so, and never says that no
// search was made, since the search for the name as typed may have been.
func TestUnknownFactionWording(t *testing.T) {
	for _, c := range []struct {
		name string
		tool string
		args map[string]any
		err  *search.UnknownNameError
		want string
	}{
		{
			name: "closest_names",
			tool: findSystems,
			args: map[string]any{"reference_system": "Sol", "factions_present": []string{"Mother Gaya"}},
			err: &search.UnknownNameError{Vocabulary: search.VocabFaction, Name: "Mother Gaya",
				Suggestions: []string{"Mother Gaia", "Example Gaya Union", "Example Two", "Example Three", "Example Four", "Example Five"}},
			want: `No minor faction is named "Mother Gaya" in Spansh's data: its name lookup offers no such name, and no system lists a faction named exactly so. ` +
				`The closest names the lookup offers are: "Mother Gaia", "Example Gaya Union", "Example Two", "Example Three", "Example Four". ` +
				`If one of them is the faction the user meant, call again with that name; otherwise check the name with the user, ` +
				`and write it exactly as the game spells it, capitals included.`,
		},
		{
			name: "no_names",
			tool: findStations,
			args: map[string]any{"reference_system": "Sol", "controlling_faction": "zzzqqqx"},
			err:  &search.UnknownNameError{Vocabulary: search.VocabFaction, Name: "zzzqqqx"},
			want: `No minor faction is named "zzzqqqx" in Spansh's data: its name lookup offers no similar name, and no system lists a faction named exactly so. ` +
				`Check the name with the user and call again, writing it exactly as the game spells it, capitals included.`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			res := callTool(t, cs, c.tool, c.args)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			got := mcptest.OnlyText(t, res)
			if got != c.want {
				t.Errorf("text = %q\nwant   %q", got, c.want)
			}
			if strings.Contains(got, "No search was made") {
				t.Errorf("the text says no search was made: %q", got)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
				t.Errorf("log lines = %v, want one at info level", recs)
			}
		})
	}
}

// The fixed texts of contract 6 that TestFactionTextsOfTheTools holds for
// find_systems and find_stations, word for word.
var (
	findSystemsFactionSentences = []string{
		"systems where a minor faction is in a given state such as Boom or Civil War or has a given influence, systems a named minor faction is in, is absent from or controls, systems of a given allegiance, security level, government or primary economy, ",
		"Several values in one list mean any of them, apart from factions_present and factions_absent; different properties must all hold. ",
		fmt.Sprintf("A row lists at most %d factions: those named in factions_present, the one controlling_faction names, or, with none named, those that meet the faction filters, "+
			"each with at most %d of its active states, the asked ones kept; factions_omitted counts the rest of those. ",
			search.MaxFactions, search.MaxActiveStates),
		"A faction state is matched against each faction's main state, and one faction, one asked for by name if any, must meet every faction filter but the names. ",
		"; system_factions lists all the factions of one system. ",
	}
	findStationsFactionSentences = "controlling_faction finds the stations a named minor faction controls, and the faction's name is sent to Spansh. " +
		"A row gives controlling_faction when Spansh names what controls the station: most often a minor faction, " +
		"and it can be a name that is no faction of the station's system, such as the word FleetCarrier on a fleet carrier. " +
		"Spansh cannot search stations by the factions present in their system: " +
		"to leave out the systems a faction is in, search find_systems with factions_absent, then find_stations inside a system it returns. "
)

// testFindSystemsFactionTexts is TestFactionTextsOfTheTools for
// find_systems: the replacements of the description, each once, and the
// texts of a row's factions.
func testFindSystemsFactionTexts(t *testing.T, cs *mcp.ClientSession) {
	tool := listedToolNamed(t, cs, findSystems)
	for _, want := range findSystemsFactionSentences {
		if n := strings.Count(tool.Description, want); n != 1 {
			t.Errorf("the description holds %q %d times, want once", want, n)
		}
	}
	texts := schemaTexts(t, tool.OutputSchema)
	for prop, want := range map[string]string{
		"systems.factions": "The system's factions the search asked about: each one named in factions_present and the one controlling_faction names. " +
			"When the call names neither, those that meet the faction filters; when it names one, no other faction is listed, though others may meet them, " +
			"and system_factions lists them all. " +
			"When more meet them than fit, those whose main state was asked for are kept before those in it only as an active state, " +
			"then those of more influence. Absent when the search asked about no faction.",
		"systems.factions.government":      "Spansh's name for the faction's government. Absent when Spansh gives none.",
		"systems.factions.allegiance":      "The faction's allegiance, as the allegiance argument of find_systems names it. Absent when Spansh gives none, or one this server does not know.",
		"systems.factions.controls_system": "True when this faction is the system's controlling faction. Absent when it is not.",
		"systems.factions_omitted": "How many more of the system's factions meet the faction filters, left out to keep the answer short. Absent when none was left out, " +
			"and when the call names a faction as present or in control: the others are then not counted.",
		"total":           "How many systems matched the filters Spansh applied. With factions_absent it is counted before the server left any system out.",
		"systems_scanned": "Present only with factions_absent: how many systems of Spansh's answer this page looked at.",
		"systems_dropped": "Present only with factions_absent: how many of the systems this page looked at hold a faction named there and were left out.",
	} {
		if texts[prop] != want {
			t.Errorf("the text of %s is %q, want %q", prop, texts[prop], want)
		}
	}
}

// testFindStationsFactionTexts is TestFactionTextsOfTheTools for
// find_stations: the sentences that took the place of the blind test's, once,
// and the text of a row's controlling_faction.
func testFindStationsFactionTexts(t *testing.T, cs *mcp.ClientSession) {
	tool := listedToolNamed(t, cs, findStations)
	if n := strings.Count(tool.Description, findStationsFactionSentences); n != 1 {
		t.Errorf("the description holds the sentences on controlling_faction %d times, want once: %q", n, tool.Description)
	}
	want := "What Spansh names as controlling the station: most often a minor faction, and it can be a name that is no faction of the station's system, " +
		"such as the word FleetCarrier on a fleet carrier. Absent when Spansh gives none."
	if got := schemaTexts(t, tool.OutputSchema)["stations.controlling_faction"]; got != want {
		t.Errorf("the text of a row's controlling_faction is %q, want %q", got, want)
	}
}

// testNoRemovedServiceInFactionTexts is TestFactionTextsOfTheTools' check
// that no text this plan added names Interstellar Factors, which the game's
// update 4.5.0.0 removed: no faction text of the three tools, and no
// sentence of their descriptions on factions. find_stations keeps the one
// sentence it already had on the removal.
func testNoRemovedServiceInFactionTexts(t *testing.T, cs *mcp.ClientSession) {
	const removed = "Interstellar Factors"
	var texts []string
	texts = append(texts, findSystemsFactionSentences...)
	texts = append(texts, findStationsFactionSentences, factionNameRead, listedToolNamed(t, cs, systemFactions).Description)
	for _, name := range []string{findSystems, findStations, systemFactions} {
		tool := listedToolNamed(t, cs, name)
		for _, m := range []map[string]string{propertyTexts(t, tool), schemaTexts(t, tool.OutputSchema)} {
			for prop, text := range m {
				if strings.Contains(prop, "faction") {
					texts = append(texts, text)
				}
			}
		}
		if n, want := strings.Count(tool.Description, removed), map[bool]int{true: 1}[name == findStations]; n != want {
			t.Errorf("the description of %s names %s %d times, want %d", name, removed, n, want)
		}
	}
	for _, text := range texts {
		if strings.Contains(strings.ToLower(text), strings.ToLower(removed)) {
			t.Errorf("a faction text names %s: %q", removed, text)
		}
	}
	if !slices.ContainsFunc(texts, func(s string) bool { return strings.Contains(s, "controlling_faction") }) {
		t.Error("the check read no faction text")
	}
}
