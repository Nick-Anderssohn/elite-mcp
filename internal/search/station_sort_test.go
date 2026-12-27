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

// The tests of this file cover the order of a station search: which orders a
// query can have, the defaults and refusals, the name an order takes, the check
// that a page is in it, whether nothing found has a value to sort by, and the
// age limit a page says its search ran with. Every station is made up.

// stationsBy is an order of a station search.
func stationsBy(by search.StationSort, d search.SortDirection) search.SortOrder[search.StationSort] {
	return search.SortOrder[search.StationSort]{By: by, Direction: d}
}

// named is an order by the figure of one name.
func named(by search.StationSort, d search.SortDirection, name string) search.SortOrder[search.StationSort] {
	return search.SortOrder[search.StationSort]{By: by, Direction: d, Name: name}
}

// nearestStations is the order Normalize gives a station query that names none
// and has no market part.
var nearestStations = stationsBy(search.SortDistance, search.SortAscending)

// economyNames is part of the source's list of economies.
var economyNames = []string{"Agriculture", "Extraction", "High Tech", "Refinery", "Service"}

// sortSource answers a station search with page, and has the lists of the
// commodities, the economies, the ships and the modules.
func sortSource(page search.StationPage) *fakeSource {
	src := shipModuleSource(page)
	src.names[search.VocabCommodity] = commodityNames
	src.names[search.VocabEconomy] = economyNames
	return src
}

// sortedStation is a station at ly light years, sorted by v.
func sortedStation(id uint64, v search.SortValue, ly float64) search.Station {
	return search.Station{
		MarketID: id, Name: "Example Port", Class: search.ClassStation,
		DistanceLY: ly, LargestPad: search.PadLarge, SortValue: v,
	}
}

// refusedUnasked fails the test unless a search for q is refused as want and
// asks the source nothing.
func refusedUnasked(t *testing.T, q search.StationQuery, want search.InvalidQueryError) {
	t.Helper()
	src := sortSource(goodPage())
	p, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
	var iq *search.InvalidQueryError
	if !errors.As(err, &iq) {
		t.Fatalf("error = %v, want *InvalidQueryError", err)
	}
	if *iq != want {
		t.Errorf("error = %+v, want %+v", *iq, want)
	}
	if len(src.calls) != 0 {
		t.Errorf("calls = %q, want none", src.calls)
	}
	if !reflect.DeepEqual(p, search.StationPage{}) {
		t.Errorf("page = %+v, want empty", p)
	}
}

// TestStationSortsOfAQuery checks which orders a query can have: all but the
// two of a market part without one, and all with one.
func TestStationSortsOfAQuery(t *testing.T) {
	accepted := func(q search.StationQuery) []search.StationSort {
		var out []search.StationSort
		for _, by := range search.AllStationSorts() {
			q.Sort = stationsBy(by, search.SortDescending)
			if by.NameVocabulary() != "" {
				q.Sort.Name = "Refinery"
			}
			if _, err := q.Normalize(); err == nil {
				out = append(out, by)
			}
		}
		return out
	}
	without := slices.DeleteFunc(search.AllStationSorts(), func(s search.StationSort) bool { return s == "price" || s == "quantity" })
	for _, c := range []struct {
		name   string
		query  search.StationQuery
		market bool
		want   []search.StationSort
		count  int
	}{
		{"no_commodity", search.StationQuery{ReferenceSystem: "Sol"}, false, without, 43},
		{"rare_goods", rareGoodsQuery(), false, without, 43},
		{"a_commodity", marketQuery("Tritium", search.SideBuy, 0), true, search.AllStationSorts(), 45},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := accepted(c.query)
			if !slices.Equal(got, c.want) || len(got) != c.count {
				t.Errorf("the query takes %d orders, %q; want %d, %q", len(got), got, c.count, c.want)
			}
			if listed := search.StationSortsFor(c.market); !slices.Equal(listed, got) {
				t.Errorf("StationSortsFor(%t) = %q, want what Normalize takes, %q", c.market, listed, got)
			}
		})
	}
	t.Run("every_visit_figure_is_an_order", func(t *testing.T) {
		for _, f := range search.AllVisitFigures() {
			if !slices.Contains(without, search.StationSort(f)) {
				t.Errorf("no order is named %s", f)
			}
		}
	})
	t.Run("economy_share_alone_takes_a_name", func(t *testing.T) {
		for _, by := range search.AllStationSorts() {
			want := search.OpenVocabulary("")
			if by == "economy_share" {
				want = search.VocabEconomy
			}
			if got := by.NameVocabulary(); got != want {
				t.Errorf("%s takes a name of %q, want %q", by, got, want)
			}
		}
	})
}

func TestStationSortDefaults(t *testing.T) {
	plain := search.StationQuery{ReferenceSystem: "Sol"}
	buy, sell := marketQuery("Tritium", search.SideBuy, 0), marketQuery("Tritium", search.SideSell, 0)
	const up, down = search.SortAscending, search.SortDescending
	for _, c := range []struct {
		name  string
		query search.StationQuery
		given search.SortOrder[search.StationSort]
		want  search.SortOrder[search.StationSort]
	}{
		{"nothing_given", plain, stationsBy("", ""), stationsBy("distance", up)},
		{"nothing_given_when_buying", buy, stationsBy("", ""), stationsBy("price", up)},
		{"nothing_given_when_selling", sell, stationsBy("", ""), stationsBy("price", down)},
		{"nothing_given_for_rare_goods", rareGoodsQuery(), stationsBy("", ""), stationsBy("distance", up)},
		{"descending_alone", plain, stationsBy("", down), stationsBy("distance", down)},
		{"descending_alone_when_buying", buy, stationsBy("", down), stationsBy("price", down)},
		{"ascending_alone_when_selling", sell, stationsBy("", up), stationsBy("price", up)},
		{"descending_alone_for_rare_goods", rareGoodsQuery(), stationsBy("", down), stationsBy("distance", down)},
		{"price_when_selling", sell, stationsBy("price", ""), stationsBy("price", down)},
		{"distance_when_buying", buy, stationsBy("distance", ""), stationsBy("distance", up)},
		{"visits_descending", plain, stationsBy("visits_6h", down), stationsBy("visits_6h", down)},
		{"a_blank_name_is_none", plain, named("visits_6h", down, " \t"), stationsBy("visits_6h", down)},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := sortSource(search.StationPage{})
			c.query.Sort = c.given
			if _, err := search.NewService(src, fixedNow).Stations(context.Background(), c.query); err != nil {
				t.Fatal(err)
			}
			if len(src.queries) != 1 || src.queries[0].Sort != c.want {
				t.Errorf("the source was asked %+v, want one search in the order %+v", src.queries, c.want)
			}
		})
	}
}

func TestStationSortRefusals(t *testing.T) {
	plain := search.StationQuery{ReferenceSystem: "Sol"}
	const down = search.SortDescending
	notInSet := func(by string) search.InvalidQueryError {
		return search.InvalidQueryError{Field: "Sort.By", Problem: search.ProblemNotInSet, Value: by}
	}
	about := func(p search.Problem, by, other string) search.InvalidQueryError {
		return search.InvalidQueryError{Field: "Sort.By", Problem: p, Value: by, Other: other}
	}
	for _, c := range []struct {
		name  string
		query search.StationQuery
		given search.SortOrder[search.StationSort]
		want  search.InvalidQueryError
	}{
		{"price_with_no_commodity", plain, stationsBy("price", down), notInSet("price")},
		{"quantity_with_no_commodity", plain, stationsBy("quantity", down), notInSet("quantity")},
		{"quantity_with_rare_goods", rareGoodsQuery(), stationsBy("quantity", down), notInSet("quantity")},
		{"visits_with_no_direction", plain, stationsBy("visits_6h", ""), about(search.ProblemNeedsDirection, "visits_6h", "Sort.Direction")},
		{"quantity_with_no_direction", marketQuery("Tritium", search.SideBuy, 0), stationsBy("quantity", ""), about(search.ProblemNeedsDirection, "quantity", "Sort.Direction")},
		{"an_unknown_direction", plain, stationsBy("visits_6h", "desc"),
			search.InvalidQueryError{Field: "Sort.Direction", Problem: search.ProblemNotInSet, Value: "desc"}},
		{"an_unknown_order", plain, stationsBy("Visits_6h", down), notInSet("Visits_6h")},
		{"economy_share_with_no_name", plain, stationsBy("economy_share", down), about(search.ProblemNeedsName, "economy_share", "Sort.Name")},
		{"economy_share_with_a_blank_name", plain, named("economy_share", down, "  "), about(search.ProblemNeedsName, "economy_share", "Sort.Name")},
		{"a_name_beside_visits", plain, named("visits_6h", down, "Refinery"), about(search.ProblemTakesNoName, "visits_6h", "Sort.Name")},
		{"a_name_with_no_order", plain, named("", "", "Refinery"), about(search.ProblemTakesNoName, "distance", "Sort.Name")},
		{"a_name_with_no_order_when_buying", marketQuery("Tritium", search.SideBuy, 0), named("", "", "Refinery"), about(search.ProblemTakesNoName, "price", "Sort.Name")},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.query.Sort = c.given
			refusedUnasked(t, c.query, c.want)
		})
	}
	t.Run("a_name_beside_a_system_order", func(t *testing.T) {
		_, err := search.SystemQuery{ReferenceSystem: "Sol", Sort: search.SortOrder[search.SystemOrder]{Name: "Refinery"}}.Normalize()
		var iq *search.InvalidQueryError
		if want := about(search.ProblemTakesNoName, "distance", "Sort.Name"); !errors.As(err, &iq) || *iq != want {
			t.Errorf("error = %v, want %+v", err, want)
		}
	})
}

// TestStationSortName checks that the name of an order is resolved as every
// open name is, with the call's others.
func TestStationSortName(t *testing.T) {
	run := func(q search.StationQuery) (*fakeSource, error) {
		src := sortSource(search.StationPage{})
		_, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
		return src, err
	}
	share := func(name string) search.StationQuery {
		return search.StationQuery{ReferenceSystem: "Sol", Sort: named("economy_share", search.SortDescending, name)}
	}
	for given, want := range map[string]string{"refinery": "Refinery", "high_tech": "High Tech", " High Tech ": "High Tech"} {
		t.Run(strings.TrimSpace(given), func(t *testing.T) {
			src, err := run(share(given))
			if err != nil {
				t.Fatal(err)
			}
			if len(src.queries) != 1 || src.queries[0].Sort != named("economy_share", search.SortDescending, want) {
				t.Errorf("the source was asked %+v, want one search by the economy %q", src.queries, want)
			}
		})
	}
	t.Run("an_unknown_name", func(t *testing.T) {
		src, err := run(share("Refinary"))
		un := refusedName(t, err, src, search.VocabEconomy, "Refinary")
		if !slices.Contains(un.Suggestions, "Refinery") || !slices.Equal(un.Listed, economyNames) {
			t.Errorf("suggested %q of %q, want Refinery among the closest and the whole list", un.Suggestions, un.Listed)
		}
		if len(src.queries) != 0 {
			t.Error("a search was made")
		}
	})
	t.Run("an_unknown_name_beside_an_unknown_commodity", func(t *testing.T) {
		q := share("Refinary")
		q.Market = &search.MarketFilter{Commodity: "Tritum", Side: search.SideBuy}
		src, err := run(q)
		names := refusedNames(t, err, src)
		if len(names) != 2 || names[0].Vocabulary != search.VocabCommodity || names[0].Name != "Tritum" ||
			names[1].Vocabulary != search.VocabEconomy || names[1].Name != "Refinary" {
			t.Errorf("refused %+v, want the commodity and then the economy", names)
		}
		if len(src.queries) != 0 {
			t.Error("a search was made")
		}
	})
	t.Run("the_list_cannot_be_read", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("timeout")}
		src := sortSource(goodPage())
		src.namesErr = cause
		_, err := search.NewService(src, fixedNow).Stations(context.Background(), share("Refinery"))
		if !errors.Is(err, cause) || len(src.queries) != 0 {
			t.Errorf("error = %v after %d searches, want the source's and no search", err, len(src.queries))
		}
	})
	t.Run("no_name_asks_for_no_list", func(t *testing.T) {
		src, err := run(search.StationQuery{ReferenceSystem: "Sol", Sort: stationsBy("visits_6h", search.SortDescending)})
		if err != nil || len(src.vocabs) != 0 {
			t.Errorf("lists fetched = %q, error %v; want none", src.vocabs, err)
		}
	})
}

func TestStationSortIsChecked(t *testing.T) {
	number := search.SortNumber
	const up, down = search.SortAscending, search.SortDescending
	plain := search.StationQuery{ReferenceSystem: "Sol"}
	buy, sell := marketQuery("Tritium", search.SideBuy, 1), marketQuery("Tritium", search.SideSell, 2)
	rows := func(rows ...search.Station) []search.Station { return rows }
	// trade is a row whose offer has two prices and two quantities, of which
	// each side has its own, sorted by v.
	trade := func(id uint64, v search.SortValue, ly float64, o search.MarketOffer) search.Station {
		o.Commodity = "Tritium"
		row := marketRow(id, ly, o, time.Hour)
		row.SortValue = v
		return row
	}
	bought := func(id uint64, ly float64, price int) search.Station {
		return trade(id, noValue, ly, search.MarketOffer{BuyPrice: price, SellPrice: 100000 - price, Supply: 10, Demand: 10})
	}
	sold := func(id uint64, ly float64, price int) search.Station {
		return trade(id, noValue, ly, search.MarketOffer{SellPrice: price, BuyPrice: 100000 - price, Supply: 10, Demand: 10})
	}
	for _, c := range []struct {
		name  string
		query search.StationQuery
		by    search.StationSort
		d     search.SortDirection
		rows  []search.Station
		want  string // in the refusal's detail; empty when the page passes
	}{
		{"falling", plain, "visits_6h", down,
			rows(sortedStation(1, number(68), 30), sortedStation(2, number(54), 5), sortedStation(3, number(41), 9)), ""},
		{"rising", plain, "visits_6h", down,
			rows(sortedStation(1, number(54), 1), sortedStation(2, number(68), 2)), "rows 0 and 1 are not in descending order of visits_6h: 54 before 68"},
		{"none_between_two_values", plain, "visits_6h", down,
			rows(sortedStation(1, number(68), 1), sortedStation(2, noValue, 2), sortedStation(3, number(41), 3)),
			"row 1 has no value to sort by visits_6h, and row 2 after it has one: 41"},
		{"zero_before_none", plain, "visits_6h", down,
			rows(sortedStation(1, number(68), 3), sortedStation(2, number(0), 2), sortedStation(3, noValue, 1)), ""},
		{"equal_with_the_farther_first", plain, "visits_6h", down,
			rows(sortedStation(1, number(68), 9), sortedStation(2, number(68), 5)), "rows 0 and 1 are not in order of distance: 9 ly before 5 ly"},
		{"two_with_none_the_farther_first", plain, "visits_6h", down,
			rows(sortedStation(1, noValue, 9), sortedStation(2, noValue, 5)), ""},
		{"distance_descending", plain, "distance", down,
			rows(sortedStation(1, noValue, 9), sortedStation(2, noValue, 5)), ""},
		{"distance_descending_nearest_first", plain, "distance", down,
			rows(sortedStation(1, noValue, 5), sortedStation(2, noValue, 9)), "rows 0 and 1 are not in order of distance"},

		{"quantity_when_selling_is_the_demand", sell, "quantity", down, rows(
			trade(1, number(900), 9, search.MarketOffer{Supply: 1, Demand: 900}),
			trade(2, number(500), 5, search.MarketOffer{Supply: 7000, Demand: 500})), ""},
		{"quantity_when_selling_rising_in_demand", sell, "quantity", down, rows(
			trade(1, number(500), 5, search.MarketOffer{Supply: 7000, Demand: 500}),
			trade(2, number(900), 9, search.MarketOffer{Supply: 1, Demand: 900})), "not in descending order of quantity: 500 before 900"},
		{"quantity_when_selling_read_from_the_supply", sell, "quantity", down, rows(
			trade(1, number(7000), 5, search.MarketOffer{Supply: 7000, Demand: 500})), "row 0 was sorted by quantity, by 7000, and its offer has 500"},
		{"quantity_with_no_value", buy, "quantity", down, rows(
			trade(1, noValue, 5, search.MarketOffer{Supply: 7000})), "row 0 was sorted by quantity, by no value, and its offer has 7000"},
		{"quantity_when_buying_is_the_supply", buy, "quantity", up, rows(
			trade(1, number(10), 9, search.MarketOffer{Supply: 10, Demand: 900}),
			trade(2, number(20), 5, search.MarketOffer{Supply: 20, Demand: 1})), ""},

		{"buying_dearest_first", buy, "price", down, rows(bought(1, 5, 52000), bought(2, 9, 40000)), ""},
		{"buying_cheapest_first_for_dearest_first", buy, "price", down, rows(bought(1, 5, 40000), bought(2, 9, 52000)),
			"rows 0 and 1 are not in order of buy price, dearest first: 40000 before 52000"},
		{"selling_worst_paying_first", sell, "price", up, rows(sold(1, 5, 40000), sold(2, 9, 52000)), ""},
		{"selling_best_paying_first_for_worst_paying_first", sell, "price", up, rows(sold(1, 5, 52000), sold(2, 9, 40000)),
			"rows 0 and 1 are not in order of sell price, worst-paying first: 52000 before 40000"},
		{"one_price_the_farther_first", buy, "price", down, rows(bought(1, 9, 40000), bought(2, 5, 40000)), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.query.Sort = stationsBy(c.by, c.d)
			src := sortSource(search.StationPage{Stations: c.rows, Total: len(c.rows)})
			got, err := search.NewService(src, fixedNow).Stations(context.Background(), c.query)
			if c.want != "" {
				wantRefusedPage(t, got, err, c.want)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Stations, c.rows) {
				t.Errorf("rows = %+v, want all in their order, each with its value: %+v", got.Stations, c.rows)
			}
		})
	}
	t.Run("a_query_not_normalised_is_the_callers_bug", func(t *testing.T) {
		q := windowed(t, buy, fixedNow)
		q.Market, q.Sort = nil, stationsBy("quantity", down)
		err := search.VerifyStations(q, search.StationPage{})
		var ce *search.SourceContractError
		if err == nil || errors.As(err, &ce) {
			t.Errorf("error = %v, want one that is no contract error", err)
		}
	})
}

// TestStationsWithNoSortValue checks the mark that nothing found has a value to
// sort by, judged before a docking access leaves any carrier out.
func TestStationsWithNoSortValue(t *testing.T) {
	const down = search.SortDescending
	visits := search.StationQuery{ReferenceSystem: "Sol", Sort: stationsBy("visits_6h", down)}
	later := visits
	later.Page = 1
	carriers := search.StationQuery{ReferenceSystem: "Sol", Sort: stationsBy("carrier_name", down), IncludeFleetCarriers: true,
		CarrierDockingAccesses: []search.CarrierDockingAccess{search.DockingAll}}
	none := []search.Station{sortedStation(1, noValue, 1), sortedStation(2, noValue, 2)}
	carrierFirst := func(v search.SortValue) []search.Station {
		return append([]search.Station{carrier(sortedStation(3, v, 1), search.DockingFriends)}, none...)
	}
	for _, c := range []struct {
		name string
		q    search.StationQuery
		rows []search.Station
		left int // the rows of the answer
		want bool
	}{
		{"no_row_has_a_value", visits, none, 2, true},
		{"a_later_page", later, none, 2, false},
		{"zero_is_a_value", visits, []search.Station{sortedStation(1, search.SortNumber(0), 9), sortedStation(2, noValue, 2)}, 2, false},
		{"a_page_with_no_row", visits, nil, 0, false},
		{"by_distance", search.StationQuery{ReferenceSystem: "Sol"}, none, 2, false},
		{"by_price", marketQuery("Tritium", search.SideBuy, 0),
			[]search.Station{marketRow(1, 5, search.MarketOffer{Commodity: "Tritium", BuyPrice: 9, Supply: 5}, time.Hour)}, 1, false},
		{"the_carrier_with_a_value_is_left_out", carriers, carrierFirst(search.SortWord("Example Carrier")), 2, false},
		{"a_carrier_with_none_is_left_out", carriers, carrierFirst(noValue), 2, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			// What a source says of the values is never taken.
			src := sortSource(search.StationPage{Stations: c.rows, NoSortValueFound: !c.want})
			got, err := search.NewService(src, fixedNow).Stations(context.Background(), c.q)
			if err != nil {
				t.Fatal(err)
			}
			if got.NoSortValueFound != c.want || len(got.Stations) != c.left {
				t.Errorf("NoSortValueFound = %t with %d rows, want %t with %d", got.NoSortValueFound, len(got.Stations), c.want, c.left)
			}
		})
	}
}

// TestStationMarketTakesNoOrder checks that the search for one station's market
// is nearest first, with no name of an order and no visit limit.
func TestStationMarketTakesNoOrder(t *testing.T) {
	src := stationMarketSource(search.StationPage{Stations: []search.Station{stationWithMarket("Example Port")}, Total: 1}, "Example Port")
	if _, err := search.NewService(src, fixedNow).StationMarket(context.Background(), stationMarketQuery("Example Port")); err != nil {
		t.Fatal(err)
	}
	if len(src.queries) != 1 {
		t.Fatalf("%d searches, want one", len(src.queries))
	}
	if sent := src.queries[0]; sent.Sort != nearestStations || sent.Sort.Name != "" || len(sent.Visits) != 0 {
		t.Errorf("the source was asked %+v, want nearest first, with no name and no visit limit", sent)
	}
}

// TestPageSaysItsAgeLimit checks that a page says the age limit its search ran
// with, for a call no search is made for too.
func TestPageSaysItsAgeLimit(t *testing.T) {
	commodity := marketQuery("Tritium", search.SideBuy, 0)
	ships := search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Python"}}
	modules := search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}}
	aged := func(q search.StationQuery, days int) search.StationQuery {
		q.MaxAgeDays = days
		return q
	}
	unsearched := func(q search.StationQuery) search.StationQuery {
		q.UpdatedAfter = fixedNow().Add(time.Hour)
		return q
	}
	for _, c := range []struct {
		name     string
		q        search.StationQuery
		want     int
		searches int
	}{
		{"commodity", commodity, 3, 1},
		{"rare_goods", rareGoodsQuery(), 30, 1},
		{"ships", ships, 30, 1},
		{"modules", modules, 30, 1},
		{"commodity_7", aged(commodity, 7), 7, 1},
		{"rare_goods_7", aged(rareGoodsQuery(), 7), 7, 1},
		{"ships_7", aged(ships, 7), 7, 1},
		{"commodity_with_no_search_made", unsearched(commodity), 3, 0},
		{"rare_goods_with_no_search_made", unsearched(rareGoodsQuery()), 30, 0},
		{"plain", search.StationQuery{ReferenceSystem: "Sol"}, 0, 1},
		{"plain_7", aged(search.StationQuery{ReferenceSystem: "Sol"}, 7), 0, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			// What a source says of the limit is never taken.
			src := sortSource(search.StationPage{MaxAgeDays: 99})
			got, err := search.NewService(src, fixedNow).Stations(context.Background(), c.q)
			if err != nil {
				t.Fatal(err)
			}
			if got.MaxAgeDays != c.want || len(src.queries) != c.searches {
				t.Errorf("MaxAgeDays = %d after %d searches, want %d after %d", got.MaxAgeDays, len(src.queries), c.want, c.searches)
			}
		})
	}
}
