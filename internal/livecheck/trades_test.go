package livecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The check of the market trade lines and the station's government: every
// MarketBuy and MarketSell line of a journal folder, and every Docked,
// Location and CarrierJump line that gives a station's government, decoded
// through journal, against the raw lines counted here, from the raw bytes,
// with no decoder, so a decoder that reads nothing cannot pass once the folder
// holds such a line. It also replays the folder through commander.State, the
// one implementation of the rules, one event at a time, and reports what the
// ledger made of the trades.
//
// What it counts is fixed by the plan of cycle 40, contract 7.1, and may not
// change to get a pass:
//
//   - buys and sales: the CommodityBought and CommoditySold events;
//     raw_buys and raw_sales: the raw MarketBuy and MarketSell lines.
//   - named: the trade events that give a display name; raw_named: the raw
//     trade lines whose Type_Localised is a JSON text that is not empty or
//     only spaces.
//   - black_market, stolen and illegal: the sale events that give that mark,
//     and give it true; each raw_ figure: the raw MarketSell lines whose
//     BlackMarket, StolenGoods or IllegalGoods holds JSON true.
//   - not_bought: the sale events whose AvgPricePaid is not above 0;
//     raw_not_bought: the raw MarketSell lines whose AvgPricePaid is a JSON
//     number not above 0.
//   - governments: the Docked, Located and CarrierJumped events that give a
//     government; raw_governments: the raw Docked, Location and CarrierJump
//     lines whose StationGovernment_Localised or StationGovernment is a JSON
//     text that is not empty or only spaces.
//   - From the replay, at its end, of the current commander's trades:
//     station_known and station_not_known, and government_known, those with a
//     station's government.
//
// It passes when each of the eight pairs is equal, so a line the reader drops
// and a value it does not give fail it, and with no trade line at all. The
// three figures of the replay are reported and never asserted: a login on
// foot in a station gives no market, so a trade after it has its station not
// known, and that is the rule, not a fault.
//
// Its line, `live trades:`, holds counts only, and a failure names a figure
// and counts, never a commodity, a station, a system, a price or any other
// value of the folder.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same: no trade line and no line with a
// government was written while the reader read. A taking that is not is taken
// again, at most tradesTries times in all; the last is judged.

// The event names of the trade lines and of the docking line, as the game
// writes them, and the keys the check reads of the raw lines. The names of
// the Location and CarrierJump lines are the politics check's.
const (
	eventMarketBuy  = "MarketBuy"
	eventMarketSell = "MarketSell"
	eventDocked     = "Docked"

	keyTypeLocalised              = "Type_Localised"
	keyBlackMarket                = "BlackMarket"
	keyStolenGoods                = "StolenGoods"
	keyIllegalGoods               = "IllegalGoods"
	keyAvgPricePaid               = "AvgPricePaid"
	keyStationGovernment          = "StationGovernment"
	keyStationGovernmentLocalised = "StationGovernment_Localised"
)

// tradesTries is the most times the folder is taken.
const tradesTries = 3

// tradesCount is what the check found, in counts.
type tradesCount struct {
	Buys            int // CommodityBought events decoded
	RawBuys         int // raw MarketBuy lines
	Sales           int // CommoditySold events decoded
	RawSales        int // raw MarketSell lines
	Named           int // trade events that give a display name
	RawNamed        int // raw trade lines whose Type_Localised holds a text
	BlackMarket     int // sale events that give BlackMarket true
	RawBlackMarket  int // raw MarketSell lines whose BlackMarket is true
	Stolen          int // sale events that give StolenGoods true
	RawStolen       int // raw MarketSell lines whose StolenGoods is true
	Illegal         int // sale events that give IllegalGoods true
	RawIllegal      int // raw MarketSell lines whose IllegalGoods is true
	NotBought       int // sale events whose AvgPricePaid is not above 0
	RawNotBought    int // raw MarketSell lines whose AvgPricePaid is a number not above 0
	Governments     int // Docked, Located and CarrierJumped events that give a government
	RawGovernments  int // raw Docked, Location and CarrierJump lines that hold a government text
	StationKnown    int // the replay's trades whose station is known
	StationNotKnown int // the replay's trades whose station is not known
	GovernmentKnown int // the replay's trades whose station's government is known
}

// String is the one line the check logs. It holds counts only.
func (c tradesCount) String() string {
	return fmt.Sprintf("live trades: buys=%d raw_buys=%d sales=%d raw_sales=%d named=%d raw_named=%d black_market=%d raw_black_market=%d stolen=%d raw_stolen=%d illegal=%d raw_illegal=%d not_bought=%d raw_not_bought=%d governments=%d raw_governments=%d station_known=%d station_not_known=%d government_known=%d",
		c.Buys, c.RawBuys, c.Sales, c.RawSales, c.Named, c.RawNamed,
		c.BlackMarket, c.RawBlackMarket, c.Stolen, c.RawStolen, c.Illegal, c.RawIllegal,
		c.NotBought, c.RawNotBought, c.Governments, c.RawGovernments,
		c.StationKnown, c.StationNotKnown, c.GovernmentKnown)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes. The figures of the replay fail nothing.
func (c tradesCount) failures() []string {
	var out []string
	for _, f := range []struct {
		what     string
		got, raw int
	}{
		{"purchases (MarketBuy lines)", c.Buys, c.RawBuys},
		{"sales (MarketSell lines)", c.Sales, c.RawSales},
		{"display names of a commodity (Type_Localised)", c.Named, c.RawNamed},
		{"black market marks (BlackMarket true)", c.BlackMarket, c.RawBlackMarket},
		{"stolen marks (StolenGoods true)", c.Stolen, c.RawStolen},
		{"illegal marks (IllegalGoods true)", c.Illegal, c.RawIllegal},
		{"sales of goods not bought (AvgPricePaid not above 0)", c.NotBought, c.RawNotBought},
		{"station governments (StationGovernment)", c.Governments, c.RawGovernments},
	} {
		if f.got != f.raw {
			out = append(out, fmt.Sprintf("the reader gave %d %s, and the raw lines hold %d", f.got, f.what, f.raw))
		}
	}
	return out
}

// rawTrades is what the raw lines of a folder hold, in counts.
type rawTrades struct {
	buys, sales, named, blackMarket, stolen, illegal, notBought, governments int
}

// add adds the counts of d to r.
func (r *rawTrades) add(d rawTrades) {
	r.buys += d.buys
	r.sales += d.sales
	r.named += d.named
	r.blackMarket += d.blackMarket
	r.stolen += d.stolen
	r.illegal += d.illegal
	r.notBought += d.notBought
	r.governments += d.governments
}

// checkTradesFolder reads the journal folder dir, raw and through journal,
// replays it through commander.State and checks it, taking it again while a
// trade line or a line with a government was written during the reading, at
// most tradesTries times in all.
func checkTradesFolder(ctx context.Context, dir string) (tradesCount, error) {
	var c tradesCount
	for range tradesTries {
		before, err := countRawTrades(dir)
		if err != nil {
			return tradesCount{}, err
		}
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return tradesCount{}, err
		}
		after, err := countRawTrades(dir)
		if err != nil {
			return tradesCount{}, err
		}
		c = countTradeEvents(batches)
		replayTrades(batches, &c)
		c.RawBuys, c.RawSales, c.RawNamed = after.buys, after.sales, after.named
		c.RawBlackMarket, c.RawStolen, c.RawIllegal = after.blackMarket, after.stolen, after.illegal
		c.RawNotBought, c.RawGovernments = after.notBought, after.governments
		if before == after {
			break
		}
	}
	return c, nil
}

// countTradeEvents counts the trade events of batches, the names and marks
// they give, the sales of goods not bought, and the place events that give a
// station's government. It reads every event the reader decoded, whatever its
// file: the raw count reads the same files.
func countTradeEvents(batches []commander.Batch) tradesCount {
	var c tradesCount
	for _, b := range batches {
		for _, e := range b.Events {
			switch e := e.(type) {
			case commander.CommodityBought:
				c.Buys++
				c.Named += given(e.Name.Given)
			case commander.CommoditySold:
				c.Sales++
				c.Named += given(e.Name.Given)
				c.BlackMarket += given(e.BlackMarket.Given && e.BlackMarket.Value)
				c.Stolen += given(e.Stolen.Given && e.Stolen.Value)
				c.Illegal += given(e.Illegal.Given && e.Illegal.Value)
				c.NotBought += given(e.AvgPricePaid <= 0)
			case commander.Docked:
				c.Governments += given(e.StationGovernment.Given)
			case commander.Located:
				c.Governments += given(e.StationGovernment.Given)
			case commander.CarrierJumped:
				c.Governments += given(e.StationGovernment.Given)
			}
		}
	}
	return c
}

// replayTrades applies batches, oldest first, to a new State one event at a
// time, and counts in c, of the current commander's trades at the end, those
// whose station is known, those whose station is not, and those whose
// station's government is known. With no commander held it counts nothing.
func replayTrades(batches []commander.Batch, c *tradesCount) {
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			s.Apply(e)
		}
	}
	trades := s.Trades()
	if trades.Known != commander.KnownYes {
		return
	}
	for _, t := range trades.Trades {
		if t.Station.Given {
			c.StationKnown++
		} else {
			c.StationNotKnown++
		}
		c.GovernmentKnown += given(t.StationGovernment.Given)
	}
}

// countRawTrades counts the raw trade lines and the raw lines with a
// station's government in every journal file of dir that the reader reads.
func countRawTrades(dir string) (rawTrades, error) {
	files, _, err := rawJournals(dir)
	if err != nil {
		return rawTrades{}, err
	}
	var r rawTrades
	for name, data := range files {
		if !readerReads(name) {
			continue
		}
		r.add(rawTradesOf(data))
	}
	return r, nil
}

// rawTradesOf counts the trade lines of one journal file, what they hold, and
// its lines with a station's government. It reads the lines rawEvents gives:
// as the reader does, only whole lines, and none that is not a JSON object.
func rawTradesOf(data []byte) rawTrades {
	var r rawTrades
	for event, fields := range rawEvents(data) {
		switch event {
		case eventMarketBuy:
			r.buys++
			r.named += given(holdsRawText(fields[keyTypeLocalised]))
		case eventMarketSell:
			r.sales++
			r.named += given(holdsRawText(fields[keyTypeLocalised]))
			r.blackMarket += given(holdsRawTrue(fields[keyBlackMarket]))
			r.stolen += given(holdsRawTrue(fields[keyStolenGoods]))
			r.illegal += given(holdsRawTrue(fields[keyIllegalGoods]))
			r.notBought += given(holdsRawNumberNotAbove0(fields[keyAvgPricePaid]))
		case eventDocked, eventLocation, eventCarrierJump:
			r.governments += given(holdsRawText(fields[keyStationGovernmentLocalised]) || holdsRawText(fields[keyStationGovernment]))
		}
	}
	return r
}

// holdsRawTrue says whether a raw value is the JSON value true.
func holdsRawTrue(raw json.RawMessage) bool {
	var v any
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

// holdsRawNumberNotAbove0 says whether a raw value is a JSON number that is
// not above 0.
func holdsRawNumberNotAbove0(raw json.RawMessage) bool {
	var v any
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return false
	}
	n, ok := v.(float64)
	return ok && n <= 0
}

// TestLiveTrades runs the check of the market trade lines and the station's
// government over the real journal folder. It passes when the reader gave
// every trade line, display name, mark, sale of goods not bought and
// government the raw lines hold, and with no trade line at all. It logs one
// line of counts, and on a failure counts only.
func TestLiveTrades(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkTradesFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
