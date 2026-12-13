package app

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// madeUpSecurityWarning is the one warning find_systems gives when Spansh's
// security list holds the made-up value of the app's set, word for word.
const madeUpSecurityWarning = `Spansh's security list holds "$GALAXY_MAP_SECURITY_made_up;", which this server does not map: ` +
	`systems with such a value are not found by security, and show no security. ` +
	`This server needs an update to read such a value; tell the user.`

// The paths of the system requests TestUnmappedValueWarningEndToEnd counts.
const (
	systemSearchPath = "/api/systems/search"
	securityListPath = "/api/systems/field_values/security"
)

// TestUnmappedValueWarningEndToEnd asks Y5's question through the whole
// server on the app's set, whose security list is a copy of Y5's with one
// made-up value the server does not map. The answer holds Y5's rows,
// exactly as Y5 answers them on its own set, and exactly one warning, which
// names the made-up value and none of the raw criminal keys the mapping
// holds. No request is added: one security list and one search reach the
// replay server, as for Y5 itself.
func TestUnmappedValueWarningEndToEnd(t *testing.T) {
	y5 := scenarioByID(t, "Y5")
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		ycs, _, ysrv := askScenario(t, y5, p)
		_, want := mcptest.Answer(t, callTool(t, ycs, y5.Tool, y5.Args))
		if _, ok := want["warnings"]; ok {
			t.Fatalf("Y5's own answer has warnings, and its list holds mapped values alone: %v", want["warnings"])
		}

		srv := replay(t, appSet())
		cs, _ := connectWith(t, ysrv.RecordedAt(), p, "--spansh-url="+srv.URL())
		_, got := mcptest.Answer(t, callTool(t, cs, y5.Tool, y5.Args))

		raw, ok := got["warnings"]
		if !ok {
			t.Fatal("the answer has no warnings")
		}
		var warnings []string
		b, err := json.Marshal(raw)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &warnings); err != nil {
			t.Fatalf("warnings is not a list of strings: %v", raw)
		}
		if len(warnings) != 1 || warnings[0] != madeUpSecurityWarning {
			t.Errorf("warnings are %q, want exactly %q", warnings, madeUpSecurityWarning)
		}
		if err := y5.Check(got); err != nil {
			t.Errorf("the answer fails Y5's check: %v", err)
		}
		delete(got, "warnings")
		if !reflect.DeepEqual(asJSON(t, got), asJSON(t, want)) {
			t.Errorf("but for its warnings, the answer differs from Y5's.\n got: %v\nwant: %v", got, want)
		}

		for _, path := range []string{securityListPath, systemSearchPath} {
			if n, wantN := srv.RequestsTo(path), ysrv.RequestsTo(path); n != wantN || n != 1 {
				t.Errorf("%d requests to %s; Y5 sends %d, want 1", n, path, wantN)
			}
		}
	})
}
