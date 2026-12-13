package spansh

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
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

// twoSpellingsQuery is a search from Shinrarta Dezhra for a made-up station
// name carried in two spellings, normalised, as Service hands it to the
// adapter once the lookup returned both.
func twoSpellingsQuery(t *testing.T) search.StationQuery {
	t.Helper()
	q, err := search.StationQuery{
		ReferenceSystem:  "Shinrarta Dezhra",
		StationName:      "Example Port",
		StationSpellings: []string{"Example Port", "EXAMPLE PORT"},
		Limit:            3,
	}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// TestStationNameFilterHoldsEverySpelling checks that the name filter holds
// every spelling of the station name, in the query's order, in one request,
// and that a query with one spelling sends what it sent before.
func TestStationNameFilterHoldsEverySpelling(t *testing.T) {
	ctx := context.Background()
	nameFilter := func(t *testing.T, q search.StationQuery) built {
		t.Helper()
		req, _, err := seededClient(t).stationSearch(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		var b built
		if err := json.Unmarshal(data, &b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	t.Run("every_spelling_in_order", func(t *testing.T) {
		q := twoSpellingsQuery(t)
		q.StationSpellings = []string{"example-port", "Example Port", "EXAMPLE PORT"}
		b := nameFilter(t, q)
		sameJSON(t, b.filter(t, "name"), `{"value":["example-port","Example Port","EXAMPLE PORT"]}`)
		b.onlyFilters(t, "name", "type")
	})
	t.Run("one_spelling_as_before", func(t *testing.T) {
		// A query only Normalize prepared, and one whose list holds its one
		// name, send the one name, as the golden stations_named body holds.
		for _, spellings := range [][]string{nil, {"Jameson Memorial"}} {
			q, err := search.StationQuery{
				ReferenceSystem: "Shinrarta Dezhra", StationName: "Jameson Memorial", StationSpellings: spellings,
			}.Normalize()
			if err != nil {
				t.Fatal(err)
			}
			sameJSON(t, nameFilter(t, q).filter(t, "name"), `{"value":["Jameson Memorial"]}`)
		}
	})
	t.Run("one_request", func(t *testing.T) {
		// The replay server fails the test when the body differs from the
		// golden stations_named_two_spellings body.
		r := newReplay(t)
		q := twoSpellingsQuery(t)
		p, err := r.client.Stations(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		// The only other request is the type list, which every station
		// search checks its values against.
		if n := r.srv.RequestsTo(stationSearchPath); n != 1 || r.srv.Requests() != 2 {
			t.Errorf("%d searches of %d requests, want the one search and the type list", n, r.srv.Requests())
		}
		p.Page, p.Limit = q.Page, q.Limit
		if err := search.VerifyStations(q, p); err != nil {
			t.Errorf("the answer does not pass verification: %v", err)
		}
		var got []string
		for _, s := range p.Stations {
			got = append(got, s.Name)
		}
		if want := []string{"Example Port", "EXAMPLE PORT"}; !slices.Equal(got, want) {
			t.Errorf("stations = %q, want one of each spelling, %q", got, want)
		}
	})
}
