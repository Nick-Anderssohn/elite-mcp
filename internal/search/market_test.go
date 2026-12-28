package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// commodityNames are spellings from Spansh's market list. Platinum Alloy
// comes before Platinum on purpose: an exact name must win over a longer one
// that contains it, whatever the list's order.
var commodityNames = []string{
	"Agronomic Treatment", "Gold", "Low Temperature Diamonds", "Platinum Alloy", "Platinum", "Tritium",
}

func marketSource(page search.StationPage) *fakeSource {
	return &fakeSource{
		systems: []search.System{sol},
		page:    page,
		names:   map[search.OpenVocabulary][]string{search.VocabCommodity: commodityNames},
	}
}

func marketQuery(commodity string, side search.TradeSide, minQuantity int) search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol",
		Market:          &search.MarketFilter{Commodity: commodity, Side: side, MinQuantity: minQuantity},
	}
}

// windowed returns q as the source receives it from a Service on the clock
// now: normalised, resolved, and with its market window. That is the only
// way to get a query with a window.
func windowed(t *testing.T, q search.StationQuery, now func() time.Time) search.StationQuery {
	t.Helper()
	src := marketSource(search.StationPage{})
	if _, err := search.NewService(src, now).Stations(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if len(src.queries) != 1 {
		t.Fatalf("source queried %d times, want once", len(src.queries))
	}
	return src.queries[0]
}

// marketRow is a station whose market offers commodity, updated age before
// fixedNow.
func marketRow(id uint64, distance float64, offer search.MarketOffer, age time.Duration) search.Station {
	return search.Station{
		MarketID:        id,
		Name:            "Station " + string(rune('A'+id%26)),
		Class:           search.ClassStation,
		DistanceLY:      distance,
		LargestPad:      search.PadLarge,
		Market:          &offer,
		MarketUpdatedAt: fixedNow().Add(-age),
	}
}

func TestNormalizeMarketDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   search.StationQuery
		want search.StationQuery
	}{
		{
			name: "bare market part",
			in:   marketQuery("  Tritium\t", search.SideBuy, 0),
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Market:          &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: search.DefaultMinSupply},
				MaxAgeDays:      search.DefaultMarketMaxAgeDays,
				Location:        search.LocationAny,
				Sort:            stationsBy(search.SortPrice, search.SortAscending),
				Limit:           search.DefaultLimit,
			},
		},
		{
			// Spansh writes "no demand" as 1, so selling defaults above it.
			name: "bare market part, selling",
			in:   marketQuery("Tritium", search.SideSell, 0),
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Market:          &search.MarketFilter{Commodity: "Tritium", Side: search.SideSell, MinQuantity: search.DefaultMinDemand},
				MaxAgeDays:      search.DefaultMarketMaxAgeDays,
				Location:        search.LocationAny,
				Sort:            stationsBy(search.SortPrice, search.SortDescending),
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "given values kept",
			in: func() search.StationQuery {
				q := marketQuery("Platinum", search.SideSell, 500)
				q.MaxAgeDays = search.MaxAgeDaysLimit
				q.Sort.By = search.SortDistance
				return q
			}(),
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Market:          &search.MarketFilter{Commodity: "Platinum", Side: search.SideSell, MinQuantity: 500},
				MaxAgeDays:      search.MaxAgeDaysLimit,
				Location:        search.LocationAny,
				Sort:            nearestStations,
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "least age limit and quantity kept",
			in: func() search.StationQuery {
				q := marketQuery("Gold", search.SideBuy, 1)
				q.MaxAgeDays = 1
				return q
			}(),
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Market:          &search.MarketFilter{Commodity: "Gold", Side: search.SideBuy, MinQuantity: 1},
				MaxAgeDays:      1,
				Location:        search.LocationAny,
				Sort:            stationsBy(search.SortPrice, search.SortAscending),
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "no market part: distance sort, age limit unused",
			in:   search.StationQuery{ReferenceSystem: "Sol", MaxAgeDays: 7},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				MaxAgeDays:      7,
				Location:        search.LocationAny,
				Sort:            nearestStations,
				Limit:           search.DefaultLimit,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var before search.MarketFilter
			if tc.in.Market != nil {
				before = *tc.in.Market
			}
			got, err := tc.in.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Normalize =\n%+v %+v\nwant\n%+v %+v", got, got.Market, tc.want, tc.want.Market)
			}
			if _, ok := got.MarketWindow(); ok {
				t.Error("Normalize set a market window; only Service may")
			}
			if tc.in.Market != nil {
				if got.Market == tc.in.Market {
					t.Error("Normalize returned the caller's market part, not a copy")
				}
				if *tc.in.Market != before {
					t.Errorf("Normalize changed the caller's market part: %+v, was %+v", *tc.in.Market, before)
				}
			}
			again, err := got.Normalize()
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Errorf("Normalize is not idempotent: %+v, %v", again, err)
			}
		})
	}
}

func TestNormalizeMarketRejects(t *testing.T) {
	market := func(mod func(*search.StationQuery)) search.StationQuery {
		q := marketQuery("Tritium", search.SideBuy, 1000)
		mod(&q)
		return q
	}
	tests := []struct {
		name    string
		in      search.StationQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"empty commodity", market(func(q *search.StationQuery) { q.Market.Commodity = "" }),
			"Commodity", search.ProblemMissing, ""},
		{"blank commodity", market(func(q *search.StationQuery) { q.Market.Commodity = "  \t" }),
			"Commodity", search.ProblemMissing, "  \t"},
		{"no side", market(func(q *search.StationQuery) { q.Market.Side = "" }),
			"Side", search.ProblemMissing, ""},
		{"side outside the set", market(func(q *search.StationQuery) { q.Market.Side = "trade" }),
			"Side", search.ProblemNotInSet, "trade"},
		{"side in the wrong case", market(func(q *search.StationQuery) { q.Market.Side = "Buy" }),
			"Side", search.ProblemNotInSet, "Buy"},
		{"minimum quantity below 1", market(func(q *search.StationQuery) { q.Market.MinQuantity = -1 }),
			"MinQuantity", search.ProblemNegative, "-1"},
		{"age limit below 1", market(func(q *search.StationQuery) { q.MaxAgeDays = -1 }),
			"MaxAgeDays", search.ProblemNegative, "-1"},
		{"age limit above the greatest", market(func(q *search.StationQuery) { q.MaxAgeDays = search.MaxAgeDaysLimit + 1 }),
			"MaxAgeDays", search.ProblemAboveMax, "366"},
		{"unknown sort", market(func(q *search.StationQuery) { q.Sort.By = "profit" }),
			"Sort.By", search.ProblemNotInSet, "profit"},
		{"price sort with no market part", search.StationQuery{ReferenceSystem: "Sol", Sort: stationsBy(search.SortPrice, "")},
			"Sort.By", search.ProblemNotInSet, "price"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("Normalize error = %v, want *InvalidQueryError", err)
			}
			if iq.Field != tc.field || iq.Problem != tc.problem || iq.Value != tc.value {
				t.Errorf("error = %+v, want field %q, problem %q, value %q", *iq, tc.field, tc.problem, tc.value)
			}
			if !reflect.DeepEqual(got, search.StationQuery{}) {
				t.Errorf("Normalize returned a query with its error: %+v", got)
			}
		})
	}
}

// TestMarketQueryAlwaysHasFreshnessWindow checks that no market search can
// run without a window: the service always sets one, nothing else can, and a
// market query without one cannot pass verification.
func TestMarketQueryAlwaysHasFreshnessWindow(t *testing.T) {
	t.Run("every market query reaching the source has one", func(t *testing.T) {
		for _, side := range search.AllTradeSides() {
			for _, age := range []int{0, 1, 30, search.MaxAgeDaysLimit} {
				for _, sort := range []search.StationSort{"", search.SortPrice, search.SortDistance} {
					q := marketQuery("tritium", side, 0)
					q.MaxAgeDays, q.Sort.By = age, sort
					got := windowed(t, q, fixedNow)
					if _, ok := got.MarketWindow(); !ok {
						t.Errorf("side %s, age %d, sort %q: the source got a market query with no window", side, age, sort)
					}
				}
			}
		}
	})
	t.Run("a query with no market part has none", func(t *testing.T) {
		src := marketSource(goodPage())
		if _, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol", MaxAgeDays: 3}); err != nil {
			t.Fatal(err)
		}
		if _, ok := src.queries[0].MarketWindow(); ok {
			t.Error("a query with no market part got a market window")
		}
	})
	t.Run("a window brought from an earlier search is replaced", func(t *testing.T) {
		old := windowed(t, marketQuery("Tritium", search.SideBuy, 1), func() time.Time { return fixedNow().AddDate(-1, 0, 0) })
		w, _ := windowed(t, old, fixedNow).MarketWindow()
		if want := fixedNow().Add(24 * time.Hour); !w.To.Equal(want) {
			t.Errorf("window ends %v, want %v from the service's own clock", w.To, want)
		}
		old.Market, old.Sort = nil, nearestStations
		src := marketSource(goodPage())
		if _, err := search.NewService(src, fixedNow).Stations(context.Background(), old); err != nil {
			t.Fatal(err)
		}
		if _, ok := src.queries[0].MarketWindow(); ok {
			t.Error("a query with no market part kept a window it brought with it")
		}
	})
	t.Run("Normalize sets none", func(t *testing.T) {
		n, err := marketQuery("Tritium", search.SideBuy, 1).Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := n.MarketWindow(); ok {
			t.Error("Normalize set a market window")
		}
	})
	t.Run("verification refuses a market query with none", func(t *testing.T) {
		n, err := marketQuery("Tritium", search.SideBuy, 1).Normalize()
		if err != nil {
			t.Fatal(err)
		}
		err = search.VerifyStations(n, search.StationPage{})
		var ce *search.SourceContractError
		if err == nil || errors.As(err, &ce) {
			t.Fatalf("VerifyStations = %v, want an error that does not blame the source", err)
		}
	})
	t.Run("no caller can set one", func(t *testing.T) {
		typ := reflect.TypeFor[search.StationQuery]()
		found := false
		for i := range typ.NumField() {
			f := typ.Field(i)
			if f.Type != reflect.TypeFor[search.TimeWindow]() {
				continue
			}
			found = true
			if f.IsExported() {
				t.Errorf("StationQuery.%s is exported; only Service may set the window", f.Name)
			}
		}
		if !found {
			t.Error("StationQuery holds no TimeWindow")
		}
	})
}

func TestFreshnessWindowFromClock(t *testing.T) {
	// A clock in a zone other than UTC: the window is in UTC all the same.
	local := time.Date(2026, 12, 5, 2, 30, 0, 0, time.FixedZone("UTC+5:30", 5*3600+1800))
	clock := func() time.Time { return local }
	day := 24 * time.Hour
	for _, tc := range []struct {
		name string
		age  int
		days int
	}{
		{"default age limit", 0, search.DefaultMarketMaxAgeDays},
		{"one day", 1, 1},
		{"greatest age limit", search.MaxAgeDaysLimit, search.MaxAgeDaysLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := marketQuery("Tritium", search.SideBuy, 1)
			q.MaxAgeDays = tc.age
			w, ok := windowed(t, q, clock).MarketWindow()
			if !ok {
				t.Fatal("no window")
			}
			wantFrom := local.UTC().Add(-time.Duration(tc.days) * day)
			wantTo := local.UTC().Add(day)
			if !w.From.Equal(wantFrom) || !w.To.Equal(wantTo) {
				t.Errorf("window = %v to %v, want %v to %v", w.From, w.To, wantFrom, wantTo)
			}
			if w.From.Location() != time.UTC || w.To.Location() != time.UTC {
				t.Errorf("window is in %v and %v, want UTC", w.From.Location(), w.To.Location())
			}
		})
	}
	t.Run("the clock is read on every search", func(t *testing.T) {
		now := fixedNow()
		clock := func() time.Time { now = now.Add(time.Hour); return now }
		q := marketQuery("Tritium", search.SideBuy, 1)
		src := marketSource(search.StationPage{})
		svc := search.NewService(src, clock)
		for range 2 {
			if _, err := svc.Stations(context.Background(), q); err != nil {
				t.Fatal(err)
			}
		}
		w1, _ := src.queries[0].MarketWindow()
		w2, _ := src.queries[1].MarketWindow()
		if w2.From.Sub(w1.From) != time.Hour || w2.To.Sub(w1.To) != time.Hour {
			t.Errorf("windows %v and %v are not an hour apart", w1, w2)
		}
	})
	t.Run("rows are verified against the service's window", func(t *testing.T) {
		offer := search.MarketOffer{Commodity: "Tritium", BuyPrice: 50000, Supply: 2000}
		for _, tc := range []struct {
			name string
			age  time.Duration
			ok   bool
		}{
			{"inside", 71 * time.Hour, true},
			{"older than the default limit", 73 * time.Hour, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				src := marketSource(search.StationPage{Stations: []search.Station{marketRow(1, 5, offer, tc.age)}, Total: 1})
				_, err := search.NewService(src, fixedNow).Stations(context.Background(), marketQuery("Tritium", search.SideBuy, 1))
				var ce *search.SourceContractError
				if tc.ok && err != nil {
					t.Fatalf("error = %v, want none", err)
				}
				if !tc.ok && !errors.As(err, &ce) {
					t.Fatalf("error = %v, want *SourceContractError", err)
				}
			})
		}
	})
}

func TestResolveCommodity(t *testing.T) {
	for _, tc := range []struct{ given, want string }{
		{"Tritium", "Tritium"},
		{"tritium", "Tritium"},
		{"  TRITIUM\t", "Tritium"},
		{"agronomic-treatment", "Agronomic Treatment"},
		{"Agronomic  Treatment.", "Agronomic Treatment"},
		{"lowtemperaturediamonds", "Low Temperature Diamonds"},
		{"Low_Temperature_Diamonds", "Low Temperature Diamonds"},
	} {
		t.Run(tc.given, func(t *testing.T) {
			src := marketSource(search.StationPage{})
			q := marketQuery(tc.given, search.SideBuy, 0)
			p, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Stations"}) {
				t.Errorf("calls = %q, want the system, then the names, then the search", src.calls)
			}
			if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabCommodity}) {
				t.Errorf("vocabularies fetched = %q, want commodity", src.vocabs)
			}
			if got := src.queries[0].Market.Commodity; got != tc.want {
				t.Errorf("source searched for %q, want the source's spelling %q", got, tc.want)
			}
			want := search.MarketFilter{Commodity: tc.want, Side: search.SideBuy, MinQuantity: search.DefaultMinSupply}
			if p.Market == nil || *p.Market != want {
				t.Errorf("page market = %+v, want %+v on a page with no rows", p.Market, want)
			}
			if q.Market.Commodity != tc.given {
				t.Errorf("the caller's query changed to %q", q.Market.Commodity)
			}
		})
	}
	t.Run("rows pass with the resolved name", func(t *testing.T) {
		page := search.StationPage{Stations: []search.Station{
			marketRow(1, 9, search.MarketOffer{Commodity: "Gold", SellPrice: 60000, Demand: 4000}, time.Hour),
			marketRow(2, 3, search.MarketOffer{Commodity: "Gold", SellPrice: 58000, Demand: 1000}, 2*time.Hour),
		}, Total: 2}
		src := marketSource(page)
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), marketQuery("GOLD", search.SideSell, 1000))
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Stations) != 2 || p.Market == nil || p.Market.Commodity != "Gold" {
			t.Errorf("page = %+v, market %+v; want both rows and the market part with Gold", p, p.Market)
		}
	})
	t.Run("no names fetched without a market part", func(t *testing.T) {
		src := marketSource(goodPage())
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol"})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(src.calls, "Names") {
			t.Error("a query with no market part fetched names")
		}
		if p.Market != nil {
			t.Errorf("page market = %+v, want nil", p.Market)
		}
	})
	t.Run("an error fetching names passes through, and no search runs", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
		src := marketSource(search.StationPage{})
		src.namesErr = cause
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), marketQuery("Tritium", search.SideBuy, 1))
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("the search ran after the names could not be fetched")
		}
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
}

func TestExactNameBeatsLongerName(t *testing.T) {
	for _, given := range []string{"Platinum", "platinum", " PLATINUM "} {
		t.Run(given, func(t *testing.T) {
			if m, ok, _ := match.Match(given, commodityNames); !ok || m != "Platinum" {
				t.Errorf("Match(%q) = %q, %t; want Platinum", given, m, ok)
			}
			src := marketSource(search.StationPage{})
			if _, err := search.NewService(src, fixedNow).Stations(context.Background(), marketQuery(given, search.SideSell, 500)); err != nil {
				t.Fatal(err)
			}
			if got := src.queries[0].Market.Commodity; got != "Platinum" {
				t.Errorf("source searched for %q, want Platinum", got)
			}
		})
	}
	t.Run("the longer name is still found by its own name", func(t *testing.T) {
		if m, ok, _ := match.Match("platinum alloy", commodityNames); !ok || m != "Platinum Alloy" {
			t.Errorf("Match = %q, %t; want Platinum Alloy", m, ok)
		}
	})
}

func TestUnknownCommodityStopsSearch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		given       string
		suggestions []string
	}{
		{"misspelt", "Tritum", []string{"Tritium"}},
		{"part of names", "platin", []string{"Platinum", "Platinum Alloy"}},
		{"nothing close", "Zzzzqqq", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := marketSource(goodPage())
			p, err := search.NewService(src, fixedNow).Stations(context.Background(), marketQuery(tc.given, search.SideBuy, 1))
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Vocabulary != search.VocabCommodity || un.Name != tc.given || !slices.Equal(un.Suggestions, tc.suggestions) {
				t.Errorf("error = %+v, want vocabulary commodity, name %q, suggestions %q", *un, tc.given, tc.suggestions)
			}
			if slices.Contains(src.calls, "Stations") {
				t.Error("the search ran with a name the source does not list")
			}
			if !reflect.DeepEqual(p, search.StationPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
}

// buyQuery asks to buy at least 1000 Tritium, cheapest first, on fixedNow.
func buyQuery(t *testing.T) search.StationQuery {
	t.Helper()
	q := marketQuery("Tritium", search.SideBuy, 1000)
	q.Limit = 5
	return windowed(t, q, fixedNow)
}

// sellQuery asks to sell at least 500 Platinum, best-paying first, on
// fixedNow.
func sellQuery(t *testing.T) search.StationQuery {
	t.Helper()
	q := marketQuery("Platinum", search.SideSell, 500)
	q.Limit = 5
	return windowed(t, q, fixedNow)
}

// defaultSellQuery is sellQuery with no minimum demand given, so Normalize
// applies the selling default.
func defaultSellQuery(t *testing.T) search.StationQuery {
	t.Helper()
	q := marketQuery("Platinum", search.SideSell, 0)
	q.Limit = 5
	return windowed(t, q, fixedNow)
}

func buyPage() search.StationPage {
	return search.StationPage{Stations: []search.Station{
		marketRow(1, 30, search.MarketOffer{Commodity: "Tritium", BuyPrice: 40000, Supply: 1000}, 2*time.Hour),
		marketRow(2, 4, search.MarketOffer{Commodity: "Tritium", BuyPrice: 40000, Supply: 9000, SellPrice: 39000}, 50*time.Hour),
		marketRow(3, 12, search.MarketOffer{Commodity: "Tritium", BuyPrice: 52000, Supply: 1200, Demand: 0}, 10*time.Minute),
	}, Total: 3}
}

func sellPage() search.StationPage {
	return search.StationPage{Stations: []search.Station{
		marketRow(1, 20, search.MarketOffer{Commodity: "Platinum", SellPrice: 250000, Demand: 500}, time.Hour),
		marketRow(2, 2, search.MarketOffer{Commodity: "Platinum", SellPrice: 250000, Demand: 8000}, 70*time.Hour),
		marketRow(3, 9, search.MarketOffer{Commodity: "Platinum", SellPrice: 190000, Demand: 600, BuyPrice: 0, Supply: 0}, 0),
	}, Total: 3}
}

func TestVerifyMarketAccepts(t *testing.T) {
	t.Run("buying, cheapest first", func(t *testing.T) {
		if err := search.VerifyStations(buyQuery(t), buyPage()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("selling, best-paying first", func(t *testing.T) {
		if err := search.VerifyStations(sellQuery(t), sellPage()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty page", func(t *testing.T) {
		if err := search.VerifyStations(buyQuery(t), search.StationPage{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("market data at both ends of the window", func(t *testing.T) {
		q := buyQuery(t)
		w, _ := q.MarketWindow()
		p := buyPage()
		p.Stations[0].MarketUpdatedAt = w.From
		p.Stations[1].MarketUpdatedAt = w.To
		if err := search.VerifyStations(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("sorted by distance, prices in any order", func(t *testing.T) {
		q := marketQuery("Tritium", search.SideBuy, 1000)
		q.Sort, q.Limit = nearestStations, 5
		p := buyPage()
		slices.SortFunc(p.Stations, func(a, b search.Station) int { return int(a.DistanceLY - b.DistanceLY) })
		if err := search.VerifyStations(windowed(t, q, fixedNow), p); err != nil {
			t.Fatal(err)
		}
	})
}

func TestVerifyMarketRejects(t *testing.T) {
	tests := []struct {
		name   string
		query  func(*testing.T) search.StationQuery
		page   func() search.StationPage
		mod    func(q search.StationQuery, p *search.StationPage)
		detail string // part of the error's Detail
	}{
		{"no offer for the commodity", buyQuery, buyPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[1].Market = nil
		}, "row 1 (market 2, \"Station C\"): has no offer for Tritium"},
		{"offer for another commodity", buyQuery, buyPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[2].Market.Commodity = "Hydrogen Fuel"
		}, "has no offer for Tritium"},
		{"too little supply when buying", buyQuery, buyPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[0].Market.Supply = 999
		}, "supply 999 is below the minimum of 1000"},
		{"too little demand when selling", sellQuery, sellPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[2].Market.Demand = 499
		}, "demand 499 is below the minimum of 500"},
		// Spansh writes "no demand" as 1: an exporter's row. The default
		// minimum when selling keeps it out.
		{"no demand when selling with the default minimum", defaultSellQuery, sellPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[2].Market.Demand = 1
		}, "demand 1 is below the minimum of 2"},
		{"market data older than the window", buyQuery, buyPage, func(q search.StationQuery, p *search.StationPage) {
			w, _ := q.MarketWindow()
			p.Stations[2].MarketUpdatedAt = w.From.Add(-time.Second)
		}, "outside the window"},
		{"market data newer than the window", sellQuery, sellPage, func(q search.StationQuery, p *search.StationPage) {
			w, _ := q.MarketWindow()
			p.Stations[0].MarketUpdatedAt = w.To.Add(time.Second)
		}, "outside the window"},
		{"no market time", buyQuery, buyPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[1].MarketUpdatedAt = time.Time{}
		}, "outside the window"},
		{"out of price order when buying", buyQuery, buyPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[1].Market.BuyPrice = 39999
		}, "rows 0 and 1 are not in order of buy price, cheapest first: 40000 before 39999"},
		{"out of price order when selling", sellQuery, sellPage, func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[2].Market.SellPrice = 250001
		}, "rows 1 and 2 are not in order of sell price, best-paying first: 250000 before 250001"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q, p := tc.query(t), tc.page()
			if err := search.VerifyStations(q, p); err != nil {
				t.Fatalf("the unchanged page fails: %v", err)
			}
			tc.mod(q, &p)
			err := search.VerifyStations(q, p)
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("VerifyStations = %v, want *SourceContractError", err)
			}
			if !strings.Contains(ce.Detail, tc.detail) {
				t.Errorf("Detail = %q, want it to contain %q", ce.Detail, tc.detail)
			}
		})
	}
}

func TestVerifyPriceSortNeedsAMarketPart(t *testing.T) {
	q := strictQuery(t)
	q.Sort.By = search.SortPrice
	err := search.VerifyStations(q, strictPage())
	var ce *search.SourceContractError
	if err == nil || errors.As(err, &ce) {
		t.Fatalf("VerifyStations with a price sort and no market part = %v, want an error that does not blame the source", err)
	}
}

func TestMarketOfferFor(t *testing.T) {
	offer := search.MarketOffer{Commodity: "Tritium", BuyPrice: 11, SellPrice: 22, Supply: 33, Demand: 44}
	for _, tc := range []struct {
		side            search.TradeSide
		price, quantity int
	}{
		{search.SideBuy, 11, 33},
		{search.SideSell, 22, 44},
	} {
		t.Run(string(tc.side), func(t *testing.T) {
			price, quantity := offer.For(tc.side)
			if price != tc.price || quantity != tc.quantity {
				t.Errorf("For(%s) = %d, %d; want %d, %d", tc.side, price, quantity, tc.price, tc.quantity)
			}
		})
	}
}
