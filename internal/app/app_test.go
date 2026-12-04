package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func newServer(t *testing.T) *mcp.Server {
	t.Helper()
	cfg, err := config.Parse(nil)
	if err != nil {
		t.Fatalf("config.Parse(nil): %v", err)
	}
	s, err := New(Options{Config: cfg})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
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

func TestListsNoToolsWithStaticList(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs := mcptest.Connect(t, newServer(t), p)

		caps := cs.InitializeResult().Capabilities
		if caps == nil || caps.Tools == nil {
			t.Fatalf("the server advertises no tools capability: %+v", caps)
		}
		if caps.Tools.ListChanged {
			t.Error("the tools capability announces list-changed notifications; the list is static")
		}

		res, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatalf("tools/list: %v", err)
		}
		if len(res.Tools) != 0 {
			t.Errorf("tools/list returned %d tools, want none", len(res.Tools))
		}
	})
}

// TestNewWithoutLogger checks that a nil logger is allowed: New must not
// need one to build a working server.
func TestNewWithoutLogger(t *testing.T) {
	s, err := New(Options{})
	if err != nil {
		t.Fatalf("New with zero options: %v", err)
	}
	cs := mcptest.Connect(t, s, mcptest.Newest)
	if _, err := cs.ListTools(context.Background(), nil); err != nil {
		t.Fatalf("tools/list: %v", err)
	}
}

// TestEveryRequestIsProtected checks that New installs toolkit.Protect. An
// unknown tool name stays a protocol error, and only Protect writes the
// "tool call" log line, so its presence proves the wiring without a tool.
func TestEveryRequestIsProtected(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cfg, err := config.Parse(nil)
		if err != nil {
			t.Fatalf("config.Parse(nil): %v", err)
		}
		logs := &logBuffer{}
		s, err := New(Options{Config: cfg, Logger: slog.New(slog.NewJSONHandler(logs, nil))})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		cs := mcptest.Connect(t, s, p)

		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "no_such_tool", Arguments: map[string]any{}})
		var wireErr *jsonrpc.Error
		if !errors.As(err, &wireErr) {
			t.Fatalf("calling an unknown tool: result %+v, error %T (%v); want a *jsonrpc.Error", res, err, err)
		}

		var calls []map[string]any
		for _, r := range logs.records(t) {
			if r["msg"] == "tool call" {
				calls = append(calls, r)
			}
		}
		if len(calls) != 1 || calls[0]["tool"] != "no_such_tool" || calls[0]["outcome"] != "error" {
			t.Errorf("tool call log lines = %v, want one for no_such_tool with outcome error", calls)
		}
	})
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

// records returns each log line decoded.
func (b *logBuffer) records(t *testing.T) []map[string]any {
	t.Helper()
	b.mu.Lock()
	text := b.buf.String()
	b.mu.Unlock()
	var out []map[string]any
	for _, line := range strings.Split(text, "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line is not JSON: %v: %s", err, line)
		}
		out = append(out, m)
	}
	return out
}
