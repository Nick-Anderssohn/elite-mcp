package journal

import (
	"context"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// noWait is a Wait that returns at once: no test waits real time.
func noWait(context.Context, time.Duration) error { return nil }

// open returns a Reader of a test's folder.
func open(f *journaltest.Folder) *Reader {
	return New(Options{Dir: f.Dir(), Wait: noWait})
}

// clock returns a time with the given clock reading. As a file name's time
// it is local time; as a line's timestamp it is UTC.
func clock(year, month, day, hour, minute int) time.Time {
	return time.Date(year, time.Month(month), day, hour, minute, 0, 0, time.UTC)
}

// header returns a Fileheader line stamped at.
func header(at time.Time) string {
	return journaltest.Fileheader{At: at}.Line()
}

// login returns a Commander line stamped at for the commander name.
func login(at time.Time, name string) string {
	return journaltest.Commander{At: at, Name: name}.Line()
}

// newer calls Newer and fails the test on an error.
func newer(t *testing.T, r *Reader) []commander.Batch {
	t.Helper()
	bs, err := r.Newer(t.Context())
	if err != nil {
		t.Fatalf("Newer: %v", err)
	}
	return bs
}

// one calls Newer and returns its one batch, failing the test when there is
// not exactly one.
func one(t *testing.T, r *Reader) commander.Batch {
	t.Helper()
	bs := newer(t, r)
	if len(bs) != 1 {
		t.Fatalf("Newer returned %d batches, want 1", len(bs))
	}
	return bs[0]
}

// older calls Older and fails the test on an error.
func older(t *testing.T, r *Reader) (commander.Batch, bool) {
	t.Helper()
	b, ok, err := r.Older(t.Context())
	if err != nil {
		t.Fatalf("Older: %v", err)
	}
	return b, ok
}

// walk reads a whole folder as the Tracker will: Newer once, then Older
// until there is no older file. It returns the batches oldest first.
func walk(t *testing.T, r *Reader) []commander.Batch {
	t.Helper()
	out := []commander.Batch{one(t, r)}
	for range 1000 {
		b, ok := older(t, r)
		if !ok {
			slices.Reverse(out)
			return out
		}
		out = append(out, b)
	}
	t.Fatalf("Older did not say there was no older file after 1000 calls")
	return nil
}

// refs returns the file of each batch.
func refs(bs []commander.Batch) []commander.FileRef {
	out := make([]commander.FileRef, len(bs))
	for i, b := range bs {
		out[i] = b.File
	}
	return out
}

// logins returns the commander name of each Login in a batch.
func logins(b commander.Batch) []string {
	var out []string
	for _, e := range b.Events {
		if l, ok := e.(commander.Login); ok {
			out = append(out, l.Name)
		}
	}
	return out
}

// staleEntry is a listing entry whose size and time are wrong, as a listing
// can be while the game holds a file open.
type staleEntry struct{ fs.DirEntry }

func (e staleEntry) Info() (fs.FileInfo, error) {
	info, err := e.DirEntry.Info()
	if err != nil {
		return nil, err
	}
	return staleInfo{info}, nil
}

type staleInfo struct{ fs.FileInfo }

func (staleInfo) Size() int64        { return 0 }
func (staleInfo) ModTime() time.Time { return time.Time{} }

// ghostEntry is a listing entry for a file that is not there, as a listing
// taken just before the file went away shows it.
type ghostEntry struct{ name string }

func (e ghostEntry) Name() string             { return e.name }
func (ghostEntry) IsDir() bool                { return false }
func (ghostEntry) Type() fs.FileMode          { return 0 }
func (ghostEntry) Info() (fs.FileInfo, error) { return nil, fs.ErrNotExist }
func (e ghostEntry) String() string           { return e.name }

var _ fs.DirEntry = ghostEntry{}
