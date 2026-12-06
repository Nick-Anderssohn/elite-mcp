package livecheck

import (
	"context"
	"fmt"
	"math"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The roll replay: every roll of a blueprint in the journals, against the
// rise in progress the roll rule gives. It replays a journal folder through
// commander.State, the one implementation of the rules, one event at a time,
// so the module's engineering and the player's rank are those the Tracker
// would have held just before the roll. The step is engineering.RollStep,
// so the rule under test is the planner's own.
//
// What it compares is fixed by the engineering cycle's plan and may not
// change to get a pass, nor may ProgressTolerance widen. The progress
// expected is the progress held just before the roll, or nothing when the
// roll starts a new grade or a new blueprint, plus the step for the rank the
// player had with the roll's engineer just before it, and never above 1. A
// roll matches when its progress is within engineering.ProgressTolerance of
// that. These are set aside, and nothing else: a roll that applies an
// experimental effect; a roll on a grade that was already full; a roll on a
// slot whose engineering was not known, which is also a slot the server held
// no module of the roll's code in; and a roll with an engineer whose rank
// was not held.

// rollsReplayCount is what the roll replay found, in counts.
type rollsReplayCount struct {
	Cases    int // rolls of a blueprint judged against the rule
	Matched  int // cases whose progress was the one expected
	SetAside int // the rolls set aside, for any of the reasons below

	// The rolls set aside, by why.
	EffectRoll   int // the roll applied an experimental effect
	FullGrade    int // the grade rolled was already full
	NotKnownSlot int // the slot's engineering was not known
	RankNotHeld  int // the player's rank with the roll's engineer was not held

	// The cases that disagreed, and how.
	WrongRise         int // the progress was not the one expected
	GradeAboveRank    int // the rule does not offer the grade at the rank held
	NoGradeOrProgress int // the roll names no grade or no progress
}

// String is the one line the replay logs. It holds counts only.
func (c rollsReplayCount) String() string {
	return fmt.Sprintf("replay rolls: cases=%d matched=%d set_aside=%d", c.Cases, c.Matched, c.SetAside)
}

// setAside names why rolls were set aside, with counts only.
func (c rollsReplayCount) setAside() string {
	return fmt.Sprintf("replay rolls set aside: effect_roll=%d full_grade=%d not_known_slot=%d rank_not_held=%d",
		c.EffectRoll, c.FullGrade, c.NotKnownSlot, c.RankNotHeld)
}

// mismatches names what disagreed, with counts only.
func (c rollsReplayCount) mismatches() string {
	return fmt.Sprintf("wrong_rise=%d grade_above_rank=%d no_grade_or_progress=%d",
		c.WrongRise, c.GradeAboveRank, c.NoGradeOrProgress)
}

// replayRollsFolder reads the journal folder dir whole and replays it.
func replayRollsFolder(ctx context.Context, dir string) (rollsReplayCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return rollsReplayCount{}, err
	}
	return replayRolls(batches), nil
}

// replayRolls applies batches, oldest first, to a new State one event at a
// time, and judges each roll against what the State held just before it.
func replayRolls(batches []commander.Batch) rollsReplayCount {
	var c rollsReplayCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			if roll, ok := e.(commander.ModuleEngineered); ok {
				c.judge(s, roll)
			}
			s.Apply(e)
		}
	}
	return c
}

// judge counts one roll, against the State as it stood just before it.
func (c *rollsReplayCount) judge(s *commander.State, roll commander.ModuleEngineered) {
	if apply := roll.ApplyExperimentalEffect; apply.Given && apply.Value != "" {
		c.setAsideFor(&c.EffectRoll)
		return
	}
	held, ok := heldEngineering(s, roll)
	if !ok {
		c.setAsideFor(&c.NotKnownSlot)
		return
	}
	rank, ok := rankHeld(s, roll)
	if !ok {
		c.setAsideFor(&c.RankNotHeld)
		return
	}
	r := roll.Engineering
	if !r.Level.Given || !r.Quality.Given {
		c.mismatch(&c.NoGradeOrProgress)
		return
	}
	grade := r.Level.Value
	start := 0.0 // a new grade or a new blueprint starts from nothing
	if held.Engineered() && blueprintKey(held.BlueprintID, held.Blueprint) == blueprintKey(r.BlueprintID, r.BlueprintName) &&
		held.Grade.Given && held.Grade.Value == grade {
		start = held.Progress.Value
		if start >= 1-engineering.ProgressTolerance {
			c.setAsideFor(&c.FullGrade)
			return
		}
	}
	step, ok := engineering.RollStep(rank, grade)
	if !ok {
		c.mismatch(&c.GradeAboveRank)
		return
	}
	want := min(start+step, 1)
	if math.Abs(r.Quality.Value-want) > engineering.ProgressTolerance {
		c.mismatch(&c.WrongRise)
		return
	}
	c.Cases++
	c.Matched++
}

// setAsideFor counts a roll set aside, and why.
func (c *rollsReplayCount) setAsideFor(why *int) {
	c.SetAside++
	*why++
}

// mismatch counts a case that disagreed, and how.
func (c *rollsReplayCount) mismatch(how *int) {
	c.Cases++
	*how++
}

// heldEngineering returns the engineering the State held for the roll's
// module: the module in the roll's slot of the ship flown, when it has the
// roll's code. ok is false when no loadout is held for the ship, the slot
// holds no module of that code, or the module's engineering is not known.
func heldEngineering(s *commander.State, roll commander.ModuleEngineered) (commander.FittedEngineering, bool) {
	l := s.CurrentLoadout()
	if l.Known != commander.KnownYes {
		return commander.FittedEngineering{}, false
	}
	slot, code := gamedata.Normalize(roll.Slot), gamedata.Normalize(roll.Module)
	for _, f := range l.Modules {
		if gamedata.Normalize(f.Slot) == slot {
			if f.Code != code || f.Engineering.Known != commander.KnownYes {
				return commander.FittedEngineering{}, false
			}
			return f.Engineering, true
		}
	}
	return commander.FittedEngineering{}, false
}

// rankHeld returns the rank the State held for the player with the roll's
// engineer. ok is false when the roll names no engineer, no progress with
// the engineers is held, or it holds no rank with this one.
func rankHeld(s *commander.State, roll commander.ModuleEngineered) (int, bool) {
	id := roll.Engineering.EngineerID
	if !id.Given {
		return 0, false
	}
	eng := s.Engineers()
	if eng.Known != commander.KnownYes {
		return 0, false
	}
	st, named := eng.Of(id.Value)
	if !named || !st.Rank.Given {
		return 0, false
	}
	return st.Rank.Value, true
}

// blueprintKey returns the recipe family a blueprint id or journal name is
// of, or the name in normal form when the table finds neither: one blueprint
// written by its id on one line and by its name on another is one family.
func blueprintKey(id commander.Opt[commander.BlueprintID], name commander.Opt[string]) string {
	if b, ok := gamedata.BlueprintByJournal(id.Value, name.Value); ok {
		return b.Key
	}
	return gamedata.Normalize(name.Value)
}

// TestReplayRolls runs the roll replay over the real journal folder. It
// passes when every case matches and there is at least one. It logs one line
// of counts and one of the rolls set aside by why, and on a mismatch the
// counts of what disagreed.
func TestReplayRolls(t *testing.T) {
	dir := journalFolder(t)
	c, err := replayRollsFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	t.Log(c.setAside())
	if c.Cases == 0 {
		t.Error("no roll of a blueprint followed a module and a rank held, so the roll rule was not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d rolls raised the progress by other than the roll rule's step; what disagreed: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
}
