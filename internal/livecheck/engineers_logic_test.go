package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveEngineersLogic checks the engineer check on folders built by
// hand. Each folder is a login with its list, two single lines (an
// engineer unlocked, and a rank-up), and a second login with its list. The
// second list agrees with the lines in the matching folder; in two others a
// rank is planted wrong or an engineer held is left out, and each must be
// reported; an engineer or a rank the list gives and the server did not hold
// is not compared; and only a commander's first list is set aside. The
// engineers are the game's own; every stage, rank and percentage is made
// up.
func TestLiveEngineersLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	farseer := func(progress string, rank, percent any) journaltest.EngineerEntry {
		return journaltest.EngineerEntry{Engineer: "Felicity Farseer", EngineerID: 300100, Progress: progress, Rank: rank, RankProgress: percent}
	}
	dweller := func(progress string, rank, percent any) journaltest.EngineerEntry {
		return journaltest.EngineerEntry{Engineer: "The Dweller", EngineerID: 300180, Progress: progress, Rank: rank, RankProgress: percent}
	}
	qwent := func(progress string, rank, percent any) journaltest.EngineerEntry {
		return journaltest.EngineerEntry{Engineer: "Marco Qwent", EngineerID: 300200, Progress: progress, Rank: rank, RankProgress: percent}
	}
	martuuk := journaltest.EngineerEntry{Engineer: "Elvira Martuuk", EngineerID: 300160, Progress: "Unlocked", Rank: 5, RankProgress: 0}

	// login returns the start of a login block of a commander, with its
	// list, written before the LoadGame as the game often writes it.
	login := func(n int, fid string, entries ...journaltest.EngineerEntry) []string {
		return []string{
			journaltest.Commander{At: sec(n), FID: fid}.Line(),
			journaltest.EngineerProgress{At: sec(n), Engineers: entries}.Line(),
			journaltest.LoadGame{At: sec(n), FID: fid}.Line(),
		}
	}
	first := []journaltest.EngineerEntry{farseer("Unlocked", 3, 62), dweller("Known", nil, nil), qwent("Invited", nil, nil)}
	// The lines since the first list: Marco Qwent unlocked at rank 1, and a
	// rank-up with Felicity Farseer.
	lines := []string{
		journaltest.EngineerUpdate{At: sec(10), Engineer: "Marco Qwent", EngineerID: 300200, Progress: "Unlocked", Rank: 1}.Line(),
		journaltest.EngineerUpdate{At: sec(11), Engineer: "Felicity Farseer", EngineerID: 300100, Rank: 4}.Line(),
	}
	folder := func(second ...journaltest.EngineerEntry) []string {
		out := []string{journaltest.Fileheader{At: at}.Line()}
		out = append(out, login(1, "", first...)...)
		out = append(out, lines...)
		return append(out, login(30, "", second...)...)
	}

	cases := []struct {
		name  string
		lines []string
		want  engineersCount
	}{
		{
			name:  "matching",
			lines: folder(farseer("Unlocked", 4, 10), dweller("Known", nil, nil), qwent("Unlocked", 1, 0)),
			want:  engineersCount{Cases: 1, Matched: 1, SetAside: 1, StagesAgreed: 1, RanksCompared: 2},
		},
		{
			name:  "wrong_rank",
			lines: folder(farseer("Unlocked", 3, 10), dweller("Known", nil, nil), qwent("Unlocked", 1, 0)),
			want:  engineersCount{Cases: 1, SetAside: 1, StagesAgreed: 1, RanksCompared: 2, WrongRank: 1},
		},
		{
			name:  "engineer_held_and_not_listed",
			lines: folder(farseer("Unlocked", 4, 10), qwent("Unlocked", 1, 0)),
			want:  engineersCount{Cases: 1, SetAside: 1, RanksCompared: 2, HeldAndNotListed: 1},
		},
		{
			// Elvira Martuuk is new in the list, and The Dweller is listed
			// unlocked with a first rank: neither was held, so neither is
			// compared, but the stage held for The Dweller disagrees.
			name:  "engineer_new_in_the_list_is_not_compared",
			lines: folder(farseer("Unlocked", 4, 10), dweller("Unlocked", 1, 0), qwent("Unlocked", 1, 0), martuuk),
			want:  engineersCount{Cases: 1, Matched: 1, SetAside: 1, RanksCompared: 2},
		},
		{
			// Each commander's first list: this one's, then another's, whose
			// progress was never held; then this one's again, a case.
			name: "first_list_is_set_aside",
			lines: append(append(append([]string{journaltest.Fileheader{At: at}.Line()},
				login(1, "", first...)...), login(10, "F0000002", martuuk)...), login(20, "", first...)...),
			want: engineersCount{Cases: 1, Matched: 1, SetAside: 2, StagesAgreed: 1, RanksCompared: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := checkEngineersFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("checkEngineersFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	// A list before any login, or in a file of the Legacy galaxy, is no
	// case and is not set aside.
	t.Run("lists_not_applied_are_no_case", func(t *testing.T) {
		f := journaltest.New(t)
		legacy := append([]string{journaltest.Fileheader{At: at, GameVersion: "3.8.0.407"}.Line()}, login(1, "", first...)...)
		f.Journal(journaltest.Name(at, 1), append(legacy, login(5, "", first...)...)...)
		later := at.Add(time.Hour)
		f.Journal(journaltest.Name(later, 1), journaltest.Fileheader{At: later}.Line(), journaltest.EngineerProgress{At: later}.Line())
		got, err := checkEngineersFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if got != (engineersCount{}) {
			t.Errorf("checkEngineersFolder = %+v, want nothing counted", got)
		}
	})

	t.Run("line", func(t *testing.T) {
		c := engineersCount{Cases: 31, Matched: 31, SetAside: 1, StagesAgreed: 30, RanksCompared: 200}
		if got, want := c.String(), "live engineers: cases=31 matched=31 set_aside=1 stages_agreed=30"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
