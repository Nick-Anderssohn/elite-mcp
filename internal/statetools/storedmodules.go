package statetools

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// storedModulesName is the tool's name.
const storedModulesName = "stored_modules"

// storedModulesDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first. It says how old the list
// is and what is applied to it, where a transfer is quoted to, which journal
// files are read for it and when a station is named, that modified values
// are not shown, which name of a blueprint and of an effect is which, how
// the filters work, and ends with one example call.
var storedModulesDescription = "Lists the modules the player has in storage in Elite Dangerous, and where each is: " +
	"each module by its English name, class and rating, with the game's code beside it; " +
	"the system and station it is stored at, or that it is in transit and when it arrives; what a transfer of it costs and how long it takes; " +
	"and its engineering: the blueprint, the grade and how far through it the module is, and the experimental effect. " +
	"It reads the game's own journal files on this PC and changes nothing; it calls no outside service. " +
	"The game writes its list of stored modules only when the player opens outfitting, " +
	"so the list is as old as the player's last visit to outfitting, with every later store, retrieval, purchase, sale and fetch applied: " +
	"list_as_of says when the game wrote it, and changes_since_list how many later lines are applied. " +
	"A transfer cost and time are what the game quoted for a transfer to the station in transfers_quoted_to, where it wrote the list, " +
	"not to where the player is now; a module stored since the list, or in transit, has neither. " +
	storedStationSentences +
	"The modified values of a stored module are not shown: the game's list does not hold them. " +
	"blueprint is the journal's own name for a blueprint, such as FSD_LongRange; blueprint_name is its English name on that kind of module, " +
	"such as Increased FSD Range, from a table bundled with the server. " +
	"experimental_effect is the effect's name; the game's list states no effect, so not_known says which engineered modules' effects are not known. " +
	"engineering_not_known is true for a module stored out of a slot whose engineering the server did not know; its engineering is then left out. " +
	"module keeps the modules of one kind or one model, matched loosely: a kind's name, such as frame shift drive or pulse laser, keeps every module of that kind, whatever its model, " +
	"a plain frame shift drive and one with supercruise overcharge alike; a full name, such as Bi-Weave Shield Generator, keeps that model alone; " +
	"a word several kinds share, such as limpet controller, keeps the modules of all of them; " +
	fmt.Sprintf("class keeps those of one class, %d to %d, and rating those of one rating letter, %s to %s; ",
		gamedata.MinModuleClass, gamedata.MaxModuleClass, firstModuleRating(), lastModuleRating()) +
	"a module the server's tables do not know passes none of the three. " +
	"stored_total counts every stored module; modules is one page of those the filters keep, limit at a time; total, page and next_page page through them. " +
	envelopeSentences + "\n" +
	`Example: {"module": "frame shift drive", "class": 5, "rating": "A"}`

// firstModuleRating and lastModuleRating are the best and the worst rating
// letter, for the description.
func firstModuleRating() string { return gamedata.AllModuleRatings()[0] }

func lastModuleRating() string {
	r := gamedata.AllModuleRatings()
	return r[len(r)-1]
}

// storedModulesInput is the tool's arguments.
type storedModulesInput struct {
	Module string `json:"module,omitempty" jsonschema:"Only the modules of this kind (frame shift drive) or this model, by its full name (Bi-Weave Shield Generator), matched loosely. A kind's name keeps every module of that kind, whatever its model: a plain frame shift drive and one with supercruise overcharge alike. A full name keeps that model alone. A word several kinds share (limpet controller) keeps the modules of all of them. Any module when absent."`
	Class  *int   `json:"class,omitempty" jsonschema:"Only the modules of this class: the number of their size, 0 for a utility. One whose class the server does not know, such as a docking computer or Supercruise Assist, is left out; left_out_not_known counts it unless another filter rules it out. Any class when absent."`
	Rating string `json:"rating,omitempty" jsonschema:"Only the modules of this rating letter, A being the best. One whose rating the server does not know, such as most weapons or a docking computer, is left out; left_out_not_known counts it unless another filter rules it out. Any rating when absent."`
	Limit  int    `json:"limit,omitempty" jsonschema:"Most modules on one page."`
	Page   int    `json:"page,omitempty" jsonschema:"Which page of modules, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// storedModulesOutput is the tool's answer. A part that is not known is left
// out and listed in not_known.
type storedModulesOutput struct {
	ListAsOf          string               `json:"list_as_of,omitempty" jsonschema:"When the game last wrote its list of stored modules, in outfitting, in UTC, RFC 3339."`
	ChangesSinceList  *int                 `json:"changes_since_list,omitempty" jsonschema:"How many journal lines written after the list change what is stored; the answer applies each."`
	TransfersQuotedTo *quotedToOutput      `json:"transfers_quoted_to,omitempty" jsonschema:"Where the game wrote the list: every transfer cost and time in the answer is for a transfer to this station, not to where the player is now."`
	Modules           []storedModuleOutput `json:"modules" jsonschema:"One page of the stored modules the filters keep: those at a station first, by system, station and name; then those in transit. Empty when none passes, or when they are not known."`
	StoredTotal       *int                 `json:"stored_total,omitempty" jsonschema:"How many modules are stored, whatever the filters. Absent when they are not known."`
	Total             *int                 `json:"total,omitempty" jsonschema:"How many stored modules the filters keep, on every page. Absent when they are not known."`
	LeftOutNotKnown   *int                 `json:"left_out_not_known,omitempty" jsonschema:"How many stored modules, on every page, were left out because the server does not know what a filter asks about, and nothing it knows of them rules them out: they may be what was asked for. It does not know the rating of most weapons, the class and the rating of a few modules such as a docking computer, Supercruise Assist or the Detailed Surface Scanner, or what a module its tables lack is. Present only above 0; a call without the filters lists them."`
	Page              int                  `json:"page" jsonschema:"This page, from 0."`
	NextPage          *int                 `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more modules."`
	envelope
}

// storedModuleOutput is one stored module.
type storedModuleOutput struct {
	Name   string `json:"name,omitempty" jsonschema:"The module's English name. Absent when the server's tables do not know its code, which is then the only name it has."`
	Class  *int   `json:"class,omitempty" jsonschema:"The module's class: the number of its size, such as 5 for a size 5 frame shift drive; 1 to 4 for a small to huge weapon, and 0 for a utility. Absent when its code does not tell it."`
	Rating string `json:"rating,omitempty" jsonschema:"The module's rating letter. Absent when its code does not tell it, as for most weapons."`
	Mount  string `json:"mount,omitempty" jsonschema:"How a weapon is mounted: fixed, gimballed or turreted. Absent for a module that has no mount."`
	Code   string `json:"code" jsonschema:"The game's code of the module, in lower case."`
	storedPlaceOutput
	Blueprint            string   `json:"blueprint,omitempty" jsonschema:"The blueprint on the module, by the journal's own name, such as FSD_LongRange. Absent when it has no engineering, or its engineering is not known."`
	BlueprintName        string   `json:"blueprint_name,omitempty" jsonschema:"The blueprint's English name on this kind of module, such as Increased FSD Range, from the server's blueprints table. Absent with blueprint, and when the table does not know the blueprint; a warning then says so."`
	Grade                *int     `json:"grade,omitempty" jsonschema:"The blueprint's grade, 1 to 5."`
	GradeProgressPercent *float64 `json:"grade_progress_percent,omitempty" jsonschema:"How far through its grade the module is, 0 to 100."`
	ExperimentalEffect   string   `json:"experimental_effect,omitempty" jsonschema:"The name of the experimental effect on the module. Absent when it has none, and when it is not known, which not_known then says."`
	EngineeringNotKnown  bool     `json:"engineering_not_known" jsonschema:"True when the module's engineering is not known: it was stored out of a slot whose engineering the server did not know. Its blueprint, grade and effect are then left out, and the game's next list of stored modules gives them."`
}

// The parts of stored_modules that can be not known, and how each is worded.
var (
	storedModulesPart = part{
		name: "modules",
		how:  "The game writes its list of stored modules when the player opens outfitting at any station.",
	}
	storedEffectPart = part{
		name: "modules[].experimental_effect",
		how:  "The game writes it in the loadout of a ship the module is fitted to.",
	}
)

// storedModulesDef returns the tool's Def. The class's bounds and the rating
// letters come from gamedata; the page's limits and default from commander.
// The tool reads files on this PC only, so it is not open-world.
func storedModulesDef() toolkit.Def {
	minClass, maxClass := float64(gamedata.MinModuleClass), float64(gamedata.MaxModuleClass)
	props := storedPageProps()
	props["class"] = toolkit.Prop{Min: &minClass, Max: &maxClass}
	props["rating"] = toolkit.Prop{Enum: gamedata.AllModuleRatings()}
	return toolkit.Def{
		Name:        storedModulesName,
		Description: storedModulesDescription,
		OpenWorld:   false,
		Props:       props,
	}
}

func addStoredModules(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, storedModulesDef(), func(ctx context.Context, in storedModulesInput) (storedModulesOutput, error) {
		// A word that names no module and no kind of module is the model's
		// to fix, whatever is stored: it is refused before the tracker is
		// asked.
		if in.Module != "" {
			if f := findModules(in.Module, 0, nil); !f.named {
				return storedModulesOutput{}, noStoredModuleError(in.Module, f.suggestions)
			}
		}
		v, err := ask(ctx, e, t.StoredModules, func(v commander.StoredModulesView) commander.Meta { return v.Meta })
		if err != nil {
			return storedModulesOutput{}, err
		}
		return storedModulesOut(v, in), nil
	})
}

// storedModulesOut maps a view to the answer, field by field, keeping the
// modules the filters pass, with the page the arguments ask for and the
// warnings of the modules it shows. Only the fields named here reach the
// model. The order and every figure are commander's.
func storedModulesOut(v commander.StoredModulesView, in storedModulesInput) storedModulesOutput {
	out := storedModulesOutput{Modules: []storedModuleOutput{}, Page: in.Page}
	l := v.StoredModules
	if l.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{storedModulesPart.missing(l.Known)})
		return out
	}
	out.ListAsOf = timestamp(l.ListedAt)
	out.ChangesSinceList = ptr(l.ChangesSinceList)
	out.TransfersQuotedTo = quotedToOut(l.QuotedTo)
	out.StoredTotal = ptr(len(l.Modules))

	kept, leftOutNotKnown := keptStoredModules(l.Modules, in)
	out.Total, out.LeftOutNotKnown = ptr(len(kept)), aboveZero(leftOutNotKnown)
	shown, next := pageOf(kept, storedLimit(in.Limit), in.Page)
	out.NextPage = next

	unknownBlueprints, effectsNotKnown := 0, 0
	for _, m := range shown {
		row := storedModuleOut(m)
		if row.Blueprint != "" && row.BlueprintName == "" {
			unknownBlueprints++
		}
		if e := m.Engineering; e.Engineered() && e.EffectKnown != commander.KnownYes {
			effectsNotKnown++
		}
		out.Modules = append(out.Modules, row)
	}

	var missing []notKnown
	if effectsNotKnown > 0 {
		n := storedEffectPart.missing(commander.NotKnownSinceAChange)
		n.Why = fmt.Sprintf("Not known for %s: %s came from the game's list of stored modules, which states no experimental effect, "+
			"or was stored out of a slot whose effect the server did not know.",
			plural(effectsNotKnown, "engineered module listed", "engineered modules listed"), isAre(effectsNotKnown, "it", "each"))
		missing = append(missing, n)
	}
	warnings := commander.StoredModuleWarnings(shown)
	if unknownBlueprints > 0 {
		warnings = append(warnings, commander.Warning{Kind: commander.WarnBlueprintNotInTable, Count: unknownBlueprints})
	}
	out.envelope = newEnvelope(withWarnings(v.Meta, warnings...), missing)
	return out
}

// keptStoredModules returns the stored modules every filter of the arguments
// keeps, in their order, and how many of the others are left out only because
// the server does not know what a filter asks about. Each filter judges a
// module once: the word in module, as findModules reads it for ship_loadout
// too, and the class and the rating, by what the module's code tells. A module
// the tables do not know can be judged by none of the three.
func keptStoredModules(all []commander.StoredModule, in storedModulesInput) (kept []commander.StoredModule, leftOutNotKnown int) {
	var named []int
	if in.Module != "" {
		named = findModules(in.Module, len(all), func(i int) (gamedata.Module, bool) { return all[i].Module, all[i].InTable }).found
	}
	return sift(all, func(i int) verdict {
		m, inTable := all[i].Module, all[i].InTable
		var verdicts []verdict
		if in.Module != "" {
			verdicts = append(verdicts, matches(inTable, slices.Contains(named, i)))
		}
		if in.Class != nil {
			verdicts = append(verdicts, matches(inTable && m.HasClass, m.Class == *in.Class))
		}
		if in.Rating != "" {
			verdicts = append(verdicts, matches(inTable && m.Rating != "", m.Rating == in.Rating))
		}
		return judgedBy(verdicts...)
	})
}

// storedModuleOut maps one stored module to its row: by the rule of
// ship_loadout's rows, without slot and modified values. Whether the journal
// called the module hot is not shown: the game's update 4.5.0.0 did away
// with hot modules.
func storedModuleOut(m commander.StoredModule) storedModuleOutput {
	row := storedModuleOutput{
		Code:              m.Code,
		storedPlaceOutput: storedPlaceOut(m.Place, m.TransferCost, m.TransferTime),
	}
	row.Name, row.Class, row.Rating, row.Mount = moduleNames(m.Module, m.InTable)
	e := m.Engineering
	if e.Known != commander.KnownYes {
		row.EngineeringNotKnown = true
		return row
	}
	if !e.Engineered() {
		return row
	}
	b := blueprintOut(e, m.Module, m.InTable)
	row.Blueprint, row.BlueprintName, row.Grade, row.GradeProgressPercent = b.blueprint, b.name, b.grade, b.progressPercent
	if e.EffectKnown == commander.KnownYes && e.Effect.Given && e.Effect.Value != "" {
		row.ExperimentalEffect = effectName(e)
	}
	return row
}

// effectName is the name of a module's experimental effect: the one the
// journal gave, else the effects table's English name for its code, else
// its code.
func effectName(e commander.FittedEngineering) string {
	if e.EffectName.Given && e.EffectName.Value != "" {
		return e.EffectName.Value
	}
	if fx, ok := gamedata.EffectBySymbol(e.Effect.Value); ok {
		return fx.Name
	}
	return e.Effect.Value
}

// noStoredModuleError is the text the model reads when module names no
// module and no kind of module, with the closest names when there are any.
func noStoredModuleError(word string, suggestions []string) error {
	if len(suggestions) == 0 {
		return toolkit.UserError(fmt.Sprintf("No module or kind of module is named %q. "+
			"Call again without module to see every stored module, and name one as its row does.", word))
	}
	quoted := make([]string, len(suggestions))
	for i, s := range suggestions {
		quoted[i] = fmt.Sprintf("%q", s)
	}
	return toolkit.UserError(fmt.Sprintf("No module or kind of module is named %q. The closest names are: %s. "+
		"If one of them is what the user meant, call again with it in module; otherwise call without module to see every stored module.",
		word, strings.Join(quoted, ", ")))
}
