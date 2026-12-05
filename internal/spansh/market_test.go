package spansh

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// marketCases are the market searches of the golden set, each with a page
// of 3. The replay tests run them on a clock stopped at the set's recording
// time, which is inside every recorded row's freshness window.
var marketCases = []stationCase{
	{"BuyTritiumWithMinSupply", "buy_tritium", buyTritiumWithin(100)},
	{"SellGoldWithMinDemand", "sell_gold", search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 40, Limit: 3,
		Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinQuantity: 1000},
	}},
	{"BuyTritiumByDistance", "buy_tritium_by_distance", buyTritiumByDistance()},
}

// buyTritiumWithin is Tritium to buy, at least 1000 in stock, within
// maxLY of Sol, sorted by price.
func buyTritiumWithin(maxLY float64) search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: maxLY, Limit: 3,
		Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: 1000},
	}
}

func buyTritiumByDistance() search.StationQuery {
	q := buyTritiumWithin(100)
	q.Sort = search.SortDistance
	return q
}

// TestMarketRequestsMatchGolden runs each market search of the golden set
// through search.Service and the adapter. The replay server fails the test
// when a request body differs from its golden file; the recorded answer
// must then decode and pass verification, market checks included.
func TestMarketRequestsMatchGolden(t *testing.T) {
	for _, c := range marketCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Stations(context.Background(), c.query)
			if err != nil {
				t.Fatalf("Stations: %v", err)
			}
			if len(page.Stations) == 0 {
				t.Error("no rows; every recorded market answer of the golden set has some")
			}
			if page.Market == nil || page.Market.Commodity != c.query.Market.Commodity || page.Market.Side != c.query.Market.Side {
				t.Errorf("market = %+v, want the query's", page.Market)
			}
			for i, s := range page.Stations {
				if s.Market == nil || s.Market.Commodity != c.query.Market.Commodity {
					t.Errorf("row %d's offer = %+v", i, s.Market)
				}
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
			if n := r.srv.RequestsTo(fieldValuesPath + fieldMarket.name); n != 1 {
				t.Errorf("%d requests for the market list, want 1: it is kept", n)
			}
		})
	}
}

// TestUnknownCommodityIsNotSearched checks, through the real adapter, that a
// commodity Spansh's list does not hold stops the search with the closest
// names, before any search is sent.
func TestUnknownCommodityIsNotSearched(t *testing.T) {
	r := newReplay(t)
	q := buyTritiumWithin(100)
	q.Market.Commodity = "Tritum"

	page, err := r.svc.Stations(context.Background(), q)
	var unknown *search.UnknownNameError
	if !errors.As(err, &unknown) {
		t.Fatalf("error = %v (%T), want a *search.UnknownNameError", err, err)
	}
	if unknown.Vocabulary != search.VocabCommodity || !slices.Contains(unknown.Suggestions, "Tritium") {
		t.Errorf("error = %+v, want the commodity vocabulary and Tritium among the suggestions", unknown)
	}
	if len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
	if n := r.srv.RequestsTo(stationSearchPath); n != 0 {
		t.Errorf("%d searches sent, want none", n)
	}
}

// TestDecodeCommodityNames checks that the recorded commodity list decodes
// in the simple shape, whole, with Spansh's own spellings.
func TestDecodeCommodityNames(t *testing.T) {
	data := readFile(t, "responses/field_values/"+fieldMarket.name+".json")
	names, err := decodeValueList(data, fieldMarket)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 411 {
		t.Errorf("%d names, want the 411 recorded", len(names))
	}
	// Platinum and Platinum Alloy are two commodities.
	for _, want := range []string{"Tritium", "Gold", "Platinum", "Platinum Alloy", "Agronomic Treatment"} {
		if !slices.Contains(names, want) {
			t.Errorf("the list lacks %q", want)
		}
	}
	if _, err := decodeValueList(data, fieldServices); err == nil {
		t.Error("the market list decoded in the combined shape")
	}
}

// TestDecodeMarketRows checks that a row's offer and market time decode
// from recorded rows: the offer is the entry for the commodity asked for
// and no other, whatever its quantities.
func TestDecodeMarketRows(t *testing.T) {
	t.Run("Buying", func(t *testing.T) {
		row := decodeMarketFile(t, "buy_tritium.json", "Tritium").Stations[0]
		want := search.MarketOffer{Commodity: "Tritium", BuyPrice: 47015, SellPrice: 46507, Supply: 2260, Demand: 1}
		if row.Market == nil || *row.Market != want {
			t.Errorf("%s's offer = %+v, want %+v", row.Name, row.Market, want)
		}
		if at := time.Date(2026, 12, 3, 2, 22, 48, 0, time.UTC); !row.MarketUpdatedAt.Equal(at) {
			t.Errorf("%s's market time = %v, want %v", row.Name, row.MarketUpdatedAt, at)
		}
	})
	t.Run("SellingWithZeroSupply", func(t *testing.T) {
		// A station that buys Gold lists it with no supply and no buy price.
		row := decodeMarketFile(t, "sell_gold.json", "Gold").Stations[0]
		want := search.MarketOffer{Commodity: "Gold", BuyPrice: 0, SellPrice: 66890, Supply: 0, Demand: 2938}
		if row.Market == nil || *row.Market != want {
			t.Errorf("%s's offer = %+v, want %+v", row.Name, row.Market, want)
		}
		if at := time.Date(2026, 12, 4, 20, 27, 59, 0, time.UTC); !row.MarketUpdatedAt.Equal(at) {
			t.Errorf("%s's market time = %v, want %v", row.Name, row.MarketUpdatedAt, at)
		}
	})
	t.Run("OtherCommodityHasNoOffer", func(t *testing.T) {
		// The rows list Gold and two other commodities, none of them
		// Tritium.
		for _, row := range decodeMarketFile(t, "sell_gold.json", "Tritium").Stations {
			if row.Market != nil {
				t.Errorf("%s's offer = %+v; its market does not list Tritium", row.Name, row.Market)
			}
		}
	})
	t.Run("NoMarketPart", func(t *testing.T) {
		for _, row := range decodeFile(t, "buy_tritium.json").Stations {
			if row.Market != nil {
				t.Errorf("%s's offer = %+v with no commodity asked for", row.Name, row.Market)
			}
			if row.MarketUpdatedAt.IsZero() {
				t.Errorf("%s has no market time", row.Name)
			}
		}
	})
}

// TestStaleMarketRowsAreCaught serves, for the Tritium search, the answer
// Spansh gave to the same search without its market_updated_at filter:
// rows months older than the window. Through the real decoder and
// search.Service that must be a contract error with no rows.
func TestStaleMarketRowsAreCaught(t *testing.T) {
	r := newReplay(t)
	r.answerSearch(t, "buy_tritium", file(200, "stations/market_window_ignored.json"))

	page, err := r.svc.Stations(context.Background(), marketCases[0].query)
	ce := asContract(t, err)
	wantDetail(t, ce, "outside the window")
	if len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
}

// TestUnorderedPricesAreCaught serves, for the Tritium search sorted by
// price, the answer to the same search sorted by distance: the right rows,
// not cheapest first. That must be a contract error with no rows.
func TestUnorderedPricesAreCaught(t *testing.T) {
	r := newReplay(t)
	r.answerSearch(t, "buy_tritium", file(200, "stations/buy_tritium_by_distance.json"))

	page, err := r.svc.Stations(context.Background(), marketCases[0].query)
	ce := asContract(t, err)
	wantDetail(t, ce, "not in order of buy price")
	if len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
}
