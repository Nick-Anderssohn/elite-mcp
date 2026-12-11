package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestReplayMaterialsLogic checks the materials replay on folders built by
// hand. Each folder is a login with its list, a line of each kind that
// changes materials, and a second login with its list. The second list
// agrees with the changes in the matching folder; in each other folder one
// material is planted wrong, in each way a count can disagree, and must be
// reported; and only a commander's first list is set aside. A gain the game
// did not log is allowed after a Powerplay line of the commander since the
// list before, and nowhere else.
func TestReplayMaterialsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	m := func(name string, count int) journaltest.Material {
		return journaltest.Material{Name: name, Count: count}
	}

	// login returns the start of a login block of a commander, with its
	// list.
	login := func(n int, fid string, list journaltest.Materials) []string {
		list.At = sec(n)
		return []string{
			journaltest.Commander{At: sec(n), FID: fid}.Line(),
			list.Line(),
			journaltest.LoadGame{At: sec(n), FID: fid}.Line(),
		}
	}
	first := journaltest.Materials{
		Raw:          []journaltest.Material{m("Iron", 299), m("arsenic", 10), m("nickel", 20)},
		Manufactured: []journaltest.Material{m("chemicalprocessors", 12), m("conductivecomponents", 2)},
		Encoded:      []journaltest.Material{m("dataminedwake", 99), m("shieldsoakanalysis", 30)},
	}
	// The changes since the first list, one line of each kind: Datamined
	// Wake Exceptions and iron collected past their caps; a trade with no
	// category; a roll's ingredients, one of them the material just
	// collected; a synthesis; a contribution; a discard; an unlock; a
	// donation; and a reward tagged Elements for a material held at zero.
	changes := []string{
		journaltest.MaterialCollected{At: sec(9), Category: "Encoded", Name: "dataminedwake", Count: 3}.Line(),
		journaltest.MaterialCollected{At: sec(10), Name: "iron", Count: 3}.Line(),
		journaltest.MaterialTrade{At: sec(11),
			Paid:     journaltest.TradeSide{Material: "chemicalprocessors", Quantity: 6, Omit: []string{"Category", "Category_Localised"}},
			Received: journaltest.TradeSide{Material: "chemicaldistillery", Quantity: 1, Omit: []string{"Category", "Category_Localised"}},
		}.Line(),
		journaltest.EngineerCraft{At: sec(12), Ingredients: []journaltest.Material{m("chemicalprocessors", 1), m("$DataMinedWake_name;", 2)}}.Line(),
		journaltest.Synthesis{At: sec(13), Materials: []journaltest.Material{m("nickel", 10)}}.Line(),
		journaltest.EngineerContribution{At: sec(14), Material: "arsenic", Quantity: 4}.Line(),
		journaltest.MaterialDiscarded{At: sec(15), Name: "conductivecomponents", Count: 2}.Line(),
		journaltest.TechnologyBroker{At: sec(16), Materials: []journaltest.Material{m("shieldsoakanalysis", 15)}}.Line(),
		journaltest.ScientificResearch{At: sec(17), Name: "nickel", Count: 5}.Line(),
		journaltest.MissionCompleted{At: sec(18), MaterialsReward: []journaltest.Material{{Name: "scrambledemissiondata", Count: 3, Category: "Elements"}}}.Line(),
	}
	// The list the game writes after them: iron at its cap of 300, not 302;
	// Datamined Wake Exceptions at its cap of 100, less the 2 the roll
	// spent: 98, not 100; conductive components spent to zero and named.
	second := func() journaltest.Materials {
		return journaltest.Materials{
			Raw:          []journaltest.Material{m("iron", 300), m("arsenic", 6), m("nickel", 5)},
			Manufactured: []journaltest.Material{m("chemicalprocessors", 5), m("conductivecomponents", 0), m("chemicaldistillery", 1)},
			Encoded:      []journaltest.Material{m("dataminedwake", 98), m("shieldsoakanalysis", 15), m("scrambledemissiondata", 3)},
		}
	}
	folder := func(list journaltest.Materials) []string {
		lines := []string{journaltest.Fileheader{At: at}.Line()}
		lines = append(lines, login(1, "", first)...)
		lines = append(lines, changes...)
		return append(lines, login(30, "", list)...)
	}
	with := func(change func(l *journaltest.Materials)) []string {
		l := second()
		change(&l)
		return folder(l)
	}
	// afterPowerplay is with, and a Powerplay line of the commander after
	// the changes, before the second login: the line given, or a rank line.
	afterPowerplay := func(change func(l *journaltest.Materials), line ...string) []string {
		if len(line) == 0 {
			line = []string{journaltest.PowerplayRank{At: sec(20)}.Line()}
		}
		l := second()
		change(&l)
		lines := []string{journaltest.Fileheader{At: at}.Line()}
		lines = append(lines, login(1, "", first)...)
		lines = append(lines, changes...)
		lines = append(lines, line...)
		return append(lines, login(30, "", l)...)
	}
	// gained is a change to the second list: 5 arsenic and 5 zinc above
	// the counts held, zinc not held at all.
	gained := func(l *journaltest.Materials) {
		l.Raw[1].Count += 5
		l.Raw = append(l.Raw, m("zinc", 5))
	}

	// Nine materials are held or listed: every one of them is compared.
	const compared = 9
	cases := []struct {
		name  string
		lines []string
		want  materialsReplayCount
	}{
		{
			name:  "matching",
			lines: folder(second()),
			want:  materialsReplayCount{Cases: 1, Matched: 1, SetAside: 1, CountsCompared: compared},
		},
		{
			name:  "wrong_count",
			lines: with(func(l *journaltest.Materials) { l.Raw[1].Count = 7 }),
			want:  materialsReplayCount{Cases: 1, SetAside: 1, CountsCompared: compared, WrongCount: 1},
		},
		{
			name:  "held_and_not_listed",
			lines: with(func(l *journaltest.Materials) { l.Raw = l.Raw[:2] }),
			want:  materialsReplayCount{Cases: 1, SetAside: 1, CountsCompared: compared, HeldAndNotListed: 1},
		},
		{
			name:  "listed_and_not_held",
			lines: with(func(l *journaltest.Materials) { l.Raw = append(l.Raw, m("zinc", 2)) }),
			want:  materialsReplayCount{Cases: 1, SetAside: 1, CountsCompared: compared + 1, ListedAndNotHeld: 1},
		},
		{
			// Each commander's first list: this one's, then another's, whose
			// materials were never held; then this one's again, a case.
			name: "first_list_is_set_aside",
			lines: append(append(append([]string{journaltest.Fileheader{At: at}.Line()},
				login(1, "", first)...), login(10, "F0000002", second())...), login(20, "", first)...),
			want: materialsReplayCount{Cases: 1, Matched: 1, SetAside: 2, CountsCompared: 7},
		},
		{
			// After a Powerplay line, a count the list holds above the one
			// held is a gain the game did not log: counted, and the list
			// still matches. A Powerplay, PowerplayJoin or PowerplayMerits
			// line does it as a rank line does.
			name:  "unlogged_gain_after_a_powerplay_line",
			lines: afterPowerplay(gained),
			want: materialsReplayCount{Cases: 1, Matched: 1, SetAside: 1, CountsCompared: compared + 1,
				UnloggedGainLists: 1, UnloggedGains: 2},
		},
		{
			name:  "unlogged_gain_after_a_merits_line",
			lines: afterPowerplay(gained, journaltest.PowerplayMerits{At: sec(20)}.Line()),
			want: materialsReplayCount{Cases: 1, Matched: 1, SetAside: 1, CountsCompared: compared + 1,
				UnloggedGainLists: 1, UnloggedGains: 2},
		},
		{
			// After a Powerplay line, a count below the one held and a
			// material held and not listed still disagree; a gain beside them
			// is still counted.
			name: "held_above_the_list_after_a_powerplay_line",
			lines: afterPowerplay(func(l *journaltest.Materials) {
				l.Raw[1].Count = 2          // arsenic, held at 6
				l.Encoded = l.Encoded[:2]   // scrambled emission data, held at 3
				l.Manufactured[0].Count = 9 // chemical processors, held at 5: a gain
			}),
			want: materialsReplayCount{Cases: 1, SetAside: 1, CountsCompared: compared,
				WrongCount: 1, HeldAndNotListed: 1, UnloggedGainLists: 1, UnloggedGains: 1},
		},
		{
			// With no Powerplay line, the same gains disagree.
			name:  "gain_with_no_powerplay_line",
			lines: with(gained),
			want:  materialsReplayCount{Cases: 1, SetAside: 1, CountsCompared: compared + 1, WrongCount: 1, ListedAndNotHeld: 1},
		},
		{
			// A Powerplay line before the earlier list belongs to the time
			// that list closes: it allows nothing in the list after it.
			name: "powerplay_line_before_the_earlier_list",
			lines: func() []string {
				l := second()
				gained(&l)
				lines := []string{journaltest.Fileheader{At: at}.Line()}
				lines = append(lines, login(1, "", first)...)
				lines = append(lines, journaltest.PowerplayRank{At: sec(5)}.Line(), journaltest.Powerplay{At: sec(6)}.Line())
				lines = append(lines, login(8, "", first)...)
				lines = append(lines, changes...)
				return append(lines, login(30, "", l)...)
			}(),
			want: materialsReplayCount{Cases: 2, Matched: 1, SetAside: 1, CountsCompared: 7 + compared + 1,
				WrongCount: 1, ListedAndNotHeld: 1},
		},
		{
			// A Powerplay line of another commander allows nothing for this
			// one: it comes after that commander's login, before this one's.
			name: "another_commanders_powerplay_line",
			lines: func() []string {
				l := second()
				gained(&l)
				lines := []string{journaltest.Fileheader{At: at}.Line()}
				lines = append(lines, login(1, "", first)...)
				lines = append(lines, changes...)
				lines = append(lines, login(20, "F0000002", first)...)
				lines = append(lines, journaltest.Powerplay{At: sec(21)}.Line(), journaltest.PowerplayRank{At: sec(22)}.Line())
				return append(lines, login(30, "", l)...)
			}(),
			want: materialsReplayCount{Cases: 1, SetAside: 2, CountsCompared: compared + 1, WrongCount: 1, ListedAndNotHeld: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := replayMaterialsFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("replayMaterialsFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	// A list before any login, or in a file of the Legacy galaxy, is no
	// case and is not set aside.
	t.Run("lists_not_applied_are_no_case", func(t *testing.T) {
		f := journaltest.New(t)
		legacy := append([]string{journaltest.Fileheader{At: at, GameVersion: "3.8.0.407"}.Line()}, login(1, "", first)...)
		f.Journal(journaltest.Name(at, 1), append(legacy, login(5, "", second())...)...)
		later := at.Add(time.Hour)
		f.Journal(journaltest.Name(later, 1), journaltest.Fileheader{At: later}.Line(), journaltest.Materials{At: later}.Line())
		got, err := replayMaterialsFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if got != (materialsReplayCount{}) {
			t.Errorf("replayMaterialsFolder = %+v, want nothing counted", got)
		}
	})

	t.Run("line", func(t *testing.T) {
		c := materialsReplayCount{Cases: 31, Matched: 31, SetAside: 1, CountsCompared: 4512, UnloggedGainLists: 2, UnloggedGains: 13}
		if got, want := c.String(), "replay materials: cases=31 matched=31 set_aside=1 counts_compared=4512 unlogged_gain_lists=2 unlogged_gains=13"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
