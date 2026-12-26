package search_test

import (
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover who may dock at a fleet carrier: the one rule
// of a station's access.

func TestCarrierDockingAccessOf(t *testing.T) {
	of := func(c search.StationClass, given search.CarrierDockingAccess) search.CarrierDockingAccess {
		return search.Station{Class: c, CarrierDockingAccess: given}.DockingAccess()
	}
	t.Run("each_value", func(t *testing.T) {
		for _, a := range search.AllCarrierDockingAccesses() {
			if got := of(search.ClassFleetCarrier, a); got != a {
				t.Errorf("a carrier given %q has the access %q", a, got)
			}
		}
	})
	t.Run("nothing_is_unknown", func(t *testing.T) {
		if got := of(search.ClassFleetCarrier, ""); got != search.DockingUnknown {
			t.Errorf("a carrier given no access has %q, want unknown", got)
		}
	})
	t.Run("outside_the_set_is_unknown", func(t *testing.T) {
		for _, a := range []search.CarrierDockingAccess{"All", "Squadron Friends", "crew_only", " "} {
			if got := of(search.ClassFleetCarrier, a); got != search.DockingUnknown {
				t.Errorf("a carrier given %q has %q, want unknown", a, got)
			}
		}
	})
	t.Run("none_is_not_unknown", func(t *testing.T) {
		if got := of(search.ClassFleetCarrier, "none"); got != search.DockingNone || got == search.DockingUnknown {
			t.Errorf("a carrier given none has %q, want none", got)
		}
	})
	t.Run("no_fleet_carrier_has_none", func(t *testing.T) {
		for _, c := range append(search.AllStationClasses(), "") {
			if c == search.ClassFleetCarrier {
				continue
			}
			for _, a := range append(search.AllCarrierDockingAccesses(), "", "crew_only") {
				if got := of(c, a); got != "" {
					t.Errorf("a station of the class %q given %q has the access %q, want the empty value", c, a, got)
				}
			}
		}
	})
}
