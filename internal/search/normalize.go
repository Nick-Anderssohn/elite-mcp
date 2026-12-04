package search

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Normalize applies defaults and rejects invalid input. It returns a copy and
// never changes q or the slices q holds.
//
// Defaults: the reference system's surrounding spaces are removed; an empty
// Location is LocationAny; an empty Sort is SortDistance; a Limit of 0 is
// DefaultLimit; repeated values in Services, MaterialTraders and TechBrokers
// are dropped, keeping the first. Fleet carriers and settlements stay left
// out unless the query includes them.
//
// The first problem found is returned as an *InvalidQueryError.
func (q StationQuery) Normalize() (StationQuery, error) {
	n := q

	n.ReferenceSystem = strings.TrimSpace(q.ReferenceSystem)
	if n.ReferenceSystem == "" {
		return StationQuery{}, invalid("ReferenceSystem", ProblemMissing, q.ReferenceSystem)
	}

	if err := checkRange("MaxDistanceLY", q.MaxDistanceLY); err != nil {
		return StationQuery{}, err
	}
	if err := checkRange("MaxArrivalLS", q.MaxArrivalLS); err != nil {
		return StationQuery{}, err
	}

	var err error
	if n.Services, err = uniqueInSet("Services", q.Services, AllStationServices()); err != nil {
		return StationQuery{}, err
	}
	if n.MaterialTraders, err = uniqueInSet("MaterialTraders", q.MaterialTraders, AllMaterialTraders()); err != nil {
		return StationQuery{}, err
	}
	if n.TechBrokers, err = uniqueInSet("TechBrokers", q.TechBrokers, AllTechBrokers()); err != nil {
		return StationQuery{}, err
	}

	if n.Location == "" {
		n.Location = LocationAny
	}
	if !slices.Contains(AllStationLocations(), n.Location) {
		return StationQuery{}, invalid("Location", ProblemNotInSet, string(q.Location))
	}

	if n.Sort == "" {
		n.Sort = SortDistance
	}
	if !slices.Contains(AllStationSorts(), n.Sort) {
		return StationQuery{}, invalid("Sort", ProblemNotInSet, string(q.Sort))
	}

	switch {
	case q.Limit < 0:
		return StationQuery{}, invalid("Limit", ProblemNegative, strconv.Itoa(q.Limit))
	case q.Limit > MaxLimit:
		return StationQuery{}, invalid("Limit", ProblemAboveMax, strconv.Itoa(q.Limit))
	case q.Limit == 0:
		n.Limit = DefaultLimit
	}

	if q.Page < 0 {
		return StationQuery{}, invalid("Page", ProblemNegative, strconv.Itoa(q.Page))
	}

	return n, nil
}

func invalid(field string, p Problem, value string) *InvalidQueryError {
	return &InvalidQueryError{Field: field, Problem: p, Value: value}
}

// checkRange accepts 0 (no limit) and any finite positive number.
func checkRange(field string, v float64) error {
	switch {
	case math.IsNaN(v) || math.IsInf(v, 0):
		return invalid(field, ProblemNotFinite, strconv.FormatFloat(v, 'g', -1, 64))
	case v < 0:
		return invalid(field, ProblemNegative, strconv.FormatFloat(v, 'g', -1, 64))
	}
	return nil
}

// uniqueInSet returns vs without repeats, in their first order, after
// checking each is in set. It returns nil for an empty vs.
func uniqueInSet[T ~string](field string, vs, set []T) ([]T, error) {
	var out []T
	for _, v := range vs {
		if !slices.Contains(set, v) {
			return nil, invalid(field, ProblemNotInSet, string(v))
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out, nil
}
