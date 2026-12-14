package gamedata

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// The two tables of exobiology: the organic species with their base value,
// and the genera with their English names.
//
// The species table holds one row for each species of EDDI's
// DataDefinitions/OrganicSpecies.cs, at the commit the manifest pins for
// EDDI, whose value is not EDDI's placeholder of 50,000, which is no value:
// the space organisms and the Thargoid barnacle are left out, and a species
// the table lacks has no value, never a guess. A row is keyed by the normal
// form of the journal's Species symbol, which is codex_ent_ followed by
// EDDI's edname in lower case. The value is the base value in credits Vista
// Genomics pays; a variant does not change it. Four rows the sources dispute
// keep EDDI's value and say why they are in doubt.
//
// The genus table holds one row for each genus of a species row, in the order
// of their names. A row is keyed by EDDI's genus edname in lower case, and
// may have other keys, written by hand, that a genus symbol also reduces to:
// today tube, the tubers'. Its name is EDDI's English name, but for brancae,
// whose name is written by hand as the game writes it, Brain Trees, where
// EDDI has Brain Tree. Three rows, whose English name the game was not seen
// to write, say why they are in doubt.

// OrganicSpecies is what the species table says about one organic species.
type OrganicSpecies struct {
	// Symbol is the species' key: the normal form of the journal's Species
	// symbol, such as codex_ent_tubus_01.
	Symbol string
	// Value is the base value in credits Vista Genomics pays for the
	// species' data, above 0.
	Value int64
	// Genus is the key of the species' genus in the genus table.
	Genus string
	// Unsure is empty, or why the row's value is in doubt, a text a model
	// may read.
	Unsure string
}

// OrganicGenus is what the genus table says about one genus.
type OrganicGenus struct {
	// Keys are the genus's keys: its key first, then its other keys, each
	// in the form a genus symbol reduces to.
	Keys []string
	// Name is the genus's English name.
	Name string
	// Unsure is empty, or why the row is in doubt, a text a model may read.
	Unsure string
}

// Key returns the genus's key, the first of its keys.
func (g OrganicGenus) Key() string {
	if len(g.Keys) == 0 {
		return ""
	}
	return g.Keys[0]
}

// clone returns g with a copy of its keys, so that a caller cannot change
// the table through it.
func (g OrganicGenus) clone() OrganicGenus {
	g.Keys = slices.Clone(g.Keys)
	return g
}

// The organic species table, keyed by the species symbol. species, value and
// genus are copied from EDDI; unsure is written by hand.
var organicSpeciesDef = tableDef{
	name: "organic_species",
	file: "organic_species.tsv",
	key:  []string{"species"},
	columns: []column{
		{"species", true},
		{"value", true},
		{"genus", true},
		{"unsure", false},
	},
}

// The organic genera table, keyed by the genus. genus and name are copied
// from EDDI, but brancae's name; other_keys and unsure are written by hand.
var organicGeneraDef = tableDef{
	name: "organic_genera",
	file: "organic_genera.tsv",
	key:  []string{"genus"},
	columns: []column{
		{"genus", true},
		{"other_keys", false},
		{"name", true},
		{"unsure", false},
	},
}

// organicSpeciesIndex is the species table, ready for lookups.
type organicSpeciesIndex struct {
	bySymbol map[string]OrganicSpecies
}

// loadOrganicSpecies reads the species table from fsys. It fails on a key
// that is not in normal form or is given twice, and on a value that is not a
// whole number above 0.
func loadOrganicSpecies(fsys fs.FS) (*organicSpeciesIndex, error) {
	rows, err := readTable(fsys, organicSpeciesDef)
	if err != nil {
		return nil, err
	}
	idx := &organicSpeciesIndex{bySymbol: map[string]OrganicSpecies{}}
	for _, r := range rows {
		sym := r.fields["species"]
		if sym != Normalize(sym) {
			return nil, fmt.Errorf("table organic_species, line %d: species %q is not in normal form", r.line, sym)
		}
		if _, dup := idx.bySymbol[sym]; dup {
			return nil, fmt.Errorf("table organic_species, line %d: species %q is given twice", r.line, sym)
		}
		v := r.fields["value"]
		value, err := strconv.ParseInt(v, 10, 64)
		if err != nil || value < 1 || strconv.FormatInt(value, 10) != v {
			return nil, fmt.Errorf("table organic_species, line %d: value %q is not a whole number above 0", r.line, v)
		}
		idx.bySymbol[sym] = OrganicSpecies{
			Symbol: sym,
			Value:  value,
			Genus:  r.fields["genus"],
			Unsure: r.fields["unsure"],
		}
	}
	return idx, nil
}

// organicSpecies is the species table, read at its first use.
var organicSpecies = newLazy(func() (*organicSpeciesIndex, error) { return loadOrganicSpecies(dataFiles) })

// SpeciesBySymbol says what the species table holds for a species symbol in
// any form the journal writes it ("$Codex_Ent_Tubus_01_Name;",
// "Codex_Ent_Tubus_01"), by its normal form. A symbol the table lacks, and an
// empty one, gives none: its value is not known.
func SpeciesBySymbol(symbol string) (OrganicSpecies, bool) {
	n := Normalize(symbol)
	if n == "" {
		return OrganicSpecies{}, false
	}
	s, ok := organicSpecies.get().bySymbol[n]
	return s, ok
}

// organicGenusIndex is the genus table, ready for lookups.
type organicGenusIndex struct {
	rows  []OrganicGenus // in the table's order
	byKey map[string]int // every key and other key, to its row
}

// loadOrganicGenera reads the genus table from fsys. It fails on a key or an
// other key that is not in the form a genus symbol reduces to, and on a key
// or other key given twice across the table.
func loadOrganicGenera(fsys fs.FS) (*organicGenusIndex, error) {
	rows, err := readTable(fsys, organicGeneraDef)
	if err != nil {
		return nil, err
	}
	idx := &organicGenusIndex{byKey: map[string]int{}}
	for _, r := range rows {
		keys := append([]string{r.fields["genus"]}, strings.Fields(r.fields["other_keys"])...)
		for i, k := range keys {
			what := "genus"
			if i > 0 {
				what = "other key"
			}
			if k != Normalize(k) || k != reduceGenus(k) {
				return nil, fmt.Errorf("table organic_genera, line %d: %s %q is not in normal form", r.line, what, k)
			}
			if _, dup := idx.byKey[k]; dup {
				return nil, fmt.Errorf("table organic_genera, line %d: %s %q is given twice", r.line, what, k)
			}
			idx.byKey[k] = len(idx.rows)
		}
		idx.rows = append(idx.rows, OrganicGenus{
			Keys:   keys,
			Name:   r.fields["name"],
			Unsure: r.fields["unsure"],
		})
	}
	return idx, nil
}

// organicGenera is the genus table, read at its first use.
var organicGenera = newLazy(func() (*organicGenusIndex, error) { return loadOrganicGenera(dataFiles) })

// genusWrapping is what reduceGenus removes from a genus symbol, in this
// order, wherever each stands.
var genusWrapping = []string{"$", "codex_ent_", "_genus_name;", "_genus", "_name;", ";"}

// reduceGenus reduces a genus symbol to the form the genus table keys it by:
// in lower case, with each of genusWrapping removed in turn, wherever it
// stands. It is EDDI's NormalizeGenus, made blind to case:
// "$Codex_Ent_Bacterial_Genus_Name;" gives bacterial,
// "$Codex_Ent_Brancae_Name;" brancae and "Bacterial" bacterial.
func reduceGenus(symbol string) string {
	s := strings.ToLower(symbol)
	for _, w := range genusWrapping {
		s = strings.ReplaceAll(s, w, "")
	}
	return s
}

// GenusBySymbol finds the genus whose key or other key a genus symbol
// reduces to, in any form the journal writes it
// ("$Codex_Ent_Bacterial_Genus_Name;", "$Codex_Ent_Brancae_Name;",
// "$Codex_Ent_Tube_Name;", "Bacterial"). Any other symbol, and an empty one,
// gives none.
func GenusBySymbol(symbol string) (OrganicGenus, bool) {
	k := reduceGenus(symbol)
	if k == "" {
		return OrganicGenus{}, false
	}
	idx := organicGenera.get()
	i, ok := idx.byKey[k]
	if !ok {
		return OrganicGenus{}, false
	}
	return idx.rows[i].clone(), true
}

// Genera returns every genus of the genus table, in the table's order, which
// is the order of their names. Each call returns a new slice, whose rows a
// caller cannot change the table through.
func Genera() []OrganicGenus {
	rows := organicGenera.get().rows
	out := make([]OrganicGenus, len(rows))
	for i, g := range rows {
		out[i] = g.clone()
	}
	return out
}
