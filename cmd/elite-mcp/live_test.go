package main

import (
	"errors"
	"flag"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// live turns on TestLiveScenarios, TestLiveFromCurrentSystem and
// TestLiveLooserNames, which call the real Spansh API, read-only, through a
// built program:
//
//	go build -o bin/elite-mcp.exe ./cmd/elite-mcp
//	go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe
//	go test ./cmd/elite-mcp -run '^TestLiveFromCurrentSystem$' -v -args -live -exe=bin/elite-mcp.exe
//	go test ./cmd/elite-mcp -run '^TestLiveLooserNames$' -v -args -live -exe=bin/elite-mcp.exe
var live = flag.Bool("live", false, "run the live scenarios against the real Spansh API; needs -exe")

// livePause is how long TestLiveScenarios waits between stopping one program
// and starting the next. Each process paces its own requests, but nothing
// paces two processes, so without it the new one's first request could
// follow the old one's last by less than upstream.DefaultMinInterval. The
// archtest rules forbid this package to import upstream, so the value is
// written out here.
const livePause = time.Second

// TestLiveScenarios asks the owner's search questions of the built program,
// with its default settings, against the real Spansh: every scenario of
// liveSearchScenarios on the newest protocol path from one process, then S1
// on the older path from a second.
// Each answer must pass its scenario's Check, and have at least one row where
// the scenario wants rows. It logs how long each call took, and mcptest logs
// how long each process took to answer its first request.
//
// If Spansh answers differently from the verified research, this test fails.
// Do not change a scenario's Check, a verification rule or a golden file to
// make it pass: report what was asked and what came back.
func TestLiveScenarios(t *testing.T) {
	if !*live || *exe == "" {
		t.Skip("calls the real Spansh API through a built program; run with -args -live -exe=bin/elite-mcp.exe")
	}

	// One process for every scenario on the newest path, so the value lists
	// and system lookups it keeps are fetched once.
	proc := mcptest.Start(t, serverProgram(t))
	cs := proc.Connect(mcptest.Newest)
	for _, sc := range liveSearchScenarios() {
		t.Run(sc.ID, func(t *testing.T) { askLive(t, proc, cs, sc) })
	}
	if err := proc.Stop(); err != nil {
		t.Fatalf("%v\nstderr:\n%s", err, proc.Stderr())
	}

	time.Sleep(livePause)

	sc := scenarioByID(t, "S1")
	older := mcptest.Start(t, serverProgram(t))
	ocs := older.Connect(mcptest.Older)
	t.Run(sc.ID+"_older", func(t *testing.T) { askLive(t, older, ocs, sc) })
	if err := older.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, older.Stderr())
	}
}

// liveSearchScenarios are the scenarios TestLiveScenarios asks: every one
// without a journal folder. That test runs the program with its default
// settings, which read the real journal folder, and logs whole answers,
// which is right for public Spansh data and wrong for the player's own. A
// scenario with a journal folder is left out of this loop, not started and
// skipped, so the output has no line for it: a state scenario is asked of
// the real journals by the state live test, which prints no answer, and a
// search asked from the player's system, such as S6, would send the real
// player's system to Spansh; TestLiveFromCurrentSystem asks those from a
// folder of our own.
func liveSearchScenarios() []scenarios.Scenario {
	var out []scenarios.Scenario
	for _, sc := range scenarios.All() {
		if sc.Journals == "" {
			out = append(out, sc)
		}
	}
	return out
}

// TestSearchLiveTestLeavesStateScenariosOut checks that the search tools'
// live test asks every scenario that has no journal folder and none that
// has one, and that both kinds exist, among them a search asked from the
// player's system: a scenario with a recorded set and a journal folder.
func TestSearchLiveTestLeavesStateScenariosOut(t *testing.T) {
	asked := map[string]bool{}
	for _, sc := range liveSearchScenarios() {
		asked[sc.ID] = true
	}
	searches, withFolder, fromPlayer := 0, 0, 0
	for _, sc := range scenarios.All() {
		switch {
		case sc.Journals != "":
			withFolder++
			if sc.HasSet() {
				fromPlayer++
			}
			if asked[sc.ID] {
				t.Errorf("%s has a journal folder and is asked by the search tools' live test, which runs the program on the real journal folder and logs whole answers", sc.ID)
			}
		default:
			searches++
			if !asked[sc.ID] {
				t.Errorf("%s has no journal folder and is not asked by the search tools' live test", sc.ID)
			}
		}
	}
	if searches == 0 || withFolder == 0 || fromPlayer == 0 {
		t.Errorf("%d scenarios without a journal folder, %d with one, %d of them with a recorded set too; want some of each",
			searches, withFolder, fromPlayer)
	}
}

// currentSystemLiveTools are the tools TestLiveFromCurrentSystem asks, beside
// S6 and D3, which cover find_stations and system_distance: each by the Sol
// scenario of the tool with its starting system left out.
var currentSystemLiveTools = []string{"find_commodity_markets", "find_ships_and_modules", "find_bodies", "find_systems", "find_stars"}

// liveAsk is one call TestLiveFromCurrentSystem makes: the scenario, and the
// name of its subtest.
type liveAsk struct {
	name string
	sc   scenarios.Scenario
}

// liveFromCurrentSystem returns the calls TestLiveFromCurrentSystem makes, in
// order: S6 and D3 by their ids, then, by the name of its tool, each of
// currentSystemLiveTools as scenarios.FromThePlayersSystem gives it.
func liveFromCurrentSystem(t *testing.T) []liveAsk {
	t.Helper()
	out := []liveAsk{{"S6", scenarioByID(t, "S6")}, {"D3", scenarioByID(t, "D3")}}
	byTool := map[string]scenarios.Scenario{}
	for _, sc := range scenarios.FromThePlayersSystem() {
		byTool[sc.Tool] = sc
	}
	for _, tool := range currentSystemLiveTools {
		sc, ok := byTool[tool]
		if !ok {
			t.Fatalf("scenarios gives no call of %s from the player's system", tool)
		}
		out = append(out, liveAsk{tool, sc})
	}
	return out
}

// TestLiveFromCurrentSystem asks the built program, against the real Spansh,
// the searches that name no system: S6, D3, and the Sol scenario of each of
// the five other search tools with its starting system left out, on the
// newest protocol path, from one process. The program is given a journal
// folder of our own, never the real one: current_system, whose player is in
// Sol, written moved in time so that its questions are asked now. So the
// player's system sent to Spansh is Sol, from our own folder. Each answer
// must pass its scenario's Check, which also requires that the search
// started from the player's system. The folder is ours and the data
// Spansh's, so the answers are logged as TestLiveScenarios logs them, with
// how long each call took.
//
// If Spansh answers differently from the recordings, this test fails. Do not
// change a scenario's Check, a verification rule or a golden file to make it
// pass: report what was asked and what came back.
func TestLiveFromCurrentSystem(t *testing.T) {
	if !*live || *exe == "" {
		t.Skip("calls the real Spansh API through a built program; run with -args -live -exe=bin/elite-mcp.exe")
	}
	asks := liveFromCurrentSystem(t)
	dir := movedJournals(t, asks[0].sc)
	proc := mcptest.Start(t, serverProgram(t, journalDirArg(dir)))
	cs := proc.Connect(mcptest.Newest)
	for _, a := range asks {
		t.Run(a.name, func(t *testing.T) { askLive(t, proc, cs, a.sc) })
	}
	if err := proc.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
	}
}

// TestLiveFromCurrentSystemAsksEveryTool checks, without a flag, what
// TestLiveFromCurrentSystem asks: one call for each of the seven tools that
// start from a system, each a search with a recorded set and no LiveCheck,
// asked against one folder of our own, so that one program answers them all
// and no call needs the real journal folder.
func TestLiveFromCurrentSystemAsksEveryTool(t *testing.T) {
	asks := liveFromCurrentSystem(t)
	var names, tools []string
	for _, a := range asks {
		names = append(names, a.name)
		tools = append(tools, a.sc.Tool)
		if !a.sc.HasSet() || a.sc.LiveCheck != nil {
			t.Errorf("%s: a set %v and a LiveCheck %v; want a set and no LiveCheck", a.name, a.sc.HasSet(), a.sc.LiveCheck != nil)
		}
		if a.sc.Journals == "" || a.sc.Journals != asks[0].sc.Journals {
			t.Errorf("%s is asked against the folder %q, want %q, the one S6 is asked against", a.name, a.sc.Journals, asks[0].sc.Journals)
		}
	}
	wantNames := append([]string{"S6", "D3"}, currentSystemLiveTools...)
	if !slices.Equal(names, wantNames) {
		t.Errorf("the subtests are %v, want %v", names, wantNames)
	}
	var wantTools []string
	for _, sc := range scenarios.FromThePlayersSystem() {
		wantTools = append(wantTools, sc.Tool)
	}
	slices.Sort(tools)
	slices.Sort(wantTools)
	if len(wantTools) != 7 || !slices.Equal(tools, wantTools) {
		t.Errorf("the calls are of %v, want one of each of the seven tools that start from a system, %v", tools, wantTools)
	}
}

// askLive makes sc's call, logs how long it took, and checks the answer. An
// answer without rows, such as a distance, is logged whole: it is one figure.
func askLive(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession, sc scenarios.Scenario) {
	t.Helper()
	got, took := callScenario(t, proc, cs, sc)
	if sc.HasRows() {
		t.Logf("%s for %s answered in %v with %d rows of %v", sc.Tool, sc.ID, took, len(sc.Rows(got)), got["total"])
	} else {
		t.Logf("%s for %s answered in %v: %v", sc.Tool, sc.ID, took, got)
	}
	checkAnswer(t, sc, got)
}

// looserNameCall is one call TestLiveLooserNames makes: the name of its
// subtest, the tool and its arguments, and the check of the answer.
type looserNameCall struct {
	name  string
	tool  string
	args  map[string]any
	check func(got map[string]any) error
}

// looserNameCalls are the calls TestLiveLooserNames makes, in order. Each
// names its reference system, Sol, so the program reads no journal file
// for it. The two module calls ask with the tool's default age.
func looserNameCalls() []looserNameCall {
	module := func(name string) map[string]any {
		return map[string]any{
			"reference_system": "Sol",
			"modules":          []any{map[string]any{"name": name, "class": 5, "rating": "A"}},
		}
	}
	return []looserNameCall{
		{
			name: "void_opals",
			tool: "find_commodity_markets",
			args: map[string]any{"reference_system": "Sol", "commodity": "Void Opals", "intent": "sell"},
			check: func(got map[string]any) error {
				return answerNames(got, "commodity", "Void Opal")
			},
		},
		{
			name:  "fsd",
			tool:  "find_ships_and_modules",
			args:  module("FSD"),
			check: func(got map[string]any) error { return everyOfferIs(got, "Frame Shift Drive", 5, "A") },
		},
		{
			name:  "fsd_sco",
			tool:  "find_ships_and_modules",
			args:  module("FSD (SCO)"),
			check: func(got map[string]any) error { return everyOfferIs(got, "Frame Shift Drive (SCO)", 5, "A") },
		},
	}
}

// TestLiveLooserNames asks the built program, against the real Spansh, the
// three names a search now reads more loosely: the commodity Void Opals,
// with a final s Spansh's name lacks; and the modules FSD and FSD (SCO),
// read as Frame Shift Drive. It starts the program as TestLiveScenarios
// does, with a journal folder of its own where no folder is, and every call
// names its reference system, so no journal file is read. Each answer must
// be no error and pass its call's check; both module calls must have at
// least one row. It logs how long each call took and how many rows its
// answer had, and nothing else of an answer.
//
// If Spansh answers differently, this test fails. Do not widen a call to
// make it pass: report what was asked.
func TestLiveLooserNames(t *testing.T) {
	if !*live || *exe == "" {
		t.Skip("calls the real Spansh API through a built program; run with -args -live -exe=bin/elite-mcp.exe")
	}

	// Another live test's program may have just stopped, and nothing paces
	// two processes.
	time.Sleep(livePause)

	proc := mcptest.Start(t, serverProgram(t))
	cs := proc.Connect(mcptest.Newest)
	for _, c := range looserNameCalls() {
		t.Run(c.name, func(t *testing.T) {
			sc := scenarios.Scenario{ID: c.name, Tool: c.tool, Args: c.args}
			got, took := callScenario(t, proc, cs, sc)
			t.Logf("%s for %s answered in %v with %d rows", c.tool, c.name, took, len(sc.Rows(got)))
			if err := c.check(got); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
		})
	}
	if err := proc.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
	}
}

// answerNames reports an error unless the answer's field is want.
func answerNames(got map[string]any, field, want string) error {
	if name, _ := got[field].(string); name != want {
		return fmt.Errorf("the answer's %s is %q, want %q", field, name, want)
	}
	return nil
}

// everyOfferIs reports an error unless the answer, of find_ships_and_modules,
// has at least one station and every module offer of every station is named
// name, of the class and rating given. It names no station in its error.
func everyOfferIs(got map[string]any, name string, class float64, rating string) error {
	rows, _ := got["stations"].([]any)
	if len(rows) == 0 {
		return errors.New("the answer has no stations; want at least one")
	}
	for i, r := range rows {
		row, _ := r.(map[string]any)
		offers, _ := row["modules"].([]any)
		if len(offers) == 0 {
			return fmt.Errorf("station %d has no module offer", i)
		}
		for j, o := range offers {
			offer, _ := o.(map[string]any)
			n, _ := offer["name"].(string)
			c, _ := offer["class"].(float64)
			r, _ := offer["rating"].(string)
			if n != name || c != class || r != rating {
				return fmt.Errorf("offer %d of station %d is %q of class %v and rating %q, want %q of class %v and rating %q",
					j, i, n, c, r, name, class, rating)
			}
		}
	}
	return nil
}

// TestLiveLooserNamesChecks checks, without a flag, the checks
// TestLiveLooserNames applies to its answers, on made-up answers: each
// passes a right answer and fails a wrong one, and each call names Sol as
// its reference system, so no call reads a journal file.
func TestLiveLooserNamesChecks(t *testing.T) {
	offer := func(name string, class float64, rating string) map[string]any {
		return map[string]any{"name": name, "class": class, "rating": rating}
	}
	stations := func(rows ...[]any) map[string]any {
		var out []any
		for _, offers := range rows {
			out = append(out, map[string]any{"modules": offers})
		}
		return map[string]any{"stations": out}
	}
	fsd := offer("Frame Shift Drive", 5, "A")
	sco := offer("Frame Shift Drive (SCO)", 5, "A")
	cases := []struct {
		name string
		call string
		got  map[string]any
		ok   bool
	}{
		{"commodity_right", "void_opals", map[string]any{"commodity": "Void Opal"}, true},
		{"commodity_as_typed", "void_opals", map[string]any{"commodity": "Void Opals"}, false},
		{"commodity_missing", "void_opals", map[string]any{}, false},
		{"fsd_right", "fsd", stations([]any{fsd}, []any{fsd}), true},
		{"fsd_no_rows", "fsd", stations(), false},
		{"fsd_another_model", "fsd", stations([]any{fsd}, []any{sco}), false},
		{"fsd_another_class", "fsd", stations([]any{offer("Frame Shift Drive", 4, "A")}), false},
		{"fsd_no_offer", "fsd", stations([]any{}), false},
		{"fsd_sco_right", "fsd_sco", stations([]any{sco}), true},
		{"fsd_sco_plain_drive", "fsd_sco", stations([]any{fsd}), false},
		{"fsd_sco_another_rating", "fsd_sco", stations([]any{offer("Frame Shift Drive (SCO)", 5, "B")}), false},
	}
	calls := map[string]looserNameCall{}
	var names []string
	for _, c := range looserNameCalls() {
		calls[c.name] = c
		names = append(names, c.name)
		if system, _ := c.args["reference_system"].(string); system != "Sol" {
			t.Errorf("%s names the reference system %q, want Sol", c.name, system)
		}
	}
	if want := []string{"void_opals", "fsd", "fsd_sco"}; !slices.Equal(names, want) {
		t.Errorf("the calls are %v, want %v", names, want)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			call, ok := calls[c.call]
			if !ok {
				t.Fatalf("no call %q", c.call)
			}
			if err := call.check(c.got); (err == nil) != c.ok {
				t.Errorf("check = %v, want ok %v", err, c.ok)
			}
		})
	}
}
