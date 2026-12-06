package statetools_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// folderCase is a folder problem, the name of its subtest and a phrase
// only its text holds.
type folderCase struct {
	name    string
	problem commander.FolderProblem
	says    string
}

// folderProblems lists every folder problem with its subtest name and a
// phrase only its text holds. It is complete: TestFolderErrorWording fails
// on a problem commander defines that it does not list.
var folderProblems = []folderCase{
	{"not_given", commander.FolderNotGiven, "this system has no default one"},
	{"missing", commander.FolderMissing, "was not found"},
	{"not_a_folder", commander.FolderNotAFolder, "names a file, not a folder"},
	{"unreadable", commander.FolderUnreadable, "could not be read"},
	{"empty", commander.FolderEmpty, "holds no journal file"},
	{"is_settings", commander.FolderIsSettings, "settings folder"},
}

// markerPath is a made-up journal folder path. Its account name is the
// marker the tests look for.
const (
	markerAccount = "M-ACCOUNT-NAME"
	markerPath    = `C:\Users\` + markerAccount + `\Saved Games\Frontier Developments\Elite Dangerous`
)

// TestFolderErrorWording checks the text of each folder problem: an error
// result that names the problem and the flag, never the path, while the log
// gets the path through the error's cause.
func TestFolderErrorWording(t *testing.T) {
	for p := commander.FolderProblem(1); !strings.HasPrefix(p.String(), "unknown"); p++ {
		if !slices.ContainsFunc(folderProblems, func(c folderCase) bool { return c.problem == p }) {
			t.Errorf("folder problem %v has no case here", p)
		}
	}

	texts := map[string]string{}
	for _, c := range folderProblems {
		t.Run(c.name, func(t *testing.T) {
			// The error the reader returns, wrapped as a caller might, with
			// a system error that names the path.
			fe := &commander.FolderError{Problem: c.problem, Path: markerPath,
				Cause: fmt.Errorf("open %s: Access is denied.", markerPath)}
			cs, logs := connect(t, &fakeTracker{err: fmt.Errorf("reading: %w", fe)})
			res := callStatus(t, cs)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			text := mcptest.OnlyText(t, res)
			texts[c.name] = text
			if !strings.HasPrefix(text, "The player's state cannot be read: ") {
				t.Errorf("text does not say the state cannot be read: %q", text)
			}
			if !strings.Contains(text, c.says) {
				t.Errorf("text does not name the problem (%q): %q", c.says, text)
			}
			if !strings.Contains(text, "--journal-dir") {
				t.Errorf("text does not name the flag --journal-dir: %q", text)
			}
			if strings.Contains(text, markerAccount) || strings.Contains(text, "Access is denied") {
				t.Errorf("text names the path or the system's error: %q", text)
			}
			if b, err := json.Marshal(res); err != nil || strings.Contains(string(b), markerAccount) {
				t.Errorf("the result names the path, or does not encode (%v): %s", err, b)
			}

			recs := logs.ToolCalls(t)
			if len(recs) != 1 {
				t.Fatalf("got %d tool call log lines, want 1", len(recs))
			}
			logged, _ := recs[0]["error"].(string)
			if recs[0]["level"] != "WARN" || !strings.Contains(logged, markerAccount) || !strings.Contains(logged, c.problem.String()) {
				t.Errorf("log line = %v, want a warning that holds the path and the problem", recs[0])
			}
			if _, ok := recs[0]["counts"]; ok {
				t.Errorf("log line has counts for a call that read nothing: %v", recs[0])
			}
		})
	}

	t.Run("each_text_is_its_own", func(t *testing.T) {
		seen := map[string]string{}
		for name, text := range texts {
			if other, ok := seen[text]; ok {
				t.Errorf("%s and %s have the same text: %q", name, other, text)
			}
			seen[text] = name
		}
	})

	t.Run("unworded_problem", func(t *testing.T) {
		cs, _ := connect(t, &fakeTracker{err: &commander.FolderError{Problem: commander.FolderProblem(1000), Path: markerPath}})
		res := callStatus(t, cs)
		text := mcptest.OnlyText(t, res)
		if !res.IsError || !strings.Contains(text, "--journal-dir") || strings.Contains(text, markerAccount) {
			t.Errorf("result (error %t) = %q, want an error that names the flag and not the path", res.IsError, text)
		}
	})

	t.Run("flag_as_given", func(t *testing.T) {
		// statetools does not type the flag's name: it shows the one it is
		// given.
		cs, _ := connectWithFlag(t, &fakeTracker{err: &commander.FolderError{Problem: commander.FolderMissing, Path: markerPath}}, "other-folder")
		text := mcptest.OnlyText(t, callStatus(t, cs))
		if !strings.Contains(text, "--other-folder") || strings.Contains(text, "journal-dir") {
			t.Errorf("text = %q, want --other-folder and not journal-dir", text)
		}
	})
}

// TestTimeoutWording checks the text of a call that ran out of time. It
// does not name the flag, which only a folder problem's text does.
func TestTimeoutWording(t *testing.T) {
	want := "Reading the game's journal files took longer than a call may take, so nothing is shown. " +
		"Call again: what was read is kept, so the next call reads less."
	for name, err := range map[string]error{
		"deadline":         context.DeadlineExceeded,
		"wrapped_deadline": fmt.Errorf("walking back: %w", context.DeadlineExceeded),
	} {
		t.Run(name, func(t *testing.T) {
			cs, logs := connect(t, &fakeTracker{err: err})
			res := callStatus(t, cs)
			text := mcptest.OnlyText(t, res)
			if !res.IsError || text != want {
				t.Errorf("result (error %t) = %q\nwant %q", res.IsError, text, want)
			}
			if strings.Contains(text, "journal-dir") {
				t.Errorf("the timeout text names the flag: %q", text)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
				t.Errorf("log lines = %v, want one at info level", recs)
			}
		})
	}
}

// TestOtherErrorIsGeneric checks that an error the tools have no text for
// reaches the model as the generic failure, and the log in full.
func TestOtherErrorIsGeneric(t *testing.T) {
	cs, logs := connect(t, &fakeTracker{err: errors.New("M-DETAIL of a failure")})
	res := callStatus(t, cs)
	text := mcptest.OnlyText(t, res)
	if !res.IsError || text != toolkit.GenericFailure {
		t.Errorf("result (error %t) = %q, want the generic failure", res.IsError, text)
	}
	recs := logs.ToolCalls(t)
	if len(recs) != 1 || recs[0]["level"] != "ERROR" || !strings.Contains(fmt.Sprint(recs[0]["error"]), "M-DETAIL") {
		t.Errorf("log lines = %v, want one error line that holds the detail", recs)
	}
}
