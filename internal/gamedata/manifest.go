package gamedata

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
)

// manifest is data/manifest.json: where every table's values came from.
type manifest struct {
	// Sources are every source a table was copied from or checked against,
	// by id.
	Sources map[string]manifestSource `json:"sources"`
	// Tables has one entry for each table, by the table's name.
	Tables map[string]manifestTable `json:"tables"`
}

// manifestSource is one source. A source a column is copied from names its
// licence, repository and the commit that was read. A source used only to
// check values says so in Use, and nothing is copied from it.
type manifestSource struct {
	Name       string `json:"name"`
	Licence    string `json:"licence"`
	Repository string `json:"repository"`
	Commit     string `json:"commit,omitempty"`
	// Use is "copy" for a source columns are copied from, and "check" for
	// one that is only read to check a value or learn a fact.
	Use string `json:"use"`
	URL string `json:"url,omitempty"`
	// Note says, where a source needs it, how it was read and what was or
	// was not taken from it.
	Note string `json:"note,omitempty"`
}

// manifestTable is a table's entry.
type manifestTable struct {
	File string `json:"file"`
	// Columns says, for each column, where its values came from.
	Columns map[string]manifestColumn `json:"columns"`
	// HandWrittenRows are the keys of rows written by hand in a table whose
	// other rows were copied.
	HandWrittenRows []string `json:"hand_written_rows"`
	// UnsureRows are the rows marked unsure, each with its reason.
	UnsureRows []unsureRow `json:"unsure_rows"`
	// AcceptedDifferences are the differences from a cross-check source
	// that are accepted, each with its reason.
	AcceptedDifferences []AcceptedDifference `json:"accepted_differences"`
}

// manifestColumn is where one column's values came from: copied from a
// source, at a path in it; or written by hand, from facts the named sources
// agree on.
type manifestColumn struct {
	Source          string   `json:"source,omitempty"`
	Path            string   `json:"path,omitempty"`
	WrittenByHand   bool     `json:"written_by_hand,omitempty"`
	AgreeingSources []string `json:"agreeing_sources,omitempty"`
	Note            string   `json:"note,omitempty"`
}

// unsureRow is a row marked unsure.
type unsureRow struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

// AcceptedDifference is one difference between a table and a source it is
// cross-checked against that the manifest accepts, with the reason. Code is
// the game code of the row, in normal form; Field is the field that differs;
// Ours and Theirs are the two values as text.
type AcceptedDifference struct {
	Source string `json:"source"`
	Code   string `json:"code"`
	Field  string `json:"field"`
	Ours   string `json:"ours"`
	Theirs string `json:"theirs"`
	Reason string `json:"reason"`
}

// readManifest reads data/manifest.json from fsys, refusing a field it does
// not know.
func readManifest(fsys fs.FS) (manifest, error) {
	data, err := fs.ReadFile(fsys, "data/manifest.json")
	if err != nil {
		return manifest{}, fmt.Errorf("manifest: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m manifest
	if err := dec.Decode(&m); err != nil {
		return manifest{}, fmt.Errorf("manifest: %w", err)
	}
	return m, nil
}

// theManifest is the manifest, read at its first use.
var theManifest = newLazy(func() (manifest, error) { return readManifest(dataFiles) })

// AcceptedDifferences returns the differences the manifest accepts between
// the table of that name ("modules", "materials", "blueprints") and the
// sources it is cross-checked against. A table with none, or no such table, gives none.
func AcceptedDifferences(table string) []AcceptedDifference {
	return theManifest.get().Tables[table].AcceptedDifferences
}
