package spanshtest

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// set is a small valid set; each case of TestReadSetRejects breaks one thing.
func set(manifest string) fstest.MapFS {
	return fstest.MapFS{
		ManifestName:    {Data: []byte(manifest)},
		"req.json":      {Data: []byte(`{"a":1}`)},
		"resp.json":     {Data: []byte(`{"ok":true}`)},
		"not-json.json": {Data: []byte(`{"a":`)},
		"form.json":     {Data: []byte(`{"b":"x y","a":"1"}`)},
	}
}

func TestReadSet(t *testing.T) {
	fsys := set(`{
		"recorded_at": "2026-12-04T21:10:00Z",
		"note": "made up",
		"routes": [
			{"method": "post", "path": "/s", "body": "req.json", "note": "lower-case method",
			 "answers": [{"status": 500}, {"file": "resp.json"}]},
			{"method": "GET", "path": "/l", "query": "b=2&a=1", "answers": [{"file": "resp.json"}]}
		]
	}`)
	at, routes, err := readSet(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 12, 4, 21, 10, 0, 0, time.UTC); !at.Equal(want) {
		t.Errorf("recorded at %v, want %v", at, want)
	}
	if len(routes) != 2 {
		t.Fatalf("got %d routes, want 2", len(routes))
	}
	r := routes[0]
	if r.method != "POST" || r.golden != `{"a":1}` || len(r.status) != 2 {
		t.Errorf("first route = %+v", r)
	}
	if s, b := r.next(); s != 500 || b != nil {
		t.Errorf("first answer %d %q, want 500 with no body", s, b)
	}
	for range 2 {
		if s, b := r.next(); s != 200 || string(b) != `{"ok":true}` {
			t.Errorf("later answer %d %q, want 200 and the file", s, b)
		}
	}
	if q := routes[1].query; q != "a=1&b=2" {
		t.Errorf("query = %q, want it sorted to a=1&b=2", q)
	}
}

func TestReadSetRejects(t *testing.T) {
	const at = `"recorded_at": "2026-12-04T21:10:00Z"`
	cases := []struct {
		name     string
		manifest string
		want     string
	}{
		{"not JSON", `{`, ManifestName},
		{"an unknown field", `{` + at + `, "routes": [], "extra": 1}`, "unknown field"},
		{"no recording time", `{"routes": [{"method": "GET", "path": "/a", "answers": [{}]}]}`, "recorded_at is missing"},
		{"a bad recording time", `{"recorded_at": "yesterday", "routes": []}`, ManifestName},
		{"no routes", `{` + at + `, "routes": []}`, "no routes"},
		{"no method", `{` + at + `, "routes": [{"path": "/a", "answers": [{}]}]}`, "method is missing"},
		{"a path without a slash", `{` + at + `, "routes": [{"method": "GET", "path": "a", "answers": [{}]}]}`, "must start with a slash"},
		{"a query in the path", `{` + at + `, "routes": [{"method": "GET", "path": "/a?q=1", "answers": [{}]}]}`, "hold no query"},
		{"a bad query", `{` + at + `, "routes": [{"method": "GET", "path": "/a", "query": "q=%zz", "answers": [{}]}]}`, "query"},
		{"a missing golden", `{` + at + `, "routes": [{"method": "POST", "path": "/a", "body": "nope.json", "answers": [{}]}]}`, "nope.json"},
		{"a golden that is not JSON", `{` + at + `, "routes": [{"method": "POST", "path": "/a", "body": "not-json.json", "answers": [{}]}]}`, "not valid JSON"},
		{"a golden form that is missing", `{` + at + `, "routes": [{"method": "POST", "path": "/a", "form": "nope.json", "answers": [{}]}]}`, "nope.json"},
		{"a golden form whose values are no strings", `{` + at + `, "routes": [{"method": "POST", "path": "/a", "form": "req.json", "answers": [{}]}]}`, "not a JSON object of strings"},
		{"a golden body and a golden form", `{` + at + `, "routes": [{"method": "POST", "path": "/a", "body": "req.json", "form": "form.json", "answers": [{}]}]}`, "both"},
		{"no answers", `{` + at + `, "routes": [{"method": "GET", "path": "/a", "answers": []}]}`, "no answers"},
		{"a status too low", `{` + at + `, "routes": [{"method": "GET", "path": "/a", "answers": [{"status": 101}]}]}`, "status 101"},
		{"a status too high", `{` + at + `, "routes": [{"method": "GET", "path": "/a", "answers": [{"status": 600}]}]}`, "status 600"},
		{"a missing answer file", `{` + at + `, "routes": [{"method": "GET", "path": "/a", "answers": [{"file": "gone.json"}]}]}`, "gone.json"},
		{"two routes for the same requests", `{` + at + `, "routes": [
			{"method": "GET", "path": "/a", "query": "x=1&y=2", "answers": [{}]},
			{"method": "get", "path": "/a", "query": "y=2&x=1", "answers": [{"status": 500}]}]}`, "same requests as route 0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := readSet(set(c.manifest))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("readSet = %v, want an error mentioning %q", err, c.want)
			}
		})
	}

	t.Run("no manifest", func(t *testing.T) {
		if _, _, err := readSet(fstest.MapFS{}); err == nil {
			t.Error("readSet of an empty set succeeded")
		}
	})
}

func TestCanonicalBody(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		same bool
	}{
		{"whitespace", `{"a": [1, 2]}`, "{\n  \"a\":[1,2]\n}", true},
		{"key order", `{"a":1,"b":2}`, `{"b":2,"a":1}`, true},
		{"timestamps", `{"t":["2026-01-01T00:00:00Z"]}`, `{"t":["1999-05-05T05:05:05+01:00"]}`, true},
		{"a timestamp and the placeholder", `{"t":"2026-01-01T00:00:00Z"}`, `{"t":"` + TimestampPlaceholder + `"}`, true},
		{"an empty body and spaces", ``, " \n", true},
		{"numbers as written", `{"n":200}`, `{"n":200.0}`, false},
		{"list order", `[1,2]`, `[2,1]`, false},
		{"a value", `{"a":"Raw"}`, `{"a":"Encoded"}`, false},
		{"a timestamp key", `{"2026-01-01T00:00:00Z":1}`, `{"2027-01-01T00:00:00Z":1}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, err := canonicalBody([]byte(c.a))
			if err != nil {
				t.Fatal(err)
			}
			b, err := canonicalBody([]byte(c.b))
			if err != nil {
				t.Fatal(err)
			}
			if (a == b) != c.same {
				t.Errorf("canonical forms %s and %s; want same = %v", a, b, c.same)
			}
		})
	}
	if _, err := canonicalBody([]byte(`{"a":`)); err == nil {
		t.Error("canonicalBody accepted a body that is not JSON")
	}
	if got, _ := canonicalBody([]byte(`{"s":"<&>"}`)); got != `{"s":"<&>"}` {
		t.Errorf("canonicalBody escaped HTML: %s", got)
	}
}
