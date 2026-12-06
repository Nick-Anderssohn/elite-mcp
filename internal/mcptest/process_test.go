package mcptest_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Each of these, set in the environment, makes the re-run test binary act
// as a child of one kind instead of running the tests.
const (
	envServe   = "MCPTEST_CHILD_SERVE"    // a minimal server
	envTrailer = "MCPTEST_CHILD_TRAILER"  // a server that writes a non-MCP line to stdout as it exits
	envHang    = "MCPTEST_CHILD_HANG"     // ignores stdin and never exits
	envFail    = "MCPTEST_CHILD_BAD_EXIT" // a server that exits with status 3
	envStderr  = "MCPTEST_CHILD_STDERR"   // writes stderrMarker to stderr and exits with status 3 at once
)

// stderrMarker is what the envStderr child writes to stderr.
const stderrMarker = "MCPTEST-PRIVATE-MARKER"

func TestMain(m *testing.M) {
	switch {
	case os.Getenv(envServe) != "":
		os.Exit(serve())
	case os.Getenv(envTrailer) != "":
		code := serve()
		fmt.Println("goodbye")
		os.Exit(code)
	case os.Getenv(envHang) != "":
		time.Sleep(time.Hour)
		os.Exit(0)
	case os.Getenv(envFail) != "":
		serve()
		os.Exit(3)
	case os.Getenv(envStderr) != "":
		fmt.Fprintln(os.Stderr, stderrMarker)
		os.Exit(3)
	}
	os.Exit(m.Run())
}

// serve runs a server with no tools on stdio until stdin closes.
func serve() int {
	s := mcp.NewServer(&mcp.Implementation{Name: "mcptest-child", Version: "v0.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	if err := s.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), mcptest.HangTimeout)
	t.Cleanup(cancel)
	return c
}

func TestProcessSession(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		proc := mcptest.Start(t, mcptest.ReRun(t, envServe))
		cs := proc.Connect(p)
		if _, err := cs.ListTools(ctx(t), nil); err != nil {
			t.Fatalf("tools/list: %v", err)
		}
		if err := proc.Stop(); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		msgs, err := proc.StdoutMessages()
		if err != nil {
			t.Fatal(err)
		}
		// The handshake reply and the tools/list reply at least.
		if len(msgs) < 2 {
			t.Errorf("stdout held %d messages, want at least 2", len(msgs))
		}
	})
}

// TestStdoutDuringSession checks that Stdout answers while the session is
// idle. Then the client's reader is parked in a read on the child's stdout,
// which the child does not write to until it gets another request.
func TestStdoutDuringSession(t *testing.T) {
	proc := mcptest.Start(t, mcptest.ReRun(t, envServe))
	cs := proc.Connect(mcptest.Newest)
	if _, err := cs.ListTools(ctx(t), nil); err != nil {
		t.Fatalf("tools/list: %v", err)
	}

	got := make(chan []byte, 1)
	go func() { got <- proc.Stdout() }()
	select {
	case out := <-got:
		if !strings.Contains(string(out), `"tools"`) {
			t.Errorf("Stdout during the session holds no tools/list reply:\n%s", out)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Stdout did not return while the session was idle")
	}

	if err := proc.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

func TestRawConn(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		proc := mcptest.Start(t, mcptest.ReRun(t, envServe))
		rc := proc.ConnectRaw(p)

		resp, err := rc.Call(ctx(t), "tools/list", nil)
		if err != nil {
			t.Fatal(err)
		}
		var res mcp.ListToolsResult
		if err := mcptest.DecodeResult(resp, &res); err != nil {
			t.Fatalf("tools/list: %v", err)
		}

		resp, err = rc.Call(ctx(t), "mcptest/no-such-method", nil)
		if err != nil {
			t.Fatal(err)
		}
		if code, ok := mcptest.ErrorCode(resp); !ok || code != jsonrpc.CodeMethodNotFound {
			t.Errorf("unknown method: error code %d (present %v), want %d; reply error %v", code, ok, jsonrpc.CodeMethodNotFound, resp.Error)
		}

		if err := proc.Stop(); err != nil {
			t.Fatalf("Stop: %v", err)
		}
	})
}

func TestStdoutMessagesCatchesOtherOutput(t *testing.T) {
	proc := mcptest.Start(t, mcptest.ReRun(t, envTrailer))
	cs := proc.Connect(mcptest.Newest)
	if _, err := cs.ListTools(ctx(t), nil); err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	if err := proc.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	_, err := proc.StdoutMessages()
	if err == nil || !strings.Contains(err.Error(), "goodbye") {
		t.Errorf("StdoutMessages error = %v, want one naming the line written after the session", err)
	}
}

func TestStopKillsAProcessThatDoesNotExit(t *testing.T) {
	prog := mcptest.ReRun(t, envHang)
	prog.ExitTimeout = time.Second
	proc := mcptest.Start(t, prog)
	err := proc.Stop()
	if err == nil || !strings.Contains(err.Error(), "killed") {
		t.Fatalf("Stop error = %v, want one saying the process was killed", err)
	}
	if again := proc.Stop(); again != err {
		t.Errorf("a second Stop returned %v, want the first result %v", again, err)
	}
}

func TestStopReportsABadExit(t *testing.T) {
	proc := mcptest.Start(t, mcptest.ReRun(t, envFail))
	proc.Connect(mcptest.Older)
	err := proc.Stop()
	if err == nil || !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("Stop error = %v, want one giving exit status 3", err)
	}
}

func TestBuiltResolvesFromModuleRoot(t *testing.T) {
	prog := mcptest.Built(t, "go.mod")
	if !filepath.IsAbs(prog.Path) {
		t.Errorf("Path %q is not absolute", prog.Path)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// This package sits two levels below the module root.
	if want := filepath.Join(wd, "..", "..", "go.mod"); filepath.Clean(want) != prog.Path {
		t.Errorf("Path = %q, want %q", prog.Path, filepath.Clean(want))
	}
}
