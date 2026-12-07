package livecheck

import (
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
// over a journal folder built by hand, as TestLivePower runs it over the
// real one.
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
		c.Stable, c.Tries, c.WalkedAlone, c.WalkedDeep = true, 1, 2, 5
		want := "live power: stable=1 tries=1 used=1 stale=0 agreed=1 compared=4 equal=4 walked_alone=2 walked_deep=5"
		if c.String() != want {
			t.Errorf("line = %q, want %q", c.String(), want)
		}
	})

	t.Run("folder_built_by_hand", func(t *testing.T) {
		first := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
		second := first.Add(24 * time.Hour)
		modules := []journaltest.Module{
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
			{Slot: "PowerDistributor", Item: "int_powerdistributor_size2_class1", Engineering: &journaltest.Engineering{
				BlueprintName: "PowerDistributor_HighFrequency", Level: 1, Quality: 0.5,
				Modifiers: []journaltest.Modifier{{Label: "PowerDraw", Value: 0.5, OriginalValue: 0.4, LessIsGood: true}},
			}},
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
		f := journaltest.New(t)
		f.Journal(journaltest.Name(first, 1), login(first)...)
		f.Journal(journaltest.Name(second, 1), login(second)...)
		f.WriteSide(journaltest.ModulesInfoFile, journaltest.ModulesInfo{At: first.Add(time.Hour), Modules: []journaltest.ModuleDraw{
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Power: 0, Priority: 1},
			{Slot: "PowerDistributor", Item: "int_powerdistributor_size2_class1", Power: 0.5},
		}}.Content())

		c, err := livePowerFolder(t.Context(), f.Dir(), func() time.Time { return second.Add(time.Hour) })
		if err != nil {
			t.Fatal(err)
		}
		want := powerCount{Stable: true, Tries: 1, Used: true, Agreed: true, Compared: 2, Equal: 2, WalkedAlone: 2, WalkedDeep: 2}
		if c != want {
			t.Errorf("count = %+v, want %+v", c, want)
		}
		if f := c.failures(); len(f) != 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})
}
