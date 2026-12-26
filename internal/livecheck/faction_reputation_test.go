package livecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// The check of the reputation with minor factions: the factions of every
// place line of a journal folder, Location, FSDJump and CarrierJump, decoded
// through journal and applied to commander.State, the one implementation of
// the record's rules, against a walk of the raw lines made here, from the raw
// bytes, with no decoder and no State.
//
// What it counts is fixed by the plan of cycle 48, contract 9, and may not
// change to get a pass:
//
//   - entries: the factions with a figure on every place event; raw_entries:
//     the entries of the raw Factions arrays whose MyReputation is a JSON
//     number.
//   - factions: the factions of the current commander's record at the end of
//     the replay, and not_zero those whose figure is not 0; raw_factions and
//     raw_not_zero: the same of the walk.
//   - current: the factions of the politics of the system the player is in
//     that have a figure; current_agreeing: those the record gives the same
//     figure for.
//
// The walk reads the files in the reader's order, keeps each faction's last
// figure for the commander of the last Commander line, by account id or, with
// none, by name, and sets aside what the record's rules set aside: an entry
// whose name is blank, a place line before any Commander line, and a file of
// the Legacy galaxy.
//
// It passes when each of the four pairs is equal. Its line, `live faction
// reputation:`, holds counts only, and a failure names one of the figures
// above and counts, never a faction, a system, a figure of a reputation or
// any other value of the folder.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same: no place line and no Commander
// line was written while the reader read. A taking that is not is taken
// again, at most factionReputationTries times in all; the last is judged.

// The keys the check reads of the raw lines, beside those of politics_test.go.
const (
	keyFID          = "FID"
	keyName         = "Name"
	keyMyReputation = "MyReputation"
	keyGameVersion  = "gameversion"

	eventFileheader = "Fileheader"
)

// factionReputationTries is the most times the folder is taken.
const factionReputationTries = 3

// factionReputationCount is what the check found, in counts.
type factionReputationCount struct {
	Entries         int // factions with a figure on every place event
	RawEntries      int // raw Factions entries with a number as MyReputation
	Factions        int // factions of the current commander's record
	RawFactions     int // the same of the raw walk
	NotZero         int // those of the record whose figure is not 0
	RawNotZero      int // the same of the raw walk
	Current         int // factions of the current system's politics with a figure
	CurrentAgreeing int // those of them the record gives the same figure for
}

// String is the one line the check logs. It holds counts only.
func (c factionReputationCount) String() string {
	return fmt.Sprintf("live faction reputation: entries=%d raw_entries=%d factions=%d raw_factions=%d not_zero=%d raw_not_zero=%d current=%d current_agreeing=%d",
		c.Entries, c.RawEntries, c.Factions, c.RawFactions, c.NotZero, c.RawNotZero, c.Current, c.CurrentAgreeing)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes.
func (c factionReputationCount) failures() []string {
	var out []string
	for _, p := range []struct {
		what     string
		got, raw int
	}{
		{"entries: the reader gave %d, and the raw place lines hold %d", c.Entries, c.RawEntries},
		{"factions: the record holds %d, and the walk of the raw lines %d", c.Factions, c.RawFactions},
		{"not_zero: the record holds %d, and the walk of the raw lines %d", c.NotZero, c.RawNotZero},
		{"current: the politics give a figure for %d factions, and the record gives the same for %d", c.Current, c.CurrentAgreeing},
	} {
		if p.got != p.raw {
			out = append(out, fmt.Sprintf(p.what, p.got, p.raw))
		}
	}
	return out
}

// rawReputationLines is how many raw lines the walk reads a folder holds. The
// files only grow, so two equal counts are of the same lines.
type rawReputationLines struct {
	places, commanders int
}

// checkFactionReputationFolder reads the journal folder dir, raw and through
// journal, and checks it, taking it again while a line the walk reads was
// written during the reading, at most factionReputationTries times in all.
func checkFactionReputationFolder(ctx context.Context, dir string) (factionReputationCount, error) {
	var c factionReputationCount
	for range factionReputationTries {
		before, _, err := rawJournals(dir)
		if err != nil {
			return factionReputationCount{}, err
		}
		counted := countRawReputationLines(before)
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return factionReputationCount{}, err
		}
		after, _, err := rawJournals(dir)
		if err != nil {
			return factionReputationCount{}, err
		}
		c = judgeFactionReputation(batches, walkRawReputation(inReadersOrder(after, batches)))
		if counted == countRawReputationLines(after) {
			break
		}
	}
	return c, nil
}

// judgeFactionReputation counts the faction entries of batches, applies them,
// oldest first, to a new State, and counts what its record and its politics
// hold at the end, beside what the walk of the raw lines found.
func judgeFactionReputation(batches []commander.Batch, raw rawReputation) factionReputationCount {
	c := factionReputationCount{RawEntries: raw.entries, RawFactions: len(raw.last)}
	for _, figure := range raw.last {
		c.RawNotZero += given(figure != 0)
	}
	s := commander.NewState()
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
			}
			for _, f := range p.Factions {
				c.Entries += given(f.Reputation.Given)
			}
		}
		s.ApplyBatch(b)
	}
	record := s.FactionReputation(commander.FactionReputationQuery{})
	c.NotZero = len(record.Records)
	c.Factions = c.NotZero + record.AtZero

	// The politics of the current system, each faction asked of the record by
	// its name, since one at 0 is in no list without names.
	var here commander.FactionReputationQuery
	factions := s.Politics().Factions
	for _, f := range factions {
		if f.Reputation.Given {
			here.Factions = append(here.Factions, f.Name)
		}
	}
	if len(here.Factions) == 0 {
		return c
	}
	figures := map[string]float64{}
	for _, r := range s.FactionReputation(here).Records {
		figures[r.Faction] = r.Reputation
	}
	for _, f := range factions {
		if !f.Reputation.Given {
			continue
		}
		c.Current++
		held, ok := figures[f.Name]
		c.CurrentAgreeing += given(ok && held == f.Reputation.Value)
	}
	return c
}

// countRawReputationLines counts the lines the walk reads in the raw journal
// files the reader reads.
func countRawReputationLines(files map[string][]byte) rawReputationLines {
	var n rawReputationLines
	for name, data := range files {
		if !readerReads(name) {
			continue
		}
		for event := range rawEvents(data) {
			switch event {
			case eventCommander:
				n.commanders++
			case eventLocation, eventFSDJump, eventCarrierJump:
				n.places++
			}
		}
	}
	return n
}

// inReadersOrder returns the raw journal files the reader reads, oldest first
// as the reader handed them over in batches. A file it handed over none of
// comes last, by name, so that what it holds is still counted.
func inReadersOrder(files map[string][]byte, batches []commander.Batch) [][]byte {
	var names []string
	add := func(name string) {
		if _, ok := files[name]; ok && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, b := range batches {
		add(journaltest.Name(b.File.NameTime, b.File.Part))
		add(journaltest.OldName(b.File.NameTime, b.File.Part))
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if readerReads(name) {
			add(name)
		}
	}
	out := make([][]byte, 0, len(names))
	for _, name := range names {
		out = append(out, files[name])
	}
	return out
}

// rawReputation is what the walk of the raw lines found: the entries with a
// figure on every place line, and the last figure of each faction for the
// commander of the last Commander line.
type rawReputation struct {
	entries int
	last    map[string]float64
}

// walkRawReputation walks the raw lines of files, given oldest first.
func walkRawReputation(files [][]byte) rawReputation {
	var r rawReputation
	byCommander := map[string]map[string]float64{}
	for _, data := range files {
		legacy := false
		for event, fields := range rawEvents(data) {
			switch event {
			case eventFileheader:
				legacy = ofLegacyFile(commander.Header{Known: true, GameVersion: stringOf(fields[keyGameVersion])})
			case eventCommander:
				if legacy {
					continue
				}
				who := keyFID + stringOf(fields[keyFID])
				if who == keyFID {
					who = keyName + stringOf(fields[keyName])
				}
				if byCommander[who] == nil {
					byCommander[who] = map[string]float64{}
				}
				r.last = byCommander[who]
			case eventLocation, eventFSDJump, eventCarrierJump:
				for _, entry := range rawArray(fields[keyFactions]) {
					var faction map[string]json.RawMessage
					if json.Unmarshal(entry, &faction) != nil || !isRawNumber(faction[keyMyReputation]) {
						continue
					}
					r.entries++
					name := stringOf(faction[keyName])
					if legacy || r.last == nil || strings.TrimSpace(name) == "" {
						continue
					}
					var figure float64
					_ = json.Unmarshal(faction[keyMyReputation], &figure) // a number, as found above
					r.last[name] = figure
				}
			}
		}
	}
	return r
}

// TestLiveFactionReputation runs the check of the reputation with minor
// factions over the real journal folder. It passes when the reader gave every
// figure the raw place lines hold, the current commander's record holds as
// many factions, and as many not at 0, as the walk of the raw lines, and the
// record agrees with the politics of the current system. It logs one line of
// counts, and on a failure counts only.
func TestLiveFactionReputation(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkFactionReputationFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
