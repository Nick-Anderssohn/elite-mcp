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
)

// System is a star system.
type System struct {
	ID      uint64
	Name    string
	X, Y, Z float64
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
	Sort                 StationSort     // empty means distance
	Limit, Page          int             // Limit 0 means DefaultLimit; Page is 0-based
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
}

// StationPage is one page of a station search.
type StationPage struct {
	Reference     System
	Stations      []Station
	Total         int
	TotalIsCapped bool // the source stopped counting; Total is a lower bound
	Page, Limit   int
}
