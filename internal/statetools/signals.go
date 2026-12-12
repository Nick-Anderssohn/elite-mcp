package statetools

import (
	"context"
	"fmt"
	"slices"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// currentSystemSignalsName is the tool's name.
const currentSystemSignalsName = "current_system_signals"

// currentSystemSignalsDescription is what the model reads to decide when and
// how to call the tool. What the tool does comes first. It then says that the
// list is what the game wrote and not what is there now, when the game writes
// signals and what an empty list means, when the list starts anew, what type,
// name and count are, that a carrier's name is not read, what a type the
// server's list lacks does, how a signal source expires, what is not shown,
// and how the rows are paged, and ends with one example call. The bound of
// the list is commander's.
var currentSystemSignalsDescription = "Lists the signals the game has listed in the star system the player is in, in Elite Dangerous: " +
	"each by the game's type and name, with how many of it the game listed at one time and when; " +
	"and for an unidentified signal source its kind, its threat level, when it expires and what spawned it. " +
	"It reads the game's own journal files on this PC and changes nothing; it calls no outside service. " +
	"The list is what the game wrote, not what is there now: signals expire and new ones appear, and a signal that has gone stays in the list. " +
	signalsWrittenSentence +
	"So an empty signals does not mean the system has none. " +
	"The list starts anew at each login and each time the player arrives in another system; listed_since says from when it counts. " +
	"type is the game's own word, such as StationCoriolis, Combat, ResourceExtraction, NavBeacon, USS or FleetCarrier, " +
	"and types keeps the rows of the words it names. " +
	"name is the game's own English text where its line gives one, such as Resource Extraction Site [Low] or Conflict Zone [Low Intensity], " +
	"and otherwise the name as the game wrote it. " +
	"The game's line does not tell two signals of one type and name apart, so they share a row, " +
	"and count is the largest number of them the game listed at one time, not a sum. " +
	"A fleet carrier's or a squadron carrier's name is another player's, so the server does not read it: " +
	"the carriers of each type are one row with a count and no name. " +
	"A signal of a type that is not on the server's list is shown by its type alone, with a warning. " +
	"An unidentified signal source, type USS, has a row for each line the game wrote of one: " +
	"expires_at is the time of its line plus the time left the line gave, and expired is the server's reading of the clock; " +
	"an expired one stays in the list, marked. " +
	"Which Powers fight in a Power conflict zone is not in the signal's line; current_system_politics gives the system's Powers. " +
	"Where in the system a signal is, the signals of other systems and the surface signals of bodies are not shown; " +
	"find_bodies searches bodies by surface signal. " +
	"signals is one page of the rows the filter keeps, limit at a time; signals_total counts every row of the list, " +
	"and total, page and next_page page through the rows kept. " +
	fmt.Sprintf("The list holds at most %d rows; lines_not_held counts the lines of any further row, which are not held. ", commander.MaxSignalsHeld) +
	envelopeSentences + "\n" +
	`Example: {"types": ["Combat", "USS"]}`

// signalsWrittenSentence is what the description says of when the game writes
// signals: as a list just before four lines, though not at each, and line by
// line in between, a discovery scan having been seen to bring a list most
// often. The schema text of signals_as_of says the same, shorter.
const signalsWrittenSentence = "The game writes a system's signals as a list just before the line of an arrival, of a login, " +
	"of a discovery scan and of leaving supercruise, though not at each of them, and line by line in between; " +
	"of the four, a discovery scan was seen to bring a list most often. "

// currentSystemSignalsInput is the tool's arguments.
type currentSystemSignalsInput struct {
	Types []string `json:"types,omitempty" jsonschema:"Only the rows of these types, each the game's word. Every row when absent. A row of a type that is not on the server's list is shown only without this filter."`
	Limit int      `json:"limit,omitempty" jsonschema:"Most rows on one page."`
	Page  int      `json:"page,omitempty" jsonschema:"Which page of signals, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// currentSystemSignalsOutput is the tool's answer. When the signals are not
// known, system and signals are listed in not_known and signals is empty.
type currentSystemSignalsOutput struct {
	System       string         `json:"system,omitempty" jsonschema:"The star system the list is of: the one the player is in."`
	ListedSince  string         `json:"listed_since,omitempty" jsonschema:"The time the list counts from, in UTC, RFC 3339: the player's last login, or the line that placed the player in this system when that came later."`
	SignalsAsOf  string         `json:"signals_as_of,omitempty" jsonschema:"The time of the newest signal line in the list, in UTC, RFC 3339. The game writes signal lines as a list just before the line of an arrival, of a login, of a discovery scan or of leaving supercruise, though not at each, and line by line in between. Absent when it has written none since listed_since."`
	Signals      []signalOutput `json:"signals" jsonschema:"One page of the rows the filter keeps: every row that is not an unidentified signal source first, by type and then by name; then the signal sources not expired, the soonest expiry first; then the expired ones. Empty when the game has written no signal of this system since listed_since, when the filter keeps none, or when they are not known."`
	SignalsTotal *int           `json:"signals_total,omitempty" jsonschema:"How many rows the list holds, whatever the filter. Absent when the signals are not known."`
	Total        *int           `json:"total,omitempty" jsonschema:"How many rows the filter keeps, on every page. Absent when the signals are not known."`
	Page         int            `json:"page" jsonschema:"This page, from 0."`
	NextPage     *int           `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more rows."`
	LinesNotHeld *int           `json:"lines_not_held,omitempty" jsonschema:"How many signal lines were not held because the list was full. Absent when none was left out."`
	envelope
}

// signalOutput is one row of the signals: an unidentified signal source, or
// the signals of one type and name.
type signalOutput struct {
	Type            string `json:"type" jsonschema:"The signal's type, the game's own word, such as Combat, ResourceExtraction or USS."`
	Name            string `json:"name,omitempty" jsonschema:"The signal's name: the game's own English text where its line gives one, and otherwise the name as the game wrote it. Absent for a fleet carrier's or a squadron carrier's row, whose name is another player's and is not read, and for a row of a type that is not on the server's list."`
	Count           int    `json:"count" jsonschema:"How many signals of this type and name the game listed at one time: the largest number of its lines written in one second, not a sum over time. 1 for an unidentified signal source."`
	FirstListed     string `json:"first_listed" jsonschema:"The time of the row's first line in the list, in UTC, RFC 3339."`
	LastListed      string `json:"last_listed" jsonschema:"The time of the row's newest line in the list, in UTC, RFC 3339."`
	USSType         string `json:"uss_type,omitempty" jsonschema:"The kind of an unidentified signal source, the game's own text, such as High grade emissions. Absent when its line gives none."`
	ThreatLevel     *int   `json:"threat_level,omitempty" jsonschema:"The threat level of an unidentified signal source, as the game wrote it. Absent when its line gives none."`
	ExpiresAt       string `json:"expires_at,omitempty" jsonschema:"When an unidentified signal source expires, in UTC, RFC 3339: the time of its line plus the time left the line gave. Absent when the line gave no time left."`
	Expired         *bool  `json:"expired,omitempty" jsonschema:"Whether expires_at has passed by the server's reading of the clock. Given only with expires_at."`
	SpawningState   string `json:"spawning_state,omitempty" jsonschema:"The state of the faction that spawned an unidentified signal source, by the game's text for it, which is a sentence about the state, or None. Absent when its line gives none."`
	SpawningFaction string `json:"spawning_faction,omitempty" jsonschema:"The faction that spawned an unidentified signal source, by the game's text for it. Absent when its line gives none."`
	SpawningPower   string `json:"spawning_power,omitempty" jsonschema:"The Power that spawned an unidentified signal source, as the game names it. Absent when its line gives none."`
	OpposingPower   string `json:"opposing_power,omitempty" jsonschema:"The Power opposing the one that spawned an unidentified signal source, as the game names it. Absent when its line gives none."`
}

// The parts of current_system_signals that can be not known: the system and
// its signals, each not known for the reason the signals are.
var (
	signalsSystemPart = part{
		name:     "system",
		how:      "The game writes the system the player is in at each login and each jump.",
		arriving: "The game writes it about a minute into a login; ask again then.",
	}
	signalsPart = part{
		name:     "signals",
		how:      "The game lists a system's signals just before the line of an arrival, of a login, of a discovery scan or of leaving supercruise.",
		arriving: "The game writes the system about a minute into a login, and its signals with it or later; ask again then.",
	}
)

// currentSystemSignalsDef returns the tool's Def. The words types takes and
// the page's limits and default come from commander. The tool reads files on
// this PC only, so it is not open-world.
func currentSystemSignalsDef() toolkit.Def {
	minLimit, maxLimit, minPage := 1.0, float64(commander.MaxSignalRows), 0.0
	types := commander.AllSignalTypes()
	maxTypes := len(types)
	return toolkit.Def{
		Name:        currentSystemSignalsName,
		Description: currentSystemSignalsDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"types": {Enum: types, MaxItems: &maxTypes},
			"limit": {Min: &minLimit, Max: &maxLimit, Default: commander.DefaultSignalRows},
			"page":  {Min: &minPage, Default: 0},
		},
	}
}

func addCurrentSystemSignals(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, currentSystemSignalsDef(), func(ctx context.Context, in currentSystemSignalsInput) (currentSystemSignalsOutput, error) {
		v, err := ask(ctx, e, t.Signals, func(v commander.SignalsView) commander.Meta { return v.Meta })
		if err != nil {
			return currentSystemSignalsOutput{}, err
		}
		return signalsOut(v, in), nil
	})
}

// signalsOut maps a view to the answer, field by field, keeping the rows of
// the types the arguments name, with the page they ask for and the warnings
// of the rows it shows. Only the fields named here reach the model. The order
// and every figure are commander's.
func signalsOut(v commander.SignalsView, in currentSystemSignalsInput) currentSystemSignalsOutput {
	out := currentSystemSignalsOutput{Signals: []signalOutput{}, Page: in.Page}
	l := v.Signals
	if l.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{signalsSystemPart.missing(l.Known), signalsPart.missing(l.Known)})
		return out
	}
	out.System, out.ListedSince = l.System, timestamp(l.Since)
	if l.NewestLine.Given {
		out.SignalsAsOf = timestamp(l.NewestLine.Value)
	}
	out.SignalsTotal = ptr(len(l.Rows))
	if l.LinesNotHeld > 0 {
		out.LinesNotHeld = ptr(l.LinesNotHeld)
	}

	kept := keptSignals(l.Rows, in.Types)
	out.Total = ptr(len(kept))
	limit := in.Limit
	if limit <= 0 {
		limit = commander.DefaultSignalRows
	}
	shown, next := pageOf(kept, limit, in.Page)
	out.NextPage = next
	for _, r := range shown {
		out.Signals = append(out.Signals, signalOut(r))
	}
	out.envelope = newEnvelope(withWarnings(v.Meta, commander.SignalWarnings(shown)...), nil)
	return out
}

// keptSignals returns the rows whose type is one of types, as written, in
// their order; every row when types is empty. A row of a type the server's
// list lacks is kept by no filter, since types takes only the list's words.
func keptSignals(rows []commander.SignalRow, types []string) []commander.SignalRow {
	if len(types) == 0 {
		return rows
	}
	var kept []commander.SignalRow
	for _, r := range rows {
		if slices.Contains(types, r.Type) {
			kept = append(kept, r)
		}
	}
	return kept
}

// signalOut maps one row. A carrier's row and a row of a type the list lacks
// hold no name: commander never gives one.
func signalOut(r commander.SignalRow) signalOutput {
	row := signalOutput{
		Type: r.Type, Name: r.Name.Value, Count: r.Count,
		FirstListed: timestamp(r.FirstListed), LastListed: timestamp(r.LastListed),
		USSType: r.USSType.Value, ThreatLevel: optPtr(r.ThreatLevel),
		SpawningState: r.SpawningState.Value, SpawningFaction: r.SpawningFaction.Value,
		SpawningPower: r.SpawningPower.Value, OpposingPower: r.OpposingPower.Value,
	}
	if r.Expires.Given {
		row.ExpiresAt = timestamp(r.Expires.Value)
		row.Expired = ptr(r.Expired)
	}
	return row
}
