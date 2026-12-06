package livecheck

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

// trackerCount is what one Status call over a journal folder came to, in
// counts and yes-or-no answers. It holds no value of the view.
type trackerCount struct {
	FilesWalked int
	Lines       int
	Dropped     int
	Commander   bool // a commander's name was found
	Place       bool // the place is known
	Ship        bool // the ship is known
	AgeBelow0   bool // the view's age is below zero
}

// trackerCountOf reads the counts of a Status view.
func trackerCountOf(v commander.StatusView) trackerCount {
	return trackerCount{
		FilesWalked: v.Counts.FilesWalked,
		Lines:       v.Counts.Lines,
		Dropped:     v.Counts.Dropped,
		Commander:   v.Commander != "",
		Place:       v.Place.Known == commander.KnownYes,
		Ship:        v.Ship.Known == commander.KnownYes,
		AgeBelow0:   v.Age() < 0,
	}
}

// String is the one line the live tracker check logs. It holds counts only.
func (c trackerCount) String() string {
	return fmt.Sprintf("live tracker: files_walked=%d lines=%d dropped=%d commander=%d place=%d ship=%d",
		c.FilesWalked, c.Lines, c.Dropped, b2i(c.Commander), b2i(c.Place), b2i(c.Ship))
}

// failures returns what is wrong with the call, in words of this test's
// own; none when it passes.
func (c trackerCount) failures() []string {
	var out []string
	if !c.Commander {
		out = append(out, "no commander was found")
	}
	if !c.Place {
		out = append(out, "the place is not known")
	}
	if !c.Ship {
		out = append(out, "the ship is not known")
	}
	if c.AgeBelow0 {
		out = append(out, "the age is below zero")
	}
	if c.Dropped > 0 {
		out = append(out, fmt.Sprintf("%d lines could not be decoded", c.Dropped))
	}
	return out
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// TestLiveTracker builds a Tracker over the real journal folder, on the real
// clock, and asks Status once. It passes when a commander, a place and a
// ship are each known, the age is not below zero and no line was dropped.
// It logs one line of counts.
func TestLiveTracker(t *testing.T) {
	dir := journalFolder(t)
	tr := commander.NewTracker(journal.New(journal.Options{Dir: dir}), time.Now)
	v, err := tr.Status(t.Context())
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	c := trackerCountOf(v)
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}

// TestTrackerCountOf checks what TestLiveTracker judges a view by, on views
// built by hand whose every value is a marker: the counts are read, each
// failure is found, and no marker reaches the line or a failure.
func TestTrackerCountOf(t *testing.T) {
	const marker = "MARKER"
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	known := commander.StatusView{
		Meta: commander.Meta{
			AsOf: at, TakenAt: at.Add(time.Minute),
			Counts: commander.ReadCounts{Lines: 7, Dropped: 0, FilesWalked: 2},
		},
		Commander: marker,
		Place:     commander.Place{Known: commander.KnownYes, System: marker, Station: marker},
		Ship:      commander.ShipIdentity{Known: commander.KnownYes, TypeName: marker, Name: commander.Some(marker)},
	}
	t.Run("all_known", func(t *testing.T) {
		c := trackerCountOf(known)
		if got, want := c.String(), "live tracker: files_walked=2 lines=7 dropped=0 commander=1 place=1 ship=1"; got != want {
			t.Errorf("line = %q, want %q", got, want)
		}
		if f := c.failures(); len(f) != 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})
	t.Run("nothing_known", func(t *testing.T) {
		v := known
		v.Commander = ""
		v.Place = commander.Place{Known: commander.NotInJournals}
		v.Ship = commander.ShipIdentity{Known: commander.BeyondLookBack}
		v.Counts.Dropped = 3
		c := trackerCountOf(v)
		if got, want := c.String(), "live tracker: files_walked=2 lines=7 dropped=3 commander=0 place=0 ship=0"; got != want {
			t.Errorf("line = %q, want %q", got, want)
		}
		if f := c.failures(); len(f) != 4 {
			t.Errorf("failures = %q, want 4: commander, place, ship and the lines dropped", f)
		}
	})
	t.Run("no_marker_is_printed", func(t *testing.T) {
		c := trackerCountOf(known)
		printed := c.String() + strings.Join(c.failures(), " ")
		if strings.Contains(printed, marker) {
			t.Errorf("a value of the view is printed: %q", printed)
		}
	})
}
