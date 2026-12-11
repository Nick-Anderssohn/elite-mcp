package commander

import (
	"reflect"
	"testing"
	"time"
)

// The tests of the Powerplay pledge, its merits of the cycle, and the walk
// that finds them. Every Power named is made up, and does not exist in the
// game; every other value is made up too.

// The made-up Powers.
const (
	powerA = "Made Up Power"
	powerB = "Another Made Up Power"
)

// t0 is a Tuesday. The cycles around it, by gamedata's rule: the one that
// holds t0 started on the Thursday before, and the next starts two days
// later, at 07:00 UTC.
var (
	cycleOfT0  = time.Date(2026, 11, 26, 7, 0, 0, 0, time.UTC)
	nextCycle  = time.Date(2026, 12, 3, 7, 0, 0, 0, time.UTC)
	afterTurn  = nextCycle.Add(20 * time.Minute) // a clock in the next cycle
	minutesTo  = func(t time.Time) int { return int(t.Sub(t0) / time.Minute) }
	nextCycleM = minutesTo(nextCycle) // nextCycle in minutes after t0
)

// pledgeListed returns a PledgeListed of a Power with every figure.
func pledgeListed(minutes int, power string, rank int, merits, seconds int64) PledgeListed {
	return PledgeListed{Stamp: st(minutes), Power: Some(power), Rank: Some(rank), Merits: Some(merits), SecondsPledged: Some(seconds)}
}

// meritsGained returns a MeritsGained of a Power, its gain and its total.
func meritsGained(minutes int, power string, gained, total int64) MeritsGained {
	return MeritsGained{Stamp: st(minutes), Power: Some(power), Gained: Some(gained), Total: Some(total)}
}

// pledgeOf returns the pledge of a State built from a login of the default
// commander and the events, in one file started at t0, taken at the clock
// of the made-up journals' first day.
func pledgeOf(events ...Event) Pledge {
	return startedAt(t0, append([]Event{login(0, pilot, pilotFID)}, events...)...).Pledge(t0.Add(24 * time.Hour))
}

// startedAt returns a State with each event applied in order, in one file
// whose header gives its start.
func startedAt(started time.Time, events ...Event) *State {
	s := NewState()
	s.ApplyBatch(Batch{File: FileRef{NameTime: started, Part: 1},
		Header: Header{Known: true, Started: started, GameVersion: "4.4.2.1", Part: 1}})
	for _, e := range events {
		s.Apply(e)
	}
	return s
}

// pledgeFrom asks a Tracker for Pledge and fails the test on an error.
func pledgeFrom(t *testing.T, tr *Tracker) PledgeView {
	t.Helper()
	v, err := tr.Pledge(t.Context())
	if err != nil {
		t.Fatalf("Pledge: %v", err)
	}
	return v
}

// politicsFrom asks a Tracker for Politics and fails the test on an error.
func politicsFrom(t *testing.T, tr *Tracker) PoliticsView {
	t.Helper()
	v, err := tr.Politics(t.Context())
	if err != nil {
		t.Fatalf("Politics: %v", err)
	}
	return v
}

// pledgedTo checks that a pledge is known and pledged to power, as said by a
// line at the time said.
func pledgedTo(t *testing.T, p Pledge, power Opt[string], said time.Time) {
	t.Helper()
	if p.Known != KnownYes || !p.Pledged || !p.LineSaid || !p.At.Equal(said) {
		t.Errorf("known %v, pledged %v, a line said %v at %v; want known and pledged, said at %v", p.Known, p.Pledged, p.LineSaid, p.At, said)
	}
	if p.Power != power {
		t.Errorf("Power %+v, want %+v", p.Power, power)
	}
	if !p.NoLineSince.IsZero() || p.NoLineReason != "" {
		t.Errorf("no line since %v, %q; want neither: a line said", p.NoLineSince, p.NoLineReason)
	}
}

// figuresAre checks the rank, the merits and the start of a pledge, each with
// the time of the line that gave it; a figure not wanted is not given.
func figuresAre(t *testing.T, p Pledge, rank Opt[int], rankAt time.Time, merits Opt[int64], meritsAt time.Time, since Opt[time.Time]) {
	t.Helper()
	if p.Rank != rank || (rank.Given && !p.RankAt.Equal(rankAt)) {
		t.Errorf("rank %+v at %v, want %+v at %v", p.Rank, p.RankAt, rank, rankAt)
	}
	if p.Merits != merits || (merits.Given && !p.MeritsAt.Equal(meritsAt)) {
		t.Errorf("merits %+v at %v, want %+v at %v", p.Merits, p.MeritsAt, merits, meritsAt)
	}
	if p.Since.Given != since.Given || !p.Since.Value.Equal(since.Value) {
		t.Errorf("pledged since %+v, want %+v", p.Since, since)
	}
}

// notPledged checks that a pledge is known and not pledged, with nothing of a
// pledge in it.
func notPledged(t *testing.T, p Pledge) {
	t.Helper()
	if p.Known != KnownYes || p.Pledged {
		t.Errorf("known %v, pledged %v; want known and not pledged", p.Known, p.Pledged)
	}
	if p.Power.Given || p.Rank.Given || p.Merits.Given || p.Since.Given || p.NextRankMerits.Given ||
		p.MeritsToNextRank.Given || p.CycleMerits.Given || !p.CycleMeritsFrom.IsZero() || p.CycleMeritsReason != "" {
		t.Errorf("a pledge not held gives figures: %+v", p)
	}
}

func TestPledgeRules(t *testing.T) {
	t.Run("login_line", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), LoginListsArrived{Stamp: st(1)})
		pledgedTo(t, p, Some(powerA), at(1))
		figuresAre(t, p, Some(3), at(1), Some[int64](6000), at(1), Some(at(1).Add(-24*time.Hour)))
		if !p.CycleStart.Equal(cycleOfT0) || !p.CycleEnd.Equal(nextCycle) {
			t.Errorf("cycle %v to %v, want %v to %v", p.CycleStart, p.CycleEnd, cycleOfT0, nextCycle)
		}
	})

	t.Run("a_login_without_a_line_keeps_the_pledge", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), LoginListsArrived{Stamp: st(1)},
			GameClosed{Stamp: st(60)},
			login(1440, pilot, pilotFID), locatedIn(1441, "Sol"), LoginListsArrived{Stamp: st(1441)})
		pledgedTo(t, p, Some(powerA), at(1))
		figuresAre(t, p, Some(3), at(1), Some[int64](6000), at(1), Some(at(1).Add(-24*time.Hour)))
		// Nor does another commander's login end it.
		s := startedAt(t0, login(0, pilot, pilotFID), pledgeListed(1, powerA, 3, 6000, 86400),
			login(10, other, otherFID), login(20, pilot, pilotFID))
		pledgedTo(t, s.Pledge(at(30)), Some(powerA), at(1))
	})

	t.Run("no_line_is_not_pledged", func(t *testing.T) {
		p := pledgeOf(locatedIn(1, "Sol"), LoginListsArrived{Stamp: st(1)})
		notPledged(t, p)
		if p.LineSaid || !p.At.IsZero() {
			t.Errorf("a line said %v at %v, want none", p.LineSaid, p.At)
		}
		if !p.NoLineSince.Equal(t0) || p.NoLineReason != PledgeCountsFromOldestJournal {
			t.Errorf("no line since %v, %q; want the oldest file's start %v, oldest_journal", p.NoLineSince, p.NoLineReason, t0)
		}
		// At the look-back cap the reason says so.
		s := startedAt(t0.AddDate(0, 0, -3), login(0, pilot, pilotFID))
		s.missing = BeyondLookBack
		if p := s.Pledge(at(10)); !p.NoLineSince.Equal(t0.AddDate(0, 0, -3)) || p.NoLineReason != PledgeCountsFromLookBackLimit {
			t.Errorf("no line since %v, %q; want %v, look_back_limit", p.NoLineSince, p.NoLineReason, t0.AddDate(0, 0, -3))
		}
		// Another commander's pledge is theirs alone.
		s = startedAt(t0, login(0, other, otherFID), pledgeListed(1, powerA, 3, 6000, 86400), login(2, pilot, pilotFID))
		notPledged(t, s.Pledge(at(10)))
	})

	t.Run("rank_line_then_join", func(t *testing.T) {
		// As the game writes a new pledge: a rank line of the new Power, at
		// rank 0, then its join line.
		p := pledgeOf(pledgeListed(1, powerA, 5, 20000, 864000),
			PowerplayRankChanged{Stamp: st(10), Power: Some(powerB), Rank: Some(0)},
			PledgeJoined{Stamp: st(11), Power: Some(powerB)})
		pledgedTo(t, p, Some(powerB), at(11))
		figuresAre(t, p, Some(0), at(10), Opt[int64]{}, time.Time{}, Some(at(11)))
		if p.NextRankMerits.Given || p.MeritsToNextRank.Given {
			t.Errorf("next rank %+v, missing %+v at rank 0; want neither", p.NextRankMerits, p.MeritsToNextRank)
		}
	})

	t.Run("merits_line_sets_the_total", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), meritsGained(5, powerA, 100, 6100))
		pledgedTo(t, p, Some(powerA), at(5))
		figuresAre(t, p, Some(3), at(1), Some[int64](6100), at(5), Some(at(1).Add(-24*time.Hour)))
		// A merits line with no total keeps the merits held.
		p = pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), MeritsGained{Stamp: st(5), Power: Some(powerA), Gained: Some[int64](100)})
		figuresAre(t, p, Some(3), at(1), Some[int64](6000), at(1), Some(at(1).Add(-24*time.Hour)))
	})

	t.Run("another_power_starts_anew", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), meritsGained(5, powerB, 50, 50))
		pledgedTo(t, p, Some(powerB), at(5))
		figuresAre(t, p, Opt[int]{}, time.Time{}, Some[int64](50), at(5), Opt[time.Time]{})
		// A rank line of another Power keeps nothing of the first either.
		p = pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), PowerplayRankChanged{Stamp: st(5), Power: Some(powerB), Rank: Some(2)})
		pledgedTo(t, p, Some(powerB), at(5))
		figuresAre(t, p, Some(2), at(5), Opt[int64]{}, time.Time{}, Opt[time.Time]{})
	})

	t.Run("left", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), meritsGained(5, powerA, 100, 6100),
			PledgeLeft{Stamp: st(9), Power: Some(powerA)})
		notPledged(t, p)
		if !p.LineSaid || !p.At.Equal(at(9)) {
			t.Errorf("a line said %v at %v, want the leave line at %v", p.LineSaid, p.At, at(9))
		}
		if !p.NoLineSince.IsZero() || p.NoLineReason != "" {
			t.Errorf("no line since %v, %q; want neither: the leave line said", p.NoLineSince, p.NoLineReason)
		}
		// A leave line that names no Power, or another, leaves all the same.
		for _, power := range []Opt[string]{{}, Some(powerB)} {
			notPledged(t, pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), PledgeLeft{Stamp: st(9), Power: power}))
		}
	})

	t.Run("left_then_pledged_to_another", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), PledgeLeft{Stamp: st(9), Power: Some(powerA)},
			PowerplayRankChanged{Stamp: st(10), Power: Some(powerB), Rank: Some(0)},
			PledgeJoined{Stamp: st(11), Power: Some(powerB)})
		pledgedTo(t, p, Some(powerB), at(11))
		figuresAre(t, p, Some(0), at(10), Opt[int64]{}, time.Time{}, Some(at(11)))
		// Back to the same Power, nothing of the old pledge comes back.
		p = pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), PledgeLeft{Stamp: st(9)}, PledgeJoined{Stamp: st(11), Power: Some(powerA)})
		figuresAre(t, p, Opt[int]{}, time.Time{}, Opt[int64]{}, time.Time{}, Some(at(11)))
	})

	t.Run("defected", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400),
			PledgeDefected{Stamp: st(20), FromPower: Some(powerA), ToPower: Some(powerB)})
		pledgedTo(t, p, Some(powerB), at(20))
		figuresAre(t, p, Opt[int]{}, time.Time{}, Opt[int64]{}, time.Time{}, Some(at(20)))
		// A defect that gives no Power joined starts anew with the Power not
		// known: it is a line of another Power.
		p = pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), PledgeDefected{Stamp: st(20), FromPower: Some(powerA)})
		pledgedTo(t, p, Opt[string]{}, at(20))
		figuresAre(t, p, Opt[int]{}, time.Time{}, Opt[int64]{}, time.Time{}, Some(at(20)))
		// With no pledge held, a defect is a pledge to the Power joined.
		pledgedTo(t, pledgeOf(PledgeDefected{Stamp: st(20), ToPower: Some(powerB)}), Some(powerB), at(20))
		// A defect from a pledge whose Power no line named keeps nothing of
		// it either: not its rank, its merits or its gains.
		s := startedAt(t0, login(0, pilot, pilotFID),
			PledgeListed{Stamp: st(1), Rank: Some(3), Merits: Some[int64](6000), SecondsPledged: Some[int64](86400)},
			MeritsGained{Stamp: st(5), Gained: Some[int64](100), Total: Some[int64](6100)},
			PledgeDefected{Stamp: st(20), ToPower: Some(powerB)})
		p = s.Pledge(t0.Add(24 * time.Hour))
		pledgedTo(t, p, Some(powerB), at(20))
		figuresAre(t, p, Opt[int]{}, time.Time{}, Opt[int64]{}, time.Time{}, Some(at(20)))
		if p.CycleMerits != Some[int64](0) {
			t.Errorf("merits of the cycle %+v after a defect, want 0: the gains before it are not the new pledge's", p.CycleMerits)
		}
	})

	t.Run("a_power_of_no_name", func(t *testing.T) {
		// A Power that is an empty text, or one of only spaces, names none:
		// the line speaks of the Power held, and keeps the pledge.
		for _, blank := range []string{"", "   "} {
			p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400),
				MeritsGained{Stamp: st(5), Power: Some(blank), Gained: Some[int64](100), Total: Some[int64](6100)},
				PowerplayRankChanged{Stamp: st(6), Power: Some(blank), Rank: Some(4)})
			pledgedTo(t, p, Some(powerA), at(6))
			figuresAre(t, p, Some(4), at(6), Some[int64](6100), at(5), Some(at(1).Add(-24*time.Hour)))
			if p.CycleMerits != Some[int64](100) {
				t.Errorf("Power %q: merits of the cycle %+v, want 100: the gain is the pledge's", blank, p.CycleMerits)
			}
			// With no pledge held it is a pledge to a Power not known, which
			// the next line that names one fills, keeping the rest.
			p = pledgeOf(PledgeListed{Stamp: st(1), Power: Some(blank), Rank: Some(3), Merits: Some[int64](6000)})
			pledgedTo(t, p, Opt[string]{}, at(1))
			p = pledgeOf(PledgeListed{Stamp: st(1), Power: Some(blank), Rank: Some(3), Merits: Some[int64](6000)}, meritsGained(5, powerA, 10, 6010))
			pledgedTo(t, p, Some(powerA), at(5))
			figuresAre(t, p, Some(3), at(1), Some[int64](6010), at(5), Opt[time.Time]{})
			// A defect to it starts anew, with the Power not known.
			p = pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), PledgeDefected{Stamp: st(20), FromPower: Some(powerA), ToPower: Some(blank)})
			pledgedTo(t, p, Opt[string]{}, at(20))
			figuresAre(t, p, Opt[int]{}, time.Time{}, Opt[int64]{}, time.Time{}, Some(at(20)))
		}
		// A Power with spaces around its name is kept as the line writes it.
		pledgedTo(t, pledgeOf(PledgeJoined{Stamp: st(1), Power: Some(" " + powerA + " ")}), Some(" "+powerA+" "), at(1))
	})

	t.Run("a_line_with_no_power", func(t *testing.T) {
		// It speaks of the Power held.
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400), MeritsGained{Stamp: st(5), Total: Some[int64](7000)},
			PowerplayRankChanged{Stamp: st(6), Rank: Some(4)})
		pledgedTo(t, p, Some(powerA), at(6))
		figuresAre(t, p, Some(4), at(6), Some[int64](7000), at(5), Some(at(1).Add(-24*time.Hour)))
		// With no pledge held, it is a pledge to a Power not known; the next
		// line that gives one names it, and the rest is kept.
		p = pledgeOf(PledgeListed{Stamp: st(1), Rank: Some(3), Merits: Some[int64](6000)})
		pledgedTo(t, p, Opt[string]{}, at(1))
		p = pledgeOf(PledgeListed{Stamp: st(1), Rank: Some(3), Merits: Some[int64](6000)}, meritsGained(5, powerA, 10, 6010))
		pledgedTo(t, p, Some(powerA), at(5))
		figuresAre(t, p, Some(3), at(1), Some[int64](6010), at(5), Opt[time.Time]{})
		// A line of a known Power, then one with none, then one of the same.
		p = pledgeOf(PledgeJoined{Stamp: st(1), Power: Some(powerA)}, PledgeListed{Stamp: st(2), Rank: Some(1)}, meritsGained(3, powerA, 5, 5))
		pledgedTo(t, p, Some(powerA), at(3))
		figuresAre(t, p, Some(1), at(2), Some[int64](5), at(3), Some(at(1)))
	})

	t.Run("seconds_pledged_out_of_range", func(t *testing.T) {
		hundredYears := int64(100 * 365.25 * 24 * 60 * 60)
		for _, tc := range []struct {
			seconds int64
			want    Opt[time.Time]
		}{
			{-1, Opt[time.Time]{}},
			{hundredYears + 1, Opt[time.Time]{}},
			{1 << 62, Opt[time.Time]{}},
			{0, Some(at(1))},
			{hundredYears, Some(at(1).Add(-time.Duration(hundredYears) * time.Second))},
		} {
			p := pledgeOf(pledgeListed(1, powerA, 3, 6000, tc.seconds))
			if p.Since.Given != tc.want.Given || !p.Since.Value.Equal(tc.want.Value) {
				t.Errorf("%d seconds pledged: since %+v, want %+v", tc.seconds, p.Since, tc.want)
			}
			if p.Rank != Some(3) || p.Merits != Some[int64](6000) {
				t.Errorf("%d seconds pledged: rank %+v, merits %+v; want the line's", tc.seconds, p.Rank, p.Merits)
			}
		}
		// A start out of range keeps the one an older line of the pledge gave.
		p := pledgeOf(PledgeJoined{Stamp: st(1), Power: Some(powerA)}, pledgeListed(5, powerA, 1, 0, -10))
		if p.Since != Some(at(1)) {
			t.Errorf("since %+v, want the join line's %v", p.Since, at(1))
		}
	})

	t.Run("not_known_before_a_login", func(t *testing.T) {
		for _, s := range []*State{NewState(), applied(pledgeListed(0, powerA, 3, 6000, 86400))} {
			p := s.Pledge(at(10))
			if p.Known == KnownYes || p.Known == 0 || p.Pledged || p.LineSaid || p.Power.Given {
				t.Errorf("before a login: %+v, want not known and nothing else", p)
			}
			// The cycle is the clock's, known or not.
			if !p.CycleStart.Equal(cycleOfT0) || !p.CycleEnd.Equal(nextCycle) {
				t.Errorf("cycle %v to %v, want %v to %v", p.CycleStart, p.CycleEnd, cycleOfT0, nextCycle)
			}
		}
		// A line before the login is no one's.
		notPledged(t, applied(pledgeListed(0, powerA, 3, 6000, 86400), login(1, pilot, pilotFID)).Pledge(at(10)))
		// From the login on, the pledge is known, its lists arrived or not.
		if p := applied(login(1, pilot, pilotFID)).Pledge(at(10)); p.Known != KnownYes {
			t.Errorf("during a login still arriving: %v, want known", p.Known)
		}
	})
}

func TestCycleMerits(t *testing.T) {
	// The clock is in the cycle that starts at nextCycle.
	now := afterTurn
	before, start, end := nextCycleM-30, nextCycleM, nextCycleM+7*24*60

	t.Run("gains_before_the_start_are_left_out", func(t *testing.T) {
		s := startedAt(t0.AddDate(0, 0, -10), login(0, pilot, pilotFID), pledgeListed(1, powerA, 3, 6000, 86400),
			meritsGained(before, powerA, 100, 6100), meritsGained(start, powerA, 200, 6300),
			meritsGained(start+10, powerA, 300, 6600), meritsGained(end, powerA, 400, 7000))
		p := s.Pledge(now)
		if !p.CycleStart.Equal(nextCycle) || !p.CycleEnd.Equal(nextCycle.AddDate(0, 0, 7)) {
			t.Errorf("cycle %v to %v, want %v and seven days on", p.CycleStart, p.CycleEnd, nextCycle)
		}
		if p.CycleMerits != Some[int64](500) {
			t.Errorf("merits of the cycle %+v, want 500: a gain at its start counts, one before it and one at its end do not", p.CycleMerits)
		}
		// The cycle before holds the first gain alone.
		if p := s.Pledge(nextCycle.Add(-time.Second)); p.CycleMerits != Some[int64](100) {
			t.Errorf("merits of the cycle before %+v, want 100", p.CycleMerits)
		}
		// A merits line with no gain adds nothing.
		s.Apply(MeritsGained{Stamp: st(start + 20), Power: Some(powerA), Total: Some[int64](9000)})
		if p := s.Pledge(now); p.CycleMerits != Some[int64](500) || p.Merits != Some[int64](9000) {
			t.Errorf("merits of the cycle %+v, merits %+v; want 500 and 9000", p.CycleMerits, p.Merits)
		}
	})

	t.Run("gains_of_another_power_are_left_out", func(t *testing.T) {
		p := startedAt(t0.AddDate(0, 0, -10), login(0, pilot, pilotFID), pledgeListed(start, powerA, 3, 6000, 86400),
			meritsGained(start+1, powerA, 100, 6100), meritsGained(start+2, powerB, 40, 40),
			meritsGained(start+3, powerB, 2, 42)).Pledge(now)
		if p.CycleMerits != Some[int64](42) || p.Power != Some(powerB) {
			t.Errorf("merits of the cycle %+v of %+v, want 42 of %q", p.CycleMerits, p.Power, powerB)
		}
	})

	t.Run("gains_before_leaving_are_dropped", func(t *testing.T) {
		s := startedAt(t0.AddDate(0, 0, -10), login(0, pilot, pilotFID), pledgeListed(start, powerA, 3, 6000, 86400),
			meritsGained(start+1, powerA, 100, 6100), PledgeLeft{Stamp: st(start + 2), Power: Some(powerA)})
		if p := s.Pledge(now); p.CycleMerits.Given {
			t.Errorf("merits of the cycle %+v once left, want none", p.CycleMerits)
		}
		s.Apply(PledgeJoined{Stamp: st(start + 3), Power: Some(powerA)})
		s.Apply(meritsGained(start+4, powerA, 7, 7))
		if p := s.Pledge(now); p.CycleMerits != Some[int64](7) {
			t.Errorf("merits of the cycle %+v after pledging again, want 7: the gains before leaving are dropped", p.CycleMerits)
		}
		// Pledged with no gain held, the sum is 0.
		if p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400)); p.CycleMerits != Some[int64](0) {
			t.Errorf("merits of the cycle %+v with no gain, want 0", p.CycleMerits)
		}
	})

	t.Run("counts_from_the_cycle_start", func(t *testing.T) {
		for _, started := range []time.Time{t0.AddDate(0, 0, -10), nextCycle} {
			p := startedAt(started, login(start, pilot, pilotFID), pledgeListed(start, powerA, 3, 6000, 86400)).Pledge(now)
			if p.CycleMeritsReason != PledgeCountsFromCycleStart || !p.CycleMeritsFrom.Equal(nextCycle) {
				t.Errorf("a file started %v: counts from %v, %q; want the cycle's start, cycle_start", started, p.CycleMeritsFrom, p.CycleMeritsReason)
			}
		}
	})

	t.Run("counts_from_the_oldest_journal", func(t *testing.T) {
		started := nextCycle.Add(time.Minute)
		s := startedAt(started, login(start+1, pilot, pilotFID), pledgeListed(start+1, powerA, 3, 6000, 86400))
		p := s.Pledge(now)
		if p.CycleMeritsReason != PledgeCountsFromOldestJournal || !p.CycleMeritsFrom.Equal(started) {
			t.Errorf("counts from %v, %q; want the oldest file's start %v, oldest_journal", p.CycleMeritsFrom, p.CycleMeritsReason, started)
		}
		s.missing = BeyondLookBack
		if p := s.Pledge(now); p.CycleMeritsReason != PledgeCountsFromLookBackLimit || !p.CycleMeritsFrom.Equal(started) {
			t.Errorf("at the look-back: counts from %v, %q; want %v, look_back_limit", p.CycleMeritsFrom, p.CycleMeritsReason, started)
		}
		if got, want := AllPledgeCountsFromReasons(), []PledgeCountsFromReason{"cycle_start", "oldest_journal", "look_back_limit"}; !reflect.DeepEqual(got, want) {
			t.Errorf("the reasons are %v, want %v", got, want)
		}
	})
}

// TestPledgeNeedsTheCycle checks, on the Tracker, that the pledge question
// reads the journal files back to the start of the cycle that holds its
// clock, and no further than its needs ask.
func TestPledgeNeedsTheCycle(t *testing.T) {
	// The cycle of the clock of track starts at cycleOfT0, between the
	// files of days -6 and -5. The newest file holds the whole pledge.
	folder := func() *fakeSource {
		return source(
			file(-10, login(-10*1440, pilot, pilotFID), meritsGained(-10*1440+1, powerA, 9999, 9999)),
			file(-6, login(-6*1440, pilot, pilotFID), meritsGained(-6*1440+1, powerA, 1000, 5000)),
			file(-3, login(-3*1440, pilot, pilotFID), meritsGained(-3*1440+1, powerA, 30, 5030)),
			file(0, login(0, pilot, pilotFID), pledgeListed(1, powerA, 3, 5030, 864000), meritsGained(2, powerA, 20, 5050)),
		)
	}
	src := folder()
	v := pledgeFrom(t, track(src))
	if src.olderCalls != 2 || v.Counts.FilesWalked != 3 {
		t.Errorf("%d Older calls, %d files walked; want 2 and 3: back to the first file started before the cycle", src.olderCalls, v.Counts.FilesWalked)
	}
	p := v.Pledge
	if !p.CycleStart.Equal(cycleOfT0) || p.CycleMerits != Some[int64](50) {
		t.Errorf("cycle from %v, merits %+v; want %v and 50, the gains since its start", p.CycleStart, p.CycleMerits, cycleOfT0)
	}
	if p.CycleMeritsReason != PledgeCountsFromCycleStart || !p.CycleMeritsFrom.Equal(cycleOfT0) {
		t.Errorf("counts from %v, %q; want the cycle's start", p.CycleMeritsFrom, p.CycleMeritsReason)
	}
	if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
		t.Error("the pledge question read a side file")
	}

	// In the next cycle, the newest file reaches back far enough.
	src = folder()
	v = pledgeFrom(t, NewTracker(src, fixedNow(afterTurn)))
	if src.olderCalls != 0 || v.Pledge.CycleMerits != Some[int64](0) || !v.Pledge.CycleStart.Equal(nextCycle) {
		t.Errorf("%d Older calls, merits %+v from %v; want none, 0 from %v", src.olderCalls, v.Pledge.CycleMerits, v.Pledge.CycleStart, nextCycle)
	}

	// The need reads the clock before the view does: across a turn-over the
	// walk reaches the start of the earlier cycle.
	src = folder()
	clock := []time.Time{nextCycle.Add(-time.Minute), afterTurn}
	tr := NewTracker(src, func() time.Time {
		now := clock[0]
		if len(clock) > 1 {
			clock = clock[1:]
		}
		return now
	})
	v = pledgeFrom(t, tr)
	if src.olderCalls != 2 || !v.Pledge.CycleStart.Equal(nextCycle) || v.Pledge.CycleMeritsReason != PledgeCountsFromCycleStart {
		t.Errorf("%d Older calls, cycle from %v counted from %q; want 2, %v and cycle_start", src.olderCalls, v.Pledge.CycleStart, v.Pledge.CycleMeritsReason, nextCycle)
	}

	// When no file on the PC starts before the cycle, the walk reads them
	// all, and the sum counts from the oldest.
	src = source(file(-3, login(-3*1440, pilot, pilotFID), meritsGained(-3*1440+1, powerA, 30, 5030)),
		file(0, login(0, pilot, pilotFID), pledgeListed(1, powerA, 3, 5030, 864000)))
	v = pledgeFrom(t, track(src))
	if src.olderCalls != 2 || v.Pledge.CycleMeritsReason != PledgeCountsFromOldestJournal || !v.Pledge.CycleMeritsFrom.Equal(t0.AddDate(0, 0, -3)) {
		t.Errorf("%d Older calls, counts from %v, %q; want 2, the oldest file's start, oldest_journal", src.olderCalls, v.Pledge.CycleMeritsFrom, v.Pledge.CycleMeritsReason)
	}

	// The need alone: a start that is not known does not meet it.
	need := needSinceCycleStart(t0.Add(24 * time.Hour))
	for _, tc := range []struct {
		header Header
		want   bool
	}{
		{Header{Known: true, Started: cycleOfT0}, true},
		{Header{Known: true, Started: cycleOfT0.Add(-time.Second)}, true},
		{Header{Known: true, Started: cycleOfT0.Add(time.Second)}, false},
		{Header{Known: false, Started: cycleOfT0.Add(-time.Hour)}, false},
		{Header{Known: true}, false},
	} {
		if got := need.Found(NewState(), []Batch{{Header: tc.header}}); got != tc.want {
			t.Errorf("an oldest file of header %+v meets the need %v, want %v", tc.header, got, tc.want)
		}
	}
	if need.Found(NewState(), nil) {
		t.Error("no file held meets the need")
	}
}

// TestPledgeWalksBack checks, on the Tracker, that the pledge and the pledged
// Power are found in older files, and that with no line of the pledge in
// reach the walk reads every file inside the look-back.
func TestPledgeWalksBack(t *testing.T) {
	// A clock in the next cycle, whose start every file of day 0 is before:
	// the cycle needs no file older than the newest.
	trackAt := func(src *fakeSource) *Tracker { return NewTracker(src, fixedNow(afterTurn)) }

	t.Run("the_pledge_is_in_an_older_file", func(t *testing.T) {
		src := source(
			file(-8, login(-8*1440, pilot, pilotFID), pledgeListed(-8*1440+1, powerB, 9, 50000, 86400)),
			file(-6, login(-6*1440, pilot, pilotFID), pledgeListed(-6*1440+1, powerA, 3, 6000, 86400)),
			file(-3, login(-3*1440, pilot, pilotFID)),
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
		)
		v := pledgeFrom(t, trackAt(src))
		if src.olderCalls != 2 {
			t.Errorf("%d Older calls, want 2: the walk stops at the pledge", src.olderCalls)
		}
		pledgedTo(t, v.Pledge, Some(powerA), at(-6*1440+1))
		figuresAre(t, v.Pledge, Some(3), at(-6*1440+1), Some[int64](6000), at(-6*1440+1), Some(at(-6*1440+1).Add(-24*time.Hour)))
	})

	t.Run("the_rank_is_in_an_older_file", func(t *testing.T) {
		src := source(
			file(-8, login(-8*1440, pilot, pilotFID)),
			file(-6, login(-6*1440, pilot, pilotFID), pledgeListed(-6*1440+1, powerA, 4, 9500, 86400)),
			file(-3, login(-3*1440, pilot, pilotFID), meritsGained(-3*1440+1, powerA, 100, 9600)),
			file(0, login(0, pilot, pilotFID), meritsGained(1, powerA, 50, 9650)),
		)
		v := pledgeFrom(t, trackAt(src))
		if src.olderCalls != 2 {
			t.Errorf("%d Older calls, want 2: the merits lines give no rank nor start", src.olderCalls)
		}
		pledgedTo(t, v.Pledge, Some(powerA), at(1))
		figuresAre(t, v.Pledge, Some(4), at(-6*1440+1), Some[int64](9650), at(1), Some(at(-6*1440+1).Add(-24*time.Hour)))
		if v.Pledge.NextRankMerits != Some[int64](15000) || v.Pledge.MeritsToNextRank != Some[int64](5350) {
			t.Errorf("next rank %+v, missing %+v; want 15000 and 5350", v.Pledge.NextRankMerits, v.Pledge.MeritsToNextRank)
		}
	})

	t.Run("no_line_reads_to_the_oldest_file", func(t *testing.T) {
		src := source(file(-3, login(-3*1440, pilot, pilotFID)), file(-1), file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
		v := pledgeFrom(t, trackAt(src))
		if src.olderCalls != 3 || v.Counts.FilesWalked != 3 {
			t.Errorf("%d Older calls, %d files walked; want 3 and 3: every file read", src.olderCalls, v.Counts.FilesWalked)
		}
		notPledged(t, v.Pledge)
		if !v.Pledge.NoLineSince.Equal(t0.AddDate(0, 0, -3)) || v.Pledge.NoLineReason != PledgeCountsFromOldestJournal {
			t.Errorf("no line since %v, %q; want the oldest file's start, oldest_journal", v.Pledge.NoLineSince, v.Pledge.NoLineReason)
		}
		// So does a commander who left in the newest file stop at once.
		src = source(file(-3, login(-3*1440, pilot, pilotFID)), file(0, login(0, pilot, pilotFID), PledgeLeft{Stamp: st(1)}))
		if v := pledgeFrom(t, trackAt(src)); src.olderCalls != 0 || v.Pledge.Pledged || !v.Pledge.LineSaid {
			t.Errorf("%d Older calls, %+v; want none, and a leave line said", src.olderCalls, v.Pledge)
		}
	})

	t.Run("no_line_stops_at_the_look_back", func(t *testing.T) {
		src := source(
			file(-200, login(-200*1440, pilot, pilotFID), pledgeListed(-200*1440+1, powerA, 3, 6000, 86400)),
			file(-170, login(-170*1440, pilot, pilotFID)),
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
		)
		v := pledgeFrom(t, trackAt(src))
		if v.Counts.FilesWalked != 2 {
			t.Errorf("%d files walked, want 2: the file past the cap is not used", v.Counts.FilesWalked)
		}
		notPledged(t, v.Pledge)
		if !v.Pledge.NoLineSince.Equal(t0.AddDate(0, 0, -170)) || v.Pledge.NoLineReason != PledgeCountsFromLookBackLimit {
			t.Errorf("no line since %v, %q; want the start of the oldest file inside the cap, look_back_limit", v.Pledge.NoLineSince, v.Pledge.NoLineReason)
		}
	})

	t.Run("politics_finds_the_pledged_power", func(t *testing.T) {
		here := locatedIn(1, "Sol")
		here.Politics = Politics{PowerplayPart: PartGiven, Powerplay: SystemPowerplay{
			State: Some("Fortified"), ControllingPower: Some(powerA), Powers: []string{powerB, powerA}}}
		src := source(
			file(-8, login(-8*1440, pilot, pilotFID), pledgeListed(-8*1440+1, powerB, 9, 50000, 86400)),
			file(-2, login(-2*1440, pilot, pilotFID), pledgeListed(-2*1440+1, powerA, 3, 6000, 86400)),
			file(0, login(0, pilot, pilotFID), here, LoginListsArrived{Stamp: st(1)}),
		)
		v := politicsFrom(t, trackAt(src))
		if src.olderCalls != 1 {
			t.Errorf("%d Older calls, want 1: the walk stops at the pledged Power", src.olderCalls)
		}
		p := v.Politics
		if !p.Pledged || p.PledgedPower != Some(powerA) || p.ControlledByPledgedPower != Some(true) || p.PledgedPowerPresent != Some(true) {
			t.Errorf("pledged %v to %+v, controlled %+v, present %+v; want %q, true and true", p.Pledged, p.PledgedPower,
				p.ControlledByPledgedPower, p.PledgedPowerPresent, powerA)
		}
		if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
			t.Error("the politics question read a side file")
		}
		// With no line of the pledge, it reads every file, and the commander
		// is not pledged.
		src = source(file(-3, login(-3*1440, pilot, pilotFID)), file(0, login(0, pilot, pilotFID), here))
		v = politicsFrom(t, trackAt(src))
		if src.olderCalls != 2 || v.Politics.Pledged || v.Politics.ControlledByPledgedPower.Given {
			t.Errorf("%d Older calls, %+v; want 2, and not pledged", src.olderCalls, v.Politics)
		}
	})

	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		here := locatedIn(1, "Sol")
		here.Politics = Politics{PowerplayPart: PartGiven, Powerplay: SystemPowerplay{
			State: Some("Exploited"), ControllingPower: Some(powerB), Powers: []string{powerB, powerA}}}
		newest := func() *fakeFile {
			return file(0, append(session(0, pilot, pilotFID, "Sol", 1000), here, meritsGained(5, powerA, 10, 6010))...)
		}
		folders := map[string]func() *fakeSource{
			"pledged_in_an_older_file": func() *fakeSource {
				return source(file(-200, login(-200*1440, pilot, pilotFID), pledgeListed(-200*1440+1, powerB, 1, 0, 0)),
					file(-6, login(-6*1440, pilot, pilotFID), pledgeListed(-6*1440+1, powerA, 3, 6000, 86400)),
					file(-2, login(-2*1440, pilot, pilotFID), Died{Stamp: st(-2*1440 + 1)}), newest())
			},
			"left_in_an_older_file": func() *fakeSource {
				return source(file(-6, login(-6*1440, pilot, pilotFID), pledgeListed(-6*1440+1, powerA, 3, 6000, 86400)),
					file(-4, login(-4*1440, pilot, pilotFID), PledgeLeft{Stamp: st(-4*1440 + 1)}),
					file(-2, login(-2*1440, pilot, pilotFID), Died{Stamp: st(-2*1440 + 1)}),
					file(0, append(session(0, pilot, pilotFID, "Sol", 1000), here)...))
			},
			"no_line": func() *fakeSource {
				return source(file(-200, login(-200*1440, pilot, pilotFID), pledgeListed(-200*1440+1, powerB, 1, 0, 0)),
					file(-6, login(-6*1440, pilot, pilotFID)),
					file(-2, login(-2*1440, pilot, pilotFID), Died{Stamp: st(-2*1440 + 1)}),
					file(0, append(session(0, pilot, pilotFID, "Sol", 1000), here)...))
			},
		}
		asked := map[string]func(t *testing.T, tr *Tracker){
			"status": func(t *testing.T, tr *Tracker) { status(t, tr) },
			"place":  func(t *testing.T, tr *Tracker) { place(t, tr) },
			"ranks": func(t *testing.T, tr *Tracker) {
				if _, err := tr.Ranks(t.Context()); err != nil {
					t.Fatal(err)
				}
			},
			"vouchers":     func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
			"stored_ships": func(t *testing.T, tr *Tracker) { storedShipsFrom(t, tr) },
			"pledge":       func(t *testing.T, tr *Tracker) { pledgeFrom(t, tr) },
			"politics":     func(t *testing.T, tr *Tracker) { politicsFrom(t, tr) },
		}
		for name, folder := range folders {
			t.Run(name, func(t *testing.T) {
				first := pledgeFrom(t, trackAt(folder())).Pledge
				firstPolitics := politicsFrom(t, trackAt(folder())).Politics
				if name == "pledged_in_an_older_file" && (!first.Pledged || !first.Rank.Given || !firstPolitics.PledgedPower.Given) {
					t.Fatalf("the folder's pledge is %+v, politics %+v; the test compares nothing", first, firstPolitics)
				}
				for question, ask := range asked {
					tr := trackAt(folder())
					ask(t, tr)
					if got := pledgeFrom(t, tr).Pledge; !reflect.DeepEqual(got, first) {
						t.Errorf("after %s: %+v\nwant %+v, as when asked first", question, got, first)
					}
					tr = trackAt(folder())
					ask(t, tr)
					if got := politicsFrom(t, tr).Politics; !reflect.DeepEqual(got, firstPolitics) {
						t.Errorf("politics after %s: %+v\nwant %+v, as when asked first", question, got, firstPolitics)
					}
				}
			})
		}
	})
}

func TestNextRank(t *testing.T) {
	t.Run("midway", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 3, 6000, 86400))
		if p.NextRankMerits != Some[int64](9000) || p.MeritsToNextRank != Some[int64](3000) || p.NextRankGap != 0 {
			t.Errorf("next rank %+v, missing %+v, gap %v; want 9000, 3000 and no gap", p.NextRankMerits, p.MeritsToNextRank, p.NextRankGap)
		}
		// Above rank 5, by the rule.
		p = pledgeOf(pledgeListed(1, powerA, 100, 700000, 86400))
		if p.NextRankMerits != Some[int64](15000+8000*96) || p.MeritsToNextRank != Some[int64](15000+8000*96-700000) {
			t.Errorf("rank 100: next rank %+v, missing %+v", p.NextRankMerits, p.MeritsToNextRank)
		}
	})
	t.Run("merits_already_there", func(t *testing.T) {
		// The merits are there and the game has not written the new rank.
		for _, merits := range []int64{9000, 9500} {
			p := pledgeOf(pledgeListed(1, powerA, 3, merits, 86400))
			if p.NextRankMerits != Some[int64](9000) || p.MeritsToNextRank != Some[int64](0) {
				t.Errorf("%d merits: next rank %+v, missing %+v; want 9000 and 0", merits, p.NextRankMerits, p.MeritsToNextRank)
			}
		}
	})
	t.Run("rank_zero", func(t *testing.T) {
		p := pledgeOf(pledgeListed(1, powerA, 0, 100, 86400))
		if p.NextRankMerits.Given || p.MeritsToNextRank.Given || p.NextRankGap != RankingNotStarted {
			t.Errorf("rank 0: next rank %+v, missing %+v, gap %v; want neither, and ranking not started", p.NextRankMerits, p.MeritsToNextRank, p.NextRankGap)
		}
		// Nor below it, without a rank, or where the rule gives none; and the
		// gap says which, with none for a rank that is not given.
		for _, tc := range []struct {
			rank Opt[int]
			gap  NextRankGap
		}{
			{Some(-1), RankingNotStarted},
			{Opt[int]{}, 0},
			{Some(1_000_000), RankBeyondRule},
			{Some(5_000_000), RankBeyondRule},
		} {
			if next, missing, gap := nextRank(tc.rank, Some[int64](100)); next.Given || missing.Given || gap != tc.gap {
				t.Errorf("rank %+v: next rank %+v, missing %+v, gap %v; want neither, and gap %v", tc.rank, next, missing, gap, tc.gap)
			}
		}
		// The highest rank the rule holds a next for has no gap.
		if next, _, gap := nextRank(Some(999_999), Opt[int64]{}); !next.Given || gap != 0 {
			t.Errorf("rank 999,999: next rank %+v, gap %v; want a figure and no gap", next, gap)
		}
	})
	t.Run("no_merits", func(t *testing.T) {
		p := pledgeOf(PowerplayRankChanged{Stamp: st(1), Power: Some(powerA), Rank: Some(3)})
		if p.NextRankMerits != Some[int64](9000) || p.MeritsToNextRank.Given {
			t.Errorf("no merits: next rank %+v, missing %+v; want 9000 and none", p.NextRankMerits, p.MeritsToNextRank)
		}
	})
}
