package livecheck

import (
	"context"
	"fmt"
	"math"
	"strings"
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

// The rank rule: the third roll of the grade equal to the player's rank with
// an engineer raises that rank by one. It is the rule engineering counts a
// plan by, and engineering.RankRiseRolls is its figure here too, so the rule
// under test is the planner's own. A rank that rises sooner is no failure; one
// that is still the same after its third such roll is.
//
// Only a roll at the engineer's own base is judged. Whether a roll at a remote
// workshop, from a pinned blueprint, counts toward a rank is not known, so a
// rank that did not rise after rolls elsewhere shows nothing.

// rankRisesCount is what the replay found of the rank rule, in counts.
type rankRisesCount struct {
	Rises int // ranks higher than the one held before

	// The rises, by how many rolls at the base of the grade equal to the
	// rank came before them. A rise of a rank counted in Late is in none of
	// the three.
	OnThird int // as many as raise a rank by the rule
	Sooner  int // fewer, and at least one
	NoRoll  int // none

	Late int // ranks that had not risen after as many such rolls as the rule asks

	// Every roll of a blueprint, by where it was made.
	RollsAtBase int // at the base of the roll's engineer
	Elsewhere   int // anywhere else, or where the place or the engineer is not known
}

// String is the one line the replay logs of the rank rule. It holds counts
// only.
func (c rankRisesCount) String() string {
	return fmt.Sprintf("replay rank rises: rises=%d on_third=%d sooner=%d no_roll=%d late=%d rolls_at_base=%d elsewhere=%d",
		c.Rises, c.OnThird, c.Sooner, c.NoRoll, c.Late, c.RollsAtBase, c.Elsewhere)
}

// failure says why the counts do not hold the rank rule, with counts only, or
// is empty when they do.
func (c rankRisesCount) failure() string {
	switch {
	case c.Late > 0:
		return fmt.Sprintf("ranks that had not risen after %d rolls of the grade equal to them at the engineer's base: %d", engineering.RankRiseRolls, c.Late)
	case c.OnThird == 0:
		return fmt.Sprintf("no rank rose on roll %d of the grade equal to it, so the rank rule was not tested", engineering.RankRiseRolls)
	}
	return ""
}

// rankOf names one commander's rank with one engineer.
type rankOf struct {
	commander string
	engineer  gamedata.EngineerID
}

// rankSince is a rank held and what was rolled since it last changed.
type rankSince struct {
	rank  int
	rolls int  // the rolls at the base of the grade equal to the rank
	late  bool // the rank is counted in Late
}

// rankReplay counts the rises of ranks over a State that is given one event
// at a time.
type rankReplay struct {
	count rankRisesCount
	state *commander.State
	held  map[rankOf]*rankSince
}

// replayRankRisesFolder reads the journal folder dir whole and counts its
// rises of ranks.
func replayRankRisesFolder(ctx context.Context, dir string) (rankRisesCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return rankRisesCount{}, err
	}
	return replayRankRises(batches), nil
}

// replayRankRises applies batches, oldest first, to a new State one event at
// a time. It judges each roll against what the State held just before it, and
// reads the ranks from the State just after each line of engineer progress.
// The State applies no line of a Legacy file, so what it holds says nothing
// of one: a roll there is elsewhere, and no rank is read there.
func replayRankRises(batches []commander.Batch) rankRisesCount {
	r := rankReplay{state: commander.NewState(), held: map[rankOf]*rankSince{}}
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		r.state.ApplyBatch(b) // the facts of the file, then its events one at a time
		legacy := ofLegacyFile(b.Header)
		for _, e := range events {
			if roll, ok := e.(commander.ModuleEngineered); ok {
				r.roll(roll, legacy)
			}
			r.state.Apply(e)
			if legacy {
				continue
			}
			switch e.(type) {
			case commander.EngineersListed:
				r.ranks(true)
			case commander.EngineerUpdated:
				r.ranks(false)
			}
		}
	}
	return r.count
}

// ofLegacyFile says whether a file's header names a version of the game below
// 4, whose files the State does not apply.
func ofLegacyFile(h commander.Header) bool {
	return h.Known && gamedata.VersionAtLeast(h.GameVersion, "0") && !gamedata.VersionAtLeast(h.GameVersion, "4")
}

// roll counts one roll of a blueprint, and, when it is at the base and of the
// grade equal to the rank held, counts it toward that rank's rise. One such
// roll more than the rule asks finds the rank late.
func (r *rankReplay) roll(roll commander.ModuleEngineered, legacy bool) {
	if apply := roll.ApplyExperimentalEffect; apply.Given && apply.Value != "" {
		return
	}
	if legacy || !atBaseOf(r.state, roll.Engineering.EngineerID) {
		r.count.Elsewhere++
		return
	}
	r.count.RollsAtBase++
	rank, ok := rankHeld(r.state, roll)
	if level := roll.Engineering.Level; !ok || rank >= engineering.MaxRank || !level.Given || level.Value != rank {
		return
	}
	since := r.since(roll.Engineering.EngineerID.Value)
	if since == nil {
		return
	}
	r.judgeLate(since)
	since.rolls++
}

// ranks compares every rank the State holds for the current commander with
// the one held before, after a line of engineer progress. The first rank held
// for an engineer is no rise. A rank that is the same again keeps its count
// of rolls, and in a login's list it is late when that count is full.
func (r *rankReplay) ranks(inList bool) {
	for _, st := range r.state.Engineers().Named {
		if !st.Rank.Given {
			continue
		}
		since := r.since(st.ID)
		switch {
		case since == nil:
			name, _ := r.state.Commander()
			r.held[rankOf{name, st.ID}] = &rankSince{rank: st.Rank.Value}
		case st.Rank.Value == since.rank:
			if inList {
				r.judgeLate(since)
			}
		default:
			if st.Rank.Value > since.rank {
				r.rise(*since)
			}
			*since = rankSince{rank: st.Rank.Value}
		}
	}
}

// since returns the current commander's rank with an engineer, or nil when
// none has been held.
func (r *rankReplay) since(id gamedata.EngineerID) *rankSince {
	name, _ := r.state.Commander()
	return r.held[rankOf{name, id}]
}

// judgeLate counts a rank that has not risen after as many rolls as the rule
// asks, once.
func (r *rankReplay) judgeLate(since *rankSince) {
	if since.rolls >= engineering.RankRiseRolls && !since.late {
		since.late = true
		r.count.Late++
	}
}

// rise counts a rise from a rank, by what was rolled at it.
func (r *rankReplay) rise(from rankSince) {
	r.count.Rises++
	switch {
	case from.late: // counted in Late, and in none of the three
	case from.rolls == 0:
		r.count.NoRoll++
	case from.rolls < engineering.RankRiseRolls:
		r.count.Sooner++
	default:
		r.count.OnThird++
	}
}

// atBaseOf says whether the State places the player at the base of the
// engineer id: in the system and at the station the engineers table gives,
// compared without regard to capitals. It is false when the place is not
// known, or no table holds the engineer.
func atBaseOf(s *commander.State, id commander.Opt[commander.EngineerID]) bool {
	if !id.Given {
		return false
	}
	e, ok := gamedata.EngineerByID(id.Value)
	p := s.Place()
	return ok && p.Known == commander.KnownYes &&
		strings.EqualFold(p.System, e.System) && strings.EqualFold(p.Station, e.Base)
}

// TestReplayRolls runs the roll replay over the real journal folder. It
// passes when every case matches and there is at least one, and when no rank
// rose later than the rank rule says and at least one rose on the roll it
// names. It logs one line of counts, one of the rolls set aside by why and one
// of the rises of ranks, and on a mismatch the counts of what disagreed.
func TestReplayRolls(t *testing.T) {
	dir := journalFolder(t)
	batches, err := readFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	c, ranks := replayRolls(batches), replayRankRises(batches)
	t.Log(c)
	t.Log(c.setAside())
	t.Log(ranks)
	if c.Cases == 0 {
		t.Error("no roll of a blueprint followed a module and a rank held, so the roll rule was not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d rolls raised the progress by other than the roll rule's step; what disagreed: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
	if failure := ranks.failure(); failure != "" {
		t.Error(failure)
	}
}
