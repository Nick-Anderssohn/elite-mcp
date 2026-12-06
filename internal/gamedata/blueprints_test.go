package gamedata

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The game's ids of the blueprints these tests name, as EDDI's
// DataDefinitions/Blueprint.cs gives them.
const (
	fsdLongRangeGrade4     BlueprintID = 128673693
	fsdLongRangeGrade5     BlueprintID = 128673694
	chaffLightWeightGrade1 BlueprintID = 128731476
	// weaponRapidFireGrade1 names no single kind of module: it is held on
	// its family's own row.
	weaponRapidFireGrade1 BlueprintID = 128988383
)

// families2026 are the blueprints of 2026: EDDI gives their ids and names
// and no recipe. Each is marked unsure.
var families2026 = []string{
	"cargorackextended", "cargorackincreasedcapacity", "fragmentcannondoublescreaming", "fuelscoopefficiency",
	"laserthermalplasmaconversion", "modulereinforcementheavyduty", "multicannonrapid", "powerdistributorbalanced",
	"powerdistributorsupportfocused", "railgunlongshot", "seekermissilerackdrag",
}

// checkBlueprintRows checks what is particular to the blueprints table: the
// 74 families and 856 ids of EDDI; every ingredient is a material of the
// materials table; every family fits at least one module group, and has an
// English name, trimmed, on every group it fits; no two blueprints of a group
// share a name or a journal name; every grade is 1 to 5 and none above the
// top grade; and only a row marked unsure has a Merc Coin cost. The loader
// refuses an id or a journal name given twice, and a row of the wrong kind.
func checkBlueprintRows(t *testing.T, rows []row) {
	idx, err := loadBlueprints(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.families) != 74 {
		t.Errorf("%d families, want 74", len(idx.families))
	}
	if len(idx.byID) != 856 {
		t.Errorf("%d ids, want 856", len(idx.byID))
	}
	for _, f := range idx.families {
		if len(f.groups) == 0 {
			t.Errorf("family %s fits no module group", f.key)
		}
		for _, name := range append([]string{f.name}, valuesOf(f.names)...) {
			if name == "" || name != strings.TrimSpace(name) {
				t.Errorf("family %s: name %q is empty or not trimmed", f.key, name)
			}
		}
		for _, g := range f.groups {
			if f.names[g] == "" {
				t.Errorf("family %s has no English name on %s", f.key, g)
			}
		}
		for _, g := range f.grades {
			if g.Grade < MinBlueprintGrade || g.Grade > f.topGrade || len(g.Ingredients) == 0 {
				t.Errorf("family %s: grade %d is outside 1 to %d, or has no ingredient", f.key, g.Grade, f.topGrade)
			}
			if g.MercCoin < 0 || (g.MercCoin > 0 && f.unsure == "") {
				t.Errorf("family %s, grade %d: a Merc Coin cost of %d on a row not marked unsure", f.key, g.Grade, g.MercCoin)
			}
			for _, in := range g.Ingredients {
				if _, ok := MaterialBySymbol(in.Material); !ok {
					t.Errorf("family %s, grade %d: %s is not in the materials table", f.key, g.Grade, in.Material)
				}
			}
		}
	}
	for g, fams := range idx.byGroup {
		seen := map[string]string{}
		for _, f := range fams {
			for _, n := range append([]string{f.names[g], f.key}, f.codes[g]...) {
				k := strings.Join(wordsOf(n), "")
				if other, dup := seen[k]; dup && other != f.key {
					t.Errorf("group %s: %q names both %s and %s", g, n, other, f.key)
				}
				seen[k] = f.key
			}
		}
	}
	families := 0
	for _, r := range rows {
		if r.fields["module_group"] == "" {
			families++
		}
	}
	if families != len(idx.families) {
		t.Errorf("%d family rows, but %d families were read", families, len(idx.families))
	}
}

// valuesOf returns the values of a map of names.
func valuesOf(m map[ModuleGroup]string) []string {
	var out []string
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

// TestBlueprintByJournal checks the lookup of a blueprint a journal line
// names: by its id first, and by its name when the id is unknown, whatever
// its capitals and underscores, as a family's name or as a per-module name.
func TestBlueprintByJournal(t *testing.T) {
	t.Run("by_id", func(t *testing.T) {
		b, ok := BlueprintByJournal(fsdLongRangeGrade4, "")
		if !ok || b.Key != "fsdlongrange" || b.Name != "Increased FSD Range" || !slices.Equal(b.Groups, []ModuleGroup{"frame_shift_drive"}) || b.TopGrade != 5 {
			t.Errorf("BlueprintByJournal(%d) = %+v, %v, want Increased FSD Range on frame_shift_drive", fsdLongRangeGrade4, b, ok)
		}
		b, ok = BlueprintByJournal(chaffLightWeightGrade1, "")
		if !ok || b.Key != "misclightweight" || b.Name != "Light Weight Chaff Launcher" {
			t.Errorf("BlueprintByJournal(%d) = %q %q, %v, want misclightweight named for the chaff launcher", chaffLightWeightGrade1, b.Key, b.Name, ok)
		}
		b, ok = BlueprintByJournal(weaponRapidFireGrade1, "")
		if !ok || b.Key != "weaponrapidfire" || b.Name != "Rapid Fire Modification" {
			t.Errorf("BlueprintByJournal(%d) = %q %q, %v, want weaponrapidfire with its family's name", weaponRapidFireGrade1, b.Key, b.Name, ok)
		}
	})
	t.Run("by_name_with_underscore", func(t *testing.T) {
		b, ok := BlueprintByJournal(0, "FSD_LongRange")
		if !ok || b.Key != "fsdlongrange" || b.Name != "Increased FSD Range" {
			t.Errorf("BlueprintByJournal(FSD_LongRange) = %q %q, %v, want fsdlongrange", b.Key, b.Name, ok)
		}
	})
	t.Run("by_name_in_other_capitals", func(t *testing.T) {
		for _, name := range []string{"fsd_longrange", "FSD_LONGRANGE", "FSDLongRange", " fsdlongrange "} {
			if b, ok := BlueprintByJournal(1, name); !ok || b.Key != "fsdlongrange" {
				t.Errorf("BlueprintByJournal(%q) = %q, %v, want fsdlongrange", name, b.Key, ok)
			}
		}
	})
	t.Run("per_module_name_finds_the_shared_family", func(t *testing.T) {
		b, ok := BlueprintByJournal(0, "ChaffLauncher_LightWeight")
		if !ok || b.Key != "misclightweight" || b.Name != "Miscellaneous Light Weight" || !slices.Contains(b.Groups, "chaff_launcher") || !slices.Contains(b.Groups, "life_support") {
			t.Errorf("BlueprintByJournal(ChaffLauncher_LightWeight) = %+v, %v, want the family misclightweight with its own name and every group", b, ok)
		}
		if b, ok := BlueprintByJournal(0, "Misc_LightWeight"); !ok || b.Key != "misclightweight" {
			t.Errorf("BlueprintByJournal(Misc_LightWeight) = %q, %v, want misclightweight", b.Key, ok)
		}
	})
	t.Run("id_wins_over_name", func(t *testing.T) {
		b, ok := BlueprintByJournal(fsdLongRangeGrade5, "Armour_HeavyDuty")
		if !ok || b.Key != "fsdlongrange" {
			t.Errorf("BlueprintByJournal(%d, Armour_HeavyDuty) = %q, %v, want the id's fsdlongrange", fsdLongRangeGrade5, b.Key, ok)
		}
	})
	t.Run("unknown", func(t *testing.T) {
		for _, name := range []string{"Made_Up", ""} {
			if b, ok := BlueprintByJournal(1, name); ok {
				t.Errorf("BlueprintByJournal(1, %q) = %+v, want not found", name, b)
			}
		}
	})
	t.Run("returns_new_slices", func(t *testing.T) {
		a, _ := BlueprintByJournal(fsdLongRangeGrade5, "")
		a.Groups[0] = "armour"
		a.Grades[0].Ingredients[0].Count = 99
		b, _ := BlueprintByJournal(fsdLongRangeGrade5, "")
		if b.Groups[0] != "frame_shift_drive" || b.Grades[0].Ingredients[0].Count != 1 {
			t.Errorf("changing a returned blueprint changed the table: %+v", b)
		}
	})
}

// TestFindBlueprint checks the lookup of a typed blueprint within a module
// group: by its English name, loosely; by the journal's name; and by words
// that fit one name of the group only. Words that fit two names, a blueprint
// of another group and an unknown one get every blueprint of the group.
func TestFindBlueprint(t *testing.T) {
	find := func(t *testing.T, g ModuleGroup, typed, wantKey, wantName string) {
		t.Helper()
		b, ok, sugg := FindBlueprint(g, typed)
		if !ok || b.Key != wantKey || b.Name != wantName || sugg != nil {
			t.Errorf("FindBlueprint(%s, %q) = %q %q, %v, %q, want %s named %q", g, typed, b.Key, b.Name, ok, sugg, wantKey, wantName)
		}
	}
	// notFound checks that typed finds nothing on g, and that the
	// suggestions are the name of every blueprint of g.
	notFound := func(t *testing.T, g ModuleGroup, typed string) {
		t.Helper()
		var want []string
		for _, b := range BlueprintsFor(g) {
			want = append(want, b.Name)
		}
		b, ok, sugg := FindBlueprint(g, typed)
		if ok || b.Key != "" || len(want) == 0 || !slices.Equal(sugg, want) {
			t.Errorf("FindBlueprint(%s, %q) = %q, %v, %q, want not found and every blueprint of the group %q", g, typed, b.Key, ok, sugg, want)
		}
	}
	t.Run("exact", func(t *testing.T) {
		find(t, "frame_shift_drive", "Increased FSD Range", "fsdlongrange", "Increased FSD Range")
		find(t, "thrusters", "Dirty Drive Tuning", "enginedirty", "Dirty Drive Tuning")
	})
	t.Run("loose", func(t *testing.T) {
		find(t, "frame_shift_drive", "increased fsd-range", "fsdlongrange", "Increased FSD Range")
	})
	t.Run("journal_name", func(t *testing.T) {
		find(t, "frame_shift_drive", "FSD_LongRange", "fsdlongrange", "Increased FSD Range")
		find(t, "chaff_launcher", "ChaffLauncher_LightWeight", "misclightweight", "Light Weight Chaff Launcher")
		find(t, "chaff_launcher", "Misc_LightWeight", "misclightweight", "Light Weight Chaff Launcher")
	})
	t.Run("words_of_one_name", func(t *testing.T) {
		find(t, "frame_shift_drive", "Increased Range", "fsdlongrange", "Increased FSD Range")
		find(t, "power_plant", "Overcharged", "powerplantboosted", "Overcharged Power Plant")
	})
	t.Run("two_words_typed_as_one", func(t *testing.T) {
		find(t, "chaff_launcher", "Lightweight", "misclightweight", "Light Weight Chaff Launcher")
	})
	t.Run("punctuation_in_the_name", func(t *testing.T) {
		find(t, "shield_generator", "Enhanced Low Power", "shieldgeneratoroptimised", "Enhanced, Low Power Shields")
	})
	t.Run("words_that_fit_two_names", func(t *testing.T) {
		notFound(t, "frame_shift_drive", "FSD")
		notFound(t, "armour", "Resistant")
	})
	t.Run("name_is_the_one_for_the_group", func(t *testing.T) {
		find(t, "beam_laser", "Overcharged", "weaponovercharged", "Overcharged Beam Laser")
		find(t, "multi_cannon", "Overcharged", "weaponovercharged", "Overcharged Multi-Cannon")
	})
	t.Run("hand_written_name", func(t *testing.T) {
		find(t, "point_defence", "Point Defence Ammo Capacity", "miscpointdefensecapacity", "Point Defence Ammo Capacity")
		find(t, "detailed_surface_scanner", "Fast Surface Scanner", "sensorfastscan", "Fast Surface Scanner")
	})
	t.Run("only_for_another_group", func(t *testing.T) {
		notFound(t, "power_plant", "Increased FSD Range")
		notFound(t, "power_plant", "FSD_LongRange")
	})
	t.Run("unknown_gets_suggestions", func(t *testing.T) {
		notFound(t, "frame_shift_drive", "Made Up Blueprint")
		if b, ok, sugg := FindBlueprint("cargo_hatch", "Anything"); ok || sugg != nil {
			t.Errorf("FindBlueprint on a group with no blueprint = %+v, %v, %q, want nothing", b, ok, sugg)
		}
	})
}

// TestBlueprintRecipe checks what a blueprint says of its grades: a recipe
// for each grade with one, none for a grade with no agreed recipe, a Merc
// Coin cost beside the ingredients, and a top grade below five.
func TestBlueprintRecipe(t *testing.T) {
	t.Run("every_grade", func(t *testing.T) {
		b, _ := BlueprintByJournal(0, "FSD_LongRange")
		if len(b.Grades) != 5 || b.TopGrade != 5 {
			t.Fatalf("%d grades, top grade %d, want 5 and 5", len(b.Grades), b.TopGrade)
		}
		for i, g := range b.Grades {
			if g.Grade != i+1 || len(g.Ingredients) == 0 || g.MercCoin != 0 {
				t.Errorf("grade %d: %+v, want grades in order, each with ingredients and no Merc Coin", i+1, g)
			}
		}
		g3, ok := b.Recipe(3)
		want := []Ingredient{{"phosphorus", 1}, {"chemicalprocessors", 1}, {"wakesolutions", 1}}
		if !ok || !reflect.DeepEqual(g3.Ingredients, want) {
			t.Errorf("Recipe(3) = %+v, %v, want %+v", g3, ok, want)
		}
	})
	t.Run("grade_with_no_agreed_recipe", func(t *testing.T) {
		b, _ := BlueprintByJournal(0, "FuelScoopEfficiency")
		if g, ok := b.Recipe(5); ok || b.TopGrade != 5 {
			t.Errorf("fuelscoopefficiency: Recipe(5) = %+v, %v, top grade %d, want no recipe below a top grade of 5", g, ok, b.TopGrade)
		}
		b, _ = BlueprintByJournal(0, "CargoRackExtended")
		if len(b.Grades) != 0 || b.TopGrade != 5 {
			t.Errorf("cargorackextended: %d grades, top grade %d, want none and 5", len(b.Grades), b.TopGrade)
		}
		if g, ok := b.Recipe(0); ok {
			t.Errorf("Recipe(0) = %+v, want none", g)
		}
	})
	t.Run("merc_coin_cost", func(t *testing.T) {
		b, _ := BlueprintByJournal(0, "FuelScoopEfficiency")
		g, ok := b.Recipe(1)
		want := BlueprintGrade{Grade: 1, Ingredients: []Ingredient{{"phosphorus", 1}, {"gridresistors", 1}}, MercCoin: 10}
		if !ok || !reflect.DeepEqual(g, want) {
			t.Errorf("Recipe(1) = %+v, %v, want %+v", g, ok, want)
		}
	})
	t.Run("top_grade_below_five", func(t *testing.T) {
		b, ok, _ := FindBlueprint("shield_cell_bank", "Rapid Charge Shield Cell Bank")
		if !ok || b.TopGrade != 4 || len(b.Grades) != 4 {
			t.Errorf("shieldcellbankrapid: top grade %d, %d grades, want 4 and 4", b.TopGrade, len(b.Grades))
		}
		if _, ok := b.Recipe(5); ok {
			t.Error("shieldcellbankrapid has a recipe of grade 5")
		}
		b, _, _ = FindBlueprint("chaff_launcher", "Chaff Ammo Capacity")
		if b.TopGrade != 1 || len(b.Grades) != 1 {
			t.Errorf("miscchaffcapacity: top grade %d, %d grades, want 1 and 1", b.TopGrade, len(b.Grades))
		}
	})
}

// TestBlueprintsFor checks the list of a group's blueprints: each named for
// the group, in the order of those names, and none for a group with none.
func TestBlueprintsFor(t *testing.T) {
	bs := BlueprintsFor("frame_shift_drive")
	var names []string
	for _, b := range bs {
		names = append(names, b.Name)
	}
	if want := []string{"Faster FSD Boot Sequence", "Increased FSD Range", "Shielded FSD"}; !slices.Equal(names, want) {
		t.Errorf("BlueprintsFor(frame_shift_drive) names %q, want %q", names, want)
	}
	if bs := BlueprintsFor("cargo_hatch"); len(bs) != 0 {
		t.Errorf("BlueprintsFor(cargo_hatch) = %d blueprints, want none", len(bs))
	}
	if n := len(AllBlueprints()); n != 74 {
		t.Errorf("AllBlueprints() = %d, want 74", n)
	}
}

// TestUnsureBlueprintsAndEffectsAreMarked checks that the rows in doubt
// carry their reason and the others none: the blueprints of 2026, and the
// effects whose recipe the sources dispute or do not agree on.
func TestUnsureBlueprintsAndEffectsAreMarked(t *testing.T) {
	for _, b := range AllBlueprints() {
		if want := slices.Contains(families2026, b.Key); (b.Unsure != "") != want {
			t.Errorf("blueprint %s: unsure %q, want marked %v", b.Key, b.Unsure, want)
		}
	}
	unsureEffects := []string{"special_blinding_shell", "special_drag_munitions", "special_choke_canister",
		"special_feedback_cascade", "special_plasma_slug", "special_super_penetrator"}
	for _, e := range AllEffects() {
		if want := slices.Contains(unsureEffects, e.Symbol); (e.Unsure != "") != want {
			t.Errorf("effect %s: unsure %q, want marked %v", e.Symbol, e.Unsure, want)
		}
		if len(e.Ingredients) == 0 && e.Unsure == "" {
			t.Errorf("effect %s has no recipe and is not marked unsure", e.Symbol)
		}
	}
}

// TestFitsWords checks the rule by which typed words fit a name.
func TestFitsWords(t *testing.T) {
	for _, tc := range []struct {
		typed, name string
		want        bool
	}{
		{"Increased Range", "Increased FSD Range", true},
		{"Overcharged", "Overcharged Power Plant", true},
		{"Lightweight", "Light Weight Chaff Launcher", true},
		{"Enhanced Low Power", "Enhanced, Low Power Shields", true},
		{"long range", "Long-Range Sensor", true},
		{"Range Increased", "Increased FSD Range", false},
		{"Increased Rang", "Increased FSD Range", false},
		{"Range Range", "Increased FSD Range", false},
		{"", "Increased FSD Range", false},
		{" - ", "Increased FSD Range", false},
	} {
		if got := fitsWords(tc.typed, tc.name); got != tc.want {
			t.Errorf("fitsWords(%q, %q) = %v, want %v", tc.typed, tc.name, got, tc.want)
		}
	}
}
