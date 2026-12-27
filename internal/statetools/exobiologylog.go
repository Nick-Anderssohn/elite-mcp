package statetools

import (
	"context"
	"strconv"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// exobiologyLogName is the tool's name.
const exobiologyLogName = "exobiology_log"

// exobiologyLogDescription is what the model reads to decide when and how to
// call the tool. What the tool lists comes first, then what bodies checks;
// what it reads and from when; the five rule sentences, samplingSentences,
// mappingSentence, saleSentences with what unmatched_sales counts,
// deathSentence and bonusSentence; the filters and the names; a body no line
// named; the page and the bounds; and one example call. The look-back and
// every bound are read from their constants. No text of the tool says
// anything of find_bodies or of Spansh, nor anything section 6 of
// docs/research/exobiology.md says a text must not state.
var exobiologyLogDescription = "Lists the player's exobiology in Elite Dangerous: each body the player sampled, or mapped and found genera on, newest first, " +
	"with its genera, each species sampled there, how far its sampling got, and whether it was sold and for how much; " +
	"and the count and base value of the analysed species not yet sold. " +
	"With bodies it checks a list of body names: each body named, mapped or not, with its genera, its species " +
	"and which genera have no species analysed there, or no record. " +
	"It reads the game's journal files on this PC, every one inside its look-back of " + strconv.Itoa(lookBackDays) + " days, and changes nothing; it calls no outside service. " +
	"counts_from says from when the log counts. " +
	samplingSentences +
	mappingSentence +
	saleSentences +
	"unmatched_sales counts the sale items matched to no unsold analysis, such as data analysed before the journal files read begin, " +
	"or before a death the server took to lose it. " +
	deathSentence +
	bonusSentence +
	"system keeps the bodies of one system, and unsold_only the analysed species not sold and the bodies that hold one. " +
	"bodies takes up to " + strconv.Itoa(commander.MaxNamedBodies) + " names, without system or unsold_only; " +
	"system and the names of bodies are matched ignoring case and extra spaces, " +
	"and no_record lists each name the journal files record no sample or mapping of. " +
	"A body no journal line named shows its body_id and, when a line named it, its system, and no name finds it. " +
	"No journal line gives where a sample was taken. " +
	"body_records is one page of the bodies, limit at a time, at most " + strconv.Itoa(commander.MaxExobiologyRows) + ", " +
	"each with at most " + strconv.Itoa(commander.MaxExobiologyGenera) + " genera in each of its two genus lists and " +
	strconv.Itoa(commander.MaxExobiologySpecies) + " species, and a count of any left out of each list; " +
	"total, page and next_page page through them. " +
	envelopeSentences + "\n" +
	`Example: {"bodies": ["Mars", "Titan"]}`

// samplingSentences is what exobiology_log says of sampling: the three
// samples and the journal's lines for them (may-state 1 of section 6 of
// docs/research/exobiology.md), the progress words, and that logging another
// species drops the unfinished one with no line to mark it (may-state 2),
// with commander's drop by a Log on another body said to be the server's own.
// It is read again when the game updates.
const samplingSentences = "A species takes three samples: the journal writes Log for the first, Sample for the second and third, " +
	"and Analyse once the analysis is done, which can be minutes after the third. " +
	"progress is logged, sampled_once or sampled_twice for one, two or three samples taken, analysed, or dropped: " +
	"logging another species before finishing drops the unfinished one, and no journal line marks it; " +
	"by the server's own rule a Log on another body drops it too. "

// mappingSentence is what exobiology_log says of where genera come from
// (may-state 9). It is read again when the game updates.
const mappingSentence = "Mapping a body with the Detailed Surface Scanner gives its genera; " +
	"the full spectrum scan gives only a count of biological signals, so a body that was not mapped has no genera here. "

// saleSentences is what exobiology_log says of a sale (may-states 5 and 6),
// with commander's matching of a sale item to the oldest unsold analysis of
// its species said to be the server's own guess. It is read again when the
// game updates.
const saleSentences = "Organic data is sold at Vista Genomics. " +
	"A sale line names the species sold and no body or system, and one sale need not cover all unsold data: " +
	"the server matches each item to the oldest unsold analysis of that species, " +
	"so where one species was analysed on several bodies, which one was sold is the server's own guess. "

// deathSentence is what exobiology_log says of a death (may-states 8 and
// 10): commander's rule that a death clears all unsold data is the server's
// assumption, and the species it clears leave the view, the analysed ones
// counted in removed_by_deaths. No text of the tool says that the game removed
// data, or that the player lost it as a fact. It is read again
// when the game updates.
const deathSentence = "The server takes a death to lose all unsold data, analysed or not finished, " +
	"as Frontier's guide says of a lost ship and players report of other deaths: " +
	"that is the server's assumption, and such species leave the log; removed_by_deaths counts the analysed ones. " +
	"Unsold data survives logging out, boarding and changing ships. "

// bonusSentence is what exobiology_log says of the base value and the bonus
// (may-state 7, and the owner's decision that the estimate counts base values
// only): where a base value comes from, what value_unsure is, and that the
// bonus has been 4 times the value, never what earns it. It is read again
// when the game updates.
const bonusSentence = "base_value_cr is a species' value with no bonus, from a table bundled with the server, copied from EDDI; " +
	"value_unsure, given for a value the sources dispute, says why, and a species the table lacks has none. " +
	"A sale line can record a bonus on top of the value, which when not zero has been 4 times the value; " +
	"what earns the bonus is not settled, so unsold counts base values only. "

// The refusals of exobiology_log's arguments. None holds a name typed or a
// journal value.
var (
	bodiesAskedAloneRefused = "bodies is asked alone: it gives every species of each body named, sold or not, whatever its system. " +
		"Call again with bodies and without system and unsold_only, or without bodies."
	blankBodyNameRefused = "A name of bodies is empty or only spaces. " +
		"Give each body by its name, such as Mars, or leave bodies out."
	longBodyNameRefused = "A name of bodies has more than " + strconv.Itoa(maxNameRunes) + " characters, the most a name may have. " +
		"Give each body by its name, such as Mars."
)

// exobiologyLogInput is the tool's arguments.
type exobiologyLogInput struct {
	System     string   `json:"system,omitempty" jsonschema:"Only the bodies of this star system, matched against the system's name ignoring case and extra spaces, such as Sol. Every system when absent."`
	Bodies     []string `json:"bodies,omitempty" jsonschema:"Body names to check: each body named, mapped or not, with its genera and its species, and no_record for each name the journal files record no sample or mapping of. Matched ignoring case and extra spaces, such as Mars. Asked without system and unsold_only."`
	UnsoldOnly bool     `json:"unsold_only,omitempty" jsonschema:"Only the analysed species not yet sold, and the bodies that hold one."`
	Limit      int      `json:"limit,omitempty" jsonschema:"Most bodies on one page."`
	Page       int      `json:"page,omitempty" jsonschema:"Which page of bodies, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// exobiologyLogOutput is the tool's answer. When the log is not known,
// body_records is listed in not_known, body_records is empty and nothing else
// of the tool's own is given.
type exobiologyLogOutput struct {
	CountsFrom       string                  `json:"counts_from,omitempty" jsonschema:"The time the log counts from, in UTC, RFC 3339: the start of the oldest journal file read. Absent when that file's first line gave no time, or the log is not known."`
	CountsFromReason string                  `json:"counts_from_reason,omitempty" jsonschema:"Which file that is: oldest_journal, the oldest journal file on this PC, or look_back_limit, the oldest inside the look-back, older files not being read. Absent when the log is not known."`
	BodyRecords      []exobiologyBodyOutput  `json:"body_records" jsonschema:"One page of the bodies the filters keep, newest first by the later of the body's latest sampling line and the line that gave its genera. Empty when none is kept, or when the log is not known."`
	Total            *int                    `json:"total,omitempty" jsonschema:"How many bodies the filters keep, on every page. Absent when the log is not known."`
	Page             *int                    `json:"page,omitempty" jsonschema:"This page, from 0. Absent when the log is not known."`
	NextPage         *int                    `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more bodies."`
	Unsold           *exobiologyUnsoldOutput `json:"unsold,omitempty" jsonschema:"The analysed species not yet sold on the bodies the filters keep, on every page, not of this page alone: how many, their base values only added up, and how many have no value or a value in doubt. A sale line can record a bonus on top of the value, which when not zero has been 4 times the value. Absent when the log is not known."`
	UnmatchedSales   *unmatchedSalesOutput   `json:"unmatched_sales,omitempty" jsonschema:"The sale items matched to no unsold analysis, of the whole look-back whatever the filters, since a sale line names no body. Absent when there is none."`
	RemovedByDeaths  *removedByDeathsOutput  `json:"removed_by_deaths,omitempty" jsonschema:"What the server took out of the log for a death, by its own assumption that a death loses unsold data: the analysed species not yet sold, on the bodies that system and bodies keep, on every page and whatever unsold_only. One that was sold later after all is counted in unmatched_sales too. Samples of a species not yet analysed are taken out as well and not counted. Absent when no death took out an analysed species on those bodies, and when the log is not known."`
	NoRecord         *[]string               `json:"no_record,omitempty" jsonschema:"Given with bodies alone: each name the journal files record no sample or mapping of, as typed, its outer spaces trimmed. Empty when every name was found."`
	envelope
}

// exobiologyBodyOutput is one body of the log.
type exobiologyBodyOutput struct {
	System                   string                    `json:"system,omitempty" jsonschema:"The body's star system, by the name a journal line gave it. Absent when no line read named it."`
	Body                     string                    `json:"body,omitempty" jsonschema:"The body's name, as a journal line gave it. Absent when no line read named it; body_id is then given."`
	BodyID                   *uint64                   `json:"body_id,omitempty" jsonschema:"The game's id of the body within its star system. Given exactly when body is absent."`
	Mapped                   bool                      `json:"mapped" jsonschema:"True when the journal holds the line the game writes with a body's genera when it is mapped with the Detailed Surface Scanner, one that lists none among them; false otherwise."`
	Genera                   []string                  `json:"genera" jsonschema:"The genera of the body's mapping, each by its English name from a table bundled with the server: the game's own, but EDDI's for three Horizons genera, Anemone, Tuber and Amphora, which the game was never seen writing; for a genus the table lacks, the line's own text, or its symbol when the journal wrote neither. Empty when the body was not mapped, or was mapped with none."`
	GeneraNotAnalysed        *[]string                 `json:"genera_not_analysed,omitempty" jsonschema:"The genera of the mapping that no species analysed on the body has, sold or not, named as in genera. Absent when the body was not mapped."`
	GeneraLeftOut            *int                      `json:"genera_left_out,omitempty" jsonschema:"How many genera of the mapping are not listed in genera, past the most one body lists. Present only then."`
	GeneraNotAnalysedLeftOut *int                      `json:"genera_not_analysed_left_out,omitempty" jsonschema:"How many genera not analysed are not listed in genera_not_analysed, past the most one body lists. Present only then."`
	Species                  []exobiologySpeciesOutput `json:"species" jsonschema:"The species sampled on the body that the filters keep, newest first by their latest line. Empty when none is kept."`
	SpeciesLeftOut           *int                      `json:"species_left_out,omitempty" jsonschema:"How many species are not listed in species, past the most one body lists. Present only then."`
}

// exobiologySpeciesOutput is one species sampled on a body.
type exobiologySpeciesOutput struct {
	Genus       string `json:"genus,omitempty" jsonschema:"The species' genus, named as in genera. Absent when no line of its sampling and no table gives one."`
	Species     string `json:"species" jsonschema:"The species' name as the journal wrote it for the player to read, in the game's language, or its symbol when the journal wrote none."`
	Variant     string `json:"variant,omitempty" jsonschema:"The species' variant, as the journal wrote it for the player to read, or its symbol when the journal wrote none. Absent when no line gave one."`
	Progress    string `json:"progress" jsonschema:"How far its sampling got: logged, the first sample taken; sampled_once, two samples; sampled_twice, three samples, not yet analysed; analysed, the Analyse line came; dropped, left unfinished when another species was begun, or, by the server's own rule, when a Log came on another body."`
	BaseValueCr *int64 `json:"base_value_cr,omitempty" jsonschema:"The species' value in credits with no bonus, from a table bundled with the server, copied from EDDI. Absent when the table lacks the species."`
	ValueUnsure string `json:"value_unsure,omitempty" jsonschema:"Given when the sources dispute the base value: why, in the words of the server's table. Absent otherwise."`
	Sold        *bool  `json:"sold,omitempty" jsonschema:"Of an analysed species, whether a sale was matched to it: the server matches each sale item to the oldest unsold analysis of its species, as a sale line names no body. Absent for a species not analysed."`
	SoldAt      string `json:"sold_at,omitempty" jsonschema:"The time of the sale line matched, in UTC, RFC 3339. Absent unless sold."`
	SaleValueCr *int64 `json:"sale_value_cr,omitempty" jsonschema:"The value the sale line recorded for the item, in credits. Absent unless sold."`
	SaleBonusCr *int64 `json:"sale_bonus_cr,omitempty" jsonschema:"The bonus the sale line recorded on top of the value, in credits, 0 included. Absent unless sold."`
}

// exobiologyUnsoldOutput is the figures of the analysed species not sold.
type exobiologyUnsoldOutput struct {
	Species        int   `json:"species" jsonschema:"How many analysed species are not yet sold."`
	BaseValueCr    int64 `json:"base_value_cr" jsonschema:"Their base values added up, of those with one, in credits, with no bonus."`
	ValuesNotKnown int   `json:"values_not_known" jsonschema:"How many of them have no base value, the table lacking their species."`
	ValuesUnsure   int   `json:"values_unsure" jsonschema:"How many of the values added are ones the sources dispute."`
}

// unmatchedSalesOutput is the figures of the sale items matched to no
// analysis.
type unmatchedSalesOutput struct {
	Items   int   `json:"items" jsonschema:"How many sale items were matched to no unsold analysis."`
	ValueCr int64 `json:"value_cr" jsonschema:"Their values added up, in credits."`
	BonusCr int64 `json:"bonus_cr" jsonschema:"Their bonuses added up, in credits."`
}

// removedByDeathsOutput is the figures of the analysed species not sold that
// the server took out of the log for a death.
type removedByDeathsOutput struct {
	Species        int    `json:"species" jsonschema:"How many analysed species were taken out."`
	BaseValueCr    int64  `json:"base_value_cr" jsonschema:"Their base values added up, of those with one, in credits, with no bonus."`
	ValuesNotKnown *int   `json:"values_not_known,omitempty" jsonschema:"How many of them have no base value, the table lacking their species. Present only above 0."`
	ValuesUnsure   *int   `json:"values_unsure,omitempty" jsonschema:"How many of the values added are ones the sources dispute. Present only above 0."`
	LastDeathAt    string `json:"last_death_at" jsonschema:"The time of the last death that took one of them out, in UTC, RFC 3339."`
}

// bodyRecordsPart is the log when it is not known.
var bodyRecordsPart = part{
	name:     "body_records",
	how:      "The game writes a line for each organic sample, mapping and sale, from a commander's login on.",
	arriving: "The game writes a commander's lines as the login loads; ask again in a moment.",
}

// exobiologyLogDef returns the tool's Def. The most names of bodies and the
// page's limits and default come from commander. The tool reads files on
// this PC only, so it is not open-world.
func exobiologyLogDef() toolkit.Def {
	minLimit, maxLimit, minPage := 1.0, float64(commander.MaxExobiologyRows), 0.0
	maxNames := commander.MaxNamedBodies
	return toolkit.Def{
		Name:        exobiologyLogName,
		Description: exobiologyLogDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"bodies":      {MaxItems: &maxNames},
			"unsold_only": {Default: false},
			"limit":       {Min: &minLimit, Max: &maxLimit, Default: commander.DefaultExobiologyRows},
			"page":        {Min: &minPage, Default: 0},
		},
	}
}

func addExobiologyLog(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, exobiologyLogDef(), func(ctx context.Context, in exobiologyLogInput) (exobiologyLogOutput, error) {
		if err := checkExobiologyArgs(in); err != nil {
			return exobiologyLogOutput{}, err
		}
		q := commander.ExobiologyQuery{System: in.System, Bodies: in.Bodies, UnsoldOnly: in.UnsoldOnly}
		question := func(ctx context.Context) (commander.ExobiologyView, error) { return t.Exobiology(ctx, q) }
		v, err := ask(ctx, e, question, func(v commander.ExobiologyView) commander.Meta { return v.Meta })
		if err != nil {
			return exobiologyLogOutput{}, err
		}
		return exobiologyLogOut(v, in.Limit, in.Page), nil
	})
}

// checkExobiologyArgs refuses, before the tracker is asked, a name of bodies
// that is blank or too long, and bodies given with a system or unsold_only.
// The words of a refusal hold nothing typed.
func checkExobiologyArgs(in exobiologyLogInput) error {
	if err := refuseNames(in.Bodies, blankBodyNameRefused, longBodyNameRefused); err != nil {
		return err
	}
	if len(in.Bodies) > 0 && (strings.TrimSpace(in.System) != "" || in.UnsoldOnly) {
		return toolkit.UserError(bodiesAskedAloneRefused)
	}
	return nil
}

// exobiologyLogOut maps a view to the answer, field by field, with the page
// of bodies the arguments ask for. Only the fields named here reach the
// model. Every figure, sum, count, bound, match and order is commander's:
// this pages and maps, and trims, adds and compares nothing.
func exobiologyLogOut(v commander.ExobiologyView, limit, page int) exobiologyLogOutput {
	out := exobiologyLogOutput{BodyRecords: []exobiologyBodyOutput{}}
	l := v.Exobiology
	if l.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{bodyRecordsPart.missing(l.Known)})
		return out
	}
	if !l.CountsFrom.IsZero() {
		out.CountsFrom = timestamp(l.CountsFrom)
	}
	out.CountsFromReason = string(l.CountsFromReason)
	out.Total, out.Page = ptr(len(l.Bodies)), ptr(page)
	if limit <= 0 {
		limit = commander.DefaultExobiologyRows
	}
	shown, next := pageOf(l.Bodies, limit, page)
	out.NextPage = next
	for _, b := range shown {
		out.BodyRecords = append(out.BodyRecords, exobiologyBodyOut(b))
	}
	t := l.Totals
	out.Unsold = &exobiologyUnsoldOutput{
		Species: t.Unsold, BaseValueCr: t.UnsoldValue, ValuesNotKnown: t.ValuesNotKnown, ValuesUnsure: t.ValuesUnsure,
	}
	if u := l.Unmatched; u.Items > 0 {
		out.UnmatchedSales = &unmatchedSalesOutput{Items: u.Items, ValueCr: u.Value, BonusCr: u.Bonus}
	}
	if d := l.RemovedByDeaths; d.Species > 0 {
		out.RemovedByDeaths = &removedByDeathsOutput{
			Species: d.Species, BaseValueCr: d.Value,
			ValuesNotKnown: aboveZero(d.ValuesNotKnown), ValuesUnsure: aboveZero(d.ValuesUnsure),
			LastDeathAt: timestamp(d.LastDeathAt),
		}
	}
	out.NoRecord = listGiven(l.NamesNotMatched)
	out.envelope = newEnvelope(v.Meta, nil)
	return out
}

// exobiologyBodyOut maps one body: its name or else its id, its two genus
// lists and its species as the view bounds them, and the view's counts of
// what each bound leaves out, given only above zero.
func exobiologyBodyOut(b commander.ExobiologyBody) exobiologyBodyOutput {
	row := exobiologyBodyOutput{
		System: textGiven(b.System), Body: textGiven(b.Name), Mapped: b.Mapped,
		Genera:                   genusNames(b.Genera),
		GeneraLeftOut:            aboveZero(b.GeneraLeftOut),
		GeneraNotAnalysedLeftOut: aboveZero(b.GeneraNotAnalysedLeftOut),
		Species:                  []exobiologySpeciesOutput{},
		SpeciesLeftOut:           aboveZero(b.RunsLeftOut),
	}
	if !b.Name.Given {
		row.BodyID = ptr(uint64(b.BodyID))
	}
	if b.Mapped {
		row.GeneraNotAnalysed = ptr(genusNames(b.GeneraNotAnalysed))
	}
	for _, r := range b.Runs {
		row.Species = append(row.Species, exobiologySpeciesOut(r))
	}
	return row
}

// genusNames returns the name the view gives each genus, in its order.
func genusNames(genera []commander.ExobiologyGenus) []string {
	out := make([]string, 0, len(genera))
	for _, g := range genera {
		out = append(out, g.Name)
	}
	return out
}

// exobiologySpeciesOut maps one run: its genus's name, its species' and
// variant's display text or symbol as the view gives them, its progress, its
// base value and why it is in doubt, and, of an analysed run, whether it was
// sold, with the sale's time, value and bonus.
func exobiologySpeciesOut(r commander.ExobiologyRun) exobiologySpeciesOutput {
	row := exobiologySpeciesOutput{
		Species: r.SpeciesName, Variant: textGiven(r.VariantName), Progress: string(r.Progress),
		BaseValueCr: optPtr(r.Value), ValueUnsure: r.Unsure,
	}
	if r.Genus.Given {
		row.Genus = r.Genus.Value.Name
	}
	if r.Progress == commander.ExobiologyAnalysed {
		row.Sold = ptr(r.Sold)
	}
	if r.Sale.Given {
		s := r.Sale.Value
		row.SoldAt, row.SaleValueCr, row.SaleBonusCr = timestamp(s.At), ptr(s.Value), ptr(s.Bonus)
	}
	return row
}
