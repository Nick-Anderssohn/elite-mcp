package livecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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

// wholeRawLines returns the whole lines of one raw journal file, each trimmed
// of the space around it, in the file's order. It is the one place of the
// reader's line rule for a check that counts raw lines: as the reader does,
// it sets a byte-order mark aside and takes only the lines that end in a line
// end, so a last line the game is still writing is not among them. An empty
// line is returned, empty, so that the first line returned is the file's
// first.
func wholeRawLines(data []byte) [][]byte {
	data = bytes.TrimPrefix(data, byteOrderMark)
	end := bytes.LastIndexByte(data, '\n')
	if end < 0 {
		return nil
	}
	lines := bytes.Split(data[:end], []byte("\n"))
	for i, line := range lines {
		lines[i] = bytes.TrimSpace(line)
	}
	return lines
}

// rawEvents gives each whole line of one raw journal file that is a JSON
// object, by wholeRawLines' rule, as its event name and its keys with their
// raw values; the name is "" for a line with none. A line that is not a JSON
// object is skipped, as the reader skips it. It uses no decoder of journal.
func rawEvents(data []byte) iter.Seq2[string, map[string]json.RawMessage] {
	return func(yield func(string, map[string]json.RawMessage) bool) {
		for _, line := range wholeRawLines(data) {
			var fields map[string]json.RawMessage
			if len(line) == 0 || json.Unmarshal(line, &fields) != nil || fields == nil {
				continue
			}
			if !yield(stringOf(fields["event"]), fields) {
				return
			}
		}
	}
}

// noWaitOptions returns the journal.Options of a check's readers over the
// folder dir, built by hand, whose Wait returns at once, as the tests of
// journal wait: a Logic test never waits on the clock for a side file.
func noWaitOptions(dir string) journal.Options {
	return journal.Options{Dir: dir, Wait: func(ctx context.Context, _ time.Duration) error { return ctx.Err() }}
}

// TestRawLineRule holds the one line rule of the checks that count raw
// lines, on made-up lines: a byte-order mark is set aside, a last line with
// no line end is not read, an empty line keeps its place, and rawEvents
// gives only the lines that are JSON objects.
func TestRawLineRule(t *testing.T) {
	data := append(slices.Clone(byteOrderMark), []byte(
		"{\"event\":\"Fileheader\"}\r\n"+
			"\r\n"+
			"  {\"event\":\"Made\",\"Key\":1}  \r\n"+
			"not json\r\n"+
			"null\r\n"+
			"[1]\r\n"+
			"{\"Key\":2}\r\n"+
			"{\"event\":\"Half\",\"Key\":3}")...)
	var lines []string
	for _, l := range wholeRawLines(data) {
		lines = append(lines, string(l))
	}
	want := []string{`{"event":"Fileheader"}`, "", `{"event":"Made","Key":1}`, "not json", "null", "[1]", `{"Key":2}`}
	if !slices.Equal(lines, want) {
		t.Errorf("whole lines = %q, want %q", lines, want)
	}
	var events []string
	for event, fields := range rawEvents(data) {
		events = append(events, fmt.Sprintf("%s/%d", event, len(fields)))
	}
	if want := []string{"Fileheader/1", "Made/2", "/1"}; !slices.Equal(events, want) {
		t.Errorf("events = %q, want %q", events, want)
	}
	for _, none := range [][]byte{nil, {}, []byte(`{"event":"Half"}`), byteOrderMark} {
		if got := wholeRawLines(none); len(got) != 0 {
			t.Errorf("whole lines of %q = %q, want none", none, got)
		}
	}
	// A count stops early without reading on.
	n := 0
	for range rawEvents(data) {
		n++
		break
	}
	if n != 1 {
		t.Errorf("an early break read %d events, want 1", n)
	}
}
