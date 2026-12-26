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
// Services, MaterialTraders, TechBrokers, Governments, StationTypes and
// CarrierDockingAccesses are dropped, keeping the first. Fleet carriers and settlements stay left out
// unless the query includes them. The prohibited commodity's surrounding
// spaces are removed; a blank one means any. UpdatedAfter is kept as given:
// only Service turns it into a window. The station name's surrounding spaces
// are removed; a blank one means any station and is not an error.
// StationSpellings is kept, copied, as given: only Service fills it in. So is
// the controlling faction: its surrounding spaces are removed, a blank one
// means any, and FactionSpellings is kept, copied, as given.
//
// Rejected, among the rest: a government or a station type outside its
// closed set (ProblemNotInSet, for Governments or StationTypes); a docking
// access outside AllCarrierDockingAccesses (ProblemNotInSet), and any docking
// access without IncludeFleetCarriers (ProblemNeedsFleetCarriers, with the
// first one given), both for CarrierDockingAccesses.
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
// With HomeRareGoods: a MaxAgeDays of 0 is DefaultRareGoodsMaxAgeDays.
// HomeRareGoods together with a market part, ships or modules is rejected,
// for the field HomeRareGoods: each kind of data has its own age limit. It
// has no market part, so its sort is by distance, and SortPrice is rejected
// by the rule above.
//
// A query with no market part, no HomeRareGoods, no ships and no modules
// does not use MaxAgeDays, and keeps it as given.
//
// Normalize does not set the freshness window, nor the window of
// UpdatedAfter: only Service does.
//
// The first problem found is returned as an *InvalidQueryError.
func (q StationQuery) Normalize() (StationQuery, error) {
	n := q

	n.ReferenceSystem = strings.TrimSpace(q.ReferenceSystem)
	if n.ReferenceSystem == "" {
		return StationQuery{}, invalid("ReferenceSystem", ProblemMissing, q.ReferenceSystem)
	}
	n.StationName = strings.TrimSpace(q.StationName)
	n.StationSpellings = slices.Clone(q.StationSpellings)
	n.ControllingFaction = strings.TrimSpace(q.ControllingFaction)
	n.FactionSpellings = q.FactionSpellings.clone()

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
	if n.Governments, err = uniqueInSet("Governments", q.Governments, AllGovernments()); err != nil {
		return StationQuery{}, err
	}
	if n.StationTypes, err = uniqueInSet("StationTypes", q.StationTypes, AllStationTypes()); err != nil {
		return StationQuery{}, err
	}
	if n.CarrierDockingAccesses, err = uniqueInSet("CarrierDockingAccesses", q.CarrierDockingAccesses, AllCarrierDockingAccesses()); err != nil {
		return StationQuery{}, err
	}
	if len(n.CarrierDockingAccesses) > 0 && !n.IncludeFleetCarriers {
		// It narrows the fleet carriers alone, and there are none to narrow.
		return StationQuery{}, invalid("CarrierDockingAccesses", ProblemNeedsFleetCarriers, string(n.CarrierDockingAccesses[0]))
	}
	n.ProhibitedCommodity = strings.TrimSpace(q.ProhibitedCommodity)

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
	if n.HomeRareGoods && (n.Market != nil || n.Ships != nil || n.Modules != nil) {
		// The stations rare goods come from are a market search of their
		// own, with an age limit of their own.
		return StationQuery{}, invalid("HomeRareGoods", ProblemNotInSet, strconv.FormatBool(q.HomeRareGoods))
	}
	if n.needsWindow() {
		switch {
		case q.MaxAgeDays < 0:
			return StationQuery{}, invalid("MaxAgeDays", ProblemNegative, strconv.Itoa(q.MaxAgeDays))
		case q.MaxAgeDays > MaxAgeDaysLimit:
			return StationQuery{}, invalid("MaxAgeDays", ProblemAboveMax, strconv.Itoa(q.MaxAgeDays))
		case q.MaxAgeDays == 0 && n.Market != nil:
			n.MaxAgeDays = DefaultMarketMaxAgeDays
		case q.MaxAgeDays == 0 && n.HomeRareGoods:
			n.MaxAgeDays = DefaultRareGoodsMaxAgeDays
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
	return pageSize(limit, page, DefaultLimit, MaxLimit)
}

// pageSize returns the page size for limit, def when it is 0, after checking
// limit against 0 and most and page against 0. Its errors name the fields
// Limit and Page.
func pageSize(limit, page, def, most int) (int, error) {
	switch {
	case limit < 0:
		return 0, invalid("Limit", ProblemNegative, strconv.Itoa(limit))
	case limit > most:
		return 0, invalid("Limit", ProblemAboveMax, strconv.Itoa(limit))
	case page < 0:
		return 0, invalid("Page", ProblemNegative, strconv.Itoa(page))
	case limit == 0:
		return def, nil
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

// Normalize applies defaults and rejects invalid input. It returns a copy and
// never changes q or anything q holds: Landable and every slice are copied,
// so Service may write into them.
//
// Defaults: the surrounding spaces of the reference system and of every
// subtype, material, mineral, volcanism, atmosphere and controlling Power
// name are removed; a Limit of 0 is DefaultLimit; a signal or hotspot
// filter's MinCount of 0 is DefaultMinCount. A value given twice is asked
// for once, at its first place: a repeated subtype, ring type, volcanism,
// atmosphere, system Powerplay state or controlling Power is dropped, and a
// repeated material, signal kind or mineral keeps the larger minimum. A
// repeated genus is dropped, keeping the first.
//
// Rejected: an empty reference system, subtype, material, mineral,
// volcanism, atmosphere or controlling Power; a negative, NaN or infinite
// distance, gravity or arrival limit; a share that is not a number from 0 to
// MaxMaterialPercent; a negative count; a signal kind, ring type or system
// Powerplay state outside its closed set; a genus outside AllGenera; more
// than MaxMaterials material filters, MaxHotspots hotspot filters or
// MaxGenera genera; a negative page; a limit outside 0 to MaxLimit.
//
// The first problem found is returned as an *InvalidQueryError.
func (q BodyQuery) Normalize() (BodyQuery, error) {
	n := q

	n.ReferenceSystem = strings.TrimSpace(q.ReferenceSystem)
	if n.ReferenceSystem == "" {
		return BodyQuery{}, invalid("ReferenceSystem", ProblemMissing, q.ReferenceSystem)
	}
	for _, r := range []struct {
		field string
		v     float64
	}{{"MaxDistanceLY", q.MaxDistanceLY}, {"MaxGravityG", q.MaxGravityG}, {"MaxArrivalLS", q.MaxArrivalLS}} {
		if err := checkRange(r.field, r.v); err != nil {
			return BodyQuery{}, err
		}
	}
	if q.Landable != nil {
		landable := *q.Landable
		n.Landable = &landable
	}

	var err error
	if n.Subtypes, err = uniqueNames("Subtypes", q.Subtypes); err != nil {
		return BodyQuery{}, err
	}
	if n.Materials, err = normalizeMaterials(q.Materials); err != nil {
		return BodyQuery{}, err
	}
	if n.Signals, err = normalizeSignals(q.Signals); err != nil {
		return BodyQuery{}, err
	}
	if n.Hotspots, err = normalizeHotspots(q.Hotspots); err != nil {
		return BodyQuery{}, err
	}
	if n.RingTypes, err = uniqueInSet("RingTypes", q.RingTypes, AllRingTypes()); err != nil {
		return BodyQuery{}, err
	}
	if n.Genera, err = normalizeGenera(q.Genera); err != nil {
		return BodyQuery{}, err
	}
	if n.Volcanism, err = uniqueNames("Volcanism", q.Volcanism); err != nil {
		return BodyQuery{}, err
	}
	if n.Atmospheres, err = uniqueNames("Atmospheres", q.Atmospheres); err != nil {
		return BodyQuery{}, err
	}
	if n.SystemPowerStates, err = uniqueInSet("SystemPowerStates", q.SystemPowerStates, AllPowerStates()); err != nil {
		return BodyQuery{}, err
	}
	if n.SystemControllingPowers, err = uniqueNames("SystemControllingPowers", q.SystemControllingPowers); err != nil {
		return BodyQuery{}, err
	}
	if n.Limit, err = normalizePaging(q.Limit, q.Page); err != nil {
		return BodyQuery{}, err
	}
	return n, nil
}

// Normalize applies defaults and rejects invalid input. It returns a copy and
// never changes q or anything q holds: every slice is copied, so Service may
// write into them.
//
// Defaults: the surrounding spaces of the reference system and of every
// faction state, Power and faction name, RolePower among them, are removed; a
// Limit of 0 is DefaultLimit. A value given twice is asked for once, at its
// first place. A blank ControllingFaction means any, and a blank RolePower
// none. FactionSpellings is kept, copied, as given: only Service fills it in.
//
// Rejected: a role and what it cannot be given with (see checkRole); an
// empty reference system, faction state, Power name in
// ControllingPowers or Powers, or name in FactionsPresent or FactionsAbsent; FactionsPresent and ControllingFaction
// naming more than MaxFactions different factions together, names that
// differ only in case counting once (ProblemAboveJointMax, for
// FactionsPresent); more than MaxFactionsAbsent names in FactionsAbsent
// (ProblemAboveMax, its value the number of names given); a negative, NaN
// or infinite distance; a negative population; an allegiance, security
// level, government, primary economy, Power state or station service outside
// its closed set, a government of stations alone among them
// (AllSystemGovernments); a negative page; a limit outside 0 to MaxLimit. An
// empty StationService is none.
//
// The first problem found is returned as an *InvalidQueryError.
func (q SystemQuery) Normalize() (SystemQuery, error) {
	n := q

	n.ReferenceSystem = strings.TrimSpace(q.ReferenceSystem)
	if n.ReferenceSystem == "" {
		return SystemQuery{}, invalid("ReferenceSystem", ProblemMissing, q.ReferenceSystem)
	}
	if err := checkRange("MaxDistanceLY", q.MaxDistanceLY); err != nil {
		return SystemQuery{}, err
	}
	if q.MinPopulation < 0 {
		return SystemQuery{}, invalid("MinPopulation", ProblemNegative, strconv.FormatInt(q.MinPopulation, 10))
	}

	var err error
	if n.Allegiances, err = uniqueInSet("Allegiances", q.Allegiances, AllAllegiances()); err != nil {
		return SystemQuery{}, err
	}
	if n.Securities, err = uniqueInSet("Securities", q.Securities, AllSecurities()); err != nil {
		return SystemQuery{}, err
	}
	if n.Governments, err = uniqueInSet("Governments", q.Governments, AllSystemGovernments()); err != nil {
		return SystemQuery{}, err
	}
	if n.PrimaryEconomies, err = uniqueInSet("PrimaryEconomies", q.PrimaryEconomies, AllEconomies()); err != nil {
		return SystemQuery{}, err
	}
	if n.FactionStates, err = uniqueNames("FactionStates", q.FactionStates); err != nil {
		return SystemQuery{}, err
	}
	if n.ControllingPowers, err = uniqueNames("ControllingPowers", q.ControllingPowers); err != nil {
		return SystemQuery{}, err
	}
	if n.Powers, err = uniqueNames("Powers", q.Powers); err != nil {
		return SystemQuery{}, err
	}
	if n.PowerStates, err = uniqueInSet("PowerStates", q.PowerStates, AllPowerStates()); err != nil {
		return SystemQuery{}, err
	}
	if q.StationService != "" && !slices.Contains(AllStationServices(), q.StationService) {
		return SystemQuery{}, invalid("StationService", ProblemNotInSet, string(q.StationService))
	}
	if n.FactionsPresent, err = uniqueNames("FactionsPresent", q.FactionsPresent); err != nil {
		return SystemQuery{}, err
	}
	n.ControllingFaction = strings.TrimSpace(q.ControllingFaction)
	if named := countFolded(n.FactionsPresent, n.ControllingFaction); named > MaxFactions {
		return SystemQuery{}, invalid("FactionsPresent", ProblemAboveJointMax, strconv.Itoa(named))
	}
	if len(q.FactionsAbsent) > MaxFactionsAbsent {
		return SystemQuery{}, invalid("FactionsAbsent", ProblemAboveMax, strconv.Itoa(len(q.FactionsAbsent)))
	}
	if n.FactionsAbsent, err = uniqueNames("FactionsAbsent", q.FactionsAbsent); err != nil {
		return SystemQuery{}, err
	}
	n.FactionSpellings = q.FactionSpellings.clone()
	n.RolePower = strings.TrimSpace(q.RolePower)
	if err := n.checkRole(); err != nil {
		return SystemQuery{}, err
	}
	if n.Limit, err = normalizePaging(q.Limit, q.Page); err != nil {
		return SystemQuery{}, err
	}
	return n, nil
}

// checkRole returns the first problem of n's role, n being normalised in
// every other field: a role outside AllPledgeRoles (ProblemNotInSet); a role
// with no RolePower (ProblemMissing, for RolePower); and, with
// ProblemNotWithRole and the first such value, ControllingPowers with any
// role, since the role says who controls the system; PowerStates or Powers
// with acquisition, which is the unoccupied systems that list the role's
// Power, and the source has no way to ask for two Powers both; and the
// unoccupied state with reinforcement or undermining, since a Power controls
// every such system (see SystemInfo.RoleFor). It returns nil for no role.
func (n SystemQuery) checkRole() error {
	if n.PledgeRole == "" {
		return nil
	}
	if !slices.Contains(AllPledgeRoles(), n.PledgeRole) {
		return invalid("PledgeRole", ProblemNotInSet, string(n.PledgeRole))
	}
	if n.RolePower == "" {
		return invalid("RolePower", ProblemMissing, n.RolePower)
	}
	if len(n.ControllingPowers) > 0 {
		return invalid("ControllingPowers", ProblemNotWithRole, n.ControllingPowers[0])
	}
	if n.PledgeRole == RoleAcquisition {
		if len(n.PowerStates) > 0 {
			return invalid("PowerStates", ProblemNotWithRole, string(n.PowerStates[0]))
		}
		if len(n.Powers) > 0 {
			return invalid("Powers", ProblemNotWithRole, n.Powers[0])
		}
		return nil
	}
	if slices.Contains(n.PowerStates, PowerStateUnoccupied) {
		return invalid("PowerStates", ProblemNotWithRole, string(PowerStateUnoccupied))
	}
	return nil
}

// countFolded returns how many different names lists hold together, names
// that differ only in case counting once and an empty name not at all.
func countFolded(lists []string, more ...string) int {
	var seen []string
	for _, name := range slices.Concat(lists, more) {
		folded := strings.ToLower(name)
		if folded != "" && !slices.Contains(seen, folded) {
			seen = append(seen, folded)
		}
	}
	return len(seen)
}

// Normalize applies defaults and rejects invalid input. It returns a copy and
// never changes q or anything q holds: Kinds is copied.
//
// Defaults: the reference system's surrounding spaces are removed; a Limit of
// 0 is DefaultLimit. A kind given twice is asked for once, at its first
// place.
//
// Rejected: an empty reference system; a negative, NaN or infinite distance
// or arrival limit; a kind outside AllStarKinds; a negative page; a limit
// outside 0 to MaxLimit.
//
// The first problem found is returned as an *InvalidQueryError.
func (q StarQuery) Normalize() (StarQuery, error) {
	n := q

	n.ReferenceSystem = strings.TrimSpace(q.ReferenceSystem)
	if n.ReferenceSystem == "" {
		return StarQuery{}, invalid("ReferenceSystem", ProblemMissing, q.ReferenceSystem)
	}
	if err := checkRange("MaxDistanceLY", q.MaxDistanceLY); err != nil {
		return StarQuery{}, err
	}
	if err := checkRange("MaxArrivalLS", q.MaxArrivalLS); err != nil {
		return StarQuery{}, err
	}

	var err error
	if n.Kinds, err = uniqueInSet("Kinds", q.Kinds, AllStarKinds()); err != nil {
		return StarQuery{}, err
	}
	if n.Limit, err = normalizePaging(q.Limit, q.Page); err != nil {
		return StarQuery{}, err
	}
	return n, nil
}

// Normalize applies defaults and rejects invalid input. It returns a copy and
// never changes q.
//
// Defaults: both names' surrounding spaces are removed. A JumpRangeLY of 0
// means no range was given and stays 0.
//
// Rejected: an empty From or To; a negative, NaN or infinite jump range; a
// jump range above 0 and below MinJumpRangeLY.
//
// The first problem found is returned as an *InvalidQueryError naming From,
// To or JumpRangeLY.
func (q DistanceQuery) Normalize() (DistanceQuery, error) {
	n := q

	n.From = strings.TrimSpace(q.From)
	if n.From == "" {
		return DistanceQuery{}, invalid("From", ProblemMissing, q.From)
	}
	n.To = strings.TrimSpace(q.To)
	if n.To == "" {
		return DistanceQuery{}, invalid("To", ProblemMissing, q.To)
	}
	if err := checkRange("JumpRangeLY", q.JumpRangeLY); err != nil {
		return DistanceQuery{}, err
	}
	if q.JumpRangeLY > 0 && q.JumpRangeLY < MinJumpRangeLY {
		return DistanceQuery{}, invalid("JumpRangeLY", ProblemBelowMin, floatText(q.JumpRangeLY))
	}
	return n, nil
}

// normalizeMaterials returns a normalised copy of fs, nil for none. Its
// errors name the fields Materials, Materials.Name and Materials.MinPercent.
func normalizeMaterials(fs []MaterialFilter) ([]MaterialFilter, error) {
	if len(fs) > MaxMaterials {
		return nil, invalid("Materials", ProblemAboveMax, strconv.Itoa(len(fs)))
	}
	var out []MaterialFilter
	for _, f := range fs {
		m := MaterialFilter{Name: strings.TrimSpace(f.Name), MinPercent: f.MinPercent}
		if m.Name == "" {
			return nil, invalid("Materials.Name", ProblemMissing, f.Name)
		}
		if err := checkRange("Materials.MinPercent", f.MinPercent); err != nil {
			return nil, err
		}
		if f.MinPercent > MaxMaterialPercent {
			return nil, invalid("Materials.MinPercent", ProblemAboveMax, floatText(f.MinPercent))
		}
		out = append(out, m)
	}
	return mergeMaterials(out), nil
}

// normalizeGenera returns a normalised copy of gs, nil for none: each genus
// once, at its first place. Its errors name the field Genera.
func normalizeGenera(gs []Genus) ([]Genus, error) {
	if len(gs) > MaxGenera {
		return nil, invalid("Genera", ProblemAboveMax, strconv.Itoa(len(gs)))
	}
	return uniqueInSet("Genera", gs, AllGenera())
}

// normalizeSignals returns a normalised copy of fs, nil for none. Its errors
// name the fields Signals.Kind and Signals.MinCount.
func normalizeSignals(fs []SignalFilter) ([]SignalFilter, error) {
	var out []SignalFilter
	for _, f := range fs {
		switch {
		case f.Kind == "":
			return nil, invalid("Signals.Kind", ProblemMissing, "")
		case !slices.Contains(AllBodySignals(), f.Kind):
			return nil, invalid("Signals.Kind", ProblemNotInSet, string(f.Kind))
		}
		count, err := minCount("Signals.MinCount", f.MinCount)
		if err != nil {
			return nil, err
		}
		out = append(out, SignalFilter{Kind: f.Kind, MinCount: count})
	}
	return mergeRepeats(out, func(f SignalFilter) BodySignal { return f.Kind },
		func(a, b SignalFilter) SignalFilter { a.MinCount = max(a.MinCount, b.MinCount); return a }), nil
}

// normalizeHotspots returns a normalised copy of fs, nil for none. Its
// errors name the fields Hotspots, Hotspots.Mineral and Hotspots.MinCount.
func normalizeHotspots(fs []HotspotFilter) ([]HotspotFilter, error) {
	if len(fs) > MaxHotspots {
		return nil, invalid("Hotspots", ProblemAboveMax, strconv.Itoa(len(fs)))
	}
	var out []HotspotFilter
	for _, f := range fs {
		h := HotspotFilter{Mineral: strings.TrimSpace(f.Mineral)}
		if h.Mineral == "" {
			return nil, invalid("Hotspots.Mineral", ProblemMissing, f.Mineral)
		}
		var err error
		if h.MinCount, err = minCount("Hotspots.MinCount", f.MinCount); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return mergeHotspots(out), nil
}

// minCount returns count, or DefaultMinCount when it is 0. A negative count
// is an error naming field.
func minCount(field string, count int) (int, error) {
	switch {
	case count < 0:
		return 0, invalid(field, ProblemNegative, strconv.Itoa(count))
	case count == 0:
		return DefaultMinCount, nil
	}
	return count, nil
}

// mergeMaterials returns fs with one filter for each material name, keeping
// the larger minimum share.
func mergeMaterials(fs []MaterialFilter) []MaterialFilter {
	return mergeRepeats(fs, func(f MaterialFilter) string { return f.Name },
		func(a, b MaterialFilter) MaterialFilter { a.MinPercent = max(a.MinPercent, b.MinPercent); return a })
}

// mergeHotspots returns fs with one filter for each mineral, keeping the
// larger minimum count.
func mergeHotspots(fs []HotspotFilter) []HotspotFilter {
	return mergeRepeats(fs, func(f HotspotFilter) string { return f.Mineral },
		func(a, b HotspotFilter) HotspotFilter { a.MinCount = max(a.MinCount, b.MinCount); return a })
}

// mergeRepeats returns fs with one filter for each key, at the key's first
// place, in a new slice; nil for none. A key met again keeps the filter
// stricter makes of the two.
func mergeRepeats[T any, K comparable](fs []T, key func(T) K, stricter func(a, b T) T) []T {
	var out []T
	for _, f := range fs {
		if i := slices.IndexFunc(out, func(g T) bool { return key(g) == key(f) }); i >= 0 {
			out[i] = stricter(out[i], f)
			continue
		}
		out = append(out, f)
	}
	return out
}

func invalid(field string, p Problem, value string) *InvalidQueryError {
	return &InvalidQueryError{Field: field, Problem: p, Value: value}
}

// checkRange accepts 0 (no limit) and any finite positive number.
func checkRange(field string, v float64) error {
	switch {
	case math.IsNaN(v) || math.IsInf(v, 0):
		return invalid(field, ProblemNotFinite, floatText(v))
	case v < 0:
		return invalid(field, ProblemNegative, floatText(v))
	}
	return nil
}

// floatText is a number as an InvalidQueryError's Value holds it.
func floatText(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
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
