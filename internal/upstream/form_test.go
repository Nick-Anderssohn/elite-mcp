package upstream

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// formServer is a test server that reads each request whole, records it, and
// then answers it with answer.
type formServer struct {
	*httptest.Server
	clock *fakeClock

	mu   sync.Mutex
	got  []*http.Request // each with its form parsed
	when []time.Time     // on the fake clock
}

func newFormServer(t *testing.T, clock *fakeClock, answer http.HandlerFunc) *formServer {
	t.Helper()
	s := &formServer{clock: clock}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("the server cannot read the form: %v", err)
		}
		s.mu.Lock()
		s.got = append(s.got, r)
		s.when = append(s.when, clock.Now())
		s.mu.Unlock()
		answer(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *formServer) requests() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.got)
}

// posts returns how many POST requests reached the server.
func (s *formServer) posts() int {
	n := 0
	for _, r := range s.requests() {
		if r.Method == http.MethodPost {
			n++
		}
	}
	return n
}

// twoFields is the form the tests send. One value needs escaping.
var twoFields = url.Values{"source": {"10477373803"}, "name": {"a b&c=d"}}

func says(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

func TestPostFormSendsOneForm(t *testing.T) {
	clock := newFakeClock()
	t0 := clock.Now()
	srv := newFormServer(t, clock, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, okJSON)
	})
	c := New(Options{UserAgent: "elite-mcp/test", Clock: clock})
	ctx := context.Background()

	// A form takes its turn between the other requests of the client.
	if err := c.GetJSON(ctx, srv.URL+"/before", &okBody{}); err != nil {
		t.Fatal(err)
	}
	var out okBody
	if err := c.PostForm(ctx, srv.URL+"/form", twoFields, &out); err != nil {
		t.Fatal(err)
	}
	if err := c.GetJSON(ctx, srv.URL+"/after", &okBody{}); err != nil {
		t.Fatal(err)
	}

	if !out.OK {
		t.Error("the answer was not decoded")
	}
	got := srv.requests()
	if len(got) != 3 {
		t.Fatalf("server got %d requests, want 3", len(got))
	}
	r := got[1]
	if r.Method != http.MethodPost || r.URL.Path != "/form" {
		t.Errorf("the form came as %s %s, want POST /form", r.Method, r.URL)
	}
	if ct := r.Header.Values("Content-Type"); !slices.Equal(ct, []string{"application/x-www-form-urlencoded"}) {
		t.Errorf("Content-Type = %q", ct)
	}
	if ua := r.Header.Values("User-Agent"); !slices.Equal(ua, []string{"elite-mcp/test"}) {
		t.Errorf("User-Agent = %q", ua)
	}
	if body := r.PostForm.Encode(); body != twoFields.Encode() {
		t.Errorf("body holds %s, want %s", body, twoFields.Encode())
	}
	want := []time.Time{t0, t0.Add(DefaultMinInterval), t0.Add(2 * DefaultMinInterval)}
	if !slices.EqualFunc(srv.when, want, time.Time.Equal) {
		t.Errorf("arrivals = %v, want %v", offsets(srv.when, t0), offsets(want, t0))
	}
}

// TestPostFormAnsweredOnce checks, for each answer that is no success, that
// the form reached the server once and what its caller learns.
func TestPostFormAnsweredOnce(t *testing.T) {
	tests := []struct {
		name      string
		answer    http.HandlerFunc
		status    int // in the error; 0 when it is no *StatusError
		mayBeOnIt bool
	}{
		{"503", says(503), 503, true},
		{"400", says(400), 400, false},
		{"429", says(429), 429, false},
		{"a redirect that keeps the method", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
		}, 307, true},
		{"an answer that is not JSON", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "<html>")
		}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := newFakeClock()
			srv := newFormServer(t, clock, tt.answer)
			c := New(Options{Clock: clock})
			err := c.PostForm(context.Background(), srv.URL, twoFields, &okBody{})
			if err == nil {
				t.Fatal("no error")
			}
			if n := len(srv.requests()); n != 1 {
				t.Errorf("server got %d requests, want 1", n)
			}
			if got := MayHaveTaken(err); got != tt.mayBeOnIt {
				t.Errorf("MayHaveTaken(%v) = %t, want %t", err, got, tt.mayBeOnIt)
			}
			if tt.status != 0 {
				wantStatus(tt.status)(t, err)
			}
			if slept := clock.slept(); len(slept) != 0 {
				t.Errorf("sleeps = %v, want none", slept)
			}
		})
	}
}

// TestPostFormCutConnection checks that a connection cut after the server has
// read the form is a lost answer: also on a connection that was used before,
// where Go's HTTP client would send a GET again by itself.
func TestPostFormCutConnection(t *testing.T) {
	cut := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			_, _ = io.WriteString(w, okJSON)
			return
		}
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("hijack: %v", err)
			return
		}
		conn.Close()
	}
	for _, reused := range []bool{false, true} {
		name := "a new connection"
		if reused {
			name = "a reused connection"
		}
		t.Run(name, func(t *testing.T) {
			clock := newFakeClock()
			srv := newFormServer(t, clock, cut)
			c := New(Options{Clock: clock})
			if reused {
				if err := c.GetJSON(context.Background(), srv.URL, &okBody{}); err != nil {
					t.Fatal(err)
				}
			}
			err := c.PostForm(context.Background(), srv.URL, twoFields, &okBody{})
			var ne *NetworkError
			if !errors.As(err, &ne) || ne.NeverLeft || !MayHaveTaken(err) {
				t.Errorf("err = %v (%T), want a *NetworkError that says the server may have the form", err, err)
			}
			if n := srv.posts(); n != 1 {
				t.Errorf("server got %d forms, want 1", n)
			}
		})
	}
}

func TestPostFormThatNeverLeft(t *testing.T) {
	neverLeft := func(t *testing.T, err error) {
		t.Helper()
		var ne *NetworkError
		if !errors.As(err, &ne) || !ne.NeverLeft || MayHaveTaken(err) {
			t.Errorf("err = %v (%T), want a *NetworkError that says the form never left", err, err)
		}
	}

	t.Run("nothing listens", func(t *testing.T) {
		clock := newFakeClock()
		srv := newFormServer(t, clock, says(200))
		srv.Close()
		neverLeft(t, New(Options{Clock: clock}).PostForm(context.Background(), srv.URL, twoFields, &okBody{}))
		if slept := clock.slept(); len(slept) != 0 {
			t.Errorf("sleeps = %v, want none", slept)
		}
	})

	t.Run("the context ends while it waits its turn", func(t *testing.T) {
		clock := newFakeClock()
		srv := newFormServer(t, clock, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, okJSON) })
		c := New(Options{Clock: clock})
		if err := c.GetJSON(context.Background(), srv.URL, &okBody{}); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		clock.setHook(func(ctx context.Context, _ time.Duration) error {
			cancel()
			<-ctx.Done()
			return ctx.Err()
		})
		err := c.PostForm(ctx, srv.URL, twoFields, &okBody{})
		neverLeft(t, err)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v does not wrap the context's", err)
		}
		if n := srv.posts(); n != 0 {
			t.Errorf("server got %d forms, want none", n)
		}
	})
}

// TestMayHaveTakenWhenNotKnown checks that only certainty makes a request one
// that never left: an HTTP client that does not say when it connects gives
// none.
func TestMayHaveTakenWhenNotKnown(t *testing.T) {
	c := scriptedClient(newScript(t, unreachable), newFakeClock(), Options{})
	err := c.PostForm(context.Background(), testURL, twoFields, &okBody{})
	if !errors.Is(err, errNoRoute) || !MayHaveTaken(err) {
		t.Errorf("err = %v, want the cause, and that the server may have the form", err)
	}
}

func TestPostFormToBadURL(t *testing.T) {
	c := New(Options{Clock: newFakeClock()})
	err := c.PostForm(context.Background(), "http://bad host/", twoFields, &okBody{})
	if err == nil || !strings.Contains(err.Error(), "build request") {
		t.Errorf("err = %v, want a request that cannot be built", err)
	}
}
