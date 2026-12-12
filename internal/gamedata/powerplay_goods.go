package gamedata

import (
	"fmt"
	"io/fs"
)

// The Powerplay goods table: the code of each commodity whose category is
// Powerplay in EDDI's DataDefinitions/CommodityDefinition.cs, copied from
// that file at the commit the manifest pins for EDDI.
//
// It is a category, not a record of what Powerplay uses today. The file names
// no Power for a good and no purpose, and may hold goods the game no longer
// hands out. No outside source can check it: FDevIDs holds none of the codes,
// and EDSY and coriolis-data hold no commodities. No English name is kept:
// the game writes the display name in its own language, and a row of a hold
// is marked by its code alone.
var powerplayGoodsDef = tableDef{
	name: "powerplay_goods",
	file: "powerplay_goods.tsv",
	key:  []string{"code"},
	columns: []column{
		{"code", true},
	},
}

// powerplayGoodIndex is the Powerplay goods table, ready for lookups.
type powerplayGoodIndex struct {
	codes map[string]bool
}

// loadPowerplayGoods reads the Powerplay goods table from fsys. It fails on a
// code that is not in normal form and on a code given twice.
func loadPowerplayGoods(fsys fs.FS) (*powerplayGoodIndex, error) {
	rows, err := readTable(fsys, powerplayGoodsDef)
	if err != nil {
		return nil, err
	}
	idx := &powerplayGoodIndex{codes: map[string]bool{}}
	for _, r := range rows {
		code := r.fields["code"]
		if code != Normalize(code) {
			return nil, fmt.Errorf("table powerplay_goods, line %d: code %q is not in normal form", r.line, code)
		}
		if idx.codes[code] {
			return nil, fmt.Errorf("table powerplay_goods, line %d: code %q is given twice", r.line, code)
		}
		idx.codes[code] = true
	}
	return idx, nil
}

// powerplayGoods is the Powerplay goods table, read at its first use.
var powerplayGoods = newLazy(func() (*powerplayGoodIndex, error) { return loadPowerplayGoods(dataFiles) })

// IsPowerplayGood reports whether a commodity code is on EDDI's list of the
// commodities of the game's Powerplay category, in any form the journal
// writes a symbol in ("RestrictedPackage", "$restrictedpackage_name;"). It
// compares the normal form of the code. An empty code is not on the list.
func IsPowerplayGood(code string) bool {
	n := Normalize(code)
	if n == "" {
		return false
	}
	return powerplayGoods.get().codes[n]
}
