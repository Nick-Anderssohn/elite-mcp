package statetools

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// TestSynthesisRowsLeftOut checks, on what engineering.Synthesis gives for
// more made-up recipes than the limit, that the answer lists the first
// MaxSynthesisRows in the order given and counts the rest in
// recipes_left_out, and that it gives no recipes_left_out when none is left
// out.
func TestSynthesisRowsLeftOut(t *testing.T) {
	recipes := func(n int) []gamedata.SynthesisRecipe {
		var out []gamedata.SynthesisRecipe
		for i := range n {
			out = append(out, gamedata.SynthesisRecipe{
				Kind: fmt.Sprintf("made_up_%03d", i), KindName: fmt.Sprintf("Made Up %03d", i), Grade: "basic",
				Ingredients: []gamedata.Ingredient{{Material: "iron", Count: 1}},
			})
		}
		return out
	}
	view := commander.MaterialsView{Materials: commander.Materials{
		Known: commander.KnownYes, Held: []commander.MaterialHolding{{Symbol: "iron", Count: 5}},
	}}

	extra := 7
	r := engineering.Synthesis(engineering.SynthesisRequest{
		Recipes: recipes(engineering.MaxSynthesisRows + extra), Holdings: holdingCounts(view.Materials),
	})
	out := synthesisOut(view, r)
	if len(out.Recipes) != engineering.MaxSynthesisRows {
		t.Fatalf("%d rows, want %d", len(out.Recipes), engineering.MaxSynthesisRows)
	}
	if out.RecipesLeftOut == nil || *out.RecipesLeftOut != extra || *out.RecipesLeftOut != r.RowsLeftOut {
		t.Errorf("recipes_left_out = %v, want engineering's %d", out.RecipesLeftOut, r.RowsLeftOut)
	}
	for i, row := range out.Recipes {
		if want := fmt.Sprintf("Made Up %03d", i); row.Kind != want || row.TimesPossible == nil || *row.TimesPossible != 5 {
			t.Errorf("row %d = %+v, want %s made 5 times", i, row, want)
		}
	}

	r = engineering.Synthesis(engineering.SynthesisRequest{Recipes: recipes(engineering.MaxSynthesisRows), Holdings: holdingCounts(view.Materials)})
	if out := synthesisOut(view, r); len(out.Recipes) != engineering.MaxSynthesisRows || out.RecipesLeftOut != nil {
		t.Errorf("at the limit, %d rows and recipes_left_out %v; want %d and none", len(out.Recipes), out.RecipesLeftOut, engineering.MaxSynthesisRows)
	}
}

// synthesisSchemaTexts returns every schema text of the tool's arguments and
// answer, by its Go field, nested types included.
func synthesisSchemaTexts() map[string]string {
	out := map[string]string{}
	var walk func(reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Slice || t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return
		}
		for i := range t.NumField() {
			f := t.Field(i)
			if text := f.Tag.Get("jsonschema"); text != "" {
				out[t.Name()+"."+f.Name] = text
			}
			walk(f.Type)
		}
	}
	walk(reflect.TypeOf(synthesisInput{}))
	walk(reflect.TypeOf(synthesisOutput{}))
	return out
}

// synthesisModelTexts returns every text a model reads from the tool: its
// description, its schema texts, the two notes, the warning of a recipe in
// doubt and the refusal of an unknown kind.
func synthesisModelTexts(t *testing.T) map[string]string {
	t.Helper()
	texts := map[string]string{
		"description":                synthesisDescription,
		"the note on times_possible": synthesisTimesNote,
		"the note on the list":       synthesisListNote,
	}
	for k, v := range synthesisSchemaTexts() {
		texts["the schema text of "+k] = v
	}
	for _, r := range gamedata.AllSynthesisRecipes() {
		if r.Unsure != "" {
			texts["the warning of "+r.Kind+" "+r.Grade] = synthesisDoubtText(r)
		}
	}
	_, every := gamedata.FindSynthesisKinds("")
	texts["the refusal"] = unknownSynthesisKindError([]string{"Caustic Sinks", "Banana Munitions"}, every).Error()
	return texts
}

// TestSynthesisTexts checks that the description says each statement of what
// the tool does and lacks, that the two notes are its own words, and that no
// text a model reads from the tool shows None as an effect or says that
// something cannot be synthesised.
func TestSynthesisTexts(t *testing.T) {
	d := synthesisDescription
	lower := strings.ToLower(d)
	if len(d) > 3999 {
		t.Errorf("the description is %d bytes, want at most 3999", len(d))
	}
	if i := strings.IndexFunc(d, func(r rune) bool { return r > unicode.MaxASCII }); i >= 0 {
		t.Errorf("the description is not ASCII at byte %d: %q", i, d[i:])
	}
	says := func(t *testing.T, words ...string) {
		t.Helper()
		for _, w := range words {
			if !strings.Contains(lower, strings.ToLower(w)) {
				t.Errorf("the description does not say %q", w)
			}
		}
	}
	grades := gamedata.SynthesisGrades()

	t.Run("what_held_is", func(t *testing.T) {
		says(t,
			"how many of each one synthesis needs and the player holds", "how many times the recipe can be made",
			"journal files on this PC", "a table bundled with the server", "changes nothing", "calls no outside service",
			"held is the game's last full list of materials, written at every login, with every later change applied",
			"holdings_as_of says when the game wrote it", "changes_since_list how many later lines held includes",
			"When the materials held are not known, the recipes are listed with needed alone", "none with can_make_only", "not_known says why",
		)
		if n := strings.Count(d, unloggedGainSentences); n != 1 {
			t.Errorf("the description holds the value about a gain the game does not log %d times, want once", n)
		}
	})
	t.Run("the_rule", func(t *testing.T) {
		says(t,
			"as many times as its scarcest ingredient allows", "held divided by needed, rounded down",
			"times_possible is the smallest of those", "missing is needed less held, given only where held is below needed",
		)
	})
	t.Run("whose_list", func(t *testing.T) {
		says(t,
			"EDEngineer, a community tool", gamedata.SynthesisListDate,
			"kind is EDEngineer's name for what is synthesised",
			"effect its text for what the recipe gives, absent where it names nothing beyond the kind",
			"grade is "+orList(grades)+", lowest first", "every kind has a "+grades[0]+" recipe",
		)
		if !slices.Equal(grades, []string{"basic", "standard", "premium"}) {
			t.Errorf("gamedata's grades are %v, which the schema text of grade does not name", grades)
		}
		if text := synthesisSchemaTexts()["synthesisRecipeOutput.Grade"]; !strings.Contains(text, orList(grades)) {
			t.Errorf("the schema text of grade = %q, want gamedata's grades", text)
		}
	})
	t.Run("counts_come_from_the_table", func(t *testing.T) {
		recipes := gamedata.AllSynthesisRecipes()
		kinds := map[string]bool{}
		for _, r := range recipes {
			kinds[r.Kind] = true
		}
		says(t, fmt.Sprintf("holds %d recipes of %d kinds", len(recipes), len(kinds)))
		says(t, fmt.Sprintf("Name up to %d kinds", engineering.MaxSynthesisKinds), fmt.Sprintf("At most %d recipes are listed", engineering.MaxSynthesisRows))
	})
	t.Run("what_the_list_lacks", func(t *testing.T) {
		says(t, "Other sources list recipes for kinds the server's list lacks",
			"the server does not know whether the game has added other recipes since")
		says(t, gamedata.SynthesisKindsNotInTable()...)
		for _, w := range []string{"this answer", "the answer's list"} {
			if strings.Contains(strings.ToLower(synthesisListNote), w) {
				t.Errorf("the note on the list speaks of %q, not of the server's list", w)
			}
		}
		if !strings.Contains(synthesisListNote, "the server's list") || !strings.Contains(synthesisListNote, gamedata.SynthesisListDate) {
			t.Errorf("the note on the list = %q, want the server's list and gamedata's date", synthesisListNote)
		}
	})
	t.Run("recipes_in_doubt", func(t *testing.T) {
		says(t, "The sources disagree on a few recipes", "counted from the ingredients the server's table holds",
			"gives the reason in unsure", "the answer carries a warning")
		for _, r := range gamedata.AllSynthesisRecipes() {
			if r.Unsure == "" {
				continue
			}
			w := synthesisDoubtText(r)
			for _, words := range []string{r.KindName, "the " + r.Grade + " recipe", "in doubt", "times_possible may be wrong", r.Unsure} {
				if !strings.Contains(w, words) {
					t.Errorf("the warning of %s %s does not say %q: %q", r.Kind, r.Grade, words, w)
				}
			}
		}
	})
	t.Run("what_is_not_shown", func(t *testing.T) {
		says(t, "Which modules a recipe refills, and by how much, is not shown beyond effect",
			"no source the server may copy from says", "does not read the ship",
			"its ammunition", "its limpets", "the room in its cargo hold")
	})
	t.Run("the_arguments", func(t *testing.T) {
		says(t,
			"With no argument, every recipe is listed, by kind and then "+strings.Join(grades, ", "),
			"ignoring case, spaces, punctuation and a final s on a word",
			"every kind whose name holds its words in their order", "so that SRV names the three SRV kinds",
			"a name that names no kind is refused with the name of every kind",
			"can_make_only keeps only the recipes that can be made at least once",
			"recipes_left_out counts the rest",
		)
		if kinds, _ := gamedata.FindSynthesisKinds("SRV"); len(kinds) != 3 {
			t.Errorf("SRV names %d kinds, and the description says three: %v", len(kinds), kinds)
		}
		if !strings.HasSuffix(d, envelopeSentences+"\n"+`Example: {"kinds": ["FSD Injection"]}`) {
			t.Errorf("the description does not end with the envelope's text and the example call")
		}
		if kinds, _ := gamedata.FindSynthesisKinds("FSD Injection"); len(kinds) != 1 {
			t.Errorf("the example's kind names %v, want one kind", kinds)
		}
	})
	t.Run("the_notes_are_the_descriptions_words", func(t *testing.T) {
		for _, note := range []string{synthesisTimesNote, synthesisListNote} {
			if n := strings.Count(d, note); n != 1 {
				t.Errorf("the description holds the note %q %d times, want once", note, n)
			}
		}
		view := commander.MaterialsView{Materials: commander.Materials{Known: commander.KnownYes}}
		out := synthesisOut(view, engineering.Synthesis(engineering.SynthesisRequest{Recipes: gamedata.AllSynthesisRecipes(), Holdings: map[string]int{}}))
		if out.TimesPossibleNote != synthesisTimesNote || out.RecipesNote != synthesisListNote {
			t.Errorf("the answer's notes = %q, %q; want the description's words", out.TimesPossibleNote, out.RecipesNote)
		}
	})
	t.Run("effect_is_never_none", func(t *testing.T) {
		word := regexp.MustCompile(`\bNone\b`)
		for what, text := range synthesisModelTexts(t) {
			if word.MatchString(text) {
				t.Errorf("%s shows the word None: %q", what, text)
			}
		}
		view := commander.MaterialsView{Materials: commander.Materials{Known: commander.KnownYes}}
		out := synthesisOut(view, engineering.Synthesis(engineering.SynthesisRequest{Recipes: gamedata.AllSynthesisRecipes(), Holdings: map[string]int{}}))
		absent := 0
		for _, r := range out.Recipes {
			if strings.EqualFold(strings.TrimSpace(r.Effect), "none") {
				t.Errorf("%s %s has the effect %q", r.Kind, r.Grade, r.Effect)
			}
			if r.Effect == "" {
				absent++
			}
		}
		if absent == 0 {
			t.Error("no recipe lacks an effect: the test no longer reaches one")
		}
		text := synthesisSchemaTexts()["synthesisRecipeOutput.Effect"]
		for _, w := range []string{"Absent where EDEngineer names nothing the recipe gives beyond its kind", "as for the basic recipe of most kinds"} {
			if !strings.Contains(text, w) {
				t.Errorf("the schema text of effect does not say %q: %q", w, text)
			}
		}
		for _, w := range []string{"makes nothing", "gives nothing", "no effect"} {
			if strings.Contains(strings.ToLower(text), w) {
				t.Errorf("the schema text of effect says %q: %q", w, text)
			}
		}
	})
	t.Run("never_says_it_cannot_be_made", func(t *testing.T) {
		// A clause that says that something does not follow is set aside:
		// "does not mean that the game has none" says the server does not
		// know, which is what the texts must say.
		negated := regexp.MustCompile(`does not mean that [^.:;]*`)
		forbidden := []string{
			"cannot be synthesised", "cannot be synthesized", "can't be synthesised", "can not be synthesised",
			"cannot be made", "can't be made", "impossible", "not possible",
			"the game has no recipe", "the game has none", "has no such recipe", "no recipe exists", "does not exist",
			"is not synthesisable", "no way to synthesise", "cannot synthesise",
		}
		texts := synthesisModelTexts(t)
		for what, text := range texts {
			rest := strings.ToLower(negated.ReplaceAllString(text, ""))
			for _, f := range forbidden {
				if strings.Contains(rest, f) {
					t.Errorf("%s says %q: %q", what, f, text)
				}
			}
		}
		// The test reaches the clauses it sets aside.
		for _, what := range []string{"description", "the refusal"} {
			if !negated.MatchString(texts[what]) {
				t.Errorf("%s has no clause that says something does not follow: the test no longer reaches it", what)
			}
		}
	})
}
