package journal

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestBatchNewestLine checks that a batch carries the time of the newest
// line read, decoded or not, so that an answer can say how old it is, and
// that keeping that time keeps nothing else of a line that has no decoder.
func TestBatchNewestLine(t *testing.T) {
	start := clock(2026, 12, 1, 18, 0)

	t.Run("from_an_undecoded_last_line", func(t *testing.T) {
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(start, 1))
		file.Line(header(start))
		file.Line(login(start.Add(time.Minute), "Test Pilot"))
		file.Line(`{ "timestamp":"2026-12-01T18:30:00Z", "event":"Music", "MusicTrack":"NoTrack" }`)
		b := one(t, open(f))
		if want := start.Add(30 * time.Minute); !b.Newest.Equal(want) {
			t.Errorf("Newest = %v, want the undecoded last line's %v", b.Newest, want)
		}
		if len(b.Events) != 1 || !b.Events[0].When().Equal(start.Add(time.Minute)) {
			t.Errorf("events = %+v, want only the login", b.Events)
		}
	})

	t.Run("the_newest_of_lines_out_of_order", func(t *testing.T) {
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(start, 1))
		file.Line(header(start))
		file.Line(`{ "timestamp":"2026-12-01T18:05:00Z", "event":"Music" }`)
		file.Line(`{ "timestamp":"2026-12-01T18:04:59Z", "event":"Music" }`)
		if b := one(t, open(f)); !b.Newest.Equal(start.Add(5 * time.Minute)) {
			t.Errorf("Newest = %v, want the newest time read", b.Newest)
		}
	})

	t.Run("a_time_after_the_name_adds_none", func(t *testing.T) {
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(start, 1))
		file.Line(header(start))
		file.Line(`{ "event":"Music", "timestamp":"2026-12-01T19:00:00Z" }`)
		file.NotJSON()
		if b := one(t, open(f)); !b.Newest.Equal(start) {
			t.Errorf("Newest = %v, want the header's %v", b.Newest, start)
		}
	})

	t.Run("each_call_has_its_own", func(t *testing.T) {
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(start, 1))
		file.Line(header(start))
		r := open(f)
		if b := one(t, r); !b.Newest.Equal(start) {
			t.Errorf("first call: Newest = %v, want %v", b.Newest, start)
		}
		file.Line(`{ "timestamp":"2026-12-01T18:10:00Z", "event":"ReceiveText", "From":"Made Up", "Message":"made up" }`)
		if b := one(t, r); !b.Newest.Equal(start.Add(10 * time.Minute)) {
			t.Errorf("second call: Newest = %v, want the new line's time", b.Newest)
		}
		if bs := newer(t, r); len(bs) != 0 {
			t.Errorf("a call with nothing new returned %d batches", len(bs))
		}
	})

	t.Run("an_empty_file_has_none", func(t *testing.T) {
		f := journaltest.New(t)
		f.Start(journaltest.Name(start, 1))
		if b := one(t, open(f)); !b.Newest.IsZero() {
			t.Errorf("Newest of an empty file = %v, want zero", b.Newest)
		}
	})

	t.Run("an_older_file_has_its_own", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(start, 1), header(start), `{ "timestamp":"2026-12-01T18:20:00Z", "event":"Music" }`)
		f.Journal(journaltest.Name(start.Add(time.Hour), 1), header(start.Add(time.Hour)))
		r := open(f)
		one(t, r)
		b, ok := older(t, r)
		if !ok || !b.Newest.Equal(start.Add(20*time.Minute)) {
			t.Errorf("the older file: ok=%v Newest=%v, want its last line's time", ok, b.Newest)
		}
	})

	t.Run("chat_text_never_reaches_a_batch", func(t *testing.T) {
		const marker = "made-up-chat-marker"
		f := journaltest.New(t)
		file := f.Start(journaltest.Name(start, 1))
		file.Line(header(start))
		file.Line(`{ "timestamp":"2026-12-01T18:01:00Z", "event":"ReceiveText", "From":"` + marker + `", "Message":"` + marker + `", "Channel":"local" }`)
		file.Line(`{ "timestamp":"2026-12-01T18:02:00Z", "event":"SendText", "To":"` + marker + `", "Message":"` + marker + `" }`)
		b := one(t, open(f))
		if strings.Contains(fmt.Sprintf("%#v", b), marker) {
			t.Errorf("a chat line's text reached the batch: %#v", b)
		}
		if !b.Newest.Equal(start.Add(2*time.Minute)) || len(b.Events) != 0 || b.Dropped != 0 {
			t.Errorf("batch: Newest=%v events=%d dropped=%d, want the chat line's time, no event, none dropped", b.Newest, len(b.Events), b.Dropped)
		}
	})
}
