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

// TestLineHead checks that the cheap read of a line's name also gives the
// line's time, from the timestamp the game writes before the name, and from
// nothing after it.
func TestLineHead(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		line   string
		name   string
		at     time.Time
		reason string
	}{
		{`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Music", "MusicTrack":"NoTrack" }`, "Music", at, "a time before the name"},
		{`{ "timestamp":"2026-12-01T19:00:00+01:00", "event":"Music" }`, "Music", at, "a time with a zone, given in UTC"},
		{`{ "event":"Music", "timestamp":"2026-12-01T18:00:00Z" }`, "Music", time.Time{}, "a time after the name is not read"},
		{`{ "timestamp":"yesterday", "event":"Music" }`, "Music", time.Time{}, "a timestamp that is not a time"},
		{`{ "timestamp":1764612000, "event":"Music" }`, "Music", time.Time{}, "a timestamp that is a number"},
		{`{ "timestamp":{"at":"2026-12-01T18:00:00Z"}, "event":"Music" }`, "Music", time.Time{}, "a timestamp that is an object"},
		{`{ "a":{"timestamp":"2026-12-01T18:00:00Z"}, "event":"Music" }`, "Music", time.Time{}, "a nested timestamp"},
		{`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ReceiveText", "From":"Made Up", "Message":` + "\n", "ReceiveText", at, "a line cut after its name"},
	} {
		name, got, ok := lineHead([]byte(tc.line))
		if !ok || name != tc.name || !got.Equal(tc.at) || got.Location() != time.UTC {
			t.Errorf("%s: lineHead(%s) = %q, %v, %v; want %q, %v in UTC, true", tc.reason, tc.line, name, got, ok, tc.name, tc.at)
		}
	}
	for _, line := range []string{
		`{ "timestamp":"2026-12-01T18:00:00Z" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":12 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":`,
		`{ "timestamp":`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "a":[1,`,
	} {
		if name, got, ok := lineHead([]byte(line)); ok || !got.IsZero() || name != "" {
			t.Errorf("lineHead(%s) = %q, %v, %v; want nothing", line, name, got, ok)
		}
	}
}
