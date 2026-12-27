// Package jumprange is the formula of the game's jump range, both ways: a
// range from a ship's figures, and an optimal mass from a range. It is the
// one home of that formula, so that a range the player types, the game's own
// and one an answer shows can never come from two formulas. No other package
// works out a range or an optimal mass itself.
//
// It is pure functions over plain numbers. It knows no drive, no table and no
// journal, and imports nothing of the project: the caller finds the figures
// and fills a Ship with them.
//
// # The formula
//
//	range = optimal mass / total mass
//	        × (fuel burnt / fuel multiplier)^(1 / fuel power)
//	        + the booster's bonus
//
// The total mass is the unladen mass, the cargo and the fuel in the main
// tank. The fuel burnt is the smaller of the drive's maximum fuel per jump
// and the fuel in the tank. The reserve tank counts nowhere, and no neutron
// star's factor is applied. Masses and fuel are in tonnes, ranges and the
// bonus in light years. The fuel multiplier is written as Spansh's form takes
// it, 0.013 and not 13.
//
// Range gives the range with any cargo and any fuel in the tank. Max gives
// the game's MAX figure, which a Loadout line of the journal calls
// MaxJumpRange: no cargo, and just one jump's fuel in the tank. FullTank
// gives the range with the cargo and the main tank full. OptimalMass turns
// Max round: it gives the optimal mass with which a ship's MAX figure is the
// range given.
//
// # No result
//
// Each function also says whether there is a result. There is none when an
// input the function uses is not a finite number; when the unladen mass, the
// fuel in the tank, the fuel power, the fuel multiplier, the maximum fuel per
// jump or, for a range, the optimal mass is not above 0; when the cargo or
// the bonus is below 0; when the figures are so far out that the result is no
// finite number above 0; and, for an optimal mass, when the range is at or
// below the booster's bonus, which the booster alone reaches. The value is
// then 0 and means nothing: never a NaN, an infinity or a zero passed off as
// a result.
//
// The tests hold the formula to figures worked out by hand, and Max and
// OptimalMass to each other.
package jumprange
