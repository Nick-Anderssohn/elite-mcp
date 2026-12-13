package journal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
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

// TestSideFileRetry checks the one routine that reads a side file: an empty,
// half-written or otherwise not whole file is read again after a wait, ten
// times in all, and is then "not ready", which is not an error; every wait
// goes through Options.Wait and ends the read when the context ends. No test
// waits.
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
		// own, and a decoder that never accepts. The content "{" is not
		// whole, so the routine reads it again without asking the decoder:
		// a try comes before each wait and one after the last, which the
		// second half shows is a real read.
		f := journaltest.New(t)
		f.WriteSide("Made.json", "{")
		decoded := 0
		never := func([]byte) (time.Time, int, bool) { decoded++; return time.Time{}, 0, false }
		w := &waits{}
		s, err := readSide(t.Context(), w.wait, f.Path("Made.json"), never)
		if err != nil || s.State != commander.SideNotReady {
			t.Errorf("readSide = %+v, %v; want not ready and no error", s, err)
		}
		if tries := len(w.asked) + 1; tries != 10 {
			t.Errorf("%d tries, want 10", tries)
		}
		if decoded != 0 {
			t.Errorf("content that is not whole was decoded %d times, want none", decoded)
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
		last := &waits{on: func(n int) {
			if n == 9 {
				f.WriteSide("Made.json", "7")
			}
		}}
		decoded = 0
		seven := func(data []byte) (time.Time, int, bool) {
			decoded++
			return clock(2026, 12, 1, 18, 0), 7, string(data) == "7\r\n"
		}
		got, err := readSide(t.Context(), last.wait, f.Path("Made.json"), seven)
		if err != nil || got.State != commander.SidePresent || got.Value != 7 || decoded != 1 || len(last.asked) != 9 {
			t.Errorf("readSide = %+v, %v after %d waits and %d decodings; want present with 7 on the tenth try, decoded once",
				got, err, len(last.asked), decoded)
		}
	})
}

// sideCase is one side file as TestSideFileUnusable reads it: its name, a
// whole content its decoder accepts, whole contents its decoder refuses, and
// a read through the Reader's method that reports the state and whether the
// file gave nothing, no time and a zero value.
type sideCase struct {
	name    string
	whole   string
	refused map[string]string
	read    func(r *Reader, ctx context.Context) (state commander.SideState, empty bool, err error)
}

// sideCases are the five side files, by the Reader's method that reads each.
func sideCases() map[string]sideCase {
	return map[string]sideCase{
		"Status": {journaltest.StatusFile, journaltest.Status{}.Line(), map[string]string{
			"no timestamp":       journaltest.Status{Omit: []string{"timestamp"}}.Line(),
			"a balance as text":  `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Status", "Balance":"5" }`,
			"an empty object":    `{}`,
			"a list":             `[]`,
			"null":               `null`,
			"a number":           `7`,
			"a timestamp a word": `{ "timestamp":"soon", "event":"Status" }`,
		}, func(r *Reader, ctx context.Context) (commander.SideState, bool, error) {
			s, err := r.Status(ctx)
			return s.State, s.At.IsZero() && s.Value == (commander.Status{}), err
		}},
		"ModulePower": {journaltest.ModulesInfoFile, journaltest.ModulesInfo{}.Content(), map[string]string{
			"no list":         journaltest.ModulesInfo{Omit: []string{"Modules"}}.Content(),
			"power as text":   `{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ { "Slot":"MainEngines", "Item":"int_engine_size3_class5", "Power":"2.88" } ] }`,
			"a module null":   `{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ null ] }`,
			"an empty object": `{}`,
		}, func(r *Reader, ctx context.Context) (commander.SideState, bool, error) {
			s, err := r.ModulePower(ctx)
			return s.State, s.At.IsZero() && s.Value.Modules == nil, err
		}},
		"Route": {journaltest.NavRouteFile, journaltest.NavRoute{}.Content(), map[string]string{
			"no event":        journaltest.NavRoute{Omit: []string{"event"}}.Content(),
			"two coordinates": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRoute", "Route":[ { "StarSystem":"Sol", "SystemAddress":1, "StarPos":[0,0], "StarClass":"G" } ] }`,
			"an empty object": `{}`,
		}, func(r *Reader, ctx context.Context) (commander.SideState, bool, error) {
			s, err := r.Route(ctx)
			return s.State, s.At.IsZero() && s.Value.Event == "" && s.Value.Stops == nil, err
		}},
		"Cargo": {journaltest.CargoFile, journaltest.Cargo{}.Content(), map[string]string{
			"no list":         journaltest.Cargo{Omit: []string{"Inventory"}}.Content(),
			"stolen as text":  journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "gold", Count: 1, Stolen: "1"}}}.Content(),
			"an empty object": `{}`,
		}, func(r *Reader, ctx context.Context) (commander.SideState, bool, error) {
			s, err := r.Cargo(ctx)
			return s.State, s.At.IsZero() && !s.Value.Vessel.Given && !s.Value.Count.Given && s.Value.Inventory == nil, err
		}},
		"Market": {journaltest.MarketFile, journaltest.Market{}.Content(), map[string]string{
			"no timestamp":       journaltest.Market{Omit: []string{"timestamp"}}.Content(),
			"no list":            journaltest.Market{Omit: []string{"Items"}}.Content(),
			"an item no name":    journaltest.Market{Items: []journaltest.MarketItem{{Name: "$gold_name;", Omit: []string{"Name"}}}}.Content(),
			"a price as text":    journaltest.Market{Items: []journaltest.MarketItem{{Name: "$gold_name;", BuyPrice: "9000"}}}.Content(),
			"a market id a word": journaltest.Market{MarketID: "here"}.Content(),
			"an empty object":    `{}`,
		}, func(r *Reader, ctx context.Context) (commander.SideState, bool, error) {
			s, err := r.Market(ctx)
			return s.State, s.At.IsZero() && reflect.DeepEqual(s.Value, commander.MarketFile{}), err
		}},
	}
}

// TestSideFileUnusable checks the routine's third outcome, for each of the
// five side files: a file that is whole, one well-formed JSON value, and that
// its decoder refuses is unusable at once, with no wait and no further try,
// and gives nothing; a file that is not whole is still read ten times and is
// then not ready; and the next call reads the file anew. No test waits.
func TestSideFileUnusable(t *testing.T) {
	cases := sideCases()
	for _, method := range []string{"Status", "ModulePower", "Route", "Cargo", "Market"} {
		c := cases[method]
		t.Run(method, func(t *testing.T) {
			for name, content := range c.refused {
				f := journaltest.New(t)
				f.WriteSide(c.name, content)
				w := &waits{}
				state, empty, err := c.read(sideReader(f, w), t.Context())
				if err != nil || state != commander.SideUnusable || !empty || len(w.asked) != 0 {
					t.Errorf("%s: state %v, nothing given %v, error %v, after waits %v; want unusable at once, giving nothing, no error",
						name, state, empty, err, w.asked)
				}
			}
		})
	}

	t.Run("not_whole_is_read_again", func(t *testing.T) {
		for _, method := range []string{"Status", "ModulePower", "Route", "Cargo", "Market"} {
			c := cases[method]
			for name, write := range map[string]func(f *journaltest.Folder){
				"half written": func(f *journaltest.Folder) { f.HalfSide(c.name, c.whole) },
				"two values":   func(f *journaltest.Folder) { f.WriteSide(c.name, c.whole+journaltest.CRLF+c.whole) },
				"only spaces":  func(f *journaltest.Folder) { f.WriteSide(c.name, "   ") },
				"not JSON":     func(f *journaltest.Folder) { f.WriteSide(c.name, journaltest.NotJSON) },
			} {
				f := journaltest.New(t)
				write(f)
				w := &waits{}
				state, empty, err := c.read(sideReader(f, w), t.Context())
				if err != nil || state != commander.SideNotReady || !empty || !slices.Equal(w.asked, fifties(9)) {
					t.Errorf("%s, %s: state %v, nothing given %v, error %v, after waits %v; want not ready after nine waits of 50ms",
						method, name, state, empty, err, w.asked)
				}
			}
		}
	})

	t.Run("read_anew_by_the_next_call", func(t *testing.T) {
		for _, method := range []string{"Status", "ModulePower", "Route", "Cargo", "Market"} {
			c := cases[method]
			f := journaltest.New(t)
			w := &waits{}
			r := sideReader(f, w)
			f.WriteSide(c.name, `{}`)
			if state, _, err := c.read(r, t.Context()); err != nil || state != commander.SideUnusable {
				t.Errorf("%s: first call = %v, %v; want unusable", method, state, err)
			}
			f.WriteSide(c.name, c.whole)
			if state, _, err := c.read(r, t.Context()); err != nil || state != commander.SidePresent {
				t.Errorf("%s: a call after the file was written again = %v, %v; want present", method, state, err)
			}
			f.WriteSide(c.name, `{}`)
			if state, empty, err := c.read(r, t.Context()); err != nil || state != commander.SideUnusable || !empty {
				t.Errorf("%s: a call after the file was refused again = %v, %v; want unusable, giving nothing", method, state, err)
			}
			if len(w.asked) != 0 {
				t.Errorf("%s: whole files were waited for: %v", method, w.asked)
			}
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

	t.Run("no_timestamp_is_unusable", func(t *testing.T) {
		f := journaltest.New(t)
		f.WriteSide(journaltest.StatusFile, journaltest.Status{Omit: []string{"timestamp"}}.Line())
		w := &waits{}
		if s := status(t, sideReader(f, w)); s != (commander.SideFile[commander.Status]{State: commander.SideUnusable}) || len(w.asked) != 0 {
			t.Errorf("Status of a file with no timestamp = %+v after waits %v, want unusable at once", s, w.asked)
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

// TestModulesInfoFile checks what is kept of ModulesInfo.json: each
// module's slot, code, power and priority, in the file's order, with the
// file's own time; a module's power and priority may each be absent, and a
// whole file that lacks what is required is unusable.
func TestModulesInfoFile(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)

	t.Run("modules", func(t *testing.T) {
		f := journaltest.New(t)
		f.WriteSide(journaltest.ModulesInfoFile, journaltest.ModulesInfo{At: at, Modules: []journaltest.ModuleDraw{
			{Slot: "MainEngines", Item: "int_engine_size3_class5", Power: 2.88},
			{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium", Power: 0.6, Priority: 2},
			{Slot: "Slot01_Size2", Item: "int_cargorack_size2_class1", Power: 0, Omit: []string{"Priority"}},
		}}.Content())
		w := &waits{}
		got, err := sideReader(f, w).ModulePower(t.Context())
		if err != nil {
			t.Fatalf("ModulePower: %v", err)
		}
		want := commander.ModulePower{Modules: []commander.ModuleDraw{
			{Slot: "MainEngines", Item: "int_engine_size3_class5", Power: commander.Some(2.88), Priority: commander.Some(0)},
			{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium", Power: commander.Some(0.6), Priority: commander.Some(2)},
			{Slot: "Slot01_Size2", Item: "int_cargorack_size2_class1", Power: commander.Some(0.0)},
		}}
		if got.State != commander.SidePresent || got.At != at || !reflect.DeepEqual(got.Value, want) {
			t.Errorf("ModulePower = %+v, want present at %v with %+v", got, at, want)
		}
		if len(w.asked) != 0 {
			t.Errorf("a whole file was waited for: %v", w.asked)
		}
	})

	t.Run("no_module", func(t *testing.T) {
		_, got, ok := decodeModulesInfo([]byte(journaltest.ModulesInfo{Modules: []journaltest.ModuleDraw{}}.Content()))
		if !ok || got.Modules == nil || len(got.Modules) != 0 {
			t.Errorf("a file with an empty list = %+v, %v; want an empty list", got, ok)
		}
	})

	t.Run("a_module_with_no_power", func(t *testing.T) {
		// The game leaves Power out for some modules, as it has been seen to
		// for reinforcement packages, which then have no Priority either.
		// Such a module has no figure, and the file is read; a null counts
		// as absent.
		f := journaltest.New(t)
		f.WriteSide(journaltest.ModulesInfoFile, journaltest.ModulesInfo{At: at, Modules: []journaltest.ModuleDraw{
			{Slot: "MainEngines", Item: "int_engine_size3_class5", Power: 2.88},
			{Slot: "Slot03_Size4", Item: "int_hullreinforcement_size4_class2", Omit: []string{"Power", "Priority"}},
			{Slot: "Slot04_Size2", Item: "int_modulereinforcement_size2_class2", Omit: []string{"Power"}, Priority: 1},
		}}.Content())
		w := &waits{}
		got, err := sideReader(f, w).ModulePower(t.Context())
		if err != nil {
			t.Fatalf("ModulePower: %v", err)
		}
		want := commander.ModulePower{Modules: []commander.ModuleDraw{
			{Slot: "MainEngines", Item: "int_engine_size3_class5", Power: commander.Some(2.88), Priority: commander.Some(0)},
			{Slot: "Slot03_Size4", Item: "int_hullreinforcement_size4_class2"},
			{Slot: "Slot04_Size2", Item: "int_modulereinforcement_size2_class2", Priority: commander.Some(1)},
		}}
		if got.State != commander.SidePresent || got.At != at || !reflect.DeepEqual(got.Value, want) {
			t.Errorf("ModulePower = %+v, want present at %v with %+v", got, at, want)
		}
		if len(w.asked) != 0 {
			t.Errorf("a whole file was waited for: %v", w.asked)
		}

		_, null, ok := decodeModulesInfo([]byte(`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ { "Slot":"MainEngines", "Item":"int_engine_size3_class5", "Power":null, "Priority":null } ] }`))
		if wantNull := []commander.ModuleDraw{{Slot: "MainEngines", Item: "int_engine_size3_class5"}}; !ok || !reflect.DeepEqual(null.Modules, wantNull) {
			t.Errorf("a module whose Power is null = %+v, %v; want read with no figure", null, ok)
		}

		// A file whose every module lacks a figure is still read.
		_, none, ok := decodeModulesInfo([]byte(journaltest.ModulesInfo{Modules: []journaltest.ModuleDraw{
			{Slot: "Slot03_Size4", Item: "int_hullreinforcement_size4_class2", Omit: []string{"Power", "Priority"}},
		}}.Content()))
		if !ok || len(none.Modules) != 1 || none.Modules[0].Power.Given {
			t.Errorf("a file with no figure at all = %+v, %v; want read, its module with no figure", none, ok)
		}
	})

	t.Run("lacking_what_is_required_is_unusable", func(t *testing.T) {
		for name, content := range map[string]string{
			"no timestamp":     journaltest.ModulesInfo{Omit: []string{"timestamp"}}.Content(),
			"no list":          journaltest.ModulesInfo{Omit: []string{"Modules"}}.Content(),
			"a module no slot": journaltest.ModulesInfo{Modules: []journaltest.ModuleDraw{{Item: "int_engine_size3_class5", Power: 1, Omit: []string{"Slot"}}}}.Content(),
			"a module no code": journaltest.ModulesInfo{Modules: []journaltest.ModuleDraw{{Slot: "MainEngines", Power: 1, Omit: []string{"Item"}}}}.Content(),
			"power as text":    `{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ { "Slot":"MainEngines", "Item":"int_engine_size3_class5", "Power":"2.88" } ] }`,
		} {
			f := journaltest.New(t)
			f.WriteSide(journaltest.ModulesInfoFile, content)
			w := &waits{}
			s, err := sideReader(f, w).ModulePower(t.Context())
			if err != nil || s.State != commander.SideUnusable || !s.At.IsZero() || s.Value.Modules != nil || len(w.asked) != 0 {
				t.Errorf("%s: ModulePower = %+v, %v after waits %v; want unusable at once and no error", name, s, err, w.asked)
			}
		}
	})
}

// TestRouteFile checks what is kept of NavRoute.json: the file's event, and
// each stop's system, address, coordinates and star class in the route's
// order, with the file's own time; and a cleared route, which the game
// writes with an empty list.
func TestRouteFile(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)

	t.Run("route", func(t *testing.T) {
		f := journaltest.New(t)
		f.WriteSide(journaltest.NavRouteFile, journaltest.NavRoute{At: at}.Content())
		w := &waits{}
		got, err := sideReader(f, w).Route(t.Context())
		if err != nil {
			t.Fatalf("Route: %v", err)
		}
		want := commander.Route{Event: "NavRoute", Stops: []commander.RouteStop{
			{System: "Sol", Address: journaltest.DefaultSystemAddress, Pos: [3]float64{0, 0, 0}, StarClass: "G"},
			{System: "Alpha Centauri", Address: journaltest.DefaultSystemAddress + 1, Pos: [3]float64{3.03125, -0.09375, 3.15625}, StarClass: "G"},
			{System: "Barnard's Star", Address: journaltest.DefaultSystemAddress + 2, Pos: [3]float64{-3.03125, 1.375, 4.9375}, StarClass: "M"},
		}}
		if got.State != commander.SidePresent || got.At != at || !reflect.DeepEqual(got.Value, want) {
			t.Errorf("Route = %+v, want present at %v with %+v", got, at, want)
		}
		if len(w.asked) != 0 {
			t.Errorf("a whole file was waited for: %v", w.asked)
		}
	})

	t.Run("cleared", func(t *testing.T) {
		f := journaltest.New(t)
		f.WriteSide(journaltest.NavRouteFile, journaltest.NavRouteClear(at))
		got, err := sideReader(f, &waits{}).Route(t.Context())
		if err != nil {
			t.Fatalf("Route: %v", err)
		}
		if got.State != commander.SidePresent || got.At != at || got.Value.Event != commander.RouteClearEvent || len(got.Value.Stops) != 0 {
			t.Errorf("Route of a cleared route = %+v, want present at %v, cleared, with no stop", got, at)
		}
		// A cleared route whose file leaves the list out is cleared too.
		_, cleared, ok := decodeNavRoute([]byte(`{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRouteClear" }`))
		if !ok || cleared.Event != commander.RouteClearEvent || len(cleared.Stops) != 0 {
			t.Errorf("a cleared route with no list = %+v, %v; want cleared", cleared, ok)
		}
	})

	t.Run("lacking_what_is_required_is_unusable", func(t *testing.T) {
		stop := func(omit ...string) []journaltest.RouteStop {
			s := journaltest.DefaultRoute[0]
			s.Omit = omit
			return []journaltest.RouteStop{s}
		}
		for name, content := range map[string]string{
			"no timestamp":       journaltest.NavRoute{Omit: []string{"timestamp"}}.Content(),
			"no event":           journaltest.NavRoute{Omit: []string{"event"}}.Content(),
			"an empty event":     `{ "timestamp":"2026-12-01T18:00:00Z", "event":"", "Route":[ ] }`,
			"no list":            journaltest.NavRoute{Omit: []string{"Route"}}.Content(),
			"a stop no system":   journaltest.NavRoute{Route: stop("StarSystem")}.Content(),
			"a stop no address":  journaltest.NavRoute{Route: stop("SystemAddress")}.Content(),
			"a stop no position": journaltest.NavRoute{Route: stop("StarPos")}.Content(),
			"a stop no class":    journaltest.NavRoute{Route: stop("StarClass")}.Content(),
			"two coordinates":    `{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRoute", "Route":[ { "StarSystem":"Sol", "SystemAddress":1, "StarPos":[0,0], "StarClass":"G" } ] }`,
			"four coordinates":   `{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRoute", "Route":[ { "StarSystem":"Sol", "SystemAddress":1, "StarPos":[0,0,0,0], "StarClass":"G" } ] }`,
		} {
			f := journaltest.New(t)
			f.WriteSide(journaltest.NavRouteFile, content)
			w := &waits{}
			s, err := sideReader(f, w).Route(t.Context())
			if err != nil || s.State != commander.SideUnusable || !s.At.IsZero() || s.Value.Event != "" || s.Value.Stops != nil || len(w.asked) != 0 {
				t.Errorf("%s: Route = %+v, %v after waits %v; want unusable at once and no error", name, s, err, w.asked)
			}
		}
	})
}

// TestEverySideFileReadsThroughTheRoutine checks that ModulesInfo.json,
// NavRoute.json, Cargo.json and Market.json are read as Status.json is:
// absent is normal, an empty file is read again and becomes whole, and the
// folder's problem is the same typed error.
func TestEverySideFileReadsThroughTheRoutine(t *testing.T) {
	type read func(r *Reader, ctx context.Context) (commander.SideState, error)
	files := map[string]struct {
		name    string
		content string
		read    read
	}{
		"ModulePower": {journaltest.ModulesInfoFile, journaltest.ModulesInfo{}.Content(), func(r *Reader, ctx context.Context) (commander.SideState, error) {
			s, err := r.ModulePower(ctx)
			return s.State, err
		}},
		"Route": {journaltest.NavRouteFile, journaltest.NavRoute{}.Content(), func(r *Reader, ctx context.Context) (commander.SideState, error) {
			s, err := r.Route(ctx)
			return s.State, err
		}},
		"Cargo": {journaltest.CargoFile, journaltest.Cargo{}.Content(), func(r *Reader, ctx context.Context) (commander.SideState, error) {
			s, err := r.Cargo(ctx)
			return s.State, err
		}},
		"Market": {journaltest.MarketFile, journaltest.Market{}.Content(), func(r *Reader, ctx context.Context) (commander.SideState, error) {
			s, err := r.Market(ctx)
			return s.State, err
		}},
	}
	for method, file := range files {
		t.Run(method, func(t *testing.T) {
			f := journaltest.New(t)
			w := &waits{}
			if state, err := file.read(sideReader(f, w), t.Context()); err != nil || state != commander.SideAbsent || len(w.asked) != 0 {
				t.Errorf("an absent file = %v, %v after %d waits; want absent, no error, no wait", state, err, len(w.asked))
			}

			f.EmptySide(file.name)
			w = &waits{on: func(n int) {
				if n == 1 {
					f.WriteSide(file.name, file.content)
				}
			}}
			if state, err := file.read(sideReader(f, w), t.Context()); err != nil || state != commander.SidePresent || !slices.Equal(w.asked, fifties(1)) {
				t.Errorf("an empty file made whole = %v, %v after waits %v; want present after one of 50ms", state, err, w.asked)
			}

			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if _, err := file.read(sideReader(f, &waits{}), ctx); !errors.Is(err, context.Canceled) {
				t.Errorf("a read with an ended context = %v, want context.Canceled", err)
			}

			missing := New(Options{Dir: filepath.Join(t.TempDir(), "Elite Dangerous"), Wait: noWait})
			var fe *commander.FolderError
			if _, err := file.read(missing, t.Context()); !errors.As(err, &fe) || fe.Problem != commander.FolderMissing {
				t.Errorf("a read of a missing folder = %v, want a *commander.FolderError for a missing folder", err)
			}
		})
	}
}

// FuzzModulesInfoFile checks that no content of ModulesInfo.json, however
// malformed, makes its decoding panic, that content that does not decode
// gives nothing, and that a module's power or priority not given holds no
// value: a module with no figure is never read as having one.
func FuzzModulesInfoFile(f *testing.F) {
	whole := journaltest.ModulesInfo{}.Content()
	for _, seed := range []string{
		whole,
		whole + journaltest.CRLF,
		whole[:len(whole)/2],
		journaltest.ModulesInfo{Modules: []journaltest.ModuleDraw{}}.Content(),
		journaltest.ModulesInfo{Omit: []string{"Modules"}}.Content(),
		journaltest.ModulesInfo{Modules: []journaltest.ModuleDraw{{Slot: "MainEngines", Omit: []string{"Item", "Priority"}}}}.Content(),
		journaltest.ModulesInfo{Modules: []journaltest.ModuleDraw{{Slot: "Slot03_Size4", Item: "int_hullreinforcement_size4_class2", Omit: []string{"Power", "Priority"}}}}.Content(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ { "Slot":"A", "Item":"b", "Power":null, "Priority":null } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ { "Slot":"A", "Item":"b", "Power":true } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ null ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":{ "Slot":"MainEngines" } }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleInfo", "Modules":[ { "Slot":"A", "Item":"b", "Power":1e400, "Priority":1.5 } ] }`,
		journaltest.NotJSON,
		`{}`, `[]`, `null`, ``,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		at, v, ok := decodeModulesInfo(data)
		if !ok && (!at.IsZero() || v.Modules != nil) {
			t.Fatalf("content that did not decode gave %v and %+v", at, v)
		}
		if ok && v.Modules == nil {
			t.Fatalf("content that decoded gave no list")
		}
		for _, m := range v.Modules {
			if (!m.Power.Given && m.Power.Value != 0) || (!m.Priority.Given && m.Priority.Value != 0) {
				t.Fatalf("a value not given was kept: %+v", m)
			}
		}
	})
}

// FuzzRouteFile checks that no content of NavRoute.json, however malformed,
// makes its decoding panic, and that content that does not decode gives
// nothing.
func FuzzRouteFile(f *testing.F) {
	whole := journaltest.NavRoute{}.Content()
	for _, seed := range []string{
		whole,
		whole + journaltest.CRLF,
		whole[:len(whole)/2],
		journaltest.NavRouteClear(time.Time{}),
		journaltest.NavRoute{Route: []journaltest.RouteStop{}}.Content(),
		journaltest.NavRoute{Omit: []string{"Route"}}.Content(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRouteClear" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRoute", "Route":[ null ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRoute", "Route":[ { "StarSystem":"Sol", "SystemAddress":-1, "StarPos":[0,0], "StarClass":7 } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"NavRoute", "Route":[ { "StarSystem":"Sol", "SystemAddress":1, "StarPos":null, "StarClass":"G" } ] }`,
		journaltest.NotJSON,
		`{}`, `[]`, `null`, ``,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		at, v, ok := decodeNavRoute(data)
		if !ok && (!at.IsZero() || v.Event != "" || v.Stops != nil) {
			t.Fatalf("content that did not decode gave %v and %+v", at, v)
		}
		if ok && (v.Event == "" || v.Stops == nil) {
			t.Fatalf("content that decoded gave no event or no list: %+v", v)
		}
	})
}

// TestCargoFile checks what is kept of Cargo.json: the vessel whose hold it
// lists, the tons, and each kind of goods with its code, display name,
// count, stolen units and mission, in the file's order, with the file's own
// time. A Stolen is a count of units, or true or false; a whole file that
// lacks what is required is unusable.
func TestCargoFile(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	read := func(t *testing.T, content string) commander.SideFile[commander.CargoFile] {
		t.Helper()
		f := journaltest.New(t)
		f.WriteSide(journaltest.CargoFile, content)
		w := &waits{}
		got, err := sideReader(f, w).Cargo(t.Context())
		if err != nil {
			t.Fatalf("Cargo: %v", err)
		}
		if got.State == commander.SidePresent && len(w.asked) != 0 {
			t.Errorf("a whole file was waited for: %v", w.asked)
		}
		return got
	}
	inventory := func(stolen any) []journaltest.CargoItem {
		return []journaltest.CargoItem{{Name: "painite", NameLocalised: "Painite", Count: 4, Stolen: stolen}}
	}

	t.Run("ship", func(t *testing.T) {
		got := read(t, journaltest.Cargo{At: at, Inventory: []journaltest.CargoItem{
			{Name: "gold", Count: 8},
			{Name: "drones", NameLocalised: "Limpet", Count: 4},
			{Name: "painite", MissionID: journaltest.DefaultMissionID, Count: 2, Stolen: 2},
		}}.Content())
		want := commander.CargoFile{
			Vessel: commander.Some(commander.CargoVesselShip),
			Count:  commander.Some(14),
			Inventory: []commander.CargoItem{
				{Name: "gold", Count: 8},
				{Name: "drones", DisplayName: commander.Some("Limpet"), Count: 4},
				{Name: "painite", Count: 2, Stolen: 2, MissionID: commander.Some(commander.MissionID(journaltest.DefaultMissionID))},
			},
		}
		if got.State != commander.SidePresent || got.At != at || !reflect.DeepEqual(got.Value, want) {
			t.Errorf("Cargo = %+v, want present at %v with %+v", got, at, want)
		}
		// A hold with nothing in it, and a file of an older version, which
		// names no vessel and no count.
		if got := read(t, journaltest.Cargo{At: at, Inventory: []journaltest.CargoItem{}}.Content()); got.State != commander.SidePresent ||
			got.Value.Inventory == nil || len(got.Value.Inventory) != 0 || got.Value.Count != commander.Some(0) {
			t.Errorf("an empty hold = %+v, want present with an empty list", got)
		}
		if got := read(t, journaltest.Cargo{At: at, Omit: []string{"Vessel", "Count"}}.Content()); got.State != commander.SidePresent ||
			got.Value.Vessel.Given || got.Value.Count.Given || len(got.Value.Inventory) != len(journaltest.DefaultCargo) {
			t.Errorf("a file with no vessel and no count = %+v, want present with neither given", got)
		}
	})
	t.Run("srv", func(t *testing.T) {
		got := read(t, journaltest.Cargo{At: at, Vessel: journaltest.CargoSRV, Inventory: inventory(0)}.Content())
		if got.State != commander.SidePresent || got.Value.Vessel != commander.Some(commander.CargoVesselSRV) || len(got.Value.Inventory) != 1 {
			t.Errorf("the SRV's file = %+v, want present, naming the SRV, with its goods", got)
		}
	})
	t.Run("stolen_as_a_number", func(t *testing.T) {
		for stolen, want := range map[int]int{0: 0, 1: 1, 4: 4} {
			got := read(t, journaltest.Cargo{At: at, Inventory: inventory(stolen)}.Content())
			if it := got.Value.Inventory; got.State != commander.SidePresent || len(it) != 1 || it[0].Stolen != want || it[0].Count != 4 {
				t.Errorf("Stolen %d: %+v, want %d of 4 stolen", stolen, got, want)
			}
		}
		absent := []journaltest.CargoItem{{Name: "painite", Count: 4, Omit: []string{"Stolen"}}}
		if got := read(t, journaltest.Cargo{At: at, Inventory: absent}.Content()); got.Value.Inventory[0].Stolen != 0 {
			t.Errorf("no Stolen: %+v, want none stolen", got)
		}
	})
	t.Run("stolen_as_true", func(t *testing.T) {
		for stolen, want := range map[bool]int{true: 4, false: 0} {
			got := read(t, journaltest.Cargo{At: at, Inventory: inventory(stolen)}.Content())
			if it := got.Value.Inventory; got.State != commander.SidePresent || len(it) != 1 || it[0].Stolen != want {
				t.Errorf("Stolen %v: %+v, want %d of 4 stolen", stolen, got, want)
			}
		}
	})
	t.Run("lacking_what_is_required_is_unusable", func(t *testing.T) {
		item := func(c journaltest.CargoItem) []journaltest.CargoItem { return []journaltest.CargoItem{c} }
		for name, content := range map[string]string{
			"no timestamp":       journaltest.Cargo{Omit: []string{"timestamp"}}.Content(),
			"no list":            journaltest.Cargo{Omit: []string{"Inventory"}}.Content(),
			"an item no code":    journaltest.Cargo{Inventory: item(journaltest.CargoItem{Count: 1, Omit: []string{"Name"}})}.Content(),
			"an item no count":   journaltest.Cargo{Inventory: item(journaltest.CargoItem{Name: "gold", Omit: []string{"Count"}})}.Content(),
			"stolen below zero":  journaltest.Cargo{Inventory: item(journaltest.CargoItem{Name: "gold", Count: 1, Stolen: -1})}.Content(),
			"stolen as text":     journaltest.Cargo{Inventory: item(journaltest.CargoItem{Name: "gold", Count: 1, Stolen: "1"})}.Content(),
			"a count as a float": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Vessel":"Ship", "Count":1, "Inventory":[ { "Name":"gold", "Count":1.5, "Stolen":0 } ] }`,
		} {
			f := journaltest.New(t)
			f.WriteSide(journaltest.CargoFile, content)
			w := &waits{}
			s, err := sideReader(f, w).Cargo(t.Context())
			if err != nil || s.State != commander.SideUnusable || !s.At.IsZero() || s.Value.Inventory != nil || len(w.asked) != 0 {
				t.Errorf("%s: Cargo = %+v, %v after waits %v; want unusable at once and no error", name, s, err, w.asked)
			}
		}
	})
}

// FuzzCargoFile checks that no content of Cargo.json, however malformed,
// makes its decoding panic, that content that does not decode gives
// nothing, and that content that decodes gives a list, whose stolen units
// are never below zero.
func FuzzCargoFile(f *testing.F) {
	whole := journaltest.Cargo{}.Content()
	for _, seed := range []string{
		whole,
		whole + journaltest.CRLF,
		whole[:len(whole)/2],
		journaltest.Cargo{Inventory: []journaltest.CargoItem{}}.Content(),
		journaltest.Cargo{Vessel: journaltest.CargoSRV, Omit: []string{"Count"}}.Content(),
		journaltest.Cargo{Omit: []string{"Inventory"}}.Content(),
		journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 2, Stolen: true, MissionID: 1 << 63}}}.Content(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Inventory":[ null ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Inventory":{ "Name":"gold" } }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Vessel":7, "Inventory":[ { "Name":"gold", "Count":-1, "Stolen":false, "MissionID":-1 } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Inventory":[ { "Name":"gold", "Count":1, "Stolen":1e3 } ] }`,
		journaltest.NotJSON,
		`{}`, `[]`, `null`, ``,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		at, v, ok := decodeCargoFile(data)
		if !ok && (!at.IsZero() || v.Vessel.Given || v.Count.Given || v.Inventory != nil) {
			t.Fatalf("content that did not decode gave %v and %+v", at, v)
		}
		if ok && v.Inventory == nil {
			t.Fatalf("content that decoded gave no list")
		}
		for _, it := range v.Inventory {
			if it.Stolen < 0 {
				t.Fatalf("an item has %d stolen units", it.Stolen)
			}
		}
	})
}
