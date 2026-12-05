package scenarios_test

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

func byID(t *testing.T, id string) scenarios.Scenario {
	t.Helper()
	for _, s := range scenarios.All() {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no scenario %s", id)
	return scenarios.Scenario{}
}

func TestAllIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range scenarios.All() {
		if s.ID == "" || s.Question == "" || s.Tool == "" || s.Check == nil {
			t.Errorf("scenario %+v lacks an id, a question, a tool or a check", s)
		}
		if seen[s.ID] {
			t.Errorf("scenario id %s is used twice", s.ID)
		}
		seen[s.ID] = true
		if _, ok := s.Args["reference_system"].(string); !ok {
			t.Errorf("%s: the call names no reference_system", s.ID)
		}
		// The arguments go to a client as JSON.
		if _, err := json.Marshal(s.Args); err != nil {
			t.Errorf("%s: the arguments do not encode: %v", s.ID, err)
		}
	}
}

// TestEveryScenarioHasASet checks that each scenario's recorded set is a
// set the replay server can serve.
func TestEveryScenarioHasASet(t *testing.T) {
	for _, s := range scenarios.All() {
		t.Run(s.ID, func(t *testing.T) {
			set, err := scenarios.Set(s.ID)
			if err != nil {
				t.Fatalf("Set: %v", err)
			}
			srv := spanshtest.New(t, set, spanshtest.Options{})
			if srv.RecordedAt().IsZero() {
				t.Error("the set has no recording time")
			}
		})
	}
}

func TestSetOfAnUnknownID(t *testing.T) {
	for _, id := range []string{"X9", "", "../S1"} {
		if _, err := scenarios.Set(id); err == nil {
			t.Errorf("Set(%q) gave no error", id)
		}
	}
}

// row returns a copy of base with the changes applied; a nil value removes
// the key.
func row(base map[string]any, changes map[string]any) map[string]any {
	r := maps.Clone(base)
	for k, v := range changes {
		if v == nil {
			delete(r, k)
		} else {
			r[k] = v
		}
	}
	return r
}

func result(rows ...map[string]any) map[string]any {
	list := make([]any, len(rows))
	for i, r := range rows {
		list[i] = r
	}
	return map[string]any{"stations": list}
}

// TestChecks checks each scenario's Check against answers that are right
// and answers that each break one rule. Rows are built as the JSON of a
// result decodes: numbers are float64 and lists are []any.
func TestChecks(t *testing.T) {
	s1 := map[string]any{"name": "A", "material_trader": "raw", "largest_pad": "large", "kind": "station", "distance_ly": 1.5}
	s2 := map[string]any{"name": "A", "technology_broker": "guardian", "distance_ly": 99.99, "planetary": false, "arrival_ls": 2000.0}
	s3 := map[string]any{"name": "A", "services": []any{"dock", "interstellar_factors"}, "kind": "station", "distance_ly": 3.0}

	cases := []struct {
		id     string
		name   string
		result map[string]any
		ok     bool
	}{
		{"S1", "right", result(s1, row(s1, map[string]any{"distance_ly": 2.0})), true},
		{"S1", "empty", result(), true},
		{"S1", "no_stations_list", map[string]any{}, false},
		{"S1", "stations_not_a_list", map[string]any{"stations": "none"}, false},
		{"S1", "row_not_an_object", map[string]any{"stations": []any{"x"}}, false},
		{"S1", "other_trader", result(row(s1, map[string]any{"material_trader": "encoded"})), false},
		{"S1", "no_trader", result(row(s1, map[string]any{"material_trader": nil})), false},
		{"S1", "medium_pad", result(row(s1, map[string]any{"largest_pad": "medium"})), false},
		{"S1", "settlement", result(row(s1, map[string]any{"kind": "settlement"})), false},
		{"S1", "out_of_order", result(s1, row(s1, map[string]any{"distance_ly": 1.0})), false},
		{"S1", "distance_not_a_number", result(s1, row(s1, map[string]any{"distance_ly": "2"})), false},
		{"S1", "no_distance", result(s1, row(s1, map[string]any{"distance_ly": nil})), false},

		{"S2", "right", result(s2, row(s2, map[string]any{"distance_ly": 5.0})), true},
		{"S2", "other_broker", result(row(s2, map[string]any{"technology_broker": "human"})), false},
		{"S2", "too_far", result(row(s2, map[string]any{"distance_ly": 100.01})), false},
		{"S2", "planetary", result(row(s2, map[string]any{"planetary": true})), false},
		{"S2", "arrival_too_far", result(row(s2, map[string]any{"arrival_ls": 2001.0})), false},
		{"S2", "no_arrival", result(row(s2, map[string]any{"arrival_ls": nil})), false},

		{"S3", "right", result(s3, row(s3, map[string]any{"distance_ly": 4.0})), true},
		{"S3", "no_interstellar_factors", result(row(s3, map[string]any{"services": []any{"dock"}})), false},
		{"S3", "no_services_list", result(row(s3, map[string]any{"services": nil})), false},
		{"S3", "services_not_a_list", result(row(s3, map[string]any{"services": "dock"})), false},
		{"S3", "fleet_carrier", result(row(s3, map[string]any{"kind": "fleet_carrier"})), false},
		{"S3", "out_of_order", result(s3, row(s3, map[string]any{"distance_ly": 2.0})), false},
	}
	for _, c := range cases {
		t.Run(c.id+"/"+c.name, func(t *testing.T) {
			err := byID(t, c.id).Check(c.result)
			if c.ok && err != nil {
				t.Errorf("Check rejected a right answer: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("Check accepted a wrong answer")
			}
		})
	}
}
