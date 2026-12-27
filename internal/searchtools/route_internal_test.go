package searchtools

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestRouteWordsCoverTheDomainsLists walks the closed lists of the domain that
// plan_route words by a map or a switch: each value has words, and those of
// one list differ.
func TestRouteWordsCoverTheDomainsLists(t *testing.T) {
	distinct := func(t *testing.T, seen map[string]bool, value, words string) {
		t.Helper()
		if words == "" || seen[words] {
			t.Errorf("%s has the words %q, want words of its own", value, words)
		}
		seen[words] = true
	}
	t.Run("figures", func(t *testing.T) {
		seen := map[string]bool{}
		for _, f := range search.AllShipFigures() {
			distinct(t, seen, string(f), routeFigureArgs[f])
		}
	})
	t.Run("origins", func(t *testing.T) {
		seen := map[string]bool{}
		for _, o := range search.AllFigureOrigins() {
			distinct(t, seen, string(o), originWords[o])
		}
	})
	t.Run("faults_of_a_ship", func(t *testing.T) {
		seen := map[string]bool{}
		id := uint64(3)
		for _, k := range search.AllShipFaultKinds() {
			fault := search.ShipFault{Kind: k, Figures: []search.ShipFigure{search.FigureMainTank}}
			switch k {
			case search.ShipFaultBelowMin, search.ShipFaultAboveMax, search.ShipFaultNotFinite:
				// Three kinds of one thing, a figure outside its limits.
				fault.Figures = []search.ShipFigure{search.FigureFuelPower}
				if text := shipFaultText(&search.RouteShipError{Faults: []search.ShipFault{fault}}, &id); !strings.Contains(text, "outside the limits the tool's input schema gives are fuel_power.") {
					t.Errorf("%s: %q does not name the argument", k, text)
				}
				continue
			}
			distinct(t, seen, string(k), shipFaultText(&search.RouteShipError{Faults: []search.ShipFault{fault}}, &id))
		}
	})
	t.Run("what_holds_a_route_back", func(t *testing.T) {
		seen := map[string]bool{}
		for _, r := range search.AllRouteBusyReasons() {
			distinct(t, seen, string(r), busyText(&search.RouteBusyError{Reason: r}))
		}
	})
	t.Run("starts_that_failed", func(t *testing.T) {
		seen := map[string]bool{}
		for _, p := range search.AllRouteStartProblems() {
			distinct(t, seen, string(p), startText(&search.RouteStartError{Problem: p}))
		}
	})
}
