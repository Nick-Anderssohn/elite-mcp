package livecheck

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveSideFilesLogic runs the side-file check over folders built by
// hand, with readers that never wait on the clock: five whole files pass; a
// whole file the reader refuses fails, for each of the five; a file never
// ready fails after the last reading; absent files pass; a file ready by a
// later reading passes; and the line holds the check's own words and a count
// only.
func TestLiveSideFilesLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	// The five files, whole, and each whole with no timestamp, which the
	// reader requires.
	files := []struct {
		name    string // the name in the line
		file    string // the file's name in the folder
		whole   string
		refused string
	}{
		{"status", journaltest.StatusFile, journaltest.Status{At: at}.Line(), journaltest.Status{Omit: []string{"timestamp"}}.Line()},
		{"modules_info", journaltest.ModulesInfoFile, journaltest.ModulesInfo{At: at}.Content(), journaltest.ModulesInfo{Omit: []string{"timestamp"}}.Content()},
		{"nav_route", journaltest.NavRouteFile, journaltest.NavRoute{At: at}.Content(), journaltest.NavRoute{Omit: []string{"timestamp"}}.Content()},
		{"cargo", journaltest.CargoFile, journaltest.Cargo{At: at}.Content(), journaltest.Cargo{Omit: []string{"timestamp"}}.Content()},
		{"market", journaltest.MarketFile, journaltest.Market{At: at}.Content(), journaltest.Market{Omit: []string{"timestamp"}}.Content()},
	}
	whole := func(t *testing.T) *journaltest.Folder {
		f := journaltest.New(t)
		for _, s := range files {
			f.WriteSide(s.file, s.whole)
		}
		return f
	}
	check := func(t *testing.T, opts journal.Options, want sideFilesCount, failsOn string) {
		t.Helper()
		c, err := liveSideFilesFolder(t.Context(), opts)
		if err != nil {
			t.Fatal(err)
		}
		if c != want {
			t.Errorf("count = %+v, want %+v", c, want)
		}
		f := c.failures()
		switch {
		case failsOn == "" && len(f) != 0:
			t.Errorf("failures = %q, want none", f)
		case failsOn != "" && (len(f) != 1 || !strings.Contains(f[0], failsOn)):
			t.Errorf("failures = %q, want one that says %q", f, failsOn)
		}
	}
	present := sideFilesCount{
		Status: commander.SidePresent, ModulesInfo: commander.SidePresent, NavRoute: commander.SidePresent, Cargo: commander.SidePresent,
		Market: commander.SidePresent, Tries: 1,
	}

	t.Run("all_whole_passes", func(t *testing.T) {
		check(t, noWaitOptions(whole(t).Dir()), present, "")
	})

	t.Run("an_unusable_file_fails", func(t *testing.T) {
		for i, s := range files {
			t.Run(s.name, func(t *testing.T) {
				f := whole(t)
				f.WriteSide(s.file, s.refused)
				want := present
				*want.field(i) = commander.SideUnusable
				check(t, noWaitOptions(f.Dir()), want, s.name+": the file is complete and the reader cannot use it")
			})
		}
	})

	t.Run("a_file_never_ready_fails", func(t *testing.T) {
		for i, s := range files {
			t.Run(s.name, func(t *testing.T) {
				f := whole(t)
				f.HalfSide(s.file, s.whole)
				want := present
				*want.field(i) = commander.SideNotReady
				want.Tries = sideFilesTries
				check(t, noWaitOptions(f.Dir()), want, s.name+": the file was still not ready on the last of 3 readings")
			})
		}
	})

	t.Run("absent_files_pass", func(t *testing.T) {
		f := journaltest.New(t)
		check(t, noWaitOptions(f.Dir()), sideFilesCount{Tries: 1}, "")
	})

	t.Run("ready_by_a_later_reading_passes", func(t *testing.T) {
		// Status.json is half written through the first reading, whose ten
		// tries wait nine times, and the game writes it whole at the first
		// wait of the second reading.
		f := whole(t)
		f.HalfSide(journaltest.StatusFile, files[0].whole)
		waited := 0
		opts := journal.Options{Dir: f.Dir(), Wait: func(ctx context.Context, _ time.Duration) error {
			waited++
			if waited == 10 {
				f.WriteSide(journaltest.StatusFile, files[0].whole)
			}
			return ctx.Err()
		}}
		want := present
		want.Tries = 2
		check(t, opts, want, "")
	})

	t.Run("count_line", func(t *testing.T) {
		c := sideFilesCount{
			Status: commander.SidePresent, ModulesInfo: commander.SideUnusable, NavRoute: commander.SideAbsent, Cargo: commander.SideNotReady,
			Market: commander.SideUnusable, Tries: 3,
		}
		const want = "live side files: status=present modules_info=unusable nav_route=absent cargo=not_ready market=unusable tries=3"
		if c.String() != want {
			t.Errorf("line = %q, want %q", c.String(), want)
		}
		if got := len(c.failures()); got != 3 {
			t.Errorf("failures = %q, want three: two unusable files and one not ready", c.failures())
		}
		// Each word of the line follows its own file's state.
		for _, s := range []commander.SideState{commander.SideAbsent, commander.SidePresent, commander.SideNotReady, commander.SideUnusable} {
			if line := (sideFilesCount{Market: s, Tries: 1}).String(); !strings.Contains(line, " market="+sideWord(s)+" tries=1") {
				t.Errorf("a market file %v gives the line %q", s, line)
			}
		}
	})
}

// field returns the state of the i-th file, in the line's order, for a test
// to set.
func (c *sideFilesCount) field(i int) *commander.SideState {
	return [...]*commander.SideState{&c.Status, &c.ModulesInfo, &c.NavRoute, &c.Cargo, &c.Market}[i]
}
