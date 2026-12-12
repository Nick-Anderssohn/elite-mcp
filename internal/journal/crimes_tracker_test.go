package journal

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestTrackerFinesAndBountiesOnAFolder runs the fines and bounties question
// through the reader on a folder of two files: the crimes of the old form are
// in the older file, of the game's builds before update 4.5.0.0, and are
// found only by the walk, each with the system that file placed the player
// in and its game version; a line of the new form gives its records, and the
// three counts come with their warnings. Every name and amount is made up or
// a well-known public faction.
func TestTrackerFinesAndBountiesOnAFolder(t *testing.T) {
	day1 := clock(2026, 12, 1, 12, 0)
	day2 := clock(2026, 12, 2, 12, 0)
	minute := func(day time.Time, n int) time.Time { return day.Add(time.Duration(n) * time.Minute) }
	syndicate := journaltest.Jurisdiction{Name: "Made Up Syndicate", Fine: 0, Bounty: 1000, Confirmed: false, Hostile: true}
	power := journaltest.Jurisdiction{Type: "Power", Fine: 0, Bounty: 500, Confirmed: false}
	f := journaltest.New(t)
	f.Journal(journaltest.Name(day1, 1), append(append([]string{header(day1)}, loginBlock(day1, "Sol")...),
		journaltest.CommitCrime{At: minute(day1, 1), Faction: "Mother Gaia", Fine: 500}.Line(),
		journaltest.CommitCrime{At: minute(day1, 2), Faction: "Sol Workers' Party", Bounty: 1000}.Line(),
		journaltest.FSDJump{At: minute(day1, 3), StarSystem: "Alpha Centauri"}.Line(),
		journaltest.CommitCrime{At: minute(day1, 4), Faction: "Sol Workers' Party", Bounty: 4000}.Line(),
		journaltest.CommitCrime{At: minute(day1, 5), Jurisdictions: []journaltest.Jurisdiction{syndicate, power}}.Line(),
		journaltest.PayBounties{At: minute(day1, 6), Faction: "Sol Constitution Party"}.Line(),
		journaltest.Shutdown{At: minute(day1, 60)}.Line())...)
	f.Journal(journaltest.Name(day2, 1), append(append([]string{journaltest.Fileheader{At: day2, GameVersion: "4.5.0.0"}.Line()},
		loginBlock(day2, "Sol")...),
		journaltest.Died{At: minute(day2, 1)}.Line(),
		journaltest.CrimeConfirm{At: minute(day2, 2), Jurisdictions: []journaltest.Jurisdiction{
			{Name: "Made Up Syndicate", ConfirmedBounty: 1000, ConfirmedFine: 0}}}.Line(),
		journaltest.CommitCrime{At: minute(day2, 3), Omit: []string{"Faction", "Fine"}}.Line())...)
	v, err := trackerOn(f, day2.Add(time.Hour)).FinesAndBounties(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := v.FinesAndBounties
	if got.Known != commander.KnownYes || v.Counts.FilesWalked != 2 {
		t.Fatalf("fines and bounties = %+v after %d files, want them known after both", got, v.Counts.FilesWalked)
	}
	str, num, yes := commander.Some[string], commander.Some[int64], commander.Some[bool]
	old := str(journaltest.DefaultGameVersion)
	wantFines := []commander.CrimeRow{{Faction: "Mother Gaia", System: str("Sol"), Estimated: 500, Crimes: 1, LatestAt: minute(day1, 1), GameVersion: old}}
	if !reflect.DeepEqual(got.Fines.Rows, wantFines) {
		t.Errorf("fines = %+v\nwant %+v", got.Fines.Rows, wantFines)
	}
	wantBounties := []commander.CrimeRow{
		{Faction: "Sol Workers' Party", System: str("Alpha Centauri"), Estimated: 4000, Crimes: 1, LatestAt: minute(day1, 4), GameVersion: old},
		{Faction: "Sol Workers' Party", System: str("Sol"), Estimated: 1000, Crimes: 1, LatestAt: minute(day1, 2), GameVersion: old},
	}
	if !reflect.DeepEqual(got.Bounties.Rows, wantBounties) {
		t.Errorf("bounties = %+v\nwant %+v", got.Bounties.Rows, wantBounties)
	}
	faction := str("Faction")
	wantRecords := []commander.CrimeRecord{
		{Line: commander.CrimeConfirmLine, At: minute(day2, 2), System: str("Sol"), GameVersion: str("4.5.0.0"),
			Jurisdiction: commander.Jurisdiction{Type: faction, Name: str("Made Up Syndicate"), ConfirmedBounty: num(1000), ConfirmedFine: num(0)}},
		{Line: commander.PayBountiesLine, At: minute(day1, 6), System: str("Alpha Centauri"), GameVersion: old,
			Jurisdiction: commander.Jurisdiction{Name: str("Sol Constitution Party")}, AllFines: yes(false)},
		{Line: commander.CommitCrimeLine, At: minute(day1, 5), System: str("Alpha Centauri"), GameVersion: old,
			Jurisdiction: commander.Jurisdiction{Type: faction, Name: str("Made Up Syndicate"), Fine: num(0), Bounty: num(1000), Confirmed: yes(false)}},
		{Line: commander.CommitCrimeLine, At: minute(day1, 5), System: str("Alpha Centauri"), GameVersion: old,
			Jurisdiction: commander.Jurisdiction{Type: str("Power"), Name: str(journaltest.DefaultPower), Fine: num(0), Bounty: num(500), Confirmed: yes(false)}},
	}
	if !reflect.DeepEqual(got.Records, wantRecords) {
		t.Errorf("records = %+v\nwant %+v", got.Records, wantRecords)
	}
	if got.SumsGiven || got.Total != 5500 {
		t.Errorf("sums given %v, total %d; want not given, beside the records, and 5500 held", got.SumsGiven, got.Total)
	}
	if got.CountsFromReason != commander.CrimesCountFromOldestJournal || !got.CountsFrom.Equal(day1) {
		t.Errorf("counts from %v, %v; want the oldest file's start %v", got.CountsFrom, got.CountsFromReason, day1)
	}
	for _, want := range []commander.Warning{
		{Kind: commander.WarnCrimeLinesNotRead, Count: 1},
		{Kind: commander.WarnPaymentsMatchingNothing, Count: 1},
		{Kind: commander.WarnDeathsNotFollowed, Count: 1},
	} {
		if !slices.Contains(v.Warnings, want) {
			t.Errorf("warnings = %+v, want %+v among them", v.Warnings, want)
		}
	}
}
