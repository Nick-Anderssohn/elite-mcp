package spansh

import (
	"encoding/json"
	"fmt"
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
	MarketUpdatedAt   time.Time    `json:"market_updated_at"` // missing when the station has no market data

	// Market is the station's whole market, one entry per commodity. It is
	// read only for a search with a market part, so a search without one
	// never fails on market data it does not use.
	Market json.RawMessage `json:"market"`
}

type serviceRef struct {
	Name string `json:"name"`
}

// marketRow is one entry of a station's market. The commodity's name is
// under "commodity", although the market filter calls it "name". A side the
// station does not trade has a price of 0 and a quantity of 0.
type marketRow struct {
	Commodity string `json:"commodity"`
	BuyPrice  int    `json:"buy_price"`
	SellPrice int    `json:"sell_price"`
	Supply    int    `json:"supply"`
	Demand    int    `json:"demand"`
}

// decodeStations decodes a station search's answer into a page holding the
// rows, Total and TotalIsCapped. commodity is the exact name the search's
// market part asked for, or "" for a search without one: each row's Market
// is its offer for that commodity alone. An answer that does not decode is
// a *search.SourceContractError.
func decodeStations(data []byte, commodity string) (search.StationPage, error) {
	var resp stationsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return search.StationPage{}, contractError("the station search answer does not decode", err)
	}
	page := search.StationPage{
		Total:         resp.Count,
		TotalIsCapped: resp.Count >= countCap,
		Stations:      make([]search.Station, 0, len(resp.Results)),
	}
	for i, r := range resp.Results {
		s, err := r.station(commodity)
		if err != nil {
			return search.StationPage{}, contractError(fmt.Sprintf("the market of row %d does not decode", i), err)
		}
		page.Stations = append(page.Stations, s)
	}
	return page, nil
}

// station converts a row into the domain's Station, with its offer for
// commodity when commodity is not "". A service, trader or broker the
// domain does not know is dropped.
func (r stationRow) station(commodity string) (search.Station, error) {
	offer, err := r.offer(commodity)
	if err != nil {
		return search.Station{}, err
	}
	var services []search.StationService
	for _, s := range r.Services {
		if svc, ok := servicesByName[s.Name]; ok && !slices.Contains(services, svc) {
			services = append(services, svc)
		}
	}
	return search.Station{
		MarketID:        r.MarketID,
		Name:            r.Name,
		Type:            r.Type,
		Class:           classOf(r.Type),
		SystemName:      r.SystemName,
		DistanceLY:      r.Distance,
		ArrivalLS:       r.DistanceToArrival,
		Planetary:       r.IsPlanetary,
		LargestPad:      largestPad(r.HasLargePad, r.MediumPads, r.SmallPads),
		Services:        services,
		MaterialTrader:  tradersByName[r.MaterialTrader],
		TechBroker:      brokersByName[r.TechnologyBroker],
		UpdatedAt:       r.UpdatedAt,
		Market:          offer,
		MarketUpdatedAt: r.MarketUpdatedAt,
	}, nil
}

// offer returns the row's market entry for commodity, or nil when commodity
// is "" or the market does not list it. When the market lists it twice, the
// first entry is taken.
func (r stationRow) offer(commodity string) (*search.MarketOffer, error) {
	if commodity == "" || len(r.Market) == 0 {
		return nil, nil
	}
	var entries []marketRow
	if err := json.Unmarshal(r.Market, &entries); err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.Commodity == commodity {
			return &search.MarketOffer{
				Commodity: e.Commodity,
				BuyPrice:  e.BuyPrice,
				SellPrice: e.SellPrice,
				Supply:    e.Supply,
				Demand:    e.Demand,
			}, nil
		}
	}
	return nil, nil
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
