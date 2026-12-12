package statetools

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file is the synthesis tool: for each recipe of gamedata's synthesis
// table, its ingredients set against what the player holds, and how many
// times it can be made. gamedata owns the recipes and what the table is
// known to lack, engineering the count, and commander the holdings; the tool
// sums nothing. The table is known to be incomplete, so no text here says
// that something cannot be synthesised, or that the game has no recipe for
// something because the server's list holds none.

// synthesisName is the tool's name.
const synthesisName = "synthesis"

// synthesisTimesNote is the note an answer carries on times_possible, and
// the description's words on it: each recipe is counted alone.
const synthesisTimesNote = "Each times_possible counts its recipe alone, from everything the player holds, " +
	"so recipes that share a material cannot all be made that many times."

// synthesisListNote is the note every answer carries on the list of
// recipes, and the description's words on it: whose list it is, of what
// date, and that a recipe the server's list lacks may still be in the game.
// It speaks of the server's list, never of the answer, since an answer kept
// to some kinds leaves out recipes the server does hold.
var synthesisListNote = "The recipes come from the synthesis list of EDEngineer, a community tool, as it stood in " + gamedata.SynthesisListDate +
	", so the server's list may lack recipes the game has added since: " +
	"that the server's list holds no recipe for something does not mean that the game has none."

// synthesisDescription is what the model reads to decide when and how to
// call the tool. What the tool reports comes first. It says what held is,
// what unloggedGainSentences says of a gain of materials the game does not
// log, the rule of the count with the note on times_possible, whose list it
// is, in the note on the list, with the counts of the table, what the list
// lacks with gamedata's list of kinds, that a row in doubt is counted with a
// warning, what is not shown, the arguments and the case of materials not
// known, and ends with one example call.
var synthesisDescription = "Lists the synthesis recipes of Elite Dangerous set against the materials the player holds: " +
	"each recipe with its ingredients, how many of each one synthesis needs and the player holds, and how many times the recipe can be made from what is held. " +
	"It reads the materials from the game's own journal files on this PC and the recipes from a table bundled with the server; " +
	"it changes nothing and calls no outside service. " +
	"held is the game's last full list of materials, written at every login, with every later change applied: " +
	"holdings_as_of says when the game wrote it, and changes_since_list how many later lines held includes. " +
	unloggedGainSentences +
	"A recipe can be made as many times as its scarcest ingredient allows: for each ingredient, held divided by needed, rounded down; " +
	"times_possible is the smallest of those. " + synthesisTimesNote + " " +
	"missing is needed less held, given only where held is below needed. " +
	synthesisListNote + " " + synthesisCountSentence() +
	"kind is EDEngineer's name for what is synthesised, and effect its text for what the recipe gives, absent where it names nothing beyond the kind. " +
	"grade is " + orList(gamedata.SynthesisGrades()) + ", lowest first; every kind has a " + gamedata.SynthesisGrades()[0] + " recipe. " +
	"Other sources list recipes for kinds the server's list lacks: " + andList(gamedata.SynthesisKindsNotInTable()) +
	"; and the server does not know whether the game has added other recipes since. " +
	"The sources disagree on a few recipes: such a row is counted from the ingredients the server's table holds, gives the reason in unsure, and the answer carries a warning. " +
	"Which modules a recipe refills, and by how much, is not shown beyond effect, because no source the server may copy from says; " +
	"and the tool does not read the ship: not its ammunition, its limpets or the room in its cargo hold. " +
	"With no argument, every recipe is listed, by kind and then " + strings.Join(gamedata.SynthesisGrades(), ", ") + ". " +
	"Name up to " + strconv.Itoa(engineering.MaxSynthesisKinds) + " kinds in kinds to list only their recipes: " +
	"a name names the kind of that name, ignoring case, spaces, punctuation and a final s on a word, " +
	"or else every kind whose name holds its words in their order, so that SRV names the three SRV kinds; " +
	"a name that names no kind is refused with the name of every kind. " +
	"can_make_only keeps only the recipes that can be made at least once. " +
	"At most " + strconv.Itoa(engineering.MaxSynthesisRows) + " recipes are listed, and recipes_left_out counts the rest. " +
	"When the materials held are not known, the recipes are listed with needed alone, none with can_make_only, and not_known says why. " +
	envelopeSentences + "\n" +
	`Example: {"kinds": ["FSD Injection"]}`

// synthesisCountSentence gives the number of recipes and of kinds the
// server's list holds, counted from the table and not typed.
func synthesisCountSentence() string {
	recipes := gamedata.AllSynthesisRecipes()
	return fmt.Sprintf("The server's list holds %d recipes of %d kinds. ", len(recipes), len(synthesisKindNames(recipes)))
}

// synthesisKindNames returns the name of every kind of recipes, each once,
// in their order.
func synthesisKindNames(recipes []gamedata.SynthesisRecipe) []string {
	var names []string
	for _, r := range recipes {
		if !slices.Contains(names, r.KindName) {
			names = append(names, r.KindName)
		}
	}
	return names
}

// orList joins names as a sentence offers a choice: "a", "a or b", "a, b or
// c".
func orList(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// synthesisInput is the tool's arguments.
type synthesisInput struct {
	Kinds       []string `json:"kinds,omitempty" jsonschema:"Kinds of synthesis to list the recipes of, each by its name as kind gives it (FSD Injection), ignoring case, spaces, punctuation and a final s on a word; or by words of names, kept in their order, which name every kind whose name holds them (SRV names every SRV kind). A name that names no kind is refused with the name of every kind. Left out, every kind is listed."`
	CanMakeOnly bool     `json:"can_make_only,omitempty" jsonschema:"Only the recipes that can be made at least once from what the player holds. No recipe is kept when the materials the player holds are not known."`
}

// synthesisOutput is the tool's answer. When the materials the player holds
// are not known, the recipes have needed alone and not_known says why.
type synthesisOutput struct {
	HoldingsAsOf      string                  `json:"holdings_as_of,omitempty" jsonschema:"When the game last wrote the full list of the player's materials, in UTC, RFC 3339. It writes one at every login; held counts that list with every later change applied. Absent when the materials the player holds are not known."`
	ChangesSinceList  *int                    `json:"changes_since_list,omitempty" jsonschema:"How many journal lines after that list held includes. Absent with holdings_as_of."`
	Recipes           []synthesisRecipeOutput `json:"recipes" jsonschema:"One row for each recipe kept, by kind and then by grade. Empty when none passes the filters."`
	RecipesLeftOut    *int                    `json:"recipes_left_out,omitempty" jsonschema:"How many more recipes passed the filters than are listed. Present only when some are left out."`
	TimesPossibleNote string                  `json:"times_possible_note,omitempty" jsonschema:"Present when a row has times_possible: how to read it."`
	RecipesNote       string                  `json:"recipes_note" jsonschema:"Whose list the recipes come from, and what that means for a recipe the list lacks."`
	envelope
}

// synthesisRecipeOutput is one recipe.
type synthesisRecipeOutput struct {
	Kind          string                      `json:"kind" jsonschema:"EDEngineer's name for what the recipe synthesises, such as FSD Injection."`
	Grade         string                      `json:"grade" jsonschema:"The recipe's grade: basic, standard or premium."`
	Effect        string                      `json:"effect,omitempty" jsonschema:"EDEngineer's text for what the recipe gives, such as +25% Jump Range. Absent where EDEngineer names nothing the recipe gives beyond its kind, as for the basic recipe of most kinds."`
	Ingredients   []synthesisIngredientOutput `json:"ingredients" jsonschema:"What one synthesis spends, in the order EDEngineer lists it."`
	TimesPossible *int                        `json:"times_possible,omitempty" jsonschema:"How many times the recipe can be made from everything the player holds, the recipe counted alone: for each ingredient, held divided by needed, rounded down, and the smallest of those. Absent when the materials the player holds are not known."`
	Unsure        string                      `json:"unsure,omitempty" jsonschema:"Why the server's synthesis table holds this recipe in doubt: the sources disagree on its ingredients. Present only then; the recipe is counted from the ingredients listed."`
}

// synthesisIngredientOutput is one ingredient of a recipe.
type synthesisIngredientOutput struct {
	Name    string `json:"name" jsonschema:"The material's English name, as the server's materials table gives it."`
	Needed  int    `json:"needed" jsonschema:"How many one synthesis spends."`
	Held    *int   `json:"held,omitempty" jsonschema:"How many the player holds. Absent when the materials the player holds are not known."`
	Missing *int   `json:"missing,omitempty" jsonschema:"How many more one synthesis needs than are held: needed less held. Present only when held is below needed."`
}

// synthesisDef returns the tool's Def. The most kinds one call may name
// comes from engineering. The tool reads files on this PC only, so it is not
// open-world.
func synthesisDef() toolkit.Def {
	maxKinds := engineering.MaxSynthesisKinds
	return toolkit.Def{
		Name:        synthesisName,
		Description: synthesisDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"kinds":         {MaxItems: &maxKinds},
			"can_make_only": {Default: false},
		},
	}
}

// addSynthesis registers the tool. The kinds are found before the tracker
// is asked, which it is once, for the materials.
func addSynthesis(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, synthesisDef(), func(ctx context.Context, in synthesisInput) (synthesisOutput, error) {
		recipes, err := synthesisRecipesOf(in.Kinds)
		if err != nil {
			return synthesisOutput{}, err
		}
		v, err := ask(ctx, e, t.Materials, func(v commander.MaterialsView) commander.Meta { return v.Meta })
		if err != nil {
			return synthesisOutput{}, err
		}
		var holdings map[string]int
		if v.Materials.Known == commander.KnownYes {
			holdings = holdingCounts(v.Materials)
		}
		r := engineering.Synthesis(engineering.SynthesisRequest{Recipes: recipes, Holdings: holdings, CanMakeOnly: in.CanMakeOnly})
		return synthesisOut(v, r), nil
	})
}

// synthesisRecipesOf returns the recipes of the kinds the names name, each
// kind once, in the order of gamedata.AllSynthesisRecipes; every recipe when
// no name is given. A name that names no kind is the error the model reads,
// which gives every such name, in the order typed, a name typed twice once.
func synthesisRecipesOf(names []string) ([]gamedata.SynthesisRecipe, error) {
	all := gamedata.AllSynthesisRecipes()
	if len(names) == 0 {
		return all, nil
	}
	var kinds, unknown []string
	var every []string
	for _, name := range names {
		found, choices := gamedata.FindSynthesisKinds(name)
		if len(found) == 0 {
			if !slices.Contains(unknown, name) {
				unknown = append(unknown, name)
			}
			every = choices
			continue
		}
		kinds = append(kinds, found...)
	}
	if len(unknown) > 0 {
		return nil, unknownSynthesisKindError(unknown, every)
	}
	var out []gamedata.SynthesisRecipe
	for _, r := range all {
		if slices.Contains(kinds, r.Kind) {
			out = append(out, r)
		}
	}
	return out, nil
}

// unknownSynthesisKindError is the text the model reads for names in kinds
// that name no kind: each name as typed, the name of every kind, the note on
// the list, the kinds gamedata says the list lacks, that the server holds no
// recipe for what was named, which does not mean that it cannot be
// synthesised, and what to do.
func unknownSynthesisKindError(unknown, every []string) error {
	quoted := make([]string, len(unknown))
	for i, n := range unknown {
		quoted[i] = strconv.Quote(n)
	}
	return toolkit.UserError(fmt.Sprintf("No kind of synthesis in the server's list is named %s. The kinds it holds recipes for are: %s. %s "+
		"Other sources list recipes for kinds the server's list lacks: %s. "+
		"So the server holds no recipe for what was named, which does not mean that it cannot be synthesised. "+
		"If one of the kinds listed is what the user meant, call again with it in kinds; "+
		"otherwise tell the user that the server has no recipe for it.",
		orList(quoted), quoteAll(every), synthesisListNote, andList(gamedata.SynthesisKindsNotInTable())))
}

// synthesisOut maps the view and engineering's result to the answer. Only
// the fields named here reach the model, and every figure is engineering's.
func synthesisOut(v commander.MaterialsView, r engineering.SynthesisResult) synthesisOutput {
	out := synthesisOutput{Recipes: []synthesisRecipeOutput{}, RecipesNote: synthesisListNote}
	var missing []notKnown
	m := v.Materials
	if r.HoldingsKnown {
		out.HoldingsAsOf = timestamp(m.ListedAt)
		out.ChangesSinceList = ptr(m.ChangesSinceList)
	} else {
		missing = append(missing, holdingsPart.missing(m.Known))
	}
	for _, row := range r.Rows {
		out.Recipes = append(out.Recipes, synthesisRecipeOut(row, r.HoldingsKnown))
	}
	if r.RowsLeftOut > 0 {
		out.RecipesLeftOut = ptr(r.RowsLeftOut)
	}
	if r.HoldingsKnown && len(r.Rows) > 0 {
		out.TimesPossibleNote = synthesisTimesNote
	}

	out.envelope = newEnvelope(v.Meta, missing)
	out.Warnings = append(out.Warnings, synthesisWarnings(m, r)...)
	return out
}

// synthesisRecipeOut maps one row of engineering's result to its row.
func synthesisRecipeOut(row engineering.SynthesisRow, holdingsKnown bool) synthesisRecipeOutput {
	out := synthesisRecipeOutput{
		Kind: row.Recipe.KindName, Grade: row.Recipe.Grade, Effect: row.Recipe.Effect, Unsure: row.Recipe.Unsure,
		Ingredients: make([]synthesisIngredientOutput, len(row.Ingredients)),
	}
	for i, in := range row.Ingredients {
		name := in.Material.Symbol
		if in.InTable {
			name = in.Material.Name
		}
		ing := synthesisIngredientOutput{Name: name, Needed: in.Needed}
		if holdingsKnown {
			ing.Held = ptr(in.Held)
			if in.Missing > 0 {
				ing.Missing = ptr(in.Missing)
			}
		}
		out.Ingredients[i] = ing
	}
	if holdingsKnown {
		out.TimesPossible = ptr(row.Times)
	}
	return out
}

// synthesisWarnings words what the rows shown add to the view's own
// warnings, in order: when the materials are known, the warnings of the
// distinct ingredients shown, each as the player's materials give it; then
// one for each row shown that is in doubt.
func synthesisWarnings(m commander.Materials, r engineering.SynthesisResult) []string {
	var out []string
	if r.HoldingsKnown {
		var symbols []string
		var shown []commander.MaterialHolding
		for _, row := range r.Rows {
			for _, in := range row.Ingredients {
				if !slices.Contains(symbols, in.Material.Symbol) {
					symbols = append(symbols, in.Material.Symbol)
					shown = append(shown, m.Holding(in.Material.Symbol))
				}
			}
		}
		for _, w := range commander.MaterialWarnings(shown) {
			out = append(out, warningText(w))
		}
	}
	for _, row := range r.Rows {
		if row.Recipe.Unsure != "" {
			out = append(out, synthesisDoubtText(row.Recipe))
		}
	}
	return out
}

// synthesisDoubtText is the warning of a recipe in doubt shown: it names the
// kind and the grade, says that the recipe is counted from the ingredients
// the table holds, which may be wrong, and repeats the table's reason.
func synthesisDoubtText(r gamedata.SynthesisRecipe) string {
	return fmt.Sprintf("The server's synthesis table marks the %s recipe of %s as in doubt: it is counted from the ingredients listed, "+
		"so its times_possible may be wrong. %s", r.Grade, r.KindName, r.Unsure)
}
