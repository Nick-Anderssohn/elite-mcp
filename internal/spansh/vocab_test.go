package spansh

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// namesMapped checks one name mapping: every domain value has a Spansh
// string, the table holds nothing else, no two values share a string, and
// every string is in the recorded list for its field. The live test checks
// the same strings against today's lists.
func namesMapped[T comparable](t *testing.T, all []T, names map[T]string, list []string) {
	t.Helper()
	many := make(map[T][]string, len(names))
	for v, name := range names {
		many[v] = []string{name}
	}
	namesMappedMany(t, all, many, list)
}

// namesMappedMany is namesMapped for a mapping in which one value stands for
// several strings: every domain value has at least one, and no string is
// under two values.
func namesMappedMany[T comparable](t *testing.T, all []T, names map[T][]string, list []string) {
	t.Helper()
	if len(names) != len(all) {
		t.Errorf("the table maps %d values; the domain has %d", len(names), len(all))
	}
	seen := map[string]T{}
	for _, v := range all {
		strs, ok := names[v]
		if !ok || len(strs) == 0 {
			t.Errorf("%v has no Spansh string", v)
			continue
		}
		for _, name := range strs {
			if other, dup := seen[name]; dup {
				t.Errorf("%v and %v both map to %q", other, v, name)
			}
			seen[name] = v
			if !slices.Contains(list, name) {
				t.Errorf("%v maps to %q, which the recorded list does not hold", v, name)
			}
		}
	}
}

// TestEveryDomainValueIsMapped checks that every value of every closed set
// has its Spansh mapping, one subtest per set, named after the set's type.
func TestEveryDomainValueIsMapped(t *testing.T) {
	t.Run("RouteStyle", func(t *testing.T) {
		// The plotter keeps no list. These are the six it honoured on
		// 2026-12-26.
		namesMapped(t, search.AllRouteStyles(), routeStyleNames,
			[]string{"beam", "fuel", "fuel_jumps", "guided", "optimistic", "pessimistic"})
	})
	t.Run("SystemOrder", func(t *testing.T) {
		fields := map[search.SystemOrder]string{}
		for by, field := range systemSortFields {
			fields[by] = field.name
			if (field.read == nil) != (by == search.SystemOrderDistance) {
				t.Errorf("%s has a way to read its value: %t; every order but distance has one", by, field.read != nil)
			}
		}
		namesMapped(t, search.AllSystemOrders(), fields, recordedSortableFields(t, sortableSystems))
	})
	t.Run("BodyOrder", func(t *testing.T) {
		fields := map[search.BodyOrder]string{}
		for by, field := range bodySortFields {
			fields[by] = field.name
			if (field.read == nil) != (by == search.BodyOrderDistance) {
				t.Errorf("%s has a way to read its value: %t; every order but distance has one", by, field.read != nil)
			}
		}
		namesMapped(t, search.AllBodyOrders(), fields, recordedSortableFields(t, sortableBodies))
	})
	t.Run("StarOrder", func(t *testing.T) {
		// A star's order is sent as the body's of the same name, so it must be
		// one, and take a name of the same vocabulary.
		for _, by := range search.AllStarOrders() {
			body := recordSort(search.SortOrder[search.StarOrder]{By: by}).By
			if _, ok := bodySortFields[body]; !ok {
				t.Errorf("%s has no field", by)
			}
			if got, want := body.NameVocabulary(), by.NameVocabulary(); got != want {
				t.Errorf("%s takes a name of %q and is checked against %q", by, want, got)
			}
		}
	})
	t.Run("SortDirection", func(t *testing.T) {
		namesMapped(t, search.AllSortDirections(), sortDirections, []string{"asc", "desc"})
	})
	t.Run("InjectionGrade", func(t *testing.T) {
		if len(injectionStrengths) != len(search.AllInjectionGrades()) {
			t.Errorf("%d strengths, the domain has %d grades", len(injectionStrengths), len(search.AllInjectionGrades()))
		}
		for _, grade := range search.AllInjectionGrades() {
			if injectionStrengths[grade] <= 1 {
				t.Errorf("%s has the strength %v", grade, injectionStrengths[grade])
			}
		}
	})
	t.Run("StationService", func(t *testing.T) {
		namesMapped(t, search.AllStationServices(), serviceNames, recordedList(t, fieldServices))
		for name, svc := range servicesByName {
			if serviceNames[svc] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, svc, serviceNames[svc])
			}
		}
	})
	t.Run("MaterialTrader", func(t *testing.T) {
		namesMapped(t, search.AllMaterialTraders(), traderNames, recordedList(t, fieldMaterialTrader))
	})
	t.Run("TechBroker", func(t *testing.T) {
		namesMapped(t, search.AllTechBrokers(), brokerNames, recordedList(t, fieldTechnologyBroker))
	})
	t.Run("CarrierDockingAccess", func(t *testing.T) {
		// Every word but unknown, which stands for no name, has the one name
		// measured, exactly as Spansh writes it. No value list is recorded,
		// since none is fetched; TestLiveCarrierDockingAccess reads today's.
		named := slices.DeleteFunc(search.AllCarrierDockingAccesses(), func(a search.CarrierDockingAccess) bool {
			return a == search.DockingUnknown
		})
		measured := []string{"All", "Friends", "Squadron", "Squadron Friends", "None"}
		namesMapped(t, named, dockingAccessNames, measured)
		if name, ok := dockingAccessNames[search.DockingUnknown]; ok {
			t.Errorf("unknown maps to %q; it stands for no name", name)
		}
		if len(dockingAccessesByName) != len(measured) {
			t.Errorf("%d names decode, want the %d measured", len(dockingAccessesByName), len(measured))
		}
		for name, a := range dockingAccessesByName {
			if dockingAccessNames[a] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, a, dockingAccessNames[a])
			}
		}
	})
	t.Run("StationLocation", func(t *testing.T) {
		if len(locationRules) != len(search.AllStationLocations()) {
			t.Errorf("the table maps %d locations; the domain has %d", len(locationRules), len(search.AllStationLocations()))
		}
		for _, loc := range search.AllStationLocations() {
			if _, ok := locationRules[loc]; !ok {
				t.Errorf("%v has no is_planetary rule", loc)
			}
		}
	})
	t.Run("StationClass", func(t *testing.T) {
		types := recordedList(t, fieldType)
		for _, class := range search.AllStationClasses() {
			typ, named := classTypes[class]
			switch {
			case class == search.ClassStation && named:
				t.Errorf("%v is every type not named in the table, so it must not have one", class)
			case class == search.ClassStation:
				if got := classOf("Coriolis Starport"); got != class {
					t.Errorf("classOf(Coriolis Starport) = %v, want %v", got, class)
				}
			case !named:
				t.Errorf("%v has no station type", class)
			default:
				if got := classOf(typ); got != class {
					t.Errorf("classOf(%q) = %v, want %v", typ, got, class)
				}
				if !slices.Contains(types, typ) {
					t.Errorf("%v maps to %q, which the recorded type list does not hold", class, typ)
				}
			}
		}
		if len(classTypes) != len(search.AllStationClasses())-1 {
			t.Errorf("the table names %d classes; want every class but %v", len(classTypes), search.ClassStation)
		}
		// Every other recorded type, Surface Settlement included, is a station.
		for _, typ := range types {
			if typ != classTypes[search.ClassFleetCarrier] && typ != classTypes[search.ClassSettlement] {
				if got := classOf(typ); got != search.ClassStation {
					t.Errorf("classOf(%q) = %v, want %v", typ, got, search.ClassStation)
				}
			}
		}
	})
	t.Run("PadSize", func(t *testing.T) {
		cases := []struct {
			large         bool
			medium, small int
			want          search.PadSize
		}{
			{true, 0, 0, search.PadLarge}, // an Odyssey settlement: large pads, no medium
			{true, 12, 10, search.PadLarge},
			{false, 1, 2, search.PadMedium},
			{false, 0, 3, search.PadSmall},
			{false, 0, 0, search.PadUnknown}, // no pad counts at all
		}
		reached := map[search.PadSize]bool{}
		for _, c := range cases {
			got := largestPad(c.large, c.medium, c.small)
			if got != c.want {
				t.Errorf("largestPad(%t, %d, %d) = %v, want %v", c.large, c.medium, c.small, got, c.want)
			}
			reached[got] = true
		}
		for _, p := range search.AllPadSizes() {
			if !reached[p] {
				t.Errorf("no row decodes to %v", p)
			}
		}
	})
	t.Run("StationSort", func(t *testing.T) {
		// An order by a figure of the query's commodity is written by the trade
		// side too. Every pair of an order and a side the domain accepts, with
		// each side and with no market part, has a field of Spansh's list, and a
		// way to read its value unless it is distance or price; every pair it
		// refuses has none; and the tables hold no order twice and no other.
		listed := recordedSortableFields(t, sortableStations)
		sides := append([]search.TradeSide{""}, search.AllTradeSides()...)
		for _, s := range search.AllStationSorts() {
			for _, side := range sides {
				q := search.StationQuery{ReferenceSystem: "Sol", Sort: search.SortOrder[search.StationSort]{By: s, Direction: search.SortAscending}}
				if s.NameVocabulary() != "" {
					q.Sort.Name = "Refinery"
				}
				if side != "" {
					q.Market = &search.MarketFilter{Commodity: "Tritium", Side: side}
				}
				_, refused := q.Normalize()
				order, err := stationOrderOf(q)
				if (refused == nil) != (err == nil) {
					t.Errorf("%v with side %q: the domain says %v and the adapter %v", s, side, refused, err)
				}
				if err != nil {
					continue
				}
				if !slices.Contains(listed, order.field) {
					t.Errorf("%v with side %q is by %q, which the recorded list lacks", s, side, order.field)
				}
				if byNone := s == search.SortDistance || s == search.SortPrice; (order.value.read == nil) != byNone {
					t.Errorf("%v with side %q has a way to read its value: %t", s, side, order.value.read != nil)
				}
				// Only a commodity's figure and an order that takes a name are by
				// one entry of a list.
				if entry := s.NeedsMarket() || s.NameVocabulary() != ""; (order.entry != "") != entry {
					t.Errorf("%v with side %q is by the entry %q", s, side, order.entry)
				}
			}
		}
		of := 0
		for _, s := range search.AllStationSorts() {
			if s.NeedsMarket() {
				of++
			}
		}
		if n := len(stationSortFields) + len(stationEntryFields) + of; n != len(search.AllStationSorts()) {
			t.Errorf("the tables hold %d orders; the domain has %d", n, len(search.AllStationSorts()))
		}
	})
	t.Run("TradeSide", func(t *testing.T) {
		// A side limits the quantity and the price the domain reads for it
		// (search.MarketOffer.For): what the player buys is the station's
		// supply at its buy price.
		want := map[search.TradeSide]tradeFields{
			search.SideBuy:  {quantity: "supply", price: "buy_price"},
			search.SideSell: {quantity: "demand", price: "sell_price"},
		}
		if !maps.Equal(marketFields, want) || len(want) != len(search.AllTradeSides()) {
			t.Errorf("the table is %v, want %v for the domain's sides %v", marketFields, want, search.AllTradeSides())
		}
	})
	t.Run("OpenVocabulary", func(t *testing.T) {
		// Each open vocabulary is read from a list that holds its names.
		// Hotspot minerals come from ring_signals, not from signals, which
		// also holds the surface signal kinds.
		want := map[search.OpenVocabulary]listField{
			search.VocabCommodity:   fieldMarket,
			search.VocabShip:        fieldShips,
			search.VocabModule:      fieldModules,
			search.VocabMaterial:    fieldMaterials,
			search.VocabRingHotspot: fieldRingSignals,
			search.VocabBodySubtype: fieldSubtype,
			search.VocabVolcanism:   fieldVolcanism,
			search.VocabAtmosphere:  fieldAtmosphere,
			// Power names come from controlling_power, and faction states
			// from the state key of minor_faction_presences.
			search.VocabPower:        fieldControllingPower,
			search.VocabFactionState: fieldFactionStates,
			// Prohibited goods come from the name key of the stations
			// search's prohibited_commodities list.
			search.VocabProhibitedCommodity: fieldProhibitedCommodities,
			search.VocabSpectralClass:       fieldSpectralClass,
			search.VocabLuminosityClass:     fieldLuminosityClass,
			search.VocabEconomy:             fieldEconomies,
			// The kinds of surface signal come from signals too, less the
			// minerals of ring_signals.
			search.VocabAtmosphereGas: fieldAtmosphereComposition,
			search.VocabSolidPart:     fieldSolidComposition,
			search.VocabSurfaceSignal: fieldSignals,
		}
		if others := (map[search.OpenVocabulary]listField{search.VocabSurfaceSignal: fieldRingSignals}); !maps.Equal(vocabWithout, others) {
			t.Errorf("the lists whose names a vocabulary leaves out are %v, want %v", vocabWithout, others)
		}
		for v, field := range want {
			if got := vocabFields[v]; got != field {
				t.Errorf("%s names come from %+v, want %+v", v, got, field)
			}
		}
		if len(vocabFields) != len(want) {
			t.Errorf("the table maps %d vocabularies; the domain has %d with a list", len(vocabFields), len(want))
		}
		// Station names have no list: they are resolved through
		// FindStationNames, so Names refuses them.
		if field, ok := vocabFields[search.VocabStation]; ok {
			t.Errorf("%s names come from %+v; there is no list of every station", search.VocabStation, field)
		}
		// Nor have faction names: they are resolved through
		// FindFactionNames.
		if field, ok := vocabFields[search.VocabFaction]; ok {
			t.Errorf("%s names come from %+v; there is no list of every faction", search.VocabFaction, field)
		}
		// Nor have body names: they are resolved through FindBodies.
		if field, ok := vocabFields[search.VocabBody]; ok {
			t.Errorf("%s names come from %+v; there is no list of every body", search.VocabBody, field)
		}
	})
	t.Run("StationAllegiance", func(t *testing.T) {
		// Independent asks for a station Spansh gives no allegiance, so it has
		// no word, though the list holds one: Spansh's Independent. Every other
		// value has its name, and the list's one word more is Frontline
		// Solutions.
		list := recordedList(t, fieldStationAllegiance)
		words := slices.DeleteFunc(search.AllStationAllegiances(), func(a search.Allegiance) bool {
			return a == search.AllegianceIndependent
		})
		namesMapped(t, words, stationAllegianceNames, list)
		if name, ok := stationAllegianceNames[search.AllegianceIndependent]; ok {
			t.Errorf("independent maps to %q; it asks for no allegiance", name)
		}
		named := reverse(stationAllegianceNames)
		left := slices.DeleteFunc(slices.Clone(list), func(v string) bool { _, ok := named[v]; return ok })
		if !slices.Equal(left, []string{"Frontline Solutions", "Independent"}) {
			t.Errorf("the list's words no search sends are %q", left)
		}
	})
	t.Run("BodyType", func(t *testing.T) {
		namesMapped(t, search.AllBodyTypes(), bodyTypeNames, recordedList(t, fieldBodyType))
	})
	t.Run("Allegiance", func(t *testing.T) {
		namesMapped(t, search.AllAllegiances(), allegianceNames, recordedList(t, fieldAllegiance))
		for name, a := range allegiancesByName {
			if allegianceNames[a] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, a, allegianceNames[a])
			}
		}
	})
	t.Run("Security", func(t *testing.T) {
		// The recorded list also holds junk values; they are not mapped (see
		// TestJunkSecurityValuesAreNeverSent).
		namesMappedMany(t, search.AllSecurities(), securityNames, recordedList(t, fieldSecurity))
		for name, s := range securitiesByName {
			if !slices.Contains(securityNames[s], name) {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, s, securityNames[s])
			}
		}
	})
	t.Run("FactionGovernment", func(t *testing.T) {
		list := recordedList(t, fieldFactionGovernment)
		namesMapped(t, search.AllFactionGovernments(), factionGovernmentNames, list)
		if len(list) != len(factionGovernmentNames) {
			t.Errorf("the list holds %d values and the mapping %d; want every one mapped", len(list), len(factionGovernmentNames))
		}
		for name, g := range factionGovernmentsByName {
			if factionGovernmentNames[g] != name || governmentNames[g] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q, and for a station to %q", name, g, factionGovernmentNames[g], governmentNames[g])
			}
		}
	})
	t.Run("FactionAllegiance", func(t *testing.T) {
		list := recordedList(t, fieldFactionAllegiance)
		namesMapped(t, search.AllFactionAllegiances(), factionAllegianceNames, list)
		if len(list) != len(factionAllegianceNames) {
			t.Errorf("the list holds %d values and the mapping %d; want every one mapped", len(list), len(factionAllegianceNames))
		}
		// Independent is a word like any other for a faction, unlike for a
		// station, whose search sends null for it.
		if got := factionAllegianceNames[search.AllegianceIndependent]; got != "Independent" {
			t.Errorf("independent is sent as %q, want Independent", got)
		}
	})
	t.Run("SystemGovernment", func(t *testing.T) {
		list := recordedList(t, fieldSystemGovernment)
		namesMapped(t, search.AllSystemGovernments(), systemGovernmentNames, list)
		for name, g := range systemGovernmentsByName {
			if systemGovernmentNames[g] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, g, systemGovernmentNames[g])
			}
		}
		// The two lists of Spansh's named government differ by the
		// governments of stations alone.
		for _, g := range search.AllGovernments() {
			if slices.Contains(search.AllSystemGovernments(), g) {
				continue
			}
			if slices.Contains(list, governmentNames[g]) {
				t.Errorf("the systems list holds %q, of the station-only government %s", governmentNames[g], g)
			}
		}
	})
	t.Run("Economy", func(t *testing.T) {
		namesMapped(t, search.AllEconomies(), economyNames, recordedList(t, fieldPrimaryEconomy))
		for name, e := range economiesByName {
			if economyNames[e] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, e, economyNames[e])
			}
			if words := strings.ReplaceAll(strings.ToLower(name), " ", "_"); words != string(e) {
				t.Errorf("%s maps to %q, which is not its words", e, name)
			}
		}
	})
	t.Run("PowerState", func(t *testing.T) {
		namesMapped(t, search.AllPowerStates(), powerStateNames, recordedList(t, fieldPowerState))
		for name, s := range powerStatesByName {
			if powerStateNames[s] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, s, powerStateNames[s])
			}
		}
	})
	t.Run("BodySignal", func(t *testing.T) {
		namesMapped(t, search.AllBodySignals(), signalNames, recordedList(t, fieldSignals))
		for name, kind := range signalsByName {
			if signalNames[kind] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, kind, signalNames[kind])
			}
		}
		// The signals list also names every hotspot mineral; none of them is
		// a surface signal kind.
		for _, mineral := range recordedList(t, fieldRingSignals) {
			if kind, ok := signalsByName[mineral]; ok {
				t.Errorf("the hotspot mineral %q decodes as the signal kind %v", mineral, kind)
			}
		}
	})
	t.Run("RingType", func(t *testing.T) {
		namesMapped(t, search.AllRingTypes(), ringTypeNames, recordedList(t, fieldRings))
		for name, typ := range ringTypesByName {
			if ringTypeNames[typ] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, typ, ringTypeNames[typ])
			}
		}
	})
	t.Run("Genus", func(t *testing.T) {
		// One Spansh name each, exactly as the list spells it; Spansh's own
		// names are never values of the domain.
		namesMapped(t, search.AllGenera(), genusNames, recordedList(t, fieldGenuses))
		for name, g := range generaByName {
			if genusNames[g] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, g, genusNames[g])
			}
			if slices.Contains(search.AllGenera(), search.Genus(name)) {
				t.Errorf("Spansh's name %q is a value of the domain", name)
			}
		}
	})
	t.Run("ModuleRating", func(t *testing.T) {
		namesMapped(t, search.AllModuleRatings(), ratingNames, recordedList(t, fieldModuleRating))
		for name, rating := range ratingsByName {
			if ratingNames[rating] != name {
				t.Errorf("decoding %q gives %v, which maps back to %q", name, rating, ratingNames[rating])
			}
		}
	})
	t.Run("StarKind", func(t *testing.T) {
		// One kind to many subtypes: every kind has at least one, the table
		// holds no other kind, and every subtype is in the recorded subtype
		// list. TestEveryStarSubtypeHasOneKind checks that no subtype has two
		// kinds.
		if len(starSubtypes) != len(search.AllStarKinds()) {
			t.Errorf("the table maps %d kinds; the domain has %d", len(starSubtypes), len(search.AllStarKinds()))
		}
		list := recordedList(t, fieldSubtype)
		for _, k := range search.AllStarKinds() {
			subtypes, ok := starSubtypes[k]
			if !ok || len(subtypes) == 0 {
				t.Errorf("%v has no Spansh subtype", k)
			}
			for _, s := range subtypes {
				if !slices.Contains(list, s) {
					t.Errorf("%v maps to %q, which the recorded list does not hold", k, s)
				}
				if got := starKindsBySubtype[s]; got != k {
					t.Errorf("decoding %q gives %v, want %v", s, got, k)
				}
			}
		}
		// Every star search asks for the one type the type list must hold.
		if !slices.Contains(recordedList(t, fieldBodyType), starType) {
			t.Errorf("the recorded type list lacks %q", starType)
		}
	})
	t.Run("ModuleClass", func(t *testing.T) {
		// Every class the domain allows is in the recorded class list, as a
		// number.
		classes := recordedList(t, fieldModuleClass)
		for class := search.MinModuleClass; class <= search.MaxModuleClass; class++ {
			if !slices.Contains(classes, strconv.Itoa(class)) {
				t.Errorf("class %d is not in the recorded class list %q", class, classes)
			}
		}
	})
}

// TestTheUpdatesSpanshNames pins the Spansh names of the service and the
// security levels the game's update 4.5.0.0 added. The service is the name
// Spansh gave it in place of the game's symbol, UnderworldContact; each
// criminal level is its new name and then its raw game text key, both of
// which Spansh's list held on 2026-12-12. TestLiveValueLists checks that
// Spansh's list still holds the service's name, and TestLiveSystemLists that
// it still holds each level's new name; it logs a raw key the list no longer
// holds, which a search then leaves out.
func TestTheUpdatesSpanshNames(t *testing.T) {
	t.Run(string(search.ServiceRecordCleaner), func(t *testing.T) {
		if got := serviceNames[search.ServiceRecordCleaner]; got != "Record Cleaner" {
			t.Errorf("the Spansh name is %q, want Record Cleaner", got)
		}
	})
	for _, c := range []struct {
		level search.Security
		names []string // the new name, then the raw key
	}{
		{search.SecurityLowCriminal, []string{"Low Criminal", "$GALAXY_MAP_SECURITY_low_criminal;"}},
		{search.SecurityMediumCriminal, []string{"Medium Criminal", "$GALAXY_MAP_SECURITY_medium_criminal;"}},
		{search.SecurityHighCriminal, []string{"High Criminal", "$GALAXY_MAP_SECURITY_high_criminal;"}},
	} {
		t.Run(string(c.level), func(t *testing.T) {
			if got := securityNames[c.level]; !slices.Equal(got, c.names) {
				t.Errorf("the Spansh names are %q, want %q", got, c.names)
			}
			for _, name := range c.names {
				if got := securitiesByName[name]; got != c.level {
					t.Errorf("%q decodes as %q, want %q", name, got, c.level)
				}
			}
		})
	}
}
