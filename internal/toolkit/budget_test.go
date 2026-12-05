package toolkit_test

import (
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// TestResultBudgetIsUnderTheFileLine holds the answer budget at the size the
// owner chose, and under the size at which Claude Code moves a tool result
// into a file and gives the model only its path. Each tool's test that its
// largest answer fits the budget is in searchtools.
func TestResultBudgetIsUnderTheFileLine(t *testing.T) {
	// fileLine is Claude Code's line, in characters, from the table of
	// limits in docs/research/stack-and-prior-art.md.
	const fileLine = 50000
	if toolkit.ResultBudgetChars != 45000 {
		t.Errorf("ResultBudgetChars = %d, want 45000", toolkit.ResultBudgetChars)
	}
	if toolkit.ResultBudgetChars >= fileLine {
		t.Errorf("ResultBudgetChars = %d, want it under %d, where a result is moved to a file", toolkit.ResultBudgetChars, fileLine)
	}
}
