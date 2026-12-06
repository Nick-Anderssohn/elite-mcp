package journal

import (
	"errors"
	"io/fs"
	"os"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// settingsMark is the subfolder that marks the game's settings folder,
// which has the same name as its journal folder.
const settingsMark = "Options"

// lister lists a folder. It is the one seam of the folder listing, so that a
// test can hand in a listing that reports a wrong size or fails. A listing
// is used to find files, never to decide whether to read one: its sizes and
// times can be stale while the game holds a file open.
type lister func(dir string) ([]fs.DirEntry, error)

// noDefaultDir is DefaultDir on a system that has no default folder.
func noDefaultDir() (string, error) {
	return "", &commander.FolderError{Problem: commander.FolderNotGiven}
}

// where returns the journal folder once it has checked that it is one: the
// folder Options named, or the default folder. Its error is a
// *commander.FolderError. It does not list the folder: a side file needs
// only the folder, and folder lists it for the journal files.
func (r *Reader) where() (string, error) {
	dir := r.dir
	if dir == "" {
		var err error
		if dir, err = r.defaultDir(); err != nil {
			return "", err
		}
	}
	info, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", &commander.FolderError{Problem: commander.FolderMissing, Path: dir, Cause: err}
	case err != nil:
		return "", &commander.FolderError{Problem: commander.FolderUnreadable, Path: dir, Cause: err}
	case !info.IsDir():
		return "", &commander.FolderError{Problem: commander.FolderNotAFolder, Path: dir}
	}
	return dir, nil
}

// folder returns the journal folder and its journal files, oldest first, or
// the folder's problem as a *commander.FolderError.
func (r *Reader) folder() (dir string, files []listed, err error) {
	if dir, err = r.where(); err != nil {
		return "", nil, err
	}
	entries, err := r.list(dir)
	if err != nil {
		return "", nil, &commander.FolderError{Problem: commander.FolderUnreadable, Path: dir, Cause: err}
	}
	settings := false
	for _, e := range entries {
		if e.IsDir() {
			settings = settings || e.Name() == settingsMark
			continue
		}
		if ref, ok := parseName(e.Name()); ok {
			files = append(files, listed{name: e.Name(), ref: ref})
		}
	}
	if len(files) == 0 {
		if settings {
			return "", nil, &commander.FolderError{Problem: commander.FolderIsSettings, Path: dir}
		}
		return "", nil, &commander.FolderError{Problem: commander.FolderEmpty, Path: dir}
	}
	order(files, func(f listed) commander.Header { return r.header(dir, f) })
	return dir, files, nil
}
