package commander

import (
	"slices"
	"testing"
)

// powerFile returns a ModulesInfo.json of the made-up loadout stamped at
// minutes: the slots and codes in the forms the game writes, with figures
// that add up exactly. The weapon draws 0.75.
func powerFile(minutes int) SideFile[ModulePower] {
	return SideFile[ModulePower]{State: SidePresent, At: at(minutes), Value: ModulePower{Modules: []ModuleDraw{
		{Slot: "PowerPlant", Item: "int_powerplant_size5_class5", Power: 0},
		{Slot: "FrameShiftDrive", Item: "Int_Hyperdrive_Size5_Class5", Power: 0.5},
		{Slot: "Slot01_Size4", Item: "$int_shieldgenerator_size4_class5_name;", Power: 1.25, Priority: Some(1)},
		{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium", Power: 0.75},
	}}}
}

// withPower asks Loadout of a Tracker over one file of events, with a
// ModulesInfo.json.
func withPowerFile(t *testing.T, f SideFile[ModulePower], events ...Event) LoadoutView {
	t.Helper()
	src := source(file(0, events...))
	src.modulePower = f
	v := loadout(t, track(src))
	if src.modulePowerCalls != 1 || src.routeCalls != 0 || src.statusCalls != 0 {
		t.Errorf("side files read: power %d, route %d, status %d; want ModulesInfo.json once", src.modulePowerCalls, src.routeCalls, src.statusCalls)
	}
	return v
}

func TestPowerDraw(t *testing.T) {
	stale := Warning{Kind: WarnPowerDrawStale}
	t.Run("fresh", func(t *testing.T) {
		v := withPowerFile(t, powerFile(5), aboard()...)
		p := v.Power
		if p.Draw != KnownYes || p.DrawMW != 2.5 || p.DrawRetractedMW != 1.75 || !p.DrawAsOf.Equal(at(5)) || p.DrawIsStale {
			t.Errorf("power %+v, want 2.5 drawn, 1.75 retracted, as of minute 5, fresh", p)
		}
		if slices.Contains(v.Warnings, stale) {
			t.Errorf("warnings %+v of a fresh draw", v.Warnings)
		}
		if f := slotIn(t, v.Loadout, "FrameShiftDrive"); f.PowerMW != Some(0.5) {
			t.Errorf("drive draws %+v, want 0.5 from the file", f.PowerMW)
		}
		if f := slotIn(t, v.Loadout, "PaintJob"); f.PowerMW.Given {
			t.Errorf("a slot the file does not list draws %+v", f.PowerMW)
		}
	})
	t.Run("stale_after_a_roll", func(t *testing.T) {
		v := withPowerFile(t, powerFile(5), aboard(roll(10, Engineering{Quality: Some(0.9)}))...)
		if !v.Power.DrawIsStale || v.Power.DrawMW != 2.5 || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want the file's draw, stale", v.Power, v.Warnings)
		}
		for name, e := range map[string]Event{
			"buy":        ModuleBought{Stamp: st(10), Slot: "Slot02_Size2", BuyItem: "int_cargorack_size2_class1"},
			"sell":       ModuleSold{Stamp: st(10), Slot: "MediumHardpoint1"},
			"swap":       ModulesSwapped{Stamp: st(10), FromSlot: "Slot01_Size4", ToSlot: "Slot02_Size4"},
			"store":      ModuleStored{Stamp: st(10), Slot: "Slot01_Size4", StoredItem: "int_shieldgenerator_size4_class5"},
			"mass_store": ModulesStored{Stamp: st(10), Items: []MassStoredModule{{Slot: "Slot01_Size4", Name: "x"}}},
			"retrieve":   ModuleRetrieved{Stamp: st(10), Slot: "Slot02_Size2", RetrievedItem: "int_cargorack_size2_class1"},
		} {
			if v := withPowerFile(t, powerFile(5), aboard(e)...); !v.Power.DrawIsStale {
				t.Errorf("%s after the file: draw not stale", name)
			}
			if v := withPowerFile(t, powerFile(15), aboard(e)...); v.Power.DrawIsStale {
				t.Errorf("%s before the file: draw stale", name)
			}
		}
	})
	t.Run("stale_after_a_ship_switch", func(t *testing.T) {
		v := withPowerFile(t, powerFile(5), aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2})...)
		if !v.Power.DrawIsStale || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v after a switch, want stale", v.Power)
		}
		// A login aboard another ship is a switch too.
		v = withPowerFile(t, powerFile(5), aboard(login(10, pilot, pilotFID),
			GameLoaded{Stamp: st(10), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Eagle"), ShipID: Some(ShipID(2))})...)
		if !v.Power.DrawIsStale {
			t.Errorf("power %+v after a login aboard another ship, want stale", v.Power)
		}
	})
	t.Run("same_ship_and_fit_older_than_the_journals_held", func(t *testing.T) {
		// The only file held is a login at minute 10, as after a fresh
		// start: the file of minute 5 lists only modules the ship holds,
		// each in its slot, so nothing shows a change and it is fresh.
		v := withPowerFile(t, powerFile(5), aboardFrom(10)...)
		if v.Power.DrawIsStale || v.Power.Draw != KnownYes || v.Power.DrawMW != 2.5 || slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want the file's draw, fresh", v.Power, v.Warnings)
		}
		// A module line after the first ship still makes it stale.
		v = withPowerFile(t, powerFile(5), aboardFrom(10, roll(12, Engineering{Quality: Some(0.9)}))...)
		if !v.Power.DrawIsStale {
			t.Errorf("power %+v after a roll, want stale", v.Power)
		}
	})
	t.Run("other_ship_or_fit_older_than_the_journals_held", func(t *testing.T) {
		// Each file of minute 5 is judged against a login at minute 10
		// aboard ship 1 with the made-up modules.
		other := func(change func(*ModulePower)) SideFile[ModulePower] {
			f := powerFile(5)
			f.Value.Modules = slices.Clone(f.Value.Modules)
			change(&f.Value)
			return f
		}
		for name, f := range map[string]SideFile[ModulePower]{
			"another_module_in_a_slot": other(func(m *ModulePower) { m.Modules[2].Item = "int_shieldgenerator_size4_class3_fast" }),
			"a_slot_the_ship_leaves_empty": other(func(m *ModulePower) {
				m.Modules = append(m.Modules, ModuleDraw{Slot: "Slot02_Size2", Item: "int_cargorack_size2_class1"})
			}),
			"no_module": other(func(m *ModulePower) { m.Modules = nil }),
		} {
			if v := withPowerFile(t, f, aboardFrom(10)...); !v.Power.DrawIsStale || !slices.Contains(v.Warnings, stale) {
				t.Errorf("%s: power %+v, warnings %+v; want stale", name, v.Power, v.Warnings)
			}
		}
		// Logged in aboard ship 2, whose loadout is not held to compare.
		v := withPowerFile(t, powerFile(5), login(10, pilot, pilotFID),
			GameLoaded{Stamp: st(10), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Eagle"), ShipID: Some(ShipID(2))})
		if !v.Power.DrawIsStale || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want stale under a login aboard ship 2", v.Power, v.Warnings)
		}
	})
	t.Run("change_the_older_file_cannot_show_is_not_seen", func(t *testing.T) {
		// A known limit, which the tool's description states. A file of
		// minute 5 under a login at minute 10 is judged by the modules it
		// lists. This one does not list the weapon the ship holds, as when
		// the weapon was fitted in an empty slot before the journals held:
		// every module it lists is held, so it is not called stale, though
		// its sum leaves the weapon out.
		f := powerFile(5)
		f.Value.Modules = slices.Clone(f.Value.Modules[:3])
		v := withPowerFile(t, f, aboardFrom(10)...)
		if v.Power.DrawIsStale || slices.Contains(v.Warnings, stale) || v.Power.DrawMW != 1.75 {
			t.Errorf("power %+v, warnings %+v; want the file's draw of 1.75, not stale", v.Power, v.Warnings)
		}
		// Nor is engineering compared: the file is judged the same whether
		// the drive the ship holds is engineered, as in the made-up
		// loadout, or plain.
		plainDrive := fitted()
		plainDrive[1] = plain("FrameShiftDrive", "int_hyperdrive_size5_class5")
		for name, events := range map[string][]Event{
			"engineered_drive": aboardFrom(10),
			"plain_drive":      aboardFrom(10, seen(12, 1, plainDrive...)),
		} {
			if v := withPowerFile(t, powerFile(5), events...); v.Power.DrawIsStale || slices.Contains(v.Warnings, stale) {
				t.Errorf("%s: power %+v, warnings %+v; want not stale", name, v.Power, v.Warnings)
			}
		}
	})
	t.Run("not_stale_after_a_loadout_line", func(t *testing.T) {
		v := withPowerFile(t, powerFile(5), aboard(seen(10, 1, fitted()...))...)
		if v.Power.DrawIsStale || slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v after a loadout line alone, want fresh", v.Power)
		}
		// Nor does a login aboard the same ship.
		v = withPowerFile(t, powerFile(5), aboard(login(10, pilot, pilotFID), loadedShip(10, pilot, pilotFID, 1000), seen(11, 1, fitted()...))...)
		if v.Power.DrawIsStale {
			t.Errorf("power %+v after a login aboard the same ship, want fresh", v.Power)
		}
	})
	t.Run("module_changed_in_a_listed_slot", func(t *testing.T) {
		// The file still names the shield generator bought over.
		bought := ModuleBought{Stamp: st(10), Slot: "Slot01_Size4", BuyItem: "int_shieldgenerator_size4_class3_fast"}
		v := withPowerFile(t, powerFile(5), aboard(bought)...)
		if f := slotIn(t, v.Loadout, "Slot01_Size4"); f.PowerMW.Given {
			t.Errorf("the module bought draws %+v, the figure of the module it replaced", f.PowerMW)
		}
		if f := slotIn(t, v.Loadout, "FrameShiftDrive"); f.PowerMW != Some(0.5) {
			t.Errorf("drive draws %+v, want 0.5 from the file", f.PowerMW)
		}
		// After a swap of two slots the file lists, neither module takes
		// the figure of the other's slot.
		f := powerFile(5)
		f.Value.Modules = append(f.Value.Modules, ModuleDraw{Slot: "Slot02_Size4", Item: "int_cargorack_size4_class1", Power: 0})
		rack := plain("Slot02_Size4", "int_cargorack_size4_class1")
		swap := ModulesSwapped{Stamp: st(10), FromSlot: "Slot01_Size4", ToSlot: "Slot02_Size4"}
		v = withPowerFile(t, f, aboard(seen(2, 1, append(fitted(), rack)...), swap)...)
		for _, slot := range []string{"Slot01_Size4", "Slot02_Size4"} {
			if m := slotIn(t, v.Loadout, slot); m.PowerMW.Given {
				t.Errorf("%s holds %s after the swap and draws %+v, the figure of the module the file lists there", slot, m.Code, m.PowerMW)
			}
		}
		if f := slotIn(t, v.Loadout, "FrameShiftDrive"); f.PowerMW != Some(0.5) {
			t.Errorf("drive draws %+v after the swap, want 0.5 from the file", f.PowerMW)
		}
	})
	t.Run("file_absent", func(t *testing.T) {
		v := withPowerFile(t, SideFile[ModulePower]{}, aboard()...)
		if v.Power.Draw != NotWrittenYet || v.Power.DrawMW != 0 || v.Power.Capacity != KnownYes || len(v.Warnings) != 0 {
			t.Errorf("power %+v, warnings %+v; want no draw, the capacity, no warning", v.Power, v.Warnings)
		}
		if f := slotIn(t, v.Loadout, "FrameShiftDrive"); f.PowerMW.Given {
			t.Errorf("drive draws %+v with no file", f.PowerMW)
		}
	})
	t.Run("file_not_ready", func(t *testing.T) {
		v := withPowerFile(t, SideFile[ModulePower]{State: SideNotReady}, aboard()...)
		if v.Power.Draw != NotWrittenYet || !slices.Contains(v.Warnings, Warning{Kind: WarnSideFileNotReady, File: ModulePowerSideFile}) {
			t.Errorf("power %+v, warnings %+v; want the file not ready", v.Power, v.Warnings)
		}
	})
	t.Run("file_of_another_commander", func(t *testing.T) {
		discarded := Warning{Kind: WarnSideFileOfAnotherCommander, File: ModulePowerSideFile}
		// Written while another commander played.
		events := append(session(0, other, otherFID, "Achenar", 9000), aboardFrom(20)...)
		v := withPowerFile(t, powerFile(5), events...)
		if v.Power.Draw != NotWrittenYet || !slices.Contains(v.Warnings, discarded) {
			t.Errorf("power %+v, warnings %+v; want the other commander's file discarded", v.Power, v.Warnings)
		}
		// Written by this commander, before another one played.
		events = append(aboard(), login(20, other, otherFID), login(30, pilot, pilotFID), loadedShip(30, pilot, pilotFID, 1))
		v = withPowerFile(t, powerFile(5), events...)
		if v.Power.Draw != NotWrittenYet || !slices.Contains(v.Warnings, discarded) {
			t.Errorf("power %+v, warnings %+v; want a file another commander played after discarded", v.Power, v.Warnings)
		}
		// Written after this commander's login.
		v = withPowerFile(t, powerFile(35), events...)
		if v.Power.Draw != KnownYes {
			t.Errorf("power %+v of this commander's own file", v.Power)
		}
	})
	t.Run("no_commander", func(t *testing.T) {
		if j := NewState().judgePower(powerFile(5)); j.power.Draw != NotWrittenYet || j.bySlot != nil {
			t.Errorf("a file with no commander: %+v", j)
		}
	})
}

func TestPowerCapacity(t *testing.T) {
	plant := func(m FittedModule) Power {
		t.Helper()
		return withPowerFile(t, powerFile(5), aboard(seen(2, 1, m, fsd(5, 1, "", "")))...).Power
	}
	t.Run("engineered_plant", func(t *testing.T) {
		m := plain("PowerPlant", "int_powerplant_size5_class5")
		m.Engineering = Some(Engineering{BlueprintName: Some("PowerPlant_Boosted"), Level: Some(5), Quality: Some(1.0),
			Modifiers: Some([]Modifier{
				{Label: "Integrity", Value: Some(80.0), OriginalValue: Some(96.0)},
				{Label: "PowerCapacity", Value: Some(24.5), OriginalValue: Some(20.4)},
			})})
		if p := plant(m); p.Capacity != KnownYes || p.CapacityMW != 24.5 || p.CapacitySource != CapacityFromEngineering {
			t.Errorf("power %+v, want 24.5 from the engineering", p)
		}
		// Engineered with no PowerCapacity among its values: the stock figure.
		m.Engineering.Value.Modifiers = Some([]Modifier{{Label: "Integrity", Value: Some(120.0)}})
		if p := plant(m); p.CapacityMW != 20.4 || p.CapacitySource != CapacityFromTable {
			t.Errorf("power %+v, want the table's 20.4", p)
		}
	})
	t.Run("stock_plant", func(t *testing.T) {
		p := plant(plain("PowerPlant", "int_powerplant_size5_class5"))
		if p.Capacity != KnownYes || p.CapacityMW != 20.4 || p.CapacitySource != CapacityFromTable {
			t.Errorf("power %+v, want the table's 20.4", p)
		}
		if p := plant(plain("PowerPlant", "Int_PowerPlant_Size2_Class1_free")); p.CapacityMW != 6.4 {
			t.Errorf("power %+v of the free plant, want 6.4", p)
		}
	})
	t.Run("unknown_plant", func(t *testing.T) {
		if p := plant(plain("PowerPlant", "int_powerplant_size9_class9")); p.Capacity != NotInTable || p.CapacityMW != 0 || p.CapacitySource != 0 {
			t.Errorf("power %+v, want not in a table", p)
		}
	})
	t.Run("not_known_since_a_change", func(t *testing.T) {
		for name, e := range map[string]Event{
			"bought":    ModuleBought{Stamp: st(10), Slot: "PowerPlant", BuyItem: "int_powerplant_size5_class5"},
			"retrieved": ModuleRetrieved{Stamp: st(10), Slot: "PowerPlant", RetrievedItem: "int_powerplant_size5_class5", Engineering: StoredEngineering{Blueprint: Some("PowerPlant_Boosted"), Level: Some(1)}},
			"stored":    ModuleStored{Stamp: st(10), Slot: "PowerPlant", StoredItem: "int_powerplant_size5_class5"},
		} {
			if p := withPowerFile(t, powerFile(5), aboard(e)...).Power; p.Capacity != NotKnownSinceAChange {
				t.Errorf("%s plant: capacity %v, want not known since a change", name, p.Capacity)
			}
		}
		// A stock plant retrieved is known to have no engineering.
		e := ModuleRetrieved{Stamp: st(10), Slot: "PowerPlant", RetrievedItem: "int_powerplant_size5_class5"}
		if p := withPowerFile(t, powerFile(5), aboard(e)...).Power; p.CapacityMW != 20.4 {
			t.Errorf("a stock plant retrieved: %+v, want the table's 20.4", p)
		}
	})
	t.Run("no_plant_or_no_loadout", func(t *testing.T) {
		if p := withPowerFile(t, powerFile(5), aboard(seen(2, 1, fsd(5, 1, "", "")))...).Power; p.Capacity != NotInJournals {
			t.Errorf("a loadout with no plant: capacity %v", p.Capacity)
		}
		v := withPowerFile(t, powerFile(5), aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2})...)
		if v.Power.Capacity != NotWrittenYet || v.Power.Draw != KnownYes {
			t.Errorf("no loadout: capacity %v, draw %v; want not written yet and the file's draw", v.Power.Capacity, v.Power.Draw)
		}
	})
	t.Run("source_names", func(t *testing.T) {
		if CapacityFromEngineering.String() != "engineering" || CapacityFromTable.String() != "table" || CapacitySource(0).String() != "unknown capacity source" {
			t.Error("a capacity source has the wrong name")
		}
	})
}
