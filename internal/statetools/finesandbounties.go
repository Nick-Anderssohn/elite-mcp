package statetools

import (
	"context"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// finesAndBountiesName is the tool's name.
const finesAndBountiesName = "fines_and_bounties"

// finesAndBountiesDescription is what the model reads to decide when and how
// to call the tool. What the tool does comes first, and that it is not the
// vouchers. It then says what the estimate is and the rules it follows, that
// the true figure can be higher, what crimeLinesSentences says of the rules
// and of the records, when the sums are left out, what
// unconfirmedBountySentence, deathNotFollowedSentence and notorietySentence
// say, which system a row or a record has, what is not shown, what it reads,
// where it counts from and the limits, and ends with one example call. The
// look-back and the limits are commander's.
var finesAndBountiesDescription = "Reports the fines and bounties on the player in Elite Dangerous, as the game's journal recorded them: " +
	"those issued against the player for crimes, not the vouchers the player earned, which are in unclaimed_vouchers. " +
	"fines and bounties_on_player are an estimate, by faction and system, from the lines in the form of the game's builds before update 4.5.0.0, " +
	"which the journal's documentation describes (CommitCrime with a Faction and a Fine or Bounty, PayFines, PayBounties): " +
	"what the crime lines since counts_from recorded, less what the payment lines cleared. " +
	"A PayFines line clears the fines of the faction it names, in every system, or every fine when it says it paid all; " +
	"a PayBounties line does the same for bounties. " +
	"Nothing else ends a row: no expiry is followed, and the ship a payment line names is not read. " +
	"The game has been seen to fine the player without writing a crime line, so the true figure can be higher. " +
	crimeLinesSentences +
	"The three sums are left out, and not_known lists estimated_owed_cr with why, once a crime line read gave a record or could not be read. " +
	unconfirmedBountySentence +
	"No crime line names a system: system, of a row or a record, is the one the journal last placed the player in before the line. " +
	deathNotFollowedSentence +
	"deaths_not_followed counts the deaths after the earliest crime line of the rows and records, after any of which what is shown may be paid already. " +
	notorietySentence +
	"Nor are crime tiers, where the player is wanted, or where a debt can be cleared. " +
	"It reads the game's journal files on this PC, every one inside its look-back of " + strconv.Itoa(lookBackDays) + " days, and changes nothing; it calls no outside service. " +
	"counts_from is the start of the oldest of them; counts_from_reason is oldest_journal when that is the oldest on this PC, and look_back_limit otherwise. " +
	"At most " + strconv.Itoa(commander.MaxCrimeRows) + " rows of each kind, the largest first, and " + strconv.Itoa(commander.MaxCrimeRecords) + " records are listed; " +
	"rows_left_out and records_left_out count the rest. " +
	envelopeSentences + "\n" +
	`Example: {}`

// crimeLinesSentences is what fines_and_bounties says of the rules of the
// estimate and of the records: that the rules are of the builds before update
// 4.5.0.0, what a record is, that the form of a record's line is the
// community's reading of the journal of that update and not Frontier's,
// written with no real line at hand, and that no source says what its figures
// mean, so none is added up. It is read again against Frontier's notes, a
// newer commit of the community's journal schemas and a journal of the build
// with a crime line, when the game updates.
const crimeLinesSentences = "These rules are of the builds before update 4.5.0.0: " +
	"the server does not know how far they hold since it, nor whether a fine or a bounty from before it still stands. " +
	"crime_records lists, newest first, one record for each entry of the Jurisdictions list of a CommitCrime, CrimeConfirm, CrimeBountyPayoff or Surrender line, " +
	"and one for each payment line that cleared no row. " +
	"Such a list is the form that the community's documentation of the journal gives for update 4.5.0.0 (the ed-journal-schemas project, as of 2026-12-11), " +
	"not Frontier's, and the reading of it was written with no real line of that form at hand. " +
	"A record's fine, bounty, confirmed, confirmed_fine and confirmed_bounty are the line's own keys, as the game wrote them. " +
	"No source the server was built from says whether such a fine or bounty is what one crime added or a total, what confirmed marks, " +
	"or what the figures of a CrimeBountyPayoff line are. " +
	"So no record is added up or clears a row, and the server cannot work out from the records what still stands. "

// unconfirmedBountySentence is what fines_and_bounties says, from Frontier's
// notes on update 4.5.0.0, of a crime that starts as an unconfirmed bounty.
// It explains no key of a journal line.
const unconfirmedBountySentence = "By Frontier's notes on update 4.5.0.0, a crime in a ship can start as an unconfirmed bounty, " +
	"which the player can clear by leaving the scene undetected and unscanned by the local authority; " +
	"an authority vessel's scan confirms it, and some crimes are confirmed at once. "

// deathNotFollowedSentence is what fines_and_bounties says of a death: that
// it is not followed, what Frontier's notes on update 4.5.0.0 say of a
// commander destroyed by system security or bounty hunters, and that the
// server never reads who destroyed a ship. It says that a death clears
// nothing it does not know of.
const deathNotFollowedSentence = "A death is not followed: by the same notes, a commander destroyed by system security or bounty hunters " +
	"must pay off their crime debt at a prison ship, but the server never reads who destroyed a ship, a key that can name a pilot. "

// notorietySentence is what fines_and_bounties says of notoriety: it is not
// shown, since by Frontier's notes it belongs to a ship since update 4.5.0.0
// and the server knows no journal line of that update that gives it.
const notorietySentence = "Notoriety is not shown: by the same notes it belongs to a ship since update 4.5.0.0, " +
	"and the server knows no journal line of that update that gives it. "

// sumsNotGivenWhy is why the sums of fines_and_bounties are not given, the
// why of the part estimated_owed_cr of not_known. Nothing makes the game
// write them, so the part has no how_to_get_it.
const sumsNotGivenWhy = "The journal files read hold crime lines the server cannot add up: " +
	"lines in the form the community's documentation gives for the game's update 4.5.0.0, which are in crime_records, " +
	"or lines of which it could read nothing, which crime_lines_not_read counts. " +
	"So it gives no sum of what the player owes."

// sumsPart is the part of not_known that stands for the three sums when they
// are not given.
const sumsPart = "estimated_owed_cr"

// finesAndBountiesInput is the tool's arguments: none.
type finesAndBountiesInput struct{}

// finesAndBountiesOutput is the tool's answer. A part that is not known is
// left out and listed in not_known.
type finesAndBountiesOutput struct {
	CountsFrom                  string              `json:"counts_from,omitempty" jsonschema:"The time the estimate and the records count from, in UTC, RFC 3339: the start of the oldest journal file read. Absent when that file's first line gave no time."`
	CountsFromReason            string              `json:"counts_from_reason,omitempty" jsonschema:"Which file that is: oldest_journal, the oldest journal file on this PC, or look_back_limit, the oldest inside the look-back, older files not being read."`
	Fines                       []crimeRowOutput    `json:"fines" jsonschema:"One row for each faction and system with fines in the estimate, the largest first. Empty when there are none, or when the fines and bounties are not known. The journal's documentation gives the fine of a failed or abandoned mission on the mission's own line, which the estimate does not read."`
	BountiesOnPlayer            []crimeRowOutput    `json:"bounties_on_player" jsonschema:"One row for each faction and system with bounties on the player in the estimate, the largest first. Empty when there are none, or when the fines and bounties are not known."`
	EstimatedFinesCr            *int64              `json:"estimated_fines_cr,omitempty" jsonschema:"The fines of every row added up, those left out included, in credits. Absent once a crime line read gave a record or could not be read; not_known then says why."`
	EstimatedBountiesOnPlayerCr *int64              `json:"estimated_bounties_on_player_cr,omitempty" jsonschema:"The bounties on the player of every row added up, those left out included, in credits. Absent with estimated_fines_cr."`
	EstimatedOwedCr             *int64              `json:"estimated_owed_cr,omitempty" jsonschema:"estimated_fines_cr plus estimated_bounties_on_player_cr, in credits. Absent with them."`
	RowsLeftOut                 *int                `json:"rows_left_out,omitempty" jsonschema:"How many rows are not listed, of both kinds, past the most one answer lists. Present only then."`
	LeftOutCr                   *int64              `json:"left_out_cr,omitempty" jsonschema:"The estimates of the rows left out, added up, in credits. Present with rows_left_out."`
	CrimeRecords                []crimeRecordOutput `json:"crime_records" jsonschema:"One record for each entry of the Jurisdictions list of a CommitCrime, CrimeConfirm, CrimeBountyPayoff or Surrender line, the form the community's documentation of the journal gives for update 4.5.0.0, and one for each PayFines or PayBounties line that cleared no row; the newest line first, and a line's entries in its order. A record says what its line wrote, never what still stands. Empty when there are none, or when the fines and bounties are not known."`
	RecordsLeftOut              *int                `json:"records_left_out,omitempty" jsonschema:"How many records are not listed, past the most one answer lists: the oldest. Present only then."`
	CrimeLinesNotRead           *int                `json:"crime_lines_not_read,omitempty" jsonschema:"How many CommitCrime, CrimeConfirm, CrimeBountyPayoff and Surrender lines since counts_from gave nothing the server reads: neither a faction with a fine or a bounty above zero, nor an entry of a Jurisdictions list. Nothing of such a line is in the answer. Present only when above zero."`
	PaymentsMatchingNothing     *int                `json:"payments_matching_nothing,omitempty" jsonschema:"How many payment lines since counts_from cleared no row: the estimate did not hold what such a line paid, holds it under another name, or the line named no faction and did not say it paid all. Each gives a record. Present only when above zero."`
	DeathsNotFollowed           *int                `json:"deaths_not_followed,omitempty" jsonschema:"How many deaths came after the earliest crime line of the rows and records. The server does not follow what a death clears, so what is shown may be paid already. Present only when above zero."`
	envelope
}

// crimeRowOutput is one row of the estimate: what the crime lines of one
// faction in one system gave of one kind.
type crimeRowOutput struct {
	Faction       string `json:"faction" jsonschema:"The faction that issued the fine or the bounty, as the game names it."`
	System        string `json:"system,omitempty" jsonschema:"The system the journal last placed the player in before the row's crime lines; a crime line names none. Absent when no line had placed the player."`
	EstimatedCr   int64  `json:"estimated_cr" jsonschema:"What the row's crime lines gave, added up, in credits."`
	Crimes        int    `json:"crimes" jsonschema:"How many crime lines the row adds up."`
	LatestCrimeAt string `json:"latest_crime_at" jsonschema:"The time of the row's latest crime line, in UTC, RFC 3339."`
	GameVersion   string `json:"game_version,omitempty" jsonschema:"The game build of the journal file that holds the row's latest crime line, as the file's first line gives it. Absent when that line was not read."`
}

// crimeRecordOutput is one record: what one entry of a crime line's list
// wrote, or a payment line that cleared no row. Its figures carry the
// journal's own key names, with no _cr: the answer passes each on and says
// nothing of what it is a figure of.
type crimeRecordOutput struct {
	Line             string `json:"line" jsonschema:"The journal line the record is of, by the journal's own name: CommitCrime, CrimeConfirm, CrimeBountyPayoff, Surrender, PayFines or PayBounties. The community's documentation of the journal says that a CrimeBountyPayoff line is written when a bounty is paid off, and that it does not know when a Surrender line is written."`
	WrittenAt        string `json:"written_at" jsonschema:"The time of the record's line, in UTC, RFC 3339."`
	System           string `json:"system,omitempty" jsonschema:"The system the journal last placed the player in before the record's line, which names none. Absent when no line had placed the player."`
	GameVersion      string `json:"game_version,omitempty" jsonschema:"The game build of the journal file that holds the record's line, as the file's first line gives it. Absent when that line was not read."`
	JurisdictionType string `json:"jurisdiction_type,omitempty" jsonschema:"The entry's Type, as the game wrote it; the community's documentation gives Faction and Power as examples. Absent when the entry gave none, and on a payment line's record."`
	Jurisdiction     string `json:"jurisdiction,omitempty" jsonschema:"The entry's name: its Name_Localised when it has one, or else its Name, with the game's symbol form of a faction's name taken off. The server reads it only when jurisdiction_type is Faction or Power, since a name of another kind could be a pilot's. On a payment line's record, the faction the line names. Absent when none was given or read."`
	Fine             *int64 `json:"fine,omitempty" jsonschema:"The entry's Fine, as the game wrote it. No source the server was built from says whether it is what one crime added or a total, or on a CrimeBountyPayoff line whether it was paid or is left. Absent when the entry gave none."`
	Bounty           *int64 `json:"bounty,omitempty" jsonschema:"The entry's Bounty, as the game wrote it. No source the server was built from says whether it is what one crime added or a total, or on a CrimeBountyPayoff line whether it was paid or is left. Absent when the entry gave none."`
	Confirmed        *bool  `json:"confirmed,omitempty" jsonschema:"The entry's Confirmed, as the game wrote it: true or false. No source the server was built from says what it marks. Absent when the entry gave none."`
	ConfirmedFine    *int64 `json:"confirmed_fine,omitempty" jsonschema:"The entry's ConfirmedFine, as the game wrote it. No source the server was built from says whether it is a total. Absent when the entry gave none."`
	ConfirmedBounty  *int64 `json:"confirmed_bounty,omitempty" jsonschema:"The entry's ConfirmedBounty, as the game wrote it. No source the server was built from says whether it is a total. Absent when the entry gave none."`
	AllFines         *bool  `json:"all_fines,omitempty" jsonschema:"The AllFines of a payment line, as the game wrote it; the server takes true to mean that a PayFines line paid every fine, and a PayBounties line every bounty. Absent on a crime line's record, and when the line gave none."`
}

// finesAndBountiesPart is the fines and bounties when they are not known.
var finesAndBountiesPart = part{
	name:     finesAndBountiesName,
	how:      "The game writes a commander's crime and payment lines from their login on.",
	arriving: "The game writes them as the login loads; ask again in a moment.",
}

// finesAndBountiesDef returns the tool's Def. It takes no argument and does
// not page: each list is capped, and the answer says what is left out. The
// tool reads files on this PC only, so it is not open-world.
func finesAndBountiesDef() toolkit.Def {
	return toolkit.Def{
		Name:        finesAndBountiesName,
		Description: finesAndBountiesDescription,
		OpenWorld:   false,
	}
}

func addFinesAndBounties(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, finesAndBountiesDef(), func(ctx context.Context, _ finesAndBountiesInput) (finesAndBountiesOutput, error) {
		v, err := ask(ctx, e, t.FinesAndBounties, func(v commander.FinesAndBountiesView) commander.Meta { return v.Meta })
		if err != nil {
			return finesAndBountiesOutput{}, err
		}
		return finesAndBountiesOut(v), nil
	})
}

// finesAndBountiesOut maps a view to the answer, field by field. Only the
// fields named here reach the model. Every figure, the order and whether the
// sums are given are commander's.
func finesAndBountiesOut(v commander.FinesAndBountiesView) finesAndBountiesOutput {
	out := finesAndBountiesOutput{Fines: []crimeRowOutput{}, BountiesOnPlayer: []crimeRowOutput{}, CrimeRecords: []crimeRecordOutput{}}
	f := v.FinesAndBounties
	if f.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{finesAndBountiesPart.missing(f.Known)})
		return out
	}
	if !f.CountsFrom.IsZero() {
		out.CountsFrom = timestamp(f.CountsFrom)
	}
	out.CountsFromReason = string(f.CountsFromReason)
	out.Fines, out.BountiesOnPlayer = crimeRows(f.Fines), crimeRows(f.Bounties)
	var missing []notKnown
	if f.SumsGiven {
		out.EstimatedFinesCr, out.EstimatedBountiesOnPlayerCr = ptr(f.Fines.Sum), ptr(f.Bounties.Sum)
		out.EstimatedOwedCr = ptr(f.Total)
	} else {
		missing = append(missing, notKnown{Part: sumsPart, Why: sumsNotGivenWhy})
	}
	if n := f.Fines.LeftOut + f.Bounties.LeftOut; n > 0 {
		out.RowsLeftOut = ptr(n)
		out.LeftOutCr = ptr(f.Fines.LeftOutSum + f.Bounties.LeftOutSum)
	}
	for _, r := range f.Records {
		out.CrimeRecords = append(out.CrimeRecords, crimeRecord(r))
	}
	out.RecordsLeftOut = aboveZero(f.RecordsLeftOut)
	out.CrimeLinesNotRead = aboveZero(f.CrimeLinesNotRead)
	out.PaymentsMatchingNothing = aboveZero(f.PaymentsMatchingNothing)
	out.DeathsNotFollowed = aboveZero(f.DeathsNotFollowed)
	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// crimeRows maps one kind's rows, in commander's order.
func crimeRows(rows commander.CrimeRows) []crimeRowOutput {
	out := make([]crimeRowOutput, 0, len(rows.Rows))
	for _, r := range rows.Rows {
		out = append(out, crimeRowOutput{
			Faction:       r.Faction,
			System:        textGiven(r.System),
			EstimatedCr:   r.Estimated,
			Crimes:        r.Crimes,
			LatestCrimeAt: timestamp(r.LatestAt),
			GameVersion:   textGiven(r.GameVersion),
		})
	}
	return out
}

// crimeRecord maps one record, each figure as the line wrote it.
func crimeRecord(r commander.CrimeRecord) crimeRecordOutput {
	j := r.Jurisdiction
	return crimeRecordOutput{
		Line:             string(r.Line),
		WrittenAt:        timestamp(r.At),
		System:           textGiven(r.System),
		GameVersion:      textGiven(r.GameVersion),
		JurisdictionType: textGiven(j.Type),
		Jurisdiction:     textGiven(j.Name),
		Fine:             optPtr(j.Fine),
		Bounty:           optPtr(j.Bounty),
		Confirmed:        optPtr(j.Confirmed),
		ConfirmedFine:    optPtr(j.ConfirmedFine),
		ConfirmedBounty:  optPtr(j.ConfirmedBounty),
		AllFines:         optPtr(r.AllFines),
	}
}

// textGiven returns a text that is given, and "" for one that is not, which the
// answer leaves out.
func textGiven(o commander.Opt[string]) string {
	if !o.Given {
		return ""
	}
	return o.Value
}

// aboveZero returns a pointer to a count above zero, and nil otherwise, so
// that the answer holds the count only when there is something to count.
func aboveZero(n int) *int {
	if n <= 0 {
		return nil
	}
	return ptr(n)
}
