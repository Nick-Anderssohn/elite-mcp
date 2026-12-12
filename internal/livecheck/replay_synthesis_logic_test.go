package livecheck

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestReplaySynthesisLogic checks the synthesis replay on folders built by
// hand. Each folder is a login and the lines of a test. A synthesis that
// spends a recipe matches; one whose materials no recipe has together is
// counted and passes; one that spends a recipe's materials in other counts
// fails, unless a recipe with those materials is in doubt; and a line that
// lists nothing, or that is not a synthesis, is no line.
//
// The recipes come from the table, so that the test shows the comparison
// whatever a row holds, and each case first checks that the table gives it
// what it needs. Their materials are written as the game may write them, in
// other capitals or wrapped, which the replay must read as the table's
// symbols.
func TestReplaySynthesisLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	recipes := gamedata.AllSynthesisRecipes()
	recipe := func(kind, grade string) gamedata.SynthesisRecipe {
		t.Helper()
		for _, r := range recipes {
			if r.Kind == kind && r.Grade == grade {
				return r
			}
		}
		t.Fatalf("the synthesis table has no recipe %s %s", kind, grade)
		return gamedata.SynthesisRecipe{}
	}
	// equalsARecipe says whether a spend equals the ingredients of a recipe
	// of the table; sharedWithDoubt whether a recipe in doubt has its
	// materials.
	equalsARecipe := func(spent map[string]int) bool {
		for _, r := range recipes {
			if maps.Equal(spent, byMaterial(r.Ingredients)) {
				return true
			}
		}
		return false
	}
	sharedWithDoubt := func(spent map[string]int) bool {
		for _, r := range recipes {
			if r.Unsure != "" && sameSymbols(spent, byMaterial(r.Ingredients)) {
				return true
			}
		}
		return false
	}
	// written returns ingredients as a Synthesis line writes them: the first
	// material in capitals, the second wrapped.
	written := func(in []gamedata.Ingredient) []journaltest.Material {
		out := make([]journaltest.Material, len(in))
		for i, m := range in {
			name := m.Material
			switch i {
			case 0:
				name = strings.ToUpper(name)
			case 1:
				name = "$" + name + "_name;"
			}
			out[i] = journaltest.Material{Name: name, Count: m.Count}
		}
		return out
	}
	// otherCounts returns a recipe's ingredients, as written, with one more
	// of its first material, and checks that no recipe of the table spends
	// that.
	otherCounts := func(r gamedata.SynthesisRecipe) []journaltest.Material {
		t.Helper()
		in := append([]gamedata.Ingredient(nil), r.Ingredients...)
		in[0].Count++
		if equalsARecipe(byMaterial(in)) {
			t.Fatalf("%s %s with one more %s is another recipe of the table", r.KindName, r.Grade, in[0].Material)
		}
		return written(in)
	}
	synthesis := func(n int, spent []journaltest.Material) string {
		return journaltest.Synthesis{At: sec(n), Materials: spent}.Line()
	}
	folder := func(lines ...string) []string {
		return append([]string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at}.Line(),
			journaltest.LoadGame{At: at}.Line(),
		}, lines...)
	}

	// A recipe not in doubt whose materials no recipe in doubt has, and a
	// recipe in doubt.
	plain := recipe("fsd_injection", "basic")
	if plain.Unsure != "" || sharedWithDoubt(byMaterial(plain.Ingredients)) || len(plain.Ingredients) < 2 {
		t.Fatalf("FSD Injection basic is in doubt, shares its materials with a recipe in doubt, or has fewer than two: %+v", plain)
	}
	limpets := recipe("limpets", "basic")
	if limpets.Unsure != "" || len(limpets.Ingredients) < 2 || limpets.Ingredients[0].Count < 2 {
		t.Fatalf("Limpets basic is in doubt, has fewer than two materials, or fewer than two of its first: %+v", limpets)
	}
	doubtful := recipe("guardian_gauss_cannon_munitions", "basic")
	if doubtful.Unsure == "" {
		t.Fatalf("Guardian Gauss Cannon Munitions basic is not in doubt: %+v", doubtful)
	}
	// Two recipes with the same ingredients.
	var twin gamedata.SynthesisRecipe
	for i, a := range recipes {
		for _, b := range recipes[i+1:] {
			if twin.Kind == "" && maps.Equal(byMaterial(a.Ingredients), byMaterial(b.Ingredients)) {
				twin = a
			}
		}
	}
	if twin.Kind == "" {
		t.Fatal("no two recipes of the synthesis table have the same ingredients")
	}
	// Materials no recipe has together.
	lacking := []journaltest.Material{{Name: "iron", Count: 1}, {Name: "dataminedwake", Count: 1}}
	for _, r := range recipes {
		if sameSymbols(map[string]int{"iron": 1, "dataminedwake": 1}, byMaterial(r.Ingredients)) {
			t.Fatalf("%s %s has the materials meant to be in no recipe", r.KindName, r.Grade)
		}
	}

	cases := []struct {
		name  string
		lines []string
		want  synthesisReplayCount
		fails bool
	}{
		{
			name:  "matching",
			lines: folder(synthesis(1, written(plain.Ingredients))),
			want:  synthesisReplayCount{Lines: 1, Matched: 1},
		},
		{
			name:  "same_ingredients_in_two_recipes_match_once",
			lines: folder(synthesis(1, written(twin.Ingredients))),
			want:  synthesisReplayCount{Lines: 1, Matched: 1},
		},
		{
			// A material given twice, in two spellings, is added up before
			// it is compared.
			name: "a_material_given_twice_is_added_up",
			lines: folder(synthesis(1, func() []journaltest.Material {
				spent := written(limpets.Ingredients)
				first := spent[0]
				spent[0].Count = 1
				return append(spent, journaltest.Material{Name: strings.ToLower(first.Name), Count: first.Count - 1})
			}())),
			want: synthesisReplayCount{Lines: 1, Matched: 1},
		},
		{
			name:  "a_recipe_the_table_lacks_is_counted",
			lines: folder(synthesis(1, lacking)),
			want:  synthesisReplayCount{Lines: 1, NotInTable: 1},
		},
		{
			name:  "other_counts_fail",
			lines: folder(synthesis(1, otherCounts(plain))),
			want:  synthesisReplayCount{Lines: 1, Differing: 1},
			fails: true,
		},
		{
			name:  "other_counts_of_a_recipe_in_doubt_are_set_aside",
			lines: folder(synthesis(1, otherCounts(doubtful))),
			want:  synthesisReplayCount{Lines: 1, InDoubt: 1},
		},
		{
			name: "a_line_with_no_list_is_no_line",
			lines: folder(
				journaltest.Synthesis{At: sec(1), Omit: []string{"Materials"}}.Line(),
				journaltest.Synthesis{At: sec(2), Materials: []journaltest.Material{}}.Line(),
			),
			want: synthesisReplayCount{},
		},
		{
			name:  "a_technology_broker_line_is_no_synthesis",
			lines: folder(journaltest.TechnologyBroker{At: sec(1), Materials: written(plain.Ingredients)}.Line()),
			want:  synthesisReplayCount{},
		},
		{
			// Every outcome in one folder: each line is counted once, and
			// the one differing line fails it.
			name: "each_line_once",
			lines: folder(
				synthesis(1, written(plain.Ingredients)),
				synthesis(2, lacking),
				synthesis(3, otherCounts(doubtful)),
				synthesis(4, otherCounts(plain)),
				synthesis(5, written(doubtful.Ingredients)),
			),
			want:  synthesisReplayCount{Lines: 5, Matched: 2, NotInTable: 1, InDoubt: 1, Differing: 1},
			fails: true,
		},
		{
			name:  "no_lines_passes",
			lines: folder(),
			want:  synthesisReplayCount{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := replaySynthesisFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("replaySynthesisFolder = %+v, want %+v", got, tc.want)
			}
			if got.Lines != got.Matched+got.NotInTable+got.InDoubt+got.Differing {
				t.Errorf("lines=%d is not the sum of the four outcomes: %+v", got.Lines, got)
			}
			if got.failed() != tc.fails {
				t.Errorf("failed = %v, want %v", got.failed(), tc.fails)
			}
		})
	}

	t.Run("count_line", func(t *testing.T) {
		c := synthesisReplayCount{Lines: 9, Matched: 5, NotInTable: 2, InDoubt: 1, Differing: 1}
		if got, want := c.String(), "replay synthesis: lines=9 matched=5 not_in_table=2 in_doubt=1 differing=1"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
