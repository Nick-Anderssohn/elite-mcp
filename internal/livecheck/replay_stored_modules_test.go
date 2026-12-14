package livecheck

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The stored-module replay: every list of stored modules the game writes,
// against the stored modules the server held for that commander just before
// it. It replays a journal folder through commander.State, the one
// implementation of the rules, one event at a time, so the rules under test
// are those the Tracker runs.
//
// What it compares is fixed by docs/plan-milestone-2.md (in git at 2ee39ee), section 11, and the
// fleet cycle's plan, and may not change to get a pass. The two lists are
// compared as wholes, whatever their order: each module's code; where it is,
// as a market id, or that it is in transit; and its blueprint, grade and
// progress. Whether a module is hot is not compared: the game's update
// 4.5.0.0 writes it nowhere, and the server no longer reads it. The storage
// slot, which a module stored since the last list does not have, and the transfer cost and time, which
// depend on where the list was written, are not compared. Nothing else is
// left out: the engineering of a module held as not known; and the place of
// a module held as in transit with no arrival, because its fetch was not
// held. Whether a module held is in transit is judged at the time of the list
// line being compared, never on the clock of the test. The first list of a
// commander is set aside: nothing was held.
//
// The game's list is read from its line, as the game wrote it. The modules
// held are paired with the list's in turn: first every pair that agrees on
// everything compared, the modules held with nothing left out first; then a
// module held and one listed of the same storage slot; then of the same
// code. A module left without a pair is held and not listed, or listed and
// not held.
//
// One module held and left without a pair is set aside, by the rule for a
// kind of module the game has removed (setAsideAsRemoved): one of a kind
// gamedata.RemovedIn names, when the file that holds the list has a header
// whose version is at least the update that removed the kind. The game takes
// such a module without writing a line. It is counted in RemovedKind and
// nowhere else. A module of any other kind held and not listed, and a removed
// kind's module that a list of an older build or of a file whose header is
// not known lacks, are mismatches as before.

// storedModulesCount is what the stored-module replay found, in counts.
type storedModulesCount struct {
	Cases           int // lists of a commander whose stored modules were held
	Matched         int // cases in which every module compared agreed
	SetAside        int // lists of a commander whose stored modules were not held
	ModulesCompared int // pairs and modules left without a pair, over every case

	// The modules that disagreed, by what disagreed. A pair whose code
	// differs is counted there alone.
	WrongCode        int
	WrongPlace       int
	WrongBlueprint   int
	WrongGrade       int
	WrongProgress    int
	HeldAndNotListed int
	ListedAndNotHeld int

	// RemovedKind counts the modules held set aside by the rule for a
	// removed kind, over every case. They are counted in no other figure.
	RemovedKind int
}

// String is the one line the replay logs. It holds counts only.
func (c storedModulesCount) String() string {
	return fmt.Sprintf("replay stored modules: cases=%d matched=%d set_aside=%d modules_compared=%d removed_kind=%d",
		c.Cases, c.Matched, c.SetAside, c.ModulesCompared, c.RemovedKind)
}

// mismatches names what disagreed, with counts only.
func (c storedModulesCount) mismatches() string {
	return fmt.Sprintf("code=%d place=%d blueprint=%d grade=%d progress=%d held_and_not_listed=%d listed_and_not_held=%d",
		c.WrongCode, c.WrongPlace, c.WrongBlueprint, c.WrongGrade, c.WrongProgress, c.HeldAndNotListed, c.ListedAndNotHeld)
}

// replayStoredModulesFolder reads the journal folder dir whole and replays
// it.
func replayStoredModulesFolder(ctx context.Context, dir string) (storedModulesCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return storedModulesCount{}, err
	}
	return replayStoredModules(batches), nil
}

// replayStoredModules applies batches, oldest first, to a new State one event
// at a time. A case is a list the State applied for a commander whose stored
// modules it already held: the modules held just before the list, judged at
// the list's time, are compared with the list's line. A list the State did
// not apply, such as one of a Legacy file or one before any login, is no
// case: after it the State holds no list of the line's time.
func replayStoredModules(batches []commander.Batch) storedModulesCount {
	var c storedModulesCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			list, isList := e.(commander.StoredModulesListed)
			if !isList {
				s.Apply(e)
				continue
			}
			held := s.StoredModules(list.At)
			s.Apply(e)
			if after := s.StoredModules(list.At); after.Known != commander.KnownYes || !after.ListedAt.Equal(list.At) {
				continue // not applied
			}
			if held.Known != commander.KnownYes {
				c.SetAside++
				continue
			}
			c.judge(held.Modules, list.Items, b.Header)
		}
	}
	return c
}

// moduleFacts are what the replay compares of one module, on either side.
type moduleFacts struct {
	code       string // in normal form
	slot       commander.Opt[int]
	placeKnown bool // false for a module held in transit with no arrival
	inTransit  bool
	market     commander.Opt[commander.MarketID]
	engKnown   bool   // false for a module held whose engineering is not known
	blueprint  string // in normal form; "" for none
	grade      commander.Opt[int]
	progress   commander.Opt[float64]
}

// heldFacts are the facts of a module held, at the list's time.
func heldFacts(m commander.StoredModule) moduleFacts {
	f := moduleFacts{
		code: m.Code, slot: m.StorageSlot,
		placeKnown: !m.Place.InTransit || m.Place.ArrivesAt.Given,
		inTransit:  m.Place.InTransit,
		engKnown:   m.Engineering.Known == commander.KnownYes,
	}
	if !f.inTransit {
		f.market = m.Place.Station.MarketID
	}
	if f.engKnown {
		f.blueprint = gamedata.Normalize(m.Engineering.Blueprint.Value)
		if f.blueprint != "" {
			f.grade, f.progress = m.Engineering.Grade, m.Engineering.Progress
		}
	}
	return f
}

// listedFacts are the facts of a module as the game's list gives it.
func listedFacts(m commander.ListedModule) moduleFacts {
	f := moduleFacts{
		code: gamedata.Normalize(m.Name), slot: m.StorageSlot,
		placeKnown: true, inTransit: m.InTransit.Value, engKnown: true,
		blueprint: gamedata.Normalize(m.Engineering.Blueprint.Value),
	}
	if !f.inTransit {
		f.market = m.MarketID
	}
	if f.blueprint != "" {
		f.grade, f.progress = m.Engineering.Level, m.Engineering.Quality
	}
	return f
}

// moduleDiff is what disagrees between a module held and one listed.
type moduleDiff struct {
	code, place, blueprint, grade, progress bool
}

// none says whether nothing disagrees.
func (d moduleDiff) none() bool { return d == moduleDiff{} }

// diffModules compares a module held with one listed, leaving out what the
// module held does not know. A pair whose code differs disagrees on that
// alone.
func diffModules(h, g moduleFacts) moduleDiff {
	if h.code != g.code {
		return moduleDiff{code: true}
	}
	var d moduleDiff
	if h.placeKnown {
		d.place = h.inTransit != g.inTransit || h.market != g.market
	}
	if h.engKnown {
		d.blueprint = h.blueprint != g.blueprint
		d.grade = h.grade != g.grade
		d.progress = !sameOptNumber(h.progress, g.progress)
	}
	return d
}

// judge counts one case: the modules held against the game's list, which is
// in a file of header header.
func (c *storedModulesCount) judge(heldModules []commander.StoredModule, listed []commander.ListedModule, header commander.Header) {
	held := make([]moduleFacts, len(heldModules))
	for i, m := range heldModules {
		held[i] = heldFacts(m)
	}
	// The modules held with nothing left out are paired first, so that one
	// that cannot be told apart does not take another's pair.
	slices.SortStableFunc(held, func(a, b moduleFacts) int {
		return cmp.Compare(partsLeftOut(a), partsLeftOut(b))
	})
	game := make([]moduleFacts, len(listed))
	for i, m := range listed {
		game[i] = listedFacts(m)
	}
	heldPaired, gamePaired := make([]bool, len(held)), make([]bool, len(game))
	matched := true
	pair := func(i, j int) {
		heldPaired[i], gamePaired[j] = true, true
		c.ModulesCompared++
		if d := diffModules(held[i], game[j]); !d.none() {
			c.count(d)
			matched = false
		}
	}
	// pairWhere pairs each module held left with the first module listed left
	// that ok accepts.
	pairWhere := func(ok func(h, g moduleFacts) bool) {
		for i := range held {
			if heldPaired[i] {
				continue
			}
			for j := range game {
				if !gamePaired[j] && ok(held[i], game[j]) {
					pair(i, j)
					break
				}
			}
		}
	}
	pairWhere(func(h, g moduleFacts) bool { return diffModules(h, g).none() })
	pairWhere(func(h, g moduleFacts) bool { return h.slot.Given && h.slot == g.slot })
	pairWhere(func(h, g moduleFacts) bool { return h.code == g.code })
	for i := range held {
		if heldPaired[i] {
			continue
		}
		if setAsideAsRemoved(held[i].code, header) {
			c.RemovedKind++
			continue
		}
		c.ModulesCompared++
		c.HeldAndNotListed++
		matched = false
	}
	for j := range game {
		if !gamePaired[j] {
			c.ModulesCompared++
			c.ListedAndNotHeld++
			matched = false
		}
	}
	c.Cases++
	if matched {
		c.Matched++
	}
}

// partsLeftOut is how many parts of a module held the comparison leaves out.
func partsLeftOut(f moduleFacts) int {
	n := 0
	if !f.placeKnown {
		n++
	}
	if !f.engKnown {
		n++
	}
	return n
}

// count counts what disagreed in a pair.
func (c *storedModulesCount) count(d moduleDiff) {
	for _, x := range []struct {
		differs bool
		n       *int
	}{
		{d.code, &c.WrongCode}, {d.place, &c.WrongPlace}, {d.blueprint, &c.WrongBlueprint},
		{d.grade, &c.WrongGrade}, {d.progress, &c.WrongProgress},
	} {
		if x.differs {
			*x.n++
		}
	}
}

// TestReplayStoredModules runs the stored-module replay over the real
// journal folder. It passes when every case matches and there is at least
// one. It logs one line of counts, and on a mismatch the counts of what
// disagreed.
func TestReplayStoredModules(t *testing.T) {
	dir := journalFolder(t)
	c, err := replayStoredModulesFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no list of stored modules followed an earlier one of its commander, so the stored-module rules were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d lists of stored modules disagree with the modules held; modules that disagree: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
}
