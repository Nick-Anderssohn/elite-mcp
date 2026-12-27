package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	neturl "net/url"
	"sync/atomic"
	"time"
)

// The defaults for the zero values of Options.
const (
	DefaultTimeout      = 15 * time.Second
	DefaultMinInterval  = 1 * time.Second
	DefaultMaxBodyBytes = 16 << 20
)

// retryDelay is how long the client waits before its one retry.
const retryDelay = 2 * time.Second

// The content types of the bodies the client sends.
const (
	typeJSON = "application/json"
	typeForm = "application/x-www-form-urlencoded"
)

// drainBytes is how much of an error response's body is read and dropped.
const drainBytes = 64 << 10

// Options configures a Client. A zero or negative duration or size means its
// default.
type Options struct {
	// UserAgent is the whole User-Agent header of every request. Empty sends
	// no User-Agent at all.
	UserAgent    string
	Timeout      time.Duration // per attempt; default DefaultTimeout
	MinInterval  time.Duration // between request starts; default DefaultMinInterval
	MaxBodyBytes int64         // default DefaultMaxBodyBytes
	HTTPClient   *http.Client  // nil means a new one
	Clock        Clock         // nil means the real clock
}

// Client makes JSON requests. It is safe for concurrent use; every caller
// shares one pacing gate.
type Client struct {
	userAgent string
	timeout   time.Duration
	maxBody   int64
	http      *http.Client
	formHTTP  *http.Client // http, but for following no redirect
	clock     Clock
	gate      *gate
}

// New returns a Client with opts' zero values replaced by their defaults.
func New(opts Options) *Client {
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultTimeout
	}
	if opts.MinInterval <= 0 {
		opts.MinInterval = DefaultMinInterval
	}
	if opts.MaxBodyBytes <= 0 {
		opts.MaxBodyBytes = DefaultMaxBodyBytes
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{}
	}
	if opts.Clock == nil {
		opts.Clock = realClock{}
	}
	// Following a redirect can send a form's body a second time.
	formHTTP := *opts.HTTPClient
	formHTTP.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{
		userAgent: opts.UserAgent,
		timeout:   opts.Timeout,
		maxBody:   opts.MaxBodyBytes,
		http:      opts.HTTPClient,
		formHTTP:  &formHTTP,
		clock:     opts.Clock,
		gate:      &gate{clock: opts.Clock, interval: opts.MinInterval},
	}
}

// outgoing is one request as the client sends it. An empty contentType means
// that it has no body.
type outgoing struct {
	http        *http.Client
	method, url string
	contentType string
	body        []byte
}

// GetJSON sends a GET to url and decodes the JSON response into out.
func (c *Client) GetJSON(ctx context.Context, url string, out any) error {
	return c.do(ctx, outgoing{http: c.http, method: http.MethodGet, url: url}, true, out)
}

// PostJSON sends body, encoded as JSON, to url and decodes the JSON response
// into out.
func (c *Client) PostJSON(ctx context.Context, url string, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("upstream: encode request body for %s: %w", url, err)
	}
	return c.do(ctx, outgoing{http: c.http, method: http.MethodPost, url: url, contentType: typeJSON, body: b}, true, out)
}

// PostForm sends form to url as a form body, and decodes the JSON response
// into out. It is for a request that must not be made twice: it is sent once,
// whatever fails, and no redirect is followed, so a 3xx is a *StatusError.
// MayHaveTaken says of its error whether the server may have acted on it.
func (c *Client) PostForm(ctx context.Context, url string, form neturl.Values, out any) error {
	return c.do(ctx, outgoing{
		http: c.formHTTP, method: http.MethodPost, url: url, contentType: typeForm, body: []byte(form.Encode()),
	}, false, out)
}

// do runs the call: an attempt, then, when again allows it, at most one retry,
// then the decode.
func (c *Client) do(ctx context.Context, o outgoing, again bool, out any) error {
	// A request that cannot be built is the caller's bug. Find it before
	// taking a turn at the gate.
	if _, err := http.NewRequest(o.method, o.url, nil); err != nil {
		return fmt.Errorf("upstream: build request: %w", err)
	}

	data, err := c.attempt(ctx, o)
	if err != nil && again && c.shouldRetry(ctx, err) {
		if c.clock.Sleep(ctx, retryDelay) == nil {
			data, err = c.attempt(ctx, o)
		}
	}
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, out); err != nil {
		return &DecodeError{URL: o.url, Err: err}
	}
	return nil
}

// shouldRetry reports whether a failed attempt earns the one retry: it got
// no response or a 5xx, and the caller's context is alive with more than the
// retry delay left on it.
func (c *Client) shouldRetry(ctx context.Context, err error) bool {
	switch e := err.(type) {
	case *NetworkError:
	case *StatusError:
		if e.Code < 500 || e.Code > 599 {
			return false
		}
	default:
		return false
	}
	if ctx.Err() != nil {
		return false
	}
	if deadline, ok := ctx.Deadline(); ok && deadline.Sub(c.clock.Now()) <= retryDelay {
		return false
	}
	return true
}

// attempt waits its turn and makes one request. It returns the whole body
// of a 2xx response.
func (c *Client) attempt(ctx context.Context, o outgoing) ([]byte, error) {
	if err := c.gate.wait(ctx); err != nil {
		return nil, &NetworkError{URL: o.url, Err: err, NeverLeft: true}
	}

	// WithTimeout keeps the parent's deadline when it is the sooner one, so
	// the attempt gets the smaller of Timeout and the time left.
	actx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	var r io.Reader
	if o.contentType != "" {
		r = bytes.NewReader(o.body)
	}
	var left departure
	req, err := http.NewRequestWithContext(left.watch(actx), o.method, o.url, r)
	if err != nil {
		return nil, fmt.Errorf("upstream: build request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	if o.contentType != "" {
		req.Header.Set("Content-Type", o.contentType)
	}

	resp, err := o.http.Do(req)
	if err != nil {
		return nil, &NetworkError{URL: o.url, Err: err, NeverLeft: left.never()}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		// Read a little of the body so the connection can be reused.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, drainBytes))
		return nil, &StatusError{URL: o.url, Code: resp.StatusCode}
	}
	if resp.ContentLength > c.maxBody {
		return nil, &TooLargeError{URL: o.url, Limit: c.maxBody}
	}
	// Read one byte past the cap, so a body over it is reported as too
	// large rather than cut short and reported as bad JSON.
	data, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBody+1))
	if err != nil {
		return nil, &NetworkError{URL: o.url, Err: err}
	}
	if int64(len(data)) > c.maxBody {
		return nil, &TooLargeError{URL: o.url, Limit: c.maxBody}
	}
	return data, nil
}

// departure learns whether a request can have left: a connection is looked
// for first, and nothing is written before there is one.
type departure struct {
	sought, connected atomic.Bool
}

// watch returns ctx with d following the request made with it.
func (d *departure) watch(ctx context.Context) context.Context {
	return httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GetConn: func(string) { d.sought.Store(true) },
		GotConn: func(httptrace.GotConnInfo) { d.connected.Store(true) },
	})
}

// never reports whether the failed request is known not to have left. An HTTP
// client that does not say when it looks for a connection is not known to have
// sent nothing.
func (d *departure) never() bool { return d.sought.Load() && !d.connected.Load() }
