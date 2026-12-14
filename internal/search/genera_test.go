package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestBodyQueryGenera checks how Normalize reads BodyQuery.Genera and which
// queries ReadsGenera says read genera.
func TestBodyQueryGenera(t *testing.T) {
	normalize := func(gs ...search.Genus) (search.BodyQuery, error) {
		return search.BodyQuery{ReferenceSystem: "Sol", Genera: gs}.Normalize()
	}

	t.Run("max_genera_is_three", func(t *testing.T) {
		if search.MaxGenera != 3 {
			t.Errorf("MaxGenera = %d, want 3", search.MaxGenera)
		}
		if _, err := normalize(search.GenusBacterium, search.GenusFungoida, search.GenusStratum); err != nil {
			t.Errorf("MaxGenera genera: %v", err)
		}
	})
	t.Run("in_set", func(t *testing.T) {
		n, err := normalize(search.GenusBrainTrees, search.GenusBacterium)
		if err != nil {
			t.Fatal(err)
		}
		if want := []search.Genus{"brain_trees", "bacterium"}; !slices.Equal(n.Genera, want) {
			t.Errorf("Genera = %v, want %v, in the order given", n.Genera, want)
		}
	})
	t.Run("repeats_dropped", func(t *testing.T) {
		n, err := normalize(search.GenusStratum, search.GenusBacterium, search.GenusStratum)
		if err != nil {
			t.Fatal(err)
		}
		if want := []search.Genus{"stratum", "bacterium"}; !slices.Equal(n.Genera, want) {
			t.Errorf("Genera = %v, want %v, the first of each", n.Genera, want)
		}
	})
	t.Run("none_is_nil", func(t *testing.T) {
		n, err := normalize()
		if err != nil {
			t.Fatal(err)
		}
		if n.Genera != nil {
			t.Errorf("Genera = %#v, want nil", n.Genera)
		}
	})
	t.Run("outside_set", func(t *testing.T) {
		for _, g := range []search.Genus{"Bacterial", "bacterial", "radicoida", "Bacterium", "bark mounds", ""} {
			_, err := normalize(search.GenusStratum, g)
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("%q: error = %v, want *InvalidQueryError", g, err)
			}
			if iq.Field != "Genera" || iq.Problem != search.ProblemNotInSet || iq.Value != string(g) {
				t.Errorf("%q: error = %+v, want field Genera, not in set, value %q", g, *iq, g)
			}
		}
	})
	t.Run("more_than_max", func(t *testing.T) {
		// Four values: more than the most, though each is in the set. The
		// count is refused before a value is read, so a repeat counts.
		for _, gs := range [][]search.Genus{
			{"aleoida", "amphora", "anemone", "bacterium"},
			{"stratum", "stratum", "stratum", "stratum"},
			{"aleoida", "amphora", "anemone", "nonsense"},
		} {
			_, err := normalize(gs...)
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("%v: error = %v, want *InvalidQueryError", gs, err)
			}
			if iq.Field != "Genera" || iq.Problem != search.ProblemAboveMax || iq.Value != "4" {
				t.Errorf("%v: error = %+v, want field Genera, above max, value 4", gs, *iq)
			}
		}
	})
	t.Run("copied", func(t *testing.T) {
		in := []search.Genus{search.GenusStratum, search.GenusBacterium}
		n, err := normalize(in...)
		if err != nil {
			t.Fatal(err)
		}
		n.Genera[0] = search.GenusTubus
		if in[0] != search.GenusStratum {
			t.Errorf("changing the normalised Genera changed the caller's: %v", in)
		}
	})

	reads := func(q search.BodyQuery) bool {
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		return n.ReadsGenera()
	}
	base := search.BodyQuery{ReferenceSystem: "Sol"}
	t.Run("reads_with_genera", func(t *testing.T) {
		q := base
		q.Genera = []search.Genus{search.GenusOsseus}
		if !reads(q) {
			t.Error("a query with genera does not read genera")
		}
	})
	t.Run("reads_with_biological_signals", func(t *testing.T) {
		q := base
		q.Signals = []search.SignalFilter{{Kind: search.SignalGeological}, {Kind: search.SignalBiological}}
		if !reads(q) {
			t.Error("a query with a biological signal filter does not read genera")
		}
	})
	t.Run("reads_not_with_other_signals", func(t *testing.T) {
		q := base
		q.Signals = []search.SignalFilter{{Kind: search.SignalGeological}, {Kind: search.SignalHuman}, {Kind: search.SignalOther}}
		if reads(q) {
			t.Error("a query with no biological signal filter reads genera")
		}
	})
	t.Run("reads_not_otherwise", func(t *testing.T) {
		q := base
		q.Materials = []search.MaterialFilter{{Name: "Iron"}}
		q.Volcanism = []string{"Water Geysers"}
		if reads(q) {
			t.Error("a query without genera or biological signals reads genera")
		}
		if (search.BodyQuery{}).ReadsGenera() {
			t.Error("the zero query reads genera")
		}
	})
}

// TestVerifyBodyGenera checks what verification reads of a row's genera.
func TestVerifyBodyGenera(t *testing.T) {
	genusQuery := func(gs ...search.Genus) search.BodyQuery {
		return bodyServiced(t, search.BodyQuery{ReferenceSystem: "Sol", Genera: gs, Limit: 3})
	}
	row := func(gs ...search.Genus) search.Body {
		return search.Body{ID: 7, Name: "Body G", SystemName: "Somewhere", Type: "Planet", DistanceLY: 5, Genera: gs}
	}
	verify := func(q search.BodyQuery, rows ...search.Body) error {
		return search.VerifyBodies(q, search.BodyPage{Bodies: rows, Limit: q.Limit})
	}
	wantBreach := func(t *testing.T, err error, detail string) {
		t.Helper()
		var sc *search.SourceContractError
		if !errors.As(err, &sc) {
			t.Fatalf("error = %v, want *SourceContractError", err)
		}
		if !strings.Contains(sc.Detail, "row 0 (body 7, \"Body G\"): ") || !strings.Contains(sc.Detail, detail) {
			t.Errorf("detail = %q, want the row and %q", sc.Detail, detail)
		}
	}

	t.Run("holds_one_asked", func(t *testing.T) {
		q := genusQuery(search.GenusBacterium, search.GenusFungoida)
		if err := verify(q, row(search.GenusOsseus, search.GenusFungoida)); err != nil {
			t.Error(err)
		}
	})
	t.Run("holds_none_asked", func(t *testing.T) {
		q := genusQuery(search.GenusBacterium, search.GenusFungoida)
		wantBreach(t, verify(q, row(search.GenusOsseus)), "holds no genus of [bacterium fungoida]")
	})
	t.Run("holds_no_genus", func(t *testing.T) {
		q := genusQuery(search.GenusBacterium)
		wantBreach(t, verify(q, row()), "holds no genus of [bacterium]")
	})
	t.Run("a_star", func(t *testing.T) {
		q := genusQuery(search.GenusBacterium)
		star := row()
		star.Type = "Star"
		wantBreach(t, verify(q, star), "holds no genus of [bacterium]")
	})
	t.Run("not_read_holds_none", func(t *testing.T) {
		q := bodyServiced(t, search.BodyQuery{ReferenceSystem: "Sol", Limit: 3})
		if err := verify(q, row()); err != nil {
			t.Error(err)
		}
	})
	t.Run("not_read_holds_some", func(t *testing.T) {
		q := bodyServiced(t, search.BodyQuery{
			ReferenceSystem: "Sol", Limit: 3,
			Signals: []search.SignalFilter{{Kind: search.SignalGeological}},
		})
		b := row(search.GenusBacterium)
		b.Signals = []search.SignalCount{{Kind: search.SignalGeological, Count: 1}}
		wantBreach(t, verify(q, b), "lists 1 genera, which the query did not ask for")
	})
	t.Run("biological_keeps_them", func(t *testing.T) {
		q := bodyServiced(t, search.BodyQuery{
			ReferenceSystem: "Sol", Limit: 3,
			Signals: []search.SignalFilter{{Kind: search.SignalBiological}},
		})
		b := row(search.GenusBacterium, search.GenusStratum)
		b.Signals = []search.SignalCount{{Kind: search.SignalBiological, Count: 2}}
		if err := verify(q, b); err != nil {
			t.Error(err)
		}
		// A row with none is as good: a source may list none.
		b.Genera = nil
		if err := verify(q, b); err != nil {
			t.Error(err)
		}
	})
	t.Run("service_keeps_them", func(t *testing.T) {
		b := row(search.GenusStratum, search.GenusBacterium)
		src := bodySource(search.BodyPage{Bodies: []search.Body{b}, Total: 1, Limit: 3})
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), search.BodyQuery{
			ReferenceSystem: "Sol", Limit: 3, Genera: []search.Genus{search.GenusBacterium},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Bodies) != 1 || !reflect.DeepEqual(p.Bodies[0].Genera, []search.Genus{"stratum", "bacterium"}) {
			t.Errorf("rows = %+v, want one row with its genera as the source gave them", p.Bodies)
		}
		if len(src.bodyQueries) != 1 || !slices.Equal(src.bodyQueries[0].Genera, []search.Genus{"bacterium"}) {
			t.Errorf("the source's query = %+v, want the genera as given", src.bodyQueries)
		}
	})
}
