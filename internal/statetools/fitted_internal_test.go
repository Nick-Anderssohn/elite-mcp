package statetools

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// module returns a module in its slot, as a view gives it.
func module(slot, code string) commander.Fitted {
	m, ok := gamedata.ModuleByCode(code)
	return commander.Fitted{Slot: slot, SlotKind: gamedata.SlotKindOf(slot), Code: gamedata.Normalize(code), Module: m, InTable: ok}
}

// TestFindFittedModules checks the order findFitted tries a word in: the
// slot, the module's name, the module's kind; and that it stops at the
// first that finds any.
func TestFindFittedModules(t *testing.T) {
	ship := []commander.Fitted{
		module("FrameShiftDrive", "int_hyperdrive_size5_class5"),
		module("PowerPlant", "int_powerplant_size5_class2"),
		module("MediumHardpoint1", "hpt_pulselaser_gimbal_medium"),
		module("SmallHardpoint1", "hpt_pulselaser_fixed_small"),
		module("MediumHardpoint2", "hpt_multicannon_gimbal_medium"),
		module("Slot01_Size6", "int_madeup_size6_class5"),
	}
	cases := []struct {
		name  string
		ship  []commander.Fitted
		word  string
		by    fittedBy
		found []int
	}{
		{"by_slot", ship, "mediumhardpoint2", bySlot, []int{4}},
		{"by_slot_of_a_module_no_table_knows", ship, "Slot01_Size6", bySlot, []int{5}},
		// A kind's own name is read as the kind, though a module of that
		// name is fitted: it finds every module of the kind.
		{"a_kinds_own_name", ship, "Power Plant", byKind, []int{1}},
		{"a_kinds_own_name_loosely", ship, "multicannon", byKind, []int{4}},
		{"a_kinds_own_name_with_a_final_s", []commander.Fitted{
			module("FrameShiftDrive", "int_hyperdrive_size5_class5"),
			module("Slot02_Size4", "int_hyperdrive_overcharge_size4_class5"),
			module("PowerPlant", "int_powerplant_size5_class2"),
		}, "frame shift drives", byKind, []int{0, 1}},
		// The drive with supercruise overcharge has another name than
		// "Frame Shift Drive"; its kind is the frame shift drive.
		{"by_kind", []commander.Fitted{
			module("FrameShiftDrive", "int_hyperdrive_overcharge_size5_class5"),
			module("PowerPlant", "int_powerplant_size5_class2"),
		}, "frame shift drive", byKind, []int{0}},
		// A model's full name, which is no kind's own name, finds that model
		// alone.
		{"by_name", []commander.Fitted{
			module("FrameShiftDrive", "int_hyperdrive_size5_class5"),
			module("Slot02_Size4", "int_hyperdrive_overcharge_size4_class5"),
		}, "Frame Shift Drive with Supercruise Overcharge", byName, []int{1}},
		// The slot FrameShiftDrive holds one drive; the word, which is also
		// the kind's own name read loosely, would find both.
		{"slot_wins_over_name", []commander.Fitted{
			module("FrameShiftDrive", "int_hyperdrive_size5_class5"),
			module("Slot02_Size4", "int_hyperdrive_size4_class5"),
		}, "FrameShiftDrive", bySlot, []int{0}},
		{"several_of_one_kind", ship, "pulse laser", byKind, []int{2, 3}},
		// No kind is named "limpet controller": the word names every limpet
		// controller, and finds the modules of each kind fitted.
		{"several_kinds", []commander.Fitted{
			module("Slot01_Size6", "int_dronecontrol_collection_size5_class5"),
			module("PowerPlant", "int_powerplant_size5_class2"),
			module("Slot02_Size3", "int_dronecontrol_prospector_size3_class5"),
		}, "limpet controllers", byKind, []int{0, 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := findFitted(c.ship, c.word)
			if err != nil {
				t.Fatalf("findFitted(%q): %v", c.word, err)
			}
			if got.by != c.by || !slices.Equal(got.found, c.found) {
				t.Errorf("findFitted(%q) = by %d, %v; want by %d, %v", c.word, got.by, got.found, c.by, c.found)
			}
		})
	}

	t.Run("nothing_found", func(t *testing.T) {
		_, err := findFitted(ship, "frame shfit drive")
		var none *noSuchModuleError
		if !errors.As(err, &none) {
			t.Fatalf("err = %v, want a *noSuchModuleError", err)
		}
		if !slices.Contains(none.suggestions, "Frame Shift Drive") {
			t.Errorf("suggestions = %q, want Frame Shift Drive among them", none.suggestions)
		}
		if n := len(none.suggestions); n != len(slicesCompact(none.suggestions)) {
			t.Errorf("suggestions = %q, a name given twice", none.suggestions)
		}

		_, err = findFitted(ship, "fuel scoop")
		var notFitted *notFittedError
		if !errors.As(err, &notFitted) || notFitted.word != "fuel scoop" {
			t.Errorf("err = %v, want a *notFittedError for a module that is not fitted", err)
		}

		// A cosmetic slot is never offered: the caller leaves them out.
		if _, err := findFitted(nil, "PaintJob"); err == nil {
			t.Error("findFitted found a module in no loadout")
		}
	})

	t.Run("all_words", func(t *testing.T) {
		got, err := findAllFitted(ship, []string{"pulse laser", "FrameShiftDrive", "SmallHardpoint1"})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, []int{0, 2, 3}) {
			t.Errorf("findAllFitted = %v, want each module once, in the loadout's order", got)
		}
		if _, err := findAllFitted(ship, []string{"pulse laser", "no such thing at all"}); err == nil {
			t.Error("findAllFitted found modules for a word that names nothing")
		}
	})
}

// slicesCompact returns the names of s with each one once.
func slicesCompact(s []string) []string {
	var out []string
	for _, n := range s {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// TestFindModules checks the one reading of a word as a module that the
// fitted and the stored modules share: a kind's own name as the kind, then a
// module's name, then the kinds the word names otherwise; never a module no
// table holds; and, apart from what it finds, whether the word names
// anything at all, with the closest names when it does not.
func TestFindModules(t *testing.T) {
	codes := []string{
		"int_hyperdrive_size5_class5", "int_hyperdrive_overcharge_size5_class5",
		"int_fuelscoop_size3_class5", "int_madeup_size6_class5",
	}
	at := func(codes []string) func(i int) (gamedata.Module, bool) {
		return func(i int) (gamedata.Module, bool) { return gamedata.ModuleByCode(codes[i]) }
	}

	// A kind's own name, as typed, loosely or with a final s, finds every
	// module of the kind: both drives when both are there, and either alone
	// when it is alone.
	t.Run("a_kinds_own_name", func(t *testing.T) {
		plainOnly := []string{codes[0], codes[2], codes[3]}
		for _, c := range []struct {
			codes []string
			found []int
		}{
			{codes, []int{0, 1}},
			{codes[1:], []int{0}},
			{plainOnly, []int{0}},
		} {
			for _, word := range []string{"frame shift drive", "Frame Shift Drive", "frameshiftdrive", "frame shift drives", "Frame-Shift Drives"} {
				got := findModules(word, len(c.codes), at(c.codes))
				if got.by != byKind || !slices.Equal(got.found, c.found) || !got.named {
					t.Errorf("findModules(%q) over %v = %+v; want by kind, %v, named", word, c.codes, got, c.found)
				}
			}
		}
		if got := findModules("fuelscoop", len(codes), at(codes)); got.by != byKind || !slices.Equal(got.found, []int{2}) {
			t.Errorf("findModules(fuelscoop) = %+v; want by kind, [2]", got)
		}
	})

	// Whether a word finds a module does not depend on which other modules
	// are there: over every subset of the modules, a word finds exactly the
	// modules of the subset it finds over all of them.
	t.Run("whatever_else_is_there", func(t *testing.T) {
		all := []string{
			"int_hyperdrive_size5_class5", "int_hyperdrive_overcharge_size5_class5",
			"int_hyperdrive_overcharge_overchargebooster_mkii_size5_class5",
			"int_shieldgenerator_size5_class5", "int_shieldgenerator_size5_class3_fast", "int_shieldgenerator_size5_class5_strong",
			"hpt_pulselaser_fixed_medium", "hpt_pulselaser_disruptor_fixed_medium",
		}
		words := []string{
			"frame shift drive", "frame shift drives", "Frame Shift Drive with Supercruise Overcharge", "FSD",
			"shield generator", "Bi-Weave Shield Generator", "pulse laser", "Disruptor",
		}
		for _, word := range words {
			full := findModules(word, len(all), at(all))
			if len(full.found) == 0 {
				t.Fatalf("findModules(%q) finds nothing over every module; the case tests nothing", word)
			}
			for mask := 1; mask < 1<<len(all); mask++ {
				var subset []string
				var want []int
				for i, c := range all {
					if mask&(1<<i) == 0 {
						continue
					}
					if slices.Contains(full.found, i) {
						want = append(want, len(subset))
					}
					subset = append(subset, c)
				}
				got := findModules(word, len(subset), at(subset))
				if !slices.Equal(got.found, want) {
					t.Errorf("findModules(%q) over %v finds %v, want %v, what it finds of them over every module", word, subset, got.found, want)
				}
			}
		}
	})

	// A model's full name, which is no kind's own name, finds that model
	// alone, beside the other models of its kind.
	t.Run("a_models_full_name", func(t *testing.T) {
		for _, c := range []struct {
			word  string
			codes []string
			found []int
		}{
			{"Frame Shift Drive with Supercruise Overcharge", codes, []int{1}},
			{"Bi-Weave Shield Generator", []string{"int_shieldgenerator_size5_class5", "int_shieldgenerator_size5_class3_fast", "int_shieldgenerator_size5_class5_strong"}, []int{1}},
			{"Mining Multi Limpet Controller", []string{"int_multidronecontrol_mining_size3_class3", "int_multidronecontrol_universal_size7_class5"}, []int{0}},
		} {
			if _, isKind := gamedata.ModuleGroupNamed(c.word); isKind {
				t.Fatalf("%q is a kind's own name; the case tests nothing", c.word)
			}
			if got := findModules(c.word, len(c.codes), at(c.codes)); got.by != byName || !slices.Equal(got.found, c.found) || !got.named {
				t.Errorf("findModules(%q) = %+v; want by name, %v, named", c.word, got, c.found)
			}
		}
	})

	limpets := []string{
		"int_dronecontrol_collection_size5_class5", "int_hyperdrive_size5_class5",
		"int_dronecontrol_prospector_size3_class5", "int_multidronecontrol_mining_size3_class3",
		"int_madeup_size6_class5",
	}
	// A word that several kinds share finds the modules of every one of
	// them, in their order.
	t.Run("several_kinds", func(t *testing.T) {
		got := findModules("limpet controller", len(limpets), at(limpets))
		if got.by != byKind || !slices.Equal(got.found, []int{0, 2, 3}) || !got.named {
			t.Errorf("findModules(limpet controller) = %+v; want by kind, [0 2 3], named", got)
		}
	})
	// A word whose kinds none of the modules has is named, and finds none.
	t.Run("several_kinds_none_held", func(t *testing.T) {
		got := findModules("limpet controller", len(codes), at(codes))
		if !got.named || len(got.found) != 0 || len(got.suggestions) != 0 {
			t.Errorf("findModules(limpet controller) = %+v, want named, nothing found, no suggestion", got)
		}
	})
	// A module's name that is no kind's own name is read before the kinds
	// the word fits by its words: "Mining Multi Limpet Controllers" finds
	// that model alone, though its kind holds another model, and "Shard
	// Cannon", which fits the kind Guardian Shard Cannon by its words, is
	// read as the module's name.
	t.Run("a_name_before_the_other_kinds", func(t *testing.T) {
		multi := []string{"int_multidronecontrol_mining_size3_class3", "int_multidronecontrol_universal_size7_class5", "int_dronecontrol_collection_size5_class5"}
		if got := findModules("Mining Multi Limpet Controllers", len(multi), at(multi)); got.by != byName || !slices.Equal(got.found, []int{0}) {
			t.Errorf("findModules(Mining Multi Limpet Controllers) = %+v; want by name, [0]", got)
		}
		shard := []string{"hpt_guardian_shardcannon_fixed_medium", "int_hyperdrive_size5_class5"}
		if groups, _ := gamedata.FindModuleGroups("Shard Cannon"); len(groups) == 0 {
			t.Fatal("Shard Cannon names no kind by its words; the case tests nothing")
		}
		if got := findModules("Shard Cannon", len(shard), at(shard)); got.by != byName || !slices.Equal(got.found, []int{0}) {
			t.Errorf("findModules(Shard Cannon) = %+v; want by name, [0]", got)
		}
		// Each module is in the tables, so the cases above test the order and
		// not a module no table holds.
		for _, c := range slices.Concat(multi, shard, limpets[:4]) {
			if _, ok := gamedata.ModuleByCode(c); !ok {
				t.Errorf("no table holds %s", c)
			}
		}
	})

	t.Run("named_and_none_held", func(t *testing.T) {
		got := findModules("power plant", len(codes), at(codes))
		if !got.named || len(got.found) != 0 || len(got.suggestions) != 0 {
			t.Errorf("findModules = %+v, want named, nothing found, no suggestion", got)
		}
	})
	t.Run("no_module_is_asked_about_before_the_word_is_read", func(t *testing.T) {
		if got := findModules("frame shift drive", 0, nil); !got.named || len(got.found) != 0 {
			t.Errorf("findModules over no module = %+v, want named and nothing found", got)
		}
	})
	t.Run("names_nothing", func(t *testing.T) {
		got := findModules("frame shfit drive", len(codes), at(codes))
		if got.named || len(got.found) != 0 || !slices.Contains(got.suggestions, "Frame Shift Drive") {
			t.Errorf("findModules = %+v, want not named, with Frame Shift Drive among the suggestions", got)
		}
	})
}

// TestAKindsNameFindsEveryModel checks, for five of the kinds in which one
// module is named as the kind and others are named differently, that the
// kind's own name finds a module of every name the kind holds, typed as the
// table writes it, in lower case or with a final s, and never a module of
// another kind; and that each model's full name, where it is no kind's own
// name, finds that model alone.
func TestAKindsNameFindsEveryModel(t *testing.T) {
	cases := []struct {
		name  string
		kind  gamedata.ModuleGroup
		codes map[string]string // the code of one module of every name of the kind, by name
	}{
		{"frame_shift_drive", "frame_shift_drive", map[string]string{
			"Frame Shift Drive":                                                   "int_hyperdrive_size5_class5",
			"Frame Shift Drive with Supercruise Overcharge":                       "int_hyperdrive_overcharge_size5_class5",
			"Supercharge Optimized Frame Shift Drive with Supercruise Overcharge": "int_hyperdrive_overcharge_overchargebooster_mkii_size5_class5",
		}},
		{"shield_generator", "shield_generator", map[string]string{
			"Shield Generator":           "int_shieldgenerator_size5_class5",
			"Bi-Weave Shield Generator":  "int_shieldgenerator_size5_class3_fast",
			"Prismatic Shield Generator": "int_shieldgenerator_size5_class5_strong",
		}},
		{"cargo_rack", "cargo_rack", map[string]string{
			"Cargo Rack":                     "int_cargorack_size4_class1",
			"Corrosion Resistant Cargo Rack": "int_corrosionproofcargorack_size4_class1",
		}},
		{"pulse_laser", "pulse_laser", map[string]string{
			"Pulse Laser": "hpt_pulselaser_fixed_medium",
			"Disruptor":   "hpt_pulselaser_disruptor_fixed_medium",
		}},
		{"thrusters", "thrusters", map[string]string{
			"Thrusters":                      "int_engine_size5_class5",
			"Enhanced Performance Thrusters": "int_engine_size3_class5_fast",
			"Gravity Optimized Thrusters":    "int_engine_size5_class5_gravityoptimised_mkii",
			"Agile Boost Thrusters":          "int_mkiiagileboost_engine_size5_class5",
		}},
	}
	// Modules of other kinds, among them a burst laser, whose code starts
	// as a pulse laser's does, and a fuel scoop.
	others := []string{"hpt_pulselaserburst_fixed_medium", "int_fuelscoop_size3_class5", "int_powerplant_size5_class2", "int_madeup_size6_class5"}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var codes []string
			var names []string
			for name := range c.codes {
				names = append(names, name)
			}
			slices.Sort(names)
			for _, name := range names {
				code := c.codes[name]
				m, ok := gamedata.ModuleByCode(code)
				if !ok || m.Name != name || m.Group != c.kind {
					t.Fatalf("%s is %+v, %v in the module table, want a %s of the kind %s", code, m, ok, name, c.kind)
				}
				codes = append(codes, code)
			}
			if _, ok := c.codes[c.kind.Name()]; !ok {
				t.Fatalf("no module of the kind's own name, %s, is among the modules; the case tests nothing", c.kind.Name())
			}
			// The kind's modules come after the others, so that a word that
			// found the others too would be seen.
			all := slices.Concat(others, codes)
			at := func(i int) (gamedata.Module, bool) { return gamedata.ModuleByCode(all[i]) }
			var want []int
			for i := range codes {
				want = append(want, len(others)+i)
			}
			// The name with a final s, or, for Thrusters, without one.
			otherS := c.kind.Name() + "s"
			if trimmed, ok := strings.CutSuffix(c.kind.Name(), "s"); ok {
				otherS = trimmed
			}
			for _, word := range []string{c.kind.Name(), strings.ToLower(c.kind.Name()), otherS} {
				got := findModules(word, len(all), at)
				if got.by != byKind || !slices.Equal(got.found, want) || !got.named {
					t.Errorf("findModules(%q) = %+v; want by kind, %v: a module of every name of the kind", word, got, want)
				}
			}
			for i, name := range names {
				if name == c.kind.Name() {
					continue
				}
				if _, isKind := gamedata.ModuleGroupNamed(name); isKind {
					t.Fatalf("%q is a kind's own name", name)
				}
				got := findModules(name, len(all), at)
				if got.by != byName || !slices.Equal(got.found, []int{len(others) + i}) {
					t.Errorf("findModules(%q) = %+v; want by name, [%d]: that model alone", name, got, len(others)+i)
				}
			}
		})
	}
}
