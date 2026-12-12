package commander

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The materials of these tests are the game's own; every count is made up.
// Their grades, and so their caps, are the table's: iron is raw grade 1 (cap
// 300), arsenic raw grade 2 (250), chemicalprocessors manufactured grade 2
// (250), militarygradealloys manufactured grade 5 (100), adaptiveencryptors
// and dataminedwake encoded grade 5 (100). tg_abrasion02 is a row in doubt:
// it has no cap.

// madeUpMaterial is a symbol no table holds.
const madeUpMaterial = "madeupmaterial"

// amt returns an amount of a material.
func amt(name string, count int) MaterialAmount { return MaterialAmount{Name: name, Count: count} }

// listed returns a MaterialsListed of the amounts given.
func listed(minutes int, amounts ...MaterialAmount) MaterialsListed {
	return MaterialsListed{Stamp: st(minutes), Materials: amounts}
}

// changed returns a MaterialsChanged of the amounts given.
func changed(minutes int, amounts ...MaterialAmount) MaterialsChanged {
	return MaterialsChanged{Stamp: st(minutes), Changes: amounts}
}

// withMaterials returns a State with a login of the default commander, then
// each event in order.
func withMaterials(events ...Event) *State {
	return applied(append([]Event{login(0, pilot, pilotFID)}, events...)...)
}

// counts returns the counts the current commander's state holds, and fails
// the test when no list is held.
func counts(t *testing.T, s *State) map[string]int {
	t.Helper()
	held, ok := s.MaterialCounts()
	if !ok {
		t.Fatal("no list of materials is held")
	}
	return held.Counts
}

func TestMaterialsListReplacesEverything(t *testing.T) {
	s := withMaterials(
		listed(1, amt("Iron", 10), amt("arsenic", 5), amt("$dataminedwake_name;", 2)),
		changed(2, amt("chemicalprocessors", 4)),
		listed(3, amt("iron", 7), amt("MilitaryGradeAlloys", 1)),
	)
	want := map[string]int{"iron": 7, "militarygradealloys": 1}
	held, _ := s.MaterialCounts()
	got, listedAt := held.Counts, held.ListedAt
	if !reflect.DeepEqual(got, want) {
		t.Errorf("counts after the second list = %v, want %v: a material the list does not name is at zero", got, want)
	}
	if !listedAt.Equal(at(3)) {
		t.Errorf("listed at %v, want %v", listedAt, at(3))
	}
	m := s.Materials()
	if m.Known != KnownYes || !m.ListedAt.Equal(at(3)) || m.ChangesSinceList != 0 {
		t.Errorf("materials = %+v, want known, listed at %v, no change since", m, at(3))
	}
	if h := m.Holding("Arsenic"); h.Count != 0 || !h.InTable {
		t.Errorf("arsenic, left out of the list = %+v, want held at zero", h)
	}
}

func TestMaterialChanges(t *testing.T) {
	start := listed(1, amt("iron", 10), amt("arsenic", 20), amt("chemicalprocessors", 30),
		amt("adaptiveencryptors", 40), amt("militarygradealloys", 50))
	// Each kind of line, as journal hands it over: the amounts a line of
	// that kind adds or spends, with their sign.
	cases := []struct {
		name   string
		change MaterialsChanged
		want   map[string]int
	}{
		{"MaterialCollected", changed(2, amt("Iron", 3)), map[string]int{"iron": 13}},
		{"MaterialDiscarded", changed(2, amt("arsenic", -4)), map[string]int{"arsenic": 16}},
		{"MaterialTrade", changed(2, amt("chemicalprocessors", -6), amt("adaptiveencryptors", 1)),
			map[string]int{"chemicalprocessors": 24, "adaptiveencryptors": 41}},
		{"EngineerCraft", changed(2, amt("iron", -1), amt("arsenic", -2), amt("militarygradealloys", -3)),
			map[string]int{"iron": 9, "arsenic": 18, "militarygradealloys": 47}},
		{"EngineerContribution", changed(2, amt("$militarygradealloys_name;", -10)), map[string]int{"militarygradealloys": 40}},
		{"Synthesis", changed(2, amt("iron", -2), amt("Arsenic", -1)), map[string]int{"iron": 8, "arsenic": 19}},
		{"TechnologyBroker", changed(2, amt("adaptiveencryptors", -12)), map[string]int{"adaptiveencryptors": 28}},
		{"ScientificResearch", changed(2, amt("chemicalprocessors", -5)), map[string]int{"chemicalprocessors": 25}},
		{"MissionCompleted", changed(2, amt("arsenic", 3), amt("dataminedwake", 2)), map[string]int{"arsenic": 23, "dataminedwake": 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := withMaterials(start, tc.change)
			got := counts(t, s)
			for sym, n := range tc.want {
				if got[sym] != n {
					t.Errorf("%s = %d, want %d", sym, got[sym], n)
				}
			}
			for _, m := range start.Materials {
				if _, changedHere := tc.want[m.Name]; !changedHere && got[m.Name] != m.Count {
					t.Errorf("%s = %d, want it untouched at %d", m.Name, got[m.Name], m.Count)
				}
			}
			m := s.Materials()
			if m.ChangesSinceList != 1 {
				t.Errorf("changes since the list = %d, want 1", m.ChangesSinceList)
			}
			for sym := range tc.want {
				if h := m.Holding(sym); !h.At.Equal(at(2)) {
					t.Errorf("%s set at %v, want the change's time %v", sym, h.At, at(2))
				}
			}
			if _, touched := tc.want["iron"]; !touched && !m.Holding("iron").At.Equal(at(1)) {
				h := m.Holding("iron")
				t.Errorf("iron, untouched, set at %v, want the list's time %v", h.At, at(1))
			}
		})
	}
}

// TestSynthesisedIsReadByNoRule checks that a Synthesised, which says which
// spend was a synthesis, changes nothing of the state: the state after a
// synthesis's two events equals the state after its MaterialsChanged alone,
// and the synthesis is one change since the list, not two. It is the same
// with no list held and with no commander logged in.
func TestSynthesisedIsReadByNoRule(t *testing.T) {
	spent := changed(2, amt("iron", -2), amt("Nickel", -1))
	synthesised := Synthesised{Stamp: st(2), Materials: []MaterialAmount{amt("iron", 2), amt("Nickel", 1)}}
	for _, tc := range []struct {
		name   string
		before []Event
	}{
		{"with_a_list", []Event{login(0, pilot, pilotFID), listed(1, amt("iron", 10), amt("nickel", 10))}},
		{"with_no_list", []Event{login(0, pilot, pilotFID)}},
		{"with_no_login", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			without := applied(append(slices.Clone(tc.before), spent)...)
			with := applied(append(slices.Clone(tc.before), spent, synthesised)...)
			if !reflect.DeepEqual(with, without) {
				t.Errorf("the state with the Synthesised differs from the state without it:\n%+v\nwant\n%+v", with.Materials(), without.Materials())
			}
			// A Synthesised alone moves the time of the newest line read, as
			// every event does, and nothing else.
			alone, base := applied(append(slices.Clone(tc.before), synthesised)...), applied(tc.before...)
			if !alone.asOf.Equal(at(2)) {
				t.Errorf("a Synthesised alone: newest line at %v, want its time %v", alone.asOf, at(2))
			}
			alone.asOf = base.asOf
			if !reflect.DeepEqual(alone, base) {
				t.Errorf("a Synthesised alone changed the state: %+v, want %+v", alone.Materials(), base.Materials())
			}
		})
	}
	t.Run("one_change_since_the_list", func(t *testing.T) {
		s := withMaterials(listed(1, amt("iron", 10), amt("nickel", 10)), spent, synthesised)
		m := s.Materials()
		if m.ChangesSinceList != 1 {
			t.Errorf("changes since the list = %d, want 1: a synthesis is one change", m.ChangesSinceList)
		}
		if got := counts(t, s); got["iron"] != 8 || got["nickel"] != 9 {
			t.Errorf("counts = %v, want iron 8 and nickel 9: spent once", got)
		}
	})
}

func TestMaterialCountNeverBelowZero(t *testing.T) {
	s := withMaterials(
		listed(1, amt("iron", 3)),
		changed(2, amt("iron", -5), amt(madeUpMaterial, -2), amt("tg_abrasion02", -1)),
		changed(3, amt("iron", 2)),
	)
	got := counts(t, s)
	want := map[string]int{"iron": 2, madeUpMaterial: 0, "tg_abrasion02": 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("counts = %v, want %v: each count is clamped at zero after the event that spent past it", got, want)
	}
}

func TestClampAfterEveryEvent(t *testing.T) {
	t.Run("collect_at_the_cap_then_spend", func(t *testing.T) {
		// The game logs a collection in full at the cap: 100 of a grade 5
		// material, 3 more collected, then 5 spent, is 95, not 98.
		s := withMaterials(
			listed(1, amt("dataminedwake", 100)),
			changed(2, amt("dataminedwake", 3)),
			changed(3, amt("dataminedwake", -5)),
		)
		if got := counts(t, s)["dataminedwake"]; got != 95 {
			t.Errorf("dataminedwake = %d, want 95", got)
		}
	})
	t.Run("collect_past_the_cap", func(t *testing.T) {
		s := withMaterials(listed(1, amt("iron", 299), amt("arsenic", 240)),
			changed(2, amt("iron", 3)), changed(3, amt("arsenic", 30)))
		got := counts(t, s)
		if got["iron"] != 300 || got["arsenic"] != 250 {
			t.Errorf("iron %d, arsenic %d; want each at its cap, 300 and 250", got["iron"], got["arsenic"])
		}
		m := s.Materials()
		iron := m.Holding("iron")
		if iron.Cap != Some(300) || iron.Room != Some(0) || !iron.AtCap {
			t.Errorf("iron = %+v, want cap 300, room 0, at the cap", iron)
		}
	})
	t.Run("grade_in_doubt_is_not_clamped", func(t *testing.T) {
		s := withMaterials(listed(1, amt("tg_abrasion02", 140), amt(madeUpMaterial, 500)),
			changed(2, amt("tg_abrasion02", 400), amt(madeUpMaterial, 1)))
		got := counts(t, s)
		if got["tg_abrasion02"] != 540 || got[madeUpMaterial] != 501 {
			t.Errorf("counts = %v, want 540 and 501: a material with no cap is never clamped at the top", got)
		}
		h := s.Materials().Holding("tg_abrasion02")
		if h.Cap.Given || h.Room.Given || h.AtCap || h.Material.Unsure == "" {
			t.Errorf("a row in doubt = %+v, want no cap, no room, its reason", h)
		}
	})
}

func TestMaterialHeldAtZeroIsNotLost(t *testing.T) {
	// The line's category is never read: journal hands over the symbol and
	// the amount alone. These are the two cases the earlier research found
	// lost by readers that trusted it.
	t.Run("trade_without_a_category", func(t *testing.T) {
		s := withMaterials(listed(1, amt("chemicalprocessors", 12)),
			changed(2, amt("chemicalprocessors", -6), amt("conductivecomponents", 2)))
		h := s.Materials().Holding("conductivecomponents")
		if h.Count != 2 || h.Material.Category != gamedata.CategoryManufactured || !h.InTable {
			t.Errorf("a material received in a trade, held at zero = %+v, want 2, manufactured from the table", h)
		}
	})
	t.Run("reward_tagged_elements", func(t *testing.T) {
		// A reward tagged Elements, which would read as raw: the material is
		// encoded, and the table says so.
		s := withMaterials(listed(1, amt("iron", 5)), changed(2, amt("scrambledemissiondata", 3)))
		h := s.Materials().Holding("scrambledemissiondata")
		if h.Count != 3 || h.Material.Category != gamedata.CategoryEncoded {
			t.Errorf("a material rewarded, held at zero = %+v, want 3, encoded from the table", h)
		}
	})
}

func TestMaterialInNoTable(t *testing.T) {
	s := withMaterials(listed(1, amt("iron", 5), amt("MadeUpMaterial", 7)), changed(2, amt("tg_abrasion02", 4)))
	m := s.Materials()
	h := m.Holding(madeUpMaterial)
	if h.InTable || h.Count != 7 || h.Cap.Given || h.Room.Given || h.AtCap || h.Material.Symbol != madeUpMaterial {
		t.Errorf("a material in no table = %+v, want kept at 7, by its symbol, with no cap", h)
	}
	if n := len(m.Held); n != 3 || m.Held[n-1].Symbol != madeUpMaterial {
		t.Errorf("held = %+v, want three, the one in no table last", m.Held)
	}
	w := MaterialWarnings(m.Held)
	want := []Warning{
		{Kind: WarnMaterialNotInTable, Count: 1},
		{Kind: WarnMaterialUnsure, Symbol: "tg_abrasion02", Reason: m.Holding("tg_abrasion02").Material.Unsure},
	}
	if !reflect.DeepEqual(w, want) {
		t.Errorf("warnings = %+v, want %+v", w, want)
	}
	if got := MaterialWarnings(m.Held[:1]); got != nil {
		t.Errorf("warnings of iron alone = %+v, want none", got)
	}
	if want[1].Reason == "" || strings.Contains(want[1].Reason, madeUpMaterial) {
		t.Errorf("the reason of a row in doubt = %q, want the table's", want[1].Reason)
	}
}

func TestMaterialsView(t *testing.T) {
	t.Run("order_and_figures", func(t *testing.T) {
		s := withMaterials(listed(1, amt("dataminedwake", 2), amt("militarygradealloys", 4), amt("arsenic", 100),
			amt("adaptiveencryptors", 7), amt("iron", 299), amt(madeUpMaterial, 1)), changed(2, amt("arsenic", 3)))
		m := s.Materials()
		var order []string
		for _, h := range m.Held {
			order = append(order, h.Symbol)
		}
		wantOrder := []string{"iron", "arsenic", "militarygradealloys", "adaptiveencryptors", "dataminedwake", madeUpMaterial}
		if !reflect.DeepEqual(order, wantOrder) {
			t.Errorf("order = %v, want %v: category, grade, name, then the unknown", order, wantOrder)
		}
		arsenic := m.Holding("Arsenic")
		if arsenic.Count != 103 || arsenic.Cap != Some(250) || arsenic.Room != Some(147) || arsenic.AtCap || arsenic.Material.Name != "Arsenic" {
			t.Errorf("arsenic = %+v, want 103 of 250, room 147", arsenic)
		}
		if m.ChangesSinceList != 1 || !m.ListedAt.Equal(at(1)) {
			t.Errorf("changes %d listed %v, want 1 and %v", m.ChangesSinceList, m.ListedAt, at(1))
		}
		zinc := m.Holding("zinc")
		if zinc.Count != 0 || !zinc.At.IsZero() || zinc.Cap != Some(250) || zinc.Room != Some(250) {
			t.Errorf("zinc, never named = %+v, want 0 of 250 and no time", zinc)
		}
	})
	t.Run("not_known", func(t *testing.T) {
		if m := NewState().Materials(); m.Known != NotInJournals || m.Held != nil {
			t.Errorf("no commander: %+v, want not in the journals", m)
		}
		if m := withMaterials(changed(1, amt("iron", 3))).Materials(); m.Known != NotWrittenYet {
			t.Errorf("a login still arriving with no list: %v, want not written yet", m.Known)
		}
		if _, ok := withMaterials(changed(1, amt("iron", 3))).MaterialCounts(); ok {
			t.Error("counts given with no list held")
		}
		done := withMaterials(LoginListsArrived{Stamp: st(1)})
		if m := done.Materials(); m.Known != NotInJournals {
			t.Errorf("a login whose lists arrived with no materials: %v, want not in the journals", m.Known)
		}
	})
	t.Run("kept_for_each_commander", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), listed(1, amt("iron", 5)),
			login(2, other, otherFID), listed(3, amt("iron", 9)), changed(4, amt("iron", 1)),
			login(5, pilot, pilotFID))
		if got := counts(t, s)["iron"]; got != 5 {
			t.Errorf("iron of the first commander = %d, want 5: the other's change is not theirs", got)
		}
		if s := applied(listed(0, amt("iron", 5)), login(1, pilot, pilotFID)); s.Materials().Known == KnownYes {
			t.Error("a list before any login was applied")
		}
	})
	t.Run("a_copy", func(t *testing.T) {
		s := withMaterials(listed(1, amt("iron", 5)))
		m := s.Materials()
		m.Held[0].Count = 99
		c := counts(t, s)
		c["iron"] = 77
		if got := counts(t, s)["iron"]; got != 5 || s.Materials().Held[0].Count != 5 {
			t.Errorf("changing a copy changed the state: %d", got)
		}
	})
}

func TestTrackerMaterials(t *testing.T) {
	older := file(0, append(session(0, pilot, pilotFID, "Sol", 1000), listed(1, amt("iron", 50)))...)
	newest := file(1, login(1440, pilot, pilotFID), listed(1440, amt("iron", 10), amt("arsenic", 4)),
		loadedIn(1440, pilot, pilotFID, "FlightSuit", 2000), changed(1450, amt("iron", 2)))
	src := source(older, newest)
	tr := track(src)
	v, err := tr.Materials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if v.Counts.FilesWalked != 1 || src.olderCalls != 0 {
		t.Errorf("walked %d files and asked for %d older, want the newest alone: the list comes with every login", v.Counts.FilesWalked, src.olderCalls)
	}
	if src.statusCalls+src.modulePowerCalls+src.routeCalls != 0 {
		t.Error("the materials question read a side file")
	}
	m := v.Materials
	if m.Known != KnownYes || m.Holding("iron").Count != 12 || m.Holding("arsenic").Count != 4 || m.ChangesSinceList != 1 {
		t.Errorf("materials = %+v, want iron 12, arsenic 4, one change", m)
	}
	if !v.AsOf.Equal(at(1450)) || !m.ListedAt.Equal(at(1440)) {
		t.Errorf("as of %v, listed at %v", v.AsOf, m.ListedAt)
	}
	for _, w := range v.Warnings {
		if w.Kind == WarnMaterialNotInTable || w.Kind == WarnMaterialUnsure {
			t.Errorf("the view carries a material warning %+v; the answer adds those", w)
		}
	}

	// Asked again after a new change: the copy handed out before is not
	// changed.
	src.add(newest, changed(1460, amt("arsenic", -1)))
	again, err := tr.Materials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if again.Materials.Holding("arsenic").Count != 3 || m.Holding("arsenic").Count != 4 {
		t.Errorf("arsenic now %d, before %d; want 3 and 4", again.Materials.Holding("arsenic").Count, m.Holding("arsenic").Count)
	}
}

func TestEveryMaterialOfTheTableHasACapOrADoubt(t *testing.T) {
	for _, m := range gamedata.AllMaterials() {
		h := holdingOf(m.Symbol, 0, time.Time{})
		if h.Cap.Given == (m.Unsure != "") {
			t.Errorf("%s: cap given %v, unsure %q", m.Symbol, h.Cap.Given, m.Unsure)
		}
	}
}
