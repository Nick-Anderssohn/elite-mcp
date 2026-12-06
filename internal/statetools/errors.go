package statetools

import (
	"context"
	"errors"
	"fmt"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// errorTexts words the errors of a state call.
type errorTexts struct {
	flag string // the journal folder flag, with its two dashes
}

// folderProblemText says, for each problem the journal folder can have, what
// is wrong, with no path. Each text is followed by what to do, which names
// the flag.
var folderProblemText = map[commander.FolderProblem]string{
	commander.FolderNotGiven:   "no journal folder was given, and this system has no default one.",
	commander.FolderMissing:    "the game's journal folder was not found. The game may not be installed, or its journal folder may be somewhere else.",
	commander.FolderNotAFolder: "the path given for the journal folder names a file, not a folder.",
	commander.FolderUnreadable: "the journal folder could not be read. The account the server runs as may not be allowed to read it.",
	commander.FolderEmpty:      "the journal folder holds no journal file. The game writes one each time it starts.",
	commander.FolderIsSettings: "the folder given is the game's settings folder, which has the same name as its journal folder. The journal folder is the one under Saved Games.",
}

// folderText is the text the model reads for a folder problem. It names the
// problem and the flag, and never the path: the default path holds the name
// of the Windows account.
func (e errorTexts) folderText(p commander.FolderProblem) string {
	what, ok := folderProblemText[p]
	if !ok {
		what = "the journal folder cannot be used."
	}
	return "The player's state cannot be read: " + what +
		" Tell the user: the server must be started with " + e.flag + " set to the game's journal folder, the folder that holds its Journal files."
}

// timeoutText is the text the model reads for a call that ran out of time.
// It does not name the flag: only a folder problem does, so that a test can
// tell the two apart.
const timeoutText = "Reading the game's journal files took longer than a call may take, so nothing is shown. " +
	"Call again: what was read is kept, so the next call reads less."

// toolError turns an error from the Tracker into the error the model reads.
// A folder problem gets its text, and its path goes to the log through the
// cause; a call out of time gets its own text; any other error is returned
// unchanged, so toolkit logs it and shows its generic message.
func (e errorTexts) toolError(err error) error {
	var fe *commander.FolderError
	switch {
	case errors.As(err, &fe):
		return toolkit.UserErrorWithCause(e.folderText(fe.Problem), folderCause(fe))
	case errors.Is(err, context.DeadlineExceeded):
		return toolkit.UserError(timeoutText)
	default:
		return err
	}
}

// folderCause is what the log gets for a folder problem: the problem, the
// path and the system's error. The path is for the owner of the server; it
// never reaches the model.
func folderCause(fe *commander.FolderError) error {
	if fe.Cause != nil {
		return fmt.Errorf("journal folder %q: %s: %w", fe.Path, fe.Problem, fe.Cause)
	}
	return fmt.Errorf("journal folder %q: %s", fe.Path, fe.Problem)
}
