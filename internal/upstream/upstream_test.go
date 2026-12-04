package upstream

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const testURL = "http://upstream.test/api"

type okBody struct {
	OK bool `json:"ok"`
}

const okJSON = `{"ok":true}`

func TestRetry(t *testing.T) {
	tests := []struct {
		name  string
		steps []step
		// ctx returns the call's context. Nil means a background context.
		ctx       func(t *testing.T, clock *fakeClock) context.Context
		hook      func(ctx context.Context, d time.Duration) error
		wantCalls int
		wantSleep []time.Duration
		check     func(t *testing.T, err error)
	}{
		{
			name:      "network error then success",
			steps:     []step{unreachable, answer(200, okJSON)},
			wantCalls: 2,
			wantSleep: []time.Duration{retryDelay},
			check:     wantOK,
		},
		{
			name:      "network error twice",
			steps:     []step{unreachable, unreachable},
			wantCalls: 2,
			wantSleep: []time.Duration{retryDelay},
			check: func(t *testing.T, err error) {
				var ne *NetworkError
				if !errors.As(err, &ne) || !errors.Is(err, errNoRoute) {
					t.Errorf("err = %v (%T), want a *NetworkError wrapping the cause", err, err)
				}
			},
		},
		{
			name:      "5xx then success",
			steps:     []step{answer(503, ``), answer(200, okJSON)},
			wantCalls: 2,
			wantSleep: []time.Duration{retryDelay},
			check:     wantOK,
		},
		{
			name:      "5xx twice",
			steps:     []step{answer(500, `oops`), answer(502, ``)},
			wantCalls: 2,
			wantSleep: []time.Duration{retryDelay},
			check:     wantStatus(502),
		},
		{
			name:      "429 is not retried",
			steps:     []step{answer(429, `slow down`)},
			wantCalls: 1,
			check:     wantStatus(429),
		},
		{
			name:      "400 is not retried",
			steps:     []step{answer(400, `{"error":"bad"}`)},
			wantCalls: 1,
			check:     wantStatus(400),
		},
		{
			name:      "404 is not retried",
			steps:     []step{answer(404, ``)},
			wantCalls: 1,
			check:     wantStatus(404),
		},
		{
			name:      "a response that is not JSON is not retried",
			steps:     []step{answer(200, `<html>`)},
			wantCalls: 1,
			check: func(t *testing.T, err error) {
				var de *DecodeError
				if !errors.As(err, &de) {
					t.Errorf("err = %v (%T), want *DecodeError", err, err)
				}
			},
		},
		{
			name:  "too little time left on the context",
			steps: []step{answer(503, ``)},
			ctx: func(t *testing.T, clock *fakeClock) context.Context {
				ctx, cancel := context.WithDeadline(context.Background(), clock.Now().Add(retryDelay))
				t.Cleanup(cancel)
				return ctx
			},
			wantCalls: 1,
			check:     wantStatus(503),
		},
		{
			name:  "enough time left on the context",
			steps: []step{answer(503, ``), answer(200, okJSON)},
			ctx: func(t *testing.T, clock *fakeClock) context.Context {
				ctx, cancel := context.WithDeadline(context.Background(), clock.Now().Add(time.Minute))
				t.Cleanup(cancel)
				return ctx
			},
			wantCalls: 2,
			wantSleep: []time.Duration{retryDelay},
			check:     wantOK,
		},
		{
			name:  "the context ends during the retry delay",
			steps: []step{answer(503, ``)},
			hook: func(context.Context, time.Duration) error {
				return context.Canceled
			},
			wantCalls: 1,
			wantSleep: []time.Duration{retryDelay},
			check:     wantStatus(503),
		},
		{
			name: "the context ended during the attempt",
			ctx: func(t *testing.T, _ *fakeClock) context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				t.Cleanup(cancel)
				return context.WithValue(ctx, cancelKey{}, cancel)
			},
			steps: []step{func(req *http.Request) (*http.Response, error) {
				req.Context().Value(cancelKey{}).(context.CancelFunc)()
				return nil, req.Context().Err()
			}},
			wantCalls: 1,
			check: func(t *testing.T, err error) {
				var ne *NetworkError
				if !errors.As(err, &ne) || !errors.Is(err, context.Canceled) {
					t.Errorf("err = %v (%T), want a *NetworkError wrapping context.Canceled", err, err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := newFakeClock()
			clock.hook = tt.hook
			s := newScript(t, tt.steps...)
			c := scriptedClient(s, clock, Options{UserAgent: "test"})
			ctx := context.Background()
			if tt.ctx != nil {
				ctx = tt.ctx(t, clock)
			}

			var out okBody
			err := c.GetJSON(ctx, testURL, &out)
			tt.check(t, err)
			if err == nil && !out.OK {
				t.Error("body was not decoded")
			}
			if got := s.calls(); got != tt.wantCalls {
				t.Errorf("attempts = %d, want %d", got, tt.wantCalls)
			}
			if got := clock.slept(); !slices.Equal(got, tt.wantSleep) {
				t.Errorf("sleeps = %v, want %v", got, tt.wantSleep)
			}
		})
	}
}

// cancelKey carries a context's cancel function to a step, so the step can
// end the call's context while the request is in flight.
type cancelKey struct{}

func wantOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func wantStatus(code int) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var se *StatusError
		if !errors.As(err, &se) || se.Code != code {
			t.Errorf("err = %v (%T), want *StatusError with code %d", err, err, code)
		}
	}
}

func TestAttemptTimeout(t *testing.T) {
	// deadlineOf is a step that records the attempt's deadline and answers.
	deadlineOf := func(got *time.Time) step {
		return func(req *http.Request) (*http.Response, error) {
			d, ok := req.Context().Deadline()
			if !ok {
				return nil, errors.New("the attempt has no deadline")
			}
			*got = d
			return answer(200, okJSON)(req)
		}
	}
	within := func(t *testing.T, got, lo, hi time.Time) {
		t.Helper()
		if got.Before(lo) || got.After(hi) {
			t.Errorf("attempt deadline is %v after the call began, want between %v and %v",
				got.Sub(lo), time.Duration(0), hi.Sub(lo))
		}
	}

	t.Run("the default when the context has more time", func(t *testing.T) {
		var got time.Time
		c := scriptedClient(newScript(t, deadlineOf(&got)), newFakeClock(), Options{})
		ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
		defer cancel()
		before := time.Now()
		if err := c.GetJSON(ctx, testURL, &okBody{}); err != nil {
			t.Fatal(err)
		}
		within(t, got, before.Add(DefaultTimeout), time.Now().Add(DefaultTimeout))
	})

	t.Run("the option when the context has more time", func(t *testing.T) {
		var got time.Time
		c := scriptedClient(newScript(t, deadlineOf(&got)), newFakeClock(), Options{Timeout: 5 * time.Second})
		before := time.Now()
		if err := c.GetJSON(context.Background(), testURL, &okBody{}); err != nil {
			t.Fatal(err)
		}
		within(t, got, before.Add(5*time.Second), time.Now().Add(5*time.Second))
	})

	t.Run("the time left when it is smaller", func(t *testing.T) {
		var got time.Time
		c := scriptedClient(newScript(t, deadlineOf(&got)), newFakeClock(), Options{Timeout: 15 * time.Second})
		deadline := time.Now().Add(3 * time.Second)
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		if err := c.GetJSON(ctx, testURL, &okBody{}); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(deadline) {
			t.Errorf("attempt deadline = %v, want the context's %v", got, deadline)
		}
	})

	t.Run("an attempt that runs out of time is a timeout", func(t *testing.T) {
		// The attempt timeout is so short that it has passed before the
		// request is sent. The step waits for it, as a slow server would.
		hang := func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		}
		s := newScript(t, hang, hang)
		c := scriptedClient(s, newFakeClock(), Options{Timeout: time.Nanosecond})
		err := c.GetJSON(context.Background(), testURL, &okBody{})
		var ne *NetworkError
		if !errors.As(err, &ne) || !ne.Timeout() || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v (%T), want a *NetworkError that is a timeout", err, err)
		}
	})
}

func TestResponseTooLarge(t *testing.T) {
	const limit = 32
	// fits is valid JSON of exactly the limit. Cut short, over is not
	// valid JSON, so a client that truncated would report a decode error.
	fits := `{"s":"` + strings.Repeat("a", limit-8) + `"}`
	over := `{"s":"` + strings.Repeat("a", limit-7) + `"}`
	if len(fits) != limit || len(over) != limit+1 {
		t.Fatalf("bad test bodies: %d and %d bytes", len(fits), len(over))
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fits":
			_, _ = io.WriteString(w, fits)
		case "/over":
			_, _ = io.WriteString(w, over)
		case "/over-streamed":
			// Flushing before the body leaves out Content-Length, so the
			// size is found only by reading.
			w.(http.Flusher).Flush()
			_, _ = io.WriteString(w, over)
		}
	}))
	defer srv.Close()
	c := New(Options{UserAgent: "test", MaxBodyBytes: limit, Clock: newFakeClock()})

	t.Run("a body of exactly the cap decodes", func(t *testing.T) {
		var out struct{ S string }
		if err := c.GetJSON(context.Background(), srv.URL+"/fits", &out); err != nil {
			t.Fatal(err)
		}
		if len(out.S) != limit-8 {
			t.Errorf("decoded %d characters, want %d", len(out.S), limit-8)
		}
	})
	for _, path := range []string{"/over", "/over-streamed"} {
		t.Run("one byte over the cap, "+path, func(t *testing.T) {
			err := c.GetJSON(context.Background(), srv.URL+path, &struct{}{})
			var tl *TooLargeError
			if !errors.As(err, &tl) || tl.Limit != limit {
				t.Fatalf("err = %v (%T), want *TooLargeError with limit %d", err, err, limit)
			}
			var de *DecodeError
			if errors.As(err, &de) {
				t.Errorf("err is also a *DecodeError: %v", err)
			}
		})
	}
	t.Run("the default cap", func(t *testing.T) {
		if got := New(Options{}).maxBody; got != 16<<20 {
			t.Errorf("default cap = %d, want 16 MiB", got)
		}
	})
}

func TestUserAgent(t *testing.T) {
	var mu sync.Mutex
	var headers []http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		headers = append(headers, r.Header.Clone())
		mu.Unlock()
		_, _ = io.WriteString(w, okJSON)
	}))
	defer srv.Close()

	// The only headers a request may carry. Anything else could identify
	// the user or the PC.
	allowed := []string{"User-Agent", "Accept", "Accept-Encoding", "Content-Type", "Content-Length"}

	c := New(Options{UserAgent: "elite-mcp/test", Clock: newFakeClock()})
	ctx := context.Background()
	if err := c.GetJSON(ctx, srv.URL, &okBody{}); err != nil {
		t.Fatal(err)
	}
	if err := c.PostJSON(ctx, srv.URL, map[string]int{"page": 0}, &okBody{}); err != nil {
		t.Fatal(err)
	}
	quiet := New(Options{Clock: newFakeClock()})
	if err := quiet.GetJSON(ctx, srv.URL, &okBody{}); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(headers) != 3 {
		t.Fatalf("server got %d requests, want 3", len(headers))
	}
	for i, h := range headers[:2] {
		if got := h.Values("User-Agent"); !slices.Equal(got, []string{"elite-mcp/test"}) {
			t.Errorf("request %d: User-Agent = %q, want exactly elite-mcp/test", i, got)
		}
	}
	if got := headers[2].Values("User-Agent"); len(got) != 0 {
		t.Errorf("empty option: User-Agent = %q, want none", got)
	}
	for i, h := range headers {
		for k := range h {
			if !slices.Contains(allowed, k) {
				t.Errorf("request %d carries header %s: %q", i, k, h.Values(k))
			}
		}
	}
}

func TestPostJSON(t *testing.T) {
	type req struct {
		Page int    `json:"page"`
		Name string `json:"name"`
	}
	var got req
	var method, contentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, contentType = r.Method, r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, okJSON)
	}))
	defer srv.Close()

	c := New(Options{UserAgent: "test", Clock: newFakeClock()})
	var out okBody
	if err := c.PostJSON(context.Background(), srv.URL, req{Page: 2, Name: "Sol"}, &out); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPost || contentType != "application/json" {
		t.Errorf("method %s, Content-Type %q; want POST and application/json", method, contentType)
	}
	if got != (req{Page: 2, Name: "Sol"}) || !out.OK {
		t.Errorf("server got %+v and client decoded %+v", got, out)
	}
}

func TestPostJSONRetrySendsTheBodyAgain(t *testing.T) {
	var bodies []string
	keep := func(next step) step {
		return func(r *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(r.Body)
			bodies = append(bodies, string(b))
			return next(r)
		}
	}
	s := newScript(t, keep(answer(503, ``)), keep(answer(200, okJSON)))
	c := scriptedClient(s, newFakeClock(), Options{})
	if err := c.PostJSON(context.Background(), testURL, map[string]int{"page": 1}, &okBody{}); err != nil {
		t.Fatal(err)
	}
	if want := []string{`{"page":1}`, `{"page":1}`}; !slices.Equal(bodies, want) {
		t.Errorf("bodies = %q, want %q", bodies, want)
	}
}

func TestRequestsThatCannotBeBuilt(t *testing.T) {
	clock := newFakeClock()
	s := newScript(t)
	c := scriptedClient(s, clock, Options{})
	ctx := context.Background()

	for name, err := range map[string]error{
		"a body that does not encode": c.PostJSON(ctx, testURL, make(chan int), &okBody{}),
		"a bad URL":                   c.GetJSON(ctx, "http://bad host/", &okBody{}),
	} {
		var ne *NetworkError
		var se *StatusError
		var tl *TooLargeError
		var de *DecodeError
		switch {
		case err == nil:
			t.Errorf("%s: err = nil", name)
		case errors.As(err, &ne) || errors.As(err, &se) || errors.As(err, &tl) || errors.As(err, &de):
			t.Errorf("%s: err = %v (%T), want a plain error: it is the caller's bug", name, err, err)
		}
	}
	if s.calls() != 0 || len(clock.slept()) != 0 {
		t.Errorf("sent %d requests and waited %v; want neither", s.calls(), clock.slept())
	}
}

func TestNewDefaults(t *testing.T) {
	c := New(Options{})
	// The plan fixes these numbers: 15 s, 1 s and 16 MiB.
	if c.timeout != 15*time.Second {
		t.Errorf("timeout = %v, want 15s", c.timeout)
	}
	if c.gate.interval != time.Second {
		t.Errorf("interval = %v, want 1s", c.gate.interval)
	}
	if c.maxBody != 16<<20 {
		t.Errorf("max body = %d, want 16 MiB", c.maxBody)
	}
	if c.http == nil || c.http == http.DefaultClient {
		t.Error("want a new http.Client of its own")
	}
	if _, ok := c.clock.(realClock); !ok {
		t.Errorf("clock = %T, want the real clock", c.clock)
	}

	own := &http.Client{}
	clock := newFakeClock()
	c = New(Options{Timeout: time.Minute, MinInterval: 5 * time.Second, MaxBodyBytes: 10, HTTPClient: own, Clock: clock})
	if c.timeout != time.Minute || c.gate.interval != 5*time.Second || c.maxBody != 10 || c.http != own || c.clock != clock {
		t.Error("an option that was set was not kept")
	}
}
