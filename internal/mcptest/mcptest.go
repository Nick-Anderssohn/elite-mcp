// Package mcptest connects test clients to the server. It is test support:
// only test files import it.
//
// A test can connect a client session to a server in-process (Connect), or
// start the server as a child process (Start) and talk to it over real stdio,
// either through a client session (Process.Connect) or through a raw
// JSON-RPC connection (Process.ConnectRaw) for requests the SDK's client
// refuses to send. The child is the test binary re-run as the server
// (ReRun) or a built program (Built).
//
// It also holds what tests in several packages need to read what a server
// sent back: the text and the decoded answer of a tool result (OnlyText,
// Answer), and the server's log as records (LogBuffer).
//
// Every connecting helper works on two protocol paths. The client's newest revision
// sends server/discover and never initialize; an older revision sends
// initialize. The server takes different branches for the two, so tests run
// on both, as subtests named "newest" and "older".
package mcptest

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// NewestProtocolVersion is the revision the SDK's client uses by default.
	// Connect checks that a session on the newest path negotiated it, so a
	// silent fallback to initialize cannot pass for the newest path.
	NewestProtocolVersion = "2026-07-28"
	// OlderProtocolVersion is the revision used for the older path. A client
	// that asks for it sends initialize.
	OlderProtocolVersion = "2025-11-25"
)

// Path is one protocol path a test runs on.
type Path struct {
	Name            string // the subtest name: "newest" or "older"
	ProtocolVersion string // the revision the client asks for and must get
}

var (
	// Newest is the path of the client's default, newest revision.
	Newest = Path{Name: "newest", ProtocolVersion: NewestProtocolVersion}
	// Older is the path of an older revision, which uses initialize.
	Older = Path{Name: "older", ProtocolVersion: OlderProtocolVersion}
)

// Paths returns both paths, newest first.
func Paths() []Path { return []Path{Newest, Older} }

// SessionOptions returns the client session options that select the path.
// The newest path leaves the version empty, so the client uses its default.
func (p Path) SessionOptions() *mcp.ClientSessionOptions {
	if p.ProtocolVersion == NewestProtocolVersion {
		return nil
	}
	return &mcp.ClientSessionOptions{ProtocolVersion: p.ProtocolVersion}
}

// EachPath runs f once per path, as subtests named after the paths.
func EachPath(t *testing.T, f func(t *testing.T, p Path)) {
	t.Helper()
	for _, p := range Paths() {
		t.Run(p.Name, func(t *testing.T) { f(t, p) })
	}
}

// clientInfo is how every helper's client names itself.
var clientInfo = &mcp.Implementation{Name: "mcptest-client", Version: "v0.0.0"}

// NewClient returns the client the helpers connect with.
func NewClient() *mcp.Client {
	return mcp.NewClient(clientInfo, nil)
}

// Connect connects a new client to server in-process on path p and returns
// the client session. It fails the test if the session did not negotiate the
// path's revision. Both ends are closed when the test ends.
func Connect(t testing.TB, server *mcp.Server, p Path) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	// The server end connects first, as in the SDK's own tests.
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("mcptest: server connect: %v", err)
	}
	cs, err := NewClient().Connect(ctx, ct, p.SessionOptions())
	if err != nil {
		_ = ss.Close()
		t.Fatalf("mcptest: client connect on the %s path: %v", p.Name, err)
	}
	t.Cleanup(func() {
		_ = cs.Close()
		_ = ss.Wait()
	})
	CheckProtocol(t, cs, p)
	return cs
}

// CheckProtocol fails the test unless cs negotiated the revision of path p.
func CheckProtocol(t testing.TB, cs *mcp.ClientSession, p Path) {
	t.Helper()
	res := cs.InitializeResult()
	if res == nil {
		t.Fatalf("mcptest: %s path: the session has no initialize or discover result", p.Name)
	}
	if res.ProtocolVersion != p.ProtocolVersion {
		t.Fatalf("mcptest: %s path: negotiated protocol version %q, want %q", p.Name, res.ProtocolVersion, p.ProtocolVersion)
	}
}
