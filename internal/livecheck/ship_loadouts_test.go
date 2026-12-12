package livecheck

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

// The ship loadout comparison: the loadout of every stored ship, asked of
// the Tracker by the ship's id, against what a full read of the look-back
// gives. One Tracker over the folder is asked for the stored ships. For each
// stored ship it answers, a Tracker of its own, with a reader of its own, is
// asked LoadoutOfShip with that ship's id as its first question. One more
// Tracker is asked Loadout, and, when the ship flown is known with its id,
// another is asked LoadoutOfShip with it. Every journal file the walk's cap
// admits is replayed through one commander.State, as the station comparison
// does, and that State is asked for the stored ships at the same clock time
// and for the loadout it holds under each id.
//
// It passes when, for every stored ship: the view is of a ship in storage;
// its ship equals the stored ship of the full read, by id, type code, name
// and ident; its loadout equals the one the full read holds under the id,
// whole, or is not known where the full read holds none; its draw is
// commander.NotTheShipFlown; and the rebuy cost and time of the stored row
// equal those of the full read's row. And when the view of the ship flown by
// its id is of the ship flown, with the same ship, the same loadout but for
// each module's PowerMW, and the same capacity as the view of Loadout. The
// draw of the ship flown is not compared: TestLivePower owns it. Since a
// question by an id reads every journal file inside the look-back, its answer
// must not depend on how far a walk went.
//
// The game may write while the check runs. A taking is judged only when it
// is one reading: every view and the State read the same newest journal
// line. That is decided by what was read, never by what a view says of a
// ship. A taking that is not one reading is taken again, at most
// shipLoadoutsTries times in all; after that the check passes, and its line
// says no stable taking was read.
//
// What it compares is fixed by the plan of the cycle that added it, and may
// not change to get a pass.

// shipLoadoutsTries is the most times the views and the State are taken.
const shipLoadoutsTries = 3

// shipLoadoutsCount is what the ship loadout comparison found, in counts,
// and what disagreed, as the name of a list, a position and a field. It
// holds no value of a view.
type shipLoadoutsCount struct {
	Stable bool // a taking of one reading was judged
	Tries  int  // how many times the views and the State were taken

	ShipList bool // the Tracker holds a list of stored ships

	Stored    int // stored ships the Tracker answered
	Asked     int // questions by a stored ship's id
	Equal     int // of those, the ones that passed every rule
	Held      int // stored ships asked whose view holds a loadout
	NotHeld   int // stored ships asked whose view holds none
	WithRebuy int // stored ships whose row gives a rebuy cost

	FlownAsked bool // the ship flown was asked by its id
	FlownEqual bool // and its view agreed with the view of Loadout

	Walked int // journal files the first Tracker asked by an id read

	// What disagreed: each "list, position: field", in words of this test's
	// own and positions.
	Differences []string
}

// String is the one line the check logs. It holds counts only.
func (c shipLoadoutsCount) String() string {
	return fmt.Sprintf("live ship loadouts: stable=%d tries=%d ship_list=%d stored=%d asked=%d equal=%d held=%d not_held=%d "+
		"with_rebuy=%d flown_asked=%d flown_equal=%d walked=%d",
		b2i(c.Stable), c.Tries, b2i(c.ShipList), c.Stored, c.Asked, c.Equal, c.Held, c.NotHeld,
		c.WithRebuy, b2i(c.FlownAsked), b2i(c.FlownEqual), c.Walked)
}

// failures returns what is wrong; none when it passes. A count of no stable
// taking has none.
func (c shipLoadoutsCount) failures() []string {
	if !c.Stable {
		return nil
	}
	return c.Differences
}

// judgeShipLoadouts judges one reading: the stored ships the Tracker
// answered, the view of each asked by its id (byID, in the list's order),
// and the views of the ship flown, against the stored ships of the State
// that replayed the whole look-back and the loadout it holds under each id
// (fullLoadout, as commander.State.LoadoutOf gives it). flownByID is nil
// when the ship flown was not asked by its id. It is a pure function of its
// arguments.
func judgeShipLoadouts(ships commander.StoredShips, byID []commander.LoadoutView, fullShips commander.StoredShips,
	fullLoadout func(commander.ShipID) (commander.Loadout, bool), flown commander.LoadoutView, flownByID *commander.LoadoutView,
) shipLoadoutsCount {
	c := shipLoadoutsCount{ShipList: ships.Known == commander.KnownYes}
	full := map[commander.ShipID]commander.StoredShip{}
	for _, s := range fullShips.Ships {
		full[s.ID] = s
	}

	for i, row := range ships.Ships {
		c.Stored++
		if row.Rebuy.Given {
			c.WithRebuy++
		}
		if i >= len(byID) {
			c.Differences = append(c.Differences, fmt.Sprintf("stored ships, position %d: not asked", i))
			continue
		}
		v := byID[i]
		c.Asked++
		if v.Loadout.Known == commander.KnownYes {
			c.Held++
		} else {
			c.NotHeld++
		}

		var out []string
		if v.Whose != commander.ShipInStorage {
			out = append(out, "whose")
		}
		if fullRow, ok := full[row.ID]; !ok {
			out = append(out, "not in the full read")
		} else {
			if !sameStoredShip(v.Ship, fullRow) {
				out = append(out, "ship")
			}
			if !sameRebuy(row, fullRow) {
				out = append(out, "rebuy")
			}
		}
		want, held := fullLoadout(row.ID)
		switch {
		case held != (v.Loadout.Known == commander.KnownYes):
			out = append(out, "loadout held on one side only")
		case held && !sameLoadout(v.Loadout, want):
			out = append(out, "loadout")
		}
		if v.Power.Draw != commander.NotTheShipFlown {
			out = append(out, "draw")
		}

		if len(out) == 0 {
			c.Equal++
		}
		for _, field := range out {
			c.Differences = append(c.Differences, fmt.Sprintf("stored ships, position %d: %s", i, field))
		}
	}

	if flownByID != nil {
		c.FlownAsked = true
		var out []string
		if flownByID.Whose != commander.TheShipFlown {
			out = append(out, "whose")
		}
		if flownByID.Ship != flown.Ship {
			out = append(out, "ship")
		}
		if !sameLoadout(withoutPowerMW(flownByID.Loadout), withoutPowerMW(flown.Loadout)) {
			out = append(out, "loadout")
		}
		a, b := flownByID.Power, flown.Power
		if a.Capacity != b.Capacity || a.CapacityMW != b.CapacityMW || a.CapacitySource != b.CapacitySource {
			out = append(out, "capacity")
		}
		c.FlownEqual = len(out) == 0
		for _, field := range out {
			c.Differences = append(c.Differences, "ship flown: "+field)
		}
	}
	return c
}

// sameStoredShip says whether the ship of a view asked by an id is the
// stored ship of the full read: the same id, type code, name and ident.
func sameStoredShip(ship commander.ShipIdentity, s commander.StoredShip) bool {
	return ship.ID == commander.Some(s.ID) && ship.TypeCode == s.TypeCode && ship.Name == s.Name && ship.Ident == s.Ident
}

// sameRebuy says whether two stored rows give the same rebuy cost, with the
// same time.
func sameRebuy(a, b commander.StoredShip) bool {
	return a.Rebuy == b.Rebuy && sameTime(a.RebuyAsOf, b.RebuyAsOf)
}

// sameTime says whether two times that may not be given are the same.
func sameTime(a, b commander.Opt[time.Time]) bool {
	return a.Given == b.Given && a.Value.Equal(b.Value)
}

// sameLoadout says whether two loadouts are equal, whole: their times as
// instants, and every other part as it is.
func sameLoadout(a, b commander.Loadout) bool {
	if !a.AsOf.Equal(b.AsOf) || !a.ModulesChangedAt.Equal(b.ModulesChangedAt) {
		return false
	}
	a.AsOf, b.AsOf = time.Time{}, time.Time{}
	a.ModulesChangedAt, b.ModulesChangedAt = time.Time{}, time.Time{}
	return reflect.DeepEqual(a, b)
}

// withoutPowerMW returns a copy of a loadout with no module's PowerMW: the
// figure a view of the ship flown takes from ModulesInfo.json, which this
// check does not compare.
func withoutPowerMW(l commander.Loadout) commander.Loadout {
	if l.Modules == nil {
		return l
	}
	l.Modules = append([]commander.Fitted(nil), l.Modules...)
	for i := range l.Modules {
		l.Modules[i].PowerMW = commander.Opt[float64]{}
	}
	return l
}

// shipLoadoutsTaking is one taking of the views and of the State of the
// whole look-back.
type shipLoadoutsTaking struct {
	ships     commander.StoredShipsView
	byID      []commander.LoadoutView // one for each stored ship, in the list's order
	flown     commander.LoadoutView   // the view of Loadout
	flownByID *commander.LoadoutView  // nil when the ship flown or its id is not known
	full      *commander.State
}

// oneShipLoadoutsReading says whether a taking is one reading of the folder:
// every view and the State read the same newest journal line. It looks at
// what was read, never at what a view says of a ship.
func oneShipLoadoutsReading(p shipLoadoutsTaking) bool {
	at := p.full.AsOf()
	metas := []commander.Meta{p.ships.Meta, p.flown.Meta}
	for _, v := range p.byID {
		metas = append(metas, v.Meta)
	}
	if p.flownByID != nil {
		metas = append(metas, p.flownByID.Meta)
	}
	for _, m := range metas {
		if !m.AsOf.Equal(at) {
			return false
		}
	}
	return true
}

// takeShipLoadouts asks the Trackers over opts' folder, each with a reader
// of its own made with opts, and replays the files the cap admits through
// one State. Its error is the reader's or the Tracker's; word it with
// folderFailure.
func takeShipLoadouts(ctx context.Context, opts journal.Options, now func() time.Time) (shipLoadoutsTaking, error) {
	tracker := func() *commander.Tracker { return commander.NewTracker(journal.New(opts), now) }
	var p shipLoadoutsTaking
	var err error
	if p.ships, err = tracker().StoredShips(ctx); err != nil {
		return p, err
	}
	for _, s := range p.ships.StoredShips.Ships {
		v, err := tracker().LoadoutOfShip(ctx, s.ID)
		if err != nil {
			return p, err
		}
		p.byID = append(p.byID, v)
	}
	if p.flown, err = tracker().Loadout(ctx); err != nil {
		return p, err
	}
	if ship := p.flown.Ship; ship.Known == commander.KnownYes && ship.ID.Given {
		v, err := tracker().LoadoutOfShip(ctx, ship.ID.Value)
		if err != nil {
			return p, err
		}
		p.flownByID = &v
	}
	batches, err := readFolder(ctx, opts.Dir)
	if err != nil {
		return p, err
	}
	p.full = commander.NewState()
	for _, b := range withinLookBack(batches) {
		p.full.ApplyBatch(b)
	}
	return p, nil
}

// liveShipLoadoutsFolder takes the views and the State over opts' journal
// folder until they are one reading, at most shipLoadoutsTries times, and
// judges them at one clock time, now's when the taking starts; every reader
// it makes is made with opts. With no taking of one reading, the count says
// so and holds no failure.
func liveShipLoadoutsFolder(ctx context.Context, opts journal.Options, now func() time.Time) (shipLoadoutsCount, error) {
	for try := 1; try <= shipLoadoutsTries; try++ {
		at := now()
		clock := func() time.Time { return at }
		p, err := takeShipLoadouts(ctx, opts, clock)
		if err != nil {
			return shipLoadoutsCount{Tries: try}, err
		}
		if !oneShipLoadoutsReading(p) {
			continue
		}
		c := judgeShipLoadouts(p.ships.StoredShips, p.byID, p.full.StoredShips(at), p.full.LoadoutOf, p.flown, p.flownByID)
		c.Stable, c.Tries = true, try
		if len(p.byID) > 0 {
			c.Walked = p.byID[0].Counts.FilesWalked
		}
		return c, nil
	}
	return shipLoadoutsCount{Tries: shipLoadoutsTries}, nil
}

// TestLiveShipLoadouts runs the ship loadout comparison over the real
// journal folder, on the real clock. It passes when every stored ship's
// answer by its id equals what the full read of the look-back gives, and the
// ship flown's by its id what Loadout gives; when no list of stored ships is
// held or none is stored; and when no taking of one reading could be read.
// It logs one line of counts, and on a failure what disagreed, by list,
// position and field.
func TestLiveShipLoadouts(t *testing.T) {
	dir := journalFolder(t)
	c, err := liveShipLoadoutsFolder(t.Context(), journal.Options{Dir: dir}, time.Now)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
