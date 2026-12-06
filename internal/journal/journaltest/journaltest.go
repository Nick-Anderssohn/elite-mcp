// Package journaltest builds a journal folder by hand for a test, and writes
// into it as the game does. It is test support: only test files import it.
//
// It is the one way a test gets a journal folder, at every test level, so
// the levels cannot disagree about what the game writes. It imports nothing
// of the project.
//
// # What the game does, and what this package copies
//
//   - Journal files are named Journal.<time>.<part>.log, with the time in
//     local time in one of two formats: Name writes the current one, OldName
//     the one used before 2022.
//   - The game keeps the newest journal file open for writing while it
//     plays, and appends to it. Folder.Start does the same, until the test
//     calls File.Close or ends.
//   - Every line is one JSON object and ends in CR LF. The repository's
//     .gitattributes makes every stored text file LF, so no fixture stored
//     in the repository can hold CR LF: this package writes the CR LF.
//   - A side file such as Status.json is rewritten in place: truncated, then
//     written again. A reader can catch it empty, and in principle half
//     written.
//
// A folder kept in the repository, a stored folder, is written to disk with
// WriteStored or WriteStoredMoved, which add the CR LF and can move every
// time in the folder by the same amount (stored.go).
//
// # Made-up values
//
// Every name and value this package writes by default is made up: the
// commander Test Pilot, account id F0000001. System and station names in a
// fixture are well-known public ones (Sol, Abraham Lincoln) or made up. No
// real journal line, and no value from one, may enter a fixture.
package journaltest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// CRLF is the line end the game writes.
const CRLF = "\r\n"

// BOM is a UTF-8 byte-order mark. The game has not been seen to write one,
// but a reader must accept it at the start of a file.
const BOM = "\xEF\xBB\xBF"

// NotJSON is a line that is not JSON, for a test of a line that does not
// parse.
const NotJSON = "this line is not JSON {"

// Name returns the name the game gives a journal file today, for a session
// started at the local time t: Journal.2026-12-01T233654.01.log. Only t's
// clock reading is used, never its zone.
func Name(t time.Time, part int) string {
	return "Journal." + t.Format("2006-01-02T150405") + fmt.Sprintf(".%02d.log", part)
}

// OldName returns the name the game gave a journal file before 2022, for a
// session started at the local time t: Journal.261201233654.01.log.
func OldName(t time.Time, part int) string {
	return "Journal." + t.Format("060102150405") + fmt.Sprintf(".%02d.log", part)
}

// Folder is a journal folder in a test's temporary directory.
type Folder struct {
	tb  testing.TB
	dir string
}

// New makes an empty journal folder in the test's temporary directory. The
// folder is removed when the test ends.
func New(tb testing.TB) *Folder {
	tb.Helper()
	return &Folder{tb: tb, dir: tb.TempDir()}
}

// Dir returns the folder's path.
func (f *Folder) Dir() string { return f.dir }

// Path returns the path of the file name in the folder.
func (f *Folder) Path(name string) string { return filepath.Join(f.dir, name) }

// File is a journal file the test holds open for writing, as the game holds
// the newest one.
type File struct {
	tb   testing.TB
	name string
	w    *os.File
}

// Start creates the journal file name, empty, as the game does when it
// starts, and keeps it open for writing until Close is called or the test
// ends. It fails the test if the file exists.
func (f *Folder) Start(name string) *File {
	f.tb.Helper()
	w, err := os.OpenFile(f.Path(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		f.tb.Fatalf("journaltest: start %s: %v", name, err)
	}
	file := &File{tb: f.tb, name: name, w: w}
	// Close before the temporary directory is removed: on Windows an open
	// file cannot be removed. Cleanups run last first, and TempDir's was
	// registered by New, before this one.
	f.tb.Cleanup(file.close)
	return file
}

// Journal writes a whole journal file: it starts the file, writes each line
// with CR LF, and closes it.
func (f *Folder) Journal(name string, lines ...string) {
	f.tb.Helper()
	file := f.Start(name)
	file.Lines(lines...)
	file.Close()
}

// Name returns the file's name.
func (fl *File) Name() string { return fl.name }

// Line appends one line and its CR LF.
func (fl *File) Line(line string) {
	fl.tb.Helper()
	fl.Raw(line + CRLF)
}

// Lines appends each line with its CR LF.
func (fl *File) Lines(lines ...string) {
	fl.tb.Helper()
	for _, line := range lines {
		fl.Line(line)
	}
}

// NotJSON appends a line that is not JSON.
func (fl *File) NotJSON() {
	fl.tb.Helper()
	fl.Line(NotJSON)
}

// BOM writes a byte-order mark. Call it first, so the file starts with one.
func (fl *File) BOM() {
	fl.tb.Helper()
	fl.Raw(BOM)
}

// SplitLine writes line in two parts, as a writer whose line reaches the
// disk in two pieces: the first at bytes now, the rest and the CR LF when
// the returned function is called. A test reads between the two.
func (fl *File) SplitLine(line string, at int) (finish func()) {
	fl.tb.Helper()
	if at <= 0 || at >= len(line) {
		fl.tb.Fatalf("journaltest: split %s at %d: the line has %d bytes", fl.name, at, len(line))
	}
	fl.Raw(line[:at])
	return func() {
		fl.tb.Helper()
		fl.Raw(line[at:] + CRLF)
	}
}

// Raw appends s as it is, with no line end added.
func (fl *File) Raw(s string) {
	fl.tb.Helper()
	if fl.w == nil {
		fl.tb.Fatalf("journaltest: write to %s after Close", fl.name)
	}
	if _, err := fl.w.WriteString(s); err != nil {
		fl.tb.Fatalf("journaltest: write to %s: %v", fl.name, err)
	}
}

// Close closes the file, as the game does when it stops writing to it.
func (fl *File) Close() {
	fl.tb.Helper()
	if fl.w == nil {
		return
	}
	if err := fl.w.Close(); err != nil {
		fl.tb.Fatalf("journaltest: close %s: %v", fl.name, err)
	}
	fl.w = nil
}

// close is Close for a cleanup, which may not call Fatalf.
func (fl *File) close() {
	if fl.w != nil {
		_ = fl.w.Close()
		fl.w = nil
	}
}
