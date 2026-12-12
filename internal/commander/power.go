package commander

import (
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The ship's power: what its modules draw, from ModulesInfo.json, and what
// its power plant gives, from the loadout or the stock power plant table.
// Every sum is worked out here.

// CapacitySource says where a power capacity came from.
type CapacitySource int

// The sources of a power capacity.
const (
	// CapacityFromEngineering is the PowerCapacity among the power plant's
	// modified values.
	CapacityFromEngineering CapacitySource = iota + 1
	// CapacityFromTable is the stock power plant table's figure for the
	// plant's code.
	CapacityFromTable
)

// String returns the source's name, for logs and test failures.
func (c CapacitySource) String() string {
	switch c {
	case CapacityFromEngineering:
		return "engineering"
	case CapacityFromTable:
		return "table"
	}
	return "unknown capacity source"
}

// Power is what the ship's modules draw and what its power plant gives.
type Power struct {
	// Capacity says whether CapacityMW is known. It is not when the
	// loadout is not, when no power plant is held, when the plant's
	// engineering or modified values are not known since a change, or when
	// a stock plant's code is in no table.
	Capacity       Known
	CapacityMW     float64
	CapacitySource CapacitySource
	// Draw says whether the draw figures are known: NotWrittenYet when
	// ModulesInfo.json is absent, not ready, unusable, or another
	// commander's; PowerFileOfAnotherShip when the journals show it was
	// written while the player's ship was another than the one flown now;
	// PowerPlantNotListed when a file that is not stale does not list the
	// ship's power plant, so that it was last written in another vessel; and
	// NotTheShipFlown for a ship in storage, whatever state the file is in.
	Draw Known
	// DrawMW is the sum of the figures ModulesInfo.json gives. The file
	// lists the modules of the right-hand modules panel, not all with a
	// figure: a module with none adds nothing. It does not say which are
	// switched on.
	DrawMW float64
	// DrawRetractedMW is the same sum without the weapon hardpoints.
	DrawRetractedMW float64
	// DrawAsOf is the file's own time.
	DrawAsOf time.Time
	// DrawIsStale is true when a module was bought, sold, swapped, stored,
	// retrieved or engineered, or the player left the ship for another and
	// came back, after the file was written, and when the journals held do
	// not show the player's ship at the file's time, so that such a change
	// cannot be ruled out, nor that the file is another ship's. The Tracker
	// reads the journals back to that time while it can. A loadout line
	// alone does not make it stale. False means that the journals, which
	// show the ship at or before the file's time, hold no such change since.
	DrawIsStale bool
}

// powerJudgement is what ModulesInfo.json adds to a loadout: the draw, the
// figure of each module it lists, and the warnings about the file.
type powerJudgement struct {
	power    Power
	bySlot   map[string]ModuleDraw // by slot, in normal form; nil when the file is not used
	warnings []Warning
}

// judgePower judges ModulesInfo.json against the state. A file not ready or
// unusable is a warning (sideFileWarnings); a file of another commander is
// discarded, with a warning. A file the journals show was written while the
// player's ship was another than the one flown now is not used, with no
// warning: this is decided before the stale rule and the check of the power
// plant. A file used gives the draw, and is stale when the ship's modules
// changed after it was written, or the player left the ship for another and
// came back, or when the journals held do not show the player's ship at its
// time. A file that is not stale is used only when it lists the ship's power
// plant: otherwise it was last written in another vessel, such as the SRV,
// and the draw is not known. The file is judged before any module takes a
// figure from it.
func (s *State) judgePower(f SideFile[ModulePower]) powerJudgement {
	j := powerJudgement{power: Power{Draw: NotWrittenYet}}
	switch f.State {
	case SideAbsent:
		return j
	case SidePresent:
	default:
		j.warnings = sideFileWarnings(f.State, ModulePowerSideFile)
		return j
	}
	if s.current == nil {
		return j
	}
	if s.ofAnotherCommander(f.At) {
		j.warnings = append(j.warnings, Warning{Kind: WarnSideFileOfAnotherCommander, File: ModulePowerSideFile})
		return j
	}
	if s.ofAnotherShip(f.At) {
		j.power.Draw = PowerFileOfAnotherShip
		return j
	}
	stale := s.drawIsStale(f.At)
	if !stale && !s.listsThePowerPlant(f.Value) {
		j.power.Draw = PowerPlantNotListed
		return j
	}
	p := &j.power
	p.Draw, p.DrawAsOf = KnownYes, f.At
	j.bySlot = map[string]ModuleDraw{}
	for _, m := range f.Value.Modules {
		j.bySlot[gamedata.Normalize(m.Slot)] = m
		if !m.Power.Given {
			continue // no figure: none is invented, and it is not read as 0
		}
		p.DrawMW += m.Power.Value
		if gamedata.SlotKindOf(m.Slot) != gamedata.SlotHardpoint {
			p.DrawRetractedMW += m.Power.Value
		}
	}
	if stale {
		p.DrawIsStale = true
		j.warnings = append(j.warnings, Warning{Kind: WarnPowerDrawStale})
	}
	return j
}

// ofAnotherShip says whether a power file of the current commander, written
// at a time, was written while their ship was another than the one flown
// now: the ship at that time is known, from the history of the ship flown,
// and is not the ship flown. The ship stays the player's while they are in
// its SRV or fighter, so a file written there is judged by the ship. When the
// journals held do not show the ship at that time, it is not.
func (s *State) ofAnotherShip(at time.Time) bool {
	c := s.current
	then, ok := c.shipAt(at)
	return ok && !then.is(c.ship.code, c.ship.id)
}

// drawIsStale says whether a power file of the current commander, written
// at a time aboard the ship flown now or at a time the journals held do not
// show their ship, may be older than a change to the ship's modules. It is
// when a module line or a change of ship is after that time, a change of
// ship after a file of the ship flown meaning the player left it and came
// back, and when the journals held do not show the ship at that time: a
// change before the first ship they show cannot then be ruled out. No
// comparison of modules decides it.
func (s *State) drawIsStale(at time.Time) bool {
	return s.current.outfitChangedAt.After(at) || !s.shipHeldAt(at)
}

// shipHeldAt says whether the journals held reach back to a time for the
// current commander: they show the commander's ship at or before it. Every
// line since that ship's first line is held, so every later module line and
// every later switch of ship is seen. A line that names the ship only after
// the time does not count, whatever the oldest file's start: a switch of ship
// is counted only when a ship was already known.
func (s *State) shipHeldAt(at time.Time) bool {
	c := s.current
	return c != nil && !c.firstShipAt().IsZero() && !c.firstShipAt().After(at)
}

// listsThePowerPlant says whether a power file lists the power plant of the
// loadout held for the ship flown, in the power plant's slot, with slot and
// code compared in normal form. Every ship's file lists its power plant, and
// no other vessel shares it, so a file that does not was last written in
// another vessel, such as the SRV or a fighter. With no loadout held, or no
// power plant held, nothing shows the file to be the ship's.
func (s *State) listsThePowerPlant(m ModulePower) bool {
	h := s.currentHeld()
	if h == nil {
		return false
	}
	plant := ""
	for _, f := range h.slots {
		if gamedata.Normalize(f.Slot) == powerPlantSlot {
			plant = f.Code
			break
		}
	}
	if plant == "" {
		return false
	}
	for _, d := range m.Modules {
		if gamedata.Normalize(d.Slot) == powerPlantSlot && gamedata.Normalize(d.Item) == plant {
			return true
		}
	}
	return false
}

// ofAnotherCommander says whether a side file stamped at a time belongs to
// another commander than the current one: another commander was playing
// when it was written, or played after it.
func (s *State) ofAnotherCommander(at time.Time) bool {
	if owner, known := s.ownerAt(at); known && owner != s.currentKey {
		return true
	}
	for _, l := range s.logins {
		if l.at.After(at) && l.who != s.currentKey {
			return true
		}
	}
	return false
}

// capacityOf returns the capacity of the power plant of a loadout: the
// PowerCapacity among its modified values when it has one, and otherwise
// the stock power plant table's figure for its code.
func capacityOf(l Loadout) (Known, float64, CapacitySource) {
	if l.Known != KnownYes {
		return l.Known, 0, 0
	}
	i := -1
	for k, f := range l.Modules {
		if gamedata.Normalize(f.Slot) == powerPlantSlot {
			i = k
			break
		}
	}
	if i < 0 {
		if !l.ModulesChangedAt.IsZero() {
			return NotKnownSinceAChange, 0, 0
		}
		return NotInJournals, 0, 0
	}
	plant := l.Modules[i]
	e := plant.Engineering
	if e.Known != KnownYes || e.ValuesKnown != KnownYes {
		return NotKnownSinceAChange, 0, 0
	}
	for _, v := range e.Values {
		if gamedata.Normalize(v.Label) == powerCapacityLabel && v.Value.Given {
			return KnownYes, v.Value.Value, CapacityFromEngineering
		}
	}
	if mw, ok := gamedata.StockPowerCapacity(plant.Code); ok {
		return KnownYes, mw, CapacityFromTable
	}
	return NotInTable, 0, 0
}

// The power plant's slot, and the label of its capacity among the modified
// values, in normal form.
const (
	powerPlantSlot     = "powerplant"
	powerCapacityLabel = "powercapacity"
)

// storedShipPower returns the power of a ship in storage, named by its id:
// the capacity of its loadout, as for the ship flown, and a draw of
// NotTheShipFlown, with no figure, no time and no stale flag. The game keeps
// one ModulesInfo.json, written for the ship the player is aboard, so no
// module of the loadout takes a figure from it, whatever state it is in.
func storedShipPower(l *Loadout) Power {
	return withPower(l, powerJudgement{power: Power{Draw: NotTheShipFlown}})
}

// withPower returns a loadout's power, and gives each module held the
// figure the file lists for its slot when the file names the same module
// with a figure. A module the file lists with none takes none.
func withPower(l *Loadout, j powerJudgement) Power {
	p := j.power
	p.Capacity, p.CapacityMW, p.CapacitySource = capacityOf(*l)
	for i, f := range l.Modules {
		if d, ok := j.bySlot[gamedata.Normalize(f.Slot)]; ok && d.Power.Given && gamedata.Normalize(d.Item) == f.Code {
			l.Modules[i].PowerMW = d.Power
		}
	}
	return p
}
