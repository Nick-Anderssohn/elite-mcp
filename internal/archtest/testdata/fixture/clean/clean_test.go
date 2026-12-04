package clean_test

import (
	"testing"

	"example.com/fixture/clean"
	"example.com/fixture/testonly"
)

// TestUse may import its own package and the test-only package.
func TestUse(t *testing.T) { _ = clean.Use(); _ = testonly.Help }
