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
// in station_filters.go, and their order in station_sort.go. What every search tool shares, stations or not, is in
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
	// CarrierDockingAccess and CarrierRecordUpdatedAt are a fleet carrier's
	// alone: who may dock, by the domain's one rule, and the time of the
	// record it comes from, absent too when the source gives none.
	CarrierDockingAccess   search.CarrierDockingAccess `json:"carrier_docking_access,omitempty" jsonschema:"Given only for a fleet carrier: who may dock, as Spansh's record of the carrier gives it. all, friends, squadron, squadron_friends and none are Spansh's own values All, Friends, Squadron, Squadron Friends and None. unknown means that Spansh gives no value, or one this server does not know: it does not mean open. Only the player knows whether a carrier open to friends or to a squadron lets them in, and its owner can change the access."`
	CarrierRecordUpdatedAt string                      `json:"carrier_record_updated_at,omitempty" jsonschema:"Given only for a fleet carrier: when Spansh last updated its record of the carrier, which carrier_docking_access is read from, in UTC (RFC 3339). It is not the date of a market, shipyard or outfitting, and Spansh does not say when the access itself was reported."`
}

func stationBaseOf(st search.Station) stationBase {
	base := stationBase{
		Name:                 st.Name,
		System:               st.SystemName,
		Type:                 st.Type,
		Kind:                 st.Class,
		DistanceLY:           round2(st.DistanceLY),
		ArrivalLS:            int64(math.Round(st.ArrivalLS)),
		LargestPad:           st.LargestPad,
		Planetary:            st.Planetary,
		CarrierDockingAccess: st.DockingAccess(),
	}
	if st.Class == search.ClassFleetCarrier && !st.UpdatedAt.IsZero() {
		base.CarrierRecordUpdatedAt = timestamp(st.UpdatedAt)
	}
	return base
}

// stationKind is what a station search finds, for the envelope's wording.
var stationKind = searchKind{one: "station", many: "stations"}

// pageInfo is the part of an answer that describes the page: how many
// stations matched, where the next page is, what to do about an empty one,
// and where the data comes from; and, for a search with
// carrier_docking_access alone, how many stations the page looked at and left
// out. The two counts are pointers, so that a true 0 is shown and a search
// without the argument shows neither.
type pageInfo struct {
	Total           int  `json:"total" jsonschema:"How many stations matched the filters Spansh applied. With carrier_docking_access it is counted before the server left any carrier out."`
	StationsScanned *int `json:"stations_scanned,omitempty" jsonschema:"Present only with carrier_docking_access: how many stations of Spansh's answer this page looked at."`
	StationsDropped *int `json:"stations_dropped,omitempty" jsonschema:"Present only with carrier_docking_access: how many of the stations this page looked at are fleet carriers whose docking access was not asked for, and were left out."`
	pageNav
}

// carriersLeftOut says what a search with carrier_docking_access leaves out,
// for the hint of its pages.
const carriersLeftOut = "fleet carriers whose docking access is not among those carrier_docking_access names"

// pageInfoOf describes p. widen is what the tool suggests to widen the
// search, used only when p has no rows. When p's CarrierScan says that
// carriers were left out by their docking access, the envelope follows the
// rows Spansh returned, by the rule of pageFacts.scanNav. When p says that
// nothing found has a value to sort by, the hint says that too, of order, the
// one the call asked for; it is the domain's to say, from the rows before any
// was left out.
func pageInfoOf(p search.StationPage, widen []string, order search.SortOrder[search.StationSort]) pageInfo {
	f := pageFacts{
		reference: p.Reference.Name,
		total:     p.Total, totalIsCapped: p.TotalIsCapped,
		page: p.Page, limit: p.Limit,
		rows: len(p.Stations),
	}
	nav, scanned, dropped := f.scanNav(stationKind, widen, p.CarrierScan, carriersLeftOut)
	if p.NoSortValueFound {
		nav.Hint = addHint(nav.Hint, noSortValueHint(orderWords(order), stationKind))
	}
	return pageInfo{Total: p.Total, StationsScanned: scanned, StationsDropped: dropped, pageNav: nav}
}

// ageLimitOut is the property max_age_days of an answer of the two tools that
// take the argument of that name.
type ageLimitOut struct {
	MaxAgeDays int `json:"max_age_days,omitempty" jsonschema:"The greatest age, in days, of the data the search took, given because the call named none. Absent when the call gave max_age_days."`
}

// ageLimitOf returns the age limit p's search ran with, when asked, the call's
// max_age_days, is 0 for none. The number is the page's: no tool works a default
// out.
func ageLimitOf(asked int, p search.StationPage) ageLimitOut {
	if asked != 0 {
		return ageLimitOut{}
	}
	return ageLimitOut{MaxAgeDays: p.MaxAgeDays}
}

// The ends of every price limit, from package search. Normalize refuses a
// value outside them, a given 0 among them, so the schema and the domain
// cannot disagree.
var (
	minPriceCR = float64(search.MinPriceCR)
	maxPriceCR = float64(search.MaxPriceCR)
)

// priceProp is the schema refinement of a price limit, in whole credits.
func priceProp() toolkit.Prop {
	return toolkit.Prop{Min: &minPriceCR, Max: &maxPriceCR}
}

// clonePtr returns a copy of p, nil for nil, so that a query shares nothing
// with the call and a row nothing with the page.
func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
