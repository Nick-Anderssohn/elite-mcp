package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// fakeSource records every call in order and answers from its fields.
type fakeSource struct {
	systems []search.System
	// systemsByName, when set, answers a lookup for its key instead of
	// systems, and a lookup for any other name with nothing.
	systemsByName   map[string][]search.System
	systemsErr      error
	page            search.StationPage
	stationErr      error
	bodyPage        search.BodyPage
	bodiesErr       error
	systemPage      search.SystemPage
	systemSearchErr error
	starPage        search.StarPage
	starsErr        error
	names           map[search.OpenVocabulary][]string
	namesErr        error
	stationNames    []string
	stationNamesErr error
	// factionNames answers a faction name lookup for its key, and a lookup
	// for any other name with nothing.
	factionNames    map[string][]string
	factionNamesErr error
	// bodies answers every body name lookup, whatever the name.
	bodies  []search.NamedBody
	bodyErr error
	// systemPageFor, when set, answers a systems search instead of
	// systemPage, so that a search a faction's name stands in for can have
	// an answer of its own.
	systemPageFor func(search.SystemQuery) search.SystemPage

	calls         []string
	lookups       []string
	nameLookups   []string
	factionLooks  []string
	bodyLooks     []string
	queries       []search.StationQuery
	bodyQueries   []search.BodyQuery
	systemQueries []search.SystemQuery
	starQueries   []search.StarQuery
	vocabs        []search.OpenVocabulary
}

// StartRoute and RoutePlot are here for the interface alone: the tests of a
// route have a source of their own, routeSource.
func (f *fakeSource) StartRoute(context.Context, search.RouteRequest) (string, error) {
	f.calls = append(f.calls, "StartRoute")
	return "", &search.RouteStartError{Problem: search.StartNeverLeft}
}

func (f *fakeSource) RoutePlot(context.Context, string) (search.RoutePlot, error) {
	f.calls = append(f.calls, "RoutePlot")
	return search.RoutePlot{State: search.PlotNotKnown}, nil
}

func (f *fakeSource) Stars(_ context.Context, q search.StarQuery) (search.StarPage, error) {
	f.calls = append(f.calls, "Stars")
	f.starQueries = append(f.starQueries, q)
	return f.starPage, f.starsErr
}

func (f *fakeSource) Systems(_ context.Context, q search.SystemQuery) (search.SystemPage, error) {
	f.calls = append(f.calls, "Systems")
	f.systemQueries = append(f.systemQueries, q)
	if f.systemPageFor != nil {
		return f.systemPageFor(q), f.systemSearchErr
	}
	return f.systemPage, f.systemSearchErr
}

func (f *fakeSource) Bodies(_ context.Context, q search.BodyQuery) (search.BodyPage, error) {
	f.calls = append(f.calls, "Bodies")
	f.bodyQueries = append(f.bodyQueries, q)
	return f.bodyPage, f.bodiesErr
}

func (f *fakeSource) FindSystems(_ context.Context, name string) ([]search.System, error) {
	f.calls = append(f.calls, "FindSystems")
	f.lookups = append(f.lookups, name)
	if f.systemsByName != nil {
		return f.systemsByName[name], f.systemsErr
	}
	return f.systems, f.systemsErr
}

func (f *fakeSource) FindStationNames(_ context.Context, name string) ([]string, error) {
	f.calls = append(f.calls, "FindStationNames")
	f.nameLookups = append(f.nameLookups, name)
	return slices.Clone(f.stationNames), f.stationNamesErr
}

func (f *fakeSource) FindFactionNames(_ context.Context, name string) ([]string, error) {
	f.calls = append(f.calls, "FindFactionNames")
	f.factionLooks = append(f.factionLooks, name)
	return slices.Clone(f.factionNames[name]), f.factionNamesErr
}

func (f *fakeSource) FindBodies(_ context.Context, name string) ([]search.NamedBody, error) {
	f.calls = append(f.calls, "FindBodies")
	f.bodyLooks = append(f.bodyLooks, name)
	return slices.Clone(f.bodies), f.bodyErr
}

func (f *fakeSource) Names(_ context.Context, v search.OpenVocabulary) ([]string, error) {
	f.calls = append(f.calls, "Names")
	f.vocabs = append(f.vocabs, v)
	return slices.Clone(f.names[v]), f.namesErr
}

func (f *fakeSource) Stations(_ context.Context, q search.StationQuery) (search.StationPage, error) {
	f.calls = append(f.calls, "Stations")
	f.queries = append(f.queries, q)
	return f.page, f.stationErr
}

var (
	sol      = search.System{ID: 10477373803, Name: "Sol", X: 0, Y: 0, Z: 0}
	solati   = search.System{ID: 1, Name: "Solati", X: 1, Y: 2, Z: 3}
	shinrata = search.System{ID: 3932277478106, Name: "Shinrarta Dezhra", X: 55.71875, Y: 17.59375, Z: 27.15625}
)

func fixedNow() time.Time { return time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC) }

func goodPage() search.StationPage {
	return search.StationPage{
		Stations: []search.Station{
			{MarketID: 1, Name: "A", Class: search.ClassStation, DistanceLY: 1, LargestPad: search.PadLarge,
				Services: []search.StationService{search.ServiceRefuel}},
			{MarketID: 2, Name: "B", Class: search.ClassStation, DistanceLY: 2, LargestPad: search.PadMedium,
				Services: []search.StationService{search.ServiceRepair, search.ServiceRefuel}},
		},
		Total: 2,
	}
}

func TestResolveExactMatch(t *testing.T) {
	tests := []struct {
		name  string
		given string
		found []search.System
		want  search.System
	}{
		{"first result", "Sol", []search.System{sol, solati}, sol},
		{"not first result", "Sol", []search.System{solati, sol}, sol},
		{"ignoring case", "sOL", []search.System{solati, sol}, sol},
		{"ignoring surrounding spaces", "  shinrarta dezhra ", []search.System{shinrata}, shinrata},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := &fakeSource{systems: tc.found, page: goodPage()}
			p, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: tc.given})
			if err != nil {
				t.Fatal(err)
			}
			if p.Reference != tc.want {
				t.Errorf("Reference = %+v, want %+v", p.Reference, tc.want)
			}
			if len(src.queries) != 1 || src.queries[0].ReferenceSystem != tc.want.Name {
				t.Errorf("source queried with %+v, want reference %q", src.queries, tc.want.Name)
			}
		})
	}
}

func TestResolveRejectsNearMatch(t *testing.T) {
	// Spansh answers a misspelt name with the near match as its only result.
	src := &fakeSource{systems: []search.System{shinrata}, page: goodPage()}
	p, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Shinrata Dezra"})
	var us *search.UnknownSystemError
	if !errors.As(err, &us) {
		t.Fatalf("error = %v, want *UnknownSystemError", err)
	}
	if us.Name != "Shinrata Dezra" || !slices.Equal(us.Candidates, []string{"Shinrarta Dezhra"}) {
		t.Errorf("error = %+v, want the given name and the near match as the one candidate", *us)
	}
	if len(p.Stations) != 0 || !reflect.DeepEqual(p, search.StationPage{}) {
		t.Errorf("page = %+v, want empty", p)
	}
	if slices.Contains(src.calls, "Stations") {
		t.Error("the search ran after the system did not resolve")
	}
}

func TestResolveUnknown(t *testing.T) {
	t.Run("no results", func(t *testing.T) {
		src := &fakeSource{systems: nil}
		_, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Zzzzqqq"})
		var us *search.UnknownSystemError
		if !errors.As(err, &us) {
			t.Fatalf("error = %v, want *UnknownSystemError", err)
		}
		if us.Name != "Zzzzqqq" || len(us.Candidates) != 0 {
			t.Errorf("error = %+v, want the name and no candidates", *us)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("the search ran after the system did not resolve")
		}
	})
	t.Run("only other names", func(t *testing.T) {
		src := &fakeSource{systems: []search.System{{Name: "Decis"}, {Name: "Dewi"}, {Name: "Devi"}}}
		_, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Deci"})
		var us *search.UnknownSystemError
		if !errors.As(err, &us) {
			t.Fatalf("error = %v, want *UnknownSystemError", err)
		}
		if !slices.Equal(us.Candidates, []string{"Decis", "Dewi", "Devi"}) {
			t.Errorf("Candidates = %q, want the lookup's names in its order", us.Candidates)
		}
	})
}

func TestServiceStationsSteps(t *testing.T) {
	t.Run("in order, with the canonical name", func(t *testing.T) {
		src := &fakeSource{systems: []search.System{solati, sol}, page: goodPage()}
		q := search.StationQuery{
			ReferenceSystem: "  SOL ",
			Services:        []search.StationService{search.ServiceRefuel, search.ServiceRefuel},
			Page:            2,
		}
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems", "Stations"}) {
			t.Errorf("calls = %q, want FindSystems then Stations", src.calls)
		}
		if !slices.Equal(src.lookups, []string{"SOL"}) {
			t.Errorf("lookups = %q, want the normalised name", src.lookups)
		}
		want := search.StationQuery{
			ReferenceSystem: "Sol",
			Services:        []search.StationService{search.ServiceRefuel},
			Location:        search.LocationAny,
			Sort:            search.SortDistance,
			Limit:           search.DefaultLimit,
			Page:            2,
		}
		if len(src.queries) != 1 || !reflect.DeepEqual(src.queries[0], want) {
			t.Errorf("source query =\n%+v\nwant\n%+v", src.queries, want)
		}
		wantPage := goodPage()
		wantPage.Reference, wantPage.Page, wantPage.Limit = sol, 2, search.DefaultLimit
		if !reflect.DeepEqual(p, wantPage) {
			t.Errorf("page =\n%+v\nwant\n%+v", p, wantPage)
		}
	})
	t.Run("invalid query stops before the source", func(t *testing.T) {
		src := &fakeSource{systems: []search.System{sol}, page: goodPage()}
		_, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol", Limit: -1})
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("error = %v, want *InvalidQueryError", err)
		}
		if len(src.calls) != 0 {
			t.Errorf("calls = %q, want none", src.calls)
		}
	})
	t.Run("lookup error passes through", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("timeout")}
		src := &fakeSource{systemsErr: cause}
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol"})
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("the search ran after the lookup failed")
		}
	})
	t.Run("search error passes through with no rows", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", Err: errors.New("503")}
		src := &fakeSource{systems: []search.System{sol}, page: goodPage(), stationErr: cause}
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol"})
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
	t.Run("nil clock is allowed", func(t *testing.T) {
		src := &fakeSource{systems: []search.System{sol}, page: goodPage()}
		if _, err := search.NewService(src, nil).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol"}); err != nil {
			t.Fatal(err)
		}
	})
}

func TestServiceStationsReturnsNothingOnContractError(t *testing.T) {
	// The source ignored the large-pad filter: one row has only a medium pad.
	src := &fakeSource{systems: []search.System{sol}, page: goodPage()}
	p, err := search.NewService(src, fixedNow).Stations(context.Background(),
		search.StationQuery{ReferenceSystem: "Sol", LargePadOnly: true})
	var ce *search.SourceContractError
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v, want *SourceContractError", err)
	}
	if !reflect.DeepEqual(p, search.StationPage{}) {
		t.Errorf("page = %+v, want empty: rows must not reach the caller", p)
	}
	if !slices.Equal(src.calls, []string{"FindSystems", "Stations"}) {
		t.Errorf("calls = %q", src.calls)
	}
}
