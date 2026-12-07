package gamedata

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// unsureMaterials are the eleven rows in doubt: the ten Thargoid-war
// materials FDevIDs lacks, and tg_shipflightdata, whose grade the sources
// dispute.
var unsureMaterials = []string{
	"tg_abrasion01", "tg_abrasion02", "tg_abrasion03", "tg_causticcrystal",
	"tg_causticgeneratorparts", "tg_causticshard", "tg_interdictiondata",
	"tg_shutdowndata", "tg_structuraldata02", "unknowncorechip",
	"tg_shipflightdata",
}

// checkMaterialRows checks what is particular to the materials table: 147
// rows; every category and grade is one of the closed sets; 108 rows have a
// trader group, and the groups make the grid a trader shows (raw groups 1 to
// 7 at grades 1 to 4, ten manufactured and six encoded groups at grades 1 to
// 5, one material in each cell, of one category in each group); a row in
// doubt is not tradeable; every English name finds its own row; and the
// reason a row is in doubt has one home, the table, not the manifest.
func checkMaterialRows(t *testing.T, rows []row) {
	if len(rows) != 147 {
		t.Errorf("%d rows, want 147", len(rows))
	}
	type cell struct {
		category string
		grades   []int
	}
	groups := map[string]*cell{}
	tradeable, unsure := 0, 0
	for _, r := range rows {
		cat := MaterialCategory(r.fields["category"])
		if !slices.Contains(AllMaterialCategories(), cat) {
			t.Errorf("line %d: category %q is not one of %q", r.line, cat, AllMaterialCategories())
		}
		grade, err := strconv.Atoi(r.fields["grade"])
		if err != nil || grade < MinMaterialGrade || grade > MaxMaterialGrade {
			t.Errorf("line %d: grade %q is not 1 to 5", r.line, r.fields["grade"])
		}
		if r.fields["unsure"] != "" {
			unsure++
			if r.fields["trader_group"] != "" {
				t.Errorf("line %d: a row in doubt has trader group %q, want none", r.line, r.fields["trader_group"])
			}
		}
		g := r.fields["trader_group"]
		if g == "" {
			continue
		}
		tradeable++
		c, ok := groups[g]
		if !ok {
			c = &cell{category: string(cat)}
			groups[g] = c
		}
		if c.category != string(cat) {
			t.Errorf("line %d: trader group %q holds %s and %s materials", r.line, g, c.category, cat)
		}
		c.grades = append(c.grades, grade)
	}
	if tradeable != 108 {
		t.Errorf("%d rows have a trader group, want 108", tradeable)
	}
	if unsure != len(unsureMaterials) {
		t.Errorf("%d rows are in doubt, want %d", unsure, len(unsureMaterials))
	}
	perCategory := map[string]int{}
	for g, c := range groups {
		perCategory[c.category]++
		want := []int{1, 2, 3, 4, 5}
		if c.category == string(CategoryRaw) {
			want = []int{1, 2, 3, 4}
			if n, err := strconv.Atoi(g); err != nil || n < 1 || n > 7 {
				t.Errorf("raw trader group %q is not 1 to 7", g)
			}
		}
		slices.Sort(c.grades)
		if !slices.Equal(c.grades, want) {
			t.Errorf("trader group %q has grades %v, want %v, one material in each", g, c.grades, want)
		}
	}
	if want := map[string]int{"raw": 7, "manufactured": 10, "encoded": 6}; !maps.Equal(perCategory, want) {
		t.Errorf("trader groups by category %v, want %v", perCategory, want)
	}
	for _, r := range rows {
		m, ok, _ := FindMaterial(r.fields["name"])
		if !ok || m.Symbol != r.fields["symbol"] {
			t.Errorf("line %d: the name %q finds %q, want its own row", r.line, r.fields["name"], m.Symbol)
		}
	}
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(man.Tables["materials"].UnsureRows); n != 0 {
		t.Errorf("the manifest lists %d unsure materials; the reason belongs in the table's unsure column alone", n)
	}
}

// TestUnsureMaterialsAreMarked checks that exactly the eleven rows in doubt
// are marked, each with its reason, and that the disputed grade of
// tg_shipflightdata is settled by what most sources give.
func TestUnsureMaterialsAreMarked(t *testing.T) {
	var marked []string
	for _, m := range AllMaterials() {
		if m.Unsure != "" {
			marked = append(marked, m.Symbol)
		}
	}
	want := slices.Clone(unsureMaterials)
	slices.Sort(want)
	slices.Sort(marked)
	if !slices.Equal(marked, want) {
		t.Errorf("rows in doubt %q, want %q", marked, want)
	}
	for _, s := range unsureMaterials {
		m, ok := MaterialBySymbol(s)
		if !ok {
			t.Errorf("%s is not in the table", s)
			continue
		}
		if len(m.Unsure) < 20 {
			t.Errorf("%s: reason %q does not say why", s, m.Unsure)
		}
		if m.TraderGroup != "" {
			t.Errorf("%s: trader group %q, want none", s, m.TraderGroup)
		}
	}
	m, _ := MaterialBySymbol("tg_shipflightdata")
	if m.Grade != 3 || !strings.Contains(m.Unsure, "grade") {
		t.Errorf("tg_shipflightdata: grade %d, reason %q; want grade 3, by most sources, and a reason about its grade", m.Grade, m.Unsure)
	}
}

// TestMaterialCap checks the cap of each grade against the figures read off
// the game's screen, and that a material whose grade is in doubt has none.
func TestMaterialCap(t *testing.T) {
	for _, tc := range []struct {
		name   string
		symbol string
		grade  int
		want   int
	}{
		{"grade_1", "iron", 1, 300},
		{"grade_2", "arsenic", 2, 250},
		{"grade_3", "cadmium", 3, 200},
		{"grade_4", "selenium", 4, 150},
		{"grade_5", "adaptiveencryptors", 5, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, ok := MaterialBySymbol(tc.symbol)
			if !ok || m.Grade != tc.grade {
				t.Fatalf("%s: found %v, grade %d; want grade %d", tc.symbol, ok, m.Grade, tc.grade)
			}
			if got, ok := MaterialCap(m); !ok || got != tc.want {
				t.Errorf("MaterialCap(%s) = %d, %v, want %d", tc.symbol, got, ok, tc.want)
			}
			for _, other := range AllMaterials() {
				if other.Grade != tc.grade || other.Unsure != "" {
					continue
				}
				if got, ok := MaterialCap(other); !ok || got != tc.want {
					t.Errorf("MaterialCap(%s) = %d, %v, want %d like every grade %d material", other.Symbol, got, ok, tc.want, tc.grade)
				}
			}
		})
	}
	t.Run("grade_in_doubt", func(t *testing.T) {
		for _, s := range unsureMaterials {
			m, _ := MaterialBySymbol(s)
			if got, ok := MaterialCap(m); ok {
				t.Errorf("MaterialCap(%s) = %d, true; a material whose grade is in doubt has no cap", s, got)
			}
		}
		for _, m := range []Material{{}, {Symbol: "madeup", Grade: 0}, {Symbol: "madeup", Grade: 6}} {
			if got, ok := MaterialCap(m); ok {
				t.Errorf("MaterialCap(%+v) = %d, true; a material with no grade has no cap", m, got)
			}
		}
	})
	t.Run("largest_cap", func(t *testing.T) {
		// MaxMaterialCap is the cap of one grade, and no grade's is larger.
		largest, seen := 0, false
		for g := MinMaterialGrade; g <= MaxMaterialGrade; g++ {
			limit, ok := MaterialCap(Material{Symbol: "madeup", Grade: g})
			if !ok {
				t.Fatalf("MaterialCap of grade %d is not given", g)
			}
			largest = max(largest, limit)
			seen = seen || limit == MaxMaterialCap
		}
		if largest != MaxMaterialCap || !seen {
			t.Errorf("MaxMaterialCap = %d, want the largest cap of a grade, %d", MaxMaterialCap, largest)
		}
	})
}

// TestNoCapIsStored checks that a cap is held nowhere: not in a column of the
// table, not in a field of Material, and not in the manifest; so two
// materials of one grade always have one cap, whatever else they are.
func TestNoCapIsStored(t *testing.T) {
	stored := func(name string) bool {
		n := strings.ToLower(name)
		return strings.Contains(n, "cap") || strings.Contains(n, "max") || strings.Contains(n, "limit")
	}
	for _, c := range materialsDef.columnNames() {
		if stored(c) {
			t.Errorf("the table has a column %q", c)
		}
	}
	typ := reflect.TypeFor[Material]()
	var fields []string
	for i := range typ.NumField() {
		fields = append(fields, typ.Field(i).Name)
		if stored(typ.Field(i).Name) {
			t.Errorf("Material has a field %s", typ.Field(i).Name)
		}
	}
	if want := []string{"Symbol", "Name", "Category", "Grade", "TraderGroup", "Unsure"}; !slices.Equal(fields, want) {
		t.Errorf("Material has fields %q, want %q", fields, want)
	}
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	for c := range man.Tables["materials"].Columns {
		if stored(c) {
			t.Errorf("the manifest names a column %q", c)
		}
	}
	a := Material{Symbol: "a", Name: "A", Category: CategoryRaw, Grade: 2, TraderGroup: "6"}
	b := Material{Symbol: "b", Name: "B", Category: CategoryEncoded, Grade: 2}
	capA, okA := MaterialCap(a)
	capB, okB := MaterialCap(b)
	if !okA || !okB || capA != capB {
		t.Errorf("two grade 2 materials have caps %d and %d, want one cap from the grade", capA, capB)
	}
}

// TestMaterialBySymbol checks the lookup by symbol in each form the journal
// writes one.
func TestMaterialBySymbol(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   map[string]string // the symbol given, and the row it finds
	}{
		{"lower_case", map[string]string{
			"arsenic":           "arsenic",
			"dataminedwake":     "dataminedwake",
			"tg_shipflightdata": "tg_shipflightdata",
		}},
		{"mixed_case", map[string]string{
			"Arsenic":             "arsenic",
			"DataminedWake":       "dataminedwake",
			"DisruptedWakeEchoes": "disruptedwakeechoes",
			"TG_ShipFlightData":   "tg_shipflightdata",
		}},
		{"dollar_wrapper", map[string]string{
			"$dataminedwake_name;":       "dataminedwake",
			"$MilitaryGradeAlloys_Name;": "militarygradealloys",
			"$arsenic;":                  "arsenic",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for in, want := range tc.in {
				m, ok := MaterialBySymbol(in)
				if !ok || m.Symbol != want {
					t.Errorf("MaterialBySymbol(%q) = %q, %v, want %q", in, m.Symbol, ok, want)
				}
			}
		})
	}
	t.Run("unknown", func(t *testing.T) {
		for _, in := range []string{"madeupmaterial", "", "$madeup_name;"} {
			if m, ok := MaterialBySymbol(in); ok || m != (Material{}) {
				t.Errorf("MaterialBySymbol(%q) = %+v, %v, want nothing", in, m, ok)
			}
		}
	})
	m, _ := MaterialBySymbol("Arsenic")
	want := Material{Symbol: "arsenic", Name: "Arsenic", Category: CategoryRaw, Grade: 2, TraderGroup: "6"}
	if m != want {
		t.Errorf("arsenic = %+v, want %+v", m, want)
	}
}

// TestFindMaterial checks the lookup of a typed name: exact, loose, by
// symbol, and an unknown name, which gets the closest names.
func TestFindMaterial(t *testing.T) {
	find := func(t *testing.T, in map[string]string) {
		t.Helper()
		for name, want := range in {
			m, ok, sugg := FindMaterial(name)
			if !ok || m.Symbol != want || sugg != nil {
				t.Errorf("FindMaterial(%q) = %q, %v, %q, want %q", name, m.Symbol, ok, sugg, want)
			}
		}
	}
	t.Run("exact", func(t *testing.T) {
		find(t, map[string]string{
			"Arsenic":                   "arsenic",
			"Datamined Wake Exceptions": "dataminedwake",
			"Military Grade Alloys":     "militarygradealloys",
		})
	})
	t.Run("loose", func(t *testing.T) {
		find(t, map[string]string{
			"arsenic":                          "arsenic",
			"datamined-wake exceptions":        "dataminedwake",
			"MILITARY GRADE ALLOYS":            "militarygradealloys",
			"Thargoid Bio Mechanical Conduits": "tg_biomechanicalconduits",
		})
	})
	t.Run("symbol", func(t *testing.T) {
		find(t, map[string]string{
			"adaptiveencryptors":  "adaptiveencryptors",
			"$tg_shipflightdata;": "tg_shipflightdata",
		})
	})
	// A name with an "s" too many or too few on a word finds its material.
	t.Run("a_final_s", func(t *testing.T) {
		find(t, map[string]string{
			"Arsenics":                   "arsenic",
			"Military Grade Alloy":       "militarygradealloys",
			"datamined wakes exception":  "dataminedwake",
			"Adaptive Encryptor Capture": "adaptiveencryptors",
		})
	})
	// The table names the material the live report was about as the game
	// displays it, and both spellings find its row.
	t.Run("the_games_name", func(t *testing.T) {
		m, ok := MaterialBySymbol("compactemissionsdata")
		if !ok || m.Name != "Abnormal Compact Emissions Data" {
			t.Errorf("compactemissionsdata is named %q, want the game's Abnormal Compact Emissions Data", m.Name)
		}
		find(t, map[string]string{
			"Abnormal Compact Emissions Data": "compactemissionsdata",
			"Abnormal Compact Emission Data":  "compactemissionsdata",
		})
	})
	t.Run("unknown_gets_suggestions", func(t *testing.T) {
		m, ok, sugg := FindMaterial("Arsenik")
		if ok || m != (Material{}) || !slices.Contains(sugg, "Arsenic") {
			t.Errorf("FindMaterial(Arsenik) = %+v, %v, %q, want no match and Arsenic suggested", m, ok, sugg)
		}
	})
}

// TestAllMaterials checks that the list is the whole table, in order of
// category then grade, and that a caller cannot change the table through it.
func TestAllMaterials(t *testing.T) {
	all := AllMaterials()
	if len(all) != 147 {
		t.Fatalf("%d materials, want 147", len(all))
	}
	order := func(m Material) int {
		return slices.Index(AllMaterialCategories(), m.Category)*10 + m.Grade
	}
	if !slices.IsSortedFunc(all, func(a, b Material) int { return order(a) - order(b) }) {
		t.Error("the materials are not in order of category, then grade")
	}
	all[0].Name = "changed"
	if AllMaterials()[0].Name == "changed" {
		t.Error("changing the returned slice changed the table")
	}
	cats := AllMaterialCategories()
	cats[0] = "changed"
	if AllMaterialCategories()[0] != CategoryRaw {
		t.Error("changing the returned categories changed them")
	}
}
