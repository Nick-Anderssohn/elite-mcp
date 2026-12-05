package searchtools

import (
	"fmt"
	"maps"
	"math"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds what every station tool shares: the arguments that filter
// stations, their schema refinements, their mapping to the domain query and
// to error wording, the part of a row that describes the station, and the
// page envelope of an answer. Each tool embeds these, so a shared argument
// means the same and is built by the same code in every tool. The
// settlements switch is shared too, but only by the tools whose data
// settlements can have.

// stationArgs are the arguments every station tool takes. A zero value means
// "no limit" or "the default": the domain applies every default when it
// normalises the query, so a call behaves the same whether or not the SDK
// fills one in.
type stationArgs struct {
	ReferenceSystem      string                 `json:"reference_system" jsonschema:"The star system to measure distance from, by its exact name, for example Sol."`
	MaxDistanceLY        float64                `json:"max_distance_ly,omitempty" jsonschema:"Greatest distance from the reference system, in light years. No limit when absent."`
	LargePadOnly         bool                   `json:"large_pad_only,omitempty" jsonschema:"Only stations with a large landing pad."`
	MaxArrivalLS         float64                `json:"max_arrival_ls,omitempty" jsonschema:"Greatest distance of the station from the arrival star, in light seconds. No limit when absent."`
	Location             search.StationLocation `json:"location,omitempty" jsonschema:"In space (orbital), on a planet's surface (planetary), or either (any)."`
	IncludeFleetCarriers bool                   `json:"include_fleet_carriers,omitempty" jsonschema:"Include fleet carriers, which are owned by players and move."`
	Limit                int                    `json:"limit,omitempty" jsonschema:"Most rows on one page."`
	Page                 int                    `json:"page,omitempty" jsonschema:"Which page of results, from 0."`
}

// stationArgFields maps each StationQuery field that stationArgs sets, by its
// Go name, to the property that sets it, for error wording.
var stationArgFields = map[string]string{
	"ReferenceSystem": "reference_system",
	"MaxDistanceLY":   "max_distance_ly",
	"MaxArrivalLS":    "max_arrival_ls",
	"Location":        "location",
	"Limit":           "limit",
	"Page":            "page",
}

// The floors of the numeric properties. Each is a bound the domain's
// Normalize already implies (it rejects negatives and reads 0 as "no limit"
// or "the default"), so the schema and the domain cannot disagree.
var (
	floorAboveZero = 0.0 // an exclusive floor: a distance above 0
	floorLimit     = 1.0
	floorPage      = 0.0
	floorAgeDays   = 1.0 // max_age_days: Normalize reads 0 as the default
)

// stationArgProps returns the schema refinements of stationArgs. Every enum
// list, limit and default comes from package search.
func stationArgProps() map[string]toolkit.Prop {
	zero := search.StationQuery{}
	maxLimit := float64(search.MaxLimit)
	return map[string]toolkit.Prop{
		"max_distance_ly":        {ExclusiveMin: &floorAboveZero},
		"max_arrival_ls":         {ExclusiveMin: &floorAboveZero},
		"location":               {Enum: strs(search.AllStationLocations()), Default: string(search.LocationAny)},
		"include_fleet_carriers": {Default: zero.IncludeFleetCarriers},
		"limit":                  {Min: &floorLimit, Max: &maxLimit, Default: search.DefaultLimit},
		"page":                   {Min: &floorPage, Default: zero.Page},
	}
}

// with returns a new map holding the entries of each of ms in turn; a later
// map's entry replaces an earlier one's.
func with[V any](ms ...map[string]V) map[string]V {
	out := map[string]V{}
	for _, m := range ms {
		maps.Copy(out, m)
	}
	return out
}

// query maps the arguments to the station part of the domain query, field
// by field.
func (a stationArgs) query() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem:      a.ReferenceSystem,
		MaxDistanceLY:        a.MaxDistanceLY,
		LargePadOnly:         a.LargePadOnly,
		MaxArrivalLS:         a.MaxArrivalLS,
		Location:             a.Location,
		IncludeFleetCarriers: a.IncludeFleetCarriers,
		Limit:                a.Limit,
		Page:                 a.Page,
	}
}

// widen lists what to change in the arguments to widen a search that found
// nothing. own holds the tool's own suggestions, which come after the
// distance limits.
func (a stationArgs) widen(own ...string) []string {
	var widen []string
	if a.MaxDistanceLY > 0 {
		widen = append(widen, "raise max_distance_ly or leave it out")
	}
	if a.MaxArrivalLS > 0 {
		widen = append(widen, "raise max_arrival_ls or leave it out")
	}
	widen = append(widen, own...)
	if a.LargePadOnly {
		widen = append(widen, "set large_pad_only to false, if a smaller ship will do")
	}
	if a.Location != "" && a.Location != search.LocationAny {
		widen = append(widen, fmt.Sprintf("set location to %s", search.LocationAny))
	}
	if !a.IncludeFleetCarriers {
		widen = append(widen, "set include_fleet_carriers to true, though carriers move")
	}
	return widen
}

// settlementArg is the switch that adds Odyssey on-foot settlements to a
// search. It is apart from stationArgs because only a tool whose data
// settlements can have takes it: they have markets, but no shipyard or
// outfitting. A tool that embeds it embeds stationArgs too.
type settlementArg struct {
	IncludeSettlements bool `json:"include_settlements,omitempty" jsonschema:"Include Odyssey on-foot settlements."`
}

// settlementArgProps returns the schema refinement of settlementArg. The
// default comes from package search.
func settlementArgProps() map[string]toolkit.Prop {
	return map[string]toolkit.Prop{
		"include_settlements": {Default: search.StationQuery{}.IncludeSettlements},
	}
}

// apply sets the switch in q.
func (a settlementArg) apply(q *search.StationQuery) {
	q.IncludeSettlements = a.IncludeSettlements
}

// widen returns what to change in the switch to widen a search that found
// nothing. It comes after stationArgs.widen's suggestions.
func (a settlementArg) widen() []string {
	if a.IncludeSettlements {
		return nil
	}
	return []string{"set include_settlements to true"}
}

// stationBase is the part of a row that describes the station itself. It
// carries names and no ids.
type stationBase struct {
	Name       string              `json:"name"`
	System     string              `json:"system"`
	Type       string              `json:"type" jsonschema:"Spansh's own name for the type of station."`
	Kind       search.StationClass `json:"kind" jsonschema:"station, fleet_carrier or settlement."`
	DistanceLY float64             `json:"distance_ly" jsonschema:"Distance from the reference system, in light years."`
	ArrivalLS  int64               `json:"arrival_ls" jsonschema:"Distance from the arrival star, in light seconds."`
	LargestPad search.PadSize      `json:"largest_pad" jsonschema:"small, medium, large or unknown."`
	Planetary  bool                `json:"planetary" jsonschema:"True when the station is on a planet's surface."`
}

func stationBaseOf(st search.Station) stationBase {
	return stationBase{
		Name:       st.Name,
		System:     st.SystemName,
		Type:       st.Type,
		Kind:       st.Class,
		DistanceLY: math.Round(st.DistanceLY*100) / 100,
		ArrivalLS:  int64(math.Round(st.ArrivalLS)),
		LargestPad: st.LargestPad,
		Planetary:  st.Planetary,
	}
}

// pageInfo is the part of an answer that describes the page: how many
// stations matched, where the next page is, what to do about an empty one,
// and where the data comes from.
type pageInfo struct {
	Total         int    `json:"total" jsonschema:"How many stations matched."`
	TotalIsCapped bool   `json:"total_is_capped" jsonschema:"True when Spansh stopped counting; total is then a lower bound."`
	Page          int    `json:"page" jsonschema:"This page, from 0."`
	NextPage      *int   `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more results."`
	Hint          string `json:"hint,omitempty" jsonschema:"Advice on the answer, for example how to widen a search that found nothing."`
	DataSource    string `json:"data_source" jsonschema:"Where the data comes from."`
}

// pageInfoOf describes p. widen is what the tool suggests to widen the
// search, used only when p has no rows.
func pageInfoOf(p search.StationPage, widen []string) pageInfo {
	info := pageInfo{
		Total:         p.Total,
		TotalIsCapped: p.TotalIsCapped,
		Page:          p.Page,
		DataSource:    dataSource,
	}
	if hasMore(p) {
		next := p.Page + 1
		info.NextPage = &next
	}
	if len(p.Stations) == 0 {
		info.Hint = emptyHint(p, widen)
	}
	return info
}

// hasMore reports whether a page after p holds results. When Spansh stopped
// counting, a full page may be followed by more even where Total says not.
func hasMore(p search.StationPage) bool {
	if p.Limit <= 0 || len(p.Stations) == 0 {
		return false
	}
	end := (p.Page + 1) * p.Limit
	return end < p.Total || (p.TotalIsCapped && len(p.Stations) == p.Limit)
}

// emptyHint says what to do about a page with no rows: go back when the page
// is past the end, otherwise how to widen the search.
func emptyHint(p search.StationPage, widen []string) string {
	if p.Total > 0 && p.Limit > 0 {
		last := (p.Total - 1) / p.Limit
		return fmt.Sprintf("Page %d is past the end: %d stations matched, on pages 0 to %d. Ask for an earlier page.", p.Page, p.Total, last)
	}
	msg := fmt.Sprintf("No station matched this search from %s.", p.Reference.Name)
	if len(widen) == 0 {
		return msg + " The search has no filter left to widen."
	}
	return msg + " To widen it: " + strings.Join(widen, "; ") + "."
}

// ageHours is the whole hours from updated to now. A time after now, which a
// clock that runs behind the source's can give, is 0 hours old.
func ageHours(updated, now time.Time) int64 {
	return max(0, int64(now.Sub(updated)/time.Hour))
}

// ageDays is the whole days from updated to now. A time after now is 0 days
// old.
func ageDays(updated, now time.Time) int64 {
	return max(0, int64(now.Sub(updated)/(24*time.Hour)))
}

// timestamp writes t as an answer does: in UTC, RFC 3339.
func timestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// strs returns the values of a closed set as plain strings, for a schema
// enum.
func strs[T ~string](vs []T) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = string(v)
	}
	return out
}
