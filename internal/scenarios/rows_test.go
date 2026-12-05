package scenarios

import (
	"reflect"
	"testing"
)

// TestRowsReadsTheToolsList checks that every scenario's tool has a rows
// key, and that Rows returns the list under it and nothing else.
func TestRowsReadsTheToolsList(t *testing.T) {
	for _, s := range All() {
		key, ok := rowsKeys[s.Tool]
		if !ok {
			t.Errorf("%s: the tool %s has no rows key", s.ID, s.Tool)
			continue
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
