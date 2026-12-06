package commander

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// Every rank and percentage of these tests is made up.

// rankList returns a RanksListed of the ranks given.
func rankList(minutes int, ranks map[Ladder]int) RanksListed {
	return RanksListed{Stamp: st(minutes), Ranks: ranks}
}

// progressList returns a RankProgressListed of the percentages given.
func progressList(minutes int, percent map[Ladder]int) RankProgressListed {
	return RankProgressListed{Stamp: st(minutes), Percent: percent}
}

// promotion returns a Promoted to the rank given on one ladder.
func promotion(minutes int, l Ladder, n int) Promoted {
	return Promoted{Stamp: st(minutes), Ranks: map[Ladder]int{l: n}}
}

// theRanks is a login's rank list: combat 3, trade 5, exploration 4 and the
// other five ladders 0.
func theRanks(minutes int) RanksListed {
	return rankList(minutes, map[Ladder]int{
		LadderCombat: 3, LadderTrade: 5, LadderExploration: 4, LadderMercenary: 0,
		LadderExobiologist: 0, LadderCQC: 0, LadderFederation: 0, LadderEmpire: 0,
	})
}

// theProgress is a login's progress list: combat 41, trade 88, exploration
// 10 and the other five ladders 0.
func theProgress(minutes int) RankProgressListed {
	return progressList(minutes, map[Ladder]int{
		LadderCombat: 41, LadderTrade: 88, LadderExploration: 10, LadderMercenary: 0,
		LadderExobiologist: 0, LadderCQC: 0, LadderFederation: 0, LadderEmpire: 0,
	})
}

// withRanks returns a State with a login of the default commander, then each
// event in order.
func withRanks(events ...Event) *State {
	return applied(append([]Event{login(0, pilot, pilotFID)}, events...)...)
}

// ladderRank returns what the State holds of a ladder, and fails the test
// when no rank list is held.
func ladderRank(t *testing.T, s *State, l Ladder) LadderRank {
	t.Helper()
	r := s.Ranks()
	if r.Known != KnownYes {
		t.Fatalf("ranks not known: %v", r.Known)
	}
	got, ok := r.Of(l)
	if !ok {
		t.Fatalf("no rank of %s", l)
	}
	return got
}

// TestEveryLadderHasNames checks that the rank names table names every rank
// of every ladder commander lists, from 0 to the ladder's top.
func TestEveryLadderHasNames(t *testing.T) {
	for _, l := range AllLadders() {
		top, ok := gamedata.TopRank(string(l))
		if !ok || top < 8 {
			t.Errorf("ladder %s: the table's top is %d, %v; want a ladder of at least nine ranks", l, top, ok)
			continue
		}
		for n := 0; n <= top; n++ {
			if name, ok := gamedata.RankName(string(l), n); !ok || name == "" {
				t.Errorf("ladder %s: rank %d has no name", l, n)
			}
		}
	}
}

func TestLadders(t *testing.T) {
	want := []Ladder{"combat", "trade", "exploration", "mercenary", "exobiologist", "cqc", "federation", "empire"}
	got := AllLadders()
	if !slices.Equal(got, want) {
		t.Errorf("ladders = %v, want %v", got, want)
	}
	got[0] = "changed"
	if AllLadders()[0] != LadderCombat {
		t.Error("changing the slice returned changed the list")
	}
}

func TestRanks(t *testing.T) {
	t.Run("from_the_login_lists", func(t *testing.T) {
		r := withRanks(theRanks(1), theProgress(2)).Ranks()
		if r.Known != KnownYes || !r.ListedAt.Equal(at(1)) || r.ProgressKnown != KnownYes || !r.ProgressListedAt.Equal(at(2)) {
			t.Fatalf("ranks = %+v, want both lists known with their times", r)
		}
		var ladders []Ladder
		for _, lr := range r.Ladders {
			ladders = append(ladders, lr.Ladder)
		}
		if !slices.Equal(ladders, AllLadders()) {
			t.Errorf("ladders = %v, want each of AllLadders in order", ladders)
		}
		combat, _ := r.Of(LadderCombat)
		want := LadderRank{
			Ladder: LadderCombat, Rank: Some(3), RankAt: at(1), Name: Some("Competent"), NextName: Some("Expert"),
			Progress: Some(41), ProgressAt: at(2),
		}
		if !reflect.DeepEqual(combat, want) {
			t.Errorf("combat = %+v\nwant %+v", combat, want)
		}
		if e, _ := r.Of(LadderEmpire); e.Rank != Some(0) || e.Name != Some("None") || e.NextName != Some("Outsider") || e.Progress != Some(0) {
			t.Errorf("empire = %+v, want rank 0, None, next Outsider, at 0 percent", e)
		}
		// A later list replaces each ladder; one it leaves out is not known.
		s := withRanks(theRanks(1), theProgress(2),
			rankList(10, map[Ladder]int{LadderCombat: 4}), progressList(11, map[Ladder]int{LadderCombat: 5}))
		if c := ladderRank(t, s, LadderCombat); c.Rank != Some(4) || !c.RankAt.Equal(at(10)) || c.Progress != Some(5) || !c.ProgressAt.Equal(at(11)) {
			t.Errorf("combat after the next lists = %+v, want rank 4 at 5 percent, as of them", c)
		}
		if tr := ladderRank(t, s, LadderTrade); tr.Rank.Given || tr.Name.Given || tr.NextName.Given || tr.AtTop || tr.Progress.Given {
			t.Errorf("trade, left out of the next lists = %+v, want not known", tr)
		}
	})

	t.Run("promotion_raises_and_zeroes_progress", func(t *testing.T) {
		s := withRanks(theRanks(1), theProgress(2), promotion(30, LadderTrade, 6))
		got := ladderRank(t, s, LadderTrade)
		want := LadderRank{
			Ladder: LadderTrade, Rank: Some(6), RankAt: at(30), Name: Some("Entrepreneur"), NextName: Some("Tycoon"),
			Progress: Some(0), ProgressAt: at(30),
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("trade after a promotion = %+v\nwant %+v", got, want)
		}
		// The lists' times are those of the lists: a promotion is no list.
		if r := s.Ranks(); !r.ListedAt.Equal(at(1)) || !r.ProgressListedAt.Equal(at(2)) {
			t.Errorf("lists at %v and %v, want the login's", r.ListedAt, r.ProgressListedAt)
		}
		// Before any progress list, a promotion still gives the ladder's.
		if tr := ladderRank(t, withRanks(theRanks(1), promotion(3, LadderTrade, 6)), LadderTrade); tr.Progress != Some(0) || !tr.ProgressAt.Equal(at(3)) {
			t.Errorf("trade promoted before a progress list = %+v, want 0 percent as of the promotion", tr)
		}
	})

	t.Run("promotion_leaves_the_other_ladders", func(t *testing.T) {
		before := withRanks(theRanks(1), theProgress(2)).Ranks()
		after := withRanks(theRanks(1), theProgress(2), promotion(30, LadderTrade, 6)).Ranks()
		for _, l := range AllLadders() {
			if l == LadderTrade {
				continue
			}
			b, _ := before.Of(l)
			a, _ := after.Of(l)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%s after a promotion on trade = %+v, want it unchanged: %+v", l, a, b)
			}
		}
		// A promotion that names two ladders raises both.
		s := withRanks(theRanks(1), theProgress(2), Promoted{Stamp: st(5), Ranks: map[Ladder]int{LadderCombat: 4, LadderCQC: 1}})
		if c, q := ladderRank(t, s, LadderCombat), ladderRank(t, s, LadderCQC); c.Rank != Some(4) || q.Rank != Some(1) || c.Progress != Some(0) || q.Progress != Some(0) {
			t.Errorf("after a promotion on two ladders: combat %+v, cqc %+v; want both raised at 0 percent", c, q)
		}
	})

	t.Run("progress_is_as_of_the_login", func(t *testing.T) {
		// Nothing but a list or a promotion changes the progress: other
		// lines between two logins leave it, and its time, as they were.
		s := withRanks(theRanks(1), theProgress(2), LoginListsArrived{Stamp: st(3)}, jumped(10, "Sol"), Died{Stamp: st(20)})
		if c := ladderRank(t, s, LadderCombat); c.Progress != Some(41) || !c.ProgressAt.Equal(at(2)) {
			t.Errorf("combat later in the session = %+v, want 41 percent as of the login", c)
		}
		// With no progress list, the progress is not known, for the reason
		// any part is not: during a login still arriving, not written yet.
		r := withRanks(theRanks(1)).Ranks()
		if r.ProgressKnown != NotWrittenYet || !r.ProgressListedAt.IsZero() {
			t.Errorf("with no progress list, during the login = %v at %v, want not written yet", r.ProgressKnown, r.ProgressListedAt)
		}
		if c, _ := r.Of(LadderCombat); c.Progress.Given || !c.ProgressAt.IsZero() {
			t.Errorf("combat with no progress list = %+v, want no percentage", c)
		}
		if r := withRanks(theRanks(1), LoginListsArrived{Stamp: st(2)}).Ranks(); r.ProgressKnown != NotInJournals {
			t.Errorf("with no progress list after the login = %v, want not in the journals", r.ProgressKnown)
		}
	})

	t.Run("number_in_no_table", func(t *testing.T) {
		s := withRanks(rankList(1, map[Ladder]int{LadderCombat: 13, LadderTrade: 14, LadderEmpire: 14, LadderCQC: -1}))
		top := ladderRank(t, s, LadderCombat)
		if top.Name != Some("Elite V") || !top.AtTop || top.NextName.Given {
			t.Errorf("combat 13 = %+v, want Elite V at the top, with no next", top)
		}
		above := ladderRank(t, s, LadderTrade)
		if above.Rank != Some(14) || above.Name.Given || !above.AtTop || above.NextName.Given {
			t.Errorf("trade 14 = %+v, want the number kept, with no name, at the top", above)
		}
		if e := ladderRank(t, s, LadderEmpire); e.Name != Some("King") || !e.AtTop {
			t.Errorf("empire 14 = %+v, want King at the top", e)
		}
		below := ladderRank(t, s, LadderCQC)
		if below.Rank != Some(-1) || below.Name.Given || below.AtTop || below.NextName != Some("Helpless") {
			t.Errorf("cqc -1 = %+v, want the number kept, with no name, and the next rank's", below)
		}
		if w := rankWarnings(s.Ranks()); !reflect.DeepEqual(w, []Warning{{Kind: WarnRankNotInTable, Count: 2}}) {
			t.Errorf("warnings = %+v, want one for the two ranks the table lacks", w)
		}
		if w := rankWarnings(withRanks(theRanks(1)).Ranks()); w != nil {
			t.Errorf("warnings of ranks in the table = %+v, want none", w)
		}

		// The Tracker's view carries the warning.
		src := source(file(0, append(session(0, pilot, pilotFID, "Sol", 1000), rankList(2, map[Ladder]int{LadderTrade: 14}))...))
		v, err := track(src).Ranks(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(v.Warnings, Warning{Kind: WarnRankNotInTable, Count: 1}) {
			t.Errorf("the view's warnings = %+v, want one for the rank the table lacks", v.Warnings)
		}
	})
}

func TestRanksView(t *testing.T) {
	if r := NewState().Ranks(); r.Known != NotInJournals || r.Ladders != nil {
		t.Errorf("no commander: %+v, want not in the journals", r)
	}
	if r := withRanks(theProgress(1)).Ranks(); r.Known != NotWrittenYet || r.Ladders != nil {
		t.Errorf("a login still arriving with no rank list: %+v, want not written yet", r)
	}
	if r := withRanks(LoginListsArrived{Stamp: st(1)}).Ranks(); r.Known != NotInJournals {
		t.Errorf("a login whose lists arrived with no ranks: %v, want not in the journals", r.Known)
	}
	if _, ok := withRanks(theRanks(1)).Ranks().Of("powerplay"); ok {
		t.Error("Of gave a rank of a ladder not in the list")
	}
	if s := applied(theRanks(0), login(1, pilot, pilotFID)); s.Ranks().Known == KnownYes {
		t.Error("a list before any login was applied")
	}
	// A copy.
	s := withRanks(theRanks(1), theProgress(2))
	r := s.Ranks()
	r.Ladders[0].Rank = Some(9)
	if c := ladderRank(t, s, LadderCombat); c.Rank != Some(3) {
		t.Error("changing a copy changed the state")
	}
}

func TestTrackerRanks(t *testing.T) {
	older := file(0, append(session(0, pilot, pilotFID, "Sol", 1000), rankList(1, map[Ladder]int{LadderCombat: 1}))...)
	newest := file(1, login(1440, pilot, pilotFID), theRanks(1440), theProgress(1440),
		loadedIn(1440, pilot, pilotFID, "FlightSuit", 2000), promotion(1450, LadderTrade, 6))
	src := source(older, newest)
	v, err := track(src).Ranks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if v.Counts.FilesWalked != 1 || src.olderCalls != 0 {
		t.Errorf("walked %d files and asked for %d older, want the newest alone: the lists come with every login", v.Counts.FilesWalked, src.olderCalls)
	}
	if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
		t.Error("the ranks question read a side file")
	}
	r := v.Ranks
	if r.Known != KnownYes || !r.ListedAt.Equal(at(1440)) || len(r.Ladders) != len(AllLadders()) {
		t.Fatalf("ranks = %+v, want the newest login's lists", r)
	}
	if c, _ := r.Of(LadderCombat); c.Rank != Some(3) || c.Progress != Some(41) {
		t.Errorf("combat = %+v, want the newest list's rank 3 at 41 percent", c)
	}
	if tr, _ := r.Of(LadderTrade); tr.Rank != Some(6) || tr.Progress != Some(0) || !tr.RankAt.Equal(at(1450)) {
		t.Errorf("trade = %+v, want rank 6 at 0 percent by the promotion", tr)
	}
	for _, w := range v.Warnings {
		if w.Kind == WarnRankNotInTable {
			t.Errorf("the view warns %+v of ranks the table holds", w)
		}
	}
}

// TestMissionsRanksAndVouchersAreKeptByCommander checks that each of the
// three parts is kept by commander, by the rule of cycle 12: the lines of
// one commander are not another's.
func TestMissionsRanksAndVouchersAreKeptByCommander(t *testing.T) {
	t.Run("missions", func(t *testing.T) {
		s := applied(
			login(0, pilot, pilotFID), locatedDocked(0, "Sol", "Abraham Lincoln", "Orbis"), activeList(1),
			acceptance(2, 1, 6000),
			login(3, other, otherFID), locatedDocked(3, "Alpha Centauri", "Hutton Orbital", "Outpost"),
			activeList(4, listEntry(9, 600)), acceptance(5, 2, 6000),
			MissionRedirected{Stamp: st(6), ID: 1, NewSystem: Some("Alpha Centauri"), NewStation: Some("Hutton Orbital")},
			MissionEnded{Stamp: st(7), ID: 1, How: MissionWasCompleted},
			MissionCargoMoved{Stamp: st(8), ID: 1, Collected: Some(5)},
			login(9, pilot, pilotFID),
		)
		m := s.Missions(at(10))
		if m.Known != KnownYes || !m.ListedAt.Equal(at(1)) || !slices.Equal(idsOf(m), []MissionID{1}) {
			t.Fatalf("the first commander's missions = %+v, want mission 1 alone, from their own list", m)
		}
		if r := m.Rows[0]; r.Status != MissionIsActive || r.DestinationSystem != Some("Barnard's Star") || r.Collected.Given || r.OriginSystem != Some("Sol") {
			t.Errorf("the first commander's mission = %+v: the other's lines are not theirs", r)
		}
		s.Apply(login(11, other, otherFID))
		if m := s.Missions(at(12)); !m.ListedAt.Equal(at(4)) || !slices.Equal(idsOf(m), []MissionID{9, 2}) {
			t.Errorf("the other commander's missions = %v as of %v, want the stub 9 and 2, from their list", idsOf(m), m.ListedAt)
		}
	})
	t.Run("ranks", func(t *testing.T) {
		s := applied(
			login(0, pilot, pilotFID), theRanks(1), theProgress(1),
			login(2, other, otherFID), rankList(3, map[Ladder]int{LadderCombat: 8}), progressList(3, map[Ladder]int{LadderCombat: 50}),
			promotion(4, LadderTrade, 7),
			login(5, pilot, pilotFID),
		)
		if c := ladderRank(t, s, LadderCombat); c.Rank != Some(3) || c.Progress != Some(41) {
			t.Errorf("combat of the first commander = %+v, want rank 3 at 41 percent: the other's lists are not theirs", c)
		}
		if tr := ladderRank(t, s, LadderTrade); tr.Rank != Some(5) || tr.Progress != Some(88) {
			t.Errorf("trade of the first commander = %+v, want rank 5 at 88 percent: the other's promotion is not theirs", tr)
		}
		if r := s.Ranks(); !r.ListedAt.Equal(at(1)) {
			t.Errorf("listed at %v, want the first commander's list at %v", r.ListedAt, at(1))
		}
		s.Apply(login(6, other, otherFID))
		if c, tr := ladderRank(t, s, LadderCombat), ladderRank(t, s, LadderTrade); c.Rank != Some(8) || tr.Rank != Some(7) || tr.Progress != Some(0) {
			t.Errorf("the other commander: combat %+v, trade %+v; want combat 8 and trade 7 at 0 percent", c, tr)
		}
	})
	t.Run("vouchers", func(t *testing.T) {
		s := applied(
			login(0, pilot, pilotFID), awarded(1, VoucherBounty, gaia, 10000), awarded(2, VoucherCombatBond, consti, 4000),
			login(3, other, otherFID), awarded(4, VoucherBounty, gaia, 500), awarded(4, VoucherBounty, workers, 700),
			redeemed(5, VoucherCombatBond, consti, 4000), redeemed(5, VoucherBounty, "", 1), Died{Stamp: st(6)},
			awarded(7, VoucherCombatBond, consti, 900),
			login(8, pilot, pilotFID),
		)
		v := vouchersOf(t, s)
		rowsAre(t, "the first commander's bounties", v.Bounties, VoucherRow{gaia, 10000})
		rowsAre(t, "the first commander's combat bonds", v.CombatBonds, VoucherRow{consti, 4000})
		if v.CountsFromReason != CountsFromOldestJournal || v.RedemptionsNamingNoFaction != 0 {
			t.Errorf("the first commander's ledger = %+v: the other's death and redemptions are not theirs", v)
		}
		s.Apply(login(9, other, otherFID))
		v = vouchersOf(t, s)
		rowsAre(t, "the other commander's bounties", v.Bounties)
		rowsAre(t, "the other commander's combat bonds", v.CombatBonds, VoucherRow{consti, 900})
		if v.CountsFromReason != CountsFromLastDeath || !v.CountsFrom.Equal(at(6)) {
			t.Errorf("the other commander counts from %v, %v; want their death", v.CountsFrom, v.CountsFromReason)
		}
	})
}
