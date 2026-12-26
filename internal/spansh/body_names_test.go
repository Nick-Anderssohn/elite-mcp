package spansh

import (
	"context"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// TestFindBodyNames checks the body name lookup against the recorded answers:
// what it decodes, the ids to the last digit, the request it sends, that its
// answers are not kept, and how a failure is reported.
func TestFindBodyNames(t *testing.T) {
	ctx := context.Background()
	t.Run("found", func(t *testing.T) {
		r := newReplay(t)
		got, err := r.client.FindBodies(ctx, "mercury")
		if err != nil {
			t.Fatal(err)
		}
		if want := []search.NamedBody{{ID: 36028807496337771, Name: "Mercury"}}; !slices.Equal(got, want) {
			t.Errorf("bodies = %v, want %v", got, want)
		}
	})
	t.Run("best_first", func(t *testing.T) {
		// The lookup matches words loosely: of its 20 names one is the name
		// asked for, and it comes first.
		r := newReplay(t)
		got, err := r.client.FindBodies(ctx, "shinrarta dezhra a 1")
		if err != nil {
			t.Fatal(err)
		}
		if want := (search.NamedBody{ID: 396320699486081754, Name: "Shinrarta Dezhra A 1"}); len(got) != 20 || got[0] != want {
			t.Errorf("%d bodies, the first of %v; want 20 and %v", len(got), got, want)
		}
	})
	t.Run("none", func(t *testing.T) {
		r := newReplay(t)
		got, err := r.client.FindBodies(ctx, "zzqqxxyyqq")
		if err != nil || got != nil {
			t.Errorf("FindBodies = %v, %v; want no bodies and no error", got, err)
		}
		for _, answer := range []string{`{"min_max": [], "values": null}`, `{}`} {
			got, err := decodeBodyNames([]byte(answer))
			if err != nil || got != nil {
				t.Errorf("%s decodes to %v, %v; want no bodies and no error", answer, got, err)
			}
		}
	})
	t.Run("broken_answer", func(t *testing.T) {
		for _, answer := range []string{
			`[`, `{"min_max": 1}`,
			`{"min_max": [{"id64": 1.5, "name": "Example 1"}]}`,
			`{"min_max": [{"name": "Example 1"}], "values": ["Example 1"]}`,
			`{"min_max": [{"id64": 7}], "values": ["Example 1"]}`,
			`{"min_max": [], "values": ["Example 1"]}`,
		} {
			got, err := decodeBodyNames([]byte(answer))
			wantDetail(t, asContract(t, err), "body name lookup")
			if got != nil {
				t.Errorf("%s: bodies %v returned with the error", answer, got)
			}
		}
	})
	t.Run("request", func(t *testing.T) {
		r := newReplay(t)
		const given = "Example & Co+1"
		r.answerGet(t, bodyNameLookupPath, "q=Example%20%26%20Co%2B1", file(200, "body_names/none.json"))
		if _, err := r.client.FindBodies(ctx, given); err != nil {
			t.Fatal(err)
		}
		if n := r.srv.RequestsTo(bodyNameLookupPath); n != 1 || r.srv.Requests() != 1 {
			t.Errorf("%d lookups of %d requests, want the one lookup", n, r.srv.Requests())
		}
		if bodyNameLookupPath != "/api/bodies/field_values/name" {
			t.Errorf("the lookup is sent to %s", bodyNameLookupPath)
		}
	})
	t.Run("not_kept", func(t *testing.T) {
		r := newReplay(t)
		for range 2 {
			if _, err := r.client.FindBodies(ctx, "mercury"); err != nil {
				t.Fatal(err)
			}
		}
		if n := r.srv.RequestsTo(bodyNameLookupPath); n != 2 {
			t.Errorf("%d lookups for two calls, want 2: a lookup's answer is not kept", n)
		}
	})
	t.Run("unreachable", func(t *testing.T) {
		r := newReplay(t)
		r.srv.Close()
		got, err := r.client.FindBodies(ctx, "mercury")
		asUnavailable(t, err)
		if got != nil {
			t.Errorf("bodies = %v with the error, want none", got)
		}
	})
	t.Run("server_error", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, bodyNameLookupPath, "q=mercury", spanshtest.Answer{Status: 503}, spanshtest.Answer{Status: 503})
		_, err := r.client.FindBodies(ctx, "mercury")
		if !asUnavailable(t, err).RetryLater {
			t.Error("a 503 is not marked worth trying later")
		}
	})
}
