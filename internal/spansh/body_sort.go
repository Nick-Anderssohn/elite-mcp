package spansh

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds what is a body and a star search's own of sorting: Spansh's
// field for each order and how its value is read from a body record. The two
// are searches over one kind of record, so they share the table, the list of
// sortable fields and the reading; which orders each offers is the domain's
// list of that search. What every sorted search shares is in sort.go.

// sortableBodies is the list of the bodies search, which a star search is too.
var sortableBodies = sortableList{kind: "bodies", path: "/api/bodies/sortable_fields"} // GET

// valueReader reads what a row was sorted by from a key of the row that is
// there and not null.
type valueReader = func(raw json.RawMessage, d search.SortDirection) (search.SortValue, error)

// bodyField is what one order of a body record is at Spansh: the field, as the
// list of sortable fields and a sort key have it, the key of a row that holds
// what the row was sorted by, and how that key is read, for an order that takes
// a name for the entry so named. read is nil for distance alone.
type bodyField struct {
	name, key string
	read      func(entry string) valueReader
}

// ownField is the order by a field that is a key of the row itself.
func ownField(name string, read valueReader) bodyField {
	return bodyField{name: name, key: name, read: func(string) valueReader { return read }}
}

// bodySortFields maps each order of a body record to Spansh's field. It is
// keyed by the body search's orders; an order of a star search is the one of
// the same name (see recordSort).
var bodySortFields = map[search.BodyOrder]bodyField{
	search.BodyOrderDistance:               {name: distanceField, key: distanceField},
	search.BodyOrderAge:                    ownField("age", readNumber), // million years
	search.BodyOrderArgOfPeriapsis:         ownField("arg_of_periapsis", readNumber),
	search.BodyOrderArrival:                ownField("distance_to_arrival", readNumber),
	search.BodyOrderAscendingNode:          ownField("ascending_node", readNumber),
	search.BodyOrderAtmosphere:             ownField("atmosphere", readWord),
	search.BodyOrderAtmospherePercent:      {"atmosphere_composition", "atmosphere_composition", readShareOf},
	search.BodyOrderAxisTilt:               ownField("axis_tilt", readRadians), // the one angle Spansh gives in radians
	search.BodyOrderBeltInnerRadius:        {"belts_inner_radius", "belts", readRadius("inner_radius")},
	search.BodyOrderBeltOuterRadius:        {"belts_outer_radius", "belts", readRadius("outer_radius")},
	search.BodyOrderEarthMasses:            ownField("earth_masses", readNumber),
	search.BodyOrderEstimatedMappingValue:  ownField("estimated_mapping_value", readNumber),
	search.BodyOrderEstimatedScanValue:     ownField("estimated_scan_value", readNumber),
	search.BodyOrderGravity:                ownField("gravity", readNumber),
	search.BodyOrderLandmarkValue:          ownField("landmark_value", readNumber),
	search.BodyOrderLuminosityClass:        ownField("luminosity_class", readWord),
	search.BodyOrderMaterialPercent:        {"materials", "materials", readShareOf},
	search.BodyOrderMeanAnomaly:            ownField("mean_anomaly", readNumber),
	search.BodyOrderName:                   ownField("name", readWord),
	search.BodyOrderOrbitalEccentricity:    ownField("orbital_eccentricity", readNumber),
	search.BodyOrderOrbitalInclination:     ownField("orbital_inclination", readNumber),
	search.BodyOrderOrbitalPeriod:          ownField("orbital_period", readNumber),
	search.BodyOrderOrbitalSynchronicity:   ownField("orbital_synchronicity", readNumber),
	search.BodyOrderRadius:                 ownField("radius", readNumber), // kilometres, unlike a ring's
	search.BodyOrderReserveLevel:           ownField("reserve_level", readWord),
	search.BodyOrderRingHotspots:           {"ring_signal", "rings", readRingCountOf},
	search.BodyOrderRingInnerRadius:        {"rings_inner_radius", "rings", readRadius("inner_radius")},
	search.BodyOrderRingOuterRadius:        {"rings_outer_radius", "rings", readRadius("outer_radius")},
	search.BodyOrderRotationalPeriod:       ownField("rotational_period", readNumber),
	search.BodyOrderSemiMajorAxis:          ownField("semi_major_axis", readNumber),
	search.BodyOrderSignalCount:            ownField("signal_count", readNumber),
	search.BodyOrderSignalsOfKind:          {"signal", "signals", readCountOf}, // the filter and the value list are signals
	search.BodyOrderSignalsUpdatedAt:       ownField("signals_updated_at", readTime),
	search.BodyOrderSolarMasses:            ownField("solar_masses", readNumber),
	search.BodyOrderSolarRadius:            ownField("solar_radius", readNumber),
	search.BodyOrderSolidPercent:           {"solid_composition", "solid_composition", readShareOf},
	search.BodyOrderSpectralClass:          ownField("spectral_class", readWord),
	search.BodyOrderSubtype:                ownField("subtype", readWord),
	search.BodyOrderSurfacePressure:        ownField("surface_pressure", readNumber),
	search.BodyOrderSurfaceTemperature:     ownField("surface_temperature", readNumber),
	search.BodyOrderSystem:                 ownField("system_name", readWord),
	search.BodyOrderSystemControllingPower: ownField("system_controlling_power", readWord),
	search.BodyOrderSystemPowerState:       ownField("system_power_state", readWord),
	search.BodyOrderSystemRegion:           ownField("system_region", readWord),
	search.BodyOrderSystemX:                ownField("system_x", readNumber),
	search.BodyOrderSystemY:                ownField("system_y", readNumber),
	search.BodyOrderSystemZ:                ownField("system_z", readNumber),
	search.BodyOrderTerraformingState:      ownField("terraforming_state", readWord),
	search.BodyOrderType:                   ownField("type", readWord),
	search.BodyOrderUpdatedAt:              ownField("updated_at", readTime),
	search.BodyOrderVolcanism:              ownField("volcanism_type", readWord),
}

// bodySort is an order of a body record.
type bodySort = search.SortOrder[search.BodyOrder]

// recordSort returns o, the order of a star search, as the order of a body
// record: each order of a star search has the name of the body search's for the
// same field.
func recordSort(o search.SortOrder[search.StarOrder]) bodySort {
	return bodySort{By: search.BodyOrder(o.By), Direction: o.Direction, Name: o.Name}
}

// bodyOrderOf returns the order o at Spansh. An order with no field is the
// caller's bug, not a contract error: Normalize lets none through.
func bodyOrderOf(o bodySort) (spanshOrder, error) {
	f, ok := bodySortFields[o.By]
	if !ok {
		return spanshOrder{}, fmt.Errorf("spansh: no field for the body order %q; was the query normalised?", o.By)
	}
	order := spanshOrder{field: f.name, entry: o.Name, value: sortField{name: f.key}}
	if f.read != nil {
		order.value.read = f.read(o.Name)
	}
	return order, nil
}

// bodySortKeys returns the sort keys of a body or a star search in the order o
// (see sortKeys). The name an order takes is checked against its vocabulary
// first, so none Spansh does not list is sent.
func (c *Client) bodySortKeys(ctx context.Context, o bodySort) ([]sortKey, error) {
	order, err := bodyOrderOf(o)
	if err != nil {
		return nil, err
	}
	if err := c.sortNameListed(ctx, o.By.NameVocabulary(), o.Name); err != nil {
		return nil, err
	}
	return c.sortKeys(ctx, sortableBodies, string(o.By), order.field, order.entry, o.Direction)
}

// decodeBodySortValues reads what each row of data, the answer of a body or a
// star search in the order o, was sorted by (see decodeSortValues); nil by
// distance, which no value is read for.
//
// It is read before the rows are decoded into the domain's: an answer whose
// very sort key has another shape then says which row and which key.
func decodeBodySortValues(data []byte, o bodySort) ([]search.SortValue, error) {
	order, err := bodyOrderOf(o)
	if err != nil || order.value.read == nil {
		return nil, err
	}
	return decodeSortValues(data, order.value, o.Direction)
}

// The ways a key of a body record alone is read.

// readRadians reads an angle in radians as degrees.
func readRadians(raw json.RawMessage, _ search.SortDirection) (search.SortValue, error) {
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return search.SortValue{}, err
	}
	return search.SortNumber(v * 180 / math.Pi), nil
}

// readShareOf reads the share of the entry named entry of a list such as
// materials, {"name": "Iron", "share": 20.14}, in percent, and readCountOf the
// count of one of a list such as signals, {"name": "Biological", "count": 3}.
func readShareOf(entry string) valueReader { return readEntryEnd("share", entry) }
func readCountOf(entry string) valueReader { return readEntryEnd("count", entry) }

// readEntryEnd returns the way to read the number under the key value of the
// entry named entry (see entryNumbers and numberEnd).
func readEntryEnd(value, entry string) valueReader {
	return func(raw json.RawMessage, d search.SortDirection) (search.SortValue, error) {
		numbers, err := entryNumbers(raw, value, entry)
		return numberEnd(numbers, d), err
	}
}

// readRingCountOf returns the way to read, from the rings of a row, how many
// hotspots of the mineral entry one ring has. A ring without the mineral, or
// with no signals at all, does not count.
func readRingCountOf(entry string) valueReader {
	return func(raw json.RawMessage, d search.SortDirection) (search.SortValue, error) {
		var rings []struct {
			Signals json.RawMessage `json:"signals"`
		}
		if err := json.Unmarshal(raw, &rings); err != nil {
			return search.SortValue{}, err
		}
		var counts []float64
		for _, r := range rings {
			if isNull(r.Signals) {
				continue
			}
			numbers, err := entryNumbers(r.Signals, "count", entry)
			if err != nil {
				return search.SortValue{}, err
			}
			counts = append(counts, numbers...)
		}
		return numberEnd(counts, d), nil
	}
}

// readRadius returns the way to read a radius, inner_radius or outer_radius, of
// the rings or the belts of a row. Spansh gives it in metres, and it is read as
// kilometres. An entry without it does not count.
func readRadius(key string) func(string) valueReader {
	read := func(raw json.RawMessage, d search.SortDirection) (search.SortValue, error) {
		var entries []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entries); err != nil {
			return search.SortValue{}, err
		}
		var radii []float64
		for _, e := range entries {
			if isNull(e[key]) {
				continue
			}
			var metres float64
			if err := json.Unmarshal(e[key], &metres); err != nil {
				return search.SortValue{}, err
			}
			radii = append(radii, metres/1000)
		}
		return numberEnd(radii, d), nil
	}
	return func(string) valueReader { return read }
}

// entryNumbers returns, from raw, a list of entries each with a name, the
// number under the key value of every entry named entry. An entry without that
// number does not count.
func entryNumbers(raw json.RawMessage, value, entry string) ([]float64, error) {
	var list []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	var numbers []float64
	for _, e := range list {
		var name string
		if isNull(e["name"]) {
			continue
		}
		if err := json.Unmarshal(e["name"], &name); err != nil {
			return nil, err
		}
		if name != entry || isNull(e[value]) {
			continue
		}
		var v float64
		if err := json.Unmarshal(e[value], &v); err != nil {
			return nil, err
		}
		numbers = append(numbers, v)
	}
	return numbers, nil
}

// numberEnd returns the number Spansh sorts a row with several by: the lowest
// when ascending and the highest when descending. None is no value.
func numberEnd(numbers []float64, d search.SortDirection) search.SortValue {
	switch {
	case len(numbers) == 0:
		return search.SortValue{}
	case d == search.SortDescending:
		return search.SortNumber(slices.Max(numbers))
	}
	return search.SortNumber(slices.Min(numbers))
}
