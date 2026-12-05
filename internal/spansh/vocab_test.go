package spansh

import (
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// namesMapped checks one name mapping: every domain value has a Spansh
// string, the table holds nothing else, no two values share a string, and
// every string is in the recorded list for its field. The live test checks
// the same strings against today's lists.
func namesMapped[T comparable](t *testing.T, all []T, names map[T]string, list []string) {
	t.Helper()
	if len(names) != len(all) {
		t.Errorf("the table maps %d values; the domain has %d", len(names), len(all))
	}
	seen := map[string]T{}
	for _, v := range all {
		name, ok := names[v]
		if !ok {
			t.Errorf("%v has no Spansh string", v)
			continue
		}
		if other, dup := seen[name]; dup {
			t.Errorf("%v and %v both map to %q", other, v, name)
		}
		seen[name] = v
		if !slices.Contains(list, name) {
			t.Errorf("%v maps to %q, which the recorded list does not hold", v, name)
		}
	}
}

// TestEveryDomainValueIsMapped checks that every value of every closed set
// has its Spansh mapping, one subtest per set, named after the set's type.
func TestEveryDomainValueIsMapped(t *testing.T) {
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
		// The price sort is not mapped yet: its key depends on the trade side
		// and holds the commodity's exact name, so it cannot be a fixed entry
		// in this table. Until it is mapped, a price-sorted query is refused
		// before anything is sent (TestStationSearchRejectsUnnormalisedQuery).
		// Mapping it must also remove this exception.
		sorts := slices.DeleteFunc(search.AllStationSorts(), func(s search.StationSort) bool { return s == search.SortPrice })
		if _, ok := sortKeys[search.SortPrice]; ok {
			t.Error("the price sort has a fixed key; it depends on the side and the commodity")
		}
		if len(sortKeys) != len(sorts) {
			t.Errorf("the table maps %d sorts; the domain has %d besides price", len(sortKeys), len(sorts))
		}
		for _, s := range sorts {
			if _, ok := sortKeys[s]; !ok {
				t.Errorf("%v has no sort key", s)
			}
		}
	})
}
