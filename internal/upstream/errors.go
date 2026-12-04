package upstream

import (
	"context"
	"errors"
	"fmt"
)

// The errors below let a caller tell the four ways a call can fail. They
// carry data; their Error methods are for logs. A caller that cannot tell
// them apart has a bug: a request built with a bad URL or a body that does
// not encode is reported as a plain error, because no retry or later call
// can fix it.

// NetworkError reports that no HTTP response arrived: the host could not be
// reached, the connection broke, an attempt timed out, or the caller's
// context ended, including while the call waited its turn.
type NetworkError struct {
	URL string // the request URL
	Err error  // the cause
}

func (e *NetworkError) Error() string {
	return fmt.Sprintf("upstream: %s: no response: %v", e.URL, e.Err)
}

func (e *NetworkError) Unwrap() error { return e.Err }

// Timeout reports whether the request ran out of time, either its own
// attempt timeout or the caller's deadline.
func (e *NetworkError) Timeout() bool {
	if errors.Is(e.Err, context.DeadlineExceeded) {
		return true
	}
	var t interface{ Timeout() bool }
	return errors.As(e.Err, &t) && t.Timeout()
}

// StatusError reports that the server answered with a status outside 2xx.
type StatusError struct {
	URL  string // the request URL
	Code int    // the HTTP status code, for example 429
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("upstream: %s: HTTP status %d", e.URL, e.Code)
}

// TooLargeError reports that a response body was larger than the client's
// MaxBodyBytes. The body was not decoded.
type TooLargeError struct {
	URL   string // the request URL
	Limit int64  // the cap, in bytes, that the body exceeded
}

func (e *TooLargeError) Error() string {
	return fmt.Sprintf("upstream: %s: response larger than %d bytes", e.URL, e.Limit)
}

// DecodeError reports that a response body is not JSON, or not JSON of the
// shape the caller asked for.
type DecodeError struct {
	URL string // the request URL
	Err error  // the decoder's error
}

func (e *DecodeError) Error() string {
	return fmt.Sprintf("upstream: %s: response does not decode: %v", e.URL, e.Err)
}

func (e *DecodeError) Unwrap() error { return e.Err }
