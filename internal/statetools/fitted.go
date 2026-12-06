package statetools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// This file finds the fitted modules a typed word means. ship_loadout uses
// it for the modules it shows in full, and a later tool for the modules it
// plans engineering for: one helper, so that a word means the same modules
// in every tool.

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
//   - the modules whose name in the module table is the one gamedata's
//     loose lookup finds for the word;
//   - the modules of the module group gamedata's loose lookup finds for the
//     word, so that "frame shift drive" finds the ship's drive whatever the
//     table calls its model, and "pulse laser" every pulse laser fitted.
//
// A module whose code no table holds is found only by its slot. A word that
// names nothing is a *noSuchModuleError with the closest names; a word that
// names a module or a group of which none is fitted is a *notFittedError.
func findFitted(fitted []commander.Fitted, word string) (fittedFinding, error) {
	slot := gamedata.Normalize(word)
	if found := indexesWhere(fitted, func(f commander.Fitted) bool { return gamedata.Normalize(f.Slot) == slot }); len(found) > 0 {
		return fittedFinding{by: bySlot, found: found}, nil
	}

	name, nameOK, nameSuggestions := gamedata.FindModule(word)
	if nameOK {
		if found := indexesWhere(fitted, func(f commander.Fitted) bool { return f.InTable && f.Module.Name == name }); len(found) > 0 {
			return fittedFinding{by: byName, found: found}, nil
		}
	}
	group, groupOK, groupSuggestions := gamedata.FindModuleGroup(word)
	if groupOK {
		if found := indexesWhere(fitted, func(f commander.Fitted) bool { return f.InTable && f.Module.Group == group }); len(found) > 0 {
			return fittedFinding{by: byKind, found: found}, nil
		}
	}
	if nameOK || groupOK {
		return fittedFinding{}, &notFittedError{word: word}
	}
	var suggestions []string
	for _, s := range slices.Concat(nameSuggestions, groupSuggestions) {
		if !slices.ContainsFunc(suggestions, func(t string) bool { return strings.EqualFold(s, t) }) {
			suggestions = append(suggestions, s)
		}
	}
	return fittedFinding{}, &noSuchModuleError{word: word, suggestions: suggestions}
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
