package search_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

func starSource(page search.StarPage) *fakeSource {
	return &fakeSource{systems: []search.System{sol}, starPage: page}
}

// strictStarRaw asks for something of every kind VerifyStars checks, as a
// caller writes it.
func strictStarRaw() search.StarQuery {
	return search.StarQuery{
		ReferenceSystem: "  SOL ",
		MaxDistanceLY:   50,
		Kinds:           []search.StarKind{search.StarWhiteDwarf, search.StarNeutron},
		MainStarOnly:    true,
		MaxArrivalLS:    1000,
		Limit:           3,
	}
}

// strictStarQuery is strictStarRaw as the source receives it: normalised,
// with the reference system's canonical name.
func strictStarQuery(t *testing.T) search.StarQuery {
	t.Helper()
	src := starSource(search.StarPage{})
	if _, err := search.NewService(src, fixedNow).Stars(context.Background(), strictStarRaw()); err != nil {
		t.Fatal(err)
	}
	if len(src.starQueries) != 1 {
		t.Fatalf("source queried %d times, want once", len(src.starQueries))
	}
	return src.starQueries[0]
}

// strictStar is a main-star white dwarf that satisfies strictStarQuery at the
// given distance.
func strictStar(id uint64, distance float64) search.Star {
	return search.Star{
		ID:              36037595806580000 + id,
		Name:            "Star " + string(rune('A'+id%26)),
		SystemName:      "System " + string(rune('A'+id%26)),
		Kind:            search.StarWhiteDwarf,
		Subtype:         "White Dwarf (DA) Star",
		SpectralClass:   "DA6",
		LuminosityClass: "VII",
		MainStar:        true,
		DistanceLY:      distance,
		ArrivalLS:       0,
		UpdatedAt:       time.Date(2026, 12, 4, 15, 8, 17, 0, time.UTC),
	}
}

// strictStarPage holds three rows that satisfy strictStarQuery: two white
// dwarfs and, between them, a neutron star.
func strictStarPage() search.StarPage {
	neutron := strictStar(2, 8.5)
	neutron.Kind, neutron.Subtype, neutron.SpectralClass, neutron.LuminosityClass = search.StarNeutron, "Neutron Star", "N0", ""
	neutron.ArrivalLS = 1000
	return search.StarPage{
		Stars: []search.Star{strictStar(1, 8.5), neutron, strictStar(3, 40)},
		Total: 17,
		Limit: 3,
	}
}

func TestScoopableKinds(t *testing.T) {
	want := []search.StarKind{
		search.StarO, search.StarB, search.StarA, search.StarF, search.StarG, search.StarK, search.StarM,
	}
	for _, k := range search.AllStarKinds() {
		if got := k.Scoopable(); got != slices.Contains(want, k) {
			t.Errorf("%s.Scoopable() = %t, want %t", k, got, !got)
		}
	}
	if got := search.ScoopableStarKinds(); !slices.Equal(got, want) {
		t.Errorf("ScoopableStarKinds = %q, want %q", got, want)
	}
	t.Run("in the order of AllStarKinds", func(t *testing.T) {
		got := search.ScoopableStarKinds()
		last := -1
		for _, k := range got {
			i := slices.Index(search.AllStarKinds(), k)
			if i <= last {
				t.Fatalf("ScoopableStarKinds = %q is not in the order of AllStarKinds", got)
			}
			last = i
		}
	})
	t.Run("a kind outside the set is not scoopable", func(t *testing.T) {
		for _, k := range []search.StarKind{"", "O", "G2", "carbon_star"} {
			if k.Scoopable() {
				t.Errorf("StarKind(%q).Scoopable() = true, want false", k)
			}
		}
	})
	t.Run("each call returns a new slice", func(t *testing.T) {
		got := search.ScoopableStarKinds()
		got[0] = search.StarBlackHole
		if again := search.ScoopableStarKinds(); again[0] != search.StarO {
			t.Errorf("changing a returned slice changed the set: first value is now %q", again[0])
		}
	})
}

// nearestStars is the order Normalize gives a star query that names none.
var nearestStars = search.SortOrder[search.StarOrder]{By: search.StarOrderDistance, Direction: search.SortAscending}

func TestNormalizeStarDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   search.StarQuery
		want search.StarQuery
	}{
		{
			name: "bare query",
			in:   search.StarQuery{ReferenceSystem: "Sol"},
			want: search.StarQuery{ReferenceSystem: "Sol", Limit: search.DefaultLimit, Sort: nearestStars},
		},
		{
			name: "reference system trimmed",
			in:   search.StarQuery{ReferenceSystem: " Barnard's Star\t"},
			want: search.StarQuery{ReferenceSystem: "Barnard's Star", Limit: search.DefaultLimit, Sort: nearestStars},
		},
		{
			name: "given values kept",
			in: search.StarQuery{
				ReferenceSystem: "Achenar",
				MaxDistanceLY:   100,
				Kinds:           []search.StarKind{search.StarBlackHole, search.StarO, search.StarCarbon},
				MainStarOnly:    true,
				MaxArrivalLS:    5000,
				Limit:           search.MaxLimit,
				Page:            3,
			},
			want: search.StarQuery{
				ReferenceSystem: "Achenar",
				MaxDistanceLY:   100,
				Kinds:           []search.StarKind{search.StarBlackHole, search.StarO, search.StarCarbon},
				MainStarOnly:    true,
				MaxArrivalLS:    5000,
				Limit:           search.MaxLimit,
				Sort:            nearestStars,
				Page:            3,
			},
		},
		{
			name: "a repeated kind asked for once, at the first place",
			in: search.StarQuery{
				ReferenceSystem: "Sol",
				Kinds:           []search.StarKind{search.StarNeutron, search.StarWhiteDwarf, search.StarNeutron, search.StarWhiteDwarf},
			},
			want: search.StarQuery{
				ReferenceSystem: "Sol",
				Kinds:           []search.StarKind{search.StarNeutron, search.StarWhiteDwarf},
				Limit:           search.DefaultLimit,
				Sort:            nearestStars,
			},
		},
		{
			name: "every kind",
			in:   search.StarQuery{ReferenceSystem: "Sol", Kinds: search.AllStarKinds()},
			want: search.StarQuery{ReferenceSystem: "Sol", Kinds: search.AllStarKinds(), Limit: search.DefaultLimit, Sort: nearestStars},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Normalize =\n%+v\nwant\n%+v", got, tc.want)
			}
			again, err := got.Normalize()
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Errorf("Normalize is not idempotent: %+v, %v", again, err)
			}
		})
	}
	t.Run("the caller's query is not changed or shared", func(t *testing.T) {
		in := strictStarRaw()
		in.Kinds = append(in.Kinds, search.StarWhiteDwarf)
		before := strictStarRaw()
		before.Kinds = append(before.Kinds, search.StarWhiteDwarf)
		got, err := in.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(in, before) {
			t.Errorf("Normalize changed the caller's query:\n%+v\nwas\n%+v", in, before)
		}
		got.Kinds[0] = search.StarBlackHole
		if !reflect.DeepEqual(in, before) {
			t.Errorf("changing the normalised query changed the caller's:\n%+v\nwas\n%+v", in, before)
		}
	})
}

func TestNormalizeStarRejects(t *testing.T) {
	with := func(mod func(q *search.StarQuery)) search.StarQuery {
		q := search.StarQuery{ReferenceSystem: "Sol"}
		mod(&q)
		return q
	}
	tests := []struct {
		name    string
		in      search.StarQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"no reference system", search.StarQuery{ReferenceSystem: " \t"},
			"ReferenceSystem", search.ProblemMissing, " \t"},
		{"negative distance", with(func(q *search.StarQuery) { q.MaxDistanceLY = -1 }),
			"MaxDistanceLY", search.ProblemNegative, "-1"},
		{"distance not a number", with(func(q *search.StarQuery) { q.MaxDistanceLY = math.NaN() }),
			"MaxDistanceLY", search.ProblemNotFinite, "NaN"},
		{"infinite distance", with(func(q *search.StarQuery) { q.MaxDistanceLY = math.Inf(1) }),
			"MaxDistanceLY", search.ProblemNotFinite, "+Inf"},
		{"negative arrival limit", with(func(q *search.StarQuery) { q.MaxArrivalLS = -0.5 }),
			"MaxArrivalLS", search.ProblemNegative, "-0.5"},
		{"arrival limit not a number", with(func(q *search.StarQuery) { q.MaxArrivalLS = math.NaN() }),
			"MaxArrivalLS", search.ProblemNotFinite, "NaN"},
		{"infinite arrival limit", with(func(q *search.StarQuery) { q.MaxArrivalLS = math.Inf(-1) }),
			"MaxArrivalLS", search.ProblemNotFinite, "-Inf"},
		{"kind outside its set", with(func(q *search.StarQuery) {
			q.Kinds = []search.StarKind{search.StarNeutron, "Neutron Star"}
		}), "Kinds", search.ProblemNotInSet, "Neutron Star"},
		{"kind in upper case", with(func(q *search.StarQuery) { q.Kinds = []search.StarKind{"M"} }),
			"Kinds", search.ProblemNotInSet, "M"},
		{"empty kind", with(func(q *search.StarQuery) { q.Kinds = []search.StarKind{""} }),
			"Kinds", search.ProblemNotInSet, ""},
		{"negative limit", with(func(q *search.StarQuery) { q.Limit = -1 }),
			"Limit", search.ProblemNegative, "-1"},
		{"limit above the most", with(func(q *search.StarQuery) { q.Limit = search.MaxLimit + 1 }),
			"Limit", search.ProblemAboveMax, "26"},
		{"negative page", with(func(q *search.StarQuery) { q.Page = -1 }),
			"Page", search.ProblemNegative, "-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("Normalize error = %v, want *InvalidQueryError", err)
			}
			if iq.Field != tc.field || iq.Problem != tc.problem || iq.Value != tc.value {
				t.Errorf("error = %+v, want field %q, problem %q, value %q", *iq, tc.field, tc.problem, tc.value)
			}
			if !reflect.DeepEqual(got, search.StarQuery{}) {
				t.Errorf("Normalize returned a query with its error: %+v", got)
			}
			src := starSource(strictStarPage())
			p, err := search.NewService(src, fixedNow).Stars(context.Background(), tc.in)
			if !errors.As(err, &iq) {
				t.Errorf("Service error = %v, want *InvalidQueryError", err)
			}
			if len(src.calls) != 0 {
				t.Errorf("calls = %q, want none", src.calls)
			}
			if !reflect.DeepEqual(p, search.StarPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
}

func TestVerifyStarsAccepts(t *testing.T) {
	t.Run("rows that satisfy every filter", func(t *testing.T) {
		if err := search.VerifyStars(strictStarQuery(t), strictStarPage()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty page", func(t *testing.T) {
		if err := search.VerifyStars(strictStarQuery(t), search.StarPage{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("limits met exactly or within rounding", func(t *testing.T) {
		p := strictStarPage()
		p.Stars[2].DistanceLY = 50.0001
		p.Stars[0].ArrivalLS = 1000.0004
		if err := search.VerifyStars(strictStarQuery(t), p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a row of unknown kind when no kind was asked for", func(t *testing.T) {
		q := strictStarQuery(t)
		q.Kinds = nil
		p := strictStarPage()
		p.Stars[1].Kind, p.Stars[1].Subtype = "", "Some New Star"
		if err := search.VerifyStars(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a star that is not the main star when main stars were not asked for", func(t *testing.T) {
		q := strictStarQuery(t)
		q.MainStarOnly = false
		p := strictStarPage()
		p.Stars[0].MainStar = false
		p.Stars[0].ArrivalLS = 999
		if err := search.VerifyStars(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a query with no filters takes any star", func(t *testing.T) {
		q, err := search.StarQuery{ReferenceSystem: "Sol"}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		far := strictStar(4, 900)
		far.Kind, far.Subtype, far.MainStar, far.ArrivalLS = search.StarM, "M (Red dwarf) Star", false, 250000
		p := search.StarPage{Stars: []search.Star{strictStar(1, 8.5), far}}
		if err := search.VerifyStars(q, p); err != nil {
			t.Fatal(err)
		}
	})
}

func TestVerifyStarsRejects(t *testing.T) {
	tests := []struct {
		name   string
		mod    func(q *search.StarQuery, p *search.StarPage)
		detail string // part of the error's Detail
	}{
		{"a row beyond the distance", func(_ *search.StarQuery, p *search.StarPage) {
			p.Stars[2].DistanceLY = 50.5
		}, `row 2 (star 36037595806580003, "Star D"): distance 50.5 ly is beyond the limit of 50 ly`},
		{"a kind not asked for", func(_ *search.StarQuery, p *search.StarPage) {
			p.Stars[1].Kind, p.Stars[1].Subtype = search.StarBlackHole, "Black Hole"
		}, `row 1 (star 36037595806580002, "Star C"): kind "black_hole" (subtype "Black Hole") is not one of [white_dwarf neutron_star]`},
		{"a row of unknown kind when kinds were asked for", func(_ *search.StarQuery, p *search.StarPage) {
			p.Stars[0].Kind, p.Stars[0].Subtype = "", "Some New Star"
		}, `row 0 (star 36037595806580001, "Star B"): kind "" (subtype "Some New Star") is not one of [white_dwarf neutron_star]`},
		{"a star that is not the main star when only main stars were asked for", func(_ *search.StarQuery, p *search.StarPage) {
			p.Stars[1].MainStar = false
		}, `row 1 (star 36037595806580002, "Star C"): is not the main star of its system, and only main stars were asked for`},
		{"a row beyond the arrival limit", func(_ *search.StarQuery, p *search.StarPage) {
			p.Stars[0].ArrivalLS = 1500
		}, `row 0 (star 36037595806580001, "Star B"): arrival distance 1500 ls is beyond the limit of 1000 ls`},
		{"more rows than the limit", func(_ *search.StarQuery, p *search.StarPage) {
			p.Stars = append(p.Stars, strictStar(4, 45))
		}, "4 rows on a page of at most 3"},
		{"rows out of order", func(_ *search.StarQuery, p *search.StarPage) {
			p.Stars[1].DistanceLY = 45
		}, "rows 1 and 2 are not in order of distance: 45 ly before 40 ly"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q, p := strictStarQuery(t), strictStarPage()
			if err := search.VerifyStars(q, p); err != nil {
				t.Fatalf("the unchanged page fails: %v", err)
			}
			tc.mod(&q, &p)
			err := search.VerifyStars(q, p)
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("VerifyStars = %v, want *SourceContractError", err)
			}
			if ce.Source != "" {
				t.Errorf("Source = %q, want empty: verification does not know the source", ce.Source)
			}
			if !strings.Contains(ce.Detail, tc.detail) {
				t.Errorf("Detail = %q, want it to contain %q", ce.Detail, tc.detail)
			}
		})
	}
}

func TestServiceStarsSteps(t *testing.T) {
	t.Run("in order, with the canonical name", func(t *testing.T) {
		src := starSource(strictStarPage())
		src.systems = []search.System{solati, sol}
		q := strictStarRaw()
		q.Kinds = append(q.Kinds, search.StarWhiteDwarf)
		q.Page = 2
		before := slices.Clone(q.Kinds)
		p, err := search.NewService(src, fixedNow).Stars(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems", "Stars"}) {
			t.Errorf("calls = %q, want the system, then the search, and no list of names", src.calls)
		}
		if !slices.Equal(src.lookups, []string{"SOL"}) {
			t.Errorf("lookups = %q, want the normalised name", src.lookups)
		}
		want := search.StarQuery{
			ReferenceSystem: "Sol",
			MaxDistanceLY:   50,
			Kinds:           []search.StarKind{search.StarWhiteDwarf, search.StarNeutron},
			MainStarOnly:    true,
			MaxArrivalLS:    1000,
			Limit:           3,
			Sort:            nearestStars,
			Page:            2,
		}
		if len(src.starQueries) != 1 || !reflect.DeepEqual(src.starQueries[0], want) {
			t.Errorf("source query =\n%+v\nwant\n%+v", src.starQueries, want)
		}
		if !slices.Equal(q.Kinds, before) {
			t.Errorf("the caller's kinds changed to %q", q.Kinds)
		}
		wantPage := strictStarPage()
		wantPage.Reference, wantPage.Page, wantPage.Limit = sol, 2, 3
		if !reflect.DeepEqual(p, wantPage) {
			t.Errorf("page =\n%+v\nwant\n%+v", p, wantPage)
		}
	})
	t.Run("the source's paging fields are replaced", func(t *testing.T) {
		page := strictStarPage()
		page.Reference, page.Page, page.Limit = solati, 7, 25
		page.TotalIsCapped = true
		src := starSource(page)
		p, err := search.NewService(src, fixedNow).Stars(context.Background(), search.StarQuery{ReferenceSystem: "sol"})
		if err != nil {
			t.Fatal(err)
		}
		if p.Reference != sol || p.Page != 0 || p.Limit != search.DefaultLimit || p.Total != 17 || !p.TotalIsCapped {
			t.Errorf("page = %+v, want Sol, page 0, the default limit, and the source's total, capped", p)
		}
	})
	t.Run("invalid query stops before the source", func(t *testing.T) {
		src := starSource(strictStarPage())
		_, err := search.NewService(src, fixedNow).Stars(context.Background(), search.StarQuery{ReferenceSystem: "Sol", Limit: -1})
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("error = %v, want *InvalidQueryError", err)
		}
		if len(src.calls) != 0 {
			t.Errorf("calls = %q, want none", src.calls)
		}
	})
	t.Run("an unknown system stops before the search", func(t *testing.T) {
		src := starSource(strictStarPage())
		src.systems = []search.System{solati}
		p, err := search.NewService(src, fixedNow).Stars(context.Background(), strictStarRaw())
		var us *search.UnknownSystemError
		if !errors.As(err, &us) {
			t.Fatalf("error = %v, want *UnknownSystemError", err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems"}) {
			t.Errorf("calls = %q, want the lookup only", src.calls)
		}
		if !reflect.DeepEqual(p, search.StarPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
	t.Run("lookup error passes through", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("timeout")}
		src := starSource(strictStarPage())
		src.systemsErr = cause
		p, err := search.NewService(src, fixedNow).Stars(context.Background(), strictStarRaw())
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.StarPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
		if slices.Contains(src.calls, "Stars") {
			t.Error("the search ran after the lookup failed")
		}
	})
	t.Run("search error passes through with no rows", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", Err: errors.New("503")}
		src := starSource(strictStarPage())
		src.starsErr = cause
		p, err := search.NewService(src, fixedNow).Stars(context.Background(), strictStarRaw())
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.StarPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
}

func TestServiceStarsReturnsNothingOnContractError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mod    func(p *search.StarPage)
		detail string
	}{
		{"the source ignored the kind filter", func(p *search.StarPage) {
			p.Stars[2].Kind, p.Stars[2].Subtype = search.StarM, "M (Red dwarf) Star"
		}, `kind "m" (subtype "M (Red dwarf) Star") is not one of`},
		{"the source ignored the main star filter", func(p *search.StarPage) {
			p.Stars[0].MainStar = false
		}, "is not the main star of its system"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := strictStarPage()
			tc.mod(&page)
			src := starSource(page)
			p, err := search.NewService(src, fixedNow).Stars(context.Background(), strictStarRaw())
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error = %v, want *SourceContractError", err)
			}
			if !strings.Contains(ce.Detail, tc.detail) {
				t.Errorf("Detail = %q, want it to contain %q", ce.Detail, tc.detail)
			}
			if !reflect.DeepEqual(p, search.StarPage{}) {
				t.Errorf("page = %+v, want empty: rows must not reach the caller", p)
			}
			if !slices.Equal(src.calls, []string{"FindSystems", "Stars"}) {
				t.Errorf("calls = %q", src.calls)
			}
		})
	}
}
