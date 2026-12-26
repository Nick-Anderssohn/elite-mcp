package spansh

import (
	"encoding/json"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// Spansh ignores a filter whose shape it does not understand and answers 200
// with the unfiltered list, so a wrong shape never shows up as an error. Each
// kind of filter therefore has one type here, with unexported fields and its
// own MarshalJSON, and one builder. Nothing else can produce a filter, and
// none of these can be written in any shape but the verified one. A range,
// in particular, always carries its comparison: without it Spansh reads the
// two values as an exact-value match.
//
// There is no filter for something that must be absent. Spansh has none for
// a minor faction, and of the shapes tried, five were read as "is present"
// or "controls", the opposite, with HTTP 200. search.Service never hands
// the adapter an absent faction and leaves such systems out itself; no
// builder here writes a not, an exclude, a comparison other than <=> or a
// value that starts with "!" (TestNoGoldenRequestAsksForAbsence).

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

// groupFilter matches any of a list of strings: {"value": [...]}. Each value
// is matched exactly, capitals included: ["sol"] finds nothing in Sol.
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

// moduleEntry is one entry of the modules filter:
// {"name": {"value": ["<name>"]}, "class": {"value": [<number>]},
// "rating": {"value": ["<letter>"]}}. Class and rating are written only when
// given, and inside the one entry, so that both must match the same module.
// The class is a number, as in Spansh's records. Two entries in one list
// must both match.
type moduleEntry struct {
	name     string
	class    int
	hasClass bool
	rating   string // "" for any rating
}

// sellsModule builds a modules-filter entry for name, with class when it is
// not nil and rating when it is not "". The class is copied.
func sellsModule(name string, class *int, rating string) moduleEntry {
	e := moduleEntry{name: name, rating: rating}
	if class != nil {
		e.class, e.hasClass = *class, true
	}
	return e
}

func (e moduleEntry) MarshalJSON() ([]byte, error) {
	type numbers struct {
		Value []int `json:"value"`
	}
	entry := struct {
		Name   groupFilter  `json:"name"`
		Class  *numbers     `json:"class,omitempty"`
		Rating *groupFilter `json:"rating,omitempty"`
	}{Name: groupFilter{values: []string{e.name}}}
	if e.hasClass {
		entry.Class = &numbers{Value: []int{e.class}}
	}
	if e.rating != "" {
		entry.Rating = anyOf(e.rating)
	}
	return json.Marshal(entry)
}

// quantityField is the part of a market entry that holds a quantity range.
type quantityField string

// The quantity fields of a market entry.
const (
	quantitySupply quantityField = "supply" // units the station has to sell
	quantityDemand quantityField = "demand" // units the station will buy
)

// quantityCeiling is the top of every quantity range: more than any station
// trades, so a range up to it has no upper limit in practice.
const quantityCeiling = 999999999

// marketEntry is one entry of the market filter:
// {"name": "<commodity>", "supply": {range}}, or the same with "demand".
// The commodity is a plain string here, unlike a services entry's name.
type marketEntry struct {
	commodity string
	field     quantityField
	quantity  rangeFilter[float64]
}

// tradesAtLeast builds a market filter with one entry: a station must list
// commodity with at least min units in field. Two entries would mean both
// commodities, at the same station.
func tradesAtLeast(commodity string, field quantityField, min int) []marketEntry {
	return []marketEntry{{commodity: commodity, field: field, quantity: *between(float64(min), quantityCeiling)}}
}

func (e marketEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"name": e.commodity, string(e.field): e.quantity})
}

// homeRareGoodEntry is the one entry of the marketplace filter, the
// combined field Spansh lists beside market:
// {"is_home_station": {"value": true}, "is_rare": {"value": true}}. A
// station matches when its market lists a commodity marked as a rare good
// that comes from that station. It holds both marks in one entry, the one
// shape verified, and has nothing to set: neither mark is ever sent as false,
// because Spansh leaves both keys out of an ordinary entry, and a boolean
// filter on false does not match an absent key. The filter of a named
// commodity stays market, in its own shape (marketEntry).
type homeRareGoodEntry struct{}

// comesFromHere builds the marketplace filter: one entry, so that both marks
// are asked of the market together.
func comesFromHere() []homeRareGoodEntry {
	return []homeRareGoodEntry{{}}
}

func (homeRareGoodEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		IsHomeStation boolFilter `json:"is_home_station"`
		IsRare        boolFilter `json:"is_rare"`
	}{boolFilter{value: true}, boolFilter{value: true}})
}

// measure is the part of a named range that holds its range: a material's
// share of a body's surface, or a count of signals or hotspots.
type measure string

// The measures of a named range.
const (
	measureShare measure = "share" // percent of the surface
	measureCount measure = "count" // signals, or hotspots in one ring
)

// countCeiling is the top of every count range: more signals or hotspots
// than any body has, so a range up to it has no upper limit in practice.
const countCeiling = 1000000

// namedRange is one entry of the materials, signals or ring_signals filter:
// {"name": "<name>", "comparison": "<=>", "share": [min, max]}, or the same
// with "count". Its range follows the one range rule: it always carries its
// comparison. Two entries in one list must both match.
type namedRange struct {
	name     string
	measure  measure
	min, max float64
}

// shareAtLeast builds a materials-filter entry: a body's surface must hold
// at least min percent of the material name.
func shareAtLeast(name string, min float64) namedRange {
	return namedRange{name: name, measure: measureShare, min: min, max: search.MaxMaterialPercent}
}

// countAtLeast builds a signals or ring_signals entry: at least min of the
// signal or hotspot name.
func countAtLeast(name string, min int) namedRange {
	return namedRange{name: name, measure: measureCount, min: float64(min), max: countCeiling}
}

func (e namedRange) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{
		"name":            e.name,
		"comparison":      rangeComparison,
		string(e.measure): [2]float64{e.min, e.max},
	})
}

// ringEntry is the one entry of the rings filter: {"type": [...]}. Its types
// are a bare list, and a body matches with a ring of any of them.
type ringEntry struct{ types []string }

// ringOfAnyType builds the rings filter: one entry holding every type, so a
// body with a ring of any of them matches.
func ringOfAnyType(types ...string) []ringEntry {
	return []ringEntry{{types: append([]string{}, types...)}}
}

func (e ringEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type []string `json:"type"`
	}{nonNil(e.types)})
}

// factionKey is the one key of a minor_faction_presences entry: a state, or
// a faction's name. No entry holds both: it would have to be met by one
// faction, in that state, which no query asks for.
type factionKey string

// The keys of a minor_faction_presences entry.
const (
	factionByState factionKey = "state"
	factionByName  factionKey = "name"
)

// factionEntry is one entry of the minor_faction_presences filter:
// {"state": {"value": [...]}} or {"name": {"value": [...]}}. Each entry is
// met by a faction of its own, possibly a different one for each entry, and
// a system matches when every entry is met; two values in one entry mean
// either. So the states asked for share the one state entry, any of them
// answering, and each faction that must be present has a name entry of its
// own, holding its spellings.
type factionEntry struct {
	key    factionKey
	values groupFilter
}

// factionInAnyState builds the minor_faction_presences filter for states
// alone: one entry holding every state, so a system with a faction in any of
// them matches.
func factionInAnyState(states ...string) []factionEntry {
	return []factionEntry{{key: factionByState, values: groupFilter{values: append([]string{}, states...)}}}
}

// factionNamed builds a minor_faction_presences entry for one faction that
// must be present, holding every spelling of its name: a system with a
// faction named any of them matches. A list holds it beside the state entry,
// and beside the entry of every other faction that must be present.
func factionNamed(spellings ...string) factionEntry {
	return factionEntry{key: factionByName, values: groupFilter{values: append([]string{}, spellings...)}}
}

func (e factionEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[factionKey]groupFilter{e.key: e.values})
}

// stationEntry is one entry of a system search's stations filter:
// {"type": {"value": [...]}, "services": {"value": ["<service>"]}}. The
// subfields of one entry must be met by one station; two entries could be
// met by two stations. Its services are a group of one value: what two
// values in one entry mean was not settled.
type stationEntry struct {
	types   groupFilter
	service string
}

// stationOffering builds the stations filter of a system search: one entry,
// so that one station must be of one of types and offer service.
func stationOffering(types []string, service string) []stationEntry {
	return []stationEntry{{types: groupFilter{values: append([]string{}, types...)}, service: service}}
}

func (e stationEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type     groupFilter `json:"type"`
		Services groupFilter `json:"services"`
	}{e.types, groupFilter{values: []string{e.service}}})
}

// controlledBy builds the controlling_minor_faction filter of a system or a
// station search: {"value": [...]}, holding every spelling of the faction's
// name, so a system or station controlled by a faction named any of them
// matches.
func controlledBy(spellings ...string) *groupFilter { return anyOf(spellings...) }

// populationCeiling is the top of the population range: more people than
// any system holds, so a range up to it has no upper limit in practice.
const populationCeiling = 1000000000000

// populationAtLeast builds the population filter: at least min people. A
// minimum above populationCeiling is also the range's top, so the range is
// never inverted: it asks for exactly that many people, which no system has.
func populationAtLeast(min int64) *rangeFilter[float64] {
	return between(float64(min), max(float64(min), populationCeiling))
}

// sortKey is one sort key, in one of two shapes. By a field:
// {"<field>": {"direction": "asc"}}. By a field of one commodity's market
// entry, such as its price:
// {"<field>": [{"name": "<commodity>", "direction": "asc"}]}.
type sortKey struct {
	field, direction string
	commodity        string
	perCommodity     bool
}

// byField builds a sort by a field.
func byField(field, direction string) sortKey {
	return sortKey{field: field, direction: direction}
}

// byCommodity builds a sort by a field of commodity's market entry.
func byCommodity(field, direction, commodity string) sortKey {
	return sortKey{field: field, direction: direction, commodity: commodity, perCommodity: true}
}

func (k sortKey) MarshalJSON() ([]byte, error) {
	type direction struct {
		Direction string `json:"direction"`
	}
	type named struct {
		Name      string `json:"name"`
		Direction string `json:"direction"`
	}
	var value any = direction{k.direction}
	if k.perCommodity {
		value = []named{{k.commodity, k.direction}}
	}
	return json.Marshal(map[string]any{k.field: value})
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
	Market            []marketEntry         `json:"market,omitempty"`
	// Marketplace asks for the stations a rare good comes from: one entry,
	// both marks. Only a search without a market part writes it.
	Marketplace         []homeRareGoodEntry     `json:"marketplace,omitempty"`
	MarketUpdatedAt     *rangeFilter[rangeTime] `json:"market_updated_at,omitempty"`
	Ships               []namedEntry            `json:"ships,omitempty"`
	ShipyardUpdatedAt   *rangeFilter[rangeTime] `json:"shipyard_updated_at,omitempty"`
	Modules             []moduleEntry           `json:"modules,omitempty"`
	OutfittingUpdatedAt *rangeFilter[rangeTime] `json:"outfitting_updated_at,omitempty"`
	Name                *groupFilter            `json:"name,omitempty"`        // the station's exact name
	SystemName          *groupFilter            `json:"system_name,omitempty"` // the reference system's exact name
	// ControllingMinorFaction is the faction that controls the station, by
	// every spelling of its exact name.
	ControllingMinorFaction *groupFilter `json:"controlling_minor_faction,omitempty"`
	// Government is the government of what controls the station, any of its
	// values: two values in one group mean either.
	Government *groupFilter `json:"government,omitempty"`
	// ProhibitedCommodities asks for a station Spansh lists as prohibiting a
	// commodity: one entry, {"name": {"value": ["<name>"]}}, the shape of a
	// services entry.
	ProhibitedCommodities []namedEntry `json:"prohibited_commodities,omitempty"`
	// UpdatedAt is the range the station's record was last updated in.
	UpdatedAt *rangeFilter[rangeTime] `json:"updated_at,omitempty"`
	Type      *groupFilter            `json:"type"`
}

// stationSearch is the body of a station search request.
type stationSearch struct {
	Filters         stationFilters `json:"filters"`
	Sort            []sortKey      `json:"sort"`
	Size            int            `json:"size"`
	Page            int            `json:"page"`
	ReferenceSystem string         `json:"reference_system"`
}

// bodyFilters is the filters object of a body search. Each field is one row
// of the body filter table and can only hold the filter its builder makes. A
// nil filter is left out.
type bodyFilters struct {
	Distance          *distanceFilter       `json:"distance,omitempty"`
	IsLandable        *boolFilter           `json:"is_landable,omitempty"`
	Subtype           *groupFilter          `json:"subtype,omitempty"`
	Materials         []namedRange          `json:"materials,omitempty"`
	Signals           []namedRange          `json:"signals,omitempty"`
	RingSignals       []namedRange          `json:"ring_signals,omitempty"`
	Rings             []ringEntry           `json:"rings,omitempty"`
	Gravity           *rangeFilter[float64] `json:"gravity,omitempty"`
	DistanceToArrival *rangeFilter[float64] `json:"distance_to_arrival,omitempty"`
	VolcanismType     *groupFilter          `json:"volcanism_type,omitempty"`
	Atmosphere        *groupFilter          `json:"atmosphere,omitempty"`
	// Genuses is the genera of organic life, any of them, by Spansh's names.
	Genuses *groupFilter `json:"genuses,omitempty"`
	// The Powerplay of the body's system: its state, and the Power that
	// controls it, each any of its values.
	SystemPowerState       *groupFilter `json:"system_power_state,omitempty"`
	SystemControllingPower *groupFilter `json:"system_controlling_power,omitempty"`
	SystemName             *groupFilter `json:"system_name,omitempty"` // the reference system's exact name
}

// bodySearch is the body of a body search request. Its envelope is the
// station search's.
type bodySearch struct {
	Filters         bodyFilters `json:"filters"`
	Sort            []sortKey   `json:"sort"`
	Size            int         `json:"size"`
	Page            int         `json:"page"`
	ReferenceSystem string      `json:"reference_system"`
}

// starFilters is the filters object of a star search, which is sent to the
// body search's endpoint. Each field is one row of the star filter table and
// can only hold the filter its builder makes. The type filter is always
// written; a nil filter of any other row is left out.
type starFilters struct {
	Type              *groupFilter          `json:"type"`
	Distance          *distanceFilter       `json:"distance,omitempty"`
	Subtype           *groupFilter          `json:"subtype,omitempty"`
	IsMainStar        *boolFilter           `json:"is_main_star,omitempty"`
	DistanceToArrival *rangeFilter[float64] `json:"distance_to_arrival,omitempty"`
	SystemName        *groupFilter          `json:"system_name,omitempty"` // the reference system's exact name
}

// starSearch is the body of a star search request. Its envelope is the
// station search's.
type starSearch struct {
	Filters         starFilters `json:"filters"`
	Sort            []sortKey   `json:"sort"`
	Size            int         `json:"size"`
	Page            int         `json:"page"`
	ReferenceSystem string      `json:"reference_system"`
}

// systemFilters is the filters object of a system search. Each field is one
// row of the system filter table and can only hold the filter its builder
// makes. A nil filter is left out.
type systemFilters struct {
	Distance              *distanceFilter `json:"distance,omitempty"`
	Allegiance            *groupFilter    `json:"allegiance,omitempty"`
	Security              *groupFilter    `json:"security,omitempty"`
	MinorFactionPresences []factionEntry  `json:"minor_faction_presences,omitempty"`
	// ControllingMinorFaction is the faction that controls the system, by
	// every spelling of its exact name.
	ControllingMinorFaction *groupFilter `json:"controlling_minor_faction,omitempty"`
	ControllingPower        *groupFilter `json:"controlling_power,omitempty"`
	// Power is the system's whole list of Powers: a system listing any of
	// the values matches, whoever controls it.
	Power          *groupFilter          `json:"power,omitempty"`
	PowerState     *groupFilter          `json:"power_state,omitempty"`
	Government     *groupFilter          `json:"government,omitempty"`
	PrimaryEconomy *groupFilter          `json:"primary_economy,omitempty"`
	Population     *rangeFilter[float64] `json:"population,omitempty"`
	// Stations asks for a system with a station of an allowed type that
	// offers a service: one entry, met by one station.
	Stations []stationEntry `json:"stations,omitempty"`
	// Name is the system's own name: a system row has no system_name.
	Name *groupFilter `json:"name,omitempty"` // the reference system's exact name
}

// systemSearch is the body of a system search request. Its envelope is the
// station search's.
type systemSearch struct {
	Filters         systemFilters `json:"filters"`
	Sort            []sortKey     `json:"sort"`
	Size            int           `json:"size"`
	Page            int           `json:"page"`
	ReferenceSystem string        `json:"reference_system"`
}

// nonNil returns s, or an empty slice when s is nil, so it is written as []
// and never as null.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
