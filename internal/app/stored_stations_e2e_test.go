package app

import (
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestStoredThingsNameTheirStations checks, end to end through the real
// reader, that the two stored tools read every journal file inside the
// look-back: the newest file holds both lists, and what only older files say
// is in the answers. A stored module and a stored ship at a station that only
// an older file names have that station's name, and no warning counts them;
// one at a station no file names has its system alone, with the warning; one
// the list names as in transit, sent for in an older file, has its
// destination and arrival; and a stored ship whose name and ident only an
// older loadout line gives has them.
func TestStoredThingsNameTheirStations(t *testing.T) {
	newest := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	naming := newest.AddDate(0, 0, -20)
	sending := newest.AddDate(0, 0, -10)
	askedAt := newest.Add(10 * time.Minute)

	// The made-up places and things of the folder. The systems and stations
	// are well-known public ones; the market ids are made up.
	const (
		hutton        = "Hutton Orbital"
		huttonSystem  = journaltest.DefaultRemoteSystem
		huttonMarket  = journaltest.DefaultRemoteMarketID
		unnamedSystem = "Barnard's Star"
		unnamedMarket = 3000000099

		atHuttonCode   = "int_hyperdrive_size5_class5"
		unnamedCode    = "hpt_pulselaser_fixed_medium"
		fetchedCode    = "int_fuelscoop_size3_class5"
		fetchedSlot    = 5
		cobraAtHutton  = 7
		type6Unnamed   = 9
		sentShip       = 4
		namedShip      = 3
		namedShipName  = "Made Up Three"
		namedShipIdent = "TP-03"
		transferTime   = int64(20 * 24 * 60 * 60) // arrives after askedAt
	)
	fetchedAt := sending.Add(10 * time.Minute)
	transferredAt := sending.Add(11 * time.Minute)
	fetchedArrives := fetchedAt.Add(time.Duration(transferTime) * time.Second).Format(time.RFC3339)
	transferArrives := transferredAt.Add(time.Duration(transferTime) * time.Second).Format(time.RFC3339)

	// loginAt returns the lines of a login docked at the default station,
	// aboard the default ship, at a time.
	loginAt := func(at time.Time) []string {
		return []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
			journaltest.Location{At: at.Add(10 * time.Second), Docked: true}.Line(),
			journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
			journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		}
	}

	f := journaltest.New(t)
	// The oldest file alone names Hutton Orbital.
	f.Journal(journaltest.Name(naming, 1), append(loginAt(naming),
		journaltest.Undocked{At: naming.Add(time.Minute)}.Line(),
		journaltest.Docked{At: naming.Add(20 * time.Minute), StationName: hutton, StationType: "Outpost",
			StarSystem: huttonSystem, MarketID: huttonMarket}.Line(),
		journaltest.Undocked{At: naming.Add(21 * time.Minute), StationName: hutton, MarketID: huttonMarket}.Line(),
	)...)
	// An older file names and stores the Asp Explorer, and sends for a module
	// and a ship.
	f.Journal(journaltest.Name(sending, 1), append(loginAt(sending),
		journaltest.ShipyardSwap{At: sending.Add(time.Minute), ShipType: "asp", ShipTypeLocalised: "Asp Explorer", ShipID: namedShip}.Line(),
		journaltest.Loadout{At: sending.Add(2 * time.Minute), Ship: "asp", ShipID: namedShip, ShipName: namedShipName, ShipIdent: namedShipIdent}.Line(),
		journaltest.ShipyardSwap{At: sending.Add(3 * time.Minute), ShipType: journaltest.DefaultShip, ShipTypeLocalised: journaltest.DefaultShipLocalised,
			ShipID: journaltest.DefaultShipID, OldShip: "asp", OldShipID: namedShip}.Line(),
		journaltest.Loadout{At: sending.Add(4 * time.Minute)}.Line(),
		journaltest.StoredModules{At: sending.Add(5 * time.Minute), Items: []journaltest.ListedModule{
			{Name: fetchedCode, StorageSlot: fetchedSlot, StarSystem: unnamedSystem, MarketID: unnamedMarket, TransferCost: 1500, TransferTime: 600},
		}}.Line(),
		journaltest.FetchRemoteModule{At: fetchedAt, StorageSlot: fetchedSlot, StoredItem: fetchedCode, TransferTime: transferTime}.Line(),
		journaltest.ShipyardTransfer{At: transferredAt, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", ShipID: sentShip, TransferTime: transferTime}.Line(),
	)...)
	// The newest file holds both lists, written at Abraham Lincoln.
	f.Journal(journaltest.Name(newest, 1), append(loginAt(newest),
		journaltest.StoredModules{At: newest.Add(time.Minute), Items: []journaltest.ListedModule{
			{Name: atHuttonCode, StorageSlot: 1, StarSystem: huttonSystem, MarketID: huttonMarket, TransferCost: 1500, TransferTime: 600},
			{Name: unnamedCode, StorageSlot: 2, StarSystem: unnamedSystem, MarketID: unnamedMarket, TransferCost: 1500, TransferTime: 600},
			{Name: fetchedCode, StorageSlot: fetchedSlot, InTransit: true},
		}}.Line(),
		journaltest.StoredShips{
			At:        newest.Add(2 * time.Minute),
			ShipsHere: []journaltest.ListedShip{{ShipID: namedShip, ShipType: "asp", ShipTypeLocalised: "Asp Explorer", Value: 6000000}},
			ShipsRemote: []journaltest.ListedShip{
				{ShipID: cobraAtHutton, ShipType: "cobramkiii", ShipTypeLocalised: "Cobra Mk III", Value: 300000,
					StarSystem: huttonSystem, ShipMarketID: huttonMarket},
				{ShipID: type6Unnamed, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", Value: 1000000,
					StarSystem: unnamedSystem, ShipMarketID: unnamedMarket},
				{ShipID: sentShip, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", Value: 1000000, InTransit: true},
			},
		}.Line(),
	)...)

	// ask returns the answer of a tool.
	ask := func(t *testing.T, tool string, p mcptest.Path) map[string]any {
		t.Helper()
		cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
		_, got := mcptest.Answer(t, callTool(t, cs, tool, map[string]any{}))
		return got
	}
	// rowOf returns the row of a list whose key holds want.
	rowOf := func(t *testing.T, got map[string]any, list, key string, want any) map[string]any {
		t.Helper()
		rows, _ := got[list].([]any)
		for _, r := range rows {
			if row, _ := r.(map[string]any); row[key] == want {
				return row
			}
		}
		t.Fatalf("no row of %s has %s %v: %v", list, key, want, got[list])
		return nil
	}
	moduleRow := func(t *testing.T, p mcptest.Path, code string) (map[string]any, map[string]any) {
		t.Helper()
		got := ask(t, "stored_modules", p)
		return got, rowOf(t, got, "modules", "code", code)
	}
	shipRow := func(t *testing.T, p mcptest.Path, id int) (map[string]any, map[string]any) {
		t.Helper()
		got := ask(t, "stored_ships", p)
		return got, rowOf(t, got, "ships", "id", float64(id))
	}
	// oneNotNamed is the one warning of each answer: of all its rows, only the
	// one at a station no file names is counted.
	oneNotNamed := "1 stored item is at a station no journal read names, so only its system is given."
	checkWarnings := func(t *testing.T, got map[string]any) {
		t.Helper()
		list, _ := got["warnings"].([]any)
		if !slices.Contains(list, any(oneNotNamed)) {
			t.Errorf("warnings %v, want %q: only the station no file names", list, oneNotNamed)
		}
	}
	// checkPlace checks a row's place.
	checkPlace := func(t *testing.T, row map[string]any, system, station string, inTransit bool, arrives string) {
		t.Helper()
		for key, want := range map[string]any{"system": system, "station": station, "arrives_at": arrives} {
			if want == "" {
				if v, ok := row[key]; ok {
					t.Errorf("%s = %#v, want none", key, v)
				}
			} else if row[key] != want {
				t.Errorf("%s = %#v, want %q", key, row[key], want)
			}
		}
		if row["in_transit"] != inTransit {
			t.Errorf("in_transit = %#v, want %v", row["in_transit"], inTransit)
		}
	}

	t.Run("named_in_an_older_file", func(t *testing.T) {
		t.Run("stored_modules", func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				got, row := moduleRow(t, p, atHuttonCode)
				checkPlace(t, row, huttonSystem, hutton, false, "")
				checkWarnings(t, got)
			})
		})
		t.Run("stored_ships", func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				got, row := shipRow(t, p, cobraAtHutton)
				checkPlace(t, row, huttonSystem, hutton, false, "")
				checkWarnings(t, got)
			})
		})
	})
	t.Run("named_in_no_file", func(t *testing.T) {
		t.Run("stored_modules", func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				got, row := moduleRow(t, p, unnamedCode)
				checkPlace(t, row, unnamedSystem, "", false, "")
				checkWarnings(t, got)
			})
		})
		t.Run("stored_ships", func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				got, row := shipRow(t, p, type6Unnamed)
				checkPlace(t, row, unnamedSystem, "", false, "")
				checkWarnings(t, got)
			})
		})
	})
	t.Run("in_transit_sent_for_in_an_older_file", func(t *testing.T) {
		t.Run("stored_modules", func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				_, row := moduleRow(t, p, fetchedCode)
				checkPlace(t, row, journaltest.DefaultSystem, journaltest.DefaultStation, true, fetchedArrives)
			})
		})
		t.Run("stored_ships", func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				_, row := shipRow(t, p, sentShip)
				checkPlace(t, row, journaltest.DefaultSystem, journaltest.DefaultStation, true, transferArrives)
			})
		})
	})
	t.Run("ident_from_an_older_file", func(t *testing.T) {
		t.Run("stored_ships", func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				_, row := shipRow(t, p, namedShip)
				if row["ident"] != namedShipIdent || row["name"] != namedShipName {
					t.Errorf("name %#v, ident %#v; want the older loadout line's %q and %q", row["name"], row["ident"], namedShipName, namedShipIdent)
				}
				checkPlace(t, row, journaltest.DefaultSystem, journaltest.DefaultStation, false, "")
			})
		})
	})
}
