package journaltest

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// A stored folder is a journal folder kept in the repository: the game's
// files, each line ending in LF, because .gitattributes makes every stored
// text file LF. A test does not read it in place. It writes the folder to
// disk with WriteStored or WriteStoredMoved, which give every line the CR LF
// the game writes, in one of two ways:
//
//   - as stored, for a test whose clock is fixed at the time the folder was
//     built for;
//   - moved in time, for a test on the real clock: every time in the folder
//     moves by the same amount, so that the folder's own present becomes the
//     real one and every gap between two times is kept.
//
// A stored folder holds only the game's files, at its top level: journal
// files, named as Name or OldName names them, and side files, whose names
// end in .json. Any other file or a subfolder fails the test, so that no time
// can be left behind when the folder moves.

// journalName is the name of a journal file in either format, split into its
// time and its part.
var journalName = regexp.MustCompile(`^Journal\.([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{6}|[0-9]{12})\.([0-9]{2,})\.log$`)

// lineTime is a line's timestamp, which the game and the builders write as
// the line's first key.
var lineTime = regexp.MustCompile(`^(\{\s*"timestamp"\s*:\s*")([^"]*)(")`)

// lineExpiry is a mission's expiry, the one other time a line holds: an
// acceptance writes it as a time, where the login's list writes the seconds
// left.
var lineExpiry = regexp.MustCompile(`("Expiry"\s*:\s*")([^"]*)(")`)

// WriteStored writes the stored folder in stored to a new journal folder in
// the test's temporary directory, as stored: every file under its own name,
// every line as it is, ending in CR LF.
func WriteStored(tb testing.TB, stored fs.FS) *Folder {
	tb.Helper()
	return writeStored(tb, stored, 0)
}

// WriteStoredMoved writes the stored folder in stored to a new journal folder
// in the test's temporary directory, with every time in it moved by d: the
// time in each journal file's name, each line's timestamp, each mission's
// expiry, and the timestamp of each side file. Every line ends in CR LF.
//
// d is cut to whole seconds, the precision of every time in the folder, so
// that every time moves by exactly the same amount. To make a scenario's
// time the present, pass the time since it: what was at that time is then at
// most a second before now, never after it.
func WriteStoredMoved(tb testing.TB, stored fs.FS, d time.Duration) *Folder {
	tb.Helper()
	return writeStored(tb, stored, d.Truncate(time.Second))
}

// writeStored writes stored to a new folder with every time moved by d.
func writeStored(tb testing.TB, stored fs.FS, d time.Duration) *Folder {
	tb.Helper()
	entries, err := fs.ReadDir(stored, ".")
	if err != nil {
		tb.Fatalf("journaltest: read the stored folder: %v", err)
	}
	f := New(tb)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			tb.Fatalf("journaltest: the stored folder holds the folder %s; it may hold only the game's files", name)
		}
		var newName string
		switch {
		case journalName.MatchString(name):
			newName = moveName(tb, name, d)
		case strings.HasSuffix(name, ".json"):
			newName = name
		default:
			tb.Fatalf("journaltest: the stored folder holds %s, which is neither a journal file nor a side file", name)
		}
		data, err := fs.ReadFile(stored, name)
		if err != nil {
			tb.Fatalf("journaltest: read %s of the stored folder: %v", name, err)
		}
		content := moveLines(tb, name, string(data), d)
		if err := os.WriteFile(f.Path(newName), []byte(content), 0o644); err != nil {
			tb.Fatalf("journaltest: write %s: %v", newName, err)
		}
	}
	return f
}

// moveName returns a journal file's name with its time moved by d, in the
// name's own format.
func moveName(tb testing.TB, name string, d time.Duration) string {
	tb.Helper()
	m := journalName.FindStringSubmatch(name)
	layout := "2006-01-02T150405"
	if !strings.Contains(m[1], "T") {
		layout = "060102150405"
	}
	at, err := time.Parse(layout, m[1])
	if err != nil {
		tb.Fatalf("journaltest: the time in the name %s: %v", name, err)
	}
	return "Journal." + at.Add(d).Format(layout) + "." + m[2] + ".log"
}

// moveLines returns a file's content with each line's timestamp and each
// mission's expiry moved by d, and each line ending in CR LF. An empty file
// stays empty. A line that holds a timestamp anywhere but as its first key
// fails the test, because that time would not move.
func moveLines(tb testing.TB, name, data string, d time.Duration) string {
	tb.Helper()
	if data == "" {
		return ""
	}
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSuffix(data, "\n"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if m := lineTime.FindStringSubmatchIndex(line); m != nil {
			stamp := line[m[4]:m[5]]
			at, err := time.Parse(time.RFC3339, stamp)
			if err != nil {
				tb.Fatalf("journaltest: a timestamp of %s is not a time: %q", name, stamp)
			}
			if d != 0 {
				line = line[:m[4]] + at.Add(d).UTC().Format(time.RFC3339) + line[m[5]:]
			}
		} else if strings.Contains(line, `"timestamp"`) {
			tb.Fatalf("journaltest: a line of %s holds a timestamp that is not its first key: %s", name, line)
		}
		line = moveExpiries(tb, name, line, d)
		b.WriteString(line)
		b.WriteString(CRLF)
	}
	return b.String()
}

// moveExpiries returns line with each mission's expiry it holds moved by d.
// An expiry that is not a time fails the test, because it would not move.
func moveExpiries(tb testing.TB, name, line string, d time.Duration) string {
	tb.Helper()
	var b strings.Builder
	last := 0
	for _, m := range lineExpiry.FindAllStringSubmatchIndex(line, -1) {
		at, err := time.Parse(time.RFC3339, line[m[4]:m[5]])
		if err != nil {
			tb.Fatalf("journaltest: an expiry of %s is not a time: %q", name, line[m[4]:m[5]])
		}
		b.WriteString(line[last:m[4]])
		b.WriteString(at.Add(d).UTC().Format(time.RFC3339))
		last = m[5]
	}
	b.WriteString(line[last:])
	return b.String()
}
