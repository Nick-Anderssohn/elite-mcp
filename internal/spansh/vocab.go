package spansh

import "github.com/Nick-Anderssohn/elite-mcp/internal/search"

// The value mappings between the search domain's closed sets and Spansh's
// strings. They live here and nowhere else. No string is written into a
// request unless Spansh's own list for its field contains it (see spansh.go).

// serviceNames is each station service's name in Spansh's services list.
var serviceNames = map[search.StationService]string{
	search.ServiceApexInterstellar:       "Apex Interstellar",
	search.ServiceBartender:              "Bartender",
	search.ServiceBlackMarket:            "Black Market",
	search.ServiceFrontlineSolutions:     "Frontline Solutions",
	search.ServiceInterstellarFactors:    "Interstellar Factors Contact",
	search.ServiceMarket:                 "Market",
	search.ServiceMaterialTrader:         "Material Trader",
	search.ServiceOutfitting:             "Outfitting",
	search.ServicePioneerSupplies:        "Pioneer Supplies",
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

// sortKeys maps each station sort to Spansh's sort key.
var sortKeys = map[search.StationSort]sortKey{
	search.SortDistance: {field: "distance", direction: "asc"},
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

// classIncluded reports whether q's results may hold stations of class c.
func classIncluded(q search.StationQuery, c search.StationClass) bool {
	switch c {
	case search.ClassFleetCarrier:
		return q.IncludeFleetCarriers
	case search.ClassSettlement:
		return q.IncludeSettlements
	default:
		return true
	}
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

// The mappings read the other way, for decoding rows.
var (
	servicesByName = reverse(serviceNames)
	tradersByName  = reverse(traderNames)
	brokersByName  = reverse(brokerNames)
)
