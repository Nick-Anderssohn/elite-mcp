package searchtools

import (
	"context"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// systemDistanceName is the tool's name.
const systemDistanceName = "system_distance"

// systemDistanceDescription is what the model reads to decide when and how
// to call the tool. What the tool does comes first; it ends with two example
// calls, the second from the system the player is in. It says what
// min_jumps counts and both ways a real route can differ from it, so the
// model never reads it as a bound it is not.
const systemDistanceDescription = "Measures the straight-line distance in light years between two Elite Dangerous star systems, " +
	"the first of which may be left out for the system the player is in, " +
	"and, when jump_range_ly is given, min_jumps: the least number of jumps that distance takes. " +
	"min_jumps counts jumps in a straight line, none longer than jump_range_ly. " +
	"A real route goes from star to star, so it can need more jumps; plan_route plots one, and so does the game's galaxy map. " +
	"A boost from a neutron star or a white dwarf makes a jump longer than the range, so a boosted route can need fewer. " +
	"This is not a route planner: it does not choose stars to jump between, and it knows nothing of fuel. " +
	fromSystemSentence +
	"It measures between systems: for a station, name the system it is in. " +
	"The systems' coordinates come from " + sourceName + ".\n" +
	`Example: {"from_system": "Sol", "to_system": "Colonia", "jump_range_ly": 60}` + "\n" +
	`Example: {"to_system": "Colonia"}`

// distanceDataSource is the data_source property of a distance. Unlike a
// search's, it does not warn that the data can be old: a system's
// coordinates do not change.
const distanceDataSource = sourceName + " (spansh.co.uk), which gives each system's coordinates."

// systemDistanceInput is the tool's arguments.
type systemDistanceInput struct {
	FromSystem  string  `json:"from_system,omitempty" jsonschema:"A star system, by its exact name, for example Sol. Left out, the distance is measured from the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh."`
	ToSystem    string  `json:"to_system" jsonschema:"The other star system, by its exact name."`
	JumpRangeLY float64 `json:"jump_range_ly,omitempty" jsonschema:"The range of one jump of the ship, in light years. When given, the answer includes min_jumps."`
}

// systemDistanceOutput is the tool's answer.
type systemDistanceOutput struct {
	FromSystem string `json:"from_system" jsonschema:"The canonical name of the system the distance is measured from."`
	fromPlayerLocation
	ToSystem   string  `json:"to_system" jsonschema:"The canonical name of the system the distance is measured to."`
	DistanceLY float64 `json:"distance_ly" jsonschema:"The straight-line distance between the two systems, in light years."`
	// MinJumps is a pointer so that a count of 0, for the same system named
	// twice, is present when a range was given.
	MinJumps   *int   `json:"min_jumps,omitempty" jsonschema:"The least number of jumps, none longer than jump_range_ly, in a straight line and with no boost. Present only when jump_range_ly was given."`
	DataSource string `json:"data_source" jsonschema:"Where the coordinates come from."`
}

// distanceQueryFields maps each DistanceQuery field, by its Go name, to the
// property that sets it, for error wording.
var distanceQueryFields = map[string]string{
	"From":        "from_system",
	"To":          "to_system",
	"JumpRangeLY": "jump_range_ly",
}

// systemDistanceDef returns the tool's Def. The least jump range comes from
// package search.
func systemDistanceDef() toolkit.Def {
	minRange := float64(search.MinJumpRangeLY)
	return toolkit.Def{
		Name:        systemDistanceName,
		Description: systemDistanceDescription,
		OpenWorld:   true,
		Props: map[string]toolkit.Prop{
			"jump_range_ly": {Min: &minRange},
		},
	}
}

func addSystemDistance(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, systemDistanceDef(), func(ctx context.Context, in systemDistanceInput) (systemDistanceOutput, error) {
		unread := in
		unread.FromSystem = orStandIn(in.FromSystem)
		fromName, from, err := checkedStart(ctx, st, distanceQuery(unread), distanceQueryFields, in.FromSystem, fromArg)
		if err != nil {
			return systemDistanceOutput{}, err
		}
		in.FromSystem = fromName
		d, err := svc.Distance(ctx, distanceQuery(in))
		if err != nil {
			return systemDistanceOutput{}, from.toolError(err, distanceQueryFields)
		}
		out := distanceOutput(d)
		out.fromPlayerLocation = from.from(now())
		return out, nil
	})
}

// distanceQuery maps the arguments to the domain query, field by field.
func distanceQuery(in systemDistanceInput) search.DistanceQuery {
	return search.DistanceQuery{
		From:        in.FromSystem,
		To:          in.ToSystem,
		JumpRangeLY: in.JumpRangeLY,
	}
}

// distanceOutput maps a distance to the answer. The distance and the jump
// count are the domain's; this only decides how to show them.
func distanceOutput(d search.SystemDistance) systemDistanceOutput {
	out := systemDistanceOutput{
		FromSystem: d.From.Name,
		ToSystem:   d.To.Name,
		DistanceLY: distanceOut(d),
		DataSource: distanceDataSource,
	}
	if d.JumpRangeLY > 0 {
		jumps := d.MinJumps
		out.MinJumps = &jumps
	}
	return out
}

// distanceOut is how a distance is shown: to two decimals, unless the jump
// count of the rounded figure would differ from the count the domain worked
// out from the distance as it is. Then it is shown as it is, so that
// distance_ly and min_jumps never disagree.
func distanceOut(d search.SystemDistance) float64 {
	shown := round2(d.LY)
	if d.JumpRangeLY > 0 && search.MinJumps(shown, d.JumpRangeLY) != d.MinJumps {
		return d.LY
	}
	return shown
}
