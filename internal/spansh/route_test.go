package spansh

import (
	"context"
	"errors"
	"maps"
	"math"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// recordedPlot is the id of the plot of the recorded set, and plotPath the
// path that asks after it.
const (
	recordedPlot = "79EF0238-0176-11F2-82EF-F54799A3D316"
	plotPath     = plotResultsPath + recordedPlot
	goldenRoute  = "requests/routes/sol_to_maia.json"
)

// solToMaia is the request of the recorded plot: with neutron stars, for a
// made-up ship of 400 t, refuelling at every star that can be scooped from.
func solToMaia() search.RouteRequest {
	return search.RouteRequest{
		From: search.System{ID: 10477373803, Name: "Sol"},
		To:   search.System{ID: 8216113749, Name: "Maia", X: -81.78125, Y: -149.4375, Z: -343.375},
		Settings: search.RouteSettings{
			UseNeutronStars: true, RefuelEveryScoopable: true,
			Injections: search.InjectionsNone, Style: search.StyleBeam,
		},
		Figures: search.RouteFigures{
			UnladenMass: 400, MainTank: 32, OptimalMass: 1821.25, MaxFuelPerJump: 5.2,
			FuelPower: 2.45, FuelMultiplier: 0.013, BoosterBonus: 10.5, NeutronFactor: 4, Cargo: 64,
		},
	}
}

// answerStart replaces the answers to the start of the recorded plot.
func (r replay) answerStart(t *testing.T, answers ...spanshtest.Answer) {
	t.Helper()
	r.srv.Handle(spanshtest.Route{Method: "POST", Path: routeStartPath, Form: goldenRoute, Answers: answers})
}

// asked returns what the adapter gives for the recorded plot when Spansh
// answers with the recorded file name.
func (r replay) asked(t *testing.T, name string) (search.RoutePlot, error) {
	t.Helper()
	r.answerGet(t, plotPath, "", file(200, "route_plots/"+name+".json"))
	return r.client.RoutePlot(context.Background(), recordedPlot)
}

// collected returns the route search.Service gives for the recorded plot when
// Spansh answers with the recorded file name.
func (r replay) collected(t *testing.T, name string) (search.Route, error) {
	t.Helper()
	r.answerGet(t, plotPath, "", file(200, "route_plots/"+name+".json"))
	svc := search.NewService(r.client, nil, search.WithWait(instantClock{}.Sleep))
	return svc.CollectRoute(context.Background(), search.RoutePlotQuery{PlotID: recordedPlot})
}

// asStart returns err as a *search.RouteStartError, or fails the test.
func asStart(t *testing.T, err error) *search.RouteStartError {
	t.Helper()
	start, ok := err.(*search.RouteStartError)
	if !ok {
		t.Fatalf("error = %v (%T), want a *search.RouteStartError", err, err)
	}
	if isContract(err) {
		t.Errorf("error %v is a contract error", err)
	}
	return start
}

// TestRouteStartSendsTheGoldenForm checks that the start of the recorded plot
// is the golden form, the only one the replay server accepts, and that it is
// sent once.
func TestRouteStartSendsTheGoldenForm(t *testing.T) {
	r := newReplay(t)
	id, err := r.client.StartRoute(context.Background(), solToMaia())
	if err != nil {
		t.Fatalf("StartRoute: %v", err)
	}
	if id != recordedPlot {
		t.Errorf("id = %q, want %q", id, recordedPlot)
	}
	if n := r.srv.Requests(); n != 1 {
		t.Errorf("%d requests sent, want 1", n)
	}
}

// TestRouteSettingsChangeTheirOwnFields checks that a setting away from that
// of the recorded plot changes its own fields of the form and no other.
func TestRouteSettingsChangeTheirOwnFields(t *testing.T) {
	inject := func(use search.FSDInjections, grade search.InjectionGrade) func(*search.RouteSettings) {
		return func(s *search.RouteSettings) { s.Injections, s.InjectionGrade = use, grade }
	}
	style := func(to search.RouteStyle) func(*search.RouteSettings) {
		return func(s *search.RouteSettings) { s.Style = to }
	}
	cases := map[string]struct {
		change func(*search.RouteSettings)
		want   map[string]string
	}{
		"no_neutron_stars":           {func(s *search.RouteSettings) { s.UseNeutronStars = false }, map[string]string{"use_supercharge": "0"}},
		"injections_always_standard": {inject(search.InjectionsAlways, search.GradeStandard), map[string]string{"use_injections": "1", "injection_multiplier": "1.5"}},
		// Premium has the strength that is sent without injections.
		"injections_always_premium":       {inject(search.InjectionsAlways, search.GradePremium), map[string]string{"use_injections": "1"}},
		"injections_when_required_basic":  {inject(search.InjectionsWhenRequired, search.GradeBasic), map[string]string{"use_injections_when_required": "1", "injection_multiplier": "1.25"}},
		"fuel_to_keep":                    {func(s *search.RouteSettings) { s.MinFuelLeft = 5 }, map[string]string{"reserve_size": "5"}},
		"supercharged_already":            {func(s *search.RouteSettings) { s.AlreadySupercharged = true }, map[string]string{"is_supercharged": "1"}},
		"secondary_stars_ignored":         {func(s *search.RouteSettings) { s.IgnoreSecondaryStars = true }, map[string]string{"exclude_secondary": "1"}},
		"only_the_refuel_stops_it_needs":  {func(s *search.RouteSettings) { s.RefuelEveryScoopable = false }, map[string]string{"refuel_every_scoopable": "0"}},
		"style_fuel":                      {style(search.StyleFuel), map[string]string{"algorithm": "fuel"}},
		"style_fuel_jumps":                {style(search.StyleFuelJumps), map[string]string{"algorithm": "fuel_jumps"}},
		"style_guided":                    {style(search.StyleGuided), map[string]string{"algorithm": "guided"}},
		"style_optimistic":                {style(search.StyleOptimistic), map[string]string{"algorithm": "optimistic"}},
		"style_pessimistic":               {style(search.StylePessimistic), map[string]string{"algorithm": "pessimistic"}},
		"nothing_changed_changes_nothing": {func(*search.RouteSettings) {}, map[string]string{}},
	}
	base, err := routeForm(solToMaia())
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			req := solToMaia()
			c.change(&req.Settings)
			form, err := routeForm(req)
			if err != nil {
				t.Fatal(err)
			}
			if got := changedFields(base, form); !maps.Equal(got, c.want) {
				t.Errorf("changed %v, want %v", got, c.want)
			}
		})
	}
}

// changedFields returns the fields of form whose text is not that of base. A
// field only one of the two has is among them.
func changedFields(base, form url.Values) map[string]string {
	out := map[string]string{}
	for field := range form {
		if !slices.Equal(form[field], base[field]) {
			out[field] = form.Get(field)
		}
	}
	for field := range base {
		if !form.Has(field) {
			out[field] = "(missing)"
		}
	}
	return out
}

// TestRouteStartThatIsNotMapped checks that a value of no closed set sends
// nothing.
func TestRouteStartThatIsNotMapped(t *testing.T) {
	for name, change := range map[string]func(*search.RouteSettings){
		"style": func(s *search.RouteSettings) { s.Style = "scenic" },
		"grade": func(s *search.RouteSettings) { s.Injections = search.InjectionsAlways },
	} {
		t.Run(name, func(t *testing.T) {
			r := newReplay(t)
			req := solToMaia()
			change(&req.Settings)
			_, err := r.client.StartRoute(context.Background(), req)
			if start := asStart(t, err); start.Problem != search.StartNeverLeft {
				t.Errorf("problem = %q, want %q", start.Problem, search.StartNeverLeft)
			}
			if n := r.srv.Requests(); n != 0 {
				t.Errorf("%d requests sent, want none", n)
			}
		})
	}
}

// TestRouteStartFailures checks what each failed start is taken for, and that
// none is sent twice.
func TestRouteStartFailures(t *testing.T) {
	cases := map[string]struct {
		answer spanshtest.Answer
		want   search.RouteStartProblem
		status int
		later  bool
	}{
		"400":                  {spanshtest.Answer{Status: 400}, search.StartRefused, 400, false},
		"429":                  {spanshtest.Answer{Status: 429}, search.StartRefused, 429, true},
		"503":                  {spanshtest.Answer{Status: 503}, search.StartLost, 0, false},
		"no_job":               {file(202, "route_starts/without_job.json"), search.StartLost, 0, false},
		"a_job_with_a_slash":   {file(202, "route_starts/job_with_slash.json"), search.StartLost, 0, false},
		"an_answer_of_no_body": {spanshtest.Answer{Status: 202}, search.StartLost, 0, false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newReplay(t)
			r.answerStart(t, c.answer)
			id, err := r.client.StartRoute(context.Background(), solToMaia())
			start := asStart(t, err)
			if id != "" || start.Problem != c.want || start.Status != c.status {
				t.Errorf("id %q, problem %q, status %d; want none, %q and %d", id, start.Problem, start.Status, c.want, c.status)
			}
			if start.RetryLater != c.later {
				t.Errorf("RetryLater = %t, want %t", start.RetryLater, c.later)
			}
			if n := r.srv.Requests(); n != 1 {
				t.Errorf("%d requests sent, want 1", n)
			}
		})
	}
	t.Run("nothing_listens", func(t *testing.T) {
		r := newReplay(t)
		r.srv.Close()
		_, err := r.client.StartRoute(context.Background(), solToMaia())
		if start := asStart(t, err); start.Problem != search.StartNeverLeft {
			t.Errorf("problem = %q, want %q", start.Problem, search.StartNeverLeft)
		}
	})
}

func TestRoutePlotRuns(t *testing.T) {
	for _, name := range []string{"unstarted", "started"} {
		t.Run(name, func(t *testing.T) {
			p, err := newReplay(t).asked(t, name)
			if err != nil {
				t.Fatal(err)
			}
			if p.State != search.PlotRunning || p.Stops != nil {
				t.Errorf("state %q with %d stops, want %q and none", p.State, len(p.Stops), search.PlotRunning)
			}
			if p.Request.From.Name != "Sol" || p.Request.To.Name != "Maia" {
				t.Errorf("the echo leads from %q to %q", p.Request.From.Name, p.Request.To.Name)
			}
		})
	}
	t.Run("an_echo_that_cannot_be_read", func(t *testing.T) {
		p, err := decodeRoutePlot([]byte(`{"state":"started","parameters":{"cargo":"much"}}`))
		if want := (search.RoutePlot{State: search.PlotRunning}); err != nil || !reflect.DeepEqual(p, want) {
			t.Errorf("%+v, %v; want %+v", p, err, want)
		}
	})
}

// TestFinishedRoutePlot reads the recorded route through the adapter: its
// echo is the request that was sent, and its stops are Spansh's.
func TestFinishedRoutePlot(t *testing.T) {
	p, err := newReplay(t).asked(t, "finished")
	if err != nil {
		t.Fatal(err)
	}
	want := solToMaia()
	if off := math.Abs(p.Request.Figures.UnladenMass - want.Figures.UnladenMass); off > 1e-9 {
		t.Errorf("unladen mass = %v, want 400", p.Request.Figures.UnladenMass)
	}
	p.Request.Figures.UnladenMass = want.Figures.UnladenMass
	if p.Request != want {
		t.Errorf("echo\n%+v\nwant\n%+v", p.Request, want)
	}
	if len(p.Stops) != 8 {
		t.Fatalf("%d stops, want 8", len(p.Stops))
	}
	for i, want := range map[int]search.RouteStop{
		0: {System: search.System{ID: 10477373803, Name: "Sol"}, FuelLeft: 32, ToDestinationLY: 383.309444030293, Scoopable: ptr(false)},
		6: {
			System: search.System{ID: 194584241316, Name: "98 k Tauri", X: -11.6875, Y: -50.96875, Z: -279.53125},
			JumpLY: 45.3673477172852, FuelUsed: 3.44935631752014, FuelLeft: 32, ToDestinationLY: 136.694012047666,
			Scoopable: ptr(true), Refuel: true, Supercharge: true,
		},
	} {
		if !reflect.DeepEqual(p.Stops[i], want) {
			t.Errorf("stop %d\n%+v\nwant\n%+v", i, p.Stops[i], want)
		}
	}
}

// TestFinishedRouteIsCounted asks search.Service for the recorded route, with
// its ends echoed whole and as their ids alone.
func TestFinishedRouteIsCounted(t *testing.T) {
	for _, name := range []string{"finished", "finished_ends_as_ids"} {
		t.Run(name, func(t *testing.T) {
			route, err := newReplay(t).collected(t, name)
			if err != nil {
				t.Fatal(err)
			}
			if route.Status != search.RouteComplete || route.Jumps != 7 || route.BoostedJumps != 1 || route.RefuelStops != 3 || route.InjectedJumps != 0 {
				t.Errorf("%s: %d jumps, %d boosted, %d injected, %d refuel stops; want complete, 7, 1, 0 and 3",
					route.Status, route.Jumps, route.BoostedJumps, route.InjectedJumps, route.RefuelStops)
			}
			if math.Abs(route.FuelUsed-25.85) > 0.005 {
				t.Errorf("fuel used = %v, want 25.85", route.FuelUsed)
			}
			if route.From.Name != "Sol" || route.To.Name != "Maia" {
				t.Errorf("from %q to %q, want Sol and Maia", route.From.Name, route.To.Name)
			}
			if want := time.Date(2026, 12, 26, 21, 51, 52, 0, time.UTC); !route.PlottedAt.Equal(want) {
				t.Errorf("plotted at %v, want %v", route.PlottedAt, want)
			}
		})
	}
}

// TestSuperchargedStartIsCounted checks that the first jump of a route that
// began supercharged is a boosted one, though Spansh does not mark it.
func TestSuperchargedStartIsCounted(t *testing.T) {
	route, err := newReplay(t).collected(t, "finished_supercharged")
	if err != nil {
		t.Fatal(err)
	}
	if route.BoostedJumps != 2 || !route.Settings.AlreadySupercharged {
		t.Errorf("%d boosted jumps, supercharged %t; want 2 and true", route.BoostedJumps, route.Settings.AlreadySupercharged)
	}
}

// TestPlotWithoutRoute checks that nothing of a partial route is given, of
// the adapter and of search.Service.
func TestPlotWithoutRoute(t *testing.T) {
	const reason = "Could not generate route, closest found returned"
	r := newReplay(t)
	p, err := r.asked(t, "no_route")
	if err != nil {
		t.Fatal(err)
	}
	if p.State != search.PlotNoRoute || p.Reason != reason {
		t.Errorf("state %q with the reason %q, want %q and %q", p.State, p.Reason, search.PlotNoRoute, reason)
	}
	if p.Stops != nil || !p.EndedAt.IsZero() {
		t.Errorf("%d stops, ended at %v; want neither", len(p.Stops), p.EndedAt)
	}

	route, err := r.collected(t, "no_route")
	plot, ok := err.(*search.PlotError)
	if !ok {
		t.Fatalf("error = %v (%T), want a *search.PlotError", err, err)
	}
	if want := (&search.NoRouteError{From: "Sol", To: "Maia", Reason: reason}); !reflect.DeepEqual(plot.Err, want) {
		t.Errorf("error = %+v, want %+v", plot.Err, want)
	}
	if !reflect.DeepEqual(route, search.Route{}) {
		t.Errorf("a route came with the error: %+v", route)
	}

	t.Run("jumps_that_cannot_be_read", func(t *testing.T) {
		p, err := decodeRoutePlot([]byte(`{"state":"completed","result":{"incomplete":true,"reason":null,"jumps":"none"}}`))
		if want := (search.RoutePlot{State: search.PlotNoRoute}); err != nil || !reflect.DeepEqual(p, want) {
			t.Errorf("%+v, %v; want %+v", p, err, want)
		}
	})
}

func TestUnknownPlot(t *testing.T) {
	r := newReplay(t)
	r.answerGet(t, plotPath, "", spanshtest.Answer{Status: 404})
	p, err := r.client.RoutePlot(context.Background(), recordedPlot)
	if want := (search.RoutePlot{State: search.PlotNotKnown}); err != nil || !reflect.DeepEqual(p, want) {
		t.Errorf("%+v, %v; want %+v and no error", p, err, want)
	}
}

func TestQuestionAfterPlotFails(t *testing.T) {
	for name, c := range map[string]struct {
		status   int
		contract bool
	}{"503": {503, false}, "429": {429, false}, "400": {400, true}} {
		t.Run(name, func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, plotPath, "", spanshtest.Answer{Status: c.status})
			_, err := r.client.RoutePlot(context.Background(), recordedPlot)
			if c.contract {
				asContract(t, err)
			} else if !asUnavailable(t, err).RetryLater {
				t.Errorf("error %v does not say to try later", err)
			}
		})
	}
}

// TestPlotAnswerTooLarge checks that an answer over the size cap says that the
// plot has ended, and that asking again will not help.
func TestPlotAnswerTooLarge(t *testing.T) {
	r := newReplay(t)
	r.answerGet(t, plotPath, "", file(200, "route_plots/finished.json"))
	http := upstream.New(upstream.Options{UserAgent: "elite-mcp-test", Clock: instantClock{}, MaxBodyBytes: 64})
	p, err := New(http, r.srv.URL()+"/").RoutePlot(context.Background(), recordedPlot)
	if asUnavailable(t, err).RetryLater {
		t.Errorf("error %v says to try later", err)
	}
	wantEnded(t, err, true)
	if !reflect.DeepEqual(p, search.RoutePlot{}) {
		t.Errorf("%+v returned with the error", p)
	}
}

// wantEnded checks whether err says that the plot asked after has ended.
func wantEnded(t *testing.T, err error, want bool) {
	t.Helper()
	var ended *search.UnreadablePlotError
	if got := errors.As(err, &ended); got != want {
		t.Errorf("error %v says that the plot has ended: %t, want %t", err, got, want)
	}
}

// TestBrokenPlotAnswers checks that an answer that cannot be read whole is a
// contract error with nothing beside it, and says that the plot has ended
// exactly when the answer does.
func TestBrokenPlotAnswers(t *testing.T) {
	for file, detail := range map[string]string{
		"finished_without_jumps":     "jumps",
		"finished_jump_without_name": "jumps",
		"unknown_state":              `"paused"`,
	} {
		t.Run(file, func(t *testing.T) {
			p, err := newReplay(t).asked(t, file)
			wantDetail(t, asContract(t, err), detail)
			wantEnded(t, err, file != "unknown_state")
			if !reflect.DeepEqual(p, search.RoutePlot{}) {
				t.Errorf("%+v returned with the error", p)
			}
		})
	}

	// Each case breaks one thing of the recorded answer, and the error says
	// which.
	recorded := string(readFile(t, "responses/route_plots/finished.json"))
	type edits = [][2]string
	for name, c := range map[string]struct {
		edits edits
		why   string
	}{
		"no_state":                       {edits{{`"state": "completed",`, ``}}, `the state ""`},
		"no_result":                      {edits{{`"result": {`, `"other": {`}}, "no result"},
		"a_result_of_another_shape":      {edits{{`"result": {`, `"result": 1, "other": {`}}, "result of a route plot does not decode"},
		"no_parameters":                  {edits{{`"parameters": {`, `"other": {`}}, "parameters of a finished route plot cannot be read"},
		"parameters_of_another_shape":    {edits{{`"parameters": {`, `"parameters": 1, "other": {`}}, "parameters of a finished route plot cannot be read"},
		"a_setting_missing":              {edits{{`"use_supercharge": true`, `"other": true`}}, "no use_supercharge"},
		"a_setting_that_is_null":         {edits{{`"use_supercharge": true`, `"use_supercharge": null`}}, "no use_supercharge"},
		"a_setting_that_is_a_word":       {edits{{`"use_supercharge": true`, `"use_supercharge": "yes"`}}, "neither true, false nor a number"},
		"a_figure_missing":               {edits{{`"optimal_mass": 1821.25,`, ``}}, "no optimal_mass"},
		"cargo_that_is_not_whole":        {edits{{`"cargo": 64,`, `"cargo": 64.5,`}}, "cargo is not a whole number"},
		"cargo_beyond_any_ship":          {edits{{`"cargo": 64,`, `"cargo": 1e300,`}}, "cargo is not a whole number"},
		"fuel_to_keep_that_is_not_whole": {edits{{`"reserve_size": 0,`, `"reserve_size": 0.5,`}}, "reserve_size is not a whole number"},
		"a_style_not_known":              {edits{{`"algorithm": "beam"`, `"algorithm": "scenic"`}}, "algorithm is not a known style"},
		"injections_both_ways": {edits{{`"use_injections": false`, `"use_injections": true`},
			{`"use_injections_when_required": false`, `"use_injections_when_required": true`}}, "always and only when required"},
		"an_injection_of_no_grade": {edits{{`"use_injections": false`, `"use_injections": true`},
			{`"injection_multiplier": 2`, `"injection_multiplier": 3`}}, "no known grade"},
		"an_end_without_an_id":       {edits{{`"id64": "8216113749",`, ``}}, "a system without an id"},
		"an_end_that_is_no_id":       {edits{{`"source_system": {`, `"source_system": "Sol", "other": {`}}, "parameters of a finished route plot cannot be read"},
		"no_jump":                    {edits{{`"jumps": [`, `"jumps": [], "other": [`}}, "there are none"},
		"jumps_of_another_shape":     {edits{{`"jumps": [`, `"jumps": {}, "other": [`}}, "jumps of a finished route plot cannot be read"},
		"a_jump_with_an_empty_name":  {edits{{`"name": "G 85-36"`, `"name": ""`}}, "entry 1 has an empty name"},
		"a_jump_without_an_id":       {edits{{`"id64": "9467047454097"`, `"id64": null`}}, "entry 1 has no id64"},
		"a_jump_with_the_id_0":       {edits{{`"id64": "9467047454097"`, `"id64": "0"`}}, "not the id of a system"},
		"a_jump_without_its_neutron": {edits{{`"has_neutron": false,`, ``}}, "entry 0 has no has_neutron"},
		"no_time_it_ended":           {edits{{`"updated_at": "2026-12-26T21:51:52"`, `"updated_at": null`}}, "does not say when it ended"},
		"a_time_of_another_shape":    {edits{{`"updated_at": "2026-12-26T21:51:52"`, `"updated_at": 5`}}, "does not decode"},
		"not_JSON":                   {edits{{recorded, `{`}}, "does not decode"},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := decodeRoutePlot([]byte(edited(t, recorded, c.edits)))
			if ce := asContract(t, err); !strings.Contains(ce.Error(), c.why) {
				t.Errorf("error %q does not mention %q", ce, c.why)
			}
			wantEnded(t, err, name != "no_state" && name != "not_JSON")
			if !reflect.DeepEqual(p, search.RoutePlot{}) {
				t.Errorf("%+v returned with the error", p)
			}
		})
	}
}

// edited returns text with the first place of each edit's first string
// replaced by its second. A string text does not hold fails the test.
func edited(t *testing.T, text string, edits [][2]string) string {
	t.Helper()
	for _, e := range edits {
		if !strings.Contains(text, e[0]) {
			t.Fatalf("the recorded answer does not hold %s", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
	return text
}

// TestRouteSettingsAreEchoed checks that each setting is read back from an
// echo as it was sent, for every injection use, grade and style, whether the
// echo writes a yes or no as such or as 1 or 0.
func TestRouteSettingsAreEchoed(t *testing.T) {
	recorded := string(readFile(t, "responses/route_plots/finished.json"))
	base := solToMaia().Settings
	with := func(change func(*search.RouteSettings)) search.RouteSettings {
		s := base
		change(&s)
		return s
	}
	type edits = [][2]string
	cases := map[string]struct {
		edits edits
		want  search.RouteSettings
	}{
		"no_neutron_stars":    {edits{{`"use_supercharge": true`, `"use_supercharge": 0`}}, with(func(s *search.RouteSettings) { s.UseNeutronStars = false })},
		"secondary_ignored":   {edits{{`"exclude_secondary": false`, `"exclude_secondary": 1`}}, with(func(s *search.RouteSettings) { s.IgnoreSecondaryStars = true })},
		"needed_refuel_stops": {edits{{`"refuel_every_scoopable": 1`, `"refuel_every_scoopable": 0`}}, with(func(s *search.RouteSettings) { s.RefuelEveryScoopable = false })},
		"fuel_to_keep":        {edits{{`"reserve_size": 0`, `"reserve_size": 5`}}, with(func(s *search.RouteSettings) { s.MinFuelLeft = 5 })},
	}
	for grade, strength := range map[search.InjectionGrade]string{search.GradeBasic: "1.25", search.GradeStandard: "1.5", search.GradePremium: "2"} {
		for use, key := range map[search.FSDInjections]string{search.InjectionsAlways: "use_injections", search.InjectionsWhenRequired: "use_injections_when_required"} {
			cases[string(use)+"_"+string(grade)] = struct {
				edits edits
				want  search.RouteSettings
			}{
				edits{{`"injection_multiplier": 2`, `"injection_multiplier": ` + strength}, {`"` + key + `": false`, `"` + key + `": true`}},
				with(func(s *search.RouteSettings) { s.Injections, s.InjectionGrade = use, grade }),
			}
		}
	}
	for _, style := range search.AllRouteStyles() {
		cases["style_"+string(style)] = struct {
			edits edits
			want  search.RouteSettings
		}{edits{{`"algorithm": "beam"`, `"algorithm": "` + string(style) + `"`}}, with(func(s *search.RouteSettings) { s.Style = style })}
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			p, err := decodeRoutePlot([]byte(edited(t, recorded, c.edits)))
			if err != nil {
				t.Fatal(err)
			}
			if p.Request.Settings != c.want {
				t.Errorf("settings %+v, want %+v", p.Request.Settings, c.want)
			}
		})
	}
}

func TestPlotIDThatIsNoneSendsNoRequest(t *testing.T) {
	r := newReplay(t)
	for _, id := range []string{"79EF0238/0176", "79EF0238?x=1", "", "..", "a b"} {
		t.Run(id, func(t *testing.T) {
			if p, err := r.client.RoutePlot(context.Background(), id); err == nil {
				t.Errorf("no error, and %+v", p)
			}
			if n := r.srv.Requests(); n != 0 {
				t.Errorf("%d requests sent, want none", n)
			}
		})
	}
}
