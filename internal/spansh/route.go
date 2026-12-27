package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// The route plotter: the form that starts a plot, and the question after one.
// How the answer to the question is read is in route_decode.go. The package
// comment, "Route plots", gives the whole of it.

// The paths of the plotter, below the base URL.
const (
	routeStartPath  = "/api/generic/route" // POST, a form
	plotResultsPath = "/api/results/"      // GET <plot id>
)

// statusNotFound is HTTP 404, as statusTooManyRequests is 429.
const statusNotFound = 404

const (
	// reserveTank is the size sent for the ship's small second tank, in
	// tonnes. Spansh takes it off the mass again, so any size gives the same
	// route, and the ship's own is not asked for.
	reserveTank = 0.63
	// plotMaxTime is the max_time of every plot measured. It has no effect.
	plotMaxTime = "60"
	// noInjectionStrength is the injection_multiplier sent for a route without
	// injections, as in every such plot measured.
	noInjectionStrength = 2
)

// StartRoute implements search.Source: it sends the start of a plot, once, and
// returns the job's id. Every error is a *search.RouteStartError. A start that
// may have reached Spansh and brought no usable id is a lost answer, a 5xx and
// an answer that cannot be read among them; only a 4xx is a refusal.
func (c *Client) StartRoute(ctx context.Context, r search.RouteRequest) (string, error) {
	form, err := routeForm(r)
	if err != nil {
		return "", &search.RouteStartError{Problem: search.StartNeverLeft, Err: err}
	}
	var answer struct {
		Job string `json:"job"`
	}
	if err := c.http.PostForm(ctx, c.base+routeStartPath, form, &answer); err != nil {
		return "", startFailure(err)
	}
	if !search.ValidPlotID(answer.Job) {
		return "", &search.RouteStartError{Problem: search.StartLost, Err: errNoUsableJob}
	}
	return answer.Job, nil
}

// errNoUsableJob reports an answer to a start whose job is missing or is no
// id. It does not quote it.
var errNoUsableJob = errors.New("spansh: the answer to the start of a plot gives no usable job id")

// startFailure turns the error of a start that was sent into the domain's.
// Unlike failure, it never makes a contract error of a status.
func startFailure(err error) *search.RouteStartError {
	start := &search.RouteStartError{Problem: search.StartLost, Err: err}
	if upstream.MayHaveTaken(err) {
		return start
	}
	start.Problem = search.StartNeverLeft
	var status *upstream.StatusError
	if errors.As(err, &status) {
		start.Problem, start.Status = search.StartRefused, status.Code
		start.RetryLater = status.Code == statusTooManyRequests
	}
	return start
}

// routeForm is the form that starts a plot of r. It holds the fields of every
// plot, whatever r asks for, and nothing that names the player or the ship.
func routeForm(r search.RouteRequest) (url.Values, error) {
	set, fig := r.Settings, r.Figures
	style, ok := routeStyleNames[set.Style]
	if !ok {
		return nil, fmt.Errorf("spansh: the route style %q is not mapped", set.Style)
	}
	strength := float64(noInjectionStrength)
	if set.Injections != search.InjectionsNone {
		if strength, ok = injectionStrengths[set.InjectionGrade]; !ok {
			return nil, fmt.Errorf("spansh: the injection grade %q is not mapped", set.InjectionGrade)
		}
	}

	form := url.Values{}
	number := func(field string, v float64) { form.Set(field, strconv.FormatFloat(v, 'f', -1, 64)) }
	mark := func(field string, yes bool) {
		form.Set(field, "0")
		if yes {
			form.Set(field, "1")
		}
	}
	form.Set("source", strconv.FormatUint(r.From.ID, 10))
	form.Set("destination", strconv.FormatUint(r.To.ID, 10))

	number("base_mass", fig.UnladenMass+reserveTank)
	number("internal_tank_size", reserveTank)
	number("tank_size", fig.MainTank)
	number("optimal_mass", fig.OptimalMass)
	number("max_fuel_per_jump", fig.MaxFuelPerJump)
	number("fuel_power", fig.FuelPower)
	number("fuel_multiplier", fig.FuelMultiplier)
	number("range_boost", fig.BoosterBonus)
	number("supercharge_multiplier", fig.NeutronFactor)
	form.Set("cargo", strconv.Itoa(fig.Cargo))

	mark("use_supercharge", set.UseNeutronStars)
	mark("is_supercharged", set.AlreadySupercharged)
	mark("exclude_secondary", set.IgnoreSecondaryStars)
	mark("refuel_every_scoopable", set.RefuelEveryScoopable)
	form.Set("algorithm", style)
	form.Set("reserve_size", strconv.Itoa(set.MinFuelLeft))
	mark("use_injections", set.Injections == search.InjectionsAlways)
	mark("use_injections_when_required", set.Injections == search.InjectionsWhenRequired)
	number("injection_multiplier", strength)
	form.Set("max_time", plotMaxTime)
	return form, nil
}

// errNotAPlotID reports a plot id no plot can have, which is the caller's bug:
// search.Service refuses it before it asks.
var errNotAPlotID = errors.New("spansh: the plot id does not have the shape of one")

// RoutePlot implements search.Source: it asks once after the plot of id. An id
// that is not a search.ValidPlotID sends no request. A 404 is
// search.PlotNotKnown and no error. An answer that is too large is of a plot
// that has ended, since that of one that runs is short.
func (c *Client) RoutePlot(ctx context.Context, id string) (search.RoutePlot, error) {
	if !search.ValidPlotID(id) {
		return search.RoutePlot{}, errNotAPlotID
	}
	var raw json.RawMessage
	if err := c.http.GetJSON(ctx, c.base+plotResultsPath+url.PathEscape(id), &raw); err != nil {
		var status *upstream.StatusError
		if errors.As(err, &status) && status.Code == statusNotFound {
			return search.RoutePlot{State: search.PlotNotKnown}, nil
		}
		failed := failure("the question after a route plot", err)
		var tooLarge *upstream.TooLargeError
		if errors.As(err, &tooLarge) {
			failed = &search.UnreadablePlotError{Err: failed}
		}
		return search.RoutePlot{}, failed
	}
	return decodeRoutePlot(raw)
}
