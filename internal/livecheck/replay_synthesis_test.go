package livecheck

import (
	"context"
	"fmt"
	"maps"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The synthesis replay: every synthesis in the journals, against the recipes
// of gamedata's synthesis table. It reads every journal file in order and
// looks at each synthesis alone: what one synthesis spent is the game's
// recipe, whoever the commander and whatever was held, so no state is
// needed.
//
// The journal cannot name a recipe of the table, which holds no journal
// names, so a spend is compared with the ingredients of every recipe: by
// material symbol in normal form, the counts of one symbol added up. Each
// line is counted in exactly one of four:
//
//   - matched: the spend equals the ingredients of at least one recipe,
//     material for material and count for count. Two recipes can have the
//     same ingredients; the line is counted once.
//   - not_in_table: no recipe has the spend's materials together, whatever
//     the counts. The table is known to be incomplete, so this never fails
//     the replay.
//   - in_doubt: one recipe or more has the spend's materials in other counts,
//     and at least one of them is a row in doubt.
//   - differing: one recipe or more has the spend's materials in other counts,
//     and none of them is in doubt. Either a count of the table is wrong or
//     the table lacks a recipe that uses the materials of one it has, and the
//     ingredients alone cannot tell which, so it fails the replay for a
//     person to look.
//
// What it compares, and that only differing fails it, is fixed by the plan
// of cycle 37 and may not change to get a pass. What a synthesis spent is
// the Synthesised's own materials, which the decoder takes from the same line
// as the MaterialsChanged that spends them.

// synthesisReplayCount is what the synthesis replay found, in counts.
type synthesisReplayCount struct {
	Lines      int // syntheses that listed materials
	Matched    int // lines whose spend equals a recipe's ingredients
	NotInTable int // lines whose materials no recipe has together
	InDoubt    int // lines whose materials a recipe in doubt has, in other counts
	Differing  int // lines whose materials only recipes not in doubt have, in other counts
}

// String is the one line the replay logs. It holds counts only.
func (c synthesisReplayCount) String() string {
	return fmt.Sprintf("replay synthesis: lines=%d matched=%d not_in_table=%d in_doubt=%d differing=%d",
		c.Lines, c.Matched, c.NotInTable, c.InDoubt, c.Differing)
}

// failed says whether the replay fails: when a line is differing, and for
// nothing else.
func (c synthesisReplayCount) failed() bool { return c.Differing > 0 }

// synthesisRecipe is a recipe of the table as the replay compares it.
type synthesisRecipe struct {
	counts map[string]int // the ingredients, by material symbol in normal form
	unsure bool           // the row is in doubt
}

// replaySynthesisFolder reads the journal folder dir whole and replays it.
func replaySynthesisFolder(ctx context.Context, dir string) (synthesisReplayCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return synthesisReplayCount{}, err
	}
	return replaySynthesis(batches), nil
}

// replaySynthesis judges every synthesis of batches, oldest first, against
// the recipes of the table.
func replaySynthesis(batches []commander.Batch) synthesisReplayCount {
	all := gamedata.AllSynthesisRecipes()
	recipes := make([]synthesisRecipe, len(all))
	for i, r := range all {
		recipes[i] = synthesisRecipe{counts: byMaterial(r.Ingredients), unsure: r.Unsure != ""}
	}
	var c synthesisReplayCount
	for _, b := range batches {
		for _, e := range b.Events {
			if s, ok := e.(commander.Synthesised); ok {
				c.judge(amountsBySymbol(s.Materials), recipes)
			}
		}
	}
	return c
}

// judge counts one synthesis's spend, by material symbol in normal form.
func (c *synthesisReplayCount) judge(spent map[string]int, recipes []synthesisRecipe) {
	c.Lines++
	sameMaterials, inDoubt := false, false
	for _, r := range recipes {
		if maps.Equal(spent, r.counts) {
			c.Matched++
			return
		}
		if sameSymbols(spent, r.counts) {
			sameMaterials = true
			inDoubt = inDoubt || r.unsure
		}
	}
	switch {
	case !sameMaterials:
		c.NotInTable++
	case inDoubt:
		c.InDoubt++
	default:
		c.Differing++
	}
}

// sameSymbols says whether two spends name the same materials, whatever
// their counts.
func sameSymbols(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for sym := range a {
		if _, ok := b[sym]; !ok {
			return false
		}
	}
	return true
}

// TestReplaySynthesis runs the synthesis replay over the real journal folder.
// It passes when no line is differing, also with no synthesis at all: a line
// whose materials no recipe of the table has together is counted, never a
// failure, since the table is known to be incomplete. It logs one line of
// counts.
func TestReplaySynthesis(t *testing.T) {
	dir := journalFolder(t)
	c, err := replaySynthesisFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.failed() {
		t.Errorf("%d of %d syntheses spent the materials of a recipe of the table in other counts, and no recipe with those materials is in doubt: "+
			"a count of the table is wrong, or the table lacks a recipe, for a person to look at", c.Differing, c.Lines)
	}
}
