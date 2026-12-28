package search

import "slices"

// StationService is a service a station offers.
type StationService string

// The station services, in the order AllStationServices returns them.
const (
	ServiceApexInterstellar       StationService = "apex_interstellar"
	ServiceBartender              StationService = "bartender"
	ServiceBlackMarket            StationService = "black_market"
	ServiceFrontlineSolutions     StationService = "frontline_solutions"
	ServiceMarket                 StationService = "market"
	ServiceMaterialTrader         StationService = "material_trader"
	ServiceOutfitting             StationService = "outfitting"
	ServicePioneerSupplies        StationService = "pioneer_supplies"
	ServiceRecordCleaner          StationService = "record_cleaner"
	ServiceRedemptionOffice       StationService = "redemption_office"
	ServiceRefuel                 StationService = "refuel"
	ServiceRepair                 StationService = "repair"
	ServiceRestock                StationService = "restock"
	ServiceSearchAndRescue        StationService = "search_and_rescue"
	ServiceShipyard               StationService = "shipyard"
	ServiceTechnologyBroker       StationService = "technology_broker"
	ServiceUniversalCartographics StationService = "universal_cartographics"
	ServiceVistaGenomics          StationService = "vista_genomics"
)

// AllStationServices returns every StationService in a fixed order. Each call
// returns a new slice.
func AllStationServices() []StationService {
	return []StationService{
		ServiceApexInterstellar,
		ServiceBartender,
		ServiceBlackMarket,
		ServiceFrontlineSolutions,
		ServiceMarket,
		ServiceMaterialTrader,
		ServiceOutfitting,
		ServicePioneerSupplies,
		ServiceRecordCleaner,
		ServiceRedemptionOffice,
		ServiceRefuel,
		ServiceRepair,
		ServiceRestock,
		ServiceSearchAndRescue,
		ServiceShipyard,
		ServiceTechnologyBroker,
		ServiceUniversalCartographics,
		ServiceVistaGenomics,
	}
}

// MaterialTrader is the kind of material a material trader deals in.
type MaterialTrader string

// The material trader kinds, in the order AllMaterialTraders returns them.
const (
	TraderRaw          MaterialTrader = "raw"
	TraderManufactured MaterialTrader = "manufactured"
	TraderEncoded      MaterialTrader = "encoded"
)

// AllMaterialTraders returns every MaterialTrader in a fixed order. Each call
// returns a new slice.
func AllMaterialTraders() []MaterialTrader {
	return []MaterialTrader{TraderRaw, TraderManufactured, TraderEncoded}
}

// TechBroker is the kind of technology broker.
type TechBroker string

// The technology broker kinds, in the order AllTechBrokers returns them.
const (
	BrokerGuardian TechBroker = "guardian"
	BrokerHuman    TechBroker = "human"
)

// AllTechBrokers returns every TechBroker in a fixed order. Each call returns
// a new slice.
func AllTechBrokers() []TechBroker {
	return []TechBroker{BrokerGuardian, BrokerHuman}
}

// StationLocation says whether a station is in space or on a planet's
// surface. LocationAny is the default.
type StationLocation string

// The station locations, in the order AllStationLocations returns them.
const (
	LocationAny       StationLocation = "any"
	LocationOrbital   StationLocation = "orbital"
	LocationPlanetary StationLocation = "planetary"
)

// AllStationLocations returns every StationLocation in a fixed order. Each
// call returns a new slice.
func AllStationLocations() []StationLocation {
	return []StationLocation{LocationAny, LocationOrbital, LocationPlanetary}
}

// StationClass is the broad class of a station. Fleet carriers and on-foot
// settlements are left out of a search unless it asks for them.
type StationClass string

// The station classes, in the order AllStationClasses returns them.
const (
	ClassStation      StationClass = "station"
	ClassFleetCarrier StationClass = "fleet_carrier"
	ClassSettlement   StationClass = "settlement"
)

// AllStationClasses returns every StationClass in a fixed order. Each call
// returns a new slice.
func AllStationClasses() []StationClass {
	return []StationClass{ClassStation, ClassFleetCarrier, ClassSettlement}
}

// CarrierDockingAccess says who may dock at a fleet carrier, as the source
// gives it. A station of any other class has none, the empty value.
// Station.DockingAccess is the one rule of which value a station has.
type CarrierDockingAccess string

// The docking accesses of a fleet carrier, in the order
// AllCarrierDockingAccesses returns them. The first five are the source's own
// words. DockingUnknown stands for no word from the source, or for one the
// domain does not know: it never means open, and it is not DockingNone, which
// is a word of the source's own.
const (
	DockingAll             CarrierDockingAccess = "all"
	DockingFriends         CarrierDockingAccess = "friends"
	DockingSquadron        CarrierDockingAccess = "squadron"
	DockingSquadronFriends CarrierDockingAccess = "squadron_friends"
	DockingNone            CarrierDockingAccess = "none"
	DockingUnknown         CarrierDockingAccess = "unknown"
)

// AllCarrierDockingAccesses returns every CarrierDockingAccess in a fixed
// order. Each call returns a new slice.
func AllCarrierDockingAccesses() []CarrierDockingAccess {
	return []CarrierDockingAccess{
		DockingAll, DockingFriends, DockingSquadron, DockingSquadronFriends, DockingNone, DockingUnknown,
	}
}

// Government is the government of what controls a station, most often a minor
// faction, or of a star system. The two searches have a closed set each:
// AllGovernments is the station search's, AllSystemGovernments the system
// search's, every value of which is one of the first with the same meaning.
// Each value is the source's name for the government in lower case with _ for
// a space, but GovernmentCriminal, the government the game has shown as
// Criminal since its update 4.5.0.0, which Spansh and the game's symbol still
// call Anarchy. No value is "anarchy": that word is a system's security level
// of no police (SecurityAnarchy). A minor faction's government and a system's
// are each held both as the source's own text, for display, and as the value
// (FactionPresence.Government and GovernmentValue, SystemInfo.Government and
// GovernmentValue).
type Government string

// The governments, in the order AllGovernments returns them.
const (
	GovernmentCommunism        Government = "communism"
	GovernmentConfederacy      Government = "confederacy"
	GovernmentCooperative      Government = "cooperative"
	GovernmentCorporate        Government = "corporate"
	GovernmentCriminal         Government = "criminal"
	GovernmentDemocracy        Government = "democracy"
	GovernmentDictatorship     Government = "dictatorship"
	GovernmentEngineer         Government = "engineer"
	GovernmentFeudal           Government = "feudal"
	GovernmentMegaconstruction Government = "megaconstruction"
	GovernmentNone             Government = "none"
	GovernmentPatronage        Government = "patronage"
	GovernmentPrison           Government = "prison"
	GovernmentPrisonColony     Government = "prison_colony"
	GovernmentPrivateOwnership Government = "private_ownership"
	GovernmentTheocracy        Government = "theocracy"
)

// AllGovernments returns every Government in a fixed order: the governments a
// station can have. Each call returns a new slice.
func AllGovernments() []Government {
	return []Government{
		GovernmentCommunism, GovernmentConfederacy, GovernmentCooperative, GovernmentCorporate,
		GovernmentCriminal, GovernmentDemocracy, GovernmentDictatorship, GovernmentEngineer,
		GovernmentFeudal, GovernmentMegaconstruction, GovernmentNone, GovernmentPatronage,
		GovernmentPrison, GovernmentPrisonColony, GovernmentPrivateOwnership, GovernmentTheocracy,
	}
}

// AllSystemGovernments returns every Government a star system can have, in a
// fixed order: AllGovernments less engineer, megaconstruction and private
// ownership, which are governments of stations alone. Each call returns a new
// slice.
func AllSystemGovernments() []Government {
	return []Government{
		GovernmentCommunism, GovernmentConfederacy, GovernmentCooperative, GovernmentCorporate,
		GovernmentCriminal, GovernmentDemocracy, GovernmentDictatorship, GovernmentFeudal,
		GovernmentNone, GovernmentPatronage, GovernmentPrison, GovernmentPrisonColony,
		GovernmentTheocracy,
	}
}

// AllFactionGovernments returns every Government a minor faction can have, in a
// fixed order: AllSystemGovernments less none and prison, which the source
// lists for no faction. Each call returns a new slice.
func AllFactionGovernments() []Government {
	return []Government{
		GovernmentCommunism, GovernmentConfederacy, GovernmentCooperative, GovernmentCorporate,
		GovernmentCriminal, GovernmentDemocracy, GovernmentDictatorship, GovernmentFeudal,
		GovernmentPatronage, GovernmentPrisonColony, GovernmentTheocracy,
	}
}

// Economy is a star system's primary economy: each value is the source's name
// for the economy in lower case with _ for a space.
type Economy string

// The economies, in the order AllEconomies returns them.
const (
	EconomyAgriculture  Economy = "agriculture"
	EconomyColony       Economy = "colony"
	EconomyExtraction   Economy = "extraction"
	EconomyHighTech     Economy = "high_tech"
	EconomyIndustrial   Economy = "industrial"
	EconomyMilitary     Economy = "military"
	EconomyNone         Economy = "none"
	EconomyRefinery     Economy = "refinery"
	EconomyService      Economy = "service"
	EconomyTerraforming Economy = "terraforming"
	EconomyTourism      Economy = "tourism"
)

// AllEconomies returns every Economy in a fixed order. Each call returns a new
// slice.
func AllEconomies() []Economy {
	return []Economy{
		EconomyAgriculture, EconomyColony, EconomyExtraction, EconomyHighTech,
		EconomyIndustrial, EconomyMilitary, EconomyNone, EconomyRefinery,
		EconomyService, EconomyTerraforming, EconomyTourism,
	}
}

// StationType is a type of station a station search can ask for: each the
// source's type name in lower case with _ for a space. The fleet carrier's
// type and the on-foot settlement's are not in the set: a query adds those
// classes with its two switches (see StationQuery.IncludesStation). A row's
// Station.Type stays the source's own name.
type StationType string

// The station types, in the order AllStationTypes returns them.
const (
	StationTypeAsteroidBase               StationType = "asteroid_base"
	StationTypeCoriolisStarport           StationType = "coriolis_starport"
	StationTypeDockablePlanetStation      StationType = "dockable_planet_station"
	StationTypeDodecStarport              StationType = "dodec_starport"
	StationTypeMegaShip                   StationType = "mega_ship"
	StationTypeOcellusStarport            StationType = "ocellus_starport"
	StationTypeOrbisStarport              StationType = "orbis_starport"
	StationTypeOutpost                    StationType = "outpost"
	StationTypePlanetaryConstructionDepot StationType = "planetary_construction_depot"
	StationTypePlanetaryOutpost           StationType = "planetary_outpost"
	StationTypePlanetaryPort              StationType = "planetary_port"
	StationTypeSpaceConstructionDepot     StationType = "space_construction_depot"
	StationTypeSurfaceSettlement          StationType = "surface_settlement"
)

// AllStationTypes returns every StationType in a fixed order. Each call
// returns a new slice.
func AllStationTypes() []StationType {
	return []StationType{
		StationTypeAsteroidBase, StationTypeCoriolisStarport, StationTypeDockablePlanetStation,
		StationTypeDodecStarport, StationTypeMegaShip, StationTypeOcellusStarport,
		StationTypeOrbisStarport, StationTypeOutpost, StationTypePlanetaryConstructionDepot,
		StationTypePlanetaryOutpost, StationTypePlanetaryPort, StationTypeSpaceConstructionDepot,
		StationTypeSurfaceSettlement,
	}
}

// PadSize is the largest landing pad a station has. It is used in results
// only.
type PadSize string

// The pad sizes, in the order AllPadSizes returns them.
const (
	PadSmall   PadSize = "small"
	PadMedium  PadSize = "medium"
	PadLarge   PadSize = "large"
	PadUnknown PadSize = "unknown"
)

// AllPadSizes returns every PadSize in a fixed order. Each call returns a new
// slice.
func AllPadSizes() []PadSize {
	return []PadSize{PadSmall, PadMedium, PadLarge, PadUnknown}
}

// StationSort is what a station search can be sorted by. The list is the station
// search's own, as SystemOrder is the system search's: an order added here
// touches no other search. A name ends with its unit where the figure has one;
// a name that starts with body_ is of the body a station on a surface stands
// on, and one that starts with system_ of the station's system.
type StationSort string

// The orders of a station search: by distance, by the two figures of a market
// part, then the rest by name.
const (
	SortDistance StationSort = "distance"
	// SortPrice is the price of the query's commodity on the side of its market
	// part. It alone but distance has a direction of its own, best first:
	// cheapest when buying, best-paying when selling.
	SortPrice StationSort = "price"
	// SortQuantity is the supply of the query's commodity when buying, and the
	// demand when selling (MarketOffer.For).
	SortQuantity StationSort = "quantity"

	StationSortAllegiance                  StationSort = "allegiance"
	StationSortArrivalLS                   StationSort = "arrival_ls"
	StationSortBodyGravity                 StationSort = "body_gravity_g" // in Earth gravities
	StationSortBodySubtype                 StationSort = "body_subtype"
	StationSortBodyType                    StationSort = "body_type"
	StationSortCarrierDockingAccess        StationSort = "carrier_docking_access"
	StationSortCarrierName                 StationSort = "carrier_name"
	StationSortControllingFaction          StationSort = "controlling_faction"
	StationSortControllingFactionInfluence StationSort = "controlling_faction_influence_percent"
	StationSortControllingFactionState     StationSort = "controlling_faction_state"
	StationSortEconomyShare                StationSort = "economy_share" // of the economy the order names
	StationSortGovernment                  StationSort = "government"
	StationSortLargePads                   StationSort = "large_pads"
	StationSortMarketUpdatedAt             StationSort = "market_updated_at"
	StationSortMaterialTrader              StationSort = "material_trader"
	StationSortMediumPads                  StationSort = "medium_pads"
	StationSortName                        StationSort = "name"
	StationSortOutfittingUpdatedAt         StationSort = "outfitting_updated_at"
	StationSortPrimaryEconomy              StationSort = "primary_economy"
	StationSortRealName                    StationSort = "real_name"
	StationSortSecondaryEconomy            StationSort = "secondary_economy"
	StationSortShipyardUpdatedAt           StationSort = "shipyard_updated_at"
	StationSortSmallPads                   StationSort = "small_pads"
	StationSortState                       StationSort = "station_state"
	StationSortSystem                      StationSort = "system"
	StationSortSystemControllingPower      StationSort = "system_controlling_power"
	StationSortSystemPopulation            StationSort = "system_population"
	StationSortSystemPowerState            StationSort = "system_power_state"
	StationSortSystemPowers                StationSort = "system_powers" // the lowest of the Powers ascending, the highest descending
	StationSortSystemPrimaryEconomy        StationSort = "system_primary_economy"
	StationSortSystemRegion                StationSort = "system_region"
	StationSortSystemSecondaryEconomy      StationSort = "system_secondary_economy"
	StationSortTechnologyBroker            StationSort = "technology_broker"
	StationSortTrending24h                 StationSort = StationSort(FigureTrending24h)
	StationSortType                        StationSort = "type"
	StationSortUpdatedAt                   StationSort = "updated_at"
	StationSortVisits12h                   StationSort = StationSort(FigureVisits12h)
	StationSortVisits24h                   StationSort = StationSort(FigureVisits24h)
	StationSortVisits30d                   StationSort = StationSort(FigureVisits30d)
	StationSortVisits6h                    StationSort = StationSort(FigureVisits6h)
	StationSortVisits7d                    StationSort = StationSort(FigureVisits7d)
	StationSortVisitsAllTime               StationSort = StationSort(FigureVisitsAllTime)
)

// AllStationSorts returns every StationSort in a fixed order: distance, then
// price and quantity, which need a market part (see NeedsMarket), then the rest
// by name. Each call returns a new slice.
func AllStationSorts() []StationSort {
	return []StationSort{
		SortDistance,
		SortPrice,
		SortQuantity,
		StationSortAllegiance,
		StationSortArrivalLS,
		StationSortBodyGravity,
		StationSortBodySubtype,
		StationSortBodyType,
		StationSortCarrierDockingAccess,
		StationSortCarrierName,
		StationSortControllingFaction,
		StationSortControllingFactionInfluence,
		StationSortControllingFactionState,
		StationSortEconomyShare,
		StationSortGovernment,
		StationSortLargePads,
		StationSortMarketUpdatedAt,
		StationSortMaterialTrader,
		StationSortMediumPads,
		StationSortName,
		StationSortOutfittingUpdatedAt,
		StationSortPrimaryEconomy,
		StationSortRealName,
		StationSortSecondaryEconomy,
		StationSortShipyardUpdatedAt,
		StationSortSmallPads,
		StationSortState,
		StationSortSystem,
		StationSortSystemControllingPower,
		StationSortSystemPopulation,
		StationSortSystemPowerState,
		StationSortSystemPowers,
		StationSortSystemPrimaryEconomy,
		StationSortSystemRegion,
		StationSortSystemSecondaryEconomy,
		StationSortTechnologyBroker,
		StationSortTrending24h,
		StationSortType,
		StationSortUpdatedAt,
		StationSortVisits12h,
		StationSortVisits24h,
		StationSortVisits30d,
		StationSortVisits6h,
		StationSortVisits7d,
		StationSortVisitsAllTime,
	}
}

// NeedsMarket reports whether only a query with a market part can be sorted by
// s, since s is a figure of the commodity it names. It is the one place the
// rule is written.
func (s StationSort) NeedsMarket() bool { return s == SortPrice || s == SortQuantity }

// StationSortsFor returns the orders a station query can be sorted by, in the
// order of AllStationSorts: every one with a market part, and without one
// those that need none (see NeedsMarket). Normalize refuses any other, and a
// tool lists what it takes from here. Each call returns a new slice.
func StationSortsFor(market bool) []StationSort {
	return slices.DeleteFunc(AllStationSorts(), func(s StationSort) bool { return s.NeedsMarket() && !market })
}

// NameVocabulary returns the open vocabulary of the names one of which s takes
// (SortOrder.Name), and "" for an order that takes none. It is the one place
// that says which orders of a station search take a name.
func (s StationSort) NameVocabulary() OpenVocabulary {
	if s == StationSortEconomyShare {
		return VocabEconomy
	}
	return ""
}

// VisitFigure is a figure the source gives of the visits to a station: how many
// there were in a stretch of time, or how they trend. The source does not say
// what it counts as a visit. Each is also an order of a station search.
type VisitFigure string

// The visit figures, in the order AllVisitFigures returns them.
const (
	FigureVisits6h      VisitFigure = "visits_6h"
	FigureVisits12h     VisitFigure = "visits_12h"
	FigureVisits24h     VisitFigure = "visits_24h"
	FigureVisits7d      VisitFigure = "visits_7d"
	FigureVisits30d     VisitFigure = "visits_30d"
	FigureVisitsAllTime VisitFigure = "visits_all_time"
	FigureTrending24h   VisitFigure = "trending_24h"
)

// AllVisitFigures returns every VisitFigure in a fixed order. Each call returns
// a new slice.
func AllVisitFigures() []VisitFigure {
	return []VisitFigure{
		FigureVisits6h, FigureVisits12h, FigureVisits24h, FigureVisits7d,
		FigureVisits30d, FigureVisitsAllTime, FigureTrending24h,
	}
}

// IsCount reports whether f counts visits, and so is a whole number:
// every figure but trending_24h.
func (f VisitFigure) IsCount() bool { return f != FigureTrending24h }

// SortDirection is which way an order runs. It means the same in every search
// that takes one.
type SortDirection string

// The directions, in the order AllSortDirections returns them.
const (
	SortAscending  SortDirection = "ascending"  // the lowest number, the earliest time or the first word first
	SortDescending SortDirection = "descending" // the highest, the latest or the last first
)

// AllSortDirections returns every SortDirection in a fixed order. Each call
// returns a new slice.
func AllSortDirections() []SortDirection {
	return []SortDirection{SortAscending, SortDescending}
}

// SystemOrder is what a system search can be sorted by. The list is the system
// search's own: another kind of search has another, with names of its own, so
// one added there touches nothing here. A name that is also a property of a
// row sorts by that property, and a name ends with its unit where the figure
// has one.
type SystemOrder string

// The orders of a system search: by distance, then the rest by name.
const (
	SystemOrderDistance                 SystemOrder = "distance"
	SystemOrderAllegiance               SystemOrder = "allegiance"
	SystemOrderBodyCount                SystemOrder = "body_count"
	SystemOrderControllingFaction       SystemOrder = "controlling_faction"
	SystemOrderControllingFactionState  SystemOrder = "controlling_faction_state"
	SystemOrderControllingPower         SystemOrder = "controlling_power"
	SystemOrderEstimatedMappingValue    SystemOrder = "estimated_mapping_value_cr"
	SystemOrderEstimatedScanValue       SystemOrder = "estimated_scan_value_cr"
	SystemOrderGovernment               SystemOrder = "government"
	SystemOrderLandmarkValue            SystemOrder = "landmark_value_cr"
	SystemOrderName                     SystemOrder = "name"
	SystemOrderNearestPopulatedDistance SystemOrder = "nearest_populated_distance_ly"
	SystemOrderPopulation               SystemOrder = "population"
	SystemOrderPowerControlPercent      SystemOrder = "power_control_percent"
	SystemOrderPowerReinforcement       SystemOrder = "power_reinforcement"
	SystemOrderPowerState               SystemOrder = "power_state"
	SystemOrderPowerUndermining         SystemOrder = "power_undermining"
	SystemOrderPowers                   SystemOrder = "powers"
	SystemOrderPrimaryEconomy           SystemOrder = "primary_economy"
	SystemOrderRegion                   SystemOrder = "region"
	SystemOrderSecondaryEconomy         SystemOrder = "secondary_economy"
	SystemOrderSecurity                 SystemOrder = "security"
	SystemOrderUpdatedAt                SystemOrder = "updated_at"
	SystemOrderX                        SystemOrder = "x_ly"
	SystemOrderY                        SystemOrder = "y_ly"
	SystemOrderZ                        SystemOrder = "z_ly"
)

// AllSystemOrders returns every SystemOrder in a fixed order: distance, the one
// a search has when it names none, then the rest by name. Each call returns a
// new slice.
func AllSystemOrders() []SystemOrder {
	return []SystemOrder{
		SystemOrderDistance,
		SystemOrderAllegiance,
		SystemOrderBodyCount,
		SystemOrderControllingFaction,
		SystemOrderControllingFactionState,
		SystemOrderControllingPower,
		SystemOrderEstimatedMappingValue,
		SystemOrderEstimatedScanValue,
		SystemOrderGovernment,
		SystemOrderLandmarkValue,
		SystemOrderName,
		SystemOrderNearestPopulatedDistance,
		SystemOrderPopulation,
		SystemOrderPowerControlPercent,
		SystemOrderPowerReinforcement,
		SystemOrderPowerState,
		SystemOrderPowerUndermining,
		SystemOrderPowers,
		SystemOrderPrimaryEconomy,
		SystemOrderRegion,
		SystemOrderSecondaryEconomy,
		SystemOrderSecurity,
		SystemOrderUpdatedAt,
		SystemOrderX,
		SystemOrderY,
		SystemOrderZ,
	}
}

// BodyOrder is what a body search can be sorted by. The list is the body
// search's own, as SystemOrder is the system search's. A name ends with its
// unit where the figure has one; one that starts with system_ is of the body's
// system, one that starts with ring_ or belt_ of its rings or belts.
type BodyOrder string

// The orders of a body search: by distance, then the rest by name.
const (
	BodyOrderDistance               BodyOrder = "distance"
	BodyOrderAge                    BodyOrder = "age_million_years"
	BodyOrderArgOfPeriapsis         BodyOrder = "arg_of_periapsis_deg"
	BodyOrderArrival                BodyOrder = "arrival_ls"
	BodyOrderAscendingNode          BodyOrder = "ascending_node_deg"
	BodyOrderAtmosphere             BodyOrder = "atmosphere"
	BodyOrderAtmospherePercent      BodyOrder = "atmosphere_percent" // of the gas the order names
	BodyOrderAxisTilt               BodyOrder = "axis_tilt_deg"
	BodyOrderBeltInnerRadius        BodyOrder = "belt_inner_radius_km"
	BodyOrderBeltOuterRadius        BodyOrder = "belt_outer_radius_km"
	BodyOrderEarthMasses            BodyOrder = "earth_masses"
	BodyOrderEstimatedMappingValue  BodyOrder = "estimated_mapping_value_cr"
	BodyOrderEstimatedScanValue     BodyOrder = "estimated_scan_value_cr"
	BodyOrderGravity                BodyOrder = "gravity_g" // in Earth gravities
	BodyOrderLandmarkValue          BodyOrder = "landmark_value_cr"
	BodyOrderLuminosityClass        BodyOrder = "luminosity_class"
	BodyOrderMaterialPercent        BodyOrder = "material_percent" // of the raw material the order names
	BodyOrderMeanAnomaly            BodyOrder = "mean_anomaly_deg"
	BodyOrderName                   BodyOrder = "name"
	BodyOrderOrbitalEccentricity    BodyOrder = "orbital_eccentricity"
	BodyOrderOrbitalInclination     BodyOrder = "orbital_inclination_deg"
	BodyOrderOrbitalPeriod          BodyOrder = "orbital_period_days"
	BodyOrderOrbitalSynchronicity   BodyOrder = "orbital_synchronicity_days" // the difference between the orbital and the rotational period
	BodyOrderRadius                 BodyOrder = "radius_km"
	BodyOrderReserveLevel           BodyOrder = "reserve_level"
	BodyOrderRingHotspots           BodyOrder = "ring_hotspots" // of the mineral the order names, in one ring
	BodyOrderRingInnerRadius        BodyOrder = "ring_inner_radius_km"
	BodyOrderRingOuterRadius        BodyOrder = "ring_outer_radius_km"
	BodyOrderRotationalPeriod       BodyOrder = "rotational_period_days"
	BodyOrderSemiMajorAxis          BodyOrder = "semi_major_axis_au"
	BodyOrderSignalCount            BodyOrder = "signal_count"    // of every kind, those the domain does not know among them
	BodyOrderSignalsOfKind          BodyOrder = "signals_of_kind" // of the kind of surface signal the order names
	BodyOrderSignalsUpdatedAt       BodyOrder = "signals_updated_at"
	BodyOrderSolarMasses            BodyOrder = "solar_masses"
	BodyOrderSolarRadius            BodyOrder = "solar_radius"
	BodyOrderSolidPercent           BodyOrder = "solid_percent" // of the part of the solid body the order names
	BodyOrderSpectralClass          BodyOrder = "spectral_class"
	BodyOrderSubtype                BodyOrder = "subtype"
	BodyOrderSurfacePressure        BodyOrder = "surface_pressure_atm"
	BodyOrderSurfaceTemperature     BodyOrder = "surface_temperature_k"
	BodyOrderSystem                 BodyOrder = "system"
	BodyOrderSystemControllingPower BodyOrder = "system_controlling_power"
	BodyOrderSystemPowerState       BodyOrder = "system_power_state"
	BodyOrderSystemRegion           BodyOrder = "system_region"
	BodyOrderSystemX                BodyOrder = "system_x_ly"
	BodyOrderSystemY                BodyOrder = "system_y_ly"
	BodyOrderSystemZ                BodyOrder = "system_z_ly"
	BodyOrderTerraformingState      BodyOrder = "terraforming_state"
	BodyOrderType                   BodyOrder = "type"
	BodyOrderUpdatedAt              BodyOrder = "updated_at"
	BodyOrderVolcanism              BodyOrder = "volcanism"
)

// AllBodyOrders returns every BodyOrder in a fixed order: distance, the one a
// search has when it names none, then the rest by name. Each call returns a new
// slice.
func AllBodyOrders() []BodyOrder {
	return []BodyOrder{
		BodyOrderDistance,
		BodyOrderAge,
		BodyOrderArgOfPeriapsis,
		BodyOrderArrival,
		BodyOrderAscendingNode,
		BodyOrderAtmosphere,
		BodyOrderAtmospherePercent,
		BodyOrderAxisTilt,
		BodyOrderBeltInnerRadius,
		BodyOrderBeltOuterRadius,
		BodyOrderEarthMasses,
		BodyOrderEstimatedMappingValue,
		BodyOrderEstimatedScanValue,
		BodyOrderGravity,
		BodyOrderLandmarkValue,
		BodyOrderLuminosityClass,
		BodyOrderMaterialPercent,
		BodyOrderMeanAnomaly,
		BodyOrderName,
		BodyOrderOrbitalEccentricity,
		BodyOrderOrbitalInclination,
		BodyOrderOrbitalPeriod,
		BodyOrderOrbitalSynchronicity,
		BodyOrderRadius,
		BodyOrderReserveLevel,
		BodyOrderRingHotspots,
		BodyOrderRingInnerRadius,
		BodyOrderRingOuterRadius,
		BodyOrderRotationalPeriod,
		BodyOrderSemiMajorAxis,
		BodyOrderSignalCount,
		BodyOrderSignalsOfKind,
		BodyOrderSignalsUpdatedAt,
		BodyOrderSolarMasses,
		BodyOrderSolarRadius,
		BodyOrderSolidPercent,
		BodyOrderSpectralClass,
		BodyOrderSubtype,
		BodyOrderSurfacePressure,
		BodyOrderSurfaceTemperature,
		BodyOrderSystem,
		BodyOrderSystemControllingPower,
		BodyOrderSystemPowerState,
		BodyOrderSystemRegion,
		BodyOrderSystemX,
		BodyOrderSystemY,
		BodyOrderSystemZ,
		BodyOrderTerraformingState,
		BodyOrderType,
		BodyOrderUpdatedAt,
		BodyOrderVolcanism,
	}
}

// NameVocabulary returns the open vocabulary of the names one of which o takes
// (SortOrder.Name), and "" for an order that takes none. It is the one place
// that says which orders of a body search take a name.
func (o BodyOrder) NameVocabulary() OpenVocabulary {
	switch o {
	case BodyOrderMaterialPercent:
		return VocabMaterial
	case BodyOrderAtmospherePercent:
		return VocabAtmosphereGas
	case BodyOrderSolidPercent:
		return VocabSolidPart
	case BodyOrderSignalsOfKind:
		return VocabSurfaceSignal
	case BodyOrderRingHotspots:
		return VocabRingHotspot
	}
	return ""
}

// isShare reports whether o is by a share, which a source may order by a
// rounded value (see ShareAllowance).
func (o BodyOrder) isShare() bool {
	return o == BodyOrderMaterialPercent || o == BodyOrderAtmospherePercent || o == BodyOrderSolidPercent
}

// StarOrder is what a star search can be sorted by. A star is a body, and each
// name here means what it means in BodyOrder, but the list is the star search's
// own and is written out: an order added for bodies is not offered for stars,
// which have no gravity, surface, materials or surface signals.
type StarOrder string

// The orders of a star search: by distance, then the rest by name.
const (
	StarOrderDistance               StarOrder = "distance"
	StarOrderAge                    StarOrder = "age_million_years"
	StarOrderArgOfPeriapsis         StarOrder = "arg_of_periapsis_deg"
	StarOrderArrival                StarOrder = "arrival_ls"
	StarOrderAscendingNode          StarOrder = "ascending_node_deg"
	StarOrderAxisTilt               StarOrder = "axis_tilt_deg"
	StarOrderBeltInnerRadius        StarOrder = "belt_inner_radius_km"
	StarOrderBeltOuterRadius        StarOrder = "belt_outer_radius_km"
	StarOrderEstimatedMappingValue  StarOrder = "estimated_mapping_value_cr"
	StarOrderEstimatedScanValue     StarOrder = "estimated_scan_value_cr"
	StarOrderLuminosityClass        StarOrder = "luminosity_class"
	StarOrderMeanAnomaly            StarOrder = "mean_anomaly_deg"
	StarOrderName                   StarOrder = "name"
	StarOrderOrbitalEccentricity    StarOrder = "orbital_eccentricity"
	StarOrderOrbitalInclination     StarOrder = "orbital_inclination_deg"
	StarOrderOrbitalPeriod          StarOrder = "orbital_period_days"
	StarOrderOrbitalSynchronicity   StarOrder = "orbital_synchronicity_days" // the difference between the orbital and the rotational period
	StarOrderRingHotspots           StarOrder = "ring_hotspots"              // of the mineral the order names, in one ring
	StarOrderRingInnerRadius        StarOrder = "ring_inner_radius_km"
	StarOrderRingOuterRadius        StarOrder = "ring_outer_radius_km"
	StarOrderRotationalPeriod       StarOrder = "rotational_period_days"
	StarOrderSemiMajorAxis          StarOrder = "semi_major_axis_au"
	StarOrderSolarMasses            StarOrder = "solar_masses"
	StarOrderSolarRadius            StarOrder = "solar_radius"
	StarOrderSpectralClass          StarOrder = "spectral_class"
	StarOrderSubtype                StarOrder = "subtype"
	StarOrderSurfaceTemperature     StarOrder = "surface_temperature_k"
	StarOrderSystem                 StarOrder = "system"
	StarOrderSystemControllingPower StarOrder = "system_controlling_power"
	StarOrderSystemPowerState       StarOrder = "system_power_state"
	StarOrderSystemRegion           StarOrder = "system_region"
	StarOrderSystemX                StarOrder = "system_x_ly"
	StarOrderSystemY                StarOrder = "system_y_ly"
	StarOrderSystemZ                StarOrder = "system_z_ly"
	StarOrderUpdatedAt              StarOrder = "updated_at"
)

// AllStarOrders returns every StarOrder in a fixed order: distance, the one a
// search has when it names none, then the rest by name. Each call returns a new
// slice.
func AllStarOrders() []StarOrder {
	return []StarOrder{
		StarOrderDistance,
		StarOrderAge,
		StarOrderArgOfPeriapsis,
		StarOrderArrival,
		StarOrderAscendingNode,
		StarOrderAxisTilt,
		StarOrderBeltInnerRadius,
		StarOrderBeltOuterRadius,
		StarOrderEstimatedMappingValue,
		StarOrderEstimatedScanValue,
		StarOrderLuminosityClass,
		StarOrderMeanAnomaly,
		StarOrderName,
		StarOrderOrbitalEccentricity,
		StarOrderOrbitalInclination,
		StarOrderOrbitalPeriod,
		StarOrderOrbitalSynchronicity,
		StarOrderRingHotspots,
		StarOrderRingInnerRadius,
		StarOrderRingOuterRadius,
		StarOrderRotationalPeriod,
		StarOrderSemiMajorAxis,
		StarOrderSolarMasses,
		StarOrderSolarRadius,
		StarOrderSpectralClass,
		StarOrderSubtype,
		StarOrderSurfaceTemperature,
		StarOrderSystem,
		StarOrderSystemControllingPower,
		StarOrderSystemPowerState,
		StarOrderSystemRegion,
		StarOrderSystemX,
		StarOrderSystemY,
		StarOrderSystemZ,
		StarOrderUpdatedAt,
	}
}

// NameVocabulary returns the open vocabulary of the names one of which o takes
// (SortOrder.Name), and "" for an order that takes none. It is the one place
// that says which orders of a star search take a name.
func (o StarOrder) NameVocabulary() OpenVocabulary {
	if o == StarOrderRingHotspots {
		return VocabRingHotspot
	}
	return ""
}

// TradeSide is the side of a trade the player takes.
type TradeSide string

// The trade sides, in the order AllTradeSides returns them.
const (
	SideBuy  TradeSide = "buy"  // the player buys: the station sells
	SideSell TradeSide = "sell" // the player sells: the station buys
)

// AllTradeSides returns every TradeSide in a fixed order. Each call returns a
// new slice.
func AllTradeSides() []TradeSide {
	return []TradeSide{SideBuy, SideSell}
}

// ModuleRating is the rating of an outfitting module, from A, the best, to I.
type ModuleRating string

// The module ratings, in the order AllModuleRatings returns them.
const (
	RatingA ModuleRating = "A"
	RatingB ModuleRating = "B"
	RatingC ModuleRating = "C"
	RatingD ModuleRating = "D"
	RatingE ModuleRating = "E"
	RatingF ModuleRating = "F"
	RatingG ModuleRating = "G"
	RatingH ModuleRating = "H"
	RatingI ModuleRating = "I"
)

// AllModuleRatings returns every ModuleRating in a fixed order, best first.
// Each call returns a new slice.
func AllModuleRatings() []ModuleRating {
	return []ModuleRating{RatingA, RatingB, RatingC, RatingD, RatingE, RatingF, RatingG, RatingH, RatingI}
}

// BodySignal is a kind of surface signal a body has.
type BodySignal string

// The body signal kinds, in the order AllBodySignals returns them.
const (
	SignalBiological BodySignal = "biological"
	SignalGeological BodySignal = "geological"
	SignalHuman      BodySignal = "human"
	SignalGuardian   BodySignal = "guardian"
	SignalThargoid   BodySignal = "thargoid"
	SignalOther      BodySignal = "other"
)

// AllBodySignals returns every BodySignal in a fixed order. Each call returns
// a new slice.
func AllBodySignals() []BodySignal {
	return []BodySignal{
		SignalBiological, SignalGeological, SignalHuman,
		SignalGuardian, SignalThargoid, SignalOther,
	}
}

// RingType is the kind of a planet's ring.
type RingType string

// The ring types, in the order AllRingTypes returns them.
const (
	RingIcy       RingType = "icy"
	RingMetalRich RingType = "metal_rich"
	RingMetallic  RingType = "metallic"
	RingRocky     RingType = "rocky"
)

// AllRingTypes returns every RingType in a fixed order. Each call returns a
// new slice.
func AllRingTypes() []RingType {
	return []RingType{RingIcy, RingMetalRich, RingMetallic, RingRocky}
}

// Genus is a genus of organic life on a body, written as the exobiology log
// writes the genus's English name: in lower case, with each space as an
// underscore. The values are the names of the genus table of the game's data
// (gamedata.Genera), so a name the log gives works in a body search as it is.
// Radicoida, the one genus of that table whose name Spansh's list of genera
// lacks, is not among them; the app's TestGeneraAgreeWithSearch holds the two
// lists together.
type Genus string

// The genera, in the order AllGenera returns them.
const (
	GenusAleoida          Genus = "aleoida"
	GenusAmphora          Genus = "amphora"
	GenusAnemone          Genus = "anemone"
	GenusBacterium        Genus = "bacterium"
	GenusBarkMounds       Genus = "bark_mounds"
	GenusBrainTrees       Genus = "brain_trees"
	GenusCactoida         Genus = "cactoida"
	GenusClypeus          Genus = "clypeus"
	GenusConcha           Genus = "concha"
	GenusCrystallineShard Genus = "crystalline_shards"
	GenusElectricae       Genus = "electricae"
	GenusFonticulua       Genus = "fonticulua"
	GenusFrutexa          Genus = "frutexa"
	GenusFumerola         Genus = "fumerola"
	GenusFungoida         Genus = "fungoida"
	GenusOsseus           Genus = "osseus"
	GenusRecepta          Genus = "recepta"
	GenusStratum          Genus = "stratum"
	GenusTuber            Genus = "tuber"
	GenusTubus            Genus = "tubus"
	GenusTussock          Genus = "tussock"
)

// AllGenera returns every Genus in a fixed order. Each call returns a new
// slice.
func AllGenera() []Genus {
	return []Genus{
		GenusAleoida, GenusAmphora, GenusAnemone, GenusBacterium, GenusBarkMounds,
		GenusBrainTrees, GenusCactoida, GenusClypeus, GenusConcha, GenusCrystallineShard,
		GenusElectricae, GenusFonticulua, GenusFrutexa, GenusFumerola, GenusFungoida,
		GenusOsseus, GenusRecepta, GenusStratum, GenusTuber, GenusTubus, GenusTussock,
	}
}

// Allegiance is the superpower or other body a star system is aligned with.
type Allegiance string

// The allegiances, in the order AllAllegiances returns them.
const (
	AllegianceAlliance         Allegiance = "alliance"
	AllegianceEmpire           Allegiance = "empire"
	AllegianceFederation       Allegiance = "federation"
	AllegianceIndependent      Allegiance = "independent"
	AllegiancePilotsFederation Allegiance = "pilots_federation"
	AllegianceThargoid         Allegiance = "thargoid"
	AllegianceGuardian         Allegiance = "guardian"
)

// AllAllegiances returns every Allegiance in a fixed order. Each call returns
// a new slice.
func AllAllegiances() []Allegiance {
	return []Allegiance{
		AllegianceAlliance, AllegianceEmpire, AllegianceFederation, AllegianceIndependent,
		AllegiancePilotsFederation, AllegianceThargoid, AllegianceGuardian,
	}
}

// AllStationAllegiances returns, in a fixed order, the allegiances a station
// search may ask for (StationQuery.Allegiances): the values of AllAllegiances
// but guardian, which the source's list for stations lacks.
// AllegianceIndependent means there a station the source gives no allegiance
// (Station.HasNoAllegiance), and is given alone. Each call returns a new
// slice.
func AllStationAllegiances() []Allegiance {
	return []Allegiance{
		AllegianceAlliance, AllegianceEmpire, AllegianceFederation, AllegianceIndependent,
		AllegiancePilotsFederation, AllegianceThargoid,
	}
}

// AllFactionAllegiances returns every Allegiance a minor faction can have, in a
// fixed order: AllAllegiances less thargoid and guardian, which the source
// lists for no faction. AllegianceIndependent is an ordinary word here, which
// the source gives a faction as it gives it any other. Each call returns a new
// slice.
func AllFactionAllegiances() []Allegiance {
	return []Allegiance{
		AllegianceAlliance, AllegianceEmpire, AllegianceFederation, AllegianceIndependent,
		AllegiancePilotsFederation,
	}
}

// BodyType is the type of a body. A moon is a planet, as the source has it.
type BodyType string

// The body types, in the order AllBodyTypes returns them.
const (
	BodyTypePlanet BodyType = "planet"
	BodyTypeStar   BodyType = "star"
)

// AllBodyTypes returns every BodyType in a fixed order. Each call returns a
// new slice.
func AllBodyTypes() []BodyType { return []BodyType{BodyTypePlanet, BodyTypeStar} }

// Security is a star system's security level.
type Security string

// The security levels, in the order AllSecurities returns them.
const (
	SecurityAnarchy        Security = "anarchy"
	SecurityLow            Security = "low"
	SecurityMedium         Security = "medium"
	SecurityHigh           Security = "high"
	SecurityLowCriminal    Security = "low_criminal"
	SecurityMediumCriminal Security = "medium_criminal"
	SecurityHighCriminal   Security = "high_criminal"
)

// AllSecurities returns every Security in a fixed order: no police first,
// then the three levels of the police from the lowest to the highest, then
// the three criminal levels the game's update 4.5.0.0 added, from the lowest
// to the highest. Each call returns a new slice.
func AllSecurities() []Security {
	return []Security{
		SecurityAnarchy, SecurityLow, SecurityMedium, SecurityHigh,
		SecurityLowCriminal, SecurityMediumCriminal, SecurityHighCriminal,
	}
}

// PowerState is a star system's Powerplay state: how firmly a Power holds it.
// It is not a faction's state, which is an open vocabulary.
type PowerState string

// The Powerplay states, in the order AllPowerStates returns them.
const (
	PowerStateExploited  PowerState = "exploited"
	PowerStateFortified  PowerState = "fortified"
	PowerStateStronghold PowerState = "stronghold"
	PowerStateUnoccupied PowerState = "unoccupied"
)

// AllPowerStates returns every PowerState in a fixed order. Each call returns
// a new slice.
func AllPowerStates() []PowerState {
	return []PowerState{PowerStateExploited, PowerStateFortified, PowerStateStronghold, PowerStateUnoccupied}
}

// PledgeRole is what a star system is to a pilot pledged to a Power:
// a system the Power controls, one another Power controls, or an unoccupied
// one the Power may take. The server works it out from a system's row by one
// rule, SystemInfo.RoleFor; no source gives it, and it says nothing of what a
// pilot can do in the system.
type PledgeRole string

// The roles, in the order AllPledgeRoles returns them.
const (
	RoleReinforcement PledgeRole = "reinforcement"
	RoleUndermining   PledgeRole = "undermining"
	RoleAcquisition   PledgeRole = "acquisition"
)

// AllPledgeRoles returns every PledgeRole in a fixed order. Each call returns
// a new slice.
func AllPledgeRoles() []PledgeRole {
	return []PledgeRole{RoleReinforcement, RoleUndermining, RoleAcquisition}
}

// StarKind is a family of stars: a spectral class with its giants and
// supergiants, or a kind of star that has no spectral class of its own. A
// source maps each of its subtypes to one kind.
type StarKind string

// The star kinds, in the order AllStarKinds returns them.
const (
	StarO          StarKind = "o"            // O stars
	StarB          StarKind = "b"            // B stars, with their supergiants
	StarA          StarKind = "a"            // A stars, with their supergiants
	StarF          StarKind = "f"            // F stars, with their supergiants
	StarG          StarKind = "g"            // G stars, with their supergiants
	StarK          StarKind = "k"            // K stars, with their giants
	StarM          StarKind = "m"            // M stars: red dwarfs, giants and supergiants
	StarBrownDwarf StarKind = "brown_dwarf"  // L, T and Y dwarfs
	StarTTauri     StarKind = "t_tauri"      // T Tauri stars
	StarHerbigAeBe StarKind = "herbig_ae_be" // Herbig Ae/Be stars
	// StarCarbon holds C, CJ and CN stars, and the MS-type and S-type stars
	// the game's players group with them.
	StarCarbon     StarKind = "carbon"
	StarWolfRayet  StarKind = "wolf_rayet"   // every Wolf-Rayet class
	StarWhiteDwarf StarKind = "white_dwarf"  // every white dwarf class
	StarNeutron    StarKind = "neutron_star" // neutron stars
	StarBlackHole  StarKind = "black_hole"   // black holes, the supermassive one included
)

// AllStarKinds returns every StarKind in a fixed order. Each call returns a
// new slice.
func AllStarKinds() []StarKind {
	return []StarKind{
		StarO, StarB, StarA, StarF, StarG, StarK, StarM,
		StarBrownDwarf, StarTTauri, StarHerbigAeBe, StarCarbon,
		StarWolfRayet, StarWhiteDwarf, StarNeutron, StarBlackHole,
	}
}

// Scoopable reports whether a ship can scoop fuel from a star of kind k. It
// holds for the main-sequence classes O, B, A, F, G, K and M, their giants
// and supergiants included, and for no other kind. This is a fact of the
// game, not of any source, and this is the one place it is written: the tool
// describes it from here and marks each row with it.
func (k StarKind) Scoopable() bool {
	switch k {
	case StarO, StarB, StarA, StarF, StarG, StarK, StarM:
		return true
	}
	return false
}

// ScoopableStarKinds returns the kinds Scoopable holds for, in the order of
// AllStarKinds. Each call returns a new slice.
func ScoopableStarKinds() []StarKind {
	var out []StarKind
	for _, k := range AllStarKinds() {
		if k.Scoopable() {
			out = append(out, k)
		}
	}
	return out
}

// OpenVocabulary is a list of names that only the source knows, such as
// commodity names. Unlike a closed set it is not written in this package:
// Service fetches it from the source and matches the caller's text against
// it, so a search never runs with a name the source does not list. Station,
// body and minor faction names are the three exceptions: see VocabStation,
// VocabBody and VocabFaction.
type OpenVocabulary string

// The open vocabularies. Each value says what kind of name the list holds,
// as a person would: the text that tells the model a name is unknown is
// written from it.
const (
	VocabCommodity   OpenVocabulary = "commodity"
	VocabShip        OpenVocabulary = "ship"
	VocabModule      OpenVocabulary = "module"
	VocabMaterial    OpenVocabulary = "material"             // a raw material on a body's surface
	VocabRingHotspot OpenVocabulary = "ring hotspot mineral" // a mineral a ring's hotspot is for
	VocabBodySubtype OpenVocabulary = "body subtype"         // a kind of body, such as an Earth-like world
	VocabPower       OpenVocabulary = "Power"                // a Powerplay Power, such as Jerome Archer
	// VocabFactionState is a state a minor faction can be in, such as Boom
	// or Civil War. It is not a system's PowerState.
	VocabFactionState OpenVocabulary = "faction state"
	// VocabVolcanism is a kind of volcanism a body has, such as Water
	// Geysers. Each strength of one kind, such as Minor Water Geysers, is a
	// name of its own.
	VocabVolcanism OpenVocabulary = "kind of volcanism"
	// VocabAtmosphere is a body's atmosphere, such as Thin Ammonia.
	VocabAtmosphere OpenVocabulary = "kind of atmosphere"
	// VocabProhibitedCommodity is a commodity a station prohibits, such as
	// Narcotics: the source's list of the goods it lists stations as
	// prohibiting (StationQuery.ProhibitedCommodity).
	VocabProhibitedCommodity OpenVocabulary = "prohibited commodity"
	// VocabSpectralClass is a star's spectral class with its digit, such as
	// M5, and VocabLuminosityClass its luminosity class, such as Va. A letter
	// alone, such as M, names only the few stars the source has no digit for.
	VocabSpectralClass   OpenVocabulary = "spectral class"
	VocabLuminosityClass OpenVocabulary = "luminosity class"
	// VocabEconomy is an economy a station has a share of, such as Refinery:
	// the name an order by economy_share takes. It is not the closed set
	// Economy, which is a system's primary economy.
	VocabEconomy OpenVocabulary = "economy"
	// VocabAtmosphereGas is a gas an atmosphere is made of, such as Carbon
	// dioxide: the name an order by atmosphere_percent takes. It is not
	// VocabAtmosphere, whose names are of whole atmospheres.
	VocabAtmosphereGas OpenVocabulary = "gas of an atmosphere"
	// VocabSolidPart is what a solid body is made of, such as Rock: the name an
	// order by solid_percent takes.
	VocabSolidPart OpenVocabulary = "part of a solid body"
	// VocabSurfaceSignal is a kind of surface signal, such as Planetary Mining
	// Location: the name an order by signals_of_kind takes. It holds every kind
	// the source has, those the closed set BodySignal lacks among them, and no
	// mineral of a ring's hotspots.
	VocabSurfaceSignal OpenVocabulary = "kind of surface signal"

	// VocabStation is a station's name. It has no whole list behind it: that
	// list would hold every station, so Source.Names does not answer for it.
	// Service resolves a station name through Source.FindStationNames
	// instead, and an *UnknownNameError for a station name carries it so that
	// the error can say what kind of name was not found.
	VocabStation OpenVocabulary = "station"
	// VocabBody is the name of a planet, a moon or a star, such as Mercury.
	// Like a station's name it has no whole list behind it, and Source.Names
	// does not answer for it: Service resolves it through Source.FindBodies
	// (see Service.resolveBody), and an *UnknownNameError for one carries it.
	VocabBody OpenVocabulary = "body"
	// VocabFaction is a minor faction's name, such as Mother Gaia. Like a
	// station's name it has no whole list behind it, and Source.Names does
	// not answer for it: Service resolves a faction's name through
	// Source.FindFactionNames (see Service.resolveFactionName), and an
	// *UnknownNameError for one carries it.
	VocabFaction OpenVocabulary = "minor faction"
)
