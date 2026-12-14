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

// currentMarket is the tool's name, as a client calls it.
const currentMarket = "current_market"

// marketAt is the made-up time the game wrote the market file.
var marketAt = fixedNow.Add(-20 * time.Minute)

// commodity is a commodity the station trades, as commander gives it, with
// every figure and flag given: its code, display name, category code and
// text, the three prices, the stock and the demand, the two levels and the
// four flags.
func commodity(code, name, category, categoryText string, buy, sell, mean, stock, demand, stockBracket, demandBracket int64, producer, consumer, rare, illegal bool) commander.MarketRow {
	return commander.MarketRow{
		Code: code, DisplayName: commander.Some(name),
		Category: commander.Some(category), CategoryText: commander.Some(categoryText),
		BuyPrice: commander.Some(buy), SellPrice: commander.Some(sell), MeanPrice: commander.Some(mean),
		Stock: commander.Some(stock), Demand: commander.Some(demand),
		StockBracket: commander.Some(stockBracket), DemandBracket: commander.Some(demandBracket),
		Producer: commander.Some(producer), Consumer: commander.Some(consumer), Rare: commander.Some(rare), IllegalElsewhere: commander.Some(illegal),
	}
}

// theMarketRows are five made-up commodities a station trades, in the file's
// order: two in stock, three in demand.
func theMarketRows() []commander.MarketRow {
	return []commander.MarketRow{
		commodity("gold", "Gold", "market_category_metals", "Metals", 9500, 9100, 9400, 1200, 1, 2, 0, true, false, false, false),
		commodity("silver", "Silver", "market_category_metals", "Metals", 4800, 4600, 4700, 300, 1, 1, 0, true, false, false, false),
		commodity("tobacco", "Tobacco", "market_category_legaldrugs", "Legal Drugs", 0, 5300, 5000, 0, 2400, 0, 3, false, true, false, true),
		commodity("tritium", "Tritium", "market_category_chemicals", "Chemicals", 0, 51000, 49000, 0, 800, 0, 2, false, true, false, false),
		commodity("water", "Water", "market_category_chemicals", "Chemicals", 0, 300, 260, 0, 15000, 0, 3, false, true, false, false),
	}
}

// marketView is a view of a market known, of a station the player is at,
// that trades rows and lists three commodities it does not trade.
func marketView(rows ...commander.MarketRow) commander.MarketView {
	return commander.MarketView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 120, FilesWalked: 1}},
		Market: commander.Market{
			Known: commander.KnownYes, AsOf: marketAt,
			Station: commander.Some("Abraham Lincoln"), StationType: commander.Some("Orbis"), System: commander.Some("Sol"),
			Rows: rows, NotTraded: 3,
			PlayerAtStationKnown: commander.KnownYes, PlayerAtStation: true,
		},
	}
}

// marketNotKnown is a view of a market not known, for the reason k.
func marketNotKnown(k commander.Known) commander.MarketView {
	return commander.MarketView{
		Meta:   commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting},
		Market: commander.Market{Known: k},
	}
}

// marketAnswer is the answer of current_market to args, given v.
func marketAnswer(t *testing.T, v commander.MarketView, args map[string]any) (string, map[string]any) {
	t.Helper()
	return answerTo(t, &fakeTracker{market: v}, currentMarket, args)
}

// wantGoldRow is the row of gold, as the answer gives it.
func wantGoldRow() map[string]any {
	return map[string]any{
		"name": "Gold", "code": "gold", "category": "Metals",
		"buy_price_cr": 9500.0, "sell_price_cr": 9100.0, "mean_price_cr": 9400.0,
		"stock": 1200.0, "demand": 1.0, "stock_bracket": 2.0, "demand_bracket": 0.0,
		"producer": true, "consumer": false, "rare": false, "illegal_elsewhere": false,
	}
}

// marketKnownKeys are the properties of the tool's own that a market known
// always gives, beside its rows.
var marketKnownKeys = []string{"station", "station_type", "system", "market_as_of", "total", "not_traded"}

func TestCurrentMarketBuildsOutput(t *testing.T) {
	t.Run("every_field_of_a_row", func(t *testing.T) {
		cs, logs := connect(t, &fakeTracker{market: marketView(theMarketRows()...)})
		_, got := mcptest.Answer(t, callTool(t, cs, currentMarket, map[string]any{}))
		rows := rowsOf(t, got, "commodities")
		if len(rows) != 5 {
			t.Fatalf("the answer lists %d commodities, want 5", len(rows))
		}
		if !reflect.DeepEqual(rows[0], wantGoldRow()) {
			t.Errorf("the row of gold = %v\nwant %v", rows[0], wantGoldRow())
		}
		wantTobacco := map[string]any{
			"name": "Tobacco", "code": "tobacco", "category": "Legal Drugs",
			"buy_price_cr": 0.0, "sell_price_cr": 5300.0, "mean_price_cr": 5000.0,
			"stock": 0.0, "demand": 2400.0, "stock_bracket": 0.0, "demand_bracket": 3.0,
			"producer": false, "consumer": true, "rare": false, "illegal_elsewhere": true,
		}
		if !reflect.DeepEqual(rows[2], wantTobacco) {
			t.Errorf("the row of tobacco = %v\nwant %v", rows[2], wantTobacco)
		}
		for k, want := range map[string]any{
			"station": "Abraham Lincoln", "station_type": "Orbis", "system": "Sol", "market_as_of": timestamp(marketAt),
			"player_at_this_station": true, "total": 5.0, "not_traded": 3.0, "page": 0.0,
		} {
			if got[k] != want {
				t.Errorf("%s = %v, want %v", k, got[k], want)
			}
		}
		requireAbsent(t, got, "next_page")
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
		// The call's log line holds counts, and no value of the answer.
		recs := logs.ToolCalls(t)
		if len(recs) != 1 {
			t.Fatalf("got %d tool call log lines, want 1", len(recs))
		}
		line := fmt.Sprint(recs[0])
		for _, value := range []string{"Abraham Lincoln", "Orbis", "Tobacco", "tobacco", "Legal Drugs", "51000"} {
			if strings.Contains(line, value) {
				t.Errorf("the log line holds %q, a value of the answer: %s", value, line)
			}
		}
	})

	t.Run("the_page", func(t *testing.T) {
		_, got := marketAnswer(t, marketView(theMarketRows()...), map[string]any{"limit": 2, "page": 1})
		if codes := fieldsOf(rowsOf(t, got, "commodities"), "code"); !reflect.DeepEqual(codes, []any{"tobacco", "tritium"}) {
			t.Errorf("page 1 of 2 = %v, want tobacco and tritium", codes)
		}
		if got["total"] != 5.0 || got["page"] != 1.0 || got["next_page"] != 2.0 || got["not_traded"] != 3.0 {
			t.Errorf("total %v, page %v, next_page %v, not_traded %v; want 5, 1, 2 and 3", got["total"], got["page"], got["next_page"], got["not_traded"])
		}
		_, got = marketAnswer(t, marketView(theMarketRows()...), map[string]any{"limit": 2, "page": 2})
		if codes := fieldsOf(rowsOf(t, got, "commodities"), "code"); !reflect.DeepEqual(codes, []any{"water"}) {
			t.Errorf("the last page = %v, want water alone", codes)
		}
		requireAbsent(t, got, "next_page")
	})

	t.Run("default_limit", func(t *testing.T) {
		var rows []commander.MarketRow
		for i := range commander.DefaultMarketRows + 1 {
			rows = append(rows, commander.MarketRow{Code: fmt.Sprintf("goods%03d", i), Stock: commander.Some(int64(1))})
		}
		_, got := marketAnswer(t, marketView(rows...), map[string]any{})
		if n := len(rowsOf(t, got, "commodities")); n != commander.DefaultMarketRows || got["next_page"] != 1.0 {
			t.Errorf("a call with no limit gives %d commodities and next_page %v, want %d and 1", n, got["next_page"], commander.DefaultMarketRows)
		}
		if got["total"] != float64(commander.DefaultMarketRows+1) {
			t.Errorf("total = %v, want %d: every row, on every page", got["total"], commander.DefaultMarketRows+1)
		}
	})

	t.Run("past_the_last_page", func(t *testing.T) {
		_, got := marketAnswer(t, marketView(theMarketRows()...), map[string]any{"limit": 2, "page": 9})
		if rows := rowsOf(t, got, "commodities"); len(rows) != 0 {
			t.Errorf("a page past the last lists %v, want none", rows)
		}
		if got["total"] != 5.0 || got["page"] != 9.0 || got["not_traded"] != 3.0 {
			t.Errorf("total %v, page %v, not_traded %v; want 5, 9 and 3", got["total"], got["page"], got["not_traded"])
		}
		requireAbsent(t, got, "next_page")
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing: a page past the last is no part not known", got["not_known"])
		}
	})

	t.Run("not_traded_counted", func(t *testing.T) {
		v := marketView(theMarketRows()...)
		v.Market.NotTraded = 222
		_, got := marketAnswer(t, v, map[string]any{})
		if got["not_traded"] != 222.0 || got["total"] != 5.0 {
			t.Errorf("not_traded %v, total %v; want 222 and 5", got["not_traded"], got["total"])
		}
		// None left out is 0, and given; a station that trades nothing has an
		// empty list and a total of 0, with nothing not known.
		v = marketView()
		v.Market.NotTraded = 0
		_, got = marketAnswer(t, v, map[string]any{})
		if got["not_traded"] != 0.0 || got["total"] != 0.0 || len(rowsOf(t, got, "commodities")) != 0 {
			t.Errorf("not_traded %v, total %v, commodities %v; want 0, 0 and none", got["not_traded"], got["total"], got["commodities"])
		}
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing: a market that trades nothing is known", got["not_known"])
		}
	})

	t.Run("zeros_and_false_shown", func(t *testing.T) {
		zero := commodity("water", "Water", "market_category_chemicals", "Chemicals", 0, 0, 0, 0, 0, 0, 0, false, false, false, false)
		_, got := marketAnswer(t, marketView(zero), map[string]any{})
		r := rowsOf(t, got, "commodities")[0]
		for _, k := range []string{"buy_price_cr", "sell_price_cr", "mean_price_cr", "stock", "demand", "stock_bracket", "demand_bracket"} {
			if v, ok := r[k]; !ok || v != 0.0 {
				t.Errorf("%s = %v (given %t), want 0, shown", k, v, ok)
			}
		}
		for _, k := range []string{"producer", "consumer", "rare", "illegal_elsewhere"} {
			if v, ok := r[k]; !ok || v != false {
				t.Errorf("%s = %v (given %t), want false, shown", k, v, ok)
			}
		}
		// A player who is not at the station is false, shown.
		v := marketView(zero)
		v.Market.PlayerAtStation = false
		_, got = marketAnswer(t, v, map[string]any{})
		if p, ok := got["player_at_this_station"]; !ok || p != false {
			t.Errorf("player_at_this_station = %v (given %t), want false, shown", p, ok)
		}
	})

	t.Run("keys_not_given_left_out", func(t *testing.T) {
		bare := commander.MarketRow{Code: "gold"}
		v := marketView(bare)
		v.Market.Station, v.Market.StationType, v.Market.System = commander.Opt[string]{}, commander.Opt[string]{}, commander.Opt[string]{}
		_, got := marketAnswer(t, v, map[string]any{})
		r := rowsOf(t, got, "commodities")[0]
		if !reflect.DeepEqual(r, map[string]any{"name": "gold", "code": "gold"}) {
			t.Errorf("a row the file gives only a name of = %v, want its name and code alone", r)
		}
		requireAbsent(t, got, "station", "station_type", "system")
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing: a key the file does not give is left out, not listed", parts)
		}
		for _, k := range []string{"market_as_of", "total", "not_traded", "player_at_this_station"} {
			if _, ok := got[k]; !ok {
				t.Errorf("%s is left out, want it given: the market is known", k)
			}
		}
	})

	t.Run("name_or_code", func(t *testing.T) {
		noName := theMarketRows()[0]
		noName.DisplayName = commander.Opt[string]{}
		emptyName := theMarketRows()[1]
		emptyName.DisplayName = commander.Some("")
		_, got := marketAnswer(t, marketView(noName, emptyName), map[string]any{})
		rows := rowsOf(t, got, "commodities")
		if rows[0]["name"] != "gold" || rows[1]["name"] != "silver" {
			t.Errorf("names = %v and %v, want the codes gold and silver", rows[0]["name"], rows[1]["name"])
		}
		if rows[0]["code"] != "gold" {
			t.Errorf("code = %v, want gold", rows[0]["code"])
		}
	})

	t.Run("category_or_code", func(t *testing.T) {
		noText := theMarketRows()[0]
		noText.CategoryText = commander.Opt[string]{}
		neither := theMarketRows()[1]
		neither.Category, neither.CategoryText = commander.Opt[string]{}, commander.Opt[string]{}
		_, got := marketAnswer(t, marketView(noText, neither), map[string]any{})
		rows := rowsOf(t, got, "commodities")
		if rows[0]["category"] != "market_category_metals" {
			t.Errorf("category = %v, want the code market_category_metals", rows[0]["category"])
		}
		requireAbsent(t, rows[1], "category")
	})

	t.Run("market_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			_, got := marketAnswer(t, marketNotKnown(k), map[string]any{"limit": 5, "page": 1})
			want := map[string]any{"commodities": []any{}, "page": 1.0}
			if own := ownProperties(got); !reflect.DeepEqual(own, want) {
				t.Errorf("%v: answer = %v, want an empty list and the page alone", k, own)
			}
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"market"}) {
				t.Errorf("%v: not_known parts = %v, want market alone", k, parts)
			}
			e := notKnownEntry(t, got, "market")
			how, _ := e["how_to_get_it"].(string)
			if !strings.Contains(how, "Market.json") || !strings.Contains(how, "commodity market") {
				t.Errorf("%v: how_to_get_it = %q, want it to name Market.json and the commodity market", k, how)
			}
			if e["why"] == "" {
				t.Errorf("%v: not_known entry %v has no why", k, e)
			}
		}
		// Not written yet: the file was not written, or could not be used.
		_, got := marketAnswer(t, marketNotKnown(commander.NotWrittenYet), map[string]any{})
		why, _ := notKnownEntry(t, got, "market")["why"].(string)
		if !strings.Contains(why, "Market.json") || !strings.Contains(why, "could not be used") {
			t.Errorf("why = %q, want it to say Market.json was not written or could not be used", why)
		}
	})

	t.Run("here_not_known", func(t *testing.T) {
		for k, wantWhy := range map[commander.Known]string{
			commander.NotInJournals:  "It is in no journal file on this PC.",
			commander.BeyondLookBack: "older files are not read",
			commander.NotWrittenYet:  "The game has not written it yet.",
		} {
			v := marketView(theMarketRows()...)
			v.Market.PlayerAtStationKnown, v.Market.PlayerAtStation = k, false
			_, got := marketAnswer(t, v, map[string]any{})
			requireAbsent(t, got, "player_at_this_station")
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"player_at_this_station"}) {
				t.Errorf("%v: not_known parts = %v, want player_at_this_station alone", k, parts)
			}
			e := notKnownEntry(t, got, "player_at_this_station")
			if why, _ := e["why"].(string); !strings.Contains(why, wantWhy) {
				t.Errorf("%v: why = %q, want the place's words %q", k, why, wantWhy)
			}
			if how, _ := e["how_to_get_it"].(string); how == "" {
				t.Errorf("%v: the entry has no how_to_get_it", k)
			}
			for _, key := range marketKnownKeys {
				if _, ok := got[key]; !ok {
					t.Errorf("%v: %s is left out, want it given: the market is known", k, key)
				}
			}
			if n := len(rowsOf(t, got, "commodities")); n != 5 {
				t.Errorf("%v: %d commodities, want 5", k, n)
			}
		}
	})

	t.Run("market_id_not_given", func(t *testing.T) {
		v := marketView(theMarketRows()...)
		v.Market.PlayerAtStationKnown, v.Market.PlayerAtStation = commander.MarketIDNotGiven, false
		_, got := marketAnswer(t, v, map[string]any{})
		requireAbsent(t, got, "player_at_this_station")
		e := notKnownEntry(t, got, "player_at_this_station")
		want := "The game's Market.json, or the journal line that placed the player at their station, gives no market id, " +
			"so the server cannot tell whether they are the same station."
		if e["why"] != want {
			t.Errorf("why = %q\nwant %q", e["why"], want)
		}
		if parts := notKnownParts(t, got); len(parts) != 1 {
			t.Errorf("not_known parts = %v, want player_at_this_station alone", parts)
		}
		if got["station"] != "Abraham Lincoln" || got["total"] != 5.0 {
			t.Errorf("station %v, total %v; want the market given", got["station"], got["total"])
		}
	})

	t.Run("here_false", func(t *testing.T) {
		v := marketView(theMarketRows()...)
		v.Market.PlayerAtStation = false
		_, got := marketAnswer(t, v, map[string]any{})
		if p, ok := got["player_at_this_station"]; !ok || p != false {
			t.Errorf("player_at_this_station = %v (given %t), want false", p, ok)
		}
		if got["station"] != "Abraham Lincoln" || len(rowsOf(t, got, "commodities")) != 5 {
			t.Errorf("a market of another station is not shown whole: %v", got)
		}
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing", got["not_known"])
		}
	})

	t.Run("figures_are_commanders", func(t *testing.T) {
		// commander's rows are shown as given, a row whose stock and demand
		// are 0 among them: the tool judges nothing of what is traded, and
		// the counts are commander's, whatever the rows.
		huge := commodity("gold", "Gold", "market_category_metals", "Metals",
			math.MaxInt64, math.MinInt64, math.MaxInt64, math.MaxInt64, math.MinInt64, math.MaxInt64, math.MinInt64, true, true, true, true)
		idle := commodity("bauxite", "Bauxite", "market_category_minerals", "Minerals", 400, 380, 390, 0, 0, 0, 0, false, false, false, false)
		negative := commodity("silver", "Silver", "market_category_metals", "Metals", -5, -6, -7, -8, -9, -10, -11, false, false, false, false)
		v := marketView(huge, idle, negative)
		v.Market.NotTraded = 7
		text, _ := marketAnswer(t, v, map[string]any{})
		got := decodeNumbers(t, text)
		if got["total"] != json.Number("3") || got["not_traded"] != json.Number("7") {
			t.Errorf("total %v, not_traded %v; want commander's 3 and 7", got["total"], got["not_traded"])
		}
		list, _ := got["commodities"].([]any)
		if len(list) != 3 {
			t.Fatalf("the answer lists %d commodities, want commander's 3", len(list))
		}
		var codes []any
		for _, r := range list {
			codes = append(codes, r.(map[string]any)["code"])
		}
		if !reflect.DeepEqual(codes, []any{"gold", "bauxite", "silver"}) {
			t.Errorf("codes = %v, want commander's order gold, bauxite, silver", codes)
		}
		for i, r := range list {
			row := r.(map[string]any)
			want := v.Market.Rows[i]
			for k, w := range map[string]commander.Opt[int64]{
				"buy_price_cr": want.BuyPrice, "sell_price_cr": want.SellPrice, "mean_price_cr": want.MeanPrice,
				"stock": want.Stock, "demand": want.Demand, "stock_bracket": want.StockBracket, "demand_bracket": want.DemandBracket,
			} {
				if row[k] != json.Number(fmt.Sprint(w.Value)) {
					t.Errorf("row %d: %s = %v, want commander's %d", i, k, row[k], w.Value)
				}
			}
		}
	})

	t.Run("warnings_passed_on", func(t *testing.T) {
		w := commander.Warning{Kind: commander.WarnSideFileUnusable, File: commander.MarketSideFile}
		known := marketView(theMarketRows()...)
		known.Warnings = []commander.Warning{w, {Kind: commander.WarnLoginArriving}}
		_, got := marketAnswer(t, known, map[string]any{})
		ws := warningsOf(t, got)
		if len(ws) != 2 || !strings.HasPrefix(ws[0], "The game's Market.json file is complete") || !strings.HasPrefix(ws[1], "A login is still arriving") {
			t.Errorf("warnings = %q, want the view's two, in order", ws)
		}
		// A market not known carries the view's warning, which says why.
		unknown := marketNotKnown(commander.NotWrittenYet)
		unknown.Warnings = []commander.Warning{w}
		_, got = marketAnswer(t, unknown, map[string]any{})
		if ws := warningsOf(t, got); len(ws) != 1 || !strings.Contains(ws[0], "Market.json") {
			t.Errorf("warnings = %q, want the view's one, naming Market.json", ws)
		}
		// The tool adds none of its own.
		_, got = marketAnswer(t, marketView(theMarketRows()...), map[string]any{"limit": 1, "page": 3})
		if ws := warningsOf(t, got); len(ws) != 0 {
			t.Errorf("warnings = %q, want none: the tool adds none", ws)
		}
	})
}

// wantCurrentMarketSentences are the two constants of current_market that
// say what is and is not known of MeanPrice and IllegalElsewhere, word for
// word.
var wantCurrentMarketSentences = map[string]string{
	"meanPriceSentence": "mean_price_cr is the game's MeanPrice, which neither Frontier's journal manual nor any other documentation explains: " +
		"in one check in the game, on 2026-12-13, at one market, it matched the galactic average the market screen shows on each of the six rows compared. " +
		"That average is a figure Frontier sets and has changed in its updates, " +
		"and no source the server knows of ties a black market's price to it. ",
	"illegalElsewhereSentence": "illegal_elsewhere is the game's IllegalElsewhere, a key that neither Frontier's journal manual " +
		"nor the community's journal schemas name, first seen in the files of the game's update 4.5.0.0: " +
		"what it means is not known; by its name it would say that the commodity is illegal somewhere other than this station, " +
		"and it does not say whether the commodity is legal here. " +
		"No file of the game on this PC says which commodities a station prohibits. ",
}

// neverSaid are words no text of current_market may hold: each would say
// that MeanPrice is the galactic average as a fact, or that Frontier
// documents it, or what IllegalElsewhere means as a fact, or what a station
// prohibits, which no source says.
var neverSaid = []string{
	"is the galactic average", "probably the galactic average", "frontier documents", "documented by frontier",
	"illegal at this station", "illegal here", "prohibited here", "banned here",
}

// TestCurrentMarketTexts checks each statement current_market's description
// must make, the two constants word for word, each schema text the plan
// names, that no text says what no source says, and that the tool is
// read-only and local.
func TestCurrentMarketTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{market: marketView(theMarketRows()...)})
	tool := listedTool(t, cs, currentMarket)
	d := strings.ToLower(tool.Description)
	for name, wants := range map[string][]string{
		"what_it_reports": {
			"reports the commodity market the player last opened in elite dangerous",
			"each commodity the station trades, with the price the player pays for one unit, the price the station pays for one",
			"the mean price the game gives beside them, the stock and the demand",
			"the station and its star system", "when the game wrote it", "whether the player is at that station now",
			"it reads the game's own market.json file and journal files on this pc and changes nothing",
			"it calls no outside service",
		},
		"when_the_game_writes_it": {
			"the game writes market.json each time the player opens a commodity market, so market_as_of says when the figures were taken",
			"prices, stock and demand change after it",
			"the market shown is the last one opened, whatever station it is of",
			"player_at_this_station says whether the player is docked at, or on foot in, that station now, judged by the station's market id",
			"the figures can be from an earlier visit even then",
			"whether opening a black market writes the file is not known",
		},
		"the_prices": {
			"buy_price_cr is the price the player pays the station for one unit",
			"sell_price_cr the price the station pays the player for one unit, in credits",
			"a price is shown even where the station has no stock or no demand",
		},
		"mean_price": {
			"mean_price_cr is the game's meanprice, which neither frontier's journal manual nor any other documentation explains",
			"in one check in the game, on 2026-12-13, at one market, it matched the galactic average the market screen shows on each of the six rows compared",
			"that average is a figure frontier sets and has changed in its updates",
			"no source the server knows of ties a black market's price to it",
		},
		"brackets_and_flags": {
			"stock_bracket and demand_bracket are the game's own levels",
			"producer, consumer and rare the game's own flags",
			"no documentation says what they mean, and they are passed on as written",
		},
		"illegal_elsewhere": {
			"illegal_elsewhere is the game's illegalelsewhere",
			"neither frontier's journal manual nor the community's journal schemas name",
			"first seen in the files of the game's update 4.5.0.0",
			"what it means is not known",
			"by its name it would say that the commodity is illegal somewhere other than this station",
			"it does not say whether the commodity is legal here",
			"no file of the game on this pc says which commodities a station prohibits",
		},
		"not_traded": {
			"the file also lists commodities the station does not trade, with a stock and a demand of 0 and a price above 0",
			"they are left out and counted in not_traded, so a price alone does not mean that a station trades a commodity",
			"whether a commodity the list leaves out is illegal at the station is not in the file",
		},
		"the_page": {
			"commodities is one page of the commodities the station trades, in the file's order, limit at a time",
			fmt.Sprintf("at most %d;", commander.MaxMarketRows),
			"total counts them, and total, page and next_page page through them",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("the description does not say %q", want)
				}
			}
			// The two stretches that state what is not known are each one
			// constant, written once, word for word.
			constant := map[string]string{"mean_price": "meanPriceSentence", "illegal_elsewhere": "illegalElsewhereSentence"}[name]
			if constant == "" {
				return
			}
			got, want := statetools.CurrentMarketSentences[constant], wantCurrentMarketSentences[constant]
			if got != want {
				t.Errorf("%s = %q\nwant %q", constant, got, want)
			}
			if n := strings.Count(tool.Description, want); n != 1 {
				t.Errorf("the description holds %s %d times, want once", constant, n)
			}
		})
	}
	if len(statetools.CurrentMarketSentences) != len(wantCurrentMarketSentences) {
		t.Errorf("the constants are %v, want %d", slices.Sorted(maps.Keys(statetools.CurrentMarketSentences)), len(wantCurrentMarketSentences))
	}

	t.Run("schema_texts", func(t *testing.T) {
		for _, c := range []struct {
			path  []string
			wants []string
		}{
			{[]string{"commodities", "[]", "mean_price_cr"}, []string{
				"the game's meanprice for one unit, in credits", "no documentation explains it",
				"in one check in the game, on 2026-12-13, it matched the galactic average the market screen shows on six rows of one market",
			}},
			{[]string{"commodities", "[]", "illegal_elsewhere"}, []string{
				"the game's illegalelsewhere", "a key no documentation names, whose meaning is not known",
				"illegal somewhere other than this station", "it does not say whether the commodity is legal here",
			}},
			{[]string{"commodities", "[]", "demand"}, []string{"a commodity the station has in stock has been seen with a demand of 1"}},
			{[]string{"commodities", "[]", "buy_price_cr"}, []string{"the price the player pays the station for one unit, in credits"}},
			{[]string{"commodities", "[]", "sell_price_cr"}, []string{"the price the station pays the player for one unit, in credits"}},
			{[]string{"commodities", "[]", "code"}, []string{"in lower case"}},
			{[]string{"commodities", "[]", "name"}, []string{"the code when it wrote none"}},
			{[]string{"market_as_of"}, []string{"opens a commodity market"}},
			{[]string{"player_at_this_station"}, []string{"docked at, or on foot in", "judged by the station's market id and never by its name"}},
			{[]string{"not_traded"}, []string{"does not trade", "0 included"}},
		} {
			text := strings.ToLower(schemaTextAt(t, tool.OutputSchema, c.path...))
			for _, want := range c.wants {
				if !strings.Contains(text, want) {
					t.Errorf("the schema text of %s %q does not say %q", strings.Join(c.path, "."), text, want)
				}
			}
		}
		page, ok := pageText(t, tool)
		if !ok || page != "Which page of commodities, from 0. "+keepLimitSentence {
			t.Errorf("the text of page = %q", page)
		}
	})

	t.Run("never_says_what_no_source_says", func(t *testing.T) {
		texts := []string{tool.Description}
		for _, schema := range []any{tool.InputSchema, tool.OutputSchema} {
			b, err := json.Marshal(schema)
			if err != nil {
				t.Fatalf("marshal schema: %v", err)
			}
			texts = append(texts, string(b))
		}
		// Every not_known text the tool can give.
		var views []commander.MarketView
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			views = append(views, marketNotKnown(k))
		}
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet, commander.MarketIDNotGiven} {
			v := marketView(theMarketRows()...)
			v.Market.PlayerAtStationKnown = k
			views = append(views, v)
		}
		for _, v := range views {
			_, got := marketAnswer(t, v, map[string]any{})
			for _, e := range notKnownEntries(t, got) {
				texts = append(texts, fmt.Sprint(e["why"]), fmt.Sprint(e["how_to_get_it"]))
			}
		}
		for _, text := range texts {
			for _, word := range neverSaid {
				if strings.Contains(strings.ToLower(text), word) {
					t.Errorf("a text of the tool says %q: %q", word, text)
				}
			}
		}
	})

	t.Run("description_is_ascii", func(t *testing.T) {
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

// schemaOfCurrentMarket checks that the page's limits and default are
// commander's, and that the schema refuses what it limits before the tracker
// is asked.
func schemaOfCurrentMarket(t *testing.T) {
	fake := &fakeTracker{market: marketView(theMarketRows()...)}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, currentMarket).InputSchema).Properties
	limit := props["limit"]
	if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != commander.MaxMarketRows {
		t.Errorf("limit minimum, maximum = %v, %v; want 1, %d", limit.Minimum, limit.Maximum, commander.MaxMarketRows)
	}
	if limit.Default != float64(commander.DefaultMarketRows) {
		t.Errorf("limit default = %v, want %d", limit.Default, commander.DefaultMarketRows)
	}
	page := props["page"]
	if page.Minimum == nil || *page.Minimum != 0 || page.Default != 0.0 {
		t.Errorf("page minimum, default = %v, %v; want 0, 0", page.Minimum, page.Default)
	}
	if len(props) != 2 {
		t.Errorf("the schema has %d properties, want limit and page", len(props))
	}
	refusedUnasked(t, cs, fake, currentMarket, []map[string]any{
		{"limit": commander.MaxMarketRows + 1}, {"limit": 0}, {"page": -1}, {"limit": "ten"},
	})
}

// currentMarketDescriptionRules checks what current_market's description
// must say. TestCurrentMarketTexts holds each statement in full.
func currentMarketDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{market: marketView(theMarketRows()...)}, currentMarket,
		"Reports the commodity market the player last opened in Elite Dangerous",
		"price the player pays", "the stock and the demand", // what it reports
		"market.json file and journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"last one opened, whatever station it is of", "market id", "meanprice", "illegalelsewhere", "not_traded",
		"total counts them, and total, page and next_page",
		"as_of is the time of the newest journal line",
	)
}

// largestCurrentMarket is a page of MaxMarketRows commodities with more past
// it, every name, code and category 60 characters, every figure 999,999,999,
// every flag given, the station, its type and the system 60 characters each,
// and every warning given.
func largestCurrentMarket(t *testing.T) {
	var rows []commander.MarketRow
	for i := range commander.MaxMarketRows + 1 {
		code := longText(57) + fmt.Sprintf("%03d", i)
		rows = append(rows, commodity(code, longText(60), longText(60), longText(60),
			999999999, 999999999, 999999999, 999999999, 999999999, 999999999, 999999999, false, false, false, false))
	}
	v := marketView(rows...)
	v.Market.Station, v.Market.StationType, v.Market.System = commander.Some(longText(60)), commander.Some(longText(60)), commander.Some(longText(60))
	v.Market.NotTraded = 999999999
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := marketAnswer(t, v, map[string]any{"limit": commander.MaxMarketRows})
	list := rowsOf(t, got, "commodities")
	if len(list) != commander.MaxMarketRows || got["next_page"] == nil {
		t.Fatalf("the answer lists %d commodities, next_page %v; want %d and more", len(list), got["next_page"], commander.MaxMarketRows)
	}
	for _, r := range list {
		if len(r) != 14 {
			t.Fatalf("a commodity has %d properties, want all 14: %v", len(r), r)
		}
	}
	for _, k := range append([]string{"player_at_this_station"}, marketKnownKeys...) {
		if _, ok := got[k]; !ok {
			t.Fatalf("the answer lacks %s, so it is not the largest", k)
		}
	}
	if len(warningsOf(t, got)) != len(largestWarnings()) {
		t.Fatalf("the answer has %d warnings, want every one", len(warningsOf(t, got)))
	}
	fitsBudget(t, text)
}

// currentMarketFields are the property paths current_market may answer with.
var currentMarketFields = append([]string{
	"station", "station_type", "system", "market_as_of", "player_at_this_station", "total", "not_traded", "page", "next_page",
	"commodities", "commodities[]", "commodities[].name", "commodities[].code", "commodities[].category",
	"commodities[].buy_price_cr", "commodities[].sell_price_cr", "commodities[].mean_price_cr",
	"commodities[].stock", "commodities[].demand", "commodities[].stock_bracket", "commodities[].demand_bracket",
	"commodities[].producer", "commodities[].consumer", "commodities[].rare", "commodities[].illegal_elsewhere",
}, envelopeFields...)

// onlyListedCurrentMarket fills a view of the market with a marker in every
// text it can hold, and checks that the answer holds only current_market's
// fields, each marker only where its field goes, and no code of a category
// whose text the file gives.
func onlyListedCurrentMarket(t *testing.T) {
	row := commodity("M-code", "M-name", "M-categorycode", "M-category", 9101, 9102, 9103, 9104, 9105, 9106, 9107, true, true, true, true)
	v := marketView(row, row)
	v.Market.Station, v.Market.StationType, v.Market.System = commander.Some("M-station"), commander.Some("M-kindofstation"), commander.Some("M-system")
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v.Market), "Market")

	text, got := marketAnswer(t, v, map[string]any{"limit": 1})
	onlyListed(t, text, got, currentMarketFields, map[string]string{
		"M-code": "commodities[].code", "M-name": "commodities[].name", "M-category": "commodities[].category",
		"M-station": "station", "M-kindofstation": "station_type", "M-system": "system",
	})
	if strings.Contains(text, "M-categorycode") {
		t.Errorf("the answer holds the category's code, which the category's text takes the place of")
	}
	reached := leaves(got, "")
	for _, path := range currentMarketFields {
		if slices.Contains(envelopeFields, path) {
			continue
		}
		if _, ok := reached[path]; !ok {
			t.Errorf("the answer has no %s: the test no longer reaches every field", path)
		}
	}
	for _, figure := range []string{"9101", "9102", "9103", "9104", "9105", "9106", "9107"} {
		if !strings.Contains(text, figure) {
			t.Errorf("the answer does not hold %s: the test no longer reaches every figure", figure)
		}
	}
}
