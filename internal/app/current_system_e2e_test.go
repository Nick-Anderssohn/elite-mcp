package app

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The end-to-end tests of a search that names no system: the real server,
// on a journal folder of the test's own written with journaltest, against
// this package's replay set. The player's systems here are public names the
// set has answers for, never a real player's.

// The answers of the replay set these tests use, each asked from the
// player's system instead of a named one.
var (
	// zeroResultArgs is TestZeroResultsEndToEnd's search without its system.
	zeroResultArgs = map[string]any{"technology_broker": []string{"guardian"}, "max_distance_ly": 5}
	// ignoredFilterArgs is TestIgnoredFilterEndToEnd's search without its
	// system: the set's answer to it breaks the search's contract.
	ignoredFilterArgs = map[string]any{
		"services":        []string{string(search.ServiceRecordCleaner)},
		"max_distance_ly": 15,
		"limit":           3,
	}
)

// misspeltSystem is a name the set's system lookup does not know, offering
// "Shinrarta Dezhra" instead.
const misspeltSystem = "Shinrata Dezhra"

// playerFolder writes a journal folder in which the player logs in and is
// placed in system, ten minutes before now, and returns its path. An empty
// system writes a login with no place.
func playerFolder(t *testing.T, system string, now time.Time) string {
	t.Helper()
	at := now.Add(-10 * time.Minute)
	lines := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
	}
	if system != "" {
		lines = append(lines, journaltest.Location{At: at, StarSystem: system, Docked: true}.Line())
	}
	lines = append(lines, journaltest.Missions{At: at}.Line())
	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1), lines...)
	return f.Dir()
}

// connectFromPlayer builds the server against the replay server srv, with
// the clock fixed at the time srv's set was recorded, on the journal folder
// dir, and connects a client to it on path p.
func connectFromPlayer(t *testing.T, srv *spanshtest.Server, dir string, p mcptest.Path) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	return connectWith(t, srv.RecordedAt(), p, "--spansh-url="+srv.URL(), flagName+"="+dir)
}

// checkReadCounts checks that the call's log line holds the three read
// counts, each a number.
func checkReadCounts(t *testing.T, call map[string]any) {
	t.Helper()
	counts := countsOf(t, call)
	for _, name := range stateCounts {
		if _, ok := counts[name].(float64); !ok {
			t.Errorf("the log line's count %s is %v, want a number", name, counts[name])
		}
	}
}

// TestSearchFromCurrentSystemEndToEnd checks the errors of a search that
// names no system when the player's system cannot be used: no journal
// folder, a folder that does not say where the player is, and a system
// Spansh does not know. No search is sent in any of them.
func TestSearchFromCurrentSystemEndToEnd(t *testing.T) {
	t.Run("no_journal_folder", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replay(t, appSet())
			missing := missingJournalDir(t)
			cs, _ := connectFromPlayer(t, srv, missing, p)
			text := errorText(t, callTool(t, cs, "find_stations", zeroResultArgs))
			for _, want := range []string{"No reference_system was named", "could not use a journal folder", flagName, "Ask the user"} {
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
				t.Errorf("%d requests reached Spansh, want none", n)
			}
		})
	})
	t.Run("no_location", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replay(t, appSet())
			cs, _ := connectFromPlayer(t, srv, playerFolder(t, "", srv.RecordedAt()), p)
			text := errorText(t, callTool(t, cs, "system_distance", map[string]any{"to_system": "Colonia"}))
			for _, want := range []string{"No from_system was named", "the game's journal files do not say where the player is", "Ask the user"} {
				if !strings.Contains(text, want) {
					t.Errorf("the error lacks %q: %s", want, text)
				}
			}
			if strings.Contains(text, flagName) {
				t.Errorf("the error names the flag, which only a folder problem does: %s", text)
			}
			if n := srv.Requests(); n != 0 {
				t.Errorf("%d requests reached Spansh, want none", n)
			}
		})
	})
	t.Run("system_unknown_to_spansh", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replay(t, appSet())
			cs, _ := connectFromPlayer(t, srv, playerFolder(t, misspeltSystem, srv.RecordedAt()), p)
			text := errorText(t, callTool(t, cs, "find_stations", map[string]any{}))
			for _, want := range []string{
				`"` + misspeltSystem + `"`,
				"the player's current system as read from the game's journal",
				"Spansh knows no system of that name",
				`"Shinrarta Dezhra"`,
				"Ask the user",
			} {
				if !strings.Contains(text, want) {
					t.Errorf("the error lacks %q: %s", want, text)
				}
			}
			for _, unwanted := range []string{"spelling", "the user meant"} {
				if strings.Contains(text, unwanted) {
					t.Errorf("the error says %q, blaming an argument the model did not type: %s", unwanted, text)
				}
			}
			if n := srv.RequestsTo(searchPath); n != 0 {
				t.Errorf("%d station searches were sent, want none", n)
			}
		})
	})
}

// TestSearchFromCurrentSystemLogsCounts checks the log line of a search
// from the player's system: it holds the three read counts, and never the
// player's system, whether the call answers or fails. On a failure it holds
// the kind of the failure and no part of the error's own text, the row that
// broke a contract among it.
func TestSearchFromCurrentSystemLogsCounts(t *testing.T) {
	t.Run("answer", func(t *testing.T) {
		srv := replay(t, appSet())
		cs, logs := connectFromPlayer(t, srv, playerFolder(t, "Sol", srv.RecordedAt()), mcptest.Newest)
		_, got := mcptest.Answer(t, callTool(t, cs, "find_stations", zeroResultArgs))
		if got["reference_system"] != "Sol" || got["reference_is_player_location"] != true {
			t.Errorf("the answer does not start from the player's system: %v", got)
		}
		call := oneToolCall(t, logs)
		checkReadCounts(t, call)
		if call["outcome"] != "ok" {
			t.Errorf("the call's outcome is %v, want ok", call["outcome"])
		}
		if strings.Contains(logs.String(), "Sol") {
			t.Errorf("the log names the player's system:\n%s", logs.String())
		}
	})
	t.Run("system_unknown_to_spansh", func(t *testing.T) {
		srv := replay(t, appSet())
		cs, logs := connectFromPlayer(t, srv, playerFolder(t, misspeltSystem, srv.RecordedAt()), mcptest.Newest)
		errorText(t, callTool(t, cs, "find_stations", map[string]any{}))
		call := oneToolCall(t, logs)
		checkReadCounts(t, call)
		if call["outcome"] != "error" {
			t.Errorf("the call's outcome is %v, want error", call["outcome"])
		}
		if strings.Contains(logs.String(), "Shinra") {
			t.Errorf("the log names the player's system:\n%s", logs.String())
		}
	})
	t.Run("source_contract_breach", func(t *testing.T) {
		srv := replay(t, appSet())
		cs, logs := connectFromPlayer(t, srv, playerFolder(t, "Sol", srv.RecordedAt()), mcptest.Newest)
		text := errorText(t, callTool(t, cs, "find_stations", ignoredFilterArgs))
		if !strings.Contains(text, "does not match the search") {
			t.Errorf("the error does not say Spansh broke the search's contract: %s", text)
		}
		call := oneToolCall(t, logs)
		checkReadCounts(t, call)
		detail, _ := call["error"].(string)
		if call["level"] != "WARN" || !strings.Contains(detail, "broke its contract") {
			t.Errorf("the log line does not say the source broke its contract: %v", call)
		}
		// The detail a named search logs, TestIgnoredFilterEndToEnd's: what
		// was broken, and a row of the answer.
		for _, part := range []string{"does not offer the service", "Ehrlich City", "Sol"} {
			if strings.Contains(logs.String(), part) {
				t.Errorf("the log holds %q, a part of the breach's own text:\n%s", part, logs.String())
			}
		}
	})
	t.Run("unexpected_error", func(t *testing.T) {
		// No answer Spansh gives makes an error the tools pass on unchanged:
		// those are bugs, such as a request address that does not parse. So
		// the search tools here search through a stub that fails so, and
		// get the player's system from the Tracker as New wires it.
		at := time.Date(3311, time.March, 14, 12, 0, 0, 0, time.UTC)
		failure := &url.Error{
			Op:  "parse",
			URL: "https://spansh.example/api/search/systems?q=Sol",
			Err: errors.New("invalid URL escape \"%zz\""),
		}
		cs, logs := connectStub(t, failingSearcher{err: failure}, playerFolder(t, "Sol", at), at)
		if text := errorText(t, callTool(t, cs, "find_stations", map[string]any{})); text != toolkit.GenericFailure {
			t.Errorf("the error is %q, want the generic failure", text)
		}
		call := oneToolCall(t, logs)
		checkReadCounts(t, call)
		detail, _ := call["error"].(string)
		if call["level"] != "ERROR" || !strings.Contains(detail, "unexpected error") {
			t.Errorf("the log line does not say the call failed unexpectedly: %v", call)
		}
		for _, part := range []string{failure.Error(), failure.URL, "invalid URL escape", "q=Sol", "Sol"} {
			if strings.Contains(logs.String(), part) {
				t.Errorf("the log holds %q, a part of the error's own text:\n%s", part, logs.String())
			}
		}
	})
}

// failingSearcher is a searchtools.Searcher whose every search fails with
// err.
type failingSearcher struct{ err error }

func (f failingSearcher) Stations(context.Context, search.StationQuery) (search.StationPage, error) {
	return search.StationPage{}, f.err
}

func (f failingSearcher) Bodies(context.Context, search.BodyQuery) (search.BodyPage, error) {
	return search.BodyPage{}, f.err
}

func (f failingSearcher) Systems(context.Context, search.SystemQuery) (search.SystemPage, error) {
	return search.SystemPage{}, f.err
}

func (f failingSearcher) Stars(context.Context, search.StarQuery) (search.StarPage, error) {
	return search.StarPage{}, f.err
}

func (f failingSearcher) Distance(context.Context, search.DistanceQuery) (search.SystemDistance, error) {
	return search.SystemDistance{}, f.err
}

func (f failingSearcher) SystemFactions(context.Context, string) (search.SystemFactions, error) {
	return search.SystemFactions{}, f.err
}

func (f failingSearcher) StationMarket(context.Context, search.StationMarketQuery) (search.StationMarket, error) {
	return search.StationMarket{}, f.err
}

func (f failingSearcher) PlanRoute(context.Context, search.RouteQuery) (search.Route, error) {
	return search.Route{}, f.err
}

func (f failingSearcher) CollectRoute(context.Context, search.RoutePlotQuery) (search.Route, error) {
	return search.Route{}, f.err
}

// connectStub builds a server with the search tools over svc and the
// player's system from a Tracker on the journal folder dir, wired as New
// wires them, on a clock fixed at now and a protected server logging at
// debug level, and connects a client on the newest path. It does not call
// New: it is for the one case no recorded answer can bring about.
func connectStub(t *testing.T, svc searchtools.Searcher, dir string, now time.Time) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	logs := &mcptest.LogBuffer{}
	s := mcp.NewServer(&mcp.Implementation{Name: "app-test", Version: "v0.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	toolkit.Protect(s, toolkit.Options{Logger: slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	clock := func() time.Time { return now }
	tracker := commander.NewTracker(journal.New(journal.Options{Dir: dir, Wait: noWait{}.Sleep}), clock)
	if err := searchtools.Register(s, svc, clock, journalOf(tracker), driveByName); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return mcptest.Connect(t, s, mcptest.Newest), logs
}

// TestNamedSearchWorksWithNoJournalFolder checks that a search that names
// its system answers on a server with no journal folder, as it always did,
// reading nothing: its answer holds none of the player's location, and its
// log line no read count.
func TestNamedSearchWorksWithNoJournalFolder(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs, logs := connectTo(t, replay(t, appSet()), p)
		args := map[string]any{"reference_system": "Sol"}
		for k, v := range zeroResultArgs {
			args[k] = v
		}
		_, got := mcptest.Answer(t, callTool(t, cs, "find_stations", args))
		for _, prop := range []string{"reference_is_player_location", "player_location_seen_at", "player_location_age_seconds"} {
			if _, ok := got[prop]; ok {
				t.Errorf("the answer holds %s: %v", prop, got)
			}
		}
		if _, ok := oneToolCall(t, logs)["counts"]; ok {
			t.Errorf("the named search's log line has read counts: %v", logs.ToolCalls(t))
		}
	})
}

// TestNamedSearchReadsNoJournalFile checks that a search that names its
// system reads nothing of a journal folder that is there: its log line has
// no read count, and the first state call after it reads every line of the
// folder.
func TestNamedSearchReadsNoJournalFile(t *testing.T) {
	srv := replay(t, appSet())
	dir := playerFolder(t, misspeltSystem, srv.RecordedAt())
	lines, files := journalLines(t, dir)
	cs, logs := connectFromPlayer(t, srv, dir, mcptest.Newest)

	args := map[string]any{"reference_system": "Sol"}
	for k, v := range zeroResultArgs {
		args[k] = v
	}
	mcptest.Answer(t, callTool(t, cs, "find_stations", args))
	if _, ok := oneToolCall(t, logs)["counts"]; ok {
		t.Errorf("the named search's log line has read counts: %v", logs.ToolCalls(t))
	}

	mcptest.Answer(t, callTool(t, cs, statusTool, map[string]any{}))
	calls := logs.ToolCalls(t)
	counts := countsOf(t, calls[len(calls)-1])
	if counts["lines_read"] != float64(lines) || counts["files_walked"] != float64(files) {
		t.Errorf("the state call read %v lines of %v files, want all %d lines of %d files: the search read some",
			counts["lines_read"], counts["files_walked"], lines, files)
	}
}

// TestEverySearchToolStartsFromThePlayersSystem asks each of the ten
// tools that start from a system its scenario that starts from Sol, with
// that system left out, on the stored folder current_system, whose player
// is in Sol, moved to the time the scenario's set was recorded. The server
// must send the replay server exactly what the scenario sends, and the
// answer must pass the scenario's Check and say it started from the
// player's system, placed there as long before the clock as its age says.
func TestEverySearchToolStartsFromThePlayersSystem(t *testing.T) {
	asked := scenarios.FromThePlayersSystem()
	var tools []string
	for _, sc := range asked {
		tools = append(tools, sc.Tool)
	}
	slices.Sort(tools)
	want := []string{
		"find_bodies", "find_commodity_markets", "find_ships_and_modules", "find_stars",
		"find_stations", "find_systems", "plan_route", "station_market", "system_distance", "system_factions",
	}
	if !slices.Equal(tools, want) {
		t.Errorf("scenarios are asked from the player's system for %v, want %v", tools, want)
	}
	for _, sc := range asked {
		t.Run(sc.Tool, func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				cs, _, srv := askScenario(t, sc, p)
				_, got := mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
				if err := sc.Check(got); err != nil {
					t.Errorf("the answer fails the check of %s: %v", sc.SetOf, err)
				}
				if sc.WantRows && len(sc.Rows(got)) == 0 {
					t.Error("the answer has no rows, and the recorded data has some")
				}
				checkPlayersLocation(t, sc.Tool, got, srv.RecordedAt())
				sameRequests(t, srv, scenarioByID(t, sc.SetOf), p)
			})
		})
	}
}

// checkPlayersLocation checks the three properties of an answer of tool
// that started from the player's system: the property that says so is true,
// and the age is the whole seconds from the time the player was placed
// there to now, the server's clock.
func checkPlayersLocation(t *testing.T, tool string, got map[string]any, now time.Time) {
	t.Helper()
	flag := "reference_is_player_location"
	switch tool {
	case "system_distance", "plan_route":
		flag = "from_is_player_location"
	case "system_factions":
		flag = "system_is_player_location"
	}
	if got[flag] != true {
		t.Errorf("the answer's %s is %v, want true", flag, got[flag])
	}
	text, _ := got["player_location_seen_at"].(string)
	seen, err := time.Parse(time.RFC3339, text)
	if err != nil {
		t.Fatalf("the answer's player_location_seen_at is %v: %v", got["player_location_seen_at"], err)
	}
	if want := now.Sub(seen).Seconds(); got["player_location_age_seconds"] != want || want < 0 {
		t.Errorf("the answer's player_location_age_seconds is %v, want %v: from %s to the clock, %s",
			got["player_location_age_seconds"], want, text, now.UTC().Format(time.RFC3339))
	}
}
