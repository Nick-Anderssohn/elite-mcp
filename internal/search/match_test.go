package search_test

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// Spellings from Spansh's own lists (docs/research/verification/spansh-probes.md).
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
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			match, ok, suggestions := search.Match(tc.given, tc.candidates)
			if match != tc.match || ok != tc.ok || !slices.Equal(suggestions, tc.suggestions) {
				t.Errorf("Match(%q) = %q, %t, %q; want %q, %t, %q",
					tc.given, match, ok, suggestions, tc.match, tc.ok, tc.suggestions)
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
		match, ok, suggestions := search.Match(given, candidates)
		if ok {
			if !slices.Contains(candidates, match) {
				t.Fatalf("match %q is not a candidate", match)
			}
			if key(match) != key(given) || key(given) == "" {
				t.Fatalf("match %q does not have the key of %q", match, given)
			}
			if suggestions != nil {
				t.Fatalf("suggestions %q given with a match", suggestions)
			}
			return
		}
		if match != "" {
			t.Fatalf("no match, but match = %q", match)
		}
		if len(suggestions) > search.MaxSuggestions {
			t.Fatalf("%d suggestions, more than %d", len(suggestions), search.MaxSuggestions)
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
