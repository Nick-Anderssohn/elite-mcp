package statetools

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The words of fines_and_bounties, as the plan of cycle 33 gives them. Every
// sentence of them was checked against the sources the plan names; a change
// here is a change of what the model reads as fact.

// wantCrimeLinesSentences, wantUnconfirmedBountySentence,
// wantDeathNotFollowedSentence and wantNotorietySentence are the four
// stretches of the description that state the game's rules, or what the
// server's reading of the game rests on.
const (
	wantCrimeLinesSentences = "These rules are of the builds before update 4.5.0.0: the server does not know how far they hold since it, nor whether a fine or a bounty from before it still stands. " +
		"crime_records lists, newest first, one record for each entry of the Jurisdictions list of a CommitCrime, CrimeConfirm, CrimeBountyPayoff or Surrender line, and one for each payment line that cleared no row. " +
		"Such a list is the form that the community's documentation of the journal gives for update 4.5.0.0 (the ed-journal-schemas project, as of 2026-12-11), not Frontier's, and the reading of it was written with no real line of that form at hand. " +
		"A record's fine, bounty, confirmed, confirmed_fine and confirmed_bounty are the line's own keys, as the game wrote them. " +
		"No source the server was built from says whether such a fine or bounty is what one crime added or a total, what confirmed marks, or what the figures of a CrimeBountyPayoff line are. " +
		"So no record is added up or clears a row, and the server cannot work out from the records what still stands. "
	wantUnconfirmedBountySentence = "By Frontier's notes on update 4.5.0.0, a crime in a ship can start as an unconfirmed bounty, which the player can clear by leaving the scene undetected and unscanned by the local authority; " +
		"an authority vessel's scan confirms it, and some crimes are confirmed at once. "
	wantDeathNotFollowedSentence = "A death is not followed: by the same notes, a commander destroyed by system security or bounty hunters must pay off their crime debt at a prison ship, " +
		"but the server never reads who destroyed a ship, a key that can name a pilot. "
	wantNotorietySentence = "Notoriety is not shown: by the same notes it belongs to a ship since update 4.5.0.0, and the server knows no journal line of that update that gives it. "
)

// wantFinesAndBountiesDescription is the description, word for word, with the
// look-back and the limits from their constants.
var wantFinesAndBountiesDescription = "Reports the fines and bounties on the player in Elite Dangerous, as the game's journal recorded them: those issued against the player for crimes, not the vouchers the player earned, which are in unclaimed_vouchers. " +
	"fines and bounties_on_player are an estimate, by faction and system, from the lines in the form of the game's builds before update 4.5.0.0, which the journal's documentation describes (CommitCrime with a Faction and a Fine or Bounty, PayFines, PayBounties): what the crime lines since counts_from recorded, less what the payment lines cleared. " +
	"A PayFines line clears the fines of the faction it names, in every system, or every fine when it says it paid all; a PayBounties line does the same for bounties. " +
	"Nothing else ends a row: no expiry is followed, and the ship a payment line names is not read. " +
	"The game has been seen to fine the player without writing a crime line, so the true figure can be higher. " +
	wantCrimeLinesSentences +
	"The three sums are left out, and not_known lists estimated_owed_cr with why, once a crime line read gave a record or could not be read. " +
	wantUnconfirmedBountySentence +
	"No crime line names a system: system, of a row or a record, is the one the journal last placed the player in before the line. " +
	wantDeathNotFollowedSentence +
	"deaths_not_followed counts the deaths after the earliest crime line of the rows and records, after any of which what is shown may be paid already. " +
	wantNotorietySentence +
	"Nor are crime tiers, where the player is wanted, or where a debt can be cleared. " +
	"It reads the game's journal files on this PC, every one inside its look-back of " + strconv.Itoa(lookBackDays) + " days, and changes nothing; it calls no outside service. " +
	"counts_from is the start of the oldest of them; counts_from_reason is oldest_journal when that is the oldest on this PC, and look_back_limit otherwise. " +
	"At most " + strconv.Itoa(commander.MaxCrimeRows) + " rows of each kind, the largest first, and " + strconv.Itoa(commander.MaxCrimeRecords) + " records are listed; rows_left_out and records_left_out count the rest. " +
	envelopeSentences + "\n" +
	"Example: {}"

// wantFinesAndBountiesTags are the schema texts of the tool's answer, word for
// word, by the Go type that holds each and the property's name.
var wantFinesAndBountiesTags = map[reflect.Type]map[string]string{
	reflect.TypeFor[finesAndBountiesOutput](): {
		"counts_from":                     "The time the estimate and the records count from, in UTC, RFC 3339: the start of the oldest journal file read. Absent when that file's first line gave no time.",
		"counts_from_reason":              "Which file that is: oldest_journal, the oldest journal file on this PC, or look_back_limit, the oldest inside the look-back, older files not being read.",
		"fines":                           "One row for each faction and system with fines in the estimate, the largest first. Empty when there are none, or when the fines and bounties are not known. The journal's documentation gives the fine of a failed or abandoned mission on the mission's own line, which the estimate does not read.",
		"bounties_on_player":              "One row for each faction and system with bounties on the player in the estimate, the largest first. Empty when there are none, or when the fines and bounties are not known.",
		"estimated_fines_cr":              "The fines of every row added up, those left out included, in credits. Absent once a crime line read gave a record or could not be read; not_known then says why.",
		"estimated_bounties_on_player_cr": "The bounties on the player of every row added up, those left out included, in credits. Absent with estimated_fines_cr.",
		"estimated_owed_cr":               "estimated_fines_cr plus estimated_bounties_on_player_cr, in credits. Absent with them.",
		"rows_left_out":                   "How many rows are not listed, of both kinds, past the most one answer lists. Present only then.",
		"left_out_cr":                     "The estimates of the rows left out, added up, in credits. Present with rows_left_out.",
		"crime_records":                   "One record for each entry of the Jurisdictions list of a CommitCrime, CrimeConfirm, CrimeBountyPayoff or Surrender line, the form the community's documentation of the journal gives for update 4.5.0.0, and one for each PayFines or PayBounties line that cleared no row; the newest line first, and a line's entries in its order. A record says what its line wrote, never what still stands. Empty when there are none, or when the fines and bounties are not known.",
		"records_left_out":                "How many records are not listed, past the most one answer lists: the oldest. Present only then.",
		"crime_lines_not_read":            "How many CommitCrime, CrimeConfirm, CrimeBountyPayoff and Surrender lines since counts_from gave nothing the server reads: neither a faction with a fine or a bounty above zero, nor an entry of a Jurisdictions list. Nothing of such a line is in the answer. Present only when above zero.",
		"payments_matching_nothing":       "How many payment lines since counts_from cleared no row: the estimate did not hold what such a line paid, holds it under another name, or the line named no faction and did not say it paid all. Each gives a record. Present only when above zero.",
		"deaths_not_followed":             "How many deaths came after the earliest crime line of the rows and records. The server does not follow what a death clears, so what is shown may be paid already. Present only when above zero.",
	},
	reflect.TypeFor[crimeRowOutput](): {
		"faction":         "The faction that issued the fine or the bounty, as the game names it.",
		"system":          "The system the journal last placed the player in before the row's crime lines; a crime line names none. Absent when no line had placed the player.",
		"estimated_cr":    "What the row's crime lines gave, added up, in credits.",
		"crimes":          "How many crime lines the row adds up.",
		"latest_crime_at": "The time of the row's latest crime line, in UTC, RFC 3339.",
		"game_version":    "The game build of the journal file that holds the row's latest crime line, as the file's first line gives it. Absent when that line was not read.",
	},
	reflect.TypeFor[crimeRecordOutput](): {
		"line":              "The journal line the record is of, by the journal's own name: CommitCrime, CrimeConfirm, CrimeBountyPayoff, Surrender, PayFines or PayBounties. The community's documentation of the journal says that a CrimeBountyPayoff line is written when a bounty is paid off, and that it does not know when a Surrender line is written.",
		"written_at":        "The time of the record's line, in UTC, RFC 3339.",
		"system":            "The system the journal last placed the player in before the record's line, which names none. Absent when no line had placed the player.",
		"game_version":      "The game build of the journal file that holds the record's line, as the file's first line gives it. Absent when that line was not read.",
		"jurisdiction_type": "The entry's Type, as the game wrote it; the community's documentation gives Faction and Power as examples. Absent when the entry gave none, and on a payment line's record.",
		"jurisdiction":      "The entry's name: its Name_Localised when it has one, or else its Name, with the game's symbol form of a faction's name taken off. The server reads it only when jurisdiction_type is Faction or Power, since a name of another kind could be a pilot's. On a payment line's record, the faction the line names. Absent when none was given or read.",
		"fine":              "The entry's Fine, as the game wrote it. No source the server was built from says whether it is what one crime added or a total, or on a CrimeBountyPayoff line whether it was paid or is left. Absent when the entry gave none.",
		"bounty":            "The entry's Bounty, as the game wrote it. No source the server was built from says whether it is what one crime added or a total, or on a CrimeBountyPayoff line whether it was paid or is left. Absent when the entry gave none.",
		"confirmed":         "The entry's Confirmed, as the game wrote it: true or false. No source the server was built from says what it marks. Absent when the entry gave none.",
		"confirmed_fine":    "The entry's ConfirmedFine, as the game wrote it. No source the server was built from says whether it is a total. Absent when the entry gave none.",
		"confirmed_bounty":  "The entry's ConfirmedBounty, as the game wrote it. No source the server was built from says whether it is a total. Absent when the entry gave none.",
		"all_fines":         "The AllFines of a payment line, as the game wrote it; the server takes true to mean that a PayFines line paid every fine, and a PayBounties line every bounty. Absent on a crime line's record, and when the line gave none.",
	},
}

// wantSumsNotGiven is the why of the part estimated_owed_cr, word for word.
const wantSumsNotGiven = "The journal files read hold crime lines the server cannot add up: lines in the form the community's documentation gives for the game's update 4.5.0.0, which are in crime_records, or lines of which it could read nothing, which crime_lines_not_read counts. So it gives no sum of what the player owes."

// finesAndBountiesTags returns the schema text of every property of t's own
// fields, by the property's name, leaving out the envelope.
func finesAndBountiesTags(t reflect.Type) map[string]string {
	out := map[string]string{}
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Anonymous {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		out[name] = f.Tag.Get("jsonschema")
	}
	return out
}

// finesAndBountiesTexts returns every text of the tool a model reads, but for
// the envelope's: the description, the schema texts, the three warnings and
// the words on the sums that are not given.
func finesAndBountiesTexts() map[string]string {
	texts := map[string]string{"description": finesAndBountiesDescription, "sums not given": sumsNotGivenWhy}
	for typ := range wantFinesAndBountiesTags {
		for name, text := range finesAndBountiesTags(typ) {
			texts[typ.Name()+"."+name] = text
		}
	}
	for _, k := range []commander.WarningKind{commander.WarnCrimeLinesNotRead, commander.WarnPaymentsMatchingNothing, commander.WarnDeathsNotFollowed} {
		texts["warning "+k.String()] = warningText(commander.Warning{Kind: k, Count: 2})
	}
	texts["part how"] = finesAndBountiesPart.how
	return texts
}

// TestFinesAndBountiesTexts holds the words of fines_and_bounties to the
// plan's: the description and its four sentences on the game's rules, what no
// text says, every schema text, the reasons it counts from, the names of the
// lines, and the words on the sums that are not given.
func TestFinesAndBountiesTexts(t *testing.T) {
	t.Run("rule_sentences", func(t *testing.T) {
		for _, c := range []struct{ name, got, want string }{
			{"crimeLinesSentences", crimeLinesSentences, wantCrimeLinesSentences},
			{"unconfirmedBountySentence", unconfirmedBountySentence, wantUnconfirmedBountySentence},
			{"deathNotFollowedSentence", deathNotFollowedSentence, wantDeathNotFollowedSentence},
			{"notorietySentence", notorietySentence, wantNotorietySentence},
		} {
			if c.got != c.want {
				t.Errorf("%s = %q\nwant      %q", c.name, c.got, c.want)
			}
			if n := strings.Count(finesAndBountiesDescription, c.got); n != 1 {
				t.Errorf("the description holds %s %d times, want once", c.name, n)
			}
		}
		if finesAndBountiesDescription != wantFinesAndBountiesDescription {
			t.Errorf("the description = %q\nwant              %q", finesAndBountiesDescription, wantFinesAndBountiesDescription)
		}
		if n := len(finesAndBountiesDescription); n >= 4000 {
			t.Errorf("the description is %d bytes, want under 4000", n)
		}
	})

	t.Run("what_it_never_says", func(t *testing.T) {
		never := []string{
			// It names no search tool, and says nothing of who controls a place.
			"find_", "system_distance", "control",
			// It says no death clears anything.
			"a death clears every", "a death clears the", "death clears all", "death cleared", "cleared by a death", "cleared on death",
			// It gives notoriety no figure and no time.
			"notoriety of", "notoriety level", "notoriety falls", "notoriety decays", "notoriety is now",
			// It says nothing of what a record's figures add up to.
			"add up to", "adds up to", "records add up", "total owed",
			// It says no record is paid, unpaid or still standing.
			"record is paid", "records are paid", "unpaid", "still standing", "still owed", "is outstanding",
			// It calls no jurisdiction hostile.
			"hostile",
			// It explains no key of the new form beyond the plan's words.
			"confirmed means", "confirmed is true when", "crimeconfirm is written", "crimeconfirm line is written",
		}
		for where, text := range finesAndBountiesTexts() {
			lower := strings.ToLower(text)
			for _, w := range never {
				if strings.Contains(lower, w) {
					t.Errorf("the %s says %q: %s", where, w, text)
				}
			}
		}
	})

	t.Run("schema_texts", func(t *testing.T) {
		for typ, want := range wantFinesAndBountiesTags {
			got := finesAndBountiesTags(typ)
			for name, text := range got {
				w, ok := want[name]
				if !ok {
					t.Errorf("%s.%s has a text this test does not hold: %q", typ.Name(), name, text)
					continue
				}
				if text != w {
					t.Errorf("%s.%s = %q\nwant %q", typ.Name(), name, text, w)
				}
			}
			for name := range want {
				if _, ok := got[name]; !ok {
					t.Errorf("%s has no property %s", typ.Name(), name)
				}
			}
		}
	})

	t.Run("reasons", func(t *testing.T) {
		reason := finesAndBountiesTags(reflect.TypeFor[finesAndBountiesOutput]())["counts_from_reason"]
		for _, r := range commander.AllCrimeCountsFromReasons() {
			for what, text := range map[string]string{"description": finesAndBountiesDescription, "text of counts_from_reason": reason} {
				if !strings.Contains(text, string(r)) {
					t.Errorf("the %s does not name the reason %s", what, r)
				}
			}
		}
	})

	t.Run("lines", func(t *testing.T) {
		line := finesAndBountiesTags(reflect.TypeFor[crimeRecordOutput]())["line"]
		names, _, _ := strings.Cut(line, ". ")
		_, list, _ := strings.Cut(names, ": ")
		for _, l := range commander.AllCrimeLines() {
			if !strings.Contains(list, string(l)) {
				t.Errorf("the text of line does not name %s among the lines: %q", l, list)
			}
		}
		if got, want := len(strings.Split(strings.ReplaceAll(list, " or ", ", "), ", ")), len(commander.AllCrimeLines()); got != want {
			t.Errorf("the text of line names %d lines, want the %d of commander.AllCrimeLines: %q", got, want, list)
		}
	})

	t.Run("sums_not_given", func(t *testing.T) {
		if sumsNotGivenWhy != wantSumsNotGiven {
			t.Errorf("sumsNotGivenWhy = %q\nwant %q", sumsNotGivenWhy, wantSumsNotGiven)
		}
		v := commander.FinesAndBountiesView{FinesAndBounties: commander.FinesAndBounties{Known: commander.KnownYes, SumsGiven: false}}
		out := finesAndBountiesOut(v)
		want := []notKnown{{Part: "estimated_owed_cr", Why: wantSumsNotGiven}}
		if !reflect.DeepEqual(out.NotKnown, want) {
			t.Errorf("not_known = %+v\nwant %+v", out.NotKnown, want)
		}
		if out.EstimatedFinesCr != nil || out.EstimatedBountiesOnPlayerCr != nil || out.EstimatedOwedCr != nil {
			t.Errorf("a sum is given while the view gives none: %v, %v, %v", out.EstimatedFinesCr, out.EstimatedBountiesOnPlayerCr, out.EstimatedOwedCr)
		}
		// None of the three warnings is in warningParts: nothing the player
		// does in the game refreshes it.
		for _, k := range []commander.WarningKind{commander.WarnCrimeLinesNotRead, commander.WarnPaymentsMatchingNothing, commander.WarnDeathsNotFollowed} {
			if _, ok := warningParts[k]; ok {
				t.Errorf("warningParts has a row for %v", k)
			}
		}
	})
}
