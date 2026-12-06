package gamedata

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// checkEffectRows checks what is particular to the experimental effects
// table: every symbol is an effect's; every effect names at least one module
// group that exists, and every ingredient is a material of the materials
// table; names are trimmed; and no two effects of a group share a name or a
// symbol. The loader refuses a symbol given twice or a group that does not
// exist.
func checkEffectRows(t *testing.T, rows []row) {
	idx, err := loadEffects(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.bySymbol) != len(rows) {
		t.Errorf("%d effects read from %d rows", len(idx.bySymbol), len(rows))
	}
	for _, e := range idx.bySymbol {
		if !strings.HasPrefix(e.Symbol, "special_") {
			t.Errorf("symbol %q is not an effect's", e.Symbol)
		}
		if e.Name == "" || e.Name != strings.TrimSpace(e.Name) {
			t.Errorf("effect %s: name %q is empty or not trimmed", e.Symbol, e.Name)
		}
		if len(e.Groups) == 0 {
			t.Errorf("effect %s names no module group", e.Symbol)
		}
		for _, in := range e.Ingredients {
			if _, ok := MaterialBySymbol(in.Material); !ok {
				t.Errorf("effect %s: %s is not in the materials table", e.Symbol, in.Material)
			}
		}
	}
	for g, effects := range idx.byGroup {
		seen := map[string]string{}
		for _, e := range effects {
			for _, n := range []string{e.Name, e.Symbol} {
				k := strings.Join(wordsOf(n), "")
				if other, dup := seen[k]; dup && other != e.Symbol {
					t.Errorf("group %s: %q names both %s and %s", g, n, other, e.Symbol)
				}
				seen[k] = e.Symbol
			}
		}
	}
}

// TestExperimentalEffect checks the lookups of an effect: by its symbol in
// any of the journal's forms, and by a typed name within a module group,
// loosely or by words; an effect of another group and an unknown one get the
// group's effects; and an effect with no agreed recipe has none.
func TestExperimentalEffect(t *testing.T) {
	massManager := Effect{
		Symbol: "special_fsd_heavy", Name: "Mass Manager", Groups: []ModuleGroup{"frame_shift_drive"},
		Ingredients: []Ingredient{{"disruptedwakeechoes", 5}, {"galvanisingalloys", 3}, {"hyperspacetrajectories", 1}},
	}
	// notFound checks that typed finds nothing on g, and that the
	// suggestions are the name of every effect of g.
	notFound := func(t *testing.T, g ModuleGroup, typed string) {
		t.Helper()
		var want []string
		for _, e := range EffectsFor(g) {
			want = append(want, e.Name)
		}
		e, ok, sugg := FindEffect(g, typed)
		if ok || e.Symbol != "" || len(want) == 0 || !slices.Equal(sugg, want) {
			t.Errorf("FindEffect(%s, %q) = %q, %v, %q, want not found and every effect of the group %q", g, typed, e.Symbol, ok, sugg, want)
		}
	}
	t.Run("by_symbol", func(t *testing.T) {
		for _, s := range []string{"special_fsd_heavy", "Special_FSD_Heavy", "$special_fsd_heavy_name;"} {
			if e, ok := EffectBySymbol(s); !ok || !reflect.DeepEqual(e, massManager) {
				t.Errorf("EffectBySymbol(%q) = %+v, %v, want %+v", s, e, ok, massManager)
			}
		}
		if e, ok := EffectBySymbol("special_made_up"); ok {
			t.Errorf("EffectBySymbol(special_made_up) = %+v, want not found", e)
		}
	})
	t.Run("find_in_group", func(t *testing.T) {
		for _, typed := range []string{"Mass Manager", "mass-manager", "special_fsd_heavy"} {
			if e, ok, sugg := FindEffect("frame_shift_drive", typed); !ok || !reflect.DeepEqual(e, massManager) || sugg != nil {
				t.Errorf("FindEffect(frame_shift_drive, %q) = %+v, %v, %q, want Mass Manager", typed, e, ok, sugg)
			}
		}
		if e, ok, _ := FindEffect("thrusters", "Drag Drives"); !ok || e.Symbol != "special_engine_overloaded" {
			t.Errorf("FindEffect(thrusters, Drag Drives) = %q, %v, want special_engine_overloaded", e.Symbol, ok)
		}
		// One name, two symbols: the group decides.
		if e, ok, _ := FindEffect("shield_booster", "Thermo Block"); !ok || e.Symbol != "special_shieldbooster_thermic" {
			t.Errorf("FindEffect(shield_booster, Thermo Block) = %q, %v, want special_shieldbooster_thermic", e.Symbol, ok)
		}
		if e, ok, _ := FindEffect("shield_generator", "Thermo Block"); !ok || e.Symbol != "special_shield_thermic" {
			t.Errorf("FindEffect(shield_generator, Thermo Block) = %q, %v, want special_shield_thermic", e.Symbol, ok)
		}
	})
	t.Run("find_by_words_in_group", func(t *testing.T) {
		if e, ok, _ := FindEffect("thrusters", "Distributors"); !ok || e.Symbol != "special_engine_haulage" {
			t.Errorf("FindEffect(thrusters, Distributors) = %q, %v, want special_engine_haulage", e.Symbol, ok)
		}
		if e, ok, _ := FindEffect("frame_shift_drive", "Mass"); !ok || e.Symbol != "special_fsd_heavy" {
			t.Errorf("FindEffect(frame_shift_drive, Mass) = %q, %v, want special_fsd_heavy", e.Symbol, ok)
		}
	})
	t.Run("only_for_another_group", func(t *testing.T) {
		notFound(t, "thrusters", "Mass Manager")
		notFound(t, "thrusters", "special_fsd_heavy")
	})
	t.Run("unknown_gets_suggestions", func(t *testing.T) {
		notFound(t, "frame_shift_drive", "Made Up Effect")
		if e, ok, sugg := FindEffect("cargo_hatch", "Anything"); ok || sugg != nil {
			t.Errorf("FindEffect on a group that takes no effect = %+v, %v, %q, want nothing", e, ok, sugg)
		}
	})
	t.Run("no_agreed_recipe", func(t *testing.T) {
		e, ok := EffectBySymbol("special_plasma_slug")
		if !ok || len(e.Ingredients) != 0 || e.Unsure == "" {
			t.Errorf("EffectBySymbol(special_plasma_slug) = %+v, %v, want an effect with no recipe, marked unsure", e, ok)
		}
	})
	t.Run("returns_new_slices", func(t *testing.T) {
		a, _ := EffectBySymbol("special_fsd_heavy")
		a.Groups[0] = "armour"
		a.Ingredients[0].Count = 99
		if b, _ := EffectBySymbol("special_fsd_heavy"); !reflect.DeepEqual(b, massManager) {
			t.Errorf("changing a returned effect changed the table: %+v", b)
		}
	})
	t.Run("all_and_for_a_group", func(t *testing.T) {
		if n := len(AllEffects()); n != 87 {
			t.Errorf("AllEffects() = %d effects, want 87", n)
		}
		var names []string
		for _, e := range EffectsFor("frame_shift_drive") {
			names = append(names, e.Name)
		}
		if want := []string{"Deep Charge", "Double Braced", "Mass Manager", "Stripped Down", "Thermal Spread"}; !slices.Equal(names, want) {
			t.Errorf("EffectsFor(frame_shift_drive) names %q, want %q", names, want)
		}
	})
}
