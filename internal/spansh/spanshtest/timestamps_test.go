package spanshtest

import (
	"testing"
	"time"
)

func TestParseTimestamp(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"2026-12-04T15:08:17Z", true},
		{"2026-12-04T15:08:17.25Z", true},
		{"2026-12-04T15:08:17+02:00", true},
		{"2026-12-04T15:08:17-05:30", true},
		{"2026-12-04 15:08:17Z", false},    // a space, not a T
		{"2026-12-04T15:08:17", false},     // no zone
		{"2026-12-04", false},              // a date alone
		{"2026-13-04T15:08:17Z", false},    // the right shape, not a real time
		{" 2026-12-04T15:08:17Z", false},   // more than a timestamp
		{"at 2026-12-04T15:08:17Z", false}, // more than a timestamp
		{"Sol", false},
		{"", false},
	}
	for _, c := range cases {
		if _, got := parseTimestamp(c.in); got != c.want {
			t.Errorf("parseTimestamp(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestRewriteTimestamps(t *testing.T) {
	mark := func(_ time.Time, raw string) string { return "<" + raw + ">" }
	cases := []struct {
		name, in, want string
	}{
		{"a value", `{"a":"2026-12-04T15:08:17Z"}`, `{"a":"<2026-12-04T15:08:17Z>"}`},
		{"values in a list", `["2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"]`, `["<2026-01-01T00:00:00Z>", "<2026-01-02T00:00:00Z>"]`},
		{"a key is kept", `{"2026-12-04T15:08:17Z" : 1}`, `{"2026-12-04T15:08:17Z" : 1}`},
		{"a key and its value", `{"2026-12-04T15:08:17Z":"2026-12-04T15:08:17Z"}`, `{"2026-12-04T15:08:17Z":"<2026-12-04T15:08:17Z>"}`},
		{"a longer string is kept", `{"a":"x 2026-12-04T15:08:17Z"}`, `{"a":"x 2026-12-04T15:08:17Z"}`},
		{"escaped quotes", `{"a":"say \"2026-12-04T15:08:17Z\"","b":"2026-12-04T15:08:17Z"}`, `{"a":"say \"2026-12-04T15:08:17Z\"","b":"<2026-12-04T15:08:17Z>"}`},
		{"an escaped backslash ends a string", `{"a":"\\","b":"2026-12-04T15:08:17Z"}`, `{"a":"\\","b":"<2026-12-04T15:08:17Z>"}`},
		{"numbers keep their text", `{"id":9007199254740993,"d":1.50,"t":"2026-12-04T15:08:17Z"}`, `{"id":9007199254740993,"d":1.50,"t":"<2026-12-04T15:08:17Z>"}`},
		{"a top-level string", `"2026-12-04T15:08:17Z"`, `"<2026-12-04T15:08:17Z>"`},
		{"an unclosed string", `{"a":"2026-12-04T15:08:17Z`, `{"a":"2026-12-04T15:08:17Z`},
		{"nothing to change", `{"a":[1,true,null,"b"]}`, `{"a":[1,true,null,"b"]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := string(rewriteTimestamps([]byte(c.in), mark)); got != c.want {
				t.Errorf("rewriteTimestamps(%s)\n got  %s\n want %s", c.in, got, c.want)
			}
		})
	}
}

func TestFormatLike(t *testing.T) {
	cases := []struct {
		raw   string
		shift time.Duration
		want  string
	}{
		{"2026-12-04T15:08:17Z", time.Hour, "2026-12-04T16:08:17Z"},
		{"2026-12-04T15:08:17Z", 1500 * time.Millisecond, "2026-12-04T15:08:18Z"}, // rounded down
		{"2026-12-04T15:08:17.5Z", time.Second, "2026-12-04T15:08:18.5Z"},
		{"2026-12-04T15:08:17+02:00", time.Hour, "2026-12-04T16:08:17+02:00"},
	}
	for _, c := range cases {
		ts, ok := parseTimestamp(c.raw)
		if !ok {
			t.Fatalf("parseTimestamp(%q) failed", c.raw)
		}
		if got := formatLike(ts.Add(c.shift), c.raw); got != c.want {
			t.Errorf("formatLike(%s + %v) = %s, want %s", c.raw, c.shift, got, c.want)
		}
	}
}
