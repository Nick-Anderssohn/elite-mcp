package scenarios

import (
	"reflect"
	"testing"
)

// TestRowsReadsTheToolsList checks that every scenario's tool either has a
// rows key, and Rows returns the list under it and nothing else, or is listed
// as having no rows, and Rows returns nil whatever the result holds; and
// that HasRows says which. No tool may be both.
func TestRowsReadsTheToolsList(t *testing.T) {
	for tool := range rowlessTools {
		if key, ok := rowsKeys[tool]; ok {
			t.Errorf("the tool %s has the rows key %s and is listed as having no rows", tool, key)
		}
	}
	for _, s := range All() {
		key, ok := rowsKeys[s.Tool]
		if !ok {
			if !rowlessTools[s.Tool] {
				t.Errorf("%s: the tool %s has no rows key and is not listed as having no rows", s.ID, s.Tool)
				continue
			}
			if s.HasRows() {
				t.Errorf("%s: HasRows is true for %s, a tool with no rows", s.ID, s.Tool)
			}
			rows := []any{map[string]any{"name": "A"}}
			for _, result := range []map[string]any{{}, {"": rows}, {stationRows: rows, systemRows: rows}} {
				if got := s.Rows(result); got != nil {
					t.Errorf("%s: Rows(%v) = %v, want nil for a tool with no rows", s.ID, result, got)
				}
			}
			continue
		}
		if !s.HasRows() {
			t.Errorf("%s: HasRows is false for %s, whose rows are under %s", s.ID, s.Tool, key)
		}
		rows := []any{map[string]any{"name": "A"}}
		if got := s.Rows(map[string]any{key: rows, "other": []any{1}}); !reflect.DeepEqual(got, rows) {
			t.Errorf("%s: Rows = %v, want %v", s.ID, got, rows)
		}
		for _, result := range []map[string]any{{}, {key: "none"}, {"other": rows}} {
			if got := s.Rows(result); got != nil {
				t.Errorf("%s: Rows(%v) = %v, want nil", s.ID, result, got)
			}
		}
	}
}

// TestSystemDistanceScenariosHaveNoRows checks that the system_distance
// scenarios exist, that none of them wants rows, and that the tool is listed
// as having none: its answer is one figure, and no rows key is made up for
// it.
func TestSystemDistanceScenariosHaveNoRows(t *testing.T) {
	const tool = "system_distance"
	if !rowlessTools[tool] {
		t.Errorf("%s is not listed as having no rows", tool)
	}
	if key, ok := rowsKeys[tool]; ok {
		t.Errorf("%s has the rows key %s", tool, key)
	}
	n := 0
	for _, s := range All() {
		if s.Tool != tool {
			continue
		}
		n++
		if s.WantRows {
			t.Errorf("%s wants rows; a %s answer has none", s.ID, tool)
		}
		if s.HasRows() {
			t.Errorf("%s: HasRows is true; a %s answer has none", s.ID, tool)
		}
	}
	if n == 0 {
		t.Errorf("no scenario calls %s", tool)
	}
}
