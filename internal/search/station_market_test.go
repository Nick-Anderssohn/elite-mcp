package search_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover one station's market: StationMarketQuery,
// Service.StationMarket, the rule of what is for sale or wanted, and the
// verification of whole markets and prohibited goods.

// exampleSystem is the reference system of the station market tests.
var exampleSystem = search.System{ID: 7, Name: "Example System", X: 1, Y: 2, Z: 3}

// entry is a market entry of category for commodity, with a supply and a
// demand, and prices that tell entries apart.
func entry(category, commodity string, supply, demand int) search.MarketEntry {
	return search.MarketEntry{
		MarketOffer: search.MarketOffer{Commodity: commodity, BuyPrice: 100 + supply, SellPrice: 90 + demand, Supply: supply, Demand: demand},
		Category:    category,
	}
}

// stationWithMarket is a station named name in Example System, at distance 0,
// whose market is entries, updated an hour before fixedNow.
func stationWithMarket(name string, entries ...search.MarketEntry) search.Station {
	return search.Station{
		MarketID:        3228000001,
		Name:            name,
		Type:            "Coriolis Starport",
		Class:           search.ClassStation,
		SystemName:      "Example System",
		LargestPad:      search.PadLarge,
		MarketUpdatedAt: fixedNow().Add(-time.Hour),
		MarketEntries:   entries,
	}
}

// stationMarketPage is a page of the one station st, of total stations of its name.
func stationMarketPage(total int, st search.Station) search.StationPage {
	return search.StationPage{Stations: []search.Station{st}, Total: total}
}

// stationMarketSource answers a station search with page, a system lookup with
// Example System, and its station name lookup with names.
func stationMarketSource(page search.StationPage, names ...string) *fakeSource {
	return &fakeSource{systems: []search.System{exampleSystem}, page: page, stationNames: names}
}

// stationMarketQuery asks for the market of the station named name near Example
// System.
func stationMarketQuery(name string) search.StationMarketQuery {
	return search.StationMarketQuery{ReferenceSystem: " example system ", StationName: name}
}

// commodityNamesOf returns the commodity of each entry, in order.
func commodityNamesOf(entries []search.MarketEntry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Commodity)
	}
	return out
}

func TestStationMarketQueryNormalize(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		q := search.StationMarketQuery{ReferenceSystem: "Example System", StationName: "Example Port"}
		got, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		want := search.StationMarketQuery{ReferenceSystem: "Example System", StationName: "Example Port", Limit: search.DefaultMarketEntries}
		if got != want {
			t.Errorf("Normalize = %+v, want %+v", got, want)
		}
		if again, err := got.Normalize(); err != nil || again != got {
			t.Errorf("Normalize is not idempotent: %+v, %v", again, err)
		}
		for _, limit := range []int{1, 50, search.MaxMarketEntries} {
			q.Limit = limit
			if got, err := q.Normalize(); err != nil || got.Limit != limit {
				t.Errorf("limit %d normalises to %d, %v", limit, got.Limit, err)
			}
		}
		q.IncludeFleetCarriers, q.IncludeSettlements, q.Page = true, true, 4
		if got, err := q.Normalize(); err != nil || !got.IncludeFleetCarriers || !got.IncludeSettlements || got.Page != 4 {
			t.Errorf("the switches and the page normalise to %+v, %v, want them kept", got, err)
		}
		// The limits are those the plan measured: more than the 162 entries
		// of the largest market, and the 19 names of Spansh's list.
		if search.DefaultMarketEntries != 175 || search.MaxMarketEntries != 175 || search.MaxProhibitedCommodities != 25 {
			t.Errorf("limits = %d, %d, %d, want 175, 175, 25",
				search.DefaultMarketEntries, search.MaxMarketEntries, search.MaxProhibitedCommodities)
		}
	})
	t.Run("trims", func(t *testing.T) {
		q := search.StationMarketQuery{ReferenceSystem: "  Example System\t", StationName: " Example Port  "}
		got, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if got.ReferenceSystem != "Example System" || got.StationName != "Example Port" {
			t.Errorf("Normalize = %+v, want both names trimmed", got)
		}
		if q.ReferenceSystem != "  Example System\t" || q.StationName != " Example Port  " {
			t.Errorf("Normalize changed the caller's query to %+v", q)
		}
	})
	for _, tc := range []struct {
		name    string
		q       search.StationMarketQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"no_station_name", search.StationMarketQuery{ReferenceSystem: "Example System"},
			"StationName", search.ProblemMissing, ""},
		{"blank_station_name", search.StationMarketQuery{ReferenceSystem: "Example System", StationName: "  \t"},
			"StationName", search.ProblemMissing, "  \t"},
		// The reference system is checked first.
		{"no_reference_system", search.StationMarketQuery{ReferenceSystem: " ", StationName: " "},
			"ReferenceSystem", search.ProblemMissing, " "},
		{"negative_limit", search.StationMarketQuery{ReferenceSystem: "Example System", StationName: "Example Port", Limit: -1},
			"Limit", search.ProblemNegative, "-1"},
		{"limit_above_max", search.StationMarketQuery{ReferenceSystem: "Example System", StationName: "Example Port", Limit: search.MaxMarketEntries + 1},
			"Limit", search.ProblemAboveMax, strconv.Itoa(search.MaxMarketEntries + 1)},
		{"negative_page", search.StationMarketQuery{ReferenceSystem: "Example System", StationName: "Example Port", Page: -1},
			"Page", search.ProblemNegative, "-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.q.Normalize()
			wantInvalid(t, err, tc.field, tc.problem, tc.value)
			if got != (search.StationMarketQuery{}) {
				t.Errorf("Normalize = %+v, want the zero query with the error", got)
			}
		})
	}
}

func TestStationMarket(t *testing.T) {
	ctx := context.Background()
	run := func(t *testing.T, src *fakeSource, q search.StationMarketQuery) search.StationMarket {
		t.Helper()
		m, err := search.NewService(src, fixedNow).StationMarket(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	// failed checks that a call failed with an empty answer and made no
	// search past the calls want.
	failed := func(t *testing.T, src *fakeSource, m search.StationMarket, calls ...string) {
		t.Helper()
		if !reflect.DeepEqual(m, search.StationMarket{}) {
			t.Errorf("answer = %+v, want empty", m)
		}
		if !slices.Equal(src.calls, calls) {
			t.Errorf("calls = %q, want %q", src.calls, calls)
		}
	}

	t.Run("one_station_of_the_name", func(t *testing.T) {
		st := stationWithMarket("Example Port", entry("Metals", "Example Gold", 10, 1))
		st.ProhibitedCommodities = []string{"Example Narcotics"}
		src := stationMarketSource(stationMarketPage(1, st), "Example Port", "Example Port Two")
		m := run(t, src, stationMarketQuery("example port"))
		if m.Reference != exampleSystem {
			t.Errorf("reference = %+v, want %+v", m.Reference, exampleSystem)
		}
		want := st
		want.MarketEntries = nil
		if !reflect.DeepEqual(m.Station, want) {
			t.Errorf("station =\n%+v\nwant\n%+v: the row, its entries moved to Commodities", m.Station, want)
		}
		if m.Page != 0 || m.Limit != search.DefaultMarketEntries || m.Total != 1 || m.NotTraded != 0 || m.OthersNamed != 0 {
			t.Errorf("answer = %+v", m)
		}
		if !reflect.DeepEqual(m.Commodities, st.MarketEntries) {
			t.Errorf("commodities = %+v, want %+v", m.Commodities, st.MarketEntries)
		}
	})
	t.Run("asks_one_row_nearest_first", func(t *testing.T) {
		src := stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port")
		run(t, src, search.StationMarketQuery{ReferenceSystem: "example system", StationName: "Example Port", Limit: 3, Page: 2})
		if len(src.queries) != 1 {
			t.Fatalf("%d searches, want one", len(src.queries))
		}
		sent := src.queries[0]
		if sent.ReferenceSystem != "Example System" || sent.Limit != 1 || sent.Page != 0 || sent.Sort != nearestStations || sent.Visits != nil {
			t.Errorf("source query = %+v, want from the canonical name, a page of one row, page 0, nearest first", sent)
		}
		if !sent.WholeMarket() || !sent.ReadsProhibitedCommodities() {
			t.Errorf("source query = %+v, want the whole market and the prohibited goods", sent)
		}
		if _, ok := sent.MarketWindow(); ok || sent.Market != nil || sent.HomeRareGoods || sent.Ships != nil || sent.Modules != nil {
			t.Errorf("source query = %+v, want no market part, no rare goods, ships or modules, and no freshness window", sent)
		}
		if sent.ReferenceSystemOnly || sent.MaxDistanceLY != 0 || sent.Services != nil || sent.LargePadOnly ||
			sent.Location != search.LocationAny || sent.ControllingFaction != "" {
			t.Errorf("source query = %+v, want no other filter", sent)
		}
	})
	t.Run("every_spelling_searched", func(t *testing.T) {
		src := stationMarketSource(stationMarketPage(2, stationWithMarket("Example Port")),
			"EXAMPLE PORT", "Example Port Two", "Example Port", "Example Base")
		run(t, src, stationMarketQuery("example-port"))
		sent := src.queries[0]
		want := []string{"EXAMPLE PORT", "Example Port"}
		if sent.StationName != want[0] || !slices.Equal(sent.SearchedStationNames(), want) {
			t.Errorf("source searched for %q (%q), want %q", sent.StationName, sent.SearchedStationNames(), want)
		}
	})
	t.Run("kinds_searched", func(t *testing.T) {
		for _, kinds := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			src := stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port")
			q := stationMarketQuery("Example Port")
			q.IncludeFleetCarriers, q.IncludeSettlements = kinds[0], kinds[1]
			run(t, src, q)
			if sent := src.queries[0]; sent.IncludeFleetCarriers != kinds[0] || sent.IncludeSettlements != kinds[1] {
				t.Errorf("switches %v: source query has fleet carriers %t, settlements %t",
					kinds, sent.IncludeFleetCarriers, sent.IncludeSettlements)
			}
		}
	})
	t.Run("for_sale_and_wanted", func(t *testing.T) {
		entries := []search.MarketEntry{
			entry("Example Goods", "Example A", 5, 1),  // for sale: a demand of 1 is no demand
			entry("Example Goods", "Example B", 0, 2),  // wanted
			entry("Example Goods", "Example C", 3, 50), // both
			entry("Example Goods", "Example D", 0, 1),  // neither
			entry("Example Goods", "Example E", 0, 0),  // neither
		}
		st := stationWithMarket("Example Port", entries...)
		src := stationMarketSource(stationMarketPage(1, st), "Example Port")
		m := run(t, src, stationMarketQuery("Example Port"))
		if got, want := commodityNamesOf(m.Commodities), []string{"Example A", "Example B", "Example C"}; !slices.Equal(got, want) {
			t.Errorf("commodities = %q, want %q", got, want)
		}
		if m.Total != 3 || m.NotTraded != 2 {
			t.Errorf("total %d, not traded %d, want 3 and 2", m.Total, m.NotTraded)
		}
		marks := map[string][2]bool{"Example A": {true, false}, "Example B": {false, true}, "Example C": {true, true}}
		for _, e := range m.Commodities {
			if got := [2]bool{e.ForSale(), e.Wanted()}; got != marks[e.Commodity] {
				t.Errorf("%s: for sale, wanted = %v, want %v", e.Commodity, got, marks[e.Commodity])
			}
		}
		if !reflect.DeepEqual(src.page.Stations[0].MarketEntries, entries) {
			t.Error("the source's row changed")
		}
	})
	t.Run("order", func(t *testing.T) {
		// The source lists a market in byte order of the commodity; the
		// answer is by category, then by commodity, ignoring case and then
		// as written.
		st := stationWithMarket("Example Port",
			entry("Metals", "Example Zinc", 1, 0),
			entry("chemicals", "example b", 1, 0),
			entry("Chemicals", "Example a", 1, 0),
			entry("Chemicals", "example b", 0, 5),
			entry("Chemicals", "Example A", 1, 0),
			entry("", "Example Uncategorised", 1, 0),
			entry("Metals", "Example Aluminium", 1, 0),
		)
		m := run(t, stationMarketSource(stationMarketPage(1, st), "Example Port"), stationMarketQuery("Example Port"))
		var got [][2]string
		for _, e := range m.Commodities {
			got = append(got, [2]string{e.Category, e.Commodity})
		}
		want := [][2]string{
			{"", "Example Uncategorised"},
			{"Chemicals", "Example A"},
			{"Chemicals", "Example a"},
			{"Chemicals", "example b"},
			{"chemicals", "example b"},
			{"Metals", "Example Aluminium"},
			{"Metals", "Example Zinc"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("order =\n%q\nwant\n%q", got, want)
		}
	})
	fiveEntries := func() search.Station {
		return stationWithMarket("Example Port",
			entry("Example Goods", "Example E", 1, 0),
			entry("Example Goods", "Example D", 1, 0),
			entry("Example Goods", "Example C", 1, 0),
			entry("Example Goods", "Example B", 1, 0),
			entry("Example Goods", "Example A", 1, 0),
			entry("Example Goods", "Example Padding", 0, 1),
		)
	}
	t.Run("pages", func(t *testing.T) {
		for page, want := range [][]string{
			{"Example A", "Example B"},
			{"Example C", "Example D"},
			{"Example E"},
		} {
			q := stationMarketQuery("Example Port")
			q.Limit, q.Page = 2, page
			m := run(t, stationMarketSource(stationMarketPage(1, fiveEntries()), "Example Port"), q)
			if got := commodityNamesOf(m.Commodities); !slices.Equal(got, want) {
				t.Errorf("page %d = %q, want %q", page, got, want)
			}
			if m.Total != 5 || m.NotTraded != 1 || m.Page != page || m.Limit != 2 {
				t.Errorf("page %d: total %d, not traded %d, page %d, limit %d, want 5, 1, %d, 2",
					page, m.Total, m.NotTraded, m.Page, m.Limit, page)
			}
		}
	})
	t.Run("past_the_end", func(t *testing.T) {
		for _, tc := range []struct{ limit, page int }{{2, 3}, {5, 1}, {1, 5}, {2, math.MaxInt}, {search.MaxMarketEntries, math.MaxInt / 2}} {
			q := stationMarketQuery("Example Port")
			q.Limit, q.Page = tc.limit, tc.page
			m := run(t, stationMarketSource(stationMarketPage(1, fiveEntries()), "Example Port"), q)
			if m.Commodities != nil || m.Total != 5 || m.Page != tc.page {
				t.Errorf("limit %d, page %d: commodities %q, total %d, page %d; want none, 5, the page",
					tc.limit, tc.page, commodityNamesOf(m.Commodities), m.Total, m.Page)
			}
		}
	})
	t.Run("others_named", func(t *testing.T) {
		// The source's count is of every station of the kinds searched
		// that carries the name; one of them is shown.
		for total, want := range map[int]int{3: 2, 2: 1, 1: 0, 0: 0} {
			m := run(t, stationMarketSource(stationMarketPage(total, stationWithMarket("Example Port")), "Example Port"), stationMarketQuery("Example Port"))
			if m.OthersNamed != want {
				t.Errorf("count %d: others named %d, want %d", total, m.OthersNamed, want)
			}
		}
	})
	t.Run("no_market", func(t *testing.T) {
		st := stationWithMarket("Example Port")
		st.MarketUpdatedAt = time.Time{}
		m := run(t, stationMarketSource(stationMarketPage(1, st), "Example Port"), stationMarketQuery("Example Port"))
		if m.Commodities != nil || m.Total != 0 || m.NotTraded != 0 || !m.Station.MarketUpdatedAt.IsZero() {
			t.Errorf("answer = %+v, want no commodity, nothing counted and no market time", m)
		}
	})
	t.Run("nothing_for_sale_or_wanted", func(t *testing.T) {
		st := stationWithMarket("Example Port",
			entry("Example Goods", "Example A", 0, 0),
			entry("Example Goods", "Example B", 0, 1),
			entry("Example Goods", "Example C", 0, 0),
		)
		m := run(t, stationMarketSource(stationMarketPage(1, st), "Example Port"), stationMarketQuery("Example Port"))
		if m.Commodities != nil || m.Total != 0 || m.NotTraded != 3 {
			t.Errorf("commodities %q, total %d, not traded %d; want none, 0, 3", commodityNamesOf(m.Commodities), m.Total, m.NotTraded)
		}
	})
	t.Run("prohibited", func(t *testing.T) {
		st := stationWithMarket("Example Port")
		st.ProhibitedCommodities = []string{"Example Slaves", "Example Narcotics", "Example Weapons"}
		m := run(t, stationMarketSource(stationMarketPage(1, st), "Example Port"), stationMarketQuery("Example Port"))
		if want := []string{"Example Slaves", "Example Narcotics", "Example Weapons"}; !slices.Equal(m.Station.ProhibitedCommodities, want) ||
			m.Station.ProhibitedCommoditiesOmitted != 0 {
			t.Errorf("prohibited = %q, %d left out; want %q in the source's order, none left out",
				m.Station.ProhibitedCommodities, m.Station.ProhibitedCommoditiesOmitted, want)
		}
	})
	t.Run("prohibited_bounded", func(t *testing.T) {
		var names []string
		for i := range search.MaxProhibitedCommodities + 5 {
			names = append(names, "Example Good "+strconv.Itoa(i))
		}
		st := stationWithMarket("Example Port")
		st.ProhibitedCommodities = slices.Clone(names)
		src := stationMarketSource(stationMarketPage(1, st), "Example Port")
		m := run(t, src, stationMarketQuery("Example Port"))
		if !slices.Equal(m.Station.ProhibitedCommodities, names[:search.MaxProhibitedCommodities]) || m.Station.ProhibitedCommoditiesOmitted != 5 {
			t.Errorf("prohibited = %q, %d left out; want the first %d, 5 left out",
				m.Station.ProhibitedCommodities, m.Station.ProhibitedCommoditiesOmitted, search.MaxProhibitedCommodities)
		}
		if !slices.Equal(src.page.Stations[0].ProhibitedCommodities, names) {
			t.Error("the source's list changed")
		}
	})
	t.Run("no_prohibited_list", func(t *testing.T) {
		m := run(t, stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port"), stationMarketQuery("Example Port"))
		if m.Station.ProhibitedCommodities != nil || m.Station.ProhibitedCommoditiesOmitted != 0 {
			t.Errorf("prohibited = %q, %d left out; want none", m.Station.ProhibitedCommodities, m.Station.ProhibitedCommoditiesOmitted)
		}
	})
	t.Run("no_station_of_the_name", func(t *testing.T) {
		for _, kinds := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			src := stationMarketSource(search.StationPage{}, "EXAMPLE PORT", "Example Port")
			q := stationMarketQuery("example port")
			q.IncludeFleetCarriers, q.IncludeSettlements = kinds[0], kinds[1]
			m, err := search.NewService(src, fixedNow).StationMarket(ctx, q)
			var none *search.NoStationOfTheNameError
			if !errors.As(err, &none) {
				t.Fatalf("error = %v, want *NoStationOfTheNameError", err)
			}
			want := search.NoStationOfTheNameError{Name: "EXAMPLE PORT", IncludeFleetCarriers: kinds[0], IncludeSettlements: kinds[1]}
			if *none != want {
				t.Errorf("error = %+v, want %+v: the name as the lookup offered it, and the switches", *none, want)
			}
			if none.Error() == "" {
				t.Error("the error has no text for the log")
			}
			failed(t, src, m, "FindSystems", "FindStationNames", "Stations")
		}
	})
	t.Run("unknown_station_name", func(t *testing.T) {
		src := stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Base", "Example Dock")
		m, err := search.NewService(src, fixedNow).StationMarket(ctx, stationMarketQuery("Example Port"))
		var un *search.UnknownNameError
		if !errors.As(err, &un) || un.Vocabulary != search.VocabStation || un.Name != "Example Port" ||
			!slices.Equal(un.Suggestions, []string{"Example Base", "Example Dock"}) {
			t.Fatalf("error = %v, want the unknown station Example Port with the lookup's names", err)
		}
		failed(t, src, m, "FindSystems", "FindStationNames")
	})
	t.Run("unknown_system", func(t *testing.T) {
		src := stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port")
		src.systems = []search.System{{ID: 8, Name: "Example Systems"}}
		m, err := search.NewService(src, fixedNow).StationMarket(ctx, stationMarketQuery("Example Port"))
		var us *search.UnknownSystemError
		if !errors.As(err, &us) || us.Field != "ReferenceSystem" {
			t.Fatalf("error = %v, want an unknown system in ReferenceSystem", err)
		}
		failed(t, src, m, "FindSystems")
	})
	t.Run("row_of_another_name", func(t *testing.T) {
		src := stationMarketSource(stationMarketPage(1, stationWithMarket("Example Other", entry("Example Goods", "Example A", 1, 0))), "Example Port")
		m, err := search.NewService(src, fixedNow).StationMarket(ctx, stationMarketQuery("Example Port"))
		wantBreach(t, err, `is named "Example Other", and the station "Example Port" was asked for`)
		failed(t, src, m, "FindSystems", "FindStationNames", "Stations")
	})
	t.Run("one_lookup_each", func(t *testing.T) {
		src := stationMarketSource(stationMarketPage(2, stationWithMarket("Example Port")), "Example Port")
		run(t, src, stationMarketQuery(" Example Port "))
		if want := []string{"FindSystems", "FindStationNames", "Stations"}; !slices.Equal(src.calls, want) {
			t.Errorf("calls = %q, want %q: one system lookup, one station name lookup and one search", src.calls, want)
		}
		if !slices.Equal(src.lookups, []string{"example system"}) || !slices.Equal(src.nameLookups, []string{"Example Port"}) {
			t.Errorf("lookups = %q and %q, want the names trimmed, once each", src.lookups, src.nameLookups)
		}
		// An invalid query makes no lookup.
		src = stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port")
		m, err := search.NewService(src, fixedNow).StationMarket(ctx, search.StationMarketQuery{ReferenceSystem: "Example System", StationName: " "})
		wantInvalid(t, err, "StationName", search.ProblemMissing, " ")
		failed(t, src, m)
		// A source that fails gives its error and an empty answer.
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
		for _, step := range []string{"FindSystems", "FindStationNames", "Stations"} {
			src = stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port")
			calls := []string{"FindSystems"}
			switch step {
			case "FindSystems":
				src.systemsErr = cause
			case "FindStationNames":
				src.stationNamesErr = cause
				calls = append(calls, "FindStationNames")
			case "Stations":
				src.stationErr = cause
				calls = append(calls, "FindStationNames", "Stations")
			}
			m, err := search.NewService(src, fixedNow).StationMarket(ctx, stationMarketQuery("Example Port"))
			if !errors.Is(err, cause) {
				t.Errorf("%s fails: error = %v, want the source's", step, err)
			}
			failed(t, src, m, calls...)
		}
	})
}

func TestMarketOfferMarks(t *testing.T) {
	t.Run("supply", func(t *testing.T) {
		for supply, want := range map[int]bool{0: false, 1: true, 2: true, 1936721850: true} {
			for _, demand := range []int{0, 1, 2} {
				o := search.MarketOffer{Commodity: "Example Gold", Supply: supply, Demand: demand}
				if o.ForSale() != want {
					t.Errorf("supply %d, demand %d: for sale %t, want %t", supply, demand, o.ForSale(), want)
				}
			}
		}
	})
	t.Run("demand", func(t *testing.T) {
		// Spansh lists a commodity a station sells with a demand of 1,
		// which is no demand.
		for demand, want := range map[int]bool{0: false, 1: false, 2: true, 1936721850: true} {
			for _, supply := range []int{0, 1, 2} {
				o := search.MarketOffer{Commodity: "Example Gold", Supply: supply, Demand: demand}
				if o.Wanted() != want {
					t.Errorf("supply %d, demand %d: wanted %t, want %t", supply, demand, o.Wanted(), want)
				}
			}
		}
	})
	t.Run("the_least_quantities", func(t *testing.T) {
		// The marks are the least quantities of a market part's two sides,
		// one rule.
		if search.DefaultMinSupply != 1 || search.DefaultMinDemand != 2 {
			t.Errorf("least supply %d, least demand %d, want 1 and 2", search.DefaultMinSupply, search.DefaultMinDemand)
		}
		if search.SideBuy.DefaultMinQuantity() != search.DefaultMinSupply || search.SideSell.DefaultMinQuantity() != search.DefaultMinDemand {
			t.Error("the marks and the sides' least quantities differ")
		}
		at := search.MarketOffer{Supply: search.DefaultMinSupply, Demand: search.DefaultMinDemand}
		below := search.MarketOffer{Supply: search.DefaultMinSupply - 1, Demand: search.DefaultMinDemand - 1}
		if !at.ForSale() || !at.Wanted() || below.ForSale() || below.Wanted() {
			t.Errorf("at the least quantities: %t, %t; below them: %t, %t; want true, true, false, false",
				at.ForSale(), at.Wanted(), below.ForSale(), below.Wanted())
		}
		// An entry of a whole market reads its offer's marks.
		e := entry("Example Goods", "Example Gold", search.DefaultMinSupply, search.DefaultMinDemand-1)
		if !e.ForSale() || e.Wanted() {
			t.Errorf("entry: for sale %t, wanted %t, want true, false", e.ForSale(), e.Wanted())
		}
	})
}

func TestWholeMarketVerification(t *testing.T) {
	ctx := context.Background()
	other, err := search.StationQuery{ReferenceSystem: "Example System", StationName: "Example Port"}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	// wholeMarketQuery returns the query Service.StationMarket hands the
	// source: the one way to get one.
	wholeMarketQuery := func(t *testing.T) search.StationQuery {
		t.Helper()
		src := stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port")
		if _, err := search.NewService(src, fixedNow).StationMarket(ctx, stationMarketQuery("Example Port")); err != nil {
			t.Fatal(err)
		}
		return src.queries[0]
	}

	t.Run("entries_on_another_query", func(t *testing.T) {
		st := stationWithMarket("Example Port", entry("Example Goods", "Example A", 1, 0))
		wantBreach(t, search.VerifyStations(other, stationMarketPage(1, st)),
			"lists 1 market entries, and the query did not ask for the whole market")
		st.MarketEntries = nil
		if err := search.VerifyStations(other, stationMarketPage(1, st)); err != nil {
			t.Errorf("a row with no entry: %v", err)
		}
	})
	t.Run("prohibited_on_another_query", func(t *testing.T) {
		st := stationWithMarket("Example Port")
		st.ProhibitedCommodities = []string{"Example Slaves", "Example Narcotics"}
		wantBreach(t, search.VerifyStations(other, stationMarketPage(1, st)),
			"lists 2 prohibited goods, which the query did not ask for")
		// So through a station search that names no prohibited commodity,
		// which does not read them: only the whole-market query and one with
		// a prohibited commodity do.
		src := stationMarketSource(stationMarketPage(1, st), "Example Port")
		p, err := search.NewService(src, fixedNow).Stations(ctx, search.StationQuery{ReferenceSystem: "Example System", StationName: "Example Port"})
		wantBreach(t, err, "prohibited goods, which the query did not ask for")
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
	t.Run("entry_with_no_commodity", func(t *testing.T) {
		q := wholeMarketQuery(t)
		good := stationWithMarket("Example Port", entry("Example Goods", "Example A", 1, 0), entry("", "Example B", 0, 0))
		good.ProhibitedCommodities = []string{"Example Slaves"}
		if err := search.VerifyStations(q, stationMarketPage(1, good)); err != nil {
			t.Errorf("a whole market, its entries named: %v", err)
		}
		for _, name := range []string{"", "  "} {
			st := stationWithMarket("Example Port", entry("Example Goods", "Example A", 1, 0), entry("Example Goods", name, 1, 0))
			wantBreach(t, search.VerifyStations(q, stationMarketPage(1, st)), "market entry 1 names no commodity")
			src := stationMarketSource(stationMarketPage(1, st), "Example Port")
			m, err := search.NewService(src, fixedNow).StationMarket(ctx, stationMarketQuery("Example Port"))
			wantBreach(t, err, "names no commodity")
			if !reflect.DeepEqual(m, search.StationMarket{}) {
				t.Errorf("answer = %+v, want empty", m)
			}
		}
	})
	t.Run("only_the_service_asks", func(t *testing.T) {
		for _, q := range []search.StationQuery{{}, other} {
			if q.WholeMarket() || q.ReadsProhibitedCommodities() {
				t.Errorf("query %+v asks for the whole market or reads prohibited goods", q)
			}
		}
		q := wholeMarketQuery(t)
		if !q.WholeMarket() || !q.ReadsProhibitedCommodities() {
			t.Fatalf("the station market's query = %+v, want the whole market and the prohibited goods", q)
		}
		// A whole-market query handed to Service.Stations, as a caller
		// that kept one might, is never searched with as one.
		src := stationMarketSource(stationMarketPage(1, stationWithMarket("Example Port")), "Example Port")
		if _, err := search.NewService(src, fixedNow).Stations(ctx, q); err != nil {
			t.Fatal(err)
		}
		if sent := src.queries[0]; sent.WholeMarket() || sent.ReadsProhibitedCommodities() {
			t.Errorf("Service.Stations sent %+v, want neither the whole market nor the prohibited goods", sent)
		}
		withEntries := stationWithMarket("Example Port", entry("Example Goods", "Example A", 1, 0))
		src = stationMarketSource(stationMarketPage(1, withEntries), "Example Port")
		_, err := search.NewService(src, fixedNow).Stations(ctx, q)
		wantBreach(t, err, "the query did not ask for the whole market")
	})
}
