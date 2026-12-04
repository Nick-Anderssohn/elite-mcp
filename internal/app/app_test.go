package app

import (
	"context"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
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
