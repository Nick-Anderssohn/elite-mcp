package journaltest

import (
	"os"
)

// The side files are rewritten in place: the game truncates the file and
// writes it again, and the file keeps its identity. Each helper here opens
// the file, writes, and closes it at once, so the test holds nothing open
// while a reader runs, unless it asks to with HoldOpen.

// WriteSide writes the side file name whole, in place: content and the CR
// LF the game ends every side file with. It creates the file when it is
// absent.
func (f *Folder) WriteSide(name, content string) {
	f.tb.Helper()
	f.rewrite(name, content+CRLF)
}

// EmptySide empties the side file name in place, as the game does for a
// moment before it writes the file again. It creates the file when it is
// absent.
func (f *Folder) EmptySide(name string) {
	f.tb.Helper()
	f.rewrite(name, "")
}

// HalfSide writes the first half of content to the side file name, in
// place, as a reader could catch it while the game writes.
func (f *Folder) HalfSide(name, content string) {
	f.tb.Helper()
	f.rewrite(name, content[:len(content)/2])
}

// RemoveSide removes the side file name. It fails the test if the file is
// absent.
func (f *Folder) RemoveSide(name string) {
	f.tb.Helper()
	if err := os.Remove(f.Path(name)); err != nil {
		f.tb.Fatalf("journaltest: remove %s: %v", name, err)
	}
}

// HoldOpen opens the existing file name for writing and holds it open, as
// the game holds a file it writes, until release is called or the test
// ends. It writes nothing.
func (f *Folder) HoldOpen(name string) (release func()) {
	f.tb.Helper()
	w, err := os.OpenFile(f.Path(name), os.O_WRONLY, 0)
	if err != nil {
		f.tb.Fatalf("journaltest: hold %s open: %v", name, err)
	}
	held := &File{tb: f.tb, name: name, w: w}
	f.tb.Cleanup(held.close)
	return held.close
}

// rewrite truncates the file name in place and writes content to it.
func (f *Folder) rewrite(name, content string) {
	f.tb.Helper()
	w, err := os.OpenFile(f.Path(name), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		f.tb.Fatalf("journaltest: rewrite %s: %v", name, err)
	}
	_, werr := w.WriteString(content)
	cerr := w.Close()
	if werr != nil {
		f.tb.Fatalf("journaltest: write %s: %v", name, werr)
	}
	if cerr != nil {
		f.tb.Fatalf("journaltest: close %s: %v", name, cerr)
	}
}
