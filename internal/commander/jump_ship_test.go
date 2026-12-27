package commander

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The made-up ship of these tests: a stock drive, 400 t unladen, a main tank
// of 32 t. The module codes are the game's own, and the figures are made up,
// but that the jump range is the one a stock drive of an optimal mass of 1,175
// t gives.
const (
	jumpDriveCode    = "int_hyperdrive_overcharge_size5_class5"
	otherDriveCode   = "int_hyperdrive_overcharge_size4_class5"
	boosterCode      = "int_guardianfsdbooster_size5"
	rackCode         = "int_cargorack_size2_class1"
	unknownDrive     = "int_hyperdrive_overcharge_size9_class5"
	unknownBooster   = "int_guardianfsdbooster_size6"
	stockRange       = 33.452897
	stockMass        = 1175
	boosterSlot      = "Slot03_Size5"
	writtenDriveSlot = "FrameShiftDrive"
)

// jumpLine returns the loadout line of the made-up ship under an id: its
// drive, a cargo rack and the modules given, with a jump range.
func jumpLine(minutes int, id ShipID, maxRange float64, drive FittedModule, more ...FittedModule) ShipSeen {
	s := seen(minutes, id, append([]FittedModule{drive, plain("Slot01_Size2", rackCode)}, more...)...)
	s.MaxJumpRange, s.UnladenMass, s.FuelMain = Some(maxRange), Some(400.0), Some(32.0)
	return s
}

// theLine is the line L of the plan's cases, of ship 1.
func theLine(minutes int) ShipSeen {
	return jumpLine(minutes, 1, stockRange, stockDrive())
}

// boosterLine is L with a booster of size 5.
func boosterLine(minutes int) ShipSeen {
	return jumpLine(minutes, 1, 43.952897, stockDrive(), plain(boosterSlot, boosterCode))
}

// stockDrive is the made-up ship's drive.
func stockDrive() FittedModule { return plain(writtenDriveSlot, jumpDriveCode) }

// ownValues are the modified values of an engineered drive.
func ownValues(optimalMass, maxFuel float64) []Modifier {
	return []Modifier{{Label: "Mass", Value: Some(26.0)}, {Label: "FSDOptimalMass", Value: Some(optimalMass)},
		{Label: "MaxFuelPerJump", Value: Some(maxFuel)}}
}

// engineeredDrive is a drive of a code with modified values.
func engineeredDrive(code string, values []Modifier) FittedModule {
	m := plain(writtenDriveSlot, code)
	m.Engineering = Some(Engineering{BlueprintName: Some("FSD_LongRange"), Level: Some(5), Quality: Some(1.0), Modifiers: Some(values)})
	return m
}

// switchedOff returns a module switched off.
func switchedOff(m FittedModule) FittedModule {
	m.On = Some(false)
	return m
}

// jumpAboard returns the events of a login aboard ship 1, whose loadout line
// at minute 1 is line, followed by events.
func jumpAboard(line ShipSeen, events ...Event) []Event {
	return append([]Event{
		login(0, pilot, pilotFID),
		loadedShip(0, pilot, pilotFID, 1000),
		locatedIn(1, "Sol"),
		LoginListsArrived{Stamp: st(1)},
		line,
	}, events...)
}

// driveRoll is a roll on a drive of a code, with the modified values given.
func driveRoll(minutes int, code string, values ...Modifier) ModuleEngineered {
	return ModuleEngineered{Stamp: st(minutes), Slot: writtenDriveSlot, Module: code, Engineering: Engineering{
		BlueprintName: Some("FSD_LongRange"), Level: Some(1), Quality: Some(0.5), Modifiers: Some(values)}}
}

// optimalMassValue is one modified value: the optimal mass.
func optimalMassValue(tonnes float64) Modifier {
	return Modifier{Label: "FSDOptimalMass", Value: Some(tonnes)}
}

// jumpShip asks a Tracker for JumpShip, of the ship flown or of the ship of
// an id, and fails the test on an error.
func jumpShip(t *testing.T, tr *Tracker, id ...ShipID) JumpShipView {
	t.Helper()
	var asked Opt[ShipID]
	if len(id) > 0 {
		asked = Some(id[0])
	}
	v, err := tr.JumpShip(t.Context(), asked)
	if err != nil {
		t.Fatalf("JumpShip(%v): %v", id, err)
	}
	return v
}

// driveRowOf is the table's row of a drive's code.
func driveRowOf(t *testing.T, code string) JumpDrive {
	t.Helper()
	row, ok := gamedata.FrameShiftDriveByCode(code)
	if !ok {
		t.Fatalf("the table lacks the drive %s", code)
	}
	return JumpDrive{Row: Some(row)}
}

// lineFigures are the figures of L: what each case changes is set on them.
func lineFigures(t *testing.T) JumpFigures {
	t.Helper()
	return JumpFigures{
		AsOf: at(1), Drive: driveRowOf(t, jumpDriveCode),
		UnladenMass: jumpKnown(400), MainTank: jumpKnown(32),
		OptimalMass: jumpKnown(stockMass), MaxFuelPerJump: jumpKnown(5.2), MaxFuelFromTable: true,
		BoosterBonus: jumpKnown(0), FuelScoop: Some(false),
	}
}

// rounded returns figures with the optimal mass rounded to a kilogram, which
// the eight digits of a line's jump range tell.
func rounded(f JumpFigures) JumpFigures {
	f.OptimalMass.Value.Value = math.Round(f.OptimalMass.Value.Value*1000) / 1000
	return f
}

// checkFigures fails the test when figures are not those wanted.
func checkFigures(t *testing.T, got, want JumpFigures) {
	t.Helper()
	if rounded(got) != want {
		t.Errorf("figures\n got %+v\nwant %+v", rounded(got), want)
	}
}

// TestJumpFigures holds the figures of the ship flown to what each line leaves
// known, through the State after the last event and through the Tracker.
func TestJumpFigures(t *testing.T) {
	bought := func(minutes int, slot, code string) ModuleBought {
		return ModuleBought{Stamp: st(minutes), Slot: slot, BuyItem: "$" + code + "_name;", ShipID: Some(ShipID(1))}
	}
	retrieved := func(e StoredEngineering) ModuleRetrieved {
		return ModuleRetrieved{Stamp: st(10), Slot: writtenDriveSlot, RetrievedItem: "$" + otherDriveCode + "_name;", ShipID: Some(ShipID(1)), Engineering: e}
	}
	changed := jumpUnknown(JumpChangedSinceLoadout)
	notGiven := jumpUnknown(JumpNotGivenByLoadout)
	notInTable := jumpUnknown(JumpNotInTable)
	// Each want sets, on the figures of L, what the case changes.
	stays := func(*testing.T, *JumpFigures) {}
	changedAt := func(minutes int, more ...func(*testing.T, *JumpFigures)) func(*testing.T, *JumpFigures) {
		return func(t *testing.T, f *JumpFigures) {
			f.ModulesChangedAt = at(minutes)
			for _, m := range more {
				m(t, f)
			}
		}
	}
	own := func(t *testing.T, f *JumpFigures) {
		f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = jumpKnown(1800), jumpKnown(5.72), false
	}
	// otherDrive is another drive in the slot, whose own values are not known.
	otherDrive := func(t *testing.T, f *JumpFigures) {
		f.Drive = driveRowOf(t, otherDriveCode)
		f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = changed, changed, false
	}
	// otherStockDrive is another drive in the slot, known to have no values of
	// its own.
	otherStockDrive := func(t *testing.T, f *JumpFigures) {
		otherDrive(t, f)
		f.MaxFuelPerJump, f.MaxFuelFromTable = jumpKnown(f.Drive.Row.Value.MaxFuelPerJump), true
	}
	noDrive := func(_ *testing.T, f *JumpFigures) {
		f.Drive = JumpDrive{Reason: JumpChangedSinceLoadout}
		f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = changed, changed, false
	}
	booster := func(bonus float64) func(*testing.T, *JumpFigures) {
		return func(_ *testing.T, f *JumpFigures) { f.BoosterBonus = jumpKnown(bonus) }
	}
	without := func(line ShipSeen, clear func(*ShipSeen)) ShipSeen {
		clear(&line)
		return line
	}
	noMass := func(s *ShipSeen) { s.UnladenMass = Opt[float64]{} }
	noRange := func(s *ShipSeen) { s.MaxJumpRange = Opt[float64]{} }
	engineeredLine := func(code string, more ...FittedModule) ShipSeen {
		return jumpLine(1, 1, 9.25, engineeredDrive(code, ownValues(1800, 5.72)), more...)
	}

	cases := []struct {
		name   string
		events []Event
		want   func(*testing.T, *JumpFigures)
	}{
		{"J1_stock_drive", jumpAboard(theLine(1)), stays},
		{"J2_booster", jumpAboard(boosterLine(1)), booster(10.5)},
		{"J3_small_tank", jumpAboard(without(jumpLine(1, 1, 30.144932, stockDrive()), func(s *ShipSeen) { s.FuelMain = Some(4.0) })),
			func(_ *testing.T, f *JumpFigures) { f.MainTank = jumpKnown(4) }},
		{"J4_engineered", jumpAboard(engineeredLine(jumpDriveCode)), own},
		{"J4_engineered_without_a_mass_of_its_own", jumpAboard(jumpLine(1, 1, 34.735354,
			engineeredDrive(jumpDriveCode, []Modifier{{Label: "MaxFuelPerJump", Value: Some(5.72)}}))),
			// The optimal mass is worked out with the drive's own maximum fuel.
			func(_ *testing.T, f *JumpFigures) { f.MaxFuelPerJump, f.MaxFuelFromTable = jumpKnown(5.72), false }},
		{"J5_roll_with_the_mass", jumpAboard(theLine(1), driveRoll(10, jumpDriveCode, optimalMassValue(1500))),
			changedAt(10, func(_ *testing.T, f *JumpFigures) { f.OptimalMass = jumpKnown(1500) })},
		{"J5_two_rolls", jumpAboard(theLine(1), driveRoll(10, jumpDriveCode, optimalMassValue(1500)), driveRoll(11, jumpDriveCode, ownValues(1600, 5.5)...)),
			changedAt(11, func(_ *testing.T, f *JumpFigures) {
				f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = jumpKnown(1600), jumpKnown(5.5), false
			})},
		{"J6_roll_without_the_mass", jumpAboard(theLine(1), driveRoll(10, jumpDriveCode, Modifier{Label: "Mass", Value: Some(30.0)})),
			changedAt(10, func(_ *testing.T, f *JumpFigures) { f.OptimalMass = changed })},
		{"J7_another_drive_bought", jumpAboard(theLine(1), bought(10, writtenDriveSlot, otherDriveCode)), changedAt(10, otherDrive)},
		{"J7_the_same_kind_bought", jumpAboard(theLine(1), bought(10, writtenDriveSlot, jumpDriveCode)),
			changedAt(10, func(_ *testing.T, f *JumpFigures) {
				f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = changed, changed, false
			})},
		{"J8_bought_and_rolled", jumpAboard(theLine(1), bought(10, writtenDriveSlot, otherDriveCode), driveRoll(11, otherDriveCode, optimalMassValue(1500))),
			changedAt(11, otherStockDrive, func(_ *testing.T, f *JumpFigures) { f.OptimalMass = jumpKnown(1500) })},
		{"J9_retrieved_with_a_blueprint", jumpAboard(theLine(1), retrieved(StoredEngineering{Blueprint: Some("FSD_LongRange"), Level: Some(5), Quality: Some(1.0)})),
			changedAt(10, otherDrive)},
		{"J10_retrieved_without_a_blueprint", jumpAboard(theLine(1), retrieved(StoredEngineering{})), changedAt(10, otherStockDrive)},
		{"J11_stored_with_a_replacement", jumpAboard(theLine(1), ModuleStored{Stamp: st(10), Slot: writtenDriveSlot,
			StoredItem: "$" + jumpDriveCode + "_name;", ReplacementItem: Some("$" + otherDriveCode + "_name;")}), changedAt(10, otherStockDrive)},
		{"J12_sold", jumpAboard(theLine(1), ModuleSold{Stamp: st(10), Slot: writtenDriveSlot}), changedAt(10, noDrive)},
		{"J12_stored", jumpAboard(theLine(1), ModuleStored{Stamp: st(10), Slot: writtenDriveSlot, StoredItem: jumpDriveCode}), changedAt(10, noDrive)},
		{"J12_mass_stored", jumpAboard(theLine(1), ModulesStored{Stamp: st(10), Items: []MassStoredModule{{Slot: writtenDriveSlot, Name: jumpDriveCode}}}),
			changedAt(10, noDrive)},
		{"J13_booster_bought", jumpAboard(theLine(1), bought(10, boosterSlot, boosterCode)), changedAt(10, booster(10.5))},
		{"J14_booster_sold", jumpAboard(boosterLine(1), ModuleSold{Stamp: st(10), Slot: boosterSlot}), changedAt(10)},
		{"J15_swap_of_two_other_slots", jumpAboard(theLine(1), ModulesSwapped{Stamp: st(10), FromSlot: "Slot01_Size2", ToSlot: "Slot02_Size2", ToItem: Some(EmptyItem)}),
			changedAt(10)},
		{"J15_swap_of_the_booster", jumpAboard(boosterLine(1), ModulesSwapped{Stamp: st(10), FromSlot: boosterSlot, ToSlot: "Slot01_Size2"}),
			changedAt(10, booster(10.5))},
		{"J16_the_next_loadout_line", jumpAboard(theLine(1), bought(10, writtenDriveSlot, otherDriveCode),
			jumpLine(12, 1, 9.25, engineeredDrive(otherDriveCode, ownValues(900, 3.5)), plain(boosterSlot, boosterCode))),
			func(t *testing.T, f *JumpFigures) {
				f.AsOf, f.Drive = at(12), driveRowOf(t, otherDriveCode)
				f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable, f.BoosterBonus = jumpKnown(900), jumpKnown(3.5), false, jumpKnown(10.5)
			}},
		{"J16_the_next_loadout_line_of_a_stock_drive", jumpAboard(theLine(1), driveRoll(10, jumpDriveCode, optimalMassValue(1500)), theLine(12)),
			func(_ *testing.T, f *JumpFigures) { f.AsOf = at(12) }},
		{"J20_booster_switched_off", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), switchedOff(plain(boosterSlot, boosterCode)))), stays},
		{"J20_switched_off_and_moved", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), switchedOff(plain(boosterSlot, boosterCode))),
			ModulesSwapped{Stamp: st(10), FromSlot: boosterSlot, ToSlot: "Slot01_Size2"}), changedAt(10)},
		{"J20_switched_off_and_replaced", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), switchedOff(plain(boosterSlot, boosterCode))),
			bought(10, boosterSlot, "int_guardianfsdbooster_size1")), changedAt(10, booster(4))},
		{"J21_drive_not_in_the_table", jumpAboard(jumpLine(1, 1, stockRange, plain(writtenDriveSlot, unknownDrive))),
			func(_ *testing.T, f *JumpFigures) {
				f.Drive = JumpDrive{Reason: JumpNotInTable}
				f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = notInTable, notInTable, false
			}},
		{"J21_engineered", jumpAboard(engineeredLine(unknownDrive)),
			func(t *testing.T, f *JumpFigures) {
				own(t, f)
				f.Drive = JumpDrive{Reason: JumpNotInTable}
			}},
		{"J22_booster_not_in_the_table", jumpAboard(jumpLine(1, 1, 43.952897, stockDrive(), plain(boosterSlot, unknownBooster))),
			func(_ *testing.T, f *JumpFigures) { f.OptimalMass, f.BoosterBonus = notInTable, notInTable }},
		{"J22_engineered", jumpAboard(engineeredLine(jumpDriveCode, plain(boosterSlot, unknownBooster))),
			func(t *testing.T, f *JumpFigures) {
				own(t, f)
				f.BoosterBonus = notInTable
			}},
		{"J23_no_unladen_mass", jumpAboard(without(theLine(1), noMass)),
			func(_ *testing.T, f *JumpFigures) { f.UnladenMass, f.OptimalMass = notGiven, notGiven }},
		{"J23_no_unladen_mass_engineered", jumpAboard(without(engineeredLine(jumpDriveCode), noMass)),
			func(t *testing.T, f *JumpFigures) {
				own(t, f)
				f.UnladenMass = notGiven
			}},
		{"J23_no_main_tank", jumpAboard(without(theLine(1), func(s *ShipSeen) { s.FuelMain = Opt[float64]{} })),
			func(_ *testing.T, f *JumpFigures) { f.MainTank, f.OptimalMass = notGiven, notGiven }},
		{"J23_a_main_tank_of_0", jumpAboard(without(theLine(1), func(s *ShipSeen) { s.FuelMain = Some(0.0) })),
			func(_ *testing.T, f *JumpFigures) { f.MainTank, f.OptimalMass = notGiven, notGiven }},
		{"J23_no_jump_range", jumpAboard(without(theLine(1), noRange)), func(_ *testing.T, f *JumpFigures) { f.OptimalMass = notGiven }},
		{"J23_no_jump_range_engineered", jumpAboard(without(engineeredLine(jumpDriveCode), noRange)), own},
		{"J23_a_range_the_booster_alone_reaches", jumpAboard(jumpLine(1, 1, 10.5, stockDrive(), plain(boosterSlot, boosterCode))),
			func(_ *testing.T, f *JumpFigures) { f.OptimalMass, f.BoosterBonus = notGiven, jumpKnown(10.5) }},
		{"J23_a_range_the_booster_alone_reaches_engineered", jumpAboard(without(engineeredLine(jumpDriveCode, plain(boosterSlot, boosterCode)),
			func(s *ShipSeen) { s.MaxJumpRange = Some(10.5) })),
			func(t *testing.T, f *JumpFigures) {
				own(t, f)
				f.BoosterBonus = jumpKnown(10.5)
			}},
		// A line that lists no drive gives none, also after another module
		// changed.
		{"no_drive_on_the_line", jumpAboard(jumpLine(1, 1, stockRange, plain("Radar", "int_sensors_size2_class1")), bought(10, boosterSlot, boosterCode)),
			changedAt(10, booster(10.5), func(_ *testing.T, f *JumpFigures) {
				f.Drive = JumpDrive{Reason: JumpNotGivenByLoadout}
				f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = notGiven, notGiven, false
			})},
		// A maximum fuel of the drive's own that cannot be read is not taken
		// for the stock one.
		{"own_maximum_fuel_not_a_number", jumpAboard(jumpLine(1, 1, stockRange, engineeredDrive(jumpDriveCode, []Modifier{{Label: "MaxFuelPerJump", ValueStr: Some("made up")}}))),
			func(_ *testing.T, f *JumpFigures) {
				f.OptimalMass, f.MaxFuelPerJump, f.MaxFuelFromTable = notGiven, notGiven, false
			}},
		// Two lines can write the slot and the label in different capitals.
		{"other_capitals", jumpAboard(theLine(1), ModuleEngineered{Stamp: st(10), Slot: "frameshiftdrive", Module: "Int_Hyperdrive_Overcharge_Size5_Class5",
			Engineering: Engineering{Modifiers: Some([]Modifier{{Label: "fsdoptimalmass", Value: Some(1500.0)}})}}),
			changedAt(10, func(_ *testing.T, f *JumpFigures) { f.OptimalMass = jumpKnown(1500) })},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := lineFigures(t)
			c.want(t, &want)
			got, ok := applied(c.events...).JumpFiguresOf(1)
			if !ok {
				t.Fatal("the State holds no loadout of ship 1")
			}
			checkFigures(t, got, want)
			v := jumpShip(t, track(source(file(0, c.events...))))
			if v.Whose != TheShipFlown || v.Ship.ID != Some(ShipID(1)) || v.Ship.Name != Some("Made Up") {
				t.Errorf("whose %v, ship %+v; want ship 1, flown", v.Whose, v.Ship)
			}
			if v.Figures != got {
				t.Errorf("JumpShip gives\n%+v\nwant what the State gives\n%+v", v.Figures, got)
			}
		})
	}
	t.Run("none_held", func(t *testing.T) {
		if f, ok := applied(jumpAboard(theLine(1))...).JumpFiguresOf(9); ok || f != (JumpFigures{}) {
			t.Errorf("a ship no line gave a loadout for: %+v, %v; want none", f, ok)
		}
		if _, ok := NewState().JumpFiguresOf(1); ok {
			t.Error("a State with no commander gave figures")
		}
	})
}

// TestJumpShipSwitched checks the ship flown after a switch: J17 and J18.
func TestJumpShipSwitched(t *testing.T) {
	eagle := jumpLine(6, 2, 9.25, engineeredDrive(otherDriveCode, ownValues(900, 3.5)))
	away := []Event{swapTo(5, "eagle", 2), eagle}
	t.Run("J17_and_back", func(t *testing.T) {
		want := lineFigures(t)
		want.AsOf, want.Drive = at(6), driveRowOf(t, otherDriveCode)
		want.OptimalMass, want.MaxFuelPerJump, want.MaxFuelFromTable = jumpKnown(900), jumpKnown(3.5), false
		there := jumpAboard(theLine(1), away...)
		v := jumpShip(t, track(source(file(0, there...))))
		if v.Ship.ID != Some(ShipID(2)) {
			t.Errorf("ship %+v, want ship 2", v.Ship)
		}
		checkFigures(t, v.Figures, want)
		// A roll on ship 2 leaves ship 1 as it was.
		back := append(there, driveRoll(7, otherDriveCode, optimalMassValue(950)), swapTo(8, "sidewinder", 1))
		v = jumpShip(t, track(source(file(0, back...))))
		if v.Ship.ID != Some(ShipID(1)) {
			t.Errorf("ship %+v, want ship 1", v.Ship)
		}
		checkFigures(t, v.Figures, lineFigures(t))
	})
	t.Run("J18_no_loadout_line", func(t *testing.T) {
		v := jumpShip(t, track(source(file(0, jumpAboard(theLine(1), away[0])...))))
		if v.Whose != TheShipFlown || v.Ship.Known != KnownYes || v.Ship.ID != Some(ShipID(2)) || v.Ship.TypeCode != "eagle" {
			t.Errorf("whose %v, ship %+v; want ship 2, flown", v.Whose, v.Ship)
		}
		if v.Figures != noFigures(JumpNotWrittenYet) {
			t.Errorf("figures %+v, want every one not written yet", v.Figures)
		}
		if v.Hold != (JumpHold{Reason: JumpNotWrittenYet}) {
			t.Errorf("hold %+v, want not written yet", v.Hold)
		}
	})
}

// noFigures are the figures of a ship whose loadout is not held, written out.
func noFigures(why JumpReason) JumpFigures {
	return JumpFigures{Drive: JumpDrive{Reason: why},
		UnladenMass: JumpFigure{Reason: why}, MainTank: JumpFigure{Reason: why}, OptimalMass: JumpFigure{Reason: why},
		MaxFuelPerJump: JumpFigure{Reason: why}, BoosterBonus: JumpFigure{Reason: why}}
}

// jumpHangar returns the files of a commander whose ship 1 has the line L,
// with a roll after it, in an older file, and is then stored for the Cobra,
// which the newest file's login is aboard. The Type-6, ship 4, is stored with
// no loadout line.
func jumpHangar() []*fakeFile {
	m := dayStart(hangarDay)
	sidewinder := theLine(m + 1)
	return []*fakeFile{
		file(hangarDay,
			login(m, pilot, pilotFID), loadedShip(m, pilot, pilotFID, 1000), locatedDocked(m+1, "Sol", lincoln, "Orbis"),
			LoginListsArrived{Stamp: st(m + 1)}, sidewinder, cargoLine(m+1, CargoVesselShip, painite),
			driveRoll(m+3, jumpDriveCode, optimalMassValue(1500)),
			shipList(m+4, []ListedShip{cobraHere()}, type6At("Alpha Centauri", huttonMarket)),
			swapTo(m+5, "cobramkiii", flownCobra), cobraSeen(m+6), GameClosed{Stamp: st(m + 8)}),
		file(0,
			login(0, pilot, pilotFID), loadedCobra(0), locatedDocked(1, "Sol", lincoln, "Orbis"),
			LoginListsArrived{Stamp: st(1)}, cobraSeen(1), cargoLine(1, CargoVesselShip, gold)),
	}
}

// TestJumpShipByID checks the view of a ship named by its id: J19, J24, J25
// and J26.
func TestJumpShipByID(t *testing.T) {
	folder := func() *fakeSource {
		src := source(jumpHangar()...)
		src.cargo = cargoFile(5, CargoVesselShip, gold, painite)
		return src
	}
	// stored checks everything the view of ship 1, stored, says, whatever state
	// Cargo.json is in: nothing of it is the stored ship's.
	stored := func(t *testing.T, folder func() *fakeSource) {
		t.Helper()
		want := lineFigures(t)
		want.AsOf, want.ModulesChangedAt, want.OptimalMass = at(hangarMinute(1)), at(hangarMinute(3)), jumpKnown(1500)
		for _, state := range []SideState{SideAbsent, SidePresent, SideNotReady, SideUnusable} {
			src := folder()
			if state != SidePresent {
				src.cargo = SideFile[CargoFile]{State: state}
			}
			v := jumpShip(t, track(src), storedSidewinder)
			if v.Whose != ShipInStorage || v.Ship.ID != Some(storedSidewinder) || v.Ship.Name != Some("Made Up") {
				t.Errorf("Cargo.json %v: whose %v, ship %+v; want ship 1 in storage", state, v.Whose, v.Ship)
			}
			checkFigures(t, v.Figures, want)
			if v.Hold != (JumpHold{Reason: JumpShipNotFlown}) {
				t.Errorf("Cargo.json %v: hold %+v, want not known because the ship is not flown", state, v.Hold)
			}
			if len(v.Warnings) != 0 {
				t.Errorf("Cargo.json %v: warnings %v, want none", state, v.Warnings)
			}
		}
	}
	t.Run("J19_in_storage", func(t *testing.T) { stored(t, folder) })
	t.Run("J19_in_transit", func(t *testing.T) {
		inTransit := func() *fakeSource {
			files := jumpHangar()
			files[1].events = append(files[1].events,
				ShipTransferStarted{Stamp: st(4), ShipID: storedSidewinder, TransferTime: Some(tenDays), MarketID: Some(huttonMarket)})
			src := source(files...)
			src.cargo = cargoFile(5, CargoVesselShip, gold, painite)
			return src
		}
		if !shipOf(t, storedShipsFrom(t, track(inTransit())).StoredShips, storedSidewinder).Place.InTransit {
			t.Fatal("ship 1 is not in transit; the case shows nothing")
		}
		stored(t, inTransit)
	})
	t.Run("J24_no_ship_of_the_players", func(t *testing.T) {
		for _, c := range []struct {
			name  string
			src   *fakeSource
			id    ShipID
			whose WhoseShip
		}{
			{"not_the_players", folder(), notAShip, NotThePlayersShip},
			{"an_id_of_0_is_an_id", folder(), 0, NotThePlayersShip},
			{"cannot_be_told", source(file(0, jumpAboard(theLine(1))...)), notAShip, ShipCannotBeTold},
		} {
			c.src.cargo = SideFile[CargoFile]{State: SideNotReady}
			v := jumpShip(t, track(c.src), c.id)
			if v.Whose != c.whose || v.Ship != (ShipIdentity{}) || v.Figures != (JumpFigures{}) || v.Hold != (JumpHold{}) || len(v.Warnings) != 0 {
				t.Errorf("%s: %+v; want %v, with no ship, no figure and no warning", c.name, v, c.whose)
			}
			if v.TakenAt.IsZero() {
				t.Errorf("%s: no Meta", c.name)
			}
		}
	})
	t.Run("J25_no_loadout_line", func(t *testing.T) {
		// The Type-6, stored, has no loadout line in any file; and then one
		// past the look-back.
		past := file(-200, login(dayStart(-200), pilot, pilotFID),
			GameLoaded{Stamp: st(dayStart(-200)), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Type6"), ShipID: Some(remoteType6), Credits: 1},
			jumpLine(dayStart(-200)+1, remoteType6, stockRange, stockDrive()))
		for _, c := range []struct {
			files []*fakeFile
			why   JumpReason
		}{
			{jumpHangar(), JumpNoLoadout},
			{append([]*fakeFile{past}, jumpHangar()...), JumpNoLoadoutInLookBack},
		} {
			v := jumpShip(t, track(source(c.files...)), remoteType6)
			if v.Whose != ShipInStorage || v.Ship.TypeName != "Type-6 Transporter" || v.Figures != noFigures(c.why) || v.Hold.Reason != JumpShipNotFlown {
				t.Errorf("%+v; want the Type-6 with every figure %q", v, c.why)
			}
		}
	})
	t.Run("J26_the_ship_flown", func(t *testing.T) {
		for _, src := range []func() *fakeSource{folder, func() *fakeSource { return source(jumpHangar()...) }} {
			none, byID := jumpShip(t, track(src())), jumpShip(t, track(src()), flownCobra)
			if none.Whose != TheShipFlown || none.Ship.ID != Some(flownCobra) || !none.Hold.Tonnes.Given {
				t.Fatalf("with no id: %+v; want the Cobra with its hold", none)
			}
			if !reflect.DeepEqual(jumpParts(byID), jumpParts(none)) {
				t.Errorf("by its id\n got %+v\nwant %+v, as with none", jumpParts(byID), jumpParts(none))
			}
		}
	})
}

// jumpParts is a view without its read counts, which tell what was asked
// before.
func jumpParts(v JumpShipView) JumpShipView {
	v.Counts = ReadCounts{}
	return v
}

// TestJumpShipNoLoadoutLine checks J25 for the ship flown: with no loadout
// line in any file, and with the only one past the look-back.
func TestJumpShipNoLoadoutLine(t *testing.T) {
	noLine := func() []Event {
		return []Event{login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000), LoginListsArrived{Stamp: st(1)},
			cargoLine(1, CargoVesselShip, gold)}
	}
	past := file(-200, login(dayStart(-200), pilot, pilotFID), loadedShip(dayStart(-200), pilot, pilotFID, 1), theLine(dayStart(-200)+1))
	for _, c := range []struct {
		files []*fakeFile
		why   JumpReason
	}{
		{[]*fakeFile{file(0, noLine()...)}, JumpNoLoadout},
		{[]*fakeFile{past, file(0, noLine()...)}, JumpNoLoadoutInLookBack},
	} {
		v := jumpShip(t, track(source(c.files...)))
		if v.Whose != TheShipFlown || v.Ship.ID != Some(ShipID(1)) || v.Figures != noFigures(c.why) {
			t.Errorf("%+v; want ship 1 with every figure %q", v, c.why)
		}
		if v.Hold != (JumpHold{Tonnes: Some(2), AsOf: at(1)}) {
			t.Errorf("hold %+v, want the line's 2 t", v.Hold)
		}
	}
	// With no ship known at all, the hold has the reason of the rest.
	v := jumpShip(t, track(source(file(0))))
	if v.Ship.Known != NotInJournals || v.Figures != noFigures(JumpNoLoadout) || v.Hold != (JumpHold{Reason: JumpNoLoadout}) {
		t.Errorf("no login: %+v; want nothing known, for one reason", v)
	}
}

func TestJumpShipFuelScoop(t *testing.T) {
	const noSuchModule = "int_madeup_size2_class1"
	cases := []struct {
		name   string
		events []Event
		want   Opt[bool]
	}{
		{"fitted", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), plain("Slot02_Size4", scoopCode))), Some(true)},
		{"fitted_beside_a_module_not_in_the_table", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), plain("Slot04_Size2", noSuchModule), plain("Slot02_Size4", scoopCode))), Some(true)},
		{"none", jumpAboard(theLine(1)), Some(false)},
		{"a_cosmetic_module_not_in_the_table", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), plain("PaintJob", "paintjob_made_up"))), Some(false)},
		{"a_module_not_in_the_table", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), plain("Slot04_Size2", noSuchModule))), Opt[bool]{}},
		{"no_module_listed", jumpAboard(ShipSeen{Stamp: st(1), TypeCode: "sidewinder", ShipID: 1}), Opt[bool]{}},
		{"bought", jumpAboard(theLine(1), ModuleBought{Stamp: st(10), Slot: "Slot02_Size4", BuyItem: scoopCode}), Some(true)},
		{"sold", jumpAboard(jumpLine(1, 1, stockRange, stockDrive(), plain("Slot02_Size4", scoopCode)), ModuleSold{Stamp: st(10), Slot: "Slot02_Size4"}), Some(false)},
	}
	if _, ok := gamedata.ModuleByCode(noSuchModule); ok {
		t.Fatalf("the module table holds %s; the cases show nothing", noSuchModule)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := jumpShip(t, track(source(file(0, c.events...)))).Figures.FuelScoop; got != c.want {
				t.Errorf("fuel scoop %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestJumpShipHold(t *testing.T) {
	sixteen := CargoItem{Name: "gold", Count: 16}
	ask := func(t *testing.T, f SideFile[CargoFile], events ...Event) JumpShipView {
		t.Helper()
		src := source(file(0, jumpAboard(theLine(1), events...)...))
		src.cargo = f
		v := jumpShip(t, track(src))
		if src.cargoCalls != 1 || src.statusCalls+src.modulePowerCalls+src.routeCalls+src.marketCalls != 0 {
			t.Errorf("side files read: cargo %d, others %d; want Cargo.json once and no other", src.cargoCalls,
				src.statusCalls+src.modulePowerCalls+src.routeCalls+src.marketCalls)
		}
		return v
	}
	t.Run("the_file", func(t *testing.T) {
		if v := ask(t, cargoFile(5, CargoVesselShip, sixteen)); v.Hold != (JumpHold{Tonnes: Some(16), AsOf: at(5)}) {
			t.Errorf("hold %+v, want 16 t as of the file", v.Hold)
		}
	})
	t.Run("an_empty_hold", func(t *testing.T) {
		if v := ask(t, cargoFile(5, CargoVesselShip)); v.Hold != (JumpHold{Tonnes: Some(0), AsOf: at(5)}) {
			t.Errorf("hold %+v, want 0 t, known", v.Hold)
		}
	})
	t.Run("a_line", func(t *testing.T) {
		if v := ask(t, SideFile[CargoFile]{}, cargoLine(3, CargoVesselShip, sixteen)); v.Hold != (JumpHold{Tonnes: Some(16), AsOf: at(3)}) {
			t.Errorf("hold %+v, want 16 t as of the line", v.Hold)
		}
	})
	t.Run("neither", func(t *testing.T) {
		if v := ask(t, SideFile[CargoFile]{}, cargoChanged(3)); v.Hold != (JumpHold{Reason: JumpNotWrittenYet}) {
			t.Errorf("hold %+v, want not written yet", v.Hold)
		}
	})
	t.Run("the_srvs_file", func(t *testing.T) {
		v := ask(t, cargoFile(5, CargoVesselSRV, sixteen), cargoLine(3, CargoVesselShip, gold))
		if v.Hold != (JumpHold{Tonnes: Some(2), AsOf: at(3)}) || !slices.Contains(v.Warnings, Warning{Kind: WarnCargoFileOfTheSRV}) {
			t.Errorf("hold %+v, warnings %v; want the ship's 2 t and a warning", v.Hold, v.Warnings)
		}
	})
}

// TestJumpShipIsTheSameWhateverWasAskedBefore asks JumpShip first, and after
// questions that read further back, over folders whose older files hold more
// than the newest needs.
func TestJumpShipIsTheSameWhateverWasAskedBefore(t *testing.T) {
	// newest is a login aboard the ship of the line L, whose cargo lines do not
	// list the hold; older lists it.
	newest := func() *fakeFile { return file(0, jumpAboard(theLine(1), cargoChanged(1))...) }
	older := func() *fakeFile {
		m := dayStart(-2)
		return file(-2, append(aboardFrom(m), cargoLine(m+1, CargoVesselShip, painite))...)
	}
	// boarded is a login on foot, whose cargo line comes before the line that
	// names the ship, with a Cargo.json between the two.
	boarded := func() *fakeSource {
		src := source(older(), file(0, append(onFootLogin(0, "Sol"), cargoLine(1, CargoVesselShip, gold), theLine(5))...))
		src.cargo = cargoFile(3, CargoVesselShip, gold, painite)
		return src
	}
	folders := map[string]func() *fakeSource{
		"a hangar":              func() *fakeSource { return source(jumpHangar()...) },
		"a hold listed earlier": func() *fakeSource { return source(older(), newest()) },
		"a file between":        boarded,
	}
	before := map[string]func(t *testing.T, tr *Tracker){
		"status":       func(t *testing.T, tr *Tracker) { status(t, tr) },
		"cargo":        func(t *testing.T, tr *Tracker) { askCargo(t, tr) },
		"stored ships": func(t *testing.T, tr *Tracker) { storedShipsFrom(t, tr) },
		"another ship": func(t *testing.T, tr *Tracker) { jumpShip(t, tr, notAShip) },
		"no id":        func(t *testing.T, tr *Tracker) { jumpShip(t, tr) },
	}
	for folder, src := range folders {
		for _, id := range [][]ShipID{nil, {storedSidewinder}, {flownCobra}, {notAShip}} {
			first := jumpParts(jumpShip(t, track(src()), id...))
			for name, ask := range before {
				tr := track(src())
				ask(t, tr)
				if got := jumpParts(jumpShip(t, tr, id...)); !reflect.DeepEqual(got, first) {
					t.Errorf("%s, ship %v after %s:\n%+v\nwant\n%+v, as when asked first", folder, id, name, got, first)
				}
			}
		}
	}
	if v := jumpShip(t, track(folders["a hold listed earlier"]())); v.Hold.Tonnes != Some(1) {
		t.Errorf("hold %+v, want the older file's tonne", v.Hold)
	}
	// A newest file that holds all it needs is read alone.
	src := source(jumpHangar()[0], file(0, jumpAboard(theLine(1), cargoLine(1, CargoVesselShip, gold))...))
	if v := jumpShip(t, track(src)); src.olderCalls != 0 || v.Hold.Tonnes != Some(2) {
		t.Errorf("%d older files asked for, hold %+v; want none and the line's 2 t", src.olderCalls, v.Hold)
	}
}

// TestJumpShipWarnsOfANewerGame checks the warning of a newer game, which the
// reflection over the questions that take a context alone does not reach.
func TestJumpShipWarnsOfANewerGame(t *testing.T) {
	for _, c := range []struct {
		version string
		want    int
	}{{"4.6.0.0", 1}, {gamedata.CheckedGameVersion, 0}} {
		for _, id := range [][]ShipID{nil, {flownCobra}, {storedSidewinder}, {notAShip}} {
			files := jumpHangar()
			files[1].header.GameVersion = c.version
			if got := newerGameWarnings(t, jumpShip(t, track(source(files...)), id...).Warnings); got != c.want {
				t.Errorf("ship %v of a newest file of version %s: %d warnings of a newer game, want %d", id, c.version, got, c.want)
			}
		}
	}
}

func TestAllJumpReasons(t *testing.T) {
	want := []JumpReason{"no_loadout", "no_loadout_in_look_back", "not_written_yet", "changed_since_loadout",
		"not_given_by_loadout", "not_in_table", "ship_not_flown"}
	got := AllJumpReasons()
	if !slices.Equal(got, want) {
		t.Errorf("reasons %v, want each once: %v", got, want)
	}
	got[0] = "changed"
	if AllJumpReasons()[0] != JumpNoLoadout {
		t.Error("a change to the list reached the next one")
	}
	// Each cause has a reason of its own in the list.
	seen := map[JumpReason]string{}
	for _, k := range []Known{NotInJournals, BeyondLookBack, NotWrittenYet} {
		r := jumpReasonOf(k)
		if other, dup := seen[r]; dup || !slices.Contains(want, r) {
			t.Errorf("%v gives %q, which %s gives too, or no list holds", k, r, other)
		}
		seen[r] = fmt.Sprint(k)
	}
}

func TestJumpShipEndsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := track(source(file(0, jumpAboard(theLine(1))...))).JumpShip(ctx, Opt[ShipID]{}); err == nil {
		t.Error("a question whose context has ended gave no error")
	}
}
