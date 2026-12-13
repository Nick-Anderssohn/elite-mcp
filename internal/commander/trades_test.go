package commander

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"
)

// The tests of the trade log: the ledger the state keeps (contract 2.1 to
// 2.4 of the plan of cycle 40), the marks, the filter and the sums
// (contract 2.5 and 2.6), and the question (contract 2.7). Every name, id
// and figure is made up.

// The made-up markets and governments of the trade tests.
const (
	tradeMarket   = MarketID(4000000001)
	tradeMarket2  = MarketID(4000000002)
	tradeStation  = "Made Up Port"
	tradeStation2 = "Made Up Dock"
	democracy     = "Democracy"
	criminal      = "Criminal"
)

// traderLogin returns a login block's first lines for the commander pilot,
// with no place.
func traderLogin(minutes int) []Event {
	return []Event{login(minutes, pilot, pilotFID), loadedShip(minutes, pilot, pilotFID, 1000)}
}

// arrivedIn returns a Jumped to a system with an address of its own and a
// security, none when security is empty.
func arrivedIn(minutes int, system string, address SystemAddress, security string) Jumped {
	j := Jumped{Stamp: st(minutes), System: system, Address: address, Body: Some(system), BodyType: Some("Star")}
	if security != "" {
		j.Politics.Security = Some(security)
	}
	return j
}

// dockedAtMarket returns a Docked at a station of a market, with a
// government, none when government is empty.
func dockedAtMarket(minutes int, station string, market MarketID, government string) Docked {
	d := Docked{Stamp: st(minutes), StationName: station, StationType: Some("Orbis"), MarketID: Some(market)}
	if government != "" {
		d.StationGovernment = Some(government)
	}
	return d
}

// buyAt returns a CommodityBought of a code at a market, count at price.
func buyAt(minutes int, code string, count, price int64, market MarketID) CommodityBought {
	return CommodityBought{Stamp: st(minutes), Code: code, Count: count, Price: price, Total: count * price, MarketID: Some(market)}
}

// sellAt returns a CommoditySold of a code at a market, count at price, with
// an average price paid and no mark.
func sellAt(minutes int, code string, count, price, avg int64, market MarketID) CommoditySold {
	return CommoditySold{Stamp: st(minutes), Code: code, Count: count, Price: price, Total: count * price,
		AvgPricePaid: avg, MarketID: Some(market)}
}

// tradesOf returns the trades of a state, which must be known.
func tradesOf(t *testing.T, s *State) []MarketTrade {
	t.Helper()
	m := s.Trades()
	if m.Known != KnownYes {
		t.Fatalf("the trades are %v, want known", m.Known)
	}
	return m.Trades
}

// onlyTrade returns the one trade of a state.
func onlyTrade(t *testing.T, s *State) MarketTrade {
	t.Helper()
	ts := tradesOf(t, s)
	if len(ts) != 1 {
		t.Fatalf("%d trades, want 1: %+v", len(ts), ts)
	}
	return ts[0]
}

// stationIs fails the test when a trade's station and government are not
// those given, an empty text meaning not given.
func stationIs(t *testing.T, tr MarketTrade, station, government string) {
	t.Helper()
	if want := optOf(station); tr.Station != want {
		t.Errorf("station = %+v, want %+v", tr.Station, want)
	}
	if want := optOf(government); tr.StationGovernment != want {
		t.Errorf("station government = %+v, want %+v", tr.StationGovernment, want)
	}
}

// optOf returns a text as given, or not given when it is empty.
func optOf(s string) Opt[string] {
	if s == "" {
		return Opt[string]{}
	}
	return Some(s)
}

func TestTradeLedger(t *testing.T) {
	t.Run("a_purchase_at_the_station_held", func(t *testing.T) {
		s := applied(append(traderLogin(0), arrivedIn(1, "Sol", 10, "High Security"),
			dockedAtMarket(2, tradeStation, tradeMarket, democracy),
			CommodityBought{Stamp: st(3), Code: "Gold", Name: Some("Gold"), Count: 10, Price: 9000, Total: 90000, MarketID: Some(tradeMarket)})...)
		got := onlyTrade(t, s)
		want := MarketTrade{At: at(3), Kind: TradeBuy, Code: "gold", Name: "Gold", Count: 10, Price: 9000, Total: 90000,
			Station: Some(tradeStation), StationGovernment: Some(democracy), System: Some("Sol"),
			SystemSecurity: Some("High Security"), MarketID: Some(tradeMarket)}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("trade = %+v\nwant %+v", got, want)
		}
		if got.Profit().Given || got.NotBought() {
			t.Errorf("a purchase has a profit %+v or is not bought %v", got.Profit(), got.NotBought())
		}
	})
	t.Run("station_of_a_docked_location", func(t *testing.T) {
		s := applied(append(traderLogin(0),
			Located{Stamp: st(1), System: "Sol", Address: 10, Body: Some(tradeStation), BodyType: Some("Station"), Docked: Some(true),
				StationName: Some(tradeStation), StationType: Some("Orbis"), MarketID: Some(tradeMarket),
				StationGovernment: Some(democracy), OnFoot: Some(false)},
			buyAt(2, "gold", 1, 10, tradeMarket))...)
		stationIs(t, onlyTrade(t, s), tradeStation, democracy)
	})
	t.Run("station_of_a_docked_carrier_jump", func(t *testing.T) {
		s := applied(append(traderLogin(0), arrivedIn(1, "Sol", 10, ""),
			CarrierJumped{Stamp: st(2), System: "Lave", Address: 20, Body: Some("Lave"), BodyType: Some("Star"), Docked: Some(true),
				StationName: Some("K7Q-BQL"), StationType: Some("FleetCarrier"), MarketID: Some(tradeMarket2),
				StationGovernment: Some("Private Ownership")},
			buyAt(3, "gold", 1, 10, tradeMarket2))...)
		got := onlyTrade(t, s)
		stationIs(t, got, "K7Q-BQL", "Private Ownership")
		if got.System != Some("Lave") {
			t.Errorf("system = %+v, want the carrier's new system", got.System)
		}
	})
	t.Run("station_of_a_disembark_on_a_station", func(t *testing.T) {
		s := applied(append(traderLogin(0),
			dockedAtMarket(1, tradeStation, tradeMarket, democracy), Undocked{Stamp: st(2)},
			Disembarked{Stamp: st(3), OnStation: Some(true), StationName: Some(tradeStation), MarketID: Some(tradeMarket)},
			buyAt(4, "gold", 1, 10, tradeMarket))...)
		stationIs(t, onlyTrade(t, s), tradeStation, democracy)
	})
	t.Run("another_market_has_no_station", func(t *testing.T) {
		s := applied(append(traderLogin(0), arrivedIn(1, "Sol", 10, "High Security"),
			dockedAtMarket(2, tradeStation, tradeMarket, democracy),
			buyAt(3, "gold", 1, 10, tradeMarket2))...)
		got := onlyTrade(t, s)
		stationIs(t, got, "", "")
		if got.System != Some("Sol") || got.SystemSecurity != Some("High Security") || got.MarketID != Some(tradeMarket2) {
			t.Errorf("system %+v, security %+v, market %+v; want them kept without the station", got.System, got.SystemSecurity, got.MarketID)
		}
	})
	t.Run("no_market_has_no_station", func(t *testing.T) {
		e := buyAt(3, "gold", 1, 10, tradeMarket)
		e.MarketID = Opt[MarketID]{}
		s := applied(append(traderLogin(0), dockedAtMarket(2, tradeStation, tradeMarket, democracy), e)...)
		stationIs(t, onlyTrade(t, s), "", "")
		// Nor a station held with no market.
		s = applied(append(traderLogin(0), Docked{Stamp: st(2), StationName: tradeStation},
			buyAt(3, "gold", 1, 10, tradeMarket))...)
		stationIs(t, onlyTrade(t, s), "", "")
	})
	t.Run("undocked_has_no_station", func(t *testing.T) {
		s := applied(append(traderLogin(0), arrivedIn(1, "Sol", 10, ""),
			dockedAtMarket(2, tradeStation, tradeMarket, democracy), Undocked{Stamp: st(3)},
			buyAt(4, "gold", 1, 10, tradeMarket))...)
		got := onlyTrade(t, s)
		stationIs(t, got, "", "")
		if got.System != Some("Sol") {
			t.Errorf("system = %+v, want Sol", got.System)
		}
	})
	t.Run("government_as_last_given_for_the_market", func(t *testing.T) {
		s := applied(
			// Given before any login: a game fact, kept for no commander.
			dockedAtMarket(0, tradeStation, tradeMarket, democracy),
			login(1, pilot, pilotFID),
			// A login docked there with no government changes nothing.
			Located{Stamp: st(2), System: "Sol", Address: 10, Docked: Some(true), StationName: Some(tradeStation), MarketID: Some(tradeMarket)},
			buyAt(3, "gold", 1, 10, tradeMarket),
			// A blank government changes nothing, nor one of another market.
			dockedAtMarket(4, tradeStation, tradeMarket, "  "),
			CarrierJumped{Stamp: st(5), System: "Sol", Address: 10, MarketID: Some(tradeMarket2), StationGovernment: Some(criminal)},
			buyAt(6, "gold", 1, 10, tradeMarket),
			// A login docked there with one sets it.
			Located{Stamp: st(7), System: "Sol", Address: 10, Docked: Some(true), StationName: Some(tradeStation),
				MarketID: Some(tradeMarket), StationGovernment: Some("Corporate")},
			buyAt(8, "gold", 1, 10, tradeMarket),
		)
		ts := tradesOf(t, s)
		if len(ts) != 3 {
			t.Fatalf("%d trades, want 3", len(ts))
		}
		stationIs(t, ts[2], tradeStation, democracy)
		stationIs(t, ts[1], tradeStation, democracy)
		stationIs(t, ts[0], tradeStation, "Corporate")
		// A station with no government kept has none.
		s = applied(append(traderLogin(0), dockedAtMarket(1, tradeStation, tradeMarket, ""), buyAt(2, "gold", 1, 10, tradeMarket))...)
		stationIs(t, onlyTrade(t, s), tradeStation, "")
	})
	t.Run("government_of_then_not_of_now", func(t *testing.T) {
		s := applied(append(traderLogin(0),
			dockedAtMarket(1, tradeStation, tradeMarket, "Anarchy"), sellAt(2, "gold", 1, 10, 5, tradeMarket),
			Undocked{Stamp: st(3)},
			dockedAtMarket(4, tradeStation, tradeMarket, criminal), sellAt(5, "gold", 1, 10, 5, tradeMarket))...)
		ts := tradesOf(t, s)
		if len(ts) != 2 {
			t.Fatalf("%d trades, want 2", len(ts))
		}
		stationIs(t, ts[1], tradeStation, "Anarchy")
		stationIs(t, ts[0], tradeStation, criminal)
	})
	t.Run("no_government_without_the_station", func(t *testing.T) {
		s := applied(append(traderLogin(0),
			dockedAtMarket(1, tradeStation, tradeMarket, democracy), Undocked{Stamp: st(2)},
			dockedAtMarket(3, tradeStation2, tradeMarket2, ""),
			buyAt(4, "gold", 1, 10, tradeMarket))...)
		stationIs(t, onlyTrade(t, s), "", "")
	})
	t.Run("system_and_security_of_the_last_place_line", func(t *testing.T) {
		s := applied(append(traderLogin(0), arrivedIn(1, "Lave", 20, "Low Security"),
			dockedAtMarket(2, tradeStation, tradeMarket, ""), buyAt(3, "gold", 1, 10, tradeMarket),
			Undocked{Stamp: st(4)},
			// A place line with no security: none is held after it.
			arrivedIn(5, "Alpha Centauri", 30, ""), buyAt(6, "gold", 1, 10, tradeMarket),
			arrivedIn(7, "Sol", 10, "High Security"))...)
		ts := tradesOf(t, s)
		if len(ts) != 2 {
			t.Fatalf("%d trades, want 2", len(ts))
		}
		if ts[1].System != Some("Lave") || ts[1].SystemSecurity != Some("Low Security") {
			t.Errorf("first trade: system %+v, security %+v; want Lave, Low Security, as of its line", ts[1].System, ts[1].SystemSecurity)
		}
		if ts[0].System != Some("Alpha Centauri") || ts[0].SystemSecurity.Given {
			t.Errorf("second trade: system %+v, security %+v; want Alpha Centauri and none", ts[0].System, ts[0].SystemSecurity)
		}
	})
	t.Run("before_any_place_line", func(t *testing.T) {
		got := onlyTrade(t, applied(append(traderLogin(0), buyAt(1, "gold", 1, 10, tradeMarket))...))
		if got.System.Given || got.SystemSecurity.Given || got.Station.Given || got.StationGovernment.Given {
			t.Errorf("trade = %+v, want no system, security, station or government", got)
		}
	})
	t.Run("a_mark_left_out_is_false", func(t *testing.T) {
		got := onlyTrade(t, applied(append(traderLogin(0), sellAt(1, "gold", 1, 10, 5, tradeMarket))...))
		if got.BlackMarket || got.Stolen || got.Illegal {
			t.Errorf("marks = %v %v %v, want all false", got.BlackMarket, got.Stolen, got.Illegal)
		}
		e := sellAt(1, "gold", 1, 10, 5, tradeMarket)
		e.BlackMarket, e.Illegal = Some(true), Some(true)
		got = onlyTrade(t, applied(append(traderLogin(0), e)...))
		if !got.BlackMarket || got.Stolen || !got.Illegal {
			t.Errorf("marks = %v %v %v, want true false true", got.BlackMarket, got.Stolen, got.Illegal)
		}
	})
	t.Run("a_mark_given_false_is_false", func(t *testing.T) {
		e := sellAt(1, "gold", 1, 10, 5, tradeMarket)
		e.BlackMarket, e.Stolen, e.Illegal = Some(false), Some(false), Some(false)
		got := onlyTrade(t, applied(append(traderLogin(0), e)...))
		if got.BlackMarket || got.Stolen || got.Illegal {
			t.Errorf("marks = %v %v %v, want all false", got.BlackMarket, got.Stolen, got.Illegal)
		}
	})
	t.Run("name_is_the_latest_given", func(t *testing.T) {
		b := buyAt(1, "Gold", 1, 10, tradeMarket)
		b.Name = Some("Gold")
		sold := sellAt(2, "$gold_name;", 1, 10, 5, tradeMarket)
		sold.Name = Some("Gold Bars")
		blankName := buyAt(3, "gold", 1, 10, tradeMarket)
		blankName.Name = Some(" ")
		s := applied(append(traderLogin(0), b, sold, blankName, buyAt(4, "silver", 1, 10, tradeMarket))...)
		ts := tradesOf(t, s)
		for _, tr := range ts[1:] {
			if tr.Code != "gold" || tr.Name != "Gold Bars" {
				t.Errorf("trade at %v: code %q, name %q; want gold and the latest name given", tr.At, tr.Code, tr.Name)
			}
		}
		if ts[0].Name != "silver" {
			t.Errorf("a code never named: name %q, want the code", ts[0].Name)
		}
	})
	t.Run("newest_first", func(t *testing.T) {
		first, second := buyAt(20, "gold", 1, 10, tradeMarket), buyAt(20, "gold", 2, 10, tradeMarket)
		s := applied(append(traderLogin(0), buyAt(10, "gold", 3, 10, tradeMarket), first, second,
			buyAt(15, "gold", 4, 10, tradeMarket))...)
		var counts []int64
		for _, tr := range tradesOf(t, s) {
			counts = append(counts, tr.Count)
		}
		if want := []int64{2, 1, 4, 3}; !slices.Equal(counts, want) {
			t.Errorf("counts in order %v, want %v: newest first, the later line first", counts, want)
		}
	})
	t.Run("another_commander", func(t *testing.T) {
		s := applied(append(traderLogin(0), buyAt(1, "gold", 1, 10, tradeMarket),
			login(2, other, otherFID), buyAt(3, "silver", 1, 10, tradeMarket))...)
		if got := onlyTrade(t, s); got.Code != "silver" {
			t.Errorf("the other commander's trade = %+v, want theirs alone", got)
		}
		s.Apply(login(4, pilot, pilotFID))
		if got := onlyTrade(t, s); got.Code != "gold" {
			t.Errorf("back to the first commander: %+v, want their own trade", got)
		}
	})
	t.Run("not_known_without_a_commander", func(t *testing.T) {
		if got := NewState().Trades(); got.Known != NotInJournals || got.Trades != nil {
			t.Errorf("no commander: %+v, want not in the journals and nothing else", got)
		}
		named := buyAt(0, "gold", 1, 10, tradeMarket)
		named.Name = Some("Gold")
		s := applied(named, login(1, pilot, pilotFID), buyAt(2, "gold", 1, 10, tradeMarket))
		if got := onlyTrade(t, s); got.Name != "gold" {
			t.Errorf("a trade before any login kept its name %q; it changes nothing", got.Name)
		}
	})
	t.Run("counts_from", func(t *testing.T) {
		src := source(file(-3, append(traderLogin(-3*1440), buyAt(-3*1440+1, "gold", 1, 10, tradeMarket))...),
			file(0, traderLogin(0)...))
		v := tradesFrom(t, track(src))
		m := v.MarketTrades
		if m.CountsFromReason != CrimesCountFromOldestJournal || !m.CountsFrom.Equal(t0.AddDate(0, 0, -3)) {
			t.Errorf("counts from %v, %v; want the oldest file's start %v", m.CountsFrom, m.CountsFromReason, t0.AddDate(0, 0, -3))
		}
		if len(m.Trades) != 1 {
			t.Errorf("%d trades, want the one of the older file", len(m.Trades))
		}
		if got := applied(traderLogin(0)...).Trades(); !got.CountsFrom.IsZero() || got.Trades == nil || len(got.Trades) != 0 {
			t.Errorf("no header gave a start: %+v, want counts from zero and an empty list", got)
		}
	})
}

func TestTradeMarks(t *testing.T) {
	want := []TradeMark{"smuggled", "black_market", "stolen", "illegal"}
	got := AllTradeMarks()
	if !slices.Equal(got, want) {
		t.Errorf("AllTradeMarks() = %v, want %v", got, want)
	}
	got[0] = "changed"
	if AllTradeMarks()[0] != TradeMarkSmuggled {
		t.Error("AllTradeMarks shares its slice")
	}
	sale := MarketTrade{Kind: TradeSell, BlackMarket: true}
	for _, m := range []TradeMark{"", "smuggle", "BLACK_MARKET"} {
		if sale.marked(m) {
			t.Errorf("a mark not in the list, %q, is carried", m)
		}
	}
}

// mtBuy returns a purchase of a code, count at price, its name the code.
func mtBuy(minutes int, code string, count, price int64) MarketTrade {
	return MarketTrade{At: at(minutes), Kind: TradeBuy, Code: code, Name: code, Count: count, Price: price, Total: count * price}
}

// mtSell returns a sale of a code, count at price, with an average price
// paid, its name the code, at no market.
func mtSell(minutes int, code string, count, price, avg int64) MarketTrade {
	return MarketTrade{At: at(minutes), Kind: TradeSell, Code: code, Name: code, Count: count, Price: price, Total: count * price, AvgPricePaid: avg}
}

// withMarks returns a trade with its three marks set as given.
func withMarks(t MarketTrade, blackMarket, stolen, illegal bool) MarketTrade {
	t.BlackMarket, t.Stolen, t.Illegal = blackMarket, stolen, illegal
	return t
}

// atMarket returns a trade at a market, at a station when one is given.
func atMarket(t MarketTrade, market MarketID, station string) MarketTrade {
	t.MarketID = Some(market)
	t.Station = optOf(station)
	return t
}

// known returns trades as a known ledger, in the order given.
func known(trades ...MarketTrade) MarketTrades {
	return MarketTrades{Known: KnownYes, Trades: trades}
}

// tradeCodesOf returns the codes of trades, in order.
func tradeCodesOf(ts []MarketTrade) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Code
	}
	return out
}

func TestSummariseTrades(t *testing.T) {
	// mixed are a purchase and a sale of gold, a sale of goods not bought and
	// a purchase of narcotics, newest first.
	mixed := known(
		mtBuy(40, "basicnarcotics", 8, 20),
		mtSell(30, "personalweapons", 3, 40, 0),
		mtSell(20, "gold", 10, 150, 100),
		mtBuy(10, "gold", 10, 100),
	)

	t.Run("totals", func(t *testing.T) {
		got := SummariseTrades(mixed, TradeFilter{})
		want := TradeTotals{Trades: 4, Buys: 2, Sales: 2, BoughtT: 18, Cost: 1160, SoldT: 10, Revenue: 1500, Profit: 500,
			SoldNotBoughtT: 3, RevenueNotBought: 120}
		if got.Totals != want {
			t.Errorf("totals = %+v\nwant %+v", got.Totals, want)
		}
		if !reflect.DeepEqual(got.Trades, mixed.Trades) {
			t.Errorf("trades = %v, want every trade, newest first", tradeCodesOf(got.Trades))
		}
	})
	t.Run("profit_of_goods_bought", func(t *testing.T) {
		sale := mtSell(1, "gold", 4, 250, 300)
		sale.Total = 1000 // the line's total, not count times price
		if got := sale.Profit(); got != Some(int64(-200)) {
			t.Errorf("profit = %+v, want 1000 - 300*4 = -200", got)
		}
		if sale.NotBought() {
			t.Error("a sale of goods bought is marked not bought")
		}
		got := SummariseTrades(known(sale, mtSell(0, "gold", 1, 50, 20)), TradeFilter{})
		if got.Totals.Profit != -170 || got.Totals.SoldT != 5 || got.Totals.Revenue != 1050 {
			t.Errorf("totals = %+v, want profit -170, 5 t sold for 1050", got.Totals)
		}
	})
	t.Run("goods_not_bought_counted_apart", func(t *testing.T) {
		zero, below := mtSell(2, "personalweapons", 3, 40, 0), mtSell(1, "gold", 2, 100, -5)
		for _, s := range []MarketTrade{zero, below} {
			if s.Profit().Given || !s.NotBought() {
				t.Errorf("average price paid %d: profit %+v, not bought %v; want none and true", s.AvgPricePaid, s.Profit(), s.NotBought())
			}
		}
		got := SummariseTrades(known(zero, below), TradeFilter{})
		want := TradeTotals{Trades: 2, Sales: 2, SoldNotBoughtT: 5, RevenueNotBought: 320}
		if got.Totals != want {
			t.Errorf("totals = %+v\nwant %+v: counted apart, never as profit", got.Totals, want)
		}
	})
	t.Run("cost_takes_nothing_from_profit", func(t *testing.T) {
		got := SummariseTrades(known(mtSell(2, "gold", 4, 150, 100), mtBuy(1, "gold", 10, 100)), TradeFilter{})
		if got.Totals.Profit != 200 || got.Totals.Cost != 1000 || got.Totals.Revenue != 600 {
			t.Errorf("totals = %+v; want profit 200, cost 1000, revenue 600", got.Totals)
		}
	})
	t.Run("per_commodity", func(t *testing.T) {
		named := mixed.Trades[0]
		named.Name = "Narcotics"
		got := SummariseTrades(known(named, mixed.Trades[1], mixed.Trades[2], mixed.Trades[3]), TradeFilter{})
		want := []CommodityTrades{
			{Code: "basicnarcotics", Name: "Narcotics", LastTradedAt: at(40), TradeTotals: TradeTotals{Trades: 1, Buys: 1, BoughtT: 8, Cost: 160}},
			{Code: "personalweapons", Name: "personalweapons", LastTradedAt: at(30), TradeTotals: TradeTotals{Trades: 1, Sales: 1, SoldNotBoughtT: 3, RevenueNotBought: 120}},
			{Code: "gold", Name: "gold", LastTradedAt: at(20), TradeTotals: TradeTotals{Trades: 2, Buys: 1, Sales: 1, BoughtT: 10, Cost: 1000,
				SoldT: 10, Revenue: 1500, Profit: 500}},
		}
		if !reflect.DeepEqual(got.Commodities, want) || got.CommoditiesLeftOut != 0 {
			t.Errorf("commodities = %+v, %d left out\nwant %+v", got.Commodities, got.CommoditiesLeftOut, want)
		}
	})
	t.Run("commodities_newest_first", func(t *testing.T) {
		got := SummariseTrades(known(mtBuy(30, "c", 1, 1), mtBuy(30, "a", 1, 1), mtBuy(20, "b", 1, 1), mtBuy(10, "c", 1, 1)), TradeFilter{})
		var codes []string
		for _, c := range got.Commodities {
			codes = append(codes, c.Code)
		}
		if want := []string{"a", "c", "b"}; !slices.Equal(codes, want) {
			t.Errorf("commodities %v, want %v: by the newest trade, then by code", codes, want)
		}
	})
	t.Run("commodities_left_out", func(t *testing.T) {
		var ts []MarketTrade
		for i := range MaxTradeCommodities + 3 {
			ts = append(ts, mtBuy(1000-i, fmt.Sprintf("c%03d", i), 1, 1))
		}
		got := SummariseTrades(known(ts...), TradeFilter{})
		if len(got.Commodities) != MaxTradeCommodities || got.CommoditiesLeftOut != 3 {
			t.Fatalf("%d commodities, %d left out; want %d and 3", len(got.Commodities), got.CommoditiesLeftOut, MaxTradeCommodities)
		}
		if last := got.Commodities[MaxTradeCommodities-1].Code; last != fmt.Sprintf("c%03d", MaxTradeCommodities-1) {
			t.Errorf("last commodity shown %q: the oldest are left out", last)
		}
		if got.Totals.Trades != MaxTradeCommodities+3 {
			t.Errorf("totals of %d trades, want every trade kept", got.Totals.Trades)
		}
	})
	t.Run("smuggling_prices_latest_by_commodity_and_station", func(t *testing.T) {
		m1, m2 := tradeMarket, tradeMarket2
		got := SummariseTrades(known(
			atMarket(mtSell(30, "gold", 1, 900, 800), m1, tradeStation), // no mark
			withMarks(atMarket(mtSell(25, "gold", 1, 500, 400), m1, tradeStation), true, false, false),
			withMarks(atMarket(mtSell(20, "basicnarcotics", 1, 120, 50), m1, tradeStation), true, false, true),
			withMarks(atMarket(mtSell(15, "basicnarcotics", 1, 110, 50), m2, tradeStation2), false, false, true),
			withMarks(atMarket(mtSell(10, "basicnarcotics", 1, 100, 50), m1, tradeStation), true, false, true),
		), TradeFilter{})
		want := []SmugglingPrice{
			{Code: "gold", Name: "gold", Station: Some(tradeStation), Price: 500, SoldAt: at(25), BlackMarket: true, Sales: 1},
			{Code: "basicnarcotics", Name: "basicnarcotics", Station: Some(tradeStation), Price: 120, SoldAt: at(20), BlackMarket: true, Illegal: true, Sales: 2},
			{Code: "basicnarcotics", Name: "basicnarcotics", Station: Some(tradeStation2), Price: 110, SoldAt: at(15), Illegal: true, Sales: 1},
		}
		if !reflect.DeepEqual(got.SmugglingPrices, want) || got.SmugglingPricesLeftOut != 0 {
			t.Errorf("smuggling prices = %+v\nwant %+v", got.SmugglingPrices, want)
		}
	})
	t.Run("a_stolen_sale_without_black_market_is_smuggling", func(t *testing.T) {
		sale := atMarket(withMarks(mtSell(5, "personalweapons", 3, 4000, 0), false, true, false), tradeMarket, tradeStation)
		sale.StationGovernment, sale.System, sale.SystemSecurity = Some(criminal), Some("Sol"), Some("Medium Criminal")
		got := SummariseTrades(known(sale), TradeFilter{})
		want := []SmugglingPrice{{Code: "personalweapons", Name: "personalweapons", Station: Some(tradeStation),
			StationGovernment: Some(criminal), System: Some("Sol"), SystemSecurity: Some("Medium Criminal"),
			Price: 4000, SoldAt: at(5), Stolen: true, Sales: 1}}
		if !reflect.DeepEqual(got.SmugglingPrices, want) {
			t.Errorf("smuggling prices = %+v\nwant %+v", got.SmugglingPrices, want)
		}
	})
	t.Run("smuggling_counts_sales", func(t *testing.T) {
		var ts []MarketTrade
		for i := range 3 {
			ts = append(ts, withMarks(atMarket(mtSell(10-i, "gold", 1, 10, 5), tradeMarket, tradeStation), false, false, true))
		}
		ts = append(ts, atMarket(mtSell(1, "gold", 1, 10, 5), tradeMarket, tradeStation))
		got := SummariseTrades(known(ts...), TradeFilter{})
		if len(got.SmugglingPrices) != 1 || got.SmugglingPrices[0].Sales != 3 {
			t.Errorf("smuggling prices = %+v, want one row of 3 sales", got.SmugglingPrices)
		}
	})
	t.Run("smuggling_without_a_station", func(t *testing.T) {
		noMarket := withMarks(mtSell(3, "gold", 1, 10, 5), true, false, false)
		got := SummariseTrades(known(
			withMarks(atMarket(mtSell(4, "gold", 1, 20, 5), tradeMarket, ""), true, false, false),
			noMarket,
			withMarks(atMarket(mtSell(2, "gold", 1, 30, 5), tradeMarket, tradeStation), true, false, false),
		), TradeFilter{})
		if len(got.SmugglingPrices) != 2 {
			t.Fatalf("smuggling prices = %+v, want two rows: one of the market, one of no market", got.SmugglingPrices)
		}
		if p := got.SmugglingPrices[0]; p.Station.Given || p.Price != 20 || p.Sales != 2 {
			t.Errorf("the market's row = %+v, want its newest sale, with no station, of 2 sales", p)
		}
		if p := got.SmugglingPrices[1]; p.Station.Given || p.Price != 10 || p.Sales != 1 {
			t.Errorf("the row of no market = %+v, want a row of its own", p)
		}
	})
	t.Run("smuggling_prices_left_out", func(t *testing.T) {
		var ts []MarketTrade
		for i := range MaxSmugglingPrices + 3 {
			ts = append(ts, withMarks(atMarket(mtSell(1000-i, "gold", 1, 10, 5), MarketID(5000+i), ""), true, false, false))
		}
		got := SummariseTrades(known(ts...), TradeFilter{})
		if len(got.SmugglingPrices) != MaxSmugglingPrices || got.SmugglingPricesLeftOut != 3 {
			t.Errorf("%d smuggling prices, %d left out; want %d and 3", len(got.SmugglingPrices), got.SmugglingPricesLeftOut, MaxSmugglingPrices)
		}
		if got.SmugglingPrices[0].SoldAt != at(1000) {
			t.Errorf("first row sold at %v, want the newest", got.SmugglingPrices[0].SoldAt)
		}
	})
	t.Run("since", func(t *testing.T) {
		got := SummariseTrades(mixed, TradeFilter{Since: at(20)})
		if want := []string{"basicnarcotics", "personalweapons", "gold"}; !slices.Equal(tradeCodesOf(got.Trades), want) {
			t.Errorf("trades %v, want %v: at or after the time", tradeCodesOf(got.Trades), want)
		}
		if got.Totals.Trades != 3 || got.Totals.Cost != 160 || len(got.Commodities) != 3 {
			t.Errorf("totals %+v, %d commodities; want those of the trades kept", got.Totals, len(got.Commodities))
		}
		if got := SummariseTrades(mixed, TradeFilter{Since: at(41)}); len(got.Trades) != 0 || got.Totals != (TradeTotals{}) {
			t.Errorf("a time after the newest trade: %+v, want nothing kept", got)
		}
	})
	narcotics := func() MarketTrades {
		named := mtBuy(3, "basicnarcotics", 8, 20)
		named.Name = "Narcotics"
		unnamed := mtSell(2, "basicnarcotics", 4, 50, 20) // its name is the code's
		return known(named, unnamed, mtBuy(1, "battleweapons", 1, 1))
	}
	t.Run("commodity_by_code", func(t *testing.T) {
		got := SummariseTrades(narcotics(), TradeFilter{Commodity: "basicnarcotics"})
		if len(got.Trades) != 2 {
			t.Errorf("trades %v, want both narcotics trades", tradeCodesOf(got.Trades))
		}
	})
	t.Run("commodity_by_name", func(t *testing.T) {
		got := SummariseTrades(narcotics(), TradeFilter{Commodity: "Narcotics"})
		if want := []string{"basicnarcotics"}; !slices.Equal(tradeCodesOf(got.Trades), want) {
			t.Errorf("trades %v, want the one named Narcotics", tradeCodesOf(got.Trades))
		}
	})
	t.Run("commodity_ignores_case_spaces_and_punctuation", func(t *testing.T) {
		for _, c := range []struct {
			commodity string
			trades    int
		}{
			{" BASIC-narcotics ", 2},
			{"nar.cot ics", 1},
			{"Battle Weapons", 1},
			{"battle_weapons!", 1},
			{"narcotic", 0},
			{"---", 0},
		} {
			if got := SummariseTrades(narcotics(), TradeFilter{Commodity: c.commodity}); len(got.Trades) != c.trades {
				t.Errorf("commodity %q kept %d trades, want %d", c.commodity, len(got.Trades), c.trades)
			}
		}
	})
	marks := known(
		withMarks(mtSell(6, "a", 1, 1, 1), true, false, false),
		withMarks(mtSell(5, "b", 1, 1, 1), false, true, false),
		withMarks(mtSell(4, "c", 1, 1, 1), false, false, true),
		withMarks(mtSell(3, "d", 1, 1, 1), true, true, true),
		mtSell(2, "e", 1, 1, 1),
		mtBuy(1, "f", 1, 1),
	)
	for _, c := range []struct {
		name  string
		mark  TradeMark
		codes []string
	}{
		{"only_smuggled", TradeMarkSmuggled, []string{"a", "b", "c", "d"}},
		{"only_black_market", TradeMarkBlackMarket, []string{"a", "d"}},
		{"only_stolen", TradeMarkStolen, []string{"b", "d"}},
		{"only_illegal", TradeMarkIllegal, []string{"c", "d"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := SummariseTrades(marks, TradeFilter{Only: c.mark})
			if !slices.Equal(tradeCodesOf(got.Trades), c.codes) || got.Totals.Trades != len(c.codes) || got.Totals.Buys != 0 {
				t.Errorf("trades %v, totals %+v; want %v and no purchase", tradeCodesOf(got.Trades), got.Totals, c.codes)
			}
		})
	}
	t.Run("a_mark_keeps_no_purchase", func(t *testing.T) {
		// A purchase built with marks still carries none.
		buy := withMarks(mtBuy(1, "gold", 1, 1), true, true, true)
		for _, m := range AllTradeMarks() {
			if got := SummariseTrades(known(buy), TradeFilter{Only: m}); len(got.Trades) != 0 {
				t.Errorf("only %s kept a purchase", m)
			}
		}
		if got := SummariseTrades(known(buy), TradeFilter{}); len(got.SmugglingPrices) != 0 {
			t.Errorf("a purchase is a smuggling price: %+v", got.SmugglingPrices)
		}
	})
	t.Run("filters_together", func(t *testing.T) {
		m := known(
			withMarks(mtSell(30, "gold", 1, 1, 1), true, false, false),
			withMarks(mtSell(25, "silver", 1, 1, 1), true, false, false),
			mtSell(20, "gold", 1, 1, 1),
			withMarks(mtSell(10, "gold", 1, 1, 1), true, false, false),
		)
		got := SummariseTrades(m, TradeFilter{Since: at(15), Commodity: "GOLD", Only: TradeMarkBlackMarket})
		if len(got.Trades) != 1 || got.Trades[0].At != at(30) {
			t.Errorf("trades %+v, want the one sale that every filter keeps", got.Trades)
		}
	})
	t.Run("sums_never_wrap", func(t *testing.T) {
		big := mtBuy(3, "gold", math.MaxInt64, 1)
		big.Total = math.MaxInt64
		got := SummariseTrades(known(big, big), TradeFilter{})
		if got.Totals.BoughtT != math.MaxInt64 || got.Totals.Cost != math.MaxInt64 {
			t.Errorf("totals %+v, want held at the largest value", got.Totals)
		}
		low := mtSell(2, "gold", 1, 1, 1)
		low.Total = math.MinInt64
		got = SummariseTrades(known(low, low), TradeFilter{})
		if got.Totals.Revenue != math.MinInt64 || got.Totals.Profit != math.MinInt64 {
			t.Errorf("totals %+v, want held at the smallest value", got.Totals)
		}
		dear := mtSell(1, "gold", math.MaxInt64, 1, math.MaxInt64)
		dear.Total = -10
		if p := dear.Profit(); p != Some(int64(math.MinInt64)) {
			t.Errorf("profit %+v, want the smallest value: the product is held, then the difference", p)
		}
		cheap := mtSell(1, "gold", math.MinInt64, 1, 2)
		cheap.Total = 0
		if p := cheap.Profit(); p != Some(int64(math.MaxInt64)) {
			t.Errorf("profit %+v, want the largest value", p)
		}
		for _, c := range []struct{ a, b, add, sub, mul int64 }{
			{math.MaxInt64, 1, math.MaxInt64, math.MaxInt64 - 1, math.MaxInt64},
			{math.MinInt64, -1, math.MinInt64, math.MinInt64 + 1, math.MaxInt64},
			{-1, math.MinInt64, math.MinInt64, math.MaxInt64, math.MaxInt64},
			{0, math.MinInt64, math.MinInt64, math.MaxInt64, 0},
			{-2, math.MaxInt64, math.MaxInt64 - 2, math.MinInt64, math.MinInt64},
			{3, -4, -1, 7, -12},
		} {
			if got := addHeld(c.a, c.b); got != c.add {
				t.Errorf("addHeld(%d, %d) = %d, want %d", c.a, c.b, got, c.add)
			}
			if got := subHeld(c.a, c.b); got != c.sub {
				t.Errorf("subHeld(%d, %d) = %d, want %d", c.a, c.b, got, c.sub)
			}
			if got := mulHeld(c.a, c.b); got != c.mul {
				t.Errorf("mulHeld(%d, %d) = %d, want %d", c.a, c.b, got, c.mul)
			}
		}
	})
	t.Run("not_known_gives_nothing", func(t *testing.T) {
		m := mixed
		m.Known = NotInJournals
		if got := SummariseTrades(m, TradeFilter{}); !reflect.DeepEqual(got, TradeSummary{}) {
			t.Errorf("a ledger not known gave %+v, want nothing", got)
		}
	})
	t.Run("arguments_are_not_changed", func(t *testing.T) {
		// Out of time order, so that a sort in place would show.
		m := known(mtBuy(1, "gold", 1, 1), withMarks(mtSell(3, "silver", 1, 1, 1), true, false, false), mtSell(2, "gold", 1, 1, 1))
		before := slices.Clone(m.Trades)
		f := TradeFilter{Commodity: " Gold ", Since: at(0)}
		got := SummariseTrades(m, f)
		if !reflect.DeepEqual(m.Trades, before) || f.Commodity != " Gold " {
			t.Errorf("the trades given were changed: %+v", m.Trades)
		}
		if want := []string{"gold", "gold"}; !slices.Equal(tradeCodesOf(got.Trades), want) || got.Trades[0].At != at(2) {
			t.Errorf("trades %+v, want the two gold trades, newest first", got.Trades)
		}
		got.Trades[0].Code = "changed"
		if m.Trades[2].Code != "gold" {
			t.Error("the summary shares the trades given")
		}
	})
}

// tradesFrom asks a Tracker for Trades and fails the test on an error.
func tradesFrom(t *testing.T, tr *Tracker) TradesView {
	t.Helper()
	v, err := tr.Trades(t.Context())
	if err != nil {
		t.Fatalf("Trades: %v", err)
	}
	return v
}

func TestTradesNeedTheWholeLookBack(t *testing.T) {
	t.Run("reads_every_file_inside_the_look_back", func(t *testing.T) {
		src := source(
			file(-200, append(traderLogin(-200*1440), buyAt(-200*1440+1, "beyond", 1, 1, tradeMarket))...),
			file(-170, append(traderLogin(-170*1440), buyAt(-170*1440+1, "gold", 1, 1, tradeMarket))...),
			file(-10, traderLogin(-10*1440)...),
			file(0, traderLogin(0)...),
		)
		v := tradesFrom(t, track(src))
		if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
			t.Errorf("%d files walked after %d Older calls, want 3 and 3: every file inside the cap, not the one past it", v.Counts.FilesWalked, src.olderCalls)
		}
		m := v.MarketTrades
		if m.Known != KnownYes || len(m.Trades) != 1 || m.Trades[0].Code != "gold" {
			t.Errorf("trades %+v, want the one inside the cap", m.Trades)
		}
		if m.CountsFromReason != CrimesCountFromLookBackLimit || !m.CountsFrom.Equal(t0.AddDate(0, 0, -170)) {
			t.Errorf("counts from %v, %v; want the start of the oldest file inside the cap", m.CountsFrom, m.CountsFromReason)
		}
		if !v.TakenAt.Equal(t0.Add(24 * time.Hour)) {
			t.Errorf("taken at %v, want the Tracker's clock", v.TakenAt)
		}
	})
	t.Run("reads_no_side_file", func(t *testing.T) {
		src := source(file(0, append(traderLogin(0), buyAt(1, "gold", 1, 1, tradeMarket))...))
		tradesFrom(t, track(src))
		if n := src.statusCalls + src.modulePowerCalls + src.routeCalls + src.cargoCalls; n != 0 {
			t.Errorf("the question read a side file %d times", n)
		}
	})
	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		folder := func() *fakeSource {
			return source(
				file(-2, append(traderLogin(-2880), arrivedIn(-2879, "Lave", 20, "Low Security"),
					dockedAtMarket(-2878, tradeStation, tradeMarket, "Anarchy"),
					buyAt(-2877, "gold", 10, 100, tradeMarket),
					withSale(sellAt(-2876, "battleweapons", 4, 90, 70, tradeMarket), true, false, true))...),
				file(-1, append(traderLogin(-1440), Undocked{Stamp: st(-1439)}, arrivedIn(-1438, "Sol", 10, "High Security"),
					dockedAtMarket(-1437, tradeStation2, tradeMarket2, democracy),
					sellAt(-1436, "gold", 10, 150, 100, tradeMarket2))...),
				file(0, append(session(0, pilot, pilotFID, "Sol", 1000), Died{Stamp: st(2)})...),
			)
		}
		asked := map[string]func(t *testing.T, tr *Tracker){
			"status":             func(t *testing.T, tr *Tracker) { status(t, tr) },
			"place":              func(t *testing.T, tr *Tracker) { place(t, tr) },
			"vouchers":           func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
			"fines_and_bounties": func(t *testing.T, tr *Tracker) { finesFrom(t, tr) },
			"trades":             func(t *testing.T, tr *Tracker) { tradesFrom(t, tr) },
		}
		first := tradesFrom(t, track(folder())).MarketTrades
		if len(first.Trades) != 3 || !first.Trades[1].StationGovernment.Given {
			t.Fatalf("the folder's answer is thin: %+v; the test compares too little", first)
		}
		for question, ask := range asked {
			tr := track(folder())
			ask(t, tr)
			if got := tradesFrom(t, tr).MarketTrades; !reflect.DeepEqual(got, first) {
				t.Errorf("after %s: %+v\nwant %+v, as when asked first", question, got, first)
			}
		}
	})
}

// withSale returns a sale with its marks given true or not given, as the
// game writes them.
func withSale(e CommoditySold, blackMarket, stolen, illegal bool) CommoditySold {
	for _, m := range []struct {
		dst *Opt[bool]
		on  bool
	}{{&e.BlackMarket, blackMarket}, {&e.Stolen, stolen}, {&e.Illegal, illegal}} {
		if m.on {
			*m.dst = Some(true)
		}
	}
	return e
}
