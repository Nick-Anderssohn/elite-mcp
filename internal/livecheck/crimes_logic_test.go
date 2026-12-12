package livecheck

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveCrimesLogic checks the check of the crime and payment lines on
// folders built by hand and on made-up counts. The matching folder holds the
// six lines, in both forms of a crime line, with a payment that clears a row
// of fines, one that clears every bounty, one that matches nothing, and a
// death; a line of the six kinds that the reader drops, and any list or entry
// it does not give, must fail; what the check only reports must be counted
// and not fail; an unknown key must be named when it is a plain name, and no
// value printed. Every faction, Power, name and amount is made up.
func TestLiveCrimesLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	stamp := func(n int) string { return sec(n).Format(time.RFC3339) }

	// quiet leaves out of a line the keys every builder writes and no game
	// line holds, so that a folder holds no unknown key unless a case adds
	// one.
	var quiet []string
	for _, kv := range journaltest.Unread {
		quiet = append(quiet, kv.Key)
	}
	const faction = "Made Up Faction"

	// loginAt returns the first lines of a file of the game version given,
	// "" for journaltest's default, which starts base seconds after at.
	loginAt := func(version string, base int) []string {
		return []string{
			journaltest.Fileheader{At: sec(base), GameVersion: version}.Line(),
			journaltest.Commander{At: sec(base + 1)}.Line(),
			journaltest.LoadGame{At: sec(base + 1)}.Line(),
			journaltest.Location{At: sec(base + 1)}.Line(),
			journaltest.Missions{At: sec(base + 2)}.Line(),
		}
	}
	login := func(version string) []string { return loginAt(version, 0) }
	// lines returns the matching folder's lines, then the extra lines given.
	lines := func(extra ...string) []string {
		out := append(login(""),
			journaltest.CommitCrime{At: sec(10), Fine: 400, Omit: quiet}.Line(),
			journaltest.CommitCrime{At: sec(11), Faction: faction, Bounty: 1000, Omit: quiet}.Line(),
			journaltest.FSDJump{At: sec(20)}.Line(),
			journaltest.CommitCrime{At: sec(30), Jurisdictions: []journaltest.Jurisdiction{
				{Name: faction, Fine: 0, Bounty: 500, Confirmed: false, Hostile: false},
				{Type: "Power", Fine: 0, Bounty: 200, Confirmed: false},
			}, Omit: quiet}.Line(),
			journaltest.CrimeConfirm{At: sec(31), Omit: quiet}.Line(),
			journaltest.CrimeBountyPayoff{At: sec(40), Omit: quiet}.Line(),
			journaltest.Surrender{At: sec(41), Omit: quiet}.Line(),
			journaltest.PayFines{At: sec(50), Faction: journaltest.DefaultCrimeFaction, Omit: quiet}.Line(),
			journaltest.PayBounties{At: sec(51), AllFines: true, Omit: quiet}.Line(),
			journaltest.PayFines{At: sec(52), AllFines: false, Omit: quiet}.Line(),
			journaltest.Died{At: sec(60)}.Line(),
		)
		return append(out, extra...)
	}
	matching := crimesCount{
		CrimeLines: 3, Payments: 3, NewEvents: 3,
		RawCrimeLines: 3, RawPayments: 3, RawNewEvents: 3,
		Lists: 4, RawLists: 4, Jurisdictions: 5, RawJurisdictions: 5,
		// 2 and 2 of the old form; 5 and 5 of the two entries of the new;
		// 4, 4 and 2 of the three new lines; 2, 1 and 1 of the payments.
		Values: 28, RawValues: 28,
		Added: 2, Recorded: 4, Cleared: 2, MatchedNothing: 1,
		Records: 6, DeathsNotFollowed: 1,
	}
	with := func(change func(*crimesCount)) crimesCount {
		c := matching
		change(&c)
		return c
	}

	check := func(t *testing.T, folderLines ...[]string) crimesReading {
		t.Helper()
		f := journaltest.New(t)
		for i, l := range folderLines {
			f.Journal(journaltest.Name(at.Add(time.Duration(i)*time.Hour), 1), l...)
		}
		r, err := checkCrimesFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	cases := []struct {
		name  string
		files [][]string
		want  crimesCount
		named []string
		fails bool
	}{
		{name: "matching", files: [][]string{lines()}, want: matching},
		{name: "no_lines_passes", files: [][]string{login("")}, want: crimesCount{}},
		{
			name: "only_lines_of_older_builds_pass",
			files: [][]string{append(login("4.4.2.1"),
				journaltest.CommitCrime{At: sec(10), Omit: quiet}.Line(),
				journaltest.PayFines{At: sec(20), AllFines: true, Omit: quiet}.Line(),
			)},
			want: crimesCount{
				CrimeLines: 1, Payments: 1, RawCrimeLines: 1, RawPayments: 1,
				Values: 3, RawValues: 3, Added: 1, Cleared: 1,
			},
		},
		{
			// A line with no time is dropped by the reader; the raw count
			// holds it.
			name:  "a_crime_line_not_decoded_fails",
			files: [][]string{lines(journaltest.CommitCrime{At: sec(70), Omit: append([]string{"timestamp"}, quiet...)}.Line())},
			want:  with(func(c *crimesCount) { c.RawCrimeLines++; c.RawValues += 2 }),
			fails: true,
		},
		{
			name:  "a_payment_not_decoded_fails",
			files: [][]string{lines(journaltest.PayBounties{At: sec(70), AllFines: true, Omit: append([]string{"timestamp"}, quiet...)}.Line())},
			want:  with(func(c *crimesCount) { c.RawPayments++; c.RawValues++ }),
			fails: true,
		},
		{
			name:  "a_new_event_not_decoded_fails",
			files: [][]string{lines(journaltest.Surrender{At: sec(70), Omit: append([]string{"timestamp"}, quiet...)}.Line())},
			want: with(func(c *crimesCount) {
				c.RawNewEvents++
				c.RawLists++
				c.RawJurisdictions++
				c.RawValues += 2
			}),
			fails: true,
		},
		{
			name: "a_list_of_another_shape_is_counted",
			files: [][]string{lines(
				`{ "timestamp":"`+stamp(70)+`", "event":"CommitCrime", "Jurisdictions":{ "Type":"Faction", "Fine":5 } }`,
				`{ "timestamp":"`+stamp(71)+`", "event":"CrimeConfirm", "Jurisdictions":null }`,
			)},
			want: with(func(c *crimesCount) {
				c.CrimeLines++
				c.RawCrimeLines++
				c.NewEvents++
				c.RawNewEvents++
				c.ListsOfAnotherShape += 2
				c.NotRead += 2
			}),
		},
		{
			// The name of an entry of another type is not read: values falls
			// below raw_values by one.
			name: "an_entry_of_another_type_is_counted",
			files: [][]string{lines(journaltest.CommitCrime{At: sec(70), Jurisdictions: []journaltest.Jurisdiction{
				{Type: "Pilot", Name: "Made Up Pilot", Fine: 0, Bounty: 100},
			}, Omit: quiet}.Line())},
			want: with(func(c *crimesCount) {
				c.CrimeLines++
				c.RawCrimeLines++
				c.Lists++
				c.RawLists++
				c.Jurisdictions++
				c.RawJurisdictions++
				c.OtherTypes++
				c.Values += 3
				c.RawValues += 4
				c.Recorded++
				c.Records++
			}),
		},
		{
			name: "an_entry_that_is_no_object_is_counted",
			files: [][]string{lines(
				`{ "timestamp":"` + stamp(70) + `", "event":"CrimeConfirm", "Jurisdictions":[ 5 ] }`,
			)},
			want: with(func(c *crimesCount) {
				c.NewEvents++
				c.RawNewEvents++
				c.Lists++
				c.RawLists++
				c.Jurisdictions++
				c.RawJurisdictions++
				c.ListsOfAnotherShape++
				c.Recorded++
				c.Records++
			}),
		},
		{
			// A Fine written as text: the key is held and its value not
			// taken, so the line adds to no row and is not read.
			name:  "a_value_not_taken_is_shown",
			files: [][]string{lines(journaltest.CommitCrime{At: sec(70), Fine: "400", Omit: quiet}.Line())},
			want: with(func(c *crimesCount) {
				c.CrimeLines++
				c.RawCrimeLines++
				c.Values++
				c.RawValues += 2
				c.NotRead++
			}),
		},
		{
			name: "a_figure_in_no_row_is_counted",
			files: [][]string{lines(
				journaltest.CommitCrime{At: sec(70), Fine: 400, Omit: append([]string{"Faction"}, quiet...)}.Line(),
				// A line of both forms with no faction gives its record, and
				// its own bounty is still in no row.
				journaltest.CommitCrime{At: sec(71), Bounty: 300, Jurisdictions: []journaltest.Jurisdiction{{}}, Omit: quiet}.Line(),
			)},
			want: with(func(c *crimesCount) {
				c.CrimeLines += 2
				c.RawCrimeLines += 2
				c.Lists++
				c.RawLists++
				c.Jurisdictions++
				c.RawJurisdictions++
				c.Values += 1 + 1 + 2
				c.RawValues += 1 + 1 + 2
				c.NotRead++
				c.Recorded++
				c.Records++
				c.FiguresInNoRow += 2
			}),
		},
		{
			name: "lines_of_the_checked_build_are_counted",
			files: [][]string{
				append(login("4.4.2.1"), journaltest.Surrender{At: sec(10), Jurisdictions: []journaltest.Jurisdiction{}, Omit: quiet}.Line()),
				append(loginAt("4.5.0.0", 3600),
					journaltest.Surrender{At: sec(3610), Jurisdictions: []journaltest.Jurisdiction{}, Omit: quiet}.Line(),
					journaltest.CrimeConfirm{At: sec(3611), Omit: quiet}.Line(),
					journaltest.PayFines{At: sec(3612), AllFines: true, Omit: quiet}.Line(),
				),
			},
			want: crimesCount{
				NewEvents: 3, RawNewEvents: 3, Payments: 1, RawPayments: 1,
				Lists: 3, RawLists: 3, Jurisdictions: 1, RawJurisdictions: 1,
				Values: 5, RawValues: 5,
				Recorded: 1, NotRead: 2, MatchedNothing: 1, Records: 2,
				OfCheckedBuild: 3, NotReadOfCheckedBuild: 1,
			},
		},
		{
			// The keys every builder writes, a key of a line and one of an
			// entry, each counted once however many lines hold it.
			name: "an_unknown_key_is_named",
			files: [][]string{lines(
				journaltest.PayBounties{At: sec(70), AllFines: true}.Line(),
				journaltest.PayBounties{At: sec(71), AllFines: true}.Line(),
				`{ "timestamp":"`+stamp(72)+`", "event":"Surrender", "Another_Key":"made up", "Jurisdictions":[ { "Type":"Faction", "Name":"Made Up Faction", "Made_Up_Key":1 } ] }`,
			)},
			want: with(func(c *crimesCount) {
				c.Payments += 2
				c.RawPayments += 2
				c.NewEvents++
				c.RawNewEvents++
				c.Lists++
				c.RawLists++
				c.Jurisdictions++
				c.RawJurisdictions++
				c.Values += 2 + 2
				c.RawValues += 2 + 2
				c.MatchedNothing += 2
				c.Recorded++
				c.Records += 3
				c.UnknownKeys = 4
			}),
			named: []string{"PayBounties.Unread_Nested", "PayBounties.Unread_Text", "Surrender.Another_Key", "Surrender.Jurisdictions[].Made_Up_Key"},
		},
		{
			name: "a_key_that_is_not_a_plain_name_is_not_named",
			files: [][]string{lines(fmt.Sprintf(
				`{ "timestamp":"%s", "event":"Surrender", "Bad Key":1, "Klüssel":1, %q:1, %q:1, "Jurisdictions":[ { "Type":"Faction", "Bad-Key":1 } ] }`,
				stamp(70), strings.Repeat("K", maxNamedKeyLen+1), strings.Repeat("K", maxNamedKeyLen),
			))},
			want: with(func(c *crimesCount) {
				c.NewEvents++
				c.RawNewEvents++
				c.Lists++
				c.RawLists++
				c.Jurisdictions++
				c.RawJurisdictions++
				c.Values++
				c.RawValues++
				c.Recorded++
				c.Records++
				c.UnknownKeys = 5
			}),
			named: []string{"Surrender." + strings.Repeat("K", maxNamedKeyLen)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := check(t, tc.files...)
			if r.Count != tc.want {
				t.Errorf("checkCrimesFolder =\n %+v, want\n %+v", r.Count, tc.want)
			}
			if !slices.Equal(r.Named, tc.named) {
				t.Errorf("named keys = %q, want %q", r.Named, tc.named)
			}
			if fails := len(r.Count.failures()) > 0; fails != tc.fails {
				t.Errorf("failures = %q, want a failure: %t", r.Count.failures(), tc.fails)
			}
			printed := r.lines()
			want := []string{tc.want.String()}
			if tc.want.UnknownKeys > 0 {
				want = append(want, strings.TrimSpace("live crimes: unknown keys: "+strings.Join(tc.named, " ")))
			}
			if !slices.Equal(printed, want) {
				t.Errorf("printed %q, want %q", printed, want)
			}
		})
	}

	// A list or an entry the reader does not give fails, as a decoder that
	// reads no list gives; the other three figures are shown above on
	// folders.
	t.Run("a_list_not_read_fails", func(t *testing.T) {
		c := with(func(c *crimesCount) { c.Lists--; c.Jurisdictions -= 2 })
		if len(c.failures()) != 2 {
			t.Errorf("failures of %+v = %q, want one for the lists and one for the entries", c, c.failures())
		}
	})
	t.Run("an_entry_not_read_fails", func(t *testing.T) {
		c := with(func(c *crimesCount) { c.Jurisdictions-- })
		if len(c.failures()) != 1 {
			t.Errorf("failures of %+v = %q, want one for the entries", c, c.failures())
		}
	})

	t.Run("prints_no_value", func(t *testing.T) {
		markers := []string{"Marker Faction", "Marker Victim", "Marker Pilot", "Marker Power", "marker_crime", "987654", "made up"}
		r := check(t, append(login(""),
			journaltest.CommitCrime{At: sec(10), Faction: "Marker Faction", CrimeType: "marker_crime", Victim: "Marker Victim",
				VictimLocalised: "Marker Victim", Bounty: 987654}.Line(),
			journaltest.CommitCrime{At: sec(11), Jurisdictions: []journaltest.Jurisdiction{
				{Type: "Pilot", Name: "Marker Pilot", Bounty: 987654},
				{Type: "Power", Name: "Marker Power", NameLocalised: "Marker Power", Fine: 987654},
			}}.Line(),
			journaltest.PayFines{At: sec(12), Faction: "Marker Faction", FactionLocalised: "Marker Faction", Amount: 987654}.Line(),
			// Dropped by the reader, so that the check fails and prints why.
			journaltest.CommitCrime{At: sec(13), Faction: "Marker Faction", Fine: 987654, Omit: []string{"timestamp"}}.Line(),
			`{ "timestamp":"`+stamp(14)+`", "event":"CrimeConfirm", "Marker_Key":"Marker Faction", "Jurisdictions":[ { "Type":"Faction", "Name":"Marker Faction", "ConfirmedBounty":987654 } ] }`,
		))
		printed := append(r.lines(), r.Count.failures()...)
		if len(r.Count.failures()) == 0 || r.Count.UnknownKeys == 0 {
			t.Fatalf("the folder should fail and hold an unknown key: %q", printed)
		}
		for _, line := range printed {
			for _, m := range markers {
				if strings.Contains(line, m) {
					t.Errorf("a printed line holds the value %q: %q", m, line)
				}
			}
		}
	})

	t.Run("the_builders_write_only_listed_keys", func(t *testing.T) {
		seen := map[string]bool{}
		for key, build := range journaltest.Every() {
			event := journaltest.EventOf(key)
			keys, ok := crimeLineKeys[event]
			if !ok {
				continue
			}
			seen[event] = true
			var fields map[string]json.RawMessage
			if err := json.Unmarshal([]byte(build(quiet...)), &fields); err != nil {
				t.Fatalf("%s: %v", key, err)
			}
			unknown := map[string]struct{}{}
			addUnknownKeys(event, fields, keys.own, unknown)
			var entries []map[string]json.RawMessage
			if list, ok := fields[keyJurisdictions]; ok {
				if err := json.Unmarshal(list, &entries); err != nil {
					t.Fatalf("%s: the Jurisdictions is no list of objects: %v", key, err)
				}
			}
			for _, e := range entries {
				addUnknownKeys(event+"."+keyJurisdictions+"[]", e, keys.entry, unknown)
			}
			if len(unknown) > 0 {
				t.Errorf("%s writes keys the check's list lacks: %v", key, unknown)
			}
		}
		for event := range crimeLineKeys {
			if !seen[event] {
				t.Errorf("no builder of Every writes a %s line", event)
			}
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := crimesCount{
			CrimeLines: 1, Payments: 2, NewEvents: 3, RawCrimeLines: 4, RawPayments: 5, RawNewEvents: 6,
			Lists: 7, RawLists: 8, Jurisdictions: 9, RawJurisdictions: 10, ListsOfAnotherShape: 11, OtherTypes: 12,
			Values: 13, RawValues: 14, Added: 15, Recorded: 16, NotRead: 17, FiguresInNoRow: 18, Cleared: 19,
			MatchedNothing: 20, StandingRows: 21, Records: 22, DeathsNotFollowed: 23, OfCheckedBuild: 24,
			NotReadOfCheckedBuild: 25, UnknownKeys: 26,
		}
		want := "live crimes: crime_lines=1 payments=2 new_events=3 raw_crime_lines=4 raw_payments=5 raw_new_events=6 lists=7 raw_lists=8 jurisdictions=9 raw_jurisdictions=10 lists_of_another_shape=11 other_types=12 values=13 raw_values=14 added=15 recorded=16 not_read=17 figures_in_no_row=18 cleared=19 matched_nothing=20 standing_rows=21 records=22 deaths_not_followed=23 of_checked_build=24 not_read_of_checked_build=25 unknown_keys=26"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
		r := crimesReading{Count: crimesCount{UnknownKeys: 3}, Named: []string{"CommitCrime.A", "Surrender.B"}}
		if got := r.lines(); len(got) != 2 || got[1] != "live crimes: unknown keys: CommitCrime.A Surrender.B" {
			t.Errorf("lines = %q, want the count line and the names", got)
		}
	})
}
