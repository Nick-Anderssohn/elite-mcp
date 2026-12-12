package livecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The check of the signal decoding: every FSSSignalDiscovered line of a
// journal folder, decoded through journal, against the raw lines of that kind
// counted here, from the raw bytes, with no decoder, so a decoder that reads
// nothing cannot pass on a folder that has signal lines.
//
// What it compares is fixed by the plan of cycle 32, contract 7.1, and may
// not change to get a pass:
//
//   - lines: the SignalDiscovered events decoded. raw_lines: the raw
//     FSSSignalDiscovered lines of the files the reader reads.
//   - named: the events that give a name. raw_named: the raw lines whose
//     SignalType is on commander.AllSignalTypes and is not a carrier's, and
//     whose SignalName or SignalName_Localised is a text that is not empty or
//     only spaces.
//   - carriers: the events of a carrier's type. raw_carriers: the raw lines
//     of one. carrier_names: the events of a carrier's type that give a name.
//   - sources: the events that give seconds left. raw_sources: the raw lines
//     whose TimeRemaining is a number.
//   - incomplete: the events with no address or no type. unlisted_types: the
//     events whose type the closed list lacks, reported here and asserted by
//     the symbol check.
//   - source_keys_on_other_types: the raw lines whose SignalType is not USS
//     and that hold any key of a signal source. It is reported and never
//     asserted: above 0 it says the game writes a key of a signal source on
//     another kind of line, which the state does not keep, and a person must
//     look.
//
// It passes when lines, named, carriers and sources each equal their raw
// figure, and carrier_names and incomplete are 0. It passes with no signal
// line. A carrier's name is another player's: the check reads none into
// anything it keeps, and prints counts only.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same: no signal line was written while
// the reader read. A taking that is not is taken again, at most signalsTries
// times in all; the last is judged.

// The event name of the signal line, as the game writes it, and the keys the
// check reads of its raw lines.
const (
	eventSignal = "FSSSignalDiscovered"

	keySignalType          = "SignalType"
	keySignalName          = "SignalName"
	keySignalNameLocalised = "SignalName_Localised"
	keyTimeRemaining       = "TimeRemaining"

	// signalTypeUSS is the type of an unidentified signal source.
	signalTypeUSS = "USS"
)

// signalSourceKeys are the keys of a signal source that the state keeps only
// on a line of type USS.
var signalSourceKeys = []string{"USSType", "ThreatLevel", keyTimeRemaining, "SpawningFaction", "SpawningState", "SpawningPower", "OpposingPower"}

// signalsTries is the most times the folder is taken.
const signalsTries = 3

// signalsCount is what the check found, in counts.
type signalsCount struct {
	Lines                  int // SignalDiscovered events decoded
	RawLines               int // raw FSSSignalDiscovered lines
	Named                  int // events that give a name
	RawNamed               int // raw lines of a listed type that is not a carrier's, with a name that is a text
	Carriers               int // events of a carrier's type
	RawCarriers            int // raw lines of a carrier's type
	CarrierNames           int // events of a carrier's type that give a name
	Sources                int // events that give seconds left
	RawSources             int // raw lines whose TimeRemaining is a number
	Incomplete             int // events with no address or no type
	UnlistedTypes          int // events whose type the closed list lacks; reported
	SourceKeysOnOtherTypes int // raw lines not of type USS that hold a key of a signal source; reported
}

// String is the one line the check logs. It holds counts only.
func (c signalsCount) String() string {
	return fmt.Sprintf("live signals: lines=%d raw_lines=%d named=%d raw_named=%d carriers=%d raw_carriers=%d carrier_names=%d "+
		"sources=%d raw_sources=%d incomplete=%d unlisted_types=%d source_keys_on_other_types=%d",
		c.Lines, c.RawLines, c.Named, c.RawNamed, c.Carriers, c.RawCarriers, c.CarrierNames,
		c.Sources, c.RawSources, c.Incomplete, c.UnlistedTypes, c.SourceKeysOnOtherTypes)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes. unlisted_types and source_keys_on_other_types are
// never asserted.
func (c signalsCount) failures() []string {
	var out []string
	for _, p := range []struct {
		what       string
		given, raw int
	}{
		{"signal lines", c.Lines, c.RawLines},
		{"named signal lines", c.Named, c.RawNamed},
		{"carrier lines", c.Carriers, c.RawCarriers},
		{"signal lines with seconds left", c.Sources, c.RawSources},
	} {
		if p.given != p.raw {
			out = append(out, fmt.Sprintf("the reader gave %d %s, and the raw lines hold %d", p.given, p.what, p.raw))
		}
	}
	if c.CarrierNames > 0 {
		out = append(out, fmt.Sprintf("%d signal events of a carrier's type give a name", c.CarrierNames))
	}
	if c.Incomplete > 0 {
		out = append(out, fmt.Sprintf("%d signal events have no address or no type", c.Incomplete))
	}
	return out
}

// rawSignals is what the raw signal lines of a folder hold, in counts.
type rawSignals struct {
	lines, named, carriers, sources, sourceKeysOnOtherTypes int
}

// checkSignalsFolder reads the journal folder dir, raw and through journal,
// and checks it, taking it again while a signal line was written during the
// reading, at most signalsTries times in all.
func checkSignalsFolder(ctx context.Context, dir string) (signalsCount, error) {
	var c signalsCount
	for range signalsTries {
		before, err := countRawSignals(dir)
		if err != nil {
			return signalsCount{}, err
		}
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return signalsCount{}, err
		}
		after, err := countRawSignals(dir)
		if err != nil {
			return signalsCount{}, err
		}
		c = countSignals(batches)
		c.RawLines, c.RawNamed, c.RawCarriers, c.RawSources = after.lines, after.named, after.carriers, after.sources
		c.SourceKeysOnOtherTypes = after.sourceKeysOnOtherTypes
		if before == after {
			break
		}
	}
	return c, nil
}

// countSignals counts the signal events of batches. It reads every event the
// reader decoded, whatever its file: the raw count reads the same files. It
// keeps no name, only whether one was given.
func countSignals(batches []commander.Batch) signalsCount {
	var c signalsCount
	for _, b := range batches {
		for _, e := range b.Events {
			s, ok := e.(commander.SignalDiscovered)
			if !ok {
				continue
			}
			c.Lines++
			carrier := s.Type.Given && commander.IsCarrierSignalType(s.Type.Value)
			if s.Name.Given {
				c.Named++
				if carrier {
					c.CarrierNames++
				}
			}
			if carrier {
				c.Carriers++
			}
			if s.SecondsLeft.Given {
				c.Sources++
			}
			if !s.Address.Given || !s.Type.Given {
				c.Incomplete++
			}
			if s.Type.Given && !commander.SignalTypeListed(s.Type.Value) {
				c.UnlistedTypes++
			}
		}
	}
	return c
}

// countRawSignals counts the raw signal lines of every journal file of dir
// that the reader reads.
func countRawSignals(dir string) (rawSignals, error) {
	files, _, err := rawJournals(dir)
	if err != nil {
		return rawSignals{}, err
	}
	var r rawSignals
	for name, data := range files {
		if !readerReads(name) {
			continue
		}
		r.add(rawSignalsOf(data))
	}
	return r, nil
}

// add adds the counts of d to r.
func (r *rawSignals) add(d rawSignals) {
	r.lines += d.lines
	r.named += d.named
	r.carriers += d.carriers
	r.sources += d.sources
	r.sourceKeysOnOtherTypes += d.sourceKeysOnOtherTypes
}

// rawSignalsOf counts the signal lines of one journal file. As the reader
// does, it reads only whole lines, those that end in a line end, and skips a
// line that is not a JSON object with an event name. A type is compared as
// the line writes it; a type that is not a text is none.
func rawSignalsOf(data []byte) rawSignals {
	data = bytes.TrimPrefix(data, byteOrderMark)
	end := bytes.LastIndexByte(data, '\n')
	if end < 0 {
		return rawSignals{}
	}
	var r rawSignals
	for line := range bytes.SplitSeq(data[:end], []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(line, &fields) != nil || stringOf(fields["event"]) != eventSignal {
			continue
		}
		r.lines++
		signalType := stringOf(fields[keySignalType])
		if commander.SignalTypeListed(signalType) && !commander.IsCarrierSignalType(signalType) &&
			(holdsRawText(fields[keySignalName]) || holdsRawText(fields[keySignalNameLocalised])) {
			r.named++
		}
		if commander.IsCarrierSignalType(signalType) {
			r.carriers++
		}
		if isRawNumber(fields[keyTimeRemaining]) {
			r.sources++
		}
		if signalType != signalTypeUSS {
			for _, key := range signalSourceKeys {
				if _, ok := fields[key]; ok {
					r.sourceKeysOnOtherTypes++
					break
				}
			}
		}
	}
	return r
}

// holdsRawText says whether a raw value is a JSON text that is not empty or
// only spaces.
func holdsRawText(raw json.RawMessage) bool {
	return strings.TrimSpace(stringOf(raw)) != ""
}

// isRawNumber says whether a raw value is a JSON number.
func isRawNumber(raw json.RawMessage) bool {
	var v any
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return false
	}
	_, ok := v.(float64)
	return ok
}

// TestLiveSignals runs the check of the signal decoding over the real journal
// folder. It passes when every signal line was decoded, every name, carrier
// and time left the raw lines hold was given, no carrier's name was given,
// and no event lacks its address or its type. It logs one line of counts, and
// on a failure counts only.
func TestLiveSignals(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkSignalsFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
