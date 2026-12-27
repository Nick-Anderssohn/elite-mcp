package search

import (
	"cmp"
	"context"
	"slices"
	"strings"
)

// StationMarketQuery asks for the market of one station, named by its name:
// of the stations of the kinds searched that carry the name, the one nearest
// ReferenceSystem. A zero number means the default; Normalize fills in the
// defaults.
type StationMarketQuery struct {
	ReferenceSystem string
	// StationName is the station's name. A caller writes it as it likes;
	// Service resolves it to every spelling the source's station name lookup
	// returned that matches it, as a station search by name does.
	StationName          string
	IncludeFleetCarriers bool // default false
	IncludeSettlements   bool // default false
	// Limit is the most entries for sale or wanted a page holds, 0 meaning
	// DefaultMarketEntries; Page is 0-based.
	Limit, Page int
}

// Normalize applies defaults and rejects invalid input. It returns a copy and
// never changes q.
//
// Defaults: the surrounding spaces of the reference system and of the
// station name are removed; a Limit of 0 is DefaultMarketEntries.
//
// Rejected, in this order: a blank reference system (ProblemMissing, for
// ReferenceSystem); a blank station name (ProblemMissing, for StationName); a
// negative limit (ProblemNegative) or one above MaxMarketEntries
// (ProblemAboveMax); a negative page (ProblemNegative).
//
// The first problem found is returned as an *InvalidQueryError.
func (q StationMarketQuery) Normalize() (StationMarketQuery, error) {
	n := q
	n.ReferenceSystem = strings.TrimSpace(q.ReferenceSystem)
	if n.ReferenceSystem == "" {
		return StationMarketQuery{}, invalid("ReferenceSystem", ProblemMissing, q.ReferenceSystem)
	}
	n.StationName = strings.TrimSpace(q.StationName)
	if n.StationName == "" {
		return StationMarketQuery{}, invalid("StationName", ProblemMissing, q.StationName)
	}
	var err error
	if n.Limit, err = pageSize(q.Limit, q.Page, DefaultMarketEntries, MaxMarketEntries); err != nil {
		return StationMarketQuery{}, err
	}
	return n, nil
}

// StationMarket is the answer to Service.StationMarket: one station's market,
// a page of it.
type StationMarket struct {
	Reference System // as resolved, with the source's own spelling
	// Station is the station whose market this is, as the source returned it
	// and verification passed it: its MarketEntries nil, since Commodities
	// holds the page, and its ProhibitedCommodities at most
	// MaxProhibitedCommodities, the first in the source's order, with
	// ProhibitedCommoditiesOmitted counting the rest.
	Station Station
	// Commodities are this page of the station's entries that are for sale
	// or wanted (MarketOffer.ForSale, MarketOffer.Wanted), ordered by
	// category and then by commodity, each compared ignoring case and then as
	// written: at most Limit of them, from the entry Page × Limit. Nil when
	// none is for sale or wanted, or the page is past the end.
	Commodities []MarketEntry
	// Total is how many entries are for sale or wanted, over every page.
	Total int
	// NotTraded is how many entries are neither for sale nor wanted: they
	// are left out, and counted here.
	NotTraded int
	// OthersNamed is how many other stations of the kinds searched carry the
	// name: the source's count for the search, less the one shown, never
	// below 0.
	OthersNamed int
	Page, Limit int
}

// StationMarket gives the market of one station named by its name, in this
// order, each step made once:
//
//   - it normalises q; an invalid query makes no lookup;
//   - it resolves the reference system as a search does, with the field
//     ReferenceSystem;
//   - it resolves the station name to every spelling the source's station
//     name lookup returned that matches it (see resolveStationName); an
//     unknown name is the *UnknownNameError for VocabStation it gives, and no
//     search is made;
//   - it runs one station search through the source: from the reference
//     system, for every spelling, of the kinds q's two switches include,
//     nearest first, a page of one row, asking for the whole market
//     (StationQuery.WholeMarket), which also reads the prohibited goods; and
//     it verifies the page with VerifyStations;
//   - with no row, it returns a *NoStationOfTheNameError: the lookup offered
//     the name, but no station of the kinds searched carries it;
//   - otherwise it returns the station's market: the entries for sale or
//     wanted, ordered and paged, how many there are, how many are neither,
//     how many other stations carry the name, and the station's prohibited
//     goods, at most MaxProhibitedCommodities.
//
// It never runs Stations, which would look the name up again: the call makes
// one lookup of the name and one search. Its market data has no freshness
// window: the market is shown whatever its age, with its age. On any error
// the answer is empty.
func (s *Service) StationMarket(ctx context.Context, q StationMarketQuery) (StationMarket, error) {
	n, err := q.Normalize()
	if err != nil {
		return StationMarket{}, err
	}
	ref, err := s.resolveSystem(ctx, "ReferenceSystem", n.ReferenceSystem)
	if err != nil {
		return StationMarket{}, err
	}
	spellings, err := s.resolveStationName(ctx, n.StationName)
	if err != nil {
		return StationMarket{}, err
	}
	sq, err := StationQuery{
		ReferenceSystem:      ref.Name,
		StationName:          spellings[0],
		StationSpellings:     spellings,
		IncludeFleetCarriers: n.IncludeFleetCarriers,
		IncludeSettlements:   n.IncludeSettlements,
		Sort:                 SortOrder[StationSort]{By: SortDistance, Direction: SortAscending},
		Limit:                1,
	}.Normalize()
	if err != nil {
		return StationMarket{}, err
	}
	sq.wholeMarket = true

	p, err := s.src.Stations(ctx, sq)
	if err != nil {
		return StationMarket{}, err
	}
	p.Reference, p.Page, p.Limit, p.Market = ref, sq.Page, sq.Limit, nil
	if err := VerifyStations(sq, p); err != nil {
		return StationMarket{}, err
	}
	if len(p.Stations) == 0 {
		return StationMarket{}, &NoStationOfTheNameError{
			Name:                 spellings[0],
			IncludeFleetCarriers: n.IncludeFleetCarriers,
			IncludeSettlements:   n.IncludeSettlements,
		}
	}

	row := p.Stations[0]
	traded := slices.DeleteFunc(slices.Clone(row.MarketEntries), func(e MarketEntry) bool {
		return !e.ForSale() && !e.Wanted()
	})
	slices.SortStableFunc(traded, compareEntries)
	notTraded := len(row.MarketEntries) - len(traded)
	row.MarketEntries = nil
	row.ProhibitedCommodities, row.ProhibitedCommoditiesOmitted = keptProhibited(row.ProhibitedCommodities)
	return StationMarket{
		Reference:   ref,
		Station:     row,
		Commodities: pageOf(traded, n.Page, n.Limit),
		Total:       len(traded),
		NotTraded:   notTraded,
		OthersNamed: max(p.Total-1, 0),
		Page:        n.Page,
		Limit:       n.Limit,
	}, nil
}

// compareEntries orders market entries by category and then by commodity,
// each compared ignoring case and then as written. It is the one place the
// order of a station's market is written.
func compareEntries(a, b MarketEntry) int {
	return cmp.Or(
		compareNames(a.Category, b.Category),
		compareNames(a.Commodity, b.Commodity),
	)
}

// compareNames orders two names ignoring case, and then as written.
func compareNames(a, b string) int {
	return cmp.Or(cmp.Compare(strings.ToLower(a), strings.ToLower(b)), cmp.Compare(a, b))
}

// pageOf returns page page of entries, of at most limit entries each, in a
// new slice; nil when the page is past the end. limit is above 0 and page not
// below it.
func pageOf[T any](entries []T, page, limit int) []T {
	// page is compared before it is multiplied, so a page far past the end
	// cannot overflow.
	if page > len(entries)/limit {
		return nil
	}
	start := page * limit
	end := min(start+limit, len(entries))
	if start >= end {
		return nil
	}
	return slices.Clone(entries[start:end])
}

// keptProhibited returns at most MaxProhibitedCommodities of names, the
// first, in a new slice, and how many it left out; nil and 0 for none.
func keptProhibited(names []string) ([]string, int) {
	if len(names) == 0 {
		return nil, 0
	}
	kept := slices.Clone(names[:min(len(names), MaxProhibitedCommodities)])
	return kept, len(names) - len(kept)
}
