package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// wholeMarketSelection is the selection of the station market query: the
// whole market, and the prohibited goods.
var wholeMarketSelection = selection{wholeMarket: true, prohibited: true}

// recordedEntry is a market entry of a recorded answer, read with every key
// Spansh writes, so that a test can hold the decoded entries to the file.
type recordedEntry struct {
	Commodity     string `json:"commodity"`
	Category      string `json:"category"`
	BuyPrice      int    `json:"buy_price"`
	SellPrice     int    `json:"sell_price"`
	Supply        int    `json:"supply"`
	Demand        int    `json:"demand"`
	IsRare        bool   `json:"is_rare"`
	IsHomeStation bool   `json:"is_home_station"`
}

// recordedMarket returns the market entries of the first row of a recorded
// station search answer, as the file holds them.
func recordedMarket(t *testing.T, name string) []recordedEntry {
	t.Helper()
	var raw struct {
		Results []struct {
			Market []recordedEntry `json:"market"`
		} `json:"results"`
	}
	if err := json.Unmarshal(readFile(t, "responses/stations/"+name), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Results) == 0 {
		t.Fatalf("%s holds no row", name)
	}
	return raw.Results[0].Market
}

// decodeRow decodes an answer of one row, written in the test, with sel.
func decodeRow(t *testing.T, row string, sel selection) (search.Station, error) {
	t.Helper()
	page, err := decodeStations([]byte(`{"count":1,"results":[`+row+`]}`), sel)
	if err != nil {
		return search.Station{}, err
	}
	if len(page.Stations) != 1 {
		t.Fatalf("%d rows, want 1", len(page.Stations))
	}
	return page.Stations[0], nil
}

// mustDecodeRow is decodeRow that fails the test on an error.
func mustDecodeRow(t *testing.T, row string, sel selection) search.Station {
	t.Helper()
	s, err := decodeRow(t, row, sel)
	if err != nil {
		t.Fatalf("decoding %s: %v", row, err)
	}
	return s
}

// TestDecodeWholeMarket checks that the adapter decodes a row's whole market,
// each entry with its category, and its prohibited goods, only when the
// selection asks for them, and that a prohibited list of another shape is a
// contract error.
func TestDecodeWholeMarket(t *testing.T) {
	t.Run("every_entry_with_its_category", func(t *testing.T) {
		for _, c := range stationMarketCases {
			file := c.golden + ".json"
			recorded := recordedMarket(t, file)
			if len(recorded) == 0 {
				t.Fatalf("%s: the recorded market is empty; the test proves nothing", file)
			}
			s := decodeSelected(t, file, wholeMarketSelection).Stations[0]
			want := make([]search.MarketEntry, len(recorded))
			for i, e := range recorded {
				if e.Category == "" {
					t.Errorf("%s: recorded entry %d (%s) has no category", file, i, e.Commodity)
				}
				want[i] = search.MarketEntry{
					MarketOffer: search.MarketOffer{
						Commodity: e.Commodity, BuyPrice: e.BuyPrice, SellPrice: e.SellPrice,
						Supply: e.Supply, Demand: e.Demand, Rare: e.IsRare, HomeStation: e.IsHomeStation,
					},
					Category: e.Category,
				}
			}
			if !reflect.DeepEqual(s.MarketEntries, want) {
				t.Errorf("%s: %d entries decoded, not the %d recorded, whole and in Spansh's order", file, len(s.MarketEntries), len(want))
			}
			if s.Market != nil || s.RareGoods != nil {
				t.Errorf("%s: offer %+v and rare goods %+v, when neither was asked for", file, s.Market, s.RareGoods)
			}
		}
		// The two marks, which the recorded markets give only one of, and an
		// entry with no category, which no recorded market holds.
		s := mustDecodeRow(t, `{"name":"Example Port","market":[
			{"commodity":"Example Brandy","category":"Example Foods","buy_price":5,"sell_price":4,"supply":7,"demand":1,"is_rare":true,"is_home_station":true},
			{"commodity":"Example Ore","buy_price":0,"sell_price":9,"supply":0,"demand":30}]}`, wholeMarketSelection)
		want := []search.MarketEntry{
			{MarketOffer: search.MarketOffer{Commodity: "Example Brandy", BuyPrice: 5, SellPrice: 4, Supply: 7, Demand: 1, Rare: true, HomeStation: true}, Category: "Example Foods"},
			{MarketOffer: search.MarketOffer{Commodity: "Example Ore", SellPrice: 9, Demand: 30}},
		}
		if !reflect.DeepEqual(s.MarketEntries, want) {
			t.Errorf("entries = %+v, want %+v", s.MarketEntries, want)
		}
	})

	t.Run("prohibited_goods", func(t *testing.T) {
		s := mustDecodeRow(t, `{"name":"Example Port","prohibited_commodities":[
			{"name":"Example Narcotics"},{"name":"Example Slaves"},{"name":"Example Arms"}]}`, wholeMarketSelection)
		if want := []string{"Example Narcotics", "Example Slaves", "Example Arms"}; !reflect.DeepEqual(s.ProhibitedCommodities, want) {
			t.Errorf("prohibited = %q, want %q, in Spansh's order", s.ProhibitedCommodities, want)
		}
		if s.ProhibitedCommoditiesOmitted != 0 {
			t.Errorf("%d omitted; only the service trims", s.ProhibitedCommoditiesOmitted)
		}
		// A name is kept as Spansh writes it, and a list longer than the
		// service keeps is decoded whole.
		var entries []string
		var want []string
		for i := range search.MaxProhibitedCommodities + 3 {
			name := " Example Good " + strings.Repeat("x", i)
			entries = append(entries, `{"name":"`+name+`"}`)
			want = append(want, name)
		}
		s = mustDecodeRow(t, `{"name":"Example Port","prohibited_commodities":[`+strings.Join(entries, ",")+`]}`, selection{prohibited: true})
		if !reflect.DeepEqual(s.ProhibitedCommodities, want) {
			t.Errorf("prohibited = %q, want every one of the %d as written", s.ProhibitedCommodities, len(want))
		}
	})

	t.Run("no_prohibited_key", func(t *testing.T) {
		// Neither recorded row has the key: Spansh lists no prohibited goods
		// for either station.
		for _, c := range stationMarketCases {
			s := decodeSelected(t, c.golden+".json", wholeMarketSelection).Stations[0]
			if s.ProhibitedCommodities != nil {
				t.Errorf("%s: prohibited = %q, and the row has no list", c.golden, s.ProhibitedCommodities)
			}
		}
		// Neither has a row whose list is null or empty.
		for _, list := range []string{`null`, `[]`} {
			s := mustDecodeRow(t, `{"name":"Example Port","prohibited_commodities":`+list+`}`, wholeMarketSelection)
			if s.ProhibitedCommodities != nil {
				t.Errorf("%s: prohibited = %q, want none", list, s.ProhibitedCommodities)
			}
		}
	})

	t.Run("no_market_key", func(t *testing.T) {
		// A station Spansh holds no market for: no entries, and no error.
		for _, row := range []string{
			`{"name":"Example Port"}`,
			`{"name":"Example Port","market":null}`,
			`{"name":"Example Port","market":[]}`,
			`{"name":"Example Port","prohibited_commodities":[{"name":"Example Slaves"}]}`,
		} {
			s := mustDecodeRow(t, row, wholeMarketSelection)
			if s.MarketEntries != nil {
				t.Errorf("%s: entries = %+v, want none", row, s.MarketEntries)
			}
		}
		// The prohibited goods of a row with no market are still read.
		s := mustDecodeRow(t, `{"name":"Example Port","prohibited_commodities":[{"name":"Example Slaves"}]}`, wholeMarketSelection)
		if want := []string{"Example Slaves"}; !reflect.DeepEqual(s.ProhibitedCommodities, want) {
			t.Errorf("prohibited = %q, want %q", s.ProhibitedCommodities, want)
		}
	})

	t.Run("read_only_when_asked", func(t *testing.T) {
		// Each part that is not asked for is never read, so a search never
		// fails on it, whatever its shape.
		const broken = `{"name":"Example Port","market":{},"prohibited_commodities":"Example Slaves"}`
		for _, sel := range []selection{{}, {commodity: "Example Ore"}, {homeRareGoods: true}, {ships: []string{"Example Ship"}}} {
			s, err := decodeRow(t, `{"name":"Example Port","prohibited_commodities":"Example Slaves"}`, sel)
			if err != nil {
				t.Errorf("selection %+v: %v; the prohibited goods were not asked for", sel, err)
			}
			if s.MarketEntries != nil || s.ProhibitedCommodities != nil {
				t.Errorf("selection %+v: entries %+v, prohibited %q, when neither was asked for", sel, s.MarketEntries, s.ProhibitedCommodities)
			}
		}
		if _, err := decodeRow(t, broken, selection{}); err != nil {
			t.Errorf("no part asked for: %v", err)
		}
		// The whole market alone does not read the prohibited goods, and the
		// prohibited goods alone do not read the market.
		s, err := decodeRow(t, `{"name":"Example Port","market":[{"commodity":"Example Ore","category":"Example Metals"}],"prohibited_commodities":"Example Slaves"}`,
			selection{wholeMarket: true})
		if err != nil || len(s.MarketEntries) != 1 || s.ProhibitedCommodities != nil {
			t.Errorf("whole market alone: entries %+v, prohibited %q, %v", s.MarketEntries, s.ProhibitedCommodities, err)
		}
		s, err = decodeRow(t, `{"name":"Example Port","market":{},"prohibited_commodities":[{"name":"Example Slaves"}]}`, selection{prohibited: true})
		if err != nil || s.MarketEntries != nil || len(s.ProhibitedCommodities) != 1 {
			t.Errorf("prohibited goods alone: entries %+v, prohibited %q, %v", s.MarketEntries, s.ProhibitedCommodities, err)
		}
		// A market that does not decode, asked for whole, is a contract error
		// naming the market, as it is for any search that reads it.
		_, err = decodeRow(t, broken, selection{wholeMarket: true})
		wantDetail(t, asContract(t, err), "market of row 0")

		// What the selection asks is taken from the query: the station
		// market query reads both; a query with a prohibited commodity reads
		// the prohibited goods and not the whole market; and no other query
		// reads either.
		for _, c := range stationMarketCases {
			q := servicedWholeMarket(t, c.query)
			if sel := selectionOf(q); !sel.wholeMarket || !sel.prohibited {
				t.Errorf("%s: selection %+v, want the whole market and the prohibited goods", c.name, sel)
			}
			if q.WholeMarket() != selectionOf(q).wholeMarket || q.ReadsProhibitedCommodities() != selectionOf(q).prohibited {
				t.Errorf("%s: the selection does not follow the query's rule", c.name)
			}
		}
		others := []search.StationQuery{rareGoodsNearSol()}
		for _, c := range append(append([]stationCase{}, stationCases...), marketCases...) {
			others = append(others, c.query)
		}
		readers := 0
		for _, q := range others {
			n := serviced(t, q, builderNow)
			sel := selectionOf(n)
			if sel.wholeMarket {
				t.Errorf("query %+v: selection %+v reads the whole market", q, sel)
			}
			if sel.prohibited != n.ReadsProhibitedCommodities() {
				t.Errorf("query %+v: selection %+v does not follow the query's rule of the prohibited goods", q, sel)
			}
			// Only a query with a prohibited commodity reads them.
			if want := q.ProhibitedCommodity != ""; sel.prohibited != want {
				t.Errorf("query %+v: selection reads the prohibited goods %t, want %t", q, sel.prohibited, want)
			}
			if sel.prohibited {
				readers++
			}
		}
		if readers != 1 || !selectionOf(serviced(t, prohibitedNarcoticsQuery(), builderNow)).prohibited {
			t.Errorf("%d queries read the prohibited goods; want the one with a prohibited commodity, ProhibitedNarcotics", readers)
		}
	})

	t.Run("prohibited_not_a_list", func(t *testing.T) {
		for _, list := range []string{
			`{"name":"Example Slaves"}`,
			`"Example Slaves"`,
			`["Example Slaves"]`,
			`[{"name":5}]`,
			`7`,
		} {
			_, err := decodeRow(t, `{"name":"Example Port","prohibited_commodities":`+list+`}`, wholeMarketSelection)
			wantDetail(t, asContract(t, err), "prohibited goods of row 0")
		}
	})

	t.Run("blank_prohibited_name", func(t *testing.T) {
		s := mustDecodeRow(t, `{"name":"Example Port","prohibited_commodities":[
			{"name":""},{"name":"   "},{"name":"Example Slaves"},{},null,{"name":"\t"}]}`, wholeMarketSelection)
		if want := []string{"Example Slaves"}; !reflect.DeepEqual(s.ProhibitedCommodities, want) {
			t.Errorf("prohibited = %q, want %q: a name with no text is left out", s.ProhibitedCommodities, want)
		}
		s = mustDecodeRow(t, `{"name":"Example Port","prohibited_commodities":[{"name":""},{"name":"  "}]}`, wholeMarketSelection)
		if s.ProhibitedCommodities != nil {
			t.Errorf("prohibited = %q, want none: no entry has a name", s.ProhibitedCommodities)
		}
	})
}

// recordedStationMarket is what each recorded station market answer holds,
// counted from the file: the entries for sale or wanted, those that are
// neither, and the other stations of the name.
var recordedStationMarket = map[string]struct{ total, notTraded, othersNamed int }{
	"station_market_daedalus":        {total: 95, notTraded: 260, othersNamed: 1},
	"station_market_abraham_lincoln": {total: 35, notTraded: 320, othersNamed: 0},
}

// TestStationMarketRequestsMatchGolden runs each recorded station market
// search through search.Service and the adapter. The replay server fails the
// test when the search's body differs from its golden file. The call makes
// four requests: the system lookup, one lookup of the station's name, the
// type list and one search.
func TestStationMarketRequestsMatchGolden(t *testing.T) {
	for _, c := range stationMarketCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			if _, err := r.svc.StationMarket(context.Background(), c.query); err != nil {
				t.Fatalf("StationMarket: %v", err)
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
			if n := r.srv.RequestsTo(stationNameLookupPath); n != 1 {
				t.Errorf("%d lookups of the station's name, want 1", n)
			}
			if n := r.srv.Requests(); n != 4 {
				t.Errorf("%d requests, want 4: the system lookup, the name lookup, the type list and the search", n)
			}
		})
	}
}

// TestStationMarketThroughTheAdapter checks what each recorded station market
// search gives through the adapter and search.Service: the station of the
// name in Sol, its entries for sale or wanted in the domain's order, the
// counts the recording holds, and no prohibited goods, since neither
// recorded row has a list.
func TestStationMarketThroughTheAdapter(t *testing.T) {
	for _, c := range stationMarketCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			got, err := r.svc.StationMarket(context.Background(), c.query)
			if err != nil {
				t.Fatalf("StationMarket: %v", err)
			}
			s := got.Station
			if s.Name != c.query.StationName || s.SystemName != "Sol" || s.DistanceLY != 0 || got.Reference.Name != "Sol" {
				t.Errorf("station %q in %q at %g ly from %q, want %q in Sol at 0 ly", s.Name, s.SystemName, s.DistanceLY, got.Reference.Name, c.query.StationName)
			}
			if s.MarketUpdatedAt.IsZero() {
				t.Error("no market time")
			}
			if s.MarketEntries != nil {
				t.Errorf("the station keeps %d entries; Commodities holds the page", len(s.MarketEntries))
			}
			if s.ProhibitedCommodities != nil || s.ProhibitedCommoditiesOmitted != 0 {
				t.Errorf("prohibited %q (%d left out); the recorded row has no list", s.ProhibitedCommodities, s.ProhibitedCommoditiesOmitted)
			}
			want := recordedStationMarket[c.golden]
			if got.Total != want.total || got.NotTraded != want.notTraded || got.OthersNamed != want.othersNamed {
				t.Errorf("total %d, not traded %d, others named %d; want the recorded %d, %d and %d",
					got.Total, got.NotTraded, got.OthersNamed, want.total, want.notTraded, want.othersNamed)
			}
			if n := len(recordedMarket(t, c.golden+".json")); got.Total+got.NotTraded != n {
				t.Errorf("%d for sale or wanted and %d neither, of the %d entries recorded", got.Total, got.NotTraded, n)
			}
			if len(got.Commodities) != got.Total || got.Page != 0 || got.Limit != search.DefaultMarketEntries {
				t.Errorf("%d commodities on page %d of %d, want all %d on page 0", len(got.Commodities), got.Page, got.Limit, got.Total)
			}
			for i, e := range got.Commodities {
				if !e.ForSale() && !e.Wanted() {
					t.Errorf("commodity %d (%s) is neither for sale nor wanted", i, e.Commodity)
				}
				if e.Category == "" {
					t.Errorf("commodity %d (%s) has no category", i, e.Commodity)
				}
				if i == 0 {
					continue
				}
				p := got.Commodities[i-1]
				if prev, this := strings.ToLower(p.Category)+"\x00"+strings.ToLower(p.Commodity),
					strings.ToLower(e.Category)+"\x00"+strings.ToLower(e.Commodity); prev > this {
					t.Errorf("commodity %d (%s, %s) comes after (%s, %s): not by category and then name", i, e.Category, e.Commodity, p.Category, p.Commodity)
				}
			}
		})
	}
}

// TestStationMarketRowOfAnotherNameIsCaught serves, for the Daedalus search,
// a recorded row of another name. Through the real decoder and
// search.Service that must be a contract error with no answer.
func TestStationMarketRowOfAnotherNameIsCaught(t *testing.T) {
	c := stationMarketCases[0]
	r := newReplay(t)
	r.answerSearch(t, c.golden, file(200, "stations/stations_named.json"))
	got, err := r.svc.StationMarket(context.Background(), c.query)
	wantDetail(t, asContract(t, err), `the station "Daedalus" was asked for`)
	if !reflect.DeepEqual(got, search.StationMarket{}) {
		t.Errorf("answer %+v returned with the error", got)
	}
}

// TestStationMarketNoRowOfTheName serves, for the Daedalus search, an answer
// with no row: the lookup offered the name, and the search found no station
// of it among the kinds searched.
func TestStationMarketNoRowOfTheName(t *testing.T) {
	c := stationMarketCases[0]
	r := newReplay(t)
	r.answerSearch(t, c.golden, file(200, "stations/empty_results.json"))
	got, err := r.svc.StationMarket(context.Background(), c.query)
	var none *search.NoStationOfTheNameError
	if !errors.As(err, &none) {
		t.Fatalf("error = %v (%T), want a *search.NoStationOfTheNameError", err, err)
	}
	if none.Name != "Daedalus" || none.IncludeFleetCarriers || none.IncludeSettlements {
		t.Errorf("error = %+v, want the name Daedalus with neither switch", none)
	}
	if isContract(err) {
		t.Errorf("error %v is a contract error; an answer with no row breaks no contract", err)
	}
	if !reflect.DeepEqual(got, search.StationMarket{}) {
		t.Errorf("answer %+v returned with the error", got)
	}
}
