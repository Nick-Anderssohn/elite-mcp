package spanshtest_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

const (
	searchPath = "/api/stations/search"
	systemPath = "/api/search/systems"
	typesPath  = "/api/stations/field_values/type"
)

// recordedAt is the recording time stated in testdata/basic/replay.json.
var recordedAt = time.Date(2025, 12, 4, 12, 0, 0, 0, time.UTC)

// year is how far the tests move a recording back.
const year = 365 * 24 * time.Hour

// basic is the hand-made set the tests serve.
func basic() fs.FS { return os.DirFS("testdata/basic") }

// file reads a file of the basic set.
func file(t *testing.T, name string) []byte {
	t.Helper()
	data, err := fs.ReadFile(basic(), name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// recordingTB stands in for a test so that a test can check the failures
// the server reports. Errorf is recorded; Fatalf panics with a fatal value,
// which catchFatal recovers. Everything else goes to the real test.
type recordingTB struct {
	testing.TB
	mu   sync.Mutex
	errs []string
}

// fatal is what recordingTB.Fatalf panics with.
type fatal string

func (r *recordingTB) Helper() {}

func (r *recordingTB) Errorf(format string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

func (r *recordingTB) Fatalf(format string, args ...any) {
	panic(fatal(fmt.Sprintf(format, args...)))
}

func (r *recordingTB) failures() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.errs...)
}

// catchFatal runs f and returns the message of the Fatalf it called, or ""
// when it called none.
func catchFatal(f func()) (msg string) {
	defer func() {
		if v := recover(); v != nil {
			m, ok := v.(fatal)
			if !ok {
				panic(v)
			}
			msg = string(m)
		}
	}()
	f()
	return ""
}

// do sends one request and returns the status and body of the answer.
func do(t *testing.T, srv *spanshtest.Server, method, target string, body []byte) (int, []byte) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, srv.URL()+target, rd)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, got
}

// searchBody is the golden search body with its two timestamps swapped for
// from and to, and the distance limit for maxLY.
func searchBody(t *testing.T, from, to string, maxLY int) []byte {
	t.Helper()
	b := string(file(t, "requests/search.json"))
	b = strings.Replace(b, "2025-11-27T12:00:00Z", from, 1)
	b = strings.Replace(b, "2025-12-04T12:00:00Z", to, 1)
	b = strings.Replace(b, `"max": 200`, fmt.Sprintf(`"max": %d`, maxLY), 1)
	return []byte(b)
}

// station is the part of the recorded search response the tests read.
type station struct {
	MarketID        json.Number `json:"market_id"`
	Note            string      `json:"note"`
	UpdatedAt       string      `json:"updated_at"`
	MarketUpdatedAt string      `json:"market_updated_at"`
}

func decodeStation(t *testing.T, body []byte) station {
	t.Helper()
	var page struct{ Results []station }
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&page); err != nil {
		t.Fatalf("decoding %s: %v", body, err)
	}
	if len(page.Results) != 1 {
		t.Fatalf("got %d results, want 1", len(page.Results))
	}
	return page.Results[0]
}

func TestReplayRejectsUnexpectedBody(t *testing.T) {
	golden := file(t, "requests/search.json")
	cases := []struct {
		name   string
		method string
		target string
		body   []byte
		want   []string // in the failure
	}{
		{
			name:   "a filter value differs",
			method: http.MethodPost, target: searchPath,
			body: bytes.Replace(golden, []byte(`"max": 200`), []byte(`"max": 150`), 1),
			want: []string{"differs from every golden file", `"max":150`, `"max":200`, "requests/search.json", "requests/refused.json"},
		},
		{
			name:   "a filter is missing",
			method: http.MethodPost, target: searchPath,
			body: []byte(`{"filters":{},"sort":[],"size":5,"page":0,"reference_system":"Sol"}`),
			want: []string{"differs from every golden file", `"filters":{}`},
		},
		{
			name:   "the body is not JSON",
			method: http.MethodPost, target: searchPath,
			body: []byte(`{"filters":`),
			want: []string{"not valid JSON"},
		},
		{
			name:   "a body where the golden has none",
			method: http.MethodGet, target: typesPath,
			body: []byte(`{"x":1}`),
			want: []string{"differs from every golden file", "(no body)"},
		},
		{
			name:   "no route for the path",
			method: http.MethodPost, target: "/api/bodies/search",
			body: golden,
			want: []string{"no recorded answer for POST /api/bodies/search"},
		},
		{
			name:   "no route for the method",
			method: http.MethodGet, target: searchPath,
			want: []string{"no recorded answer for GET " + searchPath},
		},
		{
			name:   "no route for the query",
			method: http.MethodGet, target: systemPath + "?q=Lave",
			want: []string{"no recorded answer for GET " + systemPath + "?q=Lave"},
		},
		{
			name:   "a query where the route has none",
			method: http.MethodGet, target: typesPath + "?q=x",
			want: []string{"no recorded answer"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := &recordingTB{TB: t}
			srv := spanshtest.New(rec, basic(), spanshtest.Options{})
			status, body := do(t, srv, c.method, c.target, c.body)
			if status != http.StatusNotFound || len(body) != 0 {
				t.Errorf("answered %d %q, want 404 with no body", status, body)
			}
			fails := rec.failures()
			if len(fails) != 1 {
				t.Fatalf("the server reported %d failures, want 1: %q", len(fails), fails)
			}
			for _, w := range c.want {
				if !strings.Contains(fails[0], w) {
					t.Errorf("the failure does not mention %q:\n%s", w, fails[0])
				}
			}
		})
	}

	t.Run("the golden body itself is served", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		if status, _ := do(t, srv, http.MethodPost, searchPath, golden); status != http.StatusOK {
			t.Errorf("answered %d, want 200", status)
		}
	})
}

func TestReplayIgnoresTimestampValues(t *testing.T) {
	t.Run("other timestamps match", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		body := searchBody(t, "2026-11-01T08:15:00Z", "2026-11-08T08:15:00Z", 200)
		status, got := do(t, srv, http.MethodPost, searchPath, body)
		if status != http.StatusOK || !bytes.Equal(got, file(t, "responses/search.json")) {
			t.Errorf("answered %d %s, want 200 and the recorded response", status, got)
		}
	})
	t.Run("the placeholder matches", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		ph := spanshtest.TimestampPlaceholder
		body := searchBody(t, ph, ph, 200)
		if status, _ := do(t, srv, http.MethodPost, searchPath, body); status != http.StatusOK {
			t.Errorf("answered %d, want 200", status)
		}
	})
	t.Run("whitespace and key order do not count", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		body := []byte(`{"reference_system":"Sol","page":0,"size":5,"sort":[{"distance":{"direction":"asc"}}],` +
			`"filters":{"distance":{"max":200,"min":0},"market_updated_at":{"value":["2020-01-01T00:00:00Z","2020-01-02T00:00:00Z"],"comparison":"<=>"},"material_trader":{"value":["Raw"]}}}`)
		if status, _ := do(t, srv, http.MethodPost, searchPath, body); status != http.StatusOK {
			t.Errorf("answered %d, want 200", status)
		}
	})
	t.Run("a timestamp still differs from another value", func(t *testing.T) {
		rec := &recordingTB{TB: t}
		srv := spanshtest.New(rec, basic(), spanshtest.Options{})
		body := bytes.Replace(file(t, "requests/search.json"), []byte(`"Sol"`), []byte(`"2025-12-04T12:00:00Z"`), 1)
		if status, _ := do(t, srv, http.MethodPost, searchPath, body); status != http.StatusNotFound {
			t.Errorf("answered %d, want 404", status)
		}
		if len(rec.failures()) != 1 {
			t.Errorf("the server reported %q, want one failure", rec.failures())
		}
	})
	t.Run("a time in a longer string still counts", func(t *testing.T) {
		rec := &recordingTB{TB: t}
		srv := spanshtest.New(rec, basic(), spanshtest.Options{})
		body := searchBody(t, "from 2025-11-27T12:00:00Z", "2025-12-04T12:00:00Z", 200)
		if status, _ := do(t, srv, http.MethodPost, searchPath, body); status != http.StatusNotFound {
			t.Errorf("answered %d, want 404", status)
		}
		if len(rec.failures()) != 1 {
			t.Errorf("the server reported %q, want one failure", rec.failures())
		}
	})
}

func TestReplayRebasesResponseTimes(t *testing.T) {
	// The set states it was recorded at recordedAt; the clock reads a year
	// later. The recorded row was updated two hours before the recording.
	now := recordedAt.Add(year)
	srv := spanshtest.New(t, basic(), spanshtest.Options{
		Mode: spanshtest.Rebased,
		Now:  func() time.Time { return now },
	})
	if got := srv.RecordedAt(); !got.Equal(recordedAt) {
		t.Errorf("RecordedAt() = %v, want %v", got, recordedAt)
	}
	status, body := do(t, srv, http.MethodPost, searchPath, file(t, "requests/search.json"))
	if status != http.StatusOK {
		t.Fatalf("answered %d, want 200", status)
	}

	st := decodeStation(t, body)
	if want := now.Add(-2 * time.Hour).Format(time.RFC3339); st.UpdatedAt != want {
		t.Errorf("updated_at = %s, want %s: two hours before now", st.UpdatedAt, want)
	}
	if want := "2026-12-04T09:30:00.5Z"; st.MarketUpdatedAt != want {
		t.Errorf("market_updated_at = %s, want %s, keeping its fraction", st.MarketUpdatedAt, want)
	}

	// Only the two timestamp values change: the id keeps its exact text,
	// and a time inside a longer string is not a timestamp value.
	want := string(file(t, "responses/search.json"))
	want = strings.Replace(want, `"2025-12-04T10:00:00Z"`, `"2026-12-04T10:00:00Z"`, 1)
	want = strings.Replace(want, `"2025-12-04T09:30:00.5Z"`, `"2026-12-04T09:30:00.5Z"`, 1)
	if string(body) != want {
		t.Errorf("served\n%s\nwant\n%s", body, want)
	}

	// The clock is read at each request.
	now = now.Add(time.Hour)
	_, body = do(t, srv, http.MethodPost, searchPath, file(t, "requests/search.json"))
	if got, want := decodeStation(t, body).UpdatedAt, "2026-12-04T11:00:00Z"; got != want {
		t.Errorf("an hour later, updated_at = %s, want %s", got, want)
	}

	t.Run("on the real clock", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{Mode: spanshtest.Rebased})
		before := time.Now()
		_, body := do(t, srv, http.MethodPost, searchPath, file(t, "requests/search.json"))
		after := time.Now()
		got, err := time.Parse(time.RFC3339, decodeStation(t, body).UpdatedAt)
		if err != nil {
			t.Fatal(err)
		}
		// Served to the whole second, rounded down.
		lo := before.Add(-2 * time.Hour).Truncate(time.Second)
		hi := after.Add(-2 * time.Hour)
		if got.Before(lo) || got.After(hi) {
			t.Errorf("updated_at = %v, want two hours before now, between %v and %v", got, lo, hi)
		}
	})
}

func TestReplayServesAsRecorded(t *testing.T) {
	srv := spanshtest.New(t, basic(), spanshtest.Options{})
	if got := srv.RecordedAt(); !got.Equal(recordedAt) {
		t.Errorf("RecordedAt() = %v, want %v", got, recordedAt)
	}
	for _, c := range []struct{ method, target, request, response string }{
		{http.MethodPost, searchPath, "requests/search.json", "responses/search.json"},
		{http.MethodGet, systemPath + "?q=Sol", "", "responses/systems.json"},
	} {
		var body []byte
		if c.request != "" {
			body = file(t, c.request)
		}
		status, got := do(t, srv, c.method, c.target, body)
		if want := file(t, c.response); status != http.StatusOK || !bytes.Equal(got, want) {
			t.Errorf("%s %s answered %d\n%s\nwant 200 and the file unchanged\n%s", c.method, c.target, status, got, want)
		}
	}
}

func TestReplayAsIfRecordedEarlier(t *testing.T) {
	request := file(t, "requests/search.json")

	t.Run("re-based, the same times as the set itself", func(t *testing.T) {
		now := recordedAt.Add(year)
		clock := func() time.Time { return now }
		plain := spanshtest.New(t, basic(), spanshtest.Options{Mode: spanshtest.Rebased, Now: clock})
		older := spanshtest.New(t, basic(), spanshtest.Options{Mode: spanshtest.Rebased, Now: clock, Earlier: year})
		if got, want := older.RecordedAt(), recordedAt.Add(-year); !got.Equal(want) {
			t.Errorf("RecordedAt() = %v, want %v", got, want)
		}
		_, a := do(t, plain, http.MethodPost, searchPath, request)
		_, b := do(t, older, http.MethodPost, searchPath, request)
		if !bytes.Equal(a, b) {
			t.Errorf("served as if a year older\n%s\nwant the same as the set itself\n%s", b, a)
		}
		if got := decodeStation(t, b).UpdatedAt; got != "2026-12-04T10:00:00Z" {
			t.Errorf("updated_at = %s, want 2026-12-04T10:00:00Z", got)
		}
	})

	t.Run("as recorded, every time moves back with the recording", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{Earlier: year})
		if got, want := srv.RecordedAt(), recordedAt.Add(-year); !got.Equal(want) {
			t.Errorf("RecordedAt() = %v, want %v", got, want)
		}
		_, body := do(t, srv, http.MethodPost, searchPath, request)
		st := decodeStation(t, body)
		if st.UpdatedAt != "2024-12-04T10:00:00Z" || st.MarketUpdatedAt != "2024-12-04T09:30:00.5Z" {
			t.Errorf("times %s and %s, want 2024-12-04T10:00:00Z and 2024-12-04T09:30:00.5Z", st.UpdatedAt, st.MarketUpdatedAt)
		}
		if st.MarketID != "9007199254740993" {
			t.Errorf("market_id = %s, want 9007199254740993 unchanged", st.MarketID)
		}
	})
}

func TestReplayServesStatusAndSequence(t *testing.T) {
	t.Run("a recorded non-200 status with its body", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		status, body := do(t, srv, http.MethodPost, searchPath, file(t, "requests/refused.json"))
		if want := file(t, "responses/refused.json"); status != http.StatusBadRequest || !bytes.Equal(body, want) {
			t.Errorf("answered %d %s, want 400 %s", status, body, want)
		}
	})

	t.Run("a series in order, then the last answer again", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		types := file(t, "responses/types.json")
		want := []struct {
			status int
			body   []byte
		}{
			{http.StatusServiceUnavailable, nil},
			{http.StatusServiceUnavailable, nil},
			{http.StatusOK, types},
			{http.StatusOK, types},
		}
		for i, w := range want {
			status, body := do(t, srv, http.MethodGet, typesPath, nil)
			if status != w.status || !bytes.Equal(body, w.body) {
				t.Errorf("request %d answered %d %q, want %d %q", i+1, status, body, w.status, w.body)
			}
		}
	})

	t.Run("a made-up answer added by Handle", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		srv.Handle(spanshtest.Route{
			Method: http.MethodGet, Path: systemPath, Query: "q=Lave",
			Answers: []spanshtest.Answer{{Status: http.StatusTooManyRequests}},
		})
		if status, body := do(t, srv, http.MethodGet, systemPath+"?q=Lave", nil); status != http.StatusTooManyRequests || len(body) != 0 {
			t.Errorf("answered %d %q, want 429 with no body", status, body)
		}
	})

	t.Run("Handle replaces a route and starts its series again", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		do(t, srv, http.MethodGet, typesPath, nil) // the first 503
		srv.Handle(spanshtest.Route{
			Method: http.MethodGet, Path: typesPath,
			Answers: []spanshtest.Answer{{Status: http.StatusBadGateway}, {File: "responses/types.json"}},
		})
		for i, want := range []int{http.StatusBadGateway, http.StatusOK, http.StatusOK} {
			if status, _ := do(t, srv, http.MethodGet, typesPath, nil); status != want {
				t.Errorf("request %d after Handle answered %d, want %d", i+1, status, want)
			}
		}
	})

	t.Run("a series for a path and body", func(t *testing.T) {
		srv := spanshtest.New(t, basic(), spanshtest.Options{})
		srv.Handle(spanshtest.Route{
			Method: http.MethodPost, Path: searchPath, Body: "requests/search.json",
			Answers: []spanshtest.Answer{{Status: http.StatusInternalServerError}, {File: "responses/search.json"}},
		})
		for i, want := range []int{http.StatusInternalServerError, http.StatusOK} {
			if status, _ := do(t, srv, http.MethodPost, searchPath, file(t, "requests/search.json")); status != want {
				t.Errorf("search %d answered %d, want %d", i+1, status, want)
			}
		}
		// The other body on the same path keeps its own answer.
		if status, _ := do(t, srv, http.MethodPost, searchPath, file(t, "requests/refused.json")); status != http.StatusBadRequest {
			t.Errorf("the refused search answered %d, want 400", status)
		}
	})
}

func TestReplayCountsRequests(t *testing.T) {
	rec := &recordingTB{TB: t}
	srv := spanshtest.New(rec, basic(), spanshtest.Options{})
	if srv.Requests() != 0 {
		t.Errorf("Requests() = %d before any request, want 0", srv.Requests())
	}
	do(t, srv, http.MethodGet, typesPath, nil)
	do(t, srv, http.MethodGet, typesPath, nil)
	do(t, srv, http.MethodGet, systemPath+"?q=Sol", nil)
	do(t, srv, http.MethodGet, systemPath+"?q=Nowhere", nil) // unmatched, still counted
	if got := srv.Requests(); got != 4 {
		t.Errorf("Requests() = %d, want 4", got)
	}
	for path, want := range map[string]int{typesPath: 2, systemPath: 2, searchPath: 0} {
		if got := srv.RequestsTo(path); got != want {
			t.Errorf("RequestsTo(%s) = %d, want %d", path, got, want)
		}
	}
	if len(rec.failures()) != 1 {
		t.Errorf("the server reported %q, want one failure for the unmatched request", rec.failures())
	}
}

func TestReplayKeepsUserAgents(t *testing.T) {
	srv := spanshtest.New(&recordingTB{TB: t}, basic(), spanshtest.Options{})
	if got := srv.UserAgents(); len(got) != 0 {
		t.Errorf("UserAgents() = %q before any request, want none", got)
	}
	// The last request matches no route, and its header is kept all the same.
	want := []string{"first/1", "second/2", "third/3"}
	for i, target := range []string{typesPath, typesPath, systemPath + "?q=Nowhere"} {
		req, err := http.NewRequest(http.MethodGet, srv.URL()+target, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("User-Agent", want[i])
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	if got := srv.UserAgents(); !slices.Equal(got, want) {
		t.Errorf("UserAgents() = %q, want %q", got, want)
	}
}

func TestReplayConcurrentRequests(t *testing.T) {
	srv := spanshtest.New(t, basic(), spanshtest.Options{})
	const n = 8
	var wg sync.WaitGroup
	statuses := make([]int, n)
	for i := range n {
		wg.Go(func() {
			resp, err := http.Get(srv.URL() + typesPath)
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
			statuses[i] = resp.StatusCode
		})
	}
	wg.Wait()
	counts := map[int]int{}
	for _, s := range statuses {
		counts[s]++
	}
	if counts[http.StatusServiceUnavailable] != 2 || counts[http.StatusOK] != n-2 {
		t.Errorf("statuses %v, want exactly two 503s and the rest 200", statuses)
	}
	if srv.Requests() != n {
		t.Errorf("Requests() = %d, want %d", srv.Requests(), n)
	}
}

func TestReplayClose(t *testing.T) {
	srv := spanshtest.New(t, basic(), spanshtest.Options{})
	url := srv.URL()
	srv.Close()
	srv.Close() // a second Close, and the one at cleanup, are harmless
	if resp, err := http.Get(url + typesPath); err == nil {
		resp.Body.Close()
		t.Errorf("a request after Close answered %d, want a network error", resp.StatusCode)
	}
}

func TestNewRejectsBadOptions(t *testing.T) {
	cases := []struct {
		name string
		fsys fs.FS
		opts spanshtest.Options
		want string
	}{
		{"unknown mode", basic(), spanshtest.Options{Mode: spanshtest.Mode(7)}, "unknown mode 7"},
		{"negative Earlier", basic(), spanshtest.Options{Earlier: -time.Hour}, "may not be negative"},
		{"no set", os.DirFS("testdata/missing"), spanshtest.Options{}, "reading the set"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := &recordingTB{TB: t}
			msg := catchFatal(func() { spanshtest.New(rec, c.fsys, c.opts) })
			if !strings.Contains(msg, c.want) {
				t.Errorf("New failed with %q, want it to mention %q", msg, c.want)
			}
		})
	}
}

func TestHandleRejectsBadRoute(t *testing.T) {
	rec := &recordingTB{TB: t}
	srv := spanshtest.New(rec, basic(), spanshtest.Options{})
	msg := catchFatal(func() {
		srv.Handle(spanshtest.Route{Method: http.MethodGet, Path: typesPath, Answers: []spanshtest.Answer{{File: "responses/nope.json"}}})
	})
	if !strings.Contains(msg, "responses/nope.json") {
		t.Errorf("Handle failed with %q, want it to name the missing file", msg)
	}
}
