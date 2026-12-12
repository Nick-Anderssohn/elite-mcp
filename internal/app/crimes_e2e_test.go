package app

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// crimesTool is the tool these tests ask.
const crimesTool = "fines_and_bounties"

// The made-up texts of these tests: a pilot a crime line names as its
// victim, and the name of an entry of a Jurisdictions list whose Type is
// neither Faction nor Power. Neither may reach an answer or a log.
const (
	victimMarker         = "MARKER Victim Pilot"
	victimTextMarker     = "MARKER Victim Text"
	otherEntryMarker     = "MARKER Other Entry"
	otherEntryTextMarker = "MARKER Other Entry Text"
)

// sumsNotGivenWords are the words of the why of not_known's part
// estimated_owed_cr, as the tool writes them.
const sumsNotGivenWords = "The journal files read hold crime lines the server cannot add up: " +
	"lines in the form the community's documentation gives for the game's update 4.5.0.0, which are in crime_records, " +
	"or lines of which it could read nothing, which crime_lines_not_read counts. " +
	"So it gives no sum of what the player owes."

// crimeList returns the list of an answer of fines_and_bounties under key,
// each entry an object.
func crimeList(t *testing.T, got map[string]any, key, text string) []map[string]any {
	t.Helper()
	list, ok := got[key].([]any)
	if !ok {
		t.Fatalf("%s is %T, want a list: %s", key, got[key], text)
	}
	out := make([]map[string]any, len(list))
	for i, v := range list {
		out[i], _ = v.(map[string]any)
	}
	return out
}

// fieldsAre requires each of want's fields of obj to equal its value, a nil
// value meaning that obj has no such field.
func fieldsAre(t *testing.T, what string, obj map[string]any, text string, want map[string]any) {
	t.Helper()
	for key, w := range want {
		got, given := obj[key]
		switch {
		case w == nil && given:
			t.Errorf("%s has %s %v, want none: %s", what, key, got, text)
		case w != nil && got != w:
			t.Errorf("%s has %s %v, want %v: %s", what, key, got, w, text)
		}
	}
}

// answerWarnings returns the warnings of an answer.
func answerWarnings(got map[string]any) []string {
	list, _ := got["warnings"].([]any)
	var out []string
	for _, w := range list {
		if s, ok := w.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// TestFinesAndBountiesThroughTheReader checks fines_and_bounties end to
// end, through the real reader on a fixed clock and on both protocol paths:
// a crime in an older file is found by the walk, with the system that file's
// place line gave; the answer does not depend on what was asked before; a
// payment that names a faction clears its rows and no other; a file of the
// new form gives a record for each entry, as its line wrote it, and no row
// and no sum; a crime line of neither form is counted and warned of, and a
// key no table names changes nothing; no name of a pilot reaches the answer
// or the log; and no request reaches Spansh.
func TestFinesAndBountiesThroughTheReader(t *testing.T) {
	older := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	asked := newer.Add(30 * time.Minute)
	const centauri = journaltest.DefaultSystemAddress + 1

	// login returns the lines of a login at base, in system at address.
	login := func(base time.Time, system string, address uint64) []string {
		return []string{
			journaltest.Commander{At: base.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: base.Add(5 * time.Second)}.Line(),
			journaltest.Location{At: base.Add(10 * time.Second), StarSystem: system, SystemAddress: address, Body: system, BodyType: "Star"}.Line(),
			journaltest.Missions{At: base.Add(15 * time.Second)}.Line(),
		}
	}
	// file returns the lines of a journal file of the game version given
	// that starts at base, with a login in system at address, and lines.
	file := func(base time.Time, version, system string, address uint64, lines ...string) []string {
		out := append([]string{journaltest.Fileheader{At: base, GameVersion: version}.Line()}, login(base, system, address)...)
		return append(out, lines...)
	}
	// walkFolder writes a folder whose crime line is in the older file, in
	// Sol, and whose newer file logs in in Alpha Centauri.
	walkFolder := func(t *testing.T) *journaltest.Folder {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(older, 1), file(older, journaltest.DefaultGameVersion, "Sol", journaltest.DefaultSystemAddress,
			journaltest.CommitCrime{At: older.Add(10 * time.Minute), Faction: "Mother Gaia", Bounty: 1500}.Line(),
			journaltest.Shutdown{At: older.Add(20 * time.Minute)}.Line(),
		)...)
		f.Journal(journaltest.Name(newer, 1), file(newer, journaltest.DefaultGameVersion, "Alpha Centauri", centauri)...)
		return f
	}

	t.Run("found_by_the_walk", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, walkFolder(t).Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, crimesTool, map[string]any{}))
			rows := crimeList(t, got, "bounties_on_player", text)
			if len(rows) != 1 {
				t.Fatalf("%d rows of bounties, want the older file's one: %s", len(rows), text)
			}
			fieldsAre(t, "the row", rows[0], text, map[string]any{
				"faction": "Mother Gaia", "system": "Sol", "estimated_cr": 1500.0, "crimes": 1.0,
				"latest_crime_at": older.Add(10 * time.Minute).Format(time.RFC3339), "game_version": journaltest.DefaultGameVersion,
			})
			fieldsAre(t, "the answer", got, text, map[string]any{
				"estimated_fines_cr": 0.0, "estimated_bounties_on_player_cr": 1500.0, "estimated_owed_cr": 1500.0,
				"counts_from": older.Format(time.RFC3339), "counts_from_reason": "oldest_journal",
			})
			if n := len(crimeList(t, got, "fines", text)); n != 0 {
				t.Errorf("%d rows of fines, want none: %s", n, text)
			}
		})
	})

	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			dir := walkFolder(t).Dir()
			// One server is asked for the fines and bounties first; another
			// is asked commander_status, which the newer file answers, and
			// then the fines and bounties.
			first, _ := connectToJournals(t, dir, asked, p)
			text, alone := mcptest.Answer(t, callTool(t, first, crimesTool, map[string]any{}))
			after, _ := connectToJournals(t, dir, asked, p)
			mcptest.Answer(t, callTool(t, after, "commander_status", map[string]any{}))
			afterText, afterStatus := mcptest.Answer(t, callTool(t, after, crimesTool, map[string]any{}))
			if !reflect.DeepEqual(alone, afterStatus) {
				t.Errorf("the answers differ:\n asked first: %s\n asked after commander_status: %s", text, afterText)
			}
			if n := len(crimeList(t, alone, "bounties_on_player", text)); n != 1 {
				t.Errorf("%d rows of bounties, want the older file's one: %s", n, text)
			}
		})
	})

	t.Run("a_payment_clears_its_faction", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1), file(newer, journaltest.DefaultGameVersion, "Sol", journaltest.DefaultSystemAddress,
				journaltest.CommitCrime{At: newer.Add(5 * time.Minute), Faction: "Mother Gaia", Bounty: 1000}.Line(),
				journaltest.CommitCrime{At: newer.Add(6 * time.Minute), Faction: "Mother Gaia", Fine: 300}.Line(),
				journaltest.CommitCrime{At: newer.Add(7 * time.Minute), Faction: "Sol Workers' Party", Bounty: 2000}.Line(),
				journaltest.PayBounties{At: newer.Add(10 * time.Minute), Amount: 1000, AllFines: false, Faction: "Mother Gaia"}.Line(),
			)...)
			cs, _ := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, crimesTool, map[string]any{}))
			// Mother Gaia's bounty is paid; its fine, of the other kind, and
			// Sol Workers' Party's bounty stand.
			bounties := crimeList(t, got, "bounties_on_player", text)
			if len(bounties) != 1 {
				t.Fatalf("%d rows of bounties, want Sol Workers' Party's alone: %s", len(bounties), text)
			}
			fieldsAre(t, "the row of bounties", bounties[0], text, map[string]any{"faction": "Sol Workers' Party", "estimated_cr": 2000.0})
			fines := crimeList(t, got, "fines", text)
			if len(fines) != 1 {
				t.Fatalf("%d rows of fines, want Mother Gaia's: %s", len(fines), text)
			}
			fieldsAre(t, "the row of fines", fines[0], text, map[string]any{"faction": "Mother Gaia", "estimated_cr": 300.0})
			fieldsAre(t, "the answer", got, text, map[string]any{
				"estimated_fines_cr": 300.0, "estimated_bounties_on_player_cr": 2000.0, "estimated_owed_cr": 2300.0,
				"payments_matching_nothing": nil,
			})
			if n := len(crimeList(t, got, "crime_records", text)); n != 0 {
				t.Errorf("%d records, want none: the payment cleared a row: %s", n, text)
			}
		})
	})

	t.Run("the_new_form_is_listed_and_not_summed", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			const newBuild = "4.5.0.0"
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1), file(newer, newBuild, "Sol", journaltest.DefaultSystemAddress,
				journaltest.CommitCrime{At: newer.Add(5 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
					{Type: "Faction", Name: "Made Up Syndicate", Fine: 0, Bounty: 800, Confirmed: false},
					{Type: "Power", Name: journaltest.DefaultPower, Fine: 0, Bounty: 400, Confirmed: false},
				}}.Line(),
				journaltest.CrimeConfirm{At: newer.Add(6 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
					{Type: "Faction", Name: "Made Up Syndicate", ConfirmedBounty: 800, ConfirmedFine: 0},
				}}.Line(),
				journaltest.FSDJump{At: newer.Add(8 * time.Minute), StarSystem: "Alpha Centauri", SystemAddress: centauri, Body: "Alpha Centauri"}.Line(),
				journaltest.CrimeBountyPayoff{At: newer.Add(10 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
					{Type: "Faction", Name: "Made Up Syndicate", CrimeTier: 1, Bounty: 800, Fine: 0},
				}}.Line(),
				journaltest.Surrender{At: newer.Add(12 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
					{Type: "Faction", Name: "Made Up Cartel"},
				}}.Line(),
			)...)
			cs, _ := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, crimesTool, map[string]any{}))
			records := crimeList(t, got, "crime_records", text)
			want := []map[string]any{
				{"line": "Surrender", "system": "Alpha Centauri", "jurisdiction_type": "Faction", "jurisdiction": "Made Up Cartel",
					"fine": nil, "bounty": nil, "confirmed": nil},
				{"line": "CrimeBountyPayoff", "system": "Alpha Centauri", "jurisdiction": "Made Up Syndicate", "bounty": 800.0, "fine": 0.0},
				{"line": "CrimeConfirm", "system": "Sol", "jurisdiction": "Made Up Syndicate", "confirmed_bounty": 800.0, "confirmed_fine": 0.0},
				{"line": "CommitCrime", "system": "Sol", "jurisdiction_type": "Faction", "jurisdiction": "Made Up Syndicate",
					"fine": 0.0, "bounty": 800.0, "confirmed": false},
				{"line": "CommitCrime", "system": "Sol", "jurisdiction_type": "Power", "jurisdiction": journaltest.DefaultPower,
					"fine": 0.0, "bounty": 400.0, "confirmed": false},
			}
			if len(records) != len(want) {
				t.Fatalf("%d records, want one for each of the %d entries: %s", len(records), len(want), text)
			}
			for i, w := range want {
				w["game_version"], w["all_fines"] = newBuild, nil
				fieldsAre(t, "record "+w["line"].(string), records[i], text, w)
			}
			for _, key := range []string{"fines", "bounties_on_player"} {
				if n := len(crimeList(t, got, key, text)); n != 0 {
					t.Errorf("%d rows of %s, want none: no record is added up: %s", n, key, text)
				}
			}
			fieldsAre(t, "the answer", got, text, map[string]any{
				"estimated_fines_cr": nil, "estimated_bounties_on_player_cr": nil, "estimated_owed_cr": nil,
				"crime_lines_not_read": nil,
			})
			if why := notKnownWhy(got, "estimated_owed_cr"); why != sumsNotGivenWords {
				t.Errorf("not_known's why of estimated_owed_cr is %v, want %q: %s", why, sumsNotGivenWords, text)
			}
		})
	})

	t.Run("a_line_of_neither_form_is_counted", func(t *testing.T) {
		// A CommitCrime with neither form, and one with a fine, each with a
		// key no table names, or without it.
		neither := journaltest.CommitCrime{At: newer.Add(5 * time.Minute), Omit: []string{"Faction", "Fine"}}.Line()
		fine := journaltest.CommitCrime{At: newer.Add(6 * time.Minute), Faction: "Mother Gaia", Fine: 600}.Line()
		withKey := func(line string) string {
			return strings.Replace(line, `"event":"CommitCrime", `, `"event":"CommitCrime", "Made_Up_Crime_Key":4321, `, 1)
		}
		answer := func(t *testing.T, p mcptest.Path, lines ...string) (string, map[string]any) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1), file(newer, journaltest.DefaultGameVersion, "Sol", journaltest.DefaultSystemAddress, lines...)...)
			cs, _ := connectToJournals(t, f.Dir(), asked, p)
			return mcptest.Answer(t, callTool(t, cs, crimesTool, map[string]any{}))
		}
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			if !strings.Contains(withKey(neither), "Made_Up_Crime_Key") || !strings.Contains(withKey(fine), "Made_Up_Crime_Key") {
				t.Fatal("the key no table names was not written into the lines, so this test shows nothing")
			}
			text, got := answer(t, p, neither, fine)
			keyText, withTheKey := answer(t, p, withKey(neither), withKey(fine))
			if !reflect.DeepEqual(got, withTheKey) {
				t.Errorf("a key no table names changed the answer:\n without it: %s\n with it: %s", text, keyText)
			}
			fieldsAre(t, "the answer", got, text, map[string]any{
				"crime_lines_not_read": 1.0,
				"estimated_fines_cr":   nil, "estimated_bounties_on_player_cr": nil, "estimated_owed_cr": nil,
			})
			fines := crimeList(t, got, "fines", text)
			if len(fines) != 1 {
				t.Fatalf("%d rows of fines, want the fine's: %s", len(fines), text)
			}
			fieldsAre(t, "the row of fines", fines[0], text, map[string]any{"faction": "Mother Gaia", "estimated_cr": 600.0})
			if n := len(crimeList(t, got, "crime_records", text)); n != 0 {
				t.Errorf("%d records, want none: %s", n, text)
			}
			const sentence = "1 crime line gave nothing this server reads: neither a faction with a fine or a bounty above zero, " +
				"nor an entry of a list of jurisdictions. Nothing of such a line is in this answer."
			warned := false
			for _, w := range answerWarnings(got) {
				warned = warned || strings.Contains(w, sentence)
			}
			if !warned {
				t.Errorf("no warning holds %q: %s", sentence, text)
			}
			if why := notKnownWhy(got, "estimated_owed_cr"); why != sumsNotGivenWords {
				t.Errorf("not_known's why of estimated_owed_cr is %v, want %q: %s", why, sumsNotGivenWords, text)
			}
		})
	})

	t.Run("no_name_of_a_pilot_in_the_answer_or_the_log", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1), file(newer, "4.5.0.0", "Sol", journaltest.DefaultSystemAddress,
				journaltest.CommitCrime{
					At: newer.Add(5 * time.Minute), Faction: "Mother Gaia", Bounty: 700,
					Victim: victimMarker, VictimLocalised: victimTextMarker,
				}.Line(),
				journaltest.CommitCrime{
					At: newer.Add(6 * time.Minute), Victim: victimMarker, VictimLocalised: victimTextMarker,
					Jurisdictions: []journaltest.Jurisdiction{
						{Type: "Pilot", Name: otherEntryMarker, NameLocalised: otherEntryTextMarker, Bounty: 300},
					},
				}.Line(),
			)...)
			cs, logs := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, crimesTool, map[string]any{}))
			for _, marker := range []string{victimMarker, victimTextMarker, otherEntryMarker, otherEntryTextMarker, "MARKER"} {
				if strings.Contains(text, marker) {
					t.Errorf("the answer holds %q: %s", marker, text)
				}
				if strings.Contains(logs.String(), marker) {
					t.Errorf("the log holds %q:\n%s", marker, logs.String())
				}
			}
			// The entry of another Type is a record with its Type and
			// figure, and no name; the old form's line is a row.
			records := crimeList(t, got, "crime_records", text)
			if len(records) != 1 {
				t.Fatalf("%d records, want the entry's one: %s", len(records), text)
			}
			fieldsAre(t, "the record", records[0], text, map[string]any{"jurisdiction_type": "Pilot", "jurisdiction": nil, "bounty": 300.0})
			if n := len(crimeList(t, got, "bounties_on_player", text)); n != 1 {
				t.Errorf("%d rows of bounties, want the old form's one: %s", n, text)
			}
		})
	})

	t.Run("no_request_reaches_spansh", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replay(t, appSet())
			cs, _ := connectWith(t, asked, p, "--spansh-url="+srv.URL(), flagName+"="+walkFolder(t).Dir())
			text, got := mcptest.Answer(t, callTool(t, cs, crimesTool, map[string]any{}))
			if n := len(crimeList(t, got, "bounties_on_player", text)); n != 1 {
				t.Errorf("%d rows of bounties, want the older file's one: %s", n, text)
			}
			if n := srv.Requests(); n != 0 {
				t.Errorf("%d requests reached Spansh, want none", n)
			}
		})
	})
}
