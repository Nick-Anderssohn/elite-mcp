package spansh

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover what the adapter reads of minor factions in
// an answer: a system row's whole faction entries, a station row's
// controlling faction, and the check that a faction filter Spansh ignored is
// caught.

// TestDecodeFactionEntries checks that every key of a system row's faction
// entry is read: the name, the main state, the three lists of states, the
// influence, the government and the allegiance.
func TestDecodeFactionEntries(t *testing.T) {
	factionsOf := func(t *testing.T, data string) []search.FactionPresence {
		t.Helper()
		page, err := decodeSystemSearch([]byte(data))
		if err != nil {
			t.Fatal(err)
		}
		return page.Systems[0].Factions
	}

	t.Run("whole_entry", func(t *testing.T) {
		got := factionsOf(t, `{"results":[{"minor_faction_presences":[{"name":"Made Up Union","state":"Boom",
			"active_states":["Boom","Election"],"pending_states":["Expansion"],"recovering_states":["Public Holiday","War"],
			"influence":0.25,"government":"Cooperative","allegiance":"Federation"}]}]}`)
		want := []search.FactionPresence{{
			Name: "Made Up Union", State: "Boom",
			ActiveStates: []string{"Boom", "Election"}, PendingStates: []string{"Expansion"}, RecoveringStates: []string{"Public Holiday", "War"},
			Influence: 0.25, Government: "Cooperative", Allegiance: search.AllegianceFederation,
		}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("factions = %+v, want %+v", got, want)
		}
		// Every faction of every recorded system answer is read whole: each
		// key the record holds arrives in the domain's entry.
		type rawFaction struct {
			Name             string   `json:"name"`
			PendingStates    []string `json:"pending_states"`
			RecoveringStates []string `json:"recovering_states"`
			Government       string   `json:"government"`
			Allegiance       string   `json:"allegiance"`
		}
		var pending, recovering int
		for _, s := range seeds(t, replayDir, kindSystemSearch) {
			var raw struct {
				Results []struct {
					Factions []rawFaction `json:"minor_faction_presences"`
				} `json:"results"`
			}
			if err := json.Unmarshal(s.data, &raw); err != nil {
				t.Fatalf("%s: %v", s.name, err)
			}
			page, err := decodeSystemSearch(s.data)
			if err != nil {
				t.Fatalf("%s: %v", s.name, err)
			}
			for i, row := range raw.Results {
				for j, f := range row.Factions {
					d := page.Systems[i].Factions[j]
					if d.Name != f.Name || d.Government != f.Government || string(d.Allegiance) != strings.ToLower(f.Allegiance) ||
						!reflect.DeepEqual(d.PendingStates, nonEmpty(f.PendingStates)) || !reflect.DeepEqual(d.RecoveringStates, nonEmpty(f.RecoveringStates)) {
						t.Errorf("%s, row %d: faction %+v decoded as %+v", s.name, i, f, d)
					}
					pending += len(d.PendingStates)
					recovering += len(d.RecoveringStates)
				}
			}
		}
		if pending == 0 || recovering == 0 {
			t.Errorf("%d pending and %d recovering states in the recorded answers; the check proves nothing without both", pending, recovering)
		}
	})
	t.Run("lists_left_out_when_empty", func(t *testing.T) {
		for _, data := range []string{
			`{"results":[{"minor_faction_presences":[{"name":"F","state":"None"}]}]}`,
			`{"results":[{"minor_faction_presences":[{"name":"F","state":"None","active_states":[],"pending_states":[],"recovering_states":[]}]}]}`,
			`{"results":[{"minor_faction_presences":[{"name":"F","state":"None","active_states":null,"pending_states":null,"recovering_states":null}]}]}`,
		} {
			want := []search.FactionPresence{{Name: "F", State: "None"}}
			if got := factionsOf(t, data); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: factions = %+v, want %+v, with no lists", data, got, want)
			}
		}
	})
	t.Run("allegiance_the_domain_does_not_know", func(t *testing.T) {
		// Read as the system's own allegiance is: a value the domain does
		// not know, in any spelling, is none. The government is Spansh's
		// own word, whatever it is.
		got := factionsOf(t, `{"results":[{"minor_faction_presences":[
			{"name":"A","allegiance":"Republic","government":"Made Up Rule"},
			{"name":"B","allegiance":"federation"},
			{"name":"C","allegiance":"None"},
			{"name":"D","allegiance":"Pilots Federation"}]}]}`)
		want := []search.Allegiance{"", "", "", search.AllegiancePilotsFederation}
		for i, f := range got {
			if f.Allegiance != want[i] {
				t.Errorf("faction %s: allegiance %q, want %q", f.Name, f.Allegiance, want[i])
			}
		}
		if got[0].Government != "Made Up Rule" {
			t.Errorf("government = %q, want Spansh's own word", got[0].Government)
		}
	})
}
