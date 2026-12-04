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
	// name. It returns the rows, Total and TotalIsCapped; Service fills in
	// Reference, Page and Limit.
	Stations(ctx context.Context, q StationQuery) (StationPage, error)
}

// Service runs searches through a Source. Every search takes the same steps,
// so no caller can skip one and no source has to remember them.
type Service struct {
	src Source
	now func() time.Time // the clock a freshness window is cut from; no station search reads it yet
}

// NewService returns a Service over src. A nil now means time.Now.
func NewService(src Source, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{src: src, now: now}
}

// Stations runs a station search: it normalises q, resolves the reference
// system to its canonical name, runs the search through the source with that
// name, and verifies the result. Rows reach the caller only when they pass
// verification; on any error the page is empty.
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

	p, err := s.src.Stations(ctx, n)
	if err != nil {
		return StationPage{}, err
	}
	p.Reference, p.Page, p.Limit = ref, n.Page, n.Limit
	if err := VerifyStations(n, p); err != nil {
		return StationPage{}, err
	}
	return p, nil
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
