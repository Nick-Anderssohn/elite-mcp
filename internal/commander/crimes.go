package commander

import (
	"cmp"
	"math"
	"slices"
	"time"
)

// The fines and bounties on the player: an estimate from the crime and
// payment lines of the old form, and the records of what the lines of the new
// form wrote. Contract 3 of the plan of cycle 33. The events are those of
// crime_events.go.
//
//   - A crime of the old form: a CrimeCommitted with a faction, one that is
//     given and not empty or only spaces, and a fine above zero adds the fine
//     to the row of fines of that faction and system; with a faction and a
//     bounty above zero, the bounty to the row of bounties. One line can add
//     to both. The system is the one held for the commander when the line is
//     applied, none when no line has placed them.
//   - A row is of one kind, one faction and one system, or of no system. It
//     holds the sum of what its crime lines gave, how many they are, the time
//     of the latest and the game version of the journal file that holds the
//     latest, from the header of the batch being applied.
//   - A record: each entry of a crime line's Jurisdictions list gives one,
//     with the line, its time, the system and the game version as a row takes
//     them, and what the entry gave. A line of both forms adds to its row and
//     gives its records. A record is never worked on: it adds to no row and to
//     no sum, and nothing changes or removes one.
//   - A crime line that gives nothing, a CrimeCommitted that adds to no row
//     and gives no record or a CrimeRecorded that gives no record, is counted
//     as not read.
//   - A payment clears, of its own kind alone, every row when it says it paid
//     all, and otherwise every row of the faction it names, in every system;
//     factions are compared as written. It never adds to a row or makes one.
//     A payment that cleared no row is counted as matching nothing and gives
//     one record.
//   - A death clears nothing. The view counts the deaths applied, in file
//     order, after the earliest crime line that a row still held was added
//     from or that a record came from.
//   - Nothing else changes the rows or the records: no rule is built for a
//     login, a jump, a ship, an expiry or time.
//   - The sums of the rows are given while no crime line gave a record and
//     none was counted as not read: the server cannot add up the figures of
//     the new form, whose meaning no source states.
//   - The estimate counts from the start of the oldest journal file applied;
//     the question reads every journal file inside the look-back.
//
// The estimate and the records are kept by commander, as every part of the
// state is.

// MaxCrimeRows is the most rows a view lists of each kind, fines and bounties.
const MaxCrimeRows = 50

// MaxCrimeRecords is the most records a view lists.
const MaxCrimeRecords = 40

// AllCrimeLines returns the closed list of the crime and payment lines, by
// the journal's own names: CommitCrime, CrimeConfirm, CrimeBountyPayoff,
// Surrender, PayFines, PayBounties. Each call returns a new slice.
func AllCrimeLines() []CrimeLine {
	return []CrimeLine{CommitCrimeLine, CrimeConfirmLine, CrimeBountyPayoffLine, SurrenderLine, PayFinesLine, PayBountiesLine}
}

// CrimeCountsFromReason is why the fines and bounties count from the time
// they do, by this project's name for it; the trades count from theirs by the
// same words (trades.go).
type CrimeCountsFromReason string

// The reasons the fines and bounties count from where they do.
const (
	// CrimesCountFromOldestJournal is a count from the start of the oldest
	// journal file on the PC: no older file is there.
	CrimesCountFromOldestJournal CrimeCountsFromReason = "oldest_journal"
	// CrimesCountFromLookBackLimit is a count from the start of the oldest
	// journal file inside the look-back cap: older files are not read.
	CrimesCountFromLookBackLimit CrimeCountsFromReason = "look_back_limit"
)

// AllCrimeCountsFromReasons returns the closed list of reasons:
// oldest_journal, look_back_limit. Each call returns a new slice.
func AllCrimeCountsFromReasons() []CrimeCountsFromReason {
	return []CrimeCountsFromReason{CrimesCountFromOldestJournal, CrimesCountFromLookBackLimit}
}

// crimeRowKey is what makes a row: its kind, its faction and its system.
type crimeRowKey struct {
	kind    CrimeKind
	faction string
	system  Opt[string]
}

// heldCrimeRow is one row of the estimate.
type heldCrimeRow struct {
	sum     int64
	lines   int
	latest  time.Time
	version Opt[string]
	// deathsBefore is how many deaths had been applied when the row's first
	// line was: the deaths after it are the count less this.
	deathsBefore int
}

// heldCrimeLine is the records of one line, in its list's order.
type heldCrimeLine struct {
	records []CrimeRecord
	// ofCrime is true for a crime line's records, false for a payment's.
	ofCrime bool
	// deathsBefore is how many deaths had been applied when the line was.
	deathsBefore int
}

// heldCrimes is one commander's fines and bounties.
type heldCrimes struct {
	rows           map[crimeRowKey]*heldCrimeRow
	lines          []heldCrimeLine // the lines that gave records, in the order applied
	notRead        int             // crime lines that gave nothing
	matchedNothing int             // payments that cleared no row
	deaths         int             // deaths applied
}

// crimeHere is where and in which build a crime or payment line was applied:
// the system held, and the game version of the file.
type crimeHere struct {
	system  Opt[string]
	version Opt[string]
}

// committed applies a CrimeCommitted: its old form adds to its rows, its new
// form gives its records, and a line that does neither is counted as not
// read.
func (h *heldCrimes) committed(e CrimeCommitted, here crimeHere) {
	added := false
	if e.Faction.Given && !blank(e.Faction.Value) {
		for _, f := range []struct {
			kind   CrimeKind
			amount Opt[int64]
		}{{CrimeFine, e.Fine}, {CrimeBounty, e.Bounty}} {
			if f.amount.Given && f.amount.Value > 0 {
				h.add(crimeRowKey{kind: f.kind, faction: e.Faction.Value, system: here.system}, f.amount.Value, e.At, here.version)
				added = true
			}
		}
	}
	recorded := h.recordEntries(CommitCrimeLine, e.At, e.Jurisdictions, here)
	if !added && !recorded {
		h.notRead++
	}
}

// recorded applies a CrimeRecorded: it gives its records, or is counted as
// not read.
func (h *heldCrimes) recorded(e CrimeRecorded, here crimeHere) {
	if !h.recordEntries(e.Line, e.At, e.Jurisdictions, here) {
		h.notRead++
	}
}

// add adds an amount to a row, making it when it is not held.
func (h *heldCrimes) add(k crimeRowKey, amount int64, at time.Time, version Opt[string]) {
	if h.rows == nil {
		h.rows = map[crimeRowKey]*heldCrimeRow{}
	}
	r := h.rows[k]
	if r == nil {
		r = &heldCrimeRow{deathsBefore: h.deaths}
		h.rows[k] = r
	}
	r.sum = addCapped(r.sum, amount)
	r.lines++
	if !at.Before(r.latest) {
		r.latest, r.version = at, version
	}
}

// addCapped adds two amounts above zero, and gives the largest int64 rather
// than wrap past it.
func addCapped(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}

// recordEntries gives one record for each entry of a crime line's list, and
// says whether it gave any: a list not given, or with no entry, gives none.
func (h *heldCrimes) recordEntries(line CrimeLine, at time.Time, list Opt[[]Jurisdiction], here crimeHere) bool {
	if !list.Given || len(list.Value) == 0 {
		return false
	}
	records := make([]CrimeRecord, len(list.Value))
	for i, j := range list.Value {
		records[i] = CrimeRecord{Line: line, At: at, System: here.system, GameVersion: here.version, Jurisdiction: j}
	}
	h.lines = append(h.lines, heldCrimeLine{records: records, ofCrime: true, deathsBefore: h.deaths})
	return true
}

// paid applies a CrimePaid: it clears the rows of its kind that it names, and
// when it cleared none it is counted and gives a record.
func (h *heldCrimes) paid(e CrimePaid, here crimeHere) {
	all := e.AllFines.Given && e.AllFines.Value
	named := e.Faction.Given && !blank(e.Faction.Value)
	cleared := false
	for k := range h.rows {
		if k.kind != e.Kind || !(all || named && k.faction == e.Faction.Value) {
			continue
		}
		delete(h.rows, k)
		cleared = true
	}
	if cleared {
		return
	}
	h.matchedNothing++
	r := CrimeRecord{Line: e.Line(), At: e.At, System: here.system, GameVersion: here.version, AllFines: e.AllFines}
	if named {
		r.Jurisdiction.Name = e.Faction
	}
	h.lines = append(h.lines, heldCrimeLine{records: []CrimeRecord{r}, deathsBefore: h.deaths})
}

// die applies a death: it clears nothing, and is counted.
func (h *heldCrimes) die() { h.deaths++ }

// deathsNotFollowed returns how many deaths came after the earliest crime line
// that a row still held was added from or that a record came from; none when
// there is no such line. A payment's record is not a crime line's.
func (h *heldCrimes) deathsNotFollowed() int {
	earliest, found := 0, false
	consider := func(before int) {
		if !found || before < earliest {
			earliest, found = before, true
		}
	}
	for _, r := range h.rows {
		consider(r.deathsBefore)
	}
	for _, l := range h.lines {
		if l.ofCrime {
			consider(l.deathsBefore)
		}
	}
	if !found {
		return 0
	}
	return h.deaths - earliest
}

// crimeRecordedOrNotRead says whether a crime line gave a record or was
// counted as not read: the sums are then not given.
func (h *heldCrimes) crimeRecordedOrNotRead() bool {
	if h.notRead > 0 {
		return true
	}
	return slices.ContainsFunc(h.lines, func(l heldCrimeLine) bool { return l.ofCrime })
}

// CrimeRow is one row of the estimate: what the crime lines of one faction in
// one system gave of one kind.
type CrimeRow struct {
	Faction string
	// System is the system held when the row's crime lines were applied; not
	// given when no line had placed the player.
	System Opt[string]
	// Estimated is what the row's crime lines gave, added up, in credits:
	// always above zero.
	Estimated int64
	// Crimes is how many crime lines the row adds up.
	Crimes int
	// LatestAt is the time of the row's latest crime line.
	LatestAt time.Time
	// GameVersion is the game version of the journal file that holds the
	// latest crime line, as its header gives it; not given when that header
	// was not read.
	GameVersion Opt[string]
}

// CrimeRows are the rows of one kind.
type CrimeRows struct {
	// Rows are at most MaxCrimeRows rows, the largest first, then by faction,
	// then by system, a row of no system first.
	Rows []CrimeRow
	// Sum is every row's estimate added up, those left out included.
	Sum int64
	// LeftOut is how many rows Rows leaves out, and LeftOutSum their
	// estimates added up.
	LeftOut    int
	LeftOutSum int64
}

// CrimeRecord is one record: what one entry of a crime line's Jurisdictions
// list wrote, or a payment line that cleared no row. A record says what its
// line wrote, never what still stands.
type CrimeRecord struct {
	// Line is the line the record is of.
	Line CrimeLine
	// At is the line's time.
	At time.Time
	// System and GameVersion are taken as a row takes them.
	System      Opt[string]
	GameVersion Opt[string]
	// Jurisdiction is what the entry gave, as the line wrote it. On a payment
	// line's record only its Name is set: the faction the line names, when it
	// names one.
	Jurisdiction Jurisdiction
	// AllFines is a payment line's AllFines; never given on a crime line's
	// record.
	AllFines Opt[bool]
}

// FinesAndBounties is the estimate of the fines and bounties on the player,
// with the records of the lines the estimate cannot add up. Its values are
// set only when Known is KnownYes, which is once a commander is held.
type FinesAndBounties struct {
	Known Known
	// CountsFrom is the time the estimate and the records count from, and
	// CountsFromReason why. CountsFrom is zero when no journal file read gave
	// its start.
	CountsFrom       time.Time
	CountsFromReason CrimeCountsFromReason
	Fines            CrimeRows
	Bounties         CrimeRows
	// Total is Fines.Sum plus Bounties.Sum.
	Total int64
	// RowsLeftOut is how many rows of both kinds the lists leave out,
	// Fines.LeftOut plus Bounties.LeftOut, and LeftOutTotal their estimates
	// added up, Fines.LeftOutSum plus Bounties.LeftOutSum, held at the
	// largest amount as every sum is.
	RowsLeftOut  int
	LeftOutTotal int64
	// SumsGiven says whether the sums may be shown: true while no crime line
	// gave a record and none was counted as not read. The sums are set
	// either way.
	SumsGiven bool
	// Records are at most MaxCrimeRecords records, the newest line first and
	// a line's entries in its list's order; RecordsLeftOut counts the rest,
	// the oldest.
	Records        []CrimeRecord
	RecordsLeftOut int
	// CrimeLinesNotRead is how many crime lines gave nothing the server
	// reads.
	CrimeLinesNotRead int
	// PaymentsMatchingNothing is how many payment lines cleared no row.
	PaymentsMatchingNothing int
	// DeathsNotFollowed is how many deaths came after the earliest crime line
	// of the rows and records.
	DeathsNotFollowed int
}

// FinesAndBounties returns the current commander's fines and bounties. When
// no commander is held, they are not found, for the reason the walk back
// ended. They count from the start of the oldest journal file applied, which
// the reason the walk back ended says is the oldest on the PC or the oldest
// inside the look-back cap.
func (s *State) FinesAndBounties() FinesAndBounties {
	c := s.current
	if c == nil {
		return FinesAndBounties{Known: s.reason(c, false)}
	}
	h := &c.crimes
	out := FinesAndBounties{
		Known:                   KnownYes,
		CountsFrom:              s.oldestStart,
		CountsFromReason:        CrimesCountFromOldestJournal,
		Fines:                   crimeRowsOf(h.rows, CrimeFine),
		Bounties:                crimeRowsOf(h.rows, CrimeBounty),
		SumsGiven:               !h.crimeRecordedOrNotRead(),
		CrimeLinesNotRead:       h.notRead,
		PaymentsMatchingNothing: h.matchedNothing,
		DeathsNotFollowed:       h.deathsNotFollowed(),
	}
	if s.walkStoppedAtLookBack() {
		out.CountsFromReason = CrimesCountFromLookBackLimit
	}
	out.Total = addCapped(out.Fines.Sum, out.Bounties.Sum)
	out.RowsLeftOut = out.Fines.LeftOut + out.Bounties.LeftOut
	out.LeftOutTotal = addCapped(out.Fines.LeftOutSum, out.Bounties.LeftOutSum)
	out.Records, out.RecordsLeftOut = recordsOf(h.lines)
	return out
}

// crimeRowsOf returns the rows of one kind as a view shows them.
func crimeRowsOf(rows map[crimeRowKey]*heldCrimeRow, kind CrimeKind) CrimeRows {
	out := CrimeRows{Rows: []CrimeRow{}}
	for k, r := range rows {
		if k.kind != kind {
			continue
		}
		out.Rows = append(out.Rows, CrimeRow{Faction: k.faction, System: k.system, Estimated: r.sum,
			Crimes: r.lines, LatestAt: r.latest, GameVersion: r.version})
		out.Sum = addCapped(out.Sum, r.sum)
	}
	slices.SortFunc(out.Rows, func(a, b CrimeRow) int {
		return cmp.Or(
			cmp.Compare(b.Estimated, a.Estimated),
			cmp.Compare(a.Faction, b.Faction),
			compareSystems(a.System, b.System),
		)
	})
	if len(out.Rows) > MaxCrimeRows {
		for _, r := range out.Rows[MaxCrimeRows:] {
			out.LeftOutSum = addCapped(out.LeftOutSum, r.Estimated)
		}
		out.LeftOut = len(out.Rows) - MaxCrimeRows
		out.Rows = out.Rows[:MaxCrimeRows]
	}
	return out
}

// compareSystems orders two systems: none first, then by name.
func compareSystems(a, b Opt[string]) int {
	if a.Given != b.Given {
		if a.Given {
			return 1
		}
		return -1
	}
	return cmp.Compare(a.Value, b.Value)
}

// recordsOf returns the records as a view shows them: the newest line first,
// a line's entries in its order, at most MaxCrimeRecords, with how many are
// left out.
func recordsOf(lines []heldCrimeLine) (records []CrimeRecord, leftOut int) {
	records = []CrimeRecord{}
	for i := len(lines) - 1; i >= 0; i-- {
		for _, r := range lines[i].records {
			if len(records) == MaxCrimeRecords {
				leftOut++
				continue
			}
			records = append(records, r)
		}
	}
	return records, leftOut
}

// crimeWarnings returns the warnings of the fines and bounties: the crime
// lines not read, the payments that matched nothing and the deaths not
// followed, each with its count when it is above zero and the view is known.
func crimeWarnings(v FinesAndBounties) []Warning {
	if v.Known != KnownYes {
		return nil
	}
	var w []Warning
	for _, c := range []struct {
		kind  WarningKind
		count int
	}{
		{WarnCrimeLinesNotRead, v.CrimeLinesNotRead},
		{WarnPaymentsMatchingNothing, v.PaymentsMatchingNothing},
		{WarnDeathsNotFollowed, v.DeathsNotFollowed},
	} {
		if c.count > 0 {
			w = append(w, Warning{Kind: c.kind, Count: c.count})
		}
	}
	return w
}

// crimeHere returns where and in which build a line of the commander is
// applied: the system held for them, none when no line has placed them, and
// the game version of the file of the batch being applied.
func (s *State) crimeHere(c *commanderState) crimeHere {
	system, _ := c.here()
	return crimeHere{system: system, version: s.version}
}
