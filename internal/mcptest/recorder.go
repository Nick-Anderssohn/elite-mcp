package mcptest

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
)

// Recorder is a testing.TB that keeps what a helper prints, and whether it
// failed, instead of passing them to the test. A test hands it to a helper
// such as Start to check what the helper would print, for example that a
// failing child's stderr never reaches the test's output.
//
// Use it only through Run. Fatal, Fatalf and FailNow end the function Run
// calls, as they end a test, and Run then runs the cleanups the helper
// registered, last first, as a test does when it ends. What the cleanups
// print is kept too. Everything else, such as TempDir and Context, is the
// real test's.
type Recorder struct {
	testing.TB // the real test

	mu       sync.Mutex
	out      bytes.Buffer
	failed   bool
	skipped  bool
	cleanups []func()
}

// NewRecorder returns a Recorder over the real test t.
func NewRecorder(t testing.TB) *Recorder { return &Recorder{TB: t} }

// stopRun is the panic value with which FailNow ends the function Run calls.
type stopRun struct{}

// Run calls f with r, then runs the cleanups f registered, last first. A
// FailNow in f or in a cleanup ends only that function.
func (r *Recorder) Run(f func(tb testing.TB)) {
	r.call(func() { f(r) })
	for {
		r.mu.Lock()
		if len(r.cleanups) == 0 {
			r.mu.Unlock()
			return
		}
		last := r.cleanups[len(r.cleanups)-1]
		r.cleanups = r.cleanups[:len(r.cleanups)-1]
		r.mu.Unlock()
		r.call(last)
	}
}

// call calls f, and recovers the panic of a FailNow in it.
func (r *Recorder) call(f func()) {
	defer func() {
		if v := recover(); v != nil {
			if _, ok := v.(stopRun); !ok {
				panic(v)
			}
		}
	}()
	f()
}

// Printed is everything the helper printed, through Log, Error, Fatal and
// Skip and their f forms, one line per call.
func (r *Recorder) Printed() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.out.String()
}

func (r *Recorder) print(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.out.WriteString(s)
	r.out.WriteByte('\n')
}

// Cleanup registers f to run when Run's function has returned.
func (r *Recorder) Cleanup(f func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cleanups = append(r.cleanups, f)
}

// Helper does nothing: the Recorder prints no file and line.
func (r *Recorder) Helper() {}

// Output returns a writer whose bytes are kept with what is printed.
func (r *Recorder) Output() io.Writer { return recorderWriter{r} }

type recorderWriter struct{ r *Recorder }

func (w recorderWriter) Write(p []byte) (int, error) {
	w.r.mu.Lock()
	defer w.r.mu.Unlock()
	return w.r.out.Write(p)
}

// Log and Logf keep a line, as a test prints it.
func (r *Recorder) Log(args ...any) {
	r.print(strings.TrimSuffix(fmt.Sprintln(args...), "\n"))
}

func (r *Recorder) Logf(format string, args ...any) { r.print(fmt.Sprintf(format, args...)) }

func (r *Recorder) Fail() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failed = true
}

// Failed reports whether the helper failed.
func (r *Recorder) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failed
}

// FailNow marks the recorder failed and ends the function Run is calling.
func (r *Recorder) FailNow() {
	r.Fail()
	panic(stopRun{})
}

func (r *Recorder) Error(args ...any)                 { r.Log(args...); r.Fail() }
func (r *Recorder) Errorf(format string, args ...any) { r.Logf(format, args...); r.Fail() }
func (r *Recorder) Fatal(args ...any)                 { r.Log(args...); r.FailNow() }
func (r *Recorder) Fatalf(format string, args ...any) { r.Logf(format, args...); r.FailNow() }

// Skip, Skipf and SkipNow end the function Run is calling, as a failure
// does, without marking the recorder failed.
func (r *Recorder) Skip(args ...any)                 { r.Log(args...); r.SkipNow() }
func (r *Recorder) Skipf(format string, args ...any) { r.Logf(format, args...); r.SkipNow() }
func (r *Recorder) SkipNow() {
	r.mu.Lock()
	r.skipped = true
	r.mu.Unlock()
	panic(stopRun{})
}

// Skipped reports whether the helper skipped.
func (r *Recorder) Skipped() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.skipped
}
