package spansh

import (
	"fmt"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds what is a station search's own of sorting and of the visit
// figures: Spansh's field for each order, how its value is read from a row, and
// how the figures a query limits are read. What every sorted search shares is
// in sort.go.

// sortableStations is the list of the stations search.
var sortableStations = sortableList{kind: "stations", path: "/api/stations/sortable_fields"} // GET

// stationSortFields maps each order of a station search that is by a field of
// its own to that field. The orders by one entry of a list are not here:
// stationEntryFields holds those the order names the entry of, and
// marketSortField gives those by the query's commodity. A visit figure is an
// order too, under the same name, so this is also where a figure's field is
// looked up.
var stationSortFields = map[search.StationSort]sortField{
	search.SortDistance:                           {name: distanceField},
	search.StationSortAllegiance:                  {"allegiance", readWord},
	search.StationSortArrivalLS:                   {"distance_to_arrival", readNumber},
	search.StationSortBodyGravity:                 {"body_gravity", readNumber}, // Earth gravities
	search.StationSortBodySubtype:                 {"body_subtype", readWord},
	search.StationSortBodyType:                    {"body_type", readWord},
	search.StationSortCarrierDockingAccess:        {"carrier_docking_access", readWord},
	search.StationSortCarrierName:                 {"carrier_name", readWord},
	search.StationSortControllingFaction:          {"controlling_minor_faction", readWord},
	search.StationSortControllingFactionInfluence: {"controlling_minor_faction_influence", readPercent},
	search.StationSortControllingFactionState:     {"controlling_minor_faction_state", readWord},
	search.StationSortGovernment:                  {"government", readWord},
	search.StationSortLargePads:                   {"large_pads", readNumber},
	search.StationSortMarketUpdatedAt:             {"market_updated_at", readTime},
	search.StationSortMaterialTrader:              {"material_trader", readWord},
	search.StationSortMediumPads:                  {"medium_pads", readNumber},
	search.StationSortName:                        {"name", readWord},
	search.StationSortOutfittingUpdatedAt:         {"outfitting_updated_at", readTime},
	search.StationSortPrimaryEconomy:              {"primary_economy", readWord},
	search.StationSortRealName:                    {"real_name", readWord},
	search.StationSortSecondaryEconomy:            {"secondary_economy", readWord},
	search.StationSortShipyardUpdatedAt:           {"shipyard_updated_at", readTime},
	search.StationSortSmallPads:                   {"small_pads", readNumber},
	search.StationSortState:                       {"state", readWord},
	search.StationSortSystem:                      {"system_name", readWord},
	search.StationSortSystemControllingPower:      {"system_controlling_power", readWord},
	search.StationSortSystemPopulation:            {"system_population", readNumber},
	search.StationSortSystemPowerState:            {"system_power_state", readWord},
	search.StationSortSystemPowers:                {"system_power", readListEnd},
	search.StationSortSystemPrimaryEconomy:        {"system_primary_economy", readWord},
	search.StationSortSystemRegion:                {"system_region", readWord},
	search.StationSortSystemSecondaryEconomy:      {"system_secondary_economy", readWord},
	search.StationSortTechnologyBroker:            {"technology_broker", readWord},
	search.StationSortTrending24h:                 {"trending_24h", readNumber},
	search.StationSortType:                        {"type", readWord},
	search.StationSortUpdatedAt:                   {"updated_at", readTime},
	search.StationSortVisits12h:                   {"visits_12h", readNumber},
	search.StationSortVisits24h:                   {"visits_24h", readNumber},
	search.StationSortVisits30d:                   {"visits_30d", readNumber},
	search.StationSortVisits6h:                    {"visits_6h", readNumber},
	search.StationSortVisits7d:                    {"visits_7d", readNumber},
	search.StationSortVisitsAllTime:               {"visits_all_time", readNumber},
}

// entryField is a field Spansh sorts by one named entry of a list for: its name
// as the list of sortable fields and a sort key have it, the key of a row that
// holds the list, and the keys of an entry that hold its name and what the row
// is sorted by.
type entryField struct {
	name             string
	list             string
	entryName, value string
}

// stationEntryFields maps each order that takes a name (SortOrder.Name) to its
// field. The name is one of the order's own vocabulary
// (search.StationSort.NameVocabulary).
var stationEntryFields = map[search.StationSort]entryField{
	search.StationSortEconomyShare: {name: "economies", list: "economies", entryName: "name", value: "share"},
}

// marketSortField returns the field of an order by a figure of the query's
// commodity (search.StationSort.NeedsMarket), which depends on the side: the
// price and the quantity that marketFields pairs with it, each under a name of
// its own among the sortable fields, such as market_supply. ok is false for any
// other order and for a side marketFields lacks.
func marketSortField(by search.StationSort, side search.TradeSide) (field entryField, ok bool) {
	fields, ok := marketFields[side]
	if !ok {
		return entryField{}, false
	}
	var value string
	switch by {
	case search.SortPrice:
		value = string(fields.price)
	case search.SortQuantity:
		value = string(fields.quantity)
	default:
		return entryField{}, false
	}
	return entryField{name: "market_" + value, list: "market", entryName: "commodity", value: value}, true
}

// stationOrder is the order of one station search at Spansh.
type stationOrder struct {
	field string // Spansh's field
	entry string // the entry of a list it is sorted by; "" for a field of its own
	// value is the key of a row that holds what it was sorted by, and how it is
	// read. Its read is nil for distance and price: the domain checks those from
	// the row's own distance and offer, so no value is read for them.
	value sortField
}

// stationOrderOf returns the order of q. An order with no field, one by a
// figure of a commodity with no market part among them, is the caller's bug,
// not a contract error: Normalize lets none through.
func stationOrderOf(q search.StationQuery) (stationOrder, error) {
	by, side := q.Sort.By, search.TradeSide("")
	if q.Market != nil {
		side = q.Market.Side
	}
	if f, ok := stationSortFields[by]; ok {
		return stationOrder{field: f.name, value: f}, nil
	}
	if f, ok := stationEntryFields[by]; ok {
		return f.of(q.Sort.Name), nil
	}
	if f, ok := marketSortField(by, side); ok {
		o := f.of(q.Market.Commodity)
		if by == search.SortPrice {
			o.value = sortField{}
		}
		return o, nil
	}
	return stationOrder{}, fmt.Errorf("spansh: no field for the station order %q with the side %q; was the query normalised?", by, side)
}

// of returns the order by the entry of f named entry.
func (f entryField) of(entry string) stationOrder {
	return stationOrder{field: f.name, entry: entry, value: sortField{f.list, readEntry(f.entryName, f.value, entry)}}
}

// decodeVisits reads the visit figures of each row of data, a station search's
// answer: of figures, each one Spansh gives for the row, in their order. A
// missing key and null are no figure, never 0. A figure that is not a number is
// a *search.SourceContractError that names the row and the key. Only a query
// that limits a figure has it read, so no other search fails on one.
func decodeVisits(data []byte, figures []search.VisitFigure) ([][]search.VisitCount, error) {
	rows, err := rawRows(data)
	if err != nil {
		return nil, err
	}
	out := make([][]search.VisitCount, len(rows))
	for i, row := range rows {
		for _, f := range figures {
			key := stationSortFields[search.StationSort(f)].name
			if isNull(row[key]) {
				continue
			}
			v, err := readNumber(row[key], "")
			if err != nil {
				return nil, contractError(fmt.Sprintf("the %s of row %d does not decode, and it was limited", key, i), err)
			}
			n, _ := v.Number()
			out[i] = append(out[i], search.VisitCount{Figure: f, Value: n})
		}
	}
	return out, nil
}
