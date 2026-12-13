package commander

import (
	"reflect"
	"slices"
	"testing"
)

// asIfNotReady returns warnings with each WarnSideFileUnusable turned into
// the WarnSideFileNotReady of the same file, so that a view of an unusable
// file can be compared whole with the view of the same file not ready.
func asIfNotReady(ws []Warning) []Warning {
	out := slices.Clone(ws)
	for i, w := range out {
		if w.Kind == WarnSideFileUnusable {
			out[i].Kind = WarnSideFileNotReady
		}
	}
	return out
}

// TestSideFileUnusableIsWarned checks the five judges on a side file that is
// unusable: each warns of it, naming the file, and judges everything else as
// for a file not ready, the same parts with the same Known; the route is not
// known, never "no route plotted".
func TestSideFileUnusableIsWarned(t *testing.T) {
	// check compares the view of an unusable file with that of the same file
	// not ready: the unusable warning is there, naming the file, the warning
	// of a file not ready is not, and all else is equal.
	check := func(t *testing.T, file SideFileKind, unusable, notReady []Warning, sameOtherwise func() bool) {
		t.Helper()
		if !slices.Contains(unusable, Warning{Kind: WarnSideFileUnusable, File: file}) {
			t.Errorf("warnings %+v, want the file unusable", unusable)
		}
		if slices.ContainsFunc(unusable, func(w Warning) bool { return w.Kind == WarnSideFileNotReady }) {
			t.Errorf("warnings %+v of an unusable file say it was not ready", unusable)
		}
		if !reflect.DeepEqual(asIfNotReady(unusable), notReady) {
			t.Errorf("warnings %+v, want those of a file not ready %+v but for its kind", unusable, notReady)
		}
		if !sameOtherwise() {
			t.Error("the view of an unusable file differs from that of a file not ready")
		}
	}

	t.Run("status", func(t *testing.T) {
		u := withStatus(t, SideFile[Status]{State: SideUnusable})
		n := withStatus(t, SideFile[Status]{State: SideNotReady})
		check(t, StatusSideFile, u.Warnings, n.Warnings, func() bool {
			return u.Credits == n.Credits && u.LegalState == n.LegalState && u.Place == n.Place && u.Ship == n.Ship
		})
		if u.LegalState.Known != NotWrittenYet || u.Credits.FromStatusFile {
			t.Errorf("legal state %+v, credits %+v; want the legal state not written and the login's credits", u.LegalState, u.Credits)
		}
	})
	t.Run("power", func(t *testing.T) {
		u := withPowerFile(t, SideFile[ModulePower]{State: SideUnusable}, aboard()...)
		n := withPowerFile(t, SideFile[ModulePower]{State: SideNotReady}, aboard()...)
		check(t, ModulePowerSideFile, u.Warnings, n.Warnings, func() bool {
			return reflect.DeepEqual(u.Power, n.Power) && reflect.DeepEqual(u.Loadout, n.Loadout)
		})
		if u.Power.Draw != NotWrittenYet || u.Power.Capacity != KnownYes {
			t.Errorf("power %+v, want no draw and the capacity", u.Power)
		}
		for _, m := range u.Loadout.Modules {
			if m.PowerMW.Given {
				t.Errorf("%s draws %+v from an unusable file", m.Slot, m.PowerMW)
			}
		}
	})
	t.Run("route", func(t *testing.T) {
		u := routeFrom(t, SideFile[Route]{State: SideUnusable})
		n := routeFrom(t, SideFile[Route]{State: SideNotReady})
		check(t, RouteSideFile, u.Warnings, n.Warnings, func() bool { return reflect.DeepEqual(u.Route, n.Route) })
		if u.Route.Known != NotWrittenYet || u.Route.HasRoute {
			t.Errorf("route %+v, want not known: an unusable file is not one that plots no route", u.Route)
		}
		// Only an absent file is no route.
		if a := routeFrom(t, SideFile[Route]{}); a.Route.Known != KnownYes || a.Route.HasRoute || len(a.Warnings) != 0 {
			t.Errorf("no file: route %+v, warnings %+v; want no route plotted, known, with no warning", a.Route, a.Warnings)
		}
	})
	t.Run("cargo", func(t *testing.T) {
		u := cargoWith(t, SideFile[CargoFile]{State: SideUnusable}, aboard()...)
		n := cargoWith(t, SideFile[CargoFile]{State: SideNotReady}, aboard()...)
		check(t, CargoSideFile, u.Warnings, n.Warnings, func() bool {
			return reflect.DeepEqual(u.Cargo, n.Cargo) && u.Capacity == n.Capacity && u.RoomT == n.RoomT && u.LegalState == n.LegalState
		})
		if u.Cargo.Known != NotWrittenYet {
			t.Errorf("cargo %+v, want not written yet", u.Cargo)
		}
	})
	t.Run("market", func(t *testing.T) {
		u, _ := marketFrom(t, SideFile[MarketFile]{State: SideUnusable}, dockedHere())
		n, _ := marketFrom(t, SideFile[MarketFile]{State: SideNotReady}, dockedHere())
		check(t, MarketSideFile, u.Warnings, n.Warnings, func() bool { return reflect.DeepEqual(u.Market, n.Market) })
		if u.Market.Known != NotWrittenYet {
			t.Errorf("market %+v, want not written yet", u.Market)
		}
	})
	t.Run("one_place_decides", func(t *testing.T) {
		for state, want := range map[SideState][]Warning{
			SideAbsent:   nil,
			SidePresent:  nil,
			SideNotReady: {{Kind: WarnSideFileNotReady, File: CargoSideFile}},
			SideUnusable: {{Kind: WarnSideFileUnusable, File: CargoSideFile}},
		} {
			if got := sideFileWarnings(state, CargoSideFile); !reflect.DeepEqual(got, want) {
				t.Errorf("sideFileWarnings(%v) = %+v, want %+v", state, got, want)
			}
		}
	})
}
