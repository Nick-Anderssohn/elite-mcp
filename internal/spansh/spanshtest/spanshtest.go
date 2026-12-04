// Package spanshtest is a local replay server that stands in for Spansh in
// tests. It is test support: only test files import it.
//
// It is the one stand-in for Spansh at every test level, and the only source
// of HTTP answers for the test files of spansh, app and cmd/elite-mcp: those
// may not import net/http, so they cannot run a server of their own. Every
// answer they need, every error status included, comes from here.
//
// # Sets
//
// A server serves one set of recorded files, given as an fs.FS. At its root
// the set holds a manifest, ManifestName, which says when the set was
// recorded and which answers go with which requests:
//
//	{
//	  "recorded_at": "2026-12-04T21:10:00Z",
//	  "routes": [
//	    {"method": "GET", "path": "/api/search/systems", "query": "q=Sol",
//	     "answers": [{"file": "responses/systems_sol.json"}]},
//	    {"method": "POST", "path": "/api/stations/search",
//	     "body": "requests/raw_trader.json",
//	     "answers": [{"file": "responses/raw_trader.json"}]},
//	    {"method": "GET", "path": "/api/stations/field_values/type",
//	     "answers": [{"status": 503}, {"file": "responses/types.json"}]}
//	  ]
//	}
//
// See Route for how a request is matched and how a series of answers is
// served. A test can add or replace a route with Server.Handle, for example
// to give a request a made-up 429 that Spansh has never been seen to send.
//
// A request that matches no route fails the test. When routes exist for its
// method, path and query but its body equals none of their golden files, the
// failure shows the body next to each golden. Either way the server answers
// it with 404 and no body.
//
// # Timestamps
//
// A timestamp value is a JSON string value that is wholly an RFC 3339 time,
// such as "2026-12-04T15:08:17Z", which is how Spansh writes every one.
//
// In requests, every timestamp value is replaced by TimestampPlaceholder
// before the comparison, so a request built on today's date matches a golden
// file recorded on another day.
//
// In responses, the mode decides. AsRecorded serves every file unchanged,
// for tests that run on a fixed clock set to RecordedAt. Rebased moves every
// timestamp value forward by the time passed between RecordedAt and now, for
// tests that run on the real clock, so a row recorded two hours before the
// recording is served as two hours old. A recorded value without a fraction
// of a second is served without one, rounded down. Nothing else in a
// response changes: ids and numbers keep their exact text.
//
// Options.Earlier serves a set as if it had been recorded that much earlier:
// RecordedAt and every response timestamp move back together. In Rebased
// mode that gives the same times as the set itself, which is how a test
// proves it does not depend on the age of its fixtures.
package spanshtest

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// Mode says how response timestamps are served.
type Mode int

const (
	// AsRecorded serves response files as they are, apart from any move
	// Options.Earlier asks for. For tests on a clock fixed at RecordedAt.
	AsRecorded Mode = iota
	// Rebased moves every response timestamp forward by the time passed
	// since RecordedAt. For tests on the real clock.
	Rebased
)

// unexpectedStatus answers a request that matches no route. A 4xx is never
// retried, so the failure reaches the test at once.
const unexpectedStatus = http.StatusNotFound

// Options configures a Server. The zero value serves the set as recorded.
type Options struct {
	Mode Mode
	// Earlier serves the set as if it had been recorded this much before
	// the time its manifest states. It may not be negative.
	Earlier time.Duration
	// Now is the clock Rebased mode reads at each request. Nil means
	// time.Now.
	Now func() time.Time
}

// Server is a running replay server. It is safe for concurrent use.
type Server struct {
	t          testing.TB
	srv        *httptest.Server
	fsys       fs.FS
	mode       Mode
	earlier    time.Duration
	now        func() time.Time
	recordedAt time.Time // as the manifest states it
	closeOnce  sync.Once

	mu     sync.Mutex
	routes []*route
	total  int
	byPath map[string]int
}

// New starts a server for the set in fsys and closes it when the test ends.
// A set that cannot be read, or bad options, fail the test at once.
func New(t testing.TB, fsys fs.FS, opts Options) *Server {
	t.Helper()
	if opts.Mode != AsRecorded && opts.Mode != Rebased {
		t.Fatalf("spanshtest: unknown mode %d", opts.Mode)
	}
	if opts.Earlier < 0 {
		t.Fatalf("spanshtest: Earlier is %v; it may not be negative", opts.Earlier)
	}
	recordedAt, routes, err := readSet(fsys)
	if err != nil {
		t.Fatalf("spanshtest: reading the set: %v", err)
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	s := &Server{
		t:          t,
		fsys:       fsys,
		mode:       opts.Mode,
		earlier:    opts.Earlier,
		now:        now,
		recordedAt: recordedAt,
		routes:     routes,
		byPath:     make(map[string]int),
	}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// URL is the server's base URL, such as http://127.0.0.1:12345, with no
// trailing slash.
func (s *Server) URL() string { return s.srv.URL }

// RecordedAt is when the set, as served, was recorded: the manifest's time,
// moved back by Options.Earlier. A test on a fixed clock sets it to this.
func (s *Server) RecordedAt() time.Time { return s.recordedAt.Add(-s.earlier) }

// Requests is how many requests the server has received, matched or not.
func (s *Server) Requests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.total
}

// RequestsTo is how many requests the server has received for path, matched
// or not, whatever their method, query or body.
func (s *Server) RequestsTo(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.byPath[path]
}

// Handle adds r to the server, or replaces the route that answers the same
// requests, starting its series of answers again. Its files are read from
// the server's set. A route that cannot be read fails the test at once.
func (s *Server) Handle(r Route) {
	s.t.Helper()
	rt, err := compileRoute(s.fsys, r)
	if err != nil {
		s.t.Fatalf("spanshtest: Handle(%s %s): %v", r.Method, r.Path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, old := range s.routes {
		if old.key() == rt.key() {
			s.routes[i] = rt
			return
		}
	}
	s.routes = append(s.routes, rt)
}

// Close stops the server. Later requests fail as a network error does. It
// is safe to call more than once.
func (s *Server) Close() { s.closeOnce.Do(s.srv.Close) }

// serve answers one request.
func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.t.Errorf("spanshtest: reading the body of %s %s: %v", r.Method, r.URL, err)
		w.WriteHeader(unexpectedStatus)
		return
	}
	status, payload, problem := s.match(r, body)
	if problem != "" {
		s.t.Errorf("spanshtest: %s", problem)
		w.WriteHeader(unexpectedStatus)
		return
	}
	payload = s.shift(payload)
	if payload != nil {
		w.Header().Set("Content-Type", contentType(payload))
	}
	w.WriteHeader(status)
	if _, err := w.Write(payload); err != nil {
		s.t.Errorf("spanshtest: writing the answer to %s %s: %v", r.Method, r.URL, err)
	}
}

// match counts the request and finds its answer. When there is none, it
// returns a description of the problem instead.
func (s *Server) match(r *http.Request, body []byte) (int, []byte, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.total++
	s.byPath[r.URL.Path]++

	query, err := canonicalQuery(r.URL.RawQuery)
	if err != nil {
		return 0, nil, fmt.Sprintf("%s %s: bad query: %v", r.Method, r.URL, err)
	}
	var same []*route // routes for this method, path and query
	for _, rt := range s.routes {
		if rt.method == r.Method && rt.path == r.URL.Path && rt.query == query {
			same = append(same, rt)
		}
	}
	if len(same) == 0 {
		return 0, nil, fmt.Sprintf("no recorded answer for %s %s", r.Method, r.URL)
	}
	got, err := canonicalBody(body)
	if err != nil {
		return 0, nil, fmt.Sprintf("%s %s: request body %q: %v", r.Method, r.URL, body, err)
	}
	for _, rt := range same {
		if rt.golden == got {
			status, payload := rt.next()
			return status, payload, ""
		}
	}
	msg := fmt.Sprintf("%s %s: the request body differs from every golden file for it\n got:  %s", r.Method, r.URL, got)
	for _, rt := range same {
		name := rt.file
		if name == "" {
			name = "(no body)"
		}
		msg += fmt.Sprintf("\n want: %s\n       (%s)", rt.golden, name)
	}
	return 0, nil, msg
}

// shift moves the timestamps in a response body as the mode and Earlier
// ask. A body that is not JSON, and a set served as recorded, are served
// unchanged.
func (s *Server) shift(payload []byte) []byte {
	by := -s.earlier
	if s.mode == Rebased {
		by += s.now().Sub(s.RecordedAt())
	}
	if by == 0 || payload == nil || !json.Valid(payload) {
		return payload
	}
	return rewriteTimestamps(payload, func(t time.Time, raw string) string {
		return formatLike(t.Add(by), raw)
	})
}

// contentType is the Content-Type of a response body: JSON when it parses,
// plain text otherwise.
func contentType(payload []byte) string {
	if json.Valid(payload) {
		return "application/json"
	}
	return "text/plain; charset=utf-8"
}
