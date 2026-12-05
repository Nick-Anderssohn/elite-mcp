package toolkit_test

import (
	"context"
	"encoding/json"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"log/slog"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// toolCallsOf returns the tool call log records for the named tool.
func toolCallsOf(t *testing.T, logs *mcptest.LogBuffer, tool string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, r := range logs.ToolCalls(t) {
		if r["tool"] == tool {
			out = append(out, r)
		}
	}
	return out
}

// newServer returns a server protected with opts. If opts has no logger, the
// log goes to the returned buffer.
func newServer(t *testing.T, opts toolkit.Options) (*mcp.Server, *mcptest.LogBuffer) {
	t.Helper()
	logs := &mcptest.LogBuffer{}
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

// wantErrorResult fails the test unless res is an error result with text want.
func wantErrorResult(t *testing.T, res *mcp.CallToolResult, want string) {
	t.Helper()
	if !res.IsError {
		t.Fatalf("result is not an error result: %+v", res)
	}
	if got := mcptest.OnlyText(t, res); got != want {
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
		t.Fatalf("the next call failed: %s", mcptest.OnlyText(t, res))
	}
}
