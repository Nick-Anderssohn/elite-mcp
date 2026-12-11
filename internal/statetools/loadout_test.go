package statetools_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestShipLoadoutBuildsOutput checks that ship_loadout maps a view to the
// answer it specifies: every module by its name, class and rating with its
// code; the cosmetic slots counted and left out; the modified values only
// of the modules asked for; the engineering filter; an unknown code shown
// with a warning; each blueprint's English name beside the journal's, and a
// blueprint in no table shown with a warning; and the figures and power
// with what makes them old.
func TestShipLoadoutBuildsOutput(t *testing.T) {
	t.Run("all_modules", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{})

		ship, _ := got["ship"].(map[string]any)
		if ship["type"] != "Asp Explorer" || ship["type_code"] != "asp" || ship["name"] != "Example Wanderer" || ship["ident"] != "EX-02" || ship["id"] != 3.0 {
			t.Errorf("ship = %v, want the view's", got["ship"])
		}
		for field, want := range map[string]any{
			"loadout_as_of": timestamp(loadoutAt), "max_jump_range_ly": 41.25, "unladen_mass_t": 350.5,
			"cargo_capacity_t": 16.0, "fuel_capacity_t": 32.0, "fuel_reserve_t": 0.63, "cosmetic_slots_left_out": 2.0,
		} {
			if got[field] != want {
				t.Errorf("%s = %v, want %v", field, got[field], want)
			}
		}
		if _, ok := got["modules_changed_at"]; ok {
			t.Errorf("modules_changed_at = %v; no module changed after the loadout", got["modules_changed_at"])
		}

		rows := rowsOf(t, got, "modules")
		if slots := fieldsOf(rows, "slot"); !reflect.DeepEqual(slots, []any{"FrameShiftDrive", "PowerPlant", "MediumHardpoint1", "MediumHardpoint2", "Slot01_Size6"}) {
			t.Errorf("slots = %v, want every module that is not cosmetic, in the loadout's order", slots)
		}
		fsd := rowWith(t, rows, "slot", "FrameShiftDrive")
		want := map[string]any{
			"slot": "FrameShiftDrive", "slot_kind": "core_internal", "name": "Frame Shift Drive", "class": 5.0, "rating": "A",
			"code": "int_hyperdrive_size5_class5", "on": true, "priority": 0.0, "power_mw": 0.45,
			"engineer": "Felicity Farseer", "blueprint": "FSD_LongRange", "blueprint_name": "Increased FSD Range",
			"grade": 5.0, "grade_progress_percent": 20.0,
			"experimental_effect": "Mass Manager", "experimental_effect_code": "special_fsd_heavy",
		}
		if !reflect.DeepEqual(fsd, want) {
			t.Errorf("the drive's row =\n%v\nwant\n%v", fsd, want)
		}
		laser := rowWith(t, rows, "slot", "MediumHardpoint1")
		if laser["name"] != "Pulse Laser" || laser["mount"] != "gimballed" || laser["class"] != 2.0 || laser["slot_kind"] != "hardpoint" || laser["priority"] != 2.0 {
			t.Errorf("the laser's row = %v, want a gimballed class 2 pulse laser in a hardpoint at priority 2", laser)
		}
		if _, ok := laser["rating"]; ok {
			t.Errorf("the laser's row has a rating, which its code does not tell: %v", laser)
		}
		plant := rowWith(t, rows, "slot", "PowerPlant")
		for _, field := range []string{"engineer", "blueprint", "blueprint_name", "grade", "grade_progress_percent", "experimental_effect", "experimental_effect_code", "power_mw"} {
			if _, ok := plant[field]; ok {
				t.Errorf("the stock power plant's row has %s: %v", field, plant)
			}
		}
		for _, r := range rows {
			if _, ok := r["modified_values"]; ok {
				t.Errorf("%v has modified_values, and no module was asked for", r["slot"])
			}
		}

		power, _ := got["power"].(map[string]any)
		wantPower := map[string]any{
			"capacity_mw": 15.3, "capacity_source": "table", "draw_mw": 9.7, "draw_retracted_mw": 0.3,
			"draw_as_of": timestamp(drawAt), "draw_is_stale": false,
		}
		if !reflect.DeepEqual(power, wantPower) {
			t.Errorf("power = %v, want %v: the sums rounded to two decimals", power, wantPower)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want none", parts)
		}
	})

	t.Run("asked_modules_have_modified_values", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{"modules": []string{"frame shift drive", "MediumHardpoint2"}})
		rows := rowsOf(t, got, "modules")
		if slots := fieldsOf(rows, "slot"); !reflect.DeepEqual(slots, []any{"FrameShiftDrive", "MediumHardpoint2"}) {
			t.Fatalf("slots = %v, want only the two asked for", slots)
		}
		values, ok := rows[0]["modified_values"].([]any)
		if !ok {
			t.Fatalf("the drive's modified_values = %v, want a list", rows[0]["modified_values"])
		}
		want := []any{
			map[string]any{"label": "Mass", "value": 26.0, "original_value": 20.0, "less_is_good": true},
			map[string]any{"label": "FSDOptimalMass", "value": 1500.5, "original_value": 1050.0, "less_is_good": false},
			map[string]any{"label": "WeaponMode", "value_text": "$WeaponMode_Made_Up;"},
		}
		if !reflect.DeepEqual(values, want) {
			t.Errorf("modified_values =\n%v\nwant\n%v", values, want)
		}
		if plainValues, ok := rows[1]["modified_values"].([]any); !ok || len(plainValues) != 0 {
			t.Errorf("the plain laser's modified_values = %v, want an empty list: it was asked for and has none", rows[1]["modified_values"])
		}
	})

	t.Run("only_engineered", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{"engineering": "engineered"})
		if slots := fieldsOf(rowsOf(t, got, "modules"), "slot"); !reflect.DeepEqual(slots, []any{"FrameShiftDrive", "MediumHardpoint1"}) {
			t.Errorf("slots = %v, want the two engineered modules", slots)
		}
	})

	t.Run("only_not_engineered", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{"engineering": "not_engineered"})
		rows := rowsOf(t, got, "modules")
		if slots := fieldsOf(rows, "slot"); !reflect.DeepEqual(slots, []any{"PowerPlant", "MediumHardpoint2", "Slot01_Size6"}) {
			t.Errorf("slots = %v, want the three modules with no engineering", slots)
		}
		for _, r := range rows {
			for _, field := range []string{"blueprint", "blueprint_name"} {
				if _, ok := r[field]; ok {
					t.Errorf("%v has a %s", r["slot"], field)
				}
			}
		}
	})

	t.Run("cosmetic_slots_are_counted", func(t *testing.T) {
		v := loadoutView()
		v.Loadout.Modules = append(v.Loadout.Modules, fitted("Bobble01", "bobble_made_up", plain()), fitted("ShipName0", "nameplate_explorer01_white", plain()))
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if got["cosmetic_slots_left_out"] != 4.0 {
			t.Errorf("cosmetic_slots_left_out = %v, want 4", got["cosmetic_slots_left_out"])
		}
		for _, r := range rowsOf(t, got, "modules") {
			if r["slot_kind"] == "cosmetic" {
				t.Errorf("the cosmetic slot %v is listed", r["slot"])
			}
		}
		// A cosmetic slot is not found by name either.
		text := errorTextOf(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"PaintJob"}})
		if !strings.Contains(text, `"PaintJob"`) {
			t.Errorf("asking for a cosmetic slot gives %q, want an error that names it", text)
		}
	})

	t.Run("unknown_code_is_shown_with_a_warning", func(t *testing.T) {
		v := loadoutView()
		v.Warnings = []commander.Warning{{Kind: commander.WarnModuleNotInTable, Count: 1}}
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		row := rowWith(t, rowsOf(t, got, "modules"), "slot", "Slot01_Size6")
		if row["code"] != "int_madeup_size6_class5" {
			t.Errorf("the unknown module's code = %v, want the code as it is", row["code"])
		}
		for _, field := range []string{"name", "class", "rating", "mount"} {
			if _, ok := row[field]; ok {
				t.Errorf("the unknown module's row has %s, which no table gave: %v", field, row)
			}
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "1 module has a code the server's tables do not know") {
			t.Errorf("warnings = %q, want the one about the unknown code", w)
		}
	})

	t.Run("blueprint_has_its_english_name", func(t *testing.T) {
		v := loadoutView()
		// Found by its id: the id wins over a name the table also knows.
		byID := engineered("Weapon_Efficient", 5, 1)
		byID.BlueprintID = commander.Some(commander.BlueprintID(128673694))
		// Found by a per-module name, in other capitals, on a module whose
		// code no table holds: the family's own name.
		perModule := engineered("PULSELASER_EFFICIENT", 2, 0.5)
		v.Loadout.Modules = append(v.Loadout.Modules,
			fitted("Slot02_Size5", "int_hyperdrive_size5_class2", byID),
			fitted("Slot03_Size4", "int_madeup_size4_class1", perModule))
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		rows := rowsOf(t, got, "modules")
		for slot, want := range map[string][2]string{
			// Found by name alone, the blueprint is named for the module
			// it is on, not with its family's name.
			"FrameShiftDrive":  {"FSD_LongRange", "Increased FSD Range"},
			"MediumHardpoint1": {"Weapon_Efficient", "Efficient Pulse Laser"},
			"Slot02_Size5":     {"Weapon_Efficient", "Increased FSD Range"},
			"Slot03_Size4":     {"PULSELASER_EFFICIENT", "Efficient Weapon"},
		} {
			r := rowWith(t, rows, "slot", slot)
			if r["blueprint"] != want[0] || r["blueprint_name"] != want[1] {
				t.Errorf("%s: blueprint, blueprint_name = %v, %v; want %q, %q", slot, r["blueprint"], r["blueprint_name"], want[0], want[1])
			}
		}
		if w := warningsOf(t, got); len(w) != 0 {
			t.Errorf("warnings = %q, want none: every blueprint is in the table", w)
		}
	})

	t.Run("blueprint_in_no_table", func(t *testing.T) {
		v := loadoutView()
		unknown := engineered("Made_Up_Blueprint", 2, 0.5)
		unknown.BlueprintID = commander.Some(commander.BlueprintID(999999999))
		v.Loadout.Modules = append(v.Loadout.Modules,
			fitted("Slot02_Size5", "int_shieldgenerator_size5_class5", unknown),
			fitted("Slot03_Size4", "int_shieldcellbank_size4_class5", engineered("Also_Made_Up", 1, 1)))
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		rows := rowsOf(t, got, "modules")
		r := rowWith(t, rows, "slot", "Slot02_Size5")
		if r["blueprint"] != "Made_Up_Blueprint" || r["grade"] != 2.0 {
			t.Errorf("the row = %v, want the journal's blueprint and grade, as they are", r)
		}
		if _, ok := r["blueprint_name"]; ok {
			t.Errorf("the row has a blueprint_name, which no table gave: %v", r)
		}
		if w := warningsOf(t, got); len(w) != 1 || w[0] != "2 modules have a blueprint the server's blueprints table does not know, "+
			"so they are shown by the journal's name alone, with no blueprint_name." {
			t.Errorf("warnings = %q, want the one about the two blueprints", w)
		}

		// Only the modules listed count: one left out by a name or a
		// filter is not in the warning.
		_, got = answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"Slot02_Size5", "frame shift drive"}})
		if w := warningsOf(t, got); len(w) != 1 || !strings.HasPrefix(w[0], "1 module has a blueprint") {
			t.Errorf("warnings = %q, want the one about the one blueprint listed", w)
		}
		_, got = answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"engineering": "not_engineered"})
		if w := warningsOf(t, got); len(w) != 0 {
			t.Errorf("warnings = %q, want none: no module listed is engineered", w)
		}

		// The warning follows those commander gave.
		v.Warnings = []commander.Warning{{Kind: commander.WarnModuleNotInTable, Count: 1}}
		_, got = answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if w := warningsOf(t, got); len(w) != 2 || !strings.HasPrefix(w[0], "1 module has a code") || !strings.HasPrefix(w[1], "2 modules have a blueprint") {
			t.Errorf("warnings = %q, want commander's, then the one about the blueprints", w)
		}
	})

	t.Run("loadout_not_known", func(t *testing.T) {
		v := loadoutView()
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		v.Power = commander.Power{Capacity: commander.NotWrittenYet, Draw: commander.NotWrittenYet}
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"frame shift drive"}})
		for _, field := range []string{"modules", "loadout_as_of", "max_jump_range_ly", "cosmetic_slots_left_out", "power"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and the loadout is not known: %v", field, got[field])
			}
		}
		if got["ship"] == nil {
			t.Error("the answer lacks the ship, which is known")
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"loadout", "power.capacity_mw", "power.draw_mw"}) {
			t.Errorf("not_known parts = %v, want the loadout and both power figures", parts)
		}
		e := notKnownEntry(t, got, "loadout")
		if !strings.Contains(e["why"].(string), "switched to it") || !strings.Contains(e["how_to_get_it"].(string), "leaves outfitting") {
			t.Errorf("the loadout's entry = %v, want why it is not written and what writes it", e)
		}
	})

	t.Run("ship_not_known", func(t *testing.T) {
		v := loadoutView()
		v.Ship = commander.ShipIdentity{Known: commander.NotInJournals}
		v.Loadout = commander.Loadout{Known: commander.NotInJournals}
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if parts := notKnownParts(t, got); !slices.Equal(parts[:2], []string{"ship", "loadout"}) {
			t.Errorf("not_known parts = %v, want the ship and the loadout first", parts)
		}
	})

	t.Run("figures_older_than_modules", func(t *testing.T) {
		v := loadoutView()
		v.Loadout.ModulesChangedAt = changedAt
		v.Warnings = []commander.Warning{{Kind: commander.WarnFiguresOlderThanModules}}
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if got["modules_changed_at"] != timestamp(changedAt) {
			t.Errorf("modules_changed_at = %v, want %s", got["modules_changed_at"], timestamp(changedAt))
		}
		if got["max_jump_range_ly"] != 41.25 {
			t.Errorf("max_jump_range_ly = %v, want the loadout line's figure, unchanged", got["max_jump_range_ly"])
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "jump range, masses and capacities") {
			t.Errorf("warnings = %q, want the one that the figures are older", w)
		}
	})

	t.Run("stale_power", func(t *testing.T) {
		v := loadoutView()
		v.Power.DrawIsStale = true
		v.Warnings = []commander.Warning{{Kind: commander.WarnPowerDrawStale}}
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if power, _ := got["power"].(map[string]any); power["draw_is_stale"] != true {
			t.Errorf("power = %v, want draw_is_stale true", got["power"])
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "right-hand modules panel") {
			t.Errorf("warnings = %q, want the one that the draw is stale", w)
		}
	})
}

// TestShipLoadoutPowerParts checks the parts of power on their own: an
// engineered capacity, a capacity not known and a draw not known each give
// what is known and list the rest.
func TestShipLoadoutPowerParts(t *testing.T) {
	t.Run("engineered_capacity", func(t *testing.T) {
		v := loadoutView()
		v.Power.CapacityMW, v.Power.CapacitySource = 18.6, commander.CapacityFromEngineering
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if power, _ := got["power"].(map[string]any); power["capacity_mw"] != 18.6 || power["capacity_source"] != "engineering" {
			t.Errorf("power = %v, want the engineered capacity", got["power"])
		}
	})

	t.Run("capacity_not_in_table", func(t *testing.T) {
		v := loadoutView()
		v.Power.Capacity = commander.NotInTable
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		power, _ := got["power"].(map[string]any)
		if _, ok := power["capacity_mw"]; ok || power["draw_mw"] != 9.7 {
			t.Errorf("power = %v, want the draw and no capacity", power)
		}
		if e := notKnownEntry(t, got, "power.capacity_mw"); !strings.Contains(e["why"].(string), "tables have no figure") {
			t.Errorf("the capacity's entry = %v, want why no table gives it", e)
		}
	})

	t.Run("draw_not_known", func(t *testing.T) {
		v := loadoutView()
		v.Power.Draw = commander.NotWrittenYet
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		power, _ := got["power"].(map[string]any)
		for _, field := range []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"} {
			if _, ok := power[field]; ok {
				t.Errorf("power has %s, and the draw is not known: %v", field, power)
			}
		}
		if e := notKnownEntry(t, got, "power.draw_mw"); !strings.Contains(e["how_to_get_it"].(string), "right-hand modules panel") {
			t.Errorf("the draw's entry = %v, want what makes the game write it", e)
		}
	})
}

// TestShipLoadoutWhatAChangeLeavesNotKnown checks that what commander holds
// as not known since a change is left out of the rows and listed, once for
// each part with the slots it applies to, and that a module whose
// engineering is not known passes neither engineering filter.
func TestShipLoadoutWhatAChangeLeavesNotKnown(t *testing.T) {
	v := loadoutView()
	bought := fitted("Slot02_Size5", "int_shieldgenerator_size5_class5", commander.FittedEngineering{
		Known: commander.NotKnownSinceAChange, EffectKnown: commander.NotKnownSinceAChange, ValuesKnown: commander.NotKnownSinceAChange,
	})
	bought.OnKnown, bought.On, bought.Priority = commander.NotKnownSinceAChange, commander.Opt[bool]{}, commander.Opt[int]{}
	retrievedEngineering := engineered("ShieldGenerator_Reinforced", 3, 0.5)
	retrievedEngineering.EffectKnown, retrievedEngineering.ValuesKnown, retrievedEngineering.Values = commander.NotKnownSinceAChange, commander.NotKnownSinceAChange, nil
	retrieved := fitted("Slot03_Size4", "int_shieldcellbank_size4_class5", retrievedEngineering)
	retrieved.OnKnown, retrieved.On, retrieved.Priority = commander.NotKnownSinceAChange, commander.Opt[bool]{}, commander.Opt[int]{}
	v.Loadout.Modules = append(v.Loadout.Modules, bought, retrieved)
	v.Loadout.ModulesChangedAt = changedAt

	_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"Slot02_Size5", "Slot03_Size4"}})
	rows := rowsOf(t, got, "modules")
	b, r := rows[0], rows[1]
	for _, field := range []string{"on", "priority", "engineer", "blueprint", "grade", "experimental_effect", "modified_values"} {
		if _, ok := b[field]; ok {
			t.Errorf("the module bought has %s: %v", field, b)
		}
	}
	if r["blueprint"] != "ShieldGenerator_Reinforced" || r["grade"] != 3.0 || r["grade_progress_percent"] != 50.0 {
		t.Errorf("the module retrieved = %v, want the blueprint, grade and progress its line gave", r)
	}
	for _, field := range []string{"on", "experimental_effect", "experimental_effect_code", "modified_values"} {
		if _, ok := r[field]; ok {
			t.Errorf("the module retrieved has %s: %v", field, r)
		}
	}
	wantParts := []string{"modules[].on", "modules[].priority", "modules[].engineering", "modules[].experimental_effect", "modules[].modified_values"}
	if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, wantParts) {
		t.Errorf("not_known parts = %v, want %v", parts, wantParts)
	}
	for part, slots := range map[string][]string{
		"modules[].on":                  {"the modules in Slot02_Size5 and Slot03_Size4"},
		"modules[].engineering":         {"the module in Slot02_Size5", "bought"},
		"modules[].experimental_effect": {"the module in Slot03_Size4", "storage"},
	} {
		e := notKnownEntry(t, got, part)
		for _, s := range slots {
			if !strings.Contains(e["why"].(string), s) {
				t.Errorf("%s: why = %q, want it to say %q", part, e["why"], s)
			}
		}
	}

	// A module whose engineering is not known passes neither filter, and
	// not_known names it under each, so the list is not taken for complete.
	for _, filter := range []string{"any", "engineered", "not_engineered"} {
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"engineering": filter})
		listed := slices.Contains(fieldsOf(rowsOf(t, got, "modules"), "slot"), any("Slot02_Size5"))
		if want := filter == "any"; listed != want {
			t.Errorf("%s: the module whose engineering is not known listed %v, want %v", filter, listed, want)
		}
		e := notKnownEntry(t, got, "modules[].engineering")
		if why := e["why"].(string); !strings.Contains(why, "the module in Slot02_Size5") || strings.Contains(why, "Slot03_Size4") {
			t.Errorf("%s: modules[].engineering why = %q, want it to name Slot02_Size5 alone", filter, why)
		}
	}
}

// TestShipLoadoutUnknownModuleName checks that a name in modules that names
// no slot, module or kind of module gets the closest names back, in an
// error result.
func TestShipLoadoutUnknownModuleName(t *testing.T) {
	text := errorTextOf(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{"modules": []string{"frame shfit drive"}})
	for _, want := range []string{`"frame shfit drive"`, "closest names", `"Frame Shift Drive"`} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}

	t.Run("named_but_not_fitted", func(t *testing.T) {
		text := errorTextOf(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{"modules": []string{"fuel scoop"}})
		if !strings.Contains(text, `No module fitted to the ship is "fuel scoop"`) {
			t.Errorf("the error = %q, want one that says no such module is fitted", text)
		}
	})
}

// TestShipLoadoutTooManyModulesFound checks that names that find more
// modules than one call may list in full give an error result that names
// the slots found, so the model can name fewer.
func TestShipLoadoutTooManyModulesFound(t *testing.T) {
	v := loadoutView()
	var slots []string
	for i := range commander.MaxDetailedModules {
		slot := fmt.Sprintf("SmallHardpoint%d", i+1)
		slots = append(slots, slot)
		v.Loadout.Modules = append(v.Loadout.Modules, fitted(slot, "hpt_pulselaser_fixed_small", plain()))
	}
	text := errorTextOf(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"pulse laser"}})
	if !strings.Contains(text, fmt.Sprintf("find %d modules", commander.MaxDetailedModules+2)) {
		t.Errorf("the error does not count the modules found: %s", text)
	}
	for _, s := range append(slots, "MediumHardpoint1", "MediumHardpoint2") {
		if !strings.Contains(text, s) {
			t.Errorf("the error does not name %s: %s", s, text)
		}
	}

	// As many as the limit is not too many.
	v.Loadout.Modules = v.Loadout.Modules[:len(v.Loadout.Modules)-2]
	_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"pulse laser"}})
	if n := len(rowsOf(t, got, "modules")); n != commander.MaxDetailedModules {
		t.Errorf("%d rows, want %d", n, commander.MaxDetailedModules)
	}
}

// TestShipLoadoutDescriptionSaysWhatItsFiguresAre checks that the
// description says exactly what the jump range and the two draw figures
// are, and when the game writes the draw: that the file does not give every
// module a figure, that a stale draw is one after a module changed or the
// player left the ship and came back, or one at a time the journals do not
// show the ship at, and that the draw is left out for a file written while
// the player's ship was another or, when not stale, one that does not list
// the ship's power plant. The words they replaced are gone.
func TestShipLoadoutDescriptionSaysWhatItsFiguresAre(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{loadout: loadoutView()})
	d := strings.ToLower(listedTool(t, cs, shipLoadout).Description)
	for name, c := range map[string]struct{ wants, gone []string }{
		"max_jump_range": {wants: []string{"max_jump_range_ly is the game's own max figure", "no cargo and fuel for one jump only", "no laden range is worked out"}},
		"draw_figures": {
			wants: []string{
				"draw_mw is the sum of the figures in the game's modulesinfo.json",
				"which lists the modules of the right-hand modules panel, not all with a figure, and does not say which modules are switched on",
				"draw_retracted_mw is the same sum without the weapon hardpoints",
			},
			gone: []string{"one for each module the right-hand modules panel lists"},
		},
		"power_panel": {
			wants: []string{
				"the figure the game last wrote", "when the right-hand modules panel is opened and a figure has changed",
				"draw_is_stale means a module changed, or the player left the ship for another and came back, after that, so the figure may be out of date: " +
					"the server reads the journals back to the time the file was written to tell. ",
				"draw_is_stale is also true when the journals do not show the ship at that time, because a change cannot then be ruled out. ",
				"when the journals show the file was written while the player's ship was another, " +
					"or it is not stale and does not list this ship's power plant and so was last written in another vessel, such as the srv, " +
					"the draw is left out and named in not_known. ",
				"opening the panel aboard the ship makes the game write a new one if a figure changed",
			},
			gone: []string{
				"or the ship was switched", "whether a module or the ship changed since",
				"do not reach back that far", "when the file does not list this ship's power plant",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range c.wants {
				if !strings.Contains(d, want) {
					t.Errorf("the description does not say %q", want)
				}
			}
			for _, g := range c.gone {
				if strings.Contains(d, g) {
					t.Errorf("the description still says %q", g)
				}
			}
		})
	}
}

// TestShipLoadoutSaysNoComparisonOfModules checks that neither the
// description of ship_loadout nor the schema text of draw_is_stale describes
// a comparison of the power file's modules with those fitted, or a limit of
// one, and that the schema text says the two causes of a stale draw: a
// change after the file, a module or the player leaving the ship and coming
// back, which the journals are read back to tell, and journals that do not
// show the player's ship at the file's time.
func TestShipLoadoutSaysNoComparisonOfModules(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{loadout: loadoutView()})
	tool := listedTool(t, cs, shipLoadout)
	stale := strings.ToLower(drawIsStaleText(t, tool.OutputSchema))
	texts := map[string]string{"description": strings.ToLower(tool.Description), "draw_is_stale": stale}
	gone := []string{
		"compared with those fitted", "does not hold in that slot", "no loadout is known to compare",
		"does not rule out engineering", "a slot the file does not list", "from before the journals read",
		"or the ship was switched", "do not reach back",
	}
	for name, text := range texts {
		for _, g := range gone {
			if strings.Contains(text, g) {
				t.Errorf("the %s still says %q", name, g)
			}
		}
	}
	for _, want := range []string{
		"a module changed, or the player left the ship for another and came back, after draw_as_of", "reads the journals back to draw_as_of",
		"also true when the journals it can read do not show the player's ship at draw_as_of", "a change cannot then be ruled out",
		"aboard the ship",
	} {
		if !strings.Contains(stale, want) {
			t.Errorf("the text of draw_is_stale does not say %q: %s", want, stale)
		}
	}
	for _, d := range []string{"day", "180"} {
		if strings.Contains(stale, d) {
			t.Errorf("the text of draw_is_stale names %q, and a struct tag cannot follow the look-back: %s", d, stale)
		}
	}
}

// drawIsStaleText returns the schema text of power.draw_is_stale from the
// tool's output schema.
func drawIsStaleText(t *testing.T, schema any) string {
	t.Helper()
	return schemaTextOf(t, schema, "power", "draw_is_stale")
}

// schemaTextOf returns the schema text of the property at path in the
// tool's output schema: each step a property's name, or "[]" for the items
// of an array.
func schemaTextOf(t *testing.T, schema any, path ...string) string {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	type prop struct {
		Description string          `json:"description"`
		Properties  map[string]prop `json:"properties"`
		Items       *prop           `json:"items"`
	}
	var s prop
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	for _, step := range path {
		if step == "[]" {
			if s.Items == nil {
				t.Fatalf("the output schema has no items at %v: %s", path, b)
			}
			s = *s.Items
			continue
		}
		s = s.Properties[step]
	}
	if s.Description == "" {
		t.Fatalf("the output schema has no text for %v: %s", path, b)
	}
	return s.Description
}

// TestPowerSchemaTexts checks, word for word, the three schema texts of the
// power figures: that draw_mw is the sum of the figures the file gives and
// that the file gives none for some modules, that draw_is_stale names the
// player leaving the ship and coming back and journals that do not show the
// ship, and when a module has no power_mw.
func TestPowerSchemaTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{loadout: loadoutView()})
	schema := listedTool(t, cs, shipLoadout).OutputSchema
	for name, c := range map[string]struct {
		path []string
		want string
	}{
		"draw_mw": {[]string{"power", "draw_mw"},
			"The sum of the figures in the game's ModulesInfo.json, in megawatts. The file lists the modules of the right-hand modules panel " +
				"and gives no figure for some of them, as it has been seen to give none for hull and module reinforcement packages: " +
				"such a module adds nothing to the sum. The file does not say which modules are switched on."},
		"draw_is_stale": {[]string{"power", "draw_is_stale"},
			"True when a module changed, or the player left the ship for another and came back, after draw_as_of, so the draw may be out of date: " +
				"the server reads the journals back to draw_as_of to tell. Also true when the journals it can read do not show the player's ship at draw_as_of, " +
				"because a change cannot then be ruled out, nor that the file was written while the player's ship was another. " +
				"Opening the right-hand modules panel aboard the ship makes the game write it again if a figure changed."},
		"power_mw": {[]string{"modules", "[]", "power_mw"},
			"What the module draws, in megawatts, from the game's ModulesInfo.json. Absent when the answer gives no power.draw_mw, " +
				"when the file does not list this module in this slot, and when it lists it with no figure."},
	} {
		t.Run(name, func(t *testing.T) {
			if got := schemaTextOf(t, schema, c.path...); got != c.want {
				t.Errorf("the text of %v =\n%q\nwant\n%q", c.path, got, c.want)
			}
		})
	}
}

// TestPowerFileOfAnotherShipIsNotKnown checks that a draw commander holds
// as not known because the journals show the power file was written while
// the player's ship was another is left out of power, with no module's
// figure, and that not_known words the reason word for word, with the
// draw's own action.
func TestPowerFileOfAnotherShipIsNotKnown(t *testing.T) {
	v := loadoutView()
	v.Power.Draw, v.Power.DrawMW, v.Power.DrawRetractedMW, v.Power.DrawAsOf = commander.PowerFileOfAnotherShip, 0, 0, time.Time{}
	for i := range v.Loadout.Modules {
		v.Loadout.Modules[i].PowerMW = commander.Opt[float64]{}
	}
	_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
	power, _ := got["power"].(map[string]any)
	if power["capacity_mw"] != 15.3 {
		t.Errorf("power = %v, want the capacity, which is known", power)
	}
	for _, field := range []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"} {
		if _, ok := power[field]; ok {
			t.Errorf("power has %s, and the draw is not known: %v", field, power)
		}
	}
	for _, row := range rowsOf(t, got, "modules") {
		if _, ok := row["power_mw"]; ok {
			t.Errorf("the row of %v has a power_mw, and the file is another ship's", row["slot"])
		}
	}
	if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"power.draw_mw"}) {
		t.Errorf("not_known parts = %v, want the draw alone", parts)
	}
	e := notKnownEntry(t, got, "power.draw_mw")
	const why = "The journals show that the game's power file, ModulesInfo.json, was last written while the player's ship was another than the one flown now, " +
		"so its figures are not this ship's and are left out."
	if e["why"] != why {
		t.Errorf("why = %q, want %q", e["why"], why)
	}
	// The action is the draw's own, word for word: the one a draw not
	// written yet gives.
	notWrittenView := loadoutView()
	notWrittenView.Power.Draw = commander.NotWrittenYet
	_, notWritten := answerTo(t, &fakeTracker{loadout: notWrittenView}, shipLoadout, map[string]any{})
	if how := notKnownEntry(t, notWritten, "power.draw_mw")["how_to_get_it"]; e["how_to_get_it"] != how {
		t.Errorf("how_to_get_it = %q, want the draw's own action %q", e["how_to_get_it"], how)
	}
	if ws, _ := got["warnings"].([]any); len(ws) != 0 {
		t.Errorf("warnings = %v, want none", ws)
	}
}

// TestPowerFileOfAnotherVesselIsNotKnown checks that a draw commander holds
// as not known because the power file does not list the ship's power plant
// is left out of power, and that not_known words the reason, a file last
// written in another vessel or no loadout to check it against, with the
// draw's own action, which says the panel is opened aboard the ship.
func TestPowerFileOfAnotherVesselIsNotKnown(t *testing.T) {
	v := loadoutView()
	v.Power.Draw, v.Power.DrawMW, v.Power.DrawRetractedMW, v.Power.DrawAsOf = commander.PowerPlantNotListed, 0, 0, time.Time{}
	_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
	power, _ := got["power"].(map[string]any)
	if power["capacity_mw"] != 15.3 {
		t.Errorf("power = %v, want the capacity, which is known", power)
	}
	for _, field := range []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"} {
		if _, ok := power[field]; ok {
			t.Errorf("power has %s, and the draw is not known: %v", field, power)
		}
	}
	if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"power.draw_mw"}) {
		t.Errorf("not_known parts = %v, want the draw alone", parts)
	}
	e := notKnownEntry(t, got, "power.draw_mw")
	why := e["why"].(string)
	for _, want := range []string{"ModulesInfo.json", "does not list this ship's power plant", "another vessel, such as the SRV", "no loadout to check it against"} {
		if !strings.Contains(why, want) {
			t.Errorf("why = %q, want it to say %q", why, want)
		}
	}

	// The action is the draw's own, word for word: the one a draw not
	// written yet gives.
	v.Power.Draw = commander.NotWrittenYet
	_, notWritten := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
	how := notKnownEntry(t, notWritten, "power.draw_mw")["how_to_get_it"]
	if e["how_to_get_it"] != how {
		t.Errorf("how_to_get_it = %q, want the draw's own action %q", e["how_to_get_it"], how)
	}
	if h, _ := e["how_to_get_it"].(string); !strings.Contains(h, "right-hand modules panel aboard the ship") {
		t.Errorf("how_to_get_it = %q, want it to say the panel is opened aboard the ship", h)
	}
}
