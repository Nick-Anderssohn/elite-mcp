package gamedata

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// The frame shift drive table: what a jump depends on and the journal does not
// say of a drive, keyed by the drive's code. The figures are EDDI's, but for
// one maximum fuel written by hand. It holds no optimal mass: a stock drive's
// is worked out from the loadout line, and an engineered one states its own.
var frameShiftDrivesDef = tableDef{
	name: "frame_shift_drives",
	file: "frame_shift_drives.tsv",
	key:  []string{"code"},
	columns: []column{
		{"code", true},
		{"fuel_power", true},
		{"fuel_multiplier", true},
		{"max_fuel_t", true},
		{"neutron_factor", true},
		// alias is a second code for the same row: the starter ship's
		// "…_free" drive. It is not a row of its own.
		{"alias", false},
		// max_fuel_one_source is why max_fuel_t rests on one source, and
		// empty where it does not.
		{"max_fuel_one_source", false},
	},
}

// FrameShiftDrive is one row of the frame shift drive table.
type FrameShiftDrive struct {
	// Code is the drive's code, in normal form.
	Code string
	// Name is the drive's short name: its class and rating, and the word of
	// its family when it is no ordinary drive, as in "6A", "6A SCO" and
	// "8A Mk II". No two rows share one.
	Name string
	// FuelPower and FuelMultiplier are the constants of the jump formula. The
	// multiplier is written as 0.013, not 13.
	FuelPower      float64
	FuelMultiplier float64
	// MaxFuelPerJump is the most fuel the stock drive burns in one jump, in
	// tonnes. Engineering can change it.
	MaxFuelPerJump float64
	// MaxFuelOneSource is empty, or why MaxFuelPerJump rests on one source, a
	// text a model may read.
	MaxFuelOneSource string
	// NeutronFactor is what a neutron star's supercharge multiplies the
	// range by.
	NeutronFactor float64
}

// driveFamily is one family of frame shift drives: the stem of its codes, and
// the word its drives' short names end in, empty for the ordinary ones.
type driveFamily struct {
	stem string
	word string
}

// The words of the families' short names.
const (
	wordSCO  = "SCO"
	wordMkII = "Mk II"
)

// driveFamilies are the families of frame shift drives.
var driveFamilies = []driveFamily{
	{"int_hyperdrive", ""},
	{"int_hyperdrive_overcharge", wordSCO},
	{"int_hyperdrive_overcharge_overchargebooster_mkii", wordMkII},
}

// driveNameWords are the words a typed drive's name may hold beside its class
// and rating, each with the family it names, or "" for a word that every
// drive's name can hold. A word that is not here makes the name no drive's.
var driveNameWords = map[string]string{
	"frame": "", "shift": "", "drive": "", "fsd": "", "with": "",
	"sco": wordSCO, "supercruise": wordSCO, "overcharge": wordSCO,
	"mkii": wordMkII, "mk": wordMkII, "ii": wordMkII, "supercharge": wordMkII, "optimized": wordMkII,
}

// driveName joins a class and rating, such as "6A", and a family's word into
// the short name of a drive.
func driveName(classAndRating, familyWord string) string {
	return strings.TrimSpace(classAndRating + " " + familyWord)
}

// nameOfDriveCode gives the short name of a drive's code, by the rules
// parseCode reads a code by. It returns false for a code that is not a drive's
// or does not tell its class and rating.
func nameOfDriveCode(code string) (string, bool) {
	p := parseCode(code)
	rating := standardRating[p.class]
	i := slices.IndexFunc(driveFamilies, func(f driveFamily) bool { return f.stem == p.base })
	if i < 0 || p.size < 0 || rating == "" {
		return "", false
	}
	return driveName(strconv.Itoa(p.size)+rating, driveFamilies[i].word), true
}

// readDriveName reads a typed name by its words, whatever their case, order
// and punctuation, and gives the short name they mean. The words are one
// class and rating, such as "6A", and words of driveNameWords. "SCO" words
// beside the Mk II drive's are that drive's too, whose full name holds both.
// It returns false for a name with any other word, with no class and rating or
// two, or with "Mk" and "II" not together. The name it gives need not be in
// the table.
func readDriveName(typed string) (string, bool) {
	words := wordsOf(typed)
	if slices.Contains(words, "mk") != slices.Contains(words, "ii") {
		return "", false
	}
	classAndRating, family := "", ""
	for _, w := range words {
		if isClassAndRating(w) {
			if classAndRating != "" {
				return "", false
			}
			classAndRating = strings.ToUpper(w)
			continue
		}
		f, ok := driveNameWords[w]
		if !ok {
			return "", false
		}
		if f != "" && family != wordMkII {
			family = f
		}
	}
	if classAndRating == "" {
		return "", false
	}
	return driveName(classAndRating, family), true
}

// isClassAndRating reports whether a word in lower case is a class and a
// rating run together, such as "6a": digits and then one letter.
func isClassAndRating(w string) bool {
	last := len(w) - 1
	return last > 0 && isDigits(w[:last]) && w[last] >= 'a' && w[last] <= 'z'
}

// frameShiftDriveIndex is the frame shift drive table, ready for lookups.
type frameShiftDriveIndex struct {
	rows   []FrameShiftDrive // in the table's order
	byCode map[string]int    // every code and alias, to its row
}

// loadFrameShiftDrives reads the frame shift drive table from fsys. It fails
// on a code that is not a drive's, on a code, an alias or a short name given
// twice, and on a figure that is not a positive number.
func loadFrameShiftDrives(fsys fs.FS) (*frameShiftDriveIndex, error) {
	rows, err := readTable(fsys, frameShiftDrivesDef)
	if err != nil {
		return nil, err
	}
	idx := &frameShiftDriveIndex{byCode: map[string]int{}}
	names := map[string]bool{}
	for _, r := range rows {
		d := FrameShiftDrive{Code: r.fields["code"], MaxFuelOneSource: r.fields["max_fuel_one_source"]}
		name, ok := nameOfDriveCode(d.Code)
		if !ok || d.Code != Normalize(d.Code) {
			return nil, fmt.Errorf("table frame_shift_drives, line %d: %q is not the code of a frame shift drive in normal form", r.line, d.Code)
		}
		d.Name = name
		for _, f := range []struct {
			column string
			value  *float64
		}{
			{"fuel_power", &d.FuelPower},
			{"fuel_multiplier", &d.FuelMultiplier},
			{"max_fuel_t", &d.MaxFuelPerJump},
			{"neutron_factor", &d.NeutronFactor},
		} {
			if *f.value, ok = positiveNumber(r.fields[f.column]); !ok {
				return nil, fmt.Errorf("table frame_shift_drives, line %d: %s %q is not a positive number", r.line, f.column, r.fields[f.column])
			}
		}
		for _, key := range []string{d.Code, r.fields["alias"]} {
			if key == "" {
				continue
			}
			if _, dup := idx.byCode[key]; dup {
				return nil, fmt.Errorf("table frame_shift_drives, line %d: code %q is given twice", r.line, key)
			}
			idx.byCode[key] = len(idx.rows)
		}
		if names[name] {
			return nil, fmt.Errorf("table frame_shift_drives, line %d: name %q is given twice", r.line, name)
		}
		names[name] = true
		idx.rows = append(idx.rows, d)
	}
	return idx, nil
}

// frameShiftDrives is the frame shift drive table, read at its first use.
var frameShiftDrives = newLazy(func() (*frameShiftDriveIndex, error) { return loadFrameShiftDrives(dataFiles) })

// FrameShiftDriveByCode returns the table's row for a drive's code, in any of
// the journal's forms. It returns false for a code the table does not know.
func FrameShiftDriveByCode(code string) (FrameShiftDrive, bool) {
	idx := frameShiftDrives.get()
	i, ok := idx.byCode[Normalize(code)]
	if !ok {
		return FrameShiftDrive{}, false
	}
	return idx.rows[i], true
}

// FindFrameShiftDrive finds the drive a typed name means. The name is a
// drive's code, or its class and rating as one word with the words of its
// family, in any case, order and punctuation: "SCO 6A", "6A FSD (SCO)" and
// "6A Frame Shift Drive with Supercruise Overcharge" are all the "6A SCO".
// Without a word of a family it is the ordinary drive. A name with any other
// word, such as "5A SCO V1", finds none. When it finds none it returns the
// closest names of the table instead, at most match.MaxSuggestions.
func FindFrameShiftDrive(name string) (drive FrameShiftDrive, ok bool, suggestions []string) {
	if d, ok := FrameShiftDriveByCode(strings.TrimSpace(name)); ok {
		return d, true, nil
	}
	if read, ok := readDriveName(name); ok {
		name = read
	}
	return findLoose(name, frameShiftDrives.get().rows, func(d FrameShiftDrive) string { return d.Name })
}

// FrameShiftDrives returns every row of the frame shift drive table, in the
// table's order. Each call returns a new slice.
func FrameShiftDrives() []FrameShiftDrive {
	return slices.Clone(frameShiftDrives.get().rows)
}

// FrameShiftDriveNames returns the short name of every drive of the table, in
// the table's order. FindFrameShiftDrive finds each. Each call returns a new
// slice.
func FrameShiftDriveNames() []string {
	rows := frameShiftDrives.get().rows
	names := make([]string, len(rows))
	for i, d := range rows {
		names[i] = d.Name
	}
	return names
}
