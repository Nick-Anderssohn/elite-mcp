package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveRanksLogic checks the rank check on folders built by hand. Each
// folder is a login with its rank and progress lists, the session, and a
// second login with its lists. The second list agrees with the first in the
// matching folder; in another a rank is planted wrong and must be reported;
// a promotion between the two must be applied for the second to match; and
// only a commander's first list is set aside. Every rank and percentage is
// made up.
func TestLiveRanksLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	first := journaltest.Ladders{Combat: 3, Trade: 5, Explore: 4}

	// login returns the start of a login block of a commander, with its
	// rank and progress lists, written as the game writes them.
	login := func(n int, fid string, ranks journaltest.Ladders) []string {
		return []string{
			journaltest.Commander{At: sec(n), FID: fid}.Line(),
			journaltest.LoadGame{At: sec(n), FID: fid}.Line(),
			journaltest.Rank{At: sec(n), Ranks: ranks}.Line(),
			journaltest.Progress{At: sec(n), Percent: journaltest.Ladders{Combat: 41}}.Line(),
			journaltest.Missions{At: sec(n + 1)}.Line(),
		}
	}
	folder := func(between []string, second journaltest.Ladders) []string {
		out := []string{journaltest.Fileheader{At: at}.Line()}
		out = append(out, login(1, "", first)...)
		out = append(out, between...)
		return append(out, login(30, "", second)...)
	}

	cases := []struct {
		name  string
		lines []string
		want  ranksCount
	}{
		{
			name:  "matching",
			lines: folder(nil, first),
			want:  ranksCount{Cases: 1, Matched: 1, SetAside: 1},
		},
		{
			// The second list gives trade 6 with no promotion between: one
			// ladder disagrees.
			name:  "wrong_rank",
			lines: folder(nil, journaltest.Ladders{Combat: 3, Trade: 6, Explore: 4}),
			want:  ranksCount{Cases: 1, SetAside: 1, WrongRank: 1},
		},
		{
			// A promotion to trade 6 between the two lists: the server holds
			// it, so the second list, which gives it, agrees.
			name:  "promotion_is_applied",
			lines: folder([]string{journaltest.Promotion{At: sec(10), Ladder: "Trade", Rank: 6}.Line()}, journaltest.Ladders{Combat: 3, Trade: 6, Explore: 4}),
			want:  ranksCount{Cases: 1, Matched: 1, SetAside: 1},
		},
		{
			// Each commander's first list: this one's, then another's, whose
			// ranks were never held; then this one's again, a case.
			name: "first_list_is_set_aside",
			lines: append(append(append([]string{journaltest.Fileheader{At: at}.Line()},
				login(1, "", first)...), login(10, "F0000002", journaltest.Ladders{Combat: 8})...), login(20, "", first)...),
			want: ranksCount{Cases: 1, Matched: 1, SetAside: 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := checkRanksFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("checkRanksFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	// A list before any login, or in a file of the Legacy galaxy, is no case
	// and is not set aside.
	t.Run("lists_not_applied_are_no_case", func(t *testing.T) {
		f := journaltest.New(t)
		legacy := append([]string{journaltest.Fileheader{At: at, GameVersion: "3.8.0.407"}.Line()}, login(1, "", first)...)
		f.Journal(journaltest.Name(at, 1), append(legacy, login(5, "", first)...)...)
		later := at.Add(time.Hour)
		f.Journal(journaltest.Name(later, 1), journaltest.Fileheader{At: later}.Line(), journaltest.Rank{At: later}.Line())
		got, err := checkRanksFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if got != (ranksCount{}) {
			t.Errorf("checkRanksFolder = %+v, want nothing counted", got)
		}
	})

	t.Run("line", func(t *testing.T) {
		c := ranksCount{Cases: 31, Matched: 31, SetAside: 1}
		if got, want := c.String(), "live ranks: cases=31 matched=31 set_aside=1"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
