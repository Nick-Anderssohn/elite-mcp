package gamedata

import (
	"cmp"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

// Effect is what the experimental effects table says about one effect.
type Effect struct {
	// Symbol is the effect's code as the journal writes it in
	// ExperimentalEffect, in normal form ("special_fsd_heavy"). An effect's
	// symbol is its own for each kind of module: the kinetic effect of a
	// shield generator and that of a shield booster are two effects.
	Symbol string
	// Name is the English name.
	Name string
	// Groups are the module groups that take the effect, in the order of
	// ModuleGroups.
	Groups []ModuleGroup
	// Ingredients are what applying the effect spends, one roll. They are
	// empty when no recipe is agreed, which is never guessed.
	Ingredients []Ingredient
	// Unsure is empty, or why the row is in doubt. An answer that uses a row
	// in doubt repeats the reason as a warning.
	Unsure string
}

// clone returns a copy of e with new slices.
func (e Effect) clone() Effect {
	e.Groups = slices.Clone(e.Groups)
	e.Ingredients = slices.Clone(e.Ingredients)
	return e
}

// The experimental effects table. One row for each effect, keyed by its
// symbol. The English name and the recipe are EDEngineer's; the symbol, the
// module groups that take it and the reason a row is in doubt are written by
// hand.
var experimentalEffectsDef = tableDef{
	name: "experimental_effects",
	file: "experimental_effects.tsv",
	key:  []string{"symbol"},
	columns: []column{
		{"symbol", true},
		{"name", true},
		// module_groups are the groups that take the effect, with a space
		// between two.
		{"module_groups", true},
		// ingredients is the recipe, as "symbol:count" pairs with a space
		// between two, or empty when no recipe is agreed.
		{"ingredients", false},
		{"unsure", false},
	},
}

// effectIndex is the experimental effects table, ready for lookups.
type effectIndex struct {
	bySymbol map[string]Effect
	// byGroup holds, for each module group, the effects it takes, in the
	// order of their names.
	byGroup map[ModuleGroup][]Effect
}

// loadEffects reads the experimental effects table from fsys.
func loadEffects(fsys fs.FS) (*effectIndex, error) {
	rows, err := readTable(fsys, experimentalEffectsDef)
	if err != nil {
		return nil, err
	}
	idx := &effectIndex{bySymbol: map[string]Effect{}, byGroup: map[ModuleGroup][]Effect{}}
	order := map[ModuleGroup]int{}
	for i, g := range ModuleGroups() {
		order[g] = i
	}
	for _, r := range rows {
		groups, err := parseModuleGroups(r.fields["module_groups"])
		if err != nil {
			return nil, fmt.Errorf("table experimental_effects, line %d: module_groups %w", r.line, err)
		}
		ingredients, err := parseIngredients(r.fields["ingredients"])
		if err != nil {
			return nil, fmt.Errorf("table experimental_effects, line %d: ingredients %w", r.line, err)
		}
		e := Effect{
			Symbol:      r.fields["symbol"],
			Name:        r.fields["name"],
			Groups:      groups,
			Ingredients: ingredients,
			Unsure:      r.fields["unsure"],
		}
		if e.Symbol != Normalize(e.Symbol) {
			return nil, fmt.Errorf("table experimental_effects, line %d: symbol %q is not in normal form", r.line, e.Symbol)
		}
		if _, dup := idx.bySymbol[e.Symbol]; dup {
			return nil, fmt.Errorf("table experimental_effects, line %d: symbol %q is given twice", r.line, e.Symbol)
		}
		slices.SortFunc(e.Groups, func(a, b ModuleGroup) int { return cmp.Compare(order[a], order[b]) })
		idx.bySymbol[e.Symbol] = e
		for _, g := range e.Groups {
			idx.byGroup[g] = append(idx.byGroup[g], e)
		}
	}
	for _, effects := range idx.byGroup {
		slices.SortStableFunc(effects, func(a, b Effect) int { return cmp.Compare(a.Name, b.Name) })
	}
	return idx, nil
}

// experimentalEffects is the experimental effects table, read at its first
// use.
var experimentalEffects = newLazy(func() (*effectIndex, error) { return loadEffects(dataFiles) })

// EffectBySymbol says what an experimental effect is, by its symbol in any
// of the journal's forms ("special_fsd_heavy", "Special_FSD_Heavy"). It
// returns false for a symbol the table does not know. That is not an error:
// the caller keeps the effect, by the name the journal gives, with a
// warning.
func EffectBySymbol(symbol string) (Effect, bool) {
	e, ok := experimentalEffects.get().bySymbol[Normalize(strings.TrimSpace(symbol))]
	if !ok {
		return Effect{}, false
	}
	return e.clone(), true
}

// FindEffect finds an experimental effect of one module group from a name a
// person typed, as FindBlueprint finds a blueprint: its English name,
// matched loosely; its symbol; or words of its name that fit no other effect
// of the group.
//
// When none is found, or the words fit two, it returns the name of every
// effect of the group as suggestions. An effect that only another group
// takes is not found.
func FindEffect(group ModuleGroup, name string) (e Effect, ok bool, suggestions []string) {
	e, ok, suggestions = findInGroup(name, experimentalEffects.get().byGroup[group],
		func(e Effect) string { return e.Name },
		func(e Effect) []string { return []string{e.Symbol} })
	if !ok {
		return Effect{}, false, suggestions
	}
	return e.clone(), true, nil
}

// EffectsFor returns every experimental effect a module group takes, in the
// order of their names. It is empty for a group that takes none. Each call
// returns new slices.
func EffectsFor(group ModuleGroup) []Effect {
	var out []Effect
	for _, e := range experimentalEffects.get().byGroup[group] {
		out = append(out, e.clone())
	}
	return out
}

// AllEffects returns every row of the experimental effects table, in the
// order of their symbols. Each call returns new slices.
func AllEffects() []Effect {
	idx := experimentalEffects.get()
	var out []Effect
	for _, s := range slices.Sorted(maps.Keys(idx.bySymbol)) {
		out = append(out, idx.bySymbol[s].clone())
	}
	return out
}
