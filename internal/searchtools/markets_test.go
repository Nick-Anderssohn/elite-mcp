package searchtools_test

import (
	"encoding/json"
	"fmt"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// marketArgs are the arguments every find_commodity_markets call in these
// tests starts from: the three required ones.
func marketArgs(extra map[string]any) map[string]any {
	args := map[string]any{"reference_system": "Sol", "commodity": "Tritium", "intent": "buy"}
	for k, v := range extra {
		args[k] = v
	}
	return args
}

// marketPage is a one-row page of a search for Tritium to buy from Sol,
// enough for a call to succeed.
func marketPage() search.StationPage {
	return search.StationPage{
		Reference: search.System{Name: "Sol"},
		Stations: []search.Station{{
			Name: "Abraham Lincoln", Type: "Orbis Starport", Class: search.ClassStation, SystemName: "Sol",
			LargestPad: search.PadLarge, UpdatedAt: fixedNow.Add(-time.Hour), MarketUpdatedAt: fixedNow.Add(-time.Hour),
			Market: &search.MarketOffer{Commodity: "Tritium", BuyPrice: 50000, SellPrice: 49000, Supply: 2000, Demand: 1},
		}},
		Total: 1, Limit: search.DefaultLimit,
		Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: 1},
	}
}

func TestFindCommodityMarketsBuildsQuery(t *testing.T) {
	cases := []struct {
		name  string
		args  map[string]any
		check func(t *testing.T, q search.StationQuery)
	}{
		{"reference_system", nil, func(t *testing.T, q search.StationQuery) {
			if q.ReferenceSystem != "Sol" {
				t.Errorf("ReferenceSystem = %q, want Sol", q.ReferenceSystem)
			}
		}},
		{"commodity", map[string]any{"commodity": "agronomic treatment"}, func(t *testing.T, q search.StationQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if q.Market == nil || q.Market.Commodity != "agronomic treatment" {
				t.Errorf("Market = %+v, want the commodity as written", q.Market)
			}
		}},
		{"intent_buy", map[string]any{"intent": "buy"}, func(t *testing.T, q search.StationQuery) {
			if q.Market == nil || q.Market.Side != search.SideBuy {
				t.Errorf("Market = %+v, want the side %q", q.Market, search.SideBuy)
			}
		}},
		{"intent_sell", map[string]any{"intent": "sell"}, func(t *testing.T, q search.StationQuery) {
			if q.Market == nil || q.Market.Side != search.SideSell {
				t.Errorf("Market = %+v, want the side %q", q.Market, search.SideSell)
			}
		}},
		{"min_quantity", map[string]any{"min_quantity": 1000}, func(t *testing.T, q search.StationQuery) {
			if q.Market == nil || q.Market.MinQuantity != 1000 {
				t.Errorf("Market = %+v, want a minimum quantity of 1000", q.Market)
			}
		}},
		{"max_age_days", map[string]any{"max_age_days": search.MaxAgeDaysLimit}, func(t *testing.T, q search.StationQuery) {
			if q.MaxAgeDays != search.MaxAgeDaysLimit {
				t.Errorf("MaxAgeDays = %d, want %d", q.MaxAgeDays, search.MaxAgeDaysLimit)
			}
		}},
		{"sort_by_price", map[string]any{"sort_by": "price"}, func(t *testing.T, q search.StationQuery) {
			if q.Sort.By != search.SortPrice {
				t.Errorf("Sort = %q, want %q", q.Sort.By, search.SortPrice)
			}
		}},
		{"sort_by_distance", map[string]any{"sort_by": "distance"}, func(t *testing.T, q search.StationQuery) {
			if q.Sort.By != search.SortDistance {
				t.Errorf("Sort = %q, want %q", q.Sort.By, search.SortDistance)
			}
		}},
		{"max_distance_ly", map[string]any{"max_distance_ly": 42.5}, func(t *testing.T, q search.StationQuery) {
			if q.MaxDistanceLY != 42.5 {
				t.Errorf("MaxDistanceLY = %v, want 42.5", q.MaxDistanceLY)
			}
		}},
		{"large_pad_only", map[string]any{"large_pad_only": true}, func(t *testing.T, q search.StationQuery) {
			if !q.LargePadOnly {
				t.Error("LargePadOnly = false, want true")
			}
		}},
		{"max_arrival_ls", map[string]any{"max_arrival_ls": 2000}, func(t *testing.T, q search.StationQuery) {
			if q.MaxArrivalLS != 2000 {
				t.Errorf("MaxArrivalLS = %v, want 2000", q.MaxArrivalLS)
			}
		}},
		{"location", map[string]any{"location": "planetary"}, func(t *testing.T, q search.StationQuery) {
			if q.Location != search.LocationPlanetary {
				t.Errorf("Location = %q, want %q", q.Location, search.LocationPlanetary)
			}
		}},
		{"include_fleet_carriers", map[string]any{"include_fleet_carriers": true}, func(t *testing.T, q search.StationQuery) {
			if !q.IncludeFleetCarriers || q.IncludeSettlements {
				t.Errorf("IncludeFleetCarriers, IncludeSettlements = %t, %t; want true, false", q.IncludeFleetCarriers, q.IncludeSettlements)
			}
		}},
		{"include_settlements", map[string]any{"include_settlements": true}, func(t *testing.T, q search.StationQuery) {
			if !q.IncludeSettlements || q.IncludeFleetCarriers {
				t.Errorf("IncludeSettlements, IncludeFleetCarriers = %t, %t; want true, false", q.IncludeSettlements, q.IncludeFleetCarriers)
			}
		}},
		{"limit", map[string]any{"limit": search.MaxLimit}, func(t *testing.T, q search.StationQuery) {
			if q.Limit != search.MaxLimit {
				t.Errorf("Limit = %d, want %d", q.Limit, search.MaxLimit)
			}
		}},
		{"page", map[string]any{"page": 3}, func(t *testing.T, q search.StationQuery) {
			if q.Page != 3 {
				t.Errorf("Page = %d, want 3", q.Page)
			}
		}},
		{"absent_values", nil, func(t *testing.T, q search.StationQuery) {
			// Absent values mean "no limit" and "the default". Whether the
			// SDK filled a schema default in or not, the query must
			// normalise to the same as one that gives only the required
			// arguments.
			got, err := q.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			want, err := search.StationQuery{
				ReferenceSystem: "Sol",
				Market:          &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy},
			}.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("normalised query = %+v (market %+v), want %+v (market %+v)", got, got.Market, want, want.Market)
			}
			if q.MaxDistanceLY != 0 || q.MaxArrivalLS != 0 || q.LargePadOnly {
				t.Errorf("query has a filter that was not asked for: %+v", q)
			}
			if q.Services != nil || q.MaterialTraders != nil || q.TechBrokers != nil {
				t.Errorf("a market query asks for services: %+v", q)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{page: marketPage()}
			cs, _ := connect(t, fake, fixedNow)
			mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, marketArgs(c.args)))
			c.check(t, fake.lastQuery(t))
		})
	}
}

func TestFindCommodityMarketsBuildsOutput(t *testing.T) {
	// A time zone other than UTC, to show market_updated_at is written in
	// UTC.
	cet := time.FixedZone("CET", 3600)
	rows := []search.Station{
		{
			MarketID: 128016640, Name: "Abraham Lincoln", Type: "Orbis Starport", Class: search.ClassStation,
			SystemName: "Sol", DistanceLY: 0, ArrivalLS: 496.5, LargestPad: search.PadLarge,
			Services:  []search.StationService{search.ServiceMarket},
			UpdatedAt: fixedNow.Add(-10 * time.Minute), MarketUpdatedAt: fixedNow.Add(-(49*time.Hour + 59*time.Minute)).In(cet),
			Market: &search.MarketOffer{Commodity: "Tritium", BuyPrice: 47015, SellPrice: 46507, Supply: 2260, Demand: 1},
		},
		{
			MarketID: 3900000001, Name: "Test Settlement", Type: "Surface Settlement", Class: search.ClassSettlement,
			SystemName: "Barnard's Star", DistanceLY: 5.956, ArrivalLS: 30.0, Planetary: true, LargestPad: search.PadUnknown,
			// A source clock ahead of ours, within the skew: the market is 0 hours old.
			UpdatedAt: fixedNow, MarketUpdatedAt: fixedNow.Add(4 * time.Minute),
			Market: &search.MarketOffer{Commodity: "Tritium", BuyPrice: 48000, SellPrice: 52000, Supply: 12, Demand: 3400},
		},
	}
	base := func(side search.TradeSide) search.StationPage {
		return search.StationPage{
			Reference: search.System{ID: 10477373803, Name: "Sol"},
			Stations:  rows, Total: 31, Page: 1, Limit: 2,
			Market: &search.MarketFilter{Commodity: "Tritium", Side: side, MinQuantity: 10},
		}
	}
	row := func(name, system, typ, kind string, dist, arrival float64, pad string, planetary bool, price, quantity float64, at string, age float64) map[string]any {
		return map[string]any{
			"name": name, "system": system, "type": typ, "kind": kind,
			"distance_ly": dist, "arrival_ls": arrival, "largest_pad": pad, "planetary": planetary,
			"price_cr": price, "quantity": quantity, "market_updated_at": at, "market_age_hours": age,
		}
	}

	cases := []struct {
		name  string
		side  search.TradeSide
		input string // the commodity as the caller writes it
		want  []any
	}{
		{"buy", search.SideBuy, "tritium", []any{
			row("Abraham Lincoln", "Sol", "Orbis Starport", "station", 0, 497, "large", false, 47015, 2260, "3311-03-12T10:01:00Z", 49),
			row("Test Settlement", "Barnard's Star", "Surface Settlement", "settlement", 5.96, 30, "unknown", true, 48000, 12, "3311-03-14T12:04:00Z", 0),
		}},
		{"sell", search.SideSell, "TRITIUM", []any{
			row("Abraham Lincoln", "Sol", "Orbis Starport", "station", 0, 497, "large", false, 46507, 1, "3311-03-12T10:01:00Z", 49),
			row("Test Settlement", "Barnard's Star", "Surface Settlement", "settlement", 5.96, 30, "unknown", true, 52000, 3400, "3311-03-14T12:04:00Z", 0),
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, _ := connect(t, &fakeSearcher{page: base(c.side)}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, marketArgs(map[string]any{
				"commodity": c.input, "intent": string(c.side), "page": 1, "limit": 2, "include_settlements": true,
			})))
			want := map[string]any{
				"reference_system": "Sol",
				"commodity":        "Tritium", // the source's spelling, not the caller's
				"intent":           string(c.side),
				"stations":         c.want,
				"total":            31.0,
				"total_is_capped":  false,
				"page":             1.0,
				"next_page":        2.0,
				"data_source":      got["data_source"], // checked below
			}
			if !reflect.DeepEqual(got, want) {
				gb, _ := json.MarshalIndent(got, "", "  ")
				wb, _ := json.MarshalIndent(want, "", "  ")
				t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
			}
			if ds, _ := got["data_source"].(string); !strings.Contains(ds, "Spansh") || !strings.Contains(ds, "players") {
				t.Errorf("data_source = %q, want it to name Spansh and say the data is reported by players", ds)
			}
			if s := fmt.Sprint(got); strings.Contains(s, "128016640") || strings.Contains(s, "10477373803") {
				t.Errorf("output carries an id: %v", got)
			}
		})
	}

	t.Run("empty_page", func(t *testing.T) {
		// A page with no rows still names the commodity as the source
		// spells it, from the page's market part.
		p := search.StationPage{
			Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit,
			Market: &search.MarketFilter{Commodity: "Agronomic Treatment", Side: search.SideBuy, MinQuantity: 200},
		}
		cs, logs := connect(t, &fakeSearcher{page: p}, fixedNow)
		text, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, marketArgs(map[string]any{
			"commodity": "agronomic  treatment", "min_quantity": 200, "max_age_days": 1, "max_distance_ly": 20,
		})))
		if !strings.Contains(text, `"stations":[]`) {
			t.Errorf("result text has no empty stations list:\n%s", text)
		}
		if got["commodity"] != "Agronomic Treatment" || got["intent"] != "buy" {
			t.Errorf("commodity, intent = %v, %v; want Agronomic Treatment, buy", got["commodity"], got["intent"])
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("next_page = %v, want it absent", got["next_page"])
		}
		hint, _ := got["hint"].(string)
		for _, w := range []string{"No station matched", "Sol", "max_distance_ly", "max_age_days", "min_quantity",
			"include_fleet_carriers", "include_settlements"} {
			if !strings.Contains(hint, w) {
				t.Errorf("hint %q does not mention %q", hint, w)
			}
		}
		for _, w := range []string{"services", "large_pad_only", "location", "max_arrival_ls"} {
			if strings.Contains(hint, w) {
				t.Errorf("hint %q mentions %q, which the search did not use", hint, w)
			}
		}
		if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "ok" {
			t.Errorf("log lines = %v, want one with outcome ok", recs)
		}
	})

	t.Run("hint_when_nothing_left_to_widen", func(t *testing.T) {
		p := search.StationPage{
			Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit,
			Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideSell, MinQuantity: search.DefaultMinDemand},
		}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		// min_quantity at the selling default, given outright: nothing to
		// lower, although it is above the buying default.
		_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, marketArgs(map[string]any{
			"intent": "sell", "min_quantity": search.SideSell.DefaultMinQuantity(),
			"max_age_days": search.MaxAgeDaysLimit, "include_fleet_carriers": true, "include_settlements": true,
		})))
		if hint, _ := got["hint"].(string); !strings.Contains(hint, "no filter left to widen") {
			t.Errorf("hint = %q, want it to say there is no filter left to widen", hint)
		}
	})

	t.Run("next_page", func(t *testing.T) {
		p := marketPage()
		p.Total, p.Limit = 30, 1
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, marketArgs(map[string]any{"limit": 1})))
		if got["next_page"] != 1.0 {
			t.Errorf("next_page = %v, want 1", got["next_page"])
		}
		if _, ok := got["hint"]; ok {
			t.Errorf("a page with rows has a hint: %v", got["hint"])
		}
	})

	// Neither page can come from search.Service, which fills in the market
	// part and verifies every row's offer. The tool does not guess.
	for _, c := range []struct {
		name string
		page func() search.StationPage
	}{
		{"page_without_market_part", func() search.StationPage { p := marketPage(); p.Market = nil; return p }},
		{"row_without_offer", func() search.StationPage { p := marketPage(); p.Stations[0].Market = nil; return p }},
	} {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{page: c.page()}, fixedNow)
			res := callTool(t, cs, findCommodityMarkets, marketArgs(nil))
			if !res.IsError || mcptest.OnlyText(t, res) != toolkit.GenericFailure {
				t.Errorf("result = %s (error %t), want the generic failure", mcptest.OnlyText(t, res), res.IsError)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "ERROR" {
				t.Errorf("log lines = %v, want one at error level", recs)
			}
		})
	}
}

// testMarketSchemaComesFromDomain is TestSchemaComesFromDomain for
// find_commodity_markets.
func testMarketSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: marketPage()}, fixedNow)
	schema := viewOf(t, listedToolNamed(t, cs, findCommodityMarkets).InputSchema)
	props := schema.Properties

	// Nothing is required: reference_system left out starts from the
	// player's system, a rare goods search need name no commodity and no
	// intent, and the tool's own rules refuse a call that asks for neither.
	if len(schema.Required) != 0 {
		t.Errorf("required = %v, want none", schema.Required)
	}
	rare := props["rare_goods"]
	if rare.Type != "boolean" || rare.Default != false {
		t.Errorf("rare_goods type, default = %v, %v; want boolean, false", rare.Type, rare.Default)
	}
	intent := props["intent"]
	if !reflect.DeepEqual(intent.Enum, anyStrings(search.AllTradeSides())) {
		t.Errorf("intent enum = %v, want %v", intent.Enum, search.AllTradeSides())
	}

	// The defaults of sort_by and max_age_days are what Normalize applies,
	// and they depend on what is searched for: a schema default would be
	// filled in by the SDK for both kinds of search, so there is none, and
	// the description and the schema texts state each.
	n, err := search.StationQuery{
		ReferenceSystem: "Sol",
		Market:          &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy},
	}.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	r, err := search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true}.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	sortBy := props["sort_by"]
	if !reflect.DeepEqual(sortBy.Enum, anyStrings(search.AllStationSorts())) {
		t.Errorf("sort_by enum = %v, want %v", sortBy.Enum, search.AllStationSorts())
	}
	if sortBy.Default != nil {
		t.Errorf("sort_by default = %v, want none: it depends on what is searched for", sortBy.Default)
	}
	sortText, _ := propertyDescription(t, listedToolNamed(t, cs, findCommodityMarkets), "sort_by")
	if want := fmt.Sprintf("Left out, it is %s for a named commodity; with rare_goods rows are nearest first, unless sort_direction is descending, and price and quantity are refused there.", n.Sort.By); !strings.Contains(sortText, want) ||
		r.Sort.By != search.SortDistance {
		t.Errorf("sort_by text %q does not give the sorts Normalize applies, %s and %s", sortText, n.Sort.By, r.Sort.By)
	}
	minQ := props["min_quantity"]
	if minQ.Minimum == nil || *minQ.Minimum != 1 || minQ.Maximum != nil {
		t.Errorf("min_quantity minimum, maximum = %v, %v; want 1, none", minQ.Minimum, minQ.Maximum)
	}
	// The default depends on intent, which a schema default cannot express:
	// the schema gives none, and the description states both, as Normalize
	// applies them.
	if minQ.Default != nil {
		t.Errorf("min_quantity default = %v, want none: it depends on intent", minQ.Default)
	}
	d := listedToolNamed(t, cs, findCommodityMarkets).Description
	for _, side := range search.AllTradeSides() {
		ns, err := search.StationQuery{
			ReferenceSystem: "Sol",
			Market:          &search.MarketFilter{Commodity: "Tritium", Side: side},
		}.Normalize()
		if err != nil {
			t.Fatalf("Normalize: %v", err)
		}
		want := fmt.Sprintf("%d when %sing", ns.Market.MinQuantity, side)
		if !strings.Contains(d, want) {
			t.Errorf("description does not give the %s default of min_quantity: want %q in %q", side, want, d)
		}
	}
	age := props["max_age_days"]
	if age.Minimum == nil || *age.Minimum != 1 {
		t.Errorf("max_age_days minimum = %v, want 1", age.Minimum)
	}
	if age.Maximum == nil || *age.Maximum != search.MaxAgeDaysLimit {
		t.Errorf("max_age_days maximum = %v, want %d", age.Maximum, search.MaxAgeDaysLimit)
	}
	if age.Default != nil {
		t.Errorf("max_age_days default = %v, want none: it depends on what is searched for", age.Default)
	}
	ageText, _ := propertyDescription(t, listedToolNamed(t, cs, findCommodityMarkets), "max_age_days")
	for _, want := range []string{
		fmt.Sprintf("Left out, it is %d, and %d with rare_goods.", n.MaxAgeDays, r.MaxAgeDays),
	} {
		if !strings.Contains(ageText, want) || !strings.Contains(d, strings.Replace(want, "it is", "max_age_days is", 1)) {
			t.Errorf("the description or the text of max_age_days, %q, does not say %q, the ages Normalize applies", ageText, want)
		}
	}
	for name, want := range map[string]any{"commodity": "string", "intent": "string", "min_quantity": "integer", "max_age_days": "integer", "rare_goods": "boolean"} {
		if props[name].Type != want {
			t.Errorf("%s type = %v, want %v", name, props[name].Type, want)
		}
	}

	for _, name := range []string{"max_price_cr", "min_price_cr"} {
		checkPriceLimit(t, name, props[name])
	}

	// The shared properties are built by the same code as find_stations'
	// own, so their schemas are the same.
	stations := viewOf(t, listedToolNamed(t, cs, findStations).InputSchema).Properties
	shared := append([]string{"reference_system", "max_distance_ly", "reference_system_only", "large_pad_only", "max_arrival_ls",
		"location", "include_fleet_carriers", "include_settlements", "limit", "page", "sort_name"}, stationFilterNames()...)
	for _, name := range shared {
		if !reflect.DeepEqual(props[name], stations[name]) {
			t.Errorf("%s = %+v; find_stations has %+v", name, props[name], stations[name])
		}
	}

	// A market search uses every StationQuery field but the ships and
	// modules.
	wantProps := append(shared, "commodity", "intent", "min_quantity", "max_price_cr", "min_price_cr", "max_age_days", "sort_by", "sort_direction", "rare_goods")
	if len(props) != len(wantProps) {
		t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
	}
	for _, name := range wantProps {
		if _, ok := props[name]; !ok {
			t.Errorf("input has no property %q", name)
		}
	}
}

// checkPriceLimit checks that p, the schema of the price limit named name, is
// a whole number within package search's bounds, with no default.
func checkPriceLimit(t *testing.T, name string, p schemaView) {
	t.Helper()
	if !reflect.DeepEqual(p.Type, []any{"null", "integer"}) || p.Default != nil {
		t.Errorf("%s type, default = %v, %v; want a whole number or null, none", name, p.Type, p.Default)
	}
	if p.Minimum == nil || *p.Minimum != search.MinPriceCR || p.Maximum == nil || *p.Maximum != search.MaxPriceCR {
		t.Errorf("%s bounds = %v..%v, want %d..%d", name, p.Minimum, p.Maximum, search.MinPriceCR, search.MaxPriceCR)
	}
}

// testMarketDescriptionRules is TestDescriptionRules for
// find_commodity_markets.
func testMarketDescriptionRules(t *testing.T) {
	fake := &fakeSearcher{page: marketPage()}
	cs, _ := connect(t, fake, fixedNow)
	d := listedToolNamed(t, cs, findCommodityMarkets).Description

	if len(d) >= 4000 {
		t.Errorf("description is %d characters, want under 4000", len(d))
	}
	if !strings.HasPrefix(d, "Finds Elite Dangerous station markets") {
		t.Errorf("description does not start with what the tool finds: %q", d)
	}
	body, example, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with an example call: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range []string{
		"fleet carriers", "settlements", "left out unless", "carrier prices and stock change quickly", // what is left out, and why
		"older than max_age_days is never shown",                               // the freshness rule
		"intent buy", "intent sell", "price_cr", "quantity", "stock", "demand", // what the numbers mean
		"reported by players", "market_updated_at", "market_age_hours", // the data's age
		"reference_system may be left out", "sent to spansh", // where a search starts
	} {
		if !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
			t.Errorf("description does not say %q", want)
		}
	}

	if strings.Contains(example, "\n") {
		t.Errorf("example is more than one line: %q", example)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(example), &args); err != nil {
		t.Fatalf("example is not a JSON object: %v: %q", err, example)
	}
	for _, name := range []string{"reference_system", "commodity", "intent"} {
		if _, ok := args[name]; !ok {
			t.Errorf("example names no %s: %q", name, example)
		}
	}
	mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, args))
}

// testMarketLargestAnswerFitsBudget is TestLargestAnswerFitsBudget for
// find_commodity_markets.
func testMarketLargestAnswerFitsBudget(t *testing.T) {
	text, _ := largestMarketAnswer(t)
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// largestMarketAnswer returns the text and the decoded answer of the largest
// answer a search for one commodity can give: the most rows, every number at
// its widest, a fleet carrier of the widest docking access on every row, the
// three covered filters in the call with a note of each at its bound, and
// carrier_docking_access in the call with the page's counts.
func largestMarketAnswer(t *testing.T) (string, map[string]any) {
	t.Helper()
	// The longest names in the game are under 40 characters; these are
	// longer, so the bound holds with room to spare.
	long := strings.Repeat("W", 60)
	p := search.StationPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
		Market:   &search.MarketFilter{Commodity: long, Side: search.SideSell, MinQuantity: 999999999},
		Unmapped: stationNotesAtTheBound(), CarrierScan: fullScan(), MaxAgeDays: search.DefaultRareGoodsMaxAgeDays,
	}
	for i := range search.MaxLimit {
		p.Stations = append(p.Stations, atItsWidest(search.Station{
			Name: long, Type: long, Class: search.ClassFleetCarrier, SystemName: long,
			DistanceLY: 12345.67 + float64(i), ArrivalLS: 9999999, Planetary: true, LargestPad: search.PadUnknown,
			CarrierDockingAccess: widestDockingAccess(),
			Services:             search.AllStationServices(), UpdatedAt: fixedNow.Add(-99999 * time.Hour),
			MarketUpdatedAt: fixedNow.Add(-99999 * time.Hour),
			// Both marks, so each row has rare_good and home_station.
			Market: &search.MarketOffer{Commodity: long, BuyPrice: 999999999, SellPrice: 999999999, Supply: 999999999, Demand: 999999999, Rare: true, HomeStation: true},
		}))
	}
	cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
	text, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, withEveryRowProperty(map[string]any{
		"reference_system": long, "commodity": long, "intent": "sell", "limit": search.MaxLimit, "include_fleet_carriers": true,
		"carrier_docking_access": []string{string(widestDockingAccess())},
	})))
	rows, _ := got["stations"].([]any)
	if len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	rowsAreAtTheirWidest(t, rows)
	if got["max_age_days"] != float64(search.DefaultRareGoodsMaxAgeDays) {
		t.Fatalf("max_age_days = %v, want the age the search took", got["max_age_days"])
	}
	return text, got
}

// rareGoodsArgs are the arguments of a rare goods search from Sol, with
// extra added.
func rareGoodsArgs(extra map[string]any) map[string]any {
	args := map[string]any{"reference_system": "Sol", "rare_goods": true}
	for k, v := range extra {
		args[k] = v
	}
	return args
}

// rareGoodsPage is a page of a rare goods search from Sol: two stations, the
// first with more rare goods than a row keeps, as search.Service leaves it.
func rareGoodsPage() search.StationPage {
	good := func(name string, price, supply int) search.MarketOffer {
		return search.MarketOffer{Commodity: name, BuyPrice: price, SellPrice: price - 100, Supply: supply, Demand: 1, Rare: true, HomeStation: true}
	}
	return search.StationPage{
		Reference: search.System{ID: 10477373803, Name: "Sol"},
		Stations: []search.Station{
			{
				MarketID: 128000000, Name: "Example Port", Type: "Coriolis Starport", Class: search.ClassStation,
				SystemName: "Example One", DistanceLY: 4.381, ArrivalLS: 12.4, LargestPad: search.PadLarge,
				UpdatedAt: fixedNow.Add(-time.Hour), MarketUpdatedAt: fixedNow.Add(-(26*time.Hour + 30*time.Minute)),
				RareGoods: []search.MarketOffer{
					good("Example Brandy", 3500, 24), good("Example Eggs", 0, 0),
					good("Example Gin", 2900, 12), good("Example Milk", 4100, 7),
				},
				RareGoodsOmitted: 1,
			},
			{
				MarketID: 128000001, Name: "Example Outpost", Type: "Outpost", Class: search.ClassStation,
				SystemName: "Example Two", DistanceLY: 9.5, ArrivalLS: 801, LargestPad: search.PadMedium,
				UpdatedAt: fixedNow.Add(-time.Hour), MarketUpdatedAt: fixedNow.Add(-3 * time.Hour),
				RareGoods: []search.MarketOffer{good("Example Tea", 1200, 0)},
			},
		},
		Total: 12, Page: 0, Limit: 2,
	}
}

// normalised returns q, a query of any search, as its Normalize leaves it,
// failing the test when it is refused.
func normalised[Q interface{ Normalize() (Q, error) }](t *testing.T, q Q) Q {
	t.Helper()
	n, err := q.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	return n
}

// TestFindCommodityMarketsRareGoods checks the search for the stations rare
// goods come from: the query it builds, the answer it maps, that the SDK
// fills in no default of sort_by or max_age_days, the tool's own rules of the
// call, each checked before anything is read or sent, the empty answer, and
// a search from the player's system.
func TestFindCommodityMarketsRareGoods(t *testing.T) {
	t.Run("builds_the_query", func(t *testing.T) {
		fake := &fakeSearcher{page: rareGoodsPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(map[string]any{
			"intent": "buy", "sort_by": "distance", "max_age_days": 10, "max_distance_ly": 30,
			"large_pad_only": true, "include_settlements": true, "limit": 2,
		})))
		q := fake.lastQuery(t)
		want := search.StationQuery{
			ReferenceSystem: "Sol", HomeRareGoods: true, MaxAgeDays: 10, Sort: search.SortOrder[search.StationSort]{By: search.SortDistance},
			MaxDistanceLY: 30, LargePadOnly: true, IncludeSettlements: true, Limit: 2,
		}
		// The SDK may fill in the defaults of the shared arguments, so the
		// two are compared as the search sees them.
		if got, want := normalised(t, q), normalised(t, want); !reflect.DeepEqual(got, want) {
			t.Errorf("query = %+v, want %+v", got, want)
		}
	})

	t.Run("builds_the_output", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{page: rareGoodsPage()}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(map[string]any{"limit": 2})))
		good := func(name string, price, supply float64) map[string]any {
			return map[string]any{"commodity": name, "price_cr": price, "supply": supply}
		}
		want := map[string]any{
			"reference_system": "Sol",
			"intent":           "buy",
			"rare_goods":       true,
			"stations": []any{
				map[string]any{
					"name": "Example Port", "system": "Example One", "type": "Coriolis Starport", "kind": "station",
					"distance_ly": 4.38, "arrival_ls": 12.0, "largest_pad": "large", "planetary": false,
					"market_updated_at": "3311-03-13T09:30:00Z", "market_age_hours": 26.0,
					"home_rare_goods": []any{
						good("Example Brandy", 3500, 24), good("Example Eggs", 0, 0),
						good("Example Gin", 2900, 12), good("Example Milk", 4100, 7),
					},
					"home_rare_goods_omitted": 1.0,
				},
				map[string]any{
					"name": "Example Outpost", "system": "Example Two", "type": "Outpost", "kind": "station",
					"distance_ly": 9.5, "arrival_ls": 801.0, "largest_pad": "medium", "planetary": false,
					"market_updated_at": "3311-03-14T09:00:00Z", "market_age_hours": 3.0,
					"home_rare_goods": []any{good("Example Tea", 1200, 0)},
				},
			},
			"total":           12.0,
			"total_is_capped": false,
			"page":            0.0,
			"next_page":       1.0,
			"data_source":     got["data_source"],
		}
		if !reflect.DeepEqual(got, want) {
			gb, _ := json.MarshalIndent(got, "", "  ")
			wb, _ := json.MarshalIndent(want, "", "  ")
			t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
		}
		if s := fmt.Sprint(got); strings.Contains(s, "128000000") || strings.Contains(s, "10477373803") {
			t.Errorf("output carries an id: %v", got)
		}
	})

	t.Run("schema_defaults_are_not_filled_in", func(t *testing.T) {
		// Neither sort_by nor max_age_days is given. Had either a schema
		// default, the SDK would fill it in, and a rare goods search would
		// arrive sorted by price, and be refused, or cut to 3 days.
		fake := &fakeSearcher{page: rareGoodsPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(nil)))
		q := fake.lastQuery(t)
		if q.Sort.By != "" || q.MaxAgeDays != 0 {
			t.Errorf("sort, max age = %q, %d; want both left out", q.Sort.By, q.MaxAgeDays)
		}
		n, err := q.Normalize()
		if err != nil {
			t.Fatalf("Normalize: %v", err)
		}
		if n.Sort.By != search.SortDistance || n.MaxAgeDays != 30 {
			t.Errorf("normalised sort, max age = %q, %d; want %q and 30 days", n.Sort.By, n.MaxAgeDays, search.SortDistance)
		}
	})

	// Each refused call is refused by the tool, in its own words, before
	// the player's system is asked for or a search runs.
	refusal := func(given string) string {
		return "With rare_goods true the search is for the stations that rare goods come from, " +
			"and these arguments do not apply to it: " + given + ". " +
			"Leave them out and call again; to buy or sell one rare good, name it in commodity and leave rare_goods out."
	}
	for _, c := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"neither_commodity_nor_rare_goods", map[string]any{"intent": "buy", "rare_goods": false},
			"The call names no commodity and does not set rare_goods, so there is nothing to search for. " +
				"Name a commodity and an intent, or set rare_goods to true for the stations that rare goods come from, and call again."},
		// The domain's rule, in its words, and as early as the tool's own.
		{"a_commodity_with_no_intent", map[string]any{"commodity": "Tritium"},
			`The argument intent has the value "", which is empty, and a value is required. Give it a value and call again.`},
		{"a_commodity_with_no_intent_and_a_blank_system", map[string]any{"commodity": "Tritium", "reference_system": "  "},
			`The argument intent has the value "", which is empty, and a value is required. Give it a value and call again.`},
		{"refuses_intent_sell", map[string]any{"rare_goods": true, "intent": "sell"}, refusal("intent sell")},
		{"refuses_min_price_cr", map[string]any{"rare_goods": true, "min_price_cr": 5}, refusal("min_price_cr")},
		{"refuses_sort_by_price", map[string]any{"rare_goods": true, "sort_by": "price"}, refusal("sort_by price")},
		{"refuses_sort_by_quantity", map[string]any{"rare_goods": true, "sort_by": "quantity", "sort_direction": "descending"}, refusal("sort_by quantity")},
		{"names_every_argument_refused", map[string]any{
			"rare_goods": true, "sort_by": "price", "min_price_cr": 5, "intent": "sell", "commodity": "Example Brandy", "min_quantity": 5, "max_price_cr": 5,
		}, refusal("intent sell, min_price_cr, sort_by price")},
	} {
		t.Run(c.name, func(t *testing.T) {
			fake, player := answering(playerHome), atHome()
			cs, logs := connectWithPlayer(t, fake, fixedNow, player.system)
			res := callTool(t, cs, findCommodityMarkets, c.args)
			if got := errorResultText(t, res); got != c.want {
				t.Errorf("refusal = %q\nwant      %q", got, c.want)
			}
			if starts := fake.startsOf(); len(starts) != 0 {
				t.Errorf("the searcher was asked %v, want nothing", starts)
			}
			if n := player.callCount(); n != 0 {
				t.Errorf("the player's system was asked for %d times, want never", n)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
				t.Errorf("log lines = %v, want one at info level", recs)
			}
		})
	}

	t.Run("empty_page", func(t *testing.T) {
		p := search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}
		cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
		text, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(map[string]any{"max_distance_ly": 20})))
		if !strings.Contains(text, `"stations":[]`) {
			t.Errorf("result text has no empty stations list:\n%s", text)
		}
		if got["rare_goods"] != true || got["intent"] != "buy" {
			t.Errorf("rare_goods, intent = %v, %v; want true, buy", got["rare_goods"], got["intent"])
		}
		if _, ok := got["commodity"]; ok {
			t.Errorf("commodity = %v, want it absent", got["commodity"])
		}
		hint, _ := got["hint"].(string)
		for _, w := range []string{"No station matched", "Sol", "max_distance_ly", "max_age_days",
			"include_fleet_carriers", "include_settlements"} {
			if !strings.Contains(hint, w) {
				t.Errorf("hint %q does not mention %q", hint, w)
			}
		}
		for _, w := range []string{"commodity", "min_quantity", "max_price_cr", "services", "large_pad_only", "location", "max_arrival_ls"} {
			if strings.Contains(hint, w) {
				t.Errorf("hint %q mentions %q, which the search did not use", hint, w)
			}
		}
	})

	t.Run("a_named_good_is_marked", func(t *testing.T) {
		// The page of a search for one rare good, as search.Service leaves
		// it: the good's exact name, and rows with that good alone.
		named := func() search.StationPage {
			p := rareGoodsPage()
			p.RareGood = &search.RareGoodFilter{Commodity: "Example Tea"}
			p.Stations, p.Total = p.Stations[1:], 1
			return p
		}
		cs, _ := connect(t, &fakeSearcher{page: named()}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(map[string]any{"commodity": "example tea"})))
		if got["commodity"] != "Example Tea" || got["rare_goods"] != true || got["intent"] != "buy" {
			t.Errorf("commodity, rare_goods, intent = %v, %v, %v; want the source's name, true, buy", got["commodity"], got["rare_goods"], got["intent"])
		}
		rows, _ := got["stations"].([]any)
		if len(rows) != 1 {
			t.Fatalf("answer has %d rows, want 1", len(rows))
		}
		row, _ := rows[0].(map[string]any)
		if row["rare_good"] != true || row["home_station"] != true {
			t.Errorf("rare_good, home_station = %v, %v; want both true", row["rare_good"], row["home_station"])
		}
		if want := []any{map[string]any{"commodity": "Example Tea", "price_cr": 1200.0, "supply": 0.0}}; !reflect.DeepEqual(row["home_rare_goods"], want) {
			t.Errorf("home_rare_goods = %v, want %v", row["home_rare_goods"], want)
		}
		for _, key := range []string{"price_cr", "quantity"} {
			if v, ok := row[key]; ok {
				t.Errorf("a row of a rare goods search has %s = %v", key, v)
			}
		}

		// A search narrowed by the supply or the price alone, or by a blank
		// name, names no good, so it marks none.
		for _, extra := range []map[string]any{{"min_quantity": 5}, {"max_price_cr": 5000}, {"commodity": "  "}} {
			p := rareGoodsPage()
			p.RareGood = &search.RareGoodFilter{MinQuantity: 5}
			cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(extra)))
			if v, ok := got["commodity"]; ok {
				t.Errorf("with %v commodity = %v, want it absent", extra, v)
			}
			for i, r := range got["stations"].([]any) {
				for _, key := range []string{"rare_good", "home_station"} {
					if v, ok := r.(map[string]any)[key]; ok {
						t.Errorf("with %v row %d has %s = %v, want it absent", extra, i, key, v)
					}
				}
			}
		}

		// An answer with no row still gives the good's exact name.
		p := named()
		p.Stations, p.Total = nil, 0
		cs, _ = connect(t, &fakeSearcher{page: p}, fixedNow)
		_, got = mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(map[string]any{"commodity": "example tea"})))
		if got["commodity"] != "Example Tea" {
			t.Errorf("an empty answer's commodity = %v, want Example Tea", got["commodity"])
		}

		// A page that does not name the good cannot come from
		// search.Service.
		for name, good := range map[string]*search.RareGoodFilter{"none": nil, "no_name": {MinQuantity: 5}} {
			p := named()
			p.RareGood = good
			cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
			res := callTool(t, cs, findCommodityMarkets, rareGoodsArgs(map[string]any{"commodity": "example tea"}))
			if !res.IsError || mcptest.OnlyText(t, res) != toolkit.GenericFailure {
				t.Errorf("%s: result = %s (error %t), want the generic failure", name, mcptest.OnlyText(t, res), res.IsError)
			}
		}
	})

	// Something matched each of these searches, so the hint does not say why a
	// home station is not found.
	t.Run("no_home_station_hint_when_stations_matched", func(t *testing.T) {
		past := rareGoodsPage()
		past.Stations, past.Page = nil, 7
		leftOut := rareGoodsPage()
		leftOut.Stations, leftOut.CarrierScan = nil, &search.AbsentScan{Scanned: 2, Dropped: 2}
		for _, c := range []struct {
			name string
			page search.StationPage
			args map[string]any
			want string // how the hint starts
		}{
			{"page_past_the_end", past, map[string]any{"page": 7, "limit": 2}, "Page 7 is past the end"},
			{"carriers_left_out", leftOut, map[string]any{"limit": 2, "include_fleet_carriers": true, "carrier_docking_access": []string{"all"}}, "This page looked at 2 stations"},
		} {
			t.Run(c.name, func(t *testing.T) {
				cs, _ := connect(t, &fakeSearcher{page: c.page}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(c.args)))
				hint, _ := got["hint"].(string)
				if !strings.HasPrefix(hint, c.want) || strings.Contains(hint, "home station") {
					t.Errorf("hint = %q, want one that starts %q and does not speak of a home station", hint, c.want)
				}
			})
		}
	})

	t.Run("from_the_players_system", func(t *testing.T) {
		fake, player := &fakeSearcher{page: rareGoodsPage()}, atHome()
		fake.page.Reference = search.System{Name: playerHome}
		cs, _ := connectWithPlayer(t, fake, fixedNow, player.system)
		_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, map[string]any{"rare_goods": true}))
		// The player's system is the one thing read from the journal that
		// the search is given.
		want := normalised(t, search.StationQuery{ReferenceSystem: playerHome, HomeRareGoods: true})
		if q := normalised(t, fake.lastQuery(t)); !reflect.DeepEqual(q, want) {
			t.Errorf("query = %+v, want a rare goods search from %q and nothing else", q, playerHome)
		}
		checkFromPlayer(t, findCommodityMarkets, got, fixedNow.Add(-seenAgo), seenAgo)
	})

	// Neither page can come from search.Service. The tool does not guess.
	for _, c := range []struct {
		name string
		page func() search.StationPage
	}{
		{"page_with_market_part", func() search.StationPage {
			p := rareGoodsPage()
			p.Market = &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy}
			return p
		}},
		{"row_without_rare_good", func() search.StationPage { p := rareGoodsPage(); p.Stations[1].RareGoods = nil; return p }},
	} {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{page: c.page()}, fixedNow)
			res := callTool(t, cs, findCommodityMarkets, rareGoodsArgs(nil))
			if !res.IsError || mcptest.OnlyText(t, res) != toolkit.GenericFailure {
				t.Errorf("result = %s (error %t), want the generic failure", mcptest.OnlyText(t, res), res.IsError)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "ERROR" {
				t.Errorf("log lines = %v, want one at error level", recs)
			}
		})
	}
}

// TestFindCommodityMarketsMarksARareGood checks that a row of a named
// commodity has rare_good and home_station exactly when the source marks
// its offer so, and that a row of an ordinary commodity has neither key, and
// keeps a price or a quantity of 0.
func TestFindCommodityMarketsMarksARareGood(t *testing.T) {
	for _, c := range []struct {
		name       string
		offer      search.MarketOffer
		rare, home bool
		price, qty float64
	}{
		{"rare_and_home", search.MarketOffer{Commodity: "Example Brandy", BuyPrice: 3500, Supply: 24, Demand: 1, Rare: true, HomeStation: true}, true, true, 3500, 24},
		{"rare_only", search.MarketOffer{Commodity: "Example Brandy", BuyPrice: 0, Supply: 0, Demand: 0, Rare: true}, true, false, 0, 0},
		{"ordinary", search.MarketOffer{Commodity: "Tritium", BuyPrice: 50000, Supply: 2000, Demand: 1}, false, false, 50000, 2000},
		{"a_price_of_zero_stays", search.MarketOffer{Commodity: "Tritium", BuyPrice: 0, Supply: 0, Demand: 1}, false, false, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := marketPage()
			p.Stations[0].Market = &c.offer
			p.Market.Commodity = c.offer.Commodity
			cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, marketArgs(map[string]any{"commodity": c.offer.Commodity})))
			rows, _ := got["stations"].([]any)
			if len(rows) != 1 {
				t.Fatalf("answer has %d rows, want 1", len(rows))
			}
			row, _ := rows[0].(map[string]any)
			for key, want := range map[string]bool{"rare_good": c.rare, "home_station": c.home} {
				v, ok := row[key]
				switch {
				case want && v != true:
					t.Errorf("%s = %v, want true", key, v)
				case !want && ok:
					t.Errorf("%s = %v, want it absent", key, v)
				}
			}
			if row["price_cr"] != c.price || row["quantity"] != c.qty {
				t.Errorf("price_cr, quantity = %v, %v; want %v, %v", row["price_cr"], row["quantity"], c.price, c.qty)
			}
			for _, key := range []string{"home_rare_goods", "home_rare_goods_omitted"} {
				if v, ok := row[key]; ok {
					t.Errorf("a row of a named commodity has %s = %v", key, v)
				}
			}
			if v, ok := got["rare_goods"]; ok {
				t.Errorf("the answer of a named commodity has rare_goods = %v", v)
			}
		})
	}
}

// TestRareGoodsTexts checks the texts the model reads about rare goods: the
// sentences of rareGoodsSentences, word for word, in their place in the
// description; that the two default ages they give are package search's;
// and the texts of the arguments and of the answer, word for word, the most
// rare goods a row lists held to search.MaxRareGoods. No text gives a figure
// for an allocation or names a list of rare goods the server holds.
func TestRareGoodsTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: marketPage()}, fixedNow)
	tool := listedToolNamed(t, cs, findCommodityMarkets)
	d := tool.Description
	const sentences = "A row of a named commodity has rare_good true when Spansh marks the commodity as a rare good, " +
		"and home_station true when Spansh marks the station as the one that rare good comes from. " +
		"With rare_goods true, the search is instead for the stations that rare goods come from, nearest first by default: " +
		"each row lists in home_rare_goods the rare goods that come from the station and meet the search, each with the price and the supply Spansh last had for it, either of which can be 0. " +
		"commodity, min_quantity and max_price_cr then narrow the goods; intent sell, min_price_cr, sort_by price and sort_by quantity are refused. " +
		"Left out, max_age_days is 3, and 30 with rare_goods. " +
		"Spansh holds no allocation limit: for a rare good it has the supply, demand and prices it has for any commodity and nothing more, " +
		"and what the supply of a rare good means is not known. " +
		"Frontier has said that each commander has a personal allocation of a rare good; nothing this server reads gives it. " +
		"To sell a rare good, name it with intent sell. " +
		"On 2026-12-11 such a search, with fleet carriers and settlements left out, found no station for any of the four rare goods tried, " +
		"because no station of the other types listed a demand of 2 or more for them; that is what Spansh held that day, not a rule of the game."

	t.Run("description", func(t *testing.T) {
		before := sentenceStarting(t, d, "The commodity is matched against")
		after := sentenceStarting(t, d, "Market data older than")
		if !strings.Contains(d, before+" "+sentences+" "+after) {
			t.Errorf("the description does not hold the rare goods sentences, word for word, between %q and %q: %q", before, after, d)
		}
		if strings.Count(d, "rare good") != strings.Count(sentences, "rare good") {
			t.Errorf("the description speaks of rare goods outside the rare goods sentences: %q", d)
		}
	})

	t.Run("default_ages_are_searchs", func(t *testing.T) {
		want := fmt.Sprintf("Left out, max_age_days is %d, and %d with rare_goods.",
			search.DefaultMarketMaxAgeDays, search.DefaultRareGoodsMaxAgeDays)
		if !strings.Contains(sentences, want) || !strings.Contains(d, want) {
			t.Errorf("the description does not give the default ages of package search: want %q", want)
		}
		text, _ := propertyDescription(t, tool, "max_age_days")
		if want := fmt.Sprintf("Left out, it is %d, and %d with rare_goods.",
			search.DefaultMarketMaxAgeDays, search.DefaultRareGoodsMaxAgeDays); !strings.HasSuffix(text, want) {
			t.Errorf("max_age_days text %q does not end with %q", text, want)
		}
	})

	t.Run("argument_texts", func(t *testing.T) {
		texts := propertyTexts(t, tool)
		for prop, want := range map[string]string{
			"commodity":    "The commodity's name, for example Tritium. It is matched against Spansh's names, ignoring case, spaces and punctuation. With rare_goods it may be left out; given, it names the one rare good to find the station of.",
			"intent":       "buy: the player wants to buy the commodity, so find stations that sell it. sell: the player wants to sell it, so find stations that buy it. Required unless rare_goods is true; it is then left out or buy.",
			"min_quantity": "Least stock when buying, or least demand when selling, in units. The default depends on intent, as the tool description says. With rare_goods it is the least supply Spansh last had for the rare good, with no default.",
			"max_age_days": "How old the market data may be, in days. Older data is never shown. Left out, it is 3, and 30 with rare_goods.",
			"rare_goods":   "True: find the stations that rare goods come from, nearest first by default, each row with the rare goods that come from it and meet commodity, min_quantity and max_price_cr, when given. Spansh marks which goods are rare and where each comes from; the server holds no list of them. A station is found only while the market data Spansh has for it lists the good, so a rare good's home station can be missing from an answer.",
		} {
			if texts[prop] != want {
				t.Errorf("the text of %s is %q\nwant %q", prop, texts[prop], want)
			}
		}
	})

	t.Run("answer_texts", func(t *testing.T) {
		texts := schemaTexts(t, tool.OutputSchema)
		for prop, want := range map[string]string{
			"commodity":                          "Spansh's exact name for the commodity the search matched. Absent for a rare goods search that names none.",
			"intent":                             "buy or sell, as asked; buy for a rare goods search.",
			"rare_goods":                         "True when the search was for the stations that rare goods come from. Absent otherwise.",
			"stations.price_cr":                  "Credits per unit: what the player pays when buying, or is paid when selling. Absent for a rare goods search, where each good of home_rare_goods has its own.",
			"stations.quantity":                  "Units the station has to sell when buying, or will buy when selling. Absent for a rare goods search.",
			"stations.rare_good":                 "True when Spansh marks the commodity as a rare good. Absent otherwise.",
			"stations.home_station":              "True when Spansh marks this station as the one the rare good comes from. Absent otherwise.",
			"stations.home_rare_goods":           fmt.Sprintf("The rare goods that come from this station, as Spansh marks them, and meet the search, in Spansh's order: at most %d. Present only for a rare goods search.", search.MaxRareGoods),
			"stations.home_rare_goods.commodity": "Spansh's name for the rare good.",
			"stations.home_rare_goods.price_cr":  "Credits per unit the player pays, as Spansh last had it. It can be 0.",
			"stations.home_rare_goods.supply": "The supply Spansh last had for the good at this station, which can be 0. Spansh holds no allocation limit, " +
				"and whether this figure is the station's stock, the most one commander may buy or something else is not known.",
			"stations.home_rare_goods_omitted": "How many more rare goods that come from this station meet the search than home_rare_goods lists. Present only then.",
		} {
			if texts[prop] != want {
				t.Errorf("the text of %s is %q\nwant %q", prop, texts[prop], want)
			}
		}
		// No figure for an allocation is given anywhere: no property is
		// named for one.
		for prop := range texts {
			if strings.Contains(prop, "allocation") || strings.Contains(prop, "limit") && strings.HasPrefix(prop, "stations.") {
				t.Errorf("the answer has the property %q", prop)
			}
		}
	})
}

// testMarketRareGoodsLargestAnswerFitsBudget is TestLargestAnswerFitsBudget
// for a rare goods search of find_commodity_markets.
func testMarketRareGoodsLargestAnswerFitsBudget(t *testing.T) {
	text, _ := largestRareGoodsAnswer(t)
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// largestRareGoodsAnswer returns the text and the decoded answer of the
// largest answer a rare goods search can give: a full page, each row with the
// most rare goods a row lists and a count of the ones left out and a fleet
// carrier of the widest docking access, the three covered filters in the call
// with a note of each at its bound, and carrier_docking_access in the call
// with the page's counts.
func largestRareGoodsAnswer(t *testing.T) (string, map[string]any) {
	t.Helper()
	long := strings.Repeat("W", 60)
	p := search.StationPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
		Unmapped: stationNotesAtTheBound(), CarrierScan: fullScan(), MaxAgeDays: search.DefaultRareGoodsMaxAgeDays,
	}
	goods := make([]search.MarketOffer, search.MaxRareGoods)
	for i := range goods {
		goods[i] = search.MarketOffer{Commodity: long, BuyPrice: 999999999, Supply: 999999999, Rare: true, HomeStation: true}
	}
	for i := range search.MaxLimit {
		p.Stations = append(p.Stations, atItsWidest(search.Station{
			Name: long, Type: long, Class: search.ClassFleetCarrier, SystemName: long,
			DistanceLY: 12345.67 + float64(i), ArrivalLS: 9999999, Planetary: true, LargestPad: search.PadUnknown,
			CarrierDockingAccess: widestDockingAccess(),
			Services:             search.AllStationServices(), UpdatedAt: fixedNow.Add(-99999 * time.Hour),
			MarketUpdatedAt: fixedNow.Add(-99999 * time.Hour),
			RareGoods:       goods, RareGoodsOmitted: 999999,
		}))
	}
	cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
	text, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, withEveryRowProperty(map[string]any{
		"reference_system": long, "rare_goods": true, "limit": search.MaxLimit, "include_fleet_carriers": true,
		"carrier_docking_access": []string{string(widestDockingAccess())},
	})))
	rows, _ := got["stations"].([]any)
	if len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	rowsAreAtTheirWidest(t, rows)
	if got["max_age_days"] != float64(search.DefaultRareGoodsMaxAgeDays) {
		t.Fatalf("max_age_days = %v, want the age the search took", got["max_age_days"])
	}
	return text, got
}
