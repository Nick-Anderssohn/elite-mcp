package statetools_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
)

// tradeLog is the tool's name, as a client calls it.
const tradeLog = "trade_log"

// The made-up times of a view of the trades: the trades count from
// tradesFrom, and tradeAt1 is the oldest trade, tradeAt5 the newest.
var (
	tradesFrom = fixedNow.Add(-30 * time.Hour)
	tradeAt1   = fixedNow.Add(-6 * time.Hour)
	tradeAt2   = fixedNow.Add(-5 * time.Hour)
	tradeAt3   = fixedNow.Add(-4 * time.Hour)
	tradeAt4   = fixedNow.Add(-3 * time.Hour)
	tradeAt5   = fixedNow.Add(-2 * time.Hour)
)

// The made-up markets of the trades.
const (
	market1 commander.MarketID = 3700000001
	market3 commander.MarketID = 3700000003
	market4 commander.MarketID = 3700000004
	market5 commander.MarketID = 3700000005
)

// tradePlace is where a trade was made, as commander gives it: a station and
// its government, both empty when not known, and a system and its security.
type tradePlace struct {
	station, government, system, security string
	market                                commander.MarketID
}

// The places of the trades, with well-known public names and made-up
// governments.
var (
	placeSol     = tradePlace{"Abraham Lincoln", "Democracy", "Sol", "High Security", market1}
	placeJameson = tradePlace{"Jameson Memorial", "Criminal", "Shinrarta Dezhra", "Medium Criminal", market3}
	placeHutton  = tradePlace{"Hutton Orbital", "Corporate", "Alpha Centauri", "Medium Security", market4}
	// placeNoStation is a trade at a market that is not the station held:
	// commander gives its system and security alone.
	placeNoStation = tradePlace{"", "", "Alpha Centauri", "Medium Security", market5}
)

// at sets a trade's place, each part given only when not empty.
func (p tradePlace) at(t commander.MarketTrade) commander.MarketTrade {
	opt := func(s string) commander.Opt[string] {
		if s == "" {
			return commander.Opt[string]{}
		}
		return commander.Some(s)
	}
	t.Station, t.StationGovernment, t.System, t.SystemSecurity = opt(p.station), opt(p.government), opt(p.system), opt(p.security)
	t.MarketID = commander.Some(p.market)
	return t
}

// buy is a purchase as commander gives it.
func buy(at time.Time, code, name string, count, price int64, p tradePlace) commander.MarketTrade {
	return p.at(commander.MarketTrade{At: at, Kind: commander.TradeBuy, Code: code, Name: name, Count: count, Price: price, Total: count * price})
}

// sell is a sale as commander gives it, with the average price paid.
func sell(at time.Time, code, name string, count, price, avg int64, p tradePlace) commander.MarketTrade {
	return p.at(commander.MarketTrade{At: at, Kind: commander.TradeSell, Code: code, Name: name, Count: count, Price: price, Total: count * price, AvgPricePaid: avg})
}

// theTrades are five made-up trades, newest first, as commander gives them:
// a sale of gold at a market that is not the station held; a sale of
// narcotics at a black market, illegal; a purchase of narcotics; a sale of
// stolen personal weapons the player did not buy; and a purchase of gold.
func theTrades() []commander.MarketTrade {
	narcotics := sell(tradeAt4, "basicnarcotics", "Narcotics", 4, 4500, 2000, placeHutton)
	narcotics.BlackMarket, narcotics.Illegal = true, true
	weapons := sell(tradeAt2, "personalweapons", "Personal Weapons", 3, 4000, 0, placeJameson)
	weapons.Stolen = true
	return []commander.MarketTrade{
		sell(tradeAt5, "gold", "Gold", 2, 9500, 9000, placeNoStation),
		narcotics,
		buy(tradeAt3, "basicnarcotics", "Narcotics", 8, 2000, placeJameson),
		weapons,
		buy(tradeAt1, "gold", "Gold", 10, 9000, placeSol),
	}
}

// tradesView is a view of the trades given, counting from the oldest
// journal.
func tradesView(trades ...commander.MarketTrade) commander.TradesView {
	return commander.TradesView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 400, FilesWalked: 8}},
		MarketTrades: commander.MarketTrades{
			Known: commander.KnownYes, Trades: trades,
			CountsFrom: tradesFrom, CountsFromReason: commander.CrimesCountFromOldestJournal,
		},
	}
}

// tradeAnswer is the answer of trade_log to args, given v.
func tradeAnswer(t *testing.T, v commander.TradesView, args map[string]any) (string, map[string]any) {
	t.Helper()
	return answerTo(t, &fakeTracker{trades: v}, tradeLog, args)
}

// wantTradeRows are the rows of theTrades, as the answer gives them.
func wantTradeRows() []any {
	return decodeList(`[
		{"traded_at": "` + timestamp(tradeAt5) + `", "kind": "sell", "commodity": "Gold", "commodity_code": "gold",
		 "count": 2, "price_cr": 9500, "total_cr": 19000, "avg_price_paid_cr": 9000, "profit_cr": 1000,
		 "system": "Alpha Centauri", "system_security": "Medium Security"},
		{"traded_at": "` + timestamp(tradeAt4) + `", "kind": "sell", "commodity": "Narcotics", "commodity_code": "basicnarcotics",
		 "count": 4, "price_cr": 4500, "total_cr": 18000, "avg_price_paid_cr": 2000, "profit_cr": 10000,
		 "black_market": true, "illegal": true,
		 "station": "Hutton Orbital", "station_government": "Corporate", "system": "Alpha Centauri", "system_security": "Medium Security"},
		{"traded_at": "` + timestamp(tradeAt3) + `", "kind": "buy", "commodity": "Narcotics", "commodity_code": "basicnarcotics",
		 "count": 8, "price_cr": 2000, "total_cr": 16000,
		 "station": "Jameson Memorial", "station_government": "Criminal", "system": "Shinrarta Dezhra", "system_security": "Medium Criminal"},
		{"traded_at": "` + timestamp(tradeAt2) + `", "kind": "sell", "commodity": "Personal Weapons", "commodity_code": "personalweapons",
		 "count": 3, "price_cr": 4000, "total_cr": 12000, "avg_price_paid_cr": 0, "not_bought": true, "stolen": true,
		 "station": "Jameson Memorial", "station_government": "Criminal", "system": "Shinrarta Dezhra", "system_security": "Medium Criminal"},
		{"traded_at": "` + timestamp(tradeAt1) + `", "kind": "buy", "commodity": "Gold", "commodity_code": "gold",
		 "count": 10, "price_cr": 9000, "total_cr": 90000,
		 "station": "Abraham Lincoln", "station_government": "Democracy", "system": "Sol", "system_security": "High Security"}
	]`)
}

// decodeList decodes a JSON list as an answer's list decodes.
func decodeList(s string) []any {
	var out []any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		panic(err)
	}
	return out
}

func TestTradeLogBuildsOutput(t *testing.T) {
	t.Run("every_trade", func(t *testing.T) {
		cs, logs := connect(t, &fakeTracker{trades: tradesView(theTrades()...)})
		_, got := mcptest.Answer(t, callTool(t, cs, tradeLog, map[string]any{}))
		if !reflect.DeepEqual(got["trades"], wantTradeRows()) {
			t.Errorf("trades = %v\nwant     %v", got["trades"], wantTradeRows())
		}
		for k, want := range map[string]any{
			"counts_from": timestamp(tradesFrom), "counts_from_reason": "oldest_journal", "total": 5.0, "page": 0.0,
		} {
			if got[k] != want {
				t.Errorf("%s = %v, want %v", k, got[k], want)
			}
		}
		requireAbsent(t, got, "next_page", "commodities_left_out", "smuggling_prices_left_out")
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
		// The call's log line holds counts, and no value of the answer.
		recs := logs.ToolCalls(t)
		if len(recs) != 1 {
			t.Fatalf("got %d tool call log lines, want 1", len(recs))
		}
		line := fmt.Sprint(recs[0])
		for _, value := range []string{"Hutton Orbital", "Alpha Centauri", "Narcotics", "basicnarcotics", "Corporate", "Medium Security", "3700000004"} {
			if strings.Contains(line, value) {
				t.Errorf("the log line holds %q, a value of the answer: %s", value, line)
			}
		}
	})

	t.Run("a_purchase", func(t *testing.T) {
		_, got := tradeAnswer(t, tradesView(theTrades()[4]), map[string]any{})
		rows := rowsOf(t, got, "trades")
		want := wantTradeRows()[4]
		if !reflect.DeepEqual(any(rows[0]), want) {
			t.Errorf("the purchase = %v\nwant %v", rows[0], want)
		}
		for _, absent := range []string{"avg_price_paid_cr", "profit_cr", "not_bought", "black_market", "stolen", "illegal"} {
			if _, ok := rows[0][absent]; ok {
				t.Errorf("a purchase has %s: %v", absent, rows[0])
			}
		}
	})

	t.Run("a_sale_of_goods_bought", func(t *testing.T) {
		_, got := tradeAnswer(t, tradesView(theTrades()[0]), map[string]any{})
		r := rowsOf(t, got, "trades")[0]
		if r["avg_price_paid_cr"] != 9000.0 || r["profit_cr"] != 1000.0 {
			t.Errorf("avg_price_paid_cr %v, profit_cr %v; want 9000 and 1000", r["avg_price_paid_cr"], r["profit_cr"])
		}
		if _, ok := r["not_bought"]; ok {
			t.Errorf("a sale of goods bought is marked not_bought: %v", r)
		}
		// A profit of 0 is shown.
		even := sell(tradeAt5, "gold", "Gold", 2, 9000, 9000, placeSol)
		_, got = tradeAnswer(t, tradesView(even), map[string]any{})
		if r := rowsOf(t, got, "trades")[0]; r["profit_cr"] != 0.0 {
			t.Errorf("a sale at the price paid has profit_cr %v, want 0", r["profit_cr"])
		}
	})

	t.Run("a_sale_of_goods_not_bought", func(t *testing.T) {
		weapons := theTrades()[3]
		_, got := tradeAnswer(t, tradesView(weapons), map[string]any{})
		r := rowsOf(t, got, "trades")[0]
		if r["not_bought"] != true || r["avg_price_paid_cr"] != 0.0 {
			t.Errorf("not_bought %v, avg_price_paid_cr %v; want true and 0", r["not_bought"], r["avg_price_paid_cr"])
		}
		if _, ok := r["profit_cr"]; ok {
			t.Errorf("a sale of goods not bought has profit_cr: %v", r)
		}
		totals := got["totals"].(map[string]any)
		for k, want := range map[string]float64{"sales": 1, "sold_t": 0, "revenue_cr": 0, "profit_cr": 0, "sold_not_bought_t": 3, "revenue_not_bought_cr": 12000} {
			if totals[k] != want {
				t.Errorf("totals.%s = %v, want %v: a sale of goods not bought is counted apart, never as profit", k, totals[k], want)
			}
		}
		// An average price paid below 0 is of goods not bought too.
		weapons.AvgPricePaid = -5
		_, got = tradeAnswer(t, tradesView(weapons), map[string]any{})
		if r := rowsOf(t, got, "trades")[0]; r["not_bought"] != true || r["profit_cr"] != nil || r["avg_price_paid_cr"] != -5.0 {
			t.Errorf("a sale at an average price paid of -5 = %v, want not_bought and no profit_cr", r)
		}
	})

	t.Run("marks", func(t *testing.T) {
		_, got := tradeAnswer(t, tradesView(theTrades()...), map[string]any{})
		rows := rowsOf(t, got, "trades")
		for i, want := range []map[string]any{{}, {"black_market": true, "illegal": true}, {}, {"stolen": true}, {}} {
			marks := map[string]any{}
			for _, k := range []string{"black_market", "stolen", "illegal"} {
				if v, ok := rows[i][k]; ok {
					marks[k] = v
				}
			}
			if !reflect.DeepEqual(marks, want) {
				t.Errorf("trade %d has the marks %v, want %v: a mark is true or absent", i, marks, want)
			}
		}
	})

	t.Run("station_not_known", func(t *testing.T) {
		_, got := tradeAnswer(t, tradesView(theTrades()[0]), map[string]any{})
		r := rowsOf(t, got, "trades")[0]
		requireAbsent(t, r, "station", "station_government")
		if r["system"] != "Alpha Centauri" || r["system_security"] != "Medium Security" {
			t.Errorf("system %v, system_security %v; want both given without the station", r["system"], r["system_security"])
		}
		// Before any place line, nothing of the place is given.
		bare := theTrades()[0]
		bare.System, bare.SystemSecurity = commander.Opt[string]{}, commander.Opt[string]{}
		_, got = tradeAnswer(t, tradesView(bare), map[string]any{})
		requireAbsent(t, rowsOf(t, got, "trades")[0], "station", "station_government", "system", "system_security")
	})

	t.Run("figures_are_commanders", func(t *testing.T) {
		// Figures at the int64 limits, whose sums commander holds at the
		// limits: an answer that added them itself would wrap.
		huge := sell(tradeAt5, "gold", "Gold", math.MaxInt64, 1, 2, placeSol)
		huge.Total = math.MaxInt64
		other := sell(tradeAt4, "gold", "Gold", math.MaxInt64, 1, math.MaxInt64, placeSol)
		other.Total = math.MinInt64
		costly := buy(tradeAt3, "gold", "Gold", math.MaxInt64, 1, placeSol)
		costly.Total = math.MaxInt64
		v := tradesView(huge, other, costly, costly)
		text, _ := tradeAnswer(t, v, map[string]any{})
		got := decodeNumbers(t, text)
		s := commander.SummariseTrades(v.MarketTrades, commander.TradeFilter{})
		want := s.Totals
		totals := got["totals"].(map[string]any)
		for k, w := range map[string]int64{
			"trades": int64(want.Trades), "buys": int64(want.Buys), "sales": int64(want.Sales),
			"bought_t": want.BoughtT, "cost_cr": want.Cost, "sold_t": want.SoldT, "revenue_cr": want.Revenue,
			"profit_cr": want.Profit, "sold_not_bought_t": want.SoldNotBoughtT, "revenue_not_bought_cr": want.RevenueNotBought,
		} {
			if totals[k] != json.Number(fmt.Sprint(w)) {
				t.Errorf("totals.%s = %v, want commander's %d", k, totals[k], w)
			}
		}
		if want.BoughtT != math.MaxInt64 || want.Profit != math.MinInt64 {
			t.Fatalf("bought %d, profit %d: the test no longer reaches commander's limits", want.BoughtT, want.Profit)
		}
		row := got["commodity_totals"].([]any)[0].(map[string]any)
		c := s.Commodities[0]
		if row["profit_cr"] != json.Number(fmt.Sprint(c.Profit)) || row["cost_cr"] != json.Number(fmt.Sprint(c.Cost)) {
			t.Errorf("the commodity's profit_cr %v, cost_cr %v; want commander's %d and %d", row["profit_cr"], row["cost_cr"], c.Profit, c.Cost)
		}
		for i, r := range got["trades"].([]any) {
			p := v.MarketTrades.Trades[i].Profit()
			if gotP, ok := r.(map[string]any)["profit_cr"]; ok != p.Given || (ok && gotP != json.Number(fmt.Sprint(p.Value))) {
				t.Errorf("trade %d has profit_cr %v, want commander's %v", i, gotP, p)
			}
		}
	})

	t.Run("filtered", func(t *testing.T) {
		v := tradesView(theTrades()...)
		for _, c := range []struct {
			args  map[string]any
			codes []any
		}{
			{map[string]any{"commodity": "Narcotics"}, []any{"basicnarcotics", "basicnarcotics"}},
			{map[string]any{"commodity": "PERSONAL-weapons"}, []any{"personalweapons"}},
			{map[string]any{"commodity": "  "}, []any{"gold", "basicnarcotics", "basicnarcotics", "personalweapons", "gold"}},
			{map[string]any{"only": "smuggled"}, []any{"basicnarcotics", "personalweapons"}},
			{map[string]any{"only": "black_market"}, []any{"basicnarcotics"}},
			{map[string]any{"only": "stolen"}, []any{"personalweapons"}},
			{map[string]any{"only": "illegal"}, []any{"basicnarcotics"}},
			{map[string]any{"only": "smuggled", "commodity": "gold"}, nil},
			{map[string]any{"commodity": "Made Up Goods"}, nil},
		} {
			_, got := tradeAnswer(t, v, c.args)
			if codes := fieldsOf(rowsOf(t, got, "trades"), "commodity_code"); len(codes)+len(c.codes) > 0 && !reflect.DeepEqual(codes, c.codes) {
				t.Errorf("%v keeps %v, want %v", c.args, codes, c.codes)
			}
			if got["total"] != float64(len(c.codes)) || got["totals"].(map[string]any)["trades"] != float64(len(c.codes)) {
				t.Errorf("%v: total %v, totals %v; want %d", c.args, got["total"], got["totals"], len(c.codes))
			}
		}
		// The sections are of the trades kept.
		_, got := tradeAnswer(t, v, map[string]any{"commodity": "gold"})
		if codes := fieldsOf(rowsOf(t, got, "commodity_totals"), "commodity_code"); !reflect.DeepEqual(codes, []any{"gold"}) {
			t.Errorf("commodity_totals of gold = %v, want gold alone", codes)
		}
		if rows := rowsOf(t, got, "latest_smuggling_prices"); len(rows) != 0 {
			t.Errorf("latest_smuggling_prices of gold = %v, want none", rows)
		}
	})

	t.Run("paged", func(t *testing.T) {
		v := tradesView(theTrades()...)
		_, got := tradeAnswer(t, v, map[string]any{"limit": 2})
		if codes := fieldsOf(rowsOf(t, got, "trades"), "kind"); !reflect.DeepEqual(codes, []any{"sell", "sell"}) {
			t.Errorf("page 0 = %v, want the two newest trades", codes)
		}
		if got["page"] != 0.0 || got["next_page"] != 1.0 || got["total"] != 5.0 {
			t.Errorf("page %v, next_page %v, total %v; want 0, 1 and 5", got["page"], got["next_page"], got["total"])
		}
		if got["totals"].(map[string]any)["trades"] != 5.0 || len(rowsOf(t, got, "commodity_totals")) != 3 {
			t.Errorf("totals %v and commodity_totals %v are of the page, want of every trade kept", got["totals"], got["commodity_totals"])
		}
		_, got = tradeAnswer(t, v, map[string]any{"limit": 2, "page": 2})
		if rows := rowsOf(t, got, "trades"); len(rows) != 1 || rows[0]["traded_at"] != timestamp(tradeAt1) {
			t.Errorf("page 2 = %v, want the oldest trade alone", rows)
		}
		requireAbsent(t, got, "next_page")
		_, got = tradeAnswer(t, v, map[string]any{"limit": 2, "page": 9})
		if rows := rowsOf(t, got, "trades"); len(rows) != 0 || got["total"] != 5.0 || got["page"] != 9.0 {
			t.Errorf("a page past the last = %v, total %v, page %v; want none, 5 and 9", rows, got["total"], got["page"])
		}
		// With no limit, a page is commander's default.
		var many []commander.MarketTrade
		for i := range commander.DefaultTradeRows + 1 {
			many = append(many, buy(tradeAt5.Add(-time.Duration(i)*time.Minute), "gold", "Gold", 1, 1, placeSol))
		}
		_, got = tradeAnswer(t, tradesView(many...), map[string]any{})
		if n := len(rowsOf(t, got, "trades")); n != commander.DefaultTradeRows || got["next_page"] != 1.0 {
			t.Errorf("a call with no limit gives %d trades and next_page %v, want %d and 1", n, got["next_page"], commander.DefaultTradeRows)
		}
	})

	t.Run("totals", func(t *testing.T) {
		_, got := tradeAnswer(t, tradesView(theTrades()...), map[string]any{})
		want := decode(t, `{"trades": 5, "buys": 2, "sales": 3, "bought_t": 18, "cost_cr": 106000, "sold_t": 6, "revenue_cr": 37000,
			"profit_cr": 11000, "sold_not_bought_t": 3, "revenue_not_bought_cr": 12000}`)
		if !reflect.DeepEqual(got["totals"], any(want)) {
			t.Errorf("totals = %v\nwant     %v", got["totals"], want)
		}
	})

	t.Run("commodity_totals", func(t *testing.T) {
		_, got := tradeAnswer(t, tradesView(theTrades()...), map[string]any{})
		want := decodeList(`[
			{"commodity": "Gold", "commodity_code": "gold", "last_traded_at": "` + timestamp(tradeAt5) + `",
			 "buys": 1, "sales": 1, "bought_t": 10, "cost_cr": 90000, "sold_t": 2, "revenue_cr": 19000, "profit_cr": 1000, "sold_not_bought_t": 0, "revenue_not_bought_cr": 0},
			{"commodity": "Narcotics", "commodity_code": "basicnarcotics", "last_traded_at": "` + timestamp(tradeAt4) + `",
			 "buys": 1, "sales": 1, "bought_t": 8, "cost_cr": 16000, "sold_t": 4, "revenue_cr": 18000, "profit_cr": 10000, "sold_not_bought_t": 0, "revenue_not_bought_cr": 0},
			{"commodity": "Personal Weapons", "commodity_code": "personalweapons", "last_traded_at": "` + timestamp(tradeAt2) + `",
			 "buys": 0, "sales": 1, "bought_t": 0, "cost_cr": 0, "sold_t": 0, "revenue_cr": 0, "profit_cr": 0, "sold_not_bought_t": 3, "revenue_not_bought_cr": 12000}
		]`)
		if !reflect.DeepEqual(got["commodity_totals"], any(want)) {
			t.Errorf("commodity_totals = %v\nwant     %v", got["commodity_totals"], want)
		}
	})

	t.Run("smuggling_prices", func(t *testing.T) {
		older := theTrades()[1]
		older.At, older.Price = tradeAt1, 3000
		_, got := tradeAnswer(t, tradesView(append(theTrades(), older)...), map[string]any{})
		want := decodeList(`[
			{"commodity": "Narcotics", "commodity_code": "basicnarcotics", "station": "Hutton Orbital", "station_government": "Corporate",
			 "system": "Alpha Centauri", "system_security": "Medium Security", "price_cr": 4500, "sold_at": "` + timestamp(tradeAt4) + `",
			 "black_market": true, "illegal": true, "sales": 2},
			{"commodity": "Personal Weapons", "commodity_code": "personalweapons", "station": "Jameson Memorial", "station_government": "Criminal",
			 "system": "Shinrarta Dezhra", "system_security": "Medium Criminal", "price_cr": 4000, "sold_at": "` + timestamp(tradeAt2) + `",
			 "stolen": true, "sales": 1}
		]`)
		if !reflect.DeepEqual(got["latest_smuggling_prices"], any(want)) {
			t.Errorf("latest_smuggling_prices = %v\nwant     %v", got["latest_smuggling_prices"], want)
		}
		// A row whose sale's station is not known has no station.
		lone := theTrades()[0]
		lone.Stolen = true
		_, got = tradeAnswer(t, tradesView(lone), map[string]any{})
		r := rowsOf(t, got, "latest_smuggling_prices")[0]
		requireAbsent(t, r, "station", "station_government")
		if r["system"] != "Alpha Centauri" {
			t.Errorf("the row's system = %v, want Alpha Centauri", r["system"])
		}
	})

	t.Run("left_out", func(t *testing.T) {
		n := max(commander.MaxTradeCommodities, commander.MaxSmugglingPrices) + 2
		var trades []commander.MarketTrade
		for i := range n {
			s := sell(tradeAt5.Add(-time.Duration(i)*time.Minute), fmt.Sprintf("goods%02d", i), fmt.Sprintf("Goods %02d", i), 1, 100, 50, placeHutton)
			s.MarketID, s.Stolen = commander.Some(commander.MarketID(i+1)), true
			trades = append(trades, s)
		}
		_, got := tradeAnswer(t, tradesView(trades...), map[string]any{})
		if len(rowsOf(t, got, "commodity_totals")) != commander.MaxTradeCommodities || got["commodities_left_out"] != float64(n-commander.MaxTradeCommodities) {
			t.Errorf("%d commodity rows, commodities_left_out %v; want %d and %d",
				len(rowsOf(t, got, "commodity_totals")), got["commodities_left_out"], commander.MaxTradeCommodities, n-commander.MaxTradeCommodities)
		}
		if len(rowsOf(t, got, "latest_smuggling_prices")) != commander.MaxSmugglingPrices || got["smuggling_prices_left_out"] != float64(n-commander.MaxSmugglingPrices) {
			t.Errorf("%d smuggling rows, smuggling_prices_left_out %v; want %d and %d",
				len(rowsOf(t, got, "latest_smuggling_prices")), got["smuggling_prices_left_out"], commander.MaxSmugglingPrices, n-commander.MaxSmugglingPrices)
		}
		// None left out, neither is given.
		_, got = tradeAnswer(t, tradesView(trades[:2]...), map[string]any{})
		requireAbsent(t, got, "commodities_left_out", "smuggling_prices_left_out")
	})

	t.Run("nothing_traded", func(t *testing.T) {
		_, got := tradeAnswer(t, tradesView(), map[string]any{})
		want := decode(t, `{"counts_from": "`+timestamp(tradesFrom)+`", "counts_from_reason": "oldest_journal",
			"trades": [], "total": 0, "page": 0, "commodity_totals": [], "latest_smuggling_prices": [],
			"totals": {"trades": 0, "buys": 0, "sales": 0, "bought_t": 0, "cost_cr": 0, "sold_t": 0, "revenue_cr": 0,
			"profit_cr": 0, "sold_not_bought_t": 0, "revenue_not_bought_cr": 0}}`)
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing: an empty log is known", parts)
		}
		// A look-back cap and no time of the oldest file.
		v := tradesView()
		v.MarketTrades.CountsFrom, v.MarketTrades.CountsFromReason = time.Time{}, commander.CrimesCountFromLookBackLimit
		_, got = tradeAnswer(t, v, map[string]any{})
		requireAbsent(t, got, "counts_from")
		if got["counts_from_reason"] != "look_back_limit" {
			t.Errorf("counts_from_reason = %v, want look_back_limit", got["counts_from_reason"])
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.TradesView{Meta: commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting}, MarketTrades: commander.MarketTrades{Known: k}}
			_, got := tradeAnswer(t, v, map[string]any{"limit": 5, "page": 1, "only": "stolen"})
			want := map[string]any{"trades": []any{}, "commodity_totals": []any{}, "latest_smuggling_prices": []any{}}
			if own := ownProperties(got); !reflect.DeepEqual(own, want) {
				t.Errorf("%v: answer = %v, want the three empty lists alone", k, own)
			}
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"trades"}) {
				t.Errorf("%v: not_known parts = %v, want trades", k, parts)
			}
			e := notKnownEntry(t, got, "trades")
			if e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("%v: not_known entry %v lacks why or how", k, e)
			}
		}
	})
}

// decodeNumbers decodes an answer with every number kept as written, so that
// figures at the int64 limits compare whole.
func decodeNumbers(t *testing.T, text string) map[string]any {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	var got map[string]any
	if err := d.Decode(&got); err != nil {
		t.Fatalf("decode the answer: %v", err)
	}
	return got
}

// The refusal of since, word for word.
const sinceRefusedText = "since is neither a time nor a date. Give a time in RFC 3339, such as 2026-12-01T18:00:00Z, " +
	"or a date, such as 2026-12-01, which is read as its start in UTC; or leave since out for every trade inside the look-back."

func TestTradeLogSince(t *testing.T) {
	t.Run("a_time", func(t *testing.T) {
		v := tradesView(theTrades()...)
		for _, since := range []string{
			timestamp(tradeAt3),
			tradeAt3.In(time.FixedZone("", 2*60*60)).Format(time.RFC3339),
			" " + timestamp(tradeAt3) + " ",
		} {
			_, got := tradeAnswer(t, v, map[string]any{"since": since})
			if times := fieldsOf(rowsOf(t, got, "trades"), "traded_at"); !reflect.DeepEqual(times, []any{timestamp(tradeAt5), timestamp(tradeAt4), timestamp(tradeAt3)}) {
				t.Errorf("since %q keeps %v, want the three trades at or after it", since, times)
			}
			if got["totals"].(map[string]any)["trades"] != 3.0 {
				t.Errorf("since %q: totals %v, want of the three trades kept", since, got["totals"])
			}
		}
		// A time after the newest trade gives an empty answer, not a refusal.
		_, got := tradeAnswer(t, v, map[string]any{"since": timestamp(fixedNow)})
		if rows := rowsOf(t, got, "trades"); len(rows) != 0 || got["total"] != 0.0 {
			t.Errorf("a since after every trade gives %v, total %v; want none", rows, got["total"])
		}
		// Empty or only spaces is no since.
		for _, since := range []string{"", "   "} {
			_, got := tradeAnswer(t, v, map[string]any{"since": since})
			if got["total"] != 5.0 {
				t.Errorf("since %q keeps %v trades, want all 5", since, got["total"])
			}
		}
	})

	t.Run("a_date_is_its_start_in_utc", func(t *testing.T) {
		day := time.Date(3311, time.March, 13, 0, 0, 0, 0, time.UTC)
		v := tradesView(
			buy(day.Add(10*time.Hour), "gold", "Gold", 1, 1, placeSol),
			buy(day, "gold", "Gold", 2, 1, placeSol),
			buy(day.Add(-time.Second), "gold", "Gold", 3, 1, placeSol),
		)
		_, got := tradeAnswer(t, v, map[string]any{"since": "3311-03-13"})
		if counts := fieldsOf(rowsOf(t, got, "trades"), "count"); !reflect.DeepEqual(counts, []any{1.0, 2.0}) {
			t.Errorf("the date keeps the trades of counts %v, want 1 and 2: from its start in UTC", counts)
		}
	})

	t.Run("not_a_time_is_refused", func(t *testing.T) {
		for _, since := range []string{"yesterday", "3311-13-01", "14/03/3311", "3311-03-13T18:00:00", "3311-03-13 18:00:00Z", "1"} {
			text := errorTextOf(t, &fakeTracker{trades: tradesView(theTrades()...)}, tradeLog, map[string]any{"since": since})
			if text != sinceRefusedText {
				t.Errorf("since %q is refused with %q, want %q", since, text, sinceRefusedText)
			}
		}
	})

	t.Run("the_tracker_is_not_asked", func(t *testing.T) {
		fake := &fakeTracker{trades: tradesView(theTrades()...)}
		cs, _ := connect(t, fake)
		refusedUnasked(t, cs, fake, tradeLog, []map[string]any{{"since": "yesterday"}, {"since": "3311-03-13T18:00"}})
		// A since it reads asks the tracker once.
		callTool(t, cs, tradeLog, map[string]any{"since": "3311-03-13"})
		if !reflect.DeepEqual(fake.asked, []string{"trades"}) {
			t.Errorf("the tracker was asked %v, want trades once", fake.asked)
		}
	})
}

// The three constants of trade_log that state a rule, word for word.
var wantTradeLogRuleSentences = map[string]string{
	"notBoughtSentence": "A sale whose avg_price_paid_cr is 0 or less is of goods the player did not buy, such as goods stolen or collected: " +
		"it has no profit_cr, is marked not_bought, and is counted apart, in sold_not_bought_t and revenue_not_bought_cr, never as profit. ",
	"tradeMarksSentences": "The game writes a sale's black market, stolen and illegal marks only when they are true, " +
		"Frontier's journal manual saying they are not always present, so a sale without one is taken as not so marked. " +
		"By Frontier's notes on update 4.5.0.0, criminal factions now take stolen goods on their open commodity market: " +
		"the sales of stolen goods seen in a journal of that update, on 2026-12-12, were marked stolen and not black market. ",
	"governmentWordsSentence": "station_government and system_security are the game's own words, passed on as it displayed them: " +
		"since update 4.5.0.0 it displays the government whose symbol is $government_Anarchy; as Criminal, where it wrote Anarchy before, " +
		"and the security it displayed as Anarchy as Un-policed, so one government or security can show either word by the build that wrote the line. ",
}

// TestTradeLogTexts checks each statement trade_log's description must make,
// each schema text the plan names, and that the tool is read-only and local.
func TestTradeLogTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{trades: tradesView(theTrades()...)})
	tool := listedTool(t, cs, tradeLog)
	d := strings.ToLower(tool.Description)
	for name, wants := range map[string][]string{
		"what_it_gives": {
			"lists the player's commodity market purchases and sales in elite dangerous, newest first",
			"with their totals, the profit on each commodity, and the latest prices their smuggled goods fetched",
		},
		"what_it_reads": {
			fmt.Sprintf("it reads the game's journal files on this pc, every one inside its look-back of %d days, and changes nothing", int(commander.LookBack/(24*time.Hour))),
			"it calls no outside service", "counts_from says from when the trades are counted",
		},
		"profit": {
			"every figure of a trade but profit_cr is the game's own",
			"profit_cr is total_cr less avg_price_paid_cr times count, at the game's own average price paid",
			"it is not the revenue less the cost, so goods bought and not sold among the trades kept are in cost_cr and take nothing from the profit",
		},
		"not_bought": {
			"a sale whose avg_price_paid_cr is 0 or less is of goods the player did not buy, such as goods stolen or collected",
			"it has no profit_cr, is marked not_bought, and is counted apart, in sold_not_bought_t and revenue_not_bought_cr, never as profit",
		},
		"marks": {
			"the game writes a sale's black market, stolen and illegal marks only when they are true",
			"frontier's journal manual saying they are not always present, so a sale without one is taken as not so marked",
			"by frontier's notes on update 4.5.0.0, criminal factions now take stolen goods on their open commodity market",
			"on 2026-12-12, were marked stolen and not black market",
		},
		"station": {
			"station is the station the journal held the player at when the trade's line was written, when its market is the trade's",
			"otherwise station and station_government are left out",
			"system is the system the journal last placed the player in, and system_security the security that place line gave",
		},
		"government_words": {
			"station_government and system_security are the game's own words, passed on as it displayed them",
			"since update 4.5.0.0 it displays the government whose symbol is $government_anarchy; as criminal, where it wrote anarchy before",
			"the security it displayed as anarchy as un-policed",
			"one government or security can show either word by the build that wrote the line",
		},
		"filters": {
			"since keeps the trades at or after a time",
			"commodity keeps those of one commodity, matched against its code and its name ignoring case, spaces and punctuation",
			"only keeps the sales with one mark: smuggled, any of the three, black_market, stolen or illegal, a filter by a mark leaving out every purchase",
			"every figure of the answer, totals, commodity_totals and latest_smuggling_prices included, is of the trades the filters keep",
			"a commodity no trade has gives an empty answer, and a call without commodity shows every commodity traded",
		},
		"sections": {
			"commodity_totals has one row per commodity, the commodity of the newest trade kept first",
			"commodities_left_out counts the commodities past them",
			"latest_smuggling_prices has, for each commodity and market, the newest sale kept that carries any of the three marks, the newest first",
			"smuggling_prices_left_out counts the rows past them",
			"a smuggling price is the price the player was paid, as the journal recorded it, not what such a market pays now",
		},
		"bounds_from_commander": {
			fmt.Sprintf("at most %d commodities", commander.MaxTradeCommodities),
			fmt.Sprintf("at most %d rows, with how many such sales there are", commander.MaxSmugglingPrices),
		},
		"paging": {
			"trades is one page of the trades kept, limit at a time",
			"total counts them, and page and next_page page through them",
		},
		"not_shown": {
			"market ids, what a market buys or sells now, and goods never sold are not shown",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("the description does not say %q", want)
				}
			}
		})
	}
	t.Run("rule_sentences_are_constants", func(t *testing.T) {
		if len(statetools.TradeLogRuleSentences) != len(wantTradeLogRuleSentences) {
			t.Errorf("the constants are %v, want %d", slices.Sorted(maps.Keys(statetools.TradeLogRuleSentences)), len(wantTradeLogRuleSentences))
		}
		for name, want := range wantTradeLogRuleSentences {
			got := statetools.TradeLogRuleSentences[name]
			if got != want {
				t.Errorf("%s = %q\nwant %q", name, got, want)
			}
			if n := strings.Count(tool.Description, want); n != 1 {
				t.Errorf("the description holds %s %d times, want once", name, n)
			}
		}
	})
	t.Run("no_other_source_of_prices", func(t *testing.T) {
		// No text says what any other source holds of black market prices.
		for _, word := range []string{"spansh", "inara", "eddb"} {
			if strings.Contains(d, word) {
				t.Errorf("the description names %s", word)
			}
		}
	})
	schemaTexts := map[string]struct {
		text  string
		wants []string
	}{
		"schema_counts_from_reason": {schemaTextAt(t, tool.OutputSchema, "counts_from_reason"), []string{
			"oldest_journal, the oldest journal file on this pc", "look_back_limit, the oldest inside the look-back, older files not being read",
		}},
		"schema_since": {schemaTextAt(t, tool.InputSchema, "since"), []string{
			"at or after this time", "a time in rfc 3339, such as 2026-12-01t18:00:00z", "a date, such as 2026-12-01, read as its start in utc",
			"every trade inside the look-back when absent",
		}},
		"schema_commodity_argument": {schemaTextAt(t, tool.InputSchema, "commodity"), []string{
			"matched against its code and its name, ignoring case, spaces and punctuation", "every commodity when absent",
		}},
		"schema_commodity_of_a_row": {schemaTextAt(t, tool.OutputSchema, "trades", "[]", "commodity"), []string{
			"the display name the game last wrote beside its code on a trade line, in the game's language, or the code when it wrote none",
		}},
		"schema_only": {schemaTextAt(t, tool.InputSchema, "only"), []string{
			"smuggled, any of the three", "black_market", "stolen", "illegal", "a purchase carries no mark, so this keeps no purchase",
		}},
		"schema_profit": {schemaTextAt(t, tool.OutputSchema, "trades", "[]", "profit_cr"), []string{
			"total_cr less avg_price_paid_cr times count", "at the game's own average price paid", "absent on a purchase and on a sale marked not_bought",
		}},
		"schema_not_bought": {schemaTextAt(t, tool.OutputSchema, "trades", "[]", "not_bought"), []string{
			"avg_price_paid_cr is 0 or less", "goods the player did not buy, such as goods stolen or collected", "counted apart, never as profit",
		}},
		"schema_station": {schemaTextAt(t, tool.OutputSchema, "trades", "[]", "station"), []string{
			"the station the journal held the player at when the trade's line was written",
			"absent when the trade's market was not that station's, or no station was held",
		}},
		"schema_station_government": {schemaTextAt(t, tool.OutputSchema, "trades", "[]", "station_government"), []string{
			"the game's own word", "the last line that named that station's market with a government gave before the trade",
			"a docking, a login docked there or a carrier jump docked on it", "absent with station, and when no such line gave one",
		}},
		"schema_smuggling_prices": {schemaTextAt(t, tool.OutputSchema, "latest_smuggling_prices"), []string{
			"the sales the filters keep that the game marked as at a black market, of stolen goods or of illegal goods, any of the three",
			"for each commodity and market, the newest such sale",
		}},
		"schema_totals": {schemaTextAt(t, tool.OutputSchema, "totals"), []string{
			"every trade the filters keep, on every page, not of this page alone",
		}},
	}
	for name, s := range schemaTexts {
		t.Run(name, func(t *testing.T) {
			for _, want := range s.wants {
				if !strings.Contains(strings.ToLower(s.text), want) {
					t.Errorf("the schema text %q does not say %q", s.text, want)
				}
			}
		})
	}
	t.Run("description_is_ascii", func(t *testing.T) {
		// descriptionRules counts bytes; a character outside ASCII costs more.
		for i, r := range tool.Description {
			if r > 127 {
				t.Fatalf("the description holds %q at %d", r, i)
			}
		}
	})
	t.Run("read_only_and_local", func(t *testing.T) {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("annotations = %+v, want read-only", tool.Annotations)
		}
		if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
			t.Errorf("annotations = %+v, want open-world false: the tool calls no outside service", tool.Annotations)
		}
	})
}

// schemaOfTradeLog checks that the words only takes are commander's closed
// list, that the page's limits and default are commander's, and that the
// schema refuses what it limits before the tracker is asked.
func schemaOfTradeLog(t *testing.T) {
	fake := &fakeTracker{trades: tradesView(theTrades()...)}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, tradeLog).InputSchema).Properties
	limit := props["limit"]
	if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != commander.MaxTradeRows {
		t.Errorf("limit minimum, maximum = %v, %v; want 1, %d", limit.Minimum, limit.Maximum, commander.MaxTradeRows)
	}
	if limit.Default != float64(commander.DefaultTradeRows) {
		t.Errorf("limit default = %v, want %d", limit.Default, commander.DefaultTradeRows)
	}
	page := props["page"]
	if page.Minimum == nil || *page.Minimum != 0 || page.Default != 0.0 {
		t.Errorf("page minimum, default = %v, %v; want 0, 0", page.Minimum, page.Default)
	}
	var words []any
	for _, m := range commander.AllTradeMarks() {
		words = append(words, string(m))
	}
	if !reflect.DeepEqual(props["only"].Enum, words) {
		t.Errorf("only enum = %v, want commander's list %v", props["only"].Enum, words)
	}
	if len(props) != 5 {
		t.Errorf("the schema has %d properties, want since, commodity, only, limit and page", len(props))
	}
	refusedUnasked(t, cs, fake, tradeLog, []map[string]any{
		{"limit": commander.MaxTradeRows + 1}, {"limit": 0}, {"page": -1},
		{"only": "made_up"}, {"only": "Smuggled"}, {"only": []string{"stolen"}}, {"since": "not a time"},
	})
}

// tradeLogDescriptionRules checks what trade_log's description must say.
// TestTradeLogTexts holds each statement in full.
func tradeLogDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{trades: tradesView(theTrades()...)}, tradeLog,
		"Lists the player's commodity market purchases and sales in Elite Dangerous",
		"profit", "smuggled", // what it answers
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"not_bought", "not always present", "un-policed", "commodity_totals", "latest_smuggling_prices",
		"total counts them, and page and next_page",
		"as_of is the time of the newest journal line",
	)
}

// largestTradeLog is a page of MaxTradeRows trades with more past it,
// MaxTradeCommodities commodity rows and MaxSmugglingPrices smuggling rows,
// each list at its bound with more left out, every name 60 characters, every
// figure at its widest, and every warning given.
func largestTradeLog(t *testing.T) {
	n := max(commander.MaxTradeRows, commander.MaxTradeCommodities, commander.MaxSmugglingPrices) + 1
	var trades []commander.MarketTrade
	for i := range n {
		name := longText(58) + fmt.Sprintf("%02d", i)
		trades = append(trades, commander.MarketTrade{
			At: tradeAt5.Add(-time.Duration(i) * time.Second), Kind: commander.TradeSell, Code: name, Name: name,
			Count: math.MaxInt64, Price: math.MinInt64, Total: math.MinInt64, AvgPricePaid: math.MaxInt64,
			BlackMarket: true, Stolen: true, Illegal: true,
			Station: commander.Some(longText(60)), StationGovernment: commander.Some(longText(60)),
			System: commander.Some(longText(60)), SystemSecurity: commander.Some(longText(60)),
			MarketID: commander.Some(commander.MarketID(i + 1)),
		})
	}
	v := tradesView(trades...)
	v.MarketTrades.CountsFromReason = commander.CrimesCountFromLookBackLimit
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := tradeAnswer(t, v, map[string]any{"limit": commander.MaxTradeRows})
	rows := rowsOf(t, got, "trades")
	if len(rows) != commander.MaxTradeRows || got["next_page"] == nil {
		t.Fatalf("the answer lists %d trades, next_page %v; want %d and more", len(rows), got["next_page"], commander.MaxTradeRows)
	}
	for _, field := range []string{"avg_price_paid_cr", "profit_cr", "black_market", "stolen", "illegal", "station", "station_government", "system", "system_security"} {
		if _, ok := rows[0][field]; !ok {
			t.Fatalf("a trade lacks %s, so the answer is not the largest: %v", field, rows[0])
		}
	}
	if rows[0]["profit_cr"] != float64(math.MinInt64) || rows[0]["total_cr"] != float64(math.MinInt64) {
		t.Fatalf("profit_cr %v, count %v: the figures are not the widest", rows[0]["profit_cr"], rows[0]["count"])
	}
	if len(rowsOf(t, got, "commodity_totals")) != commander.MaxTradeCommodities || got["commodities_left_out"] == nil {
		t.Fatalf("the answer lists %d commodities with commodities_left_out %v, want %d and more",
			len(rowsOf(t, got, "commodity_totals")), got["commodities_left_out"], commander.MaxTradeCommodities)
	}
	smuggling := rowsOf(t, got, "latest_smuggling_prices")
	if len(smuggling) != commander.MaxSmugglingPrices || got["smuggling_prices_left_out"] == nil {
		t.Fatalf("the answer lists %d smuggling prices with smuggling_prices_left_out %v, want %d and more",
			len(smuggling), got["smuggling_prices_left_out"], commander.MaxSmugglingPrices)
	}
	if len(smuggling[0]) != 12 {
		t.Fatalf("a smuggling price has %d properties, want all 12: %v", len(smuggling[0]), smuggling[0])
	}
	if len(warningsOf(t, got)) != len(largestWarnings()) {
		t.Fatalf("the answer has %d warnings, want every one", len(warningsOf(t, got)))
	}
	fitsBudget(t, text)
}

// tradeLogFields are the property paths trade_log may answer with.
var tradeLogFields = append([]string{
	"counts_from", "counts_from_reason", "total", "page", "next_page", "commodities_left_out", "smuggling_prices_left_out",
	"trades", "trades[]", "trades[].traded_at", "trades[].kind", "trades[].commodity", "trades[].commodity_code",
	"trades[].count", "trades[].price_cr", "trades[].total_cr", "trades[].avg_price_paid_cr", "trades[].profit_cr",
	"trades[].not_bought", "trades[].black_market", "trades[].stolen", "trades[].illegal",
	"trades[].station", "trades[].system", "trades[].station_government", "trades[].system_security",
	"totals", "totals.trades", "totals.buys", "totals.sales", "totals.bought_t", "totals.cost_cr", "totals.sold_t",
	"totals.revenue_cr", "totals.profit_cr", "totals.sold_not_bought_t", "totals.revenue_not_bought_cr",
	"commodity_totals", "commodity_totals[]", "commodity_totals[].commodity", "commodity_totals[].commodity_code",
	"commodity_totals[].last_traded_at", "commodity_totals[].buys", "commodity_totals[].sales", "commodity_totals[].bought_t",
	"commodity_totals[].cost_cr", "commodity_totals[].sold_t", "commodity_totals[].revenue_cr", "commodity_totals[].profit_cr",
	"commodity_totals[].sold_not_bought_t", "commodity_totals[].revenue_not_bought_cr",
	"latest_smuggling_prices", "latest_smuggling_prices[]", "latest_smuggling_prices[].commodity",
	"latest_smuggling_prices[].commodity_code", "latest_smuggling_prices[].station", "latest_smuggling_prices[].system",
	"latest_smuggling_prices[].station_government", "latest_smuggling_prices[].system_security",
	"latest_smuggling_prices[].price_cr", "latest_smuggling_prices[].sold_at", "latest_smuggling_prices[].black_market",
	"latest_smuggling_prices[].stolen", "latest_smuggling_prices[].illegal", "latest_smuggling_prices[].sales",
}, envelopeFields...)

// onlyListedTradeLog fills a view of the trades with a marker in every text
// it can hold, and checks that the answer holds only trade_log's fields,
// each marker only where its fields go, and no market id.
func onlyListedTradeLog(t *testing.T) {
	const marketID = 987654321
	trade := commander.MarketTrade{
		At: tradeAt5, Kind: "M-kind", Code: "M-code", Name: "M-name", Count: 9101, Price: 9102, Total: 9103, AvgPricePaid: 9104,
		BlackMarket: true, Stolen: true, Illegal: true,
		Station: commander.Some("M-station"), StationGovernment: commander.Some("M-government"),
		System: commander.Some("M-system"), SystemSecurity: commander.Some("M-security"),
		MarketID: commander.Some(commander.MarketID(marketID)),
	}
	v := tradesView(trade)
	v.MarketTrades.CountsFromReason = "M-reason"
	requireEveryStringMarked(t, reflect.ValueOf(v.MarketTrades), "MarketTrades")
	// A sale beside it, whose kind is the closed word, reaches the sections.
	sale := trade
	sale.Kind = commander.TradeSell
	v.MarketTrades.Trades = []commander.MarketTrade{sale, trade}
	v.LoginArriving = true
	v.Warnings = largestWarnings()

	text, got := tradeAnswer(t, v, map[string]any{"limit": 1, "page": 1})
	allowed := map[string][]string{
		"M-kind": {"trades[].kind"}, "M-reason": {"counts_from_reason"},
		"M-code":       {"trades[].commodity_code", "commodity_totals[].commodity_code", "latest_smuggling_prices[].commodity_code"},
		"M-name":       {"trades[].commodity", "commodity_totals[].commodity", "latest_smuggling_prices[].commodity"},
		"M-station":    {"trades[].station", "latest_smuggling_prices[].station"},
		"M-government": {"trades[].station_government", "latest_smuggling_prices[].station_government"},
		"M-system":     {"trades[].system", "latest_smuggling_prices[].system"},
		"M-security":   {"trades[].system_security", "latest_smuggling_prices[].system_security"},
	}
	for path, value := range leaves(got, "") {
		if !slices.Contains(tradeLogFields, path) {
			t.Errorf("answer has %s, which is not a listed field", path)
		}
		s, ok := value.(string)
		if !ok {
			continue
		}
		for marker, want := range allowed {
			if strings.Contains(s, marker) && !slices.Contains(want, path) {
				t.Errorf("%s holds %s, which belongs in %v", path, marker, want)
			}
		}
	}
	for marker := range allowed {
		if !strings.Contains(text, marker) {
			t.Errorf("answer does not hold %s: the test no longer reaches every field", marker)
		}
	}
	if strings.Contains(text, fmt.Sprint(marketID)) {
		t.Errorf("the answer holds the market id %d", marketID)
	}
	pages := text
	// The page of the sale reaches every field but those a sale of goods
	// bought, a list within its bound and the envelope leave out.
	text, got = tradeAnswer(t, v, map[string]any{"limit": 1})
	reached := leaves(got, "")
	for _, path := range tradeLogFields {
		if slices.Contains(envelopeFields, path) || slices.Contains([]string{"trades[].not_bought", "commodities_left_out", "smuggling_prices_left_out"}, path) {
			continue
		}
		if _, ok := reached[path]; !ok {
			t.Errorf("the answer has no %s: the test no longer reaches every field", path)
		}
	}
	pages += text
	if strings.Contains(text, fmt.Sprint(marketID)) {
		t.Errorf("the answer holds the market id %d", marketID)
	}
	for _, figure := range []string{"9101", "9102", "9103", "9104"} {
		if !strings.Contains(pages, figure) {
			t.Errorf("neither page holds %s: the test no longer reaches every figure", figure)
		}
	}
}
