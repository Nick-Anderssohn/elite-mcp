package search_test

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover the looser readings of a typed name that
// resolveNames takes when the name as typed is not in the source's list: with
// a final s dropped from each word, and, for a module's name, with its
// abbreviations written out.

// abbreviationWriter stands in for gamedata.WriteOutAbbreviations, which
// search may not import: it writes each word FSD, in any case and with or
// without a final s, as Frame Shift Drive, keeps the rest as typed, and
// counts its calls.
type abbreviationWriter struct{ calls int }

var fsdWord = regexp.MustCompile(`(?i)\bfsds?\b`)

func (w *abbreviationWriter) write(name string) (string, bool) {
	w.calls++
	written := fsdWord.ReplaceAllString(name, "Frame Shift Drive")
	return written, written != name
}

// spanshModuleNames are spellings from Spansh's module list: its three models
// of frame shift drive, the modules with FSD in their names, and its two
// spellings of one cabin.
var spanshModuleNames = []string{
	"Frame Shift Drive (SCO)", "Frame Shift Drive", "Frame Shift Drive Interdictor",
	"Guardian FSD Booster", "Mk II Supercharge Optimised Frame Shift Drive (SCO)",
	"Rocket Propelled FSD Disruptor", "Fuel Scoop",
	"MkII Business Class Passenger Cabin", "Mk II Business Class Passenger Cabin",
}

// resolvedName runs, through a Service over a source whose list for v is
// list, the least search that asks for the name given in v, and returns the
// name the source was asked to search for, the source, and the error. opts
// are the Service's options.
func resolvedName(t *testing.T, v search.OpenVocabulary, list []string, given string, opts ...search.Option) (string, *fakeSource, error) {
	t.Helper()
	src := &fakeSource{
		systems: []search.System{sol},
		names:   map[search.OpenVocabulary][]string{v: list},
	}
	svc := search.NewService(src, fixedNow, opts...)
	ctx := context.Background()
	var err error
	switch v {
	case search.VocabCommodity, search.VocabShip, search.VocabModule:
		q := search.StationQuery{ReferenceSystem: "Sol"}
		switch v {
		case search.VocabCommodity:
			q.Market = &search.MarketFilter{Commodity: given, Side: search.SideBuy}
		case search.VocabShip:
			q.Ships = []string{given}
		default:
			q.Modules = []search.ModuleFilter{{Name: given}}
		}
		_, err = svc.Stations(ctx, q)
	case search.VocabMaterial, search.VocabRingHotspot, search.VocabBodySubtype, search.VocabVolcanism, search.VocabAtmosphere:
		q := search.BodyQuery{ReferenceSystem: "Sol"}
		switch v {
		case search.VocabMaterial:
			q.Materials = []search.MaterialFilter{{Name: given}}
		case search.VocabRingHotspot:
			q.Hotspots = []search.HotspotFilter{{Mineral: given}}
		case search.VocabBodySubtype:
			q.Subtypes = []string{given}
		case search.VocabVolcanism:
			q.Volcanism = []string{given}
		default:
			q.Atmospheres = []string{given}
		}
		_, err = svc.Bodies(ctx, q)
	case search.VocabFactionState, search.VocabPower:
		q := search.SystemQuery{ReferenceSystem: "Sol"}
		if v == search.VocabFactionState {
			q.FactionStates = []string{given}
		} else {
			q.ControllingPowers = []string{given}
		}
		_, err = svc.Systems(ctx, q)
	default:
		t.Fatalf("no search asks for a name of vocabulary %s", v)
	}
	if err != nil {
		return "", src, err
	}
	if !slices.Equal(src.vocabs, []search.OpenVocabulary{v}) {
		t.Errorf("vocabularies fetched = %q, want the list of %s once", src.vocabs, v)
	}
	switch {
	case len(src.queries) == 1:
		q := src.queries[0]
		switch {
		case q.Market != nil:
			return q.Market.Commodity, src, nil
		case len(q.Ships) == 1:
			return q.Ships[0], src, nil
		case len(q.Modules) == 1:
			return q.Modules[0].Name, src, nil
		}
	case len(src.bodyQueries) == 1:
		q := src.bodyQueries[0]
		for _, names := range [][]string{q.Subtypes, q.Volcanism, q.Atmospheres} {
			if len(names) == 1 {
				return names[0], src, nil
			}
		}
		if len(q.Materials) == 1 {
			return q.Materials[0].Name, src, nil
		}
		if len(q.Hotspots) == 1 {
			return q.Hotspots[0].Mineral, src, nil
		}
	case len(src.systemQueries) == 1:
		q := src.systemQueries[0]
		if len(q.FactionStates) == 1 {
			return q.FactionStates[0], src, nil
		}
		if len(q.ControllingPowers) == 1 {
			return q.ControllingPowers[0], src, nil
		}
	}
	t.Fatalf("the source was asked no search for one name: calls %q", src.calls)
	return "", src, nil
}

// wantUnknownName fails the test unless err is an *UnknownNameError of v that
// holds given as typed and suggestions, and the search did not run.
func wantUnknownName(t *testing.T, err error, src *fakeSource, v search.OpenVocabulary, given string, suggestions []string) {
	t.Helper()
	var un *search.UnknownNameError
	if !errors.As(err, &un) {
		t.Fatalf("error = %v, want *UnknownNameError", err)
	}
	if un.Vocabulary != v || un.Name != given || !slices.Equal(un.Suggestions, suggestions) {
		t.Errorf("error = %+v, want vocabulary %s, name %q and suggestions %q", *un, v, given, suggestions)
	}
	if len(un.Suggestions) > search.MaxSuggestions {
		t.Errorf("%d suggestions, more than %d", len(un.Suggestions), search.MaxSuggestions)
	}
	for _, call := range []string{"Stations", "Bodies", "Systems"} {
		if slices.Contains(src.calls, call) {
			t.Errorf("the search ran with a name the source does not list: calls %q", src.calls)
		}
	}
}

func TestANameWithAFinalS(t *testing.T) {
	// Each vocabulary resolveNames reads takes a name with an s too many or
	// too few.
	for _, tc := range []struct {
		name  string
		vocab search.OpenVocabulary
		list  []string
		given map[string]string // typed name: the name searched for
	}{
		{"commodity", search.VocabCommodity, append(slices.Clone(commodityNames), "Void Opal"), map[string]string{
			"Void Opals": "Void Opal", "Low Temperature Diamond": "Low Temperature Diamonds",
			"agronomic treatments": "Agronomic Treatment",
		}},
		{"ship", search.VocabShip, shipNames, map[string]string{"Pythons": "Python", "anacondas": "Anaconda"}},
		{"module", search.VocabModule, moduleNames, map[string]string{
			"Fuel Scoops": "Fuel Scoop", "frame shift drives": "Frame Shift Drive",
		}},
		{"material", search.VocabMaterial, materialNames, map[string]string{"Irons": "Iron", "arsenics": "Arsenic"}},
		{"ring_hotspot", search.VocabRingHotspot, hotspotNames, map[string]string{
			"Void Opal": "Void Opals", "low temperature diamond": "Low Temperature Diamonds", "Painites": "Painite",
		}},
		{"body_subtype", search.VocabBodySubtype, subtypeNames, map[string]string{
			"Water worlds": "Water world", "earth-like worlds": "Earth-like world",
		}},
		{"volcanism", search.VocabVolcanism, volcanismNames, map[string]string{
			"Water Geyser": "Water Geysers", "major water geyser": "Major Water Geysers",
		}},
		{"atmosphere", search.VocabAtmosphere, atmosphereNames, map[string]string{
			"No atmospheres": "No atmosphere", "Thick Ammonias": "Thick Ammonia",
		}},
		{"faction_state", search.VocabFactionState, factionStateNames, map[string]string{
			"Elections": "Election", "civil wars": "Civil War",
		}},
		{"power", search.VocabPower, powerNames, map[string]string{
			"Felicia Winter": "Felicia Winters", "Aisling Duvals": "Aisling Duval",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for given, want := range tc.given {
				got, _, err := resolvedName(t, tc.vocab, tc.list, given)
				if err != nil {
					t.Errorf("%q: %v", given, err)
					continue
				}
				if got != want {
					t.Errorf("%q searched for %q, want %q", given, got, want)
				}
			}
		})
	}

	t.Run("as_typed_wins", func(t *testing.T) {
		// A list that holds a name with its s and without: each is found as
		// typed, and never as the other.
		list := []string{"Void Opals", "Void Opal", "Gold"}
		for given, want := range map[string]string{"Void Opal": "Void Opal", "void opals": "Void Opals"} {
			got, _, err := resolvedName(t, search.VocabCommodity, list, given)
			if err != nil || got != want {
				t.Errorf("%q searched for %q, %v; want %q", given, got, err, want)
			}
		}
	})

	t.Run("two_names_fit", func(t *testing.T) {
		// Spansh lists the cabin under two spellings, and a typed name that
		// fits both only once its s is dropped takes neither.
		given := "Mk II Business Class Passenger Cabins"
		_, src, err := resolvedName(t, search.VocabModule, spanshModuleNames, given)
		wantUnknownName(t, err, src, search.VocabModule, given,
			[]string{"MkII Business Class Passenger Cabin", "Mk II Business Class Passenger Cabin"})
	})

	t.Run("star_class_letter", func(t *testing.T) {
		// A known consequence of the rule as decided (owner, 2026-12-07: every
		// vocabulary, with no list of exceptions), pinned here and raised with
		// the owner: in a star's subtype the S of a class such as MS or CS is
		// a letter, not a plural, yet it is dropped as any final s is. So a
		// typed "M-type Star", which Spansh does not list, finds the carbon
		// star "MS-type Star", and "CS Star", a class the journal writes but
		// Spansh does not list, finds "C Star". Should the owner narrow the
		// rule, these cases become refusals.
		list := []string{
			"C Star", "CJ Star", "CN Star", "M (Red dwarf) Star", "MS-type Star",
			"S-type Star", "Wolf-Rayet C Star", "Water world",
		}
		for given, want := range map[string]string{"M-type Star": "MS-type Star", "CS Star": "C Star"} {
			if _, ok, _ := match.Match(given, list); ok {
				t.Fatalf("%q is found as typed; the case tests nothing", given)
			}
			got, _, err := resolvedName(t, search.VocabBodySubtype, list, given)
			if err != nil || got != want {
				t.Errorf("%q searched for %q, %v; want %q", given, got, err, want)
			}
		}
	})

	t.Run("still_unknown", func(t *testing.T) {
		// A misspelt name is offered the closest names of the name as typed,
		// as before.
		for _, tc := range []struct {
			vocab search.OpenVocabulary
			list  []string
			given string
		}{
			{search.VocabCommodity, commodityNames, "Tritum"},
			{search.VocabVolcanism, volcanismNames, "Water Geyzers"},
			{search.VocabPower, powerNames, "Duval"},
			{search.VocabModule, moduleNames, "Fuel Scoopz"},
		} {
			_, _, want := match.Match(tc.given, tc.list)
			if len(want) == 0 {
				t.Fatalf("%q: the matcher offers no closest names; the case tests nothing", tc.given)
			}
			_, src, err := resolvedName(t, tc.vocab, tc.list, tc.given)
			wantUnknownName(t, err, src, tc.vocab, tc.given, want)
		}
	})

	t.Run("not_a_station", func(t *testing.T) {
		// The station-name lookup offers a name that differs by a final s,
		// and one that writes out an abbreviation: neither is taken.
		for _, given := range []string{"Smith Port", "FSD Port"} {
			w := &abbreviationWriter{}
			src := &fakeSource{systems: []search.System{sol}, stationNames: []string{"Smiths Port", "Frame Shift Drive Port"}}
			svc := search.NewService(src, fixedNow, search.WithModuleAbbreviations(w.write))
			p, err := svc.Stations(context.Background(), search.StationQuery{ReferenceSystem: "Sol", StationName: given})
			wantUnknownName(t, err, src, search.VocabStation, given, []string{"Smiths Port", "Frame Shift Drive Port"})
			if !reflect.DeepEqual(p, search.StationPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
			if w.calls != 0 {
				t.Errorf("%q: the abbreviations of a station's name were written out %d times", given, w.calls)
			}
		}
	})

	t.Run("not_a_system", func(t *testing.T) {
		smiths := search.System{ID: 2, Name: "Smiths Point", X: 1, Y: 1, Z: 1}
		w := &abbreviationWriter{}
		src := &fakeSource{systems: []search.System{smiths}}
		svc := search.NewService(src, fixedNow, search.WithModuleAbbreviations(w.write))
		_, err := svc.Systems(context.Background(), search.SystemQuery{ReferenceSystem: "Smith Point"})
		var us *search.UnknownSystemError
		if !errors.As(err, &us) {
			t.Fatalf("error = %v, want *UnknownSystemError", err)
		}
		if us.Name != "Smith Point" {
			t.Errorf("error = %+v, want the name as typed", *us)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Errorf("the search ran from a system the lookup does not hold: calls %q", src.calls)
		}
		if w.calls != 0 {
			t.Errorf("the abbreviations of a system's name were written out %d times", w.calls)
		}
	})
}

func TestAbbreviationsInAModuleName(t *testing.T) {
	// resolve resolves given as a module's name, through a Service given the
	// writer, and returns the name searched for, the source, the writer and
	// the error.
	resolve := func(t *testing.T, given string) (string, *fakeSource, *abbreviationWriter, error) {
		t.Helper()
		w := &abbreviationWriter{}
		got, src, err := resolvedName(t, search.VocabModule, spanshModuleNames, given, search.WithModuleAbbreviations(w.write))
		return got, src, w, err
	}
	wantResolved := func(t *testing.T, cases map[string]string) {
		t.Helper()
		for given, want := range cases {
			got, _, _, err := resolve(t, given)
			if err != nil || got != want {
				t.Errorf("%q searched for %q, %v; want %q", given, got, err, want)
			}
		}
	}

	t.Run("alone", func(t *testing.T) {
		wantResolved(t, map[string]string{"FSD": "Frame Shift Drive", "fsd": "Frame Shift Drive", " Fsd ": "Frame Shift Drive"})
	})
	t.Run("with_a_final_s", func(t *testing.T) {
		wantResolved(t, map[string]string{"FSDs": "Frame Shift Drive", "fsds": "Frame Shift Drive"})
	})
	t.Run("inside_a_name", func(t *testing.T) {
		wantResolved(t, map[string]string{
			"FSD (SCO)": "Frame Shift Drive (SCO)", "fsd sco": "Frame Shift Drive (SCO)",
			"Mk II Supercharge Optimised FSD (SCO)": "Mk II Supercharge Optimised Frame Shift Drive (SCO)",
		})
	})
	t.Run("interdictor", func(t *testing.T) {
		wantResolved(t, map[string]string{
			"FSD Interdictor": "Frame Shift Drive Interdictor", "fsd interdictors": "Frame Shift Drive Interdictor",
		})
	})
	t.Run("a_name_as_typed_wins", func(t *testing.T) {
		// A name the list holds as typed, or with a final s dropped, is never
		// written out.
		for given, want := range map[string]string{
			"Guardian FSD Booster": "Guardian FSD Booster", "rocket propelled fsd disruptor": "Rocket Propelled FSD Disruptor",
			"Guardian FSD Boosters": "Guardian FSD Booster",
		} {
			got, _, w, err := resolve(t, given)
			if err != nil || got != want {
				t.Errorf("%q searched for %q, %v; want %q", given, got, err, want)
			}
			if w.calls != 0 {
				t.Errorf("%q: written out %d times, want never", given, w.calls)
			}
		}
	})
	t.Run("asked_for_once", func(t *testing.T) {
		w := &abbreviationWriter{}
		src := shipModuleSource(search.StationPage{})
		src.names[search.VocabModule] = spanshModuleNames
		q := search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{
			module("FSD", 5, "A"), module("Frame Shift Drive", 5, "A"), module("fsds", 4, "A"),
		}}
		if _, err := search.NewService(src, fixedNow, search.WithModuleAbbreviations(w.write)).Stations(context.Background(), q); err != nil {
			t.Fatal(err)
		}
		want := []search.ModuleFilter{module("Frame Shift Drive", 5, "A"), module("Frame Shift Drive", 4, "A")}
		if got := src.queries[0].Modules; !reflect.DeepEqual(got, want) {
			t.Errorf("source searched for modules %+v, want %+v", got, want)
		}
		if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabModule}) {
			t.Errorf("vocabularies fetched = %q, want the module list once", src.vocabs)
		}
	})
	t.Run("still_unknown", func(t *testing.T) {
		given := "FSD Boostr"
		_, src, _, err := resolve(t, given)
		_, _, typed := match.Match(given, spanshModuleNames)
		_, _, written := match.Match("Frame Shift Drive Boostr", spanshModuleNames)
		if !slices.Contains(typed, "Guardian FSD Booster") || len(written) == 0 {
			t.Fatalf("closest names %q of the name as typed and %q written out; the case tests nothing", typed, written)
		}
		var want []string
		for _, n := range append(slices.Clone(typed), written...) {
			if len(want) < search.MaxSuggestions && !slices.Contains(want, n) {
				want = append(want, n)
			}
		}
		if !slices.ContainsFunc(want, func(n string) bool { return !slices.Contains(typed, n) }) {
			t.Fatalf("suggestions %q hold no name of the written-out form; the case tests nothing", want)
		}
		wantUnknownName(t, err, src, search.VocabModule, given, want)
	})
	t.Run("only_modules", func(t *testing.T) {
		// No other vocabulary's names are written out, though the list
		// holds the written-out name.
		for _, v := range []search.OpenVocabulary{search.VocabShip, search.VocabCommodity} {
			w := &abbreviationWriter{}
			list := []string{"Frame Shift Drive", "Python"}
			_, src, err := resolvedName(t, v, list, "FSD", search.WithModuleAbbreviations(w.write))
			_, _, want := match.Match("FSD", list)
			wantUnknownName(t, err, src, v, "FSD", want)
			if w.calls != 0 {
				t.Errorf("%s: written out %d times, want never", v, w.calls)
			}
		}
	})
	t.Run("no_function_given", func(t *testing.T) {
		for _, given := range []string{"FSD", "FSD (SCO)"} {
			_, src, err := resolvedName(t, search.VocabModule, spanshModuleNames, given)
			_, _, want := match.Match(given, spanshModuleNames)
			wantUnknownName(t, err, src, search.VocabModule, given, want)
		}
		// A nil function is none.
		_, src, err := resolvedName(t, search.VocabModule, spanshModuleNames, "FSD", search.WithModuleAbbreviations(nil))
		_, _, want := match.Match("FSD", spanshModuleNames)
		wantUnknownName(t, err, src, search.VocabModule, "FSD", want)
	})
}
