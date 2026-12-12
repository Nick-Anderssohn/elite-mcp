package spansh

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestAbsentFactionsNeverReachSpansh checks that no request asks Spansh for
// a minor faction to be absent: Spansh has no such filter, and five of the
// shapes tried on 2026-12-11 were read as "is present" or "controls" with
// HTTP 200, so a wrong shape would never show as an error. The adapter
// builds the same body with and without absent factions, and a search with
// them through the service sends the golden body of the search without
// them, the only body the replay server accepts.
func TestAbsentFactionsNeverReachSpansh(t *testing.T) {
	ctx := context.Background()

	t.Run("the_same_body_with_and_without", func(t *testing.T) {
		for name, q := range map[string]search.SystemQuery{
			"alone":        {ReferenceSystem: "Sol", MaxDistanceLY: 15},
			"with_present": factionPresentQuery(),
			"with_states":  {ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3, FactionStates: []string{"Boom"}, ControllingFaction: "Mother Gaia"},
		} {
			t.Run(name, func(t *testing.T) {
				body := func(q search.SystemQuery) []byte {
					t.Helper()
					n, err := q.Normalize()
					if err != nil {
						t.Fatal(err)
					}
					req, err := seededClient(t).systemSearch(ctx, n)
					if err != nil {
						t.Fatal(err)
					}
					data, err := json.Marshal(req)
					if err != nil {
						t.Fatal(err)
					}
					return data
				}
				without := body(q)
				// The adapter is handed absent factions and their spellings
				// here only to show that it reads neither: search.Service never
				// hands it either.
				q.FactionsAbsent = []string{"Example Union", "Sol Workers' Party"}
				q.FactionSpellings = search.FactionSpellings{"Example Union": {"Example Union", "EXAMPLE UNION"}}
				with := body(q)
				if string(with) != string(without) {
					t.Errorf("the body with absent factions\n%s\ndiffers from the body without them\n%s", with, without)
				}
				for _, absent := range []string{"Example Union", "EXAMPLE UNION", "Sol Workers"} {
					if strings.Contains(string(with), absent) {
						t.Errorf("the body names the absent faction %q: %s", absent, with)
					}
				}
			})
		}
	})

	t.Run("through_the_service", func(t *testing.T) {
		// The search of the case FactionPresent, with an absent faction the
		// recorded lookup of example union resolves: the replay server
		// accepts no body but the golden one of the search without it.
		r := newReplay(t)
		q := factionPresentQuery()
		q.FactionsAbsent = []string{"example union"}
		page, err := r.svc.Systems(ctx, q)
		if err != nil {
			t.Fatalf("Systems: %v", err)
		}
		if n := r.srv.RequestsTo(systemSearchPath); n != 1 {
			t.Errorf("%d searches sent, want the one search of the call", n)
		}
		if len(page.Systems) == 0 || page.Scanned != len(page.Systems)+page.Dropped || page.Dropped != 0 {
			t.Errorf("%d rows, scanned %d, dropped %d; want every recorded row kept and counted", len(page.Systems), page.Scanned, page.Dropped)
		}
	})
}

// TestNoGoldenRequestAsksForAbsence reads every golden request body the
// adapter builds, every file under requests/ but those of requests/raw/,
// which were sent by hand, and fails on anything that could ask Spansh for
// something to be absent: a key not or exclude, a comparison other than
// <=>, or a value that starts with "!". Each body is read as JSON, not as
// text, since some golden files write <=> with its characters escaped.
func TestNoGoldenRequestAsksForAbsence(t *testing.T) {
	fsys := os.DirFS(replayDir)
	read := 0
	err := fs.WalkDir(fsys, "requests", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == "requests/raw" {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(p) != ".json" {
			return nil
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		var body any
		if err := json.Unmarshal(data, &body); err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		read++
		for _, why := range asksForAbsence(body, "") {
			t.Errorf("%s: %s", p, why)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if read < 30 {
		t.Errorf("read %d golden bodies, want every one of the set", read)
	}
	// The rule catches each shape it names.
	for _, shape := range []string{
		`{"filters": {"minor_faction_presences": [{"name": {"value": ["X"], "not": true}}]}}`,
		`{"filters": {"controlling_minor_faction": {"value": ["X"], "exclude": true}}}`,
		`{"filters": {"population": {"comparison": "<>", "value": [1, 2]}}}`,
		`{"filters": {"controlling_minor_faction": {"value": ["!X"]}}}`,
	} {
		var body any
		if err := json.Unmarshal([]byte(shape), &body); err != nil {
			t.Fatal(err)
		}
		if len(asksForAbsence(body, "")) == 0 {
			t.Errorf("the rule does not catch %s", shape)
		}
	}
	var ok any
	if err := json.Unmarshal([]byte(`{"filters": {"distance": {"comparison": "<=>", "min": 0, "max": 15}}}`), &ok); err != nil {
		t.Fatal(err)
	}
	if why := asksForAbsence(ok, ""); why != nil {
		t.Errorf("the rule refuses a range: %q", why)
	}
}

// asksForAbsence returns why the JSON value v, found at where, could ask
// for something to be absent, or nil.
func asksForAbsence(v any, where string) []string {
	var out []string
	switch v := v.(type) {
	case map[string]any:
		for key, child := range v {
			at := where + "/" + key
			switch {
			case key == "not" || key == "exclude":
				out = append(out, "holds the key "+at)
			case key == "comparison" && child != "<=>":
				out = append(out, "holds the comparison "+at+" = "+jsonText(child))
			}
			out = append(out, asksForAbsence(child, at)...)
		}
	case []any:
		for _, child := range v {
			out = append(out, asksForAbsence(child, where+"[]")...)
		}
	case string:
		if strings.HasPrefix(v, "!") {
			out = append(out, "holds the value "+where+" = "+jsonText(v))
		}
	}
	return out
}

// jsonText writes v as JSON, for a message.
func jsonText(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return reflect.TypeOf(v).String()
	}
	return string(data)
}
