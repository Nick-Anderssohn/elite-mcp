package search

import (
	"fmt"
	"slices"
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
// are in the requested order. q must be normalised. A breach is a
// *SourceContractError naming the first row that broke the query; it proves
// the source ignored part of the request.
func VerifyStations(q StationQuery, p StationPage) error {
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
	if s.Class == ClassFleetCarrier && !q.IncludeFleetCarriers {
		return "is a fleet carrier, which the query left out"
	}
	if s.Class == ClassSettlement && !q.IncludeSettlements {
		return "is a settlement, which the query left out"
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
	return ""
}

func verifyStationOrder(q StationQuery, rows []Station) error {
	switch q.Sort {
	case SortDistance:
		for i := 1; i < len(rows); i++ {
			if !atMost(rows[i-1].DistanceLY, rows[i].DistanceLY) {
				return breach("rows %d and %d are not in order of distance: %g ly before %g ly",
					i-1, i, rows[i-1].DistanceLY, rows[i].DistanceLY)
			}
		}
	default:
		// Normalize admits only sorts with a check here, so this is a bug in
		// the caller, not a breach by the source.
		return fmt.Errorf("search: no order check for the sort %q", q.Sort)
	}
	return nil
}
