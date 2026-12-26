package engineering

import (
	"math"
	"strconv"
	"testing"
)

func TestRollsForGrade(t *testing.T) {
	// want[rank] are the rolls of grades 1 to rank: 5 − rank + grade.
	want := map[int][]int{
		1: {5},
		2: {4, 5},
		3: {3, 4, 5},
		4: {2, 3, 4, 5},
		5: {1, 2, 3, 4, 5},
	}
	for rank := 1; rank <= MaxRank; rank++ {
		t.Run("rank_"+strconv.Itoa(rank), func(t *testing.T) {
			for i, w := range want[rank] {
				grade := i + 1
				got, ok := RollsForGrade(rank, grade)
				if !ok || got != w {
					t.Errorf("RollsForGrade(%d, %d) = %d, %t; want %d, true", rank, grade, got, ok, w)
				}
				step, ok := RollStep(rank, grade)
				if !ok || math.Abs(step*float64(w)-1) > 1e-12 {
					t.Errorf("RollStep(%d, %d) = %v, %t; want 1/%d", rank, grade, step, ok, w)
				}
			}
		})
	}

	t.Run("grade_above_the_rank", func(t *testing.T) {
		for rank := 0; rank < MaxRank; rank++ {
			for grade := rank + 1; grade <= MaxGrade; grade++ {
				if got, ok := RollsForGrade(rank, grade); ok {
					t.Errorf("RollsForGrade(%d, %d) = %d, true; want not offered", rank, grade, got)
				}
				if _, ok := RollStep(rank, grade); ok {
					t.Errorf("RollStep(%d, %d) is offered; want not", rank, grade)
				}
				if _, ok := RollsLeft(rank, grade, 0); ok {
					t.Errorf("RollsLeft(%d, %d, 0) is offered; want not", rank, grade)
				}
			}
		}
	})

	t.Run("outside_the_range", func(t *testing.T) {
		for _, c := range []struct{ rank, grade int }{{5, 0}, {5, -1}, {6, 6}, {6, 1}, {-1, 1}, {5, 6}} {
			if got, ok := RollsForGrade(c.rank, c.grade); ok {
				t.Errorf("RollsForGrade(%d, %d) = %d, true; want false", c.rank, c.grade, got)
			}
		}
	})
}

func TestRollsLeft(t *testing.T) {
	type c struct {
		rank, grade int
		progress    float64
		want        int
	}
	cases := map[string][]c{
		"from_nothing": {
			{5, 3, 0, 3},
			{5, 5, 0, 5},
			{5, 1, 0, 1},
			{3, 1, 0, 3},
		},
		// The game wrote 0.3325 to 0.3333 after the first of three rolls.
		"one_of_three_done": {
			{5, 3, 0.333333, 2},
			{5, 3, 0.3325, 2},
			{4, 2, 1.0 / 3, 2},
		},
		// A plain ceiling would count two rolls here.
		"two_of_three_done_at_0_665": {
			{5, 3, 0.665, 1},
			{5, 3, 0.666667, 1},
		},
		// One roll of grade 3 at rank 4 (four rolls) made 0.25; at rank 5
		// the step is a third, so 0.25 + 2/3 is still short and three are
		// left. Two rolls of grade 4 at rank 4 (five rolls) made 0.4; at rank
		// 5 the step is a quarter.
		"progress_made_at_a_lower_rank": {
			{5, 3, 0.25, 3},
			{5, 4, 0.4, 3},
			{5, 2, 0.25, 2},
		},
		"full": {
			{5, 3, 1, 0},
			{5, 5, 1, 0},
			{5, 3, 1 - ProgressTolerance, 0},
			{5, 3, 0.9975, 0},
			{1, 1, 1, 0},
		},
		// One step short of full is one roll; short by a little more than
		// the tolerance besides is two.
		"one_step_short": {
			{5, 5, 0.8, 1},
			{5, 3, 2.0 / 3, 1},
			{5, 2, 0.5, 1},
			{5, 5, 0.8 - ProgressTolerance - 0.001, 2},
		},
		"progress_outside_0_to_1": {
			{5, 3, -0.5, 3},
			{5, 3, math.NaN(), 3},
			{5, 3, math.Inf(-1), 3},
			{5, 3, 1.5, 0},
			{5, 3, math.Inf(1), 0},
		},
	}
	for _, name := range []string{
		"from_nothing", "one_of_three_done", "two_of_three_done_at_0_665",
		"progress_made_at_a_lower_rank", "full", "one_step_short", "progress_outside_0_to_1",
	} {
		t.Run(name, func(t *testing.T) {
			for _, tc := range cases[name] {
				got, ok := RollsLeft(tc.rank, tc.grade, tc.progress)
				if !ok || got != tc.want {
					t.Errorf("RollsLeft(%d, %d, %v) = %d, %t; want %d, true", tc.rank, tc.grade, tc.progress, got, ok, tc.want)
				}
			}
		})
	}
}

// FuzzRollsLeft checks that RollsLeft never panics, is offered exactly where
// RollsForGrade is, never counts below 0 or above the grade's rolls, and
// gives the least count that reaches full within the tolerance.
func FuzzRollsLeft(f *testing.F) {
	f.Add(5, 3, 0.333333)
	f.Add(5, 3, 0.665)
	f.Add(4, 5, 0.0)
	f.Add(5, 5, 1.0)
	f.Add(0, 0, -1.0)
	f.Add(9, 2, math.NaN())
	f.Add(3, 3, math.Inf(1))
	f.Add(-7, 1, 0.5)
	f.Fuzz(func(t *testing.T, rank, grade int, progress float64) {
		got, ok := RollsLeft(rank, grade, progress)
		full, fullOK := RollsForGrade(rank, grade)
		if ok != fullOK {
			t.Fatalf("RollsLeft(%d, %d, %v) offered = %t; RollsForGrade offered = %t", rank, grade, progress, ok, fullOK)
		}
		if got < 0 {
			t.Fatalf("RollsLeft(%d, %d, %v) = %d, below 0", rank, grade, progress, got)
		}
		if !ok {
			if got != 0 {
				t.Fatalf("RollsLeft(%d, %d, %v) = %d when not offered; want 0", rank, grade, progress, got)
			}
			return
		}
		if got > full {
			t.Fatalf("RollsLeft(%d, %d, %v) = %d, above the grade's %d rolls", rank, grade, progress, got, full)
		}
		p := clampProgress(progress)
		step, _ := RollStep(rank, grade)
		if got < full && p+float64(got)*step < 1-ProgressTolerance {
			t.Fatalf("RollsLeft(%d, %d, %v) = %d does not reach full", rank, grade, progress, got)
		}
		if got > 0 && p+float64(got-1)*step >= 1-ProgressTolerance {
			t.Fatalf("RollsLeft(%d, %d, %v) = %d is not the least count", rank, grade, progress, got)
		}
	})
}

// TestRolled holds the rank rule itself: the third roll of the grade equal to
// the rank raises it, and no other roll does.
func TestRolled(t *testing.T) {
	for rank := 1; rank <= MaxRank; rank++ {
		for grade := 1; grade <= MaxGrade; grade++ {
			c := rankCount{rank: rank}
			for roll := 1; roll <= 3; roll++ {
				c = c.rolled(grade)
				want := rankCount{rank: rank}
				if grade == rank && rank < MaxRank {
					want.made = roll
					if roll == 3 {
						want = rankCount{rank: rank + 1}
					}
				}
				if c != want {
					t.Errorf("rank %d after %d rolls of grade %d = %+v; want %+v", rank, roll, grade, c, want)
				}
			}
		}
	}
}

// TestRollsRisingAgreesWithRollsLeft checks that a count in which the rank does
// not rise is RollsLeft's, for every progress near a boundary as well.
func TestRollsRisingAgreesWithRollsLeft(t *testing.T) {
	for grade := 1; grade <= MaxGrade; grade++ {
		for rank := grade; rank <= MaxRank; rank++ {
			if rank == grade && rank < MaxRank {
				continue // the rank rises on the way
			}
			for p := 0; p <= 1000; p++ {
				progress := float64(p) / 1000
				want, _ := RollsLeft(rank, grade, progress)
				got, after := rollsRising(rankCount{rank: rank}, grade, progress)
				if got != want || after != (rankCount{rank: rank}) {
					t.Errorf("rank %d, grade %d at %v: %d rolls, then %+v; want %d and the rank unchanged", rank, grade, progress, got, after, want)
				}
			}
		}
	}
}
