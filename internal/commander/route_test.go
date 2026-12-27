package commander

import (
	"slices"
	"testing"
)

func TestRouteLimits(t *testing.T) {
	if DefaultRouteStops != 25 || MaxRouteStops != 100 || MaxDetailedModules != 10 {
		t.Errorf("limits %d, %d, %d; want 25, 100 and 10", DefaultRouteStops, MaxRouteStops, MaxDetailedModules)
	}
}

// routeFile returns a NavRoute.json of five stops plotted at minute 5 from
// Sol, with the star classes G, K, M, N and DA, each jump 5 light years.
func routeFile() SideFile[Route] {
	return SideFile[Route]{State: SidePresent, At: at(5), Value: Route{Event: "NavRoute", Stops: []RouteStop{
		{System: "Sol", Address: 1, Pos: [3]float64{0, 0, 0}, StarClass: "G"},
		{System: "Alpha Centauri", Address: 2, Pos: [3]float64{3, 4, 0}, StarClass: "K"},
		{System: "Wolf 359", Address: 3, Pos: [3]float64{6, 8, 0}, StarClass: "M"},
		{System: "Lalande 21185", Address: 4, Pos: [3]float64{9, 12, 0}, StarClass: "N"},
		{System: "Sirius", Address: 5, Pos: [3]float64{12, 16, 0}, StarClass: "DA"},
	}}}
}

// routeFrom asks Route of a Tracker over a session in Sol followed by
// events, with a NavRoute.json.
func routeFrom(t *testing.T, f SideFile[Route], events ...Event) RouteView {
	t.Helper()
	src := source(file(0, append(session(0, pilot, pilotFID, "Sol", 1000), events...)...))
	src.route = f
	v, err := track(src).Route(t.Context())
	if err != nil {
		t.Fatalf("Route: %v", err)
	}
	if src.routeCalls != 1 || src.modulePowerCalls != 0 || src.statusCalls != 0 {
		t.Errorf("side files read: route %d, power %d, status %d; want NavRoute.json once", src.routeCalls, src.modulePowerCalls, src.statusCalls)
	}
	return v
}

// systems returns the systems of stops, in order.
func systems(stops []PlottedStop) []string {
	out := make([]string, len(stops))
	for i, s := range stops {
		out[i] = s.System
	}
	return out
}

func TestRoute(t *testing.T) {
	elsewhere := Warning{Kind: WarnRoutePlottedElsewhere}
	t.Run("on_the_route", func(t *testing.T) {
		v := routeFrom(t, routeFile(), jumped(10, "Alpha Centauri"))
		r := v.Route
		if r.Known != KnownYes || !r.HasRoute || !r.OnRoute || r.JumpsLeft != 3 || r.DistanceLeftLY != 15 || r.ScoopableLeft != 1 {
			t.Errorf("route %+v; want on it, 3 jumps and 15 ly left, 1 scoopable", r)
		}
		if !r.PlottedAt.Equal(at(5)) || r.Destination.System != "Sirius" {
			t.Errorf("plotted at %v to %q", r.PlottedAt, r.Destination.System)
		}
		if got := systems(r.Ahead); !slices.Equal(got, []string{"Wolf 359", "Lalande 21185", "Sirius"}) {
			t.Errorf("stops ahead %v", got)
		}
		var scoop []bool
		for _, s := range r.Ahead {
			scoop = append(scoop, s.Scoopable())
		}
		if !slices.Equal(scoop, []bool{true, false, false}) {
			t.Errorf("scoopable %v, want true, false, false", scoop)
		}
		if s := r.Ahead[1]; !s.InTable || s.Star.Kind != "neutron_star" || s.StarClass != "N" {
			t.Errorf("stop %+v, want a neutron star from the table", s)
		}
		if slices.Contains(v.Warnings, elsewhere) {
			t.Errorf("warnings %+v on the route", v.Warnings)
		}
		// At the start of the route, every jump is left; the system is
		// matched in any capitals.
		if r := routeFrom(t, routeFile(), jumped(10, "SOL")).Route; !r.OnRoute || r.JumpsLeft != 4 || r.DistanceLeftLY != 20 || r.ScoopableLeft != 2 {
			t.Errorf("at the start: %+v", r)
		}
	})
	t.Run("plotted_from_elsewhere", func(t *testing.T) {
		v := routeFrom(t, routeFile(), jumped(10, "Achenar"))
		r := v.Route
		if !r.HasRoute || r.OnRoute || r.JumpsLeft != 0 || r.DistanceLeftLY != 0 || len(r.Ahead) != 5 || r.ScoopableLeft != 3 {
			t.Errorf("route %+v; want the whole route, not on it, no jumps left, 3 scoopable", r)
		}
		if !slices.Contains(v.Warnings, elsewhere) {
			t.Errorf("warnings %+v, want the route plotted elsewhere", v.Warnings)
		}
	})
	t.Run("at_the_last_stop", func(t *testing.T) {
		r := routeFrom(t, routeFile(), jumped(10, "Sirius")).Route
		if !r.HasRoute || !r.OnRoute || r.JumpsLeft != 0 || r.DistanceLeftLY != 0 || len(r.Ahead) != 0 || r.ScoopableLeft != 0 {
			t.Errorf("route %+v; want on it with nothing left", r)
		}
	})
	t.Run("cleared", func(t *testing.T) {
		f := SideFile[Route]{State: SidePresent, At: at(5), Value: Route{Event: RouteClearEvent}}
		if r := routeFrom(t, f).Route; r.Known != KnownYes || r.HasRoute {
			t.Errorf("route %+v of a cleared file, want no route", r)
		}
		f.Value.Event = "NavRoute"
		if r := routeFrom(t, f).Route; r.Known != KnownYes || r.HasRoute {
			t.Errorf("route %+v of an empty list, want no route", r)
		}
		// A cleared file is no route even when it lists stops.
		f = routeFile()
		f.Value.Event = RouteClearEvent
		if r := routeFrom(t, f).Route; r.HasRoute {
			t.Errorf("route %+v of a cleared file with stops, want no route", r)
		}
	})
	t.Run("no_file", func(t *testing.T) {
		v := routeFrom(t, SideFile[Route]{})
		if v.Route.Known != KnownYes || v.Route.HasRoute || len(v.Warnings) != 0 {
			t.Errorf("route %+v, warnings %+v; want no route and no warning", v.Route, v.Warnings)
		}
	})
	t.Run("jump_lengths", func(t *testing.T) {
		f := SideFile[Route]{State: SidePresent, At: at(5), Value: Route{Event: "NavRoute", Stops: []RouteStop{
			{System: "Sol", Pos: [3]float64{0, 0, 0}, StarClass: "G"},
			{System: "Alpha Centauri", Pos: [3]float64{1, 2, 2}, StarClass: "K"},
			{System: "Wolf 359", Pos: [3]float64{3, 5, 8}, StarClass: "M"},
			{System: "Sirius", Pos: [3]float64{3, 5, -4.5}, StarClass: "A"},
		}}}
		r := routeFrom(t, f, jumped(10, "Sol")).Route
		var lengths []float64
		for _, s := range r.Ahead {
			lengths = append(lengths, s.JumpLY.Value)
		}
		if !slices.Equal(lengths, []float64{3, 7, 12.5}) || r.DistanceLeftLY != 22.5 {
			t.Errorf("jump lengths %v, total %v; want 3, 7 and 12.5, 22.5 in all", lengths, r.DistanceLeftLY)
		}
		// The route's first stop has no jump before it.
		r = routeFrom(t, f, jumped(10, "Achenar")).Route
		if r.Ahead[0].JumpLY.Given || !r.Ahead[1].JumpLY.Given {
			t.Errorf("first stop %+v, second %+v; want no jump before the first only", r.Ahead[0], r.Ahead[1])
		}
	})
	t.Run("unknown_star_class", func(t *testing.T) {
		f := routeFile()
		f.Value.Stops[2].StarClass = "MadeUp"
		r := routeFrom(t, f, jumped(10, "Alpha Centauri")).Route
		if s := r.Ahead[0]; s.InTable || s.Scoopable() || s.StarClass != "MadeUp" || r.ScoopableLeft != 0 {
			t.Errorf("stop %+v of an unknown class, want shown as written and not scoopable", s)
		}
	})
	t.Run("file_not_ready", func(t *testing.T) {
		v := routeFrom(t, SideFile[Route]{State: SideNotReady})
		if v.Route.Known != NotWrittenYet || !slices.Contains(v.Warnings, Warning{Kind: WarnSideFileNotReady, File: RouteSideFile}) {
			t.Errorf("route %+v, warnings %+v; want the file not ready", v.Route, v.Warnings)
		}
	})
	t.Run("file_of_another_commander", func(t *testing.T) {
		src := source(file(0, append(session(0, other, otherFID, "Achenar", 1), session(20, pilot, pilotFID, "Sol", 1000)...)...))
		src.route = routeFile() // written while the other commander played
		v, err := track(src).Route(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if v.Route.Known != NotWrittenYet || v.Route.HasRoute || !slices.Contains(v.Warnings, Warning{Kind: WarnSideFileOfAnotherCommander, File: RouteSideFile}) {
			t.Errorf("route %+v, warnings %+v; want the other commander's file discarded", v.Route, v.Warnings)
		}
	})
	t.Run("place_not_known", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID))
		r, w := s.judgeRoute(routeFile())
		if !r.HasRoute || r.OnRoute || len(r.Ahead) != 5 || len(w) != 0 {
			t.Errorf("route %+v, warnings %+v; want the whole route and no warning while the place is not known", r, w)
		}
		if r, _ := NewState().judgeRoute(routeFile()); r.Known != NotInJournals {
			t.Errorf("route %+v with no commander", r)
		}
	})
}

func TestRouteGivesThePlayersSystem(t *testing.T) {
	t.Run("on_the_route", func(t *testing.T) {
		r := routeFrom(t, routeFile(), jumped(10, "Alpha Centauri")).Route
		if !r.OnRoute || r.PlayerSystem != (PlayerSystem{Known: KnownYes, System: "Alpha Centauri"}) {
			t.Errorf("player's system %+v, on the route %v; want Alpha Centauri, on it", r.PlayerSystem, r.OnRoute)
		}
	})
	t.Run("not_on_the_route", func(t *testing.T) {
		r := routeFrom(t, routeFile(), jumped(10, "Achenar")).Route
		if r.OnRoute || r.PlayerSystem != (PlayerSystem{Known: KnownYes, System: "Achenar"}) {
			t.Errorf("player's system %+v, on the route %v; want Achenar, not on it", r.PlayerSystem, r.OnRoute)
		}
	})
	t.Run("place_not_known", func(t *testing.T) {
		// Asked while the login is still arriving, and once it has come with
		// no line of a place.
		arriving := []Event{login(0, pilot, pilotFID)}
		for want, events := range map[Known][]Event{
			NotWrittenYet: arriving,
			NotInJournals: append(arriving, LoginListsArrived{Stamp: st(1)}),
		} {
			src := source(file(0, events...))
			src.route = routeFile()
			v, err := track(src).Route(t.Context())
			if err != nil {
				t.Fatalf("Route: %v", err)
			}
			r := v.Route
			if !r.HasRoute || r.OnRoute || r.PlayerSystem != (PlayerSystem{Known: want}) {
				t.Errorf("route %+v; want a route and the player's system %v", r, want)
			}
			if got := systems(r.Ahead); !slices.Equal(got, []string{"Sol", "Alpha Centauri", "Wolf 359", "Lalande 21185", "Sirius"}) {
				t.Errorf("stops %v, want the whole route", got)
			}
			if slices.Contains(v.Warnings, Warning{Kind: WarnRoutePlottedElsewhere}) {
				t.Errorf("warnings %+v, want none of a route plotted elsewhere: nobody knows", v.Warnings)
			}
		}
	})
	t.Run("no_route_and_a_route_not_known", func(t *testing.T) {
		for _, f := range []SideFile[Route]{{}, {State: SideNotReady}} {
			if r := routeFrom(t, f, jumped(10, "Sol")).Route; r.PlayerSystem != (PlayerSystem{}) {
				t.Errorf("player's system %+v with no route to judge, want none", r.PlayerSystem)
			}
		}
	})
}
