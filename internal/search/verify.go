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

// verifyDistanceOrder reports whether rows are in order of distance, nearest
// first.
func verifyDistanceOrder[T any](rows []T, distance func(T) float64) error {
	for i := 1; i < len(rows); i++ {
		if a, b := distance(rows[i-1]), distance(rows[i]); !atMost(a, b) {
			return breach("rows %d and %d are not in order of distance: %g ly before %g ly", i-1, i, a, b)
		}
	}
	return nil
}

// VerifyStations reports whether every row satisfies the query and the rows
// are in the requested order. q must be normalised, and a query with a market
// part, ships or modules must carry its freshness window. A breach is a
// *SourceContractError naming the first row that broke the query; it proves
// the source ignored part of the request.
func VerifyStations(q StationQuery, p StationPage) error {
	if q.needsWindow() && q.window.From.IsZero() {
		// Only Service sets the window, so this is a bug in the caller, not
		// a breach by the source.
		return fmt.Errorf("search: a query with a market part, ships or modules has no freshness window; did it come from Service?")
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
		if why := verifyMarket(q, s); why != "" {
			return why
		}
	}
	if why := verifyShips(q, s); why != "" {
		return why
	}
	return verifyModules(q, s)
}

// verifyShips returns why s's ship offers do not satisfy q's ships, or ""
// when they do: s sells every ship asked for, offers no other, and its
// shipyard data lies inside the window.
func verifyShips(q StationQuery, s Station) string {
	for _, want := range q.Ships {
		if !slices.ContainsFunc(s.Ships, func(o ShipOffer) bool { return o.Name == want }) {
			return fmt.Sprintf("does not sell the ship %s", want)
		}
	}
	for _, o := range s.Ships {
		if !slices.Contains(q.Ships, o.Name) {
			return fmt.Sprintf("lists the ship %s, which the query did not ask for", o.Name)
		}
	}
	if w, ok := q.ShipyardWindow(); ok && !w.Contains(s.ShipyardUpdatedAt) {
		return outsideWindow("shipyard", s.ShipyardUpdatedAt, w)
	}
	return ""
}

// verifyModules returns why s's module offers do not satisfy q's module
// filters, or "" when they do: for every filter one offer matches its name,
// class and rating together, every offer matches some filter, and the
// outfitting data lies inside the window.
func verifyModules(q StationQuery, s Station) string {
	for _, f := range q.Modules {
		if !slices.ContainsFunc(s.Modules, f.Matches) {
			return fmt.Sprintf("does not sell the module %s", describeFilter(f))
		}
	}
	for _, o := range s.Modules {
		if !slices.ContainsFunc(q.Modules, func(f ModuleFilter) bool { return f.Matches(o) }) {
			return fmt.Sprintf("lists the module %s, which answers none of the query's filters", describeOffer(o))
		}
	}
	if w, ok := q.OutfittingWindow(); ok && !w.Contains(s.OutfittingUpdatedAt) {
		return outsideWindow("outfitting", s.OutfittingUpdatedAt, w)
	}
	return ""
}

// describeFilter writes f for an error, for example "Fuel Scoop, class 6,
// rating A" or "Fuel Scoop, any class, any rating".
func describeFilter(f ModuleFilter) string {
	class, rating := "any class", "any rating"
	if f.Class != nil {
		class = fmt.Sprintf("class %d", *f.Class)
	}
	if f.Rating != "" {
		rating = fmt.Sprintf("rating %s", f.Rating)
	}
	return fmt.Sprintf("%s, %s, %s", f.Name, class, rating)
}

// describeOffer writes o for an error, for example "Fuel Scoop, class 6,
// rating A".
func describeOffer(o ModuleOffer) string {
	return fmt.Sprintf("%s, class %d, rating %s", o.Name, o.Class, o.Rating)
}

func outsideWindow(what string, t time.Time, w TimeWindow) string {
	return fmt.Sprintf("%s data from %s is outside the window %s to %s",
		what, t.UTC().Format(time.RFC3339), w.From.Format(time.RFC3339), w.To.Format(time.RFC3339))
}

// verifyMarket returns why s's market does not satisfy q's market part, or
// "" when it does. q has a market part and its window.
func verifyMarket(q StationQuery, s Station) string {
	m := q.Market
	if s.Market == nil || s.Market.Commodity != m.Commodity {
		return fmt.Sprintf("has no offer for %s", m.Commodity)
	}
	if _, quantity := s.Market.For(m.Side); quantity < m.MinQuantity {
		what := "supply"
		if m.Side == SideSell {
			what = "demand"
		}
		return fmt.Sprintf("%s %d is below the minimum of %d", what, quantity, m.MinQuantity)
	}
	if w, _ := q.MarketWindow(); !w.Contains(s.MarketUpdatedAt) {
		return outsideWindow("market", s.MarketUpdatedAt, w)
	}
	return ""
}

func verifyStationOrder(q StationQuery, rows []Station) error {
	switch {
	case q.Sort == SortDistance:
		return verifyDistanceOrder(rows, func(s Station) float64 { return s.DistanceLY })
	case q.Sort == SortPrice && q.Market != nil:
		// Every row has an offer for the commodity: verifyStation checked it.
		for i := 1; i < len(rows); i++ {
			a, _ := rows[i-1].Market.For(q.Market.Side)
			b, _ := rows[i].Market.For(q.Market.Side)
			if q.Market.Side == SideBuy && a > b {
				return breach("rows %d and %d are not in order of buy price, cheapest first: %d before %d",
					i-1, i, a, b)
			}
			if q.Market.Side == SideSell && a < b {
				return breach("rows %d and %d are not in order of sell price, best-paying first: %d before %d",
					i-1, i, a, b)
			}
		}
		return nil
	}
	// Normalize admits only sorts with a check here, so this is a bug in the
	// caller, not a breach by the source.
	return fmt.Errorf("search: no order check for the sort %q", q.Sort)
}
