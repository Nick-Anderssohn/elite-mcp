package livecheck

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The recipe replay: every engineering roll in the journals, against the
// recipe the blueprints and experimental effects tables give it. It reads
// every journal file in order and looks at each roll alone: what one roll
// spent is the game's recipe, whoever the commander and whatever was held,
// so no state is needed.
//
// What it compares is fixed by the engineering cycle's plan and may not
// change to get a pass: the whole list of materials a roll spent, each with
// its count, against the whole recipe. For a roll of a blueprint, the recipe
// of its blueprint at the roll's grade; for a roll that applies an
// experimental effect, the effect's recipe. A material on one side and not
// the other is a mismatch; nothing is left out. A roll of a grade, or of an
// effect, that the table has no agreed recipe for is set aside, and nothing
// else is.
//
// What a roll spent is the roll's own Ingredients, which the decoder takes
// from the same line as the MaterialsChanged that spends them: a roll and
// its spend are paired by the line, never by time.

// recipesReplayCount is what the recipe replay found, in counts.
type recipesReplayCount struct {
	Cases    int // rolls whose recipe the table holds
	Matched  int // cases whose spend agreed with the recipe, every material
	SetAside int // rolls of a grade or an effect with no agreed recipe

	// Every roll, by what it rolled: cases and rolls set aside together.
	BlueprintRolls int
	EffectRolls    int

	// The cases that disagreed, and how.
	NotInTable    int // rolls whose blueprint, grade or effect the table does not find
	WrongMaterial int // materials spent and not in the recipe, or in the recipe and not spent
	WrongCount    int // materials in both, with other counts
}

// String is the one line the replay logs. It holds counts only.
func (c recipesReplayCount) String() string {
	return fmt.Sprintf("replay recipes: cases=%d matched=%d set_aside=%d blueprint_rolls=%d effect_rolls=%d",
		c.Cases, c.Matched, c.SetAside, c.BlueprintRolls, c.EffectRolls)
}

// mismatches names what disagreed, with counts only.
func (c recipesReplayCount) mismatches() string {
	return fmt.Sprintf("not_in_table=%d wrong_material=%d wrong_count=%d",
		c.NotInTable, c.WrongMaterial, c.WrongCount)
}

// replayRecipesFolder reads the journal folder dir whole and replays it.
func replayRecipesFolder(ctx context.Context, dir string) (recipesReplayCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return recipesReplayCount{}, err
	}
	return replayRecipes(batches), nil
}

// replayRecipes judges every roll of batches, oldest first.
func replayRecipes(batches []commander.Batch) recipesReplayCount {
	var c recipesReplayCount
	for _, b := range batches {
		for _, e := range b.Events {
			if roll, ok := e.(commander.ModuleEngineered); ok {
				c.judge(roll)
			}
		}
	}
	return c
}

// judge counts one roll.
func (c *recipesReplayCount) judge(roll commander.ModuleEngineered) {
	recipe, found, agreed := c.recipeOf(roll)
	switch {
	case !found:
		c.Cases++
		c.NotInTable++
		return
	case !agreed:
		c.SetAside++
		return
	}
	c.Cases++
	if c.compare(spentBy(roll), recipe) {
		c.Matched++
	}
}

// recipeOf counts the roll by what it rolled and returns the table's recipe
// for it, by material symbol in normal form. found is false when the table
// does not find its blueprint, its grade or its effect; agreed is false when
// it finds them and holds no agreed recipe.
func (c *recipesReplayCount) recipeOf(roll commander.ModuleEngineered) (recipe map[string]int, found, agreed bool) {
	e := roll.Engineering
	if apply := roll.ApplyExperimentalEffect; apply.Given && apply.Value != "" {
		c.EffectRolls++
		effect, ok := gamedata.EffectBySymbol(apply.Value)
		if !ok {
			return nil, false, false
		}
		if len(effect.Ingredients) == 0 {
			return nil, true, false
		}
		return byMaterial(effect.Ingredients), true, true
	}
	c.BlueprintRolls++
	b, ok := gamedata.BlueprintByJournal(e.BlueprintID.Value, e.BlueprintName.Value)
	if !ok || !e.Level.Given || e.Level.Value < gamedata.MinBlueprintGrade || e.Level.Value > b.TopGrade {
		return nil, false, false
	}
	grade, ok := b.Recipe(e.Level.Value)
	if !ok {
		return nil, true, false
	}
	return byMaterial(grade.Ingredients), true, true
}

// byMaterial returns a recipe's counts by material symbol.
func byMaterial(ingredients []gamedata.Ingredient) map[string]int {
	out := map[string]int{}
	for _, in := range ingredients {
		out[gamedata.Normalize(in.Material)] += in.Count
	}
	return out
}

// spentBy returns what a roll spent, by material symbol in normal form.
func spentBy(roll commander.ModuleEngineered) map[string]int {
	return amountsBySymbol(roll.Ingredients)
}

// amountsBySymbol returns amounts by material symbol in normal form, the
// counts of one symbol added up.
func amountsBySymbol(amounts []commander.MaterialAmount) map[string]int {
	out := map[string]int{}
	for _, m := range amounts {
		out[gamedata.Normalize(m.Name)] += m.Count
	}
	return out
}

// compare counts the materials on which a spend and a recipe disagree, and
// says whether they agree on every one.
func (c *recipesReplayCount) compare(spent, recipe map[string]int) bool {
	symbols := slices.Collect(maps.Keys(spent))
	for sym := range recipe {
		if _, ok := spent[sym]; !ok {
			symbols = append(symbols, sym)
		}
	}
	slices.Sort(symbols)
	same := true
	for _, sym := range symbols {
		s, inSpent := spent[sym]
		r, inRecipe := recipe[sym]
		switch {
		case inSpent != inRecipe:
			c.WrongMaterial++
		case s != r:
			c.WrongCount++
		default:
			continue
		}
		same = false
	}
	return same
}

// TestReplayRecipes runs the recipe replay over the real journal folder. It
// passes when every case matches and there is at least one. It logs one line
// of counts, and on a mismatch the counts of what disagreed.
func TestReplayRecipes(t *testing.T) {
	dir := journalFolder(t)
	c, err := replayRecipesFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no roll had a recipe in the table, so the recipes were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d rolls spent other than the table's recipe; what disagreed: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
}
