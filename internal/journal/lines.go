package journal

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// bom is a UTF-8 byte-order mark, stripped from the start of a file.
var bom = []byte{0xEF, 0xBB, 0xBF}

// wholeLines returns the part of data up to and including its last line
// end, which is all a read may hand over: what follows it is a line the
// game is still writing, read again next time.
func wholeLines(data []byte) []byte {
	return data[:bytes.LastIndexByte(data, '\n')+1]
}

// eachLine calls fn with each line of data, without its line end. CR LF and
// LF are both line ends. Blank lines are skipped. data must end in a line
// end, as wholeLines leaves it.
func eachLine(data []byte, fn func(line []byte)) {
	for len(data) > 0 {
		i := bytes.IndexByte(data, '\n')
		line := bytes.TrimSuffix(data[:i], []byte{'\r'})
		data = data[i+1:]
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		fn(line)
	}
}

// eventName reads the value of a line's top-level "event" key without
// parsing the rest of the line, as lineHead does.
func eventName(line []byte) (name string, ok bool) {
	name, _, ok = lineHead(line)
	return name, ok
}

// lineHead reads the value of a line's top-level "event" key without parsing
// the rest of the line: it stops as soon as it has the name, which the game
// writes second. ok is false when the line is not a JSON object or has no
// event name before it stops being one.
//
// at is the line's time, taken from its "timestamp" key when that key comes
// before the event's name, as the game writes it first. It is read from the
// tokens read on the way to the name and from nothing after it, so a line
// that has no decoder is still read no further than its name. at is zero
// when ok is false, when the timestamp comes after the name, and when it is
// not a time.
func lineHead(line []byte) (name string, at time.Time, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return "", time.Time{}, false
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", time.Time{}, false
		}
		key, isKey := tok.(string)
		if !isKey {
			return "", time.Time{}, false // the object ended with no event key
		}
		if key == "event" {
			tok, err := dec.Token()
			name, isString := tok.(string)
			if err != nil || !isString || name == "" {
				return "", time.Time{}, false
			}
			return name, at, true
		}
		tok, err = dec.Token()
		if err != nil {
			return "", time.Time{}, false
		}
		if stamp, isString := tok.(string); isString && key == "timestamp" {
			if t, err := time.Parse(time.RFC3339, stamp); err == nil {
				at = t.UTC()
			}
		}
		if !skipRest(dec, tok) {
			return "", time.Time{}, false
		}
	}
}

// skipRest reads past the rest of a value whose first token, tok, has been
// read, of any depth.
func skipRest(dec *json.Decoder, tok json.Token) bool {
	depth := 0
	for {
		switch tok {
		case json.Delim('{'), json.Delim('['):
			depth++
		case json.Delim('}'), json.Delim(']'):
			depth--
		}
		if depth == 0 {
			return true
		}
		var err error
		if tok, err = dec.Token(); err != nil {
			return false
		}
	}
}

// field is one key of a raw line as a decoder reads it: its value, and
// whether the line held it. A null value is not given.
type field[T any] struct {
	Value T
	Given bool
}

// UnmarshalJSON decodes the value, which must be of the field's type: an id
// into a 64-bit integer, never through a float.
func (f *field[T]) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*f = field[T]{}
		return nil
	}
	if err := json.Unmarshal(data, &f.Value); err != nil {
		return err
	}
	f.Given = true
	return nil
}

// opt returns the field as a value the line may leave out.
func (f field[T]) opt() commander.Opt[T] {
	return commander.Opt[T]{Value: f.Value, Given: f.Given}
}

// given is how a decoder checks the fields it requires.
func (f field[T]) given() bool { return f.Given }

// required reports whether every field is given.
func required(fields ...interface{ given() bool }) bool {
	for _, f := range fields {
		if !f.given() {
			return false
		}
	}
	return true
}

// The rules below read one key's raw value apart from the rest of its line,
// so that no value of the key drops the line or the part of it the key sits
// in. The decoders of every file share them.

// loosely reads one key's raw value as a T, apart from the rest of its line:
// not given when the line lacks the key, holds null, or holds a value that
// is not a T.
func loosely[T any](raw json.RawMessage) commander.Opt[T] {
	var f field[T]
	if len(raw) == 0 || json.Unmarshal(raw, &f) != nil {
		return commander.Opt[T]{}
	}
	return f.opt()
}

// present reports whether a line holds a key, with a value that is not
// null.
func present(raw json.RawMessage) bool {
	return len(raw) > 0 && string(raw) != "null"
}

// text returns a text that holds more than spaces, as the line writes it;
// an empty text, or one of only spaces, is not given.
func text(t commander.Opt[string]) commander.Opt[string] {
	if !t.Given || strings.TrimSpace(t.Value) == "" {
		return commander.Opt[string]{}
	}
	return t
}

// displayText is the one rule for the twin of a value the game can write as
// a symbol of the form "$…;": a key of the same name with _Localised at its
// end, which holds the text a player sees. The twin gives a display text when
// it holds a JSON text that is not empty or only spaces, and the display text
// is that text as the line writes it. A line without the key, null, an empty
// text, a text of only spaces and a value of any other JSON type give none.
// The twin is read as a raw value, apart from the rest of its line, so that
// no value of it drops the line or the part of it the twin sits in.
//
// Besides the twins of a system's government and security and the
// StationGovernment_Localised of Docked, Location and CarrierJump, which
// localised reads, and the Name_Localised of an entry of a crime line's
// Jurisdictions list, which jurisdictionName reads in place of its Name in
// the same way, twelve twins are read through it, each given beside the
// plain value and never in its place: StationName_Localised of Docked,
// Location and Undocked; Name_Localised of each mission of the three lists of
// Missions; Stake_Localised of both sides of each conflict of a place line;
// ValueStr_Localised of each modified value of a Loadout module and of
// EngineerCraft; Type_Localised of MarketBuy and MarketSell, beside the
// commodity's code; in Market.json, StationName_Localised of the file and
// Name_Localised and Category_Localised of each item; Genus_Localised,
// Species_Localised and Variant_Localised of ScanOrganic and of each item of
// SellOrganicData's BioData, beside their symbols; and Genus_Localised of
// each entry of SAASignalsFound's Genuses, beside its symbol. The names and
// places of those keys are those the community's journal schemas give
// (jixxed/ed-journal-schemas, commit 128c100, read on 2026-12-11), and of the
// exobiology lines' those of Frontier's journal manual v38 and its examples.
func displayText(raw json.RawMessage) commander.Opt[string] {
	return text(loosely[string](raw))
}

// localised returns the _Localised text of a symbol, or the symbol when the
// line has no such text. Nothing compares the government or the security, so
// the display text takes the symbol's place.
func localised(localisedRaw, symbolRaw json.RawMessage) commander.Opt[string] {
	if t := displayText(localisedRaw); t.Given {
		return t
	}
	return text(loosely[string](symbolRaw))
}

// stamped is the timestamp every line carries, which every event keeps. A
// decoder's raw line embeds it.
type stamped struct {
	Timestamp field[time.Time] `json:"timestamp"`
}

// stamp returns the line's time, in UTC, as an event carries it.
func (s stamped) stamp() commander.Stamp {
	return commander.Stamp{At: s.Timestamp.Value.UTC()}
}

// decodeHeader decodes a Fileheader line, the first line of every journal
// file. ok is false when the line has no timestamp.
func decodeHeader(line []byte) (h commander.Header, ok bool) {
	var raw struct {
		stamped
		Part        field[int]    `json:"part"`
		GameVersion field[string] `json:"gameversion"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return commander.Header{}, false
	}
	return commander.Header{
		Known:       true,
		Started:     raw.stamp().At,
		GameVersion: raw.GameVersion.Value,
		Part:        raw.Part.Value,
	}, true
}
