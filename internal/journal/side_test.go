package journal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// waits is a Wait that records what it was asked and returns at once. Its
// on, when set, runs at each wait with the wait's number, counted from 1,
// so a test can change a side file between two tries.
type waits struct {
	asked []time.Duration
	on    func(n int)
}

func (w *waits) wait(ctx context.Context, d time.Duration) error {
	w.asked = append(w.asked, d)
	if w.on != nil {
		w.on(len(w.asked))
	}
	return ctx.Err()
}

// sideReader returns a Reader of a test's folder whose waits w records.
func sideReader(f *journaltest.Folder, w *waits) *Reader {
	return New(Options{Dir: f.Dir(), Wait: w.wait})
}

// status calls Status and fails the test on an error.
func status(t *testing.T, r *Reader) commander.SideFile[commander.Status] {
	t.Helper()
	s, err := r.Status(t.Context())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	return s
}

// fifties returns n waits of sideWait.
func fifties(n int) []time.Duration {
	return slices.Repeat([]time.Duration{50 * time.Millisecond}, n)
}

// TestSideFileRetry checks the one routine that reads a side file: an empty
// or half-written file is read again after a wait, ten times in all, and is
// then "not ready", which is not an error; every wait goes through
// Options.Wait and ends the read when the context ends. No test waits.
func TestSideFileRetry(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	whole := journaltest.Status{At: at, Balance: 1234}.Line()

	t.Run("empty_then_whole", func(t *testing.T) {
		f := journaltest.New(t)
		f.EmptySide(journaltest.StatusFile)
		w := &waits{on: func(n int) {
			if n == 2 {
				f.WriteSide(journaltest.StatusFile, whole)
			}
		}}
		s := status(t, sideReader(f, w))
		if s.State != commander.SidePresent || s.At != at || s.Value.Balance != 1234 {
			t.Errorf("Status = %+v, want present at %v with balance 1234", s, at)
		}
		if !slices.Equal(w.asked, fifties(2)) {
			t.Errorf("waits %v, want two of 50ms", w.asked)
		}
	})

	t.Run("never_whole", func(t *testing.T) {
		f := journaltest.New(t)
		f.EmptySide(journaltest.StatusFile)
		w := &waits{}
		s, err := sideReader(f, w).Status(t.Context())
		if err != nil || s.State != commander.SideNotReady {
			t.Errorf("Status = %+v, %v; want not ready and no error", s, err)
		}
		if !s.At.IsZero() || s.Value != (commander.Status{}) {
			t.Errorf("a file that was not ready gave a value: %+v", s)
		}
		if !slices.Equal(w.asked, fifties(9)) {
			t.Errorf("waits %v, want nine of 50ms between ten tries", w.asked)
		}
	})

	t.Run("half_written_then_whole", func(t *testing.T) {
		f := journaltest.New(t)
		f.HalfSide(journaltest.StatusFile, whole)
		w := &waits{on: func(int) { f.WriteSide(journaltest.StatusFile, whole) }}
		s := status(t, sideReader(f, w))
		if s.State != commander.SidePresent || s.Value.Balance != 1234 {
			t.Errorf("Status = %+v, want present with balance 1234", s)
		}
		if !slices.Equal(w.asked, fifties(1)) {
			t.Errorf("waits %v, want one of 50ms", w.asked)
		}
	})

	t.Run("removed_while_not_ready", func(t *testing.T) {
		f := journaltest.New(t)
		f.EmptySide(journaltest.StatusFile)
		w := &waits{on: func(int) { f.RemoveSide(journaltest.StatusFile) }}
		if s := status(t, sideReader(f, w)); s.State != commander.SideAbsent {
			t.Errorf("Status = %+v, want absent once the file is gone", s)
		}
	})

	t.Run("stops_at_the_deadline", func(t *testing.T) {
		f := journaltest.New(t)
		f.EmptySide(journaltest.StatusFile)

		// The context ends during the first wait: the read stops there.
		ctx, cancel := context.WithCancel(t.Context())
		w := &waits{on: func(int) { cancel() }}
		s, err := sideReader(f, w).Status(ctx)
		if !errors.Is(err, context.Canceled) || s != (commander.SideFile[commander.Status]{}) || len(w.asked) != 1 {
			t.Errorf("Status = %+v, %v after %d waits; want context.Canceled after 1", s, err, len(w.asked))
		}

		// The real wait, used when Options.Wait is nil, ends with the
		// context: here it is ended before the wait starts, so nothing
		// waits on the clock.
		ctx, cancel = context.WithCancel(t.Context())
		realReader := New(Options{Dir: f.Dir(), Wait: func(ctx context.Context, d time.Duration) error {
			cancel()
			return realWait(ctx, d)
		}})
		start := time.Now()
		if _, err := realReader.Status(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("Status with the real wait and an ended context = %v, want context.Canceled", err)
		}
		if took := time.Since(start); took >= sideWait {
			t.Errorf("the read took %v after its context ended, want under %v", took, sideWait)
		}

		// A Wait that ignores the context still cannot keep the read going.
		ctx, cancel = context.WithCancel(t.Context())
		deaf := New(Options{Dir: f.Dir(), Wait: func(context.Context, time.Duration) error { cancel(); return nil }})
		if _, err := deaf.Status(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("Status with a Wait that ignores the context = %v, want context.Canceled", err)
		}

		// A context that has ended before the call reads nothing.
		w = &waits{}
		if _, err := sideReader(f, w).Status(ctx); !errors.Is(err, context.Canceled) || len(w.asked) != 0 {
			t.Errorf("Status with an ended context = %v after %d waits, want context.Canceled and none", err, len(w.asked))
		}
	})

	t.Run("ten_tries_of_fifty_milliseconds", func(t *testing.T) {
		// The routine is generic: it is checked here with a type of its
		// own, and a decoder that counts the tries and never accepts.
		f := journaltest.New(t)
		f.WriteSide("Made.json", "{")
		tries := 0
		never := func([]byte) (time.Time, int, bool) { tries++; return time.Time{}, 0, false }
		w := &waits{}
		s, err := readSide(t.Context(), w.wait, f.Path("Made.json"), never)
		if err != nil || s.State != commander.SideNotReady {
			t.Errorf("readSide = %+v, %v; want not ready and no error", s, err)
		}
		if tries != 10 {
			t.Errorf("%d tries, want 10", tries)
		}
		if !slices.Equal(w.asked, fifties(9)) {
			t.Errorf("waits %v, want nine of 50ms", w.asked)
		}
		var total time.Duration
		for _, d := range w.asked {
			total += d
		}
		if total > 500*time.Millisecond {
			t.Errorf("the waits come to %v, more than half a second", total)
		}

		// The tenth try is a real one: a file made whole in the last wait
		// is read.
		tries = 0
		last := &waits{on: func(n int) {
			if n == 9 {
				f.WriteSide("Made.json", "7")
			}
		}}
		seven := func(data []byte) (time.Time, int, bool) {
			tries++
			return clock(2026, 12, 1, 18, 0), 7, string(data) == "7\r\n"
		}
		got, err := readSide(t.Context(), last.wait, f.Path("Made.json"), seven)
		if err != nil || got.State != commander.SidePresent || got.Value != 7 || tries != 10 {
			t.Errorf("readSide = %+v, %v after %d tries; want present with 7 on the tenth", got, err, tries)
		}
	})
}

// TestAbsentSideFileIsNormal checks that a side file that does not exist is
// SideAbsent, with no error and no wait, and that reading it needs only the
// folder: a folder with no journal file in it is not an error here.
func TestAbsentSideFileIsNormal(t *testing.T) {
	f := journaltest.New(t)
	w := &waits{}
	r := sideReader(f, w)
	if s := status(t, r); s.State != commander.SideAbsent || !s.At.IsZero() || s.Value != (commander.Status{}) {
		t.Errorf("Status of a folder with no journal and no Status.json = %+v, want absent", s)
	}
	f.Journal(journaltest.Name(clock(2026, 12, 1, 10, 0), 1), header(clock(2026, 12, 1, 18, 0)))
	one(t, r)
	if s := status(t, r); s.State != commander.SideAbsent {
		t.Errorf("Status of a journal folder with no Status.json = %+v, want absent", s)
	}
	if len(w.asked) != 0 {
		t.Errorf("an absent file was waited for: %v", w.asked)
	}
}

// TestStatusFile checks what is kept of Status.json: the balance and the
// legal state, each only when the file holds it, with the file's own time.
func TestStatusFile(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	for _, tc := range []struct {
		name    string
		content string
		want    commander.Status
	}{
		{"in_flight", journaltest.Status{At: at, Balance: 123456789, LegalState: "Wanted"}.Line(),
			commander.Status{Balance: 123456789, HasBalance: true, LegalState: "Wanted", HasLegalState: true}},
		{"after_the_game_closed", journaltest.StatusClosed(at), commander.Status{}},
		{"balance_of_zero", `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Status", "Flags":0, "Balance":0 }`,
			commander.Status{HasBalance: true}},
		{"balance_without_a_legal_state", journaltest.Status{At: at, Balance: 5, Omit: []string{"LegalState"}}.Line(),
			commander.Status{Balance: 5, HasBalance: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.WriteSide(journaltest.StatusFile, tc.content)
			w := &waits{}
			s := status(t, sideReader(f, w))
			if s.State != commander.SidePresent || s.At != at || s.Value != tc.want {
				t.Errorf("Status = %+v, want present at %v with %+v", s, at, tc.want)
			}
			if len(w.asked) != 0 {
				t.Errorf("a whole file was waited for: %v", w.asked)
			}
		})
	}

	t.Run("no_timestamp_is_not_ready", func(t *testing.T) {
		f := journaltest.New(t)
		f.WriteSide(journaltest.StatusFile, journaltest.Status{Omit: []string{"timestamp"}}.Line())
		if s := status(t, sideReader(f, &waits{})); s.State != commander.SideNotReady {
			t.Errorf("Status of a file with no timestamp = %+v, want not ready", s)
		}
	})
}

// TestStatusFolderErrors checks that Status returns the folder's problem as
// the same typed error as the journal reads, when the folder cannot be
// used.
func TestStatusFolderErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Status.json")
	if err := os.WriteFile(file, []byte(journaltest.StatusClosed(time.Time{})), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		r       *Reader
		problem commander.FolderProblem
	}{
		"missing":      {New(Options{Dir: filepath.Join(t.TempDir(), "Elite Dangerous"), Wait: noWait}), commander.FolderMissing},
		"not_a_folder": {New(Options{Dir: file, Wait: noWait}), commander.FolderNotAFolder},
		"not_given":    {newReader(Options{Wait: noWait}, noDefaultDir, os.ReadDir), commander.FolderNotGiven},
	} {
		t.Run(name, func(t *testing.T) {
			s, err := tc.r.Status(t.Context())
			var fe *commander.FolderError
			if !errors.As(err, &fe) || fe.Problem != tc.problem {
				t.Errorf("Status = %v, want a *commander.FolderError with problem %q", err, tc.problem)
			}
			if s != (commander.SideFile[commander.Status]{}) {
				t.Errorf("Status with a folder error gave %+v", s)
			}
		})
	}
}

// FuzzStatusFile checks that no content of Status.json, however malformed,
// makes its decoding panic, and that a value is kept only when it was
// given.
func FuzzStatusFile(f *testing.F) {
	whole := journaltest.Status{}.Line()
	for _, seed := range []string{
		whole,
		whole + journaltest.CRLF,
		whole[:len(whole)/2],
		journaltest.StatusClosed(time.Time{}),
		journaltest.Status{Omit: []string{"Balance", "LegalState"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Status", "Balance":1.5 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Status", "Balance":null, "LegalState":7 }`,
		journaltest.NotJSON,
		`{}`, `[]`, `null`, ``,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		_, s, ok := decodeStatus(data)
		if !ok && s != (commander.Status{}) {
			t.Fatalf("content that did not decode gave %+v", s)
		}
		if (!s.HasBalance && s.Balance != 0) || (!s.HasLegalState && s.LegalState != "") {
			t.Fatalf("a value not given was kept: %+v", s)
		}
	})
}
