package livecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The check of the crime and payment lines: every CommitCrime, CrimeConfirm,
// CrimeBountyPayoff, Surrender, PayFines and PayBounties line of a journal
// folder, decoded through journal, against the raw lines of those six kinds
// counted here, from the raw bytes, with no decoder, so a decoder that drops
// a line or reads no list cannot pass once the folder holds one. It also
// replays the folder through commander.State, the one implementation of the
// rules, one event at a time, and reports what the estimate and the records
// made of the lines.
//
// What it counts is fixed by the plan of cycle 33, contract 6.1, and may not
// change to get a pass:
//
//   - From the events the reader gave: crime_lines, payments and new_events,
//     the CrimeCommitted, CrimePaid and CrimeRecorded events; lists, the
//     CrimeCommitted and CrimeRecorded events whose list is given;
//     jurisdictions, the entries of those lists; other_types, the entries
//     whose type is given and is neither Faction nor Power, compared without
//     regard to case as the reader compares them; values, how many values
//     those events give of the keys the reader reads: a line's Faction, Fine,
//     Bounty and AllFines, and an entry's type, name, fine, bounty, confirmed,
//     confirmed fine and confirmed bounty.
//   - From the raw bytes, in the files the reader reads, over the whole lines
//     that are JSON objects: raw_crime_lines, the CommitCrime lines;
//     raw_payments, the PayFines and PayBounties lines; raw_new_events, the
//     CrimeConfirm, CrimeBountyPayoff and Surrender lines; raw_lists, the
//     crime lines whose Jurisdictions holds a JSON array; raw_jurisdictions,
//     the entries of those arrays; lists_of_another_shape, the crime lines
//     whose Jurisdictions holds any other value, or an array of which an
//     entry is no JSON object; raw_values, how many of the keys the reader
//     reads those lines and the entries of their arrays hold, whatever the
//     value, an entry's Name and Name_Localised counted once together;
//     of_checked_build, the lines of the six kinds in a file whose first line
//     gives a game version at least gamedata.CheckedGameVersion.
//   - From the replay: added, the crime lines that added to a row; recorded,
//     those that gave a record; not_read, those counted as not read, and
//     not_read_of_checked_build, those of them in a file of the checked
//     build; figures_in_no_row, the CommitCrime lines whose own Fine or
//     Bounty, given and above zero, added to no row; cleared, the payments
//     after which fewer rows were held; matched_nothing, the payments counted
//     as matching nothing; standing_rows, records and deaths_not_followed, at
//     the end.
//   - unknown_keys: how many different keys the raw lines of the six kinds
//     hold that crimeLineKeys lacks, a key of a line named Event.Key and one
//     of an entry of its Jurisdictions array Event.Jurisdictions[].Key.
//
// It passes when crime_lines, payments, new_events, lists and jurisdictions
// each equal their raw figure: what the reader's contract promises of any
// line. Every other figure is reported and not asserted: the game can fine
// the player with no crime line, and a line of the current build that
// differs from the community's schemas is news for the owner, not a defect
// to mend from a real line. It passes with no such line at all.
//
// It prints its count line and, when unknown_keys is above zero, a second
// line that names each unknown key that is a plain name (crimeKeyNamed); any
// other is counted and not named. It prints no value of any key: no faction,
// no amount, no crime type.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same. A taking that is not is taken
// again, at most crimesTries times in all; the last is judged.

// The event names of the six lines, as the game writes them, and the keys the
// check reads of their raw lines.
const (
	eventCommitCrime       = "CommitCrime"
	eventCrimeConfirm      = "CrimeConfirm"
	eventCrimeBountyPayoff = "CrimeBountyPayoff"
	eventSurrender         = "Surrender"
	eventPayFines          = "PayFines"
	eventPayBounties       = "PayBounties"

	keyJurisdictions = "Jurisdictions"
)

// crimesTries is the most times the folder is taken.
const crimesTries = 3

// crimeLineKeyNames are the keys of one of the six lines: its own, and those
// of an entry of its Jurisdictions array.
type crimeLineKeyNames struct {
	own, entry []string
}

// crimeLineKeys is the check's list of the keys of the six lines: the keys
// the community's journal schemas (jixxed/ed-journal-schemas, commit 128c100,
// 2026-12-11) give them. It is the check's own, contract 6.2 of the plan of
// cycle 33: the reader holds no such list, since it ignores what it does not
// read.
var crimeLineKeys = map[string]crimeLineKeyNames{
	eventCommitCrime: {
		own:   []string{"timestamp", "event", "CrimeType", "Faction", "Victim", "Victim_Localised", "Bounty", "Fine", keyJurisdictions},
		entry: []string{"Type", "Name", "Name_Localised", "FactionID", "PowerID", "Fine", "Bounty", "Confirmed", "Hostile"},
	},
	eventCrimeConfirm: {
		own:   []string{"timestamp", "event", keyJurisdictions},
		entry: []string{"Type", "Name", "Name_Localised", "FactionID", "PowerID", "ConfirmedBounty", "ConfirmedFine"},
	},
	eventCrimeBountyPayoff: {
		own:   []string{"timestamp", "event", "WasGlobalPayoff", "MaxTierPaidOff", keyJurisdictions},
		entry: []string{"Type", "Name", "Name_Localised", "FactionID", "PowerID", "CrimeTier", "Bounty", "Fine"},
	},
	eventSurrender: {
		own:   []string{"timestamp", "event", keyJurisdictions},
		entry: []string{"Type", "Name", "Name_Localised", "FactionID", "PowerID"},
	},
	eventPayFines: {
		own: paymentKeys,
	},
	eventPayBounties: {
		own: paymentKeys,
	},
}

// paymentKeys are the keys of a PayFines and of a PayBounties line, which
// have no Jurisdictions.
var paymentKeys = []string{"timestamp", "event", "Amount", "AllFines", "ShipID", "BrokerPercentage", "Faction", "Faction_Localised"}

// The keys the reader reads, which raw_values counts: a CommitCrime line's
// own, a payment line's, and an entry's, whose Name and Name_Localised count
// once together.
var (
	crimeValueKeys   = []string{"Faction", "Fine", "Bounty"}
	paymentValueKeys = []string{"AllFines", "Faction"}
	entryValueKeys   = []string{"Type", "Fine", "Bounty", "Confirmed", "ConfirmedFine", "ConfirmedBounty"}
	entryNameKeys    = []string{"Name", "Name_Localised"}
)

// The two Types of an entry whose name the reader reads, compared without
// regard to case.
const (
	typeFaction = "Faction"
	typePower   = "Power"
)

// maxNamedKeyLen is the longest key the check names.
const maxNamedKeyLen = 40

// crimesCount is what the check found, in counts.
type crimesCount struct {
	CrimeLines            int // CrimeCommitted events decoded
	Payments              int // CrimePaid events decoded
	NewEvents             int // CrimeRecorded events decoded
	RawCrimeLines         int // raw CommitCrime lines
	RawPayments           int // raw PayFines and PayBounties lines
	RawNewEvents          int // raw CrimeConfirm, CrimeBountyPayoff and Surrender lines
	Lists                 int // CrimeCommitted and CrimeRecorded events whose list is given
	RawLists              int // raw crime lines whose Jurisdictions holds an array
	Jurisdictions         int // entries of the lists given
	RawJurisdictions      int // entries of the raw arrays
	ListsOfAnotherShape   int // raw crime lines whose Jurisdictions is no array, or holds an entry that is no object
	OtherTypes            int // entries given whose type is neither Faction nor Power
	Values                int // values the events give of the keys the reader reads
	RawValues             int // keys the reader reads that the raw lines and entries hold
	Added                 int // crime lines that added to a row
	Recorded              int // crime lines that gave a record
	NotRead               int // crime lines counted as not read
	FiguresInNoRow        int // CommitCrime lines whose own fine or bounty above zero added to no row
	Cleared               int // payments after which fewer rows were held
	MatchedNothing        int // payments counted as matching nothing
	StandingRows          int // rows held at the end
	Records               int // records held at the end
	DeathsNotFollowed     int // deaths not followed, at the end
	OfCheckedBuild        int // raw lines of the six kinds in a file of the checked build
	NotReadOfCheckedBuild int // crime lines counted as not read in a file of the checked build
	UnknownKeys           int // different keys of the raw lines that crimeLineKeys lacks
}

// String is the one line of counts the check logs.
func (c crimesCount) String() string {
	return fmt.Sprintf("live crimes: crime_lines=%d payments=%d new_events=%d raw_crime_lines=%d raw_payments=%d raw_new_events=%d lists=%d raw_lists=%d jurisdictions=%d raw_jurisdictions=%d lists_of_another_shape=%d other_types=%d values=%d raw_values=%d added=%d recorded=%d not_read=%d figures_in_no_row=%d cleared=%d matched_nothing=%d standing_rows=%d records=%d deaths_not_followed=%d of_checked_build=%d not_read_of_checked_build=%d unknown_keys=%d",
		c.CrimeLines, c.Payments, c.NewEvents, c.RawCrimeLines, c.RawPayments, c.RawNewEvents,
		c.Lists, c.RawLists, c.Jurisdictions, c.RawJurisdictions, c.ListsOfAnotherShape, c.OtherTypes,
		c.Values, c.RawValues, c.Added, c.Recorded, c.NotRead, c.FiguresInNoRow, c.Cleared, c.MatchedNothing,
		c.StandingRows, c.Records, c.DeathsNotFollowed, c.OfCheckedBuild, c.NotReadOfCheckedBuild, c.UnknownKeys)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes.
func (c crimesCount) failures() []string {
	var out []string
	for _, f := range []struct {
		what     string
		got, raw int
	}{
		{"CommitCrime lines", c.CrimeLines, c.RawCrimeLines},
		{"PayFines and PayBounties lines", c.Payments, c.RawPayments},
		{"CrimeConfirm, CrimeBountyPayoff and Surrender lines", c.NewEvents, c.RawNewEvents},
		{"Jurisdictions arrays", c.Lists, c.RawLists},
		{"entries of Jurisdictions arrays", c.Jurisdictions, c.RawJurisdictions},
	} {
		if f.got != f.raw {
			out = append(out, fmt.Sprintf("the reader gave %d of the %s, and the raw lines hold %d", f.got, f.what, f.raw))
		}
	}
	return out
}

// crimesReading is one judged taking of the folder: its counts, and the
// unknown keys that are plain names, sorted.
type crimesReading struct {
	Count crimesCount
	Named []string
}

// lines returns what the check prints: its count line and, when a key is
// unknown, a line that names the unknown keys that are plain names, a space
// before each.
func (r crimesReading) lines() []string {
	out := []string{r.Count.String()}
	if r.Count.UnknownKeys > 0 {
		var b strings.Builder
		b.WriteString("live crimes: unknown keys:")
		for _, name := range r.Named {
			b.WriteString(" " + name)
		}
		out = append(out, b.String())
	}
	return out
}

// rawCrimes is what the raw lines of a folder hold: counts, and the set of
// unknown keys by name.
type rawCrimes struct {
	counts  rawCrimeCounts
	unknown map[string]struct{}
}

// rawCrimeCounts are the raw figures, in counts.
type rawCrimeCounts struct {
	crimeLines, payments, newEvents, lists, jurisdictions, anotherShape, values, ofCheckedBuild int
}

// add adds the counts of d to c.
func (c *rawCrimeCounts) add(d rawCrimeCounts) {
	c.crimeLines += d.crimeLines
	c.payments += d.payments
	c.newEvents += d.newEvents
	c.lists += d.lists
	c.jurisdictions += d.jurisdictions
	c.anotherShape += d.anotherShape
	c.values += d.values
	c.ofCheckedBuild += d.ofCheckedBuild
}

// same says whether two raw readings agree: no line of the six kinds was
// written between them.
func (r rawCrimes) same(o rawCrimes) bool {
	return r.counts == o.counts && len(r.unknown) == len(o.unknown)
}

// checkCrimesFolder reads the journal folder dir, raw and through journal,
// replays it through commander.State and checks it, taking it again while a
// line of the six kinds was written during the reading, at most crimesTries
// times in all.
func checkCrimesFolder(ctx context.Context, dir string) (crimesReading, error) {
	var r crimesReading
	for range crimesTries {
		before, err := countRawCrimes(dir)
		if err != nil {
			return crimesReading{}, err
		}
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return crimesReading{}, err
		}
		after, err := countRawCrimes(dir)
		if err != nil {
			return crimesReading{}, err
		}
		r = judgeCrimes(batches, after)
		if before.same(after) {
			break
		}
	}
	return r, nil
}

// judgeCrimes puts together the counts of the events, the replay and the raw
// lines.
func judgeCrimes(batches []commander.Batch, raw rawCrimes) crimesReading {
	c := countCrimeEvents(batches)
	replayCrimes(batches, &c)
	c.RawCrimeLines, c.RawPayments, c.RawNewEvents = raw.counts.crimeLines, raw.counts.payments, raw.counts.newEvents
	c.RawLists, c.RawJurisdictions, c.ListsOfAnotherShape = raw.counts.lists, raw.counts.jurisdictions, raw.counts.anotherShape
	c.RawValues, c.OfCheckedBuild = raw.counts.values, raw.counts.ofCheckedBuild
	c.UnknownKeys = len(raw.unknown)
	var named []string
	for name := range raw.unknown {
		if crimeKeyNamed(name) {
			named = append(named, name)
		}
	}
	slices.Sort(named)
	return crimesReading{Count: c, Named: named}
}

// countCrimeEvents counts the crime and payment events of batches, their
// lists, entries and values. It reads every event the reader decoded,
// whatever its file: the raw count reads the same files.
func countCrimeEvents(batches []commander.Batch) crimesCount {
	var c crimesCount
	for _, b := range batches {
		for _, e := range b.Events {
			switch e := e.(type) {
			case commander.CrimeCommitted:
				c.CrimeLines++
				c.Values += given(e.Faction.Given, e.Fine.Given, e.Bounty.Given)
				c.countList(e.Jurisdictions)
			case commander.CrimePaid:
				c.Payments++
				c.Values += given(e.AllFines.Given, e.Faction.Given)
			case commander.CrimeRecorded:
				c.NewEvents++
				c.countList(e.Jurisdictions)
			}
		}
	}
	return c
}

// countList counts a crime event's list, when it is given: its entries, those
// of another type, and the values they give.
func (c *crimesCount) countList(list commander.Opt[[]commander.Jurisdiction]) {
	if !list.Given {
		return
	}
	c.Lists++
	c.Jurisdictions += len(list.Value)
	for _, j := range list.Value {
		c.Values += given(j.Type.Given, j.Name.Given, j.Fine.Given, j.Bounty.Given,
			j.Confirmed.Given, j.ConfirmedFine.Given, j.ConfirmedBounty.Given)
		if j.Type.Given && !strings.EqualFold(j.Type.Value, typeFaction) && !strings.EqualFold(j.Type.Value, typePower) {
			c.OtherTypes++
		}
	}
}

// given counts the trues.
func given(parts ...bool) int {
	n := 0
	for _, p := range parts {
		if p {
			n++
		}
	}
	return n
}

// replayCrimes applies batches, oldest first, to a new State one event at a
// time, and counts in c what each crime and payment event did to the view of
// the fines and bounties, and what the view holds at the end.
func replayCrimes(batches []commander.Batch, c *crimesCount) {
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		checked := b.Header.Known && gamedata.VersionAtLeast(b.Header.GameVersion, gamedata.CheckedGameVersion)
		for _, e := range events {
			switch e.(type) {
			case commander.CrimeCommitted, commander.CrimeRecorded, commander.CrimePaid:
			default:
				s.Apply(e)
				continue
			}
			before := s.FinesAndBounties()
			s.Apply(e)
			c.judge(e, before, s.FinesAndBounties(), checked)
		}
	}
	end := s.FinesAndBounties()
	c.StandingRows = rowsHeld(end)
	c.Records = recordsHeld(end)
	c.DeathsNotFollowed = end.DeathsNotFollowed
}

// judge counts what one crime or payment event did, from the view just
// before it and just after it.
func (c *crimesCount) judge(e commander.Event, before, after commander.FinesAndBounties, checked bool) {
	if _, ok := e.(commander.CrimePaid); ok {
		if rowsHeld(after) < rowsHeld(before) {
			c.Cleared++
		}
		if after.PaymentsMatchingNothing > before.PaymentsMatchingNothing {
			c.MatchedNothing++
		}
		return
	}
	added := after.Fines.Sum > before.Fines.Sum || after.Bounties.Sum > before.Bounties.Sum ||
		crimesListed(after) > crimesListed(before) || rowsHeld(after) > rowsHeld(before)
	if added {
		c.Added++
	}
	if recordsHeld(after) > recordsHeld(before) {
		c.Recorded++
	}
	if after.CrimeLinesNotRead > before.CrimeLinesNotRead {
		c.NotRead++
		if checked {
			c.NotReadOfCheckedBuild++
		}
	}
	if crime, ok := e.(commander.CrimeCommitted); ok && !added && (above0(crime.Fine) || above0(crime.Bounty)) {
		c.FiguresInNoRow++
	}
}

// above0 says whether a figure is given and above zero.
func above0(v commander.Opt[int64]) bool { return v.Given && v.Value > 0 }

// rowsHeld is how many rows a view holds, of both kinds, those left out
// included.
func rowsHeld(v commander.FinesAndBounties) int {
	return len(v.Fines.Rows) + v.Fines.LeftOut + len(v.Bounties.Rows) + v.Bounties.LeftOut
}

// crimesListed is how many crime lines the listed rows of a view add up.
func crimesListed(v commander.FinesAndBounties) int {
	n := 0
	for _, r := range slices.Concat(v.Fines.Rows, v.Bounties.Rows) {
		n += r.Crimes
	}
	return n
}

// recordsHeld is how many records a view holds, those left out included.
func recordsHeld(v commander.FinesAndBounties) int {
	return len(v.Records) + v.RecordsLeftOut
}

// countRawCrimes counts the raw lines of the six kinds in every journal file
// of dir that the reader reads, and gathers their unknown keys.
func countRawCrimes(dir string) (rawCrimes, error) {
	files, _, err := rawJournals(dir)
	if err != nil {
		return rawCrimes{}, err
	}
	r := rawCrimes{unknown: map[string]struct{}{}}
	for name, data := range files {
		if !readerReads(name) {
			continue
		}
		r.counts.add(rawCrimesOf(data, r.unknown))
	}
	return r, nil
}

// rawCrimesOf counts the lines of the six kinds of one journal file, and adds
// their unknown keys to unknown. As the reader does, it reads only whole
// lines, those that end in a line end, and skips a line that is not a JSON
// object with an event name.
func rawCrimesOf(data []byte, unknown map[string]struct{}) rawCrimeCounts {
	data = bytes.TrimPrefix(data, byteOrderMark)
	end := bytes.LastIndexByte(data, '\n')
	if end < 0 {
		return rawCrimeCounts{}
	}
	var c rawCrimeCounts
	checked := false
	for i, line := range bytes.Split(data[:end], []byte("\n")) {
		line = bytes.TrimSpace(line)
		if i == 0 {
			checked = headerOfCheckedBuild(line)
		}
		if len(line) == 0 {
			continue
		}
		var fields map[string]json.RawMessage
		if !isJSONObject(line) || json.Unmarshal(line, &fields) != nil {
			continue
		}
		event := stringOf(fields["event"])
		keys, ok := crimeLineKeys[event]
		if !ok {
			continue
		}
		if checked {
			c.ofCheckedBuild++
		}
		switch event {
		case eventCommitCrime:
			c.crimeLines++
			c.values += holding(fields, crimeValueKeys...)
		case eventPayFines, eventPayBounties:
			c.payments++
			c.values += holding(fields, paymentValueKeys...)
		default:
			c.newEvents++
		}
		addUnknownKeys(event, fields, keys.own, unknown)
		if keys.entry == nil {
			continue // a payment line: its Jurisdictions, if any, is an unknown key
		}
		list, ok := fields[keyJurisdictions]
		if !ok {
			continue
		}
		var entries []json.RawMessage
		if !isJSONArray(list) || json.Unmarshal(list, &entries) != nil {
			c.anotherShape++
			continue
		}
		c.lists++
		c.jurisdictions += len(entries)
		shapeless := false
		for _, entry := range entries {
			var ef map[string]json.RawMessage
			if !isJSONObject(entry) || json.Unmarshal(entry, &ef) != nil {
				shapeless = true
				continue
			}
			c.values += holding(ef, entryValueKeys...)
			if holding(ef, entryNameKeys...) > 0 {
				c.values++
			}
			addUnknownKeys(event+"."+keyJurisdictions+"[]", ef, keys.entry, unknown)
		}
		if shapeless {
			c.anotherShape++
		}
	}
	return c
}

// headerOfCheckedBuild says whether a file's first line is a header whose game
// version is at least gamedata.CheckedGameVersion.
func headerOfCheckedBuild(line []byte) bool {
	var h struct {
		Event       string `json:"event"`
		GameVersion string `json:"gameversion"`
	}
	if json.Unmarshal(line, &h) != nil || h.Event != "Fileheader" {
		return false
	}
	return gamedata.VersionAtLeast(h.GameVersion, gamedata.CheckedGameVersion)
}

// holding counts the keys of fields among keys, whatever their values.
func holding(fields map[string]json.RawMessage, keys ...string) int {
	n := 0
	for _, k := range keys {
		if _, ok := fields[k]; ok {
			n++
		}
	}
	return n
}

// addUnknownKeys adds to unknown each key of fields that known lacks, named
// as prefix, a dot and the key.
func addUnknownKeys(prefix string, fields map[string]json.RawMessage, known []string, unknown map[string]struct{}) {
	for k := range fields {
		if !slices.Contains(known, k) {
			unknown[prefix+"."+k] = struct{}{}
		}
	}
}

// crimeKeyNamed says whether an unknown key may be printed: its own name, the
// part after the last dot, is at most maxNamedKeyLen characters, each an
// ASCII letter, a digit or an underscore. The part before is the check's own
// event name and, for an entry, Jurisdictions[].
func crimeKeyNamed(name string) bool {
	key := name[strings.LastIndexByte(name, '.')+1:]
	if key == "" || len(key) > maxNamedKeyLen {
		return false
	}
	for _, r := range key {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

// isJSONObject and isJSONArray say whether a raw value is a JSON object or
// array by its first byte: JSON null would decode into a nil map or slice.
func isJSONObject(raw []byte) bool { return firstByte(raw) == '{' }
func isJSONArray(raw []byte) bool  { return firstByte(raw) == '[' }

// firstByte returns the first byte of raw that is not a space, or 0.
func firstByte(raw []byte) byte {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return 0
	}
	return raw[0]
}

// TestLiveCrimes runs the check of the crime and payment lines over the real
// journal folder. It passes when the reader gave every crime and payment line
// as an event and read every list and entry of a Jurisdictions array, and
// with no such line at all. It logs its count line and, when a key is
// unknown, the names of the unknown keys; on a failure, counts only.
func TestLiveCrimes(t *testing.T) {
	dir := journalFolder(t)
	r, err := checkCrimesFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	for _, line := range r.lines() {
		t.Log(line)
	}
	for _, f := range r.Count.failures() {
		t.Error(f)
	}
}
