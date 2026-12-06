package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The end-to-end tests of the state tools: the real server on a journal
// folder of the test's own, written with journaltest. No test here, and no
// test of this package, reads the real journal folder.

// statusTool is the state tool these tests call.
const statusTool = "commander_status"

// flagName is the journal folder flag as a folder problem's text names it.
var flagName = "--" + config.JournalDirFlag

// missingFolderText is what the text of a folder that does not exist says.
const missingFolderText = "journal folder was not found"

// The names of the counts a state call adds to its log line.
var stateCounts = []string{"lines_read", "lines_dropped", "files_walked"}

// commanderScenario returns the scenario CS1, whose folder these tests use.
func commanderScenario(t *testing.T) scenarios.Scenario {
	t.Helper()
	for _, sc := range scenarios.All() {
		if sc.ID == "CS1" {
			return sc
		}
	}
	t.Fatal("no scenario CS1")
	return scenarios.Scenario{}
}

// storedFolder returns the stored journal folder of sc.
func storedFolder(t *testing.T, sc scenarios.Scenario) scenarios.JournalFolder {
	t.Helper()
	jf, err := scenarios.Journals(sc.Journals)
	if err != nil {
		t.Fatal(err)
	}
	return jf
}

// countsOf returns the counts of a tool call's log line, failing the test
// when the line has none.
func countsOf(t *testing.T, call map[string]any) map[string]any {
	t.Helper()
	counts, ok := call["counts"].(map[string]any)
	if !ok {
		t.Fatalf("the tool call's log line has no counts: %v", call)
	}
	return counts
}

// oneToolCall returns the one tool call log line of logs.
func oneToolCall(t *testing.T, logs *mcptest.LogBuffer) map[string]any {
	t.Helper()
	calls := logs.ToolCalls(t)
	if len(calls) != 1 {
		t.Fatalf("%d tool call log lines, want 1: %v", len(calls), calls)
	}
	return calls[0]
}

// journalLines counts the lines of the journal files in dir.
func journalLines(t *testing.T, dir string) (lines, files int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "Journal.") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files++
		lines += strings.Count(string(data), "\n")
	}
	return lines, files
}

// TestStateToolWithNoJournalFolder checks that the state tool, on a journal
// folder that does not exist, answers with an error result that names the
// problem and the flag and never the path, and that the path goes to the
// log.
func TestStateToolWithNoJournalFolder(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		missing := missingJournalDir(t)
		cs, logs := connectToJournals(t, missing, time.Now(), p)
		text := errorText(t, callTool(t, cs, statusTool, map[string]any{}))
		for _, want := range []string{missingFolderText, flagName} {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
		if strings.Contains(text, missing) || strings.Contains(text, filepath.Base(missing)) {
			t.Errorf("the error names the path: %s", text)
		}
		call := oneToolCall(t, logs)
		detail, _ := call["error"].(string)
		if call["outcome"] != "error" || !strings.Contains(detail, strconv.Quote(missing)) {
			t.Errorf("the log line does not carry the path of the folder: %v", call)
		}
	})
}

// TestNothingIsReadBeforeTheFirstStateCall checks that building the server,
// the handshake, listing the tools and a search read nothing of the journal
// folder and do not look for it: the server is built on a path where no
// folder is, the folder is put there only after all that, and the first
// state call then reads every line of it.
func TestNothingIsReadBeforeTheFirstStateCall(t *testing.T) {
	sc := commanderScenario(t)
	jf := storedFolder(t, sc)
	dir := filepath.Join(t.TempDir(), "journals")

	srv := replay(t, appSet())
	cs, logs := connectWith(t, jf.AskedAt, mcptest.Newest, "--spansh-url="+srv.URL(), flagName+"="+dir)
	listTools(t, cs)
	mcptest.Answer(t, callTool(t, cs, "find_stations", map[string]any{
		"reference_system":  "Sol",
		"technology_broker": []string{"guardian"},
		"max_distance_ly":   5,
	}))
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the journal folder exists before the test put it there: %v", err)
	}

	written := journaltest.WriteStored(t, jf.Files)
	if err := os.Rename(written.Dir(), dir); err != nil {
		t.Fatal(err)
	}
	lines, files := journalLines(t, dir)

	_, got := mcptest.Answer(t, callTool(t, cs, statusTool, map[string]any{}))
	if err := sc.Check(got); err != nil {
		t.Errorf("the first state call does not answer from the folder: %v", err)
	}
	calls := logs.ToolCalls(t)
	counts := countsOf(t, calls[len(calls)-1])
	if counts["lines_read"] != float64(lines) || counts["files_walked"] != float64(files) {
		t.Errorf("the first state call read %v lines of %v files, want all %d lines of %d files: something was read before it",
			counts["lines_read"], counts["files_walked"], lines, files)
	}
}

// fileState is what a test compares of a file to show it was not changed.
type fileState struct {
	data    string
	modTime time.Time
}

// snapshot returns the state of every file in dir, by name.
func snapshot(t *testing.T, dir string) map[string]fileState {
	t.Helper()
	out := map[string]fileState{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		out[rel] = fileState{data: string(data), modTime: info.ModTime()}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestJournalFolderIsUnchangedByACall checks that a state call changes
// nothing in the journal folder: the same files, byte for byte, with the
// same modification times, and no file added.
func TestJournalFolderIsUnchangedByACall(t *testing.T) {
	sc := commanderScenario(t)
	jf := storedFolder(t, sc)
	f := journaltest.WriteStored(t, jf.Files)
	before := snapshot(t, f.Dir())

	cs, _ := connectToJournals(t, f.Dir(), jf.AskedAt, mcptest.Newest)
	for range 2 {
		mcptest.Answer(t, callTool(t, cs, statusTool, map[string]any{}))
	}

	after := snapshot(t, f.Dir())
	if !slices.Equal(slices.Sorted(maps.Keys(after)), slices.Sorted(maps.Keys(before))) {
		t.Fatalf("the folder held %v and holds %v after the calls", slices.Sorted(maps.Keys(before)), slices.Sorted(maps.Keys(after)))
	}
	for name, b := range before {
		if a := after[name]; a.data != b.data || !a.modTime.Equal(b.modTime) {
			t.Errorf("%s changed in the call", name)
		}
	}
}

// TestBadLineEndToEnd checks that a journal line that is not JSON is
// skipped: the answer is given from the other lines, carries a warning, and
// the call's log line counts the line dropped.
func TestBadLineEndToEnd(t *testing.T) {
	at := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1),
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
		journaltest.NotJSON,
		journaltest.Location{At: at, Docked: true}.Line(),
		journaltest.Missions{At: at}.Line(),
		journaltest.Loadout{At: at}.Line(),
	)
	cs, logs := connectToJournals(t, f.Dir(), at.Add(time.Minute), mcptest.Newest)
	_, got := mcptest.Answer(t, callTool(t, cs, statusTool, map[string]any{}))

	if got["system"] != journaltest.DefaultSystem || got["docked"] != true {
		t.Errorf("the answer is not given from the good lines: %v", got)
	}
	warnings, _ := got["warnings"].([]any)
	found := false
	for _, w := range warnings {
		if s, _ := w.(string); strings.Contains(s, "1 line") {
			found = true
		}
	}
	if !found {
		t.Errorf("the answer has no warning of the line dropped: %v", got["warnings"])
	}
	if counts := countsOf(t, oneToolCall(t, logs)); counts["lines_dropped"] != 1.0 || counts["lines_read"] != 7.0 {
		t.Errorf("the log line counts %v, want 1 of 7 lines dropped", counts)
	}
}

// TestLogHoldsCountsAndNoJournalValue fills a journal folder with marker
// values, makes a state call with the log at debug level, and checks that
// the call's log line holds the three counts as numbers, and that no marker
// is anywhere in the log: what the journal says reaches the model and never
// the log.
func TestLogHoldsCountsAndNoJournalValue(t *testing.T) {
	const marker = "MARKER"
	at := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1),
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at, FID: marker + "FID", Name: marker + " Commander"}.Line(),
		journaltest.LoadGame{
			At: at, FID: marker + "FID", Commander: marker + " Commander",
			Ship: marker + "_ship", ShipLocalised: marker + " Ship Type",
			ShipName: marker + " Ship Name", ShipIdent: marker + "-ID",
		}.Line(),
		journaltest.Location{
			At: at, StarSystem: marker + " System", Body: marker + " Body", Docked: true,
			StationName: marker + " Station", StationType: marker + "Type",
		}.Line(),
		journaltest.Missions{At: at}.Line(),
	)
	f.WriteSide(journaltest.StatusFile, journaltest.Status{At: at.Add(time.Second), LegalState: marker + "Legal"}.Line())

	cs, logs := connectToJournals(t, f.Dir(), at.Add(time.Minute), mcptest.Newest)
	_, got := mcptest.Answer(t, callTool(t, cs, statusTool, map[string]any{}))
	if got["commander"] != marker+" Commander" || got["system"] != marker+" System" {
		t.Fatalf("the answer is not given from the marked folder: %v", got)
	}

	counts := countsOf(t, oneToolCall(t, logs))
	for _, name := range stateCounts {
		if _, ok := counts[name].(float64); !ok {
			t.Errorf("the log line's count %s is %v, want a number", name, counts[name])
		}
	}
	if strings.Contains(strings.ToUpper(logs.String()), marker) {
		t.Errorf("the log holds a value of the journal:\n%s", logs.String())
	}
}

// TestNoTestServerUsesTheDefaultFolder checks that no server a test of this
// package builds reads the default journal folder, which on this PC is the
// owner's. Every server is built by testServer, which no test bypasses: New
// is called nowhere else in the package's tests. And the servers the helpers
// build answer the state tool with the text of a folder that does not exist,
// which neither the owner's folder nor a system without a default folder
// gives.
func TestNoTestServerUsesTheDefaultFolder(t *testing.T) {
	t.Run("new_is_called_only_by_testServer", func(t *testing.T) {
		files, err := filepath.Glob("*_test.go")
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		calls := 0
		for _, file := range files {
			f, err := parser.ParseFile(fset, file, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "New" {
						calls++
						if fn.Name.Name != "testServer" {
							t.Errorf("%s: %s calls New; build the server with testServer", fset.Position(call.Pos()), fn.Name.Name)
						}
					}
					return true
				})
			}
		}
		if calls != 1 {
			t.Errorf("New is called %d times in the tests, want once, in testServer", calls)
		}
	})

	for _, c := range []struct {
		name string
		cs   func(t *testing.T) *mcp.ClientSession
	}{
		{"newServer", func(t *testing.T) *mcp.ClientSession { return mcptest.Connect(t, newServer(t), mcptest.Newest) }},
		{"testServer_with_zero_options", func(t *testing.T) *mcp.ClientSession {
			return mcptest.Connect(t, testServer(t, Options{}), mcptest.Newest)
		}},
		{"connectTo", func(t *testing.T) *mcp.ClientSession {
			cs, _ := connectTo(t, replay(t, appSet()), mcptest.Newest)
			return cs
		}},
		{"connectToScenario_of_a_search", func(t *testing.T) *mcp.ClientSession {
			cs, _ := connectToScenario(t, scenarios.All()[0], mcptest.Newest)
			return cs
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := errorText(t, callTool(t, c.cs(t), statusTool, map[string]any{}))
			if !strings.Contains(text, missingFolderText) || !strings.Contains(text, flagName) {
				t.Errorf("the state tool did not report a journal folder of the test's own that does not exist: %s", text)
			}
		})
	}
}
