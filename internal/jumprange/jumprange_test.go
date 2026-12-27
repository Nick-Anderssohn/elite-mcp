package jumprange

import (
	"fmt"
	"math"
	"testing"
)

// example is the ship of the worked examples: its drive's root is 10 for one
// tonne of fuel, and with that tonne aboard it weighs its optimal mass.
func example() Ship {
	return Ship{
		UnladenMass: 99, MainTank: 4,
		FuelPower: 2, FuelMultiplier: 0.01, MaxFuelPerJump: 1,
		OptimalMass: 100,
	}
}

// with returns the example ship changed by change.
func with(change func(*Ship)) Ship {
	s := example()
	change(&s)
	return s
}

// near checks a result against a figure given to six decimals.
func near(t *testing.T, what string, got float64, ok bool, want float64) {
	t.Helper()
	if !ok || math.Abs(got-want) > 6e-7 {
		t.Errorf("%s = %.7f, %v, want %.6f", what, got, ok, want)
	}
}

// TestRanges holds the MAX figure and the full-tank range to figures worked
// out by hand.
func TestRanges(t *testing.T) {
	for _, tc := range []struct {
		name          string
		ship          Ship
		cargo         float64
		max, fullTank float64
	}{
		{"A1_no_cargo_no_booster", example(), 0, 10, 9.708738},
		{"A2_booster_of_4_ly", with(func(s *Ship) { s.BoosterBonus = 4 }), 0, 14, 13.708738},
		{"A3_cargo_of_17_t", example(), 17, 10, 8.333333},
		{"A4_tank_smaller_than_one_jumps_fuel", with(func(s *Ship) { s.MainTank = 0.25 }), 0, 5.037783, 5.037783},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ly, ok := Max(tc.ship)
			near(t, "Max", ly, ok, tc.max)
			ly, ok = FullTank(tc.ship, tc.cargo)
			near(t, "FullTank", ly, ok, tc.fullTank)
		})
	}
}

// TestRangeWithAnyCargoAndFuel checks that a range can be asked for with any
// cargo and any fuel in the tank: the fuel burnt is what is in the tank when
// that is less than the drive's maximum, all the fuel counts as mass, and the
// size of the tank is not asked for.
func TestRangeWithAnyCargoAndFuel(t *testing.T) {
	noTank := with(func(s *Ship) { s.MainTank = 0 })
	for _, tc := range []struct {
		cargo, fuel, want float64
	}{
		{0, 1, 10},             // 100/100 × 10
		{100, 1, 5},            // 100/200 × 10
		{0.75, 0.25, 5},        // 100/100 × 5
		{98, 3, 5},             // 100/200 × 10, only one tonne burnt
		{0, 101, 5},            // 100/200 × 10
		{25.75, 0.25, 4},       // 100/125 × 5
		{0, 0.25, 5.037783},    // 100/99.25 × 5
		{899, 2, 1},            // 100/1000 × 10
		{0.96, 0.04, 2},        // 100/100 × 2
		{1e6 - 100, 1, 0.0010}, // 100/1e6 × 10
	} {
		ly, ok := Range(noTank, tc.cargo, tc.fuel)
		near(t, fmt.Sprintf("Range(cargo %v, fuel %v)", tc.cargo, tc.fuel), ly, ok, tc.want)
	}
}

// TestOptimalMass checks the first two ranges turned round, and that a range
// the booster alone reaches gives none.
func TestOptimalMass(t *testing.T) {
	// The ship's own optimal mass is not read, so it is set to no number.
	plain := with(func(s *Ship) { s.OptimalMass = math.NaN() })
	boosted := plain
	boosted.BoosterBonus = 4
	t.Run("A5_from_max_10_without_booster", func(t *testing.T) {
		m, ok := OptimalMass(plain, 10)
		near(t, "OptimalMass", m, ok, 100)
	})
	t.Run("A5_from_max_14_with_booster_of_4_ly", func(t *testing.T) {
		m, ok := OptimalMass(boosted, 14)
		near(t, "OptimalMass", m, ok, 100)
	})
	t.Run("A6_from_max_4_with_booster_of_4_ly", func(t *testing.T) {
		if m, ok := OptimalMass(boosted, 4); ok || m != 0 {
			t.Errorf("OptimalMass = %v, %v, want none", m, ok)
		}
	})
	t.Run("from_a_range_below_the_booster", func(t *testing.T) {
		if m, ok := OptimalMass(boosted, 3.9); ok || m != 0 {
			t.Errorf("OptimalMass = %v, %v, want none", m, ok)
		}
	})
}

// TestARealDrivesFigures checks the formula with the figures of a real kind
// of drive, a 5A one with supercruise overcharge, in a made-up ship.
func TestARealDrivesFigures(t *testing.T) {
	s := Ship{
		UnladenMass: 400, MainTank: 32,
		FuelPower: 2.45, FuelMultiplier: 0.013, MaxFuelPerJump: 5.2,
		OptimalMass: 1175,
	}
	ly, ok := Max(s)
	near(t, "Max", ly, ok, 33.452897)
	s.BoosterBonus = 10.5
	ly, ok = Max(s)
	near(t, "Max with a booster", ly, ok, 43.952897)
	s.BoosterBonus, s.MainTank = 0, 4
	ly, ok = Max(s)
	near(t, "Max with a tank of 4 t", ly, ok, 30.144932)
}

// TestMaxAndOptimalMassTurnEachOtherRound checks over a grid of ships that the
// optimal mass worked out from a ship's MAX figure is the one it came from.
func TestMaxAndOptimalMassTurnEachOtherRound(t *testing.T) {
	for _, mass := range []float64{25, 400, 2000} {
		for _, tank := range []float64{0.5, 4, 128} {
			for _, booster := range []float64{0, 4, 10.5} {
				for _, optimal := range []float64{48, 1175, 4670} {
					s := Ship{mass, tank, 2.45, 0.013, 5.2, optimal, booster}
					ly, ok := Max(s)
					if !ok {
						t.Fatalf("Max(%+v) gives none", s)
					}
					got, ok := OptimalMass(s, ly)
					if !ok || math.Abs(got-optimal) > 1e-9*optimal {
						t.Errorf("OptimalMass(%+v, %v) = %v, %v, want %v", s, ly, got, ok, optimal)
					}
				}
			}
		}
	}
}

// TestBadInputsGiveNoResult checks that an input that is no usable number
// gives no result, in every function that uses it, and a value of 0 beside it,
// never a NaN or an infinity.
func TestBadInputsGiveNoResult(t *testing.T) {
	none := func(t *testing.T, what string, v float64, ok bool) {
		t.Helper()
		if ok || v != 0 {
			t.Errorf("%s = %v, %v, want no result", what, v, ok)
		}
	}
	bad := []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, tc := range []struct {
		name string
		set  func(*Ship, float64)
		// tank: only the functions that read the main tank use the input.
		// optimal: OptimalMass does not read the input.
		tank, optimal bool
		// zeroIsFine: 0 is a value of the input like any other.
		zeroIsFine bool
	}{
		{name: "unladen_mass", set: func(s *Ship, v float64) { s.UnladenMass = v }},
		{name: "main_tank", set: func(s *Ship, v float64) { s.MainTank = v }, tank: true},
		{name: "fuel_power", set: func(s *Ship, v float64) { s.FuelPower = v }},
		{name: "fuel_multiplier", set: func(s *Ship, v float64) { s.FuelMultiplier = v }},
		{name: "max_fuel_per_jump", set: func(s *Ship, v float64) { s.MaxFuelPerJump = v }},
		{name: "optimal_mass", set: func(s *Ship, v float64) { s.OptimalMass = v }, optimal: true},
		{name: "booster_bonus", set: func(s *Ship, v float64) { s.BoosterBonus = v }, zeroIsFine: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, v := range bad {
				if v == 0 && tc.zeroIsFine {
					continue
				}
				s := with(func(s *Ship) { tc.set(s, v) })
				ly, ok := Max(s)
				none(t, fmt.Sprintf("Max with %v", v), ly, ok)
				ly, ok = FullTank(s, 0)
				none(t, fmt.Sprintf("FullTank with %v", v), ly, ok)
				if !tc.tank {
					ly, ok = Range(s, 0, 1)
					none(t, fmt.Sprintf("Range with %v", v), ly, ok)
				}
				if !tc.optimal {
					m, ok := OptimalMass(s, 10)
					none(t, fmt.Sprintf("OptimalMass with %v", v), m, ok)
				}
			}
		})
	}
	t.Run("cargo", func(t *testing.T) {
		for _, v := range bad[1:] {
			ly, ok := Range(example(), v, 1)
			none(t, fmt.Sprintf("Range with a cargo of %v", v), ly, ok)
			ly, ok = FullTank(example(), v)
			none(t, fmt.Sprintf("FullTank with a cargo of %v", v), ly, ok)
		}
	})
	t.Run("fuel_in_the_tank", func(t *testing.T) {
		for _, v := range bad {
			ly, ok := Range(example(), 0, v)
			none(t, fmt.Sprintf("Range with %v of fuel", v), ly, ok)
		}
	})
	t.Run("max_range", func(t *testing.T) {
		for _, v := range bad {
			m, ok := OptimalMass(example(), v)
			none(t, fmt.Sprintf("OptimalMass from %v", v), m, ok)
		}
	})
}

// TestFiguresTooFarOutGiveNoResult checks that finite inputs whose result is
// too large or too small to be a number above 0 give none, also when a
// booster's bonus would hide it.
func TestFiguresTooFarOutGiveNoResult(t *testing.T) {
	for _, tc := range []struct {
		name string
		ship Ship
	}{
		{"root_too_large", with(func(s *Ship) { s.FuelPower = 1e-3 })},
		{"root_too_small", with(func(s *Ship) { s.FuelPower, s.FuelMultiplier = 1e-3, 100 })},
		{"mass_too_large", with(func(s *Ship) {
			s.UnladenMass, s.MainTank, s.MaxFuelPerJump = math.MaxFloat64, math.MaxFloat64, math.MaxFloat64
		})},
		{"range_too_large", with(func(s *Ship) { s.OptimalMass, s.UnladenMass = math.MaxFloat64, 0.001 })},
		{"range_too_small", with(func(s *Ship) { s.OptimalMass, s.UnladenMass = math.SmallestNonzeroFloat64, 1e9 })},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, booster := range []float64{0, 4} {
				s := tc.ship
				s.BoosterBonus = booster
				if ly, ok := Max(s); ok || ly != 0 {
					t.Errorf("Max with a booster of %v = %v, %v, want no result", booster, ly, ok)
				}
			}
		})
	}
	t.Run("optimal_mass_too_large", func(t *testing.T) {
		s := with(func(s *Ship) { s.UnladenMass = 1e9 })
		if m, ok := OptimalMass(s, math.MaxFloat64); ok || m != 0 {
			t.Errorf("OptimalMass = %v, %v, want no result", m, ok)
		}
	})
}
