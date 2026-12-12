package engineering

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// madeUpRecipe builds a synthesis recipe by hand from pairs of a symbol and a
// count, in the order given.
func madeUpRecipe(kind, grade string, pairs ...any) gamedata.SynthesisRecipe {
	r := gamedata.SynthesisRecipe{Kind: kind, KindName: kind, Grade: grade}
	for i := 0; i+1 < len(pairs); i += 2 {
		r.Ingredients = append(r.Ingredients, gamedata.Ingredient{Material: pairs[i].(string), Count: pairs[i+1].(int)})
	}
	return r
}

// timesOf returns the times of each row, in order.
func timesOf(res SynthesisResult) []int {
	var out []int
	for _, row := range res.Rows {
		out = append(out, row.Times)
	}
	return out
}

// recipeKeys returns the kind and grade of each row, in order.
func recipeKeys(res SynthesisResult) []string {
	var out []string
	for _, row := range res.Rows {
		out = append(out, row.Recipe.Kind+"/"+row.Recipe.Grade)
	}
	return out
}

func TestSynthesis(t *testing.T) {
	t.Run("the_scarcest_ingredient", func(t *testing.T) {
		r := madeUpRecipe("madeup", "basic", "carbon", 1, "vanadium", 2, "germanium", 3)
		res := Synthesis(SynthesisRequest{
			Recipes:  []gamedata.SynthesisRecipe{r},
			Holdings: map[string]int{"carbon": 100, "vanadium": 30, "germanium": 21},
		})
		if got := timesOf(res); !slices.Equal(got, []int{7}) {
			t.Fatalf("times = %v, want [7]: germanium, 21 of 3, is the scarcest", got)
		}
		if !res.HoldingsKnown {
			t.Error("HoldingsKnown is false with holdings given")
		}
		want := []SynthesisIngredient{
			{Material: tableMaterial(t, "carbon"), InTable: true, Needed: 1, Held: 100},
			{Material: tableMaterial(t, "vanadium"), InTable: true, Needed: 2, Held: 30},
			{Material: tableMaterial(t, "germanium"), InTable: true, Needed: 3, Held: 21},
		}
		if got := res.Rows[0].Ingredients; !reflect.DeepEqual(got, want) {
			t.Errorf("ingredients = %+v, want %+v", got, want)
		}
	})

	t.Run("rounds_down", func(t *testing.T) {
		for _, c := range []struct{ held, needed, want int }{
			{47, 10, 4},
			{300, 1, 300},
			{9, 10, 0},
			{19, 2, 9},
		} {
			t.Run(fmt.Sprintf("%d_of_%d", c.held, c.needed), func(t *testing.T) {
				res := Synthesis(SynthesisRequest{
					Recipes:  []gamedata.SynthesisRecipe{madeUpRecipe("madeup", "basic", "iron", c.needed)},
					Holdings: map[string]int{"iron": c.held},
				})
				if got := timesOf(res); !slices.Equal(got, []int{c.want}) {
					t.Errorf("times = %v, want [%d]", got, c.want)
				}
			})
		}
	})

	t.Run("exactly_enough_is_once", func(t *testing.T) {
		r := madeUpRecipe("madeup", "standard", "carbon", 2, "nickel", 5)
		res := Synthesis(SynthesisRequest{
			Recipes:  []gamedata.SynthesisRecipe{r},
			Holdings: map[string]int{"carbon": 2, "nickel": 5},
		})
		if got := timesOf(res); !slices.Equal(got, []int{1}) {
			t.Fatalf("times = %v, want [1]", got)
		}
		for _, in := range res.Rows[0].Ingredients {
			if in.Missing != 0 {
				t.Errorf("%s: missing = %d with exactly enough held, want 0", in.Material.Symbol, in.Missing)
			}
		}
	})

	t.Run("nothing_held_is_zero", func(t *testing.T) {
		r := madeUpRecipe("madeup", "basic", "carbon", 1, "vanadium", 1)
		for name, holdings := range map[string]map[string]int{
			"empty":             {},
			"other_materials":   {"iron": 50},
			"held_as_zero":      {"carbon": 0, "vanadium": 0},
			"below_zero_counts": {"carbon": -3, "vanadium": 4},
		} {
			t.Run(name, func(t *testing.T) {
				res := Synthesis(SynthesisRequest{Recipes: []gamedata.SynthesisRecipe{r}, Holdings: holdings})
				if !res.HoldingsKnown {
					t.Error("HoldingsKnown is false with holdings given")
				}
				if got := timesOf(res); !slices.Equal(got, []int{0}) {
					t.Errorf("times = %v, want [0]", got)
				}
			})
		}
	})

	t.Run("missing_for_one_making", func(t *testing.T) {
		r := madeUpRecipe("madeup", "premium", "carbon", 5, "vanadium", 5, "germanium", 5, "polonium", 1)
		res := Synthesis(SynthesisRequest{
			Recipes:  []gamedata.SynthesisRecipe{r},
			Holdings: map[string]int{"carbon": 3, "vanadium": 7, "germanium": -4},
		})
		row := res.Rows[0]
		var held, missing []int
		for _, in := range row.Ingredients {
			held = append(held, in.Held)
			missing = append(missing, in.Missing)
		}
		if want := []int{3, 7, 0, 0}; !slices.Equal(held, want) {
			t.Errorf("held = %v, want %v: a count below 0 counts as 0, and one not held is 0", held, want)
		}
		if want := []int{2, 0, 5, 1}; !slices.Equal(missing, want) {
			t.Errorf("missing = %v, want %v: what one making needs beyond what is held, never below 0", missing, want)
		}
		if row.Times != 0 {
			t.Errorf("times = %d, want 0", row.Times)
		}
	})

	t.Run("each_recipe_alone", func(t *testing.T) {
		a := madeUpRecipe("madeupa", "basic", "carbon", 2, "iron", 1)
		b := madeUpRecipe("madeupb", "basic", "carbon", 2, "nickel", 1)
		res := Synthesis(SynthesisRequest{
			Recipes:  []gamedata.SynthesisRecipe{a, b},
			Holdings: map[string]int{"carbon": 4, "iron": 10, "nickel": 10},
		})
		if got := timesOf(res); !slices.Equal(got, []int{2, 2}) {
			t.Errorf("times = %v, want [2 2]: each recipe counts from everything held, the carbon of one not taken from the other", got)
		}
		for _, row := range res.Rows {
			if got := row.Ingredients[0].Held; got != 4 {
				t.Errorf("%s: carbon held = %d, want 4", row.Recipe.Kind, got)
			}
		}
	})

	t.Run("symbols_in_any_form", func(t *testing.T) {
		r := madeUpRecipe("madeup", "basic", "carbon", 1, "vanadium", 1, "Germanium", 1)
		res := Synthesis(SynthesisRequest{
			Recipes: []gamedata.SynthesisRecipe{r},
			Holdings: map[string]int{
				"$Carbon_name;": 5,
				"carbon":        3,
				"Vanadium":      9,
				"$germanium;":   12,
			},
		})
		if got := timesOf(res); !slices.Equal(got, []int{8}) {
			t.Errorf("times = %v, want [8]: two keys of carbon add up to 8", got)
		}
		var held []int
		for _, in := range res.Rows[0].Ingredients {
			held = append(held, in.Held)
			if !in.InTable || in.Material.Symbol != gamedata.Normalize(in.Material.Symbol) {
				t.Errorf("ingredient %+v: want the materials table's row", in.Material)
			}
		}
		if want := []int{8, 9, 12}; !slices.Equal(held, want) {
			t.Errorf("held = %v, want %v", held, want)
		}
	})

	t.Run("holdings_not_known", func(t *testing.T) {
		recipes := gamedata.AllSynthesisRecipes()
		res := Synthesis(SynthesisRequest{Recipes: recipes})
		if res.HoldingsKnown {
			t.Error("HoldingsKnown is true with nil holdings")
		}
		if len(res.Rows) != min(len(recipes), MaxSynthesisRows) {
			t.Fatalf("got %d rows, want one for each of the %d recipes", len(res.Rows), len(recipes))
		}
		for i, row := range res.Rows {
			if row.Times != 0 {
				t.Errorf("%s/%s: times = %d, want 0 with the holdings not known", row.Recipe.Kind, row.Recipe.Grade, row.Times)
			}
			if len(row.Ingredients) != len(recipes[i].Ingredients) {
				t.Errorf("%s/%s: %d ingredients, want %d", row.Recipe.Kind, row.Recipe.Grade, len(row.Ingredients), len(recipes[i].Ingredients))
			}
			for j, in := range row.Ingredients {
				if in.Needed != recipes[i].Ingredients[j].Count {
					t.Errorf("%s/%s: needed = %d, want %d", row.Recipe.Kind, row.Recipe.Grade, in.Needed, recipes[i].Ingredients[j].Count)
				}
				if in.Held != 0 || in.Missing != 0 {
					t.Errorf("%s/%s: held %d, missing %d with the holdings not known, want 0 and 0", row.Recipe.Kind, row.Recipe.Grade, in.Held, in.Missing)
				}
			}
		}
	})

	t.Run("only_what_can_be_made", func(t *testing.T) {
		recipes := []gamedata.SynthesisRecipe{
			madeUpRecipe("first", "basic", "carbon", 1),
			madeUpRecipe("second", "basic", "polonium", 1),
			madeUpRecipe("third", "basic", "iron", 3),
			madeUpRecipe("fourth", "basic", "iron", 5),
		}
		holdings := map[string]int{"carbon": 1, "iron": 4}
		res := Synthesis(SynthesisRequest{Recipes: recipes, Holdings: holdings, CanMakeOnly: true})
		if got, want := recipeKeys(res), []string{"first/basic", "third/basic"}; !slices.Equal(got, want) {
			t.Errorf("kept %v, want %v: the recipes made at least once, in order", got, want)
		}
		if res.RowsLeftOut != 0 {
			t.Errorf("RowsLeftOut = %d, want 0: a recipe filtered out is not left out by the limit", res.RowsLeftOut)
		}
		all := Synthesis(SynthesisRequest{Recipes: recipes, Holdings: holdings})
		if got := timesOf(all); !slices.Equal(got, []int{1, 0, 1, 0}) {
			t.Errorf("without CanMakeOnly, times = %v, want [1 0 1 0]", got)
		}
		t.Run("holdings_not_known", func(t *testing.T) {
			res := Synthesis(SynthesisRequest{Recipes: recipes, CanMakeOnly: true})
			if len(res.Rows) != 0 || res.RowsLeftOut != 0 {
				t.Errorf("got %d rows and %d left out, want none: with the holdings not known no recipe can be said to be made", len(res.Rows), res.RowsLeftOut)
			}
			if res.HoldingsKnown {
				t.Error("HoldingsKnown is true with nil holdings")
			}
		})
	})

	t.Run("the_order_given", func(t *testing.T) {
		recipes := gamedata.AllSynthesisRecipes()
		slices.Reverse(recipes)
		res := Synthesis(SynthesisRequest{Recipes: recipes, Holdings: map[string]int{}})
		var want []string
		for _, r := range recipes[:min(len(recipes), MaxSynthesisRows)] {
			want = append(want, r.Kind+"/"+r.Grade)
		}
		if got := recipeKeys(res); !slices.Equal(got, want) {
			t.Errorf("rows in the order %v, want the order given, %v", got, want)
		}
		for i, row := range res.Rows {
			if !reflect.DeepEqual(row.Recipe, recipes[i]) {
				t.Errorf("row %d: recipe = %+v, want the recipe given, %+v", i, row.Recipe, recipes[i])
			}
		}
	})

	t.Run("more_rows_than_the_limit", func(t *testing.T) {
		const extra = 7
		var recipes []gamedata.SynthesisRecipe
		for i := range MaxSynthesisRows + extra {
			recipes = append(recipes, madeUpRecipe(fmt.Sprintf("madeup%03d", i), "basic", "carbon", 1))
		}
		res := Synthesis(SynthesisRequest{Recipes: recipes, Holdings: map[string]int{"carbon": 1}})
		if len(res.Rows) != MaxSynthesisRows || res.RowsLeftOut != extra {
			t.Fatalf("got %d rows and %d left out, want %d and %d", len(res.Rows), res.RowsLeftOut, MaxSynthesisRows, extra)
		}
		for i, row := range res.Rows {
			if row.Recipe.Kind != recipes[i].Kind {
				t.Fatalf("row %d is %s, want the first %d in the order given", i, row.Recipe.Kind, MaxSynthesisRows)
			}
		}
		t.Run("counted_after_the_filter", func(t *testing.T) {
			// Five recipes that cannot be made are dropped by the filter
			// first; of the rest, two are past the limit.
			mixed := slices.Clone(recipes)
			for i := range 5 {
				mixed[i*10] = madeUpRecipe(fmt.Sprintf("cannot%d", i), "basic", "polonium", 1)
			}
			res := Synthesis(SynthesisRequest{Recipes: mixed, Holdings: map[string]int{"carbon": 1}, CanMakeOnly: true})
			if len(res.Rows) != MaxSynthesisRows || res.RowsLeftOut != extra-5 {
				t.Errorf("got %d rows and %d left out, want %d and %d", len(res.Rows), res.RowsLeftOut, MaxSynthesisRows, extra-5)
			}
		})
		t.Run("not_known", func(t *testing.T) {
			res := Synthesis(SynthesisRequest{Recipes: recipes})
			if len(res.Rows) != MaxSynthesisRows || res.RowsLeftOut != extra {
				t.Errorf("got %d rows and %d left out, want %d and %d", len(res.Rows), res.RowsLeftOut, MaxSynthesisRows, extra)
			}
		})
		if MaxSynthesisKinds != 10 {
			t.Errorf("MaxSynthesisKinds = %d, want 10", MaxSynthesisKinds)
		}
		if n := len(gamedata.AllSynthesisRecipes()); n > MaxSynthesisRows {
			t.Errorf("the table holds %d recipes, more than MaxSynthesisRows, %d", n, MaxSynthesisRows)
		}
	})

	t.Run("no_division_by_zero", func(t *testing.T) {
		recipes := []gamedata.SynthesisRecipe{
			{Kind: "no_ingredient", KindName: "No Ingredient", Grade: "basic"},
			madeUpRecipe("count_zero", "basic", "carbon", 0),
			madeUpRecipe("count_below_zero", "basic", "carbon", -2),
			madeUpRecipe("one_good_one_zero", "basic", "iron", 1, "carbon", 0),
		}
		holdings := map[string]int{"carbon": 50, "iron": 50}
		res := Synthesis(SynthesisRequest{Recipes: recipes, Holdings: holdings})
		if got := timesOf(res); !slices.Equal(got, []int{0, 0, 0, 0}) {
			t.Errorf("times = %v, want [0 0 0 0]", got)
		}
		if got := len(res.Rows[0].Ingredients); got != 0 {
			t.Errorf("a recipe with no ingredient has %d ingredients, want 0", got)
		}
		for _, row := range res.Rows[1:] {
			for _, in := range row.Ingredients {
				if in.Missing < 0 {
					t.Errorf("%s: missing = %d, want 0 or more", row.Recipe.Kind, in.Missing)
				}
			}
		}
		if only := Synthesis(SynthesisRequest{Recipes: recipes, Holdings: holdings, CanMakeOnly: true}); len(only.Rows) != 0 {
			t.Errorf("with CanMakeOnly, kept %v, want none", recipeKeys(only))
		}
	})

	t.Run("arguments_are_not_changed", func(t *testing.T) {
		recipes := []gamedata.SynthesisRecipe{
			madeUpRecipe("madeupa", "basic", "carbon", 2, "iron", 1),
			madeUpRecipe("madeupb", "premium", "polonium", 1),
		}
		holdings := map[string]int{"$Carbon_name;": 3, "carbon": 2, "iron": -1}
		req := SynthesisRequest{Recipes: recipes, Holdings: holdings, CanMakeOnly: false}
		wantRecipes := []gamedata.SynthesisRecipe{
			madeUpRecipe("madeupa", "basic", "carbon", 2, "iron", 1),
			madeUpRecipe("madeupb", "premium", "polonium", 1),
		}
		wantHoldings := maps.Clone(holdings)

		first := Synthesis(req)
		second := Synthesis(req)
		if !reflect.DeepEqual(first, second) {
			t.Errorf("two calls with the same arguments differ:\n%+v\n%+v", first, second)
		}
		if !reflect.DeepEqual(recipes, wantRecipes) {
			t.Errorf("recipes changed to %+v", recipes)
		}
		if !maps.Equal(holdings, wantHoldings) {
			t.Errorf("holdings changed to %v", holdings)
		}

		// The result shares no slice with the recipes given.
		first.Rows[0].Recipe.Ingredients[0].Count = 99
		if recipes[0].Ingredients[0].Count != 2 {
			t.Error("changing a row's recipe changed the recipe given")
		}
	})
}
