package commander

import "strings"

// The names a query gives, and the one rule for them: a name that is empty or
// only spaces is none; names are compared by a fold, never as typed; and a
// name that matched nothing is given back once by the fold, as typed with its
// outer spaces trimmed, in the order typed.

// foldName returns a name as a query compares it: in lower case, with each
// run of white space made one space and none at either end. It sets aside case
// and white space only, so names that differ in any other character stay
// apart.
func foldName(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// typedNames are the names one query gives, with which of them have matched.
type typedNames struct {
	fold    func(string) string
	names   []typedName
	matched map[string]bool // each folded name typed, and whether match found it
}

// typedName is a name as typed, its outer spaces trimmed, and folded.
type typedName struct{ text, folded string }

// newTypedNames returns the names of a query, none matched yet, compared by
// fold. It does not change names.
func newTypedNames(names []string, fold func(string) string) *typedNames {
	t := &typedNames{fold: fold, matched: map[string]bool{}}
	for _, n := range names {
		if blank(n) {
			continue
		}
		f := fold(n)
		if _, ok := t.matched[f]; ok {
			continue
		}
		t.matched[f] = false
		t.names = append(t.names, typedName{text: strings.TrimSpace(n), folded: f})
	}
	return t
}

// any says whether the query gives a name.
func (t *typedNames) any() bool { return len(t.names) > 0 }

// match says whether a name kept matches one typed, and marks that one
// matched.
func (t *typedNames) match(name string) bool {
	f := t.fold(name)
	if _, ok := t.matched[f]; !ok {
		return false
	}
	t.matched[f] = true
	return true
}

// notMatched returns the names match has not found: nil when the query gives
// no name, and empty, never nil, when every name matched.
func (t *typedNames) notMatched() []string {
	if !t.any() {
		return nil
	}
	out := []string{}
	for _, n := range t.names {
		if !t.matched[n.folded] {
			out = append(out, n.text)
		}
	}
	return out
}
