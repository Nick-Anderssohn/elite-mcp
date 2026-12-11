package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLivePoliticsLogic checks the check of the politics decoding on folders
// built by hand and on made-up counts. The matching folder holds place lines
// of the three kinds, with each part given on some and absent from others; a
// part the reader cannot read must fail; a place line that holds a part and
// that the reader does not decode, and any given figure below its raw one,
// must fail. Every Power, faction and value is made up.
func TestLivePoliticsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	powerplay := &journaltest.SystemPowerplay{
		State:            "Fortified",
		ControllingPower: journaltest.DefaultPower,
		Powers:           []string{journaltest.DefaultPower, journaltest.OtherPower},
	}
	factions := []journaltest.Faction{
		{Name: "Made Up Faction", Influence: 0.6, MyReputation: 10},
		{Name: "Another Made Up Faction", Influence: 0.4},
	}
	conflicts := []journaltest.Conflict{{
		Faction1: journaltest.ConflictSide{Name: "Made Up Faction"},
		Faction2: journaltest.ConflictSide{Name: "Another Made Up Faction"},
	}}
	every := journaltest.Politics{Powerplay: powerplay, Factions: factions, Conflicts: conflicts}

	// places returns the folder's lines: a login, then place lines of the
	// three kinds, with every part, with the factions alone and with none,
	// and the extra lines given.
	places := func(extra ...string) []string {
		out := []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
			journaltest.Location{At: sec(1), Politics: every}.Line(),
			journaltest.Missions{At: sec(2)}.Line(),
			journaltest.FSDJump{At: sec(10), Politics: journaltest.Politics{Factions: factions}}.Line(),
			journaltest.FSDJump{At: sec(20)}.Line(),
			journaltest.CarrierJump{At: sec(30), Docked: true, Politics: every}.Line(),
		}
		return append(out, extra...)
	}
	matching := politicsCount{
		Lines: 4, Powerplay: 2, Factions: 3, Conflicts: 2,
		RawPowerplay: 2, RawFactions: 3, RawConflicts: 2,
	}

	cases := []struct {
		name  string
		lines []string
		want  politicsCount
	}{
		{
			name:  "matching",
			lines: places(),
			want:  matching,
		},
		{
			// A faction with no name: the factions of the line cannot be
			// read, though the line holds the key.
			name: "unreadable_part_fails",
			lines: places(journaltest.FSDJump{At: sec(40), Politics: journaltest.Politics{
				Factions: []journaltest.Faction{{Name: "Made Up Faction", Omit: []string{"Name"}}},
			}}.Line()),
			want: politicsCount{
				Lines: 5, Powerplay: 2, Factions: 3, Conflicts: 2,
				RawPowerplay: 2, RawFactions: 4, RawConflicts: 2, Unreadable: 1,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := checkPoliticsFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("checkPoliticsFolder = %+v, want %+v", got, tc.want)
			}
			if fails, want := len(got.failures()) > 0, tc.name != "matching"; fails != want {
				t.Errorf("failures = %q, want a failure: %t", got.failures(), want)
			}
		})
	}

	t.Run("a_missed_part_fails", func(t *testing.T) {
		// A place line that holds every part and that the reader drops, for
		// it has no StarSystem: its raw keys are counted, and no part of it
		// is given.
		t.Run("a_line_not_decoded", func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), places(
				journaltest.FSDJump{At: sec(40), Politics: every, Omit: []string{"StarSystem"}}.Line())...)
			got, err := checkPoliticsFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			want := matching
			want.RawPowerplay, want.RawFactions, want.RawConflicts = 3, 4, 3
			if got != want {
				t.Errorf("checkPoliticsFolder = %+v, want %+v", got, want)
			}
			if len(got.failures()) != 3 {
				t.Errorf("failures = %q, want one for each part", got.failures())
			}
		})
		// Each given figure below its raw one, as a decoder that reads
		// nothing of a part gives, fails; and none passes.
		for _, tc := range []struct {
			name  string
			count politicsCount
		}{
			{"powerplay", politicsCount{Lines: 2, Factions: 1, Conflicts: 1, RawPowerplay: 1, RawFactions: 1, RawConflicts: 1}},
			{"factions", politicsCount{Lines: 2, Powerplay: 1, Conflicts: 1, RawPowerplay: 1, RawFactions: 1, RawConflicts: 1}},
			{"conflicts", politicsCount{Lines: 2, Powerplay: 1, Factions: 1, RawPowerplay: 1, RawFactions: 1, RawConflicts: 1}},
			{"nothing_read", politicsCount{Lines: 2, RawPowerplay: 1, RawFactions: 1, RawConflicts: 1}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if len(tc.count.failures()) == 0 {
					t.Errorf("failures of %+v = none, want a failure", tc.count)
				}
			})
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := politicsCount{Lines: 8, Powerplay: 7, Factions: 6, Conflicts: 5, RawPowerplay: 4, RawFactions: 3, RawConflicts: 2, Unreadable: 1}
		want := "live politics: lines=8 powerplay=7 factions=6 conflicts=5 raw_powerplay=4 raw_factions=3 raw_conflicts=2 unreadable=1"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
