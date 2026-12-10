package statetools

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// TestKindsOfUnknownEngineeringListed checks how the descriptions list the
// kinds whose engineering is not known: as a sentence lists names, those of
// one update together and each update once, in gamedata's order; and that
// the error of a plan entry of one names its kind and update for the log.
func TestKindsOfUnknownEngineeringListed(t *testing.T) {
	t.Run("and_list", func(t *testing.T) {
		for _, c := range []struct {
			names []string
			want  string
		}{
			{nil, ""},
			{[]string{"a"}, "a"},
			{[]string{"a", "b"}, "a and b"},
			{[]string{"a", "b", "c"}, "a, b and c"},
		} {
			if got := andList(c.names); got != c.want {
				t.Errorf("andList(%q) = %q, want %q", c.names, got, c.want)
			}
		}
	})

	t.Run("by_update", func(t *testing.T) {
		var updates []string
		names := map[string][]string{}
		for _, g := range gamedata.KindsOfUnknownEngineering() {
			u, _ := gamedata.EngineeringNotKnown(g)
			if _, ok := names[u]; !ok {
				updates = append(updates, u)
			}
			names[u] = append(names[u], "the "+g.Name())
		}
		if len(updates) == 0 {
			t.Fatal("gamedata holds no kind whose engineering is not known; the test needs one")
		}
		var want []string
		for _, u := range updates {
			want = append(want, andList(names[u])+", added in the game's update "+u)
		}
		if got := kindsOfUnknownEngineeringListed(); got != strings.Join(want, "; ") {
			t.Errorf("kindsOfUnknownEngineeringListed() = %q, want %q", got, strings.Join(want, "; "))
		}
		if got := kindsOfUnknownEngineeringListed(); strings.Count(got, "added in the game's update") != len(updates) {
			t.Errorf("kindsOfUnknownEngineeringListed() = %q, want each of the updates %q once", got, updates)
		}
	})

	t.Run("error_for_the_log", func(t *testing.T) {
		g := gamedata.KindsOfUnknownEngineering()[0]
		err := unknownEngineeringOf(g)
		u, _ := gamedata.EngineeringNotKnown(g)
		if err == nil || !strings.Contains(err.Error(), string(g)) || !strings.Contains(err.Error(), u) {
			t.Errorf("unknownEngineeringOf(%q) = %v, want an error naming the kind and %s", g, err, u)
		}
		if err := unknownEngineeringOf("frame_shift_drive"); err != nil {
			t.Errorf("unknownEngineeringOf(frame_shift_drive) = %v, want nil", err)
		}
	})
}
