package statetools

import (
	"context"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// plottedRouteName is the tool's name.
const plottedRouteName = "plotted_route"

// plottedRouteDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first; it says that the route is
// the game's own and not one the server plans, what the star class of a stop
// is, that a route can be from an earlier session, and ends with one example
// call.
const plottedRouteDescription = "Reports the route the player plotted in Elite Dangerous's galaxy map: how many jumps are left and how far they go, " +
	"how many stars ahead a ship can scoop fuel from, and, for each stop, its system, the class and kind of its star, whether a ship can scoop fuel from it, and the length of the jump to it. " +
	"It reads the route from the game's own NavRoute.json file on this PC, as the game wrote it, and changes nothing; it calls no outside service. " +
	"It is the route the game plotted, not a route the server plans; plan_route plans one. " +
	"The star class of a stop is that of its arrival star, the star the jump to it arrives at; the system's other stars are not listed. " +
	"A route can be from an earlier session, so the answer says when it was plotted, in plotted_at. " +
	"Jumps left are counted from the system the player is in, which player_system names. When that system is not on the route, the route was plotted from elsewhere: " +
	"on_route is false, no jumps left are given, and stops lists the whole route. " +
	"stops is one page of the stops ahead, limit at a time; stops_total, page and next_page page through them. " +
	envelopeSentences + "\n" +
	`Example: {"limit": 10}`

// plottedRouteInput is the tool's arguments.
type plottedRouteInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"Most stops on one page."`
	Page  int `json:"page,omitempty" jsonschema:"Which page of stops, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// plottedRouteOutput is the tool's answer. A part that is not known is left
// out and listed in not_known.
type plottedRouteOutput struct {
	HasRoute           *bool        `json:"has_route,omitempty" jsonschema:"Whether a route is plotted: false when none is, or the player cleared it. Absent when the route is not known."`
	PlottedAt          string       `json:"plotted_at,omitempty" jsonschema:"When the game wrote the route, in UTC, RFC 3339. It writes NavRoute.json when the player plots a route in the galaxy map, so a route can be from an earlier session."`
	Destination        *stopOutput  `json:"destination,omitempty" jsonschema:"The route's last stop."`
	PlayerSystem       string       `json:"player_system,omitempty" jsonschema:"The system the player is in, as the journal last gave it, which jumps_left, distance_left_ly and scoopable_stops_left are counted from when it is on the route. Given when a route is plotted; absent and listed in not_known when the system is not known."`
	OnRoute            *bool        `json:"on_route,omitempty" jsonschema:"Whether the system the player is in is a stop of the route. False when the route was plotted from elsewhere. Absent when that system is not known."`
	JumpsLeft          *int         `json:"jumps_left,omitempty" jsonschema:"How many jumps are left from the player's system to the destination. Present only when on_route."`
	DistanceLeftLY     *float64     `json:"distance_left_ly,omitempty" jsonschema:"The sum of the lengths of the jumps left, in light years. Present only when on_route."`
	ScoopableStopsLeft *int         `json:"scoopable_stops_left,omitempty" jsonschema:"How many of the stops ahead have a star a ship can scoop fuel from: of the stops after the player's system, or of the whole route when the player is not on it or their system is not known."`
	Stops              []stopOutput `json:"stops" jsonschema:"One page of the stops ahead, in the route's order: the stops after the player's system, or the whole route when the player is not on it or their system is not known. Empty when there is no route."`
	StopsTotal         int          `json:"stops_total" jsonschema:"How many stops ahead there are, on every page."`
	Page               int          `json:"page" jsonschema:"This page, from 0."`
	NextPage           *int         `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more stops."`
	envelope
}

// stopOutput is one stop of a route.
type stopOutput struct {
	System    string   `json:"system" jsonschema:"The stop's star system."`
	StarClass string   `json:"star_class" jsonschema:"The class of the star the jump arrives at, as the game writes it, such as K or DA."`
	StarKind  string   `json:"star_kind,omitempty" jsonschema:"The kind of that star, such as k, neutron_star or white_dwarf. Absent when the server's table does not know the class, or it is not a star."`
	Scoopable *bool    `json:"scoopable,omitempty" jsonschema:"Whether a ship can scoop fuel from that star. Absent when the server's table does not know the class."`
	JumpLY    *float64 `json:"jump_ly,omitempty" jsonschema:"The length of the jump to this stop from the one before it, in light years. Absent for the route's first stop."`
}

// The parts of plotted_route that can be not known, and how each is worded:
// the route, and the system the player is in, a part of its own name with the
// place's words.
var (
	routePart = part{
		name:       "route",
		how:        "The game writes NavRoute.json when the player plots a route in the galaxy map.",
		notWritten: "The game's NavRoute.json could not be used for now, or a login is still arriving; the warnings say which.",
	}
	playerSystemPart = part{name: "player_system", how: placePart.how, arriving: placePart.arriving}
)

// plottedRouteDef returns the tool's Def. The page's limits and default come
// from commander; the default page is the first. The tool reads files on
// this PC only, so it is not open-world.
func plottedRouteDef() toolkit.Def {
	minLimit, maxLimit, minPage := 1.0, float64(commander.MaxRouteStops), 0.0
	return toolkit.Def{
		Name:        plottedRouteName,
		Description: plottedRouteDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"limit": {Min: &minLimit, Max: &maxLimit, Default: commander.DefaultRouteStops},
			"page":  {Min: &minPage, Default: 0},
		},
	}
}

func addPlottedRoute(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, plottedRouteDef(), func(ctx context.Context, in plottedRouteInput) (plottedRouteOutput, error) {
		v, err := ask(ctx, e, t.Route, func(v commander.RouteView) commander.Meta { return v.Meta })
		if err != nil {
			return plottedRouteOutput{}, err
		}
		return routeOutput(v, in), nil
	})
}

// routeOutput maps a view to the answer, field by field, with the page the
// arguments ask for. Only the fields named here reach the model. Every
// figure is commander's; this only pages the stops and rounds.
func routeOutput(v commander.RouteView, in plottedRouteInput) plottedRouteOutput {
	limit := in.Limit
	if limit <= 0 {
		limit = commander.DefaultRouteStops
	}
	out := plottedRouteOutput{Stops: []stopOutput{}, Page: in.Page}
	var missing []notKnown

	r := v.Route
	switch {
	case r.Known != commander.KnownYes:
		missing = append(missing, routePart.missing(r.Known))
	case !r.HasRoute:
		out.HasRoute = ptr(false)
	default:
		out.HasRoute = ptr(true)
		out.PlottedAt = timestamp(r.PlottedAt)
		out.Destination = ptr(stopOut(r.Destination))
		if p := r.PlayerSystem; p.Known == commander.KnownYes {
			out.PlayerSystem, out.OnRoute = p.System, ptr(r.OnRoute)
		} else {
			// Nobody knows whether the player is on the route, so on_route is
			// left out too: false would say it was plotted from elsewhere.
			missing = append(missing, playerSystemPart.missing(p.Known))
		}
		if r.OnRoute {
			out.JumpsLeft = ptr(r.JumpsLeft)
			out.DistanceLeftLY = ptr(round2(r.DistanceLeftLY))
		}
		out.ScoopableStopsLeft = ptr(r.ScoopableLeft)
		out.StopsTotal = len(r.Ahead)
		shown, next := pageOf(r.Ahead, limit, in.Page)
		for _, st := range shown {
			out.Stops = append(out.Stops, stopOut(st))
		}
		out.NextPage = next
	}

	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// stopOut maps one stop to its row.
func stopOut(st commander.PlottedStop) stopOutput {
	out := stopOutput{System: st.System, StarClass: st.StarClass}
	if st.InTable {
		out.Scoopable = ptr(st.Scoopable())
		if st.Star.IsStar {
			out.StarKind = st.Star.Kind
		}
	}
	if st.JumpLY.Given {
		out.JumpLY = ptr(round2(st.JumpLY.Value))
	}
	return out
}
