package commander

import (
	"context"
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// versionFile returns a journal file of a whole login, started a number of
// days after t0, whose header gives the game version version, and is known
// or not.
func versionFile(days int, version string, known bool) *fakeFile {
	f := file(days, session(days*24*60, pilot, pilotFID, "Sol", 1000)...)
	f.header.GameVersion = version
	f.header.Known = known
	return f
}

// newerGameWarnings counts the WarnGameNewerThanChecked of a list of
// warnings, and fails the test on one that holds anything but its kind.
func newerGameWarnings(t *testing.T, ws []Warning) int {
	t.Helper()
	n := 0
	for _, w := range ws {
		if w.Kind != WarnGameNewerThanChecked {
			continue
		}
		n++
		if w != (Warning{Kind: WarnGameNewerThanChecked}) {
			t.Errorf("warning %+v holds more than its kind", w)
		}
	}
	return n
}

// views asks a Tracker every question it answers, found by reflection so that
// a question added later is asked too, and returns each view's Meta by the
// question's name.
func views(t *testing.T, tr *Tracker) map[string]Meta {
	t.Helper()
	metaType := reflect.TypeFor[Meta]()
	ctxType := reflect.TypeFor[context.Context]()
	errType := reflect.TypeFor[error]()
	v := reflect.ValueOf(tr)
	out := map[string]Meta{}
	for i := range v.NumMethod() {
		m := v.Type().Method(i)
		ft := m.Type // the receiver is its first argument
		if ft.NumIn() != 2 || ft.In(1) != ctxType || ft.NumOut() != 2 || ft.Out(1) != errType {
			continue
		}
		view := ft.Out(0)
		f, ok := view.FieldByName("Meta")
		if view.Kind() != reflect.Struct || !ok || f.Type != metaType {
			t.Fatalf("%s returns %v, which carries no Meta", m.Name, view)
		}
		res := v.Method(i).Call([]reflect.Value{reflect.ValueOf(t.Context())})
		if err, _ := res[1].Interface().(error); err != nil {
			t.Fatalf("%s: %v", m.Name, err)
		}
		out[m.Name] = res[0].FieldByName("Meta").Interface().(Meta)
	}
	return out
}

// TestGameNewerThanChecked checks that a view carries the warning that the
// journals come from a newer update of the game than the server was checked
// against, once, judged from the header of the newest journal file held; and
// that a hotfix of the checked version, the checked version, an older one, a
// file of the Legacy galaxy and a header not known give none.
func TestGameNewerThanChecked(t *testing.T) {
	cases := []struct {
		name     string
		version  string
		known    bool
		warnings int
	}{
		{"newer_update", "4.5.1.0", true, 1},
		{"hotfix", "4.5.0.1", true, 0},
		{"checked_version", gamedata.CheckedGameVersion, true, 0},
		{"older", "4.4.2.1", true, 0},
		{"legacy", "3.8.0.407", true, 0},
		{"header_not_known", "4.6.0.0", false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tr := track(source(versionFile(0, c.version, c.known)))
			for range 2 {
				// Asked twice, the warning is there once each time.
				if got := newerGameWarnings(t, status(t, tr).Warnings); got != c.warnings {
					t.Errorf("a newest file of version %q, known %v: %d warnings of a newer game, want %d",
						c.version, c.known, got, c.warnings)
				}
			}
		})
	}

	t.Run("newer_versions", func(t *testing.T) {
		for _, version := range []string{"4.6.0.0", "5.0.0.0", " 4.5.1.0 "} {
			tr := track(source(versionFile(0, version, true)))
			if got := newerGameWarnings(t, status(t, tr).Warnings); got != 1 {
				t.Errorf("a newest file of version %q: %d warnings of a newer game, want 1", version, got)
			}
		}
		// Two files of a newer update give it once.
		tr := track(source(versionFile(0, "4.6.0.0", true), versionFile(1, "4.6.0.0", true)))
		if got := newerGameWarnings(t, place(t, tr).Warnings); got != 1 {
			t.Errorf("two files of a newer update: %d warnings of a newer game, want 1", got)
		}
	})

	t.Run("newest_file_decides", func(t *testing.T) {
		// A file of a newer update that the game writes after a call is the
		// newest held at the next call.
		older := versionFile(0, gamedata.CheckedGameVersion, true)
		newer := versionFile(1, "4.6.0.0", true)
		src := source(older)
		tr := track(src)
		if got := newerGameWarnings(t, status(t, tr).Warnings); got != 0 {
			t.Errorf("a file of the checked version: %d warnings of a newer game, want 0", got)
		}
		src.files = append(src.files, newer)
		if got := newerGameWarnings(t, status(t, tr).Warnings); got != 1 {
			t.Errorf("a newer file written since: %d warnings of a newer game, want 1", got)
		}
	})

	t.Run("every_view", func(t *testing.T) {
		for _, c := range []struct {
			version  string
			warnings int
		}{
			{"4.6.0.0", 1},
			{gamedata.CheckedGameVersion, 0},
		} {
			got := views(t, track(source(versionFile(0, c.version, true))))
			if len(got) != 13 {
				t.Errorf("asked %d questions, want the 13 a Tracker answers: %v", len(got), got)
			}
			for name, meta := range got {
				if n := newerGameWarnings(t, meta.Warnings); n != c.warnings {
					t.Errorf("%s of a newest file of version %q: %d warnings of a newer game, want %d",
						name, c.version, n, c.warnings)
				}
			}
		}
	})
}
