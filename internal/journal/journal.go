// Package journal is the adapter for the game's files: the journal folder,
// its journal files and its side files. It hands what they hold to
// commander, in commander's vocabulary, through commander.Source.
//
// It finds the folder, puts the journal files in order, reads what is new up
// to the last whole line, hands over older files one at a time, and decodes
// raw lines into commander's events through one table. It holds a read
// position and no player state, and knows nothing of MCP.
//
// The rules it keeps, each observed with the game running or in another
// project's history:
//
//   - It never creates, changes or deletes anything in the folder.
//   - No handle on a game file outlives the read that opened it. Files are
//     opened with os.Open, which on Windows shares read and write, as the
//     game needs.
//   - Nothing is read and no folder is looked for before the first call of a
//     method: New touches no file.
//   - The read position moves only to the last line end. What follows it is
//     read again next time, so a line split across two writes is handed
//     over exactly once.
//   - A folder listing finds files and never decides whether to read one.
//   - A line is decoded only when its event has a decoder: its name is read
//     first, and every other line is skipped without being parsed. The
//     line's time, which the game writes before the name, is kept from that
//     first read, so that a batch knows the time of its newest line. A line
//     that does not parse, and a file that does not open, are counted and
//     skipped; the line's content is never kept, logged or put in an error.
//   - Every side file is read by one routine: open, read whole, close at
//     once. An absent file is normal; an empty or unparsable one is read
//     again after a short wait, a few times, and is then "not ready", which
//     is not an error. Every wait goes through Options.Wait and ends when
//     the context ends.
package journal

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// Options configures a Reader.
type Options struct {
	Dir  string                                           // the journal folder; empty means DefaultDir
	Wait func(ctx context.Context, d time.Duration) error // nil means wait on the real clock
}

// Reader reads one journal folder. It holds the read position: which files
// it has handed over, and how far into the newest one.
//
// A Reader is not safe for concurrent use. Its one caller, commander's
// Tracker, guards it with the lock that guards the player's state.
type Reader struct {
	dir        string
	wait       func(ctx context.Context, d time.Duration) error
	defaultDir func() (string, error)
	list       lister

	files map[string]*fileState // by file name, every file touched so far
	cur   string                // the newest file handed over, which Newer reads on from
}

// fileState is what the Reader knows of one journal file.
type fileState struct {
	ref       commander.FileRef
	handed    bool             // the file has been handed over, whole or from its start
	offset    int64            // the end of the last whole line handed over
	header    commander.Header // the file's first line, once read
	firstRead bool             // the file's first line has been looked at
}

// A Reader is what commander reads the game's files through.
var _ commander.Source = (*Reader)(nil)

// New returns a Reader of the folder opts names. It touches no file.
func New(opts Options) *Reader {
	return newReader(opts, DefaultDir, os.ReadDir)
}

// newReader is New with the default folder and the folder listing handed
// in, for tests.
func newReader(opts Options, defaultDir func() (string, error), list lister) *Reader {
	wait := opts.Wait
	if wait == nil {
		wait = realWait
	}
	return &Reader{
		dir:        opts.Dir,
		wait:       wait,
		defaultDir: defaultDir,
		list:       list,
		files:      map[string]*fileState{},
	}
}

// realWait waits d on the real clock, or until ctx ends.
func realWait(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Newer returns what was written since the last call, as one batch for each
// file touched, oldest first. The first call returns the newest file from
// its start. When the game was restarted between two calls it returns the
// rest of the old file, then the new one. A file already handed over gets a
// batch only when a whole line was added to it or it could not be read.
//
// Its error is ctx's, or a *commander.FolderError.
func (r *Reader) Newer(ctx context.Context) ([]commander.Batch, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir, files, err := r.folder()
	if err != nil {
		return nil, err
	}
	first, last := r.handed(files)
	if first < 0 {
		return []commander.Batch{r.handOver(dir, files[len(files)-1], true)}, nil
	}
	var out []commander.Batch
	if slices.ContainsFunc(files, func(f listed) bool { return f.name == r.cur }) {
		if b, moved := r.read(dir, r.cur); moved {
			out = append(out, b)
		}
	}
	for _, f := range files[last+1:] {
		out = append(out, r.handOver(dir, f, true))
	}
	return out, nil
}

// Older returns the batch of the file before the oldest one handed over so
// far, read whole. ok is false when there is none. Called before Newer, it
// hands over the newest file, as Newer's first call would.
//
// Its error is ctx's, or a *commander.FolderError.
func (r *Reader) Older(ctx context.Context) (b commander.Batch, ok bool, err error) {
	if err := ctx.Err(); err != nil {
		return commander.Batch{}, false, err
	}
	dir, files, err := r.folder()
	if err != nil {
		return commander.Batch{}, false, err
	}
	first, _ := r.handed(files)
	switch {
	case first < 0:
		return r.handOver(dir, files[len(files)-1], true), true, nil
	case first == 0:
		return commander.Batch{}, false, nil
	}
	return r.handOver(dir, files[first-1], false), true, nil
}

// handed returns the places in files of the first and the last file handed
// over, or -1 and -1 when none has been.
func (r *Reader) handed(files []listed) (first, last int) {
	first, last = -1, -1
	for i, f := range files {
		if st := r.files[f.name]; st != nil && st.handed {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	return first, last
}

// handOver reads a file not handed over before, from its start, and marks
// it handed over. newest makes it the file Newer reads on from.
func (r *Reader) handOver(dir string, f listed, newest bool) commander.Batch {
	st := r.state(f)
	st.handed = true
	if newest {
		r.cur = f.name
	}
	b, _ := r.read(dir, f.name)
	return b
}

// state returns what the Reader knows of a file, making an empty record the
// first time.
func (r *Reader) state(f listed) *fileState {
	st := r.files[f.name]
	if st == nil {
		st = &fileState{ref: f.ref}
		r.files[f.name] = st
	}
	return st
}

// read reads a file from its read position to its last line end, decodes
// the lines, and moves the position past them. moved is false when there
// was no whole line to read; a file that could not be read is moved, so
// that its batch is handed over.
func (r *Reader) read(dir, name string) (b commander.Batch, moved bool) {
	st := r.files[name]
	b.File = st.ref
	data, err := readFrom(filepath.Join(dir, name), st.offset)
	if err != nil {
		b.Unreadable = true
		b.Header = st.header
		return b, true
	}
	first := st.offset == 0
	skip := 0
	if first && bytes.HasPrefix(data, bom) {
		skip = len(bom)
	}
	whole := wholeLines(data[skip:])
	if len(whole) > 0 {
		st.offset += int64(skip + len(whole))
		eachLine(whole, func(line []byte) {
			b.Lines++
			name, at, named := lineHead(line)
			if at.After(b.Newest) {
				b.Newest = at
			}
			if first {
				first = false
				st.firstRead = true
				if named && name == "Fileheader" {
					if h, ok := decodeHeader(line); ok {
						st.header = h
					} else {
						b.Dropped++
					}
					return
				}
			}
			events, known, ok := decodeNamed(line, name, named)
			switch {
			case !known:
			case !ok:
				b.Dropped++
			default:
				b.Events = append(b.Events, events...)
			}
		})
	}
	b.Header = st.header
	return b, len(whole) > 0
}

// readFrom opens a file, reads it from offset to its end, and closes it
// before it returns.
func readFrom(path string, offset int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	return io.ReadAll(f)
}

// header returns a file's header, reading its first line once when it has
// not been read. A file with no whole first line yet, or whose first line is
// not a Fileheader, has no known header.
//
// The first line is the first that is not blank, as it is for read, and it
// is read whole, however long, so that a file's header is the same here as
// after read has handed the file over: were it not, the order of the files
// could change between two calls, and Older skip a file.
func (r *Reader) header(dir string, f listed) commander.Header {
	st := r.state(f)
	if st.firstRead {
		return st.header
	}
	data, err := readFirstLine(filepath.Join(dir, f.name))
	if err != nil {
		return st.header
	}
	data = bytes.TrimPrefix(data, bom)
	var firstLine []byte
	eachLine(wholeLines(data), func(line []byte) {
		if firstLine == nil {
			firstLine = line
		}
	})
	if firstLine == nil {
		return st.header
	}
	st.firstRead = true
	if name, ok := eventName(firstLine); ok && name == "Fileheader" {
		if h, ok := decodeHeader(firstLine); ok {
			st.header = h
		}
	}
	return st.header
}

// readFirstLine opens a file, reads it from its start up to and including
// the line end of its first line that is not blank, or to its end when it
// has none, and closes it before it returns. The blank lines before that
// line are returned with it: eachLine skips them, here as in read.
func readFirstLine(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	var data []byte
	for {
		line, err := r.ReadBytes('\n')
		data = append(data, line...)
		if errors.Is(err, io.EOF) {
			return data, nil
		}
		if err != nil {
			return nil, err
		}
		if len(bytes.TrimSpace(bytes.TrimPrefix(data, bom))) > 0 {
			return data, nil
		}
	}
}
