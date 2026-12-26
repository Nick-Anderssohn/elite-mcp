package livecheck

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveFactionReputationLogic checks the check of the reputation with
// minor factions on folders built by hand and on what a reader or a record
// with a fault would give. The matching folder holds five files: a Legacy
// file; two files of the commander who is the current one at the end, whose
// names are in the other order than their first lines, so that a walk in the
// order of the names ends with other figures; one of another commander; and
// the newest, with a faction listed with no figure, one with a blank name, and
// one given a figure by two lines. The three kinds of place line are among
// them. Every faction and figure is made up but Mother Gaia, a faction of the
// game's own story.
func TestLiveFactionReputationLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	hours := func(n int) time.Time { return at.Add(time.Duration(n) * time.Hour) }

	// of returns the politics of a system with these factions.
	of := func(factions ...journaltest.Faction) journaltest.Politics {
		return journaltest.Politics{Factions: factions}
	}
	faction := func(name string, figure float64) journaltest.Faction {
		return journaltest.Faction{Name: name, Influence: 0.5, MyReputation: figure}
	}
	unfigured := journaltest.Faction{Name: "Mother Gaia", Omit: []string{"MyReputation"}}

	type file struct {
		name  time.Time // of the file's name; its first line is at the time given
		at    time.Time
		game  string
		login journaltest.Commander
		lines []string
	}
	files := func() []file {
		return []file{
			{name: hours(-48), at: hours(-48), game: "3.8.0.1", lines: []string{
				journaltest.Location{At: hours(-48), Politics: of(faction("Made Up Legacy", 90))}.Line(),
			}},
			{name: hours(0).Add(40 * time.Minute), at: hours(0), lines: []string{
				journaltest.Location{At: hours(0), Politics: of(faction("Mother Gaia", 10), faction("Made Up Union", 5), faction("Made Up League", 0))}.Line(),
			}},
			{name: hours(0), at: hours(1), lines: []string{
				journaltest.FSDJump{At: hours(1), Politics: of(faction("Mother Gaia", 12.5), faction("Made Up Union", 0), faction("Made Up League", -3))}.Line(),
			}},
			{name: hours(5), at: hours(5), login: journaltest.Commander{FID: "F0000002", Name: "Another Pilot"}, lines: []string{
				journaltest.Location{At: hours(5), Politics: of(faction("Made Up Union", 70), faction("Made Up Guild", 8))}.Line(),
			}},
			{name: hours(9), at: hours(9), lines: []string{
				journaltest.Location{At: hours(9), Politics: of(faction("Made Up Bloc", 1), faction("  ", 4))}.Line(),
				journaltest.FSDJump{At: hours(10)}.Line(),
				journaltest.CarrierJump{At: hours(11), Docked: true, Politics: of(
					unfigured, faction("Made Up Union", 0), faction("Made Up Bloc", 2), faction("Made Up Few", 33))}.Line(),
			}},
		}
	}
	matching := factionReputationCount{
		// Of the five files: 1, 3, 3, 2 and 5 entries with a figure.
		Entries: 14, RawEntries: 14,
		// Mother Gaia, League, Bloc and Few, and the Union at 0.
		Factions: 5, RawFactions: 5, NotZero: 4, RawNotZero: 4,
		// The Union at 0, Bloc and Few; Mother Gaia is listed with no figure.
		Current: 3, CurrentAgreeing: 3,
	}

	// write writes the files into a folder; a file's own place lines come
	// after its header and its login.
	write := func(t *testing.T, fs []file) string {
		t.Helper()
		f := journaltest.New(t)
		for _, one := range fs {
			login := one.login
			login.At = one.at
			f.Journal(journaltest.Name(one.name, 1), append([]string{
				journaltest.Fileheader{At: one.at, GameVersion: one.game}.Line(),
				login.Line(),
			}, one.lines...)...)
		}
		return f.Dir()
	}
	check := func(t *testing.T, dir string) factionReputationCount {
		t.Helper()
		got, err := checkFactionReputationFolder(t.Context(), dir)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	// failsOn checks that a count fails on exactly the figures named.
	failsOn := func(t *testing.T, c factionReputationCount, figures ...string) {
		t.Helper()
		f := c.failures()
		if len(f) != len(figures) {
			t.Fatalf("failures = %q, want one for each of %q", f, figures)
		}
		for i, figure := range figures {
			if !strings.HasPrefix(f[i], figure+":") {
				t.Errorf("failure %d = %q, want one of %s", i, f[i], figure)
			}
		}
	}

	t.Run("matching", func(t *testing.T) {
		got := check(t, write(t, files()))
		if got != matching {
			t.Errorf("checkFactionReputationFolder = %+v, want %+v", got, matching)
		}
		failsOn(t, got)
	})

	t.Run("a_place_line_before_any_login_is_in_no_record", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1),
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Location{At: at, Politics: of(faction("Mother Gaia", 10))}.Line(),
			journaltest.Commander{At: at}.Line())
		got := check(t, f.Dir())
		if want := (factionReputationCount{Entries: 1, RawEntries: 1}); got != want {
			t.Errorf("checkFactionReputationFolder = %+v, want %+v", got, want)
		}
		failsOn(t, got)
	})

	t.Run("a_line_not_decoded_fails", func(t *testing.T) {
		// A jump with no StarSystem, which the reader drops, with a faction
		// met nowhere else.
		fs := files()
		last := &fs[len(fs)-1]
		last.lines = append(last.lines, journaltest.FSDJump{At: hours(12), Omit: []string{"StarSystem"},
			Politics: of(faction("Made Up Order", 6))}.Line())
		got := check(t, write(t, fs))
		want := matching
		want.RawEntries++
		want.RawFactions++
		want.RawNotZero++
		if got != want {
			t.Errorf("checkFactionReputationFolder = %+v, want %+v", got, want)
		}
		failsOn(t, got, "entries", "factions", "not_zero")
	})

	t.Run("factions_the_reader_cannot_read_fail", func(t *testing.T) {
		// One entry with no Name makes the factions of the line unreadable,
		// so the reader gives neither figure of it.
		fs := files()
		last := &fs[len(fs)-1]
		last.lines = append(last.lines, journaltest.FSDJump{At: hours(12), Politics: of(
			faction("Made Up Union", 4), journaltest.Faction{MyReputation: 1, Omit: []string{"Name"}})}.Line())
		got := check(t, write(t, fs))
		want := matching
		want.RawEntries += 2
		want.RawNotZero++ // the Union is no longer at 0
		want.Current, want.CurrentAgreeing = 0, 0
		if got != want {
			t.Errorf("checkFactionReputationFolder = %+v, want %+v", got, want)
		}
		failsOn(t, got, "entries", "not_zero")
	})

	// What a fault would give of the matching folder: its batches, changed by
	// hand, judged against the walk of its raw lines.
	for _, tc := range []struct {
		name   string
		change func(batches []commander.Batch) []commander.Batch
		want   []string
	}{
		{"nothing_read_fails", func([]commander.Batch) []commander.Batch {
			return nil
		}, []string{"entries", "factions", "not_zero"}},
		{"a_figure_left_out_fails", func(bs []commander.Batch) []commander.Batch {
			// The one figure that takes the League from 0.
			for _, e := range bs[2].Events {
				if jump, ok := e.(commander.Jumped); ok {
					jump.Politics.Factions[2].Reputation = commander.Opt[float64]{}
				}
			}
			return bs
		}, []string{"entries", "not_zero"}},
		{"files_applied_in_another_order_fail", func(bs []commander.Batch) []commander.Batch {
			// The order of the names: the League ends at 0, and the Union,
			// which the newest file writes again, does not change.
			bs[1], bs[2] = bs[2], bs[1]
			return bs
		}, []string{"not_zero"}},
		{"another_commanders_record_fails", func(bs []commander.Batch) []commander.Batch {
			// The newest file's login is not applied, so the record is the
			// other commander's.
			newest := &bs[len(bs)-1]
			newest.Events = slices.DeleteFunc(newest.Events, func(e commander.Event) bool {
				_, login := e.(commander.Login)
				return login
			})
			return bs
		}, []string{"factions", "not_zero"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := write(t, files())
			batches, err := readFolder(t.Context(), dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(batches) != len(files()) {
				t.Fatalf("%d batches, want one for each of %d files", len(batches), len(files()))
			}
			raw, _, err := rawJournals(dir)
			if err != nil {
				t.Fatal(err)
			}
			walked := walkRawReputation(inReadersOrder(raw, batches))
			failsOn(t, judgeFactionReputation(tc.change(batches), walked), tc.want...)
		})
	}

	t.Run("each_pair_that_differs_fails", func(t *testing.T) {
		// Each figure one above and one below its pair, the rest matching:
		// exactly one failure, which names the figure.
		for figure, of := range map[string]func(*factionReputationCount) *int{
			"entries":  func(c *factionReputationCount) *int { return &c.Entries },
			"factions": func(c *factionReputationCount) *int { return &c.Factions },
			"not_zero": func(c *factionReputationCount) *int { return &c.NotZero },
			"current":  func(c *factionReputationCount) *int { return &c.CurrentAgreeing },
		} {
			for _, step := range []int{-1, 1} {
				c := matching
				*of(&c) += step
				failsOn(t, c, figure)
			}
		}
	})

	t.Run("a_file_the_reader_gave_none_of_is_walked", func(t *testing.T) {
		raw, _, err := rawJournals(write(t, files()))
		if err != nil {
			t.Fatal(err)
		}
		if got := walkRawReputation(inReadersOrder(raw, nil)).entries; got != matching.RawEntries {
			t.Errorf("the walk found %d entries with a figure, want %d", got, matching.RawEntries)
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := factionReputationCount{
			Entries: 1, RawEntries: 2, Factions: 3, RawFactions: 4, NotZero: 5, RawNotZero: 6, Current: 7, CurrentAgreeing: 8,
		}
		want := "live faction reputation: entries=1 raw_entries=2 factions=3 raw_factions=4 not_zero=5 raw_not_zero=6 current=7 current_agreeing=8"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
