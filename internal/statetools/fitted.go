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

// The three things a word can name, in the order they are tried.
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
//   - the modules the word names in the module table, by name and then by
//     kind, as findModules reads it.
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
// table holds its code; such a module is never found. It tries, in this
// order, and stops at the first that finds any:
//
//   - the modules whose name in the module table is the one gamedata's
//     loose lookup finds for the word;
//   - the modules of the module group gamedata's loose lookup finds for the
//     word, so that "frame shift drive" finds a drive whatever the table
//     calls its model, and "pulse laser" every pulse laser.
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
	name, nameOK, nameSuggestions := gamedata.FindModule(word)
	if nameOK {
		if found := where(func(m gamedata.Module) bool { return m.Name == name }); len(found) > 0 {
			return moduleFinding{by: byName, found: found, named: true}
		}
	}
	group, groupOK, groupSuggestions := gamedata.FindModuleGroup(word)
	if groupOK {
		if found := where(func(m gamedata.Module) bool { return m.Group == group }); len(found) > 0 {
			return moduleFinding{by: byKind, found: found, named: true}
		}
	}
	if nameOK || groupOK {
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
