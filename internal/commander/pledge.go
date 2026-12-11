package commander

import (
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The player's Powerplay pledge, and the rules that keep it. Each rule is one
// of the plan of cycle 28, contract 3:
//
//   - A commander is pledged as the last line about it says, or not pledged
//     because the last line about it says they left, or not pledged because
//     no line held says anything of a pledge. The first two hold the time of
//     that line.
//   - PledgeListed, PledgeJoined, MeritsGained and PowerplayRankChanged each
//     say the commander is pledged to the Power they name, and
//     PledgeDefected to the Power joined. A line that gives no Power speaks
//     of the Power held, and so does one whose Power is an empty text or
//     one of only spaces: it names none.
//   - A line of the Power held sets what it gives and keeps the rest. A line
//     of another Power, or with no pledge held, starts the pledge anew: what
//     it does not give is not known. A pledge held whose Power no line gave
//     takes the Power of the next line that gives one, and keeps the rest:
//     no line said it was another Power.
//   - A PledgeDefected starts the pledge anew, whatever was held and whether
//     or not a line named the Power held: it is by its nature a line of
//     another Power. One that names no Power joined leaves the Power not
//     known.
//   - PledgeLeft makes the commander not pledged, at its time, and nothing
//     of the pledge is kept.
//   - A login says nothing of the pledge: the game does not write a
//     Powerplay line at every login of a pledged commander.
//   - Every MeritsGained that gives a gain is kept, with its time, while its
//     pledge is held; leaving, and a line that starts the pledge anew, drop
//     the gains kept before it. The merits of a cycle are the sum of the
//     gains kept whose time is in it.
//
// The pledge is kept by commander, as every part of the state is.

// maxSecondsPledged is the most seconds pledged a PledgeListed may give for
// its start to be worked out: those of a hundred years. A figure above it, or
// below zero, gives no start.
const maxSecondsPledged = int64(100 * 365.25 * 24 * 60 * 60)

// PledgeCountsFromReason is why a figure of the pledge counts from the time it
// does, by this project's name for it: the merits of the cycle, and, for a
// commander of whom no line says anything of a pledge, how far back the
// journals were read.
type PledgeCountsFromReason string

// The reasons a figure of the pledge counts from where it does.
const (
	// PledgeCountsFromCycleStart is merits of the cycle that count from the
	// cycle's start: the journal files read reach back to it.
	PledgeCountsFromCycleStart PledgeCountsFromReason = "cycle_start"
	// PledgeCountsFromOldestJournal is a figure that counts from the start
	// of the oldest journal file on the PC: no older file is there.
	PledgeCountsFromOldestJournal PledgeCountsFromReason = "oldest_journal"
	// PledgeCountsFromLookBackLimit is a figure that counts from the start of
	// the oldest journal file inside the look-back cap: older files are not
	// read.
	PledgeCountsFromLookBackLimit PledgeCountsFromReason = "look_back_limit"
)

// AllPledgeCountsFromReasons returns the closed list of reasons: cycle_start,
// oldest_journal, look_back_limit. A commander of whom no line says anything
// of a pledge uses the last two alone. Each call returns a new slice.
func AllPledgeCountsFromReasons() []PledgeCountsFromReason {
	return []PledgeCountsFromReason{PledgeCountsFromCycleStart, PledgeCountsFromOldestJournal, PledgeCountsFromLookBackLimit}
}

// meritGain is one gain of merits a MeritsGained gave, with its time.
type meritGain struct {
	at     time.Time
	merits int64
}

// heldPledge is one commander's pledge, as the lines held say it.
type heldPledge struct {
	said    bool      // a line held says anything of the pledge
	pledged bool      // the last such line says the commander is pledged
	at      time.Time // the time of the last such line

	power    Opt[string]
	rank     Opt[int]
	rankAt   time.Time
	merits   Opt[int64]
	meritsAt time.Time
	since    Opt[time.Time]
	gains    []meritGain
}

// namedPower returns the Power a line names, as the line writes it: none when
// the line gives no Power, or gives an empty text or one of only spaces.
func namedPower(power Opt[string]) Opt[string] {
	if strings.TrimSpace(power.Value) == "" {
		return Opt[string]{}
	}
	return power
}

// speak applies a line that says the commander is pledged to a Power, at a
// time: it starts the pledge anew when none is held or the line names a Power
// other than the one held, and otherwise keeps what is held. A Power named
// fills one held that no line named.
func (h *heldPledge) speak(power Opt[string], at time.Time) {
	power = namedPower(power)
	another := power.Given && h.power.Given && power.Value != h.power.Value
	if !h.pledged || another {
		*h = heldPledge{}
	}
	h.said, h.pledged, h.at = true, true, at
	if power.Given {
		h.power = power
	}
}

// listed applies a PledgeListed: the rank, the merits and the start of the
// pledge it gives.
func (h *heldPledge) listed(e PledgeListed) {
	h.speak(e.Power, e.At)
	if e.Rank.Given {
		h.rank, h.rankAt = e.Rank, e.At
	}
	if e.Merits.Given {
		h.merits, h.meritsAt = e.Merits, e.At
	}
	if s := e.SecondsPledged; s.Given && s.Value >= 0 && s.Value <= maxSecondsPledged {
		h.since = Some(e.At.Add(-time.Duration(s.Value) * time.Second))
	}
}

// joined applies a PledgeJoined: the pledge starts at its time.
func (h *heldPledge) joined(e PledgeJoined) {
	h.speak(e.Power, e.At)
	h.since = Some(e.At)
}

// gained applies a MeritsGained: the merits are its total, and its gain is
// kept.
func (h *heldPledge) gained(e MeritsGained) {
	h.speak(e.Power, e.At)
	if e.Total.Given {
		h.merits, h.meritsAt = e.Total, e.At
	}
	if e.Gained.Given {
		h.gains = append(h.gains, meritGain{at: e.At, merits: e.Gained.Value})
	}
}

// ranked applies a PowerplayRankChanged: the rank.
func (h *heldPledge) ranked(e PowerplayRankChanged) {
	h.speak(e.Power, e.At)
	if e.Rank.Given {
		h.rank, h.rankAt = e.Rank, e.At
	}
}

// defected applies a PledgeDefected: a pledge to the Power joined, which
// starts at its time. Nothing of the pledge held before is kept.
func (h *heldPledge) defected(e PledgeDefected) {
	*h = heldPledge{}
	h.speak(e.ToPower, e.At)
	h.since = Some(e.At)
}

// left applies a PledgeLeft: the commander is not pledged, and nothing of the
// pledge is kept.
func (h *heldPledge) left(e PledgeLeft) {
	*h = heldPledge{said: true, at: e.At}
}

// complete says whether the pledge held answers every figure the question
// shows: the commander left, or the pledge gives its Power, its rank, its
// merits and its start.
func (h heldPledge) complete() bool {
	if !h.said {
		return false
	}
	return !h.pledged || (h.power.Given && h.rank.Given && h.merits.Given && h.since.Given)
}

// powerSettled says whether the pledge held says which Power the commander is
// pledged to, if any: the commander left, or the pledge gives its Power.
func (h heldPledge) powerSettled() bool {
	return h.said && (!h.pledged || h.power.Given)
}

// cycleMerits returns the sum of the gains kept whose time is in the cycle
// from start to end.
func (h heldPledge) cycleMerits(start, end time.Time) int64 {
	var sum int64
	for _, g := range h.gains {
		if !g.at.Before(start) && g.at.Before(end) {
			sum += g.merits
		}
	}
	return sum
}

// Pledge is the player's Powerplay pledge. Its values are set only when Known
// is KnownYes, which is once a commander is held; the cycle is set always.
type Pledge struct {
	Known Known
	// Pledged says whether the commander is pledged to a Power.
	Pledged bool
	// LineSaid is true when a line held says whether the commander is
	// pledged, and At is then the time of the last such line.
	LineSaid bool
	At       time.Time
	// NoLineSince and NoLineReason are set when no line held says anything of
	// a pledge: the start of the oldest journal file applied, and why the
	// journals read go no further back, oldest_journal or look_back_limit.
	// NoLineSince is zero when no file read gave its start.
	NoLineSince  time.Time
	NoLineReason PledgeCountsFromReason

	// Power is the Power the commander is pledged to, as the game names it;
	// given only when pledged and a line named it.
	Power Opt[string]
	// Rank and Merits are the game's, each given only when a line of the
	// pledge gave it, with the time of that line.
	Rank     Opt[int]
	RankAt   time.Time
	Merits   Opt[int64]
	MeritsAt time.Time
	// Since is the start of the pledge, when a line gave it.
	Since Opt[time.Time]

	// NextRankMerits is the total merits the next rank takes, by
	// gamedata.PowerplayRankMerits; not given at rank 0, without a rank, or
	// where the rule gives none. MeritsToNextRank is what of them the merits
	// still lack, never below zero; it also needs the merits. NextRankGap is
	// why a rank that is given has no NextRankMerits, and zero otherwise.
	NextRankMerits   Opt[int64]
	MeritsToNextRank Opt[int64]
	NextRankGap      NextRankGap

	// CycleStart and CycleEnd are the Powerplay cycle that holds the time the
	// view was taken at, from gamedata: whether pledged or not.
	CycleStart time.Time
	CycleEnd   time.Time
	// CycleMerits is, when pledged, the sum of the gains of the pledge's
	// merits lines since CycleMeritsFrom, within the cycle: from the cycle's
	// start when the journal files read reach back to it, and otherwise from
	// the start of the oldest of them, with CycleMeritsReason saying which.
	CycleMerits       Opt[int64]
	CycleMeritsFrom   time.Time
	CycleMeritsReason PledgeCountsFromReason
}

// Pledge returns the current commander's Powerplay pledge, with the cycle
// that holds now. It is not known only when no commander is held, for the
// reason the walk back ended. A replay reads it one event at a time.
func (s *State) Pledge(now time.Time) Pledge {
	start := gamedata.PowerplayCycleStart(now)
	out := Pledge{CycleStart: start, CycleEnd: start.Add(gamedata.PowerplayCycleLength)}
	c := s.current
	if c == nil {
		out.Known = s.reason(c, false)
		return out
	}
	out.Known = KnownYes
	h := c.pledge
	if !h.said {
		out.NoLineSince, out.NoLineReason = s.oldestStart, s.walkEndReason()
		return out
	}
	out.LineSaid, out.At, out.Pledged = true, h.at, h.pledged
	if !h.pledged {
		return out
	}
	out.Power, out.Since = h.power, h.since
	out.Rank, out.RankAt = h.rank, h.rankAt
	out.Merits, out.MeritsAt = h.merits, h.meritsAt
	out.NextRankMerits, out.MeritsToNextRank, out.NextRankGap = nextRank(h.rank, h.merits)
	out.CycleMerits = Some(h.cycleMerits(out.CycleStart, out.CycleEnd))
	if !s.oldestStart.IsZero() && !s.oldestStart.After(start) {
		out.CycleMeritsFrom, out.CycleMeritsReason = start, PledgeCountsFromCycleStart
	} else {
		out.CycleMeritsFrom, out.CycleMeritsReason = s.oldestStart, s.walkEndReason()
	}
	return out
}

// walkEndReason says why the journal files applied reach back no further: the
// look-back cap, or the oldest file on the PC.
func (s *State) walkEndReason() PledgeCountsFromReason {
	if s.walkStoppedAtLookBack() {
		return PledgeCountsFromLookBackLimit
	}
	return PledgeCountsFromOldestJournal
}

// NextRankGap is why a pledge whose rank is given has no NextRankMerits. It is
// decided here, with the figure, so that no caller works it out from the rank
// again.
type NextRankGap int

// The reasons a rank that is given has no merits of the next rank. Zero is
// none: the figure is given, or the rank is not.
const (
	// RankingNotStarted is a rank below 1: the game writes rank 0 before
	// ranking starts for a newly pledged player, and the rule of merits
	// starts at rank 1.
	RankingNotStarted NextRankGap = iota + 1
	// RankBeyondRule is a rank whose next the rule of merits gives no figure
	// for: it is above the highest rank the rule holds.
	RankBeyondRule
)

// nextRank returns the merits the rank above takes and what of them the
// merits still lack, never below zero. Neither is given at rank 0, without a
// rank, or where the rule gives none; the second also needs the merits. For a
// rank that is given and has no figure, gap says why.
func nextRank(rank Opt[int], merits Opt[int64]) (next, missing Opt[int64], gap NextRankGap) {
	if !rank.Given {
		return next, missing, 0
	}
	if rank.Value < 1 {
		return next, missing, RankingNotStarted
	}
	m, ok := gamedata.PowerplayRankMerits(rank.Value + 1)
	if !ok {
		return next, missing, RankBeyondRule
	}
	next = Some(m)
	if merits.Given {
		missing = Some(max(m-merits.Value, 0))
	}
	return next, missing, 0
}

// pledgeComplete says whether the current commander's pledge answers every
// figure of the pledge question.
func (s *State) pledgeComplete() bool {
	return s.current != nil && s.current.pledge.complete()
}

// pledgedPowerSettled says whether the current commander's pledge says which
// Power they are pledged to, if any.
func (s *State) pledgedPowerSettled() bool {
	return s.current != nil && s.current.pledge.powerSettled()
}
