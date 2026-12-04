package toolkit_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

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

// records returns each log line decoded.
func (b *logBuffer) records(t *testing.T) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(strings.NewReader(b.String()))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("log line is not JSON: %v: %s", err, sc.Text())
		}
		out = append(out, m)
	}
	return out
}

// toolCalls returns the "tool call" log records for the named tool.
func (b *logBuffer) toolCalls(t *testing.T, tool string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, r := range b.records(t) {
		if r["msg"] == "tool call" && r["tool"] == tool {
			out = append(out, r)
		}
	}
	return out
}

// newServer returns a server protected with opts. If opts has no logger, the
// log goes to the returned buffer.
func newServer(t *testing.T, opts toolkit.Options) (*mcp.Server, *logBuffer) {
	t.Helper()
	logs := &logBuffer{}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
	s := mcp.NewServer(&mcp.Implementation{Name: "toolkit-test", Version: "v0.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	toolkit.Protect(s, opts)
	return s, logs
}

func mustAdd[In, Out any](t *testing.T, s *mcp.Server, def toolkit.Def, h toolkit.Handler[In, Out]) {
	t.Helper()
	if def.Description == "" {
		def.Description = "A test tool."
	}
	if err := toolkit.Add(s, def, h); err != nil {
		t.Fatalf("Add(%q): %v", def.Name, err)
	}
}

// call calls a tool and fails the test on a protocol error.
func call(t *testing.T, cs *mcp.ClientSession, name string, args any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%q) is a protocol error, want a result: %v", name, err)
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

// wantErrorResult fails the test unless res is an error result with text want.
func wantErrorResult(t *testing.T, res *mcp.CallToolResult, want string) {
	t.Helper()
	if !res.IsError {
		t.Fatalf("result is not an error result: %+v", res)
	}
	if got := onlyText(t, res); got != want {
		t.Errorf("error text = %q, want %q", got, want)
	}
}

// remarshal decodes v's JSON into a generic value, for comparing shapes.
func remarshal(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}

func ptr[T any](v T) *T { return &v }

// Input and output types shared by the tests.
type (
	noInput  struct{}
	okOutput struct {
		Message string `json:"message"`
	}
)

// addOK registers a tool named "ok" that always succeeds.
func addOK(t *testing.T, s *mcp.Server) {
	t.Helper()
	mustAdd(t, s, toolkit.Def{Name: "ok"}, func(context.Context, noInput) (okOutput, error) {
		return okOutput{Message: "fine"}, nil
	})
}

// wantOK fails the test unless calling "ok" succeeds.
func wantOK(t *testing.T, cs *mcp.ClientSession) {
	t.Helper()
	res := call(t, cs, "ok", map[string]any{})
	if res.IsError {
		t.Fatalf("the next call failed: %s", onlyText(t, res))
	}
}
