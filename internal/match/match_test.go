package match_test

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// Spellings from Spansh's own lists (docs/research/verification/spansh-probes.md,
// in git at 2ee39ee).
var matchCandidates = []string{
	"Python", "Python MkII", "Anaconda Mk II", "Cobra MkIII", "Krait MkII",
	"Platinum", "Platinum Alloy", "Tritium", "Gold", "Silver",
	"Low Temperature Diamonds", "Frame Shift Drive", "Frame Shift Drive (SCO)",
	"Frame Shift Drive Interdictor",
}

func TestMatch(t *testing.T) {
	tests := []struct {
		name        string
		given       string
		candidates  []string
		match       string
		ok          bool
		suggestions []string
	}{
		{"exact", "Tritium", matchCandidates, "Tritium", true, nil},
		{"ignoring case", "tRITIUM", matchCandidates, "Tritium", true, nil},
		{"ignoring spaces", "python mk ii", matchCandidates, "Python MkII", true, nil},
		{"ignoring missing spaces", "AnacondaMkII", matchCandidates, "Anaconda Mk II", true, nil},
		{"ignoring punctuation", "frame-shift drive [sco]", matchCandidates, "Frame Shift Drive (SCO)", true, nil},
		{"ignoring surrounding spaces", "  Gold\t", matchCandidates, "Gold", true, nil},
		{"exact name beats a longer one holding it", "platinum", matchCandidates, "Platinum", true, nil},
		{"shorter name not taken for a longer one", "Python", matchCandidates, "Python", true, nil},
		{"spelling closer to given wins a tie", "Gold Ore", []string{"Gold-Ore", "gold ore"}, "gold ore", true, nil},
		{"first in list wins otherwise", "goldore", []string{"Gold-Ore", "Gold Ore"}, "Gold-Ore", true, nil},
		{"spelling as given beats one in other capitals", " Gold Ore", []string{"GOLD ORE", "gold-ore", "Gold Ore"}, "Gold Ore", true, nil},
		{"spelling in other capitals beats punctuation", "gold ore", []string{"Gold-Ore", "GOLD ORE", "Gold Ore"}, "GOLD ORE", true, nil},
		{"misspelt: closest first", "Platnum", matchCandidates, "", false, []string{"Platinum", "Platinum Alloy"}},
		{"part of a name: names holding it first", "diamonds", matchCandidates, "", false, []string{"Low Temperature Diamonds"}},
		{"part of a name: several, nearest first", "frame shift", matchCandidates, "", false,
			[]string{"Frame Shift Drive", "Frame Shift Drive (SCO)", "Frame Shift Drive Interdictor"}},
		{"nothing close", "Zzzzqqq", matchCandidates, "", false, nil},
		{"no letters or digits", " -_- ", matchCandidates, "", false, nil},
		{"empty", "", matchCandidates, "", false, nil},
		{"no candidates", "Gold", nil, "", false, nil},
		{"suggestions capped and unique", "cobra",
			[]string{"Cobra MkIII", "Cobra MkIV", "Cobra MkV", "Cobra MkIII", "Cobra MkVI", "Cobra MkVII", "Cobra MkVIII"},
			"", false, []string{"Cobra MkV", "Cobra MkIV", "Cobra MkVI", "Cobra MkIII", "Cobra MkVII"}},
		// Match never drops an "s": a typed name that differs from a
		// candidate by one is not that candidate. MatchDroppingS does.
		{"a_final_s_is_not_dropped", "Smith Port", []string{"Smiths Port"}, "", false, []string{"Smiths Port"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok, suggestions := match.Match(tc.given, tc.candidates)
			if got != tc.match || ok != tc.ok || !slices.Equal(suggestions, tc.suggestions) {
				t.Errorf("Match(%q) = %q, %t, %q; want %q, %t, %q",
					tc.given, got, ok, suggestions, tc.match, tc.ok, tc.suggestions)
			}
		})
	}
}

// key mirrors the documented rule: case, spaces and punctuation ignored.
func key(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// FuzzMatch checks that Match never panics and keeps its promises on any
// input: a match is a candidate with the same key; suggestions are distinct
// candidates, at most MaxSuggestions, and only given when nothing matched.
// AllMatches holds distinct candidates with the same key, Match's among
// them, and nothing when Match found nothing.
func FuzzMatch(f *testing.F) {
	for _, c := range matchCandidates {
		f.Add(c, c, "Platinum", "")
		f.Add(strings.ToUpper(c), "Gold", c, "x")
	}
	f.Add("", "", "", "")
	f.Add("\xff\xfe", "\xff", "a\x00b", "ÅÄÖ")
	f.Add("İstanbul", "istanbul", "ISTANBUL", "ı")
	f.Fuzz(func(t *testing.T, given, c1, c2, c3 string) {
		candidates := append([]string{c1, c2, c3}, matchCandidates...)
		got, ok, suggestions := match.Match(given, candidates)
		all := match.AllMatches(given, candidates)
		for i, a := range all {
			if !slices.Contains(candidates, a) || key(a) != key(given) || slices.Contains(all[:i], a) {
				t.Fatalf("AllMatches(%q) = %q: %q is not a distinct candidate with its key", given, all, a)
			}
		}
		if ok != (len(all) > 0) || (ok && !slices.Contains(all, got)) {
			t.Fatalf("Match(%q) = %q, %t, but AllMatches = %q", given, got, ok, all)
		}
		if ok {
			if !slices.Contains(candidates, got) {
				t.Fatalf("match %q is not a candidate", got)
			}
			if key(got) != key(given) || key(given) == "" {
				t.Fatalf("match %q does not have the key of %q", got, given)
			}
			if suggestions != nil {
				t.Fatalf("suggestions %q given with a match", suggestions)
			}
			return
		}
		if got != "" {
			t.Fatalf("no match, but match = %q", got)
		}
		if len(suggestions) > match.MaxSuggestions {
			t.Fatalf("%d suggestions, more than %d", len(suggestions), match.MaxSuggestions)
		}
		seen := map[string]bool{}
		for _, s := range suggestions {
			if !slices.Contains(candidates, s) {
				t.Fatalf("suggestion %q is not a candidate", s)
			}
			if seen[s] {
				t.Fatalf("suggestion %q repeats", s)
			}
			seen[s] = true
		}
		for _, c := range candidates {
			if key(given) != "" && key(c) == key(given) {
				t.Fatalf("candidate %q has the key of %q, but Match found none", c, given)
			}
		}
	})
}

func TestAllMatches(t *testing.T) {
	tests := []struct {
		name       string
		given      string
		candidates []string
		want       []string
	}{
		// Every spelling that matches, in the list's order; a name that
		// only holds the one typed is not among them.
		{"several_spellings", "example port",
			[]string{"Example Port", "Example Port Two", "EXAMPLE PORT", "Example-Port", "Example Base"},
			[]string{"Example Port", "EXAMPLE PORT", "Example-Port"}},
		// The spelling written exactly comes first, wherever the list has
		// it; the rest keep their order.
		{"exact_spelling_first", " Example-Port ",
			[]string{"Example Port", "EXAMPLE PORT", "Example-Port", "example port"},
			[]string{"Example-Port", "Example Port", "EXAMPLE PORT", "example port"}},
		{"repeated_spelling_once", "EXAMPLE PORT",
			[]string{"Example Port", "Example Port", "EXAMPLE PORT", "Example Port", "EXAMPLE PORT"},
			[]string{"EXAMPLE PORT", "Example Port"}},
		{"none", "Example Pirt", []string{"Example Port", "Example Base"}, nil},
		{"no_letters_or_digits", " -_- ", []string{"-", "_", " -_- "}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := slices.Clone(tc.candidates)
			got := match.AllMatches(tc.given, tc.candidates)
			if !slices.Equal(got, tc.want) {
				t.Errorf("AllMatches(%q) = %q, want %q", tc.given, got, tc.want)
			}
			if !slices.Equal(tc.candidates, before) {
				t.Errorf("the candidates changed to %q", tc.candidates)
			}
			// Match picks one of them, by its own rule, which does not
			// change: the spelling written exactly when there is one.
			one, ok, _ := match.Match(tc.given, tc.candidates)
			if ok != (len(tc.want) > 0) || (ok && !slices.Contains(got, one)) {
				t.Errorf("Match(%q) = %q, %t, not one of %q", tc.given, one, ok, got)
			}
		})
	}
}

func TestMatchDroppingS(t *testing.T) {
	candidates := []string{
		"Abnormal Compact Emissions Data", "Pulse Laser", "Military Grade Alloys",
		"Mine Launcher", "Gold", "Golds", "Frame Shift Drive",
	}
	tests := []struct {
		name       string
		given      string
		candidates []string
		match      string
		ok         bool
		fits       []string
	}{
		// The typed name has an "s" the candidate lacks.
		{"an_s_too_many", "pulse lasers", candidates, "Pulse Laser", true, nil},
		{"an_s_too_many", "Frame Shifts Drive", candidates, "Frame Shift Drive", true, nil},
		// The candidate has an "s" the typed name lacks.
		{"an_s_too_few", "Abnormal Compact Emission Data", candidates, "Abnormal Compact Emissions Data", true, nil},
		// An "s" dropped on more than one word, on either side, with case
		// and punctuation set aside as Match sets them aside.
		{"on_several_words", "MILITARY-GRADES ALLOY", candidates, "Military Grade Alloys", true, nil},
		// Two candidates fit: none is found, and both are named, each
		// once, in the list's order.
		{"two_candidates_fit", "golds", append(slices.Clone(candidates), "Golds"), "", false, []string{"Gold", "Golds"}},
		// A letter other than a final "s" differs, an "s" stands inside a
		// word, or a word is added: nothing fits.
		{"another_letter_differs", "Pulse Lasert", candidates, "", false, nil},
		{"another_letter_differs", "Mine Lsauncher", candidates, "", false, nil},
		{"another_letter_differs", "Pulse Lasers X", candidates, "", false, nil},
		{"no_letters", " -_- ", []string{"-", "_", " -_- ", "s"}, "", false, nil},
		// A name that is empty once its "s" is dropped fits nothing, not
		// even a candidate that is empty so too.
		{"only_an_s", "s", []string{"S", "ss", "s s", "Gold"}, "", false, nil},
		{"only_an_s", " S. ", []string{"S", "Gold"}, "", false, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := slices.Clone(tc.candidates)
			got, ok, fits := match.MatchDroppingS(tc.given, tc.candidates)
			if got != tc.match || ok != tc.ok || !slices.Equal(fits, tc.fits) {
				t.Errorf("MatchDroppingS(%q) = %q, %t, %q; want %q, %t, %q",
					tc.given, got, ok, fits, tc.match, tc.ok, tc.fits)
			}
			if !slices.Equal(tc.candidates, before) {
				t.Errorf("the candidates changed to %q", tc.candidates)
			}
			// Match and AllMatches do not drop an "s": where the two
			// spellings differ by one, they find nothing.
			if ok && key(got) != key(tc.given) {
				if m, found, _ := match.Match(tc.given, tc.candidates); found {
					t.Errorf("Match(%q) found %q", tc.given, m)
				}
				if all := match.AllMatches(tc.given, tc.candidates); all != nil {
					t.Errorf("AllMatches(%q) = %q, want nothing", tc.given, all)
				}
			}
		})
	}
}

// keyDroppingS mirrors the documented rule of MatchDroppingS: each word in
// lower case without a final "s", the words run together.
func keyDroppingS(s string) string {
	var b strings.Builder
	for _, w := range strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		b.WriteString(strings.TrimSuffix(key(w), "s"))
	}
	return b.String()
}

// FuzzMatchDroppingS checks that MatchDroppingS never panics and keeps its
// promises on any input: a match is the one candidate whose key, with each
// word's final "s" dropped, is the given name's, and it comes with no fits;
// with no match, fits are distinct candidates with that key, two or more,
// in the list's order, or none at all; and a given name that is empty so
// finds nothing.
func FuzzMatchDroppingS(f *testing.F) {
	for _, c := range matchCandidates {
		f.Add(c+"s", c, "Platinums", "")
		f.Add(strings.ToUpper(c), c+"S", "Gold", "x")
	}
	f.Add("", "", "", "")
	f.Add("s", "S", "ss", "s s")
	f.Add("\xff\xfes", "\xff", "a\x00bs", "ÅÄÖs")
	f.Add("İstanbuls", "istanbul", "ISTANBUL", "ı")
	f.Fuzz(func(t *testing.T, given, c1, c2, c3 string) {
		candidates := append([]string{c1, c2, c3}, matchCandidates...)
		got, ok, fits := match.MatchDroppingS(given, candidates)
		want := keyDroppingS(given)
		var all []string
		for _, c := range candidates {
			if want != "" && keyDroppingS(c) == want && !slices.Contains(all, c) {
				all = append(all, c)
			}
		}
		switch {
		case ok:
			if len(all) != 1 || got != all[0] || fits != nil {
				t.Fatalf("MatchDroppingS(%q) = %q, %q; the candidates that fit are %q", given, got, fits, all)
			}
		case got != "":
			t.Fatalf("no match, but match = %q", got)
		case len(all) == 1:
			t.Fatalf("MatchDroppingS(%q) found none; %q fits alone", given, all[0])
		case !slices.Equal(fits, all) && (len(all) > 1 || fits != nil):
			t.Fatalf("MatchDroppingS(%q) fits = %q, want %q", given, fits, all)
		}
	})
}
