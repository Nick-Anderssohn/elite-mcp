package searchtools

import (
	"math"
	"testing"
)

// TestSignificantOfTheLargestNumbers holds that the largest float64 and its
// negative round to a number and do not overflow, which is why significant
// ignores the error of ParseFloat.
func TestSignificantOfTheLargestNumbers(t *testing.T) {
	for _, c := range []struct{ v, want float64 }{
		{math.MaxFloat64, 1.79769313486e308},
		{-math.MaxFloat64, -1.79769313486e308},
	} {
		if got := significant(c.v); got != c.want {
			t.Errorf("significant(%g) = %g, want %g", c.v, got, c.want)
		}
	}
}
