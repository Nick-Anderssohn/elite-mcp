package search_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// maia is a public system, 383.31 ly from Sol.
var maia = search.System{ID: 8216113749, Name: "Maia", X: -81.78125, Y: -149.4375, Z: -343.375}

// routeSource plots routes as start and plot say, and records every request.
// It embeds a fakeSource for the rest of the interface alone.
type routeSource struct {
	fakeSource
	start func(context.Context, search.RouteRequest) (string, error)
	plot  func(ctx context.Context, id string) (search.RoutePlot, error)

	mu     sync.Mutex
	starts []search.RouteRequest
	asked  []string
}

func (s *routeSource) FindSystems(_ context.Context, name string) ([]search.System, error) {
	for _, sys := range []search.System{sol, colonia, maia} {
		if strings.EqualFold(sys.Name, name) {
			return []search.System{sys}, nil
		}
	}
	return []search.System{sol}, nil
}

func (s *routeSource) StartRoute(ctx context.Context, r search.RouteRequest) (string, error) {
	s.mu.Lock()
	s.starts = append(s.starts, r)
	s.mu.Unlock()
	return s.start(ctx, r)
}

func (s *routeSource) RoutePlot(ctx context.Context, id string) (search.RoutePlot, error) {
	s.mu.Lock()
	s.asked = append(s.asked, id)
	s.mu.Unlock()
	return s.plot(ctx, id)
}

// counts returns how many starts and questions reached the source.
func (s *routeSource) counts() (starts, questions int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.starts), len(s.asked)
}

// plotter is a routeSource whose plots are named by their destination, such as
// "plot-Maia", with a service on it whose clock the test moves and which never
// waits. Every plot runs until the test ends it.
type plotter struct {
	*routeSource
	svc *search.Service

	state sync.Mutex
	time  time.Time
	ended map[string]search.RoutePlot
}

func newPlotter() *plotter {
	p := &plotter{routeSource: &routeSource{}, time: fixedNow(), ended: map[string]search.RoutePlot{}}
	p.start = func(_ context.Context, r search.RouteRequest) (string, error) { return "plot-" + r.To.Name, nil }
	p.plot = func(_ context.Context, id string) (search.RoutePlot, error) {
		p.state.Lock()
		defer p.state.Unlock()
		if plot, ok := p.ended[id]; ok {
			return plot, nil
		}
		return search.RoutePlot{State: search.PlotRunning}, nil
	}
	p.svc = search.NewService(p, func() time.Time {
		p.state.Lock()
		defer p.state.Unlock()
		return p.time
	}, search.WithWait(func(ctx context.Context, _ time.Duration) error { return ctx.Err() }))
	return p
}

func (p *plotter) end(id string, plot search.RoutePlot) {
	p.state.Lock()
	defer p.state.Unlock()
	p.ended[id] = plot
}

func (p *plotter) advance(d time.Duration) {
	p.state.Lock()
	defer p.state.Unlock()
	p.time = p.time.Add(d)
}

// wantStarts fails the test when another number of starts reached the source.
func (p *plotter) wantStarts(t *testing.T, want int) {
	t.Helper()
	if got, _ := p.counts(); got != want {
		t.Errorf("%d starts reached the source, want %d", got, want)
	}
}

// routeTo asks for a route from Sol to a system, with neutron stars, for the
// ship of the measured plot: 400 t, a 32 t tank, a 5A SCO of 1,821.25 t, a size
// 5 booster and 64 t of cargo.
func routeTo(to string, changes ...func(*search.RouteQuery)) search.RouteQuery {
	drive := drive5ASCO
	q := search.RouteQuery{
		From: "Sol", To: to, UseNeutronStars: ptr(true), Drive: &drive,
		Figures: search.TypedFigures{
			UnladenMass: ptr(400.0), MainTank: ptr(32.0), OptimalMass: ptr(1821.25),
			BoosterBonus: ptr(10.5), Cargo: ptr(64),
		},
	}
	for _, change := range changes {
		change(&q)
	}
	return q
}

// requestTo is the request routeTo makes the service send.
func requestTo(to search.System) search.RouteRequest {
	return search.RouteRequest{
		From: sol, To: to,
		Settings: search.RouteSettings{UseNeutronStars: true, Injections: search.InjectionsNone, Style: search.StyleBeam},
		Figures: search.RouteFigures{
			UnladenMass: 400, MainTank: 32, OptimalMass: 1821.25, MaxFuelPerJump: 5.2, FuelPower: 2.45,
			FuelMultiplier: 0.013, BoosterBonus: 10.5, NeutronFactor: 4, Cargo: 64,
		},
	}
}

// foundPlot is a finished plot of requestTo(to) in three jumps, the last one
// boosted, changed by each of changes.
func foundPlot(to search.System, changes ...func(*search.RoutePlot)) search.RoutePlot {
	p := search.RoutePlot{
		State: search.PlotFound, Request: requestTo(to),
		EndedAt: time.Date(2026, 12, 26, 21, 51, 52, 0, time.UTC),
		Stops: []search.RouteStop{
			{System: sol, FuelLeft: 32, ToDestinationLY: sol.DistanceTo(to), Scoopable: ptr(false)},
			{System: search.System{ID: 11, Name: "Made-up A"}, JumpLY: 50, FuelUsed: 5, FuelLeft: 32, ToDestinationLY: 200, Scoopable: ptr(true), Refuel: true},
			{System: search.System{ID: 12, Name: "Made-up B"}, JumpLY: 40, FuelUsed: 3, FuelLeft: 29, ToDestinationLY: 150, Scoopable: ptr(false), Supercharge: true},
			{System: to, JumpLY: 150, FuelUsed: 2, FuelLeft: 27, Scoopable: ptr(true)},
		},
	}
	for _, change := range changes {
		change(&p)
	}
	return p
}

// noAnswer is what a source says when it does not answer.
func noAnswer() error {
	return &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("no answer")}
}

func wantBusy(t *testing.T, err error, want search.RouteBusyError) {
	t.Helper()
	var busy *search.RouteBusyError
	if !errors.As(err, &busy) {
		t.Fatalf("error = %v, want a *RouteBusyError", err)
	}
	if *busy != want {
		t.Errorf("busy error = %+v, want %+v", *busy, want)
	}
}

func wantStartProblem(t *testing.T, err error, want search.RouteStartProblem) {
	t.Helper()
	var se *search.RouteStartError
	if !errors.As(err, &se) || se.Problem != want {
		t.Fatalf("error = %v, want a *RouteStartError of %q", err, want)
	}
}

// wantPlotError returns the cause of a *PlotError that holds id.
func wantPlotError(t *testing.T, err error, id string) error {
	t.Helper()
	var pe *search.PlotError
	if !errors.As(err, &pe) {
		t.Fatalf("error = %v, want a *PlotError", err)
	}
	if pe.PlotID != id {
		t.Errorf("plot id = %q, want %q", pe.PlotID, id)
	}
	return pe.Err
}

// wantStill checks that a call ended with its plot still running and an id.
func wantStill(t *testing.T, r search.Route, err error, id string) {
	t.Helper()
	if err != nil {
		t.Fatalf("error = %v, want a route still being plotted", err)
	}
	if r.Status != search.RouteStillPlotting || r.PlotID != id {
		t.Errorf("status %q and plot id %q, want %q and %q", r.Status, r.PlotID, search.RouteStillPlotting, id)
	}
	if r.Jumps != 0 || r.Stops != nil || r.StopsTotal != 0 {
		t.Errorf("a route still being plotted has %d jumps and %d of %d stops", r.Jumps, len(r.Stops), r.StopsTotal)
	}
}

// TestPlanRoute holds the whole answer of a call that asks for a route which
// is there at once, and what the source was asked.
func TestPlanRoute(t *testing.T) {
	p := newPlotter()
	p.end("plot-Maia", foundPlot(maia))
	r, err := p.svc.PlanRoute(context.Background(), routeTo(" maia "))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.starts, []search.RouteRequest{requestTo(maia)}) {
		t.Errorf("started %+v, want %+v", p.starts, requestTo(maia))
	}
	if r.Status != search.RouteComplete || r.PlotID != "plot-Maia" || r.From != sol || r.To != maia {
		t.Errorf("route = %q %q from %v to %v", r.Status, r.PlotID, r.From, r.To)
	}
	near := func(got, want float64) bool { return math.Abs(got-want) < 0.005 }
	if !near(r.LY, 383.31) || !near(r.Ship.MaxRange, 62.35) || !near(r.Ship.FullTankRange, 52.86) {
		t.Errorf("distance %v, ranges %v and %v", r.LY, r.Ship.MaxRange, r.Ship.FullTankRange)
	}
	if r.Ship.Drive != "5A SCO" || r.Ship.FuelPower.Origin != search.OriginDriveTable || r.Ship.UnladenMass != typed(400) {
		t.Errorf("ship = %+v", r.Ship)
	}
	if r.Settings != requestTo(maia).Settings {
		t.Errorf("settings = %+v", r.Settings)
	}
	if r.Jumps != 3 || r.BoostedJumps != 1 || r.InjectedJumps != 0 || r.RefuelStops != 1 || r.FuelUsed != 10 {
		t.Errorf("%d jumps, %d boosted, %d injected, %d refuel stops, %v t", r.Jumps, r.BoostedJumps, r.InjectedJumps, r.RefuelStops, r.FuelUsed)
	}
	if !r.PlottedAt.Equal(time.Date(2026, 12, 26, 21, 51, 52, 0, time.UTC)) {
		t.Errorf("plotted at %v", r.PlottedAt)
	}
	want := foundPlot(maia).Stops
	for i := range want {
		want[i].Jump = i
	}
	want[0].Scoopable, want[3].Scoopable = nil, nil
	if !reflect.DeepEqual(r.Stops, want) || r.StopsTotal != 4 || r.Page != 0 || r.Limit != search.DefaultRouteStops {
		t.Errorf("stops %+v, %d in all, page %d of %d", r.Stops, r.StopsTotal, r.Page, r.Limit)
	}
}

// TestCollectRoute holds what a call by a plot's id gets: the route of the
// echo, without the origins a source does not keep.
func TestCollectRoute(t *testing.T) {
	p := newPlotter()
	p.end("abc", foundPlot(maia, func(p *search.RoutePlot) {
		// An echo that gives the two systems by their ids alone.
		p.Request.From, p.Request.To = search.System{ID: sol.ID}, search.System{ID: maia.ID}
	}))
	r, err := p.svc.CollectRoute(context.Background(), search.RoutePlotQuery{PlotID: " abc "})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != search.RouteComplete || r.PlotID != "abc" || r.From != sol || r.To != maia || r.Jumps != 3 || r.MinJumps != 7 {
		t.Errorf("route = %+v", r)
	}
	if math.Abs(r.LY-383.309444030293) > 1e-6 || math.Abs(r.Ship.MaxRange-62.35) > 0.005 || math.Abs(r.Ship.FullTankRange-52.86) > 0.005 {
		t.Errorf("distance %v, ranges %v and %v", r.LY, r.Ship.MaxRange, r.Ship.FullTankRange)
	}
	if r.Ship.Drive != "" || r.Ship.UnladenMass != (search.SourcedFigure{Value: 400}) || r.Ship.Cargo != (search.SourcedCargo{Tonnes: 64}) {
		t.Errorf("ship = %+v, want the values without an origin", r.Ship)
	}
	p.wantStarts(t, 0)
}

func TestCollectRouteFailures(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		plot search.RoutePlot
		is   func(error) bool
	}{
		{"no_such_plot", search.RoutePlot{State: search.PlotNotKnown}, func(err error) bool { return errors.Is(err, search.ErrNoSuchPlot) }},
		{"no_stops", foundPlot(maia, func(p *search.RoutePlot) { p.Stops = nil }), isContract},
		{"ship_without_a_range", foundPlot(maia, func(p *search.RoutePlot) { p.Request.Figures.FuelPower = 0 }), isContract},
		{"ends_elsewhere_than_its_echo", foundPlot(maia, func(p *search.RoutePlot) { p.Request.To = colonia }), isContract},
		{"no_state", search.RoutePlot{}, isContract},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newPlotter()
			p.end("abc", tc.plot)
			r, err := p.svc.CollectRoute(ctx, search.RoutePlotQuery{PlotID: "abc"})
			if cause := wantPlotError(t, err, "abc"); !tc.is(cause) {
				t.Errorf("cause = %v", cause)
			}
			if !reflect.DeepEqual(r, search.Route{}) {
				t.Errorf("an error came with %+v", r)
			}
		})
	}
	t.Run("no_answer", func(t *testing.T) {
		p := newPlotter()
		p.plot = func(context.Context, string) (search.RoutePlot, error) { return search.RoutePlot{}, noAnswer() }
		_, err := p.svc.CollectRoute(ctx, search.RoutePlotQuery{PlotID: "abc"})
		var su *search.SourceUnavailableError
		if cause := wantPlotError(t, err, "abc"); !errors.As(cause, &su) {
			t.Errorf("cause = %v, want a *SourceUnavailableError", cause)
		}
		if _, questions := p.counts(); questions != 3 {
			t.Errorf("a silent source was asked %d times, want 3", questions)
		}
	})
	t.Run("silent_after_it_said_running", func(t *testing.T) {
		p := newPlotter()
		p.plot = func(context.Context, string) (search.RoutePlot, error) {
			if _, questions := p.counts(); questions > 1 {
				return search.RoutePlot{}, noAnswer()
			}
			return search.RoutePlot{State: search.PlotRunning}, nil
		}
		r, err := p.svc.CollectRoute(ctx, search.RoutePlotQuery{PlotID: "abc"})
		wantStill(t, r, err, "abc")
	})
}

func isContract(err error) bool {
	var ce *search.SourceContractError
	return errors.As(err, &ce)
}

// TestSimultaneousRoutes is D1.
func TestSimultaneousRoutes(t *testing.T) {
	type result struct {
		route search.Route
		err   error
	}
	// both makes two calls at the same moment, the source answering a start
	// only once both have gone as far as they can.
	both := func(t *testing.T, startErr error, a, b search.RouteQuery) (*plotter, []result) {
		p := newPlotter()
		release := make(chan struct{})
		p.start = func(_ context.Context, r search.RouteRequest) (string, error) {
			<-release
			if startErr != nil {
				return "", startErr
			}
			return "plot-" + r.To.Name, nil
		}
		results := make([]result, 2)
		var calls sync.WaitGroup
		for i, q := range []search.RouteQuery{a, b} {
			calls.Go(func() { results[i].route, results[i].err = p.svc.PlanRoute(t.Context(), q) })
		}
		synctest.Wait()
		close(release)
		calls.Wait()
		return p, results
	}
	t.Run("two_routes", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p, got := both(t, nil, routeTo("Maia"), routeTo("Colonia"))
			p.wantStarts(t, 1)
			started, refused := got[0], got[1]
			if started.err != nil {
				started, refused = refused, started
			}
			to := p.starts[0].To.Name
			wantStill(t, started.route, started.err, "plot-"+to)
			wantBusy(t, refused.err, search.RouteBusyError{Reason: search.BusyStarting, From: "Sol", To: to})
		})
	})
	t.Run("the_same_route_twice", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p, got := both(t, nil, routeTo("Maia"), routeTo("Maia"))
			p.wantStarts(t, 1)
			for _, r := range got {
				wantStill(t, r.route, r.err, "plot-Maia")
			}
		})
	})
	t.Run("the_same_route_twice_and_a_lost_answer", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p, got := both(t, &search.RouteStartError{Problem: search.StartLost}, routeTo("Maia"), routeTo("Maia"))
			p.wantStarts(t, 1)
			for _, r := range got {
				wantStartProblem(t, r.err, search.StartLost)
			}
		})
	})
	t.Run("the_same_route_until_the_time_ends", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p := newPlotter()
			release := make(chan struct{})
			p.start = func(context.Context, search.RouteRequest) (string, error) { <-release; return "abc", nil }
			var first sync.WaitGroup
			first.Go(func() { _, _ = p.svc.PlanRoute(t.Context(), routeTo("Maia")) })
			synctest.Wait()
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			_, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
			wantBusy(t, err, search.RouteBusyError{Reason: search.BusyStarting, From: "Sol", To: "Maia"})
			close(release)
			first.Wait()
			p.wantStarts(t, 1)
		})
	})
}

// TestAnotherRouteWhileOneRuns is D2 to D4.
func TestAnotherRouteWhileOneRuns(t *testing.T) {
	ctx := context.Background()
	inTheWay := search.RouteBusyError{Reason: search.BusyRunning, PlotID: "plot-Maia", From: "Sol", To: "Maia"}
	begin := func(t *testing.T) (*plotter, int) {
		t.Helper()
		p := newPlotter()
		r, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
		wantStill(t, r, err, "plot-Maia")
		_, questions := p.counts()
		return p, questions
	}
	t.Run("still_runs", func(t *testing.T) {
		p, before := begin(t)
		_, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
		wantBusy(t, err, inTheWay)
		p.wantStarts(t, 1)
		if _, questions := p.counts(); questions != before+1 {
			t.Errorf("the source was asked %d times, want once", questions-before)
		}
	})
	for _, tc := range []struct {
		name string
		plot search.RoutePlot
	}{
		{"has_ended", foundPlot(maia)},
		{"has_ended_without_a_route", search.RoutePlot{State: search.PlotNoRoute}},
		{"is_not_known", search.RoutePlot{State: search.PlotNotKnown}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := begin(t)
			p.end("plot-Maia", tc.plot)
			r, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
			wantStill(t, r, err, "plot-Colonia")
			p.wantStarts(t, 2)
		})
	}
	for name, answer := range map[string]error{
		"no_answer":           noAnswer(),
		"unreadable_answer":   &search.SourceContractError{Detail: "not JSON"},
		"too_large_an_answer": &search.SourceUnavailableError{Err: errors.New("too large")},
	} {
		t.Run(name, func(t *testing.T) {
			p, _ := begin(t)
			p.plot = func(context.Context, string) (search.RoutePlot, error) { return search.RoutePlot{}, answer }
			_, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
			wantBusy(t, err, inTheWay)
			p.wantStarts(t, 1)
		})
	}

	// A plot that has ended holds nothing back, also when what the source says
	// of it cannot be read.
	unreadable := &search.UnreadablePlotError{Err: &search.SourceContractError{Detail: "no jumps"}}
	endUnreadably := func(p *plotter) {
		runs := p.plot
		p.plot = func(ctx context.Context, id string) (search.RoutePlot, error) {
			if id == "plot-Maia" {
				return search.RoutePlot{}, unreadable
			}
			return runs(ctx, id)
		}
	}
	t.Run("has_ended_and_cannot_be_read", func(t *testing.T) {
		p, _ := begin(t)
		endUnreadably(p)
		r, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
		wantStill(t, r, err, "plot-Colonia")
		p.wantStarts(t, 2)
	})
	t.Run("was_seen_to_have_ended_and_cannot_be_read", func(t *testing.T) {
		p, _ := begin(t)
		endUnreadably(p)
		_, err := p.svc.CollectRoute(ctx, search.RoutePlotQuery{PlotID: "plot-Maia"})
		if cause := wantPlotError(t, err, "plot-Maia"); !isContract(cause) {
			t.Errorf("cause = %v, want a contract error", cause)
		}
		// It is off the record, so the next start does not ask after it.
		p.plot = func(_ context.Context, id string) (search.RoutePlot, error) {
			if id == "plot-Maia" {
				t.Error("the source was asked again after a plot that has ended")
			}
			return search.RoutePlot{State: search.PlotRunning}, nil
		}
		r, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
		wantStill(t, r, err, "plot-Colonia")
		p.wantStarts(t, 2)
	})
}

// TestSameRouteAgain is D5.
func TestSameRouteAgain(t *testing.T) {
	ctx := context.Background()
	p := newPlotter()
	for range 2 {
		r, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
		wantStill(t, r, err, "plot-Maia")
	}
	p.end("plot-Maia", foundPlot(maia))
	r, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
	if err != nil || r.Status != search.RouteComplete || r.PlotID != "plot-Maia" {
		t.Errorf("route %q of %q, error %v; want it complete", r.Status, r.PlotID, err)
	}
	p.wantStarts(t, 1)
}

// TestLostStart is D6.
func TestLostStart(t *testing.T) {
	ctx := context.Background()
	lostMaia := search.RouteBusyError{Reason: search.BusyLost, From: "Sol", To: "Maia"}
	// lose makes a call whose start gets no usable answer.
	lose := func(t *testing.T) *plotter {
		t.Helper()
		p := newPlotter()
		start := p.start
		p.start = func(context.Context, search.RouteRequest) (string, error) {
			return "", &search.RouteStartError{Problem: search.StartLost, Err: errors.New("cut")}
		}
		_, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
		wantStartProblem(t, err, search.StartLost)
		p.start = start
		return p
	}
	t.Run("the_same_request_starts", func(t *testing.T) {
		p := lose(t)
		r, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
		wantStill(t, r, err, "plot-Maia")
		p.wantStarts(t, 2)
	})
	t.Run("another_is_refused", func(t *testing.T) {
		p := lose(t)
		p.advance(5*time.Minute - time.Second)
		_, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
		wantBusy(t, err, lostMaia)
		p.wantStarts(t, 1)
	})
	t.Run("another_starts_after_five_minutes", func(t *testing.T) {
		p := lose(t)
		p.advance(5 * time.Minute)
		r, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
		wantStill(t, r, err, "plot-Colonia")
	})
	t.Run("a_refused_repeat_leaves_it_lost", func(t *testing.T) {
		p := lose(t)
		p.start = func(context.Context, search.RouteRequest) (string, error) {
			return "", &search.RouteStartError{Problem: search.StartRefused, Status: 429}
		}
		_, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
		wantStartProblem(t, err, search.StartRefused)
		_, err = p.svc.PlanRoute(ctx, routeTo("Colonia"))
		wantBusy(t, err, lostMaia)
	})
	for _, tc := range []struct {
		name string
		id   string
		err  error
	}{
		{"no_id", "", nil},
		{"an_id_with_a_slash", "a/b", nil},
		{"an_error_of_no_known_kind", "", errors.New("boom")},
		{"a_start_error_of_no_known_problem", "", &search.RouteStartError{}},
	} {
		t.Run(tc.name+"_counts_as_lost", func(t *testing.T) {
			p := newPlotter()
			p.start = func(context.Context, search.RouteRequest) (string, error) { return tc.id, tc.err }
			_, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
			var se *search.RouteStartError
			if !errors.As(err, &se) {
				t.Fatalf("error = %v, want a *RouteStartError", err)
			}
			_, err = p.svc.PlanRoute(ctx, routeTo("Colonia"))
			wantBusy(t, err, lostMaia)
			p.wantStarts(t, 1)
		})
	}
	t.Run("a_panic_counts_as_lost", func(t *testing.T) {
		p := newPlotter()
		p.start = func(context.Context, search.RouteRequest) (string, error) { panic("boom") }
		func() {
			defer func() { _ = recover() }()
			_, _ = p.svc.PlanRoute(ctx, routeTo("Maia"))
		}()
		_, err := p.svc.PlanRoute(ctx, routeTo("Colonia"))
		wantBusy(t, err, lostMaia)
	})
}

// TestStartThatHoldsNothingBack is D7.
func TestStartThatHoldsNothingBack(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  search.RouteStartError
	}{
		{"never_left", search.RouteStartError{Problem: search.StartNeverLeft}},
		{"refused", search.RouteStartError{Problem: search.StartRefused, Status: 400}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newPlotter()
			start := p.start
			p.start = func(context.Context, search.RouteRequest) (string, error) { return "", &tc.err }
			_, err := p.svc.PlanRoute(context.Background(), routeTo("Maia"))
			var se *search.RouteStartError
			if !errors.As(err, &se) || *se != tc.err {
				t.Fatalf("error = %v, want %v", err, &tc.err)
			}
			p.start = start
			r, err := p.svc.PlanRoute(context.Background(), routeTo("Colonia"))
			wantStill(t, r, err, "plot-Colonia")
		})
	}
	t.Run("the_time_ended_before_it", func(t *testing.T) {
		p := newPlotter()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
		wantStartProblem(t, err, search.StartNeverLeft)
		p.wantStarts(t, 0)
	})
}

// TestPlotCountsForTenMinutes is D8.
func TestPlotCountsForTenMinutes(t *testing.T) {
	ctx := context.Background()
	p := newPlotter()
	r, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
	wantStill(t, r, err, "plot-Maia")

	p.advance(10*time.Minute - time.Second)
	_, err = p.svc.PlanRoute(ctx, routeTo("Colonia"))
	wantBusy(t, err, search.RouteBusyError{Reason: search.BusyRunning, PlotID: "plot-Maia", From: "Sol", To: "Maia"})

	// Being told once more that it runs does not make it count again.
	p.advance(time.Second)
	r, err = p.svc.CollectRoute(ctx, search.RoutePlotQuery{PlotID: "plot-Maia"})
	wantStill(t, r, err, "plot-Maia")
	r, err = p.svc.PlanRoute(ctx, routeTo("Colonia"))
	wantStill(t, r, err, "plot-Colonia")
	p.wantStarts(t, 2)
}

// TestQuestionByID is D9.
func TestQuestionByID(t *testing.T) {
	t.Run("a_running_plot_holds_a_start_back", func(t *testing.T) {
		p := newPlotter()
		p.plot = func(context.Context, string) (search.RoutePlot, error) {
			return search.RoutePlot{State: search.PlotRunning, Request: requestTo(colonia)}, nil
		}
		r, err := p.svc.CollectRoute(t.Context(), search.RoutePlotQuery{PlotID: "abc"})
		wantStill(t, r, err, "abc")
		_, err = p.svc.PlanRoute(t.Context(), routeTo("Maia"))
		wantBusy(t, err, search.RouteBusyError{Reason: search.BusyRunning, PlotID: "abc", From: "Sol", To: "Colonia"})
		// The very route of that plot is not started again.
		r, err = p.svc.PlanRoute(t.Context(), routeTo("Colonia"))
		wantStill(t, r, err, "abc")
		p.wantStarts(t, 0)
	})
	t.Run("it_does_not_wait_for_a_start", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p := newPlotter()
			p.end("abc", foundPlot(maia))
			release := make(chan struct{})
			p.start = func(context.Context, search.RouteRequest) (string, error) { <-release; return "def", nil }
			var start sync.WaitGroup
			start.Go(func() { _, _ = p.svc.PlanRoute(t.Context(), routeTo("Colonia")) })
			synctest.Wait()
			// In a bubble a wait for the start would end the test as a deadlock.
			r, err := p.svc.CollectRoute(t.Context(), search.RoutePlotQuery{PlotID: "abc"})
			if err != nil || r.Status != search.RouteComplete {
				t.Errorf("status %q, error %v; want the route", r.Status, err)
			}
			close(release)
			start.Wait()
		})
	})
}

// TestAcceptedPlotIsKept is D10: whatever the source does after the start, the
// call ends with the id.
func TestAcceptedPlotIsKept(t *testing.T) {
	t.Run("only_running", func(t *testing.T) {
		p := newPlotter()
		r, err := p.svc.PlanRoute(t.Context(), routeTo("Maia"))
		wantStill(t, r, err, "plot-Maia")
		if r.From != sol || r.To != maia || r.MinJumps != 7 || r.Ship.MaxRange == 0 || r.Settings != requestTo(maia).Settings {
			t.Errorf("route = %+v, want what was asked", r)
		}
	})
	t.Run("no_answer", func(t *testing.T) {
		p := newPlotter()
		p.plot = func(context.Context, string) (search.RoutePlot, error) { return search.RoutePlot{}, noAnswer() }
		r, err := p.svc.PlanRoute(t.Context(), routeTo("Maia"))
		wantStill(t, r, err, "plot-Maia")
	})
	t.Run("no_answer_until_the_time_ends", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p := newPlotter()
			p.plot = func(ctx context.Context, _ string) (search.RoutePlot, error) {
				<-ctx.Done()
				return search.RoutePlot{}, ctx.Err()
			}
			ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
			defer cancel()
			r, err := p.svc.PlanRoute(ctx, routeTo("Maia"))
			wantStill(t, r, err, "plot-Maia")
			if ctx.Err() != nil {
				t.Error("the call answered after its time had ended")
			}
		})
	})
}

// TestWaitOnTheRealClock holds how long a call waits without WithWait: nearly
// the whole of a tool call's 45 s, and never past them.
func TestWaitOnTheRealClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlotter()
		svc := search.NewService(p, nil, search.WithWait(nil))
		ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
		defer cancel()
		began := time.Now()
		r, err := svc.PlanRoute(ctx, routeTo("Maia"))
		wantStill(t, r, err, "plot-Maia")
		if took := time.Since(began); took != 43*time.Second {
			t.Errorf("the call took %v, want 43s", took)
		}
		if _, questions := p.counts(); questions != 22 {
			t.Errorf("the source was asked %d times, want 22: at once and then every 2 s", questions)
		}
	})
}

// TestUnreadableAnswer is D11.
func TestUnreadableAnswer(t *testing.T) {
	for name, answer := range map[string]error{
		"not_readable": &search.SourceContractError{Source: "test", Detail: "not JSON"},
		"too_large":    &search.SourceUnavailableError{Source: "test", Err: errors.New("too large")},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPlotter()
			p.plot = func(context.Context, string) (search.RoutePlot, error) { return search.RoutePlot{}, answer }
			_, err := p.svc.PlanRoute(context.Background(), routeTo("Maia"))
			if cause := wantPlotError(t, err, "plot-Maia"); !errors.Is(cause, answer) {
				t.Errorf("cause = %v, want %v", cause, answer)
			}
		})
	}
}

// TestQuestionsAreBounded is D12.
func TestQuestionsAreBounded(t *testing.T) {
	p := newPlotter()
	r, err := p.svc.PlanRoute(context.Background(), routeTo("Maia"))
	wantStill(t, r, err, "plot-Maia")
	if _, questions := p.counts(); questions != 25 {
		t.Errorf("the source was asked %d times on a clock that does not wait, want 25", questions)
	}
}

// TestFinishedRouteIsChecked is D13.
func TestFinishedRouteIsChecked(t *testing.T) {
	plan := func(q search.RouteQuery, plot search.RoutePlot) (search.Route, error) {
		p := newPlotter()
		p.end("plot-Maia", plot)
		return p.svc.PlanRoute(context.Background(), q)
	}
	noStars := func(q *search.RouteQuery) { q.UseNeutronStars = ptr(false) }
	for _, tc := range []struct {
		name   string
		q      search.RouteQuery
		change func(*search.RoutePlot)
	}{
		{"ends_elsewhere", routeTo("Maia"), func(p *search.RoutePlot) { p.Stops[3].System = colonia }},
		{"starts_elsewhere", routeTo("Maia"), func(p *search.RoutePlot) { p.Stops[0].System = colonia }},
		{"no_stops", routeTo("Maia"), func(p *search.RoutePlot) { p.Stops = nil }},
		{"another_optimal_mass", routeTo("Maia"), func(p *search.RoutePlot) { p.Request.Figures.OptimalMass *= 1.01 }},
		{"neutron_stars_not_asked_for", routeTo("Maia", noStars), func(p *search.RoutePlot) { p.Stops[2].Supercharge = false }},
		{"boosted_jump_without_neutron_stars", routeTo("Maia", noStars), func(p *search.RoutePlot) { p.Request.Settings.UseNeutronStars = false }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := plan(tc.q, foundPlot(maia, tc.change))
			if cause := wantPlotError(t, err, "plot-Maia"); !isContract(cause) {
				t.Errorf("cause = %v, want a *SourceContractError", cause)
			}
			if !reflect.DeepEqual(r, search.Route{}) {
				t.Errorf("a refused route was given: %+v", r)
			}
		})
	}
	t.Run("rounded_echo_passes", func(t *testing.T) {
		r, err := plan(routeTo("Maia"), foundPlot(maia, func(p *search.RoutePlot) { p.Request.Figures.OptimalMass *= 1 + 1e-7 }))
		if err != nil || r.Status != search.RouteComplete {
			t.Errorf("status %q, error %v; want the route", r.Status, err)
		}
	})
	t.Run("without_neutron_stars_passes", func(t *testing.T) {
		// A neutron star at the destination boosts no jump of the route.
		r, err := plan(routeTo("Maia", noStars), foundPlot(maia, func(p *search.RoutePlot) {
			p.Request.Settings.UseNeutronStars = false
			p.Stops[2].Supercharge, p.Stops[3].Supercharge = false, true
		}))
		if err != nil || r.BoostedJumps != 0 || r.Stops[3].Supercharge {
			t.Errorf("%d boosted jumps, error %v; want a route with none", r.BoostedJumps, err)
		}
	})
}

// TestEchoIsComparedWhole holds that every setting, figure and system of a
// request is compared with its echo: a field added to one of the structs and
// not compared fails here.
func TestEchoIsComparedWhole(t *testing.T) {
	paths := [][]string{{"From", "ID"}, {"To", "ID"}}
	for _, part := range []string{"Settings", "Figures"} {
		f, _ := reflect.TypeFor[search.RouteRequest]().FieldByName(part)
		for i := range f.Type.NumField() {
			paths = append(paths, []string{part, f.Type.Field(i).Name})
		}
	}
	for _, path := range paths {
		t.Run(strings.Join(path, "."), func(t *testing.T) {
			p := newPlotter()
			p.end("plot-Maia", foundPlot(maia, func(p *search.RoutePlot) {
				v := reflect.ValueOf(&p.Request).Elem().FieldByName(path[0]).FieldByName(path[1])
				switch v.Kind() {
				case reflect.Bool:
					v.SetBool(!v.Bool())
				case reflect.Int:
					v.SetInt(v.Int() + 1)
				case reflect.Uint64:
					v.SetUint(v.Uint() + 1)
				case reflect.Float64:
					v.SetFloat(v.Float() * 1.0001)
				case reflect.String:
					v.SetString(v.String() + "x")
				default:
					t.Fatalf("a field of kind %v", v.Kind())
				}
			}))
			_, err := p.svc.PlanRoute(context.Background(), routeTo("Maia"))
			if cause := wantPlotError(t, err, "plot-Maia"); !isContract(cause) {
				t.Errorf("cause = %v, want a *SourceContractError", cause)
			}
		})
	}
}

// TestPlotWithoutARoute is D14.
func TestPlotWithoutARoute(t *testing.T) {
	ctx := context.Background()
	p := newPlotter()
	p.end("plot-Maia", foundPlot(maia, func(p *search.RoutePlot) {
		p.State, p.Reason = search.PlotNoRoute, strings.Repeat("é", 300)
	}))
	check := func(r search.Route, err error) {
		t.Helper()
		var nr *search.NoRouteError
		if cause := wantPlotError(t, err, "plot-Maia"); !errors.As(cause, &nr) {
			t.Fatalf("cause = %v, want a *NoRouteError", cause)
		}
		if want := (search.NoRouteError{From: "Sol", To: "Maia", Reason: strings.Repeat("é", search.MaxRouteReasonChars)}); *nr != want {
			t.Errorf("no route = %+v, want %+v", *nr, want)
		}
		if !reflect.DeepEqual(r, search.Route{}) {
			t.Errorf("a plot without a route gave %+v", r)
		}
	}
	check(p.svc.PlanRoute(ctx, routeTo("Maia")))
	check(p.svc.CollectRoute(ctx, search.RoutePlotQuery{PlotID: "plot-Maia"}))
}

// TestRouteMinJumps is D15. The ship's range with a full tank, 52.86 ly, would
// give 8 jumps to Maia, which a route can beat.
func TestRouteMinJumps(t *testing.T) {
	for _, tc := range []struct {
		to    string
		cargo int
		want  int
	}{{"Colonia", 64, 398}, {"Colonia", 0, 353}, {"Maia", 64, 7}} {
		t.Run(fmt.Sprintf("%s_%dt", tc.to, tc.cargo), func(t *testing.T) {
			r, err := newPlotter().svc.PlanRoute(context.Background(),
				routeTo(tc.to, func(q *search.RouteQuery) { q.Figures.Cargo = &tc.cargo }))
			if err != nil || r.MinJumps != tc.want {
				t.Errorf("min jumps = %d, error %v; want %d", r.MinJumps, err, tc.want)
			}
		})
	}
}

// TestRouteThatStartsNothing is D16, with the other refusals before a start.
func TestRouteThatStartsNothing(t *testing.T) {
	for _, tc := range []struct {
		name string
		q    search.RouteQuery
		want error
	}{
		{"same_system", routeTo("SOL"), &search.SameSystemError{Name: "Sol"}},
		{"least_fuel_is_the_tank", routeTo("Maia", func(q *search.RouteQuery) { q.MinFuelLeft = 32 }),
			&search.MinFuelError{MinFuelLeft: 32, MainTank: 32}},
		{"unknown_destination", routeTo("Maya"), &search.UnknownSystemError{Field: "To", Name: "Maya", Candidates: []string{"Sol"}}},
		{"unknown_start", routeTo("Maia", func(q *search.RouteQuery) { q.From = "Soll" }),
			&search.UnknownSystemError{Field: "From", Name: "Soll", Candidates: []string{"Sol"}}},
		{"incomplete_ship", routeTo("Maia", func(q *search.RouteQuery) { q.Figures.MainTank = nil }),
			&search.RouteShipError{Faults: missing(search.ReasonNoShipRead, search.FigureMainTank)}},
		{"invalid_query", routeTo("Maia", func(q *search.RouteQuery) { q.UseNeutronStars = nil }),
			&search.InvalidQueryError{Field: "UseNeutronStars", Problem: search.ProblemMissing}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newPlotter()
			_, err := p.svc.PlanRoute(context.Background(), tc.q)
			if !reflect.DeepEqual(err, tc.want) {
				t.Errorf("error = %#v, want %#v", err, tc.want)
			}
			if starts, questions := p.counts(); starts != 0 || questions != 0 {
				t.Errorf("%d starts and %d questions reached the source", starts, questions)
			}
		})
	}
}

// TestRouteCounts holds the counts of a route that began supercharged, whose
// start is not marked, and of one with injections.
func TestRouteCounts(t *testing.T) {
	p := newPlotter()
	p.end("plot-Maia", foundPlot(maia, func(p *search.RoutePlot) {
		p.Request.Settings.AlreadySupercharged = true
		p.Request.Settings.Injections, p.Request.Settings.InjectionGrade = search.InjectionsAlways, search.GradeBasic
		p.Stops[1].Inject = true
		last := &p.Stops[3]
		last.Refuel, last.Supercharge, last.Inject = true, true, true
	}))
	r, err := p.svc.PlanRoute(context.Background(), routeTo("Maia", func(q *search.RouteQuery) {
		q.AlreadySupercharged, q.Injections = true, search.InjectionsAlways
	}))
	if err != nil {
		t.Fatal(err)
	}
	if r.Jumps != 3 || r.BoostedJumps != 2 || r.InjectedJumps != 1 || r.RefuelStops != 1 {
		t.Errorf("%d jumps, %d boosted, %d injected, %d refuel stops; want 3, 2, 1 and 1", r.Jumps, r.BoostedJumps, r.InjectedJumps, r.RefuelStops)
	}
	if last := r.Stops[3]; last.Refuel || last.Supercharge || last.Inject {
		t.Errorf("the destination says what to do before a next jump: %+v", last)
	}
}

func TestRoutePages(t *testing.T) {
	p := newPlotter()
	p.end("abc", foundPlot(maia))
	for _, tc := range []struct {
		limit, page int
		want        []int
	}{{2, 0, []int{0, 1}}, {3, 1, []int{3}}, {4, 1, nil}, {1, math.MaxInt, nil}} {
		t.Run(fmt.Sprintf("limit_%d_page_%d", tc.limit, tc.page), func(t *testing.T) {
			r, err := p.svc.CollectRoute(context.Background(), search.RoutePlotQuery{PlotID: "abc", Limit: tc.limit, Page: tc.page})
			if err != nil {
				t.Fatal(err)
			}
			var got []int
			for _, s := range r.Stops {
				got = append(got, s.Jump)
			}
			if !slices.Equal(got, tc.want) || r.StopsTotal != 4 || r.Jumps != 3 || r.Limit != tc.limit || r.Page != tc.page {
				t.Errorf("stops %v of %d, %d jumps, limit %d, page %d; want stops %v", got, r.StopsTotal, r.Jumps, r.Limit, r.Page, tc.want)
			}
		})
	}
}

func TestRouteQueryNormalize(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		n, err := routeTo(" Maia ").Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if n.To != "Maia" || n.Injections != search.InjectionsNone || n.InjectionGrade != "" || n.Style != search.StyleBeam || n.Limit != 25 {
			t.Errorf("normalised to %+v", n)
		}
		n, err = routeTo("Maia", func(q *search.RouteQuery) { q.Injections = search.InjectionsWhenRequired }).Normalize()
		if err != nil || n.InjectionGrade != search.GradeBasic {
			t.Errorf("grade %q, error %v; want basic", n.InjectionGrade, err)
		}
	})
	for _, tc := range []struct {
		name   string
		change func(*search.RouteQuery)
		want   search.InvalidQueryError
	}{
		{"no_word_on_neutron_stars", func(q *search.RouteQuery) { q.UseNeutronStars = nil },
			search.InvalidQueryError{Field: "UseNeutronStars", Problem: search.ProblemMissing}},
		{"no_start", func(q *search.RouteQuery) { q.From = " " },
			search.InvalidQueryError{Field: "From", Problem: search.ProblemMissing, Value: " "}},
		{"no_destination", func(q *search.RouteQuery) { q.To = "" },
			search.InvalidQueryError{Field: "To", Problem: search.ProblemMissing}},
		{"negative_least_fuel", func(q *search.RouteQuery) { q.MinFuelLeft = -1 },
			search.InvalidQueryError{Field: "MinFuelLeft", Problem: search.ProblemNegative, Value: "-1"}},
		{"unknown_injections", func(q *search.RouteQuery) { q.Injections = "often" },
			search.InvalidQueryError{Field: "Injections", Problem: search.ProblemNotInSet, Value: "often"}},
		{"unknown_grade", func(q *search.RouteQuery) { q.InjectionGrade = "best" },
			search.InvalidQueryError{Field: "InjectionGrade", Problem: search.ProblemNotInSet, Value: "best"}},
		{"unknown_style", func(q *search.RouteQuery) { q.Style = "fast" },
			search.InvalidQueryError{Field: "Style", Problem: search.ProblemNotInSet, Value: "fast"}},
		{"grade_without_injections", func(q *search.RouteQuery) { q.InjectionGrade = search.GradePremium },
			search.InvalidQueryError{Field: "InjectionGrade", Problem: search.ProblemNeedsOther, Value: "premium", Other: "Injections"}},
		{"supercharged_without_neutron_stars", func(q *search.RouteQuery) { q.AlreadySupercharged, q.UseNeutronStars = true, ptr(false) },
			search.InvalidQueryError{Field: "AlreadySupercharged", Problem: search.ProblemNeedsOther, Value: "true", Other: "UseNeutronStars"}},
		{"limit", func(q *search.RouteQuery) { q.Limit = 101 },
			search.InvalidQueryError{Field: "Limit", Problem: search.ProblemAboveMax, Value: "101"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := routeTo("Maia", tc.change).Normalize()
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) || *iq != tc.want {
				t.Errorf("error = %v, want %v", err, &tc.want)
			}
		})
	}
	t.Run("typed_figures", func(t *testing.T) {
		_, err := routeTo("Maia", func(q *search.RouteQuery) { q.Figures.JumpRange = ptr(60.0) }).Normalize()
		if faults := faultsOf(t, err); len(faults) != 1 || faults[0].Kind != search.ShipFaultRangeAndOptimalMass {
			t.Errorf("faults = %+v, want a range beside an optimal mass", faults)
		}
	})
}

func TestRoutePlotQueryNormalize(t *testing.T) {
	for _, tc := range []struct {
		name string
		q    search.RoutePlotQuery
		want search.InvalidQueryError
	}{
		{"blank", search.RoutePlotQuery{PlotID: " "}, search.InvalidQueryError{Field: "PlotID", Problem: search.ProblemMissing, Value: " "}},
		{"slash", search.RoutePlotQuery{PlotID: "a/b"}, search.InvalidQueryError{Field: "PlotID", Problem: search.ProblemNotAnID, Value: "a/b"}},
		{"page", search.RoutePlotQuery{PlotID: "a", Page: -1}, search.InvalidQueryError{Field: "Page", Problem: search.ProblemNegative, Value: "-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newPlotter()
			_, err := p.svc.CollectRoute(context.Background(), tc.q)
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) || *iq != tc.want {
				t.Errorf("error = %v, want %v", err, &tc.want)
			}
			if _, questions := p.counts(); questions != 0 {
				t.Errorf("the source was asked %d times", questions)
			}
		})
	}
}

func TestValidPlotID(t *testing.T) {
	for id, want := range map[string]bool{
		"79EF0238-0176-11F2-82EF-F54799A3D316": true, "a_b": true, strings.Repeat("a", 100): true,
		"": false, strings.Repeat("a", 101): false, "a/b": false, "a?b": false, "a b": false, "a.b": false, "é": false,
	} {
		if got := search.ValidPlotID(id); got != want {
			t.Errorf("ValidPlotID(%q) = %t, want %t", id, got, want)
		}
	}
}

// TestRouteClosedSets holds that each list has every value once, and is a new
// slice at each call.
func TestRouteClosedSets(t *testing.T) {
	checkSet(t, search.AllRouteStyles, 6)
	checkSet(t, search.AllFSDInjections, 3)
	checkSet(t, search.AllInjectionGrades, 3)
	checkSet(t, search.AllRoutePlotStates, 4)
	checkSet(t, search.AllRouteStatuses, 2)
	checkSet(t, search.AllRouteStartProblems, 3)
	checkSet(t, search.AllRouteBusyReasons, 3)
}

func checkSet[T ~string](t *testing.T, all func() []T, size int) {
	t.Helper()
	set := all()
	if len(set) != size {
		t.Errorf("%T holds %d values, want %d", set, len(set), size)
	}
	for i, v := range set {
		if v == "" || slices.Index(set, v) != i {
			t.Errorf("%T holds %q twice, or an empty value", set, v)
		}
	}
	set[0] = "changed"
	if all()[0] == "changed" {
		t.Errorf("%T is not a new slice at each call", set)
	}
}

// TestRouteErrorTexts holds that no text of a route's errors, which can reach
// a log, has a system, a figure or a plot's id in it.
func TestRouteErrorTexts(t *testing.T) {
	cause := errors.New("the cause")
	for _, tc := range []struct {
		err   error
		text  string
		cause error
	}{
		{&search.MinFuelError{MinFuelLeft: 777, MainTank: 777}, "least fuel", nil},
		{&search.SameSystemError{Name: "Secret"}, "same system", nil},
		{&search.RouteStartError{Problem: search.StartRefused, Status: 429, Err: cause}, "refused with HTTP status 429: the cause", cause},
		{&search.RouteStartError{Problem: search.StartLost}, "lost", nil},
		{&search.RouteBusyError{Reason: search.BusyRunning, PlotID: "Secret", From: "Secret", To: "Secret"}, "running", nil},
		{&search.PlotError{PlotID: "Secret", Err: cause}, "the cause", cause},
		{&search.PlotError{PlotID: "Secret", Err: search.ErrNoSuchPlot}, "no such plot", search.ErrNoSuchPlot},
		{&search.UnreadablePlotError{Err: cause}, "has ended, and its answer cannot be read: the cause", cause},
		{&search.NoRouteError{From: "Secret", To: "Secret", Reason: "Secret"}, "no route", nil},
	} {
		text := tc.err.Error()
		if !strings.Contains(text, tc.text) {
			t.Errorf("%T: %q does not hold %q", tc.err, text, tc.text)
		}
		if strings.Contains(text, "Secret") || strings.Contains(text, "777") {
			t.Errorf("%T: %q holds a value", tc.err, text)
		}
		if tc.cause != nil && !errors.Is(tc.err, tc.cause) {
			t.Errorf("%T does not wrap its cause", tc.err)
		}
	}
}
