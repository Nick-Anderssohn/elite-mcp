package statetools_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The words of the warning about a legal state word the game's documentation
// does not list.
const legalStateNotListedText = "legal_state holds a word the game's documentation does not list, and it is passed on as the game wrote it."

// legalStateTools are the two tools that show the legal state: each with a
// fake whose view holds the legal state l and the warnings ws.
var legalStateTools = []struct {
	name string
	fake func(l commander.LegalState, ws ...commander.Warning) *fakeTracker
}{
	{commanderStatus, func(l commander.LegalState, ws ...commander.Warning) *fakeTracker {
		v := knownView()
		v.LegalState, v.Warnings = l, ws
		return &fakeTracker{view: v}
	}},
	{shipCargo, func(l commander.LegalState, ws ...commander.Warning) *fakeTracker {
		v := cargoView()
		v.LegalState, v.Warnings = l, ws
		return &fakeTracker{cargo: v}
	}},
}

// TestLegalStateWarningHoldsNoWord checks that the warning about a word the
// list lacks holds no word: not the word the game wrote, and none of the
// list's.
func TestLegalStateWarningHoldsNoWord(t *testing.T) {
	const written = "M-legalword"
	for _, tool := range legalStateTools {
		t.Run(tool.name, func(t *testing.T) {
			fake := tool.fake(commander.LegalState{Known: commander.KnownYes, Value: written, At: legalAt},
				commander.Warning{Kind: commander.WarnLegalStateNotListed})
			_, got := answerTo(t, fake, tool.name, map[string]any{})
			ws := warningsOf(t, got)
			if !slices.Equal(ws, []string{legalStateNotListedText}) {
				t.Fatalf("warnings = %q, want only the warning about a word not listed", ws)
			}
			w := strings.ToLower(ws[0])
			for _, word := range append(commander.AllLegalStateWords(), written) {
				if strings.Contains(w, strings.ToLower(word)) {
					t.Errorf("the warning holds the word %q", word)
				}
			}
		})
	}
}

// TestLegalStateIsPassedOn checks, through each tool, that a listed word is
// passed on with no warning, that a word not listed is passed on with the
// warning commander gives it, and that a legal state commander holds as not
// written yet, as it holds an empty word, is left out and listed in
// not_known.
func TestLegalStateIsPassedOn(t *testing.T) {
	t.Run("allied", func(t *testing.T) {
		for _, tool := range legalStateTools {
			t.Run(tool.name, func(t *testing.T) {
				_, got := answerTo(t, tool.fake(commander.LegalState{Known: commander.KnownYes, Value: "Allied", At: legalAt}), tool.name, map[string]any{})
				if got["legal_state"] != "Allied" {
					t.Errorf("legal_state = %v, want Allied", got["legal_state"])
				}
				if ws := warningsOf(t, got); len(ws) != 0 {
					t.Errorf("warnings = %q, want none", ws)
				}
				if slices.Contains(notKnownParts(t, got), "legal_state") {
					t.Error("legal_state is listed in not_known, and it is known")
				}
			})
		}
	})
	t.Run("not_listed", func(t *testing.T) {
		for _, tool := range legalStateTools {
			t.Run(tool.name, func(t *testing.T) {
				fake := tool.fake(commander.LegalState{Known: commander.KnownYes, Value: "Pardoned", At: legalAt},
					commander.Warning{Kind: commander.WarnLegalStateNotListed})
				_, got := answerTo(t, fake, tool.name, map[string]any{})
				if got["legal_state"] != "Pardoned" {
					t.Errorf("legal_state = %v, want the word as the game wrote it", got["legal_state"])
				}
				if ws := warningsOf(t, got); !slices.Equal(ws, []string{legalStateNotListedText}) {
					t.Errorf("warnings = %q, want the warning about a word not listed", ws)
				}
			})
		}
	})
	t.Run("empty", func(t *testing.T) {
		for _, tool := range legalStateTools {
			t.Run(tool.name, func(t *testing.T) {
				_, got := answerTo(t, tool.fake(commander.LegalState{Known: commander.NotWrittenYet}), tool.name, map[string]any{})
				if v, ok := got["legal_state"]; ok {
					t.Errorf("legal_state = %q, want it left out", v)
				}
				e := notKnownEntry(t, got, "legal_state")
				if !strings.Contains(e["why"].(string), "only while it runs") {
					t.Errorf("the legal state's entry = %v, want why the game has not written it", e)
				}
				if ws := warningsOf(t, got); len(ws) != 0 {
					t.Errorf("warnings = %q, want none", ws)
				}
			})
		}
	})
}
