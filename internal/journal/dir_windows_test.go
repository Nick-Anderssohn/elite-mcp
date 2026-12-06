//go:build windows

package journal

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestDefaultDirOnWindows checks the folder used when none is given: an
// absolute path that ends in the game's folder under Saved Games.
//
// The path holds the Windows account name, so no message of this test
// prints it.
func TestDefaultDirOnWindows(t *testing.T) {
	dir, err := DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir failed: %T", err)
	}
	if !filepath.IsAbs(dir) {
		t.Errorf("the default folder is not an absolute path")
	}
	if !strings.HasSuffix(dir, `\Frontier Developments\Elite Dangerous`) {
		t.Errorf(`the default folder does not end in \Frontier Developments\Elite Dangerous`)
	}
}
