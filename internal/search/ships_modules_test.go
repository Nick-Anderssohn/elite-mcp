package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// shipNames are spellings from Spansh's ship list, which is not consistent:
// Python MkII has no space, Anaconda Mk II has one. Python MkII comes before
// Python on purpose: a request for one must never find the other.
var shipNames = []string{"Anaconda", "Anaconda Mk II", "Krait MkII", "Python MkII", "Python", "Type-9 Heavy"}

// moduleNames are spellings from Spansh's module list. The plain frame shift
// drive and the one with supercruise overcharge are separate modules.
var moduleNames = []string{
	"Frame Shift Drive (SCO)", "Frame Shift Drive", "Frame Shift Drive Interdictor",
	"Fuel Scoop", "Life Support", "Lightweight Alloy",
}

func shipModuleSource(page search.StationPage) *fakeSource {
	return &fakeSource{
		systems: []search.System{sol},
		page:    page,
		names: map[search.OpenVocabulary][]string{
			search.VocabCommodity: commodityNames,
			search.VocabShip:      shipNames,
			search.VocabModule:    moduleNames,
		},
	}
}

func ptr[T any](v T) *T { return &v }

func module(name string, class int, rating search.ModuleRating) search.ModuleFilter {
	return search.ModuleFilter{Name: name, Class: ptr(class), Rating: rating}
}

func offer(name string, class int, rating search.ModuleRating, price int) search.ModuleOffer {
	return search.ModuleOffer{Name: name, Class: class, Rating: rating, Price: ptr(price)}
}

func shipOffer(name string, price int) search.ShipOffer {
	return search.ShipOffer{Name: name, Price: ptr(price)}
}

// shipModuleWindowed returns q as the source receives it from a Service on
// the clock now: normalised, resolved, and with its freshness window.
func shipModuleWindowed(t *testing.T, q search.StationQuery, now func() time.Time) search.StationQuery {
	t.Helper()
	src := shipModuleSource(search.StationPage{})
	if _, err := search.NewService(src, now).Stations(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if len(src.queries) != 1 {
		t.Fatalf("source queried %d times, want once", len(src.queries))
	}
	return src.queries[0]
}

func TestNormalizeShipsAndModulesDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   search.StationQuery
		want search.StationQuery
	}{
		{
			name: "ships only",
			in:   search.StationQuery{ReferenceSystem: "Sol", Ships: []string{" Python Mk II\t"}},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Ships:           []string{"Python Mk II"},
				MaxAgeDays:      search.DefaultShipsAndModulesMaxAgeDays,
				Location:        search.LocationAny,
				Sort:            search.SortDistance,
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "modules only",
			in: search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{
				{Name: "  Frame Shift Drive ", Class: ptr(5), Rating: search.RatingA},
			}},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Modules:         []search.ModuleFilter{module("Frame Shift Drive", 5, search.RatingA)},
				MaxAgeDays:      search.DefaultShipsAndModulesMaxAgeDays,
				Location:        search.LocationAny,
				Sort:            search.SortDistance,
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "class and rating optional, class 0 kept",
			in: search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{
				{Name: "Fuel Scoop"},
				{Name: "Lightweight Alloy", Class: ptr(search.MinModuleClass)},
				{Name: "Life Support", Rating: search.RatingI},
			}},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Modules: []search.ModuleFilter{
					{Name: "Fuel Scoop"},
					{Name: "Lightweight Alloy", Class: ptr(0)},
					{Name: "Life Support", Rating: search.RatingI},
				},
				MaxAgeDays: search.DefaultShipsAndModulesMaxAgeDays,
				Location:   search.LocationAny,
				Sort:       search.SortDistance,
				Limit:      search.DefaultLimit,
			},
		},
		{
			name: "repeats dropped, first kept",
			in: search.StationQuery{
				ReferenceSystem: "Sol",
				Ships:           []string{"Python", " Python", "Anaconda"},
				Modules: []search.ModuleFilter{
					module("Fuel Scoop", 6, search.RatingA),
					module(" Fuel Scoop ", 6, search.RatingA),
					module("Fuel Scoop", 6, search.RatingB),
				},
			},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Ships:           []string{"Python", "Anaconda"},
				Modules: []search.ModuleFilter{
					module("Fuel Scoop", 6, search.RatingA),
					module("Fuel Scoop", 6, search.RatingB),
				},
				MaxAgeDays: search.DefaultShipsAndModulesMaxAgeDays,
				Location:   search.LocationAny,
				Sort:       search.SortDistance,
				Limit:      search.DefaultLimit,
			},
		},
		{
			name: "given values at their limits kept",
			in: search.StationQuery{
				ReferenceSystem: "Sol",
				Ships:           []string{"Anaconda", "Python", "Krait MkII"},
				Modules: []search.ModuleFilter{
					module("Fuel Scoop", search.MaxModuleClass, search.RatingA),
					module("Life Support", search.MinModuleClass, search.RatingI),
					{Name: "Frame Shift Drive"},
				},
				MaxAgeDays: search.MaxAgeDaysLimit,
				Limit:      search.MaxLimit,
			},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Ships:           []string{"Anaconda", "Python", "Krait MkII"},
				Modules: []search.ModuleFilter{
					module("Fuel Scoop", 8, search.RatingA),
					module("Life Support", 0, search.RatingI),
					{Name: "Frame Shift Drive"},
				},
				MaxAgeDays: search.MaxAgeDaysLimit,
				Location:   search.LocationAny,
				Sort:       search.SortDistance,
				Limit:      search.MaxLimit,
			},
		},
		{
			name: "empty lists are none",
			in:   search.StationQuery{ReferenceSystem: "Sol", Ships: []string{}, Modules: []search.ModuleFilter{}, MaxAgeDays: -4},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				MaxAgeDays:      -4,
				Location:        search.LocationAny,
				Sort:            search.SortDistance,
				Limit:           search.DefaultLimit,
			},
		},
		{
			// find_stations makes such a query on every call.
			name: "neither ships nor modules stays valid, age limit unused",
			in:   search.StationQuery{ReferenceSystem: "Sol", MaxAgeDays: 9999},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				MaxAgeDays:      9999,
				Location:        search.LocationAny,
				Sort:            search.SortDistance,
				Limit:           search.DefaultLimit,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ships := slices.Clone(tc.in.Ships)
			var modules []search.ModuleFilter
			for _, m := range tc.in.Modules {
				if m.Class != nil {
					m.Class = ptr(*m.Class)
				}
				modules = append(modules, m)
			}

			got, err := tc.in.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Normalize =\n%+v\nwant\n%+v", got, tc.want)
			}
			for _, w := range []func() (search.TimeWindow, bool){got.MarketWindow, got.ShipyardWindow, got.OutfittingWindow} {
				if _, ok := w(); ok {
					t.Error("Normalize set a freshness window; only Service may")
				}
			}

			// Service writes the resolved names into the normalised copy; the
			// caller's query must not change under it.
			for i := range got.Ships {
				got.Ships[i] = "changed"
			}
			for i := range got.Modules {
				got.Modules[i].Name = "changed"
				if got.Modules[i].Class != nil {
					*got.Modules[i].Class = 99
				}
			}
			if !reflect.DeepEqual(tc.in.Ships, ships) && len(ships) > 0 {
				t.Errorf("changing the normalised ships changed the caller's: %q, was %q", tc.in.Ships, ships)
			}
			if !reflect.DeepEqual(tc.in.Modules, modules) && len(modules) > 0 {
				t.Errorf("changing the normalised modules changed the caller's: %+v, was %+v", tc.in.Modules, modules)
			}

			fresh, err := tc.in.Normalize()
			if err != nil {
				t.Fatal(err)
			}
			again, err := fresh.Normalize()
			if err != nil || !reflect.DeepEqual(again, fresh) {
				t.Errorf("Normalize is not idempotent: %+v, %v", again, err)
			}
		})
	}
}

func TestNormalizeShipsAndModulesRejects(t *testing.T) {
	withShips := func(ships ...string) search.StationQuery {
		return search.StationQuery{ReferenceSystem: "Sol", Ships: ships}
	}
	withModules := func(modules ...search.ModuleFilter) search.StationQuery {
		return search.StationQuery{ReferenceSystem: "Sol", Modules: modules}
	}
	tooMany := func(n int, f func(i int) string) []string {
		var out []string
		for i := range n {
			out = append(out, f(i))
		}
		return out
	}
	tests := []struct {
		name    string
		in      search.StationQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"empty ship name", withShips("Python", ""),
			"Ships", search.ProblemMissing, ""},
		{"blank ship name", withShips(" \t "),
			"Ships", search.ProblemMissing, " \t "},
		{"more ships than the most", withShips(tooMany(search.MaxShips+1, func(i int) string { return shipNames[i] })...),
			"Ships", search.ProblemAboveMax, "4"},
		{"empty module name", withModules(search.ModuleFilter{Name: ""}),
			"Modules.Name", search.ProblemMissing, ""},
		{"blank module name", withModules(module("Fuel Scoop", 6, search.RatingA), search.ModuleFilter{Name: "   "}),
			"Modules.Name", search.ProblemMissing, "   "},
		{"class below 0", withModules(module("Fuel Scoop", -1, search.RatingA)),
			"Modules.Class", search.ProblemNegative, "-1"},
		{"class above 8", withModules(module("Fuel Scoop", search.MaxModuleClass+1, "")),
			"Modules.Class", search.ProblemAboveMax, "9"},
		{"rating outside A to I", withModules(module("Fuel Scoop", 6, "J")),
			"Modules.Rating", search.ProblemNotInSet, "J"},
		{"rating in the wrong case", withModules(search.ModuleFilter{Name: "Fuel Scoop", Rating: "a"}),
			"Modules.Rating", search.ProblemNotInSet, "a"},
		{"rating of two letters", withModules(search.ModuleFilter{Name: "Fuel Scoop", Rating: "AB"}),
			"Modules.Rating", search.ProblemNotInSet, "AB"},
		{"more module filters than the most", withModules(
			search.ModuleFilter{Name: "Fuel Scoop"}, search.ModuleFilter{Name: "Life Support"},
			search.ModuleFilter{Name: "Frame Shift Drive"}, search.ModuleFilter{Name: "Lightweight Alloy"}),
			"Modules", search.ProblemAboveMax, "4"},
		{"age limit below 1 with ships", func() search.StationQuery {
			q := withShips("Python")
			q.MaxAgeDays = -1
			return q
		}(), "MaxAgeDays", search.ProblemNegative, "-1"},
		{"age limit above the greatest with modules", func() search.StationQuery {
			q := withModules(search.ModuleFilter{Name: "Fuel Scoop"})
			q.MaxAgeDays = search.MaxAgeDaysLimit + 1
			return q
		}(), "MaxAgeDays", search.ProblemAboveMax, "366"},
		{"market part with ships", func() search.StationQuery {
			q := marketQuery("Tritium", search.SideBuy, 1)
			q.Ships = []string{"Python"}
			return q
		}(), "Market", search.ProblemNotInSet, "Tritium"},
		{"market part with modules", func() search.StationQuery {
			q := marketQuery("Tritium", search.SideSell, 1)
			q.Modules = []search.ModuleFilter{{Name: "Fuel Scoop"}}
			return q
		}(), "Market", search.ProblemNotInSet, "Tritium"},
		{"price sort with ships", func() search.StationQuery {
			q := withShips("Python")
			q.Sort = search.SortPrice
			return q
		}(), "Sort", search.ProblemNotInSet, "price"},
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
			if !reflect.DeepEqual(got, search.StationQuery{}) {
				t.Errorf("Normalize returned a query with its error: %+v", got)
			}
			src := shipModuleSource(search.StationPage{})
			if _, err := search.NewService(src, fixedNow).Stations(context.Background(), tc.in); !errors.As(err, &iq) {
				t.Errorf("Service error = %v, want *InvalidQueryError", err)
			}
			if len(src.calls) != 0 {
				t.Errorf("calls = %q, want none", src.calls)
			}
		})
	}
}

// TestShipAndModuleQueriesAlwaysHaveFreshnessWindow checks that no ship or
// module search can run without a window on the data it asks about: the
// service always sets one, nothing else can, and such a query without one
// cannot pass verification.
func TestShipAndModuleQueriesAlwaysHaveFreshnessWindow(t *testing.T) {
	kinds := []struct {
		name                 string
		query                search.StationQuery
		shipyard, outfitting bool
	}{
		{"ships", search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"python mk ii"}}, true, false},
		{"modules", search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "fuel scoop"}}}, false, true},
		{"both", search.StationQuery{
			ReferenceSystem: "Sol", Ships: []string{"Anaconda"},
			Modules: []search.ModuleFilter{module("Life Support", 5, search.RatingD)},
		}, true, true},
	}
	day := 24 * time.Hour
	t.Run("every ship or module query reaching the source has one, on the right data", func(t *testing.T) {
		for _, k := range kinds {
			for _, age := range []int{0, 1, search.DefaultShipsAndModulesMaxAgeDays, search.MaxAgeDaysLimit} {
				q := k.query
				q.MaxAgeDays = age
				got := shipModuleWindowed(t, q, fixedNow)
				days := age
				if days == 0 {
					days = search.DefaultShipsAndModulesMaxAgeDays
				}
				want := search.TimeWindow{From: fixedNow().Add(-time.Duration(days) * day), To: fixedNow().Add(day)}
				sw, sok := got.ShipyardWindow()
				ow, ook := got.OutfittingWindow()
				if sok != k.shipyard || ook != k.outfitting {
					t.Errorf("%s, age %d: shipyard window %t, outfitting window %t; want %t, %t",
						k.name, age, sok, ook, k.shipyard, k.outfitting)
				}
				if sok && sw != want {
					t.Errorf("%s, age %d: shipyard window %v, want %v", k.name, age, sw, want)
				}
				if ook && ow != want {
					t.Errorf("%s, age %d: outfitting window %v, want %v", k.name, age, ow, want)
				}
				if _, ok := got.MarketWindow(); ok {
					t.Errorf("%s, age %d: a query with no market part has a market window", k.name, age)
				}
			}
		}
	})
	t.Run("a query with neither has none", func(t *testing.T) {
		src := shipModuleSource(goodPage())
		if _, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol", MaxAgeDays: 30}); err != nil {
			t.Fatal(err)
		}
		q := src.queries[0]
		for _, w := range []func() (search.TimeWindow, bool){q.MarketWindow, q.ShipyardWindow, q.OutfittingWindow} {
			if _, ok := w(); ok {
				t.Error("a query with no market part, ships or modules got a window")
			}
		}
	})
	t.Run("a window brought from an earlier search is replaced", func(t *testing.T) {
		old := shipModuleWindowed(t, kinds[2].query, func() time.Time { return fixedNow().AddDate(-1, 0, 0) })
		got := shipModuleWindowed(t, old, fixedNow)
		for _, w := range []func() (search.TimeWindow, bool){got.ShipyardWindow, got.OutfittingWindow} {
			if win, _ := w(); !win.To.Equal(fixedNow().Add(day)) {
				t.Errorf("window ends %v, want %v from the service's own clock", win.To, fixedNow().Add(day))
			}
		}
		old.Ships, old.Modules = nil, nil
		src := shipModuleSource(goodPage())
		if _, err := search.NewService(src, fixedNow).Stations(context.Background(), old); err != nil {
			t.Fatal(err)
		}
		if _, ok := src.queries[0].MarketWindow(); ok {
			t.Error("a query with neither kept a window it brought with it")
		}
	})
	t.Run("Normalize sets none", func(t *testing.T) {
		for _, k := range kinds {
			n, err := k.query.Normalize()
			if err != nil {
				t.Fatal(err)
			}
			_, sok := n.ShipyardWindow()
			_, ook := n.OutfittingWindow()
			if sok || ook {
				t.Errorf("%s: Normalize set a window", k.name)
			}
		}
	})
	t.Run("verification refuses a ship or module query with none", func(t *testing.T) {
		for _, k := range kinds {
			n, err := k.query.Normalize()
			if err != nil {
				t.Fatal(err)
			}
			err = search.VerifyStations(n, search.StationPage{})
			var ce *search.SourceContractError
			if err == nil || errors.As(err, &ce) {
				t.Errorf("%s: VerifyStations = %v, want an error that does not blame the source", k.name, err)
			}
		}
	})
	t.Run("rows are verified against the service's window", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			age  time.Duration
			ok   bool
		}{
			{"inside", 29 * day, true},
			{"older than the default limit", 31 * day, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				row := shipModuleRow(1, 5, tc.age)
				src := shipModuleSource(search.StationPage{Stations: []search.Station{row}, Total: 1})
				_, err := search.NewService(src, fixedNow).Stations(context.Background(), shipsAndModulesRaw())
				var ce *search.SourceContractError
				if tc.ok && err != nil {
					t.Fatalf("error = %v, want none", err)
				}
				if !tc.ok && !errors.As(err, &ce) {
					t.Fatalf("error = %v, want *SourceContractError", err)
				}
			})
		}
	})
}

func TestResolveShipNames(t *testing.T) {
	for _, tc := range []struct {
		given []string
		want  []string
	}{
		{[]string{"Python Mk II"}, []string{"Python MkII"}},
		{[]string{"python mkii"}, []string{"Python MkII"}},
		{[]string{"Python"}, []string{"Python"}},
		{[]string{" PYTHON "}, []string{"Python"}},
		{[]string{"Anaconda MkII"}, []string{"Anaconda Mk II"}},
		{[]string{"Krait Mk II", "type 9 heavy"}, []string{"Krait MkII", "Type-9 Heavy"}},
		{[]string{"Python", "Python Mk II"}, []string{"Python", "Python MkII"}},
		// Two spellings of one ship are asked for once.
		{[]string{"Python Mk II", "python mkii"}, []string{"Python MkII"}},
	} {
		t.Run(strings.Join(tc.given, "+"), func(t *testing.T) {
			src := shipModuleSource(search.StationPage{})
			q := search.StationQuery{ReferenceSystem: "Sol", Ships: slices.Clone(tc.given)}
			if _, err := search.NewService(src, fixedNow).Stations(context.Background(), q); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Stations"}) {
				t.Errorf("calls = %q, want the system, then the names once, then the search", src.calls)
			}
			if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabShip}) {
				t.Errorf("vocabularies fetched = %q, want ship", src.vocabs)
			}
			if got := src.queries[0].Ships; !slices.Equal(got, tc.want) {
				t.Errorf("source searched for %q, want the source's spellings %q", got, tc.want)
			}
			if !slices.Equal(q.Ships, tc.given) {
				t.Errorf("the caller's ships changed to %q", q.Ships)
			}
		})
	}
	t.Run("Python never matches Python MkII", func(t *testing.T) {
		for _, list := range [][]string{shipNames, {"Python MkII"}, {"Python"}} {
			if m, ok, _ := match.Match("Python", list); ok && m != "Python" {
				t.Errorf("Match(Python, %q) = %q", list, m)
			}
			if m, ok, _ := match.Match("Python Mk II", list); ok && m != "Python MkII" {
				t.Errorf("Match(Python Mk II, %q) = %q", list, m)
			}
		}
	})
	t.Run("no names fetched without ships or modules", func(t *testing.T) {
		src := shipModuleSource(goodPage())
		if _, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol"}); err != nil {
			t.Fatal(err)
		}
		if slices.Contains(src.calls, "Names") {
			t.Error("a query with no open names fetched names")
		}
	})
}

func TestResolveModuleNames(t *testing.T) {
	for _, tc := range []struct {
		name  string
		given []search.ModuleFilter
		want  []search.ModuleFilter
	}{
		{"case and spaces", []search.ModuleFilter{module("frame shift drive", 5, search.RatingA)},
			[]search.ModuleFilter{module("Frame Shift Drive", 5, search.RatingA)}},
		{"the plain drive is not the overcharged one", []search.ModuleFilter{{Name: "FrameShiftDrive"}},
			[]search.ModuleFilter{{Name: "Frame Shift Drive"}}},
		{"the overcharged drive by its own name", []search.ModuleFilter{{Name: "frame shift drive (sco)", Rating: search.RatingA}},
			[]search.ModuleFilter{{Name: "Frame Shift Drive (SCO)", Rating: search.RatingA}}},
		{"two modules", []search.ModuleFilter{module("fuel-scoop", 6, search.RatingA), module("LIFE SUPPORT", 5, search.RatingD)},
			[]search.ModuleFilter{module("Fuel Scoop", 6, search.RatingA), module("Life Support", 5, search.RatingD)}},
		{"two spellings of one filter asked for once",
			[]search.ModuleFilter{module("fuel scoop", 6, search.RatingA), module("Fuel_Scoop", 6, search.RatingA)},
			[]search.ModuleFilter{module("Fuel Scoop", 6, search.RatingA)}},
		{"one name in two classes kept apart",
			[]search.ModuleFilter{module("fuel scoop", 6, search.RatingA), module("Fuel Scoop", 5, search.RatingA)},
			[]search.ModuleFilter{module("Fuel Scoop", 6, search.RatingA), module("Fuel Scoop", 5, search.RatingA)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := shipModuleSource(search.StationPage{})
			given := slices.Clone(tc.given)
			q := search.StationQuery{ReferenceSystem: "Sol", Modules: tc.given}
			if _, err := search.NewService(src, fixedNow).Stations(context.Background(), q); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabModule}) {
				t.Errorf("vocabularies fetched = %q, want module once", src.vocabs)
			}
			if got := src.queries[0].Modules; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("source searched for %+v, want %+v", got, tc.want)
			}
			if !reflect.DeepEqual(q.Modules, given) {
				t.Errorf("the caller's modules changed to %+v", q.Modules)
			}
		})
	}
	t.Run("ships and modules together", func(t *testing.T) {
		src := shipModuleSource(search.StationPage{})
		q := search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"anaconda"}, Modules: []search.ModuleFilter{{Name: "life support"}}}
		if _, err := search.NewService(src, fixedNow).Stations(context.Background(), q); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabShip, search.VocabModule}) {
			t.Errorf("vocabularies fetched = %q, want ship then module", src.vocabs)
		}
		got := src.queries[0]
		if !slices.Equal(got.Ships, []string{"Anaconda"}) || got.Modules[0].Name != "Life Support" {
			t.Errorf("source searched for %q and %+v", got.Ships, got.Modules)
		}
	})
}

func TestUnknownShipStopsSearch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		query       search.StationQuery
		vocab       search.OpenVocabulary
		given       string
		suggestions []string
	}{
		// The closest name by letters first; the ship that shares the words
		// "Mk" and "II" follows it.
		{"misspelt ship", search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Pythn Mk II"}},
			search.VocabShip, "Pythn Mk II", []string{"Python MkII", "Anaconda Mk II"}},
		{"unknown second ship", search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Python", "Zzzzqqq"}},
			search.VocabShip, "Zzzzqqq", nil},
		{"unknown module", search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "Fuel Scop"}}},
			search.VocabModule, "Fuel Scop", []string{"Fuel Scoop"}},
		{"unknown module after a known ship", search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Python"},
			Modules: []search.ModuleFilter{{Name: "Qqqzzz"}}},
			search.VocabModule, "Qqqzzz", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := shipModuleSource(search.StationPage{Stations: []search.Station{shipModuleRow(1, 1, time.Hour)}, Total: 1})
			p, err := search.NewService(src, fixedNow).Stations(context.Background(), tc.query)
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Vocabulary != tc.vocab || un.Name != tc.given || !slices.Equal(un.Suggestions, tc.suggestions) {
				t.Errorf("error = %+v, want vocabulary %s, name %q, suggestions %q", *un, tc.vocab, tc.given, tc.suggestions)
			}
			if slices.Contains(src.calls, "Stations") {
				t.Error("the search ran with a name the source does not list")
			}
			if !reflect.DeepEqual(p, search.StationPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
	t.Run("an error fetching names passes through, and no search runs", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
		src := shipModuleSource(search.StationPage{})
		src.namesErr = cause
		_, err := search.NewService(src, fixedNow).Stations(context.Background(),
			search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}})
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("the search ran after the names could not be fetched")
		}
	})
}

// shipsAndModulesRaw asks for an Anaconda and a Python, a 6A Fuel Scoop and
// a 5D Life Support, as a caller writes it.
func shipsAndModulesRaw() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol",
		Ships:           []string{"anaconda", "Python"},
		Modules:         []search.ModuleFilter{module("fuel scoop", 6, search.RatingA), module("Life Support", 5, search.RatingD)},
		Limit:           5,
	}
}

// shipsAndModulesQuery is shipsAndModulesRaw as the source receives it on
// fixedNow.
func shipsAndModulesQuery(t *testing.T) search.StationQuery {
	t.Helper()
	return shipModuleWindowed(t, shipsAndModulesRaw(), fixedNow)
}

// shipModuleRow is a station that answers shipsAndModulesQuery, with its
// shipyard and outfitting updated age before fixedNow.
func shipModuleRow(id uint64, distance float64, age time.Duration) search.Station {
	return search.Station{
		MarketID:   id,
		Name:       "Station " + string(rune('A'+id%26)),
		Class:      search.ClassStation,
		DistanceLY: distance,
		LargestPad: search.PadLarge,
		Ships:      []search.ShipOffer{shipOffer("Anaconda", 146969451), shipOffer("Python", 56978179)},
		Modules: []search.ModuleOffer{
			offer("Fuel Scoop", 6, search.RatingA, 25887249),
			offer("Life Support", 5, search.RatingD, 113957),
		},
		ShipyardUpdatedAt:   fixedNow().Add(-age),
		OutfittingUpdatedAt: fixedNow().Add(-age),
	}
}

func shipsAndModulesPage() search.StationPage {
	return search.StationPage{Stations: []search.Station{
		shipModuleRow(1, 3, time.Hour),
		shipModuleRow(2, 3, 29*24*time.Hour),
		shipModuleRow(3, 40, 0),
	}, Total: 3}
}

func TestVerifyShipsAndModulesAccepts(t *testing.T) {
	t.Run("rows that sell everything asked for", func(t *testing.T) {
		if err := search.VerifyStations(shipsAndModulesQuery(t), shipsAndModulesPage()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty page", func(t *testing.T) {
		if err := search.VerifyStations(shipsAndModulesQuery(t), search.StationPage{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("data at both ends of the window", func(t *testing.T) {
		q := shipsAndModulesQuery(t)
		w, _ := q.ShipyardWindow()
		p := shipsAndModulesPage()
		p.Stations[0].ShipyardUpdatedAt, p.Stations[0].OutfittingUpdatedAt = w.From, w.To
		p.Stations[1].ShipyardUpdatedAt, p.Stations[1].OutfittingUpdatedAt = w.To, w.From
		if err := search.VerifyStations(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("several offers for one filter, in any order, and a missing price", func(t *testing.T) {
		q := shipsAndModulesQuery(t)
		p := shipsAndModulesPage()
		p.Stations[0].Modules = []search.ModuleOffer{
			{Name: "Life Support", Class: 5, Rating: search.RatingD},
			offer("Fuel Scoop", 6, search.RatingA, 1),
			offer("Fuel Scoop", 6, search.RatingA, 2),
		}
		p.Stations[1].Ships = []search.ShipOffer{{Name: "Python"}, shipOffer("Anaconda", 1)}
		if err := search.VerifyStations(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a filter with no class or rating takes any", func(t *testing.T) {
		q := shipModuleWindowed(t, search.StationQuery{ReferenceSystem: "Sol",
			Modules: []search.ModuleFilter{{Name: "Fuel Scoop"}, {Name: "Lightweight Alloy", Class: ptr(1)}, {Name: "Life Support", Rating: search.RatingD}},
		}, fixedNow)
		row := shipModuleRow(1, 3, time.Hour)
		row.Ships = nil
		row.Modules = []search.ModuleOffer{
			offer("Fuel Scoop", 2, search.RatingE, 1),
			offer("Fuel Scoop", 8, search.RatingA, 2),
			offer("Lightweight Alloy", 1, search.RatingI, 3),
			offer("Life Support", 1, search.RatingD, 4),
		}
		if err := search.VerifyStations(q, search.StationPage{Stations: []search.Station{row}}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("class 0 is a class like any other", func(t *testing.T) {
		q := shipModuleWindowed(t, search.StationQuery{ReferenceSystem: "Sol",
			Modules: []search.ModuleFilter{module("Lightweight Alloy", 0, search.RatingI)},
		}, fixedNow)
		row := shipModuleRow(1, 3, time.Hour)
		row.Ships = nil
		row.Modules = []search.ModuleOffer{offer("Lightweight Alloy", 0, search.RatingI, 0)}
		if err := search.VerifyStations(q, search.StationPage{Stations: []search.Station{row}}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("ships only: the outfitting time is not checked", func(t *testing.T) {
		q := shipModuleWindowed(t, search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Python"}}, fixedNow)
		row := shipModuleRow(1, 3, time.Hour)
		row.Ships, row.Modules, row.OutfittingUpdatedAt = []search.ShipOffer{shipOffer("Python", 1)}, nil, time.Time{}
		if err := search.VerifyStations(q, search.StationPage{Stations: []search.Station{row}}); err != nil {
			t.Fatal(err)
		}
	})
}

func TestVerifyShipsAndModulesRejects(t *testing.T) {
	tests := []struct {
		name   string
		mod    func(q search.StationQuery, p *search.StationPage)
		detail string // part of the error's Detail
	}{
		{"a row missing an asked ship", func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[1].Ships = []search.ShipOffer{shipOffer("Anaconda", 1)}
		}, "row 1 (market 2, \"Station C\"): does not sell the ship Python"},
		{"a row with the other Python only", func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[1].Ships = []search.ShipOffer{shipOffer("Anaconda", 1), shipOffer("Python MkII", 2)}
		}, "does not sell the ship Python"},
		{"a row listing a ship the query did not ask for", func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[1].Ships = append(p.Stations[1].Ships, shipOffer("Python MkII", 2))
		}, "lists the ship Python MkII, which the query did not ask for"},
		{"a row missing an asked module", func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[2].Modules = []search.ModuleOffer{offer("Fuel Scoop", 6, search.RatingA, 1)}
		}, "does not sell the module Life Support, class 5, rating D"},
		{"a row whose only matching name has another class", func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[0].Modules[0].Class = 5
		}, "does not sell the module Fuel Scoop, class 6, rating A"},
		{"a row whose class and rating match only on different offers", func(_ search.StationQuery, p *search.StationPage) {
			// A 6B scoop and a 5A scoop are not a 6A scoop.
			p.Stations[0].Modules = []search.ModuleOffer{
				offer("Fuel Scoop", 6, search.RatingB, 1),
				offer("Fuel Scoop", 5, search.RatingA, 2),
				offer("Life Support", 5, search.RatingD, 3),
			}
		}, "does not sell the module Fuel Scoop, class 6, rating A"},
		{"a row listing a module no filter asked for", func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[0].Modules = append(p.Stations[0].Modules, offer("Frame Shift Drive", 5, search.RatingA, 1))
		}, "lists the module Frame Shift Drive, class 5, rating A, which answers none of the query's filters"},
		{"shipyard data older than the window", func(q search.StationQuery, p *search.StationPage) {
			w, _ := q.ShipyardWindow()
			p.Stations[2].ShipyardUpdatedAt = w.From.Add(-time.Second)
		}, "shipyard data from"},
		{"shipyard data newer than the window", func(q search.StationQuery, p *search.StationPage) {
			w, _ := q.ShipyardWindow()
			p.Stations[0].ShipyardUpdatedAt = w.To.Add(time.Second)
		}, "shipyard data from"},
		{"no shipyard time", func(_ search.StationQuery, p *search.StationPage) {
			p.Stations[1].ShipyardUpdatedAt = time.Time{}
		}, "shipyard data from 0001-01-01T00:00:00Z is outside the window"},
		{"outfitting data older than the window", func(q search.StationQuery, p *search.StationPage) {
			w, _ := q.OutfittingWindow()
			p.Stations[1].OutfittingUpdatedAt = w.From.Add(-time.Second)
		}, "outfitting data from"},
		{"outfitting data newer than the window", func(q search.StationQuery, p *search.StationPage) {
			w, _ := q.OutfittingWindow()
			p.Stations[2].OutfittingUpdatedAt = w.To.Add(time.Second)
		}, "outfitting data from"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q, p := shipsAndModulesQuery(t), shipsAndModulesPage()
			if err := search.VerifyStations(q, p); err != nil {
				t.Fatalf("the unchanged page fails: %v", err)
			}
			tc.mod(q, &p)
			err := search.VerifyStations(q, p)
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("VerifyStations = %v, want *SourceContractError", err)
			}
			if !strings.Contains(ce.Detail, tc.detail) {
				t.Errorf("Detail = %q, want it to contain %q", ce.Detail, tc.detail)
			}
		})
	}
	t.Run("offers on a row of a query that asked for none", func(t *testing.T) {
		for name, mod := range map[string]func(*search.Station){
			"ships":   func(s *search.Station) { s.Ships = []search.ShipOffer{shipOffer("Python", 1)} },
			"modules": func(s *search.Station) { s.Modules = []search.ModuleOffer{offer("Fuel Scoop", 6, search.RatingA, 1)} },
		} {
			for _, q := range []search.StationQuery{strictQuery(t), buyQuery(t)} {
				p := strictPage()
				if q.Market != nil {
					p = buyPage()
				}
				mod(&p.Stations[0])
				var ce *search.SourceContractError
				if err := search.VerifyStations(q, p); !errors.As(err, &ce) {
					t.Fatalf("%s on a row of %+v: VerifyStations = %v, want *SourceContractError", name, q, err)
				}
				if !strings.Contains(ce.Detail, "did not ask for") && !strings.Contains(ce.Detail, "answers none") {
					t.Errorf("%s: Detail = %q, want it to name the offer the query did not ask for", name, ce.Detail)
				}
			}
		}
	})
	t.Run("through the service, no rows reach the caller", func(t *testing.T) {
		p := shipsAndModulesPage()
		p.Stations[0].Modules[0].Rating = search.RatingB
		src := shipModuleSource(p)
		got, err := search.NewService(src, fixedNow).Stations(context.Background(), shipsAndModulesRaw())
		var ce *search.SourceContractError
		if !errors.As(err, &ce) {
			t.Fatalf("error = %v, want *SourceContractError", err)
		}
		if !reflect.DeepEqual(got, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", got)
		}
	})
}

func TestModuleFilterMatches(t *testing.T) {
	scoop := offer("Fuel Scoop", 6, search.RatingA, 1)
	for _, tc := range []struct {
		name   string
		filter search.ModuleFilter
		want   bool
	}{
		{"name, class and rating", module("Fuel Scoop", 6, search.RatingA), true},
		{"name only", search.ModuleFilter{Name: "Fuel Scoop"}, true},
		{"name and class", search.ModuleFilter{Name: "Fuel Scoop", Class: ptr(6)}, true},
		{"name and rating", search.ModuleFilter{Name: "Fuel Scoop", Rating: search.RatingA}, true},
		{"another class", module("Fuel Scoop", 5, search.RatingA), false},
		{"class 0 is not any class", search.ModuleFilter{Name: "Fuel Scoop", Class: ptr(0)}, false},
		{"another rating", search.ModuleFilter{Name: "Fuel Scoop", Rating: search.RatingB}, false},
		{"another name", module("Fuel Scoop (SCO)", 6, search.RatingA), false},
		{"another case", search.ModuleFilter{Name: "fuel scoop"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.filter.Matches(scoop); got != tc.want {
				t.Errorf("Matches = %t, want %t", got, tc.want)
			}
		})
	}
}

// TestServiceTrimsOffers checks the bound on a row's offer lists: one offer
// a ship, at most MaxModuleOffers module offers with one for every filter,
// and a count of the rest. Trimming happens after verification, so every
// offer the source sent was checked.
func TestServiceTrimsOffers(t *testing.T) {
	run := func(t *testing.T, q search.StationQuery, row search.Station) search.Station {
		t.Helper()
		src := shipModuleSource(search.StationPage{Stations: []search.Station{row}, Total: 1})
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Stations) != 1 {
			t.Fatalf("%d rows, want 1", len(p.Stations))
		}
		return p.Stations[0]
	}
	fsd := func(class int, rating search.ModuleRating, price *int) search.ModuleOffer {
		return search.ModuleOffer{Name: "Frame Shift Drive", Class: class, Rating: rating, Price: price}
	}

	t.Run("a filter with no class or rating keeps the best few and counts the rest", func(t *testing.T) {
		row := shipModuleRow(1, 3, time.Hour)
		row.Ships = nil
		row.Modules = []search.ModuleOffer{
			fsd(2, search.RatingE, ptr(1980)), fsd(5, search.RatingA, ptr(5103953)), fsd(5, search.RatingA, nil),
			fsd(3, search.RatingA, ptr(507912)), fsd(5, search.RatingD, ptr(162586)), fsd(5, search.RatingA, ptr(5000000)),
			fsd(7, search.RatingE, ptr(1)),
		}
		source := slices.Clone(row.Modules)
		got := run(t, search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "frame shift drive"}}}, row)
		want := []search.ModuleOffer{
			fsd(7, search.RatingE, ptr(1)), fsd(5, search.RatingA, ptr(5000000)), fsd(5, search.RatingA, ptr(5103953)), fsd(5, search.RatingA, nil),
		}
		if !reflect.DeepEqual(got.Modules, want) {
			t.Errorf("Modules = %+v, want %+v", got.Modules, want)
		}
		if got.ModulesOmitted != 3 {
			t.Errorf("ModulesOmitted = %d, want 3", got.ModulesOmitted)
		}
		if !reflect.DeepEqual(row.Modules, source) {
			t.Error("trimming changed the source's row")
		}
	})
	t.Run("every filter keeps an offer", func(t *testing.T) {
		row := shipModuleRow(1, 3, time.Hour)
		row.Ships = nil
		row.Modules = []search.ModuleOffer{
			fsd(7, search.RatingA, ptr(1)), fsd(6, search.RatingA, ptr(1)), fsd(5, search.RatingA, ptr(1)),
			fsd(4, search.RatingA, ptr(1)), fsd(3, search.RatingA, ptr(1)),
			offer("Life Support", 1, search.RatingE, 1),
			offer("Fuel Scoop", 1, search.RatingE, 1),
		}
		got := run(t, search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{
			{Name: "Frame Shift Drive"}, {Name: "Fuel Scoop"}, {Name: "Life Support"},
		}}, row)
		want := []search.ModuleOffer{
			fsd(7, search.RatingA, ptr(1)), offer("Fuel Scoop", 1, search.RatingE, 1), offer("Life Support", 1, search.RatingE, 1),
			fsd(6, search.RatingA, ptr(1)),
		}
		if !reflect.DeepEqual(got.Modules, want) || got.ModulesOmitted != 3 {
			t.Errorf("Modules = %+v, omitted %d; want %+v, omitted 3", got.Modules, got.ModulesOmitted, want)
		}
	})
	t.Run("offers with no price come last, in the source's order", func(t *testing.T) {
		row := shipModuleRow(1, 3, time.Hour)
		row.Ships = nil
		noPrice := search.ModuleOffer{Name: "Lightweight Alloy", Class: 1, Rating: search.RatingI}
		row.Modules = []search.ModuleOffer{noPrice, offer("Lightweight Alloy", 1, search.RatingI, 7), noPrice}
		got := run(t, search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{{Name: "Lightweight Alloy"}}}, row)
		want := []search.ModuleOffer{offer("Lightweight Alloy", 1, search.RatingI, 7), noPrice, noPrice}
		if !reflect.DeepEqual(got.Modules, want) || got.ModulesOmitted != 0 {
			t.Errorf("Modules = %+v, omitted %d; want %+v, omitted 0", got.Modules, got.ModulesOmitted, want)
		}
	})
	t.Run("an offer answering two filters is kept once", func(t *testing.T) {
		row := shipModuleRow(1, 3, time.Hour)
		row.Ships = nil
		row.Modules = []search.ModuleOffer{fsd(5, search.RatingA, ptr(1))}
		got := run(t, search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{
			{Name: "Frame Shift Drive"}, module("Frame Shift Drive", 5, search.RatingA),
		}}, row)
		if !reflect.DeepEqual(got.Modules, row.Modules) || got.ModulesOmitted != 0 {
			t.Errorf("Modules = %+v, omitted %d", got.Modules, got.ModulesOmitted)
		}
	})
	t.Run("one offer a ship, in the query's order", func(t *testing.T) {
		row := shipModuleRow(1, 3, time.Hour)
		row.Modules = nil
		row.Ships = []search.ShipOffer{shipOffer("Python", 1), shipOffer("Anaconda", 2), shipOffer("Python", 3)}
		got := run(t, search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"anaconda", "python"}}, row)
		want := []search.ShipOffer{shipOffer("Anaconda", 2), shipOffer("Python", 1)}
		if !reflect.DeepEqual(got.Ships, want) || got.Modules != nil || got.ModulesOmitted != 0 {
			t.Errorf("row = %+v, want ships %+v and no modules", got, want)
		}
	})
	t.Run("a query with neither leaves rows as the source gave them", func(t *testing.T) {
		src := shipModuleSource(goodPage())
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol"})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(p.Stations, goodPage().Stations) {
			t.Errorf("rows = %+v", p.Stations)
		}
	})
	t.Run("the bound holds every filter", func(t *testing.T) {
		if search.MaxModuleOffers < search.MaxModules {
			t.Errorf("MaxModuleOffers %d is below MaxModules %d: a filter could keep no offer",
				search.MaxModuleOffers, search.MaxModules)
		}
	})
}
