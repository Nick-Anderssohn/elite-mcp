package statetools_test

import (
	"slices"
	"strings"
	"testing"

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
