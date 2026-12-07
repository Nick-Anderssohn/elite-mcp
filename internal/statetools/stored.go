package statetools

import (
	"fmt"
	"slices"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// What stored_ships and stored_modules share: where a stored thing is, the
// station every transfer quote is to, the page, and the warnings of the rows
// an answer shows. Every figure and every rule is commander's; this only
// words them.

// storedStationSentences is what the descriptions of both stored tools say
// of a station's name: the server reads every journal file inside its
// look-back for the answer, so a station is named whenever one of them names
// it, and a station none of them names is shown by its system alone, with a
// warning. The walk is commander's rule; this words it.
var storedStationSentences = fmt.Sprintf("For this answer the server reads every journal file inside its look-back, the last %d days, "+
	"so a station is named whenever one of those files names it, and the answer does not depend on what was asked before; "+
	"a station none of them names is shown by its system alone, with a warning. ", lookBackDays)

// storedPageProps are the schema of the arguments limit and page of a page
// of stored ships or modules: the page's limits and default come from
// commander; the default page is the first.
func storedPageProps() map[string]toolkit.Prop {
	minLimit, maxLimit, minPage := 1.0, float64(commander.MaxStoredRows), 0.0
	return map[string]toolkit.Prop{
		"limit": {Min: &minLimit, Max: &maxLimit, Default: commander.DefaultStoredRows},
		"page":  {Min: &minPage, Default: 0},
	}
}

// storedLimit is the number of rows of a page the argument limit asks for.
func storedLimit(limit int) int {
	if limit <= 0 {
		return commander.DefaultStoredRows
	}
	return limit
}

// quotedToOutput is where the game last wrote a list of stored ships or
// modules: every transfer cost and time of the answer is for a transfer to
// it.
type quotedToOutput struct {
	System  string `json:"system,omitempty" jsonschema:"The star system where the game last wrote the list."`
	Station string `json:"station,omitempty" jsonschema:"The station where the game last wrote the list."`
}

// quotedToOut maps the station of a list to its part of the answer.
func quotedToOut(s commander.Station) *quotedToOutput {
	return &quotedToOutput{System: s.System.Value, Station: s.Name.Value}
}

// storedPlaceOutput is where a stored ship or module is, and what a transfer
// of it to the station in transfers_quoted_to costs. Its fields are written
// inline in the row.
type storedPlaceOutput struct {
	System         string `json:"system,omitempty" jsonschema:"The star system it is stored in, or, in transit, the one it is going to. Absent in transit when where it is going is not known."`
	Station        string `json:"station,omitempty" jsonschema:"The station it is stored at, or, in transit, the one it is going to. Absent when no journal line read names that station; a warning then says so, and system alone is given."`
	InTransit      bool   `json:"in_transit" jsonschema:"True while it is on its way to a station."`
	ArrivesAt      string `json:"arrives_at,omitempty" jsonschema:"When it arrives, in UTC, RFC 3339. Present only in transit, when the journal line that sent for it was read."`
	TransferCostCr *int64 `json:"transfer_cost_cr,omitempty" jsonschema:"What the game quoted, in credits, for a transfer to the station in transfers_quoted_to. Absent for one stored since the list, and for one in transit."`
	TransferTimeS  *int64 `json:"transfer_time_s,omitempty" jsonschema:"How long the game quoted, in seconds, for a transfer to the station in transfers_quoted_to. Absent with transfer_cost_cr."`
}

// storedPlaceOut maps where a stored thing is, with the transfer quote of
// the list, to its part of a row. A market id is never shown: a station the
// journal has not named has its system alone.
func storedPlaceOut(p commander.StoredPlace, cost, time commander.Opt[int64]) storedPlaceOutput {
	out := storedPlaceOutput{
		System:         p.Station.System.Value,
		Station:        p.Station.Name.Value,
		InTransit:      p.InTransit,
		TransferCostCr: optPtr(cost),
		TransferTimeS:  optPtr(time),
	}
	if p.InTransit && p.ArrivesAt.Given {
		out.ArrivesAt = timestamp(p.ArrivesAt.Value)
	}
	return out
}

// withWarnings returns m with extra added to its warnings, without changing
// the view's own list.
func withWarnings(m commander.Meta, extra ...commander.Warning) commander.Meta {
	if len(extra) > 0 {
		m.Warnings = append(slices.Clone(m.Warnings), extra...)
	}
	return m
}
