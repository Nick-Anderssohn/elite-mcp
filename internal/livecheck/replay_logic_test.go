package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestReplayLoadoutLogic checks the loadout replay on folders built by hand.
// Each folder is a login aboard a ship, the game's loadout line for it, an
// engineering roll on its drive, and a second loadout line. The second line
// agrees with the roll in the matching folder; in each other folder one
// thing it is compared on is planted wrong, and must be reported; and what
// the replay leaves out is shown to be left out, and nothing more.
func TestReplayLoadoutLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	values := func(optimalMass float64) []journaltest.Modifier {
		return []journaltest.Modifier{
			{Label: "Mass", Value: 26, OriginalValue: 20, LessIsGood: true},
			{Label: "FSDOptimalMass", Value: optimalMass, OriginalValue: 1050},
		}
	}
	// The drive's engineering after the roll, as the roll and the second
	// line give it; a test changes one thing of it in the second line.
	rolled := func() journaltest.Engineering {
		return journaltest.Engineering{
			BlueprintID: journaltest.FSDLongRangeGrade5, Level: 5, Quality: 0.2,
			ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager",
			Modifiers: values(1700.25),
		}
	}
	drive := func(e journaltest.Engineering) journaltest.Module {
		return journaltest.Module{Slot: journaltest.DefaultCraftSlot, Item: journaltest.DefaultCraftItem, Engineering: &e}
	}
	// modules returns a loadout's modules: a stock power plant, the drive,
	// a paint job, and any more given.
	modules := func(d journaltest.Module, more ...journaltest.Module) []journaltest.Module {
		return append([]journaltest.Module{
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
			d,
			{Slot: "PaintJob", Item: "paintjob_sidewinder_default"},
		}, more...)
	}
	start := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
		journaltest.Location{At: sec(1), Docked: true}.Line(),
		journaltest.Missions{At: sec(1)}.Line(),
	}
	first := journaltest.Loadout{At: sec(2), Modules: modules(drive(journaltest.Engineering{
		BlueprintID: journaltest.FSDLongRangeGrade4, Level: 4, Quality: 0.5,
		ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager",
		Modifiers: values(1500.5),
	}))}.Line()
	roll := journaltest.EngineerCraft{At: sec(3), Engineering: rolled()}.Line()
	// folder returns the lines of a folder: the start, the first loadout,
	// the roll, the lines given, and a second loadout of the modules given.
	folder := func(second []journaltest.Module, between ...string) []string {
		lines := append(append([]string{}, start...), first, roll)
		lines = append(lines, between...)
		return append(lines, journaltest.Loadout{At: sec(10), Modules: second}.Line())
	}
	with := func(change func(e *journaltest.Engineering)) []string {
		e := rolled()
		change(&e)
		return folder(modules(drive(e)))
	}

	cases := []struct {
		name  string
		lines []string
		want  replayCount
	}{
		{
			// A modified value off by less than one part in a million is
			// equal.
			name:  "matching",
			lines: with(func(e *journaltest.Engineering) { e.Modifiers = values(1700.2501) }),
			want:  replayCount{Cases: 1, Matched: 1, SetAside: 1, SlotsCompared: 2},
		},
		{
			name:  "wrong_code",
			lines: folder(append([]journaltest.Module{{Slot: "PowerPlant", Item: "int_powerplant_size3_class1"}}, modules(drive(rolled()))[1:]...)),
			want:  replayCount{Cases: 1, SetAside: 1, SlotsCompared: 2, WrongCode: 1},
		},
		{
			name:  "wrong_blueprint",
			lines: with(func(e *journaltest.Engineering) { e.BlueprintName = "FSD_FastBoot" }),
			want:  replayCount{Cases: 1, SetAside: 1, SlotsCompared: 2, WrongBlueprint: 1},
		},
		{
			name:  "wrong_grade",
			lines: with(func(e *journaltest.Engineering) { e.Level = 4 }),
			want:  replayCount{Cases: 1, SetAside: 1, SlotsCompared: 2, WrongGrade: 1},
		},
		{
			name:  "wrong_progress",
			lines: with(func(e *journaltest.Engineering) { e.Quality = 0.3 }),
			want:  replayCount{Cases: 1, SetAside: 1, SlotsCompared: 2, WrongProgress: 1},
		},
		{
			name: "wrong_effect",
			lines: with(func(e *journaltest.Engineering) {
				e.ExperimentalEffect, e.ExperimentalEffectLocalised = "special_fsd_lightweight", "Stripped Down"
			}),
			want: replayCount{Cases: 1, SetAside: 1, SlotsCompared: 2, WrongEffect: 1},
		},
		{
			name:  "wrong_modified_value",
			lines: with(func(e *journaltest.Engineering) { e.Modifiers = values(1700.5) }),
			want:  replayCount{Cases: 1, SetAside: 1, SlotsCompared: 2, WrongModifiedValue: 1},
		},
		{
			name: "slot_filled_in_one_only",
			lines: folder(modules(drive(rolled()),
				journaltest.Module{Slot: "Slot01_Size2", Item: "int_cargorack_size2_class1"})),
			want: replayCount{Cases: 1, SetAside: 1, SlotsCompared: 3, FilledInOneOnly: 1},
		},
		{
			// A module bought: its engineering is not known until the next
			// loadout line, which gives it engineered. Its code is still
			// compared, and the rest of the line too.
			name: "not_known_is_not_compared",
			lines: folder(modules(drive(rolled()), journaltest.Module{
				Slot: journaltest.DefaultModuleSlot, Item: journaltest.DefaultModuleItem,
				Engineering: &journaltest.Engineering{BlueprintName: "ShieldGenerator_Reinforced", Level: 3, Quality: 0.5},
			}), journaltest.ModuleBuy{At: sec(5)}.Line()),
			want: replayCount{Cases: 1, Matched: 1, SetAside: 1, SlotsCompared: 3},
		},
		{
			name: "cosmetic_slot_is_not_compared",
			lines: folder(append(modules(drive(rolled()))[:2],
				journaltest.Module{Slot: "PaintJob", Item: "paintjob_sidewinder_vibrant_red"},
				journaltest.Module{Slot: "Decal1", Item: "decal_explorer_elite"})),
			want: replayCount{Cases: 1, Matched: 1, SetAside: 1, SlotsCompared: 2},
		},
		{
			// Each ship's first loadout line: this ship's, then the first
			// of another ship switched to.
			name: "first_loadout_of_a_ship_is_set_aside",
			lines: append(append(append([]string{}, start...), first),
				journaltest.ShipyardSwap{At: sec(5)}.Line(),
				journaltest.Loadout{At: sec(6), Ship: journaltest.DefaultOtherShip, ShipID: journaltest.DefaultOtherShipID}.Line()),
			want: replayCount{SetAside: 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := replayLoadoutFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("replayLoadoutFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	// A loadout line before any login, or in a file of the Legacy galaxy,
	// is no case and is not set aside.
	t.Run("lines_not_applied_are_no_case", func(t *testing.T) {
		f := journaltest.New(t)
		legacy := append([]string{journaltest.Fileheader{At: at, GameVersion: "3.8.0.407"}.Line()}, start[1:]...)
		f.Journal(journaltest.Name(at, 1), append(legacy, first, journaltest.Loadout{At: sec(3)}.Line())...)
		f.Journal(journaltest.Name(at.Add(time.Hour), 1), journaltest.Fileheader{At: at.Add(time.Hour)}.Line(), journaltest.Loadout{At: at.Add(time.Hour)}.Line())
		got, err := replayLoadoutFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if got != (replayCount{}) {
			t.Errorf("replayLoadoutFolder = %+v, want nothing counted", got)
		}
	})
}
