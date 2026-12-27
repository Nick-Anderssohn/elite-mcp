package app

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The paths of the Spansh requests the tests count.
const (
	systemsPath      = "/api/search/systems"
	searchPath       = "/api/stations/search"
	marketListPath   = "/api/stations/field_values/market"
	stationNamesPath = "/api/stations/field_values/name"
)

// acceptanceQuestions is the owner's list of questions, relative to this
// package.
const acceptanceQuestions = "../../docs/acceptance-questions.md"

// scenarioGolden is the golden output of one scenario, as the in-process
// server answers it on a clock fixed at the time its journal folder's
// questions are asked at, or else at the time its set was recorded.
func scenarioGolden(id string) string {
	return filepath.Join("testdata", "scenarios", id+".json")
}

// TestScenarios runs each of the owner's questions through the real server
// against the data it is asked against: the Spansh answers recorded for it,
// its journal folder written as stored, or both, the folder then moved to
// the time the set was recorded. Each answer must pass the scenario's Check
// and match its golden output. A scenario asked against another's recorded
// set must send the replay server exactly what that other scenario sends:
// the replay server fails the test on a body that differs from the golden
// one, and the requests are counted here, path by path.
func TestScenarios(t *testing.T) {
	for _, sc := range scenarios.All() {
		t.Run(sc.ID, func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				cs, _, srv := askScenario(t, sc, p)
				_, got := mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
				if err := sc.Check(got); err != nil {
					t.Errorf("the answer fails the scenario's check: %v", err)
				}
				if sc.WantRows && len(sc.Rows(got)) == 0 {
					t.Error("the answer has no rows, and the recorded data has some")
				}
				matchGolden(t, scenarioGolden(sc.ID), p, got)
				if sc.SetOf != "" {
					sameRequests(t, srv, scenarioByID(t, sc.SetOf), p)
				}
			})
		})
	}
}

// scenarioByID returns the scenario id of scenarios.All.
func scenarioByID(t *testing.T, id string) scenarios.Scenario {
	t.Helper()
	for _, sc := range scenarios.All() {
		if sc.ID == id {
			return sc
		}
	}
	t.Fatalf("no scenario %s", id)
	return scenarios.Scenario{}
}

// setPaths returns the request paths the routes of sc's recorded set
// answer, as its manifest lists them.
func setPaths(t *testing.T, sc scenarios.Scenario) []string {
	t.Helper()
	set, err := scenarios.Set(sc.SetID())
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(set, "replay.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Routes []struct {
			Path string `json:"path"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("the manifest of %s's set: %v", sc.SetID(), err)
	}
	var paths []string
	for _, r := range manifest.Routes {
		if !slices.Contains(paths, r.Path) {
			paths = append(paths, r.Path)
		}
	}
	if len(paths) == 0 {
		t.Fatalf("the set of %s has no route", sc.SetID())
	}
	return paths
}

// sameRequests asks the scenario named of its own recorded set, on path p,
// and checks that srv, the replay server of another call against the same
// set, was sent the same number of requests, in all and to each path the
// set answers. The replay server has already checked each body against the
// set's golden one.
func sameRequests(t *testing.T, srv *spanshtest.Server, named scenarios.Scenario, p mcptest.Path) {
	t.Helper()
	cs, _, want := askScenario(t, named, p)
	mcptest.Answer(t, callTool(t, cs, named.Tool, named.Args))
	if got, wantN := srv.Requests(), want.Requests(); got != wantN {
		t.Errorf("%d requests reached the replay server; %s sends %d", got, named.ID, wantN)
	}
	for _, path := range setPaths(t, named) {
		if got, wantN := srv.RequestsTo(path), want.RequestsTo(path); got != wantN {
			t.Errorf("%d requests to %s; %s sends %d", got, path, named.ID, wantN)
		}
	}
}

// TestEveryQuestionHasAScenario checks that every question in
// docs/acceptance-questions.md for a tool this server offers has a scenario
// with the same tool and the same words, and that every scenario is in that
// file.
func TestEveryQuestionHasAScenario(t *testing.T) {
	questions := readQuestions(t)
	offered := map[string]bool{}
	for _, name := range toolNames(listTools(t, mcptest.Connect(t, newServer(t), mcptest.Newest))) {
		offered[name] = true
	}
	byID := map[string]scenarios.Scenario{}
	for _, sc := range scenarios.All() {
		byID[sc.ID] = sc
	}

	asked := 0
	for _, q := range questions {
		if !offered[q.tool] {
			continue
		}
		asked++
		sc, ok := byID[q.id]
		if !ok {
			t.Errorf("question %s for %s has no scenario", q.id, q.tool)
			continue
		}
		if sc.Tool != q.tool {
			t.Errorf("scenario %s calls %s; its question is under %s", q.id, sc.Tool, q.tool)
		}
		if sc.Question != q.text {
			t.Errorf("scenario %s asks %q; the file asks %q", q.id, sc.Question, q.text)
		}
	}
	if asked == 0 {
		t.Fatalf("found no question in %s for the tools offered, %v", acceptanceQuestions, offered)
	}

	inFile := map[string]bool{}
	for _, q := range questions {
		inFile[q.id] = true
	}
	for _, sc := range scenarios.All() {
		if !inFile[sc.ID] {
			t.Errorf("scenario %s is not in %s", sc.ID, acceptanceQuestions)
		}
		if !offered[sc.Tool] {
			t.Errorf("scenario %s calls %s, which the server does not offer", sc.ID, sc.Tool)
		}
	}
}

// TestServerOffersExactlyTheQuestionedTools checks that the server offers
// exactly the tools docs/acceptance-questions.md has a section for, on both
// paths. It fixes no number: the list grows with the file.
func TestServerOffersExactlyTheQuestionedTools(t *testing.T) {
	var want []string
	for _, q := range readQuestions(t) {
		if !slices.Contains(want, q.tool) {
			want = append(want, q.tool)
		}
	}
	slices.Sort(want)
	if len(want) == 0 {
		t.Fatalf("%s names no tool", acceptanceQuestions)
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		got := toolNames(listTools(t, mcptest.Connect(t, newServer(t), p)))
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("the server offers %v, want %v", got, want)
		}
	})
}

type question struct{ tool, id, text string }

var (
	toolHeading = regexp.MustCompile("^## `([a-z_]+)`$")
	// A question's id is one or two capital letters and a number: S1, CS1.
	questionRow = regexp.MustCompile(`^\| *([A-Z]{1,2}[0-9]+) *\| *([^|]*[^| ]) *\|`)
)

// readQuestions reads every question from the acceptance file, with the tool
// whose section it is in.
func readQuestions(t *testing.T) []question {
	t.Helper()
	f, err := os.Open(acceptanceQuestions)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var (
		out  []question
		tool string
	)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if m := toolHeading.FindStringSubmatch(line); m != nil {
			tool = m[1]
			continue
		}
		if strings.HasPrefix(line, "## ") {
			tool = ""
			continue
		}
		if m := questionRow.FindStringSubmatch(line); m != nil && tool != "" {
			out = append(out, question{tool: tool, id: m[1], text: m[2]})
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestZeroResultsEndToEnd checks that a search that finds nothing is a
// normal answer: an empty list, never null, a hint, and no error.
func TestZeroResultsEndToEnd(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs, _ := connectTo(t, replay(t, appSet()), p)
		text, got := mcptest.Answer(t, callTool(t, cs, "find_stations", map[string]any{
			"reference_system":  "Sol",
			"technology_broker": []string{"guardian"},
			"max_distance_ly":   5,
		}))
		if !strings.Contains(text, `"stations":[]`) {
			t.Errorf("the answer lacks an empty stations list: %s", text)
		}
		if hint, _ := got["hint"].(string); hint == "" {
			t.Errorf("the answer has no hint: %s", text)
		}
		if got["total"] != 0.0 {
			t.Errorf("total = %v, want 0", got["total"])
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("the answer has a next_page: %s", text)
		}
	})
}

// TestUnknownSystemEndToEnd checks that a reference system with no exact
// match is an error result naming the systems Spansh offered, and that no
// search is sent.
func TestUnknownSystemEndToEnd(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, appSet())
		cs, _ := connectTo(t, srv, p)
		text := errorText(t, callTool(t, cs, "find_stations", map[string]any{"reference_system": "Shinrata Dezhra"}))
		for _, want := range []string{`"Shinrata Dezhra"`, `"Shinrarta Dezhra"`} {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %s: %s", want, text)
			}
		}
		if n := srv.RequestsTo(searchPath); n != 0 {
			t.Errorf("%d station searches were sent, want none", n)
		}
	})
}

// TestDistanceUnknownSystemEndToEnd checks that a system_distance call whose
// to_system has no exact match is an error result that names to_system and
// the system Spansh offered, after one lookup for each end and no other
// request.
func TestDistanceUnknownSystemEndToEnd(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, appSet())
		cs, logs := connectTo(t, srv, p)
		text := errorText(t, callTool(t, cs, "system_distance", map[string]any{
			"from_system":   "Sol",
			"to_system":     "Shinrata Dezhra",
			"jump_range_ly": 60,
		}))
		for _, want := range []string{`"Shinrata Dezhra"`, `"Shinrarta Dezhra"`, "as to_system"} {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %s: %s", want, text)
			}
		}
		for _, unwanted := range []string{"reference_system", "from_system"} {
			if strings.Contains(text, unwanted) {
				t.Errorf("the error names %s; the misspelt system is to_system: %s", unwanted, text)
			}
		}
		if n := srv.RequestsTo(systemsPath); n != 2 {
			t.Errorf("%d system lookups were sent, want 2: one for each end", n)
		}
		if n, lookups := srv.Requests(), srv.RequestsTo(systemsPath); n != lookups {
			t.Errorf("%d requests reached Spansh, %d of them lookups; want nothing but the lookups", n, lookups)
		}
		calls := logs.ToolCalls(t)
		if len(calls) != 1 || calls[0]["outcome"] != "error" || calls[0]["level"] != "INFO" {
			t.Errorf("tool call log lines = %v, want one error at info level", calls)
		}
	})
}

// TestUnknownCommodityEndToEnd checks that a commodity Spansh does not list,
// and that shares no word with any it does, is an error result that offers
// the closest name first and holds every name of the recorded commodity
// list, within the result budget, and that the list is fetched once and no
// search is sent.
func TestUnknownCommodityEndToEnd(t *testing.T) {
	list := listOf(t, appSet(), search.VocabCommodity)
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, appSet())
		cs, logs := connectTo(t, srv, p)
		text := errorText(t, callTool(t, cs, "find_commodity_markets", map[string]any{
			"reference_system": "Sol",
			"commodity":        "Tritum",
			"intent":           "buy",
		}))
		want := `No commodity is named "Tritum". Its closest names are: "Tritium"`
		if !strings.HasPrefix(text, want) {
			t.Errorf("the error does not start %q: %.300s", want, text)
		}
		t.Logf("refusal: %d characters of a list of %d names", len(text), len(list))
		if shown := countShown(text, list); shown != len(list) {
			t.Errorf("the error shows %d of the %d names of the recorded commodity list, want every one", shown, len(list))
		}
		if !strings.Contains(text, "No search was made.") || !strings.Contains(text, "Call again with the name the user meant") {
			t.Errorf("the error does not say that no search was made and to call again with the name meant: %.300s", text)
		}
		withinBudgetOnce(t, text, srv.RequestsTo(marketListPath), srv.RequestsTo(searchPath))
		calls := logs.ToolCalls(t)
		if len(calls) != 1 || calls[0]["outcome"] != "error" || calls[0]["level"] != "INFO" {
			t.Errorf("tool call log lines = %v, want one error at info level", calls)
		}
	})
}

// TestUnknownStationNameEndToEnd checks that a station name no station has
// is an error result that says "station" and names the stations Spansh's
// lookup offered, best first and at most search.MaxSuggestions of them,
// after one lookup and with no search sent.
func TestUnknownStationNameEndToEnd(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, appSet())
		cs, logs := connectTo(t, srv, p)
		text := errorText(t, callTool(t, cs, "find_stations", map[string]any{
			"reference_system": "Sol",
			"station_name":     "Jameson",
		}))
		// The lookup's first five names, in its order; its sixth is left out.
		want := `No station is named "Jameson". The closest names Spansh lists are: ` +
			`"Example Base", "Jameson Memorial", "Example Boot Camp", "Example Haven", "Example Dock". `
		if !strings.HasPrefix(text, want) {
			t.Errorf("the error does not start %q: %s", want, text)
		}
		if strings.Contains(text, "Example Port") {
			t.Errorf("the error names more than %d stations: %s", search.MaxSuggestions, text)
		}
		if !strings.Contains(text, "call again with that name") {
			t.Errorf("the error does not say to call again with a listed name: %s", text)
		}
		if n := srv.RequestsTo(stationNamesPath); n != 1 {
			t.Errorf("the station name lookup was sent %d times, want 1", n)
		}
		if n := srv.RequestsTo(searchPath); n != 0 {
			t.Errorf("%d station searches were sent, want none", n)
		}
		calls := logs.ToolCalls(t)
		if len(calls) != 1 || calls[0]["outcome"] != "error" || calls[0]["level"] != "INFO" {
			t.Errorf("tool call log lines = %v, want one error at info level", calls)
		}
	})
}

// TestIgnoredFilterEndToEnd serves a recorded answer in which Spansh ignored
// the services filter. The rows must not reach the model: the call is an
// error result with no rows, and the breach goes to the log for the owner.
func TestIgnoredFilterEndToEnd(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, appSet())
		cs, logs := connectTo(t, srv, p)
		text := errorText(t, callTool(t, cs, "find_stations", map[string]any{
			"reference_system": "Sol",
			"services":         []string{string(search.ServiceRecordCleaner)},
			"max_distance_ly":  15,
			"limit":            3,
		}))
		if srv.RequestsTo(searchPath) != 1 {
			t.Fatalf("%d station searches were sent, want 1", srv.RequestsTo(searchPath))
		}
		for _, want := range []string{"does not match the search", "nothing is shown", "server's log"} {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
		// A name from the recorded rows.
		if strings.Contains(text, "Ehrlich City") {
			t.Errorf("the error shows a row: %s", text)
		}

		calls := logs.ToolCalls(t)
		if len(calls) != 1 {
			t.Fatalf("%d tool call log lines, want 1: %v", len(calls), calls)
		}
		detail, _ := calls[0]["error"].(string)
		if calls[0]["level"] != "WARN" || !strings.Contains(detail, "does not offer the service") {
			t.Errorf("the log line does not carry the breach at warn level: %v", calls[0])
		}
	})
}

// TestNeitherShipsNorModulesEndToEnd checks that a find_ships_and_modules
// call that names no ship and no module is an error result naming both
// properties, and that nothing is sent to Spansh: not the system lookup,
// not a name list, not a search.
func TestNeitherShipsNorModulesEndToEnd(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, appSet())
		cs, logs := connectTo(t, srv, p)
		text := errorText(t, callTool(t, cs, "find_ships_and_modules", map[string]any{
			"reference_system": "Sol",
			"large_pad_only":   true,
		}))
		for _, want := range []string{"no ship and no module", "ships", "modules", "call again"} {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
		if n := srv.Requests(); n != 0 {
			t.Errorf("%d requests reached Spansh, want none", n)
		}
		calls := logs.ToolCalls(t)
		if len(calls) != 1 || calls[0]["outcome"] != "error" || calls[0]["level"] != "INFO" {
			t.Errorf("tool call log lines = %v, want one error at info level", calls)
		}
	})
}

// TestOutageEndToEnd checks that a Spansh that fails, or cannot be reached,
// gives an error result that says to try again, and no rows.
func TestOutageEndToEnd(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		for _, c := range []struct {
			name string
			fail func(*spanshtest.Server)
		}{
			{"status_503", func(srv *spanshtest.Server) {
				srv.Handle(spanshtest.Route{Method: "GET", Path: systemsPath, Query: "q=Sol", Answers: []spanshtest.Answer{{Status: 503}}})
			}},
			{"unreachable", func(srv *spanshtest.Server) { srv.Close() }},
		} {
			t.Run(c.name, func(t *testing.T) {
				srv := replay(t, appSet())
				cs, _ := connectTo(t, srv, p)
				c.fail(srv)
				text := errorText(t, callTool(t, cs, "find_stations", map[string]any{"reference_system": "Sol"}))
				for _, want := range []string{"could not be reached", "Try again"} {
					if !strings.Contains(text, want) {
						t.Errorf("the error lacks %q: %s", want, text)
					}
				}
				if n := srv.RequestsTo(searchPath); n != 0 {
					t.Errorf("%d station searches were sent, want none", n)
				}
			})
		}
	})
}

// TestBadArgumentsSendNoRequest checks that bad arguments are rejected
// before any request reaches Spansh: most are outside the tool's schema and
// are rejected by the SDK, in its own words. find_commodity_markets requires
// neither a commodity nor an intent in its schema, since a rare goods search
// may leave out both: a call with neither a commodity nor rare_goods, and a
// rare goods call with an argument that means nothing there, are refused by
// the tool's own rules. The domain's rules refuse a commodity with no intent,
// a price limit of the wrong side or without what it limits, a least above
// its most, independent beside another allegiance, an order with no direction,
// and carrier_docking_access with no fleet carriers included, each still before any request. plan_route
// requires nothing in its schema, since a call that collects a route gives only
// its plot_id: a new route that lacks what one needs, arguments that do not go
// together and a ship whose figures are missing are refused by its own rules
// and the domain's. The cases
// that name no starting system, or an empty one, are not bad arguments: such a
// search starts from the player's system. On this server, whose journal
// folder is the test's own missing folder, each gets the error that names the
// journal folder flag, and still sends no request.
func TestBadArgumentsSendNoRequest(t *testing.T) {
	market := func(extra map[string]any) map[string]any {
		args := map[string]any{"reference_system": "Sol", "commodity": "Tritium", "intent": "buy"}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	rareGoods := func(extra map[string]any) map[string]any {
		args := map[string]any{"reference_system": "Sol", "rare_goods": true}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	ships := func(extra map[string]any) map[string]any {
		args := map[string]any{"reference_system": "Sol"}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	module := func(fields map[string]any) []any {
		m := map[string]any{"name": "Frame Shift Drive"}
		for k, v := range fields {
			m[k] = v
		}
		return []any{m}
	}
	tooMany := func(n int) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = map[string]any{"name": fmt.Sprintf("Module %d", i)}
		}
		return out
	}
	const shipsTool = "find_ships_and_modules"
	const bodiesTool = "find_bodies"
	bodies := func(extra map[string]any) map[string]any {
		args := map[string]any{"reference_system": "Sol"}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	const systemsTool = "find_systems"
	const starsTool = "find_stars"
	const distanceTool = "system_distance"
	stars := func(extra map[string]any) map[string]any {
		args := map[string]any{"reference_system": "Sol"}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	systems := func(extra map[string]any) map[string]any {
		args := map[string]any{"reference_system": "Sol"}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	const marketTool = "station_market"
	stationMarket := func(extra map[string]any) map[string]any {
		args := map[string]any{"reference_system": "Sol", "station_name": "Daedalus"}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	const routeTool = "plan_route"
	// The figures of a whole ship: with them no ship of the player's is needed.
	route := func(extra map[string]any) map[string]any {
		args := map[string]any{
			"from_system": "Sol", "to_system": "Maia", "use_neutron_stars": true,
			"unladen_mass_t": 400, "fuel_capacity_t": 32, "drive": "5A SCO", "optimal_mass_t": 1821.25,
		}
		for k, v := range extra {
			if v == nil {
				delete(args, k)
			} else {
				args[k] = v
			}
		}
		return args
	}
	materials := func(n int, fields map[string]any) []any {
		out := make([]any, n)
		for i := range out {
			m := map[string]any{"name": fmt.Sprintf("Material %d", i)}
			for k, v := range fields {
				m[k] = v
			}
			out[i] = m
		}
		return out
	}
	cases := []struct {
		name string
		tool string // "" means find_stations
		args map[string]any
	}{
		{"no_reference_system", "", map[string]any{"services": []string{"refuel"}}},
		{"reference_system_not_a_string", "", map[string]any{"reference_system": 5}},
		{"unknown_property", "", map[string]any{"reference_system": "Sol", "colour": "red"}},
		{"unknown_service", "", map[string]any{"reference_system": "Sol", "services": []string{"sauna"}}},
		{"unknown_material_trader", "", map[string]any{"reference_system": "Sol", "material_trader": []string{"cheese"}}},
		{"unknown_location", "", map[string]any{"reference_system": "Sol", "location": "moon"}},
		{"zero_distance", "", map[string]any{"reference_system": "Sol", "max_distance_ly": 0}},
		{"negative_arrival", "", map[string]any{"reference_system": "Sol", "max_arrival_ls": -1}},
		{"limit_zero", "", map[string]any{"reference_system": "Sol", "limit": 0}},
		{"limit_above_max", "", map[string]any{"reference_system": "Sol", "limit": search.MaxLimit + 1}},
		{"negative_page", "", map[string]any{"reference_system": "Sol", "page": -1}},
		{"fractional_page", "", map[string]any{"reference_system": "Sol", "page": 1.5}},
		{"market_no_commodity", "find_commodity_markets", map[string]any{"reference_system": "Sol", "intent": "buy"}},
		{"market_no_intent", "find_commodity_markets", map[string]any{"reference_system": "Sol", "commodity": "Tritium"}},
		{"market_unknown_intent", "find_commodity_markets", market(map[string]any{"intent": "trade"})},
		{"market_min_quantity_zero", "find_commodity_markets", market(map[string]any{"min_quantity": 0})},
		{"market_max_age_zero", "find_commodity_markets", market(map[string]any{"max_age_days": 0})},
		{"market_max_age_above_limit", "find_commodity_markets", market(map[string]any{"max_age_days": search.MaxAgeDaysLimit + 1})},
		{"market_unknown_sort", "find_commodity_markets", market(map[string]any{"sort_by": "rating"})},
		// The market and the ship search take find_stations' filters, with the
		// same closed lists and refusals, and neither takes what the other
		// searches for.
		{"market_ships", "find_commodity_markets", market(map[string]any{"ships": []string{"Anaconda"}})},
		{"market_government_anarchy", "find_commodity_markets", market(map[string]any{"government": []string{"anarchy"}})},
		{"market_updated_after_in_the_future", "find_commodity_markets", market(map[string]any{"updated_after": "2999-01-01T00:00:00Z"})},
		{"market_rare_goods_to_sell", "find_commodity_markets", rareGoods(map[string]any{"intent": "sell"})},
		{"market_rare_goods_by_price", "find_commodity_markets", rareGoods(map[string]any{"sort_by": "price"})},
		// A limit on the price is of the side the player is on, and a rare
		// goods search is one to buy.
		{"market_max_price_to_sell", "find_commodity_markets", market(map[string]any{"intent": "sell", "max_price_cr": 51000})},
		{"market_min_price_to_buy", "find_commodity_markets", market(map[string]any{"min_price_cr": 50000})},
		{"market_price_zero", "find_commodity_markets", market(map[string]any{"max_price_cr": 0})},
		{"market_rare_goods_min_price", "find_commodity_markets", rareGoods(map[string]any{"min_price_cr": 1000})},
		{"market_rare_goods_not_a_boolean", "find_commodity_markets", rareGoods(map[string]any{"rare_goods": "yes"})},
		{"ships_too_many", shipsTool, ships(map[string]any{"ships": []string{"Anaconda", "Python", "Cutter", "Corvette"}})},
		{"ships_not_strings", shipsTool, ships(map[string]any{"ships": []any{5}})},
		{"modules_too_many", shipsTool, ships(map[string]any{"modules": tooMany(search.MaxModules + 1)})},
		{"module_without_name", shipsTool, ships(map[string]any{"modules": []any{map[string]any{"class": 5}}})},
		{"module_class_above_max", shipsTool, ships(map[string]any{"modules": module(map[string]any{"class": search.MaxModuleClass + 1})})},
		{"module_class_negative", shipsTool, ships(map[string]any{"modules": module(map[string]any{"class": -1})})},
		{"module_class_fractional", shipsTool, ships(map[string]any{"modules": module(map[string]any{"class": 5.5})})},
		{"module_unknown_rating", shipsTool, ships(map[string]any{"modules": module(map[string]any{"rating": "Z"})})},
		{"module_unknown_property", shipsTool, ships(map[string]any{"modules": module(map[string]any{"mount": "fixed"})})},
		{"ships_max_age_zero", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "max_age_days": 0})},
		{"ships_include_settlements", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "include_settlements": true})},
		{"ships_commodity", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "commodity": "Tritium"})},
		{"ships_government_anarchy", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "government": []string{"anarchy"}})},
		{"ships_updated_after_that_is_no_time", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "updated_after": "last tuesday"})},
		{"ships_price_without_ships", shipsTool, ships(map[string]any{"modules": module(nil), "max_ship_price_cr": 50000000})},
		{"module_price_zero", shipsTool, ships(map[string]any{"modules": module(map[string]any{"max_price_cr": 0})})},
		{"bodies_no_reference_system", bodiesTool, map[string]any{"landable": true}},
		{"bodies_landable_not_a_boolean", bodiesTool, bodies(map[string]any{"landable": "yes"})},
		{"bodies_materials_too_many", bodiesTool, bodies(map[string]any{"materials": materials(search.MaxMaterials+1, nil)})},
		{"bodies_material_without_name", bodiesTool, bodies(map[string]any{"materials": []any{map[string]any{"min_percent": 1}}})},
		{"bodies_material_percent_above_max", bodiesTool, bodies(map[string]any{"materials": materials(1, map[string]any{"min_percent": search.MaxMaterialPercent + 1})})},
		{"bodies_material_percent_negative", bodiesTool, bodies(map[string]any{"materials": materials(1, map[string]any{"min_percent": -1})})},
		{"bodies_unknown_signal_kind", bodiesTool, bodies(map[string]any{"signals": []any{map[string]any{"kind": "alien"}}})},
		{"bodies_signal_count_zero", bodiesTool, bodies(map[string]any{"signals": []any{map[string]any{"kind": "biological", "min_count": 0}}})},
		{"bodies_hotspots_too_many", bodiesTool, bodies(map[string]any{"ring_hotspots": []any{
			map[string]any{"mineral": "Painite"}, map[string]any{"mineral": "Platinum"}, map[string]any{"mineral": "Monazite"},
		}})},
		{"bodies_hotspot_without_mineral", bodiesTool, bodies(map[string]any{"ring_hotspots": []any{map[string]any{"min_count": 2}}})},
		{"bodies_unknown_ring_type", bodiesTool, bodies(map[string]any{"ring_types": []string{"golden"}})},
		{"bodies_zero_gravity", bodiesTool, bodies(map[string]any{"max_gravity_g": 0})},
		{"bodies_large_pad_only", bodiesTool, bodies(map[string]any{"large_pad_only": true})},
		{"bodies_volcanism_empty_name", bodiesTool, bodies(map[string]any{"volcanism": []string{""}})},
		{"bodies_volcanism_blank_name", bodiesTool, bodies(map[string]any{"volcanism": []string{"Water Geysers", "  "}})},
		{"bodies_volcanism_not_a_list", bodiesTool, bodies(map[string]any{"volcanism": "Water Geysers"})},
		{"bodies_atmospheres_empty_name", bodiesTool, bodies(map[string]any{"atmospheres": []string{""}})},
		{"bodies_atmospheres_blank_name", bodiesTool, bodies(map[string]any{"atmospheres": []string{"No atmosphere", " "}})},
		{"bodies_atmospheres_not_strings", bodiesTool, bodies(map[string]any{"atmospheres": []any{1}})},
		{"bodies_reference_system_only_not_a_boolean", bodiesTool, bodies(map[string]any{"reference_system_only": "yes"})},
		{"bodies_genera_too_many", bodiesTool, bodies(map[string]any{"genera": search.AllGenera()[:search.MaxGenera+1]})},
		{"bodies_unknown_genus", bodiesTool, bodies(map[string]any{"genera": []string{"radicoida"}})},
		// Spansh's own name of a genus is not a word of the tool.
		{"bodies_spansh_genus_name", bodiesTool, bodies(map[string]any{"genera": []string{"Bacterial"}})},
		{"bodies_genera_not_a_list", bodiesTool, bodies(map[string]any{"genera": "bacterium"})},
		// A moon is a planet to Spansh, and so to the tool.
		{"bodies_unknown_body_type", bodiesTool, bodies(map[string]any{"body_type": "moon"})},
		// The orders of a body search: the schema refuses one it lacks,
		// Spansh's own name for one among them, and the domain one that lacks
		// its direction or its name, and a name that no order takes.
		{"bodies_unknown_sort_by", bodiesTool, bodies(map[string]any{"sort_by": "ring_signal", "sort_direction": "descending", "sort_name": "Painite"})},
		{"bodies_sort_by_without_sort_direction", bodiesTool, bodies(map[string]any{"sort_by": "gravity_g"})},
		{"bodies_sort_by_material_percent_without_sort_name", bodiesTool, bodies(map[string]any{"sort_by": "material_percent", "sort_direction": "descending"})},
		{"bodies_sort_name_beside_another_order", bodiesTool, bodies(map[string]any{"sort_by": "surface_temperature_k", "sort_direction": "descending", "sort_name": "Polonium"})},
		{"bodies_sort_name_without_sort_by", bodiesTool, bodies(map[string]any{"sort_name": "Polonium"})},
		{"station_name_not_a_string", "", map[string]any{"reference_system": "Sol", "station_name": 5}},
		{"systems_no_reference_system", systemsTool, map[string]any{"faction_states": []string{"Boom"}}},
		{"systems_unknown_allegiance", systemsTool, systems(map[string]any{"allegiance": []string{"Empire"}})},
		{"systems_unknown_security", systemsTool, systems(map[string]any{"security": []string{"lawless"}})},
		// Spansh's Anarchy is criminal here, engineer is a government of
		// stations alone, and Spansh's own name of an economy is no word of
		// the tool.
		{"systems_government_anarchy", systemsTool, systems(map[string]any{"government": []string{"anarchy"}})},
		{"systems_government_engineer", systemsTool, systems(map[string]any{"government": []string{"engineer"}})},
		{"systems_unknown_primary_economy", systemsTool, systems(map[string]any{"primary_economy": []string{"High Tech"}})},
		{"systems_unknown_power_state", systemsTool, systems(map[string]any{"power_state": []string{"controlled"}})},
		{"systems_faction_states_not_strings", systemsTool, systems(map[string]any{"faction_states": []any{1}})},
		{"systems_controlling_power_not_a_list", systemsTool, systems(map[string]any{"controlling_power": "Jerome Archer"})},
		{"systems_min_population_zero", systemsTool, systems(map[string]any{"min_population": 0})},
		{"systems_min_population_fractional", systemsTool, systems(map[string]any{"min_population": 1.5})},
		{"systems_zero_distance", systemsTool, systems(map[string]any{"max_distance_ly": 0})},
		{"systems_large_pad_only", systemsTool, systems(map[string]any{"large_pad_only": true})},
		{"systems_factions_present_too_many", systemsTool, systems(map[string]any{"factions_present": []string{"Mother Gaia", "Sol Workers' Party", "Federal Congress"}})},
		{"systems_factions_present_not_strings", systemsTool, systems(map[string]any{"factions_present": []any{1}})},
		{"systems_factions_present_not_a_list", systemsTool, systems(map[string]any{"factions_present": "Mother Gaia"})},
		{"systems_controlling_faction_not_a_string", systemsTool, systems(map[string]any{"controlling_faction": 5})},
		{"systems_factions_absent_too_many", systemsTool, systems(map[string]any{"factions_absent": []string{"Mother Gaia", "Sol Workers' Party", "Federal Congress", "Sol Constitution Party"}})},
		{"systems_factions_absent_not_strings", systemsTool, systems(map[string]any{"factions_absent": []any{1}})},
		{"systems_factions_absent_not_a_list", systemsTool, systems(map[string]any{"factions_absent": "Mother Gaia"})},
		{"systems_controlling_faction_a_list", systemsTool, systems(map[string]any{"controlling_faction": []string{"Mother Gaia"}})},
		{"systems_influence_above_100", systemsTool, systems(map[string]any{"min_faction_influence_percent": 100.1})},
		{"systems_influence_least_above_most", systemsTool, systems(map[string]any{"min_faction_influence_percent": 60, "max_faction_influence_percent": 40})},
		{"systems_faction_government_anarchy", systemsTool, systems(map[string]any{"faction_government": []string{"anarchy"}})},
		// The domain refuses an order with no direction; an unknown order or
		// direction, Spansh's own names for them among them, is outside the
		// schema, and no order of this tool takes a name.
		{"systems_sort_by_without_sort_direction", systemsTool, systems(map[string]any{"sort_by": "power_undermining"})},
		{"systems_unknown_sort_by", systemsTool, systems(map[string]any{"sort_by": "power_state_undermining", "sort_direction": "descending"})},
		{"systems_unknown_sort_direction", systemsTool, systems(map[string]any{"sort_by": "power_undermining", "sort_direction": "desc"})},
		{"systems_unknown_sort_direction_alone", systemsTool, systems(map[string]any{"sort_direction": "desc"})},
		{"systems_sort_name", systemsTool, systems(map[string]any{"sort_by": "power_undermining", "sort_direction": "descending", "sort_name": "Jerome Archer"})},
		{"systems_station_arrival_zero", systemsTool, systems(map[string]any{"max_station_arrival_ls": 0})},
		{"station_controlling_faction_not_a_string", "", map[string]any{"reference_system": "Sol", "controlling_faction": 5}},
		// The new filters of find_stations: anarchy is no government (the
		// game's word, criminal, is), a fleet carrier is no station type, and
		// updated_after is refused by the tool's own rules before anything is
		// read or sent.
		{"stations_anarchy_is_no_government", "", map[string]any{"reference_system": "Sol", "government": []string{"anarchy"}}},
		{"stations_unknown_station_type", "", map[string]any{"reference_system": "Sol", "station_types": []string{"space_station"}}},
		{"stations_fleet_carrier_is_no_station_type", "", map[string]any{"reference_system": "Sol", "station_types": []string{"drake_class_carrier"}}},
		{"stations_updated_after_in_the_future", "", map[string]any{"reference_system": "Sol", "updated_after": "2999-01-01T00:00:00Z"}},
		{"stations_updated_after_not_a_time", "", map[string]any{"reference_system": "Sol", "updated_after": "last tuesday"}},
		{"stations_prohibited_commodity_not_a_string", "", map[string]any{"reference_system": "Sol", "prohibited_commodity": 5}},
		// Spansh cannot look for a missing allegiance and a given one at once.
		{"stations_allegiance_independent_with_another", "", map[string]any{"reference_system": "Sol", "allegiance": []string{"independent", "federation"}}},
		// carrier_docking_access passes the schema and is refused by the
		// domain when the search leaves every fleet carrier out, since it
		// narrows them alone. Its closed list holds the row's words, not
		// Spansh's, and station_market does not have it.
		{"stations_carrier_access_without_carriers", "", map[string]any{"reference_system": "Sol", "carrier_docking_access": []string{"all"}}},
		{"market_carrier_access_without_carriers", "find_commodity_markets", market(map[string]any{"carrier_docking_access": []string{"all"}})},
		{"rare_goods_carrier_access_without_carriers", "find_commodity_markets", rareGoods(map[string]any{"carrier_docking_access": []string{"all"}})},
		{"ships_carrier_access_without_carriers", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "carrier_docking_access": []string{"all"}})},
		{"stations_carrier_access_unknown_word", "", map[string]any{"reference_system": "Sol", "include_fleet_carriers": true, "carrier_docking_access": []string{"Squadron Friends"}}},
		{"stations_carrier_access_not_a_list", "", map[string]any{"reference_system": "Sol", "include_fleet_carriers": true, "carrier_docking_access": "all"}},
		// The order and the visit limits of the station searches: the schema
		// refuses an order of another search, one that needs a commodity in a
		// tool that takes none, and an end below 0; the tool the two a rare
		// goods search has no figure for; and the domain the rest.
		{"stations_sort_by_without_sort_direction", "", map[string]any{"reference_system": "Sol", "sort_by": "visits_6h"}},
		{"stations_sort_by_price", "", map[string]any{"reference_system": "Sol", "sort_by": "price"}},
		{"stations_sort_by_of_systems", "", map[string]any{"reference_system": "Sol", "sort_by": "population", "sort_direction": "descending"}},
		{"stations_sort_by_economy_share_without_sort_name", "", map[string]any{"reference_system": "Sol", "sort_by": "economy_share", "sort_direction": "descending"}},
		{"stations_sort_name_without_sort_by", "", map[string]any{"reference_system": "Sol", "sort_name": "Refinery"}},
		{"stations_visits_without_an_end", "", map[string]any{"reference_system": "Sol", "visits": []any{map[string]any{"figure": "visits_6h"}}}},
		{"stations_visits_unknown_figure", "", map[string]any{"reference_system": "Sol", "visits": []any{map[string]any{"figure": "visits_1h", "min": 1}}}},
		{"market_sort_by_quantity_without_sort_direction", "find_commodity_markets", market(map[string]any{"sort_by": "quantity"})},
		{"market_rare_goods_by_quantity", "find_commodity_markets", rareGoods(map[string]any{"sort_by": "quantity", "sort_direction": "descending"})},
		{"market_visits_least_above_most", "find_commodity_markets", market(map[string]any{"visits": []any{map[string]any{"figure": "visits_6h", "min": 20, "max": 5}}})},
		{"rare_goods_visits_below_0", "find_commodity_markets", rareGoods(map[string]any{"visits": []any{map[string]any{"figure": "visits_6h", "min": -1}}})},
		{"ships_sort_name_beside_another_order", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "sort_by": "name", "sort_direction": "ascending", "sort_name": "Refinery"})},
		{"ships_visits_figure_twice", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"},
			"visits": []any{map[string]any{"figure": "visits_6h", "min": 5}, map[string]any{"figure": "visits_6h", "max": 20}}})},
		{"ships_visits_fraction_of_a_count", shipsTool, ships(map[string]any{"ships": []string{"Anaconda"}, "visits": []any{map[string]any{"figure": "visits_6h", "max": 1.5}}})},
		{"station_market_sort_by", marketTool, stationMarket(map[string]any{"sort_by": "distance"})},
		{"station_market_carrier_access", marketTool, stationMarket(map[string]any{"include_fleet_carriers": true, "carrier_docking_access": []string{"all"}})},
		{"system_factions_system_not_a_string", "system_factions", map[string]any{"system": 5}},
		{"system_factions_unknown_property", "system_factions", map[string]any{"system": "Sol", "limit": 5}},
		{"stars_no_reference_system", starsTool, map[string]any{"kinds": []string{"neutron_star"}}},
		{"stars_unknown_kind", starsTool, stars(map[string]any{"kinds": []string{"Neutron Star"}})},
		{"stars_kinds_not_a_list", starsTool, stars(map[string]any{"kinds": "neutron_star"})},
		{"stars_main_star_only_not_a_boolean", starsTool, stars(map[string]any{"main_star_only": "yes"})},
		{"stars_zero_arrival", starsTool, stars(map[string]any{"max_arrival_ls": 0})},
		{"stars_zero_distance", starsTool, stars(map[string]any{"max_distance_ly": 0})},
		{"stars_scoopable_only", starsTool, stars(map[string]any{"scoopable_only": true})},
		{"stars_too_many_spectral_classes", starsTool, stars(map[string]any{"spectral_class": []string{"M0", "M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9", "K0"}})},
		// The orders of a star search are its own: one that only a body search
		// has is outside its schema.
		{"stars_sort_by_of_bodies", starsTool, stars(map[string]any{"sort_by": "gravity_g", "sort_direction": "descending"})},
		{"stars_sort_by_without_sort_direction", starsTool, stars(map[string]any{"sort_by": "solar_masses"})},
		{"stars_sort_by_ring_hotspots_without_sort_name", starsTool, stars(map[string]any{"sort_by": "ring_hotspots", "sort_direction": "descending"})},
		{"stars_sort_name_beside_another_order", starsTool, stars(map[string]any{"sort_by": "solar_masses", "sort_direction": "descending", "sort_name": "Painite"})},
		{"station_market_no_station_name", marketTool, map[string]any{"reference_system": "Sol"}},
		{"station_market_station_name_not_a_string", marketTool, stationMarket(map[string]any{"station_name": 5})},
		// A name of only spaces passes the schema and is refused by the
		// domain, before the player's system or Spansh is asked.
		{"station_market_station_name_blank", marketTool, stationMarket(map[string]any{"station_name": "   "})},
		{"station_market_limit_zero", marketTool, stationMarket(map[string]any{"limit": 0})},
		{"station_market_limit_above_max", marketTool, stationMarket(map[string]any{"limit": search.MaxMarketEntries + 1})},
		{"station_market_negative_page", marketTool, stationMarket(map[string]any{"page": -1})},
		{"station_market_unknown_property", marketTool, stationMarket(map[string]any{"max_distance_ly": 10})},
		// The empty name means the player's system, which this server
		// cannot read; the range below the least is refused by the schema.
		{"system_distance_empty_from", distanceTool, map[string]any{"from_system": "", "to_system": "Colonia"}},
		{"system_distance_range_below_minimum", distanceTool, map[string]any{"from_system": "Sol", "to_system": "Colonia", "jump_range_ly": 0.5}},
		// A new route says whether it may use neutron stars and where it goes.
		{"plan_route_no_choice_on_neutron_stars", routeTool, route(map[string]any{"use_neutron_stars": nil})},
		{"plan_route_no_to_system", routeTool, route(map[string]any{"to_system": nil})},
		{"plan_route_no_from_system", routeTool, route(map[string]any{"from_system": nil})},
		{"plan_route_plot_id_with_to_system", routeTool, map[string]any{"plot_id": "EXAMPLE-1", "to_system": "Maia"}},
		{"plan_route_plot_id_that_is_none", routeTool, map[string]any{"plot_id": "EXAMPLE/1"}},
		{"plan_route_range_and_optimal_mass", routeTool, route(map[string]any{"max_jump_range_ly": 60})},
		{"plan_route_unknown_drive", routeTool, route(map[string]any{"drive": "9A"})},
		{"plan_route_mass_below_zero", routeTool, route(map[string]any{"unladen_mass_t": -400})},
		{"plan_route_fractional_cargo", routeTool, route(map[string]any{"cargo_t": 1.5})},
		{"plan_route_unknown_style", routeTool, route(map[string]any{"route_style": "shortest"})},
		{"plan_route_grade_without_injections", routeTool, route(map[string]any{"fsd_injection_grade": "premium"})},
		{"plan_route_supercharged_without_neutron_stars", routeTool, route(map[string]any{"use_neutron_stars": false, "already_supercharged": true})},
		{"plan_route_least_fuel_of_the_whole_tank", routeTool, route(map[string]any{"min_fuel_left_t": 32})},
		{"plan_route_limit_above_max", routeTool, route(map[string]any{"limit": search.MaxRouteStops + 1})},
		{"plan_route_ship_that_cannot_be_read", routeTool, route(map[string]any{"fuel_capacity_t": nil})},
	}
	// The cases with no starting system: searches from the player's system.
	noSystem := map[string]bool{
		"no_reference_system":         true,
		"bodies_no_reference_system":  true,
		"systems_no_reference_system": true,
		"stars_no_reference_system":   true,
		"system_distance_empty_from":  true,
		"plan_route_no_from_system":   true,
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, appSet())
		cs, _ := connectTo(t, srv, p)
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				tool := c.tool
				if tool == "" {
					tool = "find_stations"
				}
				res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: c.args})
				if err == nil && !res.IsError {
					t.Errorf("the call was accepted: %s", describe(res))
				}
				if noSystem[c.name] {
					if err != nil {
						t.Fatalf("a search with no system named is a protocol error: %v", err)
					}
					if text := describe(res); !strings.Contains(text, flagName) || !strings.Contains(text, "No ") {
						t.Errorf("a search with no system named, on a missing journal folder, does not name %s: %s", flagName, text)
					}
				}
				if n := srv.Requests(); n != 0 {
					t.Fatalf("%d requests reached Spansh, want none", n)
				}
			})
		}
	})
}

// TestNoRequestBeforeFirstToolCall checks that building the server, the
// handshake and listing the tools send nothing to Spansh, and that the
// first tool call does.
func TestNoRequestBeforeFirstToolCall(t *testing.T) {
	sc := scenarios.All()[0]
	set, err := scenarios.Set(sc.ID)
	if err != nil {
		t.Fatal(err)
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replay(t, set)
		cs, _ := connectTo(t, srv, p)
		listTools(t, cs)
		if n := srv.Requests(); n != 0 {
			t.Fatalf("%d requests reached Spansh before the first tool call, want none", n)
		}
		mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
		if srv.Requests() == 0 {
			t.Error("the first tool call sent no request to Spansh")
		}
	})
}

func describe(res *mcp.CallToolResult) string {
	if len(res.Content) == 1 {
		if tc, ok := res.Content[0].(*mcp.TextContent); ok {
			return tc.Text
		}
	}
	return fmt.Sprintf("%+v", res)
}
