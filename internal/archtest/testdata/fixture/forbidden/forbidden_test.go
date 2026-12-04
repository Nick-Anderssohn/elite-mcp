package forbidden_test

import (
	"net/http/httptest"
	"testing"

	"example.com/fixture/forbidden"
	"example.com/fixture/testonly"
)

// TestUse makes one forbidden import: test files get no net/http either.
func TestUse(t *testing.T) { _ = httptest.NewRecorder(); _ = forbidden.Use(); _ = testonly.Help }
