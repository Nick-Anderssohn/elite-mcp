package livecheck

import (
	"context"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/jumprange"
)

// The check of the jump figures: the figures commander gives of a ship, put
// through jumprange's formula, against the jump range the game wrote. It
// replays a journal folder through commander.State one event at a time, and
// after each loadout line the State applied it judges the figures
// State.JumpFiguresOf gives for the line's ship. No tool's answer shows
// whether they are the game's own; this check does.
//
// What it judges is fixed by the plan of cycle 50, contract 5, and may not
// change to get a pass. Each line is counted in one of six, the first that
// applies:
//
//   - set_aside: a figure needed for the range is not known, the line's own
//     range among them; or the drive is switched off; or the drive is
//     engineered and its values give no optimal mass, so that the one held was
//     worked out from the very range it would be compared with.
//   - small_tank: the main tank holds less than one jump's fuel.
//   - booster_off: a Guardian FSD booster is fitted and switched off.
//   - one_source: the maximum fuel used is the table's and rests on one source.
//   - engineered: the MAX range of the figures is compared with the line's;
//     engineered_agreeing counts those that agree.
//   - stock: the optimal mass worked out is compared with that of the first
//     such line of the same drive, whatever the ship; stock_agreeing counts
//     those that agree, and stock_drives the kinds of drive.
//
// Of the engineered and stock lines, held counts those whose ship already had
// a loadout held. The optimal mass and the maximum fuel held just before such
// a line are compared with those just after it: held_not_known counts the
// lines before which either was not known, and held_agreeing those of the rest
// where both agree. rolled counts the held lines with a roll on the drive since
// the ship's line before.
//
// It passes when engineered_agreeing equals engineered, stock_agreeing equals
// stock, and held_agreeing and held_not_known add up to held; and when
// engineered, stock and rolled are each above 0, or nothing was tested.
// set_aside, small_tank, booster_off, one_source and held_not_known are
// reported and make no test fail: one evening's play can bring each about, and
// nothing has measured the game's own figure for a small tank, a booster
// switched off or an ordinary drive of class 8.
//
// Its line, `live jump figures:`, holds counts only, and a failure names a
// figure of the check and counts, never a ship, a drive or a value.

// jumpAgreesWithin is how near two figures must be to agree: one part in
// 100,000 of the larger.
const jumpAgreesWithin = 1e-5

// The slot of the drive and the label of its optimal mass among a module's
// modified values, in normal form. They are written out here, apart from
// commander's.
const (
	driveSlotKey   = "frameshiftdrive"
	optimalMassKey = "fsdoptimalmass"
)

// jumpCount is what the check found, in counts.
type jumpCount struct {
	Lines int // loadout lines the State applied: the sum of the next six

	SetAside   int
	SmallTank  int
	BoosterOff int
	OneSource  int
	Engineered int
	Stock      int

	EngineeredAgreeing int
	StockAgreeing      int
	StockDrives        int

	Held         int
	HeldAgreeing int
	HeldNotKnown int
	Rolled       int
}

// String is the one line the check logs. It holds counts only.
func (c jumpCount) String() string {
	return fmt.Sprintf("live jump figures: lines=%d set_aside=%d small_tank=%d booster_off=%d one_source=%d "+
		"engineered=%d engineered_agreeing=%d stock=%d stock_agreeing=%d stock_drives=%d "+
		"held=%d held_agreeing=%d held_not_known=%d rolled=%d",
		c.Lines, c.SetAside, c.SmallTank, c.BoosterOff, c.OneSource,
		c.Engineered, c.EngineeredAgreeing, c.Stock, c.StockAgreeing, c.StockDrives,
		c.Held, c.HeldAgreeing, c.HeldNotKnown, c.Rolled)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes.
func (c jumpCount) failures() []string {
	var out []string
	if c.EngineeredAgreeing != c.Engineered {
		out = append(out, fmt.Sprintf("engineered: the figures give the game's own range for %d of %d lines", c.EngineeredAgreeing, c.Engineered))
	}
	if c.StockAgreeing != c.Stock {
		out = append(out, fmt.Sprintf("stock: %d of %d lines give the optimal mass that the first line of their drive gives", c.StockAgreeing, c.Stock))
	}
	if c.HeldAgreeing+c.HeldNotKnown != c.Held {
		out = append(out, fmt.Sprintf("held: the figures held before %d of %d lines are neither those of the line nor not known", c.Held-c.HeldAgreeing-c.HeldNotKnown, c.Held))
	}
	for _, f := range []struct {
		name string
		n    int
	}{{"engineered", c.Engineered}, {"stock", c.Stock}, {"rolled", c.Rolled}} {
		if f.n == 0 {
			out = append(out, f.name+": 0 lines, so its rule was not tested")
		}
	}
	return out
}

// checkJumpFiguresFolder reads the journal folder dir whole and checks it.
func checkJumpFiguresFolder(ctx context.Context, dir string) (jumpCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return jumpCount{}, err
	}
	return checkJumpFigures(batches), nil
}

// heldLine names a loadout held: the ship's id and the time of the loadout
// line it came from, which tells two commanders' ships of one id apart.
type heldLine struct {
	ship commander.ShipID
	at   time.Time
}

// jumpCheck is the check as it runs.
type jumpCheck struct {
	jumpCount
	rolled map[heldLine]bool  // the loadouts held whose drive was rolled
	stock  map[string]float64 // the optimal mass of the first stock line of each drive, by its code
}

// checkJumpFigures applies batches, oldest first, to a new State one event at
// a time, and judges every loadout line it applied. A line it did not apply,
// such as one of a Legacy file or one before any login, is not counted.
func checkJumpFigures(batches []commander.Batch) jumpCount {
	c := jumpCheck{rolled: map[heldLine]bool{}, stock: map[string]float64{}}
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			switch e := e.(type) {
			case commander.ModuleEngineered:
				s.Apply(e)
				l := s.CurrentLoadout()
				if l.Known == commander.KnownYes && gamedata.Normalize(e.Slot) == driveSlotKey && l.ModulesChangedAt.Equal(e.At) {
					c.rolled[heldLine{l.ShipID, l.AsOf}] = true
				}
			case commander.ShipSeen:
				before, wasHeld := s.JumpFiguresOf(e.ShipID)
				s.Apply(e)
				after, ok := s.JumpFiguresOf(e.ShipID)
				if !ok || !after.AsOf.Equal(e.At) {
					continue // not applied
				}
				if c.judge(e, after) && wasHeld {
					c.judgeHeld(before, after, c.rolled[heldLine{e.ShipID, before.AsOf}])
				}
			default:
				s.Apply(e)
			}
		}
	}
	c.StockDrives = len(c.stock)
	return c.jumpCount
}

// judge counts one loadout line by the figures held just after it, and says
// whether it is an engineered or a stock one.
func (c *jumpCheck) judge(line commander.ShipSeen, f commander.JumpFigures) bool {
	c.Lines++
	ship, known := shipOf(f)
	drive, fitted := moduleOf(line, func(m commander.FittedModule) bool { return gamedata.Normalize(m.Slot) == driveSlotKey })
	booster, boosted := moduleOf(line, func(m commander.FittedModule) bool {
		k, ok := gamedata.ModuleByCode(m.Item)
		return ok && k.Group == fsdBoosterGroup
	})
	engineered := drive.Engineering.Given
	switch {
	case !known, !fitted, !line.MaxJumpRange.Given, isOff(drive), engineered && !givesOptimalMass(drive.Engineering.Value):
		c.SetAside++
		return false
	case ship.MainTank < ship.MaxFuelPerJump:
		c.SmallTank++
		return false
	case boosted && isOff(booster):
		c.BoosterOff++
		return false
	case f.MaxFuelFromTable && f.Drive.Row.Value.MaxFuelOneSource != "":
		c.OneSource++
		return false
	case engineered:
		c.Engineered++
		if ly, ok := jumprange.Max(ship); ok && jumpAgrees(ly, line.MaxJumpRange.Value) {
			c.EngineeredAgreeing++
		}
		return true
	}
	c.Stock++
	code := f.Drive.Row.Value.Code
	first, seen := c.stock[code]
	if !seen {
		first = ship.OptimalMass
		c.stock[code] = first
	}
	if jumpAgrees(ship.OptimalMass, first) {
		c.StockAgreeing++
	}
	return true
}

// judgeHeld counts one engineered or stock line of a ship whose loadout was
// held: the figures held just before it against those just after.
func (c *jumpCheck) judgeHeld(before, after commander.JumpFigures, rolled bool) {
	c.Held++
	if rolled {
		c.Rolled++
	}
	mass, fuel := before.OptimalMass.Value, before.MaxFuelPerJump.Value
	switch {
	case !mass.Given || !fuel.Given:
		c.HeldNotKnown++
	case jumpAgrees(mass.Value, after.OptimalMass.Value.Value) && jumpAgrees(fuel.Value, after.MaxFuelPerJump.Value.Value):
		c.HeldAgreeing++
	}
}

// shipOf returns the figures as jumprange takes them; ok is false when one of
// them is not known.
func shipOf(f commander.JumpFigures) (s jumprange.Ship, ok bool) {
	for _, g := range []commander.JumpFigure{f.UnladenMass, f.MainTank, f.OptimalMass, f.MaxFuelPerJump, f.BoosterBonus} {
		if !g.Value.Given {
			return jumprange.Ship{}, false
		}
	}
	return jumprange.Ship{
		UnladenMass:    f.UnladenMass.Value.Value,
		MainTank:       f.MainTank.Value.Value,
		FuelPower:      f.Drive.Row.Value.FuelPower,
		FuelMultiplier: f.Drive.Row.Value.FuelMultiplier,
		MaxFuelPerJump: f.MaxFuelPerJump.Value.Value,
		OptimalMass:    f.OptimalMass.Value.Value,
		BoosterBonus:   f.BoosterBonus.Value.Value,
	}, f.Drive.Row.Given
}

// moduleOf returns the first module of a loadout line that is asks for.
func moduleOf(line commander.ShipSeen, is func(commander.FittedModule) bool) (m commander.FittedModule, ok bool) {
	i := slices.IndexFunc(line.Modules.Value, is)
	if i < 0 {
		return commander.FittedModule{}, false
	}
	return line.Modules.Value[i], true
}

// isOff says whether a loadout line gave a module as switched off.
func isOff(m commander.FittedModule) bool { return m.On.Given && !m.On.Value }

// givesOptimalMass says whether a drive's modified values give a number as its
// optimal mass.
func givesOptimalMass(e commander.Engineering) bool {
	return slices.ContainsFunc(e.Modifiers.Value, func(m commander.Modifier) bool {
		return gamedata.Normalize(m.Label) == optimalMassKey && m.Value.Given
	})
}

// jumpAgrees says whether two figures agree within jumpAgreesWithin.
func jumpAgrees(a, b float64) bool {
	return math.Abs(a-b) <= jumpAgreesWithin*max(math.Abs(a), math.Abs(b))
}

// TestLiveJumpFigures runs the check of the jump figures over the real journal
// folder. It logs its line; on a failure, the figure and counts only.
func TestLiveJumpFigures(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkJumpFiguresFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
