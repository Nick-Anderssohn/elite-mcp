package journal

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestFolderErrors checks that each problem a journal folder can have is
// its own typed error, from both Newer and Older, and that the error's text
// does not show the path.
func TestFolderErrors(t *testing.T) {
	errDenied := errors.New("access is denied")
	for _, tc := range []struct {
		name    string
		problem commander.FolderProblem
		reader  func(t *testing.T) (r *Reader, path string)
	}{
		{"missing", commander.FolderMissing, func(t *testing.T) (*Reader, string) {
			dir := filepath.Join(t.TempDir(), "Elite Dangerous")
			return New(Options{Dir: dir}), dir
		}},
		{"not_a_folder", commander.FolderNotAFolder, func(t *testing.T) (*Reader, string) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(clock(2026, 12, 1, 10, 0), 1), header(clock(2026, 12, 1, 18, 0)))
			path := f.Path(journaltest.Name(clock(2026, 12, 1, 10, 0), 1))
			return New(Options{Dir: path}), path
		}},
		{"unreadable", commander.FolderUnreadable, func(t *testing.T) (*Reader, string) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(clock(2026, 12, 1, 10, 0), 1), header(clock(2026, 12, 1, 18, 0)))
			denied := func(dir string) ([]fs.DirEntry, error) {
				return nil, &fs.PathError{Op: "open", Path: dir, Err: errDenied}
			}
			return newReader(Options{Dir: f.Dir()}, noDefaultDir, denied), f.Dir()
		}},
		{"empty", commander.FolderEmpty, func(t *testing.T) (*Reader, string) {
			f := journaltest.New(t)
			f.WriteSide("Status.json", `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Status", "Flags":0 }`)
			f.Journal("JournalBeta.2026-12-01T100000.01.log", header(clock(2026, 12, 1, 18, 0)))
			return open(f), f.Dir()
		}},
		{"settings_folder", commander.FolderIsSettings, func(t *testing.T) (*Reader, string) {
			f := journaltest.New(t)
			if err := os.Mkdir(f.Path("Options"), 0o755); err != nil {
				t.Fatal(err)
			}
			f.WriteSide("AppConfig.xml", "<AppConfig/>")
			return open(f), f.Dir()
		}},
		{"not_given", commander.FolderNotGiven, func(t *testing.T) (*Reader, string) {
			return newReader(Options{}, noDefaultDir, os.ReadDir), ""
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, path := tc.reader(t)
			_, newerErr := r.Newer(t.Context())
			_, ok, olderErr := r.Older(t.Context())
			if ok {
				t.Errorf("Older handed over a file from a folder that cannot be used")
			}
			for method, err := range map[string]error{"Newer": newerErr, "Older": olderErr} {
				var fe *commander.FolderError
				if !errors.As(err, &fe) {
					t.Fatalf("%s returned %v, want a *commander.FolderError", method, err)
				}
				if fe.Problem != tc.problem {
					t.Errorf("%s: problem %q, want %q", method, fe.Problem, tc.problem)
				}
				if fe.Path != path {
					t.Errorf("%s: the error's Path is %q, want the folder's, %q, for the log", method, fe.Path, path)
				}
				if path != "" && strings.Contains(err.Error(), path) {
					t.Errorf("%s: the error's text %q shows the path", method, err.Error())
				}
			}
		})
	}
}

// TestNothingIsReadBeforeTheFirstCall checks that New neither lists nor
// looks for the folder: a Reader of a folder that does not exist yet reads
// it once it does.
func TestNothingIsReadBeforeTheFirstCall(t *testing.T) {
	defaults, listings := 0, 0
	countDefault := func() (string, error) { defaults++; return noDefaultDir() }
	countList := func(dir string) ([]fs.DirEntry, error) { listings++; return os.ReadDir(dir) }

	dir := filepath.Join(t.TempDir(), "Elite Dangerous")
	r := newReader(Options{Dir: dir}, countDefault, countList)
	unset := newReader(Options{}, countDefault, countList)
	if defaults != 0 || listings != 0 {
		t.Fatalf("making a Reader asked for the default folder %d times and listed %d times, want 0 and 0", defaults, listings)
	}

	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, journaltest.Name(clock(2026, 12, 1, 10, 0), 1)),
		[]byte(header(clock(2026, 12, 1, 18, 0))+journaltest.CRLF+login(clock(2026, 12, 1, 18, 1), "Test Pilot")+journaltest.CRLF), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := logins(one(t, r)); !slices.Equal(got, []string{"Test Pilot"}) {
		t.Errorf("first call read %q, want [Test Pilot]", got)
	}
	if listings != 1 || defaults != 0 {
		t.Errorf("after the first call: %d listings and %d asks for the default folder, want 1 and 0", listings, defaults)
	}
	if _, err := unset.Newer(t.Context()); err == nil || defaults != 1 {
		t.Errorf("a Reader with no folder asked for the default %d times on its first call, err %v; want once, and an error", defaults, err)
	}
}

// TestNeverWritesToTheFolder checks that a full read leaves the folder the
// same, byte for byte: no file made, changed, moved or removed.
func TestNeverWritesToTheFolder(t *testing.T) {
	f := journaltest.New(t)
	f.Journal(journaltest.OldName(clock(2021, 6, 1, 10, 0), 1), header(clock(2021, 6, 1, 17, 0)), login(clock(2021, 6, 1, 17, 1), "Test Pilot"))
	f.Journal(journaltest.Name(clock(2026, 12, 1, 10, 0), 1), header(clock(2026, 12, 1, 18, 0)), login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
	file := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 40), 1))
	file.BOM()
	file.Line(header(clock(2026, 12, 1, 18, 40)))
	file.NotJSON()
	file.SplitLine(login(clock(2026, 12, 1, 18, 41), "Test Pilot"), 30)
	// Closed before the snapshot: Windows moves the time of a file held open
	// for writing some time after the write, which would read as a change.
	file.Close()
	f.WriteSide("Status.json", `{ "timestamp":"2026-12-01T18:40:00Z", "event":"Status", "Flags":0 }`)
	before := snapshot(t, f.Dir())

	r := open(f)
	if bs := walk(t, r); len(bs) != 3 {
		t.Fatalf("read %d files, want 3", len(bs))
	}
	newer(t, r)
	if s, err := r.Status(t.Context()); err != nil || s.State != commander.SidePresent {
		t.Fatalf("Status = %+v, %v; want present", s, err)
	}

	after := snapshot(t, f.Dir())
	if len(after) != len(before) {
		t.Errorf("the folder held %d entries before the read and %d after", len(before), len(after))
	}
	for name, was := range before {
		if now, ok := after[name]; !ok || now != was {
			t.Errorf("%s changed in the read", name)
		}
	}
}

// entry is what a snapshot keeps of one file.
type entry struct {
	content string
	mode    fs.FileMode
	modTime int64
}

// snapshot returns every entry of a folder with its content, mode and time.
func snapshot(t *testing.T, dir string) map[string]entry {
	t.Helper()
	out := map[string]entry{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		e := entry{mode: info.Mode(), modTime: info.ModTime().UnixNano()}
		if !d.IsDir() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			e.content = string(data)
		}
		out[path] = e
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot of the folder: %v", err)
	}
	return out
}

// TestNoHandleOutlivesARead checks that once a read has returned, the
// Reader holds no file open: each file it read can be removed, which
// Windows refuses for a file that is open.
func TestNoHandleOutlivesARead(t *testing.T) {
	f := journaltest.New(t)
	names := []string{
		journaltest.Name(clock(2026, 12, 1, 10, 0), 1),
		// Within the hour of the first, so that ordering reads first lines.
		journaltest.Name(clock(2026, 12, 1, 10, 30), 1),
		journaltest.Name(clock(2026, 12, 1, 10, 50), 1),
	}
	for i, name := range names {
		f.Journal(name, header(clock(2026, 12, 1, 18, 10*i)), login(clock(2026, 12, 1, 18, 10*i+1), "Test Pilot"))
	}
	r := open(f)

	one(t, r)
	if err := os.Remove(f.Path(names[2])); err != nil {
		t.Errorf("removing the file Newer read: %v", err)
	}
	if _, ok := older(t, r); !ok {
		t.Fatalf("Older found no file")
	}
	for _, name := range names[:2] {
		if err := os.Remove(f.Path(name)); err != nil {
			t.Errorf("removing a file after Older: %v", err)
		}
	}

	// A side file, read whole and after a retry.
	f.EmptySide(journaltest.StatusFile)
	w := &waits{on: func(int) { f.WriteSide(journaltest.StatusFile, journaltest.StatusClosed(time.Time{})) }}
	if s, err := sideReader(f, w).Status(t.Context()); err != nil || s.State != commander.SidePresent {
		t.Fatalf("Status = %+v, %v; want present", s, err)
	}
	if err := os.Remove(f.Path(journaltest.StatusFile)); err != nil {
		t.Errorf("removing the side file after Status: %v", err)
	}
}
