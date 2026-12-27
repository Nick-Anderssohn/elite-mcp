package gamedata

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// The pattern every table follows.
//
// A table is one file under data/, embedded in the binary, in one plain text
// format: tab-separated values, one row on a line. The first line that is
// not a comment names the columns. A line that starts with "#" is a comment
// and a blank line is skipped. Every row has exactly one field for each
// column, and no field holds a tab.
//
// A table is read once, at its first use, behind a once-guard (lazy). Nothing
// is read when the program starts.
//
// data/manifest.json has an entry for each table. It says where each
// column's values came from, which rows were written by hand, which rows are
// marked unsure and why, and which differences from a cross-check source are
// accepted and why. TestTableIntegrity checks every table against its entry,
// and the cross-check in livecheck reads the accepted differences.
//
// A lookup returns a value and whether it was found. A symbol that is in no
// table is never an error. A typed name is looked up loosely through
// findLoose, the one helper every table uses for that. The names of
// materials, modules, kinds of module and kinds of synthesis are then tried
// with a final "s" dropped, through findDroppingS, and a kind of module or of
// synthesis also by its words with a final "s" dropped (FindModuleGroups,
// FindSynthesisKinds).

//go:embed data/*.tsv data/manifest.json
var dataFiles embed.FS

// tableDef describes one table: its name, which is its key in the manifest,
// its file under data/, its columns in the order the file gives them, and
// the columns that together hold each row's key: one column for most tables,
// two for a table of pairs.
type tableDef struct {
	name    string
	file    string
	key     []string
	columns []column
}

// keySeparator joins the fields of a key that spans several columns, as in
// "300100/frame_shift_drive". The manifest names such a row by its key.
const keySeparator = "/"

// keyOf returns r's key: its key fields, joined by keySeparator.
func (d tableDef) keyOf(r row) string {
	parts := make([]string, len(d.key))
	for i, k := range d.key {
		parts[i] = r.fields[k]
	}
	return strings.Join(parts, keySeparator)
}

// column is one column of a table, and whether every row must fill it.
type column struct {
	name     string
	required bool
}

// columnNames returns the names of d's columns, in order.
func (d tableDef) columnNames() []string {
	names := make([]string, len(d.columns))
	for i, c := range d.columns {
		names[i] = c.name
	}
	return names
}

// tableDefs is every table, in a fixed order. TestTableIntegrity has one
// subtest for each.
var tableDefs = []tableDef{modulesDef, powerPlantsDef, starClassesDef, materialsDef, engineersDef, engineerOffersDef, blueprintsDef, experimentalEffectsDef, ranksDef, powerplayGoodsDef, synthesisDef, organicSpeciesDef, organicGeneraDef, frameShiftDrivesDef, guardianFSDBoostersDef}

// row is one row of a table file: its line number, for errors, and its
// fields by column name.
type row struct {
	line   int
	fields map[string]string
}

// readTable reads d's file from fsys, which is dataFiles but in tests. It fails when the header does not name d's
// columns in order, when a row has the wrong number of fields, or when a
// required field is empty.
func readTable(fsys fs.FS, d tableDef) ([]row, error) {
	data, err := fs.ReadFile(fsys, "data/"+d.file)
	if err != nil {
		return nil, fmt.Errorf("table %s: %w", d.name, err)
	}
	want := d.columnNames()
	var header []string
	var rows []row
	sc := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if header == nil {
			if !slices.Equal(fields, want) {
				return nil, fmt.Errorf("table %s: the header names %q, want %q", d.name, fields, want)
			}
			header = fields
			continue
		}
		if len(fields) != len(header) {
			return nil, fmt.Errorf("table %s, line %d: %d fields, want %d", d.name, n, len(fields), len(header))
		}
		r := row{line: n, fields: make(map[string]string, len(header))}
		for i, c := range d.columns {
			v := strings.TrimSpace(fields[i])
			if c.required && v == "" {
				return nil, fmt.Errorf("table %s, line %d: column %s is empty", d.name, n, c.name)
			}
			r.fields[c.name] = v
		}
		rows = append(rows, r)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("table %s: %w", d.name, err)
	}
	if header == nil {
		return nil, fmt.Errorf("table %s: no header", d.name)
	}
	return rows, nil
}

// positiveNumber reads a table's figure: a finite number above 0.
func positiveNumber(s string) (float64, bool) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !(v > 0) || math.IsInf(v, 1) {
		return 0, false
	}
	return v, true
}

// lazy holds a value that is built at its first use and never again. Every
// table is held in one, so nothing is read before a lookup needs it.
type lazy[T any] struct {
	once  sync.Once
	build func() (T, error)
	value T
	// builds counts how often build ran, for the tests: at most once.
	builds int
}

// newLazy returns a lazy value that build makes. It does not call build.
func newLazy[T any](build func() (T, error)) *lazy[T] {
	return &lazy[T]{build: build}
}

// get returns the value, building it on the first call. The tables are
// embedded in the binary and TestTableIntegrity reads each of them, so a
// table that cannot be read is a defect of the build, not of the input: get
// panics then, as regexp.MustCompile does on a bad pattern.
func (l *lazy[T]) get() T {
	l.once.Do(func() {
		l.builds++
		v, err := l.build()
		if err != nil {
			panic("gamedata: " + err.Error())
		}
		l.value = v
	})
	return l.value
}

// findLoose finds the entry whose name matches given, ignoring case, spaces
// and punctuation, through match. When none matches it returns the closest
// names instead. Every table that is looked up by a typed name uses it.
func findLoose[T any](given string, entries []T, name func(T) string) (found T, ok bool, suggestions []string) {
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = name(e)
	}
	m, ok, suggestions := match.Match(given, names)
	if !ok {
		return found, false, suggestions
	}
	return entries[slices.Index(names, m)], true, nil
}

// findDroppingS is the second step of four lookups, tried when findLoose
// found nothing: a material's name (FindMaterial), a module's name
// (FindModule), a kind of module (ModuleGroupNamed, and so
// FindModuleGroups and FindModuleGroup) and a kind of synthesis
// (FindSynthesisKinds). It finds the entry
// whose name equals given once a final "s" is dropped from each word of
// both, through match.MatchDroppingS, so "Pulse Lasers" finds "Pulse Laser".
// When two names fit it finds none, and suggests them; when none fits it
// returns the first step's suggestions, which it is given.
//
// No other lookup drops an "s": not an engineer's name, a blueprint's or an
// effect's. findLoose, findInGroup and fitsWords never do, since other
// lookups share them.
func findDroppingS[T any](given string, entries []T, name func(T) string, firstSuggestions []string) (found T, ok bool, suggestions []string) {
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = name(e)
	}
	m, ok, fits := match.MatchDroppingS(given, names)
	if ok {
		return entries[slices.Index(names, m)], true, nil
	}
	if len(fits) > 0 {
		return found, false, fits
	}
	return found, false, firstSuggestions
}

// findInGroup finds what a typed name means among the entries of one module
// group: a blueprint or an experimental effect. FindBlueprint and FindEffect
// both use it. It tries two steps.
//
// First, loosely, through match: against each entry's English name and
// against its journal names (codes) together. Then by words: the typed name
// fits an entry's English name when, reduced to its letters and digits, it is
// what some of the name's words give when they are kept in their order and
// run together (fitsWords). The second step finds an entry only when the
// typed name fits exactly one name of the group.
//
// When neither step finds one entry, it returns every entry's name, in the
// entries' order, as suggestions: a group has few.
func findInGroup[T any](given string, entries []T, name func(T) string, codes func(T) []string) (found T, ok bool, suggestions []string) {
	var candidates []string
	var owner []int
	for i, e := range entries {
		for _, c := range append([]string{name(e)}, codes(e)...) {
			candidates = append(candidates, c)
			owner = append(owner, i)
		}
	}
	if m, ok, _ := match.Match(given, candidates); ok {
		return entries[owner[slices.Index(candidates, m)]], true, nil
	}
	fit := -1
	for i, e := range entries {
		if !fitsWords(given, name(e)) {
			continue
		}
		if fit >= 0 {
			fit = -1
			break
		}
		fit = i
	}
	if fit >= 0 {
		return entries[fit], true, nil
	}
	for _, e := range entries {
		suggestions = append(suggestions, name(e))
	}
	return found, false, suggestions
}

// wordsOf returns a name's words: its runs of letters and digits, in lower
// case. "Enhanced, Low Power Shields" gives enhanced, low, power and shields.
func wordsOf(name string) []string {
	return strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !isWordRune(r) })
}

// isWordRune reports whether r is part of a word: a letter or a digit.
// wordsOf and WriteOutAbbreviations read a word so.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// fitsWords reports whether typed fits name by its words: whether typed,
// reduced to its letters and digits in lower case, is what some of name's
// words give when they are kept in their order and run together. So
// "Increased Range" fits "Increased FSD Range" and "Lightweight" fits "Light
// Weight Chaff Launcher". A typed name with no letters or digits fits
// nothing.
func fitsWords(typed, name string) bool {
	return fitsWordList(wordsOf(typed), wordsOf(name))
}

// fitsWordsDroppingS is fitsWords with a final "s" dropped from each word of
// both, so "limpet controllers" fits "Collector Limpet Controller". Only
// FindModuleGroups and FindSynthesisKinds read a name so; fitsWords, which
// blueprints and effects share, never drops an "s".
func fitsWordsDroppingS(typed, name string) bool {
	return fitsWordList(droppingS(wordsOf(typed)), droppingS(wordsOf(name)))
}

// droppingS returns words, each without a final "s".
func droppingS(words []string) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = strings.TrimSuffix(w, "s")
	}
	return out
}

// fitsWordList reports whether the typed words, run together, are what some
// of the name's words give when they are kept in their order and run
// together. Typed words with no letter or digit fit nothing.
func fitsWordList(typed, name []string) bool {
	key := strings.Join(typed, "")
	if key == "" {
		return false
	}
	// reach[i] is whether the first i letters of key are some of the words
	// seen so far, in order, run together.
	reach := make([]bool, len(key)+1)
	reach[0] = true
	for _, w := range name {
		// From the end, so that one word is used at most once.
		for i := len(key) - len(w); i >= 0; i-- {
			if reach[i] && key[i:i+len(w)] == w {
				reach[i+len(w)] = true
			}
		}
	}
	return reach[len(key)]
}

// Ingredient is one material of a recipe, and how many of it one roll
// spends.
type Ingredient struct {
	// Material is the material's symbol, in normal form, as the materials
	// table keys it.
	Material string
	Count    int
}

// parseIngredients reads a recipe as a table writes it: "symbol:count" pairs
// with a space between two, such as "iron:1 conductivecomponents:1". An
// empty field is no recipe. Each symbol must be in normal form, given once,
// with a count of 1 or more.
func parseIngredients(s string) ([]Ingredient, error) {
	var out []Ingredient
	for _, pair := range strings.Fields(s) {
		sym, n, ok := strings.Cut(pair, ":")
		count, err := strconv.Atoi(n)
		if !ok || err != nil || count < 1 || sym == "" || sym != Normalize(sym) {
			return nil, fmt.Errorf("recipe %q: want symbol:count pairs, each count 1 or more", s)
		}
		if slices.ContainsFunc(out, func(i Ingredient) bool { return i.Material == sym }) {
			return nil, fmt.Errorf("recipe %q: %s is given twice", s, sym)
		}
		out = append(out, Ingredient{Material: sym, Count: count})
	}
	return out, nil
}

// parseModuleGroups reads module groups as a table writes them, with a space
// between two. Each must be one of the groups, given once.
func parseModuleGroups(s string) ([]ModuleGroup, error) {
	var out []ModuleGroup
	for _, f := range strings.Fields(s) {
		g := ModuleGroup(f)
		if !g.Valid() {
			return nil, fmt.Errorf("%q is not a module group", f)
		}
		if slices.Contains(out, g) {
			return nil, fmt.Errorf("module group %s is given twice", g)
		}
		out = append(out, g)
	}
	return out, nil
}
