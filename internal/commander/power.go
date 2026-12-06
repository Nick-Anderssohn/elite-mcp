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
	// ModulesInfo.json is absent, not ready, or another commander's.
	Draw Known
	// DrawMW is the sum of the figures of ModulesInfo.json, which gives
	// one for each module the right-hand modules panel lists and does not
	// say which are switched on.
	DrawMW float64
	// DrawRetractedMW is the same sum without the weapon hardpoints.
	DrawRetractedMW float64
	// DrawAsOf is the file's own time.
	DrawAsOf time.Time
	// DrawIsStale is true when a module was bought, sold, swapped, stored,
	// retrieved or engineered, or the ship was switched, after the file was
	// written. It is also true when the file is older than the first ship
	// the journals held show, since such a change cannot be ruled out then.
	// A loadout line alone does not make it stale.
	DrawIsStale bool
}

// powerJudgement is what ModulesInfo.json adds to a loadout: the draw, the
// figure of each module it lists, and the warnings about the file.
type powerJudgement struct {
	power    Power
	bySlot   map[string]ModuleDraw // by slot, in normal form; nil when the file is not used
	warnings []Warning
}

// judgePower judges ModulesInfo.json against the state. A file not ready is
// a warning; a file of another commander is discarded, with a warning. A
// file used gives the draw, and is stale when the ship's modules or the ship
// changed after it was written.
func (s *State) judgePower(f SideFile[ModulePower]) powerJudgement {
	j := powerJudgement{power: Power{Draw: NotWrittenYet}}
	switch f.State {
	case SideNotReady:
		j.warnings = append(j.warnings, Warning{Kind: WarnSideFileNotReady, File: ModulePowerSideFile})
		return j
	case SidePresent:
	default:
		return j
	}
	if s.current == nil {
		return j
	}
	if s.ofAnotherCommander(f.At) {
		j.warnings = append(j.warnings, Warning{Kind: WarnSideFileOfAnotherCommander, File: ModulePowerSideFile})
		return j
	}
	p := &j.power
	p.Draw, p.DrawAsOf = KnownYes, f.At
	j.bySlot = map[string]ModuleDraw{}
	for _, m := range f.Value.Modules {
		p.DrawMW += m.Power
		if gamedata.SlotKindOf(m.Slot) != gamedata.SlotHardpoint {
			p.DrawRetractedMW += m.Power
		}
		j.bySlot[gamedata.Normalize(m.Slot)] = m
	}
	if s.current.outfitChangedAt.After(f.At) {
		p.DrawIsStale = true
		j.warnings = append(j.warnings, Warning{Kind: WarnPowerDrawStale})
	}
	return j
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

// withPower returns a loadout's power, and gives each module held the
// figure the file lists for its slot when the file names the same module.
func withPower(l *Loadout, j powerJudgement) Power {
	p := j.power
	p.Capacity, p.CapacityMW, p.CapacitySource = capacityOf(*l)
	for i, f := range l.Modules {
		if d, ok := j.bySlot[gamedata.Normalize(f.Slot)]; ok && gamedata.Normalize(d.Item) == f.Code {
			l.Modules[i].PowerMW = Some(d.Power)
		}
	}
	return p
}
