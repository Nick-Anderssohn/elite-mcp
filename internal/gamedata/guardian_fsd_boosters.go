package gamedata

import (
	"fmt"
	"io/fs"
	"slices"
)

// The Guardian FSD booster table: what each size of booster adds to a jump,
// keyed by its code. Copied from EDDI.
var guardianFSDBoostersDef = tableDef{
	name: "guardian_fsd_boosters",
	file: "guardian_fsd_boosters.tsv",
	key:  []string{"code"},
	columns: []column{
		{"code", true},
		{"bonus_ly", true},
	},
}

// GuardianFSDBooster is one row of the Guardian FSD booster table.
type GuardianFSDBooster struct {
	// Code is the booster's code, in normal form.
	Code string
	// BonusLY is what the booster adds to every jump, in light years.
	BonusLY float64
}

// guardianFSDBoosterIndex is the booster table, ready for lookups.
type guardianFSDBoosterIndex struct {
	rows   []GuardianFSDBooster // in the table's order
	byCode map[string]int
}

// loadGuardianFSDBoosters reads the booster table from fsys. It fails on a
// code that is not in normal form or is given twice, and on a bonus that is
// not a positive number.
func loadGuardianFSDBoosters(fsys fs.FS) (*guardianFSDBoosterIndex, error) {
	rows, err := readTable(fsys, guardianFSDBoostersDef)
	if err != nil {
		return nil, err
	}
	idx := &guardianFSDBoosterIndex{byCode: map[string]int{}}
	for _, r := range rows {
		code := r.fields["code"]
		if code != Normalize(code) {
			return nil, fmt.Errorf("table guardian_fsd_boosters, line %d: code %q is not in normal form", r.line, code)
		}
		if _, dup := idx.byCode[code]; dup {
			return nil, fmt.Errorf("table guardian_fsd_boosters, line %d: code %q is given twice", r.line, code)
		}
		bonus, ok := positiveNumber(r.fields["bonus_ly"])
		if !ok {
			return nil, fmt.Errorf("table guardian_fsd_boosters, line %d: bonus_ly %q is not a positive number", r.line, r.fields["bonus_ly"])
		}
		idx.byCode[code] = len(idx.rows)
		idx.rows = append(idx.rows, GuardianFSDBooster{Code: code, BonusLY: bonus})
	}
	return idx, nil
}

// guardianFSDBoosters is the booster table, read at its first use.
var guardianFSDBoosters = newLazy(func() (*guardianFSDBoosterIndex, error) { return loadGuardianFSDBoosters(dataFiles) })

// GuardianFSDBoosterByCode returns the table's row for a Guardian FSD
// booster's code, in any of the journal's forms. It returns false for a code
// the table does not know.
func GuardianFSDBoosterByCode(code string) (GuardianFSDBooster, bool) {
	idx := guardianFSDBoosters.get()
	i, ok := idx.byCode[Normalize(code)]
	if !ok {
		return GuardianFSDBooster{}, false
	}
	return idx.rows[i], true
}

// GuardianFSDBoosters returns every row of the booster table, in the table's
// order. Each call returns a new slice.
func GuardianFSDBoosters() []GuardianFSDBooster {
	return slices.Clone(guardianFSDBoosters.get().rows)
}
