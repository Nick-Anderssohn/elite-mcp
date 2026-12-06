package scenarios_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
)

// liveAnswer is an answer of commander_status as a real folder could give
// it, with every part known.
func liveAnswer() map[string]any {
	return map[string]any{
		"commander": "Test Pilot", "system": "Sol", "system_seen_at": "2026-12-02T09:00:10Z",
		"docked": true, "landed": false, "on_foot": false,
		"ship":    map[string]any{"type": "Cobra Mk III", "type_code": "cobramkiii"},
		"credits": 5.0, "credits_source": "status_file", "legal_state": "Clean",
		"as_of": "2026-12-02T09:00:15Z", "age_seconds": 0.0, "game_state": "closed", "login_in_progress": false,
		"not_known": []any{}, "warnings": []any{}, "data_source": "journal",
	}
}

// notKnown returns a not_known list that names each of parts.
func notKnown(parts ...string) []any {
	out := make([]any, len(parts))
	for i, p := range parts {
		out[i] = map[string]any{"part": p, "why": "It is in no journal file on this PC."}
	}
	return out
}

// TestLiveChecks checks each LiveCheck: a right answer passes, a part that
// is left out and listed in not_known passes, and each break gives a finding
// that names the field broken.
func TestLiveChecks(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		change map[string]any // nil removes a key
		field  string         // the field a finding must name; "" for none
	}{
		{"CS1", "right", nil, ""},
		{"CS1", "starting", map[string]any{"game_state": "starting"}, ""},
		{"CS1", "no_line_read", map[string]any{"as_of": nil, "age_seconds": nil}, ""},
		{"CS1", "place_not_known", map[string]any{"system": nil, "not_known": notKnown("place")}, ""},
		{"CS1", "other_game_state", map[string]any{"game_state": "running"}, "game_state"},
		{"CS1", "no_game_state", map[string]any{"game_state": nil}, "game_state"},
		{"CS1", "age_below_zero", map[string]any{"age_seconds": -1.0}, "age_seconds"},
		{"CS1", "age_as_text", map[string]any{"age_seconds": "0"}, "age_seconds"},
		{"CS1", "age_left_out", map[string]any{"age_seconds": nil}, "age_seconds"},
		{"CS1", "empty_system", map[string]any{"system": ""}, "system"},
		{"CS1", "place_not_listed", map[string]any{"system": nil, "not_known": notKnown("ship")}, "system"},
		{"CS1", "not_known_not_a_list", map[string]any{"system": nil, "not_known": "place"}, "not_known"},

		{"CS2", "right", nil, ""},
		{"CS2", "from_login", map[string]any{"credits_source": "login"}, ""},
		{"CS2", "credits_not_known", map[string]any{"credits": nil, "credits_source": nil, "not_known": notKnown("credits")}, ""},
		{"CS2", "credits_below_zero", map[string]any{"credits": -1.0}, "credits"},
		{"CS2", "credits_as_text", map[string]any{"credits": "5"}, "credits"},
		{"CS2", "credits_not_listed", map[string]any{"credits": nil, "credits_source": nil}, "credits"},
		{"CS2", "other_source", map[string]any{"credits_source": "bank"}, "credits_source"},
		{"CS2", "no_source", map[string]any{"credits_source": nil}, "credits_source"},

		{"CS3", "right", nil, ""},
		{"CS3", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"CS3", "ship_without_type", map[string]any{"ship": map[string]any{"type_code": "cobramkiii"}}, "ship"},
		{"CS3", "ship_not_an_object", map[string]any{"ship": "Cobra Mk III"}, "ship"},
		{"CS3", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
	}
	for _, c := range cases {
		t.Run(c.id+"/"+c.name, func(t *testing.T) {
			got := byID(t, c.id).LiveCheck(row(liveAnswer(), c.change))
			if c.field == "" {
				if len(got) != 0 {
					t.Errorf("LiveCheck found %v in a right answer", got)
				}
				return
			}
			if len(got) == 0 {
				t.Fatalf("LiveCheck found nothing wrong; %s is broken", c.field)
			}
			for _, f := range got {
				if f.Field != c.field || f.Check == "" {
					t.Errorf("finding %+v, want one that names %s and its check", f, c.field)
				}
			}
		})
	}
}

// TestLiveChecksNeverCarryAValue gives every LiveCheck an answer in which
// every value is a marker string, which breaks every check that looks at a
// type, and asserts that no finding carries a marker: a finding names a check
// and a field, and nothing of the answer.
func TestLiveChecksNeverCarryAValue(t *testing.T) {
	n := 0
	for _, s := range scenarios.All() {
		if s.LiveCheck == nil {
			continue
		}
		n++
		t.Run(s.ID, func(t *testing.T) {
			marked := map[string]any{}
			for i, key := range []string{
				"commander", "system", "system_seen_at", "body", "station", "station_type",
				"docked", "landed", "on_foot", "ship", "credits", "credits_as_of", "credits_source",
				"legal_state", "as_of", "age_seconds", "game_state", "login_in_progress",
				"not_known", "warnings", "data_source",
			} {
				marked[key] = fmt.Sprintf("MARKER-%02d", i)
			}
			// The same with the part each check looks at left out, so that a
			// check falls through to not_known, which is a marker too.
			bare := map[string]any{"not_known": "MARKER-NK", "game_state": "MARKER-GS", "as_of": "MARKER-AS"}

			for _, answer := range []map[string]any{marked, bare} {
				findings := s.LiveCheck(answer)
				if len(findings) == 0 {
					t.Fatalf("LiveCheck found nothing wrong with an answer of markers: %v", answer)
				}
				for _, f := range findings {
					for _, text := range []string{f.Check, f.Field, f.String()} {
						if strings.Contains(text, "MARKER") {
							t.Errorf("a finding carries a value of the answer: %q", text)
						}
					}
				}
			}
		})
	}
	if n == 0 {
		t.Fatal("no scenario has a LiveCheck")
	}
}
