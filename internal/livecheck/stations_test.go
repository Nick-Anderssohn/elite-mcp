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

// The station comparison: the two stored answers, asked of the Tracker,
// against what a full read of the look-back gives. One Tracker over the
// folder is asked for the stored modules and another for the stored ships.
// Every journal file the walk's cap admits, those whose name time is no more
// than commander.LookBack before the newest file's, is replayed through one
// commander.State, as the replays do, and that State is asked for the same
// two lists at the same clock time. Each pair must be equal: the same stored
// things, in the same order, every one with the same place (system, station
// name or none, market, in transit or not, arrival), the same engineering,
// and for a ship the same name and ident. Since the two stored questions read
// every journal file inside the look-back, their answers must not depend on
// how far a walk went.
//
// The game may write while the check runs. A taking is judged only when it
// is one reading: the two views and the State read the same newest journal
// line. That is decided by what was read, never by what a view says of a
// stored thing. A taking that is not one reading is taken again, at most
// stationsTries times in all; after that the check passes, and its line says
// no stable taking was read.
//
// What it compares is fixed by the tuning cycle's plan, and may not change
// to get a pass.

// stationsTries is the most times the views and the State are taken.
const stationsTries = 3

// stationsCount is what the station comparison found, in counts, and what
// disagreed, as the name of a list, a position and a field. It holds no
// value of a view.
type stationsCount struct {
	Stable bool // a taking of one reading was judged
	Tries  int  // how many times the views and the State were taken

	ModuleList bool // the Tracker holds a list of stored modules
	ShipList   bool // the Tracker holds a list of stored ships

	// Of what the Tracker answers.
	Modules         int // stored modules
	Ships           int // stored ships
	WithMarket      int // stored modules and ships with a market id
	Named           int // of those, the ones whose station has a name
	InTransit       int // stored modules and ships in transit
	WithDestination int // of those, the ones with a destination
	ShipsWithIdent  int // stored ships with an ident

	WalkedModules int // journal files the Tracker asked for the stored modules read
	WalkedShips   int // journal files the Tracker asked for the stored ships read

	// What disagreed: each "list, position: field", in words of this test's
	// own and positions.
	Differences []string
}

// String is the one line the check logs. It holds counts only.
func (c stationsCount) String() string {
	return fmt.Sprintf("live stations: stable=%d tries=%d module_list=%d ship_list=%d modules=%d ships=%d with_market=%d named=%d "+
		"in_transit=%d with_destination=%d ships_with_ident=%d walked_modules=%d walked_ships=%d",
		b2i(c.Stable), c.Tries, b2i(c.ModuleList), b2i(c.ShipList), c.Modules, c.Ships, c.WithMarket, c.Named,
		c.InTransit, c.WithDestination, c.ShipsWithIdent, c.WalkedModules, c.WalkedShips)
}

// failures returns what is wrong; none when it passes. A count of no stable
// taking has none.
func (c stationsCount) failures() []string {
	if !c.Stable {
		return nil
	}
	return c.Differences
}

// judgeStations judges one reading: the stored modules and ships the
// Tracker answered against those of the State that replayed the whole
// look-back. It is a pure function of the four lists.
func judgeStations(modules commander.StoredModules, ships commander.StoredShips, fullModules commander.StoredModules, fullShips commander.StoredShips) stationsCount {
	c := stationsCount{ModuleList: modules.Known == commander.KnownYes, ShipList: ships.Known == commander.KnownYes}
	if c.ModuleList != (fullModules.Known == commander.KnownYes) {
		c.Differences = append(c.Differences, "stored modules: list held on one side only")
	}
	if c.ShipList != (fullShips.Known == commander.KnownYes) {
		c.Differences = append(c.Differences, "stored ships: list held on one side only")
	}

	for _, m := range modules.Modules {
		c.Modules++
		c.countPlace(m.Place)
	}
	for _, s := range ships.Ships {
		c.Ships++
		c.countPlace(s.Place)
		if s.Ident.Given {
			c.ShipsWithIdent++
		}
	}

	c.Differences = append(c.Differences, compareRows("stored modules", len(modules.Modules), len(fullModules.Modules), func(i int) []string {
		a, b := modules.Modules[i], fullModules.Modules[i]
		out := placeDifferences(a.Place, b.Place)
		if a.Code != b.Code || a.StorageSlot != b.StorageSlot {
			out = append([]string{"module"}, out...)
		}
		if !reflect.DeepEqual(a.Engineering, b.Engineering) {
			out = append(out, "engineering")
		}
		return out
	})...)
	c.Differences = append(c.Differences, compareRows("stored ships", len(ships.Ships), len(fullShips.Ships), func(i int) []string {
		a, b := ships.Ships[i], fullShips.Ships[i]
		out := placeDifferences(a.Place, b.Place)
		if a.ID != b.ID || a.TypeCode != b.TypeCode {
			out = append([]string{"ship"}, out...)
		}
		if a.Name != b.Name {
			out = append(out, "name")
		}
		if a.Ident != b.Ident {
			out = append(out, "ident")
		}
		return out
	})...)
	return c
}

// countPlace counts where one stored thing is.
func (c *stationsCount) countPlace(p commander.StoredPlace) {
	if p.Station.MarketID.Given {
		c.WithMarket++
		if p.Station.Name.Given {
			c.Named++
		}
	}
	if p.InTransit {
		c.InTransit++
		if p.Station.System.Given || p.Station.MarketID.Given {
			c.WithDestination++
		}
	}
}

// compareRows compares two lists of rows position by position, with differ
// naming the fields that differ at a position held by both, and returns
// each difference as "list, position: field". A list longer than the other
// is one difference.
func compareRows(list string, got, full int, differ func(i int) []string) []string {
	var out []string
	if got != full {
		out = append(out, fmt.Sprintf("%s: %d stored things where the full read holds %d", list, got, full))
	}
	for i := range min(got, full) {
		for _, field := range differ(i) {
			out = append(out, fmt.Sprintf("%s, position %d: %s", list, i, field))
		}
	}
	return out
}

// placeDifferences names the fields of a place that differ.
func placeDifferences(a, b commander.StoredPlace) []string {
	var out []string
	if a.Station.System != b.Station.System {
		out = append(out, "system")
	}
	if a.Station.Name != b.Station.Name {
		out = append(out, "station")
	}
	if a.Station.MarketID != b.Station.MarketID {
		out = append(out, "market")
	}
	if a.InTransit != b.InTransit {
		out = append(out, "in_transit")
	}
	if a.ArrivesAt.Given != b.ArrivesAt.Given || !a.ArrivesAt.Value.Equal(b.ArrivesAt.Value) {
		out = append(out, "arrives_at")
	}
	return out
}

// stationsTaking is one taking of the two views and of the State of the
// whole look-back.
type stationsTaking struct {
	modules commander.StoredModulesView
	ships   commander.StoredShipsView
	full    *commander.State
}

// oneStationsReading says whether a taking is one reading of the folder: the
// two views and the State read the same newest journal line. It looks at
// what was read, never at what a view says of a stored thing.
func oneStationsReading(p stationsTaking) bool {
	return p.modules.AsOf.Equal(p.ships.AsOf) && p.modules.AsOf.Equal(p.full.AsOf())
}

// withinLookBack returns the batches of a folder, oldest first, that the
// walk's cap admits: from the newest back to the first whose name time is
// more than commander.LookBack before the newest file's, which is not used,
// as the Tracker's walk stops there.
func withinLookBack(batches []commander.Batch) []commander.Batch {
	if len(batches) == 0 {
		return nil
	}
	newest := batches[len(batches)-1].File.NameTime
	first := len(batches)
	for first > 0 && newest.Sub(batches[first-1].File.NameTime) <= commander.LookBack {
		first--
	}
	return batches[first:]
}

// takeStations asks the two Trackers over dir, each with its own reader, and
// replays the files the cap admits through one State. Its error is the
// reader's or the Tracker's; word it with folderFailure.
func takeStations(ctx context.Context, dir string, now func() time.Time) (stationsTaking, error) {
	var p stationsTaking
	var err error
	if p.modules, err = commander.NewTracker(journal.New(journal.Options{Dir: dir}), now).StoredModules(ctx); err != nil {
		return p, err
	}
	if p.ships, err = commander.NewTracker(journal.New(journal.Options{Dir: dir}), now).StoredShips(ctx); err != nil {
		return p, err
	}
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return p, err
	}
	p.full = commander.NewState()
	for _, b := range withinLookBack(batches) {
		p.full.ApplyBatch(b)
	}
	return p, nil
}

// liveStationsFolder takes the two views and the State over the journal
// folder dir until they are one reading, at most stationsTries times, and
// judges them at one clock time, now's when the taking starts. With no
// taking of one reading, the count says so and holds no failure.
func liveStationsFolder(ctx context.Context, dir string, now func() time.Time) (stationsCount, error) {
	for try := 1; try <= stationsTries; try++ {
		at := now()
		clock := func() time.Time { return at }
		p, err := takeStations(ctx, dir, clock)
		if err != nil {
			return stationsCount{Tries: try}, err
		}
		if !oneStationsReading(p) {
			continue
		}
		c := judgeStations(p.modules.StoredModules, p.ships.StoredShips, p.full.StoredModules(at), p.full.StoredShips(at))
		c.Stable, c.Tries = true, try
		c.WalkedModules = p.modules.Counts.FilesWalked
		c.WalkedShips = p.ships.Counts.FilesWalked
		return c, nil
	}
	return stationsCount{Tries: stationsTries}, nil
}

// TestLiveStations runs the station comparison over the real journal
// folder, on the real clock. It passes when each stored answer equals what
// the full read of the look-back gives, when no list is held, and when no
// taking of one reading could be read. It logs one line of counts, and on a
// failure what disagreed, by list, position and field.
func TestLiveStations(t *testing.T) {
	dir := journalFolder(t)
	c, err := liveStationsFolder(t.Context(), dir, time.Now)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
