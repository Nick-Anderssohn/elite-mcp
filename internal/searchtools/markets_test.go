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
			if q.Sort != search.SortPrice {
				t.Errorf("Sort = %q, want %q", q.Sort, search.SortPrice)
			}
		}},
		{"sort_by_distance", map[string]any{"sort_by": "distance"}, func(t *testing.T, q search.StationQuery) {
			if q.Sort != search.SortDistance {
				t.Errorf("Sort = %q, want %q", q.Sort, search.SortDistance)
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
			// A source clock ahead of ours: the market is 0 hours old.
			UpdatedAt: fixedNow, MarketUpdatedAt: fixedNow.Add(10 * time.Minute),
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
			row("Test Settlement", "Barnard's Star", "Surface Settlement", "settlement", 5.96, 30, "unknown", true, 48000, 12, "3311-03-14T12:10:00Z", 0),
		}},
		{"sell", search.SideSell, "TRITIUM", []any{
			row("Abraham Lincoln", "Sol", "Orbis Starport", "station", 0, 497, "large", false, 46507, 1, "3311-03-12T10:01:00Z", 49),
			row("Test Settlement", "Barnard's Star", "Surface Settlement", "settlement", 5.96, 30, "unknown", true, 52000, 3400, "3311-03-14T12:10:00Z", 0),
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

	// reference_system is optional: left out, the search starts from the
	// player's system.
	if !reflect.DeepEqual(schema.Required, []string{"commodity", "intent"}) {
		t.Errorf("required = %v, want [commodity intent]", schema.Required)
	}
	intent := props["intent"]
	if !reflect.DeepEqual(intent.Enum, anyStrings(search.AllTradeSides())) {
		t.Errorf("intent enum = %v, want %v", intent.Enum, search.AllTradeSides())
	}

	// The defaults are what Normalize applies to a query with a market part.
	n, err := search.StationQuery{
		ReferenceSystem: "Sol",
		Market:          &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy},
	}.Normalize()
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	sortBy := props["sort_by"]
	if !reflect.DeepEqual(sortBy.Enum, anyStrings(search.AllStationSorts())) {
		t.Errorf("sort_by enum = %v, want %v", sortBy.Enum, search.AllStationSorts())
	}
	if sortBy.Default != string(n.Sort) {
		t.Errorf("sort_by default = %v, want %q, the sort Normalize applies", sortBy.Default, n.Sort)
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
	if age.Default != float64(n.MaxAgeDays) || n.MaxAgeDays != search.DefaultMarketMaxAgeDays {
		t.Errorf("max_age_days default = %v, want %d", age.Default, search.DefaultMarketMaxAgeDays)
	}
	for name, want := range map[string]any{"commodity": "string", "intent": "string", "min_quantity": "integer", "max_age_days": "integer"} {
		if props[name].Type != want {
			t.Errorf("%s type = %v, want %v", name, props[name].Type, want)
		}
	}

	// The shared properties are built by the same code as find_stations'
	// own, so their schemas are the same.
	stations := viewOf(t, listedToolNamed(t, cs, findStations).InputSchema).Properties
	shared := []string{"reference_system", "max_distance_ly", "reference_system_only", "large_pad_only", "max_arrival_ls",
		"location", "include_fleet_carriers", "include_settlements", "limit", "page"}
	for _, name := range shared {
		if !reflect.DeepEqual(props[name], stations[name]) {
			t.Errorf("%s = %+v; find_stations has %+v", name, props[name], stations[name])
		}
	}

	// A market search uses every StationQuery field but the services and the
	// station name, which find_stations asks about.
	wantProps := append(shared, "commodity", "intent", "min_quantity", "max_age_days", "sort_by")
	if len(props) != len(wantProps) {
		t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
	}
	for _, name := range wantProps {
		if _, ok := props[name]; !ok {
			t.Errorf("input has no property %q", name)
		}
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
	// The longest names in the game are under 40 characters; these are
	// longer, so the bound holds with room to spare.
	long := strings.Repeat("W", 60)
	p := search.StationPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
		Market: &search.MarketFilter{Commodity: long, Side: search.SideSell, MinQuantity: 999999999},
	}
	for i := range search.MaxLimit {
		p.Stations = append(p.Stations, search.Station{
			Name: long, Type: long, Class: search.ClassFleetCarrier, SystemName: long,
			DistanceLY: 12345.67 + float64(i), ArrivalLS: 9999999, Planetary: true, LargestPad: search.PadUnknown,
			Services: search.AllStationServices(), UpdatedAt: fixedNow.Add(-99999 * time.Hour),
			MarketUpdatedAt: fixedNow.Add(-99999 * time.Hour),
			Market:          &search.MarketOffer{Commodity: long, BuyPrice: 999999999, SellPrice: 999999999, Supply: 999999999, Demand: 999999999},
		})
	}
	cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
	text, got := mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, map[string]any{
		"reference_system": long, "commodity": long, "intent": "sell", "limit": search.MaxLimit, "include_fleet_carriers": true,
	}))
	if rows, _ := got["stations"].([]any); len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}
