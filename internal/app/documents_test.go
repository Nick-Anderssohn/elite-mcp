package app

import (
	"encoding/json"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// The documents for players that the tests hold to the server, relative to
// this package.
const (
	toolsDocument = "../../docs/tools.md"
	readme        = "../../README.md"
)

// readDocument returns the text of a document of the repository.
func readDocument(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// TestToolsDocumentCoversEveryTool checks that docs/tools.md has one heading
// for each tool the server offers, with text under it, and none for any other
// tool. A heading that names no tool is about them all.
func TestToolsDocumentCoversEveryTool(t *testing.T) {
	var got []string
	sections := strings.Split("\n"+readDocument(t, toolsDocument), "\n## ")
	for _, section := range sections[1:] {
		heading, text, _ := strings.Cut(section, "\n")
		m := toolHeading.FindStringSubmatch("## " + heading)
		if m == nil {
			continue
		}
		got = append(got, m[1])
		if strings.TrimSpace(text) == "" {
			t.Errorf("%s says nothing of %s", toolsDocument, m[1])
		}
	}
	slices.Sort(got)
	want := toolNames(listTools(t, mcptest.Connect(t, newServer(t), mcptest.Newest)))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s has headings for %v; the server offers %v", toolsDocument, got, want)
	}
}

// jsonExample is a block of JSON in a document.
var jsonExample = regexp.MustCompile("(?ms)^```json\n(.*?)^```$")

// TestReadmeExamples checks each JSON example of the README, which a player
// copies into an app's settings: it parses, it starts elite-mcp.exe by a full
// path with forward slashes, and its only argument, if any, is the journal
// folder.
func TestReadmeExamples(t *testing.T) {
	examples := jsonExample.FindAllStringSubmatch(readDocument(t, readme), -1)
	if len(examples) == 0 {
		t.Fatalf("%s has no JSON example, so this test checks nothing", readme)
	}
	fullPath := regexp.MustCompile(`^[A-Z]:/[^\\]+$`)
	for _, m := range examples {
		var example struct {
			Servers map[string]struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"mcpServers"`
		}
		dec := json.NewDecoder(strings.NewReader(m[1]))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&example); err != nil {
			t.Errorf("an example does not parse: %v\n%s", err, m[1])
			continue
		}
		server, ok := example.Servers[buildinfo.Name]
		if !ok || len(example.Servers) != 1 {
			t.Errorf("an example does not set up %s alone:\n%s", buildinfo.Name, m[1])
			continue
		}
		if !fullPath.MatchString(server.Command) || path.Base(server.Command) != "elite-mcp.exe" {
			t.Errorf("an example starts %q, want elite-mcp.exe by a full path with forward slashes", server.Command)
		}
		for _, arg := range server.Args {
			dir, ok := strings.CutPrefix(arg, "--"+config.JournalDirFlag+"=")
			if !ok || !fullPath.MatchString(dir) {
				t.Errorf("an example passes %q, want only --%s with a full path", arg, config.JournalDirFlag)
			}
		}
	}
}

// TestSearchSendsUserAgent checks that every request of a search, the lookups
// before it included, carries the User-Agent of buildinfo, which says where
// the project lives.
func TestSearchSendsUserAgent(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		sc := scenarioByID(t, "S1")
		cs, _, srv := askScenario(t, sc, p)
		mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
		if srv.RequestsTo(searchPath) == 0 {
			t.Fatal("the call sent no search, so this test checks nothing")
		}
		for i, got := range srv.UserAgents() {
			if want := buildinfo.UserAgent(); got != want {
				t.Errorf("request %d carries the User-Agent %q, want %q", i+1, got, want)
			}
		}
	})
}
