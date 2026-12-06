//go:build !windows

package journal

// DefaultDir returns the folder used when Options.Dir is empty. A system
// other than Windows has none: the error is a *commander.FolderError whose
// problem is commander.FolderNotGiven, and the folder must be given with
// the command-line flag.
func DefaultDir() (string, error) {
	return noDefaultDir()
}
