package livecheck

import (
	"context"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

// The side-file check: the five side files of a journal folder, Status.json,
// ModulesInfo.json, NavRoute.json, Cargo.json and Market.json, read through
// journal as the Tracker reads them. A file that is whole and that the reader refuses
// is the fault of a reader that does not read what the game writes, so the
// check fails on it. A file caught while the game writes it is read again,
// as one reading of the five files, at most sideFilesTries readings in all;
// it fails the check when it is still not ready on the last. An absent file
// passes: the game writes each only at times.
//
// Nothing of a file's content is printed: each file's state is one of the
// check's own four words.

// sideFilesTries is the most readings of the five side files taken.
const sideFilesTries = 3

// sideFilesCount is what the side-file check found: the state of each side
// file on the last reading taken, and how many readings were taken. It holds
// nothing of a file's content.
type sideFilesCount struct {
	Status      commander.SideState
	ModulesInfo commander.SideState
	NavRoute    commander.SideState
	Cargo       commander.SideState
	Market      commander.SideState
	Tries       int // how many readings of the five files were taken
}

// sideWord is the check's own word for the state of a side file.
func sideWord(s commander.SideState) string {
	switch s {
	case commander.SideAbsent:
		return "absent"
	case commander.SidePresent:
		return "present"
	case commander.SideNotReady:
		return "not_ready"
	case commander.SideUnusable:
		return "unusable"
	}
	return "unknown"
}

// String is the one line the check logs. It holds the check's own words and
// a count only.
func (c sideFilesCount) String() string {
	return fmt.Sprintf("live side files: status=%s modules_info=%s nav_route=%s cargo=%s market=%s tries=%d",
		sideWord(c.Status), sideWord(c.ModulesInfo), sideWord(c.NavRoute), sideWord(c.Cargo), sideWord(c.Market), c.Tries)
}

// named returns each file's state with the name the line gives it, in the
// line's order.
func (c sideFilesCount) named() []struct {
	name  string
	state commander.SideState
} {
	return []struct {
		name  string
		state commander.SideState
	}{
		{"status", c.Status}, {"modules_info", c.ModulesInfo}, {"nav_route", c.NavRoute}, {"cargo", c.Cargo},
		{"market", c.Market},
	}
}

// any says whether a file is in the state s.
func (c sideFilesCount) any(s commander.SideState) bool {
	for _, f := range c.named() {
		if f.state == s {
			return true
		}
	}
	return false
}

// failures returns what is wrong, in words of this test's own and the names
// of the line; none when it passes.
func (c sideFilesCount) failures() []string {
	var out []string
	for _, f := range c.named() {
		switch f.state {
		case commander.SideUnusable:
			out = append(out, f.name+": the file is complete and the reader cannot use it")
		case commander.SideNotReady:
			out = append(out, fmt.Sprintf("%s: the file was still not ready on the last of %d readings", f.name, c.Tries))
		}
	}
	return out
}

// readSideFiles takes one reading of the five side files through r. Its
// error is the reader's; word it with folderFailure.
func readSideFiles(ctx context.Context, r *journal.Reader) (sideFilesCount, error) {
	var c sideFilesCount
	status, err := r.Status(ctx)
	if err != nil {
		return c, err
	}
	modules, err := r.ModulePower(ctx)
	if err != nil {
		return c, err
	}
	route, err := r.Route(ctx)
	if err != nil {
		return c, err
	}
	cargo, err := r.Cargo(ctx)
	if err != nil {
		return c, err
	}
	market, err := r.Market(ctx)
	if err != nil {
		return c, err
	}
	c.Status, c.ModulesInfo, c.NavRoute, c.Cargo, c.Market = status.State, modules.State, route.State, cargo.State, market.State
	return c, nil
}

// liveSideFilesFolder reads the five side files of opts' journal folder
// through a reader made with opts, and reads them again while one is not
// ready, at most sideFilesTries readings in all. A reading with a file the
// reader cannot use is the last: no further reading can make it pass.
func liveSideFilesFolder(ctx context.Context, opts journal.Options) (sideFilesCount, error) {
	r := journal.New(opts)
	for try := 1; ; try++ {
		c, err := readSideFiles(ctx, r)
		c.Tries = try
		if err != nil {
			return c, err
		}
		if try == sideFilesTries || c.any(commander.SideUnusable) || !c.any(commander.SideNotReady) {
			return c, nil
		}
	}
}

// TestLiveSideFiles runs the side-file check over the real journal folder.
// It passes when no side file is one the reader cannot use, and none is
// still not ready on the last reading. It logs one line, of the check's own
// words for each file's state and the number of readings.
func TestLiveSideFiles(t *testing.T) {
	dir := journalFolder(t)
	c, err := liveSideFilesFolder(t.Context(), journal.Options{Dir: dir})
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
