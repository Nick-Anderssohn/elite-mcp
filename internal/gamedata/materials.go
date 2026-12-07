package gamedata

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"
)

// MaterialCategory is the kind of a material, as the game sorts them in the
// inventory and a material trader deals in one kind only.
type MaterialCategory string

// The categories of material.
const (
	CategoryRaw          MaterialCategory = "raw"
	CategoryManufactured MaterialCategory = "manufactured"
	CategoryEncoded      MaterialCategory = "encoded"
)

// AllMaterialCategories returns every category, in the order the game shows
// them. Each call returns a new slice.
func AllMaterialCategories() []MaterialCategory {
	return []MaterialCategory{CategoryRaw, CategoryManufactured, CategoryEncoded}
}

// The lowest and highest grade of a material.
const (
	MinMaterialGrade = 1
	MaxMaterialGrade = 5
)

// Material is what the materials table says about one material.
type Material struct {
	// Symbol is the game's symbol in normal form ("arsenic",
	// "dataminedwake").
	Symbol string
	// Name is the English name, the name shown.
	Name string
	// Category is the material's kind.
	Category MaterialCategory
	// Grade is 1 to 5.
	Grade int
	// TraderGroup is the group a material trader shows the material in: "1"
	// to "7" for a raw material, a name such as "Shield Data" for the
	// others. It is empty for a material no trader deals in, which is a
	// fact of the row, not an error.
	TraderGroup string
	// Unsure is empty, or why the row is in doubt. A row in doubt has no
	// cap, and an answer that uses it repeats the reason as a warning.
	Unsure string
}

// The materials table. One row for each material, keyed by its symbol. The
// symbol, name, category and grade come from EDDI; the trader group and the
// reason a row is in doubt are written by hand. No cap is stored: MaterialCap
// works it out from the grade.
var materialsDef = tableDef{
	name: "materials",
	file: "materials.tsv",
	key:  []string{"symbol"},
	columns: []column{
		{"symbol", true},
		{"name", true},
		{"category", true},
		{"grade", true},
		{"trader_group", false},
		{"unsure", false},
	},
}

// materialIndex is the materials table, ready for lookups.
type materialIndex struct {
	rows     []Material // in the table's order
	bySymbol map[string]Material
}

// loadMaterials reads the materials table from fsys.
func loadMaterials(fsys fs.FS) (*materialIndex, error) {
	rows, err := readTable(fsys, materialsDef)
	if err != nil {
		return nil, err
	}
	idx := &materialIndex{bySymbol: map[string]Material{}}
	for _, r := range rows {
		cat := MaterialCategory(r.fields["category"])
		if !slices.Contains(AllMaterialCategories(), cat) {
			return nil, fmt.Errorf("table materials, line %d: category %q is not raw, manufactured or encoded", r.line, cat)
		}
		grade, err := strconv.Atoi(r.fields["grade"])
		if err != nil || grade < MinMaterialGrade || grade > MaxMaterialGrade {
			return nil, fmt.Errorf("table materials, line %d: grade %q is not a whole number from %d to %d", r.line, r.fields["grade"], MinMaterialGrade, MaxMaterialGrade)
		}
		m := Material{
			Symbol:      r.fields["symbol"],
			Name:        r.fields["name"],
			Category:    cat,
			Grade:       grade,
			TraderGroup: r.fields["trader_group"],
			Unsure:      r.fields["unsure"],
		}
		if _, dup := idx.bySymbol[m.Symbol]; dup {
			return nil, fmt.Errorf("table materials, line %d: symbol %q is given twice", r.line, m.Symbol)
		}
		idx.rows = append(idx.rows, m)
		idx.bySymbol[m.Symbol] = m
	}
	return idx, nil
}

// materials is the materials table, read at its first use.
var materials = newLazy(func() (*materialIndex, error) { return loadMaterials(dataFiles) })

// MaterialBySymbol says what a material is, by its symbol in any of the
// journal's forms ("Arsenic", "arsenic", "$dataminedwake_name;"). It returns
// false for a symbol the table does not know. That is not an error: the
// caller keeps the material and shows it with a warning.
func MaterialBySymbol(symbol string) (Material, bool) {
	m, ok := materials.get().bySymbol[Normalize(symbol)]
	return m, ok
}

// FindMaterial finds the material a typed name means, matched loosely
// against the table's English names: case, spaces and punctuation are
// ignored. A name that matches none is then tried as a symbol, so a symbol an
// answer showed finds its material too, and last with a final "s" dropped
// from each word of both, so a name with an "s" too many or too few finds
// its material (findDroppingS). When none finds one it returns the closest
// names instead.
func FindMaterial(name string) (m Material, ok bool, suggestions []string) {
	rows := materials.get().rows
	nameOf := func(m Material) string { return m.Name }
	m, ok, suggestions = findLoose(name, rows, nameOf)
	if ok {
		return m, true, nil
	}
	if bySymbol, found := MaterialBySymbol(name); found {
		return bySymbol, true, nil
	}
	return findDroppingS(name, rows, nameOf, suggestions)
}

// AllMaterials returns every row of the materials table, in the table's
// order: by category, then grade. Each call returns a new slice.
func AllMaterials() []Material {
	return slices.Clone(materials.get().rows)
}

// The cap rule's two figures: a material's cap is capBase less capPerGrade
// for each grade.
const (
	capBase     = 350
	capPerGrade = 50
)

// MaxMaterialCap is the largest cap a material can have: that of grade 1,
// the most of any one material a player can hold, and so the most a single
// trade can ask for.
const MaxMaterialCap = capBase - capPerGrade*MinMaterialGrade

// MaterialCap returns the most of m a player can hold: 350 − 50 × grade, so
// 300, 250, 200, 150 and 100 for grades 1 to 5, as the game's inventory
// screen shows them. The cap is worked out here and stored nowhere.
//
// ok is false for a material whose grade is in doubt, so that a wrong cap can
// never change a count, and for one with no grade, such as a material the
// table does not know.
func MaterialCap(m Material) (limit int, ok bool) {
	if m.Unsure != "" || m.Grade < MinMaterialGrade || m.Grade > MaxMaterialGrade {
		return 0, false
	}
	return capBase - capPerGrade*m.Grade, true
}
