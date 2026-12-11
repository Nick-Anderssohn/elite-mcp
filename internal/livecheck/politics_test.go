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

// The check of the politics decoding: every place line of a journal folder,
// Location, FSDJump and CarrierJump, decoded through journal, against the
// raw lines of the same three kinds that hold the key of each part of the
// politics. The raw figures are counted here, from the raw bytes, with no
// decoder, so a decoder that reads nothing cannot pass.
//
// What it compares is fixed by the plan of cycle 28, contract 10.2, and may
// not change to get a pass:
//
//   - lines: the place events decoded.
//   - powerplay, factions, conflicts: the place events whose Powerplay part,
//     factions and conflicts are given; unreadable: the parts, over every
//     place event, that could not be read.
//   - raw_powerplay, raw_factions, raw_conflicts: the raw place lines, in the
//     files the reader reads, that hold the key PowerplayState, Factions and
//     Conflicts, whatever its value.
//
// It passes when unreadable is 0 and each given figure equals its raw
// figure.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same: no place line was written while
// the reader read. A taking that is not is taken again, at most
// politicsTries times in all; the last is judged.

// The event names of the place lines, as the game writes them, and the keys
// of the three parts of their politics.
const (
	eventLocation    = "Location"
	eventFSDJump     = "FSDJump"
	eventCarrierJump = "CarrierJump"

	keyPowerplayState = "PowerplayState"
	keyFactions       = "Factions"
	keyConflicts      = "Conflicts"
)

// politicsTries is the most times the folder is taken.
const politicsTries = 3

// politicsCount is what the check found, in counts.
type politicsCount struct {
	Lines        int // place events decoded
	Powerplay    int // of those, the ones whose Powerplay part is given
	Factions     int // the ones whose factions are given
	Conflicts    int // the ones whose conflicts are given
	RawPowerplay int // raw place lines that hold PowerplayState
	RawFactions  int // raw place lines that hold Factions
	RawConflicts int // raw place lines that hold Conflicts
	Unreadable   int // parts, over every place event, that could not be read
}

// String is the one line the check logs. It holds counts only.
func (c politicsCount) String() string {
	return fmt.Sprintf("live politics: lines=%d powerplay=%d factions=%d conflicts=%d raw_powerplay=%d raw_factions=%d raw_conflicts=%d unreadable=%d",
		c.Lines, c.Powerplay, c.Factions, c.Conflicts, c.RawPowerplay, c.RawFactions, c.RawConflicts, c.Unreadable)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes.
func (c politicsCount) failures() []string {
	var out []string
	if c.Unreadable > 0 {
		out = append(out, fmt.Sprintf("%d parts of the politics of place lines could not be read", c.Unreadable))
	}
	for _, p := range []struct {
		part       string
		given, raw int
	}{
		{"Powerplay parts", c.Powerplay, c.RawPowerplay},
		{"factions", c.Factions, c.RawFactions},
		{"conflicts", c.Conflicts, c.RawConflicts},
	} {
		if p.given != p.raw {
			out = append(out, fmt.Sprintf("%d place lines gave their %s, and %d raw place lines hold the key", p.given, p.part, p.raw))
		}
	}
	return out
}

// rawPlaces is what the raw place lines of a folder hold, in counts.
type rawPlaces struct {
	lines, powerplay, factions, conflicts int
}

// checkPoliticsFolder reads the journal folder dir, raw and through journal,
// and checks it, taking it again while a place line was written during the
// reading, at most politicsTries times in all.
func checkPoliticsFolder(ctx context.Context, dir string) (politicsCount, error) {
	var c politicsCount
	for range politicsTries {
		before, err := countRawPlaces(dir)
		if err != nil {
			return politicsCount{}, err
		}
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return politicsCount{}, err
		}
		after, err := countRawPlaces(dir)
		if err != nil {
			return politicsCount{}, err
		}
		c = countPolitics(batches)
		c.RawPowerplay, c.RawFactions, c.RawConflicts = after.powerplay, after.factions, after.conflicts
		if before == after {
			break
		}
	}
	return c, nil
}

// countPolitics counts the place events of batches and the parts of their
// politics. It reads every event the reader decoded, whatever its file:
// the raw count reads the same files.
func countPolitics(batches []commander.Batch) politicsCount {
	var c politicsCount
	for _, b := range batches {
		for _, e := range b.Events {
			var p commander.Politics
			switch e := e.(type) {
			case commander.Located:
				p = e.Politics
			case commander.Jumped:
				p = e.Politics
			case commander.CarrierJumped:
				p = e.Politics
			default:
				continue
			}
			c.Lines++
			for _, part := range []struct {
				state commander.Part
				given *int
			}{
				{p.PowerplayPart, &c.Powerplay},
				{p.FactionsPart, &c.Factions},
				{p.ConflictsPart, &c.Conflicts},
			} {
				switch part.state {
				case commander.PartGiven:
					*part.given++
				case commander.PartUnreadable:
					c.Unreadable++
				}
			}
		}
	}
	return c
}

// countRawPlaces counts the raw place lines of every journal file of dir
// that the reader reads, and those of them that hold the key of each part.
func countRawPlaces(dir string) (rawPlaces, error) {
	files, _, err := rawJournals(dir)
	if err != nil {
		return rawPlaces{}, err
	}
	var r rawPlaces
	for name, data := range files {
		if !readerReads(name) {
			continue
		}
		r.add(rawPlacesOf(data))
	}
	return r, nil
}

// readerReads says whether the journal reader reads a file of this name: a
// Journal. file, not a JournalBeta. or JournalAlpha. one.
func readerReads(name string) bool {
	return strings.HasPrefix(name, "Journal.") && strings.HasSuffix(name, ".log")
}

// add adds the counts of d to r.
func (r *rawPlaces) add(d rawPlaces) {
	r.lines += d.lines
	r.powerplay += d.powerplay
	r.factions += d.factions
	r.conflicts += d.conflicts
}

// rawPlacesOf counts the place lines of one journal file, and those that hold
// the key of each part. As the reader does, it reads only whole lines, those
// that end in a line end, and skips a line that is not a JSON object with an
// event name.
func rawPlacesOf(data []byte) rawPlaces {
	data = bytes.TrimPrefix(data, byteOrderMark)
	end := bytes.LastIndexByte(data, '\n')
	if end < 0 {
		return rawPlaces{}
	}
	var r rawPlaces
	for line := range bytes.SplitSeq(data[:end], []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(line, &fields) != nil {
			continue
		}
		switch stringOf(fields["event"]) {
		case eventLocation, eventFSDJump, eventCarrierJump:
		default:
			continue
		}
		r.lines++
		if _, ok := fields[keyPowerplayState]; ok {
			r.powerplay++
		}
		if _, ok := fields[keyFactions]; ok {
			r.factions++
		}
		if _, ok := fields[keyConflicts]; ok {
			r.conflicts++
		}
	}
	return r
}

// TestLivePolitics runs the check of the politics decoding over the real
// journal folder. It passes when no part was unreadable and each part was
// given on as many place lines as hold its key. It logs one line of counts,
// and on a failure counts only.
func TestLivePolitics(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkPoliticsFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
