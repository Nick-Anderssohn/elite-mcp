package gamedata

import (
	"fmt"
	"io/fs"
)

// The star class table: one row for each class code the journal writes for a
// star, with its star kind and whether a ship can scoop fuel from it, and one
// row for each code it writes for something that is not a star. Written by
// hand.
//
// The kinds are the names the search package uses for its star kinds
// ("k", "brown_dwarf", "neutron_star"). gamedata may not import search, so
// they are written here a second time: the one fact the project holds
// twice. A test in app, which sees both packages, holds them together.
var starClassesDef = tableDef{
	name: "star_classes",
	file: "star_classes.tsv",
	key:  []string{"code"},
	columns: []column{
		{"code", true},
		// star is "yes" for a star and "no" for a code that is not one.
		{"star", true},
		// kind is the star's kind, as search names it; empty for a code
		// that is not a star.
		{"kind", false},
		// scoopable is "yes" or "no".
		{"scoopable", true},
	},
}

// StarClass is what the star class table says about one class code.
type StarClass struct {
	// Code is the class code in normal form ("k_orangegiant").
	Code string
	// IsStar is false for a code that is not a star, such as "Nebula".
	IsStar bool
	// Kind is the star's kind, by search's name for it ("k",
	// "white_dwarf"), or "" when it is not a star.
	Kind string
	// Scoopable says whether a ship can scoop fuel from the star.
	Scoopable bool
}

// starClassIndex is the star class table, ready for lookups.
type starClassIndex struct {
	classes []StarClass
	byCode  map[string]StarClass
}

// yesNo reads a "yes" or "no" field.
func yesNo(r row, col string) (bool, error) {
	switch r.fields[col] {
	case "yes":
		return true, nil
	case "no":
		return false, nil
	}
	return false, fmt.Errorf("line %d: column %s is %q, want yes or no", r.line, col, r.fields[col])
}

// loadStarClasses reads the star class table from fsys.
func loadStarClasses(fsys fs.FS) (*starClassIndex, error) {
	rows, err := readTable(fsys, starClassesDef)
	if err != nil {
		return nil, err
	}
	idx := &starClassIndex{byCode: map[string]StarClass{}}
	for _, r := range rows {
		star, err := yesNo(r, "star")
		if err != nil {
			return nil, fmt.Errorf("table star_classes, %w", err)
		}
		scoop, err := yesNo(r, "scoopable")
		if err != nil {
			return nil, fmt.Errorf("table star_classes, %w", err)
		}
		sc := StarClass{Code: r.fields["code"], IsStar: star, Kind: r.fields["kind"], Scoopable: scoop}
		if star == (sc.Kind == "") || (!star && scoop) {
			return nil, fmt.Errorf("table star_classes, line %d: a star has a kind and a code that is not a star has none and is not scoopable", r.line)
		}
		if _, dup := idx.byCode[sc.Code]; dup {
			return nil, fmt.Errorf("table star_classes, line %d: code %q is given twice", r.line, sc.Code)
		}
		idx.classes = append(idx.classes, sc)
		idx.byCode[sc.Code] = sc
	}
	return idx, nil
}

// starClasses is the star class table, read at its first use.
var starClasses = newLazy(func() (*starClassIndex, error) { return loadStarClasses(dataFiles) })

// StarClassOf says what a star class code is, in any capitals
// ("K_OrangeGiant", "DA"). It returns false for a code the table does not
// know.
func StarClassOf(code string) (StarClass, bool) {
	sc, ok := starClasses.get().byCode[Normalize(code)]
	return sc, ok
}

// StarClasses returns every row of the star class table, in the table's
// order. Each call returns a new slice.
func StarClasses() []StarClass {
	return append([]StarClass(nil), starClasses.get().classes...)
}
