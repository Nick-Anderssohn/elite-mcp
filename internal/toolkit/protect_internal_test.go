package toolkit

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A notification has no reply, so a panic while handling one is logged and
// dropped. No client method sends a notification that reaches project code,
// so this calls the middleware directly.
func TestPanicInNotificationIsDropped(t *testing.T) {
	var buf bytes.Buffer
	h := middleware(Options{Logger: slog.New(slog.NewTextHandler(&buf, nil))})(
		func(context.Context, string, mcp.Request) (mcp.Result, error) { panic("notification blew up") })

	res, err := h(context.Background(), "notifications/initialized", nil)
	if res != nil || err != nil {
		t.Errorf("got (%v, %v), want (nil, nil)", res, err)
	}
	if !strings.Contains(buf.String(), "request panicked") || !strings.Contains(buf.String(), "notification blew up") {
		t.Errorf("no log line for the panic:\n%s", buf.String())
	}
}

func TestOtherMethodsPassThrough(t *testing.T) {
	want := &mcp.ListToolsResult{}
	h := middleware(Options{})(func(context.Context, string, mcp.Request) (mcp.Result, error) { return want, nil })
	res, err := h(context.Background(), "tools/list", nil)
	if res != want || err != nil {
		t.Errorf("got (%v, %v), want the inner handler's reply", res, err)
	}
}
