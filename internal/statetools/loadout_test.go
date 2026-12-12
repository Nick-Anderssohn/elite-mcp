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
			"rebuy_cost_cr": 2345678.0,
		} {
			if got[field] != want {
				t.Errorf("%s = %v, want %v", field, got[field], want)
			}
		}
		for _, field := range []string{"modules_changed_at", "rebuy_cost_note", "ammunition_note"} {
			if _, ok := got[field]; ok {
				t.Errorf("%s = %v; no module changed after the loadout, its rebuy cost is above 0 and no module has ammunition", field, got[field])
			}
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

	t.Run("value_text_by_its_display_text", func(t *testing.T) {
		v := loadoutView()
		drive := &v.Loadout.Modules[1] // FrameShiftDrive, whose third value is WeaponMode, given as text
		values := append(append([]commander.Modifier(nil), drive.Engineering.Values...),
			commander.Modifier{Label: "DamageType", ValueStr: commander.Some("$MADE_UP_Damage;")})
		values[2].ValueStrText = commander.Some("Made Up Mode")
		drive.Engineering.Values = values
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"FrameShiftDrive"}})
		texts := map[any]any{}
		for _, mv := range rowsOf(t, got, "modules")[0]["modified_values"].([]any) {
			m := mv.(map[string]any)
			texts[m["label"]] = m["value_text"]
		}
		if texts["WeaponMode"] != "Made Up Mode" || texts["DamageType"] != "$MADE_UP_Damage;" {
			t.Errorf("value_text = %v, want the display text of WeaponMode and the plain text of DamageType", texts)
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
		if got["max_jump_range_ly"] != 41.25 || got["rebuy_cost_cr"] != 2345678.0 {
			t.Errorf("max_jump_range_ly, rebuy_cost_cr = %v, %v; want the loadout line's figures, unchanged", got["max_jump_range_ly"], got["rebuy_cost_cr"])
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "jump range, masses, capacities and rebuy cost") {
			t.Errorf("warnings = %q, want the one that the figures, the rebuy cost among them, are older", w)
		}
	})

	t.Run("rebuy_cost", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{})
		if got["rebuy_cost_cr"] != 2345678.0 {
			t.Errorf("rebuy_cost_cr = %v, want the loadout line's 2345678", got["rebuy_cost_cr"])
		}
		if _, ok := got["rebuy_cost_note"]; ok {
			t.Errorf("rebuy_cost_note = %v, want none for a cost above 0", got["rebuy_cost_note"])
		}
		if parts := notKnownParts(t, got); slices.Contains(parts, "rebuy_cost_cr") {
			t.Errorf("not_known = %v lists the rebuy cost, which is given", parts)
		}
	})

	t.Run("rebuy_cost_not_given", func(t *testing.T) {
		v := loadoutView()
		v.Loadout.Figures.Rebuy = commander.Opt[int64]{}
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		for _, field := range []string{"rebuy_cost_cr", "rebuy_cost_note"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s = %v, and the loadout line gave no rebuy cost", field, got[field])
			}
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"rebuy_cost_cr"}) {
			t.Errorf("not_known parts = %v, want the rebuy cost alone", parts)
		}
		e := notKnownEntry(t, got, "rebuy_cost_cr")
		if e["why"] != "The game's last loadout line for this ship does not give it." || e["how_to_get_it"] != loadoutHowText {
			t.Errorf("the rebuy cost's entry = %v, want the words of every figure the loadout line did not give", e)
		}
		// The loadout itself is not known: the loadout's entry stands for
		// the rebuy cost, which is not listed apart.
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got = answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if parts := notKnownParts(t, got); slices.Contains(parts, "rebuy_cost_cr") || !slices.Contains(parts, "loadout") {
			t.Errorf("not_known parts = %v, want the loadout and not the rebuy cost apart", parts)
		}
	})

	t.Run("rebuy_cost_of_zero", func(t *testing.T) {
		v := loadoutView()
		v.Loadout.Figures.Rebuy = commander.Some(int64(0))
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if cost, ok := got["rebuy_cost_cr"]; !ok || cost != 0.0 {
			t.Errorf("rebuy_cost_cr = %v (present %v), want the game's 0, passed on as written", cost, ok)
		}
		if got["rebuy_cost_note"] != rebuyCostNoteText {
			t.Errorf("rebuy_cost_note = %q, want %q", got["rebuy_cost_note"], rebuyCostNoteText)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want none: a 0 is given", parts)
		}
	})

	t.Run("ammunition", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{loadout: ammunitionView()}, shipLoadout, map[string]any{})
		rows := rowsOf(t, got, "modules")
		cannon := rowWith(t, rows, "slot", "MediumHardpoint3")
		if cannon["ammo_in_clip"] != 90.0 || cannon["ammo_in_hopper"] != 2100.0 {
			t.Errorf("the multi-cannon's row = %v, want ammo_in_clip 90 and ammo_in_hopper 2100", cannon)
		}
		// A utility mount carries the figures too, and a 0 is passed on.
		chaff := rowWith(t, rows, "slot", "TinyHardpoint1")
		if chaff["ammo_in_clip"] != 1.0 || chaff["ammo_in_hopper"] != 0.0 {
			t.Errorf("the chaff launcher's row = %v, want ammo_in_clip 1 and ammo_in_hopper 0", chaff)
		}
		for _, slot := range []string{"FrameShiftDrive", "PowerPlant", "MediumHardpoint1", "MediumHardpoint2", "Slot01_Size6"} {
			r := rowWith(t, rows, "slot", slot)
			for _, field := range []string{"ammo_in_clip", "ammo_in_hopper"} {
				if _, ok := r[field]; ok {
					t.Errorf("the row of %s has %s, and the loadout gave it none: %v", slot, field, r)
				}
			}
		}
		if got["ammunition_note"] != ammunitionNoteText {
			t.Errorf("ammunition_note = %q, want %q", got["ammunition_note"], ammunitionNoteText)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want none: a module the loadout gave no ammunition for takes none to know", parts)
		}
	})

	t.Run("no_ammunition_no_note", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{})
		if _, ok := got["ammunition_note"]; ok {
			t.Errorf("ammunition_note = %v, and no module has ammunition", got["ammunition_note"])
		}
		for _, r := range rowsOf(t, got, "modules") {
			for _, field := range []string{"ammo_in_clip", "ammo_in_hopper"} {
				if _, ok := r[field]; ok {
					t.Errorf("the row of %v has %s", r["slot"], field)
				}
			}
		}
	})

	t.Run("ammunition_filtered_out_no_note", func(t *testing.T) {
		v := ammunitionView()
		for _, args := range []map[string]any{
			{"modules": []string{"frame shift drive", "pulse laser"}},
			{"engineering": "engineered"},
		} {
			_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, args)
			if _, ok := got["ammunition_note"]; ok {
				t.Errorf("%v: ammunition_note = %v, and no module listed has ammunition", args, got["ammunition_note"])
			}
		}
		// The note follows the rows listed: one with ammunition brings it.
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"MediumHardpoint3"}})
		if got["ammunition_note"] != ammunitionNoteText {
			t.Errorf("ammunition_note = %q with the multi-cannon listed, want %q", got["ammunition_note"], ammunitionNoteText)
		}
	})

	t.Run("no_ammunition_not_known_for_a_passenger_cabin", func(t *testing.T) {
		v := loadoutView()
		cabin := fitted("Slot02_Size5", "int_passengercabin_size5_class2", plain())
		cabin.OnKnown, cabin.On, cabin.Priority = commander.NotKnownSinceAChange, commander.Opt[bool]{}, commander.Opt[int]{}
		v.Loadout.Modules = append(v.Loadout.Modules, cabin)
		v.Loadout.ModulesChangedAt = changedAt
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"modules[].on", "modules[].priority"}) {
			t.Errorf("not_known parts = %v, want on and priority alone: no ammunition is held for a passenger cabin", parts)
		}
		if _, ok := got["ammunition_note"]; ok {
			t.Errorf("ammunition_note = %v, and no module listed has ammunition", got["ammunition_note"])
		}

		// Beside a module that is no cabin, the cabin's slot is not named.
		cannon := fitted("MediumHardpoint3", "hpt_multicannon_fixed_medium", plain())
		cannon.OnKnown, cannon.On, cannon.Priority = commander.NotKnownSinceAChange, commander.Opt[bool]{}, commander.Opt[int]{}
		v.Loadout.Modules = append(v.Loadout.Modules, cannon)
		_, got = answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		if why := notKnownEntry(t, got, "modules[].on")["why"].(string); !strings.Contains(why, "the modules in Slot02_Size5 and MediumHardpoint3") {
			t.Errorf("modules[].on why = %q, want both slots", why)
		}
		for _, part := range []string{"modules[].ammo_in_clip", "modules[].ammo_in_hopper"} {
			if why := notKnownEntry(t, got, part)["why"].(string); !strings.Contains(why, "the module in MediumHardpoint3:") || strings.Contains(why, "Slot02_Size5") {
				t.Errorf("%s why = %q, want MediumHardpoint3 alone", part, why)
			}
		}
	})

	// What the answer shows of the rebuy cost and the ammunition is mapped
	// from the loadout alone: a view whose ship is not known and whose power
	// is zero gives the same.
	t.Run("rebuy_and_ammunition_come_from_the_loadout_alone", func(t *testing.T) {
		v := ammunitionView()
		v.Loadout.Figures.Rebuy = commander.Some(int64(0))
		bare := v
		bare.Ship = commander.ShipIdentity{Known: commander.NotInJournals}
		bare.Power = commander.Power{}
		_, full := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
		_, alone := answerTo(t, &fakeTracker{loadout: bare}, shipLoadout, map[string]any{})
		pick := func(got map[string]any) map[string]any {
			out := map[string]any{}
			for _, field := range []string{"rebuy_cost_cr", "rebuy_cost_note", "ammunition_note"} {
				out[field] = got[field]
			}
			var ammo []any
			for _, r := range rowsOf(t, got, "modules") {
				ammo = append(ammo, []any{r["slot"], r["ammo_in_clip"], r["ammo_in_hopper"]})
			}
			out["ammunition"] = ammo
			return out
		}
		if a, b := pick(full), pick(alone); !reflect.DeepEqual(a, b) {
			t.Errorf("with the ship and power known:\n%v\nwith neither:\n%v", a, b)
		}
		if full["rebuy_cost_note"] == nil || full["ammunition_note"] == nil {
			t.Errorf("the answer = %v, want both notes, so that the test compares them", full)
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
	wantParts := []string{
		"modules[].on", "modules[].priority", "modules[].ammo_in_clip", "modules[].ammo_in_hopper",
		"modules[].engineering", "modules[].experimental_effect", "modules[].modified_values",
	}
	if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, wantParts) {
		t.Errorf("not_known parts = %v, want %v", parts, wantParts)
	}
	// The ammunition is not known exactly when on is, and in its words.
	on := notKnownEntry(t, got, "modules[].on")
	for _, part := range []string{"modules[].ammo_in_clip", "modules[].ammo_in_hopper"} {
		if e := notKnownEntry(t, got, part); e["why"] != on["why"] || e["how_to_get_it"] != on["how_to_get_it"] {
			t.Errorf("%s = %v, want the words of modules[].on, %v", part, e, on)
		}
	}
	for _, field := range []string{"ammo_in_clip", "ammo_in_hopper"} {
		for _, row := range []map[string]any{b, r} {
			if _, ok := row[field]; ok {
				t.Errorf("the module in %v has %s, and it entered its slot after the loadout", row["slot"], field)
			}
		}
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

// The words of ship_loadout on its rebuy cost and ammunition, held word for
// word: loadoutHowText is what makes the game write the next loadout, and
// each note of the answer ends with it.
const (
	loadoutHowText    = "The game writes the ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it."
	rebuyCostNoteText = "The game wrote a rebuy cost of 0 with this ship's last loadout. " +
		"It has been seen to write 0 with the first loadout of a ship and a cost above 0 with the next, " +
		"so a 0 is not known to be what a rebuy would cost. " + loadoutHowText
	ammunitionNoteText = "ammo_in_clip and ammo_in_hopper are what the game wrote with this ship's loadout, at loadout_as_of, not the counts now: " +
		"the game writes no loadout when ammunition is used or bought. " + loadoutHowText
)

// TestRebuyAndAmmunitionTexts checks, word for word, the schema texts of the
// rebuy cost, the two ammunition figures, their notes and modules_changed_at,
// and the two notes as an answer gives them: that both figures are the
// game's from the loadout at loadout_as_of, that the server works none out,
// that the ammunition is not the count now, and that modules_changed_at
// names the rebuy cost among the figures it makes older. No text of the
// ammunition says what a clip or a hopper holds, gives a sum of the two, or
// calls a module a weapon.
func TestRebuyAndAmmunitionTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{loadout: loadoutView()})
	schema := listedTool(t, cs, shipLoadout).OutputSchema
	zero := ammunitionView()
	zero.Loadout.Figures.Rebuy = commander.Some(int64(0))
	_, answer := answerTo(t, &fakeTracker{loadout: zero}, shipLoadout, map[string]any{})

	texts := map[string]struct {
		path   []string
		schema string
		answer string
	}{
		"rebuy_cost_cr": {path: []string{"rebuy_cost_cr"},
			schema: "The ship's rebuy cost in credits, as the game wrote it with the loadout at loadout_as_of. " +
				"The server works out no rebuy cost: a module that changed after loadout_as_of, which modules_changed_at then marks, is not in it. " +
				"A 0 is the game's own figure, passed on as written; rebuy_cost_note then says what is known of it."},
		"rebuy_cost_note": {path: []string{"rebuy_cost_note"},
			schema: "Present only when rebuy_cost_cr is 0: what is known of a 0 the game writes, and what makes it write the next loadout.",
			answer: rebuyCostNoteText},
		"ammo_in_clip": {path: []string{"modules", "[]", "ammo_in_clip"},
			schema: "The ammunition in the module's clip, as the game wrote it with the loadout at loadout_as_of, not the count now: " +
				"the game writes no loadout when ammunition is used or bought. " +
				"Absent for a module the loadout gave none for, as for one that takes no ammunition, " +
				"and for a module that entered its slot after loadout_as_of, which not_known then lists unless it is a passenger cabin."},
		"ammo_in_hopper": {path: []string{"modules", "[]", "ammo_in_hopper"},
			schema: "The ammunition in the module's hopper, as the game wrote it with the loadout at loadout_as_of, not the count now. Absent as ammo_in_clip is."},
		"ammunition_note": {path: []string{"ammunition_note"},
			schema: "Present when a module listed has ammo_in_clip or ammo_in_hopper: how old those figures are, and what makes the game write the next loadout.",
			answer: ammunitionNoteText},
		"modules_changed_at": {path: []string{"modules_changed_at"},
			schema: "When a module last changed after loadout_as_of, in UTC, RFC 3339. " +
				"Present only then: the jump range, masses, capacities and rebuy cost are then older than the modules listed."},
	}
	for name, c := range texts {
		t.Run(name, func(t *testing.T) {
			if got := schemaTextOf(t, schema, c.path...); got != c.schema {
				t.Errorf("the schema text of %v =\n%q\nwant\n%q", c.path, got, c.schema)
			}
			if c.answer != "" && answer[name] != c.answer {
				t.Errorf("the answer's %s =\n%q\nwant\n%q", name, answer[name], c.answer)
			}
		})
	}

	t.Run("no_sum_and_no_weapon", func(t *testing.T) {
		ammunition := []string{
			schemaTextOf(t, schema, "modules", "[]", "ammo_in_clip"), schemaTextOf(t, schema, "modules", "[]", "ammo_in_hopper"),
			schemaTextOf(t, schema, "ammunition_note"), ammunitionNoteText,
		}
		for _, text := range ammunition {
			lower := strings.ToLower(text)
			for _, never := range []string{"weapon", "sum", "total", "together", "plus", "full", "empty", "rounds", "shots"} {
				if strings.Contains(lower, never) {
					t.Errorf("%q says %q", text, never)
				}
			}
		}
	})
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
	e := drawLeftOut(t, commander.PowerFileOfAnotherShip)
	const why = "The journals show that the game's power file, ModulesInfo.json, was last written while the player's ship was another than the one flown now, " +
		"so its figures are not this ship's and are left out."
	if e["why"] != why {
		t.Errorf("why = %q, want %q", e["why"], why)
	}
}

// TestPowerFileOfAnotherVesselIsNotKnown checks that a draw commander holds
// as not known because the power file does not list the ship's power plant
// is left out of power, and that not_known words the reason, a file last
// written in another vessel or no loadout to check it against, with the
// draw's own action, which says the panel is opened aboard the ship.
func TestPowerFileOfAnotherVesselIsNotKnown(t *testing.T) {
	e := drawLeftOut(t, commander.PowerPlantNotListed)
	why, _ := e["why"].(string)
	for _, want := range []string{"ModulesInfo.json", "does not list this ship's power plant", "another vessel, such as the SRV", "no loadout to check it against"} {
		if !strings.Contains(why, want) {
			t.Errorf("why = %q, want it to say %q", why, want)
		}
	}
}

// drawLeftOut asks ship_loadout of a view whose draw commander holds as not
// known for a reason, with no module's figure, as commander gives such a
// view, and checks what every such answer shares, whatever the reason: the
// capacity is kept; no draw field and no module's power_mw is shown;
// not_known lists the draw alone, with the draw's own action, word for word
// the one a draw not written yet gives, which says the panel is opened
// aboard the ship; and there is no warning. It returns the draw's entry of
// not_known, whose why is the caller's to check.
func drawLeftOut(t *testing.T, reason commander.Known) map[string]any {
	t.Helper()
	v := loadoutView()
	v.Power.Draw, v.Power.DrawMW, v.Power.DrawRetractedMW, v.Power.DrawAsOf = reason, 0, 0, time.Time{}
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
			t.Errorf("the row of %v has a power_mw, and the draw is not known", row["slot"])
		}
	}
	if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"power.draw_mw"}) {
		t.Errorf("not_known parts = %v, want the draw alone", parts)
	}
	if ws, _ := got["warnings"].([]any); len(ws) != 0 {
		t.Errorf("warnings = %v, want none", ws)
	}
	e := notKnownEntry(t, got, "power.draw_mw")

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
	return e
}
