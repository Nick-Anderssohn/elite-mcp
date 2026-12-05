// Package scenarios holds the owner's questions from
// docs/acceptance-questions.md as executable scenarios: for each one, the
// tool call a model would make, what must be true of any correct answer, and
// the Spansh answers recorded for that call.
//
// It is test support: only test files import it. The in-process tests in app
// and the child-process tests in cmd/elite-mcp run the same scenarios
// against the same recorded sets, so the two levels cannot drift apart, and
// the live tests run the same calls against the real Spansh. It imports no
// project package; the test that uses a set hands it to spanshtest.
package scenarios

import (
	"embed"
	"fmt"
	"io/fs"
)

// Scenario is one of the owner's questions as a tool call.
type Scenario struct {
	ID       string         // as in docs/acceptance-questions.md
	Question string         // the question, word for word
	Tool     string         // the tool a model should call for it
	Args     map[string]any // the call a model would make for this question
	WantRows bool           // true when a correct answer today has at least one row
	// Check reports what is wrong with a successful result, decoded from its
	// JSON text, or nil when it could be a correct answer. It asserts only
	// what is true of any correct answer, never a count, a name or a price:
	// those change daily.
	Check func(result map[string]any) error
}

// All returns every scenario, in the order of docs/acceptance-questions.md.
func All() []Scenario {
	return []Scenario{
		{
			ID:       "S1",
			Question: "Where is the nearest raw material trader to Sol with a large landing pad?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system": "Sol",
				"material_trader":  []string{"raw"},
				"large_pad_only":   true,
			},
			WantRows: true,
			Check: eachRow(byDistance,
				fieldIs("material_trader", "raw"),
				fieldIs("largest_pad", "large"),
				fieldIs("kind", "station"),
			),
		},
		{
			ID:       "S2",
			Question: "Is there a Guardian technology broker within 100 ly of Shinrarta Dezhra that is not on a planet and is less than 2,000 ls from the star?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system":  "Shinrarta Dezhra",
				"technology_broker": []string{"guardian"},
				"max_distance_ly":   100,
				"location":          "orbital",
				"max_arrival_ls":    2000,
			},
			WantRows: false,
			Check: eachRow(anyOrder,
				fieldIs("technology_broker", "guardian"),
				atMost("distance_ly", 100),
				fieldIs("planetary", false),
				atMost("arrival_ls", 2000),
			),
		},
		{
			ID:       "S3",
			Question: "Where is the nearest Interstellar Factors to Deciat? I do not want a fleet carrier.",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system": "Deciat",
				"services":         []string{"interstellar_factors"},
			},
			WantRows: true,
			Check: eachRow(byDistance,
				listHas("services", "interstellar_factors"),
				fieldIsNot("kind", "fleet_carrier"),
			),
		},
		{
			ID:       "M1",
			Question: "Where can I buy Tritium cheapest within 50 ly of Sol, with at least 1,000 in stock?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Sol",
				"commodity":        "Tritium",
				"intent":           "buy",
				"min_quantity":     1000,
				"max_distance_ly":  50,
			},
			WantRows: true,
			Check: all(
				resultIs("commodity", "Tritium"),
				eachRow(rising("price_cr"),
					atLeast("quantity", 1000),
					atMost("distance_ly", 50),
					atMost("market_age_hours", 72),
					fieldIs("kind", "station"),
				),
			),
		},
		{
			ID:       "M2",
			Question: "Where is the best place to sell Platinum within 100 ly of Sol? I need a large pad and demand for at least 500.",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Sol",
				"commodity":        "Platinum",
				"intent":           "sell",
				"min_quantity":     500,
				"max_distance_ly":  100,
				"large_pad_only":   true,
			},
			WantRows: true,
			Check: all(
				resultIs("commodity", "Platinum"),
				eachRow(falling("price_cr"),
					atLeast("quantity", 500),
					atMost("distance_ly", 100),
					fieldIs("largest_pad", "large"),
				),
			),
		},
		{
			ID:       "M3",
			Question: "I need 200 Agronomic Treatment. Which is the nearest station to Lave that sells it, going by data no more than a day old?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Lave",
				"commodity":        "Agronomic Treatment",
				"intent":           "buy",
				"min_quantity":     200,
				"max_age_days":     1,
				"sort_by":          "distance",
			},
			WantRows: false,
			Check: eachRow(byDistance,
				atLeast("quantity", 200),
				atMost("market_age_hours", 24),
			),
		},
	}
}

// recorded holds one replay set per scenario, testdata/<id>/, each with its
// own manifest at its root.
//
//go:embed testdata
var recorded embed.FS

// Set returns the recorded Spansh answers for the scenario id, as a replay
// set for spanshtest: the manifest at its root, the golden request bodies
// and the recorded responses. Every scenario in All has one.
func Set(id string) (fs.FS, error) {
	sub, err := fs.Sub(recorded, "testdata/"+id)
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(sub, "replay.json"); err != nil {
		return nil, fmt.Errorf("scenarios: no recorded set for %q: %w", id, err)
	}
	return sub, nil
}
