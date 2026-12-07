package search_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The coordinates Spansh gives for these systems (probes, section 14). The
// IDs are made up.
var (
	achenar = search.System{ID: 2, Name: "Achenar", X: 67.5, Y: -119.46875, Z: 24.84375}
	colonia = search.System{ID: 3, Name: "Colonia", X: -9530.5, Y: -910.28125, Z: 19808.125}
)

func TestSystemDistanceTo(t *testing.T) {
	near := func(t *testing.T, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.0001 {
			t.Errorf("distance = %.6f, want %.4f to within 0.0001", got, want)
		}
	}
	t.Run("same_system", func(t *testing.T) {
		for _, s := range []search.System{sol, achenar, colonia} {
			if d := s.DistanceTo(s); d != 0 {
				t.Errorf("%s to itself = %g, want 0", s.Name, d)
			}
		}
	})
	t.Run("symmetric", func(t *testing.T) {
		for _, p := range [][2]search.System{{sol, achenar}, {sol, colonia}, {achenar, colonia}, {solati, shinrata}} {
			if ab, ba := p[0].DistanceTo(p[1]), p[1].DistanceTo(p[0]); ab != ba {
				t.Errorf("%s to %s = %g, back = %g, want equal", p[0].Name, p[1].Name, ab, ba)
			}
		}
	})
	t.Run("sol_to_achenar", func(t *testing.T) { near(t, sol.DistanceTo(achenar), 139.4498) })
	t.Run("sol_to_colonia", func(t *testing.T) { near(t, sol.DistanceTo(colonia), 22000.4740) })
}

func TestMinJumps(t *testing.T) {
	tests := []struct {
		name             string
		distance, rangeL float64
		want             int
	}{
		{"no_distance", 0, 60, 0},
		{"no_range", 120, 0, 0},
		{"exactly_two_jumps", 120, 60, 2},
		{"range_just_short", 120, 59.99, 3},
		{"distance_just_over", 120.0001, 60, 3},
		{"one_jump_at_the_range", 120, 120, 1},
		{"one_jump_within_the_range", 120, 500, 1},
		{"sol_to_colonia_at_60", 22000.474, 60, 367},
		// 290.29 / 10.01 is 29.000000000000004 in floating point.
		{"rounding_error_adds_no_jump", 290.29, 10.01, 29},
		// The guard: neither can reach it through Service, which works the
		// distance out from coordinates and validates the range, but the
		// function is exported.
		{"nan_distance", math.NaN(), 60, 0},
		{"nan_range", 120, math.NaN(), 0},
		{"negative_distance", -120, 60, 0},
		{"negative_range", 120, -60, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := search.MinJumps(tc.distance, tc.rangeL); got != tc.want {
				t.Errorf("MinJumps(%g, %g) = %d, want %d", tc.distance, tc.rangeL, got, tc.want)
			}
		})
	}
	// The rounding case proves something only while the division, done at
	// run time, really is a little above a whole number.
	distance, rangeL := 290.29, 10.01
	if q := distance / rangeL; q <= 29 {
		t.Errorf("290.29 / 10.01 = %v, want a little above 29, or rounding_error_adds_no_jump proves nothing", q)
	}
}

func TestNormalizeDistanceDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   search.DistanceQuery
		want search.DistanceQuery
	}{
		{"trims_both_names",
			search.DistanceQuery{From: "  Sol\t", To: " Colonia "},
			search.DistanceQuery{From: "Sol", To: "Colonia"}},
		{"range_of_zero_is_not_given",
			search.DistanceQuery{From: "Sol", To: "Colonia", JumpRangeLY: 0},
			search.DistanceQuery{From: "Sol", To: "Colonia"}},
		{"range_of_exactly_the_minimum",
			search.DistanceQuery{From: "Sol", To: "Colonia", JumpRangeLY: search.MinJumpRangeLY},
			search.DistanceQuery{From: "Sol", To: "Colonia", JumpRangeLY: search.MinJumpRangeLY}},
		{"range_kept_as_given",
			search.DistanceQuery{From: "Sol", To: "Colonia", JumpRangeLY: 60.5},
			search.DistanceQuery{From: "Sol", To: "Colonia", JumpRangeLY: 60.5}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in
			got, err := tc.in.Normalize()
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Normalize = %+v, want %+v", got, tc.want)
			}
			if tc.in != in {
				t.Errorf("Normalize changed its input to %+v", tc.in)
			}
		})
	}
}

func TestNormalizeDistanceRejects(t *testing.T) {
	q := func(from, to string, rangeLY float64) search.DistanceQuery {
		return search.DistanceQuery{From: from, To: to, JumpRangeLY: rangeLY}
	}
	tests := []struct {
		name    string
		in      search.DistanceQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"empty_from", q(" \t", "Colonia", 60), "From", search.ProblemMissing, " \t"},
		{"empty_to", q("Sol", "", 60), "To", search.ProblemMissing, ""},
		{"negative_range", q("Sol", "Colonia", -60), "JumpRangeLY", search.ProblemNegative, "-60"},
		{"range_below_minimum", q("Sol", "Colonia", 0.5), "JumpRangeLY", search.ProblemBelowMin, "0.5"},
		{"range_not_a_number", q("Sol", "Colonia", math.NaN()), "JumpRangeLY", search.ProblemNotFinite, "NaN"},
		{"infinite_range", q("Sol", "Colonia", math.Inf(1)), "JumpRangeLY", search.ProblemNotFinite, "+Inf"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("error = %v, want *InvalidQueryError", err)
			}
			if iq.Field != tc.field || iq.Problem != tc.problem || iq.Value != tc.value {
				t.Errorf("error = %+v, want %s %s %q", *iq, tc.field, tc.problem, tc.value)
			}
			if got != (search.DistanceQuery{}) {
				t.Errorf("query = %+v, want the zero query", got)
			}
		})
	}
}

func TestServiceDistance(t *testing.T) {
	// lookups answers each name as Spansh's fuzzy lookup does: the system,
	// with a neighbour of a similar name.
	lookups := func() map[string][]search.System {
		return map[string][]search.System{
			"Sol":     {solati, sol},
			"sol":     {solati, sol},
			"Colonia": {colonia},
			"Achenar": {achenar},
			// A misspelt name gets the near match as its only result.
			"Shinrata Dezra": {shinrata},
		}
	}
	run := func(t *testing.T, q search.DistanceQuery) (*fakeSource, search.SystemDistance, error) {
		t.Helper()
		src := &fakeSource{systemsByName: lookups()}
		d, err := search.NewService(src, fixedNow).Distance(context.Background(), q)
		return src, d, err
	}

	t.Run("two_systems", func(t *testing.T) {
		src, d, err := run(t, search.DistanceQuery{From: " Sol ", To: "Achenar"})
		if err != nil {
			t.Fatal(err)
		}
		want := search.SystemDistance{From: sol, To: achenar, LY: sol.DistanceTo(achenar)}
		if d != want {
			t.Errorf("Distance = %+v, want %+v", d, want)
		}
		if !slices.Equal(src.lookups, []string{"Sol", "Achenar"}) {
			t.Errorf("lookups = %q, want From then To, trimmed", src.lookups)
		}
		if !slices.Equal(src.calls, []string{"FindSystems", "FindSystems"}) {
			t.Errorf("calls = %q, want two lookups and nothing else", src.calls)
		}
	})
	t.Run("with_jump_range", func(t *testing.T) {
		_, d, err := run(t, search.DistanceQuery{From: "Sol", To: "Colonia", JumpRangeLY: 60})
		if err != nil {
			t.Fatal(err)
		}
		if d.From != sol || d.To != colonia || d.JumpRangeLY != 60 || d.MinJumps != 367 {
			t.Errorf("Distance = %+v, want Sol to Colonia at 60 ly a jump, 367 jumps", d)
		}
		if math.Abs(d.LY-22000.4740) > 0.0001 {
			t.Errorf("LY = %.6f, want 22000.4740", d.LY)
		}
	})
	t.Run("same_system", func(t *testing.T) {
		_, d, err := run(t, search.DistanceQuery{From: "Sol", To: "sol", JumpRangeLY: 60})
		if err != nil {
			t.Fatal(err)
		}
		want := search.SystemDistance{From: sol, To: sol, JumpRangeLY: 60}
		if d != want {
			t.Errorf("Distance = %+v, want %+v", d, want)
		}
	})
	for _, tc := range []struct {
		name  string
		q     search.DistanceQuery
		field string
	}{
		{"near_match_from", search.DistanceQuery{From: "Shinrata Dezra", To: "Sol"}, "From"},
		{"near_match_to", search.DistanceQuery{From: "Sol", To: "Shinrata Dezra"}, "To"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, d, err := run(t, tc.q)
			var us *search.UnknownSystemError
			if !errors.As(err, &us) {
				t.Fatalf("error = %v, want *UnknownSystemError", err)
			}
			want := search.UnknownSystemError{Field: tc.field, Name: "Shinrata Dezra", Candidates: []string{"Shinrarta Dezhra"}}
			if !reflect.DeepEqual(*us, want) {
				t.Errorf("error = %+v, want %+v", *us, want)
			}
			if d != (search.SystemDistance{}) {
				t.Errorf("Distance = %+v, want the zero answer", d)
			}
		})
	}
	t.Run("invalid_makes_no_lookup", func(t *testing.T) {
		for _, q := range []search.DistanceQuery{
			{From: "", To: "Sol"},
			{From: "Sol", To: "Colonia", JumpRangeLY: 0.5},
		} {
			src, d, err := run(t, q)
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("%+v: error = %v, want *InvalidQueryError", q, err)
			}
			if len(src.calls) != 0 {
				t.Errorf("%+v: calls = %q, want none", q, src.calls)
			}
			if d != (search.SystemDistance{}) {
				t.Errorf("%+v: Distance = %+v, want the zero answer", q, d)
			}
		}
	})
	t.Run("lookup_fails", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("timeout")}
		src := &fakeSource{systemsByName: lookups(), systemsErr: cause}
		d, err := search.NewService(src, fixedNow).Distance(context.Background(), search.DistanceQuery{From: "Sol", To: "Colonia"})
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if d != (search.SystemDistance{}) {
			t.Errorf("Distance = %+v, want the zero answer", d)
		}
		if !slices.Equal(src.calls, []string{"FindSystems"}) {
			t.Errorf("calls = %q, want the one failed lookup", src.calls)
		}
	})
}

func TestUnknownSystemErrorNamesItsArgument(t *testing.T) {
	// Each lookup for Sol answers with Solati only, and each for Colonia with
	// Colonia, so Sol never resolves.
	run := func(do func(*search.Service) error) error {
		src := &fakeSource{systemsByName: map[string][]search.System{
			"Sol":     {solati},
			"Colonia": {colonia},
		}}
		return do(search.NewService(src, fixedNow))
	}
	ctx := context.Background()
	tests := []struct {
		name  string
		do    func(*search.Service) error
		field string
	}{
		{"stations", func(s *search.Service) error {
			_, err := s.Stations(ctx, search.StationQuery{ReferenceSystem: "Sol"})
			return err
		}, "ReferenceSystem"},
		{"bodies", func(s *search.Service) error {
			_, err := s.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol"})
			return err
		}, "ReferenceSystem"},
		{"systems", func(s *search.Service) error {
			_, err := s.Systems(ctx, search.SystemQuery{ReferenceSystem: "Sol"})
			return err
		}, "ReferenceSystem"},
		{"stars", func(s *search.Service) error {
			_, err := s.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol"})
			return err
		}, "ReferenceSystem"},
		{"from", func(s *search.Service) error {
			_, err := s.Distance(ctx, search.DistanceQuery{From: "Sol", To: "Colonia"})
			return err
		}, "From"},
		{"to", func(s *search.Service) error {
			_, err := s.Distance(ctx, search.DistanceQuery{From: "Colonia", To: "Sol"})
			return err
		}, "To"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := run(tc.do)
			var us *search.UnknownSystemError
			if !errors.As(err, &us) {
				t.Fatalf("error = %v, want *UnknownSystemError", err)
			}
			if us.Field != tc.field || us.Name != "Sol" {
				t.Errorf("error = %+v, want the field %s and the name Sol", *us, tc.field)
			}
		})
	}
}
