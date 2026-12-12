package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// rareGoodsQuery asks for the stations rare goods come from, near Sol.
func rareGoodsQuery() search.StationQuery {
	return search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true}
}

// homeGood is a market offer the source marks both as a rare good and as
// coming from the station whose offer it is.
func homeGood(name string) search.MarketOffer {
	return search.MarketOffer{Commodity: name, BuyPrice: 3500, SellPrice: 3500, Supply: 24, Demand: 1, Rare: true, HomeStation: true}
}

// rareRow is a station whose market lists goods, updated age before
// fixedNow.
func rareRow(id uint64, distance float64, age time.Duration, goods ...search.MarketOffer) search.Station {
	return search.Station{
		MarketID:        id,
		Name:            "Station " + string(rune('A'+id%26)),
		Class:           search.ClassStation,
		DistanceLY:      distance,
		LargestPad:      search.PadLarge,
		RareGoods:       goods,
		MarketUpdatedAt: fixedNow().Add(-age),
	}
}

// rarePage is a page of three rows that answer a rare goods query on
// fixedNow, nearest first.
func rarePage() search.StationPage {
	return search.StationPage{Stations: []search.Station{
		rareRow(1, 4.38, 2*time.Hour, homeGood("Centauri Mega Gin"), homeGood("The Hutton Mug")),
		rareRow(2, 11.8, 10*24*time.Hour, homeGood("Indi Bourbon")),
		rareRow(3, 19.34, 29*24*time.Hour, homeGood("Ophiuch Exino Artefacts")),
	}, Total: 4}
}

func TestRareGoodsQuery(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		got, err := rareGoodsQuery().Normalize()
		if err != nil {
			t.Fatal(err)
		}
		want := search.StationQuery{
			ReferenceSystem: "Sol",
			HomeRareGoods:   true,
			MaxAgeDays:      search.DefaultRareGoodsMaxAgeDays,
			Location:        search.LocationAny,
			Sort:            search.SortDistance,
			Limit:           search.DefaultLimit,
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Normalize =\n%+v\nwant\n%+v", got, want)
		}
		if search.DefaultRareGoodsMaxAgeDays != 30 {
			t.Errorf("DefaultRareGoodsMaxAgeDays = %d, want 30", search.DefaultRareGoodsMaxAgeDays)
		}
		if _, ok := got.MarketWindow(); ok {
			t.Error("Normalize set a market window; only Service may")
		}
		again, err := got.Normalize()
		if err != nil || !reflect.DeepEqual(again, got) {
			t.Errorf("Normalize is not idempotent: %+v, %v", again, err)
		}
	})
	t.Run("max_age_given", func(t *testing.T) {
		for _, age := range []int{1, 3, search.MaxAgeDaysLimit} {
			q := rareGoodsQuery()
			q.MaxAgeDays = age
			got, err := q.Normalize()
			if err != nil {
				t.Fatalf("age %d: %v", age, err)
			}
			if got.MaxAgeDays != age {
				t.Errorf("age %d became %d", age, got.MaxAgeDays)
			}
		}
		q := rareGoodsQuery()
		q.MaxAgeDays = -1
		_, err := q.Normalize()
		wantInvalid(t, err, "MaxAgeDays", search.ProblemNegative, "-1")
		q.MaxAgeDays = search.MaxAgeDaysLimit + 1
		_, err = q.Normalize()
		wantInvalid(t, err, "MaxAgeDays", search.ProblemAboveMax, "366")
	})
	t.Run("with_a_commodity", func(t *testing.T) {
		q := rareGoodsQuery()
		q.Market = &search.MarketFilter{Commodity: "Lavian Brandy", Side: search.SideBuy}
		got, err := q.Normalize()
		wantInvalid(t, err, "HomeRareGoods", search.ProblemNotInSet, "true")
		if !reflect.DeepEqual(got, search.StationQuery{}) {
			t.Errorf("Normalize returned a query with its error: %+v", got)
		}
	})
	t.Run("with_ships_or_modules", func(t *testing.T) {
		ships := rareGoodsQuery()
		ships.Ships = []string{"Anaconda"}
		_, err := ships.Normalize()
		wantInvalid(t, err, "HomeRareGoods", search.ProblemNotInSet, "true")

		modules := rareGoodsQuery()
		modules.Modules = []search.ModuleFilter{{Name: "Fuel Scoop"}}
		_, err = modules.Normalize()
		wantInvalid(t, err, "HomeRareGoods", search.ProblemNotInSet, "true")
	})
	t.Run("by_price", func(t *testing.T) {
		q := rareGoodsQuery()
		q.Sort = search.SortPrice
		_, err := q.Normalize()
		wantInvalid(t, err, "Sort", search.ProblemNotInSet, "price")

		q.Sort = search.SortDistance
		if _, err := q.Normalize(); err != nil {
			t.Errorf("a sort by distance: %v", err)
		}
	})
}

// rareSearch runs q through a Service on fixedNow over a source that answers
// with page, and returns the page, the query the source got and the error.
func rareSearch(t *testing.T, q search.StationQuery, page search.StationPage) (search.StationPage, *search.StationQuery, error) {
	t.Helper()
	src := marketSource(page)
	p, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
	if len(src.queries) != 1 {
		return p, nil, err
	}
	return p, &src.queries[0], err
}

// wantRefusedPage fails the test unless err is a *SourceContractError whose
// detail mentions part, and p is empty.
func wantRefusedPage(t *testing.T, p search.StationPage, err error, part string) {
	t.Helper()
	wantBreach(t, err, part)
	if !reflect.DeepEqual(p, search.StationPage{}) {
		t.Errorf("page = %+v, want empty", p)
	}
}

func TestRareGoodsSearch(t *testing.T) {
	day := 24 * time.Hour
	t.Run("window_from_the_clock", func(t *testing.T) {
		for _, tc := range []struct {
			age, days int
		}{{0, search.DefaultRareGoodsMaxAgeDays}, {7, 7}} {
			q := rareGoodsQuery()
			q.MaxAgeDays = tc.age
			_, got, err := rareSearch(t, q, search.StationPage{})
			if err != nil {
				t.Fatal(err)
			}
			if got == nil {
				t.Fatal("no search reached the source")
			}
			w, ok := got.MarketWindow()
			if !ok {
				t.Fatalf("age %d: the source got a rare goods query with no market window", tc.age)
			}
			wantFrom, wantTo := fixedNow().Add(-time.Duration(tc.days)*day), fixedNow().Add(day)
			if !w.From.Equal(wantFrom) || !w.To.Equal(wantTo) {
				t.Errorf("age %d: window %v to %v, want %v to %v", tc.age, w.From, w.To, wantFrom, wantTo)
			}
			if got.Market != nil || got.Sort != search.SortDistance {
				t.Errorf("age %d: market part %+v, sort %q; want none, by distance", tc.age, got.Market, got.Sort)
			}
			if _, ok := got.ShipyardWindow(); ok {
				t.Errorf("age %d: a shipyard window", tc.age)
			}
		}

		// A window brought from an earlier search is replaced.
		old := windowed(t, rareGoodsQuery(), func() time.Time { return fixedNow().AddDate(-1, 0, 0) })
		_, got, err := rareSearch(t, old, search.StationPage{})
		if err != nil {
			t.Fatal(err)
		}
		if w, _ := got.MarketWindow(); !w.To.Equal(fixedNow().Add(day)) {
			t.Errorf("window ends %v, want it from the service's own clock", w.To)
		}

		// Verification refuses such a query with no window, and does not
		// blame the source: only Service sets the window.
		n, err := rareGoodsQuery().Normalize()
		if err != nil {
			t.Fatal(err)
		}
		err = search.VerifyStations(n, search.StationPage{})
		var ce *search.SourceContractError
		if err == nil || errors.As(err, &ce) {
			t.Errorf("VerifyStations = %v, want an error that does not blame the source", err)
		}
	})
	t.Run("rows_pass", func(t *testing.T) {
		p, _, err := rareSearch(t, rareGoodsQuery(), rarePage())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(p.Stations, rarePage().Stations) {
			t.Errorf("rows =\n%+v\nwant them as the source gave them\n%+v", p.Stations, rarePage().Stations)
		}
		if p.Market != nil {
			t.Errorf("page market = %+v, want nil", p.Market)
		}

		// Market data at both ends of the window passes.
		q := windowed(t, rareGoodsQuery(), fixedNow)
		w, _ := q.MarketWindow()
		page := rarePage()
		page.Stations[0].MarketUpdatedAt = w.From
		page.Stations[2].MarketUpdatedAt = w.To
		if err := search.VerifyStations(q, page); err != nil {
			t.Errorf("the ends of the window: %v", err)
		}
	})
	t.Run("a_row_with_no_home_rare_good", func(t *testing.T) {
		page := rarePage()
		page.Stations[1].RareGoods = nil
		p, _, err := rareSearch(t, rareGoodsQuery(), page)
		wantRefusedPage(t, p, err, "row 1 (market 2, \"Station C\"): lists no rare good that comes from it")

		for _, tc := range []struct {
			name string
			mark func(*search.MarketOffer)
		}{
			{"rare only", func(o *search.MarketOffer) { o.HomeStation = false }},
			{"home only", func(o *search.MarketOffer) { o.Rare = false }},
			{"neither", func(o *search.MarketOffer) { o.Rare, o.HomeStation = false, false }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				page := rarePage()
				o := homeGood("Aepyornis Egg")
				tc.mark(&o)
				page.Stations[0].RareGoods = append(page.Stations[0].RareGoods, o)
				p, _, err := rareSearch(t, rareGoodsQuery(), page)
				wantRefusedPage(t, p, err, "lists Aepyornis Egg among the rare goods that come from it")
			})
		}
	})
	t.Run("market_outside_the_window", func(t *testing.T) {
		page := rarePage()
		page.Stations[2].MarketUpdatedAt = fixedNow().Add(-time.Duration(search.DefaultRareGoodsMaxAgeDays)*day - time.Second)
		p, _, err := rareSearch(t, rareGoodsQuery(), page)
		wantRefusedPage(t, p, err, "outside the window")

		page = rarePage()
		page.Stations[0].MarketUpdatedAt = time.Time{}
		p, _, err = rareSearch(t, rareGoodsQuery(), page)
		wantRefusedPage(t, p, err, "outside the window")

		// The same row passes with an age limit of its own that holds it.
		page = rarePage()
		page.Stations[2].MarketUpdatedAt = fixedNow().Add(-40 * day)
		q := rareGoodsQuery()
		q.MaxAgeDays = 41
		if _, _, err := rareSearch(t, q, page); err != nil {
			t.Errorf("with 41 days: %v", err)
		}
	})
	t.Run("out_of_distance_order", func(t *testing.T) {
		page := rarePage()
		page.Stations[1].DistanceLY = 20
		p, _, err := rareSearch(t, rareGoodsQuery(), page)
		wantRefusedPage(t, p, err, "rows 1 and 2 are not in order of distance")

		// Every rule of any station query still holds.
		q := rareGoodsQuery()
		q.MaxDistanceLY = 15
		p, _, err = rareSearch(t, q, rarePage())
		wantRefusedPage(t, p, err, "beyond the limit of 15 ly")
	})
	t.Run("goods_are_trimmed", func(t *testing.T) {
		var six []search.MarketOffer
		for _, name := range []string{"A Gin", "B Mug", "C Bourbon", "D Brandy", "E Tea", "F Wine"} {
			six = append(six, homeGood(name))
		}
		page := rarePage()
		page.Stations[0].RareGoods = six
		page.Stations[1].RareGoods = six[:search.MaxRareGoods]
		p, _, err := rareSearch(t, rareGoodsQuery(), page)
		if err != nil {
			t.Fatal(err)
		}
		if search.MaxRareGoods != 4 {
			t.Errorf("MaxRareGoods = %d, want 4", search.MaxRareGoods)
		}
		if got := p.Stations[0].RareGoods; !slices.Equal(got, six[:search.MaxRareGoods]) || p.Stations[0].RareGoodsOmitted != 2 {
			t.Errorf("row 0 keeps %+v and leaves out %d; want the first %d and 2 left out", got, p.Stations[0].RareGoodsOmitted, search.MaxRareGoods)
		}
		if got := p.Stations[1].RareGoods; !slices.Equal(got, six[:search.MaxRareGoods]) || p.Stations[1].RareGoodsOmitted != 0 {
			t.Errorf("row 1 keeps %+v and leaves out %d; want all %d and none left out", got, p.Stations[1].RareGoodsOmitted, search.MaxRareGoods)
		}
		if got := p.Stations[2]; len(got.RareGoods) != 1 || got.RareGoodsOmitted != 0 {
			t.Errorf("row 2 = %+v, want its one good and none left out", got)
		}
		if len(page.Stations[0].RareGoods) != 6 {
			t.Error("trimming changed the source's row")
		}
		p.Stations[0].RareGoods[0].Commodity = "changed"
		if six[0].Commodity == "changed" {
			t.Error("the kept goods share the source's slice")
		}
	})
	t.Run("a_named_offer_keeps_its_marks", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			rare, home  bool
			description string
		}{
			{"rare and home", true, true, "the station a rare good comes from"},
			{"rare only", true, false, "another station's rare good"},
			{"ordinary", false, false, "an ordinary commodity"},
			// Verification asks nothing of the marks: a home mark with no
			// rare mark is passed on as the source gave it.
			{"home only", false, true, "a mark the source has not been seen to give"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				offer := search.MarketOffer{Commodity: "Tritium", BuyPrice: 3500, Supply: 24, Demand: 1, Rare: tc.rare, HomeStation: tc.home}
				page := search.StationPage{Stations: []search.Station{marketRow(1, 4, offer, time.Hour)}, Total: 1}
				p, _, err := rareSearch(t, marketQuery("Tritium", search.SideBuy, 1), page)
				if err != nil {
					t.Fatalf("%s: %v", tc.description, err)
				}
				if got := p.Stations[0].Market; got == nil || *got != offer {
					t.Errorf("%s: offer = %+v, want %+v", tc.description, got, offer)
				}
				if p.Stations[0].RareGoods != nil {
					t.Errorf("%s: a named search's row holds rare goods %+v", tc.description, p.Stations[0].RareGoods)
				}
			})
		}
	})
	t.Run("a_row_of_another_search_lists_none", func(t *testing.T) {
		row := marketRow(1, 4, search.MarketOffer{Commodity: "Tritium", BuyPrice: 50000, Supply: 2000}, time.Hour)
		row.RareGoods = []search.MarketOffer{homeGood("Lavian Brandy")}
		page := search.StationPage{Stations: []search.Station{row}, Total: 1}
		p, _, err := rareSearch(t, marketQuery("Tritium", search.SideBuy, 1), page)
		wantRefusedPage(t, p, err, "lists 1 rare goods, which the query did not ask for")

		page = goodPage()
		page.Stations[0].RareGoods = []search.MarketOffer{homeGood("Lavian Brandy")}
		p, _, err = rareSearch(t, search.StationQuery{ReferenceSystem: "Sol"}, page)
		wantRefusedPage(t, p, err, "which the query did not ask for")
	})
}

func TestMarketOfferIsHomeRareGood(t *testing.T) {
	for _, tc := range []struct {
		rare, home, want bool
	}{{true, true, true}, {true, false, false}, {false, true, false}, {false, false, false}} {
		if got := (search.MarketOffer{Rare: tc.rare, HomeStation: tc.home}).IsHomeRareGood(); got != tc.want {
			t.Errorf("rare %t, home %t: %t, want %t", tc.rare, tc.home, got, tc.want)
		}
	}
}
