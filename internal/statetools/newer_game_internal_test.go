package statetools

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// maxNewerGameWarning is the most characters the warning that the game is
// newer may have: every state answer can carry it, the largest
// engineering_plan answer among them, which was near the budget of 45,000
// characters the tools had when the warning was written.
const maxNewerGameWarning = 300

// TestNewerGameWarningText checks the words of the warning that the journals
// come from a newer update of the game than the server was checked against:
// within its limit; naming the checked version from gamedata's constant; saying
// that the game was updated, what may no longer match it, and that what the
// answer read from the journal is as the game wrote it; ending with no action,
// since nothing the player does in the game changes it, and never saying that
// a part is out of date, the words the state descriptions give a warning the
// player can act on; and holding no value of the warning.
func TestNewerGameWarningText(t *testing.T) {
	w := commander.Warning{Kind: commander.WarnGameNewerThanChecked}
	text := warningText(w)

	if n := len(text); n > maxNewerGameWarning {
		t.Errorf("the warning is %d characters, over its limit of %d: %q", n, maxNewerGameWarning, text)
	}
	if !strings.Contains(text, "version "+gamedata.CheckedGameVersion+",") {
		t.Errorf("the warning does not name the checked version %s: %q", gamedata.CheckedGameVersion, text)
	}
	for _, words := range []string{
		"The game has been updated since this server was last checked against it",
		"engineers", "blueprints", "modules", "the game's rules",
		"may no longer match the game",
		"What this answer read from the journal is as the game wrote it.",
	} {
		if !strings.Contains(text, words) {
			t.Errorf("the warning does not say %q: %q", words, text)
		}
	}
	if strings.Contains(strings.ToLower(text), "out of date") {
		t.Errorf("the warning says out of date, which every state description ties to an action: %q", text)
	}

	t.Run("no_action", func(t *testing.T) {
		if p, ok := warningParts[w.Kind]; ok {
			t.Errorf("warningParts maps the warning to the part %s, whose action it would end with", p.name)
		}
		if why := warningWhy(w); text != why {
			t.Errorf("the warning is %q, want its why alone %q", text, why)
		}
		for _, p := range warningParts {
			if p.how != "" && strings.Contains(text, p.how) {
				t.Errorf("the warning holds the action of the part %s: %q", p.name, text)
			}
		}
	})

	t.Run("holds_no_value", func(t *testing.T) {
		filled := commander.Warning{
			Kind: commander.WarnGameNewerThanChecked, Count: 7, File: commander.StatusSideFile,
			Symbol: "M-symbol", Engineer: 999999, Group: "M-group", Reason: "M-reason",
		}
		if got := warningText(filled); got != text {
			t.Errorf("a warning with its other fields filled reads %q, want %q", got, text)
		}
	})
}
