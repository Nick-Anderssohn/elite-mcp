package searchtools

import (
	"context"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file holds plan_route: its description, its arguments and the handler.
// Where the ship comes from is in route_ship.go, the answer in
// route_output.go and the text of every refusal in route_errors.go.

// planRouteName is the tool's name.
const planRouteName = "plan_route"

// planRouteDescription is what the model reads to decide when and how to call
// the tool. What the tool does comes first, then that the player chooses about
// neutron stars; it ends with two example calls, each a route the tool can
// take.
const planRouteDescription = "Plots a real route between two Elite Dangerous star systems, jump by jump, through " + sourceName + "'s exact plotter, " +
	"with or without boosts from neutron stars. " +
	"A new route needs use_neutron_stars, and no value is assumed: when the user has not said which they want, ask them. " +
	neutronJetSentences +
	"The ship is the one the player flies, read from the game's journal files on this PC, or another of theirs with ship_id. " +
	"Every figure of it can be given in the call instead, and a call without ship_id that gives unladen_mass_t, fuel_capacity_t, " +
	"drive and either max_jump_range_ly or optimal_mass_t reads no ship, so it can be about any ship. " +
	"The answer lists every figure the route was plotted with and the jump ranges they give; " +
	"the call that asked for the route also says where each figure came from. " +
	"from_system may be left out: the route then starts from the system the player is in, read from the game's journal files on this PC, " +
	"and the answer says so in from_is_player_location, with player_location_seen_at and player_location_age_seconds " +
	"saying how old that position is. " +
	playerSystemSentSentence +
	sourceName + " usually takes half a minute to a minute, and can take several minutes, so a call often ends with status still_plotting " +
	"and a plot_id: call again with plot_id alone to collect the route. " +
	"The same plot_id with page gives a later page of it. " +
	"One route is plotted at a time: while " + sourceName + " works on one, a call for another is refused with the plot_id of the first. " +
	"So to compare two routes, or to plan a trip with stops leg by leg, finish one before asking for the next. " +
	"jumps counts the jumps of the route; min_jumps is the least any route of this ship could take with no boost and no injection, " +
	"in a straight line of its longest jumps. " +
	"The route is the one " + sourceName + " found, which need not be the shortest there is. " +
	"It starts with a full fuel tank, since " + sourceName + " takes no other starting fuel. " +
	"For a distance or a least number of jumps without plotting, use system_distance; for the route already plotted in the game, plotted_route. " +
	"What goes to " + sourceName + " is the two systems, the ship's figures and the settings, and nothing that names the player or the ship.\n" +
	`Example: {"to_system": "Colonia", "use_neutron_stars": true}` + "\n" +
	`Example: {"from_system": "Sol", "to_system": "Maia", "use_neutron_stars": false, "max_jump_range_ly": 40}`

// neutronJetSentences say what a neutron star's jet does to a jump and to the
// ship. They state a rule of the game, and are read again when it updates.
const neutronJetSentences = "True lets the route fly the ship into the jets of neutron stars: " +
	"a jet makes the next jump several times longer, and can damage the ship's modules. False plots a route that uses none. "

// planRouteInput is the tool's arguments. The schema requires none, since a
// call that collects a route gives only plot_id; the handler asks for what a
// new route needs. Every yes or no, and every number whose 0 means something,
// is a pointer, so that one not given is told from one given: beside plot_id
// any that is given is refused. Only limit and page have a schema default,
// because the SDK fills one in before the handler could tell it from a value
// the call gave.
type planRouteInput struct {
	UseNeutronStars          *bool                 `json:"use_neutron_stars,omitempty" jsonschema:"Whether the route may use neutron stars to boost jumps. Needed for a new route, and never assumed: true lets it fly the ship into the jets of neutron stars, false plots a route that uses none. Ask the user when they have not said."`
	ToSystem                 string                `json:"to_system,omitempty" jsonschema:"The system to go to, by its exact name. Needed for a new route."`
	FromSystem               string                `json:"from_system,omitempty" jsonschema:"The system to start from, by its exact name, for example Sol. Left out, the route starts from the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh."`
	ShipID                   *uint64               `json:"ship_id,omitempty" jsonschema:"The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to plot for that ship in place of the one the player flies."`
	MaxJumpRangeLY           *float64              `json:"max_jump_range_ly,omitempty" jsonschema:"The ship's MAX jump range as the game shows it, in light years: no cargo, and fuel for one jump, with any Guardian booster counted. It changes only how far the ship jumps, and leaves the rest of the ship as it is. Not together with optimal_mass_t, which sets the same thing."`
	OptimalMassT             *float64              `json:"optimal_mass_t,omitempty" jsonschema:"The optimal mass of the frame shift drive, in tonnes, with its engineering. Not together with max_jump_range_ly, which sets the same thing."`
	Drive                    string                `json:"drive,omitempty" jsonschema:"The frame shift drive by class, rating and model, such as 5A or 5A SCO, to plot with in place of the ship's own. Its fuel figures then come from the server's table; naming the drive the ship already has keeps what is known of the ship's own. A drive the ship does not have, named here or given by its fuel_power and fuel_multiplier, also needs max_jump_range_ly or optimal_mass_t."`
	UnladenMassT             *float64              `json:"unladen_mass_t,omitempty" jsonschema:"The ship's mass with no cargo and no fuel, in tonnes."`
	FuelCapacityT            *float64              `json:"fuel_capacity_t,omitempty" jsonschema:"The capacity of the ship's main fuel tank, in tonnes. The reserve tank does not count."`
	MaxFuelPerJumpT          *float64              `json:"max_fuel_per_jump_t,omitempty" jsonschema:"The most fuel the drive burns in one jump, in tonnes, with its engineering. Left out, the drive's own."`
	FuelPower                *float64              `json:"fuel_power,omitempty" jsonschema:"The power in the game's fuel formula, a figure of the drive such as 2.45. Left out, the drive's own."`
	FuelMultiplier           *float64              `json:"fuel_multiplier,omitempty" jsonschema:"The multiplier in the game's fuel formula, a figure of the drive such as 0.012. Left out, the drive's own."`
	GuardianBoosterLY        *float64              `json:"guardian_booster_ly,omitempty" jsonschema:"The light years a Guardian FSD Booster adds: 4, 6, 7.75, 9.25 or 10.5 for sizes 1 to 5, or 0 for none. Left out, that of the ship's own booster, and 0 when no ship is read."`
	NeutronBoostFactor       *float64              `json:"neutron_boost_factor,omitempty" jsonschema:"How many times its range the ship jumps after a boost. Left out, that of the drive named or of the ship's own: 6 for the Mk II drive, 4 for any other the server knows. For a drive given by its figures alone it is 4."`
	CargoT                   *int                  `json:"cargo_t,omitempty" jsonschema:"The cargo aboard, in tonnes. Left out, what the ship the player flies carries now; for any other ship, and when the game has not written the hold yet, an empty hold."`
	MinFuelLeftT             *int                  `json:"min_fuel_left_t,omitempty" jsonschema:"Fuel the route may not use for jumps, in whole tonnes, as a safety margin in the main tank. Left out, 0."`
	RefuelEveryScoopableStar *bool                 `json:"refuel_every_scoopable_star,omitempty" jsonschema:"True marks a refuel stop at every star on the way that a ship can scoop fuel from. Left out or false, only the refuel stops the route needs."`
	FSDInjections            search.FSDInjections  `json:"fsd_injections,omitempty" jsonschema:"none, the default. always: an FSD injection before every jump that no neutron star boosts. when_required asks Spansh to use one only where the route needs it; in both tests made of it, it changed nothing."`
	FSDInjectionGrade        search.InjectionGrade `json:"fsd_injection_grade,omitempty" jsonschema:"The grade of those injections: basic lengthens a jump by 25 percent, standard by 50, premium by 100. Left out, basic. Only with fsd_injections when_required or always."`
	AlreadySupercharged      *bool                 `json:"already_supercharged,omitempty" jsonschema:"True when the ship's drive is supercharged already, so that the first jump is a boosted one. Only with use_neutron_stars true."`
	IgnoreSecondaryStars     *bool                 `json:"ignore_secondary_stars,omitempty" jsonschema:"True keeps the route from using neutron stars and scoopable stars that are not the main star of their system."`
	RouteStyle               search.RouteStyle     `json:"route_style,omitempty" jsonschema:"How Spansh looks for the route. beam, the default, gave the fewest jumps in every comparison made. fuel looks for the least fuel, in many short jumps, and fuel_jumps is its variant with fewer jumps; both found no route in time on a trip of about 5,500 ly. guided, optimistic and pessimistic took more jumps than beam."`
	PlotID                   string                `json:"plot_id,omitempty" jsonschema:"The plot_id of an earlier answer, to collect that route, or another page of it. Give it alone, or with limit and page only."`
	Limit                    int                   `json:"limit,omitempty" jsonschema:"Most stops on one page."`
	Page                     int                   `json:"page,omitempty" jsonschema:"Which page of stops, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// The arguments more than one text of the tool names.
const (
	useNeutronStarsArg     = "use_neutron_stars"
	toSystemArg            = "to_system"
	shipIDArg              = "ship_id"
	driveArg               = "drive"
	minFuelLeftArg         = "min_fuel_left_t"
	injectionsArg          = "fsd_injections"
	injectionGradeArg      = "fsd_injection_grade"
	alreadySuperchargedArg = "already_supercharged"
	routeStyleArg          = "route_style"
	plotIDArg              = "plot_id"
)

// routeQueryFields maps each field of RouteQuery and RoutePlotQuery, by its Go
// name, to the property that sets it, for error wording. The figures of the
// ship are named by routeFigureArgs.
var routeQueryFields = with(pageArgFields, map[string]string{
	"From":                 fromArg.prop,
	"To":                   toSystemArg,
	"UseNeutronStars":      useNeutronStarsArg,
	"RefuelEveryScoopable": "refuel_every_scoopable_star",
	"MinFuelLeft":          minFuelLeftArg,
	"Injections":           injectionsArg,
	"InjectionGrade":       injectionGradeArg,
	"AlreadySupercharged":  alreadySuperchargedArg,
	"IgnoreSecondaryStars": "ignore_secondary_stars",
	"Style":                routeStyleArg,
	"PlotID":               plotIDArg,
})

// planRouteDef returns the tool's Def. Every list, limit and default comes
// from package search. The arguments but limit and page have no schema
// default (planRouteInput); their texts state it, and Normalize applies it.
func planRouteDef() toolkit.Def {
	between := func(least, most float64) toolkit.Prop { return toolkit.Prop{Min: &least, Max: &most} }
	atLeast := func(least float64) toolkit.Prop { return toolkit.Prop{Min: &least} }
	mostStops := float64(search.MaxRouteStops)
	return toolkit.Def{
		Name:        planRouteName,
		Description: planRouteDescription,
		OpenWorld:   true,
		Props: map[string]toolkit.Prop{
			shipIDArg:              atLeast(0),
			"max_jump_range_ly":    between(search.MinJumpRangeLY, search.MaxJumpRangeLY),
			"optimal_mass_t":       between(search.MinOptimalMassT, search.MaxOptimalMassT),
			"unladen_mass_t":       between(search.MinUnladenMassT, search.MaxUnladenMassT),
			"fuel_capacity_t":      between(search.MinMainTankT, search.MaxMainTankT),
			"max_fuel_per_jump_t":  between(search.MinFuelPerJumpT, search.MaxFuelPerJumpT),
			"fuel_power":           between(search.MinFuelPower, search.MaxFuelPower),
			"fuel_multiplier":      between(search.MinFuelMultiplier, search.MaxFuelMultiplier),
			"guardian_booster_ly":  between(search.MinBoosterBonusLY, search.MaxBoosterBonusLY),
			"neutron_boost_factor": between(search.MinNeutronFactor, search.MaxNeutronFactor),
			"cargo_t":              between(search.MinCargoT, search.MaxCargoT),
			minFuelLeftArg:         atLeast(0),
			injectionsArg:          {Enum: strs(search.AllFSDInjections())},
			injectionGradeArg:      {Enum: strs(search.AllInjectionGrades())},
			routeStyleArg:          {Enum: strs(search.AllRouteStyles())},
			"limit":                {Min: &floorLimit, Max: &mostStops, Default: search.DefaultRouteStops},
			"page":                 {Min: &floorPage, Default: search.RouteQuery{}.Page},
		},
	}
}

func addPlanRoute(s *mcp.Server, svc Searcher, now func() time.Time, st starts, ships routeShips) error {
	return toolkit.Add(s, planRouteDef(), func(ctx context.Context, in planRouteInput) (planRouteOutput, error) {
		if strings.TrimSpace(in.PlotID) != "" {
			return collectRoute(ctx, svc, in)
		}
		return newRoute(ctx, svc, now, st, ships, in)
	})
}

// collectRoute answers a call with plot_id. It reads no journal file.
func collectRoute(ctx context.Context, svc Searcher, in planRouteInput) (planRouteOutput, error) {
	if given := in.ofANewRoute(); len(given) > 0 {
		return planRouteOutput{}, toolkit.UserError(besidePlotIDText(given))
	}
	r, err := svc.CollectRoute(ctx, search.RoutePlotQuery{PlotID: in.PlotID, Limit: in.Limit, Page: in.Page})
	if err != nil {
		return planRouteOutput{}, routeToolError(err, start{}, nil)
	}
	return collectedRouteOutput(r), nil
}

// newRoute answers a call for a new route. Everything the arguments alone show
// to be wrong is refused before a journal file is read: the tool's own two
// questions first, then the drive's name, then the domain's rules, checked with
// a stand-in for a start the call did not name. What the ship lacks is refused
// by the domain before it sends anything.
func newRoute(ctx context.Context, svc Searcher, now func() time.Time, st starts, ships routeShips, in planRouteInput) (planRouteOutput, error) {
	if err := in.checkNewRoute(); err != nil {
		return planRouteOutput{}, err
	}
	drive, err := ships.named(in.Drive)
	if err != nil {
		return planRouteOutput{}, err
	}
	q := routeQuery(in, drive)
	unread := q
	unread.From = orStandIn(in.FromSystem)
	if _, err := unread.Normalize(); err != nil {
		return planRouteOutput{}, routeToolError(err, start{}, nil)
	}
	if q.Ship, err = ships.of(ctx, q, in.ShipID); err != nil {
		return planRouteOutput{}, err
	}
	from := start{}
	if q.From, from, err = st.resolve(ctx, in.FromSystem, fromArg); err != nil {
		return planRouteOutput{}, err
	}
	r, err := svc.PlanRoute(ctx, q)
	if err != nil {
		return planRouteOutput{}, routeToolError(err, from, in.ShipID)
	}
	return newRouteOutput(r, q.Ship, from, now()), nil
}

// checkNewRoute asks for what a new route needs and the schema cannot
// require: whether to use neutron stars, which has no default because the
// choice is the player's, and where to go.
func (in planRouteInput) checkNewRoute() error {
	noChoice, noEnd := in.UseNeutronStars == nil, strings.TrimSpace(in.ToSystem) == ""
	if !noChoice && !noEnd {
		return nil
	}
	return toolkit.UserError(newRouteNeedsText(noChoice, noEnd))
}

// ofANewRoute returns the arguments given that say what a new route is to be,
// which is every one but plot_id, limit and page, in the schema's order. A text
// with nothing in it is not given.
func (in planRouteInput) ofANewRoute() []string {
	var given []string
	for _, a := range []struct {
		name  string
		given bool
	}{
		{useNeutronStarsArg, in.UseNeutronStars != nil},
		{toSystemArg, strings.TrimSpace(in.ToSystem) != ""},
		{fromArg.prop, strings.TrimSpace(in.FromSystem) != ""},
		{shipIDArg, in.ShipID != nil},
		{routeFigureArgs[search.FigureJumpRange], in.MaxJumpRangeLY != nil},
		{routeFigureArgs[search.FigureOptimalMass], in.OptimalMassT != nil},
		{driveArg, strings.TrimSpace(in.Drive) != ""},
		{routeFigureArgs[search.FigureUnladenMass], in.UnladenMassT != nil},
		{routeFigureArgs[search.FigureMainTank], in.FuelCapacityT != nil},
		{routeFigureArgs[search.FigureMaxFuelPerJump], in.MaxFuelPerJumpT != nil},
		{routeFigureArgs[search.FigureFuelPower], in.FuelPower != nil},
		{routeFigureArgs[search.FigureFuelMultiplier], in.FuelMultiplier != nil},
		{routeFigureArgs[search.FigureBoosterBonus], in.GuardianBoosterLY != nil},
		{routeFigureArgs[search.FigureNeutronFactor], in.NeutronBoostFactor != nil},
		{routeFigureArgs[search.FigureCargo], in.CargoT != nil},
		{minFuelLeftArg, in.MinFuelLeftT != nil},
		{routeQueryFields["RefuelEveryScoopable"], in.RefuelEveryScoopableStar != nil},
		{injectionsArg, in.FSDInjections != ""},
		{injectionGradeArg, in.FSDInjectionGrade != ""},
		{alreadySuperchargedArg, in.AlreadySupercharged != nil},
		{routeQueryFields["IgnoreSecondaryStars"], in.IgnoreSecondaryStars != nil},
		{routeStyleArg, in.RouteStyle != ""},
	} {
		if a.given {
			given = append(given, a.name)
		}
	}
	return given
}

// routeQuery maps the arguments of a new route to the domain query, field by
// field, with the drive they name. The player's ship is added once it is read.
func routeQuery(in planRouteInput, drive *search.Drive) search.RouteQuery {
	yes := func(b *bool) bool { return b != nil && *b }
	q := search.RouteQuery{
		From:                 in.FromSystem,
		To:                   in.ToSystem,
		UseNeutronStars:      in.UseNeutronStars,
		RefuelEveryScoopable: yes(in.RefuelEveryScoopableStar),
		Injections:           in.FSDInjections,
		InjectionGrade:       in.FSDInjectionGrade,
		AlreadySupercharged:  yes(in.AlreadySupercharged),
		IgnoreSecondaryStars: yes(in.IgnoreSecondaryStars),
		Style:                in.RouteStyle,
		Figures: search.TypedFigures{
			UnladenMass:    in.UnladenMassT,
			MainTank:       in.FuelCapacityT,
			FuelPower:      in.FuelPower,
			FuelMultiplier: in.FuelMultiplier,
			MaxFuelPerJump: in.MaxFuelPerJumpT,
			NeutronFactor:  in.NeutronBoostFactor,
			BoosterBonus:   in.GuardianBoosterLY,
			Cargo:          in.CargoT,
			OptimalMass:    in.OptimalMassT,
			JumpRange:      in.MaxJumpRangeLY,
		},
		Drive: drive,
		Limit: in.Limit,
		Page:  in.Page,
	}
	if in.MinFuelLeftT != nil {
		q.MinFuelLeft = *in.MinFuelLeftT
	}
	return q
}
