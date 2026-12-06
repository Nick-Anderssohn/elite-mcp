package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// A made-up suit code, which the vessel rule calls a suit.
const (
	suitCode      = "TacticalSuit_Class1"
	suitLocalised = "Made Up Suit"
)

// loginLines returns the start of a journal file and of a login block whose
// vessel is vessel, as the game writes them, up to its Location line.
func loginLines(at time.Time, vessel, localised string) []string {
	return []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at, Ship: vessel, ShipLocalised: localised}.Line(),
		journaltest.Location{At: at, Docked: true}.Line(),
	}
}

// TestLiveVesselsLogic checks the vessel comparison on folders built by
// hand: a ship login with a loadout matches; each mismatch it looks for is
// found when planted; a loadout after boarding does not count; and a block
// whose lists never arrive is set aside, not counted as a match.
func TestLiveVesselsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ship := func(lines ...string) []string {
		return append(loginLines(at, journaltest.DefaultShip, journaltest.DefaultShipLocalised), lines...)
	}
	suit := func(lines ...string) []string {
		return append(loginLines(at, suitCode, suitLocalised), lines...)
	}
	missions := journaltest.Missions{At: at.Add(time.Second)}.Line()
	loadout := journaltest.Loadout{At: at.Add(2 * time.Second)}.Line()

	cases := []struct {
		name  string
		files [][]string
		want  vesselCount
	}{
		{
			name:  "ship_login_with_a_loadout",
			files: [][]string{ship(missions, loadout)},
			want:  vesselCount{Logins: 1, Ships: 1},
		},
		{
			name:  "ship_login_without_a_loadout",
			files: [][]string{ship(missions)},
			want:  vesselCount{Logins: 1, Ships: 1, ShipWithoutLoadout: 1},
		},
		{
			name:  "on_foot_login_without_a_loadout",
			files: [][]string{suit(missions)},
			want:  vesselCount{Logins: 1, NotShips: 1},
		},
		{
			name:  "on_foot_login_with_a_loadout",
			files: [][]string{suit(missions, loadout)},
			want:  vesselCount{Logins: 1, NotShips: 1, OtherWithLoadout: 1},
		},
		{
			// Boarding the ship ends the block for both kinds: an on-foot
			// login is then not a mismatch, and a ship login whose player
			// left the ship before any loadout is one.
			name: "loadout_after_boarding_does_not_count",
			files: [][]string{
				suit(missions, journaltest.Embark{At: at.Add(time.Second)}.Line(), loadout),
				ship(missions, journaltest.Disembark{At: at.Add(time.Second)}.Line(), loadout),
			},
			want: vesselCount{Logins: 2, Ships: 1, NotShips: 1, ShipWithoutLoadout: 1},
		},
		{
			// One block ends at the end of its file, one at the next login,
			// each before its lists arrived; the login after them is decided.
			name: "lists_never_arrive",
			files: [][]string{
				ship(),
				// The second login of the file, without its file header.
				append(suit(), ship(missions, loadout)[1:]...),
			},
			want: vesselCount{Logins: 3, Ships: 1, SetAside: 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			for i, lines := range tc.files {
				f.Journal(journaltest.Name(at.Add(time.Duration(i)*time.Hour), 1), lines...)
			}
			got, err := compareVessels(f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("compareVessels = %+v, want %+v", got, tc.want)
			}
		})
	}
}
