package app

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxInstructionsChars is the most characters the server instructions may
// have.
const maxInstructionsChars = 3000

func TestServerIdentity(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs := mcptest.Connect(t, newServer(t), p)
		info := cs.InitializeResult().ServerInfo
		if info == nil {
			t.Fatal("the server sent no server info")
		}
		if info.Name != buildinfo.Name || info.Version != buildinfo.Version {
			t.Errorf("server info = %q %q, want %q %q", info.Name, info.Version, buildinfo.Name, buildinfo.Version)
		}
	})
}

func TestInstructionsAreSent(t *testing.T) {
	if instructions == "" {
		t.Fatal("the instructions text is empty")
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs := mcptest.Connect(t, newServer(t), p)
		if got := cs.InitializeResult().Instructions; got != instructions {
			t.Errorf("instructions = %q, want %q", got, instructions)
		}
	})
}

// TestInstructionsRules checks the server instructions against the rules
// they are written to: key words first, under the length limit, and each
// thing a model must know before it calls a tool. They no longer say the
// server does not know where the player is: commander_status tells it.
func TestInstructionsRules(t *testing.T) {
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
	if !strings.HasPrefix(instructions, "Elite Dangerous") {
		t.Errorf("the instructions do not start with their key words, Elite Dangerous: %q", instructions)
	}
	for _, want := range []string{
		"finds stations",           // what the server is for
		"Spansh",                   // where the search data comes from
		"reported by players",      // who reports it
		"hours or days old",        // how old it can be
		"journal files on this PC", // where the player's state comes from
		"every answer says how old it is",
		"Every search needs a reference system", // what every search needs
		"does not start from the player's position by itself",
		"call " + searchtools.PlayerSystemTool + " for the system the player is in", // where to get it
	} {
		if !strings.Contains(instructions, want) {
			t.Errorf("the instructions lack %q: %q", want, instructions)
		}
	}
	for _, unwanted := range []string{
		"does not know where the player is",
		"does not yet know where the player is",
		"does not know where you are",
	} {
		if strings.Contains(instructions, unwanted) {
			t.Errorf("the instructions say %q, which is no longer true: %q", unwanted, instructions)
		}
	}
}

// TestInstructionsNameEveryTool checks that the server instructions name
// the kind of question each tool answers, and that every tool the server
// offers is in that list, so a new tool cannot be added without its words.
func TestInstructionsNameEveryTool(t *testing.T) {
	words := map[string][]string{
		"find_stations":          {"finds stations"},
		"find_commodity_markets": {"commodity markets", "buy or sell"},
		"find_ships_and_modules": {"ships and modules"},
		"find_bodies":            {"planets, moons and stars"},
		"find_systems":           {"star systems", "faction state", "allegiance", "security level", "Powerplay"},
		"find_stars":             {"stars by kind", "scoop fuel", "main star"},
		"system_distance":        {"distance between two systems", "least number of jumps"},
		"commander_status":       {"commander_status", "where the player is right now", "what ship they are flying", "how many credits"},
		"ship_loadout":           {"ship_loadout", "what is fitted to that ship", "engineering", "jump range", "power its modules draw"},
		"plotted_route":          {"plotted_route", "how many jumps are left", "route plotted in the galaxy map", "scoop fuel"},
		"materials":              {"materials", "raw, manufactured and encoded material the player holds", "its cap and the room left"},
		"ship_cargo":             {"ship_cargo", "cargo hold", "how much room is left", "stolen", "legal state"},
		"engineers":              {"engineers", "unlocked", "at what rank", "how to unlock them", "which kinds of module each works on"},
		"engineering_plan":       {"engineering_plan", "engineering plan", "rolls and materials", "experimental effect", "what the player holds and the shortfall"},
		"material_trade":         {"material_trade", "cheapest material trader trade", "from what the player holds", "trader's rates", "what an engineering plan needs"},
		"missions":               {"missions", "the player's missions", "where each sends them", "which expires first"},
		"commander_ranks":        {"commander_ranks", "pilot ranks", "progress toward each next rank"},
		"unclaimed_vouchers":     {"unclaimed_vouchers", "estimate", "unclaimed bounties and combat bonds", "by faction"},
		"stored_ships":           {"stored_ships", "ships in storage", "where each is"},
		"stored_modules":         {"stored_modules", "modules in storage", "by name, class and rating"},
	}
	for tool, ws := range words {
		for _, w := range ws {
			if !strings.Contains(instructions, w) {
				t.Errorf("the instructions lack %q, for %s: %q", w, tool, instructions)
			}
		}
	}
	cs := mcptest.Connect(t, newServer(t), mcptest.Newest)
	for _, name := range toolNames(listTools(t, cs)) {
		if _, ok := words[name]; !ok {
			t.Errorf("the server offers %s, which this test does not know the words for", name)
		}
	}
}

// TestSearchDescriptionsNameARealStateTool checks that the tool the search
// descriptions send the model to for the system the player is in is one the
// server offers, and a state tool: searchtools names it without importing
// the state tools, so only a test that sees both can check it.
func TestSearchDescriptionsNameARealStateTool(t *testing.T) {
	tools := listTools(t, mcptest.Connect(t, newServer(t), mcptest.Newest))
	var named *mcp.Tool
	for _, tool := range tools {
		if tool.Name == searchtools.PlayerSystemTool {
			named = tool
		}
	}
	if named == nil {
		t.Fatalf("the search descriptions name %s, which the server does not offer: %v", searchtools.PlayerSystemTool, toolNames(tools))
	}
	if !stateTools[named.Name] {
		t.Errorf("%s is not a state tool", named.Name)
	}
	searches := 0
	for _, tool := range tools {
		if stateTools[tool.Name] {
			continue
		}
		searches++
		if !strings.Contains(tool.Description, searchtools.PlayerSystemTool) {
			t.Errorf("the description of %s does not name %s", tool.Name, searchtools.PlayerSystemTool)
		}
	}
	if searches == 0 {
		t.Error("the server offers no search tool")
	}
}

// TestToolListIsStatic checks that the server advertises a tools capability
// without list-changed notifications and serves the same list each time.
// It replaces cycle 1's TestListsNoToolsWithStaticList, whose other half,
// that the list is empty, stopped being true when the first tool arrived.
func TestToolListIsStatic(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs := mcptest.Connect(t, newServer(t), p)

		caps := cs.InitializeResult().Capabilities
		if caps == nil || caps.Tools == nil {
			t.Fatalf("the server advertises no tools capability: %+v", caps)
		}
		if caps.Tools.ListChanged {
			t.Error("the tools capability announces list-changed notifications; the list is static")
		}

		first, second := toolNames(listTools(t, cs)), toolNames(listTools(t, cs))
		if len(first) == 0 {
			t.Fatal("tools/list returned no tools")
		}
		if !slices.Equal(first, second) {
			t.Errorf("tools/list changed between two calls: %v, then %v", first, second)
		}
	})
}

// stateTools are the tools that answer from the game's journal files on
// this PC. Every other tool searches, or measures, through Spansh.
var stateTools = map[string]bool{
	"commander_status":   true,
	"ship_loadout":       true,
	"plotted_route":      true,
	"materials":          true,
	"ship_cargo":         true,
	"engineers":          true,
	"engineering_plan":   true,
	"material_trade":     true,
	"missions":           true,
	"commander_ranks":    true,
	"unclaimed_vouchers": true,
	"stored_ships":       true,
	"stored_modules":     true,
}

// TestToolAnnotations checks that every tool is marked read-only, and that
// the tools that call Spansh are marked open-world and the state tools,
// which read files on this PC alone, are not.
func TestToolAnnotations(t *testing.T) {
	cs := mcptest.Connect(t, newServer(t), mcptest.Newest)
	for _, tool := range listTools(t, cs) {
		t.Run(tool.Name, func(t *testing.T) {
			a := tool.Annotations
			if a == nil {
				t.Fatal("the tool has no annotations")
			}
			if !a.ReadOnlyHint {
				t.Error("the tool is not marked read-only")
			}
			wantOpen := !stateTools[tool.Name]
			if a.OpenWorldHint == nil || *a.OpenWorldHint != wantOpen {
				t.Errorf("the tool's open-world hint is %v, want %t", a.OpenWorldHint, wantOpen)
			}
			if a.DestructiveHint != nil && *a.DestructiveHint {
				t.Error("the tool is marked destructive")
			}
		})
	}
}

// TestNewWithoutLogger checks that a nil logger is allowed: New must not
// need one to build a working server. The options are zero but for the
// journal folder of the test's own that testServer gives.
func TestNewWithoutLogger(t *testing.T) {
	cs := mcptest.Connect(t, testServer(t, Options{}), mcptest.Newest)
	if _, err := cs.ListTools(context.Background(), nil); err != nil {
		t.Fatalf("tools/list: %v", err)
	}
}

// TestEveryRequestIsProtected checks that New installs toolkit.Protect. An
// unknown tool name stays a protocol error, and only Protect writes the
// "tool call" log line, so its presence proves the wiring without a tool.
func TestEveryRequestIsProtected(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		logs := &mcptest.LogBuffer{}
		s := testServer(t, Options{Config: parseConfig(t), Logger: slog.New(slog.NewJSONHandler(logs, nil))})
		cs := mcptest.Connect(t, s, p)

		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "no_such_tool", Arguments: map[string]any{}})
		var wireErr *jsonrpc.Error
		if !errors.As(err, &wireErr) {
			t.Fatalf("calling an unknown tool: result %+v, error %T (%v); want a *jsonrpc.Error", res, err, err)
		}

		calls := logs.ToolCalls(t)
		if len(calls) != 1 || calls[0]["tool"] != "no_such_tool" || calls[0]["outcome"] != "error" {
			t.Errorf("tool call log lines = %v, want one for no_such_tool with outcome error", calls)
		}
	})
}

func toolNames(tools []*mcp.Tool) []string {
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.Name
	}
	return names
}
