package buildinfo

import (
	"os"
	"strings"
	"testing"
)

// TestRepositoryAddress checks that the address is the module's: the path
// go.mod declares, over https.
func TestRepositoryAddress(t *testing.T) {
	data, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	var module string
	for line := range strings.Lines(string(data)) {
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			module = strings.TrimSpace(rest)
			break
		}
	}
	if module == "" {
		t.Fatal("go.mod has no module line")
	}
	if want := "https://" + module; Repository != want {
		t.Errorf("Repository = %q, want %q, as go.mod has it", Repository, want)
	}
}

// TestUserAgent pins the form of the User-Agent, and that it follows Version,
// which a release build sets.
func TestUserAgent(t *testing.T) {
	built := Version
	t.Cleanup(func() { Version = built })
	Version = "1.2.3-rc.4"
	const want = "elite-mcp/1.2.3-rc.4 (+https://github.com/Nick-Anderssohn/elite-mcp)"
	if got := UserAgent(); got != want {
		t.Errorf("UserAgent() = %q, want %q", got, want)
	}
}
