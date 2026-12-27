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

// materialNames are spellings from Spansh's bodies materials list, which is
// in alphabetical order.
var materialNames = []string{"Arsenic", "Cadmium", "Iron", "Polonium", "Selenium", "Tellurium"}

// hotspotNames are spellings from Spansh's bodies ring_signals list.
var hotspotNames = []string{"Alexandrite", "Low Temperature Diamonds", "Painite", "Platinum", "Void Opals"}

// subtypeNames are spellings from Spansh's bodies subtype list.
var subtypeNames = []string{"Earth-like world", "High metal content world", "Icy body", "Rocky body", "Water world"}

func bodySource(page search.BodyPage) *fakeSource {
	return &fakeSource{
		systems:  []search.System{sol},
		bodyPage: page,
		names: map[search.OpenVocabulary][]string{
			search.VocabMaterial:    materialNames,
			search.VocabRingHotspot: hotspotNames,
			search.VocabBodySubtype: subtypeNames,
		},
	}
}

func boolPtr(b bool) *bool { return &b }

// strictBodyRaw asks for something of every kind VerifyBodies checks, as a
// caller writes it.
func strictBodyRaw() search.BodyQuery {
	return search.BodyQuery{
		ReferenceSystem: "  SOL ",
		MaxDistanceLY:   100,
		Landable:        boolPtr(true),
		Subtypes:        []string{"rocky body", "HIGH METAL CONTENT WORLD"},
		Materials:       []search.MaterialFilter{{Name: "polonium", MinPercent: 1}, {Name: " arsenic", MinPercent: 0.5}},
		Signals:         []search.SignalFilter{{Kind: search.SignalBiological, MinCount: 3}, {Kind: search.SignalGeological}},
		Hotspots:        []search.HotspotFilter{{Mineral: "painite", MinCount: 2}},
		RingTypes:       []search.RingType{search.RingMetallic, search.RingMetalRich},
		MaxGravityG:     0.5,
		MaxArrivalLS:    5000,
		Limit:           3,
	}
}

// strictBodyQuery is strictBodyRaw as the source receives it: normalised,
// with its open names in Spansh's spelling.
func strictBodyQuery(t *testing.T) search.BodyQuery {
	t.Helper()
	return bodyServiced(t, strictBodyRaw())
}

// bodyServiced returns q as a Service hands it to the source.
func bodyServiced(t *testing.T, q search.BodyQuery) search.BodyQuery {
	t.Helper()
	src := bodySource(search.BodyPage{})
	if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if len(src.bodyQueries) != 1 {
		t.Fatalf("source queried %d times, want once", len(src.bodyQueries))
	}
	return src.bodyQueries[0]
}

// strictBody satisfies strictBodyQuery at the given distance. Its Painite
// hotspots are two in ring B and one in ring A: only ring B meets the
// minimum of 2 on its own.
func strictBody(id uint64, distance float64) search.Body {
	return search.Body{
		ID:         36028807496337771 + id,
		Name:       "Body " + string(rune('A'+id%26)),
		SystemName: "Somewhere",
		Type:       "Planet",
		Subtype:    "Rocky body",
		DistanceLY: distance,
		ArrivalLS:  1200,
		Landable:   true,
		GravityG:   0.3,
		Materials: []search.MaterialShare{
			{Name: "Arsenic", Percent: 0.9}, {Name: "Iron", Percent: 18.2},
			{Name: "Polonium", Percent: 1.2}, {Name: "Selenium", Percent: 2},
		},
		Signals: []search.SignalCount{
			{Kind: search.SignalBiological, Count: 4}, {Kind: search.SignalGeological, Count: 2}, {Kind: search.SignalOther, Count: 1},
		},
		Rings: []search.Ring{
			{Name: "A Ring", Type: search.RingIcy, Hotspots: []search.HotspotCount{{Mineral: "Painite", Count: 1}, {Mineral: "Platinum", Count: 2}}},
			{Name: "B Ring", Type: search.RingMetallic, Hotspots: []search.HotspotCount{{Mineral: "Painite", Count: 2}, {Mineral: "Low Temperature Diamonds", Count: 1}}},
		},
		UpdatedAt: time.Date(2026, 12, 4, 15, 8, 17, 0, time.UTC),
	}
}

func strictBodyPage() search.BodyPage {
	return search.BodyPage{
		Bodies: []search.Body{strictBody(1, 4.5), strictBody(2, 4.5), strictBody(3, 80)},
		Total:  42,
		Limit:  3,
	}
}

// nearestBodies is the order Normalize gives a body query that names none.
var nearestBodies = search.SortOrder[search.BodyOrder]{By: search.BodyOrderDistance, Direction: search.SortAscending}

func TestNormalizeBodyDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   search.BodyQuery
		want search.BodyQuery
	}{
		{
			name: "bare query",
			in:   search.BodyQuery{ReferenceSystem: "Sol"},
			want: search.BodyQuery{ReferenceSystem: "Sol", Limit: search.DefaultLimit, Sort: nearestBodies},
		},
		{
			name: "names trimmed and minimum counts defaulted",
			in: search.BodyQuery{
				ReferenceSystem: " Sol\t",
				Subtypes:        []string{" Rocky body "},
				Materials:       []search.MaterialFilter{{Name: " polonium ", MinPercent: 1}},
				Signals:         []search.SignalFilter{{Kind: search.SignalBiological}},
				Hotspots:        []search.HotspotFilter{{Mineral: "\tpainite "}},
			},
			want: search.BodyQuery{
				ReferenceSystem: "Sol",
				Subtypes:        []string{"Rocky body"},
				Materials:       []search.MaterialFilter{{Name: "polonium", MinPercent: 1}},
				Signals:         []search.SignalFilter{{Kind: search.SignalBiological, MinCount: search.DefaultMinCount}},
				Hotspots:        []search.HotspotFilter{{Mineral: "painite", MinCount: search.DefaultMinCount}},
				Limit:           search.DefaultLimit,
				Sort:            nearestBodies,
			},
		},
		{
			name: "given values kept",
			in: search.BodyQuery{
				ReferenceSystem: "Deciat",
				MaxDistanceLY:   200,
				Landable:        boolPtr(false),
				Subtypes:        []string{"Icy body", "Water world"},
				Materials:       []search.MaterialFilter{{Name: "Iron", MinPercent: search.MaxMaterialPercent}, {Name: "Arsenic"}},
				Signals:         []search.SignalFilter{{Kind: search.SignalThargoid, MinCount: 2}, {Kind: search.SignalOther, MinCount: 7}},
				Hotspots:        []search.HotspotFilter{{Mineral: "Painite", MinCount: 3}, {Mineral: "Void Opals", MinCount: 1}},
				RingTypes:       []search.RingType{search.RingRocky, search.RingIcy},
				MaxGravityG:     1.5,
				MaxArrivalLS:    5000,
				Limit:           search.MaxLimit,
				Page:            3,
			},
			want: search.BodyQuery{
				ReferenceSystem: "Deciat",
				MaxDistanceLY:   200,
				Landable:        boolPtr(false),
				Subtypes:        []string{"Icy body", "Water world"},
				Materials:       []search.MaterialFilter{{Name: "Iron", MinPercent: 100}, {Name: "Arsenic", MinPercent: 0}},
				Signals:         []search.SignalFilter{{Kind: search.SignalThargoid, MinCount: 2}, {Kind: search.SignalOther, MinCount: 7}},
				Hotspots:        []search.HotspotFilter{{Mineral: "Painite", MinCount: 3}, {Mineral: "Void Opals", MinCount: 1}},
				RingTypes:       []search.RingType{search.RingRocky, search.RingIcy},
				MaxGravityG:     1.5,
				MaxArrivalLS:    5000,
				Limit:           search.MaxLimit,
				Sort:            nearestBodies,
				Page:            3,
			},
		},
		{
			name: "repeats asked for once, keeping the larger minimum",
			in: search.BodyQuery{
				ReferenceSystem: "Sol",
				Subtypes:        []string{"Icy body", " Icy body", "Rocky body"},
				Materials:       []search.MaterialFilter{{Name: "Polonium", MinPercent: 1}, {Name: "Iron", MinPercent: 5}, {Name: "Polonium ", MinPercent: 2}},
				Signals: []search.SignalFilter{
					{Kind: search.SignalBiological, MinCount: 3}, {Kind: search.SignalGeological},
					{Kind: search.SignalBiological, MinCount: 1}, {Kind: search.SignalGeological, MinCount: 4},
				},
				Hotspots:  []search.HotspotFilter{{Mineral: "Painite"}, {Mineral: "Painite", MinCount: 3}},
				RingTypes: []search.RingType{search.RingIcy, search.RingMetalRich, search.RingIcy},
			},
			want: search.BodyQuery{
				ReferenceSystem: "Sol",
				Subtypes:        []string{"Icy body", "Rocky body"},
				Materials:       []search.MaterialFilter{{Name: "Polonium", MinPercent: 2}, {Name: "Iron", MinPercent: 5}},
				Signals:         []search.SignalFilter{{Kind: search.SignalBiological, MinCount: 3}, {Kind: search.SignalGeological, MinCount: 4}},
				Hotspots:        []search.HotspotFilter{{Mineral: "Painite", MinCount: 3}},
				RingTypes:       []search.RingType{search.RingIcy, search.RingMetalRich},
				Limit:           search.DefaultLimit,
				Sort:            nearestBodies,
			},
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
	t.Run("the caller's query is not shared", func(t *testing.T) {
		in := strictBodyRaw()
		before := strictBodyRaw()
		got, err := in.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		*got.Landable = false
		got.Subtypes[0] = "changed"
		got.Materials[0].Name = "changed"
		got.Signals[0].MinCount = 99
		got.Hotspots[0].Mineral = "changed"
		got.RingTypes[0] = search.RingIcy
		if !reflect.DeepEqual(in, before) {
			t.Errorf("changing the normalised query changed the caller's:\n%+v\nwas\n%+v", in, before)
		}
	})
}

func TestNormalizeBodyRejects(t *testing.T) {
	with := func(mod func(q *search.BodyQuery)) search.BodyQuery {
		q := search.BodyQuery{ReferenceSystem: "Sol"}
		mod(&q)
		return q
	}
	tests := []struct {
		name    string
		in      search.BodyQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"no reference system", search.BodyQuery{ReferenceSystem: "  "},
			"ReferenceSystem", search.ProblemMissing, "  "},
		{"negative distance", with(func(q *search.BodyQuery) { q.MaxDistanceLY = -1 }),
			"MaxDistanceLY", search.ProblemNegative, "-1"},
		{"distance not a number", with(func(q *search.BodyQuery) { q.MaxDistanceLY = math.NaN() }),
			"MaxDistanceLY", search.ProblemNotFinite, "NaN"},
		{"negative gravity", with(func(q *search.BodyQuery) { q.MaxGravityG = -0.5 }),
			"MaxGravityG", search.ProblemNegative, "-0.5"},
		{"infinite gravity", with(func(q *search.BodyQuery) { q.MaxGravityG = math.Inf(1) }),
			"MaxGravityG", search.ProblemNotFinite, "+Inf"},
		{"negative arrival", with(func(q *search.BodyQuery) { q.MaxArrivalLS = -10 }),
			"MaxArrivalLS", search.ProblemNegative, "-10"},
		{"empty subtype", with(func(q *search.BodyQuery) { q.Subtypes = []string{"Icy body", " "} }),
			"Subtypes", search.ProblemMissing, " "},
		{"empty material name", with(func(q *search.BodyQuery) {
			q.Materials = []search.MaterialFilter{{Name: "", MinPercent: 1}}
		}), "Materials.Name", search.ProblemMissing, ""},
		{"percent below 0", with(func(q *search.BodyQuery) {
			q.Materials = []search.MaterialFilter{{Name: "Polonium", MinPercent: -0.1}}
		}), "Materials.MinPercent", search.ProblemNegative, "-0.1"},
		{"percent above 100", with(func(q *search.BodyQuery) {
			q.Materials = []search.MaterialFilter{{Name: "Polonium", MinPercent: 100.5}}
		}), "Materials.MinPercent", search.ProblemAboveMax, "100.5"},
		{"percent not a number", with(func(q *search.BodyQuery) {
			q.Materials = []search.MaterialFilter{{Name: "Polonium", MinPercent: math.NaN()}}
		}), "Materials.MinPercent", search.ProblemNotFinite, "NaN"},
		{"more materials than the most", with(func(q *search.BodyQuery) {
			for _, name := range materialNames[:search.MaxMaterials+1] {
				q.Materials = append(q.Materials, search.MaterialFilter{Name: name})
			}
		}), "Materials", search.ProblemAboveMax, "4"},
		{"no signal kind", with(func(q *search.BodyQuery) {
			q.Signals = []search.SignalFilter{{MinCount: 1}}
		}), "Signals.Kind", search.ProblemMissing, ""},
		{"signal kind outside its set", with(func(q *search.BodyQuery) {
			q.Signals = []search.SignalFilter{{Kind: "Biological"}}
		}), "Signals.Kind", search.ProblemNotInSet, "Biological"},
		{"signal count below 1", with(func(q *search.BodyQuery) {
			q.Signals = []search.SignalFilter{{Kind: search.SignalBiological, MinCount: -1}}
		}), "Signals.MinCount", search.ProblemNegative, "-1"},
		{"empty mineral", with(func(q *search.BodyQuery) {
			q.Hotspots = []search.HotspotFilter{{Mineral: "\t"}}
		}), "Hotspots.Mineral", search.ProblemMissing, "\t"},
		{"hotspot count below 1", with(func(q *search.BodyQuery) {
			q.Hotspots = []search.HotspotFilter{{Mineral: "Painite", MinCount: -2}}
		}), "Hotspots.MinCount", search.ProblemNegative, "-2"},
		{"more hotspot filters than the most", with(func(q *search.BodyQuery) {
			for _, name := range hotspotNames[:search.MaxHotspots+1] {
				q.Hotspots = append(q.Hotspots, search.HotspotFilter{Mineral: name})
			}
		}), "Hotspots", search.ProblemAboveMax, "3"},
		{"ring type outside its set", with(func(q *search.BodyQuery) {
			q.RingTypes = []search.RingType{search.RingIcy, "Metal Rich"}
		}), "RingTypes", search.ProblemNotInSet, "Metal Rich"},
		{"negative limit", with(func(q *search.BodyQuery) { q.Limit = -1 }),
			"Limit", search.ProblemNegative, "-1"},
		{"limit above the most", with(func(q *search.BodyQuery) { q.Limit = search.MaxLimit + 1 }),
			"Limit", search.ProblemAboveMax, "26"},
		{"negative page", with(func(q *search.BodyQuery) { q.Page = -1 }),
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
			if !reflect.DeepEqual(got, search.BodyQuery{}) {
				t.Errorf("Normalize returned a query with its error: %+v", got)
			}
			src := bodySource(strictBodyPage())
			p, err := search.NewService(src, fixedNow).Bodies(context.Background(), tc.in)
			if !errors.As(err, &iq) {
				t.Errorf("Service error = %v, want *InvalidQueryError", err)
			}
			if len(src.calls) != 0 {
				t.Errorf("calls = %q, want none", src.calls)
			}
			if !reflect.DeepEqual(p, search.BodyPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
}

func TestResolveBodyNames(t *testing.T) {
	for _, tc := range []struct {
		name      string
		in        search.BodyQuery
		vocabs    []search.OpenVocabulary
		materials []search.MaterialFilter
		hotspots  []search.HotspotFilter
		subtypes  []string
	}{
		{"a material in lower case",
			search.BodyQuery{Materials: []search.MaterialFilter{{Name: "polonium", MinPercent: 1}}},
			[]search.OpenVocabulary{search.VocabMaterial},
			[]search.MaterialFilter{{Name: "Polonium", MinPercent: 1}}, nil, nil},
		{"two materials",
			search.BodyQuery{Materials: []search.MaterialFilter{{Name: " ARSENIC ", MinPercent: 0.5}, {Name: "iron"}}},
			[]search.OpenVocabulary{search.VocabMaterial},
			[]search.MaterialFilter{{Name: "Arsenic", MinPercent: 0.5}, {Name: "Iron"}}, nil, nil},
		{"two spellings of one material asked for once, keeping the larger minimum",
			search.BodyQuery{Materials: []search.MaterialFilter{{Name: "polonium", MinPercent: 1}, {Name: "Polo-nium", MinPercent: 2}, {Name: "iron"}}},
			[]search.OpenVocabulary{search.VocabMaterial},
			[]search.MaterialFilter{{Name: "Polonium", MinPercent: 2}, {Name: "Iron"}}, nil, nil},
		{"a mineral of several words",
			search.BodyQuery{Hotspots: []search.HotspotFilter{{Mineral: "low temperature diamonds"}}},
			[]search.OpenVocabulary{search.VocabRingHotspot},
			nil, []search.HotspotFilter{{Mineral: "Low Temperature Diamonds", MinCount: 1}}, nil},
		{"two spellings of one mineral asked for once, keeping the larger minimum",
			search.BodyQuery{Hotspots: []search.HotspotFilter{{Mineral: "void-opals", MinCount: 3}, {Mineral: "VoidOpals"}}},
			[]search.OpenVocabulary{search.VocabRingHotspot},
			nil, []search.HotspotFilter{{Mineral: "Void Opals", MinCount: 3}}, nil},
		{"subtypes",
			search.BodyQuery{Subtypes: []string{"earth like world", "HIGH METAL CONTENT WORLD", "Earth-Like World"}},
			[]search.OpenVocabulary{search.VocabBodySubtype},
			nil, nil, []string{"Earth-like world", "High metal content world"}},
		{"all three, materials first, then minerals, then subtypes",
			search.BodyQuery{
				Subtypes:  []string{"icy body"},
				Materials: []search.MaterialFilter{{Name: "cadmium"}},
				Hotspots:  []search.HotspotFilter{{Mineral: "PAINITE", MinCount: 2}},
			},
			[]search.OpenVocabulary{search.VocabMaterial, search.VocabRingHotspot, search.VocabBodySubtype},
			[]search.MaterialFilter{{Name: "Cadmium"}}, []search.HotspotFilter{{Mineral: "Painite", MinCount: 2}}, []string{"Icy body"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := tc.in
			q.ReferenceSystem = "Sol"
			before := tc.in
			before.ReferenceSystem = "Sol"
			before.Materials, before.Hotspots, before.Subtypes = slices.Clone(q.Materials), slices.Clone(q.Hotspots), slices.Clone(q.Subtypes)

			src := bodySource(search.BodyPage{})
			if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), q); err != nil {
				t.Fatal(err)
			}
			wantCalls := []string{"FindSystems"}
			for range tc.vocabs {
				wantCalls = append(wantCalls, "Names")
			}
			wantCalls = append(wantCalls, "Bodies")
			if !slices.Equal(src.calls, wantCalls) {
				t.Errorf("calls = %q, want %q: each list fetched once, before the search", src.calls, wantCalls)
			}
			if !slices.Equal(src.vocabs, tc.vocabs) {
				t.Errorf("vocabularies fetched = %q, want %q", src.vocabs, tc.vocabs)
			}
			got := src.bodyQueries[0]
			if !reflect.DeepEqual(got.Materials, tc.materials) {
				t.Errorf("source searched for materials %+v, want %+v", got.Materials, tc.materials)
			}
			if !reflect.DeepEqual(got.Hotspots, tc.hotspots) {
				t.Errorf("source searched for hotspots %+v, want %+v", got.Hotspots, tc.hotspots)
			}
			if !slices.Equal(got.Subtypes, tc.subtypes) {
				t.Errorf("source searched for subtypes %q, want %q", got.Subtypes, tc.subtypes)
			}
			if !reflect.DeepEqual(q, before) {
				t.Errorf("the caller's query changed to %+v", q)
			}
		})
	}
	t.Run("no names fetched without open names", func(t *testing.T) {
		src := bodySource(search.BodyPage{})
		q := search.BodyQuery{
			ReferenceSystem: "Sol",
			Signals:         []search.SignalFilter{{Kind: search.SignalBiological}},
			RingTypes:       []search.RingType{search.RingIcy},
		}
		if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), q); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems", "Bodies"}) {
			t.Errorf("calls = %q, want no names fetched", src.calls)
		}
	})
}

func TestUnknownBodyNameStopsSearch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		query       search.BodyQuery
		vocab       search.OpenVocabulary
		given       string
		suggestions []string
	}{
		{"misspelt material", search.BodyQuery{Materials: []search.MaterialFilter{{Name: "Polonum"}}},
			search.VocabMaterial, "Polonum", []string{"Polonium", "Selenium"}},
		{"unknown second material", search.BodyQuery{Materials: []search.MaterialFilter{{Name: "Iron"}, {Name: "Zzzzqqq"}}},
			search.VocabMaterial, "Zzzzqqq", nil},
		{"misspelt mineral", search.BodyQuery{Hotspots: []search.HotspotFilter{{Mineral: "Painit"}}},
			search.VocabRingHotspot, "Painit", []string{"Painite", "Platinum"}},
		{"a commodity that is not a hotspot mineral", search.BodyQuery{Hotspots: []search.HotspotFilter{{Mineral: "Tritium"}}},
			search.VocabRingHotspot, "Tritium", []string{"Platinum"}},
		{"unknown mineral after a known material", search.BodyQuery{
			Materials: []search.MaterialFilter{{Name: "Iron"}},
			Hotspots:  []search.HotspotFilter{{Mineral: "Qqqzzz"}},
		}, search.VocabRingHotspot, "Qqqzzz", nil},
		{"unknown subtype", search.BodyQuery{Subtypes: []string{"Earthlike wrld"}},
			search.VocabBodySubtype, "Earthlike wrld", []string{"Earth-like world"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := tc.query
			q.ReferenceSystem = "Sol"
			src := bodySource(strictBodyPage())
			p, err := search.NewService(src, fixedNow).Bodies(context.Background(), q)
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Vocabulary != tc.vocab || un.Name != tc.given || !slices.Equal(un.Suggestions, tc.suggestions) {
				t.Errorf("error = %+v, want vocabulary %s, name %q, suggestions %q", *un, tc.vocab, tc.given, tc.suggestions)
			}
			if slices.Contains(src.calls, "Bodies") {
				t.Error("the search ran with a name the source does not list")
			}
			if !reflect.DeepEqual(p, search.BodyPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
	t.Run("an error fetching names passes through, and no search runs", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
		src := bodySource(strictBodyPage())
		src.namesErr = cause
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(),
			search.BodyQuery{ReferenceSystem: "Sol", Subtypes: []string{"Icy body"}})
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if slices.Contains(src.calls, "Bodies") {
			t.Error("the search ran after the names could not be fetched")
		}
	})
}

func TestVerifyBodiesAccepts(t *testing.T) {
	t.Run("rows that satisfy every filter", func(t *testing.T) {
		if err := search.VerifyBodies(strictBodyQuery(t), strictBodyPage()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty page", func(t *testing.T) {
		if err := search.VerifyBodies(strictBodyQuery(t), search.BodyPage{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("limits and minimums met exactly or within rounding", func(t *testing.T) {
		p := strictBodyPage()
		p.Bodies[0].Materials[2].Percent = 1 // Polonium, exactly the minimum
		p.Bodies[1].Materials[2].Percent = 0.9995
		p.Bodies[1].GravityG = 0.5004
		p.Bodies[1].ArrivalLS = 5000
		p.Bodies[2].DistanceLY = 100.0001
		p.Bodies[2].GravityG = 0.5
		p.Bodies[2].ArrivalLS = 5000.0009
		if err := search.VerifyBodies(strictBodyQuery(t), p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a hotspot minimum met in one ring of several, in any order", func(t *testing.T) {
		p := strictBodyPage()
		slices.Reverse(p.Bodies[0].Rings)
		if err := search.VerifyBodies(strictBodyQuery(t), p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a body that cannot be landed on, when one was asked for", func(t *testing.T) {
		q := bodyServiced(t, search.BodyQuery{ReferenceSystem: "Sol", Landable: boolPtr(false)})
		star := search.Body{ID: 1, Name: "Sol", Type: "Star", Subtype: "G (White-Yellow) Star"}
		if err := search.VerifyBodies(q, search.BodyPage{Bodies: []search.Body{star}}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a query with no filters takes any body", func(t *testing.T) {
		q := bodyServiced(t, search.BodyQuery{ReferenceSystem: "Sol"})
		p := strictBodyPage()
		p.Bodies[1] = search.Body{ID: 2, Name: "Sol", Type: "Star", DistanceLY: 4.5}
		if err := search.VerifyBodies(q, p); err != nil {
			t.Fatal(err)
		}
	})
}

func TestVerifyBodiesRejects(t *testing.T) {
	tests := []struct {
		name   string
		mod    func(q *search.BodyQuery, p *search.BodyPage)
		detail string // part of the error's Detail
	}{
		{"a row beyond the distance", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[2].DistanceLY = 100.5
		}, `row 2 (body 36028807496337774, "Body D"): distance 100.5 ly is beyond the limit of 100 ly`},
		{"not landable when landable was asked", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[1].Landable = false
		}, "row 1 (body 36028807496337773, \"Body C\"): cannot be landed on, and a landable body was asked for"},
		{"landable when a body that cannot be landed on was asked", func(q *search.BodyQuery, _ *search.BodyPage) {
			q.Landable = boolPtr(false)
		}, "row 0 (body 36028807496337772, \"Body B\"): can be landed on, and a body that cannot was asked for"},
		{"the wrong subtype", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[0].Subtype = "Icy body"
		}, `subtype "Icy body" is not one of ["Rocky body" "High metal content world"]`},
		{"a missing material", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[1].Materials = slices.DeleteFunc(p.Bodies[1].Materials, func(m search.MaterialShare) bool { return m.Name == "Polonium" })
		}, "does not list the material Polonium"},
		{"a material below its share", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[2].Materials[0].Percent = 0.49 // Arsenic
		}, "material Arsenic at 0.49% is below the minimum of 0.5%"},
		{"a signal below its count", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[0].Signals[0].Count = 2
		}, "has 2 biological signals, below the minimum of 3"},
		{"a signal kind the body lacks", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[0].Signals = p.Bodies[0].Signals[:1]
		}, "has 0 geological signals, below the minimum of 1"},
		{"a hotspot mineral missing from every ring", func(_ *search.BodyQuery, p *search.BodyPage) {
			for i := range p.Bodies[1].Rings {
				p.Bodies[1].Rings[i].Hotspots = []search.HotspotCount{{Mineral: "Platinum", Count: 4}}
			}
		}, "no ring has 2 Painite hotspots; the most in one ring is 0"},
		{"a hotspot count met only by adding two rings together", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[2].Rings[1].Hotspots[0].Count = 1 // ring A has one Painite hotspot too
		}, "no ring has 2 Painite hotspots; the most in one ring is 1"},
		{"no ring of an asked type", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[0].Rings[1].Type = search.RingRocky
		}, "has no ring of a type in [metallic metal_rich]"},
		{"a ring type the domain does not know", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[0].Rings[1].Type = ""
		}, "has no ring of a type in"},
		{"gravity above the limit", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[1].GravityG = 0.51
		}, "gravity 0.51 g is above the limit of 0.5 g"},
		{"arrival above the limit", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[2].ArrivalLS = 5001
		}, "arrival distance 5001 ls is beyond the limit of 5000 ls"},
		{"rows out of order", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies[1].DistanceLY = 90
		}, "rows 1 and 2 are not in order of distance: 90 ly before 80 ly"},
		{"more rows than the limit", func(_ *search.BodyQuery, p *search.BodyPage) {
			p.Bodies = append(p.Bodies, strictBody(4, 90))
		}, "4 rows on a page of at most 3"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q, p := strictBodyQuery(t), strictBodyPage()
			if err := search.VerifyBodies(q, p); err != nil {
				t.Fatalf("the unchanged page fails: %v", err)
			}
			tc.mod(&q, &p)
			err := search.VerifyBodies(q, p)
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("VerifyBodies = %v, want *SourceContractError", err)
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

func TestServiceBodiesSteps(t *testing.T) {
	t.Run("in order, with the canonical name and the source's spellings", func(t *testing.T) {
		src := bodySource(strictBodyPage())
		src.systems = []search.System{solati, sol}
		q := strictBodyRaw()
		q.Page = 2
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Names", "Names", "Bodies"}) {
			t.Errorf("calls = %q, want the system, the three lists, then the search", src.calls)
		}
		if !slices.Equal(src.lookups, []string{"SOL"}) {
			t.Errorf("lookups = %q, want the normalised name", src.lookups)
		}
		want := search.BodyQuery{
			ReferenceSystem: "Sol",
			MaxDistanceLY:   100,
			Landable:        boolPtr(true),
			Subtypes:        []string{"Rocky body", "High metal content world"},
			Materials:       []search.MaterialFilter{{Name: "Polonium", MinPercent: 1}, {Name: "Arsenic", MinPercent: 0.5}},
			Signals:         []search.SignalFilter{{Kind: search.SignalBiological, MinCount: 3}, {Kind: search.SignalGeological, MinCount: 1}},
			Hotspots:        []search.HotspotFilter{{Mineral: "Painite", MinCount: 2}},
			RingTypes:       []search.RingType{search.RingMetallic, search.RingMetalRich},
			MaxGravityG:     0.5,
			MaxArrivalLS:    5000,
			Limit:           3,
			Sort:            nearestBodies,
			Page:            2,
		}
		if len(src.bodyQueries) != 1 || !reflect.DeepEqual(src.bodyQueries[0], want) {
			t.Errorf("source query =\n%+v\nwant\n%+v", src.bodyQueries, want)
		}
		if p.Reference != sol || p.Page != 2 || p.Limit != 3 || p.Total != 42 || len(p.Bodies) != 3 {
			t.Errorf("page = %+v, want Sol, page 2, limit 3, the source's total and its three rows", p)
		}
		// The rows are trimmed to what the query asked about.
		wantRow := strictBody(1, 4.5)
		wantRow.Materials = []search.MaterialShare{{Name: "Arsenic", Percent: 0.9}, {Name: "Polonium", Percent: 1.2}}
		wantRow.Rings = []search.Ring{
			{Name: "A Ring", Type: search.RingIcy, Hotspots: []search.HotspotCount{{Mineral: "Painite", Count: 1}}},
			{Name: "B Ring", Type: search.RingMetallic, Hotspots: []search.HotspotCount{{Mineral: "Painite", Count: 2}}},
		}
		if !reflect.DeepEqual(p.Bodies[0], wantRow) {
			t.Errorf("row 0 =\n%+v\nwant\n%+v", p.Bodies[0], wantRow)
		}
		if !reflect.DeepEqual(src.bodyPage, strictBodyPage()) {
			t.Error("trimming changed the source's rows")
		}
	})
	t.Run("invalid query stops before the source", func(t *testing.T) {
		src := bodySource(strictBodyPage())
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(), search.BodyQuery{ReferenceSystem: "Sol", Limit: -1})
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("error = %v, want *InvalidQueryError", err)
		}
		if len(src.calls) != 0 {
			t.Errorf("calls = %q, want none", src.calls)
		}
	})
	t.Run("an unknown system stops before the search", func(t *testing.T) {
		src := bodySource(strictBodyPage())
		src.systems = []search.System{solati}
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), strictBodyRaw())
		var us *search.UnknownSystemError
		if !errors.As(err, &us) {
			t.Fatalf("error = %v, want *UnknownSystemError", err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems"}) {
			t.Errorf("calls = %q, want the lookup only", src.calls)
		}
		if !reflect.DeepEqual(p, search.BodyPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
	t.Run("lookup error passes through", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("timeout")}
		src := bodySource(strictBodyPage())
		src.systemsErr = cause
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), strictBodyRaw())
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.BodyPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
		if slices.Contains(src.calls, "Bodies") {
			t.Error("the search ran after the lookup failed")
		}
	})
	t.Run("search error passes through with no rows", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", Err: errors.New("503")}
		src := bodySource(strictBodyPage())
		src.bodiesErr = cause
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), strictBodyRaw())
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.BodyPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
}

func TestServiceBodiesReturnsNothingOnContractError(t *testing.T) {
	// The source ignored the material filter: one row lists no Polonium.
	page := strictBodyPage()
	page.Bodies[1].Materials = page.Bodies[1].Materials[:2]
	src := bodySource(page)
	p, err := search.NewService(src, fixedNow).Bodies(context.Background(), strictBodyRaw())
	var ce *search.SourceContractError
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v, want *SourceContractError", err)
	}
	if !strings.Contains(ce.Detail, "does not list the material Polonium") {
		t.Errorf("Detail = %q, want it to name the missing material", ce.Detail)
	}
	if !reflect.DeepEqual(p, search.BodyPage{}) {
		t.Errorf("page = %+v, want empty: rows must not reach the caller", p)
	}
	if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Names", "Names", "Bodies"}) {
		t.Errorf("calls = %q", src.calls)
	}
}

// ring builds a ring with hotspots given as mineral, count pairs.
func ring(name string, typ search.RingType, hotspots ...any) search.Ring {
	r := search.Ring{Name: name, Type: typ}
	for i := 0; i < len(hotspots); i += 2 {
		r.Hotspots = append(r.Hotspots, search.HotspotCount{Mineral: hotspots[i].(string), Count: hotspots[i+1].(int)})
	}
	return r
}

// TestServiceTrimsBodies checks that after verification each row keeps only
// what the query asked about, within the bounds that keep a full page small.
func TestServiceTrimsBodies(t *testing.T) {
	trimmed := func(t *testing.T, q search.BodyQuery, b search.Body) search.Body {
		t.Helper()
		q.ReferenceSystem = "Sol"
		src := bodySource(search.BodyPage{Bodies: []search.Body{b}, Total: 1})
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Bodies) != 1 {
			t.Fatalf("got %d rows, want 1", len(p.Bodies))
		}
		return p.Bodies[0]
	}
	body := func(rings ...search.Ring) search.Body {
		b := strictBody(1, 4.5)
		b.Rings = rings
		return b
	}
	t.Run("materials cut to those asked for, in the source's order", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{Materials: []search.MaterialFilter{{Name: "polonium"}, {Name: "arsenic"}}}, body())
		want := []search.MaterialShare{{Name: "Arsenic", Percent: 0.9}, {Name: "Polonium", Percent: 1.2}}
		if !reflect.DeepEqual(got.Materials, want) {
			t.Errorf("Materials = %+v, want %+v", got.Materials, want)
		}
	})
	t.Run("no materials asked for, none kept; signals kept", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{}, body())
		if got.Materials != nil {
			t.Errorf("Materials = %+v, want nil", got.Materials)
		}
		if !reflect.DeepEqual(got.Signals, strictBody(1, 4.5).Signals) {
			t.Errorf("Signals = %+v, want the source's", got.Signals)
		}
	})
	t.Run("no ring types or hotspots asked for, no rings kept", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{Materials: []search.MaterialFilter{{Name: "Iron"}}}, strictBody(1, 4.5))
		if got.Rings != nil || got.RingsOmitted != 0 {
			t.Errorf("Rings, RingsOmitted = %+v, %d, want nil, 0", got.Rings, got.RingsOmitted)
		}
	})
	t.Run("rings of an asked type, beyond the most, are counted", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{RingTypes: []search.RingType{search.RingIcy}}, body(
			ring("A Ring", search.RingIcy, "Painite", 1),
			ring("B Ring", search.RingRocky),
			ring("C Ring", search.RingIcy),
			ring("D Ring", search.RingIcy),
		))
		want := []search.Ring{{Name: "A Ring", Type: search.RingIcy}, {Name: "C Ring", Type: search.RingIcy}}
		if !reflect.DeepEqual(got.Rings, want) || got.RingsOmitted != 1 {
			t.Errorf("Rings, RingsOmitted = %+v, %d, want %+v, 1", got.Rings, got.RingsOmitted, want)
		}
	})
	t.Run("each hotspot filter keeps the ring with the most, with only the asked minerals", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{Hotspots: []search.HotspotFilter{{Mineral: "painite"}, {Mineral: "platinum"}}}, body(
			ring("A Ring", search.RingIcy, "Painite", 1, "Alexandrite", 3),
			ring("B Ring", search.RingRocky, "Platinum", 1, "Void Opals", 2),
			ring("C Ring", search.RingMetallic, "Painite", 3),
			ring("D Ring", search.RingMetallic, "Alexandrite", 1),
		))
		want := []search.Ring{
			ring("B Ring", search.RingRocky, "Platinum", 1),
			ring("C Ring", search.RingMetallic, "Painite", 3),
		}
		if !reflect.DeepEqual(got.Rings, want) || got.RingsOmitted != 1 {
			t.Errorf("Rings, RingsOmitted = %+v, %d, want %+v, 1: ring A is left out, ring D answers nothing", got.Rings, got.RingsOmitted, want)
		}
	})
	t.Run("a ring of an asked type is kept beside the hotspot's ring", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{
			Hotspots:  []search.HotspotFilter{{Mineral: "Painite"}},
			RingTypes: []search.RingType{search.RingMetallic},
		}, body(
			ring("A Ring", search.RingIcy, "Painite", 2),
			ring("B Ring", search.RingIcy, "Painite", 1),
			ring("C Ring", search.RingMetallic),
		))
		want := []search.Ring{ring("A Ring", search.RingIcy, "Painite", 2), ring("C Ring", search.RingMetallic)}
		if !reflect.DeepEqual(got.Rings, want) || got.RingsOmitted != 1 {
			t.Errorf("Rings, RingsOmitted = %+v, %d, want %+v, 1", got.Rings, got.RingsOmitted, want)
		}
	})
	t.Run("a material the source lists twice is kept once", func(t *testing.T) {
		b := body()
		b.Materials = []search.MaterialShare{{Name: "Polonium", Percent: 1.2}, {Name: "Iron", Percent: 18.2}, {Name: "Polonium", Percent: 1.2}}
		got := trimmed(t, search.BodyQuery{Materials: []search.MaterialFilter{{Name: "polonium"}}}, b)
		want := []search.MaterialShare{{Name: "Polonium", Percent: 1.2}}
		if !reflect.DeepEqual(got.Materials, want) {
			t.Errorf("Materials = %+v, want %+v", got.Materials, want)
		}
	})
	t.Run("a hotspot's ring of an asked type takes no second typed ring", func(t *testing.T) {
		// Ring C is the Painite ring and is metallic, so the next slot
		// goes to ring A, first in the source's order, not to ring B, the
		// first metallic ring.
		got := trimmed(t, search.BodyQuery{
			Hotspots:  []search.HotspotFilter{{Mineral: "Painite"}},
			RingTypes: []search.RingType{search.RingMetallic},
		}, body(
			ring("A Ring", search.RingIcy, "Painite", 1),
			ring("B Ring", search.RingMetallic),
			ring("C Ring", search.RingMetallic, "Painite", 2),
		))
		want := []search.Ring{ring("A Ring", search.RingIcy, "Painite", 1), ring("C Ring", search.RingMetallic, "Painite", 2)}
		if !reflect.DeepEqual(got.Rings, want) || got.RingsOmitted != 1 {
			t.Errorf("Rings, RingsOmitted = %+v, %d, want %+v, 1", got.Rings, got.RingsOmitted, want)
		}
	})
	t.Run("two hotspot filters with one best ring take it once", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{Hotspots: []search.HotspotFilter{{Mineral: "Painite"}, {Mineral: "Platinum"}}}, body(
			ring("A Ring", search.RingIcy, "Painite", 3, "Platinum", 3),
			ring("B Ring", search.RingIcy, "Painite", 1),
		))
		want := []search.Ring{ring("A Ring", search.RingIcy, "Painite", 3, "Platinum", 3), ring("B Ring", search.RingIcy, "Painite", 1)}
		if !reflect.DeepEqual(got.Rings, want) || got.RingsOmitted != 0 {
			t.Errorf("Rings, RingsOmitted = %+v, %d, want %+v, 0", got.Rings, got.RingsOmitted, want)
		}
	})
	t.Run("hotspot rings filling every slot leave the typed ring out", func(t *testing.T) {
		got := trimmed(t, search.BodyQuery{
			Hotspots:  []search.HotspotFilter{{Mineral: "Painite"}, {Mineral: "Platinum"}},
			RingTypes: []search.RingType{search.RingRocky},
		}, body(
			ring("A Ring", search.RingIcy, "Painite", 1),
			ring("B Ring", search.RingIcy, "Platinum", 1),
			ring("C Ring", search.RingRocky),
		))
		want := []search.Ring{ring("A Ring", search.RingIcy, "Painite", 1), ring("B Ring", search.RingIcy, "Platinum", 1)}
		if !reflect.DeepEqual(got.Rings, want) || got.RingsOmitted != 1 {
			t.Errorf("Rings, RingsOmitted = %+v, %d, want %+v, 1", got.Rings, got.RingsOmitted, want)
		}
	})
	t.Run("every hotspot filter keeps its ring at the most", func(t *testing.T) {
		var hotspots []search.HotspotFilter
		var rings []search.Ring
		for i, mineral := range hotspotNames[:search.MaxHotspots] {
			hotspots = append(hotspots, search.HotspotFilter{Mineral: mineral})
			rings = append(rings, ring(string(rune('A'+2*i))+" Ring", search.RingIcy, "Tritium", 1),
				ring(string(rune('B'+2*i))+" Ring", search.RingRocky, mineral, 1))
		}
		got := trimmed(t, search.BodyQuery{Hotspots: hotspots}, body(rings...))
		if len(got.Rings) != search.MaxRings {
			t.Fatalf("kept %d rings, want %d", len(got.Rings), search.MaxRings)
		}
		for _, h := range hotspots {
			if !slices.ContainsFunc(got.Rings, func(r search.Ring) bool {
				return slices.ContainsFunc(r.Hotspots, func(c search.HotspotCount) bool { return c.Mineral == h.Mineral })
			}) {
				t.Errorf("no kept ring shows %s: %+v", h.Mineral, got.Rings)
			}
		}
	})
}
