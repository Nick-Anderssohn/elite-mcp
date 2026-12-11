package livecheck

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

// The power comparison: the power draw ship_loadout shows, asked two ways
// over one reading of a journal folder. One Tracker is asked for the
// loadout alone, which reaches back only as far as the power file's time
// needs. A second Tracker is asked first for the unclaimed vouchers, which
// walks to the last death or the look-back cap, and then for the loadout.
// The answer must not depend on what was asked before, so the two views
// must agree on whether the draw is known, why not, and whether it is
// stale. Where the draw is used, it must also agree with the journals: a
// module whose loadout gives an engineered power draw must have the file's
// figure within powerTolerance of it.
//
// The game may write while the check runs. A pair of views is judged only
// when it is one reading: both views read the same newest journal line, and
// the power file's own time and state, read through journal before the first
// question and after the last, are the same. That is decided by what was
// read, never by what a view says of the draw. A pair that is not one
// reading is taken again, at most powerTries times in all; after that the
// check passes, and its line says no stable pair was read.
//
// A power file that is whole and that the reader cannot use is the fault of
// a reader that refuses what the game writes. Any reading the check takes of
// the power file that is commander.SideUnusable, and any view that warns of
// it, fails the check, whether or not a pair of one reading was judged.
//
// What it compares is fixed by the tuning cycle's plan, and may not change
// to get a pass.

// powerTolerance is how far apart, in megawatts, a module's figure from the
// power file and its engineered power draw may be.
const powerTolerance = 0.005

// powerTries is the most times the pair of views is taken.
const powerTries = 3

// powerDrawLabel is the label of an engineered power draw among a module's
// modified values, as the game writes it; it is compared in normal form.
const powerDrawLabel = "PowerDraw"

// powerCount is what the power comparison found, in counts and yes-or-no
// answers. It holds no value of a view.
type powerCount struct {
	Stable      bool // a pair of views of one reading was judged
	Tries       int  // how many times the pair was taken
	Used        bool // the first view's draw is known: a power file was used
	Stale       bool // the first view's draw is stale
	AnotherShip bool // the first view's draw is left out: the file was written while the player's ship was another
	Agreed      bool // the two views agree on the draw and on whether it is stale
	Compared    int  // module draws compared with an engineered power draw, over both views
	Equal       int  // of those, the ones within powerTolerance
	WalkedAlone int  // journal files the Tracker asked for the loadout alone read from
	WalkedDeep  int  // journal files the Tracker asked for the vouchers first read from

	// Unusable is true when a reading of the power file was
	// commander.SideUnusable, or a view warned that it was, in any pair taken.
	Unusable bool
	// WithoutFigure is how many modules the power file of the judged pair
	// lists with no figure.
	WithoutFigure int

	// What disagreed.
	DrawDiffers  bool // the views differ on whether the draw is known, or why not
	StaleDiffers bool // the views differ on draw_is_stale
}

// String is the one line the check logs. It holds counts only.
func (c powerCount) String() string {
	return fmt.Sprintf("live power: stable=%d tries=%d used=%d stale=%d another_ship=%d agreed=%d compared=%d equal=%d walked_alone=%d walked_deep=%d unusable=%d without_figure=%d",
		b2i(c.Stable), c.Tries, b2i(c.Used), b2i(c.Stale), b2i(c.AnotherShip), b2i(c.Agreed), c.Compared, c.Equal, c.WalkedAlone, c.WalkedDeep,
		b2i(c.Unusable), c.WithoutFigure)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes. A count of no stable pair has none but for a power
// file the reader cannot use, which fails whether or not a pair was judged.
func (c powerCount) failures() []string {
	var out []string
	if c.Unusable {
		out = append(out, "the power file is complete and the reader cannot use it")
	}
	if !c.Stable {
		return out
	}
	if c.DrawDiffers {
		out = append(out, "the two answers differ on whether the power draw is known, or why it is not")
	}
	if c.StaleDiffers {
		out = append(out, "the two answers differ on draw_is_stale")
	}
	if c.Equal != c.Compared {
		out = append(out, fmt.Sprintf("%d of %d module draws differ from their engineered power draw by more than %g MW", c.Compared-c.Equal, c.Compared, powerTolerance))
	}
	return out
}

// judgePower judges a pair of views of one reading: the loadout asked alone,
// then the loadout asked after the vouchers. It is a pure function of the
// two views.
func judgePower(alone, deep commander.LoadoutView) powerCount {
	c := powerCount{
		Used:         alone.Power.Draw == commander.KnownYes,
		Stale:        alone.Power.DrawIsStale,
		AnotherShip:  alone.Power.Draw == commander.PowerFileOfAnotherShip,
		DrawDiffers:  alone.Power.Draw != deep.Power.Draw,
		StaleDiffers: alone.Power.DrawIsStale != deep.Power.DrawIsStale,
	}
	c.Agreed = !c.DrawDiffers && !c.StaleDiffers
	for _, v := range []commander.LoadoutView{alone, deep} {
		compared, equal := compareDraws(v)
		c.Compared += compared
		c.Equal += equal
	}
	return c
}

// compareDraws compares, in a view whose draw is known and not stale, each
// module's figure from the power file with its engineered power draw, and
// returns how many it compared and how many were within powerTolerance. A
// module with no figure from the file, or with no engineered power draw
// known, is not compared.
func compareDraws(v commander.LoadoutView) (compared, equal int) {
	if v.Power.Draw != commander.KnownYes || v.Power.DrawIsStale || v.Loadout.Known != commander.KnownYes {
		return 0, 0
	}
	label := gamedata.Normalize(powerDrawLabel)
	for _, f := range v.Loadout.Modules {
		if !f.PowerMW.Given || f.Engineering.Known != commander.KnownYes || f.Engineering.ValuesKnown != commander.KnownYes {
			continue
		}
		for _, m := range f.Engineering.Values {
			if gamedata.Normalize(m.Label) != label || !m.Value.Given {
				continue
			}
			compared++
			if math.Abs(f.PowerMW.Value-m.Value.Value) <= powerTolerance {
				equal++
			}
		}
	}
	return compared, equal
}

// powerPair is one taking of the pair of views, with the power file as read
// before the first question and after the last.
type powerPair struct {
	before, after commander.SideFile[commander.ModulePower]
	alone         commander.LoadoutView // the loadout, asked of a Tracker first
	vouchers      commander.Meta        // the vouchers, asked of a second Tracker first
	deep          commander.LoadoutView // the loadout, asked of that second Tracker then
}

// oneReading says whether a pair is one reading of the folder: both views
// read the same newest journal line, and the power file's state and own time
// were the same before the first question and after the last. It looks at
// what was read, never at what a view says of the draw.
func oneReading(p powerPair) bool {
	return p.alone.AsOf.Equal(p.deep.AsOf) && p.before.State == p.after.State && p.before.At.Equal(p.after.At)
}

// unusable says whether a pair saw a power file that is whole and that the
// reader cannot use: a reading of it through journal, or a view that warns
// of it.
func unusable(p powerPair) bool {
	if p.before.State == commander.SideUnusable || p.after.State == commander.SideUnusable {
		return true
	}
	for _, m := range []commander.Meta{p.alone.Meta, p.vouchers, p.deep.Meta} {
		for _, w := range m.Warnings {
			if w.Kind == commander.WarnSideFileUnusable && w.File == commander.ModulePowerSideFile {
				return true
			}
		}
	}
	return false
}

// withoutFigure counts the modules a power file as read lists with no
// figure.
func withoutFigure(f commander.SideFile[commander.ModulePower]) int {
	n := 0
	for _, d := range f.Value.Modules {
		if !d.Power.Given {
			n++
		}
	}
	return n
}

// takePowerPair asks the two Trackers over opts' folder, each with a reader
// of its own made with opts, and reads the power file's time through a third
// reader before and after. Its error is the reader's or the Tracker's; word
// it with folderFailure.
func takePowerPair(ctx context.Context, opts journal.Options, now func() time.Time) (powerPair, error) {
	var p powerPair
	files := journal.New(opts)
	var err error
	if p.before, err = files.ModulePower(ctx); err != nil {
		return p, err
	}
	if p.alone, err = commander.NewTracker(journal.New(opts), now).Loadout(ctx); err != nil {
		return p, err
	}
	deep := commander.NewTracker(journal.New(opts), now)
	v, err := deep.Vouchers(ctx)
	if err != nil {
		return p, err
	}
	p.vouchers = v.Meta
	if p.deep, err = deep.Loadout(ctx); err != nil {
		return p, err
	}
	if p.after, err = files.ModulePower(ctx); err != nil {
		return p, err
	}
	return p, nil
}

// livePowerFolder takes the pair of views over opts' journal folder until it
// is one reading, at most powerTries times, and judges it; every reader it
// makes is made with opts. With no pair of one reading, the count says so,
// and holds no failure but for a power file the reader cannot use.
func livePowerFolder(ctx context.Context, opts journal.Options, now func() time.Time) (powerCount, error) {
	sawUnusable := false
	for try := 1; try <= powerTries; try++ {
		p, err := takePowerPair(ctx, opts, now)
		if err != nil {
			return powerCount{Tries: try, Unusable: sawUnusable}, err
		}
		sawUnusable = sawUnusable || unusable(p)
		if !oneReading(p) {
			continue
		}
		c := judgePower(p.alone, p.deep)
		c.Stable, c.Tries, c.Unusable = true, try, sawUnusable
		c.WalkedAlone = p.alone.Counts.FilesWalked
		c.WalkedDeep = p.vouchers.Counts.FilesWalked + p.deep.Counts.FilesWalked
		c.WithoutFigure = withoutFigure(p.before)
		return c, nil
	}
	return powerCount{Tries: powerTries, Unusable: sawUnusable}, nil
}

// TestLivePower runs the power comparison over the real journal folder, on
// the real clock. It passes when no reading of the power file is one the
// reader cannot use, and the two answers agree and every draw compared is
// within powerTolerance, or no pair of one reading could be taken. It logs
// one line of counts, and on a failure what disagreed, in counts.
func TestLivePower(t *testing.T) {
	dir := journalFolder(t)
	c, err := livePowerFolder(t.Context(), journal.Options{Dir: dir}, time.Now)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
