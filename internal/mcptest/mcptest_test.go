package mcptest_test

import (
	"context"
	"slices"
	"sync"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestConnectTakesEachPath checks that the two paths really differ: the
// newest sends server/discover and never initialize, the older sends
// initialize, and each negotiates its own revision.
func TestConnectTakesEachPath(t *testing.T) {
	want := map[string]struct{ sent, notSent string }{
		"newest": {sent: "server/discover", notSent: "initialize"},
		"older":  {sent: "initialize", notSent: "server/discover"},
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		var mu sync.Mutex
		var methods []string
		s := mcp.NewServer(&mcp.Implementation{Name: "mcptest-test", Version: "v0.0.0"}, nil)
		s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
			return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
				mu.Lock()
				methods = append(methods, method)
				mu.Unlock()
				return next(ctx, method, req)
			}
		})

		cs := mcptest.Connect(t, s, p)
		if got := cs.InitializeResult().ProtocolVersion; got != p.ProtocolVersion {
			t.Errorf("negotiated %q, want %q", got, p.ProtocolVersion)
		}
		if _, err := cs.ListTools(context.Background(), nil); err != nil {
			t.Fatalf("a request after the handshake failed: %v", err)
		}

		mu.Lock()
		defer mu.Unlock()
		w := want[p.Name]
		if !slices.Contains(methods, w.sent) {
			t.Errorf("the server never received %s; it received %v", w.sent, methods)
		}
		if slices.Contains(methods, w.notSent) {
			t.Errorf("the server received %s on the %s path; it received %v", w.notSent, p.Name, methods)
		}
	})
}

func TestPaths(t *testing.T) {
	ps := mcptest.Paths()
	if len(ps) != 2 || ps[0].Name != "newest" || ps[1].Name != "older" {
		t.Fatalf("Paths() = %+v, want newest then older", ps)
	}
	if mcptest.Newest.SessionOptions() != nil {
		t.Error("the newest path should use the client's default options")
	}
	if o := mcptest.Older.SessionOptions(); o == nil || o.ProtocolVersion != mcptest.OlderProtocolVersion {
		t.Errorf("older options = %+v, want version %q", o, mcptest.OlderProtocolVersion)
	}
}
