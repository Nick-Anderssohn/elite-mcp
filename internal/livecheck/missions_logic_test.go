package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveMissionsLogic checks the mission check on folders built by hand.
// Each folder is a login with its mission list, the session, and a second
// login with its list. The second list names what was held in the matching
// folder; in another it names a mission that ended, which must be reported;
// a mission held and not named is reported and is no mismatch; a listed
// mission whose acceptance is in no file is set aside by itself; and only a
// commander's first list is set aside. Every mission and id is made up.
func TestLiveMissionsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	const (
		idA, idB, idC, idZ = 920000001, 920000002, 920000003, 920000026
	)
	listed := func(ids ...uint64) []journaltest.ListedMission {
		out := make([]journaltest.ListedMission, len(ids))
		for i, id := range ids {
			out[i] = journaltest.ListedMission{MissionID: id, Expires: 86400}
		}
		return out
	}
	accept := func(n int, id uint64) string { return journaltest.MissionAccepted{At: sec(n), MissionID: id}.Line() }

	// login returns a login block of a commander, ending in its mission
	// list, written as the game writes it.
	login := func(n int, fid string, list journaltest.Missions) []string {
		list.At = sec(n + 1)
		return []string{
			journaltest.Commander{At: sec(n), FID: fid}.Line(),
			journaltest.LoadGame{At: sec(n), FID: fid}.Line(),
			journaltest.Location{At: sec(n), Docked: true}.Line(),
			list.Line(),
		}
	}
	// folder is a first login with an empty list, the lines between, and a
	// second login with the list second.
	folder := func(between []string, second journaltest.Missions) []string {
		out := []string{journaltest.Fileheader{At: at}.Line()}
		out = append(out, login(1, "", journaltest.Missions{})...)
		out = append(out, between...)
		return append(out, login(60, "", second)...)
	}

	cases := []struct {
		name  string
		lines []string
		want  missionsCount
	}{
		{
			// A taken and open, B taken and done: the list names A as
			// active and B as complete, and both were held. C failed, and
			// the list names it as failed, which is not compared.
			name: "matching",
			lines: folder(
				[]string{accept(10, idA), accept(11, idB), accept(12, idC), journaltest.MissionFailed{At: sec(20), MissionID: idC}.Line()},
				journaltest.Missions{Active: listed(idA), Complete: listed(idB), Failed: listed(idC)},
			),
			want: missionsCount{Cases: 1, Matched: 1, SetAside: 1},
		},
		{
			// A was abandoned, yet the list names it as active: a mismatch.
			name: "listed_and_not_held",
			lines: folder(
				[]string{accept(10, idA), journaltest.MissionAbandoned{At: sec(20), MissionID: idA}.Line()},
				journaltest.Missions{Active: listed(idA)},
			),
			want: missionsCount{Cases: 1, SetAside: 1, ListedNotHeld: 1},
		},
		{
			// A was held and the list does not name it: it failed while the
			// player was away. Reported, and the case still matches.
			name:  "held_and_not_listed_is_reported_not_failed",
			lines: folder([]string{accept(10, idA)}, journaltest.Missions{}),
			want:  missionsCount{Cases: 1, Matched: 1, SetAside: 1, HeldNotListed: 1},
		},
		{
			// Z's acceptance is in no file: Z alone is set aside, and A, the
			// rest of the list, is still compared.
			name:  "acceptance_in_no_file_is_set_aside",
			lines: folder([]string{accept(10, idA)}, journaltest.Missions{Active: listed(idA, idZ)}),
			want:  missionsCount{Cases: 1, Matched: 1, SetAside: 1, MissionsSetAside: 1},
		},
		{
			// Each commander's first list: this one's, then another's, whose
			// missions were never held; then this one's again, a case.
			name: "first_list_is_set_aside",
			lines: append(append(append(append([]string{journaltest.Fileheader{At: at}.Line()},
				login(1, "", journaltest.Missions{})...), accept(5, idA)),
				login(10, "F0000002", journaltest.Missions{Active: listed(idB)})...),
				login(20, "", journaltest.Missions{Active: listed(idA)})...),
			want: missionsCount{Cases: 1, Matched: 1, SetAside: 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := checkMissionsFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("checkMissionsFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	// A mission list before any login, or in a file of the Legacy galaxy,
	// is no case and is not set aside.
	t.Run("lists_not_applied_are_no_case", func(t *testing.T) {
		f := journaltest.New(t)
		legacy := append([]string{journaltest.Fileheader{At: at, GameVersion: "3.8.0.407"}.Line()}, login(1, "", journaltest.Missions{})...)
		f.Journal(journaltest.Name(at, 1), append(legacy, login(5, "", journaltest.Missions{})...)...)
		later := at.Add(time.Hour)
		f.Journal(journaltest.Name(later, 1), journaltest.Fileheader{At: later}.Line(), journaltest.Missions{At: later}.Line())
		got, err := checkMissionsFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if got != (missionsCount{}) {
			t.Errorf("checkMissionsFolder = %+v, want nothing counted", got)
		}
	})

	t.Run("line", func(t *testing.T) {
		c := missionsCount{Cases: 32, Matched: 32, SetAside: 1}
		if got, want := c.String(), "live missions: cases=32 matched=32 set_aside=1 missions_set_aside=0 held_not_listed=0"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
