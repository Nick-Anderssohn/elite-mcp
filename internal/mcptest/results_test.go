package mcptest_test

import (
	"log/slog"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestLogBufferDecodesRecords(t *testing.T) {
	logs := &mcptest.LogBuffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	logger.Info("starting")
	logger.Info("tool call", "tool", "find_stations", "outcome", "ok")
	logger.Info("tool call", "tool", "find_bodies", "outcome", "error")

	if recs := logs.Records(t); len(recs) != 3 || recs[0]["msg"] != "starting" {
		t.Errorf("Records = %v, want three, the first with msg starting", recs)
	}
	calls := logs.ToolCalls(t)
	if len(calls) != 2 || calls[0]["tool"] != "find_stations" || calls[1]["outcome"] != "error" {
		t.Errorf("ToolCalls = %v, want the two tool call records in order", calls)
	}
	if recs := (&mcptest.LogBuffer{}).Records(t); len(recs) != 0 {
		t.Errorf("an empty log has %d records", len(recs))
	}
}

func TestAnswerDecodesTheOneTextBlock(t *testing.T) {
	res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: `{"total":2,"stations":[]}`}}}
	if got := mcptest.OnlyText(t, res); got != `{"total":2,"stations":[]}` {
		t.Errorf("OnlyText = %q", got)
	}
	text, m := mcptest.Answer(t, res)
	if text != `{"total":2,"stations":[]}` || m["total"] != 2.0 {
		t.Errorf("Answer = %q, %v", text, m)
	}
}
