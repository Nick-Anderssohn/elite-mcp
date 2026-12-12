package commander

import (
	"reflect"
	"slices"
	"testing"
)

// The made-up loadouts of these tests. Module codes, blueprint names and
// effect codes are the game's own; every figure is made up. A blueprint id
// is the game's real one for its blueprint and grade.
const (
	fsdLongRangeG4 BlueprintID = 128673693
	fsdLongRangeG5 BlueprintID = 128673694
	felicity                   = "Felicity Farseer"
	felicityID     EngineerID  = 300100
)

// fsdValues are made-up modified values of a frame shift drive.
func fsdValues(optimalMass float64) []Modifier {
	return []Modifier{
		{Label: "Mass", Value: Some(26.0), OriginalValue: Some(20.0), LessIsGood: Some(true)},
		{Label: "FSDOptimalMass", Value: Some(optimalMass), OriginalValue: Some(1050.0)},
	}
}

// fsd returns the frame shift drive of the made-up loadout: FSD_LongRange
// at a grade and progress, with an effect when one is given.
func fsd(grade int, progress float64, effect, effectName string) FittedModule {
	e := Engineering{
		Engineer: Some(felicity), EngineerID: Some(felicityID), BlueprintID: Some(fsdLongRangeG4),
		BlueprintName: Some("FSD_LongRange"), Level: Some(grade), Quality: Some(progress),
		Modifiers: Some(fsdValues(1500.5)),
	}
	if effect != "" {
		e.ExperimentalEffect, e.ExperimentalEffectName = Some(effect), Some(effectName)
	}
	return FittedModule{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", On: Some(true), Priority: Some(0), Engineering: Some(e)}
}

// plain returns a module with no engineering, switched on, at priority 1.
func plain(slot, item string) FittedModule {
	return FittedModule{Slot: slot, Item: item, On: Some(true), Priority: Some(1)}
}

// fitted returns the made-up loadout's modules: a stock power plant, an
// engineered drive with the Mass Manager effect, a shield generator, a
// weapon and a paint job.
func fitted() []FittedModule {
	return []FittedModule{
		plain("PowerPlant", "int_powerplant_size5_class5"),
		fsd(4, 0.5, "special_fsd_heavy", "Mass Manager"),
		plain("Slot01_Size4", "int_shieldgenerator_size4_class5"),
		plain("MediumHardpoint1", "hpt_pulselaser_fixed_medium"),
		plain("PaintJob", "paintjob_sidewinder_default"),
	}
}

// seen returns a Loadout line of ship id with the made-up figures.
func seen(minutes int, id ShipID, modules ...FittedModule) ShipSeen {
	return ShipSeen{
		Stamp: st(minutes), TypeCode: "sidewinder", ShipID: id,
		MaxJumpRange: Some(9.25), UnladenMass: Some(26.5), CargoCapacity: Some(4),
		FuelMain: Some(2.0), FuelReserve: Some(0.25),
		Modules: Some(modules),
	}
}

// aboard returns the events of a login aboard ship 1, whose loadout line at
// minute 1 lists the made-up modules, followed by events.
func aboard(events ...Event) []Event { return aboardFrom(0, events...) }

// aboardFrom is aboard, logged in at a minute.
func aboardFrom(minutes int, events ...Event) []Event {
	return append([]Event{
		login(minutes, pilot, pilotFID),
		loadedShip(minutes, pilot, pilotFID, 1000),
		locatedIn(minutes+1, "Sol"),
		LoginListsArrived{Stamp: st(minutes + 1)},
		seen(minutes+1, 1, fitted()...),
	}, events...)
}

// current returns the current loadout of a State with events applied, and
// fails the test when it is not known.
func current(t *testing.T, events ...Event) Loadout {
	t.Helper()
	l := applied(events...).CurrentLoadout()
	if l.Known != KnownYes {
		t.Fatalf("loadout %v, want known", l.Known)
	}
	return l
}

// slotIn returns the module held in a slot, and fails the test when the
// slot is empty.
func slotIn(t *testing.T, l Loadout, slot string) Fitted {
	t.Helper()
	for _, f := range l.Modules {
		if f.Slot == slot {
			return f
		}
	}
	t.Fatalf("slot %s is empty; slots %v", slot, slotNames(l))
	return Fitted{}
}

// slotNames returns the slots of a loadout, in order.
func slotNames(l Loadout) []string {
	out := make([]string, len(l.Modules))
	for i, f := range l.Modules {
		out[i] = f.Slot
	}
	return out
}

// loadout asks a Tracker for Loadout and fails the test on an error.
func loadout(t *testing.T, tr *Tracker) LoadoutView {
	t.Helper()
	v, err := tr.Loadout(t.Context())
	if err != nil {
		t.Fatalf("Loadout: %v", err)
	}
	return v
}

func TestLoadoutOfALine(t *testing.T) {
	l := current(t, aboard()...)
	want := ShipFigures{MaxJumpRange: Some(9.25), UnladenMass: Some(26.5), CargoCapacity: Some(4), FuelMain: Some(2.0), FuelReserve: Some(0.25)}
	if l.ShipID != 1 || !l.AsOf.Equal(at(1)) || !l.ModulesChangedAt.IsZero() || l.Figures != want {
		t.Errorf("loadout ship %d as of %v, changed %v, figures %+v", l.ShipID, l.AsOf, l.ModulesChangedAt, l.Figures)
	}
	if got := slotNames(l); !slices.Equal(got, []string{"PowerPlant", "FrameShiftDrive", "Slot01_Size4", "MediumHardpoint1", "PaintJob"}) {
		t.Errorf("slots %v, want the line's, in its order", got)
	}
	d := slotIn(t, l, "FrameShiftDrive")
	if d.Code != "int_hyperdrive_size5_class5" || !d.InTable || d.Module.Name != "Frame Shift Drive" || d.Module.Rating != "A" {
		t.Errorf("drive %+v, want its code and the table's name and rating", d)
	}
	if d.SlotKind != "core_internal" || slotIn(t, l, "PaintJob").SlotKind != "cosmetic" {
		t.Errorf("slot kinds %q and %q", d.SlotKind, slotIn(t, l, "PaintJob").SlotKind)
	}
	e := d.Engineering
	if !e.Engineered() || e.Blueprint != Some("FSD_LongRange") || e.Grade != Some(4) || e.Progress != Some(0.5) ||
		e.Effect != Some("special_fsd_heavy") || e.EffectName != Some("Mass Manager") || e.Engineer != Some(felicity) ||
		e.EngineerID != Some(felicityID) || e.BlueprintID != Some(fsdLongRangeG4) || !reflect.DeepEqual(e.Values, fsdValues(1500.5)) {
		t.Errorf("drive's engineering %+v", e)
	}
	if e.Known != KnownYes || e.EffectKnown != KnownYes || e.ValuesKnown != KnownYes || d.OnKnown != KnownYes || d.On != Some(true) || d.Priority != Some(0) {
		t.Errorf("a module of a loadout line is wholly known: %+v", d)
	}
	if p := slotIn(t, l, "PowerPlant"); p.Engineering.Engineered() || p.Engineering.Known != KnownYes || p.Engineering.Values != nil {
		t.Errorf("a module with no engineering: %+v", p.Engineering)
	}
	// A wrapped or capitalised code is held in its normal form.
	l = current(t, aboard(seen(2, 1, plain("PowerPlant", "$Int_PowerPlant_Size5_Class5_name;")))...)
	if c := slotIn(t, l, "PowerPlant").Code; c != "int_powerplant_size5_class5" {
		t.Errorf("code %q, want the normal form", c)
	}
	// A line that lists no modules holds none.
	l = current(t, aboard(ShipSeen{Stamp: st(2), TypeCode: "sidewinder", ShipID: 1})...)
	if len(l.Modules) != 0 {
		t.Errorf("modules %v of a line that lists none", slotNames(l))
	}
}

func TestLoadoutBelongsToOneShip(t *testing.T) {
	swap := ShipSwitched{Stamp: st(10), TypeCode: "Eagle", TypeName: Some("Eagle"), ShipID: 2}
	eagle := seen(11, 2, plain("PowerPlant", "int_powerplant_size2_class1"))
	t.Run("not_known_after_a_swap", func(t *testing.T) {
		if l := applied(aboard(swap)...).CurrentLoadout(); l.Known != NotWrittenYet {
			t.Errorf("loadout %v after a swap, want %v", l.Known, NotWrittenYet)
		}
		// So too after a purchase of a ship, and through the Tracker.
		v := loadout(t, track(source(file(0, aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 3})...))))
		if v.Loadout.Known != NotWrittenYet || v.Ship.ID != Some(ShipID(3)) {
			t.Errorf("loadout %v of ship %+v after a new ship, want %v", v.Loadout.Known, v.Ship.ID, NotWrittenYet)
		}
	})
	t.Run("known_after_the_new_loadout", func(t *testing.T) {
		l := current(t, aboard(swap, eagle)...)
		if l.ShipID != 2 || !slices.Equal(slotNames(l), []string{"PowerPlant"}) || slotIn(t, l, "PowerPlant").Code != "int_powerplant_size2_class1" {
			t.Errorf("loadout of ship %d with %v, want the Eagle's", l.ShipID, slotNames(l))
		}
	})
	t.Run("kept_for_the_ship_left", func(t *testing.T) {
		back := ShipSwitched{Stamp: st(20), TypeCode: "SideWinder", ShipID: 1}
		l := current(t, aboard(swap, eagle, back)...)
		if l.ShipID != 1 || len(l.Modules) != len(fitted()) || !l.AsOf.Equal(at(1)) {
			t.Errorf("loadout of ship %d with %v as of %v, want ship 1's of minute 1", l.ShipID, slotNames(l), l.AsOf)
		}
		// A module line while the other ship is flown does not touch it.
		l = current(t, aboard(swap, eagle, ModuleSold{Stamp: st(12), Slot: "PowerPlant"}, back)...)
		slotIn(t, l, "PowerPlant")
	})
	t.Run("another_commanders_ship", func(t *testing.T) {
		events := append(aboard(), login(30, other, otherFID), loadedShip(30, other, otherFID, 5))
		if l := applied(events...).CurrentLoadout(); l.Known == KnownYes {
			t.Error("another commander was served the loadout of a ship of the same id")
		}
		if _, ok := applied(events...).LoadoutOf(1); ok {
			t.Error("LoadoutOf gave another commander's loadout")
		}
	})
	t.Run("ship_not_known", func(t *testing.T) {
		if l := applied(login(0, pilot, pilotFID)).CurrentLoadout(); l.Known != NotWrittenYet {
			t.Errorf("loadout %v during a login, want %v", l.Known, NotWrittenYet)
		}
		if l := NewState().CurrentLoadout(); l.Known != NotInJournals {
			t.Errorf("loadout %v with no login, want %v", l.Known, NotInJournals)
		}
		s := applied(login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1), LoginListsArrived{Stamp: st(1)})
		if l := s.CurrentLoadout(); l.Known != NotInJournals {
			t.Errorf("loadout %v of a ship no line describes, want %v", l.Known, NotInJournals)
		}
		if _, ok := NewState().LoadoutOf(1); ok {
			t.Error("LoadoutOf gave a loadout with no login")
		}
	})
}

// roll returns an engineering roll on the made-up drive.
func roll(minutes int, e Engineering) ModuleEngineered {
	return ModuleEngineered{Stamp: st(minutes), Slot: "FrameShiftDrive", Module: "int_hyperdrive_size5_class5", Engineering: e}
}

func TestEngineeringRollIsApplied(t *testing.T) {
	drive := func(t *testing.T, events ...Event) FittedEngineering {
		t.Helper()
		return slotIn(t, current(t, aboard(events...)...), "FrameShiftDrive").Engineering
	}
	t.Run("all_fields", func(t *testing.T) {
		e := drive(t, roll(10, Engineering{
			Engineer: Some("Elvira Martuuk"), EngineerID: Some(EngineerID(300160)), BlueprintID: Some(fsdLongRangeG5),
			BlueprintName: Some("FSD_LongRange"), Level: Some(5), Quality: Some(0.2),
			ExperimentalEffect: Some("special_fsd_heavy"), ExperimentalEffectName: Some("Mass Manager"),
			Modifiers: Some(fsdValues(1700.25)),
		}))
		want := FittedEngineering{
			Known: KnownYes, Engineer: Some("Elvira Martuuk"), EngineerID: Some(EngineerID(300160)), BlueprintID: Some(fsdLongRangeG5),
			Blueprint: Some("FSD_LongRange"), Grade: Some(5), Progress: Some(0.2),
			EffectKnown: KnownYes, Effect: Some("special_fsd_heavy"), EffectName: Some("Mass Manager"),
			ValuesKnown: KnownYes, Values: fsdValues(1700.25),
		}
		if !reflect.DeepEqual(e, want) {
			t.Errorf("after the roll\n got %+v\nwant %+v", e, want)
		}
	})
	t.Run("left_out_field_is_kept", func(t *testing.T) {
		e := drive(t, roll(10, Engineering{Quality: Some(0.75)}))
		if e.Progress != Some(0.75) || e.Blueprint != Some("FSD_LongRange") || e.Grade != Some(4) || e.Engineer != Some(felicity) ||
			e.EngineerID != Some(felicityID) || e.BlueprintID != Some(fsdLongRangeG4) || e.Effect != Some("special_fsd_heavy") ||
			e.EffectName != Some("Mass Manager") || !reflect.DeepEqual(e.Values, fsdValues(1500.5)) {
			t.Errorf("a roll that gives only the progress: %+v", e)
		}
		// The same blueprint in other capitals is not a new one.
		if e := drive(t, roll(10, Engineering{BlueprintName: Some("fsd_longrange")})); e.Effect != Some("special_fsd_heavy") {
			t.Errorf("the blueprint in other capitals cleared the effect: %+v", e)
		}
	})
	t.Run("new_blueprint_clears_the_effect", func(t *testing.T) {
		e := drive(t, roll(10, Engineering{BlueprintName: Some("FSD_FastBoot"), Level: Some(1), Quality: Some(1.0), Modifiers: Some(fsdValues(1050))}))
		if e.Effect.Given || e.EffectName.Given || e.EffectKnown != KnownYes || e.Blueprint != Some("FSD_FastBoot") || e.Grade != Some(1) {
			t.Errorf("after a new blueprint: %+v, want no effect", e)
		}
	})
	t.Run("effect_alone", func(t *testing.T) {
		base := aboard(seen(2, 1, plain("PowerPlant", "int_powerplant_size5_class5"), fsd(5, 1, "", "")))
		l := current(t, append(base, ModuleEngineered{Stamp: st(10), Slot: "FrameShiftDrive", Module: "int_hyperdrive_size5_class5",
			ApplyExperimentalEffect: Some("special_fsd_heavy"),
			Engineering:             Engineering{ExperimentalEffect: Some("special_fsd_heavy"), ExperimentalEffectName: Some("Mass Manager")}})...)
		e := slotIn(t, l, "FrameShiftDrive").Engineering
		if e.Blueprint != Some("FSD_LongRange") || e.Grade != Some(5) || e.Progress != Some(1.0) || e.Effect != Some("special_fsd_heavy") || e.EffectName != Some("Mass Manager") {
			t.Errorf("after an effect alone: %+v, want the blueprint kept and the effect set", e)
		}
		// A roll that names the effect only as applied sets it too, and
		// a name given for another effect is not kept.
		l = current(t, append(base, ModuleEngineered{Stamp: st(10), Slot: "FrameShiftDrive", Module: "int_hyperdrive_size5_class5",
			ApplyExperimentalEffect: Some("special_fsd_heavy")})...)
		if e := slotIn(t, l, "FrameShiftDrive").Engineering; e.Effect != Some("special_fsd_heavy") || e.EffectName.Given {
			t.Errorf("after an effect named only as applied: %+v", e)
		}
	})
	t.Run("another_module_in_the_slot", func(t *testing.T) {
		// The slot holds another drive than the roll names: the roll's
		// code is trusted, and nothing of the module held is kept.
		l := current(t, aboard(ModuleEngineered{Stamp: st(10), Slot: "frameshiftdrive", Module: "Int_Hyperdrive_Size5_Class3",
			Engineering: Engineering{BlueprintName: Some("FSD_LongRange"), Level: Some(1), Quality: Some(0.5)}})...)
		d := slotIn(t, l, "frameshiftdrive")
		if d.Code != "int_hyperdrive_size5_class3" || d.Engineering.Effect.Given || d.Engineering.Values != nil || d.Engineering.Grade != Some(1) || d.OnKnown != NotKnownSinceAChange {
			t.Errorf("after a roll on another module: %+v", d)
		}
		if len(l.Modules) != len(fitted()) {
			t.Errorf("slots %v: the roll's slot was added again", slotNames(l))
		}
	})
	t.Run("names_no_ship", func(t *testing.T) {
		// A roll is the current ship's: with no ship known it changes no
		// loadout held.
		s := applied(append(aboard(), ShipSwitched{Stamp: st(5), TypeCode: "Eagle", ShipID: 2}, roll(10, Engineering{Quality: Some(0.9)}))...)
		l, _ := s.LoadoutOf(1)
		if e := slotIn(t, l, "FrameShiftDrive").Engineering; e.Progress != Some(0.5) || !l.ModulesChangedAt.IsZero() {
			t.Errorf("a roll on the Eagle changed the Sidewinder: %+v", e)
		}
	})
}

func TestModuleLinesPatchTheLoadout(t *testing.T) {
	const (
		cargo  = "int_cargorack_size2_class1"
		shield = "int_shieldgenerator_size4_class3_fast"
		beam   = "hpt_beamlaser_gimbal_medium"
	)
	engineeredBeam := FittedModule{Slot: "MediumHardpoint2", Item: beam, On: Some(true), Priority: Some(2),
		Engineering: Some(Engineering{BlueprintName: Some("Weapon_Efficient"), Level: Some(3), Quality: Some(0.25),
			Modifiers: Some([]Modifier{{Label: "PowerDraw", Value: Some(0.5), OriginalValue: Some(1.0), LessIsGood: Some(true)}})})}
	withBeam := seen(2, 1, append(fitted(), engineeredBeam)...)
	retrievedEng := StoredEngineering{Blueprint: Some("ShieldGenerator_Reinforced"), Level: Some(2), Quality: Some(0.5)}
	cases := []struct {
		name   string
		events []Event
		check  func(t *testing.T, l Loadout)
	}{
		{"buy", []Event{ModuleBought{Stamp: st(10), Slot: "Slot02_Size2", BuyItem: "$" + cargo + "_name;"}},
			func(t *testing.T, l Loadout) {
				if f := slotIn(t, l, "Slot02_Size2"); f.Code != cargo || l.Modules[len(l.Modules)-1].Slot != "Slot02_Size2" {
					t.Errorf("bought into an empty slot: %+v, slots %v", f, slotNames(l))
				}
			}},
		{"buy_that_sells_the_old_module", []Event{ModuleBought{Stamp: st(10), Slot: "Slot01_Size4", BuyItem: "$" + shield + "_name;",
			SellItem: Some("$int_shieldgenerator_size4_class5_name;")}},
			func(t *testing.T, l Loadout) {
				if slotIn(t, l, "Slot01_Size4").Code != shield || !slices.Equal(slotNames(l), slotNames(current(t, aboard()...))) {
					t.Errorf("slots %v: the new module did not take the old one's place", slotNames(l))
				}
			}},
		{"buy_that_stores_the_old_module", []Event{ModuleBought{Stamp: st(10), Slot: "Slot01_Size4", BuyItem: "$" + shield + "_name;",
			StoredItem: Some("$int_shieldgenerator_size4_class5_name;")}},
			func(t *testing.T, l Loadout) {
				if slotIn(t, l, "Slot01_Size4").Code != shield || len(l.Modules) != len(fitted()) {
					t.Errorf("slots %v", slotNames(l))
				}
			}},
		{"sell", []Event{ModuleSold{Stamp: st(10), Slot: "mediumhardpoint1", SellItem: Some("$hpt_pulselaser_fixed_medium_name;")}},
			func(t *testing.T, l Loadout) {
				if slices.Contains(slotNames(l), "MediumHardpoint1") || len(l.Modules) != len(fitted())-1 {
					t.Errorf("slots %v after a sale", slotNames(l))
				}
			}},
		{"swap", []Event{withBeam, ModulesSwapped{Stamp: st(10), FromSlot: "MediumHardpoint1", ToSlot: "MediumHardpoint2",
			FromItem: Some("$hpt_pulselaser_fixed_medium_name;"), ToItem: Some("$" + beam + "_name;")}},
			func(t *testing.T, l Loadout) {
				one, two := slotIn(t, l, "MediumHardpoint1"), slotIn(t, l, "MediumHardpoint2")
				if one.Code != beam || one.Engineering.Blueprint != Some("Weapon_Efficient") || len(one.Engineering.Values) != 1 {
					t.Errorf("MediumHardpoint1 %+v, want the beam with its engineering", one)
				}
				if two.Code != "hpt_pulselaser_fixed_medium" || two.Engineering.Engineered() {
					t.Errorf("MediumHardpoint2 %+v, want the pulse laser with none", two)
				}
			}},
		{"swap_with_an_empty_slot", []Event{ModulesSwapped{Stamp: st(10), FromSlot: "Slot01_Size4", ToSlot: "Slot02_Size4",
			FromItem: Some("$int_shieldgenerator_size4_class5_name;"), ToItem: Some(EmptyItem)}},
			func(t *testing.T, l Loadout) {
				if slices.Contains(slotNames(l), "Slot01_Size4") || slotIn(t, l, "Slot02_Size4").Code != "int_shieldgenerator_size4_class5" {
					t.Errorf("slots %v, want the shield moved into the empty slot", slotNames(l))
				}
				// And back the other way: the empty slot is the one named first.
				l = current(t, aboard(ModulesSwapped{Stamp: st(10), FromSlot: "Slot02_Size4", ToSlot: "Slot01_Size4",
					FromItem: Some(EmptyItem), ToItem: Some("$int_shieldgenerator_size4_class5_name;")})...)
				if slices.Contains(slotNames(l), "Slot01_Size4") || slotIn(t, l, "Slot02_Size4").Code != "int_shieldgenerator_size4_class5" {
					t.Errorf("slots %v, want the shield moved into the empty slot", slotNames(l))
				}
			}},
		{"store", []Event{ModuleStored{Stamp: st(10), Slot: "Slot01_Size4", StoredItem: "$int_shieldgenerator_size4_class5_name;"}},
			func(t *testing.T, l Loadout) {
				if slices.Contains(slotNames(l), "Slot01_Size4") {
					t.Errorf("slots %v after a store", slotNames(l))
				}
			}},
		{"store_of_a_core_module", []Event{ModuleStored{Stamp: st(10), Slot: "FrameShiftDrive", StoredItem: "$int_hyperdrive_size5_class5_name;",
			Engineering:     StoredEngineering{Blueprint: Some("FSD_LongRange"), Level: Some(4), Quality: Some(0.5)},
			ReplacementItem: Some("$int_hyperdrive_size5_class1_name;")}},
			func(t *testing.T, l Loadout) {
				d := slotIn(t, l, "FrameShiftDrive")
				if d.Code != "int_hyperdrive_size5_class1" || !reflect.DeepEqual(d.Engineering, noEngineering()) {
					t.Errorf("drive %+v, want the replacement with no engineering", d)
				}
			}},
		{"mass_store", []Event{ModulesStored{Stamp: st(10), Items: []MassStoredModule{
			{Slot: "Slot01_Size4", Name: "$int_shieldgenerator_size4_class5_name;"},
			{Slot: "MediumHardpoint1", Name: "$hpt_pulselaser_fixed_medium_name;"}}}},
			func(t *testing.T, l Loadout) {
				if !slices.Equal(slotNames(l), []string{"PowerPlant", "FrameShiftDrive", "PaintJob"}) {
					t.Errorf("slots %v after a mass store", slotNames(l))
				}
			}},
		{"retrieve", []Event{ModuleRetrieved{Stamp: st(10), Slot: "Slot02_Size4", RetrievedItem: "$" + shield + "_name;", Engineering: retrievedEng}},
			func(t *testing.T, l Loadout) {
				e := slotIn(t, l, "Slot02_Size4").Engineering
				if slotIn(t, l, "Slot02_Size4").Code != shield || e.Blueprint != Some("ShieldGenerator_Reinforced") || e.Grade != Some(2) || e.Progress != Some(0.5) {
					t.Errorf("retrieved %+v", e)
				}
			}},
		{"retrieve_that_swaps_out", []Event{ModuleRetrieved{Stamp: st(10), Slot: "Slot01_Size4", RetrievedItem: "$" + shield + "_name;",
			SwapOutItem: Some("$int_shieldgenerator_size4_class5_name;"), Engineering: retrievedEng}},
			func(t *testing.T, l Loadout) {
				if slotIn(t, l, "Slot01_Size4").Code != shield || len(l.Modules) != len(fitted()) {
					t.Errorf("slots %v, shield %+v", slotNames(l), slotIn(t, l, "Slot01_Size4"))
				}
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := current(t, aboard(c.events...)...)
			c.check(t, l)
			if !l.ModulesChangedAt.Equal(at(10)) {
				t.Errorf("modules changed at %v, want %v", l.ModulesChangedAt, at(10))
			}
		})
	}
	t.Run("names_its_ship", func(t *testing.T) {
		// A line that names a ship patches that ship's loadout.
		s := applied(append(aboard(), ShipSwitched{Stamp: st(5), TypeCode: "Eagle", ShipID: 2},
			ModuleSold{Stamp: st(10), Slot: "MediumHardpoint1", ShipID: Some(ShipID(1))})...)
		l, _ := s.LoadoutOf(1)
		if slices.Contains(slotNames(l), "MediumHardpoint1") {
			t.Errorf("slots %v: the line did not patch the ship it names", slotNames(l))
		}
		// With no loadout held for its ship, it changes nothing.
		s = applied(append(aboard(), ModuleSold{Stamp: st(10), Slot: "MediumHardpoint1", ShipID: Some(ShipID(9))})...)
		if l := s.CurrentLoadout(); !l.ModulesChangedAt.IsZero() {
			t.Error("a line of a ship with no loadout held patched the ship flown")
		}
	})
}

func TestWhatAPatchCannotKnow(t *testing.T) {
	t.Run("after_a_purchase", func(t *testing.T) {
		l := current(t, aboard(ModuleBought{Stamp: st(10), Slot: "Slot01_Size4", BuyItem: "$int_shieldgenerator_size4_class5_name;"})...)
		e := slotIn(t, l, "Slot01_Size4").Engineering
		if e.Known != NotKnownSinceAChange || e.EffectKnown != NotKnownSinceAChange || e.ValuesKnown != NotKnownSinceAChange || e.Engineered() {
			t.Errorf("engineering %+v after a purchase, want not known", e)
		}
		// A roll on it then states what it gives, and only that.
		l = current(t, aboard(ModuleBought{Stamp: st(10), Slot: "FrameShiftDrive", BuyItem: "$int_hyperdrive_size5_class5_name;"},
			roll(11, Engineering{BlueprintName: Some("FSD_LongRange"), Level: Some(1), Quality: Some(0.5)}))...)
		e = slotIn(t, l, "FrameShiftDrive").Engineering
		if e.Known != KnownYes || e.Blueprint != Some("FSD_LongRange") || e.EffectKnown != NotKnownSinceAChange || e.ValuesKnown != NotKnownSinceAChange {
			t.Errorf("a roll on a module bought: %+v", e)
		}
		l = current(t, aboard(ModuleBought{Stamp: st(10), Slot: "FrameShiftDrive", BuyItem: "$int_hyperdrive_size5_class5_name;"},
			roll(11, Engineering{BlueprintName: Some("FSD_LongRange"), Modifiers: Some(fsdValues(1200)), ExperimentalEffect: Some("special_fsd_heavy")}))...)
		e = slotIn(t, l, "FrameShiftDrive").Engineering
		if e.EffectKnown != KnownYes || e.ValuesKnown != KnownYes || e.Effect != Some("special_fsd_heavy") {
			t.Errorf("a roll that gives the values and the effect of a module bought: %+v", e)
		}
	})
	t.Run("after_a_retrieval", func(t *testing.T) {
		l := current(t, aboard(ModuleRetrieved{Stamp: st(10), Slot: "FrameShiftDrive", RetrievedItem: "$int_hyperdrive_size5_class5_name;",
			Engineering: StoredEngineering{Blueprint: Some("FSD_LongRange"), Level: Some(3), Quality: Some(0.75)}})...)
		e := slotIn(t, l, "FrameShiftDrive").Engineering
		want := FittedEngineering{Known: KnownYes, Blueprint: Some("FSD_LongRange"), Grade: Some(3), Progress: Some(0.75),
			EffectKnown: NotKnownSinceAChange, ValuesKnown: NotKnownSinceAChange}
		if !reflect.DeepEqual(e, want) {
			t.Errorf("after a retrieval\n got %+v\nwant %+v", e, want)
		}
		// A retrieval that names no blueprint: the module has no
		// engineering at all.
		l = current(t, aboard(ModuleRetrieved{Stamp: st(10), Slot: "FrameShiftDrive", RetrievedItem: "$int_hyperdrive_size5_class5_name;"})...)
		if e := slotIn(t, l, "FrameShiftDrive").Engineering; !reflect.DeepEqual(e, noEngineering()) {
			t.Errorf("after a retrieval that names no blueprint: %+v, want none", e)
		}
	})
	t.Run("after_a_module_enters_a_slot", func(t *testing.T) {
		for name, e := range map[string]Event{
			"buy":      ModuleBought{Stamp: st(10), Slot: "Slot01_Size4", BuyItem: "int_shieldgenerator_size4_class5"},
			"retrieve": ModuleRetrieved{Stamp: st(10), Slot: "Slot01_Size4", RetrievedItem: "int_shieldgenerator_size4_class5"},
			"swap":     ModulesSwapped{Stamp: st(10), FromSlot: "Slot01_Size4", ToSlot: "Slot02_Size4"},
			"store":    ModuleStored{Stamp: st(10), Slot: "Slot01_Size4", StoredItem: "x", ReplacementItem: Some("int_shieldgenerator_size4_class1")},
		} {
			l := current(t, aboard(e)...)
			slot := "Slot01_Size4"
			if name == "swap" {
				slot = "Slot02_Size4"
			}
			if f := slotIn(t, l, slot); f.OnKnown != NotKnownSinceAChange || f.On.Given || f.Priority.Given {
				t.Errorf("%s: on %+v and priority %+v of %v, want not known", name, f.On, f.Priority, f.OnKnown)
			}
			if f := slotIn(t, l, "PowerPlant"); f.OnKnown != KnownYes || f.On != Some(true) {
				t.Errorf("%s: a module that stayed in its slot lost its on: %+v", name, f)
			}
		}
	})
}

func TestShipFiguresAreNotRecomputed(t *testing.T) {
	want := ShipFigures{MaxJumpRange: Some(9.25), UnladenMass: Some(26.5), CargoCapacity: Some(4), FuelMain: Some(2.0), FuelReserve: Some(0.25)}
	t.Run("no_patch", func(t *testing.T) {
		v := loadout(t, track(source(file(0, aboard()...))))
		if v.Loadout.Figures != want || !v.Loadout.ModulesChangedAt.IsZero() || slices.ContainsFunc(v.Warnings, isKind(WarnFiguresOlderThanModules)) {
			t.Errorf("figures %+v, changed %v, warnings %+v", v.Loadout.Figures, v.Loadout.ModulesChangedAt, v.Warnings)
		}
	})
	t.Run("after_a_roll_on_the_drive", func(t *testing.T) {
		v := loadout(t, track(source(file(0, aboard(roll(10, Engineering{Level: Some(5), Quality: Some(0.2), Modifiers: Some(fsdValues(1700))}))...))))
		l := v.Loadout
		if l.Figures != want || !l.AsOf.Equal(at(1)) || !l.ModulesChangedAt.Equal(at(10)) {
			t.Errorf("figures %+v as of %v, modules changed %v; want the line's figures, from minute 1, modules of minute 10", l.Figures, l.AsOf, l.ModulesChangedAt)
		}
		if !slices.Contains(v.Warnings, Warning{Kind: WarnFiguresOlderThanModules}) {
			t.Errorf("warnings %+v, want the figures older than the modules", v.Warnings)
		}
		// The game's next loadout line makes them current again.
		v = loadout(t, track(source(file(0, aboard(roll(10, Engineering{Quality: Some(0.2)}), seen(12, 1, fitted()...))...))))
		if !v.Loadout.ModulesChangedAt.IsZero() || slices.ContainsFunc(v.Warnings, isKind(WarnFiguresOlderThanModules)) {
			t.Errorf("after the next loadout line: changed %v, warnings %+v", v.Loadout.ModulesChangedAt, v.Warnings)
		}
	})
}

// isKind returns a test of whether a warning is of a kind.
func isKind(k WarningKind) func(Warning) bool {
	return func(w Warning) bool { return w.Kind == k }
}

func TestModuleNotInTableIsWarned(t *testing.T) {
	v := loadout(t, track(source(file(0, aboard(seen(2, 1,
		plain("PowerPlant", "int_powerplant_size5_class5"),
		plain("Slot01_Size4", "int_madeup_size4_class5"),
		plain("Slot02_Size4", "int_madeup_size4_class5"),
		plain("PaintJob", "paintjob_madeup"),
	))...))))
	if f := slotIn(t, v.Loadout, "Slot01_Size4"); f.InTable || f.Code != "int_madeup_size4_class5" {
		t.Errorf("unknown module %+v, want shown by its code", f)
	}
	var got []Warning
	for _, w := range v.Warnings {
		if w.Kind == WarnModuleNotInTable {
			got = append(got, w)
		}
	}
	if want := []Warning{{Kind: WarnModuleNotInTable, Count: 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("warnings %+v, want one counting the two unknown modules and not the paint job", got)
	}
}

func TestLoadoutViewIsACopy(t *testing.T) {
	tr := track(source(file(0, aboard()...)))
	v := loadout(t, tr)
	i := slices.IndexFunc(v.Loadout.Modules, func(f Fitted) bool { return f.Slot == "FrameShiftDrive" })
	v.Loadout.Modules[i].Engineering.Values[0].Label = "Changed"
	v.Loadout.Modules[0].Code = "changed"
	w := loadout(t, tr)
	if w.Loadout.Modules[i].Engineering.Values[0].Label != "Mass" || w.Loadout.Modules[0].Code == "changed" {
		t.Error("changing a loadout view changed the Tracker")
	}
}

// TestRebuyAndAmmunitionOfTheLoadoutLine checks that the rebuy cost a
// loadout line gave is held with the loadout of its ship, at its time, for
// every ship, and changes only with that ship's next loadout line; and that
// a module's ammunition is known exactly when its on and priority are, and
// is never held for a passenger cabin.
func TestRebuyAndAmmunitionOfTheLoadoutLine(t *testing.T) {
	const cannonCode = "hpt_multicannon_gimbal_medium"
	// cannon is a multi-cannon in MediumHardpoint2 with its ammunition.
	cannon := func(clip, hopper int) FittedModule {
		m := plain("MediumHardpoint2", cannonCode)
		m.AmmoInClip, m.AmmoInHopper = Some(clip), Some(hopper)
		return m
	}
	// armed is a loadout line of a ship with the made-up modules, the
	// multi-cannon and a rebuy cost.
	armed := func(minutes int, id ShipID, rebuy int64, clip, hopper int) ShipSeen {
		e := seen(minutes, id, append(fitted(), cannon(clip, hopper))...)
		e.Rebuy = Some(rebuy)
		return e
	}
	line := armed(2, 1, 1234500, 90, 2100)
	// ammunitionOf returns what a slot holds of ammunition.
	ammunitionOf := func(t *testing.T, l Loadout, slot string) (Opt[int], Opt[int], Known) {
		t.Helper()
		f := slotIn(t, l, slot)
		return f.AmmoInClip, f.AmmoInHopper, f.OnKnown
	}
	// wantNone fails the test when a slot holds ammunition or its on is
	// known: the module entered its slot after the loadout line.
	wantNone := func(t *testing.T, l Loadout, slot string) {
		t.Helper()
		if clip, hopper, known := ammunitionOf(t, l, slot); clip.Given || hopper.Given || known != NotKnownSinceAChange {
			t.Errorf("%s: ammunition %+v and %+v, on %v; want none, not known since a change", slot, clip, hopper, known)
		}
	}

	t.Run("held_with_the_line", func(t *testing.T) {
		l := current(t, aboard(line)...)
		if l.Figures.Rebuy != Some[int64](1234500) || !l.AsOf.Equal(at(2)) {
			t.Errorf("rebuy %+v as of %v, want 1234500 as of minute 2", l.Figures.Rebuy, l.AsOf)
		}
		if clip, hopper, known := ammunitionOf(t, l, "MediumHardpoint2"); clip != Some(90) || hopper != Some(2100) || known != KnownYes {
			t.Errorf("multi-cannon %+v and %+v, on %v; want 90 and 2100, known", clip, hopper, known)
		}
		if clip, hopper, _ := ammunitionOf(t, l, "MediumHardpoint1"); clip.Given || hopper.Given {
			t.Errorf("the laser holds ammunition %+v and %+v; the line gave none", clip, hopper)
		}
		// The Tracker's views carry the same.
		tr := track(source(file(0, aboard(line)...)))
		v := loadout(t, tr)
		if v.Loadout.Figures.Rebuy != Some[int64](1234500) || slotIn(t, v.Loadout, "MediumHardpoint2").AmmoInClip != Some(90) {
			t.Errorf("Loadout view: rebuy %+v, modules %+v", v.Loadout.Figures.Rebuy, v.Loadout.Modules)
		}
		in, err := tr.EngineeringInputs(t.Context())
		if err != nil {
			t.Fatalf("EngineeringInputs: %v", err)
		}
		if in.Loadout.Figures.Rebuy != Some[int64](1234500) || slotIn(t, in.Loadout, "MediumHardpoint2").AmmoInHopper != Some(2100) {
			t.Errorf("EngineeringInputs view: rebuy %+v, modules %+v", in.Loadout.Figures.Rebuy, in.Loadout.Modules)
		}
	})
	t.Run("held_for_every_ship", func(t *testing.T) {
		s := applied(aboard(line, ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2}, armed(11, 2, 50000, 5, 6))...)
		one, ok := s.LoadoutOf(1)
		if !ok || one.Figures.Rebuy != Some[int64](1234500) || !one.AsOf.Equal(at(2)) || slotIn(t, one, "MediumHardpoint2").AmmoInClip != Some(90) {
			t.Errorf("ship 1 not flown: rebuy %+v as of %v, want 1234500 as of minute 2", one.Figures.Rebuy, one.AsOf)
		}
		two, ok := s.LoadoutOf(2)
		if !ok || two.Figures.Rebuy != Some[int64](50000) || !two.AsOf.Equal(at(11)) || slotIn(t, two, "MediumHardpoint2").AmmoInClip != Some(5) {
			t.Errorf("ship 2 flown: rebuy %+v as of %v, want 50000 as of minute 11", two.Figures.Rebuy, two.AsOf)
		}
	})
	t.Run("a_module_line_does_not_change_the_rebuy_cost", func(t *testing.T) {
		l := current(t, aboard(line,
			ModuleBought{Stamp: st(10), Slot: "Slot02_Size2", BuyItem: "$int_cargorack_size2_class1_name;"},
			roll(11, Engineering{Quality: Some(0.9)}),
			ModuleSold{Stamp: st(12), Slot: "MediumHardpoint1"},
		)...)
		if l.Figures.Rebuy != Some[int64](1234500) || !l.AsOf.Equal(at(2)) || !l.ModulesChangedAt.Equal(at(12)) {
			t.Errorf("rebuy %+v as of %v, modules changed %v; want the line's, from minute 2, modules of minute 12", l.Figures.Rebuy, l.AsOf, l.ModulesChangedAt)
		}
		if clip, hopper, known := ammunitionOf(t, l, "MediumHardpoint2"); clip != Some(90) || hopper != Some(2100) || known != KnownYes {
			t.Errorf("a module that stayed in its slot lost its ammunition: %+v and %+v, on %v", clip, hopper, known)
		}
	})
	t.Run("the_next_line_replaces_both", func(t *testing.T) {
		l := current(t, aboard(line, armed(5, 1, 2000, 10, 20))...)
		if l.Figures.Rebuy != Some[int64](2000) || !l.AsOf.Equal(at(5)) {
			t.Errorf("rebuy %+v as of %v, want the next line's 2000", l.Figures.Rebuy, l.AsOf)
		}
		if clip, hopper, _ := ammunitionOf(t, l, "MediumHardpoint2"); clip != Some(10) || hopper != Some(20) {
			t.Errorf("ammunition %+v and %+v, want the next line's 10 and 20", clip, hopper)
		}
		// A next line that gives neither leaves neither given.
		l = current(t, aboard(line, seen(5, 1, append(fitted(), plain("MediumHardpoint2", cannonCode))...))...)
		if l.Figures.Rebuy.Given {
			t.Errorf("rebuy %+v after a line that gives none", l.Figures.Rebuy)
		}
		if clip, hopper, known := ammunitionOf(t, l, "MediumHardpoint2"); clip.Given || hopper.Given || known != KnownYes {
			t.Errorf("ammunition %+v and %+v, on %v, after a line that gives none", clip, hopper, known)
		}
	})
	t.Run("a_line_without_the_keys", func(t *testing.T) {
		l := current(t, aboard()...)
		if l.Figures.Rebuy.Given {
			t.Errorf("rebuy %+v of a line that gives none", l.Figures.Rebuy)
		}
		for _, f := range l.Modules {
			if f.AmmoInClip.Given || f.AmmoInHopper.Given || f.OnKnown != KnownYes {
				t.Errorf("%s: ammunition %+v and %+v, on %v; want none, and its on known", f.Slot, f.AmmoInClip, f.AmmoInHopper, f.OnKnown)
			}
		}
	})
	t.Run("a_rebuy_cost_of_zero_is_kept", func(t *testing.T) {
		l := current(t, aboard(armed(2, 1, 0, 0, 0))...)
		if l.Figures.Rebuy != Some[int64](0) {
			t.Errorf("rebuy %+v, want 0, given", l.Figures.Rebuy)
		}
		if clip, hopper, _ := ammunitionOf(t, l, "MediumHardpoint2"); clip != Some(0) || hopper != Some(0) {
			t.Errorf("ammunition %+v and %+v, want 0 and 0, given", clip, hopper)
		}
	})
	t.Run("a_roll_keeps_the_ammunition", func(t *testing.T) {
		l := current(t, aboard(line, ModuleEngineered{Stamp: st(10), Slot: "mediumhardpoint2", Module: "Hpt_MultiCannon_Gimbal_Medium",
			Engineering: Engineering{BlueprintName: Some("Weapon_HighCapacity"), Level: Some(1), Quality: Some(0.5)}})...)
		if clip, hopper, known := ammunitionOf(t, l, "mediumhardpoint2"); clip != Some(90) || hopper != Some(2100) || known != KnownYes {
			t.Errorf("after a roll on the module in place: %+v and %+v, on %v; want 90 and 2100, known", clip, hopper, known)
		}
		if l.Figures.Rebuy != Some[int64](1234500) {
			t.Errorf("rebuy %+v after a roll, want the line's", l.Figures.Rebuy)
		}
	})
	t.Run("bought", func(t *testing.T) {
		wantNone(t, current(t, aboard(line, ModuleBought{Stamp: st(10), Slot: "MediumHardpoint2", BuyItem: "$" + cannonCode + "_name;",
			SellItem: Some("$" + cannonCode + "_name;")})...), "MediumHardpoint2")
	})
	t.Run("retrieved", func(t *testing.T) {
		wantNone(t, current(t, aboard(line, ModuleRetrieved{Stamp: st(10), Slot: "MediumHardpoint2", RetrievedItem: "$" + cannonCode + "_name;",
			SwapOutItem: Some("$" + cannonCode + "_name;")})...), "MediumHardpoint2")
	})
	t.Run("swapped", func(t *testing.T) {
		l := current(t, aboard(line, ModulesSwapped{Stamp: st(10), FromSlot: "MediumHardpoint1", ToSlot: "MediumHardpoint2"})...)
		if slotIn(t, l, "MediumHardpoint1").Code != cannonCode {
			t.Fatalf("slots %v: the multi-cannon did not move", slotNames(l))
		}
		wantNone(t, l, "MediumHardpoint1")
		wantNone(t, l, "MediumHardpoint2")
		// A swap into an empty slot moves it there with none.
		l = current(t, aboard(line, ModulesSwapped{Stamp: st(10), FromSlot: "MediumHardpoint2", ToSlot: "MediumHardpoint3", ToItem: Some(EmptyItem)})...)
		wantNone(t, l, "MediumHardpoint3")
	})
	t.Run("stored_with_a_replacement", func(t *testing.T) {
		wantNone(t, current(t, aboard(line, ModuleStored{Stamp: st(10), Slot: "MediumHardpoint2", StoredItem: "$" + cannonCode + "_name;",
			ReplacementItem: Some("$" + cannonCode + "_name;")})...), "MediumHardpoint2")
	})
	t.Run("a_roll_naming_another_module", func(t *testing.T) {
		l := current(t, aboard(line, ModuleEngineered{Stamp: st(10), Slot: "MediumHardpoint2", Module: "hpt_multicannon_fixed_medium",
			Engineering: Engineering{BlueprintName: Some("Weapon_HighCapacity"), Level: Some(1), Quality: Some(0.5)}})...)
		wantNone(t, l, "MediumHardpoint2")
	})
	t.Run("a_passenger_cabin_holds_no_ammunition", func(t *testing.T) {
		if !passengerCabin.Valid() {
			t.Fatalf("%q is no kind of module of gamedata's", passengerCabin)
		}
		cabins := []string{"int_passengercabin_size4_class1", "$Int_PassengerCabin_Size6_Class3_name;", "int_mkii_passengercabin_size4_class2"}
		for _, code := range cabins {
			if !TakesNoAmmunition(code) {
				t.Errorf("%s: not taken for a passenger cabin", code)
			}
		}
		for _, code := range []string{cannonCode, "int_madeup_size4_class5", ""} {
			if TakesNoAmmunition(code) {
				t.Errorf("%s: taken for a passenger cabin", code)
			}
		}
		// A line that gives a cabin both figures holds neither, whatever its
		// on; the multi-cannon beside it keeps its own.
		slots := []string{"Slot03_Size4", "Slot04_Size4", "Slot05_Size4"}
		modules := append(fitted(), cannon(90, 2100))
		for i, code := range cabins {
			m := plain(slots[i], code)
			m.AmmoInClip, m.AmmoInHopper = Some(8), Some(1)
			modules = append(modules, m)
		}
		l := current(t, aboard(seen(2, 1, modules...))...)
		for _, slot := range slots {
			if clip, hopper, known := ammunitionOf(t, l, slot); clip.Given || hopper.Given || known != KnownYes {
				t.Errorf("cabin in %s: ammunition %+v and %+v, on %v; want none, its on known", slot, clip, hopper, known)
			}
		}
		if clip, _, _ := ammunitionOf(t, l, "MediumHardpoint2"); clip != Some(90) {
			t.Errorf("the multi-cannon beside the cabins holds %+v, want 90", clip)
		}
		// A roll on a cabin in place gives it none either.
		l = current(t, aboard(seen(2, 1, modules...), ModuleEngineered{Stamp: st(10), Slot: "Slot03_Size4", Module: cabins[0]})...)
		if clip, hopper, _ := ammunitionOf(t, l, "Slot03_Size4"); clip.Given || hopper.Given {
			t.Errorf("cabin after a roll: ammunition %+v and %+v, want none", clip, hopper)
		}
	})
}
