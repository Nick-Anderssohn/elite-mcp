// Package config parses the program's command-line flags.
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"path/filepath"
	"strings"
)

// DefaultSpanshURL is the Spansh base URL used when --spansh-url is not given.
const DefaultSpanshURL = "https://spansh.co.uk"

// JournalDirFlag is the name of the flag that gives the game's journal
// folder, without its dashes. It is written here and nowhere else: a text
// that names the flag gets it from here.
const JournalDirFlag = "journal-dir"

// Config is the parsed command line.
type Config struct {
	SpanshURL   string     // --spansh-url
	LogLevel    slog.Level // --log-level: debug, info, warn or error
	ShowVersion bool       // --version
	// JournalDir is the game's journal folder, from --journal-dir. Empty
	// means the default folder. When given it is an absolute path; the
	// folder itself is not looked at here.
	JournalDir string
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
	fs.StringVar(&cfg.JournalDir, JournalDirFlag, "", "the game's journal folder, as an absolute path; empty means the default folder")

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
	if err := checkJournalDir(cfg.JournalDir); err != nil {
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

// checkJournalDir accepts an empty value, which means the default folder, and
// an absolute path. A relative path is refused: a client may start the server
// in any folder (Claude Desktop starts it in the Windows system folder), so a
// relative path would point somewhere the user never meant.
func checkJournalDir(dir string) error {
	if dir == "" || filepath.IsAbs(dir) {
		return nil
	}
	return fmt.Errorf("--%s must be an absolute path, got %q", JournalDirFlag, dir)
}
