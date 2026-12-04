package upstream

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeClock is a Clock that never waits. By default Sleep moves its time on
// by d. Frozen, its time stays put. With a hook, Sleep does what the hook
// does instead. Every Sleep is recorded.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	frozen bool
	hook   func(ctx context.Context, d time.Duration) error
	sleeps []time.Duration
}

// newFakeClock starts at the real time, so a context deadline set from the
// real clock lines up with the fake one.
func newFakeClock() *fakeClock { return &fakeClock{now: time.Now()} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Sleep(ctx context.Context, d time.Duration) error {
	c.mu.Lock()
	c.sleeps = append(c.sleeps, d)
	hook := c.hook
	c.mu.Unlock()
	if hook != nil {
		return hook(ctx, d)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	if !c.frozen {
		c.now = c.now.Add(d)
	}
	c.mu.Unlock()
	return nil
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func (c *fakeClock) setHook(h func(ctx context.Context, d time.Duration) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hook = h
}

func (c *fakeClock) slept() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]time.Duration(nil), c.sleeps...)
}

// step answers one request made through a script.
type step func(req *http.Request) (*http.Response, error)

// script is an http.RoundTripper that answers request n with its step n. A
// request past the last step fails the test.
type script struct {
	t     *testing.T
	mu    sync.Mutex
	steps []step
	n     int
}

func newScript(t *testing.T, steps ...step) *script {
	return &script{t: t, steps: steps}
}

func (s *script) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
	s.mu.Lock()
	i := s.n
	s.n++
	s.mu.Unlock()
	if i >= len(s.steps) {
		s.t.Errorf("unexpected request %d to %s", i+1, req.URL)
		return nil, errors.New("unexpected request")
	}
	return s.steps[i](req)
}

func (s *script) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

// answer is a step that returns the status and body.
func answer(code int, body string) step {
	return func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode:    code,
			Header:        http.Header{"Content-Type": {"application/json"}},
			Body:          io.NopCloser(strings.NewReader(body)),
			ContentLength: int64(len(body)),
			Request:       req,
		}, nil
	}
}

// errNoRoute stands in for a host that cannot be reached.
var errNoRoute = errors.New("no route to host")

// unreachable is a step that gets no response.
func unreachable(*http.Request) (*http.Response, error) { return nil, errNoRoute }

// scriptedClient returns a Client that answers from s and waits on clock.
func scriptedClient(s *script, clock Clock, opts Options) *Client {
	opts.HTTPClient = &http.Client{Transport: s}
	opts.Clock = clock
	return New(opts)
}
