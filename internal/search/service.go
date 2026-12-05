package search

import (
	"context"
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
	// a market part carries its market window. It returns the rows, Total and
	// TotalIsCapped; Service fills in Reference, Page, Limit and Market.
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
// system to its canonical name, resolves any open name to the source's own
// spelling, sets the market window from the clock when q has a market part,
// runs the search through the source, and verifies the result. Rows reach
// the caller only when they pass verification; on any error the page is
// empty.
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

	// The window is the service's alone: one a query brought with it, from
	// an earlier search, is never reused.
	n.marketWindow = TimeWindow{}
	if n.Market != nil {
		// Normalize gave n its own copy of the market part.
		if n.Market.Commodity, err = s.resolveName(ctx, VocabCommodity, n.Market.Commodity); err != nil {
			return StationPage{}, err
		}
		n.marketWindow = freshnessWindow(s.now(), n.MaxAgeDays)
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
	return p, nil
}

// freshnessWindow is the span data must lie in to be at most maxAgeDays old
// at now: from maxAgeDays before now to one day after it. The day after
// allows for a source whose clock runs ahead of ours. Both ends are in UTC.
func freshnessWindow(now time.Time, maxAgeDays int) TimeWindow {
	now = now.UTC()
	day := 24 * time.Hour
	return TimeWindow{From: now.Add(-time.Duration(maxAgeDays) * day), To: now.Add(day)}
}

// resolveName returns the source's own spelling of given in its list for v,
// matched as Match matches. A name the list does not hold is an
// *UnknownNameError with the closest names, so a search never runs with a
// name the source does not list.
func (s *Service) resolveName(ctx context.Context, v OpenVocabulary, given string) (string, error) {
	names, err := s.src.Names(ctx, v)
	if err != nil {
		return "", err
	}
	match, ok, suggestions := Match(given, names)
	if !ok {
		return "", &UnknownNameError{Vocabulary: v, Name: given, Suggestions: suggestions}
	}
	return match, nil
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
