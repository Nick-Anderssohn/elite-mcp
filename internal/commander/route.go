package commander

import (
	"math"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The route plotted in the galaxy map, read from NavRoute.json. The rules,
// a row of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4:
//
//   - A file whose event is RouteClearEvent, or whose list is empty, is no
//     route. Otherwise the route is shown with the time it was plotted.
//   - Jumps left are counted from the current system's place in the route.
//     When the current system is the last stop, none is left. When the
//     player is not on the route, it was plotted from elsewhere, and no
//     jumps left are given. The route carries the system it was judged
//     against, or why that is not known; it is then the whole route, with no
//     word of where it was plotted from.
//   - The length of each jump is worked out here, from the coordinates in
//     the file, and so are the totals over the stops ahead.
//   - A file of another commander is discarded, as every side file is.

// The limits of a page of a route's stops.
const (
	// DefaultRouteStops is how many stops one page holds when the question
	// does not say.
	DefaultRouteStops = 25
	// MaxRouteStops is the most stops one page may hold.
	MaxRouteStops = 100
)

// PlottedRoute is the route plotted in the galaxy map. Its values are set
// only when Known is KnownYes, and the route's only when HasRoute is true.
type PlottedRoute struct {
	// Known is KnownYes when NavRoute.json was read or is absent, and
	// NotWrittenYet when it was not ready or was another commander's.
	Known Known
	// HasRoute is false when no file is present, or it holds a cleared or
	// an empty route.
	HasRoute bool
	// PlottedAt is the file's own time.
	PlottedAt time.Time
	// Destination is the last stop.
	Destination PlottedStop
	// PlayerSystem is the system the route was judged against.
	PlayerSystem PlayerSystem
	// OnRoute is true when the player's system is a stop of the route, and
	// false when it is not one or PlayerSystem is not known.
	OnRoute bool
	// JumpsLeft and DistanceLeftLY are the jumps after the player's system
	// and the sum of their lengths, in light years: set only when OnRoute.
	JumpsLeft      int
	DistanceLeftLY float64
	// ScoopableLeft is how many stops of Ahead have a star a ship can scoop
	// fuel from.
	ScoopableLeft int
	// Ahead is the stops after the player's system when OnRoute, and the
	// whole route otherwise, in the route's order.
	Ahead []PlottedStop
}

// PlayerSystem is the system the player is in, which a route is judged
// against. System is set only when Known is KnownYes; otherwise Known says why
// the place is not known, and nobody can tell whether the player is on the
// route.
type PlayerSystem struct {
	Known  Known
	System string
}

// PlottedStop is one stop of a route as answered, with what the star class
// table says of its arrival star.
type PlottedStop struct {
	System string
	// StarClass is the class of the star the jump arrives at, as the game
	// writes it.
	StarClass string
	// Star is what the star class table says about StarClass; InTable is
	// false when it holds no row for it, and Star then is zero.
	Star    gamedata.StarClass
	InTable bool
	// JumpLY is the length of the jump from the stop before, in light
	// years; not given for the route's first stop.
	JumpLY Opt[float64]
}

// Scoopable says whether a ship can scoop fuel from the stop's star.
func (r PlottedStop) Scoopable() bool { return r.InTable && r.Star.Scoopable }

// judgeRoute judges NavRoute.json against the state: the route, and the
// warnings about it. Only an absent file means that no route is plotted: a
// file not ready or unusable leaves the route not known, with its warning.
func (s *State) judgeRoute(f SideFile[Route]) (PlottedRoute, []Warning) {
	switch f.State {
	case SideAbsent:
		return PlottedRoute{Known: KnownYes}, nil
	case SidePresent:
	default:
		return PlottedRoute{Known: NotWrittenYet}, sideFileWarnings(f.State, RouteSideFile)
	}
	if s.current == nil {
		return PlottedRoute{Known: s.reason(nil, false)}, nil
	}
	if s.ofAnotherCommander(f.At) {
		return PlottedRoute{Known: NotWrittenYet}, []Warning{{Kind: WarnSideFileOfAnotherCommander, File: RouteSideFile}}
	}
	if f.Value.Event == RouteClearEvent || len(f.Value.Stops) == 0 {
		return PlottedRoute{Known: KnownYes}, nil
	}
	stops := routeStops(f.Value.Stops)
	r := PlottedRoute{Known: KnownYes, HasRoute: true, PlottedAt: f.At, Destination: stops[len(stops)-1], Ahead: stops}
	var warnings []Warning
	p := s.Place()
	r.PlayerSystem = PlayerSystem{Known: p.Known, System: p.System}
	here := -1
	if p.Known == KnownYes {
		for i, st := range stops {
			if strings.EqualFold(st.System, p.System) {
				here = i
				break
			}
		}
		if here < 0 {
			warnings = append(warnings, Warning{Kind: WarnRoutePlottedElsewhere})
		}
	}
	if here >= 0 {
		r.OnRoute = true
		r.Ahead = stops[here+1:]
		r.JumpsLeft = len(r.Ahead)
		for _, st := range r.Ahead {
			r.DistanceLeftLY += st.JumpLY.Value
		}
	}
	for _, st := range r.Ahead {
		if st.Scoopable() {
			r.ScoopableLeft++
		}
	}
	return r, warnings
}

// routeStops returns the stops of a route file, with each star's class
// looked up and each jump's length worked out.
func routeStops(in []RouteStop) []PlottedStop {
	out := make([]PlottedStop, len(in))
	for i, st := range in {
		r := PlottedStop{System: st.System, StarClass: st.StarClass}
		r.Star, r.InTable = gamedata.StarClassOf(st.StarClass)
		if i > 0 {
			r.JumpLY = Some(distance(in[i-1].Pos, st.Pos))
		}
		out[i] = r
	}
	return out
}

// distance is the distance between two points, in light years.
func distance(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}
