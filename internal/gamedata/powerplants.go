package gamedata

import (
	"fmt"
	"io/fs"
	"strconv"
)

// The stock power plant table: the capacity of each power plant as it comes
// from the shipyard, in megawatts, keyed by its code. Written by hand, from
// the values coriolis-data and EDSY agree on. It is the one figure of a
// module the project bundles: an engineered plant states its own capacity in
// the journal, and this table serves the rest.
var powerPlantsDef = tableDef{
	name: "power_plants",
	file: "power_plants.tsv",
	key:  []string{"code"},
	columns: []column{
		{"code", true},
		{"capacity_mw", true},
		// alias is a second code for the same row, such as the starter
		// ship's "…_free" plant. It is not a row of its own.
		{"alias", false},
	},
}

// powerPlantIndex is the stock power plant table, ready for lookups.
type powerPlantIndex struct {
	codes    []string           // the rows' codes, in the table's order
	capacity map[string]float64 // by code and by alias
}

// loadPowerPlants reads the stock power plant table from fsys.
func loadPowerPlants(fsys fs.FS) (*powerPlantIndex, error) {
	rows, err := readTable(fsys, powerPlantsDef)
	if err != nil {
		return nil, err
	}
	idx := &powerPlantIndex{capacity: map[string]float64{}}
	for _, r := range rows {
		mw, err := strconv.ParseFloat(r.fields["capacity_mw"], 64)
		if err != nil || mw <= 0 {
			return nil, fmt.Errorf("table power_plants, line %d: capacity %q is not a positive number", r.line, r.fields["capacity_mw"])
		}
		code := r.fields["code"]
		idx.codes = append(idx.codes, code)
		for _, key := range []string{code, r.fields["alias"]} {
			if key == "" {
				continue
			}
			if _, dup := idx.capacity[key]; dup {
				return nil, fmt.Errorf("table power_plants, line %d: code %q is given twice", r.line, key)
			}
			idx.capacity[key] = mw
		}
	}
	return idx, nil
}

// powerPlants is the stock power plant table, read at its first use.
var powerPlants = newLazy(func() (*powerPlantIndex, error) { return loadPowerPlants(dataFiles) })

// StockPowerCapacity returns the capacity in megawatts of a power plant as it
// comes from the shipyard, by its code in any of the journal's forms. It
// returns false for a code the table does not know.
func StockPowerCapacity(code string) (mw float64, ok bool) {
	mw, ok = powerPlants.get().capacity[Normalize(code)]
	return mw, ok
}

// StockPowerPlantCodes returns the code of every row of the stock power plant
// table, in normal form, aliases left out. Each call returns a new slice.
func StockPowerPlantCodes() []string {
	return append([]string(nil), powerPlants.get().codes...)
}
