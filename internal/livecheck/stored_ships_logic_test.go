package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveStoredShipsLogic checks the stored-ship check on folders built by
// hand. Each folder is a login docked at a station aboard ship 1, the game's
// first list of stored ships (an Asp Explorer here, a Type-6 Transporter
// elsewhere), a swap into the Asp Explorer that stores ship 1, and a second
// list. The second list agrees with the swap in the matching folder; in each
// other folder one thing it is compared on is planted wrong, and must be
// reported; and the first list of each commander is set aside.
func TestLiveStoredShipsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	start := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
		journaltest.Location{At: sec(1), Docked: true}.Line(),
		journaltest.Missions{At: sec(1)}.Line(),
	}
	asp := func() journaltest.ListedShip {
		return journaltest.ListedShip{ShipID: 3, ShipType: "asp", ShipTypeLocalised: "Asp Explorer", Value: 6000000}
	}
	type6 := func() journaltest.ListedShip {
		return journaltest.ListedShip{ShipID: 4, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", Value: 1000000}
	}
	sidewinder := func() journaltest.ListedShip {
		return journaltest.ListedShip{ShipID: journaltest.DefaultShipID, ShipType: journaltest.DefaultShip, Value: 30000}
	}
	none := []journaltest.ListedShip{}
	first := journaltest.StoredShips{At: sec(3), ShipsHere: []journaltest.ListedShip{asp()}, ShipsRemote: []journaltest.ListedShip{type6()}}.Line()
	swap := journaltest.ShipyardSwap{At: sec(4), ShipType: "asp", ShipTypeLocalised: "Asp Explorer", ShipID: 3}.Line()
	// folder returns the lines of a folder: the start, the first list, the
	// swap, and a second list of the ships given.
	folder := func(here, remote []journaltest.ListedShip) []string {
		lines := append(append([]string{}, start...), first, swap)
		return append(lines, journaltest.StoredShips{At: sec(10), ShipsHere: here, ShipsRemote: remote}.Line())
	}
	ships := func(s ...journaltest.ListedShip) []journaltest.ListedShip { return s }
	one := storedShipsCount{Cases: 1, SetAside: 1}
	with := func(c storedShipsCount, change func(c *storedShipsCount)) storedShipsCount {
		change(&c)
		return c
	}

	cases := []struct {
		name  string
		lines []string
		want  storedShipsCount
	}{
		{
			name:  "matching",
			lines: folder(ships(sidewinder()), ships(type6())),
			want:  with(one, func(c *storedShipsCount) { c.Matched = 1 }),
		},
		{
			name:  "ship_held_and_not_listed",
			lines: folder(ships(sidewinder()), none),
			want:  with(one, func(c *storedShipsCount) { c.HeldAndNotListed = 1 }),
		},
		{
			name:  "ship_listed_and_not_held",
			lines: folder(ships(sidewinder()), ships(type6(), journaltest.ListedShip{ShipID: 9, ShipType: "eagle", Value: 40000})),
			want:  with(one, func(c *storedShipsCount) { c.ListedAndNotHeld = 1 }),
		},
		{
			name: "wrong_place",
			lines: folder(ships(sidewinder()), ships(func() journaltest.ListedShip {
				s := type6()
				s.StarSystem, s.ShipMarketID = "Barnard's Star", journaltest.DefaultRemoteMarketID+97
				return s
			}())),
			want: with(one, func(c *storedShipsCount) { c.WrongPlace = 1 }),
		},
		{
			// The ship flown before, listed elsewhere than the swap stored it.
			name: "wrong_place_of_a_ship_here",
			lines: folder(none, ships(type6(), func() journaltest.ListedShip {
				s := sidewinder()
				s.StarSystem = journaltest.DefaultRemoteSystem
				return s
			}())),
			want: with(one, func(c *storedShipsCount) { c.WrongPlace = 1 }),
		},
		{
			// A transfer due at the very second of the next list: the list says
			// it is still in transit, and the ships held, judged at the list's
			// time and not on the clock of the test, agree. One second later it
			// has arrived, at the station the player sent for it from.
			name: "in_transit_is_judged_at_the_time_of_the_list",
			lines: append(append(append([]string{}, start...), first),
				journaltest.ShipyardTransfer{At: sec(20), ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", ShipID: 4, TransferTime: 600}.Line(),
				journaltest.StoredShips{At: sec(620), ShipsHere: ships(asp()), ShipsRemote: ships(func() journaltest.ListedShip {
					s := type6()
					s.InTransit = true
					return s
				}())}.Line(),
				journaltest.StoredShips{At: sec(621), ShipsHere: ships(asp(), type6()), ShipsRemote: none}.Line(),
			),
			want: storedShipsCount{Cases: 2, Matched: 2, SetAside: 1},
		},
		{
			// Each commander's first list: this commander's, then another's.
			name: "first_list_is_set_aside",
			lines: append(append(append([]string{}, start...), first),
				journaltest.Commander{At: sec(20), FID: "F0000002", Name: "Other Pilot"}.Line(),
				journaltest.LoadGame{At: sec(20), FID: "F0000002", Commander: "Other Pilot"}.Line(),
				journaltest.StoredShips{At: sec(21)}.Line(),
			),
			want: storedShipsCount{SetAside: 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := liveStoredShipsFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("liveStoredShipsFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	// A list before any login, or in a file of the Legacy galaxy, is no case
	// and is not set aside.
	t.Run("lines_not_applied_are_no_case", func(t *testing.T) {
		f := journaltest.New(t)
		legacy := append([]string{journaltest.Fileheader{At: at, GameVersion: "3.8.0.407"}.Line()}, start[1:]...)
		f.Journal(journaltest.Name(at, 1), append(legacy, first, journaltest.StoredShips{At: sec(10)}.Line())...)
		f.Journal(journaltest.Name(at.Add(time.Hour), 1), journaltest.Fileheader{At: at.Add(time.Hour)}.Line(), journaltest.StoredShips{At: at.Add(time.Hour)}.Line())
		got, err := liveStoredShipsFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if got != (storedShipsCount{}) {
			t.Errorf("liveStoredShipsFolder = %+v, want nothing counted", got)
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := storedShipsCount{Cases: 18, Matched: 18, SetAside: 1}
		if got, want := c.String(), "live stored ships: cases=18 matched=18 set_aside=1"; got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})
}
