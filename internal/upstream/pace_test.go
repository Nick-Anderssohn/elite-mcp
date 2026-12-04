package upstream

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

// arrivals is a test server that records, on the fake clock, when each
// request arrived.
type arrivals struct {
	mu    sync.Mutex
	clock *fakeClock
	times []time.Time
}

func (a *arrivals) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	a.mu.Lock()
	a.times = append(a.times, a.clock.Now())
	a.mu.Unlock()
	_, _ = w.Write([]byte(`{}`))
}

func (a *arrivals) got() []time.Time {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]time.Time(nil), a.times...)
}

func TestPacing(t *testing.T) {
	clock := newFakeClock()
	t0 := clock.Now()
	rec := &arrivals{clock: clock}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	// Options.MinInterval is left zero, so this also proves the default.
	c := New(Options{UserAgent: "test", Clock: clock})
	ctx := context.Background()
	var out struct{}
	for range 3 {
		if err := c.GetJSON(ctx, srv.URL, &out); err != nil {
			t.Fatal(err)
		}
	}
	// A caller that comes after the interval has passed does not wait.
	clock.advance(10 * time.Second)
	if err := c.GetJSON(ctx, srv.URL, &out); err != nil {
		t.Fatal(err)
	}

	want := []time.Time{t0, t0.Add(time.Second), t0.Add(2 * time.Second), t0.Add(12 * time.Second)}
	if got := rec.got(); !slices.EqualFunc(got, want, time.Time.Equal) {
		t.Errorf("arrivals = %v, want %v", offsets(got, t0), offsets(want, t0))
	}
	if got, want := clock.slept(), []time.Duration{time.Second, time.Second}; !slices.Equal(got, want) {
		t.Errorf("sleeps = %v, want %v", got, want)
	}

	// A longer interval is honoured too.
	clock2 := newFakeClock()
	c2 := New(Options{UserAgent: "test", Clock: clock2, MinInterval: 3 * time.Second})
	for range 2 {
		if err := c2.GetJSON(ctx, srv.URL, &out); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := clock2.slept(), []time.Duration{3 * time.Second}; !slices.Equal(got, want) {
		t.Errorf("sleeps with a 3 s interval = %v, want %v", got, want)
	}
}

func offsets(ts []time.Time, t0 time.Time) []time.Duration {
	out := make([]time.Duration, len(ts))
	for i, t := range ts {
		out[i] = t.Sub(t0)
	}
	return out
}

func TestPacingHonoursContext(t *testing.T) {
	clock := newFakeClock()
	rec := &arrivals{clock: clock}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	c := New(Options{UserAgent: "test", Clock: clock})
	var out struct{}

	// The first caller takes the free slot.
	if err := c.GetJSON(context.Background(), srv.URL, &out); err != nil {
		t.Fatal(err)
	}

	// The second caller must wait. Its wait blocks until its context ends,
	// as a real one second wait would if the context ended sooner.
	entered := make(chan time.Duration, 1)
	clock.setHook(func(ctx context.Context, d time.Duration) error {
		entered <- d
		<-ctx.Done()
		return ctx.Err()
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.GetJSON(ctx, srv.URL, &out) }()
	if d := <-entered; d != time.Second {
		t.Errorf("second caller waits %v, want 1s", d)
	}
	cancel()
	err := <-done

	var ne *NetworkError
	if !errors.As(err, &ne) || !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v (%T), want a *NetworkError wrapping context.Canceled", err, err)
	}
	if n := len(rec.got()); n != 1 {
		t.Errorf("server got %d requests, want 1: the released caller must not send", n)
	}

	// The released caller gave its slot back, so the next one waits one
	// interval behind the first request, not two.
	clock.setHook(nil)
	if err := c.GetJSON(context.Background(), srv.URL, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := clock.slept(), []time.Duration{time.Second, time.Second}; !slices.Equal(got, want) {
		t.Errorf("sleeps = %v, want %v", got, want)
	}

	// A context that has already ended does not take a turn or send.
	ended, cancelEnded := context.WithCancel(context.Background())
	cancelEnded()
	if err := c.GetJSON(ended, srv.URL, &out); !errors.As(err, &ne) || !errors.Is(err, context.Canceled) {
		t.Errorf("ended context: err = %v, want a *NetworkError wrapping context.Canceled", err)
	}
	if n := len(rec.got()); n != 2 {
		t.Errorf("server got %d requests, want 2", n)
	}
}

func TestPacingUnderConcurrentCallers(t *testing.T) {
	const callers = 20
	// The clock is frozen, so every caller reserves its slot at the same
	// instant and each wait shows exactly which slot it got.
	clock := newFakeClock()
	clock.frozen = true
	rec := &arrivals{clock: clock}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	c := New(Options{UserAgent: "test", Clock: clock})

	var wg sync.WaitGroup
	errs := make(chan error, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out struct{}
			errs <- c.GetJSON(context.Background(), srv.URL, &out)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	if n := len(rec.got()); n != callers {
		t.Errorf("server got %d requests, want %d", n, callers)
	}
	// One caller went at once; every other one got its own slot, one
	// interval after the one before.
	got := clock.slept()
	slices.Sort(got)
	want := make([]time.Duration, callers-1)
	for i := range want {
		want[i] = time.Duration(i+1) * time.Second
	}
	if !slices.Equal(got, want) {
		t.Errorf("sleeps = %v, want %v", got, want)
	}
}
