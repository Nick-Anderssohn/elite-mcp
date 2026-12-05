package spansh

import (
	"encoding/json"
	"time"
)

// Spansh ignores a filter whose shape it does not understand and answers 200
// with the unfiltered list, so a wrong shape never shows up as an error. Each
// kind of filter therefore has one type here, with unexported fields and its
// own MarshalJSON, and one builder. Nothing else can produce a filter, and
// none of these can be written in any shape but the verified one. A range,
// in particular, always carries its comparison: without it Spansh reads the
// two values as an exact-value match.

// rangeComparison is the comparison every range carries.
const rangeComparison = "<=>"

// distanceFilter is the distance from the reference system:
// {"min": 0, "max": N}.
type distanceFilter struct{ max float64 }

// distanceUpTo builds a distance filter from 0 to max light years.
func distanceUpTo(max float64) *distanceFilter { return &distanceFilter{max: max} }

func (f distanceFilter) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Min float64 `json:"min"`
		Max float64 `json:"max"`
	}{0, f.max})
}

// groupFilter matches any of a list of strings: {"value": [...]}.
type groupFilter struct{ values []string }

// anyOf builds a group filter matching any of values.
func anyOf(values ...string) *groupFilter {
	return &groupFilter{values: append([]string{}, values...)}
}

func (f groupFilter) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Value []string `json:"value"`
	}{nonNil(f.values)})
}

// boolFilter matches a true or false field: {"value": true}.
type boolFilter struct{ value bool }

// flagIs builds a boolean filter.
func flagIs(v bool) *boolFilter { return &boolFilter{value: v} }

func (f boolFilter) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Value bool `json:"value"`
	}{f.value})
}

// rangeBound is what a range's bounds can be: numbers, or times.
type rangeBound interface{ float64 | rangeTime }

// rangeTime is a time as a range bound. It is written in UTC to the second,
// as Spansh writes every timestamp: "2006-01-02T15:04:05Z".
type rangeTime time.Time

// spanshTimeLayout is how Spansh writes a time.
const spanshTimeLayout = "2006-01-02T15:04:05Z"

func (t rangeTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(t).UTC().Format(spanshTimeLayout))
}

// rangeFilter matches a number or a time between two bounds, inclusive:
// {"comparison": "<=>", "value": [min, max]}. It is the one range there is,
// for numbers and times alike, and it always carries its comparison.
type rangeFilter[T rangeBound] struct{ min, max T }

// between builds a range from min to max.
func between[T rangeBound](min, max T) *rangeFilter[T] {
	return &rangeFilter[T]{min: min, max: max}
}

func (f rangeFilter[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Comparison string `json:"comparison"`
		Value      [2]T   `json:"value"`
	}{rangeComparison, [2]T{f.min, f.max}})
}

// namedEntry is one entry of a combined field such as services:
// {"name": {"value": [...]}}. Two entries in one list must both match; two
// values in one entry match either.
type namedEntry struct{ name groupFilter }

// eachRequired builds a combined-field list with one entry per name, so a
// station must match every one.
func eachRequired(names ...string) []namedEntry {
	entries := make([]namedEntry, len(names))
	for i, n := range names {
		entries[i] = namedEntry{name: groupFilter{values: []string{n}}}
	}
	return entries
}

func (e namedEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Name groupFilter `json:"name"`
	}{e.name})
}

// sortKey is one sort key: {"<field>": {"direction": "asc"}}.
type sortKey struct{ field, direction string }

func (k sortKey) MarshalJSON() ([]byte, error) {
	field, err := json.Marshal(k.field)
	if err != nil {
		return nil, err
	}
	dir, err := json.Marshal(struct {
		Direction string `json:"direction"`
	}{k.direction})
	if err != nil {
		return nil, err
	}
	out := append([]byte{'{'}, field...)
	out = append(out, ':')
	out = append(out, dir...)
	return append(out, '}'), nil
}

// stationFilters is the filters object of a station search. Each field is
// one row of the filter table and can only hold the filter its builder
// makes. A nil filter is left out.
type stationFilters struct {
	Distance          *distanceFilter       `json:"distance,omitempty"`
	Services          []namedEntry          `json:"services,omitempty"`
	MaterialTrader    *groupFilter          `json:"material_trader,omitempty"`
	TechnologyBroker  *groupFilter          `json:"technology_broker,omitempty"`
	HasLargePad       *boolFilter           `json:"has_large_pad,omitempty"`
	DistanceToArrival *rangeFilter[float64] `json:"distance_to_arrival,omitempty"`
	IsPlanetary       *boolFilter           `json:"is_planetary,omitempty"`
	Type              *groupFilter          `json:"type"`
}

// stationSearch is the body of a station search request.
type stationSearch struct {
	Filters         stationFilters `json:"filters"`
	Sort            []sortKey      `json:"sort"`
	Size            int            `json:"size"`
	Page            int            `json:"page"`
	ReferenceSystem string         `json:"reference_system"`
}

// nonNil returns s, or an empty slice when s is nil, so it is written as []
// and never as null.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
