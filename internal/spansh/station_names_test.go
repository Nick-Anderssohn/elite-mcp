package spansh

import (
	"context"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// TestFindStationNames checks the station name lookup against the recorded
// answers: what it decodes, the request it sends, that its answers are not
// kept, and how a failure is reported.
func TestFindStationNames(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, given string
		want        []string
	}{
		{"found", "jameson memorial", []string{"Jameson Memorial", "Example Memorial", "Example Base"}},
		{"repeated_name", "example station", []string{"Example Station", "Example Station", "Example Port"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newReplay(t)
			got, err := r.client.FindStationNames(ctx, tc.given)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("names = %q, want %q, in the lookup's order", got, tc.want)
			}
		})
	}
	t.Run("none", func(t *testing.T) {
		r := newReplay(t)
		got, err := r.client.FindStationNames(ctx, "zzzqqqx")
		if err != nil || len(got) != 0 {
			t.Errorf("FindStationNames = %q, %v; want no names and no error", got, err)
		}
		// An answer with no values key, or with null values, is no names too:
		// unlike a value list, an empty lookup is not a broken answer.
		for _, answer := range []string{`{"min_max": []}`, `{"min_max": [], "values": null}`, `{}`} {
			names, err := decodeStationNames([]byte(answer))
			if err != nil || len(names) != 0 {
				t.Errorf("%s decodes to %q, %v; want no names and no error", answer, names, err)
			}
		}
	})
	t.Run("broken_answer", func(t *testing.T) {
		for _, answer := range []string{`{"values": {"name": []}}`, `{"values": [1, 2]}`, `[`} {
			_, err := decodeStationNames([]byte(answer))
			wantDetail(t, asContract(t, err), "station name lookup")
		}
	})
	t.Run("request", func(t *testing.T) {
		r := newReplay(t)
		// The name holds characters a query must escape: a space, an
		// ampersand and a plus. Sent unescaped, the server would read another
		// name, find no answer for it and fail the test.
		const given = "Example & Co+1"
		r.answerGet(t, stationNameLookupPath, "q=Example%20%26%20Co%2B1", file(200, "station_names/none.json"))
		if _, err := r.client.FindStationNames(ctx, given); err != nil {
			t.Fatal(err)
		}
		if n := r.srv.RequestsTo(stationNameLookupPath); n != 1 || r.srv.Requests() != 1 {
			t.Errorf("%d lookups of %d requests, want the one lookup", n, r.srv.Requests())
		}
		if stationNameLookupPath != "/api/stations/field_values/name" {
			t.Errorf("the lookup is sent to %s", stationNameLookupPath)
		}
	})
	t.Run("not_kept", func(t *testing.T) {
		r := newReplay(t)
		for range 2 {
			if _, err := r.client.FindStationNames(ctx, "jameson memorial"); err != nil {
				t.Fatal(err)
			}
		}
		if n := r.srv.RequestsTo(stationNameLookupPath); n != 2 {
			t.Errorf("%d lookups for two calls, want 2: a lookup's answer is not kept", n)
		}
	})
	t.Run("unreachable", func(t *testing.T) {
		r := newReplay(t)
		r.srv.Close()
		names, err := r.client.FindStationNames(ctx, "jameson memorial")
		asUnavailable(t, err)
		if names != nil {
			t.Errorf("names = %q with the error, want none", names)
		}
	})
	t.Run("server_error", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, stationNameLookupPath, "q=jameson%20memorial",
			spanshtest.Answer{Status: 503}, spanshtest.Answer{Status: 503})
		_, err := r.client.FindStationNames(ctx, "jameson memorial")
		if !asUnavailable(t, err).RetryLater {
			t.Error("a 503 is not marked worth trying later")
		}
	})
}
