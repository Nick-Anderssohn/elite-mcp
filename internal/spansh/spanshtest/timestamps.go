package spanshtest

import (
	"regexp"
	"strings"
	"time"
)

// TimestampPlaceholder stands for every timestamp value in a request body
// when it is compared with its golden file. A golden file may hold real
// timestamps or this placeholder; both compare the same.
const TimestampPlaceholder = "<timestamp>"

// timestampPattern is the shape of a timestamp value: RFC 3339, with an
// optional fraction of a second, in UTC or with an offset. Spansh writes
// every timestamp as 2006-01-02T15:04:05Z.
var timestampPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$`)

// parseTimestamp reports whether s, the whole content of a JSON string, is a
// timestamp value, and returns its time if so. A string that only contains a
// timestamp is not one.
func parseTimestamp(s string) (time.Time, bool) {
	if !timestampPattern.MatchString(s) {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// rewriteTimestamps returns a copy of the JSON document doc in which every
// string value that is a timestamp is replaced by what f returns for it. f
// gets the time and the string as written, and must return text that needs
// no JSON escaping. Object keys, and every byte outside the replaced
// strings, are copied unchanged, so ids and numbers keep their exact text.
func rewriteTimestamps(doc []byte, f func(t time.Time, raw string) string) []byte {
	out := make([]byte, 0, len(doc))
	for i := 0; i < len(doc); {
		if doc[i] != '"' {
			out = append(out, doc[i])
			i++
			continue
		}
		end := stringEnd(doc, i)
		if end < 0 {
			// Not valid JSON; keep the rest as it is.
			return append(out, doc[i:]...)
		}
		raw := string(doc[i+1 : end-1])
		if t, ok := parseTimestamp(raw); ok && !isKey(doc, end) {
			out = append(out, '"')
			out = append(out, f(t, raw)...)
			out = append(out, '"')
		} else {
			out = append(out, doc[i:end]...)
		}
		i = end
	}
	return out
}

// stringEnd returns the index just past the closing quote of the JSON string
// that opens at doc[start], or -1 when it is not closed.
func stringEnd(doc []byte, start int) int {
	for j := start + 1; j < len(doc); j++ {
		switch doc[j] {
		case '\\':
			j++
		case '"':
			return j + 1
		}
	}
	return -1
}

// isKey reports whether the string that ends just before doc[end] is an
// object key, that is, whether a colon follows it.
func isKey(doc []byte, end int) bool {
	for j := end; j < len(doc); j++ {
		switch doc[j] {
		case ' ', '\t', '\n', '\r':
			continue
		case ':':
			return true
		default:
			return false
		}
	}
	return false
}

// formatLike writes t in the layout of raw: with a fraction of a second only
// when raw has one, and in t's own zone, which is the zone raw was written
// in.
func formatLike(t time.Time, raw string) string {
	if strings.Contains(raw, ".") {
		return t.Format(time.RFC3339Nano)
	}
	return t.Format(time.RFC3339)
}
