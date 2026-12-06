package gamedata

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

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
// findLoose, the one helper every table uses for that.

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
var tableDefs = []tableDef{modulesDef, powerPlantsDef, starClassesDef, materialsDef, engineersDef, engineerOffersDef}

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
