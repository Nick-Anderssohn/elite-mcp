package statetools

import (
	"errors"
	"slices"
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
		{"by_name", ship, "Power Plant", byName, []int{1}},
		{"by_name_loosely", ship, "multicannon", byName, []int{4}},
		// The drive with supercruise overcharge has another name than
		// "Frame Shift Drive", which the word matches exactly; its kind is
		// the frame shift drive.
		{"by_kind", []commander.Fitted{
			module("FrameShiftDrive", "int_hyperdrive_overcharge_size5_class5"),
			module("PowerPlant", "int_powerplant_size5_class2"),
		}, "frame shift drive", byKind, []int{0}},
		// The slot FrameShiftDrive holds one drive; by name the word would
		// find both.
		{"slot_wins_over_name", []commander.Fitted{
			module("FrameShiftDrive", "int_hyperdrive_size5_class5"),
			module("Slot02_Size4", "int_hyperdrive_size4_class5"),
		}, "FrameShiftDrive", bySlot, []int{0}},
		{"several_of_one_kind", ship, "pulse laser", byName, []int{2, 3}},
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
// fitted and the stored modules share: by name, then by kind; never a module
// no table holds; and, apart from what it finds, whether the word names
// anything at all, with the closest names when it does not.
func TestFindModules(t *testing.T) {
	codes := []string{
		"int_hyperdrive_size5_class5", "int_hyperdrive_overcharge_size5_class5",
		"int_fuelscoop_size3_class5", "int_madeup_size6_class5",
	}
	at := func(codes []string) func(i int) (gamedata.Module, bool) {
		return func(i int) (gamedata.Module, bool) { return gamedata.ModuleByCode(codes[i]) }
	}
	cases := []struct {
		name  string
		codes []string
		word  string
		by    fittedBy
		found []int
	}{
		{"by_name", codes, "Frame Shift Drive", byName, []int{0}},
		{"by_kind", codes[1:], "frame shift drive", byKind, []int{0}},
		{"by_name_loosely", codes, "fuelscoop", byName, []int{2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := findModules(c.word, len(c.codes), at(c.codes))
			if got.by != c.by || !slices.Equal(got.found, c.found) || !got.named {
				t.Errorf("findModules(%q) = %+v; want by %d, %v, named", c.word, got, c.by, c.found)
			}
		})
	}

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
	// A module's name is read before the kinds: "Mining Multi Limpet
	// Controller" finds that model alone, though its kind holds another
	// model, and "Pulse Laser" the pulse laser and not the Disruptor.
	t.Run("a_name_before_the_kinds", func(t *testing.T) {
		multi := []string{"int_multidronecontrol_mining_size3_class3", "int_multidronecontrol_universal_size7_class5", "int_dronecontrol_collection_size5_class5"}
		if got := findModules("Mining Multi Limpet Controllers", len(multi), at(multi)); got.by != byName || !slices.Equal(got.found, []int{0}) {
			t.Errorf("findModules(Mining Multi Limpet Controllers) = %+v; want by name, [0]", got)
		}
		lasers := []string{"hpt_pulselaser_disruptor_fixed_medium", "hpt_pulselaser_fixed_medium"}
		if got := findModules("pulse laser", len(lasers), at(lasers)); got.by != byName || !slices.Equal(got.found, []int{1}) {
			t.Errorf("findModules(pulse laser) = %+v; want by name, [1]", got)
		}
		// Each module is in the tables, so the cases above test the order and
		// not a module no table holds.
		for _, c := range slices.Concat(multi, lasers, limpets[:4]) {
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
