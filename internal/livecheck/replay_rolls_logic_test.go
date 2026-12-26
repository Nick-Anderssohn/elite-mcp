package livecheck

import (
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestReplayRollsLogic checks the roll replay on folders built by hand. Each
// folder is a login whose engineer list holds Felicity Farseer at rank 5 and
// The Dweller known with no rank, aboard a ship whose loadout has a frame
// shift drive with FSD_LongRange at grade 4, and the rolls of a test. At
// rank 5 a roll of grade 4 rises by a quarter, of grade 5 by a fifth and of
// grade 1 by one whole. Rolls that follow the rule match; a planted wrong
// rise must be reported; and each roll the replay sets aside is counted as
// set aside, for its reason, and not as a match. The subtests of the rank rule
// are rankRisesLogic's, on folders of their own.
func TestReplayRollsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	const dwellerID = 300180
	engineers := []journaltest.EngineerEntry{
		{Engineer: journaltest.DefaultEngineer, EngineerID: journaltest.DefaultEngineerID, Progress: "Unlocked", Rank: 5, RankProgress: 0},
		{Engineer: "The Dweller", EngineerID: dwellerID, Progress: "Known"},
	}
	// folder returns a login aboard the ship, whose drive stands at grade 4
	// with the progress given, then the lines given.
	folder := func(progress float64, lines ...string) []string {
		start := []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at}.Line(),
			journaltest.LoadGame{At: at}.Line(),
			journaltest.EngineerProgress{At: at, Engineers: engineers}.Line(),
			journaltest.Location{At: sec(1), Docked: true}.Line(),
			journaltest.Loadout{At: sec(2), Modules: []journaltest.Module{
				{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
				{Slot: journaltest.DefaultCraftSlot, Item: journaltest.DefaultCraftItem, Engineering: &journaltest.Engineering{
					BlueprintID: journaltest.FSDLongRangeGrade4, Level: 4, Quality: progress,
				}},
			}}.Line(),
		}
		return append(start, lines...)
	}
	// driveRoll is a roll of FSD_LongRange on the drive, at a grade, that
	// leaves it at the progress given.
	driveRoll := func(n, grade int, progress float64) journaltest.EngineerCraft {
		id := uint64(journaltest.FSDLongRangeGrade4)
		if grade == 5 {
			id = journaltest.FSDLongRangeGrade5
		}
		return journaltest.EngineerCraft{At: sec(n),
			Engineering: journaltest.Engineering{BlueprintID: id, Level: grade, Quality: progress}}
	}

	cases := []struct {
		name  string
		lines []string
		want  rollsReplayCount
	}{
		{
			// From 0.5: to 0.748, within the tolerance of 0.75; from there to
			// 1, the step capped at full; a new grade, from nothing to a
			// fifth; and a new blueprint on the power plant, which had none,
			// from nothing to full in one roll of grade 1.
			name: "matching",
			lines: folder(0.5,
				driveRoll(3, 4, 0.748).Line(),
				driveRoll(4, 4, 1).Line(),
				driveRoll(5, 5, 0.2).Line(),
				journaltest.EngineerCraft{At: sec(6), Slot: "PowerPlant", Module: "int_powerplant_size2_class1",
					Engineering: journaltest.Engineering{BlueprintName: "PowerPlant_Boosted", Level: 1, Quality: 1}}.Line(),
			),
			want: rollsReplayCount{Cases: 4, Matched: 4},
		},
		{
			// From 0.5 a roll of grade 4 gives 0.75: 0.744 is just beyond
			// the tolerance, and 0.8 well beyond it.
			name:  "wrong_rise",
			lines: folder(0.5, driveRoll(3, 4, 0.744).Line()),
			want:  rollsReplayCount{Cases: 1, WrongRise: 1},
		},
		{
			name:  "wrong_rise_well_beyond",
			lines: folder(0.5, driveRoll(3, 4, 0.8).Line()),
			want:  rollsReplayCount{Cases: 1, WrongRise: 1},
		},
		{
			// Applying an effect leaves the progress as it was, which as a
			// roll of the grade would be a wrong rise; the roll after it
			// matches.
			name: "effect_roll_is_set_aside",
			lines: folder(0.5,
				func() string {
					r := driveRoll(3, 4, 0.5)
					r.ApplyExperimentalEffect = "special_fsd_heavy"
					r.Engineering.ExperimentalEffect, r.Engineering.ExperimentalEffectLocalised = "special_fsd_heavy", "Mass Manager"
					return r.Line()
				}(),
				driveRoll(4, 4, 0.75).Line(),
			),
			want: rollsReplayCount{Cases: 1, Matched: 1, SetAside: 1, EffectRoll: 1},
		},
		{
			// A roll of grade 4 on a drive whose grade 4 is full; then one of
			// grade 5, which matches.
			name:  "full_grade_is_set_aside",
			lines: folder(1, driveRoll(3, 4, 1).Line(), driveRoll(4, 5, 0.2).Line()),
			want:  rollsReplayCount{Cases: 1, Matched: 1, SetAside: 1, FullGrade: 1},
		},
		{
			// A module bought: its engineering is not known until the next
			// loadout line, so a roll on it is set aside, whatever it
			// gives. A roll on a slot the loadout does not hold, and on a
			// slot holding another module than the roll names, are too.
			name: "not_known_slot_is_set_aside",
			lines: folder(0.5,
				journaltest.ModuleBuy{At: sec(3)}.Line(),
				journaltest.EngineerCraft{At: sec(4), Slot: journaltest.DefaultModuleSlot, Module: journaltest.DefaultModuleItem,
					Engineering: journaltest.Engineering{BlueprintName: "ShieldGenerator_Reinforced", Level: 1, Quality: 0.5}}.Line(),
				journaltest.EngineerCraft{At: sec(5), Slot: "Slot05_Size2", Module: "int_shieldgenerator_size2_class1",
					Engineering: journaltest.Engineering{BlueprintName: "ShieldGenerator_Reinforced", Level: 1, Quality: 0.5}}.Line(),
				journaltest.EngineerCraft{At: sec(6), Slot: "PowerPlant", Module: "int_powerplant_size3_class1",
					Engineering: journaltest.Engineering{BlueprintName: "PowerPlant_Boosted", Level: 1, Quality: 0.5}}.Line(),
			),
			want: rollsReplayCount{SetAside: 3, NotKnownSlot: 3},
		},
		{
			// A roll with an engineer the list holds no rank with, whatever
			// it gives; and a roll that names no engineer.
			name: "rank_not_held_is_set_aside",
			lines: folder(0.5,
				func() string {
					r := driveRoll(3, 4, 0.6)
					r.Engineering.Engineer, r.Engineering.EngineerID = "The Dweller", dwellerID
					return r.Line()
				}(),
				func() string {
					r := driveRoll(4, 4, 0.6)
					r.Omit = []string{"Engineer", "EngineerID"}
					return r.Line()
				}(),
			),
			want: rollsReplayCount{SetAside: 2, RankNotHeld: 2},
		},
		{
			// Grade 5 is above rank 4: the rule does not offer it, and the
			// roll is reported, not set aside.
			name: "grade_above_the_rank_held",
			lines: append(folder(0.5),
				journaltest.EngineerUpdate{At: sec(3), Rank: 4}.Line(),
				driveRoll(4, 5, 0.2).Line()),
			want: rollsReplayCount{Cases: 1, GradeAboveRank: 1},
		},
		{
			name:  "no_progress",
			lines: folder(0.5, func() string { r := driveRoll(3, 4, 0.75); r.Omit = []string{"Quality"}; return r.Line() }()),
			want:  rollsReplayCount{Cases: 1, NoGradeOrProgress: 1},
		},
		{
			// A folder with no roll counts nothing: the live test then fails
			// for want of a case.
			name:  "no_roll",
			lines: folder(0.5),
			want:  rollsReplayCount{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := replayRollsFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("replayRollsFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	t.Run("lines", func(t *testing.T) {
		c := rollsReplayCount{Cases: 132, Matched: 132, SetAside: 15, EffectRoll: 15}
		if got, want := c.String(), "replay rolls: cases=132 matched=132 set_aside=15"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
		if got, want := c.setAside(), "replay rolls set aside: effect_roll=15 full_grade=0 not_known_slot=0 rank_not_held=0"; got != want {
			t.Errorf("setAside = %q, want %q", got, want)
		}
	})

	rankRisesLogic(t)
}

// rankRisesLogic checks the rank rule of the roll replay, in subtests of
// TestReplayRollsLogic, on folders built by hand. Each folder is a login
// docked at Felicity Farseer's base with a rank held with her, and the lines
// of a test. Every rank, time and progress is made up.
func rankRisesLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	const system, base = "Deciat", "Farseer Inc"

	list := func(n, rank int) string {
		return journaltest.EngineerProgress{At: sec(n), Engineers: []journaltest.EngineerEntry{
			{Engineer: journaltest.DefaultEngineer, EngineerID: journaltest.DefaultEngineerID, Progress: "Unlocked", Rank: rank, RankProgress: 10},
		}}.Line()
	}
	// loginOf is a commander's login, with a list that gives the rank, docked
	// at a station.
	loginOf := func(name, fid string, n, rank int, system, station string) []string {
		return []string{
			journaltest.Commander{At: sec(n), Name: name, FID: fid}.Line(),
			journaltest.LoadGame{At: sec(n), Commander: name, FID: fid}.Line(),
			list(n, rank),
			journaltest.Location{At: sec(n), StarSystem: system, Docked: true, StationName: station}.Line(),
		}
	}
	login := func(n, rank int) []string { return loginOf("", "", n, rank, system, base) }
	roll := func(n, grade int) string {
		return journaltest.EngineerCraft{At: sec(n), Engineering: journaltest.Engineering{Level: grade, Quality: 0.5}}.Line()
	}
	rise := func(n, rank int) string { return journaltest.EngineerUpdate{At: sec(n), Rank: rank}.Line() }
	effect := func(n, grade int) string {
		return journaltest.EngineerCraft{At: sec(n), ApplyExperimentalEffect: "special_fsd_heavy",
			Engineering: journaltest.Engineering{Level: grade, Quality: 0.5,
				ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager"}}.Line()
	}
	undock := func(n int) string { return journaltest.Undocked{At: sec(n), StationName: base}.Line() }
	join := func(parts ...[]string) []string { return slices.Concat(parts...) }

	const notTested = "no rank rose on roll 3 of the grade equal to it, so the rank rule was not tested"
	const oneLate = "ranks that had not risen after 3 rolls of the grade equal to them at the engineer's base: 1"
	cases := []struct {
		name    string
		version string // the game version of the folder's file; "" means the default
		lines   []string
		want    rankRisesCount
		failure string // "" when the live test would pass
	}{
		{
			// Two rises in a row, each on its third roll: a rise starts the
			// count again.
			name: "a_rise_on_the_third_roll",
			lines: join(login(0, 2), []string{
				roll(1, 2), roll(2, 2), roll(3, 2), rise(4, 3),
				roll(5, 3), roll(6, 3), roll(7, 3), rise(8, 4),
			}),
			want: rankRisesCount{Rises: 2, OnThird: 2, RollsAtBase: 6},
		},
		{
			// The fourth roll finds the rank late, the fifth does not count it
			// again, and the rise after it is of none of the three kinds.
			name: "a_fourth_roll_with_no_rise_is_late",
			lines: join(login(0, 2), []string{
				roll(1, 2), roll(2, 2), roll(3, 2), roll(4, 2), roll(5, 2), rise(6, 3),
			}),
			want:    rankRisesCount{Rises: 1, Late: 1, RollsAtBase: 5},
			failure: oneLate,
		},
		{
			// The next login's list finds it late, the list after that does not
			// count it again. A rise on the third roll beside it does not make
			// up for it.
			name: "a_login_list_with_no_rise_after_the_third_is_late",
			lines: join(login(0, 2), []string{
				roll(1, 2), roll(2, 2), roll(3, 2), rise(4, 3),
				roll(5, 3), roll(6, 3), roll(7, 3),
			}, login(8, 3), login(9, 3)),
			want:    rankRisesCount{Rises: 1, OnThird: 1, Late: 1, RollsAtBase: 6},
			failure: oneLate,
		},
		{
			// A list that gives the same rank does not start the count again;
			// here the rise itself is read from a list.
			name: "a_login_between_the_rolls_keeps_the_count",
			lines: join(login(0, 2), []string{roll(1, 2), roll(2, 2)},
				login(3, 2), []string{roll(4, 2)}, login(5, 3)),
			want: rankRisesCount{Rises: 1, OnThird: 1, RollsAtBase: 3},
		},
		{
			name: "a_sooner_rise_is_not_late",
			lines: join(login(0, 2), []string{
				roll(1, 2), rise(2, 3),
				roll(3, 3), roll(4, 3), rise(5, 4),
			}),
			want:    rankRisesCount{Rises: 2, Sooner: 2, RollsAtBase: 3},
			failure: notTested,
		},
		{
			// One rise from a single line, one from a list. The rank of the
			// first list is no rise.
			name:    "a_rise_with_no_roll",
			lines:   join(login(0, 2), []string{rise(1, 3)}, login(2, 4)),
			want:    rankRisesCount{Rises: 2, NoRoll: 2},
			failure: notTested,
		},
		{
			// Four rolls of the grade equal to the rank at another station of
			// the system, no rise, and a login's list with the same rank: not
			// late. Then one roll each in flight in the system, at a station of
			// the base's name in another system, and at the base with an
			// engineer who is in no table.
			name: "a_roll_elsewhere_is_set_aside",
			lines: join(loginOf("", "", 0, 2, system, "Another Station"), []string{
				roll(1, 2), roll(2, 2), roll(3, 2), roll(4, 2),
			}, login(5, 2), []string{
				undock(6), roll(7, 2),
			}, loginOf("", "", 8, 2, "Sol", base), []string{
				roll(9, 2),
			}, login(10, 2), []string{
				journaltest.EngineerCraft{At: sec(11), Engineering: journaltest.Engineering{Engineer: "Made Up", EngineerID: 1, Level: 2, Quality: 0.5}}.Line(),
			}, login(12, 2)),
			want:    rankRisesCount{Elsewhere: 7},
			failure: notTested,
		},
		{
			name: "a_base_in_other_capitals_is_the_base",
			lines: join(loginOf("", "", 0, 2, "DECIAT", "farseer INC"), []string{
				roll(1, 2), roll(2, 2), roll(3, 2), rise(4, 3),
			}),
			want: rankRisesCount{Rises: 1, OnThird: 1, RollsAtBase: 3},
		},
		{
			// Rolls of grades 1 and 2 at rank 3, and effects on a grade 3:
			// the lower grades are rolls at the base that raise nothing, and
			// an effect is no roll of a blueprint. The rise comes on the third
			// roll of grade 3.
			name: "lower_grades_and_effects_do_not_count",
			lines: join(login(0, 3), []string{
				roll(1, 1), roll(2, 2), roll(3, 2), roll(4, 2), roll(5, 2),
				roll(6, 3), effect(7, 3), effect(8, 3), roll(9, 3), effect(10, 3), roll(11, 3), rise(12, 4),
			}),
			want: rankRisesCount{Rises: 1, OnThird: 1, RollsAtBase: 8},
		},
		{
			// Rank 5 rises no further, so no roll at it is judged.
			name: "rank_5_is_never_late",
			lines: join(login(0, 5), []string{
				roll(1, 5), roll(2, 5), roll(3, 5), roll(4, 5),
			}, login(5, 5)),
			want:    rankRisesCount{RollsAtBase: 4},
			failure: notTested,
		},
		{
			// Two rolls by one commander and two by another, at one rank with
			// one engineer: neither has made three. The first then makes the
			// third.
			name: "commanders_count_apart",
			lines: join(login(0, 2), []string{roll(1, 2), roll(2, 2)},
				loginOf("Second Pilot", "F0000002", 3, 2, system, base), []string{roll(4, 2), roll(5, 2)},
				login(6, 2), []string{roll(7, 2), rise(8, 3)}),
			want: rankRisesCount{Rises: 1, OnThird: 1, RollsAtBase: 5},
		},
		{
			// The State applies no line of a Legacy file, so nothing is judged
			// there.
			name:    "a_legacy_file_is_set_aside",
			version: "3.8.0.407",
			lines: join(login(0, 2), []string{
				roll(1, 2), roll(2, 2), roll(3, 2), roll(4, 2), rise(5, 3),
			}),
			want:    rankRisesCount{Elsewhere: 4},
			failure: notTested,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			header := journaltest.Fileheader{At: at, GameVersion: tc.version}.Line()
			f.Journal(journaltest.Name(at, 1), append([]string{header}, tc.lines...)...)
			got, err := replayRankRisesFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("replayRankRisesFolder = %+v, want %+v", got, tc.want)
			}
			if failure := got.failure(); failure != tc.failure {
				t.Errorf("failure = %q, want %q", failure, tc.failure)
			}
		})
	}

	// A Legacy file read after a live one: the State still holds the live
	// file's place and rank, and neither says anything of the Legacy lines.
	t.Run("a_legacy_file_after_a_live_one", func(t *testing.T) {
		f := journaltest.New(t)
		live := join([]string{journaltest.Fileheader{At: at}.Line()}, login(0, 2), []string{roll(1, 2), roll(2, 2), roll(3, 2)})
		f.Journal(journaltest.Name(at, 1), live...)
		legacy := join([]string{journaltest.Fileheader{At: sec(60), GameVersion: "3.8.0.407"}.Line()}, login(60, 2), []string{roll(61, 2)})
		f.Journal(journaltest.Name(sec(60), 1), legacy...)
		got, err := replayRankRisesFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if want := (rankRisesCount{RollsAtBase: 3, Elsewhere: 1}); got != want {
			t.Errorf("replayRankRisesFolder = %+v, want %+v", got, want)
		}
	})

	t.Run("rank_rises_line", func(t *testing.T) {
		c := rankRisesCount{Rises: 21, OnThird: 11, Sooner: 5, NoRoll: 4, Late: 1, RollsAtBase: 60, Elsewhere: 7}
		if got, want := c.String(), "replay rank rises: rises=21 on_third=11 sooner=5 no_roll=4 late=1 rolls_at_base=60 elsewhere=7"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
