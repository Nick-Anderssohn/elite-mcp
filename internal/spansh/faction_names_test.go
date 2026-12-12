package spansh

import (
	"context"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// TestFindFactionNames checks the minor faction name lookup against the
// recorded answers: what it decodes, the request it sends, that its answers
// are not kept, and how a failure is reported.
func TestFindFactionNames(t *testing.T) {
	ctx := context.Background()
	t.Run("names", func(t *testing.T) {
		for _, tc := range []struct {
			given string
			want  []string
		}{
			// Recorded: the lookup's names in its order, which is not best
			// first in general.
			{"mother gaia", []string{"Mother Gaia", "Independent Fleet of Mothership"}},
			// Written by hand: one name in two spellings, each kept.
			{"example union", []string{"Example Union", "Example Union Party", "EXAMPLE UNION"}},
		} {
			r := newReplay(t)
			got, err := r.client.FindFactionNames(ctx, tc.given)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("names for %q = %q, want %q, in the lookup's order", tc.given, got, tc.want)
			}
		}
	})
	t.Run("none", func(t *testing.T) {
		r := newReplay(t)
		got, err := r.client.FindFactionNames(ctx, "zzzqqqx")
		if err != nil || len(got) != 0 {
			t.Errorf("FindFactionNames = %q, %v; want no names and no error", got, err)
		}
		// An answer with no values, null values, or no or null name list is
		// no names too: unlike a value list, an empty lookup is not a broken
		// answer.
		for _, answer := range []string{`{}`, `{"min_max": {}}`, `{"values": null}`, `{"values": {}}`,
			`{"values": {"name": null, "state": []}}`, `{"values": {"name": []}}`} {
			names, err := decodeFactionNames([]byte(answer))
			if err != nil || len(names) != 0 {
				t.Errorf("%s decodes to %q, %v; want no names and no error", answer, names, err)
			}
		}
	})
	t.Run("broken_answer", func(t *testing.T) {
		for _, answer := range []string{`{"values": ["Mother Gaia"]}`, `{"values": {"name": "Mother Gaia"}}`,
			`{"values": {"name": [1, 2]}}`, `[`} {
			names, err := decodeFactionNames([]byte(answer))
			wantDetail(t, asContract(t, err), "faction name lookup")
			if names != nil {
				t.Errorf("%s gives the names %q with the error", answer, names)
			}
		}
	})
	t.Run("request", func(t *testing.T) {
		r := newReplay(t)
		// The name holds characters a query must escape: a space, an
		// apostrophe, an ampersand and a plus. Sent unescaped, the server
		// would read another name, find no answer for it and fail the test.
		const given = "Example's & Co+1"
		r.answerGet(t, factionNameLookupPath, "q=Example%27s%20%26%20Co%2B1", file(200, "faction_names/none.json"))
		if _, err := r.client.FindFactionNames(ctx, given); err != nil {
			t.Fatal(err)
		}
		if n := r.srv.RequestsTo(factionNameLookupPath); n != 1 || r.srv.Requests() != 1 {
			t.Errorf("%d lookups of %d requests, want the one lookup", n, r.srv.Requests())
		}
		if factionNameLookupPath != "/api/systems/field_values/minor_faction_presences/name" {
			t.Errorf("the lookup is sent to %s", factionNameLookupPath)
		}
	})
	t.Run("not_kept", func(t *testing.T) {
		r := newReplay(t)
		for range 2 {
			if _, err := r.client.FindFactionNames(ctx, "mother gaia"); err != nil {
				t.Fatal(err)
			}
		}
		if n := r.srv.RequestsTo(factionNameLookupPath); n != 2 {
			t.Errorf("%d lookups for two calls, want 2: a lookup's answer is not kept", n)
		}
	})
	t.Run("unreachable", func(t *testing.T) {
		r := newReplay(t)
		r.srv.Close()
		names, err := r.client.FindFactionNames(ctx, "mother gaia")
		asUnavailable(t, err)
		if names != nil {
			t.Errorf("names = %q with the error, want none", names)
		}
	})
	t.Run("server_error", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, factionNameLookupPath, "q=mother%20gaia",
			spanshtest.Answer{Status: 503}, spanshtest.Answer{Status: 503})
		_, err := r.client.FindFactionNames(ctx, "mother gaia")
		if !asUnavailable(t, err).RetryLater {
			t.Error("a 503 is not marked worth trying later")
		}
	})
}
