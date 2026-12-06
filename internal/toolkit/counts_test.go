package toolkit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// countsOf returns the counts group of a tool call's log record, or nil when
// it has none.
func countsOf(t *testing.T, r map[string]any) map[string]any {
	t.Helper()
	v, ok := r["counts"]
	if !ok {
		return nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("the log line's counts are %T, want a group: %v", v, r)
	}
	return m
}

// TestCountsReachTheLogLine checks that what a handler counts reaches its
// own call's log line, as numbers, summed by name; that a call that fails
// still carries its counts; that a count's name cannot replace a key of the
// line; and that a call that counts nothing has no counts.
func TestCountsReachTheLogLine(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "counted"}, func(ctx context.Context, _ noInput) (okOutput, error) {
			toolkit.Count(ctx, "lines_read", 3)
			toolkit.Count(ctx, "lines_read", 4)
			toolkit.Count(ctx, "files_walked", 1)
			toolkit.Count(ctx, "lines_dropped", 0)
			toolkit.Count(ctx, "tool", 9)
			return okOutput{Message: "done"}, nil
		})
		mustAdd(t, s, toolkit.Def{Name: "counted_then_failed"}, func(ctx context.Context, _ noInput) (okOutput, error) {
			toolkit.Count(ctx, "files_walked", 2)
			return okOutput{}, toolkit.UserErrorWithCause("The folder cannot be used.", errors.New("a cause"))
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		call(t, cs, "counted", map[string]any{})
		call(t, cs, "counted", map[string]any{})
		call(t, cs, "counted_then_failed", map[string]any{})
		wantOK(t, cs)

		recs := toolCallsOf(t, logs, "counted")
		if len(recs) != 2 {
			t.Fatalf("got %d log lines for counted, want 2", len(recs))
		}
		want := map[string]float64{"lines_read": 7, "files_walked": 1, "lines_dropped": 0, "tool": 9}
		for i, r := range recs {
			counts := countsOf(t, r)
			if len(counts) != len(want) {
				t.Errorf("call %d: counts %v, want %v", i, counts, want)
			}
			for name, n := range want {
				if got, ok := counts[name].(float64); !ok || got != n {
					t.Errorf("call %d: count %s = %v (%T), want the number %v; a second call must not add to the first", i, name, counts[name], counts[name], n)
				}
			}
			if r["tool"] != "counted" || r["outcome"] != "ok" {
				t.Errorf("call %d: tool %v, outcome %v; a count's name replaced a key of the line", i, r["tool"], r["outcome"])
			}
		}

		failed := toolCallsOf(t, logs, "counted_then_failed")
		if len(failed) != 1 {
			t.Fatalf("got %d log lines for counted_then_failed, want 1", len(failed))
		}
		if got := countsOf(t, failed[0]); len(got) != 1 || got["files_walked"] != float64(2) {
			t.Errorf("a failed call's counts = %v, want files_walked 2", got)
		}
		if failed[0]["outcome"] != "error" || failed[0]["error"] != "a cause" {
			t.Errorf("a failed call's line = %v, want its outcome and cause beside the counts", failed[0])
		}

		for _, r := range toolCallsOf(t, logs, "ok") {
			if _, ok := r["counts"]; ok {
				t.Errorf("a call that counted nothing has counts: %v", r)
			}
		}
	})
}

// TestCountOutsideACallDoesNothing checks that a count made outside a tool
// call neither fails nor reaches any log line.
func TestCountOutsideACallDoesNothing(t *testing.T) {
	toolkit.Count(context.Background(), "lines_read", 5)
	toolkit.Count(t.Context(), "lines_read", -1)

	s, logs := newServer(t, toolkit.Options{})
	s.AddPrompt(&mcp.Prompt{Name: "counting_prompt"}, func(ctx context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		toolkit.Count(ctx, "lines_read", 5)
		return &mcp.GetPromptResult{Messages: []*mcp.PromptMessage{}}, nil
	})
	addOK(t, s)
	cs := mcptest.Connect(t, s, mcptest.Newest)

	if _, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: "counting_prompt"}); err != nil {
		t.Fatalf("GetPrompt: %v", err)
	}
	wantOK(t, cs)
	for _, r := range logs.Records(t) {
		if _, ok := r["counts"]; ok {
			t.Errorf("a count made outside a tool call reached a log line: %v", r)
		}
	}
}
