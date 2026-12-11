package commander

import (
	"reflect"
	"slices"
	"testing"
)

// powerFile returns a ModulesInfo.json of the made-up loadout stamped at
// minutes: the slots and codes in the forms the game writes, with figures
// that add up exactly. The weapon draws 0.75.
func powerFile(minutes int) SideFile[ModulePower] {
	return SideFile[ModulePower]{State: SidePresent, At: at(minutes), Value: ModulePower{Modules: []ModuleDraw{
		{Slot: "PowerPlant", Item: "int_powerplant_size5_class5", Power: Some(0.0)},
		{Slot: "FrameShiftDrive", Item: "Int_Hyperdrive_Size5_Class5", Power: Some(0.5)},
		{Slot: "Slot01_Size4", Item: "$int_shieldgenerator_size4_class5_name;", Power: Some(1.25), Priority: Some(1)},
		{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium", Power: Some(0.75)},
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

// withPowerFiles asks Loadout of a Tracker over files, oldest first, with a
// ModulesInfo.json, and returns the view and the source.
func withPowerFiles(t *testing.T, f SideFile[ModulePower], files ...*fakeFile) (LoadoutView, *fakeSource) {
	t.Helper()
	src := source(files...)
	src.modulePower = f
	v := loadout(t, track(src))
	if src.modulePowerCalls != 1 {
		t.Errorf("ModulesInfo.json read %d times, want once", src.modulePowerCalls)
	}
	return v, src
}

// srvThenShip returns a login in the SRV at a minute, with its lists, then
// the loadout line of a ship at a later minute, with the made-up modules, as
// when the player boards the ship again.
func srvThenShip(loggedIn, boarded int, id ShipID) []Event {
	return []Event{
		login(loggedIn, pilot, pilotFID),
		loadedIn(loggedIn, pilot, pilotFID, "TestBuggy", 1000),
		locatedIn(loggedIn+1, "Sol"),
		LoginListsArrived{Stamp: st(loggedIn + 1)},
		seen(boarded, id, fitted()...),
	}
}

// gamePowerFile is powerFile with the four slots the game's file lists and
// no loadout line does, each drawing nothing.
func gamePowerFile(minutes int) SideFile[ModulePower] {
	f := powerFile(minutes)
	f.Value.Modules = append(slices.Clone(f.Value.Modules),
		ModuleDraw{Slot: "CodexScanner", Item: "Int_CodexScanner", Power: Some(0.0)},
		ModuleDraw{Slot: "ColonisationSuite", Item: "Int_ColonisationSuite", Power: Some(0.0)},
		ModuleDraw{Slot: "DataLinkScanner", Item: "Int_DataLinkScanner", Power: Some(0.0)},
		ModuleDraw{Slot: "DiscoveryScanner", Item: "Int_StellarBodyDiscoveryScanner_Standard", Power: Some(0.0)})
	return f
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
		for slot, want := range map[string]float64{"PowerPlant": 0, "Slot01_Size4": 1.25, "MediumHardpoint1": 0.75} {
			if f := slotIn(t, v.Loadout, slot); f.PowerMW != Some(want) {
				t.Errorf("%s draws %+v, want the file's figure of %v", slot, f.PowerMW, want)
			}
		}
	})
	t.Run("a_module_with_no_figure", func(t *testing.T) {
		// The file lists the shield generator with no figure, as the
		// game's lists reinforcement packages: the file is used, the draw
		// is the sum of the figures given, and that module has none.
		f := powerFile(5)
		f.Value.Modules = slices.Clone(f.Value.Modules)
		f.Value.Modules[2].Power = Opt[float64]{}
		v := withPowerFile(t, f, aboard()...)
		p := v.Power
		if p.Draw != KnownYes || p.DrawMW != 1.25 || p.DrawRetractedMW != 0.5 || !p.DrawAsOf.Equal(at(5)) || p.DrawIsStale {
			t.Errorf("power %+v, want 1.25 drawn, 0.5 retracted, as of minute 5, fresh", p)
		}
		if len(v.Warnings) != 0 {
			t.Errorf("warnings %+v, want none of a file used", v.Warnings)
		}
		if m := slotIn(t, v.Loadout, "Slot01_Size4"); m.PowerMW.Given {
			t.Errorf("the module with no figure draws %+v", m.PowerMW)
		}
		if m := slotIn(t, v.Loadout, "FrameShiftDrive"); m.PowerMW != Some(0.5) {
			t.Errorf("drive draws %+v, want 0.5 from the file", m.PowerMW)
		}
		if m := slotIn(t, v.Loadout, "MediumHardpoint1"); m.PowerMW != Some(0.75) {
			t.Errorf("weapon draws %+v, want 0.75 from the file", m.PowerMW)
		}

		// A file whose every module lacks a figure is still used: the
		// sums are 0, and no module takes a figure.
		none := powerFile(5)
		none.Value.Modules = slices.Clone(none.Value.Modules)
		for i := range none.Value.Modules {
			none.Value.Modules[i].Power = Opt[float64]{}
		}
		v = withPowerFile(t, none, aboard()...)
		if p := v.Power; p.Draw != KnownYes || p.DrawMW != 0 || p.DrawRetractedMW != 0 || !p.DrawAsOf.Equal(at(5)) || p.DrawIsStale {
			t.Errorf("power %+v of a file with no figure, want used, with sums of 0", p)
		}
		for _, m := range v.Loadout.Modules {
			if m.PowerMW.Given {
				t.Errorf("%s draws %+v from a file with no figure", m.Slot, m.PowerMW)
			}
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
	t.Run("written_in_an_older_file_and_nothing_changed_since", func(t *testing.T) {
		// The file of minute 5 is older than the newest journal file, a
		// login aboard the same ship the next day: the walk reaches back to
		// the file that shows the ship at minute 5, and nothing changed since.
		v, src := withPowerFiles(t, powerFile(5), file(0, aboard()...), file(1, aboardFrom(1440)...))
		if v.Power.Draw != KnownYes || v.Power.DrawIsStale || v.Power.DrawMW != 2.5 || slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want the file's draw of 2.5, not stale", v.Power, v.Warnings)
		}
		if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 2", src.olderCalls, v.Counts.FilesWalked)
		}
	})
	t.Run("roll_in_an_older_file_after_it", func(t *testing.T) {
		v, _ := withPowerFiles(t, powerFile(5),
			file(0, aboard(roll(10, Engineering{Quality: Some(0.9)}))...), file(1, aboardFrom(1440)...))
		if !v.Power.DrawIsStale || v.Power.Draw != KnownYes || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want the file's draw, stale", v.Power, v.Warnings)
		}
	})
	t.Run("switch_of_ship_in_an_older_file_after_it", func(t *testing.T) {
		// Ship 2 at minute 10 and back to ship 1 at minute 20: the newest
		// file's login aboard ship 1 is no switch, the older file's are.
		v, _ := withPowerFiles(t, powerFile(5),
			file(0, aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2},
				ShipSwitched{Stamp: st(20), TypeCode: "SideWinder", ShipID: 1})...),
			file(1, aboardFrom(1440)...))
		if !v.Power.DrawIsStale || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want stale", v.Power, v.Warnings)
		}
	})
	t.Run("slots_only_the_file_lists_change_nothing", func(t *testing.T) {
		// The game's file lists slots no loadout line lists, and leaves out
		// slots the loadout lists, such as the paint job.
		f := gamePowerFile(5)
		for name, files := range map[string][]*fakeFile{
			"newest": {file(0, aboard()...)},
			"older":  {file(0, aboard()...), file(1, aboardFrom(1440)...)},
		} {
			v, _ := withPowerFiles(t, f, files...)
			if v.Power.Draw != KnownYes || v.Power.DrawIsStale || v.Power.DrawMW != 2.5 || slices.Contains(v.Warnings, stale) {
				t.Errorf("%s: power %+v, warnings %+v; want the file's draw of 2.5, not stale", name, v.Power, v.Warnings)
			}
		}
	})
	t.Run("older_than_every_journal_file", func(t *testing.T) {
		v, src := withPowerFiles(t, powerFile(5), file(1, aboardFrom(1440)...))
		if !v.Power.DrawIsStale || v.Power.Draw != KnownYes || v.Power.DrawMW != 2.5 || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want the file's draw, stale", v.Power, v.Warnings)
		}
		if src.olderCalls != 1 {
			t.Errorf("%d Older calls, want 1: the source has no older file", src.olderCalls)
		}
	})
	t.Run("older_than_the_look_back", func(t *testing.T) {
		const days = 181
		v, src := withPowerFiles(t, powerFile(-days*1440+5),
			file(-days, aboardFrom(-days*1440)...), file(0, aboardFrom(10)...))
		if !v.Power.DrawIsStale || v.Power.Draw != KnownYes || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want the file's draw, stale", v.Power, v.Warnings)
		}
		if src.olderCalls != 1 || v.Counts.FilesWalked != 1 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 1: the file past the cap is not used", src.olderCalls, v.Counts.FilesWalked)
		}
	})
	t.Run("first_ship_line_after_it_and_no_older_file", func(t *testing.T) {
		// A login in the SRV at minute 0, the file at minute 5, then the
		// ship's loadout line at minute 10: the journals do not show the ship
		// at minute 5, and there is no older file to read.
		v, _ := withPowerFiles(t, powerFile(5), file(0, srvThenShip(0, 10, 1)...))
		if !v.Power.DrawIsStale || v.Power.Draw != KnownYes || !slices.Contains(v.Warnings, stale) {
			t.Errorf("power %+v, warnings %+v; want the file's draw, stale", v.Power, v.Warnings)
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
		f.Value.Modules = append(f.Value.Modules, ModuleDraw{Slot: "Slot02_Size4", Item: "int_cargorack_size4_class1", Power: Some(0.0)})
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
		// The file was written aboard the ship left: the draw is not known
		// either.
		v := withPowerFile(t, powerFile(5), aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2})...)
		if v.Power.Capacity != NotWrittenYet || v.Power.Draw != PowerFileOfAnotherShip {
			t.Errorf("no loadout: capacity %v, draw %v; want not written yet and %v", v.Power.Capacity, v.Power.Draw, PowerFileOfAnotherShip)
		}
	})
	t.Run("source_names", func(t *testing.T) {
		if CapacityFromEngineering.String() != "engineering" || CapacityFromTable.String() != "table" || CapacitySource(0).String() != "unknown capacity source" {
			t.Error("a capacity source has the wrong name")
		}
	})
}

func TestPowerOfAnotherVessel(t *testing.T) {
	stale := Warning{Kind: WarnPowerDrawStale}
	// changed returns the file of minute 5 with its modules changed.
	changed := func(change func(m *ModulePower)) SideFile[ModulePower] {
		f := powerFile(5)
		f.Value.Modules = slices.Clone(f.Value.Modules)
		change(&f.Value)
		return f
	}
	noPlant := changed(func(m *ModulePower) { m.Modules = m.Modules[1:] })
	otherPlant := changed(func(m *ModulePower) { m.Modules[0].Item = "int_powerplant_size2_class1" })
	// notUsed checks that a file was not used: the draw is not known for the
	// reason of a file of another vessel, and no module takes a figure.
	notUsed := func(t *testing.T, v LoadoutView) {
		t.Helper()
		p := v.Power
		if p.Draw != PowerPlantNotListed || p.DrawMW != 0 || p.DrawRetractedMW != 0 || !p.DrawAsOf.IsZero() || p.DrawIsStale {
			t.Errorf("power %+v, want no draw, for the reason %v", p, PowerPlantNotListed)
		}
		if slices.Contains(v.Warnings, stale) {
			t.Errorf("warnings %+v of a file not used", v.Warnings)
		}
		for _, m := range v.Loadout.Modules {
			if m.PowerMW.Given {
				t.Errorf("%s draws %+v from a file not used", m.Slot, m.PowerMW)
			}
		}
	}
	t.Run("the_ships_own_file_is_used", func(t *testing.T) {
		// The power plant's slot and code are compared in normal form.
		written := changed(func(m *ModulePower) {
			m.Modules[0] = ModuleDraw{Slot: "powerplant", Item: "$Int_PowerPlant_Size5_Class5_name;", Power: Some(0.0)}
		})
		for name, f := range map[string]SideFile[ModulePower]{"as_the_loadout": powerFile(5), "other_capitals": written} {
			v := withPowerFile(t, f, aboard()...)
			if v.Power.Draw != KnownYes || v.Power.DrawMW != 2.5 || v.Power.DrawIsStale {
				t.Errorf("%s: power %+v, want the file's draw of 2.5, not stale", name, v.Power)
			}
			if m := slotIn(t, v.Loadout, "FrameShiftDrive"); m.PowerMW != Some(0.5) {
				t.Errorf("%s: drive draws %+v, want 0.5 from the file", name, m.PowerMW)
			}
		}
	})
	t.Run("no_power_plant_slot", func(t *testing.T) {
		v := withPowerFile(t, noPlant, aboard()...)
		notUsed(t, v)
		if v.Power.Capacity != KnownYes || v.Power.CapacityMW != 20.4 {
			t.Errorf("power %+v, want the capacity of the plant held all the same", v.Power)
		}
	})
	t.Run("another_power_plant", func(t *testing.T) {
		notUsed(t, withPowerFile(t, otherPlant, aboard()...))
	})
	t.Run("no_loadout_held", func(t *testing.T) {
		// Logged in aboard ship 1, whose loadout line is in no file.
		v := withPowerFile(t, powerFile(5), login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000),
			locatedIn(1, "Sol"), LoginListsArrived{Stamp: st(1)})
		if v.Loadout.Known == KnownYes {
			t.Fatalf("loadout %v, want none held", v.Loadout.Known)
		}
		notUsed(t, v)
	})
	t.Run("no_power_plant_held", func(t *testing.T) {
		notUsed(t, withPowerFile(t, powerFile(5), aboard(seen(2, 1, fsd(5, 1, "", "")))...))
	})
	t.Run("a_stale_file_is_shown_whatever_its_plant", func(t *testing.T) {
		boughtPlant := ModuleBought{Stamp: st(10), Slot: "PowerPlant", BuyItem: "int_powerplant_size2_class1"}
		// Each file sums to 2.5: the power plant draws nothing.
		for name, c := range map[string]struct {
			f     SideFile[ModulePower]
			files []*fakeFile
		}{
			"no_plant_and_a_roll_since":           {noPlant, []*fakeFile{file(0, aboard(roll(10, Engineering{Quality: Some(0.9)}))...)}},
			"another_plant_and_a_roll_since":      {otherPlant, []*fakeFile{file(0, aboard(roll(10, Engineering{Quality: Some(0.9)}))...)}},
			"the_plant_held_was_bought_since":     {powerFile(5), []*fakeFile{file(0, aboard(boughtPlant)...)}},
			"no_plant_older_than_every_journal":   {noPlant, []*fakeFile{file(1, aboardFrom(1440)...)}},
			"another_plant_before_the_first_ship": {otherPlant, []*fakeFile{file(0, srvThenShip(0, 10, 1)...)}},
		} {
			v, _ := withPowerFiles(t, c.f, c.files...)
			if v.Power.Draw != KnownYes || !v.Power.DrawIsStale || v.Power.DrawMW != 2.5 || !slices.Contains(v.Warnings, stale) {
				t.Errorf("%s: power %+v, warnings %+v; want the file's draw of 2.5, stale", name, v.Power, v.Warnings)
			}
		}
	})
}

// aboardAnother returns the events of a login aboard ship 2, an Eagle, whose
// loadout line a minute later lists the made-up modules.
func aboardAnother(minutes int) []Event {
	return []Event{
		login(minutes, pilot, pilotFID),
		GameLoaded{Stamp: st(minutes), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Eagle"), ShipID: Some(ShipID(2)), Credits: 1000},
		locatedIn(minutes+1, "Sol"),
		LoginListsArrived{Stamp: st(minutes + 1)},
		ShipSeen{Stamp: st(minutes + 1), TypeCode: "eagle", ShipID: 2, Modules: Some(fitted())},
	}
}

func TestPowerOfAnotherShip(t *testing.T) {
	stale := Warning{Kind: WarnPowerDrawStale}
	// another checks that a file was not used for the reason of a file of
	// another ship: no figure, not stale, no module takes a figure, and no
	// warning.
	another := func(t *testing.T, v LoadoutView) {
		t.Helper()
		p := v.Power
		if p.Draw != PowerFileOfAnotherShip || p.DrawMW != 0 || p.DrawRetractedMW != 0 || !p.DrawAsOf.IsZero() || p.DrawIsStale {
			t.Errorf("power %+v, want no draw, for the reason %v", p, PowerFileOfAnotherShip)
		}
		if len(v.Warnings) != 0 {
			t.Errorf("warnings %+v of a file of another ship, want none", v.Warnings)
		}
		for _, m := range v.Loadout.Modules {
			if m.PowerMW.Given {
				t.Errorf("%s draws %+v from a file of another ship", m.Slot, m.PowerMW)
			}
		}
	}
	// used checks that a file was used, with its draw of 2.5, stale or not.
	used := func(t *testing.T, v LoadoutView, wantStale bool) {
		t.Helper()
		p := v.Power
		if p.Draw != KnownYes || p.DrawMW != 2.5 || p.DrawIsStale != wantStale || slices.Contains(v.Warnings, stale) != wantStale {
			t.Errorf("power %+v, warnings %+v; want the file's draw of 2.5, stale %v", p, v.Warnings, wantStale)
		}
	}
	t.Run("switched_after_the_file", func(t *testing.T) {
		another(t, withPowerFile(t, powerFile(5), aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2})...))
		// Ship 2 is of the same type, and its loadout lists the very modules
		// the file lists, power plant and all: the file is still not used,
		// and no module takes a figure from it.
		v := withPowerFile(t, powerFile(5), aboard(ShipSwitched{Stamp: st(10), TypeCode: "SideWinder", ShipID: 2}, seen(11, 2, fitted()...))...)
		if v.Loadout.Known != KnownYes {
			t.Fatalf("loadout %v, want ship 2's held", v.Loadout.Known)
		}
		another(t, v)
		if v.Power.Capacity != KnownYes || v.Power.CapacityMW != 20.4 {
			t.Errorf("power %+v, want the capacity of ship 2's plant all the same", v.Power)
		}
		// A loadout line of another ship is a change of ship too.
		another(t, withPowerFile(t, powerFile(5), aboard(seen(10, 2, fitted()...))...))
	})
	t.Run("logged_in_aboard_another_ship", func(t *testing.T) {
		v := withPowerFile(t, powerFile(5), aboard(login(10, pilot, pilotFID),
			GameLoaded{Stamp: st(10), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Eagle"), ShipID: Some(ShipID(2))},
			LoginListsArrived{Stamp: st(11)})...)
		another(t, v)
		another(t, withPowerFile(t, powerFile(5), aboard(aboardAnother(10)...)...))
	})
	t.Run("away_and_back_is_stale", func(t *testing.T) {
		// Ship 2 at minute 10 and back to ship 1 at minute 20: the file was
		// written aboard the ship flown now, and is used, stale.
		back := []Event{ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2}, ShipSwitched{Stamp: st(20), TypeCode: "SideWinder", ShipID: 1}}
		used(t, withPowerFile(t, powerFile(5), aboard(back...)...), true)
		// A file written aboard ship 2 is another ship's.
		another(t, withPowerFile(t, powerFile(15), aboard(back...)...))
		// A file written after the return is fresh.
		used(t, withPowerFile(t, powerFile(25), aboard(back...)...), false)
	})
	t.Run("switch_in_a_later_journal_file", func(t *testing.T) {
		// The file of minute 5 is of the first day, aboard ship 1; the newest
		// journal file is a login aboard ship 2 the next day. The walk reaches
		// back to the first day, which shows ship 1 at the file's time.
		v, src := withPowerFiles(t, powerFile(5), file(0, aboard()...), file(1, aboardAnother(1440)...))
		another(t, v)
		if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 2", src.olderCalls, v.Counts.FilesWalked)
		}
		// Back aboard ship 1 on the third day, the file is stale and used.
		v, _ = withPowerFiles(t, powerFile(5), file(0, aboard()...), file(1, aboardAnother(1440)...), file(2, aboardFrom(2880)...))
		used(t, v, true)
	})
	t.Run("written_in_the_srv_of_the_ship_left", func(t *testing.T) {
		// Logged in again in the SRV of ship 1 at minute 3, the file written
		// there at minute 5 lists no ship's power plant, and ship 2 is
		// boarded at minute 10: the ship at the file's time is ship 1, and
		// the file is another ship's, not one of another vessel.
		srv := ModulePower{Modules: []ModuleDraw{
			{Slot: "MainEngines", Item: "testbuggy_engine", Power: Some(0.25)},
			{Slot: "Turret", Item: "testbuggy_turret", Power: Some(0.5)},
		}}
		f := SideFile[ModulePower]{State: SidePresent, At: at(5), Value: srv}
		events := aboard(login(3, pilot, pilotFID), loadedIn(3, pilot, pilotFID, "TestBuggy", 1000),
			LoginListsArrived{Stamp: st(4)}, seen(10, 2, fitted()...))
		another(t, withPowerFile(t, f, events...))
		// So is a file of the ship itself, written before the SRV login.
		another(t, withPowerFile(t, powerFile(2), events...))
	})
	t.Run("in_the_second_of_the_switch", func(t *testing.T) {
		// A file stamped with the time of the switch to ship 2 is taken as
		// written aboard ship 2, and is not stale by the switch.
		events := aboard(ShipSwitched{Stamp: st(10), TypeCode: "SideWinder", ShipID: 2}, seen(11, 2, fitted()...))
		used(t, withPowerFile(t, powerFile(10), events...), false)
		// A minute before, it was ship 1's.
		another(t, withPowerFile(t, powerFile(9), events...))
	})
	t.Run("ship_at_the_files_time_not_known", func(t *testing.T) {
		// Logged in in the SRV at minute 0, the file at minute 5, ship 1's
		// loadout line at minute 10 and a switch to ship 2 at minute 20: the
		// journals do not show the player's ship at the file's time, and there
		// is no older file. The file is used, stale.
		v, _ := withPowerFiles(t, powerFile(5), file(0, append(srvThenShip(0, 10, 1), seen(20, 2, fitted()...))...))
		used(t, v, true)
		// Older than every journal file, before a switch: the same.
		v, src := withPowerFiles(t, powerFile(5), file(1, aboardFrom(1440, seen(1500, 2, fitted()...))...))
		used(t, v, true)
		if src.olderCalls != 1 {
			t.Errorf("%d Older calls, want 1: the source has no older file", src.olderCalls)
		}
	})
	t.Run("same_answer_whatever_was_asked_before", func(t *testing.T) {
		// Two days aboard ship 1, then a day aboard ship 2. A file of either
		// day of ship 1 is another ship's, and one of ship 2's day is used.
		for minutes, want := range map[int]Known{5: PowerFileOfAnotherShip, 1500: PowerFileOfAnotherShip, 2885: KnownYes} {
			ask := func(before func(*Tracker)) LoadoutView {
				src := source(file(0, aboard()...), file(1, aboardFrom(1440)...), file(2, aboardAnother(2880)...))
				src.modulePower = gamePowerFile(minutes)
				tr := track(src)
				before(tr)
				return loadout(t, tr)
			}
			alone := ask(func(*Tracker) {})
			if alone.Power.Draw != want || alone.Power.DrawIsStale {
				t.Errorf("file of minute %d: power %+v, want the draw %v, not stale", minutes, alone.Power, want)
			}
			for name, before := range map[string]func(*Tracker){
				"after_the_vouchers": func(tr *Tracker) {
					if _, err := tr.Vouchers(t.Context()); err != nil {
						t.Fatal(err)
					}
				},
				"after_the_place":    func(tr *Tracker) { place(t, tr) },
				"after_stored_ships": func(tr *Tracker) { storedShipsFrom(t, tr) },
				"asked_twice":        func(tr *Tracker) { loadout(t, tr) },
			} {
				got := ask(before)
				if !reflect.DeepEqual(got.Power, alone.Power) || !reflect.DeepEqual(got.Loadout, alone.Loadout) {
					t.Errorf("file of minute %d, %s: power %+v, want %+v as when asked alone", minutes, name, got.Power, alone.Power)
				}
			}
		}
	})
}

func TestPowerWalk(t *testing.T) {
	// threeDays are three logins aboard ship 1, a day apart.
	threeDays := func() []*fakeFile {
		return []*fakeFile{file(0, aboard()...), file(1, aboardFrom(1440)...), file(2, aboardFrom(2880)...)}
	}
	t.Run("reaches_back_to_the_ship_and_no_further", func(t *testing.T) {
		// The file of minute 1500 is inside the second day's file, whose
		// login at minute 1440 shows the ship before it.
		v, src := withPowerFiles(t, powerFile(1500), threeDays()...)
		if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 2", src.olderCalls, v.Counts.FilesWalked)
		}
		if v.Power.Draw != KnownYes || v.Power.DrawIsStale {
			t.Errorf("power %+v, want the file's draw, not stale", v.Power)
		}
		// A file of the first day takes the walk to it.
		if v, src := withPowerFiles(t, powerFile(5), threeDays()...); src.olderCalls != 2 || v.Counts.FilesWalked != 3 || v.Power.DrawIsStale {
			t.Errorf("a file of the first day: %d Older calls, %d files walked, power %+v; want 2, 3, not stale", src.olderCalls, v.Counts.FilesWalked, v.Power)
		}
	})
	t.Run("first_ship_line_after_the_file_walks_on", func(t *testing.T) {
		// The newest file is a login in the SRV at minute 1440, the file at
		// minute 1445, and a ship's loadout line at minute 1450: the walk
		// goes on to the file before, which shows the ship.
		v, src := withPowerFiles(t, powerFile(1445), file(0, aboard()...), file(1, srvThenShip(1440, 1450, 1)...))
		if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 2", src.olderCalls, v.Counts.FilesWalked)
		}
		if v.Power.Draw != KnownYes || v.Power.DrawIsStale {
			t.Errorf("boarding the same ship: power %+v, want the file's draw, not stale", v.Power)
		}
		// Boarding another ship is a switch after the file, which was
		// written in the SRV of ship 1: it is not used.
		v, _ = withPowerFiles(t, powerFile(1445), file(0, aboard()...), file(1, srvThenShip(1440, 1450, 2)...))
		if v.Power.Draw != PowerFileOfAnotherShip || v.Power.DrawIsStale {
			t.Errorf("boarding another ship: power %+v, want no draw, for the reason %v", v.Power, PowerFileOfAnotherShip)
		}
	})
	t.Run("no_walk_for_a_file_of_the_newest_journal", func(t *testing.T) {
		v, src := withPowerFiles(t, powerFile(1445), file(0, aboard()...), file(1, aboardFrom(1440)...))
		if src.olderCalls != 0 || v.Counts.FilesWalked != 1 || v.Power.Draw != KnownYes || v.Power.DrawIsStale {
			t.Errorf("%d Older calls, %d files walked, power %+v; want 0, 1, the file's draw, not stale", src.olderCalls, v.Counts.FilesWalked, v.Power)
		}
	})
	t.Run("no_walk_without_a_usable_file", func(t *testing.T) {
		for name, f := range map[string]SideFile[ModulePower]{
			"absent":    {},
			"not_ready": {State: SideNotReady},
			"unusable":  {State: SideUnusable},
		} {
			v, src := withPowerFiles(t, f, file(0, aboard()...), file(1, aboardFrom(1440)...))
			if src.olderCalls != 0 || v.Counts.FilesWalked != 1 || v.Power.Draw != NotWrittenYet {
				t.Errorf("%s: %d Older calls, %d files walked, draw %v; want 0, 1, not written yet", name, src.olderCalls, v.Counts.FilesWalked, v.Power.Draw)
			}
		}
		// A file present of the first day walks to it.
		if _, src := withPowerFiles(t, powerFile(5), file(0, aboard()...), file(1, aboardFrom(1440)...)); src.olderCalls != 1 {
			t.Errorf("a file of the first day: %d Older calls, want 1", src.olderCalls)
		}
	})
	t.Run("stops_once_the_file_is_another_commanders", func(t *testing.T) {
		// Another commander played the second day, after the file of the
		// first: the walk stops at the second day, and the file is discarded.
		files := []*fakeFile{
			file(0, aboard()...),
			file(1, session(1440, other, otherFID, "Achenar", 9000)...),
			file(2, aboardFrom(2880)...),
		}
		v, src := withPowerFiles(t, powerFile(5), files...)
		if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 2", src.olderCalls, v.Counts.FilesWalked)
		}
		discarded := Warning{Kind: WarnSideFileOfAnotherCommander, File: ModulePowerSideFile}
		if v.Power.Draw != NotWrittenYet || !slices.Contains(v.Warnings, discarded) {
			t.Errorf("power %+v, warnings %+v; want the file discarded", v.Power, v.Warnings)
		}
		// In the newest file: no walk.
		newest := file(1, append(session(1440, other, otherFID, "Achenar", 9000), aboardFrom(1450)...)...)
		if v, src := withPowerFiles(t, powerFile(5), file(0, aboard()...), newest); src.olderCalls != 0 || v.Power.Draw != NotWrittenYet {
			t.Errorf("another commander in the newest file: %d Older calls, draw %v; want 0, not written yet", src.olderCalls, v.Power.Draw)
		}
	})
	t.Run("the_file_is_read_once", func(t *testing.T) {
		src := source(file(0, aboard()...), file(1, aboardFrom(1440)...))
		src.modulePower = powerFile(5)
		readBeforeNewerEnded := -1
		src.onNewer = func() { readBeforeNewerEnded = src.modulePowerCalls }
		// The game writes the file again while the walk runs: the file
		// judged is still the one read.
		src.onOlder = func() { src.modulePower = powerFile(1445) }
		v := loadout(t, track(src))
		if readBeforeNewerEnded != 0 || src.modulePowerCalls != 1 || src.olderCalls != 1 {
			t.Errorf("file read %d times before the journal, %d in all, %d Older calls; want 0, 1, 1", readBeforeNewerEnded, src.modulePowerCalls, src.olderCalls)
		}
		if !v.Power.DrawAsOf.Equal(at(5)) || v.Power.DrawIsStale {
			t.Errorf("power %+v, want the file read, of minute 5, not stale", v.Power)
		}
	})
	t.Run("same_answer_whatever_was_asked_before", func(t *testing.T) {
		// The file lists slots no loadout line lists, as the game's does.
		for _, minutes := range []int{5, 1500} {
			ask := func(before func(*Tracker)) LoadoutView {
				src := source(threeDays()...)
				src.modulePower = gamePowerFile(minutes)
				tr := track(src)
				before(tr)
				return loadout(t, tr)
			}
			alone := ask(func(*Tracker) {})
			for name, before := range map[string]func(*Tracker){
				"after_the_vouchers": func(tr *Tracker) {
					if _, err := tr.Vouchers(t.Context()); err != nil {
						t.Fatal(err)
					}
				},
				"after_the_place": func(tr *Tracker) { place(t, tr) },
				"asked_twice":     func(tr *Tracker) { loadout(t, tr) },
			} {
				got := ask(before)
				if !reflect.DeepEqual(got.Power, alone.Power) || !reflect.DeepEqual(got.Loadout, alone.Loadout) {
					t.Errorf("file of minute %d, %s: power %+v, want %+v as when asked alone", minutes, name, got.Power, alone.Power)
				}
			}
			if alone.Power.Draw != KnownYes || alone.Power.DrawIsStale {
				t.Errorf("file of minute %d: power %+v, want the file's draw, not stale", minutes, alone.Power)
			}
		}
	})
	t.Run("other_questions_walk_no_further", func(t *testing.T) {
		ctx := t.Context()
		for name, ask := range map[string]func(*Tracker) error{
			"status":             func(tr *Tracker) error { _, err := tr.Status(ctx); return err },
			"place":              func(tr *Tracker) error { _, err := tr.Place(ctx); return err },
			"route":              func(tr *Tracker) error { _, err := tr.Route(ctx); return err },
			"materials":          func(tr *Tracker) error { _, err := tr.Materials(ctx); return err },
			"engineers":          func(tr *Tracker) error { _, err := tr.Engineers(ctx); return err },
			"ranks":              func(tr *Tracker) error { _, err := tr.Ranks(ctx); return err },
			"cargo":              func(tr *Tracker) error { _, err := tr.Cargo(ctx); return err },
			"engineering_inputs": func(tr *Tracker) error { _, err := tr.EngineeringInputs(ctx); return err },
		} {
			src := source(file(0, aboard()...), file(1, aboardFrom(1440)...))
			src.modulePower = powerFile(5)
			if err := ask(track(src)); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if src.olderCalls != 0 || src.modulePowerCalls != 0 {
				t.Errorf("%s: %d Older calls, ModulesInfo.json read %d times; want 0 and 0", name, src.olderCalls, src.modulePowerCalls)
			}
		}
		// Loadout, over the same files, walks to the file's day.
		if _, src := withPowerFiles(t, powerFile(5), file(0, aboard()...), file(1, aboardFrom(1440)...)); src.olderCalls != 1 {
			t.Errorf("loadout: %d Older calls, want 1", src.olderCalls)
		}
	})
}
