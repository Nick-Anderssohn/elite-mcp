package statetools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file turns the entries of an engineering plan, as the model typed
// them, into the entries engineering plans. engineering_plan and
// material_trade both use it: one schema and one function, so that a typed
// entry means the same in every tool. It resolves names and copies the fitted
// module's engineering and the player's standings and holdings, and does no
// arithmetic: every count is engineering's.

// planEntryProps returns the limits of a tool's list of typed plan entries,
// the input property named list: at most engineering.MaxPlanEntries entries,
// each with a target_grade from 1 to engineering.MaxGrade. Every tool that
// takes a plan refines its list with it, so an entry has one schema in all of
// them.
func planEntryProps(list string) map[string]toolkit.Prop {
	maxEntries := engineering.MaxPlanEntries
	lowest, highest := 1.0, float64(engineering.MaxGrade)
	return map[string]toolkit.Prop{
		list:                   {MaxItems: &maxEntries},
		list + ".target_grade": {Min: &lowest, Max: &highest},
	}
}

// planStandings copies out the player's progress with the engineers as
// engineering takes it: each engineer unlocked, by id, with its rank when the
// game gave one, and 0, engineering's rank not known, when it gave none. known
// is false when the progress is not known; the standings are then empty.
// engineering counts from rank 1 with an engineer of no rank and with one not
// in the standings, so the caller words why: only known tells one not unlocked
// from one whose progress is not known.
func planStandings(p commander.Engineers) (standings map[gamedata.EngineerID]engineering.Standing, known bool) {
	standings = map[gamedata.EngineerID]engineering.Standing{}
	if p.Known != commander.KnownYes {
		return standings, false
	}
	for _, s := range p.Named {
		if s.Stage.Given && s.Stage.Value == commander.StageUnlocked {
			st := engineering.Standing{Unlocked: true}
			if s.Rank.Given {
				st.Rank = s.Rank.Value
			}
			standings[s.ID] = st
		}
	}
	return standings, true
}

// holdingCounts copies out the materials the player holds as engineering
// takes them: the count of each, by symbol. The caller checks that they are
// known.
func holdingCounts(m commander.Materials) map[string]int {
	holdings := make(map[string]int, len(m.Held))
	for _, h := range m.Held {
		holdings[h.Symbol] = h.Count
	}
	return holdings
}

// planEntryInput is one entry of a plan as the model typed it. Exactly one of
// FittedModule and ModuleKind is given. Its schema's descriptions are what
// the model reads of each property; the limits of target_grade and label are
// the tool's.
type planEntryInput struct {
	// Blueprint is the blueprint to apply: its English name, matched
	// loosely; words of that name that fit no other blueprint of the module;
	// or the journal's name.
	Blueprint string `json:"blueprint" jsonschema:"The blueprint to apply, by its English name, matched loosely, such as Increased FSD Range; by words of that name that fit no other blueprint of the module, such as Increased Range; or by the journal's name, such as FSD_LongRange."`
	// TargetGrade is the grade to reach, finished.
	TargetGrade int `json:"target_grade" jsonschema:"The grade to reach, finished."`
	// FittedModule is a module fitted to the ship the plan is for, by its
	// slot, its kind or its full name; it must find one module.
	FittedModule string `json:"fitted_module,omitempty" jsonschema:"A module fitted to the ship the plan is for, by its slot (FrameShiftDrive), its kind (frame shift drive) or its full name (Bi-Weave Shield Generator), matched loosely. A kind's name finds every module of that kind, whatever its model: a plain frame shift drive and one with supercruise overcharge alike. A full name finds that model alone. The word must find one module: one that finds several is refused with their slots, and a slot names one. The plan then starts from the engineering it has. Give this or module_kind, not both."`
	// ModuleKind is a kind of module, for one that is not fitted.
	ModuleKind string `json:"module_kind,omitempty" jsonschema:"A kind of module, such as thrusters or shield booster, for one that is not fitted. The word must name one kind: one several kinds share, such as limpet controller, is refused with the kinds it names. The plan then starts from nothing. Give this or fitted_module, not both."`
	// ExperimentalEffect is the effect to apply, by name; empty for none.
	ExperimentalEffect string `json:"experimental_effect,omitempty" jsonschema:"The experimental effect to apply, by its name, matched loosely, such as Mass Manager. Left out, none is planned."`
	// Engineer is the engineer to use, by name; empty to assume one.
	Engineer string `json:"engineer,omitempty" jsonschema:"The engineer to use, by name, matched loosely. Left out, the highest-ranked unlocked engineer who offers the kind of module to target_grade is assumed."`
	// Label is a name for the entry in the answer; empty for none.
	Label string `json:"label,omitempty" jsonschema:"A name for the entry in the answer, at most 40 characters. Left out, the entry is named by its place and its module."`
}

// namesFittedModule says whether an entry of a typed plan names a module
// fitted to a ship: the plan's figures are then of that ship. A plan whose
// entries all name a kind of module uses no ship.
func namesFittedModule(entries []planEntryInput) bool {
	return slices.ContainsFunc(entries, func(e planEntryInput) bool { return e.FittedModule != "" })
}

// planField names a property of a typed entry, as the tool's schema names it.
type planField string

// The properties of a typed entry an error can be about.
const (
	fieldBlueprint    planField = "blueprint"
	fieldFittedModule planField = "fitted_module"
	fieldModuleKind   planField = "module_kind"
	fieldEffect       planField = "experimental_effect"
	fieldEngineer     planField = "engineer"
)

// The errors below carry data, not the words the model reads: the tool that
// answers writes those from the fields. Their Error methods are for logs.

// planEntryError is an error about one typed entry: which entry, which
// property, and what is wrong, as Err. Err is one of the errors of this file,
// a *noSuchModuleError or *notFittedError of findFitted, a
// *severalKindsError of oneKind, a *removedKindError, or an
// *unknownEngineeringError.
type planEntryError struct {
	// Entry is the entry's place in the plan, from 0.
	Entry int
	Field planField
	Err   error
}

func (e *planEntryError) Error() string {
	return fmt.Sprintf("entry %d: %s: %v", e.Entry, e.Field, e.Err)
}

func (e *planEntryError) Unwrap() error { return e.Err }

// moduleChoiceError is an entry that gives neither of fitted_module and
// module_kind, or both. Both says which.
type moduleChoiceError struct {
	Both bool
}

func (e *moduleChoiceError) Error() string {
	if e.Both {
		return "both fitted_module and module_kind are given; give one"
	}
	return "neither fitted_module nor module_kind is given; give one"
}

// loadoutNotKnownError is an entry that names a fitted module while the
// loadout of the ship is not known, for the reason Known gives. It is not an
// error of the call: the tool answers with no plan and names the loadout as
// not known.
type loadoutNotKnownError struct {
	Known commander.Known
}

func (e *loadoutNotKnownError) Error() string {
	return fmt.Sprintf("a fitted module is named and the loadout is %v", e.Known)
}

// severalFittedError is a word that finds more than one fitted module. Slots
// are theirs, in the loadout's order.
type severalFittedError struct {
	Word  string
	Slots []string
}

func (e *severalFittedError) Error() string {
	return fmt.Sprintf("%q finds the modules in %s", e.Word, strings.Join(e.Slots, ", "))
}

// fittedNotInTableError is a fitted module found by its slot whose code no
// table holds: its kind, and so its blueprints, are not known.
type fittedNotInTableError struct {
	Slot string
}

func (e *fittedNotInTableError) Error() string {
	return fmt.Sprintf("the module in %s is in no table", e.Slot)
}

// unknownNameError is a typed name the tables do not find: a kind of module,
// a blueprint or an effect of the entry's module group, or an engineer. The
// planEntryError's Field says which.
//
// For a blueprint or an effect, Group is the entry's module group, and
// Choices are every blueprint or effect it takes, by name, in the table's
// order: a name that fits two of them, a name of another group's and an
// unknown name all get them; they are empty for a group that takes none. For
// a kind of module or an engineer, Group is empty and Choices are the closest
// names.
type unknownNameError struct {
	Word    string
	Group   gamedata.ModuleGroup
	Choices []string
}

func (e *unknownNameError) Error() string {
	return fmt.Sprintf("%q is not found; choices [%s]", e.Word, strings.Join(e.Choices, ", "))
}

// onFootEngineerError is an engineer who works on suits and hand weapons, not
// on ships.
type onFootEngineerError struct {
	Engineer gamedata.Engineer
}

func (e *onFootEngineerError) Error() string {
	return fmt.Sprintf("%s works on suits and hand weapons, not ships", e.Engineer.Name)
}

// resolvePlanEntries turns the entries the model typed into the entries
// engineering plans, in order. loadout is the loadout of the ship the player
// flies; it is read only for an entry that names a fitted module.
//
// For each entry:
//
//   - The module: a fitted module is found by findFitted, the helper
//     ship_loadout uses, among the modules that are not cosmetic: by its
//     slot, then as findModules reads a word: a kind's own name as the kind,
//     a module's name, then the kinds it names otherwise. A word that finds
//     two is an error with their slots. The entry's module group is the
//     fitted module's, and its engineering is copied out as the planner
//     takes it. A kind of module is found with oneKind, and the entry then
//     starts from nothing; a word that names several kinds is a
//     *severalKindsError. A kind the game has removed, found either way, is
//     a *removedKindError: it cannot be engineered. A kind whose engineering
//     is not known, found either way, is an *unknownEngineeringError: the
//     tables hold no blueprint for it to look up.
//   - The blueprint and the effect are looked up within that group, with
//     gamedata.FindBlueprint and gamedata.FindEffect.
//   - The engineer is looked up by name with gamedata.FindEngineer. One who
//     works on suits and hand weapons is refused.
//
// The label and the target grade are passed on as typed: engineering checks
// the grade. The error is a *planEntryError about the first entry, in order,
// that cannot be resolved, and about the first of its properties in the order
// above.
func resolvePlanEntries(typed []planEntryInput, loadout commander.Loadout) ([]engineering.Entry, error) {
	out := make([]engineering.Entry, len(typed))
	for i, in := range typed {
		e, field, err := resolvePlanEntry(in, loadout)
		if err != nil {
			return nil, &planEntryError{Entry: i, Field: field, Err: err}
		}
		out[i] = e
	}
	return out, nil
}

// resolvePlanEntry resolves one typed entry. On an error it also returns the
// property the error is about.
func resolvePlanEntry(in planEntryInput, loadout commander.Loadout) (engineering.Entry, planField, error) {
	e := engineering.Entry{Label: in.Label, TargetGrade: in.TargetGrade}

	fittedGiven, kindGiven := strings.TrimSpace(in.FittedModule) != "", strings.TrimSpace(in.ModuleKind) != ""
	switch {
	case fittedGiven == kindGiven:
		return engineering.Entry{}, fieldFittedModule, &moduleChoiceError{Both: fittedGiven}
	case fittedGiven:
		f, err := fittedFor(in.FittedModule, loadout)
		if err != nil {
			return engineering.Entry{}, fieldFittedModule, err
		}
		e.Group = f.Module.Group
		e.Fitted = fittedEngineering(f)
	default:
		g, ok, suggestions, err := oneKind(in.ModuleKind)
		if err != nil {
			return engineering.Entry{}, fieldModuleKind, err
		}
		if !ok {
			return engineering.Entry{}, fieldModuleKind, &unknownNameError{Word: in.ModuleKind, Choices: suggestions}
		}
		e.Group = g
	}
	err := removedKindOf(e.Group)
	if err == nil {
		err = unknownEngineeringOf(e.Group)
	}
	if err != nil {
		field := fieldModuleKind
		if fittedGiven {
			field = fieldFittedModule
		}
		return engineering.Entry{}, field, err
	}

	b, ok, choices := gamedata.FindBlueprint(e.Group, in.Blueprint)
	if !ok {
		return engineering.Entry{}, fieldBlueprint, &unknownNameError{Word: in.Blueprint, Group: e.Group, Choices: choices}
	}
	e.Blueprint = b

	if strings.TrimSpace(in.ExperimentalEffect) != "" {
		x, ok, choices := gamedata.FindEffect(e.Group, in.ExperimentalEffect)
		if !ok {
			return engineering.Entry{}, fieldEffect, &unknownNameError{Word: in.ExperimentalEffect, Group: e.Group, Choices: choices}
		}
		e.Effect = &x
	}

	if strings.TrimSpace(in.Engineer) != "" {
		who, ok, suggestions := gamedata.FindEngineer(in.Engineer)
		if !ok {
			return engineering.Entry{}, fieldEngineer, &unknownNameError{Word: in.Engineer, Choices: suggestions}
		}
		if who.OnFoot {
			return engineering.Entry{}, fieldEngineer, &onFootEngineerError{Engineer: who}
		}
		e.Engineer = &who
	}
	return e, "", nil
}

// fittedFor finds the one fitted module a word means, among the modules of
// the loadout that are not cosmetic.
func fittedFor(word string, loadout commander.Loadout) (commander.Fitted, error) {
	if loadout.Known != commander.KnownYes {
		return commander.Fitted{}, &loadoutNotKnownError{Known: loadout.Known}
	}
	var modules []commander.Fitted
	for _, f := range loadout.Modules {
		if f.SlotKind != gamedata.SlotCosmetic {
			modules = append(modules, f)
		}
	}
	found, err := findFitted(modules, word)
	if err != nil {
		return commander.Fitted{}, err
	}
	if len(found.found) > 1 {
		slots := make([]string, len(found.found))
		for i, k := range found.found {
			slots[i] = modules[k].Slot
		}
		return commander.Fitted{}, &severalFittedError{Word: word, Slots: slots}
	}
	f := modules[found.found[0]]
	if !f.InTable {
		return commander.Fitted{}, &fittedNotInTableError{Slot: f.Slot}
	}
	return f, nil
}

// fittedEngineering copies a fitted module's engineering out as the planner
// takes it. Its blueprint is named by its key in the blueprints table, found
// with gamedata.BlueprintByJournal; a blueprint the table does not find keeps
// the journal's name, in normal form, which is no key of the table, so the
// planner counts it as another blueprint to replace.
func fittedEngineering(f commander.Fitted) *engineering.Fitted {
	g := f.Engineering
	out := &engineering.Fitted{Slot: f.Slot, Known: g.Known == commander.KnownYes}
	if !out.Known {
		return out
	}
	if g.Engineered() {
		out.BlueprintKey = gamedata.Normalize(g.Blueprint.Value)
		if b, ok := gamedata.BlueprintByJournal(g.BlueprintID.Value, g.Blueprint.Value); ok {
			out.BlueprintKey = b.Key
		}
		out.Grade, out.Progress = g.Grade.Value, g.Progress.Value
	}
	out.EffectKnown = g.EffectKnown == commander.KnownYes
	if out.EffectKnown && g.Effect.Given {
		out.EffectSymbol = g.Effect.Value
	}
	return out
}
