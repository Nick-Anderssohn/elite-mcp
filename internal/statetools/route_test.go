package statetools_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestPlottedRouteBuildsOutput checks that plotted_route maps a view to the
// answer it specifies, with the page asked for.
func TestPlottedRouteBuildsOutput(t *testing.T) {
	t.Run("on_the_route", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{route: routeView()}, plottedRoute, map[string]any{})
		for field, want := range map[string]any{
			"has_route": true, "plotted_at": timestamp(changedAt), "on_route": true,
			"jumps_left": 3.0, "distance_left_ly": 30.0, "scoopable_stops_left": 1.0,
			"stops_total": 3.0, "page": 0.0,
		} {
			if got[field] != want {
				t.Errorf("%s = %v, want %v", field, got[field], want)
			}
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("next_page = %v; every stop is on the first page", got["next_page"])
		}
		want := []any{
			map[string]any{"system": "Barnard's Star", "star_class": "M", "star_kind": "m", "scoopable": true, "jump_ly": 12.0},
			map[string]any{"system": "Jackson's Lighthouse", "star_class": "N", "star_kind": "neutron_star", "scoopable": false, "jump_ly": 10.0},
			map[string]any{"system": "Example Dwarf", "star_class": "DA", "star_kind": "white_dwarf", "scoopable": false, "jump_ly": 8.0},
		}
		if !reflect.DeepEqual(got["stops"], want) {
			t.Errorf("stops =\n%v\nwant\n%v", got["stops"], want)
		}
		if !reflect.DeepEqual(got["destination"], want[2]) {
			t.Errorf("destination = %v, want the last stop %v", got["destination"], want[2])
		}
	})

	t.Run("plotted_from_elsewhere", func(t *testing.T) {
		v := routeView()
		all := []commander.PlottedStop{
			stop("Sol", "G", commander.Opt[float64]{}),
			stop("Epsilon Eridani", "K", commander.Some(5.0)),
			stop("Made Up Class", "XX", commander.Some(7.5)),
		}
		v.Route = commander.PlottedRoute{
			Known: commander.KnownYes, HasRoute: true, PlottedAt: changedAt, Destination: all[2],
			ScoopableLeft: 2, Ahead: all,
		}
		v.Warnings = []commander.Warning{{Kind: commander.WarnRoutePlottedElsewhere}}
		_, got := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{})
		if got["on_route"] != false || got["stops_total"] != 3.0 || got["scoopable_stops_left"] != 2.0 {
			t.Errorf("on_route, stops_total, scoopable_stops_left = %v, %v, %v; want false, 3, 2", got["on_route"], got["stops_total"], got["scoopable_stops_left"])
		}
		for _, field := range []string{"jumps_left", "distance_left_ly"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and the player is not on the route", field)
			}
		}
		stops := rowsOf(t, got, "stops")
		if _, ok := stops[0]["jump_ly"]; ok {
			t.Errorf("the route's first stop has a jump: %v", stops[0])
		}
		for _, field := range []string{"star_kind", "scoopable"} {
			if _, ok := stops[2][field]; ok {
				t.Errorf("a stop whose class no table knows has %s: %v", field, stops[2])
			}
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "plotted from another system") {
			t.Errorf("warnings = %q, want the one that the route was plotted elsewhere", w)
		}
	})

	t.Run("no_route", func(t *testing.T) {
		v := routeView()
		v.Route = commander.PlottedRoute{Known: commander.KnownYes}
		_, got := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{})
		if got["has_route"] != false || got["stops_total"] != 0.0 {
			t.Errorf("has_route, stops_total = %v, %v; want false, 0", got["has_route"], got["stops_total"])
		}
		if stops := rowsOf(t, got, "stops"); len(stops) != 0 {
			t.Errorf("stops = %v, want an empty list", stops)
		}
		for _, field := range []string{"plotted_at", "destination", "on_route", "jumps_left", "scoopable_stops_left", "next_page"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and there is no route", field)
			}
		}
	})

	t.Run("route_not_known", func(t *testing.T) {
		v := routeView()
		v.Route = commander.PlottedRoute{Known: commander.NotWrittenYet}
		v.Warnings = []commander.Warning{{Kind: commander.WarnSideFileOfAnotherCommander, File: commander.RouteSideFile}}
		_, got := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{})
		if _, ok := got["has_route"]; ok {
			t.Errorf("has_route = %v, and the route is not known", got["has_route"])
		}
		if e := notKnownEntry(t, got, "route"); !strings.Contains(e["how_to_get_it"].(string), "galaxy map") {
			t.Errorf("the route's entry = %v, want what makes the game write it", e)
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "NavRoute.json") {
			t.Errorf("warnings = %q, want the one about the file", w)
		}
	})

	t.Run("second_page", func(t *testing.T) {
		v := routeView()
		var ahead []commander.PlottedStop
		for range 5 {
			ahead = append(ahead, v.Route.Ahead...)
		}
		v.Route.Ahead = ahead // 15 stops
		_, got := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{"limit": 4, "page": 1})
		stops := rowsOf(t, got, "stops")
		if len(stops) != 4 || stops[0]["system"] != "Jackson's Lighthouse" {
			t.Errorf("stops = %v, want the fifth to the eighth", stops)
		}
		if got["page"] != 1.0 || got["next_page"] != 2.0 || got["stops_total"] != 15.0 {
			t.Errorf("page, next_page, stops_total = %v, %v, %v; want 1, 2, 15", got["page"], got["next_page"], got["stops_total"])
		}

		_, last := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{"limit": 4, "page": 3})
		if n := len(rowsOf(t, last, "stops")); n != 3 {
			t.Errorf("the last page has %d stops, want 3", n)
		}
		if _, ok := last["next_page"]; ok {
			t.Errorf("the last page has next_page %v", last["next_page"])
		}

		_, past := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{"limit": 4, "page": 1 << 40})
		if n := len(rowsOf(t, past, "stops")); n != 0 || past["stops_total"] != 15.0 {
			t.Errorf("a page past the last has %d stops and stops_total %v, want 0 and 15", n, past["stops_total"])
		}
	})
}
