// Command elite-mcp is a local MCP server, spoken over stdio, that answers
// Elite Dangerous questions.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/Nick-Anderssohn/elite-mcp/internal/app"
	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// Exit codes of run.
const (
	exitOK       = 0
	exitFailure  = 1 // the server could not start, or stopped with an error
	exitBadUsage = 2 // the command line was wrong
)

// run reads the flags in args and serves MCP on stdin and stdout until stdin
// closes. Logs go to stderr: once serving, nothing but MCP reaches stdout.
//
// --version prints the name and version to stdout and returns 0. A flag
// error prints one line to stderr and returns 2. A failure to start returns
// 1. Otherwise run returns 0 when stdin closes.
func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := config.Parse(args)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", buildinfo.Name, err)
		return exitBadUsage
	}
	if cfg.ShowVersion {
		fmt.Fprintf(stdout, "%s %s\n", buildinfo.Name, buildinfo.Version)
		return exitOK
	}

	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	server, err := app.New(app.Options{Config: cfg, Logger: logger})
	if err != nil {
		logger.Error("cannot build the server", "error", err)
		return exitFailure
	}

	logger.Info("serving MCP on stdio", "name", buildinfo.Name, "version", buildinfo.Version)
	transport := &mcp.IOTransport{Reader: os.Stdin, Writer: nopCloser{stdout}}
	if err := server.Run(context.Background(), transport); err != nil {
		logger.Error("the server stopped with an error", "error", err)
		return exitFailure
	}
	logger.Info("stdin closed; exiting")
	return exitOK
}

// nopCloser lets the transport close its writer without closing stdout,
// which belongs to the process.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }
