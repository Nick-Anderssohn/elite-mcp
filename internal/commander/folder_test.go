package commander_test

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// folderProblems is every FolderProblem, by the name of its subtest.
var folderProblems = []struct {
	name    string
	problem commander.FolderProblem
}{
	{"not_given", commander.FolderNotGiven},
	{"missing", commander.FolderMissing},
	{"not_a_folder", commander.FolderNotAFolder},
	{"unreadable", commander.FolderUnreadable},
	{"empty", commander.FolderEmpty},
	{"is_settings", commander.FolderIsSettings},
}

// TestFolderErrorNeverShowsThePath checks that a folder error names its
// problem and never its path, in any form it can be printed in, even when
// its cause names the path, as the system's errors do. The path holds the
// Windows account name; this one is made up.
func TestFolderErrorNeverShowsThePath(t *testing.T) {
	const account = "Made Up Account"
	path := `C:\Users\` + account + `\Saved Games\Frontier Developments\Elite Dangerous`
	seen := map[string]commander.FolderProblem{}
	for _, tc := range folderProblems {
		t.Run(tc.name, func(t *testing.T) {
			cause := &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
			err := &commander.FolderError{Problem: tc.problem, Path: path, Cause: cause}
			text := err.Error()
			if text != tc.problem.String() {
				t.Errorf("Error() = %q, want the problem's own text %q", text, tc.problem.String())
			}
			if strings.Contains(text, "unknown") {
				t.Errorf("Error() = %q: the problem has no text of its own", text)
			}
			if other, ok := seen[text]; ok {
				t.Errorf("Error() = %q, the same as for problem %d", text, other)
			}
			seen[text] = tc.problem
			for _, printed := range []string{
				text,
				fmt.Sprint(err),
				fmt.Sprintf("%v", err),
				fmt.Sprintf("%+v", err),
				fmt.Sprintf("%s", err),
				fmt.Errorf("reading the journals: %w", err).Error(),
			} {
				if strings.Contains(printed, account) || strings.Contains(printed, "Saved Games") {
					t.Errorf("the error printed as %q, which shows the path", printed)
				}
			}
			var fe *commander.FolderError
			if !errors.As(fmt.Errorf("wrapped: %w", err), &fe) || fe.Problem != tc.problem {
				t.Errorf("errors.As did not find the folder error with its problem")
			}
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("errors.Is(err, fs.ErrNotExist) = false; Unwrap does not give the cause")
			}
		})
	}
}

// TestEveryFolderProblemIsListed checks that the list above holds every
// problem, so a problem added later gets its own subtest.
func TestEveryFolderProblemIsListed(t *testing.T) {
	if got := commander.FolderProblem(0).String(); got != "unknown journal folder problem" {
		t.Errorf("the zero problem reads %q, want the unknown text", got)
	}
	next := commander.FolderProblem(len(folderProblems) + 1)
	if got := next.String(); got != "unknown journal folder problem" {
		t.Errorf("problem %d reads %q: it is missing from the test's list", next, got)
	}
	for i, tc := range folderProblems {
		if int(tc.problem) != i+1 {
			t.Errorf("%s is problem %d, want %d", tc.name, tc.problem, i+1)
		}
	}
}

func TestFolderErrorWithNoCause(t *testing.T) {
	err := &commander.FolderError{Problem: commander.FolderNotGiven}
	if err.Unwrap() != nil {
		t.Errorf("Unwrap() = %v, want nil", err.Unwrap())
	}
	if err.Error() != commander.FolderNotGiven.String() {
		t.Errorf("Error() = %q", err.Error())
	}
}
