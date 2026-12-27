package search

import (
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// Limits and defaults. Each has its home here and nowhere else: validation
// uses them, and the tool schemas read them.
const (
	// DefaultLimit is the page size when a query gives none.
	DefaultLimit = 10
	// MaxLimit is the largest page size a query may ask for.
	MaxLimit = 25
	// MaxSuggestions is the most names a name lookup offers when nothing
	// matches. It is the matcher's own limit, kept here under this name
	// because the tools and their tests read it from search.
	MaxSuggestions = match.MaxSuggestions
	// MaxNamesListed is the most names a list may hold for a refusal to give
	// it whole, in UnknownNameError.Listed. Fifteen of the seventeen open
	// vocabularies with a list have one so short; the commodity list and the
	// list of spectral classes, 220 names on 2026-12-26, are longer.
	MaxNamesListed = 200
	// MaxWordMatches is the most names a refusal of a longer list offers
	// instead of the list: the names that fit once a final "s" is dropped or
	// share a word with the typed name. When none does, or more do, the
	// list is given whole. It is a second limit on what a refusal offers,
	// for a held-back list alone; MaxSuggestions is the first.
	MaxWordMatches = 25

	// DefaultMarketMaxAgeDays is the age limit for market data when a query
	// with a market part gives none.
	DefaultMarketMaxAgeDays = 3
	// DefaultShipsAndModulesMaxAgeDays is the age limit for shipyard and
	// outfitting data when a query that asks for ships or modules gives none.
	DefaultShipsAndModulesMaxAgeDays = 30
	// DefaultRareGoodsMaxAgeDays is the age limit for market data when a
	// query for the stations rare goods come from (StationQuery.HomeRareGoods)
	// gives none. Where a rare good comes from still answers the question
	// when the market is weeks old; a limit of 3 days left out 20 of the 114
	// such stations on the day it was measured, 2026-12-11.
	DefaultRareGoodsMaxAgeDays = 30
	// MaxAgeDaysLimit is the greatest age limit a query may give.
	MaxAgeDaysLimit = 365
	// DefaultMinSupply is the least supply when buying and a market part
	// gives no minimum. It is 1, not 0: Spansh lists a commodity at a station
	// that has none to sell with a supply of 0.
	DefaultMinSupply = 1
	// DefaultMinDemand is the least demand when selling and a market part
	// gives no minimum. It is 2, not 1: Spansh writes "no demand" as a demand
	// of 1, not 0. Every recorded row of a station that exports a commodity
	// lists it with demand 1.
	DefaultMinDemand = 2

	// MinPriceCR and MaxPriceCR bound every price limit a query gives, in
	// credits: for a unit of a commodity, a ship or a module. A most to pay
	// asks for a price from MinPriceCR, so an offer listed at a price of 0,
	// as a good out of stock can be, is found by none; a least to be paid
	// has MaxPriceCR as its open end.
	MinPriceCR = 1
	MaxPriceCR = 999999999

	// MaxVisits is the greatest limit a query may give on a station's visit
	// figure (VisitLimit). The least is 0.
	MaxVisits = 999999999

	// DefaultMarketEntries is the page size of a station market query
	// (StationMarketQuery) that gives none, and MaxMarketEntries the largest
	// it may ask for. Both are 175: more than the 162 entries for sale or
	// wanted at the largest market measured, of the 71 markets nearest Sol on
	// 2026-12-12, so that one call gives the whole of every market measured;
	// and few enough that the largest answer stays within the tools' result
	// budget (searchtools' TestLargestAnswerFitsBudget).
	DefaultMarketEntries = 175
	MaxMarketEntries     = 175
	// MaxProhibitedCommodities is the most prohibited goods a station market
	// keeps in Station.ProhibitedCommodities: more than the 19 names of
	// Spansh's list of prohibited goods on 2026-12-12, so that a station can
	// show every one. Service keeps the first in the source's order and counts
	// the rest in Station.ProhibitedCommoditiesOmitted.
	MaxProhibitedCommodities = 25

	// MinModuleClass and MaxModuleClass bound a module's class. Class 0 is a
	// real class.
	MinModuleClass = 0
	MaxModuleClass = 8

	// MaxShips is the most ships one query may ask for, and MaxModules the
	// most module filters. With MaxModuleOffers they bound how long a row's
	// offer lists can be, so that a full page of answers stays small.
	MaxShips   = 3
	MaxModules = 3
	// MaxModuleOffers is the most module offers a row keeps. A filter with
	// no class or rating can match dozens of a station's modules; Service
	// keeps at least one offer for every filter, fills the rest best first,
	// and counts the offers it left out in Station.ModulesOmitted. It is at
	// least MaxModules, so every filter keeps an offer.
	MaxModuleOffers = 4
	// MaxRareGoods is the most rare goods a row of a search for the stations
	// rare goods come from keeps in Station.RareGoods. Service keeps the
	// first in the source's order and counts the rest in
	// Station.RareGoodsOmitted. It is twice the most seen at one station.
	MaxRareGoods = 4

	// MaxMaterialPercent is the greatest share of a body's surface a
	// material filter may ask for, in percent.
	MaxMaterialPercent = 100
	// DefaultMinCount is the least count a signal or ring hotspot filter
	// gets when it gives none.
	DefaultMinCount = 1
	// MaxMaterials is the most material filters one body query may give,
	// and MaxHotspots the most ring hotspot filters. With MaxRings they bound
	// how long a body row's lists can be, so that a full page of answers
	// stays small: a row keeps only the materials asked for, and a ring only
	// the hotspots of the minerals asked for or, in a search by ring type
	// alone, which names none, those of at most MaxRingHotspots.
	MaxMaterials = 3
	MaxHotspots  = 2
	// MaxRingHotspots is the most hotspots a ring keeps in a search by ring type
	// alone, each of its own mineral. Service keeps the most numerous and counts
	// the rest in Ring.HotspotsOmitted. Of 329 rings with hotspots measured on
	// 2026-12-27 none had more than six kinds, and 86 more than four.
	MaxRingHotspots = 4
	// MaxStarClasses is the most spectral classes one star query may give,
	// and the most luminosity classes. It is enough for every digit of one
	// letter.
	MaxStarClasses = 10
	// MaxGenera is the most genera of organic life one body query may give.
	MaxGenera = 3
	// MaxRings is the most rings a body row keeps. Service keeps, first, the
	// ring that best shows each hotspot filter, then a ring of an asked type,
	// then the rest in the source's order, and counts the rings it left out
	// in Body.RingsOmitted. It is at least MaxHotspots, so every hotspot
	// filter keeps its ring.
	MaxRings = 2

	// MaxPowers, MaxConflictPowers, MaxFactions and MaxActiveStates bound how
	// long a system row's lists can be, so that a full page of answers stays
	// small. A system can hold every Power and many factions, and a faction
	// can be in many states at once; the query does not bound any of them.
	// They keep a full page inside the tools' result budget with every name
	// at 60 characters, but a Power's name in a list, which is at
	// MaxPowerNameChars (searchtools' TestLargestAnswerFitsBudget).
	//
	// MaxPowers is the most Powers a system row keeps: 12, the number of
	// Powers the game has, so that a row can show every Power the source
	// lists for it. Service keeps the controlling Power first, then the
	// Powers the query asked for (see SystemQuery.askedPowers), then the rest,
	// the kept ones in the source's order, none with a name longer than
	// MaxPowerNameChars, and counts the Powers it left out in
	// SystemInfo.PowersOmitted (see keptPowers).
	MaxPowers = 12
	// MaxPowerNameChars is the most characters a Power's name in a row's list
	// of Powers, or in an entry of its conflict progress, may have to be kept.
	// The longest name of Spansh's closed list of Powers has 16; the bound is
	// what lets MaxPowers names fit a full page. A longer name is left out and
	// counted with the others left out. spansh's
	// TestRecordedPowerListFitsTheBounds and TestLiveSystemLists hold
	// Spansh's list inside MaxPowers names of at most this many characters,
	// so that a Power the game adds is seen before a row loses it.
	MaxPowerNameChars = 24
	// MaxConflictPowers is the most entries of conflict progress a system row
	// keeps. Service keeps the entries of the Powers the query asked for
	// first, then those of the highest progress, orders the kept ones highest
	// first, and counts the entries it left out in
	// SystemInfo.ConflictProgressOmitted (see keptConflictProgress).
	MaxConflictPowers = 5
	// MaxFactions is the most factions a system row keeps: those the query
	// names, or, when it names none, those that meet its conditions on one
	// faction, a main state asked for first and then by influence, largest
	// first, the ones left out counted in SystemInfo.FactionsOmitted (see
	// SystemQuery.keptFactions). It is also the most different factions
	// SystemQuery.FactionsPresent and SystemQuery.ControllingFaction may name
	// together, so that a row can show each.
	MaxFactions = 2
	// MaxInfluencePercent is the greatest influence of a minor faction a
	// query may give as a limit, in percent.
	MaxInfluencePercent = 100
	// MaxControlFigure is the greatest limit a query may give on one of a
	// system's three Powerplay control figures. The two counts of points
	// start at 0; the control progress, in percent, starts at
	// -MaxControlFigure, since it can be below 0 and above 100.
	MaxControlFigure = 999999999
	// MaxFactionsAbsent is the most minor factions SystemQuery.FactionsAbsent
	// names. Each absent faction's name may take a name lookup and a search
	// of its own before the one search of the call, so the bound keeps a call
	// well inside its deadline.
	MaxFactionsAbsent = 3
	// MaxActiveStates is the most active states a kept faction keeps. Service
	// keeps the states the query asked for first, then the rest in the
	// source's order. No count is kept of the states left out.
	MaxActiveStates = 2

	// MinJumpRangeLY is the least jump range a distance query or the ship of a
	// route may give, in light years. Without a floor, a range close to 0
	// would give a jump count too large to hold. MaxJumpRangeLY is the most
	// for the ship of a route; a distance query has none.
	MinJumpRangeLY = 1
	MaxJumpRangeLY = 1000

	// The limits of the other typed figures of a route's ship (TypedFigures).
	// Masses and fuel are in tonnes, the booster's bonus in light years. They
	// are far wider than any ship of the game, and only keep out a figure
	// that is no figure of a ship, such as a fuel multiplier of 13 for 0.013.
	MinUnladenMassT   = 1
	MaxUnladenMassT   = 100000
	MinMainTankT      = 0.1
	MaxMainTankT      = 10000
	MinOptimalMassT   = 1
	MaxOptimalMassT   = 1000000
	MinFuelPerJumpT   = 0.1 // of the maximum fuel per jump
	MaxFuelPerJumpT   = 1000
	MinFuelPower      = 1
	MaxFuelPower      = 5
	MinFuelMultiplier = 0.001
	MaxFuelMultiplier = 0.1
	MinBoosterBonusLY = 0
	MaxBoosterBonusLY = 100
	MinNeutronFactor  = 1
	MaxNeutronFactor  = 10
	MinCargoT         = 0
	MaxCargoT         = 100000
	// DefaultNeutronFactor is what a neutron star multiplies the range by for
	// a drive that is neither named nor the ship's own: that of every drive
	// of the game but the Mk II one.
	DefaultNeutronFactor = 4

	// DefaultRouteStops is how many stops of a route a page holds when a query
	// gives no limit, and MaxRouteStops the most it may ask for.
	DefaultRouteStops = 25
	MaxRouteStops     = 100
	// DefaultRouteStyle is the style of a route when a query gives none.
	DefaultRouteStyle = StyleBeam
	// MaxPlotIDChars is the most characters of a plot's id (ValidPlotID).
	MaxPlotIDChars = 100
	// MaxRouteReasonChars is the most characters kept of a source's word for
	// why it found no route (NoRouteError).
	MaxRouteReasonChars = 200

	// MaxUnmappedValues and MaxUnmappedValueChars bound a page's notes of the
	// values a source's list holds that its mapping lacks (UnmappedNote), so
	// that an answer stays small however many such values a list gains.
	// Service keeps, of each note, at most MaxUnmappedValues values, none
	// with more than MaxUnmappedValueChars characters, the first in the
	// source's order, and counts the others in UnmappedNote.Omitted with
	// those the source left out.
	MaxUnmappedValues     = 5
	MaxUnmappedValueChars = 64
)

// UnmappedNote says that a source's list for one filter a search sent holds
// values the source's mapping lacks: a row with such a value is not found by
// that filter. Such a row has no domain's value for it; a system's government
// and primary economy alone are also kept in the source's own word, mapped or
// not (SystemInfo.Government, SystemInfo.PrimaryEconomy). A source makes a
// note only for a filter of a covered kind that it sent, from the list it
// already holds, and gives none for a list with no unmapped value. Notes
// cross on StationPage, SystemPage and BodyPage, in a fixed order the source
// keeps; Service carries them through verification unchanged and then bounds
// each (see MaxUnmappedValues).
type UnmappedNote struct {
	// Field is the query field the filter came from, by its Go name, as
	// InvalidQueryError names a field: for example Securities, PledgeRole or
	// Governments.
	Field string
	// List is the source's word for the list, such as "security".
	List string
	// Values are the values the mapping lacks, as the source writes them, in
	// the list's order.
	Values []string
	// Omitted is how many such values were left out of Values: by the source,
	// and by Service to keep within MaxUnmappedValues and
	// MaxUnmappedValueChars.
	Omitted int
}

// DefaultMinQuantity returns the least supply (buying) or demand (selling)
// a market part on side s gets when it gives none. It is the one place the
// per-side default is chosen: Normalize applies it, and the tool describes
// it from here.
func (s TradeSide) DefaultMinQuantity() int {
	if s == SideSell {
		return DefaultMinDemand
	}
	return DefaultMinSupply
}

// System is a star system. X, Y and Z are its galactic coordinates, in light
// years.
type System struct {
	ID      uint64
	Name    string
	X, Y, Z float64
}

// TimeWindow is a span of time, both ends included.
type TimeWindow struct {
	From, To time.Time
}

// Contains reports whether t lies inside w, ends included.
func (w TimeWindow) Contains(t time.Time) bool {
	return !t.Before(w.From) && !t.After(w.To)
}

// recordWindow returns set, the window of a query whose UpdatedAfter is
// after, and whether the query has one: an UpdatedAfter that did not go
// through Service has none. Every query type's UpdatedWindow reads it, so
// that UpdatedAfter means the same in each.
func recordWindow(after time.Time, set TimeWindow) (TimeWindow, bool) {
	if after.IsZero() || set.From.IsZero() {
		return TimeWindow{}, false
	}
	return set, true
}

// paidAtMost reports whether price meets most, the most a player will pay, in
// credits: any price does without a limit, and with one a price from
// MinPriceCR to it. It is the one rule of a most to pay, for a commodity, a
// rare good, a ship and a module alike.
func paidAtMost(price int, most *int) bool {
	return most == nil || (price >= MinPriceCR && price <= *most)
}

// offeredAtMost is paidAtMost for an offer the source may give no price for,
// price then nil: such an offer meets no limit.
func offeredAtMost(price, most *int) bool {
	return most == nil || (price != nil && paidAtMost(*price, most))
}

// MarketFilter is the market part of a station query: a station must trade
// one commodity on one side, in at least a given quantity and, when given,
// within a price, all of the one offer it has for the commodity.
type MarketFilter struct {
	// Commodity is the commodity's name. A caller writes it as it likes;
	// Service replaces it with the source's exact spelling before searching.
	Commodity string
	// Side is buy when the station must sell the commodity to the player,
	// and sell when the station must buy it from the player.
	Side TradeSide
	// MinQuantity is the least supply when buying and the least demand when
	// selling. 0 means Side.DefaultMinQuantity().
	MinQuantity int
	// MaxPrice is the most the player pays for one unit, and belongs to
	// buying; MinPrice is the least the player is paid for one, and belongs
	// to selling. Each is in credits, from MinPriceCR to MaxPriceCR, and nil
	// means no limit. Normalize refuses the one of the other side.
	MaxPrice *int
	MinPrice *int
}

// meetsPrice reports whether o's price on m's side, the one of
// MarketOffer.For, meets m's price limit.
func (m MarketFilter) meetsPrice(o MarketOffer) bool {
	price, _ := o.For(m.Side)
	if m.Side == SideSell {
		return m.MinPrice == nil || price >= *m.MinPrice
	}
	return paidAtMost(price, m.MaxPrice)
}

// RareGoodFilter narrows a search for the stations rare goods come from
// (StationQuery.HomeRareGoods): some one rare good that comes from the station
// must meet everything it gives. A player buys such a good, so its price is
// what the player pays.
type RareGoodFilter struct {
	// Commodity is the rare good's name; empty means any. A caller writes it
	// as it likes; Service replaces it with the source's exact spelling, from
	// its list for VocabCommodity, before searching. The source does not say
	// whether the name is a rare good's: that of another commodity finds
	// nothing.
	Commodity string
	// MinQuantity is the least supply the source has for the good. 0 means no
	// limit: it has no default, so a station whose good is out of stock is
	// found.
	MinQuantity int
	// MaxPrice is the most to pay for one unit, in credits, from MinPriceCR
	// to MaxPriceCR; nil means no limit. A good listed at a price of 0 does
	// not meet one.
	MaxPrice *int
}

// matches reports whether o, an offer for a rare good, meets all that f
// gives.
func (f RareGoodFilter) matches(o MarketOffer) bool {
	price, supply := o.For(SideBuy)
	return (f.Commodity == "" || f.Commodity == o.Commodity) &&
		supply >= f.MinQuantity &&
		paidAtMost(price, f.MaxPrice)
}

// MarketOffer is what one station's market says about one commodity.
type MarketOffer struct {
	Commodity string // the source's exact name
	BuyPrice  int    // what the player pays per unit
	SellPrice int    // what the player is paid per unit
	Supply    int    // units the station has to sell
	Demand    int    // units the station will buy
	// Rare is true when the source marks the commodity as a rare good, and
	// HomeStation when it marks this station as the one that rare good comes
	// from. Each is false when the source marks nothing. The server holds no
	// list of rare goods: these marks are the one place it learns of them.
	Rare        bool
	HomeStation bool
}

// IsHomeRareGood reports whether o is a rare good that comes from the
// station whose offer it is: the source marks it both as a rare good and as
// coming from this station. It is the one place the rule is written; a
// source keeps a row's rare goods by it, and VerifyStations checks rows with
// it.
func (o MarketOffer) IsHomeRareGood() bool {
	return o.Rare && o.HomeStation
}

// ForSale reports whether the station sells the commodity of o: its supply is
// at least DefaultMinSupply, so above 0. Wanted reports whether the station
// buys it: its demand is at least DefaultMinDemand, so 2 or more, since the
// source lists a commodity a station sells with a demand of 1, which is no
// demand. An offer can be both, or neither: an entry of a station's market
// that is neither is not shown (see Service.StationMarket). They are the one
// place the rule is written; the tools take both marks from them and compare
// no figure themselves.
func (o MarketOffer) ForSale() bool { return o.Supply >= DefaultMinSupply }

// Wanted reports whether the station buys the commodity of o (see ForSale).
func (o MarketOffer) Wanted() bool { return o.Demand >= DefaultMinDemand }

// MarketEntry is one entry of a station's whole market: the offer, and the
// source's name for the commodity's category, empty when the source gives
// none. MarketOffer has no category of its own, so that every offer a search
// with a market part decodes stays as it is.
type MarketEntry struct {
	MarketOffer
	Category string
}

// For returns the price and quantity of o that matter to a player on side
// s: the buy price and supply when buying, the sell price and demand when
// selling. It is the one place that pairing is written.
func (o MarketOffer) For(s TradeSide) (price, quantity int) {
	if s == SideSell {
		return o.SellPrice, o.Demand
	}
	return o.BuyPrice, o.Supply
}

// ModuleFilter asks for a station that sells one outfitting module. Class,
// rating and price are optional; when given, one offer must match the name,
// the class, the rating and the price together.
type ModuleFilter struct {
	// Name is the module's name. A caller writes it as it likes; Service
	// replaces it with the source's exact spelling before searching.
	Name string
	// Class is the module's class, from MinModuleClass to MaxModuleClass.
	// nil means any class: 0 is a real class.
	Class *int
	// Rating is the module's rating. Empty means any rating.
	Rating ModuleRating
	// MaxPrice is the most to pay for the module, in credits, from MinPriceCR
	// to MaxPriceCR. nil means no limit. An offer the source gives no price
	// for meets no limit.
	MaxPrice *int
}

// Matches reports whether o answers f: the same name, the same class and
// rating where f gives them, and a price within f's limit, all on the one
// offer. It is the one place the rule is written; a source keeps the offers
// it matches, and VerifyStations checks rows with it.
func (f ModuleFilter) Matches(o ModuleOffer) bool {
	return o.Name == f.Name &&
		(f.Class == nil || *f.Class == o.Class) &&
		(f.Rating == "" || f.Rating == o.Rating) &&
		offeredAtMost(o.Price, f.MaxPrice)
}

// ShipOffer is a ship a station's shipyard sells.
type ShipOffer struct {
	Name  string // the source's exact name
	Price *int   // in credits; nil when the source gives no price
}

// ModuleOffer is a module a station's outfitting sells. Ship and Mount tell
// apart offers that share a name, class and rating: armour is sold once per
// ship, and a weapon once per mount. Neither takes part in
// ModuleFilter.Matches.
type ModuleOffer struct {
	Name   string // the source's exact name
	Class  int
	Rating ModuleRating
	Price  *int   // in credits; nil when the source gives no price
	Ship   string // the ship an armour offer fits; empty for any other module
	Mount  string // a weapon's mount, such as Fixed, Gimbal or Turret; empty for any other module
}

// NamedBody is a body a source's body name lookup found: its name, as the
// source spells it, and its id, a whole number that can pass 2^53.
type NamedBody struct {
	ID   uint64
	Name string
}

// spellingsOf returns the names of a body that a search for name is for, each
// once, in order: those of found, the bodies Service resolved it to, when
// there are any, and otherwise name alone, as Normalize leaves a query no
// Service prepared. It returns nil for an empty name.
func spellingsOf(name string, found []NamedBody) []string {
	switch {
	case name == "":
		return nil
	case len(found) == 0:
		return []string{name}
	}
	var out []string
	for _, b := range found {
		out = appendOnce(out, []string{b.Name})
	}
	return out
}

// VisitLimit asks for a station with one visit figure from Min to Max, both
// ends included. A station for which the source gives no such figure meets no
// limit on it, a most alone included.
type VisitLimit struct {
	Figure VisitFigure
	// Min and Max are from 0 to MaxVisits, whole numbers for a figure that is a
	// count (VisitFigure.IsCount). nil means no such end, so a given 0 is a
	// limit: a most of 0 asks for stations nobody visited. Normalize refuses a
	// limit with neither.
	Min, Max *float64
}

// admits reports whether v, a value the source gives for l's figure, is within
// l: a count exactly, and any other figure give or take the tolerance.
func (l VisitLimit) admits(v float64) bool {
	if l.Figure.IsCount() {
		return (l.Min == nil || v >= *l.Min) && (l.Max == nil || v <= *l.Max)
	}
	return withinLimits(v, l.Min, l.Max)
}

// VisitCount is the value the source gives for one visit figure of a station.
type VisitCount struct {
	Figure VisitFigure
	Value  float64
}

// StationQuery is a search for stations by the services they offer. A zero
// number or an empty value means "no limit" or "the default"; Normalize
// fills in the defaults.
type StationQuery struct {
	ReferenceSystem      string
	MaxDistanceLY        float64          // 0 means no limit
	Services             []StationService // a station must offer every one
	MaterialTraders      []MaterialTrader // a station must have one of these kinds
	TechBrokers          []TechBroker     // a station must have one of these kinds
	LargePadOnly         bool
	MaxArrivalLS         float64         // 0 means no limit
	Location             StationLocation // empty means any
	IncludeFleetCarriers bool            // default false
	IncludeSettlements   bool            // default false
	// Sort is the order of the rows, of StationSortsFor. An empty By means by
	// price with a market part and by distance without one, and an empty
	// Direction then means best price first or nearest first; every other order
	// needs a Direction, and one of them a Name (see Normalize). Rows of one
	// value stand nearest first, but for rows of one price, which stand in any
	// order. A source gives each row's SortValue for every order but distance
	// and price, and has none for some rows, which stand last in both
	// directions.
	Sort        SortOrder[StationSort]
	Limit, Page int // Limit 0 means DefaultLimit; Page is 0-based

	// Market, when set, asks for stations that trade one commodity. A query
	// with a market part only runs inside a freshness window.
	Market *MarketFilter
	// Ships asks for stations whose shipyard sells every one of these ships.
	// A query with ships only runs inside a freshness window on the
	// shipyard data.
	Ships []string
	// MaxShipPrice is the most to pay for each of Ships, in credits, from
	// MinPriceCR to MaxPriceCR. nil means no limit. An offer the source gives
	// no price for meets no limit. Normalize refuses it without Ships.
	MaxShipPrice *int
	// Modules asks for stations whose outfitting sells a module answering
	// every one of these filters. A query with modules only runs inside a
	// freshness window on the outfitting data.
	Modules []ModuleFilter
	// HomeRareGoods asks for the stations that some rare good comes from:
	// each row's market lists an offer the source marks both as a rare good
	// and as coming from that station (MarketOffer.IsHomeRareGood). It cannot
	// be given with a market part, ships or modules, and such a query only
	// runs inside a freshness window on the market data.
	HomeRareGoods bool
	// RareGood narrows HomeRareGoods to a good of one name, a least supply or
	// a most to pay, all met by one rare good that comes from the station
	// (MatchesRareGood). nil means any. Normalize refuses it without
	// HomeRareGoods.
	RareGood *RareGoodFilter
	// MaxAgeDays is how old the data the query asks about may be, in days:
	// the market data with a market part or HomeRareGoods, the shipyard data
	// with ships, the outfitting data with modules. 0 means
	// DefaultMarketMaxAgeDays with a market part, DefaultRareGoodsMaxAgeDays
	// with HomeRareGoods and DefaultShipsAndModulesMaxAgeDays with ships or
	// modules. A query with none of these does not use it.
	MaxAgeDays int

	// StationName asks for stations of this name. A caller writes it as it
	// likes; Service replaces it with the first of the source's spellings
	// that match it before searching. Empty means any station.
	StationName string
	// StationSpellings holds every spelling of StationName the search is
	// for, StationName among them: stations may carry one name in several
	// spellings. Service replaces whatever a query brings with every
	// spelling the source's lookup returned that matches the name; a caller
	// leaves it empty. It is exported so that a test of a source can build a
	// query with several spellings. Read it through SearchedStationNames.
	StationSpellings []string
	// ReferenceSystemOnly asks only for stations in the reference system
	// itself. verifyInReference holds the rule.
	ReferenceSystemOnly bool

	// ControllingFaction asks for stations this minor faction controls. A
	// caller writes it as it likes; Service resolves it to the source's own
	// spellings before searching (see Service.resolveFactionName), holds the
	// first in it and every one in FactionSpellings. Empty means any.
	ControllingFaction string
	// FactionSpellings holds every spelling of the named faction the search
	// is for. Service replaces whatever a query brings with its own; a
	// caller leaves it empty. Read it through SearchedFactionNames.
	FactionSpellings FactionSpellings

	// Governments asks for stations whose controlling faction has any of
	// these governments; empty means any.
	Governments []Government
	// Allegiances asks for stations whose controlling faction has any of
	// these allegiances, of AllStationAllegiances; empty means any.
	// AllegianceIndependent asks for a station the source gives no allegiance
	// at all (Station.HasNoAllegiance), which a source cannot ask for beside
	// another, so Normalize refuses it with any other.
	Allegiances []Allegiance
	// BodyName asks for stations on the surface of the body of this name. A
	// caller writes it as it likes; Service replaces it with the first of the
	// source's spellings before searching. Empty means any station. The
	// source names no body for a station in space, so none is found by one.
	BodyName string
	// NamedBodies holds every body BodyName was resolved to. Service replaces
	// whatever a query brings with its own (see Service.resolveBody); a
	// caller leaves it empty. It is exported so that a test of a source can
	// build a query with one.
	NamedBodies []NamedBody
	// StationTypes asks for stations of any of these types; empty means any.
	// It narrows the stations of the default class, and leaves the fleet
	// carriers and settlements the two switches add as they are (see
	// IncludesStation).
	StationTypes []StationType
	// ProhibitedCommodity asks for stations the source lists as prohibiting
	// this commodity. A caller writes it as it likes; Service replaces it
	// with the source's exact spelling, from its list for
	// VocabProhibitedCommodity, before searching. Empty means any.
	ProhibitedCommodity string
	// UpdatedAfter asks for stations whose record the source last updated at
	// or after this time and no later than now; the zero time means any. Only
	// Service turns it into a window, from its clock (see UpdatedWindow).
	UpdatedAfter time.Time
	// CarrierDockingAccesses asks that a fleet carrier have any of these
	// docking accesses, by Station.DockingAccess; empty means any. It narrows
	// the fleet carriers alone and leaves every other station, so Normalize
	// refuses it without IncludeFleetCarriers. No source is ever handed it:
	// Service leaves the other carriers out itself, once the page is verified
	// (see StationPage.CarrierScan).
	CarrierDockingAccesses []CarrierDockingAccess
	// Visits asks for stations whose visit figures meet every one of these
	// limits, each figure given once; empty means any. A row shows the figures
	// they name, in their order, and no other (Station.Visits).
	Visits []VisitLimit

	// window is the span the data the query asks about must lie in. One is
	// enough: Normalize refuses a market part or HomeRareGoods with ships or
	// modules, and either of the first two with the other, and the shipyard
	// and outfitting data share MaxAgeDays. Only Service sets it,
	// from its clock, so no caller can run such a search without one or with
	// one of its own.
	window TimeWindow
	// updated is the span a row's record must have been updated in: from
	// UpdatedAfter to now, both in UTC. Only Service sets it, from its clock,
	// so no caller can run a search by UpdatedAfter without one or with one
	// of its own. Read it through UpdatedWindow.
	updated TimeWindow
	// wholeMarket asks for every entry of each row's market, with its
	// category, and has no freshness window: the market is shown whatever
	// its age, with its age. Only Service.StationMarket sets it, on a query
	// of one row, and Service.Stations clears it, so no caller can ask a page
	// of rows for whole markets. Read it through WholeMarket.
	wholeMarket bool
}

// WholeMarket reports whether q asks for every entry of each row's market,
// with its category (Station.MarketEntries). Only Service.StationMarket
// builds such a query. A source reads its rows' whole markets only when it
// holds; VerifyStations rejects market entries on a row of any other query.
func (q StationQuery) WholeMarket() bool {
	return q.wholeMarket
}

// ReadsProhibitedCommodities reports whether q's rows show the goods the
// source lists each station as prohibiting (Station.ProhibitedCommodities),
// or are filtered by them. It is the one rule of which queries read them: a
// source reads a row's prohibited goods only when it holds, and
// VerifyStations rejects prohibited goods on a row of any other query. Two
// queries read them: the whole-market query (WholeMarket), which shows them,
// and a query with a ProhibitedCommodity, whose rows verification reads them
// on. Only the whole-market query reads the whole market.
func (q StationQuery) ReadsProhibitedCommodities() bool {
	return q.wholeMarket || q.ProhibitedCommodity != ""
}

// UpdatedWindow returns the span the record of q's results must have been
// updated in, and whether q has one: from UpdatedAfter to the clock's now,
// both in UTC. Only Service sets it, for a query with an UpdatedAfter, and
// never one that holds no whole second: such a query that did not come from
// Service has none, and no source may search with it.
func (q StationQuery) UpdatedWindow() (TimeWindow, bool) {
	return recordWindow(q.UpdatedAfter, q.updated)
}

// MatchesRareGood reports whether o, an entry of a station's market, answers
// a query for the stations rare goods come from: it is a rare good that comes
// from the station (MarketOffer.IsHomeRareGood) and meets all that q's
// RareGood gives. It is the one place the rule is written: VerifyStations
// checks rows with it, and Service keeps a row's rare goods by it.
func (q StationQuery) MatchesRareGood(o MarketOffer) bool {
	return o.IsHomeRareGood() && (q.RareGood == nil || q.RareGood.matches(o))
}

// matchesShip reports whether o answers q for the ship named name: an offer
// for that ship at a price within MaxShipPrice.
func (q StationQuery) matchesShip(name string, o ShipOffer) bool {
	return o.Name == name && offeredAtMost(o.Price, q.MaxShipPrice)
}

// AsksForNoAllegiance reports whether q asks for the stations the source
// gives no allegiance, which is what AllegianceIndependent means among
// Allegiances. A source asks for them in a way of its own: independent is no
// word it can be asked for.
func (q StationQuery) AsksForNoAllegiance() bool {
	return slices.Contains(q.Allegiances, AllegianceIndependent)
}

// admitsAllegiance reports whether s meets q's Allegiances: for
// AllegianceIndependent a station the source gives no allegiance, and for any
// other the station's own. A station whose word is the source's Independent is
// given one, so it meets neither.
func (q StationQuery) admitsAllegiance(s Station) bool {
	switch {
	case len(q.Allegiances) == 0:
		return true
	case s.HasNoAllegiance():
		return q.AsksForNoAllegiance()
	default:
		return s.Allegiance != "" && s.Allegiance != AllegianceIndependent && slices.Contains(q.Allegiances, s.Allegiance)
	}
}

// SearchedBodyNames returns the spellings of the body name q searches for
// (see spellingsOf). VerifyStations checks a row's Body against it. A source
// asks by the ids of NamedBodies.
func (q StationQuery) SearchedBodyNames() []string {
	return spellingsOf(q.BodyName, q.NamedBodies)
}

// holdsAWholeSecond reports whether w holds a time of a whole second: the
// first whole second at or after its start is not after its end. A source's
// times have no fraction of a second, and a range of whole seconds moved
// inward from w would be inverted otherwise.
func holdsAWholeSecond(w TimeWindow) bool {
	start := w.From.Truncate(time.Second)
	if start.Before(w.From) {
		start = start.Add(time.Second)
	}
	return !start.After(w.To)
}

// SearchedStationNames returns the spellings of the station name q searches
// for, in order: StationSpellings when it holds any, and otherwise StationName
// alone, as Normalize leaves a query no Service prepared. It returns nil when
// q asks for any station. stationNames holds the rule, for a system query's
// station too; a source builds its name filter from it and VerifyStations
// checks rows against it. The caller may change the slice.
func (q StationQuery) SearchedStationNames() []string {
	return stationNames(q.StationName, q.StationSpellings)
}

// stationNames is the rule of SearchedStationNames of a station and a system
// query, for the station name name and its spellings.
func stationNames(name string, spellings []string) []string {
	switch {
	case name == "":
		return nil
	case len(spellings) == 0:
		return []string{name}
	default:
		return slices.Clone(spellings)
	}
}

// SearchedFactionNames returns the spellings of name, a faction q names, that
// q searches for (see FactionSpellings.Of). A source builds its controlling
// faction filter from it and VerifyStations checks rows against it. The
// caller may change the slice.
func (q StationQuery) SearchedFactionNames(name string) []string {
	return q.FactionSpellings.Of(name)
}

// MarketWindow returns the span the market data of q's results must lie in,
// and whether q has one. Only Service sets it, for a query with a market
// part or HomeRareGoods: such a query that did not come from Service has
// none, and no source may search with it.
func (q StationQuery) MarketWindow() (TimeWindow, bool) {
	return q.windowIf(q.Market != nil || q.HomeRareGoods)
}

// ShipyardWindow returns the span the shipyard data of q's results must lie
// in, and whether q has one. Only Service sets it, for a query with ships.
func (q StationQuery) ShipyardWindow() (TimeWindow, bool) {
	return q.windowIf(len(q.Ships) > 0)
}

// OutfittingWindow returns the span the outfitting data of q's results must
// lie in, and whether q has one. Only Service sets it, for a query with
// modules.
func (q StationQuery) OutfittingWindow() (TimeWindow, bool) {
	return q.windowIf(len(q.Modules) > 0)
}

// windowIf returns q's window when q asks for the data it covers and has
// one.
func (q StationQuery) windowIf(asks bool) (TimeWindow, bool) {
	if !asks || q.window.From.IsZero() {
		return TimeWindow{}, false
	}
	return q.window, true
}

// needsWindow reports whether q asks for data that must be fresh: a market
// part, HomeRareGoods, ships or modules.
func (q StationQuery) needsWindow() bool {
	return q.Market != nil || q.HomeRareGoods || len(q.Ships) > 0 || len(q.Modules) > 0
}

// IncludesClass reports whether q's results may hold stations of class c:
// fleet carriers only when IncludeFleetCarriers is set, settlements only
// when IncludeSettlements is set, and every other class always. This is the
// one place the class rule is written: IncludesStation reads it, and
// SystemQuery.MatchesStation reads it for a query that includes neither.
func (q StationQuery) IncludesClass(c StationClass) bool {
	switch c {
	case ClassFleetCarrier:
		return q.IncludeFleetCarriers
	case ClassSettlement:
		return q.IncludeSettlements
	default:
		return true
	}
}

// IncludesStation reports whether a station of class c and type t may be in
// q's results: a fleet carrier only when IncludeFleetCarriers is set, a
// settlement only when IncludeSettlements is set (see IncludesClass), and any
// other station when StationTypes is empty or holds t. A station of a type
// the domain does not know, t empty, is so admitted only when StationTypes is
// empty. So StationTypes narrows the stations of the default class, and the
// two switches add carriers and settlements to the types given. This is the
// one place the rule is written; a source builds its type list from it and
// VerifyStations checks rows against it.
func (q StationQuery) IncludesStation(c StationClass, t StationType) bool {
	switch c {
	case ClassFleetCarrier, ClassSettlement:
		return q.IncludesClass(c)
	}
	return len(q.StationTypes) == 0 || (t != "" && slices.Contains(q.StationTypes, t))
}

// Station is one row of a station search.
type Station struct {
	MarketID       uint64
	Name           string
	Type           string // the source's own type name, for display
	Class          StationClass
	SystemName     string
	DistanceLY     float64
	ArrivalLS      float64
	Planetary      bool
	LargestPad     PadSize
	Services       []StationService // the ones the domain knows; others are dropped
	MaterialTrader MaterialTrader   // empty when the station has none
	TechBroker     TechBroker       // empty when the station has none
	// ControllingFaction is what the source names as controlling the
	// station, in its own spelling: most often a minor faction, though it
	// need not be one of the system's. Empty when the source gives none.
	ControllingFaction string
	// Government is the government of what controls the station, as the
	// domain's value; empty when the source gives none, or one the domain
	// does not know.
	Government Government
	// Allegiance is the allegiance of what controls the station, as the
	// domain's value; empty when the source gives none, as it does for nearly
	// every station of an independent faction, or one the domain does not
	// know, which UnknownAllegiance then holds. HasNoAllegiance tells the two
	// apart.
	Allegiance Allegiance
	// UnknownAllegiance is the source's own word for an allegiance the domain
	// does not know, and empty otherwise.
	UnknownAllegiance string
	// Body is the source's name for the body a station on a planet's surface
	// is on; empty when the source gives none.
	Body string
	// StationType is the station's type as the domain's value; empty for a
	// type the domain does not know, the fleet carrier's and the settlement's
	// among them. Type keeps the source's own name.
	StationType StationType
	// CarrierDockingAccess is the source's word for who may dock at a fleet
	// carrier, as the domain's value; empty when the source gives none, or
	// one the domain does not know. A source never writes DockingUnknown.
	// Read it through DockingAccess, which holds the rule.
	CarrierDockingAccess CarrierDockingAccess
	UpdatedAt            time.Time

	// Market is the station's offer for the commodity the query asked
	// about, and nothing else, with the source's marks of a rare good. It is
	// nil when the query has no market part, or when the station's market
	// does not list that commodity.
	Market *MarketOffer
	// RareGoods are the station's offers that the source marks both as a
	// rare good and as coming from this station (MarketOffer.IsHomeRareGood),
	// in the source's order, and nothing else. Nil for a query without
	// HomeRareGoods. A source returns every such offer; Service keeps at most
	// MaxRareGoods of them, the first.
	RareGoods []MarketOffer
	// RareGoodsOmitted is how many such offers Service left out of RareGoods
	// to keep within MaxRareGoods.
	RareGoodsOmitted int
	// MarketUpdatedAt is when the station's market data was last updated.
	MarketUpdatedAt time.Time
	// MarketEntries is every entry of the station's market, each with its
	// category, in the source's order, for a query that asks for the whole
	// market (StationQuery.WholeMarket), and nil for any other. It is empty
	// when the source holds no market for the station. Service.StationMarket
	// moves the entries for sale or wanted into StationMarket.Commodities and
	// leaves it nil on the station it returns.
	MarketEntries []MarketEntry
	// ProhibitedCommodities are the goods the source lists the station as
	// prohibiting, as the source names them, in its order, none of them empty
	// or only spaces, for a query that reads them
	// (StationQuery.ReadsProhibitedCommodities), and nil for any other. None
	// means that the source lists no prohibited goods for the station, which
	// never means that the station prohibits nothing: the source has such a
	// list for only some stations. Service.StationMarket keeps at most
	// MaxProhibitedCommodities of them, the first.
	ProhibitedCommodities []string
	// ProhibitedCommoditiesOmitted is how many prohibited goods Service left
	// out of ProhibitedCommodities to keep within MaxProhibitedCommodities.
	ProhibitedCommoditiesOmitted int

	// Ships are the station's offers for the ships the query asked for, and
	// nothing else. Service keeps one per ship, in the query's order. Nil
	// when the query asked for none.
	Ships []ShipOffer
	// ShipyardUpdatedAt is when the station's shipyard data was last updated.
	ShipyardUpdatedAt time.Time
	// Modules are the station's offers that answer the query's module
	// filters, and nothing else. Nil when the query asked for none. Service
	// keeps at most MaxModuleOffers of them.
	Modules []ModuleOffer
	// ModulesOmitted is how many offers answering the query's module filters
	// Service left out of Modules to keep within MaxModuleOffers.
	ModulesOmitted int
	// OutfittingUpdatedAt is when the station's outfitting data was last
	// updated.
	OutfittingUpdatedAt time.Time

	// Visits are the station's visit figures. For a query with visit limits
	// (StationQuery.Visits) a source gives each figure the limits name that it
	// has for the station, and leaves out one it has not, which is never a 0;
	// Service keeps those figures alone, in the order of the limits, and none
	// for any other query.
	Visits []VisitCount
	// SortValue is what the source sorted the row by, for a query sorted by any
	// order but distance and price and for no other, read from the field it
	// sorted by (see SortValue). By quantity it is the quantity of Market on
	// the query's side.
	SortValue SortValue
}

// sortValue returns s's SortValue, for the rules every sorted search shares.
func (s Station) sortValue() SortValue { return s.SortValue }

// visits returns the value the source gives for f, and whether it gives one.
func (s Station) visits(f VisitFigure) (float64, bool) {
	i := slices.IndexFunc(s.Visits, func(c VisitCount) bool { return c.Figure == f })
	if i < 0 {
		return 0, false
	}
	return s.Visits[i].Value, true
}

// HasNoAllegiance reports whether the source gives s no allegiance at all,
// neither one the domain knows nor another. That is what a search for the
// stations of AllegianceIndependent finds: nearly every station of an
// independent faction, and stations of other kinds, such as fleet carriers
// and construction sites, that have none either.
func (s Station) HasNoAllegiance() bool {
	return s.Allegiance == "" && s.UnknownAllegiance == ""
}

// DockingAccess returns who may dock at s, by the one rule the filter of
// StationQuery.CarrierDockingAccesses and every tool read. A station of any
// class but ClassFleetCarrier has none, the empty value, whatever a source
// gave for it. A fleet carrier has the source's word when that is one of
// AllCarrierDockingAccesses, and DockingUnknown otherwise, for no word and
// for one outside the set.
func (s Station) DockingAccess() CarrierDockingAccess {
	switch {
	case s.Class != ClassFleetCarrier:
		return ""
	case slices.Contains(AllCarrierDockingAccesses(), s.CarrierDockingAccess):
		return s.CarrierDockingAccess
	default:
		return DockingUnknown
	}
}

// StationPage is one page of a station search.
type StationPage struct {
	Reference System
	Stations  []Station
	// Total is how many stations matched the filters the source applied: with
	// CarrierDockingAccesses it is counted before Service left any fleet
	// carrier out.
	Total         int
	TotalIsCapped bool // the source stopped counting; Total is a lower bound
	Page, Limit   int

	// Market is the query's market part as the search ran it, with the
	// source's exact spelling of the commodity. Service fills it in, rows or
	// none; it is nil for a query with no market part.
	Market *MarketFilter
	// RareGood is the query's RareGood as the search ran it, with the
	// source's exact spelling of the commodity it names. Service fills it in,
	// rows or none; it is nil for a query with none.
	RareGood *RareGoodFilter
	// MaxAgeDays is the age limit, in days, the search ran with on the data the
	// query asks about (StationQuery.MaxAgeDays), the query's own or the
	// default. Service fills it in, rows or none; it is 0 for a query with no
	// market part, HomeRareGoods, ships or modules, which has none.
	MaxAgeDays int
	// NoSortValueFound says that the source has no value to sort by for any
	// station of the whole search, as SystemPage.NoSortValueFound does. Service
	// sets it, whatever the source set, from the first page as the source
	// returned it, before CarrierDockingAccesses left any carrier out; it is
	// false for a later page, for a page with no row and for a query sorted by
	// distance or price.
	NoSortValueFound bool
	// CarrierScan is set by Service only for a query with
	// CarrierDockingAccesses, and is nil otherwise, whatever the source set: a
	// caller reads whether carriers were left out by their docking access from
	// it, never from the query. Stations holds the Scanned - Dropped rows it
	// kept. A page that follows this one starts after the rows the source
	// returned, not after the rows kept. Both counts are 0 on the page of a
	// call for which no search was made.
	CarrierScan *AbsentScan
	// Unmapped are the source's notes of the values its lists for the
	// filters the search sent hold that its mapping lacks, of the
	// government, the material trader and the technology broker, in that
	// order; nil when there is none. Service bounds each (see
	// MaxUnmappedValues).
	Unmapped []UnmappedNote
}

// MaterialFilter asks for a body whose surface holds a raw material.
type MaterialFilter struct {
	// Name is the material's name. A caller writes it as it likes; Service
	// replaces it with the source's exact spelling before searching.
	Name string
	// MinPercent is the least share of the surface, in percent, from 0 to
	// MaxMaterialPercent. 0 asks only that the material is listed.
	MinPercent float64
}

// SignalFilter asks for a body with at least MinCount surface signals of one
// kind.
type SignalFilter struct {
	Kind     BodySignal
	MinCount int // 0 means DefaultMinCount
}

// HotspotFilter asks for a body with a ring that holds at least MinCount
// hotspots of one mineral. The count must be met by one ring: hotspots in two
// rings are not added together.
type HotspotFilter struct {
	// Mineral is the mineral's name. A caller writes it as it likes; Service
	// replaces it with the source's exact spelling before searching.
	Mineral  string
	MinCount int // 0 means DefaultMinCount
}

// BodyQuery is a search for bodies near a system: planets, moons and stars.
// A zero number or an empty value means "no limit" or "the default";
// Normalize fills in the defaults. Bodies are sorted by Sort: nearest first when
// it is left empty.
type BodyQuery struct {
	ReferenceSystem string
	MaxDistanceLY   float64 // 0 means no limit
	// BodyName asks for the body of this name. A caller writes it as it
	// likes; Service replaces it with the first of the source's spellings
	// before searching. Empty means any body.
	BodyName string
	// NamedBodies holds every body BodyName was resolved to, as
	// StationQuery.NamedBodies does. Read the names through
	// SearchedBodyNames.
	NamedBodies  []NamedBody
	BodyType     BodyType         // empty means either
	Landable     *bool            // nil means either
	Subtypes     []string         // a body of any of these kinds
	Materials    []MaterialFilter // every one must be met
	Signals      []SignalFilter   // every one must be met
	Hotspots     []HotspotFilter  // every one must be met, each in one of the body's rings
	RingTypes    []RingType       // the body has a ring of any of these types
	MaxGravityG  float64          // 0 means no limit
	MaxArrivalLS float64          // 0 means no limit
	// Genera asks for a body with any of these genera of organic life, up
	// to MaxGenera of them.
	Genera []Genus
	// Volcanism asks for a body with any of these kinds of volcanism. A
	// caller writes each as it likes; Service replaces it with the source's
	// exact spelling before searching.
	Volcanism []string
	// Atmospheres asks for a body with any of these atmospheres. A caller
	// writes each as it likes; Service replaces it with the source's exact
	// spelling before searching.
	Atmospheres []string
	// SystemPowerStates asks for a body in a system in any of these
	// Powerplay states.
	SystemPowerStates []PowerState
	// SystemControllingPowers asks for a body in a system controlled by any
	// of these Powers. A caller writes each as it likes; Service replaces it
	// with the source's exact spelling, after the query's other names,
	// before searching. A body's row carries no list of a system's Powers, so
	// a Power that is present without control is asked for with
	// SystemQuery.Powers, never here.
	SystemControllingPowers []string
	// UpdatedAfter asks for bodies whose record the source last updated at or
	// after this time and no later than now, as StationQuery.UpdatedAfter
	// does; the zero time means any.
	UpdatedAfter time.Time
	// ReferenceSystemOnly asks only for bodies in the reference system
	// itself. verifyInReference holds the rule.
	ReferenceSystemOnly bool
	// Sort is the order of the rows, of AllBodyOrders. An empty By means by
	// distance, and by distance an empty Direction means ascending, nearest
	// first; every other order needs a Direction, and five of them a Name (see
	// Normalize). Rows of one value stand nearest first, but for those of one
	// share, which stand in any order (see verifySorted). A source gives each
	// row's SortValue for every order but distance, and has none for some rows,
	// which stand last in both directions.
	Sort        SortOrder[BodyOrder]
	Limit, Page int // Limit 0 means DefaultLimit; Page is 0-based

	// updated is the window of UpdatedAfter. Only Service sets it (see
	// StationQuery). Read it through UpdatedWindow.
	updated TimeWindow
}

// UpdatedWindow returns the span the record of q's results must have been
// updated in, and whether q has one, as StationQuery.UpdatedWindow does.
func (q BodyQuery) UpdatedWindow() (TimeWindow, bool) {
	return recordWindow(q.UpdatedAfter, q.updated)
}

// SearchedBodyNames returns the spellings of the body name q searches for
// (see spellingsOf). A source builds its name filter from it and VerifyBodies
// checks rows against it. The caller may change the slice.
func (q BodyQuery) SearchedBodyNames() []string {
	return spellingsOf(q.BodyName, q.NamedBodies)
}

// ReadsGenera reports whether q's rows show the genera the source lists for
// each body (Body.Genera), or are filtered by them. It is the one rule of
// which queries read genera: a source decodes a row's genera only when it
// holds, and verification rejects genera on a row of any other query. Two
// queries read them: a query with Genera, and a query with a signal filter
// of the kind biological.
func (q BodyQuery) ReadsGenera() bool {
	return len(q.Genera) > 0 || slices.ContainsFunc(q.Signals, func(f SignalFilter) bool { return f.Kind == SignalBiological })
}

// Body is one row of a body search.
type Body struct {
	ID         uint64
	Name       string
	SystemName string
	Type       string // "Planet" or "Star", as the source names it
	// TypeValue is Type as the domain's value; empty for a type the domain
	// does not know.
	TypeValue  BodyType
	Subtype    string
	DistanceLY float64
	ArrivalLS  float64
	Landable   bool
	GravityG   float64 // 0 when the source gives none
	Volcanism  string  // the source's own name; empty when the source has none recorded
	Atmosphere string  // the source's own name; empty when the source gives none
	// SystemPowerState is the Powerplay state of the body's system; empty
	// when the source gives none, or one the domain does not know.
	SystemPowerState PowerState
	// SystemControllingPower is the source's own name for the Power that
	// controls the body's system; empty when the source gives none.
	SystemControllingPower string
	// Materials are the body's shares of the materials the query asked for,
	// in the source's order, which is alphabetical. Nil when the query asked
	// for none. A source returns every material it lists for the body;
	// Service cuts the list after verification.
	Materials []MaterialShare
	// Signals are the body's surface signals of the kinds the domain knows;
	// the source drops the others.
	Signals []SignalCount
	// Genera are the body's genera of organic life that the source lists, as
	// values of AllGenera, each once, in the source's order; a name the
	// source's mapping lacks is left out. Read only for a query that reads
	// genera (BodyQuery.ReadsGenera), and nil for any other. Nil also when
	// the source lists none.
	Genera []Genus
	// Rings are the body's rings that answer the query's ring types or
	// hotspot filters: each with only the hotspots of the minerals the query
	// asked for, or, when it asked for ring types and no mineral, with its most
	// numerous ones (see Ring.HotspotsOmitted). Nil when the query asked about
	// neither, whatever it sorts by. A source returns every ring with every
	// hotspot; Service cuts them after verification and keeps at most MaxRings.
	Rings []Ring
	// RingsOmitted is how many rings answering the query Service left out of
	// Rings to keep within MaxRings.
	RingsOmitted int
	UpdatedAt    time.Time
	// SortValue is what the source sorted the row by, for a query sorted by any
	// order but distance and for no other. A source reads it from its own record,
	// never from this row, which holds a 0 or an empty word where the source
	// gives nothing and lacks what the query did not ask about, such as the
	// material or the ring the row was sorted by.
	SortValue SortValue
}

// sortValue returns b's SortValue, for the rules every sorted search shares.
func (b Body) sortValue() SortValue { return b.SortValue }

// MaterialShare is the share of a body's surface one raw material makes up.
type MaterialShare struct {
	Name    string  // the source's exact name
	Percent float64 // in percent, from 0 to 100
}

// SignalCount is how many surface signals of one kind a body has.
type SignalCount struct {
	Kind  BodySignal
	Count int
}

// HotspotCount is how many hotspots of one mineral a ring has.
type HotspotCount struct {
	Mineral string // the source's exact name
	Count   int
}

// Ring is one of a body's rings.
type Ring struct {
	Name     string
	Type     RingType // empty when the source names a type the domain does not know
	Hotspots []HotspotCount
	// HotspotsOmitted is how many more kinds of hotspot the source lists for the
	// ring than Hotspots holds. Service sets it for a query with ring types and
	// no hotspot filter alone, whose rings keep their most numerous
	// MaxRingHotspots; it is 0 for any other, whose rings hold only the minerals
	// it asked for, whatever others the ring has.
	HotspotsOmitted int
}

// hotspots returns how many hotspots of mineral r has: the largest count r
// lists for it, or 0 when it lists none.
func (r Ring) hotspots(mineral string) int {
	most := 0
	for _, h := range r.Hotspots {
		if h.Mineral == mineral {
			most = max(most, h.Count)
		}
	}
	return most
}

// BodyPage is one page of a body search.
type BodyPage struct {
	Reference     System
	Bodies        []Body
	Total         int
	TotalIsCapped bool // the source stopped counting; Total is a lower bound
	Page, Limit   int
	// NoSortValueFound says that the source has no value to sort by for any
	// body of the whole search, as SystemPage.NoSortValueFound does. Service
	// sets it, whatever the source set.
	NoSortValueFound bool
	// Unmapped are the source's notes of the values its list of a system's
	// Powerplay state holds that its mapping lacks, when the search sent that
	// filter; nil when there is none. Service bounds each (see
	// MaxUnmappedValues).
	Unmapped []UnmappedNote
}

// SystemQuery is a search for star systems near a system. A zero number or
// an empty value means "no limit" or "the default"; Normalize fills in the
// defaults. Several values in one list mean any of them. Systems are sorted by
// Sort: nearest first when it is left empty.
type SystemQuery struct {
	ReferenceSystem string
	MaxDistanceLY   float64      // 0 means no limit
	Allegiances     []Allegiance // any of these
	Securities      []Security   // any of these
	// Governments and PrimaryEconomies ask for a system with any of these
	// governments, of AllSystemGovernments, and any of these primary
	// economies. A system the source gives no government, or no primary
	// economy, is found by no value: none is a value of the source's own.
	Governments      []Government
	PrimaryEconomies []Economy
	// FactionStates, FactionGovernments, FactionAllegiances and the two limits
	// of influence describe one minor faction of the system: all that is given
	// must be met by one and the same faction. Which faction that may be when
	// the query names some, SearchedConditionFactions says; MatchesFaction is
	// the whole rule.
	//
	// FactionStates asks that the faction be in any of these states. A caller
	// writes each as it likes; Service replaces it with the source's exact
	// spelling before searching.
	FactionStates []string
	// FactionGovernments and FactionAllegiances ask that the faction have any
	// of these governments, of AllFactionGovernments, and any of these
	// allegiances, of AllFactionAllegiances.
	FactionGovernments []Government
	FactionAllegiances []Allegiance
	// MinFactionInfluencePercent and MaxFactionInfluencePercent are the least
	// and the most influence of the faction, in percent, from 0 to
	// MaxInfluencePercent. nil means no limit.
	MinFactionInfluencePercent *float64
	MaxFactionInfluencePercent *float64
	// ControllingPowers asks for a system controlled by any of these Powers.
	// A caller writes each as it likes; Service replaces it with the source's
	// exact spelling before searching.
	ControllingPowers []string
	// Powers asks for a system whose list of Powers holds any of these,
	// whoever controls it. A caller writes each as it likes; Service replaces
	// it with the source's exact spelling before searching. The source's
	// list has been seen to leave out the Power that controls a system, so
	// a Power's own systems are asked for with ControllingPowers, never
	// with Powers.
	Powers        []string
	PowerStates   []PowerState // any of these
	MinPopulation int64        // 0 means no limit
	// PledgeRole asks for the systems of one role for a pledge to RolePower,
	// by the rule SystemInfo.RoleFor holds; empty means any. A role needs a
	// RolePower, and cannot be given with ControllingPowers; acquisition
	// cannot be given with PowerStates or Powers, and the other two roles not
	// with PowerStateUnoccupied (see Normalize). A source asks for it through
	// SearchedControllingPowers, SearchedPowers and SearchedPowerStates.
	PledgeRole PledgeRole
	// The three pairs of limits below are on the figures the source gives of
	// the controlling Power's hold on a system, as SystemInfo holds them. nil
	// means no limit, so a given 0 is one. A system no Power controls has no
	// such figure and is found by none of them (SystemInfo.HasControlFigures).
	//
	// MinPowerControlPercent and MaxPowerControlPercent are on the control
	// progress, in percent, from -MaxControlFigure to MaxControlFigure: the
	// figure can be below 0 and above 100.
	MinPowerControlPercent *float64
	MaxPowerControlPercent *float64
	// MinPowerReinforcement to MaxPowerUndermining are on the two counts of
	// points, from 0 to MaxControlFigure.
	MinPowerReinforcement *int64
	MaxPowerReinforcement *int64
	MinPowerUndermining   *int64
	MaxPowerUndermining   *int64
	// RolePower is the Power a role is for. A caller writes it as it likes;
	// Service replaces it with the source's exact spelling, resolving it with
	// the call's other names, before searching. Given without PledgeRole it
	// leaves no row out: Service marks every row with its role for it.
	RolePower string
	// StationService, StationName, MaxStationArrivalLS and StationLargePadOnly
	// describe one station of the system, of a class a station search includes
	// by default: all that is given must be met by one and the same station,
	// by the rule MatchesStation holds.
	//
	// StationService asks that the station offer this service; empty means
	// any. One service, because what several mean in one entry of the source's
	// filter is not settled.
	StationService StationService
	// StationName asks for a station of this name. A caller writes it as it
	// likes; Service replaces it with the first of the source's spellings that
	// match it before searching, and holds every one in StationSpellings, as
	// it does a station query's. Empty means any.
	StationName string
	// StationSpellings holds every spelling of StationName the search is for.
	// Service replaces whatever a query brings with its own; a caller leaves
	// it empty. Read it through SearchedStationNames.
	StationSpellings []string
	// MaxStationArrivalLS is how far from the arrival star the station may be,
	// in light seconds; 0 means no limit.
	MaxStationArrivalLS float64
	// StationLargePadOnly asks for a station with a large landing pad.
	StationLargePadOnly bool
	// FactionsPresent asks for a system where every one of these minor
	// factions is present, unlike the other lists. ControllingFaction asks
	// for a system this minor faction controls; empty means any. Together
	// they name at most MaxFactions different factions. A caller writes each
	// name as it likes; Service resolves each to the source's own spellings
	// before searching (see Service.resolveFactionName), holds the first in
	// the field and every one in FactionSpellings.
	FactionsPresent    []string
	ControllingFaction string
	// FactionsAbsent asks for a system where none of these minor factions is
	// present: at most MaxFactionsAbsent of them, none of them also named in
	// FactionsPresent or ControllingFaction. The source has no such filter,
	// so Service never hands it one: it runs the search without them and
	// leaves out of the page every row that lists one (see
	// Service.Systems). Each name is resolved as the other two are.
	FactionsAbsent []string
	// FactionSpellings holds every spelling of each named faction the search
	// is for. Service replaces whatever a query brings with its own; a
	// caller leaves it empty. Read it through SearchedFactionNames.
	FactionSpellings FactionSpellings
	// UpdatedAfter asks for systems whose record the source last updated at
	// or after this time and no later than now, as StationQuery.UpdatedAfter
	// does; the zero time means any.
	UpdatedAfter time.Time
	// ReferenceSystemOnly asks only for the reference system's own row.
	// verifyInReference holds the rule.
	ReferenceSystemOnly bool
	// Sort is the order of the rows, of AllSystemOrders. An empty By means by
	// distance, and by distance an empty Direction means ascending, nearest
	// first; every other order needs a Direction (see Normalize). Rows of one
	// value stand nearest first. A source gives each row's SortValue for every
	// order but distance, and has none for some rows, which stand last in both
	// directions.
	Sort        SortOrder[SystemOrder]
	Limit, Page int // Limit 0 means DefaultLimit; Page is 0-based

	// updated is the window of UpdatedAfter. Only Service sets it (see
	// StationQuery). Read it through UpdatedWindow.
	updated TimeWindow
}

// UpdatedWindow returns the span the record of q's results must have been
// updated in, and whether q has one, as StationQuery.UpdatedWindow does.
func (q SystemQuery) UpdatedWindow() (TimeWindow, bool) {
	return recordWindow(q.UpdatedAfter, q.updated)
}

// SearchedFactionNames returns the spellings of name, a faction q names, that
// q searches for (see FactionSpellings.Of). A source builds its faction
// filters from it and VerifySystems checks rows against it. The caller may
// change the slice.
func (q SystemQuery) SearchedFactionNames(name string) []string {
	return q.FactionSpellings.Of(name)
}

// SearchedConditionFactions returns the names one of which a faction must have
// to meet q's conditions on one faction: every spelling of each of
// FactionsPresent, in order, when q names any, whoever controls the system;
// else those of ControllingFaction; and nil, any faction, when q names none. A
// source writes them beside the conditions, and MatchesFaction reads them.
func (q SystemQuery) SearchedConditionFactions() []string {
	if len(q.FactionsPresent) == 0 {
		return q.SearchedFactionNames(q.ControllingFaction)
	}
	var names []string
	for _, name := range q.FactionsPresent {
		names = appendOnce(names, q.SearchedFactionNames(name))
	}
	return names
}

// AsksOfOneFaction reports whether q has a condition that one faction of a
// system must meet: a state, a government, an allegiance or a limit of
// influence. A faction's name alone is none.
func (q SystemQuery) AsksOfOneFaction() bool {
	return len(q.FactionStates) > 0 || len(q.FactionGovernments) > 0 || len(q.FactionAllegiances) > 0 ||
		q.MinFactionInfluencePercent != nil || q.MaxFactionInfluencePercent != nil
}

// MatchesFaction reports whether f, a faction of row, is one of those that may
// meet q's conditions on one faction (see SearchedConditionFactions), the one
// that controls row when q names a controlling faction alone, and meets every
// one of them: a state by InAnyState, and the influence in percent. It is
// false for a query with no such condition. This is the one place the rule is
// written: VerifySystems checks rows with it and Service keeps a row's
// factions by it.
func (q SystemQuery) MatchesFaction(row SystemInfo, f FactionPresence) bool {
	if !q.AsksOfOneFaction() {
		return false
	}
	if names := q.SearchedConditionFactions(); names != nil {
		if !slices.Contains(names, f.Name) || len(q.FactionsPresent) == 0 && !row.ControlledBy(f) {
			return false
		}
	}
	return (len(q.FactionStates) == 0 || f.InAnyState(q.FactionStates)) &&
		(len(q.FactionGovernments) == 0 || slices.Contains(q.FactionGovernments, f.GovernmentValue)) &&
		(len(q.FactionAllegiances) == 0 || slices.Contains(q.FactionAllegiances, f.Allegiance)) &&
		withinLimits(f.Influence*100, q.MinFactionInfluencePercent, q.MaxFactionInfluencePercent)
}

// withinLimits reports whether v lies between least and most, each nil for no
// limit, give or take the tolerance. Both are percentages where v is one, so
// that the tolerance is a thousandth of a percent and not of the whole.
func withinLimits(v float64, least, most *float64) bool {
	return (least == nil || atLeast(v, *least)) && (most == nil || atMost(v, *most))
}

// SearchedStationNames returns the spellings of the station name q searches
// for, in order, as StationQuery.SearchedStationNames does; nil when q names no
// station. A source builds its filter from it and MatchesStation reads it. The
// caller may change the slice.
func (q SystemQuery) SearchedStationNames() []string {
	return stationNames(q.StationName, q.StationSpellings)
}

// AsksAboutStation reports whether q asks for a system with a station of some
// kind: one that offers a service, of a name, near the arrival star or with a
// large pad. Only then does a source return a row's Stations, and only then
// does a row have a matching one.
func (q SystemQuery) AsksAboutStation() bool {
	return q.StationService != "" || q.StationName != "" || q.MaxStationArrivalLS > 0 || q.StationLargePadOnly
}

// MatchesStation reports whether st, a station a system row embeds, answers
// what q asks of one station: q asks about a station (AsksAboutStation), st
// has a type, is of a class a station search includes by default
// (StationQuery.IncludesClass of a query that includes neither fleet carriers
// nor settlements), and meets every one of StationService, StationName,
// MaxStationArrivalLS and StationLargePadOnly that is given. A station with no
// type never answers: the source's filter on a station's type cannot match
// it. This is the one place the rule is written: VerifySystems checks rows
// with it, Service keeps a row's matching station by it, and a source builds
// its request from the same class rule and the same fields.
func (q SystemQuery) MatchesStation(st SystemStation) bool {
	if !q.AsksAboutStation() || st.Type == "" || !(StationQuery{}).IncludesClass(st.Class) {
		return false
	}
	names := q.SearchedStationNames()
	return (names == nil || slices.Contains(names, st.Name)) &&
		(q.StationService == "" || slices.Contains(st.Services, q.StationService)) &&
		(q.MaxStationArrivalLS == 0 || atMost(st.ArrivalLS, q.MaxStationArrivalLS)) &&
		(!q.StationLargePadOnly || st.LargestPad == PadLarge)
}

// FactionSpellings holds, for each minor faction a query names, every
// spelling of it the search is for, under the name the query holds, which is
// the first of them. The source's search matches a faction's name exactly,
// capitals included, so a named faction is searched for in every spelling
// the source's name lookup returned that matches it (see
// Service.resolveFactionName). Only Service fills it in.
type FactionSpellings map[string][]string

// Of returns the spellings of name that a search is for, in order: those s
// holds for it when it holds any, and otherwise name alone, as Normalize
// leaves a query no Service prepared. It returns nil for an empty name. This
// is the one place the rule is written: a source writes its faction filters
// from it, and verification reads a row against it. The caller may change
// the slice.
func (s FactionSpellings) Of(name string) []string {
	switch {
	case name == "":
		return nil
	case len(s[name]) == 0:
		return []string{name}
	default:
		return slices.Clone(s[name])
	}
}

// clone returns a copy of s that shares nothing with it, nil for none.
func (s FactionSpellings) clone() FactionSpellings {
	if len(s) == 0 {
		return nil
	}
	out := make(FactionSpellings, len(s))
	for name, spellings := range s {
		out[name] = slices.Clone(spellings)
	}
	return out
}

// SystemInfo is one row of a system search.
type SystemInfo struct {
	ID             uint64
	Name           string
	DistanceLY     float64
	Allegiance     Allegiance // empty when the source gives none, or one the domain does not know
	Government     string     // the source's own name, for display
	Security       Security   // empty when the source gives none, or one the domain does not know
	PrimaryEconomy string     // the source's own name, for display
	// GovernmentValue and PrimaryEconomyValue are the system's government and
	// primary economy as the domain's values, which verification reads; each
	// is empty when the source gives none, or one the domain does not know.
	// Government and PrimaryEconomy keep the source's own names either way.
	GovernmentValue     Government
	PrimaryEconomyValue Economy
	Population          int64
	// ControllingFaction is the source's own name for the minor faction that
	// controls the system; empty when it gives none. ControlledBy is the one
	// rule that reads a faction of the row against it.
	ControllingFaction string
	// Factions are the system's factions the query asked about: each faction
	// it names present and the row's controlling faction when it names one in
	// control; or, when it names none, those that meet its conditions on one
	// faction (SystemQuery.MatchesFaction); nil when it asked about no
	// faction. A source returns every faction it lists for the system; Service
	// cuts the list after verification and keeps at most MaxFactions (see
	// SystemQuery.keptFactions).
	Factions []FactionPresence
	// FactionsOmitted is how many more factions meet the query's conditions
	// on one faction, left out of Factions to keep within MaxFactions; 0 for a
	// query that names a faction, whose others are not counted.
	FactionsOmitted int
	// ControllingPower is the source's own name; empty without Powerplay.
	ControllingPower string
	// Powers are the Powers the source lists for the system, in its own
	// spelling. A source returns every one; Service keeps at most MaxPowers,
	// none with a name longer than MaxPowerNameChars (see keptPowers).
	Powers []string
	// PowersOmitted is how many Powers Service left out of Powers to keep
	// within MaxPowers and MaxPowerNameChars.
	PowersOmitted        int
	PowerState           PowerState // empty without Powerplay, or one the domain does not know
	PowerControlProgress float64    // as the source gives it; community tools read it as a fraction of the state's control points
	PowerReinforcement   int64      // the three figures are 0 when the source gives none (see HasControlFigures)
	PowerUndermining     int64
	// ConflictProgress is the source's figure of each Power's progress toward
	// taking the system, nil when it gives none; Spansh has been seen to give
	// it for a system in the unoccupied state alone, some of which also name
	// a controlling Power. A source returns every entry, in its own order;
	// Service keeps at most MaxConflictPowers, none with a name longer than
	// MaxPowerNameChars (see keptConflictProgress).
	ConflictProgress []PowerProgress
	// ConflictProgressOmitted is how many entries Service left out of
	// ConflictProgress to keep within MaxConflictPowers and
	// MaxPowerNameChars.
	ConflictProgressOmitted int
	// PledgeRole is the system's role for a pledge to the query's
	// RolePower, by RoleFor, worked out by Service after verification from
	// the row as the source returned it; empty when the row has none, or
	// when the query has no RolePower. A source leaves it empty.
	PledgeRole PledgeRole
	// Stations are the stations the source embeds in the system's record,
	// returned only for a query that asks about one
	// (SystemQuery.AsksAboutStation) and nil otherwise, so that no other search
	// reads them. Service drops them once the row is
	// verified, keeping MatchingStation and MatchingStations.
	Stations []SystemStation
	// MatchingStation is the station nearest the arrival star of those that
	// answer all the query asks of a station (see SystemQuery.MatchesStation),
	// and MatchingStations how many do. Service sets both after verification;
	// they are nil and 0 for a query that asks about no station. A source
	// leaves them empty.
	MatchingStation  *SystemStation
	MatchingStations int
	UpdatedAt        time.Time
	// SortValue is what the source sorted the row by, for a query sorted by
	// any order but distance and for no other. A source reads it from the
	// field it sorted by, so it is no value where the source gives none, also
	// where the row's own field then holds a 0, as the three control figures of
	// a system no Power controls do.
	SortValue SortValue
}

// sortValue returns s's SortValue, for the rules every sorted search shares.
func (s SystemInfo) sortValue() SortValue { return s.SortValue }

// SystemStation is a station a system row embeds: fewer facts than a row of a
// station search holds.
type SystemStation struct {
	MarketID uint64
	Name     string
	// Type is the source's own type name; empty when it gives none, and such
	// a station answers no query (see SystemQuery.MatchesStation).
	Type       string
	Class      StationClass
	ArrivalLS  float64
	LargestPad PadSize
	Services   []StationService // the ones the domain knows; others are dropped
}

// PowerProgress is one Power's conflict progress in a system: the Power in
// the source's spelling, and the figure as the source gives it, which
// community tools read as a fraction of what taking the system needs.
type PowerProgress struct {
	Power    string
	Progress float64
}

// ControlledBy reports whether f is the minor faction that controls s: f has
// a name, and it is s's ControllingFaction, as the source writes both. It is
// the one place the rule is written: Service keeps a row's controlling
// faction by it, and a tool marks the faction that controls a system by it.
func (s SystemInfo) ControlledBy(f FactionPresence) bool {
	return f.Name != "" && f.Name == s.ControllingFaction
}

// HasControlFigures reports whether the source gives s the three figures of a
// Power's hold on it, PowerControlProgress, PowerReinforcement and
// PowerUndermining: it does for a system a Power controls, and for no other,
// where a 0 says nothing.
func (s SystemInfo) HasControlFigures() bool { return s.ControllingPower != "" }

// FactionPresence is a minor faction's presence in a system.
type FactionPresence struct {
	Name  string
	State string // the faction's main state, in the source's own spelling
	// ActiveStates are the faction's active states, in the source's own
	// spelling; empty when the source gives none. Service keeps at most
	// MaxActiveStates of them in a row of a system search.
	ActiveStates []string
	// PendingStates and RecoveringStates are the faction's pending and
	// recovering states, in the source's own spelling; empty when the source
	// gives none. Service cuts neither.
	PendingStates    []string
	RecoveringStates []string
	Influence        float64 // a fraction of 1
	Government       string  // the source's own name, for display; empty when it gives none
	// GovernmentValue is the government as the domain's value, of
	// AllFactionGovernments, which verification reads; empty when the source
	// gives none, or one the domain does not know.
	GovernmentValue Government
	Allegiance      Allegiance // empty when the source gives none, or one the domain does not know
}

// InAnyState reports whether f is in any of states: its main state is one of
// them, or its active states include one. It is the one place the rule is
// written, and SystemQuery.MatchesFaction reads it. The source's filter is
// only known to match a faction's main state; accepting an active state as
// well keeps verification from rejecting correct data either way.
func (f FactionPresence) InAnyState(states []string) bool {
	return slices.Contains(states, f.State) || slices.ContainsFunc(f.ActiveStates, func(s string) bool {
		return slices.Contains(states, s)
	})
}

// SystemFactions is the answer to Service.SystemFactions: every minor faction
// of one system, none left out and none of a faction's lists cut.
type SystemFactions struct {
	System System // as resolved, with the source's own spelling
	// ControllingFaction is the source's own name for the minor faction that
	// controls the system; empty when it gives none. ControlledBy reads a
	// faction against it.
	ControllingFaction string
	// Factions are every faction the source lists for the system, each with
	// every state of its three lists, in order of influence, the highest
	// first, and in the source's order between equals. Nil when it lists none.
	Factions []FactionPresence
	// UpdatedAt is when the source's record of the system was last updated:
	// one time for the whole record. The source gives none for the factions
	// alone.
	UpdatedAt time.Time
}

// ControlledBy reports whether f is the minor faction that controls s's
// system, by the one rule SystemInfo.ControlledBy holds.
func (s SystemFactions) ControlledBy(f FactionPresence) bool {
	return SystemInfo{ControllingFaction: s.ControllingFaction}.ControlledBy(f)
}

// SystemPage is one page of a system search.
type SystemPage struct {
	Reference System
	Systems   []SystemInfo
	// Total is how many systems matched the filters the source applied: with
	// absent factions it is counted before Service left any system out.
	Total         int
	TotalIsCapped bool // the source stopped counting; Total is a lower bound
	Page, Limit   int
	// RolePower is the Power each row's PledgeRole is for, in the source's
	// spelling, set by Service from the query; empty when the query has no
	// RolePower, whatever the source set.
	RolePower string
	// Absent is set by Service only for a query that names absent factions,
	// and is nil otherwise, whatever the source set: a caller reads whether
	// absent factions were applied from it, never from the query. Systems
	// holds the Scanned - Dropped rows it kept. A page that follows this one
	// starts after the rows the source returned, not after the rows kept.
	Absent *AbsentScan
	// NoSortValueFound says that the source has no value to sort by for any
	// system of the whole search, not of this page alone, so the rows are in no
	// order of it. Service sets it, whatever the source set, from the first page
	// as the source returned it, before any row was left out; it is false for a
	// later page, which cannot tell, for a page with no row and for a query
	// sorted by distance.
	NoSortValueFound bool
	// Unmapped are the source's notes of the values its lists for the
	// filters the search sent hold that its mapping lacks, of the
	// allegiance, the security, the Powerplay state, the government and the
	// primary economy, in that order; nil when there is none. Service bounds
	// each (see MaxUnmappedValues).
	Unmapped []UnmappedNote
}

// AbsentScan counts what one page looked at and left out, for a filter that
// Service applies itself once the source's page is verified: the absent
// factions of a system search (SystemPage.Absent) and the docking accesses of
// a station search (StationPage.CarrierScan).
type AbsentScan struct {
	// Scanned is how many rows the source returned for the page, every one
	// of them verified; Dropped is how many of those Service left out: the
	// systems that list an absent faction, or the fleet carriers of a docking
	// access that was not asked for.
	Scanned, Dropped int
}

// StarQuery is a search for stars near a system. A zero number or an empty
// value means "no limit" or "the default"; Normalize fills in the defaults.
// Stars are sorted by Sort: nearest first when it is left empty.
type StarQuery struct {
	ReferenceSystem string
	MaxDistanceLY   float64 // 0 means no limit
	// StarName asks for the star of this name. A caller writes it as it
	// likes; Service replaces it with the first of the source's spellings
	// before searching. The source's lookup does not tell a star from a
	// planet, so a planet's name resolves and finds nothing. Empty means any
	// star.
	StarName string
	// NamedBodies holds every body StarName was resolved to, as
	// StationQuery.NamedBodies does. Read the names through
	// SearchedBodyNames.
	NamedBodies []NamedBody
	Kinds       []StarKind // a star of any of these kinds; empty means any star
	// SpectralClasses and LuminosityClasses ask for a star of any of these
	// classes, each exactly as a row gives it, such as M5 and Va: M takes in
	// no M5, and V no Va. At most MaxStarClasses of each. A caller writes each
	// as it likes; Service replaces it with the source's exact spelling
	// before searching.
	SpectralClasses   []string
	LuminosityClasses []string
	// MainStarOnly asks only for the star a ship arrives at when it jumps
	// into the system.
	MainStarOnly bool
	MaxArrivalLS float64 // 0 means no limit
	// UpdatedAfter asks for stars whose record the source last updated at or
	// after this time and no later than now, as StationQuery.UpdatedAfter
	// does; the zero time means any.
	UpdatedAfter time.Time
	// ReferenceSystemOnly asks only for stars in the reference system
	// itself. verifyInReference holds the rule.
	ReferenceSystemOnly bool
	// Sort is the order of the rows, of AllStarOrders. An empty By means by
	// distance, and by distance an empty Direction means ascending, nearest
	// first; every other order needs a Direction, and one of them a Name (see
	// Normalize). Rows of one value stand nearest first. A source gives each row's
	// SortValue for every order but distance, and has none for some rows, which
	// stand last in both directions.
	Sort        SortOrder[StarOrder]
	Limit, Page int // Limit 0 means DefaultLimit; Page is 0-based

	// updated is the window of UpdatedAfter. Only Service sets it (see
	// StationQuery). Read it through UpdatedWindow.
	updated TimeWindow
}

// UpdatedWindow returns the span the record of q's results must have been
// updated in, and whether q has one, as StationQuery.UpdatedWindow does.
func (q StarQuery) UpdatedWindow() (TimeWindow, bool) {
	return recordWindow(q.UpdatedAfter, q.updated)
}

// SearchedBodyNames returns the spellings of the star's name q searches for
// (see spellingsOf). A source builds its name filter from it and VerifyStars
// checks rows against it. The caller may change the slice.
func (q StarQuery) SearchedBodyNames() []string {
	return spellingsOf(q.StarName, q.NamedBodies)
}

// Star is one row of a star search.
type Star struct {
	ID         uint64
	Name       string
	SystemName string
	// Kind is the star's kind. It is empty when the source names a subtype
	// the domain does not know.
	Kind            StarKind
	Subtype         string // the source's own name, such as "White Dwarf (DA) Star"
	SpectralClass   string // the source's own, such as "G2"; empty when it gives none
	LuminosityClass string // the source's own, such as "V"; empty when it gives none
	MainStar        bool   // true for the star a ship arrives at
	DistanceLY      float64
	ArrivalLS       float64
	UpdatedAt       time.Time
	// SortValue is what the source sorted the row by, as Body.SortValue is. Most
	// of what a star can be sorted by, such as its mass, no field of the row
	// holds.
	SortValue SortValue
}

// sortValue returns s's SortValue, for the rules every sorted search shares.
func (s Star) sortValue() SortValue { return s.SortValue }

// StarPage is one page of a star search.
type StarPage struct {
	Reference     System
	Stars         []Star
	Total         int
	TotalIsCapped bool // the source stopped counting; Total is a lower bound
	Page, Limit   int
	// NoSortValueFound says that the source has no value to sort by for any
	// star of the whole search, as SystemPage.NoSortValueFound does. Service
	// sets it, whatever the source set.
	NoSortValueFound bool
}
