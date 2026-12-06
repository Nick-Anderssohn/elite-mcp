package journal

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestReadsWhileTheFileIsHeldOpen checks that a file is read while its
// writer holds it open for writing, as the game holds the newest journal.
func TestReadsWhileTheFileIsHeldOpen(t *testing.T) {
	t.Run("journal", func(t *testing.T) {
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 0), 1))
		file.Lines(header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
		r := open(f)

		b := one(t, r)
		if b.Unreadable || !b.Header.Known || b.Lines != 2 || b.Dropped != 0 {
			t.Errorf("first batch: unreadable=%v header known=%v lines=%d dropped=%d, want false true 2 0",
				b.Unreadable, b.Header.Known, b.Lines, b.Dropped)
		}
		if got := logins(b); !slices.Equal(got, []string{"Test Pilot"}) {
			t.Errorf("first batch logins = %q, want [Test Pilot]", got)
		}

		file.Line(login(clock(2026, 12, 1, 18, 2), "Made Up"))
		b = one(t, r)
		if got := logins(b); !slices.Equal(got, []string{"Made Up"}) || b.Lines != 1 {
			t.Errorf("second batch: logins %q in %d lines, want [Made Up] in 1", got, b.Lines)
		}
		if !b.Header.Known {
			t.Errorf("second batch of the file does not carry its header")
		}
	})

	t.Run("side_file", func(t *testing.T) {
		f := journaltest.New(t)
		f.WriteSide(journaltest.StatusFile, journaltest.Status{At: clock(2026, 12, 1, 18, 0), Balance: 1234}.Line())
		release := f.HoldOpen(journaltest.StatusFile)
		r := open(f)

		s, err := r.Status(t.Context())
		if err != nil || s.State != commander.SidePresent || s.Value.Balance != 1234 {
			t.Fatalf("Status of a held file = %+v, %v; want present with balance 1234", s, err)
		}

		// Rewritten in place while the writer still holds it.
		f.WriteSide(journaltest.StatusFile, journaltest.StatusClosed(clock(2026, 12, 1, 18, 5)))
		s, err = r.Status(t.Context())
		if err != nil || s.State != commander.SidePresent || s.At != clock(2026, 12, 1, 18, 5) || s.Value.HasBalance {
			t.Errorf("Status of the rewritten held file = %+v, %v; want the closed file", s, err)
		}
		release()
	})
}

// TestSplitLineIsHandedOverOnce checks that a line that reaches the file in
// two writes, with a read between them, is handed over once, whole.
func TestSplitLineIsHandedOverOnce(t *testing.T) {
	f := journaltest.New(t)
	file := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 0), 1))
	file.Line(header(clock(2026, 12, 1, 18, 0)))
	finish := file.SplitLine(login(clock(2026, 12, 1, 18, 1), "Test Pilot"), 25)
	r := open(f)

	b := one(t, r)
	if b.Lines != 1 || len(b.Events) != 0 || b.Dropped != 0 {
		t.Errorf("read with half a line written: lines=%d events=%d dropped=%d, want 1 0 0", b.Lines, len(b.Events), b.Dropped)
	}
	if bs := newer(t, r); len(bs) != 0 {
		t.Errorf("read again with the same half line: %d batches, want none", len(bs))
	}

	finish()
	b = one(t, r)
	if got := logins(b); !slices.Equal(got, []string{"Test Pilot"}) || b.Lines != 1 || b.Dropped != 0 {
		t.Errorf("read after the rest was written: logins %q, lines=%d dropped=%d, want [Test Pilot] 1 0", got, b.Lines, b.Dropped)
	}
	if bs := newer(t, r); len(bs) != 0 {
		t.Errorf("read once more: %d batches, want none: the line was handed over twice", len(bs))
	}
}

// TestListingSizeNeverDecidesARead checks that a file is read even when the
// folder listing says it is empty and was never written.
func TestListingSizeNeverDecidesARead(t *testing.T) {
	f := journaltest.New(t)
	file := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 0), 1))
	file.Lines(header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
	listings := 0
	stale := func(dir string) ([]fs.DirEntry, error) {
		listings++
		entries, err := os.ReadDir(dir)
		for i, e := range entries {
			entries[i] = staleEntry{e}
		}
		return entries, err
	}
	r := newReader(Options{Dir: f.Dir(), Wait: noWait}, noDefaultDir, stale)

	if got := logins(one(t, r)); !slices.Equal(got, []string{"Test Pilot"}) {
		t.Errorf("first read: logins %q, want [Test Pilot]", got)
	}
	file.Line(login(clock(2026, 12, 1, 18, 2), "Made Up"))
	if got := logins(one(t, r)); !slices.Equal(got, []string{"Made Up"}) {
		t.Errorf("read after a line was added: logins %q, want [Made Up]", got)
	}
	if listings != 2 {
		t.Errorf("the stale listing was used %d times, want 2", listings)
	}
}

// TestEmptyNewestFileGivesAnEmptyBatch checks the newest file the game has
// just started, before it writes a line: an empty batch with no header, not
// an error, and the file before it is still there to be read.
func TestEmptyNewestFileGivesAnEmptyBatch(t *testing.T) {
	f := journaltest.New(t)
	oldName := journaltest.Name(clock(2026, 12, 1, 10, 0), 1)
	f.Journal(oldName, header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
	newest := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 30), 1))
	r := open(f)

	b := one(t, r)
	want := commander.FileRef{NameTime: clock(2026, 12, 1, 10, 30), Part: 1}
	if b.File != want {
		t.Errorf("batch of file %v, want the newest, %v", b.File, want)
	}
	if b.Header.Known || b.Lines != 0 || len(b.Events) != 0 || b.Dropped != 0 || b.Unreadable {
		t.Errorf("batch of an empty file: %+v, want empty with no header", b)
	}

	prev, ok := older(t, r)
	if !ok || !slices.Equal(logins(prev), []string{"Test Pilot"}) {
		t.Errorf("Older after an empty newest file: ok=%v logins %q, want the file before it", ok, logins(prev))
	}

	newest.Line(header(clock(2026, 12, 1, 18, 31)))
	b = one(t, r)
	if b.File != want || !b.Header.Known || !b.Header.Started.Equal(clock(2026, 12, 1, 18, 31)) {
		t.Errorf("once the newest file has its first line: %+v, want its header", b)
	}
}

// TestContinuedPartIsAnOrdinaryBatch checks a file that continues a session
// after 500,000 lines: it starts with no login, and is a batch like any
// other, marked with its part number.
func TestContinuedPartIsAnOrdinaryBatch(t *testing.T) {
	f := journaltest.New(t)
	start := clock(2026, 12, 1, 10, 0)
	f.Journal(journaltest.Name(start, 1), header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
	f.Journal(journaltest.Name(clock(2026, 12, 2, 2, 0), 2),
		journaltest.Fileheader{At: clock(2026, 12, 2, 10, 0), Part: 2}.Line(),
		`{ "timestamp":"2026-12-02T10:00:01Z", "event":"Music", "MusicTrack":"Exploration" }`,
	)
	r := open(f)

	b := one(t, r)
	if b.File.Part != 2 || b.Header.Part != 2 || !b.Header.Known {
		t.Errorf("continued part: file part %d, header part %d, header known %v, want 2 2 true", b.File.Part, b.Header.Part, b.Header.Known)
	}
	if b.Lines != 2 || b.Dropped != 0 || len(b.Events) != 0 || b.Unreadable {
		t.Errorf("continued part: lines=%d dropped=%d events=%d unreadable=%v, want 2 0 0 false", b.Lines, b.Dropped, len(b.Events), b.Unreadable)
	}
	first, ok := older(t, r)
	if !ok || first.File.Part != 1 || !slices.Equal(logins(first), []string{"Test Pilot"}) {
		t.Errorf("Older after a continued part: ok=%v part %d logins %q, want part 1 with its login", ok, first.File.Part, logins(first))
	}
}

// TestLineEndsAndByteOrderMark checks that CR LF and LF are both line ends,
// and that a byte-order mark at the start of a file is stripped.
func TestLineEndsAndByteOrderMark(t *testing.T) {
	name := journaltest.Name(clock(2026, 12, 1, 10, 0), 1)
	lines := []string{header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot")}
	for _, tc := range []struct {
		name  string
		write func(*journaltest.File)
	}{
		{"cr_lf", func(file *journaltest.File) { file.Lines(lines...) }},
		{"lf", func(file *journaltest.File) {
			for _, l := range lines {
				file.Raw(l + "\n")
			}
		}},
		{"byte_order_mark", func(file *journaltest.File) {
			file.BOM()
			file.Lines(lines...)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			file := f.Start(name)
			tc.write(file)
			b := one(t, open(f))
			if !b.Header.Known || !b.Header.Started.Equal(clock(2026, 12, 1, 18, 0)) || b.Header.GameVersion != journaltest.DefaultGameVersion || b.Header.Part != 1 {
				t.Errorf("header = %+v, want the first line's", b.Header)
			}
			if got := logins(b); !slices.Equal(got, []string{"Test Pilot"}) || b.Lines != 2 || b.Dropped != 0 {
				t.Errorf("logins %q, lines=%d dropped=%d, want [Test Pilot] 2 0", got, b.Lines, b.Dropped)
			}
		})
	}
}

// TestBadLinesAndUnreadableFilesAreCounted checks that a line that cannot be
// decoded and a file that cannot be read are counted and skipped, and that
// nothing of a bad line is kept.
func TestBadLinesAndUnreadableFilesAreCounted(t *testing.T) {
	t.Run("bad_line", func(t *testing.T) {
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 0), 1))
		file.Line(header(clock(2026, 12, 1, 18, 0)))
		file.Line(login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
		file.NotJSON()
		file.Line(journaltest.Commander{Omit: []string{"Name"}}.Line())      // no name, which a Login needs
		file.Line(journaltest.Commander{Omit: []string{"timestamp"}}.Line()) // no time, which every event needs
		file.Line(`{ "timestamp":"2026-12-01T18:02:00Z" }`)                  // no event
		file.Line(login(clock(2026, 12, 1, 18, 3), "Made Up"))
		b := one(t, open(f))
		if got := logins(b); !slices.Equal(got, []string{"Test Pilot", "Made Up"}) {
			t.Errorf("logins %q, want the two good lines' in order", got)
		}
		if b.Lines != 7 || b.Dropped != 4 || b.Unreadable {
			t.Errorf("lines=%d dropped=%d unreadable=%v, want 7 4 false", b.Lines, b.Dropped, b.Unreadable)
		}
	})

	t.Run("bad_first_line", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(clock(2026, 12, 1, 10, 0), 1),
			journaltest.Fileheader{Omit: []string{"timestamp"}}.Line(),
			login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
		b := one(t, open(f))
		if b.Header.Known || b.Lines != 2 || b.Dropped != 1 || len(logins(b)) != 1 {
			t.Errorf("header known=%v lines=%d dropped=%d logins=%d, want false 2 1 1", b.Header.Known, b.Lines, b.Dropped, len(logins(b)))
		}
	})

	t.Run("unreadable_file", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(clock(2026, 12, 1, 10, 0), 1), header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
		f.Journal(journaltest.Name(clock(2026, 12, 3, 10, 0), 1), header(clock(2026, 12, 3, 18, 0)), login(clock(2026, 12, 3, 18, 1), "Made Up"))
		gone := journaltest.Name(clock(2026, 12, 2, 10, 0), 1)
		list := func(dir string) ([]fs.DirEntry, error) {
			entries, err := os.ReadDir(dir)
			return append(entries, ghostEntry{gone}), err
		}
		r := newReader(Options{Dir: f.Dir(), Wait: noWait}, noDefaultDir, list)
		bs := walk(t, r)
		if len(bs) != 3 {
			t.Fatalf("read %d files, want 3", len(bs))
		}
		if !bs[1].Unreadable || bs[1].File.NameTime != clock(2026, 12, 2, 10, 0) || len(bs[1].Events) != 0 || bs[1].Lines != 0 {
			t.Errorf("middle batch = %+v, want the unreadable file with nothing in it", bs[1])
		}
		if bs[0].Unreadable || bs[2].Unreadable || len(logins(bs[0])) != 1 || len(logins(bs[2])) != 1 {
			t.Errorf("the readable files around the unreadable one were not read whole")
		}
	})

	t.Run("content_is_not_kept", func(t *testing.T) {
		const marker = "MarkerValue7f3a"
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 0), 1))
		file.Line(header(clock(2026, 12, 1, 18, 0)))
		file.Line("not JSON " + marker)
		file.Line(journaltest.Commander{FID: marker, Omit: []string{"Name"}}.Line())
		file.Line(`{ "timestamp":"2026-12-01T18:02:00Z", "event":"ReceiveText", "From":"` + marker + `", "Message":"` + marker + `" }`)
		file.Line(`{ "timestamp":"2026-12-01T18:02:00Z", "event":"Commander", "Name":12, "FID":"` + marker + `" }`)
		r := open(f)
		bs := newer(t, r)
		prev, ok, err := r.Older(t.Context())
		printed := []string{fmt.Sprintf("%#v", bs), fmt.Sprintf("%+v", bs), fmt.Sprintf("%#v %v %v", prev, ok, err), fmt.Sprintf("%#v", *r)}
		for name, st := range r.files {
			printed = append(printed, fmt.Sprintf("%s %#v", name, *st))
		}
		for _, printed := range printed {
			if strings.Contains(printed, marker) {
				t.Errorf("content of a line that was not decoded was kept: %s", printed)
			}
		}
		if len(bs) != 1 || bs[0].Dropped != 3 || bs[0].Lines != 5 {
			t.Errorf("batches %+v, want one with 5 lines and 3 dropped", bs)
		}
	})
}

// TestNewerAfterARestartReturnsBothFiles checks Newer when the game was
// restarted between two calls: the rest of the old file, then the new one.
func TestNewerAfterARestartReturnsBothFiles(t *testing.T) {
	f := journaltest.New(t)
	oldName := journaltest.Name(clock(2026, 12, 1, 10, 0), 1)
	oldFile := f.Start(oldName)
	oldFile.Lines(header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
	r := open(f)
	if b := one(t, r); b.File.NameTime != clock(2026, 12, 1, 10, 0) {
		t.Fatalf("first read of file %v, want the only one", b.File)
	}

	oldFile.Line(`{ "timestamp":"2026-12-01T19:00:00Z", "event":"Shutdown" }`)
	oldFile.Line(login(clock(2026, 12, 1, 19, 0), "Old File"))
	oldFile.Close()
	f.Journal(journaltest.Name(clock(2026, 12, 1, 11, 30), 1), header(clock(2026, 12, 1, 19, 30)), login(clock(2026, 12, 1, 19, 31), "New File"))

	bs := newer(t, r)
	if len(bs) != 2 {
		t.Fatalf("Newer after a restart returned %d batches, want 2", len(bs))
	}
	if bs[0].File.NameTime != clock(2026, 12, 1, 10, 0) || !slices.Equal(logins(bs[0]), []string{"Old File"}) || bs[0].Lines != 2 {
		t.Errorf("first batch: file %v, logins %q, lines %d, want the rest of the old file", bs[0].File, logins(bs[0]), bs[0].Lines)
	}
	if bs[1].File.NameTime != clock(2026, 12, 1, 11, 30) || !slices.Equal(logins(bs[1]), []string{"New File"}) || !bs[1].Header.Known {
		t.Errorf("second batch: file %v, logins %q, want the new file from its start", bs[1].File, logins(bs[1]))
	}
	if bs := newer(t, r); len(bs) != 0 {
		t.Errorf("Newer with nothing new returned %d batches, want none", len(bs))
	}

	// Two restarts, and nothing added to the file read last: one batch for
	// each new file, and none for the old one.
	f.Journal(journaltest.Name(clock(2026, 12, 2, 10, 0), 1), header(clock(2026, 12, 2, 18, 0)))
	f.Start(journaltest.Name(clock(2026, 12, 3, 10, 0), 1))
	bs = newer(t, r)
	if got, want := refs(bs), []commander.FileRef{{NameTime: clock(2026, 12, 2, 10, 0), Part: 1}, {NameTime: clock(2026, 12, 3, 10, 0), Part: 1}}; !slices.Equal(got, want) {
		t.Errorf("Newer after two restarts read %v, want %v", got, want)
	}
}

// TestOlderWalksBackOneFileAtATime checks that Older hands over the file
// before the oldest handed over, one at a time, and then says there is none.
func TestOlderWalksBackOneFileAtATime(t *testing.T) {
	f := journaltest.New(t)
	days := []int{1, 2, 3}
	for _, d := range days {
		f.Journal(journaltest.Name(clock(2026, 12, d, 10, 0), 1), header(clock(2026, 12, d, 18, 0)), login(clock(2026, 12, d, 18, 1), fmt.Sprint("Pilot ", d)))
	}

	r := open(f)
	if b, ok := older(t, r); !ok || b.File.NameTime != clock(2026, 12, 3, 10, 0) {
		t.Errorf("Older before Newer read %v, ok=%v, want the newest file", b.File, ok)
	}
	if bs := newer(t, r); len(bs) != 0 {
		t.Errorf("Newer after Older read the newest: %d batches, want none", len(bs))
	}

	r = open(f)
	if b := one(t, r); !slices.Equal(logins(b), []string{"Pilot 3"}) {
		t.Errorf("Newer read %q, want the newest file", logins(b))
	}
	for _, d := range []int{2, 1} {
		b, ok := older(t, r)
		if !ok || b.File.NameTime != clock(2026, 12, d, 10, 0) || !slices.Equal(logins(b), []string{fmt.Sprint("Pilot ", d)}) {
			t.Errorf("Older read %v %q, ok=%v, want day %d", b.File, logins(b), ok, d)
		}
	}
	for range 2 {
		if b, ok := older(t, r); ok {
			t.Errorf("Older past the oldest file read %v, want none", b.File)
		}
	}
}

// TestNewerWhenTheCurrentFileIsGone checks Newer when the file it reads on
// from has left the folder: it hands over the files after it, and no batch
// for the file that went away.
func TestNewerWhenTheCurrentFileIsGone(t *testing.T) {
	for _, tc := range []struct {
		name      string
		olderToo  bool // Older has handed over the file before the current one
		wantAfter int  // batches Older still has after the new file
	}{
		{"no_other_file_handed_over", false, 1},
		{"an_older_file_handed_over", true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(clock(2026, 12, 1, 10, 0), 1), header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Pilot 1"))
			current := journaltest.Name(clock(2026, 12, 2, 10, 0), 1)
			f.Journal(current, header(clock(2026, 12, 2, 18, 0)), login(clock(2026, 12, 2, 18, 1), "Pilot 2"))
			r := open(f)
			if b := one(t, r); !slices.Equal(logins(b), []string{"Pilot 2"}) {
				t.Fatalf("Newer read %q, want the newest file", logins(b))
			}
			if tc.olderToo {
				if b, ok := older(t, r); !ok || !slices.Equal(logins(b), []string{"Pilot 1"}) {
					t.Fatalf("Older read %q, ok=%v, want the first file", logins(b), ok)
				}
			}

			if err := os.Remove(f.Path(current)); err != nil {
				t.Fatal(err)
			}
			f.Journal(journaltest.Name(clock(2026, 12, 3, 10, 0), 1), header(clock(2026, 12, 3, 18, 0)), login(clock(2026, 12, 3, 18, 1), "Pilot 3"))

			bs := newer(t, r)
			want := []commander.FileRef{{NameTime: clock(2026, 12, 3, 10, 0), Part: 1}}
			if got := refs(bs); !slices.Equal(got, want) {
				t.Fatalf("Newer after the current file went away read %v, want just the new file %v", got, want)
			}
			if bs[0].Unreadable || !slices.Equal(logins(bs[0]), []string{"Pilot 3"}) {
				t.Errorf("batch of the new file: unreadable=%v logins %q, want false [Pilot 3]", bs[0].Unreadable, logins(bs[0]))
			}
			if bs := newer(t, r); len(bs) != 0 {
				t.Errorf("Newer with nothing new returned %d batches, want none", len(bs))
			}
			after := 0
			for {
				b, ok := older(t, r)
				if !ok {
					break
				}
				if b.Unreadable || after > 5 {
					t.Fatalf("Older read %+v after the current file went away", b)
				}
				after++
			}
			if after != tc.wantAfter {
				t.Errorf("Older handed over %d more files, want %d", after, tc.wantAfter)
			}
		})
	}
}

// TestNewerWhenTheCurrentFileCannotBeRead checks Newer when the file it
// reads on from is still listed but cannot be opened: each call hands over
// an unreadable batch of that file, with its header, and the read position
// is kept, so that once the file can be read again only what was added
// since is handed over.
func TestNewerWhenTheCurrentFileCannotBeRead(t *testing.T) {
	f := journaltest.New(t)
	name := journaltest.Name(clock(2026, 12, 1, 10, 0), 1)
	ref := commander.FileRef{NameTime: clock(2026, 12, 1, 10, 0), Part: 1}
	f.Journal(name, header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
	away := f.Path(name + ".away") // not a journal file's name, so never listed as one
	hidden := false
	list := func(dir string) ([]fs.DirEntry, error) {
		entries, err := os.ReadDir(dir)
		if hidden {
			entries = append(entries, ghostEntry{name})
		}
		return entries, err
	}
	r := newReader(Options{Dir: f.Dir(), Wait: noWait}, noDefaultDir, list)
	if b := one(t, r); b.Unreadable || !slices.Equal(logins(b), []string{"Test Pilot"}) {
		t.Fatalf("first read: unreadable=%v logins %q, want false [Test Pilot]", b.Unreadable, logins(b))
	}

	if err := os.Rename(f.Path(name), away); err != nil {
		t.Fatal(err)
	}
	hidden = true
	for call := 1; call <= 2; call++ {
		b := one(t, r)
		if b.File != ref || !b.Unreadable || !b.Header.Known || b.Lines != 0 || len(b.Events) != 0 || b.Dropped != 0 {
			t.Errorf("call %d while the file cannot be read: %+v, want an unreadable batch of %v with its header and nothing else", call, b, ref)
		}
	}

	hidden = false
	if err := os.Rename(away, f.Path(name)); err != nil {
		t.Fatal(err)
	}
	w, err := os.OpenFile(f.Path(name), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = w.WriteString(login(clock(2026, 12, 1, 18, 5), "Made Up") + journaltest.CRLF)
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatal(err)
	}
	b := one(t, r)
	if b.File != ref || b.Unreadable || b.Lines != 1 || !slices.Equal(logins(b), []string{"Made Up"}) {
		t.Errorf("read once the file is back: %+v, want the one line added since", b)
	}
	if bs := newer(t, r); len(bs) != 0 {
		t.Errorf("Newer with nothing new returned %d batches, want none", len(bs))
	}
}
