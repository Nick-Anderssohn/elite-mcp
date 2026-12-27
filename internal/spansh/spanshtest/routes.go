package spanshtest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ManifestName is the file, at the root of a set, that says when the set was
// recorded and which answer goes with which request.
const ManifestName = "replay.json"

// Route says which requests it answers and how.
//
// A request matches a route when its method, path and query equal the
// route's and its body equals the route's golden file, once both have had
// their timestamp values replaced by TimestampPlaceholder. Bodies are
// compared as JSON values: whitespace and key order do not count, and
// numbers are compared as written. A route without a golden file matches
// only a request with an empty body.
//
// A request sent as a form, by its Content-Type, matches only a route whose
// golden file is a Form, and such a route no other request. The two hold the
// same fields with the same text, none more and none less; their order does
// not count, and no timestamp is replaced.
type Route struct {
	Method string `json:"method"`          // GET or POST
	Path   string `json:"path"`            // starts with a slash; no query
	Query  string `json:"query,omitempty"` // as in a URL, without "?"; order does not count
	Body   string `json:"body,omitempty"`  // the golden request body, a file in the set
	Form   string `json:"form,omitempty"`  // in place of Body, the golden form: a file with one JSON object, a string for each field
	Note   string `json:"note,omitempty"`  // for the reader, such as how a file was edited

	// Answers are served one per matching request, in order. Once the last
	// one has been served it is served again for every later request, so a
	// route with one answer always gives that answer.
	Answers []Answer `json:"answers"`
}

// Answer is one response.
type Answer struct {
	Status int    `json:"status,omitempty"` // 0 means 200
	File   string `json:"file,omitempty"`   // the body, a file in the set; empty sends none
}

// manifest is the content of ManifestName.
type manifest struct {
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note,omitempty"` // for the reader
	Routes     []Route   `json:"routes"`
}

// route is a Route read and checked, with its files loaded.
type route struct {
	method string
	path   string
	query  string   // canonical: url.Values.Encode of the parsed query
	golden string   // the canonical golden body; empty when the route has none
	file   string   // the golden file's name, for messages
	status []int    // one per answer
	bodies [][]byte // one per answer; nil when the answer has no body
	served int      // how many requests this route has answered
}

// key identifies the requests a route answers.
func (r *route) key() string {
	return r.method + " " + r.path + "?" + r.query + "\n" + r.golden
}

// next returns the answer for the next matching request and counts it.
func (r *route) next() (int, []byte) {
	i := min(r.served, len(r.status)-1)
	r.served++
	return r.status[i], r.bodies[i]
}

// readSet reads a set's manifest and every file it names.
func readSet(fsys fs.FS) (time.Time, []*route, error) {
	data, err := fs.ReadFile(fsys, ManifestName)
	if err != nil {
		return time.Time{}, nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m manifest
	if err := dec.Decode(&m); err != nil {
		return time.Time{}, nil, fmt.Errorf("%s: %w", ManifestName, err)
	}
	if m.RecordedAt.IsZero() {
		return time.Time{}, nil, fmt.Errorf("%s: recorded_at is missing", ManifestName)
	}
	if len(m.Routes) == 0 {
		return time.Time{}, nil, fmt.Errorf("%s: no routes", ManifestName)
	}
	routes := make([]*route, 0, len(m.Routes))
	seen := make(map[string]int)
	for i, r := range m.Routes {
		rt, err := compileRoute(fsys, r)
		if err != nil {
			return time.Time{}, nil, fmt.Errorf("%s: route %d: %w", ManifestName, i, err)
		}
		if j, dup := seen[rt.key()]; dup {
			return time.Time{}, nil, fmt.Errorf("%s: route %d answers the same requests as route %d", ManifestName, i, j)
		}
		seen[rt.key()] = i
		routes = append(routes, rt)
	}
	return m.RecordedAt, routes, nil
}

// compileRoute checks r and loads the files it names from fsys.
func compileRoute(fsys fs.FS, r Route) (*route, error) {
	rt := &route{method: strings.ToUpper(r.Method), path: r.Path, file: r.Body}
	if rt.method == "" {
		return nil, errors.New("method is missing")
	}
	if !strings.HasPrefix(r.Path, "/") || strings.ContainsAny(r.Path, "?#") {
		return nil, fmt.Errorf("path %q must start with a slash and hold no query", r.Path)
	}
	q, err := canonicalQuery(r.Query)
	if err != nil {
		return nil, fmt.Errorf("query %q: %w", r.Query, err)
	}
	rt.query = q
	switch {
	case r.Body != "" && r.Form != "":
		return nil, errors.New("both a golden body and a golden form")
	case r.Form != "":
		rt.file = r.Form
		data, err := fs.ReadFile(fsys, r.Form)
		if err != nil {
			return nil, err
		}
		if rt.golden, err = goldenForm(data); err != nil {
			return nil, fmt.Errorf("golden form %s: %w", r.Form, err)
		}
	case r.Body != "":
		data, err := fs.ReadFile(fsys, r.Body)
		if err != nil {
			return nil, err
		}
		if rt.golden, err = canonicalBody(data); err != nil {
			return nil, fmt.Errorf("golden body %s: %w", r.Body, err)
		}
	}
	if len(r.Answers) == 0 {
		return nil, errors.New("no answers")
	}
	for _, a := range r.Answers {
		status := a.Status
		if status == 0 {
			status = http.StatusOK
		}
		if status < 200 || status > 599 {
			return nil, fmt.Errorf("status %d is not between 200 and 599", a.Status)
		}
		var body []byte
		if a.File != "" {
			if body, err = fs.ReadFile(fsys, a.File); err != nil {
				return nil, err
			}
		}
		rt.status = append(rt.status, status)
		rt.bodies = append(rt.bodies, body)
	}
	return rt, nil
}

// canonicalQuery parses a query and writes it back with its keys sorted.
func canonicalQuery(q string) (string, error) {
	v, err := url.ParseQuery(q)
	if err != nil {
		return "", err
	}
	return v.Encode(), nil
}

// formType is the media type of a form body.
const formType = "application/x-www-form-urlencoded"

// canonicalRequest returns the body of a request in the form it is compared
// in: as a form when the request says it is one, and as canonicalBody does
// otherwise.
func canonicalRequest(contentType string, body []byte) (string, error) {
	if media, _, err := mime.ParseMediaType(contentType); err != nil || media != formType {
		return canonicalBody(body)
	}
	fields, err := url.ParseQuery(string(body))
	if err != nil {
		return "", fmt.Errorf("not a form: %w", err)
	}
	return canonicalForm(fields), nil
}

// goldenForm reads a golden form file and returns it in the form it is
// compared in.
func goldenForm(data []byte) (string, error) {
	var file map[string]string
	if err := json.Unmarshal(data, &file); err != nil {
		return "", fmt.Errorf("not a JSON object of strings: %w", err)
	}
	fields := make(url.Values, len(file))
	for name, value := range file {
		fields.Set(name, value)
	}
	return canonicalForm(fields), nil
}

// canonicalForm writes a form's fields sorted by name, after a word that no
// JSON body starts with.
func canonicalForm(fields url.Values) string { return "form " + fields.Encode() }

// canonicalBody returns a request body in the form it is compared in: every
// timestamp value replaced by TimestampPlaceholder, then written as compact
// JSON with object keys sorted and numbers as written. An empty body stays
// empty.
func canonicalBody(body []byte) (string, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return "", nil
	}
	if !json.Valid(body) {
		return "", errors.New("not valid JSON")
	}
	body = rewriteTimestamps(body, func(time.Time, string) string { return TimestampPlaceholder })
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}
