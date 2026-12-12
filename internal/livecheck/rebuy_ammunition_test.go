package livecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The check that the reader takes from the real Loadout lines what they hold
// of the rebuy cost and the ammunition: every Loadout line of a journal
// folder, decoded through journal, against the raw Loadout lines that hold
// the keys. The raw figures are counted here, from the raw bytes, with no
// decoder of journal, so a decoder that reads nothing cannot pass.
//
// What it compares is fixed by the plan of cycle 30, contract 8, and may not
// change to get a pass:
//
//   - loadout_lines: the ShipSeen events decoded.
//   - rebuy_given: of those, the ones that give a rebuy cost; clip_given and
//     hopper_given: the modules of those events that give AmmoInClip and
//     AmmoInHopper.
//   - raw_rebuy: the raw Loadout lines, in the files the reader reads, that
//     hold the key Rebuy, whatever its value; raw_clip and raw_hopper: the
//     modules of those lines that hold AmmoInClip and AmmoInHopper, whatever
//     the value.
//
// It passes when each given figure equals its raw figure, so a value the
// reader does not give fails it, and so does a line the reader drops. It
// passes on a folder with no Loadout line.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same: no Loadout line was written while
// the reader read. A taking that is not is taken again, at most
// rebuyAmmunitionTries times in all; the last is judged.

// The keys of the rebuy cost and of a module's ammunition, as the game writes
// them on a Loadout line.
const (
	keyRebuy        = "Rebuy"
	keyModules      = "Modules"
	keyAmmoInClip   = "AmmoInClip"
	keyAmmoInHopper = "AmmoInHopper"
)

// rebuyAmmunitionTries is the most times the folder is taken.
const rebuyAmmunitionTries = 3

// rebuyAmmunitionCount is what the check found, in counts.
type rebuyAmmunitionCount struct {
	Lines     int // ShipSeen events decoded
	Rebuy     int // of those, the ones that give a rebuy cost
	RawRebuy  int // raw Loadout lines that hold Rebuy
	Clip      int // modules of the events that give AmmoInClip
	RawClip   int // modules of the raw Loadout lines that hold AmmoInClip
	Hopper    int // modules of the events that give AmmoInHopper
	RawHopper int // modules of the raw Loadout lines that hold AmmoInHopper
}

// String is the one line the check logs. It holds counts only.
func (c rebuyAmmunitionCount) String() string {
	return fmt.Sprintf("live rebuy and ammunition: loadout_lines=%d rebuy_given=%d raw_rebuy=%d clip_given=%d raw_clip=%d hopper_given=%d raw_hopper=%d",
		c.Lines, c.Rebuy, c.RawRebuy, c.Clip, c.RawClip, c.Hopper, c.RawHopper)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes.
func (c rebuyAmmunitionCount) failures() []string {
	var out []string
	for _, f := range []struct {
		figure     string
		given, raw int
	}{
		{"rebuy costs", c.Rebuy, c.RawRebuy},
		{"AmmoInClip figures", c.Clip, c.RawClip},
		{"AmmoInHopper figures", c.Hopper, c.RawHopper},
	} {
		if f.given != f.raw {
			out = append(out, fmt.Sprintf("the reader gave %d %s, and the raw Loadout lines hold the key %d times", f.given, f.figure, f.raw))
		}
	}
	return out
}

// rawLoadouts is what the raw Loadout lines of a folder hold, in counts.
type rawLoadouts struct {
	lines, rebuy, clip, hopper int
}

// add adds the counts of d to r.
func (r *rawLoadouts) add(d rawLoadouts) {
	r.lines += d.lines
	r.rebuy += d.rebuy
	r.clip += d.clip
	r.hopper += d.hopper
}

// checkRebuyAmmunitionFolder reads the journal folder dir, raw and through
// journal, and checks it, taking it again while a Loadout line was written
// during the reading, at most rebuyAmmunitionTries times in all.
func checkRebuyAmmunitionFolder(ctx context.Context, dir string) (rebuyAmmunitionCount, error) {
	var c rebuyAmmunitionCount
	for range rebuyAmmunitionTries {
		before, err := countRawLoadouts(dir)
		if err != nil {
			return rebuyAmmunitionCount{}, err
		}
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return rebuyAmmunitionCount{}, err
		}
		after, err := countRawLoadouts(dir)
		if err != nil {
			return rebuyAmmunitionCount{}, err
		}
		c = countRebuyAmmunition(batches)
		c.RawRebuy, c.RawClip, c.RawHopper = after.rebuy, after.clip, after.hopper
		if before == after {
			break
		}
	}
	return c, nil
}

// countRebuyAmmunition counts the ShipSeen events of batches, those that
// give a rebuy cost, and the modules of them that give each ammunition
// figure. It reads every event the reader decoded, whatever its file: the
// raw count reads the same files.
func countRebuyAmmunition(batches []commander.Batch) rebuyAmmunitionCount {
	var c rebuyAmmunitionCount
	for _, b := range batches {
		for _, e := range b.Events {
			s, ok := e.(commander.ShipSeen)
			if !ok {
				continue
			}
			c.Lines++
			if s.Rebuy.Given {
				c.Rebuy++
			}
			for _, m := range s.Modules.Value {
				if m.AmmoInClip.Given {
					c.Clip++
				}
				if m.AmmoInHopper.Given {
					c.Hopper++
				}
			}
		}
	}
	return c
}

// countRawLoadouts counts the raw Loadout lines of every journal file of dir
// that the reader reads, those of them that hold Rebuy, and their modules
// that hold each ammunition key.
func countRawLoadouts(dir string) (rawLoadouts, error) {
	files, _, err := rawJournals(dir)
	if err != nil {
		return rawLoadouts{}, err
	}
	var r rawLoadouts
	for name, data := range files {
		if !readerReads(name) {
			continue
		}
		r.add(rawLoadoutsOf(data))
	}
	return r, nil
}

// rawLoadoutsOf counts the Loadout lines of one journal file, those that hold
// Rebuy, and the modules of them that hold each ammunition key, whatever the
// value. As the reader does, it reads only whole lines, those that end in a
// line end, and skips a line that is not a JSON object with an event name. A
// module that is not a JSON object holds no key.
func rawLoadoutsOf(data []byte) rawLoadouts {
	data = bytes.TrimPrefix(data, byteOrderMark)
	end := bytes.LastIndexByte(data, '\n')
	if end < 0 {
		return rawLoadouts{}
	}
	var r rawLoadouts
	for line := range bytes.SplitSeq(data[:end], []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(line, &fields) != nil || stringOf(fields["event"]) != eventLoadout {
			continue
		}
		r.lines++
		if _, ok := fields[keyRebuy]; ok {
			r.rebuy++
		}
		var modules []json.RawMessage
		if json.Unmarshal(fields[keyModules], &modules) != nil {
			continue
		}
		for _, m := range modules {
			var keys map[string]json.RawMessage
			if json.Unmarshal(m, &keys) != nil {
				continue
			}
			if _, ok := keys[keyAmmoInClip]; ok {
				r.clip++
			}
			if _, ok := keys[keyAmmoInHopper]; ok {
				r.hopper++
			}
		}
	}
	return r
}

// TestLiveRebuyAndAmmunition runs the check of the rebuy cost and the
// ammunition over the real journal folder. It passes when the reader gave
// each figure on as many lines and modules as hold its key. It logs one line
// of counts, and on a failure counts only.
func TestLiveRebuyAndAmmunition(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkRebuyAmmunitionFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
