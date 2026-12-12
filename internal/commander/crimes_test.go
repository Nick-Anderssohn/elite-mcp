package commander

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"
)

// Every amount of these tests is made up; the factions are well-known public
// ones or made up, and a Power is made up.

// madeUpPower is a Power that does not exist in the game.
const madeUpPower = "Made Up Power"

// checkedVersion is the game version of the files applied() and file() write.
const checkedVersion = "4.4.2.1"

// fined returns a CommitCrime of the old form with a fine of a faction; a
// faction "" is not given.
func fined(minutes int, faction string, fine int64) CrimeCommitted {
	return CrimeCommitted{Stamp: st(minutes), Faction: optText(faction), Fine: Some(fine)}
}

// bountied returns a CommitCrime of the old form with a bounty of a faction.
func bountied(minutes int, faction string, bounty int64) CrimeCommitted {
	return CrimeCommitted{Stamp: st(minutes), Faction: optText(faction), Bounty: Some(bounty)}
}

// optText returns a text given, or not given for "".
func optText(s string) Opt[string] {
	if s == "" {
		return Opt[string]{}
	}
	return Some(s)
}

// newForm returns a CommitCrime of the new form with its entries.
func newForm(minutes int, entries ...Jurisdiction) CrimeCommitted {
	return CrimeCommitted{Stamp: st(minutes), Jurisdictions: Some(entries)}
}

// crimeLine returns a CrimeConfirm, CrimeBountyPayoff or Surrender with its
// entries.
func crimeLine(minutes int, line CrimeLine, entries ...Jurisdiction) CrimeRecorded {
	return CrimeRecorded{Stamp: st(minutes), Line: line, Jurisdictions: Some(entries)}
}

// entry returns an entry of a faction with a fine, a bounty and whether it is
// confirmed.
func entry(name string, fine, bounty int64, confirmed bool) Jurisdiction {
	return Jurisdiction{Type: Some("Faction"), Name: Some(name), Fine: Some(fine), Bounty: Some(bounty), Confirmed: Some(confirmed)}
}

// payment returns a payment of a kind that names a faction, "" for none.
func payment(minutes int, kind CrimeKind, faction string) CrimePaid {
	return CrimePaid{Stamp: st(minutes), Kind: kind, AllFines: Some(false), Faction: optText(faction)}
}

// paymentOfAll returns a payment of a kind that says it paid all.
func paymentOfAll(minutes int, kind CrimeKind) CrimePaid {
	return CrimePaid{Stamp: st(minutes), Kind: kind, AllFines: Some(true)}
}

// withCrimes returns a State with a login of the default commander placed in
// Sol, then each event in order.
func withCrimes(events ...Event) *State {
	return applied(append([]Event{login(0, pilot, pilotFID), LoginListsArrived{Stamp: st(0)}, locatedIn(0, "Sol")}, events...)...)
}

// crimesOf returns the fines and bounties of the State, and fails the test
// when they are not known.
func crimesOf(t *testing.T, s *State) FinesAndBounties {
	t.Helper()
	v := s.FinesAndBounties()
	if v.Known != KnownYes {
		t.Fatalf("fines and bounties not known: %v", v.Known)
	}
	return v
}

// crimeRow returns a row of a file of checkedVersion; a system "" is none.
func crimeRow(faction, system string, estimated int64, crimes, latest int) CrimeRow {
	return CrimeRow{Faction: faction, System: optText(system), Estimated: estimated, Crimes: crimes,
		LatestAt: at(latest), GameVersion: Some(checkedVersion)}
}

// crimeRowsAre fails the test when rows are not want, in order.
func crimeRowsAre(t *testing.T, what string, got CrimeRows, want ...CrimeRow) {
	t.Helper()
	if want == nil {
		want = []CrimeRow{}
	}
	if !reflect.DeepEqual(got.Rows, want) {
		t.Errorf("%s = %+v\nwant %+v", what, got.Rows, want)
	}
}

// record returns the record of an entry of a line of checkedVersion; a system
// "" is none.
func record(line CrimeLine, minutes int, system string, j Jurisdiction) CrimeRecord {
	return CrimeRecord{Line: line, At: at(minutes), System: optText(system), GameVersion: Some(checkedVersion), Jurisdiction: j}
}

// paymentRecord returns the record of a payment that cleared no row.
func paymentRecord(line CrimeLine, minutes int, system, faction string, all Opt[bool]) CrimeRecord {
	return CrimeRecord{Line: line, At: at(minutes), System: optText(system), GameVersion: Some(checkedVersion),
		Jurisdiction: Jurisdiction{Name: optText(faction)}, AllFines: all}
}

// recordsAre fails the test when records are not want, in order.
func recordsAre(t *testing.T, got FinesAndBounties, want ...CrimeRecord) {
	t.Helper()
	if want == nil {
		want = []CrimeRecord{}
	}
	if !reflect.DeepEqual(got.Records, want) {
		t.Errorf("records = %+v\nwant %+v", got.Records, want)
	}
}

func TestCrimeListsAndLimits(t *testing.T) {
	wantLines := []CrimeLine{"CommitCrime", "CrimeConfirm", "CrimeBountyPayoff", "Surrender", "PayFines", "PayBounties"}
	lines := AllCrimeLines()
	if !slices.Equal(lines, wantLines) {
		t.Errorf("lines = %v, want %v", lines, wantLines)
	}
	lines[0] = "changed"
	if AllCrimeLines()[0] != CommitCrimeLine {
		t.Error("changing the slice returned changed the list of lines")
	}
	wantReasons := []CrimeCountsFromReason{"oldest_journal", "look_back_limit"}
	reasons := AllCrimeCountsFromReasons()
	if !slices.Equal(reasons, wantReasons) {
		t.Errorf("reasons = %v, want %v", reasons, wantReasons)
	}
	reasons[0] = "changed"
	if AllCrimeCountsFromReasons()[0] != CrimesCountFromOldestJournal {
		t.Error("changing the slice returned changed the list of reasons")
	}
	if MaxCrimeRows != 50 || MaxCrimeRecords != 40 {
		t.Errorf("MaxCrimeRows = %d, MaxCrimeRecords = %d; want 50 and 40", MaxCrimeRows, MaxCrimeRecords)
	}
}

func TestCrimeLedger(t *testing.T) {
	t.Run("a_fine_and_a_bounty", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, workers, 500), bountied(2, gaia, 1000)))
		crimeRowsAre(t, "fines", v.Fines, crimeRow(workers, "Sol", 500, 1, 1))
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "Sol", 1000, 1, 2))
		if v.Fines.Sum != 500 || v.Bounties.Sum != 1000 || v.Total != 1500 || !v.SumsGiven {
			t.Errorf("sums = %d, %d, %d, given %v; want 500, 1000, 1500, given", v.Fines.Sum, v.Bounties.Sum, v.Total, v.SumsGiven)
		}
		recordsAre(t, v)
		if v.CrimeLinesNotRead != 0 || v.PaymentsMatchingNothing != 0 || v.DeathsNotFollowed != 0 {
			t.Errorf("counts = %d, %d, %d; want none", v.CrimeLinesNotRead, v.PaymentsMatchingNothing, v.DeathsNotFollowed)
		}
	})

	t.Run("two_lines_one_row", func(t *testing.T) {
		v := crimesOf(t, withCrimes(bountied(1, gaia, 1000), bountied(2, gaia, 2000)))
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "Sol", 3000, 2, 2))
		crimeRowsAre(t, "fines", v.Fines)
	})

	t.Run("an_older_line_keeps_the_latest", func(t *testing.T) {
		// A line whose time is before the row's latest adds its amount and is
		// counted, and the row keeps the time and the game version of its
		// latest line.
		v := crimesOf(t, withCrimes(fined(5, gaia, 100), fined(3, gaia, 50)))
		crimeRowsAre(t, "fines", v.Fines, crimeRow(gaia, "Sol", 150, 2, 5))

		older := file(-1, login(-1440, pilot, pilotFID), locatedIn(-1440, "Sol"), fined(5, gaia, 100))
		older.header.GameVersion = "4.5.0.0"
		newer := file(0, login(0, pilot, pilotFID), fined(3, gaia, 50))
		v = crimesOf(t, replay(held(older, newer)))
		if got := v.Fines.Rows; len(got) != 1 || got[0].Estimated != 150 || got[0].Crimes != 2 ||
			!got[0].LatestAt.Equal(at(5)) || got[0].GameVersion != Some("4.5.0.0") {
			t.Errorf("fines = %+v, want one row of 150 from 2 lines, with the time and the version of the latest line, 4.5.0.0", got)
		}
		// A line of the same time as the latest is the latest.
		same := file(0, login(0, pilot, pilotFID), fined(5, gaia, 50))
		v = crimesOf(t, replay(held(older, same)))
		if got := v.Fines.Rows; len(got) != 1 || got[0].GameVersion != Some(checkedVersion) {
			t.Errorf("fines = %+v, want the version of the line applied last at the same time, %s", got, checkedVersion)
		}
	})

	t.Run("one_faction_in_two_systems", func(t *testing.T) {
		v := crimesOf(t, withCrimes(bountied(1, gaia, 1000), bountied(2, gaia, 2000), jumped(3, "Alpha Centauri"),
			bountied(4, gaia, 4000)))
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "Alpha Centauri", 4000, 1, 4), crimeRow(gaia, "Sol", 3000, 2, 2))
		if v.Bounties.Sum != 7000 {
			t.Errorf("sum = %d, want 7000", v.Bounties.Sum)
		}
	})

	t.Run("a_line_with_both", func(t *testing.T) {
		both := CrimeCommitted{Stamp: st(1), Faction: Some(gaia), Fine: Some(int64(300)), Bounty: Some(int64(700))}
		v := crimesOf(t, withCrimes(both))
		crimeRowsAre(t, "fines", v.Fines, crimeRow(gaia, "Sol", 300, 1, 1))
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "Sol", 700, 1, 1))
		if v.Total != 1000 || v.CrimeLinesNotRead != 0 {
			t.Errorf("total %d, not read %d; want 1000 and 0", v.Total, v.CrimeLinesNotRead)
		}
	})

	t.Run("a_payment_of_one_faction", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, gaia, 100), fined(2, workers, 200), jumped(3, "Alpha Centauri"), fined(4, gaia, 300),
			payment(5, CrimeFine, gaia)))
		crimeRowsAre(t, "fines", v.Fines, crimeRow(workers, "Sol", 200, 1, 2))
		if v.PaymentsMatchingNothing != 0 {
			t.Errorf("payments matching nothing = %d, want 0", v.PaymentsMatchingNothing)
		}
		recordsAre(t, v)
		// Factions are compared as written.
		v = crimesOf(t, withCrimes(fined(1, gaia, 100), payment(2, CrimeFine, "mother gaia")))
		crimeRowsAre(t, "fines after a payment of another spelling", v.Fines, crimeRow(gaia, "Sol", 100, 1, 1))
	})

	t.Run("a_payment_of_all", func(t *testing.T) {
		v := crimesOf(t, withCrimes(bountied(1, gaia, 100), bountied(2, workers, 200), jumped(3, "Alpha Centauri"),
			bountied(4, consti, 300), paymentOfAll(5, CrimeBounty)))
		crimeRowsAre(t, "bounties", v.Bounties)
		if v.Total != 0 || v.PaymentsMatchingNothing != 0 {
			t.Errorf("total %d, matching nothing %d; want 0 and 0", v.Total, v.PaymentsMatchingNothing)
		}
		// Paying all, with a faction named, still pays all.
		all := paymentOfAll(2, CrimeFine)
		all.Faction = Some(workers)
		v = crimesOf(t, withCrimes(fined(1, gaia, 100), all))
		crimeRowsAre(t, "fines after a payment of all that names a faction", v.Fines)
	})

	t.Run("a_payment_of_the_other_kind", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, gaia, 100), bountied(2, gaia, 200),
			payment(3, CrimeBounty, gaia)))
		crimeRowsAre(t, "fines, which a payment of bounties leaves", v.Fines, crimeRow(gaia, "Sol", 100, 1, 1))
		crimeRowsAre(t, "bounties", v.Bounties)
		v = crimesOf(t, withCrimes(fined(1, gaia, 100), paymentOfAll(2, CrimeBounty)))
		crimeRowsAre(t, "fines, which a payment of all bounties leaves", v.Fines, crimeRow(gaia, "Sol", 100, 1, 1))
		if v.PaymentsMatchingNothing != 1 {
			t.Errorf("payments matching nothing = %d, want 1", v.PaymentsMatchingNothing)
		}
	})

	t.Run("a_payment_matching_nothing_is_counted_and_recorded", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, gaia, 100), jumped(2, "Alpha Centauri"),
			payment(3, CrimeFine, consti),
			CrimePaid{Stamp: st(4), Kind: CrimeBounty},
			paymentOfAll(5, CrimeBounty),
			CrimePaid{Stamp: st(6), Kind: CrimeFine, Faction: Some("  ")},
		))
		crimeRowsAre(t, "fines", v.Fines, crimeRow(gaia, "Sol", 100, 1, 1))
		if v.PaymentsMatchingNothing != 4 {
			t.Errorf("payments matching nothing = %d, want 4", v.PaymentsMatchingNothing)
		}
		recordsAre(t, v,
			paymentRecord(PayFinesLine, 6, "Alpha Centauri", "", Opt[bool]{}),
			paymentRecord(PayBountiesLine, 5, "Alpha Centauri", "", Some(true)),
			paymentRecord(PayBountiesLine, 4, "Alpha Centauri", "", Opt[bool]{}),
			paymentRecord(PayFinesLine, 3, "Alpha Centauri", consti, Some(false)),
		)
		if !v.SumsGiven {
			t.Error("a payment's record withheld the sums")
		}
	})

	t.Run("a_payment_makes_no_row", func(t *testing.T) {
		v := crimesOf(t, withCrimes(payment(1, CrimeFine, gaia), paymentOfAll(2, CrimeBounty), payment(3, CrimeBounty, workers)))
		crimeRowsAre(t, "fines", v.Fines)
		crimeRowsAre(t, "bounties", v.Bounties)
		if v.Total != 0 || v.PaymentsMatchingNothing != 3 {
			t.Errorf("total %d, matching nothing %d; want 0 and 3", v.Total, v.PaymentsMatchingNothing)
		}
		// A crime after it counts from nothing.
		s := withCrimes(payment(1, CrimeFine, gaia))
		s.Apply(fined(2, gaia, 50))
		crimeRowsAre(t, "fines after a crime", crimesOf(t, s).Fines, crimeRow(gaia, "Sol", 50, 1, 2))
	})

	t.Run("the_system_is_the_place_at_the_line", func(t *testing.T) {
		v := crimesOf(t, withCrimes(locatedDocked(1, "Alpha Centauri", "Made Up Port", "Orbis"), fined(2, gaia, 100),
			CarrierJumped{Stamp: st(3), System: "Barnard's Star"}, bountied(4, gaia, 200), jumped(5, "Sol")))
		crimeRowsAre(t, "fines", v.Fines, crimeRow(gaia, "Alpha Centauri", 100, 1, 2))
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "Barnard's Star", 200, 1, 4))
	})

	t.Run("no_place_no_system", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), bountied(1, gaia, 1000), newForm(2, entry(workers, 0, 500, false)))
		v := crimesOf(t, s)
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "", 1000, 1, 1))
		recordsAre(t, v, record(CommitCrimeLine, 2, "", entry(workers, 0, 500, false)))
	})

	t.Run("the_game_version_of_the_file", func(t *testing.T) {
		older := file(-1, login(-1440, pilot, pilotFID), locatedIn(-1440, "Sol"), bountied(-1430, gaia, 100),
			fined(-1420, workers, 50))
		newer := file(0, login(0, pilot, pilotFID), bountied(1, gaia, 200), newForm(2, entry(consti, 0, 10, false)))
		newer.header.GameVersion = "4.5.0.0"
		v := crimesOf(t, replay(held(older, newer)))
		if got := v.Bounties.Rows; len(got) != 1 || got[0].GameVersion != Some("4.5.0.0") || !got[0].LatestAt.Equal(at(1)) {
			t.Errorf("bounties = %+v, want the version of the file of the latest line, 4.5.0.0", got)
		}
		if got := v.Fines.Rows; len(got) != 1 || got[0].GameVersion != Some(checkedVersion) {
			t.Errorf("fines = %+v, want the version of their file, %s", got, checkedVersion)
		}
		if got := v.Records; len(got) != 1 || got[0].GameVersion != Some("4.5.0.0") {
			t.Errorf("records = %+v, want the version of their file", got)
		}
		// A header not known, or of a version that is only spaces, gives no
		// version.
		for _, h := range []Header{{Known: false, GameVersion: "4.5.0.0"}, {Known: true, GameVersion: "  "}} {
			f := file(0, login(0, pilot, pilotFID), fined(1, gaia, 100), newForm(2, entry(consti, 0, 10, false)))
			f.header.Known, f.header.GameVersion = h.Known, h.GameVersion
			v := crimesOf(t, replay(held(f)))
			if v.Fines.Rows[0].GameVersion.Given || v.Records[0].GameVersion.Given {
				t.Errorf("header %+v: row %+v, record %+v; want no version", h, v.Fines.Rows[0], v.Records[0])
			}
		}
	})

	t.Run("nothing_else_ends_a_row", func(t *testing.T) {
		s := withCrimes(fined(1, gaia, 100), bountied(2, workers, 200))
		want := crimesOf(t, s)
		for _, e := range []Event{
			GameClosed{Stamp: st(3)},
			login(4, pilot, pilotFID), LoginListsArrived{Stamp: st(4)},
			jumped(5, "Alpha Centauri"),
			ShipSwitched{Stamp: st(6), TypeCode: "asp", ShipID: 3},
			ShipSold{Stamp: st(7), ShipID: 1},
			Died{Stamp: st(8)}, Resurrected{Stamp: st(9)},
			crimeLine(10, CrimeBountyPayoffLine, entry(workers, 0, 200, true)),
			crimeLine(11, SurrenderLine, Jurisdiction{Type: Some("Faction"), Name: Some(gaia)}),
			payment(12, CrimeFine, workers),
			payment(13, CrimeBounty, gaia),
			jumped(200*1440, "Sol"),
		} {
			s.Apply(e)
		}
		got := crimesOf(t, s)
		crimeRowsAre(t, "fines", got.Fines, want.Fines.Rows...)
		crimeRowsAre(t, "bounties", got.Bounties, want.Bounties.Rows...)
		if got.Total != 300 {
			t.Errorf("total = %d, want 300", got.Total)
		}
	})

	t.Run("kept_by_commander", func(t *testing.T) {
		s := withCrimes(fined(1, gaia, 100))
		s.Apply(login(2, other, otherFID))
		if v := crimesOf(t, s); len(v.Fines.Rows) != 0 || v.Total != 0 {
			t.Errorf("another commander: %+v, want nothing", v.Fines)
		}
		s.Apply(paymentOfAll(3, CrimeFine))
		s.Apply(fined(4, workers, 70))
		s.Apply(login(5, pilot, pilotFID))
		crimeRowsAre(t, "the first commander's fines", crimesOf(t, s).Fines, crimeRow(gaia, "Sol", 100, 1, 1))
	})
}

// TestCrimePaidLine holds the one place a payment's kind is turned into the
// journal's name of its line.
func TestCrimePaidLine(t *testing.T) {
	for kind, want := range map[CrimeKind]CrimeLine{CrimeFine: PayFinesLine, CrimeBounty: PayBountiesLine} {
		if got := (CrimePaid{Kind: kind}).Line(); got != want {
			t.Errorf("the line of a payment of %v is %q, want %q", kind, got, want)
		}
		if !slices.Contains(AllCrimeLines(), want) {
			t.Errorf("%q is not on the list of crime lines", want)
		}
	}
}

func TestCrimeRecords(t *testing.T) {
	t.Run("one_record_for_each_entry", func(t *testing.T) {
		power := Jurisdiction{Type: Some("Power"), Name: Some(madeUpPower), Fine: Some(int64(0)), Bounty: Some(int64(500)), Confirmed: Some(false)}
		v := crimesOf(t, withCrimes(newForm(1, entry(gaia, 0, 1000, false), power)))
		recordsAre(t, v, record(CommitCrimeLine, 1, "Sol", entry(gaia, 0, 1000, false)), record(CommitCrimeLine, 1, "Sol", power))
		crimeRowsAre(t, "fines", v.Fines)
		crimeRowsAre(t, "bounties", v.Bounties)
		if v.CrimeLinesNotRead != 0 || v.RecordsLeftOut != 0 {
			t.Errorf("not read %d, left out %d; want 0 and 0", v.CrimeLinesNotRead, v.RecordsLeftOut)
		}
	})

	t.Run("each_of_the_four_crime_lines", func(t *testing.T) {
		confirmed := Jurisdiction{Type: Some("Faction"), Name: Some(gaia), ConfirmedBounty: Some(int64(1000)), ConfirmedFine: Some(int64(0))}
		paidOff := Jurisdiction{Type: Some("Faction"), Name: Some(gaia), Bounty: Some(int64(1000)), Fine: Some(int64(0))}
		surrendered := Jurisdiction{Type: Some("Faction"), Name: Some(gaia)}
		v := crimesOf(t, withCrimes(
			newForm(1, entry(gaia, 0, 1000, false)),
			crimeLine(2, CrimeConfirmLine, confirmed),
			crimeLine(3, CrimeBountyPayoffLine, paidOff),
			crimeLine(4, SurrenderLine, surrendered),
		))
		recordsAre(t, v,
			record(SurrenderLine, 4, "Sol", surrendered),
			record(CrimeBountyPayoffLine, 3, "Sol", paidOff),
			record(CrimeConfirmLine, 2, "Sol", confirmed),
			record(CommitCrimeLine, 1, "Sol", entry(gaia, 0, 1000, false)),
		)
		crimeRowsAre(t, "bounties", v.Bounties)
	})

	t.Run("a_line_of_both_forms_does_both", func(t *testing.T) {
		both := newForm(1, entry(workers, 0, 500, false))
		both.Faction, both.Bounty = Some(gaia), Some(int64(1000))
		v := crimesOf(t, withCrimes(both))
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "Sol", 1000, 1, 1))
		recordsAre(t, v, record(CommitCrimeLine, 1, "Sol", entry(workers, 0, 500, false)))
		if v.CrimeLinesNotRead != 0 || v.SumsGiven {
			t.Errorf("not read %d, sums given %v; want 0 and not given", v.CrimeLinesNotRead, v.SumsGiven)
		}
	})

	t.Run("a_line_that_gives_nothing_is_counted", func(t *testing.T) {
		v := crimesOf(t, withCrimes(
			CrimeCommitted{Stamp: st(1)},
			fined(2, gaia, 0),
			bountied(3, gaia, -100),
			fined(4, "", 100),
			CrimeCommitted{Stamp: st(5), Faction: Some(" "), Bounty: Some(int64(100))},
			CrimeRecorded{Stamp: st(6), Line: CrimeConfirmLine},
			CrimeRecorded{Stamp: st(7), Line: SurrenderLine},
		))
		if v.CrimeLinesNotRead != 7 {
			t.Errorf("crime lines not read = %d, want 7", v.CrimeLinesNotRead)
		}
		crimeRowsAre(t, "fines", v.Fines)
		crimeRowsAre(t, "bounties", v.Bounties)
		recordsAre(t, v)
	})

	t.Run("an_empty_list_is_counted", func(t *testing.T) {
		v := crimesOf(t, withCrimes(newForm(1), crimeLine(2, CrimeBountyPayoffLine)))
		if v.CrimeLinesNotRead != 2 || len(v.Records) != 0 {
			t.Errorf("not read %d, records %+v; want 2 and none", v.CrimeLinesNotRead, v.Records)
		}
		// An entry with nothing is still an entry, and gives a record.
		v = crimesOf(t, withCrimes(newForm(1, Jurisdiction{})))
		recordsAre(t, v, record(CommitCrimeLine, 1, "Sol", Jurisdiction{}))
		if v.CrimeLinesNotRead != 0 {
			t.Errorf("an entry with nothing: not read %d, want 0", v.CrimeLinesNotRead)
		}
	})

	t.Run("a_record_changes_no_row", func(t *testing.T) {
		v := crimesOf(t, withCrimes(
			bountied(1, gaia, 1000), fined(2, gaia, 300),
			newForm(3, entry(gaia, 200, 5000, true)),
			crimeLine(4, CrimeConfirmLine, Jurisdiction{Type: Some("Faction"), Name: Some(gaia), ConfirmedBounty: Some(int64(1000))}),
			crimeLine(5, CrimeBountyPayoffLine, entry(gaia, 300, 1000, true)),
			crimeLine(6, SurrenderLine, Jurisdiction{Type: Some("Faction"), Name: Some(gaia)}),
		))
		crimeRowsAre(t, "bounties", v.Bounties, crimeRow(gaia, "Sol", 1000, 1, 1))
		crimeRowsAre(t, "fines", v.Fines, crimeRow(gaia, "Sol", 300, 1, 2))
		if v.Fines.Sum != 300 || v.Bounties.Sum != 1000 || v.Total != 1300 {
			t.Errorf("sums = %d, %d, %d; want the rows' alone: 300, 1000, 1300", v.Fines.Sum, v.Bounties.Sum, v.Total)
		}
	})

	t.Run("nothing_changes_a_record", func(t *testing.T) {
		s := withCrimes(newForm(1, entry(gaia, 0, 1000, false), entry(workers, 300, 0, true)))
		want := crimesOf(t, s).Records
		for _, e := range []Event{
			paymentOfAll(2, CrimeBounty), paymentOfAll(3, CrimeFine),
			payment(4, CrimeBounty, gaia), payment(5, CrimeFine, workers),
			crimeLine(6, CrimeBountyPayoffLine, entry(gaia, 0, 1000, true)),
			newForm(7, entry(gaia, 0, 2000, true)),
			Died{Stamp: st(8)}, Resurrected{Stamp: st(9)},
			jumped(10, "Alpha Centauri"),
			login(11, pilot, pilotFID), LoginListsArrived{Stamp: st(11)},
			jumped(200*1440, "Sol"),
		} {
			s.Apply(e)
		}
		got := crimesOf(t, s).Records
		if len(got) < len(want) || !reflect.DeepEqual(got[len(got)-len(want):], want) {
			t.Errorf("records = %+v\nwant them to end in %+v, unchanged", got, want)
		}
	})

	t.Run("no_sum_once_a_line_gave_a_record", func(t *testing.T) {
		s := withCrimes(fined(1, gaia, 100), bountied(2, workers, 200))
		if v := crimesOf(t, s); !v.SumsGiven {
			t.Fatal("sums not given before any record")
		}
		s.Apply(crimeLine(3, SurrenderLine, Jurisdiction{}))
		v := crimesOf(t, s)
		if v.SumsGiven {
			t.Error("sums given once a crime line gave a record")
		}
		if v.Fines.Sum != 100 || v.Bounties.Sum != 200 || v.Total != 300 {
			t.Errorf("sums = %d, %d, %d; want them still held: 100, 200, 300", v.Fines.Sum, v.Bounties.Sum, v.Total)
		}
		// A payment that clears every row does not give the sums back.
		s.Apply(paymentOfAll(4, CrimeFine))
		s.Apply(paymentOfAll(5, CrimeBounty))
		if v := crimesOf(t, s); v.SumsGiven {
			t.Error("sums given again once the rows were paid")
		}
	})

	t.Run("no_sum_once_a_line_was_not_read", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, gaia, 100), CrimeCommitted{Stamp: st(2)}))
		if v.SumsGiven || v.CrimeLinesNotRead != 1 || v.Fines.Sum != 100 {
			t.Errorf("sums given %v, not read %d, fines %d; want not given, 1, 100", v.SumsGiven, v.CrimeLinesNotRead, v.Fines.Sum)
		}
	})

	t.Run("sums_with_a_payment_record_alone", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, gaia, 100), payment(2, CrimeFine, consti)))
		if !v.SumsGiven || len(v.Records) != 1 || v.Total != 100 {
			t.Errorf("sums given %v, %d records, total %d; want given, 1, 100", v.SumsGiven, len(v.Records), v.Total)
		}
	})

	t.Run("newest_first", func(t *testing.T) {
		first, second := entry(gaia, 0, 1000, false), entry(workers, 300, 0, true)
		confirmed := Jurisdiction{Type: Some("Faction"), Name: Some(gaia), ConfirmedBounty: Some(int64(1000))}
		v := crimesOf(t, withCrimes(
			newForm(1, first, second),
			crimeLine(2, CrimeConfirmLine, confirmed),
			payment(3, CrimeBounty, consti),
		))
		recordsAre(t, v,
			paymentRecord(PayBountiesLine, 3, "Sol", consti, Some(false)),
			record(CrimeConfirmLine, 2, "Sol", confirmed),
			record(CommitCrimeLine, 1, "Sol", first),
			record(CommitCrimeLine, 1, "Sol", second),
		)
	})

	t.Run("left_out_past_the_limit", func(t *testing.T) {
		var events []Event
		for i := range MaxCrimeRecords + 2 {
			events = append(events, newForm(i+1, entry(fmt.Sprintf("Made Up Faction %03d", i), 0, int64(100+i), false)))
		}
		// The newest line has two entries.
		events = append(events, newForm(MaxCrimeRecords+3, entry(gaia, 0, 1, false), entry(workers, 0, 2, false)))
		v := crimesOf(t, withCrimes(events...))
		if len(v.Records) != MaxCrimeRecords || v.RecordsLeftOut != 4 {
			t.Fatalf("%d records, %d left out; want %d and 4", len(v.Records), v.RecordsLeftOut, MaxCrimeRecords)
		}
		if v.Records[0].Jurisdiction.Name != Some(gaia) || v.Records[1].Jurisdiction.Name != Some(workers) {
			t.Errorf("first records = %+v, want the newest line's entries in its order", v.Records[:2])
		}
		if last := v.Records[MaxCrimeRecords-1]; last.Jurisdiction.Name != Some("Made Up Faction 004") {
			t.Errorf("last record listed = %+v, want the oldest four left out", last)
		}
		// At the limit, nothing is left out.
		v = crimesOf(t, withCrimes(events[:MaxCrimeRecords]...))
		if len(v.Records) != MaxCrimeRecords || v.RecordsLeftOut != 0 {
			t.Errorf("at the limit: %d records, %d left out", len(v.Records), v.RecordsLeftOut)
		}
	})
}

func TestCrimeDeaths(t *testing.T) {
	t.Run("after_the_oldest_row", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, gaia, 100), Died{Stamp: st(2)}, bountied(3, workers, 200), Died{Stamp: st(4)}))
		if v.DeathsNotFollowed != 2 {
			t.Errorf("deaths not followed = %d, want 2", v.DeathsNotFollowed)
		}
		crimeRowsAre(t, "fines, which a death leaves", v.Fines, crimeRow(gaia, "Sol", 100, 1, 1))
		crimeRowsAre(t, "bounties, which a death leaves", v.Bounties, crimeRow(workers, "Sol", 200, 1, 3))
		// The row's earliest line counts, not its latest.
		v = crimesOf(t, withCrimes(fined(1, gaia, 100), Died{Stamp: st(2)}, fined(3, gaia, 50)))
		if v.DeathsNotFollowed != 1 {
			t.Errorf("deaths after the row's first line = %d, want 1", v.DeathsNotFollowed)
		}
	})

	t.Run("before_the_oldest_row", func(t *testing.T) {
		v := crimesOf(t, withCrimes(Died{Stamp: st(1)}, fined(2, gaia, 100)))
		if v.DeathsNotFollowed != 0 {
			t.Errorf("a death before the row: %d not followed, want 0", v.DeathsNotFollowed)
		}
		// A row paid is no longer held: the deaths count from the oldest row
		// still held.
		v = crimesOf(t, withCrimes(fined(1, gaia, 100), Died{Stamp: st(2)}, bountied(3, workers, 200), Died{Stamp: st(4)},
			payment(5, CrimeFine, gaia)))
		if v.DeathsNotFollowed != 1 {
			t.Errorf("after the oldest row was paid: %d not followed, want 1", v.DeathsNotFollowed)
		}
	})

	t.Run("after_the_oldest_crime_record", func(t *testing.T) {
		v := crimesOf(t, withCrimes(crimeLine(1, CrimeConfirmLine, Jurisdiction{}), Died{Stamp: st(2)}, fined(3, gaia, 100),
			Died{Stamp: st(4)}, paymentOfAll(5, CrimeFine)))
		if v.DeathsNotFollowed != 2 {
			t.Errorf("deaths not followed = %d, want 2: a record is never paid", v.DeathsNotFollowed)
		}
	})

	t.Run("a_payment_record_alone_counts_none", func(t *testing.T) {
		v := crimesOf(t, withCrimes(payment(1, CrimeFine, gaia), Died{Stamp: st(2)}))
		if v.DeathsNotFollowed != 0 || v.PaymentsMatchingNothing != 1 {
			t.Errorf("deaths not followed %d, payments matching nothing %d; want 0 and 1", v.DeathsNotFollowed, v.PaymentsMatchingNothing)
		}
	})

	t.Run("in_the_same_second_by_file_order", func(t *testing.T) {
		v := crimesOf(t, withCrimes(Died{Stamp: st(1)}, fined(1, gaia, 100)))
		if v.DeathsNotFollowed != 0 {
			t.Errorf("a death applied before the crime of the same second: %d, want 0", v.DeathsNotFollowed)
		}
		v = crimesOf(t, withCrimes(fined(1, gaia, 100), Died{Stamp: st(1)}))
		if v.DeathsNotFollowed != 1 {
			t.Errorf("a death applied after the crime of the same second: %d, want 1", v.DeathsNotFollowed)
		}
		v = crimesOf(t, withCrimes(Died{Stamp: st(1)}, newForm(1, Jurisdiction{}), Died{Stamp: st(1)}))
		if v.DeathsNotFollowed != 1 {
			t.Errorf("deaths around a record of the same second: %d, want 1", v.DeathsNotFollowed)
		}
	})

	t.Run("none_with_no_row_and_no_record", func(t *testing.T) {
		s := withCrimes(Died{Stamp: st(1)}, Died{Stamp: st(2)})
		if v := crimesOf(t, s); v.DeathsNotFollowed != 0 {
			t.Errorf("deaths with nothing held: %d, want 0", v.DeathsNotFollowed)
		}
		// The death still clears the vouchers.
		s = withCrimes(awarded(1, VoucherBounty, gaia, 1000), fined(2, gaia, 100), Died{Stamp: st(3)})
		if v := vouchersOf(t, s); v.Total != 0 || v.CountsFromReason != CountsFromLastDeath {
			t.Errorf("vouchers after a death = %+v, want them cleared", v)
		}
		if v := crimesOf(t, s); v.Total != 100 || v.DeathsNotFollowed != 1 {
			t.Errorf("fines after a death: total %d, %d not followed; want 100 and 1", v.Total, v.DeathsNotFollowed)
		}
	})
}

func TestCrimeRows(t *testing.T) {
	t.Run("largest_first", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID),
			fined(1, "B Made Up", 100), // no place yet
			locatedIn(2, "Sol"),
			fined(3, "B Made Up", 100), fined(4, "A Made Up", 100), fined(5, workers, 5000),
			jumped(6, "Alpha Centauri"),
			fined(7, "B Made Up", 100), fined(8, gaia, 300),
		)
		v := crimesOf(t, s)
		crimeRowsAre(t, "fines", v.Fines,
			crimeRow(workers, "Sol", 5000, 1, 5),
			crimeRow(gaia, "Alpha Centauri", 300, 1, 8),
			crimeRow("A Made Up", "Sol", 100, 1, 4),
			crimeRow("B Made Up", "", 100, 1, 1),
			crimeRow("B Made Up", "Alpha Centauri", 100, 1, 7),
			crimeRow("B Made Up", "Sol", 100, 1, 3),
		)
	})

	t.Run("left_out_past_the_limit", func(t *testing.T) {
		var events []Event
		var sum int64
		for i := range MaxCrimeRows + 3 {
			events = append(events, fined(i+1, fmt.Sprintf("Made Up Faction %03d", i), int64(1000+i)))
			sum += int64(1000 + i)
		}
		events = append(events, bountied(MaxCrimeRows+4, gaia, 7))
		v := crimesOf(t, withCrimes(events...))
		f := v.Fines
		if len(f.Rows) != MaxCrimeRows || f.LeftOut != 3 || f.LeftOutSum != 1000+1001+1002 {
			t.Fatalf("%d rows, %d left out of %d; want %d, 3 of 3003", len(f.Rows), f.LeftOut, f.LeftOutSum, MaxCrimeRows)
		}
		if f.Sum != sum || v.Total != sum+7 {
			t.Errorf("sum %d, total %d; want %d and %d, the rows left out included", f.Sum, v.Total, sum, sum+7)
		}
		if v.RowsLeftOut != 3 || v.LeftOutTotal != 1000+1001+1002 {
			t.Errorf("of both kinds, %d rows left out of %d; want 3 of 3003", v.RowsLeftOut, v.LeftOutTotal)
		}
		if f.Rows[0].Estimated != int64(1000+MaxCrimeRows+2) || f.Rows[MaxCrimeRows-1].Estimated != 1003 {
			t.Errorf("rows from %d to %d, want the largest", f.Rows[0].Estimated, f.Rows[MaxCrimeRows-1].Estimated)
		}
		if v.Bounties.LeftOut != 0 || len(v.Bounties.Rows) != 1 {
			t.Errorf("bounties: %d rows, %d left out; want 1 and none: each kind has its own limit", len(v.Bounties.Rows), v.Bounties.LeftOut)
		}
		// At the limit, nothing is left out.
		v = crimesOf(t, withCrimes(events[:MaxCrimeRows]...))
		if v.Fines.LeftOut != 0 || v.Fines.LeftOutSum != 0 || len(v.Fines.Rows) != MaxCrimeRows {
			t.Errorf("at the limit: %d rows, %d left out", len(v.Fines.Rows), v.Fines.LeftOut)
		}
		if v.RowsLeftOut != 0 || v.LeftOutTotal != 0 {
			t.Errorf("at the limit, of both kinds: %d rows left out of %d, want none", v.RowsLeftOut, v.LeftOutTotal)
		}
	})

	t.Run("left_out_of_both_kinds", func(t *testing.T) {
		// One row of each kind past the limit: neither kind's left-out sum
		// passes the largest amount, and the two together do.
		const each = math.MaxInt64/2 + 10
		var events []Event
		for i := range MaxCrimeRows + 1 {
			faction := fmt.Sprintf("Made Up Faction %03d", i)
			events = append(events, fined(2*i+1, faction, each), bountied(2*i+2, faction, each))
		}
		v := crimesOf(t, withCrimes(events...))
		if v.Fines.LeftOut != 1 || v.Bounties.LeftOut != 1 || v.RowsLeftOut != 2 {
			t.Errorf("left out: %d fines, %d bounties, %d of both; want 1, 1 and 2", v.Fines.LeftOut, v.Bounties.LeftOut, v.RowsLeftOut)
		}
		if v.Fines.LeftOutSum != each || v.Bounties.LeftOutSum != each {
			t.Errorf("left out: %d of fines, %d of bounties; want %d of each", v.Fines.LeftOutSum, v.Bounties.LeftOutSum, int64(each))
		}
		if v.LeftOutTotal != math.MaxInt64 {
			t.Errorf("left out of both kinds: %d, want it held at the largest amount, never wrapped", v.LeftOutTotal)
		}
	})

	t.Run("no_sum_past_the_largest_amount", func(t *testing.T) {
		v := crimesOf(t, withCrimes(fined(1, gaia, math.MaxInt64), fined(2, gaia, 5), bountied(3, gaia, math.MaxInt64)))
		if v.Fines.Rows[0].Estimated != math.MaxInt64 || v.Fines.Sum != math.MaxInt64 || v.Total != math.MaxInt64 {
			t.Errorf("row %d, sum %d, total %d; want each held at the largest amount", v.Fines.Rows[0].Estimated, v.Fines.Sum, v.Total)
		}
	})
}

func TestCrimesView(t *testing.T) {
	if v := NewState().FinesAndBounties(); v.Known != NotInJournals || v.Fines.Rows != nil || v.Records != nil {
		t.Errorf("no commander: %+v, want not in the journals", v)
	}
	// A crime before any login is no one's.
	s := applied(fined(0, gaia, 1000), login(1, pilot, pilotFID))
	if v := crimesOf(t, s); v.Total != 0 || len(v.Fines.Rows) != 0 || v.CrimeLinesNotRead != 0 {
		t.Errorf("a crime before any login: %+v, want nothing", v)
	}
	// With nothing, the lists are empty and the sums 0 and given: that is an
	// answer.
	if v := crimesOf(t, withCrimes()); v.Fines.Rows == nil || v.Bounties.Rows == nil || v.Records == nil || v.Total != 0 || !v.SumsGiven {
		t.Errorf("nothing: %+v, want empty lists and given sums", v)
	}
	// During a login still arriving, the view is known.
	if v := applied(login(0, pilot, pilotFID), fined(1, gaia, 10)).FinesAndBounties(); v.Known != KnownYes || v.Total != 10 {
		t.Errorf("during a login: %+v, want the estimate", v)
	}
	// A copy.
	s = withCrimes(fined(1, gaia, 100), newForm(2, entry(workers, 0, 5, false)))
	v := s.FinesAndBounties()
	v.Fines.Rows[0].Estimated = 1
	v.Records[0].Jurisdiction.Name = Some("changed")
	if got := crimesOf(t, s); got.Fines.Rows[0].Estimated != 100 || got.Records[0].Jurisdiction.Name != Some(workers) {
		t.Error("changing a copy changed the state")
	}
	// The warnings of a view that is not known are none, whatever it holds.
	if w := crimeWarnings(FinesAndBounties{Known: NotInJournals, CrimeLinesNotRead: 2}); w != nil {
		t.Errorf("warnings of a view not known = %+v, want none", w)
	}
	if w := crimeWarnings(crimesOf(t, withCrimes(fined(1, gaia, 1)))); w != nil {
		t.Errorf("warnings with every count at 0 = %+v, want none", w)
	}
}

// finesFrom asks a Tracker for FinesAndBounties and fails the test on an
// error.
func finesFrom(t *testing.T, tr *Tracker) FinesAndBountiesView {
	t.Helper()
	v, err := tr.FinesAndBounties(t.Context())
	if err != nil {
		t.Fatalf("FinesAndBounties: %v", err)
	}
	return v
}

func TestCrimesCountFrom(t *testing.T) {
	t.Run("oldest_journal", func(t *testing.T) {
		src := source(file(-3, login(-3*1440, pilot, pilotFID), locatedIn(-3*1440, "Sol"), fined(-3*1440+1, gaia, 100)),
			file(-1), file(0, login(0, pilot, pilotFID)))
		v := finesFrom(t, track(src))
		if v.FinesAndBounties.CountsFromReason != CrimesCountFromOldestJournal || !v.FinesAndBounties.CountsFrom.Equal(t0.AddDate(0, 0, -3)) {
			t.Errorf("counts from %v, %v; want the oldest file's start %v", v.FinesAndBounties.CountsFrom, v.FinesAndBounties.CountsFromReason, t0.AddDate(0, 0, -3))
		}
		if src.olderCalls != 3 || v.Counts.FilesWalked != 3 {
			t.Errorf("%d Older calls, %d files walked; want 3 and 3: every file read", src.olderCalls, v.Counts.FilesWalked)
		}
		crimeRowsAre(t, "fines", v.FinesAndBounties.Fines, crimeRow(gaia, "Sol", 100, 1, -3*1440+1))
		// A death in reach does not stop the walk.
		src = source(file(-2, login(-2880, pilot, pilotFID), fined(-2870, gaia, 100)),
			file(0, login(0, pilot, pilotFID), Died{Stamp: st(1)}))
		if v := finesFrom(t, track(src)); src.olderCalls != 2 || v.FinesAndBounties.Total != 100 || v.FinesAndBounties.DeathsNotFollowed != 1 {
			t.Errorf("%d Older calls, total %d, %d deaths not followed; want 2, 100, 1", src.olderCalls, v.FinesAndBounties.Total, v.FinesAndBounties.DeathsNotFollowed)
		}
	})
	t.Run("look_back_limit", func(t *testing.T) {
		src := source(
			file(-200, login(-200*1440, pilot, pilotFID), fined(-200*1440+1, gaia, 99999)),
			file(-170, login(-170*1440, pilot, pilotFID), locatedIn(-170*1440, "Sol"), bountied(-170*1440+1, workers, 1000)),
			file(-10, login(-10*1440, pilot, pilotFID), payment(-10*1440+1, CrimeFine, gaia)),
			file(0, login(0, pilot, pilotFID)),
		)
		v := finesFrom(t, track(src))
		if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
			t.Errorf("%d files walked after %d Older calls, want 3 and 3: every file inside the cap, not the one past it", v.Counts.FilesWalked, src.olderCalls)
		}
		got := v.FinesAndBounties
		if got.CountsFromReason != CrimesCountFromLookBackLimit || !got.CountsFrom.Equal(t0.AddDate(0, 0, -170)) {
			t.Errorf("counts from %v, %v; want the start of the oldest file inside the cap, %v", got.CountsFrom, got.CountsFromReason, t0.AddDate(0, 0, -170))
		}
		crimeRowsAre(t, "fines: the crime past the cap is in no answer", got.Fines)
		crimeRowsAre(t, "bounties", got.Bounties, crimeRow(workers, "Sol", 1000, 1, -170*1440+1))
		if got.PaymentsMatchingNothing != 1 {
			t.Errorf("payments matching nothing = %d, want 1: the payment of the crime past the cap", got.PaymentsMatchingNothing)
		}
	})
}

// TestCrimeLedgerDoesNotDependOnTheWalk checks that the answer is the same
// whichever question was asked before it: no other question's walk, shorter
// or deeper, changes what the estimate and the records hold.
func TestCrimeLedgerDoesNotDependOnTheWalk(t *testing.T) {
	folder := func() *fakeSource {
		return source(
			file(-200, login(-200*1440, pilot, pilotFID), fined(-200*1440+1, gaia, 99999)),
			file(-2, login(-2880, pilot, pilotFID), locatedDocked(-2880, "Sol", "Abraham Lincoln", "Orbis"), activeList(-2880),
				acceptance(-2870, 1, 6000), fined(-2860, gaia, 500), bountied(-2850, workers, 1000),
				newForm(-2840, entry(consti, 0, 300, false)), payment(-2830, CrimeFine, consti)),
			file(-1, login(-1440, pilot, pilotFID), jumped(-1430, "Alpha Centauri"), bountied(-1420, workers, 2000),
				CrimeCommitted{Stamp: st(-1410)}),
			file(0, login(0, pilot, pilotFID), Died{Stamp: st(2)}, activeList(4, listEntry(1, 0))),
		)
	}
	asked := map[string]func(t *testing.T, tr *Tracker){
		"status":   func(t *testing.T, tr *Tracker) { status(t, tr) },
		"place":    func(t *testing.T, tr *Tracker) { place(t, tr) },
		"missions": func(t *testing.T, tr *Tracker) { missionsOf(t, tr) },
		"ranks": func(t *testing.T, tr *Tracker) {
			if _, err := tr.Ranks(t.Context()); err != nil {
				t.Fatal(err)
			}
		},
		"vouchers":           func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
		"fines_and_bounties": func(t *testing.T, tr *Tracker) { finesFrom(t, tr) },
	}
	first := finesFrom(t, track(folder())).FinesAndBounties
	if first.Total == 0 || len(first.Records) == 0 || first.DeathsNotFollowed == 0 {
		t.Fatalf("the folder's answer is thin: %+v; the test compares too little", first)
	}
	for question, ask := range asked {
		tr := track(folder())
		ask(t, tr)
		if got := finesFrom(t, tr).FinesAndBounties; !reflect.DeepEqual(got, first) {
			t.Errorf("after %s: %+v\nwant %+v, as when asked first", question, got, first)
		}
	}
}

// crimeWarningKinds are the three warning kinds of the fines and bounties.
var crimeWarningKinds = []WarningKind{WarnCrimeLinesNotRead, WarnPaymentsMatchingNothing, WarnDeathsNotFollowed}

func TestTrackerFinesAndBounties(t *testing.T) {
	folder := func() *fakeSource {
		return source(
			file(-1, login(-1440, pilot, pilotFID), locatedIn(-1440, "Sol"), fined(-1430, gaia, 500),
				CrimeCommitted{Stamp: st(-1420)}, CrimeRecorded{Stamp: st(-1415), Line: SurrenderLine}),
			file(0, login(0, pilot, pilotFID), Died{Stamp: st(1)}, payment(2, CrimeBounty, workers),
				payment(3, CrimeFine, consti), Died{Stamp: st(4)}),
		)
	}
	src := folder()
	v := finesFrom(t, track(src))
	if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
		t.Error("the question read a side file")
	}
	if src.olderCalls != 2 || v.Counts.FilesWalked != 2 {
		t.Errorf("%d Older calls, %d files walked; want 2 and 2: the whole look-back", src.olderCalls, v.Counts.FilesWalked)
	}
	crimeRowsAre(t, "fines", v.FinesAndBounties.Fines, crimeRow(gaia, "Sol", 500, 1, -1430))
	for _, want := range []Warning{
		{Kind: WarnCrimeLinesNotRead, Count: 2},
		{Kind: WarnPaymentsMatchingNothing, Count: 2},
		{Kind: WarnDeathsNotFollowed, Count: 2},
	} {
		if !slices.Contains(v.Warnings, want) {
			t.Errorf("the view's warnings = %+v, want %+v among them", v.Warnings, want)
		}
	}
	if !v.TakenAt.Equal(t0.Add(24 * time.Hour)) {
		t.Errorf("taken at %v, want the Tracker's clock", v.TakenAt)
	}

	t.Run("no_other_view_carries_its_warnings", func(t *testing.T) {
		for name, meta := range views(t, track(folder())) {
			got := 0
			for _, w := range meta.Warnings {
				if slices.Contains(crimeWarningKinds, w.Kind) {
					got++
				}
			}
			want := 0
			if name == "FinesAndBounties" {
				want = 3
			}
			if got != want {
				t.Errorf("%s carries %d warnings of the fines and bounties, want %d", name, got, want)
			}
		}
	})

	t.Run("not_known_without_a_login", func(t *testing.T) {
		src := source(file(-1, fined(-1430, gaia, 500), CrimeCommitted{Stamp: st(-1420)}), file(0))
		v := finesFrom(t, track(src))
		if v.FinesAndBounties.Known != NotInJournals {
			t.Errorf("known = %v, want not in the journals", v.FinesAndBounties.Known)
		}
		for _, w := range v.Warnings {
			if slices.Contains(crimeWarningKinds, w.Kind) {
				t.Errorf("a view not known carries %+v", w)
			}
		}
	})

	t.Run("no_warning_when_every_count_is_zero", func(t *testing.T) {
		v := finesFrom(t, track(source(file(0, login(0, pilot, pilotFID), fined(1, gaia, 5)))))
		for _, w := range v.Warnings {
			if slices.Contains(crimeWarningKinds, w.Kind) {
				t.Errorf("the view carries %+v", w)
			}
		}
	})
}
