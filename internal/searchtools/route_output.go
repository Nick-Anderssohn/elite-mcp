package searchtools

import (
	"math"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the answer of plan_route: its shape, how a route becomes it,
// and its warnings. Every figure is the domain's; this only chooses what is
// shown, and rounds.

// routeDataSource is the data_source property of a route.
const routeDataSource = sourceName + " (spansh.co.uk), whose exact plotter plots the route."

// stillPlottingHint is the hint of an answer whose route is not found yet.
const stillPlottingHint = sourceName + " is still working on this route. Call again with plot_id alone to collect it: " +
	"that call waits for the route too. Another route can be asked for once this one is done."

// planRouteOutput is the tool's answer. An answer to a call for a new route
// always says what was asked; one to a call with plot_id says it once the route
// is complete, from what the source kept of the request. What only a complete
// route has is a pointer or a slice, so that an answer without a route holds
// none of it and never reads as an empty route.
type planRouteOutput struct {
	Status     search.RouteStatus `json:"status" jsonschema:"complete: the route is found, and is in this answer. still_plotting: Spansh has not finished it, and this answer holds no route; an answer to a call with plot_id then holds only status, plot_id, hint and data_source."`
	PlotID     string             `json:"plot_id" jsonschema:"The id of this route at Spansh. A call with it alone collects the route, and with page another page of its stops."`
	Hint       string             `json:"hint,omitempty" jsonschema:"What to do next. Present only with status still_plotting."`
	FromSystem string             `json:"from_system,omitempty" jsonschema:"The canonical name of the system the route starts from."`
	routePlayerLocation
	ToSystem            string            `json:"to_system,omitempty" jsonschema:"The canonical name of the system the route goes to."`
	DistanceLY          *float64          `json:"distance_ly,omitempty" jsonschema:"The straight-line distance between the two systems, in light years."`
	UseNeutronStars     *bool             `json:"use_neutron_stars,omitempty" jsonschema:"Whether the route was allowed to use neutron stars to boost jumps."`
	Settings            *routeSettingsOut `json:"settings,omitempty" jsonschema:"The other settings the route was plotted with."`
	Figures             []routeFigureOut  `json:"figures,omitempty" jsonschema:"Every figure of the ship the route was plotted with."`
	Drive               string            `json:"drive,omitempty" jsonschema:"The name of the frame shift drive whose figures were used. Absent for a drive given by its figures alone, and in an answer to a call with plot_id, since Spansh keeps only the figures."`
	MaxJumpRangeLY      *float64          `json:"max_jump_range_ly,omitempty" jsonschema:"The ship's MAX jump range as the game shows it, worked out from the figures, in light years: no cargo, and fuel for one jump."`
	FullTankJumpRangeLY *float64          `json:"full_tank_jump_range_ly,omitempty" jsonschema:"The ship's jump range with the cargo and a full main tank, with no boost, worked out from the figures, in light years. A ship jumps further as its tank empties, so a jump of the route can be longer."`
	MinJumps            *int              `json:"min_jumps,omitempty" jsonschema:"The least number of jumps any route of this ship could take with no boost and no injection, in a straight line of the longest jumps it can make with the cargo. A route with boosts or injections can take fewer."`
	Ship                *routeShipOut     `json:"ship,omitempty" jsonschema:"The player's ship whose figures were read from the game's journal files. Absent when no ship was read, and in an answer to a call with plot_id: Spansh is never told which ship it is, so such an answer cannot say whether the ship has a fuel scoop or how old its loadout and its cargo are."`
	Jumps               *int              `json:"jumps,omitempty" jsonschema:"How many jumps the route has. Present only with status complete."`
	BoostedJumps        *int              `json:"boosted_jumps,omitempty" jsonschema:"How many of jumps are boosted: those that leave a system with supercharge_here, and the first one when the ship was already supercharged."`
	InjectedJumps       *int              `json:"injected_jumps,omitempty" jsonschema:"How many of jumps need an FSD injection."`
	RefuelStops         *int              `json:"refuel_stops,omitempty" jsonschema:"How many systems of the route have refuel_here."`
	FuelUsedT           *float64          `json:"fuel_used_t,omitempty" jsonschema:"The fuel all jumps of the route burn together, in tonnes."`
	PlottedAt           string            `json:"plotted_at,omitempty" jsonschema:"When Spansh finished plotting the route, in UTC (RFC 3339). The same request gives the same plot back, so a route can be older than the call."`
	// Stops is omitted when nil and shown when empty, so that a page past the
	// end of a complete route is an empty list.
	Stops      []routeStopOut `json:"stops,omitzero" jsonschema:"One page of the systems of the route, in order, the start and the destination included. Present only with status complete; empty for a page past the last one."`
	StopsTotal *int           `json:"stops_total,omitempty" jsonschema:"How many stops the route has on all pages: one more than jumps, since the start is one."`
	Page       *int           `json:"page,omitempty" jsonschema:"This page of stops, from 0."`
	NextPage   *int           `json:"next_page,omitempty" jsonschema:"The page to ask for next, with plot_id and the same limit. Absent when there are no more stops."`
	Warnings   []string       `json:"warnings,omitempty" jsonschema:"What the player should know before flying the route. Absent when there is nothing."`
	DataSource string         `json:"data_source" jsonschema:"Where the route comes from."`
}

// routePlayerLocation is plan_route's counterpart of playerLocation.
type routePlayerLocation struct {
	FromIsPlayerLocation bool `json:"from_is_player_location,omitempty" jsonschema:"True when the call for the route did not name from_system: it is the system the game's journal last placed the player in. Absent when it was named, and in an answer to a call with plot_id."`
	locationAge
}

// routeSettingsOut are the settings of a route, all but use_neutron_stars.
type routeSettingsOut struct {
	RefuelEveryScoopableStar bool                  `json:"refuel_every_scoopable_star" jsonschema:"Whether every star on the way that a ship can scoop fuel from is a refuel stop."`
	MinFuelLeftT             int                   `json:"min_fuel_left_t" jsonschema:"The fuel of the main tank the route may not use for jumps, in tonnes."`
	FSDInjections            search.FSDInjections  `json:"fsd_injections" jsonschema:"When the route may use FSD injections: none, when_required or always."`
	FSDInjectionGrade        search.InjectionGrade `json:"fsd_injection_grade,omitempty" jsonschema:"The grade of those injections. Absent with fsd_injections none."`
	AlreadySupercharged      bool                  `json:"already_supercharged" jsonschema:"Whether the ship's drive counts as supercharged at the start, so that the first jump is a boosted one."`
	IgnoreSecondaryStars     bool                  `json:"ignore_secondary_stars" jsonschema:"Whether neutron stars and scoopable stars that are not the main star of their system were left out."`
	RouteStyle               search.RouteStyle     `json:"route_style" jsonschema:"How Spansh looked for the route."`
}

// routeFigureOut is one figure of the ship a route is for.
type routeFigureOut struct {
	Figure string  `json:"figure" jsonschema:"The figure, by the name of the argument that gives it."`
	Value  float64 `json:"value" jsonschema:"Its value, in the unit its name ends in: tonnes for _t, light years for _ly."`
	From   string  `json:"from,omitempty" jsonschema:"Where it came from: given, in the call; ship, the player's ship as the game's journal files give it; drive_table, the server's table of frame shift drives; worked_out_from_range, from the call's max_jump_range_ly; default, because nothing gave it. Absent in an answer to a call with plot_id, since Spansh keeps only the figures."`
}

// routeShipOut is the ship of the player's a route is for. It has no name and
// no ident: the search side holds neither.
type routeShipOut struct {
	ID               *uint64 `json:"id,omitempty" jsonschema:"The game's id of the ship among the player's ships. Absent when not known."`
	Type             string  `json:"type,omitempty" jsonschema:"The ship's type. Absent when not known."`
	LoadoutAsOf      string  `json:"loadout_as_of,omitempty" jsonschema:"When the game last wrote the ship's loadout, in UTC (RFC 3339), which its masses and its tank are from. Absent when no journal file the server read holds it."`
	ModulesChangedAt string  `json:"modules_changed_at,omitempty" jsonschema:"When a module of the ship last changed after loadout_as_of, in UTC (RFC 3339). Absent when none did."`
	CargoAsOf        string  `json:"cargo_as_of,omitempty" jsonschema:"When the game wrote what the ship carries, in UTC (RFC 3339). Present only when cargo_t is the ship's own."`
	FuelScoopFitted  *bool   `json:"fuel_scoop_fitted,omitempty" jsonschema:"Whether the ship has a fuel scoop. Absent when the server cannot tell."`
}

// routeStopOut is one system of a route.
type routeStopOut struct {
	Jump            int      `json:"jump" jsonschema:"How many jumps lead here: 0 for the start."`
	System          string   `json:"system" jsonschema:"The star system."`
	JumpLY          *float64 `json:"jump_ly,omitempty" jsonschema:"The length of the jump that arrives here, in light years. Absent for the start."`
	ToDestinationLY float64  `json:"to_destination_ly" jsonschema:"The straight-line distance from here to the destination, in light years."`
	FuelUsedT       *float64 `json:"fuel_used_t,omitempty" jsonschema:"The fuel the jump that arrives here burns, in tonnes. Absent for the start."`
	FuelLeftT       float64  `json:"fuel_left_t" jsonschema:"The fuel in the main tank here, in tonnes, after refuelling where refuel_here is true."`
	Scoopable       *bool    `json:"scoopable,omitempty" jsonschema:"Whether a ship can scoop fuel here. Absent for the start and the destination, for which Spansh's answer is not reliable."`
	RefuelHere      bool     `json:"refuel_here,omitempty" jsonschema:"True when the ship refuels here, before the next jump. Absent when it does not."`
	SuperchargeHere bool     `json:"supercharge_here,omitempty" jsonschema:"True when the ship flies into the jet of a neutron star here, before the next jump, which is then a boosted one. Absent when it does not, also at the start of a ship already supercharged."`
	InjectHere      bool     `json:"inject_here,omitempty" jsonschema:"True when the player synthesises an FSD injection here, before the next jump. Absent when they do not."`
}

// newRouteOutput is the answer to a call for a new route: what was asked, with
// where each figure came from and the ship that was read, nil for none, and the
// route once it is complete.
func newRouteOutput(r search.Route, ship *search.PlayerShip, from start, now time.Time) planRouteOutput {
	out := planRouteOutput{Status: r.Status, PlotID: r.PlotID, DataSource: routeDataSource}
	out.asked(r)
	out.Drive = r.Ship.Drive
	if from.fromPlayer {
		out.routePlayerLocation = routePlayerLocation{FromIsPlayerLocation: true, locationAge: from.age(now)}
	}
	if ship != nil {
		out.Ship = shipOut(*ship, r.Ship.Cargo)
	}
	out.found(r)
	out.Warnings = append(out.Warnings, shipWarnings(ship, r.Ship)...)
	return out
}

// collectedRouteOutput is the answer to a call with plot_id. What the route is
// of is known once it is complete.
func collectedRouteOutput(r search.Route) planRouteOutput {
	out := planRouteOutput{Status: r.Status, PlotID: r.PlotID, DataSource: routeDataSource}
	if r.Status == search.RouteComplete {
		out.asked(r)
	}
	out.found(r)
	return out
}

// asked fills in what the route is of.
func (out *planRouteOutput) asked(r search.Route) {
	out.FromSystem, out.ToSystem = r.From.Name, r.To.Name
	out.DistanceLY = new(round2(r.LY))
	out.UseNeutronStars = new(r.Settings.UseNeutronStars)
	out.Settings = &routeSettingsOut{
		RefuelEveryScoopableStar: r.Settings.RefuelEveryScoopable,
		MinFuelLeftT:             r.Settings.MinFuelLeft,
		FSDInjections:            r.Settings.Injections,
		FSDInjectionGrade:        r.Settings.InjectionGrade,
		AlreadySupercharged:      r.Settings.AlreadySupercharged,
		IgnoreSecondaryStars:     r.Settings.IgnoreSecondaryStars,
		RouteStyle:               r.Settings.Style,
	}
	out.Figures = figuresOut(r.Ship)
	out.MaxJumpRangeLY = new(round2(r.Ship.MaxRange))
	out.FullTankJumpRangeLY = new(round2(r.Ship.FullTankRange))
	out.MinJumps = new(r.MinJumps)
}

// found fills in the route itself, or, while there is none, the hint that says
// how to collect it.
func (out *planRouteOutput) found(r search.Route) {
	if r.Status != search.RouteComplete {
		out.Hint = stillPlottingHint
		return
	}
	out.Jumps = new(r.Jumps)
	out.BoostedJumps = new(r.BoostedJumps)
	out.InjectedJumps = new(r.InjectedJumps)
	out.RefuelStops = new(r.RefuelStops)
	out.FuelUsedT = new(round2(r.FuelUsed))
	out.PlottedAt = timestamp(r.PlottedAt)
	out.Stops = make([]routeStopOut, len(r.Stops))
	for i, s := range r.Stops {
		out.Stops[i] = routeStop(s, r.Jumps)
	}
	out.StopsTotal = new(r.StopsTotal)
	out.Page = new(r.Page)
	facts := pageFacts{total: r.StopsTotal, page: r.Page, limit: r.Limit, rows: len(r.Stops)}
	if facts.hasMore() {
		out.NextPage = new(r.Page + 1)
	}
	out.Warnings = append(out.Warnings, fullTankWarning)
}

// routeStop maps one stop of a route of so many jumps.
func routeStop(s search.RouteStop, jumps int) routeStopOut {
	out := routeStopOut{
		Jump:            s.Jump,
		System:          s.System.Name,
		ToDestinationLY: round2(s.ToDestinationLY),
		FuelLeftT:       round2(s.FuelLeft),
		RefuelHere:      s.Refuel,
		SuperchargeHere: s.Supercharge,
		InjectHere:      s.Inject,
	}
	if s.Jump > 0 {
		out.JumpLY, out.FuelUsedT = new(round2(s.JumpLY)), new(round2(s.FuelUsed))
		if s.Jump < jumps {
			out.Scoopable = s.Scoopable
		}
	}
	return out
}

// routeFigureArgs are the names of a ship's figures as the model reads them,
// in an argument, a refusal and an answer alike.
var routeFigureArgs = map[search.ShipFigure]string{
	search.FigureUnladenMass:            "unladen_mass_t",
	search.FigureMainTank:               "fuel_capacity_t",
	search.FigureFuelPower:              "fuel_power",
	search.FigureFuelMultiplier:         "fuel_multiplier",
	search.FigureMaxFuelPerJump:         "max_fuel_per_jump_t",
	search.FigureNeutronFactor:          "neutron_boost_factor",
	search.FigureBoosterBonus:           "guardian_booster_ly",
	search.FigureCargo:                  "cargo_t",
	search.FigureOptimalMass:            "optimal_mass_t",
	search.FigureJumpRange:              "max_jump_range_ly",
	search.FigureJumpRangeOrOptimalMass: "max_jump_range_ly or optimal_mass_t",
}

// originWords say where a figure came from. A collected route's figures have
// no origin, and so no word.
var originWords = map[search.FigureOrigin]string{
	search.OriginTyped:      "given",
	search.OriginShip:       "ship",
	search.OriginDriveTable: "drive_table",
	search.OriginTypedRange: "worked_out_from_range",
	search.OriginDefault:    "default",
}

// figuresOut lists every figure of the ship, each with its origin.
func figuresOut(s search.RouteShip) []routeFigureOut {
	row := func(name search.ShipFigure, f search.SourcedFigure) routeFigureOut {
		return routeFigureOut{Figure: routeFigureArgs[name], Value: withoutNoise(f.Value), From: originWords[f.Origin]}
	}
	return []routeFigureOut{
		row(search.FigureUnladenMass, s.UnladenMass),
		row(search.FigureMainTank, s.MainTank),
		row(search.FigureOptimalMass, s.OptimalMass),
		row(search.FigureMaxFuelPerJump, s.MaxFuelPerJump),
		row(search.FigureFuelPower, s.FuelPower),
		row(search.FigureFuelMultiplier, s.FuelMultiplier),
		row(search.FigureBoosterBonus, s.BoosterBonus),
		row(search.FigureNeutronFactor, s.NeutronFactor),
		row(search.FigureCargo, search.SourcedFigure{Value: float64(s.Cargo.Tonnes), Origin: s.Cargo.Origin}),
	}
}

// withoutNoise rounds a figure to six decimals: finer than any figure of a
// ship, and coarse enough to drop what arithmetic adds, such as the mass
// 399.99999999999994 for 400.
func withoutNoise(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// shipOut says which ship was read and how old what was read is.
func shipOut(s search.PlayerShip, cargo search.SourcedCargo) *routeShipOut {
	out := &routeShipOut{ID: s.ID, Type: s.TypeName, FuelScoopFitted: s.FuelScoop}
	if !s.LoadoutAsOf.IsZero() {
		out.LoadoutAsOf = timestamp(s.LoadoutAsOf)
	}
	if !s.ModulesChangedAt.IsZero() {
		out.ModulesChangedAt = timestamp(s.ModulesChangedAt)
	}
	if cargo.Origin == search.OriginShip {
		out.CargoAsOf = timestamp(s.Hold.AsOf)
	}
	return out
}

// The warnings of a route. fuelScoopWarning and oneSourceFuelWarning state
// rules and figures of the game, and are read again when it updates.
const (
	fullTankWarning = "The route starts with a full main tank, and " + sourceName + " takes no other starting fuel: fill it before leaving."

	fuelScoopWarning = "The ship has no fuel scoop. The route's refuel stops are stars to scoop fuel from; " +
		"and Frontier's update notes of 2 December 2025 speak of supercharging \"when using a fuel scoop\", without saying that one is required."

	modulesChangedWarning = "A module changed after the game last wrote the loadout, so the ship's mass and tank can be older than the ship; " +
		"the game writes the next loadout when the player leaves outfitting, boards the ship or logs in aboard it."

	unknownHoldWarning = "The cargo is counted as none, because the game has not written what the ship carries; " +
		"give cargo_t if it carries anything, since a loaded ship jumps less far."

	oneSourceFuelWarning = "The most fuel this drive burns in a jump rests on one source and nothing confirms it, " +
		"so a jump at the limit may not be possible."
)

// shipWarnings are the warnings of the ship a new route is for: read, the
// player's ship, nil for none, and used, the complete one.
func shipWarnings(read *search.PlayerShip, used search.RouteShip) []string {
	var out []string
	if read != nil {
		if read.FuelScoop != nil && !*read.FuelScoop {
			out = append(out, fuelScoopWarning)
		}
		if !read.ModulesChangedAt.IsZero() {
			out = append(out, modulesChangedWarning)
		}
		// The domain gives a reason only for a hold that is not known and a
		// cargo the call does not give. A ship in storage counts as empty by
		// rule, so it gets no warning.
		if read.Standing == search.ShipFlown && used.Cargo.Reason != "" {
			out = append(out, unknownHoldWarning)
		}
	}
	if used.MaxFuelOneSource {
		out = append(out, oneSourceFuelWarning)
	}
	return out
}
