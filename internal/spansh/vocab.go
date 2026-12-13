package spansh

import "github.com/Nick-Anderssohn/elite-mcp/internal/search"

// The value mappings between the search domain's closed sets and Spansh's
// strings. They live here and nowhere else. No string is written into a
// request unless Spansh's own list for its field contains it (see spansh.go).

// serviceNames is each station service's name in Spansh's services list.
// The Record Cleaner's name is Spansh's raw value UnderworldContact, written
// exactly so: Spansh gives it no other name, and EDDI and EDDiscovery read it
// as the Record Cleaner. Interstellar Factors, which the game's update
// 4.5.0.0 removed, is not mapped, so it is never sent, and a row that still
// lists it decodes without it.
var serviceNames = map[search.StationService]string{
	search.ServiceApexInterstellar:       "Apex Interstellar",
	search.ServiceBartender:              "Bartender",
	search.ServiceBlackMarket:            "Black Market",
	search.ServiceFrontlineSolutions:     "Frontline Solutions",
	search.ServiceMarket:                 "Market",
	search.ServiceMaterialTrader:         "Material Trader",
	search.ServiceOutfitting:             "Outfitting",
	search.ServicePioneerSupplies:        "Pioneer Supplies",
	search.ServiceRecordCleaner:          "UnderworldContact",
	search.ServiceRedemptionOffice:       "Redemption Office",
	search.ServiceRefuel:                 "Refuel",
	search.ServiceRepair:                 "Repair",
	search.ServiceRestock:                "Restock",
	search.ServiceSearchAndRescue:        "Search and Rescue",
	search.ServiceShipyard:               "Shipyard",
	search.ServiceTechnologyBroker:       "Technology Broker",
	search.ServiceUniversalCartographics: "Universal Cartographics",
	search.ServiceVistaGenomics:          "Vista Genomics",
}

// traderNames is each material trader kind's name in Spansh's
// material_trader list.
var traderNames = map[search.MaterialTrader]string{
	search.TraderRaw:          "Raw",
	search.TraderManufactured: "Manufactured",
	search.TraderEncoded:      "Encoded",
}

// brokerNames is each technology broker kind's name in Spansh's
// technology_broker list.
var brokerNames = map[search.TechBroker]string{
	search.BrokerGuardian: "Guardian",
	search.BrokerHuman:    "Human",
}

// classTypes is the station type that makes each class other than
// ClassStation. Every type not named here, including any type a game update
// adds, is ClassStation. Spansh's list also holds "Surface Settlement", a
// handful of old records under an old type name: it is a station like any
// other and needs no rule.
var classTypes = map[search.StationClass]string{
	search.ClassFleetCarrier: "Drake-Class Carrier",
	search.ClassSettlement:   "Settlement",
}

// locationRule is how a StationLocation becomes the is_planetary filter.
type locationRule struct {
	filter    bool // whether the location writes a filter at all
	planetary bool // the filter's value
}

// locationRules maps each location to its is_planetary filter. LocationAny
// writes none.
var locationRules = map[search.StationLocation]locationRule{
	search.LocationAny:       {},
	search.LocationOrbital:   {filter: true, planetary: false},
	search.LocationPlanetary: {filter: true, planetary: true},
}

// sortChoice is a station sort together with the trade side of the query's
// market part. side is empty for a query with no market part.
type sortChoice struct {
	sort search.StationSort
	side search.TradeSide
}

// sortRule is how one sort choice is written: by a field, or, when
// perCommodity is set, by a field of the query's commodity.
type sortRule struct {
	field, direction string
	perCommodity     bool
}

// key returns the sort key for r; commodity is the query's commodity, used
// only when r is per commodity.
func (r sortRule) key(commodity string) sortKey {
	if r.perCommodity {
		return byCommodity(r.field, r.direction, commodity)
	}
	return byField(r.field, r.direction)
}

// nearestFirst is the sort by distance from the reference system, nearest
// first: every distance sort of a station search, and the one sort of a body
// search, a system search and a star search.
var nearestFirst = sortRule{field: "distance", direction: "asc"}

// sortRules maps each sort choice the domain allows to Spansh's sort. It is
// the one sort table. A price sort depends on the side: the cheapest first
// when buying, the best-paying first when selling. There is no price sort
// without a market part.
var sortRules = map[sortChoice]sortRule{
	{search.SortDistance, ""}:              nearestFirst,
	{search.SortDistance, search.SideBuy}:  nearestFirst,
	{search.SortDistance, search.SideSell}: nearestFirst,
	{search.SortPrice, search.SideBuy}:     {field: "market_buy_price", direction: "asc", perCommodity: true},
	{search.SortPrice, search.SideSell}:    {field: "market_sell_price", direction: "desc", perCommodity: true},
}

// quantityFields maps each trade side to the part of a market entry its
// minimum quantity limits: the station's supply when the player buys, its
// demand when the player sells.
var quantityFields = map[search.TradeSide]quantityField{
	search.SideBuy:  quantitySupply,
	search.SideSell: quantityDemand,
}

// ratingNames is each module rating's letter in Spansh's modules rating
// list.
var ratingNames = map[search.ModuleRating]string{
	search.RatingA: "A",
	search.RatingB: "B",
	search.RatingC: "C",
	search.RatingD: "D",
	search.RatingE: "E",
	search.RatingF: "F",
	search.RatingG: "G",
	search.RatingH: "H",
	search.RatingI: "I",
}

// signalNames is each body signal kind's name in Spansh's bodies signals
// list. That list also names kinds the domain does not know, such as
// Planetary Mining Location, and every ring hotspot mineral.
var signalNames = map[search.BodySignal]string{
	search.SignalBiological: "Biological",
	search.SignalGeological: "Geological",
	search.SignalHuman:      "Human",
	search.SignalGuardian:   "Guardian",
	search.SignalThargoid:   "Thargoid",
	search.SignalOther:      "Other",
}

// ringTypeNames is each ring type's name in Spansh's bodies rings list.
var ringTypeNames = map[search.RingType]string{
	search.RingIcy:       "Icy",
	search.RingMetalRich: "Metal Rich",
	search.RingMetallic:  "Metallic",
	search.RingRocky:     "Rocky",
}

// allegianceNames is each allegiance's name in Spansh's systems allegiance
// list.
var allegianceNames = map[search.Allegiance]string{
	search.AllegianceAlliance:         "Alliance",
	search.AllegianceEmpire:           "Empire",
	search.AllegianceFederation:       "Federation",
	search.AllegianceIndependent:      "Independent",
	search.AllegiancePilotsFederation: "Pilots Federation",
	search.AllegianceThargoid:         "Thargoid",
	search.AllegianceGuardian:         "Guardian",
}

// securityNames is each security level's strings in Spansh's systems
// security list. Anarchy, Low, Medium and High have one each. Each of the
// three criminal levels the game's update 4.5.0.0 added has two: its new name,
// first, and its raw game text key, written with its $ and its ;. On
// 2026-12-12 Spansh's list held both, since Spansh gives a system the new name
// when it is next reported and keeps the raw key on a record not reported
// since. A search sends the new name, and the raw key while Spansh's list
// still holds it (mappedSpellings), and a row holding either decodes as the
// level. Any other value of the list is not mapped, so it is never sent, and a
// row holding one decodes with no security.
var securityNames = map[search.Security][]string{
	search.SecurityAnarchy:        {"Anarchy"},
	search.SecurityLow:            {"Low"},
	search.SecurityMedium:         {"Medium"},
	search.SecurityHigh:           {"High"},
	search.SecurityLowCriminal:    {"Low Criminal", "$GALAXY_MAP_SECURITY_low_criminal;"},
	search.SecurityMediumCriminal: {"Medium Criminal", "$GALAXY_MAP_SECURITY_medium_criminal;"},
	search.SecurityHighCriminal:   {"High Criminal", "$GALAXY_MAP_SECURITY_high_criminal;"},
}

// powerStateNames is each Powerplay state's name in Spansh's systems
// power_state list.
var powerStateNames = map[search.PowerState]string{
	search.PowerStateExploited:  "Exploited",
	search.PowerStateFortified:  "Fortified",
	search.PowerStateStronghold: "Stronghold",
	search.PowerStateUnoccupied: "Unoccupied",
}

// starType is the value of Spansh's bodies type list that marks a star. Every
// star search asks for it, and every row of a star search's answer has it.
const starType = "Star"

// starSubtypes is the Spansh subtypes of each star kind, in Spansh's
// spelling: one kind to many subtypes. Each subtype belongs to exactly one
// kind, so a row's subtype names its kind. These were the 43 star subtypes in
// Spansh's subtype list on 2026-12-05. A kind's letter is a subtype's first
// letter only for the spectral classes: "MS-type Star" is a carbon star, not
// an M star.
var starSubtypes = map[search.StarKind][]string{
	search.StarO: {"O (Blue-White) Star"},
	search.StarB: {"B (Blue-White) Star", "B (Blue-White super giant) Star"},
	search.StarA: {"A (Blue-White) Star", "A (Blue-White super giant) Star"},
	search.StarF: {"F (White) Star", "F (White super giant) Star"},
	search.StarG: {"G (White-Yellow) Star", "G (White-Yellow super giant) Star"},
	search.StarK: {"K (Yellow-Orange) Star", "K (Yellow-Orange giant) Star"},
	search.StarM: {"M (Red dwarf) Star", "M (Red giant) Star", "M (Red super giant) Star"},

	search.StarBrownDwarf: {"L (Brown dwarf) Star", "T (Brown dwarf) Star", "Y (Brown dwarf) Star"},
	search.StarTTauri:     {"T Tauri Star"},
	search.StarHerbigAeBe: {"Herbig Ae/Be Star"},
	search.StarCarbon:     {"C Star", "CJ Star", "CN Star", "MS-type Star", "S-type Star"},
	search.StarWolfRayet: {
		"Wolf-Rayet Star", "Wolf-Rayet C Star", "Wolf-Rayet N Star", "Wolf-Rayet NC Star", "Wolf-Rayet O Star",
	},
	search.StarWhiteDwarf: {
		"White Dwarf (D) Star", "White Dwarf (DA) Star", "White Dwarf (DAB) Star", "White Dwarf (DAV) Star",
		"White Dwarf (DAZ) Star", "White Dwarf (DB) Star", "White Dwarf (DBV) Star", "White Dwarf (DBZ) Star",
		"White Dwarf (DC) Star", "White Dwarf (DCV) Star", "White Dwarf (DQ) Star",
	},
	search.StarNeutron:   {"Neutron Star"},
	search.StarBlackHole: {"Black Hole", "Supermassive Black Hole"},
}

// vocabFields is the value list that holds each open vocabulary's names.
// Hotspot minerals come from ring_signals, not from signals, which also
// holds the surface signal kinds. Power names come from controlling_power,
// and faction states from the states of minor_faction_presences. Station
// names have no list: search.VocabStation is resolved through
// FindStationNames, so Names refuses it.
var vocabFields = map[search.OpenVocabulary]listField{
	search.VocabCommodity:    fieldMarket,
	search.VocabShip:         fieldShips,
	search.VocabModule:       fieldModules,
	search.VocabMaterial:     fieldMaterials,
	search.VocabRingHotspot:  fieldRingSignals,
	search.VocabBodySubtype:  fieldSubtype,
	search.VocabVolcanism:    fieldVolcanism,
	search.VocabAtmosphere:   fieldAtmosphere,
	search.VocabPower:        fieldControllingPower,
	search.VocabFactionState: fieldFactionStates,
}

// classOf returns the class of a station of Spansh's type t.
func classOf(t string) search.StationClass {
	for class, typ := range classTypes {
		if t == typ {
			return class
		}
	}
	return search.ClassStation
}

// largestPad applies the pad rule: large when the station has a large pad;
// otherwise medium when it has a medium pad; otherwise small when it has a
// small pad; otherwise unknown. Some records, such as megaships, carry no pad
// counts at all.
func largestPad(hasLarge bool, medium, small int) search.PadSize {
	switch {
	case hasLarge:
		return search.PadLarge
	case medium > 0:
		return search.PadMedium
	case small > 0:
		return search.PadSmall
	default:
		return search.PadUnknown
	}
}

// reverse returns m with its keys and values swapped.
func reverse[K comparable](m map[K]string) map[string]K {
	r := make(map[string]K, len(m))
	for k, v := range m {
		r[v] = k
	}
	return r
}

// reverseMany returns m read the other way: each of a key's values maps to
// that key. m must be a partition, no value under two keys, as
// TestEveryStarSubtypeHasOneKind checks for starSubtypes.
func reverseMany[K comparable](m map[K][]string) map[string]K {
	r := make(map[string]K)
	for k, values := range m {
		for _, v := range values {
			r[v] = k
		}
	}
	return r
}

// The mappings read the other way, for decoding rows.
var (
	starKindsBySubtype = reverseMany(starSubtypes)

	servicesByName  = reverse(serviceNames)
	tradersByName   = reverse(traderNames)
	brokersByName   = reverse(brokerNames)
	ratingsByName   = reverse(ratingNames)
	signalsByName   = reverse(signalNames)
	ringTypesByName = reverse(ringTypeNames)

	allegiancesByName = reverse(allegianceNames)
	securitiesByName  = reverseMany(securityNames)
	powerStatesByName = reverse(powerStateNames)
)
