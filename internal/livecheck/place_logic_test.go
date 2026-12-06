package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLivePlaceLogic checks the place comparison on folders built by hand:
// a login in the system the session before ended in matches; one in another
// system is a case that does not match; a session that ended docked at a
// fleet carrier is set aside, not matched; and a commander's first login is
// no case at all.
func TestLivePlaceLogic(t *testing.T) {
	first := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	second := first.Add(24 * time.Hour)
	const otherSystem = "Alpha Centauri"

	// session writes a whole session of the commander fid: the login, its
	// Location line, the lists, the lines that follow and the game closing.
	session := func(at time.Time, fid string, login journaltest.Location, after ...string) []string {
		login.At = at.Add(time.Second)
		lines := []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at, FID: fid}.Line(),
			journaltest.LoadGame{At: at, FID: fid}.Line(),
			login.Line(),
			journaltest.Missions{At: at.Add(2 * time.Second)}.Line(),
		}
		lines = append(lines, after...)
		return append(lines, journaltest.Shutdown{At: at.Add(time.Hour)}.Line())
	}
	docked := journaltest.Location{Docked: true}
	carrier := journaltest.Location{Docked: true, StationName: journaltest.DefaultCarrier, StationType: journaltest.DefaultCarrierType}

	cases := []struct {
		name          string
		older, newest []string
		want          placeCount
	}{
		{
			name:   "same_system",
			older:  session(first, "", docked),
			newest: session(second, "", docked),
			want:   placeCount{Cases: 1, Matched: 1, DockedAgreed: 1, OnFootAgreed: 1},
		},
		{
			// The session ends docked in Sol; the next login is in space in
			// another system.
			name:   "another_system",
			older:  session(first, "", docked),
			newest: session(second, "", journaltest.Location{StarSystem: otherSystem, SystemAddress: 10000000002}),
			want:   placeCount{Cases: 1, Matched: 0, DockedAgreed: 0, OnFootAgreed: 1},
		},
		{
			// The carrier jumped while the player was away.
			name:   "docked_at_a_carrier",
			older:  session(first, "", carrier),
			newest: session(second, "", journaltest.Location{Docked: true, StarSystem: otherSystem, SystemAddress: 10000000002, StationName: journaltest.DefaultCarrier, StationType: journaltest.DefaultCarrierType}),
			want:   placeCount{SetAside: 1},
		},
		{
			// The newest login is another commander's first, in another
			// system: nothing of that commander was held before it.
			name:   "first_login",
			older:  session(first, "", docked),
			newest: session(second, "F0000002", journaltest.Location{StarSystem: otherSystem, SystemAddress: 10000000002}),
			want:   placeCount{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(first, 1), tc.older...)
			f.Journal(journaltest.Name(second, 1), tc.newest...)
			got, err := comparePlace(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("comparePlace = %+v, want %+v", got, tc.want)
			}
		})
	}
}
