package upstream

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestErrorMessages(t *testing.T) {
	cause := errors.New("the cause")
	tests := []struct {
		err  error
		want []string
	}{
		{&NetworkError{URL: testURL, Err: cause}, []string{testURL, "no response", "the cause"}},
		{&StatusError{URL: testURL, Code: 503}, []string{testURL, "503"}},
		{&TooLargeError{URL: testURL, Limit: 32}, []string{testURL, "32 bytes"}},
		{&DecodeError{URL: testURL, Err: cause}, []string{testURL, "does not decode", "the cause"}},
	}
	for _, tt := range tests {
		msg := tt.err.Error()
		for _, w := range tt.want {
			if !strings.Contains(msg, w) {
				t.Errorf("%T message %q lacks %q", tt.err, msg, w)
			}
		}
	}
	if !errors.Is(&NetworkError{Err: cause}, cause) || !errors.Is(&DecodeError{Err: cause}, cause) {
		t.Error("a wrapped cause is not reachable with errors.Is")
	}
}

// timeoutErr is a cause that says it is a timeout, as a net.Error does.
type timeoutErr struct{}

func (timeoutErr) Error() string { return "i/o timeout" }
func (timeoutErr) Timeout() bool { return true }

func TestNetworkErrorTimeout(t *testing.T) {
	tests := []struct {
		cause error
		want  bool
	}{
		{context.DeadlineExceeded, true},
		{fmt.Errorf("wrapped: %w", context.DeadlineExceeded), true},
		{timeoutErr{}, true},
		{context.Canceled, false},
		{errNoRoute, false},
	}
	for _, tt := range tests {
		if got := (&NetworkError{Err: tt.cause}).Timeout(); got != tt.want {
			t.Errorf("Timeout() with cause %v = %t, want %t", tt.cause, got, tt.want)
		}
	}
}
