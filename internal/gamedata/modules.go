package gamedata

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Module is what the tables and the rules say about one module code.
type Module struct {
	// Code is the code in normal form.
	Code string
	// Stem is the key of the table's row for the code's kind of module.
	Stem string
	// Name is the English name of the kind of module.
	Name string
	// Group is the module's family.
	Group ModuleGroup
	// Class is the module's class, the number of its size: 5 for
	// "…_size5_class3", 2 for a medium hardpoint, 0 for a utility mount.
	// HasClass is false when the code does not tell it.
	Class    int
	HasClass bool
	// Rating is the rating letter, one of AllModuleRatings, or "" when the
	// code does not tell it, as for most weapons.
	Rating string
	// Mount is how a weapon is mounted, or "" for a module that has none.
	Mount Mount
	// Size is the size of the hardpoint or utility mount the module is made
	// for, or "" for a module that is not a hardpoint.
	Size HardpointSize
}

// The lowest and highest class of a module: 0 is a utility mount, 8 the
// largest size of core module.
const (
	MinModuleClass = 0
	MaxModuleClass = 8
)

// moduleRatings are the rating letters, best first.
var moduleRatings = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}

// AllModuleRatings returns every rating letter a module can have, from "A",
// the best, to "I". Each call returns a new slice.
func AllModuleRatings() []string { return slices.Clone(moduleRatings) }

// Mount is how a weapon is mounted in its hardpoint.
type Mount string

// The mounts, as the code names them ("_fixed_", "_gimbal_", "_turret_").
const (
	MountFixed     Mount = "fixed"
	MountGimballed Mount = "gimballed"
	MountTurreted  Mount = "turreted"
)

// HardpointSize is the size of a hardpoint, or "tiny" for a utility mount.
type HardpointSize string

// The hardpoint sizes, as the code names them.
const (
	SizeTiny   HardpointSize = "tiny"
	SizeSmall  HardpointSize = "small"
	SizeMedium HardpointSize = "medium"
	SizeLarge  HardpointSize = "large"
	SizeHuge   HardpointSize = "huge"
)

// hardpointClass is the class of a weapon of each hardpoint size.
var hardpointClass = map[HardpointSize]int{
	SizeTiny: 0, SizeSmall: 1, SizeMedium: 2, SizeLarge: 3, SizeHuge: 4,
}

// mountWords are the code's words for each mount.
var mountWords = map[string]Mount{
	"fixed": MountFixed, "gimbal": MountGimballed, "turret": MountTurreted,
}

// standardRating is the rating letter of each class number in "…_classN":
// 1 to 5 give E to A. A row of the module table may carry its own letters
// for the kinds this rule is wrong for.
var standardRating = map[int]string{1: "E", 2: "D", 3: "C", 4: "B", 5: "A"}

// The module table. One row for each kind of module, keyed by its stem: what
// is left of a code when the parts the rules read are taken off. Where that
// leaves two kinds under one stem, the row's key keeps the part that tells
// them apart (int_passengercabin_class1 for an economy cabin).
var modulesDef = tableDef{
	name: "modules",
	file: "modules.tsv",
	key:  []string{"stem"},
	columns: []column{
		{"stem", true},
		{"name", true},
		{"group", true},
		// letters is the row's own rating letter for a class number, as
		// "1=H 2=G", where the standard rule is wrong for it.
		{"letters", false},
	},
}

// moduleRow is one row of the module table.
type moduleRow struct {
	stem    string
	name    string
	group   ModuleGroup
	letters map[int]string
	code    parsedCode // the stem read by the same rules as a code
}

// moduleIndex is the module table, ready for lookups.
type moduleIndex struct {
	rows []moduleRow
	// byBase holds the rows of each base stem: the stem with every part
	// the rules read taken off.
	byBase map[string][]moduleRow
	// names is every English name once, in the table's order.
	names []string
}

// parseLetters reads a letters field such as "1=H 2=G".
func parseLetters(s string) (map[int]string, error) {
	if s == "" {
		return nil, nil
	}
	out := map[int]string{}
	for _, pair := range strings.Fields(s) {
		n, l, ok := strings.Cut(pair, "=")
		num, err := strconv.Atoi(n)
		if !ok || err != nil || !slices.Contains(moduleRatings, l) {
			return nil, fmt.Errorf("letters %q: want pairs like 1=H", s)
		}
		if _, dup := out[num]; dup {
			return nil, fmt.Errorf("letters %q: class %d is given twice", s, num)
		}
		out[num] = l
	}
	return out, nil
}

// loadModules reads the module table from fsys.
func loadModules(fsys fs.FS) (*moduleIndex, error) {
	rows, err := readTable(fsys, modulesDef)
	if err != nil {
		return nil, err
	}
	idx := &moduleIndex{byBase: map[string][]moduleRow{}}
	seen := map[string]bool{}
	for _, r := range rows {
		letters, err := parseLetters(r.fields["letters"])
		if err != nil {
			return nil, fmt.Errorf("table modules, line %d: %w", r.line, err)
		}
		mr := moduleRow{
			stem:    r.fields["stem"],
			name:    r.fields["name"],
			group:   ModuleGroup(r.fields["group"]),
			letters: letters,
			code:    parseCode(r.fields["stem"]),
		}
		idx.rows = append(idx.rows, mr)
		idx.byBase[mr.code.base] = append(idx.byBase[mr.code.base], mr)
		if !seen[mr.name] {
			seen[mr.name] = true
			idx.names = append(idx.names, mr.name)
		}
	}
	return idx, nil
}

// modules is the module table, read at its first use.
var modules = newLazy(func() (*moduleIndex, error) { return loadModules(dataFiles) })

// parsedCode is a code read by the rules: its base stem, and the parts the
// rules read out of it.
type parsedCode struct {
	base string
	// parts are the parts read, each as kind:value ("class:3", "ship:
	// anacondamkii"), so a row's kept parts can be compared with a code's.
	parts []string
	// What the parts say. size and class are -1 when absent.
	armour bool
	size   int
	class  int
	mount  Mount
	hsize  HardpointSize
}

// parseCode reads a code by the rules. On its normal form:
//
//   - "<ship>_armour_<grade>" is hull armour of that ship: the base is
//     "armour_<grade>", and the ship is a part. Armour is class 1.
//   - "<ship>_cockpit" is a cockpit: the base is "cockpit".
//   - "modularcargobaydoor…" is a cargo hatch: the base is
//     "modularcargobaydoor".
//   - Otherwise the code is split at "_", and these words are parts:
//     "sizeN", "classN" and "free" anywhere; and in a hardpoint's code, one
//     that starts "hpt_", the mounts "fixed", "gimbal" and "turret" and the
//     sizes "tiny", "small", "medium", "large" and "huge". The other words,
//     joined by "_", are the base.
func parseCode(code string) parsedCode {
	c := Normalize(code)
	p := parsedCode{size: -1, class: -1}
	if i := strings.Index(c, "_armour_"); i > 0 && i+len("_armour_") < len(c) {
		p.base = "armour_" + c[i+len("_armour_"):]
		p.parts = []string{"ship:" + c[:i]}
		p.armour = true
		return p
	}
	if strings.HasPrefix(c, "armour_") {
		p.base = c
		p.armour = true
		return p
	}
	if ship, ok := strings.CutSuffix(c, "_cockpit"); ok || c == "cockpit" {
		p.base = "cockpit"
		if ok {
			p.parts = []string{"ship:" + ship}
		}
		return p
	}
	if rest, ok := strings.CutPrefix(c, "modularcargobaydoor"); ok {
		p.base = "modularcargobaydoor"
		if rest != "" {
			p.parts = []string{"variant:" + rest}
		}
		return p
	}
	words := strings.Split(c, "_")
	hpt := words[0] == "hpt"
	var base []string
	for _, w := range words {
		if n, ok := numberAfter(w, "size"); ok {
			p.size = n
			p.parts = append(p.parts, "size:"+w[len("size"):])
			continue
		}
		if n, ok := numberAfter(w, "class"); ok {
			p.class = n
			p.parts = append(p.parts, "class:"+w[len("class"):])
			continue
		}
		if w == "free" {
			p.parts = append(p.parts, "free:")
			continue
		}
		if m, ok := mountWords[w]; hpt && ok {
			p.mount = m
			p.parts = append(p.parts, "mount:"+string(m))
			continue
		}
		if _, ok := hardpointClass[HardpointSize(w)]; hpt && ok {
			p.hsize = HardpointSize(w)
			p.parts = append(p.parts, "hsize:"+w)
			continue
		}
		base = append(base, w)
	}
	p.base = strings.Join(base, "_")
	return p
}

// numberAfter reads w as prefix followed by a whole number of at most four
// digits.
func numberAfter(w, prefix string) (int, bool) {
	digits, ok := strings.CutPrefix(w, prefix)
	if !ok || !isDigits(digits) || len(digits) > 4 {
		return 0, false
	}
	n, _ := strconv.Atoi(digits)
	return n, true
}

// find returns the row for a parsed code: among the rows of its base stem,
// those whose kept parts the code all has, the one that keeps the most.
// TestTableIntegrity checks that no code can have two such rows.
func (idx *moduleIndex) find(p parsedCode) (moduleRow, bool) {
	best, found := moduleRow{}, false
	for _, r := range idx.byBase[p.base] {
		if !subset(r.code.parts, p.parts) {
			continue
		}
		if !found || len(r.code.parts) > len(best.code.parts) {
			best, found = r, true
		}
	}
	return best, found
}

// subset reports whether every part of a is in b.
func subset(a, b []string) bool {
	for _, x := range a {
		if !slices.Contains(b, x) {
			return false
		}
	}
	return true
}

// byCode is ModuleByCode on this index.
func (idx *moduleIndex) byCode(code string) (Module, bool) {
	p := parseCode(code)
	r, ok := idx.find(p)
	if !ok {
		return Module{Code: Normalize(code)}, false
	}
	m := Module{Code: Normalize(code), Stem: r.stem, Name: r.name, Group: r.group}
	switch {
	case p.armour:
		m.Class, m.HasClass = 1, true
	case p.size >= 0:
		m.Class, m.HasClass = p.size, true
	case p.hsize != "":
		m.Class, m.HasClass = hardpointClass[p.hsize], true
	}
	if p.class >= 0 {
		if l, ok := r.letters[p.class]; ok {
			m.Rating = l
		} else {
			m.Rating = standardRating[p.class]
		}
	}
	m.Size = p.hsize
	if p.hsize != "" && p.hsize != SizeTiny {
		// A utility mount names a mount in some codes, but the game gives
		// a utility none.
		m.Mount = p.mount
	}
	return m, true
}

// ModuleByCode says what a module code is: its English name and group from
// the module table, and its class, rating, mount and size read out of the
// code by rule. The code may be in any of the journal's forms
// ("$int_hyperdrive_size5_class5_name;", "Int_Hyperdrive_Size5_Class5").
//
// It returns false for a code the table does not know, with only Code set.
// That is not an error: the caller shows the code as it is, with a warning.
func ModuleByCode(code string) (Module, bool) {
	return modules.get().byCode(code)
}

// FindModule finds the kind of module a typed name means, matched loosely
// against the table's English names: case, spaces and punctuation are
// ignored. It returns the name as the table spells it; ModuleByCode gives
// that Name for every code of that kind, and several kinds may share a
// name. A name that matches none is then tried with a final "s" dropped from
// each word of both (findDroppingS). When neither finds one it returns the
// closest names instead.
func FindModule(name string) (match string, ok bool, suggestions []string) {
	names := modules.get().names
	itself := func(s string) string { return s }
	if match, ok, suggestions = findLoose(name, names, itself); ok {
		return match, true, nil
	}
	return findDroppingS(name, names, itself, suggestions)
}

// moduleStems returns the keys of the module table, in the table's order,
// for the tests.
func moduleStems() []string {
	idx := modules.get()
	out := make([]string, len(idx.rows))
	for i, r := range idx.rows {
		out[i] = r.stem
	}
	return out
}

// moduleLetters returns the rows that carry their own letters, by stem, for
// the tests.
func moduleLetters() map[string]map[int]string {
	out := map[string]map[int]string{}
	for _, r := range modules.get().rows {
		if len(r.letters) > 0 {
			out[r.stem] = maps.Clone(r.letters)
		}
	}
	return out
}
