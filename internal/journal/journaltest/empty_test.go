package journaltest

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestBuildersWriteAnEmptyNameAndIdent checks that the builders write a ship
// with no name, a login with no ident and an empty legal state as the game
// spells them, when given Empty or a name of one space, and that the defaults
// do not change.
func TestBuildersWriteAnEmptyNameAndIdent(t *testing.T) {
	for _, c := range []struct {
		name string
		line string // the line with the empty values
		def  string // the line with the defaults
		want map[string]any
		dflt map[string]any
	}{
		{
			name: "load_game",
			line: LoadGame{ShipName: Empty, ShipIdent: Empty}.Line(),
			def:  LoadGame{}.Line(),
			want: map[string]any{"ShipName": "", "ShipIdent": ""},
			dflt: map[string]any{"ShipName": DefaultShipName, "ShipIdent": DefaultShipIdent},
		},
		{
			name: "loadout",
			line: Loadout{ShipName: Empty, ShipIdent: Empty}.Line(),
			def:  Loadout{}.Line(),
			want: map[string]any{"ShipName": "", "ShipIdent": ""},
			dflt: map[string]any{"ShipName": DefaultShipName, "ShipIdent": DefaultShipIdent},
		},
		{
			name: "loadout_name_of_one_space",
			line: Loadout{ShipName: " "}.Line(),
			def:  Loadout{}.Line(),
			want: map[string]any{"ShipName": " ", "ShipIdent": DefaultShipIdent},
			dflt: map[string]any{"ShipName": DefaultShipName},
		},
		{
			name: "set_user_ship_name",
			line: SetUserShipName{UserShipName: Empty, UserShipID: Empty}.Line(),
			def:  SetUserShipName{}.Line(),
			want: map[string]any{"UserShipName": "", "UserShipId": ""},
			dflt: map[string]any{"UserShipName": DefaultShipName, "UserShipId": DefaultShipIdent},
		},
		{
			name: "status_legal_state",
			line: Status{LegalState: Empty}.Line(),
			def:  Status{}.Line(),
			want: map[string]any{"LegalState": ""},
			dflt: map[string]any{"LegalState": DefaultLegalState},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := decodeLine(t, c.line)
			for k, want := range c.want {
				if got[k] != want {
					t.Errorf("%s = %#v, want %#v in %s", k, got[k], want, c.line)
				}
				if want == "" && !strings.Contains(c.line, `"`+k+`":""`) {
					t.Errorf("the line does not spell %s as the game does, %q: %s", k, `"`+k+`":""`, c.line)
				}
			}
			if strings.Contains(c.line, Empty) {
				t.Errorf("the line holds the marker Empty itself: %q", c.line)
			}
			d := decodeLine(t, c.def)
			for k, want := range c.dflt {
				if d[k] != want {
					t.Errorf("by default %s = %#v, want %#v", k, d[k], want)
				}
			}
		})
	}

	t.Run("listed_ship", func(t *testing.T) {
		line := StoredShips{
			ShipsHere:   []ListedShip{{ShipID: 2, Name: Empty}, {ShipID: 3}},
			ShipsRemote: []ListedShip{{ShipID: 4, Name: Empty}, {ShipID: 5, Name: "Made Up Two"}},
		}.Line()
		if strings.Contains(line, Empty) {
			t.Fatalf("the line holds the marker Empty itself: %q", line)
		}
		var l struct {
			ShipsHere   []map[string]any
			ShipsRemote []map[string]any
		}
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("the line is not JSON: %v: %s", err, line)
		}
		if len(l.ShipsHere) != 2 || len(l.ShipsRemote) != 2 {
			t.Fatalf("ships here %d, remote %d; want 2 and 2: %s", len(l.ShipsHere), len(l.ShipsRemote), line)
		}
		for _, c := range []struct {
			what string
			ship map[string]any
			want any // nil: no Name key
		}{
			{"here with Empty", l.ShipsHere[0], ""},
			{"here with no name", l.ShipsHere[1], nil},
			{"remote with Empty", l.ShipsRemote[0], ""},
			{"remote named", l.ShipsRemote[1], "Made Up Two"},
		} {
			got, ok := c.ship["Name"]
			if c.want == nil {
				if ok {
					t.Errorf("%s: Name = %#v, want no Name key", c.what, got)
				}
				continue
			}
			if !ok || got != c.want {
				t.Errorf("%s: Name = %#v (present %t), want %#v", c.what, got, ok, c.want)
			}
		}
		if n := strings.Count(line, `"Name":""`); n != 2 {
			t.Errorf(`the line spells "Name":"" %d times, want 2: %s`, n, line)
		}
	})
}

// decodeLine decodes one line written by a builder, and fails the test when
// it is not a JSON object.
func decodeLine(t *testing.T, line string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("the line is not JSON: %v: %s", err, line)
	}
	return m
}
