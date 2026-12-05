package app

import (
	"context"
	"encoding/json"
	"flag"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// update rewrites the golden files from what the server answers now:
//
//	go test ./internal/app -args -update
//
// A changed golden file is a changed contract. Read the diff before
// committing it.
var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// noWait is the clock the in-process tests hand the HTTP caller: it reads
// the real time and never waits, so pacing and the retry delay cost nothing.
type noWait struct{}

func (noWait) Now() time.Time { return time.Now() }

func (noWait) Sleep(ctx context.Context, _ time.Duration) error { return ctx.Err() }

// newServer returns the server as the program builds it with its default
// flags. A test that never calls a tool can use it: the server makes no
// request before the first tool call.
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

// appSet is the replay set of this package's own end-to-end tests.
func appSet() fs.FS { return os.DirFS("testdata/replay") }

// replay starts a replay server for set, serving it as recorded.
func replay(t *testing.T, set fs.FS) *spanshtest.Server {
	t.Helper()
	return spanshtest.New(t, set, spanshtest.Options{Mode: spanshtest.AsRecorded})
}

// connectTo builds the server against the replay server srv, with the clock
// fixed at the time srv's set was recorded and an HTTP caller that does not
// wait, and connects a client to it on path p. It returns the session and
// the server's log.
func connectTo(t *testing.T, srv *spanshtest.Server, p mcptest.Path) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	cfg, err := config.Parse([]string{"--spansh-url=" + srv.URL()})
	if err != nil {
		t.Fatalf("config.Parse: %v", err)
	}
	logs := &mcptest.LogBuffer{}
	recordedAt := srv.RecordedAt()
	s, err := New(Options{
		Config: cfg,
		Logger: slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		Now:    func() time.Time { return recordedAt },
		Clock:  noWait{},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mcptest.Connect(t, s, p), logs
}

// callTool calls a tool and fails the test on a protocol error.
func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("calling %s is a protocol error, want a result: %v", name, err)
	}
	return res
}

// errorText returns the text of an error result, failing the test when the
// result is not an error or carries an answer.
func errorText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	text := mcptest.OnlyText(t, res)
	if !res.IsError {
		t.Fatalf("result is not an error: %s", text)
	}
	if res.StructuredContent != nil {
		t.Errorf("an error result carries structured content: %v", res.StructuredContent)
	}
	return text
}

// listTools returns the tools the server lists.
func listTools(t *testing.T, cs *mcp.ClientSession) []*mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	return res.Tools
}

// matchGolden compares got, a value that encodes as JSON, with the golden
// file at path, as JSON values. With -update it writes the file instead.
// Only the newest path writes, so the two paths cannot overwrite each other.
func matchGolden(t *testing.T, path string, p mcptest.Path, got any) {
	t.Helper()
	want, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatalf("encoding the answer: %v", err)
	}
	want = append(want, '\n')
	if *update && p == mcptest.Newest {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	golden, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the golden file (rewrite it with -args -update): %v", err)
	}
	var g, w any
	if err := json.Unmarshal(golden, &g); err != nil {
		t.Fatalf("golden file %s is not JSON: %v", path, err)
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("the answer is not JSON: %v", err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("the answer differs from %s.\n got:\n%s\nwant:\n%s", path, want, golden)
	}
}

// asJSON decodes a value the client holds, such as a schema, into plain JSON
// values, so it compares and encodes the same however the client typed it.
func asJSON(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encoding %T: %v", v, err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("decoding %T: %v", v, err)
	}
	return out
}
