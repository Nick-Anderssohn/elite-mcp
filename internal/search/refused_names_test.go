package search_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover how resolveNames reads a typed name against a
// list of the source's, as typed alone, and what the refusal of a name the
// list lacks holds: the closest names, ranked, and the whole list, or for a
// long list the names that share a word.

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
// are the Service's options. It fails the test unless the list was fetched
// once.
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
	if !slices.Equal(src.vocabs, []search.OpenVocabulary{v}) {
		t.Errorf("vocabularies fetched = %q, want the list of %s once", src.vocabs, v)
	}
	if err != nil {
		return "", src, err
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

// refusedNames fails the test unless err is an *UnknownNamesError, errors.As
// finds its first name through it, and no search ran, and returns the
// unknown names it holds.
func refusedNames(t *testing.T, err error, src *fakeSource) []*search.UnknownNameError {
	t.Helper()
	var all *search.UnknownNamesError
	if !errors.As(err, &all) {
		t.Fatalf("error = %v (%T), want *UnknownNamesError", err, err)
	}
	if len(all.Names) == 0 {
		t.Fatal("the *UnknownNamesError holds no name")
	}
	var first *search.UnknownNameError
	if !errors.As(err, &first) || first != all.Names[0] {
		t.Errorf("errors.As found %v, want the first unknown name", first)
	}
	for _, call := range []string{"Stations", "Bodies", "Systems"} {
		if slices.Contains(src.calls, call) {
			t.Errorf("the search ran with a name the source does not list: calls %q", src.calls)
		}
	}
	return all.Names
}

// refusedName fails the test unless err refuses one name, given as typed
// (surrounding spaces aside) in v, and no search ran, and returns its error.
func refusedName(t *testing.T, err error, src *fakeSource, v search.OpenVocabulary, given string) *search.UnknownNameError {
	t.Helper()
	names := refusedNames(t, err, src)
	if len(names) != 1 {
		t.Fatalf("%d unknown names, want 1: %v", len(names), err)
	}
	un := names[0]
	if un.Vocabulary != v || un.Name != strings.TrimSpace(given) {
		t.Errorf("unknown name = %s %q, want %s %q", un.Vocabulary, un.Name, v, given)
	}
	return un
}

// ranked is the order of contract 2 for a typed name and a list, worked out
// from the matcher's own functions, with no written-out form: the names that
// fit once a final s is dropped, the closest names by letters, then the names
// that share a word, each once.
func ranked(given string, list []string) []string {
	var out []string
	add := func(names ...string) {
		for _, n := range names {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	if m, ok, fits := match.MatchDroppingS(given, list); ok {
		add(m)
	} else {
		add(fits...)
	}
	_, _, closest := match.Match(given, list)
	add(closest...)
	add(match.SharingWords(given, list)...)
	return out
}

func TestANameIsReadAsTyped(t *testing.T) {
	// In each list resolveNames reads, a name with an s too many or too few
	// is unknown, and no search is made for it.
	for _, tc := range []struct {
		name  string
		vocab search.OpenVocabulary
		list  []string
		given []string
	}{
		{"commodity", search.VocabCommodity, append(slices.Clone(commodityNames), "Void Opal"),
			[]string{"Void Opals", "Low Temperature Diamond", "agronomic treatments"}},
		{"ship", search.VocabShip, shipNames, []string{"Pythons", "anacondas"}},
		{"module", search.VocabModule, moduleNames, []string{"Fuel Scoops", "frame shift drives"}},
		{"material", search.VocabMaterial, materialNames, []string{"Irons", "arsenics"}},
		{"ring_hotspot", search.VocabRingHotspot, hotspotNames,
			[]string{"Void Opal", "low temperature diamond", "Painites"}},
		{"body_subtype", search.VocabBodySubtype, subtypeNames, []string{"Water worlds", "earth-like worlds"}},
		{"volcanism", search.VocabVolcanism, volcanismNames, []string{"Water Geyser", "major water geyser"}},
		{"atmosphere", search.VocabAtmosphere, atmosphereNames, []string{"No atmospheres", "Thick Ammonias"}},
		{"faction_state", search.VocabFactionState, factionStateNames, []string{"Elections", "civil wars"}},
		{"power", search.VocabPower, powerNames, []string{"Felicia Winter", "Aisling Duvals"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, given := range tc.given {
				if _, ok, _ := match.MatchDroppingS(given, tc.list); !ok {
					t.Fatalf("%q fits no one name once an s is dropped; the case tests nothing", given)
				}
				_, src, err := resolvedName(t, tc.vocab, tc.list, given)
				refusedName(t, err, src, tc.vocab, given)
			}
		})
	}

	t.Run("loosely", func(t *testing.T) {
		// A name that differs in case, spaces or punctuation alone is found.
		for _, tc := range []struct {
			vocab       search.OpenVocabulary
			list        []string
			given, want string
		}{
			{search.VocabShip, shipNames, "python mk ii", "Python MkII"},
			{search.VocabModule, append(slices.Clone(moduleNames), "Multi-Cannon"), "multicannon", "Multi-Cannon"},
			{search.VocabModule, moduleNames, "FRAME-SHIFT drive", "Frame Shift Drive"},
			{search.VocabCommodity, commodityNames, " low temperature diamonds ", "Low Temperature Diamonds"},
		} {
			got, _, err := resolvedName(t, tc.vocab, tc.list, tc.given)
			if err != nil || got != tc.want {
				t.Errorf("%q searched for %q, %v; want %q", tc.given, got, err, tc.want)
			}
		}
	})

	t.Run("star_class_letter", func(t *testing.T) {
		// In a star's subtype the S of a class such as MS or CS is a letter,
		// not a plural. Neither "M-type Star", which Spansh does not list, nor
		// "CS Star" finds the carbon star a final s would read it as.
		list := []string{
			"C Star", "CJ Star", "CN Star", "M (Red dwarf) Star", "MS-type Star",
			"S-type Star", "Wolf-Rayet C Star", "Water world",
		}
		for given, fit := range map[string]string{"M-type Star": "MS-type Star", "CS Star": "C Star"} {
			if m, ok, _ := match.MatchDroppingS(given, list); !ok || m != fit {
				t.Fatalf("%q does not fit %q once an s is dropped; the case tests nothing", given, fit)
			}
			_, src, err := resolvedName(t, search.VocabBodySubtype, list, given)
			refusedName(t, err, src, search.VocabBodySubtype, given)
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
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			want := []string{"Smiths Port", "Frame Shift Drive Port"}
			if un.Vocabulary != search.VocabStation || un.Name != given || !slices.Equal(un.Suggestions, want) {
				t.Errorf("error = %+v, want station %q with suggestions %q", *un, given, want)
			}
			if slices.Contains(src.calls, "Stations") {
				t.Errorf("the search ran with a station the lookup does not offer: calls %q", src.calls)
			}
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

func TestTheClosestNamesOfARefusal(t *testing.T) {
	// suggestions returns the closest names of given, refused in v.
	suggestions := func(t *testing.T, v search.OpenVocabulary, list []string, given string) []string {
		t.Helper()
		_, src, err := resolvedName(t, v, list, given)
		return refusedName(t, err, src, v, given).Suggestions
	}
	starClasses := []string{"F (White) Star", "M (Red dwarf) Star", "MS-type Star", "S-type Star", "T Tauri Star"}

	t.Run("a_final_s_first", func(t *testing.T) {
		// The name a final s would have read the typed name as comes first,
		// though it may not be what the typed name means.
		for _, tc := range []struct {
			vocab        search.OpenVocabulary
			list         []string
			given, first string
		}{
			{search.VocabCommodity, append(slices.Clone(commodityNames), "Void Opal"), "Void Opals", "Void Opal"},
			{search.VocabBodySubtype, starClasses, "M-type Star", "MS-type Star"},
			{search.VocabPower, powerNames, "Felicia Winter", "Felicia Winters"},
		} {
			got := suggestions(t, tc.vocab, tc.list, tc.given)
			if len(got) == 0 || got[0] != tc.first {
				t.Errorf("%q: suggestions %q, want %q first", tc.given, got, tc.first)
			}
		}
	})

	t.Run("two_names_fit", func(t *testing.T) {
		// Spansh lists the cabin under two spellings, and a typed name that
		// fits both once its s is dropped has both first, in the list's order.
		given := "Mk II Business Class Passenger Cabins"
		got := suggestions(t, search.VocabModule, spanshModuleNames, given)
		want := []string{"MkII Business Class Passenger Cabin", "Mk II Business Class Passenger Cabin"}
		if len(got) < 2 || !slices.Equal(got[:2], want) {
			t.Errorf("suggestions %q, want %q first", got, want)
		}
	})

	t.Run("by_letters_first", func(t *testing.T) {
		// A misspelt name has its closest name by letters first, before the
		// names that share more words with it.
		if got := suggestions(t, search.VocabShip, shipNames, "Pythn Mk II"); !slices.Equal(got, []string{"Python MkII", "Anaconda Mk II"}) {
			t.Errorf("Pythn Mk II: suggestions %q, want Python MkII, then Anaconda Mk II", got)
		}
		if got := suggestions(t, search.VocabFactionState, factionStateNames, "Civil Wr"); len(got) == 0 || got[0] != "Civil War" {
			t.Errorf("Civil Wr: suggestions %q, want Civil War first", got)
		}
	})

	t.Run("shared_words_follow", func(t *testing.T) {
		// The names that share a word follow the names close by letters,
		// which keep their order and their place at the front.
		list := []string{"Cobalt", "Coral Sap", "Ngadandari Fire Opals", "Gold", "Void Opal"}
		_, _, closest := match.Match("opals", list)
		if !slices.Contains(closest, "Cobalt") || slices.Contains(closest, "Void Opal") {
			t.Fatalf("closest names by letters %q; the case tests nothing", closest)
		}
		got := suggestions(t, search.VocabCommodity, list, "opals")
		if len(got) < len(closest) || !slices.Equal(got[:len(closest)], closest) {
			t.Errorf("suggestions %q, want the closest names by letters %q first", got, closest)
		}
		if !slices.Contains(got, "Void Opal") {
			t.Errorf("suggestions %q lack Void Opal, which shares a word", got)
		}
		if want := ranked("opals", list); !slices.Equal(got, want[:min(len(want), search.MaxSuggestions)]) {
			t.Errorf("suggestions %q, want %q", got, want)
		}
	})

	t.Run("shared_words_alone", func(t *testing.T) {
		// A name close to nothing by letters is offered the names that share
		// a word with it, those that share more first.
		given := "SCO drive"
		if _, _, closest := match.Match(given, spanshModuleNames); len(closest) > 0 {
			t.Fatalf("closest names by letters %q; the case tests nothing", closest)
		}
		got := suggestions(t, search.VocabModule, spanshModuleNames, given)
		want := []string{
			"Frame Shift Drive (SCO)", "Mk II Supercharge Optimised Frame Shift Drive (SCO)",
			"Frame Shift Drive", "Frame Shift Drive Interdictor",
		}
		if !slices.Equal(got, want) {
			t.Errorf("suggestions %q, want %q", got, want)
		}
	})

	t.Run("none_close", func(t *testing.T) {
		if got := suggestions(t, search.VocabCommodity, commodityNames, "Qwxzzy"); got != nil {
			t.Errorf("suggestions %q, want none", got)
		}
	})

	t.Run("at_most_five", func(t *testing.T) {
		list := []string{
			"Drive A", "Drive B", "Drive C", "Drive D", "Drive E", "Drive F", "Drive G", "Gold",
		}
		got := suggestions(t, search.VocabModule, list, "drives")
		if len(got) != search.MaxSuggestions {
			t.Errorf("%d suggestions %q, want %d", len(got), got, search.MaxSuggestions)
		}
		if want := ranked("drives", list); len(want) <= search.MaxSuggestions || !slices.Equal(got, want[:search.MaxSuggestions]) {
			t.Errorf("suggestions %q, want the first %d of %q", got, search.MaxSuggestions, want)
		}
	})
}

// numbered returns n names, each one word that no typed name of these tests
// shares or is close to by letters.
func numbered(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("Qx%03dv", i)
	}
	return out
}

func TestARefusalHoldsTheWholeList(t *testing.T) {
	t.Run("every_name_once", func(t *testing.T) {
		// A spelling the list repeats is given once, in the list's order.
		list := append(slices.Clone(powerNames), "Aisling Duval", "A. Lavigny-Duval")
		_, src, err := resolvedName(t, search.VocabPower, list, "Duval")
		un := refusedName(t, err, src, search.VocabPower, "Duval")
		if !slices.Equal(un.Listed, powerNames) {
			t.Errorf("listed %q, want %q", un.Listed, powerNames)
		}
		if un.ListSize != len(powerNames) {
			t.Errorf("list size %d, want %d", un.ListSize, len(powerNames))
		}
	})

	t.Run("exactly_200_names", func(t *testing.T) {
		list := numbered(search.MaxNamesListed)
		_, src, err := resolvedName(t, search.VocabCommodity, list, "Tritum")
		un := refusedName(t, err, src, search.VocabCommodity, "Tritum")
		if !slices.Equal(un.Listed, list) {
			t.Errorf("listed %d names, want the %d of the list", len(un.Listed), len(list))
		}
	})

	t.Run("the_count_of_the_list", func(t *testing.T) {
		for _, tc := range []struct {
			vocab search.OpenVocabulary
			list  []string
			given string
		}{
			{search.VocabShip, shipNames, "Pythn"},
			{search.VocabModule, spanshModuleNames, "FSD"},
			{search.VocabFactionState, factionStateNames, "Civil Wr"},
			{search.VocabCommodity, numbered(search.MaxNamesListed), "Tritum"},
		} {
			_, src, err := resolvedName(t, tc.vocab, tc.list, tc.given)
			un := refusedName(t, err, src, tc.vocab, tc.given)
			if un.ListSize != len(tc.list) || len(un.Listed) != len(tc.list) {
				t.Errorf("%s: list size %d, %d listed; want %d", tc.vocab, un.ListSize, len(un.Listed), len(tc.list))
			}
			if len(un.Suggestions) > search.MaxSuggestions {
				t.Errorf("%s: %d suggestions, more than %d", tc.vocab, len(un.Suggestions), search.MaxSuggestions)
			}
		}
	})

	t.Run("a_station_has_none", func(t *testing.T) {
		// A station has no list: its error stands alone, with no list and a
		// count of 0.
		src := &fakeSource{systems: []search.System{sol}, stationNames: []string{"Jameson Memorial"},
			names: map[search.OpenVocabulary][]string{search.VocabCommodity: commodityNames}}
		_, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{
			ReferenceSystem: "Sol", StationName: "Jameson Memorail",
			Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideBuy},
		})
		var all *search.UnknownNamesError
		if errors.As(err, &all) {
			t.Errorf("error = %v, want a station's name not gathered with the names of the lists", err)
		}
		var un *search.UnknownNameError
		if !errors.As(err, &un) {
			t.Fatalf("error = %v, want *UnknownNameError", err)
		}
		if un.Vocabulary != search.VocabStation || un.Listed != nil || un.ListSize != 0 {
			t.Errorf("error = %+v, want a station with no list and a count of 0", *un)
		}
	})
}

func TestALongListIsHeldBack(t *testing.T) {
	// long is a list of more than MaxNamesListed names, as Spansh's
	// commodity list is. "Opal Void" stands before "Void Opal" on purpose.
	long := append(numbered(search.MaxNamesListed+100),
		"Cobalt", "Coral Sap", "Ngadandari Fire Opals", "Opal Void", "Void Opal", "Tritium", "Gold")
	refuse := func(t *testing.T, list []string, given string) *search.UnknownNameError {
		t.Helper()
		_, src, err := resolvedName(t, search.VocabCommodity, list, given)
		un := refusedName(t, err, src, search.VocabCommodity, given)
		if un.ListSize != len(list) {
			t.Errorf("%q: list size %d, want %d", given, un.ListSize, len(list))
		}
		return un
	}
	heldBack := func(t *testing.T, list []string, given string, want []string) {
		t.Helper()
		un := refuse(t, list, given)
		if !slices.Equal(un.Suggestions, want) || un.Listed != nil {
			t.Errorf("%q: suggestions %q and %d listed; want %q and the list held back", given, un.Suggestions, len(un.Listed), want)
		}
	}
	givenWhole := func(t *testing.T, list []string, given string) *search.UnknownNameError {
		t.Helper()
		un := refuse(t, list, given)
		if !slices.Equal(un.Listed, list) {
			t.Errorf("%q: %d listed, want the whole list of %d", given, len(un.Listed), len(list))
		}
		if len(un.Suggestions) > search.MaxSuggestions {
			t.Errorf("%q: %d suggestions, more than %d", given, len(un.Suggestions), search.MaxSuggestions)
		}
		return un
	}

	t.Run("a_shared_word", func(t *testing.T) {
		heldBack(t, long, "opals", []string{"Opal Void", "Void Opal", "Ngadandari Fire Opals"})
	})
	t.Run("a_final_s", func(t *testing.T) {
		// The name that fits once an s is dropped comes first, before one
		// that shares as many words and stands earlier in the list.
		heldBack(t, long, "Void Opals", []string{"Void Opal", "Opal Void", "Ngadandari Fire Opals"})
		// A name that fits only so, sharing no word, is offered alone.
		heldBack(t, long, "VoidOpals", []string{"Void Opal"})
	})
	t.Run("exactly_25", func(t *testing.T) {
		var tissues []string
		for i := range search.MaxWordMatches {
			tissues = append(tissues, fmt.Sprintf("Tissue Q%02d", i))
		}
		heldBack(t, append(slices.Clone(long), tissues...), "tissue", tissues)
	})
	t.Run("none_shares", func(t *testing.T) {
		un := givenWhole(t, long, "LTD")
		if un.Suggestions != nil {
			t.Errorf("suggestions %q, want none", un.Suggestions)
		}
	})
	t.Run("only_close_by_letters", func(t *testing.T) {
		// A name only close by letters is not among the names of a held-back
		// list.
		_, _, closest := match.Match("opals", long)
		if !slices.Contains(closest, "Cobalt") {
			t.Fatalf("closest names by letters %q; the case tests nothing", closest)
		}
		un := refuse(t, long, "opals")
		if slices.Contains(un.Suggestions, "Cobalt") {
			t.Errorf("suggestions %q hold a name only close by letters", un.Suggestions)
		}
		// When nothing fits or shares a word, the list is given whole, and
		// the name close by letters is the first closest name.
		un = givenWhole(t, long, "Tritum")
		if len(un.Suggestions) == 0 || un.Suggestions[0] != "Tritium" {
			t.Errorf("suggestions %q, want Tritium first", un.Suggestions)
		}
	})
	t.Run("26_share", func(t *testing.T) {
		var tissues []string
		for i := range search.MaxWordMatches + 1 {
			tissues = append(tissues, fmt.Sprintf("Tissue Q%02d", i))
		}
		list := append(slices.Clone(long), tissues...)
		un := givenWhole(t, list, "tissue")
		if want := ranked("tissue", list); len(want) <= search.MaxSuggestions || !slices.Equal(un.Suggestions, want[:search.MaxSuggestions]) {
			t.Errorf("suggestions %q, want the first %d of %q", un.Suggestions, search.MaxSuggestions, want)
		}
	})
	t.Run("the_count_of_the_list", func(t *testing.T) {
		for _, given := range []string{"opals", "LTD"} {
			if un := refuse(t, long, given); un.ListSize != len(long) {
				t.Errorf("%q: list size %d, want %d", given, un.ListSize, len(long))
			}
		}
	})
}

// failingNames is a fakeSource whose list for vocab fails with err.
type failingNames struct {
	*fakeSource
	vocab search.OpenVocabulary
	err   error
}

func (f *failingNames) Names(ctx context.Context, v search.OpenVocabulary) ([]string, error) {
	names, err := f.fakeSource.Names(ctx, v)
	if v == f.vocab {
		return nil, f.err
	}
	return names, err
}

func TestEveryUnknownNameOfACall(t *testing.T) {
	bodySource := func() *fakeSource {
		return &fakeSource{systems: []search.System{sol}, names: map[search.OpenVocabulary][]string{
			search.VocabMaterial:    materialNames,
			search.VocabRingHotspot: hotspotNames,
			search.VocabBodySubtype: subtypeNames,
			search.VocabVolcanism:   volcanismNames,
			search.VocabAtmosphere:  atmosphereNames,
		}}
	}
	type typed struct {
		vocab search.OpenVocabulary
		name  string
	}
	wantNames := func(t *testing.T, names []*search.UnknownNameError, want []typed) {
		t.Helper()
		var got []typed
		for _, n := range names {
			got = append(got, typed{n.Vocabulary, n.Name})
		}
		if !slices.Equal(got, want) {
			t.Errorf("unknown names %v, want %v", got, want)
		}
	}
	// everyList is a body query that names an unknown name of each of the
	// five lists, with known names among them.
	everyList := search.BodyQuery{
		ReferenceSystem: "Sol",
		Materials:       []search.MaterialFilter{{Name: "Irn"}, {Name: "Iron"}},
		Hotspots:        []search.HotspotFilter{{Mineral: "Panite"}},
		Subtypes:        []string{"Watr world", "Icy body", "Rocky bdy"},
		Volcanism:       []string{"Rocky Magmas"},
		Atmospheres:     []string{"Amonia"},
	}
	everyListNames := []typed{
		{search.VocabMaterial, "Irn"}, {search.VocabRingHotspot, "Panite"},
		{search.VocabBodySubtype, "Watr world"}, {search.VocabBodySubtype, "Rocky bdy"},
		{search.VocabVolcanism, "Rocky Magmas"}, {search.VocabAtmosphere, "Amonia"},
	}

	t.Run("one_list", func(t *testing.T) {
		src := bodySource()
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(),
			search.BodyQuery{ReferenceSystem: "Sol", Subtypes: []string{"Watr world", "Icy bdy"}})
		wantNames(t, refusedNames(t, err, src),
			[]typed{{search.VocabBodySubtype, "Watr world"}, {search.VocabBodySubtype, "Icy bdy"}})
	})
	t.Run("two_lists", func(t *testing.T) {
		src := bodySource()
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(),
			search.BodyQuery{ReferenceSystem: "Sol", Subtypes: []string{"Watr world"}, Atmospheres: []string{"Amonia"}})
		wantNames(t, refusedNames(t, err, src),
			[]typed{{search.VocabBodySubtype, "Watr world"}, {search.VocabAtmosphere, "Amonia"}})

		// The ship and module lists of a station search, and the two lists of
		// a system search.
		ss := shipModuleSource(search.StationPage{})
		_, err = search.NewService(ss, fixedNow).Stations(context.Background(), search.StationQuery{
			ReferenceSystem: "Sol",
			Ships:           []string{"Python", "Pythn"},
			Modules:         []search.ModuleFilter{{Name: "Fuel Scop"}},
		})
		wantNames(t, refusedNames(t, err, ss), []typed{{search.VocabShip, "Pythn"}, {search.VocabModule, "Fuel Scop"}})
		sy := systemSource(search.SystemPage{})
		_, err = search.NewService(sy, fixedNow).Systems(context.Background(), search.SystemQuery{
			ReferenceSystem: "Sol", FactionStates: []string{"Civil Wr"}, ControllingPowers: []string{"Duval"},
		})
		wantNames(t, refusedNames(t, err, sy),
			[]typed{{search.VocabFactionState, "Civil Wr"}, {search.VocabPower, "Duval"}})
	})
	t.Run("typed_twice", func(t *testing.T) {
		// One unknown name in two module filters is refused once.
		src := shipModuleSource(search.StationPage{})
		_, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{
			ReferenceSystem: "Sol",
			Modules:         []search.ModuleFilter{module("Fuel Scop", 5, "A"), module("Fuel Scop", 4, "A"), module("Life Support", 5, "A")},
		})
		wantNames(t, refusedNames(t, err, src), []typed{{search.VocabModule, "Fuel Scop"}})
	})
	t.Run("in_order", func(t *testing.T) {
		// The lists in the order the service resolves them, the names of a
		// list in the order typed, each with its own list.
		src := bodySource()
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(), everyList)
		names := refusedNames(t, err, src)
		wantNames(t, names, everyListNames)
		for _, n := range names {
			if n.ListSize == 0 || n.Listed == nil {
				t.Errorf("%s %q: list size %d, %d listed; want its whole list", n.Vocabulary, n.Name, n.ListSize, len(n.Listed))
			}
		}
	})
	t.Run("no_search", func(t *testing.T) {
		src := bodySource()
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), everyList)
		refusedNames(t, err, src)
		if !reflect.DeepEqual(p, search.BodyPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
		if len(src.bodyQueries) != 0 {
			t.Errorf("the source was asked %d searches, want none", len(src.bodyQueries))
		}
	})
	t.Run("a_later_list_fails", func(t *testing.T) {
		// The names gathered before a list the source cannot give are
		// refused, as a call that stopped at its first unknown name was; a
		// failure before any unknown name passes through.
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
		q := search.BodyQuery{ReferenceSystem: "Sol", Subtypes: []string{"Watr world"}, Atmospheres: []string{"Amonia"}}
		src := &failingNames{fakeSource: bodySource(), vocab: search.VocabAtmosphere, err: cause}
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(), q)
		wantNames(t, refusedNames(t, err, src.fakeSource), []typed{{search.VocabBodySubtype, "Watr world"}})

		src = &failingNames{fakeSource: bodySource(), vocab: search.VocabBodySubtype, err: cause}
		if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), q); !errors.Is(err, cause) {
			t.Errorf("error = %v, want the source's", err)
		}
	})
	t.Run("each_list_fetched_once", func(t *testing.T) {
		src := bodySource()
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(), everyList)
		refusedNames(t, err, src)
		want := []search.OpenVocabulary{
			search.VocabMaterial, search.VocabRingHotspot, search.VocabBodySubtype, search.VocabVolcanism, search.VocabAtmosphere,
		}
		if !slices.Equal(src.vocabs, want) {
			t.Errorf("vocabularies fetched = %q, want each list once: %q", src.vocabs, want)
		}
	})
}

func TestAbbreviationsInAModuleName(t *testing.T) {
	// refuse refuses given as a module's name, through a Service given the
	// writer, and returns the closest names and the writer.
	refuse := func(t *testing.T, given string) ([]string, *abbreviationWriter) {
		t.Helper()
		w := &abbreviationWriter{}
		_, src, err := resolvedName(t, search.VocabModule, spanshModuleNames, given, search.WithModuleAbbreviations(w.write))
		return refusedName(t, err, src, search.VocabModule, given).Suggestions, w
	}
	// wantFirst holds that each typed name is refused with the name its
	// written-out form finds first, the function called once, to rank.
	wantFirst := func(t *testing.T, cases map[string]string) {
		t.Helper()
		for given, first := range cases {
			got, w := refuse(t, given)
			if len(got) == 0 || got[0] != first {
				t.Errorf("%q: suggestions %q, want %q first", given, got, first)
			}
			if len(got) > search.MaxSuggestions {
				t.Errorf("%q: %d suggestions, more than %d", given, len(got), search.MaxSuggestions)
			}
			if w.calls != 1 {
				t.Errorf("%q: written out %d times, want once", given, w.calls)
			}
		}
	}

	t.Run("alone", func(t *testing.T) {
		wantFirst(t, map[string]string{"FSD": "Frame Shift Drive", "fsd": "Frame Shift Drive", " Fsd ": "Frame Shift Drive"})
	})
	t.Run("with_a_final_s", func(t *testing.T) {
		wantFirst(t, map[string]string{"FSDs": "Frame Shift Drive", "fsds": "Frame Shift Drive"})
	})
	t.Run("inside_a_name", func(t *testing.T) {
		wantFirst(t, map[string]string{
			"FSD (SCO)": "Frame Shift Drive (SCO)", "fsd sco": "Frame Shift Drive (SCO)",
			"Mk II Supercharge Optimised FSD (SCO)": "Mk II Supercharge Optimised Frame Shift Drive (SCO)",
		})
	})
	t.Run("interdictor", func(t *testing.T) {
		wantFirst(t, map[string]string{
			"FSD Interdictor": "Frame Shift Drive Interdictor", "fsd interdictors": "Frame Shift Drive Interdictor",
		})
	})
	t.Run("a_name_as_typed_wins", func(t *testing.T) {
		// A name the list holds as typed is found as typed, and never
		// written out.
		for given, want := range map[string]string{
			"Guardian FSD Booster": "Guardian FSD Booster", "rocket propelled fsd disruptor": "Rocket Propelled FSD Disruptor",
		} {
			w := &abbreviationWriter{}
			got, _, err := resolvedName(t, search.VocabModule, spanshModuleNames, given, search.WithModuleAbbreviations(w.write))
			if err != nil || got != want {
				t.Errorf("%q searched for %q, %v; want %q", given, got, err, want)
			}
			if w.calls != 0 {
				t.Errorf("%q: written out %d times, want never", given, w.calls)
			}
		}
		// One with an s too many is refused, with the name it fits first.
		got, _ := refuse(t, "Guardian FSD Boosters")
		if len(got) == 0 || got[0] != "Guardian FSD Booster" {
			t.Errorf("Guardian FSD Boosters: suggestions %q, want Guardian FSD Booster first", got)
		}
	})
	t.Run("only_modules", func(t *testing.T) {
		// No other vocabulary's names are written out, though the list
		// holds the written-out name.
		for _, v := range []search.OpenVocabulary{search.VocabShip, search.VocabCommodity} {
			w := &abbreviationWriter{}
			list := []string{"Frame Shift Drive", "Python"}
			_, src, err := resolvedName(t, v, list, "FSD", search.WithModuleAbbreviations(w.write))
			un := refusedName(t, err, src, v, "FSD")
			if slices.Contains(un.Suggestions, "Frame Shift Drive") {
				t.Errorf("%s: suggestions %q hold the written-out name", v, un.Suggestions)
			}
			if w.calls != 0 {
				t.Errorf("%s: written out %d times, want never", v, w.calls)
			}
		}
	})
	t.Run("no_function_given", func(t *testing.T) {
		// With no function, FSD gets nothing from the abbreviation: its
		// closest names are the two that hold the letters.
		want := []string{"Guardian FSD Booster", "Rocket Propelled FSD Disruptor"}
		for _, opts := range [][]search.Option{nil, {search.WithModuleAbbreviations(nil)}} {
			_, src, err := resolvedName(t, search.VocabModule, spanshModuleNames, "FSD", opts...)
			if got := refusedName(t, err, src, search.VocabModule, "FSD").Suggestions; !slices.Equal(got, want) {
				t.Errorf("suggestions %q, want %q", got, want)
			}
		}
	})
}
