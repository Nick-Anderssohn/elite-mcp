package livecheck

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

// readCount is what one reading of a journal folder came to, in counts.
type readCount struct {
	Files      int     // journal files read
	Empty      int     // files that held no line
	Lines      int     // lines read, decoded or not
	Decoded    int     // events decoded from them
	Dropped    int     // lines that could not be decoded
	Unreadable int     // files that could not be opened or read
	Logins     int     // Login events
	NoHeader   int     // files that hold a line and have no known header
	MBPerSec   float64 // reading speed; reported, never asserted
}

// String is the one line the live read logs. It holds counts only.
func (c readCount) String() string {
	return fmt.Sprintf("live read: files=%d empty=%d lines=%d decoded=%d dropped=%d unreadable=%d mb_per_s=%.0f",
		c.Files, c.Empty, c.Lines, c.Decoded, c.Dropped, c.Unreadable, c.MBPerSec)
}

// fileCount is what the batches of one file came to.
type fileCount struct {
	lines      int
	unreadable bool
	header     commander.Header
}

// countBatches adds up the batches of one reading, file by file. Two
// batches of one file are added to that file's counts, and its header is
// the one its last batch carries.
func countBatches(batches []commander.Batch) readCount {
	var c readCount
	files := map[commander.FileRef]*fileCount{}
	for _, b := range batches {
		f := files[b.File]
		if f == nil {
			f = &fileCount{}
			files[b.File] = f
		}
		f.lines += b.Lines
		f.unreadable = f.unreadable || b.Unreadable
		f.header = b.Header
		c.Lines += b.Lines
		c.Decoded += len(b.Events)
		c.Dropped += b.Dropped
		for _, e := range b.Events {
			if _, ok := e.(commander.Login); ok {
				c.Logins++
			}
		}
	}
	c.Files = len(files)
	for _, f := range files {
		switch {
		case f.unreadable:
			c.Unreadable++
		case f.lines == 0:
			c.Empty++
		case !f.header.Known:
			c.NoHeader++
		}
	}
	return c
}

// TestLiveRead reads the whole real journal folder through journal: Newer
// once, then Older until there is no older file. It passes when no file was
// unreadable, no line was dropped, at least one Login was found, and every
// file that holds a line has a known header. A file with no line is counted
// as empty and is not a failure: the game leaves one when it stops while
// starting. It logs one line of counts.
func TestLiveRead(t *testing.T) {
	dir := journalFolder(t)
	r := journal.New(journal.Options{Dir: dir})
	ctx := t.Context()

	start := time.Now()
	batches, err := r.Newer(ctx)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	for {
		b, ok, err := r.Older(ctx)
		if err != nil {
			t.Fatal(folderFailure(err))
		}
		if !ok {
			break
		}
		batches = append(batches, b)
	}
	took := time.Since(start)

	c := countBatches(batches)
	if took > 0 {
		c.MBPerSec = float64(journalBytes(dir)) / 1e6 / took.Seconds()
	}
	t.Log(c)

	if c.Files == 0 {
		t.Error("no journal file was read")
	}
	if c.Unreadable > 0 {
		t.Errorf("%d journal files could not be read", c.Unreadable)
	}
	if c.Dropped > 0 {
		t.Errorf("%d lines could not be decoded", c.Dropped)
	}
	if c.Logins == 0 {
		t.Error("no Login event was found")
	}
	if c.NoHeader > 0 {
		t.Errorf("%d journal files that hold a line have no known header", c.NoHeader)
	}
}

// journalBytes returns the size the folder listing gives for the journal
// files, for the reported speed only. A listing's size can be stale while
// the game holds a file open, so it is never used to decide anything.
func journalBytes(dir string) int64 {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	var n int64
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "Journal.") || !strings.HasSuffix(e.Name(), ".log") {
			continue
		}
		if info, err := e.Info(); err == nil {
			n += info.Size()
		}
	}
	return n
}

// TestCountBatches checks the counts TestLiveRead judges a reading by, on
// hand-built batches.
func TestCountBatches(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	file := func(part int) commander.FileRef { return commander.FileRef{NameTime: at, Part: part} }
	known := commander.Header{Known: true, Started: at, Part: 1}
	login := commander.Login{Stamp: commander.Stamp{At: at}, Name: "Test Pilot"}
	jump := commander.Jumped{Stamp: commander.Stamp{At: at}, System: "Sol"}
	batches := []commander.Batch{
		// One file in two batches: its header comes with the first.
		{File: file(1), Header: known, Events: []commander.Event{login}, Lines: 3},
		{File: file(1), Header: known, Events: []commander.Event{jump}, Lines: 2, Dropped: 1},
		{File: file(2)}, // empty: the game stopped while starting
		{File: file(3), Unreadable: true},
		{File: file(4), Events: []commander.Event{login}, Lines: 1}, // a line and no header
	}
	got := countBatches(batches)
	want := readCount{Files: 4, Empty: 1, Lines: 6, Decoded: 3, Dropped: 1, Unreadable: 1, Logins: 2, NoHeader: 1}
	if got != want {
		t.Errorf("countBatches = %+v, want %+v", got, want)
	}
	if line := got.String(); !strings.HasPrefix(line, "live read: files=4 empty=1 lines=6 decoded=3 dropped=1 unreadable=1 mb_per_s=") {
		t.Errorf("line = %q", line)
	}
}
