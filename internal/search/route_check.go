package search

import (
	"math"
	"slices"
)

// The check of a plot that has ended, and the figures worked out from its
// stops. No text here holds a system, an id or a figure: it can reach a log.

// echoTolerance is how far a figure of an echo may be from the one sent, as a
// share of it.
const echoTolerance = 1e-5

// differsFrom returns the name of the first thing in which r and other are not
// the same route, or "" when they are the same: the same two systems, by id,
// the same settings, and figures within echoTolerance.
func (r RouteRequest) differsFrom(other RouteRequest) string {
	a, b := r.Settings, other.Settings
	f, g := r.Figures, other.Figures
	for _, c := range []struct {
		name string
		same bool
	}{
		{"start", r.From.ID == other.From.ID},
		{"destination", r.To.ID == other.To.ID},
		{"use of neutron stars", a.UseNeutronStars == b.UseNeutronStars},
		{"refuelling at every scoopable star", a.RefuelEveryScoopable == b.RefuelEveryScoopable},
		{"least fuel", a.MinFuelLeft == b.MinFuelLeft},
		{"use of injections", a.Injections == b.Injections},
		{"grade of injections", a.InjectionGrade == b.InjectionGrade},
		{"supercharged start", a.AlreadySupercharged == b.AlreadySupercharged},
		{"use of secondary stars", a.IgnoreSecondaryStars == b.IgnoreSecondaryStars},
		{"style", a.Style == b.Style},
		{"unladen mass", nearlySame(f.UnladenMass, g.UnladenMass)},
		{"main tank", nearlySame(f.MainTank, g.MainTank)},
		{"optimal mass", nearlySame(f.OptimalMass, g.OptimalMass)},
		{"maximum fuel per jump", nearlySame(f.MaxFuelPerJump, g.MaxFuelPerJump)},
		{"fuel power", nearlySame(f.FuelPower, g.FuelPower)},
		{"fuel multiplier", nearlySame(f.FuelMultiplier, g.FuelMultiplier)},
		{"booster's bonus", nearlySame(f.BoosterBonus, g.BoosterBonus)},
		{"neutron star's factor", nearlySame(f.NeutronFactor, g.NeutronFactor)},
		{"cargo", f.Cargo == g.Cargo},
	} {
		if !c.same {
			return c.name
		}
	}
	return ""
}

// nearlySame reports whether a and b are within echoTolerance of each other.
func nearlySame(a, b float64) bool {
	return math.Abs(a-b) <= echoTolerance*max(math.Abs(a), math.Abs(b))
}

// describe fills in what a route is of, from From to MinJumps, out of the plot
// alone, for a call that did not ask for it. It does nothing for a plot
// without a route.
func (r *Route) describe(p RoutePlot) error {
	if p.State != PlotFound {
		return nil
	}
	if len(p.Stops) == 0 {
		return breach("a finished route has no stops")
	}
	ship := p.Request.Figures.ship()
	longest, ok := ship.longestJump()
	if !ship.workOutRanges() || !ok {
		return breach("the echo of a finished route holds a ship that has no jump range")
	}
	r.From, r.To = p.Stops[0].System, p.Stops[len(p.Stops)-1].System
	r.LY = p.Stops[0].ToDestinationLY
	r.Settings, r.Ship = p.Request.Settings, ship
	r.MinJumps = MinJumps(r.LY, longest)
	return nil
}

// complete makes r the complete route of a plot that has ended, after checking
// it against req, the request it is the answer to. Whether there is a route at
// all is read before anything of it is. An error leaves r of no use.
func (r *Route) complete(req RouteRequest, p RoutePlot, page, limit int) error {
	switch p.State {
	case PlotNotKnown:
		return ErrNoSuchPlot
	case PlotNoRoute:
		return &NoRouteError{From: req.From.Name, To: req.To.Name, Reason: firstChars(p.Reason, MaxRouteReasonChars)}
	}
	if len(p.Stops) == 0 {
		return breach("a finished route has no stops")
	}
	if what := req.differsFrom(p.Request); what != "" {
		return breach("a finished route is of another request: the %s differs", what)
	}
	last := len(p.Stops) - 1
	if p.Stops[0].System.ID != req.From.ID || p.Stops[last].System.ID != req.To.ID {
		return breach("a finished route does not lead from the start to the destination")
	}

	stops := slices.Clone(p.Stops)
	stops[0].Scoopable, stops[last].Scoopable = nil, nil
	stops[last].Refuel, stops[last].Supercharge, stops[last].Inject = false, false, false
	r.Jumps, r.StopsTotal = last, len(stops)
	r.BoostedJumps, r.InjectedJumps, r.RefuelStops, r.FuelUsed = 0, 0, 0, 0
	for i := range stops {
		stop := &stops[i]
		stop.Jump = i
		r.FuelUsed += stop.FuelUsed
		// The source does not mark the start of a route that began
		// supercharged.
		if stop.Supercharge || i == 0 && last > 0 && req.Settings.AlreadySupercharged {
			r.BoostedJumps++
		}
		if stop.Inject {
			r.InjectedJumps++
		}
		if stop.Refuel {
			r.RefuelStops++
		}
	}
	if r.BoostedJumps > 0 && !req.Settings.UseNeutronStars {
		return breach("a route asked for without neutron stars has a boosted jump")
	}
	r.Status, r.PlottedAt = RouteComplete, p.EndedAt
	r.Page, r.Limit = page, limit
	r.Stops = pageOf(stops, page, limit)
	return nil
}

// firstChars returns text cut to at most n characters.
func firstChars(text string, n int) string {
	if runes := []rune(text); len(runes) > n {
		return string(runes[:n])
	}
	return text
}
