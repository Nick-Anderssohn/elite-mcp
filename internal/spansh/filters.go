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

// anyOfSome is anyOf, or nil, no filter, when there are no values: a group
// filter is never written with none.
func anyOfSome(values []string) *groupFilter {
	if len(values) == 0 {
		return nil
	}
	return anyOf(values...)
}

func (f groupFilter) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Value []string `json:"value"`
	}{nonNil(f.values)})
}

// idFilter matches any of a list of ids: {"value": [<id>, ...]}. The ids are
// written as whole numbers and never pass through a float: a body's id is
// above 2^53, and rounded would be another body's or none's.
type idFilter struct{ ids []uint64 }

// anyID builds an id filter matching any of ids.
func anyID(ids ...uint64) *idFilter {
	return &idFilter{ids: append([]uint64{}, ids...)}
}

func (f idFilter) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Value []uint64 `json:"value"`
	}{f.ids})
}

// allegianceFilter matches a station's allegiance: any of a list of words,
// {"value": [...]}, or none at all, {"value": null}. Null is the one way to
// ask for a station Spansh gives no allegiance. A group filter of no word is
// written [], which is not that, and Spansh's word Independent finds the two
// stations that hold it, so neither can stand in for it. The two cannot be
// asked for together.
type allegianceFilter struct {
	words *groupFilter // nil for no allegiance
}

// allegianceAnyOf builds the allegiance filter matching any of words.
func allegianceAnyOf(words ...string) *allegianceFilter {
	return &allegianceFilter{words: anyOf(words...)}
}

// noAllegiance builds the allegiance filter matching the stations Spansh
// gives none.
func noAllegiance() *allegianceFilter { return &allegianceFilter{} }

func (f allegianceFilter) MarshalJSON() ([]byte, error) {
	if f.words != nil {
		return json.Marshal(f.words)
	}
	return json.Marshal(struct {
		Value *string `json:"value"`
	}{nil})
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

// priceUpTo builds the range of a most to pay, or returns nil for no limit:
// from search.MinPriceCR, so that an offer listed at 0 is not matched, to
// most.
func priceUpTo(most *int) *rangeFilter[float64] {
	if most == nil {
		return nil
	}
	return between(search.MinPriceCR, float64(*most))
}

// priceFrom builds the range of a least to be paid, or returns nil for no
// limit: from least to search.MaxPriceCR.
func priceFrom(least *int) *rangeFilter[float64] {
	if least == nil {
		return nil
	}
	return between(float64(*least), search.MaxPriceCR)
}

// visitsBetween builds the range of a limit on a visit figure: an open least is
// 0, and an open most search.MaxVisits. Spansh finds no station without the
// figure by one, whatever its ends.
func visitsBetween(least, most *float64) *rangeFilter[float64] {
	f := between[float64](0, search.MaxVisits)
	if least != nil {
		f.min = *least
	}
	if most != nil {
		f.max = *most
	}
	return f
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

// shipEntry is one entry of the ships filter: {"name": {"value":
// ["<name>"]}, "price": {range}}. The price is written only when given, and
// inside the entry, so that it holds for that ship's own offer. Two entries
// in one list must both match.
type shipEntry struct {
	name  string
	price *rangeFilter[float64] // nil for any price
}

// sellsEachShip builds the ships filter: one entry per name, each with the
// most to pay when it is not nil, so a station must sell every one within it.
func sellsEachShip(most *int, names ...string) []shipEntry {
	entries := make([]shipEntry, len(names))
	for i, n := range names {
		entries[i] = shipEntry{name: n, price: priceUpTo(most)}
	}
	return entries
}

func (e shipEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Name  *groupFilter          `json:"name"`
		Price *rangeFilter[float64] `json:"price,omitempty"`
	}{anyOf(e.name), e.price})
}

// moduleEntry is one entry of the modules filter: {"name": {"value":
// ["<name>"]}, "class": {"value": [<number>]}, "rating": {"value":
// ["<letter>"]}, "price": {range}}. Class, rating and price are written only
// when given, and inside the one entry, so that all must match the same
// module. The class is a number, as in Spansh's records. Two entries in one
// list must both match.
type moduleEntry struct {
	name     string
	class    int
	hasClass bool
	rating   string                // "" for any rating
	price    *rangeFilter[float64] // nil for any price
}

// sellsModule builds a modules-filter entry for name, with class when it is
// not nil, rating when it is not "" and the most to pay when it is not nil.
// The numbers are copied.
func sellsModule(name string, class *int, rating string, most *int) moduleEntry {
	e := moduleEntry{name: name, rating: rating, price: priceUpTo(most)}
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
		Name   groupFilter           `json:"name"`
		Class  *numbers              `json:"class,omitempty"`
		Rating *groupFilter          `json:"rating,omitempty"`
		Price  *rangeFilter[float64] `json:"price,omitempty"`
	}{Name: groupFilter{values: []string{e.name}}, Price: e.price}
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

// priceField is the part of a market entry that holds a price range.
type priceField string

// The price fields of a market entry.
const (
	priceBuy  priceField = "buy_price"  // what the player pays per unit
	priceSell priceField = "sell_price" // what the player is paid per unit
)

// tradeFields are the two parts of a market entry one side of a trade reads:
// the pairing search.MarketOffer.For makes, in Spansh's keys.
type tradeFields struct {
	quantity quantityField
	price    priceField
}

// quantityCeiling is the top of every quantity range: more than any station
// trades, so a range up to it has no upper limit in practice.
const quantityCeiling = 999999999

// marketEntry is one entry of the market filter: {"name": "<commodity>",
// "supply": {range}, "buy_price": {range}}, or the same with "demand" and
// "sell_price". The price is written only when given. All of it stands in the
// one entry, so that one offer of one station must meet it all: a price in an
// entry of its own could be met by another commodity. The commodity is a plain
// string here, unlike a services entry's name.
type marketEntry struct {
	commodity string
	fields    tradeFields
	quantity  rangeFilter[float64]
	price     *rangeFilter[float64] // nil for any price
}

// tradesAtLeast builds a market filter with one entry: a station must list
// commodity with at least min units in the quantity field of fields and, when
// price is not nil, a price inside it in the price field. Two entries would
// mean both commodities, at the same station.
func tradesAtLeast(commodity string, fields tradeFields, min int, price *rangeFilter[float64]) []marketEntry {
	return []marketEntry{{commodity: commodity, fields: fields, quantity: *between(float64(min), quantityCeiling), price: price}}
}

func (e marketEntry) MarshalJSON() ([]byte, error) {
	entry := map[string]any{"name": e.commodity, string(e.fields.quantity): e.quantity}
	if e.price != nil {
		entry[string(e.fields.price)] = e.price
	}
	return json.Marshal(entry)
}

// homeRareGoodEntry is the one entry of the marketplace filter, the combined
// field Spansh lists beside market: {"is_home_station": {"value": true},
// "is_rare": {"value": true}}, with "commodity": {"value": ["<name>"]},
// "supply": {range} and "buy_price": {range} beside them when given. A station
// matches when its market lists a commodity marked as a rare good that comes
// from that station and meets the rest. It holds all of them in one entry, so
// that one good must meet them all, and neither mark can be set: neither is
// ever sent as false, because Spansh leaves both keys out of an ordinary
// entry, and a boolean filter on false does not match an absent key. The
// filter of a named commodity stays market, in its own shape (marketEntry).
type homeRareGoodEntry struct {
	commodity string                // "" for any rare good
	supply    *rangeFilter[float64] // nil for any supply
	price     *rangeFilter[float64] // nil for any price
}

// comesFromHere builds the marketplace filter: one entry, so that both marks,
// and what good narrows the search to, are asked of the market together. A
// nil good narrows it to nothing.
func comesFromHere(good *search.RareGoodFilter) []homeRareGoodEntry {
	var e homeRareGoodEntry
	if good != nil {
		e.commodity, e.price = good.Commodity, priceUpTo(good.MaxPrice)
		if good.MinQuantity > 0 {
			e.supply = between(float64(good.MinQuantity), quantityCeiling)
		}
	}
	return []homeRareGoodEntry{e}
}

func (e homeRareGoodEntry) MarshalJSON() ([]byte, error) {
	entry := struct {
		IsHomeStation boolFilter            `json:"is_home_station"`
		IsRare        boolFilter            `json:"is_rare"`
		Commodity     *groupFilter          `json:"commodity,omitempty"`
		Supply        *rangeFilter[float64] `json:"supply,omitempty"`
		BuyPrice      *rangeFilter[float64] `json:"buy_price,omitempty"`
	}{IsHomeStation: boolFilter{value: true}, IsRare: boolFilter{value: true}, Supply: e.supply, BuyPrice: e.price}
	if e.commodity != "" {
		entry.Commodity = anyOf(e.commodity)
	}
	return json.Marshal(entry)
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

// factionEntry is one entry of the minor_faction_presences filter, a subfield
// for each thing asked of a faction: {"name": {"value": [...]}, "state":
// {"value": [...]}, "government": {"value": [...]}, "allegiance": {"value":
// [...]}, "influence": {"comparison": "<=>", "value": [min, max]}}, each only
// when given. One faction must meet every subfield of an entry, two values in
// one subfield meaning either. Each entry is met by a faction of its own,
// possibly a different one for each entry, and a system matches when every
// entry is met. So all that is asked of one faction shares one entry, the
// names of the factions that may meet it among it, and each faction that must
// be present has an entry with its name alone, holding its spellings. The
// influence is a fraction of 1, and only a range finds it: one written as
// {"min": ..., "max": ...} finds nothing.
type factionEntry struct {
	Name       *groupFilter          `json:"name,omitempty"`
	State      *groupFilter          `json:"state,omitempty"`
	Government *groupFilter          `json:"government,omitempty"`
	Allegiance *groupFilter          `json:"allegiance,omitempty"`
	Influence  *rangeFilter[float64] `json:"influence,omitempty"`
}

// factionConditions is what one faction must meet, in Spansh's strings. An
// empty list and a nil limit ask for nothing.
type factionConditions struct {
	names       []string // the factions that may meet the rest, every spelling of each; none for any faction
	states      []string
	governments []string
	allegiances []string
	// The least and the most influence, in percent.
	minInfluence, maxInfluence *float64
}

// factionMeeting builds the minor_faction_presences entry of a faction that
// meets all of c. A list holds it before the entry of every faction that must
// be present.
func factionMeeting(c factionConditions) factionEntry {
	return factionEntry{
		Name:       anyOfSome(c.names),
		State:      anyOfSome(c.states),
		Government: anyOfSome(c.governments),
		Allegiance: anyOfSome(c.allegiances),
		Influence:  percentBetween(c.minInfluence, c.maxInfluence, 0, 1),
	}
}

// factionNamed builds a minor_faction_presences entry for one faction that
// must be present, holding every spelling of its name: a system with a
// faction named any of them matches.
func factionNamed(spellings ...string) factionEntry {
	return factionEntry{Name: anyOf(spellings...)}
}

// stationEntry is one entry of a system search's stations filter:
// {"type": {"value": [...]}, "name": {"value": [...]}, "services": {"value":
// ["<service>"]}, "distance_to_arrival": {range}, "large_pads": {range}}, the
// type always and the rest only when given. The subfields of one entry must be
// met by one station; two entries could be met by two stations. Its services
// are a group of one value: what two values in one entry mean was not settled.
// Some records, such as some megaships', have has_large_pad true and no
// large_pads, so LargePads can miss a station SystemQuery.MatchesStation would
// take; whether Spansh honours has_large_pad inside an entry was not measured.
type stationEntry struct {
	Type              *groupFilter          `json:"type"`
	Name              *groupFilter          `json:"name,omitempty"`
	Services          *groupFilter          `json:"services,omitempty"`
	DistanceToArrival *rangeFilter[float64] `json:"distance_to_arrival,omitempty"`
	LargePads         *rangeFilter[float64] `json:"large_pads,omitempty"`
}

// stationConditions is what one station of a system must meet, in Spansh's
// strings. A zero value of any but types asks for nothing.
type stationConditions struct {
	types        []string
	names        []string // every spelling of the station's name
	service      string
	maxArrivalLS float64
	largePad     bool
}

// stationMeeting builds the stations filter of a system search: one entry, so
// that one station must be of one of c's types and meet the rest of c.
func stationMeeting(c stationConditions) []stationEntry {
	e := stationEntry{Type: anyOf(c.types...), Name: anyOfSome(c.names)}
	if c.service != "" {
		e.Services = anyOf(c.service)
	}
	if c.maxArrivalLS > 0 {
		e.DistanceToArrival = between(0, c.maxArrivalLS)
	}
	if c.largePad {
		e.LargePads = between[float64](1, countCeiling)
	}
	return []stationEntry{e}
}

// percentBetween builds the range of a figure Spansh holds as a fraction of 1
// from its limits in percent, or nil when neither is given. A nil limit is
// written as the open end, a fraction itself.
func percentBetween(least, most *float64, openLeast, openMost float64) *rangeFilter[float64] {
	if least == nil && most == nil {
		return nil
	}
	f := between(openLeast, openMost)
	if least != nil {
		f.min = *least / 100
	}
	if most != nil {
		f.max = *most / 100
	}
	return f
}

// controlFigureCeiling is the open end of a range of a Powerplay control
// figure, and below 0 its least: further than any system's figure lies.
const controlFigureCeiling = 999999999

// controlProgressBetween builds the power_state_control_progress filter from
// its limits in percent: Spansh's figure is a fraction, below 0 and above 1 on
// some systems, so both open ends lie far outside those.
func controlProgressBetween(least, most *float64) *rangeFilter[float64] {
	return percentBetween(least, most, -controlFigureCeiling, controlFigureCeiling)
}

// controlPointsBetween builds the power_state_reinforcement or the
// power_state_undermining filter from its limits, or nil when neither is given.
func controlPointsBetween(least, most *int64) *rangeFilter[float64] {
	if least == nil && most == nil {
		return nil
	}
	f := between[float64](-controlFigureCeiling, controlFigureCeiling)
	if least != nil {
		f.min = float64(*least)
	}
	if most != nil {
		f.max = float64(*most)
	}
	return f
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
// {"<field>": {"direction": "asc"}}. By one entry of a list, such as the price
// of one commodity or the share of one economy:
// {"<field>": [{"name": "<entry>", "direction": "asc"}]}.
type sortKey struct {
	field, direction string
	entry            string
	named            bool
}

// byField builds a sort by a field.
func byField(field, direction string) sortKey {
	return sortKey{field: field, direction: direction}
}

// byEntry builds a sort by the entry of a list that is named entry. It is the
// one builder of a sort that takes a name, whatever the name is of.
func byEntry(field, direction, entry string) sortKey {
	return sortKey{field: field, direction: direction, entry: entry, named: true}
}

// nearestFirst is the sort by distance from the reference system, nearest
// first: the one sort of a body search and a star search, and the second key of
// a search by any order but distance and price, which puts rows of one value
// nearest first (see sortKeys).
var nearestFirst = byField(distanceField, "asc")

func (k sortKey) MarshalJSON() ([]byte, error) {
	type direction struct {
		Direction string `json:"direction"`
	}
	type entry struct {
		Name      string `json:"name"`
		Direction string `json:"direction"`
	}
	var value any = direction{k.direction}
	if k.named {
		value = []entry{{k.entry, k.direction}}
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
	// both marks and what narrows them. Only a search without a market part
	// writes it.
	Marketplace         []homeRareGoodEntry     `json:"marketplace,omitempty"`
	MarketUpdatedAt     *rangeFilter[rangeTime] `json:"market_updated_at,omitempty"`
	Ships               []shipEntry             `json:"ships,omitempty"`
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
	// Allegiance is the allegiance of what controls the station, any of its
	// words, or none at all.
	Allegiance *allegianceFilter `json:"allegiance,omitempty"`
	// BodyID64 is the body whose surface the station is on, by its id: Spansh
	// ignores a filter on body_name.
	BodyID64 *idFilter `json:"body_id64,omitempty"`
	// ProhibitedCommodities asks for a station Spansh lists as prohibiting a
	// commodity: one entry, {"name": {"value": ["<name>"]}}, the shape of a
	// services entry.
	ProhibitedCommodities []namedEntry `json:"prohibited_commodities,omitempty"`
	// UpdatedAt is the range the station's record was last updated in.
	UpdatedAt *rangeFilter[rangeTime] `json:"updated_at,omitempty"`
	// The seven visit figures, each a range (see visitsBetween and visits).
	Visits6h      *rangeFilter[float64] `json:"visits_6h,omitempty"`
	Visits12h     *rangeFilter[float64] `json:"visits_12h,omitempty"`
	Visits24h     *rangeFilter[float64] `json:"visits_24h,omitempty"`
	Visits7d      *rangeFilter[float64] `json:"visits_7d,omitempty"`
	Visits30d     *rangeFilter[float64] `json:"visits_30d,omitempty"`
	VisitsAllTime *rangeFilter[float64] `json:"visits_all_time,omitempty"`
	Trending24h   *rangeFilter[float64] `json:"trending_24h,omitempty"`
	Type          *groupFilter          `json:"type"`
}

// visits returns where the filter on figure stands in f, or nil for a figure
// that has none.
func (f *stationFilters) visits(figure search.VisitFigure) **rangeFilter[float64] {
	switch figure {
	case search.FigureVisits6h:
		return &f.Visits6h
	case search.FigureVisits12h:
		return &f.Visits12h
	case search.FigureVisits24h:
		return &f.Visits24h
	case search.FigureVisits7d:
		return &f.Visits7d
	case search.FigureVisits30d:
		return &f.Visits30d
	case search.FigureVisitsAllTime:
		return &f.VisitsAllTime
	case search.FigureTrending24h:
		return &f.Trending24h
	}
	return nil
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
	// Name is the body's own exact name, every spelling of it. It is always
	// a list: Spansh reads one string as words, and finds every body whose
	// name holds them.
	Name              *groupFilter          `json:"name,omitempty"`
	Type              *groupFilter          `json:"type,omitempty"`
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
	// UpdatedAt is the range the body's record was last updated in.
	UpdatedAt  *rangeFilter[rangeTime] `json:"updated_at,omitempty"`
	SystemName *groupFilter            `json:"system_name,omitempty"` // the reference system's exact name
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
	Type *groupFilter `json:"type"`
	// Name is the star's own exact name, always a list, as in bodyFilters.
	Name     *groupFilter    `json:"name,omitempty"`
	Distance *distanceFilter `json:"distance,omitempty"`
	Subtype  *groupFilter    `json:"subtype,omitempty"`
	// SpectralClass and LuminosityClass are each any of its values, matched
	// exactly: M finds no M5, and V no Va.
	SpectralClass     *groupFilter            `json:"spectral_class,omitempty"`
	LuminosityClass   *groupFilter            `json:"luminosity_class,omitempty"`
	IsMainStar        *boolFilter             `json:"is_main_star,omitempty"`
	DistanceToArrival *rangeFilter[float64]   `json:"distance_to_arrival,omitempty"`
	UpdatedAt         *rangeFilter[rangeTime] `json:"updated_at,omitempty"`  // the range the star's record was last updated in
	SystemName        *groupFilter            `json:"system_name,omitempty"` // the reference system's exact name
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
	// The three figures of the controlling Power's hold on the system. A
	// system no Power controls has none and is found by no range of them.
	PowerStateControlProgress *rangeFilter[float64] `json:"power_state_control_progress,omitempty"`
	PowerStateReinforcement   *rangeFilter[float64] `json:"power_state_reinforcement,omitempty"`
	PowerStateUndermining     *rangeFilter[float64] `json:"power_state_undermining,omitempty"`
	// Stations asks for a system with a station of an allowed type that meets
	// all that is asked of a station: one entry, met by one station.
	Stations []stationEntry `json:"stations,omitempty"`
	// UpdatedAt is the range the system's record was last updated in.
	UpdatedAt *rangeFilter[rangeTime] `json:"updated_at,omitempty"`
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
