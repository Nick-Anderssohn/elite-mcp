package journal

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestEventName checks the cheap read of a line's event name, which decides
// whether the line is decoded at all.
func TestEventName(t *testing.T) {
	for line, want := range map[string]string{
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Commander", "Name":"Test Pilot" }`: "Commander",
		`{"event":"Commander"}`: "Commander",
		`{ "a":{"event":"Inner","b":[1,{"c":[]}]}, "event":"Outer" }`:               "Outer",
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Commander", "Name":` + "\n": "Commander",
	} {
		if got, ok := eventName([]byte(line)); !ok || got != want {
			t.Errorf("eventName(%s) = %q, %v; want %q", line, got, ok, want)
		}
	}
	for _, line := range []string{
		``,
		`not JSON`,
		`["event","Commander"]`,
		`{ "timestamp":"2026-12-01T18:00:00Z" }`,
		`{ "event":12 }`,
		`{ "event":"" }`,
		`{ "event":null }`,
		`{ "a":{"event":"Inner"} }`,
		`{ "a":[1,2`,
		`"event"`,
	} {
		if got, ok := eventName([]byte(line)); ok {
			t.Errorf("eventName(%s) = %q, want no name", line, got)
		}
	}
}

// TestRealWaitEndsWithTheContext checks the wait used when Options.Wait is
// nil, without waiting: a wait whose context has ended returns at once with
// the context's error.
func TestRealWaitEndsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := realWait(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("realWait with an ended context = %v, want context.Canceled", err)
	}
	if err := realWait(t.Context(), 0); err != nil {
		t.Errorf("realWait of no time = %v, want nil", err)
	}
	if New(Options{}).wait == nil {
		t.Errorf("New with no Wait left the Reader with none")
	}
}
