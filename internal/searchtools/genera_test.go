package searchtools_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The tests of find_bodies' genera: the argument, the row property, the
// refusal of a genus row with no genus, the hint, and the texts.

// generaArgText is the text of find_bodies' genera argument, word for word.
// It alone of every text of a search tool names exobiology_log.
const generaArgText = "Genera of organic life; several mean any: the body must have one of them. " +
	"Each is a genus's English name as exobiology_log gives it, in lower case with _ for a space, " +
	"for example bacterium for Bacterium and brain_trees for Brain Trees; the server sends Spansh its own name for each. " +
	"Radicoida is not among them: Spansh's list of genera has no name for it. " +
	"A search by genus finds only bodies whose genera players have reported to Spansh, and never a body with no genera reported."

// generaRowText is the text of a body row's genera, word for word.
const generaRowText = "The body's genera of organic life that Spansh lists, each by its name in the input's genera. " +
	"Present only when the search asked for genera or for biological signals, and Spansh lists a genus this server knows for the body."

// exobiologyLog is the name of the state tool that gives the exobiology
// log, which only the genera argument's text names.
const exobiologyLog = "exobiology_log"

// generaHint is what an empty answer of a search by genus suggests.
const generaHint = "allow more genera or leave genera out"

// generaPage returns bodiesPage with the genera given on each of its two
// rows.
func generaPage(first, second []search.Genus) search.BodyPage {
	p := bodiesPage()
	p.Bodies[0].Genera, p.Bodies[1].Genera = first, second
	return p
}

// countingPledge is a PlayerPledge that counts its calls and gives a Power.
type countingPledge struct {
	mu    sync.Mutex
	calls int
}

func (p *countingPledge) pledge(context.Context) (searchtools.PledgedPower, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	return searchtools.PledgedPower{Name: "Example Power", AsOf: fixedNow.Add(-seenAgo)}, nil
}

func (p *countingPledge) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

func TestFindBodiesGenera(t *testing.T) {
	// The caller's genera, a repeat among them: the tool passes them on as
	// given, and Normalize drops the repeat.
	asked := []string{"brain_trees", "bacterium", "brain_trees"}
	want := []search.Genus{search.GenusBrainTrees, search.GenusBacterium, search.GenusBrainTrees}

	t.Run("query", func(t *testing.T) {
		fake := &fakeSearcher{bodyPage: emptyBodyPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol", "genera": asked}))
		if q := fake.lastBodyQuery(t); !reflect.DeepEqual(q.Genera, want) {
			t.Errorf("Genera = %v, want %v, as the call gave them", q.Genera, want)
		}

		// Left out, no genus is asked for.
		fake = &fakeSearcher{bodyPage: emptyBodyPage()}
		cs, _ = connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol"}))
		if q := fake.lastBodyQuery(t); q.Genera != nil {
			t.Errorf("Genera = %v, want none", q.Genera)
		}
	})

	t.Run("from_the_players_system", func(t *testing.T) {
		// A search that names no system reads the player's system from the
		// journal, and nothing else: the genera are the call's alone, and
		// the pledged Power is never asked for.
		f, player, pledge := answering(playerHome), atHome(), &countingPledge{}
		cs, _ := connectWithJournal(t, f, fixedNow, player.system, pledge.pledge)
		_, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"genera": asked}))
		q := f.lastBodyQuery(t)
		if q.ReferenceSystem != playerHome {
			t.Errorf("ReferenceSystem = %q, want %q", q.ReferenceSystem, playerHome)
		}
		if !reflect.DeepEqual(q.Genera, want) {
			t.Errorf("Genera = %v, want %v, as the call gave them", q.Genera, want)
		}
		if n := player.callCount(); n != 1 {
			t.Errorf("the player's system was asked for %d times, want once", n)
		}
		if n := pledge.callCount(); n != 0 {
			t.Errorf("the pledged Power was asked for %d times, want never", n)
		}
		checkFromPlayer(t, findBodies, got, fixedNow.Add(-seenAgo), seenAgo)
	})

	t.Run("schema_enum_and_max", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
		gen := viewOf(t, listedToolNamed(t, cs, findBodies).InputSchema).Properties["genera"]
		if gen.Items == nil || gen.Items.Type != "string" || !reflect.DeepEqual(gen.Items.Enum, anyStrings(search.AllGenera())) {
			t.Errorf("genera items = %+v, want strings of the enum %v", gen.Items, search.AllGenera())
		}
		if gen.MaxItems == nil || *gen.MaxItems != search.MaxGenera {
			t.Errorf("genera maxItems = %v, want %d", gen.MaxItems, search.MaxGenera)
		}

		// The schema refuses, before any search, more genera than the most,
		// a genus outside the set, Spansh's own name for one, and Radicoida.
		for name, genera := range map[string]any{
			"too_many":    strs(search.AllGenera()[:search.MaxGenera+1]),
			"unknown":     []string{"bacteria"},
			"spansh_name": []string{"bacterial"},
			"capitalised": []string{"Bacterium"},
			"radicoida":   []string{"radicoida"},
			"not_a_list":  "bacterium",
		} {
			t.Run(name, func(t *testing.T) {
				fake := &fakeSearcher{bodyPage: emptyBodyPage()}
				cs, _ := connect(t, fake, fixedNow)
				res := callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol", "genera": genera})
				if !res.IsError {
					t.Errorf("genera %v were accepted: %s", genera, mcptest.OnlyText(t, res))
				}
				if got := fake.startsOf(); len(got) != 0 {
					t.Errorf("the searcher was asked %v, want nothing", got)
				}
			})
		}
	})

	t.Run("row_shows_genera", func(t *testing.T) {
		// A row shows its genera, in the order the page gives them, for a
		// search by genus and for one by biological signals.
		for name, args := range map[string]map[string]any{
			"genera":     {"genera": []string{"fungoida"}},
			"biological": {"signals": []any{map[string]any{"kind": "biological"}}},
		} {
			t.Run(name, func(t *testing.T) {
				p := generaPage([]search.Genus{search.GenusFungoida, search.GenusBacterium}, []search.Genus{search.GenusFungoida})
				cs, _ := connect(t, &fakeSearcher{bodyPage: p}, fixedNow)
				args["reference_system"] = "Sol"
				_, got := mcptest.Answer(t, callTool(t, cs, findBodies, args))
				rows := got["bodies"].([]any)
				for i, w := range [][]any{{"fungoida", "bacterium"}, {"fungoida"}} {
					if g := rows[i].(map[string]any)["genera"]; !reflect.DeepEqual(g, w) {
						t.Errorf("row %d's genera = %v, want %v", i, g, w)
					}
				}
			})
		}
	})

	t.Run("row_without_genera", func(t *testing.T) {
		// A row with no genera has no genera property, empty or null.
		for name, genera := range map[string][]search.Genus{"nil": nil, "empty": {}} {
			t.Run(name, func(t *testing.T) {
				cs, _ := connect(t, &fakeSearcher{bodyPage: generaPage(genera, genera)}, fixedNow)
				text, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol"}))
				for i, r := range got["bodies"].([]any) {
					if g, ok := r.(map[string]any)["genera"]; ok {
						t.Errorf("row %d has genera %v, want none", i, g)
					}
				}
				if strings.Contains(text, `"genera"`) {
					t.Errorf("the answer names genera:\n%s", text)
				}
			})
		}
	})

	t.Run("genus_row_without_genus_is_an_error", func(t *testing.T) {
		// Such a page cannot come from search.Service, which verifies that
		// every row of a search by genus holds one. The tool does not guess.
		cs, logs := connect(t, &fakeSearcher{bodyPage: generaPage([]search.Genus{search.GenusBacterium}, nil)}, fixedNow)
		res := callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol", "genera": []string{"bacterium"}})
		if !res.IsError || mcptest.OnlyText(t, res) != toolkit.GenericFailure {
			t.Errorf("result = %s (error %t), want the generic failure", mcptest.OnlyText(t, res), res.IsError)
		}
		if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "ERROR" {
			t.Errorf("log lines = %v, want one at error level", recs)
		}

		// A row of a search by biological signals may have none: Spansh may
		// list no genus for a body with such signals.
		cs, _ = connect(t, &fakeSearcher{bodyPage: generaPage([]search.Genus{search.GenusBacterium}, nil)}, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{
			"reference_system": "Sol", "signals": []any{map[string]any{"kind": "biological"}},
		}))
	})

	t.Run("zero_results_hint", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findBodies, map[string]any{"reference_system": "Sol", "genera": []string{"stratum"}}))
		hint, _ := got["hint"].(string)
		if !strings.Contains(hint, generaHint) {
			t.Errorf("hint %q does not say %q", hint, generaHint)
		}
		if strings.Contains(hint, "no filter left to widen") {
			t.Errorf("hint %q says nothing is left to widen", hint)
		}
	})

	t.Run("hint_without_genera", func(t *testing.T) {
		for name, args := range map[string]map[string]any{
			"nothing":    {"reference_system": "Sol", "landable": true},
			"biological": {"reference_system": "Sol", "signals": []any{map[string]any{"kind": "biological"}}},
		} {
			t.Run(name, func(t *testing.T) {
				cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findBodies, args))
				hint, _ := got["hint"].(string)
				if hint == "" {
					t.Fatalf("no hint in %v", got)
				}
				if strings.Contains(hint, "genera") {
					t.Errorf("hint %q mentions genera, which the search did not use", hint)
				}
			})
		}
	})
}

// TestBodiesGeneraTexts checks the texts of find_bodies' genera word for
// word, that the genera argument's text alone of every text of a search tool
// names exobiology_log, and the description's replacements: its new clauses
// are there once each, and the phrases they freed are gone.
func TestBodiesGeneraTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{bodyPage: emptyBodyPage()}, fixedNow)
	tool := listedToolNamed(t, cs, findBodies)
	d := tool.Description

	t.Run("argument_text", func(t *testing.T) {
		got, ok := propertyDescription(t, tool, "genera")
		if !ok {
			t.Fatal("find_bodies has no genera")
		}
		if got != generaArgText {
			t.Errorf("the text of genera is\n%q\nwant\n%q", got, generaArgText)
		}
	})

	t.Run("row_text", func(t *testing.T) {
		raw, ok := rowProperties(t, tool, "bodies")["genera"]
		if !ok {
			t.Fatal("a body row has no genera")
		}
		var prop struct {
			Description string `json:"description"`
		}
		if err := json.Unmarshal(raw, &prop); err != nil {
			t.Fatalf("decoding the row's genera: %v", err)
		}
		if prop.Description != generaRowText {
			t.Errorf("the text of a row's genera is\n%q\nwant\n%q", prop.Description, generaRowText)
		}
	})

	t.Run("pointer_only_here", func(t *testing.T) {
		res, err := cs.ListTools(context.Background(), &mcp.ListToolsParams{})
		if err != nil {
			t.Fatalf("ListTools: %v", err)
		}
		listed := map[string]bool{}
		for _, tl := range res.Tools {
			listed[tl.Name] = true
			wantIn := 0
			if tl.Name == findBodies {
				wantIn = 1
			}
			in, out := asJSON(t, tl.InputSchema), asJSON(t, tl.OutputSchema)
			if n := strings.Count(tl.Description, exobiologyLog); n != 0 {
				t.Errorf("the description of %s names %s %d times, want never: %q", tl.Name, exobiologyLog, n, tl.Description)
			}
			if n := strings.Count(in, exobiologyLog); n != wantIn {
				t.Errorf("the input schema of %s names %s %d times, want %d", tl.Name, exobiologyLog, n, wantIn)
			}
			if n := strings.Count(out, exobiologyLog); n != 0 {
				t.Errorf("the output schema of %s names %s %d times, want never", tl.Name, exobiologyLog, n)
			}
		}
		for _, name := range allTools {
			if !listed[name] {
				t.Errorf("the server does not list %s", name)
			}
		}
		// The one text that names it is the genera argument's.
		for prop, text := range propertyTexts(t, tool) {
			if strings.Contains(text, exobiologyLog) && prop != "genera" {
				t.Errorf("the text of find_bodies' %s names %s: %q", prop, exobiologyLog, text)
			}
		}
		if n := strings.Count(generaArgText, exobiologyLog); n != 1 {
			t.Errorf("the text of genera names %s %d times, want once", exobiologyLog, n)
		}
	})

	t.Run("description_clauses", func(t *testing.T) {
		for _, clause := range []string{
			"landable bodies with a raw material at a given share of the surface, and bodies by surface signals such as biological or geological ones, " +
				"genera of organic life, ring hotspots of a mineral such as Painite, ring type, kind of body such as an Earth-like world, volcanism or atmosphere. ",
			"Only bodies that can be landed on have material shares. ",
			"A moon is a Planet. ",
			fmt.Sprintf("Give at most %d materials and at most %d ring hotspot minerals; ", search.MaxMaterials, search.MaxHotspots),
			"A row lists only the materials asked for, and its genera only when genera or biological signals were asked for. ",
			fmt.Sprintf("it lists at most %d rings that answer the search; rings_omitted counts the others. ", search.MaxRings),
		} {
			if n := strings.Count(d, clause); n != 1 {
				t.Errorf("the description holds %q %d times, want once: %q", clause, n, d)
			}
		}
	})

	t.Run("freed_phrases_gone", func(t *testing.T) {
		// Each phrase repeated a schema text, which still says it.
		for _, phrase := range []string{
			"bodies with biological, geological or other surface signals",
			"bodies whose rings have hotspots",
			"bodies with rings of a given type",
			"so a search by material finds only landable bodies",
			"A row's type is Planet or Star",
			"each with the least share in percent",
			"and its surface signals, volcanism and atmosphere",
			"each with only the hotspots of the minerals asked for",
		} {
			if strings.Contains(d, phrase) {
				t.Errorf("the description still holds %q: %q", phrase, d)
			}
		}
		// The description counts bytes, so it is written in ASCII.
		for i, r := range d {
			if r > 127 {
				t.Errorf("the description holds %q, not ASCII, at byte %d", r, i)
			}
		}
	})
}

// TestBodiesLargestAnswerHoldsGenera checks that the answer the budget test
// measures has every genus on every row, each once, so that the budget is
// measured with the most genera a row can hold.
func TestBodiesLargestAnswerHoldsGenera(t *testing.T) {
	want := anyStrings(search.AllGenera())
	_, rows := largestBodiesAnswer(t)
	for i, r := range rows {
		row, _ := r.(map[string]any)
		g, _ := row["genera"].([]any)
		if !reflect.DeepEqual(g, want) {
			t.Errorf("row %d's genera are %v, want every genus once, %v", i, g, want)
		}
	}
	if slices.Contains(search.AllGenera(), "radicoida") {
		t.Error("the genera hold radicoida, which Spansh lists no name for")
	}
}

// asJSON returns v, such as a schema a client holds, encoded as JSON.
func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encoding %T: %v", v, err)
	}
	return string(b)
}
