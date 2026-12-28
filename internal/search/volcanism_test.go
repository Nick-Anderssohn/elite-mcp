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

// The tests of this file cover the volcanism and atmosphere filters of a
// body search.

// volcanismNames are spellings from Spansh's bodies volcanism_type list.
var volcanismNames = []string{"Major Water Geysers", "Minor Water Geysers", "No volcanism", "Rocky Magma", "Water Geysers"}

// atmosphereNames are spellings from Spansh's bodies atmosphere list.
var atmosphereNames = []string{"Ammonia", "No atmosphere", "Thick Ammonia", "Thin Ammonia", "Thin Carbon dioxide"}

// volcanismSource is bodySource with the volcanism and atmosphere lists too.
func volcanismSource(page search.BodyPage) *fakeSource {
	src := bodySource(page)
	src.names[search.VocabVolcanism] = volcanismNames
	src.names[search.VocabAtmosphere] = atmosphereNames
	return src
}

// wantInvalid fails the test unless err is an *InvalidQueryError for field,
// problem and value.
func wantInvalid(t *testing.T, err error, field string, problem search.Problem, value string) {
	t.Helper()
	var iq *search.InvalidQueryError
	if !errors.As(err, &iq) {
		t.Fatalf("error = %v, want *InvalidQueryError", err)
	}
	if iq.Field != field || iq.Problem != problem || iq.Value != value {
		t.Errorf("error = %+v, want field %q, problem %q, value %q", *iq, field, problem, value)
	}
}

// wantBreach fails the test unless err is a *SourceContractError whose
// detail mentions part.
func wantBreach(t *testing.T, err error, part string) {
	t.Helper()
	var ce *search.SourceContractError
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v, want *SourceContractError", err)
	}
	if !strings.Contains(ce.Detail, part) {
		t.Errorf("detail = %q, want it to mention %q", ce.Detail, part)
	}
}

func TestNormalizeBodyVolcanismAndAtmosphere(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		in := search.BodyQuery{
			ReferenceSystem: "Sol",
			Volcanism:       []string{" water geysers ", "Rocky Magma", "water geysers"},
			Atmospheres:     []string{"\tThin Ammonia", "Thin Ammonia ", "No atmosphere"},
		}
		before := in
		before.Volcanism, before.Atmospheres = slices.Clone(in.Volcanism), slices.Clone(in.Atmospheres)

		got, err := in.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		want := search.BodyQuery{
			ReferenceSystem: "Sol",
			Volcanism:       []string{"water geysers", "Rocky Magma"},
			Atmospheres:     []string{"Thin Ammonia", "No atmosphere"},
			Limit:           search.DefaultLimit,
			Sort:            nearestBodies,
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Normalize =\n%+v\nwant\n%+v", got, want)
		}
		got.Volcanism[0], got.Atmospheres[0] = "changed", "changed"
		if !reflect.DeepEqual(in, before) {
			t.Errorf("Normalize changed or shares the caller's query: %+v, was %+v", in, before)
		}
		none, err := search.BodyQuery{ReferenceSystem: "Sol"}.Normalize()
		if err != nil || none.Volcanism != nil || none.Atmospheres != nil {
			t.Errorf("a query with neither normalises to %+v, %v; want both nil", none, err)
		}
	})
	for _, tc := range []struct {
		name  string
		in    search.BodyQuery
		field string
		value string
	}{
		{"empty_volcanism", search.BodyQuery{ReferenceSystem: "Sol", Volcanism: []string{"Water Geysers", "  "}}, "Volcanism", "  "},
		{"empty_atmosphere", search.BodyQuery{ReferenceSystem: "Sol", Atmospheres: []string{""}}, "Atmospheres", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			wantInvalid(t, err, tc.field, search.ProblemMissing, tc.value)
			if !reflect.DeepEqual(got, search.BodyQuery{}) {
				t.Errorf("Normalize returned a query with its error: %+v", got)
			}
			src := volcanismSource(strictBodyPage())
			if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), tc.in); err == nil {
				t.Error("the service ran the query")
			}
			if len(src.calls) != 0 {
				t.Errorf("calls = %q, want none", src.calls)
			}
		})
	}
}

func TestResolveVolcanismAndAtmosphere(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		volcanism, atmospheres []string
		wantV, wantA           []string
	}{
		{"resolved", []string{"major water geysers", "WATER GEYSERS"}, []string{"no atmosphere"},
			[]string{"Major Water Geysers", "Water Geysers"}, []string{"No atmosphere"}},
		{"merged", []string{"water geysers", "Water-Geysers"}, []string{"thin ammonia", "ThinAmmonia", "Thick Ammonia"},
			[]string{"Water Geysers"}, []string{"Thin Ammonia", "Thick Ammonia"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := volcanismSource(search.BodyPage{})
			q := search.BodyQuery{ReferenceSystem: "Sol", Volcanism: tc.volcanism, Atmospheres: tc.atmospheres}
			if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), q); err != nil {
				t.Fatal(err)
			}
			if want := []string{"FindSystems", "Names", "Names", "Bodies"}; !slices.Equal(src.calls, want) {
				t.Errorf("calls = %q, want %q", src.calls, want)
			}
			if want := []search.OpenVocabulary{search.VocabVolcanism, search.VocabAtmosphere}; !slices.Equal(src.vocabs, want) {
				t.Errorf("vocabularies fetched = %q, want %q", src.vocabs, want)
			}
			got := src.bodyQueries[0]
			if !slices.Equal(got.Volcanism, tc.wantV) || !slices.Equal(got.Atmospheres, tc.wantA) {
				t.Errorf("source searched for volcanism %q and atmospheres %q, want %q and %q",
					got.Volcanism, got.Atmospheres, tc.wantV, tc.wantA)
			}
		})
	}
	for _, tc := range []struct {
		name  string
		q     search.BodyQuery
		vocab search.OpenVocabulary
		given string
		first string // the first suggestion
	}{
		// "Water Geyser" now finds "Water Geysers" by its final s, so the
		// unknown name is a misspelling no step of the lookup finds.
		{"unknown_volcanism", search.BodyQuery{Volcanism: []string{"Water Geyzers"}, Atmospheres: []string{"No atmosphere"}},
			search.VocabVolcanism, "Water Geyzers", "Water Geysers"},
		{"unknown_atmosphere", search.BodyQuery{Volcanism: []string{"Water Geysers"}, Atmospheres: []string{"Thin Amonia"}},
			search.VocabAtmosphere, "Thin Amonia", "Thin Ammonia"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := volcanismSource(strictBodyPage())
			q := tc.q
			q.ReferenceSystem = "Sol"
			p, err := search.NewService(src, fixedNow).Bodies(context.Background(), q)
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Vocabulary != tc.vocab || un.Name != tc.given || len(un.Suggestions) == 0 || un.Suggestions[0] != tc.first {
				t.Errorf("error = %+v, want vocabulary %s, name %q and %q suggested first", *un, tc.vocab, tc.given, tc.first)
			}
			if slices.Contains(src.calls, "Bodies") {
				t.Error("the search ran with a name the source does not list")
			}
			if !reflect.DeepEqual(p, search.BodyPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
}

// volcanicBody is a body of Sol at distance with the given volcanism and
// atmosphere.
func volcanicBody(id uint64, distance float64, volcanism, atmosphere string) search.Body {
	return search.Body{
		ID: id, Name: "Body " + string(rune('A'+id%26)), SystemName: "Sol", Type: "Planet", Subtype: "Icy body",
		DistanceLY: distance, Landable: true, Volcanism: volcanism, Atmosphere: atmosphere,
	}
}

func TestVerifyBodiesVolcanismAndAtmosphere(t *testing.T) {
	q, err := search.BodyQuery{
		ReferenceSystem: "Sol",
		Volcanism:       []string{"Water Geysers", "Major Water Geysers"},
		Atmospheres:     []string{"No atmosphere", "Thin Ammonia"},
	}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	page := func(last search.Body) search.BodyPage {
		return search.BodyPage{Bodies: []search.Body{
			volcanicBody(1, 1, "Water Geysers", "No atmosphere"),
			volcanicBody(2, 2, "Major Water Geysers", "Thin Ammonia"),
			last,
		}}
	}
	t.Run("accepts", func(t *testing.T) {
		if err := search.VerifyBodies(q, page(volcanicBody(3, 3, "Water Geysers", "Thin Ammonia"))); err != nil {
			t.Fatal(err)
		}
		// A query with neither filter takes a body with none recorded.
		bare, _ := search.BodyQuery{ReferenceSystem: "Sol"}.Normalize()
		if err := search.VerifyBodies(bare, page(volcanicBody(3, 3, "", "Ammonia"))); err != nil {
			t.Errorf("a query without the filters: %v", err)
		}
	})
	for _, tc := range []struct {
		name string
		row  search.Body
		part string
	}{
		{"other_volcanism", volcanicBody(3, 3, "Minor Water Geysers", "No atmosphere"), `volcanism "Minor Water Geysers"`},
		{"no_volcanism", volcanicBody(3, 3, "", "No atmosphere"), "no volcanism recorded"},
		{"other_atmosphere", volcanicBody(3, 3, "Water Geysers", "Thick Ammonia"), `atmosphere "Thick Ammonia"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := search.VerifyBodies(q, page(tc.row))
			wantBreach(t, err, tc.part)
			wantBreach(t, err, "row 2")
		})
	}
}
