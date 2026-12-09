// Package match finds a name a person typed among the names a list holds,
// ignoring case, spaces and punctuation, and suggests the closest names when
// none matches. It imports nothing of the project.
package match

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// MaxSuggestions is the most names Match offers when nothing matches.
const MaxSuggestions = 5

// Match finds given among candidates, ignoring case, spaces and punctuation.
// It returns the candidate's own spelling. When two candidates both match,
// one that equals given, surrounding spaces aside, wins; then one that
// differs from it only in case; and otherwise the first in the list. A list
// may hold one name in several capitals, as a station lookup does when
// players named their stations alike, and a name written exactly must then
// find that spelling and no other.
//
// When there is no match it returns, as suggestions, up to MaxSuggestions of
// the closest candidates, best first: those that contain given or are
// contained in it, then those within a small edit distance of it. A given
// name with no letters or digits matches nothing and gets no suggestions.
func Match(given string, candidates []string) (match string, ok bool, suggestions []string) {
	key := matchKey(given)
	if key == "" {
		return "", false, nil
	}

	want := strings.TrimSpace(given)
	fold, first := -1, -1
	for i, c := range candidates {
		if matchKey(c) != key {
			continue
		}
		trimmed := strings.TrimSpace(c)
		if trimmed == want {
			return c, true, nil
		}
		if fold < 0 && strings.EqualFold(trimmed, want) {
			fold = i
		}
		if first < 0 {
			first = i
		}
	}
	if fold >= 0 {
		return candidates[fold], true, nil
	}
	if first >= 0 {
		return candidates[first], true, nil
	}
	return "", false, closest(key, candidates)
}

// AllMatches returns every candidate that matches given by Match's rule,
// ignoring case, spaces and punctuation, each spelling once, in the
// candidate's own spelling. The spelling that equals given, surrounding
// spaces aside, comes first when there is one; the rest keep the list's
// order. A list may hold one name in several spellings, as a station lookup
// could when players named their stations alike, and a search for that name
// is then for all of them. A given name with no letters or digits matches
// nothing. It returns nil when nothing matches, and offers no suggestions:
// Match does.
func AllMatches(given string, candidates []string) []string {
	key := matchKey(given)
	if key == "" {
		return nil
	}
	want := strings.TrimSpace(given)
	var out []string
	exact := -1
	for _, c := range candidates {
		if matchKey(c) != key || slices.Contains(out, c) {
			continue
		}
		if exact < 0 && strings.TrimSpace(c) == want {
			exact = len(out)
		}
		out = append(out, c)
	}
	if exact > 0 {
		e := out[exact]
		copy(out[1:exact+1], out[:exact])
		out[0] = e
	}
	return out
}

// MatchDroppingS finds the one candidate that equals given once case,
// spaces and punctuation are set aside and a final "s" is dropped from each
// word of both. A word is a run of letters and digits, so "Pulse Lasers"
// finds "Pulse Laser" and "Military Grade Alloy" finds "Military Grade
// Alloys". A name typed with its words run together is one word, and only
// its last "s" is dropped. It returns the candidate's own spelling.
//
// When more than one spelling fits it finds none and returns, as fits,
// every spelling that does, each once, in the list's order, so that a
// caller can offer them. When none fits it returns nothing. A given name
// that is empty once its "s" is dropped, such as "s" alone, fits nothing.
//
// Match and AllMatches never drop an "s". A caller tries this only for a
// name whose plural cannot mean another thing, and never for the name of a
// place: a typed "Smith Port" must not find "Smiths Port".
func MatchDroppingS(given string, candidates []string) (match string, ok bool, fits []string) {
	key := keyDroppingS(given)
	if key == "" {
		return "", false, nil
	}
	for _, c := range candidates {
		if keyDroppingS(c) == key && !slices.Contains(fits, c) {
			fits = append(fits, c)
		}
	}
	if len(fits) == 1 {
		return fits[0], true, nil
	}
	return "", false, fits
}

// keyDroppingS is s's words in lower case, each without a final "s", run
// together.
func keyDroppingS(s string) string {
	var b strings.Builder
	for _, w := range strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		b.WriteString(strings.TrimSuffix(matchKey(w), "s"))
	}
	return b.String()
}

// SharingWords returns every candidate that shares at least one word with
// given, each spelling once. A word is a run of letters and digits, compared
// in lower case with a final "s" dropped, as MatchDroppingS reads a word, so
// "opals" shares a word with "Void Opal" and "gold ore" with "Gold". A word
// that is empty once its "s" is dropped, such as "s" alone, is no word.
//
// The candidate that shares more words comes first; then the one with fewer
// words of its own that given does not have, so "opals" gives "Void Opal"
// before "Ngadandari Fire Opals"; then the list's order. A given name with no
// word, or one that shares none, gives nothing.
//
// It finds no name: it is for ordering the names a caller offers when a typed
// name is not in its list.
func SharingWords(given string, candidates []string) []string {
	want := wordSet(given)
	if len(want) == 0 {
		return nil
	}
	type sharing struct {
		name          string
		shared, other int
	}
	var found []sharing
	seen := map[string]bool{}
	for _, c := range candidates {
		if seen[c] {
			continue
		}
		seen[c] = true
		shared, other := 0, 0
		for w := range wordSet(c) {
			if want[w] {
				shared++
			} else {
				other++
			}
		}
		if shared > 0 {
			found = append(found, sharing{name: c, shared: shared, other: other})
		}
	}
	slices.SortStableFunc(found, func(a, b sharing) int {
		return cmp.Or(cmp.Compare(b.shared, a.shared), cmp.Compare(a.other, b.other))
	})
	var out []string
	for _, f := range found {
		out = append(out, f.name)
	}
	return out
}

// wordSet is the set of s's words, each in lower case without a final "s";
// a word that is empty so is left out.
func wordSet(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if k := strings.TrimSuffix(matchKey(w), "s"); k != "" {
			set[k] = true
		}
	}
	return set
}

// matchKey is s in lower case with everything but letters and digits removed.
func matchKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// closest returns up to MaxSuggestions candidates near key, best first, each
// name once.
func closest(key string, candidates []string) []string {
	type near struct {
		name     string
		contains bool // one key holds the other
		dist     int  // edit distance between the keys
		index    int  // position in candidates, for a stable order
	}
	k := []rune(key)
	seen := map[string]bool{}
	var found []near
	for i, c := range candidates {
		if seen[c] {
			continue
		}
		seen[c] = true
		ck := matchKey(c)
		if ck == "" {
			continue
		}
		contains := strings.Contains(ck, key) || strings.Contains(key, ck)
		cr := []rune(ck)
		dist := editDistance(k, cr)
		// Near means at least half the longer key survives the edits.
		if !contains && 2*dist > max(len(k), len(cr)) {
			continue
		}
		found = append(found, near{name: c, contains: contains, dist: dist, index: i})
	}
	slices.SortFunc(found, func(a, b near) int {
		if a.contains != b.contains {
			if a.contains {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.dist, b.dist), cmp.Compare(a.index, b.index))
	})
	var out []string
	for _, n := range found[:min(len(found), MaxSuggestions)] {
		out = append(out, n.name)
	}
	return out
}

// editDistance is the Levenshtein distance between a and b, in runes.
func editDistance(a, b []rune) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
