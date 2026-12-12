package journal

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLoadoutRebuyAndAmmunition checks how a Loadout line's rebuy cost and
// each module's ammunition are read: given when the key holds a whole number
// not below 0, a 0 among them, and not given otherwise; and that no value of
// the three keys drops the line or changes anything else it decodes.
func TestLoadoutRebuyAndAmmunition(t *testing.T) {
	// multiCannon is a module with ammunition, written with what is given.
	multiCannon := func(clip, hopper any) journaltest.Module {
		return journaltest.Module{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", Priority: 1, AmmoInClip: clip, AmmoInHopper: hopper}
	}
	// laser is a module with no ammunition.
	laser := journaltest.Module{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium", Priority: 1}
	// seenOf decodes a Loadout line with a rebuy cost and the two modules.
	seenOf := func(t *testing.T, rebuy any, cannon journaltest.Module, omit ...string) commander.ShipSeen {
		t.Helper()
		return decodeOne(t, journaltest.Loadout{Rebuy: rebuy, Modules: []journaltest.Module{laser, cannon}, Omit: omit}.Line()).(commander.ShipSeen)
	}
	// cannonOf returns the multi-cannon of a decoded line.
	cannonOf := func(t *testing.T, seen commander.ShipSeen) commander.FittedModule {
		t.Helper()
		if !seen.Modules.Given || len(seen.Modules.Value) != 2 || seen.Modules.Value[1].Slot != "MediumHardpoint2" {
			t.Fatalf("modules %+v, want the laser and the multi-cannon", seen.Modules)
		}
		return seen.Modules.Value[1]
	}

	t.Run("given", func(t *testing.T) {
		seen := seenOf(t, 1234500, multiCannon(90, 2100))
		if seen.Rebuy != commander.Some[int64](1234500) {
			t.Errorf("rebuy %+v, want 1234500", seen.Rebuy)
		}
		if c := cannonOf(t, seen); c.AmmoInClip != commander.Some(90) || c.AmmoInHopper != commander.Some(2100) {
			t.Errorf("multi-cannon %+v, want 90 in the clip and 2100 in the hopper", c)
		}
		if l := seen.Modules.Value[0]; l.AmmoInClip.Given || l.AmmoInHopper.Given {
			t.Errorf("a module with no ammunition keys gave some: %+v", l)
		}
	})
	t.Run("zero_is_given", func(t *testing.T) {
		seen := seenOf(t, 0, multiCannon(0, 0))
		if seen.Rebuy != commander.Some[int64](0) {
			t.Errorf("rebuy %+v, want 0, given", seen.Rebuy)
		}
		if c := cannonOf(t, seen); c.AmmoInClip != commander.Some(0) || c.AmmoInHopper != commander.Some(0) {
			t.Errorf("multi-cannon %+v, want 0 in each, given", c)
		}
	})
	t.Run("keys_left_out", func(t *testing.T) {
		seen := seenOf(t, nil, multiCannon(nil, nil), "Rebuy")
		if seen.Rebuy.Given {
			t.Errorf("a line with no Rebuy gave %+v", seen.Rebuy)
		}
		if c := cannonOf(t, seen); c.AmmoInClip.Given || c.AmmoInHopper.Given {
			t.Errorf("a module with no ammunition keys gave some: %+v", c)
		}
	})
	t.Run("null", func(t *testing.T) {
		null := json.RawMessage("null")
		seen := seenOf(t, null, multiCannon(null, null))
		if seen.Rebuy.Given {
			t.Errorf("a null Rebuy gave %+v", seen.Rebuy)
		}
		if c := cannonOf(t, seen); c.AmmoInClip.Given || c.AmmoInHopper.Given {
			t.Errorf("null ammunition gave some: %+v", c)
		}
	})
	t.Run("one_ammunition_key_alone", func(t *testing.T) {
		if c := cannonOf(t, seenOf(t, 1, multiCannon(90, nil))); c.AmmoInClip != commander.Some(90) || c.AmmoInHopper.Given {
			t.Errorf("a clip alone gave %+v", c)
		}
		if c := cannonOf(t, seenOf(t, 1, multiCannon(nil, 2100))); c.AmmoInClip.Given || c.AmmoInHopper != commander.Some(2100) {
			t.Errorf("a hopper alone gave %+v", c)
		}
	})
	t.Run("a_value_of_another_kind_keeps_the_line", func(t *testing.T) {
		values := map[string]any{
			"text":           "lots",
			"fraction":       2.5,
			"whole_fraction": json.Number("90.0"),
			"exponent":       json.Number("1e3"),
			"below_zero":     -1,
			"too_large":      json.Number("9223372036854775808"),
			"object":         map[string]any{"Count": 1},
			"list":           []int{1},
			"boolean":        true,
		}
		for name, v := range values {
			t.Run(name, func(t *testing.T) {
				// Each key with the value, beside the other two given,
				// decodes to the line with that key left out.
				if got, want := seenOf(t, v, multiCannon(90, 2100)), seenOf(t, nil, multiCannon(90, 2100), "Rebuy"); !reflect.DeepEqual(got, want) {
					t.Errorf("Rebuy %v:\n got %+v\nwant %+v", v, got, want)
				}
				if got, want := seenOf(t, 1, multiCannon(v, 2100)), seenOf(t, 1, multiCannon(nil, 2100)); !reflect.DeepEqual(got, want) {
					t.Errorf("AmmoInClip %v:\n got %+v\nwant %+v", v, got, want)
				}
				if got, want := seenOf(t, 1, multiCannon(90, v)), seenOf(t, 1, multiCannon(90, nil)); !reflect.DeepEqual(got, want) {
					t.Errorf("AmmoInHopper %v:\n got %+v\nwant %+v", v, got, want)
				}
			})
		}
	})
}
