package journaltest

import "time"

// The builders of the market trade lines, MarketBuy and MarketSell. They
// follow the rules of the builders in lines.go: the game's key names in the
// game's order, a zero value means the made-up default, Omit leaves keys out,
// and the Unread keys come last.
//
// Each figure and the count is a field of type any, written as given, so that
// a test can write a text, a fraction or a number of any size; nil writes the
// default. The display name and each mark of a sale are fields of type any
// too, written as given, nil writing no key: the game writes the marks only
// when they are true. The commodity is a well-known public one, and every
// figure is made up and shows no rule of the game.

// The made-up defaults of the market trade lines.
const (
	// DefaultCommodity is the game's code of the commodity a trade line
	// names, and DefaultCommodityLocalised its display name.
	DefaultCommodity          = "gold"
	DefaultCommodityLocalised = "Gold"
	// DefaultTradeCount is the count of a trade line.
	DefaultTradeCount = 4
	// DefaultBuyPrice and DefaultBuyTotal are a purchase's BuyPrice and
	// TotalCost.
	DefaultBuyPrice = 1234
	DefaultBuyTotal = DefaultBuyPrice * DefaultTradeCount
	// DefaultSellPrice and DefaultSellTotal are a sale's SellPrice and
	// TotalSale, and DefaultAvgPricePaid its AvgPricePaid.
	DefaultSellPrice    = 1500
	DefaultSellTotal    = DefaultSellPrice * DefaultTradeCount
	DefaultAvgPricePaid = DefaultBuyPrice
)

// MarketBuy is the line the game writes when the player buys goods at a
// station's commodity market.
type MarketBuy struct {
	At       time.Time
	MarketID uint64 // 0 means DefaultMarketID
	Type     string // "" means DefaultCommodity; Empty writes an empty text
	// TypeLocalised is the commodity's display name, written after Type as
	// given; nil writes no key.
	TypeLocalised any
	Count         any // nil means DefaultTradeCount
	BuyPrice      any // nil means DefaultBuyPrice
	TotalCost     any // nil means DefaultBuyTotal
	Omit          []string
}

// Line returns the line.
func (b MarketBuy) Line() string {
	fields := tradeKeys(b.MarketID, b.Type, b.TypeLocalised, b.Count)
	fields = append(fields,
		KeyValue{"BuyPrice", orAny(b.BuyPrice, DefaultBuyPrice)},
		KeyValue{"TotalCost", orAny(b.TotalCost, DefaultBuyTotal)},
	)
	return build(b.At, "MarketBuy", b.Omit, fields...)
}

// MarketSell is the line the game writes when the player sells goods at a
// station's commodity market.
type MarketSell struct {
	At       time.Time
	MarketID uint64 // 0 means DefaultMarketID
	Type     string // "" means DefaultCommodity; Empty writes an empty text
	// TypeLocalised is the commodity's display name, written after Type as
	// given; nil writes no key.
	TypeLocalised any
	Count         any // nil means DefaultTradeCount
	SellPrice     any // nil means DefaultSellPrice
	TotalSale     any // nil means DefaultSellTotal
	AvgPricePaid  any // nil means DefaultAvgPricePaid
	// The three marks of a sale, each written after AvgPricePaid as given;
	// nil writes no key, as the game writes a mark that is not true.
	StolenGoods  any
	IllegalGoods any
	BlackMarket  any
	Omit         []string
}

// Line returns the line.
func (s MarketSell) Line() string {
	fields := tradeKeys(s.MarketID, s.Type, s.TypeLocalised, s.Count)
	fields = append(fields,
		KeyValue{"SellPrice", orAny(s.SellPrice, DefaultSellPrice)},
		KeyValue{"TotalSale", orAny(s.TotalSale, DefaultSellTotal)},
		KeyValue{"AvgPricePaid", orAny(s.AvgPricePaid, DefaultAvgPricePaid)},
	)
	for _, mark := range []KeyValue{
		{"StolenGoods", s.StolenGoods}, {"IllegalGoods", s.IllegalGoods}, {"BlackMarket", s.BlackMarket},
	} {
		if mark.Value != nil {
			fields = append(fields, mark)
		}
	}
	return build(s.At, "MarketSell", s.Omit, fields...)
}

// tradeKeys are the keys a MarketBuy and a MarketSell line share, up to the
// count.
func tradeKeys(market uint64, kind string, localised, count any) []KeyValue {
	fields := []KeyValue{
		{"MarketID", or(market, DefaultMarketID)},
		{"Type", orText(kind, DefaultCommodity)},
	}
	if localised != nil {
		fields = append(fields, KeyValue{"Type_Localised", localised})
	}
	return append(fields, KeyValue{"Count", orAny(count, DefaultTradeCount)})
}
