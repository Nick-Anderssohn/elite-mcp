package livecheck

import (
	"context"
	"errors"
	"flag"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

var (
	// readJournal turns on the tests that read the real journal folder of
	// this PC, read-only.
	readJournal = flag.Bool("journal", false, "read the real journal folder of this PC, read-only")
	// useNetwork turns on the tests that download public reference tables,
	// read-only.
	useNetwork = flag.Bool("network", false, "download public reference tables, read-only")
)

// journalFolder skips the test unless -journal is given. Otherwise it
// returns the real journal folder, the default one, after the journal reader
// has found it usable; when it is not, the test fails with the folder's
// problem and never its path.
func journalFolder(t *testing.T) string {
	t.Helper()
	if !*readJournal {
		t.Skip("reads the real journal folder; run with -args -journal")
	}
	dir, err := journal.DefaultDir()
	if err == nil {
		_, err = journal.New(journal.Options{Dir: dir}).Newer(t.Context())
	}
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	return dir
}

// folderFailure words an error of the journal reader for a test failure. It
// names the folder's problem and never its path, nor the text of an error it
// does not know, which could hold the path.
func folderFailure(err error) string {
	var fe *commander.FolderError
	switch {
	case errors.As(err, &fe) && fe.Problem == commander.FolderMissing:
		return "the journal folder was not found: " + fe.Problem.String()
	case errors.As(err, &fe):
		return "the journal folder cannot be used: " + fe.Problem.String()
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return "the read of the journal folder was stopped: " + err.Error()
	}
	return "the journal folder could not be read"
}

// needNetwork skips the test unless -network is given. Every test that uses
// the network calls it first.
func needNetwork(t *testing.T) {
	t.Helper()
	if !*useNetwork {
		t.Skip("uses the network; run with -args -network")
	}
}
