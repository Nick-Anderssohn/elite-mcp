package statetools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestMaterialTextsSayWhatTheGameDoesNotLog checks that the descriptions of
// materials, engineering_plan, material_trade and synthesis each hold, once, the one
// value about a gain of materials the game does not log; that the value names
// the Powerplay rank reward, says the game writes no journal line for it, that
// the next login's list has the materials, and when a warning says so; that
// neither it nor the warning says a reward was claimed or how much is missing;
// and that the sentence on how the materials are refreshed is one value, the
// how of both parts that are the materials, which names the main menu.
func TestMaterialTextsSayWhatTheGameDoesNotLog(t *testing.T) {
	value := strings.ToLower(unloggedGainSentences)
	for _, w := range []string{
		"powerplay rank reward", "care package",
		"no journal line for the materials",
		"until the game writes its next full list, at the next login",
		"a warning says so when the player's powerplay rank changed since the list",
		"a reward claimed in a later session", "gets no warning",
	} {
		if !strings.Contains(value, w) {
			t.Errorf("the value about a gain the game does not log does not say %q", w)
		}
	}
	saysNoClaimOrCount(t, "the value about a gain the game does not log", unloggedGainSentences)
	saysNoClaimOrCount(t, "the warning", warningWhy(commander.Warning{Kind: commander.WarnRankRewardNotCounted, Count: 7}))

	for _, c := range []struct{ name, description string }{
		{materialsName, materialsDescription},
		{engineeringPlanName, engineeringPlanDescription},
		{materialTradeName, materialTradeDescription},
		{synthesisName, synthesisDescription},
	} {
		t.Run(c.name, func(t *testing.T) {
			if n := strings.Count(c.description, unloggedGainSentences); n != 1 {
				t.Errorf("the description holds the value about a gain the game does not log %d times, want once", n)
			}
		})
	}

	t.Run("refreshed_at_a_login", func(t *testing.T) {
		for _, p := range []part{materialsPart, holdingsPart} {
			if p.how != materialsRefreshedAtLogin {
				t.Errorf("the part %s has how %q, want the one sentence on how the materials are refreshed", p.name, p.how)
			}
		}
		for _, w := range []string{"full list of materials at each login", "main menu and back into the game is a login"} {
			if !strings.Contains(materialsRefreshedAtLogin, w) {
				t.Errorf("the sentence on how the materials are refreshed does not say %q", w)
			}
		}
		// Written once: no other source file of the package types it again.
		if n := countInSources(t, "full list of materials at each login"); n != 1 {
			t.Errorf("the package's source files type the sentence %d times, want once", n)
		}
		if n := countInSources(t, "care package"); n != 1 {
			t.Errorf("the package's source files type the value about a gain the game does not log %d times, want once", n)
		}
	})
}

// saysNoClaimOrCount fails the test when text says that a reward was
// claimed, or gives a figure of what is missing.
func saysNoClaimOrCount(t *testing.T, what, text string) {
	t.Helper()
	lower := strings.ToLower(text)
	for _, w := range []string{"was claimed", "were claimed", "has been claimed", "missing", "units"} {
		if strings.Contains(lower, w) {
			t.Errorf("%s says %q: %s", what, w, text)
		}
	}
	if strings.ContainsFunc(text, unicode.IsDigit) {
		t.Errorf("%s holds a figure: %s", what, text)
	}
}

// countInSources counts the times s is in the package's own source files,
// its test files left out.
func countInSources(t *testing.T, s string) int {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listing the package's files: %v", err)
	}
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("reading %s: %v", f, err)
		}
		n += strings.Count(string(b), s)
	}
	return n
}
