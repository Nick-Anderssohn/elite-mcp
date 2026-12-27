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
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxInstructionsChars is one more than the most characters the server
// instructions may have: every check is n >= maxInstructionsChars, so the
// text stays at most 4,089 characters. Claude Code cuts instructions at
// 4,096 characters. maxOverviewChars holds the overview well under it.
const maxInstructionsChars = 4_090

// checkInstructionsFit fails the test when the whole instructions text has
// maxInstructionsChars characters or more, saying its length and the limit.
func checkInstructionsFit(t *testing.T) {
	t.Helper()
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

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
// thing a model must know before it calls a tool. They say where a search
// starts: from the system the user names, or else from the system the
// player is in. They no longer tell the model to find or ask for a system
// first, or say the server does not know where the player is.
func TestInstructionsRules(t *testing.T) {
	checkInstructionsFit(t)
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
		"A search starts from the system the user names",                 // where a search starts
		"when none is named, it starts from the system the player is in", // and when none is named
		"the answer says so",
	} {
		if !strings.Contains(instructions, want) {
			t.Errorf("the instructions lack %q: %q", want, instructions)
		}
	}
	for _, unwanted := range []string{
		"Every search needs a reference system",
		"does not start from the player's position by itself",
		"for the system the player is in, or ask for it",
		"ask for it rather than guessing",
		"must be named",
		"does not know where the player is",
		"does not yet know where the player is",
		"does not know where you are",
	} {
		if strings.Contains(instructions, unwanted) {
			t.Errorf("the instructions say %q, which is no longer true: %q", unwanted, instructions)
		}
	}
}

// TestInstructionsSayToPassOnARefresh checks that the server instructions
// tell the model to pass on to the user what a state answer says refreshes a
// value the question needs, in the sentence about the player's state, and
// that they stay under the length limit.
func TestInstructionsSayToPassOnARefresh(t *testing.T) {
	checkInstructionsFit(t)
	_, state, ok := strings.Cut(instructions, "That state is read from the game's own journal files on this PC")
	if !ok {
		t.Fatalf("the instructions have no sentence about the player's state: %q", instructions)
	}
	state, _, _ = strings.Cut(state, ". ")
	for _, want := range []string{"how to refresh a value", "the question needs", "tell the user"} {
		if !strings.Contains(state, want) {
			t.Errorf("the sentence about the player's state lacks %q: %q", want, state)
		}
	}
}

// TestInstructionsSayTheSearchesCanBeSorted checks the sentence of the
// instructions on the order of a search's rows: it is word for word the one
// sentence planned, once, right after the overview of the searches and right
// before the sentence on where search data comes from; it speaks of all six
// searches and names no tool, not even by the words of its name.
func TestInstructionsSayTheSearchesCanBeSorted(t *testing.T) {
	const want = "A search near a system, for stations, commodity markets, bodies, stars or systems, lists the nearest first, " +
		"or a commodity's best price, and can be sorted by many other fields instead, highest or lowest first, " +
		"such as the most visited stations, the hottest stars or the most populous systems."
	if n := strings.Count(instructions, want); n != 1 {
		t.Fatalf("the instructions hold the sentence %d times, want once: %q", n, instructions)
	}
	if n := strings.Count(instructions, "sorted"); n != 1 {
		t.Errorf("the instructions speak of sorting %d times, want once: %q", n, instructions)
	}
	const before, after = "for the player's ship or another. ", " Search data comes from Spansh"
	if !strings.Contains(instructions, before+want+after) {
		t.Errorf("the sentence does not stand between the overview of the searches and where search data comes from: %q", instructions)
	}
	for _, name := range toolNames(listTools(t, mcptest.Connect(t, newServer(t), mcptest.Newest))) {
		if strings.Contains(name, "_") && strings.Contains(want, name) {
			t.Errorf("the sentence names the tool %s", name)
		}
	}
	checkInstructionsFit(t)
}

// maxRolePowerSentenceChars is the most characters the sentence of the
// instructions on a search by Powerplay role may have.
const maxRolePowerSentenceChars = 100

// TestInstructionsSayWhereTheRolePowerComesFrom checks the sentence of the
// instructions on a search by Powerplay role that names no Power: it is
// word for word the one sentence planned, once, right after the sentence
// that says where a search starts, at most maxRolePowerSentenceChars long;
// and the instructions stay under maxInstructionsChars.
func TestInstructionsSayWhereTheRolePowerComesFrom(t *testing.T) {
	const want = "A search by Powerplay role takes the pledged Power from those files when no Power is named."
	if n := strings.Count(instructions, want); n != 1 {
		t.Fatalf("the instructions hold the sentence %d times, want once: %q", n, instructions)
	}
	if got := strings.TrimSpace(rolePowerSentence); got != want {
		t.Errorf("rolePowerSentence is %q, want %q", got, want)
	}
	if n := utf8.RuneCountInString(want); n > maxRolePowerSentenceChars {
		t.Errorf("the sentence has %d characters, want at most %d", n, maxRolePowerSentenceChars)
	}
	const before = "A search starts from the system the user names; when none is named, it starts from the system the player is in, " +
		"read from those journal files, and the answer says so. "
	if !strings.Contains(instructions, before+want) {
		t.Errorf("the sentence does not come right after the one that says where a search starts: %q", instructions)
	}
	checkInstructionsFit(t)
}

// maxOverviewChars is the most characters the instructions may have. It
// leaves room under maxInstructionsChars as the areas of the overview grow.
const maxOverviewChars = 3_200

// instructionAreas are the areas of the overview the instructions give, each
// with the words that name it there.
var instructionAreas = map[string][]string{
	"stations":           {"nearest one with a given service"},
	"markets":            {"commodity markets to buy or sell at", "one named station's market"},
	"shipyards":          {"shipyard or outfitting sells given ships and modules"},
	"bodies":             {"planets, moons and stars"},
	"stars":              {"stars by kind"},
	"systems":            {"star systems by faction state", "every minor faction of one system"},
	"distance":           {"distance between two systems", "least number of jumps"},
	"real route":         {"a real route between two systems, jump by jump", "with or without neutron star boosts", "for the player's ship or another"},
	"where":              {"where they are, their ship, credits and legal state"},
	"loadout":            {"loadout, engineering, jump range and power"},
	"route":              {"plotted route"},
	"holdings":           {"materials, cargo and the last commodity market opened"},
	"engineering":        {"what an engineering plan takes", "material trader trades and synthesis"},
	"missions":           {"missions"},
	"ranks":              {"pilot ranks and reputation", "any minor faction met"},
	"career statistics":  {"lifetime career statistics"},
	"vouchers and fines": {"unclaimed bounties and combat bonds", "fines and bounties on the player"},
	"trades":             {"market purchases and sales"},
	"storage":            {"ships and modules in storage"},
	"Powerplay":          {"Powerplay pledge"},
	"current system":     {"politics and signals of the system the player is in"},
	"exobiology":         {"exobiology", "genera", "species' progress"},
}

// toolAreas maps every tool the server offers to the area of
// instructionAreas that covers it. A new tool's plan decides its area.
var toolAreas = map[string]string{
	"find_stations":           "stations",
	"find_commodity_markets":  "markets",
	"station_market":          "markets",
	"find_ships_and_modules":  "shipyards",
	"find_bodies":             "bodies",
	"find_stars":              "stars",
	"find_systems":            "systems",
	"system_factions":         "systems",
	"system_distance":         "distance",
	"plan_route":              "real route",
	"commander_status":        "where",
	"ship_loadout":            "loadout",
	"plotted_route":           "route",
	"materials":               "holdings",
	"ship_cargo":              "holdings",
	"current_market":          "holdings",
	"engineers":               "engineering",
	"engineering_plan":        "engineering",
	"material_trade":          "engineering",
	"synthesis":               "engineering",
	"missions":                "missions",
	"commander_ranks":         "ranks",
	"faction_reputation":      "ranks",
	"career_statistics":       "career statistics",
	"unclaimed_vouchers":      "vouchers and fines",
	"fines_and_bounties":      "vouchers and fines",
	"trade_log":               "trades",
	"stored_ships":            "storage",
	"stored_modules":          "storage",
	"powerplay_status":        "Powerplay",
	"current_system_politics": "current system",
	"current_system_signals":  "current system",
	"exobiology_log":          "exobiology",
}

// TestInstructionsAreAnOverviewByArea checks that the instructions are an
// overview, by area, of the kinds of question the server answers: every tool
// the server offers has an area, each area's words are in the instructions,
// no tool's name is, and the text has at most maxOverviewChars characters,
// under maxInstructionsChars.
func TestInstructionsAreAnOverviewByArea(t *testing.T) {
	cs := mcptest.Connect(t, newServer(t), mcptest.Newest)
	offered := toolNames(listTools(t, cs))

	t.Run("every_tool_has_an_area", func(t *testing.T) {
		for _, name := range offered {
			area, ok := toolAreas[name]
			switch {
			case !ok:
				t.Errorf("the server offers %s, which no area of the instructions covers: give it one in toolAreas", name)
			case instructionAreas[area] == nil:
				t.Errorf("%s is given the area %q, which instructionAreas lacks", name, area)
			}
		}
		covered := map[string]bool{}
		for name, area := range toolAreas {
			if !slices.Contains(offered, name) {
				t.Errorf("toolAreas names %s, which the server does not offer", name)
			}
			covered[area] = true
		}
		for area := range instructionAreas {
			if !covered[area] {
				t.Errorf("the area %q covers no tool", area)
			}
		}
	})

	t.Run("each_area_is_named", func(t *testing.T) {
		for area, words := range instructionAreas {
			for _, w := range words {
				if !strings.Contains(instructions, w) {
					t.Errorf("the instructions lack %q, of the area %s: %q", w, area, instructions)
				}
			}
		}
	})

	t.Run("names_no_tool", func(t *testing.T) {
		for _, name := range offered {
			if strings.Contains(name, "_") && strings.Contains(instructions, name) {
				t.Errorf("the instructions name the tool %s: %q", name, instructions)
			}
		}
	})

	t.Run("at_most_3200_characters", func(t *testing.T) {
		if maxOverviewChars >= maxInstructionsChars {
			t.Errorf("maxOverviewChars is %d, want under maxInstructionsChars, %d", maxOverviewChars, maxInstructionsChars)
		}
		n := utf8.RuneCountInString(instructions)
		if n > maxOverviewChars {
			t.Errorf("the instructions have %d characters, want at most %d", n, maxOverviewChars)
		}
		checkInstructionsFit(t)
		t.Logf("the instructions have %d characters", n)
	})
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
	"commander_status":        true,
	"ship_loadout":            true,
	"plotted_route":           true,
	"materials":               true,
	"ship_cargo":              true,
	"engineers":               true,
	"engineering_plan":        true,
	"material_trade":          true,
	"synthesis":               true,
	"missions":                true,
	"commander_ranks":         true,
	"unclaimed_vouchers":      true,
	"stored_ships":            true,
	"stored_modules":          true,
	"powerplay_status":        true,
	"current_system_politics": true,
	"current_system_signals":  true,
	"fines_and_bounties":      true,
	"trade_log":               true,
	"current_market":          true,
	"exobiology_log":          true,
	"career_statistics":       true,
	"faction_reputation":      true,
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
