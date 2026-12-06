package commander

// FolderProblem says what is wrong with the journal folder.
type FolderProblem int

// The problems a journal folder can have. The zero value is none of them.
const (
	// FolderNotGiven is a system other than Windows, which has no default
	// folder, with no folder given on the command line.
	FolderNotGiven FolderProblem = iota + 1
	// FolderMissing is a folder that does not exist.
	FolderMissing
	// FolderNotAFolder is a path that names a file, not a folder.
	FolderNotAFolder
	// FolderUnreadable is a folder whose contents cannot be listed.
	FolderUnreadable
	// FolderEmpty is a folder with no journal file in it.
	FolderEmpty
	// FolderIsSettings is the game's settings folder, which has the same
	// name as the journal folder; it is recognised by its Options subfolder.
	FolderIsSettings
)

// String says what the problem is, in a few words, with no path.
func (p FolderProblem) String() string {
	switch p {
	case FolderNotGiven:
		return "no journal folder was given, and this system has no default one"
	case FolderMissing:
		return "the journal folder does not exist"
	case FolderNotAFolder:
		return "the journal folder is a file, not a folder"
	case FolderUnreadable:
		return "the journal folder cannot be read"
	case FolderEmpty:
		return "the journal folder holds no journal file"
	case FolderIsSettings:
		return "the folder is the game's settings folder, not its journal folder"
	}
	return "unknown journal folder problem"
}

// FolderError says what is wrong with the journal folder. Path is for the
// log only: it holds the Windows account name.
//
// Error names the problem and never the path. It does not include Cause
// either, because the error the system returns for a path names the path;
// Unwrap gives Cause to a caller that needs to test it.
type FolderError struct {
	Problem FolderProblem
	Path    string
	Cause   error // the system's error, when there was one; may name Path
}

func (e *FolderError) Error() string {
	return e.Problem.String()
}

// Unwrap returns Cause.
func (e *FolderError) Unwrap() error {
	return e.Cause
}
