package mcptest_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestRecorder checks that a Recorder keeps what is printed, stops at a
// failure as a test does, and runs the cleanups last first after it.
func TestRecorder(t *testing.T) {
	rec := mcptest.NewRecorder(t)
	reached := false
	rec.Run(func(tb testing.TB) {
		tb.Cleanup(func() { tb.Log("first cleanup") })
		tb.Cleanup(func() { tb.Errorf("second %s", "cleanup") })
		tb.Logf("a %s", "line")
		tb.Fatal("stop")
		reached = true
	})
	if reached {
		t.Error("the function went on after Fatal")
	}
	if !rec.Failed() {
		t.Error("the recorder is not failed after Fatal")
	}
	if got, want := rec.Printed(), "a line\nstop\nsecond cleanup\nfirst cleanup\n"; got != want {
		t.Errorf("Printed = %q, want %q", got, want)
	}

	skip := mcptest.NewRecorder(t)
	skip.Run(func(tb testing.TB) { tb.Skip("skipped") })
	if skip.Failed() || !skip.Skipped() {
		t.Errorf("after Skip: failed %v, skipped %v; want false, true", skip.Failed(), skip.Skipped())
	}
}

// TestPrivateProgram starts a child that writes a marker to stderr and exits
// at once, so that connecting to it fails and so does stopping it. When the
// program is private, nothing mcptest prints holds the marker or the folder
// of the program, though Stderr holds the marker. When it is not, the
// failure prints both, so the test can see them when they are there.
func TestPrivateProgram(t *testing.T) {
	for _, private := range []bool{true, false} {
		rec := mcptest.NewRecorder(t)
		var (
			proc   *mcptest.Process
			folder string
		)
		rec.Run(func(tb testing.TB) {
			prog := mcptest.ReRun(tb, envStderr)
			prog.Private = private
			folder = filepath.Dir(prog.Path)
			proc = mcptest.Start(tb, prog)
			proc.Connect(mcptest.Newest)
		})
		if !rec.Failed() {
			t.Fatalf("private %v: connecting to a child that exited did not fail", private)
		}
		if proc == nil || !strings.Contains(proc.Stderr(), stderrMarker) {
			t.Fatalf("private %v: the child's stderr lacks the marker, so the test shows nothing", private)
		}
		printed := rec.Printed()
		for _, value := range []string{stderrMarker, folder} {
			if shown := strings.Contains(printed, value); shown == private {
				t.Errorf("private %v: %q printed %v:\n%s", private, value, shown, printed)
			}
		}
		if private && !strings.Contains(printed, "hidden") {
			t.Errorf("a private program's failure does not say its stderr was hidden:\n%s", printed)
		}
	}
}
