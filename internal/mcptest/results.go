package mcptest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// LogBuffer collects a server's log, written as JSON lines. The server
// writes from its own goroutine, so access is locked. The zero value is
// ready to use: hand it to a JSON log handler as its writer.
type LogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *LogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *LogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// Records returns each log line decoded. A line that is not a JSON object
// fails the test.
func (b *LogBuffer) Records(t testing.TB) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(strings.NewReader(b.String()))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		if len(sc.Bytes()) == 0 {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("log line is not JSON: %v: %s", err, sc.Text())
		}
		out = append(out, m)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("reading the log: %v", err)
	}
	return out
}

// toolCallMessage is the message of the one log line the server writes for
// each tool call.
const toolCallMessage = "tool call"

// ToolCalls returns the log records of tool calls: the one line the server
// writes for each call.
func (b *LogBuffer) ToolCalls(t testing.TB) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, r := range b.Records(t) {
		if r["msg"] == toolCallMessage {
			out = append(out, r)
		}
	}
	return out
}

// OnlyText returns the text of a result that holds exactly one text block.
func OnlyText(t testing.TB, res *mcp.CallToolResult) string {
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

// Answer returns the JSON text of a successful result and its decoded form.
// The SDK checks the encoded output against the tool's output schema before
// it sends it, and the server turns a failed check into an error result, so
// a result that is not an error has passed that check.
func Answer(t testing.TB, res *mcp.CallToolResult) (string, map[string]any) {
	t.Helper()
	text := OnlyText(t, res)
	if res.IsError {
		t.Fatalf("result is an error: %s", text)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		t.Fatalf("result text is not a JSON object: %v\n%s", err, text)
	}
	return text, m
}
