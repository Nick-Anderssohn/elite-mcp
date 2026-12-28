package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover the order of a system search: its defaults and
// refusals, the check that a page is in it, whether nothing found has a value
// to sort by, and the searches the service makes for itself, which stay nearest
// first. Every system and faction here is made up, Sol apart.

// sorted is an order of a system search.
func sorted(by search.SystemOrder, d search.SortDirection) search.SortOrder[search.SystemOrder] {
	return search.SortOrder[search.SystemOrder]{By: by, Direction: d}
}

// sortedRow is a row at ly light years, sorted by v.
func sortedRow(id uint64, v search.SortValue, ly float64, factions ...string) search.SystemInfo {
	row := factionRow(id, ly, "", factions...)
	row.SortValue = v
	return row
}

// noValue is the value of a row the source has none for.
var noValue search.SortValue

func TestSystemOrderDefaultsAndRefusals(t *testing.T) {
	for _, c := range []struct {
		name  string
		given search.SortOrder[search.SystemOrder]
		want  search.SortOrder[search.SystemOrder]
	}{
		{"nothing_given", sorted("", ""), sorted("distance", "ascending")},
		{"descending_alone", sorted("", search.SortDescending), sorted("distance", "descending")},
		{"distance_with_no_direction", sorted(search.SystemOrderDistance, ""), sorted("distance", "ascending")},
		{"population_ascending", sorted(search.SystemOrderPopulation, search.SortAscending), sorted("population", "ascending")},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := systemSource(search.SystemPage{})
			if _, err := search.NewService(src, fixedNow).Systems(context.Background(),
				search.SystemQuery{ReferenceSystem: "Sol", Sort: c.given}); err != nil {
				t.Fatal(err)
			}
			if len(src.systemQueries) != 1 || src.systemQueries[0].Sort != c.want {
				t.Errorf("the source was asked %+v, want one search in the order %+v", src.systemQueries, c.want)
			}
		})
	}
	for _, c := range []struct {
		name  string
		given search.SortOrder[search.SystemOrder]
		want  search.InvalidQueryError
	}{
		{"population_with_no_direction", sorted(search.SystemOrderPopulation, ""),
			search.InvalidQueryError{Field: "Sort.By", Problem: search.ProblemNeedsDirection, Value: "population", Other: "Sort.Direction"}},
		{"an_unknown_order", sorted("Population", search.SortAscending),
			search.InvalidQueryError{Field: "Sort.By", Problem: search.ProblemNotInSet, Value: "Population"}},
		{"an_unknown_direction", sorted(search.SystemOrderPopulation, "asc"),
			search.InvalidQueryError{Field: "Sort.Direction", Problem: search.ProblemNotInSet, Value: "asc"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := systemSource(search.SystemPage{})
			_, err := search.NewService(src, fixedNow).Systems(context.Background(),
				search.SystemQuery{ReferenceSystem: "Sol", Sort: c.given})
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("error = %v, want *InvalidQueryError", err)
			}
			if *iq != c.want {
				t.Errorf("error = %+v, want %+v", *iq, c.want)
			}
			if len(src.calls) != 0 {
				t.Errorf("calls = %q, want none", src.calls)
			}
		})
	}
	t.Run("only_distance_has_a_direction_of_its_own", func(t *testing.T) {
		for _, by := range search.AllSystemOrders() {
			_, err := search.SystemQuery{ReferenceSystem: "Sol", Sort: sorted(by, "")}.Normalize()
			if refused := err != nil; refused != (by != search.SystemOrderDistance) {
				t.Errorf("%s with no direction: error %v", by, err)
			}
		}
	})
}

func TestSystemOrderIsChecked(t *testing.T) {
	type row struct {
		value search.SortValue
		ly    float64
	}
	number, word := search.SortNumber, search.SortWord
	early := search.SortTime(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	late := search.SortTime(time.Date(2026, 12, 1, 0, 0, 1, 0, time.UTC))
	const up, down = search.SortAscending, search.SortDescending
	for _, c := range []struct {
		name string
		by   search.SystemOrder
		d    search.SortDirection
		rows []row
		want string // in the refusal's detail; empty when the page passes
	}{
		{"descending_passes", "population", down, []row{{number(9), 30}, {number(5), 10}, {number(5), 20}, {noValue, 3}, {noValue, 1}}, ""},
		{"descending_lower_first", "population", down, []row{{number(5), 10}, {number(9), 30}}, "rows 0 and 1 are not in descending order of population: 5 before 9"},
		{"descending_no_value_first", "population", down, []row{{noValue, 3}, {number(9), 30}}, "row 0 has no value to sort by population, and row 1 after it has one: 9"},
		{"descending_equal_farther_first", "population", down, []row{{number(5), 20}, {number(5), 10}}, "rows 0 and 1 are not in order of distance: 20 ly before 10 ly"},
		{"ascending_zero_then_no_value", "population", up, []row{{number(0), 20}, {noValue, 10}}, ""},
		{"ascending_no_value_then_zero", "population", up, []row{{noValue, 10}, {number(0), 20}}, "row 0 has no value to sort by population, and row 1 after it has one: 0"},
		{"ascending_near_values_are_not_the_same", "population", up, []row{{number(5), 20}, {number(5.0000001), 10}}, ""},
		{"ascending_near_values_reversed", "population", up, []row{{number(5.0000001), 10}, {number(5), 20}}, "not in ascending order of population: 5.0000001 before 5"},
		{"ascending_capitals_before_small_letters", "name", up, []row{{word("Zeta"), 1}, {word("alpha"), 2}}, ""},
		{"ascending_small_letter_before_a_capital", "name", up, []row{{word("alpha"), 1}, {word("Zeta"), 2}}, `not in ascending order of name: "alpha" before "Zeta"`},
		{"ascending_earlier_time_first", "updated_at", up, []row{{early, 1}, {late, 2}}, ""},
		{"ascending_later_time_first", "updated_at", up, []row{{late, 1}, {early, 2}}, "not in ascending order of updated_at: 2026-12-01T00:00:01Z before 2026-12-01T00:00:00Z"},
		{"a_number_beside_a_word", "population", up, []row{{number(5), 1}, {word("5"), 2}}, `their values are of two kinds: 5 and "5"`},
		{"distance_descending_farthest_first", "distance", down, []row{{noValue, 20}, {noValue, 10}}, ""},
		{"distance_descending_nearest_first", "distance", down, []row{{noValue, 10}, {noValue, 20}}, "rows 0 and 1 are not in order of distance: 10 ly before 20 ly"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var page search.SystemPage
			for i, r := range c.rows {
				page.Systems = append(page.Systems, sortedRow(uint64(i+1), r.value, r.ly))
			}
			got, err := search.NewService(systemSource(page), fixedNow).Systems(context.Background(),
				search.SystemQuery{ReferenceSystem: "Sol", Sort: sorted(c.by, c.d)})
			if c.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				for i, r := range c.rows {
					if len(got.Systems) != len(c.rows) || got.Systems[i].SortValue != r.value {
						t.Fatalf("rows = %+v, want all %d in their order, each with its value", got.Systems, len(c.rows))
					}
				}
				return
			}
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error = %v, want *SourceContractError", err)
			}
			if !strings.Contains(ce.Detail, c.want) {
				t.Errorf("Detail = %q, want it to say %q", ce.Detail, c.want)
			}
			if !reflect.DeepEqual(got, search.SystemPage{}) {
				t.Errorf("page = %+v, want empty: rows must not reach the caller", got)
			}
		})
	}
	t.Run("a_query_not_normalised_is_the_callers_bug", func(t *testing.T) {
		err := search.VerifySystems(search.SystemQuery{ReferenceSystem: "Sol", Limit: 3}, search.SystemPage{})
		var ce *search.SourceContractError
		if err == nil || errors.As(err, &ce) {
			t.Errorf("error = %v, want one that is no contract error", err)
		}
	})
}

// TestAbsentFactionsAndTheOrder checks that a page is judged as the source
// returned it, before absent factions leave rows out: its order, and whether
// anything found has a value to sort by.
func TestAbsentFactionsAndTheOrder(t *testing.T) {
	const absent = "Example Absent"
	run := func(t *testing.T, q search.SystemQuery, rows ...search.SystemInfo) (search.SystemPage, error) {
		t.Helper()
		page := factionPage(rows...)
		// What a source says of the values is never taken.
		page.NoSortValueFound = len(rows) == 0 || !rows[0].SortValue.IsNone()
		src := factionSource(page, map[string][]string{absent: {absent}})
		q.ReferenceSystem = "Sol"
		return search.NewService(src, fixedNow).Systems(context.Background(), q)
	}
	down := sorted(search.SystemOrderPowerUndermining, search.SortDescending)
	without := []string{absent}

	t.Run("rows_left_out_leave_the_order", func(t *testing.T) {
		got, err := run(t, search.SystemQuery{Sort: down, FactionsAbsent: without},
			sortedRow(1, search.SortNumber(9), 30, absent), sortedRow(2, search.SortNumber(5), 10), sortedRow(3, noValue, 1))
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Systems) != 2 || got.Systems[0].SortValue != search.SortNumber(5) || !got.Systems[1].SortValue.IsNone() {
			t.Errorf("rows = %+v, want the one of 5, then the one with no value", got.Systems)
		}
		if got.Absent == nil || *got.Absent != (search.AbsentScan{Scanned: 3, Dropped: 1}) {
			t.Errorf("Absent = %+v, want 3 and 1", got.Absent)
		}
	})
	t.Run("a_row_out_of_order_refuses_the_page_though_it_is_left_out", func(t *testing.T) {
		got, err := run(t, search.SystemQuery{Sort: down, FactionsAbsent: without},
			sortedRow(1, search.SortNumber(5), 10), sortedRow(2, search.SortNumber(9), 30, absent))
		var ce *search.SourceContractError
		if !errors.As(err, &ce) || !reflect.DeepEqual(got, search.SystemPage{}) {
			t.Errorf("page = %+v, error = %v; want no row and a *SourceContractError", got, err)
		}
	})

	for _, c := range []struct {
		name string
		q    search.SystemQuery
		rows []search.SystemInfo
		want bool
	}{
		{"no_row_has_a_value", search.SystemQuery{Sort: down},
			[]search.SystemInfo{sortedRow(1, noValue, 1), sortedRow(2, noValue, 2)}, true},
		{"no_row_has_a_value_and_one_is_left_out", search.SystemQuery{Sort: down, FactionsAbsent: without},
			[]search.SystemInfo{sortedRow(1, noValue, 1, absent), sortedRow(2, noValue, 2)}, true},
		{"the_row_with_a_value_is_left_out", search.SystemQuery{Sort: down, FactionsAbsent: without},
			[]search.SystemInfo{sortedRow(1, search.SortNumber(0), 1, absent), sortedRow(2, noValue, 2)}, false},
		{"a_later_page", search.SystemQuery{Sort: down, Page: 1},
			[]search.SystemInfo{sortedRow(1, noValue, 1), sortedRow(2, noValue, 2)}, false},
		{"a_page_with_no_row", search.SystemQuery{Sort: down}, nil, false},
		{"an_order_by_distance", search.SystemQuery{},
			[]search.SystemInfo{sortedRow(1, noValue, 1), sortedRow(2, noValue, 2)}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := run(t, c.q, c.rows...)
			if err != nil {
				t.Fatal(err)
			}
			if got.NoSortValueFound != c.want {
				t.Errorf("NoSortValueFound = %t, want %t", got.NoSortValueFound, c.want)
			}
		})
	}
}

// TestTheServicesOwnSearchesStayNearestFirst checks the two system searches
// the service makes besides the one a caller asks for.
func TestTheServicesOwnSearchesStayNearestFirst(t *testing.T) {
	t.Run("system_factions", func(t *testing.T) {
		src := factionsSource(search.SystemPage{Systems: []search.SystemInfo{solRecord()}, Total: 1})
		if _, err := search.NewService(src, fixedNow).SystemFactions(context.Background(), "Sol"); err != nil {
			t.Fatal(err)
		}
		if len(src.systemQueries) != 1 || src.systemQueries[0].Sort != nearestSystems {
			t.Errorf("the source was asked %+v, want one search, nearest first", src.systemQueries)
		}
	})
	t.Run("a_faction_the_lookup_does_not_offer", func(t *testing.T) {
		const name = "Example Unlisted"
		row := sortedRow(1, noValue, 1, name)
		src := factionSource(factionPage(row), nil)
		src.systemPageFor = func(q search.SystemQuery) search.SystemPage {
			row := row
			if q.Sort.By != search.SystemOrderDistance {
				row.SortValue = search.SortNumber(7)
			}
			return factionPage(row)
		}
		order := sorted(search.SystemOrderPopulation, search.SortDescending)
		if _, err := search.NewService(src, fixedNow).Systems(context.Background(),
			search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{name}, Sort: order}); err != nil {
			t.Fatal(err)
		}
		if len(src.systemQueries) != 2 {
			t.Fatalf("%d searches, want the one for the name and the caller's", len(src.systemQueries))
		}
		if first := src.systemQueries[0]; !isListedSearch(first, name) || first.Sort != nearestSystems {
			t.Errorf("first search = %+v, want the one for the name, nearest first", first)
		}
		if second := src.systemQueries[1]; second.Sort != order || !slices.Equal(second.FactionsPresent, []string{name}) {
			t.Errorf("second search = %+v, want the caller's by population, descending", second)
		}
	})
}

func TestSortValue(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.FixedZone("", 3600))
	for _, c := range []struct {
		name   string
		value  search.SortValue
		none   bool
		number any // nil when it holds none
		time   any
		word   any
		text   string
	}{
		{"none", noValue, true, nil, nil, nil, "no value"},
		{"an_empty_word_is_none", search.SortWord(""), true, nil, nil, nil, "no value"},
		{"zero_is_a_number", search.SortNumber(0), false, 0.0, nil, nil, "0"},
		{"time_in_utc", search.SortTime(at), false, nil, at.UTC(), nil, "2026-12-01T11:00:00Z"},
		{"word_as_written", search.SortWord(" van"), false, nil, nil, " van", `" van"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := map[string]any{}
			if v, ok := c.value.Number(); ok {
				got["number"] = v
			}
			if v, ok := c.value.Time(); ok {
				got["time"] = v
			}
			if v, ok := c.value.Word(); ok {
				got["word"] = v
			}
			want := map[string]any{}
			for key, v := range map[string]any{"number": c.number, "time": c.time, "word": c.word} {
				if v != nil {
					want[key] = v
				}
			}
			if !reflect.DeepEqual(got, want) || c.value.IsNone() != c.none || c.value.String() != c.text {
				t.Errorf("holds %v, none %t, reads %s; want %v, %t, %s", got, c.value.IsNone(), c.value, want, c.none, c.text)
			}
		})
	}
}

func TestSourceOrderMissingError(t *testing.T) {
	err := error(&search.SourceOrderMissingError{
		SourceContractError: search.SourceContractError{Source: "test", Detail: "gone"},
		List:                "systems", Order: "population", Field: "people",
	})
	var ce *search.SourceContractError
	if !errors.As(err, &ce) || ce.Detail != "gone" || err.Error() != ce.Error() {
		t.Errorf("error = %v, want one that holds its contract error and reads as it", err)
	}
	var vm *search.SourceValueMissingError
	if errors.As(err, &vm) {
		t.Error("it is a *SourceValueMissingError, whose text would say the field cannot be searched for")
	}
}
