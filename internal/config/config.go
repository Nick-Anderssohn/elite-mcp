// Package config parses the program's command-line flags.
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strings"
)

// DefaultSpanshURL is the Spansh base URL used when --spansh-url is not given.
const DefaultSpanshURL = "https://spansh.co.uk"

// Config is the parsed command line.
type Config struct {
	SpanshURL   string     // --spansh-url
	LogLevel    slog.Level // --log-level: debug, info, warn or error
	ShowVersion bool       // --version
}

// Parse reads args (without the program name). It never writes to stdout or
// stderr; every problem is the returned error.
func Parse(args []string) (Config, error) {
	cfg := Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo}
	level := "info"

	fs := flag.NewFlagSet("elite-mcp", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.SpanshURL, "spansh-url", cfg.SpanshURL, "base URL of the Spansh API")
	fs.StringVar(&level, "log-level", level, "log level: debug, info, warn or error")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "print the version and exit")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	lvl, err := parseLevel(level)
	if err != nil {
		return Config{}, err
	}
	cfg.LogLevel = lvl

	if err := checkURL(cfg.SpanshURL); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("unknown log level %q: use debug, info, warn or error", s)
}

func checkURL(s string) error {
	u, err := url.Parse(s)
	if err != nil {
		return fmt.Errorf("invalid --spansh-url %q: %w", s, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("--spansh-url must be an absolute http or https URL")
	}
	if u.Host == "" {
		return errors.New("--spansh-url must be an absolute http or https URL")
	}
	return nil
}
