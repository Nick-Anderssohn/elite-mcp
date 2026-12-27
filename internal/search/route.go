package search

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A route between two systems, plotted by a source: what a caller asks for,
// what the source is asked, and what the caller gets. How a finished plot is
// checked is in route_check.go, and which plots count as running in
// route_plots.go. The ship a route is for is made by CompleteRouteShip.

// RouteStyle is how a source looks for a route. It is a closed set.
type RouteStyle string

// The styles, in the order AllRouteStyles returns them.
const (
	StyleBeam        RouteStyle = "beam"
	StyleFuel        RouteStyle = "fuel"
	StyleFuelJumps   RouteStyle = "fuel_jumps"
	StyleGuided      RouteStyle = "guided"
	StyleOptimistic  RouteStyle = "optimistic"
	StylePessimistic RouteStyle = "pessimistic"
)

// AllRouteStyles returns every RouteStyle in a fixed order. Each call returns
// a new slice.
func AllRouteStyles() []RouteStyle {
	return []RouteStyle{StyleBeam, StyleFuel, StyleFuelJumps, StyleGuided, StyleOptimistic, StylePessimistic}
}

// FSDInjections says when a route uses FSD injections, the synthesised boosts
// of one jump. It is a closed set.
type FSDInjections string

// The uses, in the order AllFSDInjections returns them.
const (
	InjectionsNone         FSDInjections = "none"
	InjectionsWhenRequired FSDInjections = "when_required"
	InjectionsAlways       FSDInjections = "always"
)

// AllFSDInjections returns every FSDInjections in a fixed order. Each call
// returns a new slice.
func AllFSDInjections() []FSDInjections {
	return []FSDInjections{InjectionsNone, InjectionsWhenRequired, InjectionsAlways}
}

// InjectionGrade is the grade of a route's FSD injections. It is a closed set.
type InjectionGrade string

// The grades, in the order AllInjectionGrades returns them.
const (
	GradeBasic    InjectionGrade = "basic"
	GradeStandard InjectionGrade = "standard"
	GradePremium  InjectionGrade = "premium"
)

// AllInjectionGrades returns every InjectionGrade in a fixed order. Each call
// returns a new slice.
func AllInjectionGrades() []InjectionGrade {
	return []InjectionGrade{GradeBasic, GradeStandard, GradePremium}
}

// RouteQuery asks for a new route. Normalize checks it and fills in the
// defaults; Service.PlanRoute answers it.
type RouteQuery struct {
	// From and To are the two systems' names, resolved as a DistanceQuery's
	// are.
	From, To string
	// UseNeutronStars says whether the route may use neutron stars. It has no
	// default: nil, not given, is refused, since flying into a jet is the
	// player's choice.
	UseNeutronStars *bool
	// RefuelEveryScoopable asks for a refuel stop at every star on the way
	// that a ship can scoop fuel from.
	RefuelEveryScoopable bool
	// MinFuelLeft is the fuel, in tonnes of the main tank, the route may not
	// use for jumps.
	MinFuelLeft int
	// Injections defaults to InjectionsNone, and InjectionGrade, which only a
	// route with injections has, to GradeBasic.
	Injections     FSDInjections
	InjectionGrade InjectionGrade
	// AlreadySupercharged says that the drive is supercharged at the start, so
	// that the first jump is a boosted one. Only with UseNeutronStars true.
	AlreadySupercharged bool
	// IgnoreSecondaryStars keeps the route from neutron stars and scoopable
	// stars that are not the main star of their system.
	IgnoreSecondaryStars bool
	// Style defaults to DefaultRouteStyle.
	Style RouteStyle

	// Figures, Drive and Ship make the ship, by CompleteRouteShip.
	Figures TypedFigures
	Drive   *Drive      // the drive named, nil for none
	Ship    *PlayerShip // the player's ship, nil when none was read

	// Limit is the most stops a page holds, 0 meaning DefaultRouteStops; Page
	// is 0-based.
	Limit, Page int
}

// Normalize applies defaults and rejects what the query alone shows to be
// wrong, so that such a call is refused before anything is read or sent. It
// returns a copy and never changes q.
//
// Rejected, in this order: no UseNeutronStars, a blank From, a blank To
// (ProblemMissing); a negative MinFuelLeft; Injections, InjectionGrade or
// Style outside its set; an InjectionGrade without injections
// (ProblemNeedsOther, with Injections); AlreadySupercharged without neutron
// stars (ProblemNeedsOther, with UseNeutronStars); a bad Limit or Page; and,
// as a *RouteShipError, what the typed figures alone show to be wrong. Any
// other is an *InvalidQueryError.
func (q RouteQuery) Normalize() (RouteQuery, error) {
	n := q
	n.From, n.To = strings.TrimSpace(q.From), strings.TrimSpace(q.To)
	if n.Injections == "" {
		n.Injections = InjectionsNone
	}
	if n.Style == "" {
		n.Style = DefaultRouteStyle
	}
	switch {
	case q.UseNeutronStars == nil:
		return RouteQuery{}, invalid("UseNeutronStars", ProblemMissing, "")
	case n.From == "":
		return RouteQuery{}, invalid("From", ProblemMissing, q.From)
	case n.To == "":
		return RouteQuery{}, invalid("To", ProblemMissing, q.To)
	case q.MinFuelLeft < 0:
		return RouteQuery{}, invalid("MinFuelLeft", ProblemNegative, strconv.Itoa(q.MinFuelLeft))
	case !slices.Contains(AllFSDInjections(), n.Injections):
		return RouteQuery{}, invalid("Injections", ProblemNotInSet, string(q.Injections))
	case q.InjectionGrade != "" && !slices.Contains(AllInjectionGrades(), q.InjectionGrade):
		return RouteQuery{}, invalid("InjectionGrade", ProblemNotInSet, string(q.InjectionGrade))
	case !slices.Contains(AllRouteStyles(), n.Style):
		return RouteQuery{}, invalid("Style", ProblemNotInSet, string(q.Style))
	case n.Injections == InjectionsNone && q.InjectionGrade != "":
		return RouteQuery{}, invalidWith("InjectionGrade", ProblemNeedsOther, string(q.InjectionGrade), "Injections")
	case q.AlreadySupercharged && !*q.UseNeutronStars:
		return RouteQuery{}, invalidWith("AlreadySupercharged", ProblemNeedsOther, "true", "UseNeutronStars")
	}
	if n.Injections != InjectionsNone && n.InjectionGrade == "" {
		n.InjectionGrade = GradeBasic
	}
	var err error
	if n.Limit, err = pageSize(q.Limit, q.Page, DefaultRouteStops, MaxRouteStops); err != nil {
		return RouteQuery{}, err
	}
	if faults := q.Figures.faults(); len(faults) > 0 {
		return RouteQuery{}, &RouteShipError{Faults: faults}
	}
	return n, nil
}

// settings returns the settings of a normalised query.
func (q RouteQuery) settings() RouteSettings {
	return RouteSettings{
		UseNeutronStars:      *q.UseNeutronStars,
		RefuelEveryScoopable: q.RefuelEveryScoopable,
		MinFuelLeft:          q.MinFuelLeft,
		Injections:           q.Injections,
		InjectionGrade:       q.InjectionGrade,
		AlreadySupercharged:  q.AlreadySupercharged,
		IgnoreSecondaryStars: q.IgnoreSecondaryStars,
		Style:                q.Style,
	}
}

// RouteSettings are the settings a route is plotted with. The fields mean what
// RouteQuery's do. InjectionGrade is empty exactly when Injections is
// InjectionsNone.
type RouteSettings struct {
	UseNeutronStars      bool
	RefuelEveryScoopable bool
	MinFuelLeft          int
	Injections           FSDInjections
	InjectionGrade       InjectionGrade
	AlreadySupercharged  bool
	IgnoreSecondaryStars bool
	Style                RouteStyle
}

// RouteFigures are the figures of the ship a route is plotted for, without
// their origins. Masses and fuel are in tonnes, the bonus in light years.
type RouteFigures struct {
	UnladenMass    float64 // without cargo, and without the fuel of any tank
	MainTank       float64
	OptimalMass    float64
	MaxFuelPerJump float64
	FuelPower      float64
	FuelMultiplier float64 // 0.013, not 13
	BoosterBonus   float64
	NeutronFactor  float64
	Cargo          int
}

// RouteRequest is a route as a source is asked for it, and as it says it was
// asked for it: the echo. It holds everything that is sent, and nothing that
// names the player or their ship.
type RouteRequest struct {
	From, To System // in an echo at least the ids
	Settings RouteSettings
	Figures  RouteFigures
}

// RoutePlotState is what a source says of a plot. It is a closed set; the zero
// value is none of them.
type RoutePlotState string

// The states, in the order AllRoutePlotStates returns them.
const (
	// PlotRunning: the source has not ended it, whether it has begun or not.
	PlotRunning RoutePlotState = "running"
	// PlotFound: it ended with a route.
	PlotFound RoutePlotState = "found"
	// PlotNoRoute: it ended without one. What else the source gave, however
	// long, is no route.
	PlotNoRoute RoutePlotState = "no_route"
	// PlotNotKnown: the source knows no plot of that id.
	PlotNotKnown RoutePlotState = "not_known"
)

// AllRoutePlotStates returns every RoutePlotState in a fixed order. Each call
// returns a new slice.
func AllRoutePlotStates() []RoutePlotState {
	return []RoutePlotState{PlotRunning, PlotFound, PlotNoRoute, PlotNotKnown}
}

// RoutePlot is what a source answers when it is asked after a plot.
type RoutePlot struct {
	State RoutePlotState
	// Request is the echo. A plot that ended with a route always has one,
	// the figures and the settings whole; for a running plot, and for one
	// without a route, it is the zero value when the source could not read it,
	// and its systems may have no name.
	Request RouteRequest
	// Reason is the source's own word for why there is no route, for
	// PlotNoRoute.
	Reason string
	// Stops are the systems of the route in order, the start first and the
	// destination last, for PlotFound.
	Stops []RouteStop
	// EndedAt is when the plot ended, for PlotFound.
	EndedAt time.Time
}

// RouteStop is one system of a route. Fuel is in tonnes, distances in light
// years.
type RouteStop struct {
	// Jump is how many jumps lead here, 0 for the start. Service fills it in.
	Jump   int
	System System
	// JumpLY and FuelUsed are those of the jump that arrived here, 0 at the
	// start.
	JumpLY   float64
	FuelUsed float64
	// FuelLeft is the level of the main tank here, after refuelling where the
	// route refuels.
	FuelLeft float64
	// ToDestinationLY is the straight line that is left.
	ToDestinationLY float64
	// Scoopable says whether a ship can scoop fuel here. Service clears it at
	// both ends, for which a source's word is not reliable.
	Scoopable *bool
	// Refuel, Supercharge and Inject say what to do here before the next jump:
	// refuel, fly into the jet of a neutron star, synthesise an FSD injection.
	// Service clears them at the destination, which has no next jump. At the
	// start of a route that began supercharged Supercharge is false, though
	// its first jump is a boosted one.
	Refuel, Supercharge, Inject bool
}

// RouteStatus is what a call for a route got. It is a closed set.
type RouteStatus string

// The statuses, in the order AllRouteStatuses returns them.
const (
	RouteComplete      RouteStatus = "complete"
	RouteStillPlotting RouteStatus = "still_plotting"
)

// AllRouteStatuses returns every RouteStatus in a fixed order. Each call
// returns a new slice.
func AllRouteStatuses() []RouteStatus {
	return []RouteStatus{RouteComplete, RouteStillPlotting}
}

// Route is the answer to Service.PlanRoute and Service.CollectRoute. Status
// and PlotID are always set. The fields from From to MinJumps are set by
// PlanRoute always, and by CollectRoute for a complete route; the rest only
// for a complete route.
type Route struct {
	Status RouteStatus
	PlotID string

	From, To System
	LY       float64 // the straight line between them, not rounded
	Settings RouteSettings
	// Ship is the ship the route is plotted for, with its two ranges. From
	// CollectRoute it has the values alone: no origin and no drive's name,
	// which no source keeps.
	Ship RouteShip
	// MinJumps is the least number of jumps any route of this ship could take
	// with no boost and no injection: MinJumps(LY, Ship's longest jump).
	MinJumps int

	Jumps         int
	BoostedJumps  int // of Jumps, those a neutron star boosts
	InjectedJumps int // of Jumps, those an FSD injection boosts
	RefuelStops   int
	FuelUsed      float64 // tonnes, over the whole route
	PlottedAt     time.Time
	// Stops are this page of the route's systems, at most Limit of them, from
	// the stop Page × Limit; nil past the end. StopsTotal counts them all.
	Stops       []RouteStop
	StopsTotal  int
	Page, Limit int
}

// RoutePlotQuery asks for the route of a plot by the id of an earlier answer.
type RoutePlotQuery struct {
	PlotID string
	// Limit and Page are as RouteQuery's.
	Limit, Page int
}

// Normalize applies defaults and rejects invalid input: a blank PlotID
// (ProblemMissing), one that is no id (ProblemNotAnID, see ValidPlotID), and a
// bad Limit or Page. The first problem found is returned as an
// *InvalidQueryError.
func (q RoutePlotQuery) Normalize() (RoutePlotQuery, error) {
	n := q
	n.PlotID = strings.TrimSpace(q.PlotID)
	switch {
	case n.PlotID == "":
		return RoutePlotQuery{}, invalid("PlotID", ProblemMissing, q.PlotID)
	case !ValidPlotID(n.PlotID):
		return RoutePlotQuery{}, invalid("PlotID", ProblemNotAnID, q.PlotID)
	}
	var err error
	if n.Limit, err = pageSize(q.Limit, q.Page, DefaultRouteStops, MaxRouteStops); err != nil {
		return RoutePlotQuery{}, err
	}
	return n, nil
}

// ValidPlotID reports whether id has the shape of a plot's id: 1 to
// MaxPlotIDChars ASCII letters, digits, "-" and "_". No other is ever asked
// after, and a start answered with any other gave no usable id.
func ValidPlotID(id string) bool {
	if id == "" || len(id) > MaxPlotIDChars {
		return false
	}
	return !strings.ContainsFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	})
}

// How long a call for a route waits, and how often it asks.
const (
	// plotQuestions is the most times one call asks after one plot it waits
	// for, and plotQuestionWait the wait before each but the first. The number
	// bounds a call whatever its clock does; with a real clock and the 45 s of
	// a tool call the time ends first.
	plotQuestions    = 25
	plotQuestionWait = 2 * time.Second
	// plotSilences is how many questions in a row may go unanswered before a
	// call stops asking.
	plotSilences = 3
	// routeAnswerMargin is how long before the end of the call's time every
	// request and every wait ends, so that a call always has time to answer.
	routeAnswerMargin = 2 * time.Second
)

// PlanRoute plots a new route, in this order:
//
//   - it normalises q and completes the ship; a query or a ship that is
//     refused sends nothing, nor does a least fuel that is not below the tank
//     (*MinFuelError);
//   - it resolves both systems as Distance does, and refuses the same system
//     twice (*SameSystemError);
//   - it starts the plot, unless the same route is being plotted already, or
//     another one is, which refuses the call (*RouteBusyError). The package
//     comment says when a plot counts as running. A start that gave no plot is
//     a *RouteStartError;
//   - it waits for the plot, asking after it, and answers with the route once
//     it is there and has passed the check, or else with RouteStillPlotting.
//
// From the moment the source has given an id, every answer holds it, and every
// error is a *PlotError, which holds it too. A call ends before its context's
// deadline. It never sends a second start.
func (s *Service) PlanRoute(ctx context.Context, q RouteQuery) (Route, error) {
	ctx, cancel := endEarly(ctx)
	defer cancel()

	n, err := q.Normalize()
	if err != nil {
		return Route{}, err
	}
	ship, err := CompleteRouteShip(n.Figures, n.Drive, n.Ship)
	if err != nil {
		return Route{}, err
	}
	if float64(n.MinFuelLeft) >= ship.MainTank.Value {
		return Route{}, &MinFuelError{MinFuelLeft: n.MinFuelLeft, MainTank: ship.MainTank.Value}
	}
	longest, ok := ship.longestJump()
	if !ok {
		return Route{}, errUnusableShip
	}
	from, err := s.resolveSystem(ctx, "From", n.From)
	if err != nil {
		return Route{}, err
	}
	to, err := s.resolveSystem(ctx, "To", n.To)
	if err != nil {
		return Route{}, err
	}
	if from.ID == to.ID {
		return Route{}, &SameSystemError{Name: from.Name}
	}

	req := RouteRequest{From: from, To: to, Settings: n.settings(), Figures: ship.figures()}
	id, err := s.plotFor(ctx, req)
	if err != nil {
		return Route{}, err
	}
	ly := from.DistanceTo(to)
	r := Route{
		Status: RouteStillPlotting, PlotID: id,
		From: from, To: to, LY: ly,
		Settings: req.Settings, Ship: ship, MinJumps: MinJumps(ly, longest),
	}
	p, err := s.awaitPlot(ctx, id, true)
	if err == nil && p.State != PlotRunning {
		err = r.complete(req, p, n.Page, n.Limit)
	}
	if err != nil {
		return Route{}, &PlotError{PlotID: id, Err: err}
	}
	return r, nil
}

// CollectRoute gives the route of a plot by its id, or a page of it. It asks
// the source at once, whatever start is under way, and waits for a plot that
// still runs as PlanRoute does. The route is checked against its own echo.
// Every error but an invalid query's is a *PlotError, one for a source that
// never answered among them.
func (s *Service) CollectRoute(ctx context.Context, q RoutePlotQuery) (Route, error) {
	ctx, cancel := endEarly(ctx)
	defer cancel()

	n, err := q.Normalize()
	if err != nil {
		return Route{}, err
	}
	r := Route{Status: RouteStillPlotting, PlotID: n.PlotID}
	p, err := s.awaitPlot(ctx, n.PlotID, false)
	if err == nil && p.State != PlotRunning {
		if err = r.describe(p); err == nil {
			err = r.complete(p.Request, p, n.Page, n.Limit)
		}
	}
	if err != nil {
		return Route{}, &PlotError{PlotID: n.PlotID, Err: err}
	}
	return r, nil
}

// endEarly returns ctx with a deadline routeAnswerMargin before its own, or
// ctx as it is when it has none.
func endEarly(ctx context.Context) (context.Context, context.CancelFunc) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, deadline.Add(-routeAnswerMargin))
}

// plotFor returns the id of the plot of req: of the one that runs already, or
// of the one it starts. At most one start is ever sent, and none while another
// plot counts as running.
func (s *Service) plotFor(ctx context.Context, req RouteRequest) (string, error) {
	for {
		c := s.plots.claim(req, s.now())
		switch {
		case c.running != "":
			return c.running, nil
		case c.busy != nil:
			return "", c.busy
		case c.sameStart != nil:
			// The same route's start is on its way: its answer is this
			// call's too.
			select {
			case <-c.sameStart.done:
				return c.sameStart.id, c.sameStart.err
			case <-ctx.Done():
				return "", busyWith(BusyStarting, "", req)
			}
		case c.inTheWay != nil:
			other := *c.inTheWay
			busy := busyWith(BusyRunning, other.id, other.request)
			// Once it has ended it is off the record, so each turn deals
			// with another plot.
			p, err := s.askPlot(ctx, other.id)
			if err != nil && !hasEnded(err) || err == nil && p.State == PlotRunning {
				return "", busy
			}
		default:
			return s.sendStart(ctx, c.own)
		}
	}
}

// sendStart sends the start that own claimed, once, and settles the claim
// however it ends. Whatever does not say otherwise is a lost answer: the
// source may be plotting.
func (s *Service) sendStart(ctx context.Context, own *routeStart) (string, error) {
	// Holds also when the source panics.
	id, err := "", error(&RouteStartError{Problem: StartLost})
	defer func() { s.plots.settle(own, id, err, s.now()) }()

	if ended := ctx.Err(); ended != nil {
		err = &RouteStartError{Problem: StartNeverLeft, Err: ended}
		return "", err
	}
	given, startErr := s.src.StartRoute(ctx, own.request)
	switch typed, ok := asStartError(startErr); {
	case ok:
		err = typed
	case startErr != nil:
		err = &RouteStartError{Problem: StartLost, Err: startErr}
	case ValidPlotID(given):
		id, err = given, nil
	}
	return id, err
}

// awaitPlot asks after a plot until it has ended, the call's time ends, or the
// questions run out, and returns the last answer: PlotRunning when it has not
// ended. accepted says that the source is known to have the plot, so that
// silence means it still runs; without it, a source that never answers is an
// error.
func (s *Service) awaitPlot(ctx context.Context, id string, accepted bool) (RoutePlot, error) {
	var silence error
	for question, silent := 0, 0; question < plotQuestions && silent < plotSilences; question++ {
		if question > 0 && s.wait(ctx, plotQuestionWait) != nil {
			break
		}
		p, err := s.askPlot(ctx, id)
		switch {
		case err == nil && p.State != PlotRunning:
			return p, nil
		case err == nil:
			accepted, silent = true, 0
		case ctx.Err() == nil && !unanswered(err):
			return RoutePlot{}, err
		default:
			silence = err
			silent++
		}
	}
	if !accepted {
		return RoutePlot{}, silence
	}
	return RoutePlot{State: PlotRunning}, nil
}

// askPlot asks the source after a plot, once, and keeps the record of running
// plots by what it says.
func (s *Service) askPlot(ctx context.Context, id string) (RoutePlot, error) {
	p, err := s.src.RoutePlot(ctx, id)
	if err != nil {
		if hasEnded(err) {
			s.plots.ended(id)
		}
		return RoutePlot{}, err
	}
	switch p.State {
	case PlotRunning:
		s.plots.runs(id, p.Request, s.now())
	case PlotFound, PlotNoRoute, PlotNotKnown:
		s.plots.ended(id)
	default:
		return RoutePlot{}, breach("a plot is in no state the domain knows")
	}
	return p, nil
}

// realWait waits for d on the real clock, or until ctx ends, whose error it
// then returns.
func realWait(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
