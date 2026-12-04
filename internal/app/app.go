// Package app builds the server. It is the one place that creates every
// dependency and connects them, so the program and the end-to-end tests run
// the same wiring.
package app

import (
	"log/slog"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions is the server-level text a client shows the model. Cycle 3
// writes the real text.
const instructions = "This server answers Elite Dangerous questions by searching public community data. " +
	"It reads data only and changes nothing in the game or on any website."

// Options is what New needs.
type Options struct {
	Config config.Config
	Logger *slog.Logger     // nil discards
	Now    func() time.Time // nil means time.Now
}

// New returns a ready server. It makes no network call and reads no file, so
// the server can answer its first request at once.
//
// The server reports the name and version from buildinfo, sends the server
// instructions, and advertises a tools capability with a static list (no
// list-changed notifications), even while it has no tools. Every request
// goes through toolkit.Protect.
func New(opts Options) (*mcp.Server, error) {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	// opts.Now is not read yet: no part of this server needs the time until
	// the search tools arrive.

	s := mcp.NewServer(
		&mcp.Implementation{Name: buildinfo.Name, Version: buildinfo.Version},
		&mcp.ServerOptions{
			Instructions: instructions,
			Logger:       logger,
			// A non-nil Tools capability stops the SDK from adding its
			// default, which announces list-changed notifications. The tool
			// list never changes while the server runs.
			Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
		},
	)
	toolkit.Protect(s, toolkit.Options{Logger: logger})
	return s, nil
}
