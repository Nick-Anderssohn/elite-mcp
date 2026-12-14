package commander

import (
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The player's pilot ranks, and the rules that keep them between the game's
// own lists. Each rule is a row of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4
// ("Engineers, missions, ranks and vouchers"), or a rule of the missions,
// ranks and vouchers cycle's plan:
//
//   - The game writes the rank of every ladder at every login, and the
//     percentage toward the next rank of every ladder just after. A list sets
//     what it gives of every ladder, with its time; a ladder a list leaves
//     out is not known until a list gives it.
//   - A promotion raises the rank of each ladder it names to the number it
//     names, and sets that ladder's percentage to zero, both with the
//     promotion's time. The other ladders are untouched.
//   - Progress is otherwise the figure of the last login: the game writes no
//     line when it rises short of a promotion.
//   - A rank whose number the rank names table does not hold is kept and
//     shown as the number; the view says so in a warning.
//
// The ranks are kept by commander, as every part of the state is.

// Ladder is one of the eight ladders of the pilot ranks, by this project's
// name for it. The journal writes each under its own key; journal owns those
// keys. gamedata's rank names table names the ladders the same way.
type Ladder string

// The ladders, in the order an answer shows them.
const (
	LadderCombat       Ladder = "combat"
	LadderTrade        Ladder = "trade"
	LadderExploration  Ladder = "exploration"
	LadderMercenary    Ladder = "mercenary"
	LadderExobiologist Ladder = "exobiologist"
	LadderCQC          Ladder = "cqc"
	LadderFederation   Ladder = "federation"
	LadderEmpire       Ladder = "empire"
)

// AllLadders returns the closed list of ladders, in the order an answer
// shows them: combat, trade, exploration, mercenary, exobiologist, cqc,
// federation, empire. Each call returns a new slice.
func AllLadders() []Ladder {
	return []Ladder{
		LadderCombat, LadderTrade, LadderExploration, LadderMercenary,
		LadderExobiologist, LadderCQC, LadderFederation, LadderEmpire,
	}
}

// RanksListed is a Rank line: the player's rank on every ladder, which the
// game writes at every login. Ranks holds the number of each ladder the line
// gives; a ladder the line leaves out is not in it.
type RanksListed struct {
	Stamp
	Ranks map[Ladder]int
}

// RankProgressListed is a Progress line: how far the player is toward the
// next rank of every ladder, in percent, which the game writes at every
// login. Percent holds the figure of each ladder the line gives; a ladder the
// line leaves out is not in it.
type RankProgressListed struct {
	Stamp
	Percent map[Ladder]int
}

// Promoted is a Promotion line: the player rose to a new rank. Ranks holds
// the new number of each ladder the line names, normally one.
type Promoted struct {
	Stamp
	Ranks map[Ladder]int
}

// heldRanks is one commander's ranks: the last lists, with every promotion
// since applied.
type heldRanks struct {
	listed         bool      // a rank list has been applied
	listAt         time.Time // the time of the last rank list
	progressListed bool      // a progress list has been applied
	progressAt     time.Time // the time of the last progress list
	byLadder       map[Ladder]heldRank
}

// heldRank is what is held of one ladder. Each part carries the time of the
// line that set it.
type heldRank struct {
	rank      Opt[int]
	rankAt    time.Time
	percent   Opt[int]
	percentAt time.Time
}

// ladder returns what is held of l, and makes the map it is put back into.
func (h *heldRanks) ladder(l Ladder) heldRank {
	if h.byLadder == nil {
		h.byLadder = map[Ladder]heldRank{}
	}
	return h.byLadder[l]
}

// list applies a rank list: it sets every ladder's rank to what the list
// gives, a ladder it leaves out to not known.
func (h *heldRanks) list(e RanksListed) {
	for _, l := range AllLadders() {
		held := h.ladder(l)
		held.rank, held.rankAt = Opt[int]{}, e.At
		if n, ok := e.Ranks[l]; ok {
			held.rank = Some(n)
		}
		h.byLadder[l] = held
	}
	h.listed, h.listAt = true, e.At
}

// progress applies a progress list: it sets every ladder's percentage to
// what the list gives, a ladder it leaves out to not known.
func (h *heldRanks) progress(e RankProgressListed) {
	for _, l := range AllLadders() {
		held := h.ladder(l)
		held.percent, held.percentAt = Opt[int]{}, e.At
		if n, ok := e.Percent[l]; ok {
			held.percent = Some(n)
		}
		h.byLadder[l] = held
	}
	h.progressListed, h.progressAt = true, e.At
}

// promote applies a promotion: each ladder it names rises to its number, at
// zero percent, with the promotion's time.
func (h *heldRanks) promote(e Promoted) {
	for _, l := range AllLadders() {
		n, ok := e.Ranks[l]
		if !ok {
			continue
		}
		held := h.ladder(l)
		held.rank, held.rankAt = Some(n), e.At
		held.percent, held.percentAt = Some(0), e.At
		h.byLadder[l] = held
	}
}

// LadderRank is the player's rank on one ladder. Each part is given only
// when a line gave it, and carries the time of the line that set it.
type LadderRank struct {
	Ladder Ladder
	// Rank is the number of the rank, as the journal writes it, from 0.
	Rank   Opt[int]
	RankAt time.Time
	// Name is the English name of Rank, from the rank names table; not given
	// when Rank is not, or the table does not hold its number.
	Name Opt[string]
	// AtTop is true when Rank is the highest the table holds for the
	// ladder, or above it.
	AtTop bool
	// NextName is the English name of the rank above Rank; not given at the
	// top, when Rank is not given, or when the table does not hold it.
	NextName Opt[string]
	// Progress is the percentage toward the next rank, as the game last
	// wrote it at a login, or zero from a promotion since.
	Progress   Opt[int]
	ProgressAt time.Time
}

// Ranks is the player's pilot ranks: the game's last lists, with every
// promotion since applied. Its values are set only when Known is KnownYes,
// which is once a rank list has been read.
type Ranks struct {
	Known Known
	// ListedAt is the time of the game's last rank list.
	ListedAt time.Time
	// ProgressKnown says whether a progress list has been read, and when it
	// has not, why. ProgressListedAt is the time of the last one.
	ProgressKnown    Known
	ProgressListedAt time.Time
	// Ladders holds one entry for each of AllLadders, in that order.
	Ladders []LadderRank
}

// Of returns the rank held on the ladder l. ok is false when no rank list is
// held or l is not one of AllLadders.
func (r Ranks) Of(l Ladder) (rank LadderRank, ok bool) {
	for _, lr := range r.Ladders {
		if lr.Ladder == l {
			return lr, true
		}
	}
	return LadderRank{}, false
}

// rankOf returns the rank held on a ladder, with its names from the table.
func rankOf(l Ladder, h heldRank) LadderRank {
	lr := LadderRank{
		Ladder: l, Rank: h.rank, RankAt: h.rankAt,
		Progress: h.percent, ProgressAt: h.percentAt,
	}
	if !h.rank.Given {
		return lr
	}
	n := h.rank.Value
	if name, ok := gamedata.RankName(string(l), n); ok {
		lr.Name = Some(name)
	}
	if top, ok := gamedata.TopRank(string(l)); ok && n >= top {
		lr.AtTop = true
		return lr
	}
	if next, ok := gamedata.RankName(string(l), n+1); ok {
		lr.NextName = Some(next)
	}
	return lr
}

// Ranks returns the current commander's pilot ranks. When no rank list is
// held for them, they are not written yet during a login still arriving,
// and otherwise not found, for the reason the walk back ended; the progress
// likewise. A replay reads it one event at a time: just before a line, it is
// the ranks the player had then.
func (s *State) Ranks() Ranks {
	c := s.current
	if c == nil || !c.ranks.listed {
		return Ranks{Known: s.reason(c, false)}
	}
	h := c.ranks
	out := Ranks{Known: KnownYes, ListedAt: h.listAt, ProgressKnown: KnownYes, ProgressListedAt: h.progressAt}
	if !h.progressListed {
		out.ProgressKnown, out.ProgressListedAt = s.reason(c, false), time.Time{}
	}
	for _, l := range AllLadders() {
		out.Ladders = append(out.Ladders, rankOf(l, h.byLadder[l]))
	}
	return out
}

// rankWarnings returns the warnings of the ranks shown: how many ladders
// hold a rank whose number the rank names table does not hold.
func rankWarnings(r Ranks) []Warning {
	n := 0
	for _, lr := range r.Ladders {
		if lr.Rank.Given && !lr.Name.Given {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return []Warning{{Kind: WarnRankNotInTable, Count: n}}
}
