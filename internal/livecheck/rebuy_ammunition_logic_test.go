package livecheck

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveRebuyAndAmmunitionLogic checks the check of the rebuy cost and the
// ammunition on folders built by hand and on made-up counts. The matching
// folder holds Loadout lines with a rebuy cost, a rebuy cost of 0 and none,
// and modules with ammunition, with ammunition of 0 and with none, and a
// passenger cabin whose AmmoInClip the reader gives as the line holds it; a
// value the reader does not give, and a line the reader drops, must fail; a
// folder with no Loadout line passes. Every value is made up.
func TestLiveRebuyAndAmmunitionLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	plant := journaltest.Module{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1}
	cannon := journaltest.Module{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", Priority: 3, AmmoInClip: 90, AmmoInHopper: 2100}
	empty := journaltest.Module{Slot: "MediumHardpoint1", Item: "hpt_multicannon_gimbal_medium", Priority: 3, AmmoInClip: 0, AmmoInHopper: 0}
	cabin := journaltest.Module{Slot: "Slot03_Size4", Item: "int_passengercabin_size4_class1", AmmoInClip: 8}

	// folder returns the folder's lines: a login, and the lines given.
	folder := func(lines ...string) []string {
		return append([]string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
			journaltest.Location{At: sec(1), Docked: true}.Line(),
			journaltest.Missions{At: sec(2)}.Line(),
		}, lines...)
	}
	// matchingLines are three Loadout lines: a rebuy cost with the cannon,
	// the cannon emptied and the cabin; a rebuy cost of 0; and no rebuy
	// cost, with no module that holds ammunition.
	matchingLines := []string{
		journaltest.Loadout{At: sec(3), Rebuy: 123450, Modules: []journaltest.Module{plant, cannon, empty, cabin}}.Line(),
		journaltest.Loadout{At: sec(4), Rebuy: 0, Modules: []journaltest.Module{plant, cannon}}.Line(),
		journaltest.Loadout{At: sec(5), Omit: []string{"Rebuy"}, Modules: []journaltest.Module{plant}}.Line(),
	}
	matching := rebuyAmmunitionCount{
		Lines: 3, Rebuy: 2, RawRebuy: 2, Clip: 4, RawClip: 4, Hopper: 3, RawHopper: 3,
	}

	check := func(t *testing.T, lines []string) rebuyAmmunitionCount {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), lines...)
		got, err := checkRebuyAmmunitionFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("matching", func(t *testing.T) {
		got := check(t, folder(matchingLines...))
		if got != matching {
			t.Errorf("checkRebuyAmmunitionFolder = %+v, want %+v", got, matching)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})

	t.Run("a_value_the_reader_does_not_give_fails", func(t *testing.T) {
		// Each figure, written as a value the reader does not give, is
		// counted raw and not given: the check fails on that figure alone.
		for _, tc := range []struct {
			name string
			line string
			want rebuyAmmunitionCount
		}{
			{
				name: "rebuy_as_text",
				line: journaltest.Loadout{At: sec(10), Rebuy: "made up", Modules: []journaltest.Module{plant}}.Line(),
				want: rebuyAmmunitionCount{Lines: 4, Rebuy: 2, RawRebuy: 3, Clip: 4, RawClip: 4, Hopper: 3, RawHopper: 3},
			},
			{
				name: "clip_with_a_fraction",
				line: journaltest.Loadout{At: sec(10), Omit: []string{"Rebuy"}, Modules: []journaltest.Module{plant,
					{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", AmmoInClip: 1.5, AmmoInHopper: 20}}}.Line(),
				want: rebuyAmmunitionCount{Lines: 4, Rebuy: 2, RawRebuy: 2, Clip: 4, RawClip: 5, Hopper: 4, RawHopper: 4},
			},
			{
				name: "hopper_below_zero",
				line: journaltest.Loadout{At: sec(10), Omit: []string{"Rebuy"}, Modules: []journaltest.Module{plant,
					{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", AmmoInClip: 10, AmmoInHopper: -1}}}.Line(),
				want: rebuyAmmunitionCount{Lines: 4, Rebuy: 2, RawRebuy: 2, Clip: 5, RawClip: 5, Hopper: 3, RawHopper: 4},
			},
			{
				name: "rebuy_null",
				line: journaltest.Loadout{At: sec(10), Rebuy: json.RawMessage("null"), Modules: []journaltest.Module{plant}}.Line(),
				want: rebuyAmmunitionCount{Lines: 4, Rebuy: 2, RawRebuy: 3, Clip: 4, RawClip: 4, Hopper: 3, RawHopper: 3},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := check(t, folder(append(append([]string{}, matchingLines...), tc.line)...))
				if got != tc.want {
					t.Errorf("checkRebuyAmmunitionFolder = %+v, want %+v", got, tc.want)
				}
				if f := got.failures(); len(f) != 1 {
					t.Errorf("failures = %q, want one", f)
				}
			})
		}
	})

	t.Run("a_line_the_reader_drops_fails", func(t *testing.T) {
		// A Loadout line with no ShipID, which the reader drops: its raw
		// keys are counted, and nothing of it is given.
		dropped := journaltest.Loadout{At: sec(10), Rebuy: 5000, Omit: []string{"ShipID"}, Modules: []journaltest.Module{plant, cannon}}.Line()
		got := check(t, folder(append(append([]string{}, matchingLines...), dropped)...))
		want := matching
		want.RawRebuy, want.RawClip, want.RawHopper = 3, 5, 4
		if got != want {
			t.Errorf("checkRebuyAmmunitionFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) != 3 {
			t.Errorf("failures = %q, want one for each figure", f)
		}
		// Each given figure below its raw one, as a decoder that reads
		// nothing of a key gives, fails; and none passes.
		for _, tc := range []struct {
			name  string
			count rebuyAmmunitionCount
		}{
			{"rebuy", rebuyAmmunitionCount{Lines: 1, RawRebuy: 1, Clip: 1, RawClip: 1, Hopper: 1, RawHopper: 1}},
			{"clip", rebuyAmmunitionCount{Lines: 1, Rebuy: 1, RawRebuy: 1, RawClip: 1, Hopper: 1, RawHopper: 1}},
			{"hopper", rebuyAmmunitionCount{Lines: 1, Rebuy: 1, RawRebuy: 1, Clip: 1, RawClip: 1, RawHopper: 1}},
			{"nothing_read", rebuyAmmunitionCount{RawRebuy: 1, RawClip: 1, RawHopper: 1}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if len(tc.count.failures()) == 0 {
					t.Errorf("failures of %+v = none, want a failure", tc.count)
				}
			})
		}
	})

	t.Run("no_loadout_line_passes", func(t *testing.T) {
		got := check(t, folder())
		if got != (rebuyAmmunitionCount{}) {
			t.Errorf("checkRebuyAmmunitionFolder = %+v, want nothing counted", got)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := rebuyAmmunitionCount{Lines: 7, Rebuy: 6, RawRebuy: 5, Clip: 4, RawClip: 3, Hopper: 2, RawHopper: 1}
		want := "live rebuy and ammunition: loadout_lines=7 rebuy_given=6 raw_rebuy=5 clip_given=4 raw_clip=3 hopper_given=2 raw_hopper=1"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
