package match_test

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

func TestSharingWords(t *testing.T) {
	tests := []struct {
		name       string
		given      string
		candidates []string
		want       []string
	}{
		// A candidate that shares one word with the typed name is offered; one
		// close only by its letters is not.
		{"a_shared_word", "Opal",
			[]string{"Cobalt", "Void Opal", "Coral Sap", "Opal Mine"},
			[]string{"Void Opal", "Opal Mine"}},
		// A final s is dropped from a word of either side.
		{"a_final_s", "gold ores",
			[]string{"Silver", "Gold", "Sothis Crystalline Gold", "Ore Carrier", "Golden Ore"},
			[]string{"Gold", "Ore Carrier", "Golden Ore", "Sothis Crystalline Gold"}},
		{"a_final_s", "relic",
			[]string{"Ancient Relics", "Helium", "Relic Fragment"},
			[]string{"Ancient Relics", "Relic Fragment"}},
		// Case and punctuation are set aside; punctuation parts words.
		{"case_and_punctuation", "FRAME-shift",
			[]string{"Fuel Scoop", "frame_shift (sco)", "Frame Shift Drive"},
			[]string{"frame_shift (sco)", "Frame Shift Drive"}},
		// The one that shares more words comes first, wherever the list has
		// it; a name close only by letters shares nothing.
		{"more_shared_first", "Pythn Mk II",
			[]string{"Cobra Mk III", "Python MkII", "Krait Mk II", "Anaconda Mk II"},
			[]string{"Krait Mk II", "Anaconda Mk II", "Cobra Mk III"}},
		// Of two that share as many words, the one with fewer words of its
		// own comes first; then the list's order.
		{"fewer_other_words_first", "opals",
			[]string{"Ngadandari Fire Opals", "Void Opal", "Opal"},
			[]string{"Opal", "Void Opal", "Ngadandari Fire Opals"}},
		{"fewer_other_words_first", "drive",
			[]string{"Frame Shift Drive (SCO)", "Frame Shift Drive", "Drive Shaft"},
			[]string{"Drive Shaft", "Frame Shift Drive", "Frame Shift Drive (SCO)"}},
		// A spelling the list repeats is offered once, and a word repeated
		// in a name counts once.
		{"each_once", "gold gold",
			[]string{"Gold Gold Gold", "Gold", "Gold Gold Gold", "Gold"},
			[]string{"Gold Gold Gold", "Gold"}},
		// No word in the typed name: nothing.
		{"no_word", "", []string{"Gold", ""}, nil},
		{"no_word", " -_- ", []string{"Gold", "-"}, nil},
		{"no_word", "s", []string{"S", "s s", "Gold"}, nil},
		{"none_shared", "Zzzzqqq", []string{"Gold", "Zzzzqqqx"}, nil},
		{"none_shared", "Gold", nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := slices.Clone(tc.candidates)
			got := match.SharingWords(tc.given, tc.candidates)
			if !slices.Equal(got, tc.want) {
				t.Errorf("SharingWords(%q) = %q, want %q", tc.given, got, tc.want)
			}
			if !slices.Equal(tc.candidates, before) {
				t.Errorf("the candidates changed to %q", tc.candidates)
			}
		})
	}
}

// words mirrors the documented rule of SharingWords: the set of s's words,
// each in lower case without a final "s", leaving out a word empty so.
func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if k := strings.TrimSuffix(key(w), "s"); k != "" {
			out[k] = true
		}
	}
	return out
}

// FuzzSharingWords checks that SharingWords never panics and keeps its
// promises on any input: it returns every distinct candidate that shares a
// word with the given name and no other, the one sharing more words first,
// then the one with fewer words of its own, then the list's order.
func FuzzSharingWords(f *testing.F) {
	for _, c := range matchCandidates {
		f.Add(c, c+"s", "Platinum Alloys", "")
		f.Add(strings.ToUpper(c), "Gold", c, "x")
	}
	f.Add("", "", "", "")
	f.Add("s", "S", "ss", "s s")
	f.Add("\xff\xfes", "\xff", "a\x00bs", "ÅÄÖs")
	f.Add("İstanbuls", "istanbul", "ISTANBUL", "ı")
	f.Fuzz(func(t *testing.T, given, c1, c2, c3 string) {
		candidates := append([]string{c1, c2, c3}, matchCandidates...)
		got := match.SharingWords(given, candidates)
		want := words(given)
		count := func(c string) (shared, other int) {
			for w := range words(c) {
				if want[w] {
					shared++
				} else {
					other++
				}
			}
			return shared, other
		}
		var all []string
		for _, c := range candidates {
			if s, _ := count(c); s > 0 && !slices.Contains(all, c) {
				all = append(all, c)
			}
		}
		if len(got) != len(all) {
			t.Fatalf("SharingWords(%q) = %q; the candidates that share a word are %q", given, got, all)
		}
		for i, c := range got {
			if !slices.Contains(all, c) || slices.Contains(got[:i], c) {
				t.Fatalf("SharingWords(%q) = %q: %q is not a distinct candidate that shares a word", given, got, c)
			}
			if i == 0 {
				continue
			}
			ps, po := count(got[i-1])
			cs, co := count(c)
			switch {
			case ps < cs, ps == cs && po > co,
				ps == cs && po == co && slices.Index(all, got[i-1]) > slices.Index(all, c):
				t.Fatalf("SharingWords(%q) = %q: %q comes before %q", given, got, got[i-1], c)
			}
		}
	})
}
