package search_test

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The drives of these tests, with the figures of the game's.
var (
	drive5ASCO = search.Drive{Name: "5A SCO", FuelPower: 2.45, FuelMultiplier: 0.013, MaxFuelPerJump: 5.2, NeutronFactor: 4}
	drive6ASCO = search.Drive{Name: "6A SCO", FuelPower: 2.6, FuelMultiplier: 0.013, MaxFuelPerJump: 8.3, NeutronFactor: 4}
	drive8AMk2 = search.Drive{Name: "8A Mk II", FuelPower: 2.5025, FuelMultiplier: 0.011, MaxFuelPerJump: 6.8, NeutronFactor: 6}
	drive8A    = search.Drive{Name: "8A", FuelPower: 2.9, FuelMultiplier: 0.012, MaxFuelPerJump: 20.4, MaxFuelOneSource: true, NeutronFactor: 4}
)

func known(v float64) search.PlayerFigure { return search.PlayerFigure{Value: &v} }

func unknown(why search.FigureReason) search.PlayerFigure { return search.PlayerFigure{Reason: why} }

// shipS is the made-up ship S, flown, changed by each of changes.
func shipS(changes ...func(*search.PlayerShip)) *search.PlayerShip {
	drive := drive5ASCO
	s := &search.PlayerShip{
		Standing: search.ShipFlown, TypeName: "Made-up Ship", ID: ptr(uint64(7)),
		LoadoutAsOf:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Drive:          search.PlayerDrive{Drive: &drive},
		UnladenMass:    known(400),
		MainTank:       known(32),
		OptimalMass:    known(1800),
		MaxFuelPerJump: known(5.2), MaxFuelFromTable: true,
		BoosterBonus: known(10.5),
		Hold:         search.PlayerHold{Tonnes: ptr(16)},
		FuelScoop:    ptr(true),
	}
	for _, change := range changes {
		change(s)
	}
	return s
}

// The changes the cases make to S.
var (
	driveBought = func(s *search.PlayerShip) {
		s.OptimalMass, s.MaxFuelPerJump = unknown(search.ReasonChangedSinceLoadout), unknown(search.ReasonChangedSinceLoadout)
		s.MaxFuelFromTable = false
	}
	driveSold = func(s *search.PlayerShip) {
		driveBought(s)
		s.Drive = search.PlayerDrive{Reason: search.ReasonChangedSinceLoadout}
	}
	stored = func(s *search.PlayerShip) {
		s.Standing, s.Hold = search.ShipStored, search.PlayerHold{Reason: search.ReasonShipNotFlown}
	}
	holdNotWritten = func(s *search.PlayerShip) { s.Hold = search.PlayerHold{Reason: search.ReasonNotWrittenYet} }
	noLoadout      = func(s *search.PlayerShip) {
		stored(s)
		none := unknown(search.ReasonNoLoadout)
		s.Drive = search.PlayerDrive{Reason: search.ReasonNoLoadout}
		s.UnladenMass, s.MainTank, s.OptimalMass, s.MaxFuelPerJump, s.BoosterBonus = none, none, none, none, none
		s.MaxFuelFromTable, s.FuelScoop, s.LoadoutAsOf = false, nil, time.Time{}
	}
	boosterNotInTable = func(s *search.PlayerShip) { s.BoosterBonus = unknown(search.ReasonNotInTable) }
	driveNotInTable   = func(s *search.PlayerShip) {
		s.Drive = search.PlayerDrive{Reason: search.ReasonNotInTable}
		s.MaxFuelPerJump, s.MaxFuelFromTable = unknown(search.ReasonNotInTable), false
	}
	ownMaxFuel = func(s *search.PlayerShip) { s.MaxFuelPerJump, s.MaxFuelFromTable = known(5.72), false }
)

// standing is the ship of an id that gives no ship.
func standing(w search.ShipStanding) *search.PlayerShip { return &search.PlayerShip{Standing: w} }

// typedF is F, the typed figures of S22 to S27, changed by each of changes.
func typedF(changes ...func(*search.TypedFigures)) search.TypedFigures {
	f := search.TypedFigures{UnladenMass: ptr(300.0), MainTank: ptr(16.0), JumpRange: ptr(30.0)}
	for _, change := range changes {
		change(&f)
	}
	return f
}

// Shorthands for a figure with its origin.
func typed(v float64) search.SourcedFigure   { return search.SourcedFigure{v, search.OriginTyped} }
func ofShip(v float64) search.SourcedFigure  { return search.SourcedFigure{v, search.OriginShip} }
func ofTable(v float64) search.SourcedFigure { return search.SourcedFigure{v, search.OriginDriveTable} }
func workedOut(v float64) search.SourcedFigure {
	return search.SourcedFigure{v, search.OriginTypedRange}
}
func defaulted(v float64) search.SourcedFigure { return search.SourcedFigure{v, search.OriginDefault} }

// completeS is the complete ship of S1, changed by each of changes.
func completeS(maxRange, fullTank float64, changes ...func(*search.RouteShip)) search.RouteShip {
	r := search.RouteShip{
		Drive:       "5A SCO",
		UnladenMass: ofShip(400), MainTank: ofShip(32),
		FuelPower: ofTable(2.45), FuelMultiplier: ofTable(0.013), MaxFuelPerJump: ofTable(5.2), NeutronFactor: ofTable(4),
		BoosterBonus: ofShip(10.5), OptimalMass: ofShip(1800),
		Cargo:    search.SourcedCargo{Tonnes: 16, Origin: search.OriginShip},
		MaxRange: maxRange, FullTankRange: fullTank,
	}
	for _, change := range changes {
		change(&r)
	}
	return r
}

// completeF is the complete ship of S22, changed by each of changes.
func completeF(maxRange, fullTank float64, changes ...func(*search.RouteShip)) search.RouteShip {
	return completeS(maxRange, fullTank, append([]func(*search.RouteShip){func(r *search.RouteShip) {
		r.UnladenMass, r.MainTank = typed(300), typed(16)
		r.BoosterBonus, r.OptimalMass = defaulted(0), workedOut(793.671)
		r.Cargo = search.SourcedCargo{Origin: search.OriginDefault}
	}}, changes...)...)
}

// compareShips holds a complete ship to want: the origins, the names, the
// cargo and the marks exactly, and the figures to the decimals the cases give.
func compareShips(t *testing.T, got, want search.RouteShip) {
	t.Helper()
	round := func(r search.RouteShip) search.RouteShip {
		thousandth := func(v float64) float64 { return math.Round(v*1000) / 1000 }
		r.OptimalMass.Value = thousandth(r.OptimalMass.Value)
		r.MaxRange, r.FullTankRange = thousandth(r.MaxRange), thousandth(r.FullTankRange)
		return r
	}
	if got, want = round(got), round(want); got != want {
		t.Errorf("complete ship\n got %+v\nwant %+v", got, want)
	}
}

// faultsOf returns the faults of a refusal, and fails on any other error.
func faultsOf(t *testing.T, err error) []search.ShipFault {
	t.Helper()
	var refused *search.RouteShipError
	if !errors.As(err, &refused) {
		t.Fatalf("error = %v, want a *RouteShipError", err)
	}
	return refused.Faults
}

// missing is the refusal of figures that nothing gives, all for one reason.
func missing(why search.FigureReason, figures ...search.ShipFigure) []search.ShipFault {
	var faults []search.ShipFault
	for _, f := range figures {
		faults = append(faults, search.ShipFault{Kind: search.ShipFaultMissing, Figures: []search.ShipFigure{f}, Reason: why})
	}
	return faults
}

// TestCompleteRouteShip holds the rules to the cases S1 to S32 of the ship of
// a route, but for S31, which TestTypedFigureLimits holds: every figure with
// its origin, or every fault of the refusal.
func TestCompleteRouteShip(t *testing.T) {
	const either = search.FigureJumpRangeOrOptimalMass
	threeTyped := func(power, multiplier, maxFuel float64, changes ...func(*search.TypedFigures)) search.TypedFigures {
		f := search.TypedFigures{FuelPower: &power, FuelMultiplier: &multiplier, MaxFuelPerJump: &maxFuel}
		for _, change := range changes {
			change(&f)
		}
		return f
	}
	// The figures of the three typed ones, and the changes shared by cases.
	drivesTyped := func(r *search.RouteShip) {
		r.FuelPower.Origin, r.FuelMultiplier.Origin, r.MaxFuelPerJump.Origin = search.OriginTyped, search.OriginTyped, search.OriginTyped
	}
	unnamedDrive := func(r *search.RouteShip) {
		drivesTyped(r)
		r.Drive, r.NeutronFactor = "", defaulted(4)
	}
	with6A := func(r *search.RouteShip) {
		r.Drive = "6A SCO"
		r.FuelPower, r.FuelMultiplier, r.MaxFuelPerJump = ofTable(2.6), ofTable(0.013), ofTable(8.3)
		r.OptimalMass = workedOut(1174.628)
	}
	at40 := func(r *search.RouteShip) { r.OptimalMass = workedOut(1036.158) }
	emptyHold := func(why search.FigureReason) func(*search.RouteShip) {
		return func(r *search.RouteShip) { r.Cargo = search.SourcedCargo{Origin: search.OriginDefault, Reason: why} }
	}
	with8A := func(r *search.RouteShip) {
		r.Drive, r.MaxFuelOneSource = "8A", true
		r.FuelPower, r.FuelMultiplier, r.MaxFuelPerJump = ofTable(2.9), ofTable(0.012), ofTable(20.4)
	}

	tests := []struct {
		name   string
		typed  search.TypedFigures
		named  *search.Drive
		ship   *search.PlayerShip
		want   search.RouteShip
		faults []search.ShipFault // when refused
	}{
		{name: "S1 nothing typed", ship: shipS(), want: completeS(61.747, 56.851)},
		{name: "S2 range", typed: search.TypedFigures{JumpRange: ptr(40.0)}, ship: shipS(), want: completeS(40, 37.182, at40)},
		{name: "S3 range and optimal mass", typed: search.TypedFigures{JumpRange: ptr(40.0), OptimalMass: ptr(1000.0)}, ship: shipS(),
			faults: []search.ShipFault{{Kind: search.ShipFaultRangeAndOptimalMass, Figures: []search.ShipFigure{search.FigureJumpRange, search.FigureOptimalMass}}}},
		{name: "S4 own drive named", named: &drive5ASCO, ship: shipS(), want: completeS(61.747, 56.851)},
		{name: "S5 another drive named", named: &drive6ASCO, ship: shipS(), faults: missing(search.ReasonAnotherDrive, either)},
		{name: "S6 another drive named and range", typed: search.TypedFigures{JumpRange: ptr(45.0)}, named: &drive6ASCO, ship: shipS(),
			want: completeS(45, 41.943, with6A)},
		{name: "S7 Mk II drive and optimal mass", typed: search.TypedFigures{OptimalMass: ptr(4670.0)}, named: &drive8AMk2, ship: shipS(),
			want: completeS(160.216, 146.447, func(r *search.RouteShip) {
				r.Drive, r.NeutronFactor, r.OptimalMass = "8A Mk II", ofTable(6), typed(4670)
				r.FuelPower, r.FuelMultiplier, r.MaxFuelPerJump = ofTable(2.5025), ofTable(0.011), ofTable(6.8)
			})},
		{name: "S8 maximum fuel alone", typed: search.TypedFigures{MaxFuelPerJump: ptr(5.72)}, ship: shipS(),
			want: completeS(63.712, 58.690, func(r *search.RouteShip) { r.MaxFuelPerJump = typed(5.72) })},
		{name: "S9 fuel power alone", typed: search.TypedFigures{FuelPower: ptr(2.6)}, ship: shipS(),
			faults: missing(search.ReasonAnotherDrive, search.FigureFuelMultiplier, search.FigureMaxFuelPerJump, either)},
		{name: "S10 three figures of another drive", typed: threeTyped(2.6, 0.013, 8.3), ship: shipS(),
			faults: missing(search.ReasonAnotherDrive, either)},
		{name: "S11 three figures of another drive and range",
			typed: threeTyped(2.6, 0.013, 8.3, func(f *search.TypedFigures) { f.JumpRange = ptr(45.0) }), ship: shipS(),
			want: completeS(45, 41.943, with6A, unnamedDrive)},
		{name: "S12 three figures of the own drive", typed: threeTyped(2.45, 0.013, 5.2), ship: shipS(),
			want: completeS(61.747, 56.851, drivesTyped)},
		{name: "S13 three figures, the maximum fuel another", typed: threeTyped(2.45, 0.013, 5), ship: shipS(),
			faults: missing(search.ReasonAnotherDrive, either)},
		{name: "S14 drive bought", ship: shipS(driveBought),
			faults: missing(search.ReasonChangedSinceLoadout, search.FigureMaxFuelPerJump, either)},
		{name: "S15 drive bought and range", typed: search.TypedFigures{JumpRange: ptr(40.0)}, ship: shipS(driveBought),
			faults: missing(search.ReasonChangedSinceLoadout, search.FigureMaxFuelPerJump)},
		{name: "S16 drive bought, named, and range", typed: search.TypedFigures{JumpRange: ptr(40.0)}, named: &drive5ASCO, ship: shipS(driveBought),
			want: completeS(40, 37.182, at40)},
		{name: "S17 no drive held, one named, and range", typed: search.TypedFigures{JumpRange: ptr(40.0)}, named: &drive5ASCO, ship: shipS(driveSold),
			want: completeS(40, 37.182, at40)},
		{name: "S18 range of the booster alone", typed: search.TypedFigures{JumpRange: ptr(10.5)}, ship: shipS(),
			faults: []search.ShipFault{{Kind: search.ShipFaultRangeWithinBooster, Figures: []search.ShipFigure{search.FigureJumpRange, search.FigureBoosterBonus}, Value: 10.5}}},
		{name: "S19 no booster", typed: search.TypedFigures{BoosterBonus: ptr(0.0)}, ship: shipS(),
			want: completeS(51.247, 46.351, func(r *search.RouteShip) { r.BoosterBonus = typed(0) })},
		{name: "S20 no cargo", typed: search.TypedFigures{Cargo: ptr(0)}, ship: shipS(),
			want: completeS(61.747, 58.568, func(r *search.RouteShip) { r.Cargo = search.SourcedCargo{Origin: search.OriginTyped} })},
		{name: "S21 in storage", ship: shipS(stored), want: completeS(61.747, 58.568, emptyHold(search.ReasonShipNotFlown))},
		{name: "S21 hold not written yet", ship: shipS(holdNotWritten), want: completeS(61.747, 58.568, emptyHold(search.ReasonNotWrittenYet))},
		{name: "S22 no ship, a drive named", typed: typedF(), named: &drive5ASCO, want: completeF(30, 28.975)},
		{name: "S23 no ship, three figures of a drive", typed: threeTyped(2.45, 0.013, 5.2, func(f *search.TypedFigures) {
			f.UnladenMass, f.MainTank, f.JumpRange = ptr(300.0), ptr(16.0), ptr(30.0)
		}), want: completeF(30, 28.975, unnamedDrive)},
		{name: "S24 no ship and no tank", typed: typedF(func(f *search.TypedFigures) { f.MainTank = nil }), named: &drive5ASCO,
			faults: missing(search.ReasonNoShipRead, search.FigureMainTank)},
		{name: "S25 the ship of an id", typed: typedF(), named: &drive5ASCO, ship: shipS(),
			want: completeF(30, 28.426, func(r *search.RouteShip) {
				r.BoosterBonus, r.OptimalMass = ofShip(10.5), workedOut(515.886)
				r.Cargo = search.SourcedCargo{Tonnes: 16, Origin: search.OriginShip}
			})},
		{name: "S26 no loadout held", typed: typedF(), named: &drive5ASCO, ship: shipS(noLoadout),
			faults: missing(search.ReasonNoLoadout, search.FigureBoosterBonus)},
		{name: "S26 no loadout held, a booster typed", typed: typedF(func(f *search.TypedFigures) { f.BoosterBonus = ptr(0.0) }), named: &drive5ASCO, ship: shipS(noLoadout),
			want: completeF(30, 28.975, emptyHold(search.ReasonShipNotFlown), func(r *search.RouteShip) { r.BoosterBonus = typed(0) })},
		{name: "S27 not the player's", typed: typedF(), named: &drive5ASCO, ship: standing(search.ShipNotThePlayers),
			faults: []search.ShipFault{{Kind: search.ShipFaultNotThePlayers}}},
		{name: "S27 cannot be told", typed: typedF(), named: &drive5ASCO, ship: standing(search.ShipCannotBeTold),
			faults: []search.ShipFault{{Kind: search.ShipFaultCannotBeTold}}},
		{name: "S28 one source", typed: search.TypedFigures{JumpRange: ptr(40.0)}, named: &drive8A, ship: shipS(),
			want: completeS(40, 38.183, with8A, func(r *search.RouteShip) { r.OptimalMass = workedOut(953.975) })},
		{name: "S28 one source, a maximum fuel typed", typed: search.TypedFigures{JumpRange: ptr(40.0), MaxFuelPerJump: ptr(20.4)}, named: &drive8A, ship: shipS(),
			want: completeS(40, 38.183, with8A, func(r *search.RouteShip) {
				r.OptimalMass, r.MaxFuelPerJump, r.MaxFuelOneSource = workedOut(953.975), typed(20.4), false
			})},
		{name: "S29 booster not in the table", ship: shipS(boosterNotInTable), faults: missing(search.ReasonNotInTable, search.FigureBoosterBonus)},
		{name: "S29 booster not in the table, one typed", typed: search.TypedFigures{BoosterBonus: ptr(10.5)}, ship: shipS(boosterNotInTable),
			want: completeS(61.747, 56.851, func(r *search.RouteShip) { r.BoosterBonus = typed(10.5) })},
		{name: "S30 drive not in the table", ship: shipS(driveNotInTable),
			faults: missing(search.ReasonNotInTable, search.FigureFuelPower, search.FigureFuelMultiplier, search.FigureMaxFuelPerJump, search.FigureNeutronFactor)},
		{name: "S30 drive not in the table, its figures typed",
			typed: threeTyped(2.45, 0.013, 5.2, func(f *search.TypedFigures) { f.NeutronFactor = ptr(4.0) }), ship: shipS(driveNotInTable),
			want: completeS(61.747, 56.851, drivesTyped, func(r *search.RouteShip) { r.Drive, r.NeutronFactor = "", typed(4) })},
		{name: "S32 a maximum fuel of the drive's own", named: &drive5ASCO, ship: shipS(ownMaxFuel),
			want: completeS(63.712, 58.690, func(r *search.RouteShip) { r.MaxFuelPerJump = ofShip(5.72) })},

		// Cases beyond the numbered ones. The first four hold a typed figure
		// before the one it competes with, of the ship or of a drive.
		{name: "optimal mass alone", typed: search.TypedFigures{OptimalMass: ptr(1000.0)}, ship: shipS(),
			want: completeS(38.971, 36.251, func(r *search.RouteShip) { r.OptimalMass = typed(1000) })},
		{name: "neutron factor alone", typed: search.TypedFigures{NeutronFactor: ptr(6.0)}, ship: shipS(),
			want: completeS(61.747, 56.851, func(r *search.RouteShip) { r.NeutronFactor = typed(6) })},
		{name: "a drive named, its constants typed as others", typed: typedF(func(f *search.TypedFigures) {
			f.FuelPower, f.FuelMultiplier, f.NeutronFactor = ptr(2.6), ptr(0.012), ptr(6.0)
		}), named: &drive5ASCO, want: completeF(30, 28.975, func(r *search.RouteShip) {
			// The drive keeps its name, and gives the maximum fuel.
			r.Drive, r.OptimalMass = "5A SCO", workedOut(886.224)
			r.FuelPower, r.FuelMultiplier, r.NeutronFactor = typed(2.6), typed(0.012), typed(6)
		})},
		{name: "own drive named, another fuel power typed", typed: search.TypedFigures{FuelPower: ptr(2.6)}, named: &drive5ASCO, ship: shipS(),
			faults: missing(search.ReasonAnotherDrive, either)},
		{name: "the own drive rests on one source", ship: shipS(func(s *search.PlayerShip) {
			drive := drive5ASCO
			drive.MaxFuelOneSource = true
			s.Drive.Drive = &drive
		}), want: completeS(61.747, 56.851, func(r *search.RouteShip) { r.MaxFuelOneSource = true })},
		{name: "a maximum fuel of the drive's own rests on no table", ship: shipS(ownMaxFuel, func(s *search.PlayerShip) {
			drive := drive5ASCO
			drive.MaxFuelOneSource = true
			s.Drive.Drive = &drive
		}), want: completeS(63.712, 58.690, func(r *search.RouteShip) { r.MaxFuelPerJump = ofShip(5.72) })},
		{name: "fuel multiplier alone", typed: search.TypedFigures{FuelMultiplier: ptr(0.012)}, ship: shipS(),
			faults: missing(search.ReasonAnotherDrive, search.FigureFuelPower, search.FigureMaxFuelPerJump, either)},
		{name: "no drive held", ship: shipS(driveSold),
			faults: missing(search.ReasonChangedSinceLoadout, search.FigureFuelPower, search.FigureFuelMultiplier,
				search.FigureMaxFuelPerJump, search.FigureNeutronFactor, either)},
		{name: "no loadout held, nothing typed", ship: shipS(noLoadout),
			faults: missing(search.ReasonNoLoadout, search.FigureUnladenMass, search.FigureMainTank, search.FigureFuelPower,
				search.FigureFuelMultiplier, search.FigureMaxFuelPerJump, search.FigureNeutronFactor, search.FigureBoosterBonus, either)},
		{name: "no ship, nothing typed",
			faults: missing(search.ReasonNoShipRead, search.FigureUnladenMass, search.FigureMainTank, search.FigureFuelPower,
				search.FigureFuelMultiplier, search.FigureMaxFuelPerJump, either)},
		{name: "a wrong figure before the ship", typed: search.TypedFigures{Cargo: ptr(-1)}, ship: standing(search.ShipCannotBeTold),
			faults: []search.ShipFault{{Kind: search.ShipFaultBelowMin, Figures: []search.ShipFigure{search.FigureCargo}, Value: -1}}},
		{name: "a missing figure before the booster's range", typed: search.TypedFigures{JumpRange: ptr(5.0)}, ship: shipS(driveBought),
			faults: missing(search.ReasonChangedSinceLoadout, search.FigureMaxFuelPerJump)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := search.CompleteRouteShip(tc.typed, tc.named, tc.ship)
			if tc.faults != nil {
				if faults := faultsOf(t, err); !reflect.DeepEqual(faults, tc.faults) {
					t.Errorf("faults = %+v, want %+v", faults, tc.faults)
				}
				if got != (search.RouteShip{}) {
					t.Errorf("a refusal came with a ship: %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			compareShips(t, got, tc.want)
		})
	}
}

// TestCompleteRouteShipKeepsItsInput checks that the ship and the drive given
// are not changed, since a caller may hold on to them.
func TestCompleteRouteShipKeepsItsInput(t *testing.T) {
	ship, named := shipS(), drive6ASCO
	if _, err := search.CompleteRouteShip(search.TypedFigures{JumpRange: ptr(45.0)}, &named, ship); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ship, shipS()) || named != drive6ASCO {
		t.Errorf("the input changed: %+v, %+v", ship, named)
	}
}

// TestUnusableShipIsNoRefusal checks that a drive with no figures, which only
// a bug of the caller hands over, gives an error and never a range.
func TestUnusableShipIsNoRefusal(t *testing.T) {
	for name, f := range map[string]search.TypedFigures{
		"range":        typedF(),
		"optimal mass": typedF(func(f *search.TypedFigures) { f.JumpRange, f.OptimalMass = nil, ptr(1000.0) }),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := search.CompleteRouteShip(f, &search.Drive{Name: "empty"}, nil)
			var refused *search.RouteShipError
			if err == nil || errors.As(err, &refused) || got != (search.RouteShip{}) {
				t.Errorf("got %+v, %v, want no ship and an error that is no refusal", got, err)
			}
		})
	}
}

// typedFigure is one typed figure of the tests: its limits, as the owner's
// rules give them, and how it is set.
type typedFigure struct {
	figure      search.ShipFigure
	least, most float64
	set         func(*search.TypedFigures, float64)
	whole       bool // it is a whole number, so never NaN or infinite
	usable      float64
}

func typedFigureList() []typedFigure {
	return []typedFigure{
		{search.FigureUnladenMass, 1, 100000, func(f *search.TypedFigures, v float64) { f.UnladenMass = &v }, false, 300},
		{search.FigureMainTank, 0.1, 10000, func(f *search.TypedFigures, v float64) { f.MainTank = &v }, false, 16},
		{search.FigureFuelPower, 1, 5, func(f *search.TypedFigures, v float64) { f.FuelPower = &v }, false, 2.45},
		{search.FigureFuelMultiplier, 0.001, 0.1, func(f *search.TypedFigures, v float64) { f.FuelMultiplier = &v }, false, 0.013},
		{search.FigureMaxFuelPerJump, 0.1, 1000, func(f *search.TypedFigures, v float64) { f.MaxFuelPerJump = &v }, false, 5.2},
		{search.FigureNeutronFactor, 1, 10, func(f *search.TypedFigures, v float64) { f.NeutronFactor = &v }, false, 4},
		{search.FigureBoosterBonus, 0, 100, func(f *search.TypedFigures, v float64) { f.BoosterBonus = &v }, false, 10.5},
		{search.FigureCargo, 0, 100000, func(f *search.TypedFigures, v float64) { n := int(v); f.Cargo = &n }, true, 16},
		{search.FigureOptimalMass, 1, 1000000, func(f *search.TypedFigures, v float64) { f.OptimalMass = &v }, false, 1000},
		{search.FigureJumpRange, 1, 1000, func(f *search.TypedFigures, v float64) { f.JumpRange = &v }, false, 30},
	}
}

// TestTypedFigureLimits is case S31: each figure below its limit, above it,
// not a number and infinite is refused, by both functions alike and naming
// it, and each limit itself is taken.
func TestTypedFigureLimits(t *testing.T) {
	refused := func(t *testing.T, f search.TypedFigures, want ...search.ShipFault) {
		t.Helper()
		for _, byID := range []bool{false, true} {
			needed, err := search.NeedsPlayerShip(f, nil, byID)
			if faults := faultsOf(t, err); !sameFaults(faults, want) || needed {
				t.Errorf("NeedsPlayerShip: %v, faults %+v, want %+v", needed, faults, want)
			}
		}
		_, err := search.CompleteRouteShip(f, nil, shipS())
		if faults := faultsOf(t, err); !sameFaults(faults, want) {
			t.Errorf("CompleteRouteShip: faults %+v, want %+v", faults, want)
		}
	}
	fault := func(kind search.ShipFaultKind, figure search.ShipFigure, v float64) search.ShipFault {
		return search.ShipFault{Kind: kind, Figures: []search.ShipFigure{figure}, Value: v}
	}
	for _, tf := range typedFigureList() {
		below, above := math.Nextafter(tf.least, math.Inf(-1)), math.Nextafter(tf.most, math.Inf(1))
		if tf.whole {
			below, above = tf.least-1, tf.most+1
		}
		bad := []struct {
			name string
			v    float64
			kind search.ShipFaultKind
		}{
			{"below", below, search.ShipFaultBelowMin},
			{"negative", -5, search.ShipFaultBelowMin},
			{"above", above, search.ShipFaultAboveMax},
			{"not a number", math.NaN(), search.ShipFaultNotFinite},
			{"infinite", math.Inf(1), search.ShipFaultNotFinite},
			{"minus infinite", math.Inf(-1), search.ShipFaultNotFinite},
		}
		if tf.whole {
			bad = bad[:3]
		}
		for _, b := range bad {
			t.Run(fmt.Sprintf("S31 %s %s", tf.figure, b.name), func(t *testing.T) {
				var f search.TypedFigures
				tf.set(&f, b.v)
				refused(t, f, fault(b.kind, tf.figure, b.v))
			})
		}
		for _, v := range []float64{tf.least, tf.most} {
			t.Run(fmt.Sprintf("S31 %s takes %g", tf.figure, v), func(t *testing.T) {
				var f search.TypedFigures
				tf.set(&f, v)
				if _, err := search.NeedsPlayerShip(f, nil, false); err != nil {
					t.Errorf("refused: %v", err)
				}
			})
		}
	}
	t.Run("S31 two at once", func(t *testing.T) {
		refused(t, search.TypedFigures{UnladenMass: ptr(0.5), Cargo: ptr(100001)},
			fault(search.ShipFaultBelowMin, search.FigureUnladenMass, 0.5), fault(search.ShipFaultAboveMax, search.FigureCargo, 100001))
	})
	pair := search.ShipFault{Kind: search.ShipFaultRangeAndOptimalMass, Figures: []search.ShipFigure{search.FigureJumpRange, search.FigureOptimalMass}}
	t.Run("S3 range and optimal mass", func(t *testing.T) {
		refused(t, search.TypedFigures{JumpRange: ptr(40.0), OptimalMass: ptr(1000.0)}, pair)
	})
	t.Run("range and optimal mass, one outside its limits", func(t *testing.T) {
		refused(t, search.TypedFigures{JumpRange: ptr(1001.0), OptimalMass: ptr(1000.0)},
			fault(search.ShipFaultAboveMax, search.FigureJumpRange, 1001), pair)
	})
}

// sameFaults compares faults, a NaN being equal to a NaN.
func sameFaults(a, b []search.ShipFault) bool {
	return slices.EqualFunc(a, b, func(x, y search.ShipFault) bool {
		if math.IsNaN(x.Value) && math.IsNaN(y.Value) {
			x.Value, y.Value = 0, 0
		}
		return reflect.DeepEqual(x, y)
	})
}

// TestNeedsPlayerShip holds the question to the cases that turn on it.
func TestNeedsPlayerShip(t *testing.T) {
	for _, tc := range []struct {
		name  string
		typed search.TypedFigures
		named *search.Drive
		byID  bool
		want  bool
	}{
		{"nothing given", search.TypedFigures{}, nil, false, true},
		{"S22 every needed figure given", typedF(), &drive5ASCO, false, false},
		{"S24 no tank", typedF(func(f *search.TypedFigures) { f.MainTank = nil }), &drive5ASCO, false, true},
		{"S25 a ship named by its id", typedF(), &drive5ASCO, true, true},
		{"no drive", typedF(), nil, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := search.NeedsPlayerShip(tc.typed, tc.named, tc.byID)
			if err != nil || got != tc.want {
				t.Errorf("NeedsPlayerShip = %v, %v, want %v", got, err, tc.want)
			}
		})
	}
}

// TestNeedAgreesWithTheRefusal walks every set of the typed figures that does
// not hold both a jump range and an optimal mass, with a drive named and with
// none. For each, no ship is needed exactly when completing the ship without
// one names nothing missing, and what it names is what the rule, written here
// a second time, says is needed and not given.
func TestNeedAgreesWithTheRefusal(t *testing.T) {
	figures := typedFigureList()
	sets, notNeeded := 0, 0
	for set := range 1 << len(figures) {
		var f search.TypedFigures
		given := map[search.ShipFigure]bool{}
		for i, tf := range figures {
			if set&(1<<i) != 0 {
				tf.set(&f, tf.usable)
				given[tf.figure] = true
			}
		}
		if given[search.FigureJumpRange] && given[search.FigureOptimalMass] {
			continue
		}
		for _, named := range []*search.Drive{nil, &drive5ASCO} {
			sets++
			var want []search.ShipFigure
			for _, figure := range []search.ShipFigure{search.FigureUnladenMass, search.FigureMainTank} {
				if !given[figure] {
					want = append(want, figure)
				}
			}
			for _, figure := range []search.ShipFigure{search.FigureFuelPower, search.FigureFuelMultiplier, search.FigureMaxFuelPerJump} {
				if !given[figure] && named == nil {
					want = append(want, figure)
				}
			}
			if !given[search.FigureJumpRange] && !given[search.FigureOptimalMass] {
				want = append(want, search.FigureJumpRangeOrOptimalMass)
			}

			needed, err := search.NeedsPlayerShip(f, named, false)
			if err != nil {
				t.Fatalf("typed %v: %v", given, err)
			}
			if needed != (len(want) > 0) {
				t.Errorf("typed %v, drive named %v: needed = %v, want %v", given, named != nil, needed, want)
			}
			if !needed {
				notNeeded++
			}
			_, err = search.CompleteRouteShip(f, named, nil)
			if len(want) == 0 {
				if err != nil {
					t.Errorf("typed %v, drive named %v: refused: %v", given, named != nil, err)
				}
				continue
			}
			if faults := faultsOf(t, err); !reflect.DeepEqual(faults, missing(search.ReasonNoShipRead, want...)) {
				t.Errorf("typed %v, drive named %v: faults %+v, want %v missing", given, named != nil, faults, want)
			}
			if byID, err := search.NeedsPlayerShip(f, named, true); !byID || err != nil {
				t.Errorf("typed %v with an id: needed = %v, %v, want true", given, byID, err)
			}
		}
	}
	// 2^10 sets less the 2^8 with both, twice; and the sets that need none
	// are both there.
	if sets != 1536 || notNeeded == 0 || notNeeded == sets {
		t.Errorf("walked %d sets, %d of them needing no ship", sets, notNeeded)
	}
}

// TestTypedRangeIsTheMaxRange checks that a typed jump range comes back as the
// MAX range that results, over a grid that holds tanks smaller than one jump's
// fuel, and that cargo and a fuller tank never raise it.
func TestTypedRangeIsTheMaxRange(t *testing.T) {
	smallTanks := 0
	for _, mass := range []float64{1, 60, 400, 2500, 100000} {
		for _, tank := range []float64{0.1, 2, 16, 128, 10000} {
			for _, bonus := range []float64{0, 4, 10.5, 100} {
				for _, drive := range []search.Drive{drive5ASCO, drive6ASCO, drive8AMk2, drive8A} {
					if tank < drive.MaxFuelPerJump {
						smallTanks++
					}
					for _, over := range []float64{1, 25.5, 900} {
						want := bonus + over
						got, err := search.CompleteRouteShip(search.TypedFigures{
							UnladenMass: &mass, MainTank: &tank, BoosterBonus: &bonus, JumpRange: &want, Cargo: ptr(8),
						}, &drive, nil)
						if err != nil {
							t.Fatalf("%s, %g t, tank %g t, bonus %g, range %g: %v", drive.Name, mass, tank, bonus, want, err)
						}
						if math.Abs(got.MaxRange-want) > want*1e-9 || got.FullTankRange >= got.MaxRange {
							t.Errorf("%s, %g t, tank %g t, bonus %g, range %g: ranges %g and %g",
								drive.Name, mass, tank, bonus, want, got.MaxRange, got.FullTankRange)
						}
					}
				}
			}
		}
	}
	if smallTanks == 0 {
		t.Error("the grid holds no tank smaller than one jump's fuel")
	}
}

// TestPlayerShipHasNoNameField holds the texts a PlayerShip can carry to the
// ones listed, so that the name or the ident of a ship, which are never sent
// to a source, cannot join them unseen.
func TestPlayerShipHasNoNameField(t *testing.T) {
	var texts []string
	var walk func(path string, typ reflect.Type)
	walk = func(path string, typ reflect.Type) {
		switch {
		case typ.Kind() == reflect.Pointer:
			walk(path, typ.Elem())
		case typ == reflect.TypeFor[time.Time](), typ == reflect.TypeFor[search.FigureReason](), typ == reflect.TypeFor[search.ShipStanding]():
		case typ.Kind() == reflect.Struct:
			for i := range typ.NumField() {
				walk(path+"."+typ.Field(i).Name, typ.Field(i).Type)
			}
		case typ.Kind() == reflect.Bool, typ.Kind() == reflect.Float64, typ.Kind() == reflect.Int, typ.Kind() == reflect.Uint64:
		default:
			texts = append(texts, path)
		}
	}
	walk("PlayerShip", reflect.TypeFor[search.PlayerShip]())
	if want := []string{"PlayerShip.TypeName", "PlayerShip.Drive.Drive.Name"}; !slices.Equal(texts, want) {
		t.Errorf("a player's ship carries the texts %q, want %q", texts, want)
	}
}

// TestRouteShipClosedSets pins the closed sets of a route's ship. The words
// for each value live in searchtools.
func TestRouteShipClosedSets(t *testing.T) {
	t.Run("ShipStanding", func(t *testing.T) {
		closedSet(t, search.AllShipStandings, []string{"flown", "stored", "not_the_players", "cannot_be_told"})
	})
	t.Run("FigureReason", func(t *testing.T) {
		closedSet(t, search.AllFigureReasons, []string{
			"no_loadout", "no_loadout_in_look_back", "not_written_yet", "changed_since_loadout",
			"not_given_by_loadout", "not_in_table", "ship_not_flown", "no_ship_read", "another_drive",
		})
	})
	t.Run("ShipFigure", func(t *testing.T) {
		closedSet(t, search.AllShipFigures, []string{
			"unladen_mass", "main_tank", "fuel_power", "fuel_multiplier", "max_fuel_per_jump",
			"neutron_factor", "booster_bonus", "cargo", "optimal_mass", "jump_range", "jump_range_or_optimal_mass",
		})
	})
	t.Run("FigureOrigin", func(t *testing.T) {
		closedSet(t, search.AllFigureOrigins, []string{"typed", "ship", "drive_table", "typed_range", "default"})
	})
	t.Run("ShipFaultKind", func(t *testing.T) {
		closedSet(t, search.AllShipFaultKinds, []string{
			"not_finite", "below_min", "above_max", "range_and_optimal_mass",
			"not_the_players_ship", "ship_cannot_be_told", "missing", "range_within_booster",
		})
	})
}

// TestRouteShipErrorText checks that the text for the log names every fault,
// its figures and its reason.
func TestRouteShipErrorText(t *testing.T) {
	_, err := search.CompleteRouteShip(search.TypedFigures{FuelPower: ptr(2.6)}, nil, shipS())
	if err == nil {
		t.Fatal("not refused")
	}
	for _, part := range []string{"missing fuel_multiplier (another_drive)", "missing max_fuel_per_jump", "missing jump_range_or_optimal_mass"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("Error() = %q, want it to contain %q", err, part)
		}
	}
}

// TestRouteShipLimits holds the limits of the typed figures to the owner's
// rules. TestTypedFigureLimits holds that each figure is held to its own.
func TestRouteShipLimits(t *testing.T) {
	got := [][2]float64{
		{search.MinUnladenMassT, search.MaxUnladenMassT}, {search.MinMainTankT, search.MaxMainTankT},
		{search.MinFuelPower, search.MaxFuelPower}, {search.MinFuelMultiplier, search.MaxFuelMultiplier},
		{search.MinFuelPerJumpT, search.MaxFuelPerJumpT}, {search.MinNeutronFactor, search.MaxNeutronFactor},
		{search.MinBoosterBonusLY, search.MaxBoosterBonusLY}, {search.MinCargoT, search.MaxCargoT},
		{search.MinOptimalMassT, search.MaxOptimalMassT}, {search.MinJumpRangeLY, search.MaxJumpRangeLY},
	}
	for i, tf := range typedFigureList() {
		if want := [2]float64{tf.least, tf.most}; got[i] != want {
			t.Errorf("the limits of %s are %v, want %v", tf.figure, got[i], want)
		}
	}
	if search.DefaultNeutronFactor != 4 {
		t.Errorf("DefaultNeutronFactor = %d, want 4", search.DefaultNeutronFactor)
	}
}
