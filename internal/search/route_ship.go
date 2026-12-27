package search

import (
	"errors"
	"math"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/jumprange"
)

// The ship a route is plotted for: which figures it needs, where each comes
// from, and what is refused. The rules are the owner's, and stand here and
// nowhere else; the package comment gives them in full. The formula is
// jumprange's.

// Drive is one frame shift drive of the game, as the caller's table has it.
// Two drives are the same when their names are equal.
type Drive struct {
	Name string // the table's name for it, such as "6A SCO"
	// FuelPower and FuelMultiplier are the constants of the jump formula. The
	// multiplier is written as 0.013, not 13.
	FuelPower      float64
	FuelMultiplier float64
	// MaxFuelPerJump is the stock drive's, in tonnes. Engineering can change
	// it.
	MaxFuelPerJump float64
	// MaxFuelOneSource says that MaxFuelPerJump rests on one source, which no
	// other confirms.
	MaxFuelOneSource bool
	// NeutronFactor is what a neutron star multiplies the drive's range by.
	NeutronFactor float64
}

// ShipStanding says whose a ship the player's files were asked for is. It is
// a closed set; the zero value is none of them.
type ShipStanding string

// The standings, in the order AllShipStandings returns them.
const (
	// ShipFlown is the ship the player flies.
	ShipFlown ShipStanding = "flown"
	// ShipStored is another ship of the player's, at a station or in transit.
	ShipStored ShipStanding = "stored"
	// ShipNotThePlayers is an id that is no ship of the player's.
	ShipNotThePlayers ShipStanding = "not_the_players"
	// ShipCannotBeTold is an id of which the files read cannot say whether it
	// is the player's.
	ShipCannotBeTold ShipStanding = "cannot_be_told"
)

// AllShipStandings returns every ShipStanding in a fixed order. Each call
// returns a new slice.
func AllShipStandings() []ShipStanding {
	return []ShipStanding{ShipFlown, ShipStored, ShipNotThePlayers, ShipCannotBeTold}
}

// FigureReason says why a figure of a ship is not known. It is a closed set;
// the zero value is none of them.
type FigureReason string

// The reasons, in the order AllFigureReasons returns them. The first seven
// are the player's ship's own; the last two are given by CompleteRouteShip
// alone.
const (
	// ReasonNoLoadout: no file of the player's holds the ship's loadout.
	ReasonNoLoadout FigureReason = "no_loadout"
	// ReasonNoLoadoutInLookBack: no file of the time looked back over holds
	// it.
	ReasonNoLoadoutInLookBack FigureReason = "no_loadout_in_look_back"
	// ReasonNotWrittenYet: the game has not written it yet.
	ReasonNotWrittenYet FigureReason = "not_written_yet"
	// ReasonChangedSinceLoadout: the drive was changed since the game last
	// wrote the ship's loadout.
	ReasonChangedSinceLoadout FigureReason = "changed_since_loadout"
	// ReasonNotGivenByLoadout: the loadout the game wrote does not give it.
	ReasonNotGivenByLoadout FigureReason = "not_given_by_loadout"
	// ReasonNotInTable: the server's table lacks the module it belongs to.
	ReasonNotInTable FigureReason = "not_in_table"
	// ReasonShipNotFlown: it is the hold of a ship that is not flown, which
	// the game's files do not follow.
	ReasonShipNotFlown FigureReason = "ship_not_flown"
	// ReasonNoShipRead: no ship of the player's was read.
	ReasonNoShipRead FigureReason = "no_ship_read"
	// ReasonAnotherDrive: the figure is one of the ship's own drive, and
	// another drive is asked for.
	ReasonAnotherDrive FigureReason = "another_drive"
)

// AllFigureReasons returns every FigureReason in a fixed order. Each call
// returns a new slice.
func AllFigureReasons() []FigureReason {
	return []FigureReason{
		ReasonNoLoadout, ReasonNoLoadoutInLookBack, ReasonNotWrittenYet, ReasonChangedSinceLoadout,
		ReasonNotGivenByLoadout, ReasonNotInTable, ReasonShipNotFlown,
		ReasonNoShipRead, ReasonAnotherDrive,
	}
}

// PlayerShip is a ship of the player's as their files give it, for a route.
// Masses and fuel are in tonnes. It has no field for the name or the ident of
// the ship, and must gain none: what is sent to a source is built from the
// values of this package, and those two are never sent.
type PlayerShip struct {
	Standing ShipStanding
	// TypeName is the display name of the ship's type, empty when it is not
	// known.
	TypeName string
	// ID is the game's id of the ship, nil when it is not known. 0 is an id.
	ID *uint64
	// LoadoutAsOf is the time of the loadout the figures come from,
	// ModulesChangedAt that of the latest module change after it. Each is
	// zero when there is none.
	LoadoutAsOf      time.Time
	ModulesChangedAt time.Time

	Drive          PlayerDrive
	UnladenMass    PlayerFigure
	MainTank       PlayerFigure
	OptimalMass    PlayerFigure
	MaxFuelPerJump PlayerFigure
	// MaxFuelFromTable says that MaxFuelPerJump is the stock figure of the
	// drive, and not a value of the ship's own drive.
	MaxFuelFromTable bool
	// BoosterBonus is what the Guardian FSD booster adds to every jump, in
	// light years: 0 with none fitted.
	BoosterBonus PlayerFigure
	Hold         PlayerHold
	// FuelScoop says whether a fuel scoop is fitted, nil when that is not
	// known.
	FuelScoop *bool
}

// PlayerFigure is one figure of the player's ship: its value, or why it is
// not known.
type PlayerFigure struct {
	Value  *float64
	Reason FigureReason // set exactly when Value is nil
}

// PlayerDrive is the drive fitted to the player's ship, or why it is not
// known.
type PlayerDrive struct {
	Drive  *Drive
	Reason FigureReason // set exactly when Drive is nil
}

// PlayerHold is what the hold of the player's ship holds, or why that is not
// known.
type PlayerHold struct {
	Tonnes *int
	AsOf   time.Time    // the time Tonnes was written
	Reason FigureReason // set exactly when Tonnes is nil
}

// TypedFigures are the figures of a ship given by the caller, each nil when
// not given, so that a given 0 is one. The limits of each are constants
// beside this package's other limits.
type TypedFigures struct {
	UnladenMass    *float64 // tonnes, without cargo and without fuel
	MainTank       *float64 // tonnes
	FuelPower      *float64
	FuelMultiplier *float64 // 0.013, not 13
	MaxFuelPerJump *float64 // tonnes
	NeutronFactor  *float64
	BoosterBonus   *float64 // light years
	Cargo          *int     // tonnes
	OptimalMass    *float64 // tonnes; not together with JumpRange
	// JumpRange is the game's MAX figure, in light years: with no cargo, and
	// fuel for one jump. It stands in for the optimal mass.
	JumpRange *float64
}

// ShipFigure names a figure of a route's ship. It is a closed set.
type ShipFigure string

// The figures, in the order AllShipFigures returns them, which is the order a
// refusal names them in.
const (
	FigureUnladenMass    ShipFigure = "unladen_mass"
	FigureMainTank       ShipFigure = "main_tank"
	FigureFuelPower      ShipFigure = "fuel_power"
	FigureFuelMultiplier ShipFigure = "fuel_multiplier"
	FigureMaxFuelPerJump ShipFigure = "max_fuel_per_jump"
	FigureNeutronFactor  ShipFigure = "neutron_factor"
	FigureBoosterBonus   ShipFigure = "booster_bonus"
	FigureCargo          ShipFigure = "cargo"
	FigureOptimalMass    ShipFigure = "optimal_mass"
	FigureJumpRange      ShipFigure = "jump_range"
	// FigureJumpRangeOrOptimalMass is what is missing when neither of the two
	// is known: either one fills it.
	FigureJumpRangeOrOptimalMass ShipFigure = "jump_range_or_optimal_mass"
)

// AllShipFigures returns every ShipFigure in a fixed order. Each call returns
// a new slice.
func AllShipFigures() []ShipFigure {
	return []ShipFigure{
		FigureUnladenMass, FigureMainTank, FigureFuelPower, FigureFuelMultiplier, FigureMaxFuelPerJump,
		FigureNeutronFactor, FigureBoosterBonus, FigureCargo, FigureOptimalMass, FigureJumpRange,
		FigureJumpRangeOrOptimalMass,
	}
}

// FigureOrigin says where a figure of a complete ship came from. It is a
// closed set.
type FigureOrigin string

// The origins, in the order AllFigureOrigins returns them.
const (
	// OriginTyped: the caller gave it.
	OriginTyped FigureOrigin = "typed"
	// OriginShip: the player's ship has it.
	OriginShip FigureOrigin = "ship"
	// OriginDriveTable: it is a stock figure of a drive, the named one or the
	// ship's own.
	OriginDriveTable FigureOrigin = "drive_table"
	// OriginTypedRange: it was worked out from the jump range the caller
	// gave.
	OriginTypedRange FigureOrigin = "typed_range"
	// OriginDefault: nothing gave it, and it has a value for that case.
	OriginDefault FigureOrigin = "default"
)

// AllFigureOrigins returns every FigureOrigin in a fixed order. Each call
// returns a new slice.
func AllFigureOrigins() []FigureOrigin {
	return []FigureOrigin{OriginTyped, OriginShip, OriginDriveTable, OriginTypedRange, OriginDefault}
}

// RouteShip is a complete ship: every figure a route needs, each with its
// origin, and the ranges that result. Masses and fuel are in tonnes, the
// bonus and the ranges in light years.
type RouteShip struct {
	// Drive is the name of the drive whose figures were used: the named one,
	// or the ship's own when it is in force. It is empty for a drive that has
	// no name, one whose figures were typed.
	Drive string

	UnladenMass    SourcedFigure
	MainTank       SourcedFigure
	FuelPower      SourcedFigure
	FuelMultiplier SourcedFigure
	MaxFuelPerJump SourcedFigure
	NeutronFactor  SourcedFigure
	BoosterBonus   SourcedFigure
	OptimalMass    SourcedFigure
	Cargo          SourcedCargo

	// MaxFuelOneSource says that MaxFuelPerJump is a drive's stock figure that
	// rests on one source.
	MaxFuelOneSource bool

	// MaxRange is the game's MAX figure, with no cargo and fuel for one jump,
	// and FullTankRange the range with Cargo and the main tank full. Neither
	// counts a boost.
	MaxRange      float64
	FullTankRange float64
}

// SourcedFigure is a figure with its origin.
type SourcedFigure struct {
	Value  float64
	Origin FigureOrigin
}

// SourcedCargo is the cargo of a complete ship with its origin.
type SourcedCargo struct {
	Tonnes int
	Origin FigureOrigin
	// Reason is why the hold of the player's ship is not known, when it is
	// not and Tonnes is therefore the default, 0; and empty otherwise, with no
	// ship among them.
	Reason FigureReason
}

// ShipFaultKind says what is wrong with the figures of a route's ship. It is
// a closed set.
type ShipFaultKind string

// The kinds, in the order AllShipFaultKinds returns them.
const (
	// ShipFaultNotFinite, ShipFaultBelowMin and ShipFaultAboveMax are a typed
	// figure that is NaN or infinite, or outside its limits.
	ShipFaultNotFinite ShipFaultKind = "not_finite"
	ShipFaultBelowMin  ShipFaultKind = "below_min"
	ShipFaultAboveMax  ShipFaultKind = "above_max"
	// ShipFaultRangeAndOptimalMass is a jump range and an optimal mass typed
	// together: they set the same thing.
	ShipFaultRangeAndOptimalMass ShipFaultKind = "range_and_optimal_mass"
	// ShipFaultNotThePlayers and ShipFaultCannotBeTold are the ship itself: a
	// PlayerShip of the standing of that name.
	ShipFaultNotThePlayers ShipFaultKind = "not_the_players_ship"
	ShipFaultCannotBeTold  ShipFaultKind = "ship_cannot_be_told"
	// ShipFaultMissing is a figure that nothing gives.
	ShipFaultMissing ShipFaultKind = "missing"
	// ShipFaultRangeWithinBooster is a typed jump range that the Guardian FSD
	// booster alone reaches, so that no optimal mass gives it.
	ShipFaultRangeWithinBooster ShipFaultKind = "range_within_booster"
)

// AllShipFaultKinds returns every ShipFaultKind in a fixed order. Each call
// returns a new slice.
func AllShipFaultKinds() []ShipFaultKind {
	return []ShipFaultKind{
		ShipFaultNotFinite, ShipFaultBelowMin, ShipFaultAboveMax, ShipFaultRangeAndOptimalMass,
		ShipFaultNotThePlayers, ShipFaultCannotBeTold, ShipFaultMissing, ShipFaultRangeWithinBooster,
	}
}

// ShipFault is one thing wrong with the figures of a route's ship.
type ShipFault struct {
	Kind ShipFaultKind
	// Figures are the figures concerned: none for a fault of the ship itself,
	// two for ShipFaultRangeAndOptimalMass (the range, the optimal mass) and
	// ShipFaultRangeWithinBooster (the range, the booster's bonus), and one
	// for any other.
	Figures []ShipFigure
	// Value is the typed value, for a figure outside its limits; the
	// booster's bonus in light years, which the ship can have given, for
	// ShipFaultRangeWithinBooster; and 0 otherwise.
	Value float64
	// Reason is why the figure is not known, for ShipFaultMissing, and empty
	// otherwise.
	Reason FigureReason
}

// RouteShipError reports that no complete ship can be made of the figures.
// Its faults are all of one stage of CompleteRouteShip, every one of that
// stage, in the order of AllShipFigures: the typed figures by themselves,
// then the ship, then what is missing, then the range against the booster.
type RouteShipError struct {
	Faults []ShipFault // at least one
}

func (e *RouteShipError) Error() string {
	parts := make([]string, len(e.Faults))
	for i, f := range e.Faults {
		words := []string{string(f.Kind)}
		for _, figure := range f.Figures {
			words = append(words, string(figure))
		}
		if f.Reason != "" {
			words = append(words, "("+string(f.Reason)+")")
		}
		parts[i] = strings.Join(words, " ")
	}
	return "no complete ship: " + strings.Join(parts, "; ")
}

// NeedsPlayerShip reports whether a ship of the player's has to be read to
// complete a route's ship: yes when the call names one by its id, and
// otherwise exactly when a needed figure is neither typed nor given by the
// named drive, nil for none. The error is a *RouteShipError for what the typed
// figures alone show to be wrong, the same one CompleteRouteShip gives, so
// that such a call is refused before anything is read.
func NeedsPlayerShip(typed TypedFigures, named *Drive, byID bool) (bool, error) {
	if faults := typed.faults(); len(faults) > 0 {
		return false, &RouteShipError{Faults: faults}
	}
	_, missing := resolveShip(typed, named, nil)
	return byID || len(missing) > 0, nil
}

// CompleteRouteShip makes the complete ship of a route out of the typed
// figures, the drive the call names, nil for none, and the player's ship, nil
// when none was read. A figure that nothing gives stays missing and is
// refused: no stock figure takes the place of one of the ship's.
//
// A refusal is a *RouteShipError. Any other error says that the values handed
// over by the caller, a drive's or a ship's, are no usable figures, which is a
// bug of the caller.
func CompleteRouteShip(typed TypedFigures, named *Drive, ship *PlayerShip) (RouteShip, error) {
	if faults := typed.faults(); len(faults) > 0 {
		return RouteShip{}, &RouteShipError{Faults: faults}
	}
	if ship != nil {
		switch ship.Standing {
		case ShipNotThePlayers:
			return RouteShip{}, &RouteShipError{Faults: []ShipFault{{Kind: ShipFaultNotThePlayers}}}
		case ShipCannotBeTold:
			return RouteShip{}, &RouteShipError{Faults: []ShipFault{{Kind: ShipFaultCannotBeTold}}}
		}
	}
	r, missing := resolveShip(typed, named, ship)
	if len(missing) > 0 {
		return RouteShip{}, &RouteShipError{Faults: missing}
	}
	if typed.JumpRange != nil {
		if *typed.JumpRange <= r.BoosterBonus.Value {
			return RouteShip{}, &RouteShipError{Faults: []ShipFault{{
				Kind:    ShipFaultRangeWithinBooster,
				Figures: []ShipFigure{FigureJumpRange, FigureBoosterBonus},
				Value:   r.BoosterBonus.Value,
			}}}
		}
		tonnes, ok := jumprange.OptimalMass(r.jumpShip(), *typed.JumpRange)
		if !ok {
			return RouteShip{}, errUnusableShip
		}
		r.OptimalMass = SourcedFigure{tonnes, OriginTypedRange}
	}
	if !r.workOutRanges() {
		return RouteShip{}, errUnusableShip
	}
	return r, nil
}

// workOutRanges fills in the two ranges from the figures, and reports whether
// the figures give them.
func (r *RouteShip) workOutRanges() bool {
	var okMax, okFull bool
	r.MaxRange, okMax = jumprange.Max(r.jumpShip())
	r.FullTankRange, okFull = jumprange.FullTank(r.jumpShip(), float64(r.Cargo.Tonnes))
	return okMax && okFull
}

// longestJump is the longest jump the ship can make with its cargo and no
// boost, which is with fuel for that one jump alone in the tank; ok is false
// when the figures give none. A route's least number of jumps rests on it: on
// a full tank a ship jumps less far than later on the way.
func (r RouteShip) longestJump() (ly float64, ok bool) {
	fuel := min(r.MaxFuelPerJump.Value, r.MainTank.Value)
	return jumprange.Range(r.jumpShip(), float64(r.Cargo.Tonnes), fuel)
}

// figures are the ship's figures without their origins.
func (r RouteShip) figures() RouteFigures {
	return RouteFigures{
		UnladenMass:    r.UnladenMass.Value,
		MainTank:       r.MainTank.Value,
		OptimalMass:    r.OptimalMass.Value,
		MaxFuelPerJump: r.MaxFuelPerJump.Value,
		FuelPower:      r.FuelPower.Value,
		FuelMultiplier: r.FuelMultiplier.Value,
		BoosterBonus:   r.BoosterBonus.Value,
		NeutronFactor:  r.NeutronFactor.Value,
		Cargo:          r.Cargo.Tonnes,
	}
}

// ship is the ship of the figures, with no origin and no range: figures turned
// round.
func (f RouteFigures) ship() RouteShip {
	return RouteShip{
		UnladenMass:    SourcedFigure{Value: f.UnladenMass},
		MainTank:       SourcedFigure{Value: f.MainTank},
		OptimalMass:    SourcedFigure{Value: f.OptimalMass},
		MaxFuelPerJump: SourcedFigure{Value: f.MaxFuelPerJump},
		FuelPower:      SourcedFigure{Value: f.FuelPower},
		FuelMultiplier: SourcedFigure{Value: f.FuelMultiplier},
		BoosterBonus:   SourcedFigure{Value: f.BoosterBonus},
		NeutronFactor:  SourcedFigure{Value: f.NeutronFactor},
		Cargo:          SourcedCargo{Tonnes: f.Cargo},
	}
}

// errUnusableShip reports values of a drive or a ship that give no range. No
// typed figure within its limits leads to it.
var errUnusableShip = errors.New("the figures of the drive or the ship handed over give no jump range")

// jumpShip is the ship as the formula takes it.
func (r RouteShip) jumpShip() jumprange.Ship {
	return jumprange.Ship{
		UnladenMass:    r.UnladenMass.Value,
		MainTank:       r.MainTank.Value,
		FuelPower:      r.FuelPower.Value,
		FuelMultiplier: r.FuelMultiplier.Value,
		MaxFuelPerJump: r.MaxFuelPerJump.Value,
		OptimalMass:    r.OptimalMass.Value,
		BoosterBonus:   r.BoosterBonus.Value,
	}
}

// faults returns what the typed figures alone show to be wrong: each outside
// its limits, and a jump range and an optimal mass given together.
func (t TypedFigures) faults() []ShipFault {
	var cargo *float64
	if t.Cargo != nil {
		tonnes := float64(*t.Cargo)
		cargo = &tonnes
	}
	var faults []ShipFault
	for _, f := range []struct {
		figure      ShipFigure
		value       *float64
		least, most float64
	}{
		{FigureUnladenMass, t.UnladenMass, MinUnladenMassT, MaxUnladenMassT},
		{FigureMainTank, t.MainTank, MinMainTankT, MaxMainTankT},
		{FigureFuelPower, t.FuelPower, MinFuelPower, MaxFuelPower},
		{FigureFuelMultiplier, t.FuelMultiplier, MinFuelMultiplier, MaxFuelMultiplier},
		{FigureMaxFuelPerJump, t.MaxFuelPerJump, MinFuelPerJumpT, MaxFuelPerJumpT},
		{FigureNeutronFactor, t.NeutronFactor, MinNeutronFactor, MaxNeutronFactor},
		{FigureBoosterBonus, t.BoosterBonus, MinBoosterBonusLY, MaxBoosterBonusLY},
		{FigureCargo, cargo, MinCargoT, MaxCargoT},
		{FigureOptimalMass, t.OptimalMass, MinOptimalMassT, MaxOptimalMassT},
		{FigureJumpRange, t.JumpRange, MinJumpRangeLY, MaxJumpRangeLY},
	} {
		if f.value == nil {
			continue
		}
		v := *f.value
		var kind ShipFaultKind
		switch {
		case math.IsNaN(v) || math.IsInf(v, 0):
			kind = ShipFaultNotFinite
		case v < f.least:
			kind = ShipFaultBelowMin
		case v > f.most:
			kind = ShipFaultAboveMax
		default:
			continue
		}
		faults = append(faults, ShipFault{Kind: kind, Figures: []ShipFigure{f.figure}, Value: v})
	}
	if t.JumpRange != nil && t.OptimalMass != nil {
		faults = append(faults, ShipFault{
			Kind:    ShipFaultRangeAndOptimalMass,
			Figures: []ShipFigure{FigureJumpRange, FigureOptimalMass},
		})
	}
	return faults
}

// resolveShip finds each figure of the complete ship and its origin, and
// returns a fault for each that nothing gives. With a typed jump range the
// optimal mass is left at zero, for the caller to work out: it depends on the
// other figures. Both ranges are left at zero.
func resolveShip(typed TypedFigures, named *Drive, ship *PlayerShip) (RouteShip, []ShipFault) {
	own := ownDriveInForce(typed, named, ship)
	from := shipInForce(ship, own)

	// What a drive of the table gives: the named one, or else the ship's own.
	drive := named
	if drive == nil {
		drive = from.Drive.Drive
	}
	var power, multiplier, factor, stockFuel *float64
	var r RouteShip
	if drive != nil {
		r.Drive = drive.Name
		power, multiplier, factor = &drive.FuelPower, &drive.FuelMultiplier, &drive.NeutronFactor
	}
	if named != nil {
		stockFuel = &named.MaxFuelPerJump
	}
	shipsFuel := OriginShip
	if from.MaxFuelFromTable {
		shipsFuel = OriginDriveTable
	}
	var defaultFactor, defaultBonus *float64
	if !own {
		v := float64(DefaultNeutronFactor)
		defaultFactor = &v
	}
	if ship == nil {
		defaultBonus = new(float64)
	}

	var missing []ShipFault
	take := func(figure ShipFigure, why FigureReason, candidates ...candidate) SourcedFigure {
		for _, c := range candidates {
			if c.value != nil {
				return SourcedFigure{*c.value, c.origin}
			}
		}
		missing = append(missing, ShipFault{Kind: ShipFaultMissing, Figures: []ShipFigure{figure}, Reason: why})
		return SourcedFigure{}
	}
	r.UnladenMass = take(FigureUnladenMass, from.UnladenMass.Reason,
		candidate{typed.UnladenMass, OriginTyped}, candidate{from.UnladenMass.Value, OriginShip})
	r.MainTank = take(FigureMainTank, from.MainTank.Reason,
		candidate{typed.MainTank, OriginTyped}, candidate{from.MainTank.Value, OriginShip})
	r.FuelPower = take(FigureFuelPower, from.Drive.Reason,
		candidate{typed.FuelPower, OriginTyped}, candidate{power, OriginDriveTable})
	r.FuelMultiplier = take(FigureFuelMultiplier, from.Drive.Reason,
		candidate{typed.FuelMultiplier, OriginTyped}, candidate{multiplier, OriginDriveTable})
	r.MaxFuelPerJump = take(FigureMaxFuelPerJump, from.MaxFuelPerJump.Reason,
		candidate{typed.MaxFuelPerJump, OriginTyped}, candidate{from.MaxFuelPerJump.Value, shipsFuel},
		candidate{stockFuel, OriginDriveTable})
	r.NeutronFactor = take(FigureNeutronFactor, from.Drive.Reason,
		candidate{typed.NeutronFactor, OriginTyped}, candidate{factor, OriginDriveTable},
		candidate{defaultFactor, OriginDefault})
	r.BoosterBonus = take(FigureBoosterBonus, from.BoosterBonus.Reason,
		candidate{typed.BoosterBonus, OriginTyped}, candidate{from.BoosterBonus.Value, OriginShip},
		candidate{defaultBonus, OriginDefault})
	if typed.JumpRange == nil {
		r.OptimalMass = take(FigureJumpRangeOrOptimalMass, from.OptimalMass.Reason,
			candidate{typed.OptimalMass, OriginTyped}, candidate{from.OptimalMass.Value, OriginShip})
	}

	switch {
	case typed.Cargo != nil:
		r.Cargo = SourcedCargo{Tonnes: *typed.Cargo, Origin: OriginTyped}
	case ship == nil:
		r.Cargo = SourcedCargo{Origin: OriginDefault}
	case ship.Hold.Tonnes != nil:
		r.Cargo = SourcedCargo{Tonnes: *ship.Hold.Tonnes, Origin: OriginShip}
	default:
		r.Cargo = SourcedCargo{Origin: OriginDefault, Reason: ship.Hold.Reason}
	}
	// A stock maximum fuel is the one of drive: the ship's own drive counts
	// only in force, and is then the same drive as a named one.
	r.MaxFuelOneSource = r.MaxFuelPerJump.Origin == OriginDriveTable && drive != nil && drive.MaxFuelOneSource
	return r, missing
}

// candidate is one place a figure can come from; value is nil when that place
// does not give it.
type candidate struct {
	value  *float64
	origin FigureOrigin
}

// ownDriveInForce reports whether the route is plotted with the drive of the
// player's own ship. It is not when no ship is given; when a drive is named
// and the ship's is another or not known; when a typed fuel power or fuel
// multiplier differs from the ship's drive's; or when all three figures of a
// drive are typed and one differs from the ship's. A figure of the ship that
// is not known differs from nothing. A typed maximum fuel alone keeps the
// ship's drive, since engineering can change that figure.
func ownDriveInForce(typed TypedFigures, named *Drive, ship *PlayerShip) bool {
	if ship == nil {
		return false
	}
	drive := ship.Drive.Drive
	if named != nil && (drive == nil || drive.Name != named.Name) {
		return false
	}
	if drive != nil && (differs(typed.FuelPower, &drive.FuelPower) || differs(typed.FuelMultiplier, &drive.FuelMultiplier)) {
		return false
	}
	allTyped := typed.FuelPower != nil && typed.FuelMultiplier != nil && typed.MaxFuelPerJump != nil
	return !allTyped || !differs(typed.MaxFuelPerJump, ship.MaxFuelPerJump.Value)
}

// differs reports whether both figures are known and are not the same.
func differs(a, b *float64) bool { return a != nil && b != nil && *a != *b }

// shipInForce returns the figures of the player's ship that hold for the
// route: every one of ship when its own drive is in force; without the
// drive's figures when it is not; and none with no ship. A figure that does
// not hold is not known, with that reason.
func shipInForce(ship *PlayerShip, ownDrive bool) PlayerShip {
	if ship == nil {
		none := PlayerFigure{Reason: ReasonNoShipRead}
		return PlayerShip{
			Drive:       PlayerDrive{Reason: ReasonNoShipRead},
			UnladenMass: none, MainTank: none, OptimalMass: none, MaxFuelPerJump: none, BoosterBonus: none,
		}
	}
	s := *ship
	if !ownDrive {
		s.Drive = PlayerDrive{Reason: ReasonAnotherDrive}
		s.OptimalMass = PlayerFigure{Reason: ReasonAnotherDrive}
		s.MaxFuelPerJump = PlayerFigure{Reason: ReasonAnotherDrive}
		s.MaxFuelFromTable = false
	}
	return s
}
