package search

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// A source's distances are compared with a small tolerance, so that rounding
// on either side never rejects a correct row. The allowance is relative, with
// an absolute floor for limits near 0.
const (
	relTolerance = 1e-6
	absTolerance = 1e-3
)

// atMost reports whether v is no more than limit, give or take the tolerance.
func atMost(v, limit float64) bool {
	return v <= limit+max(absTolerance, relTolerance*limit)
}

// VerifyStations reports whether every row satisfies the query and the rows
// are in the requested order. q must be normalised, and a query with a market
// part must carry its market window. A breach is a *SourceContractError
// naming the first row that broke the query; it proves the source ignored
// part of the request.
func VerifyStations(q StationQuery, p StationPage) error {
	if q.Market != nil {
		if _, ok := q.MarketWindow(); !ok {
			// Only Service sets the window, so this is a bug in the caller,
			// not a breach by the source.
			return fmt.Errorf("search: a query with a market part has no market window; did it come from Service?")
		}
	}
	if len(p.Stations) > q.Limit {
		return breach("%d rows on a page of at most %d", len(p.Stations), q.Limit)
	}
	for i, s := range p.Stations {
		if why := verifyStation(q, s); why != "" {
			return breach("row %d (market %d, %q): %s", i, s.MarketID, s.Name, why)
		}
	}
	return verifyStationOrder(q, p.Stations)
}

func breach(format string, args ...any) error {
	return &SourceContractError{Detail: fmt.Sprintf(format, args...)}
}

// verifyStation returns why s does not satisfy q, or "" when it does.
func verifyStation(q StationQuery, s Station) string {
	if q.MaxDistanceLY > 0 && !atMost(s.DistanceLY, q.MaxDistanceLY) {
		return fmt.Sprintf("distance %g ly is beyond the limit of %g ly", s.DistanceLY, q.MaxDistanceLY)
	}
	for _, want := range q.Services {
		if !slices.Contains(s.Services, want) {
			return fmt.Sprintf("does not offer the service %s", want)
		}
	}
	if len(q.MaterialTraders) > 0 && !slices.Contains(q.MaterialTraders, s.MaterialTrader) {
		return fmt.Sprintf("material trader %q is not one of %v", s.MaterialTrader, q.MaterialTraders)
	}
	if len(q.TechBrokers) > 0 && !slices.Contains(q.TechBrokers, s.TechBroker) {
		return fmt.Sprintf("technology broker %q is not one of %v", s.TechBroker, q.TechBrokers)
	}
	if !q.IncludesClass(s.Class) {
		return fmt.Sprintf("is a %s, which the query left out", strings.ReplaceAll(string(s.Class), "_", " "))
	}
	if q.LargePadOnly && s.LargestPad != PadLarge {
		return fmt.Sprintf("largest pad is %s, and a large pad was required", s.LargestPad)
	}
	if q.MaxArrivalLS > 0 && !atMost(s.ArrivalLS, q.MaxArrivalLS) {
		return fmt.Sprintf("arrival distance %g ls is beyond the limit of %g ls", s.ArrivalLS, q.MaxArrivalLS)
	}
	if q.Location == LocationOrbital && s.Planetary {
		return "is planetary, and orbital was asked for"
	}
	if q.Location == LocationPlanetary && !s.Planetary {
		return "is orbital, and planetary was asked for"
	}
	if q.Market != nil {
		return verifyMarket(q, s)
	}
	return ""
}

// verifyMarket returns why s's market does not satisfy q's market part, or
// "" when it does. q has a market part and its window.
func verifyMarket(q StationQuery, s Station) string {
	m := q.Market
	if s.Market == nil || s.Market.Commodity != m.Commodity {
		return fmt.Sprintf("has no offer for %s", m.Commodity)
	}
	switch m.Side {
	case SideBuy:
		if s.Market.Supply < m.MinQuantity {
			return fmt.Sprintf("supply %d is below the minimum of %d", s.Market.Supply, m.MinQuantity)
		}
	case SideSell:
		if s.Market.Demand < m.MinQuantity {
			return fmt.Sprintf("demand %d is below the minimum of %d", s.Market.Demand, m.MinQuantity)
		}
	}
	if w, _ := q.MarketWindow(); !w.Contains(s.MarketUpdatedAt) {
		return fmt.Sprintf("market data from %s is outside the window %s to %s",
			s.MarketUpdatedAt.UTC().Format(time.RFC3339), w.From.Format(time.RFC3339), w.To.Format(time.RFC3339))
	}
	return ""
}

func verifyStationOrder(q StationQuery, rows []Station) error {
	switch {
	case q.Sort == SortDistance:
		for i := 1; i < len(rows); i++ {
			if !atMost(rows[i-1].DistanceLY, rows[i].DistanceLY) {
				return breach("rows %d and %d are not in order of distance: %g ly before %g ly",
					i-1, i, rows[i-1].DistanceLY, rows[i].DistanceLY)
			}
		}
		return nil
	case q.Sort == SortPrice && q.Market != nil:
		// Every row has an offer for the commodity: verifyStation checked it.
		for i := 1; i < len(rows); i++ {
			a, b := rows[i-1].Market, rows[i].Market
			if q.Market.Side == SideBuy && a.BuyPrice > b.BuyPrice {
				return breach("rows %d and %d are not in order of buy price, cheapest first: %d before %d",
					i-1, i, a.BuyPrice, b.BuyPrice)
			}
			if q.Market.Side == SideSell && a.SellPrice < b.SellPrice {
				return breach("rows %d and %d are not in order of sell price, best-paying first: %d before %d",
					i-1, i, a.SellPrice, b.SellPrice)
			}
		}
		return nil
	}
	// Normalize admits only sorts with a check here, so this is a bug in the
	// caller, not a breach by the source.
	return fmt.Errorf("search: no order check for the sort %q", q.Sort)
}
