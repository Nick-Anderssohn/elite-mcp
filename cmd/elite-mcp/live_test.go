package main

import (
	"errors"
	"flag"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// live turns on TestLiveScenarios, TestLiveFromCurrentSystem and
// TestLiveRefusedNames, which call the real Spansh API, read-only, through a
// built program:
//
//	go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp
//	go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp-dev.exe
//	go test ./cmd/elite-mcp -run '^TestLiveFromCurrentSystem$' -v -args -live -exe=bin/elite-mcp-dev.exe
//	go test ./cmd/elite-mcp -run '^TestLiveRefusedNames$' -v -args -live -exe=bin/elite-mcp-dev.exe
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
// RT1 makes Spansh plot a route, which keeps it busy for most of a minute.
// TestLiveFromCurrentSystem asks for the same route, so the two start at most
// two plots, and one when Spansh gives the same plot back. Neither starts one a
// second time: askRoute follows the plot it has.
//
// If Spansh answers differently from the verified research, this test fails.
// Do not change a scenario's Check, a verification rule or a golden file to
// make it pass: report what was asked and what came back.
func TestLiveScenarios(t *testing.T) {
	if !*live || *exe == "" {
		t.Skip("calls the real Spansh API through a built program; run with -args -live -exe=bin/elite-mcp-dev.exe")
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
var currentSystemLiveTools = []string{"find_commodity_markets", "station_market", "find_ships_and_modules", "find_bodies", "find_systems", "find_stars", "system_factions", "plan_route"}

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
// the six other search tools, of system_factions and of plan_route with its
// starting system left out, on the newest protocol path, from one process.
// The route is RT1's, for a ship whose every figure is in the call. The
// program is given a journal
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
		t.Skip("calls the real Spansh API through a built program; run with -args -live -exe=bin/elite-mcp-dev.exe")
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
// TestLiveFromCurrentSystem asks: one call for each of the ten tools that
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
	if len(wantTools) != 10 || !slices.Equal(tools, wantTools) {
		t.Errorf("the calls are of %v, want one of each of the ten tools that start from a system, %v", tools, wantTools)
	}
}

// askLive makes sc's call, logs how long it took, and checks the answer. An
// answer without rows, such as a distance, is logged whole: it is one figure.
// A route takes more than one call, so askRoute asks for it.
func askLive(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession, sc scenarios.Scenario) {
	t.Helper()
	if sc.Tool == routeTool {
		askRoute(t, proc, cs, sc)
		return
	}
	got, took := callScenario(t, proc, cs, sc)
	if sc.HasRows() {
		t.Logf("%s for %s answered in %v with %d rows of %v", sc.Tool, sc.ID, took, len(sc.Rows(got)), got["total"])
	} else {
		t.Logf("%s for %s answered in %v: %v", sc.Tool, sc.ID, took, got)
	}
	checkAnswer(t, sc, got)
}

// liveMaxWordMatches is search.MaxWordMatches, the most names a refusal of a
// held-back list offers. The archtest rules forbid this package to import
// search, so the value is written out here; app's
// TestLiveMaxWordMatchesIsSearchs reads this file and holds the value to
// search.MaxWordMatches, so keep the declaration on one line in this form.
const liveMaxWordMatches = 25

// liveLeastWholeCommodities is the fewest names a refusal that gives the
// whole commodity list offers: Spansh lists over 400 commodities, and a
// held-back list offers at most liveMaxWordMatches.
const liveLeastWholeCommodities = 300

// refusedAnswer is what TestLiveRefusedNames reads of a call's result: its
// one text, and whether it is an error result.
type refusedAnswer struct {
	text    string
	isError bool
}

// refusedNameCall is one call TestLiveRefusedNames makes: the name of its
// subtest, the tool and its arguments, the names the call types, which are
// not counted among the names offered, and the check of the answer.
type refusedNameCall struct {
	name  string
	tool  string
	args  map[string]any
	typed []string
	check func(a refusedAnswer, offered []string) error
}

// refusedNameCalls are the calls TestLiveRefusedNames makes, in order. Each
// names its reference system, Sol, so the program reads no journal file for
// it.
func refusedNameCalls() []refusedNameCall {
	commodity := func(name string) map[string]any {
		return map[string]any{"reference_system": "Sol", "commodity": name, "intent": "sell"}
	}
	return []refusedNameCall{
		{
			name:  "void_opals",
			tool:  "find_commodity_markets",
			args:  commodity("Void Opals"),
			typed: []string{"Void Opals"},
			check: func(a refusedAnswer, offered []string) error {
				if err := refused(a); err != nil {
					return err
				}
				if len(offered) == 0 || offered[0] != "Void Opal" {
					return errors.New(`the first name offered is not "Void Opal"`)
				}
				if len(offered) > liveMaxWordMatches {
					return fmt.Errorf("the refusal offers %d names, want at most %d: the commodity list is held back", len(offered), liveMaxWordMatches)
				}
				return nil
			},
		},
		{
			name:  "ltd",
			tool:  "find_commodity_markets",
			args:  commodity("LTD"),
			typed: []string{"LTD"},
			check: func(a refusedAnswer, offered []string) error {
				if err := refused(a); err != nil {
					return err
				}
				if len(offered) < liveLeastWholeCommodities {
					return fmt.Errorf("the refusal offers %d names, want at least %d: the whole commodity list", len(offered), liveLeastWholeCommodities)
				}
				return holdsQuoted(a.text, "Low Temperature Diamonds")
			},
		},
		{
			name:  "m_type_star",
			tool:  "find_bodies",
			args:  map[string]any{"reference_system": "Sol", "subtypes": []any{"M-type Star"}},
			typed: []string{"M-type Star"},
			check: func(a refusedAnswer, _ []string) error {
				if err := refused(a); err != nil {
					return err
				}
				return holdsQuoted(a.text, "M (Red dwarf) Star")
			},
		},
		{
			name: "fsd",
			tool: "find_ships_and_modules",
			args: map[string]any{
				"reference_system": "Sol",
				"modules":          []any{map[string]any{"name": "FSD", "class": 5, "rating": "A"}},
			},
			typed: []string{"FSD"},
			check: func(a refusedAnswer, _ []string) error {
				if err := refused(a); err != nil {
					return err
				}
				return holdsQuoted(a.text, "Frame Shift Drive", "Frame Shift Drive (SCO)", "Mk II Supercharge Optimised Frame Shift Drive (SCO)")
			},
		},
		{
			name: "two_names",
			tool: "find_bodies",
			args: map[string]any{
				"reference_system": "Sol",
				"subtypes":         []any{"Earth-like worlds"},
				"atmospheres":      []any{"CO2"},
			},
			typed: []string{"Earth-like worlds", "CO2"},
			check: func(a refusedAnswer, _ []string) error {
				if err := refused(a); err != nil {
					return err
				}
				return holdsQuoted(a.text, "Earth-like worlds", "CO2")
			},
		},
		{
			name:  "as_typed",
			tool:  "find_commodity_markets",
			args:  commodity("void opal"),
			typed: []string{"void opal"},
			check: func(a refusedAnswer, _ []string) error {
				if a.isError {
					return errors.New("the result is an error; the name as typed is Spansh's, in other capitals")
				}
				return nil
			},
		},
	}
}

// refused reports an error unless the answer is an error result. It shows
// nothing of the answer.
func refused(a refusedAnswer) error {
	if !a.isError {
		return errors.New("the result is not an error; want the name refused")
	}
	return nil
}

// holdsQuoted reports an error unless text holds each of names in quotes, as
// a refusal writes a name. It names only the names it was given.
func holdsQuoted(text string, names ...string) error {
	for _, n := range names {
		if !strings.Contains(text, strconv.Quote(n)) {
			return fmt.Errorf("the refusal does not hold %q in quotes", n)
		}
	}
	return nil
}

// quotedName finds a name in quotes, as a refusal writes one.
var quotedName = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// offeredNames returns the names in quotes in text, in order, each once,
// leaving out the names the call typed.
func offeredNames(text string, typed []string) []string {
	var out []string
	for _, q := range quotedName.FindAllString(text, -1) {
		name, err := strconv.Unquote(q)
		if err != nil {
			name = q
		}
		if !slices.Contains(typed, name) && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// TestLiveRefusedNames asks the built program, against the real Spansh, for
// names its lists lack, which the program refuses with the names to choose
// from: the commodity Void Opals, with a final s Spansh's name lacks, refused
// with the commodity list held back and Spansh's "Void Opal" first; LTD,
// which shares no word with any commodity, refused with the whole list;
// the kind of body M-type Star, refused with "M (Red dwarf) Star" among the
// names; the module FSD, refused with the three models of frame shift drive
// among the names; an unknown kind of body and an unknown atmosphere in one
// call, refused once with both; and void opal, Spansh's name in other
// capitals, which is found. It starts the program as TestLiveScenarios does,
// with a journal folder of its own where no folder is, and every call names
// its reference system, so no journal file is read. It makes its own calls,
// because callScenario stops a test on an error result. It logs, for each
// call, how long it took, the length of the text and the number of names in
// quotes, and nothing else of an answer. It does not check the result
// budget: this package may not import toolkit, and searchtools' and app's
// tests hold it.
//
// If Spansh answers differently, or no longer lists a name a check names,
// this test fails. Do not change a check to make it pass: report what was
// asked.
func TestLiveRefusedNames(t *testing.T) {
	if !*live || *exe == "" {
		t.Skip("calls the real Spansh API through a built program; run with -args -live -exe=bin/elite-mcp-dev.exe")
	}

	// Another live test's program may have just stopped, and nothing paces
	// two processes.
	time.Sleep(livePause)

	proc := mcptest.Start(t, serverProgram(t))
	cs := proc.Connect(mcptest.Newest)
	for i, c := range refusedNameCalls() {
		if i > 0 {
			time.Sleep(livePause)
		}
		t.Run(c.name, func(t *testing.T) {
			start := time.Now()
			res, err := cs.CallTool(callContext(t), &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
			took := time.Since(start)
			if err != nil {
				t.Fatalf("%s: calling %s: %v\nstderr:\n%s", c.name, c.tool, err, proc.Stderr())
			}
			text, ok := oneText(res)
			if !ok {
				t.Fatalf("%s: the result is not one text block", c.name)
			}
			a := refusedAnswer{text: text, isError: res.IsError}
			offered := offeredNames(text, c.typed)
			t.Logf("%s for %s answered in %v: %d characters, %d names in quotes", c.tool, c.name, took, len(text), len(offered))
			if err := c.check(a, offered); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
		})
	}
	if err := proc.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
	}
}

// TestLiveRefusedNamesChecks checks, without a flag, the checks
// TestLiveRefusedNames applies to its answers, on made-up texts: each passes
// a right answer and fails each wrong one. It also checks that the calls are
// the six of the live test, in order, and that each names Sol as its
// reference system, so no call reads a journal file.
func TestLiveRefusedNamesChecks(t *testing.T) {
	quoteAll := func(names ...string) string {
		quoted := make([]string, len(names))
		for i, n := range names {
			quoted[i] = strconv.Quote(n)
		}
		return strings.Join(quoted, ", ")
	}
	commodities := func(n int) []string {
		out := []string{"Low Temperature Diamonds"}
		for i := len(out); i < n; i++ {
			out = append(out, fmt.Sprintf("Made-up Commodity %d", i))
		}
		return out
	}
	refusal := func(typed string, names ...string) refusedAnswer {
		return refusedAnswer{text: fmt.Sprintf("No thing is named %q. Its names are: %s. No search was made.", typed, quoteAll(names...)), isError: true}
	}
	answer := refusedAnswer{text: `{"commodity":"Void Opal","stations":[]}`}
	fsds := []string{"Frame Shift Drive", "Frame Shift Drive (SCO)", "Mk II Supercharge Optimised Frame Shift Drive (SCO)"}
	cases := []struct {
		name string
		call string
		got  refusedAnswer
		ok   bool
	}{
		{"void_opals_right", "void_opals", refusal("Void Opals", "Void Opal", "Ngadandari Fire Opals"), true},
		{"void_opals_not_an_error", "void_opals", answer, false},
		{"void_opals_another_first", "void_opals", refusal("Void Opals", "Ngadandari Fire Opals", "Void Opal"), false},
		{"void_opals_none_offered", "void_opals", refusal("Void Opals"), false},
		{"void_opals_whole_list", "void_opals", refusal("Void Opals", append([]string{"Void Opal"}, commodities(liveMaxWordMatches)...)...), false},
		{"void_opals_exactly_25", "void_opals", refusal("Void Opals", append([]string{"Void Opal"}, commodities(liveMaxWordMatches-1)...)...), true},
		{"ltd_right", "ltd", refusal("LTD", commodities(liveLeastWholeCommodities)...), true},
		{"ltd_not_an_error", "ltd", answer, false},
		{"ltd_too_few", "ltd", refusal("LTD", commodities(liveLeastWholeCommodities-1)...), false},
		{"ltd_without_the_name", "ltd", refusal("LTD", commodities(liveLeastWholeCommodities + 1)[1:]...), false},
		{"m_type_star_right", "m_type_star", refusal("M-type Star", "MS-type Star", "M (Red dwarf) Star"), true},
		{"m_type_star_not_an_error", "m_type_star", answer, false},
		{"m_type_star_without_it", "m_type_star", refusal("M-type Star", "MS-type Star", "S-type Star"), false},
		{"m_type_star_unquoted", "m_type_star", refusedAnswer{text: "No body subtype is named M (Red dwarf) Star.", isError: true}, false},
		{"fsd_right", "fsd", refusal("FSD", fsds...), true},
		{"fsd_not_an_error", "fsd", answer, false},
		{"fsd_without_the_plain_drive", "fsd", refusal("FSD", fsds[1:]...), false},
		{"fsd_without_sco", "fsd", refusal("FSD", fsds[0], fsds[2]), false},
		{"fsd_without_mk_ii", "fsd", refusal("FSD", fsds[:2]...), false},
		{"two_names_right", "two_names", refusedAnswer{text: `No body subtype is named "Earth-like worlds". No atmosphere is named "CO2".`, isError: true}, true},
		{"two_names_not_an_error", "two_names", answer, false},
		{"two_names_one_name", "two_names", refusal("Earth-like worlds", "Earth-like world"), false},
		{"two_names_other_one", "two_names", refusal("CO2", "Carbon dioxide"), false},
		{"as_typed_right", "as_typed", answer, true},
		{"as_typed_refused", "as_typed", refusal("void opal", "Void Opal"), false},
	}
	calls := map[string]refusedNameCall{}
	var names []string
	for _, c := range refusedNameCalls() {
		calls[c.name] = c
		names = append(names, c.name)
		if system, _ := c.args["reference_system"].(string); system != "Sol" {
			t.Errorf("%s names the reference system %q, want Sol", c.name, system)
		}
	}
	if want := []string{"void_opals", "ltd", "m_type_star", "fsd", "two_names", "as_typed"}; !slices.Equal(names, want) {
		t.Errorf("the calls are %v, want %v", names, want)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			call, ok := calls[c.call]
			if !ok {
				t.Fatalf("no call %q", c.call)
			}
			if err := call.check(c.got, offeredNames(c.got.text, call.typed)); (err == nil) != c.ok {
				t.Errorf("check = %v, want ok %v", err, c.ok)
			}
		})
	}
	t.Run("offered_names", func(t *testing.T) {
		text := `No commodity is named "Void Opals". Names: "Void Opal", "Ngadandari Fire Opals", "Void Opal". None shares a word with "Void Opals".`
		got := offeredNames(text, []string{"Void Opals"})
		if want := []string{"Void Opal", "Ngadandari Fire Opals"}; !slices.Equal(got, want) {
			t.Errorf("offeredNames = %q, want %q: each name once, in order, the typed name left out", got, want)
		}
	})
}
