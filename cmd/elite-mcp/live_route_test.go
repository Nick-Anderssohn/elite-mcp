package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// How the live tests ask for a route, which one call seldom finishes: the call
// that asks for it starts a plot at Spansh, and later calls collect it by its
// plot_id. Nothing here ever asks for a route twice, whatever goes wrong: a
// plot keeps a free service busy for most of a minute.

// routeTool is the tool whose scenarios askRoute asks.
const routeTool = "plan_route"

const (
	// routePatience is how long a route is followed: the longest plot seen at
	// Spansh took 272 s.
	routePatience = 5 * time.Minute
	// unansweredPause is the wait after a call that Spansh left unanswered,
	// which can end at once. A call that is still plotting has waited itself.
	unansweredPause = 5 * time.Second
	// routePageStops is the limit of the page asked for once the route is
	// there.
	routePageStops = 2
)

// notFinishedText starts the failure of a route Spansh did not finish in time,
// which is no fault of the program.
const notFinishedText = "Spansh had not finished the route"

// routeCall makes one call of routeTool: its answer, or the text of its error
// result, or an error for a call that gave neither.
type routeCall func(args map[string]any) (answer map[string]any, refusal string, err error)

// routeFollower follows a route until it is finished.
type routeFollower struct {
	call  routeCall
	now   func() time.Time
	sleep func(time.Duration)
	calls int // the calls made so far
}

// follow asks for a route once, with args, follows its plot until it is
// finished, and returns the answer as one call that had waited to the end would
// have given it. It then collects a page of routePageStops stops by the plot_id
// and requires the same route.
func (f *routeFollower) follow(args map[string]any) (map[string]any, error) {
	start := f.now()
	asked, refusal, err := f.ask(args)
	if err != nil {
		return nil, err
	}
	if refusal != "" {
		return nil, fmt.Errorf("the call for the route is an error: %s", refusal)
	}
	route, id := asked, asked["plot_id"]
	if asked["status"] != "complete" {
		if asked["status"] != "still_plotting" || id == nil {
			return nil, fmt.Errorf("the call for the route has the status %v and the plot_id %v", asked["status"], id)
		}
		collected, err := f.collect(map[string]any{"plot_id": id}, start)
		if err != nil {
			return nil, err
		}
		if route, err = joined(asked, collected); err != nil {
			return nil, err
		}
	}

	page, err := f.collect(map[string]any{"plot_id": id, "limit": routePageStops}, start)
	if err != nil {
		return nil, fmt.Errorf("a page of the route: %w", err)
	}
	if page["plot_id"] != id || page["jumps"] != route["jumps"] {
		return nil, fmt.Errorf("a page of the plot %v has %v jumps of the plot %v, want the route's %v", id, page["jumps"], page["plot_id"], route["jumps"])
	}
	if stops, _ := page["stops"].([]any); len(stops) != routePageStops {
		return nil, fmt.Errorf("a page of %d stops has %d", routePageStops, len(stops))
	}
	return route, nil
}

// collect makes a call with a plot_id until it is answered with the complete
// route, also again after a call that Spansh left unanswered, until
// routePatience has passed since start.
func (f *routeFollower) collect(args map[string]any, start time.Time) (map[string]any, error) {
	for {
		if waited := f.now().Sub(start); waited >= routePatience {
			return nil, fmt.Errorf("%s of the plot_id %v in %v and %d calls", notFinishedText, args["plot_id"], waited.Round(time.Second), f.calls)
		}
		got, refusal, err := f.ask(args)
		switch {
		case err != nil:
			return nil, err
		case refusal != "" && unanswered(refusal):
			f.sleep(unansweredPause)
		case refusal != "":
			return nil, fmt.Errorf("the call that collects the route is an error: %s", refusal)
		case got["status"] == "complete":
			return got, nil
		case got["status"] != "still_plotting":
			return nil, fmt.Errorf("the call that collects the route has the status %v", got["status"])
		}
	}
}

// ask makes one call and counts it.
func (f *routeFollower) ask(args map[string]any) (map[string]any, string, error) {
	f.calls++
	return f.call(args)
}

// unanswered reports whether the text of a call with a plot_id says that Spansh
// did not answer, and that the same call can be made again.
// TestAskRouteAfterAnUnansweredCall holds it to the program's own text.
func unanswered(refusal string) bool {
	return strings.Contains(refusal, "could not be reached") && strings.Contains(refusal, "stays good")
}

// joined puts the answer to the call that asked for a route together with the
// one that collected it by its plot_id. Only the first says where each figure
// came from, which ship was read and where the player is, and only the second
// holds the route. What both say must agree.
func joined(asked, collected map[string]any) (map[string]any, error) {
	out := maps.Clone(asked)
	delete(out, "hint")
	for key, got := range collected {
		want, both := asked[key]
		switch {
		case key == "status" || !both:
			out[key] = got
		case key == "warnings":
			// The route's own come first, as in one answer.
			first, _ := got.([]any)
			second, _ := want.([]any)
			out[key] = slices.Concat(first, second)
		case key == "figures":
			if !agree(got, withoutOrigins(want), 1e-5) {
				return nil, fmt.Errorf("the collected route has the figures %v, and was asked for with %v", got, want)
			}
		case !agree(got, want, 0.011):
			return nil, fmt.Errorf("the collected route has the %s %v, and was asked for with %v", key, got, want)
		}
	}
	return out, nil
}

// withoutOrigins returns a list of figures without where each came from, which
// a collected route does not say.
func withoutOrigins(figures any) any {
	list, _ := figures.([]any)
	out := make([]any, len(list))
	for i, f := range list {
		row, _ := f.(map[string]any)
		row = maps.Clone(row)
		delete(row, "from")
		out[i] = row
	}
	return out
}

// agree reports whether two values of two answers are the same, their numbers
// within tolerance of each other. A distance and a range may differ by a
// hundredth, the last digit an answer shows, since the one answer works them out
// from what it was asked and the other from what the plot says; a figure of the
// ship may not.
func agree(a, b any, tolerance float64) bool {
	same := func(a, b any) bool { return agree(a, b, tolerance) }
	switch a := a.(type) {
	case float64:
		b, ok := b.(float64)
		return ok && math.Abs(a-b) <= tolerance
	case []any:
		b, ok := b.([]any)
		return ok && slices.EqualFunc(a, b, same)
	case map[string]any:
		b, ok := b.(map[string]any)
		return ok && maps.EqualFunc(a, b, same)
	}
	return reflect.DeepEqual(a, b)
}

// callsOf returns the routeCall that calls the program behind cs.
func callsOf(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession) routeCall {
	return func(args map[string]any) (map[string]any, string, error) {
		res, err := cs.CallTool(callContext(t), &mcp.CallToolParams{Name: routeTool, Arguments: args})
		if err != nil {
			return nil, "", fmt.Errorf("calling %s: %w\nstderr:\n%s", routeTool, err, proc.Stderr())
		}
		text, ok := oneText(res)
		if !ok {
			return nil, "", errors.New("the result is not one text block")
		}
		if res.IsError {
			return nil, text, nil
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(text), &got); err != nil {
			return nil, "", fmt.Errorf("the result text is not a JSON object: %w\n%s", err, text)
		}
		return got, "", nil
	}
}

// askRoute asks the program for the route of sc, follows it until it is
// finished, and checks it. It logs how many calls it took, how long, and the
// route.
func askRoute(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession, sc scenarios.Scenario) {
	t.Helper()
	f := &routeFollower{call: callsOf(t, proc, cs), now: time.Now, sleep: time.Sleep}
	start := time.Now()
	route, err := f.follow(sc.Args)
	took := time.Since(start).Round(time.Millisecond)
	if err != nil {
		t.Fatalf("%s: after %d calls and %v: %v", sc.ID, f.calls, took, err)
	}
	t.Logf("%s for %s: a route of %v jumps in %d calls, one of them for a page, and %v: %v", sc.Tool, sc.ID, route["jumps"], f.calls, took, route)
	checkAnswer(t, sc, route)
}

// TestLiveTestsAskForOneRoute checks, without a flag, that the live tests ask
// Spansh for one and the same route, and each of the two once: a scenario that
// asks for another would start another plot in every round of them.
func TestLiveTestsAskForOneRoute(t *testing.T) {
	var ids, sets []string
	for _, sc := range liveSearchScenarios() {
		if sc.Tool == routeTool {
			ids, sets = append(ids, sc.ID), append(sets, sc.SetID())
		}
	}
	for _, a := range liveFromCurrentSystem(t) {
		if a.sc.Tool == routeTool {
			ids, sets = append(ids, a.sc.ID), append(sets, a.sc.SetID())
		}
	}
	if want := []string{"RT1", "RT1"}; !slices.Equal(sets, want) {
		t.Errorf("the live tests ask for the routes of %v, of the sets %v; want RT1's, once in each of the two tests", ids, sets)
	}
}

// scriptedRoute is a Spansh and a program of a test's own: each call takes the
// next of steps, the last again and again, and each takes callTime on its clock.
type scriptedRoute struct {
	steps  []routeStep
	asked  []map[string]any // the arguments of each call
	slept  int
	passed time.Duration
}

type routeStep struct {
	answer  map[string]any
	refusal string
	err     error
}

// callTime is how long a call of a scriptedRoute takes: near the 45 s a call of
// the program has.
const callTime = 43 * time.Second

func (s *scriptedRoute) follower() *routeFollower {
	return &routeFollower{
		call: func(args map[string]any) (map[string]any, string, error) {
			step := s.steps[min(len(s.asked), len(s.steps)-1)]
			s.asked = append(s.asked, args)
			s.passed += callTime
			return maps.Clone(step.answer), step.refusal, step.err
		},
		now:   func() time.Time { return time.Date(3311, time.March, 14, 12, 0, 0, 0, time.UTC).Add(s.passed) },
		sleep: func(d time.Duration) { s.slept++; s.passed += d },
	}
}

// TestFollowRoute checks, without a flag, how a route is followed until it is
// finished, on made-up answers: what is asked, in what order and how often, and
// what fails. Whatever happens, one call alone asks for the route.
func TestFollowRoute(t *testing.T) {
	figure := func(value float64, from string) any {
		f := map[string]any{"figure": "unladen_mass_t", "value": value}
		if from != "" {
			f["from"] = from
		}
		return f
	}
	stop := func(jump float64) any { return map[string]any{"jump": jump} }
	with := func(base map[string]any, key string, v any) map[string]any {
		out := maps.Clone(base)
		out[key] = v
		return out
	}
	asked := map[string]any{
		"status": "still_plotting", "plot_id": "EXAMPLE-1", "hint": "Call again.", "from_system": "Sol", "distance_ly": 383.31,
		"figures": []any{figure(400, "given")}, "drive": "5A SCO", "warnings": []any{"no scoop"},
	}
	collected := map[string]any{
		"status": "complete", "plot_id": "EXAMPLE-1", "from_system": "Sol", "distance_ly": 383.3,
		"figures": []any{figure(400, "")}, "jumps": 2.0, "stops": []any{stop(0), stop(1), stop(2)}, "warnings": []any{"fill the tank"},
	}
	whole := map[string]any{
		"status": "complete", "plot_id": "EXAMPLE-1", "from_system": "Sol", "distance_ly": 383.31,
		"figures": []any{figure(400, "given")}, "drive": "5A SCO",
		"jumps": 2.0, "stops": []any{stop(0), stop(1), stop(2)}, "warnings": []any{"fill the tank", "no scoop"},
	}
	page := with(collected, "stops", []any{stop(0), stop(1)})
	running := map[string]any{"status": "still_plotting", "plot_id": "EXAMPLE-1", "hint": "Call again."}
	const silence = `Spansh could not be reached, or is limiting requests, when it was asked after this route. The plot_id "EXAMPLE-1" stays good: try again with it shortly.`

	is := func(answers ...map[string]any) []routeStep {
		out := make([]routeStep, len(answers))
		for i, a := range answers {
			out[i].answer = a
		}
		return out
	}
	cases := []struct {
		name  string
		steps []routeStep
		calls int    // how many calls are made
		slept int    // how many of them Spansh left unanswered
		fails string // what the error says; "" for a route
	}{
		{"finished_at_once", is(whole, page), 2, 0, ""},
		{"finished_later", is(asked, running, collected, page), 4, 0, ""},
		{"a_page_that_waits_too", is(whole, running, page), 3, 0, ""},
		{"an_unanswered_call", []routeStep{{answer: asked}, {refusal: silence}, {answer: running}, {answer: collected}, {answer: page}}, 5, 1, ""},
		// Seven calls of 43 s take 301 s.
		{"never_finished", is(asked, running), 7, 0, notFinishedText},
		{"never_answered", []routeStep{{answer: asked}, {refusal: silence}}, 7, 6, notFinishedText},
		{"refused", []routeStep{{refusal: "Spansh's answer to the request for this route was lost."}}, 1, 0, "was lost"},
		{"not_reached_at_the_start", []routeStep{{refusal: "Spansh could not be reached, and nothing is being plotted."}}, 1, 0, "could not be reached"},
		{"no_answer_at_all", []routeStep{{err: errors.New("the pipe is closed")}}, 1, 0, "the pipe is closed"},
		{"no_plot_id", is(map[string]any{"status": "still_plotting"}), 1, 0, "plot_id"},
		{"no_route", []routeStep{{answer: asked}, {refusal: "Spansh found no route."}}, 2, 0, "found no route"},
		{"another_start", is(asked, with(collected, "from_system", "Achenar")), 2, 0, "from_system"},
		{"another_distance", is(asked, with(collected, "distance_ly", 384.0)), 2, 0, "distance_ly"},
		{"another_figure", is(asked, with(collected, "figures", []any{figure(400.005, "")})), 2, 0, "figures"},
		{"a_page_of_another_route", is(whole, with(page, "jumps", 3.0)), 2, 0, "3 jumps"},
		{"a_page_too_long", is(whole, collected), 2, 0, "has 3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			script := &scriptedRoute{steps: c.steps}
			args := map[string]any{"to_system": "Maia"}
			route, err := script.follower().follow(args)
			switch {
			case c.fails == "" && err != nil:
				t.Fatalf("the route is not followed: %v", err)
			case c.fails == "" && !reflect.DeepEqual(route, whole):
				t.Errorf("the route is %v\nwant         %v", route, whole)
			case c.fails != "" && (err == nil || !strings.Contains(err.Error(), c.fails)):
				t.Errorf("the error is %v, want one that says %q", err, c.fails)
			}
			if len(script.asked) != c.calls || script.slept != c.slept {
				t.Errorf("%d calls were made, %d of them unanswered; want %d and %d", len(script.asked), script.slept, c.calls, c.slept)
			}
			if !reflect.DeepEqual(script.asked[0], args) {
				t.Errorf("the first call is %v, want the scenario's own", script.asked[0])
			}
			for i, a := range script.asked[1:] {
				if a["plot_id"] != "EXAMPLE-1" {
					t.Errorf("call %d is %v, want one that collects the route: no other may start a plot", i+2, a)
				}
			}
		})
	}
}

// TestAskRouteAfterAnUnansweredCall checks that the text the program itself
// gives for a plot Spansh does not answer for is one that is asked again, and
// that the route is then there: the live test must not fail on a moment's
// silence. It runs the program at its real pace, so it takes some seconds.
func TestAskRouteAfterAnUnansweredCall(t *testing.T) {
	srv := replayScenario(t, scenarioByID(t, "RT1"), 0)
	const plotID = "79EF0238-0176-11F2-82EF-F54799A3D316"
	// The program asks at most three times before it says that Spansh does not
	// answer, and sends each question twice.
	silent := slices.Repeat([]spanshtest.Answer{{Status: 503}}, 6)
	srv.Handle(spanshtest.Route{Method: "GET", Path: "/api/results/" + plotID, Answers: append(silent, spanshtest.Answer{File: "responses/finished.json"})})
	proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
	slept := 0
	f := &routeFollower{call: callsOf(t, proc, proc.Connect(mcptest.Newest)), now: time.Now, sleep: func(time.Duration) { slept++ }}
	route, err := f.collect(map[string]any{"plot_id": plotID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if f.calls != 2 || slept != 1 || route["jumps"] != 7.0 {
		t.Errorf("a route of %v jumps after %d calls, %d of them unanswered; want 7 jumps after 2 calls, the first unanswered", route["jumps"], f.calls, slept)
	}
	if err := proc.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
	}
}
