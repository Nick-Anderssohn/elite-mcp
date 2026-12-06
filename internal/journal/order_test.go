package journal

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// fixtureFile is one journal file of an ordering test: its name's time and
// part, the name format, and its first line: a Fileheader at started, the
// line first, or none. lead is written before the first line, as it is.
type fixtureFile struct {
	name    time.Time
	part    int
	old     bool
	lead    string    // what the file holds before its first line
	started time.Time // zero, with first empty: the file has no first line yet
	first   string    // the first line, in place of a Fileheader at started
}

func (ff fixtureFile) fileName() string {
	if ff.old {
		return journaltest.OldName(ff.name, ff.part)
	}
	return journaltest.Name(ff.name, ff.part)
}

func (ff fixtureFile) ref() commander.FileRef {
	return commander.FileRef{NameTime: ff.name, Part: ff.part}
}

// TestFileOrder checks the order the files are handed over in. Each case
// lists its files in the order they must come out, oldest first; they are
// written in the reverse order, so that no case can pass on the order of
// writing.
func TestFileOrder(t *testing.T) {
	// Longer than any one read of a file's start could be, were the first
	// line peeked at: a Fileheader is about 200 bytes.
	long := strings.Repeat("4", 10000)
	for _, tc := range []struct {
		name  string
		files []fixtureFile
	}{
		{"new_name_format", []fixtureFile{
			{name: clock(2026, 11, 30, 23, 0), part: 1, started: clock(2026, 12, 1, 7, 0)},
			{name: clock(2026, 12, 1, 9, 0), part: 1, started: clock(2026, 12, 1, 17, 0)},
			{name: clock(2026, 12, 1, 18, 0), part: 1, started: clock(2026, 12, 2, 2, 0)},
		}},
		{"old_name_format", []fixtureFile{
			{name: clock(2022, 3, 15, 8, 0), part: 1, old: true, started: clock(2022, 3, 15, 15, 0)},
			{name: clock(2025, 12, 31, 12, 0), part: 1, old: true, started: clock(2025, 12, 31, 20, 0)},
			{name: clock(2026, 1, 1, 12, 0), part: 1, old: true, started: clock(2026, 1, 1, 20, 0)},
		}},
		// By name alone, every new name sorts before every old one.
		{"both_formats_together", []fixtureFile{
			{name: clock(2022, 1, 1, 12, 0), part: 1, old: true, started: clock(2022, 1, 1, 20, 0)},
			{name: clock(2022, 6, 1, 12, 0), part: 1, started: clock(2022, 6, 1, 19, 0)},
			{name: clock(2022, 12, 1, 12, 0), part: 1, old: true, started: clock(2022, 12, 1, 20, 0)},
			{name: clock(2026, 12, 1, 12, 0), part: 1, started: clock(2026, 12, 1, 20, 0)},
		}},
		{"parts_of_one_session", []fixtureFile{
			{name: clock(2026, 12, 1, 10, 0), part: 1, started: clock(2026, 12, 1, 18, 0)},
			{name: clock(2026, 12, 1, 10, 0), part: 2, started: clock(2026, 12, 1, 23, 0)},
			{name: clock(2026, 12, 1, 10, 0), part: 3, started: clock(2026, 12, 2, 4, 0)},
			{name: clock(2026, 12, 2, 10, 0), part: 1, started: clock(2026, 12, 2, 18, 0)},
		}},
		// The clocks went back an hour between the two sessions: the later
		// session's name is 40 minutes before the earlier one's.
		{"names_under_an_hour_apart_follow_their_first_lines", []fixtureFile{
			{name: clock(2026, 11, 1, 1, 40), part: 1, started: clock(2026, 11, 1, 8, 40)},
			{name: clock(2026, 11, 1, 1, 0), part: 1, started: clock(2026, 11, 1, 9, 0)},
		}},
		// The game has just started a file and not written its first line:
		// it keeps the place its name gives it, before and after a file
		// whose first line is known.
		{"a_file_with_no_first_line_keeps_its_place", []fixtureFile{
			{name: clock(2026, 12, 1, 9, 50), part: 1},
			{name: clock(2026, 12, 1, 10, 0), part: 1, started: clock(2026, 12, 1, 17, 0)},
			{name: clock(2026, 12, 1, 10, 30), part: 1},
		}},
		// The middle file's first line is not a Fileheader. Its timestamp,
		// before both of the others' first lines, is not its start: it keeps
		// the place its name gives it.
		{"a_first_line_that_is_not_a_fileheader_keeps_its_place", []fixtureFile{
			{name: clock(2026, 12, 1, 10, 0), part: 1, started: clock(2026, 12, 1, 17, 0)},
			{name: clock(2026, 12, 1, 10, 20), part: 1, first: login(clock(2026, 12, 1, 16, 0), "Test Pilot")},
			{name: clock(2026, 12, 1, 10, 40), part: 1, started: clock(2026, 12, 1, 17, 40)},
		}},
		{"a_long_first_line_that_is_not_a_fileheader_keeps_its_place", []fixtureFile{
			{name: clock(2026, 12, 1, 10, 0), part: 1, started: clock(2026, 12, 1, 17, 0)},
			{name: clock(2026, 12, 1, 10, 20), part: 1, first: login(clock(2026, 12, 1, 16, 0), "Test Pilot "+long)},
			{name: clock(2026, 12, 1, 10, 40), part: 1, started: clock(2026, 12, 1, 17, 40)},
		}},
		// A long Fileheader is a first line like any other: the file takes
		// its place by its timestamp, before it is read and after.
		{"a_long_fileheader_takes_its_place_by_its_timestamp", []fixtureFile{
			{name: clock(2026, 12, 1, 10, 20), part: 1, first: journaltest.Fileheader{At: clock(2026, 12, 1, 16, 0), GameVersion: long}.Line()},
			{name: clock(2026, 12, 1, 10, 0), part: 1, started: clock(2026, 12, 1, 17, 0)},
			{name: clock(2026, 12, 1, 10, 40), part: 1, started: clock(2026, 12, 1, 17, 40)},
		}},
		// Blank lines come before the Fileheader. The first line is the
		// first that is not blank, as it is when the file is read: the file
		// takes its place by its timestamp, before it is read and after.
		{"a_blank_line_before_the_fileheader", []fixtureFile{
			{name: clock(2026, 12, 1, 10, 20), part: 1, lead: journaltest.CRLF, started: clock(2026, 12, 1, 16, 0)},
			{name: clock(2026, 12, 1, 10, 0), part: 1, started: clock(2026, 12, 1, 17, 0)},
			{name: clock(2026, 12, 1, 10, 40), part: 1, started: clock(2026, 12, 1, 17, 40)},
		}},
		{"a_byte_order_mark_and_blank_lines_before_the_fileheader", []fixtureFile{
			{name: clock(2026, 12, 1, 10, 20), part: 1, lead: journaltest.BOM + journaltest.CRLF + " " + journaltest.CRLF, started: clock(2026, 12, 1, 16, 0)},
			{name: clock(2026, 12, 1, 10, 0), part: 1, started: clock(2026, 12, 1, 17, 0)},
			{name: clock(2026, 12, 1, 10, 40), part: 1, started: clock(2026, 12, 1, 17, 40)},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			want := make([]commander.FileRef, len(tc.files))
			for i, ff := range slices.Backward(tc.files) {
				want[i] = ff.ref()
				var lines []string
				switch {
				case ff.first != "":
					lines = []string{ff.first}
				case !ff.started.IsZero():
					lines = []string{journaltest.Fileheader{At: ff.started, Part: ff.part}.Line()}
				}
				file := f.Start(ff.fileName())
				if ff.lead != "" {
					file.Raw(ff.lead)
				}
				file.Lines(lines...)
				file.Close()
			}
			if got := refs(walk(t, open(f))); !slices.Equal(got, want) {
				t.Errorf("files read in the order\n%v\nwant\n%v", got, want)
			}
		})
	}
}

// TestOnlyJournalFilesAreListed checks that only Journal. files with a name
// in one of the two formats are journal files: not the files of a beta or
// alpha client, not the side files, and not a folder.
func TestOnlyJournalFilesAreListed(t *testing.T) {
	f := journaltest.New(t)
	journals := []string{
		journaltest.OldName(clock(2026, 11, 30, 10, 0), 1),
		journaltest.Name(clock(2026, 12, 1, 10, 0), 1),
	}
	for _, name := range journals {
		f.Journal(name, header(clock(2026, 12, 1, 18, 0)))
	}
	for _, name := range []string{
		"JournalBeta.2026-12-01T110000.01.log",
		"JournalAlpha.2026-12-01T120000.01.log",
		"journal.2026-12-01T130000.01.log",
		"Journal.2026-12-01T140000.01.txt",
		"Journal.2026-12-01T150000.1.log",
		"Journal.2026-12-01T160000.log",
		"Journal.2026-13-01T170000.01.log",
		"Journal.made-up.01.log",
		"Status.json",
		"Cargo.json",
	} {
		f.Journal(name, header(clock(2026, 12, 1, 18, 0)))
	}
	if err := os.Mkdir(f.Path(journaltest.Name(clock(2026, 12, 2, 10, 0), 1)), 0o755); err != nil {
		t.Fatal(err)
	}

	_, files, err := open(f).folder()
	if err != nil {
		t.Fatalf("listing the folder: %v", err)
	}
	var got []string
	for _, file := range files {
		got = append(got, file.name)
	}
	if !slices.Equal(got, journals) {
		t.Errorf("listed %q, want %q", got, journals)
	}
	if bs := walk(t, open(f)); len(bs) != 2 {
		t.Errorf("read %d files, want the 2 journal files", len(bs))
	}
}

// FuzzFileName checks that reading a file name never panics, and that every
// name taken as a journal file's has the journal prefix and gives back the
// same time and part when written again.
func FuzzFileName(f *testing.F) {
	at := clock(2026, 12, 1, 23, 36).Add(54 * time.Second)
	for _, seed := range []string{
		journaltest.Name(at, 1),
		journaltest.Name(at, 12),
		journaltest.OldName(at, 1),
		journaltest.OldName(clock(2014, 12, 16, 0, 0), 2),
		"JournalBeta.2026-12-01T233654.01.log",
		"Journal.2026-02-30T233654.01.log",
		"Journal.2026-12-01T233654.001.log",
		"Journal.2026-12-01T233654.100.log",
		"Journal.261201233654..log",
		"Journal...log",
		"Status.json",
		"",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		ref, ok := parseName(name)
		if !ok {
			return
		}
		if !strings.HasPrefix(name, "Journal.") || !strings.HasSuffix(name, ".log") {
			t.Fatalf("%q was taken as a journal file", name)
		}
		if ref.Part < 0 {
			t.Fatalf("%q gave part %d", name, ref.Part)
		}
		again, ok := parseName(journaltest.Name(ref.NameTime, ref.Part))
		if !ok || again != ref {
			t.Fatalf("%q gave %v, and written again it gives %v, ok=%v", name, ref, again, ok)
		}
	})
}

// TestFileNames checks how single names are read.
func TestFileNames(t *testing.T) {
	at := clock(2026, 12, 1, 23, 36).Add(54 * time.Second)
	for name, want := range map[string]commander.FileRef{
		"Journal.2026-12-01T233654.01.log":  {NameTime: at, Part: 1},
		"Journal.261201233654.02.log":       {NameTime: at, Part: 2},
		"Journal.140101000000.01.log":       {NameTime: clock(2014, 1, 1, 0, 0), Part: 1},
		"Journal.2026-12-01T233654.100.log": {NameTime: at, Part: 100},
	} {
		if got, ok := parseName(name); !ok || got != want {
			t.Errorf("parseName(%q) = %v, %v; want %v", name, got, ok, want)
		}
	}
	for _, name := range []string{
		"Journal.2026-12-01T233654.001.log",
		"Journal.2026-12-01T233654.1.log",
		"Journal.2026-12-01 233654.01.log",
		"Journal.2026-12-01T23:36:54.01.log",
		"Journal.2026-12-32T233654.01.log",
		"Journal.2026-12-01T243654.01.log",
		"Journal.26120123365.01.log",
		"Journal.2026-12-01T233654.01.log.bak",
		"JournalBeta.2026-12-01T233654.01.log",
	} {
		if got, ok := parseName(name); ok {
			t.Errorf("parseName(%q) = %v, want no journal file", name, got)
		}
	}
}
