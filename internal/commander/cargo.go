package commander

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The ship's cargo, read from Cargo.json and the cargo lines, and the hold's
// capacity, from the ship's last loadout line. The rules, a row of
// docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4 ("Materials and cargo"):
//
//   - Cargo.json is used when it names the ship and its timestamp is not
//     older than the newest cargo line of the ship applied. Otherwise the
//     cargo is the last cargo line that listed the ship's hold, with its
//     time. The game leaves the list out of most cargo lines: it writes one
//     at a load in a ship and after a resurrection.
//   - The SRV's cargo is never shown as the ship's: a file or a line whose
//     vessel is the SRV, or any vessel but the ship, changes nothing in the
//     ship's cargo. A file of the SRV is a warning, as the cargo then shown
//     is older than it.
//   - A file another commander played after is discarded, as every side
//     file is.
//   - The cargo held belongs to the ship flown: when the player switches
//     ships it is dropped, and a file written before the switch lists the
//     ship left's hold, so it is not used.
//   - When neither the file nor any line lists the ship's hold, the cargo is
//     not written yet: the game writes the file when the cargo changes or
//     the ship's inventory panel is opened.
//   - The hold's capacity is the CargoCapacity of the current ship's last
//     loadout line, with that line's time, and not known without one. A
//     module line after it makes it older than the modules, a warning.
//   - Every sum and difference is worked out here: the tons in the hold, the
//     stolen units, the units of Powerplay goods, the room left, and what the
//     row limit leaves out.
//   - A row is marked as Powerplay goods when its code is on gamedata's
//     Powerplay goods table, EDDI's list of the commodities of the game's
//     Powerplay category, joined here as a route stop takes its star class.
//     The game marks no Powerplay good in its cargo lists; the mark is the
//     code's alone, never the display name's.

// MaxCargoRows is the most kinds of goods one view lists, the largest first.
const MaxCargoRows = 100

// cargoVessel is whose hold a cargo line or file describes.
type cargoVessel int

const (
	cargoOfTheShip cargoVessel = iota + 1
	cargoOfTheSRV
	cargoOfAnotherVessel
)

// vesselOfCargo says whose hold a cargo line or file describes: the ship's
// when it names the ship or names no vessel, the SRV's when it names the
// SRV, and another vessel's for any other word.
func vesselOfCargo(v Opt[string]) cargoVessel {
	switch {
	case !v.Given || strings.EqualFold(v.Value, CargoVesselShip):
		return cargoOfTheShip
	case strings.EqualFold(v.Value, CargoVesselSRV):
		return cargoOfTheSRV
	}
	return cargoOfAnotherVessel
}

// heldCargo is what the cargo lines said of the hold of the ship flown.
type heldCargo struct {
	lineAt time.Time   // the newest cargo line of the ship applied; zero when none
	listed bool        // a cargo line of the ship listed its hold
	listAt time.Time   // the time of the last one that did
	items  []CargoItem // what it listed; never changed, as the event's own list
}

// apply applies a cargo line. A line of any vessel but the ship changes
// nothing.
func (h *heldCargo) apply(e CargoListed) {
	if vesselOfCargo(e.Vessel) != cargoOfTheShip {
		return
	}
	h.lineAt = e.At
	if e.Inventory.Given {
		h.listed, h.listAt, h.items = true, e.At, e.Inventory.Value
	}
}

// CargoSource says where the cargo of a view came from.
type CargoSource int

// The sources of the cargo.
const (
	// CargoFromFile is Cargo.json.
	CargoFromFile CargoSource = iota + 1
	// CargoFromJournal is the last cargo line that listed the ship's hold.
	CargoFromJournal
)

// String returns the source's name, for logs and test failures.
func (c CargoSource) String() string {
	switch c {
	case CargoFromFile:
		return "cargo file"
	case CargoFromJournal:
		return "journal"
	}
	return "unknown cargo source"
}

// Cargo is what the ship's hold holds. Its values are set only when Known is
// KnownYes.
type Cargo struct {
	Known  Known
	Source CargoSource
	// AsOf is the time of the file or the line the cargo came from.
	AsOf time.Time
	// Items is the goods in the hold, the largest count first, then by code:
	// at most MaxCargoRows of them.
	Items []CargoRow
	// Kinds is how many kinds of goods the hold holds, those left out
	// included.
	Kinds int
	// KindsLeftOut and TonsLeftOut are the kinds of goods past the row limit,
	// and the tons they hold; zero when none was left out.
	KindsLeftOut int
	TonsLeftOut  int
	// UsedT is the tons in the hold, of every kind, those left out included.
	UsedT int
	// StolenTotal is the stolen units in the hold, of every kind.
	StolenTotal int
	// PowerplayTotal is the units in the hold of goods whose code is on
	// gamedata's Powerplay goods table, of every kind, those left out
	// included.
	PowerplayTotal int
}

// CargoRow is one kind of goods in the hold.
type CargoRow struct {
	// Code is the goods' code, in normal form.
	Code string
	// DisplayName is the name the game wrote beside the code, in the game's
	// language; not given for many goods.
	DisplayName Opt[string]
	// Count is how many units, which are tons; never below zero.
	Count int
	// Stolen is how many of Count are stolen: never below zero, nor above
	// Count.
	Stolen int
	// MissionID is the mission the goods are for, given for goods a mission
	// gave or asks for.
	MissionID Opt[MissionID]
	// PowerplayGood says whether Code is on gamedata's Powerplay goods
	// table, EDDI's list of the commodities of the game's Powerplay
	// category. It says nothing of a Power or of what the goods are for.
	PowerplayGood bool
}

// ForAMission says whether the goods are for a mission.
func (r CargoRow) ForAMission() bool { return r.MissionID.Given }

// HoldCapacity is the size of the ship's hold, from its last loadout line.
// Its values are set only when Known is KnownYes.
type HoldCapacity struct {
	Known Known
	Tons  int
	// AsOf is the time of the loadout line that gave it.
	AsOf time.Time
}

// cargoOf returns the cargo a file or a line lists, with every sum worked
// out and the rows past MaxCargoRows left out.
func cargoOf(source CargoSource, at time.Time, items []CargoItem) Cargo {
	out := Cargo{Known: KnownYes, Source: source, AsOf: at, Kinds: len(items)}
	rows := make([]CargoRow, 0, len(items))
	for _, it := range items {
		n := max(it.Count, 0)
		stolen := min(max(it.Stolen, 0), n)
		code := gamedata.Normalize(it.Name)
		powerplay := gamedata.IsPowerplayGood(code)
		rows = append(rows, CargoRow{
			Code:          code,
			DisplayName:   it.DisplayName,
			Count:         n,
			Stolen:        stolen,
			MissionID:     it.MissionID,
			PowerplayGood: powerplay,
		})
		out.UsedT += n
		out.StolenTotal += stolen
		if powerplay {
			out.PowerplayTotal += n
		}
	}
	slices.SortStableFunc(rows, compareCargoRows)
	if len(rows) > MaxCargoRows {
		for _, r := range rows[MaxCargoRows:] {
			out.TonsLeftOut += r.Count
		}
		out.KindsLeftOut = len(rows) - MaxCargoRows
		rows = rows[:MaxCargoRows]
	}
	out.Items = rows
	return out
}

// compareCargoRows orders two rows: the larger count first, then by code,
// then goods for no mission before those for one, by the mission's id.
func compareCargoRows(a, b CargoRow) int {
	return cmp.Or(
		cmp.Compare(b.Count, a.Count),
		cmp.Compare(a.Code, b.Code),
		cmp.Compare(boolRank(a.MissionID.Given), boolRank(b.MissionID.Given)),
		cmp.Compare(a.MissionID.Value, b.MissionID.Value),
	)
}

// boolRank orders false before true.
func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

// judgeCargo judges Cargo.json against the state: the ship's cargo, from the
// file or the last cargo line that listed the hold, and the warnings about
// the file. A file not ready, unusable, of another commander, or of the SRV
// is a warning; a file older than the newest cargo line of the ship, or than
// the switch to the ship flown, gives way to the lines without one.
func (s *State) judgeCargo(f SideFile[CargoFile]) (Cargo, []Warning) {
	c := s.current
	var warnings []Warning
	switch f.State {
	case SidePresent:
		if c == nil {
			break // no commander to serve it to
		}
		if s.ofAnotherCommander(f.At) {
			warnings = append(warnings, Warning{Kind: WarnSideFileOfAnotherCommander, File: CargoSideFile})
			break
		}
		switch vesselOfCargo(f.Value.Vessel) {
		case cargoOfTheShip:
			ofAnEarlierShip := c.ship.known && f.At.Before(c.shipSince())
			if !ofAnEarlierShip && !f.At.Before(c.cargo.lineAt) {
				return cargoOf(CargoFromFile, f.At, f.Value.Inventory), warnings
			}
		case cargoOfTheSRV:
			warnings = append(warnings, Warning{Kind: WarnCargoFileOfTheSRV})
		}
	default:
		warnings = append(warnings, sideFileWarnings(f.State, CargoSideFile)...)
	}
	switch {
	case c == nil:
		return Cargo{Known: s.reason(nil, false)}, warnings
	case c.cargo.listed:
		return cargoOf(CargoFromJournal, c.cargo.listAt, c.cargo.items), warnings
	case !c.ship.known:
		return Cargo{Known: s.Ship().Known}, warnings
	}
	return Cargo{Known: NotWrittenYet}, warnings
}

// holdCapacity returns the capacity of the current ship's hold, from its
// last loadout line, and the warning that the line is older than a module
// change after it.
func (s *State) holdCapacity() (HoldCapacity, []Warning) {
	l := s.CurrentLoadout()
	if l.Known != KnownYes {
		return HoldCapacity{Known: l.Known}, nil
	}
	if !l.Figures.CargoCapacity.Given {
		return HoldCapacity{Known: NotInJournals}, nil
	}
	h := HoldCapacity{Known: KnownYes, Tons: l.Figures.CargoCapacity.Value, AsOf: l.AsOf}
	if !l.ModulesChangedAt.IsZero() {
		return h, []Warning{{Kind: WarnFiguresOlderThanModules}}
	}
	return h, nil
}

// roomIn returns the room left in the hold: the capacity minus the tons in
// it, given when both are known and the tons are not above the capacity.
func roomIn(c Cargo, h HoldCapacity) Opt[int] {
	if c.Known != KnownYes || h.Known != KnownYes || c.UsedT > h.Tons {
		return Opt[int]{}
	}
	return Some(h.Tons - c.UsedT)
}
