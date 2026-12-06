// Package app builds the server. It is the one place that creates every
// dependency and connects them, so the program and the end-to-end tests run
// the same wiring.
package app

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions is the server-level text a client shows the model. Key words
// come first. It names each kind of search the tools make, and the distance.
const instructions = "Elite Dangerous search server: finds stations near a star system, " +
	"such as the nearest one with a given service, material trader, technology broker or large landing pad; " +
	"commodity markets to buy or sell a commodity at; stations whose shipyard or outfitting sells given ships and modules; " +
	"planets, moons and stars by raw material, surface signal, ring hotspot or kind of body; " +
	"stars by kind, such as neutron stars or the stars a ship can scoop fuel from, and the main star a ship arrives at; " +
	"and star systems by faction state, allegiance, security level or Powerplay. " +
	"It also gives the straight-line distance between two systems, and the least number of jumps at a given jump range. " +
	"The data comes from Spansh (spansh.co.uk), a community site, and is reported by players, " +
	"so it can be hours or days old: every row says when it was last updated, and an answer should say how old its data is. " +
	"Every search needs a reference system named by the user, because this server does not know where the player is. " +
	"If the user has not named one, ask for it rather than guessing. " +
	"The server only reads data, and changes nothing in the game or on any website."

// Options is what New needs.
type Options struct {
	Config config.Config
	Logger *slog.Logger     // nil discards
	Now    func() time.Time // the clock of the search domain and of row ages; nil means time.Now

	// Clock is for tests only: it is handed to the HTTP caller unchanged,
	// so an in-process test does not wait on pacing or on the retry delay.
	// Nil means the real clock. It is a Go value and never a flag or
	// anything else a user can set: the program always runs at the real
	// pace.
	Clock upstream.Clock
}

// New returns a ready server. It makes no network call and reads no file, so
// the server can answer its first request at once; the first request to
// Spansh happens inside the first tool call.
//
// It builds, in order, the HTTP caller, the Spansh adapter on
// Config.SpanshURL, the search service and the search tools. The server
// reports the name and version from buildinfo, sends the server
// instructions, and advertises a tools capability with a static list (no
// list-changed notifications). Every request goes through toolkit.Protect.
func New(opts Options) (*mcp.Server, error) {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	caller := upstream.New(upstream.Options{
		UserAgent: buildinfo.Name + "/" + buildinfo.Version,
		Clock:     opts.Clock,
	})
	source := spansh.New(caller, opts.Config.SpanshURL)
	service := search.NewService(source, opts.Now)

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
	if err := searchtools.Register(s, service, opts.Now); err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	return s, nil
}
