package app

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestShipWithNoNameThroughTheReader checks, end to end through the real
// reader, a ship the player has not named, written as the game writes one: a
// login with an empty name and ident, a loadout line with an empty name, a
// later one with a name of one space, and a later login in the same file with
// an empty name and ident and no loadout line after it. The ship has no name and nothing
// in not_known for it, and the ident the loadout lines gave; and a stored
// ship listed with an empty name has no name.
func TestShipWithNoNameThroughTheReader(t *testing.T) {
	first := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	// The player goes back to the main menu and logs in again, which the game
	// writes into the same journal file.
	second := first.Add(30 * time.Minute)
	askedAt := second.Add(10 * time.Minute)
	const storedID = 4

	f := journaltest.New(t)
	f.Journal(journaltest.Name(first, 1),
		journaltest.Fileheader{At: first}.Line(),
		journaltest.Commander{At: first.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: first.Add(5 * time.Second), ShipName: journaltest.Empty, ShipIdent: journaltest.Empty}.Line(),
		journaltest.Location{At: first.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: first.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: first.Add(16 * time.Second), ShipName: journaltest.Empty}.Line(),
		journaltest.StoredShips{
			At:          first.Add(time.Minute),
			ShipsHere:   []journaltest.ListedShip{},
			ShipsRemote: []journaltest.ListedShip{{ShipID: storedID, Name: journaltest.Empty}},
		}.Line(),
		journaltest.Loadout{At: first.Add(2 * time.Minute), ShipName: " "}.Line(),
		journaltest.Commander{At: second.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: second.Add(5 * time.Second), ShipName: journaltest.Empty, ShipIdent: journaltest.Empty}.Line(),
		journaltest.Location{At: second.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: second.Add(15 * time.Second)}.Line(),
	)

	// ask returns the answer of a tool.
	ask := func(t *testing.T, tool string, p mcptest.Path) map[string]any {
		t.Helper()
		cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
		_, got := mcptest.Answer(t, callTool(t, cs, tool, map[string]any{}))
		return got
	}
	// checkShip checks the ship flown, under the property prop.
	checkShip := func(t *testing.T, got map[string]any, prop string) {
		t.Helper()
		ship, ok := got[prop].(map[string]any)
		if !ok {
			t.Fatalf("%s is %T, want the ship: %v", prop, got[prop], got)
		}
		if v, ok := ship["name"]; ok {
			t.Errorf("%s.name = %#v, want none for a ship with no name", prop, v)
		}
		if ship["ident"] != journaltest.DefaultShipIdent {
			t.Errorf("%s.ident = %#v, want the loadout line's %q", prop, ship["ident"], journaltest.DefaultShipIdent)
		}
		for _, field := range []string{"name", "ident"} {
			if notKnownNames(got, prop+"."+field) {
				t.Errorf("not_known names %s.%s: %v", prop, field, got["not_known"])
			}
		}
	}

	t.Run("commander_status", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			checkShip(t, ask(t, statusTool, p), "ship")
		})
	})
	t.Run("ship_loadout", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			checkShip(t, ask(t, loadoutTool, p), "ship")
		})
	})
	t.Run("stored_ships", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got := ask(t, "stored_ships", p)
			checkShip(t, got, "flying")
			ships, _ := got["ships"].([]any)
			if len(ships) != 1 {
				t.Fatalf("ships = %v, want the one stored ship", got["ships"])
			}
			row, _ := ships[0].(map[string]any)
			if row["id"] != float64(storedID) {
				t.Fatalf("the stored ship is %v, want ship %d", row, storedID)
			}
			for _, field := range []string{"name", "ident"} {
				if v, ok := row[field]; ok {
					t.Errorf("the stored ship has %s %#v, want none: it was listed with an empty name and no line gave an ident", field, v)
				}
			}
		})
	})
}
