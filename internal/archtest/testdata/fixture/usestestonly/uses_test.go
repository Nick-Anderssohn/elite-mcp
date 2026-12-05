package usestestonly

import (
	"testing"

	"example.com/fixture/testonly"
)

// TestUse may import the test-only package: it is in a test file.
func TestUse(t *testing.T) { _ = testonly.Help }
