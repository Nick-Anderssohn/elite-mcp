package searchtools_test

import (
	"bufio"
	"bytes"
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
// bodyPage or systemPage, or err. Like search.Service, it normalises a query first and
// returns the domain's error for one that is invalid.
type fakeSearcher struct {
	mu          sync.Mutex
	queries     []search.StationQuery
	page        search.StationPage
	bodyQueries []search.BodyQuery
	bodyPage    search.BodyPage
	sysQueries  []search.SystemQuery
	systemPage  search.SystemPage
	err         error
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

// logBuffer collects the server's JSON log lines. The server writes from its
// own goroutine, so access is locked.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// toolCalls returns the decoded "tool call" log lines.
func (b *logBuffer) toolCalls(t *testing.T) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(strings.NewReader(b.String()))
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("log line is not JSON: %v: %s", err, sc.Text())
		}
		if m["msg"] == "tool call" {
			out = append(out, m)
		}
	}
	return out
}

// fixedNow is the clock of every test that does not set its own.
var fixedNow = time.Date(3311, time.March, 14, 12, 0, 0, 0, time.UTC)

// connect registers the search tools over svc on a protected server, as the
// app does, and returns a client session on the newest path and the log.
func connect(t *testing.T, svc searchtools.Searcher, now time.Time) (*mcp.ClientSession, *logBuffer) {
	t.Helper()
	logs := &logBuffer{}
	s := mcp.NewServer(&mcp.Implementation{Name: "searchtools-test", Version: "v0.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	toolkit.Protect(s, toolkit.Options{Logger: slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	if err := searchtools.Register(s, svc, func() time.Time { return now }); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return mcptest.Connect(t, s, mcptest.Newest), logs
}

// The tools' names, as a client calls them.
const (
	findStations         = "find_stations"
	findCommodityMarkets = "find_commodity_markets"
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

// onlyText returns the text of a result that holds exactly one text block.
func onlyText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) != 1 {
		t.Fatalf("result has %d content blocks, want 1: %+v", len(res.Content), res.Content)
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content block is %T, want *mcp.TextContent", res.Content[0])
	}
	return tc.Text
}

// answer returns the JSON text of a successful result and its decoded form.
// The SDK checks the encoded output against the output schema before it
// sends it, and Protect turns a failed check into an error result, so a
// result that is not an error has passed that check.
func answer(t *testing.T, res *mcp.CallToolResult) (string, map[string]any) {
	t.Helper()
	text := onlyText(t, res)
	if res.IsError {
		t.Fatalf("result is an error: %s", text)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		t.Fatalf("result text is not a JSON object: %v\n%s", err, text)
	}
	return text, m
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

// anyStrings returns vs as the []any a decoded JSON enum is.
func anyStrings[T ~string](vs []T) []any {
	out := make([]any, len(vs))
	for i, v := range vs {
		out[i] = string(v)
	}
	return out
}
