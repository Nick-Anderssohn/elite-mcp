//go:build windows

package journal

import (
	"path/filepath"

	"golang.org/x/sys/windows"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// DefaultDir returns the folder used when Options.Dir is empty: the Saved
// Games folder, asked from Windows itself so that a folder the player moved
// is found, plus Frontier Developments\Elite Dangerous. It does not look at
// the folder. Its error is a *commander.FolderError.
//
// The path holds the Windows account name: it is for the log only.
func DefaultDir() (string, error) {
	saved, err := windows.KnownFolderPath(windows.FOLDERID_SavedGames, windows.KF_FLAG_DEFAULT)
	if err != nil {
		return "", &commander.FolderError{Problem: commander.FolderMissing, Cause: err}
	}
	return filepath.Join(saved, "Frontier Developments", "Elite Dangerous"), nil
}
