package spansh

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// built is a station search request as JSON, split up for checking.
type built struct {
	Filters         map[string]json.RawMessage `json:"filters"`
	Sort            json.RawMessage            `json:"sort"`
	Size            json.RawMessage            `json:"size"`
	Page            json.RawMessage            `json:"page"`
	ReferenceSystem json.RawMessage            `json:"reference_system"`
}

// build passes q through search.Service on a clock stopped at builderNow,
// builds the request the service's query makes against the recorded value
// lists, and returns it as JSON.
func build(t *testing.T, q search.StationQuery) built {
	t.Helper()
	return buildAt(t, q, builderNow)
}

// buildAt is build on a clock stopped at now.
func buildAt(t *testing.T, q search.StationQuery, now time.Time) built {
	t.Helper()
	req, _, err := seededClient(t).stationSearch(context.Background(), serviced(t, q, now))
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var b built
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatal(err)
	}
	return b
}

// filter returns one filter of a built request, or fails the test when it is
// not there.
func (b built) filter(t *testing.T, name string) []byte {
	t.Helper()
	f, ok := b.Filters[name]
	if !ok {
		t.Fatalf("the request has no %q filter; it has %v", name, b.filterNames())
	}
	return f
}

func (b built) filterNames() []string {
	var out []string
	for k := range b.Filters {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// onlyFilters fails the test unless the request has exactly these filters.
func (b built) onlyFilters(t *testing.T, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := b.filterNames(); !slices.Equal(got, want) {
		t.Errorf("filters = %v, want %v", got, want)
	}
}

// The type allow-lists the recorded type list gives.
const (
	defaultTypes = `{"value":["Asteroid base","Coriolis Starport","Dockable Planet Station","Dodec Starport",` +
		`"Mega ship","Ocellus Starport","Orbis Starport","Outpost","Planetary Construction Depot",` +
		`"Planetary Outpost","Planetary Port","Space Construction Depot","Surface Settlement"]}`
	typesWithCarriers = `{"value":["Asteroid base","Coriolis Starport","Dockable Planet Station","Dodec Starport",` +
		`"Drake-Class Carrier","Mega ship","Ocellus Starport","Orbis Starport","Outpost","Planetary Construction Depot",` +
		`"Planetary Outpost","Planetary Port","Space Construction Depot","Surface Settlement"]}`
	typesWithSettlements = `{"value":["Asteroid base","Coriolis Starport","Dockable Planet Station","Dodec Starport",` +
		`"Mega ship","Ocellus Starport","Orbis Starport","Outpost","Planetary Construction Depot",` +
		`"Planetary Outpost","Planetary Port","Settlement","Space Construction Depot","Surface Settlement"]}`
)

// TestFilterBuilders checks that each row of the filter table is built in
// exactly the shape verified against the live service, one subtest per row,
// and that a number range always carries its comparison.
func TestFilterBuilders(t *testing.T) {
	base := search.StationQuery{ReferenceSystem: "Sol"}

	t.Run("MaxDistanceLY", func(t *testing.T) {
		q := base
		q.MaxDistanceLY = 200
		sameJSON(t, build(t, q).filter(t, "distance"), `{"min":0,"max":200}`)

		q.MaxDistanceLY = 12.5
		sameJSON(t, build(t, q).filter(t, "distance"), `{"min":0,"max":12.5}`)
	})
	t.Run("Services", func(t *testing.T) {
		q := base
		q.Services = []search.StationService{search.ServiceRecordCleaner}
		sameJSON(t, build(t, q).filter(t, "services"),
			`[{"name":{"value":["Record Cleaner"]}}]`)

		// One entry per service: two entries means both are required.
		q.Services = []search.StationService{search.ServiceRecordCleaner, search.ServiceBlackMarket}
		sameJSON(t, build(t, q).filter(t, "services"),
			`[{"name":{"value":["Record Cleaner"]}},{"name":{"value":["Black Market"]}}]`)
	})
	t.Run("MaterialTraders", func(t *testing.T) {
		q := base
		q.MaterialTraders = []search.MaterialTrader{search.TraderRaw, search.TraderEncoded}
		sameJSON(t, build(t, q).filter(t, "material_trader"), `{"value":["Raw","Encoded"]}`)
	})
	t.Run("TechBrokers", func(t *testing.T) {
		q := base
		q.TechBrokers = []search.TechBroker{search.BrokerGuardian}
		sameJSON(t, build(t, q).filter(t, "technology_broker"), `{"value":["Guardian"]}`)
	})
	t.Run("LargePadOnly", func(t *testing.T) {
		q := base
		q.LargePadOnly = true
		sameJSON(t, build(t, q).filter(t, "has_large_pad"), `{"value":true}`)
	})
	t.Run("MaxArrivalLS", func(t *testing.T) {
		q := base
		q.MaxArrivalLS = 5000
		sameJSON(t, build(t, q).filter(t, "distance_to_arrival"), `{"comparison":"<=>","value":[0,5000]}`)
	})
	t.Run("Location", func(t *testing.T) {
		q := base
		q.Location = search.LocationOrbital
		sameJSON(t, build(t, q).filter(t, "is_planetary"), `{"value":false}`)

		q.Location = search.LocationPlanetary
		sameJSON(t, build(t, q).filter(t, "is_planetary"), `{"value":true}`)

		q.Location = search.LocationAny
		build(t, q).onlyFilters(t, "type")
	})
	t.Run("Type", func(t *testing.T) {
		q := base
		sameJSON(t, build(t, q).filter(t, "type"), defaultTypes)

		q.IncludeFleetCarriers = true
		sameJSON(t, build(t, q).filter(t, "type"), typesWithCarriers)

		q.IncludeFleetCarriers, q.IncludeSettlements = false, true
		sameJSON(t, build(t, q).filter(t, "type"), typesWithSettlements)
	})
	t.Run("Sort", func(t *testing.T) {
		sameJSON(t, build(t, base).Sort, `[{"distance":{"direction":"asc"}}]`)
	})
	t.Run("LimitPageAndReference", func(t *testing.T) {
		q := base
		q.ReferenceSystem, q.Limit, q.Page = "Shinrarta Dezhra", 7, 2
		b := build(t, q)
		sameJSON(t, b.Size, `7`)
		sameJSON(t, b.Page, `2`)
		sameJSON(t, b.ReferenceSystem, `"Shinrarta Dezhra"`)

		// Normalize's default page size is written when the query gives none.
		sameJSON(t, build(t, base).Size, `10`)
		sameJSON(t, build(t, base).Page, `0`)
	})
	t.Run("NoFilterUnlessAsked", func(t *testing.T) {
		build(t, base).onlyFilters(t, "type")
	})
	t.Run("RangeAlwaysCarriesComparison", func(t *testing.T) {
		from := rangeTime(time.Date(2026, 12, 1, 23, 25, 0, 0, time.UTC))
		to := rangeTime(time.Date(2026, 12, 5, 23, 25, 0, 0, time.UTC))
		for _, f := range []any{
			between[float64](0, 5000), rangeFilter[float64]{}, &rangeFilter[float64]{},
			between(from, to), rangeFilter[rangeTime]{}, &rangeFilter[rangeTime]{},
		} {
			data, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Comparison *string `json:"comparison"`
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.Comparison == nil || *got.Comparison != "<=>" {
				t.Errorf("%T %s: comparison is missing or not <=>", f, data)
			}
		}
	})
	t.Run("TimeRangeIsUTCToTheSecond", func(t *testing.T) {
		// Times are written as Spansh writes them, in UTC whatever their
		// zone, without a fraction of a second.
		east := time.FixedZone("UTC+2", 2*60*60)
		data, err := json.Marshal(between(
			rangeTime(time.Date(2026, 12, 2, 1, 25, 0, 999, east)),
			rangeTime(time.Date(2026, 12, 5, 23, 25, 7, 0, time.UTC)),
		))
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, data, `{"comparison":"<=>","value":["2026-12-01T23:25:00Z","2026-12-05T23:25:07Z"]}`)
	})
	t.Run("EmptyGroupIsAList", func(t *testing.T) {
		data, err := json.Marshal(anyOf())
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, data, `{"value":[]}`)
	})
}

// buyTritium is a market query: Tritium to buy, at least 1000 in stock.
func buyTritium() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol",
		Market:          &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: 1000},
	}
}

// sellGold is a market query: Gold to sell, at least 1000 in demand.
func sellGold() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol",
		Market:          &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinQuantity: 1000},
	}
}

// TestMarketFilterBuilders checks that each row of the market table is
// built in exactly the shape verified against the live service, one subtest
// per row. Each request is built from the query search.Service hands to the
// source, so the market window is the service's own.
func TestMarketFilterBuilders(t *testing.T) {
	t.Run("MarketBuying", func(t *testing.T) {
		sameJSON(t, build(t, buyTritium()).filter(t, "market"),
			`[{"name":"Tritium","supply":{"comparison":"<=>","value":[1000,999999999]}}]`)

		// The caller's spelling is resolved to Spansh's, and the minimum
		// quantity defaults to 1, never 0.
		q := buyTritium()
		q.Market.Commodity, q.Market.MinQuantity = "  tritium ", 0
		sameJSON(t, build(t, q).filter(t, "market"),
			`[{"name":"Tritium","supply":{"comparison":"<=>","value":[1,999999999]}}]`)
	})
	t.Run("MarketSelling", func(t *testing.T) {
		sameJSON(t, build(t, sellGold()).filter(t, "market"),
			`[{"name":"Gold","demand":{"comparison":"<=>","value":[1000,999999999]}}]`)
	})
	t.Run("FreshnessWindow", func(t *testing.T) {
		// The default age limit, 3 days, from 3 days before the clock to one
		// day after it, in UTC.
		sameJSON(t, build(t, buyTritium()).filter(t, "market_updated_at"),
			`{"comparison":"<=>","value":["2026-12-01T23:25:00Z","2026-12-05T23:25:00Z"]}`)

		q := sellGold()
		q.MaxAgeDays = 7
		sameJSON(t, build(t, q).filter(t, "market_updated_at"),
			`{"comparison":"<=>","value":["2026-11-27T23:25:00Z","2026-12-05T23:25:00Z"]}`)

		// A clock in another zone and between seconds: the window sent is
		// in UTC, on whole seconds, and inside the one rows are checked
		// against, so each end moves inward.
		now := builderNow.Add(500 * time.Millisecond).In(time.FixedZone("UTC-8", -8*60*60))
		sameJSON(t, buildAt(t, buyTritium(), now).filter(t, "market_updated_at"),
			`{"comparison":"<=>","value":["2026-12-01T23:25:01Z","2026-12-05T23:25:00Z"]}`)

		// The filters of a market search, and no others.
		build(t, buyTritium()).onlyFilters(t, "market", "market_updated_at", "type")
	})
	t.Run("SortByPriceBuying", func(t *testing.T) {
		// Price is the default sort with a market part: cheapest first.
		sameJSON(t, build(t, buyTritium()).Sort,
			`[{"market_buy_price":[{"name":"Tritium","direction":"asc"}]}]`)
	})
	t.Run("SortByPriceSelling", func(t *testing.T) {
		// Best-paying first.
		sameJSON(t, build(t, sellGold()).Sort,
			`[{"market_sell_price":[{"name":"Gold","direction":"desc"}]}]`)
	})
	t.Run("SortByDistanceWithMarket", func(t *testing.T) {
		for _, q := range []search.StationQuery{buyTritium(), sellGold()} {
			q.Sort = nearestStations
			sameJSON(t, build(t, q).Sort, `[{"distance":{"direction":"asc"}}]`)
		}
	})
	t.Run("HomeRareGoods", func(t *testing.T) {
		q := search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true}
		b := build(t, q)
		// One entry holding both marks, each true: the one shape verified.
		sameJSON(t, b.filter(t, "marketplace"),
			`[{"is_home_station":{"value":true},"is_rare":{"value":true}}]`)
		// The default age limit of such a search, 30 days, from 30 days
		// before the clock to one day after it.
		sameJSON(t, b.filter(t, "market_updated_at"),
			`{"comparison":"<=>","value":["2026-11-04T23:25:00Z","2026-12-05T23:25:00Z"]}`)
		// Nearest first, and no filter of a named commodity.
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
		b.onlyFilters(t, "marketplace", "market_updated_at", "type")

		q.MaxAgeDays = 7
		sameJSON(t, build(t, q).filter(t, "market_updated_at"),
			`{"comparison":"<=>","value":["2026-11-27T23:25:00Z","2026-12-05T23:25:00Z"]}`)

		// The station filters a query asks for are written beside it, each
		// as for any search.
		q = search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true, MaxDistanceLY: 20, LargePadOnly: true}
		b = build(t, q)
		b.onlyFilters(t, "distance", "has_large_pad", "marketplace", "market_updated_at", "type")
		sameJSON(t, b.filter(t, "type"), defaultTypes)

		// A search for a named commodity keeps its market filter and has no
		// marketplace filter.
		build(t, buyTritium()).onlyFilters(t, "market", "market_updated_at", "type")
	})
	t.Run("CommodityNames", func(t *testing.T) {
		r := newReplay(t)
		ctx := context.Background()
		got, err := r.client.Names(ctx, search.VocabCommodity)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, recordedList(t, fieldMarket)) {
			t.Errorf("names = %q, want the recorded list's values", got)
		}

		// The list is kept: a second call sends nothing, and changing a
		// returned slice does not change what is kept.
		got[0] = "changed"
		again, err := r.client.Names(ctx, search.VocabCommodity)
		if err != nil {
			t.Fatal(err)
		}
		if again[0] == "changed" {
			t.Error("changing a returned slice changed the kept list")
		}
		if n := r.srv.RequestsTo(stationFieldValuesPath + "market"); n != 1 {
			t.Errorf("%d requests for the market list, want 1", n)
		}

		if _, err := r.client.Names(ctx, "planet"); err == nil {
			t.Error("a vocabulary with no list gave names")
		}
	})
}

// TestStationSearchRejectsUnnormalisedQuery checks that a query the service
// did not prepare is reported rather than written: Stations takes the
// service's queries only, so this is a caller's bug, not a contract error.
func TestStationSearchRejectsUnnormalisedQuery(t *testing.T) {
	c := seededClient(t)
	ctx := context.Background()

	// market returns the service's query for buyTritium with its market
	// part changed by change.
	market := func(change func(*search.MarketFilter)) search.StationQuery {
		q := serviced(t, buyTritium(), builderNow)
		m := *q.Market
		change(&m)
		q.Market = &m
		return q
	}
	// Normalised, but with no market window: it did not come from the
	// service.
	noWindow, err := buyTritium().Normalize()
	if err != nil {
		t.Fatal(err)
	}
	// The same for ships and for modules.
	shipsNoWindow, err := search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Anaconda"}}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	modulesNoWindow, err := search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{fsd5A()}}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	// And for the stations rare goods come from.
	rareGoodsNoWindow, err := search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	// shipsAndModules returns the service's query for ships and modules
	// with its ships or module filters changed by change.
	shipsAndModules := func(change func(*search.StationQuery)) search.StationQuery {
		q := serviced(t, search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Anaconda"}, Modules: []search.ModuleFilter{fsd5A()}}, builderNow)
		q.Ships, q.Modules = slices.Clone(q.Ships), slices.Clone(q.Modules)
		change(&q)
		return q
	}

	for name, q := range map[string]search.StationQuery{
		"Location": {ReferenceSystem: "Sol", Sort: nearestStations, Location: "underwater"},
		// A price sort with no market part: there is no price to sort by,
		// and Normalize refuses it.
		"PriceSortWithoutMarket": {ReferenceSystem: "Sol", Location: search.LocationAny, Sort: search.SortOrder[search.StationSort]{By: search.SortPrice}},
		"Service":                {ReferenceSystem: "Sol", Location: search.LocationAny, Sort: nearestStations, Services: []search.StationService{"spa"}},
		"MarketWithoutWindow":    noWindow,
		"Side":                   market(func(m *search.MarketFilter) { m.Side = "barter" }),
		"MinQuantityZero":        market(func(m *search.MarketFilter) { m.MinQuantity = 0 }),
		"UnresolvedCommodity":    market(func(m *search.MarketFilter) { m.Commodity = "tritium" }),
		"ShipsWithoutWindow":     shipsNoWindow,
		"ModulesWithoutWindow":   modulesNoWindow,
		"RareGoodsWithoutWindow": rareGoodsNoWindow,
		"UnresolvedShip":         shipsAndModules(func(q *search.StationQuery) { q.Ships[0] = "anaconda" }),
		"UnresolvedModule":       shipsAndModules(func(q *search.StationQuery) { q.Modules[0].Name = "frame shift drive" }),
		"UnmappedRating":         shipsAndModules(func(q *search.StationQuery) { q.Modules[0].Rating = "Z" }),
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := c.stationSearch(ctx, q)
			if err == nil {
				t.Fatal("no error")
			}
			if isContract(err) {
				t.Errorf("error = %v; an unmapped value is the caller's bug, not Spansh's", err)
			}
		})
	}
}
