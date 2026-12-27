package spanshtest_test

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

const (
	formPath = "/api/generic/route"
	// goldenFields are the fields of requests/form.json as a form writes them,
	// in another order than the file's.
	goldenFields = "algorithm=a+style+%26+more&destination=8216113749&source=10477373803"
)

// post sends body to the form's path as contentType.
func post(t *testing.T, srv *spanshtest.Server, contentType, body string) (int, []byte) {
	t.Helper()
	resp, err := http.Post(srv.URL()+formPath, contentType, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, got
}

func TestReplayMatchesForm(t *testing.T) {
	const formType = "application/x-www-form-urlencoded"
	for name, c := range map[string]struct{ contentType, body string }{
		"fields_in_another_order":  {formType, goldenFields},
		"fields_in_a_third_order":  {formType, "source=10477373803&algorithm=a%20style%20%26%20more&destination=8216113749"},
		"a_charset_with_the_media": {formType + "; charset=utf-8", goldenFields},
	} {
		t.Run(name, func(t *testing.T) {
			srv := spanshtest.New(t, basic(), spanshtest.Options{})
			status, got := post(t, srv, c.contentType, c.body)
			if want := file(t, "responses/queued.json"); status != http.StatusAccepted || !bytes.Equal(got, want) {
				t.Errorf("answered %d %s, want 202 %s", status, got, want)
			}
			if n := srv.RequestsTo(formPath); n != 1 {
				t.Errorf("RequestsTo = %d, want 1", n)
			}
		})
	}
}

func TestReplayRejectsUnexpectedForm(t *testing.T) {
	const (
		formType = "application/x-www-form-urlencoded"
		golden   = "want: form " + goldenFields
	)
	for _, c := range []struct {
		name, contentType, body string
		want                    []string // in the failure
	}{
		{"one other value", formType, "algorithm=a+style+%26+more&destination=8216113749&source=1",
			[]string{"got:  form algorithm=a+style+%26+more&destination=8216113749&source=1", golden, "requests/form.json"}},
		{"one field missing", formType, "destination=8216113749&source=10477373803",
			[]string{"got:  form destination=8216113749&source=10477373803", golden}},
		{"one field more", formType, goldenFields + "&via=1",
			[]string{"got:  form " + goldenFields + "&via=1", golden}},
		{"a field given twice", formType, goldenFields + "&source=10477373803", []string{golden}},
		{"no field", formType, "", []string{golden}},
		{"a body that is no form", formType, "source=%zz", []string{"not a form"}},
		{"the same fields as JSON", "application/json", string(file(t, "requests/form.json")), []string{`got:  {"algorithm":`, golden}},
	} {
		t.Run(c.name, func(t *testing.T) {
			rec := &recordingTB{TB: t}
			srv := spanshtest.New(rec, basic(), spanshtest.Options{})
			if status, body := post(t, srv, c.contentType, c.body); status != http.StatusNotFound || len(body) != 0 {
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

	t.Run("a form where the golden is JSON", func(t *testing.T) {
		rec := &recordingTB{TB: t}
		srv := spanshtest.New(rec, basic(), spanshtest.Options{})
		srv.Handle(spanshtest.Route{Method: http.MethodPost, Path: formPath, Body: "requests/form.json", Answers: []spanshtest.Answer{{}}})
		if status, _ := post(t, srv, formType, "x=1"); status != http.StatusNotFound || len(rec.failures()) != 1 {
			t.Errorf("answered %d with the failures %q, want 404 and one", status, rec.failures())
		}
	})
}
