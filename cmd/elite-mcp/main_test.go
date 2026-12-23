package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// exe names a built program to test instead of the re-run test binary. Its
// value is a path relative to the module root, for example
// -exe=bin/elite-mcp-dev.exe.
var exe = flag.String("exe", "", "a built server program to test instead of the re-run test binary, relative to the module root")

// serveEnv, set in the environment, makes the test binary run the server
// instead of the tests, the way the SDK's own tests re-run themselves.
const serveEnv = "ELITE_MCP_TEST_RUN_SERVER"

func TestMain(m *testing.M) {
	if os.Getenv(serveEnv) != "" {
		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}

// serverProgram is the program the process tests start, with args. It puts
// a journal folder of the test's own before args: a path in the test's
// temporary folder where no folder is. A program given no folder reads the
// default one, which on this PC is the owner's, and no test without the
// -journal flag may read it. A test that gives its own --journal-dir in args
// wins, because the later value of a flag is the one kept.
func serverProgram(t *testing.T, args ...string) mcptest.Program {
	t.Helper()
	own := "--" + config.JournalDirFlag + "=" + missingJournalDir(t)
	return program(t, append([]string{own}, args...)...)
}

// defaultFolderProgram is the program with its default settings, which
// reads the real journal folder of this PC. Only TestLiveState, behind the
// -journal flag, may start it: TestNoTestProgramUsesTheDefaultFolder checks
// that.
func defaultFolderProgram(t *testing.T) mcptest.Program {
	t.Helper()
	return program(t)
}

// program is the built program named by -exe, or else this test binary
// re-run as the server, with args. Every program a test of this package
// starts is made here, and only serverProgram and defaultFolderProgram call
// it.
func program(t *testing.T, args ...string) mcptest.Program {
	t.Helper()
	if *exe != "" {
		return mcptest.Built(t, *exe, args...)
	}
	return mcptest.ReRun(t, serveEnv, args...)
}

// missingJournalDir returns a path of the test's own for a journal folder
// where no folder is.
func missingJournalDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "no-journal-folder")
}

func TestVersionFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	if want := buildinfo.Name + " " + buildinfo.Version + "\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want nothing", stderr.String())
	}
}

func TestBadFlag(t *testing.T) {
	cases := map[string]struct {
		args []string
		want string // the line must contain it; empty for no check
	}{
		"unknown_flag":      {args: []string{"--no-such-flag"}},
		"positional":        {args: []string{"extra"}},
		"relative_url":      {args: []string{"--spansh-url=spansh.co.uk"}},
		"non_http_url":      {args: []string{"--spansh-url=ftp://spansh.co.uk"}},
		"unknown_log_level": {args: []string{"--log-level=loud"}},
		"version_and_extra": {args: []string{"--version", "extra"}},
		// A client may start the server in any folder, so a relative
		// journal folder is refused, and the message names the flag.
		"relative_journal_dir": {
			args: []string{"--" + config.JournalDirFlag + "=relative/path"},
			want: "--" + config.JournalDirFlag,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tc.args, &stdout, &stderr); code != 2 {
				t.Errorf("exit code %d, want 2", code)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
			msg := stderr.String()
			if !strings.HasSuffix(msg, "\n") || strings.Count(msg, "\n") != 1 {
				t.Errorf("stderr = %q, want exactly one line", msg)
			}
			if !strings.HasPrefix(msg, buildinfo.Name+": ") {
				t.Errorf("stderr = %q, want it to start with %q", msg, buildinfo.Name+": ")
			}
			if !strings.Contains(msg, tc.want) {
				t.Errorf("stderr = %q, want it to contain %q", msg, tc.want)
			}
		})
	}
}
