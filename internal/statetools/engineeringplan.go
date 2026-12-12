package statetools

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// engineeringPlanName is the tool's name.
const engineeringPlanName = "engineering_plan"

// maxPlanLabelChars is the most characters an entry's label may have.
const maxPlanLabelChars = 40

// engineeringPlanDescription is what the model reads to decide when and how
// to call the tool. What the tool works out comes first. It says that the
// plan is passed with each call and nothing is stored, where each part comes
// from, what unloggedGainSentences says of a gain of materials the game does
// not log, how rolls are counted and the note on moving up early, which engineer
// is assumed, how a grade above the player's rank is counted and that the
// totals leave out the rolls that raise the rank, what is said of Merc Coin, that it plans ship modules only, that a kind of module the game
// has removed is refused, and so is one whose engineering is not known, each
// named from gamedata's list, and ends with one example call. One sentence
// names ship_id, and says that the ship's name and ident then leave the PC.
var engineeringPlanDescription = "Works out what an engineering plan for the player's ship in Elite Dangerous takes: " +
	"for each entry, a blueprint to a grade on one module, with an experimental effect if asked for, the rolls and materials of each grade still to do and of the effect; " +
	"and for the whole plan, each material's need, what the player holds and the shortfall, and the rolls in all. " +
	"The plan is passed with each call, up to " + strconv.Itoa(engineering.MaxPlanEntries) + " entries, and nothing is stored between calls. " +
	"It reads the ship's loadout, the materials the player holds and the player's ranks with the engineers from the game's own journal files on this PC, " +
	"and the recipes from a table bundled with the server; it changes nothing and calls no outside service. " +
	"With ship_id it plans for that ship; the ship's name and ident then leave the PC with the answer. " +
	unloggedGainSentences +
	"An entry on a fitted module starts from the engineering the module has: from its grade and progress when it has the same blueprint, and from nothing when another blueprint is replaced. " +
	"The rolls a grade takes are 5 - rank + grade, with rank the player's rank with the engineer, so at rank 5 grade 1 takes one roll and grade 5 five; " +
	"each roll spends the grade's recipe once, and an experimental effect is one roll with its own recipe. " +
	"The rolls are counted as the full path, every grade finished before the next is started; the game may let the player move up one roll early on a grade of four or five rolls, which early_move_note says when it applies. " +
	"When no engineer is named, the highest-ranked unlocked engineer who offers the kind of module to the target grade is assumed, the first by name between two of one rank, and engineer_assumed says so; " +
	"when none of them is unlocked, the entry is still planned and engineers_who_offer_it lists who to unlock. " +
	"A grade above the player's rank with the engineer is counted at the lowest rank that allows it, the grade's own number, and rank_must_rise_first says the rank must rise first; the totals leave out the rolls that raise it, as rank_rise_note then says. " +
	"A need above a material's cap is said, not refused: the player must gather and spend it in parts. " +
	"Merc Coin, the cost of the blueprints of 2026, is shown and not compared with anything the player holds, because the server cannot read it. " +
	"It plans ship modules only, not suits or hand weapons. " +
	"A kind of module the game has removed is not offered: an entry on one is refused, by module_kind or by fitted_module. The kinds it has removed: " + removedKindsListed() + ". " +
	kindsOfUnknownEngineeringSentence("an entry on one is refused, by module_kind or by fitted_module") +
	envelopeSentences + "\n" +
	`Example: {"entries": [{"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drive", "experimental_effect": "Mass Manager"}]}`

// engineeringPlanInput is the tool's arguments. ShipID is nil when ship_id
// is left out or null; 0 is a ship's id.
type engineeringPlanInput struct {
	ShipID  *uint64          `json:"ship_id,omitempty" jsonschema:"The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to plan for that ship in place of the ship the player flies: every fitted_module of the plan is then a module of that ship, as the game last wrote its loadout, with every change the journal logged while it was flown since. The answer then gives ship and, when that loadout is known, loadout_as_of, and ship_in_storage for a ship in storage. The materials and the ranks with the engineers are the player's, whatever the ship. An id that is not one of the player's ships, such as that of a ship that was sold, is refused, and so is an id the server cannot place for want of the game's list of stored ships. Leave it out for the ship flown: 0 is a ship's id."`
	Entries []planEntryInput `json:"entries" jsonschema:"The plan: one entry for each blueprint to apply to one module, at least one. Each gives blueprint, target_grade, and exactly one of fitted_module and module_kind."`
}

// engineeringPlanOutput is the tool's answer. When an entry names a fitted
// module and the loadout is not known, it holds no plan: entries and the
// totals are absent, and not_known names the loadout. ship, loadout_as_of
// and ship_in_storage are given only when ship_id was.
type engineeringPlanOutput struct {
	Ship             *shipOutput          `json:"ship,omitempty" jsonschema:"The ship the plan is for. Present only when ship_id was given."`
	LoadoutAsOf      string               `json:"loadout_as_of,omitempty" jsonschema:"When the game last wrote that ship's loadout, in UTC, RFC 3339. It writes the next one when the player leaves outfitting, boards the ship or logs in aboard it. A fitted_module entry starts from the engineering of that loadout, with every change the journal logged since. Present only when ship_id was given; absent and listed in not_known as loadout when the loadout is not known."`
	ShipInStorage    *bool                `json:"ship_in_storage,omitempty" jsonschema:"Present, and true, only when the plan is for a ship in storage, named by ship_id."`
	Entries          []planEntryOutput    `json:"entries,omitempty" jsonschema:"One for each entry of the plan, in order. Absent when the plan could not be worked out; not_known then says why."`
	Materials        []planMaterialOutput `json:"materials,omitempty" jsonschema:"One row for each material the plan needs, the largest shortfall first, then the largest need. Absent with entries."`
	RollsTotal       *int                 `json:"rolls_total,omitempty" jsonschema:"Every roll of every entry, the experimental effects included, counted as the full path. The rolls that raise a rank with an engineer are not among them, which rank_rise_note says when a grade is marked rank_must_rise_first. Absent with entries."`
	MercCoinTotal    *int                 `json:"merc_coin_total,omitempty" jsonschema:"The Merc Coin every grade planned costs, in all. Present only when above 0. It is not compared with what the player holds, which the server cannot read."`
	KindsShort       *int                 `json:"kinds_short,omitempty" jsonschema:"How many materials have a shortfall. Absent when the materials the player holds are not known."`
	HoldingsAsOf     string               `json:"holdings_as_of,omitempty" jsonschema:"When the game last wrote the full list of the player's materials, in UTC, RFC 3339. It writes one at every login; held counts that list with every later change applied."`
	ChangesSinceList *int                 `json:"changes_since_list,omitempty" jsonschema:"How many journal lines after that list held includes."`
	EarlyMoveNote    string               `json:"early_move_note,omitempty" jsonschema:"Present when a grade of the plan takes four or five rolls: the game may then let the player move up one roll early, which rolls_total does not count on."`
	RankRiseNote     string               `json:"rank_rise_note,omitempty" jsonschema:"Present when a grade of the plan is marked rank_must_rise_first: rolls_total and materials then leave out the rolls that raise the player's rank with the engineer, and no estimate of them is given."`
	envelope
}

// planEntryOutput is one entry of the plan.
type planEntryOutput struct {
	Label               string            `json:"label" jsonschema:"The entry's label: the one given, or else its place and its module."`
	Module              string            `json:"module" jsonschema:"The module: the fitted module's English name, or the kind of module given."`
	Slot                string            `json:"slot,omitempty" jsonschema:"The slot of the fitted module, as the game names it. Absent for a kind of module."`
	Blueprint           string            `json:"blueprint" jsonschema:"The blueprint's English name on this kind of module."`
	TargetGrade         int               `json:"target_grade" jsonschema:"The grade to reach, finished."`
	Engineer            string            `json:"engineer,omitempty" jsonschema:"The engineer the entry is counted with: the one named, or the one assumed. Absent when none was named and either none who offers the target grade is unlocked or the player's progress with the engineers is not known."`
	EngineerAssumed     bool              `json:"engineer_assumed" jsonschema:"True when no engineer was named and engineer is the highest-ranked unlocked one who offers the kind of module to the target grade."`
	EngineerUnlocked    bool              `json:"engineer_unlocked" jsonschema:"Whether the player has unlocked engineer. False also when the player's progress with the engineers is not known; not_known then names engineer_progress."`
	EngineerRank        *int              `json:"engineer_rank,omitempty" jsonschema:"The player's rank with engineer, 1 to 5. Absent when engineer is not unlocked."`
	EngineersWhoOfferIt []string          `json:"engineers_who_offer_it,omitempty" jsonschema:"Only when no engineer was named and none who offers the kind of module to the target grade is unlocked, or the player's progress with the engineers is not known: every engineer who does, by name, to unlock first. Absent when an engineer was named."`
	StartsAt            planStartOutput   `json:"starts_at" jsonschema:"Where the entry starts."`
	Grades              []planGradeOutput `json:"grades" jsonschema:"One row for each grade still to do, lowest first. Empty when the module is already at the target grade, finished."`
	ExperimentalEffect  *planEffectOutput `json:"experimental_effect,omitempty" jsonschema:"The experimental effect asked for. Absent when none was."`
	Rolls               int               `json:"rolls" jsonschema:"Every roll of the entry, the experimental effect's included."`
	Notes               []string          `json:"notes,omitempty" jsonschema:"Things to know about this entry, one sentence each."`
}

// planStartOutput is where an entry starts.
type planStartOutput struct {
	Grade           int     `json:"grade" jsonschema:"The grade the entry starts at."`
	ProgressPercent float64 `json:"progress_percent" jsonschema:"How far through that grade the module already is, 0 to 100."`
	From            string  `json:"from" jsonschema:"loadout: from the engineering the fitted module has; nothing: from no engineering."`
}

// planGradeOutput is one grade an entry still has to do.
type planGradeOutput struct {
	Grade             int              `json:"grade" jsonschema:"The grade, 1 to 5."`
	Rolls             int              `json:"rolls" jsonschema:"How many rolls the grade still takes."`
	RankMustRiseFirst bool             `json:"rank_must_rise_first" jsonschema:"True when the grade is above the player's rank with the engineer: it is counted at the lowest rank that allows it, and the rank must rise first, by rolls not counted here. When the player's progress with the engineers is not known, every grade is counted at its own rank and so marked, which may not hold for the player."`
	Materials         []planIngredient `json:"materials" jsonschema:"What all the rolls of the grade spend: each roll spends the grade's recipe once. Empty when recipe_not_known."`
	MercCoin          *int             `json:"merc_coin,omitempty" jsonschema:"What all the rolls of the grade cost in Merc Coin. Present only when there is a cost."`
	RecipeNotKnown    bool             `json:"recipe_not_known,omitempty" jsonschema:"True when the server's tables have no agreed recipe for the grade: the totals leave it out."`
}

// planEffectOutput is an entry's experimental effect.
type planEffectOutput struct {
	Name           string           `json:"name" jsonschema:"The experimental effect's English name."`
	Rolls          int              `json:"rolls" jsonschema:"1, or 0 when it is already applied."`
	AlreadyApplied bool             `json:"already_applied" jsonschema:"True when the fitted module keeps its blueprint and already has the effect."`
	Materials      []planIngredient `json:"materials" jsonschema:"What applying it spends. Empty when it takes no roll or recipe_not_known."`
	RecipeNotKnown bool             `json:"recipe_not_known,omitempty" jsonschema:"True when the server's tables have no agreed recipe for it: one roll whose materials are not known, left out of the totals."`
}

// planIngredient is one material of a grade's or an effect's rolls.
type planIngredient struct {
	Name  string `json:"name" jsonschema:"The material's English name, or its symbol when the server's table does not know it."`
	Count int    `json:"count" jsonschema:"How many."`
}

// planMaterialOutput is what the plan needs of one material.
type planMaterialOutput struct {
	Name         string   `json:"name,omitempty" jsonschema:"The material's English name. Absent when the server's table does not know its symbol."`
	Symbol       string   `json:"symbol" jsonschema:"The game's symbol of the material, in lower case."`
	Category     string   `json:"category,omitempty" jsonschema:"raw, manufactured or encoded. Absent when the server's table does not know the material."`
	Grade        *int     `json:"grade,omitempty" jsonschema:"The material's grade, 1 to 5. Absent when the server's table does not know the material."`
	Need         int      `json:"need" jsonschema:"How many the plan takes in all."`
	Held         *int     `json:"held,omitempty" jsonschema:"How many the player holds. Absent when the materials the player holds are not known."`
	Shortfall    *int     `json:"shortfall,omitempty" jsonschema:"need less held, never below 0. Absent with held."`
	Cap          *int     `json:"cap,omitempty" jsonschema:"The most of it the player can hold. Absent when its grade is in doubt or the server's table does not know it."`
	NeedAboveCap *bool    `json:"need_above_cap,omitempty" jsonschema:"True when need is above cap: the player cannot hold that many at once, and must gather and spend in parts. Absent with cap."`
	UsedBy       []string `json:"used_by" jsonschema:"The labels of the entries that use it, in order."`
}

// The parts of engineering_plan that can be not known, and how each is
// worded. The loadout is ship_loadout's part.
var (
	holdingsPart = part{
		name:     "holdings",
		how:      materialsRefreshedAtLogin,
		arriving: "The game writes the list as the login loads; ask again in a moment.",
	}
	engineerProgressPart = part{
		name:     "engineer_progress",
		how:      "The game writes the player's progress with every engineer they have dealt with at each login.",
		arriving: "The game writes it as the login loads; ask again in a moment.",
	}
)

// engineeringPlanDef returns the tool's Def. The most entries and the
// highest grade come from engineering. The tool reads files on this PC only,
// so it is not open-world.
func engineeringPlanDef() toolkit.Def {
	return toolkit.Def{
		Name:        engineeringPlanName,
		Description: engineeringPlanDescription,
		OpenWorld:   false,
		Props:       planProps(),
	}
}

// planProps are the limits of the tool's arguments: those of every typed
// plan, and ship_id's.
func planProps() map[string]toolkit.Prop {
	props := planEntryProps("entries")
	props["ship_id"] = shipIDProp()
	return props
}

func addEngineeringPlan(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, engineeringPlanDef(), func(ctx context.Context, in engineeringPlanInput) (engineeringPlanOutput, error) {
		if err := checkPlanInput(in); err != nil {
			return engineeringPlanOutput{}, err
		}
		question := t.EngineeringInputs
		if in.ShipID != nil {
			id := commander.ShipID(*in.ShipID)
			question = func(ctx context.Context) (commander.EngineeringInputsView, error) {
				return t.EngineeringInputsOfShip(ctx, id)
			}
		}
		v, err := ask(ctx, e, question, func(v commander.EngineeringInputsView) commander.Meta { return v.Meta })
		if err != nil {
			return engineeringPlanOutput{}, err
		}
		if err := refuseShip(in.ShipID, v.Whose); err != nil {
			return engineeringPlanOutput{}, err
		}
		return planOutput(v, in)
	})
}

// checkPlanInput checks what the schema cannot say: that the plan has an
// entry, and that no label is longer than maxPlanLabelChars.
func checkPlanInput(in engineeringPlanInput) error {
	if len(in.Entries) == 0 {
		return toolkit.UserError("The plan has no entry. Give at least one in entries: a blueprint, a target_grade, and a fitted_module or a module_kind.")
	}
	return checkPlanLabels(in.Entries)
}

// checkPlanLabels checks that no label of a typed plan is longer than
// maxPlanLabelChars, which the schema cannot say.
func checkPlanLabels(entries []planEntryInput) error {
	for i, en := range entries {
		if n := utf8.RuneCountInString(en.Label); n > maxPlanLabelChars {
			return toolkit.UserError(fmt.Sprintf("%s has a label of %d characters; a label may have at most %d. Call again with a shorter one, or with none.",
				entryName(i, entries), n, maxPlanLabelChars))
		}
	}
	return nil
}

// planOutput resolves the typed entries against the view, asks engineering
// for the plan, and maps it to the answer. Only the fields named here reach
// the model. Every count is engineering's. The entries are resolved against
// the loadout of the view, whatever ship it is of.
func planOutput(v commander.EngineeringInputsView, in engineeringPlanInput) (engineeringPlanOutput, error) {
	var out engineeringPlanOutput
	var missing []notKnown
	loadoutListed := false
	if in.ShipID != nil {
		missing, loadoutListed = planShipOut(&out, v)
	}

	entries, err := resolvePlanEntries(in.Entries, v.Loadout)
	if err != nil {
		var nk *loadoutNotKnownError
		if errors.As(err, &nk) {
			if !loadoutListed { // listed once, here or by planShipOut
				missing = append(missing, loadoutPart.missing(nk.Known))
			}
			out.envelope = newEnvelope(v.Meta, missing)
			return out, nil
		}
		return engineeringPlanOutput{}, planErrorText(err, in.Entries)
	}

	standings, progressKnown := planStandings(v.Engineers)
	if !progressKnown {
		missing = append(missing, engineerProgressPart.missing(v.Engineers.Known))
	}

	var holdings map[string]int
	if m := v.Materials; m.Known == commander.KnownYes {
		holdings = holdingCounts(m)
		out.HoldingsAsOf = timestamp(m.ListedAt)
		out.ChangesSinceList = ptr(m.ChangesSinceList)
	} else {
		missing = append(missing, holdingsPart.missing(m.Known))
	}

	r, err := engineering.Plan(entries, standings, holdings)
	if err != nil {
		return engineeringPlanOutput{}, planErrorText(err, in.Entries)
	}

	labels := make([]string, len(entries))
	for i, e := range entries {
		module, slot := planModule(e, v.Loadout)
		labels[i] = e.Label
		if labels[i] == "" {
			labels[i] = fmt.Sprintf("Entry %d: %s", i+1, module)
		}
		out.Entries = append(out.Entries, planEntryOut(e, r.Entries[i], labels[i], module, slot, progressKnown))
	}
	for _, m := range r.Materials {
		out.Materials = append(out.Materials, planMaterialOut(m, r.HoldingsKnown, labels))
	}
	out.RollsTotal = ptr(r.RollsTotal)
	if r.MercCoinTotal > 0 {
		out.MercCoinTotal = ptr(r.MercCoinTotal)
	}
	if r.HoldingsKnown {
		out.KindsShort = ptr(r.KindsShort)
	}
	if r.EarlyMoveNote {
		out.EarlyMoveNote = earlyMoveNote
	}
	if r.GradesAboveRank > 0 {
		out.RankRiseNote = rankRiseNote(r.GradesAboveRank)
	}

	out.envelope = newEnvelope(v.Meta, missing)
	out.Warnings = append(out.Warnings, planWarnings(r, entries, labels)...)
	return out, nil
}

// planShipOut fills the parts of the answer that only a plan asked with
// ship_id gives: the ship, when its loadout was written, and whether it is in
// storage. It lists the loadout as not known when it is, whether or not an
// entry names a fitted module, and the parts of the ship not known.
// loadoutListed says whether it listed the loadout, so that its caller lists
// it at most once.
func planShipOut(out *engineeringPlanOutput, v commander.EngineeringInputsView) (missing []notKnown, loadoutListed bool) {
	if sh := v.Ship; sh.Known == commander.KnownYes {
		ship, gaps := shipOutOf("ship", sh, v.Whose)
		out.Ship = &ship
		missing = append(missing, gaps...)
	} else {
		missing = append(missing, shipPart.missing(sh.Known))
	}
	out.ShipInStorage = inStorage(v.Whose)
	if l := v.Loadout; l.Known == commander.KnownYes {
		out.LoadoutAsOf = timestamp(l.AsOf)
	} else {
		missing = append(missing, loadoutPart.missing(l.Known))
		loadoutListed = true
	}
	return missing, loadoutListed
}

// earlyMoveNote is the note of a plan with a grade of four or five rolls.
const earlyMoveNote = "On a grade of four or five rolls, the game may let the player move up to the next grade one roll before the grade is full, " +
	"so the plan may take one roll fewer, and its materials, on each such grade: rolls_total counts every grade in full."

// rankRiseNote is the note of a plan with n grades counted above the
// player's rank with the engineer: what the totals leave out, and that no
// estimate of it is given. It says that the plan can take more, never that
// it does, so it is true whatever the reason for the mark.
func rankRiseNote(n int) string {
	return plural(n, "grade of this plan is", "grades of this plan are") +
		" marked rank_must_rise_first and counted at the grade's own rank: " +
		"rolls_total and materials leave out the rolls that raise the player's rank with the engineer to it. " +
		"The server has no rule for how a rank rises, so it gives no estimate of them: " +
		"the plan can take more rolls, and more materials, than the totals say."
}

// planModule names an entry's module: a fitted module by its English name,
// with its slot; a kind of module by the kind's name.
func planModule(e engineering.Entry, l commander.Loadout) (module, slot string) {
	if e.Fitted != nil {
		for _, f := range l.Modules {
			if f.Slot == e.Fitted.Slot && f.InTable {
				return f.Module.Name, f.Slot
			}
		}
		return moduleGroupName(e.Group), e.Fitted.Slot
	}
	return moduleGroupName(e.Group), ""
}

// planEntryOut maps one entry's plan to its row. progressKnown is whether
// the player's progress with the engineers is known.
func planEntryOut(e engineering.Entry, r engineering.EntryResult, label, module, slot string, progressKnown bool) planEntryOutput {
	row := planEntryOutput{
		Label: label, Module: module, Slot: slot,
		Blueprint: e.Blueprint.Name, TargetGrade: e.TargetGrade,
		EngineerAssumed: r.EngineerAssumed, EngineerUnlocked: r.EngineerUnlocked,
		StartsAt: planStartOutput{Grade: r.Start.Grade, ProgressPercent: round2(r.Start.Progress * 100), From: string(r.Start.From)},
		Grades:   []planGradeOutput{},
		Rolls:    r.Rolls,
	}
	if r.Engineer != nil {
		row.Engineer = r.Engineer.Name
		if r.EngineerUnlocked {
			row.EngineerRank = ptr(r.EngineerRank)
		}
	}
	for _, en := range r.ToUnlock {
		row.EngineersWhoOfferIt = append(row.EngineersWhoOfferIt, en.Name)
	}

	rise := false
	for _, g := range r.Grades {
		grade := planGradeOutput{
			Grade: g.Grade, Rolls: g.Rolls, RankMustRiseFirst: g.RankMustRiseFirst,
			Materials: ingredientsOut(g.Materials), RecipeNotKnown: g.RecipeNotKnown,
		}
		if g.MercCoin > 0 {
			grade.MercCoin = ptr(g.MercCoin)
		}
		rise = rise || g.RankMustRiseFirst
		row.Grades = append(row.Grades, grade)
	}
	if x := r.Effect; x != nil {
		row.ExperimentalEffect = &planEffectOutput{
			Name: e.Effect.Name, Rolls: x.Rolls, AlreadyApplied: x.AlreadyApplied,
			Materials: ingredientsOut(x.Materials), RecipeNotKnown: x.RecipeNotKnown,
		}
	}
	row.Notes = entryNotes(e, r, rise, progressKnown)
	return row
}

// entryNotes words what is to know about one entry's plan, in order. When the
// player's progress with the engineers is not known, the entry is planned as
// if none were unlocked, and the notes on the engineer say so rather than
// state it as a fact about the player.
func entryNotes(e engineering.Entry, r engineering.EntryResult, rise, progressKnown bool) []string {
	var notes []string
	if r.EngineeringNotKnown {
		notes = append(notes, "The game has not yet written this module's engineering, as for a module bought or retrieved since its last loadout, "+
			"so the count starts from nothing. "+loadoutHow)
	}
	if r.Replaces != "" {
		notes = append(notes, fmt.Sprintf("The module's blueprint in place, %s, is replaced: the count starts from grade 1, "+
			"and a new blueprint clears the experimental effect the module has.", replacedName(r.Replaces, e.Group)))
	}
	if r.AlreadyDone {
		notes = append(notes, fmt.Sprintf("The module already has this blueprint at grade %d or above, finished, so the blueprint takes no more rolls.", e.TargetGrade))
	}
	if x := r.Effect; x != nil && x.NotKnown {
		notes = append(notes, "The game has not yet written which experimental effect this module has, since it was retrieved from storage, "+
			"so the effect is counted as one roll; it may already be applied. "+loadoutHow)
	}
	switch {
	case r.Engineer == nil && !progressKnown:
		notes = append(notes, fmt.Sprintf("The player's progress with the engineers is not known, so this is counted as if none who offers it to grade %d were unlocked: "+
			"engineers_who_offer_it lists who offers it, and each grade is counted at its own rank.", e.TargetGrade))
	case r.Engineer == nil:
		notes = append(notes, fmt.Sprintf("No engineer who offers this to grade %d is unlocked: unlock one of engineers_who_offer_it. "+
			"Each grade is counted at its own rank.", e.TargetGrade))
	case rise && !progressKnown:
		notes = append(notes, fmt.Sprintf("The player's progress with the engineers is not known, so this is counted as if %s were not unlocked: "+
			"each grade is counted at its own rank and marked rank_must_rise_first, which may not hold for the player.", r.Engineer.Name))
	case rise:
		notes = append(notes, fmt.Sprintf("The player's rank with %s must rise before each grade marked rank_must_rise_first, by rolls not counted here; "+
			"such a grade is counted at its own rank.", r.Engineer.Name))
	}
	return notes
}

// replacedName names the blueprint in place that an entry replaces, by its
// key in the blueprints table: the table's English name on the group, or else
// a phrase that says the table does not know it.
func replacedName(key string, g gamedata.ModuleGroup) string {
	for _, b := range gamedata.BlueprintsFor(g) {
		if b.Key == key {
			return b.Name
		}
	}
	if b, ok := gamedata.BlueprintByJournal(0, key); ok {
		return b.Name
	}
	return "a blueprint the server's table does not know"
}

// ingredientsOut maps materials and counts to their rows, each by its English
// name, or its symbol when no table holds it.
func ingredientsOut(in []gamedata.Ingredient) []planIngredient {
	out := make([]planIngredient, len(in))
	for i, x := range in {
		name := x.Material
		if m, ok := gamedata.MaterialBySymbol(x.Material); ok {
			name = m.Name
		}
		out[i] = planIngredient{Name: name, Count: x.Count}
	}
	return out
}

// planMaterialOut maps what the plan needs of one material to its row.
func planMaterialOut(m engineering.MaterialNeed, holdingsKnown bool, labels []string) planMaterialOutput {
	row := planMaterialOutput{Symbol: m.Material.Symbol, Need: m.Need, UsedBy: []string{}}
	if m.InTable {
		row.Name, row.Category, row.Grade = m.Material.Name, string(m.Material.Category), ptr(m.Material.Grade)
	}
	if holdingsKnown {
		row.Held, row.Shortfall = ptr(m.Held), ptr(m.Shortfall)
	}
	if m.HasCap {
		row.Cap, row.NeedAboveCap = ptr(m.Cap), ptr(m.NeedAboveCap)
	}
	for _, i := range m.UsedBy {
		row.UsedBy = append(row.UsedBy, labels[i])
	}
	return row
}

// planWarnings words what the totals leave out and every row in doubt the
// plan used, in that order.
func planWarnings(r engineering.Result, entries []engineering.Entry, labels []string) []string {
	var out []string
	for _, n := range r.NoRecipe {
		e := entries[n.Entry]
		if n.Grade > 0 {
			out = append(out, fmt.Sprintf("The server's tables have no agreed recipe for grade %d of %s, in %q, so the material totals leave it out.",
				n.Grade, e.Blueprint.Name, labels[n.Entry]))
		} else {
			out = append(out, fmt.Sprintf("The server's tables have no agreed recipe for the experimental effect %s, in %q, so the material totals leave it out.",
				e.Effect.Name, labels[n.Entry]))
		}
	}
	for _, d := range r.Doubts {
		out = append(out, doubtText(d, entries))
	}
	return out
}

// doubtText is the sentence the model reads for a row in doubt the plan used.
// A material's, an engineer's and an engineer's offer's are worded as every
// other answer words them.
func doubtText(d engineering.Doubt, entries []engineering.Entry) string {
	switch d.Kind {
	case engineering.DoubtBlueprint:
		return fmt.Sprintf("The server's blueprints table marks %s as in doubt. %s", d.Name, d.Reason)
	case engineering.DoubtEffect:
		return fmt.Sprintf("The server's experimental effects table marks %s as in doubt. %s", d.Name, d.Reason)
	case engineering.DoubtMaterial:
		return warningText(commander.Warning{Kind: commander.WarnMaterialUnsure, Symbol: d.Key, Reason: d.Reason})
	case engineering.DoubtEngineer:
		if id, err := strconv.ParseUint(d.Key, 10, 64); err == nil {
			return warningText(commander.Warning{Kind: commander.WarnEngineerUnsure, Engineer: commander.EngineerID(id), Reason: d.Reason})
		}
	case engineering.DoubtOffer:
		for _, e := range entries {
			for _, o := range gamedata.OffersFor(e.Group) {
				if gamedata.OfferKey(o.EngineerID, o.Group) == d.Key {
					return warningText(commander.Warning{Kind: commander.WarnOfferUnsure, Engineer: o.EngineerID, Group: o.Group, Reason: d.Reason})
				}
			}
		}
	}
	return fmt.Sprintf("The server's tables mark a row this plan uses, %s, as in doubt. %s", d.Name, d.Reason)
}

// entryName names an entry of the typed plan in an error: by its place,
// counted from 1, and its label when it has one.
func entryName(i int, typed []planEntryInput) string {
	if i >= 0 && i < len(typed) && typed[i].Label != "" {
		return fmt.Sprintf("Entry %d (%q)", i+1, typed[i].Label)
	}
	return fmt.Sprintf("Entry %d", i+1)
}

// quoteAll quotes each name, for a list in an error.
func quoteAll(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = fmt.Sprintf("%q", n)
	}
	return strings.Join(quoted, ", ")
}

// planErrorText turns an error of resolving or planning the typed entries
// into the text the model reads. Each names the entry and what to do. An
// error of no kind worded here is returned unchanged, so toolkit logs it and
// shows its generic message.
func planErrorText(err error, typed []planEntryInput) error {
	var (
		pe        *planEntryError
		size      *engineering.PlanSizeError
		invalid   *engineering.InvalidEntryError
		top       *engineering.TargetAboveTopGradeError
		notOffer  *engineering.EngineerDoesNotOfferError
		noneOffer *engineering.NoEngineerOffersError
	)
	switch {
	case errors.As(err, &pe):
		return toolkit.UserError(entryErrorText(entryName(pe.Entry, typed), pe))
	case errors.As(err, &size):
		return toolkit.UserError(fmt.Sprintf("The plan has %d entries; a plan has 1 to %d. Call again with fewer, or split the plan into several calls.", size.Entries, size.Max))
	case errors.As(err, &invalid):
		return toolkit.UserError(invalidEntryText(entryName(invalid.Entry, typed), invalid))
	case errors.As(err, &top):
		return toolkit.UserError(fmt.Sprintf("%s: %s has grades up to %d, so target_grade cannot be %d. Call again with target_grade %d or less.",
			entryName(top.Entry, typed), top.Blueprint, top.TopGrade, top.TargetGrade, top.TopGrade))
	case errors.As(err, &notOffer):
		return toolkit.UserError(notOfferedText(entryName(notOffer.Entry, typed), notOffer))
	case errors.As(err, &noneOffer):
		what := moduleGroupName(noneOffer.Group)
		if noneOffer.HighestOffered == 0 {
			return toolkit.UserError(fmt.Sprintf("%s: no engineer works on the %s, so it cannot be engineered.", entryName(noneOffer.Entry, typed), what))
		}
		return toolkit.UserError(fmt.Sprintf("%s: no engineer offers the %s to grade %d; the highest any offers is %d. Call again with target_grade %d or less.",
			entryName(noneOffer.Entry, typed), what, noneOffer.TargetGrade, noneOffer.HighestOffered, noneOffer.HighestOffered))
	}
	return err
}

// entryErrorText words an error of resolving one typed entry.
func entryErrorText(entry string, pe *planEntryError) string {
	var (
		choice   *moduleChoiceError
		none     *noSuchModuleError
		notFit   *notFittedError
		several  *severalFittedError
		kinds    *severalKindsError
		notTable *fittedNotInTableError
		unknown  *unknownNameError
		onFoot   *onFootEngineerError
		removed  *removedKindError
		notKnown *unknownEngineeringError
	)
	switch {
	case errors.As(pe, &choice):
		if choice.Both {
			return entry + " gives both fitted_module and module_kind. Give fitted_module for a module fitted to the ship the plan is for, " +
				"or module_kind for a kind of module that is not fitted, not both."
		}
		return entry + " gives neither fitted_module nor module_kind. Give fitted_module for a module fitted to the ship the plan is for, " +
			"or module_kind for a kind of module that is not fitted."
	case errors.As(pe, &none):
		if len(none.suggestions) == 0 {
			return fmt.Sprintf("%s: no slot, module or kind of module is named %q. Call ship_loadout, with the plan's ship_id if it has one, to see every module fitted, and name one as its row does.", entry, none.word)
		}
		return fmt.Sprintf("%s: no slot, module or kind of module is named %q. The closest names are: %s. "+
			"If one of them is what the user meant, call again with it in fitted_module; otherwise call ship_loadout, with the plan's ship_id if it has one, to see every module fitted.",
			entry, none.word, quoteAll(none.suggestions))
	case errors.As(pe, &notFit):
		return fmt.Sprintf("%s: no module fitted to the ship the plan is for is %q. "+
			"Call ship_loadout, with the plan's ship_id if it has one, to see every module fitted, or give the kind of module in module_kind to plan from nothing.", entry, notFit.word)
	case errors.As(pe, &several):
		return fmt.Sprintf("%s: %q finds more than one fitted module, in the slots %s. Call again with one of those slots in fitted_module.",
			entry, several.Word, strings.Join(several.Slots, ", "))
	case errors.As(pe, &kinds):
		return fmt.Sprintf("%s: %q names more than one kind of module: %s. module_kind takes one kind. Call again with one of them in module_kind.",
			entry, kinds.Word, quoteAll(kinds.Kinds))
	case errors.As(pe, &notTable):
		return fmt.Sprintf("%s: the module in the slot %s has a code the server's tables do not know, so its kind, and the blueprints it takes, are not known. "+
			"Give its kind in module_kind instead, to plan from nothing.", entry, notTable.Slot)
	case errors.As(pe, &unknown):
		return unknownNameText(entry, pe.Field, unknown)
	case errors.As(pe, &removed):
		return fmt.Sprintf("%s: %s No engineer works on it now, so it cannot be engineered. Call again without this entry.",
			entry, removedKindSentence(removed.Group, removed.Update))
	case errors.As(pe, &notKnown):
		return fmt.Sprintf("%s: %s Call again without this entry.", entry, unknownEngineeringSentence(notKnown.Group, notKnown.Update))
	case errors.As(pe, &onFoot):
		return fmt.Sprintf("%s: %s works on suits and hand weapons on foot, not on ship modules. "+
			"Name an engineer who works on ships, or leave engineer out to have one assumed.", entry, onFoot.Engineer.Name)
	}
	return fmt.Sprintf("%s: %s cannot be used.", entry, pe.Field)
}

// unknownNameText words a typed name the tables do not find, by the property
// it was given in.
func unknownNameText(entry string, field planField, u *unknownNameError) string {
	switch field {
	case fieldBlueprint, fieldEffect:
		what, list := "blueprint", "blueprints"
		if field == fieldEffect {
			what, list = "experimental effect", "experimental effects"
		}
		group := moduleGroupName(u.Group)
		if len(u.Choices) == 0 {
			return fmt.Sprintf("%s: the %s takes no %s, so none can be planned for it.", entry, group, what)
		}
		return fmt.Sprintf("%s: no single %s of the %s is named %q. The %s it takes are: %s. Call again with one of them in %s.",
			entry, what, group, u.Word, list, quoteAll(u.Choices), field)
	}
	what, how := "kind of module", "Call engineers with offers to see the kinds of module the engineers work on."
	if field == fieldEngineer {
		what, how = "engineer", "Call engineers to see every engineer, or leave engineer out to have one assumed."
	}
	if len(u.Choices) == 0 {
		return fmt.Sprintf("%s: no %s is named %q. %s", entry, what, u.Word, how)
	}
	return fmt.Sprintf("%s: no %s is named %q. The closest names are: %s. If one of them is what the user meant, call again with it in %s.",
		entry, what, u.Word, quoteAll(u.Choices), field)
}

// invalidEntryText words a field of a resolved entry that is wrong in itself.
// The resolver never makes one, and the schema holds the grade; the words are
// here so that no error of engineering reaches the model unworded.
func invalidEntryText(entry string, e *engineering.InvalidEntryError) string {
	switch e.Problem {
	case engineering.ProblemGradeOutOfRange:
		return fmt.Sprintf("%s: target_grade is %s; it must be 1 to %d.", entry, e.Value, engineering.MaxGrade)
	case engineering.ProblemNotForGroup:
		if len(e.Choices) == 0 {
			return fmt.Sprintf("%s: %s does not fit the module, which takes none.", entry, e.Value)
		}
		return fmt.Sprintf("%s: %s does not fit the module. The ones it takes are: %s. Call again with one of them.", entry, e.Value, quoteAll(e.Choices))
	}
	return fmt.Sprintf("%s: the kind of module is not one the server knows. Call engineers with offers to see the kinds of module the engineers work on.", entry)
}

// notOfferedText words an engineer named who does not offer the entry's kind
// of module to its target grade, with the engineers who do.
func notOfferedText(entry string, e *engineering.EngineerDoesNotOfferError) string {
	group := moduleGroupName(e.Group)
	what := fmt.Sprintf("%s: %s does not work on the %s.", entry, e.Engineer.Name, group)
	if e.OffersUpTo > 0 {
		what = fmt.Sprintf("%s: %s offers the %s up to grade %d, not %d.", entry, e.Engineer.Name, group, e.OffersUpTo, e.TargetGrade)
	}
	if len(e.OfferedBy) == 0 {
		return what + fmt.Sprintf(" No engineer offers it to grade %d.", e.TargetGrade)
	}
	names := make([]string, len(e.OfferedBy))
	for i, o := range e.OfferedBy {
		names[i] = o.Name
	}
	return what + fmt.Sprintf(" The engineers who offer it to grade %d are: %s. Call again with one of them, or leave engineer out to have one assumed.",
		e.TargetGrade, quoteAll(names))
}
