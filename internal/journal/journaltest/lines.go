package journaltest

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// The builders. There is one for each kind of line the journal reader
// decodes. Each writes the line with the game's own key names, in the
// game's order and spacing, and takes only the values a test cares about: a
// zero value means the made-up default. Omit leaves keys out, the timestamp
// and the event name included, for a test of a line that lacks them.
//
// Every builder also writes Unread keys the reader does not read, so that a
// test of the reader always has unknown keys on its lines.

// Made-up defaults.
const (
	DefaultCommander   = "Test Pilot"
	DefaultFID         = "F0000001"
	DefaultGameVersion = "4.4.2.1"
)

// DefaultTime is the timestamp a builder writes when none is given.
var DefaultTime = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// Unread are the keys, with their values, that every builder writes and
// the reader does not read.
var Unread = []KeyValue{
	{"Unread_Text", "made up"},
	{"Unread_Nested", map[string]any{"List": []any{1, 2.5, "three"}, "Flag": true}},
}

// KeyValue is one key of a line and its value.
type KeyValue struct {
	Key   string
	Value any
}

// Fileheader is the first line of every journal file.
type Fileheader struct {
	At          time.Time
	Part        int    // 0 means 1
	GameVersion string // "" means DefaultGameVersion
	Omit        []string
}

// Line returns the line.
func (h Fileheader) Line() string {
	return build(h.At, "Fileheader", h.Omit,
		KeyValue{"part", or(h.Part, 1)},
		KeyValue{"language", "English/UK"},
		KeyValue{"Odyssey", true},
		KeyValue{"gameversion", or(h.GameVersion, DefaultGameVersion)},
		KeyValue{"build", "r000000/r0 "},
	)
}

// Commander is the line the game writes when the player chooses a
// commander.
type Commander struct {
	At   time.Time
	FID  string // "" means DefaultFID
	Name string // "" means DefaultCommander
	Omit []string
}

// Line returns the line.
func (c Commander) Line() string {
	return build(c.At, "Commander", c.Omit,
		KeyValue{"FID", or(c.FID, DefaultFID)},
		KeyValue{"Name", or(c.Name, DefaultCommander)},
	)
}

// build writes a line as the game does: { "timestamp":"…", "event":"…",
// "key":value, … }, with the given keys, then the Unread keys, and without
// the keys in omit.
func build(at time.Time, event string, omit []string, fields ...KeyValue) string {
	if at.IsZero() {
		at = DefaultTime
	}
	all := []KeyValue{
		{"timestamp", at.UTC().Format(time.RFC3339)},
		{"event", event},
	}
	all = append(all, fields...)
	all = append(all, Unread...)
	parts := make([]string, 0, len(all))
	for _, kv := range all {
		if slices.Contains(omit, kv.Key) {
			continue
		}
		parts = append(parts, encode(kv.Key)+":"+encode(kv.Value))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// encode writes v as JSON, with no HTML escaping, as the game writes it.
func encode(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic("journaltest: a builder was given a value JSON cannot hold: " + err.Error())
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// or returns v, or def when v is the zero value.
func or[T comparable](v, def T) T {
	var zero T
	if v == zero {
		return def
	}
	return v
}
