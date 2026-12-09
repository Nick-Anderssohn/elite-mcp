package statetools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// This file finds the modules a typed word means. ship_loadout uses it for
// the modules it shows in full, engineering_plan for the modules it plans
// engineering for, and stored_modules for the stored modules it lists: one
// helper, so that a word means the same modules in every tool.

// fittedFinding is how one word was read: what it named, and the modules it
// found.
type fittedFinding struct {
	// by says what the word was taken as.
	by fittedBy
	// found are the indexes of the modules found, in the loadout's order.
	found []int
}

// fittedBy is what a word was taken to name.
type fittedBy int

// The three things a word can be taken as. The slot is tried first; a kind's
// own name is taken as a kind before a module's name is tried, and the kinds
// a word names otherwise after it, as findModules reads it.
const (
	bySlot fittedBy = iota + 1
	byName
	byKind
)

// noSuchModuleError is a word that names no slot, no module and no kind of
// module. Suggestions are the closest names of modules and of kinds.
type noSuchModuleError struct {
	word        string
	suggestions []string
}

func (e *noSuchModuleError) Error() string {
	return fmt.Sprintf("no slot, module or kind of module is named %q", e.word)
}

// notFittedError is a word that names a module or a kind of module that is
// not fitted to the ship.
type notFittedError struct {
	word string
}

func (e *notFittedError) Error() string {
	return fmt.Sprintf("no module fitted is %q", e.word)
}

// findFitted finds the modules of fitted that word means. It tries, in this
// order, and stops at the first that finds any:
//
//   - the slot of that name, compared in the normal form, which must be
//     equal;
//   - the modules the word names in the module table, as findModules reads
//     it: a kind's own name as the kind, then a module's name, then the
//     kinds the word names otherwise.
//
// A module whose code no table holds is found only by its slot. A word that
// names nothing is a *noSuchModuleError with the closest names; a word that
// names a module or a group of which none is fitted is a *notFittedError.
func findFitted(fitted []commander.Fitted, word string) (fittedFinding, error) {
	slot := gamedata.Normalize(word)
	if found := indexesWhere(fitted, func(f commander.Fitted) bool { return gamedata.Normalize(f.Slot) == slot }); len(found) > 0 {
		return fittedFinding{by: bySlot, found: found}, nil
	}
	f := findModules(word, len(fitted), func(i int) (gamedata.Module, bool) { return fitted[i].Module, fitted[i].InTable })
	switch {
	case len(f.found) > 0:
		return fittedFinding{by: f.by, found: f.found}, nil
	case f.named:
		return fittedFinding{}, &notFittedError{word: word}
	}
	return fittedFinding{}, &noSuchModuleError{word: word, suggestions: f.suggestions}
}

// moduleFinding is how findModules read a word: what it named, and the
// modules it found.
type moduleFinding struct {
	// by is byName or byKind when a module was found.
	by fittedBy
	// found are the indexes of the modules found, in their order.
	found []int
	// named is true when the word names a module or a kind of module in the
	// tables, whether any of the modules has it or not.
	named bool
	// suggestions are the closest names of modules and of kinds, when the
	// word names neither.
	suggestions []string
}

// findModules finds, among n modules, those a word names in the module
// table. module(i) is what the tables say of the module i, and false when no
// table holds its code; such a module is never found. It reads the word in
// this order, and stops at the first reading that fits the word:
//
//   - a kind's own name (gamedata.ModuleGroupNamed): every module of that
//     kind, whatever the table names its model, so that "frame shift drive"
//     finds a plain drive and one with supercruise overcharge alike, and
//     "pulse laser" the Disruptor too. What the word finds of a module never
//     depends on which other modules are there. Every module whose name is a
//     kind's own name is of that kind, so reading the word as the kind never
//     hides the module of that name;
//   - a module's name, as gamedata's loose lookup finds it (FindModule): the
//     modules of that name, so that a model's full name, such as "Bi-Weave
//     Shield Generator", finds that model alone;
//   - the kinds the word names by an abbreviation or by its words, as
//     gamedata.FindModuleGroups reads it: the modules of every such kind, so
//     that "FSD" finds every frame shift drive and "limpet controller", which
//     no kind is named, every limpet controller of whatever kind.
//
// A word that one of them reads, of which none of the modules is, is named
// and finds none; a word none of them reads has the closest names.
//
// It is the one reading of a word as a module: the fitted modules of
// ship_loadout and engineering_plan, and the stored modules, are found by
// it, so that a word means the same modules in every tool.
func findModules(word string, n int, module func(i int) (gamedata.Module, bool)) moduleFinding {
	where := func(keep func(gamedata.Module) bool) []int {
		var out []int
		for i := range n {
			if m, ok := module(i); ok && keep(m) {
				out = append(out, i)
			}
		}
		return out
	}
	if kind, ok := gamedata.ModuleGroupNamed(word); ok {
		if found := where(func(m gamedata.Module) bool { return m.Group == kind }); len(found) > 0 {
			return moduleFinding{by: byKind, found: found, named: true}
		}
		return moduleFinding{named: true}
	}
	name, nameOK, nameSuggestions := gamedata.FindModule(word)
	if nameOK {
		if found := where(func(m gamedata.Module) bool { return m.Name == name }); len(found) > 0 {
			return moduleFinding{by: byName, found: found, named: true}
		}
	}
	groups, groupSuggestions := gamedata.FindModuleGroups(word)
	if len(groups) > 0 {
		if found := where(func(m gamedata.Module) bool { return slices.Contains(groups, m.Group) }); len(found) > 0 {
			return moduleFinding{by: byKind, found: found, named: true}
		}
	}
	if nameOK || len(groups) > 0 {
		return moduleFinding{named: true}
	}
	var suggestions []string
	for _, s := range slices.Concat(nameSuggestions, groupSuggestions) {
		if !slices.ContainsFunc(suggestions, func(t string) bool { return strings.EqualFold(s, t) }) {
			suggestions = append(suggestions, s)
		}
	}
	return moduleFinding{suggestions: suggestions}
}

// severalKindsError is a word that names more than one kind of module where
// one kind is needed: offers of engineers and module_kind of an
// engineering_plan entry. Kinds are the English names of every kind it
// names, in the groups' order.
type severalKindsError struct {
	Word  string
	Kinds []string
}

func (e *severalKindsError) Error() string {
	return fmt.Sprintf("%q names the kinds of module %s", e.Word, strings.Join(e.Kinds, ", "))
}

// oneKind finds the one kind of module a word names, for an argument that
// needs one kind, through the reading findModules uses. A word that names
// several kinds is a *severalKindsError; one that names none gives ok false
// and the closest names.
func oneKind(word string) (g gamedata.ModuleGroup, ok bool, suggestions []string, err error) {
	groups, suggestions := gamedata.FindModuleGroups(word)
	switch len(groups) {
	case 0:
		return "", false, suggestions, nil
	case 1:
		return groups[0], true, nil, nil
	}
	kinds := make([]string, len(groups))
	for i, g := range groups {
		kinds[i] = g.Name()
	}
	return "", false, nil, &severalKindsError{Word: word, Kinds: kinds}
}

// findAllFitted finds the modules of fitted that any of words means, each
// once, in the loadout's order. The first word that finds nothing is its
// error.
func findAllFitted(fitted []commander.Fitted, words []string) ([]int, error) {
	var all []int
	for _, w := range words {
		f, err := findFitted(fitted, w)
		if err != nil {
			return nil, err
		}
		for _, i := range f.found {
			if !slices.Contains(all, i) {
				all = append(all, i)
			}
		}
	}
	slices.Sort(all)
	return all, nil
}

// indexesWhere returns the indexes of the modules of fitted that keep holds
// for.
func indexesWhere(fitted []commander.Fitted, keep func(commander.Fitted) bool) []int {
	var out []int
	for i, f := range fitted {
		if keep(f) {
			out = append(out, i)
		}
	}
	return out
}
