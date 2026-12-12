package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The end-to-end tests of the searches that name a minor faction: the real
// server against a replay server. The factions a journal folder of these
// tests names are made up.

// The paths of the Spansh requests a faction's name reaches.
const (
	factionNamesPath  = "/api/systems/field_values/minor_faction_presences/name"
	systemsSearchPath = "/api/systems/search"
)

// journalFactions are the made-up minor factions the place line of
// TestNoJournalFactionReachesSpansh names, the first controlling the system.
var journalFactions = []string{"Example Journal Faction", "Example Second Faction"}

// TestNoJournalFactionReachesSpansh asks system_factions and find_systems,
// with no faction argument, from a journal folder whose player is in Sol and
// whose place line names made-up factions. current_system_politics shows the
// factions are read; the replay server, serving SF1's set, is sent no faction
// lookup and no body but the set's golden ones, which it checks body for
// body. A faction's name that goes to Spansh is an argument the caller
// passed.
func TestNoJournalFactionReachesSpansh(t *testing.T) {
	set, err := scenarios.Set("SF1")
	if err != nil {
		t.Fatal(err)
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, set)
		at := srv.RecordedAt().Add(-10 * time.Minute)
		var factions []journaltest.Faction
		for i, name := range journalFactions {
			factions = append(factions, journaltest.Faction{Name: name, Influence: 0.6 - 0.2*float64(i)})
		}
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1),
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at}.Line(),
			journaltest.LoadGame{At: at}.Line(),
			journaltest.Location{At: at, StarSystem: "Sol", Docked: true, Politics: journaltest.Politics{
				ControllingFaction: journalFactions[0], Factions: factions,
			}}.Line(),
			journaltest.Missions{At: at}.Line(),
		)
		cs, _ := connectFromPlayer(t, srv, f.Dir(), p)

		// The state side reads the made-up factions, and asks Spansh nothing.
		text, _ := mcptest.Answer(t, callTool(t, cs, "current_system_politics", map[string]any{}))
		for _, name := range journalFactions {
			if !strings.Contains(text, name) {
				t.Fatalf("current_system_politics does not show %q, so the folder names no faction: %s", name, text)
			}
		}
		if n := srv.Requests(); n != 0 {
			t.Fatalf("%d requests reached Spansh from a state tool, want none", n)
		}

		for _, c := range []struct {
			tool string
			args map[string]any
		}{
			{"system_factions", map[string]any{}},
			// The one system's own row, which SF1's search is too.
			{"find_systems", map[string]any{"reference_system_only": true, "limit": 1}},
		} {
			text, got := mcptest.Answer(t, callTool(t, cs, c.tool, c.args))
			if !strings.Contains(text, `"Mother Gaia"`) {
				t.Errorf("%s does not answer from SF1's set: %s", c.tool, text)
			}
			if c.tool == "find_systems" {
				if _, ok := got["systems"].([]any)[0].(map[string]any)["factions"]; ok {
					t.Errorf("find_systems with no faction argument shows factions: %s", text)
				}
			}
		}
		if n := srv.RequestsTo(factionNamesPath); n != 0 {
			t.Errorf("%d faction name lookups reached Spansh, want none: no call named a faction", n)
		}
		if n := srv.RequestsTo(systemsSearchPath); n != 2 {
			t.Errorf("%d system searches reached Spansh, want one for each call", n)
		}
		if n, lookups := srv.Requests(), srv.RequestsTo(systemsPath); n != 2+lookups {
			t.Errorf("%d requests reached Spansh, %d of them system lookups; want the two searches and the lookups alone", n, lookups)
		}
	})
}

// TestUnknownFactionEndToEnd checks that a minor faction's name Spansh does
// not know is an error result in the words of an unknown faction, after the
// one lookup that offers no name and the one search for a system where a
// faction of exactly that name is present, which finds none; the search the
// call asked for is not sent.
func TestUnknownFactionEndToEnd(t *testing.T) {
	const unknown = "zzzqqqx"
	want := fmt.Sprintf(`No %s is named %q in Spansh's data: its name lookup offers no similar name, and no system lists a faction named exactly so.`,
		search.VocabFaction, unknown)
	for _, c := range []struct {
		tool       string
		args       map[string]any
		searchPath string // the path of the search the call asked for
	}{
		{"find_systems", map[string]any{"reference_system": "Sol", "factions_present": []string{unknown}}, systemsSearchPath},
		{"find_stations", map[string]any{"reference_system": "Sol", "controlling_faction": unknown}, searchPath},
	} {
		t.Run(c.tool, func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				srv := replay(t, appSet())
				cs, logs := connectTo(t, srv, p)
				text := errorText(t, callTool(t, cs, c.tool, c.args))
				if !strings.HasPrefix(text, want) {
					t.Errorf("the error does not start %q: %s", want, text)
				}
				if strings.Contains(text, "No search was made") {
					t.Errorf("the error says no search was made, and the search for the name as typed was: %s", text)
				}
				if n := srv.RequestsTo(factionNamesPath); n != 1 {
					t.Errorf("the faction name lookup was sent %d times, want 1", n)
				}
				// The one system search is the search for the name as typed,
				// whose body the replay server holds to the set's golden one.
				if n := srv.RequestsTo(systemsSearchPath); n != 1 {
					t.Errorf("%d system searches were sent, want the one for the name as typed", n)
				}
				if c.searchPath == searchPath {
					if n := srv.RequestsTo(searchPath); n != 0 {
						t.Errorf("%d station searches were sent, want none", n)
					}
				}
				calls := logs.ToolCalls(t)
				if len(calls) != 1 || calls[0]["outcome"] != "error" || calls[0]["level"] != "INFO" {
					t.Errorf("tool call log lines = %v, want one error at info level", calls)
				}
			})
		})
	}
}
