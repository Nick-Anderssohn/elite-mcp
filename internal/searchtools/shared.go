package searchtools

import (
	"fmt"
	"math"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds what every station tool shares: the arguments that place
// and page a station search, their schema refinements, their mapping to the domain query and
// to error wording, the part of a row that describes the station, and the
// page envelope of an answer, worded for stations. Each tool embeds these, so
// a shared argument means the same and is built by the same code in every
// tool. The settlements switch is shared too, but only by the tools whose
// data settlements can have. The filters on the station itself that
// find_stations, find_commodity_markets and find_ships_and_modules share are
// in station_filters.go. What every search tool shares, stations or not, is in
// common.go.

// stationArgs are the arguments every station tool takes. A zero value means
// "no limit" or "the default": the domain applies every default when it
// normalises the query, so a call behaves the same whether or not the SDK
// fills one in.
type stationArgs struct {
	originArgs
	LargePadOnly         bool                   `json:"large_pad_only,omitempty" jsonschema:"Only stations with a large landing pad."`
	MaxArrivalLS         float64                `json:"max_arrival_ls,omitempty" jsonschema:"Greatest distance of the station from the arrival star, in light seconds. No limit when absent."`
	Location             search.StationLocation `json:"location,omitempty" jsonschema:"In space (orbital), on a planet's surface (planetary), or either (any)."`
	IncludeFleetCarriers bool                   `json:"include_fleet_carriers,omitempty" jsonschema:"Include fleet carriers, which are owned by players and move."`
	pageArgs
}

// stationArgFields maps each StationQuery field that stationArgs sets, by its
// Go name, to the property that sets it, for error wording.
var stationArgFields = with(originArgFields, pageArgFields, map[string]string{
	"MaxArrivalLS": "max_arrival_ls",
	"Location":     "location",
})

// floorAgeDays is the floor of max_age_days: Normalize reads 0 as the
// default.
var floorAgeDays = 1.0

// stationArgProps returns the schema refinements of stationArgs. Every enum
// list, limit and default comes from package search.
func stationArgProps() map[string]toolkit.Prop {
	zero := search.StationQuery{}
	return with(originArgProps(), pageArgProps(), map[string]toolkit.Prop{
		"max_arrival_ls":         {ExclusiveMin: &floorAboveZero},
		"location":               {Enum: strs(search.AllStationLocations()), Default: string(search.LocationAny)},
		"include_fleet_carriers": {Default: zero.IncludeFleetCarriers},
	})
}

// query maps the arguments to the station part of the domain query, field
// by field.
func (a stationArgs) query() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem:      a.ReferenceSystem,
		MaxDistanceLY:        a.MaxDistanceLY,
		ReferenceSystemOnly:  a.ReferenceSystemOnly,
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
	widen := a.originArgs.widen()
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
		DistanceLY: round2(st.DistanceLY),
		ArrivalLS:  int64(math.Round(st.ArrivalLS)),
		LargestPad: st.LargestPad,
		Planetary:  st.Planetary,
	}
}

// stationKind is what a station search finds, for the envelope's wording.
var stationKind = searchKind{one: "station", many: "stations"}

// pageInfo is the part of an answer that describes the page: how many
// stations matched, where the next page is, what to do about an empty one,
// and where the data comes from.
type pageInfo struct {
	Total int `json:"total" jsonschema:"How many stations matched."`
	pageNav
}

// pageInfoOf describes p. widen is what the tool suggests to widen the
// search, used only when p has no rows.
func pageInfoOf(p search.StationPage, widen []string) pageInfo {
	f := pageFacts{
		reference: p.Reference.Name,
		total:     p.Total, totalIsCapped: p.TotalIsCapped,
		page: p.Page, limit: p.Limit,
		rows: len(p.Stations),
	}
	return pageInfo{Total: p.Total, pageNav: f.nav(stationKind, widen)}
}
