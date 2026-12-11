package commander

import (
	"reflect"
	"testing"
)

// The tests of the rule for a gain the game does not log: the materials of a
// Powerplay rank reward. Every value is made up.

// seenPowerplay returns a MeritsGained: a PowerplayMerits line, which does to
// the materials what a Powerplay and a PowerplayJoin line do.
func seenPowerplay(minutes int) MeritsGained { return MeritsGained{Stamp: st(minutes)} }

// rankChanged returns a PowerplayRankChanged: a PowerplayRank line.
func rankChanged(minutes int) PowerplayRankChanged {
	return PowerplayRankChanged{Stamp: st(minutes)}
}

// powerplayFacts returns the two facts the current commander's state holds
// about the time since the last list of materials: whether a Powerplay line
// was applied, as the materials replay reads it, and whether the Powerplay
// rank changed, as the materials say. Both are false when no list is held.
func powerplayFacts(t *testing.T, s *State) (powerplay, rank bool) {
	t.Helper()
	held, ok := s.MaterialCounts()
	m := s.Materials()
	if ok != (m.Known == KnownYes) {
		t.Fatalf("MaterialCounts says a list is held %v, Materials %v", ok, m.Known)
	}
	return held.PowerplaySinceList, m.RankChangedSinceList
}

// rankRewardWarnings counts the WarnRankRewardNotCounted of a list of
// warnings, and checks that each holds no value.
func rankRewardWarnings(t *testing.T, ws []Warning) int {
	t.Helper()
	n := 0
	for _, w := range ws {
		if w.Kind != WarnRankRewardNotCounted {
			continue
		}
		n++
		if w != (Warning{Kind: WarnRankRewardNotCounted}) {
			t.Errorf("the warning %+v holds a value, want its kind alone", w)
		}
	}
	return n
}

// askMaterials asks a Tracker for Materials and fails the test on an error.
func askMaterials(t *testing.T, tr *Tracker) MaterialsView {
	t.Helper()
	v, err := tr.Materials(t.Context())
	if err != nil {
		t.Fatalf("Materials: %v", err)
	}
	return v
}

func TestRankRewardRule(t *testing.T) {
	facts := func(t *testing.T, s *State, wantPowerplay, wantRank bool) {
		t.Helper()
		if p, r := powerplayFacts(t, s); p != wantPowerplay || r != wantRank {
			t.Errorf("a Powerplay line since the list %v, the rank changed since %v; want %v and %v", p, r, wantPowerplay, wantRank)
		}
	}

	t.Run("rank_line_after_the_list", func(t *testing.T) {
		facts(t, withMaterials(listed(1, amt("iron", 5)), rankChanged(2)), true, true)
		src := source(file(0, append(session(0, pilot, pilotFID, "Sol", 1000), listed(2, amt("iron", 5)), rankChanged(3))...))
		v := askMaterials(t, track(src))
		if n := rankRewardWarnings(t, v.Warnings); n != 1 || !v.Materials.RankChangedSinceList {
			t.Errorf("%d warnings of a rank reward, rank changed %v; want one, and true", n, v.Materials.RankChangedSinceList)
		}
	})

	t.Run("powerplay_line_alone", func(t *testing.T) {
		facts(t, withMaterials(listed(1, amt("iron", 5)), seenPowerplay(2), seenPowerplay(3)), true, false)
		src := source(file(0, append(session(0, pilot, pilotFID, "Sol", 1000), listed(2, amt("iron", 5)), seenPowerplay(3))...))
		if n := rankRewardWarnings(t, askMaterials(t, track(src)).Warnings); n != 0 {
			t.Errorf("%d warnings of a rank reward after a Powerplay line that is not a rank line, want none", n)
		}
		// A rank line after it sets the second fact too.
		facts(t, withMaterials(listed(1, amt("iron", 5)), seenPowerplay(2), rankChanged(3), seenPowerplay(4)), true, true)
	})

	t.Run("line_before_the_list", func(t *testing.T) {
		facts(t, withMaterials(seenPowerplay(1), rankChanged(1), listed(2, amt("iron", 5))), false, false)
		src := source(file(0, append([]Event{login(0, pilot, pilotFID), rankChanged(0), listed(1, amt("iron", 5))},
			session(1, pilot, pilotFID, "Sol", 1000)[1:]...)...))
		if n := rankRewardWarnings(t, askMaterials(t, track(src)).Warnings); n != 0 {
			t.Errorf("%d warnings of a rank reward for a rank line before the list, want none", n)
		}
	})

	t.Run("no_list_held", func(t *testing.T) {
		s := withMaterials(seenPowerplay(1), rankChanged(2))
		if _, ok := s.MaterialCounts(); ok {
			t.Fatal("a list is held, want none")
		}
		if m := s.current.materials; m.powerplaySince || m.rankChangedSince {
			t.Errorf("a line with no list held set a fact: %+v", m)
		}
		// Nor does a line before any login.
		s = applied(rankChanged(0), login(1, pilot, pilotFID), listed(2, amt("iron", 5)))
		facts(t, s, false, false)
	})

	t.Run("another_commanders_line", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), listed(1, amt("iron", 5)),
			login(2, other, otherFID), listed(3, amt("iron", 9)), seenPowerplay(4), rankChanged(5),
			login(6, pilot, pilotFID))
		facts(t, s, false, false)
		// The other commander's facts are theirs, and still held.
		s.Apply(login(7, other, otherFID))
		facts(t, s, true, true)
	})

	t.Run("a_new_list_clears_both", func(t *testing.T) {
		facts(t, withMaterials(listed(1, amt("iron", 5)), seenPowerplay(2), rankChanged(3), listed(4, amt("iron", 10))), false, false)
		// A Powerplay line of the new list's own login comes after it, and
		// counts for the time since.
		facts(t, withMaterials(listed(1, amt("iron", 5)), rankChanged(2), listed(4, amt("iron", 10)), seenPowerplay(5)), true, false)
	})

	t.Run("counts_do_not_change", func(t *testing.T) {
		before := withMaterials(listed(1, amt("iron", 5), amt("arsenic", 7)), changed(2, amt("iron", 3)))
		after := withMaterials(listed(1, amt("iron", 5), amt("arsenic", 7)), changed(2, amt("iron", 3)),
			seenPowerplay(3), rankChanged(4), seenPowerplay(5))
		b, a := before.Materials(), after.Materials()
		if !a.RankChangedSinceList || a.ChangesSinceList != 1 {
			t.Errorf("rank changed %v, %d changes since the list; want true and 1: a Powerplay line is no change", a.RankChangedSinceList, a.ChangesSinceList)
		}
		a.RankChangedSinceList = false
		if !reflect.DeepEqual(a, b) {
			t.Errorf("the materials after the Powerplay lines\n got %+v\nwant %+v", a, b)
		}
		bc, _ := before.MaterialCounts()
		ac, _ := after.MaterialCounts()
		if !reflect.DeepEqual(ac.Counts, bc.Counts) || !ac.ListedAt.Equal(bc.ListedAt) {
			t.Errorf("counts %v listed %v, want %v listed %v", ac.Counts, ac.ListedAt, bc.Counts, bc.ListedAt)
		}
	})

	t.Run("engineering_inputs_carries_it", func(t *testing.T) {
		folder := func(events ...Event) *fakeSource {
			return source(file(0, aboard(append([]Event{listed(2, amt("iron", 10)), theLoginList(2)}, events...)...)...))
		}
		for name, tc := range map[string]struct {
			events []Event
			want   int
		}{
			"rank_changed": {[]Event{seenPowerplay(5), rankChanged(6)}, 1},
			"not_changed":  {[]Event{seenPowerplay(5)}, 0},
		} {
			e := engineeringInputs(t, track(folder(tc.events...)))
			m := askMaterials(t, track(folder(tc.events...)))
			if n := rankRewardWarnings(t, e.Warnings); n != tc.want {
				t.Errorf("%s: EngineeringInputs carries %d warnings of a rank reward, want %d", name, n, tc.want)
			}
			if n := rankRewardWarnings(t, m.Warnings); n != tc.want {
				t.Errorf("%s: Materials carries %d warnings of a rank reward, want %d", name, n, tc.want)
			}
			if !reflect.DeepEqual(e.Materials, m.Materials) {
				t.Errorf("%s: the materials of the two views differ\n%+v\n%+v", name, e.Materials, m.Materials)
			}
		}
	})

	t.Run("materials_not_known", func(t *testing.T) {
		// A login whose lists arrived with no list of materials, and a rank
		// line after it: the materials are not known, and carry no warning.
		src := func() *fakeSource {
			return source(file(0, append(session(0, pilot, pilotFID, "Sol", 1000), seenPowerplay(2), rankChanged(3))...))
		}
		m := askMaterials(t, track(src()))
		if m.Materials.Known == KnownYes {
			t.Fatalf("materials %v, want not known", m.Materials.Known)
		}
		if n := rankRewardWarnings(t, m.Warnings); n != 0 || m.Materials.RankChangedSinceList {
			t.Errorf("%d warnings of a rank reward, rank changed %v, for materials not known; want none", n, m.Materials.RankChangedSinceList)
		}
		if n := rankRewardWarnings(t, engineeringInputs(t, track(src())).Warnings); n != 0 {
			t.Errorf("EngineeringInputs carries %d warnings of a rank reward with no materials known, want none", n)
		}
		// Nor do they when the warning would hold for a list held: the view
		// of materials not known never carries it.
		if w := materialsWarnings(Materials{Known: NotInJournals, RankChangedSinceList: true}); w != nil {
			t.Errorf("materials not known give %+v, want no warning", w)
		}
	})

	t.Run("same_whatever_was_asked_before", func(t *testing.T) {
		// The list and the lines after it are in an older file than the
		// newest, which holds no login. A still older file holds a rank line
		// after its own list, which the later list clears.
		folder := func(lines ...Event) func() *fakeSource {
			return func() *fakeSource {
				oldest := file(-2, append(session(-2880, pilot, pilotFID, "Sol", 1000), listed(-2879, amt("iron", 1)), rankChanged(-2878))...)
				older := file(-1, append(session(-1440, pilot, pilotFID, "Sol", 1000), lines...)...)
				newest := part(-1, 2, jumped(-1400, "Achenar"))
				return source(oldest, older, newest)
			}
		}
		for name, tc := range map[string]struct {
			src                     func() *fakeSource
			wantPowerplay, wantRank bool
		}{
			"rank_line_after_the_list": {folder(listed(-1439, amt("iron", 5)), seenPowerplay(-1438), rankChanged(-1437)), true, true},
			"powerplay_line_alone":     {folder(listed(-1439, amt("iron", 5)), seenPowerplay(-1438)), true, false},
			"lines_before_the_list":    {folder(seenPowerplay(-1439), rankChanged(-1439), listed(-1438, amt("iron", 5))), false, false},
		} {
			for _, order := range []struct {
				name   string
				before func(t *testing.T, tr *Tracker)
				twice  bool
			}{
				{"asked_first", func(*testing.T, *Tracker) {}, false},
				{"after_status", func(t *testing.T, tr *Tracker) { status(t, tr) }, false},
				{"after_vouchers", func(t *testing.T, tr *Tracker) {
					if _, err := tr.Vouchers(t.Context()); err != nil {
						t.Fatal(err)
					}
				}, false},
				{"twice", func(*testing.T, *Tracker) {}, true},
			} {
				t.Run(name+"/"+order.name, func(t *testing.T) {
					tr := track(tc.src())
					order.before(t, tr)
					asks := 1
					if order.twice {
						asks = 2
					}
					for range asks {
						v := askMaterials(t, tr)
						if !v.Materials.ListedAt.Equal(at(-1439)) && !v.Materials.ListedAt.Equal(at(-1438)) {
							t.Fatalf("listed at %v, want the older file's list", v.Materials.ListedAt)
						}
						facts(t, tr.state, tc.wantPowerplay, tc.wantRank)
						want := 0
						if tc.wantRank {
							want = 1
						}
						if n := rankRewardWarnings(t, v.Warnings); n != want {
							t.Errorf("%d warnings of a rank reward, want %d", n, want)
						}
						if n := rankRewardWarnings(t, engineeringInputs(t, tr).Warnings); n != want {
							t.Errorf("EngineeringInputs: %d warnings of a rank reward, want %d", n, want)
						}
					}
				})
			}
		}
	})
}

// TestLeavingAPowerIsNoPowerplayLineForMaterials checks that the materials
// rule of a gain the game does not log is mapped onto the Powerplay events
// unchanged: a PledgeListed, a PledgeJoined and a MeritsGained each do what a
// Powerplay line did, and a PowerplayRankChanged what a rank line did,
// whatever they hold, while a PledgeLeft, a PledgeDefected and a
// ReputationListed do nothing to the materials.
func TestLeavingAPowerIsNoPowerplayLineForMaterials(t *testing.T) {
	facts := func(t *testing.T, s *State, wantPowerplay, wantRank bool) {
		t.Helper()
		if p, r := powerplayFacts(t, s); p != wantPowerplay || r != wantRank {
			t.Errorf("a Powerplay line since the list %v, the rank changed since %v; want %v and %v", p, r, wantPowerplay, wantRank)
		}
	}
	power := Some("Made Up Power")

	for name, e := range map[string]Event{
		"left":            PledgeLeft{Stamp: st(2), Power: power},
		"left_no_power":   PledgeLeft{Stamp: st(2)},
		"defected":        PledgeDefected{Stamp: st(2), FromPower: power, ToPower: Some("Another Made Up Power")},
		"reputation_list": ReputationListed{Stamp: st(2), Empire: Some(12.5)},
	} {
		t.Run(name, func(t *testing.T) {
			s := withMaterials(listed(1, amt("iron", 5)), e)
			facts(t, s, false, false)
			src := source(file(0, append(session(0, pilot, pilotFID, "Sol", 1000), listed(2, amt("iron", 5)), e)...))
			v := askMaterials(t, track(src))
			if n := rankRewardWarnings(t, v.Warnings); n != 0 || v.Materials.RankChangedSinceList {
				t.Errorf("%d warnings of a rank reward, rank changed %v, after a %T; want none", n, v.Materials.RankChangedSinceList, e)
			}
			// Nor does it clear what a Powerplay line set.
			facts(t, withMaterials(listed(1, amt("iron", 5)), rankChanged(2), e), true, true)
			// And the counts stay as they were.
			before := withMaterials(listed(1, amt("iron", 5)), changed(2, amt("iron", 3)))
			after := withMaterials(listed(1, amt("iron", 5)), changed(2, amt("iron", 3)), e)
			if !reflect.DeepEqual(after.Materials(), before.Materials()) {
				t.Errorf("the materials after a %T\n got %+v\nwant %+v", e, after.Materials(), before.Materials())
			}
		})
	}

	t.Run("each_line_of_a_pledge", func(t *testing.T) {
		for name, tc := range map[string]struct {
			e        Event
			wantRank bool
		}{
			"pledge_listed":      {PledgeListed{Stamp: st(2), Power: power, Rank: Some(3), Merits: Some[int64](1234), SecondsPledged: Some[int64](86400)}, false},
			"pledge_listed_bare": {PledgeListed{Stamp: st(2)}, false},
			"pledge_joined":      {PledgeJoined{Stamp: st(2), Power: power}, false},
			"merits_gained":      {MeritsGained{Stamp: st(2), Power: power, Gained: Some[int64](50), Total: Some[int64](1284)}, false},
			"rank_changed":       {PowerplayRankChanged{Stamp: st(2), Power: power, Rank: Some(4)}, true},
			"rank_changed_bare":  {PowerplayRankChanged{Stamp: st(2)}, true},
		} {
			t.Run(name, func(t *testing.T) {
				facts(t, withMaterials(listed(1, amt("iron", 5)), tc.e), true, tc.wantRank)
				// A line with no list held still changes nothing.
				if m := withMaterials(tc.e).current.materials; m.powerplaySince || m.rankChangedSince {
					t.Errorf("a %T with no list held set a fact: %+v", tc.e, m)
				}
			})
		}
	})
}
