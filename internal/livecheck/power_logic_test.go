package livecheck

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLivePowerLogic checks the power comparison's judge on views built by
// hand: a pair that agrees passes, and a pair with each thing the judge
// looks at planted wrong fails; a pair with nothing to compare passes; and a
// pair that is not one reading is not judged. It also runs the comparison
// over journal folders built by hand, as TestLivePower runs it over the real
// one, with readers that never wait: one that passes, one whose power file
// lists modules with no figure, which are counted, one written while the
// player's ship was another, which is reported, and one whose power file is
// whole and refused, which fails.
func TestLivePowerLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	module := func(slot string, power float64, engineeredDraw ...float64) commander.Fitted {
		f := commander.Fitted{Slot: slot, PowerMW: commander.Some(power), Engineering: commander.FittedEngineering{
			Known: commander.KnownYes, EffectKnown: commander.KnownYes, ValuesKnown: commander.KnownYes,
		}}
		for _, d := range engineeredDraw {
			f.Engineering.Blueprint = commander.Some("Made_Up_Blueprint")
			f.Engineering.Values = append(f.Engineering.Values,
				commander.Modifier{Label: "Mass", Value: commander.Some(9.5)},
				commander.Modifier{Label: "powerdraw", Value: commander.Some(d)})
		}
		return f
	}
	view := func(modules ...commander.Fitted) commander.LoadoutView {
		return commander.LoadoutView{
			Meta:    commander.Meta{AsOf: at},
			Loadout: commander.Loadout{Known: commander.KnownYes, Modules: modules},
			Power:   commander.Power{Draw: commander.KnownYes, DrawMW: 1.5, DrawAsOf: at.Add(-time.Hour)},
		}
	}
	// Two modules engineered for power draw, within the tolerance, and one
	// with a figure and no engineered draw, which is not compared.
	agreeing := func() commander.LoadoutView {
		return view(module("PowerDistributor", 0.75, 0.752), module("Radar", 0.5, 0.5), module("LifeSupport", 0.25))
	}
	with := func(v commander.LoadoutView, change func(v *commander.LoadoutView)) commander.LoadoutView {
		change(&v)
		return v
	}

	cases := []struct {
		name    string
		alone   commander.LoadoutView
		deep    commander.LoadoutView
		want    powerCount
		failsOn string // a word of the failure wanted; "" when it passes
	}{
		{
			name: "agrees", alone: agreeing(), deep: agreeing(),
			want: powerCount{Used: true, Agreed: true, Compared: 4, Equal: 4},
		},
		{
			name:  "stale_flags_differ",
			alone: agreeing(),
			deep:  with(agreeing(), func(v *commander.LoadoutView) { v.Power.DrawIsStale = true }),
			// The stale view's draws are not compared.
			want:    powerCount{Used: true, StaleDiffers: true, Compared: 2, Equal: 2},
			failsOn: "draw_is_stale",
		},
		{
			name:  "one_draw_is_not_known",
			alone: agreeing(),
			deep: with(agreeing(), func(v *commander.LoadoutView) {
				v.Power = commander.Power{Draw: commander.PowerPlantNotListed}
				for i := range v.Loadout.Modules {
					v.Loadout.Modules[i].PowerMW = commander.Opt[float64]{}
				}
			}),
			want:    powerCount{Used: true, DrawDiffers: true, Compared: 2, Equal: 2},
			failsOn: "known",
		},
		{
			name:  "another_ship_on_one_side",
			alone: agreeing(),
			deep: with(agreeing(), func(v *commander.LoadoutView) {
				v.Power = commander.Power{Draw: commander.PowerFileOfAnotherShip}
				for i := range v.Loadout.Modules {
					v.Loadout.Modules[i].PowerMW = commander.Opt[float64]{}
				}
			}),
			want:    powerCount{Used: true, DrawDiffers: true, Compared: 2, Equal: 2},
			failsOn: "known",
		},
		{
			name: "another_ship_on_both_sides",
			alone: with(agreeing(), func(v *commander.LoadoutView) {
				v.Power = commander.Power{Draw: commander.PowerFileOfAnotherShip}
			}),
			deep: with(agreeing(), func(v *commander.LoadoutView) {
				v.Power = commander.Power{Draw: commander.PowerFileOfAnotherShip}
			}),
			want: powerCount{AnotherShip: true, Agreed: true},
		},
		{
			name:    "a_draw_differs",
			alone:   view(module("PowerDistributor", 0.75, 0.76), module("Radar", 0.5, 0.5)),
			deep:    view(module("PowerDistributor", 0.75, 0.76), module("Radar", 0.5, 0.5)),
			want:    powerCount{Used: true, Agreed: true, Compared: 4, Equal: 2},
			failsOn: "2 of 4 module draws differ",
		},
		{
			name: "nothing_to_compare",
			// No usable power file: the draw is not known in either view.
			alone: with(agreeing(), func(v *commander.LoadoutView) { v.Power = commander.Power{Draw: commander.NotWrittenYet} }),
			deep:  with(agreeing(), func(v *commander.LoadoutView) { v.Power = commander.Power{Draw: commander.NotWrittenYet} }),
			want:  powerCount{Agreed: true},
		},
		{
			name: "nothing_to_compare_when_stale",
			// A stale draw is shown as it is, and a figure that differs from
			// an engineered draw changed since is not compared.
			alone: with(view(module("PowerDistributor", 0.75, 2)), func(v *commander.LoadoutView) { v.Power.DrawIsStale = true }),
			deep:  with(view(module("PowerDistributor", 0.75, 2)), func(v *commander.LoadoutView) { v.Power.DrawIsStale = true }),
			want:  powerCount{Used: true, Stale: true, Agreed: true},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := judgePower(tc.alone, tc.deep)
			if got != tc.want {
				t.Errorf("judgePower = %+v, want %+v", got, tc.want)
			}
			got.Stable = true
			f := got.failures()
			switch {
			case tc.failsOn == "" && len(f) != 0:
				t.Errorf("failures = %q, want none", f)
			case tc.failsOn != "" && (len(f) != 1 || !strings.Contains(f[0], tc.failsOn)):
				t.Errorf("failures = %q, want one that says %q", f, tc.failsOn)
			}
		})
	}

	t.Run("not_the_same_reading", func(t *testing.T) {
		file := commander.SideFile[commander.ModulePower]{State: commander.SidePresent, At: at.Add(-time.Hour)}
		pair := powerPair{before: file, after: file, alone: agreeing(), deep: agreeing()}
		if !oneReading(pair) {
			t.Fatal("a pair that read the same line and the same file is not taken as one reading")
		}
		laterLine := pair
		laterLine.deep.AsOf = at.Add(time.Second)
		rewritten := pair
		rewritten.after.At = at.Add(time.Minute)
		written := pair
		written.before = commander.SideFile[commander.ModulePower]{State: commander.SideAbsent}
		notReady := pair
		notReady.after = commander.SideFile[commander.ModulePower]{State: commander.SideNotReady}
		for name, p := range map[string]powerPair{
			"later_line": laterLine, "file_rewritten": rewritten, "file_written": written, "file_not_ready": notReady,
		} {
			if oneReading(p) {
				t.Errorf("%s: taken as one reading", name)
			}
		}
		// A count of no stable pair passes, and says so.
		c := powerCount{Tries: powerTries}
		if f := c.failures(); len(f) != 0 {
			t.Errorf("failures with no stable pair = %q, want none", f)
		}
		if !strings.Contains(c.String(), "stable=0 tries=3") {
			t.Errorf("line = %q, want it to say no stable pair was read in 3 tries", c.String())
		}
	})

	t.Run("line_holds_counts_only", func(t *testing.T) {
		c := judgePower(agreeing(), agreeing())
		c.Stable, c.Tries, c.WalkedAlone, c.WalkedDeep, c.WithoutFigure = true, 1, 2, 5, 3
		want := "live power: stable=1 tries=1 used=1 stale=0 another_ship=0 agreed=1 compared=4 equal=4 walked_alone=2 walked_deep=5 unusable=0 without_figure=3"
		if c.String() != want {
			t.Errorf("line = %q, want %q", c.String(), want)
		}
		c = powerCount{Tries: powerTries, AnotherShip: true, Unusable: true}
		want = "live power: stable=0 tries=3 used=0 stale=0 another_ship=1 agreed=0 compared=0 equal=0 walked_alone=0 walked_deep=0 unusable=1 without_figure=0"
		if c.String() != want {
			t.Errorf("line = %q, want %q", c.String(), want)
		}
	})

	// The folders built by hand: two sessions aboard the default ship, the
	// power file written in the first, and lines after the second login.
	first := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	second := first.Add(24 * time.Hour)
	modules := []journaltest.Module{
		{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size2_class1", Engineering: &journaltest.Engineering{
			BlueprintName: "PowerDistributor_HighFrequency", Level: 1, Quality: 0.5,
			Modifiers: []journaltest.Modifier{{Label: "PowerDraw", Value: 0.5, OriginalValue: 0.4, LessIsGood: true}},
		}},
	}
	draws := []journaltest.ModuleDraw{
		{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Power: 0, Priority: 1},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size2_class1", Power: 0.5},
	}
	login := func(at time.Time) []string {
		return []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at}.Line(),
			journaltest.LoadGame{At: at}.Line(),
			journaltest.Location{At: at.Add(time.Second), Docked: true}.Line(),
			journaltest.Missions{At: at.Add(2 * time.Second)}.Line(),
			journaltest.Loadout{At: at.Add(3 * time.Second), Modules: modules}.Line(),
		}
	}
	folder := func(t *testing.T, file []journaltest.ModuleDraw, after ...string) string {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(first, 1), login(first)...)
		f.Journal(journaltest.Name(second, 1), append(login(second), after...)...)
		f.WriteSide(journaltest.ModulesInfoFile, journaltest.ModulesInfo{At: first.Add(time.Hour), Modules: file}.Content())
		return f.Dir()
	}
	now := func() time.Time { return second.Add(time.Hour) }
	run := func(t *testing.T, dir string, want powerCount, failsOn string) {
		t.Helper()
		c, err := livePowerFolder(t.Context(), noWaitOptions(dir), now)
		if err != nil {
			t.Fatal(err)
		}
		if c != want {
			t.Errorf("count = %+v, want %+v", c, want)
		}
		f := c.failures()
		switch {
		case failsOn == "" && len(f) != 0:
			t.Errorf("failures = %q, want none", f)
		case failsOn != "" && (len(f) != 1 || !strings.Contains(f[0], failsOn)):
			t.Errorf("failures = %q, want one that says %q", f, failsOn)
		}
	}

	t.Run("folder_built_by_hand", func(t *testing.T) {
		run(t, folder(t, draws),
			powerCount{Stable: true, Tries: 1, Used: true, Agreed: true, Compared: 2, Equal: 2, WalkedAlone: 2, WalkedDeep: 2}, "")
	})

	t.Run("modules_without_a_figure_are_counted", func(t *testing.T) {
		// Two reinforcement packages listed with no figure: the file is used,
		// and the draws given are still compared.
		file := append(slices.Clone(draws),
			journaltest.ModuleDraw{Slot: "Slot01_Size2", Item: "int_hullreinforcement_size2_class1", Omit: []string{"Power", "Priority"}},
			journaltest.ModuleDraw{Slot: "Slot02_Size2", Item: "int_modulereinforcement_size2_class1", Omit: []string{"Power", "Priority"}})
		run(t, folder(t, file),
			powerCount{Stable: true, Tries: 1, Used: true, Agreed: true, Compared: 2, Equal: 2, WalkedAlone: 2, WalkedDeep: 2, WithoutFigure: 2}, "")
	})

	t.Run("another_ship_is_reported", func(t *testing.T) {
		// The player changed to another ship after the file was written: the
		// draw is left out in both views, which agree, and nothing fails.
		dir := folder(t, draws,
			journaltest.ShipyardSwap{At: second.Add(5 * time.Minute)}.Line(),
			journaltest.Loadout{At: second.Add(6 * time.Minute), Ship: journaltest.DefaultOtherShip, ShipID: journaltest.DefaultOtherShipID, Modules: modules}.Line())
		run(t, dir, powerCount{Stable: true, Tries: 1, AnotherShip: true, Agreed: true, WalkedAlone: 2, WalkedDeep: 2}, "")
	})

	t.Run("an_unusable_file_fails", func(t *testing.T) {
		// The file is whole, and one of its modules has no slot, which the
		// reader requires: the check fails, though both views agree.
		file := append(slices.Clone(draws),
			journaltest.ModuleDraw{Slot: "Radar", Item: "int_sensors_size2_class1", Power: 0.4, Omit: []string{"Slot"}})
		run(t, folder(t, file), powerCount{Stable: true, Tries: 1, Agreed: true, WalkedAlone: 1, WalkedDeep: 2, Unusable: true}, "cannot use")

		// It fails with no stable pair too, and on a view's warning alone.
		if f := (powerCount{Tries: powerTries, Unusable: true}).failures(); len(f) != 1 {
			t.Errorf("failures with no stable pair and an unusable file = %q, want one", f)
		}
		file2 := commander.SideFile[commander.ModulePower]{State: commander.SidePresent, At: at.Add(-time.Hour)}
		warned := powerPair{before: file2, after: file2, alone: agreeing(), deep: agreeing()}
		if unusable(warned) {
			t.Fatal("a pair with a usable file and no warning is taken as unusable")
		}
		warned.deep.Warnings = []commander.Warning{{Kind: commander.WarnSideFileUnusable, File: commander.ModulePowerSideFile}}
		if !unusable(warned) {
			t.Error("a view that warns the power file is unusable is not taken as unusable")
		}
		other := powerPair{before: file2, after: file2, alone: agreeing(), deep: agreeing()}
		other.alone.Warnings = []commander.Warning{{Kind: commander.WarnSideFileUnusable, File: commander.CargoSideFile}}
		if unusable(other) {
			t.Error("a warning of another side file is taken as one of the power file")
		}
	})
}
