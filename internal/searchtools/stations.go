package searchtools

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findStationsName is the tool's name.
const findStationsName = "find_stations"

// findStationsDescription is what the model reads to decide when and how to
// call the tool. Key words come first; it ends with one example call.
const findStationsDescription = "Finds Elite Dangerous stations near a reference system that offer given services, " +
	"a material trader or technology broker of a given kind, a large landing pad, or a given location, nearest first. " +
	"Fleet carriers and Odyssey on-foot settlements are left out unless include_fleet_carriers or include_settlements is true. " +
	"The data comes from Spansh and is reported by players, so it can be hours or days old: " +
	"each row gives updated_at and age_hours, and an answer should say how old its data is. " +
	"A reference system must be named, because the server does not know where the player is; " +
	"if the user has not named one, ask for it. " +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "material_trader": ["raw"], "large_pad_only": true}`

// findStationsInput is the tool's arguments. A zero value means "no limit"
// or "the default": the domain applies every default when it normalises the
// query, so a call behaves the same whether or not the SDK fills one in.
type findStationsInput struct {
	ReferenceSystem      string                  `json:"reference_system" jsonschema:"The star system to measure distance from, by its exact name, for example Sol."`
	MaxDistanceLY        float64                 `json:"max_distance_ly,omitempty" jsonschema:"Greatest distance from the reference system, in light years. No limit when absent."`
	Services             []search.StationService `json:"services,omitempty" jsonschema:"Services the station must offer; it must offer every one."`
	MaterialTrader       []search.MaterialTrader `json:"material_trader,omitempty" jsonschema:"Kinds of material trader; the station must have one of these."`
	TechnologyBroker     []search.TechBroker     `json:"technology_broker,omitempty" jsonschema:"Kinds of technology broker; the station must have one of these."`
	LargePadOnly         bool                    `json:"large_pad_only,omitempty" jsonschema:"Only stations with a large landing pad."`
	MaxArrivalLS         float64                 `json:"max_arrival_ls,omitempty" jsonschema:"Greatest distance of the station from the arrival star, in light seconds. No limit when absent."`
	Location             search.StationLocation  `json:"location,omitempty" jsonschema:"In space (orbital), on a planet's surface (planetary), or either (any)."`
	IncludeFleetCarriers bool                    `json:"include_fleet_carriers,omitempty" jsonschema:"Include fleet carriers, which are owned by players and move."`
	IncludeSettlements   bool                    `json:"include_settlements,omitempty" jsonschema:"Include Odyssey on-foot settlements."`
	Limit                int                     `json:"limit,omitempty" jsonschema:"Most rows on one page."`
	Page                 int                     `json:"page,omitempty" jsonschema:"Which page of results, from 0."`
}

// findStationsOutput is the tool's answer.
type findStationsOutput struct {
	ReferenceSystem string       `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	Stations        []stationRow `json:"stations" jsonschema:"The stations found, nearest first. Empty when nothing matched."`
	Total           int          `json:"total" jsonschema:"How many stations matched."`
	TotalIsCapped   bool         `json:"total_is_capped" jsonschema:"True when Spansh stopped counting; total is then a lower bound."`
	Page            int          `json:"page" jsonschema:"This page, from 0."`
	NextPage        *int         `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more results."`
	Hint            string       `json:"hint,omitempty" jsonschema:"Advice on the answer, for example how to widen a search that found nothing."`
	DataSource      string       `json:"data_source" jsonschema:"Where the data comes from."`
}

// stationRow is one station in the answer. It carries names and no ids.
type stationRow struct {
	Name             string                  `json:"name"`
	System           string                  `json:"system"`
	Type             string                  `json:"type" jsonschema:"Spansh's own name for the type of station."`
	Kind             search.StationClass     `json:"kind" jsonschema:"station, fleet_carrier or settlement."`
	DistanceLY       float64                 `json:"distance_ly" jsonschema:"Distance from the reference system, in light years."`
	ArrivalLS        int64                   `json:"arrival_ls" jsonschema:"Distance from the arrival star, in light seconds."`
	LargestPad       search.PadSize          `json:"largest_pad" jsonschema:"small, medium, large or unknown."`
	Planetary        bool                    `json:"planetary" jsonschema:"True when the station is on a planet's surface."`
	Services         []search.StationService `json:"services"`
	MaterialTrader   search.MaterialTrader   `json:"material_trader,omitempty" jsonschema:"The kind of material trader. Absent when the station has none."`
	TechnologyBroker search.TechBroker       `json:"technology_broker,omitempty" jsonschema:"The kind of technology broker. Absent when the station has none."`
	UpdatedAt        string                  `json:"updated_at" jsonschema:"When the data was last reported, in UTC (RFC 3339)."`
	AgeHours         int64                   `json:"age_hours" jsonschema:"Whole hours since updated_at."`
}

// stationQueryProps maps each StationQuery field, by its Go name, to the
// property of find_stations that sets it, for error wording.
var stationQueryProps = map[string]string{
	"ReferenceSystem": "reference_system",
	"MaxDistanceLY":   "max_distance_ly",
	"Services":        "services",
	"MaterialTraders": "material_trader",
	"TechBrokers":     "technology_broker",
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
)

// findStationsDef returns the tool's Def. Every enum list, limit and default
// comes from package search.
func findStationsDef() toolkit.Def {
	zero := search.StationQuery{}
	maxLimit := float64(search.MaxLimit)
	return toolkit.Def{
		Name:        findStationsName,
		Description: findStationsDescription,
		OpenWorld:   true,
		Props: map[string]toolkit.Prop{
			"max_distance_ly":        {ExclusiveMin: &floorAboveZero},
			"services":               {Enum: strs(search.AllStationServices())},
			"material_trader":        {Enum: strs(search.AllMaterialTraders())},
			"technology_broker":      {Enum: strs(search.AllTechBrokers())},
			"max_arrival_ls":         {ExclusiveMin: &floorAboveZero},
			"location":               {Enum: strs(search.AllStationLocations()), Default: string(search.LocationAny)},
			"include_fleet_carriers": {Default: zero.IncludeFleetCarriers},
			"include_settlements":    {Default: zero.IncludeSettlements},
			"limit":                  {Min: &floorLimit, Max: &maxLimit, Default: search.DefaultLimit},
			"page":                   {Min: &floorPage, Default: zero.Page},
		},
	}
}

func addFindStations(s *mcp.Server, svc Searcher, now func() time.Time) error {
	return toolkit.Add(s, findStationsDef(), func(ctx context.Context, in findStationsInput) (findStationsOutput, error) {
		p, err := svc.Stations(ctx, stationQuery(in))
		if err != nil {
			return findStationsOutput{}, toolError(err, stationQueryProps)
		}
		return stationsOutput(in, p, now()), nil
	})
}

// stationQuery maps the arguments to the domain query, field by field.
func stationQuery(in findStationsInput) search.StationQuery {
	return search.StationQuery{
		ReferenceSystem:      in.ReferenceSystem,
		MaxDistanceLY:        in.MaxDistanceLY,
		Services:             in.Services,
		MaterialTraders:      in.MaterialTrader,
		TechBrokers:          in.TechnologyBroker,
		LargePadOnly:         in.LargePadOnly,
		MaxArrivalLS:         in.MaxArrivalLS,
		Location:             in.Location,
		IncludeFleetCarriers: in.IncludeFleetCarriers,
		IncludeSettlements:   in.IncludeSettlements,
		Limit:                in.Limit,
		Page:                 in.Page,
	}
}

// stationsOutput maps a page to the answer. now is the time ages are
// measured from.
func stationsOutput(in findStationsInput, p search.StationPage, now time.Time) findStationsOutput {
	out := findStationsOutput{
		ReferenceSystem: p.Reference.Name,
		Stations:        make([]stationRow, 0, len(p.Stations)), // never nil: nil encodes as null
		Total:           p.Total,
		TotalIsCapped:   p.TotalIsCapped,
		Page:            p.Page,
		DataSource:      dataSource,
	}
	for _, st := range p.Stations {
		out.Stations = append(out.Stations, stationRowOf(st, now))
	}
	if hasMore(p) {
		next := p.Page + 1
		out.NextPage = &next
	}
	if len(out.Stations) == 0 {
		out.Hint = emptyHint(in, p)
	}
	return out
}

func stationRowOf(st search.Station, now time.Time) stationRow {
	services := make([]search.StationService, len(st.Services)) // never nil
	copy(services, st.Services)
	return stationRow{
		Name:             st.Name,
		System:           st.SystemName,
		Type:             st.Type,
		Kind:             st.Class,
		DistanceLY:       math.Round(st.DistanceLY*100) / 100,
		ArrivalLS:        int64(math.Round(st.ArrivalLS)),
		LargestPad:       st.LargestPad,
		Planetary:        st.Planetary,
		Services:         services,
		MaterialTrader:   st.MaterialTrader,
		TechnologyBroker: st.TechBroker,
		UpdatedAt:        st.UpdatedAt.UTC().Format(time.RFC3339),
		AgeHours:         ageHours(st.UpdatedAt, now),
	}
}

// ageHours is the whole hours from updated to now. A time after now, which a
// clock that runs behind the source's can give, is 0 hours old.
func ageHours(updated, now time.Time) int64 {
	return max(0, int64(now.Sub(updated)/time.Hour))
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
func emptyHint(in findStationsInput, p search.StationPage) string {
	if p.Total > 0 && p.Limit > 0 {
		last := (p.Total - 1) / p.Limit
		return fmt.Sprintf("Page %d is past the end: %d stations matched, on pages 0 to %d. Ask for an earlier page.", p.Page, p.Total, last)
	}
	var widen []string
	if in.MaxDistanceLY > 0 {
		widen = append(widen, "raise max_distance_ly or leave it out")
	}
	if in.MaxArrivalLS > 0 {
		widen = append(widen, "raise max_arrival_ls or leave it out")
	}
	if len(in.Services) > 0 {
		widen = append(widen, "ask for fewer services")
	}
	if n := len(in.MaterialTrader); n > 0 && n < len(search.AllMaterialTraders()) {
		widen = append(widen, "allow more kinds of material_trader")
	}
	if n := len(in.TechnologyBroker); n > 0 && n < len(search.AllTechBrokers()) {
		widen = append(widen, "allow more kinds of technology_broker")
	}
	if in.LargePadOnly {
		widen = append(widen, "set large_pad_only to false, if a smaller ship will do")
	}
	if in.Location != "" && in.Location != search.LocationAny {
		widen = append(widen, fmt.Sprintf("set location to %s", search.LocationAny))
	}
	if !in.IncludeFleetCarriers {
		widen = append(widen, "set include_fleet_carriers to true, though carriers move")
	}
	if !in.IncludeSettlements {
		widen = append(widen, "set include_settlements to true")
	}
	msg := fmt.Sprintf("No station matched this search from %s.", p.Reference.Name)
	if len(widen) == 0 {
		return msg + " The search has no filter left to widen."
	}
	return msg + " To widen it: " + strings.Join(widen, "; ") + "."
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
