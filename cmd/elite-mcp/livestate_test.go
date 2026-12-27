package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// readJournal turns on TestLiveState, which asks the state tools of the
// built program, with its default settings, about the real journal folder of
// this PC, read-only:
//
//	go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp
//	go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe
var readJournal = flag.Bool("journal", false, "ask the state tools about the real journal folder of this PC, read-only; needs -exe")

// folderNotFound is all TestLiveState says when the program could not use
// the journal folder. A validator tells by it that the step could not run,
// which is not a failed answer.
const folderNotFound = "journal folder not found"

// TestLiveState asks every scenario that has a LiveCheck of the built
// program, started with its default settings so that it reads the real
// journal folder, on the newest protocol path, from one process. A scenario
// that takes its ship from the folder is asked in two calls: first
// scenarios.ShipListTool with no argument, then its own call with the
// arguments LiveArgs gives from that answer, so that it never asks about
// the hand-built folder's ship.
//
// The journals are private. The test never prints an answer, any part of
// one, the id the first call gives, an error text or the program's stderr:
// for each scenario it logs the id, the tool, how long its calls took and
// pass or fail, and on a failure the name of each failed check and field, or
// a word of its own. When a call comes back as an error result that names
// the journal folder flag, which only a folder problem's text does, it stops
// and fails with the words of folderNotFound.
func TestLiveState(t *testing.T) {
	if !*readJournal || *exe == "" {
		t.Skip("reads the real journal folder through a built program; run with -args -journal -exe=bin/elite-mcp-dev.exe")
	}
	proc := startLiveState(t, defaultFolderProgram(t))
	cs := proc.Connect(mcptest.Newest)
	for _, sc := range liveStateScenarios() {
		stop := false
		t.Run(sc.ID, func(t *testing.T) { askLiveState(t, cs, sc, &stop) })
		if stop {
			break
		}
	}
	if err := proc.Stop(); err != nil {
		t.Error("the program did not exit cleanly after its stdin closed")
	}
}

// startLiveState starts prog as TestLiveState does: so that its stderr is
// never printed, when it fails to connect or exit as when it passes.
func startLiveState(tb testing.TB, prog mcptest.Program) *mcptest.Process {
	tb.Helper()
	prog.Private = true
	return mcptest.Start(tb, prog)
}

// liveStateScenarios are the scenarios TestLiveState asks: every one with a
// LiveCheck.
func liveStateScenarios() []scenarios.Scenario {
	var out []scenarios.Scenario
	for _, sc := range scenarios.All() {
		if sc.LiveCheck != nil {
			out = append(out, sc)
		}
	}
	return out
}

// TestLiveStateNeverRunsASearch checks, without a flag, that TestLiveState,
// which runs the program on the real journal folder and the real Spansh,
// asks no scenario that could send the real player's system to Spansh:
// none that has a recorded set, as S6 and D3 do, and none whose tool is a
// search's, the tool of a scenario that has one. Each scenario it asks has a
// journal folder; and scenarios with both a recorded set and a journal
// folder exist, so the check looks at something. The first call of a
// scenario that takes its ship from the folder is to a state tool, never a
// search's.
func TestLiveStateNeverRunsASearch(t *testing.T) {
	searchTools := map[string]bool{}
	both := 0
	for _, sc := range scenarios.All() {
		if !sc.HasSet() {
			continue
		}
		searchTools[sc.Tool] = true
		if sc.Journals != "" {
			both++
		}
	}
	if both == 0 {
		t.Error("no scenario has both a recorded set and a journal folder, so this check looks at nothing")
	}
	if searchTools[scenarios.ShipListTool] {
		t.Errorf("the first call of a scenario that takes its ship from the folder is to %s, a search tool", scenarios.ShipListTool)
	}
	scs := liveStateScenarios()
	if len(scs) == 0 {
		t.Fatal("no scenario has a LiveCheck")
	}
	firstCalls := 0
	for _, sc := range scs {
		if sc.ShipFromFolder {
			firstCalls++
		}
		if sc.HasSet() {
			t.Errorf("%s has a recorded set and is asked by the state live test, which would send the real player's system to Spansh", sc.ID)
		}
		if searchTools[sc.Tool] {
			t.Errorf("%s calls %s, a search tool, and is asked by the state live test", sc.ID, sc.Tool)
		}
		if sc.Journals == "" {
			t.Errorf("%s has no journal folder and is asked by the state live test", sc.ID)
		}
	}
	// The first call is to a tool some state scenario asks: a state tool.
	if firstCalls == 0 {
		t.Error("no scenario takes its ship from the folder, so the first call is not looked at")
	}
	if !slices.ContainsFunc(scs, func(sc scenarios.Scenario) bool { return sc.Tool == scenarios.ShipListTool }) {
		t.Errorf("no scenario the state live test asks calls %s, the tool of the first call", scenarios.ShipListTool)
	}
}

// askLiveState makes sc's call and reports it as judgeLive words it. For a
// scenario that takes its ship from the folder, it first calls
// scenarios.ShipListTool, and makes sc's call with the arguments liveArgs
// gives from that answer; a first call that fails is reported in its place.
// It sets stop when the journal folder could not be used, after which no
// other scenario is asked.
func askLiveState(t *testing.T, cs *mcp.ClientSession, sc scenarios.Scenario, stop *bool) {
	start := time.Now()
	args := sc.Args
	if sc.ShipFromFolder {
		res, err := cs.CallTool(callContext(t), &mcp.CallToolParams{Name: scenarios.ShipListTool, Arguments: map[string]any{}})
		var failed *liveVerdict
		if args, failed = liveArgs(sc, res, err, time.Since(start)); failed != nil {
			reportLive(t, *failed, stop)
			return
		}
	}
	res, err := cs.CallTool(callContext(t), &mcp.CallToolParams{Name: sc.Tool, Arguments: args})
	reportLive(t, judgeLive(sc, res, err, time.Since(start)), stop)
}

// reportLive logs v's line and fails the test as v says. It sets stop when
// the journal folder could not be used.
func reportLive(t *testing.T, v liveVerdict, stop *bool) {
	t.Log(v.line)
	if v.folderUnusable {
		*stop = true
		t.Fatal(folderNotFound)
	}
	for _, f := range v.failures {
		t.Error(f)
	}
}

// liveArgs judges the result of the first call of sc, a scenario that takes
// its ship from the folder, or the error of that call, and returns the
// arguments of sc's own call, as sc.LiveArgs gives them from the answer,
// decoded with its numbers whole so that an id is passed on without loss.
// When the first call fails, it returns instead what TestLiveState prints of
// sc, worded as judgeLive words a failed call: a folder problem with the
// words of folderNotFound, anything else with a word of this test's own.
// Nothing of the answer, of the id or of an error's text reaches the words.
func liveArgs(sc scenarios.Scenario, res *mcp.CallToolResult, callErr error, took time.Duration) (map[string]any, *liveVerdict) {
	fail := func(reason, failure string) (map[string]any, *liveVerdict) {
		return nil, &liveVerdict{line: liveHead(sc, took) + " fail: " + reason, failures: []string{failure}}
	}
	if callErr != nil {
		return fail("first_call_protocol_error", "the first call, to "+scenarios.ShipListTool+", failed with a protocol error")
	}
	text, isText := oneText(res)
	if res.IsError {
		if isText && strings.Contains(text, journalDirFlag) {
			_, v := fail("journal_folder", folderNotFound)
			v.folderUnusable = true
			return nil, v
		}
		return fail("first_call_error_result", "the first call, to "+scenarios.ShipListTool+", returned an error result")
	}
	var answer map[string]any
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	if !isText || dec.Decode(&answer) != nil || answer == nil {
		return fail("first_call_not_a_json_object", "the first call's answer is not one text block holding a JSON object")
	}
	args, err := sc.LiveArgs(answer)
	if err != nil {
		return fail("first_call_gives_no_usable_ship_id", "the first call's answer names a ship by an id that is not a whole number of 0 or more")
	}
	return args, nil
}

// liveHead is how TestLiveState's line about sc begins: the scenario's id
// and tool, and how long its calls took.
func liveHead(sc scenarios.Scenario, took time.Duration) string {
	return fmt.Sprintf("live state: %s %s %v", sc.ID, sc.Tool, took.Round(time.Millisecond))
}

// liveVerdict is everything TestLiveState prints of one call, and whether
// the journal folder could not be used. It never holds a value of the
// answer nor a word of an error's text.
type liveVerdict struct {
	line           string   // the one line logged
	failures       []string // what is reported as failing, in this test's own words
	folderUnusable bool     // an error result named the journal folder flag
}

// judgeLive judges the result of sc's call, or the error of the call, and
// words what TestLiveState prints of it. Only names this package's code or
// the scenarios chose reach the words: the scenario's id and tool, the time
// the call took, and the check and field of each finding.
func judgeLive(sc scenarios.Scenario, res *mcp.CallToolResult, callErr error, took time.Duration) liveVerdict {
	head := liveHead(sc, took)
	fail := func(reason string, failures ...string) liveVerdict {
		return liveVerdict{line: head + " fail: " + reason, failures: failures}
	}
	if callErr != nil {
		return fail("protocol_error", "the call failed with a protocol error")
	}
	text, isText := oneText(res)
	if res.IsError {
		if isText && strings.Contains(text, journalDirFlag) {
			v := fail("journal_folder", folderNotFound)
			v.folderUnusable = true
			return v
		}
		return fail("error_result", "the call returned an error result")
	}
	var got map[string]any
	if !isText || json.Unmarshal([]byte(text), &got) != nil || got == nil {
		return fail("not_a_json_object", "the answer is not one text block holding a JSON object")
	}
	findings := sc.LiveCheck(got)
	if len(findings) == 0 {
		return liveVerdict{line: head + " pass"}
	}
	names := make([]string, len(findings))
	for i, f := range findings {
		names[i] = f.String()
	}
	return fail(strings.Join(names, ", "), "the answer fails its live checks: "+strings.Join(names, ", "))
}

// oneText returns the text of a result that is one text block.
func oneText(res *mcp.CallToolResult) (string, bool) {
	if res == nil || len(res.Content) != 1 {
		return "", false
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		return "", false
	}
	return tc.Text, true
}

// printedMarker is in every value of the answers TestLiveStatePrintsNoValue
// hands judgeLive; nothing it prints may hold it.
const printedMarker = "MARKER"

// TestLiveStatePrintsNoValue proves, without a flag, that TestLiveState
// cannot print a value of the player's journals:
//
//   - failed_checks: every LiveCheck runs, with the function that words what
//     is printed, on an answer whose every text is a marker, made to fail
//     each check in turn; no marker is in anything printed.
//   - error_results: an error result, a protocol error and an answer that
//     is not JSON, each carrying a marker, print no marker; an error result
//     that names the flag prints folderNotFound and nothing of its text.
//   - first_call: for each scenario that takes its ship from the folder, the
//     first call's answer gives the id the call is made with, whole, and a
//     first call that fails, carrying a marker or the id, prints neither; one
//     that names the flag prints folderNotFound and nothing of its text.
//   - child_that_fails: a child started as TestLiveState starts its child,
//     which writes a marker to its stderr and fails, prints no marker.
func TestLiveStatePrintsNoValue(t *testing.T) {
	scs := liveStateScenarios()
	if len(scs) == 0 {
		t.Fatal("no scenario has a LiveCheck")
	}

	t.Run("failed_checks", func(t *testing.T) {
		for _, sc := range scs {
			if v := judgeLive(sc, answerOf(t, markedAnswer()), nil, time.Second); len(v.failures) != 0 || v.line != "live state: "+sc.ID+" "+sc.Tool+" 1s pass" {
				t.Fatalf("%s: the marked answer that should pass does not: %q %q", sc.ID, v.line, v.failures)
			}
			failed := map[string]bool{}
			for _, broken := range brokenAnswers() {
				v := judgeLive(sc, answerOf(t, broken), nil, time.Second)
				printed := v.line + "\n" + strings.Join(v.failures, "\n")
				if strings.Contains(printed, printedMarker) {
					t.Errorf("%s: a value of the answer is printed: %s", sc.ID, printed)
				}
				if len(v.failures) > 0 {
					failed[v.line] = true
				}
			}
			// Each check fails in at least one of the broken answers: a
			// rule that a value can break, and one about a part left out.
			if len(failed) < 2 {
				t.Errorf("%s: the broken answers failed its live checks in %d ways, want at least 2", sc.ID, len(failed))
			}
		}
	})

	t.Run("error_results", func(t *testing.T) {
		sc := scs[0]
		text := func(s string, isError bool) *mcp.CallToolResult {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}, IsError: isError}
		}
		cases := []struct {
			name     string
			res      *mcp.CallToolResult
			err      error
			unusable bool
		}{
			{name: "folder_problem", res: text(printedMarker+" folder; start with "+journalDirFlag+" "+printedMarker, true), unusable: true},
			{name: "other_error_result", res: text(printedMarker+" went wrong", true)},
			{name: "protocol_error", err: fmt.Errorf("%s in the output schema", printedMarker)},
			{name: "not_json", res: text(printedMarker, false)},
			{name: "two_blocks", res: &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: printedMarker}, &mcp.TextContent{Text: printedMarker}}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				v := judgeLive(sc, tc.res, tc.err, time.Second)
				printed := v.line + "\n" + strings.Join(v.failures, "\n")
				if strings.Contains(printed, printedMarker) {
					t.Errorf("the error's text is printed: %s", printed)
				}
				if len(v.failures) == 0 {
					t.Errorf("the call passes: %s", v.line)
				}
				if v.folderUnusable != tc.unusable {
					t.Errorf("folder unusable = %v, want %v", v.folderUnusable, tc.unusable)
				}
				if tc.unusable && (len(v.failures) != 1 || v.failures[0] != folderNotFound) {
					t.Errorf("failures = %q, want only %q", v.failures, folderNotFound)
				}
			})
		}
	})

	t.Run("first_call", func(t *testing.T) {
		var firsts []scenarios.Scenario
		for _, sc := range scs {
			if sc.ShipFromFolder {
				firsts = append(firsts, sc)
			}
		}
		if len(firsts) == 0 {
			t.Fatal("no scenario takes its ship from the folder, so this test shows nothing")
		}
		// shipID is the id the marked answer of the first call gives: it is
		// passed on, and printed nowhere.
		const shipID = 987654321
		text := func(s string, isError bool) *mcp.CallToolResult {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}, IsError: isError}
		}
		for _, sc := range firsts {
			t.Run(sc.ID, func(t *testing.T) {
				// A first call that answers: its id is passed on, whole, and
				// the scenario's line holds nothing of it.
				answer := markedAnswer()
				answer["ships"] = []any{map[string]any{"type": printedMarker + "-ships.type", "id": shipID}}
				args, failed := liveArgs(sc, answerOf(t, answer), nil, time.Second)
				if failed != nil {
					t.Fatalf("the first call's marked answer fails: %q %q", failed.line, failed.failures)
				}
				if args["ship_id"] != uint64(shipID) {
					t.Errorf("ship_id = %#v, want the uint64 %d the first call gave", args["ship_id"], shipID)
				}
				if v := judgeLive(sc, answerOf(t, markedAnswer()), nil, time.Second); v.line != "live state: "+sc.ID+" "+sc.Tool+" 1s pass" || len(v.failures) != 0 {
					t.Errorf("the marked answer of the call does not pass alone: %q %q", v.line, v.failures)
				}
				// An id beyond what a float64 holds is passed on whole.
				answer["ships"] = []any{map[string]any{"type": printedMarker, "id": uint64(18446744073709551615)}}
				if args, failed := liveArgs(sc, answerOf(t, answer), nil, time.Second); failed != nil || args["ship_id"] != uint64(18446744073709551615) {
					t.Errorf("the largest id is passed on as %#v, failure %v", args["ship_id"], failed)
				}

				// A first call that fails prints no value, nor the id.
				brokenID := markedAnswer()
				brokenID["ships"] = []any{map[string]any{"type": printedMarker, "id": printedMarker + "-id"}}
				negative := markedAnswer()
				negative["ships"] = []any{map[string]any{"type": printedMarker, "id": -shipID}}
				cases := []struct {
					name     string
					res      *mcp.CallToolResult
					err      error
					unusable bool
				}{
					{name: "folder_problem", res: text(printedMarker+" folder; start with "+journalDirFlag+" "+printedMarker, true), unusable: true},
					{name: "other_error_result", res: text(printedMarker+" went wrong", true)},
					{name: "protocol_error", err: fmt.Errorf("%s in the output schema", printedMarker)},
					{name: "not_json", res: text(printedMarker, false)},
					{name: "two_blocks", res: &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: printedMarker}, &mcp.TextContent{Text: printedMarker}}}},
					{name: "id_as_text", res: answerOf(t, brokenID)},
					{name: "id_below_zero", res: answerOf(t, negative)},
				}
				for _, tc := range cases {
					t.Run(tc.name, func(t *testing.T) {
						args, v := liveArgs(sc, tc.res, tc.err, time.Second)
						if v == nil {
							t.Fatalf("the first call passes, giving %v", args)
						}
						printed := v.line + "\n" + strings.Join(v.failures, "\n")
						if strings.Contains(printed, printedMarker) || strings.Contains(printed, strconv.Itoa(shipID)) {
							t.Errorf("a value of the first call is printed: %s", printed)
						}
						if !strings.HasPrefix(v.line, "live state: "+sc.ID+" "+sc.Tool+" 1s fail: ") || len(v.failures) == 0 {
							t.Errorf("the line %q and failures %q are not of a failed scenario", v.line, v.failures)
						}
						if v.folderUnusable != tc.unusable {
							t.Errorf("folder unusable = %v, want %v", v.folderUnusable, tc.unusable)
						}
						if tc.unusable && (len(v.failures) != 1 || v.failures[0] != folderNotFound) {
							t.Errorf("failures = %q, want only %q", v.failures, folderNotFound)
						}
					})
				}
			})
		}
	})

	t.Run("child_that_fails", func(t *testing.T) {
		// An unknown log level makes the program write it to stderr and
		// exit at once, so the connection and the exit both fail.
		prog := serverProgram(t, "--log-level="+printedMarker)
		rec := mcptest.NewRecorder(t)
		var proc *mcptest.Process
		rec.Run(func(tb testing.TB) {
			proc = startLiveState(tb, prog)
			proc.Connect(mcptest.Newest)
		})
		if !rec.Failed() {
			t.Fatal("starting a program that exits at once did not fail")
		}
		if proc == nil || !strings.Contains(proc.Stderr(), printedMarker) {
			t.Fatal("the child's stderr lacks the marker, so this test shows nothing")
		}
		if printed := rec.Printed(); strings.Contains(printed, printedMarker) {
			t.Errorf("the child's stderr is printed:\n%s", printed)
		}
	})
}

// answerOf returns a successful result whose one text block is answer as
// JSON.
func answerOf(t *testing.T, answer map[string]any) *mcp.CallToolResult {
	t.Helper()
	data, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}
}

// markedAnswer returns an answer of the state tool that passes every live
// check, and whose every text is a marker. Only a value a check reads as
// one of a closed set, as a number or as a time, is not.
func markedAnswer() map[string]any {
	m := func(field string) string { return printedMarker + "-" + field }
	return map[string]any{
		"commander": m("commander"), "system": m("system"), "system_seen_at": m("system_seen_at"),
		"body": m("body"), "station": m("station"), "station_type": m("station_type"),
		"docked": false, "landed": false, "on_foot": true,
		"ship": map[string]any{
			"type": m("ship.type"), "type_code": m("ship.type_code"), "name": m("ship.name"),
			"ident": m("ship.ident"), "id": 1,
		},
		"credits": 5, "credits_as_of": m("credits_as_of"), "credits_source": "login",
		"legal_state": m("legal_state"),
		"as_of":       m("as_of"), "age_seconds": 3, "game_state": "open", "login_in_progress": false,
		"not_known": []any{map[string]any{"part": m("part"), "why": m("why"), "how_to_get_it": m("how")}},
		"warnings":  []any{m("warning")}, "data_source": m("data_source"),
		// ship_loadout's: a row with no blueprint, so that SL2 passes too;
		// of class 5 and rating A, so that stored_modules' SM1 passes too;
		// with ammunition, and the note on it, so that SL6 passes too. The
		// rebuy cost is above 0, so it has no note.
		"modules": []any{map[string]any{
			"slot": m("modules.slot"), "code": m("modules.code"), "name": m("modules.name"),
			"grade": 5, "grade_progress_percent": 20, "class": 5, "rating": "A",
			"ammo_in_clip": 90, "ammo_in_hopper": 2100,
		}},
		"power":             map[string]any{"capacity_mw": 15.3, "capacity_source": m("power.capacity_source"), "draw_mw": 9.75, "draw_retracted_mw": 9},
		"max_jump_range_ly": 38.75, "loadout_as_of": m("loadout_as_of"),
		"rebuy_cost_cr": 1234500, "ammunition_note": m("ammunition_note"),
		// plotted_route's.
		"player_system": m("player_system"),
		"has_route":     true, "on_route": true, "jumps_left": 1, "stops_total": 1,
		"stops": []any{map[string]any{"system": m("stops.system"), "star_class": m("stops.star_class")}},
		// What a filter of materials or stored_modules left out because it is
		// not known, a count both tools name alike.
		"left_out_not_known": 4,
		// materials': one row, of the category and grade MA3 asks for, at its
		// cap, so that MA2 passes too; with the need and shortfall of
		// engineering_plan's rows, which share the name.
		"materials": []any{map[string]any{
			"symbol": m("materials.symbol"), "name": m("materials.name"), "category": "encoded", "grade": 5,
			"count": 100, "cap": 100, "room": 0, "at_cap": true, "need": 5, "held": 100, "shortfall": 0,
		}},
		"list_as_of": m("list_as_of"), "changes_since_list": 2, "total_kinds": 1,
		// ship_cargo's: the row marked as Powerplay goods, so that CG3
		// passes too.
		"items": []any{map[string]any{
			"name": m("items.name"), "code": m("items.code"), "count": 10, "stolen_count": 2, "for_a_mission": false,
			"powerplay_good": true,
		}},
		"cargo_source": "cargo_file", "cargo_as_of": m("cargo_as_of"), "used_t": 10, "capacity_t": 64,
		"capacity_as_of": m("capacity_as_of"), "room_t": 54, "stolen_total": 2, "powerplay_total": 10,
		// engineers': one row, unlocked, so that EN1 passes too.
		"engineers": []any{map[string]any{
			"name": m("engineers.name"), "status": "unlocked", "status_as_of": m("engineers.status_as_of"),
			"rank": 3, "rank_progress_percent": 62, "rank_progress_as_of": m("engineers.rank_progress_as_of"),
			"system": m("engineers.system"), "on_foot": false, "how_to_unlock": m("engineers.how_to_unlock"),
			"how_to_raise_rank": m("engineers.how_to_raise_rank"),
		}},
		"offers_read_as": m("offers_read_as"),
		"progress_as_of": m("progress_as_of"), "total": 1,
		// engineering_plan's: two entries, so that EP2 passes too; a grade
		// of the first marked rank_must_rise_first, with the extra rolls that
		// raise the rank to it, so that entry and the plan are estimates, and
		// the note on it.
		"entries": []any{
			map[string]any{"label": m("entries.label"), "module": m("entries.module"), "blueprint": m("entries.blueprint"), "rolls": 16,
				"grades":   []any{map[string]any{"grade": 5, "rolls": 5, "rank_must_rise_first": true}},
				"estimate": true, "extra_rolls": []any{map[string]any{"grade": 4, "rolls": 3}}},
			map[string]any{"label": m("entries.label"), "module": m("entries.module"), "blueprint": m("entries.blueprint"), "rolls": 15, "estimate": false},
		},
		"rolls_total": 31, "estimate": true, "kinds_short": 1, "holdings_as_of": m("holdings_as_of"), "early_move_note": m("early_move_note"),
		"rank_rise_note": m("rank_rise_note"),
		// material_trade's: the target, one option, and how many materials a
		// plan alone keeps from being one. It has no kept_for_plan_note, which
		// TR1, a call with no plan, forbids.
		"target": map[string]any{
			"name": m("target.name"), "symbol": m("target.symbol"), "category": m("target.category"),
			"grade": 5, "held": 0, "cap": 100, "room": 100,
		},
		"trader_kind": m("trader_kind"), "count_asked": 10, "count_planned": 10, "options_ruled_out_by_plan": 2,
		"options": []any{map[string]any{
			"pay":       map[string]any{"name": m("options.pay.name"), "symbol": m("options.pay.symbol"), "grade": 4},
			"pay_count": 60, "receive_count": 10, "gives_whole_count": true, "batch_pay": 6, "batch_receive": 1, "held": 60, "left_after": 0,
		}},
		// synthesis': one recipe of a grade of the closed list, which can be
		// made twice from what is held, so that SY1, which keeps only what
		// can be made, passes too, and the note on its times; the holdings'
		// time and changes are engineering_plan's, above.
		"recipes": []any{map[string]any{
			"kind": m("recipes.kind"), "grade": "basic", "effect": m("recipes.effect"), "unsure": m("recipes.unsure"),
			"times_possible": 2, "ingredients": []any{map[string]any{"name": m("recipes.ingredients.name"), "needed": 3, "held": 7}},
		}},
		"times_possible_note": m("times_possible_note"), "recipes_note": m("recipes_note"),
		// missions': one row, with its details, of a status of the closed
		// list; total, which engineers' rows share, counts it.
		"missions": []any{map[string]any{
			"name": m("missions.name"), "status": "active", "faction": m("missions.faction"),
			"accepted_at": m("missions.accepted_at"), "expires_at": m("missions.expires_at"),
			"origin_system": m("missions.origin_system"), "origin_station": m("missions.origin_station"),
			"destination_system": m("missions.destination_system"), "destination_station": m("missions.destination_station"),
			"destination_settlement": m("missions.destination_settlement"), "reward_cr": 50000,
			"commodity": m("missions.commodity"), "count": 20, "collected": 20, "delivered": 5, "kill_count": 12,
			"target_type": m("missions.target_type"), "target_faction": m("missions.target_faction"),
			"wing": false, "details_known": true,
		}},
		// commander_ranks': the eight ladders.
		"ranks": markedRanks(), "ranks_as_of": m("ranks_as_of"),
		// unclaimed_vouchers': a faction of each kind, and their sums.
		"bounties":              []any{map[string]any{"faction": m("bounties.faction"), "estimated_cr": 5000}},
		"combat_bonds":          []any{map[string]any{"faction": m("combat_bonds.faction"), "estimated_cr": 20000}},
		"estimated_bounties_cr": 5000, "estimated_combat_bonds_cr": 20000, "estimated_total_cr": 25000,
		"counts_from": m("counts_from"), "counts_from_reason": "look_back_limit", "redemptions_naming_no_faction": 2,
		// stored_ships': one ship at a station, with the rebuy cost of its
		// last loadout; total, which engineers' rows share, counts it.
		// stored_modules' stored_total is not below that total. Its rebuy
		// cost is above 0, as is ship_loadout's, so the answer has no
		// rebuy_cost_note, which both tools name alike; and it has no
		// ship_in_storage, since it gives a power draw.
		"ships": []any{map[string]any{
			"type": m("ships.type"), "type_code": m("ships.type_code"), "id": 4,
			"system": m("ships.system"), "station": m("ships.station"), "in_transit": false,
			"rebuy_cost_cr": 50000, "rebuy_as_of": m("ships.rebuy_as_of"),
		}},
		"stored_total": 3,
		// commander_ranks' reputation: the four superpowers in order, each
		// with a number and its word, of closed lists.
		"reputation": []any{
			map[string]any{"superpower": "federation", "value": 35, "standing": "friendly"},
			map[string]any{"superpower": "empire", "value": 12.5, "standing": "cordial"},
			map[string]any{"superpower": "alliance", "value": -50, "standing": "unfriendly"},
			map[string]any{"superpower": "independent", "value": 0.5, "standing": "neutral"},
		},
		"reputation_as_of": m("reputation_as_of"),
		// powerplay_status': pledged, every figure given. The cycle is a week
		// from a Thursday at 07:00 UTC, which a check reads as times: the
		// server's rule, and no value of the journals.
		"pledged": true, "pledge_as_of": m("pledge_as_of"), "pledged_power": m("pledged_power"),
		"rank": 4, "rank_as_of": m("rank_as_of"), "merits": 10650, "merits_as_of": m("merits_as_of"),
		"pledged_since": m("pledged_since"), "next_rank_merits": 15000, "merits_to_next_rank": 4350,
		"cycle_started": "2026-12-10T07:00:00Z", "cycle_ends": "2026-12-17T07:00:00Z",
		"merits_this_cycle": 450, "cycle_merits_counted_from": m("cycle_merits_counted_from"),
		"cycle_merits_counted_from_reason": "cycle_start",
		// current_system_politics': the system is commander_status' own. The
		// controlling Power, the one Power and the pledged Power are one
		// marker, so that the answers about the pledged Power agree with
		// them.
		"politics_as_of": m("politics_as_of"), "allegiance": m("allegiance"), "government": m("government"),
		"security": m("security"), "controlling_faction": m("controlling_faction"),
		"powerplay": map[string]any{
			"state": m("powerplay.state"), "controlling_power": m("powerplay.power"), "powers": []any{m("powerplay.power")},
			"control_progress": 0.5, "reinforcement": 100, "undermining": 50,
			"conflict_progress": []any{map[string]any{"power": m("powerplay.conflict_progress.power"), "progress": 0.25}},
			"pledged_power":     m("powerplay.power"), "controlled_by_pledged_power": true, "pledged_power_present": true,
		},
		"factions": []any{map[string]any{
			"name": m("factions.name"), "influence": 0.5, "state": m("factions.state"), "government": m("factions.government"),
			"allegiance": m("factions.allegiance"), "happiness": m("factions.happiness"), "reputation": 10, "controls_system": true,
			"active_states": []any{m("factions.active_states")}, "pending_states": []any{m("factions.pending_states")},
			"recovering_states": []any{m("factions.recovering_states")},
		}},
		"conflicts": []any{map[string]any{
			"type": m("conflicts.type"), "status": m("conflicts.status"),
			"faction_1": map[string]any{"name": m("conflicts.faction_1.name"), "stake": m("conflicts.faction_1.stake"), "days_won": 2},
			"faction_2": map[string]any{"name": m("conflicts.faction_2.name"), "days_won": 1},
		}},
		// current_system_signals': one row, a signal source, so that SG2
		// passes too, with a name, which no carrier's row has; total, which
		// engineers' rows share, is not above signals_total.
		"listed_since": m("listed_since"), "signals_as_of": m("signals_as_of"), "signals_total": 1,
		"signals": []any{map[string]any{
			"type": "USS", "name": m("signals.name"), "count": 1,
			"first_listed": m("signals.first_listed"), "last_listed": m("signals.last_listed"),
			"uss_type": m("signals.uss_type"), "threat_level": 2, "expires_at": m("signals.expires_at"), "expired": false,
			"spawning_faction": m("signals.spawning_faction"), "spawning_state": m("signals.spawning_state"),
		}},
		// fines_and_bounties': a row of each kind, a record of a payment
		// line, which withholds no sum, and the three sums, the last the
		// other two added up. counts_from and counts_from_reason are
		// unclaimed_vouchers' own, above.
		"fines": []any{map[string]any{
			"faction": m("fines.faction"), "system": m("fines.system"), "estimated_cr": 500, "crimes": 1,
			"latest_crime_at": m("fines.latest_crime_at"), "game_version": m("fines.game_version"),
		}},
		"bounties_on_player": []any{map[string]any{
			"faction": m("bounties_on_player.faction"), "system": m("bounties_on_player.system"), "estimated_cr": 7000, "crimes": 3,
			"latest_crime_at": m("bounties_on_player.latest_crime_at"), "game_version": m("bounties_on_player.game_version"),
		}},
		"estimated_fines_cr": 500, "estimated_bounties_on_player_cr": 7000, "estimated_owed_cr": 7500,
		"crime_records": []any{map[string]any{
			"line": "PayFines", "written_at": m("crime_records.written_at"), "system": m("crime_records.system"),
			"game_version": m("crime_records.game_version"), "jurisdiction": m("crime_records.jurisdiction"), "all_fines": false,
		}},
		"payments_matching_nothing": 1,
		// trade_log's: one sale of goods bought, at a black market, with its
		// profit, so that TL2, which keeps only sales with a mark, passes
		// too; the totals it gives, one row of its commodity and one
		// smuggling price. total, which engineers' rows share, counts it;
		// counts_from and counts_from_reason are unclaimed_vouchers' own.
		"trades": []any{map[string]any{
			"traded_at": m("trades.traded_at"), "kind": "sell", "commodity": m("trades.commodity"), "commodity_code": m("trades.commodity_code"),
			"count": 4, "price_cr": 4500, "total_cr": 18000, "avg_price_paid_cr": 2000, "profit_cr": 10000, "black_market": true,
			"station": m("trades.station"), "system": m("trades.system"),
			"station_government": m("trades.station_government"), "system_security": m("trades.system_security"),
		}},
		"totals": map[string]any{
			"trades": 1, "buys": 0, "sales": 1, "bought_t": 0, "cost_cr": 0, "sold_t": 4, "revenue_cr": 18000, "profit_cr": 10000,
			"sold_not_bought_t": 0, "revenue_not_bought_cr": 0,
		},
		"commodity_totals": []any{map[string]any{
			"commodity": m("commodity_totals.commodity"), "commodity_code": m("commodity_totals.commodity_code"),
			"last_traded_at": m("commodity_totals.last_traded_at"), "buys": 0, "sales": 1, "sold_t": 4, "revenue_cr": 18000, "profit_cr": 10000,
		}},
		"latest_smuggling_prices": []any{map[string]any{
			"commodity": m("latest_smuggling_prices.commodity"), "commodity_code": m("latest_smuggling_prices.commodity_code"),
			"station": m("latest_smuggling_prices.station"), "price_cr": 4500, "sold_at": m("latest_smuggling_prices.sold_at"),
			"black_market": true, "sales": 1,
		}},
		// current_market's: one commodity in stock, with every field, and the
		// player at the market's station. station, station_type and system
		// are commander_status' own, above; total, which engineers' rows
		// share, counts the one row; not_known lists no market.
		"market_as_of": m("market_as_of"), "not_traded": 3, "player_at_this_station": true,
		"commodities": []any{map[string]any{
			"name": m("commodities.name"), "code": m("commodities.code"), "category": m("commodities.category"),
			"buy_price_cr": 9500, "sell_price_cr": 9100, "mean_price_cr": 9400, "stock": 1200, "demand": 1,
			"stock_bracket": 2, "demand_bracket": 0, "producer": true, "consumer": false, "rare": false, "illegal_elsewhere": false,
		}},
		// exobiology_log's: one body named and mapped, with one genus, none
		// not analysed, and one species analysed and not sold, so that EX2,
		// which keeps only those, passes too, with a base value and a value
		// in doubt; the unsold figures of that species, one sale matched to
		// no analysis, and one name in no_record, so that EX4 and EX5, which
		// name three bodies, pass too; and what a death took out, whose time
		// is a time, which a check reads as one. total, which engineers' rows
		// share, counts the one record; counts_from and counts_from_reason are
		// unclaimed_vouchers' own.
		"body_records": []any{map[string]any{
			"system": m("body_records.system"), "body": m("body_records.body"), "mapped": true,
			"genera": []any{m("body_records.genera")}, "genera_not_analysed": []any{},
			"species": []any{map[string]any{
				"genus": m("body_records.species.genus"), "species": m("body_records.species.species"),
				"variant": m("body_records.species.variant"), "progress": "analysed", "base_value_cr": 1000000,
				"value_unsure": m("body_records.species.value_unsure"), "sold": false,
			}},
		}},
		"unsold":          map[string]any{"species": 1, "base_value_cr": 1000000, "values_not_known": 0, "values_unsure": 1},
		"unmatched_sales": map[string]any{"items": 1, "value_cr": 5853800, "bonus_cr": 0},
		"removed_by_deaths": map[string]any{
			"species": 3, "base_value_cr": 2000000, "values_not_known": 1, "values_unsure": 1, "last_death_at": "2026-12-01T09:00:00Z",
		},
		"no_record": []any{m("no_record")},
		// career_statistics': one section, its figure under a marker for a
		// name, and one name not found, so that ST1 passes too.
		"statistics_as_of": m("statistics_as_of"),
		"statistics": []any{map[string]any{
			"section": m("statistics.section"), "figures": map[string]any{m("statistics.figures"): 1234.5}, "not_shown": 1,
		}},
		"sections_left_out": 1, "values_outside_sections": 1,
		"sections_not_found": []any{m("sections_not_found")}, "section_names": []any{m("section_names")},
		// faction_reputation's: one faction not at 0, so that FR2 and FR4
		// pass too, and one name not seen, so that FR1 passes too; total,
		// which engineers' rows share, counts it, and where the record
		// counts from is unclaimed_vouchers'.
		"faction_records": []any{map[string]any{
			"faction": m("faction_records.faction"), "reputation": 12.5, "system": m("faction_records.system"),
			"seen_at": m("faction_records.seen_at"),
		}},
		"at_zero": 2, "not_seen": []any{m("not_seen")},
	}
}

// markedRanks returns the eight rows of commander_ranks' answer, every text
// a marker.
func markedRanks() []any {
	rows := make([]any, 8)
	for i := range rows {
		f := fmt.Sprintf("ranks.%d.", i)
		rows[i] = map[string]any{
			"ladder": printedMarker + "-" + f + "ladder", "rank": 3, "name": printedMarker + "-" + f + "name",
			"next_name": printedMarker + "-" + f + "next_name", "at_top": false,
			"progress_percent": 41, "progress_as_of": printedMarker + "-" + f + "progress_as_of",
		}
	}
	return rows
}

// brokenAnswers returns markedAnswer broken one field at a time: the field
// set to a marker, the field left out, and the field left out with
// not_known a marker too.
func brokenAnswers() []map[string]any {
	var out []map[string]any
	for field := range markedAnswer() {
		marked := markedAnswer()
		marked[field] = printedMarker
		out = append(out, marked)

		left := markedAnswer()
		delete(left, field)
		out = append(out, left)

		noList := markedAnswer()
		delete(noList, field)
		noList["not_known"] = printedMarker
		out = append(out, noList)
	}
	return out
}
