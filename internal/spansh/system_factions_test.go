package spansh

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// systemFactionsGolden is the golden body, and the answer, of the minor
// factions of Sol: the system search kept inside Sol with a page of one row.
const systemFactionsGolden = "system_factions_sol"

// TestSystemFactionsThroughTheAdapter runs search.Service.SystemFactions for
// Sol through the adapter against the replay server, which fails the test
// when the request body differs from its golden file. The recorded row must
// decode and pass verification, and the answer must hold every faction of
// the recorded row, by influence, each with every state of its lists, the
// controlling faction among them, and the record's updated_at.
func TestSystemFactionsThroughTheAdapter(t *testing.T) {
	r := newReplay(t)
	got, err := r.svc.SystemFactions(context.Background(), "Sol")
	if err != nil {
		t.Fatalf("SystemFactions: %v", err)
	}
	if n := r.srv.RequestsTo(systemSearchPath); n != 1 {
		t.Errorf("%d searches sent, want 1", n)
	}
	if n := r.srv.RequestsTo(systemLookupPath); n != 1 {
		t.Errorf("%d system lookups sent, want 1", n)
	}
	if got.System.Name != "Sol" {
		t.Errorf("System = %+v, want Sol", got.System)
	}

	// The recorded row, read here apart from the decoder.
	var recorded struct {
		Results []struct {
			Controlling string    `json:"controlling_minor_faction"`
			UpdatedAt   time.Time `json:"updated_at"`
			Factions    []struct {
				Name    string   `json:"name"`
				Pending []string `json:"pending_states"`
			} `json:"minor_faction_presences"`
		} `json:"results"`
	}
	if err := json.Unmarshal(readFile(t, "responses/system_search/"+systemFactionsGolden+".json"), &recorded); err != nil {
		t.Fatal(err)
	}
	if len(recorded.Results) != 1 {
		t.Fatalf("the recorded answer has %d rows, want Sol's one", len(recorded.Results))
	}
	row := recorded.Results[0]
	if len(got.Factions) != len(row.Factions) || len(got.Factions) == 0 {
		t.Errorf("%d factions, want every one of the %d recorded", len(got.Factions), len(row.Factions))
	}
	for _, f := range row.Factions {
		i := slices.IndexFunc(got.Factions, func(g search.FactionPresence) bool { return g.Name == f.Name })
		if i < 0 {
			t.Errorf("the recorded faction %q is not in the answer", f.Name)
			continue
		}
		if !slices.Equal(got.Factions[i].PendingStates, f.Pending) {
			t.Errorf("%s's pending states = %q, want the recorded %q", f.Name, got.Factions[i].PendingStates, f.Pending)
		}
	}
	if !slices.IsSortedFunc(got.Factions, func(a, b search.FactionPresence) int { return cmp.Compare(b.Influence, a.Influence) }) {
		t.Errorf("the factions are not by influence, the highest first: %+v", got.Factions)
	}
	if got.ControllingFaction == "" || got.ControllingFaction != row.Controlling {
		t.Errorf("ControllingFaction = %q, want the recorded %q", got.ControllingFaction, row.Controlling)
	}
	controls := 0
	for _, f := range got.Factions {
		if got.ControlledBy(f) {
			controls++
		}
	}
	if controls != 1 {
		t.Errorf("%d factions control the system, want exactly one", controls)
	}
	if !got.UpdatedAt.Equal(row.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want the record's %v", got.UpdatedAt, row.UpdatedAt)
	}
	// A pending state is read: the recording holds one.
	if !slices.ContainsFunc(got.Factions, func(f search.FactionPresence) bool { return len(f.PendingStates) > 0 }) {
		t.Error("no faction has a pending state; the recording holds one, so the test proves nothing of them")
	}

	t.Run("an_ignored_filter_is_caught", func(t *testing.T) {
		// Spansh ignoring the name filter answers with the system nearest
		// the reference, which need not be Sol itself: here the junk system
		// Test, 1 ly from Sol. It is a contract error, with no answer.
		r := newReplay(t)
		r.answerSystemSearch(t, systemFactionsGolden, file(200, "system_search/empty_system.json"))
		got, err := r.svc.SystemFactions(context.Background(), "Sol")
		ce := asContract(t, err)
		wantDetail(t, ce, `only the reference system "Sol" was asked for`)
		if got.Factions != nil || got.System.Name != "" {
			t.Errorf("an answer came with the error: %+v", got)
		}
	})
}
