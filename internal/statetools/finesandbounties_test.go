package statetools_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// finesAndBounties is the tool's name, as a client calls it.
const finesAndBounties = "fines_and_bounties"

// The made-up times of a view of the fines and bounties.
var (
	crimesFrom = fixedNow.Add(-30 * time.Hour)
	crimeAt    = fixedNow.Add(-5 * time.Hour)
	recordAt   = fixedNow.Add(-4 * time.Hour)
)

// sumsNotGiven is the why of the part estimated_owed_cr of not_known, word
// for word.
const sumsNotGiven = "The journal files read hold crime lines the server cannot add up: " +
	"lines in the form the community's documentation gives for the game's update 4.5.0.0, which are in crime_records, " +
	"or lines of which it could read nothing, which crime_lines_not_read counts. " +
	"So it gives no sum of what the player owes."

// crimeRow is a row of faction in system, with its estimate and its number
// of crime lines, the latest at crimeAt, of game version 4.4.2.1. An empty
// system is a row of no system.
func crimeRow(faction, system string, estimated int64, crimes int) commander.CrimeRow {
	r := commander.CrimeRow{
		Faction: faction, Estimated: estimated, Crimes: crimes, LatestAt: crimeAt,
		GameVersion: commander.Some("4.4.2.1"),
	}
	if system != "" {
		r.System = commander.Some(system)
	}
	return r
}

// crimeRowsOf is the rows given, in order, with their sum.
func crimeRowsOf(rows ...commander.CrimeRow) commander.CrimeRows {
	l := commander.CrimeRows{Rows: append([]commander.CrimeRow{}, rows...)}
	for _, r := range rows {
		l.Sum += r.Estimated
	}
	return l
}

// finesView is a view of the fines and bounties given, with the records
// given, counting from the oldest journal, every part known and the sums
// given, the totals of both kinds added up as commander adds them for
// amounts this small. Every amount is made up; the factions are well-known
// public ones.
func finesView(fines, bounties commander.CrimeRows, records ...commander.CrimeRecord) commander.FinesAndBountiesView {
	return commander.FinesAndBountiesView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 300, FilesWalked: 6}},
		FinesAndBounties: commander.FinesAndBounties{
			Known: commander.KnownYes, CountsFrom: crimesFrom, CountsFromReason: commander.CrimesCountFromOldestJournal,
			Fines: fines, Bounties: bounties, Total: fines.Sum + bounties.Sum, SumsGiven: true,
			RowsLeftOut: fines.LeftOut + bounties.LeftOut, LeftOutTotal: fines.LeftOutSum + bounties.LeftOutSum,
			Records: append([]commander.CrimeRecord{}, records...),
		},
	}
}

// newFormRecord is a record of an entry of a crime line's list, every part
// given: the form of update 4.5.0.0. The jurisdiction is made up.
func newFormRecord(line commander.CrimeLine, jurisdictionType, name string) commander.CrimeRecord {
	return commander.CrimeRecord{
		Line: line, At: recordAt, System: commander.Some("Alpha Centauri"), GameVersion: commander.Some("4.5.0.0"),
		Jurisdiction: commander.Jurisdiction{
			Type: commander.Some(jurisdictionType), Name: commander.Some(name),
			Fine: commander.Some(int64(300)), Bounty: commander.Some(int64(1000)), Confirmed: commander.Some(false),
			ConfirmedFine: commander.Some(int64(0)), ConfirmedBounty: commander.Some(int64(1000)),
		},
	}
}

// paymentRecord is the record of a PayFines line that cleared no row, naming
// faction and saying it did not pay all.
func paymentRecord(faction string) commander.CrimeRecord {
	return commander.CrimeRecord{
		Line: commander.PayFinesLine, At: recordAt, System: commander.Some("Sol"), GameVersion: commander.Some("4.4.2.1"),
		Jurisdiction: commander.Jurisdiction{Name: commander.Some(faction)},
		AllFines:     commander.Some(false),
	}
}

// fineAnswer is the answer of fines_and_bounties to v.
func fineAnswer(t *testing.T, v commander.FinesAndBountiesView) (string, map[string]any) {
	t.Helper()
	return answerTo(t, &fakeTracker{fines: v}, finesAndBounties, map[string]any{})
}

// requireAbsent fails the test for each key of keys that the answer holds.
func requireAbsent(t *testing.T, got map[string]any, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if v, ok := got[k]; ok {
			t.Errorf("%s is given: %v", k, v)
		}
	}
}

// theSums are the three sums of the answer, all given or all left out.
var theSums = []string{"estimated_fines_cr", "estimated_bounties_on_player_cr", "estimated_owed_cr"}

// theCounts are the three counts of the answer, each present only above zero.
var theCounts = []string{"crime_lines_not_read", "payments_matching_nothing", "deaths_not_followed"}

func TestFinesAndBountiesBuildsOutput(t *testing.T) {
	t.Run("rows_and_sums", func(t *testing.T) {
		v := finesView(
			crimeRowsOf(crimeRow("Mother Gaia", "Sol", 500, 1)),
			crimeRowsOf(crimeRow("Sol Workers' Party", "Alpha Centauri", 4000, 1), crimeRow("Sol Workers' Party", "Sol", 3000, 2)),
		)
		text, got := fineAnswer(t, v)
		at := crimeAt.Format(time.RFC3339)
		wantFines := []map[string]any{
			{"faction": "Mother Gaia", "system": "Sol", "estimated_cr": 500.0, "crimes": 1.0, "latest_crime_at": at, "game_version": "4.4.2.1"},
		}
		if rows := rowsOf(t, got, "fines"); !reflect.DeepEqual(rows, wantFines) {
			t.Errorf("fines = %v\nwant %v", rows, wantFines)
		}
		wantBounties := []map[string]any{
			{"faction": "Sol Workers' Party", "system": "Alpha Centauri", "estimated_cr": 4000.0, "crimes": 1.0, "latest_crime_at": at, "game_version": "4.4.2.1"},
			{"faction": "Sol Workers' Party", "system": "Sol", "estimated_cr": 3000.0, "crimes": 2.0, "latest_crime_at": at, "game_version": "4.4.2.1"},
		}
		if rows := rowsOf(t, got, "bounties_on_player"); !reflect.DeepEqual(rows, wantBounties) {
			t.Errorf("bounties_on_player = %v\nwant %v", rows, wantBounties)
		}
		if got["estimated_fines_cr"] != 500.0 || got["estimated_bounties_on_player_cr"] != 7000.0 || got["estimated_owed_cr"] != 7500.0 {
			t.Errorf("sums = %v, %v, %v; want 500, 7000, 7500", got["estimated_fines_cr"], got["estimated_bounties_on_player_cr"], got["estimated_owed_cr"])
		}
		if got["counts_from"] != timestamp(crimesFrom) || got["counts_from_reason"] != "oldest_journal" {
			t.Errorf("counts_from %v, %v; want the view's", got["counts_from"], got["counts_from_reason"])
		}
		if !strings.Contains(text, `"crime_records":[]`) {
			t.Errorf("crime_records is not an empty list: %s", text)
		}
		requireAbsent(t, got, append([]string{"rows_left_out", "left_out_cr", "records_left_out"}, theCounts...)...)
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
	})

	t.Run("counts_from_the_look_back", func(t *testing.T) {
		v := finesView(crimeRowsOf(), crimeRowsOf())
		v.FinesAndBounties.CountsFromReason = commander.CrimesCountFromLookBackLimit
		if _, got := fineAnswer(t, v); got["counts_from"] != timestamp(crimesFrom) || got["counts_from_reason"] != "look_back_limit" {
			t.Errorf("counts_from %v, %v; want the look-back limit", got["counts_from"], got["counts_from_reason"])
		}
		// A start no file gave is left out, and the reason stays.
		v.FinesAndBounties.CountsFrom = time.Time{}
		if _, got := fineAnswer(t, v); got["counts_from"] != nil || got["counts_from_reason"] != "look_back_limit" {
			t.Errorf("counts_from %v, %v; want no time, and the reason", got["counts_from"], got["counts_from_reason"])
		}
	})

	t.Run("no_crime_line", func(t *testing.T) {
		text, got := fineAnswer(t, finesView(crimeRowsOf(), crimeRowsOf()))
		for _, list := range []string{"fines", "bounties_on_player", "crime_records"} {
			if !strings.Contains(text, `"`+list+`":[]`) {
				t.Errorf("%s is not an empty list: %s", list, text)
			}
		}
		for _, sum := range theSums {
			if got[sum] != 0.0 {
				t.Errorf("%s = %v, want 0: nothing recorded is an answer", sum, got[sum])
			}
		}
		requireAbsent(t, got, theCounts...)
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing", got["not_known"])
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.FinesAndBountiesView{
				Meta:             commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting},
				FinesAndBounties: commander.FinesAndBounties{Known: k},
			}
			text, got := fineAnswer(t, v)
			for _, list := range []string{"fines", "bounties_on_player", "crime_records"} {
				if !strings.Contains(text, `"`+list+`":[]`) {
					t.Errorf("%v: %s is not an empty list: %s", k, list, text)
				}
			}
			requireAbsent(t, got, append([]string{"counts_from", "counts_from_reason", "rows_left_out", "records_left_out"}, append(theSums, theCounts...)...)...)
			if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"fines_and_bounties"}) {
				t.Errorf("%v: not_known parts = %v, want [fines_and_bounties]", k, parts)
			}
			if e := notKnownEntry(t, got, "fines_and_bounties"); e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("%v: not_known = %v, want why and how to get the fines and bounties", k, e)
			}
		}
	})

	t.Run("rows_left_out", func(t *testing.T) {
		rows := make([]commander.CrimeRow, commander.MaxCrimeRows)
		for i := range rows {
			rows[i] = crimeRow(fmt.Sprintf("Made Up Faction %02d", i), "Sol", int64(10000-i), 1)
		}
		fines, bounties := crimeRowsOf(rows...), crimeRowsOf(rows[:2]...)
		fines.LeftOut, fines.LeftOutSum, fines.Sum = 4, 1234, fines.Sum+1234
		bounties.LeftOut, bounties.LeftOutSum, bounties.Sum = 1, 66, bounties.Sum+66
		_, got := fineAnswer(t, finesView(fines, bounties))
		if n := len(rowsOf(t, got, "fines")); n != commander.MaxCrimeRows {
			t.Errorf("the answer lists %d fines, want %d", n, commander.MaxCrimeRows)
		}
		if got["rows_left_out"] != 5.0 || got["left_out_cr"] != 1300.0 {
			t.Errorf("rows_left_out %v, left_out_cr %v; want 5 and 1300, of both kinds", got["rows_left_out"], got["left_out_cr"])
		}
		if got["estimated_owed_cr"] != float64(fines.Sum+bounties.Sum) {
			t.Errorf("estimated_owed_cr = %v, want %d, the rows left out included", got["estimated_owed_cr"], fines.Sum+bounties.Sum)
		}
	})

	t.Run("the_three_counts", func(t *testing.T) {
		v := finesView(crimeRowsOf(crimeRow("Mother Gaia", "Sol", 500, 1)), crimeRowsOf())
		f := &v.FinesAndBounties
		f.CrimeLinesNotRead, f.PaymentsMatchingNothing, f.DeathsNotFollowed, f.SumsGiven = 2, 1, 3, false
		v.Warnings = []commander.Warning{
			{Kind: commander.WarnCrimeLinesNotRead, Count: 2},
			{Kind: commander.WarnPaymentsMatchingNothing, Count: 1},
			{Kind: commander.WarnDeathsNotFollowed, Count: 3},
		}
		_, got := fineAnswer(t, v)
		for k, want := range map[string]float64{"crime_lines_not_read": 2, "payments_matching_nothing": 1, "deaths_not_followed": 3} {
			if got[k] != want {
				t.Errorf("%s = %v, want %v", k, got[k], want)
			}
		}
		// Each count comes with its warning in the answer itself.
		ws := warningsOf(t, got)
		for _, start := range []string{"2 crime lines gave nothing this server reads", "1 payment line cleared no row", "3 deaths came after the earliest crime line"} {
			if !slices.ContainsFunc(ws, func(w string) bool { return strings.HasPrefix(w, start) }) {
				t.Errorf("warnings = %q, want one that starts %q", ws, start)
			}
		}
		// A crime line not read withholds the sums.
		requireAbsent(t, got, theSums...)
		if e := notKnownEntry(t, got, "estimated_owed_cr"); e["why"] != sumsNotGiven {
			t.Errorf("estimated_owed_cr's why = %v", e["why"])
		}
	})

	t.Run("a_row_with_no_system", func(t *testing.T) {
		r := crimeRow("Mother Gaia", "", 500, 1)
		r.GameVersion = commander.Opt[string]{}
		_, got := fineAnswer(t, finesView(crimeRowsOf(r), crimeRowsOf()))
		rows := rowsOf(t, got, "fines")
		if len(rows) != 1 {
			t.Fatalf("fines = %v, want one row", rows)
		}
		for _, absent := range []string{"system", "game_version"} {
			if v, ok := rows[0][absent]; ok {
				t.Errorf("the row has %s = %v, which is not given", absent, v)
			}
		}
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v; a row of no system is not a part that is not known", got["not_known"])
		}
	})

	t.Run("records_and_no_sum", func(t *testing.T) {
		v := finesView(crimeRowsOf(), crimeRowsOf(),
			newFormRecord(commander.CrimeBountyPayoffLine, "Faction", "Made Up Syndicate"),
			newFormRecord(commander.CommitCrimeLine, "Power", "Made Up Power"),
		)
		v.FinesAndBounties.SumsGiven = false
		_, got := fineAnswer(t, v)
		requireAbsent(t, got, theSums...)
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"estimated_owed_cr"}) {
			t.Errorf("not_known parts = %v, want [estimated_owed_cr]", parts)
		}
		e := notKnownEntry(t, got, "estimated_owed_cr")
		if e["why"] != sumsNotGiven {
			t.Errorf("estimated_owed_cr's why = %v\nwant %v", e["why"], sumsNotGiven)
		}
		if _, ok := e["how_to_get_it"]; ok {
			t.Errorf("estimated_owed_cr has a how_to_get_it, want none: %v", e)
		}
		at := recordAt.Format(time.RFC3339)
		want := []map[string]any{
			{
				"line": "CrimeBountyPayoff", "written_at": at, "system": "Alpha Centauri", "game_version": "4.5.0.0",
				"jurisdiction_type": "Faction", "jurisdiction": "Made Up Syndicate",
				"fine": 300.0, "bounty": 1000.0, "confirmed": false, "confirmed_fine": 0.0, "confirmed_bounty": 1000.0,
			},
			{
				"line": "CommitCrime", "written_at": at, "system": "Alpha Centauri", "game_version": "4.5.0.0",
				"jurisdiction_type": "Power", "jurisdiction": "Made Up Power",
				"fine": 300.0, "bounty": 1000.0, "confirmed": false, "confirmed_fine": 0.0, "confirmed_bounty": 1000.0,
			},
		}
		if rows := rowsOf(t, got, "crime_records"); !reflect.DeepEqual(rows, want) {
			t.Errorf("crime_records = %v\nwant %v", rows, want)
		}
	})

	t.Run("rows_beside_records", func(t *testing.T) {
		// A line of both forms adds to its row and gives its records: the row
		// is listed, with its own estimate, and no sum is given.
		v := finesView(crimeRowsOf(), crimeRowsOf(crimeRow("Sol Workers' Party", "Sol", 1000, 1)),
			newFormRecord(commander.CommitCrimeLine, "Faction", "Made Up Syndicate"))
		v.FinesAndBounties.SumsGiven = false
		_, got := fineAnswer(t, v)
		rows := rowsOf(t, got, "bounties_on_player")
		if len(rows) != 1 || rows[0]["estimated_cr"] != 1000.0 || rows[0]["crimes"] != 1.0 {
			t.Errorf("bounties_on_player = %v, want the one row with its estimate", rows)
		}
		if n := len(rowsOf(t, got, "crime_records")); n != 1 {
			t.Errorf("the answer lists %d records, want 1", n)
		}
		requireAbsent(t, got, theSums...)
		notKnownEntry(t, got, "estimated_owed_cr")
	})

	t.Run("a_payment_record", func(t *testing.T) {
		// A payment's record alone withholds nothing: the sums are given.
		_, got := fineAnswer(t, finesView(crimeRowsOf(), crimeRowsOf(), paymentRecord("Sol Constitution Party")))
		want := []map[string]any{{
			"line": "PayFines", "written_at": recordAt.Format(time.RFC3339), "system": "Sol", "game_version": "4.4.2.1",
			"jurisdiction": "Sol Constitution Party", "all_fines": false,
		}}
		if rows := rowsOf(t, got, "crime_records"); !reflect.DeepEqual(rows, want) {
			t.Errorf("crime_records = %v\nwant %v", rows, want)
		}
		for _, sum := range theSums {
			if got[sum] != 0.0 {
				t.Errorf("%s = %v, want 0", sum, got[sum])
			}
		}
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing", got["not_known"])
		}
	})

	t.Run("a_record_with_nothing_given", func(t *testing.T) {
		r := commander.CrimeRecord{Line: commander.SurrenderLine, At: recordAt}
		v := finesView(crimeRowsOf(), crimeRowsOf(), r)
		v.FinesAndBounties.SumsGiven = false
		_, got := fineAnswer(t, v)
		want := []map[string]any{{"line": "Surrender", "written_at": recordAt.Format(time.RFC3339)}}
		if rows := rowsOf(t, got, "crime_records"); !reflect.DeepEqual(rows, want) {
			t.Errorf("crime_records = %v\nwant %v", rows, want)
		}
	})

	t.Run("records_left_out", func(t *testing.T) {
		records := make([]commander.CrimeRecord, commander.MaxCrimeRecords)
		for i := range records {
			records[i] = paymentRecord(fmt.Sprintf("Made Up Faction %02d", i))
		}
		v := finesView(crimeRowsOf(), crimeRowsOf(), records...)
		v.FinesAndBounties.RecordsLeftOut = 7
		_, got := fineAnswer(t, v)
		if n := len(rowsOf(t, got, "crime_records")); n != commander.MaxCrimeRecords {
			t.Errorf("the answer lists %d records, want %d", n, commander.MaxCrimeRecords)
		}
		if got["records_left_out"] != 7.0 {
			t.Errorf("records_left_out = %v, want 7", got["records_left_out"])
		}
		requireAbsent(t, got, "rows_left_out", "left_out_cr")
	})
}

// TestFinesAndBountiesShowsNoNotoriety checks that no property of the
// schema, and no key of an answer with every part given, is named for
// notoriety, a crime tier, being wanted or being hostile: the journal of
// update 4.5.0.0 gives no notoriety, and the server reads no tier.
func TestFinesAndBountiesShowsNoNotoriety(t *testing.T) {
	words := []string{"notoriety", "tier", "wanted", "hostile"}
	cs, _ := connect(t, &fakeTracker{})
	props := propertyNames(t, listedTool(t, cs, finesAndBounties).OutputSchema)
	if len(props) < 20 {
		t.Fatalf("the answer has the properties %v; the test checks too little", props)
	}
	if named := namedFor(props, words...); len(named) != 0 {
		t.Errorf("the answer has properties named for %v: %v", words, named)
	}
	v := finesView(crimeRowsOf(crimeRow("Mother Gaia", "Sol", 500, 1)), crimeRowsOf(crimeRow("Sol Workers' Party", "Sol", 1000, 1)),
		newFormRecord(commander.CommitCrimeLine, "Faction", "Made Up Syndicate"), paymentRecord("Sol Constitution Party"))
	v.FinesAndBounties.CrimeLinesNotRead, v.FinesAndBounties.DeathsNotFollowed = 1, 1
	_, got := fineAnswer(t, v)
	if named := namedFor(keysOf(got, ""), words...); len(named) != 0 {
		t.Errorf("the answer holds %v, want nothing named for %v", named, words)
	}
}

// TestFinesAndBountiesIsReadOnlyAndLocal checks the tool's annotations and
// that it takes no argument: it does not page.
func TestFinesAndBountiesIsReadOnlyAndLocal(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	tool := listedTool(t, cs, finesAndBounties)
	if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
		t.Errorf("annotations = %+v, want read-only", tool.Annotations)
	}
	if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
		t.Errorf("annotations = %+v, want open-world false: the tool calls no outside service", tool.Annotations)
	}
	b, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatalf("marshal input schema: %v", err)
	}
	var schema struct {
		Type       string         `json:"type"`
		Properties map[string]any `json:"properties"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatalf("decode input schema: %v", err)
	}
	if schema.Type != "object" || len(schema.Properties) != 0 {
		t.Errorf("input schema = %s, want an object with no properties", b)
	}
}

// finesAndBountiesDescriptionRules checks what fines_and_bounties'
// description must say.
func finesAndBountiesDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{fines: finesView(crimeRowsOf(), crimeRowsOf())}, finesAndBounties,
		"Reports the fines and bounties on the player in Elite Dangerous",
		"by faction and system", "an estimate", "not the vouchers the player earned", // what it answers
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"the true figure can be higher", "nothing else ends a row", // why it is an estimate
		"crime_records", "not frontier's", "no record is added up", // the records
		"a death is not followed", "notoriety is not shown", "counts_from_reason",
		fmt.Sprintf("look-back of %d days", int(commander.LookBack/(24*time.Hour))),
		fmt.Sprintf("at most %d rows of each kind", commander.MaxCrimeRows), // the limits, from commander
		fmt.Sprintf("and %d records are listed", commander.MaxCrimeRecords),
		"as_of is the time of the newest journal line",
	)
}

// largestFinesAndBounties is the most rows of each kind and the most records
// an answer lists, every name long, every value given and every figure the
// largest, with every count and every warning: once with the sums given, and
// once with them left out and listed in not_known.
func largestFinesAndBounties(t *testing.T) {
	rows := make([]commander.CrimeRow, commander.MaxCrimeRows)
	for i := range rows {
		rows[i] = commander.CrimeRow{
			Faction: longText(60), System: commander.Some(longText(60)), Estimated: math.MaxInt64, Crimes: math.MaxInt,
			LatestAt: crimeAt, GameVersion: commander.Some(longText(60)),
		}
	}
	records := make([]commander.CrimeRecord, commander.MaxCrimeRecords)
	for i := range records {
		records[i] = commander.CrimeRecord{
			Line: commander.CrimeBountyPayoffLine, At: recordAt,
			System: commander.Some(longText(60)), GameVersion: commander.Some(longText(60)),
			Jurisdiction: commander.Jurisdiction{
				Type: commander.Some(longText(60)), Name: commander.Some(longText(60)),
				Fine: commander.Some(int64(math.MinInt64)), Bounty: commander.Some(int64(math.MinInt64)), Confirmed: commander.Some(false),
				ConfirmedFine: commander.Some(int64(math.MinInt64)), ConfirmedBounty: commander.Some(int64(math.MinInt64)),
			},
			AllFines: commander.Some(false),
		}
	}
	l := commander.CrimeRows{Rows: rows, Sum: math.MaxInt64, LeftOut: math.MaxInt32, LeftOutSum: math.MaxInt64}
	for _, sums := range []bool{true, false} {
		v := finesView(l, l, records...)
		f := &v.FinesAndBounties
		f.Total, f.SumsGiven, f.RecordsLeftOut = math.MaxInt64, sums, math.MaxInt32
		f.RowsLeftOut, f.LeftOutTotal = 2*math.MaxInt32, math.MaxInt64
		f.CrimeLinesNotRead, f.PaymentsMatchingNothing, f.DeathsNotFollowed = math.MaxInt32, math.MaxInt32, math.MaxInt32
		v.LoginArriving = true
		v.Warnings = largestWarnings()
		text, got := fineAnswer(t, v)
		if len(rowsOf(t, got, "fines")) != commander.MaxCrimeRows || len(rowsOf(t, got, "bounties_on_player")) != commander.MaxCrimeRows ||
			len(rowsOf(t, got, "crime_records")) != commander.MaxCrimeRecords {
			t.Fatalf("the answer is not the largest: %d, %d rows and %d records",
				len(rowsOf(t, got, "fines")), len(rowsOf(t, got, "bounties_on_player")), len(rowsOf(t, got, "crime_records")))
		}
		if (got["estimated_owed_cr"] != nil) != sums {
			t.Fatalf("estimated_owed_cr = %v with the sums given %v", got["estimated_owed_cr"], sums)
		}
		fitsBudget(t, text)
	}
}

// finesAndBountiesFields are the property paths fines_and_bounties may
// answer with.
var finesAndBountiesFields = append([]string{
	"counts_from", "counts_from_reason",
	"fines", "fines[]", "fines[].faction", "fines[].system", "fines[].estimated_cr", "fines[].crimes", "fines[].latest_crime_at", "fines[].game_version",
	"bounties_on_player", "bounties_on_player[]", "bounties_on_player[].faction", "bounties_on_player[].system",
	"bounties_on_player[].estimated_cr", "bounties_on_player[].crimes", "bounties_on_player[].latest_crime_at", "bounties_on_player[].game_version",
	"estimated_fines_cr", "estimated_bounties_on_player_cr", "estimated_owed_cr", "rows_left_out", "left_out_cr",
	"crime_records", "crime_records[]", "crime_records[].line", "crime_records[].written_at", "crime_records[].system",
	"crime_records[].game_version", "crime_records[].jurisdiction_type", "crime_records[].jurisdiction",
	"crime_records[].fine", "crime_records[].bounty", "crime_records[].confirmed", "crime_records[].confirmed_fine",
	"crime_records[].confirmed_bounty", "crime_records[].all_fines",
	"records_left_out", "crime_lines_not_read", "payments_matching_nothing", "deaths_not_followed",
}, envelopeFields...)

// onlyListedFinesAndBounties fills a view of the fines and bounties with a
// marker in every text it can hold, and checks that the answer holds only
// fines_and_bounties' fields, each marker only where its field goes.
func onlyListedFinesAndBounties(t *testing.T) {
	row := func(kind string) commander.CrimeRow {
		return commander.CrimeRow{
			Faction: "M-" + kind + "faction", System: commander.Some("M-" + kind + "system"), Estimated: 9101, Crimes: 9102,
			LatestAt: crimeAt, GameVersion: commander.Some("M-" + kind + "version"),
		}
	}
	fines, bounties := crimeRowsOf(row("fine")), crimeRowsOf(row("bounty"))
	fines.LeftOut, fines.LeftOutSum = 1, 9103
	record := commander.CrimeRecord{
		Line: "M-line", At: recordAt, System: commander.Some("M-recordsystem"), GameVersion: commander.Some("M-recordversion"),
		Jurisdiction: commander.Jurisdiction{
			Type: commander.Some("M-jurisdictiontype"), Name: commander.Some("M-jurisdictionname"),
			Fine: commander.Some(int64(9201)), Bounty: commander.Some(int64(9202)), Confirmed: commander.Some(true),
			ConfirmedFine: commander.Some(int64(9203)), ConfirmedBounty: commander.Some(int64(9204)),
		},
		AllFines: commander.Some(true),
	}
	v := finesView(fines, bounties, record)
	f := &v.FinesAndBounties
	f.CountsFromReason = "M-reason"
	f.RecordsLeftOut, f.CrimeLinesNotRead, f.PaymentsMatchingNothing, f.DeathsNotFollowed = 9301, 9302, 9303, 9304
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v.FinesAndBounties), "FinesAndBounties")

	text, got := fineAnswer(t, v)
	onlyListed(t, text, got, finesAndBountiesFields, map[string]string{
		"M-finefaction": "fines[].faction", "M-finesystem": "fines[].system", "M-fineversion": "fines[].game_version",
		"M-bountyfaction": "bounties_on_player[].faction", "M-bountysystem": "bounties_on_player[].system",
		"M-bountyversion": "bounties_on_player[].game_version", "M-reason": "counts_from_reason",
		"M-line": "crime_records[].line", "M-recordsystem": "crime_records[].system", "M-recordversion": "crime_records[].game_version",
		"M-jurisdictiontype": "crime_records[].jurisdiction_type", "M-jurisdictionname": "crime_records[].jurisdiction",
	})
	for k, want := range map[string]float64{
		"rows_left_out": 1, "left_out_cr": 9103, "records_left_out": 9301,
		"crime_lines_not_read": 9302, "payments_matching_nothing": 9303, "deaths_not_followed": 9304,
		"estimated_owed_cr": 9101 + 9101,
	} {
		if got[k] != want {
			t.Errorf("%s = %v, want %v; the test no longer reaches it", k, got[k], want)
		}
	}
	// The sums left out: the same fields, and estimated_owed_cr in not_known.
	f.SumsGiven = false
	text, got = fineAnswer(t, v)
	onlyListed(t, text, got, finesAndBountiesFields, map[string]string{"M-jurisdictionname": "crime_records[].jurisdiction"})
	notKnownEntry(t, got, "estimated_owed_cr")
}
