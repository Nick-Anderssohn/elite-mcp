package statetools_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// limpetKinds are the English names of every kind of limpet controller, in
// the groups' order: the kinds the word "limpet controller" names.
func limpetKinds(t *testing.T) []string {
	t.Helper()
	groups, _ := gamedata.FindModuleGroups("limpet controller")
	if len(groups) < 2 {
		t.Fatalf("limpet controller names %q, want several kinds", groups)
	}
	names := make([]string, len(groups))
	for i, g := range groups {
		names[i] = g.Name()
	}
	return names
}

// TestAWordForSeveralKinds checks, through the tools, a word that several
// kinds of module share: ship_loadout and stored_modules find the modules of
// every kind it names; the fitted module of an engineering_plan entry is
// still one module, so two are refused with their slots; and offers of
// engineers and module_kind of an engineering_plan entry, which need one
// kind, refuse it and list every kind it names.
func TestAWordForSeveralKinds(t *testing.T) {
	const word = "limpet controller"

	t.Run("ship_loadout", func(t *testing.T) {
		v := loadoutView()
		v.Loadout.Modules = append(v.Loadout.Modules,
			fitted("Slot02_Size5", "int_dronecontrol_collection_size5_class5", plain()),
			fitted("Slot03_Size3", "int_dronecontrol_prospector_size3_class5", plain()))
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{word}})
		rows := rowsOf(t, got, "modules")
		if slots := fieldsOf(rows, "slot"); len(slots) != 2 || slots[0] != "Slot02_Size5" || slots[1] != "Slot03_Size3" {
			t.Fatalf("slots = %v, want the two limpet controllers", slots)
		}
		for _, r := range rows {
			if _, ok := r["modified_values"].([]any); !ok {
				t.Errorf("%v is not listed in full: modified_values = %v", r["slot"], r["modified_values"])
			}
		}
	})

	t.Run("stored_modules", func(t *testing.T) {
		v := storeroom()
		v.StoredModules.Modules = append(v.StoredModules.Modules,
			storedModule("int_dronecontrol_collection_size5_class5", atSol, storedPlain()),
			storedModule("int_dronecontrol_prospector_size3_class5", atHutton, storedPlain()))
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{"module": word})
		codes := codesOf(t, got)
		if len(codes) != 2 || codes[0] == codes[1] ||
			!strings.HasPrefix(codes[0].(string)+codes[1].(string), "int_dronecontrol_") {
			t.Errorf("codes = %v, want both stored limpet controllers", codes)
		}
		if got["total"] != 2.0 {
			t.Errorf("total = %v, want 2", got["total"])
		}
	})

	t.Run("engineering_plan_fitted_module", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules = append(v.Loadout.Modules,
			fitted("Slot02_Size5", "int_dronecontrol_collection_size5_class5", plain()),
			fitted("Slot03_Size3", "int_dronecontrol_prospector_size3_class5", plain()))
		text := errorTextOf(t, &fakeTracker{inputs: v}, engineeringPlan, map[string]any{"entries": []any{
			map[string]any{"blueprint": "Lightweight", "target_grade": 1, "fitted_module": word},
		}})
		for _, want := range []string{`"limpet controller" finds more than one fitted module`, "Slot02_Size5", "Slot03_Size3", "fitted_module"} {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
	})

	t.Run("engineers_offers", func(t *testing.T) {
		fake := &fakeTracker{engineers: engineersView()}
		text := errorTextOf(t, fake, engineers, map[string]any{"offers": word})
		for _, want := range append([]string{`"limpet controller" names more than one kind of module`, "in offers"}, quoted(limpetKinds(t))...) {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
		if strings.Contains(text, "closest") {
			t.Errorf("the error offers the closest names, want the kinds the word names: %s", text)
		}
		if fake.calls != 0 {
			t.Errorf("the tracker was asked %d times, want none", fake.calls)
		}
	})

	t.Run("engineering_plan_module_kind", func(t *testing.T) {
		text := errorTextOf(t, &fakeTracker{inputs: planInputsView()}, engineeringPlan, map[string]any{"entries": []any{
			map[string]any{"blueprint": "Lightweight", "target_grade": 1, "module_kind": word},
		}})
		for _, want := range append([]string{`"limpet controller" names more than one kind of module`, "in module_kind"}, quoted(limpetKinds(t))...) {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
		if strings.Contains(text, "closest") {
			t.Errorf("the error offers the closest names, want the kinds the word names: %s", text)
		}
	})
}

// TestAnAbbreviationNamesItsKind checks, through the tools, that "FSD", a
// word of Guardian FSD Booster's name alone, is read as Frame Shift Drive,
// the kind it abbreviates, and never as the booster.
func TestAnAbbreviationNamesItsKind(t *testing.T) {
	booster := "int_guardianfsdbooster_size5"
	if m, ok := gamedata.ModuleByCode(booster); !ok || m.Group != "guardian_fsd_booster" {
		t.Fatalf("%s is %+v, %v in the module table, want a Guardian FSD Booster", booster, m, ok)
	}

	t.Run("engineers_offers", func(t *testing.T) {
		_, want := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"offers": "frame shift drive"})
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"offers": "FSD"})
		if names := namesOf(t, got); len(names) == 0 || !slices.Equal(names, namesOf(t, want)) {
			t.Errorf("offers FSD lists %v, want those who work on frame shift drives, %v", names, namesOf(t, want))
		}
	})

	t.Run("stored_modules", func(t *testing.T) {
		v := storeroom()
		v.StoredModules.Modules = append(v.StoredModules.Modules, storedModule(booster, atSol, storedPlain()))
		// "fsd" is no module's name, so it keeps every module of the kind
		// Frame Shift Drive, the drive with supercruise overcharge among them.
		var want []any
		for _, m := range v.StoredModules.Modules {
			if m.Module.Group == "frame_shift_drive" {
				want = append(want, string(m.Code))
			}
		}
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{"module": "fsd"})
		codes := codesOf(t, got)
		if len(want) == 0 || !slices.Equal(codes, want) {
			t.Errorf("module fsd keeps %v, want the stored frame shift drives, %v", codes, want)
		}
		if slices.Contains(codes, any(booster)) {
			t.Errorf("module fsd keeps the Guardian FSD Booster: %v", codes)
		}
	})

	t.Run("ship_loadout", func(t *testing.T) {
		v := loadoutView()
		v.Loadout.Modules = append(v.Loadout.Modules, fitted("Slot04_Size5", booster, plain()))
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"FSD"}})
		rows := rowsOf(t, got, "modules")
		var full []any
		for _, r := range rows {
			if _, ok := r["modified_values"].([]any); ok {
				full = append(full, r["slot"])
			}
		}
		if !slices.Equal(full, []any{"FrameShiftDrive"}) {
			t.Errorf("FSD lists %v in full, want the frame shift drive alone", full)
		}
	})
}

// quoted returns each name in double quotes, as an error lists it.
func quoted(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = `"` + n + `"`
	}
	return out
}

// TestTextsSayAWordCanNameSeveralKinds checks that the texts of ship_loadout
// and stored_modules say a word several kinds share finds the modules of
// all of them, and that the schema texts of offers and module_kind say the
// word must name one kind.
func TestTextsSayAWordCanNameSeveralKinds(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	finds := []string{"a word several kinds share", "limpet controller", "all of them"}
	one := []string{"must name one kind", "limpet controller", "refused with the kinds it names"}
	for _, tc := range []struct {
		name  string
		tool  string
		path  []string
		wants []string
		// described is whether the tool's description says it too.
		described bool
	}{
		{"ship_loadout", shipLoadout, []string{"modules"}, finds, true},
		{"stored_modules", storedModules, []string{"module"}, finds, true},
		{"engineers", engineers, []string{"offers"}, one, false},
		{"engineering_plan", engineeringPlan, []string{"entries", "[]", "module_kind"}, one, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tool := listedTool(t, cs, tc.tool)
			texts := []string{strings.ToLower(schemaTextAt(t, tool.InputSchema, tc.path...))}
			if tc.described {
				texts = append(texts, strings.ToLower(tool.Description))
			}
			for _, text := range texts {
				for _, want := range tc.wants {
					if !strings.Contains(text, want) {
						t.Errorf("%q lacks %q", text, want)
					}
				}
			}
		})
	}
}

// TestAKindsOwnName checks, through the tools, that a kind's own name finds
// every module of the kind, whatever the table names its model: a plain
// frame shift drive and one with supercruise overcharge alike, a cargo rack
// and a corrosion resistant one alike; that a model's full name finds that
// model alone; and that the callers keep their limits.
func TestAKindsOwnName(t *testing.T) {
	const overcharge = "int_hyperdrive_overcharge_size5_class5"
	if m, ok := gamedata.ModuleByCode(overcharge); !ok || m.Group != "frame_shift_drive" || m.Name == "Frame Shift Drive" {
		t.Fatalf("%s is %+v, %v in the module table, want a frame shift drive of another name", overcharge, m, ok)
	}
	if m, ok := gamedata.ModuleByCode("int_corrosionproofcargorack_size4_class1"); !ok || m.Group != "cargo_rack" || m.Name == "Cargo Rack" {
		t.Fatalf("the corrosion resistant cargo rack is %+v, %v in the module table, want a cargo rack of another name", m, ok)
	}

	t.Run("stored_modules", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"module": "frame shift drive"})
		codes := codesOf(t, got)
		if !slices.Contains(codes, any("int_hyperdrive_size5_class5")) || !slices.Contains(codes, any(overcharge)) {
			t.Errorf("module frame shift drive keeps %v, want the plain drives and the one with supercruise overcharge", codes)
		}
		for _, m := range storeroom().StoredModules.Modules {
			if kept := slices.Contains(codes, any(string(m.Code))); kept != (m.Module.Group == "frame_shift_drive") {
				t.Errorf("%s is kept: %v; want every frame shift drive kept and nothing else", m.Code, kept)
			}
		}
	})

	t.Run("stored_modules_class_and_rating", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"module": "frame shift drive", "class": 5, "rating": "A"})
		want := []any{"int_hyperdrive_size5_class5", "int_hyperdrive_size5_class5", overcharge}
		if codes := codesOf(t, got); !slices.Equal(codes, want) {
			t.Errorf("a 5A frame shift drive keeps %v, want the two plain 5A drives and the 5A one with supercruise overcharge, %v", codes, want)
		}
	})

	t.Run("stored_modules_a_models_full_name", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"module": "Frame Shift Drive with Supercruise Overcharge"})
		if codes := codesOf(t, got); !slices.Equal(codes, []any{overcharge}) {
			t.Errorf("the overcharge drive's full name keeps %v, want that drive alone", codes)
		}
	})

	t.Run("ship_loadout", func(t *testing.T) {
		v := loadoutView()
		v.Loadout.Modules = append(v.Loadout.Modules,
			fitted("Slot02_Size4", "int_cargorack_size4_class1", plain()),
			fitted("Slot03_Size4", "int_corrosionproofcargorack_size4_class1", plain()))
		_, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"cargo rack"}})
		rows := rowsOf(t, got, "modules")
		if slots := fieldsOf(rows, "slot"); !slices.Equal(slots, []any{"Slot02_Size4", "Slot03_Size4"}) {
			t.Fatalf("cargo rack lists %v, want both cargo racks", slots)
		}
		for _, r := range rows {
			if _, ok := r["modified_values"].([]any); !ok {
				t.Errorf("%v is not listed in full: modified_values = %v", r["slot"], r["modified_values"])
			}
		}
	})

	// The ship of the plan: its frame shift drive is one with supercruise
	// overcharge, and it has a cargo rack and a corrosion resistant one.
	planShip := func() commander.EngineeringInputsView {
		v := planInputsView()
		for i, f := range v.Loadout.Modules {
			if f.Slot == "FrameShiftDrive" {
				v.Loadout.Modules[i] = fitted("FrameShiftDrive", overcharge, planDrive())
			}
		}
		v.Loadout.Modules = append(v.Loadout.Modules,
			fitted("Slot02_Size4", "int_cargorack_size4_class1", plain()),
			fitted("Slot03_Size4", "int_corrosionproofcargorack_size4_class1", plain()))
		return v
	}

	t.Run("engineering_plan_one_module", func(t *testing.T) {
		_, got := planAnswer(t, planShip(), map[string]any{"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drive"})
		entries := rowsOf(t, got, "entries")
		if len(entries) != 1 || entries[0]["slot"] != "FrameShiftDrive" || entries[0]["module"] != "Frame Shift Drive with Supercruise Overcharge" {
			t.Errorf("entries = %v, want the one drive with supercruise overcharge, in the slot FrameShiftDrive", entries)
		}
	})

	t.Run("engineering_plan_two_of_a_kind", func(t *testing.T) {
		text := errorTextOf(t, &fakeTracker{inputs: planShip()}, engineeringPlan, map[string]any{"entries": []any{
			map[string]any{"blueprint": "Lightweight", "target_grade": 1, "fitted_module": "cargo rack"},
		}})
		for _, want := range []string{`"cargo rack" finds more than one fitted module`, "Slot02_Size4", "Slot03_Size4", "fitted_module"} {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
	})
}

// TestTextsSayAKindsNameFindsEveryModel checks that the five texts on how a
// word is read as a module say that a kind's name finds every module of the
// kind, whatever its model, with a plain frame shift drive and one with
// supercruise overcharge as the example, and that one model is found by its
// full name, with an example that is no kind's own name; and that none of
// them gives a kind's own name, as the module table writes it, as the name of
// one module.
func TestTextsSayAKindsNameFindsEveryModel(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	const fullName = "Bi-Weave Shield Generator"
	if _, isKind := gamedata.ModuleGroupNamed(fullName); isKind {
		t.Fatalf("%q is a kind's own name", fullName)
	}
	if _, ok, _ := gamedata.FindModule(fullName); !ok {
		t.Fatalf("%q is no module's name", fullName)
	}
	wants := []string{"a kind's name", "every module of that kind", "whatever its model", "plain", "supercruise overcharge", "alike", "full name", "that model alone"}

	texts := func(t *testing.T, tool string, path []string, described bool) []string {
		listed := listedTool(t, cs, tool)
		if described {
			return []string{listed.Description}
		}
		return []string{schemaTextAt(t, listed.InputSchema, path...)}
	}
	for _, tc := range []struct {
		name  string
		texts func(t *testing.T) []string
	}{
		{"stored_modules", func(t *testing.T) []string { return texts(t, storedModules, nil, true) }},
		{"stored_modules_module", func(t *testing.T) []string { return texts(t, storedModules, []string{"module"}, false) }},
		{"ship_loadout", func(t *testing.T) []string { return texts(t, shipLoadout, nil, true) }},
		{"ship_loadout_modules", func(t *testing.T) []string { return texts(t, shipLoadout, []string{"modules"}, false) }},
		// engineering_plan and material_trade share the schema of an entry.
		{"fitted_module", func(t *testing.T) []string {
			return slices.Concat(
				texts(t, engineeringPlan, []string{"entries", "[]", "fitted_module"}, false),
				texts(t, materialTrade, []string{"plan", "[]", "fitted_module"}, false))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, text := range tc.texts(t) {
				lower := strings.ToLower(text)
				for _, want := range wants {
					if !strings.Contains(lower, want) {
						t.Errorf("%q lacks %q", text, want)
					}
				}
				if !strings.Contains(text, fullName) {
					t.Errorf("%q lacks the full name %q as its example", text, fullName)
				}
				// A kind is written in lower case, and a module by its full name
				// as the table writes it: no kind's own name, as the table
				// writes it, may stand in the text but inside the full name.
				rest := strings.ReplaceAll(text, fullName, "")
				for _, g := range gamedata.ModuleGroups() {
					if strings.Contains(rest, g.Name()) {
						t.Errorf("%q gives the kind's own name %q as a module's name", text, g.Name())
					}
				}
			}
		})
	}
}
