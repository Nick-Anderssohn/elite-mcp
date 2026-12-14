package livecheck

import (
	"context"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The loadout replay: every loadout line the game writes, against the
// loadout the server held for that ship just before it. It replays a journal
// folder through commander.State, the one implementation of the rules, one
// event at a time, so the rules under test are those the Tracker runs.
//
// What it compares is fixed by docs/plan-milestone-2.md (in git at 2ee39ee), section 11, and may
// not change to get a pass. For every slot that is not cosmetic, filled in
// the game's line or in the loadout held: the module's code; its blueprint,
// grade, progress and experimental effect; and each modified value, as
// numbers equal to within one part in a million. A slot filled in one and
// empty in the other is a mismatch. Health, ammunition, on or off, priority
// and the ship's figures, its rebuy cost among them, are not compared: no line
// reports the ammunition or the figures between two loadout lines, so the
// value held is by rule the older one. A part the loadout held says is
// not known since a change is not compared: that is the only reason a part
// is left out. The first loadout line of a ship is set aside: nothing was
// held.
//
// One slot more is set aside, by the rule for a kind of module the game has
// removed (setAsideAsRemoved): a slot the loadout held fills with a module of
// a kind gamedata.RemovedIn names, and the game's line leaves empty, when the
// file that holds the line has a header whose version is at least the update
// that removed the kind. The game takes such a module without writing a
// line. The slot is counted in RemovedKind and nowhere else. A slot the game
// fills with another module, a removed kind's slot emptied by a line of an
// older build or of a file whose header is not known, and a slot of any other
// kind emptied are mismatches as before.

// sameWithin is how near two numbers must be to be equal: one part in a
// million.
const sameWithin = 1e-6

// replayCount is what the replay found, in counts.
type replayCount struct {
	Cases         int // loadout lines of a ship whose loadout was held
	Matched       int // cases in which every slot compared agreed
	SetAside      int // loadout lines of a ship whose loadout was not held
	SlotsCompared int // slots compared, over every case

	// The slots that disagreed, by what disagreed. A slot whose code
	// differs is counted there alone.
	WrongCode          int
	WrongBlueprint     int
	WrongGrade         int
	WrongProgress      int
	WrongEffect        int
	WrongModifiedValue int
	FilledInOneOnly    int

	// RemovedKind counts the slots set aside by the rule for a removed
	// kind, over every case. They are counted in no other figure.
	RemovedKind int
}

// String is the one line the replay logs. It holds counts only.
func (c replayCount) String() string {
	return fmt.Sprintf("replay loadout: cases=%d matched=%d set_aside=%d slots_compared=%d removed_kind=%d",
		c.Cases, c.Matched, c.SetAside, c.SlotsCompared, c.RemovedKind)
}

// setAsideAsRemoved says whether a module of code that the server held and
// a line of the game no longer has is set aside by the rule for a removed
// kind: its kind is one the game has removed (gamedata.RemovedIn), and the
// header of the file that holds the line is known and gives a version at
// least the update that removed it (gamedata.VersionAtLeast). A module of a
// code no table holds is of no removed kind. The loadout and stored-module
// replays share it.
func setAsideAsRemoved(code string, h commander.Header) bool {
	if !h.Known {
		return false
	}
	m, ok := gamedata.ModuleByCode(code)
	if !ok {
		return false
	}
	update, removed := gamedata.RemovedIn(m.Group)
	return removed && gamedata.VersionAtLeast(h.GameVersion, update)
}

// mismatches names what disagreed, with counts only.
func (c replayCount) mismatches() string {
	return fmt.Sprintf("code=%d blueprint=%d grade=%d progress=%d effect=%d modified_value=%d slot_filled_in_one_only=%d",
		c.WrongCode, c.WrongBlueprint, c.WrongGrade, c.WrongProgress, c.WrongEffect, c.WrongModifiedValue, c.FilledInOneOnly)
}

// replayLoadoutFolder reads the journal folder dir whole and replays it.
func replayLoadoutFolder(ctx context.Context, dir string) (replayCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return replayCount{}, err
	}
	return replayLoadouts(batches), nil
}

// replayLoadouts applies batches, oldest first, to a new State one event at
// a time. A case is a loadout line the State applied for a ship whose
// loadout it already held: the loadout held just before the line is compared
// with the one the line gives, read from the State just after it. A line the
// State did not apply, such as one of a Legacy file or one before any login,
// is no case: after it the State holds no loadout of the line's time.
func replayLoadouts(batches []commander.Batch) replayCount {
	var c replayCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			line, isLoadout := e.(commander.ShipSeen)
			if !isLoadout {
				s.Apply(e)
				continue
			}
			held, wasHeld := s.LoadoutOf(line.ShipID)
			s.Apply(e)
			game, ok := s.LoadoutOf(line.ShipID)
			if !ok || !game.AsOf.Equal(line.At) {
				continue // not applied
			}
			if !wasHeld {
				c.SetAside++
				continue
			}
			c.judge(held, game, b.Header)
		}
	}
	return c
}

// judge counts one case: the loadout held against the game's, whose line is
// in a file of header h.
func (c *replayCount) judge(held, game commander.Loadout, h commander.Header) {
	hs, gs := bySlot(held), bySlot(game)
	slots := make([]string, 0, len(hs)+len(gs))
	for k := range hs {
		slots = append(slots, k)
	}
	for k := range gs {
		if _, ok := hs[k]; !ok {
			slots = append(slots, k)
		}
	}
	slices.Sort(slots)
	matched := true
	for _, k := range slots {
		hf, inHeld := hs[k]
		gf, inGame := gs[k]
		if inHeld && !inGame && setAsideAsRemoved(hf.Code, h) {
			c.RemovedKind++
			continue
		}
		c.SlotsCompared++
		if inHeld != inGame {
			c.FilledInOneOnly++
			matched = false
			continue
		}
		if !c.sameSlot(hf, gf) {
			matched = false
		}
	}
	c.Cases++
	if matched {
		c.Matched++
	}
}

// bySlot returns the slots of a loadout that are not cosmetic, by name in
// normal form.
func bySlot(l commander.Loadout) map[string]commander.Fitted {
	out := map[string]commander.Fitted{}
	for _, f := range l.Modules {
		if f.SlotKind != gamedata.SlotCosmetic {
			out[gamedata.Normalize(f.Slot)] = f
		}
	}
	return out
}

// sameSlot compares one slot filled in both, counts what differs, and says
// whether nothing did. The parts held as not known are not compared.
func (c *replayCount) sameSlot(held, game commander.Fitted) bool {
	if held.Code != game.Code {
		c.WrongCode++
		return false
	}
	h, g := held.Engineering, game.Engineering
	if h.Known != commander.KnownYes {
		return true
	}
	same := true
	differs := func(n *int) {
		*n++
		same = false
	}
	if !sameSymbol(h.Blueprint, g.Blueprint) {
		differs(&c.WrongBlueprint)
	}
	if h.Grade != g.Grade {
		differs(&c.WrongGrade)
	}
	if !sameOptNumber(h.Progress, g.Progress) {
		differs(&c.WrongProgress)
	}
	if h.EffectKnown == commander.KnownYes && !sameSymbol(h.Effect, g.Effect) {
		differs(&c.WrongEffect)
	}
	if h.ValuesKnown == commander.KnownYes && !sameValues(h.Values, g.Values) {
		differs(&c.WrongModifiedValue)
	}
	return same
}

// sameSymbol says whether two symbols are equal in normal form, an empty one
// and one not given being the same.
func sameSymbol(a, b commander.Opt[string]) bool {
	return gamedata.Normalize(a.Value) == gamedata.Normalize(b.Value)
}

// sameOptNumber says whether two numbers are both not given, or both given
// and equal to within one part in a million.
func sameOptNumber(a, b commander.Opt[float64]) bool {
	if a.Given != b.Given {
		return false
	}
	return !a.Given || sameNumber(a.Value, b.Value)
}

// sameNumber says whether two numbers are equal to within one part in a
// million of the larger.
func sameNumber(a, b float64) bool {
	return math.Abs(a-b) <= sameWithin*max(math.Abs(a), math.Abs(b))
}

// sameValues says whether two lists of modified values hold the same labels,
// each with the same value: as a number when either gives one, and as text
// otherwise.
func sameValues(a, b []commander.Modifier) bool {
	if len(a) != len(b) {
		return false
	}
	byLabel := map[string]commander.Modifier{}
	for _, m := range b {
		byLabel[gamedata.Normalize(m.Label)] = m
	}
	for _, m := range a {
		o, ok := byLabel[gamedata.Normalize(m.Label)]
		if !ok || !sameOptNumber(m.Value, o.Value) || m.ValueStr != o.ValueStr {
			return false
		}
	}
	return len(byLabel) == len(a)
}

// TestReplayLoadout runs the loadout replay over the real journal folder. It
// passes when every case matches and there is at least one. It logs one line
// of counts, and on a mismatch the counts of what disagreed.
func TestReplayLoadout(t *testing.T) {
	dir := journalFolder(t)
	c, err := replayLoadoutFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no loadout line followed an earlier one of its ship, so the loadout rules were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d loadout lines disagree with the loadout held; slots that disagree: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
}
