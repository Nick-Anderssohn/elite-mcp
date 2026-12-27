package searchtools_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeSearcher records the queries it is given and answers with page,
// bodyPage, systemPage, starPage, distance, factions, market or route, or err.
// Like search.Service, it normalises a query first and returns the domain's
// error for one that is invalid, refuses a blank system's factions, and
// completes the ship of a new route.
type fakeSearcher struct {
	mu          sync.Mutex
	queries     []search.StationQuery
	page        search.StationPage
	bodyQueries []search.BodyQuery
	bodyPage    search.BodyPage
	sysQueries  []search.SystemQuery
	systemPage  search.SystemPage
	starQueries []search.StarQuery
	starPage    search.StarPage
	distQueries []search.DistanceQuery
	distance    search.SystemDistance
	// factionsAsked are the systems whose factions the fake was asked for,
	// as the tool passed them on.
	factionsAsked []string
	factions      search.SystemFactions
	marketQueries []search.StationMarketQuery
	market        search.StationMarket
	routeQueries  []search.RouteQuery
	plotQueries   []search.RoutePlotQuery
	// route is the answer to both kinds of question on a route. A new route
	// gets its ship from the query, as the service gives it.
	route search.Route
	err   error
}

func (f *fakeSearcher) Stations(_ context.Context, q search.StationQuery) (search.StationPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queries = append(f.queries, q)
	if _, err := q.Normalize(); err != nil {
		return search.StationPage{}, err
	}
	if f.err != nil {
		return search.StationPage{}, f.err
	}
	return f.page, nil
}

func (f *fakeSearcher) Bodies(_ context.Context, q search.BodyQuery) (search.BodyPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.bodyQueries = append(f.bodyQueries, q)
	if _, err := q.Normalize(); err != nil {
		return search.BodyPage{}, err
	}
	if f.err != nil {
		return search.BodyPage{}, f.err
	}
	return f.bodyPage, nil
}

func (f *fakeSearcher) Systems(_ context.Context, q search.SystemQuery) (search.SystemPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sysQueries = append(f.sysQueries, q)
	if _, err := q.Normalize(); err != nil {
		return search.SystemPage{}, err
	}
	if f.err != nil {
		return search.SystemPage{}, f.err
	}
	return f.systemPage, nil
}

func (f *fakeSearcher) Stars(_ context.Context, q search.StarQuery) (search.StarPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starQueries = append(f.starQueries, q)
	if _, err := q.Normalize(); err != nil {
		return search.StarPage{}, err
	}
	if f.err != nil {
		return search.StarPage{}, f.err
	}
	return f.starPage, nil
}

func (f *fakeSearcher) Distance(_ context.Context, q search.DistanceQuery) (search.SystemDistance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.distQueries = append(f.distQueries, q)
	if _, err := q.Normalize(); err != nil {
		return search.SystemDistance{}, err
	}
	if f.err != nil {
		return search.SystemDistance{}, f.err
	}
	return f.distance, nil
}

func (f *fakeSearcher) SystemFactions(_ context.Context, system string) (search.SystemFactions, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.factionsAsked = append(f.factionsAsked, system)
	if strings.TrimSpace(system) == "" {
		return search.SystemFactions{}, &search.InvalidQueryError{Field: "System", Problem: search.ProblemMissing, Value: system}
	}
	if f.err != nil {
		return search.SystemFactions{}, f.err
	}
	return f.factions, nil
}

func (f *fakeSearcher) StationMarket(_ context.Context, q search.StationMarketQuery) (search.StationMarket, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.marketQueries = append(f.marketQueries, q)
	if _, err := q.Normalize(); err != nil {
		return search.StationMarket{}, err
	}
	if f.err != nil {
		return search.StationMarket{}, f.err
	}
	return f.market, nil
}

func (f *fakeSearcher) PlanRoute(_ context.Context, q search.RouteQuery) (search.Route, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routeQueries = append(f.routeQueries, q)
	n, err := q.Normalize()
	if err != nil {
		return search.Route{}, err
	}
	ship, err := search.CompleteRouteShip(n.Figures, n.Drive, n.Ship)
	if err != nil {
		return search.Route{}, err
	}
	if f.err != nil {
		return search.Route{}, f.err
	}
	r := f.route
	r.Ship = ship
	return r, nil
}

func (f *fakeSearcher) CollectRoute(_ context.Context, q search.RoutePlotQuery) (search.Route, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.plotQueries = append(f.plotQueries, q)
	if _, err := q.Normalize(); err != nil {
		return search.Route{}, err
	}
	if f.err != nil {
		return search.Route{}, f.err
	}
	return f.route, nil
}

// lastMarketQuery returns the one station market query the fake was given,
// failing the test when it was also given any other query.
func (f *fakeSearcher) lastMarketQuery(t *testing.T) search.StationMarketQuery {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	others := len(f.queries) + len(f.bodyQueries) + len(f.sysQueries) + len(f.starQueries) + len(f.distQueries) + len(f.factionsAsked)
	if len(f.marketQueries) != 1 || others != 0 {
		t.Fatalf("the searcher got %d station market queries and %d other queries, want 1 and 0", len(f.marketQueries), others)
	}
	return f.marketQueries[0]
}

// lastFactionsSystem returns the one system whose factions the fake was
// asked for, failing the test when it was also given any query.
func (f *fakeSearcher) lastFactionsSystem(t *testing.T) string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	others := len(f.queries) + len(f.bodyQueries) + len(f.sysQueries) + len(f.starQueries) + len(f.distQueries) + len(f.marketQueries)
	if len(f.factionsAsked) != 1 || others != 0 {
		t.Fatalf("the searcher was asked for the factions of %d systems and got %d queries, want 1 and 0", len(f.factionsAsked), others)
	}
	return f.factionsAsked[0]
}

// lastDistanceQuery returns the one distance query the fake was given,
// failing the test when it was also given any search query.
func (f *fakeSearcher) lastDistanceQuery(t *testing.T) search.DistanceQuery {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	others := len(f.queries) + len(f.bodyQueries) + len(f.sysQueries) + len(f.starQueries) + len(f.factionsAsked) + len(f.marketQueries)
	if len(f.distQueries) != 1 || others != 0 {
		t.Fatalf("the searcher got %d distance queries and %d other queries, want 1 and 0", len(f.distQueries), others)
	}
	return f.distQueries[0]
}

// lastStarQuery returns the one star query the fake was given, failing the
// test when it was also given any other query.
func (f *fakeSearcher) lastStarQuery(t *testing.T) search.StarQuery {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.starQueries) != 1 || len(f.queries) != 0 || len(f.bodyQueries) != 0 || len(f.sysQueries) != 0 {
		t.Fatalf("the searcher got %d star, %d station, %d body and %d system queries, want 1, 0, 0 and 0",
			len(f.starQueries), len(f.queries), len(f.bodyQueries), len(f.sysQueries))
	}
	return f.starQueries[0]
}

// lastSystemQuery returns the one system query the fake was given, failing
// the test when it was also given a station or body query.
func (f *fakeSearcher) lastSystemQuery(t *testing.T) search.SystemQuery {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sysQueries) != 1 || len(f.queries) != 0 || len(f.bodyQueries) != 0 {
		t.Fatalf("the searcher got %d system, %d station and %d body queries, want 1, 0 and 0",
			len(f.sysQueries), len(f.queries), len(f.bodyQueries))
	}
	return f.sysQueries[0]
}

// lastBodyQuery returns the one body query the fake was given, failing the
// test when it was also given a station query.
func (f *fakeSearcher) lastBodyQuery(t *testing.T) search.BodyQuery {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.bodyQueries) != 1 || len(f.queries) != 0 {
		t.Fatalf("the searcher got %d body queries and %d station queries, want 1 and 0", len(f.bodyQueries), len(f.queries))
	}
	return f.bodyQueries[0]
}

// lastQuery returns the one query the fake was given.
func (f *fakeSearcher) lastQuery(t *testing.T) search.StationQuery {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.queries) != 1 {
		t.Fatalf("the searcher got %d queries, want 1", len(f.queries))
	}
	return f.queries[0]
}

// fixedNow is the clock of every test that does not set its own.
var fixedNow = time.Date(3311, time.March, 14, 12, 0, 0, 0, time.UTC)

// connect registers the search tools over svc on a protected server, as the
// app does, and returns a client session on the newest path and the log.
// The server is given no way to read the player's system.
func connect(t *testing.T, svc searchtools.Searcher, now time.Time) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	return connectWithPlayer(t, svc, now, nil)
}

// journalDirFlag is the flag name the tests hand Register, as config
// exports it: without its dashes.
const journalDirFlag = "journal-dir"

// connectWithPlayer is connect with player as the function that gives the
// player's system. The server is given no way to read the player's pledge.
func connectWithPlayer(t *testing.T, svc searchtools.Searcher, now time.Time, player searchtools.PlayerSystem) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	return connectWithJournal(t, svc, now, player, nil)
}

// connectWithJournal is connect with player as the function that gives the
// player's system and pledge as the one that gives the Power the player is
// pledged to.
func connectWithJournal(t *testing.T, svc searchtools.Searcher, now time.Time, player searchtools.PlayerSystem, pledge searchtools.PlayerPledge) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	return connectWithAll(t, svc, now, searchtools.Journal{System: player, Pledge: pledge, DirFlag: journalDirFlag})
}

// connectWithAll is connect with journal as everything the journal gives. The
// server finds the drives of findDrive.
func connectWithAll(t *testing.T, svc searchtools.Searcher, now time.Time, journal searchtools.Journal) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	logs := &mcptest.LogBuffer{}
	s := mcp.NewServer(&mcp.Implementation{Name: "searchtools-test", Version: "v0.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	toolkit.Protect(s, toolkit.Options{Logger: slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	if err := searchtools.Register(s, svc, func() time.Time { return now }, journal, findDrive); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return mcptest.Connect(t, s, mcptest.Newest), logs
}

// The tools' names, as a client calls them.
const (
	findStations         = "find_stations"
	findCommodityMarkets = "find_commodity_markets"
	stationMarket        = "station_market"
)

// call calls find_stations and fails the test on a protocol error.
func call(t *testing.T, cs *mcp.ClientSession, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	return callTool(t, cs, findStations, args)
}

// callTool calls the named tool and fails the test on a protocol error.
func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool is a protocol error, want a result: %v", err)
	}
	return res
}

// listedTool returns find_stations as a client sees it.
func listedTool(t *testing.T, cs *mcp.ClientSession) *mcp.Tool {
	t.Helper()
	return listedToolNamed(t, cs, findStations)
}

// listedToolNamed returns the named tool as a client sees it.
func listedToolNamed(t *testing.T, cs *mcp.ClientSession, name string) *mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range res.Tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("%s is not listed", name)
	return nil
}

// schemaView is the part of a JSON schema the tests look at.
type schemaView struct {
	Type             any                   `json:"type"`
	Enum             []any                 `json:"enum"`
	Items            *schemaView           `json:"items"`
	Minimum          *float64              `json:"minimum"`
	ExclusiveMinimum *float64              `json:"exclusiveMinimum"`
	Maximum          *float64              `json:"maximum"`
	MaxItems         *int                  `json:"maxItems"`
	Default          any                   `json:"default"`
	Required         []string              `json:"required"`
	Properties       map[string]schemaView `json:"properties"`
}

func viewOf(t *testing.T, schema any) schemaView {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	var v schemaView
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("decode schema: %v\n%s", err, b)
	}
	return v
}

// asJSONInto encodes v, such as a schema a client holds, and decodes it into
// out.
func asJSONInto(t *testing.T, v, out any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encoding %T: %v", v, err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatalf("decoding into %T: %v", out, err)
	}
}

// sentenceStarting returns the sentence of the description d that starts
// with start, up to and with its full stop. It fails the test when d has no
// such sentence, or the sentence does not end before the examples.
func sentenceStarting(t *testing.T, d, start string) string {
	t.Helper()
	i := strings.Index(d, start)
	if i < 0 {
		t.Fatalf("the description has no sentence starting %q: %q", start, d)
	}
	end := strings.Index(d[i:], ". ")
	if end < 0 {
		t.Fatalf("the sentence starting %q does not end: %q", start, d[i:])
	}
	return d[i : i+end+1]
}

// anyStrings returns vs as the []any a decoded JSON enum is.
func anyStrings[T ~string](vs []T) []any {
	out := make([]any, len(vs))
	for i, v := range vs {
		out[i] = string(v)
	}
	return out
}
