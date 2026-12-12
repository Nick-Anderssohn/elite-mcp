package engineering

import (
	"math"
	"slices"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

const (
	// MaxSynthesisRows is the most rows Synthesis returns. The rest are
	// counted in SynthesisResult.RowsLeftOut. 75 holds the 65 recipes of the
	// synthesis table and the nine recipes it is known to lack. Lower it if
	// the largest answer does not fit the budget; never drop a field
	// instead.
	MaxSynthesisRows = 75

	// MaxSynthesisKinds is the most kinds of synthesis one call may name.
	// Nothing in this package enforces it: Synthesis is given resolved
	// recipes and never sees a kind's name. It is the limit of the tool's
	// kinds argument, which statetools writes into that argument's schema,
	// and it is kept here, beside the limit on the rows, so that the two
	// limits of a synthesis answer are in one place.
	MaxSynthesisKinds = 10
)

// SynthesisRequest is what Synthesis works on.
type SynthesisRequest struct {
	// Recipes are the recipes to judge, in the order to show them.
	Recipes []gamedata.SynthesisRecipe
	// Holdings is what the player holds, by material symbol in any of the
	// journal's forms; nil means the holdings are not known. A count below 0
	// counts as 0, and two keys of one symbol are added together.
	Holdings map[string]int
	// CanMakeOnly keeps only the recipes that can be made at least once.
	// With the holdings not known, no recipe is kept.
	CanMakeOnly bool
}

// SynthesisIngredient is one ingredient of a recipe, set against what the
// player holds.
type SynthesisIngredient struct {
	// Material is the materials table's row; for a material in no table,
	// only Symbol is set, in normal form.
	Material gamedata.Material
	// InTable is false for a material the materials table does not know.
	InTable bool
	// Needed is how many one making spends, as the recipe gives it.
	Needed int
	// Held is how many the player holds, never below 0; 0 when the holdings
	// are not known.
	Held int
	// Missing is what one making needs beyond Held, never below 0; 0 when
	// the holdings are not known.
	Missing int
}

// SynthesisRow is one recipe, with how many times it can be made.
type SynthesisRow struct {
	// Recipe is the recipe as given, sharing no slice with it.
	Recipe gamedata.SynthesisRecipe
	// Ingredients are the recipe's ingredients, in its order.
	Ingredients []SynthesisIngredient
	// Times is how many times the recipe can be made from everything the
	// player holds, the recipe counted alone: for each ingredient, Held
	// divided by Needed, rounded down, and the smallest of those. It is 0
	// for a recipe with no ingredient or with an ingredient whose count is
	// below 1, and 0 when the holdings are not known.
	Times int
}

// SynthesisResult is what Synthesis works out.
type SynthesisResult struct {
	// Rows are at most MaxSynthesisRows of the recipes kept, in the order
	// given. RowsLeftOut counts the recipes kept past the limit.
	Rows        []SynthesisRow
	RowsLeftOut int
	// HoldingsKnown is false when Synthesis was given no holdings: Held,
	// Missing and Times are then 0 throughout, and with CanMakeOnly no row
	// is kept.
	HoldingsKnown bool
}

// Synthesis sets each recipe of req against what the player holds: for each
// ingredient, how many one making needs, how many are held and how many are
// missing; and for the recipe, how many times it can be made. A recipe can be
// made as many times as its scarcest ingredient allows. Each recipe is
// counted alone, from everything held, so recipes that share a material
// cannot all be made that many times.
//
// With CanMakeOnly, only the recipes whose Times is 1 or more are kept. At
// most MaxSynthesisRows of the recipes kept are returned, the first in the
// order given, and the number left out with them.
//
// Synthesis changes none of its arguments, shares no slice with them, and
// gives the same result for the same arguments.
func Synthesis(req SynthesisRequest) SynthesisResult {
	known := req.Holdings != nil
	held := symbolCounts(req.Holdings)
	res := SynthesisResult{HoldingsKnown: known}
	for _, recipe := range req.Recipes {
		row := synthesisRow(recipe, held, known)
		if req.CanMakeOnly && row.Times < 1 {
			continue
		}
		if len(res.Rows) == MaxSynthesisRows {
			res.RowsLeftOut++
			continue
		}
		res.Rows = append(res.Rows, row)
	}
	return res
}

// synthesisRow works out one recipe's row from held, counts by symbol in
// normal form, each 0 or more. With known false, it gives the ingredients
// with Needed alone.
func synthesisRow(recipe gamedata.SynthesisRecipe, held map[string]int, known bool) SynthesisRow {
	recipe.Ingredients = slices.Clone(recipe.Ingredients)
	row := SynthesisRow{Recipe: recipe, Ingredients: make([]SynthesisIngredient, len(recipe.Ingredients))}
	// makeable is false once an ingredient cannot divide what is held: a
	// recipe with no ingredient, or one with a count below 1, is made 0
	// times, and nothing is divided by zero.
	makeable := len(recipe.Ingredients) > 0
	times := math.MaxInt
	for i, ing := range recipe.Ingredients {
		symbol := gamedata.Normalize(ing.Material)
		m, inTable := gamedata.MaterialBySymbol(symbol)
		if !inTable {
			m = gamedata.Material{Symbol: symbol}
		}
		in := SynthesisIngredient{Material: m, InTable: inTable, Needed: ing.Count}
		if known {
			in.Held = held[symbol]
			in.Missing = max(in.Needed-in.Held, 0)
		}
		row.Ingredients[i] = in
		if in.Needed < 1 {
			makeable = false
			continue
		}
		times = min(times, in.Held/in.Needed)
	}
	if known && makeable {
		row.Times = times
	}
	return row
}
