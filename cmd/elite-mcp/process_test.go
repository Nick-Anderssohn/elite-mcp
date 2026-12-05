package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Lines run writes to stderr at info level. The process tests look for them
// to show that logs reach stderr.
const (
	logServing = "serving MCP on stdio"
	logExiting = "stdin closed; exiting"
)

// callContext bounds one request to a child process. Only a hang fails it:
// start-up time is logged by mcptest, never asserted.
func callContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), mcptest.HangTimeout)
	t.Cleanup(cancel)
	return ctx
}

// TestProcess runs the server as a child process over real stdio, on both
// protocol paths. With -exe it runs a built program instead of this test
// binary; mcptest logs which program each subtest started.
func TestProcess(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		t.Run("serves_tool_list", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t))
			cs := proc.Connect(p)
			res, err := cs.ListTools(callContext(t), nil)
			if err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			// Only that the list is served and holds a known tool: the exact
			// list is app's TestToolSchemasMatchGolden, and grows each cycle.
			if !slices.ContainsFunc(res.Tools, func(tool *mcp.Tool) bool { return tool.Name == "find_stations" }) {
				t.Errorf("tools/list returned %d tools, none of them find_stations", len(res.Tools))
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		t.Run("unknown_method_gets_error_reply", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t))
			// ConnectRaw completes the handshake first, and on the newest
			// path every request carries the full _meta. Without them the
			// server answers -32600 or -32602 before it looks at the method,
			// and this test could pass for the wrong reason.
			rc := proc.ConnectRaw(p)

			resp, err := rc.Call(callContext(t), "elite-mcp/no-such-method", nil)
			if err != nil {
				t.Fatalf("unknown method: %v\nstderr:\n%s", err, proc.Stderr())
			}
			code, ok := mcptest.ErrorCode(resp)
			if !ok || code != jsonrpc.CodeMethodNotFound {
				t.Errorf("unknown method: reply error %v (code %d), want code %d", resp.Error, code, jsonrpc.CodeMethodNotFound)
			}

			resp, err = rc.Call(callContext(t), "tools/list", nil)
			if err != nil {
				t.Fatalf("tools/list after the unknown method: %v\nstderr:\n%s", err, proc.Stderr())
			}
			var res mcp.ListToolsResult
			if err := mcptest.DecodeResult(resp, &res); err != nil {
				t.Fatalf("tools/list after the unknown method: %v", err)
			}
			if err := proc.Stop(); err != nil {
				t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
			}
		})

		t.Run("logs_go_to_stderr_only", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t, "--log-level=debug"))
			cs := proc.Connect(p)
			if _, err := cs.ListTools(callContext(t), nil); err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			if err := proc.Stop(); err != nil {
				t.Fatalf("%v\nstderr:\n%s", err, proc.Stderr())
			}

			stderr := proc.Stderr()
			for _, want := range []string{logServing, logExiting} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr lacks the log line %q; stderr:\n%s", want, stderr)
				}
			}
			// Every line on stdout, up to the child's exit, must be a
			// JSON-RPC message.
			msgs, err := proc.StdoutMessages()
			if err != nil {
				t.Errorf("stdout carried more than MCP: %v", err)
			}
			// At least the handshake reply and the tools/list reply.
			if len(msgs) < 2 {
				t.Errorf("stdout held %d messages, want at least 2", len(msgs))
			}
		})

		t.Run("exits_when_stdin_closes", func(t *testing.T) {
			proc := mcptest.Start(t, serverProgram(t))
			cs := proc.Connect(p)
			if _, err := cs.ListTools(callContext(t), nil); err != nil {
				t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
			}
			// Stop closes stdin and returns nil only if the child then
			// exits by itself with status 0. A child that does not exit in
			// time is killed and Stop reports it.
			if err := proc.Stop(); err != nil {
				t.Fatalf("%v\nstderr:\n%s", err, proc.Stderr())
			}
			if !strings.Contains(proc.Stderr(), logExiting) {
				t.Errorf("stderr lacks %q, so run did not return through its normal path; stderr:\n%s", logExiting, proc.Stderr())
			}
		})
	})
}
