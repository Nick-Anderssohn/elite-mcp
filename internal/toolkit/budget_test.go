package toolkit_test

import (
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// TestResultBudgetIsTheOwnersChoice holds the answer budget at the size the
// owner chose on 2026-12-10. It is no longer held under the 50,000
// characters at which Claude Code moves a tool result into a file and gives
// the model only its path: the owner raised it above that line. Each tool's
// test that its largest answer fits the budget is in searchtools and
// statetools.
func TestResultBudgetIsTheOwnersChoice(t *testing.T) {
	if toolkit.ResultBudgetChars != 70000 {
		t.Errorf("ResultBudgetChars = %d, want 70000", toolkit.ResultBudgetChars)
	}
}
