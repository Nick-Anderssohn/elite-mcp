package main

import (
	"context"
	"encoding/json"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Lines run writes to stderr at info level. The process tests look for them
// to show that logs reach stderr.
const (
	logServing = "serving MCP on stdio"
	logExiting = "stdin closed; exiting"
)

// callContext bounds one request to a child process. Only a hang fails it:
// start-up time is logged by mcptest, never asserted.
func callContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), mcptest.HangTimeout)
	t.Cleanup(cancel)
	return ctx
}

// asIfRecordedEarlier is how much earlier than its manifest says a
// scenario's set is served to the child process. Re-based, the set's rows
// keep their ages, so the answer is the same as with the set served as it
// is. Served as recorded, a year-old row is outside every freshness window,
// so a child-process test of a market, ship or module search fails at once
// if re-basing stops working, instead of days later, when its fixtures have
// aged out of the window. A body or system search has no window: its set is
// served a year earlier only to show that nothing reads the rows' ages
// against it.
const asIfRecordedEarlier = 365 * 24 * time.Hour

// TestProcess runs the server as a child process over real stdio, on both
// protocol paths. With -exe it runs a built program instead of this test
// binary; mcptest logs which program each subtest started. The subtests that
// call a search tool put the replay server, serving scenario S1's, S5's,
// M1's, P2's, B1's, Y3's, T1's, D1's or RT1's recorded set, behind the program
// in place of Spansh; S6, D3 and RT2, asked from the player's system, are
// served S1's, D1's and RT1's.
func TestProcess(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		t.Run("serves_tool_list", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t))
			cs := proc.Connect(p)
			res, err := cs.ListTools(callContext(t), nil)
			if err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			// Only that the list is served and holds a known tool: the exact
			// list is app's TestToolSchemasMatchGolden, and grows each cycle.
			if !slices.ContainsFunc(res.Tools, func(tool *mcp.Tool) bool { return tool.Name == "find_stations" }) {
				t.Errorf("tools/list returned %d tools, none of them find_stations", len(res.Tools))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// The journal folder is not looked at when the flag is read nor
		// when the server starts, so a folder that does not exist keeps
		// nothing from starting: only a tool that reads the journals will
		// report it.
		t.Run("starts_with_a_missing_journal_folder", func(t *testing.T) {
			missing := filepath.Join(t.TempDir(), "no-such-folder")
			proc := mcptest.Start(t, serverProgram(t, "--"+config.JournalDirFlag+"="+missing))
			cs := proc.Connect(p)
			res, err := cs.ListTools(callContext(t), nil)
			if err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			if !slices.ContainsFunc(res.Tools, func(tool *mcp.Tool) bool { return tool.Name == "find_stations" }) {
				t.Errorf("tools/list returned %d tools, none of them find_stations", len(res.Tools))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// The child runs on the real clock, so CS1's folder is written moved
		// in time: the scenario's time becomes the present. No age and no
		// timestamp is compared with a fixed value. The scenarios that share
		// the folder and the call are checked on the same answer.
		t.Run("commander_status_answers", func(t *testing.T) {
			sc := scenarioByID(t, "CS1")
			dir := movedJournals(t, sc)
			proc := mcptest.Start(t, serverProgram(t, journalDirArg(dir)))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			for _, other := range scenarios.All() {
				if other.Journals == sc.Journals && other.Tool == sc.Tool && reflect.DeepEqual(other.Args, sc.Args) {
					checkAnswer(t, other, got)
				}
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// Each of these asks every scenario of its tool, from the folder
		// they share moved in time, of one child process: SL1 to SL6 each
		// make their own call, as do MA1 to MA3, CG1 and CG2, EN1 to EN5, EP1
		// and EP2, TR1, SY1 to SY3, MI1, UV1, SS1, and SM1 and SM2. EP3 and
		// EP5 are asked against the folder of EN1 to EN5, TR2 against that of
		// EP1 and EP2, and CG3 against its own folder, powerplay_cargo, so each
		// folder has a child of its own; SL7, EP4 and SS2 are asked against the
		// folder hangar, in another_ship_answers. EP5, EN4, EN5, TR2 and SM2
		// are asked each in a subtest named for its id.
		t.Run("ship_loadout_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "ship_loadout", "SL1")
		})
		t.Run("plotted_route_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "plotted_route", "PR1")
		})
		t.Run("materials_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "materials", "MA1")
		})
		t.Run("ship_cargo_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "ship_cargo", "CG1")
			t.Run("CG3", func(t *testing.T) {
				askEveryScenarioOf(t, p, "ship_cargo", "CG3")
			})
		})
		t.Run("engineers_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "engineers", "EN1")
			askEachOfOneFolder(t, p, "EN4", "EN5")
		})
		t.Run("engineering_plan_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "engineering_plan", "EP1")
			t.Run("EP3", func(t *testing.T) {
				askEveryScenarioOf(t, p, "engineering_plan", "EP3")
			})
			askEachOfOneFolder(t, p, "EP5")
		})
		t.Run("material_trade_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "material_trade", "TR1")
			askEachOfOneFolder(t, p, "TR2")
		})
		t.Run("synthesis_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "synthesis", "SY1")
		})
		t.Run("missions_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "missions", "MI1")
		})
		// The scenarios of these ten tools are asked against several
		// folders: each is asked of a child process of its own, on its own
		// folder moved in time, in a subtest named for its id.
		t.Run("commander_ranks_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "commander_ranks", "RK1", "RK2")
		})
		t.Run("powerplay_status_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "powerplay_status", "PP1", "PP2")
		})
		t.Run("current_system_politics_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "current_system_politics", "PO1", "PO2", "PO3")
		})
		t.Run("current_system_signals_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "current_system_signals", "SG1", "SG2", "SG3")
		})
		t.Run("fines_and_bounties_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "fines_and_bounties", "LS1", "LS2")
		})
		t.Run("trade_log_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "trade_log", "TL1", "TL2", "TL3")
		})
		t.Run("current_market_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "current_market", "CM1", "CM2", "CM3")
		})
		t.Run("exobiology_log_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "exobiology_log", "EX1", "EX2", "EX3", "EX4", "EX5")
		})
		t.Run("career_statistics_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "career_statistics", "ST1", "ST2", "ST3")
		})
		t.Run("faction_reputation_answers", func(t *testing.T) {
			askEachOnItsFolder(t, p, "faction_reputation", "FR1", "FR2", "FR3", "FR4")
		})
		t.Run("unclaimed_vouchers_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "unclaimed_vouchers", "UV1")
		})
		t.Run("stored_ships_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "stored_ships", "SS1")
		})
		t.Run("stored_modules_answers", func(t *testing.T) {
			askEveryScenarioOf(t, p, "stored_modules", "SM1")
			askEachOfOneFolder(t, p, "SM2")
		})
		// The scenarios of a ship named by its id, and of a stored ship's
		// rebuy cost, share the folder hangar: each is asked of one child
		// process started on it, moved in time, in a subtest named for its
		// id. A ship's id does not move with the folder's times.
		t.Run("another_ship_answers", func(t *testing.T) {
			askEachOfOneFolder(t, p, "SL7", "EP4", "SS2")
		})

		// A folder that does not exist keeps nothing from starting: the
		// tools are listed, and the state tool answers with an error result
		// that names the problem and the flag, and never the path.
		t.Run("state_tool_with_a_missing_journal_folder", func(t *testing.T) {
			missing := filepath.Join(t.TempDir(), "no-such-folder")
			proc := mcptest.Start(t, serverProgram(t, journalDirArg(missing)))
			cs := proc.Connect(p)
			res, err := cs.ListTools(callContext(t), nil)
			if err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			if !slices.ContainsFunc(res.Tools, func(tool *mcp.Tool) bool { return tool.Name == stateTool }) {
				t.Errorf("tools/list returned %d tools, none of them %s", len(res.Tools), stateTool)
			}
			text := stateErrorText(t, proc, cs)
			for _, want := range []string{missingFolderText, journalDirFlag} {
				if !strings.Contains(text, want) {
					t.Errorf("the error lacks %q: %s", want, text)
				}
			}
			if strings.Contains(text, missing) || strings.Contains(text, filepath.Base(missing)) {
				t.Errorf("the error names the path: %s", text)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A state call changes nothing in the journal folder: the same
		// files, byte for byte, with the same modification times, and no
		// file added, after the program has exited.
		t.Run("journal_folder_is_unchanged", func(t *testing.T) {
			sc := scenarioByID(t, "CS1")
			dir := movedJournals(t, sc)
			before := snapshot(t, dir)
			proc := mcptest.Start(t, serverProgram(t, journalDirArg(dir)))
			cs := proc.Connect(p)
			for range 2 {
				callScenario(t, proc, cs, sc)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
			after := snapshot(t, dir)
			if !maps.Equal(before, after) {
				t.Errorf("the journal folder changed in the calls: it held %v and holds %v", slices.Sorted(maps.Keys(before)), slices.Sorted(maps.Keys(after)))
			}
		})

		t.Run("unknown_method_gets_error_reply", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t))
			// ConnectRaw completes the handshake first, and on the newest
			// path every request carries the full _meta. Without them the
			// server answers -32600 or -32602 before it looks at the method,
			// and this test could pass for the wrong reason.
			rc := proc.ConnectRaw(p)

			resp, err := rc.Call(callContext(t), "elite-mcp/no-such-method", nil)
			if err != nil {
				t.Fatalf("unknown method: %v\nstderr:\n%s", err, proc.Stderr())
			}
			code, ok := mcptest.ErrorCode(resp)
			if !ok || code != jsonrpc.CodeMethodNotFound {
				t.Errorf("unknown method: reply error %v (code %d), want code %d", resp.Error, code, jsonrpc.CodeMethodNotFound)
			}

			resp, err = rc.Call(callContext(t), "tools/list", nil)
			if err != nil {
				t.Fatalf("tools/list after the unknown method: %v\nstderr:\n%s", err, proc.Stderr())
			}
			var res mcp.ListToolsResult
			if err := mcptest.DecodeResult(resp, &res); err != nil {
				t.Fatalf("tools/list after the unknown method: %v", err)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		t.Run("logs_go_to_stderr_only", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t, "--log-level=debug"))
			cs := proc.Connect(p)
			if _, err := cs.ListTools(callContext(t), nil); err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			if err := proc.Stop(); err != nil {
				t.Fatalf("%v\nstderr:\n%s", err, proc.Stderr())
			}

			stderr := proc.Stderr()
			for _, want := range []string{logServing, logExiting} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr lacks the log line %q; stderr:\n%s", want, stderr)
				}
			}
			// Every line on stdout, up to the child's exit, must be a
			// JSON-RPC message.
			msgs, err := proc.StdoutMessages()
			if err != nil {
				t.Errorf("stdout carried more than MCP: %v", err)
			}
			// At least the handshake reply and the tools/list reply.
			if len(msgs) < 2 {
				t.Errorf("stdout held %d messages, want at least 2", len(msgs))
			}
		})

		t.Run("exits_when_stdin_closes", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t))
			cs := proc.Connect(p)
			if _, err := cs.ListTools(callContext(t), nil); err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			// Stop closes stdin and returns nil only if the child then
			// exits by itself with status 0. A child that does not exit in
			// time is killed and Stop reports it.
			if err := proc.Stop(); err != nil {
				t.Fatalf("%v\nstderr:\n%s", err, proc.Stderr())
			}
			if !strings.Contains(proc.Stderr(), logExiting) {
				t.Errorf("stderr lacks %q, so run did not return through its normal path; stderr:\n%s", logExiting, proc.Stderr())
			}
		})

		// The child runs at the real pace and on the real clock, so these two
		// take a few seconds each: they show pacing working in the program.
		t.Run("find_stations_answers", func(t *testing.T) {
			sc := scenarioByID(t, "S1")
			srv := replayScenario(t, sc, 0)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// The market window is cut from the child's real clock, so the
		// answer passes verification only because the set is re-based.
		t.Run("find_commodity_markets_answers", func(t *testing.T) {
			sc := scenarioByID(t, "M1")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if srv.RequestsTo("/api/stations/search") != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", srv.RequestsTo("/api/stations/search"))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A rare goods search has a market window too, of its own default
		// age, cut from the child's real clock: as for M1, the answer
		// passes verification only because the set is re-based.
		t.Run("find_commodity_markets_rare_goods_answers", func(t *testing.T) {
			sc := scenarioByID(t, "M4")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			// M4 wants no rows, since a live answer may rightly have none;
			// the recorded set has some.
			if len(sc.Rows(got)) == 0 {
				t.Error("the answer has no rows, and the recorded data has some")
			}
			if srv.RequestsTo("/api/stations/search") != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", srv.RequestsTo("/api/stations/search"))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// The window of updated_after runs from the date S9 gives to the
		// child's real clock: the answer passes verification only because
		// the set is re-based, and the replay server puts a placeholder in
		// place of each time of the body before comparing it.
		t.Run("find_stations_updated_after_answers", func(t *testing.T) {
			sc := scenarioByID(t, "S9")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if srv.RequestsTo("/api/stations/search") != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", srv.RequestsTo("/api/stations/search"))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// The outfitting window is cut from the child's real clock, so, as
		// for the market search, the answer passes verification only
		// because the set is re-based.
		t.Run("find_ships_and_modules_answers", func(t *testing.T) {
			sc := scenarioByID(t, "P2")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if srv.RequestsTo("/api/stations/search") != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", srv.RequestsTo("/api/stations/search"))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A body search has no freshness window, so the answer does not
		// depend on the clock: the set is served a year earlier only to show
		// that nothing reads the rows' ages against it.
		t.Run("find_bodies_answers", func(t *testing.T) {
			sc := scenarioByID(t, "B1")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if srv.RequestsTo("/api/bodies/search") != 1 {
				t.Errorf("%d body searches reached the replay server, want 1", srv.RequestsTo("/api/bodies/search"))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A system search has no freshness window either; the set is served
		// a year earlier for the same reason as B1's.
		t.Run("find_systems_answers", func(t *testing.T) {
			sc := scenarioByID(t, "Y3")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if srv.RequestsTo("/api/systems/search") != 1 {
				t.Errorf("%d system searches reached the replay server, want 1", srv.RequestsTo("/api/systems/search"))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A sorted search takes one request more than a plain one, the first
		// time a process sorts: the system lookup, Spansh's list of the fields
		// it can sort systems by, and the one system search. The set is served
		// a year earlier for the same reason as B1's.
		t.Run("find_systems_sorted_answers_Y17", func(t *testing.T) {
			sc := scenarioByID(t, "Y17")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/systems/sortable_fields"); n != 1 {
				t.Errorf("%d requests for the list of sortable fields reached the replay server, want 1", n)
			}
			if n := srv.RequestsTo("/api/systems/search"); n != 1 {
				t.Errorf("%d system searches reached the replay server, want 1", n)
			}
			if n := srv.Requests(); n != 3 {
				t.Errorf("%d requests reached the replay server, want the system lookup, the list of sortable fields and the one search", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A sorted station search asks for the list of the stations' sortable
		// fields, never the systems', beside the system lookup, the list of
		// station types and the one search. The set is served a year earlier
		// for the same reason as B1's.
		t.Run("find_stations_sorted_answers_S12", func(t *testing.T) {
			sc := scenarioByID(t, "S12")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/stations/sortable_fields"); n != 1 {
				t.Errorf("%d requests for the list of sortable fields reached the replay server, want 1", n)
			}
			if n := srv.RequestsTo("/api/stations/search"); n != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", n)
			}
			if n := srv.Requests(); n != 4 {
				t.Errorf("%d requests reached the replay server, want the system lookup, the list of station types, the list of sortable fields and the one search", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A sorted body search and a sorted star search each ask for the one
		// list of the bodies' sortable fields, beside the system lookup, one
		// list of names, the materials for the name the order takes or the
		// types that hold Star, and the one search. The sets are served a year
		// earlier for the same reason as B1's.
		for _, c := range []struct{ name, id, list string }{
			{"find_bodies_sorted_answers_B9", "B9", "/api/bodies/field_values/materials"},
			{"find_stars_sorted_answers_T4", "T4", "/api/bodies/field_values/type"},
		} {
			t.Run(c.name, func(t *testing.T) {
				sc := scenarioByID(t, c.id)
				srv := replayScenario(t, sc, asIfRecordedEarlier)
				proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
				cs := proc.Connect(p)
				got, _ := callScenario(t, proc, cs, sc)
				checkAnswer(t, sc, got)
				for _, path := range []string{"/api/bodies/sortable_fields", c.list, "/api/bodies/search"} {
					if n := srv.RequestsTo(path); n != 1 {
						t.Errorf("%d requests for %s reached the replay server, want 1", n, path)
					}
				}
				if n := srv.Requests(); n != 4 {
					t.Errorf("%d requests reached the replay server, want the system lookup, the two lists and the one search", n)
				}
				if err := proc.Stop(); err != nil {
					t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
				}
			})
		}

		// The factions of one system take the system lookup and one system
		// search kept inside it, and no faction lookup: the call names no
		// faction. A system search has no freshness window; the set is served
		// a year earlier for the same reason as B1's.
		t.Run("system_factions_answers", func(t *testing.T) {
			sc := scenarioByID(t, "SF1")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/systems/search"); n != 1 {
				t.Errorf("%d system searches reached the replay server, want 1", n)
			}
			if n := srv.Requests(); n != 2 {
				t.Errorf("%d requests reached the replay server, want the system lookup and the one search", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// One station's market takes four requests: the system lookup, the
		// station name lookup, the stations type list and one station search
		// of one row, nearest first, for every spelling the lookup gave. The
		// name lookup is not kept, so the service makes it once and never
		// searches again. A station market has no freshness window; the set
		// is served a year earlier for the same reason as B1's.
		t.Run("station_market_answers", func(t *testing.T) {
			sc := scenarioByID(t, "MK1")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/stations/search"); n != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", n)
			}
			if n := srv.Requests(); n != 4 {
				t.Errorf("%d requests reached the replay server, want the system lookup, the station name lookup, the type list and the one search", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// The systems a faction is absent from take the system lookup, the
		// faction's name lookup and one system search, whose body holds no
		// faction: Spansh has no filter for an absent one, so the program
		// leaves those systems out itself, and the replay server accepts no
		// body but the golden one of the search without it. The set is served
		// a year earlier for the same reason as B1's.
		t.Run("find_systems_without_a_faction_answers", func(t *testing.T) {
			sc := scenarioByID(t, "Y8")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/systems/search"); n != 1 {
				t.Errorf("%d system searches reached the replay server, want 1", n)
			}
			if n := srv.RequestsTo("/api/systems/field_values/minor_faction_presences/name"); n != 1 {
				t.Errorf("%d faction name lookups reached the replay server, want 1", n)
			}
			if n := srv.Requests(); n != 3 {
				t.Errorf("%d requests reached the replay server, want the system lookup, the faction's lookup and the one search", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A star search is a body search, sent to the same path, and has no
		// freshness window either; the set is served a year earlier for the
		// same reason as B1's.
		t.Run("find_stars_answers", func(t *testing.T) {
			sc := scenarioByID(t, "T1")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if srv.RequestsTo("/api/bodies/search") != 1 {
				t.Errorf("%d star searches reached the replay server, want 1", srv.RequestsTo("/api/bodies/search"))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A distance takes two system lookups, one for each end, and no
		// search. A lookup has no timestamp, so the answer does not depend on
		// the clock: the set is served a year earlier for the same reason as
		// B1's.
		t.Run("system_distance_answers", func(t *testing.T) {
			sc := scenarioByID(t, "D1")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/search/systems"); n != 2 {
				t.Errorf("%d system lookups reached the replay server, want 2", n)
			}
			if n := srv.Requests(); n != 2 {
				t.Errorf("%d requests reached the replay server, want only the 2 lookups", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A station found by name takes two requests to Spansh after the
		// system lookup: the station name lookup, then a search for the name
		// it gave, kept inside the reference system. A station search with
		// no market, ship or module has no freshness window, so, as for S1,
		// the set is served as recorded.
		t.Run("named_station_answers", func(t *testing.T) {
			sc := scenarioByID(t, "S5")
			srv := replayScenario(t, sc, 0)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/stations/field_values/name"); n != 1 {
				t.Errorf("%d station name lookups reached the replay server, want 1", n)
			}
			if n := srv.RequestsTo("/api/stations/search"); n != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// S6 names no reference system, so the program starts the search from
		// the player's system: Sol, in the folder current_system, written
		// moved in time so that its questions are asked now. It sends S1's
		// request, which the replay server checks against S1's golden body,
		// and S1's set, served as recorded as for find_stations_answers,
		// answers it.
		t.Run("find_stations_from_the_current_system", func(t *testing.T) {
			sc := scenarioByID(t, "S6")
			srv := replayScenario(t, sc, 0)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL(), journalDirArg(movedJournals(t, sc))))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/stations/search"); n != 1 {
				t.Errorf("%d station searches reached the replay server, want 1", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// Y12 names neither its system nor its Power: the search starts from
		// the player's system and is for the Power they are pledged to, both
		// read from the folder powerplay, written moved in time so that its
		// questions are asked now. Its player is in Sol and pledged to a
		// Power that does not exist in the game, and Y12's own set, edited
		// by hand for that Power, answers the one system search, whose body
		// the replay server checks against the golden one.
		t.Run("find_systems_from_the_pledge", func(t *testing.T) {
			sc := scenarioByID(t, "Y12")
			srv := replayScenario(t, sc, 0)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL(), journalDirArg(movedJournals(t, sc))))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/systems/search"); n != 1 {
				t.Errorf("%d system searches reached the replay server, want 1", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// D3 names no first system, so the distance is measured from the
		// player's system, Sol, in the same folder: the program makes D1's
		// two system lookups, which D1's set answers, served a year earlier
		// as for system_distance_answers.
		t.Run("system_distance_from_the_current_system", func(t *testing.T) {
			sc := scenarioByID(t, "D3")
			srv := replayScenario(t, sc, asIfRecordedEarlier)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL(), journalDirArg(movedJournals(t, sc))))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if n := srv.RequestsTo("/api/search/systems"); n != 2 {
				t.Errorf("%d system lookups reached the replay server, want 2", n)
			}
			if n := srv.Requests(); n != 2 {
				t.Errorf("%d requests reached the replay server, want only the 2 lookups", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		// A route takes the two system lookups, one start and the questions
		// after the plot: RT1's set answers the first that it still runs and
		// the next with the route. Each is asked for as the live test asks,
		// which then collects a page of it by its plot_id. RT1 gives every
		// figure of the ship in its call; RT2 gives none, and the program reads
		// the start and the ship from the folder route_ship, written moved in
		// time, and sends RT1's form, or the replay server fails the test.
		t.Run("plan_route_answers", func(t *testing.T) {
			for _, id := range []string{"RT1", "RT2"} {
				t.Run(id, func(t *testing.T) {
					sc := scenarioByID(t, id)
					srv := replayScenario(t, sc, asIfRecordedEarlier)
					args := []string{"--spansh-url=" + srv.URL()}
					if sc.Journals != "" {
						args = append(args, journalDirArg(movedJournals(t, sc)))
					}
					proc := mcptest.Start(t, serverProgram(t, args...))
					askRoute(t, proc, proc.Connect(p), sc)
					if n := srv.RequestsTo("/api/search/systems"); n != 2 {
						t.Errorf("%d system lookups reached the replay server, want 2", n)
					}
					if n := srv.RequestsTo("/api/generic/route"); n != 1 {
						t.Errorf("%d starts of a plot reached the replay server, want 1", n)
					}
					if err := proc.Stop(); err != nil {
						t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
					}
				})
			}
		})

		// A search that names no system, on a program whose journal folder
		// does not exist, does not run: the answer is an error result that
		// says no system was named, that no journal folder could be used,
		// names the flag and never the path, and tells the model to ask the
		// user. Nothing reaches the replay server.
		t.Run("search_with_no_system_and_no_journal_folder", func(t *testing.T) {
			sc := scenarioByID(t, "S6")
			srv := replayScenario(t, sc, 0)
			missing := filepath.Join(t.TempDir(), "no-such-folder")
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL(), journalDirArg(missing)))
			cs := proc.Connect(p)
			text := toolErrorText(t, proc, cs, sc.Tool, sc.Args)
			for _, want := range []string{"No reference_system was named", "could not use a journal folder", journalDirFlag, "Ask the user"} {
				if !strings.Contains(text, want) {
					t.Errorf("the error lacks %q: %s", want, text)
				}
			}
			for _, unwanted := range []string{missing, filepath.Base(missing), missingFolderText} {
				if strings.Contains(text, unwanted) {
					t.Errorf("the error says %q: %s", unwanted, text)
				}
			}
			if n := srv.Requests(); n != 0 {
				t.Errorf("%d requests reached the replay server, want none", n)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		t.Run("no_request_before_first_call", func(t *testing.T) {
			sc := scenarioByID(t, "S1")
			srv := replayScenario(t, sc, 0)
			proc := mcptest.Start(t, serverProgram(t, "--spansh-url="+srv.URL()))
			cs := proc.Connect(p)
			if _, err := cs.ListTools(callContext(t), nil); err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			if n := srv.Requests(); n != 0 {
				t.Fatalf("%d requests reached Spansh before the first tool call, want none", n)
			}
			callScenario(t, proc, cs, sc)
			if srv.Requests() == 0 {
				t.Error("the first tool call sent no request to Spansh")
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})
	})
}

// askEveryScenarioOf starts the program on the journal folder of the
// scenario first, moved in time, and asks it every scenario of tool that
// shares that folder, on path p. Each answer must pass its scenario's
// check.
func askEveryScenarioOf(t *testing.T, p mcptest.Path, tool, first string) {
	t.Helper()
	sc := scenarioByID(t, first)
	if sc.Tool != tool || sc.Journals == "" {
		t.Fatalf("%s is not a scenario of %s with a journal folder", first, tool)
	}
	proc := mcptest.Start(t, serverProgram(t, journalDirArg(movedJournals(t, sc))))
	cs := proc.Connect(p)
	for _, other := range scenarios.All() {
		if other.Tool == tool && other.Journals == sc.Journals {
			got, _ := callScenario(t, proc, cs, other)
			checkAnswer(t, other, got)
		}
	}
	if err := proc.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
	}
}

// askEachOnItsFolder asks each scenario of ids, which must be every scenario
// of tool, of a program of its own, started on the scenario's journal folder
// moved in time, on path p, in a subtest named for the scenario's id. Each
// answer must pass its scenario's check.
func askEachOnItsFolder(t *testing.T, p mcptest.Path, tool string, ids ...string) {
	t.Helper()
	var all []string
	for _, sc := range scenarios.All() {
		if sc.Tool == tool {
			all = append(all, sc.ID)
		}
	}
	if !slices.Equal(all, ids) {
		t.Fatalf("the scenarios of %s are %v; asked are %v", tool, all, ids)
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			sc := scenarioByID(t, id)
			if sc.Journals == "" {
				t.Fatalf("%s has no journal folder", id)
			}
			proc := mcptest.Start(t, serverProgram(t, journalDirArg(movedJournals(t, sc))))
			cs := proc.Connect(p)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})
	}
}

// askEachOfOneFolder starts the program on the journal folder that every
// scenario of ids shares, moved in time, and asks it each of them on path p,
// in a subtest named for its id. Each answer must pass its scenario's check.
func askEachOfOneFolder(t *testing.T, p mcptest.Path, ids ...string) {
	t.Helper()
	first := scenarioByID(t, ids[0])
	for _, id := range ids {
		if sc := scenarioByID(t, id); sc.Journals == "" || sc.Journals != first.Journals {
			t.Fatalf("%s is not asked against the folder of %s", id, first.ID)
		}
	}
	proc := mcptest.Start(t, serverProgram(t, journalDirArg(movedJournals(t, first))))
	cs := proc.Connect(p)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			sc := scenarioByID(t, id)
			got, _ := callScenario(t, proc, cs, sc)
			checkAnswer(t, sc, got)
		})
	}
	if err := proc.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
	}
}

// scenarioByID returns the owner's question with the given id.
func scenarioByID(t *testing.T, id string) scenarios.Scenario {
	t.Helper()
	for _, sc := range scenarios.All() {
		if sc.ID == id {
			return sc
		}
	}
	t.Fatalf("no scenario %q", id)
	return scenarios.Scenario{}
}

// replayScenario starts a replay server for the answers recorded for sc,
// the set under sc.SetID(): the same set app's in-process tests use, served
// as if recorded earlier by earlier. The child runs on the real clock, so
// the set is served re-based: each row is as old as it was when the set was
// recorded, and no test here compares an age or a timestamp with a fixed
// value.
func replayScenario(t *testing.T, sc scenarios.Scenario, earlier time.Duration) *spanshtest.Server {
	t.Helper()
	set, err := scenarios.Set(sc.SetID())
	if err != nil {
		t.Fatal(err)
	}
	return spanshtest.New(t, set, spanshtest.Options{Mode: spanshtest.Rebased, Earlier: earlier})
}

// callScenario makes sc's tool call on cs and returns the answer, decoded
// from its JSON text, and how long the call took. It fails the test on a
// protocol error or an error result. The server checks the encoded answer
// against the tool's output schema before it sends it, so an answer that is
// not an error has passed that check.
func callScenario(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession, sc scenarios.Scenario) (map[string]any, time.Duration) {
	t.Helper()
	start := time.Now()
	res, err := cs.CallTool(callContext(t), &mcp.CallToolParams{Name: sc.Tool, Arguments: sc.Args})
	took := time.Since(start)
	if err != nil {
		t.Fatalf("%s: calling %s: %v\nstderr:\n%s", sc.ID, sc.Tool, err, proc.Stderr())
	}
	if len(res.Content) != 1 {
		t.Fatalf("%s: the result has %d content blocks, want 1: %+v", sc.ID, len(res.Content), res.Content)
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("%s: the content block is %T, want *mcp.TextContent", sc.ID, res.Content[0])
	}
	if res.IsError {
		t.Fatalf("%s: the result is an error: %s\nstderr:\n%s", sc.ID, tc.Text, proc.Stderr())
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(tc.Text), &got); err != nil {
		t.Fatalf("%s: the result text is not a JSON object: %v\n%s", sc.ID, err, tc.Text)
	}
	return got, took
}

// checkAnswer fails the test unless got passes sc's Check and, where sc
// wants rows, has at least one.
func checkAnswer(t *testing.T, sc scenarios.Scenario, got map[string]any) {
	t.Helper()
	if err := sc.Check(got); err != nil {
		t.Errorf("%s: the answer fails the scenario's check: %v", sc.ID, err)
	}
	if sc.WantRows && len(sc.Rows(got)) == 0 {
		t.Errorf("%s: the answer has no rows; a correct answer has at least one", sc.ID)
	}
}
