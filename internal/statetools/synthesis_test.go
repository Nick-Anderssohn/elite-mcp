package statetools_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The name of the tool, as a client calls it.
const synthesis = "synthesis"

// synthesisView is a view of the player's materials holding held, the list
// written before one later line.
func synthesisView(held ...commander.MaterialHolding) commander.MaterialsView {
	return commander.MaterialsView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 25, FilesWalked: 1}},
		Materials: commander.Materials{
			Known: commander.KnownYes, ListedAt: materialsListedAt, ChangesSinceList: 1, Held: held,
		},
	}
}

// madeHoldings are made-up counts with which exactly seven recipes of the
// table can be made: those of the scenario SY1.
func madeHoldings() []commander.MaterialHolding {
	return []commander.MaterialHolding{
		holding("carbon", 20), holding("vanadium", 12), holding("germanium", 12), holding("cadmium", 4),
		holding("niobium", 4), holding("arsenic", 9), holding("yttrium", 2), holding("iron", 47),
		holding("nickel", 30), holding("manganese", 7), holding("focuscrystals", 5),
		holding("guardian_powerconduit", 6), holding("guardian_sentinel_wreckagecomponents", 9),
		holding("polonium", 0),
	}
}

// synthesisRowJSON is a row of engineering.Synthesis as the answer gives it.
// The test writes the mapping out field by field, so that a field mapped
// from the wrong figure fails.
func synthesisRowJSON(row engineering.SynthesisRow, known bool) map[string]any {
	out := map[string]any{"kind": row.Recipe.KindName, "grade": row.Recipe.Grade}
	if row.Recipe.Effect != "" {
		out["effect"] = row.Recipe.Effect
	}
	if row.Recipe.Unsure != "" {
		out["unsure"] = row.Recipe.Unsure
	}
	var ingredients []any
	for _, in := range row.Ingredients {
		ing := map[string]any{"name": in.Material.Name, "needed": float64(in.Needed)}
		if known {
			ing["held"] = float64(in.Held)
			if in.Held < in.Needed {
				ing["missing"] = float64(in.Missing)
			}
		}
		ingredients = append(ingredients, ing)
	}
	out["ingredients"] = ingredients
	if known {
		out["times_possible"] = float64(row.Times)
	}
	return out
}

// kindAndGrade names each row of an answer's recipes by its kind and grade.
func kindAndGrade(t *testing.T, got map[string]any) []string {
	t.Helper()
	var out []string
	for _, r := range rowsOf(t, got, "recipes") {
		out = append(out, fmt.Sprintf("%v %v", r["kind"], r["grade"]))
	}
	return out
}

// recipeRow returns the row of an answer's recipes of a kind and grade.
func recipeRow(t *testing.T, got map[string]any, kind, grade string) map[string]any {
	t.Helper()
	for _, r := range rowsOf(t, got, "recipes") {
		if r["kind"] == kind && r["grade"] == grade {
			return r
		}
	}
	t.Fatalf("no row of %s %s: %v", kind, grade, got["recipes"])
	return nil
}

// synthesisNotes are the two notes of an answer, as the model reads them.
var (
	synthesisTimesNoteText = "Each times_possible counts its recipe alone, from everything the player holds, " +
		"so recipes that share a material cannot all be made that many times."
	synthesisListNoteText = "The recipes come from the synthesis list of EDEngineer, a community tool, as it stood in " + gamedata.SynthesisListDate +
		", so the server's list may lack recipes the game has added since: " +
		"that the server's list holds no recipe for something does not mean that the game has none."
)

// TestSynthesisBuildsOutput checks that synthesis maps the view and what
// engineering.Synthesis gives to the answer it specifies, with each filter,
// the notes, the warnings, and the case of materials not known.
func TestSynthesisBuildsOutput(t *testing.T) {
	t.Run("every_recipe", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis, map[string]any{})
		var want []string
		for _, r := range gamedata.AllSynthesisRecipes() {
			want = append(want, r.KindName+" "+r.Grade)
		}
		if g := kindAndGrade(t, got); !slices.Equal(g, want) {
			t.Errorf("rows = %v, want every recipe of the table in its order, %v", g, want)
		}
		if got["holdings_as_of"] != timestamp(materialsListedAt) || got["changes_since_list"] != 1.0 {
			t.Errorf("holdings_as_of, changes_since_list = %v, %v; want %s, 1", got["holdings_as_of"], got["changes_since_list"], timestamp(materialsListedAt))
		}
		if _, ok := got["recipes_left_out"]; ok {
			t.Errorf("recipes_left_out = %v, want none: the table holds fewer recipes than the limit", got["recipes_left_out"])
		}
		if nk := notKnownEntries(t, got); len(nk) != 0 {
			t.Errorf("not_known = %v, want none", nk)
		}
		fsd := recipeRow(t, got, "FSD Injection", "basic")
		wantFSD := decode(t, `{"kind": "FSD Injection", "grade": "basic", "effect": "+25% Jump Range", "times_possible": 12,
			"ingredients": [{"name": "Carbon", "needed": 1, "held": 20}, {"name": "Vanadium", "needed": 1, "held": 12}, {"name": "Germanium", "needed": 1, "held": 12}]}`)
		if !reflect.DeepEqual(fsd, wantFSD) {
			t.Errorf("FSD Injection basic = %v, want %v", fsd, wantFSD)
		}
	})

	t.Run("kinds", func(t *testing.T) {
		// Each kind once, however often it is named.
		_, got := answerTo(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis,
			map[string]any{"kinds": []string{"FSD Injection", "fsd-injections", "Life Support"}})
		want := []string{"FSD Injection basic", "FSD Injection standard", "FSD Injection premium", "Life Support basic"}
		if g := kindAndGrade(t, got); !slices.Equal(g, want) {
			t.Errorf("rows = %v, want %v", g, want)
		}
		premium := recipeRow(t, got, "FSD Injection", "premium")
		for _, in := range rowsOf(t, premium, "ingredients") {
			_, has := in["missing"]
			if in["name"] == "Polonium" {
				if in["needed"] != 1.0 || in["held"] != 0.0 || in["missing"] != 1.0 {
					t.Errorf("Polonium = %v, want needed 1, held 0, missing 1", in)
				}
			} else if has {
				t.Errorf("%v has missing, and the player holds enough of it", in)
			}
		}
		if premium["times_possible"] != 0.0 {
			t.Errorf("times_possible of the premium recipe = %v, want 0", premium["times_possible"])
		}
	})

	t.Run("a_word_for_several_kinds", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis, map[string]any{"kinds": []string{"SRV"}})
		var kinds []any
		for _, k := range fieldsOf(rowsOf(t, got, "recipes"), "kind") {
			if !slices.Contains(kinds, k) {
				kinds = append(kinds, k)
			}
		}
		if want := []any{"SRV Ammo Restock", "SRV Refuel", "SRV Repair"}; !reflect.DeepEqual(kinds, want) {
			t.Errorf("kinds = %v, want %v", kinds, want)
		}
		if n := len(rowsOf(t, got, "recipes")); n != 9 {
			t.Errorf("%d rows, want the three grades of each of the three kinds", n)
		}
	})

	t.Run("can_make_only", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis, map[string]any{"can_make_only": true})
		want := map[string]float64{
			"FSD Injection basic": 12, "FSD Injection standard": 4, "Guardian Gauss Cannon Munitions basic": 2,
			"High Velocity Munitions basic": 12, "Life Support basic": 23, "Limpets basic": 3, "SRV Repair basic": 23,
		}
		order := []string{
			"FSD Injection basic", "FSD Injection standard", "Guardian Gauss Cannon Munitions basic",
			"High Velocity Munitions basic", "Life Support basic", "Limpets basic", "SRV Repair basic",
		}
		if g := kindAndGrade(t, got); !slices.Equal(g, order) {
			t.Fatalf("rows = %v, want %v", g, order)
		}
		for _, r := range rowsOf(t, got, "recipes") {
			if name := fmt.Sprintf("%v %v", r["kind"], r["grade"]); r["times_possible"] != want[name] {
				t.Errorf("%s times_possible = %v, want %v", name, r["times_possible"], want[name])
			}
		}
	})

	t.Run("figures_are_engineerings", func(t *testing.T) {
		v := synthesisView(madeHoldings()...)
		_, got := answerTo(t, &fakeTracker{materials: v}, synthesis, map[string]any{})
		r := engineering.Synthesis(engineering.SynthesisRequest{Recipes: gamedata.AllSynthesisRecipes(), Holdings: countsOf(v.Materials.Held)})
		rows := rowsOf(t, got, "recipes")
		if len(rows) != len(r.Rows) {
			t.Fatalf("%d rows, want engineering's %d", len(rows), len(r.Rows))
		}
		for i, row := range r.Rows {
			want := synthesisRowJSON(row, true)
			wantJSON, _ := json.Marshal(want)
			gotJSON, _ := json.Marshal(rows[i])
			if string(gotJSON) != string(wantJSON) {
				t.Errorf("row %d = %s, want engineering's %s", i, gotJSON, wantJSON)
			}
		}
	})

	t.Run("a_recipe_in_doubt", func(t *testing.T) {
		v := synthesisView(madeHoldings()...)
		v.Warnings = []commander.Warning{{Kind: commander.WarnLoginArriving}}
		_, got := answerTo(t, &fakeTracker{materials: v}, synthesis, map[string]any{"kinds": []string{"gauss cannon"}})
		basic := recipeRow(t, got, "Guardian Gauss Cannon Munitions", "basic")
		reason := tableRecipe(t, "guardian_gauss_cannon_munitions", "basic").Unsure
		if reason == "" || basic["unsure"] != reason {
			t.Errorf("unsure = %v, want the table's reason %q", basic["unsure"], reason)
		}
		// Still counted, from the ingredients the table holds.
		if basic["times_possible"] != 2.0 {
			t.Errorf("times_possible = %v, want 2", basic["times_possible"])
		}
		if _, ok := basic["effect"]; ok {
			t.Errorf("the basic recipe has an effect: %v", basic["effect"])
		}
		w := warningsOf(t, got)
		if len(w) != 2 || !strings.Contains(w[0], "login is still arriving") {
			t.Fatalf("warnings = %q, want the view's, then the one of the recipe in doubt", w)
		}
		for _, words := range []string{"basic recipe of Guardian Gauss Cannon Munitions", "in doubt", "times_possible may be wrong", reason} {
			if !strings.Contains(w[1], words) {
				t.Errorf("the warning of the recipe in doubt does not say %q: %q", words, w[1])
			}
		}
		if !reflect.DeepEqual(v.Warnings, []commander.Warning{{Kind: commander.WarnLoginArriving}}) {
			t.Errorf("the view's warnings were changed: %v", v.Warnings)
		}
	})

	t.Run("a_material_in_doubt", func(t *testing.T) {
		// AX Explosive Munitions premium uses Ship Flight Data, whose row the
		// materials table holds in doubt; the player holds none of it, and
		// the warning is given as Materials.Holding gives it.
		_, got := answerTo(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis, map[string]any{"kinds": []string{"AX Explosive Munitions"}})
		m := mustMaterial(t, "tg_shipflightdata")
		want := "The server's materials table marks Ship Flight Data (tg_shipflightdata) as in doubt, so no cap is given for it. " + m.Unsure
		if w := warningsOf(t, got); !slices.Equal(w, []string{want}) {
			t.Errorf("warnings = %q, want the one of the material in doubt, %q", w, want)
		}
		// An answer that shows no material in doubt has no such warning.
		v := synthesisView(madeHoldings()...)
		_, got = answerTo(t, &fakeTracker{materials: v}, synthesis, map[string]any{"kinds": []string{"Limpets"}})
		if w := warningsOf(t, got); len(w) != 0 {
			t.Errorf("an answer that shows no material in doubt has warnings %q", w)
		}
	})

	t.Run("holdings_not_known", func(t *testing.T) {
		v := synthesisView()
		v.Materials = commander.Materials{Known: commander.NotWrittenYet}
		_, got := answerTo(t, &fakeTracker{materials: v}, synthesis, map[string]any{"kinds": []string{"FSD Injection", "Guardian Gauss Cannon Munitions"}})
		rows := rowsOf(t, got, "recipes")
		if len(rows) != 6 {
			t.Fatalf("%d rows, want the six recipes named, with needed alone", len(rows))
		}
		for _, r := range rows {
			if _, ok := r["times_possible"]; ok {
				t.Errorf("%v %v has times_possible with the materials not known", r["kind"], r["grade"])
			}
			for _, in := range rowsOf(t, r, "ingredients") {
				if len(in) != 2 || in["name"] == nil || in["needed"] == nil {
					t.Errorf("an ingredient = %v, want its name and needed alone", in)
				}
			}
		}
		for _, field := range []string{"holdings_as_of", "changes_since_list", "times_possible_note"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and the materials are not known", field)
			}
		}
		if got["recipes_note"] != synthesisListNoteText {
			t.Errorf("recipes_note = %v, want the note on the list", got["recipes_note"])
		}
		e := notKnownEntry(t, got, "holdings")
		if e["why"] != "The game has not written it yet." || !strings.Contains(e["how_to_get_it"].(string), "as the login loads") {
			t.Errorf("the holdings' entry = %v, want engineering_plan's words", e)
		}
		// The warning of the recipe in doubt is still given; none of a
		// material, which is shown by no count.
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "basic recipe of Guardian Gauss Cannon Munitions") {
			t.Errorf("warnings = %q, want the one of the recipe in doubt alone", w)
		}
	})

	t.Run("holdings_not_known_and_can_make_only", func(t *testing.T) {
		v := synthesisView()
		v.Materials = commander.Materials{Known: commander.BeyondLookBack}
		_, got := answerTo(t, &fakeTracker{materials: v}, synthesis, map[string]any{"can_make_only": true})
		if rows := rowsOf(t, got, "recipes"); len(rows) != 0 {
			t.Errorf("rows = %v, want none", rows)
		}
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"holdings"}) {
			t.Errorf("not_known parts = %v, want holdings", parts)
		}
		if got["recipes_note"] != synthesisListNoteText {
			t.Errorf("recipes_note = %v, want the note on the list", got["recipes_note"])
		}
	})

	t.Run("the_notes", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis, map[string]any{"kinds": []string{"Limpets"}})
		if got["times_possible_note"] != synthesisTimesNoteText || got["recipes_note"] != synthesisListNoteText {
			t.Errorf("times_possible_note, recipes_note = %q, %q; want the two notes", got["times_possible_note"], got["recipes_note"])
		}
		// With no row, no row has times_possible, so the note on it is not
		// given; the note on the list is in every answer.
		_, got = answerTo(t, &fakeTracker{materials: synthesisView()}, synthesis, map[string]any{"can_make_only": true})
		if rows := rowsOf(t, got, "recipes"); len(rows) != 0 {
			t.Fatalf("rows = %v, want none: nothing is held", rows)
		}
		if _, ok := got["times_possible_note"]; ok {
			t.Errorf("an answer with no row has times_possible_note")
		}
		if got["recipes_note"] != synthesisListNoteText {
			t.Errorf("recipes_note = %v, want the note on the list", got["recipes_note"])
		}
	})
}

// tableRecipe returns the recipe of the synthesis table of a kind and grade.
func tableRecipe(t *testing.T, kind, grade string) gamedata.SynthesisRecipe {
	t.Helper()
	for _, r := range gamedata.AllSynthesisRecipes() {
		if r.Kind == kind && r.Grade == grade {
			return r
		}
	}
	t.Fatalf("no recipe %s %s", kind, grade)
	return gamedata.SynthesisRecipe{}
}

// TestSynthesisRefusesAnUnknownKind checks that a name in kinds that names
// no kind is refused before the tracker is asked, with the name as typed,
// the name of every kind, the note on the list, the kinds the list lacks,
// that the server holds no recipe for it, which does not mean that it cannot
// be synthesised, and what to do.
func TestSynthesisRefusesAnUnknownKind(t *testing.T) {
	refusal := func(t *testing.T, name string) string {
		t.Helper()
		text := errorTextOf(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis,
			map[string]any{"kinds": []string{"FSD Injection", name}})
		var kinds []string
		for _, r := range gamedata.AllSynthesisRecipes() {
			if !slices.Contains(kinds, r.KindName) {
				kinds = append(kinds, r.KindName)
			}
		}
		wants := []string{
			fmt.Sprintf("No kind of synthesis in the server's list is named %q.", name),
			synthesisListNoteText,
			"So the server holds no recipe for what was named, which does not mean that it cannot be synthesised.",
			"call again with it in kinds", "tell the user that the server has no recipe for it",
		}
		for _, k := range kinds {
			wants = append(wants, fmt.Sprintf("%q", k))
		}
		wants = append(wants, gamedata.SynthesisKindsNotInTable()...)
		for _, w := range wants {
			if !strings.Contains(text, w) {
				t.Errorf("the refusal does not say %q: %s", w, text)
			}
		}
		if strings.Contains(text, `"FSD Injection" names`) || strings.Contains(text, `named "FSD Injection"`) {
			t.Errorf("the refusal names a kind that was found: %s", text)
		}
		return text
	}
	t.Run("unknown", func(t *testing.T) {
		refusal(t, "Banana Munitions")
	})
	t.Run("a_kind_the_table_lacks", func(t *testing.T) {
		for _, k := range gamedata.SynthesisKindsNotInTable() {
			refusal(t, k)
		}
	})
	t.Run("several_unknown_names", func(t *testing.T) {
		// Every unknown name is given, in the order typed, a name typed
		// twice once, and a name that was found is not among them.
		fake := &fakeTracker{materials: synthesisView(madeHoldings()...)}
		text := errorTextOf(t, fake, synthesis,
			map[string]any{"kinds": []string{"Banana Munitions", "FSD Injection", "Caustic Sinks", "Banana Munitions"}})
		if want := `No kind of synthesis in the server's list is named "Banana Munitions" or "Caustic Sinks".`; !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q: %s", want, text)
		}
		if n := strings.Count(text, `"Banana Munitions"`); n != 1 {
			t.Errorf("the refusal names a name typed twice %d times, want once: %s", n, text)
		}
		if fake.calls != 0 {
			t.Errorf("the tracker was asked %d times, want none", fake.calls)
		}
		three := errorTextOf(t, fake, synthesis, map[string]any{"kinds": []string{"Caustic Sinks", "!!!", "Banana Munitions"}})
		if want := `is named "Caustic Sinks", "!!!" or "Banana Munitions".`; !strings.Contains(three, want) {
			t.Errorf("the refusal of three names does not say %q: %s", want, three)
		}
	})
	t.Run("the_tracker_is_not_asked", func(t *testing.T) {
		fake := &fakeTracker{materials: synthesisView(madeHoldings()...)}
		errorTextOf(t, fake, synthesis, map[string]any{"kinds": []string{"Caustic Sinks"}})
		errorTextOf(t, fake, synthesis, map[string]any{"kinds": []string{"!!!"}})
		if fake.calls != 0 {
			t.Errorf("the tracker was asked %d times, want none", fake.calls)
		}
	})
}

// synthesisDescriptionRules is TestDescriptionRules for synthesis.
func synthesisDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{materials: synthesisView(madeHoldings()...)}, synthesis,
		"Lists the synthesis recipes of Elite Dangerous",
		"its ingredients", "how many of each one synthesis needs and the player holds", "how many times the recipe can be made", // what it reports
		"journal files on this pc", "a table bundled with the server", "changes nothing", "calls no outside service", // where each part comes from
		"the game's last full list of materials", "holdings_as_of", "changes_since_list",
		"scarcest ingredient", "counts its recipe alone", "edengineer", "a community tool",
		"recipes_left_out", "unsure", "does not read the ship",
		fmt.Sprintf("up to %d kinds", engineering.MaxSynthesisKinds),    // the limit, from engineering
		fmt.Sprintf("at most %d recipes", engineering.MaxSynthesisRows), // the limit, from engineering
		"as_of is the time of the newest journal line",
	)
}

// schemaOfSynthesis checks the schema of synthesis: the most kinds from
// engineering, can_make_only false by default, no limit and no page, the
// grade words gamedata's, and that the schema refuses what it limits before
// the tracker is asked.
func schemaOfSynthesis(t *testing.T) {
	fake := &fakeTracker{materials: synthesisView(madeHoldings()...)}
	cs, _ := connect(t, fake)
	tool := listedTool(t, cs, synthesis)
	props := viewOf(t, tool.InputSchema).Properties

	kinds := props["kinds"]
	if kinds.MaxItems == nil || *kinds.MaxItems != engineering.MaxSynthesisKinds || kinds.Items == nil || kinds.Items.Type != "string" {
		t.Errorf("kinds maxItems, items = %v, %+v; want %d strings", kinds.MaxItems, kinds.Items, engineering.MaxSynthesisKinds)
	}
	if props["can_make_only"].Default != false {
		t.Errorf("can_make_only default = %v, want false", props["can_make_only"].Default)
	}
	if len(props) != 2 {
		t.Errorf("the schema has %d properties, want kinds and can_make_only", len(props))
	}
	if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
		t.Errorf("annotations = %+v, want read-only and not open-world", tool.Annotations)
	}

	grades := gamedata.SynthesisGrades()
	words := strings.Join(grades[:len(grades)-1], ", ") + " or " + grades[len(grades)-1]
	if text := schemaTextAt(t, tool.OutputSchema, "recipes", "[]", "grade"); !strings.Contains(text, words) {
		t.Errorf("the text of grade = %q, want gamedata's grades, %q", text, words)
	}

	var tooMany []string
	for i := range engineering.MaxSynthesisKinds + 1 {
		tooMany = append(tooMany, fmt.Sprintf("Kind %d", i))
	}
	for _, args := range []map[string]any{{"kinds": tooMany}, {"can_make_only": "yes"}, {"kinds": "FSD Injection"}} {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: synthesis, Arguments: args})
		if err == nil && !res.IsError {
			t.Errorf("the call %v was accepted", args)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// largestSynthesis is every recipe of the table, or MaxSynthesisRows of them
// when it holds more, with the player holding none of any ingredient, so
// that every ingredient has held and missing, the largest count of lines
// since the list, and every warning. The names come from the bundled table,
// which a test cannot lengthen, so each kind's name, effect and ingredient's
// name, and each kind's name in a warning, is counted at longestName
// characters, an effect the row lacks among them, and recipes_left_out is
// counted as present.
func largestSynthesis(t *testing.T) {
	v := synthesisView()
	v.Materials.ChangesSinceList = 999999999
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{materials: v}, synthesis, map[string]any{})
	rows := rowsOf(t, got, "recipes")
	if want := min(len(gamedata.AllSynthesisRecipes()), engineering.MaxSynthesisRows); len(rows) != want {
		t.Fatalf("the answer lists %d recipes, want %d", len(rows), want)
	}
	size := len(text) + len(`"recipes_left_out":999999999,`)
	for _, r := range rows {
		kind := r["kind"].(string)
		size += longestName - len(kind)
		if effect, ok := r["effect"].(string); ok {
			size += longestName - len(effect)
		} else {
			size += len(`"effect":"",`) + longestName
		}
		if _, ok := r["unsure"]; ok {
			size += longestName - len(kind) // the kind is named in its warning too
		}
		for _, in := range rowsOf(t, r, "ingredients") {
			if _, ok := in["missing"]; !ok {
				t.Fatalf("an ingredient has no missing: %v", in)
			}
			size += longestName - len(in["name"].(string))
		}
	}
	t.Logf("largest answer: %d characters of a budget of %d, its names counted at %d characters", size, toolkit.ResultBudgetChars, longestName)
	if size > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", size, toolkit.ResultBudgetChars)
	}
}

// synthesisFields are the property paths synthesis may answer with.
var synthesisFields = append([]string{
	"holdings_as_of", "changes_since_list",
	"recipes", "recipes[]", "recipes[].kind", "recipes[].grade", "recipes[].effect",
	"recipes[].ingredients", "recipes[].ingredients[]", "recipes[].ingredients[].name", "recipes[].ingredients[].needed",
	"recipes[].ingredients[].held", "recipes[].ingredients[].missing",
	"recipes[].times_possible", "recipes[].unsure",
	"recipes_left_out", "times_possible_note", "recipes_note",
}, envelopeFields...)

// onlyListedSynthesis fills the view with a marker in every text of the
// materials it holds, and checks that the answer holds only synthesis's
// fields: the names come from the tables, never from the view, so neither
// the view's name of a material nor its trader group reaches the answer; the
// view's reason a material is in doubt reaches only the warning of that
// material.
func onlyListedSynthesis(t *testing.T) {
	held := madeHoldings()
	held = append(held, holding("tg_shipflightdata", 2), holding("tungsten", 3), holding("mercury", 3))
	for i := range held {
		held[i].Material.Name, held[i].Material.TraderGroup = "M-viewname", "M-viewgroup"
		if held[i].Material.Unsure != "" {
			held[i].Material.Unsure = "M-viewunsure"
		}
	}
	v := synthesisView(held...)
	v.LoginArriving = true
	text, got := answerTo(t, &fakeTracker{materials: v}, synthesis, map[string]any{})
	ws := warningsOf(t, got)
	if !slices.ContainsFunc(ws, func(w string) bool {
		return strings.Contains(w, "tg_shipflightdata") && strings.Contains(w, "M-viewunsure")
	}) {
		t.Errorf("no warning names the material in doubt with the view's reason: %q", ws)
	}
	rest := maps.Clone(got)
	rest["warnings"] = []any{}
	onlyListed(t, text, rest, synthesisFields, nil)
	restText, err := json.Marshal(rest)
	if err != nil {
		t.Fatal(err)
	}
	for _, hidden := range []string{"M-viewname", "M-viewgroup", "M-viewunsure"} {
		if strings.Contains(string(restText), hidden) {
			t.Errorf("the answer holds %s outside its warnings, which no field shows", hidden)
		}
	}
	for _, field := range []string{"holdings_as_of", "changes_since_list", "times_possible_note", "recipes_note"} {
		if _, ok := got[field]; !ok {
			t.Errorf("the answer has no %s: the test no longer reaches it", field)
		}
	}
	reached := map[string]bool{}
	for path := range leaves(got, "") {
		reached[path] = true
	}
	for _, path := range []string{"recipes[].effect", "recipes[].unsure", "recipes[].times_possible", "recipes[].ingredients[].held", "recipes[].ingredients[].missing"} {
		if !reached[path] {
			t.Errorf("the answer has no %s: the test no longer reaches it", path)
		}
	}
}
