package gamedata

import (
	"cmp"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// SynthesisRecipe is what the synthesis table says about one recipe.
type SynthesisRecipe struct {
	// Kind is the key of the kind of what is synthesised, in normal form,
	// made from KindName ("fsd_injection").
	Kind string
	// KindName is EDEngineer's name of the kind ("FSD Injection"). Every
	// recipe of a kind gives the same name.
	KindName string
	// Grade is one of SynthesisGrades: basic, standard or premium.
	Grade string
	// Effect is EDEngineer's text for what the recipe gives, such as "+25%
	// Jump Range", or empty where EDEngineer gives none.
	Effect string
	// Ingredients are what one synthesis spends, in the order EDEngineer
	// lists them. Never empty.
	Ingredients []Ingredient
	// Unsure is empty, or why the row is in doubt. An answer that uses a row
	// in doubt repeats the reason as a warning.
	Unsure string
}

// clone returns a copy of r with a new slice.
func (r SynthesisRecipe) clone() SynthesisRecipe {
	r.Ingredients = slices.Clone(r.Ingredients)
	return r
}

// synthesisGrades are the grades of a recipe, lowest first: EDEngineer's
// Grade 1, 2 and 3. It is the one list of them.
var synthesisGrades = []string{"basic", "standard", "premium"}

// SynthesisGrades returns the grades of a synthesis recipe, lowest first:
// basic, standard and premium. Each call returns a new slice.
func SynthesisGrades() []string {
	return slices.Clone(synthesisGrades)
}

// SynthesisListDate is when EDEngineer's synthesis list, the one source of
// the synthesis table, was last changed, as a text reads it. EDEngineer froze
// then, so the table may lack recipes the game has added since.
// docs/research/table-sources-second-round.md, section 1, read on
// 2026-12-11, gives it.
const SynthesisListDate = "March 2024"

// synthesisKindsNotInTable are the kinds of synthesis for which another
// source lists recipes and EDEngineer none, in the order of their names: the
// nine recipes of seven kinds that EliteDangerousCore's RecipesSynthesis.cs
// holds and EDEngineer lacks, as docs/research/table-sources-second-round.md,
// section 1, records them on 2026-12-11. It is the one list of them, kept in
// code beside the table, whose rows are EDEngineer's alone. A kind leaves the
// list when a source the project may copy from gives its recipes and the
// table gains them. Whether the game's update 4.5.0.0 added any other kind is
// in no source read.
var synthesisKindsNotInTable = []string{
	"Caustic Sinks",
	"Configurable Explosive Munitions",
	"Configurable Small Calibre Munitions",
	"Mining Rig",
	"Nanite Munitions",
	"Seismic Charge Munitions",
	"Sub-Surface Displacement Munitions",
}

// SynthesisKindsNotInTable returns the kinds of synthesis that another
// source lists recipes for and the synthesis table holds none of, in the
// order of their names. That the table holds no recipe of a kind does not
// mean that the game has none. Each call returns a new slice.
func SynthesisKindsNotInTable() []string {
	return slices.Clone(synthesisKindsNotInTable)
}

// The synthesis table. One row for each recipe of EDEngineer's synthesis
// list, keyed by its kind and its grade. Every column but the reason a row is
// in doubt is EDEngineer's; that reason is written by hand.
var synthesisDef = tableDef{
	name: "synthesis",
	file: "synthesis.tsv",
	key:  []string{"kind", "grade"},
	columns: []column{
		{"kind", true},
		{"grade", true},
		{"name", true},
		{"effect", false},
		// ingredients is the recipe, as "symbol:count" pairs with a space
		// between two.
		{"ingredients", true},
		{"unsure", false},
	},
}

// synthesisKindKey returns the key of a kind's name: lower case, each run of
// characters other than letters and digits one underscore, and none at
// either end. "FSD Injection" gives fsd_injection.
func synthesisKindKey(name string) string {
	return strings.Join(wordsOf(name), "_")
}

// synthesisIndex is the synthesis table, ready for lookups.
type synthesisIndex struct {
	// recipes are every row, by the kind's name without regard to case and
	// then by grade.
	recipes []SynthesisRecipe
	// kinds are the key of every kind, in the order of recipes, and names
	// their names.
	kinds []string
	names []string
}

// loadSynthesis reads the synthesis table from fsys.
func loadSynthesis(fsys fs.FS) (*synthesisIndex, error) {
	rows, err := readTable(fsys, synthesisDef)
	if err != nil {
		return nil, err
	}
	idx := &synthesisIndex{}
	seen := map[string]bool{}
	nameOf := map[string]string{}
	for _, r := range rows {
		rec := SynthesisRecipe{
			Kind:     r.fields["kind"],
			KindName: r.fields["name"],
			Grade:    r.fields["grade"],
			Effect:   r.fields["effect"],
			Unsure:   r.fields["unsure"],
		}
		if !slices.Contains(synthesisGrades, rec.Grade) {
			return nil, fmt.Errorf("table synthesis, line %d: grade %q is not one of %s", r.line, rec.Grade, strings.Join(synthesisGrades, ", "))
		}
		if rec.Kind != synthesisKindKey(rec.KindName) {
			return nil, fmt.Errorf("table synthesis, line %d: kind %q is not the key of its name %q, %q", r.line, rec.Kind, rec.KindName, synthesisKindKey(rec.KindName))
		}
		// The column is required, so readTable refuses a row with no
		// ingredient.
		if rec.Ingredients, err = parseIngredients(r.fields["ingredients"]); err != nil {
			return nil, fmt.Errorf("table synthesis, line %d: ingredients %w", r.line, err)
		}
		key := synthesisDef.keyOf(r)
		if seen[key] {
			return nil, fmt.Errorf("table synthesis, line %d: %s is given twice", r.line, key)
		}
		seen[key] = true
		if n, ok := nameOf[rec.Kind]; ok && n != rec.KindName {
			return nil, fmt.Errorf("table synthesis, line %d: kind %s has two names, %q and %q", r.line, rec.Kind, n, rec.KindName)
		}
		nameOf[rec.Kind] = rec.KindName
		idx.recipes = append(idx.recipes, rec)
	}
	slices.SortStableFunc(idx.recipes, func(a, b SynthesisRecipe) int {
		if c := cmp.Compare(strings.ToLower(a.KindName), strings.ToLower(b.KindName)); c != 0 {
			return c
		}
		return cmp.Compare(slices.Index(synthesisGrades, a.Grade), slices.Index(synthesisGrades, b.Grade))
	})
	for _, rec := range idx.recipes {
		if !slices.Contains(idx.kinds, rec.Kind) {
			idx.kinds = append(idx.kinds, rec.Kind)
			idx.names = append(idx.names, rec.KindName)
		}
	}
	return idx, nil
}

// synthesis is the synthesis table, read at its first use.
var synthesis = newLazy(func() (*synthesisIndex, error) { return loadSynthesis(dataFiles) })

// AllSynthesisRecipes returns every row of the synthesis table, by the
// kind's name without regard to case and then by grade, in the order of
// SynthesisGrades. Each call returns new slices.
func AllSynthesisRecipes() []SynthesisRecipe {
	recipes := synthesis.get().recipes
	out := make([]SynthesisRecipe, len(recipes))
	for i, r := range recipes {
		out[i] = r.clone()
	}
	return out
}

// FindSynthesisKinds finds every kind of the synthesis table a typed name
// names, as FindModuleGroups finds a kind of module but with no
// abbreviation, and returns their keys in the order of AllSynthesisRecipes.
// It tries, in this order, and stops at the first that finds any:
//
//   - the one kind whose name the name equals once case, spaces and
//     punctuation are set aside (findLoose);
//   - the one kind whose name it equals once a final "s" is also dropped
//     from each word of both (findDroppingS);
//   - every kind whose name it fits by its words, a final "s" dropped from
//     each word of both (fitsWordsDroppingS), so "SRV" names the three SRV
//     kinds and "heat sinks" names Heat Sink Launcher.
//
// A kind's own name always names that kind alone: "Explosive Munitions"
// does not name AX Explosive Munitions. When the name names none, or holds
// no letter or digit, it returns no kind and, as names, the name of every
// kind, in order.
func FindSynthesisKinds(name string) (kinds []string, names []string) {
	idx := synthesis.get()
	all := idx.names
	identity := func(s string) string { return s }
	if n, ok, _ := findLoose(name, all, identity); ok {
		return []string{idx.kinds[slices.Index(all, n)]}, nil
	}
	if n, ok, _ := findDroppingS(name, all, identity, nil); ok {
		return []string{idx.kinds[slices.Index(all, n)]}, nil
	}
	for i, n := range all {
		if fitsWordsDroppingS(name, n) {
			kinds = append(kinds, idx.kinds[i])
		}
	}
	if len(kinds) > 0 {
		return kinds, nil
	}
	return nil, slices.Clone(all)
}
