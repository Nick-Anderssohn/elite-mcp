package livecheck

import (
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
// set aside, for its reason, and not as a match.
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
}
