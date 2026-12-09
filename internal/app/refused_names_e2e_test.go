package app

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// moduleListPath is the path of Spansh's list of module names.
const moduleListPath = "/api/stations/field_values/modules"

// TestRefusedNamesThroughTheServer checks, through the real server and the
// recorded answers of Spansh, the two refusals that cycle 24's readings of a
// typed name became. Scenario M3's call with the commodity named with an s
// too many is refused with the long commodity list held back: it offers the
// name as Spansh writes it first, at most search.MaxWordMatches names in all,
// says how many names the list holds, and shows no other name of it.
// Scenario P2's call with the module named FSD, which app's abbreviations
// rank, is refused with "Frame Shift Drive" first and the whole module list.
// Each is within the result budget, fetches the list it needs once and sends
// no search.
func TestRefusedNamesThroughTheServer(t *testing.T) {
	t.Run("held_back", func(t *testing.T) {
		sc := scenarioByID(t, "M3")
		args := maps.Clone(sc.Args)
		args["commodity"] = "Agronomic Treatments"
		list := recordedList(t, sc, search.VocabCommodity)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _, srv := askScenario(t, sc, p)
			text := errorText(t, callTool(t, cs, sc.Tool, args))
			offered := quotedNames(t, text, "Agronomic Treatments")
			t.Logf("refusal: %d characters, %d names offered of a list of %d", len(text), len(offered), len(list))
			if len(offered) == 0 || offered[0] != "Agronomic Treatment" {
				t.Errorf("the names offered are %q, want \"Agronomic Treatment\" first", offered)
			}
			if len(offered) > search.MaxWordMatches {
				t.Errorf("the refusal offers %d names, want at most %d: the list is held back", len(offered), search.MaxWordMatches)
			}
			if want := "holds " + strconv.Itoa(len(list)) + " names"; !strings.Contains(text, want) {
				t.Errorf("the refusal does not say how many names the list holds (%q): %s", want, text)
			}
			if shown := countShown(text, list); shown != len(offered) {
				t.Errorf("the refusal shows %d names of the list and offers %d: it shows more of a held-back list", shown, len(offered))
			}
			if strings.Contains(text, "Every commodity Spansh lists") {
				t.Errorf("the refusal calls a held-back list whole: %s", text)
			}
			withinBudgetOnce(t, text, srv.RequestsTo(marketListPath), srv.RequestsTo(searchPath))
		})
	})

	t.Run("fsd", func(t *testing.T) {
		sc := scenarioByID(t, "P2")
		args := maps.Clone(sc.Args)
		args["modules"] = []any{map[string]any{"name": "FSD", "class": 5, "rating": "A"}}
		list := recordedList(t, sc, search.VocabModule)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _, srv := askScenario(t, sc, p)
			text := errorText(t, callTool(t, cs, sc.Tool, args))
			offered := quotedNames(t, text, "FSD")
			t.Logf("refusal: %d characters, %d names in quotes of a list of %d", len(text), len(offered), len(list))
			if len(offered) == 0 || offered[0] != "Frame Shift Drive" {
				t.Errorf("the names offered are %.200q, want \"Frame Shift Drive\" first", offered)
			}
			if shown := countShown(text, list); shown != len(list) {
				t.Errorf("the refusal shows %d of the %d names of the recorded module list, want every one", shown, len(list))
			}
			withinBudgetOnce(t, text, srv.RequestsTo(moduleListPath), srv.RequestsTo(searchPath))
		})
	})
}

// liveTestFile is the live test file of cmd/elite-mcp, relative to this
// package's directory, where go test runs. The archtest rules forbid that
// package to import search, so it writes search.MaxWordMatches out there as
// liveMaxWordMatches.
const liveTestFile = "../../cmd/elite-mcp/live_test.go"

// liveMaxWordMatchesLine finds the line of liveTestFile that declares
// liveMaxWordMatches, and its value.
var liveMaxWordMatchesLine = regexp.MustCompile(`(?m)^const liveMaxWordMatches = (\d+)\r?$`)

// TestLiveMaxWordMatchesIsSearchs holds the copy of search.MaxWordMatches in
// cmd/elite-mcp/live_test.go to its source: it reads that file, and fails
// when the copy is not declared there exactly once or differs from the limit.
func TestLiveMaxWordMatchesIsSearchs(t *testing.T) {
	src, err := os.ReadFile(liveTestFile)
	if err != nil {
		t.Fatalf("reading %s: %v", liveTestFile, err)
	}
	found := liveMaxWordMatchesLine.FindAllSubmatch(src, -1)
	if len(found) != 1 {
		t.Fatalf("%s declares liveMaxWordMatches as an integer constant %d times, want once", liveTestFile, len(found))
	}
	copied, err := strconv.Atoi(string(found[0][1]))
	if err != nil {
		t.Fatalf("reading liveMaxWordMatches in %s: %v", liveTestFile, err)
	}
	if copied != search.MaxWordMatches {
		t.Fatalf("search.MaxWordMatches is %d, the copy is %d: update liveMaxWordMatches in %s", search.MaxWordMatches, copied, liveTestFile)
	}
}

// recordedList returns the names, each once, that the source reads for v
// from sc's recorded set, through a replay server of its own, so that the
// server under test is sent only its own requests.
func recordedList(t *testing.T, sc scenarios.Scenario, v search.OpenVocabulary) []string {
	t.Helper()
	set, err := scenarios.Set(sc.SetID())
	if err != nil {
		t.Fatal(err)
	}
	return listOf(t, set, v)
}

// listOf returns the names, each once, that the source reads for v from
// the recorded set.
func listOf(t *testing.T, set fs.FS, v search.OpenVocabulary) []string {
	t.Helper()
	srv := replay(t, set)
	names, err := spansh.New(upstream.New(upstream.Options{Clock: noWait{}}), srv.URL()).Names(context.Background(), v)
	if err != nil {
		t.Fatalf("reading the recorded %s list: %v", v, err)
	}
	var once []string
	for _, n := range names {
		if !slices.Contains(once, n) {
			once = append(once, n)
		}
	}
	if len(once) == 0 {
		t.Fatalf("the recorded %s list is empty", v)
	}
	return once
}

// quoted finds every name in quotes in a refusal's text.
var quoted = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// quotedNames returns the names in quotes in text, in order, each once,
// leaving out typed, the name the call gave.
func quotedNames(t *testing.T, text, typed string) []string {
	t.Helper()
	var out []string
	for _, q := range quoted.FindAllString(text, -1) {
		name, err := strconv.Unquote(q)
		if err != nil {
			t.Fatalf("%s in the refusal does not unquote: %v", q, err)
		}
		if name != typed && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// countShown returns how many names of list text shows in quotes.
func countShown(text string, list []string) int {
	n := 0
	for _, name := range list {
		if strings.Contains(text, strconv.Quote(name)) {
			n++
		}
	}
	return n
}

// withinBudgetOnce checks that a refusal's text is within the result budget,
// that the list it needed was fetched once and that no search was sent.
func withinBudgetOnce(t *testing.T, text string, listFetches, searches int) {
	t.Helper()
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("the refusal is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
	if listFetches != 1 {
		t.Errorf("the list was fetched %d times, want 1", listFetches)
	}
	if searches != 0 {
		t.Errorf("%d searches were sent, want none", searches)
	}
}
