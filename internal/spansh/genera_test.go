package spansh

import (
	"context"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestBodyGenera checks how a body row's genera are read: only for a query
// that reads genera (search.BodyQuery.ReadsGenera), as the domain's values,
// each once, in Spansh's order, a name the mapping lacks left out, a missing,
// null or empty genuses giving none and one of another shape a contract
// error; and that verification catches a genus filter Spansh ignored.
func TestBodyGenera(t *testing.T) {
	ctx := context.Background()
	const recorded = "bodies/genera_bacterium_or_fungoida.json"

	t.Run("decoded_for_genera", func(t *testing.T) {
		// The recorded search, through search.Service and the adapter: every
		// row holds one of the genera asked for, the first row every genus
		// Spansh lists for it, in its order.
		r := newReplay(t)
		page, err := r.svc.Bodies(ctx, generaBacteriumOrFungoidaQuery())
		if err != nil {
			t.Fatalf("Bodies: %v", err)
		}
		if len(page.Bodies) != 3 {
			t.Fatalf("%d rows, want the 3 recorded", len(page.Bodies))
		}
		for _, b := range page.Bodies {
			if !slices.Contains(b.Genera, search.GenusBacterium) && !slices.Contains(b.Genera, search.GenusFungoida) {
				t.Errorf("%s's genera %q hold neither bacterium nor fungoida", b.Name, b.Genera)
			}
		}
		want := []search.Genus{search.GenusBacterium, search.GenusFungoida, search.GenusOsseus, search.GenusFonticulua}
		if got := page.Bodies[0].Genera; !slices.Equal(got, want) {
			t.Errorf("row 0's genera = %q, want %q", got, want)
		}
	})
	t.Run("decoded_for_biological_signals", func(t *testing.T) {
		// A search by biological signals sends no genera but reads them: the
		// adapter decodes the genera of the answer it gets.
		q := servicedBody(t, bodyCases[1].query)
		if len(q.Genera) != 0 || !q.ReadsGenera() {
			t.Fatalf("the biological case: genera %q, reads genera %t; want none sent, and read", q.Genera, q.ReadsGenera())
		}
		r := newReplay(t)
		r.answerBodySearch(t, bodyCases[1].golden, file(200, recorded))
		page, err := r.client.Bodies(ctx, q)
		if err != nil {
			t.Fatalf("Bodies: %v", err)
		}
		for _, b := range page.Bodies {
			if len(b.Genera) == 0 {
				t.Errorf("%s holds no genera; the answer lists some for it", b.Name)
			}
		}
	})
	t.Run("not_decoded_otherwise", func(t *testing.T) {
		// A search that does not read genera never holds one, even when the
		// answer lists some, so verification has nothing to reject.
		for _, c := range bodyCases {
			q := servicedBody(t, c.query)
			if q.ReadsGenera() {
				continue
			}
			t.Run(c.name, func(t *testing.T) {
				r := newReplay(t)
				r.answerBodySearch(t, c.golden, file(200, recorded))
				page, err := r.client.Bodies(ctx, q)
				if err != nil {
					t.Fatalf("Bodies: %v", err)
				}
				if len(page.Bodies) == 0 {
					t.Fatal("no rows")
				}
				for _, b := range page.Bodies {
					if b.Genera != nil {
						t.Errorf("%s holds genera %q, which the query does not read", b.Name, b.Genera)
					}
				}
			})
		}
	})
	t.Run("each_once_in_spanshs_order", func(t *testing.T) {
		got := decodeGenera(t, `[{"name":"Stratum"},{"name":"Bacterial"},{"name":"Stratum"},{"name":"Shrubs"},{"name":"Bacterial"}]`)
		want := []search.Genus{search.GenusStratum, search.GenusBacterium, search.GenusFrutexa}
		if !slices.Equal(got, want) {
			t.Errorf("genera = %q, want %q", got, want)
		}
	})
	t.Run("unknown_name_left_out", func(t *testing.T) {
		// A name the mapping lacks, a name in another case and an entry with
		// no name are left out; so is every entry when none is known.
		got := decodeGenera(t, `[{"name":"Radicoida"},{"name":"stratum"},{},null,{"name":"Brain Trees"}]`)
		if want := []search.Genus{search.GenusBrainTrees}; !slices.Equal(got, want) {
			t.Errorf("genera = %q, want %q", got, want)
		}
		if got := decodeGenera(t, `[{"name":"Radicoida"}]`); got != nil {
			t.Errorf("genera = %q, want nil", got)
		}
	})
	t.Run("missing_or_null_is_none", func(t *testing.T) {
		page, err := decodeBodies([]byte(`{"results":[{"name":"A"},{"name":"B","genuses":null},{"name":"C","genuses":[]}]}`), true)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range page.Bodies {
			if b.Genera != nil {
				t.Errorf("%s's genera = %q, want nil", b.Name, b.Genera)
			}
		}
	})
	t.Run("not_a_list_is_a_contract_error", func(t *testing.T) {
		for _, genuses := range []string{`{"name":"Bacterial"}`, `["Bacterial"]`, `"Bacterial"`, `[{"name":1}]`} {
			data := []byte(`{"results":[{"name":"A"},{"name":"B","genuses":` + genuses + `}]}`)
			_, err := decodeBodies(data, true)
			ce := asContract(t, err)
			wantDetail(t, ce, "the genera of row 1 do not decode")
			// A search that does not read genera does not fail on them.
			page, err := decodeBodies(data, false)
			if err != nil || len(page.Bodies) != 2 || page.Bodies[1].Genera != nil {
				t.Errorf("%s, not read: %+v, %v; want two rows with no genera", genuses, page.Bodies, err)
			}
		}
	})
	t.Run("ignored_filter_is_caught", func(t *testing.T) {
		// The recorded answer with every row's genera edited to hold neither
		// Bacterial nor Fungoids: what Spansh would give if it ignored the
		// filter. Through search.Service that is a contract error with no rows.
		r := newReplay(t)
		r.answerBodySearch(t, "genera_bacterium_or_fungoida", file(200, "bodies/genera_filter_ignored.json"))
		page, err := r.svc.Bodies(ctx, generaBacteriumOrFungoidaQuery())
		wantDetail(t, asContract(t, err), "holds no genus of")
		if len(page.Bodies) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Bodies))
		}
		// The edited answer still lists genera this server knows, only none
		// of those asked for.
		ignored, err := decodeBodies(readFile(t, "responses/bodies/genera_filter_ignored.json"), true)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range ignored.Bodies {
			if len(b.Genera) == 0 || slices.Contains(b.Genera, search.GenusBacterium) || slices.Contains(b.Genera, search.GenusFungoida) {
				t.Errorf("%s's edited genera = %q, want some, neither bacterium nor fungoida", b.Name, b.Genera)
			}
		}
	})
}

// decodeGenera decodes a one-row answer whose genuses is the given JSON, for
// a query that reads genera, and returns the row's genera.
func decodeGenera(t *testing.T, genuses string) []search.Genus {
	t.Helper()
	page, err := decodeBodies([]byte(`{"results":[{"name":"A","genuses":`+genuses+`}]}`), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Bodies) != 1 {
		t.Fatalf("%d rows, want 1", len(page.Bodies))
	}
	return page.Bodies[0].Genera
}
