package search_test

import (
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// closedSet checks one closed set: its values and their order are exactly
// want, no value repeats, and each call returns a slice the caller may change.
func closedSet[T ~string](t *testing.T, all func() []T, want []string) {
	t.Helper()
	got := all()
	gotStrings := make([]string, len(got))
	for i, v := range got {
		gotStrings[i] = string(v)
	}
	if !slices.Equal(gotStrings, want) {
		t.Fatalf("values = %q, want %q", gotStrings, want)
	}
	seen := map[T]bool{}
	for _, v := range got {
		if seen[v] {
			t.Errorf("value %q repeats", v)
		}
		seen[v] = true
	}
	if len(got) > 0 {
		got[0] = "changed"
		if again := all(); string(again[0]) != want[0] {
			t.Errorf("changing a returned slice changed the set: first value is now %q", again[0])
		}
	}
}

// TestClosedSetsAreStable pins every closed set's values and order. The tool
// schemas take their enum lists from these functions, so a change here is a
// change to the tools' contract and must be deliberate.
func TestClosedSetsAreStable(t *testing.T) {
	t.Run("StationService", func(t *testing.T) {
		closedSet(t, search.AllStationServices, []string{
			"apex_interstellar", "bartender", "black_market", "frontline_solutions",
			"market", "material_trader", "outfitting", "pioneer_supplies",
			"record_cleaner", "redemption_office", "refuel", "repair", "restock",
			"search_and_rescue", "shipyard", "technology_broker",
			"universal_cartographics", "vista_genomics",
		})
	})
	t.Run("MaterialTrader", func(t *testing.T) {
		closedSet(t, search.AllMaterialTraders, []string{"raw", "manufactured", "encoded"})
	})
	t.Run("TechBroker", func(t *testing.T) {
		closedSet(t, search.AllTechBrokers, []string{"guardian", "human"})
	})
	t.Run("StationLocation", func(t *testing.T) {
		closedSet(t, search.AllStationLocations, []string{"any", "orbital", "planetary"})
	})
	t.Run("StationClass", func(t *testing.T) {
		closedSet(t, search.AllStationClasses, []string{"station", "fleet_carrier", "settlement"})
	})
	t.Run("CarrierDockingAccess", func(t *testing.T) {
		closedSet(t, search.AllCarrierDockingAccesses, []string{
			"all", "friends", "squadron", "squadron_friends", "none", "unknown",
		})
	})
	t.Run("StationAllegiance", func(t *testing.T) {
		// No station is guardian, so it is not in the list.
		closedSet(t, search.AllStationAllegiances, []string{
			"alliance", "empire", "federation", "independent", "pilots_federation", "thargoid",
		})
	})
	t.Run("BodyType", func(t *testing.T) {
		closedSet(t, search.AllBodyTypes, []string{"planet", "star"})
	})
	t.Run("PadSize", func(t *testing.T) {
		closedSet(t, search.AllPadSizes, []string{"small", "medium", "large", "unknown"})
	})
	t.Run("SystemOrder", func(t *testing.T) {
		closedSet(t, search.AllSystemOrders, []string{
			"distance", "allegiance", "body_count", "controlling_faction", "controlling_faction_state",
			"controlling_power", "estimated_mapping_value_cr", "estimated_scan_value_cr", "government",
			"landmark_value_cr", "name", "nearest_populated_distance_ly", "population", "power_control_percent",
			"power_reinforcement", "power_state", "power_undermining", "powers", "primary_economy", "region",
			"secondary_economy", "security", "updated_at", "x_ly", "y_ly", "z_ly",
		})
	})
	t.Run("SortDirection", func(t *testing.T) {
		closedSet(t, search.AllSortDirections, []string{"ascending", "descending"})
	})
	t.Run("StationSort", func(t *testing.T) {
		closedSet(t, search.AllStationSorts, []string{
			"distance", "price", "quantity",
			"allegiance", "arrival_ls", "body_gravity_g", "body_subtype", "body_type", "carrier_docking_access",
			"carrier_name", "controlling_faction", "controlling_faction_influence_percent", "controlling_faction_state",
			"economy_share", "government", "large_pads", "market_updated_at", "material_trader", "medium_pads", "name",
			"outfitting_updated_at", "primary_economy", "real_name", "secondary_economy", "shipyard_updated_at",
			"small_pads", "station_state", "system", "system_controlling_power", "system_population",
			"system_power_state", "system_powers", "system_primary_economy", "system_region",
			"system_secondary_economy", "technology_broker", "trending_24h", "type", "updated_at", "visits_12h",
			"visits_24h", "visits_30d", "visits_6h", "visits_7d", "visits_all_time",
		})
	})
	t.Run("VisitFigure", func(t *testing.T) {
		closedSet(t, search.AllVisitFigures, []string{
			"visits_6h", "visits_12h", "visits_24h", "visits_7d", "visits_30d", "visits_all_time", "trending_24h",
		})
	})
	t.Run("TradeSide", func(t *testing.T) {
		closedSet(t, search.AllTradeSides, []string{"buy", "sell"})
	})
	t.Run("ModuleRating", func(t *testing.T) {
		closedSet(t, search.AllModuleRatings, []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"})
	})
	t.Run("BodySignal", func(t *testing.T) {
		closedSet(t, search.AllBodySignals, []string{"biological", "geological", "human", "guardian", "thargoid", "other"})
	})
	t.Run("RingType", func(t *testing.T) {
		closedSet(t, search.AllRingTypes, []string{"icy", "metal_rich", "metallic", "rocky"})
	})
	t.Run("Genus", func(t *testing.T) {
		closedSet(t, search.AllGenera, []string{
			"aleoida", "amphora", "anemone", "bacterium", "bark_mounds", "brain_trees", "cactoida",
			"clypeus", "concha", "crystalline_shards", "electricae", "fonticulua", "frutexa",
			"fumerola", "fungoida", "osseus", "recepta", "stratum", "tuber", "tubus", "tussock",
		})
	})
	t.Run("Allegiance", func(t *testing.T) {
		closedSet(t, search.AllAllegiances, []string{
			"alliance", "empire", "federation", "independent", "pilots_federation", "thargoid", "guardian",
		})
	})
	t.Run("Security", func(t *testing.T) {
		closedSet(t, search.AllSecurities, []string{
			"anarchy", "low", "medium", "high", "low_criminal", "medium_criminal", "high_criminal",
		})
	})
	t.Run("SystemGovernment", func(t *testing.T) {
		closedSet(t, search.AllSystemGovernments, []string{
			"communism", "confederacy", "cooperative", "corporate", "criminal", "democracy",
			"dictatorship", "feudal", "none", "patronage", "prison", "prison_colony", "theocracy",
		})
		// A station's government set holds them all, and three of its own.
		stationOnly := []search.Government{
			search.GovernmentEngineer, search.GovernmentMegaconstruction, search.GovernmentPrivateOwnership,
		}
		want := slices.DeleteFunc(search.AllGovernments(), func(g search.Government) bool { return slices.Contains(stationOnly, g) })
		if got := search.AllSystemGovernments(); !slices.Equal(got, want) {
			t.Errorf("governments of a system = %q, want those of a station less %q: %q", got, stationOnly, want)
		}
	})
	t.Run("FactionGovernment", func(t *testing.T) {
		closedSet(t, search.AllFactionGovernments, []string{
			"communism", "confederacy", "cooperative", "corporate", "criminal", "democracy",
			"dictatorship", "feudal", "patronage", "prison_colony", "theocracy",
		})
		// A system's government set holds them all, and two of its own.
		notAFactions := []search.Government{search.GovernmentNone, search.GovernmentPrison}
		want := slices.DeleteFunc(search.AllSystemGovernments(), func(g search.Government) bool { return slices.Contains(notAFactions, g) })
		if got := search.AllFactionGovernments(); !slices.Equal(got, want) {
			t.Errorf("governments of a faction = %q, want those of a system less %q: %q", got, notAFactions, want)
		}
	})
	t.Run("FactionAllegiance", func(t *testing.T) {
		// No faction is thargoid or guardian, so neither is in the list.
		closedSet(t, search.AllFactionAllegiances, []string{
			"alliance", "empire", "federation", "independent", "pilots_federation",
		})
	})
	t.Run("Economy", func(t *testing.T) {
		closedSet(t, search.AllEconomies, []string{
			"agriculture", "colony", "extraction", "high_tech", "industrial", "military", "none",
			"refinery", "service", "terraforming", "tourism",
		})
	})
	t.Run("PowerState", func(t *testing.T) {
		closedSet(t, search.AllPowerStates, []string{"exploited", "fortified", "stronghold", "unoccupied"})
	})
	t.Run("PledgeRole", func(t *testing.T) {
		closedSet(t, search.AllPledgeRoles, []string{"reinforcement", "undermining", "acquisition"})
	})
	t.Run("StarKind", func(t *testing.T) {
		closedSet(t, search.AllStarKinds, []string{
			"o", "b", "a", "f", "g", "k", "m", "brown_dwarf", "t_tauri", "herbig_ae_be",
			"carbon", "wolf_rayet", "white_dwarf", "neutron_star", "black_hole",
		})
	})
}

func TestLimits(t *testing.T) {
	if search.DefaultLimit != 10 || search.MaxLimit != 25 {
		t.Errorf("DefaultLimit, MaxLimit = %d, %d, want 10, 25", search.DefaultLimit, search.MaxLimit)
	}
	if search.DefaultLimit < 1 || search.DefaultLimit > search.MaxLimit {
		t.Errorf("DefaultLimit %d is outside 1 to MaxLimit %d", search.DefaultLimit, search.MaxLimit)
	}
	if search.DefaultMarketMaxAgeDays != 3 || search.MaxAgeDaysLimit != 365 {
		t.Errorf("DefaultMarketMaxAgeDays, MaxAgeDaysLimit = %d, %d, want 3, 365",
			search.DefaultMarketMaxAgeDays, search.MaxAgeDaysLimit)
	}
	// Spansh writes "no supply" as 0 and "no demand" as 1, so each side's
	// default sits one above its "none".
	if search.DefaultMinSupply != 1 || search.DefaultMinDemand != 2 {
		t.Errorf("DefaultMinSupply, DefaultMinDemand = %d, %d, want 1, 2", search.DefaultMinSupply, search.DefaultMinDemand)
	}
	if search.DefaultShipsAndModulesMaxAgeDays != 30 || search.DefaultShipsAndModulesMaxAgeDays > search.MaxAgeDaysLimit {
		t.Errorf("DefaultShipsAndModulesMaxAgeDays = %d, want 30, within MaxAgeDaysLimit", search.DefaultShipsAndModulesMaxAgeDays)
	}
	// Class 0 is a real class, so the range starts there.
	if search.MinModuleClass != 0 || search.MaxModuleClass != 8 {
		t.Errorf("MinModuleClass, MaxModuleClass = %d, %d, want 0, 8", search.MinModuleClass, search.MaxModuleClass)
	}
	// The bounds keep a full page of offers inside the tools' result budget.
	if search.MaxShips != 3 || search.MaxModules != 3 || search.MaxModuleOffers != 4 {
		t.Errorf("MaxShips, MaxModules, MaxModuleOffers = %d, %d, %d, want 3, 3, 4",
			search.MaxShips, search.MaxModules, search.MaxModuleOffers)
	}
	if search.MaxMaterialPercent != 100 || search.DefaultMinCount != 1 {
		t.Errorf("MaxMaterialPercent, DefaultMinCount = %d, %d, want 100, 1", search.MaxMaterialPercent, search.DefaultMinCount)
	}
	// The bounds keep a full page of bodies inside the tools' result budget.
	if search.MaxMaterials != 3 || search.MaxHotspots != 2 || search.MaxRings != 2 {
		t.Errorf("MaxMaterials, MaxHotspots, MaxRings = %d, %d, %d, want 3, 2, 2",
			search.MaxMaterials, search.MaxHotspots, search.MaxRings)
	}
	if search.MaxGenera != 3 {
		t.Errorf("MaxGenera = %d, want 3", search.MaxGenera)
	}
	// Every hotspot filter keeps the ring that shows it.
	if search.MaxRings < search.MaxHotspots {
		t.Errorf("MaxRings %d is below MaxHotspots %d", search.MaxRings, search.MaxHotspots)
	}
	// The bounds keep a full page of systems inside the tools' result budget.
	if search.MaxInfluencePercent != 100 || search.MaxControlFigure != 999999999 {
		t.Errorf("MaxInfluencePercent, MaxControlFigure = %d, %d, want 100, 999999999", search.MaxInfluencePercent, search.MaxControlFigure)
	}
	if search.MaxFactions != 2 || search.MaxActiveStates != 2 {
		t.Errorf("MaxFactions, MaxActiveStates = %d, %d, want 2, 2", search.MaxFactions, search.MaxActiveStates)
	}
	// A row can hold every Power of the game, twelve, when no name is longer
	// than the bound, which is above the 16 characters of the longest name
	// Spansh lists; and the conflict progress of five Powers.
	if search.MaxPowers != 12 || search.MaxPowerNameChars != 24 || search.MaxConflictPowers != 5 {
		t.Errorf("MaxPowers, MaxPowerNameChars, MaxConflictPowers = %d, %d, %d, want 12, 24, 5",
			search.MaxPowers, search.MaxPowerNameChars, search.MaxConflictPowers)
	}
	if search.MaxConflictPowers > search.MaxPowers {
		t.Errorf("MaxConflictPowers %d is above MaxPowers %d", search.MaxConflictPowers, search.MaxPowers)
	}
}

func TestDefaultMinQuantity(t *testing.T) {
	want := map[search.TradeSide]int{search.SideBuy: search.DefaultMinSupply, search.SideSell: search.DefaultMinDemand}
	for _, side := range search.AllTradeSides() {
		w, ok := want[side]
		if !ok {
			t.Fatalf("no expected default for side %q; add one", side)
		}
		if got := side.DefaultMinQuantity(); got != w {
			t.Errorf("%s.DefaultMinQuantity() = %d, want %d", side, got, w)
		}
	}
}
