package search

import "time"

// Limits and defaults. Each has its home here and nowhere else: validation
// uses them, and the tool schemas read them.
const (
	// DefaultLimit is the page size when a query gives none.
	DefaultLimit = 10
	// MaxLimit is the largest page size a query may ask for.
	MaxLimit = 25
	// MaxSuggestions is the most names Match offers when nothing matches.
	MaxSuggestions = 5

	// DefaultMarketMaxAgeDays is the age limit for market data when a query
	// with a market part gives none.
	DefaultMarketMaxAgeDays = 3
	// MaxAgeDaysLimit is the greatest age limit a query may give.
	MaxAgeDaysLimit = 365
	// DefaultMinSupply is the least supply when buying and a market part
	// gives no minimum. It is 1, not 0: Spansh lists a commodity at a station
	// that has none to sell with a supply of 0.
	DefaultMinSupply = 1
	// DefaultMinDemand is the least demand when selling and a market part
	// gives no minimum. It is 2, not 1: Spansh writes "no demand" as a demand
	// of 1, not 0. Every recorded row of a station that exports a commodity
	// lists it with demand 1.
	DefaultMinDemand = 2
)

// DefaultMinQuantity returns the least supply (buying) or demand (selling)
// a market part on side s gets when it gives none. It is the one place the
// per-side default is chosen: Normalize applies it, and the tool describes
// it from here.
func (s TradeSide) DefaultMinQuantity() int {
	if s == SideSell {
		return DefaultMinDemand
	}
	return DefaultMinSupply
}

// System is a star system.
type System struct {
	ID      uint64
	Name    string
	X, Y, Z float64
}

// TimeWindow is a span of time, both ends included.
type TimeWindow struct {
	From, To time.Time
}

// Contains reports whether t lies inside w, ends included.
func (w TimeWindow) Contains(t time.Time) bool {
	return !t.Before(w.From) && !t.After(w.To)
}

// MarketFilter is the market part of a station query: a station must trade
// one commodity on one side, in at least a given quantity.
type MarketFilter struct {
	// Commodity is the commodity's name. A caller writes it as it likes;
	// Service replaces it with the source's exact spelling before searching.
	Commodity string
	// Side is buy when the station must sell the commodity to the player,
	// and sell when the station must buy it from the player.
	Side TradeSide
	// MinQuantity is the least supply when buying and the least demand when
	// selling. 0 means Side.DefaultMinQuantity().
	MinQuantity int
}

// MarketOffer is what one station's market says about one commodity.
type MarketOffer struct {
	Commodity string // the source's exact name
	BuyPrice  int    // what the player pays per unit
	SellPrice int    // what the player is paid per unit
	Supply    int    // units the station has to sell
	Demand    int    // units the station will buy
}

// For returns the price and quantity of o that matter to a player on side
// s: the buy price and supply when buying, the sell price and demand when
// selling. It is the one place that pairing is written.
func (o MarketOffer) For(s TradeSide) (price, quantity int) {
	if s == SideSell {
		return o.SellPrice, o.Demand
	}
	return o.BuyPrice, o.Supply
}

// StationQuery is a search for stations by the services they offer. A zero
// number or an empty value means "no limit" or "the default"; Normalize
// fills in the defaults.
type StationQuery struct {
	ReferenceSystem      string
	MaxDistanceLY        float64          // 0 means no limit
	Services             []StationService // a station must offer every one
	MaterialTraders      []MaterialTrader // a station must have one of these kinds
	TechBrokers          []TechBroker     // a station must have one of these kinds
	LargePadOnly         bool
	MaxArrivalLS         float64         // 0 means no limit
	Location             StationLocation // empty means any
	IncludeFleetCarriers bool            // default false
	IncludeSettlements   bool            // default false
	Sort                 StationSort     // empty means price with a market part, distance without
	Limit, Page          int             // Limit 0 means DefaultLimit; Page is 0-based

	// Market, when set, asks for stations that trade one commodity. A query
	// with a market part only runs inside a freshness window.
	Market *MarketFilter
	// MaxAgeDays is how old market data may be, in days. 0 means
	// DefaultMarketMaxAgeDays. A query with no market part does not use it.
	MaxAgeDays int

	// marketWindow is the span the market data must lie in. Only Service
	// sets it, from its clock, so no caller can run a market search without
	// one or with one of its own.
	marketWindow TimeWindow
}

// MarketWindow returns the span the market data of q's results must lie in,
// and whether q has one. Only Service sets it: a query with a market part
// that did not come from Service has none, and no source may search with it.
func (q StationQuery) MarketWindow() (TimeWindow, bool) {
	return q.marketWindow, !q.marketWindow.From.IsZero()
}

// IncludesClass reports whether q's results may hold stations of class c:
// fleet carriers only when IncludeFleetCarriers is set, settlements only
// when IncludeSettlements is set, and every other class always. This is the
// one place the rule is written; a source builds its request from it and
// VerifyStations checks rows against it.
func (q StationQuery) IncludesClass(c StationClass) bool {
	switch c {
	case ClassFleetCarrier:
		return q.IncludeFleetCarriers
	case ClassSettlement:
		return q.IncludeSettlements
	default:
		return true
	}
}

// Station is one row of a station search.
type Station struct {
	MarketID       uint64
	Name           string
	Type           string // the source's own type name, for display
	Class          StationClass
	SystemName     string
	DistanceLY     float64
	ArrivalLS      float64
	Planetary      bool
	LargestPad     PadSize
	Services       []StationService // the ones the domain knows; others are dropped
	MaterialTrader MaterialTrader   // empty when the station has none
	TechBroker     TechBroker       // empty when the station has none
	UpdatedAt      time.Time

	// Market is the station's offer for the commodity the query asked
	// about, and nothing else. It is nil when the query has no market part,
	// or when the station's market does not list that commodity.
	Market *MarketOffer
	// MarketUpdatedAt is when the station's market data was last updated.
	MarketUpdatedAt time.Time
}

// StationPage is one page of a station search.
type StationPage struct {
	Reference     System
	Stations      []Station
	Total         int
	TotalIsCapped bool // the source stopped counting; Total is a lower bound
	Page, Limit   int

	// Market is the query's market part as the search ran it, with the
	// source's exact spelling of the commodity. Service fills it in, rows or
	// none; it is nil for a query with no market part.
	Market *MarketFilter
}
