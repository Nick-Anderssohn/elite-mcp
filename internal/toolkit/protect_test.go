package toolkit_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestHandlerPanicBecomesErrorResult(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "boom"}, func(context.Context, noInput) (okOutput, error) {
			panic("handler blew up")
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		wantErrorResult(t, call(t, cs, "boom", map[string]any{}), toolkit.GenericFailure)
		wantOK(t, cs)

		recs := toolCallsOf(t, logs, "boom")
		if len(recs) != 1 {
			t.Fatalf("got %d log lines for the panicking call, want 1", len(recs))
		}
		r := recs[0]
		if r["outcome"] != "panic" || r["level"] != "ERROR" {
			t.Errorf("log line: outcome %v, level %v; want panic, ERROR", r["outcome"], r["level"])
		}
		if r["panic"] != "handler blew up" {
			t.Errorf("log line panic = %v, want the panic value", r["panic"])
		}
		if stack, _ := r["stack"].(string); !strings.Contains(stack, "goroutine") {
			t.Errorf("log line has no stack: %q", stack)
		}
	})
}

func TestUserErrorIsShownAsWritten(t *testing.T) {
	const msg = "No system is named \"Nowhere\". Check the spelling, or try a nearby system."
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, _ := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "user_error"}, func(context.Context, noInput) (okOutput, error) {
			return okOutput{}, toolkit.UserError(msg)
		})
		mustAdd(t, s, toolkit.Def{Name: "wrapped_user_error"}, func(context.Context, noInput) (okOutput, error) {
			return okOutput{}, fmt.Errorf("resolving the reference system: %w", toolkit.UserError(msg))
		})
		cs := mcptest.Connect(t, s, p)

		wantErrorResult(t, call(t, cs, "user_error", map[string]any{}), msg)
		wantErrorResult(t, call(t, cs, "wrapped_user_error", map[string]any{}), msg)
	})
}

func TestUserErrorCauseIsLogged(t *testing.T) {
	const (
		msg   = "The source answered something that does not match the search. The details are in the server's log."
		cause = "spansh broke its contract: row 3 is out of order"
	)
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "with_cause"}, func(context.Context, noInput) (okOutput, error) {
			return okOutput{}, toolkit.UserErrorWithCause(msg, errors.New(cause))
		})
		mustAdd(t, s, toolkit.Def{Name: "wrapped_with_cause"}, func(context.Context, noInput) (okOutput, error) {
			return okOutput{}, fmt.Errorf("searching: %w", toolkit.UserErrorWithCause(msg, errors.New(cause)))
		})
		mustAdd(t, s, toolkit.Def{Name: "nil_cause"}, func(context.Context, noInput) (okOutput, error) {
			return okOutput{}, toolkit.UserErrorWithCause(msg, nil)
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		for _, name := range []string{"with_cause", "wrapped_with_cause"} {
			// The model sees the text unchanged, never the cause.
			wantErrorResult(t, call(t, cs, name, map[string]any{}), msg)

			recs := toolCallsOf(t, logs, name)
			if len(recs) != 1 {
				t.Fatalf("%s: got %d log lines, want 1", name, len(recs))
			}
			r := recs[0]
			if r["error"] != cause || r["outcome"] != "error" || r["level"] != "WARN" {
				t.Errorf("%s: log line = %v, want error %q, outcome error, level WARN", name, r, cause)
			}
		}

		wantErrorResult(t, call(t, cs, "nil_cause", map[string]any{}), msg)
		recs := toolCallsOf(t, logs, "nil_cause")
		if len(recs) != 1 {
			t.Fatalf("nil_cause: got %d log lines, want 1", len(recs))
		}
		if _, ok := recs[0]["error"]; ok || recs[0]["level"] != "INFO" {
			t.Errorf("nil_cause: log line = %v, want no error and level INFO, as for a plain UserError", recs[0])
		}
		wantOK(t, cs)
	})
}

func TestUnexpectedErrorShowsGenericMessage(t *testing.T) {
	const detail = "decoding upstream reply: unexpected field at offset 4711"
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "plain_error"}, func(context.Context, noInput) (okOutput, error) {
			return okOutput{}, errors.New(detail)
		})
		// A handler must never return the SDK's protocol-error type; if one
		// does, the model still gets an error result.
		mustAdd(t, s, toolkit.Def{Name: "protocol_error"}, func(context.Context, noInput) (okOutput, error) {
			return okOutput{}, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "wire detail"}
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		res := call(t, cs, "plain_error", map[string]any{})
		wantErrorResult(t, res, toolkit.GenericFailure)
		wantErrorResult(t, call(t, cs, "protocol_error", map[string]any{}), toolkit.GenericFailure)
		wantOK(t, cs)

		recs := toolCallsOf(t, logs, "plain_error")
		if len(recs) != 1 {
			t.Fatalf("got %d log lines, want 1", len(recs))
		}
		if recs[0]["error"] != detail || recs[0]["outcome"] != "error" {
			t.Errorf("log line = %v, want error %q and outcome error", recs[0], detail)
		}
		if recs := toolCallsOf(t, logs, "protocol_error"); len(recs) != 1 || !strings.Contains(fmt.Sprint(recs[0]["error"]), "wire detail") {
			t.Errorf("log lines for protocol_error = %v, want one holding the detail", recs)
		}
	})
}

// stringNumber's JSON form does not match the schema inferred from it: the
// ",string" option writes the number as a JSON string. Test-only: a real
// output type never does this.
type stringNumber struct {
	N int `json:"n,string"`
}

func TestOutputThatFailsItsSchemaBecomesErrorResult(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "bad_shape"}, func(context.Context, noInput) (stringNumber, error) {
			return stringNumber{N: 7}, nil
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		wantErrorResult(t, call(t, cs, "bad_shape", map[string]any{}), toolkit.GenericFailure)
		wantOK(t, cs)

		recs := toolCallsOf(t, logs, "bad_shape")
		if len(recs) != 1 || recs[0]["outcome"] != "error" || !strings.Contains(fmt.Sprint(recs[0]["error"]), "validating tool output") {
			t.Errorf("log lines = %v, want one with outcome error and the validation detail", recs)
		}
	})
}

type floatOutput struct {
	F float64 `json:"f"`
}

func TestUnencodableOutputBecomesErrorResult(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		mustAdd(t, s, toolkit.Def{Name: "nan"}, func(context.Context, noInput) (floatOutput, error) {
			return floatOutput{F: math.NaN()}, nil
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		wantErrorResult(t, call(t, cs, "nan", map[string]any{}), toolkit.GenericFailure)
		wantOK(t, cs)

		recs := toolCallsOf(t, logs, "nan")
		if len(recs) != 1 || recs[0]["outcome"] != "error" || !strings.Contains(fmt.Sprint(recs[0]["error"]), "marshaling output") {
			t.Errorf("log lines = %v, want one with outcome error and the encoding detail", recs)
		}
	})
}

func TestUnknownToolIsAProtocolError(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "no_such_tool", Arguments: map[string]any{}})
		if err == nil {
			t.Fatalf("calling an unknown tool returned a result, want a protocol error: %+v", res)
		}
		var wireErr *jsonrpc.Error
		if !errors.As(err, &wireErr) {
			t.Fatalf("error is %T (%v), want a *jsonrpc.Error", err, err)
		}
		if wireErr.Code != jsonrpc.CodeInvalidParams {
			t.Errorf("error code = %d, want %d", wireErr.Code, jsonrpc.CodeInvalidParams)
		}
		wantOK(t, cs)

		if recs := toolCallsOf(t, logs, "no_such_tool"); len(recs) != 1 || recs[0]["outcome"] != "error" {
			t.Errorf("log lines = %v, want one with outcome error", recs)
		}
	})
}

func TestCallDeadlineReachesHandler(t *testing.T) {
	const timeout = 200 * time.Millisecond
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{CallTimeout: timeout})
		left := make(chan time.Duration, 1)
		mustAdd(t, s, toolkit.Def{Name: "wait"}, func(ctx context.Context, _ noInput) (okOutput, error) {
			dl, ok := ctx.Deadline()
			if !ok {
				left <- -1
				return okOutput{}, errors.New("no deadline")
			}
			left <- time.Until(dl)
			<-ctx.Done()
			return okOutput{}, ctx.Err()
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		start := time.Now()
		wantErrorResult(t, call(t, cs, "wait", map[string]any{}), toolkit.GenericFailure)
		took := time.Since(start)

		got := <-left
		if got <= 0 || got > timeout {
			t.Errorf("time left before the deadline = %v, want more than 0 and at most %v", got, timeout)
		}
		if took < timeout {
			t.Errorf("the call returned after %v, before its deadline of %v", took, timeout)
		}
		t.Logf("the call took %v with a deadline of %v", took, timeout)
		wantOK(t, cs)

		recs := toolCallsOf(t, logs, "wait")
		if len(recs) != 1 || !strings.Contains(fmt.Sprint(recs[0]["error"]), context.DeadlineExceeded.Error()) {
			t.Errorf("log lines = %v, want one naming the deadline", recs)
		}
	})
}

func TestDefaultCallTimeout(t *testing.T) {
	s, _ := newServer(t, toolkit.Options{})
	left := make(chan time.Duration, 1)
	mustAdd(t, s, toolkit.Def{Name: "report"}, func(ctx context.Context, _ noInput) (okOutput, error) {
		dl, ok := ctx.Deadline()
		if !ok {
			return okOutput{}, errors.New("no deadline")
		}
		left <- time.Until(dl)
		return okOutput{Message: "fine"}, nil
	})
	cs := mcptest.Connect(t, s, mcptest.Newest)

	if res := call(t, cs, "report", map[string]any{}); res.IsError {
		t.Fatalf("call failed: %s", mcptest.OnlyText(t, res))
	}
	got := <-left
	if got > toolkit.DefaultCallTimeout || got < toolkit.DefaultCallTimeout-10*time.Second {
		t.Errorf("time left before the deadline = %v, want about %v", got, toolkit.DefaultCallTimeout)
	}
}

func TestOneLogLinePerCall(t *testing.T) {
	const secret = "argument-value-that-must-not-be-logged"
	type in struct {
		Query string `json:"query"`
	}
	s, logs := newServer(t, toolkit.Options{})
	mustAdd(t, s, toolkit.Def{Name: "fine"}, func(_ context.Context, in in) (okOutput, error) {
		return okOutput{Message: "done"}, nil
	})
	mustAdd(t, s, toolkit.Def{Name: "told"}, func(_ context.Context, in in) (okOutput, error) {
		return okOutput{}, toolkit.UserError("Nothing matched " + in.Query)
	})
	mustAdd(t, s, toolkit.Def{Name: "failed"}, func(_ context.Context, in in) (okOutput, error) {
		return okOutput{}, errors.New("internal failure")
	})
	mustAdd(t, s, toolkit.Def{Name: "crashed"}, func(_ context.Context, in in) (okOutput, error) {
		panic("crash")
	})
	// Counts join the call's one line; they never make a line of their own.
	mustAdd(t, s, toolkit.Def{Name: "counted"}, func(ctx context.Context, in in) (okOutput, error) {
		toolkit.Count(ctx, "lines_read", 2)
		toolkit.Count(ctx, "files_walked", 1)
		return okOutput{Message: "done"}, nil
	})
	cs := mcptest.Connect(t, s, mcptest.Newest)

	args := map[string]any{"query": secret}
	for _, name := range []string{"fine", "told", "failed", "crashed", "counted"} {
		call(t, cs, name, args)
	}
	// The SDK's own argument check fails before the handler runs, and its
	// text repeats the bad value. That call is logged too, without it.
	if res := call(t, cs, "fine", map[string]any{"query": secret, "extra": secret}); !res.IsError {
		t.Fatalf("a call with an unknown property succeeded")
	}

	want := map[string][]string{
		"fine":    {"ok", "error"},
		"told":    {"error"},
		"failed":  {"error"},
		"crashed": {"panic"},
		"counted": {"ok"},
	}
	for name, outcomes := range want {
		recs := toolCallsOf(t, logs, name)
		if len(recs) != len(outcomes) {
			t.Errorf("%s: %d log lines, want %d", name, len(recs), len(outcomes))
			continue
		}
		for i, r := range recs {
			if r["outcome"] != outcomes[i] {
				t.Errorf("%s call %d: outcome %v, want %s", name, i, r["outcome"], outcomes[i])
			}
			if d, ok := r["duration"].(float64); !ok || d < 0 {
				t.Errorf("%s call %d: duration %v, want a number of nanoseconds", name, i, r["duration"])
			}
		}
	}
	if n := len(logs.Records(t)); n != 6 {
		t.Errorf("%d log lines in all, want 6 (one per call):\n%s", n, logs.String())
	}
	if strings.Contains(logs.String(), secret) {
		t.Errorf("the log holds an argument value:\n%s", logs.String())
	}
}

func TestPanicInOtherMethodBecomesErrorReply(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		s, logs := newServer(t, toolkit.Options{})
		s.AddPrompt(&mcp.Prompt{Name: "broken"}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			panic("prompt blew up")
		})
		addOK(t, s)
		cs := mcptest.Connect(t, s, p)

		_, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: "broken"})
		var wireErr *jsonrpc.Error
		if !errors.As(err, &wireErr) {
			t.Fatalf("GetPrompt error = %v (%T), want a *jsonrpc.Error", err, err)
		}
		if wireErr.Code != jsonrpc.CodeInternalError || wireErr.Message != toolkit.GenericFailure {
			t.Errorf("error reply = %d %q, want %d %q", wireErr.Code, wireErr.Message, jsonrpc.CodeInternalError, toolkit.GenericFailure)
		}
		wantOK(t, cs)

		found := false
		for _, r := range logs.Records(t) {
			if r["msg"] == "request panicked" && r["method"] == "prompts/get" && r["panic"] == "prompt blew up" {
				found = true
			}
		}
		if !found {
			t.Errorf("no log line for the panic:\n%s", logs.String())
		}
	})
}
