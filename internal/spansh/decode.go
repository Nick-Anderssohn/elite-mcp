package spansh

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The response types declare only the fields this package uses; the decoder
// ignores every other field. Ids decode into uint64 fields, because some are
// above 2^53 and a float64 would round them. No response is decoded into an
// untyped value or a map.

// countCap is where Spansh stops counting a search's matches. A count at or
// above it is a lower bound.
const countCap = 10000

// stationsResponse is the answer to a station search.
type stationsResponse struct {
	Count   int          `json:"count"`
	Results []stationRow `json:"results"` // missing or empty when nothing matched
}

// stationRow is one station in a station search's answer. A field Spansh
// has no value for is a missing key, never null.
type stationRow struct {
	MarketID          uint64       `json:"market_id"`
	Name              string       `json:"name"`
	Type              string       `json:"type"`
	SystemName        string       `json:"system_name"`
	Distance          float64      `json:"distance"`            // light years from the reference system
	DistanceToArrival float64      `json:"distance_to_arrival"` // light seconds
	IsPlanetary       bool         `json:"is_planetary"`
	HasLargePad       bool         `json:"has_large_pad"`
	MediumPads        int          `json:"medium_pads"` // missing on some records, such as megaships
	SmallPads         int          `json:"small_pads"`
	Services          []serviceRef `json:"services"`
	MaterialTrader    string       `json:"material_trader"`   // missing when the station has none
	TechnologyBroker  string       `json:"technology_broker"` // missing when the station has none
	UpdatedAt         time.Time    `json:"updated_at"`
}

type serviceRef struct {
	Name string `json:"name"`
}

// decodeStations decodes a station search's answer into a page holding the
// rows, Total and TotalIsCapped. An answer that does not decode is a
// *search.SourceContractError.
func decodeStations(data []byte) (search.StationPage, error) {
	var resp stationsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return search.StationPage{}, contractError("the station search answer does not decode", err)
	}
	page := search.StationPage{
		Total:         resp.Count,
		TotalIsCapped: resp.Count >= countCap,
		Stations:      make([]search.Station, 0, len(resp.Results)),
	}
	for _, r := range resp.Results {
		page.Stations = append(page.Stations, r.station())
	}
	return page, nil
}

// station converts a row into the domain's Station. A service, trader or
// broker the domain does not know is dropped.
func (r stationRow) station() search.Station {
	var services []search.StationService
	for _, s := range r.Services {
		if svc, ok := servicesByName[s.Name]; ok && !slices.Contains(services, svc) {
			services = append(services, svc)
		}
	}
	return search.Station{
		MarketID:       r.MarketID,
		Name:           r.Name,
		Type:           r.Type,
		Class:          classOf(r.Type),
		SystemName:     r.SystemName,
		DistanceLY:     r.Distance,
		ArrivalLS:      r.DistanceToArrival,
		Planetary:      r.IsPlanetary,
		LargestPad:     largestPad(r.HasLargePad, r.MediumPads, r.SmallPads),
		Services:       services,
		MaterialTrader: tradersByName[r.MaterialTrader],
		TechBroker:     brokersByName[r.TechnologyBroker],
		UpdatedAt:      r.UpdatedAt,
	}
}

// simpleList is a value list with one value per record, such as type:
// {"min_max": {...}, "values": [...]}.
type simpleList struct {
	Values []string `json:"values"`
}

// namedList is a value list of a combined field whose entries have a name,
// such as services: {"min_max": {...}, "values": {"name": [...]}}.
type namedList struct {
	Values struct {
		Name []string `json:"name"`
	} `json:"values"`
}

// decodeValueList decodes a value list. named says which of the two shapes
// the field's list has. A list that does not decode, or that holds no
// values, is a *search.SourceContractError. Spansh's lists for the fields
// this package reads are never empty, so an empty one is a broken answer,
// such as {"error": "..."} sent with status 200; failing it keeps it out of
// the cache, and the next call fetches the list again.
func decodeValueList(data []byte, named bool) ([]string, error) {
	var values []string
	if named {
		var l namedList
		if err := json.Unmarshal(data, &l); err != nil {
			return nil, contractError("a value list does not decode", err)
		}
		values = l.Values.Name
	} else {
		var l simpleList
		if err := json.Unmarshal(data, &l); err != nil {
			return nil, contractError("a value list does not decode", err)
		}
		values = l.Values
	}
	if len(values) == 0 {
		return nil, contractError("a value list has no values", nil)
	}
	return values, nil
}

// systemsResponse is the answer to a system name lookup.
type systemsResponse struct {
	Results []systemRow `json:"results"` // at most 10, best first
}

type systemRow struct {
	ID64 uint64  `json:"id64"`
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Z    float64 `json:"z"`
}

// decodeSystems decodes a system name lookup's answer. An answer that does
// not decode is a *search.SourceContractError.
func decodeSystems(data []byte) ([]search.System, error) {
	var resp systemsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, contractError("the system lookup answer does not decode", err)
	}
	systems := make([]search.System, len(resp.Results))
	for i, r := range resp.Results {
		systems[i] = search.System{ID: r.ID64, Name: r.Name, X: r.X, Y: r.Y, Z: r.Z}
	}
	return systems, nil
}
