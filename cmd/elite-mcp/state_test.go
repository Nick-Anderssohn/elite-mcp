package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// What the tests of the state tools through the program share. No test here
// reads the real journal folder: each gives the program a folder of its own.

// stateTool is the state tool these tests call.
const stateTool = "commander_status"

// journalDirFlag is the journal folder flag as the program takes it and as
// a folder problem's text names it.
var journalDirFlag = "--" + config.JournalDirFlag

// missingFolderText is what the text of a folder that does not exist says.
const missingFolderText = "journal folder was not found"

// journalDirArg is the argument that gives the program the journal folder
// dir.
func journalDirArg(dir string) string { return journalDirFlag + "=" + dir }

// movedJournals writes sc's stored journal folder to disk moved in time, so
// that the time its questions are asked at becomes the present: the child
// process runs on the real clock. It returns the folder's path.
func movedJournals(t *testing.T, sc scenarios.Scenario) string {
	t.Helper()
	jf, err := scenarios.Journals(sc.Journals)
	if err != nil {
		t.Fatal(err)
	}
	return journaltest.WriteStoredMoved(t, jf.Files, time.Since(jf.AskedAt)).Dir()
}

// snapshot returns, for every file under dir by its path there, its bytes
// and its modification time, so that two snapshots are equal only when no
// file was added, removed or changed.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		out[rel] = info.ModTime().UTC().Format(time.RFC3339Nano) + "\n" + string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// stateErrorText calls the state tool and returns the text of its result,
// failing the test unless the result is an error result with one text
// block. It is for a folder of the test's own: it prints what came back.
func stateErrorText(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession) string {
	t.Helper()
	return toolErrorText(t, proc, cs, stateTool, map[string]any{})
}

// toolErrorText calls tool with args and returns the text of its result,
// failing the test unless the result is an error result with one text
// block. It is for a folder of the test's own: it prints what came back.
func toolErrorText(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession, tool string, args map[string]any) string {
	t.Helper()
	res, err := cs.CallTool(callContext(t), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("calling %s: %v\nstderr:\n%s", tool, err, proc.Stderr())
	}
	if len(res.Content) != 1 {
		t.Fatalf("the result has %d content blocks, want 1: %+v", len(res.Content), res.Content)
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("the content block is %T, want *mcp.TextContent", res.Content[0])
	}
	if !res.IsError {
		t.Fatalf("the result is not an error: %s", tc.Text)
	}
	return tc.Text
}
