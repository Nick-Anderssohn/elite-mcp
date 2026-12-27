package commander

import (
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/jumprange"
)

// What a jump of one of the player's ships depends on: its masses and main
// tank, the drive, its optimal mass and maximum fuel per jump, the Guardian
// FSD booster's bonus, the tonnes in the hold, and whether it has a fuel
// scoop. Each figure is known, or not known with a reason. The rules:
//
//   - A figure that is not known stays so. No stock figure takes the place of
//     one a change left unknown: a route plotted on a guessed drive can
//     strand the player.
//   - The unladen mass and the main tank are the last loadout line's, also
//     after a module change, whose time is given beside them.
//   - The optimal mass is the drive's own modified value, from the loadout
//     line or a later roll. A drive whose values are known and hold none has
//     the one the loadout line's jump range contains, worked out when the line
//     is applied, from that line alone, since later module lines overwrite
//     the slots it was written with. It holds while that drive is in its slot
//     and no roll has touched it. The game writes no loadout line after a
//     roll, so nothing else gives it.
//   - The maximum fuel per jump is the drive's own modified value. A drive
//     whose values are known and hold none has gamedata's stock figure.
//   - The booster's bonus is gamedata's for the booster now held: 0 with none,
//     and 0 for one the loadout line gave as switched off, wherever a swap has
//     moved it since.
//   - The hold is followed for the ship flown alone, and is what cargo.go
//     gives.
//
// The formula itself is jumprange's.

// JumpReason says why a figure a jump depends on is not known. It is a closed
// list; the zero value is none of them.
type JumpReason string

// The reasons.
const (
	// JumpNoLoadout is a ship whose loadout no journal file on this PC
	// holds, a ship flown that no file names among them.
	JumpNoLoadout JumpReason = "no_loadout"
	// JumpNoLoadoutInLookBack is a ship whose loadout no journal file of the
	// last LookBack holds.
	JumpNoLoadoutInLookBack JumpReason = "no_loadout_in_look_back"
	// JumpNotWrittenYet is a value the game has not written yet: the loadout
	// of a ship just switched to or of a login still arriving, or the hold.
	JumpNotWrittenYet JumpReason = "not_written_yet"
	// JumpChangedSinceLoadout is a figure that a change of the drive since the
	// game's last loadout line leaves unknown. The game's next loadout line
	// gives it.
	JumpChangedSinceLoadout JumpReason = "changed_since_loadout"
	// JumpNotGivenByLoadout is a figure the ship's loadout line does not
	// give, and an optimal mass that cannot be worked out of what it gives.
	JumpNotGivenByLoadout JumpReason = "not_given_by_loadout"
	// JumpNotInTable is a figure of a drive or a booster whose code gamedata's
	// table lacks, and an optimal mass that cannot be worked out without one.
	JumpNotInTable JumpReason = "not_in_table"
	// JumpShipNotFlown is the hold of a ship in storage: the journal follows
	// the hold of the ship flown alone.
	JumpShipNotFlown JumpReason = "ship_not_flown"
)

// AllJumpReasons returns the closed list of reasons. Each call returns a new
// slice.
func AllJumpReasons() []JumpReason {
	return []JumpReason{
		JumpNoLoadout, JumpNoLoadoutInLookBack, JumpNotWrittenYet, JumpChangedSinceLoadout,
		JumpNotGivenByLoadout, JumpNotInTable, JumpShipNotFlown,
	}
}

// JumpFigure is one figure a jump depends on: its value, or, when that is not
// given, why.
type JumpFigure struct {
	Value  Opt[float64]
	Reason JumpReason // set exactly when Value is not given
}

// jumpKnown is a figure that is known.
func jumpKnown(v float64) JumpFigure { return JumpFigure{Value: Some(v)} }

// jumpUnknown is a figure that is not known.
func jumpUnknown(why JumpReason) JumpFigure { return JumpFigure{Reason: why} }

// JumpDrive is the frame shift drive fitted, as its row of gamedata's table,
// or, when that is not given, why.
type JumpDrive struct {
	Row    Opt[gamedata.FrameShiftDrive]
	Reason JumpReason // set exactly when Row is not given
}

// JumpFigures are the figures of a jump that a ship's loadout gives. Masses
// and fuel are in tonnes.
type JumpFigures struct {
	// AsOf is the time of the game's last loadout line for the ship, zero when
	// none is held.
	AsOf time.Time
	// ModulesChangedAt is the time of the latest module line after it, zero
	// when none was. UnladenMass and MainTank are then older than the modules.
	ModulesChangedAt time.Time
	Drive            JumpDrive
	UnladenMass      JumpFigure
	MainTank         JumpFigure
	OptimalMass      JumpFigure
	MaxFuelPerJump   JumpFigure
	// MaxFuelFromTable says that MaxFuelPerJump is the stock figure of the
	// drive's row, and not the drive's own modified value.
	MaxFuelFromTable bool
	// BoosterBonus is what the Guardian FSD booster adds to every jump, in
	// light years: 0 with none.
	BoosterBonus JumpFigure
	// FuelScoop says whether a fuel scoop is fitted. It is not given when none
	// is seen and a module, not a cosmetic one, has a code no table holds, when
	// no module is held, and with no loadout.
	FuelScoop Opt[bool]
}

// JumpHold is what the ship's hold holds, or, when that is not given, why.
type JumpHold struct {
	Tonnes Opt[int]
	AsOf   time.Time  // the time of the file or the line it came from
	Reason JumpReason // set exactly when Tonnes is not given
}

// The drive's slot, and the labels of its two figures among the modified
// values, in normal form.
const (
	driveSlot        = "frameshiftdrive"
	optimalMassLabel = "fsdoptimalmass"
	maxFuelLabel     = "maxfuelperjump"
)

// The kinds of module of a Guardian FSD booster and of a fuel scoop in
// gamedata's module table.
const (
	fsdBooster gamedata.ModuleGroup = "guardian_fsd_booster"
	fuelScoop  gamedata.ModuleGroup = "fuel_scoop"
)

// JumpFiguresOf returns the figures of a jump that the loadout held for a ship
// of the current commander gives, flown or not; ok is false when none is held.
// Tracker.JumpShip gives the same. A replay reads it after each event.
func (s *State) JumpFiguresOf(id ShipID) (f JumpFigures, ok bool) {
	l := s.heldFor(id)
	if l == nil {
		return JumpFigures{}, false
	}
	return l.jumpFigures(), true
}

// noJumpFigures are the figures of a ship whose loadout is not held.
func noJumpFigures(why JumpReason) JumpFigures {
	none := jumpUnknown(why)
	return JumpFigures{
		Drive:       JumpDrive{Reason: why},
		UnladenMass: none, MainTank: none, OptimalMass: none, MaxFuelPerJump: none, BoosterBonus: none,
	}
}

// jumpFigures works the figures out of the loadout as it is held now.
func (l *heldLoadout) jumpFigures() JumpFigures {
	f := JumpFigures{
		AsOf:             l.at,
		ModulesChangedAt: l.changedAt,
		Drive:            l.driveRow(),
		UnladenMass:      ofTheLine(l.figures.UnladenMass),
		MainTank:         ofTheLine(l.figures.FuelMain),
		OptimalMass:      l.optimalMass(),
		BoosterBonus:     l.boosterBonus(),
		FuelScoop:        l.hasFuelScoop(),
	}
	f.MaxFuelPerJump, f.MaxFuelFromTable = l.maxFuel()
	return f
}

// ofTheLine is a figure as the loadout line gave it. No mass and no tank is 0
// or less, so such a figure is none.
func ofTheLine(v Opt[float64]) JumpFigure {
	if !v.Given || v.Value <= 0 {
		return jumpUnknown(JumpNotGivenByLoadout)
	}
	return jumpKnown(v.Value)
}

// drive returns the module in the drive's slot; ok is false when it is empty.
func (l *heldLoadout) drive() (f Fitted, ok bool) {
	i := l.find(driveSlot)
	if i < 0 {
		return Fitted{}, false
	}
	return l.slots[i], true
}

// driveUnknown is why a figure of the drive that the loadout held does not
// give is not known: a change since the line, or else the line itself.
func (l *heldLoadout) driveUnknown() JumpReason {
	if l.driveChanged {
		return JumpChangedSinceLoadout
	}
	return JumpNotGivenByLoadout
}

// driveRow returns the row of the drive held.
func (l *heldLoadout) driveRow() JumpDrive {
	d, ok := l.drive()
	if !ok {
		return JumpDrive{Reason: l.driveUnknown()}
	}
	row, ok := gamedata.FrameShiftDriveByCode(d.Code)
	if !ok {
		return JumpDrive{Reason: JumpNotInTable}
	}
	return JumpDrive{Row: Some(row)}
}

// optimalMass returns the optimal mass of the drive held.
func (l *heldLoadout) optimalMass() JumpFigure {
	d, ok := l.drive()
	if !ok {
		return jumpUnknown(l.driveUnknown())
	}
	if v, _ := modifiedValue(d.Engineering, optimalMassLabel); v.Given {
		return jumpKnown(v.Value)
	}
	if l.driveChanged {
		return jumpUnknown(JumpChangedSinceLoadout)
	}
	return l.lineOptimalMass
}

// maxFuel returns the maximum fuel per jump of the drive held, and whether it
// is the table's.
func (l *heldLoadout) maxFuel() (f JumpFigure, fromTable bool) {
	d, ok := l.drive()
	if !ok || d.Engineering.ValuesKnown != KnownYes {
		return jumpUnknown(l.driveUnknown()), false
	}
	v, listed := modifiedValue(d.Engineering, maxFuelLabel)
	switch {
	case v.Given:
		return jumpKnown(v.Value), false
	case listed:
		// The drive has a figure of its own that cannot be read: the stock
		// one is not its.
		return jumpUnknown(l.driveUnknown()), false
	}
	row, ok := gamedata.FrameShiftDriveByCode(d.Code)
	if !ok {
		return jumpUnknown(JumpNotInTable), false
	}
	return jumpKnown(row.MaxFuelPerJump), true
}

// modifiedValue returns the value a label has among a module's modified
// values, given only when it is a number above 0, and whether the label is
// among them at all.
func modifiedValue(e FittedEngineering, label string) (v Opt[float64], listed bool) {
	if e.ValuesKnown != KnownYes {
		return Opt[float64]{}, false
	}
	for _, m := range e.Values {
		if gamedata.Normalize(m.Label) != label {
			continue
		}
		if m.Value.Given && m.Value.Value > 0 {
			return m.Value, true
		}
		listed = true
	}
	return Opt[float64]{}, listed
}

// boosterBonus returns the bonus of the Guardian FSD booster held. A module of
// a code the module table lacks is not taken for one. A ship takes one
// booster, so the first held is it.
func (l *heldLoadout) boosterBonus() JumpFigure {
	for _, f := range l.slots {
		if m, ok := gamedata.ModuleByCode(f.Code); !ok || m.Group != fsdBooster {
			continue
		}
		if f.offOnLine {
			return jumpKnown(0)
		}
		b, ok := gamedata.GuardianFSDBoosterByCode(f.Code)
		if !ok {
			return jumpUnknown(JumpNotInTable)
		}
		return jumpKnown(b.BonusLY)
	}
	return jumpKnown(0)
}

// hasFuelScoop says whether a fuel scoop is held: no only when a module is
// held and the module table holds every one that is not cosmetic.
func (l *heldLoadout) hasFuelScoop() Opt[bool] {
	told := len(l.slots) > 0
	for _, f := range l.slots {
		m, ok := gamedata.ModuleByCode(f.Code)
		if ok && m.Group == fuelScoop {
			return Some(true)
		}
		if !ok && gamedata.SlotKindOf(f.Slot) != gamedata.SlotCosmetic {
			told = false
		}
	}
	if !told {
		return Opt[bool]{}
	}
	return Some(false)
}

// optimalMassOfLine works out the optimal mass that the jump range of the
// loadout line contains. It is called on the loadout as the line gave it,
// before any module line is applied.
func (l *heldLoadout) optimalMassOfLine() JumpFigure {
	drive := l.driveRow()
	if !drive.Row.Given {
		return jumpUnknown(drive.Reason)
	}
	maxFuel, _ := l.maxFuel()
	booster := l.boosterBonus()
	mass, tank, maxRange := ofTheLine(l.figures.UnladenMass), ofTheLine(l.figures.FuelMain), ofTheLine(l.figures.MaxJumpRange)
	for _, f := range []JumpFigure{maxFuel, booster, mass, tank, maxRange} {
		if !f.Value.Given {
			return f
		}
	}
	tonnes, ok := jumprange.OptimalMass(jumprange.Ship{
		UnladenMass:    mass.Value.Value,
		MainTank:       tank.Value.Value,
		FuelPower:      drive.Row.Value.FuelPower,
		FuelMultiplier: drive.Row.Value.FuelMultiplier,
		MaxFuelPerJump: maxFuel.Value.Value,
		BoosterBonus:   booster.Value.Value,
	}, maxRange.Value.Value)
	if !ok {
		return jumpUnknown(JumpNotGivenByLoadout)
	}
	return jumpKnown(tonnes)
}

// jumpReasonOf returns the reason for a loadout or a hold that is not known.
// The Tracker gives one of these three for each.
func jumpReasonOf(k Known) JumpReason {
	switch k {
	case BeyondLookBack:
		return JumpNoLoadoutInLookBack
	case NotWrittenYet:
		return JumpNotWrittenYet
	}
	return JumpNoLoadout
}

// jumpHoldOf is the hold of the ship flown, from its cargo. The hold of a ship
// that is not known has the reason its loadout has.
func jumpHoldOf(c Cargo) JumpHold {
	if c.Known != KnownYes {
		return JumpHold{Reason: jumpReasonOf(c.Known)}
	}
	return JumpHold{Tonnes: Some(c.UsedT), AsOf: c.AsOf}
}

// jumpShipOf copies out the view of JumpShip.
func jumpShipOf(r reading, id Opt[ShipID]) JumpShipView {
	whose, ship, l := TheShipFlown, r.state.Ship(), r.state.CurrentLoadout()
	if id.Given {
		whose, ship, l = r.state.shipNamed(id.Value, r.meta.TakenAt)
	}
	v := JumpShipView{Meta: r.meta, Whose: whose, Ship: ship}
	switch whose {
	case TheShipFlown:
		v.Hold = jumpHoldOf(r.cargo)
	case ShipInStorage:
		v.Meta = r.metaOfNoSideFile()
		v.Hold = JumpHold{Reason: JumpShipNotFlown}
	default:
		v.Meta = r.metaOfNoSideFile()
		return v
	}
	if l.Known != KnownYes {
		v.Figures = noJumpFigures(jumpReasonOf(l.Known))
		return v
	}
	v.Figures, _ = r.state.JumpFiguresOf(l.ShipID)
	return v
}
