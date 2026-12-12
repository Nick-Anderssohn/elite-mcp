// Package engineering is the engineering planner's arithmetic: how many rolls
// a grade takes at a rank with an engineer, where an entry of a plan starts,
// which engineer is assumed, and what a plan needs in all; the material
// trader's rates, with the options for a trade; and the synthesis count, how
// many times each synthesis recipe can be made from what is held. It holds
// every pure function that sets a recipe of gamedata against the holdings by
// symbol.
//
// It is handed plain values and returns plain values. It knows nothing of the
// journal, the Tracker or MCP, takes no type of commander, and does no name
// matching: the caller resolves what the model typed into gamedata's rows
// first. It imports gamedata alone.
package engineering

import (
	"math"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

const (
	// MaxGrade is the highest grade a plan's entry may target: the highest
	// grade of any blueprint.
	MaxGrade = gamedata.MaxBlueprintGrade

	// MaxRank is the highest rank a player can have with an engineer.
	MaxRank = 5

	// MaxPlanEntries is the most entries one plan may hold. Lower it if the
	// largest answer does not fit the budget; never drop a field instead.
	// It was 15 in the plan; the largest answer of 12 entries did not fit
	// the budget of 45,000 characters engineering_plan then had, and that
	// of 11 did. The budget has been raised since, and this was not raised
	// with it.
	MaxPlanEntries = 11

	// ProgressTolerance is how far below a whole step a grade's progress may
	// stand and still count as having reached it. The game writes progress
	// with six decimals, and on grades of three rolls it wrote 0.3325 to
	// 0.3333 after the first roll and 0.665 to 0.6667 after the second; no
	// roll measured was more than 0.002 from the rule. See RollsLeft.
	ProgressTolerance = 0.005

	// EarlyMoveRolls is the fewest rolls a grade takes for the game to let
	// the player move up to the next grade one roll early. A plan always
	// counts the full path; the result says when this note applies.
	EarlyMoveRolls = 4
)

// RollsForGrade returns how many rolls take a grade from nothing to finished
// at a rank with the engineer: 5 − rank + grade. Rank 5 finishes grade 1 in
// one roll and grade 5 in five.
//
// ok is false when the grade is above the rank, since the engineer does not
// offer it yet, and for a grade or rank outside 1 to MaxGrade and 1 to
// MaxRank.
func RollsForGrade(rank, grade int) (rolls int, ok bool) {
	if grade < 1 || grade > MaxGrade || rank > MaxRank || grade > rank {
		return 0, false
	}
	return MaxRank - rank + grade, true
}

// RollStep returns the rise in progress of one roll of a grade at a rank:
// 1 / RollsForGrade. ok is false where RollsForGrade's is.
func RollStep(rank, grade int) (step float64, ok bool) {
	rolls, ok := RollsForGrade(rank, grade)
	if !ok {
		return 0, false
	}
	return 1 / float64(rolls), true
}

// RollsLeft returns how many more rolls finish a grade that stands at
// progress, 0 to 1, at a rank: the least n with progress + n × step at or
// above 1 − ProgressTolerance, where step is RollStep's. A plain ceiling would
// count 0.665 on a grade of three rolls as two rolls from done; it is one.
//
// Every progress the rule can produce is at least a sixtieth from a
// boundary, so the count is exact for a module rolled since August 2024.
// Before then a roll gave a random rise: a module left part-way through a
// grade from that time, within the tolerance below a boundary, is counted one
// roll short. This is accepted.
//
// A progress below 0, or not a number, counts as 0, and one above 1 as 1. The
// count is never below 0 and never above RollsForGrade. ok is false where
// RollsForGrade's is.
func RollsLeft(rank, grade int, progress float64) (rolls int, ok bool) {
	full, ok := RollsForGrade(rank, grade)
	if !ok {
		return 0, false
	}
	p := clampProgress(progress)
	step := 1 / float64(full)
	n := 0
	for n < full && p+float64(n)*step < 1-ProgressTolerance {
		n++
	}
	return n, true
}

// clampProgress keeps a progress within 0 to 1; one that is not a number is
// 0.
func clampProgress(p float64) float64 {
	if math.IsNaN(p) || p < 0 {
		return 0
	}
	return min(p, 1)
}
