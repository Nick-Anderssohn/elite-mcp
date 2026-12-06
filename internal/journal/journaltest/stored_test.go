package journaltest

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// storedFile is one file of the stored folder these tests build: its name
// as stored, and its lines.
type storedFile struct {
	name  string
	lines []string
}

// The times of the stored folder: an oldest file named in the format used
// before 2022, a file of a whole session, and a newest file the game has
// just started and not yet written to.
var (
	oldestAt  = time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)
	sessionAt = time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	newestAt  = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
)

// storedFiles returns the files of a stored folder, each line written by a
// builder.
func storedFiles() []storedFile {
	return []storedFile{
		{OldName(oldestAt, 1), []string{
			Fileheader{At: oldestAt}.Line(),
			Commander{At: oldestAt.Add(time.Minute)}.Line(),
			Shutdown{At: oldestAt.Add(2 * time.Hour)}.Line(),
		}},
		{Name(sessionAt, 1), []string{
			Fileheader{At: sessionAt.Add(3 * time.Second)}.Line(),
			Commander{At: sessionAt.Add(17 * time.Second)}.Line(),
			LoadGame{At: sessionAt.Add(18 * time.Second)}.Line(),
			Location{At: sessionAt.Add(19 * time.Second), Docked: true}.Line(),
			Loadout{At: sessionAt.Add(25 * time.Second)}.Line(),
			FSDJump{At: sessionAt.Add(47 * time.Minute)}.Line(),
			Shutdown{At: sessionAt.Add(3*time.Hour + 59*time.Second)}.Line(),
		}},
		{Name(newestAt, 1), nil},
		{StatusFile, []string{StatusClosed(sessionAt.Add(3*time.Hour + time.Minute))}},
	}
}

// mapFS returns the stored folder as the repository holds it: LF line ends.
func mapFS(files []storedFile) fstest.MapFS {
	m := fstest.MapFS{}
	for _, f := range files {
		content := ""
		if len(f.lines) > 0 {
			content = strings.Join(f.lines, "\n") + "\n"
		}
		m[f.name] = &fstest.MapFile{Data: []byte(content)}
	}
	return m
}

// stampOf returns the time of a line's timestamp.
func stampOf(t *testing.T, line string) time.Time {
	t.Helper()
	m := lineTime.FindStringSubmatch(line)
	if m == nil {
		t.Fatalf("the line has no timestamp: %s", line)
	}
	at, err := time.Parse(time.RFC3339, m[2])
	if err != nil {
		t.Fatalf("the line's timestamp %q is not a time", m[2])
	}
	return at
}

// withoutStamp returns a line with its timestamp's value taken out, so two
// lines can be compared apart from their times.
func withoutStamp(line string) string {
	return lineTime.ReplaceAllString(line, "${1}${3}")
}

// TestWriteStoredFolder checks that a stored folder is written to disk with
// the game's CR LF, as stored or moved in time, and that a move moves every
// time in it by the same amount: file names, line timestamps and side files.
func TestWriteStoredFolder(t *testing.T) {
	t.Run("as_stored_has_cr_lf", func(t *testing.T) {
		files := storedFiles()
		f := WriteStored(t, mapFS(files))
		for _, sf := range files {
			data := read(t, f, sf.name)
			want := ""
			for _, line := range sf.lines {
				want += line + CRLF
			}
			if string(data) != want {
				t.Errorf("%s holds\n%q\nwant\n%q", sf.name, data, want)
			}
			if bare := strings.Count(string(data), "\n") - strings.Count(string(data), "\r\n"); bare != 0 {
				t.Errorf("%s holds %d LF without a CR", sf.name, bare)
			}
		}
		entries, err := os.ReadDir(f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != len(files) {
			t.Errorf("the folder holds %d files, want %d", len(entries), len(files))
		}

		// A stored file that already ends its lines in CR LF, or whose last
		// line has no line end, is written with one CR LF a line.
		f = WriteStored(t, fstest.MapFS{
			Name(newestAt, 1): {Data: []byte(Fileheader{At: newestAt}.Line() + "\r\n" + Commander{At: newestAt}.Line())},
		})
		want := Fileheader{At: newestAt}.Line() + CRLF + Commander{At: newestAt}.Line() + CRLF
		if got := string(read(t, f, Name(newestAt, 1))); got != want {
			t.Errorf("a file with CR LF and no last line end is written as\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("moved_in_time_moves_names_lines_and_side_files", func(t *testing.T) {
		const d = 4*24*time.Hour + 3*time.Hour + 25*time.Minute + 7*time.Second
		files := storedFiles()
		f := WriteStoredMoved(t, mapFS(files), d+600*time.Millisecond)

		want := map[string]storedFile{
			OldName(oldestAt.Add(d), 1): files[0],
			Name(sessionAt.Add(d), 1):   files[1],
			Name(newestAt.Add(d), 1):    files[2],
			StatusFile:                  files[3],
		}
		entries, err := os.ReadDir(f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range entries {
			got = append(got, e.Name())
		}
		wantNames := make([]string, 0, len(want))
		for name := range want {
			wantNames = append(wantNames, name)
		}
		slices.Sort(got)
		slices.Sort(wantNames)
		if !slices.Equal(got, wantNames) {
			t.Fatalf("the moved folder holds %v, want %v", got, wantNames)
		}

		for name, sf := range want {
			data := string(read(t, f, name))
			if len(sf.lines) == 0 {
				if data != "" {
					t.Errorf("%s: an empty file was written as %q", name, data)
				}
				continue
			}
			lines := strings.Split(strings.TrimSuffix(data, CRLF), CRLF)
			if len(lines) != len(sf.lines) || !strings.HasSuffix(data, CRLF) {
				t.Fatalf("%s holds %d lines, want %d, each ending in CR LF", name, len(lines), len(sf.lines))
			}
			for i, line := range lines {
				before, after := stampOf(t, sf.lines[i]), stampOf(t, line)
				if after.Sub(before) != d {
					t.Errorf("%s line %d: moved from %v to %v, want by %v", name, i+1, before, after, d)
				}
				if withoutStamp(line) != withoutStamp(sf.lines[i]) {
					t.Errorf("%s line %d: more than its time changed:\n%s\nwas\n%s", name, i+1, line, sf.lines[i])
				}
			}
		}
	})

	t.Run("moved_in_time_moves_a_missions_expiry", func(t *testing.T) {
		const d = -(3*24*time.Hour + 2*time.Hour + 9*time.Second)
		expiry := newestAt.Add(48 * time.Hour)
		list := []ListedMission{{Expires: 172800}}
		stored := MissionAccepted{At: newestAt, Expiry: expiry}.Line() + "\n" + Missions{At: newestAt, Active: list}.Line() + "\n"
		f := WriteStoredMoved(t, fstest.MapFS{Name(newestAt, 1): {Data: []byte(stored)}}, d)
		lines := strings.Split(strings.TrimSuffix(string(read(t, f, Name(newestAt.Add(d), 1))), CRLF), CRLF)
		if len(lines) != 2 {
			t.Fatalf("the moved file holds %d lines, want 2", len(lines))
		}
		if want := (MissionAccepted{At: newestAt.Add(d), Expiry: expiry.Add(d)}).Line(); lines[0] != want {
			t.Errorf("the acceptance moved to\n%s\nwant its expiry moved with its time:\n%s", lines[0], want)
		}
		// The login's list gives the seconds left, which do not move.
		if want := (Missions{At: newestAt.Add(d), Active: list}).Line(); lines[1] != want {
			t.Errorf("the list moved to\n%s\nwant its time alone moved:\n%s", lines[1], want)
		}
	})

	t.Run("moved_in_time_keeps_every_gap", func(t *testing.T) {
		files := storedFiles()
		// The times of the folder in order: each file's name time, then the
		// timestamps of its lines.
		timesOf := func(t *testing.T, names []string, content func(int) string) []time.Time {
			t.Helper()
			var out []time.Time
			for i, name := range names {
				if m := journalName.FindStringSubmatch(name); m != nil {
					layout := "2006-01-02T150405"
					if !strings.Contains(m[1], "T") {
						layout = "060102150405"
					}
					at, err := time.Parse(layout, m[1])
					if err != nil {
						t.Fatal(err)
					}
					out = append(out, at)
				}
				for line := range strings.SplitSeq(content(i), "\n") {
					if line = strings.TrimSuffix(line, "\r"); line != "" {
						out = append(out, stampOf(t, line))
					}
				}
			}
			return out
		}
		var names []string
		for _, sf := range files {
			names = append(names, sf.name)
		}
		before := timesOf(t, names, func(i int) string { return strings.Join(files[i].lines, "\n") })

		for _, d := range []time.Duration{
			time.Second,
			17*24*time.Hour + 999*time.Millisecond,
			-(40*24*time.Hour + 5*time.Hour + 30*time.Second + 250*time.Millisecond),
		} {
			f := WriteStoredMoved(t, mapFS(files), d)
			moved := make([]string, len(names))
			for i, name := range names {
				if journalName.MatchString(name) {
					moved[i] = moveName(t, name, d.Truncate(time.Second))
				} else {
					moved[i] = name
				}
			}
			after := timesOf(t, moved, func(i int) string { return string(read(t, f, moved[i])) })
			if len(after) != len(before) {
				t.Fatalf("moved by %v: %d times, want %d", d, len(after), len(before))
			}
			for i := range before {
				if got, want := after[i].Sub(before[i]), d.Truncate(time.Second); got != want {
					t.Errorf("moved by %v: time %d moved by %v, want %v", d, i, got, want)
				}
				if i > 0 && after[i].Sub(after[i-1]) != before[i].Sub(before[i-1]) {
					t.Errorf("moved by %v: the gap before time %d is %v, want %v", d, i, after[i].Sub(after[i-1]), before[i].Sub(before[i-1]))
				}
			}
		}
	})
}

// TestWriteStoredRefusesWhatItCannotMove checks that a stored folder holding
// anything whose time would not move fails the test that writes it.
func TestWriteStoredRefusesWhatItCannotMove(t *testing.T) {
	for name, stored := range map[string]fstest.MapFS{
		"a_file_that_is_not_the_games": {"asked_at.txt": {Data: []byte("2026-12-01T12:00:00Z\n")}},
		"a_subfolder":                  {"more/Status.json": {Data: []byte(StatusClosed(newestAt) + "\n")}},
		"a_timestamp_not_first":        {StatusFile: {Data: []byte(`{ "event":"Status", "timestamp":"2026-12-01T12:00:00Z" }` + "\n")}},
		"a_timestamp_that_is_no_time":  {Name(newestAt, 1): {Data: []byte(`{ "timestamp":"yesterday", "event":"Fileheader" }` + "\n")}},
		"a_journal_name_with_a_bad_time": {
			"Journal.2026-13-45T250000.01.log": {Data: []byte(Fileheader{}.Line() + "\n")},
		},
		"an_expiry_that_is_no_time": {
			Name(newestAt, 1): {Data: []byte(`{ "timestamp":"2026-12-01T12:00:00Z", "event":"MissionAccepted", "Expiry":"tomorrow" }` + "\n")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			msg := fatalOf(t, func(tb testing.TB) { WriteStoredMoved(tb, stored, time.Hour) })
			if msg == "" {
				t.Fatalf("the folder was written, want the test failed")
			}
			if !strings.HasPrefix(msg, "journaltest: ") {
				t.Errorf("the failure %q does not say it is journaltest's", msg)
			}
		})
	}

	t.Run("a_folder_that_cannot_be_read", func(t *testing.T) {
		if msg := fatalOf(t, func(tb testing.TB) { WriteStored(tb, os.DirFS(t.TempDir()+"/missing")) }); msg == "" {
			t.Errorf("a missing stored folder was written, want the test failed")
		}
	})
}

// fatalTB is a testing.TB whose Fatalf records its message and stops the
// function under test, so a test can check that a helper fails.
type fatalTB struct {
	testing.TB
	msg string
}

// stopped is what fatalTB.Fatalf panics with.
type stopped struct{}

func (f *fatalTB) Helper() {}

func (f *fatalTB) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
	panic(stopped{})
}

// fatalOf runs fn with a fatalTB and returns the message it failed with, or
// "" when it did not fail.
func fatalOf(t *testing.T, fn func(tb testing.TB)) (msg string) {
	t.Helper()
	tb := &fatalTB{TB: t}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(stopped); !ok {
				panic(r)
			}
			msg = tb.msg
		}
	}()
	fn(tb)
	return ""
}
