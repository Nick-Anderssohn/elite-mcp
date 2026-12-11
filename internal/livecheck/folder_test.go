package livecheck

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

// readFolder reads a whole journal folder through journal, Newer once and
// then Older until there is no older file, and returns the batches oldest
// first: the order in which a State applies them. Every batch carries the
// header of the file it was read from, Known false when the file's first line
// is not a header, so that a comparison can tell which build of the game
// wrote a line: the loadout and stored-module replays read the version there
// for their rule on a removed kind (setAsideAsRemoved). Its error is the
// reader's; word it with folderFailure.
func readFolder(ctx context.Context, dir string) ([]commander.Batch, error) {
	r := journal.New(journal.Options{Dir: dir})
	newer, err := r.Newer(ctx)
	if err != nil {
		return nil, err
	}
	var older []commander.Batch
	for {
		b, ok, err := r.Older(ctx)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		older = append(older, b)
	}
	slices.Reverse(older)
	return append(older, newer...), nil
}

// rawJournals returns the raw bytes of every journal file in dir, by file
// name, and how many could not be read. A comparison that looks at the
// event names of the raw lines reads them from here, as the guard does, so
// that it needs no decoder.
func rawJournals(dir string) (files map[string][]byte, unreadable int, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, err
	}
	files = map[string][]byte{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "Journal") || !strings.HasSuffix(name, ".log") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			unreadable++
			continue
		}
		files[name] = data
	}
	return files, unreadable, nil
}

// noWaitOptions returns the journal.Options of a check's readers over the
// folder dir, built by hand, whose Wait returns at once, as the tests of
// journal wait: a Logic test never waits on the clock for a side file.
func noWaitOptions(dir string) journal.Options {
	return journal.Options{Dir: dir, Wait: func(ctx context.Context, _ time.Duration) error { return ctx.Err() }}
}
