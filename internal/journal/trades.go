package journal

import (
	"encoding/json"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the market trade lines: MarketBuy, goods bought at a
// station's commodity market, into a commander.CommodityBought, and
// MarketSell, goods sold at one, into a commander.CommoditySold. Their keys
// are those Frontier's journal manual and the community's journal schemas
// (jixxed/ed-journal-schemas, commit 128c100) give.
//
// Each requires its time, the commodity's Type, its Count and the line's
// figures: BuyPrice and TotalCost of a purchase; SellPrice, TotalSale and
// AvgPricePaid of a sale. Each figure and the Count is a JSON integer, read
// into a 64-bit integer, whatever its size or sign; the Type is a text, and
// one that is empty or only spaces drops the line, as a line that lacks a
// required key or holds a value of the wrong type in one is dropped. The Type
// is given as the line writes it: commander keeps its normal form.
//
// The MarketID is optional, and read as every decoder reads an id: a value of
// the wrong type drops the line. Read apart, so that no value of them drops
// the line: the Type_Localised, through displayText, given beside the Type
// and never in its place; and each of the three marks of a sale,
// BlackMarket, StolenGoods and IllegalGoods, through loosely, given for a
// JSON true or false and not given otherwise. No other key is read.

// trade is the part a MarketBuy and a MarketSell line share.
type trade struct {
	stamped
	MarketID      field[commander.MarketID] `json:"MarketID"`
	Type          field[string]             `json:"Type"`
	TypeLocalised json.RawMessage           `json:"Type_Localised"` // read through displayText
	Count         field[int64]              `json:"Count"`
}

// commodity reports whether the line's Type is given and holds more than
// spaces.
func (t trade) commodity() bool {
	return t.Type.Given && strings.TrimSpace(t.Type.Value) != ""
}

// decodeMarketBuy decodes a MarketBuy line into a CommodityBought.
func decodeMarketBuy(line []byte) ([]commander.Event, bool) {
	var raw struct {
		trade
		BuyPrice  field[int64] `json:"BuyPrice"`
		TotalCost field[int64] `json:"TotalCost"`
	}
	if json.Unmarshal(line, &raw) != nil ||
		!required(raw.Timestamp, raw.Type, raw.Count, raw.BuyPrice, raw.TotalCost) || !raw.commodity() {
		return nil, false
	}
	return []commander.Event{commander.CommodityBought{
		Stamp:    raw.stamp(),
		Code:     raw.Type.Value,
		Name:     displayText(raw.TypeLocalised),
		Count:    raw.Count.Value,
		Price:    raw.BuyPrice.Value,
		Total:    raw.TotalCost.Value,
		MarketID: raw.MarketID.opt(),
	}}, true
}

// decodeMarketSell decodes a MarketSell line into a CommoditySold.
func decodeMarketSell(line []byte) ([]commander.Event, bool) {
	var raw struct {
		trade
		SellPrice    field[int64]    `json:"SellPrice"`
		TotalSale    field[int64]    `json:"TotalSale"`
		AvgPricePaid field[int64]    `json:"AvgPricePaid"`
		BlackMarket  json.RawMessage `json:"BlackMarket"`  // read through loosely
		StolenGoods  json.RawMessage `json:"StolenGoods"`  // read through loosely
		IllegalGoods json.RawMessage `json:"IllegalGoods"` // read through loosely
	}
	if json.Unmarshal(line, &raw) != nil ||
		!required(raw.Timestamp, raw.Type, raw.Count, raw.SellPrice, raw.TotalSale, raw.AvgPricePaid) || !raw.commodity() {
		return nil, false
	}
	return []commander.Event{commander.CommoditySold{
		Stamp:        raw.stamp(),
		Code:         raw.Type.Value,
		Name:         displayText(raw.TypeLocalised),
		Count:        raw.Count.Value,
		Price:        raw.SellPrice.Value,
		Total:        raw.TotalSale.Value,
		MarketID:     raw.MarketID.opt(),
		AvgPricePaid: raw.AvgPricePaid.Value,
		BlackMarket:  loosely[bool](raw.BlackMarket),
		Stolen:       loosely[bool](raw.StolenGoods),
		Illegal:      loosely[bool](raw.IllegalGoods),
	}}, true
}
