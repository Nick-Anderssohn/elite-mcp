package spansh

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// decodeFile decodes a recorded station search answer, as for a search with
// no market part.
func decodeFile(t *testing.T, name string) search.StationPage {
	t.Helper()
	return decodeMarketFile(t, name, "")
}

// decodeMarketFile decodes a recorded station search answer, as for a
// search whose market part asked for commodity.
func decodeMarketFile(t *testing.T, name, commodity string) search.StationPage {
	t.Helper()
	return decodeSelected(t, name, selection{commodity: commodity})
}

// decodeSelected decodes a recorded station search answer, keeping the
// offers sel asks for.
func decodeSelected(t *testing.T, name string, sel selection) search.StationPage {
	t.Helper()
	page, err := decodeStations(readFile(t, "responses/stations/"+name), sel)
	if err != nil {
		t.Fatalf("decoding %s: %v", name, err)
	}
	return page
}

// TestDecodeStations checks that recorded answers decode into the domain's
// types, one subtest per case. The cases with a golden request run through
// search.Service, so their answers also pass verification.
func TestDecodeStations(t *testing.T) {
	t.Run("RowFields", func(t *testing.T) {
		page := decodeFile(t, "raw_trader.json")
		if page.Total != 260 || page.TotalIsCapped {
			t.Errorf("total = %d, capped %t; want 260, not capped", page.Total, page.TotalIsCapped)
		}
		if len(page.Stations) != 3 {
			t.Fatalf("%d rows, want 3", len(page.Stations))
		}
		got := page.Stations[0]
		want := search.Station{
			MarketID:       3228837888,
			Name:           "Broglie Terminal",
			Type:           "Ocellus Starport",
			Class:          search.ClassStation,
			SystemName:     "61 Cygni",
			DistanceLY:     11.3687311022383,
			ArrivalLS:      24.02223,
			Planetary:      false,
			LargestPad:     search.PadLarge,
			MaterialTrader: search.TraderRaw,
			// The row was trimmed before the adapter read a government, an
			// allegiance or a body, so it holds none; its type is decoded.
			Government:      "",
			Allegiance:      "",
			Body:            "",
			StationType:     search.StationTypeOcellusStarport,
			UpdatedAt:       time.Date(2026, 12, 4, 17, 8, 21, 0, time.UTC),
			MarketUpdatedAt: time.Date(2026, 12, 4, 17, 8, 21, 0, time.UTC),
		}
		services := got.Services
		got.Services = nil
		if !reflect.DeepEqual(got, want) {
			t.Errorf("row 0 =\n %+v\nwant\n %+v", got, want)
		}
		// The known services, in the row's order; Dock, Contacts and the
		// other services the domain does not know are dropped.
		wantServices := []search.StationService{
			search.ServiceMarket, search.ServiceUniversalCartographics, search.ServiceOutfitting,
			search.ServiceRestock, search.ServiceRefuel, search.ServiceRepair, search.ServiceShipyard,
			search.ServiceSearchAndRescue, search.ServiceMaterialTrader, search.ServiceBartender,
			search.ServiceVistaGenomics, search.ServicePioneerSupplies, search.ServiceApexInterstellar,
			search.ServiceFrontlineSolutions,
		}
		if !slices.Equal(services, wantServices) {
			t.Errorf("services = %v\nwant %v", services, wantServices)
		}
	})
	t.Run("TechBrokerAndPlanetary", func(t *testing.T) {
		row := decodeFile(t, "guardian_broker.json").Stations[0]
		if row.TechBroker != search.BrokerGuardian || row.MaterialTrader != search.TraderEncoded {
			t.Errorf("broker %q, trader %q; want guardian, encoded", row.TechBroker, row.MaterialTrader)
		}
		row = decodeFile(t, "two_services.json").Stations[2]
		if !row.Planetary || row.Name != "Example Outpost" {
			t.Errorf("row 2 = %q, planetary %t; want the planetary outpost", row.Name, row.Planetary)
		}
	})
	t.Run("MissingResultsKey", func(t *testing.T) {
		r := newReplay(t)
		r.answerSearch(t, "guardian_broker_within_5", file(200, "stations/no_results_key.json"))
		page := stationsWithin5(t, r)
		if len(page.Stations) != 0 || page.Total != 0 {
			t.Errorf("page = %+v, want empty", page)
		}
	})
	t.Run("EmptyResultsList", func(t *testing.T) {
		page := stationsWithin5(t, newReplay(t))
		if len(page.Stations) != 0 || page.Total != 0 || page.TotalIsCapped {
			t.Errorf("page = %+v, want empty", page)
		}
	})
	t.Run("CappedCount", func(t *testing.T) {
		r := newReplay(t)
		page, err := r.svc.Stations(context.Background(), search.StationQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 200, Limit: 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != countCap || !page.TotalIsCapped {
			t.Errorf("total = %d, capped %t; want %d, capped", page.Total, page.TotalIsCapped, countCap)
		}
		if len(page.Stations) != 3 {
			t.Errorf("%d rows, want 3", len(page.Stations))
		}
	})
	t.Run("NoPadCounts", func(t *testing.T) {
		// A megaship has a large pad and no pad counts at all.
		row := decodeFile(t, "no_pad_counts.json").Stations[0]
		if row.Type != "Mega ship" || row.Class != search.ClassStation || row.LargestPad != search.PadLarge {
			t.Errorf("row 0 = %q %q, class %v, pad %v; want a megaship, station, large", row.Name, row.Type, row.Class, row.LargestPad)
		}
		row = decodeFile(t, "orbital_arrival.json").Stations[2]
		if row.Type != "Mega ship" || row.LargestPad != search.PadLarge {
			t.Errorf("row 2 = %q, pad %v; want the megaship with a large pad", row.Type, row.LargestPad)
		}
	})
	t.Run("PadSizesFromCounts", func(t *testing.T) {
		row := decodeFile(t, "two_services.json").Stations[1]
		if row.LargestPad != search.PadMedium {
			t.Errorf("%q: pad %v; want medium (no large pad, one medium)", row.Name, row.LargestPad)
		}
	})
	t.Run("IDAbove2To53", func(t *testing.T) {
		// The fixture is the raw-trader answer with one id edited by hand;
		// the manifest's note says so.
		r := newReplay(t)
		r.answerSearch(t, "raw_trader", file(200, "stations/large_market_id.json"))
		page, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		if err != nil {
			t.Fatal(err)
		}
		const want uint64 = 18446744073709551557
		if got := page.Stations[0].MarketID; got != want {
			t.Errorf("market id = %d, want %d", got, want)
		}
	})
	t.Run("EveryRecordedAnswer", func(t *testing.T) {
		for _, s := range seeds(t, replayDir, kindStations) {
			for _, sel := range seedSelections {
				if _, err := decodeStations(s.data, sel.selection()); err != nil {
					t.Errorf("%s for %+v: %v", s.name, sel, err)
				}
			}
		}
	})
	t.Run("NotAnAnswer", func(t *testing.T) {
		for _, data := range []string{
			`[]`, `{"count":"many"}`, `{"results":{}}`, `{"results":[{"market_id":-1}]}`,
			`{"results":[{"updated_at":"yesterday"}]}`, `{"results":[{"market_updated_at":"yesterday"}]}`,
			`{"results":[{"market":{}}]}`, `{"results":[{"market":[{"commodity":"Tritium","supply":"lots"}]}]}`,
		} {
			_, err := decodeStations([]byte(data), selection{commodity: "Tritium"})
			ce := asContract(t, err)
			if ce.Source != sourceName {
				t.Errorf("%s: source = %q", data, ce.Source)
			}
		}
	})
	t.Run("OfferIsTheAskedCommodityOnly", func(t *testing.T) {
		data := []byte(`{"count":3,"results":[
			{"name":"A","market_updated_at":"2026-12-04T10:00:00Z","market":[
				{"commodity":"Gold","buy_price":0,"sell_price":61000,"supply":0,"demand":5000},
				{"commodity":"Tritium","buy_price":49000,"sell_price":48000,"supply":1200,"demand":0},
				{"commodity":"Tritium","buy_price":1,"sell_price":1,"supply":1,"demand":1}]},
			{"name":"B","market":[{"commodity":"Gold","buy_price":0,"sell_price":61000,"supply":0,"demand":5000}]},
			{"name":"C"}]}`)
		page, err := decodeStations(data, selection{commodity: "Tritium"})
		if err != nil {
			t.Fatal(err)
		}
		want := search.MarketOffer{Commodity: "Tritium", BuyPrice: 49000, SellPrice: 48000, Supply: 1200}
		if got := page.Stations[0].Market; got == nil || *got != want {
			t.Errorf("row A's offer = %+v, want the first Tritium entry %+v", got, want)
		}
		if at := page.Stations[0].MarketUpdatedAt; !at.Equal(time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)) {
			t.Errorf("row A's market time = %v", at)
		}
		for _, s := range page.Stations[1:] {
			if s.Market != nil {
				t.Errorf("row %s's offer = %+v; its market does not list Tritium", s.Name, s.Market)
			}
		}
	})
	t.Run("MarketReadOnlyWhenAsked", func(t *testing.T) {
		// A search without a market part never fails on market data it
		// does not use.
		page, err := decodeStations([]byte(`{"count":1,"results":[{"name":"A","market":{}}]}`), selection{})
		if err != nil {
			t.Fatal(err)
		}
		if page.Stations[0].Market != nil {
			t.Errorf("offer = %+v with no commodity asked for", page.Stations[0].Market)
		}
	})
}

// TestARemovedServiceOfARowIsLeftOut decodes a recorded row that lists
// Interstellar Factors, which the game's update 4.5.0.0 removed and the
// adapter no longer maps: the row keeps its other services and loses that
// one, by the rule that a service the adapter does not know is left out.
func TestARemovedServiceOfARowIsLeftOut(t *testing.T) {
	const removed = "Interstellar Factors Contact"
	var raw struct {
		Results []struct {
			Services []struct {
				Name string `json:"name"`
			} `json:"services"`
		} `json:"results"`
	}
	if err := json.Unmarshal(readFile(t, "responses/stations/repair.json"), &raw); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range raw.Results[0].Services {
		names = append(names, s.Name)
	}
	if !slices.Contains(names, removed) {
		t.Fatalf("the recorded row's services %q do not list %q; the test proves nothing", names, removed)
	}
	if _, ok := servicesByName[removed]; ok {
		t.Errorf("%q decodes as a service", removed)
	}
	var want []search.StationService
	for _, name := range names {
		if s, ok := servicesByName[name]; ok {
			want = append(want, s)
		}
	}
	got := decodeFile(t, "repair.json").Stations[0].Services
	if !slices.Equal(got, want) {
		t.Errorf("services = %v, want %v", got, want)
	}
	for _, s := range []search.StationService{search.ServiceMarket, search.ServiceRepair, search.ServiceBlackMarket} {
		if !slices.Contains(got, s) {
			t.Errorf("services = %v, which lacks %s", got, s)
		}
	}
}

// stationsWithin5 runs the Guardian broker search within 5 ly of Sol, which
// has no match.
func stationsWithin5(t *testing.T, r replay) search.StationPage {
	t.Helper()
	page, err := r.svc.Stations(context.Background(), search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 5,
		TechBrokers: []search.TechBroker{search.BrokerGuardian}, Limit: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// TestDecodeValueLists checks both shapes of value list.
func TestDecodeValueLists(t *testing.T) {
	types := recordedList(t, fieldType)
	if len(types) != 15 || !slices.Contains(types, "Drake-Class Carrier") {
		t.Errorf("type list = %q", types)
	}
	services := recordedList(t, fieldServices)
	if !slices.Contains(services, "UnderworldContact") {
		t.Errorf("services list = %q", services)
	}
	if _, err := decodeValueList([]byte(`{"values":{"name":[]}}`), fieldType); err == nil {
		t.Error("a combined list read as a simple one decoded")
	}
	if _, err := decodeValueList([]byte(`{"values":["Raw"]}`), fieldServices); err == nil {
		t.Error("a simple list read as a combined one decoded")
	}
	// A list with no values is a broken answer, in either shape.
	for _, c := range []struct {
		data  string
		field listField
	}{
		{`{}`, fieldType},
		{`{}`, fieldServices},
		{`{"error":"Service unavailable"}`, fieldType},
		{`{"error":"Service unavailable"}`, fieldServices},
		{`{"values":null}`, fieldType},
		{`{"values":[]}`, fieldType},
		{`{"values":{}}`, fieldServices},
		{`{"values":{"name":null}}`, fieldServices},
		{`{"values":{"name":[]}}`, fieldServices},
		{`{"values":{"name":["Fuel Scoop"]}}`, fieldModuleClass},
		{`{"values":{"name":["Fuel Scoop"],"class":[]}}`, fieldModuleClass},
	} {
		list, err := decodeValueList([]byte(c.data), c.field)
		if err == nil {
			t.Errorf("%s (%s) decoded to %q, want an error", c.data, c.field, list)
			continue
		}
		wantDetail(t, asContract(t, err), "no values")
	}
}

// TestFindSystems checks the system lookup: the request, the decoding and
// the copy a caller gets.
func TestFindSystems(t *testing.T) {
	r := newReplay(t)
	ctx := context.Background()
	got, err := r.client.FindSystems(ctx, "Sol")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("%d systems, want 3", len(got))
	}
	want := search.System{ID: 10477373803, Name: "Sol"}
	if got[0] != want {
		t.Errorf("first = %+v, want %+v", got[0], want)
	}
	if got[1].X == 0 || got[1].Z == 0 {
		t.Errorf("second = %+v, want its coordinates", got[1])
	}

	got[0].Name = "changed"
	again, err := r.client.FindSystems(ctx, "Sol")
	if err != nil {
		t.Fatal(err)
	}
	if again[0].Name != "Sol" {
		t.Error("changing a returned slice changed the cache")
	}

	if _, err := decodeSystemLookup([]byte(`{"results":[{"id64":"Sol"}]}`)); err == nil {
		t.Error("a lookup answer with a string id decoded")
	}
	if s, err := decodeSystemLookup([]byte(`{"count":0,"query":"Zzzzqqq","results":[]}`)); err != nil || len(s) != 0 {
		t.Errorf("no match: %v, %v", s, err)
	}
}

// TestQueryEscape checks that a name with spaces and symbols is sent as one
// query value, with a space as %20.
func TestQueryEscape(t *testing.T) {
	for in, want := range map[string]string{
		"Sol":                "Sol",
		"Shinrarta Dezhra":   "Shinrarta%20Dezhra",
		"Wolf 359 & Co+?=#/": "Wolf%20359%20%26%20Co%2B%3F%3D%23%2F",
	} {
		if got := queryEscape(in); got != want {
			t.Errorf("queryEscape(%q) = %q, want %q", in, got, want)
		}
	}
}
