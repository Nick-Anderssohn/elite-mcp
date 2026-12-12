package spansh

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// rareGoodsRecordedAt is the clock the tests of the recorded rare goods
// search run on: the time it was sent to Spansh, as the manifest's note
// gives it. The set's recorded_at is days earlier, and a window of 30 days
// cut from it would leave the rows of this answer after its end.
var rareGoodsRecordedAt = time.Date(2026, 12, 12, 12, 56, 18, 0, time.UTC)

// rareGoodsNearSol is the recorded rare goods search: the stations within
// 20 ly of Sol that a rare good comes from, with a page of 3 and the
// default age limit. Its golden body and answer are
// requests/stations/rare_goods_near_sol.json and
// responses/stations/rare_goods_near_sol.json.
func rareGoodsNearSol() search.StationQuery {
	return search.StationQuery{ReferenceSystem: "Sol", MaxDistanceLY: 20, HomeRareGoods: true, Limit: 3}
}

// newReplayAt is newReplay with a search service on a clock stopped at now,
// for a recorded search whose answer is newer than the set's recorded_at.
func newReplayAt(t *testing.T, now time.Time) replay {
	t.Helper()
	srv := spanshtest.New(t, os.DirFS(replayDir), spanshtest.Options{})
	http := upstream.New(upstream.Options{UserAgent: "elite-mcp-test", Clock: instantClock{}})
	client := New(http, srv.URL()+"/")
	return replay{srv: srv, client: client, svc: search.NewService(client, func() time.Time { return now })}
}

// The recorded home entries of rare_goods_near_sol.json, as offers.
var (
	centauriMegaGin = search.MarketOffer{Commodity: "Centauri Mega Gin", BuyPrice: 0, SellPrice: 1931, Supply: 0, Demand: 1, Rare: true, HomeStation: true}
	theHuttonMug    = search.MarketOffer{Commodity: "The Hutton Mug", BuyPrice: 0, SellPrice: 704, Supply: 0, Demand: 1, Rare: true, HomeStation: true}
	indiBourbon     = search.MarketOffer{Commodity: "Indi Bourbon", BuyPrice: 166, SellPrice: 166, Supply: 6, Demand: 1, Rare: true, HomeStation: true}
	ophiuchExino    = search.MarketOffer{Commodity: "Ophiuch Exino Artefacts", BuyPrice: 0, SellPrice: 2458, Supply: 0, Demand: 1, Rare: true, HomeStation: true}
)

// TestRareGoodsRequestMatchesGolden runs the recorded rare goods search
// through search.Service and the adapter, on the clock of its recording. The
// replay server fails the test when the request body differs from its golden
// file; the recorded answer must then decode and pass verification, each row
// with the rare goods that come from it.
func TestRareGoodsRequestMatchesGolden(t *testing.T) {
	r := newReplayAt(t, rareGoodsRecordedAt)
	page, err := r.svc.Stations(context.Background(), rareGoodsNearSol())
	if err != nil {
		t.Fatalf("Stations: %v", err)
	}
	want := [][]search.MarketOffer{{centauriMegaGin, theHuttonMug}, {indiBourbon}, {ophiuchExino}}
	if len(page.Stations) != len(want) {
		t.Fatalf("%d rows, want the %d recorded", len(page.Stations), len(want))
	}
	for i, s := range page.Stations {
		if !reflect.DeepEqual(s.RareGoods, want[i]) || s.RareGoodsOmitted != 0 {
			t.Errorf("row %d (%s): rare goods %+v, %d left out; want %+v", i, s.Name, s.RareGoods, s.RareGoodsOmitted, want[i])
		}
		if s.Market != nil {
			t.Errorf("row %d (%s): an offer %+v with no commodity asked for", i, s.Name, s.Market)
		}
	}
	if page.Market != nil {
		t.Errorf("page market = %+v, want nil", page.Market)
	}
	if page.Total != 4 || page.TotalIsCapped {
		t.Errorf("total %d (capped %t), want the 4 recorded", page.Total, page.TotalIsCapped)
	}
	if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
		t.Errorf("%d searches sent, want 1", n)
	}
	if n := r.srv.RequestsTo(stationFieldValuesPath + fieldMarket.name); n != 0 {
		t.Errorf("%d requests for the commodity list; a rare goods search names no commodity", n)
	}
}

// TestIgnoredRareGoodsFilterIsCaught serves, for the recorded rare goods
// search, the answer Spansh gave to the same body with its filter sent under
// the unknown key marketplaces: stations of Sol whose markets list no rare
// good that comes from them. Through the real decoder and search.Service
// that must be a contract error with no rows.
func TestIgnoredRareGoodsFilterIsCaught(t *testing.T) {
	r := newReplayAt(t, rareGoodsRecordedAt)
	r.answerSearch(t, "rare_goods_near_sol", file(200, "stations/rare_goods_filter_ignored.json"))

	page, err := r.svc.Stations(context.Background(), rareGoodsNearSol())
	ce := asContract(t, err)
	wantDetail(t, ce, "lists no rare good that comes from it")
	if len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
}

// TestDecodeRareGoods checks that a market entry decodes with Spansh's two
// marks, and that a row's rare goods are its home entries alone, from the
// recorded answers, each entry read by naming its commodity.
func TestDecodeRareGoods(t *testing.T) {
	const answer = "rare_goods_near_sol.json"
	t.Run("home_entries_only", func(t *testing.T) {
		page := decodeSelected(t, answer, selection{homeRareGoods: true})
		want := [][]search.MarketOffer{{centauriMegaGin, theHuttonMug}, {indiBourbon}, {ophiuchExino}}
		for i, s := range page.Stations {
			// Each row's market also lists Aepyornis Egg, a rare good that
			// does not come from it, and Advanced Catalysers.
			if !reflect.DeepEqual(s.RareGoods, want[i]) {
				t.Errorf("row %d (%s): rare goods %+v, want %+v", i, s.Name, s.RareGoods, want[i])
			}
			if s.Market != nil {
				t.Errorf("row %d (%s): an offer %+v with no commodity asked for", i, s.Name, s.Market)
			}
		}
		// A search that does not ask for them gets none.
		for _, sel := range []selection{{}, {commodity: "Centauri Mega Gin"}} {
			for i, s := range decodeSelected(t, answer, sel).Stations {
				if s.RareGoods != nil {
					t.Errorf("selection %+v, row %d: rare goods %+v", sel, i, s.RareGoods)
				}
			}
		}
		// Neither does a row whose market lists none.
		for i, s := range decodeSelected(t, "rare_goods_filter_ignored.json", selection{homeRareGoods: true}).Stations {
			if s.RareGoods != nil {
				t.Errorf("ignored filter, row %d (%s): rare goods %+v", i, s.Name, s.RareGoods)
			}
		}
	})
	t.Run("marks_of_a_named_commodity", func(t *testing.T) {
		rows := decodeMarketFile(t, answer, "Centauri Mega Gin").Stations
		if got := rows[0].Market; got == nil || *got != centauriMegaGin {
			t.Errorf("%s's offer = %+v, want %+v", rows[0].Name, got, centauriMegaGin)
		}
		for _, s := range rows[1:] {
			if s.Market != nil {
				t.Errorf("%s's offer = %+v; its market does not list Centauri Mega Gin", s.Name, s.Market)
			}
		}
		// Aepyornis Egg is a rare good at every row, and comes from none.
		wantEgg := []search.MarketOffer{
			{Commodity: "Aepyornis Egg", BuyPrice: 2588, SellPrice: 2587, Rare: true},
			{Commodity: "Aepyornis Egg", BuyPrice: 248, SellPrice: 245, Rare: true},
			{Commodity: "Aepyornis Egg", BuyPrice: 2588, SellPrice: 2587, Rare: true},
		}
		for i, s := range decodeMarketFile(t, answer, "Aepyornis Egg").Stations {
			if s.Market == nil || *s.Market != wantEgg[i] {
				t.Errorf("%s's offer = %+v, want %+v", s.Name, s.Market, wantEgg[i])
			}
		}
		// Both at once: the offer and the rare goods, from one market.
		row := decodeSelected(t, answer, selection{commodity: "Indi Bourbon", homeRareGoods: true}).Stations[1]
		if row.Market == nil || *row.Market != indiBourbon || !reflect.DeepEqual(row.RareGoods, []search.MarketOffer{indiBourbon}) {
			t.Errorf("%s: offer %+v, rare goods %+v", row.Name, row.Market, row.RareGoods)
		}
	})
	t.Run("an_ordinary_entry_has_neither", func(t *testing.T) {
		for _, s := range decodeMarketFile(t, answer, "Advanced Catalysers").Stations {
			if s.Market == nil {
				t.Errorf("%s lists no Advanced Catalysers", s.Name)
				continue
			}
			if s.Market.Rare || s.Market.HomeStation {
				t.Errorf("%s's ordinary offer is marked: %+v", s.Name, s.Market)
			}
		}
		// The recorded entries of a named search, which carry no mark.
		for _, c := range marketCases {
			for _, s := range decodeMarketFile(t, c.golden+".json", c.query.Market.Commodity).Stations {
				if s.Market.Rare || s.Market.HomeStation {
					t.Errorf("%s: %s's offer is marked: %+v", c.golden, s.Name, s.Market)
				}
			}
		}
	})
}
