package main

import (
	"bytes"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// exe names a built program to test instead of the re-run test binary. Its
// value is a path relative to the module root, for example
// -exe=bin/elite-mcp.exe.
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

// serverProgram is the program the process tests start: the built program
// named by -exe, or else this test binary re-run as the server.
func serverProgram(t *testing.T, args ...string) mcptest.Program {
	t.Helper()
	if *exe != "" {
		return mcptest.Built(t, *exe, args...)
	}
	return mcptest.ReRun(t, serveEnv, args...)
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
	cases := map[string][]string{
		"unknown_flag":      {"--no-such-flag"},
		"positional":        {"extra"},
		"relative_url":      {"--spansh-url=spansh.co.uk"},
		"non_http_url":      {"--spansh-url=ftp://spansh.co.uk"},
		"unknown_log_level": {"--log-level=loud"},
		"version_and_extra": {"--version", "extra"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(args, &stdout, &stderr); code != 2 {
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
		})
	}
}
