package config

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDefaults(t *testing.T) {
	for _, args := range [][]string{nil, {}} {
		got, err := Parse(args)
		if err != nil {
			t.Fatalf("Parse(%v): %v", args, err)
		}
		want := Config{SpanshURL: "https://spansh.co.uk", LogLevel: slog.LevelInfo}
		if got != want {
			t.Errorf("Parse(%v) = %+v, want %+v", args, got, want)
		}
	}
}

func TestParseFlags(t *testing.T) {
	// The test's temporary folder is an absolute path on every system; a
	// path that starts with a drive letter is absolute only on Windows.
	dir := t.TempDir()
	tests := []struct {
		name string
		args []string
		want Config
	}{
		{"version", []string{"--version"}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo, ShowVersion: true}},
		{"single dash", []string{"-version"}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo, ShowVersion: true}},
		{"url", []string{"--spansh-url", "http://127.0.0.1:8080"}, Config{SpanshURL: "http://127.0.0.1:8080", LogLevel: slog.LevelInfo}},
		{"url equals", []string{"--spansh-url=https://example.test/base"}, Config{SpanshURL: "https://example.test/base", LogLevel: slog.LevelInfo}},
		{"debug", []string{"--log-level=debug"}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelDebug}},
		{"info", []string{"--log-level", "info"}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo}},
		{"warn", []string{"--log-level", "warn"}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelWarn}},
		{"error", []string{"--log-level", "error"}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelError}},
		{"upper case level", []string{"--log-level", "WARN"}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelWarn}},
		{"journal dir", []string{"--journal-dir", dir}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo, JournalDir: dir}},
		{"journal dir equals", []string{"--journal-dir=" + dir}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo, JournalDir: dir}},
		{"journal dir not looked at", []string{"--journal-dir", filepath.Join(dir, "missing")}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo, JournalDir: filepath.Join(dir, "missing")}},
		{"empty journal dir is the default", []string{"--journal-dir="}, Config{SpanshURL: DefaultSpanshURL, LogLevel: slog.LevelInfo}},
		{"all", []string{"--version", "--log-level=error", "--spansh-url=http://localhost:1", "--journal-dir=" + dir}, Config{SpanshURL: "http://localhost:1", LogLevel: slog.LevelError, ShowVersion: true, JournalDir: dir}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if err != nil {
				t.Fatalf("Parse(%v): %v", tt.args, err)
			}
			if got != tt.want {
				t.Errorf("Parse(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}

func TestParseRejects(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string // substring of the error
	}{
		{"unknown flag", []string{"--bogus"}, "bogus"},
		{"unknown flag with value", []string{"--bogus=1"}, "bogus"},
		{"help", []string{"--help"}, "help requested"},
		{"positional", []string{"extra"}, "unexpected argument"},
		{"positional after flag", []string{"--version", "extra"}, "unexpected argument"},
		{"positional after terminator", []string{"--", "extra"}, "unexpected argument"},
		{"unknown level", []string{"--log-level", "verbose"}, "unknown log level"},
		{"numeric level", []string{"--log-level", "INFO+2"}, "unknown log level"},
		{"empty level", []string{"--log-level="}, "unknown log level"},
		{"missing level value", []string{"--log-level"}, "needs an argument"},
		{"missing url value", []string{"--spansh-url"}, "needs an argument"},
		{"empty url", []string{"--spansh-url="}, "http or https"},
		{"relative url", []string{"--spansh-url", "spansh.co.uk"}, "http or https"},
		{"path only url", []string{"--spansh-url", "/api"}, "http or https"},
		{"ftp scheme", []string{"--spansh-url", "ftp://spansh.co.uk"}, "http or https"},
		{"no host", []string{"--spansh-url", "https://"}, "http or https"},
		{"unparsable url", []string{"--spansh-url", "http://[::1"}, "invalid --spansh-url"},
		{"bad bool", []string{"--version=maybe"}, "version"},
		{"relative journal dir", []string{"--journal-dir", "relative/path"}, "--journal-dir"},
		{"dot journal dir", []string{"--journal-dir=."}, "--journal-dir"},
		{"missing journal dir value", []string{"--journal-dir"}, "needs an argument"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if err == nil {
				t.Fatalf("Parse(%v) = %+v, want an error", tt.args, got)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse(%v) error = %q, want it to contain %q", tt.args, err, tt.want)
			}
			if got != (Config{}) {
				t.Errorf("Parse(%v) returned %+v with an error, want the zero Config", tt.args, got)
			}
		})
	}
}

// TestJournalDirFlagName pins the flag's name: it is part of how a user
// configures the server, and texts that name the flag read it from here.
func TestJournalDirFlagName(t *testing.T) {
	if JournalDirFlag != "journal-dir" {
		t.Errorf("JournalDirFlag = %q, want journal-dir", JournalDirFlag)
	}
	_, err := Parse([]string{"--" + JournalDirFlag, "relative"})
	if err == nil || !strings.Contains(err.Error(), "--"+JournalDirFlag+" must be an absolute path") {
		t.Errorf("error = %v, want one that names --%s", err, JournalDirFlag)
	}
}
