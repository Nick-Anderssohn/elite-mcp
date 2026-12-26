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

	// RankRiseRolls is how many rolls of the grade equal to the player's rank
	// with an engineer raise that rank by one, up to MaxRank. It is the
	// server's own rule, measured on real journals and not the game's: no
	// rank there took more such rolls, and some rose sooner, so a count by it
	// can be too high. A roll of a lower grade counts for nothing.
	RankRiseRolls = 3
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

// rankCount is how far the count of the rolls with one engineer has come: the
// rank reached, 1 to MaxRank, and how many rolls of the grade equal to it were
// made there, 0 to RankRiseRolls − 1.
type rankCount struct {
	rank, made int
}

// rolled returns the count after one more roll of a grade: the one place the
// rank rule is applied.
func (c rankCount) rolled(grade int) rankCount {
	if grade != c.rank || c.rank >= MaxRank {
		return c
	}
	c.made++
	if c.made >= RankRiseRolls {
		return rankCount{rank: c.rank + 1}
	}
	return c
}

// rollsRising counts the rolls that finish a grade that stands at progress, as
// RollsLeft does, with the rank rising on the way: each roll takes the step of
// the rank held just before it, and a rise keeps the progress reached. It
// returns the count of the rank after them. c's rank must be at or above the
// grade, and the grade 1 to MaxGrade. While the rank does not rise, the rolls
// are RollsLeft's.
func rollsRising(c rankCount, grade int, progress float64) (rolls int, after rankCount) {
	p := clampProgress(progress) // the progress at which c's rank was reached
	step, _ := RollStep(c.rank, grade)
	n := 0 // the rolls made since, at c's rank
	for p+float64(n)*step < 1-ProgressTolerance {
		rolls++
		n++
		next := c.rolled(grade)
		if next.rank != c.rank {
			p += float64(n) * step
			step, _ = RollStep(next.rank, grade)
			n = 0
		}
		c = next
	}
	return rolls, c
}

// clampProgress keeps a progress within 0 to 1; one that is not a number is
// 0.
func clampProgress(p float64) float64 {
	if math.IsNaN(p) || p < 0 {
		return 0
	}
	return min(p, 1)
}
