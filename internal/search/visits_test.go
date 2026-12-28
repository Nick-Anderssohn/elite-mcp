package search_test

import (
	"context"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover the limits on a station's visit figures: their
// refusals, the check of each row, and the figures a row keeps.

// between is a limit with both ends.
func between(f search.VisitFigure, least, most float64) search.VisitLimit {
	return search.VisitLimit{Figure: f, Min: &least, Max: &most}
}

func atLeast(f search.VisitFigure, least float64) search.VisitLimit {
	return search.VisitLimit{Figure: f, Min: &least}
}

func atMost(f search.VisitFigure, most float64) search.VisitLimit {
	return search.VisitLimit{Figure: f, Max: &most}
}

// visited returns row with the visit figures the source gives for it.
func visited(row search.Station, figures ...search.VisitCount) search.Station {
	row.Visits = figures
	return row
}

func TestVisitLimits(t *testing.T) {
	query := func(limits ...search.VisitLimit) search.StationQuery {
		return search.StationQuery{ReferenceSystem: "Sol", Visits: limits}
	}
	problem := func(field string, p search.Problem, value string) search.InvalidQueryError {
		return search.InvalidQueryError{Field: field, Problem: p, Value: value}
	}
	for _, c := range []struct {
		name   string
		limits []search.VisitLimit
		want   search.InvalidQueryError
	}{
		{"neither_end", []search.VisitLimit{{Figure: "visits_6h"}}, problem("Visits.Figure", search.ProblemNoLimit, "visits_6h")},
		{"least_above_most", []search.VisitLimit{between("visits_6h", 20, 5)},
			search.InvalidQueryError{Field: "Visits.Min", Problem: search.ProblemLeastAboveMost, Value: "20", Other: "Visits.Max"}},
		{"given_twice", []search.VisitLimit{atLeast("visits_6h", 5), atMost("visits_24h", 9), atMost("visits_6h", 20)},
			problem("Visits.Figure", search.ProblemRepeated, "visits_6h")},
		{"least_below_0", []search.VisitLimit{atLeast("visits_6h", -1)}, problem("Visits.Min", search.ProblemNegative, "-1")},
		{"most_too_great", []search.VisitLimit{atMost("visits_6h", 1000000000)}, problem("Visits.Max", search.ProblemAboveMax, "1000000000")},
		{"trending_too_great", []search.VisitLimit{atMost("trending_24h", 999999999.5)}, problem("Visits.Max", search.ProblemAboveMax, "999999999.5")},
		{"not_a_number", []search.VisitLimit{atMost("trending_24h", math.NaN())}, problem("Visits.Max", search.ProblemNotFinite, "NaN")},
		{"a_fraction_of_a_count", []search.VisitLimit{atLeast("visits_6h", 1.5)}, problem("Visits.Min", search.ProblemNotWhole, "1.5")},
		{"a_fraction_as_the_most", []search.VisitLimit{atMost("visits_all_time", 0.5)}, problem("Visits.Max", search.ProblemNotWhole, "0.5")},
		{"an_unknown_figure", []search.VisitLimit{atLeast("visits_1h", 5)}, problem("Visits.Figure", search.ProblemNotInSet, "visits_1h")},
		{"no_figure", []search.VisitLimit{atLeast("", 5)}, problem("Visits.Figure", search.ProblemMissing, "")},
	} {
		t.Run(c.name, func(t *testing.T) { refusedUnasked(t, query(c.limits...), c.want) })
	}

	for _, c := range []struct {
		name  string
		limit search.VisitLimit
	}{
		{"least_equal_to_most", between("visits_6h", 5, 5)},
		{"a_most_of_0", atMost("visits_6h", 0)},
		{"a_fraction_of_trending", atLeast("trending_24h", 1.5)},
		{"the_greatest", atMost("visits_all_time", search.MaxVisits)},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := sortSource(search.StationPage{})
			if _, err := search.NewService(src, fixedNow).Stations(context.Background(), query(c.limit)); err != nil {
				t.Fatal(err)
			}
			if len(src.queries) != 1 || !reflect.DeepEqual(src.queries[0].Visits, []search.VisitLimit{c.limit}) {
				t.Errorf("the source was asked %+v, want one search with the limit as given", src.queries)
			}
		})
	}
	t.Run("every_figure_at_once", func(t *testing.T) {
		var limits []search.VisitLimit
		for _, f := range search.AllVisitFigures() {
			limits = append(limits, atLeast(f, 1))
		}
		n, err := query(limits...).Normalize()
		if err != nil || !reflect.DeepEqual(n.Visits, limits) {
			t.Errorf("Normalize = %+v, %v; want the seven limits in their order", n.Visits, err)
		}
	})
	t.Run("the_callers_limits_are_copied", func(t *testing.T) {
		q := query(between("visits_6h", 5, 20))
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		*n.Visits[0].Min, *n.Visits[0].Max = 6, 7
		if *q.Visits[0].Min != 5 || *q.Visits[0].Max != 20 {
			t.Error("writing into the normalised limits changed the caller's")
		}
	})
}

func TestVisitLimitsAreChecked(t *testing.T) {
	six := func(v float64) []search.VisitCount { return []search.VisitCount{{Figure: "visits_6h", Value: v}} }
	limits := func(l ...search.VisitLimit) []search.VisitLimit { return l }
	for _, c := range []struct {
		name    string
		limits  []search.VisitLimit
		figures []search.VisitCount
		want    string // in the refusal's detail; empty when the page passes
	}{
		{"at_the_least", limits(atLeast("visits_6h", 20)), six(20), ""},
		{"below_the_least", limits(atLeast("visits_6h", 20)), six(19), "visits_6h 19, and at least 20 was asked for"},
		{"at_the_most", limits(atMost("visits_6h", 5)), six(5), ""},
		{"above_the_most", limits(atMost("visits_6h", 5)), six(6), "visits_6h 6, and at most 5 was asked for"},
		{"none_under_a_least", limits(atLeast("visits_6h", 0)), nil, "has no visits_6h, and at least 0 was asked for"},
		{"none_under_a_most", limits(atMost("visits_6h", 5)), nil, "has no visits_6h, and at most 5 was asked for"},
		{"none_under_a_most_of_0", limits(atMost("visits_6h", 0)), nil, "has no visits_6h, and at most 0 was asked for"},
		{"zero_under_a_most_of_0", limits(atMost("visits_6h", 0)), six(0), ""},
		{"the_second_of_two", limits(atLeast("visits_6h", 5), atMost("trending_24h", 2)),
			append(six(9), search.VisitCount{Figure: "trending_24h", Value: 2.5}), "trending_24h 2.5, and at most 2 was asked for"},
		{"another_figure_is_not_it", limits(atLeast("visits_12h", 5)), six(9), "has no visits_12h"},
		// The tolerance is for trending_24h alone: a count is compared exactly.
		{"trending_within_the_tolerance", limits(atMost("trending_24h", 2.5)), []search.VisitCount{{Figure: "trending_24h", Value: 2.5000001}}, ""},
		{"a_great_count_one_below", limits(atLeast("visits_all_time", 900000000)),
			[]search.VisitCount{{Figure: "visits_all_time", Value: 899999999}}, "visits_all_time"},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := sortSource(search.StationPage{Stations: []search.Station{visited(sortedStation(1, noValue, 5), c.figures...)}})
			got, err := search.NewService(src, fixedNow).Stations(context.Background(),
				search.StationQuery{ReferenceSystem: "Sol", Visits: c.limits})
			if c.want != "" {
				wantRefusedPage(t, got, err, c.want)
				return
			}
			if err != nil || len(got.Stations) != 1 {
				t.Errorf("%d rows, error %v; want the row", len(got.Stations), err)
			}
		})
	}
}

// TestVisitLimitsBesideOffers checks that a limit holds, and a row shows its
// figure, whatever else the query asks for.
func TestVisitLimitsBesideOffers(t *testing.T) {
	ships, modules := sortedStation(1, noValue, 5), sortedStation(1, noValue, 5)
	ships.Ships, ships.ShipyardUpdatedAt = []search.ShipOffer{shipOffer("Python", 5)}, fixedNow().Add(-time.Hour)
	modules.Modules, modules.OutfittingUpdatedAt = []search.ModuleOffer{offer("Fuel Scoop", 6, search.RatingA, 5)}, fixedNow().Add(-time.Hour)
	for _, c := range []struct {
		name string
		q    search.StationQuery
		row  search.Station
	}{
		{"commodity", marketQuery("Tritium", search.SideBuy, 0),
			marketRow(1, 5, search.MarketOffer{Commodity: "Tritium", BuyPrice: 5, Supply: 5}, time.Hour)},
		{"rare_goods", rareGoodsQuery(), rareRow(1, 5, time.Hour, homeGood("Indi Bourbon"))},
		{"ships", search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Python"}}, ships},
		{"modules", search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}}, modules},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.q.Visits = []search.VisitLimit{atLeast("visits_6h", 20)}
			run := func(figures ...search.VisitCount) (search.StationPage, error) {
				src := sortSource(search.StationPage{Stations: []search.Station{visited(c.row, figures...)}})
				return search.NewService(src, fixedNow).Stations(context.Background(), c.q)
			}
			got, err := run(search.VisitCount{Figure: "visits_6h", Value: 20}, search.VisitCount{Figure: "visits_12h", Value: 40})
			if err != nil {
				t.Fatal(err)
			}
			if want := []search.VisitCount{{Figure: "visits_6h", Value: 20}}; len(got.Stations) != 1 || !slices.Equal(got.Stations[0].Visits, want) {
				t.Errorf("rows = %+v, want one with %+v", got.Stations, want)
			}
			got, err = run(search.VisitCount{Figure: "visits_6h", Value: 19})
			wantRefusedPage(t, got, err, "visits_6h 19")
			got, err = run()
			wantRefusedPage(t, got, err, "has no visits_6h")
		})
	}
}

// TestVisitFiguresOfARow checks that a row keeps the figures the limits name, in
// their order, and no other.
func TestVisitFiguresOfARow(t *testing.T) {
	var all []search.VisitCount
	for i, f := range search.AllVisitFigures() {
		all = append(all, search.VisitCount{Figure: f, Value: float64(i)})
	}
	for _, c := range []struct {
		name string
		q    search.StationQuery
		want []search.VisitCount
	}{
		{"two_in_the_order_of_the_limits", search.StationQuery{Visits: []search.VisitLimit{atLeast("trending_24h", 0), atMost("visits_6h", 5)}},
			[]search.VisitCount{{Figure: "trending_24h", Value: 6}, {Figure: "visits_6h", Value: 0}}},
		{"no_limit", search.StationQuery{}, nil},
		{"no_limit_sorted_by_one", search.StationQuery{Sort: stationsBy("visits_6h", search.SortDescending)}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.q.ReferenceSystem = "Sol"
			page := search.StationPage{Stations: []search.Station{visited(sortedStation(1, search.SortNumber(0), 5), all...)}}
			got, err := search.NewService(sortSource(page), fixedNow).Stations(context.Background(), c.q)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Stations) != 1 || !slices.Equal(got.Stations[0].Visits, c.want) {
				t.Errorf("rows = %+v, want one with the figures %+v", got.Stations, c.want)
			}
			if len(page.Stations[0].Visits) != len(all) {
				t.Error("the source's row was changed")
			}
		})
	}
}
