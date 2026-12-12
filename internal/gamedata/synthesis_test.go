package gamedata

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// synthesisInDoubt are the eight rows of the synthesis table in doubt, by
// key, each with the ingredients of EDEngineer's that the sources dispute
// and that the row holds, by the materials table's name.
var synthesisInDoubt = map[string][]Ingredient{
	"guardian_plasma_charger_munitions/premium": {{"phasealloys", 2}, {"guardian_powercell", 2}},
	"guardian_gauss_cannon_munitions/basic":     {{"guardian_powerconduit", 3}},
	"ax_remote_flak_munitions/premium":          {{"tg_wreckagecomponents", 1}},
	"chaff_launcher/premium":                    {{"thermicalloys", 2}},
	"flechette_launcher_munitions/premium":      {{"electrochemicalarrays", 9}, {"mechanicalcomponents", 5}},
	"enzyme_missile_launcher_munitions/premium": {{"tg_propulsionelement", 6}, {"tg_weaponparts", 5}},
	"ax_small_calibre_munitions/basic":          {{"sulphur", 2}},
	"enzyme_missile_launcher_munitions/basic":   {{"tg_weaponparts", 3}},
}

// synthesisKey is a recipe's key in the table and the manifest: its kind
// and its grade.
func synthesisKey(r SynthesisRecipe) string {
	return r.Kind + keySeparator + r.Grade
}

// recipeOf returns the recipe of a kind and a grade, or fails the test.
func recipeOf(t *testing.T, kind, grade string) SynthesisRecipe {
	t.Helper()
	for _, r := range AllSynthesisRecipes() {
		if r.Kind == kind && r.Grade == grade {
			return r
		}
	}
	t.Fatalf("no recipe %s/%s", kind, grade)
	return SynthesisRecipe{}
}

// checkSynthesisRows checks what is particular to the synthesis table, and
// holds the copy to the figures read in EDEngineer's file: 65 rows; 23
// kinds, each with a basic row, 21 with all three grades and two with basic
// alone; 272 ingredients over 57 distinct symbols, every one in the
// materials table; counts that sum to 807, and to 194, 257 and 356 by grade;
// 18 rows with no effect, all basic; and exactly the eight rows in doubt.
func checkSynthesisRows(t *testing.T, rows []row) {
	idx, err := loadSynthesis(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 65 || len(idx.recipes) != 65 {
		t.Errorf("%d rows and %d recipes, want 65", len(rows), len(idx.recipes))
	}
	grades := map[string][]string{}
	ingredients := 0
	symbols := map[string]bool{}
	sums := map[string]int{}
	noEffect, noEffectBasic := 0, 0
	var inDoubt []string
	for _, r := range idx.recipes {
		grades[r.Kind] = append(grades[r.Kind], r.Grade)
		for _, v := range []string{r.KindName, r.Effect, r.Unsure} {
			if v != strings.TrimSpace(v) || strings.EqualFold(v, "none") {
				t.Errorf("%s: %q is not trimmed, or is the word None", synthesisKey(r), v)
			}
		}
		for _, in := range r.Ingredients {
			ingredients++
			symbols[in.Material] = true
			sums[r.Grade] += in.Count
			if _, ok := MaterialBySymbol(in.Material); !ok {
				t.Errorf("%s: %s is not in the materials table", synthesisKey(r), in.Material)
			}
		}
		if r.Effect == "" {
			noEffect++
			if r.Grade == "basic" {
				noEffectBasic++
			}
		}
		if r.Unsure != "" {
			inDoubt = append(inDoubt, synthesisKey(r))
		}
	}
	all, basicOnly := 0, 0
	for kind, g := range grades {
		switch {
		case slices.Equal(g, synthesisGrades):
			all++
		case slices.Equal(g, []string{"basic"}):
			basicOnly++
		default:
			t.Errorf("kind %s has the grades %q, want all three or basic alone", kind, g)
		}
	}
	if len(grades) != 23 || all != 21 || basicOnly != 2 {
		t.Errorf("%d kinds, %d with all three grades and %d with basic alone, want 23, 21 and 2", len(grades), all, basicOnly)
	}
	if ingredients != 272 || len(symbols) != 57 {
		t.Errorf("%d ingredients over %d symbols, want 272 over 57", ingredients, len(symbols))
	}
	if want := map[string]int{"basic": 194, "standard": 257, "premium": 356}; !reflect.DeepEqual(sums, want) {
		t.Errorf("the counts sum to %v by grade, want %v", sums, want)
	}
	if sums["basic"]+sums["standard"]+sums["premium"] != 807 {
		t.Errorf("the counts sum to %d, want 807", sums["basic"]+sums["standard"]+sums["premium"])
	}
	if noEffect != 18 || noEffectBasic != 18 {
		t.Errorf("%d rows with no effect, %d of them basic, want 18 and 18", noEffect, noEffectBasic)
	}
	var want []string
	for k := range synthesisInDoubt {
		want = append(want, k)
	}
	slices.Sort(want)
	slices.Sort(inDoubt)
	if !slices.Equal(inDoubt, want) {
		t.Errorf("the rows in doubt are %q, want %q", inDoubt, want)
	}
}

// TestSynthesisRecipes checks that a recipe reads as EDEngineer gives it,
// with its ingredients by the materials table's symbols, and the rows in
// doubt, the order, the grades and the copies.
func TestSynthesisRecipes(t *testing.T) {
	t.Run("a_recipe", func(t *testing.T) {
		want := SynthesisRecipe{
			Kind: "fsd_injection", KindName: "FSD Injection", Grade: "standard", Effect: "+50% Jump Range",
			Ingredients: []Ingredient{{"carbon", 1}, {"vanadium", 1}, {"germanium", 1}, {"cadmium", 1}, {"niobium", 1}},
		}
		if got := recipeOf(t, "fsd_injection", "standard"); !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
		limpets := SynthesisRecipe{
			Kind: "limpets", KindName: "Limpets", Grade: "basic", Effect: "4 Limpets, Cargo Hold Required",
			Ingredients: []Ingredient{{"iron", 10}, {"nickel", 10}},
		}
		if got := recipeOf(t, "limpets", "basic"); !reflect.DeepEqual(got, limpets) {
			t.Errorf("got %+v, want %+v", got, limpets)
		}
	})
	t.Run("no_effect_where_edengineer_says_none", func(t *testing.T) {
		if r := recipeOf(t, "guardian_gauss_cannon_munitions", "basic"); r.Effect != "" {
			t.Errorf("Guardian Gauss Cannon Munitions, basic, has the effect %q, want none", r.Effect)
		}
		if r := recipeOf(t, "ax_explosive_munitions", "standard"); r.Effect != "+5% Damage" {
			t.Errorf("AX Explosive Munitions, standard, has the effect %q, want +5%% Damage as EDEngineer writes it", r.Effect)
		}
		for _, r := range AllSynthesisRecipes() {
			if strings.EqualFold(r.Effect, "none") {
				t.Errorf("%s has the effect %q", synthesisKey(r), r.Effect)
			}
		}
	})
	// The six names of EDEngineer that differ from the materials table's
	// are the table's symbols, and so read by the table's names.
	t.Run("the_six_names", func(t *testing.T) {
		for _, tc := range []struct{ kind, grade, symbol, name string }{
			{"enzyme_missile_launcher_munitions", "basic", "tg_biomechanicalconduits", "Thargoid Bio-Mechanical Conduits"},
			{"guardian_gauss_cannon_munitions", "basic", "guardian_sentinel_wreckagecomponents", "Guardian Sentinel Wreckage Components"},
			{"ax_explosive_munitions", "basic", "tg_propulsionelement", "Thargoid Propulsion Element"},
			{"ax_remote_flak_munitions", "standard", "unknowntechnologycomponents", "Thargoid Technology Components"},
			{"ax_small_calibre_munitions", "basic", "tg_weaponparts", "Thargoid Weapon Parts"},
			{"ax_remote_flak_munitions", "standard", "tg_wreckagecomponents", "Thargoid Wreckage Components"},
		} {
			r := recipeOf(t, tc.kind, tc.grade)
			if !slices.ContainsFunc(r.Ingredients, func(in Ingredient) bool { return in.Material == tc.symbol }) {
				t.Errorf("%s/%s does not hold %s", tc.kind, tc.grade, tc.symbol)
			}
			if m, ok := MaterialBySymbol(tc.symbol); !ok || m.Name != tc.name {
				t.Errorf("the materials table names %s %q, want %q", tc.symbol, m.Name, tc.name)
			}
		}
	})
	t.Run("rows_in_doubt", func(t *testing.T) {
		n := 0
		for _, r := range AllSynthesisRecipes() {
			disputed, ok := synthesisInDoubt[synthesisKey(r)]
			if !ok {
				if r.Unsure != "" {
					t.Errorf("%s is in doubt: %q", synthesisKey(r), r.Unsure)
				}
				continue
			}
			n++
			if !strings.HasPrefix(r.Unsure, "The sources disagree on the recipe: ") {
				t.Errorf("%s: the reason %q does not say that the sources disagree on the recipe", synthesisKey(r), r.Unsure)
			}
			for _, w := range []string{"EDEngineer", "EliteDangerousCore", "the community wiki", "which the row follows"} {
				if !strings.Contains(r.Unsure, w) {
					t.Errorf("%s: the reason %q does not say %q", synthesisKey(r), r.Unsure, w)
				}
			}
			for _, d := range disputed {
				if !slices.Contains(r.Ingredients, d) {
					t.Errorf("%s does not hold EDEngineer's %d %s", synthesisKey(r), d.Count, d.Material)
				}
				m, _ := MaterialBySymbol(d.Material)
				if w := fmt.Sprintf("%d %s", d.Count, m.Name); !strings.Contains(r.Unsure, w) {
					t.Errorf("%s: the reason %q does not say %q", synthesisKey(r), r.Unsure, w)
				}
			}
		}
		if n != len(synthesisInDoubt) {
			t.Errorf("%d rows in doubt, want %d", n, len(synthesisInDoubt))
		}
	})
	t.Run("order", func(t *testing.T) {
		all := AllSynthesisRecipes()
		if len(all) != 65 {
			t.Fatalf("%d recipes, want 65", len(all))
		}
		if first, last := synthesisKey(all[0]), synthesisKey(all[len(all)-1]); first != "afm_refill/basic" || last != "srv_repair/premium" {
			t.Errorf("the first recipe is %s and the last %s, want afm_refill/basic and srv_repair/premium", first, last)
		}
		for i := 1; i < len(all); i++ {
			a, b := all[i-1], all[i]
			an, bn := strings.ToLower(a.KindName), strings.ToLower(b.KindName)
			if an > bn || an == bn && slices.Index(synthesisGrades, a.Grade) >= slices.Index(synthesisGrades, b.Grade) {
				t.Errorf("%s comes before %s", synthesisKey(a), synthesisKey(b))
			}
		}
		// Without regard to case, "SRV Repair" comes after "Small Calibre
		// Munitions".
		if i, j := slices.IndexFunc(all, func(r SynthesisRecipe) bool { return r.Kind == "small_calibre_munitions" }),
			slices.IndexFunc(all, func(r SynthesisRecipe) bool { return r.Kind == "srv_ammo_restock" }); i > j {
			t.Error("SRV Ammo Restock comes before Small Calibre Munitions")
		}
	})
	t.Run("grades", func(t *testing.T) {
		if got := SynthesisGrades(); !slices.Equal(got, []string{"basic", "standard", "premium"}) {
			t.Errorf("SynthesisGrades() = %q, want basic, standard and premium", got)
		}
		for _, r := range AllSynthesisRecipes() {
			if !slices.Contains(SynthesisGrades(), r.Grade) {
				t.Errorf("%s: grade %q", synthesisKey(r), r.Grade)
			}
		}
	})
	t.Run("copies", func(t *testing.T) {
		a := AllSynthesisRecipes()
		a[0].Ingredients[0] = Ingredient{"changed", 99}
		a[0].KindName = "changed"
		if b := AllSynthesisRecipes(); b[0].Ingredients[0].Material == "changed" || b[0].KindName == "changed" {
			t.Error("changing a returned recipe changed the table")
		}
		g := SynthesisGrades()
		g[0] = "changed"
		if SynthesisGrades()[0] != "basic" {
			t.Error("changing the returned grades changed them")
		}
		k := SynthesisKindsNotInTable()
		k[0] = "changed"
		if SynthesisKindsNotInTable()[0] == "changed" {
			t.Error("changing the returned kinds changed them")
		}
		_, names := FindSynthesisKinds("nothing of the table")
		names[0] = "changed"
		if _, again := FindSynthesisKinds("nothing of the table"); again[0] == "changed" {
			t.Error("changing the returned names changed them")
		}
	})
}

// TestSynthesisIsCopiedFromEDEngineerAlone checks the manifest's entry of
// the synthesis table: every copied column is EDEngineer's, from
// blueprints.json; the reasons are written by hand from EDEngineer, the wiki
// and EliteDangerousCore's synthesis file, which is a source used to check
// only and says that nothing is copied from it; no row is written by hand;
// and the note of the reasons names exactly the rows in doubt.
func TestSynthesisIsCopiedFromEDEngineerAlone(t *testing.T) {
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := man.Tables["synthesis"]
	if !ok {
		t.Fatal("the manifest has no entry for the synthesis table")
	}
	for c, mc := range entry.Columns {
		if c == "unsure" {
			continue
		}
		if mc.Source != "edengineer" || mc.Path != "EDEngineer/Resources/Data/blueprints.json" || mc.Note == "" {
			t.Errorf("column %s is copied from %q at %q, want edengineer at EDEngineer/Resources/Data/blueprints.json, with a note", c, mc.Source, mc.Path)
		}
	}
	if !strings.Contains(entry.Columns["ingredients"].Note, "EDEngineer/Resources/Data/entryData.json") {
		t.Error("the note of the ingredients does not name entryData.json, through which a name becomes a symbol")
	}
	reasons := entry.Columns["unsure"]
	if !reasons.WrittenByHand || reasons.Source != "" {
		t.Errorf("the reasons are %+v, want them written by hand", reasons)
	}
	if got := slices.Sorted(slices.Values(reasons.AgreeingSources)); !slices.Equal(got, []string{"edengineer", "elitedangerouscore-synthesis", "wiki"}) {
		t.Errorf("the reasons rest on %q, want edengineer, elitedangerouscore-synthesis and wiki", got)
	}
	for _, s := range reasons.AgreeingSources {
		if s != "edengineer" && man.Sources[s].Use != "check" {
			t.Errorf("source %s, which the reasons rest on, has use %q, want check", s, man.Sources[s].Use)
		}
	}
	src := man.Sources["elitedangerouscore-synthesis"]
	if src.Use != "check" || !strings.Contains(src.Name, "RecipesSynthesis.cs") ||
		!strings.Contains(src.Note, "could not be read") || !strings.Contains(src.Note, "Nothing is copied") {
		t.Errorf("the source elitedangerouscore-synthesis is %+v, want one used to check only, naming RecipesSynthesis.cs, whose note says its upstream could not be read and nothing is copied from it", src)
	}
	if len(entry.HandWrittenRows) != 0 || len(entry.UnsureRows) != 0 {
		t.Errorf("hand_written_rows %q and unsure_rows %v, want both empty", entry.HandWrittenRows, entry.UnsureRows)
	}
	inDoubt := 0
	for _, r := range AllSynthesisRecipes() {
		if r.Unsure == "" {
			continue
		}
		inDoubt++
		if !strings.Contains(reasons.Note, synthesisKey(r)) {
			t.Errorf("the note of the reasons does not name %s, which is in doubt", synthesisKey(r))
		}
	}
	if got := len(regexp.MustCompile(`[a-z_]+/(basic|standard|premium)\b`).FindAllString(reasons.Note, -1)); got != inDoubt {
		t.Errorf("the note of the reasons names %d rows, want the %d in doubt", got, inDoubt)
	}
}

// TestFindSynthesisKinds checks how a typed kind is read: by its own name,
// ignoring case, spaces, punctuation and a final "s", or else by its words;
// a kind's own name names it alone; and a name that names none gets every
// kind's name.
func TestFindSynthesisKinds(t *testing.T) {
	var allKinds, allNames []string
	for _, r := range AllSynthesisRecipes() {
		if !slices.Contains(allKinds, r.Kind) {
			allKinds = append(allKinds, r.Kind)
			allNames = append(allNames, r.KindName)
		}
	}
	finds := func(t *testing.T, typed string, want ...string) {
		t.Helper()
		kinds, names := FindSynthesisKinds(typed)
		if !slices.Equal(kinds, want) || names != nil {
			t.Errorf("FindSynthesisKinds(%q) = %q, %q, want %q and no names", typed, kinds, names, want)
		}
	}
	findsNone := func(t *testing.T, typed string) {
		t.Helper()
		kinds, names := FindSynthesisKinds(typed)
		if kinds != nil || !slices.Equal(names, allNames) {
			t.Errorf("FindSynthesisKinds(%q) = %q, %q, want no kind and the name of every kind, %q", typed, kinds, names, allNames)
		}
	}
	t.Run("its_own_name", func(t *testing.T) {
		if len(allNames) != 23 {
			t.Fatalf("%d kinds, want 23", len(allNames))
		}
		for i, n := range allNames {
			finds(t, n, allKinds[i])
		}
	})
	t.Run("case_spaces_and_punctuation", func(t *testing.T) {
		finds(t, "fsd-injection", "fsd_injection")
		finds(t, "  FSD   INJECTION ", "fsd_injection")
		finds(t, "SRVRepair", "srv_repair")
		finds(t, "a.f.m. refill", "afm_refill")
	})
	t.Run("a_final_s", func(t *testing.T) {
		finds(t, "FSD Injections", "fsd_injection")
		finds(t, "limpet", "limpets")
		finds(t, "Heat Sink Launchers", "heat_sink_launcher")
		finds(t, "heat sinks", "heat_sink_launcher")
	})
	t.Run("a_word_names_several", func(t *testing.T) {
		finds(t, "SRV", "srv_ammo_restock", "srv_refuel", "srv_repair")
		finds(t, "calibre munitions", "ax_small_calibre_munitions", "large_calibre_munitions", "small_calibre_munitions")
		finds(t, "guardian munition", "guardian_gauss_cannon_munitions", "guardian_plasma_charger_munitions", "guardian_shard_cannon_munitions")
		finds(t, "gauss cannon", "guardian_gauss_cannon_munitions")
	})
	t.Run("a_kinds_own_name_names_it_alone", func(t *testing.T) {
		finds(t, "Explosive Munitions", "explosive_munitions")
		finds(t, "small calibre munitions", "small_calibre_munitions")
	})
	t.Run("unknown_gives_every_kind", func(t *testing.T) {
		findsNone(t, "Caustic Sinks")
		findsNone(t, "Mining Rig")
		findsNone(t, "FSD Booster")
	})
	t.Run("nothing_typed", func(t *testing.T) {
		findsNone(t, "")
		findsNone(t, "   ")
		findsNone(t, "-!?")
	})
}

// TestSynthesisKindsNotInTable checks the one list of the kinds the table
// lacks: the seven kinds another source lists recipes for, none of which is
// a kind of the table or names one; and the date of EDEngineer's list.
func TestSynthesisKindsNotInTable(t *testing.T) {
	want := []string{
		"Caustic Sinks",
		"Configurable Explosive Munitions",
		"Configurable Small Calibre Munitions",
		"Mining Rig",
		"Nanite Munitions",
		"Seismic Charge Munitions",
		"Sub-Surface Displacement Munitions",
	}
	got := SynthesisKindsNotInTable()
	if !slices.Equal(got, want) {
		t.Errorf("SynthesisKindsNotInTable() = %q, want %q", got, want)
	}
	for _, k := range got {
		if kinds, _ := FindSynthesisKinds(k); kinds != nil {
			t.Errorf("%q, which the table lacks, names %q", k, kinds)
		}
		for _, r := range AllSynthesisRecipes() {
			if r.Kind == synthesisKindKey(k) {
				t.Errorf("%q, which the table lacks, is a kind of the table", k)
			}
		}
	}
	if SynthesisListDate != "March 2024" {
		t.Errorf("SynthesisListDate = %q, want March 2024", SynthesisListDate)
	}
}
