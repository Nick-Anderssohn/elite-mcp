package jumprange

import "math"

// Ship is what a ship's jump range depends on, but for the cargo and the fuel
// in the tank. Masses and fuel are in tonnes.
type Ship struct {
	// UnladenMass is the mass of the ship with its modules, without cargo
	// and without fuel.
	UnladenMass float64
	// MainTank is how much the main fuel tank holds. The reserve tank is no
	// part of it.
	MainTank float64
	// FuelPower and FuelMultiplier are the drive's two constants. The
	// multiplier is written as 0.013, not 13.
	FuelPower      float64
	FuelMultiplier float64
	// MaxFuelPerJump is the most fuel the drive burns in one jump.
	MaxFuelPerJump float64
	// OptimalMass is the drive's optimal mass. The function OptimalMass does
	// not read it.
	OptimalMass float64
	// BoosterBonus is what a Guardian FSD booster adds to every jump, in
	// light years; 0 with none.
	BoosterBonus float64
}

// Range returns the ship's jump range in light years with cargo tonnes in the
// hold and fuel tonnes in the main tank. It does not read MainTank. ok is
// false when there is no result, as the package comment says.
func Range(s Ship, cargo, fuel float64) (ly float64, ok bool) {
	perMass, ok := perOptimalMass(s, cargo, fuel)
	if !ok || !positive(s.OptimalMass) {
		return 0, false
	}
	unboosted := s.OptimalMass * perMass
	ly = unboosted + s.BoosterBonus
	if !positive(unboosted) || !positive(ly) {
		return 0, false
	}
	return ly, true
}

// Max returns the game's MAX figure: the ship's range with no cargo and just
// one jump's fuel in the tank, which is all the tank holds when that is less.
func Max(s Ship) (ly float64, ok bool) {
	return Range(s, 0, oneJumpsFuel(s))
}

// FullTank returns the ship's range with cargo tonnes in the hold and the
// main tank full.
func FullTank(s Ship, cargo float64) (ly float64, ok bool) {
	return Range(s, cargo, s.MainTank)
}

// OptimalMass returns the optimal mass in tonnes with which the ship's MAX
// figure is maxRange light years: Max turned round. It does not read
// s.OptimalMass. There is none for a range at or below the booster's bonus.
func OptimalMass(s Ship, maxRange float64) (tonnes float64, ok bool) {
	perMass, ok := perOptimalMass(s, 0, oneJumpsFuel(s))
	if !ok || !positive(maxRange) {
		return 0, false
	}
	tonnes = (maxRange - s.BoosterBonus) / perMass
	if !positive(tonnes) {
		return 0, false
	}
	return tonnes, true
}

// oneJumpsFuel is the fuel of one jump: the drive's maximum, or what the main
// tank holds when that is less. It is 0, which gives no range, for a tank that
// holds nothing or no finite number of tonnes.
func oneJumpsFuel(s Ship) float64 {
	if !positive(s.MainTank) {
		return 0
	}
	return math.Min(s.MaxFuelPerJump, s.MainTank)
}

// perOptimalMass is the range, without the booster's bonus, that each tonne of
// optimal mass gives: the formula but for the optimal mass and the bonus. Both
// directions are built on it.
func perOptimalMass(s Ship, cargo, fuel float64) (float64, bool) {
	for _, v := range []float64{s.UnladenMass, s.FuelPower, s.FuelMultiplier, s.MaxFuelPerJump, fuel} {
		if !positive(v) {
			return 0, false
		}
	}
	for _, v := range []float64{cargo, s.BoosterBonus} {
		if !positive(v) && v != 0 {
			return 0, false
		}
	}
	burnt := math.Min(s.MaxFuelPerJump, fuel)
	totalMass := s.UnladenMass + cargo + fuel
	perMass := math.Pow(burnt/s.FuelMultiplier, 1/s.FuelPower) / totalMass
	return perMass, positive(perMass)
}

// positive reports whether v is a finite number above 0. A NaN is not.
func positive(v float64) bool {
	return v > 0 && !math.IsInf(v, 1)
}
