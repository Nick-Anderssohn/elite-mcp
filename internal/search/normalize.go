package search

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Normalize applies defaults and rejects invalid input. It returns a copy and
// never changes q or the slices and market part q holds.
//
// Defaults: the reference system's surrounding spaces are removed; an empty
// Location is LocationAny; an empty Sort is SortPrice with a market part and
// SortDistance without one; a Limit of 0 is DefaultLimit; repeated values in
// Services, MaterialTraders and TechBrokers are dropped, keeping the first.
// Fleet carriers and settlements stay left out unless the query includes
// them.
//
// With a market part: the commodity's surrounding spaces are removed; a
// MinQuantity of 0 is the side's DefaultMinQuantity; a MaxAgeDays of 0 is
// DefaultMarketMaxAgeDays. Without one, SortPrice is rejected, because there
// is no price to sort by.
//
// With ships or modules: each name's surrounding spaces are removed; repeats
// are dropped, keeping the first; a MaxAgeDays of 0 is
// DefaultShipsAndModulesMaxAgeDays. More than MaxShips ships or MaxModules
// module filters, an empty name, a class outside MinModuleClass to
// MaxModuleClass and a rating outside AllModuleRatings are rejected. So is a
// market part together with ships or modules: each kind of data has its own
// age limit. Ships and Modules are copied, so Service may write into them.
//
// A query with no market part, no ships and no modules does not use
// MaxAgeDays, and keeps it as given.
//
// Normalize does not set the freshness window: only Service does.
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

	if q.Market != nil {
		m, err := q.Market.normalize()
		if err != nil {
			return StationQuery{}, err
		}
		n.Market = &m
	}
	if n.Ships, err = normalizeShips(q.Ships); err != nil {
		return StationQuery{}, err
	}
	if n.Modules, err = normalizeModules(q.Modules); err != nil {
		return StationQuery{}, err
	}
	if n.Market != nil && (n.Ships != nil || n.Modules != nil) {
		// Market data and shipyard or outfitting data have age limits of
		// their own, and no tool asks for both.
		return StationQuery{}, invalid("Market", ProblemNotInSet, q.Market.Commodity)
	}
	if n.needsWindow() {
		switch {
		case q.MaxAgeDays < 0:
			return StationQuery{}, invalid("MaxAgeDays", ProblemNegative, strconv.Itoa(q.MaxAgeDays))
		case q.MaxAgeDays > MaxAgeDaysLimit:
			return StationQuery{}, invalid("MaxAgeDays", ProblemAboveMax, strconv.Itoa(q.MaxAgeDays))
		case q.MaxAgeDays == 0 && n.Market != nil:
			n.MaxAgeDays = DefaultMarketMaxAgeDays
		case q.MaxAgeDays == 0:
			n.MaxAgeDays = DefaultShipsAndModulesMaxAgeDays
		}
	}

	if n.Sort == "" {
		n.Sort = SortDistance
		if n.Market != nil {
			n.Sort = SortPrice
		}
	}
	if !slices.Contains(AllStationSorts(), n.Sort) || (n.Sort == SortPrice && n.Market == nil) {
		return StationQuery{}, invalid("Sort", ProblemNotInSet, string(q.Sort))
	}

	if n.Limit, err = normalizePaging(q.Limit, q.Page); err != nil {
		return StationQuery{}, err
	}
	return n, nil
}

// normalizePaging returns the page size for limit, DefaultLimit when it is
// 0, after checking limit and page. Its errors name the fields Limit and
// Page.
func normalizePaging(limit, page int) (int, error) {
	switch {
	case limit < 0:
		return 0, invalid("Limit", ProblemNegative, strconv.Itoa(limit))
	case limit > MaxLimit:
		return 0, invalid("Limit", ProblemAboveMax, strconv.Itoa(limit))
	case page < 0:
		return 0, invalid("Page", ProblemNegative, strconv.Itoa(page))
	case limit == 0:
		return DefaultLimit, nil
	}
	return limit, nil
}

// normalize returns a normalised copy of m. Its errors name the fields by
// their own Go names: Commodity, Side and MinQuantity.
func (m MarketFilter) normalize() (MarketFilter, error) {
	n := m
	n.Commodity = strings.TrimSpace(m.Commodity)
	if n.Commodity == "" {
		return MarketFilter{}, invalid("Commodity", ProblemMissing, m.Commodity)
	}
	switch {
	case m.Side == "":
		return MarketFilter{}, invalid("Side", ProblemMissing, "")
	case !slices.Contains(AllTradeSides(), m.Side):
		return MarketFilter{}, invalid("Side", ProblemNotInSet, string(m.Side))
	}
	switch {
	case m.MinQuantity < 0:
		return MarketFilter{}, invalid("MinQuantity", ProblemNegative, strconv.Itoa(m.MinQuantity))
	case m.MinQuantity == 0:
		n.MinQuantity = m.Side.DefaultMinQuantity()
	}
	return n, nil
}

// normalizeShips returns ships with each name's surrounding spaces removed
// and repeats dropped, keeping the first, in a new slice. It returns nil for
// no ships. Its errors name the field Ships.
func normalizeShips(ships []string) ([]string, error) {
	if len(ships) > MaxShips {
		return nil, invalid("Ships", ProblemAboveMax, strconv.Itoa(len(ships)))
	}
	return uniqueNames("Ships", ships)
}

// uniqueNames returns names with each one's surrounding spaces removed and
// repeats dropped, keeping the first, in a new slice. It returns nil for no
// names. An empty name is an error naming field.
func uniqueNames(field string, names []string) ([]string, error) {
	var out []string
	for _, s := range names {
		name := strings.TrimSpace(s)
		if name == "" {
			return nil, invalid(field, ProblemMissing, s)
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out, nil
}

// normalizeModules returns modules with each name's surrounding spaces
// removed and repeats dropped, keeping the first, in a new slice that shares
// nothing with modules. It returns nil for no modules. Its errors name the
// fields Modules, Modules.Name, Modules.Class and Modules.Rating.
func normalizeModules(modules []ModuleFilter) ([]ModuleFilter, error) {
	if len(modules) > MaxModules {
		return nil, invalid("Modules", ProblemAboveMax, strconv.Itoa(len(modules)))
	}
	var out []ModuleFilter
	for _, m := range modules {
		f := ModuleFilter{Name: strings.TrimSpace(m.Name), Rating: m.Rating}
		if f.Name == "" {
			return nil, invalid("Modules.Name", ProblemMissing, m.Name)
		}
		if m.Class != nil {
			class := *m.Class
			switch {
			case class < MinModuleClass:
				return nil, invalid("Modules.Class", ProblemNegative, strconv.Itoa(class))
			case class > MaxModuleClass:
				return nil, invalid("Modules.Class", ProblemAboveMax, strconv.Itoa(class))
			}
			f.Class = &class
		}
		if f.Rating != "" && !slices.Contains(AllModuleRatings(), f.Rating) {
			return nil, invalid("Modules.Rating", ProblemNotInSet, string(m.Rating))
		}
		if !slices.ContainsFunc(out, f.same) {
			out = append(out, f)
		}
	}
	return out, nil
}

// same reports whether f and g ask for the same thing.
func (f ModuleFilter) same(g ModuleFilter) bool {
	sameClass := (f.Class == nil) == (g.Class == nil) && (f.Class == nil || *f.Class == *g.Class)
	return f.Name == g.Name && sameClass && f.Rating == g.Rating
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
