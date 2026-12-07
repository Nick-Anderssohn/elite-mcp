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
	return object(omit, all...)
}

// object writes the keys of one JSON object as the game does: { "key":value,
// … }, in the order given, without the keys in omit. A verbatim value is
// written as it is.
func object(omit []string, fields ...KeyValue) string {
	parts := make([]string, 0, len(fields))
	for _, kv := range fields {
		if slices.Contains(omit, kv.Key) {
			continue
		}
		parts = append(parts, encode(kv.Key)+":"+encodeValue(kv.Value))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// verbatim is a value a builder has already written as JSON, in the game's
// spacing, such as a list of objects: object writes it as it is.
type verbatim string

// list writes a JSON list of values already written, as the game writes a
// list of objects on a journal line: [ a, b ].
func list(items []string) verbatim {
	if len(items) == 0 {
		return "[ ]"
	}
	return verbatim("[ " + strings.Join(items, ", ") + " ]")
}

// encodeValue writes v as JSON, or as it is when it is verbatim.
func encodeValue(v any) string {
	if text, ok := v.(verbatim); ok {
		return string(text)
	}
	return encode(v)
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

// Empty, given to a text field whose comment names it, writes that key with
// an empty text, where "" writes the made-up default or leaves the key out.
// The game writes a ship with no name, a login with no ident of the
// player's own and, perhaps, a legal state that way.
const Empty = "\x00empty"

// orText is or for a text field that takes Empty: it returns "" when v is
// Empty.
func orText(v, def string) string {
	if v == Empty {
		return ""
	}
	return or(v, def)
}
