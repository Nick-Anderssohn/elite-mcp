package journal

import (
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// The Tracker on top of the reader, over journal folders written by hand.
// Its rules are tested in commander, on events; these tests show that they
// hold on real files.

// loginBlock returns the lines of a whole login of the default commander,
// all stamped at, in a system, docked at the default station.
func loginBlock(at time.Time, system string) []string {
	return []string{
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
		journaltest.Location{At: at, StarSystem: system, Docked: true}.Line(),
		journaltest.Missions{At: at}.Line(),
		journaltest.Loadout{At: at}.Line(),
	}
}

// trackerOn returns a Tracker over a test's folder, on a clock stopped at
// now.
func trackerOn(f *journaltest.Folder, now time.Time) *commander.Tracker {
	return commander.NewTracker(open(f), func() time.Time { return now })
}

// statusOf asks a Tracker for Status and fails the test on an error.
func statusOf(t *testing.T, tr *commander.Tracker) commander.StatusView {
	t.Helper()
	v, err := tr.Status(t.Context())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	return v
}

func TestTrackerOnAFolder(t *testing.T) {
	day1 := clock(2026, 12, 1, 12, 0)
	day2 := clock(2026, 12, 2, 12, 0)
	now := clock(2026, 12, 2, 13, 0)

	t.Run("empty_newest_file", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(day1, 1), append([]string{header(day1)}, loginBlock(day1, "Sol")...)...)
		f.Start(journaltest.Name(day2, 1)) // the game has started it and written nothing yet
		v := statusOf(t, trackerOn(f, now))
		if v.Game != commander.GameIsStarting {
			t.Errorf("game %v, want starting", v.Game)
		}
		if v.Commander != journaltest.DefaultCommander || v.Place.System != "Sol" || !v.Place.Docked ||
			v.Ship.Known != commander.KnownYes {
			t.Errorf("commander %q in %q docked %v, ship %v; want the state of the file before",
				v.Commander, v.Place.System, v.Place.Docked, v.Ship.Known)
		}
		if v.Counts.FilesWalked != 2 {
			t.Errorf("%d files walked, want 2", v.Counts.FilesWalked)
		}
	})

	t.Run("second_part_keeps_commander_and_place", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(day1, 1), append([]string{header(day1)}, loginBlock(day1, "Sol")...)...)
		later := day1.Add(3 * time.Hour)
		f.Journal(journaltest.Name(later, 2),
			journaltest.Fileheader{At: later, Part: 2}.Line(),
			journaltest.Undocked{At: later}.Line(),
		)
		v := statusOf(t, trackerOn(f, now))
		if v.Commander != journaltest.DefaultCommander || v.Place.System != "Sol" || v.Place.Docked {
			t.Errorf("commander %q in %q docked %v; want the first part's commander in Sol, undocked",
				v.Commander, v.Place.System, v.Place.Docked)
		}
		if v.Game != commander.GameIsOpen || v.Counts.FilesWalked != 2 {
			t.Errorf("game %v after %d files, want open after 2", v.Game, v.Counts.FilesWalked)
		}
	})

	t.Run("restart_between_two_calls", func(t *testing.T) {
		f := journaltest.New(t)
		first := f.Start(journaltest.Name(day1, 1))
		first.Lines(append([]string{header(day1)}, loginBlock(day1, "Sol")...)...)
		tr := trackerOn(f, now)
		v := statusOf(t, tr)
		if v.Place.System != "Sol" || v.Game != commander.GameIsOpen {
			t.Fatalf("first call: in %q, game %v; want Sol, open", v.Place.System, v.Game)
		}

		closed := day1.Add(time.Hour)
		first.Line(journaltest.Shutdown{At: closed}.Line())
		first.Close()
		second := f.Start(journaltest.Name(day2, 1))
		second.Lines(append([]string{header(day2)}, loginBlock(day2, "Achenar")...)...)

		v = statusOf(t, tr)
		if v.Place.System != "Achenar" || v.Game != commander.GameIsOpen || !v.AsOf.Equal(day2) {
			t.Errorf("second call: in %q, game %v, as of %v; want Achenar, open, %v", v.Place.System, v.Game, v.AsOf, day2)
		}
		if want := (commander.ReadCounts{Lines: 1 + 6, FilesWalked: 2}); v.Counts != want {
			t.Errorf("second call read %+v, want %+v: the rest of the old file, then the new one", v.Counts, want)
		}
	})

	t.Run("bad_line_becomes_a_warning", func(t *testing.T) {
		f := journaltest.New(t)
		lines := append([]string{header(day1)}, loginBlock(day1, "Sol")...)
		lines = slices.Insert(lines, 2, journaltest.NotJSON)
		f.Journal(journaltest.Name(day1, 1), lines...)
		v := statusOf(t, trackerOn(f, now))
		if !slices.Contains(v.Warnings, commander.Warning{Kind: commander.WarnLinesDropped, Count: 1}) {
			t.Errorf("warnings %+v, want one line dropped", v.Warnings)
		}
		if v.Counts.Dropped != 1 || v.Counts.Lines != len(lines) {
			t.Errorf("counts %+v, want 1 of %d lines dropped", v.Counts, len(lines))
		}
		if v.Place.System != "Sol" {
			t.Errorf("in %q, want the good lines read", v.Place.System)
		}
	})

	t.Run("cargo_from_the_file_and_the_lines", func(t *testing.T) {
		// A login aboard the ship whose cargo line lists the hold, then a
		// cargo file written later for the ship; then one for the SRV.
		f := journaltest.New(t)
		later := day1.Add(10 * time.Minute)
		f.Journal(journaltest.Name(day1, 1), append(append([]string{header(day1)}, loginBlock(day1, "Sol")...),
			journaltest.Cargo{At: day1}.Line())...)
		f.WriteSide(journaltest.CargoFile, journaltest.Cargo{At: later, Inventory: []journaltest.CargoItem{
			{Name: "gold", Count: 3}, {Name: "painite", Count: 1, Stolen: 1},
		}}.Content())
		f.WriteSide(journaltest.StatusFile, journaltest.Status{At: later, LegalState: "Wanted"}.Line())
		tr := trackerOn(f, now)
		v, err := tr.Cargo(t.Context())
		if err != nil {
			t.Fatalf("Cargo: %v", err)
		}
		c := v.Cargo
		if c.Known != commander.KnownYes || c.Source != commander.CargoFromFile || !c.AsOf.Equal(later) ||
			c.UsedT != 4 || c.StolenTotal != 1 || len(c.Items) != 2 || c.Items[0].Code != "gold" {
			t.Errorf("cargo %+v, want the file's 3 gold and 1 stolen painite", c)
		}
		if v.Capacity.Tons != journaltest.DefaultCargoCapacity || v.RoomT != commander.Some(journaltest.DefaultCargoCapacity-4) ||
			v.LegalState.Value != "Wanted" {
			t.Errorf("capacity %+v, room %+v, legal %+v", v.Capacity, v.RoomT, v.LegalState)
		}

		f.WriteSide(journaltest.CargoFile, journaltest.Cargo{At: later.Add(time.Minute), Vessel: journaltest.CargoSRV}.Content())
		v, err = tr.Cargo(t.Context())
		if err != nil {
			t.Fatalf("Cargo: %v", err)
		}
		if c := v.Cargo; c.Source != commander.CargoFromJournal || !c.AsOf.Equal(day1) || c.UsedT != 12 ||
			!slices.Contains(v.Warnings, commander.Warning{Kind: commander.WarnCargoFileOfTheSRV}) {
			t.Errorf("cargo %+v, warnings %+v; want the login's line and the SRV's file warned of", c, v.Warnings)
		}
	})

	t.Run("as_of_is_the_newest_line_read", func(t *testing.T) {
		// The newest line has no decoder: the answer is still as of it.
		f := journaltest.New(t)
		music := day1.Add(30 * time.Minute)
		f.Journal(journaltest.Name(day1, 1), append(append([]string{header(day1)}, loginBlock(day1, "Sol")...),
			`{ "timestamp":"`+music.Format(time.RFC3339)+`", "event":"Music", "MusicTrack":"NoTrack" }`)...)
		v := statusOf(t, trackerOn(f, now))
		if !v.AsOf.Equal(music) || v.Age() != now.Sub(music) {
			t.Errorf("as of %v, age %v; want %v, %v", v.AsOf, v.Age(), music, now.Sub(music))
		}
	})
}
