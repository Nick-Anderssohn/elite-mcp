package journal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The game rewrites a side file in place: it truncates the file and writes
// it again, so a reader can catch it empty, and in principle half written.
// It was seen empty in about one read in ten of its changes, and whole again
// 50 ms later in all but two cases.
const (
	// sideTries is how many times in all a side file is read before it is
	// "not ready".
	sideTries = 10
	// sideWait is the wait between two tries. Nine waits between ten tries
	// keep a side file's read under half a second.
	sideWait = 50 * time.Millisecond
)

// statusFile is the side file the game writes its cockpit state to.
const statusFile = "Status.json"

// sideDecoder turns the whole content of a side file into its own timestamp
// and its value. ok is false when the content does not parse or lacks what
// the decoder requires: the file is then not ready. It returns no error, so
// that nothing of the file can leave the package in one.
type sideDecoder[T any] func(data []byte) (at time.Time, value T, ok bool)

// readSide is the one routine that reads a side file, for every side file:
// it opens the file, reads it whole and closes it at once. An absent file is
// commander.SideAbsent. A file that is empty, does not parse, or cannot be
// read is not ready: it is read again after a wait of sideWait, sideTries
// times in all, and then is commander.SideNotReady, which is not an error.
//
// Every wait goes through wait. The error is the context's when it ends
// before the file is read, or wait's; nothing else is an error.
func readSide[T any](ctx context.Context, wait func(context.Context, time.Duration) error, path string, decode sideDecoder[T]) (commander.SideFile[T], error) {
	for try := 1; ; try++ {
		if err := ctx.Err(); err != nil {
			return commander.SideFile[T]{}, err
		}
		data, err := readFrom(path, 0)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return commander.SideFile[T]{State: commander.SideAbsent}, nil
		case err == nil && len(bytes.TrimSpace(data)) > 0:
			if at, value, ok := decode(data); ok {
				return commander.SideFile[T]{State: commander.SidePresent, At: at, Value: value}, nil
			}
		}
		if try == sideTries {
			return commander.SideFile[T]{State: commander.SideNotReady}, nil
		}
		if err := wait(ctx, sideWait); err != nil {
			return commander.SideFile[T]{}, err
		}
	}
}

// Status returns Status.json, read through the side-file routine. An
// absent file is commander.SideAbsent, and a file that stayed empty or
// unparsable through every try is commander.SideNotReady: neither is an
// error.
//
// It needs the folder only to exist: a folder with no journal file in it
// is not an error here. Its error is ctx's, the wait's, or a
// *commander.FolderError.
func (r *Reader) Status(ctx context.Context) (commander.SideFile[commander.Status], error) {
	if err := ctx.Err(); err != nil {
		return commander.SideFile[commander.Status]{}, err
	}
	dir, err := r.where()
	if err != nil {
		return commander.SideFile[commander.Status]{}, err
	}
	return readSide(ctx, r.wait, filepath.Join(dir, statusFile), decodeStatus)
}

// decodeStatus decodes Status.json. It requires the file's timestamp. The
// balance and the legal state are each kept only when the file holds them:
// the file the game writes when it closes holds neither. Flags and Flags2
// are not read.
func decodeStatus(data []byte) (time.Time, commander.Status, bool) {
	var raw struct {
		stamped
		Balance    field[int64]  `json:"Balance"`
		LegalState field[string] `json:"LegalState"`
	}
	if json.Unmarshal(data, &raw) != nil || !required(raw.Timestamp) {
		return time.Time{}, commander.Status{}, false
	}
	return raw.stamp().At, commander.Status{
		Balance:       raw.Balance.Value,
		HasBalance:    raw.Balance.Given,
		LegalState:    raw.LegalState.Value,
		HasLegalState: raw.LegalState.Given,
	}, true
}
