package spansh

import (
	"slices"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The value mappings between the search domain's closed sets and Spansh's
// strings. They live here and nowhere else. No string is written into a
// request unless Spansh's own list for its field contains it (see spansh.go).

// serviceNames is each station service's name in Spansh's services list.
// The Record Cleaner has one name, Record Cleaner: until some day between
// 2026-12-13 and 2026-12-18 Spansh listed it under the game's own symbol,
// UnderworldContact, which its list no longer holds and which no station was
// found under on 2026-12-18, so the old name is neither sent nor read.
// Interstellar Factors, which the game's update 4.5.0.0 removed, is not
// mapped, so it is never sent, and a row that still lists it decodes without
// it.
var serviceNames = map[search.StationService]string{
	search.ServiceApexInterstellar:       "Apex Interstellar",
	search.ServiceBartender:              "Bartender",
	search.ServiceBlackMarket:            "Black Market",
	search.ServiceFrontlineSolutions:     "Frontline Solutions",
	search.ServiceMarket:                 "Market",
	search.ServiceMaterialTrader:         "Material Trader",
	search.ServiceOutfitting:             "Outfitting",
	search.ServicePioneerSupplies:        "Pioneer Supplies",
	search.ServiceRecordCleaner:          "Record Cleaner",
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

// governmentNames is each station government's name in Spansh's stations
// government list. GovernmentCriminal is the government the game has shown as
// Criminal since its update 4.5.0.0, which Spansh and the game's symbol
// ($government_Anarchy;) still call Anarchy: it maps to Anarchy alone, since
// on 2026-12-12 Spansh's list held no second spelling of it. If Spansh
// renames it, a search by government is refused as for any renamed value, and
// the note of the list's values the mapping lacks names the new one (see
// coveredGovernment); the mapping waits for the owner. The same names, less
// those of the governments of stations alone, are the systems search's (see
// systemGovernmentNames).
var governmentNames = map[search.Government]string{
	search.GovernmentCommunism:        "Communism",
	search.GovernmentConfederacy:      "Confederacy",
	search.GovernmentCooperative:      "Cooperative",
	search.GovernmentCorporate:        "Corporate",
	search.GovernmentCriminal:         "Anarchy",
	search.GovernmentDemocracy:        "Democracy",
	search.GovernmentDictatorship:     "Dictatorship",
	search.GovernmentEngineer:         "Engineer",
	search.GovernmentFeudal:           "Feudal",
	search.GovernmentMegaconstruction: "Megaconstruction",
	search.GovernmentNone:             "None",
	search.GovernmentPatronage:        "Patronage",
	search.GovernmentPrison:           "Prison",
	search.GovernmentPrisonColony:     "Prison Colony",
	search.GovernmentPrivateOwnership: "Private Ownership",
	search.GovernmentTheocracy:        "Theocracy",
}

// systemGovernmentNames is each system government's name in Spansh's systems
// government list: the names of governmentNames, for the governments a system
// can have (search.AllSystemGovernments) alone, so a value means the same in
// both searches. The three governments of stations alone are not in it: the
// systems list does not hold them, and if it came to, a search by government
// would note them (see coveredSystemGovernment).
var systemGovernmentNames = namesFor(search.AllSystemGovernments(), governmentNames)

// factionGovernmentNames and factionAllegianceNames are each government's and
// each allegiance's name of a minor faction in Spansh's
// minor_faction_presences list: the names of governmentNames and
// allegianceNames for those a faction can have (search.AllFactionGovernments,
// search.AllFactionAllegiances) alone. Independent is a word like any other
// here. Neither list is covered (see coveredLists).
var (
	factionGovernmentNames = namesFor(search.AllFactionGovernments(), governmentNames)
	factionAllegianceNames = namesFor(search.AllFactionAllegiances(), allegianceNames)
)

// namesFor returns the part of names that belongs to values. A value names
// lacks is left out, as TestEveryDomainValueIsMapped would show.
func namesFor[T comparable](values []T, names map[T]string) map[T]string {
	out := make(map[T]string, len(values))
	for _, v := range values {
		if name, ok := names[v]; ok {
			out[v] = name
		}
	}
	return out
}

// economyNames is each economy's name in Spansh's systems primary_economy
// list: the domain's value is the name in lower case with _ for a space.
var economyNames = map[search.Economy]string{
	search.EconomyAgriculture:  "Agriculture",
	search.EconomyColony:       "Colony",
	search.EconomyExtraction:   "Extraction",
	search.EconomyHighTech:     "High Tech",
	search.EconomyIndustrial:   "Industrial",
	search.EconomyMilitary:     "Military",
	search.EconomyNone:         "None",
	search.EconomyRefinery:     "Refinery",
	search.EconomyService:      "Service",
	search.EconomyTerraforming: "Terraforming",
	search.EconomyTourism:      "Tourism",
}

// stationTypeNames is each station type's name in Spansh's stations type
// list: the domain's value is the name in lower case with _ for a space. The
// fleet carrier's type and the settlement's (classTypes) are not mapped: the
// domain has no station type for them, and a query adds those classes with
// its two switches.
var stationTypeNames = map[search.StationType]string{
	search.StationTypeAsteroidBase:               "Asteroid base",
	search.StationTypeCoriolisStarport:           "Coriolis Starport",
	search.StationTypeDockablePlanetStation:      "Dockable Planet Station",
	search.StationTypeDodecStarport:              "Dodec Starport",
	search.StationTypeMegaShip:                   "Mega ship",
	search.StationTypeOcellusStarport:            "Ocellus Starport",
	search.StationTypeOrbisStarport:              "Orbis Starport",
	search.StationTypeOutpost:                    "Outpost",
	search.StationTypePlanetaryConstructionDepot: "Planetary Construction Depot",
	search.StationTypePlanetaryOutpost:           "Planetary Outpost",
	search.StationTypePlanetaryPort:              "Planetary Port",
	search.StationTypeSpaceConstructionDepot:     "Space Construction Depot",
	search.StationTypeSurfaceSettlement:          "Surface Settlement",
}

// dockingAccessNames is each fleet carrier docking access's name in the
// carrier_docking_access of a station row, exactly as Spansh writes it, one
// name a value. search.DockingUnknown has no name: it stands for no value
// from Spansh, or for one this mapping lacks, and the domain alone decides it
// (search.Station.DockingAccess). The mapping is read only the other way, for
// decoding rows: the server never asks Spansh for a docking access.
var dockingAccessNames = map[search.CarrierDockingAccess]string{
	search.DockingAll:             "All",
	search.DockingFriends:         "Friends",
	search.DockingSquadron:        "Squadron",
	search.DockingSquadronFriends: "Squadron Friends",
	search.DockingNone:            "None",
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
// first: every distance sort of a station search, the one sort of a body search
// and a star search, and the second key of a system search by any order but
// distance, which puts rows of one value nearest first (see sortKeys).
var nearestFirst = sortRule{field: distanceField, direction: "asc"}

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

// marketFields maps each trade side to the parts of a market entry its
// minimum quantity and its price limit are about: the station's supply and
// buy price when the player buys, its demand and sell price when the player
// sells.
var marketFields = map[search.TradeSide]tradeFields{
	search.SideBuy:  {quantity: quantitySupply, price: priceBuy},
	search.SideSell: {quantity: quantityDemand, price: priceSell},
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

// genusNames is each genus's name in Spansh's bodies genuses list, one name a
// genus and no second spelling. Spansh's names are mostly the middle part of
// the game's symbol for the genus (Bacterial, Fungoids, Shrubs), not the
// game's English names the domain's values are written from (bacterium,
// fungoida, frutexa), so each is written out here exactly as the list spells
// it, capitals included: Spansh matches a name only in its own case. On
// 2026-12-14 the list held these 21 names and no name for Radicoida, which
// the domain therefore leaves out. The list is not covered (coveredLists): a
// name Spansh adds is caught by TestLiveBodyLists, which fails on a name of
// the list this mapping lacks.
var genusNames = map[search.Genus]string{
	search.GenusAleoida:          "Aleoids",
	search.GenusAmphora:          "Amphora Plants",
	search.GenusAnemone:          "Anemones",
	search.GenusBacterium:        "Bacterial",
	search.GenusBarkMounds:       "Bark Mounds",
	search.GenusBrainTrees:       "Brain Trees",
	search.GenusCactoida:         "Cactoids",
	search.GenusClypeus:          "Clypeus",
	search.GenusConcha:           "Conchas",
	search.GenusCrystallineShard: "Crystalline Shards",
	search.GenusElectricae:       "Electricae",
	search.GenusFonticulua:       "Fonticulus",
	search.GenusFrutexa:          "Shrubs",
	search.GenusFumerola:         "Fumerolas",
	search.GenusFungoida:         "Fungoids",
	search.GenusOsseus:           "Osseus",
	search.GenusRecepta:          "Recepta",
	search.GenusStratum:          "Stratum",
	search.GenusTuber:            "Tubers",
	search.GenusTubus:            "Tubus",
	search.GenusTussock:          "Tussocks",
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

// stationAllegianceNames is each allegiance's name in Spansh's stations
// allegiance list, for a search: the names of the systems' list, but for
// independent, which has none here on purpose. It asks for a station Spansh
// gives no allegiance (see noAllegiance), and Spansh's word Independent, which
// two stations have, is not that.
var stationAllegianceNames = namesFor(slices.DeleteFunc(search.AllStationAllegiances(), func(a search.Allegiance) bool {
	return a == search.AllegianceIndependent
}), allegianceNames)

// bodyTypeNames is each body type's name in Spansh's bodies type list. A moon
// is a Planet there.
var bodyTypeNames = map[search.BodyType]string{
	search.BodyTypePlanet: "Planet",
	search.BodyTypeStar:   starType,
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

// routeStyleNames is the route plotter's algorithm for each way to look for a
// route. The plotter keeps no value list to check one against; it honoured each
// of these on 2026-12-26.
var routeStyleNames = map[search.RouteStyle]string{
	search.StyleBeam:        "beam",
	search.StyleFuel:        "fuel",
	search.StyleFuelJumps:   "fuel_jumps",
	search.StyleGuided:      "guided",
	search.StyleOptimistic:  "optimistic",
	search.StylePessimistic: "pessimistic",
}

// injectionStrengths is the route plotter's injection_multiplier for each
// grade of FSD injection: what it multiplies the range of a jump by.
var injectionStrengths = map[search.InjectionGrade]float64{
	search.GradeBasic:    1.25,
	search.GradeStandard: 1.5,
	search.GradePremium:  2,
}

// vocabFields is the value list that holds each open vocabulary's names.
// Hotspot minerals come from ring_signals, not from signals, which also
// holds the surface signal kinds. Power names come from controlling_power,
// and faction states from the states of minor_faction_presences. Station
// names have no list: search.VocabStation is resolved through
// FindStationNames, so Names refuses it, and search.VocabBody likewise through
// FindBodies. The prohibited goods come from the name key of the stations
// search's prohibited_commodities list.
var vocabFields = map[search.OpenVocabulary]listField{
	search.VocabProhibitedCommodity: fieldProhibitedCommodities,
	search.VocabCommodity:           fieldMarket,
	search.VocabShip:                fieldShips,
	search.VocabModule:              fieldModules,
	search.VocabMaterial:            fieldMaterials,
	search.VocabRingHotspot:         fieldRingSignals,
	search.VocabBodySubtype:         fieldSubtype,
	search.VocabVolcanism:           fieldVolcanism,
	search.VocabAtmosphere:          fieldAtmosphere,
	search.VocabPower:               fieldControllingPower,
	search.VocabFactionState:        fieldFactionStates,
	search.VocabSpectralClass:       fieldSpectralClass,
	search.VocabLuminosityClass:     fieldLuminosityClass,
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
	generaByName    = reverse(genusNames)

	governmentsByName  = reverse(governmentNames)
	stationTypesByName = reverse(stationTypeNames)

	dockingAccessesByName = reverse(dockingAccessNames)

	allegiancesByName = reverse(allegianceNames)
	securitiesByName  = reverseMany(securityNames)
	powerStatesByName = reverse(powerStateNames)

	systemGovernmentsByName = reverse(systemGovernmentNames)
	economiesByName         = reverse(economyNames)

	factionGovernmentsByName = reverse(factionGovernmentNames)

	bodyTypesByName = reverse(bodyTypeNames)

	routeStylesByName = reverse(routeStyleNames)
)

// coveredList is the value list of a covered filter: one whose values the
// adapter maps from a closed set of the domain, and whose values the mapping
// lacks it notes on the page of a search that sends the filter (see
// noteUnmapped), so the answer can say that such a row is not found by the
// filter. A row holds no value of the domain's for it; only a system's
// government and primary economy are kept in Spansh's own word as well.
// unmapped gives the values of a list the mapping lacks, in the list's order,
// from the mapping read the other way, so a value any spelling of a domain
// value holds is mapped: for security, a criminal level's raw key as well as
// its new name.
type coveredList struct {
	field    listField
	unmapped func(list []string) []string
}

// unmappedBy returns the function that gives the values of a list that
// byName lacks, in the list's order.
func unmappedBy[T any](byName map[string]T) func([]string) []string {
	return func(list []string) []string {
		var out []string
		for _, v := range list {
			if _, ok := byName[v]; !ok {
				out = append(out, v)
			}
		}
		return out
	}
}

// The covered lists, and only they: a system search's allegiance, security,
// Powerplay state, government and primary economy; a body search's Powerplay
// state of the body's system; and a station search's government, material
// trader and technology broker. The lists of station services, body signals,
// station types, star kinds, ring types, module ratings and genera are not
// covered: the first four hold values the server leaves out on purpose, and a
// genus Spansh adds is caught by TestLiveBodyLists instead. Nor are a station's
// allegiance and a minor faction's government and allegiance: the first holds
// Frontline Solutions, the word of two stations, which would warn on every
// search by allegiance; TestLiveValueLists and TestLiveSystemLists log the
// words of the three the mappings lack.
var (
	coveredAllegiance       = coveredList{fieldAllegiance, unmappedBy(allegiancesByName)}
	coveredSecurity         = coveredList{fieldSecurity, unmappedBy(securitiesByName)}
	coveredPowerState       = coveredList{fieldPowerState, unmappedBy(powerStatesByName)}
	coveredSystemGovernment = coveredList{fieldSystemGovernment, unmappedBy(systemGovernmentsByName)}
	coveredPrimaryEconomy   = coveredList{fieldPrimaryEconomy, unmappedBy(economiesByName)}
	coveredSystemPowerState = coveredList{fieldSystemPowerState, unmappedBy(powerStatesByName)}
	coveredGovernment       = coveredList{fieldGovernment, unmappedBy(governmentsByName)}
	coveredMaterialTrader   = coveredList{fieldMaterialTrader, unmappedBy(tradersByName)}
	coveredTechnologyBroker = coveredList{fieldTechnologyBroker, unmappedBy(brokersByName)}
)

// coveredLists is every covered list, in the order of the notes of a system
// search, a body search and a station search.
var coveredLists = []coveredList{
	coveredAllegiance, coveredSecurity, coveredPowerState, coveredSystemGovernment, coveredPrimaryEconomy,
	coveredSystemPowerState,
	coveredGovernment, coveredMaterialTrader, coveredTechnologyBroker,
}
