package toolkit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DefaultCallTimeout is the deadline of a whole tool call when Options gives
// none.
const DefaultCallTimeout = 45 * time.Second

// Options configures Protect.
type Options struct {
	Logger      *slog.Logger  // nil discards
	CallTimeout time.Duration // zero means DefaultCallTimeout
}

// Protect installs the wrapper around every request. Call it once, after
// mcp.NewServer.
//
// For every tools/call: a panic in the handler becomes an error result with
// GenericFailure and its stack goes to the log; any error that is not the
// SDK's protocol-error type becomes an error result with GenericFailure; an
// unknown tool name stays a protocol error; the handler's context carries a
// deadline of CallTimeout; and one log line records the tool name, duration
// and outcome, never the arguments. That line also holds the detail of an
// unexpected error, the cause of an error made with UserErrorWithCause, and
// the counts the handler added with Count.
//
// For any other method, a panic becomes an error reply.
//
// The wrapper runs on the goroutine that calls the handler, so its recover
// covers the handler. It starts no goroutine of its own.
func Protect(s *mcp.Server, opts Options) {
	s.AddReceivingMiddleware(middleware(opts))
}

// Outcomes written in the log line of a tool call.
const (
	outcomeOK    = "ok"
	outcomeError = "error"
	outcomePanic = "panic"
)

const methodCallTool = "tools/call"

func middleware(opts Options) mcp.Middleware {
	g := &guard{logger: opts.Logger, timeout: opts.CallTimeout}
	if g.logger == nil {
		g.logger = slog.New(slog.DiscardHandler)
	}
	if g.timeout <= 0 {
		g.timeout = DefaultCallTimeout
	}
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == methodCallTool {
				return g.callTool(ctx, next, method, req)
			}
			return g.other(ctx, next, method, req)
		}
	}
}

type guard struct {
	logger  *slog.Logger
	timeout time.Duration
}

// reply is what an inner handler did: its return values, or the panic.
type reply struct {
	res      mcp.Result
	err      error
	panicked bool
	value    any
	stack    []byte
}

// invoke calls next on this goroutine and turns a panic into a reply.
func invoke(ctx context.Context, next mcp.MethodHandler, method string, req mcp.Request) (r reply) {
	defer func() {
		if v := recover(); v != nil {
			r = reply{panicked: true, value: v, stack: debug.Stack()}
		}
	}()
	res, err := next(ctx, method, req)
	return reply{res: res, err: err}
}

func (g *guard) callTool(ctx context.Context, next mcp.MethodHandler, method string, req mcp.Request) (mcp.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()
	ctx, counts := withCounts(ctx)
	start := time.Now()
	r := invoke(ctx, next, method, req)

	attrs := []slog.Attr{
		slog.String("tool", toolName(req)),
		slog.Duration("duration", time.Since(start)),
	}
	if a, ok := counts.attr(); ok {
		attrs = append(attrs, a)
	}
	level := slog.LevelInfo
	outcome := outcomeOK
	var res mcp.Result = r.res
	var err error

	switch {
	case r.panicked:
		level, outcome = slog.LevelError, outcomePanic
		attrs = append(attrs,
			slog.String("panic", fmt.Sprint(r.value)),
			slog.String("stack", string(r.stack)))
		res = failure(fmt.Errorf("panic: %v", r.value))
	case r.err != nil:
		outcome = outcomeError
		if wireErr, ok := r.err.(*jsonrpc.Error); ok {
			// The SDK's own protocol error, such as an unknown tool name.
			level = slog.LevelWarn
			attrs = append(attrs, slog.String("error", wireErr.Error()))
			res, err = nil, wireErr
		} else {
			// For example an output that cannot be encoded, or one that
			// fails its own schema.
			level = slog.LevelError
			attrs = append(attrs, slog.String("error", r.err.Error()))
			res = failure(r.err)
		}
	default:
		if ctr, ok := r.res.(*mcp.CallToolResult); ok && ctr.IsError {
			outcome = outcomeError
			var (
				ue  *unexpectedError
				usr *userError
			)
			switch {
			case errors.As(ctr.GetError(), &ue):
				level = slog.LevelError
				attrs = append(attrs, slog.String("error", ue.err.Error()))
			case errors.As(ctr.GetError(), &usr) && usr.cause != nil:
				// The model sees the text; the cause the tool chose to
				// log is for the owner.
				level = slog.LevelWarn
				attrs = append(attrs, slog.String("error", usr.cause.Error()))
			}
			// Otherwise the model already sees the text (a UserError, or
			// the SDK's argument check). It is not logged, because it may
			// repeat an argument.
		}
	}
	attrs = append(attrs, slog.String("outcome", outcome))
	g.logger.LogAttrs(ctx, level, "tool call", attrs...)
	return res, err
}

func (g *guard) other(ctx context.Context, next mcp.MethodHandler, method string, req mcp.Request) (mcp.Result, error) {
	r := invoke(ctx, next, method, req)
	if !r.panicked {
		return r.res, r.err
	}
	g.logger.LogAttrs(ctx, slog.LevelError, "request panicked",
		slog.String("method", method),
		slog.String("panic", fmt.Sprint(r.value)),
		slog.String("stack", string(r.stack)))
	if strings.HasPrefix(method, "notifications/") {
		return nil, nil // a notification has no reply
	}
	return nil, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: GenericFailure}
}

// failure is the error result the model sees for err: GenericFailure, with
// err kept on the result for the server side only.
func failure(err error) *mcp.CallToolResult {
	res := &mcp.CallToolResult{}
	res.SetError(&unexpectedError{err: err})
	return res
}

func toolName(req mcp.Request) string {
	if r, ok := req.(*mcp.CallToolRequest); ok && r.Params != nil {
		return r.Params.Name
	}
	return ""
}
