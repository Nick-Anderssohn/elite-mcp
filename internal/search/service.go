package search

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"
)

// Source is a data source. An adapter implements it; Service is its only
// caller. A source returns *SourceUnavailableError when it cannot answer and
// *SourceContractError when it breaks an assumption.
type Source interface {
	// FindSystems returns systems whose names are like name, best first. The
	// lookup may be fuzzy: an exact match is not promised.
	FindSystems(ctx context.Context, name string) ([]System, error)
	// Stations runs a normalised query whose ReferenceSystem is the canonical
	// name and whose open names are the source's own spellings. A query with
	// a market part, ships or modules carries its freshness window. It
	// returns the rows, Total and TotalIsCapped; Service fills in Reference,
	// Page, Limit and Market. A row holds only the offers that answer the
	// query: the market offer for its commodity, an offer for each ship asked
	// for, and the module offers that match one of its filters.
	// ModuleFilter.Matches is the rule.
	Stations(ctx context.Context, q StationQuery) (StationPage, error)
	// Names returns every name in the source's list for v, in the source's
	// own spelling. The caller may change the slice.
	Names(ctx context.Context, v OpenVocabulary) ([]string, error)
}

// Service runs searches through a Source. Every search takes the same steps,
// so no caller can skip one and no source has to remember them.
type Service struct {
	src Source
	now func() time.Time // the clock a freshness window is cut from
}

// NewService returns a Service over src. A nil now means time.Now.
func NewService(src Source, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{src: src, now: now}
}

// Stations runs a station search: it normalises q, resolves the reference
// system to its canonical name, resolves every open name to the source's own
// spelling, sets the freshness window from the clock when q has a market
// part, ships or modules, runs the search through the source, verifies the
// result, and trims each row's ship and module offers (see trimOffers). Rows
// reach the caller only when they pass verification; on any error the page
// is empty.
func (s *Service) Stations(ctx context.Context, q StationQuery) (StationPage, error) {
	n, err := q.Normalize()
	if err != nil {
		return StationPage{}, err
	}
	ref, err := s.resolveSystem(ctx, n.ReferenceSystem)
	if err != nil {
		return StationPage{}, err
	}
	n.ReferenceSystem = ref.Name

	if err := s.resolveOpenNames(ctx, &n); err != nil {
		return StationPage{}, err
	}
	// The window is the service's alone: one a query brought with it, from
	// an earlier search, is never reused.
	n.window = TimeWindow{}
	if n.needsWindow() {
		n.window = freshnessWindow(s.now(), n.MaxAgeDays)
	}

	p, err := s.src.Stations(ctx, n)
	if err != nil {
		return StationPage{}, err
	}
	p.Reference, p.Page, p.Limit = ref, n.Page, n.Limit
	p.Market = nil
	if n.Market != nil {
		m := *n.Market
		p.Market = &m
	}
	if err := VerifyStations(n, p); err != nil {
		return StationPage{}, err
	}
	// Offers are trimmed only after every one of them passed verification.
	p.Stations = n.trimOffers(p.Stations)
	return p, nil
}

// resolveOpenNames replaces every open name in n, a normalised query, with
// the source's own spelling: the commodity, each ship and each module name.
// Normalize gave n its own copies of the market part, the ships and the
// module filters, so writing into them changes nothing of the caller's. Two
// names that resolve to one are then asked for once.
func (s *Service) resolveOpenNames(ctx context.Context, n *StationQuery) error {
	if n.Market != nil {
		names, err := s.resolveNames(ctx, VocabCommodity, []string{n.Market.Commodity})
		if err != nil {
			return err
		}
		n.Market.Commodity = names[0]
	}
	if len(n.Ships) > 0 {
		names, err := s.resolveNames(ctx, VocabShip, n.Ships)
		if err != nil {
			return err
		}
		n.Ships = nil
		for _, name := range names {
			if !slices.Contains(n.Ships, name) {
				n.Ships = append(n.Ships, name)
			}
		}
	}
	if len(n.Modules) > 0 {
		given := make([]string, len(n.Modules))
		for i, m := range n.Modules {
			given[i] = m.Name
		}
		names, err := s.resolveNames(ctx, VocabModule, given)
		if err != nil {
			return err
		}
		modules := n.Modules
		n.Modules = nil
		for i, m := range modules {
			m.Name = names[i]
			if !slices.ContainsFunc(n.Modules, m.same) {
				n.Modules = append(n.Modules, m)
			}
		}
	}
	return nil
}

// trimOffers returns rows with each row's offers cut to what the query asked
// for: one offer for each ship, in the query's order, and at most
// MaxModuleOffers module offers. The module offers kept are, first, the best
// offer for each filter in the query's order, then the best of the rest;
// ModulesOmitted counts the ones left out. Best is the highest class, then
// the best rating, then the lowest known price. rows have passed
// verification, so every ship has an offer and every offer answers a
// filter. The rows are copied; the source's are not changed.
func (q StationQuery) trimOffers(rows []Station) []Station {
	if len(q.Ships) == 0 && len(q.Modules) == 0 {
		return rows
	}
	out := slices.Clone(rows)
	for i := range out {
		out[i].Ships = q.keptShips(out[i].Ships)
		out[i].Modules, out[i].ModulesOmitted = q.keptModules(out[i].Modules)
	}
	return out
}

// keptShips returns the first offer for each of q's ships, in q's order.
func (q StationQuery) keptShips(offers []ShipOffer) []ShipOffer {
	var kept []ShipOffer
	for _, name := range q.Ships {
		if i := slices.IndexFunc(offers, func(o ShipOffer) bool { return o.Name == name }); i >= 0 {
			kept = append(kept, offers[i])
		}
	}
	return kept
}

// keptModules returns at most MaxModuleOffers of offers, with at least one
// for each of q's filters, and how many it left out.
func (q StationQuery) keptModules(offers []ModuleOffer) ([]ModuleOffer, int) {
	if len(q.Modules) == 0 {
		return nil, 0
	}
	rest := slices.Clone(offers)
	slices.SortStableFunc(rest, betterModule)
	var kept []ModuleOffer
	take := func(i int) {
		kept = append(kept, rest[i])
		rest = slices.Delete(rest, i, i+1)
	}
	for _, f := range q.Modules {
		if slices.ContainsFunc(kept, f.Matches) {
			continue
		}
		if i := slices.IndexFunc(rest, f.Matches); i >= 0 {
			take(i)
		}
	}
	for len(kept) < MaxModuleOffers && len(rest) > 0 {
		take(0)
	}
	return kept, len(rest)
}

// betterModule orders module offers best first: the highest class, then the
// best rating, then the lowest price, with no price last.
func betterModule(a, b ModuleOffer) int {
	if c := cmp.Compare(b.Class, a.Class); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Rating, b.Rating); c != 0 {
		return c
	}
	switch {
	case a.Price == nil && b.Price == nil:
		return 0
	case a.Price == nil:
		return 1
	case b.Price == nil:
		return -1
	}
	return cmp.Compare(*a.Price, *b.Price)
}

// freshnessWindow is the span data must lie in to be at most maxAgeDays old
// at now: from maxAgeDays before now to one day after it. The day after
// allows for a source whose clock runs ahead of ours. Both ends are in UTC.
func freshnessWindow(now time.Time, maxAgeDays int) TimeWindow {
	now = now.UTC()
	day := 24 * time.Hour
	return TimeWindow{From: now.Add(-time.Duration(maxAgeDays) * day), To: now.Add(day)}
}

// resolveNames returns the source's own spelling of each of given in its
// list for v, in order, matched as Match matches. The list is fetched once.
// The first name the list does not hold is an *UnknownNameError with the
// closest names, so a search never runs with a name the source does not
// list.
func (s *Service) resolveNames(ctx context.Context, v OpenVocabulary, given []string) ([]string, error) {
	names, err := s.src.Names(ctx, v)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(given))
	for i, g := range given {
		match, ok, suggestions := Match(g, names)
		if !ok {
			return nil, &UnknownNameError{Vocabulary: v, Name: g, Suggestions: suggestions}
		}
		out[i] = match
	}
	return out, nil
}

// resolveSystem returns the system named exactly name, ignoring case and
// surrounding spaces. The source's lookup is fuzzy and returns a near match
// for a misspelt name, so its first result is never taken on trust.
func (s *Service) resolveSystem(ctx context.Context, name string) (System, error) {
	found, err := s.src.FindSystems(ctx, name)
	if err != nil {
		return System{}, err
	}
	want := strings.TrimSpace(name)
	for _, sys := range found {
		if strings.EqualFold(strings.TrimSpace(sys.Name), want) {
			return sys, nil
		}
	}
	names := make([]string, len(found))
	for i, sys := range found {
		names[i] = sys.Name
	}
	return System{}, &UnknownSystemError{Name: name, Candidates: names}
}
