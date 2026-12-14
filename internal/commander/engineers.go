package commander

import (
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The player's progress with the engineers, and the rules that keep it
// between the game's own lists. Each rule is a row of
// docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4 ("Engineers, missions, ranks and
// vouchers"), or a rule of the engineers cycle's plan:
//
//   - The game writes the full list at every login. A list replaces
//     everything held about engineers: an engineer it does not name is one
//     the player has not met.
//   - Between two lists the game writes a line for one engineer that says
//     only what changed. It is merged into the entry held: it sets each
//     field it gives and keeps each field it leaves out. A line for an
//     engineer not held adds an entry.
//   - The percentage toward the next rank is the figure of the line that gave
//     it, with that line's time. A single line that changes the rank and
//     gives no percentage makes the figure held untrue, so it is not known
//     until a line gives one; a single line that leaves the rank as it was
//     keeps it. No rule works out how much it rises by.
//   - The stage and the rank each carry the time of the newest line that set
//     them.
//   - A stage the closed list does not hold is kept as the game wrote it, in
//     lower case, and an engineer whose id is in no table is kept, by the
//     name the journal gives. Neither is ever dropped; an answer that shows
//     one carries a warning (EngineerWarnings).
//   - Engineers are matched by id, never by name.
//
// The game can unlock an invitation with no line of its own, so a stage is
// as of the newest line that named the engineer, and can be one step behind
// the game until the next login's list.

// MaxNamedEngineers is the most engineers one question may name.
const MaxNamedEngineers = 5

// EngineerStage is the game's word for how far the player is with an
// engineer, in lower case. StageNotMet is the stage of an engineer the
// journal has never named.
type EngineerStage string

// The stages, in the order the player goes through them; barred is last.
const (
	StageNotMet     EngineerStage = "not_met"
	StageKnown      EngineerStage = "known"
	StageInvited    EngineerStage = "invited"
	StageAcquainted EngineerStage = "acquainted"
	StageUnlocked   EngineerStage = "unlocked"
	StageBarred     EngineerStage = "barred"
)

// AllEngineerStages returns the closed list of stages, StageNotMet first.
// Each call returns a new slice.
func AllEngineerStages() []EngineerStage {
	return []EngineerStage{StageNotMet, StageKnown, StageInvited, StageAcquainted, StageUnlocked, StageBarred}
}

// InList says whether the stage is one of AllEngineerStages.
func (s EngineerStage) InList() bool { return slices.Contains(AllEngineerStages(), s) }

// stageOf returns the stage the game wrote, in lower case.
func stageOf(written string) EngineerStage { return EngineerStage(strings.ToLower(written)) }

// EngineerReport is what one line reports of the player's progress with one
// engineer: an entry of a list, or a single line.
type EngineerReport struct {
	ID   EngineerID  // EngineerID
	Name Opt[string] // Engineer: the journal's name for the engineer
	// Stage is Progress, as the game writes it: Known, Invited, Acquainted,
	// Unlocked or Barred.
	Stage Opt[string]
	// Rank is the player's rank with the engineer, given once they are
	// unlocked.
	Rank Opt[int]
	// RankProgress is the percentage toward the next rank, 0 to 100.
	RankProgress Opt[int]
}

// EngineersListed is an EngineerProgress line with an Engineers list: the
// player's progress with every engineer they have dealt with, which the game
// writes at every login.
type EngineersListed struct {
	Stamp
	// Engineers is each entry of the list, in the line's order. An entry has
	// a rank and a percentage only once the engineer is unlocked.
	Engineers []EngineerReport
}

// EngineerUpdated is an EngineerProgress line for one engineer: what changed
// in the player's progress with them. The game has written three shapes of
// it: the stage alone, the stage with the rank, and the rank alone.
type EngineerUpdated struct {
	Stamp
	EngineerReport
}

// heldEngineers is one commander's progress with the engineers: the last
// list, with every single line merged since.
type heldEngineers struct {
	listed bool      // a list has been applied
	listAt time.Time // the time of the last list
	byID   map[EngineerID]heldEngineer
}

// heldEngineer is the progress held with one engineer. Each part carries the
// time of the newest line that set it.
type heldEngineer struct {
	name      Opt[string]
	stage     Opt[EngineerStage]
	stageAt   time.Time
	rank      Opt[int]
	rankAt    time.Time
	percent   Opt[int]
	percentAt time.Time
}

// list applies a full list: it replaces everything held.
func (h *heldEngineers) list(e EngineersListed) {
	h.byID = map[EngineerID]heldEngineer{}
	for _, r := range e.Engineers {
		var held heldEngineer
		held.set(r, e.At)
		h.byID[r.ID] = held
	}
	h.listed, h.listAt = true, e.At
}

// update merges a single line into the entry held, or adds one.
func (h *heldEngineers) update(e EngineerUpdated) {
	if h.byID == nil {
		h.byID = map[EngineerID]heldEngineer{}
	}
	held := h.byID[e.ID]
	held.merge(e.EngineerReport, e.At)
	h.byID[e.ID] = held
}

// set sets every part an entry of a list gives, at the list's time.
func (h *heldEngineer) set(r EngineerReport, at time.Time) {
	h.name = r.Name
	if r.Stage.Given {
		h.stage, h.stageAt = Some(stageOf(r.Stage.Value)), at
	}
	if r.Rank.Given {
		h.rank, h.rankAt = r.Rank, at
	}
	if r.RankProgress.Given {
		h.percent, h.percentAt = r.RankProgress, at
	}
}

// merge sets each part a single line gives and keeps each it leaves out. A
// rank that changes with no percentage leaves the percentage not known.
func (h *heldEngineer) merge(r EngineerReport, at time.Time) {
	if r.Name.Given {
		h.name = r.Name
	}
	if r.Stage.Given {
		h.stage, h.stageAt = Some(stageOf(r.Stage.Value)), at
	}
	if r.Rank.Given {
		if h.rank != r.Rank {
			h.percent, h.percentAt = Opt[int]{}, time.Time{}
		}
		h.rank, h.rankAt = r.Rank, at
	}
	if r.RankProgress.Given {
		h.percent, h.percentAt = r.RankProgress, at
	}
}

// EngineerStanding is the player's progress with one engineer the journal
// has named. Each part is given only when a line gave it, and carries the
// time of the newest line that set it.
type EngineerStanding struct {
	ID EngineerID
	// Engineer is what the engineers table says about them; InTable is false
	// when no table holds the id, and Engineer then holds only the id.
	Engineer gamedata.Engineer
	InTable  bool
	// Name is the latest name the journal gave the engineer. Show the
	// table's name when it has one: one engineer's is written with a
	// nickname.
	Name Opt[string]
	// Stage is in lower case. It is one of AllEngineerStages, or, when
	// Stage.Value.InList() is false, a word the game wrote that the list
	// lacks. An engineer the journal has never named is StageNotMet.
	Stage   Opt[EngineerStage]
	StageAt time.Time
	// Rank is the player's rank with the engineer.
	Rank   Opt[int]
	RankAt time.Time
	// RankProgress is the percentage toward the next rank, as the game last
	// wrote it, normally in a login's list; not known after the rank has
	// changed until the game writes it again.
	RankProgress   Opt[int]
	RankProgressAt time.Time
}

// Engineers is the player's progress with the engineers: the game's last
// list, with every single line merged since. Its values are set only when
// Known is KnownYes, which is once a list has been read.
type Engineers struct {
	Known Known
	// ListedAt is the time of the game's last list.
	ListedAt time.Time
	// Named is every engineer the list or a later line named, by id.
	Named []EngineerStanding
}

// Of returns the player's progress with an engineer, by id. named is false
// for an engineer the journal has not named: the player has not met them,
// and the standing's Stage is StageNotMet when a list is held.
func (e Engineers) Of(id EngineerID) (s EngineerStanding, named bool) {
	i := slices.IndexFunc(e.Named, func(s EngineerStanding) bool { return s.ID == id })
	if i >= 0 {
		return e.Named[i], true
	}
	s = standingOf(id, heldEngineer{})
	if e.Known == KnownYes {
		s.Stage = Some(StageNotMet)
	}
	return s, false
}

// standingOf returns the standing held with the engineer id.
func standingOf(id EngineerID, h heldEngineer) EngineerStanding {
	s := EngineerStanding{
		ID:    id,
		Name:  h.name,
		Stage: h.stage, StageAt: h.stageAt,
		Rank: h.rank, RankAt: h.rankAt,
		RankProgress: h.percent, RankProgressAt: h.percentAt,
	}
	s.Engineer, s.InTable = gamedata.EngineerByID(id)
	if !s.InTable {
		s.Engineer = gamedata.Engineer{ID: id}
	}
	return s
}

// view returns the progress held, as a copy.
func (h *heldEngineers) view() Engineers {
	out := Engineers{Known: KnownYes, ListedAt: h.listAt}
	for _, id := range slices.Sorted(maps.Keys(h.byID)) {
		out.Named = append(out.Named, standingOf(id, h.byID[id]))
	}
	return out
}

// Engineers returns the current commander's progress with the engineers.
// When no list is held for them, it is not written yet during a login still
// arriving, and otherwise not found, for the reason the walk back ended. A
// replay reads it one event at a time: just before a line, it is the
// progress the player had then.
func (s *State) Engineers() Engineers {
	c := s.current
	if c == nil || !c.engineers.listed {
		return Engineers{Known: s.reason(c, false)}
	}
	return c.engineers.view()
}

// EngineerWarnings returns the warnings an answer that shows the given
// progress and offers carries: how many of the engineers shown are in no
// table, how many have a stage the closed list lacks, each engineer shown
// whose table row is in doubt with its reason, and each offer in doubt with
// its reason, in the order given. A question's view does not add them itself,
// because only the answer knows what it shows.
func EngineerWarnings(progress []EngineerStanding, offers []gamedata.EngineerOffer) []Warning {
	var w, unsure []Warning
	unknown, odd := 0, 0
	for _, p := range progress {
		if !p.InTable {
			unknown++
		}
		if p.Stage.Given && !p.Stage.Value.InList() {
			odd++
		}
		if p.InTable && p.Engineer.Unsure != "" {
			unsure = append(unsure, Warning{Kind: WarnEngineerUnsure, Engineer: p.ID, Reason: p.Engineer.Unsure})
		}
	}
	if unknown > 0 {
		w = append(w, Warning{Kind: WarnEngineerNotInTable, Count: unknown})
	}
	if odd > 0 {
		w = append(w, Warning{Kind: WarnEngineerStageUnknown, Count: odd})
	}
	w = append(w, unsure...)
	for _, o := range offers {
		if o.Unsure != "" {
			w = append(w, Warning{Kind: WarnOfferUnsure, Engineer: o.EngineerID, Group: o.Group, Reason: o.Unsure})
		}
	}
	return w
}
