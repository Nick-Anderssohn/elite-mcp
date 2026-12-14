package gamedata

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// eddiPlaceholderValue is the value EDDI gives a species whose value no
// source settles. It is no value, and no row of the species table holds it.
const eddiPlaceholderValue = 50000

// unsureSpecies are the four rows of the species table in doubt, each with
// its reason, word for word: a later plan shows them to a model.
var unsureSpecies = map[string]string{
	"codex_ent_bacterial_11":         "Most sources give 4,638,900 credits, and one gives 4,689,800.",
	"codex_ent_conchas_04":           "Most sources give 19,010,800 credits, and two give 16,777,215.",
	"codex_ent_fonticulus_05":        "Most sources give 20,000,000 credits, and one gives 16,777,215.",
	"codex_ent_ingensradices_unicus": "EDDI gives 952,296 credits, as a sale line of January 2026 among its examples records; two other sources give 119,037, and why they differ is not known.",
}

// generaInOrder are the 22 genera of the genus table, by key and English
// name, in the table's order, which is the order of their names.
var generaInOrder = []struct{ key, name string }{
	{"aleoids", "Aleoida"},
	{"vents", "Amphora"},
	{"sphere", "Anemone"},
	{"bacterial", "Bacterium"},
	{"cone", "Bark Mounds"},
	{"brancae", "Brain Trees"},
	{"cactoid", "Cactoida"},
	{"clypeus", "Clypeus"},
	{"conchas", "Concha"},
	{"ground_struct_ice", "Crystalline Shards"},
	{"electricae", "Electricae"},
	{"fonticulus", "Fonticulua"},
	{"shrubs", "Frutexa"},
	{"fumerolas", "Fumerola"},
	{"fungoids", "Fungoida"},
	{"osseus", "Osseus"},
	{"ingensradices", "Radicoida"},
	{"recepta", "Recepta"},
	{"stratum", "Stratum"},
	{"tubers", "Tuber"},
	{"tubus", "Tubus"},
	{"tussocks", "Tussock"},
}

// unsureGenera are the three genera in doubt: the game was not seen to write
// their English names.
var unsureGenera = []string{"sphere", "tubers", "vents"}

// checkOrganicSpeciesRows checks what is particular to the species table: 118
// rows, none at EDDI's placeholder value, each value a whole number above 0,
// each genus a key of the genus table, and exactly the four rows in doubt
// with a reason; the reason has one home, the table, not the manifest.
func checkOrganicSpeciesRows(t *testing.T, rows []row) {
	if len(rows) != 118 {
		t.Errorf("%d rows, want 118", len(rows))
	}
	genera, err := readTable(dataFiles, organicGeneraDef)
	if err != nil {
		t.Fatal(err)
	}
	genusKeys := map[string]bool{}
	for _, g := range genera {
		genusKeys[g.fields["genus"]] = true
	}
	var unsure []string
	for _, r := range rows {
		v, err := strconv.ParseInt(r.fields["value"], 10, 64)
		if err != nil || v < 1 {
			t.Errorf("line %d: value %q is not a whole number above 0", r.line, r.fields["value"])
		}
		if v == eddiPlaceholderValue {
			t.Errorf("line %d: %s has EDDI's placeholder value %d, which is no value", r.line, r.fields["species"], v)
		}
		if !genusKeys[r.fields["genus"]] {
			t.Errorf("line %d: genus %q is not a key of the genus table", r.line, r.fields["genus"])
		}
		if r.fields["unsure"] != "" {
			unsure = append(unsure, r.fields["species"])
		}
	}
	slices.Sort(unsure)
	want := sortedKeys(unsureSpecies)
	if !slices.Equal(unsure, want) {
		t.Errorf("rows in doubt %q, want %q", unsure, want)
	}
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(man.Tables["organic_species"].UnsureRows); n != 0 {
		t.Errorf("the manifest lists %d unsure species; the reason belongs in the table's unsure column alone", n)
	}
}

// checkOrganicGenusRows checks what is particular to the genus table: 22
// rows, in the order of their names, the names unique without regard to case,
// every row the genus of at least one species row, and exactly sphere, tubers
// and vents in doubt with a reason.
func checkOrganicGenusRows(t *testing.T, rows []row) {
	if len(rows) != 22 {
		t.Errorf("%d rows, want 22", len(rows))
	}
	species, err := readTable(dataFiles, organicSpeciesDef)
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, s := range species {
		used[s.fields["genus"]] = true
	}
	var names, unsure []string
	seen := map[string]int{}
	for _, r := range rows {
		name := r.fields["name"]
		names = append(names, name)
		if first, dup := seen[strings.ToLower(name)]; dup {
			t.Errorf("line %d: name %q is used on line %d too, without regard to case", r.line, name, first)
		}
		seen[strings.ToLower(name)] = r.line
		if !used[r.fields["genus"]] {
			t.Errorf("line %d: genus %q is the genus of no species row", r.line, r.fields["genus"])
		}
		if r.fields["unsure"] != "" {
			unsure = append(unsure, r.fields["genus"])
		}
	}
	if !slices.IsSortedFunc(names, compareNames) {
		t.Errorf("the rows are not in the order of their names: %q", names)
	}
	slices.Sort(unsure)
	if !slices.Equal(unsure, unsureGenera) {
		t.Errorf("rows in doubt %q, want %q", unsure, unsureGenera)
	}
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(man.Tables["organic_genera"].UnsureRows); n != 0 {
		t.Errorf("the manifest lists %d unsure genera; the reason belongs in the table's unsure column alone", n)
	}
}

// compareNames orders two names without regard to case.
func compareNames(a, b string) int {
	return strings.Compare(strings.ToLower(a), strings.ToLower(b))
}

// sortedKeys returns m's keys, sorted.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func TestOrganicSpecies(t *testing.T) {
	all := organicSpecies.get().bySymbol

	t.Run("one_hundred_and_eighteen_rows", func(t *testing.T) {
		if len(all) != 118 {
			t.Errorf("%d species, want 118", len(all))
		}
		for sym, s := range all {
			if s.Symbol != sym || !strings.HasPrefix(sym, "codex_ent_") || sym != Normalize(sym) {
				t.Errorf("species %q holds the symbol %q; want the key, codex_ent_ and in normal form", sym, s.Symbol)
			}
		}
	})

	t.Run("no_placeholder_value", func(t *testing.T) {
		for sym, s := range all {
			if s.Value == eddiPlaceholderValue || s.Value < 1 {
				t.Errorf("%s has the value %d, want a value above 0 that is not EDDI's placeholder", sym, s.Value)
			}
		}
	})

	t.Run("the_four_unsure_rows", func(t *testing.T) {
		for sym, want := range unsureSpecies {
			s, ok := SpeciesBySymbol(sym)
			if !ok || s.Unsure != want {
				t.Errorf("SpeciesBySymbol(%q) = %+v, %v; want the reason %q", sym, s, ok, want)
			}
		}
		for _, tc := range []struct {
			sym   string
			value int64
		}{
			{"codex_ent_bacterial_11", 4638900},
			{"codex_ent_conchas_04", 19010800},
			{"codex_ent_fonticulus_05", 20000000},
			{"codex_ent_ingensradices_unicus", 952296},
		} {
			if s, _ := SpeciesBySymbol(tc.sym); s.Value != tc.value {
				t.Errorf("%s has the value %d, want EDDI's %d", tc.sym, s.Value, tc.value)
			}
		}
		n := 0
		for sym, s := range all {
			if s.Unsure == "" {
				continue
			}
			n++
			if _, ok := unsureSpecies[sym]; !ok {
				t.Errorf("%s is in doubt, %q; want only the four rows", sym, s.Unsure)
			}
		}
		if n != len(unsureSpecies) {
			t.Errorf("%d rows in doubt, want %d", n, len(unsureSpecies))
		}
	})

	// The example sale line of Frontier's journal manual v38, §12.24, sells
	// Tubus Conifer for 2,415,500 credits.
	t.Run("sale_line_of_the_manual", func(t *testing.T) {
		s, ok := SpeciesBySymbol("$Codex_Ent_Tubus_01_Name;")
		if !ok || s.Value != 2415500 || s.Genus != "tubus" || s.Unsure != "" {
			t.Errorf("Tubus Conifer = %+v, %v; want 2415500 credits, genus tubus, not in doubt", s, ok)
		}
	})

	// EDDI's example sale line of 2026-01-17 in Events/OrganicDataSoldEvent.cs
	// sells Radicoida Unica for 952,296 credits, the value the table keeps
	// in doubt.
	t.Run("sale_lines_of_eddis_examples", func(t *testing.T) {
		s, ok := SpeciesBySymbol("$Codex_Ent_Ingensradices_Unicus_Name;")
		if !ok || s.Value != 952296 || s.Genus != "ingensradices" {
			t.Errorf("Radicoida Unica = %+v, %v; want 952296 credits, genus ingensradices", s, ok)
		}
	})

	t.Run("in_any_form_the_journal_writes", func(t *testing.T) {
		for _, sym := range []string{"$Codex_Ent_Tubus_01_Name;", "Codex_Ent_Tubus_01", "codex_ent_tubus_01", "$CODEX_ENT_TUBUS_01_NAME;", "$codex_ent_tubus_01;"} {
			s, ok := SpeciesBySymbol(sym)
			if !ok || s.Symbol != "codex_ent_tubus_01" || s.Value != 2415500 {
				t.Errorf("SpeciesBySymbol(%q) = %+v, %v; want codex_ent_tubus_01 at 2415500", sym, s, ok)
			}
		}
		for _, tc := range []struct{ sym, key, genus string }{
			{"$Codex_Ent_Seed_Name;", "codex_ent_seed", "brancae"},
			{"$Codex_Ent_SphereEFGH_02_Name;", "codex_ent_sphereefgh_02", "sphere"},
			{"$Codex_Ent_Ground_Struct_Ice_Name;", "codex_ent_ground_struct_ice", "ground_struct_ice"},
			{"$Codex_Ent_Cone_Name;", "codex_ent_cone", "cone"},
			{"$Codex_Ent_Vents_Name;", "codex_ent_vents", "vents"},
		} {
			s, ok := SpeciesBySymbol(tc.sym)
			if !ok || s.Symbol != tc.key || s.Genus != tc.genus {
				t.Errorf("SpeciesBySymbol(%q) = %+v, %v; want %s of genus %s", tc.sym, s, ok, tc.key, tc.genus)
			}
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, sym := range []string{"", "  ", "$;", "$Codex_Ent_Tubus_99_Name;", "$Codex_Ent_Tubus_Genus_Name;", "Tubus Conifer", "$Codex_Ent_Tubus_01_A_Name;"} {
			if s, ok := SpeciesBySymbol(sym); ok || s != (OrganicSpecies{}) {
				t.Errorf("SpeciesBySymbol(%q) = %+v, %v; want none and no value", sym, s, ok)
			}
		}
	})

	t.Run("every_genus_has_a_row", func(t *testing.T) {
		for sym, s := range all {
			g, ok := GenusBySymbol(s.Genus)
			if !ok || g.Key() != s.Genus {
				t.Errorf("%s: genus %q has no row of its own in the genus table", sym, s.Genus)
			}
		}
	})
}

func TestGenera(t *testing.T) {
	t.Run("twenty_two_rows_in_order", func(t *testing.T) {
		got := Genera()
		if len(got) != len(generaInOrder) {
			t.Fatalf("%d genera, want %d", len(got), len(generaInOrder))
		}
		for i, g := range got {
			if g.Key() != generaInOrder[i].key {
				t.Errorf("genus %d is %q, want %q", i, g.Key(), generaInOrder[i].key)
			}
		}
		names := make([]string, len(got))
		for i, g := range got {
			names[i] = g.Name
		}
		if !slices.IsSortedFunc(names, compareNames) {
			t.Errorf("the genera are not in the order of their names: %q", names)
		}
	})

	t.Run("names_unique", func(t *testing.T) {
		seen := map[string]string{}
		for _, g := range Genera() {
			n := strings.ToLower(g.Name)
			if other, dup := seen[n]; dup {
				t.Errorf("%s and %s share the name %q, without regard to case", other, g.Key(), g.Name)
			}
			seen[n] = g.Key()
		}
	})

	t.Run("the_names", func(t *testing.T) {
		for i, g := range Genera() {
			if i < len(generaInOrder) && g.Name != generaInOrder[i].name {
				t.Errorf("%s is named %q, want %q", g.Key(), g.Name, generaInOrder[i].name)
			}
		}
	})

	// EDDI's resx has Brain Tree; the game writes Brain Trees.
	t.Run("brain_trees_corrected", func(t *testing.T) {
		g, ok := GenusBySymbol("$Codex_Ent_Brancae_Name;")
		if !ok || g.Name != "Brain Trees" {
			t.Errorf("GenusBySymbol(brancae) = %+v, %v; want Brain Trees", g, ok)
		}
		man, err := readManifest(dataFiles)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(man.Tables["organic_genera"].HandWrittenRows, []string{"brancae"}) {
			t.Errorf("hand-written rows %q, want brancae alone", man.Tables["organic_genera"].HandWrittenRows)
		}
	})

	t.Run("three_unsure", func(t *testing.T) {
		var unsure []string
		for _, g := range Genera() {
			if g.Unsure == "" {
				continue
			}
			unsure = append(unsure, g.Key())
			if !strings.Contains(g.Unsure, "has not been seen in a journal line") || !strings.HasSuffix(g.Unsure, "The name shown is EDDI's.") {
				t.Errorf("%s: reason %q does not say the game's name was not seen and the name is EDDI's", g.Key(), g.Unsure)
			}
		}
		slices.Sort(unsure)
		if !slices.Equal(unsure, unsureGenera) {
			t.Errorf("genera in doubt %q, want %q", unsure, unsureGenera)
		}
		if g, _ := GenusBySymbol("tubers"); !strings.Contains(g.Unsure, "tube,") {
			t.Errorf("the tubers' reason %q does not name their second symbol, tube", g.Unsure)
		}
	})

	t.Run("second_key_of_the_tubers", func(t *testing.T) {
		for _, g := range Genera() {
			want := []string{g.Key()}
			if g.Key() == "tubers" {
				want = []string{"tubers", "tube"}
			}
			if !slices.Equal(g.Keys, want) {
				t.Errorf("%s has the keys %q, want %q", g.Key(), g.Keys, want)
			}
		}
	})

	t.Run("a_new_slice_each_call", func(t *testing.T) {
		a := Genera()
		a[0].Name = "Changed"
		a[0].Keys[0] = "changed"
		a[1] = OrganicGenus{}
		b := Genera()
		if len(b) != 22 || b[0].Name != "Aleoida" || b[0].Key() != "aleoids" || b[1].Key() != "vents" {
			t.Errorf("a change to one call's slice reached the table: %+v", b[:2])
		}
		g, _ := GenusBySymbol("tube")
		g.Keys[1] = "changed"
		if again, _ := GenusBySymbol("tube"); !slices.Equal(again.Keys, []string{"tubers", "tube"}) {
			t.Errorf("a change to a found genus reached the table: %q", again.Keys)
		}
	})
}

func TestGenusBySymbol(t *testing.T) {
	find := func(t *testing.T, sym, want string) {
		t.Helper()
		g, ok := GenusBySymbol(sym)
		if !ok || g.Key() != want {
			t.Errorf("GenusBySymbol(%q) = %+v, %v; want %s", sym, g, ok, want)
		}
	}
	t.Run("genus_name_form", func(t *testing.T) {
		find(t, "$Codex_Ent_Bacterial_Genus_Name;", "bacterial")
		find(t, "$Codex_Ent_Tubus_Genus_Name;", "tubus")
		find(t, "$Codex_Ent_Ingensradices_Genus_Name;", "ingensradices")
	})
	t.Run("name_form", func(t *testing.T) {
		find(t, "$Codex_Ent_Brancae_Name;", "brancae")
		find(t, "$Codex_Ent_Ground_Struct_Ice_Name;", "ground_struct_ice")
		find(t, "$Codex_Ent_Cone_Name;", "cone")
		find(t, "$Codex_Ent_Sphere_Name;", "sphere")
		find(t, "$Codex_Ent_Vents_Name;", "vents")
	})
	t.Run("legacy_forms", func(t *testing.T) {
		find(t, "Bacterial", "bacterial")
		find(t, "Codex_Ent_Bacterial_Genus", "bacterial")
		find(t, "Bacterial_Genus", "bacterial")
		find(t, "$Codex_Ent_Bacterial;", "bacterial")
		find(t, "Ground_Struct_Ice", "ground_struct_ice")
	})
	t.Run("any_case", func(t *testing.T) {
		find(t, "$CODEX_ENT_BACTERIAL_GENUS_NAME;", "bacterial")
		find(t, "$codex_ent_brancae_name;", "brancae")
		find(t, "bAcTeRiAl", "bacterial")
	})
	t.Run("second_key", func(t *testing.T) {
		find(t, "$Codex_Ent_Tube_Name;", "tubers")
		find(t, "tube", "tubers")
		find(t, "Tubers", "tubers")
		if g, _ := GenusBySymbol("$Codex_Ent_Tube_Name;"); g.Name != "Tuber" {
			t.Errorf("the tubers are named %q, want Tuber", g.Name)
		}
	})
	t.Run("not_known", func(t *testing.T) {
		for _, sym := range []string{"$Codex_Ent_Thargoidbarnacle_Name;", "Bacterium", "$Codex_Ent_Tubus_01_Name;", "tub", "aleoida"} {
			if g, ok := GenusBySymbol(sym); ok {
				t.Errorf("GenusBySymbol(%q) = %+v, want none", sym, g)
			}
		}
	})
	t.Run("empty", func(t *testing.T) {
		for _, sym := range []string{"", "$;", "$Codex_Ent_;", "$Codex_Ent__Genus_Name;", "_name;"} {
			if g, ok := GenusBySymbol(sym); ok || g.Keys != nil || g.Name != "" {
				t.Errorf("GenusBySymbol(%q) = %+v, %v; want none", sym, g, ok)
			}
		}
	})
}
