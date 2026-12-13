package commander

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The trade log: the player's market purchases and sales, kept for each
// commander, and every figure and sum worked out of them. Contracts 2 and 3
// of the plan of cycle 40. The events are those of trade_events.go.
//
//   - The governments: the state keeps, by market id, the government the last
//     Docked, Located or CarrierJumped applied that gave both a market id and
//     a government gave, a text that is empty or only spaces giving none. It
//     is a game fact, as a station's name is, kept for no commander; a line of
//     that market with no government changes nothing.
//   - The commodity names: the state keeps, by code in normal form, the
//     display name the last trade line applied for a commander that gave one
//     gave. It is a game fact, as a ship type's display name is. A trade shows
//     the name kept for its code when the view is taken, or else its code.
//   - A trade, when its line is applied, is kept for the current commander,
//     with its code in the normal form of gamedata.Normalize, and with what
//     holds then, copied and never looked up when the view is taken:
//   - its station: when the commander is docked at a station or on foot in
//     one, the station held has a market held, and that market is the line's
//     MarketID, the station held, shown by stationShown when the view is
//     taken. The place rules of state.go say which lines set the station held
//     and which clear it. Otherwise, a line with no MarketID, another market
//     or none held, the station is not known.
//   - its station's government: when its station is known, the government
//     kept for that market id then; otherwise none, whatever is kept.
//   - its system, the system the commander is placed in, and the system's
//     security, the Security of the politics of the last place line applied
//     for the commander; each not known when not held. Both are kept whether
//     or not the station is known.
//   - of a sale, its three marks: each true only when the line gave it and
//     gave it true. The owner's rule that a mark a line leaves out is false
//     is applied here, and nowhere else.
//   - its market id, for the smuggling prices alone: no answer shows it.
//   - A trade before any Login changes nothing, as every event before one.
//     The ledger has no bound: it holds the trade lines the walk read, which
//     the batches already hold.
//   - The trades count from the start of the oldest journal file applied; the
//     question reads every journal file inside the look-back.
//
// SummariseTrades works out every figure and sum of the trade log from the
// trades a filter keeps; no other package adds, subtracts or multiplies them.

// DefaultTradeRows and MaxTradeRows are the default and the largest number of
// trades of one page of the trade log.
const (
	DefaultTradeRows = 25
	MaxTradeRows     = 25
)

// MaxTradeCommodities is the most commodities the totals per commodity list.
const MaxTradeCommodities = 25

// MaxSmugglingPrices is the most rows the latest smuggling prices list.
const MaxSmugglingPrices = 25

// TradeKind is whether a trade is a purchase or a sale, by this project's
// word for it.
type TradeKind string

// The kinds of trade.
const (
	// TradeBuy is a purchase: a MarketBuy line.
	TradeBuy TradeKind = "buy"
	// TradeSell is a sale: a MarketSell line.
	TradeSell TradeKind = "sell"
)

// TradeMark is a mark a filter of the trades asks for, by this project's word
// for it.
type TradeMark string

// The marks a filter can ask for.
const (
	// TradeMarkSmuggled is any of the three marks of a sale.
	TradeMarkSmuggled TradeMark = "smuggled"
	// TradeMarkBlackMarket is a sale at a black market.
	TradeMarkBlackMarket TradeMark = "black_market"
	// TradeMarkStolen is a sale of stolen goods.
	TradeMarkStolen TradeMark = "stolen"
	// TradeMarkIllegal is a sale of goods illegal at the market.
	TradeMarkIllegal TradeMark = "illegal"
)

// AllTradeMarks returns the closed list of marks, in this order: smuggled,
// black_market, stolen, illegal. Each call returns a new slice.
func AllTradeMarks() []TradeMark {
	return []TradeMark{TradeMarkSmuggled, TradeMarkBlackMarket, TradeMarkStolen, TradeMarkIllegal}
}

// MarketTrade is one trade of the ledger: what its line gave, with where the
// player was when it was applied.
type MarketTrade struct {
	At   time.Time
	Kind TradeKind
	// Code is the commodity's code in normal form, and Name the name shown
	// for it: the display name the journal last gave the code on a trade
	// line, or else the code.
	Code string
	Name string
	// Count is the units traded, which are tons; Price the price of one unit
	// and Total the line's whole price, each as the line wrote it.
	Count int64
	Price int64
	Total int64
	// AvgPricePaid is a sale's average price paid, as the line wrote it: 0 or
	// less for goods the player did not buy. Zero on a purchase.
	AvgPricePaid int64
	// The three marks of a sale, each true only when its line gave it true.
	// Always false on a purchase.
	BlackMarket bool
	Stolen      bool
	Illegal     bool
	// Station is the station held when the line was applied, as shown, when
	// its market was the line's; StationGovernment the government kept for
	// that market then. Neither is given when the station is not known.
	Station           Opt[string]
	StationGovernment Opt[string]
	// System is the system the player was placed in when the line was
	// applied, and SystemSecurity the security the last place line gave;
	// each not given when not held.
	System         Opt[string]
	SystemSecurity Opt[string]
	// MarketID is the line's market, for the smuggling prices alone: no
	// answer shows it.
	MarketID Opt[MarketID]
}

// marked says whether a trade is a sale that carries a mark: smuggled is
// any of the three. A purchase carries none, and a mark not in the closed
// list is carried by no trade.
func (t MarketTrade) marked(m TradeMark) bool {
	if t.Kind != TradeSell {
		return false
	}
	switch m {
	case TradeMarkSmuggled:
		return t.BlackMarket || t.Stolen || t.Illegal
	case TradeMarkBlackMarket:
		return t.BlackMarket
	case TradeMarkStolen:
		return t.Stolen
	case TradeMarkIllegal:
		return t.Illegal
	}
	return false
}

// ofGoodsBought says whether a trade is a sale of goods the player bought:
// its average price paid is above 0.
func (t MarketTrade) ofGoodsBought() bool { return t.Kind == TradeSell && t.AvgPricePaid > 0 }

// MarketTrades are the current commander's trades. Its values are set only
// when Known is KnownYes, which is once a commander is held.
type MarketTrades struct {
	Known Known
	// Trades are every trade of the commander, newest first, of two of the
	// same time the later line first.
	Trades []MarketTrade
	// CountsFrom is the time the trades count from, the start of the oldest
	// journal file applied, and CountsFromReason why, by the words of the
	// fines and bounties. CountsFrom is zero when no journal file read gave
	// its start.
	CountsFrom       time.Time
	CountsFromReason CrimeCountsFromReason
}

// heldTrade is one trade as kept: the name is looked up when the view is
// taken, and the station is the name as held.
type heldTrade struct {
	MarketTrade
	station Opt[string] // as held; shown by stationShown when the view is taken
}

// keepGovernment keeps the government a line gives the station of a market.
func (s *State) keepGovernment(market Opt[MarketID], government Opt[string]) {
	if market.Given && government.Given && !blank(government.Value) {
		s.governments[market.Value] = government.Value
	}
}

// bought applies a CommodityBought for a commander.
func (s *State) bought(c *commanderState, e CommodityBought) {
	t := s.tradeHere(c, e.At, e.Code, e.Name, e.MarketID)
	t.Kind = TradeBuy
	t.Count, t.Price, t.Total = e.Count, e.Price, e.Total
	c.trades = append(c.trades, t)
}

// sold applies a CommoditySold for a commander.
func (s *State) sold(c *commanderState, e CommoditySold) {
	t := s.tradeHere(c, e.At, e.Code, e.Name, e.MarketID)
	t.Kind = TradeSell
	t.Count, t.Price, t.Total, t.AvgPricePaid = e.Count, e.Price, e.Total, e.AvgPricePaid
	t.BlackMarket = e.BlackMarket.Given && e.BlackMarket.Value
	t.Stolen = e.Stolen.Given && e.Stolen.Value
	t.Illegal = e.Illegal.Given && e.Illegal.Value
	c.trades = append(c.trades, t)
}

// tradeHere returns a trade of a line, with the commodity's name kept and
// where the commander is now: the station held when its market is the
// line's, with the government kept for it, the system and its security.
func (s *State) tradeHere(c *commanderState, at time.Time, written string, name Opt[string], market Opt[MarketID]) heldTrade {
	code := gamedata.Normalize(written)
	if name.Given && !blank(name.Value) {
		s.commodityNames[code] = name.Value
	}
	t := heldTrade{MarketTrade: MarketTrade{At: at, Code: code, MarketID: market, System: c.system()}}
	if c.politics.held {
		t.SystemSecurity = c.politics.politics.Security
	}
	if _, held := c.dockedAt(); market.Given && held.Given && held.Value == market.Value {
		t.station = Some(c.station)
		if g, ok := s.governments[market.Value]; ok {
			t.StationGovernment = Some(g)
		}
	}
	return t
}

// commodityName returns the name shown for a commodity's code: the display
// name kept for it, or else the code.
func (s *State) commodityName(code string) string {
	if n, ok := s.commodityNames[code]; ok {
		return n
	}
	return code
}

// Trades returns the current commander's trades. When no commander is held,
// they are not found, for the reason the walk back ended. They count from the
// start of the oldest journal file applied, which the reason the walk back
// ended says is the oldest on the PC or the oldest inside the look-back cap.
func (s *State) Trades() MarketTrades {
	c := s.current
	if c == nil {
		return MarketTrades{Known: s.reason(c, false)}
	}
	out := MarketTrades{
		Known:            KnownYes,
		Trades:           make([]MarketTrade, 0, len(c.trades)),
		CountsFrom:       s.oldestStart,
		CountsFromReason: CrimesCountFromOldestJournal,
	}
	if s.walkStoppedAtLookBack() {
		out.CountsFromReason = CrimesCountFromLookBackLimit
	}
	for i := len(c.trades) - 1; i >= 0; i-- {
		h := c.trades[i]
		t := h.MarketTrade
		t.Name = s.commodityName(t.Code)
		t.Station = s.stationShownOpt(h.station)
		out.Trades = append(out.Trades, t)
	}
	// Applied in file order, the later line is first; a line written out of
	// time order takes its place by its time.
	slices.SortStableFunc(out.Trades, newerFirst)
	return out
}

// TradeFilter is what the trades a summary is of are filtered by: each part
// empty for none.
type TradeFilter struct {
	// Since keeps the trades at or after it.
	Since time.Time
	// Commodity keeps the trades whose code or name shown equals it, each put
	// in lower case with every character that is not a letter or a digit
	// taken out. A commodity no trade has keeps none.
	Commodity string
	// Only keeps the sales that carry the mark, smuggled meaning any of the
	// three; it keeps no purchase, and a mark not in AllTradeMarks keeps
	// nothing.
	Only TradeMark
}

// keeps says whether the filter keeps a trade.
func (f TradeFilter) keeps(t MarketTrade) bool {
	if !f.Since.IsZero() && t.At.Before(f.Since) {
		return false
	}
	if f.Commodity != "" {
		want := foldCommodity(f.Commodity)
		if want != foldCommodity(t.Code) && want != foldCommodity(t.Name) {
			return false
		}
	}
	return f.Only == "" || t.marked(f.Only)
}

// foldCommodity returns a commodity's code or name as the filter compares
// it: in lower case, with every character that is not a letter or a digit
// taken out.
func foldCommodity(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// TradeTotals are the figures of a set of trades. Every sum and product is
// held within 64 bits: it stops at the largest or the smallest value rather
// than wrap.
type TradeTotals struct {
	// Trades is how many trades, Buys how many purchases and Sales how many
	// sales.
	Trades int
	Buys   int
	Sales  int
	// BoughtT is the tons bought, and Cost what they cost: every purchase,
	// sold since or not.
	BoughtT int64
	Cost    int64
	// SoldT is the tons of the sales of goods bought, and Revenue what they
	// paid.
	SoldT   int64
	Revenue int64
	// Profit is the sum of the profit of each sale of goods bought: its total
	// less its average price paid times its count. It is never the revenue
	// less the cost.
	Profit int64
	// SoldNotBoughtT is the tons of the sales of goods not bought, those
	// whose average price paid is not above 0, and RevenueNotBought what
	// they paid: counted apart, never as profit.
	SoldNotBoughtT   int64
	RevenueNotBought int64
}

// add adds a trade to the totals.
func (s *TradeTotals) add(t MarketTrade) {
	s.Trades++
	switch {
	case t.Kind == TradeBuy:
		s.Buys++
		s.BoughtT = addHeld(s.BoughtT, t.Count)
		s.Cost = addHeld(s.Cost, t.Total)
	case t.ofGoodsBought():
		s.Sales++
		s.SoldT = addHeld(s.SoldT, t.Count)
		s.Revenue = addHeld(s.Revenue, t.Total)
		s.Profit = addHeld(s.Profit, t.Profit().Value)
	default:
		s.Sales++
		s.SoldNotBoughtT = addHeld(s.SoldNotBoughtT, t.Count)
		s.RevenueNotBought = addHeld(s.RevenueNotBought, t.Total)
	}
}

// Profit returns the profit of a trade, given only for a sale of goods the
// player bought, one whose average price paid is above 0: its total less its
// average price paid times its count, at the game's own average price paid,
// held within 64 bits. A purchase and a sale of goods not bought have none.
func (t MarketTrade) Profit() Opt[int64] {
	if !t.ofGoodsBought() {
		return Opt[int64]{}
	}
	return Some(subHeld(t.Total, mulHeld(t.AvgPricePaid, t.Count)))
}

// NotBought says whether a trade is a sale of goods the player did not buy,
// one whose average price paid is not above 0, such as goods stolen or
// collected: it has no profit, and is counted apart.
func (t MarketTrade) NotBought() bool { return t.Kind == TradeSell && !t.ofGoodsBought() }

// CommodityTrades are the figures of the trades of one commodity.
type CommodityTrades struct {
	// Code is the commodity's code, and Name the name shown for it.
	Code string
	Name string
	// LastTradedAt is the time of its newest trade kept.
	LastTradedAt time.Time
	TradeTotals
}

// SmugglingPrice is the newest sale that carries a mark of one commodity at
// one market, with how many such sales the pair has.
type SmugglingPrice struct {
	Code string
	Name string
	// Station, StationGovernment, System and SystemSecurity are the newest
	// sale's, each given as on its trade.
	Station           Opt[string]
	StationGovernment Opt[string]
	System            Opt[string]
	SystemSecurity    Opt[string]
	// Price is what the newest sale paid for one unit, and SoldAt its time.
	Price  int64
	SoldAt time.Time
	// The newest sale's marks.
	BlackMarket bool
	Stolen      bool
	Illegal     bool
	// Sales is how many kept sales that carry a mark the pair has.
	Sales int
}

// TradeSummary is what SummariseTrades works out of the trades a filter
// keeps.
type TradeSummary struct {
	// Trades are every trade kept, newest first.
	Trades []MarketTrade
	// Totals are the figures of every trade kept.
	Totals TradeTotals
	// Commodities are the figures of each commodity, the commodity of the
	// newest trade kept first, then by code, at most MaxTradeCommodities;
	// CommoditiesLeftOut is how many more there are.
	Commodities        []CommodityTrades
	CommoditiesLeftOut int
	// SmugglingPrices are, for each pair of commodity and market among the
	// sales kept that carry a mark, the newest such sale, the newest first,
	// then by code, at most MaxSmugglingPrices; SmugglingPricesLeftOut is how
	// many more pairs there are.
	SmugglingPrices        []SmugglingPrice
	SmugglingPricesLeftOut int
}

// smugglingKey is what makes a row of the smuggling prices: a commodity and
// a market, given or not.
type smugglingKey struct {
	code   string
	market Opt[MarketID]
}

// SummariseTrades works out the figures of the trades a filter keeps: the
// trades, newest first; the totals; the figures of each commodity; and the
// latest smuggling prices. It changes nothing it is given, and with the
// trades not known it gives nothing.
func SummariseTrades(m MarketTrades, f TradeFilter) TradeSummary {
	if m.Known != KnownYes {
		return TradeSummary{}
	}
	out := TradeSummary{Trades: []MarketTrade{}, Commodities: []CommodityTrades{}, SmugglingPrices: []SmugglingPrice{}}
	commodities := map[string]int{}     // index into out.Commodities, by code
	smuggling := map[smugglingKey]int{} // index into out.SmugglingPrices
	for _, t := range newestFirst(m.Trades) {
		if !f.keeps(t) {
			continue
		}
		out.Trades = append(out.Trades, t)
		out.Totals.add(t)
		i, ok := commodities[t.Code]
		if !ok {
			i = len(out.Commodities)
			commodities[t.Code] = i
			out.Commodities = append(out.Commodities, CommodityTrades{Code: t.Code, Name: t.Name, LastTradedAt: t.At})
		}
		out.Commodities[i].add(t)
		if !t.marked(TradeMarkSmuggled) {
			continue
		}
		k := smugglingKey{code: t.Code, market: t.MarketID}
		if j, ok := smuggling[k]; ok {
			out.SmugglingPrices[j].Sales++
			continue
		}
		smuggling[k] = len(out.SmugglingPrices)
		out.SmugglingPrices = append(out.SmugglingPrices, SmugglingPrice{
			Code: t.Code, Name: t.Name,
			Station: t.Station, StationGovernment: t.StationGovernment, System: t.System, SystemSecurity: t.SystemSecurity,
			Price: t.Price, SoldAt: t.At, BlackMarket: t.BlackMarket, Stolen: t.Stolen, Illegal: t.Illegal, Sales: 1,
		})
	}
	slices.SortStableFunc(out.Commodities, func(a, b CommodityTrades) int {
		return cmp.Or(b.LastTradedAt.Compare(a.LastTradedAt), cmp.Compare(a.Code, b.Code))
	})
	slices.SortStableFunc(out.SmugglingPrices, func(a, b SmugglingPrice) int {
		return cmp.Or(b.SoldAt.Compare(a.SoldAt), cmp.Compare(a.Code, b.Code))
	})
	out.Commodities, out.CommoditiesLeftOut = boundTo(out.Commodities, MaxTradeCommodities)
	out.SmugglingPrices, out.SmugglingPricesLeftOut = boundTo(out.SmugglingPrices, MaxSmugglingPrices)
	return out
}

// newestFirst returns a copy of trades, newest first, keeping the order of
// two of the same time: the order MarketTrades gives them in.
func newestFirst(trades []MarketTrade) []MarketTrade {
	out := slices.Clone(trades)
	slices.SortStableFunc(out, newerFirst)
	return out
}

// newerFirst orders two trades the later first, and two of the same time as
// equal, for a stable sort.
func newerFirst(a, b MarketTrade) int { return b.At.Compare(a.At) }

// boundTo returns at most n of a list, with how many it leaves out.
func boundTo[T any](list []T, n int) ([]T, int) {
	if len(list) <= n {
		return list, 0
	}
	return list[:n], len(list) - n
}

// addHeld adds two amounts of any sign, and stops at the largest or the
// smallest int64 rather than wrap. The trades' sums and the crimes' sums,
// whose amounts are all above zero, both add by it.
func addHeld(a, b int64) int64 {
	s := a + b
	switch {
	case a > 0 && b > 0 && s < 0:
		return math.MaxInt64
	case a < 0 && b < 0 && s >= 0:
		return math.MinInt64
	}
	return s
}

// subHeld takes b from a, and stops at the largest or the smallest int64
// rather than wrap.
func subHeld(a, b int64) int64 {
	s := a - b
	switch {
	case a >= 0 && b < 0 && s < 0:
		return math.MaxInt64
	case a < 0 && b > 0 && s >= 0:
		return math.MinInt64
	}
	return s
}

// mulHeld multiplies two amounts of any sign, and stops at the largest or the
// smallest int64 rather than wrap.
func mulHeld(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	p := a * b
	if p/b != a || (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
		if (a < 0) != (b < 0) {
			return math.MinInt64
		}
		return math.MaxInt64
	}
	return p
}
