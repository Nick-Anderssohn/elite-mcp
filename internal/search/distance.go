package search

import "math"

// DistanceQuery asks how far apart two systems are and, when JumpRangeLY is
// given, how many jumps of that range the distance needs at least.
// Normalize checks it; Service.Distance answers it.
type DistanceQuery struct {
	// From and To are the two systems' names. A caller writes them as it
	// likes; Service resolves each to the system named exactly so.
	From, To string
	// JumpRangeLY is the range of one jump, in light years; 0 means not
	// given. A range given is at least MinJumpRangeLY.
	JumpRangeLY float64
}

// SystemDistance is the answer to a DistanceQuery.
type SystemDistance struct {
	From, To    System  // as resolved, with the source's own spelling
	LY          float64 // the straight-line distance, not rounded
	JumpRangeLY float64 // as asked; 0 when not given
	MinJumps    int     // MinJumps(LY, JumpRangeLY)
}

// DistanceTo returns the straight-line distance from a to b, in light years.
// It is the one place a distance between two systems is worked out.
func (a System) DistanceTo(b System) float64 {
	dx, dy, dz := b.X-a.X, b.Y-a.Y, b.Z-a.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// MinJumps returns the least number of jumps of at most rangeLY light years
// that can cover distanceLY: the distance divided by the range, rounded up.
// A quotient that exceeds a whole number n by less than n/1e9 counts as n, so
// that floating-point error never adds a jump. It returns 0 when distanceLY
// or rangeLY is not above zero: a distance of 0, a range of 0, which means no
// range was given, a negative number or a NaN.
//
// It is the one place the jump count is worked out. It counts straight-line
// jumps with no boost: a real route, from star to star, can need more, and a
// boosted one can need fewer.
func MinJumps(distanceLY, rangeLY float64) int {
	// Written so that a NaN also gives 0.
	if !(distanceLY > 0) || !(rangeLY > 0) {
		return 0
	}
	q := distanceLY / rangeLY
	n := math.Floor(q)
	if q-n < n/1e9 {
		return int(n)
	}
	return int(n) + 1
}
