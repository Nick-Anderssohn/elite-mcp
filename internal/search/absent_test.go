package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestFactionsAbsent checks the minor factions a system search asks to be
// absent: the source has no filter for them, so the service hands it the
// query without them, verifies the page, and then leaves out every row that
// lists one, counting the rows it looked at and those it left out.
func TestFactionsAbsent(t *testing.T) {
	ctx := context.Background()
	lookups := map[string][]string{
		"Mother Gaia": {"Mother Gaia"}, "mother gaia": {"Mother Gaia"},
		"Sol Workers' Party": {"Sol Workers' Party"},
		"Example Union":      {"Example Union", "EXAMPLE UNION"},
		"example union":      {"Example Union", "EXAMPLE UNION"},
	}
	// page is three rows of a page of 3 from a search whose total is 51: the
	// first and the last list Mother Gaia.
	page := func() search.SystemPage {
		p := factionPage(
			factionRow(1, 0, "Mother Gaia", "Mother Gaia", "Sol Workers' Party"),
			factionRow(2, 4.38, "Sol Workers' Party", "Sol Workers' Party"),
			factionRow(3, 5.95, "Mother Gaia", "Example Union", "Mother Gaia"),
		)
		p.Total = 51
		return p
	}
	run := func(t *testing.T, p search.SystemPage, q search.SystemQuery) (*fakeSource, search.SystemPage, error) {
		t.Helper()
		src := factionSource(p, lookups)
		q.ReferenceSystem = "Sol"
		if q.Limit == 0 {
			q.Limit = 3
		}
		got, err := search.NewService(src, fixedNow).Systems(ctx, q)
		return src, got, err
	}
	ids := func(p search.SystemPage) []uint64 {
		var out []uint64
		for _, s := range p.Systems {
			out = append(out, s.ID)
		}
		return out
	}

	t.Run("rows_with_the_faction_are_left_out", func(t *testing.T) {
		_, got, err := run(t, page(), search.SystemQuery{FactionsAbsent: []string{"mother gaia"}})
		if err != nil {
			t.Fatal(err)
		}
		if want := []uint64{2}; !slices.Equal(ids(got), want) {
			t.Errorf("rows %v, want %v", ids(got), want)
		}
		// A search that asks about no other faction shows none of a kept row.
		if f := got.Systems[0].Factions; f != nil {
			t.Errorf("kept row shows the factions %+v, want none", f)
		}
	})

	t.Run("looked_at_and_left_out_are_counted", func(t *testing.T) {
		_, got, err := run(t, page(), search.SystemQuery{FactionsAbsent: []string{"Mother Gaia"}, Page: 2})
		if err != nil {
			t.Fatal(err)
		}
		if got.Absent == nil || *got.Absent != (search.AbsentScan{Scanned: 3, Dropped: 2}) {
			t.Errorf("absent %+v; want scanned 3, dropped 2", got.Absent)
		}
		if got.Total != 51 || got.Page != 2 || got.Limit != 3 {
			t.Errorf("total %d, page %d, limit %d; want the source's total 51, page 2, limit 3", got.Total, got.Page, got.Limit)
		}
		// Without absent factions, nothing is counted.
		_, got, err = run(t, page(), search.SystemQuery{})
		if err != nil {
			t.Fatal(err)
		}
		if got.Absent != nil || len(got.Systems) != 3 {
			t.Errorf("absent %+v, %d rows; want none and every row", got.Absent, len(got.Systems))
		}
		// Counts a source sets are not taken.
		p := page()
		p.Absent = &search.AbsentScan{Scanned: 9, Dropped: 9}
		if _, got, err = run(t, p, search.SystemQuery{}); err != nil || got.Absent != nil {
			t.Errorf("absent %+v, error %v; want the service's own: none", got.Absent, err)
		}
		if _, got, err = run(t, p, search.SystemQuery{FactionsAbsent: []string{"Mother Gaia"}}); err != nil ||
			got.Absent == nil || *got.Absent != (search.AbsentScan{Scanned: 3, Dropped: 2}) {
			t.Errorf("absent %+v, error %v; want the service's own: scanned 3, dropped 2", got.Absent, err)
		}
	})

	t.Run("a_whole_page_left_out", func(t *testing.T) {
		p := page()
		p.Systems = slices.Delete(p.Systems, 1, 2)
		_, got, err := run(t, p, search.SystemQuery{FactionsAbsent: []string{"Mother Gaia"}})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Systems) != 0 || got.Absent == nil || *got.Absent != (search.AbsentScan{Scanned: 2, Dropped: 2}) || got.Total != 51 {
			t.Errorf("rows %v, absent %+v, total %d; want none, scanned 2, dropped 2, 51", ids(got), got.Absent, got.Total)
		}
	})

	t.Run("a_system_with_no_faction_is_kept", func(t *testing.T) {
		p := page()
		p.Systems = append(p.Systems, factionRow(4, 6, ""))
		_, got, err := run(t, p, search.SystemQuery{FactionsAbsent: []string{"Mother Gaia"}, Limit: 4})
		if err != nil {
			t.Fatal(err)
		}
		if want := []uint64{2, 4}; !slices.Equal(ids(got), want) {
			t.Errorf("rows %v, want %v", ids(got), want)
		}
	})

	t.Run("any_spelling_leaves_out", func(t *testing.T) {
		p := factionPage(
			factionRow(1, 0, "x", "EXAMPLE UNION"),
			factionRow(2, 1, "x", "Example Union"),
			factionRow(3, 2, "x", "example union"), // no spelling the lookup gave
		)
		_, got, err := run(t, p, search.SystemQuery{FactionsAbsent: []string{"example union"}})
		if err != nil {
			t.Fatal(err)
		}
		if want := []uint64{3}; !slices.Equal(ids(got), want) {
			t.Errorf("rows %v, want %v", ids(got), want)
		}
	})

	t.Run("never_handed_to_the_source", func(t *testing.T) {
		for name, q := range map[string]search.SystemQuery{
			"alone":            {},
			"with_present":     {FactionsPresent: []string{"Sol Workers' Party"}},
			"with_controlling": {ControllingFaction: "Sol Workers' Party", FactionStates: []string{"Boom"}},
		} {
			t.Run(name, func(t *testing.T) {
				p := factionPage(factionRow(2, 4.38, "Sol Workers' Party", "Sol Workers' Party"))
				p.Systems[0].Factions[0].State = "Boom"
				without, _, err := run(t, p, q)
				if err != nil {
					t.Fatal(err)
				}
				q.FactionsAbsent = []string{"Mother Gaia", "Example Union"}
				with, _, err := run(t, p, q)
				if err != nil {
					t.Fatal(err)
				}
				// The search the call asks for is the last; every one before
				// it is a lookup's own.
				a, b := without.systemQueries[len(without.systemQueries)-1], with.systemQueries[len(with.systemQueries)-1]
				if !reflect.DeepEqual(a, b) {
					t.Errorf("handed on with absent factions:\n%+v\nwithout:\n%+v", b, a)
				}
				if b.FactionsAbsent != nil {
					t.Errorf("the source was handed the absent factions %q", b.FactionsAbsent)
				}
				for _, absent := range []string{"Mother Gaia", "Example Union", "EXAMPLE UNION"} {
					for held, spellings := range b.FactionSpellings {
						if held == absent || slices.Contains(spellings, absent) {
							t.Errorf("the source was handed the spellings %q", b.FactionSpellings)
						}
					}
				}
				if n := len(with.systemQueries); n != 1 {
					t.Errorf("%d searches, want the one search of the call", n)
				}
			})
		}
	})

	t.Run("verified_before_the_rows_are_left_out", func(t *testing.T) {
		// The third row is beyond the distance limit: it would be left out
		// for its faction, and still proves the source ignored a filter.
		_, got, err := run(t, page(), search.SystemQuery{FactionsAbsent: []string{"Mother Gaia"}, MaxDistanceLY: 5})
		var ce *search.SourceContractError
		if !errors.As(err, &ce) {
			t.Fatalf("error = %v, want *SourceContractError", err)
		}
		if !reflect.DeepEqual(got, search.SystemPage{}) {
			t.Errorf("page = %+v, want empty", got)
		}
	})

	t.Run("named_both_ways_is_refused", func(t *testing.T) {
		for name, q := range map[string]search.SystemQuery{
			"present":     {FactionsPresent: []string{"Mother Gaia"}, FactionsAbsent: []string{"Sol Workers' Party", "mother gaia"}},
			"controlling": {ControllingFaction: "Mother Gaia", FactionsAbsent: []string{"mother gaia"}},
		} {
			t.Run(name, func(t *testing.T) {
				src, got, err := run(t, page(), q)
				var iq *search.InvalidQueryError
				if !errors.As(err, &iq) {
					t.Fatalf("error = %v, want *InvalidQueryError", err)
				}
				want := search.InvalidQueryError{Field: "FactionsAbsent", Problem: search.ProblemContradicts, Value: "mother gaia"}
				if *iq != want {
					t.Errorf("error = %+v, want %+v", *iq, want)
				}
				if slices.Contains(src.calls, "Systems") || !reflect.DeepEqual(got, search.SystemPage{}) {
					t.Errorf("calls = %q, page = %+v; want no search and an empty page", src.calls, got)
				}
			})
		}
	})
}
