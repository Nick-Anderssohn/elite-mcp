package journaltest

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// TestWritesLinesAsTheGameDoes checks that the folder this package writes
// is what the game writes: CR LF line ends, both name formats, a file held
// open while it is read, a byte-order mark, a line in two writes, a line
// that is not JSON, and builders that write the game's keys.
func TestWritesLinesAsTheGameDoes(t *testing.T) {
	at := time.Date(2026, 12, 1, 23, 36, 54, 0, time.UTC)

	t.Run("cr_lf", func(t *testing.T) {
		f := New(t)
		f.Journal("Journal.2026-12-01T233654.01.log", Fileheader{}.Line(), Commander{}.Line())
		data := read(t, f, "Journal.2026-12-01T233654.01.log")
		if got := bytes.Count(data, []byte("\r\n")); got != 2 {
			t.Errorf("the file holds %d CR LF, want 2", got)
		}
		if got := bytes.Count(data, []byte("\n")); got != 2 {
			t.Errorf("the file holds %d LF, want 2, each after a CR", got)
		}
		if !bytes.HasSuffix(data, []byte("}\r\n")) {
			t.Errorf("the file does not end in }\\r\\n")
		}
	})

	t.Run("new_name_format", func(t *testing.T) {
		if got, want := Name(at, 1), "Journal.2026-12-01T233654.01.log"; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
		if got, want := Name(at, 12), "Journal.2026-12-01T233654.12.log"; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
	})

	t.Run("old_name_format", func(t *testing.T) {
		if got, want := OldName(at, 1), "Journal.261201233654.01.log"; got != want {
			t.Errorf("OldName = %q, want %q", got, want)
		}
	})

	t.Run("held_open", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		if data := read(t, f, file.Name()); len(data) != 0 {
			t.Fatalf("a started file holds %d bytes, want 0", len(data))
		}
		file.Line(Fileheader{}.Line())
		if data := read(t, f, file.Name()); !bytes.HasSuffix(data, []byte("\r\n")) {
			t.Errorf("a line written to a held file cannot be read back while it is held")
		}
		if file.w == nil {
			t.Errorf("the file is not held open after a write")
		}
		file.Close()
		if file.w != nil {
			t.Errorf("the file is still held open after Close")
		}
		file.Close() // a second Close does nothing
	})

	t.Run("byte_order_mark", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		file.BOM()
		file.Line(Fileheader{}.Line())
		file.Close()
		data := read(t, f, file.Name())
		if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF, '{'}) {
			t.Errorf("the file starts %q, want the mark and then the line", data[:min(len(data), 4)])
		}
	})

	t.Run("split_line", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		line := Commander{}.Line()
		finish := file.SplitLine(line, 10)
		if got := string(read(t, f, file.Name())); got != line[:10] {
			t.Errorf("after the first write the file holds %q, want %q", got, line[:10])
		}
		finish()
		if got := string(read(t, f, file.Name())); got != line+"\r\n" {
			t.Errorf("after the second write the file holds %q, want the line and CR LF", got)
		}
	})

	t.Run("not_json", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		file.NotJSON()
		file.Close()
		data := read(t, f, file.Name())
		if json.Valid(bytes.TrimSuffix(data, []byte("\r\n"))) {
			t.Errorf("the line written as not JSON is valid JSON")
		}
	})

	t.Run("builders", func(t *testing.T) {
		for name, line := range map[string]string{
			"Fileheader": Fileheader{}.Line(),
			"Commander":  Commander{}.Line(),
		} {
			keys := keysOf(t, line)
			if len(keys) < 2 || keys[0] != "timestamp" || keys[1] != "event" {
				t.Errorf("%s: keys %v, want timestamp and event first", name, keys)
			}
			for _, kv := range Unread {
				if !strings.Contains(line, `"`+kv.Key+`":`) {
					t.Errorf("%s: the unread key %s is missing", name, kv.Key)
				}
			}
			if !strings.Contains(line, `"event":"`+name+`"`) {
				t.Errorf("%s: the line does not name its event: %s", name, line)
			}
		}
		line := Commander{}.Line()
		for _, want := range []string{`"timestamp":"2026-12-01T12:00:00Z"`, `"FID":"F0000001"`, `"Name":"Test Pilot"`} {
			if !strings.Contains(line, want) {
				t.Errorf("the default Commander line lacks %s: %s", want, line)
			}
		}
		line = Commander{At: at, Name: "Made Up", Omit: []string{"FID"}}.Line()
		if strings.Contains(line, "FID") || !strings.Contains(line, `"Name":"Made Up"`) || !strings.Contains(line, `"2026-12-01T23:36:54Z"`) {
			t.Errorf("the Commander line ignores its values: %s", line)
		}
		line = Fileheader{Part: 3, GameVersion: "4.0.0.1"}.Line()
		if !strings.Contains(line, `"part":3`) || !strings.Contains(line, `"gameversion":"4.0.0.1"`) {
			t.Errorf("the Fileheader line ignores its values: %s", line)
		}
	})
}

// read returns the whole of a file of the folder, while any writer holds it.
func read(t *testing.T, f *Folder, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(f.Path(name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return data
}

// keysOf returns the top-level keys of a line in their order, and fails the
// test when the line is not one JSON object.
func keysOf(t *testing.T, line string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(line))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("the line is not a JSON object: %s", line)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("the line is not JSON: %v: %s", err, line)
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatalf("the line is not JSON: %v: %s", err, line)
		}
	}
	return keys
}
